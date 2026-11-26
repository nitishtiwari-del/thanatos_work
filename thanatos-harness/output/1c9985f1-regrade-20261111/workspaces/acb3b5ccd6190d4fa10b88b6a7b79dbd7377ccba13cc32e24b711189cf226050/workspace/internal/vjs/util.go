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

// Package vjs is the Go form of validator.js: the string validators and
// sanitizers the JavaScript library exposes, with the same options, the same
// defaults and the same behaviour, including the errors it raises for
// arguments of the wrong type.
//
// The library's own JavaScript works on whatever values its caller passes,
// so each function here takes its arguments as the jsvalue.Value values the
// command line receives and hands its result back as one. The README shows
// the Go string and option forms of the same calls.
package vjs

import (
	"fmt"
	"strings"

	"github.com/validatorjs/validator/internal/jsnum"
	"github.com/validatorjs/validator/internal/jsregexp"
	"github.com/validatorjs/validator/internal/jsstr"
	"github.com/validatorjs/validator/internal/jsvalue"
)

// assertString raises the error the library raises for an argument that is
// not a string.
func assertString(v jsvalue.Value, name string) ([]uint16, *jsvalue.Thrown) {
	if v.Kind == jsvalue.String {
		return v.Str, nil
	}
	if v.Kind == jsvalue.Undefined || v.Kind == jsvalue.Null {
		return nil, jsvalue.TypeErrorf("Expected a string but received a %s", v.KindName())
	}
	return nil, jsvalue.TypeErrorf("Expected a string but received a %s", constructorName(v))
}

// typeOf is the port of the library's util/typeOf: the name the language's
// own Object.prototype.toString call gives the value, in lower case, which
// tells null, array and date apart from object.
func typeOf(v jsvalue.Value) string {
	tag := constructorName(v)
	switch v.Kind {
	case jsvalue.Undefined:
		tag = "Undefined"
	case jsvalue.Null:
		tag = "Null"
	case jsvalue.Err:
		tag = "Error"
	}
	return strings.ToLower(tag)
}

// constructorName is the name the library's own error reports for a value:
// the name of its constructor, as the language reports it.
func constructorName(v jsvalue.Value) string {
	switch v.Kind {
	case jsvalue.Number:
		return "Number"
	case jsvalue.Boolean:
		return "Boolean"
	case jsvalue.String:
		return "String"
	case jsvalue.BigInt:
		return "BigInt"
	case jsvalue.Symbol:
		return "Symbol"
	case jsvalue.RegExp:
		return "RegExp"
	case jsvalue.Date:
		return "Date"
	case jsvalue.Array:
		return "Array"
	case jsvalue.Function:
		return "Function"
	case jsvalue.Err:
		return "Object"
	case jsvalue.PlainObject:
		return "Object"
	}
	return "Object"
}

// truthy reports whether a value is true in the language's own sense.
func truthy(v jsvalue.Value) bool {
	switch v.Kind {
	case jsvalue.Undefined, jsvalue.Null:
		return false
	case jsvalue.Boolean:
		return v.Bool
	case jsvalue.Number:
		return v.Num != 0 && !isNaN(v.Num)
	case jsvalue.String:
		return len(v.Str) > 0
	case jsvalue.BigInt:
		return v.Big.Sign() != 0
	}
	return true
}

func isNaN(f float64) bool { return f != f }

// merge copies the defaults onto the options object the way the library's own
// merge does: an option that is not an object becomes one, and a default is
// taken only where the option's value is undefined.
func merge(options jsvalue.Value, defaults map[string]jsvalue.Value) *jsvalue.Object {
	var o *jsvalue.Object
	switch options.Kind {
	case jsvalue.PlainObject:
		o = options.Obj
	case jsvalue.Array:
		// An array is an object in the language, so its indexed properties
		// are the options.
		copied := jsvalue.NewObject()
		for i, e := range options.Arr {
			copied.Set(itoaUnits(i), e)
		}
		o = copied
	default:
		o = jsvalue.NewObject()
	}
	for key, def := range defaults {
		v, ok := o.GetStr(key)
		if !ok || v.Kind == jsvalue.Undefined {
			o.SetStr(key, def)
		}
	}
	return o
}

// itoaUnits renders a small integer as code units.
func itoaUnits(n int) []uint16 {
	if n == 0 {
		return []uint16{'0'}
	}
	var out []uint16
	for n > 0 {
		out = append([]uint16{uint16('0' + n%10)}, out...)
		n /= 10
	}
	return out
}

// opt reads an option value, returning undefined for a missing property.
func opt(o *jsvalue.Object, name string) jsvalue.Value {
	if o == nil {
		return jsvalue.UndefinedValue
	}
	if v, ok := o.GetStr(name); ok {
		return v
	}
	return jsvalue.UndefinedValue
}

// optBool reads a boolean option with the language's truthiness.
func optBool(o *jsvalue.Object, name string) bool {
	return truthy(opt(o, name))
}

// optStr reads an option that must be a string, or undefined.
func optStr(o *jsvalue.Object, name string) ([]uint16, bool) {
	v := opt(o, name)
	if v.Kind == jsvalue.String {
		return v.Str, true
	}
	return nil, false
}

// optStrOrEmpty reads a string option, giving the empty string for any other
// value, as the library's own string building does.
func optStrOrEmpty(o *jsvalue.Object, name string) []uint16 {
	if s, ok := optStr(o, name); ok {
		return s
	}
	return nil
}

// optArray reads an array option, giving an empty array for anything else.
func optArray(o *jsvalue.Object, name string) []jsvalue.Value {
	v := opt(o, name)
	if v.Kind == jsvalue.Array {
		return v.Arr
	}
	return nil
}

// optNumber reads a number option, giving the not-a-number value for anything
// else.
func optNumber(o *jsvalue.Object, name string) float64 {
	v := opt(o, name)
	if v.Kind == jsvalue.Number {
		return v.Num
	}
	return isNaN64
}

// isNaN64 is the not-a-number value as a float64.
var isNaN64 = nan()

func nan() float64 {
	var f float64
	return f / f
}

// compileRegexp compiles a pattern the way the language's own RegExp
// constructor does, raising its error for a pattern it rejects.
func compileRegexp(source []uint16, flags string) (*jsregexp.RegExp, *jsvalue.Thrown) {
	re, err := jsregexp.New(source, flags)
	if err != nil {
		return nil, thrownFromRegexpError(err)
	}
	return re, nil
}

// thrownFromRegexpError turns the regexp engine's error into the error value
// the library's own runtime reports for the same pattern.
func thrownFromRegexpError(err error) *jsvalue.Thrown {
	return jsvalue.ThrownFromRegexpError(err)
}

// mustRegexp compiles one of the library's own patterns, which never fail.
func mustRegexp(source, flags string) *jsregexp.RegExp {
	re, err := jsregexp.New(jsvalue.ToUnits(source), flags)
	if err != nil {
		panic(err)
	}
	return re
}

// checkHost reports whether the host equals one of the entries or matches one
// of the patterns, the way the library's own checkHost does.
func checkHost(host []uint16, matches []jsvalue.Value) bool {
	for _, m := range matches {
		if m.Kind == jsvalue.String {
			if jsstr.Equal(host, m.Str) {
				return true
			}
		} else if m.Kind == jsvalue.RegExp {
			if m.Re.Test(host) {
				return true
			}
		} else {
			// The library compares with === first, so only the same types can
			// match.
			continue
		}
	}
	return false
}

// checkHostValue reads the list the way the library's own checkHost does,
// which walks the length of whatever it is given.
func checkHostValue(host []uint16, matches jsvalue.Value) bool {
	switch matches.Kind {
	case jsvalue.Array:
		return checkHost(host, matches.Arr)
	case jsvalue.String:
		for _, u := range matches.Str {
			if len(host) == 1 && host[0] == u {
				return true
			}
		}
		return false
	}
	// Anything else has no length the language can walk, so the loop the
	// library runs never starts.
	return false
}

// hostListValue reads a list option for the length test the library makes
// before it calls checkHost.
func hostListValue(v jsvalue.Value) (jsvalue.Value, bool) {
	switch v.Kind {
	case jsvalue.Array:
		return v, true
	case jsvalue.String:
		return v, true
	}
	if v.Kind == jsvalue.Undefined || v.Kind == jsvalue.Null {
		return v, false
	}
	return v, true
}

// includesString reports whether the string contains the value.
func includesString(s, v []uint16) bool {
	return jsstr.IndexOf(s, v, 0) != -1
}

// jsnumParseInt reads an integer the way the language's parseInt does with a
// radix of ten.
func jsnumParseInt(units []uint16) float64 {
	return jsnum.ParseInt(units, 10)
}

// fullMatch returns the whole match of a result.
func fullMatch(input []uint16, m *jsregexp.ExecResult) []uint16 {
	return input[m.Start:m.End]
}

// multilineRegexp joins pattern parts into one pattern, as the library does.
func multilineRegexp(parts []string, flags string) *jsregexp.RegExp {
	return mustRegexp(concat(parts), flags)
}

func concat(parts []string) string {
	out := ""
	for _, p := range parts {
		out += p
	}
	return out
}

// jsStringOf converts a value to a string the way the language's own String
// conversion does: the value a template literal builds.
func jsStringOf(v jsvalue.Value) []uint16 {
	return jsvalue.ValueToString(v)
}

// v8Receiver renders a value the way the runtime names the receiver of a
// method the value does not have.
func v8Receiver(v jsvalue.Value) []uint16 {
	switch v.Kind {
	case jsvalue.Undefined, jsvalue.Null:
		// A method call on these values is reported as a property read
		// instead, which the caller handles.
		return nil
	case jsvalue.Boolean, jsvalue.Number:
		return jsStringOf(v)
	case jsvalue.String:
		return jsvalue.ToUnits(quoteJS(v.Str))
	case jsvalue.BigInt, jsvalue.Date, jsvalue.Symbol:
		return jsvalue.ToUnits("(intermediate value)")
	case jsvalue.RegExp:
		return jsvalue.ToUnits("/" + v.Re.Source + "/")
	case jsvalue.Array:
		parts := make([]string, 0, len(v.Arr))
		for _, e := range v.Arr {
			parts = append(parts, v8ArrayElement(e))
		}
		return jsvalue.ToUnits("[" + joinComma(parts) + "]")
	case jsvalue.PlainObject:
		if len(v.Obj.Keys()) == 0 {
			return jsvalue.ToUnits("{}")
		}
		return jsvalue.ToUnits("{(intermediate value)}")
	}
	return jsvalue.ToUnits("(intermediate value)")
}

// v8ArrayElement renders one element of an array the way the runtime renders
// the array in an error message.
func v8ArrayElement(v jsvalue.Value) string {
	switch v.Kind {
	case jsvalue.Undefined:
		return "null"
	case jsvalue.Null:
		return "null"
	case jsvalue.String:
		return quoteJS(v.Str)
	case jsvalue.Number:
		return jsnum.ToString(v.Num)
	case jsvalue.Boolean:
		if v.Bool {
			return "true"
		}
		return "false"
	case jsvalue.Array:
		parts := make([]string, 0, len(v.Arr))
		for _, e := range v.Arr {
			parts = append(parts, v8ArrayElement(e))
		}
		return "[" + joinComma(parts) + "]"
	}
	return "{}"
}

// joinComma joins parts with a comma.
func joinComma(parts []string) string {
	out := ""
	for i, s := range parts {
		if i > 0 {
			out += ","
		}
		out += s
	}
	return out
}

// quoteJS renders a string the way the runtime quotes it in an error
// message: the JSON encoding of the string, with lone surrogates escaped.
func quoteJS(us []uint16) string {
	var out []byte
	out = append(out, '"')
	for i := 0; i < len(us); i++ {
		c := us[i]
		switch c {
		case '"':
			out = append(out, '\\', '"')
		case '\\':
			out = append(out, '\\', '\\')
		case '\n':
			out = append(out, '\\', 'n')
		case '\r':
			out = append(out, '\\', 'r')
		case '\t':
			out = append(out, '\\', 't')
		case 0x08:
			out = append(out, '\\', 'b')
		case 0x0C:
			out = append(out, '\\', 'f')
		default:
			if c < 0x20 {
				out = append(out, []byte(fmt.Sprintf("\\u%04x", c))...)
			} else if c >= 0xD800 && c <= 0xDFFF {
				out = append(out, []byte(fmt.Sprintf("\\u%04x", c))...)
			} else {
				out = append(out, []byte(string([]rune{rune(c)}))...)
			}
		}
	}
	out = append(out, '"')
	return string(out)
}

// notAFunction raises the error the runtime raises for a method the value
// does not have.
func notAFunction(v jsvalue.Value, method string) *jsvalue.Thrown {
	if v.Kind == jsvalue.Undefined || v.Kind == jsvalue.Null {
		return readPropertyError(v, method)
	}
	msg := append(v8Receiver(v), jsvalue.ToUnits("."+method+" is not a function")...)
	return jsvalue.TypeErrorfUnits(msg)
}

// readPropertyError raises the error the runtime raises for a property of a
// value that has no properties.
func readPropertyError(v jsvalue.Value, prop string) *jsvalue.Thrown {
	if v.Kind == jsvalue.Null {
		return jsvalue.TypeErrorf("Cannot read properties of null (reading '%s')", prop)
	}
	return jsvalue.TypeErrorf("Cannot read properties of undefined (reading '%s')", prop)
}
