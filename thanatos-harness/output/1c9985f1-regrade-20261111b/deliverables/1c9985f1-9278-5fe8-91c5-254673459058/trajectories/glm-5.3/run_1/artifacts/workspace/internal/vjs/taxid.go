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

	"github.com/validatorjs/validator/internal/jsdate"
	"github.com/validatorjs/validator/internal/jsnum"
	"github.com/validatorjs/validator/internal/jsregexp"
	"github.com/validatorjs/validator/internal/jsstr"
	"github.com/validatorjs/validator/internal/jsvalue"
)

// isTaxID reports whether the string is a tax identification number of the
// locale, raising the library's error for a locale it does not know.
func isTaxID(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isTaxID")
	if t != nil {
		return jsvalue.Value{}, t
	}
	localeV := arg(args, 1)
	if localeV.Kind == jsvalue.Undefined {
		localeV = jsvalue.StringValueStr("en-US")
	}
	name := jsvalue.ToString(jsStringOf(localeV))
	format, ok := taxIDFormats[name]
	if !ok {
		if alias, aliased := taxIDFormatAlias[name]; aliased {
			format, ok = taxIDFormats[alias]
		}
	}
	if !ok {
		if t2 := inheritedTablePattern(name, "taxIdFormat[locale]"); t2 != nil {
			return jsvalue.Value{}, t2
		}
		return jsvalue.Value{}, jsvalue.Errorf("Error", "Invalid locale '%s'", name)
	}
	strcopy := units
	if sanitize, has := taxIDSanitize[name]; has {
		strcopy = sanitize.Replace(units, nil)
	}
	if !format.Test(strcopy) {
		return jsvalue.False, nil
	}
	if check, has := taxIDChecks[name]; has {
		return jsvalue.BoolValue(check(strcopy)), nil
	}
	return jsvalue.True, nil
}

// inheritedTablePattern raises the error the library's own `.test` call raises
// for a locale that names a member every ordinary object inherits, which the
// `in` operator finds in a table that has no own pattern of that name.
func inheritedTablePattern(name, source string) *jsvalue.Thrown {
	if jsvalue.IsInheritedMember(name) {
		return jsvalue.TypeErrorf("%s.test is not a function", source)
	}
	return nil
}

// taxIDSanitize holds the locales whose numbers are stripped of symbols
// before the format check, with the library's own patterns.
var taxIDSanitize = map[string]*jsregexp.RegExp{
	"de-AT": mustRegexp(`[-\\\/!@#$%\^&\*\(\)\+\=\[\]]+`, "g"),
	"de-DE": mustRegexp(`[\/\\]`, "g"),
	"fr-BE": mustRegexp(`[-\\\/!@#$%\^&\*\(\)\+\=\[\]]+`, "g"),
	"nl-BE": mustRegexp(`[-\\\/!@#$%\^&\*\(\)\+\=\[\]]+`, "g"),
}

// taxIDChecks holds the algorithmic checks, keyed by locale, with the
// library's own aliases applied.
var taxIDChecks = map[string]func([]uint16) bool{
	"bg-BG": bgBgCheck, "cs-CZ": csCzCheck, "de-AT": deAtCheck, "de-DE": deDeCheck,
	"dk-DK": dkDkCheck, "el-CY": elCyCheck, "el-GR": elGrCheck, "en-CA": isCanadianSIN,
	"en-IE": enIeCheck, "en-US": enUsCheck, "es-AR": esArCheck, "es-ES": esEsCheck,
	"et-EE": etEeCheck, "fi-FI": fiFiCheck, "fr-BE": frBeCheck, "fr-FR": frFrCheck,
	"fr-LU": frLuCheck, "hr-HR": hrHrCheck, "hu-HU": huHuCheck, "it-IT": itItCheck,
	"lv-LV": lvLvCheck, "mt-MT": mtMtCheck, "nl-NL": nlNlCheck, "pl-PL": plPlCheck,
	"pt-BR": ptBrCheck, "pt-PT": ptPtCheck, "ro-RO": roRoCheck, "sk-SK": skSkCheck,
	"sl-SI": slSiCheck, "sv-SE": svSeCheck, "uk-UA": ukUaCheck,
	"lb-LU": frLuCheck, "lt-LT": etEeCheck, "nl-BE": frBeCheck, "fr-CA": isCanadianSIN,
}

// digitsOf reads the string's digits as integers.
func digitsOf(units []uint16) []int {
	out := make([]int, 0, len(units))
	for _, c := range units {
		out = append(out, int(c-'0'))
	}
	return out
}

// intAt reads one digit of the string.
func intAt(units []uint16, i int) int {
	if i < 0 || i >= len(units) {
		return 0
	}
	return int(units[i] - '0')
}

// subUnits reads a part of the string.
func subUnits(units []uint16, start, end int) []uint16 {
	return jsstr.Slice(units, start, end)
}

// subStr reads a part of the string as a Go string.
func subStr(units []uint16, start, end int) string {
	return jsvalue.ToString(subUnits(units, start, end))
}

// parseIntUnits reads the string as a decimal integer, as the language does.
func parseIntUnits(units []uint16) int {
	v := 0
	for _, c := range units {
		if c < '0' || c > '9' {
			return 0
		}
		v = v*10 + int(c-'0')
	}
	return v
}

// dateOf builds the library's date string form of year, month and day.
func dateOf(year string, month string, day string) []uint16 {
	return jsvalue.ToUnits(year + "/" + month + "/" + day)
}

// isDateOf reports whether the year, month and day form a real date, by the
// library's own isDate with a format.
func isDateOf(date []uint16) bool {
	v, t := isDate([]jsvalue.Value{jsvalue.StringValue(date), jsvalue.StringValueStr("YYYY/MM/DD")})
	return t == nil && v.Kind == jsvalue.Boolean && v.Bool
}

// padLeft2 adds the zero the library's own `0${month}` slice does.
func padLeft2(s string) string {
	if len(s) >= 2 {
		return s[len(s)-2:]
	}
	return "0" + s
}

// bgBgCheck validates a Bulgarian personal number.
func bgBgCheck(tin []uint16) bool {
	centuryYear := subStr(tin, 0, 2)
	month := parseIntUnits(subUnits(tin, 2, 4))
	if month > 40 {
		month -= 40
		centuryYear = "20" + centuryYear
	} else if month > 20 {
		month -= 20
		centuryYear = "18" + centuryYear
	} else {
		centuryYear = "19" + centuryYear
	}
	monthStr := itoa(month)
	if month < 10 {
		monthStr = "0" + monthStr
	}
	if !isDateOf(dateOf(centuryYear, monthStr, subStr(tin, 4, 6))) {
		return false
	}
	digits := digitsOf(tin)
	multip := [9]int{2, 4, 8, 5, 10, 9, 7, 3, 6}
	checksum := 0
	for i := 0; i < len(multip); i++ {
		checksum += digits[i] * multip[i]
	}
	checksum %= 11
	if checksum == 10 {
		checksum = 0
	}
	return checksum == digits[9]
}

// isCanadianSIN validates a Canadian social insurance number.
func isCanadianSIN(input []uint16) bool {
	var even []uint16
	for i := 1; i < len(input); i += 2 {
		d := (int(input[i]) - '0') * 2
		if d >= 10 {
			even = append(even, jsvalue.ToUnits(itoa(d))...)
		} else {
			even = append(even, uint16('0'+d))
		}
	}
	var digits []uint16
	for i := 0; i < len(input); i += 2 {
		digits = append(digits, input[i])
	}
	total := 0
	for _, c := range append(digits, even...) {
		total += int(c) - '0'
	}
	return total%10 == 0
}

// csCzCheck validates a Czech personal number.
func csCzCheck(tin []uint16) bool {
	tin = reTaxNonWord.Replace(tin, nil)
	var fullYearStr string
	fullYear := parseIntUnits(subUnits(tin, 0, 2))
	if len(tin) == 10 {
		if fullYear < 54 {
			fullYearStr = "20" + itoa(fullYear)
		} else {
			fullYearStr = "19" + itoa(fullYear)
		}
	} else {
		if subStr(tin, 6, len(tin)) == "000" {
			return false
		}
		if fullYear < 54 {
			fullYearStr = "19" + itoa(fullYear)
		} else {
			return false
		}
	}
	if len(fullYearStr) == 3 {
		fullYearStr = fullYearStr[:2] + "0" + fullYearStr[2:]
	}
	month := parseIntUnits(subUnits(tin, 2, 4))
	if month > 50 {
		month -= 50
	}
	if month > 20 {
		if parseIntUnits(jsvalue.ToUnits(fullYearStr)) < 2004 {
			return false
		}
		month -= 20
	}
	monthStr := itoa(month)
	if month < 10 {
		monthStr = "0" + monthStr
	}
	if !isDateOf(dateOf(fullYearStr, monthStr, subStr(tin, 4, 6))) {
		return false
	}
	if len(tin) == 10 {
		if parseIntUnits(tin)%11 != 0 {
			checkdigit := parseIntUnits(subUnits(tin, 0, 9)) % 11
			if parseIntUnits(jsvalue.ToUnits(fullYearStr)) < 1986 && checkdigit == 10 {
				if parseIntUnits(subUnits(tin, 9, len(tin))) != 0 {
					return false
				}
			} else {
				return false
			}
		}
	}
	return true
}

var reTaxNonWord = mustRegexp(`\W`, "")

// deAtCheck validates an Austrian tax number with the Luhn check.
func deAtCheck(tin []uint16) bool { return luhnCheck(tin) }

// luhnCheck validates a digit string by the Luhn algorithm.
func luhnCheck(str []uint16) bool {
	checksum := 0
	second := false
	for i := len(str) - 1; i >= 0; i-- {
		if second {
			product := intAt(str, i) * 2
			if product > 9 {
				checksum += product%10 + product/10
			} else {
				checksum += product
			}
		} else {
			checksum += intAt(str, i)
		}
		second = !second
	}
	return checksum%10 == 0
}

// deDeCheck validates a German tax identification number.
func deDeCheck(tin []uint16) bool {
	digits := digitsOf(tin)
	var occurrences []string
	for i := 0; i < len(digits)-1; i++ {
		occ := ""
		for j := 0; j < len(digits)-1; j++ {
			if digits[i] == digits[j] {
				occ += itoa(j)
			}
		}
		occurrences = append(occurrences, occ)
	}
	var kept []string
	for _, o := range occurrences {
		if len(o) > 1 {
			kept = append(kept, o)
		}
	}
	if len(kept) != 2 && len(kept) != 3 {
		return false
	}
	if len(kept[0]) == 3 {
		var trip []int
		for _, c := range kept[0] {
			trip = append(trip, int(c-'0'))
		}
		recurrent := 0
		for i := 0; i < len(trip)-1; i++ {
			if trip[i]+1 == trip[i+1] {
				recurrent++
			}
		}
		if recurrent == 2 {
			return false
		}
	}
	return iso7064Check(tin)
}

// iso7064Check validates a digit string by ISO 7064 MOD 11, 10. The original
// reads its check digit at index 10 whatever the length of the string, which
// for a shorter string reads the undefined of the language and compares a
// number with NaN.
func iso7064Check(str []uint16) bool {
	checkvalue := 10
	for i := 0; i < len(str)-1; i++ {
		if (intAt(str, i)+checkvalue)%10 == 0 {
			checkvalue = (10 * 2) % 11
		} else {
			checkvalue = ((intAt(str, i) + checkvalue) % 10) * 2 % 11
		}
	}
	if checkvalue == 1 {
		checkvalue = 0
	} else {
		checkvalue = 11 - checkvalue
	}
	if len(str) <= 10 {
		// The language reads past the end of the string and gives the
		// undefined the number 0 turns into, which no digit equals.
		return false
	}
	return checkvalue == intAt(str, 10)
}

// dkDkCheck validates a Danish personal number.
func dkDkCheck(tin []uint16) bool {
	tin = reTaxNonWord.Replace(tin, nil)
	yearStr := subStr(tin, 4, 6)
	year := parseIntUnits(subUnits(tin, 4, 6))
	centuryDigit := subStr(tin, 6, 7)
	switch centuryDigit {
	case "0", "1", "2", "3":
		yearStr = "19" + yearStr
	case "4", "9":
		if year < 37 {
			yearStr = "20" + yearStr
		} else {
			yearStr = "19" + yearStr
		}
	default:
		if year < 37 {
			yearStr = "20" + yearStr
		} else if year > 58 {
			yearStr = "18" + yearStr
		} else {
			return false
		}
	}
	if len(yearStr) == 3 {
		yearStr = yearStr[:2] + "0" + yearStr[2:]
	}
	if !isDateOf(dateOf(yearStr, subStr(tin, 2, 4), subStr(tin, 0, 2))) {
		return false
	}
	digits := digitsOf(tin)
	checksum := 0
	weight := 4
	for i := 0; i < 9; i++ {
		checksum += digits[i] * weight
		weight--
		if weight == 1 {
			weight = 7
		}
	}
	checksum %= 11
	if checksum == 1 {
		return false
	}
	if checksum == 0 {
		return digits[9] == 0
	}
	return digits[9] == 11-checksum
}

// elCyCheck validates a Cypriot tax number.
func elCyCheck(tin []uint16) bool {
	digits := digitsOf(subUnits(tin, 0, 8))
	checksum := 0
	for i := 1; i < len(digits); i += 2 {
		checksum += digits[i]
	}
	for i := 0; i < len(digits); i += 2 {
		if digits[i] < 2 {
			checksum += 1 - digits[i]
		} else {
			checksum += 2*(digits[i]-2) + 5
			if digits[i] > 4 {
				checksum += 2
			}
		}
	}
	if len(tin) != 9 {
		return false
	}
	return rune('A'+checksum%26) == rune(tin[8])
}

// elGrCheck validates a Greek tax number.
func elGrCheck(tin []uint16) bool {
	digits := digitsOf(tin)
	checksum := 0
	for i := 0; i < 8; i++ {
		checksum += digits[i] * (1 << (8 - i))
	}
	return (checksum%11)%10 == digits[8]
}

// enIeCheck validates an Irish personal public service number.
func enIeCheck(tin []uint16) bool {
	checksum := reverseMultiplyAndSum(digitsOf(tin[:7]), 8)
	if len(tin) == 9 && tin[8] != 'W' {
		checksum += (int(tin[8]) - 64) * 9
	}
	checksum %= 23
	if checksum == 0 {
		return jsvalue.ToString(jsstr.ToUpper(subUnits(tin, 7, 8))) == "W"
	}
	return jsvalue.ToString(jsstr.ToUpper(subUnits(tin, 7, 8))) == string([]rune{rune(64 + checksum)})
}

// reverseMultiplyAndSum multiplies the digits by a descending base.
func reverseMultiplyAndSum(digits []int, base int) int {
	total := 0
	for i, d := range digits {
		total += d * (base - i)
	}
	return total
}

// enUsCampusPrefix lists the IRS campus prefixes.
var enUsCampusPrefix = []string{
	"10", "12", "60", "67", "50", "53",
	"01", "02", "03", "04", "05", "06", "11", "13", "14", "16", "21", "22", "23", "25", "34", "51", "52", "54", "55", "56", "57", "58", "59", "65",
	"30", "32", "35", "36", "37", "38", "61", "15", "24", "20", "26", "27", "45", "46", "47",
	"40", "44", "94", "95", "80", "90", "31",
	"33", "39", "41", "42", "43", "46", "48", "62", "63", "64", "66", "68", "71", "72", "73", "74", "75", "76", "77", "81", "82", "83", "84", "85", "86", "87", "88", "91", "92", "93", "98", "99",
}

// enUsCheck validates a US employer identification number's campus prefix.
func enUsCheck(tin []uint16) bool {
	prefix := subStr(tin, 0, 2)
	for _, p := range enUsCampusPrefix {
		if p == prefix {
			return true
		}
	}
	return false
}

// esArCheck validates an Argentinian tax number.
// esArCheck validates an Argentinian tax number. The original multiplies
// the character at 9-i by a weight, and a string too short for that index
// gives the undefined the language turns into NaN, which makes the whole
// check fail; the multiplication also reads the character as a number, so
// anything that is not a digit fails too.
func esArCheck(tin []uint16) bool {
	if len(tin) == 0 {
		return false
	}
	accum := 0.0
	digit := jsnum.ParseInt(tin[len(tin)-1:], 10)
	digits := tin[:len(tin)-1]
	nan := false
	for i := 0; i < len(digits); i++ {
		index := 9 - i
		if index < 0 || index >= len(digits) {
			nan = true
			continue
		}
		accum += jsnum.ToNumber(digits[index:index+1]) * float64(2+(i%6))
	}
	if nan {
		return false
	}
	verif := 11 - math.Mod(accum, 11)
	switch verif {
	case 11:
		verif = 0
	case 10:
		verif = 9
	}
	if math.IsNaN(verif) || math.IsNaN(digit) {
		return false
	}
	return digit == verif
}

// esEsCheck validates a Spanish identity number.
func esEsCheck(tin []uint16) bool {
	chars := jsstr.ToUpper(tin)
	lead := chars[0]
	if !allDigits(chars[0:1]) && len(chars) > 1 {
		leadReplace := 0
		switch lead {
		case 'Y':
			leadReplace = 1
		case 'Z':
			leadReplace = 2
		}
		chars[0] = uint16('0' + leadReplace)
	} else {
		for len(chars) < 9 {
			chars = jsstr.Concat(jsvalue.ToUnits("0"), chars)
		}
	}
	lookup := []string{"T", "R", "W", "A", "G", "M", "Y", "F", "P", "D", "X", "B", "N", "J", "Z", "S", "Q", "V", "H", "L", "C", "K", "E"}
	joined := jsvalue.ToString(chars)
	checksum := parseIntUnits(jsvalue.ToUnits(joined[0:8])) % 23
	if len(joined) < 9 {
		return false
	}
	return joined[8:9] == lookup[checksum]
}

// allDigits reports whether the units are all decimal digits.
func allDigits(units []uint16) bool {
	for _, c := range units {
		if c < '0' || c > '9' {
			return false
		}
	}
	return len(units) > 0
}

// etEeCheck validates an Estonian personal code.
func etEeCheck(tin []uint16) bool {
	fullYear := subStr(tin, 1, 3)
	switch subStr(tin, 0, 1) {
	case "1", "2":
		fullYear = "18" + fullYear
	case "3", "4":
		fullYear = "19" + fullYear
	default:
		fullYear = "20" + fullYear
	}
	if !isDateOf(dateOf(fullYear, subStr(tin, 3, 5), subStr(tin, 5, 7))) {
		return false
	}
	digits := digitsOf(tin)
	checksum := 0
	weight := 1
	for i := 0; i < 10; i++ {
		checksum += digits[i] * weight
		weight++
		if weight == 10 {
			weight = 1
		}
	}
	if checksum%11 == 10 {
		checksum = 0
		weight = 3
		for i := 0; i < 10; i++ {
			checksum += digits[i] * weight
			weight++
			if weight == 10 {
				weight = 1
			}
		}
		if checksum%11 == 10 {
			return digits[10] == 0
		}
	}
	return checksum%11 == digits[10]
}

// fiFiCheck validates a Finnish personal code.
func fiFiCheck(tin []uint16) bool {
	fullYear := subStr(tin, 4, 6)
	switch subStr(tin, 6, 7) {
	case "+":
		fullYear = "18" + fullYear
	case "-":
		fullYear = "19" + fullYear
	default:
		fullYear = "20" + fullYear
	}
	if !isDateOf(dateOf(fullYear, subStr(tin, 2, 4), subStr(tin, 0, 2))) {
		return false
	}
	checksum := parseIntUnits(jsstr.Concat(subUnits(tin, 0, 6), subUnits(tin, 7, 10))) % 31
	if checksum < 10 {
		return checksum == intAt(tin, 10)
	}
	checksum -= 10
	letters := []string{"A", "B", "C", "D", "E", "F", "H", "J", "K", "L", "M", "N", "P", "R", "S", "T", "U", "V", "W", "X", "Y"}
	return letters[checksum] == subStr(tin, 10, 11)
}

// frBeCheck validates a Belgian national number.
func frBeCheck(tin []uint16) bool {
	if subStr(tin, 2, 4) != "00" || subStr(tin, 4, 6) != "00" {
		if !isDateOfYMD(subStr(tin, 0, 2), subStr(tin, 2, 4), subStr(tin, 4, 6)) {
			return false
		}
	}
	checksum := 97 - parseIntUnits(subUnits(tin, 0, 9))%97
	checkdigits := parseIntUnits(subUnits(tin, 9, 11))
	if checksum != checkdigits {
		checksum = 97 - parseIntUnits(jsstr.Concat(jsvalue.ToUnits("2"), subUnits(tin, 0, 9)))%97
		if checksum != checkdigits {
			return false
		}
	}
	return true
}

// isDateOfYMD reports whether the two digit year, month and day form a real
// date, by the library's isDate with the YY/MM/DD format.
func isDateOfYMD(year, month, day string) bool {
	v, t := isDate([]jsvalue.Value{jsvalue.StringValue(jsvalue.ToUnits(year + "/" + month + "/" + day)), jsvalue.StringValueStr("YY/MM/DD")})
	return t == nil && v.Kind == jsvalue.Boolean && v.Bool
}

// frFrCheck validates a French tax number.
func frFrCheck(tin []uint16) bool {
	tin = reTaxSpaces.Replace(tin, nil)
	checksum := parseIntUnits(subUnits(tin, 0, 10)) % 511
	checkdigits := parseIntUnits(subUnits(tin, 10, 13))
	return checksum == checkdigits
}

var reTaxSpaces = mustRegexp(`\s`, "g")

// frLuCheck validates a Luxembourgish tax number.
func frLuCheck(tin []uint16) bool {
	if !isDateOf(dateOf(subStr(tin, 0, 4), subStr(tin, 4, 6), subStr(tin, 6, 8))) {
		return false
	}
	if !luhnCheck(tin[0:12]) {
		return false
	}
	return verhoeffCheck(jsstr.Concat(subUnits(tin, 0, 11), subUnits(tin, 12, 13)))
}

// hrHrCheck validates a Croatian tax number.
func hrHrCheck(tin []uint16) bool { return iso7064Check(tin) }

// huHuCheck validates a Hungarian tax number.
func huHuCheck(tin []uint16) bool {
	digits := digitsOf(tin)
	checksum := 8
	for i := 1; i < 9; i++ {
		checksum += digits[i] * (i + 1)
	}
	return checksum%11 == digits[9]
}

// itItCheck validates an Italian fiscal code.
func itItCheck(tin []uint16) bool {
	chars := jsstr.ToUpper(tin)
	if !itItNameCheck(chars[0:3]) || !itItNameCheck(chars[3:6]) {
		return false
	}
	numberReplace := map[uint16]uint16{
		'L': '0', 'M': '1', 'N': '2', 'P': '3', 'Q': '4',
		'R': '5', 'S': '6', 'T': '7', 'U': '8', 'V': '9',
	}
	for _, i := range []int{6, 7, 9, 10, 12, 13, 14} {
		if repl, ok := numberReplace[chars[i]]; ok {
			chars[i] = repl
		}
	}
	monthReplace := map[uint16]string{
		'A': "01", 'B': "02", 'C': "03", 'D': "04", 'E': "05", 'H': "06",
		'L': "07", 'M': "08", 'P': "09", 'R': "10", 'S': "11", 'T': "12",
	}
	month := "undefined"
	if m, ok := monthReplace[chars[8]]; ok {
		month = m
	}
	day := "NaN"
	if allDigits(chars[9:11]) {
		d := (int(chars[9])-'0')*10 + int(chars[10]) - '0'
		if d > 40 {
			d -= 40
		}
		day = itoa(d)
		if d < 10 {
			day = "0" + day
		}
	}
	date := jsvalue.ToUnits(string(rune(chars[6])) + string(rune(chars[7])) + "/" + month + "/" + day)
	if !isDateOfYMDUnits(date) {
		return false
	}
	checksum := 0
	for i := 1; i < len(chars)-1; i += 2 {
		c := chars[i]
		charToInt := 0
		if allDigits(chars[i : i+1]) {
			charToInt = int(c - '0')
		} else {
			charToInt = int(c) - 65
		}
		checksum += charToInt
	}
	oddConvert := map[uint16]int{
		'A': 1, 'B': 0, 'C': 5, 'D': 7, 'E': 9, 'F': 13, 'G': 15, 'H': 17,
		'I': 19, 'J': 21, 'K': 2, 'L': 4, 'M': 18, 'N': 20, 'O': 11, 'P': 3,
		'Q': 6, 'R': 8, 'S': 12, 'T': 14, 'U': 16, 'V': 10, 'W': 22, 'X': 25,
		'Y': 24, 'Z': 23, '0': 1, '1': 0,
	}
	for i := 0; i < len(chars)-1; i += 2 {
		c := chars[i]
		charToInt := 0
		if v, ok := oddConvert[c]; ok {
			charToInt = v
		} else {
			multiplier := int(c - '0')
			charToInt = 2*multiplier + 1
			if multiplier > 4 {
				charToInt += 2
			}
		}
		checksum += charToInt
	}
	if len(chars) != 16 {
		return false
	}
	return string(rune(65+checksum%26)) == string(rune(chars[15]))
}

// isDateOfYMDUnits reports whether the units are a real date in the two digit
// year form, as the library's isDate with the YY/MM/DD format reads them.
func isDateOfYMDUnits(date []uint16) bool {
	v, t := isDate([]jsvalue.Value{jsvalue.StringValue(date), jsvalue.StringValueStr("YY/MM/DD")})
	return t == nil && v.Kind == jsvalue.Boolean && v.Bool
}

// itItNameCheck validates the consonant and vowel pattern of a fiscal code's
// name part.
func itItNameCheck(name []uint16) bool {
	vowelflag := false
	xflag := false
	for i := 0; i < 3; i++ {
		if !vowelflag && (name[i] == 'A' || name[i] == 'E' || name[i] == 'I' || name[i] == 'O' || name[i] == 'U') {
			vowelflag = true
		} else if !xflag && vowelflag && name[i] == 'X' {
			xflag = true
		} else if i > 0 {
			if vowelflag && !xflag {
				if !(name[i] == 'A' || name[i] == 'E' || name[i] == 'I' || name[i] == 'O' || name[i] == 'U') {
					return false
				}
			}
			if xflag && name[i] != 'X' {
				return false
			}
		}
	}
	return true
}

// lvLvCheck validates a Latvian personal code.
func lvLvCheck(tin []uint16) bool {
	tin = reTaxNonWord.Replace(tin, nil)
	day := subStr(tin, 0, 2)
	if day != "32" {
		month := subStr(tin, 2, 4)
		if month != "00" {
			fullYear := subStr(tin, 4, 6)
			switch tin[6] {
			case '0':
				fullYear = "18" + fullYear
			case '1':
				fullYear = "19" + fullYear
			default:
				fullYear = "20" + fullYear
			}
			if !isDateOf(dateOf(fullYear, month, day)) {
				return false
			}
		}
		checksum := 1101
		multip := [10]int{1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
		for i := 0; i < len(tin)-1; i++ {
			checksum -= intAt(tin, i) * multip[i]
		}
		return intAt(tin, 10) == checksum%11
	}
	return true
}

// mtMtCheck validates a Maltese identity card number.
func mtMtCheck(tin []uint16) bool {
	if len(tin) != 9 {
		chars := jsstr.ToUpper(tin)
		for len(chars) < 8 {
			chars = jsstr.Concat(jsvalue.ToUnits("0"), chars)
		}
		joined := jsvalue.ToString(chars)
		tin7 := ""
		if len(tin) > 7 {
			tin7 = jsvalue.ToString(tin[7:8])
		}
		switch tin7 {
		case "A", "P":
			if !allDigits(chars[6:7]) || int(chars[6]-'0') == 0 {
				return false
			}
		default:
			firstPart := parseIntUnits(jsvalue.ToUnits(joined[0:5]))
			if firstPart > 32000 {
				return false
			}
			secondPart := parseIntUnits(jsvalue.ToUnits(joined[5:7]))
			if firstPart == secondPart {
				return false
			}
		}
	}
	return true
}

// nlNlCheck validates a Dutch citizen service number.
func nlNlCheck(tin []uint16) bool {
	return reverseMultiplyAndSum(digitsOf(tin[:8]), 9)%11 == intAt(tin, 8)
}

// plPlCheck validates a Polish tax or personal number.
func plPlCheck(tin []uint16) bool {
	if len(tin) == 10 {
		lookup := [9]int{6, 5, 7, 2, 3, 4, 5, 6, 7}
		checksum := 0
		for i := 0; i < len(lookup); i++ {
			checksum += intAt(tin, i) * lookup[i]
		}
		checksum %= 11
		if checksum == 10 {
			return false
		}
		return checksum == intAt(tin, 9)
	}
	fullYear := subStr(tin, 0, 2)
	month := parseIntUnits(subUnits(tin, 2, 4))
	switch {
	case month > 80:
		fullYear = "18" + fullYear
		month -= 80
	case month > 60:
		fullYear = "22" + fullYear
		month -= 60
	case month > 40:
		fullYear = "21" + fullYear
		month -= 40
	case month > 20:
		fullYear = "20" + fullYear
		month -= 20
	default:
		fullYear = "19" + fullYear
	}
	monthStr := itoa(month)
	if month < 10 {
		monthStr = "0" + monthStr
	}
	if !isDateOf(dateOf(fullYear, monthStr, subStr(tin, 4, 6))) {
		return false
	}
	checksum := 0
	multiplier := 1
	for i := 0; i < len(tin)-1; i++ {
		checksum += (intAt(tin, i) * multiplier) % 10
		multiplier += 2
		if multiplier > 10 {
			multiplier = 1
		} else if multiplier == 5 {
			multiplier += 2
		}
	}
	checksum = 10 - checksum%10
	return checksum == intAt(tin, 10)
}

// cnpjCharToValue converts a CNPJ character to its check digit value.
func cnpjCharToValue(c uint16) int { return int(c) - 48 }

// validateCnpj validates a Brazilian company number.
func validateCnpj(cnpj []uint16) bool {
	identifiers := jsstr.ToUpper(subUnits(cnpj, 0, 12))
	checkDigits := subUnits(cnpj, 12, 14)
	if reCnpjSame.Test(jsstr.ToUpper(cnpj)) {
		return false
	}
	sum := 0
	weight := 5
	for i := 0; i < 12; i++ {
		sum += cnpjCharToValue(identifiers[i]) * weight
		if weight == 2 {
			weight = 9
		} else {
			weight--
		}
	}
	remainder := sum % 11
	firstDV := 0
	if remainder >= 2 {
		firstDV = 11 - remainder
	}
	if firstDV != int(checkDigits[0]-'0') {
		return false
	}
	sum = 0
	weight = 6
	for i := 0; i < 12; i++ {
		sum += cnpjCharToValue(identifiers[i]) * weight
		if weight == 2 {
			weight = 9
		} else {
			weight--
		}
	}
	sum += firstDV * 2
	remainder = sum % 11
	secondDV := 0
	if remainder >= 2 {
		secondDV = 11 - remainder
	}
	return secondDV == int(checkDigits[1]-'0')
}

var reCnpjSame = mustRegexp(`^(.)\1+$`, "")

// ptBrCheck validates a Brazilian tax number of either length.
func ptBrCheck(tin []uint16) bool {
	tin = reTaxPunct.Replace(tin, nil)
	if len(tin) == 11 {
		switch jsvalue.ToString(tin) {
		case "11111111111", "22222222222", "33333333333", "44444444444",
			"55555555555", "66666666666", "77777777777", "88888888888",
			"99999999999", "00000000000":
			return false
		}
		sum := 0
		for i := 1; i <= 9; i++ {
			sum += intAt(tin, i-1) * (11 - i)
		}
		remainder := (sum * 10) % 11
		if remainder == 10 {
			remainder = 0
		}
		if remainder != intAt(tin, 9) {
			return false
		}
		sum = 0
		for i := 1; i <= 10; i++ {
			sum += intAt(tin, i-1) * (12 - i)
		}
		remainder = (sum * 10) % 11
		if remainder == 10 {
			remainder = 0
		}
		return remainder == intAt(tin, 10)
	}
	return validateCnpj(tin)
}

var reTaxPunct = mustRegexp(`[.\-/]`, "g")

// ptPtCheck validates a Portuguese tax number.
func ptPtCheck(tin []uint16) bool {
	checksum := 11 - reverseMultiplyAndSum(digitsOf(tin[:8]), 9)%11
	if checksum > 9 {
		return intAt(tin, 8) == 0
	}
	return checksum == intAt(tin, 8)
}

// roRoCheck validates a Romanian personal number.
func roRoCheck(tin []uint16) bool {
	if subStr(tin, 0, 4) != "9000" {
		fullYear := subStr(tin, 1, 3)
		switch tin[0] {
		case '1', '2':
			fullYear = "19" + fullYear
		case '3', '4':
			fullYear = "18" + fullYear
		case '5', '6':
			fullYear = "20" + fullYear
		}
		date := jsvalue.ToUnits(fullYear + "/" + subStr(tin, 3, 5) + "/" + subStr(tin, 5, 7))
		if len(date) == 8 {
			if !isDateOfYMDUnits(date) {
				return false
			}
		} else if !isDateOf(date) {
			return false
		}
		digits := digitsOf(tin)
		multipliers := [12]int{2, 7, 9, 1, 4, 6, 3, 5, 8, 2, 7, 9}
		checksum := 0
		for i := 0; i < len(multipliers); i++ {
			checksum += digits[i] * multipliers[i]
		}
		if checksum%11 == 10 {
			return digits[12] == 1
		}
		return digits[12] == checksum%11
	}
	return true
}

// skSkCheck validates a Slovak personal number.
func skSkCheck(tin []uint16) bool {
	if len(tin) == 9 {
		tin = reTaxNonWord.Replace(tin, nil)
		if subStr(tin, 6, len(tin)) == "000" {
			return false
		}
		fullYear := parseIntUnits(subUnits(tin, 0, 2))
		if fullYear > 53 {
			return false
		}
		fullYearStr := ""
		if fullYear < 10 {
			fullYearStr = "190" + itoa(fullYear)
		} else {
			fullYearStr = "19" + itoa(fullYear)
		}
		month := parseIntUnits(subUnits(tin, 2, 4))
		if month > 50 {
			month -= 50
		}
		monthStr := itoa(month)
		if month < 10 {
			monthStr = "0" + monthStr
		}
		if !isDateOf(dateOf(fullYearStr, monthStr, subStr(tin, 4, 6))) {
			return false
		}
	}
	return true
}

// slSiCheck validates a Slovenian tax number.
func slSiCheck(tin []uint16) bool {
	checksum := 11 - reverseMultiplyAndSum(digitsOf(tin[:7]), 8)%11
	if checksum == 10 {
		return intAt(tin, 7) == 0
	}
	return checksum == intAt(tin, 7)
}

// svSeCheck validates a Swedish personal number.
func svSeCheck(tin []uint16) bool {
	tinCopy := tin
	if len(tin) > 11 {
		tinCopy = subUnits(tin, 2, len(tin))
	}
	fullYear := ""
	month := subStr(tinCopy, 2, 4)
	day := 0
	dayOk := allDigits(subUnits(tinCopy, 4, 6))
	if dayOk {
		day = parseIntUnits(subUnits(tinCopy, 4, 6))
	}
	if len(tin) > 11 {
		fullYear = subStr(tin, 0, 4)
	} else {
		fullYear = subStr(tin, 0, 2)
		if len(tin) == 11 && dayOk && day < 60 {
			currentYear := jsdateNowYear()
			currentCentury := currentYear / 100
			if string(rune(tin[6])) == "-" {
				if currentCentury*100+parseIntUnits(jsvalue.ToUnits(fullYear)) > currentYear {
					fullYear = itoa(currentCentury-1) + fullYear
				} else {
					fullYear = itoa(currentCentury) + fullYear
				}
			} else {
				fullYear = itoa(currentCentury-1) + fullYear
				if currentYear-parseIntUnits(jsvalue.ToUnits(fullYear)) < 100 {
					return false
				}
			}
		}
	}
	if dayOk && day > 60 {
		day -= 60
	}
	dayStr := "NaN"
	if dayOk {
		dayStr = itoa(day)
		if day < 10 {
			dayStr = "0" + dayStr
		}
	}
	date := jsvalue.ToUnits(fullYear + "/" + month + "/" + dayStr)
	if len(date) == 8 {
		if !isDateOfYMDUnits(date) {
			return false
		}
	} else if !isDateOf(date) {
		return false
	}
	return luhnCheck(reTaxNonWord.Replace(tin, nil))
}

// jsdateNowYear gives the current year, which the centenarian rule reads.
func jsdateNowYear() int {
	y, _, _, _, _, _, _ := jsdate.Parts(jsdate.Now())
	return y
}

// ukUaCheck validates a Ukrainian tax number.
func ukUaCheck(tin []uint16) bool {
	digits := digitsOf(tin)
	multipliers := [9]int{-1, 5, 7, 9, 4, 6, 10, 5, 7}
	checksum := 0
	for i := 0; i < len(multipliers); i++ {
		checksum += digits[i] * multipliers[i]
	}
	if checksum%11 == 10 {
		return digits[9] == 0
	}
	return digits[9] == checksum%11
}

// verhoeffCheck validates a digit string by the Verhoeff algorithm.
func verhoeffCheck(str []uint16) bool {
	dTable := [10][10]int{
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
		{1, 2, 3, 4, 0, 6, 7, 8, 9, 5},
		{2, 3, 4, 0, 1, 7, 8, 9, 5, 6},
		{3, 4, 0, 1, 2, 8, 9, 5, 6, 7},
		{4, 0, 1, 2, 3, 9, 5, 6, 7, 8},
		{5, 9, 8, 7, 6, 0, 4, 3, 2, 1},
		{6, 5, 9, 8, 7, 1, 0, 4, 3, 2},
		{7, 6, 5, 9, 8, 2, 1, 0, 4, 3},
		{8, 7, 6, 5, 9, 3, 2, 1, 0, 4},
		{9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
	}
	pTable := [8][10]int{
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
		{1, 5, 7, 6, 2, 8, 3, 0, 9, 4},
		{5, 8, 0, 3, 7, 9, 6, 1, 4, 2},
		{8, 9, 1, 6, 0, 4, 3, 5, 2, 7},
		{9, 4, 5, 3, 1, 2, 6, 8, 7, 0},
		{4, 2, 8, 6, 5, 7, 3, 9, 0, 1},
		{2, 7, 9, 3, 8, 0, 6, 4, 1, 5},
		{7, 0, 4, 6, 9, 1, 3, 2, 5, 8},
	}
	var reversed []uint16
	for i := len(str) - 1; i >= 0; i-- {
		reversed = append(reversed, str[i])
	}
	checksum := 0
	for i := 0; i < len(reversed); i++ {
		checksum = dTable[checksum][pTable[i%8][int(reversed[i]-'0')]]
	}
	return checksum == 0
}
