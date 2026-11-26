package jsval

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// NumberToString converts a number to a string the way JavaScript does.
func NumberToString(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case f == 0:
		return "0"
	case f < 0:
		return "-" + NumberToString(-f)
	case math.IsInf(f, 1):
		return "Infinity"
	}

	// The shortest representation that round-trips, as digits and an exponent:
	// the value is 0.<digits> * 10^n.
	repr := strconv.FormatFloat(f, 'e', -1, 64)
	mantissa, expPart, _ := strings.Cut(repr, "e")
	digits := strings.Replace(mantissa, ".", "", 1)
	exp, err := strconv.Atoi(expPart)
	if err != nil {
		return repr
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
	}
	e := n - 1
	sign := "+"
	if e < 0 {
		sign = "-"
		e = -e
	}
	if k == 1 {
		return digits + "e" + sign + strconv.Itoa(e)
	}
	return digits[:1] + "." + digits[1:] + "e" + sign + strconv.Itoa(e)
}

// ToString converts a value to a string the way JavaScript does.
func ToString(v Value) string {
	switch x := v.(type) {
	case undefinedType:
		return "undefined"
	case nullType:
		return "null"
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		return NumberToString(x)
	case string:
		return x
	case *SafeString:
		return x.Val
	case *Array:
		parts := make([]string, len(x.Items))
		for i, item := range x.Items {
			if IsNullish(item) {
				parts[i] = ""
			} else {
				parts[i] = ToString(item)
			}
		}
		return strings.Join(parts, ",")
	case *Object:
		return "[object Object]"
	case *Function:
		return "function " + x.Name + "() { [native code] }"
	case *RegExp:
		return x.String()
	}
	return ""
}

// ToBoolean converts a value to a boolean the way JavaScript does. Objects,
// including SafeStrings, are always truthy.
func ToBoolean(v Value) bool {
	switch x := v.(type) {
	case undefinedType, nullType:
		return false
	case bool:
		return x
	case float64:
		return x != 0 && !math.IsNaN(x)
	case string:
		return x != ""
	}
	return true
}

// ToPrimitive converts a value to a primitive, as the number and string
// operators do before working on their operands.
func ToPrimitive(v Value) Value {
	switch x := v.(type) {
	case *SafeString:
		return x.Val
	case *Array, *Object, *Function, *RegExp:
		return ToString(x)
	}
	return v
}

// ToNumber converts a value to a number the way JavaScript does.
func ToNumber(v Value) float64 {
	switch x := ToPrimitive(v).(type) {
	case undefinedType:
		return math.NaN()
	case nullType:
		return 0
	case bool:
		if x {
			return 1
		}
		return 0
	case float64:
		return x
	case string:
		return StringToNumber(x)
	}
	return math.NaN()
}

// jsWhitespace is the set of characters JavaScript trims before converting a
// string to a number.
const jsWhitespace = " \t\n\v\f\r\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"

// StringToNumber converts a string to a number the way JavaScript does: the
// whole string must be a numeric literal, or the result is NaN.
func StringToNumber(s string) float64 {
	s = strings.Trim(s, jsWhitespace)
	if s == "" {
		return 0
	}
	if base, digits, ok := radixPrefix(s); ok {
		return parseRadix(digits, base)
	}
	if !isDecimalLiteral(s) {
		return math.NaN()
	}
	body := strings.TrimPrefix(strings.TrimPrefix(s, "+"), "-")
	neg := strings.HasPrefix(s, "-")
	var f float64
	if body == "Infinity" {
		f = math.Inf(1)
	} else {
		var err error
		f, err = strconv.ParseFloat(body, 64)
		if err != nil {
			if numErr, isNum := err.(*strconv.NumError); isNum && numErr.Err == strconv.ErrRange {
				f = math.Inf(1)
				if strings.HasPrefix(body, ".") || body[0] == '0' {
					f = 0
				}
			} else {
				return math.NaN()
			}
		}
	}
	if neg {
		return -f
	}
	return f
}

func radixPrefix(s string) (base int, digits string, ok bool) {
	if len(s) < 3 || s[0] != '0' {
		return 0, "", false
	}
	switch s[1] {
	case 'x', 'X':
		return 16, s[2:], true
	case 'o', 'O':
		return 8, s[2:], true
	case 'b', 'B':
		return 2, s[2:], true
	}
	return 0, "", false
}

// parseRadix converts the digits of a number in the given base to the nearest
// float, which is the value JavaScript computes however long the digits are.
func parseRadix(digits string, base int) float64 {
	if digits == "" {
		return math.NaN()
	}
	for i := 0; i < len(digits); i++ {
		if d := digitValue(digits[i]); d < 0 || d >= base {
			return math.NaN()
		}
	}
	n, ok := new(big.Int).SetString(digits, base)
	if !ok {
		return math.NaN()
	}
	f, _ := new(big.Float).SetInt(n).Float64()
	return f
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

// isDecimalLiteral reports whether s is a JavaScript StrDecimalLiteral.
func isDecimalLiteral(s string) bool {
	if s == "" {
		return false
	}
	if s[0] == '+' || s[0] == '-' {
		s = s[1:]
	}
	if s == "Infinity" {
		return true
	}
	digits := func() int {
		n := 0
		for n < len(s) && s[n] >= '0' && s[n] <= '9' {
			n++
		}
		s = s[n:]
		return n
	}
	intDigits := digits()
	fracDigits := 0
	if strings.HasPrefix(s, ".") {
		s = s[1:]
		fracDigits = digits()
	}
	if intDigits == 0 && fracDigits == 0 {
		return false
	}
	if len(s) > 0 && (s[0] == 'e' || s[0] == 'E') {
		s = s[1:]
		if len(s) > 0 && (s[0] == '+' || s[0] == '-') {
			s = s[1:]
		}
		if digits() == 0 {
			return false
		}
	}
	return s == ""
}

// ToInteger converts a value to an integer, truncating towards zero.
func ToInteger(v Value) int {
	f := ToNumber(v)
	if math.IsNaN(f) {
		return 0
	}
	if math.IsInf(f, 1) || f > math.MaxInt32 {
		return math.MaxInt32
	}
	if math.IsInf(f, -1) || f < math.MinInt32 {
		return math.MinInt32
	}
	return int(math.Trunc(f))
}

// PropertyKey converts a value to a property key string.
func PropertyKey(v Value) string {
	return ToString(ToPrimitive(v))
}

// ParseFloatJS implements the global parseFloat function: it parses the
// longest numeric prefix of the string.
func ParseFloatJS(v Value) float64 {
	s := strings.TrimLeft(ToString(v), jsWhitespace)
	best := math.NaN()
	// Find the longest prefix that is a decimal literal.
	for i := len(s); i > 0; i-- {
		if isDecimalLiteral(s[:i]) {
			best = StringToNumber(s[:i])
			break
		}
	}
	return best
}

// ParseIntJS implements the global parseInt function.
func ParseIntJS(v Value, radix int) float64 {
	s := strings.TrimLeft(ToString(v), jsWhitespace)
	sign := 1.0
	if strings.HasPrefix(s, "-") {
		sign = -1
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	if radix == 16 || radix == 0 {
		if len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
			s = s[2:]
			radix = 16
		} else if radix == 0 {
			radix = 10
		}
	}
	if radix < 2 || radix > 36 {
		return math.NaN()
	}
	n := 0
	for n < len(s) {
		d := digitValue(s[n])
		if d < 0 || d >= radix {
			break
		}
		n++
	}
	if n == 0 {
		return math.NaN()
	}
	return sign * parseRadix(s[:n], radix)
}
