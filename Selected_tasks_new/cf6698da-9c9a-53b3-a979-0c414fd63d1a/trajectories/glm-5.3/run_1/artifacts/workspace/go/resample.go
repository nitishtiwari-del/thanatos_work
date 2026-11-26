package demucs

import "math"

// This file ports the julius sinc resampler that demucs.api.Separator uses to
// bring audio in and out of the model sample rate (julius.resample_frac).
//
// The resampler is a windowed sinc filter: the cutoff is the Nyquist frequency
// of the lower of the two rates, scaled by the rolloff factor (0.945), the
// kernel keeps `zeros` (24) zero crossings on each side and is windowed by a
// symmetric Hann window. Samples outside the input read as zeros and the
// output length is ceil(input * new / old), as in the reference.

const (
	resampleZeros   = 24
	resampleRolloff = 0.945
)

func gcdInt(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

// resampleKernel holds the precomputed polyphase filter for one rate change.
type resampleKernel struct {
	// weights[p][j] is the weight of tap j for the output phase p.
	weights [][]float32
	// offsets[p] is the index in the input of the first tap for phase p.
	offsets []int
	// phase[p] is the position of the output sample, in input samples.
	phase []float64
	taps  int
	from  int
	to    int
}

func newResampleKernel(from, to, length int) *resampleKernel {
	k := &resampleKernel{from: from, to: to}
	// Cutoff in cycles per input sample.
	fc := resampleRolloff / 2
	if from > to {
		fc *= float64(to) / float64(from)
	}
	// Half width in input samples: `zeros` zero crossings of the sinc.
	w := float64(resampleZeros) / (2 * fc)
	taps := int(2*math.Ceil(w)) + 2
	k.taps = taps
	k.weights = make([][]float32, to)
	k.offsets = make([]int, to)
	k.phase = make([]float64, to)
	for p := 0; p < to; p++ {
		pos := float64(p) * float64(from) / float64(to)
		k.phase[p] = pos
		base := int(math.Floor(pos - w))
		k.offsets[p] = base
		ws := make([]float32, taps)
		gain := 0.0
		for j := 0; j < taps; j++ {
			t := float64(base+j) - pos
			if t <= -w || t >= w {
				continue
			}
			var s float64
			if t == 0 {
				s = 1
			} else {
				s = math.Sin(math.Pi*2*fc*t) / (math.Pi * 2 * fc * t)
			}
			win := 0.5 * (1 + math.Cos(math.Pi*t/w))
			v := 2 * fc * s * win
			ws[j] = float32(v)
			gain += v
		}
		k.weights[p] = ws
		_ = gain
	}
	return k
}

// Resample resamples x from the `from` sample rate to the `to` sample rate,
// porting julius.resample_frac. Resampling to the same rate returns the input
// unchanged.
func Resample(x []float32, from, to int) []float32 {
	if from == to {
		return x
	}
	if from <= 0 || to <= 0 {
		return nil
	}
	g := gcdInt(from, to)
	rf, rt := from/g, to/g
	if rf == rt {
		return x
	}
	outLen := (len(x)*rt + rf - 1) / rf
	if outLen <= 0 {
		return []float32{}
	}
	k := newResampleKernel(rf, rt, len(x))
	out := make([]float32, outLen)
	for n := 0; n < outLen; n++ {
		p := n % rt
		base := (n/rt)*rf + k.offsets[p]
		ws := k.weights[p]
		var acc float64
		for j := 0; j < k.taps; j++ {
			idx := base + j
			if idx < 0 || idx >= len(x) {
				continue
			}
			acc += float64(x[idx]) * float64(ws[j])
		}
		out[n] = float32(acc)
	}
	return out
}

// ResampleChannels resamples each channel of x (indexed [channel][sample])
// from the `from` sample rate to the `to` sample rate.
func ResampleChannels(x [][]float32, from, to int) [][]float32 {
	if from == to {
		return x
	}
	out := make([][]float32, len(x))
	for i, c := range x {
		out[i] = Resample(c, from, to)
	}
	return out
}
