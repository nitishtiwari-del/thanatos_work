package jinja

import (
	"math"
	"math/big"
	"strings"
)

const intMaxStrDigits = 4300

type numKind int

const (
	notNumber numKind = iota
	kindInt
	kindFloat
	kindComplex
)

func numOf(v Value) (numKind, *big.Int, float64, complex128) {
	switch t := v.(type) {
	case boolVal:
		if t {
			return kindInt, big.NewInt(1), 1, 1
		}
		return kindInt, big.NewInt(0), 0, 0
	case intVal:
		f, _ := new(big.Float).SetInt(t.i).Float64()
		return kindInt, t.i, f, complex(f, 0)
	case floatVal:
		return kindFloat, nil, float64(t), complex(float64(t), 0)
	case complexVal:
		return kindComplex, nil, 0, complex128(t)
	}
	return notNumber, nil, 0, 0
}

func isNumber(v Value) bool {
	k, _, _, _ := numOf(v)
	return k != notNumber
}

func bigToFloat(i *big.Int) (float64, error) {
	f, acc := new(big.Float).SetInt(i).Float64()
	if math.IsInf(f, 0) && acc != big.Exact {
		return 0, overflowErrorf("int too large to convert to float")
	}
	if math.IsInf(f, 0) {
		return 0, overflowErrorf("int too large to convert to float")
	}
	return f, nil
}

// intDigitCheck guards CPython's int -> str conversion limit.
func intDigitCheck(i *big.Int) error {
	if i.BitLen() < 14000 {
		return nil
	}
	s := i.String()
	n := len(strings.TrimPrefix(s, "-"))
	if n > intMaxStrDigits {
		return valueErrorf("Exceeds the limit (%d digits) for integer string conversion; use sys.set_int_max_str_digits() to increase the limit", intMaxStrDigits)
	}
	return nil
}

func undefinedOperand(a, b Value) error {
	if u, ok := a.(*undefinedVal); ok {
		return u.fail()
	}
	if u, ok := b.(*undefinedVal); ok {
		return u.fail()
	}
	return nil
}

func unsupportedBinop(op string, a, b Value) error {
	return typeErrorf("unsupported operand type(s) for %s: '%s' and '%s'", op, TypeName(a), TypeName(b))
}

func binAdd(a, b Value) (Value, error) {
	if err := undefinedOperand(a, b); err != nil {
		return nil, err
	}
	as, aIsStr := a.(strVal)
	bs, bIsStr := b.(strVal)
	if aIsStr && bIsStr {
		if as.html || bs.html {
			left := as.s
			if !as.html {
				left = escapeString(as.s)
			}
			right := bs.s
			if !bs.html {
				right = escapeString(bs.s)
			}
			return Markup(left + right), nil
		}
		return Str(as.s + bs.s), nil
	}
	if al, ok := a.(*listVal); ok {
		if bl, ok := b.(*listVal); ok {
			items := make([]Value, 0, len(al.items)+len(bl.items))
			items = append(items, al.items...)
			items = append(items, bl.items...)
			return newList(items), nil
		}
		return nil, typeErrorf(`can only concatenate list (not "%s") to list`, TypeName(b))
	}
	if at, ok := a.(*tupleVal); ok {
		if bt, ok := b.(*tupleVal); ok {
			items := make([]Value, 0, len(at.items)+len(bt.items))
			items = append(items, at.items...)
			items = append(items, bt.items...)
			return newTuple(items), nil
		}
		return nil, typeErrorf(`can only concatenate tuple (not "%s") to tuple`, TypeName(b))
	}
	ak, ai, af, ac := numOf(a)
	bk, bi, bf, bc := numOf(b)
	if ak == notNumber || bk == notNumber {
		if aIsStr && !bIsStr {
			return nil, typeErrorf(`can only concatenate str (not "%s") to str`, TypeName(b))
		}
		return nil, unsupportedBinop("+", a, b)
	}
	switch {
	case ak == kindComplex || bk == kindComplex:
		return complexVal(ac + bc), nil
	case ak == kindFloat || bk == kindFloat:
		if ak == kindInt {
			var err error
			if af, err = bigToFloat(ai); err != nil {
				return nil, err
			}
		}
		if bk == kindInt {
			var err error
			if bf, err = bigToFloat(bi); err != nil {
				return nil, err
			}
		}
		return floatVal(af + bf), nil
	}
	return bigOf(new(big.Int).Add(ai, bi)), nil
}

func binSub(a, b Value) (Value, error) {
	if err := undefinedOperand(a, b); err != nil {
		return nil, err
	}
	ak, ai, af, ac := numOf(a)
	bk, bi, bf, bc := numOf(b)
	if ak == notNumber || bk == notNumber {
		return nil, unsupportedBinop("-", a, b)
	}
	switch {
	case ak == kindComplex || bk == kindComplex:
		return complexVal(ac - bc), nil
	case ak == kindFloat || bk == kindFloat:
		var err error
		if ak == kindInt {
			if af, err = bigToFloat(ai); err != nil {
				return nil, err
			}
		}
		if bk == kindInt {
			if bf, err = bigToFloat(bi); err != nil {
				return nil, err
			}
		}
		return floatVal(af - bf), nil
	}
	return bigOf(new(big.Int).Sub(ai, bi)), nil
}

func repeatSeq(v Value, n Value, op string) (Value, bool, error) {
	k, i, _, _ := numOf(n)
	count := 0
	if k == kindInt {
		if i.IsInt64() {
			c := i.Int64()
			if c > 50_000_000 {
				return nil, true, NewError("MemoryError", "")
			}
			if c > 0 {
				count = int(c)
			}
		} else if i.Sign() > 0 {
			return nil, true, overflowErrorf("cannot fit 'int' into an index-sized integer")
		}
	}
	switch t := v.(type) {
	case strVal:
		if k != kindInt {
			return nil, true, typeErrorf("can't multiply sequence by non-int of type '%s'", TypeName(n))
		}
		s := strings.Repeat(t.s, count)
		if t.html {
			return Markup(s), true, nil
		}
		return Str(s), true, nil
	case *listVal:
		if k != kindInt {
			return nil, true, typeErrorf("can't multiply sequence by non-int of type '%s'", TypeName(n))
		}
		items := make([]Value, 0, len(t.items)*count)
		for j := 0; j < count; j++ {
			items = append(items, t.items...)
		}
		return newList(items), true, nil
	case *tupleVal:
		if k != kindInt {
			return nil, true, typeErrorf("can't multiply sequence by non-int of type '%s'", TypeName(n))
		}
		items := make([]Value, 0, len(t.items)*count)
		for j := 0; j < count; j++ {
			items = append(items, t.items...)
		}
		return newTuple(items), true, nil
	}
	return nil, false, nil
}

func binMul(a, b Value) (Value, error) {
	if err := undefinedOperand(a, b); err != nil {
		return nil, err
	}
	if v, ok, err := repeatSeq(a, b, "*"); ok {
		return v, err
	}
	if v, ok, err := repeatSeq(b, a, "*"); ok {
		return v, err
	}
	ak, ai, af, ac := numOf(a)
	bk, bi, bf, bc := numOf(b)
	if ak == notNumber || bk == notNumber {
		return nil, unsupportedBinop("*", a, b)
	}
	switch {
	case ak == kindComplex || bk == kindComplex:
		return complexVal(ac * bc), nil
	case ak == kindFloat || bk == kindFloat:
		var err error
		if ak == kindInt {
			if af, err = bigToFloat(ai); err != nil {
				return nil, err
			}
		}
		if bk == kindInt {
			if bf, err = bigToFloat(bi); err != nil {
				return nil, err
			}
		}
		return floatVal(af * bf), nil
	}
	return bigOf(new(big.Int).Mul(ai, bi)), nil
}

func binDiv(a, b Value) (Value, error) {
	if err := undefinedOperand(a, b); err != nil {
		return nil, err
	}
	ak, ai, af, ac := numOf(a)
	bk, bi, bf, bc := numOf(b)
	if ak == notNumber || bk == notNumber {
		return nil, unsupportedBinop("/", a, b)
	}
	if ak == kindComplex || bk == kindComplex {
		if bc == 0 {
			return nil, zeroDivErrorf("complex division by zero")
		}
		return complexVal(ac / bc), nil
	}
	if ak == kindInt && bk == kindInt {
		if bi.Sign() == 0 {
			return nil, zeroDivErrorf("division by zero")
		}
		q := new(big.Float).SetPrec(200).Quo(new(big.Float).SetInt(ai), new(big.Float).SetInt(bi))
		f, _ := q.Float64()
		if math.IsInf(f, 0) {
			return nil, overflowErrorf("integer division result too large for a float")
		}
		return floatVal(f), nil
	}
	var err error
	if ak == kindInt {
		if af, err = bigToFloat(ai); err != nil {
			return nil, err
		}
	}
	if bk == kindInt {
		if bf, err = bigToFloat(bi); err != nil {
			return nil, err
		}
	}
	if bf == 0 {
		return nil, zeroDivErrorf("float division by zero")
	}
	return floatVal(af / bf), nil
}

func binFloorDiv(a, b Value) (Value, error) {
	if err := undefinedOperand(a, b); err != nil {
		return nil, err
	}
	ak, ai, af, _ := numOf(a)
	bk, bi, bf, _ := numOf(b)
	if ak == notNumber || bk == notNumber {
		return nil, unsupportedBinop("//", a, b)
	}
	if ak == kindComplex || bk == kindComplex {
		return nil, typeErrorf("can't take floor of complex number.")
	}
	if ak == kindInt && bk == kindInt {
		if bi.Sign() == 0 {
			return nil, zeroDivErrorf("integer division or modulo by zero")
		}
		q := new(big.Int)
		m := new(big.Int)
		q.QuoRem(ai, bi, m)
		if m.Sign() != 0 && (m.Sign() < 0) != (bi.Sign() < 0) {
			q.Sub(q, big.NewInt(1))
		}
		return bigOf(q), nil
	}
	var err error
	if ak == kindInt {
		if af, err = bigToFloat(ai); err != nil {
			return nil, err
		}
	}
	if bk == kindInt {
		if bf, err = bigToFloat(bi); err != nil {
			return nil, err
		}
	}
	if bf == 0 {
		return nil, zeroDivErrorf("float floor division by zero")
	}
	return floatVal(math.Floor(af / bf)), nil
}

func pyFloatMod(a, b float64) float64 {
	m := math.Mod(a, b)
	if m != 0 && (m < 0) != (b < 0) {
		m += b
	}
	return m
}

func binMod(a, b Value) (Value, error) {
	if err := undefinedOperand(a, b); err != nil {
		return nil, err
	}
	if s, ok := a.(strVal); ok {
		return formatPercent(s, b)
	}
	ak, ai, af, _ := numOf(a)
	bk, bi, bf, _ := numOf(b)
	if ak == notNumber || bk == notNumber {
		return nil, unsupportedBinop("%", a, b)
	}
	if ak == kindComplex || bk == kindComplex {
		return nil, typeErrorf("unsupported operand type(s) for %%: '%s' and '%s'", TypeName(a), TypeName(b))
	}
	if ak == kindInt && bk == kindInt {
		if bi.Sign() == 0 {
			return nil, zeroDivErrorf("integer modulo by zero")
		}
		m := new(big.Int).Mod(ai, bi) // Euclidean: 0 <= m < |bi|
		if m.Sign() != 0 && bi.Sign() < 0 {
			m.Add(m, bi)
		}
		return bigOf(m), nil
	}
	var err error
	if ak == kindInt {
		if af, err = bigToFloat(ai); err != nil {
			return nil, err
		}
	}
	if bk == kindInt {
		if bf, err = bigToFloat(bi); err != nil {
			return nil, err
		}
	}
	if bf == 0 {
		return nil, zeroDivErrorf("float modulo")
	}
	return floatVal(pyFloatMod(af, bf)), nil
}

func binPow(a, b Value) (Value, error) {
	if err := undefinedOperand(a, b); err != nil {
		return nil, err
	}
	ak, ai, af, ac := numOf(a)
	bk, bi, bf, bc := numOf(b)
	if ak == notNumber || bk == notNumber {
		return nil, unsupportedBinop("** or pow()", a, b)
	}
	if ak == kindComplex || bk == kindComplex {
		return complexVal(cpow(ac, bc)), nil
	}
	if ak == kindInt && bk == kindInt {
		if bi.Sign() >= 0 {
			if !bi.IsInt64() || bi.Int64() > 1_000_000 {
				return nil, overflowErrorf("exponent too large")
			}
			if ai.BitLen() > 1 && ai.BitLen()*int(bi.Int64()) > 2_000_000 {
				return nil, overflowErrorf("exponent too large")
			}
			return bigOf(new(big.Int).Exp(ai, bi, nil)), nil
		}
		if ai.Sign() == 0 {
			return nil, zeroDivErrorf("0.0 cannot be raised to a negative power")
		}
		var err error
		if af, err = bigToFloat(ai); err != nil {
			return nil, err
		}
		if bf, err = bigToFloat(bi); err != nil {
			return nil, err
		}
		return floatVal(math.Pow(af, bf)), nil
	}
	var err error
	if ak == kindInt {
		if af, err = bigToFloat(ai); err != nil {
			return nil, err
		}
	}
	if bk == kindInt {
		if bf, err = bigToFloat(bi); err != nil {
			return nil, err
		}
	}
	if af == 0 && bf < 0 {
		return nil, zeroDivErrorf("0.0 cannot be raised to a negative power")
	}
	if af < 0 && bf != math.Trunc(bf) {
		return complexVal(cpow(complex(af, 0), complex(bf, 0))), nil
	}
	return floatVal(math.Pow(af, bf)), nil
}

func cpow(a, b complex128) complex128 {
	if b == 0 {
		return 1
	}
	if a == 0 {
		return 0
	}
	r := math.Hypot(real(a), imag(a))
	theta := math.Atan2(imag(a), real(a))
	lnr := math.Log(r)
	x := real(b)*lnr - imag(b)*theta
	y := real(b)*theta + imag(b)*lnr
	mag := math.Exp(x)
	return complex(mag*math.Cos(y), mag*math.Sin(y))
}

func unaryNeg(v Value) (Value, error) {
	if u, ok := v.(*undefinedVal); ok {
		return nil, u.fail()
	}
	k, i, f, c := numOf(v)
	switch k {
	case kindInt:
		return bigOf(new(big.Int).Neg(i)), nil
	case kindFloat:
		return floatVal(-f), nil
	case kindComplex:
		return complexVal(-c), nil
	}
	return nil, typeErrorf("bad operand type for unary -: '%s'", TypeName(v))
}

func unaryPos(v Value) (Value, error) {
	if u, ok := v.(*undefinedVal); ok {
		return nil, u.fail()
	}
	k, i, _, _ := numOf(v)
	switch k {
	case kindInt:
		return bigOf(new(big.Int).Set(i)), nil
	case kindFloat, kindComplex:
		return v, nil
	}
	return nil, typeErrorf("bad operand type for unary +: '%s'", TypeName(v))
}

// pyAbs is the builtin abs().
func pyAbs(v Value) (Value, error) {
	if u, ok := v.(*undefinedVal); ok {
		return nil, u.fail()
	}
	k, i, f, c := numOf(v)
	switch k {
	case kindInt:
		return bigOf(new(big.Int).Abs(i)), nil
	case kindFloat:
		return floatVal(math.Abs(f)), nil
	case kindComplex:
		return floatVal(math.Hypot(real(c), imag(c))), nil
	}
	return nil, typeErrorf("bad operand type for abs(): '%s'", TypeName(v))
}

// pyIndex converts a value used as an index/size to an int.
func pyIndex(v Value, what string) (int, error) {
	switch t := v.(type) {
	case boolVal:
		if t {
			return 1, nil
		}
		return 0, nil
	case intVal:
		if !t.i.IsInt64() {
			return 0, overflowErrorf("cannot fit 'int' into an index-sized integer")
		}
		return int(t.i.Int64()), nil
	case *undefinedVal:
		return 0, t.fail()
	}
	return 0, typeErrorf("%s indices must be integers or slices, not %s", what, TypeName(v))
}

// parseIntString implements int(str, 10).
func parseIntString(s string) (*big.Int, bool) {
	t := strings.TrimFunc(s, isPySpace)
	if t == "" {
		return nil, false
	}
	neg := false
	if t[0] == '+' || t[0] == '-' {
		neg = t[0] == '-'
		t = t[1:]
	}
	if t == "" || strings.HasPrefix(t, "_") || strings.HasSuffix(t, "_") {
		return nil, false
	}
	if strings.Contains(t, "__") {
		return nil, false
	}
	t = strings.ReplaceAll(t, "_", "")
	for _, r := range t {
		if r < '0' || r > '9' {
			return nil, false
		}
	}
	i, ok := new(big.Int).SetString(t, 10)
	if !ok {
		return nil, false
	}
	if neg {
		i.Neg(i)
	}
	return i, true
}

// parseIntStringBase implements int(str, base) for the int filter.
func parseIntStringBase(s string, base int) (*big.Int, bool) {
	t := strings.TrimFunc(s, isPySpace)
	neg := false
	if t != "" && (t[0] == '+' || t[0] == '-') {
		neg = t[0] == '-'
		t = t[1:]
	}
	lower := strings.ToLower(t)
	switch base {
	case 16:
		lower = strings.TrimPrefix(lower, "0x")
	case 8:
		lower = strings.TrimPrefix(lower, "0o")
	case 2:
		lower = strings.TrimPrefix(lower, "0b")
	}
	lower = strings.ReplaceAll(lower, "_", "")
	if lower == "" {
		return nil, false
	}
	i, ok := new(big.Int).SetString(lower, base)
	if !ok {
		return nil, false
	}
	if neg {
		i.Neg(i)
	}
	return i, true
}

func isPySpace(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\r', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0xa0:
		return true
	}
	return false
}

// parseFloatString implements float(str).
func parseFloatString(s string) (float64, bool) {
	t := strings.TrimFunc(s, isPySpace)
	if t == "" {
		return 0, false
	}
	if strings.Contains(t, "_") {
		if strings.HasPrefix(t, "_") || strings.HasSuffix(t, "_") || strings.Contains(t, "__") {
			return 0, false
		}
		t = strings.ReplaceAll(t, "_", "")
	}
	lower := strings.ToLower(t)
	sign := 1.0
	body := lower
	if strings.HasPrefix(body, "+") {
		body = body[1:]
	} else if strings.HasPrefix(body, "-") {
		sign = -1
		body = body[1:]
	}
	switch body {
	case "inf", "infinity":
		return sign * math.Inf(1), true
	case "nan":
		return math.NaN(), true
	}
	if strings.ContainsAny(body, "xXpP") || strings.Contains(body, "0x") {
		return 0, false
	}
	f, err := parseDecimalFloat(lower)
	if err != nil {
		return 0, false
	}
	return f, true
}

func parseDecimalFloat(s string) (float64, error) {
	// Reject forms Go accepts but Python does not.
	if strings.HasSuffix(s, ".") && strings.Contains(s, "e") {
		return 0, valueErrorf("bad float")
	}
	var f float64
	var err error
	f, err = strconvParseFloat(s)
	return f, err
}

// pyRound implements the builtin round() for a value and optional precision.
func pyRound(v Value, ndigits int, hasDigits bool) (Value, error) {
	k, i, f, _ := numOf(v)
	switch k {
	case kindInt:
		if !hasDigits {
			return bigOf(new(big.Int).Set(i)), nil
		}
		if ndigits >= 0 {
			return bigOf(new(big.Int).Set(i)), nil
		}
		pow := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-ndigits)), nil)
		half := new(big.Int).Div(pow, big.NewInt(2))
		q, r := new(big.Int).QuoRem(new(big.Int).Abs(i), pow, new(big.Int))
		cmp := r.Cmp(half)
		if cmp > 0 || (cmp == 0 && q.Bit(0) == 1) {
			q.Add(q, big.NewInt(1))
		}
		q.Mul(q, pow)
		if i.Sign() < 0 {
			q.Neg(q)
		}
		return bigOf(q), nil
	case kindFloat:
		if !hasDigits {
			r := roundHalfEven(f)
			bi, _ := big.NewFloat(r).Int(nil)
			return bigOf(bi), nil
		}
		return floatVal(roundFloatDigits(f, ndigits)), nil
	case kindComplex:
		return nil, typeErrorf("type complex doesn't define __round__ method")
	}
	if u, ok := v.(*undefinedVal); ok {
		return nil, u.fail()
	}
	return nil, typeErrorf("type %s doesn't define __round__ method", TypeName(v))
}

func roundHalfEven(f float64) float64 {
	r := math.RoundToEven(f)
	return r
}

func roundFloatDigits(f float64, n int) float64 {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return f
	}
	// Use decimal string rounding to match CPython's correctly-rounded result.
	s := formatFloatFixed(f, n)
	r, err := strconvParseFloat(s)
	if err != nil {
		return f
	}
	return r
}
