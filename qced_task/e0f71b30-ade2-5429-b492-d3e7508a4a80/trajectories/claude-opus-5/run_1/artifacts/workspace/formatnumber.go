package jsonata

import (
	"math"
	"math/big"
	"strings"
)

// formatNumberProperties are the symbols that the picture string of
// $formatNumber is written with.
var formatNumberDefaults = map[string]string{
	"decimal-separator":  ".",
	"grouping-separator": ",",
	"exponent-separator": "e",
	"infinity":           "Infinity",
	"minus-sign":         "-",
	"NaN":                "NaN",
	"percent":            "%",
	"per-mille":          "\u2030",
	"zero-digit":         "0",
	"digit":              "#",
	"pattern-separator":  ";",
}

type subPictureParts struct {
	prefix         string
	suffix         string
	activePart     string
	mantissaPart   string
	exponentPart   string
	hasExponent    bool
	integerPart    string
	fractionalPart string
	subpicture     string
}

type subPictureAnalysis struct {
	integerPartGroupingPositions    []int
	regularGrouping                 int
	minimumIntegerPartSize          int
	scalingFactor                   int
	prefix                          string
	fractionalPartGroupingPositions []int
	minimumFractionalPartSize       int
	maximumFractionalPartSize       int
	minimumExponentSize             int
	suffix                          string
	picture                         string
}

// functionFormatNumber formats a number into a decimal string
// representation using the XPath 3.1 F&O fn:format-number specification.
func functionFormatNumber(value float64, picture string, options *Object) (string, error) {
	properties := map[string]string{}
	for key, value := range formatNumberDefaults {
		properties[key] = value
	}
	// if options are specified, then their entries override the defaults
	if options != nil {
		for _, key := range options.Keys() {
			if text, ok := options.Lookup(key).(string); ok {
				properties[key] = text
			}
		}
	}

	zeroDigit := []rune(properties["zero-digit"])[0]
	var decimalDigitFamily []string
	for ii := zeroDigit; ii < zeroDigit+10; ii++ {
		decimalDigitFamily = append(decimalDigitFamily, string(ii))
	}
	isDigitFamily := func(ch string) bool {
		for _, digit := range decimalDigitFamily {
			if digit == ch {
				return true
			}
		}
		return false
	}

	activeChars := append([]string{}, decimalDigitFamily...)
	activeChars = append(activeChars,
		properties["decimal-separator"], properties["exponent-separator"],
		properties["grouping-separator"], properties["digit"], properties["pattern-separator"])
	isActive := func(ch string) bool {
		for _, active := range activeChars {
			if active == ch {
				return true
			}
		}
		return false
	}

	subPictures := strings.Split(picture, properties["pattern-separator"])
	if len(subPictures) > 2 {
		return "", newError("D3080")
	}

	splitParts := func(subpicture string) subPictureParts {
		chars := charsOf(subpicture)
		prefix := ""
		for ii, ch := range chars {
			if isActive(ch) && ch != properties["exponent-separator"] {
				prefix = strings.Join(chars[:ii], "")
				break
			}
		}
		suffix := ""
		for ii := len(chars) - 1; ii >= 0; ii-- {
			ch := chars[ii]
			if isActive(ch) && ch != properties["exponent-separator"] {
				suffix = strings.Join(chars[ii+1:], "")
				break
			}
		}
		parts := subPictureParts{prefix: prefix, suffix: suffix, subpicture: subpicture}
		prefixLen := len(charsOf(prefix))
		suffixLen := len(charsOf(suffix))
		parts.activePart = strings.Join(chars[prefixLen:len(chars)-suffixLen], "")
		exponentPosition := indexOfChar(chars, properties["exponent-separator"], prefixLen)
		if exponentPosition == -1 || exponentPosition > len(chars)-suffixLen {
			parts.mantissaPart = parts.activePart
		} else {
			active := charsOf(parts.activePart)
			end := exponentPosition
			if end > len(active) {
				end = len(active)
			}
			parts.mantissaPart = strings.Join(active[:end], "")
			if exponentPosition+1 <= len(active) {
				parts.exponentPart = strings.Join(active[exponentPosition+1:], "")
			}
			parts.hasExponent = true
		}
		mantissa := charsOf(parts.mantissaPart)
		decimalPosition := indexOfChar(mantissa, properties["decimal-separator"], 0)
		if decimalPosition == -1 {
			parts.integerPart = parts.mantissaPart
			parts.fractionalPart = parts.suffix
		} else {
			parts.integerPart = strings.Join(mantissa[:decimalPosition], "")
			parts.fractionalPart = strings.Join(mantissa[decimalPosition+1:], "")
		}
		return parts
	}

	// validate the picture string, F&O 4.7.3
	validate := func(parts subPictureParts) error {
		errorCode := ""
		subpicture := parts.subpicture
		decimalPos := strings.Index(subpicture, properties["decimal-separator"])
		if decimalPos != strings.LastIndex(subpicture, properties["decimal-separator"]) {
			errorCode = "D3081"
		}
		if strings.Index(subpicture, properties["percent"]) != strings.LastIndex(subpicture, properties["percent"]) {
			errorCode = "D3082"
		}
		if strings.Index(subpicture, properties["per-mille"]) != strings.LastIndex(subpicture, properties["per-mille"]) {
			errorCode = "D3083"
		}
		if strings.Contains(subpicture, properties["percent"]) && strings.Contains(subpicture, properties["per-mille"]) {
			errorCode = "D3084"
		}
		valid := false
		for _, ch := range charsOf(parts.mantissaPart) {
			if isDigitFamily(ch) || ch == properties["digit"] {
				valid = true
				break
			}
		}
		if !valid {
			errorCode = "D3085"
		}
		for _, ch := range charsOf(parts.activePart) {
			if !isActive(ch) {
				errorCode = "D3086"
				break
			}
		}
		if decimalPos != -1 {
			chars := charsOf(subpicture)
			decimalIndex := indexOfChar(chars, properties["decimal-separator"], 0)
			if charAtOr(chars, decimalIndex-1) == properties["grouping-separator"] ||
				charAtOr(chars, decimalIndex+1) == properties["grouping-separator"] {
				errorCode = "D3087"
			}
		} else {
			integerChars := charsOf(parts.integerPart)
			if len(integerChars) > 0 && integerChars[len(integerChars)-1] == properties["grouping-separator"] {
				errorCode = "D3088"
			}
		}
		if strings.Contains(subpicture, properties["grouping-separator"]+properties["grouping-separator"]) {
			errorCode = "D3089"
		}
		integerChars := charsOf(parts.integerPart)
		optionalDigitPos := indexOfChar(integerChars, properties["digit"], 0)
		if optionalDigitPos != -1 {
			for _, ch := range integerChars[:optionalDigitPos] {
				if isDigitFamily(ch) {
					errorCode = "D3090"
					break
				}
			}
		}
		fractionalChars := charsOf(parts.fractionalPart)
		optionalDigitPos = lastIndexOfChar(fractionalChars, properties["digit"])
		if optionalDigitPos != -1 {
			for _, ch := range fractionalChars[optionalDigitPos:] {
				if isDigitFamily(ch) {
					errorCode = "D3091"
					break
				}
			}
		}
		if parts.hasExponent && len(parts.exponentPart) > 0 &&
			(strings.Contains(subpicture, properties["percent"]) || strings.Contains(subpicture, properties["per-mille"])) {
			errorCode = "D3092"
		}
		if parts.hasExponent {
			exponentChars := charsOf(parts.exponentPart)
			invalid := len(exponentChars) == 0
			for _, ch := range exponentChars {
				if !isDigitFamily(ch) {
					invalid = true
					break
				}
			}
			if invalid {
				errorCode = "D3093"
			}
		}
		if errorCode != "" {
			return newError(errorCode)
		}
		return nil
	}

	// analyse the picture string, F&O 4.7.4
	analyse := func(parts subPictureParts) subPictureAnalysis {
		getGroupingPositions := func(part string, toLeft bool) []int {
			var positions []int
			chars := charsOf(part)
			groupingPosition := indexOfChar(chars, properties["grouping-separator"], 0)
			integerChars := charsOf(parts.integerPart)
			for groupingPosition != -1 {
				var window []string
				if toLeft {
					window = chars[:groupingPosition]
				} else {
					window = chars[groupingPosition:]
				}
				count := 0
				for _, ch := range window {
					if isDigitFamily(ch) || ch == properties["digit"] {
						count++
					}
				}
				positions = append(positions, count)
				groupingPosition = indexOfChar(integerChars, properties["grouping-separator"], groupingPosition+1)
			}
			return positions
		}
		integerPartGroupingPositions := getGroupingPositions(parts.integerPart, false)
		regularGrouping := regularInterval(integerPartGroupingPositions)
		fractionalPartGroupingPositions := getGroupingPositions(parts.fractionalPart, true)

		minimumIntegerPartSize := 0
		for _, ch := range charsOf(parts.integerPart) {
			if isDigitFamily(ch) {
				minimumIntegerPartSize++
			}
		}
		scalingFactor := minimumIntegerPartSize

		minimumFractionalPartSize := 0
		maximumFractionalPartSize := 0
		for _, ch := range charsOf(parts.fractionalPart) {
			if isDigitFamily(ch) {
				minimumFractionalPartSize++
				maximumFractionalPartSize++
			} else if ch == properties["digit"] {
				maximumFractionalPartSize++
			}
		}
		exponentPresent := parts.hasExponent
		if minimumIntegerPartSize == 0 && maximumFractionalPartSize == 0 {
			if exponentPresent {
				minimumFractionalPartSize = 1
				maximumFractionalPartSize = 1
			} else {
				minimumIntegerPartSize = 1
			}
		}
		if exponentPresent && minimumIntegerPartSize == 0 && strings.Contains(parts.integerPart, properties["digit"]) {
			minimumIntegerPartSize = 1
		}
		if minimumIntegerPartSize == 0 && minimumFractionalPartSize == 0 {
			minimumFractionalPartSize = 1
		}
		minimumExponentSize := 0
		if exponentPresent {
			for _, ch := range charsOf(parts.exponentPart) {
				if isDigitFamily(ch) {
					minimumExponentSize++
				}
			}
		}
		return subPictureAnalysis{
			integerPartGroupingPositions:    integerPartGroupingPositions,
			regularGrouping:                 regularGrouping,
			minimumIntegerPartSize:          minimumIntegerPartSize,
			scalingFactor:                   scalingFactor,
			prefix:                          parts.prefix,
			fractionalPartGroupingPositions: fractionalPartGroupingPositions,
			minimumFractionalPartSize:       minimumFractionalPartSize,
			maximumFractionalPartSize:       maximumFractionalPartSize,
			minimumExponentSize:             minimumExponentSize,
			suffix:                          parts.suffix,
			picture:                         parts.subpicture,
		}
	}

	var variables []subPictureAnalysis
	for _, subpicture := range subPictures {
		parts := splitParts(subpicture)
		if err := validate(parts); err != nil {
			return "", err
		}
		variables = append(variables, analyse(parts))
	}

	minusSign := properties["minus-sign"]
	zeroDigitStr := properties["zero-digit"]
	decimalSeparator := properties["decimal-separator"]
	groupingSeparator := properties["grouping-separator"]

	if len(variables) == 1 {
		negative := variables[0]
		negative.integerPartGroupingPositions = append([]int{}, variables[0].integerPartGroupingPositions...)
		negative.fractionalPartGroupingPositions = append([]int{}, variables[0].fractionalPartGroupingPositions...)
		negative.prefix = minusSign + negative.prefix
		variables = append(variables, negative)
	}

	// format the number, F&O 4.7.5
	var pic subPictureAnalysis
	if value >= 0 {
		pic = variables[0]
	} else {
		pic = variables[1]
	}
	var adjustedNumber float64
	switch {
	case strings.Contains(pic.picture, properties["percent"]):
		adjustedNumber = value * 100
	case strings.Contains(pic.picture, properties["per-mille"]):
		adjustedNumber = value * 1000
	default:
		adjustedNumber = value
	}

	mantissa := adjustedNumber
	exponent := 0.0
	hasExponent := pic.minimumExponentSize != 0
	if hasExponent {
		// mantissa * 10^exponent = adjustedNumber
		maxMantissa := math.Pow(10, float64(pic.scalingFactor))
		minMantissa := math.Pow(10, float64(pic.scalingFactor-1))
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
	roundedNumber := roundHalfEven(mantissa, float64(pic.maximumFractionalPartSize))

	makeString := func(value float64, dp int) string {
		str := jsToFixed(math.Abs(value), dp)
		if zeroDigitStr != "0" {
			var sb strings.Builder
			for _, digit := range str {
				if digit >= '0' && digit <= '9' {
					sb.WriteString(decimalDigitFamily[digit-'0'])
				} else {
					sb.WriteRune(digit)
				}
			}
			str = sb.String()
		}
		return str
	}

	stringValue := makeString(roundedNumber, pic.maximumFractionalPartSize)
	if !strings.Contains(stringValue, ".") {
		stringValue += decimalSeparator
	} else {
		stringValue = strings.Replace(stringValue, ".", decimalSeparator, 1)
	}
	for strings.HasPrefix(stringValue, zeroDigitStr) {
		stringValue = strings.TrimPrefix(stringValue, zeroDigitStr)
	}
	for strings.HasSuffix(stringValue, zeroDigitStr) {
		stringValue = strings.TrimSuffix(stringValue, zeroDigitStr)
	}

	chars := charsOf(stringValue)
	decimalPos := indexOfChar(chars, decimalSeparator, 0)
	padLeft := pic.minimumIntegerPartSize - decimalPos
	padRight := pic.minimumFractionalPartSize - (len(chars) - decimalPos - 1)
	if padLeft > 0 {
		stringValue = strings.Repeat(zeroDigitStr, padLeft) + stringValue
	}
	if padRight > 0 {
		stringValue += strings.Repeat(zeroDigitStr, padRight)
	}
	chars = charsOf(stringValue)
	decimalPos = indexOfChar(chars, decimalSeparator, 0)

	if pic.regularGrouping > 0 {
		groupCount := int(math.Floor(float64(decimalPos-1) / float64(pic.regularGrouping)))
		for group := 1; group <= groupCount; group++ {
			chars = charsOf(stringValue)
			at := decimalPos - group*pic.regularGrouping
			stringValue = strings.Join(chars[:at], "") + groupingSeparator + strings.Join(chars[at:], "")
		}
	} else {
		for _, pos := range pic.integerPartGroupingPositions {
			chars = charsOf(stringValue)
			at := decimalPos - pos
			stringValue = strings.Join(chars[:at], "") + groupingSeparator + strings.Join(chars[at:], "")
			decimalPos++
		}
	}

	chars = charsOf(stringValue)
	decimalPos = indexOfChar(chars, decimalSeparator, 0)
	for _, pos := range pic.fractionalPartGroupingPositions {
		chars = charsOf(stringValue)
		at := pos + decimalPos + 1
		stringValue = strings.Join(chars[:at], "") + groupingSeparator + strings.Join(chars[at:], "")
	}

	chars = charsOf(stringValue)
	decimalPos = indexOfChar(chars, decimalSeparator, 0)
	if !strings.Contains(pic.picture, decimalSeparator) || decimalPos == len(chars)-1 {
		chars = charsOf(stringValue)
		stringValue = strings.Join(chars[:len(chars)-1], "")
	}

	if hasExponent {
		stringExponent := makeString(exponent, 0)
		padLeft = pic.minimumExponentSize - len(charsOf(stringExponent))
		if padLeft > 0 {
			stringExponent = strings.Repeat(zeroDigitStr, padLeft) + stringExponent
		}
		sign := ""
		if exponent < 0 {
			sign = minusSign
		}
		stringValue = stringValue + properties["exponent-separator"] + sign + stringExponent
	}

	return pic.prefix + stringValue + pic.suffix, nil
}

// regularInterval returns the interval at which the grouping separators
// repeat, or zero if they are not regular.
func regularInterval(indexes []int) int {
	if len(indexes) == 0 {
		return 0
	}
	gcd := func(a, b int) int {
		for b != 0 {
			a, b = b, a%b
		}
		return a
	}
	// find the greatest common divisor of all the positions
	factor := indexes[0]
	for _, index := range indexes[1:] {
		factor = gcd(factor, index)
	}
	if factor == 0 {
		return 0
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

// charsOf splits a string into its characters.
func charsOf(s string) []string {
	runes := []rune(s)
	chars := make([]string, len(runes))
	for i, r := range runes {
		chars[i] = string(r)
	}
	return chars
}

func indexOfChar(chars []string, target string, from int) int {
	if from < 0 {
		from = 0
	}
	for i := from; i < len(chars); i++ {
		if chars[i] == target {
			return i
		}
	}
	return -1
}

func lastIndexOfChar(chars []string, target string) int {
	for i := len(chars) - 1; i >= 0; i-- {
		if chars[i] == target {
			return i
		}
	}
	return -1
}

func charAtOr(chars []string, index int) string {
	if index < 0 || index >= len(chars) {
		return ""
	}
	return chars[index]
}

// jsToFixed renders a number with a fixed number of decimal places, as
// Number.prototype.toFixed does: the exact value is rounded, with halves
// rounded away from zero.
func jsToFixed(value float64, dp int) string {
	if math.IsNaN(value) {
		return "NaN"
	}
	if math.IsInf(value, 0) || math.Abs(value) >= 1e21 {
		return formatNumberJS(value)
	}
	negative := math.Signbit(value)
	exact := new(big.Rat).SetFloat64(math.Abs(value))
	scale := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(dp)), nil))
	scaled := new(big.Rat).Mul(exact, scale)
	// n is the integer nearest to the scaled value; halves round up
	num := scaled.Num()
	den := scaled.Denom()
	quotient, remainder := new(big.Int).QuoRem(num, den, new(big.Int))
	twice := new(big.Int).Mul(remainder, big.NewInt(2))
	if twice.CmpAbs(den) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	digits := quotient.String()
	var result string
	if dp == 0 {
		result = digits
	} else {
		for len(digits) <= dp {
			digits = "0" + digits
		}
		result = digits[:len(digits)-dp] + "." + digits[len(digits)-dp:]
	}
	if negative && strings.Trim(result, "0.") != "" {
		result = "-" + result
	}
	return result
}
