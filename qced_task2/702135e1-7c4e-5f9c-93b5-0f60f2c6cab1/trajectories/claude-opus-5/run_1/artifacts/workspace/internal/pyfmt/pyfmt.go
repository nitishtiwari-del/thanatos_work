// Package pyfmt reproduces the parts of CPython's formatting of builtin
// values that mpmath's messages and representations depend on.
package pyfmt

import (
	"math"
	"strconv"
	"strings"
	"unicode"
)

// ReprStr returns the Python repr of a string.
func ReprStr(s string) string {
	quote := byte('\'')
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, r := range s {
		switch {
		case r == rune(quote) || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			b.WriteString(`\x`)
			h := strconv.FormatInt(int64(r), 16)
			if len(h) < 2 {
				b.WriteByte('0')
			}
			b.WriteString(h)
		case r < 0x7f || unicode.IsPrint(r):
			b.WriteRune(r)
		default:
			b.WriteString(`\u`)
			h := strconv.FormatInt(int64(r), 16)
			b.WriteString(strings.Repeat("0", 4-len(h)))
			b.WriteString(h)
		}
	}
	b.WriteByte(quote)
	return b.String()
}

// ReprFloat returns the Python repr of a float: the shortest decimal string
// that round-trips, in exponential notation when the decimal point falls
// outside the range CPython prints in positional notation.
func ReprFloat(x float64) string {
	switch {
	case math.IsNaN(x):
		return "nan"
	case math.IsInf(x, 1):
		return "inf"
	case math.IsInf(x, -1):
		return "-inf"
	}
	neg := math.Signbit(x)
	if neg {
		x = -x
	}
	digits, decpt := shortestDigits(x)
	var s string
	if decpt < -3 || decpt > 16 {
		s = expNotation(digits, decpt, 'e')
	} else {
		s = fixedNotation(digits, decpt)
	}
	if neg {
		s = "-" + s
	}
	return s
}

// shortestDigits returns the shortest round-tripping decimal digits of x >= 0
// and the position of the decimal point relative to the start of the digits,
// so that x = 0.<digits> * 10**decpt.
func shortestDigits(x float64) (string, int) {
	if x == 0 {
		return "0", 1
	}
	e := strconv.FormatFloat(x, 'e', -1, 64)
	mantissa, expPart, _ := strings.Cut(e, "e")
	exp, err := strconv.Atoi(expPart)
	if err != nil {
		return "0", 1
	}
	digits := strings.Replace(mantissa, ".", "", 1)
	return digits, exp + 1
}

func fixedNotation(digits string, decpt int) string {
	return fixedNotationFlag(digits, decpt, true)
}

// fixedNotationFlag renders digits in positional notation; addDot appends
// ".0" to a whole number, as CPython's Py_DTSF_ADD_DOT_0 flag does.
func fixedNotationFlag(digits string, decpt int, addDot bool) string {
	switch {
	case decpt <= 0:
		return "0." + strings.Repeat("0", -decpt) + digits
	case decpt >= len(digits):
		s := digits + strings.Repeat("0", decpt-len(digits))
		if addDot {
			s += ".0"
		}
		return s
	default:
		return digits[:decpt] + "." + digits[decpt:]
	}
}

// reprFloatPart formats a float as CPython does inside a complex repr,
// without appending ".0" to a whole number.
func reprFloatPart(x float64) string {
	switch {
	case math.IsNaN(x):
		return "nan"
	case math.IsInf(x, 1):
		return "inf"
	case math.IsInf(x, -1):
		return "-inf"
	}
	neg := math.Signbit(x)
	if neg {
		x = -x
	}
	digits, decpt := shortestDigits(x)
	var s string
	if decpt < -3 || decpt > 16 {
		s = expNotation(digits, decpt, 'e')
	} else {
		s = fixedNotationFlag(digits, decpt, false)
	}
	if neg {
		s = "-" + s
	}
	return s
}

func expNotation(digits string, decpt int, echar byte) string {
	var b strings.Builder
	b.WriteString(digits[:1])
	if len(digits) > 1 {
		b.WriteByte('.')
		b.WriteString(digits[1:])
	}
	b.WriteByte(echar)
	exp := decpt - 1
	if exp < 0 {
		b.WriteByte('-')
		exp = -exp
	} else {
		b.WriteByte('+')
	}
	s := strconv.Itoa(exp)
	if len(s) < 2 {
		b.WriteByte('0')
	}
	b.WriteString(s)
	return b.String()
}

// ReprComplex returns the Python repr of a complex number.
func ReprComplex(z complex128) string {
	re, im := real(z), imag(z)
	ims := reprFloatPart(im)
	if !strings.HasPrefix(ims, "-") {
		ims = "+" + ims
	}
	if re == 0 && !math.Signbit(re) {
		return ims[1:] + "j"
	}
	return "(" + reprFloatPart(re) + ims + "j)"
}
