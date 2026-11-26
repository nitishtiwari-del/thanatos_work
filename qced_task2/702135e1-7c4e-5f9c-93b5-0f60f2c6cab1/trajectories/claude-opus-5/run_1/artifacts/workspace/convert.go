package mpmath

import (
	"math/big"
	"regexp"
	"strings"

	"github.com/mpmath/mpmath/internal/libmp"
	"github.com/mpmath/mpmath/internal/pyerr"
	"github.com/mpmath/mpmath/internal/pyfmt"
)

// getComplex recognises the string literals of a complex number, as the
// original's regular expression does.
var getComplex = regexp.MustCompile(`(?i)^\(?([+-]?(\d*(\.\d*)?(e[+-]?\d+)?|\d+/\d+))??([+-]?(\d*(\.\d*)?(e[+-]?\d+)?|\d+/\d+)\*?[ji])?\)?$`)

// pyInt returns the integer value of a Python int (which includes bool).
func pyInt(x any) (*big.Int, bool) {
	switch v := x.(type) {
	case int:
		return big.NewInt(int64(v)), true
	case int64:
		return big.NewInt(v), true
	case *big.Int:
		return v, true
	case bool:
		if v {
			return big.NewInt(1), true
		}
		return big.NewInt(0), true
	}
	return nil, false
}

// typeName is the name Python's error messages use for a value's type.
func typeName(x any) string {
	switch x.(type) {
	case int, int64, *big.Int:
		return "int"
	case bool:
		return "bool"
	case float64:
		return "float"
	case complex128:
		return "complex"
	case string:
		return "str"
	case *big.Rat:
		return "Fraction"
	case nil:
		return "NoneType"
	case []any:
		return "list"
	case Mpf:
		return "mpf"
	case Mpc:
		return "mpc"
	case RawMpf, ManExp:
		return "tuple"
	}
	return "object"
}

// pyRepr is the Python repr of a value passed to the API.
func pyRepr(x any) string {
	switch v := x.(type) {
	case int:
		return big.NewInt(int64(v)).String()
	case int64:
		return big.NewInt(v).String()
	case *big.Int:
		return v.String()
	case bool:
		return pyBool(v)
	case float64:
		return pyfmt.ReprFloat(v)
	case complex128:
		return pyfmt.ReprComplex(v)
	case string:
		return pyfmt.ReprStr(v)
	case *big.Rat:
		return "Fraction(" + v.Num().String() + ", " + v.Denom().String() + ")"
	case nil:
		return "None"
	case []any:
		parts := make([]string, len(v))
		for i, e := range v {
			parts[i] = pyRepr(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case Mpf:
		return v.Repr()
	case Mpc:
		return v.Repr()
	case RawMpf:
		return "(" + pyRepr(v.Sign) + ", " + v.Man.String() + ", " +
			pyRepr(v.Exp) + ", " + pyRepr(v.BC) + ")"
	case ManExp:
		return "(" + v.Man.String() + ", " + pyRepr(v.Exp) + ")"
	}
	return "object"
}

// truthy is Python's truth value of a value passed to the API.
func truthy(x any) bool {
	switch v := x.(type) {
	case nil:
		return false
	case bool:
		return v
	case int:
		return v != 0
	case int64:
		return v != 0
	case *big.Int:
		return v.Sign() != 0
	case float64:
		return v != 0
	case complex128:
		return v != 0
	case string:
		return v != ""
	case *big.Rat:
		return v.Sign() != 0
	case []any:
		return len(v) != 0
	case Mpf:
		return !v.v.IsZero()
	case Mpc:
		return libmp.McIsNonzero(v.v)
	}
	return true
}

// Convert converts x to an Mpf or an Mpc.
func (c *Context) Convert(x any) (r Number, err error) {
	defer catch(&err)
	return c.convert(x, true), nil
}

// convert is the original's ctx.convert.
func (c *Context) convert(x any, allowStrings bool) Number {
	switch v := x.(type) {
	case Mpf:
		return v
	case Mpc:
		return v
	case float64:
		return c.makeMpf(libmp.FromFloat(v, 53, libmp.RoundFast))
	case complex128:
		return c.makeMpc(libmp.Mpc{
			Re: libmp.FromFloat(real(v), 53, libmp.RoundFast),
			Im: libmp.FromFloat(imag(v), 53, libmp.RoundFast),
		})
	case *big.Rat:
		return c.makeMpf(libmp.FromRational(v.Num(), v.Denom(), c.prec, c.rounding))
	case string:
		if allowStrings {
			var res Number
			e := pyerr.Catch(func() {
				res = c.makeMpf(libmp.FromStr(v, c.prec, c.rounding, 0))
			})
			if e == nil {
				return res
			}
			if e.Class != "ValueError" {
				pyerr.Reraise(e)
			}
		}
		return c.convertFallback(x, allowStrings)
	}
	if n, ok := pyInt(x); ok {
		return c.makeMpf(libmp.FromInt(n, 0, libmp.RoundFast))
	}
	return c.convertFallback(x, allowStrings)
}

// convertFallback is the original's _convert_fallback.
func (c *Context) convertFallback(x any, allowStrings bool) Number {
	if s, ok := x.(string); ok && allowStrings {
		m := getComplex.FindStringSubmatch(strings.ReplaceAll(s, " ", ""))
		if m != nil {
			reStr := m[1]
			imStr := m[5]
			if imStr == "" {
				// The original calls rstrip on an unmatched group.
				pyerr.Attribute("'NoneType' object has no attribute 'rstrip'")
			}
			imStr = strings.TrimRight(imStr, "jiJI*")
			var reVal any = reStr
			if reStr == "" {
				reVal = 0
			}
			z, err := c.Mpc(c.convert(reVal, true), c.convert(imStr, true))
			if err != nil {
				pyerr.Raise("TypeError", err.Error())
			}
			return z
		}
	}
	pyerr.Type("cannot create mpf from " + pyRepr(x))
	return nil
}

// Mpf converts val to an mpf.
func (c *Context) Mpf(val any) (r Mpf, err error) {
	defer catch(&err)
	return c.mpf(val, c.prec, c.rounding, 0), nil
}

// MpfWith converts val to an mpf with the given keyword arguments.
func (c *Context) MpfWith(val any, o MpfOptions) (r Mpf, err error) {
	defer catch(&err)
	prec, rounding, base := c.prec, c.rounding, 0
	if o.Prec != nil || o.Dps != nil || o.Rounding != nil || o.Base != nil {
		if o.Prec != nil {
			prec = *o.Prec
		}
		if o.Dps != nil {
			prec = libmp.DpsToPrec(*o.Dps)
		}
		if o.Rounding != nil {
			rounding = *o.Rounding
		}
		if o.Base != nil {
			base = *o.Base
		}
	}
	return c.mpf(val, prec, rounding, base), nil
}

// mpf is the original's mpf() constructor.
func (c *Context) mpf(val any, prec int, rounding string, base int) Mpf {
	var v libmp.Mpf
	switch t := val.(type) {
	case Mpf:
		v = t.v
	case ManExp:
		return c.makeMpf(libmp.FromManExp(t.Man, t.Exp, prec, rounding))
	case RawMpf:
		v = libmp.Mpf{Sign: t.Sign, Man: t.Man, Exp: t.Exp, BC: t.BC}
		if v.Man == nil {
			v.Man = big.NewInt(0)
		}
		assertCanonical(v, prec)
	case string:
		v = libmp.FromStr(t, prec, rounding, base)
	default:
		v = c.mpfConvertArg(val, prec, rounding)
	}
	return c.makeMpf(libmp.MpfPos(v, prec, rounding))
}

// assertCanonical reproduces the assertions of the original's normalize,
// which a raw tuple from the caller must satisfy.
func assertCanonical(v libmp.Mpf, prec int) {
	if prec == 0 || (v.Man.Sign() == 0 && v.Exp != 0) {
		return
	}
	if v.Man.Sign() < 0 || v.BC != v.Man.BitLen() {
		pyerr.Raise("AssertionError", "")
	}
}

// mpfConvertArg is the original's mpf_convert_arg.
func (c *Context) mpfConvertArg(x any, prec int, rounding string) libmp.Mpf {
	if n, ok := pyInt(x); ok {
		return libmp.FromInt(n, 0, libmp.RoundFast)
	}
	switch v := x.(type) {
	case float64:
		return libmp.FromFloat(v, 53, libmp.RoundFast)
	case Mpf:
		return v.v
	case *big.Rat:
		return libmp.FromRational(v.Num(), v.Denom(), prec, rounding)
	}
	pyerr.Type("cannot create mpf from " + pyRepr(x))
	return libmp.FZero
}

// mpfConvertRhs converts the right-hand operand of an operation, reporting
// whether the conversion succeeded.
func (c *Context) mpfConvertRhs(x any) (Number, bool) {
	var r Number
	e := pyerr.Catch(func() {
		r = c.convert(x, false)
	})
	if e != nil {
		if e.Class == "TypeError" || e.IsValueError() {
			return nil, false
		}
		pyerr.Reraise(e)
	}
	return r, true
}

// Mpc builds a complex number from a real and an imaginary part.
func (c *Context) Mpc(re, im any) (r Mpc, err error) {
	defer catch(&err)
	return c.mpc(re, im), nil
}

func (c *Context) mpc(re, im any) Mpc {
	if s, ok := re.(string); ok {
		re = c.convert(s, true)
	}
	rReal, rImag := splitComplexArg(re)
	iReal, iImag := splitComplexArg(im)
	a := c.mpf(rReal, c.prec, c.rounding, 0)
	b := c.mpf(rImag, c.prec, c.rounding, 0)
	d := c.mpf(iReal, c.prec, c.rounding, 0)
	e := c.mpf(iImag, c.prec, c.rounding, 0)
	real := c.mpfBinary(a, e, libmp.MpfSub)
	imag := c.mpfBinary(b, d, libmp.MpfAdd)
	return c.makeMpc(libmp.Mpc{Re: real.v, Im: imag.v})
}

// splitComplexArg splits an argument of mpc() into its real and imaginary
// parts, as the original's constructor does.
func splitComplexArg(x any) (any, any) {
	switch v := x.(type) {
	case complex128:
		return real(v), imag(v)
	case Mpc:
		return v.Real(), v.Imag()
	}
	return x, 0
}

// mpfBinary applies a raw operation at the working precision.
func (c *Context) mpfBinary(a, b Mpf, f func(libmp.Mpf, libmp.Mpf, int, string) libmp.Mpf) Mpf {
	return c.makeMpf(f(a.v, b.v, c.prec, c.rounding))
}
