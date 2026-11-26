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
	"strings"

	"github.com/validatorjs/validator/internal/jsnum"
	"github.com/validatorjs/validator/internal/jsregexp"
)

// ValueToString converts a value to a string the way the language's own String
// conversion does, which is what a template literal builds.
func ValueToString(v Value) []uint16 {
	switch v.Kind {
	case Undefined:
		return ToUnits("undefined")
	case Null:
		return ToUnits("null")
	case Boolean:
		if v.Bool {
			return ToUnits("true")
		}
		return ToUnits("false")
	case Number:
		return ToUnits(jsnum.ToString(v.Num))
	case String:
		return v.Str
	case BigInt:
		return ToUnits(v.Big.String())
	case Symbol:
		return ToUnits("Symbol()")
	case RegExp:
		return ToUnits("/" + v.Re.Source + "/" + v.Re.Flags)
	case Date:
		return ToUnits(dateToDisplayString(v.Time))
	case Array:
		return arrayToDisplayString(v)
	case Err:
		return ToUnits(v.Thrown.Error())
	case Function:
		return ToUnits("function " + ToString(v.Fn.Name) + "() { [native code] }")
	}
	return ToUnits("[object Object]")
}

// arrayToDisplayString renders an array the way the language joins it: the
// elements' own string conversion, with null and undefined as empty strings,
// joined with commas.
func arrayToDisplayString(v Value) []uint16 {
	parts := make([]string, 0, len(v.Arr))
	for _, e := range v.Arr {
		if e.Kind == Undefined || e.Kind == Null {
			parts = append(parts, "")
			continue
		}
		parts = append(parts, ToString(ValueToString(e)))
	}
	return ToUnits(strings.Join(parts, ","))
}

// dateToDisplayString renders a date the way the language's own Date
// conversion does.
func dateToDisplayString(t float64) string {
	return dateDisplayString(t)
}

// ValueKindName names the value the way the language names its type in the
// errors its conversions raise.
func ValueKindName(v Value) string {
	switch v.Kind {
	case Undefined:
		return "undefined"
	case Null:
		return "null"
	case Boolean:
		return "boolean"
	case Number:
		return "number"
	case String:
		return "string"
	case BigInt:
		return "bigint"
	case Symbol:
		return "symbol"
	case RegExp:
		return "object"
	case Date:
		return "object"
	case Array:
		return "object"
	case PlainObject:
		return "object"
	case Function:
		return "function"
	}
	return "undefined"
}

// jsNumberString renders a number the way the language's own number-to-string
// conversion does.
func jsNumberString(f float64) string {
	return jsnum.ToString(f)
}

// ThrownFromRegexpError turns the regexp engine's error into the error value
// the runtime reports for the same pattern.
func ThrownFromRegexpError(err error) *Thrown {
	if se, ok := err.(*jsregexp.SyntaxError); ok {
		return ErrorfUnits("SyntaxError", ToUnits(se.Error()))
	}
	return ErrorfUnits("SyntaxError", ToUnits(err.Error()))
}

// dateDisplayString is implemented by the jsdate package; it is wired in by
// SetDateDisplay so that this package does not import it.
var dateDisplay func(t float64) string

// SetDateDisplay installs the renderer used to convert a date to a string.
func SetDateDisplay(f func(t float64) string) { dateDisplay = f }

func dateDisplayString(t float64) string {
	if dateDisplay == nil {
		return "Invalid Date"
	}
	return dateDisplay(t)
}
