package twig

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// numberToString implements the ECMAScript Number::toString algorithm for
// radix 10.
func numberToString(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case f == 0:
		return "0"
	case f < 0:
		return "-" + numberToString(-f)
	case math.IsInf(f, 1):
		return "Infinity"
	}

	// Shortest round-trip representation gives the digits and the exponent.
	e := strconv.FormatFloat(f, 'e', -1, 64)
	mantissa, expPart, _ := strings.Cut(e, "e")
	digits := strings.Replace(mantissa, ".", "", 1)
	exp, err := strconv.Atoi(expPart)
	if err != nil {
		return e
	}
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
		return digits + "e" + expSign(n-1)
	default:
		return digits[:1] + "." + digits[1:] + "e" + expSign(n-1)
	}
}

func expSign(n int) string {
	if n >= 0 {
		return "+" + strconv.Itoa(n)
	}
	return "-" + strconv.Itoa(-n)
}

// stringToNumber implements Number(string).
func stringToNumber(s string) float64 {
	t := trimJSWhitespace(s)
	if t == "" {
		return 0
	}
	neg := false
	body := t
	if body[0] == '+' || body[0] == '-' {
		neg = body[0] == '-'
		body = body[1:]
	}
	if body == "Infinity" {
		if neg {
			return math.Inf(-1)
		}
		return math.Inf(1)
	}
	if !neg && len(body) > 2 && body[0] == '0' {
		switch body[1] {
		case 'x', 'X':
			return parseRadix(body[2:], 16)
		case 'o', 'O':
			return parseRadix(body[2:], 8)
		case 'b', 'B':
			return parseRadix(body[2:], 2)
		}
	}
	if !isDecimalLiteral(body) {
		return math.NaN()
	}
	v, err := strconv.ParseFloat(body, 64)
	if err != nil {
		return math.NaN()
	}
	if neg {
		return -v
	}
	return v
}

func parseRadix(s string, base int) float64 {
	if s == "" {
		return math.NaN()
	}
	var result float64
	for i := 0; i < len(s); i++ {
		d := digitValue(s[i])
		if d < 0 || d >= base {
			return math.NaN()
		}
		result = result*float64(base) + float64(d)
	}
	return result
}

func digitValue(c byte) int {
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

// isDecimalLiteral reports whether s is a complete unsigned decimal literal.
func isDecimalLiteral(s string) bool {
	n := decimalLiteralLen(s)
	return n == len(s) && n > 0
}

// decimalLiteralLen returns the length of the longest unsigned decimal literal
// prefix of s.
func decimalLiteralLen(s string) int {
	i := 0
	intDigits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		intDigits++
	}
	fracDigits := 0
	if i < len(s) && s[i] == '.' {
		j := i + 1
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
			fracDigits++
		}
		if intDigits > 0 || fracDigits > 0 {
			i = j
		}
	}
	if intDigits == 0 && fracDigits == 0 {
		return 0
	}
	end := i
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
			end = j
		}
	}
	return end
}

// parseFloatString implements the global parseFloat function.
func parseFloatString(s string) float64 {
	t := strings.TrimLeft(s, jsWhitespaceChars)
	i := 0
	neg := false
	if i < len(t) && (t[i] == '+' || t[i] == '-') {
		neg = t[i] == '-'
		i++
	}
	if strings.HasPrefix(t[i:], "Infinity") {
		if neg {
			return math.Inf(-1)
		}
		return math.Inf(1)
	}
	n := decimalLiteralLen(t[i:])
	if n == 0 {
		return math.NaN()
	}
	v, err := strconv.ParseFloat(t[i:i+n], 64)
	if err != nil {
		return math.NaN()
	}
	if neg {
		return -v
	}
	return v
}

// parseIntString implements parseInt(string, 10).
func parseIntString(s string) float64 {
	t := strings.TrimLeft(s, jsWhitespaceChars)
	i := 0
	neg := false
	if i < len(t) && (t[i] == '+' || t[i] == '-') {
		neg = t[i] == '-'
		i++
	}
	start := i
	for i < len(t) && t[i] >= '0' && t[i] <= '9' {
		i++
	}
	if i == start {
		return math.NaN()
	}
	v, err := strconv.ParseFloat(t[start:i], 64)
	if err != nil {
		return math.NaN()
	}
	if neg {
		return -v
	}
	return v
}

// jsMathRound implements Math.round.
func jsMathRound(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) || x == 0 {
		return x
	}
	return math.Floor(x + 0.5)
}

// toFixed implements Number.prototype.toFixed.
func toFixed(x float64, prec int) string {
	if math.IsNaN(x) {
		return "NaN"
	}
	if math.IsInf(x, 0) || math.Abs(x) >= 1e21 {
		return numberToString(x)
	}
	neg := x < 0
	if neg {
		x = -x
	}
	s := new(big.Rat).SetFloat64(x).FloatString(prec)
	if neg {
		s = "-" + s
	}
	return s
}

// digitsAndExponent returns prec+1 decimal digits of x (x > 0) rounded half up
// together with the decimal exponent e so that the value is 0.d1d2... * 10^e,
// that is d1.d2... * 10^(e-1).
func digitsAndExponent(x float64, prec int) (string, int) {
	r := new(big.Rat).SetFloat64(x)
	// Determine an initial exponent estimate.
	e := int(math.Floor(math.Log10(x))) + 1
	ten := big.NewRat(10, 1)
	pow := func(n int) *big.Rat {
		p := new(big.Rat).SetInt64(1)
		if n >= 0 {
			for i := 0; i < n; i++ {
				p.Mul(p, ten)
			}
		} else {
			inv := new(big.Rat).SetFrac64(1, 10)
			for i := 0; i < -n; i++ {
				p.Mul(p, inv)
			}
		}
		return p
	}
	// Normalise so that 10^(e-1) <= x < 10^e.
	for new(big.Rat).Mul(pow(-e), r).Cmp(big.NewRat(1, 1)) >= 0 {
		e++
	}
	for new(big.Rat).Mul(pow(-e+1), r).Cmp(big.NewRat(1, 1)) < 0 {
		e--
	}
	scaled := new(big.Rat).Mul(r, pow(prec+1-e))
	s := scaled.FloatString(0)
	if len(s) > prec+1 {
		// Rounding overflowed into an extra digit.
		e++
		scaled = new(big.Rat).Mul(r, pow(prec+1-e))
		s = scaled.FloatString(0)
	}
	for len(s) < prec+1 {
		s = "0" + s
	}
	return s, e
}

// toExponential implements Number.prototype.toExponential.
func toExponential(x float64, prec int) string {
	if math.IsNaN(x) {
		return "NaN"
	}
	if math.IsInf(x, 0) {
		return numberToString(x)
	}
	neg := x < 0
	if neg {
		x = -x
	}
	var digits string
	var e int
	if x == 0 {
		digits = strings.Repeat("0", prec+1)
		e = 1
	} else {
		digits, e = digitsAndExponent(x, prec)
	}
	out := digits[:1]
	if prec > 0 {
		out += "." + digits[1:]
	}
	out += "e" + expSign(e-1)
	if neg {
		out = "-" + out
	}
	return out
}

// toPrecision implements Number.prototype.toPrecision.
func toPrecision(x float64, prec int) string {
	if math.IsNaN(x) {
		return "NaN"
	}
	if math.IsInf(x, 0) {
		return numberToString(x)
	}
	if prec < 1 {
		return numberToString(x)
	}
	neg := x < 0
	if neg {
		x = -x
	}
	var out string
	if x == 0 {
		digits := strings.Repeat("0", prec)
		out = digits[:1]
		if prec > 1 {
			out += "." + digits[1:]
		}
	} else {
		digits, e := digitsAndExponent(x, prec-1)
		if e-1 < -6 || e-1 >= prec {
			out = digits[:1]
			if prec > 1 {
				out += "." + digits[1:]
			}
			out += "e" + expSign(e-1)
		} else if e <= 0 {
			out = "0." + strings.Repeat("0", -e) + digits
		} else if e >= len(digits) {
			out = digits + strings.Repeat("0", e-len(digits))
		} else {
			out = digits[:e] + "." + digits[e:]
		}
	}
	if neg {
		out = "-" + out
	}
	return out
}

// numberToRadixString implements Number.prototype.toString(radix) for the
// integral values twig.js uses it with.
func numberToRadixString(n uint32, radix int) string {
	return strconv.FormatUint(uint64(n), radix)
}
