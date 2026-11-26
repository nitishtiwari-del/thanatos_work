package mpmath

import (
	"strconv"
	"testing"
)

// TestFormatSpecs checks Format against the recorded results of the Python
// original for a large set of generated format specifications, including
// invalid ones.
func TestFormatSpecs(t *testing.T) {
	specs := readGolden(t, "testdata/specs.txt")
	want := readGolden(t, "testdata/formats.txt")
	values := []string{"0", "1.5", "-1.5", "1e-10", "1e20", "inf", "-inf", "nan",
		"123456.789", "0.000123456"}
	c := NewContext()
	n := 0
	for _, v := range values {
		x, err := c.Mpf(v)
		if err != nil {
			t.Fatal(err)
		}
		z, err := c.Mpc(v, "-2.5")
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range specs {
			for _, num := range []Number{x, z} {
				if n >= len(want) {
					t.Fatalf("only %d recorded results", len(want))
				}
				got := strconv.Itoa(n) + ": " + s1(c.Format(num, spec))
				if got != want[n] {
					t.Errorf("value %q spec %q:\n got %s\nwant %s", v, spec, got, want[n])
				}
				n++
			}
		}
	}
	if n != len(want) {
		t.Errorf("ran %d cases for %d recorded results", n, len(want))
	}
}
