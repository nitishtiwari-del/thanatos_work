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
	"math"

	"github.com/validatorjs/validator/internal/jsnum"
	"github.com/validatorjs/validator/internal/jsregexp"
	"github.com/validatorjs/validator/internal/jsstr"
	"github.com/validatorjs/validator/internal/jsvalue"
)

// isAlpha reports whether the string holds only the locale's letters, after
// removing the characters the ignore option names.
func isAlpha(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isAlpha")
	if t != nil {
		return jsvalue.Value{}, t
	}
	locale := "en-US"
	if a := arg(args, 1); a.Kind != jsvalue.Undefined {
		locale = jsvalue.ToString(jsStringOf(a))
	}
	str, t2 := applyIgnore(args, units, 2)
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	p, t3 := tablePattern(alphaPatterns, locale, "alpha[locale]")
	if t3 != nil {
		return jsvalue.Value{}, t3
	}
	if p == nil {
		return jsvalue.Value{}, jsvalue.Errorf("Error", "Invalid locale '%s'", locale)
	}
	return jsvalue.BoolValue(p.Test(str)), nil
}

// isAlphanumeric reports whether the string holds only the locale's letters
// and digits, after removing the ignored characters.
func isAlphanumeric(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isAlphanumeric")
	if t != nil {
		return jsvalue.Value{}, t
	}
	locale := "en-US"
	if a := arg(args, 1); a.Kind != jsvalue.Undefined {
		locale = jsvalue.ToString(jsStringOf(a))
	}
	str, t2 := applyIgnore(args, units, 2)
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	p, t3 := tablePattern(alphanumericPatterns, locale, "alphanumeric[locale]")
	if t3 != nil {
		return jsvalue.Value{}, t3
	}
	if p == nil {
		return jsvalue.Value{}, jsvalue.Errorf("Error", "Invalid locale '%s'", locale)
	}
	return jsvalue.BoolValue(p.Test(str)), nil
}

// applyIgnore removes the ignored characters, as the library's own replace
// does, from the option object at the given position.
func applyIgnore(args []jsvalue.Value, units []uint16, optIndex int) ([]uint16, *jsvalue.Thrown) {
	options := arg(args, optIndex)
	if options.Kind == jsvalue.Undefined {
		return units, nil
	}
	ignore, t := destructure(options, "ignore")
	if t != nil {
		return nil, t
	}
	if !truthy(ignore) {
		return units, nil
	}
	switch ignore.Kind {
	case jsvalue.RegExp:
		return ignore.Re.Replace(units, nil), nil
	case jsvalue.String:
		pattern, err := jsregexp.New(ignoreClassPattern(ignore.Str), "g")
		if err != nil {
			return nil, thrownFromRegexpError(err)
		}
		return pattern.Replace(units, nil), nil
	}
	return nil, jsvalue.Errorf("Error", "ignore should be instance of a String or RegExp")
}

// ignoreClassPattern escapes the characters that have a meaning inside a
// character class, the way the library's own replace does.
func ignoreClassPattern(ignore []uint16) []uint16 {
	out := []uint16{'['}
	for _, c := range ignore {
		switch c {
		case '-', '[', ']', '{', '}', '(', ')', '*', '+', '?', '.', ',', '\\', '^', '$', '|', '#',
			' ', '\t', '\n', '\v', '\f', '\r':
			out = append(out, '\\', c)
		default:
			out = append(out, c)
		}
	}
	return append(out, ']')
}

// isFloat reports whether the string is a float the locale's decimal mark
// allows, within the bounds the options give.
func isFloat(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isFloat")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := optionsOrObject(arg(args, 1))
	mark := "."
	if localeV, has := propOf(o, "locale"); has && truthy(localeV) {
		mark = decimalMarkOf(jsvalue.ToString(jsStringOf(localeV)))
	}
	p, err := jsregexp.New(jsvalue.ToUnits("^(?:[-+])?(?:[0-9]+)?(?:\\"+mark+"[0-9]*)?(?:[eE][\\+\\-]?(?:[0-9]+))?$"), "")
	if err != nil {
		return jsvalue.Value{}, thrownFromRegexpError(err)
	}
	if len(units) == 0 || equalStr(units, ".") || equalStr(units, ",") ||
		equalStr(units, "-") || equalStr(units, "+") {
		return jsvalue.False, nil
	}
	value := jsnum.ParseFloat(jsstr.ReplaceStr(units, jsvalue.ToUnits(","), jsvalue.ToUnits(".")))
	valueV := jsvalue.NumberValue(value)
	if !p.Test(units) {
		return jsvalue.False, nil
	}
	for _, bound := range []struct {
		name string
		op   string
	}{{"min", ">="}, {"max", "<="}, {"lt", "<"}, {"gt", ">"}} {
		has, t2 := hasOwn(o, bound.name)
		if t2 != nil {
			return jsvalue.Value{}, t2
		}
		if !has {
			continue
		}
		v, _ := propOf(o, bound.name)
		if v.IsNullOrUndefined() {
			continue
		}
		if !jsCompare(valueV, v, bound.op) {
			return jsvalue.False, nil
		}
	}
	return jsvalue.True, nil
}

// decimalMarkOf gives the decimal mark the locale names, as the library's own
// template literal renders it: the table's own mark, the string form of a
// member the table inherits, or the undefined value's form for a name the
// table does not know.
func decimalMarkOf(locale string) string {
	if m, ok := tableMark(decimalMarks, locale); ok {
		return m
	}
	return "undefined"
}

// optionsOrObject gives the options value, or an empty object when it is null
// or undefined, the way the library's `options || {}` does.
func optionsOrObject(v jsvalue.Value) jsvalue.Value {
	if v.IsNullOrUndefined() {
		return jsvalue.ObjectValue(jsvalue.NewObject())
	}
	return v
}

// propOf reads a property of an options value, which the language also reads
// from numbers, strings and arrays.
func propOf(options jsvalue.Value, name string) (jsvalue.Value, bool) {
	if options.Kind == jsvalue.PlainObject {
		return options.Obj.GetStr(name)
	}
	if options.Kind == jsvalue.Array {
		return jsvalue.UndefinedValue, false
	}
	return jsvalue.UndefinedValue, false
}

// equalStr reports whether the units equal a string.
func equalStr(units []uint16, s string) bool {
	return jsstr.Equal(units, jsvalue.ToUnits(s))
}

// isInt reports whether the string is an integer within the bounds the
// options give.
func isInt(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isInt")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := optionsOrObject(arg(args, 1))
	allowLeadingZeroes := true
	if v, has := propOf(o, "allow_leading_zeroes"); has && v.Kind == jsvalue.Boolean && !v.Bool {
		allowLeadingZeroes = false
	}
	p := reIntLeadingZeroes
	if !allowLeadingZeroes {
		p = reInt
	}
	strV := jsvalue.StringValue(units)
	passed := true
	for _, bound := range []struct {
		name string
		op   string
	}{{"min", ">="}, {"max", "<="}, {"lt", "<"}, {"gt", ">"}} {
		has, t2 := hasOwn(o, bound.name)
		if t2 != nil {
			return jsvalue.Value{}, t2
		}
		if !has {
			continue
		}
		v, _ := propOf(o, bound.name)
		if v.IsNullOrUndefined() {
			continue
		}
		if !jsCompare(strV, v, bound.op) {
			passed = false
		}
	}
	return jsvalue.BoolValue(passed && p.Test(units)), nil
}

// isPort reports whether the string names a port.
func isPort(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	o := jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{
		"allow_leading_zeroes": jsvalue.False,
		"min":                  jsvalue.NumberValue(0),
		"max":                  jsvalue.NumberValue(65535),
	}))
	return isInt([]jsvalue.Value{arg(args, 0), o})
}

// isNumeric reports whether the string is a number in the locale's form.
func isNumeric(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isNumeric")
	if t != nil {
		return jsvalue.Value{}, t
	}
	options := arg(args, 1)
	if truthy(options) {
		if v, has := propOf(options, "no_symbols"); has && truthy(v) {
			return jsvalue.BoolValue(reNumericNoSymbols.Test(units)), nil
		}
	}
	mark := "."
	if truthy(options) {
		if v, has := propOf(options, "locale"); has && truthy(v) {
			mark = decimalMarkOf(jsvalue.ToString(jsStringOf(v)))
		}
	}
	p, err := jsregexp.New(jsvalue.ToUnits("^[+-]?([0-9]*["+mark+"])?[0-9]+$"), "")
	if err != nil {
		return jsvalue.Value{}, thrownFromRegexpError(err)
	}
	return jsvalue.BoolValue(p.Test(units)), nil
}

// isDecimal reports whether the string is a decimal number in the locale's
// form, raising the library's error for a locale it does not know.
func isDecimal(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isDecimal")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := merge(arg(args, 1), map[string]jsvalue.Value{
		"force_decimal":  jsvalue.False,
		"decimal_digits": jsvalue.StringValueStr("1,"),
		"locale":         jsvalue.StringValueStr("en-US"),
	})
	localeV, _ := o.GetStr("locale")
	locale := jsvalue.ToString(jsStringOf(localeV))
	mark, ok := tableMark(decimalMarks, locale)
	if !ok {
		return jsvalue.Value{}, jsvalue.Errorf("Error", "Invalid locale '%s'", locale)
	}
	stripped := reSpaces.Replace(units, nil)
	for _, bad := range []string{"", "-", "+"} {
		if jsstr.Equal(stripped, jsvalue.ToUnits(bad)) {
			return jsvalue.False, nil
		}
	}
	digits, _ := o.GetStr("decimal_digits")
	force, _ := o.GetStr("force_decimal")
	optional := "?"
	if truthy(force) {
		optional = ""
	}
	src := "^[-+]?([0-9]+)?(\\" + mark + "[0-9]{" + jsvalue.ToString(jsStringOf(digits)) + "})" + optional + "$"
	p, err := jsregexp.New(jsvalue.ToUnits(src), "")
	if err != nil {
		return jsvalue.Value{}, thrownFromRegexpError(err)
	}
	return jsvalue.BoolValue(p.Test(units)), nil
}

// isDivisibleBy reports whether the number the string names is divisible by
// the given number.
func isDivisibleBy(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isDivisibleBy")
	if t != nil {
		return jsvalue.Value{}, t
	}
	fl, t2 := toFloat([]jsvalue.Value{jsvalue.StringValue(units)})
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	divisor := parseIntValue(arg(args, 1))
	return jsvalue.BoolValue(jsRemainder(fl.Num, divisor) == 0), nil
}

// isLowercase reports whether the string is already lower case.
func isLowercase(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isLowercase")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(jsstr.Equal(units, jsstr.ToLower(units))), nil
}

// isUppercase reports whether the string is already upper case.
func isUppercase(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isUppercase")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(jsstr.Equal(units, jsstr.ToUpper(units))), nil
}

// isHexadecimal reports whether the string is a hexadecimal number.
func isHexadecimal(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isHexadecimal")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reHexadecimal.Test(units)), nil
}

// isMongoId reports whether the string is a hexadecimal identifier of the
// length the database uses.
func isMongoId(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	v, t := isHexadecimal(args)
	if t != nil {
		return jsvalue.Value{}, t
	}
	if v.Kind != jsvalue.Boolean || !v.Bool {
		return jsvalue.False, nil
	}
	units, _ := assertString(arg(args, 0), "isMongoId")
	return jsvalue.BoolValue(len(units) == 24), nil
}

// isOctal reports whether the string is an octal number.
func isOctal(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isOctal")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reOctal.Test(units)), nil
}

// isAscii reports whether every character is ASCII.
func isAscii(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isAscii")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reAscii.Test(units)), nil
}

// isMultibyte reports whether any character lies outside ASCII.
func isMultibyte(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isMultibyte")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reMultibyte.Test(units)), nil
}

// isSurrogatePair reports whether the string holds a surrogate pair.
func isSurrogatePair(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isSurrogatePair")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reSurrogatePair.Test(units)), nil
}

// isFullWidth reports whether the string holds a full width character.
func isFullWidth(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isFullWidth")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reFullWidth.Test(units)), nil
}

// isHalfWidth reports whether the string holds a half width character.
func isHalfWidth(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isHalfWidth")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reHalfWidth.Test(units)), nil
}

// isVariableWidth reports whether the string holds both widths.
func isVariableWidth(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isVariableWidth")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reFullWidth.Test(units) && reHalfWidth.Test(units)), nil
}

// isBoolean reports whether the string names a boolean, strictly or loosely.
func isBoolean(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isBoolean")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := arg(args, 1)
	loose := false
	switch o.Kind {
	case jsvalue.Null:
		return jsvalue.Value{}, readPropertyError(o, "loose")
	case jsvalue.Undefined:
		loose = false
	default:
		if v, has := propOf(o, "loose"); has {
			loose = truthy(v)
		}
	}
	if loose {
		return jsvalue.BoolValue(includesStr(looseBooleans, jsstr.ToLower(units))), nil
	}
	return jsvalue.BoolValue(includesStr(strictBooleans, units)), nil
}

// includesStr reports whether the list holds the string, the way the
// library's own includes does, by strict equality.
func includesStr(list []string, units []uint16) bool {
	for _, s := range list {
		if jsstr.Equal(units, jsvalue.ToUnits(s)) {
			return true
		}
	}
	return false
}

var strictBooleans = []string{"true", "false", "1", "0"}
var looseBooleans = []string{"true", "false", "1", "0", "yes", "no"}

// isIn reports whether the string is in the given array, object or string.
func isIn(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isIn")
	if t != nil {
		return jsvalue.Value{}, t
	}
	options := arg(args, 1)
	switch options.Kind {
	case jsvalue.Array:
		// The library turns every element into a string before it looks for
		// its own argument among them, so an element it cannot convert raises
		// the error even when an earlier element already matched.
		strs := make([][]uint16, 0, len(options.Arr))
		for _, e := range options.Arr {
			s, t2 := utilToString(e)
			if t2 != nil {
				return jsvalue.Value{}, t2
			}
			strs = append(strs, s)
		}
		for _, s := range strs {
			if jsstr.Equal(units, s) {
				return jsvalue.True, nil
			}
		}
		return jsvalue.False, nil
	case jsvalue.PlainObject:
		if _, ok := options.Obj.GetStr("hasOwnProperty"); ok {
			return jsvalue.Value{}, notAFunctionText("options.hasOwnProperty")
		}
		_, ok := options.Obj.Get(units)
		return jsvalue.BoolValue(ok), nil
	case jsvalue.Null:
		return jsvalue.Value{}, readPropertyError(options, "hasOwnProperty")
	case jsvalue.String:
		return jsvalue.BoolValue(jsstr.IndexOf(options.Str, units, 0) >= 0), nil
	}
	return jsvalue.False, nil
}

// isJSON reports whether the string is a JSON document the language accepts.
func isJSON(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isJSON")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := merge(arg(args, 1), map[string]jsvalue.Value{
		"allow_primitives": jsvalue.False,
		"allow_any_value":  jsvalue.False,
	})
	obj, err := jsvalue.ParseJSON(units)
	if err != nil {
		return jsvalue.False, nil
	}
	if optBool(o, "allow_any_value") {
		return jsvalue.True, nil
	}
	var primitives []jsvalue.Value
	if optBool(o, "allow_primitives") {
		primitives = []jsvalue.Value{jsvalue.NullValue, jsvalue.False, jsvalue.True}
	}
	for _, p := range primitives {
		if strictEquals(obj, p) {
			return jsvalue.True, nil
		}
	}
	return jsvalue.BoolValue(truthy(obj) && (obj.Kind == jsvalue.PlainObject || obj.Kind == jsvalue.Array)), nil
}

// isLuhnNumber reports whether the string passes the Luhn check.
func isLuhnNumberFn(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isLuhnNumber")
	if t != nil {
		return jsvalue.Value{}, t
	}
	sanitized := reStripDashesSpaces.Replace(units, nil)
	sum := 0.0
	shouldDouble := false
	for i := len(sanitized) - 1; i >= 0; i-- {
		// The language's parseInt reads a single character, giving the
		// not-a-number value for anything that is not a digit.
		d := jsnum.ParseInt(sanitized[i:i+1], 10)
		if shouldDouble {
			d *= 2
			if d >= 10 {
				sum += (math.Mod(d, 10)) + 1
			} else {
				sum += d
			}
		} else {
			sum += d
		}
		shouldDouble = !shouldDouble
	}
	// The checksum being zero is not enough: the answer is the sanitized
	// string itself, which is only truthy when it is not empty.
	if math.Mod(sum, 10) == 0 && len(sanitized) > 0 {
		return jsvalue.True, nil
	}
	return jsvalue.False, nil
}

// isCreditCard reports whether the string is a credit card number, optionally
// of one provider.
func isCreditCard(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isCreditCard")
	if t != nil {
		return jsvalue.Value{}, t
	}
	options := arg(args, 1)
	if options.Kind == jsvalue.Undefined {
		options = jsvalue.ObjectValue(jsvalue.NewObject())
	}
	provider, t2 := destructure(options, "provider")
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	sanitized := reStripDashesSpaces.Replace(units, nil)
	if truthy(provider) {
		if provider.Kind != jsvalue.String {
			return jsvalue.Value{}, notAFunctionText("provider.toLowerCase")
		}
		name := jsvalue.ToString(jsstr.ToLower(provider.Str))
		p, t3 := tablePattern(cardPatterns, name, "cards[provider.toLowerCase(...)]")
		if t3 != nil {
			return jsvalue.Value{}, t3
		}
		if p == nil {
			return jsvalue.Value{}, jsvalue.Errorf("Error", "%s is not a valid credit card provider.", jsvalue.ToString(jsStringOf(provider)))
		}
		if !p.Test(sanitized) {
			return jsvalue.False, nil
		}
	} else {
		matched := false
		for _, name := range cardOrder {
			if cardPatterns[name].Test(sanitized) {
				matched = true
				break
			}
		}
		if !matched {
			return jsvalue.False, nil
		}
	}
	return isLuhnNumberFn([]jsvalue.Value{jsvalue.StringValue(units)})
}

// cardOrder is the order the library builds its list of all card patterns.
var cardOrder = []string{"amex", "dinersclub", "discover", "jcb", "mastercard", "unionpay", "visa"}

var cardPatterns = map[string]*jsregexp.RegExp{
	"amex":       mustRegexp(`^3[47][0-9]{13}$`, ""),
	"dinersclub": mustRegexp(`^3(?:0[0-5]|[68][0-9])[0-9]{11}$`, ""),
	"discover":   mustRegexp(`^6(?:011|5[0-9][0-9])[0-9]{12,15}$`, ""),
	"jcb":        mustRegexp(`^(?:2131|1800|35\d{3})\d{11}$`, ""),
	"mastercard": mustRegexp(`^5[1-5][0-9]{2}|(222[1-9]|22[3-9][0-9]|2[3-6][0-9]{2}|27[01][0-9]|2720)[0-9]{12}$`, ""),
	"unionpay":   mustRegexp(`^(6[27][0-9]{14}|^(81[0-9]{14,17}))$`, ""),
	"visa":       mustRegexp(`^(?:4[0-9]{12})(?:[0-9]{3,6})?$`, ""),
}

// isISIN reports whether the string is a securities identification number.
func isISIN(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isISIN")
	if t != nil {
		return jsvalue.Value{}, t
	}
	if !reIsin.Test(units) {
		return jsvalue.False, nil
	}
	double := true
	sum := 0
	for i := len(units) - 2; i >= 0; i-- {
		c := units[i]
		if c >= 'A' && c <= 'Z' {
			value := int(c) - 55
			lo := value % 10
			hi := value / 10
			for _, digit := range [2]int{lo, hi} {
				if double {
					if digit >= 5 {
						sum += 1 + (digit-5)*2
					} else {
						sum += digit * 2
					}
				} else {
					sum += digit
				}
				double = !double
			}
		} else {
			digit := int(c - '0')
			if double {
				if digit >= 5 {
					sum += 1 + (digit-5)*2
				} else {
					sum += digit * 2
				}
			} else {
				sum += digit
			}
			double = !double
		}
	}
	check := ((sum+9)/10)*10 - sum
	return jsvalue.BoolValue(int(units[len(units)-1]-'0') == check), nil
}

// isISBN reports whether the string is an ISBN of the given version, with the
// library's backwards compatibility for the version as a plain argument.
func isISBNFn(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isISBN")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := arg(args, 1)
	version := ""
	switch o.Kind {
	case jsvalue.PlainObject:
		if v, ok := o.Obj.GetStr("version"); ok && !v.IsNullOrUndefined() {
			version = jsvalue.ToString(jsStringOf(v))
		} else {
			version = jsvalue.ToString(jsStringOf(o))
		}
	default:
		version = jsvalue.ToString(jsStringOf(o))
	}
	if version == "" || version == "null" || version == "undefined" {
		v10, t2 := isISBNFn([]jsvalue.Value{jsvalue.StringValue(units), jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{"version": jsvalue.StringValueStr("10")}))})
		if t2 != nil {
			return jsvalue.Value{}, t2
		}
		if v10.Kind == jsvalue.Boolean && v10.Bool {
			return jsvalue.True, nil
		}
		return isISBNFn([]jsvalue.Value{jsvalue.StringValue(units), jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{"version": jsvalue.StringValueStr("13")}))})
	}
	sanitized := reStripIsbn.Replace(units, nil)
	switch version {
	case "10":
		if !rePossibleIsbn10.Test(sanitized) {
			return jsvalue.False, nil
		}
		checksum := 0
		for i := 0; i < 9; i++ {
			checksum += (i + 1) * int(sanitized[i]-'0')
		}
		if sanitized[9] == 'X' {
			checksum += 10 * 10
		} else {
			checksum += 10 * int(sanitized[9]-'0')
		}
		return jsvalue.BoolValue(checksum%11 == 0), nil
	case "13":
		if !rePossibleIsbn13.Test(sanitized) {
			return jsvalue.False, nil
		}
		factor := [2]int{1, 3}
		checksum := 0
		for i := 0; i < 12; i++ {
			checksum += factor[i%2] * int(sanitized[i]-'0')
		}
		return jsvalue.BoolValue(int(sanitized[12]-'0')-((10-(checksum%10))%10) == 0), nil
	}
	return jsvalue.False, nil
}

// isISSN reports whether the string is an international standard serial
// number.
func isISSNFn(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isISSN")
	if t != nil {
		return jsvalue.Value{}, t
	}
	requireHyphen := false
	caseSensitive := false
	o := arg(args, 1)
	switch {
	case o.Kind == jsvalue.Null:
		return jsvalue.Value{}, readPropertyError(o, "require_hyphen")
	case o.Kind == jsvalue.PlainObject:
		if v, has := o.Obj.GetStr("require_hyphen"); has {
			requireHyphen = truthy(v)
		}
		if v, has := o.Obj.GetStr("case_sensitive"); has {
			caseSensitive = truthy(v)
		}
	}
	var p *jsregexp.RegExp
	switch {
	case requireHyphen && caseSensitive:
		p = mustRegexp(`^\d{4}-\d{3}[\dX]$`, "")
	case requireHyphen:
		p = mustRegexp(`^\d{4}-\d{3}[\dX]$`, "i")
	case caseSensitive:
		p = mustRegexp(`^\d{4}-?\d{3}[\dX]$`, "")
	default:
		p = mustRegexp(`^\d{4}-?\d{3}[\dX]$`, "i")
	}
	if !p.Test(units) {
		return jsvalue.False, nil
	}
	digits := jsstr.ReplaceStr(units, jsvalue.ToUnits("-"), nil)
	digits = jsstr.ToUpper(digits)
	checksum := 0
	for i := 0; i < len(digits); i++ {
		d := int(digits[i] - '0')
		if digits[i] == 'X' {
			d = 10
		}
		checksum += d * (8 - i)
	}
	return jsvalue.BoolValue(checksum%11 == 0), nil
}

// isISRC reports whether the string is a recording code.
func isISRC(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isISRC")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reIsrc.Test(units)), nil
}

// isEAN reports whether the string is an article number with a valid check
// digit.
func isEAN(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isEAN")
	if t != nil {
		return jsvalue.Value{}, t
	}
	if !reValidEan.Test(units) {
		return jsvalue.False, nil
	}
	length := len(units)
	actual := int(units[length-1] - '0')
	checksum := 0
	for i := 0; i < length-1; i++ {
		d := int(units[i] - '0')
		weight := 1
		if length == 8 || length == 14 {
			weight = []int{3, 1}[i%2]
		} else {
			weight = []int{1, 3}[i%2]
		}
		checksum += d * weight
	}
	remainder := 10 - (checksum % 10)
	if remainder >= 10 {
		remainder = 0
	}
	return jsvalue.BoolValue(actual == remainder), nil
}

// isIMEI reports whether the string is an equipment identity.
func isIMEI(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isIMEI")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := arg(args, 1)
	p := reImei
	if o.Kind == jsvalue.PlainObject {
		if v, has := o.Obj.GetStr("allow_hyphens"); has && truthy(v) {
			p = reImeiHyphens
		}
	}
	if !p.Test(units) {
		return jsvalue.False, nil
	}
	str := reStripHyphens.Replace(units, nil)
	sum := 0
	mul := 2
	for i := 0; i < 14; i++ {
		digit := int(jsnum.ParseInt(str[14-i-1:14-i], 10))
		tp := digit * mul
		if tp >= 10 {
			sum += (tp % 10) + 1
		} else {
			sum += tp
		}
		if mul == 1 {
			mul++
		} else {
			mul--
		}
	}
	chk := (10 - (sum % 10)) % 10
	return jsvalue.BoolValue(chk == int(jsnum.ParseInt(str[14:15], 10))), nil
}

var (
	reInt               = mustRegexp(`^(?:[-+]?(?:0|[1-9][0-9]*))$`, "")
	reIntLeadingZeroes  = mustRegexp(`^[-+]?[0-9]+$`, "")
	reNumericNoSymbols  = mustRegexp(`^[0-9]+$`, "")
	reHexadecimal       = mustRegexp(`^(0x|0h)?[0-9A-F]+$`, "i")
	reOctal             = mustRegexp(`^(0o)?[0-7]+$`, "i")
	rePossibleIsbn10    = mustRegexp(`^(?:[0-9]{9}X|[0-9]{10})$`, "")
	rePossibleIsbn13    = mustRegexp(`^[0-9]{13}$`, "")
	reIsin              = mustRegexp(`^[A-Z]{2}[0-9A-Z]{9}[0-9]$`, "")
	reIsrc              = mustRegexp(`^[A-Z]{2}[0-9A-Z]{3}\d{2}\d{5}$`, "")
	reValidEan          = mustRegexp(`^(\d{8}|\d{13}|\d{14})$`, "")
	reStripDashesSpaces = mustRegexp(`[- ]+`, "g")
	reStripIsbn         = mustRegexp(`[\s-]+`, "g")
	reAscii             = mustRegexp(`^[\x00-\x7F]+$`, "")
	reMultibyte         = mustRegexp(`[^\x00-\x7F]`, "")
	reSurrogatePair     = mustRegexp(`[\uD800-\uDBFF][\uDC00-\uDFFF]`, "")
	reFullWidth         = mustRegexp(`[^\u0020-\u007E\uFF61-\uFF9F\uFFA0-\uFFDC\uFFE8-\uFFEE0-9a-zA-Z]`, "")
	reHalfWidth         = mustRegexp(`[\u0020-\u007E\uFF61-\uFF9F\uFFA0-\uFFDC\uFFE8-\uFFEE0-9a-zA-Z]`, "")
	reSpaces            = mustRegexp(` `, "g")
	reStripHyphens      = mustRegexp(`-`, "g")
	reImei              = mustRegexp(`^[0-9]{15}$`, "")
	reImeiHyphens       = mustRegexp(`^\d{2}-\d{6}-\d{6}-\d{1}$`, "")
)
