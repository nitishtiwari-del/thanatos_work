package temporal

import (
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"
	"unicode"
)

type jsNull struct{}

// Null is the JavaScript null value. A nil `any` is JavaScript's undefined.
var Null jsNull

// Value holds any JavaScript value that can appear as a property of an option
// bag: a Number (float64), a String (string), a Boolean (bool), a BigInt
// (*big.Int), Null, undefined (nil) or a Temporal object (its pointer).
type Value struct{ v any }

// V wraps a JavaScript value so that it can be stored in a bag or options
// struct.
func V(x any) *Value { return &Value{v: x} }

// props is a JavaScript object seen as a bag of properties. A missing key is
// an absent (undefined) property.
type props map[string]any

// toProps converts an argument into a property bag. The second result reports
// whether the value is a JavaScript object at all.
func toProps(v any) (props, bool) {
	switch v.(type) {
	case nil, jsNull, bool, string, float64, *big.Int:
		return nil, false
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		// Temporal objects are opaque: they have getters, but none of the
		// properties that the operations below look for.
		return props{}, true
	}
	if rv.Kind() != reflect.Struct {
		return nil, false
	}
	result := props{}
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		if field.Type != reflect.TypeOf((*Value)(nil)) {
			continue
		}
		fv := rv.Field(i)
		if fv.IsNil() {
			continue
		}
		val := fv.Interface().(*Value).v
		if val == nil {
			continue
		}
		result[lowerFirst(field.Name)] = val
	}
	return result, true
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToLower(r[0])
	return string(r)
}

// isObject implements the IsObject abstract operation.
func isObject(v any) bool {
	_, ok := toProps(v)
	return ok
}

func isUndefined(v any) bool { return v == nil }

// jsTypeName returns the result of the JavaScript typeof operator.
func jsTypeName(v any) string {
	switch v.(type) {
	case nil:
		return "undefined"
	case jsNull:
		return "object"
	case bool:
		return "boolean"
	case string:
		return "string"
	case float64:
		return "number"
	case *big.Int:
		return "bigint"
	}
	return "object"
}

// toNumber implements the ToNumber abstract operation as the polyfill uses it.
func toNumber(v any) float64 {
	switch x := v.(type) {
	case nil:
		return math.NaN()
	case jsNull:
		return 0
	case bool:
		if x {
			return 1
		}
		return 0
	case float64:
		return x
	case string:
		return stringToNumber(x)
	case *big.Int:
		throwTypeError("Cannot convert BigInt to number")
	}
	// Objects are converted through their string representation.
	return stringToNumber(toJSString(v))
}

// stringToNumber implements the StringToNumber abstract operation.
func stringToNumber(s string) float64 {
	t := strings.Trim(s, " \t\n\v\f\r\u00a0\ufeff\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000")
	if t == "" {
		return 0
	}
	neg := false
	body := t
	switch {
	case strings.HasPrefix(t, "+"):
		body = t[1:]
	case strings.HasPrefix(t, "-"):
		neg = true
		body = t[1:]
	}
	if body == "Infinity" {
		if neg {
			return math.Inf(-1)
		}
		return math.Inf(1)
	}
	if neg == false && len(body) > 2 && body[0] == '0' {
		var base int
		switch body[1] {
		case 'x', 'X':
			base = 16
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		if base != 0 {
			n, ok := new(big.Int).SetString(body[2:], base)
			if !ok {
				return math.NaN()
			}
			f, _ := new(big.Float).SetInt(n).Float64()
			return f
		}
	}
	if strings.ContainsAny(body, "xXoObBpP_") {
		return math.NaN()
	}
	f, err := strconv.ParseFloat(body, 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			// Out-of-range literals become ±Infinity or ±0 in JavaScript.
			if neg {
				return -f
			}
			return f
		}
		return math.NaN()
	}
	if neg {
		return -f
	}
	return f
}

// toJSString implements the ToString abstract operation.
func toJSString(v any) string {
	switch x := v.(type) {
	case nil:
		return "undefined"
	case jsNull:
		return "null"
	case bool:
		if x {
			return "true"
		}
		return "false"
	case string:
		return x
	case float64:
		return formatJSNumber(x)
	case *big.Int:
		return x.String()
	case *Instant:
		return x.ToString(nil)
	case *ZonedDateTime:
		return x.ToString(nil)
	case *PlainDate:
		return x.ToString(nil)
	case *PlainDateTime:
		return x.ToString(nil)
	case *PlainTime:
		return x.ToString(nil)
	case *PlainYearMonth:
		return x.ToString(nil)
	case *PlainMonthDay:
		return x.ToString(nil)
	case *Duration:
		return x.ToString(nil)
	}
	return "[object Object]"
}

// formatJSNumber implements the Number::toString algorithm for radix 10.
func formatJSNumber(f float64) string {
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
	sign := ""
	if f < 0 {
		sign = "-"
		f = -f
	}
	// Shortest round-trip decimal representation: d.dddde±XX
	e := strconv.FormatFloat(f, 'e', -1, 64)
	mantissa, expStr, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expStr)
	digits := strings.Replace(mantissa, ".", "", 1)
	digits = strings.TrimRight(digits, "0")
	if digits == "" {
		digits = "0"
	}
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
	expPart := n - 1
	expSign := "+"
	if expPart < 0 {
		expSign = "-"
		expPart = -expPart
	}
	if k == 1 {
		return sign + digits + "e" + expSign + strconv.Itoa(expPart)
	}
	return sign + digits[:1] + "." + digits[1:] + "e" + expSign + strconv.Itoa(expPart)
}

func isIntegralNumber(f float64) bool {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return false
	}
	return math.Floor(math.Abs(f)) == math.Abs(f)
}

// toIntegerWithTruncation implements ToIntegerWithTruncation.
func toIntegerWithTruncation(v any) float64 {
	number := toNumber(v)
	if number == 0 {
		return 0
	}
	if math.IsNaN(number) || math.IsInf(number, 0) {
		throwRangeError("invalid number value")
	}
	integer := math.Trunc(number)
	if integer == 0 {
		return 0
	}
	return integer
}

func toPositiveIntegerWithTruncation(v any, property string) float64 {
	integer := toIntegerWithTruncation(v)
	if integer <= 0 {
		throwRangeError("property '%s' cannot be a a number less than one", property)
	}
	return integer
}

// toIntegerIfIntegral implements ToIntegerIfIntegral.
func toIntegerIfIntegral(v any) float64 {
	number := toNumber(v)
	if math.IsNaN(number) {
		throwRangeError("not a number")
	}
	if math.IsInf(number, 0) {
		throwRangeError("infinity is out of range")
	}
	if !isIntegralNumber(number) {
		throwRangeError("unsupported fractional value %s", toJSString(v))
	}
	if number == 0 {
		return 0
	}
	return number
}

// requireString implements the polyfill's RequireString.
func requireString(v any) string {
	s, ok := v.(string)
	if !ok {
		throwTypeError("expected a string, not %s", toJSString(v))
	}
	return s
}

// toPrimitiveRequireString implements ToPrimitiveRequireString.
func toPrimitiveRequireString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	if !isObject(v) {
		throwTypeError("month code must be a string")
	}
	return toJSString(v)
}

// toBigInt implements the ToBigInt abstract operation.
func toBigInt(v any) *big.Int {
	switch x := v.(type) {
	case *big.Int:
		return new(big.Int).Set(x)
	case float64:
		throwTypeError("cannot convert number to bigint")
	case string:
		b, ok := parseBigIntString(x)
		if !ok {
			panic(&Error{Name: "SyntaxError", Message: "Cannot convert " + x + " to a BigInt"})
		}
		return b
	case bool:
		if x {
			return big.NewInt(1)
		}
		return big.NewInt(0)
	case nil:
		throwTypeError("Cannot convert undefined to a BigInt")
	case jsNull:
		throwTypeError("Cannot convert null to a BigInt")
	}
	// Objects are converted through ToPrimitive with hint number; for Temporal
	// objects that is their string representation.
	s := toJSString(v)
	b, ok := parseBigIntString(s)
	if !ok {
		panic(&Error{Name: "SyntaxError", Message: "Cannot convert " + s + " to a BigInt"})
	}
	return b
}

// parseBigIntString implements StringToBigInt.
func parseBigIntString(s string) (*big.Int, bool) {
	t := strings.TrimSpace(s)
	if t == "" {
		return big.NewInt(0), true
	}
	if len(t) > 2 && t[0] == '0' {
		var base int
		switch t[1] {
		case 'x', 'X':
			base = 16
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		if base != 0 {
			n, ok := new(big.Int).SetString(t[2:], base)
			return n, ok
		}
	}
	body := t
	neg := false
	if strings.HasPrefix(body, "+") {
		body = body[1:]
	} else if strings.HasPrefix(body, "-") {
		neg = true
		body = body[1:]
	}
	if body == "" {
		return nil, false
	}
	for i := 0; i < len(body); i++ {
		if body[i] < '0' || body[i] > '9' {
			return nil, false
		}
	}
	n, ok := new(big.Int).SetString(body, 10)
	if !ok {
		return nil, false
	}
	if neg {
		n.Neg(n)
	}
	return n, true
}

// getOptionsObject implements GetOptionsObject.
func getOptionsObject(options any) props {
	if options == nil {
		return props{}
	}
	p, ok := toProps(options)
	if ok {
		return p
	}
	if _, isNull := options.(jsNull); isNull {
		throwTypeError("Options parameter must be an object, not null")
	}
	throwTypeError("Options parameter must be an object, not %s", jsTypeName(options))
	return nil
}
