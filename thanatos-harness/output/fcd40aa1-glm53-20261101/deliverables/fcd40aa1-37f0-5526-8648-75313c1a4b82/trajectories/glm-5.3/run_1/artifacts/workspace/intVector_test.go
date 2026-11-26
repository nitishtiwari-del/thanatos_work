package sanitize

import (
	"strconv"
	"testing"
)

// jArrayListString writes the contents the way the original's ArrayList.toString
// did, "[1, 2, 3]", which the original compared with IntVector's own.
func jArrayListString(values []int) string {
	s := "["
	for i, v := range values {
		if i != 0 {
			s += ", "
		}
		s += strconv.Itoa(v)
	}
	return s + "]"
}

// intVectorString writes the contents of a vector the way the original's
// IntVector.toString did, which is the same as an ArrayList's.
func intVectorString(v *intVector) string {
	values := make([]int, 0, v.length())
	for i := 0; i < v.length(); i++ {
		values = append(values, v.get(i))
	}
	return jArrayListString(values)
}

func TestIntVector(t *testing.T) {
	r := newJRandom(0)
	iv := &intVector{}
	var ad []int
	for i := 0; i < 200000; i++ {
		switch r.NextInt(4) {
		case 0:
			el := r.NextIntAny()
			iv.add(el)
			ad = append(ad, el)
		case 1:
			if len(ad) == 0 {
				assertTrue(t, iv.isEmpty())
			} else {
				ix := r.NextInt(len(ad))
				el1 := ad[ix]
				ad = append(ad[:ix], ad[ix+1:]...)
				el0 := iv.remove(ix)
				assertEq(t, el0, el1)
			}
		case 2, 3:
			if len(ad) == 0 {
				assertTrue(t, iv.isEmpty())
			} else {
				ix := r.NextInt(len(ad))
				el0 := iv.get(ix)
				assertEq(t, el0, ad[ix])
			}
		}
	}
	assertEq(t, intVectorString(iv), jArrayListString(ad))
}

func TestLastIndexOf(t *testing.T) {
	v := &intVector{}
	for i := 0; i < 30; i++ {
		v.add(i)
	}
	for i := 0; i < 10; i++ {
		v.remove(0)
	}
	for i := 0; i < 11; i++ {
		v.add(i)
	}

	// State should now be [10 .. 29, 0 .. 10]
	// for indices         [0 .. 19, 20 .. 30]
	assertEq(t, v.length(), 31)
	contentsLastOrNeg1 := []int{
		-1, // 10 appears at end too
		11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
		21, 22, 23, 24, 25, 26, 27, 28, 29, 0,
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
	}
	for i, val := range contentsLastOrNeg1 {
		if val == -1 {
			continue
		}
		assertEq(t, v.lastIndexOf(val), i)
	}
}
