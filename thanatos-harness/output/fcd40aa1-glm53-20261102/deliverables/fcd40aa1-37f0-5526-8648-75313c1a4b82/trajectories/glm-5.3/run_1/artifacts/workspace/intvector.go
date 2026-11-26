// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause

package htmlsanitizer

// intVector is an ordered list of element indices, mirroring IntVector of the
// original.
type intVector struct {
	contents []int
}

func (v *intVector) size() int { return len(v.contents) }

func (v *intVector) isEmpty() bool { return len(v.contents) == 0 }

func (v *intVector) get(i int) int { return v.contents[i] }

func (v *intVector) set(i, value int) {
	if i < 0 || i >= len(v.contents) {
		panic("Invalid index")
	}
	v.contents[i] = value
}

func (v *intVector) add(value int) { v.contents = append(v.contents, value) }

// remove removes the value at index i, shifting the values after it left, and
// returns it.
func (v *intVector) remove(i int) int {
	if i < 0 || i >= len(v.contents) {
		panic("Invalid index")
	}
	result := v.contents[i]
	copy(v.contents[i:], v.contents[i+1:])
	v.contents = v.contents[:len(v.contents)-1]
	return result
}

func (v *intVector) removeLast() int { return v.remove(len(v.contents) - 1) }

func (v *intVector) removeFirst() int { return v.remove(0) }

func (v *intVector) clear() { v.contents = v.contents[:0] }

func (v *intVector) getLast() int { return v.contents[len(v.contents)-1] }

// equal reports whether v and o hold the same values in the same order.
func (v *intVector) equal(o *intVector) bool {
	if len(v.contents) != len(o.contents) {
		return false
	}
	for i := range v.contents {
		if v.contents[i] != o.contents[i] {
			return false
		}
	}
	return true
}

func (v *intVector) lastIndexOf(value int) int {
	for i := len(v.contents) - 1; i >= 0; i-- {
		if v.contents[i] == value {
			return i
		}
	}
	return -1
}
