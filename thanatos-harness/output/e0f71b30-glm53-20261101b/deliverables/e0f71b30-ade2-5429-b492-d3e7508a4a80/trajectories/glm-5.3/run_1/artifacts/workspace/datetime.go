package jsonata

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// This file implements the date and time functions and the integer formatting
// that they share, following the XPath F&O format-integer and format-dateTime
// specifications.

// dtFormat identifies the primary format of an integer picture.
const (
	fmtDecimal = "decimal"
	fmtLetters = "letters"
	fmtRoman   = "roman"
	fmtWords   = "words"
	fmtSeq     = "sequence"
)

// dtCase identifies the letter case of a presentation.
const (
	caseUpper = "upper"
	caseLower = "lower"
	caseTitle = "title"
)

// groupingSeparator is one grouping separator of an integer picture, with its
// position counted from the right hand end of the digit string.
type groupingSeparator struct {
	position  int
	character string
}

// integerFormat is the analysed form of an integer picture string.
type integerFormat struct {
	primary            string
	cases              string
	ordinal            bool
	zeroCode           int
	mandatoryDigits    int
	optionalDigits     int
	regular            bool
	groupingSeparators interface{} // groupingSeparator (regular) or []groupingSeparator
	token              string
	parseWidth         int
	hasParseWidth      bool
}

// few holds the English words for the numbers 0 to 19.
var few = []string{"Zero", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten",
	"Eleven", "Twelve", "Thirteen", "Fourteen", "Fifteen", "Sixteen", "Seventeen", "Eighteen", "Nineteen"}

// ordinals holds the English ordinal words for the numbers 0 to 19.
var ordinals = []string{"Zeroth", "First", "Second", "Third", "Fourth", "Fifth", "Sixth", "Seventh", "Eighth", "Ninth", "Tenth",
	"Eleventh", "Twelfth", "Thirteenth", "Fourteenth", "Fifteenth", "Sixteenth", "Seventeenth", "Eighteenth", "Nineteenth"}

// decades holds the English words for the multiples of ten.
var decades = []string{"Twenty", "Thirty", "Forty", "Fifty", "Sixty", "Seventy", "Eighty", "Ninety", "Hundred"}

// magnitudes holds the English words for the powers of a thousand.
var magnitudes = []string{"Thousand", "Million", "Billion", "Trillion"}

// numberToWords converts a number into English words.
func numberToWords(value float64, ordinal bool) string {
	var lookup func(num float64, prev bool, ord bool) string
	lookup = func(num float64, prev bool, ord bool) string {
		words := ""
		if num <= 19 {
			if prev {
				words = " and "
			}
			if ord {
				words += ordinals[int(num)]
			} else {
				words += few[int(num)]
			}
		} else if num < 100 {
			tens := int(math.Floor(num / 10))
			remainder := int(math.Mod(num, 10))
			if prev {
				words = " and "
			}
			words += decades[tens-2]
			if remainder > 0 {
				words += "-" + lookup(float64(remainder), false, ord)
			} else if ord {
				words = words[:len(words)-1] + "ieth"
			}
		} else if num < 1000 {
			hundreds := int(math.Floor(num / 100))
			remainder := int(math.Mod(num, 100))
			if prev {
				words = ", "
			}
			words += few[hundreds] + " Hundred"
			if remainder > 0 {
				words += lookup(float64(remainder), true, ord)
			} else if ord {
				words += "th"
			}
		} else {
			mag := int(math.Floor(math.Log10(num)/3 + 1e-10))
			if mag > len(magnitudes) {
				mag = len(magnitudes) // the largest word
			}
			factor := math.Pow(10, float64(mag*3))
			mant := math.Floor(num / factor)
			remainder := num - mant*factor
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

// wordValues maps the lower case English number words to their values.
var wordValues = buildWordValues()

// buildWordValues builds the lookup table of number words.
func buildWordValues() map[string]float64 {
	values := map[string]float64{}
	for index, word := range few {
		values[jsToLowerCase(word)] = float64(index)
	}
	for index, word := range ordinals {
		values[jsToLowerCase(word)] = float64(index)
	}
	for index, word := range decades {
		lword := jsToLowerCase(word)
		values[lword] = float64((index + 2) * 10)
		values[lword[:len(word)-1]+"ieth"] = float64((index + 2) * 10)
	}
	values["hundredth"] = 100
	for index, word := range magnitudes {
		lword := jsToLowerCase(word)
		val := math.Pow(10, float64((index+1)*3))
		values[lword] = val
		values[lword+"th"] = val
	}
	return values
}

// wordsToNumber converts a number written in English words to its value.
func wordsToNumber(text string) float64 {
	parts := wordsSplitPattern.Split(text, -1)
	var segs []float64
	segs = append(segs, 0)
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
			top := segs[len(segs)-1]
			segs[len(segs)-1] = top * value
			if top == 0 {
				segs[len(segs)-1] = value
			}
		}
	}
	result := 0.0
	for _, seg := range segs {
		result += seg
	}
	return result
}

// wordsSplitPattern splits a number in words into its parts.
var wordsSplitPattern = regexp.MustCompile(`,\s|\sand\s|[\s\\-]`)

// romanNumerals holds the roman numeral values.
var romanNumerals = [][2]interface{}{
	{1000, "m"},
	{900, "cm"},
	{500, "d"},
	{400, "cd"},
	{100, "c"},
	{90, "xc"},
	{50, "l"},
	{40, "xl"},
	{10, "x"},
	{9, "ix"},
	{5, "v"},
	{4, "iv"},
	{1, "i"},
}

// decimalToRoman converts a number to roman numerals.
func decimalToRoman(value int) string {
	for _, numeral := range romanNumerals {
		if value >= numeral[0].(int) {
			return numeral[1].(string) + decimalToRoman(value-numeral[0].(int))
		}
	}
	return ""
}

// romanValues maps roman numeral letters to their values.
var romanValues = map[string]int{"M": 1000, "D": 500, "C": 100, "L": 50, "X": 10, "V": 5, "I": 1}

// romanToDecimal converts roman numerals to a number.
func romanToDecimal(roman string) int {
	decimal := 0
	max := 1
	units := decodeRunes(roman)
	for i := len(units) - 1; i >= 0; i-- {
		value := romanValues[string(units[i])]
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
func decimalToLetters(value int, aChar rune) string {
	var letters []rune
	aCode := int(aChar)
	for value > 0 {
		letters = append([]rune{rune((value-1)%26 + aCode)}, letters...)
		value = int(math.Floor(float64(value-1) / 26))
	}
	return string(letters)
}

// lettersToDecimal converts spreadsheet style letters to a number.
func lettersToDecimal(letters string, aChar rune) float64 {
	aCode := int(aChar)
	decimal := 0.0
	runes := decodeRunes(letters)
	for i := 0; i < len(runes); i++ {
		decimal += float64(int(runes[len(runes)-i-1])-aCode+1) * math.Pow(26, float64(i))
	}
	return decimal
}

// dtSeparator is the grouping separator of an integer format.
type dtSeparator struct {
	position  int
	character string
}

// decimalGroups holds the code points of the first digit of each unicode
// decimal digit group.
var decimalGroups = []int{0x30, 0x0660, 0x06F0, 0x07C0, 0x0966, 0x09E6, 0x0A66, 0x0AE6, 0x0B66, 0x0BE6, 0x0C66, 0x0CE6, 0x0D66, 0x0DE6, 0x0E50, 0x0ED0, 0x0F20, 0x1040, 0x1090, 0x17E0, 0x1810, 0x1946, 0x19D0, 0x1A80, 0x1A90, 0x1B50, 0x1BB0, 0x1C40, 0x1C50, 0xA620, 0xA8D0, 0xA900, 0xA9D0, 0xA9F0, 0xAA50, 0xABF0, 0xFF10}

// analyseIntegerPicture analyses an integer picture string.
func analyseIntegerPicture(picture string) (*integerFormat, *Error) {
	format := &integerFormat{
		primary:  fmtDecimal,
		cases:    caseLower,
		ordinal:  false,
		zeroCode: 0,
	}
	primaryFormat := picture
	formatModifier := ""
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
		format.cases = caseUpper
		format.primary = fmtLetters
	case "a":
		format.primary = fmtLetters
	case "I":
		format.cases = caseUpper
		format.primary = fmtRoman
	case "i":
		format.primary = fmtRoman
	case "W":
		format.cases = caseUpper
		format.primary = fmtWords
	case "Ww":
		format.cases = caseTitle
		format.primary = fmtWords
	case "w":
		format.primary = fmtWords
	default:
		// this is a decimal-digit-pattern if it contains a decimal digit (from
		// any unicode decimal digit group)
		zeroCode := -1
		mandatoryDigits := 0
		optionalDigits := 0
		groupingSeparators := []dtSeparator{}
		separatorPosition := 0
		runes := decodeRunes(primaryFormat)
		// reverse the array to determine positions of grouping-separator-signs
		for ii := len(runes) - 1; ii >= 0; ii-- {
			codePoint := int(runes[ii])
			digit := false
			for _, group := range decimalGroups {
				if codePoint >= group && codePoint <= group+9 {
					// codepoint is part of this decimal group
					digit = true
					mandatoryDigits++
					separatorPosition++
					if zeroCode == -1 {
						zeroCode = group
					} else if group != zeroCode {
						// error! different decimal groups in the same pattern
						return nil, newError("D3131")
					}
					break
				}
			}
			if !digit {
				if codePoint == 0x23 { // # - optional-digit-sign
					separatorPosition++
					optionalDigits++
				} else {
					// neither a decimal-digit-sign nor optional-digit-sign,
					// assume it is a grouping-separator-sign
					groupingSeparators = append(groupingSeparators, dtSeparator{
						position:  separatorPosition,
						character: string(rune(codePoint)),
					})
				}
			}
		}
		if mandatoryDigits > 0 {
			format.primary = fmtDecimal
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
				format.groupingSeparators = dtSeparator{position: regular, character: groupingSeparators[0].character}
			} else {
				format.regular = false
				format.groupingSeparators = groupingSeparators
			}
		} else {
			// this is a 'numbering sequence' which the spec says is
			// implementation-defined; this implementation doesn't support any
			// numbering sequences at the moment.
			format.primary = fmtSeq
			format.token = primaryFormat
		}
	}
	return format, nil
}

// regularRepeat reports the common interval between a set of grouping
// separators, or 0 if they are not regular.
func regularRepeat(separators []dtSeparator) int {
	if len(separators) == 0 {
		return 0
	}
	// are all the characters the same?
	sepChar := separators[0].character
	for _, sep := range separators[1:] {
		if sep.character != sepChar {
			return 0
		}
	}
	// are they equally spaced?
	indexes := make([]int, len(separators))
	for i, sep := range separators {
		indexes[i] = sep.position
	}
	gcd := func(a, b int) int {
		for b != 0 {
			a, b = b, a%b
		}
		return a
	}
	factor := indexes[0]
	for _, index := range indexes[1:] {
		factor = gcd(factor, index)
	}
	// is every position separated by this divisor? If so, it's regular
	for index := 1; index <= len(indexes); index++ {
		found := false
		for _, pos := range indexes {
			if pos == index*factor {
				found = true
				break
			}
		}
		if !found {
			return 0
		}
	}
	return factor
}

// formatInteger formats an integer as specified by the picture string.
func formatInteger(value float64, picture string) (Value, *Error) {
	format, err := analyseIntegerPicture(picture)
	if err != nil {
		return nil, err
	}
	return formatIntegerValue(int(math.Floor(value)), format)
}

// formatIntegerValue formats an integer using an analysed picture.
func formatIntegerValue(value int, format *integerFormat) (Value, *Error) {
	var formattedInteger string
	negative := value < 0
	if negative {
		value = -value
	}
	switch format.primary {
	case fmtLetters:
		aChar := 'a'
		if format.cases == caseUpper {
			aChar = 'A'
		}
		formattedInteger = decimalToLetters(value, aChar)
	case fmtRoman:
		formattedInteger = decimalToRoman(value)
		if format.cases == caseUpper {
			formattedInteger = jsToUpperCase(formattedInteger)
		}
	case fmtWords:
		formattedInteger = numberToWords(float64(value), format.ordinal)
		if format.cases == caseUpper {
			formattedInteger = jsToUpperCase(formattedInteger)
		} else if format.cases == caseLower {
			formattedInteger = jsToLowerCase(formattedInteger)
		}
	case fmtDecimal:
		formattedInteger = strconv.Itoa(value)
		padLength := format.mandatoryDigits - len(formattedInteger)
		if padLength > 0 {
			padding := strings.Repeat("0", padLength)
			formattedInteger = padding + formattedInteger
		}
		if format.zeroCode != 0x30 {
			var mapped strings.Builder
			for _, r := range formattedInteger {
				mapped.WriteRune(rune(int(r) + format.zeroCode - 0x30))
			}
			formattedInteger = mapped.String()
		}
		// insert the grouping-separator-signs, if any
		if format.regular {
			sep := format.groupingSeparators.(dtSeparator)
			n := (len(formattedInteger) - 1) / sep.position
			for ii := n; ii > 0; ii-- {
				pos := len(formattedInteger) - ii*sep.position
				formattedInteger = formattedInteger[:pos] + sep.character + formattedInteger[pos:]
			}
		} else {
			seps := format.groupingSeparators.([]dtSeparator)
			for ii := len(seps) - 1; ii >= 0; ii-- {
				sep := seps[ii]
				pos := len(formattedInteger) - sep.position
				if pos < 0 {
					pos = 0
				}
				if pos > len(formattedInteger) {
					pos = len(formattedInteger)
				}
				formattedInteger = formattedInteger[:pos] + sep.character + formattedInteger[pos:]
			}
		}
		if format.ordinal {
			suffix123 := map[string]string{"1": "st", "2": "nd", "3": "rd"}
			lastDigit := formattedInteger[len(formattedInteger)-1:]
			suffix := suffix123[lastDigit]
			if suffix == "" || (len(formattedInteger) > 1 && formattedInteger[len(formattedInteger)-2:len(formattedInteger)-1] == "1") {
				suffix = "th"
			}
			formattedInteger = formattedInteger + suffix
		}
	case fmtSeq:
		return nil, newError("D3130").withValue(format.token)
	}
	if negative {
		formattedInteger = "-" + formattedInteger
	}
	return formattedInteger, nil
}

// defaultPresentationModifiers holds the default presentation of each component.
var defaultPresentationModifiers = map[string]string{
	"Y": "1", "M": "1", "D": "1", "d": "1", "F": "n", "W": "1", "w": "1", "X": "1", "x": "1", "H": "1", "h": "1",
	"P": "n", "m": "01", "s": "01", "f": "1", "Z": "01:01", "z": "01:01", "C": "n", "E": "n",
}

// dtPart is one part of an analysed date/time picture: a literal or a marker.
type dtPart struct {
	partType      string // "literal" or "marker"
	value         string
	component     string
	presentation1 string
	presentation2 string
	ordinal       bool
	names         string
	widthMin      int
	widthMax      int
	hasWidth      bool
	hasWidthMin   bool
	hasWidthMax   bool
	integerFormat *integerFormat
	n             int
	hasN          bool
}

// dtPicture is an analysed date/time picture.
type dtPicture struct {
	pictureType string
	parts       []dtPart
}

// analyseDateTimePicture analyses a date/time picture string.
func analyseDateTimePicture(picture string) (*dtPicture, *Error) {
	spec := []dtPart{}
	format := &dtPicture{pictureType: "datetime", parts: spec}
	addLiteral := func(start, end int) {
		if end > start {
			literal := picture[start:end]
			// replace any doubled ]] with single ]
			literal = strings.ReplaceAll(literal, "]]", "]")
			format.parts = append(format.parts, dtPart{partType: "literal", value: literal})
		}
	}
	start, pos := 0, 0
	for pos < len(picture) {
		if picture[pos] == '[' {
			// check it's not a doubled [[
			if pos+1 < len(picture) && picture[pos+1] == '[' {
				// literal [
				addLiteral(start, pos)
				format.parts = append(format.parts, dtPart{partType: "literal", value: "["})
				pos += 2
				start = pos
				continue
			}
			// start of variable marker
			addLiteral(start, pos)
			start = pos
			// search forward to closing ]
			pos = strings.Index(picture[start:], "]")
			if pos == -1 {
				// error - no closing bracket
				return nil, newError("D3135")
			}
			pos += start
			marker := picture[start+1 : pos]
			// whitespace within a variable marker is ignored (i.e. remove it)
			marker = whitespacePattern.ReplaceAllString(marker, "")
			def := dtPart{
				partType:  "marker",
				component: string(marker[0]), // 1. The component specifier is always present and is always a single letter.
			}
			comma := strings.LastIndex(marker, ",") // 2. The width modifier may be recognized by the presence of a comma
			var presMod string
			if comma != -1 {
				// §9.8.4.2 The Width Modifier
				widthMod := marker[comma+1:]
				dash := strings.Index(widthMod, "-")
				min, max := "", ""
				if dash == -1 {
					min = widthMod
				} else {
					min = widthMod[:dash]
					max = widthMod[dash+1:]
				}
				parseWidth := func(wm string) (int, bool) {
					if wm == "" || wm == "*" {
						return 0, false
					}
					n, err := strconv.Atoi(wm)
					if err != nil {
						return 0, false
					}
					return n, true
				}
				def.widthMin, def.hasWidthMin = parseWidth(min)
				def.widthMax, def.hasWidthMax = parseWidth(max)
				def.hasWidth = true
				presMod = marker[1:comma]
			} else {
				presMod = marker[1:]
			}
			if len(presMod) == 1 {
				def.presentation1 = presMod // first presentation modifier
			} else if len(presMod) > 1 {
				lastChar := presMod[len(presMod)-1]
				if strings.IndexByte("atco", lastChar) != -1 {
					def.presentation2 = string(lastChar)
					if lastChar == 'o' {
						def.ordinal = true
					}
					// 'c' means 'cardinal' and is the default (i.e. not 'ordinal')
					// 'a' & 't' are ignored (not sure of their relevance to English numbering)
					def.presentation1 = presMod[:len(presMod)-1]
				} else {
					def.presentation1 = presMod
				}
			} else {
				// no presentation modifier specified - apply the default
				def.presentation1 = defaultPresentationModifiers[def.component]
			}
			if def.presentation1 == "" {
				// unknown component specifier
				return nil, newError("D3132").withValue(def.component)
			}
			if def.presentation1[0] == 'n' {
				def.names = caseLower
			} else if def.presentation1[0] == 'N' {
				if len(def.presentation1) > 1 && def.presentation1[1] == 'n' {
					def.names = caseTitle
				} else {
					def.names = caseUpper
				}
			} else if strings.IndexByte("YMDdFWwXxHhmsf", def.component[0]) != -1 {
				integerPattern := def.presentation1
				if def.presentation2 != "" {
					integerPattern += ";" + def.presentation2
				}
				intFormat, err := analyseIntegerPicture(integerPattern)
				if err != nil {
					return nil, err
				}
				def.integerFormat = intFormat
				if def.hasWidth && def.hasWidthMin {
					if def.integerFormat.mandatoryDigits < def.widthMin {
						def.integerFormat.mandatoryDigits = def.widthMin
					}
				}
				if def.component == "Y" {
					// §9.8.4.4
					def.n = -1
					def.hasN = true
					if def.hasWidth && def.hasWidthMax {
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
				if len(format.parts) > 0 {
					previousPart := &format.parts[len(format.parts)-1]
					if previousPart.integerFormat != nil {
						previousPart.integerFormat.parseWidth = previousPart.integerFormat.mandatoryDigits
						previousPart.integerFormat.hasParseWidth = true
					}
				}
			}
			if def.component == "Z" || def.component == "z" {
				intFormat, err := analyseIntegerPicture(def.presentation1)
				if err != nil {
					return nil, err
				}
				def.integerFormat = intFormat
			}
			format.parts = append(format.parts, def)
			start = pos + 1
		}
		pos++
	}
	addLiteral(start, pos)
	return format, nil
}

// whitespacePattern matches runs of whitespace, which a variable marker ignores.
var whitespacePattern = regexp.MustCompile(`\s+`)

// days holds the names of the days of the week, with Monday first.
var days = []string{"", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

// months holds the names of the months.
var months = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}

// millisInADay is the number of milliseconds in a day.
const millisInADay = 1000 * 60 * 60 * 24

// startOfFirstWeek returns the millis for the start of the first week of a
// year and month, following ISO 8601's definition of the first week as the
// week that contains the first Thursday.
func startOfFirstWeek(year, month int) int64 {
	// millis for given 1st of the month of that year (at 00:00 UTC)
	jan1 := dateUTC(year, month, 1, 0, 0, 0, 0)
	dayOfJan1 := dayOfWeek(jan1)
	if dayOfJan1 == 0 {
		dayOfJan1 = 7
	}
	// if the 1st is Fri, Sat or Sun, then add the number of days (in millis)
	// to get the start of week 1
	if dayOfJan1 > 4 {
		return jan1 + int64(8-dayOfJan1)*millisInADay
	}
	return jan1 - int64(dayOfJan1-1)*millisInADay
}

// dateUTC converts date components to millis since the epoch, as Date.UTC does.
func dateUTC(year, month, day, hour, minute, second, millis int) int64 {
	// JavaScript's Date.UTC applies year normalization for years 0-99
	if year >= 0 && year <= 99 {
		year += 1900
	}
	seconds := int64(yearToSeconds(year, month, day)) + int64(hour*3600+minute*60+second)
	return seconds*1000 + int64(millis)
}

// getDateTimeFragment returns the value of one component of a timestamp.
func getDateTimeFragment(millis int64, component string) Value {
	switch component {
	case "Y": // year
		return float64(yearOf(millis))
	case "M": // month in year
		return float64(monthOf(millis) + 1)
	case "D": // day in month
		return float64(dayOf(millis))
	case "d": // day in year
		today := dateUTC(yearOf(millis), monthOf(millis), dayOf(millis), 0, 0, 0, 0)
		firstJan := dateUTC(yearOf(millis), 0, 1, 0, 0, 0, 0)
		return float64((today-firstJan)/millisInADay + 1)
	case "F": // day of week
		componentValue := dayOfWeek(millis)
		if componentValue == 0 {
			// ISO 8601 defines days 1-7: Mon-Sun
			componentValue = 7
		}
		return float64(componentValue)
	case "W": // week in year
		thisYear := yearOf(millis)
		startOfWeek1 := startOfFirstWeek(thisYear, 0)
		today := dateUTC(thisYear, monthOf(millis), dayOf(millis), 0, 0, 0, 0)
		week := deltaWeeks(startOfWeek1, today)
		if week > 52 {
			// might be first week of the following year
			startOfFollowingYear := startOfFirstWeek(thisYear+1, 0)
			if today >= startOfFollowingYear {
				week = 1
			}
		} else if week < 1 {
			// must be end of the previous year
			startOfPreviousYear := startOfFirstWeek(thisYear-1, 0)
			week = deltaWeeks(startOfPreviousYear, today)
		}
		return float64(int(math.Floor(week)))
	case "w": // week in month
		thisYear := yearOf(millis)
		thisMonth := monthOf(millis)
		startOfWeek1 := startOfFirstWeek(thisYear, thisMonth)
		today := dateUTC(thisYear, thisMonth, dayOf(millis), 0, 0, 0, 0)
		week := deltaWeeks(startOfWeek1, today)
		if week > 4 {
			// might be first week of the following month
			nextYear, nextMonth := thisYear, thisMonth
			if thisMonth == 11 {
				nextYear, nextMonth = thisYear+1, 0
			} else {
				nextMonth = thisMonth + 1
			}
			startOfFollowingMonth := startOfFirstWeek(nextYear, nextMonth)
			if today >= startOfFollowingMonth {
				week = 1
			}
		} else if week < 1 {
			// must be end of the previous month
			prevMonth := thisMonth - 1
			if thisMonth == 0 {
				prevMonth = 11
			}
			startOfPreviousMonth := startOfFirstWeek(thisYear, prevMonth)
			week = deltaWeeks(startOfPreviousMonth, today)
		}
		return float64(int(math.Floor(week)))
	case "X": // ISO week-numbering year
		thisYear := yearOf(millis)
		startOfISOYear := startOfFirstWeek(thisYear, 0)
		endOfISOYear := startOfFirstWeek(thisYear+1, 0)
		if millis < startOfISOYear {
			return float64(thisYear - 1)
		} else if millis >= endOfISOYear {
			return float64(thisYear + 1)
		}
		return float64(thisYear)
	case "x": // ISO week-numbering month
		thisYear := yearOf(millis)
		thisMonth := monthOf(millis)
		startOfISOMonth := startOfFirstWeek(thisYear, thisMonth)
		nextYear, nextMonth := thisYear, thisMonth
		if thisMonth == 11 {
			nextYear, nextMonth = thisYear+1, 0
		} else {
			nextMonth = thisMonth + 1
		}
		endOfISOMonth := startOfFirstWeek(nextYear, nextMonth)
		if millis < startOfISOMonth {
			// the month of the previous week
			prevMonth := thisMonth - 1
			if thisMonth == 0 {
				prevMonth = 11
			}
			return float64(prevMonth + 1)
		} else if millis >= endOfISOMonth {
			return float64(nextMonth + 1)
		}
		return float64(thisMonth + 1)
	case "H": // hour in day (24 hours)
		return float64(hourOf(millis))
	case "h": // hour in half-day (12 hours)
		componentValue := hourOf(millis)
		componentValue = componentValue % 12
		if componentValue == 0 {
			componentValue = 12
		}
		return float64(componentValue)
	case "P": // am/pm marker
		if hourOf(millis) >= 12 {
			return "pm"
		}
		return "am"
	case "m": // minute in hour
		return float64(minuteOf(millis))
	case "s": // second in minute
		return float64(secondOf(millis))
	case "f": // fractional seconds
		return float64(millisOf(millis))
	case "C", "E": // calendar name, era
		return "ISO"
	}
	return nil
}

// deltaWeeks returns the number of whole weeks between two timestamps, plus one.
func deltaWeeks(start, end int64) float64 {
	return float64(end-start)/float64(millisInADay*7) + 1
}

// yearToSeconds returns the number of seconds from the epoch to the start of a
// day, using the proleptic Gregorian calendar that Date.UTC implements.
func yearToSeconds(year, month, day int) int {
	// days from 1970-01-01 to the given date
	y := year
	if month < 2 {
		y--
	}
	era := 0
	if y >= 0 {
		era = y / 400
	} else {
		era = (y - 399) / 400
	}
	yoe := y - era*400
	mp := (month + 10) % 12
	doY := (153*mp+2)/5 + day - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doY
	days := era*146097 + doe - 719468
	return days * 86400
}

// yearOf returns the UTC year of a timestamp.
func yearOf(millis int64) int {
	return timeFromMillis(millis).year
}

// monthOf returns the zero indexed UTC month of a timestamp.
func monthOf(millis int64) int {
	return timeFromMillis(millis).month
}

// dayOf returns the UTC day of the month of a timestamp.
func dayOf(millis int64) int {
	return timeFromMillis(millis).day
}

// hourOf returns the UTC hour of a timestamp.
func hourOf(millis int64) int {
	return timeFromMillis(millis).hour
}

// minuteOf returns the UTC minute of a timestamp.
func minuteOf(millis int64) int {
	return timeFromMillis(millis).minute
}

// secondOf returns the UTC second of a timestamp.
func secondOf(millis int64) int {
	return timeFromMillis(millis).second
}

// millisOf returns the UTC millisecond of a timestamp.
func millisOf(millis int64) int {
	return timeFromMillis(millis).millis
}

// dayOfWeek returns the UTC day of the week (0 = Sunday) of a timestamp.
func dayOfWeek(millis int64) int {
	days := floorDiv(millis, millisInADay)
	// 1970-01-01 was a Thursday (4)
	return int(floorMod(days+4, 7))
}

// timeComponents holds the broken down UTC components of a timestamp.
type timeComponents struct {
	year   int
	month  int
	day    int
	hour   int
	minute int
	second int
	millis int
}

// timeFromMillis breaks a timestamp into its UTC components.
func timeFromMillis(millis int64) timeComponents {
	days := floorDiv(millis, millisInADay)
	rem := floorMod(millis, millisInADay)
	year, month, day := civilFromDays(days)
	return timeComponents{
		year:   year,
		month:  month,
		day:    day,
		hour:   int(rem / 3600000),
		minute: int((rem % 3600000) / 60000),
		second: int((rem % 60000) / 1000),
		millis: int(rem % 1000),
	}
}

// civilFromDays converts a number of days since the epoch into a civil date,
// following the algorithm of Howard Hinnant.
func civilFromDays(z int64) (int, int, int) {
	z += 719468
	era := 0
	if z >= 0 {
		era = int(z / 146097)
	} else {
		era = int((z - 146096) / 146097)
	}
	doe := z - int64(era)*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y := yoe + int64(era)*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	d := doy - (153*mp+2)/5 + 1
	m := mp + 3
	if mp >= 10 {
		m = mp - 9
	}
	if m <= 2 {
		y++
	}
	return int(y), int(m) - 1, int(d)
}

// floorDiv returns the floor of a division.
func floorDiv(a, b int64) int64 {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

// floorMod returns the floor modulus of a division.
func floorMod(a, b int64) int64 {
	return a - floorDiv(a, b)*b
}

// iso8601Spec is the analysed form of the default ISO 8601 picture.
var iso8601Spec *dtPicture

// formatDateTime formats a timestamp as specified by the picture string.
func formatDateTime(millis float64, picture string, timezone Value) (Value, *Error) {
	offsetHours := 0
	offsetMinutes := 0
	if timezone != nil {
		// parse the hour and minute offsets; assume for now the format
		// supplied is +hhmm
		offset := jsParseInt(stringValue(timezone))
		offsetHours = int(math.Floor(offset / 100))
		offsetMinutes = int(math.Mod(offset, 100))
	}

	var formatSpec *dtPicture
	if picture == "" {
		// default to ISO 8601 format
		if iso8601Spec == nil {
			spec, err := analyseDateTimePicture("[Y0001]-[M01]-[D01]T[H01]:[m01]:[s01].[f001][Z01:01t]")
			if err != nil {
				return nil, err
			}
			iso8601Spec = spec
		}
		formatSpec = iso8601Spec
	} else {
		spec, err := analyseDateTimePicture(picture)
		if err != nil {
			return nil, err
		}
		formatSpec = spec
	}

	offsetMillis := int64((60*offsetHours + offsetMinutes) * 60 * 1000)
	dateTimeMillis := int64(millis) + offsetMillis

	result := ""
	for _, part := range formatSpec.parts {
		if part.partType == "literal" {
			result += part.value
		} else {
			value, err := formatComponent(dateTimeMillis, part, offsetHours, offsetMinutes)
			if err != nil {
				return nil, err
			}
			result += stringValue(value)
		}
	}
	return result, nil
}

// formatComponent formats one component of a date/time picture.
func formatComponent(millis int64, markerSpec dtPart, offsetHours, offsetMinutes int) (Value, *Error) {
	componentValue := getDateTimeFragment(millis, markerSpec.component)

	if strings.IndexByte("YMDdFWwXxHhms", markerSpec.component[0]) != -1 {
		if markerSpec.component == "Y" {
			// §9.8.4.4 Formatting the Year Component
			if markerSpec.hasN && markerSpec.n != -1 {
				f, _ := componentValue.(float64)
				componentValue = math.Mod(f, math.Pow(10, float64(markerSpec.n)))
			}
		}
		if markerSpec.names != "" {
			if markerSpec.component == "M" || markerSpec.component == "x" {
				index := int(componentValue.(float64)) - 1
				if index >= 0 && index < len(months) {
					componentValue = months[index]
				}
			} else if markerSpec.component == "F" {
				index := int(componentValue.(float64))
				if index >= 0 && index < len(days) {
					componentValue = days[index]
				}
			} else {
				return nil, newError("D3133").withValue(markerSpec.component)
			}
			if markerSpec.names == caseUpper {
				componentValue = jsToUpperCase(componentValue.(string))
			} else if markerSpec.names == caseLower {
				componentValue = jsToLowerCase(componentValue.(string))
			}
			if markerSpec.hasWidth && markerSpec.hasWidthMax && len(componentValue.(string)) > markerSpec.widthMax {
				componentValue = componentValue.(string)[:markerSpec.widthMax]
			}
		} else {
			formatted, err := formatIntegerValue(int(componentValue.(float64)), markerSpec.integerFormat)
			if err != nil {
				return nil, err
			}
			componentValue = formatted
		}
	} else if markerSpec.component == "f" {
		formatted, err := formatIntegerValue(int(componentValue.(float64)), markerSpec.integerFormat)
		if err != nil {
			return nil, err
		}
		componentValue = formatted
	} else if markerSpec.component == "Z" || markerSpec.component == "z" {
		// §9.8.4.6 Formatting timezones
		offset := offsetHours*100 + offsetMinutes
		var component string
		if markerSpec.integerFormat.regular {
			formatted, err := formatIntegerValue(offset, markerSpec.integerFormat)
			if err != nil {
				return nil, err
			}
			component = stringValue(formatted)
		} else {
			numDigits := markerSpec.integerFormat.mandatoryDigits
			if numDigits == 1 || numDigits == 2 {
				formatted, err := formatIntegerValue(offsetHours, markerSpec.integerFormat)
				if err != nil {
					return nil, err
				}
				component = stringValue(formatted)
				if offsetMinutes != 0 {
					minutes, err := formatInteger(float64(offsetMinutes), "00")
					if err != nil {
						return nil, err
					}
					component += ":" + stringValue(minutes)
				}
			} else if numDigits == 3 || numDigits == 4 {
				formatted, err := formatIntegerValue(offset, markerSpec.integerFormat)
				if err != nil {
					return nil, err
				}
				component = stringValue(formatted)
			} else {
				return nil, newError("D3134").withValue(float64(numDigits))
			}
		}
		if offset >= 0 {
			component = "+" + component
		}
		if markerSpec.component == "z" {
			component = "GMT" + component
		}
		if offset == 0 && markerSpec.presentation2 == "t" {
			component = "Z"
		}
		componentValue = component
	} else if markerSpec.component == "P" {
		// §9.8.4.7 Formatting Other Components
		// getDateTimeFragment() always returns am/pm lower case so check for
		// UPPER here
		if markerSpec.names == caseUpper {
			componentValue = jsToUpperCase(componentValue.(string))
		}
	}
	return componentValue, nil
}

// dtMatcher is one part of the regex that parses a picture: a pattern and a
// function that turns the matched text into a component value.
type dtMatcher struct {
	regex     string
	component string
	parse     func(value string) (Value, *Error)
}

// generateRegex generates the regex and parse functions for an analysed
// picture.
func generateRegex(formatSpec interface{}) ([]dtMatcher, *Error) {
	switch spec := formatSpec.(type) {
	case *dtPicture:
		matchers := make([]dtMatcher, 0, len(spec.parts))
		for _, part := range spec.parts {
			res := dtMatcher{component: part.component}
			if part.partType == "literal" {
				res.regex = regexpEscape(part.value)
			} else if part.component == "Z" || part.component == "z" {
				// timezone
				var separator *dtSeparator
				if sep, ok := part.integerFormat.groupingSeparators.(dtSeparator); ok {
					separator = &sep
				}
				res.regex = ""
				if part.component == "z" {
					res.regex = "GMT"
				}
				res.regex += `[-+][0-9]+`
				if separator != nil {
					res.regex += separator.character + `[0-9]+`
				}
				res.parse = func(value string) (Value, *Error) {
					if part.component == "z" {
						value = value[3:] // remove the leading GMT
					}
					offsetHours, offsetMinutes := 0, 0
					if separator != nil {
						idx := strings.Index(value, separator.character)
						offsetHours = int(jsParseInt(value[:idx]))
						offsetMinutes = int(jsParseInt(value[idx+1:]))
					} else {
						// depends on number of digits
						numdigits := len(value) - 1
						if numdigits <= 2 {
							offsetHours = int(jsParseInt(value))
						} else {
							offsetHours = int(jsParseInt(value[:3]))
							offsetMinutes = int(jsParseInt(value[3:]))
						}
					}
					return float64(offsetHours*60 + offsetMinutes), nil
				}
			} else if part.component == "f" {
				res.regex = `[0-9]+`
				res.parse = func(value string) (Value, *Error) {
					return jsParseFloat("0."+value[:min(3, len(value))]) * 1000, nil
				}
			} else if part.integerFormat != nil {
				sub, err := generateRegex(part.integerFormat)
				if err != nil {
					return nil, err
				}
				if len(sub) != 1 {
					return nil, newError("D3136")
				}
				res.regex = sub[0].regex
				res.parse = sub[0].parse
			} else {
				// must be a month or day name
				res.regex = `[a-zA-Z]+`
				lookup := map[string]float64{}
				if part.component == "M" || part.component == "x" {
					// months
					for index, name := range months {
						if part.hasWidth && part.hasWidthMax {
							lookup[name[:part.widthMax]] = float64(index + 1)
						} else {
							lookup[name] = float64(index + 1)
						}
					}
				} else if part.component == "F" {
					// days
					for index, name := range days {
						if index > 0 {
							if part.hasWidth && part.hasWidthMax {
								lookup[name[:part.widthMax]] = float64(index)
							} else {
								lookup[name] = float64(index)
							}
						}
					}
				} else if part.component == "P" {
					lookup = map[string]float64{"am": 0, "AM": 0, "pm": 1, "PM": 1}
				} else {
					// unsupported 'name' option for this component
					return nil, newError("D3133").withValue(part.component)
				}
				res.parse = func(value string) (Value, *Error) {
					return lookup[value], nil
				}
			}
			matchers = append(matchers, res)
		}
		return matchers, nil
	case *integerFormat:
		matcher := dtMatcher{}
		isUpper := spec.cases == caseUpper
		switch spec.primary {
		case fmtLetters:
			if isUpper {
				matcher.regex = `[A-Z]+`
			} else {
				matcher.regex = `[a-z]+`
			}
			aChar := 'a'
			if isUpper {
				aChar = 'A'
			}
			matcher.parse = func(value string) (Value, *Error) {
				return lettersToDecimal(value, aChar), nil
			}
		case fmtRoman:
			if isUpper {
				matcher.regex = `[MDCLXVI]+`
			} else {
				matcher.regex = `[mdclxvi]+`
			}
			matcher.parse = func(value string) (Value, *Error) {
				if !isUpper {
					value = jsToUpperCase(value)
				}
				return float64(romanToDecimal(value)), nil
			}
		case fmtWords:
			// the pattern of the number words, in the order that the reference
			// implementation builds it from its lookup table
			words := make([]string, 0, len(wordValues)+2)
			seen := map[string]bool{}
			for _, word := range append(append([]string{}, few...), ordinals...) {
				l := jsToLowerCase(word)
				if !seen[l] {
					seen[l] = true
					words = append(words, l)
				}
			}
			for _, word := range ordinals {
				l := jsToLowerCase(word)
				if !seen[l] {
					seen[l] = true
					words = append(words, l)
				}
			}
			for _, word := range decades {
				l := jsToLowerCase(word)
				if !seen[l] {
					seen[l] = true
					words = append(words, l)
				}
				ord := l[:len(word)-1] + "ieth"
				if !seen[ord] {
					seen[ord] = true
					words = append(words, ord)
				}
			}
			if !seen["hundredth"] {
				seen["hundredth"] = true
				words = append(words, "hundredth")
			}
			for _, word := range magnitudes {
				l := jsToLowerCase(word)
				if !seen[l] {
					seen[l] = true
					words = append(words, l)
				}
				if !seen[l+"th"] {
					seen[l+"th"] = true
					words = append(words, l+"th")
				}
			}
			words = append(words, "and", `[,\- ]`)
			matcher.regex = `(?:` + strings.Join(words, "|") + `)+`
			matcher.parse = func(value string) (Value, *Error) {
				return wordsToNumber(jsToLowerCase(value)), nil
			}
		case fmtDecimal:
			matcher.regex = `[0-9]`
			if spec.hasParseWidth {
				matcher.regex += `{` + strconv.Itoa(spec.parseWidth) + `}`
			} else {
				matcher.regex += `+`
			}
			if spec.ordinal {
				// ordinals
				matcher.regex += `(?:th|st|nd|rd)`
			}
			matcher.parse = func(value string) (Value, *Error) {
				digits := value
				if spec.ordinal {
					// strip off the suffix
					digits = value[:len(value)-2]
				}
				// strip out the separators
				if spec.regular {
					digits = strings.ReplaceAll(digits, ",", "")
				} else {
					for _, sep := range spec.groupingSeparators.([]dtSeparator) {
						digits = strings.ReplaceAll(digits, sep.character, "")
					}
				}
				if spec.zeroCode != 0x30 {
					// apply offset
					var mapped strings.Builder
					for _, char := range digits {
						mapped.WriteRune(rune(int(char) - spec.zeroCode + 0x30))
					}
					digits = mapped.String()
				}
				return jsParseInt(digits), nil
			}
		case fmtSeq:
			return nil, newError("D3130").withValue(spec.token)
		}
		return []dtMatcher{matcher}, nil
	}
	return nil, newError("D3136")
}

// regexpEscape escapes the regular expression metacharacters in a literal.
func regexpEscape(literal string) string {
	var escaped strings.Builder
	for _, char := range literal {
		if strings.ContainsRune(`.*+?^${}()|[]\`, char) {
			escaped.WriteRune('\\')
		}
		escaped.WriteRune(char)
	}
	return escaped.String()
}

// parseIntegerPicture parses a string containing an integer as specified by
// the picture string.
func parseIntegerPicture(value string, picture string) (Value, *Error) {
	formatSpec, err := analyseIntegerPicture(picture)
	if err != nil {
		return nil, err
	}
	matchSpec, err := generateRegex(formatSpec)
	if err != nil {
		return nil, err
	}
	return matchSpec[0].parse(value)
}

// iso8601regex matches an ISO 8601 formatted timestamp.
var iso8601regex = regexp.MustCompile(`^\d{4}(-[01]\d)?(-[0-3]\d)?(T[0-2]\d:[0-5]\d:[0-5]\d)?(\.\d+)?([+-][0-2]\d:?[0-5]\d|Z)?$`)

// parseDateTimePicture parses a string containing a timestamp as specified by
// the picture string.
func parseDateTimePicture(timestamp string, picture string, now int64) (Value, *Error) {
	formatSpec, err := analyseDateTimePicture(picture)
	if err != nil {
		return nil, err
	}
	matchSpec, err := generateRegex(formatSpec)
	if err != nil {
		return nil, err
	}
	var fullRegex strings.Builder
	fullRegex.WriteString("^")
	for _, part := range matchSpec {
		fullRegex.WriteString("(" + part.regex + ")")
	}
	fullRegex.WriteString("$")
	matcher := regexp.MustCompile(fullRegex.String())
	info := matcher.FindStringSubmatch(timestamp)
	if info == nil {
		return nil, nil
	}
	// validate what we've just parsed - do we have enough information to
	// create a timestamp?
	components := map[string]float64{}
	for i := 1; i < len(info); i++ {
		mpart := matchSpec[i-1]
		if mpart.parse != nil {
			value, err := mpart.parse(info[i])
			if err != nil {
				return nil, err
			}
			components[mpart.component] = toFloat(value)
		}
	}
	if len(components) == 0 {
		// nothing specified
		return nil, nil
	}
	// Y X M x W w d D
	dmA := 161
	dmB := 130
	dmC := 84
	dmD := 72
	// P H h m s f
	tmA := 23
	tmB := 47

	mask := 0
	for _, part := range []string{"Y", "X", "M", "x", "W", "w", "d", "D"} {
		mask <<= 1
		if _, ok := components[part]; ok {
			mask |= 1
		}
	}
	isType := func(t int) bool {
		return mask&^t == 0 && mask&t != 0
	}
	dateA := isType(dmA)
	dateB := !dateA && isType(dmB)
	dateC := isType(dmC)
	dateD := !dateC && isType(dmD)

	mask = 0
	for _, part := range []string{"P", "H", "h", "m", "s", "f"} {
		mask <<= 1
		if _, ok := components[part]; ok {
			mask |= 1
		}
	}
	timeA := isType(tmA)
	timeB := !timeA && isType(tmB)

	dateComps := "YMD"
	if dateB {
		dateComps = "YD"
	} else if dateC {
		dateComps = "XxwF"
	} else if dateD {
		dateComps = "XWF"
	}
	timeComps := "Hmsf"
	if timeB {
		timeComps = "Phmsf"
	}
	comps := dateComps + timeComps

	// step through the candidate parts from most significant to least
	// significant; default the most significant unspecified parts to the
	// current timestamp component and the least significant unspecified parts
	// to zero, and report an error if there are gaps in between.
	startSpecified := false
	endSpecified := false
	for _, part := range []byte(comps) {
		name := string(part)
		if _, ok := components[name]; !ok {
			if startSpecified {
				// past the specified block - default to zero
				components[name] = 0
				if name == "M" || name == "D" || name == "d" {
					components[name] = 1
				}
				endSpecified = true
			} else {
				// haven't hit the specified block yet, default to current
				// timestamp
				components[name] = toFloat(getDateTimeFragment(now, name))
			}
		} else {
			startSpecified = true
			if endSpecified {
				return nil, newError("D3136")
			}
		}
	}

	// validate and fill in components
	if components["M"] > 0 {
		components["M"]-- // Date.UTC requires a zero-indexed month
	} else {
		components["M"] = 0 // default to January
	}
	if dateB {
		// millis for given 1st Jan of that year (at 00:00 UTC)
		firstJan := dateUTC(int(components["Y"]), 0, 1, 0, 0, 0, 0)
		offsetMillis := int64(components["d"]-1) * 1000 * 60 * 60 * 24
		derivedDate := firstJan + offsetMillis
		components["M"] = float64(monthOf(derivedDate))
		components["D"] = float64(dayOf(derivedDate))
	}
	if dateC {
		// parsing this format not currently supported
		return nil, newError("D3136")
	}
	if dateD {
		// parsing this format (ISO week date) not currently supported
		return nil, newError("D3136")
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
		// adjust for timezone
		millis -= int64(z) * 60 * 1000
	} else if z, ok := components["z"]; ok {
		millis -= int64(z) * 60 * 1000
	}
	return float64(millis), nil
}

// toFloat converts a value to a number where a component value is expected.
func toFloat(v Value) float64 {
	switch value := v.(type) {
	case float64:
		return value
	case string:
		return jsParseInt(value)
	}
	return 0
}
