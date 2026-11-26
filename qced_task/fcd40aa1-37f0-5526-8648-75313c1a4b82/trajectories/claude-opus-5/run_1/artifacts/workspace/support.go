// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
// FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitizer

import (
	"strconv"
	"unicode/utf8"
)

// intVector is a growable list of ints with the operations the tag balancer
// needs: a stack at one end and removal from the middle.
type intVector struct {
	contents []int
}

// size is the number of elements in the vector.
func (v *intVector) size() int { return len(v.contents) }

// isEmpty reports whether the vector has no elements.
func (v *intVector) isEmpty() bool { return len(v.contents) == 0 }

// get returns the element at i.
func (v *intVector) get(i int) int { return v.contents[i] }

// set stores value at i.
func (v *intVector) set(i, value int) {
	if i < 0 || i >= len(v.contents) {
		panic("invalid index")
	}
	v.contents[i] = value
}

// add appends value.
func (v *intVector) add(value int) {
	v.contents = append(v.contents, value)
}

// remove removes and returns the element at i.
func (v *intVector) remove(i int) int {
	if i < 0 || i >= len(v.contents) {
		panic("invalid index")
	}
	result := v.contents[i]
	v.contents = append(v.contents[:i], v.contents[i+1:]...)
	return result
}

// removeLast removes and returns the last element.
func (v *intVector) removeLast() int { return v.remove(len(v.contents) - 1) }

// removeFirst removes and returns the first element.
func (v *intVector) removeFirst() int { return v.remove(0) }

// clear removes every element.
func (v *intVector) clear() { v.contents = v.contents[:0] }

// getLast returns the last element.
func (v *intVector) getLast() int { return v.contents[len(v.contents)-1] }

// lastIndexOf returns the index of the last element equal to value, or -1.
func (v *intVector) lastIndexOf(value int) int {
	for i := len(v.contents) - 1; i >= 0; i-- {
		if v.contents[i] == value {
			return i
		}
	}
	return -1
}

// equals reports whether the two vectors hold the same elements in the same
// order.
func (v *intVector) equals(other *intVector) bool {
	if v == other {
		return true
	}
	if other == nil || len(v.contents) != len(other.contents) {
		return false
	}
	for i, x := range v.contents {
		if x != other.contents[i] {
			return false
		}
	}
	return true
}

// String formats the vector like a list of its elements.
func (v *intVector) String() string {
	out := make([]byte, 0, 2+3*len(v.contents))
	out = append(out, '[')
	for i, x := range v.contents {
		if i != 0 {
			out = append(out, ',', ' ')
		}
		out = strconv.AppendInt(out, int64(x), 10)
	}
	return string(append(out, ']'))
}

// textBuffer is a growable buffer of UTF-8 text that can be read, rewritten
// and truncated, which the CSS lexer and the styling policy both need.
type textBuffer struct {
	bytes []byte
}

// length is the number of bytes in the buffer.
func (b *textBuffer) length() int { return len(b.bytes) }

// setLength truncates the buffer to n bytes.
func (b *textBuffer) setLength(n int) { b.bytes = b.bytes[:n] }

// charAt returns the byte at i.
func (b *textBuffer) charAt(i int) byte { return b.bytes[i] }

// setCharAt stores the byte at i.
func (b *textBuffer) setCharAt(i int, ch byte) { b.bytes[i] = ch }

// appendByte appends one byte.
func (b *textBuffer) appendByte(ch byte) { b.bytes = append(b.bytes, ch) }

// appendString appends the text.
func (b *textBuffer) appendString(s string) { b.bytes = append(b.bytes, s...) }

// appendCodePoint appends the UTF-8 encoding of the code point.
func (b *textBuffer) appendCodePoint(codepoint rune) {
	b.bytes = utf8.AppendRune(b.bytes, codepoint)
}

// endsWithByte reports whether the buffer ends with ch.
func (b *textBuffer) endsWithByte(ch byte) bool {
	return len(b.bytes) != 0 && b.bytes[len(b.bytes)-1] == ch
}

// String returns the text in the buffer.
func (b *textBuffer) String() string { return string(b.bytes) }

// substring returns the text between the two byte offsets.
func (b *textBuffer) substring(start, end int) string { return string(b.bytes[start:end]) }

// bitSet is a set of small non-negative integers.
type bitSet struct {
	words []uint64
}

// set adds i to the set.
func (b *bitSet) set(i int) {
	word := i >> 6
	for len(b.words) <= word {
		b.words = append(b.words, 0)
	}
	b.words[word] |= 1 << (uint(i) & 63)
}

// setTo adds i to or removes i from the set.
func (b *bitSet) setTo(i int, value bool) {
	if value {
		b.set(i)
	} else {
		b.clear(i)
	}
}

// clear removes i from the set.
func (b *bitSet) clear(i int) {
	if word := i >> 6; word < len(b.words) {
		b.words[word] &= ^(1 << (uint(i) & 63))
	}
}

// clearRange removes from the set every member that is at least from and
// less than to.
func (b *bitSet) clearRange(from, to int) {
	for i := from; i < to; i++ {
		b.clear(i)
	}
}

// clearAll empties the set.
func (b *bitSet) clearAll() {
	for i := range b.words {
		b.words[i] = 0
	}
}

// get reports whether i is in the set.
func (b *bitSet) get(i int) bool {
	word := i >> 6
	return word >= 0 && word < len(b.words) && b.words[word]&(1<<(uint(i)&63)) != 0
}

// isEmpty reports whether the set has no members.
func (b *bitSet) isEmpty() bool {
	for _, w := range b.words {
		if w != 0 {
			return false
		}
	}
	return true
}

// nextSetBit returns the smallest member that is at least from, or -1.
func (b *bitSet) nextSetBit(from int) int {
	if from < 0 {
		from = 0
	}
	for i := from; i < len(b.words)<<6; i++ {
		if b.get(i) {
			return i
		}
	}
	return -1
}

// previousSetBit returns the largest member that is at most from, or -1.
func (b *bitSet) previousSetBit(from int) int {
	if from >= len(b.words)<<6 {
		from = len(b.words)<<6 - 1
	}
	for i := from; i >= 0; i-- {
		if b.get(i) {
			return i
		}
	}
	return -1
}

// length is one past the largest member, or zero when the set is empty.
func (b *bitSet) length() int {
	return b.previousSetBit(len(b.words)<<6-1) + 1
}
