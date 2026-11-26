// Python operators: arithmetic, comparison, subscription and iteration.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

import (
	"math"
	"math/big"
	"math/cmplx"
	"strings"
)

func notSubscriptable(v Value) *Exc {
	return TypeErrorf("'%s' object is not subscriptable", TypeName(v))
}

// ---------------------------------------------------------------------------
// numeric coercion helpers

func asIntBig(v Value) (*big.Int, bool) {
	switch t := v.(type) {
	case *Int:
		return t.i, true
	case *boolVal:
		if t.b {
			return big.NewInt(1), true
		}
		return big.NewInt(0), true
	}
	return nil, false
}

func asFloat(v Value) (float64, bool) {
	switch t := v.(type) {
	case *Float:
		return t.f, true
	case *Int:
		f, _ := new(big.Float).SetInt(t.i).Float64()
		return f, true
	case *boolVal:
		if t.b {
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

func isNumber(v Value) bool {
	switch v.(type) {
	case *Int, *Float, *boolVal, *Complex:
		return true
	}
	return false
}

// smallInts caches the int objects CPython keeps interned, so that "is"
// comparisons on small numbers behave as they do there.
var smallInts [262]*Int

func init() {
	for i := range smallInts {
		smallInts[i] = &Int{i: big.NewInt(int64(i - 5))}
	}
}

func bigToValue(i *big.Int) Value {
	if i.IsInt64() {
		n := i.Int64()
		if n >= -5 && n <= 256 {
			return smallInts[n+5]
		}
	}
	return &Int{i: i}
}

// bigToFloat converts a big integer to a float, raising OverflowError when
// it does not fit.
func bigToFloat(i *big.Int) (float64, error) {
	f, acc := new(big.Float).SetInt(i).Float64()
	if math.IsInf(f, 0) {
		return 0, OverflowErrorf("int too large to convert to float")
	}
	_ = acc
	return f, nil
}

// ---------------------------------------------------------------------------
// BinaryOp

// BinaryOp applies a binary operator.
func BinaryOp(op string, a, b Value) (Value, error) {
	switch op {
	case "+":
		return opAdd(a, b)
	case "-":
		return opSub(a, b)
	case "*":
		return opMul(a, b)
	case "/":
		return opTrueDiv(a, b)
	case "//":
		return opFloorDiv(a, b)
	case "%":
		return opMod(a, b)
	case "**":
		return opPow(a, b)
	case "<<", ">>", "&", "|", "^":
		return opBitwise(op, a, b)
	case "@":
		return nil, unsupportedOperand(op, a, b)
	}
	return nil, TypeErrorf("unsupported operator %s", op)
}

func unsupportedOperand(op string, a, b Value) *Exc {
	return TypeErrorf("unsupported operand type(s) for %s: '%s' and '%s'",
		op, TypeName(a), TypeName(b))
}

func opAdd(a, b Value) (Value, error) {
	if ca, ok := a.(*Complex); ok {
		if cb, ok2 := toComplex(b); ok2 {
			return NewComplex(ca.re+cb.re, ca.im+cb.im), nil
		}
		return nil, unsupportedOperand("+", a, b)
	}
	if cb, ok := b.(*Complex); ok {
		if ca, ok2 := toComplex(a); ok2 {
			return NewComplex(ca.re+cb.re, ca.im+cb.im), nil
		}
		return nil, unsupportedOperand("+", a, b)
	}
	if ia, ok := asIntBig(a); ok {
		if ib, ok := asIntBig(b); ok {
			return bigToValue(new(big.Int).Add(ia, ib)), nil
		}
	}
	if isNumber(a) && isNumber(b) {
		fa, _ := asFloat(a)
		fb, _ := asFloat(b)
		return NewFloat(fa + fb), nil
	}
	switch ta := a.(type) {
	case *Str:
		if tb, ok := b.(*Str); ok {
			return NewStr(ta.s + tb.s), nil
		}
		return nil, TypeErrorf("can only concatenate str (not \"%s\") to str", TypeName(b))
	case *Bytes:
		if tb, ok := b.(*Bytes); ok {
			out := make([]byte, 0, len(ta.b)+len(tb.b))
			out = append(out, ta.b...)
			out = append(out, tb.b...)
			return NewBytes(out), nil
		}
		return nil, TypeErrorf("can't concat %s to bytes", TypeName(b))
	case *List:
		if tb, ok := b.(*List); ok {
			out := make([]Value, 0, len(ta.items)+len(tb.items))
			out = append(out, ta.items...)
			out = append(out, tb.items...)
			return NewList(out...), nil
		}
		return nil, TypeErrorf("can only concatenate list (not \"%s\") to list", TypeName(b))
	case *Tuple:
		if tb, ok := b.(*Tuple); ok {
			out := make([]Value, 0, len(ta.items)+len(tb.items))
			out = append(out, ta.items...)
			out = append(out, tb.items...)
			return NewTuple(out...), nil
		}
		return nil, TypeErrorf("can only concatenate tuple (not \"%s\") to tuple", TypeName(b))
	}
	return nil, unsupportedOperand("+", a, b)
}

func toComplex(v Value) (*Complex, bool) {
	switch t := v.(type) {
	case *Complex:
		return t, true
	case *Int, *Float, *boolVal:
		f, _ := asFloat(v)
		return NewComplex(f, 0), true
	}
	return nil, false
}

func opSub(a, b Value) (Value, error) {
	if ca, ok := a.(*Complex); ok {
		if cb, ok2 := toComplex(b); ok2 {
			return NewComplex(ca.re-cb.re, ca.im-cb.im), nil
		}
		return nil, unsupportedOperand("-", a, b)
	}
	if cb, ok := b.(*Complex); ok {
		if ca, ok2 := toComplex(a); ok2 {
			return NewComplex(ca.re-cb.re, ca.im-cb.im), nil
		}
		return nil, unsupportedOperand("-", a, b)
	}
	if ia, ok := asIntBig(a); ok {
		if ib, ok := asIntBig(b); ok {
			return bigToValue(new(big.Int).Sub(ia, ib)), nil
		}
	}
	if isNumber(a) && isNumber(b) {
		fa, _ := asFloat(a)
		fb, _ := asFloat(b)
		return NewFloat(fa - fb), nil
	}
	if sa, ok := a.(*Set); ok {
		if sb, ok := b.(*Set); ok {
			return setDifference(sa, []Value{sb})
		}
	}
	return nil, unsupportedOperand("-", a, b)
}

func opMul(a, b Value) (Value, error) {
	if ca, ok := a.(*Complex); ok {
		if cb, ok2 := toComplex(b); ok2 {
			r := complex(ca.re, ca.im) * complex(cb.re, cb.im)
			return NewComplex(real(r), imag(r)), nil
		}
		return nil, unsupportedOperand("*", a, b)
	}
	if cb, ok := b.(*Complex); ok {
		if ca, ok2 := toComplex(a); ok2 {
			r := complex(ca.re, ca.im) * complex(cb.re, cb.im)
			return NewComplex(real(r), imag(r)), nil
		}
		return nil, unsupportedOperand("*", a, b)
	}
	if ia, ok := asIntBig(a); ok {
		if ib, ok := asIntBig(b); ok {
			return bigToValue(new(big.Int).Mul(ia, ib)), nil
		}
	}
	if isNumber(a) && isNumber(b) {
		fa, _ := asFloat(a)
		fb, _ := asFloat(b)
		return NewFloat(fa * fb), nil
	}
	// sequence repetition
	if seq, n, ok, err := repeatArgs(a, b); ok {
		return seq, err
	} else if err != nil {
		return nil, err
	} else {
		_ = n
	}
	return nil, unsupportedOperand("*", a, b)
}

func repeatArgs(a, b Value) (Value, int, bool, error) {
	if isSequence(a) {
		n, err := repeatCount(a, b)
		if err != nil {
			return nil, 0, true, err
		}
		v, err := repeatSeq(a, n)
		return v, n, true, err
	}
	if isSequence(b) {
		n, err := repeatCount(b, a)
		if err != nil {
			return nil, 0, true, err
		}
		v, err := repeatSeq(b, n)
		return v, n, true, err
	}
	return nil, 0, false, nil
}

func isSequence(v Value) bool {
	switch v.(type) {
	case *Str, *Bytes, *List, *Tuple:
		return true
	}
	return false
}

func repeatCount(seq, n Value) (int, error) {
	i, ok := asIntBig(n)
	if !ok {
		return 0, TypeErrorf("can't multiply sequence by non-int of type '%s'", TypeName(n))
	}
	if !i.IsInt64() {
		return 0, OverflowErrorf("cannot fit 'int' into an index-sized integer")
	}
	v := i.Int64()
	if v < 0 {
		v = 0
	}
	if v > 1<<24 {
		return 0, NewExc(MemoryErrorType)
	}
	return int(v), nil
}

func repeatSeq(seq Value, n int) (Value, error) {
	switch t := seq.(type) {
	case *Str:
		return NewStr(strings.Repeat(t.s, n)), nil
	case *Bytes:
		out := make([]byte, 0, len(t.b)*n)
		for i := 0; i < n; i++ {
			out = append(out, t.b...)
		}
		return NewBytes(out), nil
	case *List:
		out := make([]Value, 0, len(t.items)*n)
		for i := 0; i < n; i++ {
			out = append(out, t.items...)
		}
		return NewList(out...), nil
	case *Tuple:
		out := make([]Value, 0, len(t.items)*n)
		for i := 0; i < n; i++ {
			out = append(out, t.items...)
		}
		return NewTuple(out...), nil
	}
	return nil, TypeErrorf("can't multiply sequence")
}

func opTrueDiv(a, b Value) (Value, error) {
	if ca, ok := toComplexIfAny(a, b); ok {
		cb, _ := toComplex(b)
		if ca2, ok2 := toComplex(a); ok2 {
			if cb.re == 0 && cb.im == 0 {
				return nil, ZeroDivisionErrorf("complex division by zero")
			}
			r := complex(ca2.re, ca2.im) / complex(cb.re, cb.im)
			return NewComplex(real(r), imag(r)), nil
		}
		_ = ca
	}
	if !isNumber(a) || !isNumber(b) {
		return nil, unsupportedOperand("/", a, b)
	}
	if ia, ok := asIntBig(a); ok {
		if ib, ok := asIntBig(b); ok {
			if ib.Sign() == 0 {
				return nil, ZeroDivisionErrorf("division by zero")
			}
			q := new(big.Rat).SetFrac(ia, ib)
			f, _ := q.Float64()
			if math.IsInf(f, 0) {
				return nil, OverflowErrorf("integer division result too large for a float")
			}
			return NewFloat(f), nil
		}
	}
	fa, _ := asFloat(a)
	fb, _ := asFloat(b)
	if fb == 0 {
		return nil, ZeroDivisionErrorf("float division by zero")
	}
	return NewFloat(fa / fb), nil
}

func toComplexIfAny(a, b Value) (*Complex, bool) {
	if c, ok := a.(*Complex); ok {
		if _, ok2 := toComplex(b); ok2 {
			return c, true
		}
	}
	if c, ok := b.(*Complex); ok {
		if _, ok2 := toComplex(a); ok2 {
			return c, true
		}
	}
	return nil, false
}

func opFloorDiv(a, b Value) (Value, error) {
	if !isNumber(a) || !isNumber(b) {
		return nil, unsupportedOperand("//", a, b)
	}
	if _, ok := a.(*Complex); ok {
		return nil, TypeErrorf("can't take floor of complex number.")
	}
	if _, ok := b.(*Complex); ok {
		return nil, TypeErrorf("can't take floor of complex number.")
	}
	if ia, ok := asIntBig(a); ok {
		if ib, ok := asIntBig(b); ok {
			if ib.Sign() == 0 {
				return nil, ZeroDivisionErrorf("integer division or modulo by zero")
			}
			q := new(big.Int)
			m := new(big.Int)
			q.DivMod(ia, ib, m)
			if ib.Sign() < 0 && m.Sign() != 0 {
				// big.Int DivMod uses Euclidean division; adjust to floor.
				q = new(big.Int).Quo(ia, ib)
				r := new(big.Int).Rem(ia, ib)
				if r.Sign() != 0 && (r.Sign() < 0) != (ib.Sign() < 0) {
					q.Sub(q, big.NewInt(1))
				}
			}
			return bigToValue(q), nil
		}
	}
	fa, _ := asFloat(a)
	fb, _ := asFloat(b)
	if fb == 0 {
		return nil, ZeroDivisionErrorf("float floor division by zero")
	}
	return NewFloat(math.Floor(fa / fb)), nil
}

func opMod(a, b Value) (Value, error) {
	if sa, ok := a.(*Str); ok {
		return strFormatPercent(sa.s, b)
	}
	if ba, ok := a.(*Bytes); ok {
		if _, isInt := asIntBig(b); !isInt {
			return nil, unsupportedOperand("%", ba, b)
		}
	}
	if !isNumber(a) || !isNumber(b) {
		return nil, unsupportedOperand("%", a, b)
	}
	if ia, ok := asIntBig(a); ok {
		if ib, ok := asIntBig(b); ok {
			if ib.Sign() == 0 {
				return nil, ZeroDivisionErrorf("integer modulo by zero")
			}
			m := new(big.Int).Mod(ia, ib) // non-negative
			if m.Sign() != 0 && ib.Sign() < 0 {
				m.Add(m, ib)
			}
			return bigToValue(m), nil
		}
	}
	fa, _ := asFloat(a)
	fb, _ := asFloat(b)
	if fb == 0 {
		return nil, ZeroDivisionErrorf("float modulo")
	}
	m := math.Mod(fa, fb)
	if m != 0 && (m < 0) != (fb < 0) {
		m += fb
	}
	return NewFloat(m), nil
}

func opPow(a, b Value) (Value, error) {
	if _, ok := a.(*Complex); ok {
		ca, _ := toComplex(a)
		cb, ok2 := toComplex(b)
		if !ok2 {
			return nil, unsupportedOperand("**", a, b)
		}
		r := cmplx.Pow(complex(ca.re, ca.im), complex(cb.re, cb.im))
		return NewComplex(real(r), imag(r)), nil
	}
	if _, ok := b.(*Complex); ok {
		ca, ok2 := toComplex(a)
		cb, _ := toComplex(b)
		if !ok2 {
			return nil, unsupportedOperand("**", a, b)
		}
		r := cmplx.Pow(complex(ca.re, ca.im), complex(cb.re, cb.im))
		return NewComplex(real(r), imag(r)), nil
	}
	if !isNumber(a) || !isNumber(b) {
		return nil, unsupportedOperand("**", a, b)
	}
	if ia, ok := asIntBig(a); ok {
		if ib, ok := asIntBig(b); ok {
			if ib.Sign() >= 0 {
				if !ib.IsInt64() || ib.Int64() > 1<<22 {
					return nil, NewExc(MemoryErrorType)
				}
				return bigToValue(new(big.Int).Exp(ia, ib, nil)), nil
			}
			if ia.Sign() == 0 {
				return nil, ZeroDivisionErrorf("0.0 cannot be raised to a negative power")
			}
			fa, err := bigToFloat(ia)
			if err != nil {
				return nil, err
			}
			fb, err := bigToFloat(ib)
			if err != nil {
				return nil, err
			}
			return NewFloat(math.Pow(fa, fb)), nil
		}
	}
	fa, _ := asFloat(a)
	fb, _ := asFloat(b)
	if fa == 0 && fb < 0 {
		return nil, ZeroDivisionErrorf("0.0 cannot be raised to a negative power")
	}
	if fa < 0 && fb != math.Trunc(fb) {
		r := cmplx.Pow(complex(fa, 0), complex(fb, 0))
		return NewComplex(real(r), imag(r)), nil
	}
	return NewFloat(math.Pow(fa, fb)), nil
}

func opBitwise(op string, a, b Value) (Value, error) {
	// set operations
	if sa, ok := a.(*Set); ok {
		if sb, ok := b.(*Set); ok {
			switch op {
			case "|":
				return setUnion(sa, []Value{sb})
			case "&":
				return setIntersection(sa, []Value{sb})
			case "^":
				return setSymmetricDifference(sa, sb)
			}
		}
		return nil, unsupportedOperand(op, a, b)
	}
	ia, ok1 := asIntBig(a)
	ib, ok2 := asIntBig(b)
	if !ok1 || !ok2 {
		return nil, unsupportedOperand(op, a, b)
	}
	_, aIsBool := a.(*boolVal)
	_, bIsBool := b.(*boolVal)
	bothBool := aIsBool && bIsBool
	var r *big.Int
	switch op {
	case "&":
		r = new(big.Int).And(ia, ib)
	case "|":
		r = new(big.Int).Or(ia, ib)
	case "^":
		r = new(big.Int).Xor(ia, ib)
	case "<<":
		if ib.Sign() < 0 {
			return nil, ValueErrorf("negative shift count")
		}
		if !ib.IsInt64() || ib.Int64() > 1<<20 {
			return nil, NewExc(MemoryErrorType)
		}
		r = new(big.Int).Lsh(ia, uint(ib.Int64()))
	case ">>":
		if ib.Sign() < 0 {
			return nil, ValueErrorf("negative shift count")
		}
		if !ib.IsInt64() {
			return nil, OverflowErrorf("Python int too large to convert to C ssize_t")
		}
		n := ib.Int64()
		if n > 1<<24 {
			if ia.Sign() < 0 {
				return bigToValue(big.NewInt(-1)), nil
			}
			return bigToValue(big.NewInt(0)), nil
		}
		r = new(big.Int).Rsh(ia, uint(n))
	}
	if bothBool && (op == "&" || op == "|" || op == "^") {
		return NewBool(r.Sign() != 0), nil
	}
	return bigToValue(r), nil
}

// UnaryOp applies a unary operator.
func UnaryOp(op string, v Value) (Value, error) {
	switch op {
	case "-":
		switch t := v.(type) {
		case *Int:
			return bigToValue(new(big.Int).Neg(t.i)), nil
		case *boolVal:
			i, _ := asIntBig(v)
			return bigToValue(new(big.Int).Neg(i)), nil
		case *Float:
			return NewFloat(-t.f), nil
		case *Complex:
			return NewComplex(-t.re, -t.im), nil
		}
		return nil, TypeErrorf("bad operand type for unary -: '%s'", TypeName(v))
	case "+":
		switch v.(type) {
		case *Int, *Float, *Complex:
			return v, nil
		case *boolVal:
			i, _ := asIntBig(v)
			return bigToValue(i), nil
		}
		return nil, TypeErrorf("bad operand type for unary +: '%s'", TypeName(v))
	case "~":
		if i, ok := asIntBig(v); ok {
			return bigToValue(new(big.Int).Not(i)), nil
		}
		return nil, TypeErrorf("bad operand type for unary ~: '%s'", TypeName(v))
	case "not":
		b, err := Truth(v)
		if err != nil {
			return nil, err
		}
		return NewBool(!b), nil
	}
	return nil, TypeErrorf("unsupported unary operator %s", op)
}

// ---------------------------------------------------------------------------
// comparison

// Identical reports whether two values are the same object.
func Identical(a, b Value) bool {
	if a == b {
		return true
	}
	// Small ints and interned strings are not shared in this implementation;
	// identity is reference identity otherwise.
	return false
}

func valueEqual(a, b Value) (bool, error) {
	v, err := Compare(a, b, "==")
	if err != nil {
		return false, err
	}
	return Truth(v)
}

// Equal reports whether a == b.
func Equal(a, b Value) (bool, error) { return valueEqual(a, b) }

// Compare applies a comparison operator.
func Compare(a, b Value, op string) (Value, error) {
	switch op {
	case "is":
		return NewBool(Identical(a, b)), nil
	case "is not":
		return NewBool(!Identical(a, b)), nil
	case "in", "not in":
		c, err := Contains(b, a)
		if err != nil {
			return nil, err
		}
		if op == "not in" {
			return NewBool(!c), nil
		}
		return NewBool(c), nil
	case "==", "!=":
		eq, err := eqValues(a, b)
		if err != nil {
			return nil, err
		}
		if op == "!=" {
			return NewBool(!eq), nil
		}
		return NewBool(eq), nil
	}
	r, err := richCompare(a, b, op)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func eqValues(a, b Value) (bool, error) {
	if a == b {
		switch a.(type) {
		case *Float:
			f := a.(*Float).f
			if math.IsNaN(f) {
				return false, nil
			}
		}
		return true, nil
	}
	if isNumber(a) && isNumber(b) {
		return numEqual(a, b), nil
	}
	switch ta := a.(type) {
	case *noneType:
		_, ok := b.(*noneType)
		return ok, nil
	case *Str:
		if tb, ok := b.(*Str); ok {
			return ta.s == tb.s, nil
		}
		return false, nil
	case *Bytes:
		if tb, ok := b.(*Bytes); ok {
			return string(ta.b) == string(tb.b), nil
		}
		return false, nil
	case *List:
		if tb, ok := b.(*List); ok {
			return seqEqual(ta.items, tb.items)
		}
		return false, nil
	case *Tuple:
		if tb, ok := b.(*Tuple); ok {
			return seqEqual(ta.items, tb.items)
		}
		return false, nil
	case *Dict:
		if tb, ok := b.(*Dict); ok {
			return dictEqual(ta, tb)
		}
		return false, nil
	case *Set:
		if tb, ok := b.(*Set); ok {
			return ta.Equal(tb)
		}
		return false, nil
	case *Range:
		if tb, ok := b.(*Range); ok {
			return rangeEqual(ta, tb), nil
		}
		return false, nil
	case *Slice:
		if tb, ok := b.(*Slice); ok {
			e1, err := seqEqual([]Value{ta.start, ta.stop, ta.step},
				[]Value{tb.start, tb.stop, tb.step})
			return e1, err
		}
		return false, nil
	case *DictView:
		if tb, ok := b.(*DictView); ok {
			return seqEqual(ta.list(), tb.list())
		}
		return false, nil
	case *Object:
		return false, nil
	}
	return false, nil
}

func rangeEqual(a, b *Range) bool {
	la := a.RangeLen()
	lb := b.RangeLen()
	if la.Cmp(lb) != 0 {
		return false
	}
	if la.Sign() == 0 {
		return true
	}
	if a.start.Cmp(b.start) != 0 {
		return false
	}
	if la.Cmp(big.NewInt(1)) == 0 {
		return true
	}
	return a.step.Cmp(b.step) == 0
}

func seqEqual(a, b []Value) (bool, error) {
	if len(a) != len(b) {
		return false, nil
	}
	for i := range a {
		eq, err := eqValues(a[i], b[i])
		if err != nil {
			return false, err
		}
		if !eq {
			return false, nil
		}
	}
	return true, nil
}

func dictEqual(a, b *Dict) (bool, error) {
	ae := a.entries
	be := b.entries
	if a.IsScope() || b.IsScope() {
		return false, nil
	}
	if len(ae) != len(be) {
		return false, nil
	}
	for _, e := range ae {
		v, ok, err := b.GetItem(e.key)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
		eq, err := eqValues(e.val, v)
		if err != nil {
			return false, err
		}
		if !eq {
			return false, nil
		}
	}
	return true, nil
}

func numEqual(a, b Value) bool {
	if ia, ok := asIntBig(a); ok {
		if ib, ok := asIntBig(b); ok {
			return ia.Cmp(ib) == 0
		}
	}
	if ca, ok := a.(*Complex); ok {
		cb, ok2 := toComplex(b)
		return ok2 && ca.re == cb.re && ca.im == cb.im
	}
	if cb, ok := b.(*Complex); ok {
		ca, ok2 := toComplex(a)
		return ok2 && ca.re == cb.re && ca.im == cb.im
	}
	// int/float mixed: compare exactly
	if ia, ok := asIntBig(a); ok {
		fb, _ := asFloat(b)
		return cmpBigFloat(ia, fb) == 0
	}
	if ib, ok := asIntBig(b); ok {
		fa, _ := asFloat(a)
		return cmpBigFloat(ib, fa) == 0
	}
	fa, _ := asFloat(a)
	fb, _ := asFloat(b)
	return fa == fb
}

func cmpBigFloat(i *big.Int, f float64) int {
	if math.IsNaN(f) {
		return 2 // unordered
	}
	if math.IsInf(f, 1) {
		return -1
	}
	if math.IsInf(f, -1) {
		return 1
	}
	bf := new(big.Float).SetFloat64(f)
	return new(big.Float).SetInt(i).Cmp(bf)
}

func richCompare(a, b Value, op string) (Value, error) {
	c, ok, err := compareOrder(a, b)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, TypeErrorf("'%s' not supported between instances of '%s' and '%s'",
			op, TypeName(a), TypeName(b))
	}
	if c == 2 {
		// NaN involved: all order comparisons are false
		return False, nil
	}
	switch op {
	case "<":
		return NewBool(c < 0), nil
	case "<=":
		return NewBool(c <= 0), nil
	case ">":
		return NewBool(c > 0), nil
	case ">=":
		return NewBool(c >= 0), nil
	}
	return nil, TypeErrorf("bad comparison operator %s", op)
}

// compareOrder returns -1, 0, 1 or 2 (unordered) and whether the types are
// comparable.
func compareOrder(a, b Value) (int, bool, error) {
	if isNumber(a) && isNumber(b) {
		if _, ok := a.(*Complex); ok {
			return 0, false, nil
		}
		if _, ok := b.(*Complex); ok {
			return 0, false, nil
		}
		if ia, ok := asIntBig(a); ok {
			if ib, ok := asIntBig(b); ok {
				return ia.Cmp(ib), true, nil
			}
			fb, _ := asFloat(b)
			c := cmpBigFloat(ia, fb)
			return c, true, nil
		}
		if ib, ok := asIntBig(b); ok {
			fa, _ := asFloat(a)
			c := cmpBigFloat(ib, fa)
			if c == 2 {
				return 2, true, nil
			}
			return -c, true, nil
		}
		fa, _ := asFloat(a)
		fb, _ := asFloat(b)
		if math.IsNaN(fa) || math.IsNaN(fb) {
			return 2, true, nil
		}
		switch {
		case fa < fb:
			return -1, true, nil
		case fa > fb:
			return 1, true, nil
		}
		return 0, true, nil
	}
	switch ta := a.(type) {
	case *Str:
		if tb, ok := b.(*Str); ok {
			return strings.Compare(ta.s, tb.s), true, nil
		}
	case *Bytes:
		if tb, ok := b.(*Bytes); ok {
			return strings.Compare(string(ta.b), string(tb.b)), true, nil
		}
	case *List:
		if tb, ok := b.(*List); ok {
			return seqCompare(ta.items, tb.items)
		}
	case *Tuple:
		if tb, ok := b.(*Tuple); ok {
			return seqCompare(ta.items, tb.items)
		}
	case *Set:
		if tb, ok := b.(*Set); ok {
			sub, err := ta.IsSubset(tb)
			if err != nil {
				return 0, false, err
			}
			sup, err := tb.IsSubset(ta)
			if err != nil {
				return 0, false, err
			}
			switch {
			case sub && sup:
				return 0, true, nil
			case sub:
				return -1, true, nil
			case sup:
				return 1, true, nil
			}
			return 3, true, nil
		}
	}
	return 0, false, nil
}

func seqCompare(a, b []Value) (int, bool, error) {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		eq, err := eqValues(a[i], b[i])
		if err != nil {
			return 0, false, err
		}
		if eq {
			continue
		}
		c, ok, err := compareOrder(a[i], b[i])
		if err != nil {
			return 0, false, err
		}
		if !ok {
			return 0, false, TypeErrorf("'<' not supported between instances of '%s' and '%s'",
				TypeName(a[i]), TypeName(b[i]))
		}
		return c, true, nil
	}
	switch {
	case len(a) < len(b):
		return -1, true, nil
	case len(a) > len(b):
		return 1, true, nil
	}
	return 0, true, nil
}

// Contains implements the "in" operator.
func Contains(container, item Value) (bool, error) {
	switch t := container.(type) {
	case *Str:
		s, ok := item.(*Str)
		if !ok {
			return false, TypeErrorf("'in <string>' requires string as left operand, not %s", TypeName(item))
		}
		return strings.Contains(t.s, s.s), nil
	case *Bytes:
		switch it := item.(type) {
		case *Bytes:
			return strings.Contains(string(t.b), string(it.b)), nil
		case *Int:
			if !it.i.IsInt64() || it.i.Int64() < 0 || it.i.Int64() > 255 {
				return false, ValueErrorf("byte must be in range(0, 256)")
			}
			return bytesContains(t.b, byte(it.i.Int64())), nil
		}
		return false, TypeErrorf("a bytes-like object is required, not '%s'", TypeName(item))
	case *List:
		return seqContains(t.items, item)
	case *Tuple:
		return seqContains(t.items, item)
	case *Dict:
		if t.IsScope() {
			if s, ok := item.(*Str); ok {
				_, found := t.ScopeGet(s.s)
				return found, nil
			}
		}
		_, found, err := t.GetItem(item)
		return found, err
	case *Set:
		return t.Contains(item)
	case *Range:
		return rangeContains(t, item)
	case *DictView:
		return seqContains(t.list(), item)
	case *Object:
		if t.Iter != nil {
			items, err := t.Iter()
			if err != nil {
				return false, err
			}
			return seqContains(items, item)
		}
		if t.GetItem != nil {
			return false, TypeErrorf("argument of type '%s' is not iterable", TypeName(container))
		}
		return false, TypeErrorf("argument of type '%s' is not iterable", TypeName(container))
	case *Iterator:
		for {
			v, err := t.next()
			if err != nil {
				if e, ok := err.(*Exc); ok && e.IsInstanceOf("StopIteration") {
					return false, nil
				}
				return false, err
			}
			eq, err := eqValues(item, v)
			if err != nil {
				return false, err
			}
			if eq {
				return true, nil
			}
		}
	}
	return false, TypeErrorf("argument of type '%s' is not iterable", TypeName(container))
}

func seqContains(items []Value, item Value) (bool, error) {
	for _, it := range items {
		eq, err := eqValues(item, it)
		if err != nil {
			return false, err
		}
		if eq {
			return true, nil
		}
	}
	return false, nil
}

func rangeContains(r *Range, item Value) (bool, error) {
	i, ok := asIntBig(item)
	if !ok {
		items, err := Iterate(r)
		if err != nil {
			return false, err
		}
		return seqContains(items, item)
	}
	d := new(big.Int).Sub(i, r.start)
	m := new(big.Int).Mod(d, new(big.Int).Abs(r.step))
	if m.Sign() != 0 {
		return false, nil
	}
	n := new(big.Int).Div(d, r.step)
	if n.Sign() < 0 {
		return false, nil
	}
	return n.Cmp(r.RangeLen()) < 0, nil
}

// ---------------------------------------------------------------------------
// length, iteration

// Len returns len(v).
func Len(v Value) (int, error) {
	switch t := v.(type) {
	case *Str:
		return t.Len(), nil
	case *Bytes:
		return len(t.b), nil
	case *List:
		return len(t.items), nil
	case *Tuple:
		return len(t.items), nil
	case *Dict:
		if t.IsScope() {
			return len(t.ScopeKeys()), nil
		}
		return len(t.entries), nil
	case *Set:
		return t.Len(), nil
	case *Range:
		n := t.RangeLen()
		if !n.IsInt64() {
			return 0, OverflowErrorf("Python int too large to convert to C ssize_t")
		}
		return int(n.Int64()), nil
	case *DictView:
		return len(t.list()), nil
	case *Object:
		if t.Len != nil {
			return t.Len()
		}
		if t.Iter != nil {
			items, err := t.Iter()
			if err != nil {
				return 0, err
			}
			return len(items), nil
		}
	}
	return 0, TypeErrorf("object of type '%s' has no len()", TypeName(v))
}

// GetIter returns an iterator over v.
func GetIter(v Value) (*Iterator, error) {
	switch t := v.(type) {
	case *Iterator:
		return t, nil
	case *Str:
		rs := t.Runes()
		i := 0
		return sliceIterator("str_iterator", func() (Value, bool) {
			if i >= len(rs) {
				return nil, false
			}
			r := rs[i]
			i++
			return NewStr(string(r)), true
		}, func() int { return len(rs) - i }), nil
	case *Bytes:
		i := 0
		return sliceIterator("bytes_iterator", func() (Value, bool) {
			if i >= len(t.b) {
				return nil, false
			}
			c := t.b[i]
			i++
			return NewInt(int64(c)), true
		}, func() int { return len(t.b) - i }), nil
	case *List:
		i := 0
		return sliceIterator("list_iterator", func() (Value, bool) {
			if i >= len(t.items) {
				return nil, false
			}
			v := t.items[i]
			i++
			return v, true
		}, func() int { return len(t.items) - i }), nil
	case *Tuple:
		i := 0
		return sliceIterator("tuple_iterator", func() (Value, bool) {
			if i >= len(t.items) {
				return nil, false
			}
			v := t.items[i]
			i++
			return v, true
		}, func() int { return len(t.items) - i }), nil
	case *Dict:
		keys := t.Keys()
		if t.IsScope() {
			keys = t.ScopeKeys()
		}
		i := 0
		return sliceIterator("dict_keyiterator", func() (Value, bool) {
			if i >= len(keys) {
				return nil, false
			}
			v := keys[i]
			i++
			return v, true
		}, func() int { return len(keys) - i }), nil
	case *Set:
		items := t.List()
		i := 0
		return sliceIterator("set_iterator", func() (Value, bool) {
			if i >= len(items) {
				return nil, false
			}
			v := items[i]
			i++
			return v, true
		}, func() int { return len(items) - i }), nil
	case *Range:
		n := t.RangeLen()
		idx := big.NewInt(0)
		return sliceIterator("range_iterator", func() (Value, bool) {
			if idx.Cmp(n) >= 0 {
				return nil, false
			}
			v := t.Index(idx)
			idx = new(big.Int).Add(idx, big.NewInt(1))
			return bigToValue(v), true
		}, nil), nil
	case *DictView:
		items := t.list()
		i := 0
		return sliceIterator(t.typeName()+"_iterator", func() (Value, bool) {
			if i >= len(items) {
				return nil, false
			}
			v := items[i]
			i++
			return v, true
		}, func() int { return len(items) - i }), nil
	case *Object:
		if t.Iter != nil {
			items, err := t.Iter()
			if err != nil {
				return nil, err
			}
			i := 0
			return sliceIterator("iterator", func() (Value, bool) {
				if i >= len(items) {
					return nil, false
				}
				v := items[i]
				i++
				return v, true
			}, func() int { return len(items) - i }), nil
		}
		if t.GetItem != nil {
			i := 0
			return NewIterator("iterator", func() (Value, error) {
				v, err := t.GetItem(NewInt(int64(i)))
				i++
				if err != nil {
					if e, ok := err.(*Exc); ok && e.Matches("IndexError", "StopIteration") {
						return nil, StopIterationErr()
					}
					return nil, err
				}
				return v, nil
			}), nil
		}
	}
	return nil, TypeErrorf("'%s' object is not iterable", TypeName(v))
}

func sliceIterator(name string, next func() (Value, bool), hint func() int) *Iterator {
	it := &Iterator{name: name}
	it.next = func() (Value, error) {
		v, ok := next()
		if !ok {
			return nil, StopIterationErr()
		}
		return v, nil
	}
	it.lengthHint = hint
	return it
}

// Next advances an iterator.
func (it *Iterator) Next() (Value, error) { return it.next() }

// LengthHint returns the remaining count, or -1.
func (it *Iterator) LengthHint() int {
	if it.lengthHint == nil {
		return -1
	}
	return it.lengthHint()
}

// Iterate materialises an iterable into a slice.
func Iterate(v Value) ([]Value, error) {
	if l, ok := v.(*List); ok {
		out := make([]Value, len(l.items))
		copy(out, l.items)
		return out, nil
	}
	if t, ok := v.(*Tuple); ok {
		out := make([]Value, len(t.items))
		copy(out, t.items)
		return out, nil
	}
	it, err := GetIter(v)
	if err != nil {
		return nil, err
	}
	var out []Value
	for {
		item, err := it.next()
		if err != nil {
			if e, ok := err.(*Exc); ok && e.IsInstanceOf("StopIteration") {
				return out, nil
			}
			return nil, err
		}
		out = append(out, item)
	}
}

// ---------------------------------------------------------------------------
// subscription

func indexOf(v Value, length int, what string) (int, error) {
	i, ok := asIntBig(v)
	if !ok {
		return 0, TypeErrorf("%s", what)
	}
	if !i.IsInt64() {
		return 0, IndexErrorf("cannot fit 'int' into an index-sized integer")
	}
	n := int(i.Int64())
	if n < 0 {
		n += length
	}
	return n, nil
}

// GetItem implements subscription.
func GetItem(container, key Value) (Value, error) {
	switch t := container.(type) {
	case *Str:
		if sl, ok := key.(*Slice); ok {
			rs := t.Runes()
			idx, err := sliceIndices(sl, len(rs))
			if err != nil {
				return nil, err
			}
			out := make([]rune, 0, len(idx))
			for _, i := range idx {
				out = append(out, rs[i])
			}
			return NewStr(string(out)), nil
		}
		rs := t.Runes()
		i, err := indexOf(key, len(rs), "string indices must be integers, not '"+TypeName(key)+"'")
		if err != nil {
			return nil, err
		}
		if i < 0 || i >= len(rs) {
			return nil, IndexErrorf("string index out of range")
		}
		return NewStr(string(rs[i])), nil
	case *Bytes:
		if sl, ok := key.(*Slice); ok {
			idx, err := sliceIndices(sl, len(t.b))
			if err != nil {
				return nil, err
			}
			out := make([]byte, 0, len(idx))
			for _, i := range idx {
				out = append(out, t.b[i])
			}
			return NewBytes(out), nil
		}
		i, err := indexOf(key, len(t.b), "byte indices must be integers or slices, not "+TypeName(key))
		if err != nil {
			return nil, err
		}
		if i < 0 || i >= len(t.b) {
			return nil, IndexErrorf("index out of range")
		}
		return NewInt(int64(t.b[i])), nil
	case *List:
		if sl, ok := key.(*Slice); ok {
			idx, err := sliceIndices(sl, len(t.items))
			if err != nil {
				return nil, err
			}
			out := make([]Value, 0, len(idx))
			for _, i := range idx {
				out = append(out, t.items[i])
			}
			return NewList(out...), nil
		}
		i, err := indexOf(key, len(t.items),
			"list indices must be integers or slices, not "+TypeName(key))
		if err != nil {
			return nil, err
		}
		if i < 0 || i >= len(t.items) {
			return nil, IndexErrorf("list index out of range")
		}
		return t.items[i], nil
	case *Tuple:
		if sl, ok := key.(*Slice); ok {
			idx, err := sliceIndices(sl, len(t.items))
			if err != nil {
				return nil, err
			}
			out := make([]Value, 0, len(idx))
			for _, i := range idx {
				out = append(out, t.items[i])
			}
			return NewTuple(out...), nil
		}
		i, err := indexOf(key, len(t.items),
			"tuple indices must be integers or slices, not "+TypeName(key))
		if err != nil {
			return nil, err
		}
		if i < 0 || i >= len(t.items) {
			return nil, IndexErrorf("tuple index out of range")
		}
		return t.items[i], nil
	case *Dict:
		if t.IsScope() {
			if s, ok := key.(*Str); ok {
				if v, found := t.ScopeGet(s.s); found {
					return v, nil
				}
				return nil, KeyErrorV(key)
			}
		}
		v, found, err := t.GetItem(key)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, KeyErrorV(key)
		}
		return v, nil
	case *Range:
		n := t.RangeLen()
		if sl, ok := key.(*Slice); ok {
			if !n.IsInt64() {
				return nil, OverflowErrorf("range too large")
			}
			idx, err := sliceIndices(sl, int(n.Int64()))
			if err != nil {
				return nil, err
			}
			out := make([]Value, 0, len(idx))
			for _, i := range idx {
				out = append(out, bigToValue(t.Index(big.NewInt(int64(i)))))
			}
			return NewList(out...), nil
		}
		i, ok := asIntBig(key)
		if !ok {
			return nil, TypeErrorf("range indices must be integers or slices, not %s", TypeName(key))
		}
		idx := new(big.Int).Set(i)
		if idx.Sign() < 0 {
			idx.Add(idx, n)
		}
		if idx.Sign() < 0 || idx.Cmp(n) >= 0 {
			return nil, IndexErrorf("range object index out of range")
		}
		return bigToValue(t.Index(idx)), nil
	case *Object:
		if t.GetItem != nil {
			return t.GetItem(key)
		}
		return nil, notSubscriptable(container)
	case HostObject:
		return t.PyGetItem(key)
	}
	return nil, notSubscriptable(container)
}

// SetItemValue implements subscript assignment.
func SetItemValue(container, key, val Value) error {
	switch t := container.(type) {
	case *List:
		if sl, ok := key.(*Slice); ok {
			return listSetSlice(t, sl, val)
		}
		i, err := indexOf(key, len(t.items),
			"list indices must be integers or slices, not "+TypeName(key))
		if err != nil {
			return err
		}
		if i < 0 || i >= len(t.items) {
			return IndexErrorf("list assignment index out of range")
		}
		t.items[i] = val
		return nil
	case *Dict:
		return t.SetItem(key, val)
	case *Object:
		return TypeErrorf("'%s' object does not support item assignment", TypeName(container))
	}
	return TypeErrorf("'%s' object does not support item assignment", TypeName(container))
}

func listSetSlice(l *List, sl *Slice, val Value) error {
	idx, err := sliceIndices(sl, len(l.items))
	if err != nil {
		return err
	}
	items, err := Iterate(val)
	if err != nil {
		return TypeErrorf("can only assign an iterable")
	}
	step := 1
	if sl.step != nil {
		if _, ok := sl.step.(*noneType); !ok {
			s, ok := asIntBig(sl.step)
			if ok && s.IsInt64() {
				step = int(s.Int64())
			}
		}
	}
	if step == 1 {
		start := 0
		stop := 0
		if len(idx) > 0 {
			start = idx[0]
			stop = idx[len(idx)-1] + 1
		} else {
			start, stop, _, _ = sliceRange(sl, len(l.items))
			if stop < start {
				stop = start
			}
		}
		out := make([]Value, 0, len(l.items)-len(idx)+len(items))
		out = append(out, l.items[:start]...)
		out = append(out, items...)
		out = append(out, l.items[stop:]...)
		l.items = out
		return nil
	}
	if len(idx) != len(items) {
		return ValueErrorf("attempt to assign sequence of size %d to extended slice of size %d",
			len(items), len(idx))
	}
	for i, j := range idx {
		l.items[j] = items[i]
	}
	return nil
}

// DelItemValue implements del container[key].
func DelItemValue(container, key Value) error {
	switch t := container.(type) {
	case *List:
		if sl, ok := key.(*Slice); ok {
			idx, err := sliceIndices(sl, len(t.items))
			if err != nil {
				return err
			}
			keep := make([]Value, 0, len(t.items))
			drop := map[int]bool{}
			for _, i := range idx {
				drop[i] = true
			}
			for i, v := range t.items {
				if !drop[i] {
					keep = append(keep, v)
				}
			}
			t.items = keep
			return nil
		}
		i, err := indexOf(key, len(t.items),
			"list indices must be integers or slices, not "+TypeName(key))
		if err != nil {
			return err
		}
		if i < 0 || i >= len(t.items) {
			return IndexErrorf("list assignment index out of range")
		}
		t.items = append(t.items[:i], t.items[i+1:]...)
		return nil
	case *Dict:
		ok, err := t.DelItem(key)
		if err != nil {
			return err
		}
		if !ok {
			return KeyErrorV(key)
		}
		return nil
	}
	return TypeErrorf("'%s' object doesn't support item deletion", TypeName(container))
}

// sliceRange computes start, stop, step and length for a slice.
func sliceRange(sl *Slice, length int) (int, int, int, int) {
	step := 1
	if sl.step != nil {
		if _, ok := sl.step.(*noneType); !ok {
			if i, ok := asIntBig(sl.step); ok {
				if i.IsInt64() {
					step = int(i.Int64())
				} else if i.Sign() > 0 {
					step = length + 1
				} else {
					step = -(length + 1)
				}
			}
		}
	}
	var start, stop int
	if step > 0 {
		start, stop = 0, length
	} else {
		start, stop = length-1, -1
	}
	if sl.start != nil {
		if _, ok := sl.start.(*noneType); !ok {
			if i, ok := asIntBig(sl.start); ok {
				start = clampIndex(i, length, step > 0, true)
			}
		}
	}
	if sl.stop != nil {
		if _, ok := sl.stop.(*noneType); !ok {
			if i, ok := asIntBig(sl.stop); ok {
				stop = clampIndex(i, length, step > 0, false)
			}
		}
	}
	n := 0
	if step > 0 && start < stop {
		n = (stop-start-1)/step + 1
	} else if step < 0 && start > stop {
		n = (start-stop-1)/(-step) + 1
	}
	return start, stop, step, n
}

func clampIndex(i *big.Int, length int, forward, isStart bool) int {
	if !i.IsInt64() {
		if i.Sign() > 0 {
			if forward {
				return length
			}
			return length - 1
		}
		if forward {
			return 0
		}
		return -1
	}
	n := int(i.Int64())
	if n < 0 {
		n += length
		if n < 0 {
			if forward {
				n = 0
			} else {
				n = -1
			}
		}
	} else if n > length {
		if forward {
			n = length
		} else {
			n = length - 1
		}
	} else if n == length && !forward {
		n = length - 1
	}
	return n
}

// sliceIndices returns the concrete indices selected by a slice.
func sliceIndices(sl *Slice, length int) ([]int, error) {
	if sl.step != nil {
		if _, ok := sl.step.(*noneType); !ok {
			if i, ok := asIntBig(sl.step); ok && i.Sign() == 0 {
				return nil, ValueErrorf("slice step cannot be zero")
			} else if !ok {
				return nil, TypeErrorf("slice indices must be integers or None or have an __index__ method")
			}
		}
	}
	for _, v := range []Value{sl.start, sl.stop} {
		if v == nil {
			continue
		}
		if _, ok := v.(*noneType); ok {
			continue
		}
		if _, ok := asIntBig(v); !ok {
			return nil, TypeErrorf("slice indices must be integers or None or have an __index__ method")
		}
	}
	start, _, step, n := sliceRange(sl, length)
	out := make([]int, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, start+i*step)
	}
	return out, nil
}
