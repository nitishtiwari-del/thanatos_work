package demucs

import "math"

func hannWindow(n int) []float64 {
	w := make([]float64, n)
	for i := range w {
		w[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(n))
	}
	return w
}

// stft mirrors demucs.spec.spectro: a centered, reflect padded, normalized
// short time Fourier transform. The input is a (channels, length) buffer, the
// output a (2*channels, nfft/2+1, frames) tensor holding the real part of
// channel c at index 2*c and its imaginary part at index 2*c+1.
func stft(x []float32, channels, length, nfft, hop int, plan *fftPlan) *tensor {
	padded := padReflect1d(x, channels, length, nfft/2, nfft/2)
	padLen := length + nfft
	frames := 1 + (padLen-nfft)/hop
	bins := nfft/2 + 1
	window := hannWindow(nfft)
	scale := 1 / math.Sqrt(float64(nfft))
	out := newTensor(2*channels, bins, frames)
	parallelFor(channels, func(start, end int) {
		re := make([]float64, nfft)
		im := make([]float64, nfft)
		for c := start; c < end; c++ {
			src := padded[c*padLen : (c+1)*padLen]
			for f := 0; f < frames; f++ {
				seg := src[f*hop : f*hop+nfft]
				for i := range re {
					re[i] = float64(seg[i]) * window[i]
					im[i] = 0
				}
				plan.transform(re, im)
				for k := 0; k < bins; k++ {
					out.row(2*c, k)[f] = float32(re[k] * scale)
					out.row(2*c+1, k)[f] = float32(im[k] * scale)
				}
			}
		}
	})
	return out
}

// istft mirrors demucs.spec.ispectro, the inverse of stft. The input layout is
// the one produced by stft and the output is a (channels, length) tensor.
func istft(z *tensor, hop, length int, plan *fftPlan) *tensor {
	channels := z.shape[0] / 2
	bins := z.shape[1]
	frames := z.shape[2]
	nfft := plan.n
	window := hannWindow(nfft)
	total := nfft + hop*(frames-1)

	envelope := make([]float64, total)
	for f := 0; f < frames; f++ {
		for i := 0; i < nfft; i++ {
			envelope[f*hop+i] += window[i] * window[i]
		}
	}

	out := newTensor(channels, length)
	norm := math.Sqrt(float64(nfft))
	parallelFor(channels, func(start, end int) {
		re := make([]float64, nfft)
		im := make([]float64, nfft)
		acc := make([]float64, total)
		for c := start; c < end; c++ {
			for i := range acc {
				acc[i] = 0
			}
			for f := 0; f < frames; f++ {
				for k := 0; k < nfft; k++ {
					re[k], im[k] = 0, 0
				}
				for k := 0; k < bins; k++ {
					re[k] = float64(z.row(2*c, k)[f])
					im[k] = float64(z.row(2*c+1, k)[f])
				}
				for k := 1; k < nfft-bins+1; k++ {
					re[nfft-k] = re[k]
					im[nfft-k] = -im[k]
				}
				plan.inverse(re, im)
				base := f * hop
				for i := 0; i < nfft; i++ {
					acc[base+i] += re[i] * norm * window[i]
				}
			}
			row := out.row(c)
			for i := 0; i < length; i++ {
				idx := nfft/2 + i
				if idx >= total {
					break
				}
				if envelope[idx] > 1e-11 {
					row[i] = float32(acc[idx] / envelope[idx])
				}
			}
		}
	})
	return out
}
