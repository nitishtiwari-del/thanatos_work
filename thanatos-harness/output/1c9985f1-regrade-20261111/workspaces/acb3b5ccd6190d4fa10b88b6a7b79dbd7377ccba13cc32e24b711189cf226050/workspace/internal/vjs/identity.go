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

var (
	reIso6346Str   = mustRegexp(`^[A-Z]{3}(U[0-9]{7})|([J,Z][0-9]{6,7})$`, "")
	reIso6346Digit = mustRegexp(`^[0-9]$`, "")
)

// isIdentityCard reports whether the string is an identity card number of the
// locale, raising the library's error for a locale it does not know.
func isIdentityCard(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
	units, t := assertString(arg(args, 0), "isIdentityCard")
	if t != nil {
		return jsvalue.Value{}, t
	}
	name := jsvalue.ToString(jsStringOf(arg(args, 1)))
	if v, ok, t2 := callTable(identityCardTable(), name,
		[]jsvalue.Value{jsvalue.StringValue(units)}, "validators[locale]"); ok || t2 != nil {
		if t2 != nil {
			return jsvalue.Value{}, t2
		}
		return v, nil
	}
	if name == "any" {
		for _, key := range identityCardOrder {
			if identityCardChecks[key](units) {
				return jsvalue.True, nil
			}
		}
		return jsvalue.False, nil
	}
	return jsvalue.Value{}, jsvalue.Errorf("Error", "Invalid locale '%s'", name)
}

// identityCardTable builds the library's own identity card table, whose
// validators are functions keyed by the locale they check, as the language
// names them, which the inherited members the table carries can hand back.
func identityCardTable() jsvalue.Value {
	return jsvalue.ObjectValue(tableKey(identityCardOrder, func(locale string, args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
		units := []uint16(nil)
		if len(args) > 0 {
			units = args[0].Str
		}
		return jsvalue.BoolValue(identityCardChecks[locale](units)), nil
	}))
}

// identityCardChecks holds the library's own identity card checks, keyed by
// the locale the library keys them with.
var identityCardChecks = map[string]func([]uint16) bool{
	"PL":    plIdentityCheck,
	"ES":    esIdentityCheck,
	"FI":    fiIdentityCheck,
	"IN":    inIdentityCheck,
	"IR":    irIdentityCheck,
	"IT":    itIdentityCheck,
	"NO":    noIdentityCheck,
	"TH":    thIdentityCheck,
	"LK":    lkIdentityCheck,
	"he-IL": heIlIdentityCheck,
	"ar-LY": arLyIdentityCheck,
	"ar-TN": arTnIdentityCheck,
	"zh-CN": zhCnIdentityCheck,
	"zh-HK": zhHkIdentityCheck,
	"zh-TW": zhTwIdentityCheck,
	"PK":    pkIdentityCheck,
}

// plIdentityCheck validates a Polish identity card number.
func plIdentityCheck(units []uint16) bool {
	weights := []int{1, 3, 7, 9, 1, 3, 7, 9, 1, 3}
	if len(units) != 11 {
		return false
	}
	v, t := isInt([]jsvalue.Value{jsvalue.StringValue(units), jsvalue.ObjectValue(objectWith(map[string]jsvalue.Value{
		"allow_leading_zeroes": jsvalue.True,
	}))})
	if t != nil || v.Kind != jsvalue.Boolean || !v.Bool {
		return false
	}
	sum := 0
	for i := 0; i < len(units)-1; i++ {
		d := int(units[i] - '0')
		sum += d * weights[i]
	}
	modulo := sum % 10
	lastDigit := int(units[len(units)-1] - '0')
	if (modulo == 0 && lastDigit == 0) || lastDigit == 10-modulo {
		return true
	}
	return false
}

// esIdentityCheck validates a Spanish identity card number.
func esIdentityCheck(units []uint16) bool {
	sanitized := jsstr.ToUpper(jsstr.Trim(units))
	if !reEsDni.Test(sanitized) {
		return false
	}
	charsValue := map[uint16]int{'X': 0, 'Y': 1, 'Z': 2}
	controlDigits := jsvalue.ToUnits("TRWAGMYFPDXBNJZSQVHLCKE")
	number := jsstr.Slice(sanitized, 0, len(sanitized)-1)
	number = reEsXyz.ReplaceFunc(number, func(m *jsregexp.ExecResult) []uint16 {
		digit := rune('0' + uint32(charsValue[number[m.Start]]))
		return jsvalue.ToUnits(string(digit))
	})
	if len(number) == 0 {
		return false
	}
	n := 0
	for _, c := range number {
		n = n*10 + int(c-'0')
	}
	expected := controlDigits[n%23]
	return jsstr.EndsWith(sanitized, []uint16{expected})
}

var reEsDni = mustRegexp(`^[0-9X-Z][0-9]{7}[TRWAGMYFPDXBNJZSQVHLCKE]$`, "")

var reEsXyz = mustRegexp(`[X,Y,Z]`, "g")

// fiIdentityCheck validates a Finnish personal identity code.
func fiIdentityCheck(units []uint16) bool {
	if len(units) != 11 {
		return false
	}
	if !reFiId.Test(units) {
		return false
	}
	checkDigits := jsvalue.ToUnits("0123456789ABCDEFHJKLMNPRSTUVWXY")
	first := jsnum.ParseInt(jsstr.Slice(units, 0, 6), 10)
	second := jsnum.ParseInt(jsstr.Slice(units, 7, 10), 10)
	idAsNumber := first*1000 + second
	remainder := int64(idAsNumber) % 31
	if remainder < 0 {
		remainder += 31
	}
	checkDigit := checkDigits[remainder]
	return jsstr.Equal(jsstr.Slice(units, 10, 11), []uint16{checkDigit})
}

var reFiId = mustRegexp(`^\d{6}[\-A\+]\d{3}[0-9ABCDEFHJKLMNPRSTUVWXY]{1}$`, "")

// inIdentityCheck validates an Indian identity card number.
func inIdentityCheck(units []uint16) bool {
	d := verhoeffD()
	p := verhoeffP()
	sanitized := jsstr.Trim(units)
	if !reInDni.Test(sanitized) {
		return false
	}
	digits := reInSpaces.Replace(sanitized, nil)
	var inverted []int
	for i := len(digits) - 1; i >= 0; i-- {
		inverted = append(inverted, int(digits[i]-'0'))
	}
	c := 0
	for i, val := range inverted {
		c = d[c][p[i%8][val]]
	}
	return c == 0
}

var (
	reInDni = mustRegexp(`^[1-9]\d{3}\s?\d{4}\s?\d{4}$`, "")
	// The original strips every space, so this one carries the flag
	// that replaces them all.
	reInSpaces = mustRegexp(`\s`, "g")
)

// verhoeffD gives the dihedral group table the Verhoeff check uses.
func verhoeffD() [10][10]int {
	return [10][10]int{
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
}

// verhoeffP gives the permutation table the Verhoeff check uses.
func verhoeffP() [8][10]int {
	return [8][10]int{
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
		{1, 5, 7, 6, 2, 8, 3, 0, 9, 4},
		{5, 8, 0, 3, 7, 9, 6, 1, 4, 2},
		{8, 9, 1, 6, 0, 4, 3, 5, 2, 7},
		{9, 4, 5, 3, 1, 2, 6, 8, 7, 0},
		{4, 2, 8, 6, 5, 7, 3, 9, 0, 1},
		{2, 7, 9, 3, 8, 0, 6, 4, 1, 5},
		{7, 0, 4, 6, 9, 1, 3, 2, 5, 8},
	}
}

// irIdentityCheck validates an Iranian identity card number.
func irIdentityCheck(units []uint16) bool {
	if !reIrId.Test(units) {
		return false
	}
	str := jsstr.Concat(jsvalue.ToUnits("0000"), units)
	str = jsstr.Slice(str, len(units)-6, len(str))
	middle := jsnum.ParseInt(jsstr.Slice(str, 3, 9), 10)
	if middle == 0 {
		return false
	}
	lastNumber := jsnum.ParseInt(jsstr.Slice(str, 9, 10), 10)
	sum := 0.0
	for i := 0; i < 9; i++ {
		d := jsnum.ParseInt(jsstr.Slice(str, i, i+1), 10)
		sum += d * float64(10-i)
	}
	sum = math.Mod(sum, 11)
	return (sum < 2 && lastNumber == sum) || (sum >= 2 && lastNumber == 11-sum)
}

var reIrId = mustRegexp(`^\d{10}$`, "")

// itIdentityCheck validates an Italian identity card number.
func itIdentityCheck(units []uint16) bool {
	if len(units) != 9 {
		return false
	}
	if jsstr.Equal(units, jsvalue.ToUnits("CA00000AA")) {
		return false
	}
	return jsstr.SearchRegExp(units, reItId) > -1
}

var reItId = mustRegexp(`C[A-Z]\d{5}[A-Z]{2}`, "is")

// noIdentityCheck validates a Norwegian identity card number.
func noIdentityCheck(units []uint16) bool {
	sanitized := jsstr.Trim(units)
	if n := jsnum.ToNumber(sanitized); jsIsNaN(n) {
		return false
	}
	if len(sanitized) != 11 {
		return false
	}
	if jsstr.Equal(sanitized, jsvalue.ToUnits("00000000000")) {
		return false
	}
	var f [11]int
	for i := range f {
		f[i] = int(sanitized[i] - '0')
	}
	k1 := (11 - ((3*f[0] + 7*f[1] + 6*f[2] + 1*f[3] + 8*f[4] + 9*f[5] + 4*f[6] + 5*f[7] + 2*f[8]) % 11)) % 11
	k2 := (11 - ((5*f[0] + 4*f[1] + 3*f[2] + 2*f[3] + 7*f[4] + 6*f[5] + 5*f[6] + 4*f[7] + 3*f[8] + 2*k1) % 11)) % 11
	return k1 == f[9] && k2 == f[10]
}

// thIdentityCheck validates a Thai identity card number.
func thIdentityCheck(units []uint16) bool {
	if !reThId.Test(units) {
		return false
	}
	sum := 0
	for i := 0; i < 12; i++ {
		sum += int(units[i]-'0') * (13 - i)
	}
	check := (11 - (sum % 11)) % 10
	return units[12] == uint16('0'+check)
}

var reThId = mustRegexp(`^[1-8]\d{12}$`, "")

// lkIdentityCheck validates a Sri Lankan identity card number.
func lkIdentityCheck(units []uint16) bool {
	if len(units) == 10 && reLkOldNic.Test(units) {
		return true
	}
	if len(units) == 12 && reLkNewNic.Test(units) {
		return true
	}
	return false
}

var (
	reLkOldNic = mustRegexp(`^[1-9]\d{8}[vx]$`, "i")
	reLkNewNic = mustRegexp(`^[1-9]\d{11}$`, "i")
)

// heIlIdentityCheck validates an Israeli identity card number.
func heIlIdentityCheck(units []uint16) bool {
	sanitized := jsstr.Trim(units)
	if !reHeIlDni.Test(sanitized) {
		return false
	}
	sum := 0
	for i := 0; i < len(sanitized); i++ {
		incNum := int(sanitized[i]-'0') * ((i % 2) + 1)
		if incNum > 9 {
			incNum -= 9
		}
		sum += incNum
	}
	return sum%10 == 0
}

var reHeIlDni = mustRegexp(`^\d{9}$`, "")

// arLyIdentityCheck validates a Libyan identity card number.
func arLyIdentityCheck(units []uint16) bool {
	return reArLyNin.Test(jsstr.Trim(units))
}

var reArLyNin = mustRegexp(`^(1|2)\d{11}$`, "")

// arTnIdentityCheck validates a Tunisian identity card number.
func arTnIdentityCheck(units []uint16) bool {
	return reArTnDni.Test(jsstr.Trim(units))
}

var reArTnDni = mustRegexp(`^\d{8}$`, "")

// zhCnIdentityCheck validates a Chinese identity card number.
func zhCnIdentityCheck(units []uint16) bool {
	provinces := map[string]bool{
		"11": true, "12": true, "13": true, "14": true, "15": true, "21": true,
		"22": true, "23": true, "31": true, "32": true, "33": true, "34": true,
		"35": true, "36": true, "37": true, "41": true, "42": true, "43": true,
		"44": true, "45": true, "46": true, "50": true, "51": true, "52": true,
		"53": true, "54": true, "61": true, "62": true, "63": true, "64": true,
		"65": true, "71": true, "81": true, "82": true, "91": true,
	}
	powers := []int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
	parityBit := "10X98765432"

	checkAddressCode := func(addressCode string) bool { return provinces[addressCode] }
	checkBirthDayCode := func(birDayCode []uint16) bool {
		yyyy := jsnum.ParseInt(jsstr.Slice(birDayCode, 0, 4), 10)
		mm := jsnum.ParseInt(jsstr.Slice(birDayCode, 4, 6), 10)
		dd := jsnum.ParseInt(jsstr.Slice(birDayCode, 6, len(birDayCode)), 10)
		xdata := jsdate.TimeFromParts(int(yyyy), int(mm), int(dd), 0, 0, 0, 0)
		if xdata > jsdate.Now() {
			return false
		}
		y, mo, d, _, _, _, _ := jsdate.Parts(xdata)
		return float64(y) == yyyy && float64(mo) == mm && float64(d) == dd
	}
	getParityBit := func(idCardNo []uint16) uint16 {
		power := 0
		for i := 0; i < 17; i++ {
			power += int(idCardNo[i]-'0') * powers[i]
		}
		return uint16(parityBit[power%11])
	}
	check15IdCardNo := func(idCardNo []uint16) bool {
		if !reZhCn15.Test(idCardNo) {
			return false
		}
		if !checkAddressCode(jsvalue.ToString(jsstr.Slice(idCardNo, 0, 2))) {
			return false
		}
		birDay := jsstr.Concat(jsvalue.ToUnits("19"), jsstr.Slice(idCardNo, 6, 12))
		return checkBirthDayCode(birDay)
	}
	check18IdCardNo := func(idCardNo []uint16) bool {
		if !reZhCn18.Test(idCardNo) {
			return false
		}
		if !checkAddressCode(jsvalue.ToString(jsstr.Slice(idCardNo, 0, 2))) {
			return false
		}
		if !checkBirthDayCode(jsstr.Slice(idCardNo, 6, 14)) {
			return false
		}
		return getParityBit(idCardNo) == jsstr.ToUpper([]uint16{idCardNo[17]})[0]
	}
	if !reZhCnAnyLength.Test(units) {
		return false
	}
	if len(units) == 15 {
		return check15IdCardNo(units)
	}
	return check18IdCardNo(units)
}

var (
	reZhCn15        = mustRegexp(`^[1-9]\d{7}((0[1-9])|(1[0-2]))((0[1-9])|([1-2][0-9])|(3[0-1]))\d{3}$`, "")
	reZhCn18        = mustRegexp(`^[1-9]\d{5}[1-9]\d{3}((0[1-9])|(1[0-2]))((0[1-9])|([1-2][0-9])|(3[0-1]))\d{3}(\d|x|X)$`, "")
	reZhCnAnyLength = mustRegexp(`^\d{15}|(\d{17}(\d|x|X))$`, "")
)

// zhHkIdentityCheck validates a Hong Kong identity card number.
func zhHkIdentityCheck(units []uint16) bool {
	str := jsstr.Trim(units)
	if !reZhHkHkid.Test(jsstr.ToUpper(str)) {
		return false
	}
	str = reZhHkBrackets.Replace(jsstr.ToUpper(str), nil)
	if len(str) == 8 {
		str = jsstr.Concat(jsvalue.ToUnits("3"), str)
	}
	checkSumVal := 0
	for i := 0; i <= 7; i++ {
		var convertedChar int
		if !reIso6346Digit.Test([]uint16{str[i]}) {
			convertedChar = (int(str[i]) - 55) % 11
		} else {
			convertedChar = int(str[i] - '0')
		}
		checkSumVal += convertedChar * (9 - i)
	}
	checkSumVal %= 11
	var checkSumConverted string
	switch checkSumVal {
	case 0:
		checkSumConverted = "0"
	case 1:
		checkSumConverted = "A"
	default:
		checkSumConverted = string(rune('0' + 11 - checkSumVal))
	}
	return jsstr.Equal(jsvalue.ToUnits(checkSumConverted), jsstr.Slice(str, len(str)-1, len(str)))
}

var (
	reZhHkHkid     = mustRegexp(`^[A-Z]{1,2}[0-9]{6}((\([0-9A]\))|(\[[0-9A]\])|([0-9A]))$`, "")
	reZhHkBrackets = mustRegexp(`\[|\]|\(|\)`, "g")
)

// zhTwIdentityCheck validates a Taiwanese identity card number.
func zhTwIdentityCheck(units []uint16) bool {
	sanitized := jsstr.ToUpper(jsstr.Trim(units))
	if !reZhTwId.Test(sanitized) {
		return false
	}
	alphabetCodes := map[uint16]int{
		'A': 10, 'B': 11, 'C': 12, 'D': 13, 'E': 14, 'F': 15, 'G': 16, 'H': 17,
		'I': 34, 'J': 18, 'K': 19, 'L': 20, 'M': 21, 'N': 22, 'O': 35, 'P': 23,
		'Q': 24, 'R': 25, 'S': 26, 'T': 27, 'U': 28, 'V': 29, 'W': 32, 'X': 30,
		'Y': 31, 'Z': 33,
	}
	sum := 0
	for i := 0; i < len(sanitized); i++ {
		if i == 0 {
			code := alphabetCodes[sanitized[0]]
			sum = (code%10)*9 + code/10
			continue
		}
		if i == 9 {
			return ((10-(sum%10))-int(sanitized[9]-'0'))%10 == 0
		}
		sum += int(sanitized[i]-'0') * (9 - i)
	}
	return false
}

var reZhTwId = mustRegexp(`^[A-Z][0-9]{9}$`, "")

// pkIdentityCheck validates a Pakistani identity card number.
func pkIdentityCheck(units []uint16) bool {
	return rePkCnic.Test(jsstr.Trim(units))
}

var rePkCnic = mustRegexp(`^[1-7][0-9]{4}-[0-9]{7}-[1-9]$`, "")
