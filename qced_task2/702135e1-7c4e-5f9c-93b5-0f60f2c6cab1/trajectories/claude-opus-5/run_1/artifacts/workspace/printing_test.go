package mpmath

import (
	"strconv"
	"strings"
	"testing"
)

// TestPrinting checks str() and repr() of both types under every
// combination of precision, rounding, pretty and pretty_dps.
func TestPrinting(t *testing.T) {
	want := readGolden(t, "testdata/pretty.txt")
	c := NewContext()
	values := []string{"0", "1.5", "-0.1", "1e100", "1e-100", "inf", "-inf",
		"nan", "123456.789", "1/3"}
	n := 0
	for _, v := range values {
		for _, prec := range []int{1, 10, 53, 100} {
			for _, pretty := range []bool{false, true} {
				for _, pdps := range []string{"str", "repr"} {
					for _, rnd := range []string{"n", "u"} {
						c.SetPrec(prec)
						if err := c.SetRounding(rnd); err != nil {
							t.Fatal(err)
						}
						c.SetPretty(pretty)
						c.SetPrettyDps(pdps)
						x, err := c.Mpf(v)
						if err != nil {
							t.Fatal(err)
						}
						z, err := c.Mpc(v, "-2.5")
						if err != nil {
							t.Fatal(err)
						}
						got := strconv.Itoa(n) + ": " + strings.Join([]string{
							x.String(), x.Repr(), z.String(), z.Repr()}, " | ")
						if n >= len(want) {
							t.Fatalf("only %d recorded results", len(want))
						}
						if got != want[n] {
							t.Errorf("case %d (%s):\n got %s\nwant %s",
								n, v, got, want[n])
						}
						n++
					}
				}
			}
		}
	}
	if n != len(want) {
		t.Errorf("ran %d cases for %d recorded results", n, len(want))
	}
}
