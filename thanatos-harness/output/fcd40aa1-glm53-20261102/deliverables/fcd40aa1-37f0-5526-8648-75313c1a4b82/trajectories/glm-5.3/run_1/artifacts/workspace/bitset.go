// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause

package htmlsanitizer

import "math/bits"

// bitSet is a set of non-negative integers, mirroring the subset of
// java.util.BitSet that the original library uses.  It grows as needed, and
// bits beyond its end are clear.
type bitSet struct {
	words []uint64
}

func newBitSet(initialBits int) *bitSet {
	n := (initialBits + 63) / 64
	if n < 1 {
		n = 1
	}
	return &bitSet{words: make([]uint64, n)}
}

func (b *bitSet) get(bit int) bool {
	if bit < 0 {
		panic("bit index out of range")
	}
	i := bit >> 6
	if i >= len(b.words) {
		return false
	}
	return b.words[i]&(1<<(bit&0x3f)) != 0
}

func (b *bitSet) set(bit int) {
	i := bit >> 6
	for i >= len(b.words) {
		b.words = append(b.words, 0)
	}
	b.words[i] |= 1 << (bit & 0x3f)
}

// setBit sets or clears the bit at index bit.
func (b *bitSet) setBit(bit int, value bool) {
	if value {
		b.set(bit)
	} else {
		b.clear(bit)
	}
}

func (b *bitSet) clear(bit int) {
	i := bit >> 6
	if i < len(b.words) {
		b.words[i] &^= 1 << (bit & 0x3f)
	}
}

// clearRange clears the bits from fromIndex (inclusive) to toIndex
// (exclusive).
func (b *bitSet) clearRange(fromIndex, toIndex int) {
	if fromIndex < 0 || toIndex < fromIndex {
		panic("bit index out of range")
	}
	for i := fromIndex; i < toIndex; i++ {
		b.clear(i)
	}
}

func (b *bitSet) isEmpty() bool {
	for _, w := range b.words {
		if w != 0 {
			return false
		}
	}
	return true
}

// clear clears every bit.
// clone returns an independent copy of the set.
func (b *bitSet) clone() *bitSet {
	words := make([]uint64, len(b.words))
	copy(words, b.words)
	return &bitSet{words: words}
}

// clearAll clears every bit.
func (b *bitSet) clearAll() {
	for i := range b.words {
		b.words[i] = 0
	}
}

// cardinality returns the number of bits set.
func (b *bitSet) cardinality() int {
	count := 0
	for _, w := range b.words {
		count += bits.OnesCount64(w)
	}
	return count
}

// length returns the index of the highest set bit plus one, or zero when the
// set is empty.
func (b *bitSet) length() int {
	for i := len(b.words) - 1; i >= 0; i-- {
		if b.words[i] != 0 {
			return i*64 + 64 - leadingZeros64(b.words[i])
		}
	}
	return 0
}

func leadingZeros64(x uint64) int {
	n := 0
	for x&0x8000000000000000 == 0 && n < 64 {
		x <<= 1
		n++
	}
	return n
}

// nextSetBit returns the index of the first set bit at or greater than
// fromIndex, or -1 if there is none.
func (b *bitSet) nextSetBit(fromIndex int) int {
	if fromIndex < 0 {
		panic("bit index out of range")
	}
	i := fromIndex >> 6
	if i >= len(b.words) {
		return -1
	}
	// Mask off the bits below fromIndex in the first word.
	words := b.words[i:]
	remainder := fromIndex & 0x3f
	word := words[0] & (^uint64(0) << remainder)
	for j := 0; j < len(words); j++ {
		if j > 0 {
			word = words[j]
		}
		if word != 0 {
			return (i+j)*64 + trailingZeros64(word)
		}
	}
	return -1
}

// previousSetBit returns the index of the nearest set bit at or below
// fromIndex, or -1 if there is none.
func (b *bitSet) previousSetBit(fromIndex int) int {
	if fromIndex < -1 {
		panic("bit index out of range")
	}
	if fromIndex < 0 {
		return -1
	}
	i := fromIndex >> 6
	if i >= len(b.words) {
		i = len(b.words) - 1
	}
	remainder := fromIndex & 0x3f
	word := b.words[i] & (^uint64(0) >> (63 - remainder))
	for j := i; j >= 0; j-- {
		if j < i {
			word = b.words[j]
		}
		if word != 0 {
			return j*64 + (63 - leadingZeros64(word))
		}
	}
	return -1
}

func trailingZeros64(x uint64) int {
	if x == 0 {
		return 64
	}
	n := 0
	for x&1 == 0 {
		x >>= 1
		n++
	}
	return n
}
