package jsonata

import (
	"math"
	"sort"
	"strings"
)

// This file implements the numeric built-in functions and $formatNumber.

// numberArg returns the numeric value of an argument, which the function
// signature has already validated to be a number.
func numberArg(args []Value, i int) float64 {
	if i >= len(args) || args[i] == nil {
		return math.NaN()
	}
	n, _ := args[i].(float64)
	return n
}

// fnSum implements $sum.
func fnSum(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	total := 0.0
	for _, num := range args[0].(*Sequence).Items {
		total = jsAdd(total, num.(float64))
	}
	return total, nil
}

// fnCount implements $count.
func fnCount(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return float64(0), nil
	}
	return float64(len(args[0].(*Sequence).Items)), nil
}

// fnMax implements $max.
func fnMax(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	items := args[0].(*Sequence).Items
	if len(items) == 0 {
		return nil, nil
	}
	result := items[0].(float64)
	for _, item := range items[1:] {
		n := item.(float64)
		if math.IsNaN(n) || math.IsNaN(result) {
			result = math.NaN()
		} else if n > result {
			result = n
		}
	}
	return result, nil
}

// fnMin implements $min.
func fnMin(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	items := args[0].(*Sequence).Items
	if len(items) == 0 {
		return nil, nil
	}
	result := items[0].(float64)
	for _, item := range items[1:] {
		n := item.(float64)
		if math.IsNaN(n) || math.IsNaN(result) {
			result = math.NaN()
		} else if n < result {
			result = n
		}
	}
	return result, nil
}

// fnAverage implements $average.
func fnAverage(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	items := args[0].(*Sequence).Items
	if len(items) == 0 {
		return nil, nil
	}
	total := 0.0
	for _, num := range items {
		total = jsAdd(total, num.(float64))
	}
	return jsDivide(total, float64(len(items))), nil
}

// jsAdd implements JavaScript's + operator on numbers.
func jsAdd(a, b float64) float64 {
	return a + b
}

// jsSubtract implements JavaScript's - operator on numbers.
func jsSubtract(a, b float64) float64 {
	return a - b
}

// jsMultiply implements JavaScript's * operator on numbers.
func jsMultiply(a, b float64) float64 {
	return a * b
}

// jsDivide implements JavaScript's / operator on numbers.
func jsDivide(a, b float64) float64 {
	return a / b
}

// jsModulo implements JavaScript's % operator on numbers.
func jsModulo(a, b float64) float64 {
	return math.Mod(a, b)
}

// fnNumber implements $number.
func fnNumber(focus *Focus, args []Value) (Value, *Error) {
	arg := args[0]
	if arg == nil {
		return nil, nil
	}
	switch v := arg.(type) {
	case float64:
		return v, nil
	case string:
		if isDecimalString(v) {
			return jsParseFloat(v), nil
		}
		if n, ok := jsNumberLiteral(v); ok {
			return n, nil
		}
		return nil, newError("D3030").withValue(arg).withIndex(1)
	case bool:
		if v {
			return float64(1), nil
		}
		return float64(0), nil
	}
	return nil, newError("D3030").withValue(arg).withIndex(1)
}

// isDecimalString reports whether a string matches the decimal number pattern
// that $number accepts.
func isDecimalString(s string) bool {
	ok := regexpDecimal.MatchString(s)
	if !ok {
		return false
	}
	n := jsParseFloat(s)
	return !math.IsNaN(n) && !math.IsInf(n, 0)
}

// jsNumberLiteral parses the 0x, 0o and 0b literals that $number accepts.
func jsNumberLiteral(s string) (float64, bool) {
	if len(s) < 3 || s[0] != '0' {
		return 0, false
	}
	base := 0
	switch s[1] {
	case 'x', 'X':
		base = 16
	case 'o', 'O':
		base = 8
	case 'b', 'B':
		base = 2
	}
	if base == 0 {
		return 0, false
	}
	digits := s[2:]
	if digits == "" {
		return 0, false
	}
	var n float64
	for i := 0; i < len(digits); i++ {
		d := digitValue(digits[i])
		if d < 0 || d >= base {
			return 0, false
		}
		n = n*float64(base) + float64(d)
	}
	return n, true
}

// digitValue returns the value of a digit character, or -1 if it is not a digit.
func digitValue(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

// fnFloor implements $floor.
func fnFloor(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	return math.Floor(numberArg(args, 0)), nil
}

// fnCeil implements $ceil.
func fnCeil(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	return math.Ceil(numberArg(args, 0)), nil
}

// fnRound implements $round: round half to even.
func fnRound(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	var precision float64
	if len(args) > 1 && args[1] != nil {
		precision = numberArg(args, 1)
	}
	return jsRoundPrecision(numberArg(args, 0), precision), nil
}

// jsRoundPrecision implements the rounding algorithm of the reference
// implementation's round function, which shifts the decimal point as a string
// to avoid floating point error.
func jsRoundPrecision(arg, precision float64) float64 {
	if precision != 0 {
		value := strings.Split(numToString(arg), "e")
		shift := numToString(precision)
		if len(value) > 1 {
			arg = jsParseFloat(value[0] + "e" + numToString(jsParseFloat(value[1])+precision))
		} else {
			arg = jsParseFloat(value[0] + "e" + shift)
		}
	}
	result := jsRound(arg)
	diff := result - arg
	if math.Abs(diff) == 0.5 && math.Abs(math.Mod(result, 2)) == 1 {
		result = result - 1
	}
	if precision != 0 {
		value := strings.Split(numToString(result), "e")
		if len(value) > 1 {
			result = jsParseFloat(value[0] + "e" + numToString(jsParseFloat(value[1])-precision))
		} else {
			result = jsParseFloat(value[0] + "e" + numToString(-precision))
		}
	}
	if result == 0 {
		return float64(0)
	}
	return result
}

// fnAbs implements $abs.
func fnAbs(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	return math.Abs(numberArg(args, 0)), nil
}

// fnSqrt implements $sqrt.
func fnSqrt(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	n := numberArg(args, 0)
	if n < 0 {
		return nil, newError("D3060").withValue(n).withIndex(1)
	}
	return math.Sqrt(n), nil
}

// fnPower implements $power.
func fnPower(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	base := numberArg(args, 0)
	exp := numberArg(args, 1)
	result := jsMathPow(base, exp)
	if math.IsInf(result, 0) {
		return nil, newError("D3061").withValue(base).withExp(exp).withIndex(1)
	}
	return result, nil
}

// fnRandom implements $random.
func fnRandom(focus *Focus, args []Value) (Value, *Error) {
	return randomFloat(), nil
}

// fnBoolean implements $boolean: the effective boolean value.
func fnBoolean(focus *Focus, args []Value) (Value, *Error) {
	return booleanValue(args[0]), nil
}

// booleanValue computes the effective boolean value of a value.
func booleanValue(arg Value) Value {
	if arg == nil {
		return nil
	}
	switch v := arg.(type) {
	case *Sequence:
		if len(v.Items) == 1 {
			return booleanValue(v.Items[0])
		}
		if len(v.Items) > 1 {
			for _, item := range v.Items {
				if b := booleanValue(item); b != nil && b.(bool) {
					return true
				}
			}
			return false
		}
		return false
	case string:
		return len(v) > 0
	case float64:
		if math.IsNaN(v) {
			return false
		}
		return v != 0
	case bool:
		return v
	case Null:
		return false
	case *Object:
		return len(v.Keys()) > 0
	}
	return false
}

// fnNot implements $not.
func fnNot(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	b := booleanValue(args[0])
	if b == nil {
		return false, nil
	}
	return !b.(bool), nil
}

// fnType implements $type.
func fnType(focus *Focus, args []Value) (Value, *Error) {
	switch v := args[0].(type) {
	case nil:
		return nil, nil
	case Null:
		return "null", nil
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, newError("D1001").withValue(v)
		}
		return "number", nil
	case string:
		return "string", nil
	case bool:
		return "boolean", nil
	case *Sequence:
		return "array", nil
	case *Func, *Lambda:
		return "function", nil
	case *Object:
		return "object", nil
	}
	return "object", nil
}

// fnFormatBase implements $formatBase.
func fnFormatBase(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	value := jsRoundPrecision(numberArg(args, 0), 0)
	radix := 10.0
	if len(args) > 1 && args[1] != nil {
		radix = jsRoundPrecision(numberArg(args, 1), 0)
	}
	if radix < 2 || radix > 36 {
		return nil, newError("D3100").withValue(radix)
	}
	return jsToStringRadix(value, int(radix)), nil
}

// jsToStringRadix implements JavaScript's Number.prototype.toString(radix).
func jsToStringRadix(value float64, radix int) string {
	if math.IsNaN(value) {
		return "NaN"
	}
	if math.IsInf(value, 1) {
		return "Infinity"
	}
	if math.IsInf(value, -1) {
		return "-Infinity"
	}
	if value == 0 {
		return "0"
	}
	negative := false
	if value < 0 {
		negative = true
		value = -value
	}
	intPart := math.Floor(value)
	fracPart := value - intPart
	digits := "0123456789abcdefghijklmnopqrstuvwxyz"
	var intDigits []byte
	for {
		intDigits = append([]byte{digits[int(math.Mod(intPart, float64(radix)))]}, intDigits...)
		intPart = math.Floor(intPart / float64(radix))
		if intPart == 0 {
			break
		}
	}
	result := string(intDigits)
	if fracPart > 0 {
		result += "."
		for i := 0; i < 20; i++ {
			fracPart *= float64(radix)
			d := int(math.Floor(fracPart))
			result += string(digits[d])
			fracPart -= float64(d)
			if fracPart == 0 {
				break
			}
		}
	}
	if negative {
		return "-" + result
	}
	return result
}

// formatNumberProperties holds the properties that control the interpretation
// of a $formatNumber picture string.
type formatNumberProperties struct {
	DecimalSeparator  string
	GroupingSeparator string
	ExponentSeparator string
	Infinity          string
	MinusSign         string
	NaN               string
	Percent           string
	PerMille          string
	ZeroDigit         string
	Digit             string
	PatternSeparator  string
}

// defaultFormatNumberProperties returns the default properties.
func defaultFormatNumberProperties() formatNumberProperties {
	return formatNumberProperties{
		DecimalSeparator:  ".",
		GroupingSeparator: ",",
		ExponentSeparator: "e",
		Infinity:          "Infinity",
		MinusSign:         "-",
		NaN:               "NaN",
		Percent:           "%",
		PerMille:          "‰",
		ZeroDigit:         "0",
		Digit:             "#",
		PatternSeparator:  ";",
	}
}

// fnFormatNumber implements $formatNumber.
func fnFormatNumber(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	value := numberArg(args, 0)
	picture := argString(args[1])
	properties := defaultFormatNumberProperties()
	if len(args) > 2 && args[2] != nil {
		opts, _ := args[2].(*Object)
		if opts != nil {
			for _, key := range opts.Keys() {
				v, _ := opts.Get(key)
				switch key {
				case "decimal-separator", "grouping-separator", "exponent-separator", "infinity",
					"minus-sign", "NaN", "percent", "per-mille", "zero-digit", "digit", "pattern-separator":
					if s, ok := v.(string); ok {
						setFormatProperty(&properties, key, s)
					}
				}
			}
		}
	}
	return formatNumber(value, picture, properties)
}

// setFormatProperty sets one of the picture string properties.
func setFormatProperty(p *formatNumberProperties, key, value string) {
	switch key {
	case "decimal-separator":
		p.DecimalSeparator = value
	case "grouping-separator":
		p.GroupingSeparator = value
	case "exponent-separator":
		p.ExponentSeparator = value
	case "infinity":
		p.Infinity = value
	case "minus-sign":
		p.MinusSign = value
	case "NaN":
		p.NaN = value
	case "percent":
		p.Percent = value
	case "per-mille":
		p.PerMille = value
	case "zero-digit":
		p.ZeroDigit = value
	case "digit":
		p.Digit = value
	case "pattern-separator":
		p.PatternSeparator = value
	}
}

// numberPictureParts holds the parts of one sub-picture of a picture string.
type numberPictureParts struct {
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

// numberPictureVariables holds the analysis of one sub-picture.
type numberPictureVariables struct {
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

// formatNumber formats a value according to a picture string, following the
// XPath 3.1 F&O fn:format-number rules that the reference implementation
// implements.
func formatNumber(value float64, picture string, properties formatNumberProperties) (Value, *Error) {
	decimalDigitFamily := make([]string, 10)
	zeroCharCode := []rune(properties.ZeroDigit)[0]
	for ii := 0; ii < 10; ii++ {
		decimalDigitFamily[ii] = string(rune(int(zeroCharCode) + ii))
	}
	inFamily := func(s string) bool {
		for _, d := range decimalDigitFamily {
			if d == s {
				return true
			}
		}
		return false
	}
	activeChars := append([]string{}, decimalDigitFamily...)
	activeChars = append(activeChars, properties.DecimalSeparator, properties.ExponentSeparator,
		properties.GroupingSeparator, properties.Digit, properties.PatternSeparator)
	isActive := func(s string) bool {
		for _, c := range activeChars {
			if c == s {
				return true
			}
		}
		return false
	}
	subPictures := strings.Split(picture, properties.PatternSeparator)
	if len(subPictures) > 2 {
		return nil, newError("D3080")
	}
	splitParts := func(subpicture string) numberPictureParts {
		var parts numberPictureParts
		parts.subpicture = subpicture
		chars := charsOf(subpicture)
		prefixEnd := len(chars)
		for ii := 0; ii < len(chars); ii++ {
			if isActive(chars[ii]) && chars[ii] != properties.ExponentSeparator {
				prefixEnd = ii
				break
			}
		}
		parts.prefix = strings.Join(chars[:prefixEnd], "")
		suffixStart := len(chars)
		for ii := len(chars) - 1; ii >= 0; ii-- {
			if isActive(chars[ii]) && chars[ii] != properties.ExponentSeparator {
				suffixStart = ii + 1
				break
			}
		}
		parts.suffix = strings.Join(chars[suffixStart:], "")
		parts.activePart = strings.Join(chars[prefixEnd:suffixStart], "")
		exponentPosition := strings.Index(subpicture[prefixEnd:], properties.ExponentSeparator)
		if exponentPosition == -1 || prefixEnd+exponentPosition > suffixStart {
			parts.mantissaPart = parts.activePart
		} else {
			parts.mantissaPart = parts.activePart[:exponentPosition]
			parts.exponentPart = parts.activePart[exponentPosition+len(properties.ExponentSeparator):]
			parts.hasExponent = true
		}
		decimalPosition := strings.Index(parts.mantissaPart, properties.DecimalSeparator)
		if decimalPosition == -1 {
			parts.integerPart = parts.mantissaPart
			parts.fractionalPart = parts.suffix
		} else {
			parts.integerPart = parts.mantissaPart[:decimalPosition]
			parts.fractionalPart = parts.mantissaPart[decimalPosition+len(properties.DecimalSeparator):]
		}
		return parts
	}
	validate := func(parts numberPictureParts) *Error {
		subpicture := parts.subpicture
		var code string
		decimalPos := strings.Index(subpicture, properties.DecimalSeparator)
		if decimalPos != strings.LastIndex(subpicture, properties.DecimalSeparator) {
			code = "D3081"
		}
		if strings.Index(subpicture, properties.Percent) != strings.LastIndex(subpicture, properties.Percent) {
			code = "D3082"
		}
		if strings.Index(subpicture, properties.PerMille) != strings.LastIndex(subpicture, properties.PerMille) {
			code = "D3083"
		}
		if strings.Contains(subpicture, properties.Percent) && strings.Contains(subpicture, properties.PerMille) {
			code = "D3084"
		}
		valid := false
		for _, ch := range charsOf(parts.mantissaPart) {
			if inFamily(ch) || ch == properties.Digit {
				valid = true
				break
			}
		}
		if !valid {
			code = "D3085"
		}
		for _, ch := range charsOf(parts.activePart) {
			if !isActive(ch) {
				code = "D3086"
			}
		}
		if decimalPos != -1 {
			if charAtCodeUnit(subpicture, decimalPos-1) == properties.GroupingSeparator ||
				charAtCodeUnit(subpicture, decimalPos+1) == properties.GroupingSeparator {
				code = "D3087"
			}
		} else if charAtCodeUnit(parts.integerPart, len(parts.integerPart)-1) == properties.GroupingSeparator {
			code = "D3088"
		}
		if strings.Contains(subpicture, properties.GroupingSeparator+properties.GroupingSeparator) {
			code = "D3089"
		}
		optionalDigitPos := strings.Index(parts.integerPart, properties.Digit)
		if optionalDigitPos != -1 {
			for _, ch := range charsOf(parts.integerPart[:optionalDigitPos]) {
				if inFamily(ch) {
					code = "D3090"
				}
			}
		}
		optionalDigitPos = strings.LastIndex(parts.fractionalPart, properties.Digit)
		if optionalDigitPos != -1 {
			for _, ch := range charsOf(parts.fractionalPart[optionalDigitPos:]) {
				if inFamily(ch) {
					code = "D3091"
				}
			}
		}
		if parts.hasExponent && len(parts.exponentPart) > 0 &&
			(strings.Contains(subpicture, properties.Percent) || strings.Contains(subpicture, properties.PerMille)) {
			code = "D3092"
		}
		if parts.hasExponent {
			nonDigits := 0
			for _, ch := range charsOf(parts.exponentPart) {
				if !inFamily(ch) {
					nonDigits++
				}
			}
			if len(parts.exponentPart) == 0 || nonDigits > 0 {
				code = "D3093"
			}
		}
		if code != "" {
			return newError(code)
		}
		return nil
	}
	analyse := func(parts numberPictureParts) numberPictureVariables {
		var v numberPictureVariables
		v.picture = parts.subpicture
		v.prefix = parts.prefix
		v.suffix = parts.suffix
		getGroupingPositions := func(part string, toLeft bool) []int {
			var positions []int
			groupingPosition := strings.Index(part, properties.GroupingSeparator)
			for groupingPosition != -1 {
				var section string
				if toLeft {
					section = part[:groupingPosition]
				} else {
					section = part[groupingPosition:]
				}
				count := 0
				for _, ch := range charsOf(section) {
					if inFamily(ch) || ch == properties.Digit {
						count++
					}
				}
				positions = append(positions, count)
				next := strings.Index(part[groupingPosition+1:], properties.GroupingSeparator)
				if next == -1 {
					groupingPosition = -1
				} else {
					groupingPosition = groupingPosition + 1 + next
				}
			}
			return positions
		}
		v.integerPartGroupingPositions = getGroupingPositions(parts.integerPart, false)
		regular := func(indexes []int) int {
			if len(indexes) == 0 {
				return 0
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
		v.regularGrouping = regular(v.integerPartGroupingPositions)
		v.fractionalPartGroupingPositions = getGroupingPositions(parts.fractionalPart, true)
		countIn := func(part string, family bool) int {
			count := 0
			for _, ch := range charsOf(part) {
				if inFamily(ch) || (!family && ch == properties.Digit) {
					count++
				}
			}
			return count
		}
		v.minimumIntegerPartSize = countIn(parts.integerPart, true)
		v.scalingFactor = v.minimumIntegerPartSize
		v.minimumFractionalPartSize = countIn(parts.fractionalPart, true)
		v.maximumFractionalPartSize = countIn(parts.fractionalPart, false)
		exponentPresent := parts.hasExponent
		if v.minimumIntegerPartSize == 0 && v.maximumFractionalPartSize == 0 {
			if exponentPresent {
				v.minimumFractionalPartSize = 1
				v.maximumFractionalPartSize = 1
			} else {
				v.minimumIntegerPartSize = 1
			}
		}
		if exponentPresent && v.minimumIntegerPartSize == 0 && strings.Contains(parts.integerPart, properties.Digit) {
			v.minimumIntegerPartSize = 1
		}
		if v.minimumIntegerPartSize == 0 && v.minimumFractionalPartSize == 0 {
			v.minimumFractionalPartSize = 1
		}
		if exponentPresent {
			v.minimumExponentSize = countIn(parts.exponentPart, true)
		}
		return v
	}
	allParts := make([]numberPictureParts, 0, len(subPictures))
	for _, sub := range subPictures {
		allParts = append(allParts, splitParts(sub))
	}
	for _, parts := range allParts {
		if err := validate(parts); err != nil {
			return nil, err
		}
	}
	variables := make([]numberPictureVariables, 0, len(allParts))
	for _, parts := range allParts {
		variables = append(variables, analyse(parts))
	}
	minusSign := properties.MinusSign
	zeroDigit := properties.ZeroDigit
	decimalSeparator := properties.DecimalSeparator
	groupingSeparator := properties.GroupingSeparator
	if len(variables) == 1 {
		second := variables[0]
		second.prefix = minusSign + second.prefix
		variables = append(variables, second)
	}
	var pic numberPictureVariables
	if value >= 0 {
		pic = variables[0]
	} else {
		pic = variables[1]
	}
	adjustedNumber := value
	if strings.Contains(pic.picture, properties.Percent) {
		adjustedNumber = value * 100
	} else if strings.Contains(pic.picture, properties.PerMille) {
		adjustedNumber = value * 1000
	}
	var mantissa float64
	var exponent float64
	hasExponent := false
	if pic.minimumExponentSize == 0 {
		mantissa = adjustedNumber
	} else {
		maxMantissa := math.Pow(10, float64(pic.scalingFactor))
		minMantissa := math.Pow(10, float64(pic.scalingFactor-1))
		mantissa = adjustedNumber
		if mantissa != 0 {
			for math.Abs(mantissa) < minMantissa {
				mantissa = jsMultiply(mantissa, 10)
				exponent = jsSubtract(exponent, 1)
			}
			for math.Abs(mantissa) > maxMantissa {
				mantissa = jsDivide(mantissa, 10)
				exponent = jsAdd(exponent, 1)
			}
		}
		hasExponent = true
	}
	roundedNumber := jsRoundPrecision(mantissa, float64(pic.maximumFractionalPartSize))
	makeString := func(v float64, dp int) string {
		str := jsToFixed(math.Abs(v), dp)
		if zeroDigit != "0" {
			var b strings.Builder
			for _, ch := range str {
				if ch >= '0' && ch <= '9' {
					b.WriteString(decimalDigitFamily[ch-'0'])
				} else {
					b.WriteRune(ch)
				}
			}
			str = b.String()
		}
		return str
	}
	stringValue := makeString(roundedNumber, pic.maximumFractionalPartSize)
	decimalPos := strings.Index(stringValue, ".")
	if decimalPos == -1 {
		stringValue += decimalSeparator
	} else {
		stringValue = strings.Replace(stringValue, ".", decimalSeparator, 1)
	}
	for strings.HasPrefix(stringValue, zeroDigit) {
		stringValue = stringValue[len(zeroDigit):]
	}
	for strings.HasSuffix(stringValue, zeroDigit) {
		stringValue = stringValue[:len(stringValue)-len(zeroDigit)]
	}
	decimalPos = strings.Index(stringValue, decimalSeparator)
	padLeft := pic.minimumIntegerPartSize - decimalPos
	padRight := pic.minimumFractionalPartSize - (len(stringValue) - decimalPos - 1)
	if padLeft > 0 {
		stringValue = strings.Repeat(zeroDigit, padLeft) + stringValue
	}
	if padRight > 0 {
		stringValue += strings.Repeat(zeroDigit, padRight)
	}
	decimalPos = strings.Index(stringValue, decimalSeparator)
	if pic.regularGrouping > 0 {
		groupCount := (decimalPos - 1) / pic.regularGrouping
		for group := 1; group <= groupCount; group++ {
			at := decimalPos - group*pic.regularGrouping
			stringValue = stringValue[:at] + groupingSeparator + stringValue[at:]
		}
	} else {
		for _, pos := range pic.integerPartGroupingPositions {
			at := decimalPos - pos
			stringValue = stringValue[:at] + groupingSeparator + stringValue[at:]
			decimalPos++
		}
	}
	decimalPos = strings.Index(stringValue, decimalSeparator)
	for _, pos := range pic.fractionalPartGroupingPositions {
		at := pos + decimalPos + 1
		if at >= len(stringValue) {
			break
		}
		stringValue = stringValue[:at] + groupingSeparator + stringValue[at:]
	}
	decimalPos = strings.Index(stringValue, decimalSeparator)
	if !strings.Contains(pic.picture, decimalSeparator) || decimalPos == len(stringValue)-1 {
		stringValue = stringValue[:len(stringValue)-1]
	}
	if hasExponent {
		stringExponent := makeString(exponent, 0)
		padLeft = pic.minimumExponentSize - len(stringExponent)
		if padLeft > 0 {
			stringExponent = strings.Repeat(zeroDigit, padLeft) + stringExponent
		}
		if exponent < 0 {
			stringValue += properties.ExponentSeparator + minusSign + stringExponent
		} else {
			stringValue += properties.ExponentSeparator + stringExponent
		}
	}
	stringValue = pic.prefix + stringValue + pic.suffix
	return stringValue, nil
}

// charsOf splits a string into single character strings, by code point.
func charsOf(s string) []string {
	var result []string
	for _, r := range s {
		result = append(result, string(r))
	}
	return result
}

// charAtCodeUnit returns the character at a code unit index, or the empty
// string when the index is out of range.
func charAtCodeUnit(s string, i int) string {
	units := toUnits(s)
	if i < 0 || i >= len(units) {
		return ""
	}
	return unitsToString(units[i : i+1])
}

// sortStrings is a helper kept for symmetry with the reference implementation.
func sortStrings(s []string) {
	sort.Strings(s)
}
