package demucs

import (
	"math"
	"runtime"
	"sync"
)

// This file implements the small subset of tensor operations needed to run
// HTDemucs inference, mirroring the semantics of the PyTorch ops used by the
// Python implementation: GELU, GLU, GroupNorm, LayerNorm, 1D/2D convolutions,
// transposed convolutions and matrix products.

// gelu is the exact (erf based) GELU used by torch's F.gelu.
func gelu(x float32) float32 {
	v := float64(x)
	return float32(0.5 * v * (1 + math.Erf(v/math.Sqrt2)))
}

func sigmoid32(x float32) float32 {
	return float32(1 / (1 + math.Exp(-float64(x))))
}

// layerNorm normalizes the last dimension of x (shape [B][T][C] flattened)
// with the given affine parameters, using eps as in torch.nn.LayerNorm.
func layerNorm(x []float32, dim, stride int, w, b []float32, eps float64) {
	if stride%dim != 0 {
		panic("layerNorm: stride not a multiple of dim")
	}
	rows := stride / dim
	for i := 0; i < rows; i++ {
		base := i * dim
		var mean float64
		for j := 0; j < dim; j++ {
			mean += float64(x[base+j])
		}
		mean /= float64(dim)
		var variance float64
		for j := 0; j < dim; j++ {
			d := float64(x[base+j]) - mean
			variance += d * d
		}
		variance /= float64(dim)
		inv := 1 / math.Sqrt(variance+eps)
		for j := 0; j < dim; j++ {
			v := (float64(x[base+j]) - mean) * inv
			if w != nil {
				v = v*float64(w[j]) + float64(b[j])
			}
			x[base+j] = float32(v)
		}
	}
}

// groupNorm applies torch.nn.GroupNorm to x shaped (B, C, spatial...) where
// spatial is the product of the trailing dimensions. Affine parameters are
// optional (nil means identity).
func groupNorm(x []float32, batch, channels, spatial int, groups int, w, b []float32, eps float64) {
	if channels%groups != 0 {
		panic("groupNorm: channels not divisible by groups")
	}
	perGroup := channels / groups
	for bi := 0; bi < batch; bi++ {
		for g := 0; g < groups; g++ {
			start := bi*channels*spatial + g*perGroup*spatial
			end := start + perGroup*spatial
			var mean float64
			for i := start; i < end; i++ {
				mean += float64(x[i])
			}
			n := float64(end - start)
			mean /= n
			var variance float64
			for i := start; i < end; i++ {
				d := float64(x[i]) - mean
				variance += d * d
			}
			variance /= n
			inv := 1 / math.Sqrt(variance+eps)
			for c := 0; c < perGroup; c++ {
				wv, bv := 1.0, 0.0
				if w != nil {
					wv, bv = float64(w[g*perGroup+c]), float64(b[g*perGroup+c])
				}
				off := start + c*spatial
				for i := 0; i < spatial; i++ {
					x[off+i] = float32((float64(x[off+i])-mean)*inv*wv + bv)
				}
			}
		}
	}
}

// groupNormLast applies a GroupNorm to a token-major activation of shape
// (nTokens, dim), as demucs.transformer.MyGroupNorm does: the channels of a
// group are normalized together over every token of the (single) batch item.
func groupNormLast(x []float32, nTokens, dim, groups int, w, b []float32, eps float64) {
	if dim%groups != 0 {
		panic("groupNormLast: channels not divisible by groups")
	}
	perGroup := dim / groups
	for g := 0; g < groups; g++ {
		start := g * perGroup
		end := start + perGroup
		var mean float64
		for t := 0; t < nTokens; t++ {
			for c := start; c < end; c++ {
				mean += float64(x[t*dim+c])
			}
		}
		n := float64(nTokens * perGroup)
		mean /= n
		var variance float64
		for t := 0; t < nTokens; t++ {
			for c := start; c < end; c++ {
				d := float64(x[t*dim+c]) - mean
				variance += d * d
			}
		}
		variance /= n
		inv := 1 / math.Sqrt(variance+eps)
		for c := start; c < end; c++ {
			wv, bv := 1.0, 0.0
			if w != nil {
				wv, bv = float64(w[c]), float64(b[c])
			}
			for t := 0; t < nTokens; t++ {
				i := t*dim + c
				x[i] = float32((float64(x[i])-mean)*inv*wv + bv)
			}
		}
	}
}

// meanStdUnbiased computes the mean and the standard deviation over all elements,
// using the unbiased estimator (n-1) as torch.Tensor.std does by default.
func meanStdUnbiased(x []float32) (float64, float64) {
	var sum float64
	for _, v := range x {
		sum += float64(v)
	}
	n := len(x)
	if n == 0 {
		return 0, 0
	}
	mean := sum / float64(n)
	if n == 1 {
		return mean, 0
	}
	var acc float64
	for _, v := range x {
		d := float64(v) - mean
		acc += d * d
	}
	variance := acc / float64(n-1)
	return mean, math.Sqrt(variance)
}

// meanStdUnbiasedF64 is meanStdUnbiased for a float64 slice.
func meanStdUnbiasedF64(x []float64) (float64, float64) {
	var sum float64
	for _, v := range x {
		sum += v
	}
	n := len(x)
	if n == 0 {
		return 0, 0
	}
	mean := sum / float64(n)
	if n == 1 {
		return mean, 0
	}
	var acc float64
	for _, v := range x {
		d := v - mean
		acc += d * d
	}
	return mean, math.Sqrt(acc / float64(n-1))
}

// conv1d runs a 1D convolution (zero padded) of x (length L) with the given
// weight (out, in, k) and optional bias, producing length
// floor((L + 2*pad - dilation*(k-1) - 1)/stride) + 1.
func conv1d(x, w, b []float32, length, in, out, k, stride, pad, dilation int) []float32 {
	oLen := (length+2*pad-dilation*(k-1)-1)/stride + 1
	if oLen <= 0 {
		return nil
	}
	y := make([]float32, out*oLen)
	for o := 0; o < out; o++ {
		for t := 0; t < oLen; t++ {
			var acc float64
			for i := 0; i < in; i++ {
				for kk := 0; kk < k; kk++ {
					pos := t*stride - pad + kk*dilation
					if pos >= 0 && pos < length {
						acc += float64(x[i*length+pos]) * float64(w[(o*in+i)*k+kk])
					}
				}
			}
			if b != nil {
				acc += float64(b[o])
			}
			y[o*oLen+t] = float32(acc)
		}
	}
	return y
}

// conv2dFreq runs a convolution with a (kh, 1) kernel over the leading
// (frequency) axis of x shaped (C, H, W), i.e. nn.Conv2d with kernel (k, 1),
// stride (s, 1) and padding (p, 0). The output has height floor((H+2p-k)/s)+1.
func conv2dFreq(x, w, b []float32, channels, height, width, out, k, stride, pad int) []float32 {
	hOut := (height+2*pad-k)/stride + 1
	if hOut <= 0 {
		return nil
	}
	y := make([]float32, out*hOut*width)
	for o := 0; o < out; o++ {
		for h := 0; h < hOut; h++ {
			for i := 0; i < channels; i++ {
				for kk := 0; kk < k; kk++ {
					src := h*stride - pad + kk
					if src < 0 || src >= height {
						continue
					}
					wv := w[(o*channels+i)*k+kk]
					xo := (i*height + src) * width
					yo := (o*hOut + h) * width
					for ww := 0; ww < width; ww++ {
						y[yo+ww] += x[xo+ww] * wv
					}
				}
			}
			if b != nil {
				bv := b[o]
				yo := (o*hOut + h) * width
				for ww := 0; ww < width; ww++ {
					y[yo+ww] += bv
				}
			}
		}
	}
	return y
}

// conv2d runs a full 2D zero padded convolution of x shaped (C, H, W) with
// weight (out, in, kh, kw), stride 1 and symmetric padding.
func conv2d(x, w, b []float32, channels, height, width, out, k int) []float32 {
	pad := k / 2
	hOut := height - k + 2*pad + 1
	wOut := width - k + 2*pad + 1
	y := make([]float32, out*hOut*wOut)
	for o := 0; o < out; o++ {
		for i := 0; i < channels; i++ {
			for kh := 0; kh < k; kh++ {
				for kw := 0; kw < k; kw++ {
					sh := kh - pad
					sw := kw - pad
					wv := w[((o*channels+i)*k+kh)*k+kw]
					for h := 0; h < hOut; h++ {
						srcH := h + sh
						if srcH < 0 || srcH >= height {
							continue
						}
						for ww := 0; ww < wOut; ww++ {
							srcW := ww + sw
							if srcW < 0 || srcW >= width {
								continue
							}
							y[(o*hOut+h)*wOut+ww] += x[(i*height+srcH)*width+srcW] * wv
						}
					}
				}
			}
		}
		if b != nil {
			bv := b[o]
			for j := 0; j < hOut*wOut; j++ {
				y[o*hOut*wOut+j] += bv
			}
		}
	}
	return y
}

// convTranspose1d runs nn.ConvTranspose1d with weight (in, out, k) on x of
// the given length, producing length (L-1)*stride + k.
func convTranspose1d(x, w, b []float32, in, length, out, k, stride int) []float32 {
	oLen := (length-1)*stride + k
	y := make([]float32, out*oLen)
	for i := 0; i < in; i++ {
		for t := 0; t < length; t++ {
			xv := x[i*length+t]
			if xv == 0 {
				continue
			}
			for o := 0; o < out; o++ {
				base := (i*out + o) * k
				for kk := 0; kk < k; kk++ {
					y[o*oLen+t*stride+kk] += xv * w[base+kk]
				}
			}
		}
	}
	if b != nil {
		for o := 0; o < out; o++ {
			bv := b[o]
			for j := 0; j < oLen; j++ {
				y[o*oLen+j] += bv
			}
		}
	}
	return y
}

// convTranspose2dFreq runs nn.ConvTranspose2d with a (k, 1) kernel and
// stride (s, 1) over x shaped (C, H, W); the output has height (H-1)*s + k.
func convTranspose2dFreq(x, w, b []float32, in, height, width, out, k, stride int) []float32 {
	hOut := (height-1)*stride + k
	y := make([]float32, out*hOut*width)
	for i := 0; i < in; i++ {
		for h := 0; h < height; h++ {
			for o := 0; o < out; o++ {
				base := (i*out + o) * k
				xoff := (i*height + h) * width
				for kk := 0; kk < k; kk++ {
					wv := w[base+kk]
					if wv == 0 {
						continue
					}
					dst := (o*hOut + h*stride + kk) * width
					for ww := 0; ww < width; ww++ {
						y[dst+ww] += x[xoff+ww] * wv
					}
				}
			}
		}
	}
	if b != nil {
		for o := 0; o < out; o++ {
			bv := b[o]
			for j := 0; j < hOut*width; j++ {
				y[o*hOut*width+j] += bv
			}
		}
	}
	return y
}

// matmul computes C = A * B + bias where A is (m, k), B is (k, n) and C is
// (m, n), all row major. Bias may be nil. When the work is large the rows are
// processed by several goroutines; each output element is computed with a
// fixed accumulation order so the result never depends on scheduling.
func matmul(a, b, c, bias []float32, m, k, n int) {
	if m == 0 || n == 0 {
		return
	}
	work := func(from, to int) {
		for i := from; i < to; i++ {
			aRow := a[i*k : (i+1)*k]
			cRow := c[i*n : (i+1)*n]
			for j := 0; j < n; j++ {
				var acc float64
				for l := 0; l < k; l++ {
					acc += float64(aRow[l]) * float64(b[l*n+j])
				}
				if bias != nil {
					acc += float64(bias[j])
				}
				cRow[j] = float32(acc)
			}
		}
	}
	if int64(m)*int64(k)*int64(n) < 2_000_000 {
		work(0, m)
		return
	}
	nw := runtime.GOMAXPROCS(0)
	if nw > m {
		nw = m
	}
	if nw < 2 {
		work(0, m)
		return
	}
	var wg sync.WaitGroup
	chunk := (m + nw - 1) / nw
	for w := 0; w < nw; w++ {
		from := w * chunk
		to := from + chunk
		if to > m {
			to = m
		}
		if from >= to {
			break
		}
		wg.Add(1)
		go func(from, to int) {
			defer wg.Done()
			work(from, to)
		}(from, to)
	}
	wg.Wait()
}
