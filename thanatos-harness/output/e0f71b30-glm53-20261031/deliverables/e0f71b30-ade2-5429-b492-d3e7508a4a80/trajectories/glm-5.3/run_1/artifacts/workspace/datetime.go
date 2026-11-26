/**
 * © Copyright IBM Corp. 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// jsProduct returns the product of two numbers, rounded to a float64. It is a
// function so that the compiler cannot fuse the multiplication with a
// subtraction that uses its result: the original implementation rounds the
// product before subtracting it.
//
//go:noinline
func jsProduct(a, b float64) float64 {
	return a * b
}

// few, ordinals, decades and magnitudes hold the English words for the numbers
// that the $formatInteger function produces for the W picture.
var few = []string{"Zero", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten",
	"Eleven", "Twelve", "Thirteen", "Fourteen", "Fifteen", "Sixteen", "Seventeen", "Eighteen", "Nineteen"}

var ordinals = []string{"Zeroth", "First", "Second", "Third", "Fourth", "Fifth", "Sixth", "Seventh", "Eighth", "Ninth", "Tenth",
	"Eleventh", "Twelfth", "Thirteenth", "Fourteenth", "Fifteenth", "Sixteenth", "Seventeenth", "Eighteenth", "Nineteenth"}

var decades = []string{"Twenty", "Thirty", "Forty", "Fifty", "Sixty", "Seventy", "Eighty", "Ninety", "Hundred"}

var magnitudes = []string{"Thousand", "Million", "Billion", "Trillion"}

// numberToWords converts a number into English words. The original
// implementation works with the host runtime's floating point numbers, so
// numbers beyond the range of an integer are handled too.
func numberToWords(value float64, ordinal bool) string {
	var lookup func(num float64, prev, ord bool) string
	lookup = func(num float64, prev, ord bool) string {
		words := ""
		switch {
		case num <= 19:
			words = ""
			if prev {
				words = " and "
			}
			if ord {
				words += ordinals[int(num)]
			} else {
				words += few[int(num)]
			}
		case num < 100:
			tens := math.Floor(num / 10)
			remainder := math.Mod(num, 10)
			words = ""
			if prev {
				words = " and "
			}
			words += decades[int(tens)-2]
			if remainder > 0 {
				words += "-" + lookup(remainder, false, ord)
			} else if ord {
				words = words[:len(words)-1] + "ieth"
			}
		case num < 1000:
			hundreds := math.Floor(num / 100)
			remainder := math.Mod(num, 100)
			words = ""
			if prev {
				words = ", "
			}
			words += few[int(hundreds)] + " Hundred"
			if remainder > 0 {
				words += lookup(remainder, true, ord)
			} else if ord {
				words += "th"
			}
		default:
			mag := int(math.Floor(math.Log10(num) / 3))
			if mag > len(magnitudes) {
				mag = len(magnitudes)
			}
			factor := math.Pow(10, float64(mag*3))
			mant := math.Floor(num / factor)
			remainder := num - jsProduct(mant, factor)
			words = ""
			if prev {
				words = ", "
			}
			words += lookup(mant, false, false) + " " + magnitudes[mag-1]
			if remainder > 0 {
				words += lookup(remainder, true, ord)
			} else if ord {
				words += "th"
			}
		}
		return words
	}
	return lookup(value, false, ordinal)
}

// wordValues maps the English words for numbers to their values.
var wordValues = func() map[string]int {
	values := map[string]int{}
	for index, word := range few {
		values[strings.ToLower(word)] = index
	}
	for index, word := range ordinals {
		values[strings.ToLower(word)] = index
	}
	for index, word := range decades {
		lword := strings.ToLower(word)
		values[lword] = (index + 2) * 10
		values[lword[:len(lword)-1]+"ieth"] = values[lword]
	}
	values["hundredth"] = 100
	for index, word := range magnitudes {
		lword := strings.ToLower(word)
		val := int(math.Pow(10, float64((index+1)*3)))
		values[lword] = val
		values[lword+"th"] = val
	}
	return values
}()

// wordsSeparator splits the words of a number written in English.
var wordsSeparator = regexp.MustCompile(`,\s|\sand\s|[\s\-]`)

// wordsToNumber converts a number written in English words to its value.
func wordsToNumber(text string) float64 {
	parts := wordsSeparator.Split(text, -1)
	var segs []float64
	segs = append(segs, 0)
	for _, part := range parts {
		value := float64(wordValues[part])
		if value < 100 {
			top := segs[len(segs)-1]
			segs = segs[:len(segs)-1]
			if top >= 1000 {
				segs = append(segs, top)
				top = 0
			}
			segs = append(segs, top+value)
		} else {
			top := segs[len(segs)-1]
			segs = segs[:len(segs)-1]
			segs = append(segs, top*value)
		}
	}
	result := 0.0
	for _, seg := range segs {
		result += seg
	}
	return result
}

// romanNumerals holds the roman numerals in descending order of value.
var romanNumerals = []struct {
	value   int
	numeral string
}{
	{1000, "m"}, {900, "cm"}, {500, "d"}, {400, "cd"}, {100, "c"}, {90, "xc"},
	{50, "l"}, {40, "xl"}, {10, "x"}, {9, "ix"}, {5, "v"}, {4, "iv"}, {1, "i"},
}

// romanValues maps roman numerals to their values.
var romanValues = map[string]int{"M": 1000, "D": 500, "C": 100, "L": 50, "X": 10, "V": 5, "I": 1}

// decimalToRoman converts a number to roman numerals.
func decimalToRoman(value float64) string {
	for _, numeral := range romanNumerals {
		if value >= float64(numeral.value) {
			return numeral.numeral + decimalToRoman(value-float64(numeral.value))
		}
	}
	return ""
}

// romanToDecimal converts roman numerals to a number.
func romanToDecimal(roman string) float64 {
	decimal := 0.0
	max := 1
	for i := len(roman) - 1; i >= 0; i-- {
		digit := string(roman[i])
		value := romanValues[digit]
		if value == 0 {
			continue
		}
		if value < max {
			decimal -= float64(value)
		} else {
			max = value
			decimal += float64(value)
		}
	}
	return decimal
}

// decimalToLetters converts a number to spreadsheet style letters.
func decimalToLetters(value float64, aChar rune) string {
	var letters []string
	aCode := int(aChar)
	for value > 0 {
		letters = append([]string{string(rune(int(math.Mod(value-1, 26)) + aCode))}, letters...)
		value = math.Floor((value - 1) / 26)
	}
	return strings.Join(letters, "")
}

// lettersToDecimal converts spreadsheet style letters to a number.
func lettersToDecimal(letters string, aChar rune) float64 {
	aCode := int(aChar)
	decimal := 0.0
	for i := 0; i < len(letters); i++ {
		decimal += float64(int(letters[len(letters)-i-1])-aCode+1) * math.Pow(26, float64(i))
	}
	return decimal
}

// The formats an integer picture can specify.
const (
	formatDecimal  = "decimal"
	formatLetters  = "letters"
	formatRoman    = "roman"
	formatWords    = "words"
	formatSequence = "sequence"
)

// The cases a picture can specify.
const (
	caseUpper = "upper"
	caseLower = "lower"
	caseTitle = "title"
)

// integerFormat is an analysed integer picture.
type integerFormat struct {
	primary    string
	cas        string
	ordinal    bool
	zeroCode   int
	mandatory  int
	optional   int
	regular    bool
	grouping   []groupingSeparator
	token      string
	parseWidth int
}

// groupingSeparator is a grouping separator of a decimal digit pattern, with
// the position at which it appears.
type groupingSeparator struct {
	position  int
	character string
}

// formatInteger implements the $formatInteger function, following the XPath
// fn:format-integer specification.
func formatInteger(focus *Focus, args []Value) (Value, error) {
	value := argAt(args, 0)
	if isUndefined(value) {
		return Undefined{}, nil
	}
	format, err := analyseIntegerPicture(argAt(args, 1))
	if err != nil {
		return nil, err
	}
	return formatIntegerValue(math.Floor(value.(float64)), format)
}

// formatIntegerValue formats an integer using an analysed picture.
func formatIntegerValue(value float64, format *integerFormat) (string, error) {
	negative := value < 0
	if negative {
		value = -value
	}
	var formattedInteger string
	switch format.primary {
	case formatLetters:
		aChar := 'a'
		if format.cas == caseUpper {
			aChar = 'A'
		}
		formattedInteger = decimalToLetters(value, aChar)
	case formatRoman:
		formattedInteger = decimalToRoman(value)
		if format.cas == caseUpper {
			formattedInteger = strings.ToUpper(formattedInteger)
		}
	case formatWords:
		formattedInteger = numberToWords(value, format.ordinal)
		switch format.cas {
		case caseUpper:
			formattedInteger = strings.ToUpper(formattedInteger)
		case caseLower:
			formattedInteger = strings.ToLower(formattedInteger)
		}
	case formatDecimal:
		formattedInteger = jsNumberToString(value)
		padLength := format.mandatory - len(formattedInteger)
		if padLength > 0 {
			formattedInteger = strings.Repeat("0", padLength) + formattedInteger
		}
		if format.zeroCode != 0x30 {
			var sb strings.Builder
			for _, r := range formattedInteger {
				if r >= '0' && r <= '9' {
					sb.WriteString(string(rune(int(r) + format.zeroCode - 0x30)))
				} else {
					sb.WriteRune(r)
				}
			}
			formattedInteger = sb.String()
		}
		// insert the grouping separators, if any
		if format.regular {
			n := (len(formattedInteger) - 1) / format.grouping[0].position
			for ii := n; ii > 0; ii-- {
				pos := len(formattedInteger) - ii*format.grouping[0].position
				if pos > 0 && pos < len(formattedInteger) {
					formattedInteger = formattedInteger[:pos] + format.grouping[0].character + formattedInteger[pos:]
				}
			}
		} else {
			for i := len(format.grouping) - 1; i >= 0; i-- {
				separator := format.grouping[i]
				pos := len(formattedInteger) - separator.position
				if pos > 0 && pos < len(formattedInteger) {
					formattedInteger = formattedInteger[:pos] + separator.character + formattedInteger[pos:]
				}
			}
		}
		if format.ordinal {
			suffix := map[string]string{"1": "st", "2": "nd", "3": "rd"}
			lastDigit := formattedInteger[len(formattedInteger)-1:]
			s := suffix[lastDigit]
			if s == "" || (len(formattedInteger) > 1 && formattedInteger[len(formattedInteger)-2] == '1') {
				s = "th"
			}
			formattedInteger += s
		}
	default:
		// this is a 'numbering sequence', which the specification says is
		// implementation-defined; this implementation doesn't support any
		err := newError("D3130")
		err.set("value", format.token)
		return "", err
	}
	if negative {
		formattedInteger = "-" + formattedInteger
	}
	return formattedInteger, nil
}

// decimalGroups are the code points that start a decimal digit family.
var decimalGroups = []int{0x30, 0x0660, 0x06F0, 0x07C0, 0x0966, 0x09E6, 0x0A66, 0x0AE6, 0x0B66, 0x0BE6, 0x0C66, 0x0CE6, 0x0D66, 0x0DE6, 0x0E50, 0x0ED0, 0x0F20, 0x1040, 0x1090, 0x17E0, 0x1810, 0x1946, 0x19D0, 0x1A80, 0x1A90, 0x1B50, 0x1BB0, 0x1C40, 0x1C50, 0xA620, 0xA8D0, 0xA900, 0xA9D0, 0xA9F0, 0xAA50, 0xABF0, 0xFF10}

// analyseIntegerPicture preprocesses an integer picture string.
func analyseIntegerPicture(picture Value) (*integerFormat, error) {
	format := &integerFormat{
		primary: formatDecimal,
		cas:     caseLower,
	}
	pictureStr, _ := picture.(string)
	var primaryFormat string
	var formatModifier string
	if semicolon := strings.LastIndex(pictureStr, ";"); semicolon == -1 {
		primaryFormat = pictureStr
	} else {
		primaryFormat = pictureStr[:semicolon]
		formatModifier = pictureStr[semicolon+1:]
		if strings.HasPrefix(formatModifier, "o") {
			format.ordinal = true
		}
	}
	switch primaryFormat {
	case "A":
		format.cas = caseUpper
		format.primary = formatLetters
	case "a":
		format.primary = formatLetters
	case "I":
		format.cas = caseUpper
		format.primary = formatRoman
	case "i":
		format.primary = formatRoman
	case "W":
		format.cas = caseUpper
		format.primary = formatWords
	case "Ww":
		format.cas = caseTitle
		format.primary = formatWords
	case "w":
		format.primary = formatWords
	default:
		// this is a decimal-digit-pattern if it contains a decimal digit from
		// any unicode decimal digit group
		var zeroCode = -1
		mandatoryDigits := 0
		optionalDigits := 0
		var groupingSeparators []groupingSeparator
		separatorPosition := 0
		// step through each character in the picture to determine the digit
		// group; the characters are stepped in reverse, to determine the
		// positions of grouping separators
		formatCodepoints := make([]int, 0, len(primaryFormat))
		for _, r := range primaryFormat {
			formatCodepoints = append(formatCodepoints, int(r))
		}
		for i := len(formatCodepoints) - 1; i >= 0; i-- {
			codePoint := formatCodepoints[i]
			digit := false
			for _, group := range decimalGroups {
				if codePoint >= group && codePoint <= group+9 {
					// the codepoint is part of this decimal group
					digit = true
					mandatoryDigits++
					separatorPosition++
					if zeroCode == -1 {
						zeroCode = group
					} else if group != zeroCode {
						// different decimal groups in the same pattern
						return nil, newError("D3131")
					}
					break
				}
			}
			if !digit {
				if codePoint == 0x23 {
					// # - optional-digit-sign
					separatorPosition++
					optionalDigits++
				} else {
					// neither a decimal-digit-sign nor an optional-digit-sign,
					// so assume it is a grouping-separator-sign
					groupingSeparators = append(groupingSeparators, groupingSeparator{
						position:  separatorPosition,
						character: string(rune(codePoint)),
					})
				}
			}
		}
		if mandatoryDigits > 0 {
			format.primary = formatDecimal
			// the decimal digit family (codepoint offset)
			format.zeroCode = zeroCode
			// the number of mandatory digits
			format.mandatory = mandatoryDigits
			// the number of optional digits
			format.optional = optionalDigits
			// grouping separator template; are the grouping-separator-signs
			// 'regular'?
			regular := regularRepeat(groupingSeparators)
			if regular > 0 {
				format.regular = true
				format.grouping = []groupingSeparator{groupingSeparator{
					position:  regular,
					character: groupingSeparators[0].character,
				}}
			} else {
				format.regular = false
				format.grouping = groupingSeparators
			}
		} else {
			// this is a 'numbering sequence' which the specification says is
			// implementation-defined; this implementation doesn't support any
			format.primary = formatSequence
			format.token = primaryFormat
		}
	}
	return format, nil
}

// gcd returns the greatest common divisor of two numbers.
func gcd(a, b int) int {
	if b == 0 {
		return a
	}
	return gcd(b, a%b)
}

// regularRepeat reports the interval at which the grouping separators of a
// decimal digit pattern repeat, or 0 if they do not repeat.
func regularRepeat(separators []groupingSeparator) int {
	if len(separators) == 0 {
		return 0
	}
	// are all the characters the same?
	sepChar := separators[0].character
	for _, s := range separators[1:] {
		if s.character != sepChar {
			return 0
		}
	}
	// are they equally spaced?
	indexes := make([]int, len(separators))
	for i, s := range separators {
		indexes[i] = s.position
	}
	// find the greatest common divisor of all the positions
	factor := indexes[0]
	for _, i := range indexes[1:] {
		factor = gcd(factor, i)
	}
	// is every position separated by this divisor? If so, it's regular
	for index := 1; index <= len(indexes); index++ {
		if !containsInt(indexes, index*factor) {
			return 0
		}
	}
	return factor
}

// parseInteger implements the $parseInteger function.
func parseInteger(focus *Focus, args []Value) (Value, error) {
	value := argAt(args, 0)
	if isUndefined(value) {
		return Undefined{}, nil
	}
	format, err := analyseIntegerPicture(argAt(args, 1))
	if err != nil {
		return nil, err
	}
	matcher, err := generateIntegerRegex(format)
	if err != nil {
		return nil, err
	}
	return matcher.parse(value.(string)), nil
}

// integerMatcher matches the strings that an integer picture accepts.
type integerMatcher struct {
	regex  *regexp.Regexp
	format *integerFormat
}

// parse converts a value to a number.
func (m *integerMatcher) parse(value string) float64 {
	format := m.format
	switch format.primary {
	case formatLetters:
		aChar := 'a'
		if format.cas == caseUpper {
			aChar = 'A'
		}
		return lettersToDecimal(value, aChar)
	case formatRoman:
		if format.cas == caseUpper {
			return romanToDecimal(value)
		}
		return romanToDecimal(strings.ToUpper(value))
	case formatWords:
		return wordsToNumber(strings.ToLower(value))
	case formatDecimal:
		digits := value
		if format.ordinal {
			// strip off the suffix
			digits = value[:len(value)-2]
		}
		// strip out the separators
		if format.regular {
			digits = strings.ReplaceAll(digits, ",", "")
		} else {
			for _, sep := range format.grouping {
				digits = strings.ReplaceAll(digits, sep.character, "")
			}
		}
		if format.zeroCode != 0x30 {
			// apply the offset
			var sb strings.Builder
			for _, r := range digits {
				sb.WriteString(string(rune(int(r) - format.zeroCode + 0x30)))
			}
			digits = sb.String()
		}
		return jsParseFloat(digits)
	}
	return 0
}

// generateIntegerRegex builds the matcher for an analysed integer picture.
func generateIntegerRegex(format *integerFormat) (*integerMatcher, error) {
	switch format.primary {
	case formatLetters:
		chars := "[a-z]+"
		if format.cas == caseUpper {
			chars = "[A-Z]+"
		}
		return compileIntegerMatcher(format, "^"+chars+"$")
	case formatRoman:
		chars := "[mdclxvi]+"
		if format.cas == caseUpper {
			chars = "[MDCLXVI]+"
		}
		return compileIntegerMatcher(format, "^"+chars+"$")
	case formatWords:
		alternatives := make([]string, 0, len(wordValues)+2)
		for word := range wordValues {
			alternatives = append(alternatives, regexp.QuoteMeta(word))
		}
		alternatives = append(alternatives, "and", `[\-, ]`)
		return compileIntegerMatcher(format, "^(?:"+strings.Join(alternatives, "|")+")+$")
	case formatDecimal:
		regex := "[0-9]"
		if format.parseWidth > 0 {
			regex += "{" + strconv.Itoa(format.parseWidth) + "}"
		} else {
			regex += "+"
		}
		if format.ordinal {
			regex += "(?:th|st|nd|rd)"
		}
		return compileIntegerMatcher(format, "^"+regex+"$")
	}
	err := newError("D3130")
	err.set("value", format.token)
	return nil, err
}

// compileIntegerMatcher compiles the regular expression of an integer matcher.
func compileIntegerMatcher(format *integerFormat, pattern string) (*integerMatcher, error) {
	regex, err := regexp.Compile(pattern)
	if err != nil {
		return nil, newHostError(err)
	}
	return &integerMatcher{regex: regex, format: format}, nil
}
