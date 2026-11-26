package jsonata

import (
	"math"
	"strconv"
	"strings"
)

// numToString formats a number exactly as JavaScript's Number.prototype.toString.
func numToString(x float64) string {
	if math.IsNaN(x) {
		return "NaN"
	}
	if x == 0 {
		return "0"
	}
	if x < 0 {
		return "-" + numToString(-x)
	}
	if math.IsInf(x, 1) {
		return "Infinity"
	}
	mant := strconv.FormatFloat(x, 'e', -1, 64) // shortest round trip: d.ddde±dd
	e := strings.IndexByte(mant, 'e')
	exp, _ := strconv.Atoi(mant[e+1:])
	digits := strings.Replace(mant[:e], ".", "", 1)
	k := len(digits)
	n := exp + 1
	switch {
	case k <= n && n <= 21:
		return digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return "0." + strings.Repeat("0", -n) + digits
	case k == 1:
		return digits + "e" + expString(n-1)
	default:
		return digits[:1] + "." + digits[1:] + "e" + expString(n-1)
	}
}

func expString(e int) string {
	if e < 0 {
		return "-" + strconv.Itoa(-e)
	}
	return "+" + strconv.Itoa(e)
}

// toPrecisionValue returns the number that JavaScript's
// Number.prototype.toPrecision(15) yields when read back as a number.
func toPrecisionValue(x float64) float64 {
	if x == 0 || math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	s := strconv.FormatFloat(x, 'e', 14, 64)
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return x
	}
	return v
}

// jsParseFloat implements JavaScript's parseFloat.
func jsParseFloat(s string) float64 {
	// trim JS whitespace
	s = strings.Trim(s, " \t\n\v\f\r\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff")
	// find the longest prefix matching StrDecimalLiteral
	best := -1
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	start := i
	// Infinity
	if strings.HasPrefix(s[start:], "Infinity") {
		if start > 0 && s[0] == '-' {
			return math.Inf(-1)
		}
		return math.Inf(1)
	}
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
	if digits > 0 {
		best = i
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		expDigits := 0
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
			expDigits++
		}
		if expDigits > 0 {
			best = j
		}
	}
	if best < 0 {
		return math.NaN()
	}
	v, err := strconv.ParseFloat(s[:best], 64)
	if err != nil {
		return math.NaN()
	}
	return v
}

// jsParseInt implements JavaScript's parseInt (radix undefined).
func jsParseInt(s string) float64 {
	s = strings.TrimLeft(s, " \t\n\v\f\r\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff")
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	radix := 10
	if len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		radix = 16
		s = s[2:]
	} else if len(s) >= 2 && s[0] == '0' && (s[1] == 'o' || s[1] == 'O') {
		radix = 8
		s = s[2:]
	} else if len(s) >= 2 && s[0] == '0' && (s[1] == 'b' || s[1] == 'B') {
		radix = 2
		s = s[2:]
	}
	var digits strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		var d int
		switch {
		case c >= '0' && c <= '9':
			d = int(c - '0')
		case c >= 'a' && c <= 'z':
			d = int(c-'a') + 10
		case c >= 'A' && c <= 'Z':
			d = int(c-'A') + 10
		default:
			d = 99
		}
		if d >= radix {
			break
		}
		digits.WriteByte(c)
	}
	if digits.Len() == 0 {
		return math.NaN()
	}
	v, err := strconv.ParseFloat(digits.String(), 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return v // ±Inf or the correctly rounded value
		}
		return math.NaN()
	}
	if neg {
		return -v
	}
	return v
}

// jsNumberValue implements JavaScript's Number(string) coercion.
func jsNumberValue(s string) float64 {
	t := strings.Trim(s, " \t\n\v\f\r\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff")
	if t == "" {
		return 0
	}
	switch t {
	case "+Infinity", "Infinity":
		return math.Inf(1)
	case "-Infinity":
		return math.Inf(-1)
	}
	if strings.HasPrefix(t, "0x") || strings.HasPrefix(t, "0X") ||
		strings.HasPrefix(t, "0o") || strings.HasPrefix(t, "0O") ||
		strings.HasPrefix(t, "0b") || strings.HasPrefix(t, "0B") {
		body := t[2:]
		var radix float64
		switch t[1] {
		case 'x', 'X':
			radix = 16
		case 'o', 'O':
			radix = 8
		default:
			radix = 2
		}
		if body == "" {
			return math.NaN()
		}
		var v float64
		for i := 0; i < len(body); i++ {
			c := body[i]
			var d float64
			switch {
			case c >= '0' && c <= '9':
				d = float64(c - '0')
			case c >= 'a' && c <= 'z':
				d = float64(c-'a') + 10
			case c >= 'A' && c <= 'Z':
				d = float64(c-'A') + 10
			default:
				return math.NaN()
			}
			if d >= radix {
				return math.NaN()
			}
			v = v*radix + d
		}
		return v
	}
	v, err := strconv.ParseFloat(t, 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return v
		}
		return math.NaN()
	}
	return v
}

// jsIsInteger reports whether x is an integral number (including ±0 and
// values beyond 2^53 whose nearest representation is an integer).
func jsIsInteger(x float64) bool {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return false
	}
	return x == math.Trunc(x)
}

// jsRound implements JavaScript's Math.round: round half towards +infinity.
func jsRound(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	f := math.Floor(x)
	c := f + 1
	// choose the closer of floor(x) and floor(x)+1; ties round up
	d1 := x - f
	d2 := c - x
	if d2 < d1 {
		return c
	}
	if x == 0 {
		return x
	}
	if x < 0 && x > -1 {
		return -0
	}
	return f
}

// jsToFixed formats a number as JavaScript's Number.prototype.toFixed does.
func jsToFixed(x float64, dp int) string {
	return strconv.FormatFloat(x, 'f', dp, 64)
}

// jsMathPow implements JavaScript's Math.pow.
func jsMathPow(x, y float64) float64 {
	if math.IsNaN(y) {
		return math.NaN()
	}
	if y == 0 {
		return 1
	}
	if math.IsNaN(x) && y != 0 {
		return math.NaN()
	}
	if x == 0 && y < 0 {
		if int64(math.Mod(math.Abs(y), 2)) == 1 && math.Signbit(x) {
			return math.Inf(1)
		}
		return math.Inf(1)
	}
	r := math.Pow(x, y)
	return r
}
