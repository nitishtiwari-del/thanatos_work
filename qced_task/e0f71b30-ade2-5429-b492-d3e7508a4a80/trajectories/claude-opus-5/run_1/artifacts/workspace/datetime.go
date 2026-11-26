package jsonata

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Date and time formatting and parsing, implementing the
// xpath-functions format-date-time specification.

var (
	fewWords = []string{"Zero", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten",
		"Eleven", "Twelve", "Thirteen", "Fourteen", "Fifteen", "Sixteen", "Seventeen", "Eighteen", "Nineteen"}
	ordinalWords = []string{"Zeroth", "First", "Second", "Third", "Fourth", "Fifth", "Sixth", "Seventh", "Eighth", "Ninth", "Tenth",
		"Eleventh", "Twelfth", "Thirteenth", "Fourteenth", "Fifteenth", "Sixteenth", "Seventeenth", "Eighteenth", "Nineteenth"}
	decadeWords    = []string{"Twenty", "Thirty", "Forty", "Fifty", "Sixty", "Seventy", "Eighty", "Ninety", "Hundred"}
	magnitudeWords = []string{"Thousand", "Million", "Billion", "Trillion"}
)

// numberToWords converts a number into English words.
func numberToWords(value float64, ordinal bool) string {
	var lookup func(num float64, prev bool, ord bool) string
	lookup = func(num float64, prev bool, ord bool) string {
		words := ""
		switch {
		case num <= 19:
			prefix := ""
			if prev {
				prefix = " and "
			}
			if ord {
				words = prefix + ordinalWords[int(num)]
			} else {
				words = prefix + fewWords[int(num)]
			}
		case num < 100:
			tens := math.Floor(num / 10)
			remainder := math.Mod(num, 10)
			prefix := ""
			if prev {
				prefix = " and "
			}
			words = prefix + decadeWords[int(tens)-2]
			if remainder > 0 {
				words += "-" + lookup(remainder, false, ord)
			} else if ord {
				words = words[:len(words)-1] + "ieth"
			}
		case num < 1000:
			hundreds := math.Floor(num / 100)
			remainder := math.Mod(num, 100)
			prefix := ""
			if prev {
				prefix = ", "
			}
			words = prefix + fewWords[int(hundreds)] + " Hundred"
			if remainder > 0 {
				words += lookup(remainder, true, ord)
			} else if ord {
				words += "th"
			}
		default:
			mag := math.Floor(math.Log10(num) / 3)
			if mag > float64(len(magnitudeWords)) {
				mag = float64(len(magnitudeWords)) // the largest word
			}
			factor := math.Pow(10, mag*3)
			mant := math.Floor(num / factor)
			remainder := num - float64(mant*factor)
			prefix := ""
			if prev {
				prefix = ", "
			}
			words = prefix + lookup(mant, false, false) + " " + magnitudeWords[int(mag)-1]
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

// wordValues maps the English words of a number to their value.
var wordValues = func() *Object {
	values := NewObject()
	for index, word := range fewWords {
		values.Set(strings.ToLower(word), float64(index))
	}
	for index, word := range ordinalWords {
		values.Set(strings.ToLower(word), float64(index))
	}
	for index, word := range decadeWords {
		lword := strings.ToLower(word)
		values.Set(lword, float64((index+2)*10))
		values.Set(lword[:len(lword)-1]+"ieth", float64((index+2)*10))
	}
	values.Set("hundredth", float64(100))
	for index, word := range magnitudeWords {
		lword := strings.ToLower(word)
		value := math.Pow(10, float64((index+1)*3))
		values.Set(lword, value)
		values.Set(lword+"th", value)
	}
	return values
}()

var wordSplitter = regexp.MustCompile(`,\s|\sand\s|[\s\\-]`)

// wordsToNumber converts a number written in English words to its value.
func wordsToNumber(text string) float64 {
	parts := wordSplitter.Split(text, -1)
	segs := []float64{0}
	for _, part := range parts {
		value, ok := wordValues.Lookup(part).(float64)
		if !ok {
			// an unknown word contributes nothing, as NaN does in the
			// reference implementation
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

var romanNumerals = []struct {
	value   float64
	numeral string
}{
	{1000, "m"}, {900, "cm"}, {500, "d"}, {400, "cd"}, {100, "c"}, {90, "xc"},
	{50, "l"}, {40, "xl"}, {10, "x"}, {9, "ix"}, {5, "v"}, {4, "iv"}, {1, "i"},
}

var romanValues = map[byte]int{'M': 1000, 'D': 500, 'C': 100, 'L': 50, 'X': 10, 'V': 5, 'I': 1}

// decimalToRoman converts a number to roman numerals.
func decimalToRoman(value float64) string {
	for _, numeral := range romanNumerals {
		if value >= numeral.value {
			return numeral.numeral + decimalToRoman(value-numeral.value)
		}
	}
	return ""
}

// romanToDecimal converts roman numerals to a number. A character that is
// not a roman numeral has no value, which makes the result not a number.
func romanToDecimal(roman string) float64 {
	decimal := 0.0
	max := 1.0
	for i := len(roman) - 1; i >= 0; i-- {
		value := math.NaN()
		if known, ok := romanValues[roman[i]]; ok {
			value = float64(known)
		}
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
	for value > 0 {
		letters = append([]rune{rune(int(value-1)%26) + aChar}, letters...)
		value = math.Floor((value - 1) / 26)
	}
	return string(letters)
}

// lettersToDecimal converts spreadsheet style letters to a number.
func lettersToDecimal(letters string, aChar rune) float64 {
	runes := []rune(letters)
	decimal := 0.0
	for i := 0; i < len(runes); i++ {
		decimal += float64(float64(runes[len(runes)-i-1]-aChar+1) * math.Pow(26, float64(i)))
	}
	return decimal
}

const (
	formatDecimal  = "decimal"
	formatLetters  = "letters"
	formatRoman    = "roman"
	formatWords    = "words"
	formatSequence = "sequence"

	caseUpper = "upper"
	caseLower = "lower"
	caseTitle = "title"
)

type groupingSeparator struct {
	position  int
	character string
}

// integerFormat is the analysed form of an integer picture string.
type integerFormat struct {
	primary           string
	letterCase        string
	ordinal           bool
	zeroCode          rune
	mandatoryDigits   int
	optionalDigits    int
	regular           bool
	regularSeparator  groupingSeparator
	groupingSeparator []groupingSeparator
	token             string
	parseWidth        int
	hasParseWidth     bool
}

// functionFormatInteger formats an integer as specified by the XPath
// fn:format-integer function.
func functionFormatInteger(args []any) (any, error) {
	value, ok := argNumber(args, 0)
	if !ok {
		return nil, nil
	}
	picture, _ := argString(args, 1)
	value = math.Floor(value)
	format, err := analyseIntegerPicture(picture)
	if err != nil {
		return nil, err
	}
	return formatInteger(value, format)
}

// formatInteger formats an integer using an analysed picture string.
func formatInteger(value float64, format *integerFormat) (string, error) {
	var formatted string
	negative := value < 0
	value = math.Abs(value)
	switch format.primary {
	case formatLetters:
		aChar := 'a'
		if format.letterCase == caseUpper {
			aChar = 'A'
		}
		formatted = decimalToLetters(value, aChar)
	case formatRoman:
		formatted = decimalToRoman(value)
		if format.letterCase == caseUpper {
			formatted = strings.ToUpper(formatted)
		}
	case formatWords:
		formatted = numberToWords(value, format.ordinal)
		switch format.letterCase {
		case caseUpper:
			formatted = strings.ToUpper(formatted)
		case caseLower:
			formatted = strings.ToLower(formatted)
		}
	case formatDecimal:
		formatted = formatNumberJS(value)
		if padLength := format.mandatoryDigits - len(formatted); padLength > 0 {
			formatted = strings.Repeat("0", padLength) + formatted
		}
		if format.zeroCode != '0' {
			var sb strings.Builder
			for _, digit := range formatted {
				sb.WriteRune(digit + format.zeroCode - '0')
			}
			formatted = sb.String()
		}
		// insert the grouping-separator-signs, if any
		if format.regular {
			n := (len([]rune(formatted)) - 1) / format.regularSeparator.position
			for ii := n; ii > 0; ii-- {
				runes := []rune(formatted)
				pos := len(runes) - ii*format.regularSeparator.position
				formatted = jsSubstr(runes, 0, pos) + format.regularSeparator.character + jsSubstrFrom(runes, pos)
			}
		} else {
			for i := len(format.groupingSeparator) - 1; i >= 0; i-- {
				separator := format.groupingSeparator[i]
				runes := []rune(formatted)
				pos := len(runes) - separator.position
				formatted = jsSubstr(runes, 0, pos) + separator.character + jsSubstrFrom(runes, pos)
			}
		}
		if format.ordinal {
			suffix123 := map[byte]string{'1': "st", '2': "nd", '3': "rd"}
			lastDigit := formatted[len(formatted)-1]
			suffix, ok := suffix123[lastDigit]
			if !ok || (len(formatted) > 1 && formatted[len(formatted)-2] == '1') {
				suffix = "th"
			}
			formatted += suffix
		}
	case formatSequence:
		return "", newError("D3130").withValue(format.token)
	}
	if negative {
		formatted = "-" + formatted
	}
	return formatted, nil
}

// decimalGroups holds the first code point of every Unicode decimal digit
// group.
var decimalGroups = []rune{0x30, 0x0660, 0x06F0, 0x07C0, 0x0966, 0x09E6, 0x0A66, 0x0AE6, 0x0B66, 0x0BE6,
	0x0C66, 0x0CE6, 0x0D66, 0x0DE6, 0x0E50, 0x0ED0, 0x0F20, 0x1040, 0x1090, 0x17E0, 0x1810, 0x1946,
	0x19D0, 0x1A80, 0x1A90, 0x1B50, 0x1BB0, 0x1C40, 0x1C50, 0xA620, 0xA8D0, 0xA900, 0xA9D0, 0xA9F0,
	0xAA50, 0xABF0, 0xFF10}

// analyseIntegerPicture preprocesses an integer picture string.
func analyseIntegerPicture(picture string) (*integerFormat, error) {
	format := &integerFormat{primary: formatDecimal, letterCase: caseLower}

	primaryFormat := picture
	semicolon := strings.LastIndex(picture, ";")
	if semicolon != -1 {
		primaryFormat = picture[:semicolon]
		formatModifier := picture[semicolon+1:]
		if strings.HasPrefix(formatModifier, "o") {
			format.ordinal = true
		}
	}

	switch primaryFormat {
	case "A":
		format.letterCase = caseUpper
		format.primary = formatLetters
	case "a":
		format.primary = formatLetters
	case "I":
		format.letterCase = caseUpper
		format.primary = formatRoman
	case "i":
		format.primary = formatRoman
	case "W":
		format.letterCase = caseUpper
		format.primary = formatWords
	case "Ww":
		format.letterCase = caseTitle
		format.primary = formatWords
	case "w":
		format.primary = formatWords
	default:
		// this is a decimal-digit-pattern if it contains a decimal digit
		// (from any unicode decimal digit group)
		zeroCode := rune(-1)
		mandatoryDigits := 0
		optionalDigits := 0
		var separators []groupingSeparator
		separatorPosition := 0
		// step through each char in the picture, in reverse, to determine
		// the positions of the grouping-separator-signs
		runes := []rune(primaryFormat)
		for i := len(runes) - 1; i >= 0; i-- {
			codePoint := runes[i]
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
				if codePoint == '#' { // optional-digit-sign
					separatorPosition++
					optionalDigits++
				} else {
					// neither a decimal-digit-sign nor an optional-digit-sign,
					// assume it is a grouping-separator-sign
					separators = append(separators, groupingSeparator{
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
			// are the grouping-separator-signs regular?
			regular := regularSeparators(separators)
			if regular > 0 {
				format.regular = true
				format.regularSeparator = groupingSeparator{position: regular, character: separators[0].character}
			} else {
				format.regular = false
				format.groupingSeparator = separators
			}
		} else {
			// this is a 'numbering sequence' which the spec says is
			// implementation-defined; this implementation doesn't support
			// any numbering sequences at the moment
			format.primary = formatSequence
			format.token = primaryFormat
		}
	}
	return format, nil
}

// regularSeparators returns the interval at which the grouping separators
// repeat, or zero if they are not regular.
func regularSeparators(separators []groupingSeparator) int {
	if len(separators) == 0 {
		return 0
	}
	// are all the characters the same?
	sepChar := separators[0].character
	for _, separator := range separators[1:] {
		if separator.character != sepChar {
			return 0
		}
	}
	indexes := make([]int, len(separators))
	for i, separator := range separators {
		indexes[i] = separator.position
	}
	return regularInterval(indexes)
}

var defaultPresentationModifiers = map[string]string{
	"Y": "1", "M": "1", "D": "1", "d": "1", "F": "n", "W": "1", "w": "1", "X": "1", "x": "1",
	"H": "1", "h": "1", "P": "n", "m": "01", "s": "01", "f": "1", "Z": "01:01", "z": "01:01",
	"C": "n", "E": "n",
}

// dateTimePart is one part of an analysed date/time picture string: either a
// literal or a variable marker.
type dateTimePart struct {
	literal       bool
	value         string
	component     string
	presentation1 string
	presentation2 string
	ordinal       bool
	names         string
	width         *widthModifier
	integerFormat *integerFormat
	n             int
}

type widthModifier struct {
	min, max       int
	hasMin, hasMax bool
}

var whitespaceRun = regexp.MustCompile(`\s+`)

// analyseDateTimePicture analyses a date/time picture string: the format
// specifier is an array of string literals and variable markers (§9.8.4.1).
func analyseDateTimePicture(picture string) ([]*dateTimePart, error) {
	var spec []*dateTimePart
	chars := []rune(picture)
	addLiteral := func(start, end int) {
		if end > start {
			literal := string(chars[start:end])
			// replace any doubled ]] with a single ]
			literal = strings.ReplaceAll(literal, "]]", "]")
			spec = append(spec, &dateTimePart{literal: true, value: literal})
		}
	}

	start, pos := 0, 0
	for pos < len(chars) {
		if chars[pos] == '[' {
			// check it's not a doubled [[
			if pos+1 < len(chars) && chars[pos+1] == '[' {
				// literal [
				addLiteral(start, pos)
				spec = append(spec, &dateTimePart{literal: true, value: "["})
				pos += 2
				start = pos
				continue
			}
			// start of a variable marker: push the string literal (if there
			// is one) onto the array
			addLiteral(start, pos)
			start = pos
			// search forward to the closing ]
			pos = indexOfRune(chars, ']', start)
			if pos == -1 {
				// error - no closing bracket
				return nil, newError("D3135")
			}
			marker := string(chars[start+1 : pos])
			// whitespace within a variable marker is ignored
			marker = whitespaceRun.ReplaceAllString(marker, "")
			if marker == "" {
				return nil, newError("D3132").withValue("")
			}
			markerRunes := []rune(marker)
			// 1. The component specifier is always present and is always a
			// single letter.
			def := &dateTimePart{component: string(markerRunes[0])}
			// 2. The width modifier may be recognized by the presence of a comma
			comma := lastIndexOfRune(markerRunes, ',')
			presMod := ""
			if comma != -1 {
				// §9.8.4.2 The Width Modifier
				widthMod := jsSubstring(markerRunes, comma+1, len(markerRunes))
				dash := strings.Index(widthMod, "-")
				minText, maxText := widthMod, ""
				hasMax := false
				if dash != -1 {
					minText = widthMod[:dash]
					maxText = widthMod[dash+1:]
					hasMax = true
				}
				parseWidth := func(text string) (int, bool) {
					if text == "" || text == "*" {
						return 0, false
					}
					value := parseIntJS(text)
					if math.IsNaN(value) {
						return 0, false
					}
					return int(value), true
				}
				width := &widthModifier{}
				width.min, width.hasMin = parseWidth(minText)
				if hasMax {
					width.max, width.hasMax = parseWidth(maxText)
				}
				def.width = width
				presMod = jsSubstring(markerRunes, 1, comma)
			} else {
				presMod = jsSubstring(markerRunes, 1, len(markerRunes))
			}
			presModRunes := []rune(presMod)
			switch {
			case len(presModRunes) == 1:
				def.presentation1 = presMod
			case len(presModRunes) > 1:
				lastChar := string(presModRunes[len(presModRunes)-1])
				if strings.Contains("atco", lastChar) {
					def.presentation2 = lastChar
					if lastChar == "o" {
						def.ordinal = true
					}
					// 'c' means 'cardinal' and is the default (i.e. not
					// 'ordinal'); 'a' and 't' are ignored
					def.presentation1 = string(presModRunes[:len(presModRunes)-1])
				} else {
					def.presentation1 = presMod
				}
			default:
				// no presentation modifier specified - apply the default
				def.presentation1 = defaultPresentationModifiers[def.component]
			}
			if def.presentation1 == "" {
				// unknown component specifier
				return nil, newError("D3132").withValue(def.component)
			}
			switch {
			case def.presentation1[0] == 'n':
				def.names = caseLower
			case def.presentation1[0] == 'N':
				if len(def.presentation1) > 1 && def.presentation1[1] == 'n' {
					def.names = caseTitle
				} else {
					def.names = caseUpper
				}
			case strings.Contains("YMDdFWwXxHhmsf", def.component):
				integerPattern := def.presentation1
				if def.presentation2 != "" {
					integerPattern += ";" + def.presentation2
				}
				format, err := analyseIntegerPicture(integerPattern)
				if err != nil {
					return nil, err
				}
				def.integerFormat = format
				if def.width != nil && def.width.hasMin {
					if def.integerFormat.mandatoryDigits < def.width.min {
						def.integerFormat.mandatoryDigits = def.width.min
					}
				}
				if def.component == "Y" {
					// §9.8.4.4
					def.n = -1
					if def.width != nil && def.width.hasMax {
						def.n = def.width.max
						def.integerFormat.mandatoryDigits = def.n
					} else {
						w := def.integerFormat.mandatoryDigits + def.integerFormat.optionalDigits
						if w >= 2 {
							def.n = w
						}
					}
				}
				// if the previous part is also an integer with no
				// intervening markup, then its width for parsing must be
				// precisely defined
				if len(spec) > 0 {
					previousPart := spec[len(spec)-1]
					if previousPart.integerFormat != nil {
						previousPart.integerFormat.parseWidth = previousPart.integerFormat.mandatoryDigits
						previousPart.integerFormat.hasParseWidth = true
					}
				}
			}
			if def.component == "Z" || def.component == "z" {
				format, err := analyseIntegerPicture(def.presentation1)
				if err != nil {
					return nil, err
				}
				def.integerFormat = format
			}
			spec = append(spec, def)
			start = pos + 1
		}
		pos++
	}
	addLiteral(start, pos)
	return spec, nil
}

func indexOfRune(chars []rune, target rune, from int) int {
	for i := from; i < len(chars); i++ {
		if chars[i] == target {
			return i
		}
	}
	return -1
}

func lastIndexOfRune(chars []rune, target rune) int {
	for i := len(chars) - 1; i >= 0; i-- {
		if chars[i] == target {
			return i
		}
	}
	return -1
}

// jsSubstr returns the given number of characters from an offset, as
// JavaScript's substr does: a negative offset counts from the end and a
// negative length gives the empty string.
func jsSubstr(chars []rune, start, length int) string {
	if start < 0 {
		start = len(chars) + start
		if start < 0 {
			start = 0
		}
	}
	if start > len(chars) || length <= 0 {
		return ""
	}
	end := start + length
	if end > len(chars) {
		end = len(chars)
	}
	return string(chars[start:end])
}

// jsSubstrFrom returns the characters from an offset to the end.
func jsSubstrFrom(chars []rune, start int) string {
	if start < 0 {
		start = len(chars) + start
		if start < 0 {
			start = 0
		}
	}
	if start > len(chars) {
		return ""
	}
	return string(chars[start:])
}

// jsSubstring returns part of a string, as JavaScript's substring does: the
// offsets are clamped to the string and swapped if they are the wrong way
// round.
func jsSubstring(chars []rune, start, end int) string {
	clamp := func(index int) int {
		switch {
		case index < 0:
			return 0
		case index > len(chars):
			return len(chars)
		}
		return index
	}
	start, end = clamp(start), clamp(end)
	if start > end {
		start, end = end, start
	}
	return string(chars[start:end])
}

var (
	dayNames   = []string{"", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	monthNames = []string{"January", "February", "March", "April", "May", "June", "July", "August",
		"September", "October", "November", "December"}
)

const millisInADay = int64(1000 * 60 * 60 * 24)

// dateUTC returns the milliseconds since the epoch of the given date and
// time, as Date.UTC does, normalizing values that are out of range.
func dateUTC(year, month, day, hour, minute, second, millisecond int) int64 {
	if year >= 0 && year <= 99 {
		// Date.UTC maps two digit years into the twentieth century
		year += 1900
	}
	t := time.Date(year, time.Month(month+1), day, hour, minute, second, millisecond*int(time.Millisecond), time.UTC)
	return t.UnixMilli()
}

type yearMonth struct {
	year  int
	month int
}

func (ym yearMonth) nextMonth() yearMonth {
	if ym.month == 11 {
		return yearMonth{ym.year + 1, 0}
	}
	return yearMonth{ym.year, ym.month + 1}
}

func (ym yearMonth) previousMonth() yearMonth {
	if ym.month == 0 {
		return yearMonth{ym.year - 1, 11}
	}
	return yearMonth{ym.year, ym.month - 1}
}

func (ym yearMonth) nextYear() yearMonth     { return yearMonth{ym.year + 1, ym.month} }
func (ym yearMonth) previousYear() yearMonth { return yearMonth{ym.year - 1, ym.month} }

// startOfFirstWeek returns the millis at the start of the first week of the
// given year or month. ISO 8601 defines the first week of the year to be the
// week that contains the first Thursday; XPath F&O extends this definition
// to the first week of a month.
func startOfFirstWeek(ym yearMonth) int64 {
	jan1 := dateUTC(ym.year, ym.month, 1, 0, 0, 0, 0)
	dayOfJan1 := int(time.UnixMilli(jan1).UTC().Weekday())
	if dayOfJan1 == 0 {
		dayOfJan1 = 7
	}
	// if Jan 1 is Fri, Sat or Sun, then add the number of days (in millis)
	// to jan1 to get the start of week 1
	if dayOfJan1 > 4 {
		return jan1 + int64(8-dayOfJan1)*millisInADay
	}
	return jan1 - int64(dayOfJan1-1)*millisInADay
}

func deltaWeeks(start, end int64) float64 {
	return float64(end-start)/float64(millisInADay*7) + 1
}

// getDateTimeFragment returns the value of one component of a date.
func getDateTimeFragment(date time.Time, component string) any {
	return dateTimeFragment(date, component, false)
}

// dateTimeFragment returns the value of one component of a date. Every
// numeric component of a date that is not a date at all - one built from a
// timestamp or an offset that is not a number - is not a number either.
func dateTimeFragment(date time.Time, component string, invalid bool) any {
	if invalid {
		switch component {
		case "P":
			// the hour of an invalid date is not less than twelve
			return "am"
		case "C", "E":
			return "ISO"
		case "Z", "z":
			return nil
		default:
			return math.NaN()
		}
	}
	switch component {
	case "Y": // year
		return float64(date.Year())
	case "M": // month in year
		return float64(int(date.Month()))
	case "D": // day in month
		return float64(date.Day())
	case "d": // day in year
		today := dateUTC(date.Year(), int(date.Month())-1, date.Day(), 0, 0, 0, 0)
		firstJan := dateUTC(date.Year(), 0, 1, 0, 0, 0, 0)
		return float64((today-firstJan)/millisInADay + 1)
	case "F": // day of week
		value := int(date.Weekday())
		if value == 0 {
			// ISO 8601 defines days 1-7: Mon-Sun
			value = 7
		}
		return float64(value)
	case "W": // week in year
		thisYear := yearMonth{date.Year(), 0}
		startOfWeek1 := startOfFirstWeek(thisYear)
		today := dateUTC(thisYear.year, int(date.Month())-1, date.Day(), 0, 0, 0, 0)
		week := deltaWeeks(startOfWeek1, today)
		if week > 52 {
			// might be first week of the following year
			if today >= startOfFirstWeek(thisYear.nextYear()) {
				week = 1
			}
		} else if week < 1 {
			// must be end of the previous year
			week = deltaWeeks(startOfFirstWeek(thisYear.previousYear()), today)
		}
		return math.Floor(week)
	case "w": // week in month
		thisMonth := yearMonth{date.Year(), int(date.Month()) - 1}
		startOfWeek1 := startOfFirstWeek(thisMonth)
		today := dateUTC(thisMonth.year, thisMonth.month, date.Day(), 0, 0, 0, 0)
		week := deltaWeeks(startOfWeek1, today)
		if week > 4 {
			// might be first week of the following month
			if today >= startOfFirstWeek(thisMonth.nextMonth()) {
				week = 1
			}
		} else if week < 1 {
			// must be end of the previous month
			week = deltaWeeks(startOfFirstWeek(thisMonth.previousMonth()), today)
		}
		return math.Floor(week)
	case "X": // ISO week-numbering year
		thisYear := yearMonth{date.Year(), 0}
		startOfISOYear := startOfFirstWeek(thisYear)
		endOfISOYear := startOfFirstWeek(thisYear.nextYear())
		now := date.UnixMilli()
		switch {
		case now < startOfISOYear:
			return float64(thisYear.year - 1)
		case now >= endOfISOYear:
			return float64(thisYear.year + 1)
		default:
			return float64(thisYear.year)
		}
	case "x": // ISO week-numbering month
		thisMonth := yearMonth{date.Year(), int(date.Month()) - 1}
		startOfISOMonth := startOfFirstWeek(thisMonth)
		nextMonth := thisMonth.nextMonth()
		endOfISOMonth := startOfFirstWeek(nextMonth)
		now := date.UnixMilli()
		switch {
		case now < startOfISOMonth:
			return float64(thisMonth.previousMonth().month + 1)
		case now >= endOfISOMonth:
			return float64(nextMonth.month + 1)
		default:
			return float64(thisMonth.month + 1)
		}
	case "H": // hour in day (24 hours)
		return float64(date.Hour())
	case "h": // hour in half-day (12 hours)
		value := date.Hour() % 12
		if value == 0 {
			value = 12
		}
		return float64(value)
	case "P": // am/pm marker
		if date.Hour() >= 12 {
			return "pm"
		}
		return "am"
	case "m": // minute in hour
		return float64(date.Minute())
	case "s": // second in minute
		return float64(date.Second())
	case "f": // fractional seconds
		return float64(date.Nanosecond() / int(time.Millisecond))
	case "Z", "z":
		// since the date is constructed from epoch millis, the timezone
		// component is always UTC
		return nil
	case "C": // calendar name
		return "ISO"
	case "E": // era
		return "ISO"
	}
	return nil
}

const iso8601Picture = "[Y0001]-[M01]-[D01]T[H01]:[m01]:[s01].[f001][Z01:01t]"

// formatDateTime formats a timestamp as specified by the XPath
// fn:format-dateTime function.
func formatDateTime(millis float64, picture string, hasPicture bool, timezone string, hasTimezone bool) (string, error) {
	offsetHours := 0.0
	offsetMinutes := 0.0

	if hasTimezone {
		// parse the hour and minute offsets, assuming the format +hhmm
		offset := parseIntJS(timezone)
		offsetHours = math.Floor(offset / 100)
		offsetMinutes = math.Mod(offset, 100)
	}

	// The timestamp is not a date at all when the offset is not a number,
	// or when it falls outside the range a date can hold.
	shifted := millis + (float64(60*offsetHours)+offsetMinutes)*60*1000
	invalid := math.IsNaN(shifted) || math.Abs(shifted) > 8.64e15
	dateTime := time.UnixMilli(0).UTC()
	if !invalid {
		dateTime = time.UnixMilli(int64(shifted)).UTC()
	}

	formatComponent := func(date time.Time, markerSpec *dateTimePart) (string, error) {
		componentValue := dateTimeFragment(date, markerSpec.component, invalid)

		// §9.8.4.3 Formatting Integer-Valued Date/Time Components
		switch {
		case strings.Contains("YMDdFWwXxHhms", markerSpec.component):
			number, _ := componentValue.(float64)
			if markerSpec.component == "Y" {
				// §9.8.4.4 Formatting the Year Component
				if markerSpec.n != -1 {
					number = math.Mod(number, math.Pow(10, float64(markerSpec.n)))
				}
			}
			if markerSpec.names != "" {
				// The name of the month or the day, which a component that
				// is not a number has none of.
				var name any
				switch markerSpec.component {
				case "M", "x":
					if index := int(number) - 1; !math.IsNaN(number) && index >= 0 && index < len(monthNames) {
						name = monthNames[index]
					}
				case "F":
					if index := int(number); !math.IsNaN(number) && index >= 0 && index < len(dayNames) {
						name = dayNames[index]
					}
				default:
					return "", newError("D3133").withValue(markerSpec.component)
				}
				text, ok := name.(string)
				if !ok {
					return jsToString(name), nil
				}
				switch markerSpec.names {
				case caseUpper:
					text = toUpperCase(text)
				case caseLower:
					text = toLowerCase(text)
				}
				if markerSpec.width != nil && markerSpec.width.hasMax && len(text) > markerSpec.width.max {
					text = text[:markerSpec.width.max]
				}
				return text, nil
			}
			return formatInteger(number, markerSpec.integerFormat)
		case markerSpec.component == "f":
			number, _ := componentValue.(float64)
			return formatInteger(number, markerSpec.integerFormat)
		case markerSpec.component == "Z" || markerSpec.component == "z":
			// §9.8.4.6 Formatting timezones
			offset := float64(offsetHours*100) + offsetMinutes
			var text string
			if markerSpec.integerFormat.regular {
				formatted, err := formatInteger(offset, markerSpec.integerFormat)
				if err != nil {
					return "", err
				}
				text = formatted
			} else {
				numDigits := markerSpec.integerFormat.mandatoryDigits
				switch {
				case numDigits == 1 || numDigits == 2:
					formatted, err := formatInteger(offsetHours, markerSpec.integerFormat)
					if err != nil {
						return "", err
					}
					text = formatted
					if offsetMinutes != 0 {
						minutes, err := analyseIntegerPicture("00")
						if err != nil {
							return "", err
						}
						formattedMinutes, err := formatInteger(math.Floor(offsetMinutes), minutes)
						if err != nil {
							return "", err
						}
						text += ":" + formattedMinutes
					}
				case numDigits == 3 || numDigits == 4:
					formatted, err := formatInteger(offset, markerSpec.integerFormat)
					if err != nil {
						return "", err
					}
					text = formatted
				default:
					err := newError("D3134")
					if markerSpec.integerFormat.primary == formatDecimal {
						// only a decimal pattern has a number of digits
						err.withValue(float64(numDigits))
					}
					return "", err
				}
			}
			if offset >= 0 {
				text = "+" + text
			}
			if markerSpec.component == "z" {
				text = "GMT" + text
			}
			if offset == 0 && markerSpec.presentation2 == "t" {
				text = "Z"
			}
			return text, nil
		case markerSpec.component == "P":
			// §9.8.4.7 Formatting Other Components
			text, _ := componentValue.(string)
			// getDateTimeFragment always returns am/pm in lower case
			if markerSpec.names == caseUpper {
				text = strings.ToUpper(text)
			}
			return text, nil
		}
		// Any other component, including one this implementation does not
		// know, is written as it stands.
		return jsToString(componentValue), nil
	}

	if !hasPicture {
		// default to ISO 8601 format
		picture = iso8601Picture
	}
	formatSpec, err := analyseDateTimePicture(picture)
	if err != nil {
		return "", err
	}

	var result strings.Builder
	for _, part := range formatSpec {
		if part.literal {
			result.WriteString(part.value)
			continue
		}
		text, err := formatComponent(dateTime, part)
		if err != nil {
			return "", err
		}
		result.WriteString(text)
	}
	return result.String(), nil
}

// parseIntJS parses the leading integer of a string, as parseInt does.
func parseIntJS(text string) float64 {
	text = strings.TrimSpace(text)
	end := 0
	if end < len(text) && (text[end] == '+' || text[end] == '-') {
		end++
	}
	start := end
	for end < len(text) && text[end] >= '0' && text[end] <= '9' {
		end++
	}
	if end == start {
		return math.NaN()
	}
	value, err := strconv.ParseFloat(text[:end], 64)
	if err != nil {
		return math.NaN()
	}
	return value
}

// matcherPart is one part of the pattern that a date/time picture string is
// parsed with.
type matcherPart struct {
	regex     string
	component string
	parse     func(value string) any
}

// generateDateTimeRegex generates the parts of the pattern that parses a
// timestamp written in the given format.
func generateDateTimeRegex(spec []*dateTimePart) ([]matcherPart, error) {
	parts := make([]matcherPart, 0, len(spec))
	for _, part := range spec {
		res := matcherPart{component: part.component}
		switch {
		case part.literal:
			res.regex = regexp.QuoteMeta(part.value)
		case part.component == "Z" || part.component == "z":
			// timezone
			var separator *groupingSeparator
			if part.integerFormat.regular {
				separator = &part.integerFormat.regularSeparator
			}
			res.regex = ""
			if part.component == "z" {
				res.regex = "GMT"
			}
			res.regex += "[-+][0-9]+"
			if separator != nil {
				res.regex += regexp.QuoteMeta(separator.character) + "[0-9]+"
			}
			component := part.component
			res.parse = func(value string) any {
				if component == "z" {
					value = value[3:] // remove the leading GMT
				}
				offsetHours, offsetMinutes := 0.0, 0.0
				if separator != nil {
					index := strings.Index(value, separator.character)
					offsetHours = parseIntJS(value[:index])
					offsetMinutes = parseIntJS(value[index+1:])
				} else {
					// depends on the number of digits
					numdigits := len(value) - 1
					if numdigits <= 2 {
						// just hour offset
						offsetHours = parseIntJS(value)
					} else {
						offsetHours = parseIntJS(value[:3])
						offsetMinutes = parseIntJS(value[3:])
					}
				}
				return float64(offsetHours*60) + offsetMinutes
			}
		case part.component == "f":
			res.regex = "[0-9]+"
			res.parse = func(value string) any {
				if len(value) > 3 {
					value = value[:3]
				}
				fraction, err := strconv.ParseFloat("0."+value, 64)
				if err != nil {
					return math.NaN()
				}
				return fraction * 1000
			}
		case part.integerFormat != nil:
			matcher, err := generateIntegerRegex(part.integerFormat)
			if err != nil {
				return nil, err
			}
			matcher.component = part.component
			res = matcher
		default:
			// must be a month or day name
			res.regex = "[a-zA-Z]+"
			lookup := map[string]float64{}
			switch part.component {
			case "M", "x":
				for index, name := range monthNames {
					if part.width != nil && part.width.hasMax && part.width.max > 0 && part.width.max < len(name) {
						name = name[:part.width.max]
					}
					lookup[name] = float64(index + 1)
				}
			case "F":
				for index, name := range dayNames {
					if index == 0 {
						continue
					}
					if part.width != nil && part.width.hasMax && part.width.max > 0 && part.width.max < len(name) {
						name = name[:part.width.max]
					}
					lookup[name] = float64(index)
				}
			case "P":
				lookup = map[string]float64{"am": 0, "AM": 0, "pm": 1, "PM": 1}
			default:
				// unsupported 'name' option for this component
				return nil, newError("D3133").withValue(part.component)
			}
			res.parse = func(value string) any {
				if found, ok := lookup[value]; ok {
					return found
				}
				return nil
			}
		}
		parts = append(parts, res)
	}
	return parts, nil
}

// generateIntegerRegex generates the pattern that parses an integer written
// in the given format.
func generateIntegerRegex(format *integerFormat) (matcherPart, error) {
	isUpper := format.letterCase == caseUpper
	var res matcherPart
	switch format.primary {
	case formatLetters:
		if isUpper {
			res.regex = "[A-Z]+"
		} else {
			res.regex = "[a-z]+"
		}
		res.parse = func(value string) any {
			aChar := 'a'
			if isUpper {
				aChar = 'A'
			}
			return lettersToDecimal(value, aChar)
		}
	case formatRoman:
		if isUpper {
			res.regex = "[MDCLXVI]+"
		} else {
			res.regex = "[mdclxvi]+"
		}
		res.parse = func(value string) any {
			if !isUpper {
				value = strings.ToUpper(value)
			}
			return romanToDecimal(value)
		}
	case formatWords:
		var words []string
		words = append(words, wordValues.Keys()...)
		words = append(words, "and", `[\-, ]`)
		res.regex = "(?:" + strings.Join(words, "|") + ")+"
		res.parse = func(value string) any {
			return wordsToNumber(strings.ToLower(value))
		}
	case formatDecimal:
		res.regex = "[0-9]"
		if format.hasParseWidth && format.parseWidth > 0 {
			res.regex += "{" + strconv.Itoa(format.parseWidth) + "}"
		} else {
			res.regex += "+"
		}
		if format.ordinal {
			// ordinals
			res.regex += "(?:th|st|nd|rd)"
		}
		res.parse = func(value string) any {
			digits := value
			if format.ordinal {
				// strip off the suffix
				digits = digits[:len(digits)-2]
			}
			// strip out the separators
			if format.regular {
				digits = strings.ReplaceAll(digits, ",", "")
			} else {
				for _, separator := range format.groupingSeparator {
					digits = strings.ReplaceAll(digits, separator.character, "")
				}
			}
			if format.zeroCode != '0' {
				var sb strings.Builder
				for _, char := range digits {
					sb.WriteRune(char - format.zeroCode + '0')
				}
				digits = sb.String()
			}
			return parseIntJS(digits)
		}
	case formatSequence:
		return res, newError("D3130").withValue(format.token)
	}
	return res, nil
}

// functionParseInteger parses a string containing an integer as specified by
// the picture string.
func functionParseInteger(args []any) (any, error) {
	value, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	picture, _ := argString(args, 1)
	format, err := analyseIntegerPicture(picture)
	if err != nil {
		return nil, err
	}
	matcher, err := generateIntegerRegex(format)
	if err != nil {
		return nil, err
	}
	return matcher.parse(value), nil
}

// parseDateTime parses a string containing a timestamp as specified by the
// picture string, returning the milliseconds since the epoch.
func parseDateTime(timestamp, picture string, now time.Time) (any, error) {
	spec, err := analyseDateTimePicture(picture)
	if err != nil {
		return nil, err
	}
	matchSpec, err := generateDateTimeRegex(spec)
	if err != nil {
		return nil, err
	}
	pattern := "(?i)^"
	for _, part := range matchSpec {
		pattern += "(" + part.regex + ")"
	}
	pattern += "$"
	matcher, err := regexp.Compile(pattern)
	if err != nil {
		return nil, nil
	}
	info := matcher.FindStringSubmatch(timestamp)
	if info == nil {
		return nil, nil
	}

	// Validate what we've just parsed: do we have enough information to
	// create a timestamp?
	//
	// The date is specified by one of:
	//    {Y, M, D}    (dateA)
	// or {Y, d}       (dateB)
	// or {Y, x, w, F} (dateC)
	// or {X, W, F}    (dateD)
	// The time is specified by one of:
	//    {H, m, s, f}    (timeA)
	// or {P, h, m, s, f} (timeB)
	//
	//        Y X M x W w d D F P H h m s f Z
	// dateA  1 0 1 0 0 0 0 1 ?                     0 - must not appear
	// dateB  1 0 0 0 0 0 1 0 ?                     1 - can appear - relevant
	// dateC  0 1 0 1 0 1 0 0 1                     ? - can appear - ignored
	// dateD  0 1 0 0 1 0 0 0 1
	// timeA                    0 1 0 1 1 1
	// timeB                    1 0 1 1 1 1
	const (
		dmA = 161 // binary 10100001
		dmB = 130 // binary 10000010
		dmC = 84  // binary 01010100
		dmD = 72  // binary 01001000
		tmA = 23  // binary 010111
		tmB = 47  // binary 101111
	)

	components := map[string]float64{}
	for i := 1; i < len(info); i++ {
		part := matchSpec[i-1]
		if part.parse == nil {
			continue
		}
		value := part.parse(info[i])
		if number, ok := value.(float64); ok {
			components[part.component] = number
		}
	}
	if len(components) == 0 {
		// nothing specified
		return nil, nil
	}

	mask := 0
	shift := func(part string) {
		mask <<= 1
		if value, ok := components[part]; ok && jsTruthy(value) {
			mask++
		}
	}
	isType := func(typ int) bool {
		// shouldn't match any 0's, must match at least one 1
		return (^typ&mask) == 0 && (typ&mask) != 0
	}

	for _, part := range "YXMxWwdD" {
		shift(string(part))
	}
	dateA := isType(dmA)
	dateB := !dateA && isType(dmB)
	dateC := isType(dmC)
	dateD := !dateC && isType(dmD)

	mask = 0
	for _, part := range "PHhmsf" {
		shift(string(part))
	}
	timeA := isType(tmA)
	timeB := !timeA && isType(tmB)

	// there should only be zero or one date type and zero or one time type
	dateComps := "YMD"
	switch {
	case dateB:
		dateComps = "YD"
	case dateC:
		dateComps = "XxwF"
	case dateD:
		dateComps = "XWF"
	}
	timeComps := "Hmsf"
	if timeB {
		timeComps = "Phmsf"
	}
	comps := dateComps + timeComps

	// Step through the candidate parts from most significant to least
	// significant, defaulting the most significant unspecified parts to the
	// current timestamp and the least significant to zero. If there are any
	// gaps between the specified parts, raise an error.
	startSpecified := false
	endSpecified := false
	for _, component := range comps {
		part := string(component)
		if _, ok := components[part]; !ok {
			if startSpecified {
				// past the specified block - default to zero
				value := 0.0
				if strings.Contains("MDd", part) {
					value = 1
				}
				components[part] = value
				endSpecified = true
			} else {
				// haven't hit the specified block yet, default to the
				// current timestamp
				if value, ok := getDateTimeFragment(now, part).(float64); ok {
					components[part] = value
				}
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
		// millis for the 1st Jan of that year (at 00:00 UTC)
		firstJan := dateUTC(int(components["Y"]), 0, 1, 0, 0, 0, 0)
		offsetMillis := int64(components["d"]-1) * millisInADay
		derived := time.UnixMilli(firstJan + offsetMillis).UTC()
		components["M"] = float64(int(derived.Month()) - 1)
		components["D"] = float64(derived.Day())
	}
	if dateC {
		// parsing this format is not currently supported
		return nil, newError("D3136")
	}
	if dateD {
		// parsing this format (ISO week date) is not currently supported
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

	// A component that is not a number, or a date beyond the range a date
	// can hold, makes the whole timestamp not a number.
	for _, part := range []string{"Y", "M", "D", "H", "m", "s", "f"} {
		if math.IsNaN(components[part]) {
			return math.NaN(), nil
		}
	}
	millis := float64(dateUTC(int(components["Y"]), int(components["M"]), int(components["D"]),
		int(components["H"]), int(components["m"]), int(components["s"]), int(components["f"])))
	if offset, ok := components["Z"]; ok && offset != 0 {
		millis -= offset * 60 * 1000
	} else if offset, ok := components["z"]; ok && offset != 0 {
		millis -= offset * 60 * 1000
	}
	if math.IsNaN(millis) || math.Abs(millis) > 8.64e15 {
		return math.NaN(), nil
	}
	return millis, nil
}

// iso8601Regex matches an ISO 8601 formatted timestamp.
var iso8601Regex = regexp.MustCompile(`^\d{4}(-[01]\d)?(-[0-3]\d)?(T[0-2]\d:[0-5]\d:[0-5]\d)?(\.\d+)?([+-][0-2]\d:?[0-5]\d|Z)?$`)

// functionToMillis converts an ISO 8601 timestamp to milliseconds since the
// epoch.
func functionToMillis(ctx *callContext, args []any) (any, error) {
	timestamp, ok := argString(args, 0)
	// undefined inputs always return undefined
	if !ok {
		return nil, nil
	}
	picture, hasPicture := argString(args, 1)
	if !hasPicture {
		if !iso8601Regex.MatchString(timestamp) {
			return nil, newError("D3110").withValue(timestamp)
		}
		return parseISO8601(timestamp), nil
	}
	return parseDateTime(timestamp, picture, ctx.exec.timestamp.UTC())
}

// parseISO8601 parses an ISO 8601 timestamp, as Date.parse does.
func parseISO8601(timestamp string) float64 {
	match := iso8601Regex.FindStringSubmatch(timestamp)
	if match == nil {
		return math.NaN()
	}
	year, err := strconv.Atoi(timestamp[:4])
	if err != nil {
		return math.NaN()
	}
	month, day := 1, 1
	if match[1] != "" {
		month, _ = strconv.Atoi(match[1][1:])
	}
	if match[2] != "" {
		day, _ = strconv.Atoi(match[2][1:])
	}
	hour, minute, second, millis := 0, 0, 0, 0
	if match[3] != "" {
		hour, _ = strconv.Atoi(match[3][1:3])
		minute, _ = strconv.Atoi(match[3][4:6])
		second, _ = strconv.Atoi(match[3][7:9])
	}
	if match[4] != "" {
		if match[3] == "" {
			// a fraction without a time of day is not a date
			return math.NaN()
		}
		fraction := match[4][1:]
		for len(fraction) < 3 {
			fraction += "0"
		}
		millis, _ = strconv.Atoi(fraction[:3])
	}
	// The day of the month may be out of range for the month, which rolls
	// over into the next one, but the fields themselves have to be in range.
	if month < 1 || month > 12 || day < 1 || day > 31 ||
		hour > 24 || (hour == 24 && (minute > 0 || second > 0 || millis > 0)) {
		return math.NaN()
	}
	value := time.Date(year, time.Month(month), day, hour, minute, second,
		millis*int(time.Millisecond), time.UTC).UnixMilli()
	if zone := match[5]; zone != "" && zone != "Z" {
		sign := int64(1)
		if zone[0] == '-' {
			sign = -1
		}
		zone = strings.ReplaceAll(zone[1:], ":", "")
		offsetHours, _ := strconv.Atoi(zone[:2])
		offsetMinutes, _ := strconv.Atoi(zone[2:])
		value -= sign * int64(offsetHours*60+offsetMinutes) * 60 * 1000
	}
	return float64(value)
}

// functionFromMillis converts milliseconds since the epoch to a formatted
// timestamp.
func functionFromMillis(args []any) (any, error) {
	millis, ok := argNumber(args, 0)
	// undefined inputs always return undefined
	if !ok {
		return nil, nil
	}
	picture, hasPicture := argString(args, 1)
	timezone, hasTimezone := argString(args, 2)
	return formatDateTime(millis, picture, hasPicture, timezone, hasTimezone)
}
