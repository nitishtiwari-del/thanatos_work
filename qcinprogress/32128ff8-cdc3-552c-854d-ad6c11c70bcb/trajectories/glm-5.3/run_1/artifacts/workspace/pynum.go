package jinja

import (
	"errors"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// intMaxStrDigits matches CPython's default limit for decimal conversion.
const intMaxStrDigits = 4300

// intToDecimal converts an int to its decimal representation, raising
// ValueError the way CPython does past the digit limit.
func intToDecimal(n *big.Int) string {
	s := n.String()
	if len(s) > intMaxStrDigits {
		panic(exc("ValueError", "Exceeds the limit (%d digits) for integer string conversion; use sys.set_int_max_str_digits() to increase the limit", intMaxStrDigits))
	}
	return s
}

// intToDecimalErr is intToDecimal with an error return.
func intToDecimalErr(n *big.Int) (string, *Error) {
	s := n.String()
	if len(s) > intMaxStrDigits {
		return "", valueError("Exceeds the limit (%d digits) for integer string conversion; use sys.set_int_max_str_digits() to increase the limit", intMaxStrDigits)
	}
	return s, nil
}

// formatFloatRepr implements Python's repr() for floats: the shortest
// string that round trips, with the exponent applied when the decimal
// point is out of range.
func formatFloatRepr(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	shortest := strconv.FormatFloat(f, 'e', -1, 64)
	mantissa, exp := splitExp(shortest)
	if exp < -4 || exp > 16 {
		// exponential: 1e+16, 1.5e-05 — repr adds no .0 here
		return fixExpFormat(mantissa, exp, false)
	}
	// decimal notation
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.ContainsAny(s, ".") {
		// Python's repr adds a .0 to integral floats.
		s += ".0"
	}
	return s
}

// splitExp returns the mantissa digits (without dot) and the decimal
// exponent of a %e formatted float.
func splitExp(e string) (string, int) {
	i := strings.IndexByte(e, 'e')
	mant := e[:i]
	exp, _ := strconv.Atoi(e[i+1:])
	mant = strings.Replace(mant, ".", "", 1)
	if strings.HasPrefix(mant, "-") {
		mant = mant[1:]
	}
	return mant, exp
}

// fixExpFormat renders digits and a decimal exponent in Python repr form.
func fixExpFormat(digits string, exp int, addDot0 bool) string {
	sign := ""
	if strings.HasPrefix(digits, "-") {
		sign = "-"
		digits = digits[1:]
	}
	var b strings.Builder
	b.WriteString(sign)
	b.WriteByte(digits[0])
	if len(digits) > 1 {
		b.WriteByte('.')
		b.WriteString(digits[1:])
	} else if addDot0 {
		b.WriteString(".0")
	}
	b.WriteByte('e')
	if exp < 0 {
		b.WriteByte('-')
		exp = -exp
	} else {
		b.WriteByte('+')
	}
	if exp < 10 {
		b.WriteByte('0')
	}
	b.WriteString(strconv.Itoa(exp))
	return b.String()
}

// formatComplex renders a complex number like Python's repr/str.
func formatComplex(c complexT) string {
	re := c.re
	im := c.im
	if re == 0 && !math.IsNaN(re) && !math.Signbit(re) {
		// pure imaginary: 1j, -2.5j
		s := formatComplexPart(im)
		return s + "j"
	}
	var b strings.Builder
	b.WriteByte('(')
	b.WriteString(formatComplexPart(re))
	if im >= 0 || math.Signbit(im) && false {
		b.WriteByte('+')
	}
	b.WriteString(formatComplexPart(im))
	b.WriteByte('j')
	b.WriteByte(')')
	return b.String()
}

// formatComplexPart formats one part of a complex; Python's complex
// repr never appends the .0 that float repr does.
func formatComplexPart(f float64) string {
	if f == 0 {
		if math.Signbit(f) {
			return "-0"
		}
		return "0"
	}
	s := formatFloatRepr(f)
	if strings.HasSuffix(s, ".0") {
		s = s[:len(s)-2]
	}
	return s
}

// isPrintable implements str.isprintable().
func isPrintable(r rune) bool {
	if r == ' ' {
		return true
	}
	if r < 0x20 || r == 0x7f {
		return false
	}
	if r < 0x7f {
		return true
	}
	switch {
	case unicode.Is(unicode.Cc, r), unicode.Is(unicode.Cf, r), unicode.Is(unicode.Cs, r),
		unicode.Is(unicode.Co, r), unicode.Is(unicode.Cn, r), unicode.Is(unicode.Zl, r),
		unicode.Is(unicode.Zp, r), unicode.Is(unicode.Zs, r):
		return false
	}
	return true
}

// quoteStr implements Python's repr() for strings.
func quoteStr(s string) string {
	quote := byte('\'')
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte(quote)
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r == rune(quote) {
				b.WriteByte('\\')
				b.WriteRune(r)
				continue
			}
			if isPrintable(r) {
				b.WriteRune(r)
				continue
			}
			switch {
			case r < 0x100:
				b.WriteString(`\x`)
				b.WriteString(hex2(byte(r)))
			case r < 0x10000:
				b.WriteString(`\u`)
				b.WriteString(hex4(r))
			default:
				b.WriteString(`\U`)
				b.WriteString(hex8(r))
			}
		}
	}
	b.WriteByte(quote)
	return b.String()
}

func hex2(b byte) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[b>>4], digits[b&0xf]})
}

// quoteBytes implements Python's repr() for bytes.
func quoteBytes(s string) string {
	quote := byte('\'')
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.Grow(len(s) + 3)
	b.WriteByte('b')
	b.WriteByte(quote)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if c == quote {
				b.WriteByte('\\')
				b.WriteByte(c)
				continue
			}
			if c >= 0x20 && c < 0x7f {
				b.WriteByte(c)
				continue
			}
			b.WriteString(`\x`)
			b.WriteString(hex2(c))
		}
	}
	b.WriteByte(quote)
	return b.String()
}

func hex4(r rune) string {
	const digits = "0123456789abcdef"
	r &= 0xffff
	return string([]byte{
		digits[(r>>12)&0xf], digits[(r>>8)&0xf], digits[(r>>4)&0xf], digits[r&0xf],
	})
}

func hex8(r rune) string {
	const digits = "0123456789abcdef"
	return string([]byte{
		digits[(r>>28)&0xf], digits[(r>>24)&0xf], digits[(r>>20)&0xf], digits[(r>>16)&0xf],
		digits[(r>>12)&0xf], digits[(r>>8)&0xf], digits[(r>>4)&0xf], digits[r&0xf],
	})
}

// unescapeStringLit converts a quoted template string literal the way
// the lexer does: strip the quotes, normalize newlines, then decode
// unicode escapes.
func unescapeStringLit(lit string, newlineSeq string) (string, error) {
	if len(lit) < 2 {
		return "", nil
	}
	body := lit[1 : len(lit)-1]
	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	body = strings.ReplaceAll(body, "\n", newlineSeq)
	return unicodeUnescape(body)
}

// unicodeUnescape decodes a Python 'unicode-escape' style string.
func unicodeUnescape(s string) (string, error) {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		c := s[i]
		if c != '\\' {
			// Non-ascii characters pass through unchanged, like the
			// backslashreplace+unicode-escape pipeline does.
			_, size := utf8.DecodeRuneInString(s[i:])
			b.WriteString(s[i : i+size])
			i += size
			continue
		}
		if i+1 >= len(s) {
			b.WriteByte('\\')
			i++
			continue
		}
		e := s[i+1]
		i += 2
		switch e {
		case '\\':
			b.WriteByte('\\')
		case '\n':
			// line continuation
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'a':
			b.WriteByte(7)
		case 'b':
			b.WriteByte(8)
		case 'f':
			b.WriteByte(12)
		case 'v':
			b.WriteByte(11)
		case '"', '\'':
			b.WriteByte(e)
		case 'x':
			n, ok := readHex(s, i, 2)
			if !ok {
				return "", errTruncated(`\xXX`)
			}
			i += 2
			b.WriteRune(rune(n))
		case 'u':
			n, ok := readHex(s, i, 4)
			if !ok {
				return "", errTruncated(`\uXXXX`)
			}
			i += 4
			b.WriteRune(rune(n))
		case 'U':
			n, ok := readHex(s, i, 8)
			if !ok {
				return "", errTruncated(`\UXXXXXXXX`)
			}
			i += 8
			if n > 0x10FFFF {
				return "", errors.New("illegal Unicode character")
			}
			b.WriteRune(rune(n))
		case 'N':
			if i >= len(s) || s[i] != '{' {
				return "", errors.New(`malformed \N character escape`)
			}
			end := strings.IndexByte(s[i:], '}')
			if end < 0 {
				return "", errors.New(`malformed \N character escape`)
			}
			name := s[i+1 : i+end]
			i += end + 1
			r, ok := lookupUnicodeName(name)
			if !ok {
				return "", errors.New("unknown Unicode character name")
			}
			b.WriteRune(r)
		default:
			if e >= '0' && e <= '7' {
				v := int(e - '0')
				n := 1
				for n < 3 && i < len(s) && s[i] >= '0' && s[i] <= '7' {
					v = v*8 + int(s[i]-'0')
					i++
					n++
				}
				if v > 0xFF {
					return "", errors.New("octal escape value " + strconv.Itoa(v) + " > 255")
				}
				b.WriteRune(rune(v))
				continue
			}
			// Unknown escapes are kept as-is.
			b.WriteByte('\\')
			b.WriteByte(e)
		}
	}
	return b.String(), nil
}

func errTruncated(what string) error {
	return errors.New("truncated " + what + " escape")
}

func readHex(s string, i, n int) (int64, bool) {
	if i+n > len(s) {
		return 0, false
	}
	v := int64(0)
	for k := 0; k < n; k++ {
		c := s[i+k]
		var d int64
		switch {
		case c >= '0' && c <= '9':
			d = int64(c - '0')
		case c >= 'a' && c <= 'f':
			d = int64(c-'a') + 10
		case c >= 'A' && c <= 'F':
			d = int64(c-'A') + 10
		default:
			return 0, false
		}
		v = v*16 + d
	}
	return v, true
}

// lookupUnicodeName looks up a character by its Unicode name for \N{}.
func lookupUnicodeName(name string) (rune, bool) {
	r, ok := unicodeNames[name]
	return r, ok
}

// pyRound implements Python's round() for numbers.
func pyRound(v Value, ndigits Value, hasN bool) (Value, *Error) {
	if !hasN {
		// round(x): integer result, half to even.
		switch x := v.(type) {
		case intT:
			return mkInt(new(big.Int).Set(x.n)), nil
		case boolT:
			if x {
				return newInt(1), nil
			}
			return newInt(0), nil
		case floatT:
			f := float64(x)
			if math.IsNaN(f) || math.IsInf(f, 0) {
				if math.IsNaN(f) {
					return nil, valueError("cannot convert float NaN to integer")
				}
				return nil, overflowError("cannot convert float infinity to integer")
			}
			return floatRoundToInt(f)
		}
		return nil, typeError("type %s doesn't define __round__ method", TypeName(v))
	}
	nd, err := toIndex(ndigits)
	if err != nil {
		return nil, err
	}
	switch x := v.(type) {
	case intT:
		return bigRoundInt(x.n, nd)
	case boolT:
		return mkInt(big.NewInt(b2i(bool(x)))), nil
	case floatT:
		return floatRoundDigits(float64(x), nd)
	}
	return nil, typeError("type %s doesn't define __round__ method", TypeName(v))
}

// toIndex converts a value to an int index the way __index__ does.
func toIndex(v Value) (int, *Error) {
	if s, ok := asBig(v); ok {
		if !s.IsInt64() || s.Int64() > 1<<31-1 || s.Int64() < -(1<<31) {
			return 0, indexError("cannot fit 'int' into an index-sized integer")
		}
		return int(s.Int64()), nil
	}
	return 0, typeError("'%s' object cannot be interpreted as an integer", TypeName(v))
}

// floatRoundToInt rounds a float to the nearest integer, half to even,
// returning a Python int.
func floatRoundToInt(f float64) (Value, *Error) {
	if math.IsNaN(f) {
		return nil, valueError("cannot convert float NaN to integer")
	}
	if math.IsInf(f, 0) {
		return nil, overflowError("cannot convert float infinity to integer")
	}
	t := math.RoundToEven(f)
	// RoundToEven already implements the CPython behaviour of rounding
	// the exact binary value.
	return mkInt(bigFromFloat(t)), nil
}

func bigFromFloat(f float64) *big.Int {
	bi, _ := big.NewFloat(f).Int(nil)
	return bi
}

// bigRoundInt rounds an integer to the given negative power of ten,
// half to even.
func bigRoundInt(n *big.Int, nd int) (Value, *Error) {
	if nd >= 0 {
		return mkInt(new(big.Int).Set(n)), nil
	}
	// When 10**-nd is past the value's own digits the quotient is zero
	// and the result is 0; this also keeps huge exponents cheap.
	digits := len(new(big.Int).Abs(n).String())
	if -nd >= digits+1 {
		return newInt(0), nil
	}
	pow := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-nd)), nil)
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(n, pow, r)
	// |r|*2 compared with pow decides the direction; an exact tie
	// rounds to even, like CPython's round for ints.
	absR := new(big.Int).Abs(r)
	twice := new(big.Int).Mul(absR, big.NewInt(2))
	if twice.Cmp(pow) > 0 {
		if n.Sign() >= 0 {
			q.Add(q, big.NewInt(1))
		} else {
			q.Sub(q, big.NewInt(1))
		}
	} else if twice.Cmp(pow) == 0 && q.Bit(0) == 1 {
		if n.Sign() >= 0 {
			q.Add(q, big.NewInt(1))
		} else {
			q.Sub(q, big.NewInt(1))
		}
	}
	q.Mul(q, pow)
	return mkInt(q), nil
}

// floatRoundDigits rounds a float at a decimal position, half to even,
// using the exact binary value, the way round(x, ndigits) does.
func floatRoundDigits(f float64, nd int) (Value, *Error) {
	if math.IsNaN(f) {
		// round(nan, n) returns nan.
		return floatT(f), nil
	}
	if nd >= 1074 {
		// A double has at most 1074 fractional decimal digits, so
		// rounding beyond that never changes the value.
		return floatT(f), nil
	}
	if f == 0 || math.IsInf(f, 0) {
		// Scaling cannot change infinities, and any zero stays zero.
		return floatT(f), nil
	}
	if nd <= -311 {
		// |f| < 2e308, so |f*10^nd| < 0.5 and the result is zero with
		// the sign of f.
		if math.Signbit(f) {
			return floatT(math.Copysign(0, -1)), nil
		}
		return floatT(0), nil
	}
	// Scale by 10^nd exactly, round half to even, then scale back.
	rat := floatToRat(f)
	if nd >= 0 {
		rat.Mul(rat, new(big.Rat).SetInt(pow10Big(nd)))
	} else {
		rat.Quo(rat, new(big.Rat).SetInt(pow10Big(-nd)))
	}
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(rat.Num(), rat.Denom(), r)
	twice := new(big.Int).Mul(r, big.NewInt(2))
	cmp := twice.CmpAbs(rat.Denom())
	adjust := cmp > 0 || (cmp == 0 && q.Bit(0) == 1)
	if adjust {
		if rat.Num().Sign() >= 0 {
			q.Add(q, big.NewInt(1))
		} else {
			q.Sub(q, big.NewInt(1))
		}
	}
	out := new(big.Rat).SetInt(q)
	if nd > 0 {
		out.Quo(out, new(big.Rat).SetInt(pow10Big(nd)))
	} else if nd < 0 {
		out.Mul(out, new(big.Rat).SetInt(pow10Big(-nd)))
	}
	qf, _ := out.Float64()
	return floatT(qf), nil
}

func pow10Big(n int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

// floatToRat returns the exact rational value of a float.
func floatToRat(f float64) *big.Rat {
	if f == 0 {
		return new(big.Rat)
	}
	bits := math.Float64bits(f)
	exp := int(bits&0x7ff0000000000000>>52) - 1075
	mant := bits & 0x000fffffffffffff
	if int(bits&0x7ff0000000000000>>52) != 0 {
		mant |= 0x0010000000000000
	}
	m := big.NewInt(0).SetUint64(mant)
	if bits&0x8000000000000000 != 0 {
		m.Neg(m)
	}
	if exp >= 0 {
		m.Lsh(m, uint(exp))
		return new(big.Rat).SetInt(m)
	}
	den := new(big.Int).Lsh(big.NewInt(1), uint(-exp))
	return new(big.Rat).SetFrac(m, den)
}

// pyInt implements int() conversions.
func pyInt(v Value, base int) (Value, *Error) {
	switch x := v.(type) {
	case boolT:
		return newInt(b2i(bool(x))), nil
	case intT:
		return mkInt(x.n), nil
	case floatT:
		f := float64(x)
		if math.IsNaN(f) {
			return nil, valueError("cannot convert float NaN to integer")
		}
		if math.IsInf(f, 0) {
			return nil, overflowError("cannot convert float infinity to integer")
		}
		t := math.Trunc(f)
		return mkInt(bigFromFloat(t)), nil
	case strT:
		return parsePyInt(x.s, base)
	case *undefinedT:
		return nil, x.fail(nil)
	}
	return nil, typeError("int() argument must be a string, a bytes-like object or a real number, not '%s'", TypeName(v))
}

// parsePyInt implements int(str) with Python's parsing rules.
func parsePyInt(s string, base int) (Value, *Error) {
	body := strings.TrimFunc(s, unicode.IsSpace)
	if base != 10 {
		return parsePyIntBase(body, base, s)
	}
	// decimal: optional prefix 0b/0o/0x handled by base 0 semantics only
	// when base is 0; with base 10 the prefixes are invalid.
	orig := body
	neg := false
	switch {
	case strings.HasPrefix(body, "-"):
		neg = true
		body = body[1:]
	case strings.HasPrefix(body, "+"):
		body = body[1:]
	}
	if body == "" {
		return nil, intLiteralError(s, base)
	}
	if err := checkUnderscores(body, base); err != nil {
		return nil, err
	}
	clean := strings.ReplaceAll(body, "_", "")
	if len(clean) > intMaxStrDigits {
		return nil, valueError("Exceeds the limit (%d digits) for integer string conversion: value has %d digits; use sys.set_int_max_str_digits() to increase the limit", intMaxStrDigits, len(clean))
	}
	if !allDigits(clean, 10) {
		return nil, intLiteralError(s, base)
	}
	n := new(big.Int)
	if _, ok := n.SetString(clean, 10); !ok {
		return nil, intLiteralError(s, base)
	}
	if neg {
		n.Neg(n)
	}
	_ = orig
	return mkInt(n), nil
}

func intLiteralError(s string, base int) *Error {
	if base != 10 {
		return valueError("invalid literal for int() with base %d: %s", base, quoteStr(s))
	}
	return valueError("invalid literal for int() with base 10: %s", quoteStr(s))
}

func allDigits(s string, base int) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		ok := false
		switch {
		case c >= '0' && c <= '9':
			ok = int(c-'0') < base
		case c >= 'a' && c <= 'z':
			ok = int(c-'a')+10 < base
		case c >= 'A' && c <= 'Z':
			ok = int(c-'A')+10 < base
		}
		if !ok {
			return false
		}
	}
	return true
}

// checkUnderscores validates that underscores only appear between digits.
func checkUnderscores(body string, base int) *Error {
	if !strings.Contains(body, "_") {
		return nil
	}
	for i := 0; i < len(body); i++ {
		if body[i] != '_' {
			continue
		}
		prev := i > 0 && isDigitForBase(body[i-1], base)
		next := i+1 < len(body) && isDigitForBase(body[i+1], base)
		if !prev || !next {
			return intLiteralError(body, base)
		}
	}
	return nil
}

func isDigitForBase(c byte, base int) bool {
	switch {
	case c >= '0' && c <= '9':
		return int(c-'0') < base
	case c >= 'a' && c <= 'z':
		return int(c-'a')+10 < base
	case c >= 'A' && c <= 'Z':
		return int(c-'A')+10 < base
	}
	return false
}

func parsePyIntBase(body string, base int, orig string) (Value, *Error) {
	neg := false
	switch {
	case strings.HasPrefix(body, "-"):
		neg = true
		body = body[1:]
	case strings.HasPrefix(body, "+"):
		body = body[1:]
	}
	prefix := ""
	switch base {
	case 2:
		prefix = "0b"
	case 8:
		prefix = "0o"
	case 16:
		prefix = "0x"
	}
	if prefix != "" {
		low := strings.ToLower(body)
		if strings.HasPrefix(low, prefix) {
			body = body[2:]
		}
	}
	if body == "" || !allDigits(body, base) {
		return nil, intLiteralError(orig, base)
	}
	if err := checkUnderscores(body, base); err != nil {
		return nil, err
	}
	n := new(big.Int)
	if _, ok := n.SetString(strings.ReplaceAll(body, "_", ""), base); !ok {
		return nil, intLiteralError(orig, base)
	}
	if neg {
		n.Neg(n)
	}
	return mkInt(n), nil
}

// pyFloat implements float() conversions.
func pyFloat(v Value) (Value, *Error) {
	switch x := v.(type) {
	case boolT:
		return floatT(b2f(bool(x))), nil
	case intT:
		f, err := intToFloat(x.n)
		if err != nil {
			return nil, err
		}
		return floatT(f), nil
	case floatT:
		return x, nil
	case strT:
		f, err := parsePyFloat(x.s)
		if err != nil {
			return nil, err
		}
		return floatT(f), nil
	case *undefinedT:
		return nil, x.fail(nil)
	}
	return nil, typeError("float() argument must be a string or a real number, not '%s'", TypeName(v))
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// parsePyFloat implements float(str) with Python's rules.
func parsePyFloat(s string) (float64, *Error) {
	body := strings.TrimFunc(s, unicode.IsSpace)
	if body == "" {
		return 0, floatLiteralError(s)
	}
	neg := false
	switch {
	case strings.HasPrefix(body, "-"):
		neg = true
		body = body[1:]
	case strings.HasPrefix(body, "+"):
		body = body[1:]
	}
	// underscore rules
	if strings.Contains(body, "_") {
		if err := checkFloatUnderscores(body); err != nil {
			return 0, floatLiteralError(s)
		}
		body = strings.ReplaceAll(body, "_", "")
	}
	low := strings.ToLower(body)
	if low == "inf" || low == "infinity" {
		if neg {
			return math.Inf(-1), nil
		}
		return math.Inf(1), nil
	}
	if low == "nan" {
		return math.NaN(), nil
	}
	if !validFloatSyntax(body) {
		return 0, floatLiteralError(s)
	}
	f, err := strconv.ParseFloat(body, 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			if neg {
				f = -f
			}
			return f, nil
		}
		return 0, floatLiteralError(s)
	}
	if neg {
		f = -f
	}
	return f, nil
}

func floatLiteralError(s string) *Error {
	return valueError("could not convert string to float: %s", quoteStr(s))
}

func checkFloatUnderscores(body string) *Error {
	for i := 0; i < len(body); i++ {
		if body[i] != '_' {
			continue
		}
		prev := i > 0 && isFloatDigit(body[i-1])
		next := i+1 < len(body) && isFloatDigit(body[i+1])
		if !prev || !next {
			return valueError("bad underscore")
		}
	}
	return nil
}

func isFloatDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// validFloatSyntax checks a decimal/exponent float literal without
// underscores.
func validFloatSyntax(s string) bool {
	if s == "" {
		return false
	}
	i := 0
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		expDigits := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			expDigits++
		}
		if expDigits == 0 {
			return false
		}
	}
	return i == len(s)
}

func mathNaN() float64 { return math.NaN() }
