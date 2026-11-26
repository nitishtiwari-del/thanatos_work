package jsonata

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
)

// argAt returns the argument at the given index, or nil if the call supplied
// fewer arguments.
func argAt(args []any, index int) any {
	if index < len(args) {
		return args[index]
	}
	return nil
}

func argString(args []any, index int) (string, bool) {
	s, ok := argAt(args, index).(string)
	return s, ok
}

func argNumber(args []any, index int) (float64, bool) {
	n, ok := argAt(args, index).(float64)
	return n, ok
}

func argArray(args []any, index int) (*Array, bool) {
	a, ok := argAt(args, index).(*Array)
	return a, ok
}

// callFunction invokes a function value from the implementation of a
// built-in function.
func callFunction(ctx *callContext, fn any, args []any) (any, error) {
	var input any
	if l, ok := fn.(*lambda); ok {
		input = l.input
	}
	return ctx.exec.apply(fn, args, input, ctx.env)
}

// functionSum returns the total of the values in an array.
func functionSum(args []any) (any, error) {
	// undefined inputs always return undefined
	arr, ok := argArray(args, 0)
	if !ok {
		return nil, nil
	}
	total := 0.0
	for _, item := range arr.Items {
		num, _ := item.(float64)
		total += num
	}
	return total, nil
}

// functionCount returns the number of items in an array.
func functionCount(args []any) (any, error) {
	arr, ok := argArray(args, 0)
	if !ok {
		return float64(0), nil
	}
	return float64(len(arr.Items)), nil
}

// functionMax returns the largest value in an array.
func functionMax(args []any) (any, error) {
	arr, ok := argArray(args, 0)
	if !ok || len(arr.Items) == 0 {
		return nil, nil
	}
	result := math.Inf(-1)
	for _, item := range arr.Items {
		num, ok := item.(float64)
		if !ok || math.IsNaN(num) {
			return math.NaN(), nil
		}
		if num > result {
			result = num
		}
	}
	return result, nil
}

// functionMin returns the smallest value in an array.
func functionMin(args []any) (any, error) {
	arr, ok := argArray(args, 0)
	if !ok || len(arr.Items) == 0 {
		return nil, nil
	}
	result := math.Inf(1)
	for _, item := range arr.Items {
		num, ok := item.(float64)
		if !ok || math.IsNaN(num) {
			return math.NaN(), nil
		}
		if num < result {
			result = num
		}
	}
	return result, nil
}

// functionAverage returns the mean of the values in an array.
func functionAverage(args []any) (any, error) {
	arr, ok := argArray(args, 0)
	if !ok || len(arr.Items) == 0 {
		return nil, nil
	}
	total := 0.0
	for _, item := range arr.Items {
		num, _ := item.(float64)
		total += num
	}
	return total / float64(len(arr.Items)), nil
}

// functionString converts a value to a string.
func functionString(arg any, prettify bool) (any, error) {
	// undefined inputs always return undefined
	if arg == nil {
		return nil, nil
	}
	if str, ok := arg.(string); ok {
		// already a string
		return str, nil
	}
	if isFunction(arg) {
		// functions (built-in and lambda) convert to an empty string
		return "", nil
	}
	if num, ok := arg.(float64); ok && (math.IsInf(num, 0) || math.IsNaN(num)) {
		return nil, newError("D3001").withValue(num)
	}
	opts := jsonOptions{functionsAsEmpty: true, limitPrecision: true}
	if prettify {
		opts.indent = "  "
	}
	if arr, ok := arg.(*Array); ok && arr.outerWrapper && len(arr.Items) > 0 {
		arg = arr.Items[0]
	}
	text, defined, err := jsonEncode(arg, opts)
	if err != nil {
		return nil, err
	}
	if !defined {
		return nil, nil
	}
	return text, nil
}

// jsSlice implements the slice method of a JavaScript array.
func jsSlice(items []string, start, end int, hasEnd bool) []string {
	length := len(items)
	if start < 0 {
		start = length + start
		if start < 0 {
			start = 0
		}
	} else if start > length {
		start = length
	}
	stop := length
	if hasEnd {
		stop = end
		if stop < 0 {
			stop = length + stop
			if stop < 0 {
				stop = 0
			}
		} else if stop > length {
			stop = length
		}
	}
	if stop < start {
		return nil
	}
	return items[start:stop]
}

// functionSubstring returns part of a string, by code point.
func functionSubstring(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	// An argument that was not supplied is not a number, which the
	// arithmetic below carries through as it does in JavaScript.
	start := math.NaN()
	if value, ok := argNumber(args, 1); ok {
		start = value
	}
	points := codePoints(str)
	strLength := float64(len(points))

	if strLength+start < 0 {
		start = 0
	}

	if length, ok := argNumber(args, 2); ok {
		if length <= 0 {
			return "", nil
		}
		end := strLength + start + length
		if start >= 0 {
			end = start + length
		}
		return strings.Join(jsSlice(points, toInteger(start), toInteger(end), true), ""), nil
	}
	return strings.Join(jsSlice(points, toInteger(start), 0, false), ""), nil
}

// toInteger converts a number to an index, as the array methods of
// JavaScript do: the fraction is dropped and a value that is not a number
// counts as zero.
func toInteger(value float64) int {
	switch {
	case math.IsNaN(value):
		return 0
	case math.IsInf(value, 1) || value > math.MaxInt32:
		return math.MaxInt32
	case math.IsInf(value, -1) || value < math.MinInt32:
		return math.MinInt32
	}
	return int(math.Trunc(value))
}

// argText returns a string argument, converting an argument that was not
// supplied the way JavaScript converts undefined.
func argText(args []any, index int) string {
	if text, ok := argString(args, index); ok {
		return text
	}
	return jsToString(argAt(args, index))
}

// functionSubstringBefore returns the part of a string before a substring.
func functionSubstringBefore(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	chars := argText(args, 1)
	pos := utf16IndexOf(str, chars, 0)
	if pos > -1 {
		return utf16Substring(str, 0, pos), nil
	}
	return str, nil
}

// functionSubstringAfter returns the part of a string after a substring.
func functionSubstringAfter(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	chars := argText(args, 1)
	pos := utf16IndexOf(str, chars, 0)
	if pos > -1 {
		return utf16Substring(str, pos+utf16Length(chars), utf16Length(str)), nil
	}
	return str, nil
}

func functionLowercase(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	return toLowerCase(str), nil
}

func functionUppercase(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	return toUpperCase(str), nil
}

// functionLength returns the number of code points in a string.
func functionLength(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	return float64(len(codePoints(str))), nil
}

var whitespaceRuns = regexp.MustCompile(`[ \t\n\r]+`)

// functionTrim normalizes and trims the whitespace within a string.
func functionTrim(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	// normalize whitespace
	result := whitespaceRuns.ReplaceAllString(str, " ")
	result = strings.TrimPrefix(result, " ")
	result = strings.TrimSuffix(result, " ")
	return result, nil
}

// functionPad pads a string to a minimum width.
func functionPad(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	widthValue, _ := argNumber(args, 1)
	char, ok := argString(args, 2)
	if !ok || char == "" {
		char = " "
	}
	width := math.Trunc(widthValue)
	padLength := math.Abs(width) - float64(len(codePoints(str)))
	if !(padLength > 0) {
		return str, nil
	}
	// Limit the length of the padding to ten million characters (1e7) to
	// protect against excessive memory allocation, consistent with the hard
	// limit imposed by the range operator (see error D2014).
	if padLength > 1e7 {
		return nil, newError("D2016").withValue(padLength)
	}
	count := int(padLength)
	padding := strings.Repeat(char, count)
	if len(codePoints(char)) > 1 {
		padding = strings.Join(jsSlice(codePoints(padding), 0, count, true), "")
	}
	if width > 0 {
		return str + padding, nil
	}
	return padding + str, nil
}

// evaluateMatcher invokes a matcher function and checks the structure of
// what it returns.
func evaluateMatcher(ctx *callContext, matcher any, args []any) (*Object, error) {
	result, err := callFunction(ctx, matcher, args)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	match, ok := result.(*Object)
	if ok {
		_, startIsNumber := match.Lookup("start").(float64)
		_, endIsNumber := match.Lookup("end").(float64)
		_, groupsIsArray := match.Lookup("groups").(*Array)
		if startIsNumber || endIsNumber || groupsIsArray || isFunction(match.Lookup("next")) {
			return match, nil
		}
	}
	// the matcher function didn't return the correct structure
	return nil, newError("T1010")
}

// matchNext invokes the next function of a match, returning the following
// match.
func matchNext(ctx *callContext, match *Object) (*Object, error) {
	next := match.Lookup("next")
	if !isFunction(next) {
		// Not a JSONata error: the reference implementation fails here with
		// an error of its own runtime.
		return nil, fmt.Errorf("jsonata: the matcher did not return a next function")
	}
	return evaluateMatcher(ctx, next, nil)
}

// matchStart returns the start offset recorded in a match.
func matchStart(match *Object) (int, bool) {
	start, ok := match.Lookup("start").(float64)
	return int(start), ok
}

// functionContains tests whether a string contains a token.
func functionContains(ctx *callContext, args []any) (any, error) {
	str, ok := argString(args, 0)
	token := argAt(args, 1)
	// undefined inputs always return undefined
	if !ok || token == nil {
		return nil, nil
	}
	if text, ok := token.(string); ok {
		return utf16IndexOf(str, text, 0) != -1, nil
	}
	matches, err := evaluateMatcher(ctx, token, []any{str})
	if err != nil {
		return nil, err
	}
	return matches != nil, nil
}

// functionMatch returns the details of each match of a regex in a string.
func functionMatch(ctx *callContext, args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	regex := argAt(args, 1)
	limit, hasLimit := argNumber(args, 2)
	// limit, if specified, must be a non-negative number
	if hasLimit && limit < 0 {
		return nil, newError("D3040").withValue(limit).withIndex(3)
	}

	result := ctx.exec.createSequence()
	if !hasLimit || limit > 0 {
		count := 0.0
		matches, err := evaluateMatcher(ctx, regex, []any{str})
		if err != nil {
			return nil, err
		}
		for matches != nil && (!hasLimit || count < limit) {
			entry := NewObject()
			entry.Set("match", matches.Lookup("match"))
			entry.Set("index", matches.Lookup("start"))
			entry.Set("groups", matches.Lookup("groups"))
			if err := ctx.exec.push(result, entry); err != nil {
				return nil, err
			}
			matches, err = matchNext(ctx, matches)
			if err != nil {
				return nil, err
			}
			count++
		}
	}
	return result, nil
}

// functionReplace replaces the matches of a pattern in a string.
func functionReplace(ctx *callContext, args []any) (any, error) {
	str, ok := argString(args, 0)
	pattern := argAt(args, 1)
	// undefined inputs always return undefined
	if !ok || pattern == nil {
		return nil, nil
	}
	replacement := argAt(args, 2)
	limit, hasLimit := argNumber(args, 3)

	// pattern cannot be an empty string
	if text, isString := pattern.(string); isString && text == "" {
		return nil, newError("D3010").withValue(text).withIndex(2)
	}
	// limit, if specified, must be a non-negative number
	if hasLimit && limit < 0 {
		return nil, newError("D3011").withValue(limit).withIndex(4)
	}

	var replacer func(match *Object) (any, error)
	if text, isString := replacement.(string); isString {
		replacer = func(match *Object) (any, error) {
			return expandReplacement(text, match), nil
		}
	} else {
		replacer = func(match *Object) (any, error) {
			return callFunction(ctx, replacement, []any{match})
		}
	}

	var result strings.Builder
	position := 0
	length := utf16Length(str)

	if hasLimit && limit <= 0 {
		return str, nil
	}
	count := 0.0
	if text, isString := pattern.(string); isString {
		replacementText := argText(args, 2)
		index := utf16IndexOf(str, text, position)
		for index != -1 && (!hasLimit || count < limit) {
			result.WriteString(utf16Substring(str, position, index))
			result.WriteString(replacementText)
			position = index + utf16Length(text)
			count++
			index = utf16IndexOf(str, text, position)
		}
		result.WriteString(utf16Substring(str, position, length))
		return result.String(), nil
	}

	matches, err := evaluateMatcher(ctx, pattern, []any{str})
	if err != nil {
		return nil, err
	}
	if matches == nil {
		return str, nil
	}
	for matches != nil && (!hasLimit || count < limit) {
		start, _ := matchStart(matches)
		result.WriteString(utf16Substring(str, position, start))
		replacedWith, err := replacer(matches)
		if err != nil {
			return nil, err
		}
		text, isString := replacedWith.(string)
		if !isString {
			// not a string - throw error
			return nil, newError("D3012").withValue(replacedWith)
		}
		result.WriteString(text)
		matchText, _ := matches.Lookup("match").(string)
		position = start + utf16Length(matchText)
		count++
		matches, err = matchNext(ctx, matches)
		if err != nil {
			return nil, err
		}
	}
	result.WriteString(utf16Substring(str, position, length))
	return result.String(), nil
}

// expandReplacement copies the replacement text, substituting any occurrence
// of $n with the text matched by the corresponding group.
func expandReplacement(replacement string, match *Object) string {
	groups, _ := match.Lookup("groups").(*Array)
	groupCount := 0
	if groups != nil {
		groupCount = len(groups.Items)
	}
	matchText, _ := match.Lookup("match").(string)

	var substitute strings.Builder
	units := toUTF16(replacement)
	position := 0
	index := indexOfUnit(units, '$', position)
	for index != -1 && position < len(units) {
		substitute.WriteString(fromUTF16(units[position:index]))
		position = index + 1
		var dollarVal uint16
		if position < len(units) {
			dollarVal = units[position]
		}
		switch {
		case dollarVal == '$':
			// literal $
			substitute.WriteString("$")
			position++
		case dollarVal == '0':
			substitute.WriteString(matchText)
			position++
		default:
			var maxDigits int
			if groupCount == 0 {
				// no sub-matches; any $ followed by a digit will be replaced
				// by an empty string
				maxDigits = 1
			} else {
				// max number of digits to parse following the $
				maxDigits = int(math.Floor(math.Log(float64(groupCount))*math.Log10E)) + 1
			}
			end := position + maxDigits
			if end > len(units) {
				end = len(units)
			}
			groupIndex, ok := parseLeadingInt(fromUTF16(units[position:end]))
			if maxDigits > 1 && groupIndex > groupCount {
				end := position + maxDigits - 1
				if end > len(units) {
					end = len(units)
				}
				groupIndex, ok = parseLeadingInt(fromUTF16(units[position:end]))
			}
			if ok {
				if groupCount > 0 && groupIndex-1 >= 0 && groupIndex-1 < groupCount {
					if submatch, isString := groups.Items[groupIndex-1].(string); isString {
						substitute.WriteString(submatch)
					}
				}
				position += len(strconv.Itoa(groupIndex))
			} else {
				// not a capture group, treat the $ as literal
				substitute.WriteString("$")
			}
		}
		index = indexOfUnit(units, '$', position)
	}
	if position < len(units) {
		substitute.WriteString(fromUTF16(units[position:]))
	}
	return substitute.String()
}

// parseLeadingInt parses the leading decimal digits of a string, as
// parseInt does.
func parseLeadingInt(s string) (int, bool) {
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, false
	}
	value, err := strconv.Atoi(s[:end])
	if err != nil {
		return 0, false
	}
	return value, true
}

// functionSplit splits a string into an array of substrings.
func functionSplit(ctx *callContext, args []any) (any, error) {
	str, ok := argString(args, 0)
	separator := argAt(args, 1)
	// undefined inputs always return undefined
	if !ok || separator == nil {
		return nil, nil
	}
	limit, hasLimit := argNumber(args, 2)
	// limit, if specified, must be a non-negative number
	if hasLimit && limit < 0 {
		return nil, newError("D3020").withValue(limit).withIndex(3)
	}

	result := NewArray()
	if hasLimit && limit <= 0 {
		return result, nil
	}
	if text, isString := separator.(string); isString {
		parts := splitString(str, text)
		if hasLimit && len(parts) > int(limit) {
			parts = parts[:int(limit)]
		}
		for _, part := range parts {
			result.Items = append(result.Items, part)
		}
		return result, nil
	}

	count := 0.0
	matches, err := evaluateMatcher(ctx, separator, []any{str})
	if err != nil {
		return nil, err
	}
	if matches == nil {
		result.Items = append(result.Items, str)
		return result, nil
	}
	start := 0
	for matches != nil && (!hasLimit || count < limit) {
		matchStartPos, _ := matchStart(matches)
		result.Items = append(result.Items, utf16Substring(str, start, matchStartPos))
		if end, ok := matches.Lookup("end").(float64); ok {
			start = int(end)
		}
		matches, err = matchNext(ctx, matches)
		if err != nil {
			return nil, err
		}
		count++
	}
	if !hasLimit || count < limit {
		result.Items = append(result.Items, utf16Substring(str, start, utf16Length(str)))
	}
	return result, nil
}

// splitString splits a string on a separator, as String.prototype.split
// does: an empty separator splits the string into its code units.
func splitString(str, separator string) []string {
	if separator == "" {
		units := toUTF16(str)
		parts := make([]string, 0, len(units))
		for _, unit := range units {
			parts = append(parts, fromUTF16([]uint16{unit}))
		}
		return parts
	}
	var parts []string
	position := 0
	length := utf16Length(str)
	for {
		index := utf16IndexOf(str, separator, position)
		if index == -1 {
			parts = append(parts, utf16Substring(str, position, length))
			return parts
		}
		parts = append(parts, utf16Substring(str, position, index))
		position = index + utf16Length(separator)
	}
}

// functionJoin joins an array of strings.
func functionJoin(args []any) (any, error) {
	arr, ok := argArray(args, 0)
	if !ok {
		return nil, nil
	}
	separator, ok := argString(args, 1)
	if !ok {
		// if the separator is not specified, default to an empty string
		separator = ""
	}
	parts := make([]string, 0, len(arr.Items))
	for _, item := range arr.Items {
		text, _ := item.(string)
		parts = append(parts, text)
	}
	return strings.Join(parts, separator), nil
}

func functionNumber(args []any) (any, error) {
	arg := argAt(args, 0)
	// undefined inputs always return undefined
	if arg == nil {
		return nil, nil
	}
	switch value := arg.(type) {
	case float64:
		// already a number
		return value, nil
	case string:
		if decimalNumber.MatchString(value) {
			if parsed, err := strconv.ParseFloat(value, 64); err == nil && !math.IsInf(parsed, 0) {
				return parsed, nil
			}
		}
		if radixNumber.MatchString(value) {
			return jsNumberFromString(value), nil
		}
	case bool:
		// booleans cast to 1 and 0
		if value {
			return float64(1), nil
		}
		return float64(0), nil
	}
	return nil, newError("D3030").withValue(arg).withIndex(1)
}

var (
	decimalNumber = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?([Ee][-+]?[0-9]+)?$`)
	radixNumber   = regexp.MustCompile(`^(0[xX][0-9A-Fa-f]+)|(0[oO][0-7]+)|(0[bB][0-1]+)$`)
)

// jsNumberFromString converts a string to a number the way the Number
// function of JavaScript does for the radix prefixes.
func jsNumberFromString(value string) float64 {
	if len(value) > 2 {
		digits := value[2:]
		var base int
		switch value[1] {
		case 'x', 'X':
			base = 16
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		if base != 0 {
			if parsed, err := strconv.ParseUint(digits, base, 64); err == nil {
				return float64(parsed)
			}
			if parsed, ok := new(big.Int).SetString(digits, base); ok {
				result, _ := new(big.Float).SetInt(parsed).Float64()
				return result
			}
		}
	}
	return math.NaN()
}

func functionAbs(args []any) (any, error) {
	value, ok := argNumber(args, 0)
	if !ok {
		return nil, nil
	}
	return math.Abs(value), nil
}

func functionFloor(args []any) (any, error) {
	value, ok := argNumber(args, 0)
	if !ok {
		return nil, nil
	}
	return math.Floor(value), nil
}

func functionCeil(args []any) (any, error) {
	value, ok := argNumber(args, 0)
	if !ok {
		return nil, nil
	}
	return math.Ceil(value), nil
}

// jsRound rounds half towards positive infinity, as Math.round does.
func jsRound(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return value
	}
	return math.Floor(value + 0.5)
}

// functionRound rounds a number to the given number of decimal places,
// rounding halves to the nearest even number.
func functionRound(args []any) (any, error) {
	value, ok := argNumber(args, 0)
	if !ok {
		return nil, nil
	}
	precision, _ := argNumber(args, 1)
	return roundHalfEven(value, precision), nil
}

func roundHalfEven(value, precision float64) float64 {
	if precision != 0 {
		// Shift the decimal place. This has to be done in a string since
		// multiplying by a power of ten can introduce floating point
		// precision errors which mess up the rounding algorithm.
		value = shiftExponent(value, precision)
	}
	// round up to nearest int
	result := jsRound(value)
	diff := result - value
	if math.Abs(diff) == 0.5 && math.Abs(math.Mod(result, 2)) == 1 {
		// rounded the wrong way - adjust to nearest even number
		result = result - 1
	}
	if precision != 0 {
		// Shift back
		result = shiftExponent(result, -precision)
	}
	if result == 0 {
		// JSON doesn't do -0
		return 0
	}
	return result
}

// shiftExponent multiplies a number by a power of ten by adjusting the
// exponent of its decimal form.
func shiftExponent(value, places float64) float64 {
	text := formatNumberJS(value)
	mantissa := text
	exponent := places
	if index := strings.IndexByte(text, 'e'); index != -1 {
		mantissa = text[:index]
		current, err := strconv.ParseFloat(text[index+1:], 64)
		if err == nil {
			exponent = current + places
		}
	}
	return jsParseNumber(mantissa + "e" + formatNumberJS(exponent))
}

// jsParseNumber converts a string to a number the way JavaScript's unary
// plus operator does: text that is not a number at all gives NaN, and text
// that is out of range gives infinity.
func jsParseNumber(text string) float64 {
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		if numErr, ok := err.(*strconv.NumError); ok && numErr.Err == strconv.ErrRange {
			return value
		}
		return math.NaN()
	}
	return value
}

func functionSqrt(args []any) (any, error) {
	value, ok := argNumber(args, 0)
	if !ok {
		return nil, nil
	}
	if value < 0 {
		return nil, newError("D3060").withIndex(1).withValue(value)
	}
	return math.Sqrt(value), nil
}

func functionPower(args []any) (any, error) {
	base, ok := argNumber(args, 0)
	if !ok {
		return nil, nil
	}
	exp := math.NaN()
	if value, ok := argNumber(args, 1); ok {
		exp = value
	}
	result := math.Pow(base, exp)
	if math.IsInf(result, 0) || math.IsNaN(result) {
		return nil, newError("D3061").withIndex(1).withValue(base).withExp(argAt(args, 1))
	}
	return result, nil
}

func functionRandom() (any, error) {
	return rand.Float64(), nil
}

// functionBoolean casts a value to its effective boolean value.
func functionBoolean(arg any) (any, error) {
	// undefined inputs always return undefined
	if arg == nil {
		return nil, nil
	}
	switch value := arg.(type) {
	case *Array:
		switch {
		case len(value.Items) == 1:
			return functionBoolean(value.Items[0])
		case len(value.Items) > 1:
			for _, item := range value.Items {
				truthy, err := functionBoolean(item)
				if err != nil {
					return nil, err
				}
				if truthy == true {
					return true, nil
				}
			}
		}
		return false, nil
	case string:
		return len(value) > 0, nil
	case bool:
		return value, nil
	case nullValue:
		return false, nil
	case *Object:
		return value.Len() > 0, nil
	}
	if numeric, err := isNumeric(arg); err != nil {
		return nil, err
	} else if numeric {
		return arg.(float64) != 0, nil
	}
	return false, nil
}

func functionNot(args []any) (any, error) {
	arg := argAt(args, 0)
	// undefined inputs always return undefined
	if arg == nil {
		return nil, nil
	}
	truthy, err := functionBoolean(arg)
	if err != nil {
		return nil, err
	}
	return truthy != true, nil
}

// hofFuncArgs builds the arguments to be supplied to the function argument
// of the higher order functions map, filter, each, sift and single.
func hofFuncArgs(fn any, arg1, arg2, arg3 any) []any {
	// the first arg (the value) is required
	funcArgs := []any{arg1}
	// the other two are optional - only supply them if the function can
	// take them
	length := arity(fn)
	if length >= 2 {
		funcArgs = append(funcArgs, arg2)
	}
	if length >= 3 {
		funcArgs = append(funcArgs, arg3)
	}
	return funcArgs
}

// functionMap applies a function to each value of an array.
func functionMap(ctx *callContext, args []any) (any, error) {
	arr, ok := argArray(args, 0)
	if !ok {
		return nil, nil
	}
	fn := argAt(args, 1)
	result := ctx.exec.createSequence()
	for i, item := range arr.Items {
		res, err := callFunction(ctx, fn, hofFuncArgs(fn, item, float64(i), arr))
		if err != nil {
			return nil, err
		}
		if res != nil {
			if err := ctx.exec.push(result, res); err != nil {
				return nil, err
			}
		}
	}
	return result, nil
}

// functionFilter keeps the values of an array that satisfy a predicate.
func functionFilter(ctx *callContext, args []any) (any, error) {
	arr, ok := argArray(args, 0)
	if !ok {
		return nil, nil
	}
	fn := argAt(args, 1)
	result := ctx.exec.createSequence()
	for i, entry := range arr.Items {
		res, err := callFunction(ctx, fn, hofFuncArgs(fn, entry, float64(i), arr))
		if err != nil {
			return nil, err
		}
		truthy, err := functionBoolean(res)
		if err != nil {
			return nil, err
		}
		if truthy == true {
			if err := ctx.exec.push(result, entry); err != nil {
				return nil, err
			}
		}
	}
	return result, nil
}

// functionSingle returns the single value of an array that satisfies a
// predicate, and fails if there is not exactly one.
func functionSingle(ctx *callContext, args []any) (any, error) {
	arr, ok := argArray(args, 0)
	if !ok {
		return nil, nil
	}
	fn := argAt(args, 1)
	hasFoundMatch := false
	var result any
	for i, entry := range arr.Items {
		positiveResult := true
		if fn != nil {
			res, err := callFunction(ctx, fn, hofFuncArgs(fn, entry, float64(i), arr))
			if err != nil {
				return nil, err
			}
			truthy, err := functionBoolean(res)
			if err != nil {
				return nil, err
			}
			positiveResult = truthy == true
		}
		if positiveResult {
			if !hasFoundMatch {
				result = entry
				hasFoundMatch = true
			} else {
				return nil, newError("D3138").withIndex(i)
			}
		}
	}
	if !hasFoundMatch {
		return nil, newError("D3139")
	}
	return result, nil
}

// functionZip convolves (zips) each value from a set of arrays.
func functionZip(args []any) (any, error) {
	result := NewArray()
	length := math.Inf(1)
	for _, arg := range args {
		if arr, ok := arg.(*Array); ok {
			length = math.Min(length, float64(len(arr.Items)))
		} else {
			length = 0
		}
	}
	if math.IsInf(length, 1) {
		length = 0
	}
	for i := 0; i < int(length); i++ {
		tuple := NewArray()
		for _, arg := range args {
			arr := arg.(*Array)
			tuple.Items = append(tuple.Items, arr.Items[i])
		}
		result.Items = append(result.Items, tuple)
	}
	return result, nil
}

// functionFoldLeft reduces an array to a single value.
func functionFoldLeft(ctx *callContext, args []any) (any, error) {
	sequence, ok := argArray(args, 0)
	if !ok {
		return nil, nil
	}
	fn := argAt(args, 1)
	init := argAt(args, 2)
	count := arity(fn)
	if count < 2 {
		return nil, newError("D3050").withIndex(1)
	}
	var result any
	index := 0
	if init == nil && len(sequence.Items) > 0 {
		result = sequence.Items[0]
		index = 1
	} else {
		result = init
	}
	for index < len(sequence.Items) {
		callArgs := []any{result, sequence.Items[index]}
		if count >= 3 {
			callArgs = append(callArgs, float64(index))
		}
		if count >= 4 {
			callArgs = append(callArgs, sequence)
		}
		var err error
		result, err = callFunction(ctx, fn, callArgs)
		if err != nil {
			return nil, err
		}
		index++
	}
	return result, nil
}

// functionKeys returns the keys of an object, or the merged keys of the
// objects in an array.
func (x *execution) functionKeys(arg any) *Array {
	result := x.createSequence()
	switch value := arg.(type) {
	case *Array:
		// merge the keys of all of the items in the array
		merged := NewObject()
		for _, item := range value.Items {
			for _, key := range x.functionKeys(item).Items {
				merged.Set(key.(string), true)
			}
		}
		return x.functionKeys(merged)
	case *Object:
		for _, key := range value.Keys() {
			result.Items = append(result.Items, key)
		}
	}
	return result
}

// functionLookup returns the value of a key in an object, or the values of
// that key in the objects of an array.
func (x *execution) functionLookup(input any, key string) any {
	switch value := input.(type) {
	case *Array:
		result := x.createSequence()
		for _, item := range value.Items {
			res := x.functionLookup(item, key)
			if res == nil {
				continue
			}
			if arr, ok := res.(*Array); ok {
				result.Items = append(result.Items, arr.Items...)
			} else {
				result.Items = append(result.Items, res)
			}
		}
		return result
	case *Object:
		if found, ok := value.Get(key); ok {
			return found
		}
	}
	return nil
}

// functionAppend appends the second argument to the first.
func (x *execution) functionAppend(arg1, arg2 any) (any, error) {
	// disregard undefined args
	if arg1 == nil {
		return arg2, nil
	}
	if arg2 == nil {
		return arg1, nil
	}
	// if either argument is not an array, make it so
	first, ok := arg1.(*Array)
	if !ok {
		first = x.createSequence(arg1)
	}
	second, ok := arg2.(*Array)
	if !ok {
		second = NewArray(arg2)
	}
	size := len(first.Items) + len(second.Items)
	if max := x.maxSequence(); max > 0 && size > max {
		return nil, newError("D2015").withValue(float64(size))
	}
	// concatenating two arrays produces a plain array
	result := &Array{Items: make([]any, 0, size)}
	result.Items = append(result.Items, first.Items...)
	result.Items = append(result.Items, second.Items...)
	return result, nil
}

func functionExists(args []any) (any, error) {
	return argAt(args, 0) != nil, nil
}

// functionSpread splits an object into an array of objects with one member
// each.
func (x *execution) functionSpread(arg any) (any, error) {
	result := x.createSequence()
	switch value := arg.(type) {
	case *Array:
		// spread all of the items in the array
		var combined any = result
		for _, item := range value.Items {
			spread, err := x.functionSpread(item)
			if err != nil {
				return nil, err
			}
			combined, err = x.functionAppend(combined, spread)
			if err != nil {
				return nil, err
			}
		}
		return combined, nil
	case *Object:
		for _, key := range value.Keys() {
			item, _ := value.Get(key)
			obj := NewObject()
			obj.Set(key, item)
			result.Items = append(result.Items, obj)
		}
		return result, nil
	case *lambda:
		// a lambda is spread as itself
		return arg, nil
	default:
		if arg == nil {
			return result, nil
		}
		return arg, nil
	}
}

// functionMerge merges an array of objects into a single object.
func functionMerge(args []any) (any, error) {
	arr, ok := argArray(args, 0)
	if !ok {
		return nil, nil
	}
	result := NewObject()
	for _, item := range arr.Items {
		obj, ok := item.(*Object)
		if !ok {
			continue
		}
		for _, key := range obj.Keys() {
			value, _ := obj.Get(key)
			result.Set(key, value)
		}
	}
	return result, nil
}

// functionReverse reverses the order of the items in an array.
func functionReverse(args []any) (any, error) {
	arr, ok := argArray(args, 0)
	if !ok {
		return nil, nil
	}
	if len(arr.Items) <= 1 {
		return arr, nil
	}
	result := &Array{Items: make([]any, len(arr.Items))}
	for i, item := range arr.Items {
		result.Items[len(arr.Items)-i-1] = item
	}
	return result, nil
}

// functionEach applies a function to each key/value pair of an object.
func functionEach(ctx *callContext, args []any) (any, error) {
	result := ctx.exec.createSequence()
	obj, ok := argAt(args, 0).(*Object)
	if !ok {
		return result, nil
	}
	fn := argAt(args, 1)
	for _, key := range obj.Keys() {
		value, _ := obj.Get(key)
		res, err := callFunction(ctx, fn, hofFuncArgs(fn, value, key, obj))
		if err != nil {
			return nil, err
		}
		if res != nil {
			if err := ctx.exec.push(result, res); err != nil {
				return nil, err
			}
		}
	}
	return result, nil
}

// functionError raises an error with the given message.
func functionError(args []any) (any, error) {
	message, ok := argString(args, 0)
	if !ok {
		message = "$error() function evaluated"
	}
	return nil, newError("D3137").withMessage(message)
}

// functionAssert raises an error if the condition is not met.
func functionAssert(args []any) (any, error) {
	condition, _ := argAt(args, 0).(bool)
	if !condition {
		message, ok := argString(args, 1)
		if !ok {
			message = "$assert() statement failed"
		}
		return nil, newError("D3141").withMessage(message)
	}
	return nil, nil
}

// functionType returns the type of a value.
func functionType(args []any) (any, error) {
	value := argAt(args, 0)
	if value == nil {
		return nil, nil
	}
	if _, ok := value.(nullValue); ok {
		return "null", nil
	}
	if numeric, err := isNumeric(value); err != nil {
		return nil, err
	} else if numeric {
		return "number", nil
	}
	switch value.(type) {
	case string:
		return "string", nil
	case bool:
		return "boolean", nil
	case *Array:
		return "array", nil
	}
	if isFunction(value) {
		return "function", nil
	}
	return "object", nil
}

// sortItems implements a stable merge sort with the given comparator, which
// reports whether its two arguments should be swapped.
func sortItems(arr *Array, comparator func(a, b any) (bool, error)) (*Array, error) {
	if len(arr.Items) <= 1 {
		return arr, nil
	}
	var merge func(left, right []any) ([]any, error)
	merge = func(left, right []any) ([]any, error) {
		merged := make([]any, 0, len(left)+len(right))
		for len(left) > 0 && len(right) > 0 {
			swap, err := comparator(left[0], right[0])
			if err != nil {
				return nil, err
			}
			if swap {
				// if the comparator returns true, swap left and right
				merged = append(merged, right[0])
				right = right[1:]
			} else {
				// otherwise keep the same order
				merged = append(merged, left[0])
				left = left[1:]
			}
		}
		merged = append(merged, left...)
		merged = append(merged, right...)
		return merged, nil
	}
	var msort func(items []any) ([]any, error)
	msort = func(items []any) ([]any, error) {
		if len(items) <= 1 {
			return items, nil
		}
		middle := len(items) / 2
		left, err := msort(items[:middle])
		if err != nil {
			return nil, err
		}
		right, err := msort(items[middle:])
		if err != nil {
			return nil, err
		}
		return merge(left, right)
	}
	sorted, err := msort(arr.Items)
	if err != nil {
		return nil, err
	}
	return &Array{Items: sorted}, nil
}

// functionSort sorts an array, with an optional comparison function.
func functionSort(ctx *callContext, args []any) (any, error) {
	arr, ok := argArray(args, 0)
	if !ok {
		return nil, nil
	}
	if len(arr.Items) <= 1 {
		return arr, nil
	}
	comparator := argAt(args, 1)
	var comp func(a, b any) (bool, error)
	if comparator == nil {
		// inject a default comparator - only works for numeric or string
		// arrays
		numbers, err := isArrayOfNumbers(arr)
		if err != nil {
			return nil, err
		}
		if !numbers && !isArrayOfStrings(arr) {
			return nil, newError("D3070").withIndex(1)
		}
		comp = func(a, b any) (bool, error) {
			if as, ok := a.(string); ok {
				bs, _ := b.(string)
				return as > bs, nil
			}
			an, _ := a.(float64)
			bn, _ := b.(float64)
			return an > bn, nil
		}
	} else {
		comp = func(a, b any) (bool, error) {
			res, err := callFunction(ctx, comparator, []any{a, b})
			if err != nil {
				return false, err
			}
			return jsTruthy(res), nil
		}
	}
	return sortItems(arr, comp)
}

// functionShuffle randomly shuffles the contents of an array.
func functionShuffle(args []any) (any, error) {
	arr, ok := argArray(args, 0)
	if !ok {
		return nil, nil
	}
	if len(arr.Items) <= 1 {
		return arr, nil
	}
	// shuffle using the 'inside-out' variant of the Fisher-Yates algorithm
	result := &Array{Items: make([]any, len(arr.Items))}
	for i, item := range arr.Items {
		j := int(math.Floor(rand.Float64() * float64(i+1)))
		if i != j {
			result.Items[i] = result.Items[j]
		}
		result.Items[j] = item
	}
	return result, nil
}

// functionDistinct returns the values of a sequence with duplicates removed.
func (x *execution) functionDistinct(arg any) (any, error) {
	arr, ok := arg.(*Array)
	if !ok {
		return arg, nil
	}
	if len(arr.Items) <= 1 {
		return arr, nil
	}
	results := NewArray()
	if arr.sequence {
		results = x.createSequence()
	}
	for _, value := range arr.Items {
		// is this value already in the result sequence?
		includes := false
		for _, existing := range results.Items {
			if deepEqual(value, existing) {
				includes = true
				break
			}
		}
		if !includes {
			if err := x.push(results, value); err != nil {
				return nil, err
			}
		}
	}
	return results, nil
}

// functionSift keeps the members of an object that satisfy a predicate.
func functionSift(ctx *callContext, args []any) (any, error) {
	result := NewObject()
	obj, ok := argAt(args, 0).(*Object)
	if ok {
		fn := argAt(args, 1)
		for _, key := range obj.Keys() {
			entry, _ := obj.Get(key)
			res, err := callFunction(ctx, fn, hofFuncArgs(fn, entry, key, obj))
			if err != nil {
				return nil, err
			}
			truthy, err := functionBoolean(res)
			if err != nil {
				return nil, err
			}
			if truthy == true {
				result.Set(key, entry)
			}
		}
	}
	// empty objects should be changed to undefined
	if result.Len() == 0 {
		return nil, nil
	}
	return result, nil
}

// base64Alphabet is the standard base 64 alphabet.
const base64Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

// functionBase64Encode encodes a string, one byte per code unit, in base 64.
func functionBase64Encode(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	units := toUTF16(str)
	bytes := make([]byte, len(units))
	for i, unit := range units {
		bytes[i] = byte(unit)
	}
	var sb strings.Builder
	for i := 0; i < len(bytes); i += 3 {
		var chunk [3]byte
		n := copy(chunk[:], bytes[i:])
		sb.WriteByte(base64Alphabet[chunk[0]>>2])
		sb.WriteByte(base64Alphabet[(chunk[0]&0x03)<<4|chunk[1]>>4])
		if n > 1 {
			sb.WriteByte(base64Alphabet[(chunk[1]&0x0f)<<2|chunk[2]>>6])
		} else {
			sb.WriteByte('=')
		}
		if n > 2 {
			sb.WriteByte(base64Alphabet[chunk[2]&0x3f])
		} else {
			sb.WriteByte('=')
		}
	}
	return sb.String(), nil
}

// functionBase64Decode decodes base 64 text, ignoring any character that is
// not part of the alphabet, and returns one code unit per byte.
func functionBase64Decode(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	value := func(c byte) int {
		switch {
		case c >= 'A' && c <= 'Z':
			return int(c - 'A')
		case c >= 'a' && c <= 'z':
			return int(c-'a') + 26
		case c >= '0' && c <= '9':
			return int(c-'0') + 52
		case c == '+' || c == '-':
			return 62
		case c == '/' || c == '_':
			return 63
		}
		return -1
	}
	var digits []int
	for i := 0; i < len(str); i++ {
		if v := value(str[i]); v >= 0 {
			digits = append(digits, v)
		}
	}
	var units []uint16
	for i := 0; i+1 < len(digits); i += 4 {
		units = append(units, uint16(digits[i]<<2|digits[i+1]>>4))
		if i+2 < len(digits) {
			units = append(units, uint16((digits[i+1]&0x0f)<<4|digits[i+2]>>2))
		}
		if i+3 < len(digits) {
			units = append(units, uint16((digits[i+2]&0x03)<<6|digits[i+3]))
		}
	}
	return fromUTF16(units), nil
}

// unreservedComponent holds the characters that encodeURIComponent leaves
// alone; unreservedURI adds the characters that encodeURI also leaves.
const (
	unreservedComponent = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.!~*'()"
	uriReserved         = ";/?:@&=+$,#"
)

func encodeURI(str string, unreserved string, functionName string) (any, error) {
	units := toUTF16(str)
	var sb strings.Builder
	for i := 0; i < len(units); i++ {
		unit := units[i]
		if unit < 0x80 && strings.IndexByte(unreserved, byte(unit)) != -1 {
			sb.WriteByte(byte(unit))
			continue
		}
		cp := rune(unit)
		switch {
		case unit >= 0xd800 && unit <= 0xdbff:
			if i+1 >= len(units) || units[i+1] < 0xdc00 || units[i+1] > 0xdfff {
				return nil, newError("D3140").withValue(str).withFunctionName(functionName)
			}
			cp = 0x10000 + (rune(unit)-0xd800)<<10 + (rune(units[i+1]) - 0xdc00)
			i++
		case unit >= 0xdc00 && unit <= 0xdfff:
			return nil, newError("D3140").withValue(str).withFunctionName(functionName)
		}
		for _, b := range []byte(string(cp)) {
			fmt.Fprintf(&sb, "%%%02X", b)
		}
	}
	return sb.String(), nil
}

func functionEncodeURLComponent(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	return encodeURI(str, unreservedComponent, "encodeUrlComponent")
}

func functionEncodeURL(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	return encodeURI(str, unreservedComponent+uriReserved, "encodeUrl")
}

// decodeURI decodes the percent escapes of a URI. The escapes of the
// reserved characters are left alone when preserveReserved is set, which is
// what decodeURI does and decodeURIComponent does not.
func decodeURI(str string, preserveReserved bool, functionName string) (any, error) {
	malformed := func() error {
		return newError("D3140").withValue(str).withFunctionName(functionName)
	}
	var sb strings.Builder
	for i := 0; i < len(str); {
		if str[i] != '%' {
			sb.WriteByte(str[i])
			i++
			continue
		}
		start := i
		var bytes []byte
		for i < len(str) && str[i] == '%' {
			if i+2 >= len(str) {
				return nil, malformed()
			}
			value, err := strconv.ParseUint(str[i+1:i+3], 16, 8)
			if err != nil {
				return nil, malformed()
			}
			bytes = append(bytes, byte(value))
			i += 3
		}
		decoded, err := decodeUTF8Bytes(bytes)
		if err != nil {
			return nil, malformed()
		}
		if preserveReserved && len(decoded) == 1 && decoded[0] < 0x80 &&
			strings.IndexByte(uriReserved, byte(decoded[0])) != -1 {
			sb.WriteString(str[start:i])
			continue
		}
		sb.WriteString(fromUTF16(decoded))
	}
	return sb.String(), nil
}

// decodeUTF8Bytes decodes a run of bytes as UTF-8, returning the code units.
func decodeUTF8Bytes(bytes []byte) ([]uint16, error) {
	var units []uint16
	for i := 0; i < len(bytes); {
		b := bytes[i]
		var cp rune
		var size int
		switch {
		case b < 0x80:
			cp, size = rune(b), 1
		case b&0xe0 == 0xc0:
			cp, size = rune(b&0x1f), 2
		case b&0xf0 == 0xe0:
			cp, size = rune(b&0x0f), 3
		case b&0xf8 == 0xf0:
			cp, size = rune(b&0x07), 4
		default:
			return nil, errMalformedURI
		}
		if i+size > len(bytes) {
			return nil, errMalformedURI
		}
		for j := 1; j < size; j++ {
			next := bytes[i+j]
			if next&0xc0 != 0x80 {
				return nil, errMalformedURI
			}
			cp = cp<<6 | rune(next&0x3f)
		}
		if cp > 0x10ffff || (cp >= 0xd800 && cp <= 0xdfff) {
			return nil, errMalformedURI
		}
		if cp > 0xffff {
			cp -= 0x10000
			units = append(units, uint16(0xd800+(cp>>10)), uint16(0xdc00+(cp&0x3ff)))
		} else {
			units = append(units, uint16(cp))
		}
		i += size
	}
	return units, nil
}

var errMalformedURI = newError("D3140")

func functionDecodeURLComponent(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	return decodeURI(str, false, "decodeUrlComponent")
}

func functionDecodeURL(args []any) (any, error) {
	str, ok := argString(args, 0)
	if !ok {
		return nil, nil
	}
	return decodeURI(str, true, "decodeUrl")
}

// functionFormatBase converts a number to a string in the given base.
func functionFormatBase(args []any) (any, error) {
	value, ok := argNumber(args, 0)
	if !ok {
		return nil, nil
	}
	value = roundHalfEven(value, 0)
	radix := 10.0
	if given, ok := argNumber(args, 1); ok {
		radix = roundHalfEven(given, 0)
	}
	if radix < 2 || radix > 36 {
		return nil, newError("D3100").withValue(radix)
	}
	return numberToStringRadix(value, int(radix)), nil
}

// numberToStringRadix renders an integral number in the given base, as
// Number.prototype.toString does.
func numberToStringRadix(value float64, radix int) string {
	if math.IsNaN(value) {
		return "NaN"
	}
	if math.IsInf(value, 0) {
		if value > 0 {
			return "Infinity"
		}
		return "-Infinity"
	}
	sign := ""
	if value < 0 {
		sign = "-"
		value = -value
	}
	if value <= float64(math.MaxInt64) {
		return sign + strconv.FormatInt(int64(value), radix)
	}
	integer, _ := big.NewFloat(value).Int(nil)
	return sign + integer.Text(radix)
}

// functionClone returns a deep copy of a value, by way of its JSON form.
func functionClone(args []any) (any, error) {
	arg := argAt(args, 0)
	// undefined inputs always return undefined
	if arg == nil {
		return nil, nil
	}
	text, err := functionString(arg, false)
	if err != nil {
		return nil, err
	}
	str, ok := text.(string)
	if !ok {
		return nil, nil
	}
	return jsonParse(str)
}

// functionEval parses and evaluates the supplied expression.
func functionEval(ctx *callContext, args []any) (any, error) {
	expr, ok := argString(args, 0)
	// undefined inputs always return undefined
	if !ok {
		return nil, nil
	}
	input := ctx.input
	if focus := argAt(args, 1); focus != nil {
		input = focus
		// if the input is a JSON array, then wrap it in a singleton sequence
		// so it gets treated as a single input
		if arr, ok := input.(*Array); ok && !arr.sequence {
			wrapper := ctx.exec.createSequence(input)
			wrapper.outerWrapper = true
			input = wrapper
		}
	}
	ast, err := parse(expr, false, ctx.exec.engine)
	if err != nil {
		// error parsing the expression passed to $eval
		message := err.Error()
		if parseErr := asError(err); parseErr != nil {
			populateMessage(parseErr)
			message = parseErr.Message
		}
		return nil, newError("D3120").withValue(message)
	}
	result, err := ctx.exec.evaluate(ast, input, ctx.env)
	if err != nil {
		// error evaluating the expression passed to $eval
		message := err.Error()
		if evalErr := asError(err); evalErr != nil {
			populateMessage(evalErr)
			message = evalErr.Message
		}
		return nil, newError("D3121").withValue(message)
	}
	return result, nil
}
