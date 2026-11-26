package mpmath

import "testing"

// TestCases4 covers special values, the rounding modes and chains of
// operations.
func TestCases4(t *testing.T) {
	c := NewContext()
	mc := func(re, im any) Mpc {
		z, err := c.Mpc(re, im)
		if err != nil {
			panic(err)
		}
		return z
	}
	rounds := []string{"n", "f", "c", "u", "d"}
	var cases []func() string

	// Construction and the f* functions under every rounding mode.
	for _, r := range rounds {
		r := r
		cases = append(cases,
			func() string {
				c.SetRounding(r)
				return s1(c.Mpf("0.1"))
			},
			func() string {
				c.SetRounding(r)
				c.SetPrec(10)
				return s1(c.Mpf("0.1"))
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Fadd(2, "1e-20", PrecOptions{}))
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Fsub(2, "1e-20", PrecOptions{}))
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Fmul("1.1", "1.1", PrecOptions{}))
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Fdiv(2, 3, PrecOptions{}))
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Fneg("0.1", PrecOptions{Prec: ip(10)}))
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Constant("pi", PrecOptions{}))
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Constant("euler", PrecOptions{Prec: ip(70)}))
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Mpf("3.14159"))
			},
			func() string {
				c.SetRounding(r)
				return show(mustMpf(c, "0.1").String())
			},
			func() string {
				c.SetRounding(r)
				return show(mustMpf(c, "0.1").Repr())
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Div(mustMpf(c, 1), 3))
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Exp(1))
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Ln(3))
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Sin(1))
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Gamma("2.5"))
			},
			func() string {
				c.SetRounding(r)
				return s1(c.Zeta(3))
			},
		)
	}

	specials := []any{"inf", "-inf", "nan", 0, 1, -1, "2.5"}
	for _, sv := range specials {
		sv := sv
		cases = append(cases,
			func() string { return s1(c.IsInf(sv)) },
			func() string { return s1(c.IsNan(sv)) },
			func() string { return s1(c.IsFinite(sv)) },
			func() string { return s1(c.IsNormal(sv)) },
			func() string { return s1(c.IsInt(sv, false)) },
			func() string { return s1(c.IsNpint(sv)) },
			func() string { return s1(c.Mag(sv)) },
			func() string { return s2(c.NintDistance(mustMpf(c, sv))) },
			func() string { return s2(c.Frexp(sv)) },
			func() string { return s1(c.Ldexp(sv, 3)) },
			func() string { return s1(c.Fmod(sv, 2)) },
			func() string { return s1(c.Fmod(2, sv)) },
			func() string { return s1(c.Floor(sv)) },
			func() string { return s1(c.Ceil(sv)) },
			func() string { return s1(c.Nint(sv)) },
			func() string { return s1(c.Frac(sv)) },
			func() string { return s1(c.Int(mustMpf(c, sv))) },
			func() string { return s1(c.Float(mustMpf(c, sv))) },
			func() string { return show(c.Bool(mustMpf(c, sv))) },
			func() string { return s1(c.Lt(mustMpf(c, sv), 1)) },
			func() string { return s1(c.Le(mustMpf(c, sv), 1)) },
			func() string { return s1(c.Eq(mustMpf(c, sv), 1)) },
			func() string { return s1(c.Sign(sv)) },
			func() string { return s1(c.Abs(mustMpf(c, sv))) },
			func() string { return s1(c.Add(mustMpf(c, sv), 1)) },
			func() string { return s1(c.Mul(mustMpf(c, sv), 0)) },
			func() string { return s1(c.Div(mustMpf(c, sv), 0)) },
			func() string { return s1(c.Pow(mustMpf(c, sv), 2)) },
			func() string { return s1(c.Pow(mustMpf(c, sv), 0)) },
			func() string { return s1(c.Sqrt(sv)) },
			func() string { return s1(c.Exp(sv)) },
			func() string { return s1(c.Ln(sv)) },
			func() string { return s1(c.Gamma(sv)) },
			func() string { return s1(c.Atan(sv)) },
			func() string { return s1(c.Nstr(mustMpf(c, sv), 6, NstrOptions{})) },
		)
	}

	// Infinities and NaN in complex values.
	cases = append(cases,
		func() string { return s1(c.IsInf(mc("inf", 1))) },
		func() string { return s1(c.IsNan(mc(1, "nan"))) },
		func() string { return s1(c.Abs(mc("inf", 1))) },
		func() string { return s1(c.Add(mc("inf", 1), 1)) },
		func() string { return s1(c.Mul(mc("inf", 1), 0)) },
		func() string { return s1(c.Sqrt(mc("inf", 1))) },
		func() string { return s1(c.Exp(mc("inf", 1))) },
		func() string { return s1(c.Ln(mc(0, 0))) },
		func() string { return s1(c.Atan(mc("inf", "inf"))) },
		func() string { return s1(c.Asin(mc("inf", "inf"))) },
		func() string { return s1(c.Gamma(mc("inf", 1))) },
		func() string { return s1(c.Nstr(mc("inf", "nan"), 6, NstrOptions{})) },
		// trap_complex.
		func() string { c.SetTrapComplex(true); return s1(c.Sqrt(-1)) },
		func() string { c.SetTrapComplex(true); return s1(c.Ln(-1)) },
		func() string { c.SetTrapComplex(true); return s1(c.Asin(2)) },
		func() string { c.SetTrapComplex(true); return s1(c.Root(-8, 2, 0)) },
		func() string { c.SetTrapComplex(true); return s1(c.Log(-8, 2)) },
		// Chains.
		func() string {
			x, err := c.Sqrt(2)
			if err != nil {
				return err.Error()
			}
			y, err := c.Add(x, 1)
			if err != nil {
				return err.Error()
			}
			z, err := c.Div(y, 3)
			if err != nil {
				return err.Error()
			}
			return s1(c.Nstr(z, 15, NstrOptions{}))
		},
		func() string {
			c.SetDps(30)
			x, err := c.Gamma("0.5")
			if err != nil {
				return err.Error()
			}
			y, err := c.Mul(x, x)
			if err != nil {
				return err.Error()
			}
			return show(y.(Mpf).String())
		},
		func() string {
			c.SetPrec(80)
			x, err := c.Zeta(3)
			if err != nil {
				return err.Error()
			}
			y, err := c.Ln(x)
			if err != nil {
				return err.Error()
			}
			z, err := c.Exp(y)
			if err != nil {
				return err.Error()
			}
			return show(z.(Mpf).Repr())
		},
		func() string {
			z, err := c.Mpc(1, 2)
			if err != nil {
				return err.Error()
			}
			w, err := c.Exp(z)
			if err != nil {
				return err.Error()
			}
			v, err := c.Ln(w)
			if err != nil {
				return err.Error()
			}
			return show(v.(Mpc).String())
		},
		func() string {
			x, err := c.Mpf("2.5")
			if err != nil {
				return err.Error()
			}
			y, err := c.Gamma(x)
			if err != nil {
				return err.Error()
			}
			z, err := c.Loggamma(y)
			if err != nil {
				return err.Error()
			}
			w, err := c.Digamma(z)
			if err != nil {
				return err.Error()
			}
			return show(w)
		},
		func() string {
			v, err := c.Unitroots(5, false)
			if err != nil {
				return err.Error()
			}
			s, err := c.Fsum([]any{v[0], v[1], v[2], v[3], v[4]}, false, false)
			if err != nil {
				return err.Error()
			}
			return show(s)
		},
		func() string {
			c.SetPrec(200)
			x, err := c.Constant("pi", PrecOptions{})
			if err != nil {
				return err.Error()
			}
			y, err := c.Mul(x, x)
			if err != nil {
				return err.Error()
			}
			z, err := c.Div(y, 6)
			if err != nil {
				return err.Error()
			}
			w, err := c.Sub(z, c.mustZeta(2))
			if err != nil {
				return err.Error()
			}
			return s1(c.Nstr(w, 10, NstrOptions{}))
		},
	)
	runCases(t, c, "cases4", cases)
}

// mustZeta is a helper for the chained cases.
func (c *Context) mustZeta(n int) Number {
	v, err := c.Zeta(n)
	if err != nil {
		panic(err)
	}
	return v
}
