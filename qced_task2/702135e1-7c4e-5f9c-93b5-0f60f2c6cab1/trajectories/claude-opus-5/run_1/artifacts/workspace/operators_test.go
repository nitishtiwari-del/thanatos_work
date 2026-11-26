package mpmath

import (
	"math/big"
	"strconv"
	"testing"
)

// TestOperators checks every operator over every combination of operand
// types against the recorded results of the Python original, so that both
// the accepted coercions and the rejected ones match.
func TestOperators(t *testing.T) {
	want := readGolden(t, "testdata/ops.txt")
	c := NewContext()
	bigint, _ := new(big.Int).SetString("1000000000000000000000000000000", 10)
	mpcVal, err := c.Mpc(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	operands := []struct {
		name string
		v    any
	}{
		{"mpf", mustMpf(c, "1.5")},
		{"mpc", mpcVal},
		{"int", 5},
		{"bigint", bigint},
		{"float", 2.5},
		{"complex", complex(1, 2)},
		{"frac", rat(1, 3)},
		{"bool", true},
		{"str", "2"},
		{"none", nil},
		{"list", []any{1}},
		{"tuple", ManExp{big.NewInt(3), -2}},
	}
	ops := []string{"+", "-", "*", "/", "%", "//", "**", "divmod", "<", "<=",
		">", ">=", "==", "!="}
	apply := func(op string, a, b any) string {
		switch op {
		case "+":
			return s1(c.Add(a, b))
		case "-":
			return s1(c.Sub(a, b))
		case "*":
			return s1(c.Mul(a, b))
		case "/":
			return s1(c.Div(a, b))
		case "%":
			return s1(c.Mod(a, b))
		case "//":
			return s1(c.FloorDiv(a, b))
		case "**":
			return s1(c.Pow(a, b))
		case "divmod":
			return s2(c.DivMod(a, b))
		case "<":
			return s1(c.Lt(a, b))
		case "<=":
			return s1(c.Le(a, b))
		case ">":
			return s1(c.Gt(a, b))
		case ">=":
			return s1(c.Ge(a, b))
		case "==":
			return s1(c.Eq(a, b))
		}
		return s1(c.Ne(a, b))
	}
	n := 0
	for _, a := range operands {
		for _, b := range operands {
			if !isNumber(a.v) && !isNumber(b.v) {
				continue
			}
			for _, op := range ops {
				c.SetPrec(53)
				if err := c.SetRounding("n"); err != nil {
					t.Fatal(err)
				}
				c.SetPretty(false)
				c.SetTrapComplex(false)
				if n >= len(want) {
					t.Fatalf("only %d recorded results", len(want))
				}
				prefix := strconv.Itoa(n) + ": " + a.name + " " + op + " " + b.name
				if want[n] == prefix+" = OUT OF SCOPE" {
					// Raising the value to a huge power gives an exponent
					// far beyond the range this module supports.
					n++
					continue
				}
				got := prefix + " = " + apply(op, a.v, b.v)
				if got != want[n] {
					t.Errorf("case %d:\n got %s\nwant %s", n, got, want[n])
				}
				n++
			}
		}
	}
	if n != len(want) {
		t.Errorf("ran %d cases for %d recorded results", n, len(want))
	}
}
