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

package vjs

import (
	"fmt"
	"math"

	"github.com/validatorjs/validator/internal/jsdate"
	"github.com/validatorjs/validator/internal/jsnum"
	"github.com/validatorjs/validator/internal/jsregexp"
	"github.com/validatorjs/validator/internal/jsstr"
	"github.com/validatorjs/validator/internal/jsvalue"
)

// toDate converts a date string to a Date, or to null when the string is not
// a date the runtime accepts.
func toDate(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	s, t := assertString(arg(args, 0), "toDate")
	if t != nil {
		return jsvalue.Value{}, t
	}
	time, ok := jsdate.Parse(s)
	if !ok {
		return jsvalue.NullValue, nil
	}
	return jsvalue.DateValue(time), nil
}

// toFloat converts a string to a float, giving NaN when the string is not a
// float the library accepts.
func toFloat(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "toFloat")
	if t != nil {
		return jsvalue.Value{}, t
	}
	v, t2 := isFloat(args)
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	if v.Kind != jsvalue.Boolean || !v.Bool {
		return jsvalue.NumberValue(math.NaN()), nil
	}
	return jsvalue.NumberValue(jsnum.ParseFloat(units)), nil
}

// toInt converts a string to an integer in the given radix, giving NaN when
// no integer can be read.
func toInt(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "toInt")
	if t != nil {
		return jsvalue.Value{}, t
	}
	radix := 10.0
	if v := arg(args, 1); truthy(v) {
		n, ok := toComparisonNumber(v)
		if !ok || jsIsNaN(n) {
			radix = 0
		} else {
			radix = jsnum.Trunc(n)
		}
	}
	return jsvalue.NumberValue(jsnum.ParseInt(units, int(radix))), nil
}

// toBoolean converts a string to a boolean, strictly or loosely.
func toBoolean(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "toBoolean")
	if t != nil {
		return jsvalue.Value{}, t
	}
	strict := truthy(arg(args, 1))
	if strict {
		return jsvalue.BoolValue(jsstr.Equal(units, jsvalue.ToUnits("1")) ||
			reTrueStrict.Test(units)), nil
	}
	return jsvalue.BoolValue(!jsstr.Equal(units, jsvalue.ToUnits("0")) &&
		!reFalse.Test(units) &&
		len(units) != 0), nil
}

var (
	reTrueStrict = mustRegexp("^true$", "i")
	reFalse      = mustRegexp("^false$", "i")
)

// equals reports whether the string is the same string as the comparison.
func equals(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "equals")
	if t != nil {
		return jsvalue.Value{}, t
	}
	other := arg(args, 1)
	if other.Kind != jsvalue.String {
		return jsvalue.False, nil
	}
	return jsvalue.BoolValue(jsstr.Equal(units, other.Str)), nil
}

// contains reports whether the string contains the element, with the options
// the library offers.
func contains(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "contains")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := merge(arg(args, 2), map[string]jsvalue.Value{
		"ignoreCase":     jsvalue.False,
		"minOccurrences": jsvalue.NumberValue(1),
	})
	elem, tElem := utilToString(arg(args, 1))
	if tElem != nil {
		return jsvalue.Value{}, tElem
	}
	minOcc, _ := o.GetStr("minOccurrences")
	var parts [][]uint16
	if optBool(o, "ignoreCase") {
		parts = jsstr.SplitStr(jsstr.ToLower(units), jsstr.ToLower(elem), 0)
	} else {
		parts = jsstr.SplitStr(units, elem, 0)
	}
	return jsvalue.BoolValue(jsCompare(jsvalue.NumberValue(float64(len(parts))), minOcc, ">")), nil
}

// utilToString converts a value to a string the way the library's own
// toString helper does.
// utilToString converts a value to a string the way the library's own
// toString does, which clears the values that are not numbers and hands a
// bigint to isNaN, which raises the runtime's own error for it.
func utilToString(v jsvalue.Value) ([]uint16, *jsvalue.Thrown) {
	switch v.Kind {
	case jsvalue.BigInt:
		return nil, jsvalue.TypeErrorf("Cannot convert a BigInt value to a number")
	case jsvalue.PlainObject, jsvalue.Array, jsvalue.Date, jsvalue.RegExp, jsvalue.Err,
		jsvalue.Function, jsvalue.Symbol:
		return jsStringOf(v), nil
	case jsvalue.Undefined, jsvalue.Null:
		return nil, nil
	case jsvalue.Number:
		if math.IsNaN(v.Num) {
			return nil, nil
		}
		return jsvalue.ToUnits(jsnum.ToString(v.Num)), nil
	}
	return jsStringOf(v), nil
}

// arrayToString renders an array the way the language's own join does for the
// values the library meets.
func arrayToString(v jsvalue.Value) []uint16 {
	var out []uint16
	for i, e := range v.Arr {
		if i > 0 {
			out = append(out, ',')
		}
		out = append(out, jsStringOf(e)...)
	}
	return out
}

// dateToString renders a date the way the language's own toString does.
func dateToString(v jsvalue.Value) []uint16 {
	if math.IsNaN(v.Time) {
		return jsvalue.ToUnits("Invalid Date")
	}
	year, month, day, hour, min, sec, _ := jsdate.Parts(v.Time)
	name := jsdate.WeekdayName(v.Time)
	zone := "GMT+0000"
	zoneName := "(Coordinated Universal Time)"
	return jsvalue.ToUnits(fmt.Sprintf("%s %s %02d %04d %02d:%02d:%02d %s %s", name, monthName(month), day, year, hour, min, sec, zone, zoneName))
}

func monthName(m int) string {
	switch m {
	case 1:
		return "Jan"
	case 2:
		return "Feb"
	case 3:
		return "Mar"
	case 4:
		return "Apr"
	case 5:
		return "May"
	case 6:
		return "Jun"
	case 7:
		return "Jul"
	case 8:
		return "Aug"
	case 9:
		return "Sep"
	case 10:
		return "Oct"
	case 11:
		return "Nov"
	case 12:
		return "Dec"
	}
	return "Jan"
}

// matches reports whether the string matches the pattern, which may be a
// regular expression or a string with separate modifiers.
func matches(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "matches")
	if t != nil {
		return jsvalue.Value{}, t
	}
	pattern := arg(args, 1)
	var re *jsregexp.RegExp
	if pattern.Kind == jsvalue.RegExp {
		re = pattern.Re
	} else {
		source := []uint16{}
		if pattern.Kind != jsvalue.Undefined {
			source = jsvalue.ValueToString(pattern)
		}
		flags := ""
		if m := arg(args, 2); m.Kind != jsvalue.Undefined {
			flags = jsvalue.ToString(jsvalue.ValueToString(m))
		}
		var err *jsvalue.Thrown
		re, err = compileRegexp(source, flags)
		if err != nil {
			return jsvalue.Value{}, err
		}
	}
	return jsvalue.BoolValue(re.Test(units)), nil
}

// trim removes the characters at both ends, or the whitespace when no
// characters are given: the library's trim is the rtrim of the ltrim.
func trimFn(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	v, t := ltrimFn(args)
	if t != nil {
		return jsvalue.Value{}, t
	}
	return rtrimFn([]jsvalue.Value{v, arg(args, 1)})
}

// ltrim removes the characters at the start.
func ltrimFn(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "ltrim")
	if t != nil {
		return jsvalue.Value{}, t
	}
	chars := arg(args, 1)
	if truthy(chars) {
		if chars.Kind != jsvalue.String {
			return jsvalue.Value{}, notAFunctionText("chars.replace")
		}
		return jsvalue.StringValue(ltrimUnits(units, chars.Str)), nil
	}
	return jsvalue.StringValue(ltrimWhitespace(units)), nil
}

// rtrim removes the characters at the end.
func rtrimFn(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "rtrim")
	if t != nil {
		return jsvalue.Value{}, t
	}
	chars := arg(args, 1)
	if truthy(chars) {
		if chars.Kind != jsvalue.String {
			return jsvalue.Value{}, notAFunctionText("chars.replace")
		}
		return jsvalue.StringValue(rtrimUnits(units, chars.Str)), nil
	}
	return jsvalue.StringValue(rtrimWhitespace(units)), nil
}

// ltrimUnits removes the leading characters, matching them literally.
func ltrimUnits(units, chars []uint16) []uint16 {
	pattern, err := jsregexp.New(classPattern(chars), "g")
	if err != nil {
		return units
	}
	return pattern.Replace(units, nil)
}

func rtrimUnits(units, chars []uint16) []uint16 {
	pattern, err := jsregexp.New(classEndPattern(chars), "g")
	if err != nil {
		return units
	}
	return pattern.Replace(units, nil)
}

// classPattern builds the library's "^[chars]+" pattern, escaping the
// characters that need it.
func classPattern(chars []uint16) []uint16 {
	out := []uint16{'^', '['}
	out = append(out, escapeClassChars(chars)...)
	return append(out, ']', '+')
}

// classEndPattern builds the library's "[chars]+$" pattern.
func classEndPattern(chars []uint16) []uint16 {
	out := []uint16{'['}
	out = append(out, escapeClassChars(chars)...)
	return append(out, ']', '+', '$')
}

// escapeClassChars escapes the characters that have a meaning inside a
// character class, the way the library's own replace does.
func escapeClassChars(chars []uint16) []uint16 {
	var out []uint16
	for _, c := range chars {
		switch c {
		case '.', '*', '+', '?', '^', '$', '{', '}', '(', ')', '|', '[', ']', '\\':
			out = append(out, '\\', c)
		default:
			out = append(out, c)
		}
	}
	return out
}

// ltrimWhitespace removes the leading whitespace with the language's own
// pattern.
func ltrimWhitespace(units []uint16) []uint16 {
	return reLtrimWhitespace.Replace(units, nil)
}

var reLtrimWhitespace = mustRegexp("^\\s+", "g")

// rtrimWhitespace removes the trailing whitespace by scanning back, as the
// library does.
func rtrimWhitespace(units []uint16) []uint16 {
	i := len(units) - 1
	for i >= 0 && reSpaceChar.Test([]uint16{units[i]}) {
		i--
	}
	return units[:i+1]
}

var reSpaceChar = mustRegexp("\\s", "")

// stringArg returns a string argument that is a string, or false.
func stringArg(args []jsvalue.Value, i int) ([]uint16, bool) {
	v := arg(args, i)
	if v.Kind == jsvalue.String {
		return v.Str, true
	}
	return nil, false
}

// arg returns an argument, or undefined when it is absent.
func arg(args []jsvalue.Value, i int) jsvalue.Value {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.UndefinedValue
}

// argUnits returns the first argument as code units, or nil when it is not a
// string.
func argUnits(args []jsvalue.Value, i int) []uint16 {
	v := arg(args, i)
	if v.Kind == jsvalue.String {
		return v.Str
	}
	return nil
}

// escape replaces the characters the library escapes.
func escapeFn(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "escape")
	if t != nil {
		return jsvalue.Value{}, t
	}
	out := units
	out = replaceAllLiteral(out, "&", "&amp;")
	out = replaceAllLiteral(out, "\"", "&quot;")
	out = replaceAllLiteral(out, "'", "&#x27;")
	out = replaceAllLiteral(out, "<", "&lt;")
	out = replaceAllLiteral(out, ">", "&gt;")
	out = replaceAllLiteral(out, "/", "&#x2F;")
	out = replaceAllLiteral(out, "\\", "&#x5C;")
	out = replaceAllLiteral(out, "`", "&#96;")
	return jsvalue.StringValue(out), nil
}

// unescape reverses escape, with the ampersand last as the library does.
func unescapeFn(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "unescape")
	if t != nil {
		return jsvalue.Value{}, t
	}
	out := units
	out = replaceAllLiteral(out, "&quot;", "\"")
	out = replaceAllLiteral(out, "&#x27;", "'")
	out = replaceAllLiteral(out, "&lt;", "<")
	out = replaceAllLiteral(out, "&gt;", ">")
	out = replaceAllLiteral(out, "&#x2F;", "/")
	out = replaceAllLiteral(out, "&#x5C;", "\\")
	out = replaceAllLiteral(out, "&#96;", "`")
	out = replaceAllLiteral(out, "&amp;", "&")
	return jsvalue.StringValue(out), nil
}

// replaceAllLiteral replaces every occurrence of a plain string.
func replaceAllLiteral(units []uint16, search, repl string) []uint16 {
	return jsstr.ReplaceAllStr(units, jsvalue.ToUnits(search), jsvalue.ToUnits(repl))
}

// stripLow removes the control characters, keeping new lines when asked.
func stripLow(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "stripLow")
	if t != nil {
		return jsvalue.Value{}, t
	}
	chars := "\\x00-\\x1F\\x7F"
	if truthy(arg(args, 1)) {
		chars = "\\x00-\\x09\\x0B\\x0C\\x0E-\\x1F\\x7F"
	}
	pattern, err := jsregexp.New(classPatternOfChars(chars), "g")
	if err != nil {
		return jsvalue.Value{}, thrownFromRegexpError(err)
	}
	return jsvalue.StringValue(pattern.Replace(units, nil)), nil
}

// classPatternOfChars builds a character class from the library's escaped
// character range text.
func classPatternOfChars(chars string) []uint16 {
	out := []uint16{'['}
	out = append(out, jsvalue.ToUnits(chars)...)
	return append(out, ']', '+')
}

// whitelist removes every character that is not in the given set.
func whitelistFn(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "whitelist")
	if t != nil {
		return jsvalue.Value{}, t
	}
	src := append([]uint16{'[', '^'}, jsvalue.ValueToString(arg(args, 1))...)
	src = append(src, ']', '+')
	pattern, err := jsregexp.New(src, "g")
	if err != nil {
		return jsvalue.Value{}, thrownFromRegexpError(err)
	}
	return jsvalue.StringValue(pattern.Replace(units, nil)), nil
}

// blacklist removes every character in the given set.
func blacklistFn(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "blacklist")
	if t != nil {
		return jsvalue.Value{}, t
	}
	src := append([]uint16{'['}, jsvalue.ValueToString(arg(args, 1))...)
	src = append(src, ']', '+')
	pattern, err := jsregexp.New(src, "g")
	if err != nil {
		return jsvalue.Value{}, thrownFromRegexpError(err)
	}
	return jsvalue.StringValue(pattern.Replace(units, nil)), nil
}

// charsOf converts code units to a string for the pattern builder.
func charsOf(chars []uint16) string {
	return jsvalue.ToString(chars)
}

// negatedClassPattern builds the library's "[^chars]+" pattern.
func negatedClassPattern(chars []uint16) []uint16 {
	out := []uint16{'[', '^'}
	out = append(out, chars...)
	return append(out, ']', '+')
}

// isWhitelisted reports whether every character is in the given set.
func isWhitelistedFn(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isWhitelisted")
	if t != nil {
		return jsvalue.Value{}, t
	}
	if len(units) == 0 {
		return jsvalue.True, nil
	}
	chars := arg(args, 1)
	one := []uint16{0}
	for i := len(units) - 1; i >= 0; i-- {
		one[0] = units[i]
		switch chars.Kind {
		case jsvalue.Undefined, jsvalue.Null:
			return jsvalue.Value{}, readPropertyError(chars, "indexOf")
		case jsvalue.String:
			if jsstr.IndexOf(chars.Str, one, 0) == -1 {
				return jsvalue.False, nil
			}
		case jsvalue.Array:
			found := false
			for _, e := range chars.Arr {
				if e.Kind == jsvalue.String && len(e.Str) == 1 && e.Str[0] == units[i] {
					found = true
					break
				}
			}
			if !found {
				return jsvalue.False, nil
			}
		default:
			return jsvalue.Value{}, notAFunctionText("chars.indexOf")
		}
	}
	return jsvalue.True, nil
}

// includesUnit reports whether the set contains a code unit.
func includesUnit(units []uint16, c uint16) bool {
	for _, u := range units {
		if u == c {
			return true
		}
	}
	return false
}
