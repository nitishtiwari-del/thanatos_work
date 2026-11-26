// Copyright (c) 2018 Chris O'Hara <cohara87@gmail.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// Package jsnum implements the number semantics of JavaScript: the string
// the language prints for a number, and the coercions parseInt, parseFloat
// and Number apply to strings.
package jsnum

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// ToString renders f the way String(n) does in JavaScript: the shortest
// decimal digits that round to f, laid out as a plain decimal when the
// exponent is small and in exponential form otherwise.
func ToString(f float64) string {
	if math.IsNaN(f) {
		return "NaN"
	}
	if f == 0 {
		return "0"
	}
	if math.IsInf(f, 1) {
		return "Infinity"
	}
	if math.IsInf(f, -1) {
		return "-Infinity"
	}
	neg := math.Signbit(f)
	a := math.Abs(f)

	digits, exp := shortestDigits(a)
	s := formatDigits(digits, exp)
	if neg {
		return "-" + s
	}
	return s
}

// shortestDigits returns the shortest decimal digits of a (as a string of
// characters without a dot) and the decimal exponent n such that a equals
// 0.digits * 10^n, that is digits with the point before the first digit.
func shortestDigits(a float64) (string, int) {
	// Go's shortest representation gives us the digits we need.
	s := strconv.FormatFloat(a, 'e', -1, 64)
	mantissa, exp := splitExp(s)
	if mantissa == "0" {
		return "0", 0
	}
	return strings.TrimRight(mantissa, "0"), exp
}

// splitExp splits Go's "1.234e+05" into the mantissa without the dot and the
// decimal exponent counted from the first digit.
func splitExp(s string) (string, int) {
	i := strings.IndexByte(s, 'e')
	mant := s[:i]
	exp, _ := strconv.Atoi(s[i+1:])
	digits := strings.Replace(mant, ".", "", 1)
	// The exponent counts from the first digit, so n = exp + 1 counts from
	// before the first digit.
	return digits, exp + 1
}

// formatDigits lays out the digits, whose value is 0.digits * 10^n, the way
// the language prints it.
func formatDigits(digits string, n int) string {
	k := len(digits)
	switch {
	case k <= n && n <= 21:
		// An integer with trailing zeros.
		return digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return "0." + strings.Repeat("0", -n) + digits
	default:
		exp := n - 1
		sign := "+"
		if exp < 0 {
			sign = "-"
			exp = -exp
		}
		if k == 1 {
			return digits + "e" + sign + strconv.Itoa(exp)
		}
		return digits[:1] + "." + digits[1:] + "e" + sign + strconv.Itoa(exp)
	}
}

// ToNumber converts code units to a number the way Number(value) does for the
// forms the validators meet: an optional sign, decimal digits with a fraction
// and exponent, Infinity, and the empty string to 0.
func ToNumber(us []uint16) float64 {
	s := strings.Trim(JSWhitespace(us), "")
	return numberFromTrimmed(s)
}

// JSWhitespace reports the leading and trailing characters String.trim
// removes, as a Go string slice of the input.
func JSWhitespace(us []uint16) string {
	start := 0
	for start < len(us) && isWhitespace(us[start]) {
		start++
	}
	end := len(us)
	for end > start && isWhitespace(us[end-1]) {
		end--
	}
	return unitsToString(us[start:end])
}

func isWhitespace(c uint16) bool {
	switch c {
	case '\t', '\n', 0x0B, 0x0C, '\r', ' ', 0xA0, 0x1680, 0x2000, 0x2001,
		0x2002, 0x2003, 0x2004, 0x2005, 0x2006, 0x2007, 0x2008, 0x2009,
		0x200A, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return false
}

func unitsToString(us []uint16) string {
	var b strings.Builder
	for _, c := range us {
		b.WriteRune(rune(c))
	}
	return b.String()
}

// numberFromTrimmed parses a string already stripped of surrounding
// whitespace, returning NaN for anything the language rejects. The grammar is
// the numeric literal's: an optional sign, then either a hexadecimal,
// binary or octal prefix with its digits, or a decimal with optional fraction
// and exponent.
func numberFromTrimmed(s string) float64 {
	if s == "" {
		return 0
	}
	if s == "Infinity" || s == "+Infinity" {
		return math.Inf(1)
	}
	if s == "-Infinity" {
		return math.Inf(-1)
	}
	body := s
	neg := false
	if len(body) > 1 && (body[0] == '+' || body[0] == '-') {
		neg = body[0] == '-'
		body = body[1:]
	}
	switch {
	case strings.HasPrefix(body, "0x") || strings.HasPrefix(body, "0X"):
		return signedPrefix(neg, body[2:], 16)
	case strings.HasPrefix(body, "0b") || strings.HasPrefix(body, "0B"):
		return signedPrefix(neg, body[2:], 2)
	case strings.HasPrefix(body, "0o") || strings.HasPrefix(body, "0O"):
		return signedPrefix(neg, body[2:], 8)
	}
	// A decimal literal: (digits (. digits?)? | . digits) ([eE] [+-]? digits)?
	i := 0
	digits := 0
	for i < len(body) && isDecimalDigit(body[i]) {
		i++
		digits++
	}
	if i < len(body) && body[i] == '.' {
		i++
		for i < len(body) && isDecimalDigit(body[i]) {
			i++
			digits++
		}
	}
	if digits == 0 {
		return math.NaN()
	}
	if i < len(body) && (body[i] == 'e' || body[i] == 'E') {
		i++
		if i < len(body) && (body[i] == '+' || body[i] == '-') {
			i++
		}
		expDigits := 0
		for i < len(body) && isDecimalDigit(body[i]) {
			i++
			expDigits++
		}
		if expDigits == 0 {
			return math.NaN()
		}
	}
	if i != len(body) {
		return math.NaN()
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		// strconv reports a range error for the huge and the tiny; the
		// language rounds them to an infinity or a zero.
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return v
		}
		return math.NaN()
	}
	return v
}

func isDecimalDigit(c byte) bool { return c >= '0' && c <= '9' }

// signedPrefix reads digits in the given radix after a 0x, 0b or 0o prefix,
// requiring at least one digit.
// signedPrefix reads digits in the given radix after a 0x, 0b or 0o prefix,
// requiring at least one digit.
func signedPrefix(neg bool, s string, radix int) float64 {
	if s == "" {
		return math.NaN()
	}
	v, ok := exactRadixDigits(s, radix)
	if !ok {
		return math.NaN()
	}
	if neg {
		return -v
	}
	return v
}

func allDigits(s string) bool {
	if s == "" {
		return true
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// ParseInt converts code units to a number the way parseInt(str, radix) does:
// leading whitespace, a sign, a radix prefix for 16, and as many digits as
// the radix allows. It returns NaN when no digit can be read.
// ParseInt converts code units to a number the way parseInt(str, radix) does:
// leading whitespace, a sign, a radix prefix for 16, and as many digits as
// the radix allows. It returns NaN when no digit can be read.
func ParseInt(us []uint16, radix int) float64 {
	// Skip the language's whitespace.
	i := 0
	for i < len(us) && isWhitespace(us[i]) {
		i++
	}
	neg := false
	if i < len(us) && (us[i] == '+' || us[i] == '-') {
		neg = us[i] == '-'
		i++
	}
	stripPrefix := true
	if radix == 0 {
		if i+1 < len(us) && us[i] == '0' && (us[i+1] == 'x' || us[i+1] == 'X') {
			radix = 16
			i += 2
			stripPrefix = false
		} else if i+1 < len(us) && us[i] == '0' && (us[i+1] == 'o' || us[i+1] == 'O') {
			radix = 8
			i += 2
			stripPrefix = false
		} else if i+1 < len(us) && us[i] == '0' && (us[i+1] == 'b' || us[i+1] == 'B') {
			radix = 2
			i += 2
			stripPrefix = false
		} else {
			radix = 10
		}
	} else if radix == 16 && stripPrefix {
		if i+1 < len(us) && us[i] == '0' && (us[i+1] == 'x' || us[i+1] == 'X') {
			i += 2
		}
	}
	if radix < 2 || radix > 36 {
		return math.NaN()
	}
	start := i
	for i < len(us) {
		d := digitValue(us[i])
		if d < 0 || d >= radix {
			break
		}
		i++
	}
	if i == start {
		return math.NaN()
	}
	units := us[start:i]
	n, _ := exactRadixUnits(units, radix)
	if neg {
		return -n
	}
	return n
}

// digitValue returns the value of a digit character, or -1.
func digitValue(c uint16) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'z':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'Z':
		return int(c-'A') + 10
	}
	return -1
}

// exactRadixDigits reads every character of s as a digit in the given radix
// and returns the number the language would compute: the exact integer value
// rounded to the nearest float. ok is false when a character is not a digit.
func exactRadixDigits(s string, radix int) (float64, bool) {
	units := make([]uint16, len(s))
	for i := 0; i < len(s); i++ {
		units[i] = uint16(s[i])
	}
	return exactRadixUnits(units, radix)
}

// exactRadixUnits reads code units as digits in the given radix, at least
// one, and converts the exact integer value to the nearest float, the way
// the language converts an integer result to a number.
func exactRadixUnits(units []uint16, radix int) (float64, bool) {
	n := new(big.Int)
	r := big.NewInt(int64(radix))
	d := new(big.Int)
	for _, c := range units {
		v := digitValue(c)
		if v < 0 {
			return 0, false
		}
		n.Mul(n, r)
		n.Add(n, d.SetInt64(int64(v)))
	}
	f, _ := n.Float64()
	return f, true
}

// ParseFloat converts code units to a number the way parseFloat does: leading
// whitespace, a sign, then as much of the string as forms a decimal literal.
// It returns NaN when nothing can be read.
// ParseFloat converts code units to a number the way parseFloat does: leading
// whitespace, a sign, then as much of the string as forms a decimal literal.
// It returns NaN when nothing can be read.
func ParseFloat(us []uint16) float64 {
	// Skip the language's whitespace.
	i := 0
	for i < len(us) && isWhitespace(us[i]) {
		i++
	}
	end := len(us)
	// Take the longest prefix that parses as a decimal literal. A value out of
	// the range of a number still parses: the language rounds it to an
	// infinity or to a zero.
	for end > i {
		v, err := strconv.ParseFloat(unitsToString(us[i:end]), 64)
		if err == nil {
			return v
		}
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return v
		}
		end--
	}
	return math.NaN()
}

// RoundToEven rounds f to the nearest integer, halves to even, the way the
// language rounds when it converts a number to an integer.
func RoundToEven(f float64) float64 {
	return math.RoundToEven(f)
}

// Trunc drops the fraction of f, the way the language's own Math.trunc does.
func Trunc(f float64) float64 { return math.Trunc(f) }
