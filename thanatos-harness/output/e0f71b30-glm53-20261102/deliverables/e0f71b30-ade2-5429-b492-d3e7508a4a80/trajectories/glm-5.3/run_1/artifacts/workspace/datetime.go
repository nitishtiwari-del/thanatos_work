package jsonata

import (
	"math"
	"strings"
)

// This file implements the date and time functions: formatting and parsing
// integers in the ways that the XPath functions and operators specification
// defines, and formatting and parsing timestamps.

var few = []string{"Zero", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten",
	"Eleven", "Twelve", "Thirteen", "Fourteen", "Fifteen", "Sixteen", "Seventeen", "Eighteen", "Nineteen"}

var ordinals = []string{"Zeroth", "First", "Second", "Third", "Fourth", "Fifth", "Sixth", "Seventh", "Eighth", "Ninth", "Tenth",
	"Eleventh", "Twelfth", "Thirteenth", "Fourteenth", "Fifteenth", "Sixteenth", "Seventeenth", "Eighteenth", "Nineteenth"}

var decades = []string{"Twenty", "Thirty", "Forty", "Fifty", "Sixty", "Seventy", "Eighty", "Ninety", "Hundred"}

var magnitudes = []string{"Thousand", "Million", "Billion", "Trillion"}

// numberToWords converts a number into English words.
func numberToWords(value float64, ordinal bool) string {
	return wordsLookup(value, false, ordinal)
}

// wordsLookup is the recursive part of numberToWords.
func wordsLookup(num float64, prev bool, ord bool) string {
	var words string
	if num <= 19 {
		if ord {
			words = ordinals[int(num)]
		} else {
			words = few[int(num)]
		}
		if prev {
			words = " and " + words
		}
	} else if num < 100 {
		tens := math.Floor(num / 10)
		remainder := math.Mod(num, 10)
		words = decades[int(tens)-2]
		if prev {
			words = " and " + words
		}
		if remainder > 0 {
			words += "-" + wordsLookup(remainder, false, ord)
		} else if ord {
			words = words[:len(words)-1] + "ieth"
		}
	} else if num < 1000 {
		hundreds := math.Floor(num / 100)
		remainder := math.Mod(num, 100)
		if prev {
			words = ", "
		}
		words += few[int(hundreds)] + " Hundred"
		if remainder > 0 {
			words += wordsLookup(remainder, true, ord)
		} else if ord {
			words += "th"
		}
	} else {
		mag := math.Floor(math.Log10(num) / 3)
		if mag > float64(len(magnitudes)) {
			// the largest word
			mag = float64(len(magnitudes))
		}
		factor := math.Pow(10, mag*3)
		mant := math.Floor(num / factor)
		remainder := num - jsMul(mant, factor)
		if prev {
			words = ", "
		}
		words += wordsLookup(mant, false, false) + " " + magnitudes[int(mag)-1]
		if remainder > 0 {
			words += wordsLookup(remainder, true, ord)
		} else if ord {
			words += "th"
		}
	}
	return words
}

// wordValues maps the English words for numbers to their values.
var wordValues = func() map[string]float64 {
	values := map[string]float64{}
	for index, word := range few {
		values[strings.ToLower(word)] = float64(index)
	}
	for index, word := range ordinals {
		values[strings.ToLower(word)] = float64(index)
	}
	for index, word := range decades {
		lword := strings.ToLower(word)
		values[lword] = float64((index + 2) * 10)
		values[lword[:len(word)-1]+"ieth"] = values[lword]
	}
	values["hundredth"] = 100
	for index, word := range magnitudes {
		lword := strings.ToLower(word)
		val := math.Pow(10, float64((index+1)*3))
		values[lword] = val
		values[lword+"th"] = val
	}
	return values
}()

// wordsToNumber converts a number written in English words to a value.
func wordsToNumber(text string) float64 {
	parts := wordsSplitPattern.Split(text, -1)
	segs := []float64{0}
	for _, part := range parts {
		value, ok := wordValues[part]
		if !ok {
			value = math.NaN()
		}
		if value < 100 {
			top := segs[len(segs)-1]
			segs = segs[:len(segs)-1]
			if top >= 1000 {
				segs = append(segs, top)
				top = 0
			}
			segs = append(segs, top+value)
		} else {
			segs[len(segs)-1] = segs[len(segs)-1] * value
		}
	}
	result := 0.0
	for _, seg := range segs {
		result += seg
	}
	return result
}

// wordsSplitPattern splits a number written in words into its parts.
var wordsSplitPattern = mustCompileRegex(`,\s|\sand\s|[\s\-]`, "")

// romanNumerals pairs values with their numerals.
var romanNumerals = []struct {
	value   float64
	numeral string
}{
	{1000, "m"}, {900, "cm"}, {500, "d"}, {400, "cd"}, {100, "c"},
	{90, "xc"}, {50, "l"}, {40, "xl"}, {10, "x"}, {9, "ix"}, {5, "v"}, {4, "iv"}, {1, "i"},
}

// romanValues maps numeral characters to their values.
var romanValues = map[rune]float64{'M': 1000, 'D': 500, 'C': 100, 'L': 50, 'X': 10, 'V': 5, 'I': 1}

// decimalToRoman converts a number to roman numerals.
func decimalToRoman(value float64) string {
	for _, numeral := range romanNumerals {
		if value >= numeral.value {
			return numeral.numeral + decimalToRoman(value-numeral.value)
		}
	}
	return ""
}

// romanToDecimal converts roman numerals to a number.
func romanToDecimal(roman string) float64 {
	decimal := 0.0
	max := 1.0
	for i := len(roman) - 1; i >= 0; i-- {
		value := romanValues[rune(roman[i])]
		if value < max {
			decimal -= value
		} else {
			max = value
			decimal += value
		}
	}
	return decimal
}

// decimalToLetters converts a number to spreadsheet style letters.
func decimalToLetters(value float64, aChar rune) string {
	var letters []rune
	aCode := aChar
	for value > 0 {
		letters = append([]rune{rune(math.Mod(value-1, 26)) + aCode}, letters...)
		value = math.Floor((value - 1) / 26)
	}
	return string(letters)
}

// lettersToDecimal converts spreadsheet style letters to a number.
func lettersToDecimal(letters string, aChar rune) float64 {
	aCode := aChar
	decimal := 0.0
	for i := 0; i < len(letters); i++ {
		decimal += (float64(rune(letters[len(letters)-i-1])) - float64(aCode) + 1) * math.Pow(26, float64(i))
	}
	return decimal
}

// integer formats name the primary ways of formatting an integer.
const (
	formatDecimal  = "decimal"
	formatLetters  = "letters"
	formatRoman    = "roman"
	formatWords    = "words"
	formatSequence = "sequence"
)

// case names the ways that a format can change the case of its output.
const (
	caseUpper = "upper"
	caseLower = "lower"
	caseTitle = "title"
)

// groupingSeparator is one separator in a decimal digit pattern.
type groupingSeparator struct {
	position  int
	character string
}

// integerFormat is the analysed form of an integer picture string.
type integerFormat struct {
	primary            string
	tcase              string
	ordinal            bool
	zeroCode           int
	mandatoryDigits    int
	optionalDigits     int
	groupingSeparators []groupingSeparator
	regular            bool
	regularPosition    int
	regularCharacter   string
	parseWidth         int
	token              string
}

// formatInteger formats an integer as specified by the picture string.
func formatInteger(value float64, picture string) (string, error) {
	value = math.Floor(value)
	format, err := analyseIntegerPicture(picture)
	if err != nil {
		return "", err
	}
	return formatIntegerValue(value, format)
}

// formatIntegerValue formats an integer using an analysed picture.
func formatIntegerValue(value float64, format *integerFormat) (string, error) {
	var formattedInteger string
	negative := value < 0
	value = math.Abs(value)
	switch format.primary {
	case formatLetters:
		aChar := 'a'
		if format.tcase == caseUpper {
			aChar = 'A'
		}
		formattedInteger = decimalToLetters(value, aChar)
	case formatRoman:
		formattedInteger = decimalToRoman(value)
		if format.tcase == caseUpper {
			formattedInteger = strings.ToUpper(formattedInteger)
		}
	case formatWords:
		formattedInteger = numberToWords(value, format.ordinal)
		if format.tcase == caseUpper {
			formattedInteger = strings.ToUpper(formattedInteger)
		} else if format.tcase == caseLower {
			formattedInteger = strings.ToLower(formattedInteger)
		}
	case formatDecimal:
		formattedInteger = jsNumberToString(value)
		padLength := format.mandatoryDigits - jsLength(formattedInteger)
		if padLength > 0 {
			formattedInteger = strings.Repeat("0", padLength) + formattedInteger
		}
		if format.zeroCode != 0x30 {
			var out strings.Builder
			for _, code := range codePoints(formattedInteger) {
				out.WriteRune(code + rune(format.zeroCode) - 0x30)
			}
			formattedInteger = out.String()
		}
		// insert the grouping-separator-signs, if any
		if format.regular {
			n := (jsLength(formattedInteger) - 1) / format.regularPosition
			for ii := n; ii > 0; ii-- {
				pos := jsLength(formattedInteger) - ii*format.regularPosition
				formattedInteger = jsSubstring(formattedInteger, 0, pos) + format.regularCharacter + jsSubstring(formattedInteger, pos, jsLength(formattedInteger))
			}
		} else {
			for ii := len(format.groupingSeparators) - 1; ii >= 0; ii-- {
				separator := format.groupingSeparators[ii]
				pos := jsLength(formattedInteger) - separator.position
				formattedInteger = jsSubstring(formattedInteger, 0, pos) + separator.character + jsSubstring(formattedInteger, pos, jsLength(formattedInteger))
			}
		}
		if format.ordinal {
			suffix123 := map[string]string{"1": "st", "2": "nd", "3": "rd"}
			lastDigit := jsCharAt(formattedInteger, jsLength(formattedInteger)-1)
			suffix := suffix123[lastDigit]
			if suffix == "" || (jsLength(formattedInteger) > 1 && jsCharAt(formattedInteger, jsLength(formattedInteger)-2) == "1") {
				suffix = "th"
			}
			formattedInteger = formattedInteger + suffix
		}
	case formatSequence:
		return "", &Error{Code: "D3130", Value: Str(format.token)}
	}
	if negative {
		formattedInteger = "-" + formattedInteger
	}
	return formattedInteger, nil
}

// decimalGroups lists the code points at which the Unicode decimal digit
// families begin.
var decimalGroups = []int{0x30, 0x0660, 0x06F0, 0x07C0, 0x0966, 0x09E6, 0x0A66, 0x0AE6, 0x0B66, 0x0BE6, 0x0C66, 0x0CE6, 0x0D66, 0x0DE6, 0x0E50, 0x0ED0, 0x0F20, 0x1040, 0x1090, 0x17E0, 0x1810, 0x1946, 0x19D0, 0x1A80, 0x1A90, 0x1B50, 0x1BB0, 0x1C40, 0x1C50, 0xA620, 0xA8D0, 0xA900, 0xA9D0, 0xA9F0, 0xAA50, 0xABF0, 0xFF10}

// analyseIntegerPicture analyses an integer picture string.
func analyseIntegerPicture(picture string) (*integerFormat, error) {
	format := &integerFormat{primary: formatDecimal, tcase: caseLower}
	var primaryFormat, formatModifier string
	semicolon := strings.LastIndex(picture, ";")
	if semicolon == -1 {
		primaryFormat = picture
	} else {
		primaryFormat = picture[:semicolon]
		formatModifier = picture[semicolon+1:]
		if len(formatModifier) > 0 && formatModifier[0] == 'o' {
			format.ordinal = true
		}
	}
	switch primaryFormat {
	case "A":
		format.tcase = caseUpper
		fallthrough
	case "a":
		format.primary = formatLetters
	case "I":
		format.tcase = caseUpper
		fallthrough
	case "i":
		format.primary = formatRoman
	case "W":
		format.tcase = caseUpper
		format.primary = formatWords
	case "Ww":
		format.tcase = caseTitle
		format.primary = formatWords
	case "w":
		format.primary = formatWords
	default:
		// this is a decimal-digit-pattern if it contains a decimal digit
		// (from any unicode decimal digit group)
		var zeroCode = -1
		mandatoryDigits := 0
		optionalDigits := 0
		var groupingSeparators []groupingSeparator
		separatorPosition := 0
		// reverse the array to determine positions of grouping-separator-signs
		formatCodepoints := codePoints(primaryFormat)
		for ii := len(formatCodepoints) - 1; ii >= 0; ii-- {
			codePoint := formatCodepoints[ii]
			// step though each char in the picture to determine the digit group
			digit := false
			for _, group := range decimalGroups {
				if codePoint >= rune(group) && codePoint <= rune(group+9) {
					// codepoint is part of this decimal group
					digit = true
					mandatoryDigits++
					separatorPosition++
					if zeroCode == -1 {
						zeroCode = group
					} else if group != zeroCode {
						// error! different decimal groups in the same pattern
						return nil, &Error{Code: "D3131"}
					}
					break
				}
			}
			if !digit {
				if codePoint == 0x23 { // # - optional-digit-sign
					separatorPosition++
					optionalDigits++
				} else {
					// neither a decimal-digit-sign nor optional-digit-sign, assume it is a grouping-separator-sign
					groupingSeparators = append(groupingSeparators, groupingSeparator{
						position:  separatorPosition,
						character: string(codePoint),
					})
				}
			}
		}
		if mandatoryDigits > 0 {
			format.primary = formatDecimal
			// the decimal digit family (codepoint offset)
			format.zeroCode = zeroCode
			// the number of mandatory digits
			format.mandatoryDigits = mandatoryDigits
			// the number of optional digits
			format.optionalDigits = optionalDigits
			// are the grouping-separator-signs 'regular'?
			regular := regularRepeat(groupingSeparators)
			if regular > 0 {
				format.regular = true
				format.regularPosition = regular
				format.regularCharacter = groupingSeparators[0].character
			} else {
				format.regular = false
				format.groupingSeparators = groupingSeparators
			}
		} else {
			// this is a 'numbering sequence' which the spec says is
			// implementation-defined; this implementation doesn't support any
			// numbering sequences at the moment.
			format.primary = formatSequence
			format.token = primaryFormat
		}
	}
	return format, nil
}

// regularRepeat reports the interval at which grouping separators repeat, or
// zero when they are not regular.
func regularRepeat(separators []groupingSeparator) int {
	// is there at least one separator?
	if len(separators) == 0 {
		return 0
	}
	// are all the characters the same?
	sepChar := separators[0].character
	for ii := 1; ii < len(separators); ii++ {
		if separators[ii].character != sepChar {
			return 0
		}
	}
	// are they equally spaced?
	indexes := make([]int, len(separators))
	for ii, separator := range separators {
		indexes[ii] = separator.position
	}
	// find the greatest common divisor of all the positions
	factor := indexes[0]
	for _, index := range indexes[1:] {
		factor = gcd(factor, index)
	}
	// is every position separated by this divisor? If so, it's regular
	for index := 1; index <= len(indexes); index++ {
		if !containsInt(indexes, index*factor) {
			return 0
		}
	}
	return factor
}

// gcd returns the greatest common divisor of two numbers.
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// containsInt reports whether a slice of ints holds a value.
func containsInt(values []int, v int) bool {
	for _, value := range values {
		if value == v {
			return true
		}
	}
	return false
}

// defaultPresentationModifiers maps a component specifier to the default
// presentation modifier.
var defaultPresentationModifiers = map[string]string{
	"Y": "1", "M": "1", "D": "1", "d": "1", "F": "n", "W": "1", "w": "1",
	"X": "1", "x": "1", "H": "1", "h": "1", "P": "n", "m": "01", "s": "01",
	"f": "1", "Z": "01:01", "z": "01:01", "C": "n", "E": "n",
}

// markerPart is one part of a date time picture: a literal or a variable
// marker.
type markerPart struct {
	isLiteral     bool
	literal       string
	component     string
	pres1         string
	pres2         string
	ordinal       bool
	names         string
	widthMin      int
	widthMax      int
	hasWidth      bool
	hasWidthMin   bool
	hasWidthMax   bool
	integerFormat *integerFormat
	n             int
}

// dateTimeFormat is the analysed form of a date time picture string.
type dateTimeFormat struct {
	parts []markerPart
}

// analyseDateTimePicture analyses a date time picture string.
func analyseDateTimePicture(picture string) (*dateTimeFormat, error) {
	spec := []markerPart{}
	addLiteral := func(start, end int) {
		if end > start {
			literal := jsSubstring(picture, start, end)
			// replace any doubled ]] with single ]
			literal = strings.ReplaceAll(literal, "]]", "]")
			spec = append(spec, markerPart{isLiteral: true, literal: literal})
		}
	}
	start := 0
	pos := 0
	for pos < jsLength(picture) {
		if jsCharAt(picture, pos) == "[" {
			// check it's not a doubled [[
			if jsCharAt(picture, pos+1) == "[" {
				// literal [
				addLiteral(start, pos)
				spec = append(spec, markerPart{isLiteral: true, literal: "["})
				pos += 2
				start = pos
				continue
			}
			// start of variable marker; push the string literal (if there is
			// one) onto the array
			addLiteral(start, pos)
			start = pos
			// search forward to closing ]
			pos = jsIndexOf(picture, "]", start)
			if pos == -1 {
				// error - no closing bracket
				return nil, &Error{Code: "D3135"}
			}
			marker := jsSubstring(picture, start+1, pos)
			// whitespace within a variable marker is ignored (i.e. remove it)
			marker = whitespacePattern.ReplaceAllString(marker, "")
			def := markerPart{component: jsCharAt(marker, 0)}
			comma := strings.LastIndex(marker, ",")
			var presMod string
			if comma != -1 {
				// §9.8.4.2 The Width Modifier
				widthMod := jsSubstring(marker, comma+1, jsLength(marker))
				dash := jsIndexOf(widthMod, "-", 0)
				var min, max string
				if dash == -1 {
					min = widthMod
					max = ""
				} else {
					min = jsSubstring(widthMod, 0, dash)
					max = jsSubstring(widthMod, dash+1, jsLength(widthMod))
				}
				def.hasWidth = true
				def.widthMin = parseWidth(min)
				def.hasWidthMin = min != "" && min != "*"
				def.widthMax = parseWidth(max)
				def.hasWidthMax = max != "" && max != "*"
				presMod = jsSubstring(marker, 1, comma)
			} else {
				presMod = jsSubstring(marker, 1, jsLength(marker))
			}
			if jsLength(presMod) == 1 {
				// first presentation modifier
				def.pres1 = presMod
			} else if jsLength(presMod) > 1 {
				lastChar := jsCharAt(presMod, jsLength(presMod)-1)
				if strings.Contains("atco", lastChar) {
					def.pres2 = lastChar
					if lastChar == "o" {
						def.ordinal = true
					}
					// 'c' means 'cardinal' and is the default (i.e. not 'ordinal')
					// 'a' & 't' are ignored (not sure of their relevance to English numbering)
					def.pres1 = jsSubstring(presMod, 0, jsLength(presMod)-1)
				} else {
					def.pres1 = presMod
				}
			} else {
				// no presentation modifier specified - apply the default
				def.pres1 = defaultPresentationModifiers[def.component]
			}
			if def.pres1 == "" {
				// unknown component specifier
				return nil, &Error{Code: "D3132", Value: Str(def.component)}
			}
			if len(def.pres1) > 0 && def.pres1[0] == 'n' {
				def.names = caseLower
			} else if len(def.pres1) > 0 && def.pres1[0] == 'N' {
				if len(def.pres1) > 1 && def.pres1[1] == 'n' {
					def.names = caseTitle
				} else {
					def.names = caseUpper
				}
			} else if strings.Contains("YMDdFWwXxHhmsf", def.component) {
				integerPattern := def.pres1
				if def.pres2 != "" {
					integerPattern += ";" + def.pres2
				}
				intFormat, err := analyseIntegerPicture(integerPattern)
				if err != nil {
					return nil, err
				}
				def.integerFormat = intFormat
				if def.hasWidthMin {
					if def.integerFormat.mandatoryDigits < def.widthMin {
						def.integerFormat.mandatoryDigits = def.widthMin
					}
				}
				if def.component == "Y" {
					// §9.8.4.4
					def.n = -1
					if def.hasWidthMax {
						def.n = def.widthMax
						def.integerFormat.mandatoryDigits = def.n
					} else {
						w := def.integerFormat.mandatoryDigits + def.integerFormat.optionalDigits
						if w >= 2 {
							def.n = w
						}
					}
				}
				// if the previous part is also an integer with no intervening
				// markup, then its width for parsing must be precisely defined
				if len(spec) > 0 && spec[len(spec)-1].integerFormat != nil {
					spec[len(spec)-1].integerFormat.parseWidth = spec[len(spec)-1].integerFormat.mandatoryDigits
				}
			}
			if def.component == "Z" || def.component == "z" {
				intFormat, err := analyseIntegerPicture(def.pres1)
				if err != nil {
					return nil, err
				}
				def.integerFormat = intFormat
			}
			spec = append(spec, def)
			start = pos + 1
		}
		pos++
	}
	addLiteral(start, jsLength(picture))
	return &dateTimeFormat{parts: spec}, nil
}

// whitespacePattern matches the whitespace inside a variable marker.
var whitespacePattern = mustCompileRegex(`\s+`, "")

// parseWidth parses one half of a width modifier.
func parseWidth(wm string) int {
	if wm == "" || wm == "*" {
		return 0
	}
	n, _ := jsParseInt(wm)
	return int(n)
}

// dayNames and monthNames name the days and the months.
var dayNames = []string{"", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

var monthNames = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}

const millisInADay = 1000 * 60 * 60 * 24

// yearMonth identifies a year and a month.
type yearMonth struct {
	year  int
	month int
}

func (ym yearMonth) nextMonth() yearMonth {
	if ym.month == 11 {
		return yearMonth{year: ym.year + 1, month: 0}
	}
	return yearMonth{year: ym.year, month: ym.month + 1}
}

func (ym yearMonth) previousMonth() yearMonth {
	if ym.month == 0 {
		return yearMonth{year: ym.year - 1, month: 11}
	}
	return yearMonth{year: ym.year, month: ym.month - 1}
}

func (ym yearMonth) nextYear() yearMonth {
	return yearMonth{year: ym.year + 1, month: ym.month}
}

func (ym yearMonth) previousYear() yearMonth {
	return yearMonth{year: ym.year - 1, month: ym.month}
}

// startOfFirstWeek returns the millis for the start of the first week of the
// year or month, which ISO 8601 defines as the week containing the first
// Thursday.
func startOfFirstWeek(ym yearMonth) float64 {
	// millis for given 1st of the month of that year (at 00:00 UTC)
	jan1 := dateUTC(ym.year, ym.month, 1, 0, 0, 0, 0)
	dayOfJan1 := jsDateWeekday(jan1)
	if dayOfJan1 == 0 {
		dayOfJan1 = 7
	}
	// if the 1st is Fri, Sat or Sun, then add the number of days (in millis)
	// to get the start of week 1
	if dayOfJan1 > 4 {
		return jan1 + float64(8-dayOfJan1)*millisInADay
	}
	return jan1 - float64(dayOfJan1-1)*millisInADay
}

// dateUTC builds the epoch millis that Date.UTC returns for the given
// components, which are normalised the same way.
func dateUTC(year, month, day, hours, minutes, seconds, millis int) float64 {
	if year >= 0 && year <= 99 {
		// JavaScript maps a two-digit year into the 20th century
		year += 1900
	}
	return float64(timeDateUTC(year, month, day, hours, minutes, seconds, millis))
}

// timeDateUTC is dateUTC returning an integer.
func timeDateUTC(year, month, day, hours, minutes, seconds, millis int) int64 {
	t := timeDate(year, month, day, hours, minutes, seconds, millis)
	return t
}

// jsDateWeekday returns the day of the week, 0 for Sunday.
func jsDateWeekday(millis float64) int {
	return dateFromMillis(millis).WeekdayIndex()
}

// dateFromMillis builds a time value from epoch millis.
func dateFromMillis(millis float64) jsDate {
	if isNaN(millis) {
		return nanDate()
	}
	sec := math.Trunc(millis / 1000)
	return jsDateFromUnix(int64(sec), int64(millis-sec*1000))
}

// getDateTimeFragment extracts one component of a date.
func getDateTimeFragment(date jsDate, component string) Value {
	if component == "P" {
		// the am/pm marker is the only component that is never a number
		if date.UTCHours() >= 12 {
			return Str("pm")
		}
		return Str("am")
	}
	if date.nan {
		// every other component of an invalid date is NaN
		return Num(math.NaN())
	}
	switch component {
	case "Y": // year
		return Num(float64(date.UTCFullYear()))
	case "M": // month in year
		return Num(float64(date.UTCMonth() + 1))
	case "D": // day in month
		return Num(float64(date.UTCDate()))
	case "d": // day in year
		// millis for given date (at 00:00 UTC)
		today := dateUTC(date.UTCFullYear(), date.UTCMonth(), date.UTCDate(), 0, 0, 0, 0)
		// millis for given 1st Jan of that year (at 00:00 UTC)
		firstJan := dateUTC(date.UTCFullYear(), 0, 1, 0, 0, 0, 0)
		return Num((today-firstJan)/millisInADay + 1)
	case "F": // day of week
		componentValue := float64(date.WeekdayIndex())
		if componentValue == 0 {
			// ISO 8601 defines days 1-7: Mon-Sun
			componentValue = 7
		}
		return Num(componentValue)
	case "W": // week in year
		thisYear := yearMonth{year: date.UTCFullYear(), month: 0}
		startOfWeek1 := startOfFirstWeek(thisYear)
		today := dateUTC(thisYear.year, date.UTCMonth(), date.UTCDate(), 0, 0, 0, 0)
		week := deltaWeeks(startOfWeek1, today)
		if week > 52 {
			// might be first week of the following year
			startOfFollowingYear := startOfFirstWeek(thisYear.nextYear())
			if today >= startOfFollowingYear {
				week = 1
			}
		} else if week < 1 {
			// must be end of the previous year
			startOfPreviousYear := startOfFirstWeek(thisYear.previousYear())
			week = deltaWeeks(startOfPreviousYear, today)
		}
		return Num(math.Floor(week))
	case "w": // week in month
		thisMonth := yearMonth{year: date.UTCFullYear(), month: date.UTCMonth()}
		startOfWeek1 := startOfFirstWeek(thisMonth)
		today := dateUTC(thisMonth.year, thisMonth.month, date.UTCDate(), 0, 0, 0, 0)
		week := deltaWeeks(startOfWeek1, today)
		if week > 4 {
			// might be first week of the following month
			startOfFollowingMonth := startOfFirstWeek(thisMonth.nextMonth())
			if today >= startOfFollowingMonth {
				week = 1
			}
		} else if week < 1 {
			// must be end of the previous month
			startOfPreviousMonth := startOfFirstWeek(thisMonth.previousMonth())
			week = deltaWeeks(startOfPreviousMonth, today)
		}
		return Num(math.Floor(week))
	case "X": // ISO week-numbering year
		thisYear := yearMonth{year: date.UTCFullYear(), month: 0}
		startOfISOYear := startOfFirstWeek(thisYear)
		endOfISOYear := startOfFirstWeek(thisYear.nextYear())
		now := date.Millis()
		if now < startOfISOYear {
			return Num(float64(thisYear.year - 1))
		} else if now >= endOfISOYear {
			return Num(float64(thisYear.year + 1))
		}
		return Num(float64(thisYear.year))
	case "x": // ISO week-numbering month
		thisMonth := yearMonth{year: date.UTCFullYear(), month: date.UTCMonth()}
		startOfISOMonth := startOfFirstWeek(thisMonth)
		nextMonth := thisMonth.nextMonth()
		endOfISOMonth := startOfFirstWeek(nextMonth)
		now := date.Millis()
		if now < startOfISOMonth {
			return Num(float64(thisMonth.previousMonth().month + 1))
		} else if now >= endOfISOMonth {
			return Num(float64(nextMonth.month + 1))
		}
		return Num(float64(thisMonth.month + 1))
	case "H": // hour in day (24 hours)
		return Num(float64(date.UTCHours()))
	case "h": // hour in half-day (12 hours)
		h := float64(date.UTCHours())
		h = math.Mod(h, 12)
		if h == 0 {
			h = 12
		}
		return Num(h)
	case "m": // minute in hour
		return Num(float64(date.UTCMinutes()))
	case "s": // second in minute
		return Num(float64(date.UTCSeconds()))
	case "f": // fractional seconds
		return Num(float64(date.UTCMilliseconds()))
	case "Z", "z":
		// since the date object is constructed from epoch millis, the TZ
		// component is always UTC.
		return Undefined()
	case "C": // calendar name
		return Str("ISO")
	case "E": // era
		return Str("ISO")
	}
	return Undefined()
}

// deltaWeeks returns the week number for a day, given the start of its first
// week.
func deltaWeeks(start, end float64) float64 {
	return (end-start)/(millisInADay*7) + 1
}

// iso8601Spec is the analysed default ISO 8601 picture.
var iso8601Spec = func() *dateTimeFormat {
	spec, err := analyseDateTimePicture("[Y0001]-[M01]-[D01]T[H01]:[m01]:[s01].[f001][Z01:01t]")
	if err != nil {
		panic("jsonata: invalid ISO 8601 picture")
	}
	return spec
}()

// formatDateTime formats a timestamp as specified by the picture string.
func formatDateTime(millis float64, picture Value, timezone Value) (string, error) {
	offsetHours := 0.0
	offsetMinutes := 0.0
	if !timezone.IsUndefined() {
		// parse the hour and minute offsets
		// assume for now the format supplied is +hhmm
		offset, ok := jsParseInt(timezone.S)
		if !ok {
			offset = math.NaN()
		}
		offsetHours = math.Floor(offset / 100)
		offsetMinutes = math.Mod(offset, 100)
	}
	formatComponent := func(date jsDate, markerSpec *markerPart) (string, error) {
		componentValue := getDateTimeFragment(date, markerSpec.component)
		// §9.8.4.3 Formatting Integer-Valued Date/Time Components
		if strings.Contains("YMDdFWwXxHhms", markerSpec.component) {
			if markerSpec.component == "Y" && markerSpec.n != -1 {
				// §9.8.4.4 Formatting the Year Component
				componentValue = Num(math.Mod(componentValue.N, math.Pow(10, float64(markerSpec.n))))
			}
			if markerSpec.names != "" {
				if markerSpec.component == "M" || markerSpec.component == "x" {
					componentValue = Str(monthNames[int(componentValue.N)-1])
				} else if markerSpec.component == "F" {
					componentValue = Str(dayNames[int(componentValue.N)])
				} else {
					return "", &Error{Code: "D3133", Value: Str(markerSpec.component)}
				}
				if markerSpec.names == caseUpper {
					componentValue = Str(strings.ToUpper(componentValue.S))
				} else if markerSpec.names == caseLower {
					componentValue = Str(strings.ToLower(componentValue.S))
				}
				if markerSpec.hasWidth && markerSpec.hasWidthMax && jsLength(componentValue.S) > markerSpec.widthMax {
					componentValue = Str(jsSubstring(componentValue.S, 0, markerSpec.widthMax))
				}
			} else {
				s, err := formatIntegerValue(componentValue.N, markerSpec.integerFormat)
				if err != nil {
					return "", err
				}
				return s, nil
			}
			return componentValue.S, nil
		} else if markerSpec.component == "f" {
			// §9.8.4.5 Formatting Fractional Seconds
			return formatIntegerValue(componentValue.N, markerSpec.integerFormat)
		} else if markerSpec.component == "Z" || markerSpec.component == "z" {
			// §9.8.4.6 Formatting timezones
			offset := offsetHours*100 + offsetMinutes
			var component string
			if markerSpec.integerFormat.regular {
				component, _ = formatIntegerValue(offset, markerSpec.integerFormat)
			} else {
				// the number of digits is undefined when the picture is not a
				// decimal-digit pattern, in which case none of the widths below
				// apply
				numDigits := -1
				if markerSpec.integerFormat.primary == formatDecimal {
					numDigits = markerSpec.integerFormat.mandatoryDigits
				}
				if numDigits == 1 || numDigits == 2 {
					component, _ = formatIntegerValue(offsetHours, markerSpec.integerFormat)
					if offsetMinutes != 0 {
						s, _ := formatInteger(offsetMinutes, "00")
						component += ":" + s
					}
				} else if numDigits == 3 || numDigits == 4 {
					component, _ = formatIntegerValue(offset, markerSpec.integerFormat)
				} else {
					var value Value
					if numDigits >= 0 {
						value = Num(float64(numDigits))
					}
					return "", &Error{Code: "D3134", Value: value}
				}
			}
			if offset >= 0 {
				component = "+" + component
			}
			if markerSpec.component == "z" {
				component = "GMT" + component
			}
			if offset == 0 && markerSpec.pres2 == "t" {
				component = "Z"
			}
			return component, nil
		} else if markerSpec.component == "P" {
			// §9.8.4.7 Formatting Other Components
			// getDateTimeFragment() always returns am/pm lower case so check
			// for UPPER here
			if markerSpec.names == caseUpper {
				return strings.ToUpper(componentValue.S), nil
			}
			return componentValue.S, nil
		}
		// any other component, such as the calendar or era name, is
		// formatted as its value
		return componentValue.S, nil
	}
	var formatSpec *dateTimeFormat
	if picture.IsUndefined() {
		// default to ISO 8601 format
		formatSpec = iso8601Spec
	} else {
		spec, err := analyseDateTimePicture(picture.S)
		if err != nil {
			return "", err
		}
		formatSpec = spec
	}
	offsetMillis := (60*offsetHours + offsetMinutes) * 60 * 1000
	dateTime := dateFromMillis(millis + offsetMillis)
	var result strings.Builder
	for i := range formatSpec.parts {
		part := &formatSpec.parts[i]
		if part.isLiteral {
			result.WriteString(part.literal)
		} else {
			s, err := formatComponent(dateTime, part)
			if err != nil {
				return "", err
			}
			result.WriteString(s)
		}
	}
	return result.String(), nil
}

// matchPart is one part of the matcher that a format generates: a regex and
// a way to parse what it matched. For a date time format, parts holds the
// matcher for each part of the picture.
type matchPart struct {
	regex     string
	component string
	parts     []*matchPart
	parse     func(value string) (float64, bool)
}

// generateRegex builds the matcher for an analysed format.
func generateRegex(formatSpec interface{}) (*matchPart, error) {
	switch spec := formatSpec.(type) {
	case *dateTimeFormat:
		matcher := &matchPart{regex: ""}
		parts := make([]*matchPart, 0, len(spec.parts))
		for i := range spec.parts {
			part := &spec.parts[i]
			res := &matchPart{component: part.component}
			switch {
			case part.isLiteral:
				res.regex = escapeRegex(part.literal)
			case part.component == "Z" || part.component == "z":
				// timezone
				var separator string
				if part.integerFormat.regular {
					separator = part.integerFormat.regularCharacter
				}
				res.regex = ""
				if part.component == "z" {
					res.regex = "GMT"
				}
				res.regex += "[-+][0-9]+"
				if separator != "" {
					res.regex += escapeRegex(separator) + "[0-9]+"
				}
				res.parse = func(value string) (float64, bool) {
					if part.component == "z" {
						// remove the leading GMT
						value = jsSubstring(value, 3, jsLength(value))
					}
					var offsetHours, offsetMinutes float64
					if separator != "" {
						idx := jsIndexOf(value, separator, 0)
						offsetHours = parseLeadingInt(jsSubstring(value, 0, idx))
						offsetMinutes = parseLeadingInt(jsSubstring(value, idx+1, jsLength(value)))
					} else {
						// depends on number of digits
						numdigits := jsLength(value) - 1
						if numdigits <= 2 {
							// just hour offset
							offsetHours = parseLeadingInt(value)
						} else {
							offsetHours = parseLeadingInt(jsSubstring(value, 0, 3))
							offsetMinutes = parseLeadingInt(jsSubstring(value, 3, jsLength(value)))
						}
					}
					return offsetHours*60 + offsetMinutes, true
				}
			case part.component == "f":
				res.regex = "[0-9]+"
				res.parse = func(value string) (float64, bool) {
					f, _ := jsParseFloat("0." + jsSubstring(value, 0, 3))
					return f * 1000, true
				}
			case part.integerFormat != nil:
				sub, err := generateRegex(part.integerFormat)
				if err != nil {
					return nil, err
				}
				res.regex = sub.regex
				res.parse = sub.parse
			default:
				// must be a month or day name
				res.regex = "[a-zA-Z]+"
				lookup := map[string]float64{}
				switch part.component {
				case "M", "x":
					// months
					for index, name := range monthNames {
						if part.hasWidth && part.widthMax > 0 {
							lookup[jsSubstring(name, 0, part.widthMax)] = float64(index + 1)
						} else {
							lookup[name] = float64(index + 1)
						}
					}
				case "F":
					// days
					for index, name := range dayNames {
						if index > 0 {
							if part.hasWidth && part.widthMax > 0 {
								lookup[jsSubstring(name, 0, part.widthMax)] = float64(index)
							} else {
								lookup[name] = float64(index)
							}
						}
					}
				case "P":
					lookup = map[string]float64{"am": 0, "AM": 0, "pm": 1, "PM": 1}
				default:
					// unsupported 'name' option for this component
					return nil, &Error{Code: "D3133", Value: Str(part.component)}
				}
				res.parse = func(value string) (float64, bool) {
					v, ok := lookup[value]
					return v, ok
				}
			}
			res.component = part.component
			parts = append(parts, res)
		}
		matcher.parts = parts
		return matcher, nil
	case *integerFormat:
		matcher := &matchPart{}
		isUpper := spec.tcase == caseUpper
		switch spec.primary {
		case formatLetters:
			if isUpper {
				matcher.regex = "[A-Z]+"
			} else {
				matcher.regex = "[a-z]+"
			}
			aChar := 'a'
			if isUpper {
				aChar = 'A'
			}
			matcher.parse = func(value string) (float64, bool) {
				return lettersToDecimal(value, aChar), true
			}
		case formatRoman:
			if isUpper {
				matcher.regex = "[MDCLXVI]+"
			} else {
				matcher.regex = "[mdclxvi]+"
			}
			matcher.parse = func(value string) (float64, bool) {
				if !isUpper {
					value = jsToUpper(value)
				}
				return romanToDecimal(value), true
			}
		case formatWords:
			// the words that the number words can contain, in the order that
			// the reference implementation collects them
			var keys []string
			for _, word := range few {
				keys = append(keys, strings.ToLower(word))
			}
			for _, word := range ordinals {
				keys = append(keys, strings.ToLower(word))
			}
			for _, word := range decades {
				keys = append(keys, strings.ToLower(word))
				keys = append(keys, strings.ToLower(word[:len(word)-1])+"ieth")
			}
			keys = append(keys, "hundredth")
			for _, word := range magnitudes {
				keys = append(keys, strings.ToLower(word))
				keys = append(keys, strings.ToLower(word)+"th")
			}
			keys = append(keys, "and", "[\\-, ]")
			words := "(?:" + strings.Join(keys, "|") + ")+"
			matcher.regex = words
			matcher.parse = func(value string) (float64, bool) {
				return wordsToNumber(jsToLower(value)), true
			}
		case formatDecimal:
			matcher.regex = "[0-9]"
			if spec.parseWidth > 0 {
				matcher.regex += "{" + itoa(spec.parseWidth) + "}"
			} else {
				matcher.regex += "+"
			}
			if spec.ordinal {
				// ordinals
				matcher.regex += "(?:th|st|nd|rd)"
			}
			matcher.parse = func(value string) (float64, bool) {
				digits := value
				if spec.ordinal {
					// strip off the suffix
					digits = jsSubstring(digits, 0, jsLength(digits)-2)
				}
				// strip out the separators
				if spec.regular {
					digits = strings.ReplaceAll(digits, ",", "")
				} else {
					for _, sep := range spec.groupingSeparators {
						digits = strings.ReplaceAll(digits, sep.character, "")
					}
				}
				if spec.zeroCode != 0x30 {
					// apply offset
					var out strings.Builder
					for _, char := range codePoints(digits) {
						out.WriteRune(char - rune(spec.zeroCode) + 0x30)
					}
					digits = out.String()
				}
				return parseLeadingInt(digits), true
			}
		case formatSequence:
			return nil, &Error{Code: "D3130", Value: Str(spec.token)}
		}
		return matcher, nil
	}
	return nil, &Error{Code: "D3130"}
}

// escapeRegex escapes the characters that a regular expression treats
// specially.
func escapeRegex(s string) string {
	var out strings.Builder
	for _, c := range s {
		if strings.ContainsRune(".*+?^${}()|[]\\", c) {
			out.WriteByte('\\')
		}
		out.WriteRune(c)
	}
	return out.String()
}

// parseLeadingInt parses a leading decimal integer the way parseInt does.
func parseLeadingInt(s string) float64 {
	n, _ := jsParseInt(s)
	return n
}

// parseIntegerFormat parses a string containing an integer as specified by
// the picture string.
func parseIntegerFormat(value string, format *integerFormat) (float64, error) {
	matcher, err := generateRegex(format)
	if err != nil {
		return 0, err
	}
	n, _ := matcher.parse(value)
	return n, nil
}

// parseDateTime parses a string containing a timestamp as specified by the
// picture string, returning the millis since the epoch.
func parseDateTime(focus *Focus, timestamp string, picture string) (Value, error) {
	formatSpec, err := analyseDateTimePicture(picture)
	if err != nil {
		return Undefined(), err
	}
	matchSpec, err := generateRegex(formatSpec)
	if err != nil {
		return Undefined(), err
	}
	var fullRegex strings.Builder
	for i, part := range matchSpec.parts {
		if i > 0 {
			// no separator; the reference implementation joins the parts
			// directly
		}
		fullRegex.WriteString("(" + part.regex + ")")
	}
	full := "^" + fullRegex.String() + "$"
	matcher, err := CompileRegex(full, "i")
	if err != nil {
		return Undefined(), &hostError{err: &Error{Code: "D5010"}}
	}
	match, ok := matcher.Exec(timestamp, 0)
	if !ok {
		return Undefined(), nil
	}
	// validate what we've just parsed - do we have enough information to
	// create a timestamp?
	components := map[string]float64{}
	for i, part := range matchSpec.parts {
		if part.parse != nil {
			if i < len(match.Groups) && !match.Groups[i].IsUndefined() {
				v, _ := part.parse(match.Groups[i].S)
				components[part.component] = v
			}
		}
	}
	if len(components) == 0 {
		// nothing specified
		return Undefined(), nil
	}
	// determine which date and time combination we have using bit masks
	//        Y X M x W w d D F P H h m s f Z
	// dateA  1 0 1 0 0 0 0 1 ?
	// dateB  1 0 0 0 0 0 1 0 ?
	// dateC  0 1 0 1 0 1 0 0 1
	// dateD  0 1 0 0 1 0 0 0 1
	// timeA                    0 1 0 1 1 1
	// timeB                    1 0 1 1 1 1
	const dmA = 161
	const dmB = 130
	const dmC = 84
	const dmD = 72
	const tmA = 23
	const tmB = 47
	mask := 0
	shift := func(bit bool) {
		mask <<= 1
		if bit {
			mask++
		}
	}
	isType := func(t int) bool {
		// shouldn't match any 0's, must match at least one 1
		return (^t)&mask == 0 && t&mask != 0
	}
	for _, part := range "YXMxWwdD" {
		_, ok := components[string(part)]
		shift(ok)
	}
	dateA := isType(dmA)
	dateB := !dateA && isType(dmB)
	dateC := isType(dmC)
	dateD := !dateC && isType(dmD)
	mask = 0
	for _, part := range "PHhmsf" {
		_, ok := components[string(part)]
		shift(ok)
	}
	timeA := isType(tmA)
	timeB := !timeA && isType(tmB)
	// should only be zero or one date type and zero or one time type
	var dateComps string
	switch {
	case dateB:
		dateComps = "YD"
	case dateC:
		dateComps = "XxwF"
	case dateD:
		dateComps = "XWF"
	default:
		dateComps = "YMD"
	}
	timeComps := "Hmsf"
	if timeB {
		timeComps = "Phmsf"
	}
	comps := dateComps + timeComps
	// step through the candidate parts from most significant to least
	// significant; default the most significant unspecified parts to the
	// current timestamp component, and the least significant to zero; if
	// there are gaps in between the specified parts, throw an error
	now := dateFromMillis(float64(focus.base.timestamp.UnixMilli()))
	startSpecified := false
	endSpecified := false
	for _, part := range comps {
		if _, ok := components[string(part)]; !ok {
			if startSpecified {
				// past the specified block - default to zero
				if strings.Contains("MDd", string(part)) {
					components[string(part)] = 1
				} else {
					components[string(part)] = 0
				}
				endSpecified = true
			} else {
				// haven't hit the specified block yet, default to the current
				// timestamp
				components[string(part)] = getDateTimeFragment(now, string(part)).N
			}
		} else {
			startSpecified = true
			if endSpecified {
				return Undefined(), &Error{Code: "D3136"}
			}
		}
	}
	// validate and fill in components
	if components["M"] > 0 {
		components["M"]--
	} else {
		components["M"] = 0
	}
	if dateB {
		// millis for given 1st Jan of that year (at 00:00 UTC)
		firstJan := dateUTC(int(components["Y"]), 0, 1, 0, 0, 0, 0)
		offsetMillis := (components["d"] - 1) * 1000 * 60 * 60 * 24
		derivedDate := dateFromMillis(firstJan + offsetMillis)
		components["M"] = float64(derivedDate.UTCMonth())
		components["D"] = float64(derivedDate.UTCDate())
	}
	if dateC {
		// parsing this format not currently supported
		return Undefined(), &Error{Code: "D3136"}
	}
	if dateD {
		// parsing this format (ISO week date) not currently supported
		return Undefined(), &Error{Code: "D3136"}
	}
	if timeB {
		// 12hr to 24hr
		if components["h"] == 12 {
			components["H"] = 0
		} else {
			components["H"] = components["h"]
		}
		if components["P"] == 1 {
			components["H"] += 12
		}
	}
	millis := dateUTC(int(components["Y"]), int(components["M"]), int(components["D"]),
		int(components["H"]), int(components["m"]), int(components["s"]), int(components["f"]))
	if z, ok := components["Z"]; ok {
		millis -= z * 60 * 1000
	} else if z, ok := components["z"]; ok {
		millis -= z * 60 * 1000
	}
	return Num(millis), nil
}
