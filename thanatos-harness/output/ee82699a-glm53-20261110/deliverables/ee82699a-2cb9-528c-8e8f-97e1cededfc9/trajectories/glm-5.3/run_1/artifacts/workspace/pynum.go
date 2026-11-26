// Python number semantics: arithmetic, comparison and formatting.
//
// Copyright (c) 2001, 2002 Zope Foundation and Contributors.
// All Rights Reserved.
//
// This software is subject to the provisions of the Zope Public License,
// Version 2.1 (ZPL).  A copy of the ZPL should accompany this distribution.
// THIS SOFTWARE IS PROVIDED "AS IS" AND ANY AND ALL EXPRESS OR IMPLIED
// WARRANTIES ARE DISCLAIMED, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
// WARRANTIES OF TITLE, MERCHANTABILITY, AGAINST INFRINGEMENT, AND FITNESS
// FOR A PARTICULAR PURPOSE.
//
// Modified 2026-11-10 as part of the migration of Chameleon to Go.

package chameleon

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

const intMaxStrDigits = 4300

// intToDecimal converts to a decimal string, enforcing CPython's limit.
func intToDecimal(i *big.Int) (string, error) {
	s := i.String()
	n := len(s)
	if s[0] == '-' {
		n--
	}
	if n > intMaxStrDigits {
		return "", raiseValueErr(
			"Exceeds the limit (%d digits) for integer string conversion: value has %d digits; use sys.set_int_max_str_digits() to increase the limit",
			intMaxStrDigits, n)
	}
	return s, nil
}

// intRepr formats a big.Int like Python's str(int); it may raise via a sentinel
// error string when the digit limit is exceeded (callers must handle).
func intReprWithErr(i *big.Int) (string, *pyError) {
	s, err := intToDecimal(i)
	if err != nil {
		return "", pyErrorFrom(err)
	}
	return s, nil
}

func pyErrorFrom(err error) *pyError {
	if p, ok := err.(*pyError); ok {
		return p
	}
	if e, ok := err.(*Error); ok {
		return raiseErr(e.exc)
	}
	return raiseErr(newExc("RuntimeError", strVal(err.Error())))
}

// intRepr returns the string; if conversion exceeds the limit it raises.
func intRepr(i *big.Int) string {
	s, err := intToDecimal(i)
	if err != nil {
		return "<int too long>"
	}
	return s
}

// ---------------------------------------------------------------- conversions

func toIntValue(v Value) (*pyIntT, error) {
	if i, ok := v.(*pyIntT); ok {
		return i, nil
	}
	if b, ok := v.(*pyBoolT); ok {
		if b.v {
			return intFromInt64(1), nil
		}
		return intFromInt64(0), nil
	}
	return nil, raiseTypeErr("'%s' object cannot be interpreted as an integer", typeName(v))
}

func toFloatValue(v Value) (*pyFloatT, error) {
	switch t := v.(type) {
	case *pyFloatT:
		return t, nil
	case *pyIntT:
		f, err := bigToFloat(t.v)
		if err != nil {
			return nil, err
		}
		return &pyFloatT{f}, nil
	case *pyBoolT:
		if t.v {
			return &pyFloatT{1}, nil
		}
		return &pyFloatT{0}, nil
	}
	return nil, raiseTypeErr("must be real number, not %s", typeName(v))
}

func bigToFloat(i *big.Int) (float64, error) {
	if i.IsInt64() {
		return float64(i.Int64()), nil
	}
	if i.BitLen() > 1024 {
		return 0, raiseOverflow("int too large to convert to float")
	}
	f, _ := new(big.Float).SetInt(i).Float64()
	return f, nil
}

// ---------------------------------------------------------------- arithmetic

// pyAdd implements a + b.
func pyAdd(a, b Value) (Value, error) {
	switch at := a.(type) {
	case *pyIntT:
		if bt, ok := b.(*pyIntT); ok {
			return &pyIntT{new(big.Int).Add(at.v, bt.v)}, nil
		}
		if bt, ok := b.(*pyBoolT); ok {
			return &pyIntT{new(big.Int).Add(at.v, big.NewInt(b2i2(bt)))}, nil
		}
		if bf, ok := b.(*pyFloatT); ok {
			af, err := bigToFloat(at.v)
			if err != nil {
				return nil, err
			}
			return floatOp(af, bf.v, addOp)
		}
	case *pyFloatT:
		if bt, ok := b.(*pyFloatT); ok {
			return floatOp(at.v, bt.v, addOp)
		}
		if bi, ok := b.(*pyIntT); ok {
			bf, err := bigToFloat(bi.v)
			if err != nil {
				return nil, err
			}
			return floatOp(at.v, bf, addOp)
		}
		if bb, ok := b.(*pyBoolT); ok {
			f := 0.0
			if bb.v {
				f = 1
			}
			return floatOp(at.v, f, addOp)
		}
	case *pyStrT:
		if bt, ok := b.(*pyStrT); ok {
			return strVal(at.v + bt.v), nil
		}
	case *pyBytesT:
		if bt, ok := b.(*pyBytesT); ok {
			c := make([]byte, 0, len(at.v)+len(bt.v))
			c = append(c, at.v...)
			c = append(c, bt.v...)
			return &pyBytesT{c}, nil
		}
	case *pyListT:
		if bt, ok := b.(*pyListT); ok {
			items := make([]Value, 0, len(at.items)+len(bt.items))
			items = append(items, at.items...)
			items = append(items, bt.items...)
			return &pyListT{items}, nil
		}
		if bt, ok := b.(*pyTupleT); ok {
			items := make([]Value, 0, len(at.items)+len(bt.items))
			items = append(items, at.items...)
			items = append(items, bt.items...)
			return &pyListT{items}, nil
		}
	case *pyTupleT:
		if bt, ok := b.(*pyTupleT); ok {
			items := make([]Value, 0, len(at.items)+len(bt.items))
			items = append(items, at.items...)
			items = append(items, bt.items...)
			return &pyTupleT{items}, nil
		}
		if bl, ok := b.(*pyListT); ok {
			items := make([]Value, 0, len(at.items)+len(bl.items))
			items = append(items, at.items...)
			items = append(items, bl.items...)
			return &pyTupleT{items}, nil
		}
	case *pyBoolT:
		return pyAdd(intFromInt64(b2i2(at)), b)
	}
	switch a.(type) {
	case *pyIntT, *pyFloatT:
		return nil, raiseNotImplementedType("+", a, b)
	}
	return nil, raiseNotImplementedType("+", a, b)
}

const (
	addOp = iota
	subOp
	mulOp
)

func floatOp(a, b float64, op int) (Value, error) {
	switch op {
	case addOp:
		return &pyFloatT{a + b}, nil
	case subOp:
		return &pyFloatT{a - b}, nil
	default:
		return &pyFloatT{a * b}, nil
	}
}

func pySub(a, b Value) (Value, error) {
	switch at := a.(type) {
	case *pyIntT:
		if bt, ok := b.(*pyIntT); ok {
			return &pyIntT{new(big.Int).Sub(at.v, bt.v)}, nil
		}
		if bt, ok := b.(*pyBoolT); ok {
			return &pyIntT{new(big.Int).Sub(at.v, big.NewInt(b2i2(bt)))}, nil
		}
		if bf, ok := b.(*pyFloatT); ok {
			af, err := bigToFloat(at.v)
			if err != nil {
				return nil, err
			}
			return floatOp(af, bf.v, subOp)
		}
	case *pyFloatT:
		if bt, ok := b.(*pyFloatT); ok {
			return floatOp(at.v, bt.v, subOp)
		}
		if bi, ok := b.(*pyIntT); ok {
			bf, err := bigToFloat(bi.v)
			if err != nil {
				return nil, err
			}
			return floatOp(at.v, bf, subOp)
		}
		if bb, ok := b.(*pyBoolT); ok {
			f := 0.0
			if bb.v {
				f = 1
			}
			return floatOp(at.v, f, subOp)
		}
	case *pyBoolT:
		return pySub(intFromInt64(b2i2(at)), b)
	}
	return nil, raiseNotImplementedType("-", a, b)
}

// pyMul implements a * b (with sequence repetition).
func pyMul(a, b Value) (Value, error) {
	switch at := a.(type) {
	case *pyIntT:
		if bt, ok := b.(*pyIntT); ok {
			return &pyIntT{new(big.Int).Mul(at.v, bt.v)}, nil
		}
		if bt, ok := b.(*pyBoolT); ok {
			return &pyIntT{new(big.Int).Mul(at.v, big.NewInt(b2i2(bt)))}, nil
		}
		if bf, ok := b.(*pyFloatT); ok {
			af, err := bigToFloat(at.v)
			if err != nil {
				return nil, err
			}
			return floatOp(af, bf.v, mulOp)
		}
		if seq, _, err := seqRepeat(b, at); err != nil {
			return nil, err
		} else if seq != nil {
			return seq, nil
		}
	case *pyFloatT:
		if bt, ok := b.(*pyFloatT); ok {
			return floatOp(at.v, bt.v, mulOp)
		}
		if bi, ok := b.(*pyIntT); ok {
			bf, err := bigToFloat(bi.v)
			if err != nil {
				return nil, err
			}
			return floatOp(at.v, bf, mulOp)
		}
		if bb, ok := b.(*pyBoolT); ok {
			f := 0.0
			if bb.v {
				f = 1
			}
			return floatOp(at.v, f, mulOp)
		}
	case *pyStrT:
		if seq, _, err := seqRepeat(a, b); err != nil {
			return nil, err
		} else if seq != nil {
			return seq, nil
		}
		if _, ok := b.(*pyFloatT); ok {
			return nil, raiseTypeErr("can't multiply sequence by non-int of type 'float'")
		}
	case *pyBytesT:
		if seq, _, err := seqRepeat(a, b); err != nil {
			return nil, err
		} else if seq != nil {
			return seq, nil
		}
	case *pyListT:
		if seq, _, err := seqRepeat(a, b); err != nil {
			return nil, err
		} else if seq != nil {
			return seq, nil
		}
	case *pyTupleT:
		if seq, _, err := seqRepeat(a, b); err != nil {
			return nil, err
		} else if seq != nil {
			return seq, nil
		}
	case *pyBoolT:
		return pyMul(intFromInt64(b2i2(at)), b)
	}
	return nil, raiseNotImplementedType("*", a, b)
}

// seqRepeat multiplies a sequence by an int count, if n is an integer.
func seqRepeat(seq Value, n Value) (Value, bool, error) {
	count, err := pyIndexInt(n, "can't multiply sequence by non-int of type '%s'", typeName(n))
	if err != nil {
		return nil, false, nil
	}
	switch t := seq.(type) {
	case *pyStrT:
		if count <= 0 {
			return strVal(""), true, nil
		}
		return strVal(strings.Repeat(t.v, count)), true, nil
	case *pyBytesT:
		if count <= 0 {
			return &pyBytesT{}, true, nil
		}
		out := make([]byte, 0, len(t.v)*count)
		for i := 0; i < count; i++ {
			out = append(out, t.v...)
		}
		return &pyBytesT{out}, true, nil
	case *pyListT:
		if count <= 0 {
			return &pyListT{}, true, nil
		}
		var out []Value
		for i := 0; i < count; i++ {
			out = append(out, t.items...)
		}
		return &pyListT{out}, true, nil
	case *pyTupleT:
		if count <= 0 {
			return &pyTupleT{}, true, nil
		}
		var out []Value
		for i := 0; i < count; i++ {
			out = append(out, t.items...)
		}
		return &pyTupleT{out}, true, nil
	}
	return nil, false, nil
}

// pyIndexInt converts v to an int for indexing/repetition purposes.
func pyIndexInt(v Value, format string, args ...interface{}) (int, error) {
	switch t := v.(type) {
	case *pyIntT:
		return clampToInt(t.v)
	case *pyBoolT:
		if t.v {
			return 1, nil
		}
		return 0, nil
	}
	return 0, raiseTypeErr(format, args...)
}

func clampToInt(i *big.Int) (int, error) {
	if i.IsInt64() {
		n := i.Int64()
		if n > math.MaxInt32 || n < math.MinInt32 {
			return 0, raiseErr(newExc("OverflowError", strVal("cannot fit 'int' into an index-sized integer")))
		}
		return int(n), nil
	}
	return 0, raiseErr(newExc("OverflowError", strVal("cannot fit 'int' into an index-sized integer")))
}

// pyDivMod implements the // and % pair for all number types.
func pyDivMod(a, b Value) (Value, Value, error) {
	ai, aok := a.(*pyIntT)
	bi, bok := b.(*pyIntT)
	if aok && bok {
		if bi.v.Sign() == 0 {
			return nil, nil, raiseZeroDiv("integer division or modulo by zero")
		}
		q := new(big.Int)
		r := new(big.Int)
		q.QuoRem(ai.v, bi.v, r)
		// Python floors toward negative infinity; big.Int QuoRem truncates.
		if r.Sign() != 0 && (r.Sign() < 0) != (bi.v.Sign() < 0) {
			q.Sub(q, bigOne)
			r.Add(r, bi.v)
		}
		return &pyIntT{q}, &pyIntT{r}, nil
	}
	af, aerr := toFloatValue(a)
	if aerr != nil {
		return nil, nil, raiseNotImplementedType("divmod()", a, b)
	}
	bf, berr := toFloatValue(b)
	if berr != nil {
		return nil, nil, raiseNotImplementedType("divmod()", a, b)
	}
	if bf.v == 0 {
		return nil, nil, raiseZeroDiv("float divmod()")
	}
	q, r := math.Modf(af.v / bf.v)
	// Python floor division for floats: floor, then remainder
	q = math.Floor(af.v / bf.v)
	r = af.v - q*bf.v
	return &pyFloatT{q}, &pyFloatT{r}, nil
}

// ---------------------------------------------------------------- compare

func pyCompare(a, b Value) (int, error) {
	if ai, ok := a.(*pyIntT); ok {
		if bi, ok := b.(*pyIntT); ok {
			return ai.v.Cmp(bi.v), nil
		}
		if bf, ok := b.(*pyFloatT); ok {
			return cmpIntFloat(ai.v, bf.v), nil
		}
		if bb, ok := b.(*pyBoolT); ok {
			return ai.v.Cmp(big.NewInt(b2i2(bb))), nil
		}
	}
	if af, ok := a.(*pyFloatT); ok {
		if bf, ok := b.(*pyFloatT); ok {
			if math.IsNaN(af.v) || math.IsNaN(bf.v) {
				// comparisons with NaN
				return 2, nil // sentinel for unordered
			}
			if af.v < bf.v {
				return -1, nil
			}
			if af.v > bf.v {
				return 1, nil
			}
			return 0, nil
		}
		if bi, ok := b.(*pyIntT); ok {
			return -cmpIntFloat(bi.v, af.v), nil
		}
	}
	if ab, ok := a.(*pyBoolT); ok {
		return pyCompare(intFromInt64(b2i2(ab)), b)
	}
	if as, ok := a.(*pyStrT); ok {
		if bs, ok := b.(*pyStrT); ok {
			return strings.Compare(as.v, bs.v), nil
		}
	}
	if ab, ok := a.(*pyBytesT); ok {
		if bb, ok := b.(*pyBytesT); ok {
			return strings.Compare(string(ab.v), string(bb.v)), nil
		}
	}
	if al, ok := a.(*pyListT); ok {
		if bl, ok := b.(*pyListT); ok {
			return seqCompare(al.items, bl.items)
		}
		if _, ok := b.(*pyTupleT); ok {
			// list < tuple always per CPython (different types compare by
			// type name)
			return strings.Compare("list", "tuple"), nil
		}
	}
	if at, ok := a.(*pyTupleT); ok {
		if bt, ok := b.(*pyTupleT); ok {
			return seqCompare(at.items, bt.items)
		}
		if _, ok := b.(*pyListT); ok {
			return strings.Compare("tuple", "list"), nil
		}
	}
	if as, ok := a.(*pySetT); ok {
		if bs, ok := b.(*pySetT); ok {
			return setCompare(as, bs)
		}
	}
	if as, ok := a.(*pyFrozenSetT); ok {
		if bs, ok := b.(*pySetT); ok {
			return setCompare(&as.pySetT, bs)
		}
	}
	// Fallback: compare type names (CPython's default for ordering).
	return strings.Compare(typeName(a), typeName(b)), nil
}

func seqCompare(a, b []Value) (int, error) {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		eq, err := pyEq(a[i], b[i])
		if err != nil {
			return 0, err
		}
		if !eq {
			return pyCompare(a[i], b[i])
		}
	}
	switch {
	case len(a) < len(b):
		return -1, nil
	case len(a) > len(b):
		return 1, nil
	}
	return 0, nil
}

func setCompare(a, b *pySetT) (int, error) {
	sub := func(x, y *pySetT) (bool, error) {
		for _, k := range x.keys() {
			h, err := pyHash(k)
			if err != nil {
				return false, err
			}
			idx, _ := y.lookup(k, h)
			if idx < 0 {
				return false, nil
			}
		}
		return true, nil
	}
	aSub, err := sub(a, b)
	if err != nil {
		return 0, err
	}
	bSub, err := sub(b, a)
	if err != nil {
		return 0, err
	}
	switch {
	case aSub && !bSub:
		return -1, nil
	case bSub && !aSub:
		return 1, nil
	}
	aeq, _ := pyEq(a, b)
	// equal sets compare 0; proper subsets less; else fall to 0 if same size
	if aeq {
		return 0, nil
	}
	if a.used != b.used {
		if a.used < b.used {
			return -1, nil
		}
		return 1, nil
	}
	return 0, nil
}

// ---------------------------------------------------------------- float repr

// floatRepr formats a float like CPython's repr().
func floatRepr(f float64) string {
	if math.IsInf(f, 1) {
		return "inf"
	}
	if math.IsInf(f, -1) {
		return "-inf"
	}
	if math.IsNaN(f) {
		return "nan"
	}
	// Shortest round-trip digits via Go's strconv.
	mant := strconv.FormatFloat(f, 'e', -1, 64)
	// mant is like "1.2345e+06" or "1e+06"
	digits, exp := parseSci(mant)
	return formatFloatShort(digits, exp, f < 0)
}

// parseSci returns the significant digits (without dot) and decimal exponent
// such that the value is 0.digits * 10^exp (CPython style).
func parseSci(s string) (string, int) {
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	epos := strings.Index(s, "e")
	mant := s[:epos]
	exp, _ := strconv.Atoi(s[epos+1:])
	dot := strings.Index(mant, ".")
	var digits string
	if dot >= 0 {
		digits = mant[:dot] + mant[dot+1:]
	} else {
		digits = mant
	}
	// value = d.ddd e exp  => 0.dddd * 10^(exp+1)
	return digits, exp + 1
}

// formatFloatShort renders per CPython repr: positional if -4 < decpt <= 16.
func formatFloatShort(digits string, decpt int, neg bool) string {
	if digits == "0" {
		if neg {
			return "-0.0"
		}
		return "0.0"
	}
	var out strings.Builder
	if neg {
		out.WriteString("-")
	}
	if decpt > 16 || decpt <= -4 {
		// exponential form: d.ddde±XX (at least 2 exponent digits)
		out.WriteByte(digits[0])
		if len(digits) > 1 {
			out.WriteString(".")
			out.WriteString(digits[1:])
		}
		out.WriteString("e")
		e := decpt - 1
		if e < 0 {
			out.WriteString("-")
			e = -e
		} else {
			out.WriteString("+")
		}
		es := strconv.Itoa(e)
		if len(es) < 2 {
			out.WriteString("0")
		}
		out.WriteString(es)
		return out.String()
	}
	if decpt <= 0 {
		out.WriteString("0.")
		for i := 0; i < -decpt; i++ {
			out.WriteString("0")
		}
		out.WriteString(digits)
		return out.String()
	}
	if decpt >= len(digits) {
		out.WriteString(digits)
		for i := len(digits); i < decpt; i++ {
			out.WriteString("0")
		}
		out.WriteString(".0")
		return out.String()
	}
	out.WriteString(digits[:decpt])
	out.WriteString(".")
	out.WriteString(digits[decpt:])
	return out.String()
}

// floatStr is the same as repr for floats.
func floatStr(f float64) string { return floatRepr(f) }
