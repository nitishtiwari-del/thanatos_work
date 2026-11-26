package demucs

import "math"

// The sinc resampler used by demucs.audio.convert_audio, ported from
// julius.resample.ResampleFrac.
const (
	resampleZeros   = 24
	resampleRolloff = 0.945
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func sinc(x float64) float64 {
	if x == 0 {
		return 1
	}
	return math.Sin(x) / x
}

// resampleKernels builds one kernel per output phase.
func resampleKernels(oldSR, newSR int) ([][]float32, int) {
	sr := float64(oldSR)
	if newSR < oldSR {
		sr = float64(newSR)
	}
	sr *= resampleRolloff
	width := int(math.Ceil(resampleZeros * float64(oldSR) / sr))
	size := 2*width + oldSR
	kernels := make([][]float32, newSR)
	for i := 0; i < newSR; i++ {
		kernel := make([]float32, size)
		var sum float64
		values := make([]float64, size)
		for j := 0; j < size; j++ {
			idx := float64(j - width)
			t := (-float64(i)/float64(newSR) + idx/float64(oldSR)) * sr
			if t < -resampleZeros {
				t = -resampleZeros
			}
			if t > resampleZeros {
				t = resampleZeros
			}
			t *= math.Pi
			window := math.Cos(t / resampleZeros / 2)
			window *= window
			values[j] = sinc(t) * window
			sum += values[j]
		}
		for j := range kernel {
			kernel[j] = float32(values[j] / sum)
		}
		kernels[i] = kernel
	}
	return kernels, width
}

// Resample converts a signal from one sample rate to another with the sinc
// interpolation filter used by demucs. The input is returned unchanged when
// both rates are equal.
func Resample(x []float32, from, to int) []float32 {
	if from == to || len(x) == 0 {
		return x
	}
	if from <= 0 || to <= 0 {
		return x
	}
	g := gcd(from, to)
	oldSR, newSR := from/g, to/g
	kernels, width := resampleKernels(oldSR, newSR)
	length := len(x)

	padded := make([]float32, width+length+width+oldSR)
	for i := 0; i < width; i++ {
		padded[i] = x[0]
	}
	copy(padded[width:], x)
	for i := width + length; i < len(padded); i++ {
		padded[i] = x[length-1]
	}

	size := 2*width + oldSR
	positions := (len(padded)-size)/oldSR + 1
	outLen := int(math.Ceil(float64(newSR) * float64(length) / float64(oldSR)))
	out := make([]float32, positions*newSR)
	parallelFor(positions, func(start, end int) {
		for p := start; p < end; p++ {
			window := padded[p*oldSR : p*oldSR+size]
			for i, kernel := range kernels {
				out[p*newSR+i] = dot(kernel, window)
			}
		}
	})
	if outLen > len(out) {
		outLen = len(out)
	}
	return out[:outLen]
}

// ResampleChannels resamples every channel of a multi channel signal.
func ResampleChannels(x [][]float32, from, to int) [][]float32 {
	if from == to {
		return x
	}
	out := make([][]float32, len(x))
	for i, channel := range x {
		out[i] = Resample(channel, from, to)
	}
	return out
}
