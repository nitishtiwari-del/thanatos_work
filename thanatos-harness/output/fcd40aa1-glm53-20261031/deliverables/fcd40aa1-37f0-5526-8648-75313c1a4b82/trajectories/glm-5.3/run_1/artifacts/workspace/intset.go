package sanitizer

// An intSet is a set of non-negative integers, as a bit set.
//
// This is what the original used a java.util.BitSet for, and it keeps the same
// interface so that the code that uses it reads the same.
type intSet struct {
	// bits[i>>6] holds bit i&0x3f.
	bits []uint64
}

// get reports whether i is in the set.
func (s *intSet) get(i int) bool {
	w := i >> 6
	if w >= len(s.bits) {
		return false
	}
	return s.bits[w]&(1<<uint(i&0x3f)) != 0
}

// set adds i to the set.
func (s *intSet) set(i int) { s.setBit(i, true) }

// clear removes i from the set.
func (s *intSet) clear(i int) { s.setBit(i, false) }

// setBit adds i to the set when value, and removes it otherwise.
func (s *intSet) setBit(i int, value bool) {
	if i < 0 {
		return
	}
	w := i >> 6
	if value {
		for w >= len(s.bits) {
			s.bits = append(s.bits, 0)
		}
		s.bits[w] |= 1 << uint(i&0x3f)
	} else if w < len(s.bits) {
		s.bits[w] &^= 1 << uint(i&0x3f)
	}
}

// setRange sets every bit in [from, to) to value.
func (s *intSet) setRange(from, to int, value bool) {
	for i := from; i < to; i++ {
		s.setBit(i, value)
	}
}

// clearRange clears every bit in [from, to).
func (s *intSet) clearRange(from, to int) {
	if from >= to {
		return
	}
	// Optimize the whole words, which is what the caller of this with a range
	// that covers a run of entries cares about.
	w := from >> 6
	last := (to - 1) >> 6
	if w == last {
		mask := (uint64(1)<<uint(to-from) - 1) << uint(from&0x3f)
		if w < len(s.bits) {
			s.bits[w] &^= mask
		}
		return
	}
	for i := from; i < to; i++ {
		s.setBit(i, false)
	}
}

// clear removes every bit.
func (s *intSet) clearAll() {
	for i := range s.bits {
		s.bits[i] = 0
	}
}

// isEmpty reports whether no bit is set.
func (s *intSet) isEmpty() bool {
	for _, w := range s.bits {
		if w != 0 {
			return false
		}
	}
	return true
}

// cardinality returns the number of bits set.
func (s *intSet) cardinality() int {
	n := 0
	for _, w := range s.bits {
		for ; w != 0; w &= w - 1 {
			n++
		}
	}
	return n
}

// nextSetBit returns the first set bit at or after from, or -1 if there is
// none.
func (s *intSet) nextSetBit(from int) int {
	if from < 0 {
		from = 0
	}
	w := from >> 6
	if w >= len(s.bits) {
		return -1
	}
	word := s.bits[w] & (^uint64(0) << uint(from&0x3f))
	for {
		if word != 0 {
			return w<<6 + trailingZeros(word)
		}
		w++
		if w >= len(s.bits) {
			return -1
		}
		word = s.bits[w]
	}
}

// previousSetBit returns the last set bit at or before from, or -1 if there is
// none.
func (s *intSet) previousSetBit(from int) int {
	if from < 0 {
		return -1
	}
	last := len(s.bits)<<6 - 1
	if from > last {
		from = last
	}
	if from < 0 {
		return -1
	}
	w := from >> 6
	if w >= len(s.bits) {
		return -1
	}
	// Ignore the bits above from in the first word.
	lo := uint(from) & 0x3f
	word := s.bits[w] & ((uint64(1) << (lo + 1)) - 1)
	for word == 0 {
		if w == 0 {
			return -1
		}
		w--
		word = s.bits[w]
	}
	return w<<6 + highestSetBit(word)
}

// highestSetBit returns the index of the highest set bit of w, which must not be
// zero.
func highestSetBit(w uint64) int {
	n := 0
	if w >= 1<<32 {
		n += 32
		w >>= 32
	}
	if w >= 1<<16 {
		n += 16
		w >>= 16
	}
	if w >= 1<<8 {
		n += 8
		w >>= 8
	}
	if w >= 1<<4 {
		n += 4
		w >>= 4
	}
	if w >= 1<<2 {
		n += 2
		w >>= 2
	}
	if w >= 1<<1 {
		n++
		w >>= 1
	}
	return n
}

// length returns an upper bound on the highest bit that could be set, which the
// original's BitSet got from its size.
func (s *intSet) length() int {
	return len(s.bits) << 6
}

// trailingZeros returns the index of the lowest set bit of w, which must not
// be zero.
func trailingZeros(w uint64) int {
	n := 0
	if w&0xffffffff == 0 {
		n += 32
		w >>= 32
	}
	if w&0xffff == 0 {
		n += 16
		w >>= 16
	}
	if w&0xff == 0 {
		n += 8
		w >>= 8
	}
	if w&0xf == 0 {
		n += 4
		w >>= 4
	}
	if w&0x3 == 0 {
		n += 2
		w >>= 2
	}
	if w&0x1 == 0 {
		n++
	}
	return n
}

// copy returns an independent copy of the set.
func (s *intSet) copy() *intSet {
	c := &intSet{bits: make([]uint64, len(s.bits))}
	copy(c.bits, s.bits)
	return c
}

// or sets every bit that is in other.
func (s *intSet) or(other *intSet) {
	for len(s.bits) < len(other.bits) {
		s.bits = append(s.bits, 0)
	}
	for i, w := range other.bits {
		s.bits[i] |= w
	}
}
