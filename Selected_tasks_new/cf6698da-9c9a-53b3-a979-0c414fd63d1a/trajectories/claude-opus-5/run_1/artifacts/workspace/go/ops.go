package demucs

import "math"

const normEps = 1e-5

// axpy computes dst += a * src over the length of src.
func axpy(dst []float32, a float32, src []float32) {
	if a == 0 {
		return
	}
	dst = dst[:len(src)]
	for i, v := range src {
		dst[i] += a * v
	}
}

func dot(a, b []float32) float32 {
	var s0, s1, s2, s3 float32
	i := 0
	for ; i+4 <= len(a); i += 4 {
		s0 += a[i] * b[i]
		s1 += a[i+1] * b[i+1]
		s2 += a[i+2] * b[i+2]
		s3 += a[i+3] * b[i+3]
	}
	s := s0 + s1 + s2 + s3
	for ; i < len(a); i++ {
		s += a[i] * b[i]
	}
	return s
}

// matmulNT computes out(m,n) = a(m,k) * b(n,k)^T, adding bias over the rows of
// out when it is not nil. This is the layout of a torch Linear layer. Four
// columns are accumulated at once so that each row of a is read once per four
// outputs.
func matmulNT(out, a, b []float32, m, k, n int, bias []float32) {
	parallelFor(m, func(start, end int) {
		for i := start; i < end; i++ {
			arow := a[i*k : i*k+k]
			orow := out[i*n : i*n+n]
			j := 0
			for ; j+4 <= n; j += 4 {
				b0 := b[j*k : j*k+k]
				b1 := b[(j+1)*k : (j+1)*k+k]
				b2 := b[(j+2)*k : (j+2)*k+k]
				b3 := b[(j+3)*k : (j+3)*k+k]
				var s0, s1, s2, s3 float32
				for p, av := range arow {
					s0 += av * b0[p]
					s1 += av * b1[p]
					s2 += av * b2[p]
					s3 += av * b3[p]
				}
				orow[j], orow[j+1], orow[j+2], orow[j+3] = s0, s1, s2, s3
				if bias != nil {
					orow[j] += bias[j]
					orow[j+1] += bias[j+1]
					orow[j+2] += bias[j+2]
					orow[j+3] += bias[j+3]
				}
			}
			for ; j < n; j++ {
				v := dot(arow, b[j*k:j*k+k])
				if bias != nil {
					v += bias[j]
				}
				orow[j] = v
			}
		}
	})
}

func gelu(x float32) float32 {
	return float32(0.5 * float64(x) * (1 + math.Erf(float64(x)/math.Sqrt2)))
}

func geluSlice(x []float32) {
	for i, v := range x {
		x[i] = gelu(v)
	}
}

func sigmoid(x float32) float32 {
	return float32(1 / (1 + math.Exp(-float64(x))))
}

// glu applies F.glu over the first (channel) axis of a (2C, rest) tensor.
func glu(x *tensor) *tensor {
	channels := x.shape[0] / 2
	spatial := len(x.data) / x.shape[0]
	shape := append([]int{channels}, x.shape[1:]...)
	out := newTensor(shape...)
	parallelFor(channels, func(start, end int) {
		for c := start; c < end; c++ {
			a := x.data[c*spatial : c*spatial+spatial]
			b := x.data[(c+channels)*spatial : (c+channels)*spatial+spatial]
			o := out.data[c*spatial : c*spatial+spatial]
			for i, v := range a {
				o[i] = v * sigmoid(b[i])
			}
		}
	})
	return out
}

// groupNorm normalizes a (channels, spatial) buffer in place, following
// nn.GroupNorm with a biased variance estimate.
func groupNorm(data []float32, channels, spatial, groups int, weight, bias []float32) {
	perGroup := channels / groups
	count := perGroup * spatial
	parallelFor(groups, func(start, end int) {
		for g := start; g < end; g++ {
			seg := data[g*count : g*count+count]
			var sum, sumSq float64
			for _, v := range seg {
				sum += float64(v)
				sumSq += float64(v) * float64(v)
			}
			mean := sum / float64(count)
			variance := sumSq/float64(count) - mean*mean
			if variance < 0 {
				variance = 0
			}
			scale := 1 / math.Sqrt(variance+normEps)
			for c := 0; c < perGroup; c++ {
				ch := g*perGroup + c
				w := float64(weight[ch])
				b := float64(bias[ch])
				row := seg[c*spatial : c*spatial+spatial]
				for i, v := range row {
					row[i] = float32((float64(v)-mean)*scale*w + b)
				}
			}
		}
	})
}

// layerNorm normalizes each row of a (rows, dim) buffer in place.
func layerNorm(data []float32, rows, dim int, weight, bias []float32) {
	parallelFor(rows, func(start, end int) {
		for r := start; r < end; r++ {
			row := data[r*dim : r*dim+dim]
			var sum, sumSq float64
			for _, v := range row {
				sum += float64(v)
				sumSq += float64(v) * float64(v)
			}
			mean := sum / float64(dim)
			variance := sumSq/float64(dim) - mean*mean
			if variance < 0 {
				variance = 0
			}
			scale := 1 / math.Sqrt(variance+normEps)
			for i, v := range row {
				row[i] = float32((float64(v)-mean)*scale*float64(weight[i]) + float64(bias[i]))
			}
		}
	})
}

func softmaxRow(row []float32) {
	maxV := float32(math.Inf(-1))
	for _, v := range row {
		if v > maxV {
			maxV = v
		}
	}
	var sum float64
	for i, v := range row {
		e := math.Exp(float64(v - maxV))
		row[i] = float32(e)
		sum += e
	}
	inv := float32(1 / sum)
	for i := range row {
		row[i] *= inv
	}
}

// conv1d applies a torch Conv1d to a (cin, length) tensor.
func conv1d(x, w *tensor, b []float32, stride, pad, dilation int) *tensor {
	cin, length := x.shape[0], x.shape[1]
	cout, k := w.shape[0], w.shape[2]
	outLen := (length+2*pad-dilation*(k-1)-1)/stride + 1
	out := newTensor(cout, outLen)
	parallelFor(cout, func(start, end int) {
		for co := start; co < end; co++ {
			orow := out.data[co*outLen : co*outLen+outLen]
			if b != nil {
				for i := range orow {
					orow[i] = b[co]
				}
			}
			for ci := 0; ci < cin; ci++ {
				xrow := x.data[ci*length : ci*length+length]
				for ki := 0; ki < k; ki++ {
					wv := w.data[(co*cin+ci)*k+ki]
					if wv == 0 {
						continue
					}
					base := ki*dilation - pad
					lo := 0
					if base < 0 {
						lo = (-base + stride - 1) / stride
					}
					hi := outLen
					if max := (length - 1 - base) / stride; max+1 < hi {
						hi = max + 1
					}
					if base > length-1 {
						hi = 0
					}
					if stride == 1 {
						if lo < hi {
							axpy(orow[lo:hi], wv, xrow[lo+base:hi+base])
						}
						continue
					}
					for t := lo; t < hi; t++ {
						orow[t] += wv * xrow[t*stride+base]
					}
				}
			}
		}
	})
	return out
}

// convTranspose1d applies a torch ConvTranspose1d (no padding) to a
// (cin, length) tensor.
func convTranspose1d(x, w *tensor, b []float32, stride int) *tensor {
	cin, length := x.shape[0], x.shape[1]
	cout, k := w.shape[1], w.shape[2]
	outLen := (length-1)*stride + k
	out := newTensor(cout, outLen)
	parallelFor(cout, func(start, end int) {
		for co := start; co < end; co++ {
			orow := out.data[co*outLen : co*outLen+outLen]
			if b != nil {
				for i := range orow {
					orow[i] = b[co]
				}
			}
			for ci := 0; ci < cin; ci++ {
				xrow := x.data[ci*length : ci*length+length]
				wrow := w.data[(ci*cout+co)*k : (ci*cout+co)*k+k]
				for t, v := range xrow {
					axpy(orow[t*stride:t*stride+k], v, wrow)
				}
			}
		}
	})
	return out
}

// conv2dFreq applies a torch Conv2d with a (k, 1) kernel over the frequency
// axis of a (cin, freqs, frames) tensor.
func conv2dFreq(x, w *tensor, b []float32, stride, pad int) *tensor {
	cin, freqs, frames := x.shape[0], x.shape[1], x.shape[2]
	cout, k := w.shape[0], w.shape[2]
	outFreqs := (freqs+2*pad-k)/stride + 1
	out := newTensor(cout, outFreqs, frames)
	parallelFor(cout, func(start, end int) {
		for co := start; co < end; co++ {
			for fo := 0; fo < outFreqs; fo++ {
				orow := out.row(co, fo)
				if b != nil {
					for i := range orow {
						orow[i] = b[co]
					}
				}
				for ci := 0; ci < cin; ci++ {
					for ki := 0; ki < k; ki++ {
						fi := fo*stride - pad + ki
						if fi < 0 || fi >= freqs {
							continue
						}
						axpy(orow, w.data[(co*cin+ci)*k+ki], x.row(ci, fi))
					}
				}
			}
		}
	})
	return out
}

// convTranspose2dFreq applies a torch ConvTranspose2d with a (k, 1) kernel over
// the frequency axis of a (cin, freqs, frames) tensor.
func convTranspose2dFreq(x, w *tensor, b []float32, stride int) *tensor {
	cin, freqs, frames := x.shape[0], x.shape[1], x.shape[2]
	cout, k := w.shape[1], w.shape[2]
	outFreqs := (freqs-1)*stride + k
	out := newTensor(cout, outFreqs, frames)
	parallelFor(cout, func(start, end int) {
		for co := start; co < end; co++ {
			if b != nil {
				seg := out.data[co*outFreqs*frames : (co+1)*outFreqs*frames]
				for i := range seg {
					seg[i] = b[co]
				}
			}
			for ci := 0; ci < cin; ci++ {
				for fi := 0; fi < freqs; fi++ {
					xrow := x.row(ci, fi)
					for ki := 0; ki < k; ki++ {
						axpy(out.row(co, fi*stride+ki), w.data[(ci*cout+co)*k+ki], xrow)
					}
				}
			}
		}
	})
	return out
}

// padConstant1d pads the last axis of a (rows, length) buffer with zeros.
func padConstant1d(x []float32, rows, length, left, right int) []float32 {
	outLen := length + left + right
	out := make([]float32, rows*outLen)
	for r := 0; r < rows; r++ {
		copy(out[r*outLen+left:r*outLen+left+length], x[r*length:(r+1)*length])
	}
	return out
}

// padReflect1d pads the last axis of a (rows, length) buffer, mirroring the
// signal. Like demucs.hdemucs.pad1d it first zero pads when the signal is too
// short for the requested reflection.
func padReflect1d(x []float32, rows, length, left, right int) []float32 {
	maxPad := left
	if right > maxPad {
		maxPad = right
	}
	if length <= maxPad {
		extra := maxPad - length + 1
		extraRight := extra
		if right < extraRight {
			extraRight = right
		}
		extraLeft := extra - extraRight
		x = padConstant1d(x, rows, length, extraLeft, extraRight)
		length += extraLeft + extraRight
		left -= extraLeft
		right -= extraRight
	}
	outLen := length + left + right
	out := make([]float32, rows*outLen)
	for r := 0; r < rows; r++ {
		src := x[r*length : (r+1)*length]
		dst := out[r*outLen : (r+1)*outLen]
		for i := 0; i < outLen; i++ {
			dst[i] = src[reflectIndex(i-left, length)]
		}
	}
	return out
}

func reflectIndex(i, length int) int {
	if length == 1 {
		return 0
	}
	period := 2 * (length - 1)
	i = ((i % period) + period) % period
	if i >= length {
		i = period - i
	}
	return i
}
