package jsonata

import (
	"math"
	"strings"
)

// This file implements $formatNumber, which follows the XPath F&O spec for
// format-number, and the radix conversion that $formatBase uses.

// numberFormatProperties are the locale defaults that $formatNumber uses, with
// the entries of the options argument overriding them.
type numberFormatProperties struct {
	decimalSeparator  string
	groupingSeparator string
	exponentSeparator string
	infinity          string
	minusSign         string
	nan               string
	percent           string
	perMille          string
	zeroDigit         string
	digit             string
	patternSeparator  string
}

// formatNumber formats a number into a decimal string representation using the
// XPath 3.1 F&O fn:format-number spec.
func formatNumber(value float64, picture string, options Value) (string, error) {
	props := numberFormatProperties{
		decimalSeparator:  ".",
		groupingSeparator: ",",
		exponentSeparator: "e",
		infinity:          "Infinity",
		minusSign:         "-",
		nan:               "NaN",
		percent:           "%",
		perMille:          "‰",
		zeroDigit:         "0",
		digit:             "#",
		patternSeparator:  ";",
	}
	if !options.IsUndefined() && options.Kind == KindObject {
		for _, key := range valueKeys(options) {
			v := options.O.Get(key)
			if v.Kind != KindString {
				continue
			}
			switch key {
			case "decimal-separator":
				props.decimalSeparator = v.S
			case "grouping-separator":
				props.groupingSeparator = v.S
			case "exponent-separator":
				props.exponentSeparator = v.S
			case "infinity":
				props.infinity = v.S
			case "minus-sign":
				props.minusSign = v.S
			case "NaN":
				props.nan = v.S
			case "percent":
				props.percent = v.S
			case "per-mille":
				props.perMille = v.S
			case "zero-digit":
				props.zeroDigit = v.S
			case "digit":
				props.digit = v.S
			case "pattern-separator":
				props.patternSeparator = v.S
			}
		}
	}

	decimalDigitFamily := make([]string, 0, 10)
	zeroCharCode := int(props.zeroDigit[0])
	for ii := zeroCharCode; ii < zeroCharCode+10; ii++ {
		decimalDigitFamily = append(decimalDigitFamily, string(rune(ii)))
	}
	activeChars := append(append([]string{}, decimalDigitFamily...),
		props.decimalSeparator, props.exponentSeparator, props.groupingSeparator, props.digit, props.patternSeparator)

	subPictures := jsStringSplit(picture, props.patternSeparator)
	if len(subPictures) > 2 {
		return "", &Error{Code: "D3080"}
	}

	splitParts := func(subpicture string) numberPictureParts {
		var parts numberPictureParts
		parts.subpicture = subpicture
		// the prefix is everything before the first active character
		prefix := ""
		for ii := 0; ii < jsLength(subpicture); ii++ {
			ch := jsCharAt(subpicture, ii)
			if containsStr(activeChars, ch) && ch != props.exponentSeparator {
				prefix = jsSubstring(subpicture, 0, ii)
				break
			}
		}
		suffix := ""
		for ii := jsLength(subpicture) - 1; ii >= 0; ii-- {
			ch := jsCharAt(subpicture, ii)
			if containsStr(activeChars, ch) && ch != props.exponentSeparator {
				suffix = jsSubstring(subpicture, ii+1, jsLength(subpicture))
				break
			}
		}
		parts.prefix = prefix
		parts.suffix = suffix
		parts.activePart = jsSubstring(subpicture, jsLength(prefix), jsLength(subpicture)-jsLength(suffix))
		exponentPosition := jsIndexOf(subpicture, props.exponentSeparator, jsLength(prefix))
		if exponentPosition == -1 || exponentPosition > jsLength(subpicture)-jsLength(suffix) {
			parts.mantissaPart = parts.activePart
		} else {
			parts.mantissaPart = jsSubstring(parts.activePart, 0, exponentPosition)
			parts.exponentPart = jsSubstring(parts.activePart, exponentPosition+1, jsLength(parts.activePart))
			parts.hasExponentPart = true
		}
		decimalPosition := jsIndexOf(parts.mantissaPart, props.decimalSeparator, 0)
		if decimalPosition == -1 {
			parts.integerPart = parts.mantissaPart
			parts.fractionalPart = parts.suffix
		} else {
			parts.integerPart = jsSubstring(parts.mantissaPart, 0, decimalPosition)
			parts.fractionalPart = jsSubstring(parts.mantissaPart, decimalPosition+1, jsLength(parts.mantissaPart))
		}
		return parts
	}

	// validate the picture string, F&O 4.7.3
	validate := func(parts numberPictureParts) *Error {
		subpicture := parts.subpicture
		var errCode string
		decimalPos := jsIndexOf(subpicture, props.decimalSeparator, 0)
		if decimalPos != jsLastIndexOf(subpicture, props.decimalSeparator) {
			errCode = "D3081"
		}
		if jsIndexOf(subpicture, props.percent, 0) != jsLastIndexOf(subpicture, props.percent) {
			errCode = "D3082"
		}
		if jsIndexOf(subpicture, props.perMille, 0) != jsLastIndexOf(subpicture, props.perMille) {
			errCode = "D3083"
		}
		if jsIndexOf(subpicture, props.percent, 0) != -1 && jsIndexOf(subpicture, props.perMille, 0) != -1 {
			errCode = "D3084"
		}
		valid := false
		for ii := 0; ii < jsLength(parts.mantissaPart); ii++ {
			ch := jsCharAt(parts.mantissaPart, ii)
			if containsStr(decimalDigitFamily, ch) || ch == props.digit {
				valid = true
				break
			}
		}
		if !valid {
			errCode = "D3085"
		}
		var charTypes strings.Builder
		for ii := 0; ii < jsLength(parts.activePart); ii++ {
			if containsStr(activeChars, jsCharAt(parts.activePart, ii)) {
				charTypes.WriteString("a")
			} else {
				charTypes.WriteString("p")
			}
		}
		if strings.Contains(charTypes.String(), "p") {
			errCode = "D3086"
		}
		if decimalPos != -1 {
			if jsCharAt(subpicture, decimalPos-1) == props.groupingSeparator || jsCharAt(subpicture, decimalPos+1) == props.groupingSeparator {
				errCode = "D3087"
			}
		} else if jsCharAt(parts.integerPart, jsLength(parts.integerPart)-1) == props.groupingSeparator {
			errCode = "D3088"
		}
		if strings.Contains(subpicture, props.groupingSeparator+props.groupingSeparator) {
			errCode = "D3089"
		}
		optionalDigitPos := jsIndexOf(parts.integerPart, props.digit, 0)
		if optionalDigitPos != -1 {
			head := jsSubstring(parts.integerPart, 0, optionalDigitPos)
			if countAny(head, decimalDigitFamily) > 0 {
				errCode = "D3090"
			}
		}
		optionalDigitPos = jsLastIndexOf(parts.fractionalPart, props.digit)
		if optionalDigitPos != -1 {
			tail := jsSubstring(parts.fractionalPart, optionalDigitPos, jsLength(parts.fractionalPart))
			if countAny(tail, decimalDigitFamily) > 0 {
				errCode = "D3091"
			}
		}
		exponentExists := parts.hasExponentPart
		if exponentExists && jsLength(parts.exponentPart) > 0 &&
			(jsIndexOf(subpicture, props.percent, 0) != -1 || jsIndexOf(subpicture, props.perMille, 0) != -1) {
			errCode = "D3092"
		}
		if exponentExists && (jsLength(parts.exponentPart) == 0 || countNotIn(parts.exponentPart, decimalDigitFamily) > 0) {
			errCode = "D3093"
		}
		if errCode != "" {
			return &Error{Code: errCode}
		}
		return nil
	}

	// analyse the picture string, F&O 4.7.4
	analyse := func(parts numberPictureParts) numberPictureVariables {
		getGroupingPositions := func(part string, toLeft bool) []int {
			var positions []int
			groupingPosition := jsIndexOf(part, props.groupingSeparator, 0)
			for groupingPosition != -1 {
				var charsToTheRight int
				if toLeft {
					charsToTheRight = countDigitsOrHash(jsSubstring(part, 0, groupingPosition), decimalDigitFamily, props.digit)
				} else {
					charsToTheRight = countDigitsOrHash(jsSubstring(part, groupingPosition, jsLength(part)), decimalDigitFamily, props.digit)
				}
				positions = append(positions, charsToTheRight)
				groupingPosition = jsIndexOf(parts.integerPart, props.groupingSeparator, groupingPosition+1)
			}
			return positions
		}
		var vars numberPictureVariables
		vars.integerPartGroupingPositions = getGroupingPositions(parts.integerPart, false)
		vars.regularGrouping = regularGrouping(vars.integerPartGroupingPositions)
		vars.fractionalPartGroupingPositions = getGroupingPositions(parts.fractionalPart, true)
		vars.minimumIntegerPartSize = countAny(parts.integerPart, decimalDigitFamily)
		vars.scalingFactor = vars.minimumIntegerPartSize
		vars.minimumFractionalPartSize = countAny(parts.fractionalPart, decimalDigitFamily)
		vars.maximumFractionalPartSize = countAnyOrHash(parts.fractionalPart, decimalDigitFamily, props.digit)
		exponentPresent := parts.hasExponentPart
		if vars.minimumIntegerPartSize == 0 && vars.maximumFractionalPartSize == 0 {
			if exponentPresent {
				vars.minimumFractionalPartSize = 1
				vars.maximumFractionalPartSize = 1
			} else {
				vars.minimumIntegerPartSize = 1
			}
		}
		if exponentPresent && vars.minimumIntegerPartSize == 0 && jsIndexOf(parts.integerPart, props.digit, 0) != -1 {
			vars.minimumIntegerPartSize = 1
		}
		if vars.minimumIntegerPartSize == 0 && vars.minimumFractionalPartSize == 0 {
			vars.minimumFractionalPartSize = 1
		}
		if exponentPresent {
			vars.minimumExponentSize = countAny(parts.exponentPart, decimalDigitFamily)
			vars.hasExponent = true
		}
		vars.prefix = parts.prefix
		vars.suffix = parts.suffix
		vars.picture = parts.subpicture
		return vars
	}

	parts := make([]numberPictureParts, 0, len(subPictures))
	for _, sp := range subPictures {
		parts = append(parts, splitParts(sp))
	}
	for _, p := range parts {
		if err := validate(p); err != nil {
			return "", err
		}
	}
	variables := make([]numberPictureVariables, 0, len(parts))
	for _, p := range parts {
		variables = append(variables, analyse(p))
	}

	minusSign := props.minusSign
	zeroDigit := props.zeroDigit
	decimalSeparator := props.decimalSeparator
	groupingSeparator := props.groupingSeparator

	if len(variables) == 1 {
		second := variables[0]
		second.prefix = minusSign + second.prefix
		variables = append(variables, second)
	}

	// format the number
	var pic numberPictureVariables
	if value >= 0 {
		pic = variables[0]
	} else {
		pic = variables[1]
	}
	var adjustedNumber float64
	if strings.Contains(pic.picture, props.percent) {
		adjustedNumber = value * 100
	} else if strings.Contains(pic.picture, props.perMille) {
		adjustedNumber = value * 1000
	} else {
		adjustedNumber = value
	}
	var mantissa, exponent float64
	hasExponent := false
	if pic.minimumExponentSize == 0 {
		mantissa = adjustedNumber
	} else {
		// mantissa * 10^exponent = adjustedNumber
		maxMantissa := math.Pow(10, float64(pic.scalingFactor))
		minMantissa := math.Pow(10, float64(pic.scalingFactor-1))
		mantissa = adjustedNumber
		exponent = 0
		hasExponent = true
		if mantissa != 0 {
			for math.Abs(mantissa) < minMantissa {
				mantissa *= 10
				exponent--
			}
			for math.Abs(mantissa) > maxMantissa {
				mantissa /= 10
				exponent++
			}
		}
	}
	roundedNumber := jsRoundWithPrecision(mantissa, pic.maximumFractionalPartSize)
	makeString := func(v float64, dp int) string {
		str := jsToFixed(math.Abs(v), dp)
		if zeroDigit != "0" {
			var out strings.Builder
			for _, ch := range str {
				if ch >= '0' && ch <= '9' {
					out.WriteString(decimalDigitFamily[int(ch-'0')])
				} else {
					out.WriteRune(ch)
				}
			}
			str = out.String()
		}
		return str
	}
	stringValue := makeString(roundedNumber, pic.maximumFractionalPartSize)
	decimalPos := jsIndexOf(stringValue, ".", 0)
	if decimalPos == -1 {
		stringValue = stringValue + decimalSeparator
	} else {
		stringValue = strings.Replace(stringValue, ".", decimalSeparator, 1)
	}
	for jsCharAt(stringValue, 0) == zeroDigit {
		stringValue = jsSubstring(stringValue, 1, jsLength(stringValue))
	}
	for jsCharAt(stringValue, jsLength(stringValue)-1) == zeroDigit {
		stringValue = jsSubstring(stringValue, 0, jsLength(stringValue)-1)
	}
	// bullets 8 & 9
	decimalPos = jsIndexOf(stringValue, decimalSeparator, 0)
	padLeft := pic.minimumIntegerPartSize - decimalPos
	padRight := pic.minimumFractionalPartSize - (jsLength(stringValue) - decimalPos - 1)
	if padLeft > 0 {
		stringValue = strings.Repeat(zeroDigit, padLeft) + stringValue
	}
	if padRight > 0 {
		stringValue = stringValue + strings.Repeat(zeroDigit, padRight)
	}
	decimalPos = jsIndexOf(stringValue, decimalSeparator, 0)
	// bullet 10
	if pic.regularGrouping > 0 {
		groupCount := (decimalPos - 1) / pic.regularGrouping
		for group := 1; group <= groupCount; group++ {
			pos := decimalPos - group*pic.regularGrouping
			stringValue = jsStrSlice(stringValue, 0, pos) + groupingSeparator + jsStrSlice(stringValue, pos, jsLength(stringValue))
		}
	} else {
		for _, pos := range pic.integerPartGroupingPositions {
			stringValue = jsStrSlice(stringValue, 0, decimalPos-pos) + groupingSeparator + jsStrSlice(stringValue, decimalPos-pos, jsLength(stringValue))
			decimalPos++
		}
	}
	// bullet 11
	decimalPos = jsIndexOf(stringValue, decimalSeparator, 0)
	for _, pos := range pic.fractionalPartGroupingPositions {
		stringValue = jsStrSlice(stringValue, 0, pos+decimalPos+1) + groupingSeparator + jsStrSlice(stringValue, pos+decimalPos+1, jsLength(stringValue))
	}
	// bullet 12
	decimalPos = jsIndexOf(stringValue, decimalSeparator, 0)
	if !strings.Contains(pic.picture, decimalSeparator) || decimalPos == jsLength(stringValue)-1 {
		stringValue = jsSubstring(stringValue, 0, jsLength(stringValue)-1)
	}
	// bullet 13
	if hasExponent {
		stringExponent := makeString(exponent, 0)
		padLeft = pic.minimumExponentSize - jsLength(stringExponent)
		if padLeft > 0 {
			stringExponent = strings.Repeat(zeroDigit, padLeft) + stringExponent
		}
		stringValue = stringValue + props.exponentSeparator
		if exponent < 0 {
			stringValue = stringValue + minusSign
		}
		stringValue = stringValue + stringExponent
	}
	// bullet 14
	return pic.prefix + stringValue + pic.suffix, nil
}

// numberPictureParts is a sub picture of a $formatNumber picture string, split
// into its parts.
type numberPictureParts struct {
	subpicture      string
	prefix          string
	suffix          string
	activePart      string
	mantissaPart    string
	exponentPart    string
	integerPart     string
	fractionalPart  string
	hasExponentPart bool
}

// numberPictureVariables is the analysed form of a sub picture.
type numberPictureVariables struct {
	integerPartGroupingPositions    []int
	regularGrouping                 int
	minimumIntegerPartSize          int
	scalingFactor                   int
	fractionalPartGroupingPositions []int
	minimumFractionalPartSize       int
	maximumFractionalPartSize       int
	minimumExponentSize             int
	hasExponent                     bool
	prefix                          string
	suffix                          string
	picture                         string
}

// regularGrouping reports the interval between grouping positions when it is
// the same between each of them, and zero otherwise.
func regularGrouping(indexes []int) int {
	if len(indexes) == 0 {
		return 0
	}
	gcd := func(a, b int) int {
		for b != 0 {
			a, b = b, a%b
		}
		if a < 0 {
			return -a
		}
		return a
	}
	factor := indexes[0]
	for _, idx := range indexes[1:] {
		factor = gcd(factor, idx)
	}
	for index := 1; index <= len(indexes); index++ {
		if !containsInt(indexes, index*factor) {
			return 0
		}
	}
	return factor
}

// containsStr reports whether the slice contains the string.
func containsStr(items []string, s string) bool {
	for _, item := range items {
		if item == s {
			return true
		}
	}
	return false
}

// countAny counts the characters of s that are in the set.
func countAny(s string, set []string) int {
	n := 0
	for ii := 0; ii < jsLength(s); ii++ {
		if containsStr(set, jsCharAt(s, ii)) {
			n++
		}
	}
	return n
}

// countAnyOrHash counts the characters of s that are in the set or are the
// optional digit.
func countAnyOrHash(s string, set []string, digit string) int {
	n := 0
	for ii := 0; ii < jsLength(s); ii++ {
		ch := jsCharAt(s, ii)
		if containsStr(set, ch) || ch == digit {
			n++
		}
	}
	return n
}

// countDigitsOrHash counts the characters of s that are in the set or are the
// optional digit.
func countDigitsOrHash(s string, set []string, digit string) int {
	return countAnyOrHash(s, set, digit)
}

// countNotIn counts the characters of s that are not in the set.
func countNotIn(s string, set []string) int {
	n := 0
	for ii := 0; ii < jsLength(s); ii++ {
		if !containsStr(set, jsCharAt(s, ii)) {
			n++
		}
	}
	return n
}

// jsStringSplit splits a string by a separator string.
func jsStringSplit(s, sep string) []string {
	if sep == "" {
		var out []string
		for ii := 0; ii < jsLength(s); ii++ {
			out = append(out, jsCharAt(s, ii))
		}
		return out
	}
	return strings.Split(s, sep)
}
