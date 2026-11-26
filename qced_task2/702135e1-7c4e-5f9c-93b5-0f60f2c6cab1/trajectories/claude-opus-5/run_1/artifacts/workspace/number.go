package mpmath

import (
	"math/big"

	"github.com/mpmath/mpmath/internal/libmp"
	"github.com/mpmath/mpmath/internal/pyerr"
	"github.com/mpmath/mpmath/internal/pyfmt"
)

// Number is implemented by Mpf and Mpc.
type Number interface {
	String() string
	Repr() string
	isReal() bool
	context() *Context
}

// Mpf is a real arbitrary-precision floating-point number.
type Mpf struct {
	ctx *Context
	v   libmp.Mpf
}

// Mpc is a complex arbitrary-precision floating-point number.
type Mpc struct {
	ctx *Context
	v   libmp.Mpc
}

func (x Mpf) isReal() bool { return true }
func (z Mpc) isReal() bool { return false }

func (x Mpf) context() *Context { return x.ctx }
func (z Mpc) context() *Context { return z.ctx }

func (c *Context) makeMpf(v libmp.Mpf) Mpf { return Mpf{ctx: c, v: v} }
func (c *Context) makeMpc(v libmp.Mpc) Mpc { return Mpc{ctx: c, v: v} }

// Raw returns the sign, mantissa, exponent and bit count of x.
func (x Mpf) Raw() (int, *big.Int, int, int) {
	return x.v.Sign, x.v.Man, x.v.Exp, x.v.BC
}

// Real returns the real part of z.
func (z Mpc) Real() Mpf { return z.ctx.makeMpf(z.v.Re) }

// Imag returns the imaginary part of z.
func (z Mpc) Imag() Mpf { return z.ctx.makeMpf(z.v.Im) }

// String is Python's str() of an mpf.
func (x Mpf) String() string {
	o := libmp.DefaultStrOptions()
	o.Rnd = x.ctx.rounding
	return libmp.ToStr(x.v, x.ctx.strDigits(), o)
}

// Repr is Python's repr() of an mpf.
func (x Mpf) Repr() string {
	c := x.ctx
	o := libmp.DefaultStrOptions()
	o.Rnd = c.rounding
	if c.pretty {
		ndigits := c.strDigits()
		if c.prettyReprDps {
			ndigits = c.reprDigits()
		}
		return libmp.ToStr(x.v, ndigits, o)
	}
	return "mpf(" + pyfmt.ReprStr(libmp.ToStr(x.v, c.reprDigits(), o)) + ")"
}

// String is Python's str() of an mpc.
func (z Mpc) String() string {
	o := libmp.DefaultStrOptions()
	return "(" + libmp.McToStr(z.v, z.ctx.strDigits(), o) + ")"
}

// Repr is Python's repr() of an mpc.
func (z Mpc) Repr() string {
	c := z.ctx
	if c.pretty {
		ndigits := c.strDigits()
		if c.prettyReprDps {
			ndigits = c.reprDigits()
		}
		return "(" + libmp.McToStr(z.v, ndigits, libmp.DefaultStrOptions()) + ")"
	}
	o := libmp.DefaultStrOptions()
	o.Rnd = c.rounding
	re := pyfmt.ReprStr(libmp.ToStr(z.v.Re, c.reprDigits(), o))
	im := pyfmt.ReprStr(libmp.ToStr(z.v.Im, c.reprDigits(), o))
	return "mpc(real=" + re + ", imag=" + im + ")"
}

// Int is Python's int() of a number.
func (c *Context) Int(x Number) (r *big.Int, err error) {
	defer catch(&err)
	switch v := x.(type) {
	case Mpf:
		return libmp.ToInt(v.v, libmp.RoundFast), nil
	default:
		pyerr.Type("int() argument must be a string, a bytes-like object or a real number, not 'mpc'")
	}
	return nil, nil
}

// Float is Python's float() of a number.
func (c *Context) Float(x Number) (r float64, err error) {
	defer catch(&err)
	switch v := x.(type) {
	case Mpf:
		return libmp.ToFloat(v.v, c.rounding), nil
	default:
		pyerr.Type("float() argument must be a string or a real number, not 'mpc'")
	}
	return 0, nil
}

// Complex is Python's complex() of a number.
func (c *Context) Complex(x Number) (r complex128, err error) {
	defer catch(&err)
	switch v := x.(type) {
	case Mpf:
		return complex(libmp.ToFloat(v.v, c.rounding), 0), nil
	case Mpc:
		return libmp.McToComplex(v.v, c.rounding), nil
	}
	return 0, nil
}

// Bool is Python's bool() of a number.
func (c *Context) Bool(x Number) bool {
	switch v := x.(type) {
	case Mpf:
		return !v.v.IsZero()
	case Mpc:
		return libmp.McIsNonzero(v.v)
	}
	return false
}

// Hash is Python's hash() of a number.
func (c *Context) Hash(x Number) (r int64, err error) {
	defer catch(&err)
	switch v := x.(type) {
	case Mpf:
		return libmp.MpfHash(v.v), nil
	case Mpc:
		return libmp.McHash(v.v), nil
	}
	return 0, nil
}

// ManExp returns the mantissa and exponent of x.
func (x Mpf) ManExp() (m *big.Int, e int, err error) {
	defer catch(&err)
	man, exp := libmp.ToManExp(x.v, false)
	return man, exp, nil
}

// AsIntegerRatio returns integers p, q with x = p/q exactly.
func (x Mpf) AsIntegerRatio() (p *big.Int, q *big.Int, err error) {
	defer catch(&err)
	a, b := libmp.ToRational(x.v)
	return a, b, nil
}

// ToFixed converts x to a fixed-point big integer with prec fractional bits.
func (x Mpf) ToFixed(prec int) *big.Int {
	return libmp.ToFixed(x.v, prec)
}
