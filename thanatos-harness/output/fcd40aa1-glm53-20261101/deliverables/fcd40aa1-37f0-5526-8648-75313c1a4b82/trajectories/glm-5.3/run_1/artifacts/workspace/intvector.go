// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause

package sanitize

// intVector is a ring buffer of ints, as the original's IntVector: prepending
// and removing from either end are cheap, which the tag balancer needs for the
// stack it pops from the top.
type intVector struct {
	contents []int
	left     int
	size     int
}

func (v *intVector) length() int { return v.size }

func (v *intVector) isEmpty() bool { return v.size == 0 }

func (v *intVector) get(i int) int {
	return v.contents[(i+v.left)%len(v.contents)]
}

func (v *intVector) set(i int, value int) {
	if i < 0 || i >= v.size {
		panic("Invalid index")
	}
	v.contents[(i+v.left)%len(v.contents)] = value
}

func (v *intVector) makeSpace() {
	bufsize := len(v.contents)
	if v.size == bufsize {
		newContents := make([]int, max(16, bufsize*2))
		for i, k := 0, v.left; i < v.size; i, k = i+1, k+1 {
			newContents[i] = v.contents[k%bufsize]
		}
		v.left = 0
		v.contents = newContents
	}
}

func (v *intVector) add(value int) {
	v.makeSpace()
	v.contents[(v.left+v.size)%len(v.contents)] = value
	v.size++
}

func (v *intVector) remove(i int) int {
	if i < 0 || i >= v.size {
		panic("Invalid index")
	}
	bufsize := len(v.contents)
	idx := (v.left + i) % bufsize
	result := v.contents[idx]

	nToShiftLeft := v.size - (i + 1)
	switch {
	case i == 0:
		v.left = (v.left + 1) % bufsize
	case i+1 == v.size:
		// do nothing
	case idx+nToShiftLeft < bufsize:
		// The items to shift do not wrap around the right of the buffer.
		copy(v.contents[idx:], v.contents[idx+1:idx+1+nToShiftLeft])
	default:
		// They do.
		itemShiftedAround := v.contents[0]
		right := (v.left + v.size) % bufsize
		if right > v.left {
			panic("Illegal state")
		}
		copy(v.contents[0:], v.contents[1:right])
		copy(v.contents[idx:], v.contents[idx+1:bufsize])
		v.contents[bufsize-1] = itemShiftedAround
	}
	v.size--
	return result
}

func (v *intVector) removeLast() int { return v.remove(v.size - 1) }

func (v *intVector) removeFirst() int { return v.remove(0) }

func (v *intVector) equals(o *intVector) bool {
	if v == o {
		return true
	}
	if v.size != o.size {
		return false
	}
	thisBufSize := len(v.contents)
	thatBufSize := len(o.contents)
	for i := 0; i < v.size; i++ {
		if v.contents[(v.left+i)%thisBufSize] != o.contents[(o.left+i)%thatBufSize] {
			return false
		}
	}
	return true
}

func (v *intVector) clear() {
	v.left, v.size = 0, 0
}

func (v *intVector) getLast() int { return v.get(v.size - 1) }

// lastIndexOf returns the index of the last value, or -1 if it is absent.
func (v *intVector) lastIndexOf(value int) int {
	if v.size != 0 {
		bufsize := len(v.contents)
		pos := (v.left + v.size) % bufsize
		for {
			pos--
			if pos < 0 {
				pos = bufsize - 1
			}
			if v.contents[pos] == value {
				return (pos - v.left + bufsize) % bufsize
			}
			if pos == v.left {
				break
			}
		}
	}
	return -1
}
