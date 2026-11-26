package mpmath

import (
	"math/big"
	"testing"
)

// TestCases1 covers construction, printing, arithmetic and comparison.
func TestCases1(t *testing.T) {
	c := NewContext()
	cases := []func() string{
		func() string { return s1(c.Mpf(1)) },
		func() string { return s1(c.Mpf("1.5")) },
		func() string { return s1(c.Mpf("0.1")) },
		func() string { return s1(c.Mpf(0.1)) },
		func() string { return s1(c.Mpf(true)) },
		func() string { return s1(c.Mpf(rat(1, 3))) },
		func() string { return s1(c.Mpf(big.NewInt(1) /* one */)) },
		func() string {
			b, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
			return s1(c.Mpf(b))
		},
		func() string { return s1(c.Mpf(ManExp{big.NewInt(3), -2})) },
		func() string { return s1(c.Mpf(RawMpf{1, big.NewInt(5), -2, 3})) },
		func() string { return s1(c.Mpf(RawMpf{1, big.NewInt(5), -2, 0})) },
		func() string { return s1(c.Mpf(nil)) },
		func() string { return s1(c.Mpf([]any{})) },
		func() string { return s1(c.Mpf("abc")) },
		func() string { return s1(c.Mpf("inf")) },
		func() string { return s1(c.Mpf("-inf")) },
		func() string { return s1(c.Mpf("nan")) },
		func() string { return s1(c.Mpf("oo")) },
		func() string { return s1(c.Mpf("1e500")) },
		func() string { return s1(c.Mpf("1e-500")) },
		func() string { return s1(c.Mpf("1/3")) },
		func() string { return s1(c.Mpf("0x1.8")) },
		func() string { return s1(c.Mpf("0b1.101")) },
		func() string { return s1(c.Mpf("0x1.8p3")) },
		func() string { return s1(c.Mpf("1_000.5")) },
		func() string { return s1(c.Mpf(complex(1, 2))) },
		func() string { return s1(c.MpfWith("0.1", MpfOptions{Prec: ip(10)})) },
		func() string { return s1(c.MpfWith("0.1", MpfOptions{Dps: ip(30)})) },
		func() string {
			return s1(c.MpfWith("0.1", MpfOptions{Prec: ip(10), Rounding: sp("u")}))
		},
		func() string {
			return s1(c.MpfWith("0.1", MpfOptions{Prec: ip(10), Rounding: sp("d")}))
		},
		func() string {
			return s1(c.MpfWith("0.1", MpfOptions{Prec: ip(10), Rounding: sp("f")}))
		},
		func() string {
			return s1(c.MpfWith("0.1", MpfOptions{Prec: ip(10), Rounding: sp("c")}))
		},
		func() string { return s1(c.MpfWith("ff", MpfOptions{Base: ip(16)})) },
		func() string { return s1(c.MpfWith("0.1", MpfOptions{Prec: ip(0)})) },
		func() string { return s1(c.MpfWith(1, MpfOptions{Rounding: sp("x")})) },
		func() string { return s1(c.Convert("2+3j")) },
		func() string { return s1(c.Convert("3j")) },
		func() string { return s1(c.Convert("(1+2j)")) },
		func() string { return s1(c.Convert("")) },
		func() string { return s1(c.Convert("abc")) },
		func() string { return s1(c.Convert(complex(1, -2))) },
		func() string { return s1(c.Convert(rat(2, 7))) },
		func() string { return s1(c.Mpc(1, 2)) },
		func() string { return s1(c.Mpc("2+3j", 0)) },
		func() string { return s1(c.Mpc(complex(1, 2), 3)) },
		func() string { return s1(c.Mpc(mustMpf(c, "1.5"), "2.5")) },
		func() string {
			z, err := c.Mpc(1, 2)
			if err != nil {
				return err.Error()
			}
			w, err := c.Mpc(z, z)
			return s1(w, err)
		},
		func() string { return s1(c.Mpc("abc", 0)) },
		// Printing.
		func() string { return show(mustMpf(c, "1.5").String()) },
		func() string { return show(mustMpf(c, "1.5").Repr()) },
		func() string { return show(mustMpf(c, "0.1").String()) },
		func() string { return show(mustMpf(c, "0.1").Repr()) },
		func() string { c.SetPretty(true); return show(mustMpf(c, "0.1").Repr()) },
		func() string {
			c.SetPretty(true)
			c.SetPrettyDps("repr")
			return show(mustMpf(c, "0.1").Repr())
		},
		func() string { c.SetDps(30); return show(mustMpf(c, "0.1").String()) },
		func() string { c.SetDps(30); return show(mustMpf(c, "0.1").Repr()) },
		func() string { c.SetPrec(10); return show(mustMpf(c, "0.1").String()) },
		func() string { c.SetPrec(10); return show(mustMpf(c, "0.1").Repr()) },
		func() string { c.SetPrec(1); return show(mustMpf(c, "0.1").Repr()) },
		func() string { return show(mustMpf(c, "inf").String()) },
		func() string { return show(mustMpf(c, "nan").Repr()) },
		func() string { return show(mustMpf(c, 0).String()) },
		func() string { return show(mustMpf(c, 0).Repr()) },
		func() string {
			z, _ := c.Mpc(1, 2)
			return show(z.String())
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			return show(z.Repr())
		},
		func() string {
			z, _ := c.Mpc("1.5", "-2.5")
			return show(z.String())
		},
		func() string {
			z, _ := c.Mpc("1.5", "-2.5")
			return show(z.Repr())
		},
		func() string {
			c.SetPretty(true)
			z, _ := c.Mpc(1, 2)
			return show(z.Repr())
		},
		func() string { return show(c.String()) },
		func() string { c.SetDps(30); c.SetRounding("u"); return show(c.String()) },
		// Arithmetic.
		func() string { return s1(c.Add(mustMpf(c, "1.5"), 2)) },
		func() string { return s1(c.Add(2, mustMpf(c, "1.5"))) },
		func() string { return s1(c.Add(mustMpf(c, "1.5"), "2.5")) },
		func() string { return s1(c.Add(mustMpf(c, "1.5"), 2.25)) },
		func() string { return s1(c.Add(mustMpf(c, "1.5"), rat(1, 3))) },
		func() string { return s1(c.Add(mustMpf(c, "1.5"), complex(1, 2))) },
		func() string { return s1(c.Add(mustMpf(c, "1.5"), nil)) },
		func() string { return s1(c.Add(mustMpf(c, "1.5"), []any{1})) },
		func() string { return s1(c.Add([]any{1}, mustMpf(c, "1.5"))) },
		func() string { return s1(c.Sub(mustMpf(c, "1.5"), 2)) },
		func() string { return s1(c.Sub(2, mustMpf(c, "1.5"))) },
		func() string { return s1(c.Sub("2.5", mustMpf(c, "1.5"))) },
		func() string { return s1(c.Mul(mustMpf(c, "1.5"), 3)) },
		func() string { return s1(c.Mul(3, mustMpf(c, "1.5"))) },
		func() string { return s1(c.Mul(mustMpf(c, "1.5"), []any{1})) },
		func() string { return s1(c.Mul(mustMpf(c, "1.5"), "x")) },
		func() string { return s1(c.Div(mustMpf(c, 1), 3)) },
		func() string { return s1(c.Div(1, mustMpf(c, 3))) },
		func() string { return s1(c.Div(mustMpf(c, 1), 0)) },
		func() string { return s1(c.Mod(mustMpf(c, 7), 3)) },
		func() string { return s1(c.Mod(mustMpf(c, -7), 3)) },
		func() string { return s1(c.Mod(mustMpf(c, 7), 0)) },
		func() string { return s1(c.FloorDiv(mustMpf(c, 7), 3)) },
		func() string { return s1(c.FloorDiv(mustMpf(c, -7), 3)) },
		func() string { return s1(c.FloorDiv(7, mustMpf(c, 3))) },
		func() string { return s2(c.DivMod(mustMpf(c, 7), 3)) },
		func() string { return s2(c.DivMod(mustMpf(c, -7), 3)) },
		func() string { return s1(c.Pow(mustMpf(c, 2), 10)) },
		func() string { return s1(c.Pow(mustMpf(c, 2), "0.5")) },
		func() string { return s1(c.Pow(mustMpf(c, -2), "0.5")) },
		func() string { return s1(c.Pow(mustMpf(c, 2), -3)) },
		func() string { return s1(c.Pow(2, mustMpf(c, 10))) },
		func() string { return s1(c.Pow(mustMpf(c, 2), complex(0, 1))) },
		func() string { return s1(c.Pow(mustMpf(c, 2), "x")) },
		func() string { c.SetTrapComplex(true); return s1(c.Pow(mustMpf(c, -2), "0.5")) },
		func() string { return s1(c.Neg(mustMpf(c, "1.5"))) },
		func() string { return s1(c.Pos(mustMpf(c, "1.5"))) },
		func() string { return s1(c.Abs(mustMpf(c, "-1.5"))) },
		func() string {
			z, _ := c.Mpc(3, 4)
			return s1(c.Abs(z))
		},
		func() string {
			z, _ := c.Mpc(3, 4)
			return s1(c.Conjugate(z))
		},
		func() string { return s1(c.Conjugate(mustMpf(c, 3))) },
		// Complex arithmetic.
		func() string {
			z, _ := c.Mpc(1, 2)
			w, _ := c.Mpc(3, -4)
			return s1(c.Add(z, w))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			w, _ := c.Mpc(3, -4)
			return s1(c.Mul(z, w))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			w, _ := c.Mpc(3, -4)
			return s1(c.Div(z, w))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Sub(z, 1))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Sub(1, z))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Div(1, z))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Pow(z, 3))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Pow(z, "0.5"))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			w, _ := c.Mpc(0, 1)
			return s1(c.Pow(z, w))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Mod(z, 2))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.FloorDiv(z, 2))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			return s2(c.DivMod(z, 2))
		},
		// Comparison.
		func() string { return s1(c.Eq(mustMpf(c, 1), 1)) },
		func() string { return s1(c.Eq(mustMpf(c, 1), 1.0)) },
		func() string { return s1(c.Eq(mustMpf(c, 1), "1")) },
		func() string { return s1(c.Eq(mustMpf(c, 1), nil)) },
		func() string { return s1(c.Ne(mustMpf(c, 1), 2)) },
		func() string { return s1(c.Lt(mustMpf(c, 1), 2)) },
		func() string { return s1(c.Lt(2, mustMpf(c, 1))) },
		func() string { return s1(c.Le(mustMpf(c, 1), 1)) },
		func() string { return s1(c.Gt(mustMpf(c, 1), 2)) },
		func() string { return s1(c.Ge(mustMpf(c, 1), 1)) },
		func() string { return s1(c.Lt(mustMpf(c, 1), "x")) },
		func() string { return s1(c.Lt(mustMpf(c, "nan"), 1)) },
		func() string { return s1(c.Eq(mustMpf(c, "nan"), mustMpf(c, "nan"))) },
		func() string {
			z, _ := c.Mpc(1, 0)
			return s1(c.Eq(mustMpf(c, 1), z))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Eq(z, 1))
		},
		func() string {
			z, _ := c.Mpc(1, 0)
			return s1(c.Eq(z, 1))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Eq(z, "x"))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Lt(z, 1))
		},
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Lt(mustMpf(c, 1), z))
		},
		// Conversions.
		func() string { return s1(c.Int(mustMpf(c, "2.7"))) },
		func() string { return s1(c.Int(mustMpf(c, "-2.7"))) },
		func() string { return s1(c.Int(mustMpf(c, "inf"))) },
		func() string { return s1(c.Int(mustMpf(c, "nan"))) },
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Int(z))
		},
		func() string { return s1(c.Float(mustMpf(c, "1.5"))) },
		func() string { return s1(c.Float(mustMpf(c, "1e400"))) },
		func() string { return s1(c.Float(mustMpf(c, "1e-400"))) },
		func() string { return s1(c.Float(mustMpf(c, "inf"))) },
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Float(z))
		},
		func() string { return s1(c.Complex(mustMpf(c, "1.5"))) },
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Complex(z))
		},
		func() string { return show(c.Bool(mustMpf(c, 0))) },
		func() string { return show(c.Bool(mustMpf(c, 1))) },
		func() string {
			z, _ := c.Mpc(0, 0)
			return show(c.Bool(z))
		},
		func() string { return s1(c.Hash(mustMpf(c, "1.5"))) },
		func() string { return s1(c.Hash(mustMpf(c, "1e100"))) },
		func() string { return s1(c.Hash(mustMpf(c, "-1e100"))) },
		func() string { return s1(c.Hash(mustMpf(c, "inf"))) },
		func() string {
			z, _ := c.Mpc(1, 2)
			return s1(c.Hash(z))
		},
		func() string {
			z, _ := c.Mpc("1e100", "-1e100")
			return s1(c.Hash(z))
		},
		func() string { return s2(mustMpf(c, "2.5").ManExp()) },
		func() string { return s2(mustMpf(c, "inf").ManExp()) },
		func() string { return s2(mustMpf(c, "2.5").AsIntegerRatio()) },
		func() string { return s2(mustMpf(c, "nan").AsIntegerRatio()) },
		func() string { return show(mustMpf(c, "2.5").ToFixed(10)) },
		func() string { return show(mustMpf(c, "-2.5").ToFixed(10)) },
	}
	runCases(t, c, "cases1", cases)
}
