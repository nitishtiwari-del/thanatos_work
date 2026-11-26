package sanitizer

import "testing"

func TestIntVectorBasics(t *testing.T) {
	var v intVector
	for i := 0; i < 100; i++ {
		v.add(i)
	}
	if v.size() != 100 {
		t.Fatalf("size = %d, want 100", v.size())
	}
	for i := 0; i < 100; i++ {
		if got := v.get(i); got != i {
			t.Fatalf("get(%d) = %d", i, got)
		}
	}
	// Remove from the middle repeatedly.
	for i := 0; i < 20; i++ {
		if got := v.remove(10); got != 10+i {
			t.Fatalf("remove(10) = %d, want %d", got, 10+i)
		}
	}
	if v.size() != 80 {
		t.Fatalf("size = %d, want 80", v.size())
	}
	if v.get(0) != 0 || v.get(79) != 99 {
		t.Fatalf("contents wrong")
	}
	// Remove first and last.
	if v.removeFirst() != 0 {
		t.Fatal("removeFirst")
	}
	if v.removeLast() != 99 {
		t.Fatal("removeLast")
	}
	if v.size() != 78 {
		t.Fatalf("size = %d, want 78", v.size())
	}
	// lastIndexOf
	if v.lastIndexOf(50) != 29 {
		t.Fatalf("lastIndexOf(50) = %d", v.lastIndexOf(50))
	}
	v.clear()
	if !v.isEmpty() {
		t.Fatal("not empty")
	}
}

func TestIntVectorWraparound(t *testing.T) {
	var v intVector
	// Drain and refill repeatedly to exercise the ring buffer's wraparound.
	for round := 0; round < 10; round++ {
		for i := 0; i < 100; i++ {
			v.add(round*1000 + i)
		}
		for i := 0; i < 100; i++ {
			if v.size() != 100-i {
				t.Fatalf("round %d: size = %d, want %d", round, v.size(), 100-i)
			}
			want := round*1000 + i
			if got := v.removeFirst(); got != want {
				t.Fatalf("round %d: removeFirst() = %d, want %d", round, got, want)
			}
		}
		if !v.isEmpty() {
			t.Fatalf("round %d: not empty", round)
		}
		// And the same, draining from the far end.
		for i := 0; i < 100; i++ {
			v.add(round*1000 + i)
		}
		for i := 0; i < 100; i++ {
			want := round*1000 + 99 - i
			if got := v.removeLast(); got != want {
				t.Fatalf("round %d: removeLast() = %d, want %d", round, got, want)
			}
		}
	}
}

func TestIntVectorMiddleRemoval(t *testing.T) {
	var v intVector
	for i := 0; i < 40; i++ {
		v.add(i)
	}
	// Removing the same index repeatedly removes a run of elements.
	for i := 0; i < 20; i++ {
		if got := v.remove(10); got != 10+i {
			t.Fatalf("remove(10) = %d, want %d", got, 10+i)
		}
	}
	if v.size() != 20 {
		t.Fatalf("size = %d, want 20", v.size())
	}
	seen := map[int]bool{}
	for i := 0; i < v.size(); i++ {
		seen[v.get(i)] = true
	}
	for i := 0; i < 10; i++ {
		if !seen[i] {
			t.Fatalf("element %d missing", i)
		}
	}
	for i := 10; i < 30; i++ {
		if seen[i] {
			t.Fatalf("element %d survived", i)
		}
	}
	for i := 30; i < 40; i++ {
		if !seen[i] {
			t.Fatalf("element %d missing", i)
		}
	}
}

func TestIntVectorWraparoundRemoval(t *testing.T) {
	var v intVector
	// Remove from the middle of a wrapped buffer: the ring buffer's shift paths.
	for round := 0; round < 10; round++ {
		for i := 0; i < 100; i++ {
			v.add(i)
		}
		for i := 0; i < 50; i++ {
			v.removeFirst()
		}
		for i := 0; i < 40; i++ {
			if got := v.remove(v.size() / 2); got < 50 || got >= 100 {
				t.Fatalf("round %d: remove = %d", round, got)
			}
		}
		if v.size() != 10 {
			t.Fatalf("round %d: size = %d, want 10", round, v.size())
		}
		for i := 0; i < 10; i++ {
			v.removeLast()
		}
		if !v.isEmpty() {
			t.Fatalf("round %d: not empty", round)
		}
	}
}
