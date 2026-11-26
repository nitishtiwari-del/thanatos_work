package jsonata

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// This file implements the parts of ECMAScript number behaviour that the
// JSONata language depends on: the string conversion of a double (used by
// JSON serialisation) and the conversions performed by the $string() function
// and the numeric formatting functions.

// exactDigits returns the exact decimal digits of the value together with the
// power of ten of the first digit. The value equals 0.digits * 10^exp. The
// digits never have trailing zeros; zero returns digits "0" and exp 1.
func exactDigits(f float64) (digits string, exp int) {
	if f == 0 {
		return "0", 1
	}
	mantissa := strconv.FormatFloat(f, 'e', 800, 64)
	e := strings.IndexByte(mantissa, 'e')
	digits = mantissa[:e]
	exp, _ = strconv.Atoi(mantissa[e+1:])
	if dot := strings.IndexByte(digits, '.'); dot >= 0 {
		digits = digits[:dot] + digits[dot+1:]
	}
	digits = strings.TrimRight(digits, "0")
	return digits, exp + 1
}

// jsNumberToString converts a float64 to a string exactly as ECMAScript's
// Number::toString does, which is how JSON.stringify prints numbers.
func jsNumberToString(f float64) string {
	if math.IsNaN(f) {
		return "NaN"
	}
	if f == 0 {
		return "0"
	}
	sign := ""
	if math.Signbit(f) {
		sign = "-"
		f = -f
	}
	if math.IsInf(f, 1) {
		return sign + "Infinity"
	}
	// Obtain the shortest round-tripping decimal digits of the value.
	mantissa := strconv.FormatFloat(f, 'e', -1, 64)
	e := strings.IndexByte(mantissa, 'e')
	digits := mantissa[:e]
	exp, _ := strconv.Atoi(mantissa[e+1:])
	if dot := strings.IndexByte(digits, '.'); dot >= 0 {
		digits = digits[:dot] + digits[dot+1:]
	}
	// digits is the significant digit string s with k digits, and the value is
	// s * 10^(exp-k+1); n in the spec is exp+1.
	k := len(digits)
	n := exp + 1
	switch {
	case k <= n && n <= 21:
		return sign + digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return sign + digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return sign + "0." + strings.Repeat("0", -n) + digits
	}
	// Scientific notation.
	exponent := n - 1
	expStr := strconv.Itoa(exponent)
	if exponent >= 0 {
		expStr = "+" + expStr
	}
	if k == 1 {
		return sign + digits + "e" + expStr
	}
	return sign + digits[:1] + "." + digits[1:] + "e" + expStr
}

// jsIsInteger reports whether the value is an integral double, following
// ECMAScript's Number.isInteger.
func jsIsInteger(f float64) bool {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return false
	}
	return f == math.Trunc(f)
}

// jsToPrecision15 rounds a non-integer number to 15 significant decimal
// digits and returns the nearest double to the result. This is what the
// $string() function does to every non-integer number it serialises
// (Number(value.toPrecision(15))).
func jsToPrecision15(f float64) float64 {
	if math.IsNaN(f) || math.IsInf(f, 0) || f == 0 || jsIsInteger(f) {
		return f
	}
	const p = 15
	digits, exp := exactDigits(math.Abs(f))
	if len(digits) > p {
		roundUp := digits[p] >= '5'
		digits = digits[:p]
		if roundUp {
			digits = roundDigitsUp(digits)
			if len(digits) > p {
				// The carry added a digit; the value is a power of ten.
				exp++
			}
		}
	}
	digits = strings.TrimRight(digits, "0")
	if digits == "" {
		return 0
	}
	v, err := strconv.ParseFloat("0."+digits+"e"+strconv.Itoa(exp), 64)
	if err != nil {
		return f
	}
	if math.Signbit(f) {
		v = -v
	}
	return v
}

// roundDigitsUp adds one to a decimal digit string, propagating carries.
func roundDigitsUp(digits string) string {
	b := []byte(digits)
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] == '9' {
			b[i] = '0'
			continue
		}
		b[i]++
		return string(b)
	}
	return "1" + string(b)
}

// jsToFixed formats a value exactly like ECMAScript's
// Number.prototype.toFixed with the given number of digits after the point.
// The value must be finite; dp is clamped to the range 0 to 100.
func jsToFixed(f float64, dp int) string {
	if math.IsNaN(f) {
		return "NaN"
	}
	if math.Abs(f) >= 1e21 {
		return jsNumberToString(f)
	}
	sign := ""
	if math.Signbit(f) {
		sign = "-"
		f = -f
	}
	if dp < 0 {
		dp = 0
	}
	if dp > 100 {
		dp = 100
	}
	digits, exp := exactDigits(f)
	// n is the integer closest to f * 10^dp, with ties away from zero (the
	// value is non-negative here, so ties round up). k is the power of ten of
	// the last digit to keep.
	k := exp + dp
	var nDigits string
	switch {
	case k >= len(digits):
		nDigits = digits + strings.Repeat("0", k-len(digits))
	case k < 0:
		nDigits = "0"
	default:
		roundUp := digits[k] >= '5'
		nDigits = strings.TrimLeft(digits[:k], "0")
		if nDigits == "" {
			nDigits = "0"
		}
		if roundUp {
			nDigits = roundDigitsUp(nDigits)
		}
	}
	if dp == 0 {
		return sign + nDigits
	}
	if len(nDigits) <= dp {
		nDigits = strings.Repeat("0", dp-len(nDigits)+1) + nDigits
	}
	return sign + nDigits[:len(nDigits)-dp] + "." + nDigits[len(nDigits)-dp:]
}

// jsParseInt mimics ECMAScript's parseInt(string, 10), which the date/time
// functions use to read numeric fields.
func jsParseInt(s string) (float64, bool) {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' || s[i] == '\v' || s[i] == '\f') {
		i++
	}
	neg := false
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		neg = s[i] == '-'
		i++
	}
	start := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == start {
		return 0, false
	}
	v, err := strconv.ParseFloat(s[start:i], 64)
	if err != nil {
		return 0, false
	}
	if neg {
		v = -v
	}
	return v, true
}

// jsMul returns the product of two numbers rounded to a float64, the way
// JavaScript rounds it. The indirection through a function that the compiler
// cannot inline stops it from fusing this multiply with an enclosing add or
// subtract, which would give a more accurate but different result.
//
//go:noinline
func jsMul(a, b float64) float64 {
	return a * b
}

// jsParseFloat mimics ECMAScript's parseFloat: the longest prefix of the
// string that is a valid decimal literal.
func jsParseFloat(s string) (float64, bool) {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' || s[i] == '\v' || s[i] == '\f') {
		i++
	}
	j := i
	if j < len(s) && (s[j] == '+' || s[j] == '-') {
		j++
	}
	start := j
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}
	if j < len(s) && s[j] == '.' {
		j++
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
	}
	if j == start || (j == start+1 && s[start] == '.') {
		return 0, false
	}
	k := j
	if k < len(s) && (s[k] == 'e' || s[k] == 'E') {
		k++
		if k < len(s) && (s[k] == '+' || s[k] == '-') {
			k++
		}
		d := k
		for k < len(s) && s[k] >= '0' && s[k] <= '9' {
			k++
		}
		if k > d {
			j = k
		}
	}
	v, err := strconv.ParseFloat(s[i:j], 64)
	if err != nil {
		// Values too large for a double become Infinity in JavaScript.
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return v, true
		}
		return 0, false
	}
	return v, true
}

// jsParseNumberString converts a string to a number using the ECMAScript
// string-to-number grammar, as the Number() function and $number() do.
func jsParseNumberString(s string) (float64, bool) {
	trimmed := strings.TrimFunc(s, func(r rune) bool {
		switch r {
		case ' ', '\t', '\n', '\r', '\v', '\f', 0x00A0, 0xFEFF, 0x2028, 0x2029:
			return true
		}
		return false
	})
	if trimmed == "" {
		return 0, true
	}
	switch trimmed {
	case "Infinity", "+Infinity":
		return math.Inf(1), true
	case "-Infinity":
		return math.Inf(-1), true
	}
	if !validDecimalLiteral(trimmed) {
		return math.NaN(), false
	}
	v, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return v, true
		}
		return math.NaN(), false
	}
	return v, true
}

// validDecimalLiteral reports whether s matches the ECMAScript
// StrDecimalLiteral production (as used by the Number function).
func validDecimalLiteral(s string) bool {
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits, dot := 0, false
	for i < len(s) {
		switch {
		case s[i] >= '0' && s[i] <= '9':
			digits++
			i++
		case s[i] == '.' && !dot:
			dot = true
			i++
		case (s[i] == 'e' || s[i] == 'E') && digits > 0:
			i++
			if i < len(s) && (s[i] == '+' || s[i] == '-') {
				i++
			}
			expDigits := 0
			for i < len(s) && s[i] >= '0' && s[i] <= '9' {
				i++
				expDigits++
			}
			return expDigits > 0 && i == len(s)
		default:
			return false
		}
	}
	return digits > 0 && i == len(s)
}

// jsNumberToStringRadix converts a number to a string in the given base, the
// way Number.prototype.toString does. Base 10 uses the shortest representation;
// the other bases spell out the integer value digit by digit.
func jsNumberToStringRadix(v float64, radix int) string {
	if radix == 10 {
		return jsNumberToString(v)
	}
	if math.IsNaN(v) {
		return "NaN"
	}
	if math.IsInf(v, 1) {
		return "Infinity"
	}
	if math.IsInf(v, -1) {
		return "-Infinity"
	}
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	i := new(big.Int)
	new(big.Float).SetFloat64(v).Int(i)
	digits := i.Text(radix)
	if neg {
		return "-" + digits
	}
	return digits
}
