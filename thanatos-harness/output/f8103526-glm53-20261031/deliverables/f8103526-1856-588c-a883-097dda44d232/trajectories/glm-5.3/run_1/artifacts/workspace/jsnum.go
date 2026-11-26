package nunjucks

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

// formatNum renders a JavaScript number exactly the way String(n) does.
//
// JavaScript prints integers below 1e21 in decimal notation and other values
// in scientific notation, always using the shortest digit string that reads
// back as the same number.
func formatNum(n float64) string {
	switch {
	case n != n:
		return "NaN"
	case n > math.MaxFloat64:
		return "Infinity"
	case n < -math.MaxFloat64:
		return "-Infinity"
	}
	if n == 0 {
		// Covers both 0 and -0: JavaScript prints "0" for both.
		return "0"
	}
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}

	// Shortest round-trip digits with their decimal exponent: d.dddde±dd.
	shortest := strconv.FormatFloat(n, 'e', -1, 64)
	mant, expPart, _ := strings.Cut(shortest, "e")
	exp, _ := strconv.Atoi(expPart)
	mant = strings.Replace(mant, ".", "", 1)
	// The spec's n is such that value == 0.mant * 10^n, hence exp+1.
	pos := exp + 1
	k := len(mant)

	switch {
	case k <= pos && pos <= 21:
		return sign + mant + strings.Repeat("0", pos-k)
	case 0 < pos && pos <= 21:
		return sign + mant[:pos] + "." + mant[pos:]
	case -6 < pos && pos <= 0:
		return sign + "0." + strings.Repeat("0", -pos) + mant
	}

	es := strconv.Itoa(pos - 1)
	if pos-1 >= 0 {
		es = "+" + es
	}
	if k == 1 {
		return sign + mant + "e" + es
	}
	return sign + mant[:1] + "." + mant[1:] + "e" + es
}

// nanValue returns the NaN value.
func nanValue() float64 { return math.NaN() }

// boolToNum converts a boolean to 1 or 0.
func boolToNum(b Bool) float64 {
	if b {
		return 1
	}
	return 0
}

// jsType classifies values the way the JavaScript abstract equality algorithm
// does. SafeStrings are objects, which is how the original behaves.
type jsType int

const (
	typeUndefined jsType = iota
	typeNull
	typeBoolean
	typeNumber
	typeString
	typeObject
	typeFunction
)

func jsTypeOf(v Value) jsType {
	switch v.(type) {
	case Undefined:
		return typeUndefined
	case Null:
		return typeNull
	case Bool:
		return typeBoolean
	case Num:
		return typeNumber
	case Str:
		return typeString
	case *Func:
		return typeFunction
	}
	return typeObject
}

// toNumber converts a value to a number following the JavaScript ToNumber
// rules. The second result reports whether the result is a number rather than
// NaN produced from a value that has no numeric form, which lets callers
// treat "not a number" distinctly where the original relies on NaN.
func toNumber(v Value) (float64, bool) {
	switch t := v.(type) {
	case Undefined:
		return math.NaN(), false
	case Null:
		return 0, true
	case Bool:
		return boolToNum(t), true
	case Num:
		return float64(t), true
	case Str:
		return strToNumber(string(t)), true
	case SafeStr:
		return math.NaN(), false
	case *Arr:
		if len(t.Items) == 0 {
			return 0, true
		}
		if len(t.Items) == 1 {
			return toNumber(t.Items[0])
		}
		return math.NaN(), false
	case *Obj:
		return math.NaN(), false
	case *RegExp:
		return math.NaN(), false
	case *Func:
		return math.NaN(), false
	}
	return math.NaN(), false
}

// toNumeric coerces a value to a number for arithmetic, mapping values
// without a numeric form to NaN.
func toNumeric(v Value) float64 {
	n, _ := toNumber(v)
	return n
}

// strToNumber implements the JavaScript ToNumber rules for strings.
func strToNumber(s string) float64 {
	t := trimJSUnicodeWhitespace(s)
	if t == "" {
		return 0
	}
	switch t {
	case "Infinity", "+Infinity":
		return math.Inf(1)
	case "-Infinity":
		return math.Inf(-1)
	}
	if isDecimalNumeric(t) {
		if f, err := strconv.ParseFloat(t, 64); err == nil {
			return f
		}
	}
	switch {
	case strings.HasPrefix(t, "0x"), strings.HasPrefix(t, "0X"):
		return radixPrefixToFloat(t[2:], 16)
	case strings.HasPrefix(t, "0o"), strings.HasPrefix(t, "0O"):
		return radixPrefixToFloat(t[2:], 8)
	case strings.HasPrefix(t, "0b"), strings.HasPrefix(t, "0B"):
		return radixPrefixToFloat(t[2:], 2)
	}
	return math.NaN()
}

// trimJSUnicodeWhitespace trims the whitespace JavaScript ignores, which is a
// wider set than Go's strings.TrimSpace.
func trimJSUnicodeWhitespace(s string) string {
	start := 0
	for start < len(s) {
		r, size := utf8.DecodeRuneInString(s[start:])
		if !isJSUnicodeSpace(r) {
			break
		}
		start += size
	}
	s = s[start:]
	for len(s) > 0 {
		r, size := utf8.DecodeLastRuneInString(s)
		if !isJSUnicodeSpace(r) {
			break
		}
		s = s[:len(s)-size]
	}
	return s
}

func isJSUnicodeSpace(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\v', '\f', '\r', 0x00a0, 0x1680, 0x2000, 0x2001,
		0x2002, 0x2003, 0x2004, 0x2005, 0x2006, 0x2007, 0x2008, 0x2009,
		0x200a, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return false
}

// isDecimalNumeric reports whether s is a valid JavaScript decimal literal.
func isDecimalNumeric(s string) bool {
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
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
	if digits == 0 {
		return false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		ed := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			ed++
		}
		if ed == 0 {
			return false
		}
	}
	return i == len(s)
}

func radixPrefixToFloat(s string, radix int) float64 {
	if s == "" {
		return math.NaN()
	}
	n := 0.0
	for i := 0; i < len(s); i++ {
		d := digitVal(s[i])
		if d < 0 || d >= radix {
			return math.NaN()
		}
		n = n*float64(radix) + float64(d)
	}
	return n
}

func digitVal(c byte) int {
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

// jsParseInt implements the JavaScript parseInt function.
func jsParseInt(s string, radix float64) (float64, bool) {
	t := trimJSUnicodeWhitespace(s)
	i := 0
	sign := 1.0
	if i < len(t) && (t[i] == '+' || t[i] == '-') {
		if t[i] == '-' {
			sign = -1
		}
		i++
	}
	rad := 0
	if !math.IsNaN(radix) && !math.IsInf(radix, 0) {
		rad = int(radix)
	}
	if i+1 < len(t) && t[i] == '0' {
		rest := t[i:]
		marker := rest[1]
		switch {
		case (marker == 'x' || marker == 'X') && (rad == 16 || rad == 0):
			return sign * radixPrefixToFloat(rest[2:], 16), true
		case (marker == 'o' || marker == 'O') && (rad == 8 || rad == 0):
			return sign * radixPrefixToFloat(rest[2:], 8), true
		case (marker == 'b' || marker == 'B') && (rad == 2 || rad == 0):
			return sign * radixPrefixToFloat(rest[2:], 2), true
		}
	}
	if rad == 0 {
		rad = 10
	}
	if rad < 2 || rad > 36 {
		return math.NaN(), false
	}
	j := i
	digits := big.NewInt(0)
	base := big.NewInt(int64(rad))
	for j < len(t) {
		d := digitVal(t[j])
		if d < 0 || d >= rad {
			break
		}
		digits.Mul(digits, base)
		digits.Add(digits, big.NewInt(int64(d)))
		j++
	}
	if j == i {
		return math.NaN(), false
	}
	f, _ := big.NewFloat(0).SetInt(digits).Float64()
	return sign * f, true
}

// jsParseFloat implements the JavaScript parseFloat function, which reads the
// longest prefix of the string that forms a decimal literal.
func jsParseFloat(s string) (float64, bool) {
	t := trimJSUnicodeWhitespace(s)
	i := 0
	neg := false
	if i < len(t) && (t[i] == '+' || t[i] == '-') {
		neg = t[i] == '-'
		i++
	}
	if strings.HasPrefix(t[i:], "Infinity") {
		if neg {
			return math.Inf(-1), true
		}
		return math.Inf(1), true
	}
	start := i
	for i < len(t) && t[i] >= '0' && t[i] <= '9' {
		i++
	}
	if i < len(t) && t[i] == '.' {
		i++
		for i < len(t) && t[i] >= '0' && t[i] <= '9' {
			i++
		}
	}
	if i == start {
		return math.NaN(), false
	}
	if i < len(t) && (t[i] == 'e' || t[i] == 'E') {
		j := i + 1
		if j < len(t) && (t[j] == '+' || t[j] == '-') {
			j++
		}
		k := j
		for k < len(t) && t[k] >= '0' && t[k] <= '9' {
			k++
		}
		if k > j {
			i = k
		}
	}
	f, err := strconv.ParseFloat(t[:i], 64)
	if err != nil {
		// Go rejects "5." while JavaScript accepts it.
		u := strings.TrimSuffix(t[:i], ".")
		if u == "" {
			return math.NaN(), false
		}
		f, err = strconv.ParseFloat(u, 64)
		if err != nil {
			return math.NaN(), false
		}
	}
	return f, true
}

// toString converts any value to its JavaScript string representation.
func toString(v Value) string {
	switch t := v.(type) {
	case Undefined:
		return "undefined"
	case Null:
		return "null"
	case Bool:
		if t {
			return "true"
		}
		return "false"
	case Num:
		return formatNum(float64(t))
	case Str:
		return string(t)
	case SafeStr:
		return t.S
	case *Arr:
		var b strings.Builder
		for i, item := range t.Items {
			if i > 0 {
				b.WriteByte(',')
			}
			if !isNullOrUndefined(item) {
				b.WriteString(toString(item))
			}
		}
		return b.String()
	case *Obj:
		return "[object Object]"
	case *RegExp:
		return t.String()
	case *Func:
		return "function " + t.Name + "() { [native code] }"
	}
	return "undefined"
}

// jsFloorDiv implements the // operator: Math.floor(a / b).
func jsFloorDiv(a, b float64) float64 { return math.Floor(a / b) }

// jsMod implements the JavaScript % operator.
func jsMod(a, b float64) float64 {
	if b == 0 || math.IsNaN(a) || math.IsNaN(b) || math.IsInf(a, 0) {
		return math.NaN()
	}
	if math.IsInf(b, 0) {
		return a
	}
	return math.Mod(a, b)
}

// jsRound implements Math.round: halves round towards positive infinity.
func jsRound(f float64) float64 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return f
	}
	r := math.Floor(f + 0.5)
	if r == 0 && f < 0 {
		return math.Copysign(0, -1)
	}
	return r
}
