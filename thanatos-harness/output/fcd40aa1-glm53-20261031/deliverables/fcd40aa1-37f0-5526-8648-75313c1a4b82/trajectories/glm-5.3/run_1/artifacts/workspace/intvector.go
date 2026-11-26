package sanitizer

import "strings"

// An intVector is a vector of integers that can be indexed, appended to, and
// have entries removed from either end cheaply.
//
// This is the original's IntVector, a ring buffer, kept because the tag
// balancer uses it for a stack that it removes from both ends.
type intVector struct {
	// contents is the ring buffer.  Entry i lives at
	// contents[(left+i) % len(contents)].
	contents []int
	left     int
	n        int
}

func (v *intVector) size() int { return v.n }

func (v *intVector) isEmpty() bool { return v.n == 0 }

func (v *intVector) get(i int) int {
	return v.contents[(i+v.left)%len(v.contents)]
}

func (v *intVector) set(i, value int) {
	if i < 0 || i >= v.n {
		panic("Invalid index")
	}
	v.contents[(i+v.left)%len(v.contents)] = value
}

// makeSpace grows the buffer when it is full.
func (v *intVector) makeSpace() {
	bufsize := len(v.contents)
	if v.n == bufsize {
		newContents := make([]int, maxInt(16, bufsize*2))
		for i, k := 0, v.left; i < v.n; i, k = i+1, k+1 {
			newContents[i] = v.contents[k%bufsize]
		}
		v.left = 0
		v.contents = newContents
	}
}

func (v *intVector) add(value int) {
	if len(v.contents) == 0 {
		v.contents = make([]int, 16)
	}
	v.makeSpace()
	v.contents[(v.left+v.n)%len(v.contents)] = value
	v.n++
}

func (v *intVector) remove(i int) int {
	if i < 0 || i >= v.n {
		panic("Invalid index")
	}
	bufsize := len(v.contents)
	idx := (v.left + i) % bufsize
	result := v.contents[idx]

	nToShiftLeft := v.n - (i + 1)
	switch {
	case i == 0:
		v.left = (v.left + 1) % bufsize
	case i+1 == v.n:
		// do nothing
	case idx+nToShiftLeft < bufsize:
		// The items to shift do not wrap around the right of the buffer.
		copy(v.contents[idx:], v.contents[idx+1:idx+1+nToShiftLeft])
	default:
		// They do.
		itemShiftedAround := v.contents[0]
		right := (v.left + v.n) % bufsize
		if right > v.left {
			panic("Illegal state")
		}
		copy(v.contents[0:], v.contents[1:right])
		copy(v.contents[idx:], v.contents[idx+1:bufsize])
		v.contents[bufsize-1] = itemShiftedAround
	}
	v.n--
	return result
}

func (v *intVector) removeLast() int { return v.remove(v.n - 1) }

func (v *intVector) removeFirst() int { return v.remove(0) }

func (v *intVector) equals(other *intVector) bool {
	if v == other {
		return true
	}
	if v.n != other.n {
		return false
	}
	thisBufSize := len(v.contents)
	thatBufSize := len(other.contents)
	for i, j := v.left, other.left; i < v.n; i, j = i+1, j+1 {
		if v.contents[i%thisBufSize] != other.contents[j%thatBufSize] {
			return false
		}
	}
	return true
}

func (v *intVector) clear() {
	v.left, v.n = 0, 0
}

func (v *intVector) getLast() int {
	return v.get(v.n - 1)
}

func (v *intVector) lastIndexOf(value int) int {
	if v.n != 0 {
		bufsize := len(v.contents)
		pos := (v.left + v.n) % bufsize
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

func (v *intVector) String() string {
	var sb strings.Builder
	sb.WriteByte('[')
	bufsize := len(v.contents)
	for i := 0; i < v.n; i++ {
		if i != 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(itoa(v.contents[(i+v.left)%bufsize]))
	}
	sb.WriteByte(']')
	return sb.String()
}

// maxInt returns the larger of a and b.
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// minInt returns the smaller of a and b.
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// maxIntValue is the largest value an int can hold, the original's
// Integer.MAX_VALUE.
const maxIntValue = int(^uint(0) >> 1)
