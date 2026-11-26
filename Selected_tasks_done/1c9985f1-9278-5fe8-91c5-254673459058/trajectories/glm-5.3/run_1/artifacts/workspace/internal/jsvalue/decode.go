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

package jsvalue

import (
	"math"
	"math/big"
	"strings"

	"github.com/validatorjs/validator/internal/jsregexp"
)

// UsageError marks a problem with the way the command was invoked rather than
// with the data. The command line reports it with status 2.
type UsageError struct {
	Message string
}

// Error returns the usage error's message.
func (e *UsageError) Error() string { return e.Message }

// MapMarkers walks a parsed JSON value, turning the marker objects that stand
// for what JSON cannot write into the values they stand for. A marker it does
// not know is a usage error; a marker whose value the runtime would reject
// gives the error the runtime gives.
func MapMarkers(v Value) (Value, error) {
	switch v.Kind {
	case Array:
		items := make([]Value, 0, len(v.Arr))
		for _, e := range v.Arr {
			m, err := MapMarkers(e)
			if err != nil {
				return Value{}, err
			}
			items = append(items, m)
		}
		return ArrayValue(items), nil
	case PlainObject:
		if marker, ok := v.Obj.GetStr("$"); ok {
			return markerValue(marker, v)
		}
		o := NewObject()
		for _, p := range v.Obj.Props {
			m, err := MapMarkers(p.Val)
			if err != nil {
				return Value{}, err
			}
			o.Set(p.Key, m)
		}
		return ObjectValue(o), nil
	}
	return v, nil
}

// markerValue builds the value a {"$": …} object stands for.
func markerValue(marker Value, v Value) (Value, error) {
	if marker.Kind == String {
		switch ToString(marker.Str) {
		case "undefined":
			return UndefinedValue, nil
		case "NaN":
			return NumberValue(math.NaN()), nil
		case "Infinity":
			return NumberValue(math.Inf(1)), nil
		case "-Infinity":
			return NumberValue(math.Inf(-1)), nil
		case "-0":
			return NumberValue(math.Copysign(0, -1)), nil
		case "regexp":
			return newRegexpValue(ValueOf(v, "source"), ValueOf(v, "flags"))
		case "date":
			inner, err := markerOf(v, "value")
			if err != nil {
				return Value{}, err
			}
			return DateFromValue(inner), nil
		case "bigint":
			inner, err := markerOf(v, "value")
			if err != nil {
				return Value{}, err
			}
			return bigIntFromValue(inner)
		}
	}
	return Value{}, &UsageError{Message: "unknown marker '" + ToString(ValueToString(marker)) + "'"}
}

// markerOf decodes one property of a marker object, which is the undefined
// value when the property is missing.
func markerOf(v Value, key string) (Value, error) {
	inner, ok := v.Obj.GetStr(key)
	if !ok {
		return UndefinedValue, nil
	}
	return MapMarkers(inner)
}

// ValueOf returns one property of an object, or the undefined value when the
// property is missing.
func ValueOf(v Value, key string) Value {
	inner, ok := v.Obj.GetStr(key)
	if !ok {
		return UndefinedValue
	}
	return inner
}

// newRegexpValue builds the RegExp the runtime's own constructor builds from
// the given source and flags, which it reads as strings, and reports the
// error the constructor reports for a pattern it rejects.
func newRegexpValue(source, flags Value) (Value, error) {
	flagText := ""
	if flags.Kind != Undefined {
		flagText = ToString(ValueToString(flags))
	}
	re, err := jsregexp.New(ToUnits(ToString(ValueToString(source))), flagText)
	if err != nil {
		return Value{}, ThrownFromRegexpError(err)
	}
	return RegexpValue(re), nil
}

// DateFromValue builds the Date the runtime's constructor would from a value:
// a number gives its own time value, a string is parsed, and anything else is
// converted to a number first.
func DateFromValue(v Value) Value {
	switch v.Kind {
	case Date:
		return v
	case Undefined:
		return DateValue(math.NaN())
	case Number:
		return DateValue(v.Num)
	case String:
		t, ok := parseDate(v.Str)
		if !ok {
			return DateValue(math.NaN())
		}
		return DateValue(t)
	case Null:
		return DateValue(0)
	case Boolean:
		if v.Bool {
			return DateValue(1)
		}
		return DateValue(0)
	}
	return DateValue(math.NaN())
}

// bigIntFromValue builds the BigInt the runtime's own conversion builds,
// reporting the errors it reports for the values it rejects.
func bigIntFromValue(v Value) (Value, error) {
	switch v.Kind {
	case BigInt:
		return v, nil
	case Boolean:
		if v.Bool {
			return BigIntValue(big.NewInt(1)), nil
		}
		return BigIntValue(big.NewInt(0)), nil
	case Number:
		if math.IsNaN(v.Num) || math.IsInf(v.Num, 0) || v.Num != math.Trunc(v.Num) {
			return Value{}, RangeErrorf("The number %s cannot be converted to a BigInt because it is not an integer", jsNumberString(v.Num))
		}
		b, _ := big.NewInt(0).SetString(jsNumberString(v.Num), 10)
		return BigIntValue(b), nil
	case String:
		b, ok := parseBigInt(v.Str)
		if !ok {
			return Value{}, Errorf("SyntaxError", "Cannot convert %s to a BigInt", ToString(v.Str))
		}
		return BigIntValue(b), nil
	case Undefined:
		return Value{}, TypeErrorf("Cannot convert undefined to a BigInt")
	case Null:
		return Value{}, TypeErrorf("Cannot convert null to a BigInt")
	case Symbol:
		return Value{}, TypeErrorf("Cannot convert Symbol() to a BigInt")
	case Array, PlainObject, Date, RegExp, Function, Err:
		// The language turns these into their own string form first, and the
		// digits that does not make fail as a string would.
		b, ok := parseBigInt(ValueToString(v))
		if !ok {
			return Value{}, Errorf("SyntaxError", "Cannot convert %s to a BigInt", ToString(ValueToString(v)))
		}
		return BigIntValue(b), nil
	}
	return Value{}, TypeErrorf("Cannot convert %s to a BigInt", ValueKindName(v))
}

// parseBigInt reads the digit strings the runtime's own BigInt conversion
// accepts: decimal, and the 0x, 0o and 0b prefixes, with surrounding
// whitespace.
func parseBigInt(us []uint16) (*big.Int, bool) {
	text := strings.TrimSpace(ToString(us))
	if text == "" {
		return nil, false
	}
	radix := 10
	switch {
	case strings.HasPrefix(text, "0x") || strings.HasPrefix(text, "0X"):
		radix, text = 16, text[2:]
	case strings.HasPrefix(text, "0o") || strings.HasPrefix(text, "0O"):
		radix, text = 8, text[2:]
	case strings.HasPrefix(text, "0b") || strings.HasPrefix(text, "0B"):
		radix, text = 2, text[2:]
	}
	if text == "" {
		return nil, false
	}
	for i, c := range text {
		if i == 0 && (c == '-' || c == '+') {
			continue
		}
		if !isRadixDigit(c, radix) {
			return nil, false
		}
	}
	b, ok := new(big.Int).SetString(text, radix)
	if !ok {
		return nil, false
	}
	return b, true
}

// isRadixDigit reports whether the rune is a digit of the given radix, the way
// the runtime reads a BigInt's digits.
func isRadixDigit(c rune, radix int) bool {
	switch radix {
	case 16:
		return strings.ContainsRune("0123456789abcdefABCDEF", c)
	case 8:
		return c >= '0' && c <= '7'
	case 2:
		return c == '0' || c == '1'
	}
	return c >= '0' && c <= '9'
}

// parseDate is implemented by the jsdate package; it is wired in by
// SetDateParser so that this package does not import it.
var dateParser func(us []uint16) (float64, bool)

// SetDateParser installs the date parser used to build dates from strings.
func SetDateParser(f func(us []uint16) (float64, bool)) { dateParser = f }

func parseDate(us []uint16) (float64, bool) {
	if dateParser == nil {
		return math.NaN(), false
	}
	return dateParser(us)
}

// NewRegexp builds a RegExp value from source and flags, reporting the error
// the runtime reports for a pattern it rejects.
func NewRegexp(source, flags []uint16) (*jsregexp.RegExp, error) {
	return jsregexp.New(source, ToString(flags))
}

// MustRegexp builds a RegExp value and panics on a pattern the runtime
// rejects. It is for the library's own patterns, which never fail.
func MustRegexp(source, flags string) *jsregexp.RegExp {
	re, err := jsregexp.New(ToUnits(source), flags)
	if err != nil {
		panic(err)
	}
	return re
}
