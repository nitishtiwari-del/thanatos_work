package sanitizer

import "testing"

func TestIntSetBits(t *testing.T) {
	var s intSet
	if s.nextSetBit(0) != -1 {
		t.Fatal("empty nextSetBit")
	}
	if s.previousSetBit(100) != -1 {
		t.Fatal("empty previousSetBit")
	}
	for _, i := range []int{0, 1, 5, 63, 64, 65, 127, 128, 200} {
		s.set(i)
	}
	for _, i := range []int{0, 1, 5, 63, 64, 65, 127, 128, 200} {
		if !s.get(i) {
			t.Fatalf("bit %d not set", i)
		}
		if s.nextSetBit(i) != i {
			t.Fatalf("nextSetBit(%d) = %d", i, s.nextSetBit(i))
		}
		if s.previousSetBit(i) != i {
			t.Fatalf("previousSetBit(%d) = %d", i, s.previousSetBit(i))
		}
	}
	if s.nextSetBit(2) != 5 || s.nextSetBit(6) != 63 || s.nextSetBit(66) != 127 {
		t.Fatalf("nextSetBit gaps: %d %d %d", s.nextSetBit(2), s.nextSetBit(6), s.nextSetBit(66))
	}
	if s.previousSetBit(2) != 1 || s.previousSetBit(62) != 5 || s.previousSetBit(126) != 65 {
		t.Fatalf("previousSetBit gaps: %d %d %d", s.previousSetBit(2), s.previousSetBit(62), s.previousSetBit(126))
	}
	if s.previousSetBit(1000) != 200 {
		t.Fatalf("previousSetBit(1000) = %d", s.previousSetBit(1000))
	}
	if s.nextSetBit(201) != -1 {
		t.Fatal("nextSetBit past end")
	}
	s.clear(64)
	if s.get(64) || s.nextSetBit(64) != 65 || s.previousSetBit(64) != 63 {
		t.Fatal("clear")
	}
	if s.cardinality() != 8 {
		t.Fatalf("cardinality = %d", s.cardinality())
	}
	// Ranges.
	var r intSet
	r.setRange(3, 70, true)
	if !r.get(3) || !r.get(69) || r.get(2) || r.get(70) {
		t.Fatal("setRange")
	}
	r.clearRange(10, 20)
	if r.get(10) || r.get(19) || !r.get(9) || !r.get(20) {
		t.Fatal("clearRange")
	}
	// or and copy.
	var a, b intSet
	a.set(1)
	b.set(2)
	a.or(&b)
	if !a.get(1) || !a.get(2) {
		t.Fatal("or")
	}
	c := a.copy()
	c.clear(1)
	if !a.get(1) || c.get(1) {
		t.Fatal("copy")
	}
}
