package twig

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// phpCastString implements the _phpCastString helper of locutus.
func phpCastString(v jsValue) string {
	switch t := v.(type) {
	case bool:
		if t {
			return "1"
		}
		return ""
	case string:
		return t
	case float64:
		if math.IsNaN(t) {
			return "NAN"
		}
		if math.IsInf(t, 0) {
			if t < 0 {
				return "-INF"
			}
			return "INF"
		}
		return numberToString(t)
	case undefinedT:
		return ""
	case nil:
		return ""
	case *jsArr:
		return "Array"
	}
	return "Object"
}

// phpCastInt implements the _php_cast_int helper of locutus.
func phpCastInt(v jsValue) float64 {
	switch t := v.(type) {
	case float64:
		if math.IsNaN(t) || math.IsInf(t, 0) {
			return 0
		}
		if t < 0 {
			return math.Ceil(t)
		}
		return math.Floor(t)
	case string:
		n := parseIntString(t)
		if math.IsNaN(n) || n == 0 {
			return 0
		}
		return n
	}
	if truthy(v) {
		return 1
	}
	return 0
}

// phpCastFloat implements the _php_cast_float helper of locutus.
func phpCastFloat(v jsValue) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case string:
		n := parseFloatString(t)
		if math.IsNaN(n) || n == 0 {
			return 0
		}
		return n
	}
	return phpCastInt(v)
}

// roundToInt implements the helper of the locutus round function.
func roundToInt(value float64) float64 {
	tmp := math.Floor(math.Abs(value) + 0.5)
	if value < 0 {
		return -tmp
	}
	return tmp
}

// locutusRound implements the round function of locutus.
func locutusRound(value jsValue, precisionValue jsValue) jsValue {
	v := phpCastFloat(value)
	precision := phpCastInt(precisionValue)
	p := math.Pow(10, precision)

	if math.IsNaN(v) || math.IsInf(v, 0) {
		return v
	}
	if math.Trunc(v) == v && precision >= 0 {
		return v
	}

	preRoundPrecision := 14 - math.Floor(math.Log10(math.Abs(v)))
	if preRoundPrecision > precision && preRoundPrecision-15 < precision {
		v = roundToInt(v * math.Pow(10, preRoundPrecision))
		v /= math.Pow(10, math.Abs(precision-preRoundPrecision))
	} else {
		v *= p
	}

	v = roundToInt(v)
	return v / p
}

// isCollection mirrors the helper of the locutus min and max functions.
func isCollection(v jsValue) bool {
	switch v.(type) {
	case *jsObj, *jsArr, *jsMarkup, *jsDate, *Template:
		return true
	}
	return false
}

func objectToArray(v jsValue) []jsValue {
	if arr, ok := v.(*jsArr); ok {
		return arr.items
	}
	var out []jsValue
	for _, k := range jsObjectKeys(v) {
		val, _ := getMember(v, k)
		if isUndef(val) {
			continue
		}
		out = append(out, val)
	}
	return out
}

// compareCollectionValues implements the comparator of min and max.
func compareCollectionValues(current, next jsValue) int {
	currentNum := toNumber(current)
	nextNum := toNumber(next)

	if strictEquals(current, next) {
		return 0
	}

	if isCollection(current) {
		if isCollection(next) {
			currentArray := objectToArray(current)
			nextArray := objectToArray(next)
			if len(nextArray) > len(currentArray) {
				return 1
			}
			if len(nextArray) < len(currentArray) {
				return -1
			}
			for index := 0; index < len(currentArray); index++ {
				currentItem := currentArray[index]
				nextItem := nextArray[index]
				if isUndef(currentItem) || isUndef(nextItem) {
					continue
				}
				if comparison := compareCollectionValues(currentItem, nextItem); comparison != 0 {
					return comparison
				}
			}
			return 0
		}
		return -1
	}

	if isCollection(next) {
		return 1
	}

	if math.IsNaN(nextNum) && !math.IsNaN(currentNum) {
		if n, ok := current.(float64); ok && n == 0 {
			return 0
		}
		if currentNum < 0 {
			return 1
		}
		return -1
	}

	if math.IsNaN(currentNum) && !math.IsNaN(nextNum) {
		if n, ok := next.(float64); ok && n == 0 {
			return 0
		}
		if nextNum > 0 {
			return 1
		}
		return -1
	}

	_, currentIsStr := current.(string)
	_, nextIsStr := next.(string)
	if currentIsStr && nextIsStr && math.IsNaN(currentNum) && math.IsNaN(nextNum) {
		if jsGreater(next, current) {
			return 1
		}
		return -1
	}

	if nextNum > currentNum {
		return 1
	}
	return -1
}

// phpMinMax implements the min and max functions of locutus.
func phpMinMax(name string, args []jsValue, wanted int) jsValue {
	if len(args) == 0 {
		panic(jsError("At least one value should be passed to " + name + "()"))
	}

	var values []jsValue
	if len(args) == 1 {
		only := args[0]
		if isUndef(only) || !isCollection(only) {
			panic(jsError("Wrong parameter count for " + name + "()"))
		}
		values = objectToArray(only)
		if len(values) == 0 {
			panic(jsError("Array must contain at least one element for " + name + "()"))
		}
	} else {
		values = args
	}

	if len(values) == 0 || isUndef(values[0]) {
		panic(jsError("Array must contain at least one element for " + name + "()"))
	}

	result := values[0]
	for index := 1; index < len(values); index++ {
		candidate := values[index]
		if isUndef(candidate) {
			continue
		}
		if compareCollectionValues(result, candidate) == wanted {
			result = candidate
		}
	}
	return result
}

var (
	reStripAllowed       = regexp.MustCompile(`<[a-z][a-z0-9]*>`)
	reStripComments      = regexp.MustCompile(`(?is)<!--.*?-->|<\?(?:php)?.*?\?>`)
	reStripTags          = regexp.MustCompile(`(?i)</?([a-z0-9]*)\b[^>]*>?`)
	reSprintfPlaceholder = regexp.MustCompile(`%%|%(?:(\d+)\$)?((?:[-+#0 ]|'(?s:.))*)(\d+)?(?:\.(\d*))?((?s:.))`)
)

// stripTags implements the strip_tags function of locutus.
func stripTags(input jsValue, allowedValue jsValue) string {
	allowedRaw := ""
	if truthy(allowedValue) {
		allowedRaw = toStringValue(allowedValue)
	}
	allowed := strings.Join(reStripAllowed.FindAllString(strings.ToLower(allowedRaw), -1), "")

	after := phpCastString(input)
	if strings.HasSuffix(after, "<") {
		after = after[:len(after)-1]
	}

	for {
		before := after
		stripped := reStripComments.ReplaceAllString(before, "")
		after = replaceTags(stripped, allowed)
		if before == after {
			return after
		}
	}
}

func replaceTags(s, allowed string) string {
	matches := reStripTags.FindAllStringSubmatchIndex(s, -1)
	if matches == nil {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		b.WriteString(s[last:m[0]])
		name := ""
		if m[2] >= 0 {
			name = s[m[2]:m[3]]
		}
		if strings.Contains(allowed, "<"+strings.ToLower(name)+">") {
			b.WriteString(s[m[0]:m[1]])
		}
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

// vsprintf implements the vsprintf function of locutus.
func vsprintf(format jsValue, params jsValue) jsValue {
	arr := pArr(params)
	if arr == nil {
		panic(typeError(toStringValue(params) + " is not iterable"))
	}
	// A format that is not a string has no replace method, and the original
	// catches the resulting error and returns false.
	s, ok := stringValue(format)
	if !ok {
		return false
	}
	return sprintf(s, arr.items)
}

// sprintf implements the sprintf function of locutus. It returns false when
// the original throws internally, which the original catches.
func sprintf(format string, args []jsValue) jsValue {
	callArgs := make([]jsValue, 0, len(args)+1)
	callArgs = append(callArgs, format)
	callArgs = append(callArgs, args...)
	i := 1

	var failed bool
	out := replaceAllSubmatchFunc(reSprintfPlaceholder, format, func(m []group) string {
		if failed {
			return ""
		}
		res, ok := sprintfFormat(m, callArgs, &i)
		if !ok {
			failed = true
			return ""
		}
		return res
	})

	if failed {
		return false
	}
	return out
}

// sprintfFormat formats a single placeholder. The second result is false when
// the original would throw.
func sprintfFormat(m []group, callArgs []jsValue, i *int) (string, bool) {
	substring := m[0].s
	if substring == "%%" {
		return "%", true
	}

	argIndexRaw := m[1]
	modifiers := m[2].s
	minWidthRaw := m[3]
	precisionRaw := m[4]
	specifier := m[5].s

	padChar := " "
	leftJustify := false
	positiveNumberPrefix := ""
	for j := 0; j < len(modifiers); j++ {
		switch modifiers[j] {
		case ' ', '0':
			padChar = modifiers[j : j+1]
		case '+':
			positiveNumberPrefix = "+"
		case '-':
			leftJustify = true
		case '\'':
			if j+1 < len(modifiers) {
				_, size := decodeWTF8(modifiers, j+1)
				padChar = modifiers[j+1 : j+1+size]
				j += size
			}
		}
	}

	minWidthNum := 0.0
	if minWidthRaw.ok && minWidthRaw.s != "" {
		minWidthNum = stringToNumber(minWidthRaw.s)
	}
	if math.IsInf(minWidthNum, 0) || math.IsNaN(minWidthNum) {
		// The original throws 'Width must be finite'.
		return "", false
	}

	precisionNum := 0
	hasPrecision := false
	if !precisionRaw.ok || precisionRaw.s == "" {
		switch {
		case specifier == "d":
			precisionNum = 0
			hasPrecision = true
		case strings.Contains("fFeE", specifier) && specifier != "":
			precisionNum = 6
			hasPrecision = true
		}
	} else {
		precisionNum = int(stringToNumber(precisionRaw.s))
		hasPrecision = true
	}

	if argIndexRaw.ok && stringToNumber(argIndexRaw.s) == 0 {
		// Argument number must be greater than zero.
		return "", false
	}
	if argIndexRaw.ok && stringToNumber(argIndexRaw.s) >= float64(len(callArgs)) {
		// Too few arguments.
		return "", false
	}

	var value jsValue = undefined
	if argIndexRaw.ok {
		idx := int(stringToNumber(argIndexRaw.s))
		if idx >= 0 && idx < len(callArgs) {
			value = callArgs[idx]
		}
	} else {
		if *i < len(callArgs) {
			value = callArgs[*i]
		}
		*i++
	}

	switch specifier {
	case "%":
		return "%", true
	case "s":
		return formatStringSpec(toStringValue(value), leftJustify, minWidthNum, precisionNum, hasPrecision, padChar), true
	case "c":
		ch := fromUTF16([]uint16{toUint16(stringToNumber(toStringValue(value)))})
		return formatStringSpec(ch, leftJustify, minWidthNum, precisionNum, hasPrecision, padChar), true
	case "b":
		return formatBaseX(value, 2, leftJustify, minWidthNum, precisionNum, hasPrecision, padChar), true
	case "o":
		return formatBaseX(value, 8, leftJustify, minWidthNum, precisionNum, hasPrecision, padChar), true
	case "x":
		return formatBaseX(value, 16, leftJustify, minWidthNum, precisionNum, hasPrecision, padChar), true
	case "X":
		return jsToUpperCase(formatBaseX(value, 16, leftJustify, minWidthNum, precisionNum, hasPrecision, padChar)), true
	case "u":
		return formatBaseX(value, 10, leftJustify, minWidthNum, precisionNum, hasPrecision, padChar), true
	case "i", "d":
		number := stringToNumber(toStringValue(value))
		if math.IsNaN(number) {
			number = 0
		}
		number = jsMathRound(number - math.Mod(number, 1))
		prefix := positiveNumberPrefix
		if number < 0 {
			prefix = "-"
		}
		prec := 0
		if hasPrecision {
			prec = precisionNum
		}
		text := prefix + pad(numberToString(math.Abs(number)), prec, "0", false)
		if leftJustify && padChar == "0" {
			padChar = " "
		}
		return justify(text, prefix, leftJustify, minWidthNum, padChar), true
	case "e", "E", "f", "F", "g", "G":
		number := stringToNumber(toStringValue(value))
		prefix := positiveNumberPrefix
		if number < 0 {
			prefix = "-"
		}
		absNumber := math.Abs(number)
		var floatResult string
		switch strings.ToLower(specifier) {
		case "e":
			if hasPrecision {
				floatResult = toExponential(absNumber, precisionNum)
			} else {
				floatResult = toExponentialDefault(absNumber)
			}
		case "f":
			if hasPrecision {
				floatResult = toFixed(absNumber, precisionNum)
			} else {
				floatResult = numberToString(absNumber)
			}
		default:
			if hasPrecision {
				floatResult = toPrecision(absNumber, precisionNum)
			} else {
				floatResult = numberToString(absNumber)
			}
		}
		justified := justify(prefix+floatResult, prefix, leftJustify, minWidthNum, padChar)
		if strings.Index("eEfFgG", specifier)%2 == 0 {
			return justified, true
		}
		return jsToUpperCase(justified), true
	}

	// An unsupported specifier is consumed and produces nothing.
	return "", true
}

// toExponentialDefault implements toExponential without an argument, which
// uses as many digits as necessary to represent the value.
func toExponentialDefault(x float64) string {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return numberToString(x)
	}
	if x == 0 {
		return "0e+0"
	}
	return toExponential(x, shortestDigits(x)-1)
}

// shortestDigits returns the number of significant digits of the shortest
// round-trip representation of x.
func shortestDigits(x float64) int {
	e := strconv.FormatFloat(math.Abs(x), 'e', -1, 64)
	mantissa, _, _ := strings.Cut(e, "e")
	n := len(strings.Replace(mantissa, ".", "", 1))
	if n < 1 {
		return 1
	}
	return n
}

func pad(str string, length int, chr string, leftJustify bool) string {
	if chr == "" {
		chr = " "
	}
	n := length - utf16Len(str)
	if n <= 0 {
		return str
	}
	padding := strings.Repeat(chr, n)
	if leftJustify {
		return str + padding
	}
	return padding + str
}

func justify(value, prefix string, leftJustify bool, minWidth float64, padChar string) string {
	diff := int(minWidth) - utf16Len(value)
	if diff > 0 {
		if !leftJustify && padChar == "0" {
			return utf16Slice(value, 0, utf16Len(prefix)) +
				pad("", diff, "0", true) +
				utf16Slice(value, utf16Len(prefix), utf16Len(value))
		}
		return pad(value, int(minWidth), padChar, leftJustify)
	}
	return value
}

func formatBaseX(value jsValue, base int, leftJustify bool, minWidth float64, precision int, hasPrecision bool, padChar string) string {
	number := toUint32(value)
	prec := 0
	if hasPrecision {
		prec = precision
	}
	padded := pad(numberToRadixString(number, base), prec, "0", false)
	return justify(padded, "", leftJustify, minWidth, padChar)
}

func toUint32(v jsValue) uint32 {
	return uint32(toInt32(v))
}

func formatStringSpec(value string, leftJustify bool, minWidth float64, precision int, hasPrecision bool, padChar string) string {
	if hasPrecision {
		value = utf16Slice(value, 0, precision)
	}
	return justify(value, "", leftJustify, minWidth, padChar)
}

// replaceAllSubmatchFunc replaces every match, passing the capture groups to
// the callback.
func replaceAllSubmatchFunc(re *regexp.Regexp, s string, fn func([]group) string) string {
	matches := re.FindAllStringSubmatchIndex(s, -1)
	if matches == nil {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		b.WriteString(s[last:m[0]])
		b.WriteString(fn(indexToGroups(s, m)))
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}
