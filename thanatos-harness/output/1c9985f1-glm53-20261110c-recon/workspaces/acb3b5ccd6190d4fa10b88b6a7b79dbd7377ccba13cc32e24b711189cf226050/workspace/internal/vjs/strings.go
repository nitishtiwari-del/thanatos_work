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
	"github.com/validatorjs/validator/internal/jsregexp"
	"github.com/validatorjs/validator/internal/jsstr"
	"github.com/validatorjs/validator/internal/jsvalue"
)

// encodeURIUnits renders the string the way the language's own encodeURI
// does, which the library uses to count the bytes of a string.
func encodeURIUnits(units []uint16) []uint16 {
	unreserved := func(c uint16) bool {
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9':
			return true
		}
		switch c {
		case ';', ',', '/', '?', ':', '@', '&', '=', '+', '$', '-', '_', '.', '!', '~', '*', '\'', '(', ')', '#':
			return true
		}
		return false
	}
	out := make([]uint16, 0, len(units))
	for i := 0; i < len(units); i++ {
		c := units[i]
		if unreserved(c) {
			out = append(out, c)
			continue
		}
		if c >= 0xD800 && c <= 0xDBFF && i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF {
			r := (rune(c-0xD800) << 10) | (rune(units[i+1]) - 0xDC00) + 0x10000
			out = append(out, jsvalue.ToUnits(percentEncode(r))...)
			i++
			continue
		}
		if c >= 0xD800 && c <= 0xDFFF {
			// A lone surrogate stays as it is, as the language's own
			// encodeURI leaves it.
			out = append(out, c)
			continue
		}
		out = append(out, jsvalue.ToUnits(percentEncode(rune(c)))...)
	}
	return out
}

// percentEncode renders one code point in the percent escaped UTF-8 form.
func percentEncode(r rune) string {
	b := []byte(string(r))
	out := make([]byte, 0, len(b)*3)
	for _, x := range b {
		const hex = "0123456789ABCDEF"
		out = append(out, '%', hex[x>>4], hex[x&15])
	}
	return string(out)
}

// isByteLength reports whether the string's byte length lies in the range the
// options give.
func isByteLength(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isByteLength")
	if t != nil {
		return jsvalue.Value{}, t
	}
	options := arg(args, 1)
	var min, max jsvalue.Value
	if options.Kind == jsvalue.PlainObject || options.Kind == jsvalue.Array || options.Kind == jsvalue.Null {
		if options.Kind == jsvalue.Null {
			return jsvalue.Value{}, readPropertyError(options, "min")
		}
		min = opt(options.Obj, "min")
		if min.IsNullOrUndefined() {
			min = jsvalue.NumberValue(0)
		}
		max = opt(options.Obj, "max")
	} else {
		min = arg(args, 1)
		max = arg(args, 2)
	}
	lenV := jsvalue.NumberValue(float64(byteLength(units)))
	if !jsCompare(lenV, min, ">=") {
		return jsvalue.False, nil
	}
	if max.Kind != jsvalue.Undefined && !jsCompare(lenV, max, "<=") {
		return jsvalue.False, nil
	}
	return jsvalue.True, nil
}

// byteLength counts the bytes of the string the way the library does, by
// counting the escapes of its own encodeURI.
func byteLength(units []uint16) int {
	encoded := encodeURIUnits(units)
	parts := reByteSplit.Split(encoded, -1)
	return len(parts) - 1
}

var reByteSplit = mustRegexp(`%..|.`, "")

// isLength reports whether the string's length lies in the range the options
// give, counting presentation sequences and surrogate pairs as one.
func isLength(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isLength")
	if t != nil {
		return jsvalue.Value{}, t
	}
	options := arg(args, 1)
	var min, max jsvalue.Value
	if options.Kind == jsvalue.PlainObject || options.Kind == jsvalue.Array || options.Kind == jsvalue.Null {
		if options.Kind == jsvalue.Null {
			return jsvalue.Value{}, readPropertyError(options, "min")
		}
		min = opt(options.Obj, "min")
		if !truthy(min) {
			min = jsvalue.NumberValue(0)
		}
		max = opt(options.Obj, "max")
	} else {
		min = arg(args, 1)
		if !truthy(min) {
			min = jsvalue.NumberValue(0)
		}
		max = arg(args, 2)
	}
	presentation := rePresentationSeq.MatchAll(units)
	surrogates := reSurrogateSeq.MatchAll(units)
	l := float64(len(units) - len(presentation) - len(surrogates))
	lenV := jsvalue.NumberValue(l)
	inside := jsCompare(lenV, min, ">=") && (max.Kind == jsvalue.Undefined || jsCompare(lenV, max, "<="))
	if !inside {
		return jsvalue.False, nil
	}
	if options.Kind == jsvalue.PlainObject || options.Kind == jsvalue.Array {
		var discrete jsvalue.Value
		if options.Kind == jsvalue.PlainObject {
			discrete = opt(options.Obj, "discreteLengths")
		}
		if discrete.Kind == jsvalue.Array {
			for _, d := range discrete.Arr {
				if d.Kind == jsvalue.Number && d.Num == l {
					return jsvalue.True, nil
				}
				if strictEquals(d, jsvalue.NumberValue(l)) {
					return jsvalue.True, nil
				}
			}
			return jsvalue.False, nil
		}
	}
	return jsvalue.True, nil
}

var (
	rePresentationSeq = mustRegexp(`[^\uFE0F\uFE0E][\uFE0F\uFE0E]`, "g")
	reSurrogateSeq    = mustRegexp(`[\uD800-\uDBFF][\uDC00-\uDFFF]`, "g")
)

// isCurrency reports whether the string is a currency amount in the form the
// options give.
func isCurrency(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isCurrency")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := merge(arg(args, 1), currencyDefaults)
	requireSymbol := truthy(opt(o, "require_symbol"))
	digitsV := opt(o, "digits_after_decimal")
	if digitsV.Kind != jsvalue.Array {
		return jsvalue.Value{}, notAFunctionText("options.digits_after_decimal.forEach")
	}
	first := jsvalue.UndefinedValue
	if len(digitsV.Arr) > 0 {
		first = digitsV.Arr[0]
	}
	decimalDigits := "\\d{" + jsvalue.ToString(jsStringOf(first)) + "}"
	for i, digit := range digitsV.Arr {
		if i == 0 {
			continue
		}
		decimalDigits += "|\\d{" + jsvalue.ToString(jsStringOf(digit)) + "}"
	}
	symbol := "(" + jsvalue.ToString(escapeSymbol(opt(o, "symbol"))) + ")"
	if !requireSymbol {
		symbol = symbol + "?"
	}
	negative := "-?"
	wholeWithoutSep := "[1-9]\\d*"
	thousandsSep := jsvalue.ToString(jsStringOf(opt(o, "thousands_separator")))
	wholeWithSep := "[1-9]\\d{0,2}(\\" + thousandsSep + "\\d{3})*"
	validWhole := "(0|" + wholeWithoutSep + "|" + wholeWithSep + ")?"
	decimalSep := jsvalue.ToString(jsStringOf(opt(o, "decimal_separator")))
	requireDecimal := truthy(opt(o, "require_decimal"))
	allowDecimal := truthy(opt(o, "allow_decimal"))
	decimalAmount := "(\\" + decimalSep + "(" + decimalDigits + "))"
	if !requireDecimal {
		decimalAmount = decimalAmount + "?"
	}
	pattern := validWhole
	if allowDecimal || requireDecimal {
		pattern += decimalAmount
	}
	allowNegatives := truthy(opt(o, "allow_negatives"))
	parensForNegatives := truthy(opt(o, "parens_for_negatives"))
	negativeSignAfterDigits := truthy(opt(o, "negative_sign_after_digits"))
	negativeSignBeforeDigits := truthy(opt(o, "negative_sign_before_digits"))
	if allowNegatives && !parensForNegatives {
		if negativeSignAfterDigits {
			pattern += negative
		} else if negativeSignBeforeDigits {
			pattern = negative + pattern
		}
	}
	if truthy(opt(o, "allow_negative_sign_placeholder")) {
		pattern = "( (?!\\-))?" + pattern
	} else if truthy(opt(o, "allow_space_after_symbol")) {
		pattern = " ?" + pattern
	} else if truthy(opt(o, "allow_space_after_digits")) {
		pattern += "( (?!$))?"
	}
	if truthy(opt(o, "symbol_after_digits")) {
		pattern += symbol
	} else {
		pattern = symbol + pattern
	}
	if allowNegatives {
		if parensForNegatives {
			pattern = "(\\(" + pattern + "\\)|" + pattern + ")"
		} else if !negativeSignBeforeDigits && !negativeSignAfterDigits {
			pattern = negative + pattern
		}
	}
	src := "^(?!-? )(?=.*\\d)" + pattern + "$"
	p, err := jsregexp.New(jsvalue.ToUnits(src), "")
	if err != nil {
		return jsvalue.Value{}, thrownFromRegexpError(err)
	}
	return jsvalue.BoolValue(p.Test(units)), nil
}

// escapeSymbol escapes the first character of the symbol that has a meaning
// in a pattern, the way the library's own replace does.
func escapeSymbol(v jsvalue.Value) []uint16 {
	s := jsStringOf(v)
	re := mustRegexp(`\W`, "")
	return re.ReplaceFunc(s, func(m *jsregexp.ExecResult) []uint16 {
		return jsstr.Concat([]uint16{'\\'}, s[m.Start:m.End])
	})
}

var currencyDefaults = map[string]jsvalue.Value{
	"symbol":                          jsvalue.StringValueStr("$"),
	"require_symbol":                  jsvalue.False,
	"allow_space_after_symbol":        jsvalue.False,
	"symbol_after_digits":             jsvalue.False,
	"allow_negatives":                 jsvalue.True,
	"parens_for_negatives":            jsvalue.False,
	"negative_sign_before_digits":     jsvalue.False,
	"negative_sign_after_digits":      jsvalue.False,
	"allow_negative_sign_placeholder": jsvalue.False,
	"thousands_separator":             jsvalue.StringValueStr(","),
	"decimal_separator":               jsvalue.StringValueStr("."),
	"allow_decimal":                   jsvalue.True,
	"require_decimal":                 jsvalue.False,
	"digits_after_decimal":            jsvalue.ArrayValue([]jsvalue.Value{jsvalue.NumberValue(2)}),
	"allow_space_after_digits":        jsvalue.False,
}

// isStrongPassword reports whether the string is a strong password, or its
// score when the options ask for one.
func isStrongPassword(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isStrongPassword")
	if t != nil {
		return jsvalue.Value{}, t
	}
	analysis := analyzePassword(units)
	o := merge(optionsOrObject(arg(args, 1)), strongPasswordDefaults)
	if truthy(opt(o, "returnScore")) {
		return jsvalue.NumberValue(scorePassword(analysis, o)), nil
	}
	counts := []struct {
		name  string
		count int
	}{
		{"minLength", analysis.length},
		{"minLowercase", analysis.lowercaseCount},
		{"minUppercase", analysis.uppercaseCount},
		{"minNumbers", analysis.numberCount},
		{"minSymbols", analysis.symbolCount},
	}
	for _, bound := range counts {
		v := jsvalue.NumberValue(float64(bound.count))
		if !jsCompare(v, opt(o, bound.name), ">=") {
			return jsvalue.False, nil
		}
	}
	return jsvalue.True, nil
}

// passwordAnalysis holds what the library learns about a password.
type passwordAnalysis struct {
	length         int
	uniqueChars    int
	uppercaseCount int
	lowercaseCount int
	numberCount    int
	symbolCount    int
}

// analyzePassword counts the characters of the password, as the library does.
func analyzePassword(units []uint16) passwordAnalysis {
	counts := map[string]int{}
	var order []string
	for _, cp := range jsstr.ToRunes(units) {
		key := string(cp)
		if _, ok := counts[key]; !ok {
			order = append(order, key)
		}
		counts[key]++
	}
	a := passwordAnalysis{length: len(units), uniqueChars: len(order)}
	for _, key := range order {
		k := jsvalue.ToUnits(key)
		switch {
		case reUpperChar.Test(k):
			a.uppercaseCount += counts[key]
		case reLowerChar.Test(k):
			a.lowercaseCount += counts[key]
		case reNumberChar.Test(k):
			a.numberCount += counts[key]
		case reSymbolChar.Test(k):
			a.symbolCount += counts[key]
		}
	}
	return a
}

var (
	reUpperChar  = mustRegexp(`^[A-Z]$`, "")
	reLowerChar  = mustRegexp(`^[a-z]$`, "")
	reNumberChar = mustRegexp(`^[0-9]$`, "")
	reSymbolChar = mustRegexp(`^[-#!$@£%^&*()_+|~=`+"`"+`{}\[\]:";'<>?,.\/\\ ]$`, "")
)

// scorePassword scores the password with the library's own arithmetic.
func scorePassword(a passwordAnalysis, o *jsvalue.Object) float64 {
	points := float64(a.uniqueChars) * toNum(opt(o, "pointsPerUnique"))
	points += float64(a.length-a.uniqueChars) * toNum(opt(o, "pointsPerRepeat"))
	if a.lowercaseCount > 0 {
		points += toNum(opt(o, "pointsForContainingLower"))
	}
	if a.uppercaseCount > 0 {
		points += toNum(opt(o, "pointsForContainingUpper"))
	}
	if a.numberCount > 0 {
		points += toNum(opt(o, "pointsForContainingNumber"))
	}
	if a.symbolCount > 0 {
		points += toNum(opt(o, "pointsForContainingSymbol"))
	}
	return points
}

// toNum reads a number option, taking the not-a-number value for anything
// else, as the library's own arithmetic does.
func toNum(v jsvalue.Value) float64 {
	n, ok := toComparisonNumber(v)
	if !ok {
		return nan64()
	}
	return n
}

var strongPasswordDefaults = map[string]jsvalue.Value{
	"minLength":                 jsvalue.NumberValue(8),
	"minLowercase":              jsvalue.NumberValue(1),
	"minUppercase":              jsvalue.NumberValue(1),
	"minNumbers":                jsvalue.NumberValue(1),
	"minSymbols":                jsvalue.NumberValue(1),
	"returnScore":               jsvalue.False,
	"pointsPerUnique":           jsvalue.NumberValue(1),
	"pointsPerRepeat":           jsvalue.NumberValue(0.5),
	"pointsForContainingLower":  jsvalue.NumberValue(10),
	"pointsForContainingUpper":  jsvalue.NumberValue(10),
	"pointsForContainingNumber": jsvalue.NumberValue(10),
	"pointsForContainingSymbol": jsvalue.NumberValue(10),
}

// isEmpty reports whether the string is empty, ignoring whitespace when the
// options ask.
func isEmpty(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isEmpty")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := merge(arg(args, 1), map[string]jsvalue.Value{"ignore_whitespace": jsvalue.False})
	n := len(units)
	if truthy(opt(o, "ignore_whitespace")) {
		n = len(jsstr.Trim(units))
	}
	return jsvalue.BoolValue(n == 0), nil
}

// isSlug reports whether the string is a slug.
func isSlug(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isSlug")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reSlug.Test(units)), nil
}

var reSlug = mustRegexp(`^[a-z0-9](?!.*[-_]{2,})(?:[a-z0-9_-]*[a-z0-9])?$`, "")

// isLocale reports whether the string is a language tag.
func isLocale(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isLocale")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reLanguageTag.Test(units)), nil
}

var reLanguageTag = mustRegexp(`(^(x(-[A-Za-z0-9]{1,8})+)$)|(^(?:(en-GB-oed)|(i-ami)|(i-bnn)|(i-default)|(i-enochian)|(i-hak)|(i-klingon)|(i-lux)|(i-mingo)|(i-navajo)|(i-pwn)|(i-tao)|(i-tay)|(i-tsu)|(sgn-BE-FR)|(sgn-BE-NL)|(sgn-CH-DE)|(art-lojban)|(cel-gaulish)|(no-bok)|(no-nyn)|(zh-guoyu)|(zh-hakka)|(zh-min)|(zh-min-nan)|(zh-xiang))$)|(^(?:(([a-zA-Z]{2,3}(-([A-Za-z]{3}(-[A-Za-z]{3}){0,2}))?)|([a-zA-Z]{5,8}))((-|_)([A-Za-z]{4}))?((-|_)([A-Za-z]{2}|\d{3}))?((-|_)([A-Za-z0-9]{5,8}|(\d[A-Z-a-z0-9]{3})))*((-|_)(\d|[A-W]|[Y-Z]|[a-w]|[y-z])(-[A-Za-z0-9]{2,8})+)*((-|_)(x(-[A-Za-z0-9]{1,8})+))?)$)`, "")

// isSemVer reports whether the string is a semantic version.
func isSemVer(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isSemVer")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reSemVer.Test(units)), nil
}

var reSemVer = mustRegexp(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-z-][0-9a-z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-z-][0-9a-z-]*))*))?(?:\+([0-9a-z-]+(?:\.[0-9a-z-]+)*))?$`, "i")

// isUUID reports whether the string is a universally unique identifier of the
// version.
func isUUID(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isUUID")
	if t != nil {
		return jsvalue.Value{}, t
	}
	version := arg(args, 1)
	if version.Kind == jsvalue.Undefined || version.Kind == jsvalue.Null {
		version = jsvalue.StringValueStr("all")
	}
	name := jsvalue.ToString(jsStringOf(version))
	p, t2 := tablePattern(uuidPatterns, name, "uuid[version]")
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	if p == nil {
		return jsvalue.False, nil
	}
	return jsvalue.BoolValue(p.Test(units)), nil
}

var uuidPatterns = map[string]*jsregexp.RegExp{
	"1":     mustRegexp(`^[0-9A-F]{8}-[0-9A-F]{4}-1[0-9A-F]{3}-[89AB][0-9A-F]{3}-[0-9A-F]{12}$`, "i"),
	"2":     mustRegexp(`^[0-9A-F]{8}-[0-9A-F]{4}-2[0-9A-F]{3}-[89AB][0-9A-F]{3}-[0-9A-F]{12}$`, "i"),
	"3":     mustRegexp(`^[0-9A-F]{8}-[0-9A-F]{4}-3[0-9A-F]{3}-[89AB][0-9A-F]{3}-[0-9A-F]{12}$`, "i"),
	"4":     mustRegexp(`^[0-9A-F]{8}-[0-9A-F]{4}-4[0-9A-F]{3}-[89AB][0-9A-F]{3}-[0-9A-F]{12}$`, "i"),
	"5":     mustRegexp(`^[0-9A-F]{8}-[0-9A-F]{4}-5[0-9A-F]{3}-[89AB][0-9A-F]{3}-[0-9A-F]{12}$`, "i"),
	"6":     mustRegexp(`^[0-9A-F]{8}-[0-9A-F]{4}-6[0-9A-F]{3}-[89AB][0-9A-F]{3}-[0-9A-F]{12}$`, "i"),
	"7":     mustRegexp(`^[0-9A-F]{8}-[0-9A-F]{4}-7[0-9A-F]{3}-[89AB][0-9A-F]{3}-[0-9A-F]{12}$`, "i"),
	"8":     mustRegexp(`^[0-9A-F]{8}-[0-9A-F]{4}-8[0-9A-F]{3}-[89AB][0-9A-F]{3}-[0-9A-F]{12}$`, "i"),
	"nil":   mustRegexp(`^00000000-0000-0000-0000-000000000000$`, "i"),
	"max":   mustRegexp(`^ffffffff-ffff-ffff-ffff-ffffffffffff$`, "i"),
	"loose": mustRegexp(`^[0-9A-F]{8}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{12}$`, "i"),
	"all":   mustRegexp(`^(?:[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}|00000000-0000-0000-0000-000000000000|ffffffff-ffff-ffff-ffff-ffffffffffff)$`, "i"),
}

// isULID reports whether the string is a lexicographically sortable
// identifier.
func isULID(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isULID")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reULID.Test(units)), nil
}

var reULID = mustRegexp(`^[0-7][0-9A-HJKMNP-TV-Z]{25}$`, "i")

// isJWT reports whether the string is a JSON web token.
func isJWT(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isJWT")
	if t != nil {
		return jsvalue.Value{}, t
	}
	dotSplit := jsstr.SplitStr(units, jsvalue.ToUnits("."), 0)
	if len(dotSplit) != 3 {
		return jsvalue.False, nil
	}
	for _, part := range dotSplit {
		v, t2 := isBase64([]jsvalue.Value{jsvalue.StringValue(part), jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{"urlSafe": jsvalue.True}))})
		if t2 != nil {
			return jsvalue.Value{}, t2
		}
		if v.Kind != jsvalue.Boolean || !v.Bool {
			return jsvalue.False, nil
		}
	}
	return jsvalue.True, nil
}

// isHash reports whether the string is a hash of the algorithm.
func isHash(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isHash")
	if t != nil {
		return jsvalue.Value{}, t
	}
	name := jsvalue.ToString(jsStringOf(arg(args, 1)))
	length := hashLengths[name]
	src := "^[a-fA-F0-9]{" + length + "}$"
	p, err := jsregexp.New(jsvalue.ToUnits(src), "")
	if err != nil {
		return jsvalue.Value{}, thrownFromRegexpError(err)
	}
	return jsvalue.BoolValue(p.Test(units)), nil
}

var hashLengths = map[string]string{
	"md5": "32", "md4": "32", "sha1": "40", "sha256": "64", "sha384": "96",
	"sha512": "128", "ripemd128": "32", "ripemd160": "40", "tiger128": "32",
	"tiger160": "40", "tiger192": "48", "crc32": "8", "crc32b": "8",
}

// isMD5 reports whether the string is a hex encoded MD5 digest.
func isMD5(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isMD5")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reMD5.Test(units)), nil
}

var reMD5 = mustRegexp(`^[a-f0-9]{32}$`, "")

// isHexColor reports whether the string is a hexadecimal colour.
func isHexColor(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isHexColor")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := merge(arg(args, 1), map[string]jsvalue.Value{"require_hashtag": jsvalue.False})
	p := reHexColor
	if truthy(opt(o, "require_hashtag")) {
		p = reHexColorPrefix
	}
	return jsvalue.BoolValue(p.Test(units)), nil
}

var (
	reHexColor       = mustRegexp(`^#?([0-9A-F]{3}|[0-9A-F]{4}|[0-9A-F]{6}|[0-9A-F]{8})$`, "i")
	reHexColorPrefix = mustRegexp(`^#([0-9A-F]{3}|[0-9A-F]{4}|[0-9A-F]{6}|[0-9A-F]{8})$`, "i")
)

// isRgbColor reports whether the string is an RGB or RGBA colour.
func isRgbColor(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isRgbColor")
	if t != nil {
		return jsvalue.Value{}, t
	}
	allowSpaces := false
	includePercentValues := true
	options := arg(args, 1)
	if options.Kind != jsvalue.PlainObject && options.Kind != jsvalue.Array && options.Kind != jsvalue.Null {
		if len(args) >= 2 {
			includePercentValues = truthy(options)
		}
	} else if options.Kind == jsvalue.Null {
		return jsvalue.Value{}, readPropertyError(options, "allowSpaces")
	} else {
		if v := opt(options.Obj, "allowSpaces"); v.Kind != jsvalue.Undefined {
			allowSpaces = truthy(v)
		}
		if v := opt(options.Obj, "includePercentValues"); v.Kind != jsvalue.Undefined {
			includePercentValues = truthy(v)
		}
	}
	if allowSpaces {
		if !reStartsWithRgb.Test(units) {
			return jsvalue.False, nil
		}
		units = reSpacesGlobal.Replace(units, nil)
	}
	if !includePercentValues {
		return jsvalue.BoolValue(reRgbColor.Test(units) || reRgbaColor.Test(units)), nil
	}
	return jsvalue.BoolValue(reRgbColor.Test(units) || reRgbaColor.Test(units) ||
		reRgbColorPercent.Test(units) || reRgbaColorPercent.Test(units)), nil
}

var (
	reRgbColor         = mustRegexp(`^rgb\((([0-9]|[1-9][0-9]|1[0-9][0-9]|2[0-4][0-9]|25[0-5]),){2}([0-9]|[1-9][0-9]|1[0-9][0-9]|2[0-4][0-9]|25[0-5])\)$`, "")
	reRgbaColor        = mustRegexp(`^rgba\((([0-9]|[1-9][0-9]|1[0-9][0-9]|2[0-4][0-9]|25[0-5]),){3}(0?\.\d\d?|1(\.0)?|0(\.0)?)\)$`, "")
	reRgbColorPercent  = mustRegexp(`^rgb\((([0-9]%|[1-9][0-9]%|100%),){2}([0-9]%|[1-9][0-9]%|100%)\)$`, "")
	reRgbaColorPercent = mustRegexp(`^rgba\((([0-9]%|[1-9][0-9]%|100%),){3}(0?\.\d\d?|1(\.0)?|0(\.0)?)\)$`, "")
	reStartsWithRgb    = mustRegexp(`^rgba?`, "")
	reSpacesGlobal     = mustRegexp(`\s`, "g")
)

// isHSL reports whether the string is a hue, saturation and lightness colour.
func isHSL(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isHSL")
	if t != nil {
		return jsvalue.Value{}, t
	}
	stripped := reMultiSpace.Replace(units, jsvalue.ToUnits(" "))
	stripped = reHslPadding.ReplaceFunc(stripped, func(m *jsregexp.ExecResult) []uint16 {
		return capture(stripped, m, 1)
	})
	if jsstr.IndexOf(stripped, jsvalue.ToUnits(","), 0) != -1 {
		return jsvalue.BoolValue(reHslComma.Test(stripped)), nil
	}
	return jsvalue.BoolValue(reHslSpace.Test(stripped)), nil
}

var (
	reMultiSpace = mustRegexp(`\s+`, "g")
	reHslPadding = mustRegexp(`\s?(hsla?\(|\)|,)\s?`, "ig")
	reHslComma   = mustRegexp(`^hsla?\(((\+|\-)?([0-9]+(\.[0-9]+)?(e(\+|\-)?[0-9]+)?|\.[0-9]+(e(\+|\-)?[0-9]+)?))(deg|grad|rad|turn)?(,(\+|\-)?([0-9]+(\.[0-9]+)?(e(\+|\-)?[0-9]+)?|\.[0-9]+(e(\+|\-)?[0-9]+)?)%){2}(,((\+|\-)?([0-9]+(\.[0-9]+)?(e(\+|\-)?[0-9]+)?|\.[0-9]+(e(\+|\-)?[0-9]+)?)%?))?\)$`, "i")
	reHslSpace   = mustRegexp(`^hsla?\(((\+|\-)?([0-9]+(\.[0-9]+)?(e(\+|\-)?[0-9]+)?|\.[0-9]+(e(\+|\-)?[0-9]+)?))(deg|grad|rad|turn)?(\s(\+|\-)?([0-9]+(\.[0-9]+)?(e(\+|\-)?[0-9]+)?|\.[0-9]+(e(\+|\-)?[0-9]+)?)%){2}\s?(\/\s((\+|\-)?([0-9]+(\.[0-9]+)?(e(\+|\-)?[0-9]+)?|\.[0-9]+(e(\+|\-)?[0-9]+)?)%?)\s?)?\)$`, "i")
)

// isBtcAddress reports whether the string is a bitcoin address.
func isBtcAddress(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isBtcAddress")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reBtcBech32.Test(units) || reBtcBase58.Test(units)), nil
}

var (
	reBtcBech32 = mustRegexp(`^(bc1|tb1|bc1p|tb1p)[ac-hj-np-z02-9]{39,58}$`, "")
	reBtcBase58 = mustRegexp(`^(1|2|3|m)[A-HJ-NP-Za-km-z1-9]{25,39}$`, "")
)

// isEthereumAddress reports whether the string is an ethereum address.
func isEthereumAddress(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isEthereumAddress")
	if t != nil {
		return jsvalue.Value{}, t
	}
	return jsvalue.BoolValue(reEthereumAddress.Test(units)), nil
}

var reEthereumAddress = mustRegexp(`^(0x)[0-9a-f]{40}$`, "i")

// isMagnetURI reports whether the string is a magnet link.
func isMagnetURI(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isMagnetURI")
	if t != nil {
		return jsvalue.Value{}, t
	}
	if jsstr.IndexOf(units, jsvalue.ToUnits("magnet:?"), 0) != 0 {
		return jsvalue.False, nil
	}
	return jsvalue.BoolValue(reMagnetURIComponent.Test(units)), nil
}

var reMagnetURIComponent = mustRegexp(`(?:^magnet:\?|[^?&]&)xt(?:\.1)?=urn:(?:(?:aich|bitprint|btih|ed2k|ed2khash|kzhash|md5|sha1|tree:tiger):[a-z0-9]{32}(?:[a-z0-9]{8})?|btmh:1220[a-z0-9]{64})(?:$|&)`, "i")

// isMailtoURI reports whether the string is a mailto link.
func isMailtoURI(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isMailtoURI")
	if t != nil {
		return jsvalue.Value{}, t
	}
	if jsstr.IndexOf(units, jsvalue.ToUnits("mailto:"), 0) != 0 {
		return jsvalue.False, nil
	}
	rest := reMailtoFirst.Replace(units, nil)
	split := jsstr.SplitStr(rest, jsvalue.ToUnits("?"), 0)
	to := split[0]
	queryString := []uint16{}
	if len(split) > 1 {
		queryString = split[1]
	}
	if len(to) == 0 && len(queryString) == 0 {
		return jsvalue.True, nil
	}
	query, failed := parseMailtoQuery(queryString)
	if failed {
		return jsvalue.False, nil
	}
	joined := jsstr.Concat(jsstr.Concat(jsstr.Concat(to, jsvalue.ToUnits(",")),
		jsstr.Concat(query["cc"], jsvalue.ToUnits(","))), query["bcc"])
	emailList := jsstr.SplitStr(joined, jsvalue.ToUnits(","), 0)
	for _, email := range emailList {
		trimmedV, t2 := trimFn([]jsvalue.Value{jsvalue.StringValue(email), jsvalue.StringValueStr(" ")})
		if t2 != nil {
			return jsvalue.Value{}, t2
		}
		if trimmedV.Kind == jsvalue.String && len(trimmedV.Str) > 0 {
			v, t3 := isEmail([]jsvalue.Value{trimmedV, arg(args, 1)})
			if t3 != nil {
				return jsvalue.Value{}, t3
			}
			if v.Kind != jsvalue.Boolean || !v.Bool {
				return jsvalue.False, nil
			}
		}
	}
	return jsvalue.True, nil
}

var reMailtoFirst = mustRegexp(`mailto:`, "")

// parseMailtoQuery reads the query of a mailto link the way the library
// does, reporting whether it failed.
func parseMailtoQuery(queryString []uint16) (map[string][]uint16, bool) {
	allowed := map[string]bool{"subject": true, "body": true, "cc": true, "bcc": true}
	query := map[string][]uint16{"cc": nil, "bcc": nil}
	params := jsstr.SplitStr(queryString, jsvalue.ToUnits("&"), 0)
	if len(params) > 4 {
		return nil, true
	}
	for _, q := range params {
		kv := jsstr.SplitStr(q, jsvalue.ToUnits("="), 0)
		key := jsvalue.ToString(kv[0])
		var value []uint16
		hasValue := false
		if len(kv) > 1 {
			value = kv[1]
			hasValue = true
		}
		if len(key) > 0 && !allowed[key] {
			return nil, true
		}
		if hasValue && len(value) > 0 && (key == "cc" || key == "bcc") {
			query[key] = value
		}
		if len(key) > 0 {
			delete(allowed, key)
		}
	}
	return query, false
}

// isISO6391 reports whether the string is an ISO 639-1 language code.
func isISO6391(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isISO6391")
	if t != nil {
		return jsvalue.Value{}, t
	}
	_, ok := iso6391Set[jsvalue.ToString(units)]
	return jsvalue.BoolValue(ok), nil
}

// isISO15924 reports whether the string is an ISO 15924 script code.
func isISO15924(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isISO15924")
	if t != nil {
		return jsvalue.Value{}, t
	}
	_, ok := iso15924Set[jsvalue.ToString(units)]
	return jsvalue.BoolValue(ok), nil
}

// isISO31661Alpha2 reports whether the string is an ISO 3166-1 alpha-2 code.
func isISO31661Alpha2(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isISO31661Alpha2")
	if t != nil {
		return jsvalue.Value{}, t
	}
	codes, t2 := userAssignedCodes(arg(args, 1), "userAssignedCodes", reAlpha2Code)
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	upper := jsvalue.ToString(jsstr.ToUpper(units))
	for _, code := range codes {
		if code == upper {
			return jsvalue.True, nil
		}
	}
	_, ok := iso31661Alpha2Set[upper]
	return jsvalue.BoolValue(ok), nil
}

// isISO31661Alpha3 reports whether the string is an ISO 3166-1 alpha-3 code.
func isISO31661Alpha3(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isISO31661Alpha3")
	if t != nil {
		return jsvalue.Value{}, t
	}
	codes, t2 := userAssignedCodes(arg(args, 1), "userAssignedCodes", reAlpha3Code)
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	upper := jsvalue.ToString(jsstr.ToUpper(units))
	for _, code := range codes {
		if code == upper {
			return jsvalue.True, nil
		}
	}
	_, ok := iso31661Alpha3Set[upper]
	return jsvalue.BoolValue(ok), nil
}

// userAssignedCodes collects the codes of the caller's own that the library
// reduces over, which it keeps only where the code pattern matches, uppercased.
// A value the options carry that is not a list has no reduce method of its
// own, which the library's own call raises an error for.
func userAssignedCodes(options jsvalue.Value, name string, pattern *jsregexp.RegExp) ([]string, *jsvalue.Thrown) {
	if options.Kind == jsvalue.Undefined {
		options = jsvalue.ObjectValue(jsvalue.NewObject())
	}
	v, t := destructure(options, name)
	if t != nil {
		return nil, t
	}
	if !truthy(v) {
		return nil, nil
	}
	if v.Kind != jsvalue.Array {
		return nil, jsvalue.TypeErrorf("(userAssignedCodes || []).reduce is not a function")
	}
	var out []string
	for _, code := range v.Arr {
		if pattern.Test(jsStringOf(code)) {
			out = append(out, jsvalue.ToString(jsstr.ToUpper(jsStringOf(code))))
		}
	}
	return out, nil
}

// notAFunctionReduce raises the error the library's own reduce raises for a
// value that is not an array.
func notAFunctionReduce() *jsvalue.Thrown {
	return jsvalue.TypeErrorf("(userAssignedCodes || []).reduce is not a function")
}

var (
	reAlpha2Code = mustRegexp(`^[a-zA-Z]{2}$`, "")
	reAlpha3Code = mustRegexp(`^[a-zA-Z]{3}$`, "")
)

// isISO31661Numeric reports whether the string is an ISO 3166-1 numeric code.
func isISO31661Numeric(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isISO31661Numeric")
	if t != nil {
		return jsvalue.Value{}, t
	}
	_, ok := iso31661NumericSet[jsvalue.ToString(units)]
	return jsvalue.BoolValue(ok), nil
}

// isISO4217 reports whether the string is an ISO 4217 currency code.
func isISO4217(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isISO4217")
	if t != nil {
		return jsvalue.Value{}, t
	}
	_, ok := iso4217Set[jsvalue.ToString(jsstr.ToUpper(units))]
	return jsvalue.BoolValue(ok), nil
}
