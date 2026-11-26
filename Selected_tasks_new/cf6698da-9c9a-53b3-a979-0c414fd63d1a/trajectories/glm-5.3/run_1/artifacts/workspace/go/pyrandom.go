package demucs

import "math/bits"

// pyRandom is a faithful port of the CPython `random.Random` Mersenne Twister
// generator, as used by demucs.apply to draw the shift offsets of the "shift
// trick". Seeding and drawing match Python's random.seed(int) and
// random.randint(a, b) bit for bit, so that a given seed reproduces the exact
// same shifts as the reference implementation.

const (
	mtN       = 624
	mtM       = 397
	mtMatrixA = 0x9908b0df
	mtUpper   = 0x80000000
	mtLower   = 0x7fffffff
)

type pyRandom struct {
	state [mtN]uint32
	index int
}

func newPyRandom(seed int64) *pyRandom {
	r := &pyRandom{}
	r.Seed(seed)
	return r
}

// Seed mirrors CPython random_seed: the absolute value of the integer is split
// into 32 bit little endian words used as the init_by_array key.
func (r *pyRandom) Seed(seed int64) {
	n := seed
	if n < 0 {
		n = -n
	}
	// |seed| as unsigned 32-bit little-endian words (at least one word).
	var key []uint32
	if n == 0 {
		key = []uint32{0}
	} else {
		u := uint64(n)
		for u != 0 {
			key = append(key, uint32(u&0xffffffff))
			u >>= 32
		}
	}
	r.initByArray(key)
}

func (r *pyRandom) initGenrand(s uint32) {
	r.state[0] = s
	for i := 1; i < mtN; i++ {
		r.state[i] = 1812433253*(r.state[i-1]^(r.state[i-1]>>30)) + uint32(i)
	}
	r.index = mtN
}

func (r *pyRandom) initByArray(key []uint32) {
	r.initGenrand(19650218)
	i, j := 1, 0
	k := mtN
	if len(key) > k {
		k = len(key)
	}
	for ; k > 0; k-- {
		prev := r.state[i-1]
		r.state[i] = (r.state[i] ^ ((prev ^ (prev >> 30)) * 1664525)) + key[j] + uint32(j)
		i++
		j++
		if i >= mtN {
			r.state[0] = r.state[mtN-1]
			i = 1
		}
		if j >= len(key) {
			j = 0
		}
	}
	for k = mtN - 1; k > 0; k-- {
		prev := r.state[i-1]
		r.state[i] = (r.state[i] ^ ((prev ^ (prev >> 30)) * 1566083941)) - uint32(i)
		i++
		if i >= mtN {
			r.state[0] = r.state[mtN-1]
			i = 1
		}
	}
	r.state[0] = mtUpper
	r.index = mtN
}

func (r *pyRandom) generate() {
	for i := 0; i < mtN; i++ {
		y := (r.state[i] & mtUpper) | (r.state[(i+1)%mtN] & mtLower)
		next := r.state[(i+mtM)%mtN] ^ (y >> 1)
		if y&1 != 0 {
			next ^= mtMatrixA
		}
		r.state[i] = next
	}
	r.index = 0
}

// Next returns the next tempered 32 bit output.
func (r *pyRandom) Next() uint32 {
	if r.index >= mtN {
		r.generate()
	}
	y := r.state[r.index]
	r.index++
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18
	return y
}

// getrandbits mirrors CPython Random.getrandbits for k <= 32.
func (r *pyRandom) getrandbits(k int) uint32 {
	return r.Next() >> (32 - k)
}

// RandBelow mirrors CPython Random._randbelow_with_getrandbits.
func (r *pyRandom) RandBelow(n int) int {
	if n <= 0 {
		return 0
	}
	k := bits.Len(uint(n))
	v := r.getrandbits(k)
	for int(v) >= n {
		v = r.getrandbits(k)
	}
	return int(v)
}

// Randint mirrors CPython Random.randint(a, b), i.e. a uniform integer in [a, b].
func (r *pyRandom) Randint(a, b int) int {
	return a + r.RandBelow(b-a+1)
}
