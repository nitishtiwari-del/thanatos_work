package twig

import (
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestPow checks the exponentiation operator against results of the original
// runtime, recorded in testdata/pow.txt.
func TestPow(t *testing.T) {
	raw, err := os.ReadFile("testdata/pow.txt")
	if err != nil {
		t.Fatal(err)
	}

	bad := 0
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		x, err1 := strconv.ParseFloat(fields[0], 64)
		y, err2 := strconv.ParseFloat(fields[1], 64)
		want, err3 := strconv.ParseUint(fields[2], 16, 64)
		if err1 != nil || err2 != nil || err3 != nil {
			t.Fatalf("bad test data line %q", line)
		}

		result := ieee754Pow(x, y)
		got := math.Float64bits(result)
		// Every NaN prints the same, so only the value matters.
		if math.IsNaN(result) && math.IsNaN(math.Float64frombits(want)) {
			continue
		}
		if got != want {
			bad++
			if bad <= 20 {
				t.Errorf("%v ** %v = %016x (%v), want %016x (%v)",
					x, y, got, ieee754Pow(x, y), want, math.Float64frombits(want))
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d mismatches", bad)
	}
}
