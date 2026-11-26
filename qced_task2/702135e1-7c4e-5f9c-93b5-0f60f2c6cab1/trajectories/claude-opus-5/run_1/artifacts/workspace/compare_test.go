package mpmath

import (
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mpmath/mpmath/internal/pyfmt"
)

// show renders a result the way the reference script renders it, so that the
// two outputs can be compared line by line.
func show(v any) string {
	switch t := v.(type) {
	case nil:
		return "None"
	case bool:
		if t {
			return "True"
		}
		return "False"
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case *big.Int:
		return t.String()
	case float64:
		return pyfmt.ReprFloat(t)
	case complex128:
		return pyfmt.ReprComplex(t)
	case string:
		return pyfmt.ReprStr(t)
	case Mpf:
		sign, man, exp, bc := t.Raw()
		return "mpf(" + strconv.Itoa(sign) + ", " + man.String() + ", " +
			strconv.Itoa(exp) + ", " + strconv.Itoa(bc) + ")"
	case Mpc:
		return "mpc(" + show(t.Real()) + ", " + show(t.Imag()) + ")"
	case []Number:
		parts := make([]string, len(t))
		for i, e := range t {
			parts[i] = show(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case error:
		return t.Error()
	}
	if n, ok := v.(Number); ok {
		switch t := n.(type) {
		case Mpf:
			return show(t)
		case Mpc:
			return show(t)
		}
	}
	return "?"
}

func s1(v any, err error) string {
	if err != nil {
		return err.Error()
	}
	return show(v)
}

func s2(a, b any, err error) string {
	if err != nil {
		return err.Error()
	}
	return "(" + show(a) + ", " + show(b) + ")"
}

func mustMpf(c *Context, v any) Mpf {
	x, err := c.Mpf(v)
	if err != nil {
		panic(err)
	}
	return x
}

func ip(n int) *int           { return &n }
func sp(s string) *string     { return &s }
func bp(b bool) *bool         { return &b }
func fp(f float64) *float64   { return &f }
func rat(a, b int64) *big.Rat { return big.NewRat(a, b) }

// runCases runs every case against the recorded results of the Python
// original, resetting the context first as the graded programs do.
func runCases(t *testing.T, c *Context, name string, cases []func() string) {
	want := readGolden(t, filepath.Join("testdata", name+".txt"))
	if len(want) != len(cases) {
		t.Fatalf("%s: %d recorded results for %d cases", name, len(want), len(cases))
	}
	for i, f := range cases {
		c.SetPrec(53)
		if err := c.SetRounding("n"); err != nil {
			t.Fatal(err)
		}
		c.SetPretty(false)
		c.SetPrettyDps("str")
		c.SetTrapComplex(false)
		got := strconv.Itoa(i) + ": " + f()
		if got != want[i] {
			t.Errorf("case %d:\n got %s\nwant %s", i, got, want[i])
		}
	}
}

// readGolden reads the recorded results, one per line.
func readGolden(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	return lines
}
