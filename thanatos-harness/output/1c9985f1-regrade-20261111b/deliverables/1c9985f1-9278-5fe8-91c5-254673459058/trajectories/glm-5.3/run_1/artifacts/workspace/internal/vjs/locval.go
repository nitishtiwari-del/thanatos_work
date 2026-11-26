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

// isMobilePhone reports whether the string is a mobile phone number of one
// locale, of any of a list of locales, or of any locale at all.
func isMobilePhone(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isMobilePhone")
	if t != nil {
		return jsvalue.Value{}, t
	}
	if o := arg(args, 2); truthy(o) {
		if v, has := propOf(o, "strictMode"); has && truthy(v) && !jsstr.StartsWith(units, jsvalue.ToUnits("+")) {
			return jsvalue.False, nil
		}
	}
	locale := arg(args, 1)
	if locale.Kind == jsvalue.Array {
		for _, key := range locale.Arr {
			if p, ok := mobilePhonePatternFor(key); ok && p.Test(units) {
				return jsvalue.True, nil
			}
		}
		return jsvalue.False, nil
	}
	name := jsvalue.ToString(jsStringOf(locale))
	if p, ok := mobilePhonePatternFor(locale); ok {
		return jsvalue.BoolValue(p.Test(units)), nil
	}
	if p, t2 := tablePattern(mobilePhonePatterns, name, "phones[locale]"); t2 != nil {
		return jsvalue.Value{}, t2
	} else if p != nil {
		return jsvalue.BoolValue(p.Test(units)), nil
	}
	if !truthy(locale) || name == "any" {
		for _, key := range mobilePhoneOrder {
			if mobilePhonePatterns[key].Test(units) {
				return jsvalue.True, nil
			}
		}
		return jsvalue.False, nil
	}
	return jsvalue.Value{}, jsvalue.Errorf("Error", "Invalid locale '%s'", name)
}

// mobilePhonePatternFor gives the pattern a locale value names, which the
// language reads as a property key, following the alias chains the library's
// own table builds.
func mobilePhonePatternFor(v jsvalue.Value) (*jsregexp.RegExp, bool) {
	name := jsvalue.ToString(jsStringOf(v))
	for i := 0; i < len(mobilePhoneAlias)+1; i++ {
		if p, ok := mobilePhonePatterns[name]; ok {
			return p, true
		}
		alias, ok := mobilePhoneAlias[name]
		if !ok {
			return nil, false
		}
		name = alias
	}
	return nil, false
}

// isPostalCode reports whether the string is a postal code of the locale.
func isPostalCode(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isPostalCode")
	if t != nil {
		return jsvalue.Value{}, t
	}
	name := jsvalue.ToString(jsStringOf(arg(args, 1)))
	p, t2 := tablePattern(postalCodePatterns, name, "patterns[locale]")
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	if p != nil {
		return jsvalue.BoolValue(p.Test(units)), nil
	}
	if name == "any" {
		for _, key := range postalCodeOrder {
			if postalCodePatterns[key].Test(units) {
				return jsvalue.True, nil
			}
		}
		return jsvalue.False, nil
	}
	return jsvalue.Value{}, jsvalue.Errorf("Error", "Invalid locale '%s'", name)
}

// isIBAN reports whether the string is an international bank account number,
// with the whitelist and blacklist the options give.
func isIBAN(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isIBAN")
	if t != nil {
		return jsvalue.Value{}, t
	}
	o := arg(args, 1)
	if o.Kind == jsvalue.Undefined {
		o = jsvalue.ObjectValue(jsvalue.NewObject())
	}
	stripped := reIBANStrip.Replace(units, nil)
	stripped = jsstr.ToUpper(stripped)
	isoCountryCode := jsvalue.ToString(jsstr.ToUpper(jsstr.Slice(stripped, 0, 2)))
	_, inTable := ibanPatterns[isoCountryCode]

	whitelist, hasWhitelist := ibanList(o, "whitelist")
	if hasWhitelist && truthy(whitelist) {
		if whitelist.Kind != jsvalue.Array {
			return jsvalue.Value{}, notAFunctionText("countryCodeArray.filter")
		}
		for _, code := range whitelist.Arr {
			if _, ok := ibanPatterns[jsvalue.ToString(jsStringOf(code))]; !ok {
				return jsvalue.False, nil
			}
		}
		found := false
		for _, code := range whitelist.Arr {
			if jsvalue.ToString(jsStringOf(code)) == isoCountryCode {
				found = true
			}
		}
		if !found {
			return jsvalue.False, nil
		}
	}
	blacklist, hasBlacklist := ibanList(o, "blacklist")
	if hasBlacklist && truthy(blacklist) {
		if blacklist.Kind != jsvalue.Array {
			return jsvalue.Value{}, notAFunctionText("arr.some")
		}
		for _, code := range blacklist.Arr {
			if jsvalue.ToString(jsStringOf(code)) == isoCountryCode {
				return jsvalue.False, nil
			}
		}
	}
	if !inTable || !ibanPatterns[isoCountryCode].Test(stripped) {
		return jsvalue.False, nil
	}
	return jsvalue.BoolValue(hasValidIbanChecksum(units)), nil
}

// ibanList reads a list option of the IBAN options.
func ibanList(o jsvalue.Value, name string) (jsvalue.Value, bool) {
	if o.Kind != jsvalue.PlainObject {
		return jsvalue.UndefinedValue, false
	}
	return o.Obj.GetStr(name)
}

var reIBANStrip = mustRegexp(`[\s\-]+`, "gi")

// hasValidIbanChecksum checks the number's mod 97 checksum.
func hasValidIbanChecksum(units []uint16) bool {
	stripped := reIbanNonAlnum.Replace(units, nil)
	stripped = jsstr.ToUpper(stripped)
	rearranged := jsstr.Concat(jsstr.Slice(stripped, 4, len(stripped)), jsstr.Slice(stripped, 0, 4))
	replaced := reIbanLetter.ReplaceFunc(rearranged, func(m *jsregexp.ExecResult) []uint16 {
		return jsvalue.ToUnits(itoa(int(rearranged[m.Start]) - 55))
	})
	acc := 0
	for _, chunk := range reIbanDigits.MatchAll(replaced) {
		acc = jsnumMod97(acc, jsvalue.ToString(chunk))
	}
	return acc == 1
}

// jsnumMod97 appends a digit string to a running remainder and takes it mod
// 97, the way the language's whole number arithmetic does.
func jsnumMod97(rem int, digits string) int {
	for i := 0; i < len(digits); i++ {
		rem = (rem*10 + int(digits[i]-'0')) % 97
	}
	return rem
}

// itoa renders an integer in decimal.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [24]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

var (
	reIbanNonAlnum = mustRegexp(`[^A-Z0-9]+`, "gi")
	reIbanLetter   = mustRegexp(`[A-Z]`, "g")
	reIbanDigits   = mustRegexp(`\d{1,7}`, "g")
)

// isPassportNumber reports whether the string is a passport number of the
// country the code names.
func isPassportNumber(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isPassportNumber")
	if t != nil {
		return jsvalue.Value{}, t
	}
	countryCode := arg(args, 1)
	if countryCode.Kind == jsvalue.Undefined || countryCode.Kind == jsvalue.Null {
		return jsvalue.Value{}, readPropertyError(countryCode, "toUpperCase")
	}
	if countryCode.Kind != jsvalue.String {
		return jsvalue.Value{}, notAFunctionText("countryCode.toUpperCase")
	}
	normalized := reAllSpaces.Replace(units, nil)
	normalized = jsstr.ToUpper(normalized)
	key := jsvalue.ToString(jsStringOf(countryCode))
	upper := jsvalue.ToString(jsstr.ToUpper(countryCode.Str))
	if _, ok := passportPatterns[upper]; !ok {
		return jsvalue.False, nil
	}
	p, ok := passportPatterns[key]
	if !ok {
		return jsvalue.Value{}, readPropertyError(jsvalue.UndefinedValue, "test")
	}
	return jsvalue.BoolValue(p.Test(normalized)), nil
}

// notAFunctionText raises the error the runtime raises for a method the
// value does not have.
func notAFunctionText(source string) *jsvalue.Thrown {
	return jsvalue.TypeErrorf("%s is not a function", source)
}

var reAllSpaces = mustRegexp(`\s`, "g")

// isLicensePlate reports whether the string is a license plate of the locale.
func isLicensePlate(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isLicensePlate")
	if t != nil {
		return jsvalue.Value{}, t
	}
	name := jsvalue.ToString(jsStringOf(arg(args, 1)))
	if v, ok, t2 := callTable(licensePlateTable(), name,
		[]jsvalue.Value{jsvalue.StringValue(units)}, "validators[locale]"); ok || t2 != nil {
		if t2 != nil {
			return jsvalue.Value{}, t2
		}
		return v, nil
	}
	if name == "any" {
		for _, key := range licensePlateOrder {
			if licensePlateChecks[key](units) {
				return jsvalue.True, nil
			}
		}
		return jsvalue.False, nil
	}
	return jsvalue.Value{}, jsvalue.Errorf("Error", "Invalid locale '%s'", name)
}

// licensePlateTable builds the library's own license plate table, whose
// validators are functions keyed by the locale they check, as the language
// names them, which the inherited members the table carries can hand back.
func licensePlateTable() jsvalue.Value {
	return jsvalue.ObjectValue(tableKey(licensePlateOrder, func(locale string, args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
		units := []uint16(nil)
		if len(args) > 0 {
			units = args[0].Str
		}
		return jsvalue.BoolValue(licensePlateChecks[locale](units)), nil
	}))
}

// isVAT reports whether the string is a VAT number of the country the code
// names.
func isVAT(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isVAT")
	if t != nil {
		return jsvalue.Value{}, t
	}
	code, t2 := assertString(arg(args, 1), "isVAT")
	if t2 != nil {
		return jsvalue.Value{}, t2
	}
	codeStr := jsvalue.ToString(code)
	if v, ok, t3 := callTable(vatTable(), codeStr,
		[]jsvalue.Value{jsvalue.StringValue(units)}, "vatMatchers[countryCode]"); ok || t3 != nil {
		if t3 != nil {
			return jsvalue.Value{}, t3
		}
		return v, nil
	}
	return jsvalue.Value{}, jsvalue.Errorf("Error", "Invalid country code: '%s'", codeStr)
}

// vatTable builds the library's own VAT matcher table, whose matchers are
// functions keyed by the country code they check, as the language names them,
// which the inherited members the table carries can hand back.
func vatTable() jsvalue.Value {
	return jsvalue.ObjectValue(tableKey(vatOrder, func(country string, args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
		units := []uint16(nil)
		if len(args) > 0 {
			units = args[0].Str
		}
		switch country {
		case "AU":
			return jsvalue.BoolValue(vatAU(units)), nil
		case "CH":
			return jsvalue.BoolValue(vatCH(units)), nil
		case "PT":
			return jsvalue.BoolValue(vatPT(units)), nil
		}
		return jsvalue.BoolValue(vatPatterns[country].Test(units)), nil
	}))
}

var (
	reVatAU       = mustRegexp(`^(AU)?(\d{11})$`, "")
	reVatAUPrefix = mustRegexp(`^AU`, "")
	reVatCHFormat = mustRegexp(`^(CHE[- ]?)?(\d{9}|(\d{3}\.\d{3}\.\d{3})|(\d{3} \d{3} \d{3})) ?(TVA|MWST|IVA)?$`, "")
	reVatCHDigits = mustRegexp(`\d`, "g")
	reVatPT       = mustRegexp(`^(PT)?(\d{9})$`, "")
)

// capture reads a capture group of a match on the input.
func capture(input []uint16, m *jsregexp.ExecResult, group int) []uint16 {
	if m == nil || 2*group+1 >= len(m.Caps) || m.Caps[2*group] < 0 {
		return nil
	}
	return input[m.Caps[2*group]:m.Caps[2*group+1]]
}

// vatAU checks an Australian business number.
func vatAU(units []uint16) bool {
	if !reVatAU.Test(units) {
		return false
	}
	str := reVatAUPrefix.Replace(units, nil)
	abn := jsstr.Concat(jsvalue.ToUnits(itoa(int(str[0]-'0')-1)), jsstr.Slice(str, 1, len(str)))
	weights := [11]int{10, 1, 3, 5, 7, 9, 11, 13, 15, 17, 19}
	total := 0
	for i := 0; i < 11; i++ {
		total += weights[i] * (int(abn[i]) - '0')
	}
	return total != 0 && total%89 == 0
}

// vatCH checks a Swiss VAT number.
func vatCH(units []uint16) bool {
	if !reVatCHFormat.Test(units) {
		return false
	}
	var digits []uint16
	for _, m := range reVatCHDigits.MatchAll(units) {
		digits = append(digits, m...)
	}
	weights := [8]int{5, 4, 3, 2, 7, 6, 5, 4}
	sum := 0
	for i := 0; i < 8; i++ {
		sum += int(digits[i]-'0') * weights[i]
	}
	check := (11 - sum%11) % 11
	return int(digits[8]-'0') == check
}

// vatPT checks a Portuguese VAT number.
func vatPT(units []uint16) bool {
	m := reVatPT.Exec(units)
	if m == nil {
		return false
	}
	tin := capture(units, m, 2)
	total := 0
	for i := 0; i < 8; i++ {
		total += int(tin[i]-'0') * (9 - i)
	}
	checksum := 11 - total%11
	if checksum > 9 {
		return int(tin[8]-'0') == 0
	}
	return checksum == int(tin[8]-'0')
}
