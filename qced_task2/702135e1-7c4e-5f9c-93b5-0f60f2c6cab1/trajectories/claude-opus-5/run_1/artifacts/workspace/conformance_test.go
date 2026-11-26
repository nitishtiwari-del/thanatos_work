package mpmath

import (
	"strconv"
	"testing"
)

// The inputs of the systematic conformance test. They mirror the script that
// recorded the results of the Python original.
var (
	confLiterals = []string{
		"0", "1", "-1", "2", "0.5", "1.5", "-1.5", "0.1", "-0.1", "3.14159265358979",
		"1e10", "1e-10", "1e100", "1e-100", "1e300", "1e-300", "1e1000", "1e-1000",
		"1.7976931348623157e308", "5e-324", "123456789", "1234567890123456789",
		"12345678901234567890123456789012345678901234567890",
		"0.000000000000000000001", "100000000000000000000", "2.5e-5", "7.25e5",
		"1/3", "2/7", "-22/7", "1/1000000", "0.333333333333333333333333333333",
		"inf", "-inf", "nan", "oo", "-oo", "+inf",
		"0x1f", "0xff.8", "0x1.8p3", "0x0.1", "-0x1a.3",
		"0b1011", "0b1.101", "0b1p-3", "0o17", "0o1.4",
		"1_000_000", "1_0.0_1", "1e_5", "1.", ".5", "-.5", "+.5", "5.", "0.",
		"1e+5", "1E5", "1e-0", "0e0", "00012", "1.5L", "abc", "", " 1.5 ", "1.2.3",
		"1e", "e5", "--1", "1/0",
		"999999999999999999999999999999999999999999999999999",
		"0.99999999999999999999999999999999999999",
		"1.00000000000000000000000000000000000001",
		"2.0000000000000000000000000001e-5",
		"1e-323", "4.9e-324", "1.1e308",
	}
	confValues = []string{
		"0", "1", "-1", "0.5", "-0.5", "1.5", "0.1", "-0.1", "2", "10",
		"3.14159265358979", "1e10", "1e-10", "123456.789",
		"0.000123456", "1/3", "-22/7", "1024", "0.9999999999999999",
		"inf", "-inf", "nan",
	}
	confFValues = []string{
		"0", "1", "-1", "0.5", "-0.5", "1.5", "0.1", "2", "10",
		"3.14159265358979", "1e-10", "123456.789", "1/3", "-22/7",
		"inf", "-inf", "nan",
	}
	confRounds = []string{"n", "f", "c", "u", "d"}
	confPrecs  = []int{0, 10, 53, 200}
	confBases  = []int{0, 16}
)

// confFuncs1 are the one-argument functions, in the order the reference
// script calls them.
func confFuncs1(c *Context) []struct {
	name string
	f    func(any) (Number, error)
} {
	return []struct {
		name string
		f    func(any) (Number, error)
	}{
		{"sqrt", c.Sqrt}, {"cbrt", c.Cbrt}, {"ln", c.Ln}, {"exp", c.Exp},
		{"sin", c.Sin}, {"cos", c.Cos}, {"tan", c.Tan}, {"sinh", c.Sinh},
		{"cosh", c.Cosh}, {"tanh", c.Tanh}, {"asin", c.Asin}, {"acos", c.Acos},
		{"atan", c.Atan}, {"asinh", c.Asinh}, {"acosh", c.Acosh},
		{"atanh", c.Atanh}, {"sinpi", c.Sinpi}, {"cospi", c.Cospi},
		{"floor", c.Floor}, {"ceil", c.Ceil}, {"nint", c.Nint}, {"frac", c.Frac},
		{"fib", c.Fib}, {"gamma", c.Gamma}, {"rgamma", c.Rgamma},
		{"loggamma", c.Loggamma}, {"factorial", c.Factorial},
		{"digamma", c.Digamma}, {"harmonic", c.Harmonic}, {"ei", c.Ei},
		{"e1", c.E1}, {"ellipk", c.Ellipk}, {"agm1", c.Agm1}, {"zeta", c.Zeta},
		{"altzeta", c.Altzeta}, {"erf", c.Erf}, {"erfc", c.Erfc}, {"ci", c.Ci},
		{"si", c.Si}, {"cot", c.Cot}, {"sec", c.Sec}, {"csc", c.Csc},
		{"coth", c.Coth}, {"sech", c.Sech}, {"csch", c.Csch}, {"acot", c.Acot},
		{"asec", c.Asec}, {"acsc", c.Acsc}, {"acoth", c.Acoth},
		{"asech", c.Asech}, {"acsch", c.Acsch}, {"sign", c.Sign},
		{"sinc", c.Sinc}, {"sincpi", c.Sincpi}, {"expm1", c.Expm1},
		{"log1p", c.Log1p}, {"arg", c.Arg}, {"fabs", c.Fabs}, {"re", c.Re},
		{"im", c.Im}, {"conj", c.Conj}, {"log10", c.Log10}, {"log2", c.Log2},
		{"exp2", c.Exp2}, {"degrees", c.Degrees}, {"radians", c.Radians},
		{"ellipe", c.Ellipe}, {"fac2", c.Fac2}, {"expjpi", c.Expjpi},
	}
}

// confFuncs2 are the two-argument functions, in the reference order.
func confFuncs2(c *Context) []struct {
	name string
	f    func(any, any) (Number, error)
} {
	toNumber := func(f func(any, any) (Mpf, error)) func(any, any) (Number, error) {
		return func(a, b any) (Number, error) {
			v, err := f(a, b)
			if err != nil {
				return nil, err
			}
			return v, nil
		}
	}
	return []struct {
		name string
		f    func(any, any) (Number, error)
	}{
		{"atan2", toNumber(c.Atan2)}, {"hypot", toNumber(c.Hypot)},
		{"beta", c.Beta}, {"binomial", c.Binomial}, {"rf", c.Rf}, {"ff", c.Ff},
		{"powm1", c.Powm1}, {"fmod", c.Fmod}, {"agm", c.Agm}, {"log", c.Log},
	}
}

// TestConformance runs a large systematic set of calls against the recorded
// results of the Python original.
func TestConformance(t *testing.T) {
	want := readGolden(t, "testdata/big.txt")
	c := NewContext()
	n := 0
	// check compares one case, unless the original needed too long for it.
	check := func(label string, f func() string) {
		if n >= len(want) {
			t.Fatalf("only %d recorded results", len(want))
		}
		expect := want[n]
		idx := n
		n++
		// The recording marks the cases the original needs too long for and
		// the ones this module does not implement: the hypergeometric paths
		// of erf, erfc and besselj.
		if expect == strconv.Itoa(idx)+": TIMEOUT" ||
			expect == strconv.Itoa(idx)+": OUT OF SCOPE" {
			return
		}
		c.SetPrec(53)
		if err := c.SetRounding("n"); err != nil {
			t.Fatal(err)
		}
		c.SetPretty(false)
		c.SetPrettyDps("str")
		c.SetTrapComplex(false)
		got := strconv.Itoa(idx) + ": " + f()
		if got != expect {
			t.Errorf("case %d (%s):\n got %s\nwant %s", idx, label, got, expect)
		}
	}
	mpfOf := func(v string) Mpf { return mustMpf(c, v) }
	mpcOf := func(re, im string) Mpc {
		z, err := c.Mpc(re, im)
		if err != nil {
			panic(err)
		}
		return z
	}

	// Strings.
	for _, s := range confLiterals {
		for _, prec := range confPrecs {
			for _, rnd := range confRounds {
				for _, base := range confBases {
					s, prec, rnd, base := s, prec, rnd, base
					check("mpf "+s, func() string {
						return s1(c.MpfWith(s, MpfOptions{
							Prec: ip(prec), Rounding: sp(rnd), Base: ip(base)}))
					})
				}
			}
		}
	}
	for _, s := range confLiterals {
		s := s
		check("convert "+s, func() string { return s1(c.Convert(s)) })
	}

	// Printing.
	stropts := []NstrOptions{
		{},
		{StripZeros: bp(false)},
		{MinFixed: fp(-3), MaxFixed: fp(3)},
		{ShowZeroExponent: bp(true)},
		{Base: ip(16)},
		{Base: ip(2)},
		{Base: ip(16), BinaryExp: bp(true)},
		{Rounding: sp("f")},
		{Rounding: sp("u")},
		{StripZeros: bp(false), ShowZeroExponent: bp(true), Rounding: sp("c")},
	}
	for _, v := range confValues {
		for _, dps := range []int{0, 1, 5, 15, 30} {
			for _, o := range stropts {
				v, dps, o := v, dps, o
				check("to_str "+v, func() string {
					return s1(c.Nstr(mpfOf(v), dps, o))
				})
			}
		}
	}
	for _, v := range confValues {
		for _, prec := range []int{10, 53, 100} {
			for _, rnd := range confRounds {
				v, prec, rnd := v, prec, rnd
				check("str "+v, func() string {
					c.SetPrec(prec)
					c.SetRounding(rnd)
					x := mpfOf(v)
					return "(" + show(x.String()) + ", " + show(x.Repr()) + ")"
				})
			}
		}
	}

	// Arithmetic.
	ops := []string{"+", "-", "*", "/", "%", "//"}
	apply := func(op string, a, b any) (Number, error) {
		switch op {
		case "+":
			return c.Add(a, b)
		case "-":
			return c.Sub(a, b)
		case "*":
			return c.Mul(a, b)
		case "/":
			return c.Div(a, b)
		case "%":
			return c.Mod(a, b)
		}
		return c.FloorDiv(a, b)
	}
	for _, a := range confValues {
		for _, b := range confValues {
			for _, op := range ops {
				a, b, op := a, b, op
				check(a+op+b, func() string {
					return s1(apply(op, mpfOf(a), mpfOf(b)))
				})
			}
		}
	}
	exponents := []string{"0", "1", "2", "-1", "0.5", "-0.5", "10", "-3", "2.5",
		"inf", "nan"}
	for _, a := range confValues {
		for _, b := range exponents {
			a, b := a, b
			check(a+"**"+b, func() string {
				return s1(c.Pow(mpfOf(a), mpfOf(b)))
			})
		}
	}
	for _, a := range confValues[:12] {
		for _, b := range confValues[:12] {
			for _, rnd := range confRounds {
				a, b, rnd := a, b, rnd
				check("arith3", func() string {
					c.SetRounding(rnd)
					c.SetPrec(20)
					x, y := mpfOf(a), mpfOf(b)
					sum, err := c.Add(x, y)
					if err != nil {
						return err.Error()
					}
					prod, err := c.Mul(x, y)
					if err != nil {
						return err.Error()
					}
					var quot Number = c.zero()
					if c.Bool(y) {
						quot, err = c.Div(x, y)
						if err != nil {
							return err.Error()
						}
					}
					return "(" + show(sum) + ", " + show(prod) + ", " + show(quot) + ")"
				})
			}
		}
	}

	// Complex arithmetic.
	cvalues := []string{"1", "0.5", "-2", "0", "1e10", "inf", "nan"}
	for _, a := range cvalues {
		for _, b := range cvalues {
			for _, d := range cvalues {
				a, b, d := a, b, d
				check("cmul", func() string {
					return s1(c.Mul(mpcOf(a, b), mpcOf(d, "0.25")))
				})
				check("cdiv", func() string {
					return s1(c.Div(mpcOf(a, b), mpcOf(d, "0.25")))
				})
				check("cpow", func() string {
					return s1(c.Pow(mpcOf(a, b), mpcOf(d, "0.25")))
				})
			}
		}
	}

	// Functions.
	for _, fn := range confFuncs1(c) {
		for _, v := range confFValues {
			fn, v := fn, v
			check(fn.name+" "+v, func() string { return s1(fn.f(mpfOf(v))) })
		}
		for _, v := range []string{"1", "0.5", "-2", "0"} {
			for _, w := range []string{"1", "-0.5", "0"} {
				fn, v, w := fn, v, w
				check(fn.name+" c", func() string { return s1(fn.f(mpcOf(v, w))) })
			}
		}
	}

	// Two-argument functions.
	for _, fn := range confFuncs2(c) {
		for _, a := range confFValues {
			for _, b := range confFValues {
				fn, a, b := fn, a, b
				check(fn.name, func() string {
					return s1(fn.f(mpfOf(a), mpfOf(b)))
				})
			}
		}
	}

	// Integer-order functions.
	for _, m := range []int{0, 1, 2, 5} {
		for _, v := range confFValues {
			m, v := m, v
			check("psi", func() string { return s1(c.Psi(m, mpfOf(v))) })
		}
	}
	for _, order := range []int{0, 1, 2, 5, -3} {
		for _, v := range []string{"0", "1", "-1", "0.5", "2", "10", "1e-10",
			"1/3", "inf", "nan"} {
			order, v := order, v
			check("besselj", func() string { return s1(c.Besselj(order, mpfOf(v))) })
		}
	}
	for _, k := range []int{0, 1, 2, 3, 10, 20, 100} {
		k := k
		check("bernoulli", func() string { return s1(c.Bernoulli(k, false)) })
		check("bernfrac", func() string { return s2(c.Bernfrac(k, false)) })
	}
	for _, k := range []int{0, 1, 2, 3, 7} {
		k := k
		check("unitroots", func() string {
			v, err := c.Unitroots(k, false)
			return s1(v, err)
		})
		check("unitroots", func() string {
			v, err := c.Unitroots(k, true)
			return s1(v, err)
		})
	}
	for _, order := range []int{1, 2, 3, 5, 20, -2} {
		for _, k := range []int{0, 1, 2} {
			for _, v := range []string{"8", "-8", "0.5"} {
				order, k, v := order, k, v
				check("root", func() string { return s1(c.Root(mpfOf(v), order, k)) })
			}
		}
	}

	// Predicates and magnitudes.
	for _, v := range confValues {
		v := v
		check("pred", func() string {
			x := mpfOf(v)
			a, _ := c.IsInf(x)
			b, _ := c.IsNan(x)
			d, _ := c.IsFinite(x)
			e, _ := c.IsNormal(x)
			f, _ := c.IsInt(x, false)
			g, _ := c.IsNpint(x)
			return "(" + show(a) + ", " + show(b) + ", " + show(d) + ", " +
				show(e) + ", " + show(f) + ", " + show(g) + ")"
		})
		check("mag", func() string { return s1(c.Mag(mpfOf(v))) })
		check("nd", func() string { return s2(c.NintDistance(mpfOf(v))) })
		check("frexp", func() string { return s2(c.Frexp(mpfOf(v))) })
		check("ldexp", func() string { return s1(c.Ldexp(mpfOf(v), -5)) })
		check("hash", func() string {
			x := mpfOf(v)
			if eq, _ := c.Eq(x, x); !eq {
				return show(0)
			}
			return s1(c.Hash(x))
		})
		check("int", func() string { return s1(c.Int(mpfOf(v))) })
		check("float", func() string { return s1(c.Float(mpfOf(v))) })
		check("ratio", func() string { return s2(mpfOf(v).AsIntegerRatio()) })
		check("tofixed", func() string { return show(mpfOf(v).ToFixed(20)) })
	}

	// The f* functions.
	fopts := []PrecOptions{
		{}, {Prec: ip(10)}, {Prec: ip(100)}, {Dps: ip(5)}, {Dps: ip(40)},
		{Exact: bp(true)}, {Rounding: sp("u")}, {Rounding: sp("d")},
		{Rounding: sp("f")}, {Rounding: sp("c")},
		{Prec: ip(20), Rounding: sp("u")},
	}
	for _, a := range confFValues {
		for _, b := range confFValues {
			for _, o := range fopts {
				a, b, o := a, b, o
				check("fadd", func() string {
					return s1(c.Fadd(mpfOf(a), mpfOf(b), o))
				})
				check("fmul", func() string {
					return s1(c.Fmul(mpfOf(a), mpfOf(b), o))
				})
			}
		}
	}
	for _, a := range confFValues {
		for _, o := range fopts {
			a, o := a, o
			check("fneg", func() string { return s1(c.Fneg(mpfOf(a), o)) })
			check("fsub", func() string {
				return s1(c.Fsub(mpfOf(a), mpfOf("0.1"), o))
			})
			check("fdiv", func() string {
				return s1(c.Fdiv(mpfOf(a), mpfOf("3"), o))
			})
		}
	}

	// Constants.
	consts := []string{"pi", "e", "ln2", "ln10", "phi", "euler", "catalan",
		"khinchin", "glaisher", "apery", "degree", "twinprime", "mertens", "eps"}
	for _, name := range consts {
		for _, prec := range []int{1, 2, 10, 53, 100, 300} {
			for _, rnd := range confRounds {
				name, prec, rnd := name, prec, rnd
				check(name, func() string {
					return s1(c.Constant(name, PrecOptions{
						Prec: ip(prec), Rounding: sp(rnd)}))
				})
			}
		}
		for _, dps := range []int{1, 5, 20, 50} {
			name, dps := name, dps
			check(name, func() string {
				return s1(c.Constant(name, PrecOptions{Dps: ip(dps)}))
			})
		}
	}

	if n != len(want) {
		t.Errorf("ran %d cases for %d recorded results", n, len(want))
	}
}
