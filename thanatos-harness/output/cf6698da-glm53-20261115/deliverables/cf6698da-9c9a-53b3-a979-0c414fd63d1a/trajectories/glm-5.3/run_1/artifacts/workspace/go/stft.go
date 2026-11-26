package demucs

import "math"

// This file ports demucs/spec.py (spectro/ispectro) together with the exact
// torch.stft / torch.istft semantics it relies on:
//
//   - torch.hann_window(nfft) with periodic=True,
//   - center=True padding: reflect for the STFT, plain cropping for the
//     inverse,
//   - normalized=True: the forward transform is divided by sqrt(nfft) and the
//     inverse compensates for it,
//   - inverse overlap-add: each inverse frame is windowed again, and the sum
//     is divided by the squared window envelope (the NOLA normalization).
//
// The spectrogram of one channel is stored as two planes of shape
// [freqs][frames] with freqs = nfft/2 + 1.

// hannWindow computes torch.hann_window(n, periodic=True).
func hannWindow(n int) []float32 {
	w := make([]float32, n)
	for i := 0; i < n; i++ {
		w[i] = float32(0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(n)))
	}
	return w
}

// reflectPadLeft extends x to the left by n samples using mirror reflection
// without repeating the edge sample (F.pad mode="reflect").
func reflectPadLeft(x []float32, n int) []float32 {
	if n == 0 {
		return x
	}
	out := make([]float32, n+len(x))
	copy(out[n:], x)
	for i := 0; i < n; i++ {
		out[n-1-i] = x[i+1]
	}
	return out
}

// reflectPadRight extends x to the right by n samples (F.pad mode="reflect").
func reflectPadRight(x []float32, n int) []float32 {
	if n == 0 {
		return x
	}
	L := len(x)
	out := make([]float32, L+n)
	copy(out, x)
	for i := 0; i < n; i++ {
		out[L+i] = x[L-2-i]
	}
	return out
}

// pad1d mirrors demucs/hdemucs.py pad1d: reflect padding that stays valid for
// very short signals by zero padding them first.
func pad1d(x []float32, paddingLeft, paddingRight int, reflect bool) []float32 {
	if !reflect {
		out := make([]float32, len(x)+paddingLeft+paddingRight)
		copy(out[paddingLeft:], x)
		return out
	}
	maxPad := paddingLeft
	if paddingRight > maxPad {
		maxPad = paddingRight
	}
	if len(x) <= maxPad {
		extraPad := maxPad - len(x) + 1
		extraPadRight := paddingRight
		if extraPadRight > extraPad {
			extraPadRight = extraPad
		}
		extraPadLeft := extraPad - extraPadRight
		paddingLeft -= extraPadLeft
		paddingRight -= extraPadRight
		buf := make([]float32, len(x)+extraPadLeft+extraPadRight)
		copy(buf[extraPadLeft:], x)
		x = buf
	}
	out := reflectPadLeft(x, paddingLeft)
	return reflectPadRight(out, paddingRight)
}

// fftInPlace performs an iterative radix-2 FFT. With inverse=false it uses the
// exp(-2*pi*i*k*t/N) convention of the forward DFT; with inverse=true it
// computes the plain (unnormalized) sum with exp(+2*pi*i*k*t/N).
func fftInPlace(re, im []float64, inverse bool) {
	n := len(re)
	if n == 0 || n&(n-1) != 0 {
		panic("fft size must be a power of two")
	}
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j |= bit
		if i < j {
			re[i], re[j] = re[j], re[i]
			im[i], im[j] = im[j], im[i]
		}
	}
	for length := 2; length <= n; length <<= 1 {
		ang := 2 * math.Pi / float64(length)
		if !inverse {
			ang = -ang
		}
		wRe := math.Cos(ang)
		wIm := math.Sin(ang)
		half := length / 2
		for start := 0; start < n; start += length {
			curRe, curIm := 1.0, 0.0
			for k := 0; k < half; k++ {
				uRe, uIm := re[start+k], im[start+k]
				vRe := re[start+half+k]*curRe - im[start+half+k]*curIm
				vIm := re[start+half+k]*curIm + im[start+half+k]*curRe
				re[start+k] = uRe + vRe
				im[start+k] = uIm + vIm
				re[start+half+k] = uRe - vRe
				im[start+half+k] = uIm - vIm
				nextRe := curRe*wRe - curIm*wIm
				curIm = curRe*wIm + curIm*wRe
				curRe = nextRe
			}
		}
	}
}

// spectro ports demucs.spec.spectro for one channel. x has `length` samples
// (a multiple of hop). The result is the normalized STFT
// Z[k][t] = rfft(x * window)[k] / sqrt(nfft), with center=True reflect
// padding, giving frames = length/hop + 1 and freqs = nfft/2 + 1 bins.
func spectro(x []float32, length, nfft, hop int) (re, im []float32, frames int) {
	window := hannWindow(nfft)
	padded := reflectPadLeft(x, nfft/2)
	padded = reflectPadRight(padded, nfft/2)
	frames = (len(padded)-nfft)/hop + 1
	freqs := nfft/2 + 1
	scale := 1 / math.Sqrt(float64(nfft))
	re = make([]float32, freqs*frames)
	im = make([]float32, freqs*frames)
	fRe := make([]float64, nfft)
	fIm := make([]float64, nfft)
	for t := 0; t < frames; t++ {
		for i := 0; i < nfft; i++ {
			fRe[i] = float64(padded[t*hop+i]) * float64(window[i])
			fIm[i] = 0
		}
		fftInPlace(fRe, fIm, false)
		for k := 0; k < freqs; k++ {
			re[k*frames+t] = float32(fRe[k] * scale)
			im[k*frames+t] = float32(fIm[k] * scale)
		}
	}
	return re, im, frames
}

// ispectro ports demucs.spec.ispectro for one channel. re and im hold a
// complex spectrogram of [freqs][frames] with nfft = 2*freqs - 2. The result
// is the inverse STFT of `length` samples: torch.istft with center=True,
// hop_length and normalized=True, cropping to `length`.
func ispectro(re, im []float32, freqs, frames, hop, length int) []float32 {
	nfft := 2*freqs - 2
	window := hannWindow(nfft)
	fullLen := (frames-1)*hop + nfft
	out := make([]float64, fullLen)
	env := make([]float64, fullLen)
	fRe := make([]float64, nfft)
	fIm := make([]float64, nfft)
	// The stored transform is rfft(x*w)/sqrt(nfft); the inverse frame is
	//   x*w[n] = (1/sqrt(nfft)) * sum_k Z[k] * exp(2*pi*i*k*n/nfft)
	// with Z completed to the full spectrum by Hermitian symmetry.
	scale := 1 / math.Sqrt(float64(nfft))
	for t := 0; t < frames; t++ {
		for k := 0; k < nfft; k++ {
			kk := k
			sgn := 1.0
			if k > nfft/2 {
				kk = nfft - k
				sgn = -1.0
			}
			fRe[k] = scale * float64(re[kk*frames+t])
			fIm[k] = scale * sgn * float64(im[kk*frames+t])
		}
		fftInPlace(fRe, fIm, true)
		off := t * hop
		for n := 0; n < nfft; n++ {
			w := float64(window[n])
			out[off+n] += fRe[n] * w
			env[off+n] += w * w
		}
	}
	// torch.istft divides by the window envelope (zero where it vanished)
	// and removes the center padding, then crops to the requested length.
	for i := range out {
		if env[i] > 0 {
			out[i] /= env[i]
		} else {
			out[i] = 0
		}
	}
	start := nfft / 2
	end := start + length
	if end > fullLen {
		end = fullLen
	}
	res := make([]float32, end-start)
	for i := range res {
		res[i] = float32(out[start+i])
	}
	return res
}
