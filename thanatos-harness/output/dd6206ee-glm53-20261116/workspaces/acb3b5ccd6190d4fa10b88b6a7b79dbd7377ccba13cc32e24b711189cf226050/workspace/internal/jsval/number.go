package jsval

import (
	"math"
	"strconv"
	"strings"
)

// IsFinite reports whether f is a finite number (not NaN or infinite).
func IsFinite(f float64) bool { return !math.IsNaN(f) && !math.IsInf(f, 0) }

// NumberToString renders a number the way JavaScript's String(n) does.
func NumberToString(f float64) string { return formatNumber(f) }

// formatNumber renders f as JavaScript's Number::toString does. NaN and the
// infinities are not finite; callers must decide how to render them.
func formatNumber(f float64) string {
	if f == 0 {
		return "0"
	}
	sign := ""
	if math.Signbit(f) {
		sign = "-"
		f = -f
	}
	mantissa, n := shortestDigits(f)
	k := len(mantissa)
	switch {
	case n > 21 || n <= -6:
		// Exponential notation: d[.ddd]e(+|-)xx
		s := sign + mantissa[:1]
		if k > 1 {
			s += "." + mantissa[1:]
		}
		e := n - 1
		if e >= 0 {
			return s + "e+" + strconv.Itoa(e)
		}
		return s + "e-" + strconv.Itoa(-e)
	case n >= k:
		return sign + mantissa + strings.Repeat("0", n-k)
	case n > 0:
		return sign + mantissa[:n] + "." + mantissa[n:]
	default:
		return sign + "0." + strings.Repeat("0", -n) + mantissa
	}
}

// shortestDigits returns the shortest round-tripping decimal digits of f and the
// decimal exponent: f = 0.D * 10^exp where D is the digit string.
func shortestDigits(f float64) (digits string, exp int) {
	s := strconv.FormatFloat(f, 'e', -1, 64)
	mantissaPart := s
	e := strings.IndexByte(s, 'e')
	if e >= 0 {
		mantissaPart = s[:e]
		exp, _ = strconv.Atoi(s[e+1:])
	}
	mantissaPart = strings.Replace(mantissaPart, ".", "", 1)
	mantissaPart = strings.TrimRight(mantissaPart, "0")
	if mantissaPart == "" {
		mantissaPart = "0"
	}
	return mantissaPart, exp + 1
}
