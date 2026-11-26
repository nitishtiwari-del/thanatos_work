package mpmath

import (
	"math/big"

	"github.com/mpmath/mpmath/internal/libmp"
	"github.com/mpmath/mpmath/internal/pyerr"
)

// binopError raises the TypeError Python raises for an unsupported pair of
// operands.
func binopError(op string, x, y any) {
	pyerr.Type("unsupported operand type(s) for " + op + ": '" +
		typeName(x) + "' and '" + typeName(y) + "'")
}

// isSequence reports whether a value is one of the Python sequences that
// support repetition and concatenation.
func isSequence(x any) bool {
	switch x.(type) {
	case string, []any, RawMpf, ManExp:
		return true
	}
	return false
}

// convertOperand converts an operand of an arithmetic operation, reporting
// whether the conversion succeeded. Only a TypeError means "not supported".
func (c *Context) convertOperand(x any) (Number, bool) {
	var r Number
	e := pyerr.Catch(func() {
		r = c.convert(x, false)
	})
	if e != nil {
		if e.Class == "TypeError" {
			return nil, false
		}
		pyerr.Reraise(e)
	}
	return r, true
}

// Add is Python's x + y.
func (c *Context) Add(x, y any) (r Number, err error) {
	defer catch(&err)
	return c.add(x, y), nil
}

func (c *Context) add(x, y any) Number {
	if v, ok := c.tryAdd(x, y); ok {
		return v
	}
	if v, ok := c.tryAdd(y, x); ok {
		return v
	}
	if isSequence(x) {
		pyerr.Type("can only concatenate " + typeName(x) + " (not \"" +
			typeName(y) + "\") to " + typeName(x))
	}
	binopError("+", x, y)
	return nil
}

// tryAdd implements __add__ and the identical __radd__ of both types.
func (c *Context) tryAdd(x, y any) (Number, bool) {
	switch xv := x.(type) {
	case Mpf:
		switch yv := y.(type) {
		case Mpf:
			return c.makeMpf(libmp.MpfAdd(xv.v, yv.v, c.prec, c.rounding)), true
		case Mpc:
			return c.makeMpc(libmp.McAddMpf(yv.v, xv.v, c.prec, c.rounding)), true
		}
		o, ok := c.convertOperand(y)
		if !ok {
			return nil, false
		}
		return c.tryAdd(x, o)
	case Mpc:
		switch yv := y.(type) {
		case Mpc:
			return c.makeMpc(libmp.McAdd(xv.v, yv.v, c.prec, c.rounding)), true
		case Mpf:
			return c.makeMpc(libmp.McAddMpf(xv.v, yv.v, c.prec, c.rounding)), true
		}
		o, ok := c.convertOperand(y)
		if !ok {
			return nil, false
		}
		return c.tryAdd(x, o)
	}
	return nil, false
}

// Sub is Python's x - y.
func (c *Context) Sub(x, y any) (r Number, err error) {
	defer catch(&err)
	return c.sub(x, y), nil
}

func (c *Context) sub(x, y any) Number {
	if v, ok := c.trySub(x, y); ok {
		return v
	}
	// The reflected operation converts the left operand and retries.
	if isNumber(y) {
		if o, ok := c.mpfConvertRhs(x); ok {
			if v, ok := c.trySub(o, y); ok {
				return v
			}
		}
	}
	binopError("-", x, y)
	return nil
}

func (c *Context) trySub(x, y any) (Number, bool) {
	switch xv := x.(type) {
	case Mpf:
		switch yv := y.(type) {
		case Mpf:
			return c.makeMpf(libmp.MpfSub(xv.v, yv.v, c.prec, c.rounding)), true
		case Mpc:
			return c.makeMpc(libmp.McMpfSub(xv.v, yv.v, c.prec, c.rounding)), true
		}
		o, ok := c.convertOperand(y)
		if !ok {
			return nil, false
		}
		return c.trySub(x, o)
	case Mpc:
		switch yv := y.(type) {
		case Mpc:
			return c.makeMpc(libmp.McSub(xv.v, yv.v, c.prec, c.rounding)), true
		case Mpf:
			return c.makeMpc(libmp.McSubMpf(xv.v, yv.v, c.prec, c.rounding)), true
		}
		o, ok := c.convertOperand(y)
		if !ok {
			return nil, false
		}
		return c.trySub(x, o)
	}
	return nil, false
}

// Mul is Python's x * y.
func (c *Context) Mul(x, y any) (r Number, err error) {
	defer catch(&err)
	return c.mul(x, y), nil
}

func (c *Context) mul(x, y any) Number {
	if v, ok := c.tryMul(x, y); ok {
		return v
	}
	if v, ok := c.tryMul(y, x); ok {
		return v
	}
	if isSequence(x) || isSequence(y) {
		other := x
		if isSequence(x) {
			other = y
		}
		pyerr.Type("can't multiply sequence by non-int of type '" + typeName(other) + "'")
	}
	binopError("*", x, y)
	return nil
}

func (c *Context) tryMul(x, y any) (Number, bool) {
	switch xv := x.(type) {
	case Mpf:
		switch yv := y.(type) {
		case Mpf:
			return c.makeMpf(libmp.MpfMul(xv.v, yv.v, c.prec, c.rounding)), true
		case Mpc:
			return c.makeMpc(libmp.McMulMpf(yv.v, xv.v, c.prec, c.rounding)), true
		}
		o, ok := c.convertOperand(y)
		if !ok {
			return nil, false
		}
		return c.tryMul(x, o)
	case Mpc:
		if n, ok := pyInt(y); ok {
			return c.makeMpc(libmp.McMulInt(xv.v, n, c.prec, c.rounding)), true
		}
		switch yv := y.(type) {
		case Mpc:
			return c.makeMpc(libmp.McMul(xv.v, yv.v, c.prec, c.rounding)), true
		case Mpf:
			return c.makeMpc(libmp.McMulMpf(xv.v, yv.v, c.prec, c.rounding)), true
		}
		o, ok := c.convertOperand(y)
		if !ok {
			return nil, false
		}
		return c.tryMul(x, o)
	}
	return nil, false
}

// Div is Python's x / y.
func (c *Context) Div(x, y any) (r Number, err error) {
	defer catch(&err)
	return c.div(x, y), nil
}

func (c *Context) div(x, y any) Number {
	if v, ok := c.tryDiv(x, y); ok {
		return v
	}
	if isNumber(y) {
		if o, ok := c.mpfConvertRhs(x); ok {
			if v, ok := c.tryDiv(o, y); ok {
				return v
			}
		}
	}
	binopError("/", x, y)
	return nil
}

func (c *Context) tryDiv(x, y any) (Number, bool) {
	switch xv := x.(type) {
	case Mpf:
		switch yv := y.(type) {
		case Mpf:
			return c.makeMpf(libmp.MpfDiv(xv.v, yv.v, c.prec, c.rounding)), true
		case Mpc:
			return c.makeMpc(libmp.McMpfDiv(xv.v, yv.v, c.prec, c.rounding)), true
		}
		o, ok := c.convertOperand(y)
		if !ok {
			return nil, false
		}
		return c.tryDiv(x, o)
	case Mpc:
		switch yv := y.(type) {
		case Mpc:
			return c.makeMpc(libmp.McDiv(xv.v, yv.v, c.prec, c.rounding)), true
		case Mpf:
			return c.makeMpc(libmp.McDivMpf(xv.v, yv.v, c.prec, c.rounding)), true
		}
		o, ok := c.convertOperand(y)
		if !ok {
			return nil, false
		}
		return c.tryDiv(x, o)
	}
	return nil, false
}

// Mod is Python's x % y.
func (c *Context) Mod(x, y any) (r Number, err error) {
	defer catch(&err)
	return c.mod(x, y), nil
}

func (c *Context) mod(x, y any) Number {
	if v, ok := c.tryMod(x, y); ok {
		return v
	}
	if _, ok := x.(string); ok && isNumber(y) {
		// The left operand formats the right one, which leaves it unused.
		pyerr.Type("not all arguments converted during string formatting")
	}
	fractionComplexFallback("%", x, y)
	if _, isMpf := y.(Mpf); isMpf {
		if o, ok := c.mpfConvertRhs(x); ok {
			if v, ok := c.tryMod(o, y); ok {
				return v
			}
			if _, isMpc := o.(Mpc); isMpc {
				// The real modulo converts its left operand and retries,
				// which never terminates for a complex one.
				pyerr.Raise("RecursionError", "maximum recursion depth exceeded")
			}
		}
	}
	binopError("%", x, y)
	return nil
}

// fractionComplexFallback raises the error Python's Fraction raises for an
// operation it cannot do with a complex left operand: it converts both
// operands to complex numbers and lets that operation fail.
func fractionComplexFallback(op string, x, y any) {
	if _, ok := x.(Mpc); !ok {
		return
	}
	if _, ok := y.(*big.Rat); !ok {
		return
	}
	pyerr.Type("unsupported operand type(s) for " + op + ": 'complex' and 'complex'")
}

func (c *Context) tryMod(x, y any) (Number, bool) {
	xv, ok := x.(Mpf)
	if !ok {
		return nil, false
	}
	switch yv := y.(type) {
	case Mpf:
		return c.makeMpf(libmp.MpfMod(xv.v, yv.v, c.prec, c.rounding)), true
	case Mpc:
		return nil, false
	}
	o, ok := c.convertOperand(y)
	if !ok {
		return nil, false
	}
	return c.tryMod(x, o)
}

// FloorDiv is Python's x // y.
func (c *Context) FloorDiv(x, y any) (r Number, err error) {
	defer catch(&err)
	return c.floorDiv(x, y), nil
}

func (c *Context) floorDiv(x, y any) Number {
	// Only mpf defines floor division, as (self - (self % other)) / other.
	if _, ok := x.(Mpf); !ok {
		fractionComplexFallback("//", x, y)
		binopError("//", x, y)
	}
	m := c.mod(x, y)
	return c.div(c.sub(x, m), y)
}

// DivMod is Python's divmod(x, y).
func (c *Context) DivMod(x, y any) (q Number, m Number, err error) {
	defer catch(&err)
	if _, ok := x.(Mpf); !ok {
		fractionComplexFallback("divmod()", x, y)
		binopError("divmod()", x, y)
	}
	mod := c.mod(x, y)
	return c.div(c.sub(x, mod), y), mod, nil
}

// Pow is Python's x ** y.
func (c *Context) Pow(x, y any) (r Number, err error) {
	defer catch(&err)
	return c.pow(x, y), nil
}

func (c *Context) pow(x, y any) Number {
	if v, ok := c.tryPow(x, y); ok {
		return v
	}
	if isNumber(y) {
		if o, ok := c.mpfConvertRhs(x); ok {
			if v, ok := c.tryPow(o, y); ok {
				return v
			}
		}
	}
	binopError("** or pow()", x, y)
	return nil
}

func (c *Context) tryPow(x, y any) (Number, bool) {
	switch xv := x.(type) {
	case Mpf:
		switch yv := y.(type) {
		case Mpf:
			var res Number
			e := pyerr.Catch(func() {
				res = c.makeMpf(libmp.MpfPow(xv.v, yv.v, c.prec, c.rounding))
			})
			if e == nil {
				return res, true
			}
			if e.Class != "ComplexResult" || c.trapComplex {
				pyerr.Reraise(e)
			}
			z := libmp.Mpc{Re: xv.v, Im: libmp.FZero}
			return c.makeMpc(libmp.McPowMpf(z, yv.v, c.prec, c.rounding)), true
		case Mpc:
			z := libmp.Mpc{Re: xv.v, Im: libmp.FZero}
			return c.makeMpc(libmp.McPow(z, yv.v, c.prec, c.rounding)), true
		}
		o, ok := c.convertOperand(y)
		if !ok {
			return nil, false
		}
		return c.tryPow(x, o)
	case Mpc:
		if n, ok := pyInt(y); ok {
			return c.makeMpc(libmp.McPowInt(xv.v, n, c.prec, c.rounding)), true
		}
		o, ok := c.mpfConvertRhs(y)
		if !ok {
			return nil, false
		}
		switch yv := o.(type) {
		case Mpf:
			return c.makeMpc(libmp.McPowMpf(xv.v, yv.v, c.prec, c.rounding)), true
		case Mpc:
			return c.makeMpc(libmp.McPow(xv.v, yv.v, c.prec, c.rounding)), true
		}
	}
	return nil, false
}

// Neg is Python's -x.
func (c *Context) Neg(x Number) (r Number, err error) {
	defer catch(&err)
	return c.neg(x), nil
}

func (c *Context) neg(x Number) Number {
	switch v := x.(type) {
	case Mpf:
		return c.makeMpf(libmp.MpfNeg(v.v, c.prec, c.rounding))
	case Mpc:
		return c.makeMpc(libmp.McNeg(v.v, c.prec, c.rounding))
	}
	return nil
}

// Pos is Python's +x, which rounds to the working precision.
func (c *Context) Pos(x Number) (r Number, err error) {
	defer catch(&err)
	return c.pos(x), nil
}

func (c *Context) pos(x Number) Number {
	switch v := x.(type) {
	case Mpf:
		return c.makeMpf(libmp.MpfPos(v.v, c.prec, c.rounding))
	case Mpc:
		return c.makeMpc(libmp.McPos(v.v, c.prec, c.rounding))
	}
	return nil
}

// Abs is Python's abs(x).
func (c *Context) Abs(x Number) (r Mpf, err error) {
	defer catch(&err)
	return c.abs(x), nil
}

func (c *Context) abs(x Number) Mpf {
	switch v := x.(type) {
	case Mpf:
		return c.makeMpf(libmp.MpfAbs(v.v, c.prec, c.rounding))
	case Mpc:
		return c.makeMpf(libmp.McAbs(v.v, c.prec, c.rounding))
	}
	return Mpf{}
}

// Conjugate is the conjugate method of a number.
func (c *Context) Conjugate(x Number) (r Number, err error) {
	defer catch(&err)
	return c.conjugate(x), nil
}

func (c *Context) conjugate(x Number) Number {
	switch v := x.(type) {
	case Mpf:
		return v
	case Mpc:
		return c.makeMpc(libmp.McConjugate(v.v, c.prec, c.rounding))
	}
	return nil
}

// Eq is Python's x == y.
func (c *Context) Eq(x, y any) (r bool, err error) {
	defer catch(&err)
	return c.eq(x, y), nil
}

func (c *Context) eq(x, y any) bool {
	if v, ok := c.tryEq(x, y); ok {
		return v
	}
	if v, ok := c.tryEq(y, x); ok {
		return v
	}
	if v, ok := pyEqRaw(x, y); ok {
		return v
	}
	// Python falls back to identity comparison, which is false here.
	return false
}

// pyEqRaw compares two plain Python values for equality.
func pyEqRaw(x, y any) (bool, bool) {
	if xs, ok := x.(string); ok {
		if ys, ok := y.(string); ok {
			return xs == ys, true
		}
		return false, true
	}
	if xc, ok := x.(complex128); ok {
		if yc, ok := y.(complex128); ok {
			return xc == yc, true
		}
		if r, ok := pyRat(y); ok {
			f, _ := r.Float64()
			return imag(xc) == 0 && real(xc) == f, true
		}
		return false, true
	}
	if _, ok := y.(complex128); ok {
		return pyEqRaw(y, x)
	}
	if cmp, ok := pyCompareRaw(x, y); ok {
		return cmp == 0, true
	}
	if x == nil || y == nil {
		return x == nil && y == nil, true
	}
	return false, false
}

// pyRat converts a Python number to an exact rational, reporting whether it
// is a finite number at all.
func pyRat(x any) (*big.Rat, bool) {
	if n, ok := pyInt(x); ok {
		return new(big.Rat).SetInt(n), true
	}
	switch v := x.(type) {
	case float64:
		r := new(big.Rat).SetFloat64(v)
		if r == nil {
			return nil, false
		}
		return r, true
	case *big.Rat:
		return v, true
	}
	return nil, false
}

// pyCompareRaw orders two plain Python numbers exactly, as Python does.
func pyCompareRaw(x, y any) (int, bool) {
	a, aok := pyRat(x)
	b, bok := pyRat(y)
	if aok && bok {
		return a.Cmp(b), true
	}
	// Infinities and NaN only occur as floats here.
	af, aIsFloat := x.(float64)
	bf, bIsFloat := y.(float64)
	if (aIsFloat || aok) && (bIsFloat || bok) {
		if !aIsFloat {
			f, _ := a.Float64()
			af = f
		}
		if !bIsFloat {
			f, _ := b.Float64()
			bf = f
		}
		switch {
		case af != af || bf != bf:
			return 0, false
		case af < bf:
			return -1, true
		case af > bf:
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

func (c *Context) tryEq(x, y any) (bool, bool) {
	switch xv := x.(type) {
	case Mpf:
		switch yv := y.(type) {
		case Mpf:
			return libmp.MpfEq(xv.v, yv.v), true
		case Mpc:
			return yv.v.Im.Eq(libmp.FZero) && libmp.MpfEq(yv.v.Re, xv.v), true
		}
		o, ok := c.convertOperand(y)
		if !ok {
			return false, false
		}
		return c.tryEq(x, o)
	case Mpc:
		if _, ok := y.(string); ok {
			return false, true
		}
		switch yv := y.(type) {
		case Mpc:
			return xv.v.Re.Eq(yv.v.Re) && xv.v.Im.Eq(yv.v.Im), true
		case Mpf:
			return libmp.MpfEq(xv.v.Re, yv.v) && libmp.MpfEq(xv.v.Im, libmp.FZero), true
		}
		o, ok := c.mpfConvertRhs(y)
		if !ok {
			return false, false
		}
		return c.tryEq(x, o)
	}
	return false, false
}

// Ne is Python's x != y.
func (c *Context) Ne(x, y any) (r bool, err error) {
	defer catch(&err)
	return !c.eq(x, y), nil
}

// Lt is Python's x < y.
func (c *Context) Lt(x, y any) (r bool, err error) {
	defer catch(&err)
	return c.compare(x, y, "<"), nil
}

// Le is Python's x <= y.
func (c *Context) Le(x, y any) (r bool, err error) {
	defer catch(&err)
	return c.compare(x, y, "<="), nil
}

// Gt is Python's x > y.
func (c *Context) Gt(x, y any) (r bool, err error) {
	defer catch(&err)
	return c.compare(x, y, ">"), nil
}

// Ge is Python's x >= y.
func (c *Context) Ge(x, y any) (r bool, err error) {
	defer catch(&err)
	return c.compare(x, y, ">="), nil
}

// compare orders two values, raising the TypeError Python raises when one of
// them does not support the comparison.
func (c *Context) compare(x, y any, op string) bool {
	if xv, ok := x.(Mpf); ok {
		if v, ok := c.mpfCompare(xv, y, op); ok {
			return v
		}
	} else if yv, ok := y.(Mpf); ok {
		// The reflected comparison swaps the operands.
		if v, ok := c.mpfCompare(yv, x, reflectOp(op)); ok {
			return v
		}
	} else if !isNumber(x) && !isNumber(y) {
		if cmp, ok := pyCompareRaw(x, y); ok {
			switch op {
			case "<":
				return cmp < 0
			case "<=":
				return cmp <= 0
			case ">":
				return cmp > 0
			}
			return cmp >= 0
		}
		if isNaNFloat(x) || isNaNFloat(y) {
			return false
		}
	}
	pyerr.Type("'" + op + "' not supported between instances of '" +
		typeName(x) + "' and '" + typeName(y) + "'")
	return false
}

func reflectOp(op string) string {
	switch op {
	case "<":
		return ">"
	case "<=":
		return ">="
	case ">":
		return "<"
	}
	return "<="
}

// mpfCompare implements _mpf._cmp.
func (c *Context) mpfCompare(x Mpf, other any, op string) (bool, bool) {
	var t libmp.Mpf
	switch o := other.(type) {
	case Mpf:
		t = o.v
	case Mpc:
		// The original passes the complex value to the raw comparison,
		// which fails when it tries to unpack it.
		if x.v.IsNan() {
			return false, true
		}
		pyerr.Type("cannot unpack non-iterable mpc object")
	default:
		conv, ok := c.mpfConvertRhs(other)
		if !ok {
			return false, false
		}
		return c.mpfCompare(x, conv, op)
	}
	switch op {
	case "<":
		return libmp.MpfLt(x.v, t), true
	case "<=":
		return libmp.MpfLe(x.v, t), true
	case ">":
		return libmp.MpfGt(x.v, t), true
	}
	return libmp.MpfGe(x.v, t), true
}

// isNaNFloat reports whether a value is a float NaN, which compares false
// against everything.
func isNaNFloat(x any) bool {
	f, ok := x.(float64)
	return ok && f != f
}

// isNumber reports whether a value is an Mpf or an Mpc.
func isNumber(x any) bool {
	switch x.(type) {
	case Mpf, Mpc:
		return true
	}
	return false
}
