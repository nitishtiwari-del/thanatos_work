package demucs

import "math"

// fftPlan is an iterative radix-2 complex FFT for a fixed power of two size.
type fftPlan struct {
	n      int
	rev    []int
	cosTab []float64
	sinTab []float64
}

func isPowerOfTwo(n int) bool { return n > 0 && n&(n-1) == 0 }

func newFFTPlan(n int) *fftPlan {
	p := &fftPlan{n: n, rev: make([]int, n), cosTab: make([]float64, n/2), sinTab: make([]float64, n/2)}
	bits := 0
	for 1<<bits < n {
		bits++
	}
	for i := 0; i < n; i++ {
		r := 0
		for b := 0; b < bits; b++ {
			if i&(1<<b) != 0 {
				r |= 1 << (bits - 1 - b)
			}
		}
		p.rev[i] = r
	}
	for k := 0; k < n/2; k++ {
		angle := -2 * math.Pi * float64(k) / float64(n)
		p.cosTab[k] = math.Cos(angle)
		p.sinTab[k] = math.Sin(angle)
	}
	return p
}

// transform runs an in place forward FFT over re/im.
func (p *fftPlan) transform(re, im []float64) {
	n := p.n
	for i := 0; i < n; i++ {
		j := p.rev[i]
		if j > i {
			re[i], re[j] = re[j], re[i]
			im[i], im[j] = im[j], im[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		half := size / 2
		step := n / size
		for start := 0; start < n; start += size {
			for k := 0; k < half; k++ {
				wr := p.cosTab[k*step]
				wi := p.sinTab[k*step]
				i0 := start + k
				i1 := i0 + half
				tr := re[i1]*wr - im[i1]*wi
				ti := re[i1]*wi + im[i1]*wr
				re[i1] = re[i0] - tr
				im[i1] = im[i0] - ti
				re[i0] += tr
				im[i0] += ti
			}
		}
	}
}

// inverse runs an in place inverse FFT over re/im, scaled by 1/n.
func (p *fftPlan) inverse(re, im []float64) {
	for i := range im {
		im[i] = -im[i]
	}
	p.transform(re, im)
	inv := 1 / float64(p.n)
	for i := range re {
		re[i] *= inv
		im[i] *= -inv
	}
}
