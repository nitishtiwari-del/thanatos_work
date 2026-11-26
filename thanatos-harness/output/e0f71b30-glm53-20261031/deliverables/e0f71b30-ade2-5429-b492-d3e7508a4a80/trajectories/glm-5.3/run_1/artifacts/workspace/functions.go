/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import (
	"errors"
	"fmt"
	"math"
	mathRand "math/rand"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// evaluateMatcher evaluates a matcher function against a string: a function that
// returns the details of a match, and a function that returns the next one.
func evaluateMatcher(focus *Focus, matcher Value, str Value) (Value, error) {
	fn, ok := matcher.(*Function)
	if !ok {
		return nil, newError("T1010")
	}
	result, err := focus.invoke(fn, []Value{str})
	if err != nil {
		return nil, err
	}
	if !isValidMatcherResult(result) {
		// the matcher function didn't return the correct structure
		return nil, newError("T1010")
	}
	return result, nil
}

// isValidMatcherResult reports whether a matcher returned the structure that the
// string functions expect.
func isValidMatcherResult(result Value) bool {
	// the original implementation checks the structure only when the result is
	// truthy, so an undefined or null result passes
	if isFalsy(result) {
		return true
	}
	obj, ok := result.(*Object)
	if !ok {
		return false
	}
	if v, ok := obj.Get("start"); ok {
		if _, ok := v.(float64); ok {
			return true
		}
	}
	if v, ok := obj.Get("end"); ok {
		if _, ok := v.(float64); ok {
			return true
		}
	}
	if v, ok := obj.Get("groups"); ok {
		if _, ok := v.(*Array); ok {
			return true
		}
	}
	if v, ok := obj.Get("next"); ok {
		if isFunction(v) {
			return true
		}
	}
	return false
}

// sum implements the $sum function.
func sum(focus *Focus, args []Value) (Value, error) {
	if len(args) == 0 {
		return Undefined{}, nil
	}
	arr, _ := args[0].(*Array)
	if arr == nil {
		return Undefined{}, nil
	}
	total := 0.0
	for _, num := range arr.Items {
		total += num.(float64)
	}
	return total, nil
}

// count implements the $count function.
func count(focus *Focus, args []Value) (Value, error) {
	if len(args) == 0 {
		return float64(0), nil
	}
	arr, _ := args[0].(*Array)
	if arr == nil {
		return float64(0), nil
	}
	return float64(arr.Len()), nil
}

// max implements the $max function.
func max(focus *Focus, args []Value) (Value, error) {
	arr, ok := arrayArg(args)
	if !ok || arr.Len() == 0 {
		return Undefined{}, nil
	}
	m := arr.Items[0].(float64)
	for _, item := range arr.Items[1:] {
		if item.(float64) > m {
			m = item.(float64)
		}
	}
	return m, nil
}

// min implements the $min function.
func min(focus *Focus, args []Value) (Value, error) {
	arr, ok := arrayArg(args)
	if !ok || arr.Len() == 0 {
		return Undefined{}, nil
	}
	m := arr.Items[0].(float64)
	for _, item := range arr.Items[1:] {
		if item.(float64) < m {
			m = item.(float64)
		}
	}
	return m, nil
}

// average implements the $average function.
func average(focus *Focus, args []Value) (Value, error) {
	arr, ok := arrayArg(args)
	if !ok || arr.Len() == 0 {
		return Undefined{}, nil
	}
	total := 0.0
	for _, num := range arr.Items {
		total += num.(float64)
	}
	return total / float64(arr.Len()), nil
}

// arrayArg returns the array that a function's first argument holds.
func arrayArg(args []Value) (*Array, bool) {
	if len(args) == 0 {
		return nil, false
	}
	arr, ok := args[0].(*Array)
	return arr, ok
}

// stringImpl implements the $string function.
func stringImpl(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	if isUndefined(arg) {
		return Undefined{}, nil
	}
	prettify := false
	if len(args) > 1 {
		prettify = !isFalsy(args[1])
	}
	s, err := stringifyValue(arg, prettify)
	if err != nil {
		return nil, err
	}
	if isUndefined(arg) {
		return Undefined{}, nil
	}
	return s, nil
}

// substring implements the $substring function.
func substring(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	strArray := stringToArray(str.(string))
	strLength := float64(len(strArray))
	start := jsToNumber(argAt(args, 1))
	if strLength+start < 0 {
		start = 0
	}
	if len(args) > 2 && !isUndefined(args[2]) {
		length := jsToNumber(args[2])
		if length <= 0 {
			return "", nil
		}
		var end float64
		if start >= 0 {
			end = start + length
		} else {
			end = strLength + start + length
		}
		return strings.Join(jsSliceFloat(strArray, start, end), ""), nil
	}
	return strings.Join(jsSliceFloat(strArray, start, strLength), ""), nil

}

// jsSlice returns the items of an array between two positions, as the host
// runtime's Array.prototype.slice does: a negative position counts from the end,
// and positions outside the array are clamped to it.
// jsToNumber converts a value to a number the way the host runtime's ToNumber
// does, which is what the original's functions rely on where they use an
// argument as a number. The undefined value becomes NaN.
func jsToNumber(v Value) float64 {
	switch t := v.(type) {
	case nil:
		return 0
	case Undefined:
		return math.NaN()
	case bool:
		if t {
			return 1
		}
		return 0
	case float64:
		return t
	case string:
		return jsParseNumber(t)
	case *Array:
		if len(t.Items) == 0 {
			return 0
		}
		if len(t.Items) == 1 {
			return jsToNumber(t.Items[0])
		}
		return math.NaN()
	}
	return math.NaN()
}

// jsSliceFloat slices the way the host runtime's Array.prototype.slice does
// with arguments that follow the runtime's coercion: NaN counts as zero.
func jsSliceFloat(arr []string, start, end float64) []string {
	length := float64(len(arr))
	normalize := func(index float64) float64 {
		if math.IsNaN(index) {
			return 0
		}
		if index < 0 {
			index += length
			if index < 0 {
				return 0
			}
			return index
		}
		if index > length {
			return length
		}
		return index
	}
	return jsSlice(arr, int(normalize(start)), int(normalize(end)))
}

func jsSlice(arr []string, start, end int) []string {
	length := len(arr)
	normalize := func(index int) int {
		if index < 0 {
			index += length
			if index < 0 {
				return 0
			}
			return index
		}
		if index > length {
			return length
		}
		return index
	}
	start = normalize(start)
	end = normalize(end)
	if end < start {
		end = start
	}
	return arr[start:end]
}

// substringBefore implements the $substringBefore function.
func substringBefore(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	chars := jsToString(argAt(args, 1))
	if pos := strings.Index(str.(string), chars); pos > -1 {
		return str.(string)[:pos], nil
	}
	return str, nil

}

// substringAfter implements the $substringAfter function.
func substringAfter(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	chars := jsToString(argAt(args, 1))
	if pos := strings.Index(str.(string), chars); pos > -1 {
		return str.(string)[pos+len(chars):], nil
	}
	return str, nil

}

// lowercase implements the $lowercase function.
func lowercase(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	return strings.ToLower(str.(string)), nil
}

// uppercase implements the $uppercase function.
func uppercase(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	return strings.ToUpper(str.(string)), nil
}

// length implements the $length function.
func length(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	return float64(len(stringToArray(str.(string)))), nil
}

// trimWhitespace matches the whitespace that the $trim function normalises.
var trimWhitespace = regexp.MustCompile(`[ \t\n\r]+`)

// trim implements the $trim function.
func trim(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	// normalise whitespace
	result := trimWhitespace.ReplaceAllString(str.(string), " ")
	if strings.HasPrefix(result, " ") {
		// strip leading space
		result = result[1:]
	}
	if strings.HasSuffix(result, " ") {
		// strip trailing space
		result = result[:len(result)-1]
	}
	return result, nil
}

// pad implements the $pad function.
func pad(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	s := str.(string)
	width := jsToNumber(argAt(args, 1))
	char := " "
	if len(args) > 2 && !isUndefined(args[2]) {
		char = jsToString(args[2])
	}
	if len(char) == 0 {
		char = " "
	}
	var result string
	padLength := math.Trunc(width)
	if padLength < 0 {
		padLength = -padLength
	}
	padLength -= float64(len(stringToArray(s)))
	if padLength > 0 {
		// limit the length of the padding to ten million characters
		if padLength > 1e7 {
			err := newError("D2016")
			err.set("value", padLength)
			return nil, err
		}
		padding := strings.Repeat(char, int(padLength))
		if len(char) > 1 {
			padding = strings.Join(jsSlice(stringToArray(padding), 0, int(padLength)), "")
		}
		if width > 0 {
			result = s + padding
		} else {
			result = padding + s
		}
	} else {
		result = s
	}
	return result, nil

}

// contains implements the $contains function.
func contains(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	token := argAt(args, 1)
	if isUndefined(token) {
		return Undefined{}, nil
	}
	if isString(token) {
		return strings.Contains(str.(string), token.(string)), nil
	}
	matches, err := evaluateMatcher(focus, token, str)
	if err != nil {
		return nil, err
	}
	return !isUndefined(matches), nil
}

// match implements the $match function.
func match(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	regex := argAt(args, 1)
	limit := Value(Undefined{})
	if len(args) > 2 {
		limit = args[2]
	}
	// limit, if specified, must be a non-negative number
	if n, ok := limit.(float64); ok && n < 0 {
		err := newError("D3040")
		err.set("value", limit)
		err.setIndex(3)
		return nil, err
	}
	result := focus.createSequence()
	if !isUndefined(limit) && limit.(float64) == 0 {
		return result, nil
	}
	count := 0
	matches, err := evaluateMatcher(focus, regex, str)
	if err != nil {
		return nil, err
	}
	for !isUndefined(matches) && (isUndefined(limit) || float64(count) < limit.(float64)) {
		entry := NewObject()
		if obj, ok := matches.(*Object); ok {
			if v, ok := obj.Get("match"); ok {
				entry.Set("match", v)
			}
			if v, ok := obj.Get("start"); ok {
				entry.Set("index", v)
			}
			if v, ok := obj.Get("groups"); ok {
				entry.Set("groups", v)
			}
		}
		if err := result.push(entry); err != nil {
			return nil, err
		}
		next, _ := matches.(*Object).Get("next")
		matches, err = evaluateMatcher(focus, next, str)
		if err != nil {
			return nil, err
		}
		count++
	}
	return result, nil
}

// replace implements the $replace function.
func replace(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	pattern := argAt(args, 1)
	if isUndefined(pattern) {
		return Undefined{}, nil
	}
	replacement := argAt(args, 2)
	limit := Value(Undefined{})
	if len(args) > 3 {
		limit = args[3]
	}
	// pattern cannot be an empty string
	if pattern == "" {
		err := newError("D3010")
		err.set("value", pattern)
		err.setIndex(2)
		return nil, err
	}
	// limit, if specified, must be a non-negative number
	if n, ok := limit.(float64); ok && n < 0 {
		err := newError("D3011")
		err.set("value", limit)
		err.setIndex(4)
		return nil, err
	}
	strText := str.(string)
	atLimit := func(count int) bool {
		return !isUndefined(limit) && float64(count) >= limit.(float64)
	}

	// replacerForRegex returns the function that replaces each match with the
	// replacement text, substituting the captured groups.
	replacerForRegex := func() func(matches Value) (Value, error) {
		return func(regexMatch Value) (Value, error) {
			if !isString(replacement) {
				fn, ok := replacement.(*Function)
				if !ok {
					return Undefined{}, nil
				}
				return focus.invoke(fn, []Value{regexMatch})
			}
			replacementText := replacement.(string)
			var substitute strings.Builder
			matchObj, _ := regexMatch.(*Object)
			matchText := ""
			groups := &Array{}
			if matchObj != nil {
				if v, ok := matchObj.Get("match"); ok {
					matchText, _ = v.(string)
				}
				if v, ok := matchObj.Get("groups"); ok {
					groups, _ = v.(*Array)
				}
			}
			// scan forward, copying the replacement text into the substitute
			// string and replacing any occurrence of $n with the text matched
			// by the capture group n
			position := 0
			index := indexOfByte(replacementText, '$', position)
			for index != -1 && position < len(replacementText) {
				substitute.WriteString(replacementText[position:index])
				position = index + 1
				dollarVal := charAt(replacementText, position)
				switch {
				case dollarVal == "$":
					// literal $
					substitute.WriteString("$")
					position++
				case dollarVal == "0":
					substitute.WriteString(matchText)
					position++
				default:
					// the maximum number of digits to parse following the $
					maxDigits := 1
					if groups.Len() > 0 {
						maxDigits = int(math.Floor(math.Log10(float64(groups.Len())))) + 1
					}
					digits := takeDigits(replacementText, position, maxDigits)
					groupIndex, ok := atoi(digits)
					if maxDigits > 1 && ok && groupIndex > groups.Len() {
						digits = takeDigits(replacementText, position, maxDigits-1)
						groupIndex, _ = atoi(digits)
					}
					if ok {
						if groups.Len() > 0 {
							submatch := argAt(groups.Items, groupIndex-1)
							if !isUndefined(submatch) {
								if s, ok := submatch.(string); ok {
									substitute.WriteString(s)
								}
							}
						}
						position += len(strconv.Itoa(groupIndex))
					} else {
						// not a capture group, treat the $ as literal
						substitute.WriteString("$")
					}
				}
				index = indexOfByte(replacementText, '$', position)
			}
			substitute.WriteString(replacementText[position:])
			return substitute.String(), nil
		}
	}

	var result strings.Builder
	position := 0

	if isUndefined(limit) || limit.(float64) > 0 {
		count := 0
		if patternText, ok := pattern.(string); ok {
			index := indexOfFrom(strText, patternText, position)
			for index != -1 && !atLimit(count) {
				result.WriteString(strText[position:index])
				if s, ok := replacement.(string); ok {
					result.WriteString(s)
				} else {
					result.WriteString(jsToString(replacement))
				}
				position = index + len(patternText)
				count++
				index = indexOfFrom(strText, patternText, position)
			}
			result.WriteString(strText[position:])
		} else {
			replacer := replacerForRegex()
			matches, err := evaluateMatcher(focus, pattern, str)
			if err != nil {
				return nil, err
			}
			if isUndefined(matches) {
				return strText, nil
			}
			for !isUndefined(matches) && !atLimit(count) {
				matchObj, _ := matches.(*Object)
				start := 0
				if matchObj != nil {
					if v, ok := matchObj.Get("start"); ok {
						start = int(v.(float64))
					}
				}
				result.WriteString(strText[position:start])
				replacedWith, err := replacer(matches)
				if err != nil {
					return nil, err
				}
				// check replacedWith is a string
				if isString(replacedWith) {
					result.WriteString(replacedWith.(string))
				} else {
					// not a string - throw error
					err := newError("D3012")
					err.set("value", replacedWith)
					return nil, err
				}
				matchText := ""
				if matchObj != nil {
					if v, ok := matchObj.Get("match"); ok {
						matchText, _ = v.(string)
					}
				}
				position = start + len(matchText)
				count++
				next, _ := matchObj.Get("next")
				matches, err = evaluateMatcher(focus, next, str)
				if err != nil {
					return nil, err
				}
			}
			result.WriteString(strText[position:])
		}
	} else {
		result.WriteString(strText)
	}

	return result.String(), nil
}

// indexOfByte returns the index of a byte at or after a position.
func indexOfByte(s string, c byte, from int) int {
	if from >= len(s) {
		return -1
	}
	index := strings.IndexByte(s[from:], c)
	if index == -1 {
		return -1
	}
	return index + from
}

// jsSubstring returns the part of a string between two byte positions, as the
// host runtime's substring does: positions are clamped to the string, and a
// start greater than the end gives the empty string.
func jsSubstring(s string, start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > len(s) {
		end = len(s)
	}
	if start > end {
		return ""
	}
	return s[start:end]
}

// charAt returns the character at a position, or the empty string past the end.
func charAt(s string, pos int) string {
	if pos < 0 || pos >= len(s) {
		return ""
	}
	b := s[pos]
	if b < utf8.RuneSelf {
		return string(b)
	}
	if b&0xC0 == 0x80 {
		// the position is part way through a multi byte character
		return ""
	}
	r, _ := utf8.DecodeRuneInString(s[pos:])
	return string(r)
}

// takeDigits returns up to n characters from a position.
func takeDigits(s string, pos, n int) string {
	end := pos + n
	if end > len(s) {
		end = len(s)
	}
	if pos > len(s) {
		pos = len(s)
	}
	return s[pos:end]
}

// indexOfFrom returns the index of a substring at or after a position.
func indexOfFrom(s, sub string, from int) int {
	if from >= len(s) {
		return -1
	}
	index := strings.Index(s[from:], sub)
	if index == -1 {
		return -1
	}
	return index + from
}

// atoi parses a decimal integer the way the host runtime's parseInt does: it
// takes the digits at the start of the string and ignores whatever follows
// them, and reports whether it found any digits at all.
func atoi(s string) (int, bool) {
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, false
	}
	n, err := strconv.Atoi(s[:end])
	if err != nil {
		return 0, false
	}
	return n, true
}

// split implements the $split function.
func split(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	separator := argAt(args, 1)
	if isUndefined(separator) {
		return Undefined{}, nil
	}
	limit := Value(Undefined{})
	if len(args) > 2 {
		limit = args[2]
	}
	// limit, if specified, must be a non-negative number
	if n, ok := limit.(float64); ok && n < 0 {
		err := newError("D3020")
		err.set("value", limit)
		err.setIndex(3)
		return nil, err
	}
	strText := str.(string)
	result := &Array{}
	if !isUndefined(limit) && limit.(float64) == 0 {
		return result, nil
	}
	if isString(separator) {
		sep := separator.(string)
		parts := strings.Split(strText, sep)
		if !isUndefined(limit) && len(parts) > int(limit.(float64)) {
			parts = parts[:int(limit.(float64))]
		}
		result.Items = append(result.Items, toValues(parts)...)
		return result, nil
	}
	count := 0
	matches, err := evaluateMatcher(focus, separator, str)
	if err != nil {
		return nil, err
	}
	if isUndefined(matches) {
		result.Items = append(result.Items, strText)
		return result, nil
	}
	start := 0
	for !isUndefined(matches) && (isUndefined(limit) || float64(count) < limit.(float64)) {
		matchObj, _ := matches.(*Object)
		startPos, end := 0, 0
		if matchObj != nil {
			if v, ok := matchObj.Get("start"); ok {
				startPos = int(v.(float64))
			}
			if v, ok := matchObj.Get("end"); ok {
				end = int(v.(float64))
			}
		}
		if startPos > len(strText) {
			startPos = len(strText)
		}
		if end > len(strText) {
			end = len(strText)
		}
		result.Items = append(result.Items, strText[start:minInt(startPos, len(strText))])
		start = end
		next, _ := matchObj.Get("next")
		matches, err = evaluateMatcher(focus, next, str)
		if err != nil {
			return nil, err
		}
		count++
	}
	if isUndefined(limit) || float64(count) < limit.(float64) {
		result.Items = append(result.Items, strText[minInt(start, len(strText)):])
	}
	return result, nil
}

// minInt returns the smaller of two integers.
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// toValues converts a slice of strings to values.
func toValues(parts []string) []Value {
	values := make([]Value, len(parts))
	for i, p := range parts {
		values[i] = p
	}
	return values
}

// join implements the $join function.
func join(focus *Focus, args []Value) (Value, error) {
	strs := argAt(args, 0)
	if isUndefined(strs) {
		return Undefined{}, nil
	}
	separator := ""
	if len(args) > 1 && !isUndefined(args[1]) {
		separator = args[1].(string)
	}
	arr, _ := strs.(*Array)
	parts := make([]string, arr.Len())
	for i, item := range arr.Items {
		parts[i] = item.(string)
	}
	return strings.Join(parts, separator), nil
}

// formatNumber implements the $formatNumber function, following the XPath 3.1
// fn:format-number specification.
func formatNumber(focus *Focus, args []Value) (Value, error) {
	value := argAt(args, 0)
	if isUndefined(value) {
		return Undefined{}, nil
	}
	picture := argAt(args, 1)
	defaults := map[string]string{
		"decimal-separator":  ".",
		"grouping-separator": ",",
		"exponent-separator": "e",
		"infinity":           "Infinity",
		"minus-sign":         "-",
		"NaN":                "NaN",
		"percent":            "%",
		"per-mille":          "‰",
		"zero-digit":         "0",
		"digit":              "#",
		"pattern-separator":  ";",
	}
	properties := defaults
	if len(args) > 2 && !isUndefined(args[2]) {
		properties = map[string]string{}
		for k, v := range defaults {
			properties[k] = v
		}
		if options, ok := args[2].(*Object); ok {
			for _, key := range options.Keys() {
				if v, ok := options.Get(key); ok {
					properties[key] = jsToString(v)
				}
			}
		}
	}

	decimalDigitFamily := make([]string, 0, 10)
	zeroCharCode := []rune(properties["zero-digit"])[0]
	for ii := zeroCharCode; ii < zeroCharCode+10; ii++ {
		decimalDigitFamily = append(decimalDigitFamily, string(ii))
	}
	isDigit := func(s string) bool {
		for _, d := range decimalDigitFamily {
			if d == s {
				return true
			}
		}
		return false
	}
	activeChars := append(append([]string{}, decimalDigitFamily...),
		properties["decimal-separator"], properties["exponent-separator"],
		properties["grouping-separator"], properties["digit"], properties["pattern-separator"])
	isActiveChar := func(s string) bool {
		for _, c := range activeChars {
			if c == s {
				return true
			}
		}
		return false
	}

	subPictures := strings.Split(picture.(string), properties["pattern-separator"])
	if len(subPictures) > 2 {
		return nil, newError("D3080")
	}

	// splitParts splits a sub-picture into its parts
	splitParts := func(subpicture string) map[string]string {
		// the prefix is everything before the first active character, and the
		// suffix everything after the last one
		prefix, suffix := "", ""
		for ii, ch := range subpicture {
			s := string(ch)
			if isActiveChar(s) && s != properties["exponent-separator"] {
				prefix = subpicture[:ii]
				break
			}
		}
		for ii := len(subpicture) - 1; ii >= 0; ii-- {
			s := stringAt(subpicture, ii)
			if isActiveChar(s) && s != properties["exponent-separator"] {
				suffix = subpicture[ii+len(s):]
				break
			}
		}
		activePart := jsSubstring(subpicture, len(prefix), len(subpicture)-len(suffix))
		mantissaPart, exponentPart := activePart, ""
		if pos := strings.Index(subpicture[len(prefix):], properties["exponent-separator"]); pos != -1 {
			exponentPosition := pos + len(prefix)
			if exponentPosition <= len(subpicture)-len(suffix) {
				mantissaPart = jsSubstring(activePart, 0, exponentPosition-len(prefix))
				exponentPart = jsSubstring(activePart, exponentPosition-len(prefix)+1, len(activePart))
			}
		}
		integerPart, fractionalPart := mantissaPart, suffix
		if pos := strings.Index(mantissaPart, properties["decimal-separator"]); pos != -1 {
			integerPart = jsSubstring(mantissaPart, 0, pos)
			fractionalPart = jsSubstring(mantissaPart, pos+1, len(mantissaPart))
		}
		return map[string]string{
			"prefix":         prefix,
			"suffix":         suffix,
			"activePart":     activePart,
			"mantissaPart":   mantissaPart,
			"exponentPart":   exponentPart,
			"integerPart":    integerPart,
			"fractionalPart": fractionalPart,
			"subpicture":     subpicture,
		}
	}

	// validate the picture string, F&O 4.7.3
	validate := func(parts map[string]string) error {
		subpicture := parts["subpicture"]
		var code string
		decimalPos := strings.Index(subpicture, properties["decimal-separator"])
		if decimalPos != strings.LastIndex(subpicture, properties["decimal-separator"]) {
			code = "D3081"
		}
		if strings.Count(subpicture, properties["percent"]) > 1 {
			code = "D3082"
		}
		if strings.Count(subpicture, properties["per-mille"]) > 1 {
			code = "D3083"
		}
		if strings.Index(subpicture, properties["percent"]) != -1 && strings.Index(subpicture, properties["per-mille"]) != -1 {
			code = "D3084"
		}
		valid := false
		for _, ch := range stringToArray(parts["mantissaPart"]) {
			if isDigit(ch) || ch == properties["digit"] {
				valid = true
				break
			}
		}
		if !valid {
			code = "D3085"
		}
		var charTypes strings.Builder
		for _, ch := range stringToArray(parts["activePart"]) {
			if isActiveChar(ch) {
				charTypes.WriteString("a")
			} else {
				charTypes.WriteString("p")
			}
		}
		if strings.Contains(charTypes.String(), "p") {
			code = "D3086"
		}
		if decimalPos != -1 {
			if stringAt(subpicture, decimalPos-1) == properties["grouping-separator"] ||
				stringAt(subpicture, decimalPos+1) == properties["grouping-separator"] {
				code = "D3087"
			}
		} else if stringAt(parts["integerPart"], len(parts["integerPart"])-1) == properties["grouping-separator"] {
			code = "D3088"
		}
		if strings.Contains(subpicture, properties["grouping-separator"]+properties["grouping-separator"]) {
			code = "D3089"
		}
		optionalDigitPos := strings.Index(parts["integerPart"], properties["digit"])
		if optionalDigitPos != -1 {
			before := parts["integerPart"][:optionalDigitPos]
			if countChars(before, isDigit) > 0 {
				code = "D3090"
			}
		}
		optionalDigitPos = strings.LastIndex(parts["fractionalPart"], properties["digit"])
		if optionalDigitPos != -1 {
			after := parts["fractionalPart"][optionalDigitPos:]
			if countChars(after, isDigit) > 0 {
				code = "D3091"
			}
		}
		exponentExists := parts["exponentPart"] != ""
		if exponentExists && len(stringToArray(parts["exponentPart"])) > 0 &&
			(strings.Contains(subpicture, properties["percent"]) || strings.Contains(subpicture, properties["per-mille"])) {
			code = "D3092"
		}
		if exponentExists && (len(stringToArray(parts["exponentPart"])) == 0 || countChars(parts["exponentPart"], isDigit) != len(stringToArray(parts["exponentPart"]))) {
			code = "D3093"
		}
		if code != "" {
			return newError(code)
		}
		return nil
	}

	// analyse the picture string, F&O 4.7.4
	analyse := func(parts map[string]string) map[string]any {
		getGroupingPositions := func(part string, toLeft bool) []int {
			var positions []int
			groupingPosition := strings.Index(part, properties["grouping-separator"])
			for groupingPosition != -1 {
				scope := part
				if toLeft {
					scope = part[:groupingPosition]
				} else {
					scope = part[groupingPosition:]
				}
				charsToTheRight := 0
				for _, ch := range scope {
					s := string(ch)
					if isDigit(s) || s == properties["digit"] {
						charsToTheRight++
					}
				}
				positions = append(positions, charsToTheRight)
				next := strings.Index(part[groupingPosition+1:], properties["grouping-separator"])
				if next == -1 {
					break
				}
				groupingPosition = groupingPosition + 1 + next
			}
			return positions
		}
		gcd := func(a, b int) int {
			if b == 0 {
				return a
			}
			return gcd(b, a%b)
		}
		regular := func(indexes []int) int {
			// are the grouping positions regular? i.e. same interval between
			// each of them
			if len(indexes) == 0 {
				return 0
			}
			factor := indexes[0]
			for _, i := range indexes[1:] {
				factor = gcd(factor, i)
			}
			for index := 1; index <= len(indexes); index++ {
				if !containsInt(indexes, index*factor) {
					return 0
				}
			}
			return factor
		}
		integerPartGroupingPositions := getGroupingPositions(parts["integerPart"], false)
		regularGrouping := regular(integerPartGroupingPositions)
		fractionalPartGroupingPositions := getGroupingPositions(parts["fractionalPart"], true)

		countMatching := func(s string, pred func(string) bool) int {
			return countChars(s, pred)
		}
		minimumIntegerPartSize := countMatching(parts["integerPart"], isDigit)
		scalingFactor := minimumIntegerPartSize
		minimumFactionalPartSize := countMatching(parts["fractionalPart"], isDigit)
		maximumFactionalPartSize := 0
		for _, ch := range stringToArray(parts["fractionalPart"]) {
			s := string(ch)
			if isDigit(s) || s == properties["digit"] {
				maximumFactionalPartSize++
			}
		}
		exponentPresent := parts["exponentPart"] != ""
		if minimumIntegerPartSize == 0 && maximumFactionalPartSize == 0 {
			if exponentPresent {
				minimumFactionalPartSize = 1
				maximumFactionalPartSize = 1
			} else {
				minimumIntegerPartSize = 1
			}
		}
		if exponentPresent && minimumIntegerPartSize == 0 && strings.Contains(parts["integerPart"], properties["digit"]) {
			minimumIntegerPartSize = 1
		}
		if minimumIntegerPartSize == 0 && minimumFactionalPartSize == 0 {
			minimumFactionalPartSize = 1
		}
		minimumExponentSize := 0
		if exponentPresent {
			minimumExponentSize = countMatching(parts["exponentPart"], isDigit)
		}
		return map[string]any{
			"integerPartGroupingPositions":    integerPartGroupingPositions,
			"regularGrouping":                 regularGrouping,
			"minimumIntegerPartSize":          minimumIntegerPartSize,
			"scalingFactor":                   scalingFactor,
			"prefix":                          parts["prefix"],
			"fractionalPartGroupingPositions": fractionalPartGroupingPositions,
			"minimumFactionalPartSize":        minimumFactionalPartSize,
			"maximumFactionalPartSize":        maximumFactionalPartSize,
			"minimumExponentSize":             minimumExponentSize,
			"suffix":                          parts["suffix"],
			"picture":                         parts["subpicture"],
		}
	}

	parts := make([]map[string]string, len(subPictures))
	for i, subPicture := range subPictures {
		parts[i] = splitParts(subPicture)
	}
	for _, p := range parts {
		if err := validate(p); err != nil {
			return nil, err
		}
	}
	variables := make([]map[string]any, len(parts))
	for i, p := range parts {
		variables[i] = analyse(p)
	}

	minusSign := properties["minus-sign"]
	zeroDigit := properties["zero-digit"]
	decimalSeparator := properties["decimal-separator"]
	groupingSeparator := properties["grouping-separator"]

	if len(variables) == 1 {
		variables = append(variables, clonePictureVars(variables[0]))
		variables[1]["prefix"] = minusSign + variables[1]["prefix"].(string)
	}

	// format the number
	var pic map[string]any
	if value.(float64) >= 0 {
		pic = variables[0]
	} else {
		pic = variables[1]
	}
	adjustedNumber := value.(float64)
	if strings.Contains(pic["picture"].(string), properties["percent"]) {
		adjustedNumber = adjustedNumber * 100
	} else if strings.Contains(pic["picture"].(string), properties["per-mille"]) {
		adjustedNumber = adjustedNumber * 1000
	}
	var mantissa, exponent float64
	hasExponent := false
	if pic["minimumExponentSize"].(int) == 0 {
		mantissa = adjustedNumber
	} else {
		maxMantissa := math.Pow(10, float64(pic["scalingFactor"].(int)))
		minMantissa := math.Pow(10, float64(pic["scalingFactor"].(int))-1)
		mantissa = adjustedNumber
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
		hasExponent = true
	}
	roundedNumber, err := roundValue(mantissa, pic["maximumFactionalPartSize"].(int))
	if err != nil {
		return nil, err
	}
	makeString := func(v float64, dp int) string {
		str := strconv.FormatFloat(math.Abs(v), 'f', dp, 64)
		if zeroDigit != "0" {
			var sb strings.Builder
			for _, digit := range stringToArray(str) {
				value, err := strconv.Atoi(digit)
				if err == nil && value >= 0 && value < 10 {
					sb.WriteString(decimalDigitFamily[value])
				} else {
					sb.WriteString(digit)
				}
			}
			str = sb.String()
		}
		return str
	}
	stringValue := makeString(roundedNumber, pic["maximumFactionalPartSize"].(int))
	// the original implementation works a character at a time, so that the
	// positions the picture gives are positions of characters, not bytes
	chars := stringToArray(stringValue)
	decimalPos := indexOfString(chars, ".")
	if decimalPos == -1 {
		chars = append(chars, decimalSeparator)
	} else {
		chars[decimalPos] = decimalSeparator
	}
	for len(chars) > 0 && chars[0] == zeroDigit {
		chars = chars[1:]
	}
	for len(chars) > 0 && chars[len(chars)-1] == zeroDigit {
		chars = chars[:len(chars)-1]
	}
	// bullets 8 & 9
	decimalPos = indexOfString(chars, decimalSeparator)
	padLeft := pic["minimumIntegerPartSize"].(int) - decimalPos
	padRight := pic["minimumFactionalPartSize"].(int) - (len(chars) - decimalPos - 1)
	if padLeft > 0 {
		pad := make([]string, padLeft)
		for i := range pad {
			pad[i] = zeroDigit
		}
		chars = append(pad, chars...)
	}
	if padRight > 0 {
		for i := 0; i < padRight; i++ {
			chars = append(chars, zeroDigit)
		}
	}
	// bullet 10
	decimalPos = indexOfString(chars, decimalSeparator)
	if pic["regularGrouping"].(int) > 0 {
		groupCount := (decimalPos - 1) / pic["regularGrouping"].(int)
		for group := 1; group <= groupCount; group++ {
			pos := decimalPos - group*pic["regularGrouping"].(int)
			chars = insertChar(chars, pos, groupingSeparator)
		}
	} else {
		for _, pos := range pic["integerPartGroupingPositions"].([]int) {
			p := decimalPos - pos
			if p > 0 && p < len(chars) {
				chars = insertChar(chars, p, groupingSeparator)
			}
			decimalPos++
		}
	}
	// bullet 11
	decimalPos = indexOfString(chars, decimalSeparator)
	for _, pos := range pic["fractionalPartGroupingPositions"].([]int) {
		p := pos + decimalPos + 1
		if p > 0 && p < len(chars) {
			chars = insertChar(chars, p, groupingSeparator)
		}
	}
	// bullet 12
	decimalPos = indexOfString(chars, decimalSeparator)
	if !strings.Contains(pic["picture"].(string), decimalSeparator) || decimalPos == len(chars)-1 {
		if len(chars) > 0 {
			chars = chars[:len(chars)-1]
		}
	}
	// bullet 13
	if hasExponent {
		stringExponent := stringToArray(makeString(exponent, 0))
		padLeft = pic["minimumExponentSize"].(int) - len(stringExponent)
		if padLeft > 0 {
			pad := make([]string, padLeft)
			for i := range pad {
				pad[i] = zeroDigit
			}
			stringExponent = append(pad, stringExponent...)
		}
		chars = append(chars, properties["exponent-separator"])
		if exponent < 0 {
			chars = append(chars, minusSign)
		}
		chars = append(chars, stringExponent...)
	}
	stringValue = strings.Join(chars, "")
	// bullet 14
	return pic["prefix"].(string) + stringValue + pic["suffix"].(string), nil
}

// clonePictureVars copies the analysis of a sub-picture.
func clonePictureVars(v map[string]any) map[string]any {
	c := map[string]any{}
	for k, val := range v {
		switch t := val.(type) {
		case []int:
			ints := make([]int, len(t))
			copy(ints, t)
			c[k] = ints
		default:
			c[k] = t
		}
	}
	return c
}

// stringAt returns the character that starts at a byte position, or "" if the
// position is past the end or part way through a character.
func stringAt(s string, pos int) string {
	if pos < 0 || pos >= len(s) {
		return ""
	}
	b := s[pos]
	if b < utf8.RuneSelf {
		return string(b)
	}
	if b&0xC0 == 0x80 {
		// the position is part way through a multi byte character
		return ""
	}
	r, _ := utf8.DecodeRuneInString(s[pos:])
	return string(r)
}

// countChars counts the characters of a string that satisfy a predicate.
func countChars(s string, pred func(string) bool) int {
	count := 0
	for _, ch := range stringToArray(s) {
		if pred(ch) {
			count++
		}
	}
	return count
}

// containsInt reports whether a slice contains an integer.
func containsInt(ints []int, v int) bool {
	for _, i := range ints {
		if i == v {
			return true
		}
	}
	return false
}

// formatBase implements the $formatBase function.
func formatBase(focus *Focus, args []Value) (Value, error) {
	value := argAt(args, 0)
	if isUndefined(value) {
		return Undefined{}, nil
	}
	rounded, err := roundValue(value.(float64), 0)
	if err != nil {
		return nil, err
	}
	radix := 10.0
	if len(args) > 1 && !isUndefined(args[1]) {
		r, err := roundValue(args[1].(float64), 0)
		if err != nil {
			return nil, err
		}
		radix = r
	}
	if radix < 2 || radix > 36 {
		err := newError("D3100")
		err.set("value", radix)
		return nil, err
	}
	return strconv.FormatInt(int64(rounded), int(radix)), nil
}

// numberCast implements the $number function.
func numberCast(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	if isUndefined(arg) {
		return Undefined{}, nil
	}
	switch t := arg.(type) {
	case float64:
		return t, nil
	case string:
		if numberPattern.MatchString(t) {
			if f, err := strconv.ParseFloat(t, 64); err == nil {
				return f, nil
			}
		}
		if radixPattern.MatchString(t) {
			return jsParseNumber(t), nil
		}
	case bool:
		if t {
			return float64(1), nil
		}
		return float64(0), nil
	}
	err := newError("D3030")
	err.set("value", arg)
	err.setIndex(1)
	return nil, err
}

// numberPattern matches the strings the $number function casts.
var numberPattern = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?([Ee][-+]?[0-9]+)?$`)

// radixPattern matches the hexadecimal, octal and binary literals the $number
// function casts.
var radixPattern = regexp.MustCompile(`^(0[xX][0-9A-Fa-f]+)|(0[oO][0-7]+)|(0[bB][0-1]+)$`)

// jsParseNumber parses the string form of a number, including the hexadecimal,
// octal and binary literals that the host runtime accepts.
func jsParseNumber(s string) float64 {
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		if n, err := strconv.ParseUint(s[2:], 16, 64); err == nil {
			return float64(n)
		}
	}
	if strings.HasPrefix(s, "0o") || strings.HasPrefix(s, "0O") {
		if n, err := strconv.ParseUint(s[2:], 8, 64); err == nil {
			return float64(n)
		}
	}
	if strings.HasPrefix(s, "0b") || strings.HasPrefix(s, "0B") {
		if n, err := strconv.ParseUint(s[2:], 2, 64); err == nil {
			return float64(n)
		}
	}
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

// abs implements the $abs function.
func abs(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	if isUndefined(arg) {
		return Undefined{}, nil
	}
	return math.Abs(arg.(float64)), nil
}

// floor implements the $floor function.
func floor(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	if isUndefined(arg) {
		return Undefined{}, nil
	}
	return math.Floor(arg.(float64)), nil
}

// ceil implements the $ceil function.
func ceil(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	if isUndefined(arg) {
		return Undefined{}, nil
	}
	return math.Ceil(arg.(float64)), nil
}

// roundValue rounds a number to the given number of decimal places, to the
// nearest even number, as the $round function does.
func roundValue(arg float64, precision int) (float64, error) {
	// shift the decimal place - this is done in a string, since multiplying by
	// a power of ten can introduce floating point precision errors
	shifted := shiftExponent(arg, precision)
	// round up to nearest int, as the host runtime's Math.round does
	result := jsRound(shifted)
	diff := result - shifted
	if math.Abs(diff) == 0.5 && math.Abs(math.Mod(result, 2)) == 1 {
		// rounded the wrong way - adjust to the nearest even number
		result = result - 1
	}
	// shift back
	unshifted := shiftExponent(result, -precision)
	if unshifted == 0 && math.Signbit(unshifted) {
		// JSON doesn't do -0
		unshifted = 0
	}
	return unshifted, nil
}

// jsRound rounds a number to the nearest integer, with halves rounding towards
// positive infinity, as the host runtime's Math.round does.
func jsRound(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	f := math.Floor(x)
	if x-f >= 0.5 {
		return f + 1
	}
	return f
}

// shiftExponent multiplies a number by a power of ten, using the string form of
// its exponent so that no precision is lost.
func shiftExponent(value float64, precision int) float64 {
	if value == 0 {
		return 0
	}
	mantissa := jsNumberToString(value)
	var coefficient string
	exponent := 0
	if i := strings.IndexAny(mantissa, "eE"); i >= 0 {
		coefficient = mantissa[:i]
		exponent, _ = strconv.Atoi(mantissa[i+1:])
	} else {
		coefficient = mantissa
	}
	exponent += precision
	return jsParseNumber(coefficient + "e" + strconv.Itoa(exponent))
}

// round implements the $round function.
func round(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	if isUndefined(arg) {
		return Undefined{}, nil
	}
	precision := 0
	if len(args) > 1 && !isUndefined(args[1]) {
		precision = int(args[1].(float64))
	}
	return roundValue(arg.(float64), precision)
}

// sqrt implements the $sqrt function.
func sqrt(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	if isUndefined(arg) {
		return Undefined{}, nil
	}
	if arg.(float64) < 0 {
		err := newError("D3060")
		err.setIndex(1)
		err.set("value", arg)
		return nil, err
	}
	return math.Sqrt(arg.(float64)), nil
}

// power implements the $power function.
func power(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	if isUndefined(arg) {
		return Undefined{}, nil
	}
	exp := argAt(args, 1)
	result := math.Pow(arg.(float64), exp.(float64))
	if math.IsInf(result, 0) || math.IsNaN(result) {
		err := newError("D3061")
		err.setIndex(1)
		err.set("value", arg)
		err.set("exp", exp)
		return nil, err
	}
	return result, nil
}

// randSource returns a random number in [0, 1). The $random and $shuffle
// functions use it; the results they produce are not deterministic, so the
// source does not matter.
var randSource = func() float64 {
	return mathRand.Float64()
}

// random implements the $random function.
func random(focus *Focus, args []Value) (Value, error) {
	return math.Round(randSource()*1e6) / 1e6, nil
}

// not implements the $not function.
func not(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	if isUndefined(arg) {
		return Undefined{}, nil
	}
	b, err := boolValue(arg)
	if err != nil {
		return nil, err
	}
	return !b, nil
}

// hofFuncArgs builds the arguments supplied to the function argument of the
// higher order functions: the value, and, if the function takes them, the
// position and the whole structure.
func hofFuncArgs(fn *Function, arg1, arg2, arg3 Value) []Value {
	funcArgs := []Value{arg1}
	length := functionArity(fn)
	if length >= 2 {
		funcArgs = append(funcArgs, arg2)
	}
	if length >= 3 {
		funcArgs = append(funcArgs, arg3)
	}
	return funcArgs
}

// hofFunc looks up the function argument of a higher order function.
func hofFunc(args []Value, index int) (*Function, error) {
	fn, ok := argAt(args, index).(*Function)
	if !ok {
		return nil, newError("T0410")
	}
	return fn, nil
}

// mapImpl implements the $map function.
func mapImpl(focus *Focus, args []Value) (Value, error) {
	arr, ok := arrayArg(args)
	if !ok {
		return Undefined{}, nil
	}
	fn, err := hofFunc(args, 1)
	if err != nil {
		return nil, err
	}
	result := focus.createSequence()
	// do the map - iterate over the array, and invoke fn
	for i, item := range arr.Items {
		funcArgs := hofFuncArgs(fn, item, float64(i), arr)
		res, err := focus.invoke(fn, funcArgs)
		if err != nil {
			return nil, err
		}
		if !isUndefined(res) {
			if err := result.push(res); err != nil {
				return nil, err
			}
		}
	}
	return result, nil
}

// filterImpl implements the $filter function.
func filterImpl(focus *Focus, args []Value) (Value, error) {
	arr, ok := arrayArg(args)
	if !ok {
		return Undefined{}, nil
	}
	fn, err := hofFunc(args, 1)
	if err != nil {
		return nil, err
	}
	result := focus.createSequence()
	for i, entry := range arr.Items {
		funcArgs := hofFuncArgs(fn, entry, float64(i), arr)
		res, err := focus.invoke(fn, funcArgs)
		if err != nil {
			return nil, err
		}
		truthy, err := boolValue(res)
		if err != nil {
			return nil, err
		}
		if truthy {
			if err := result.push(entry); err != nil {
				return nil, err
			}
		}
	}
	return result, nil
}

// single implements the $single function.
func single(focus *Focus, args []Value) (Value, error) {
	arr, ok := arrayArg(args)
	if !ok {
		return Undefined{}, nil
	}
	var fn *Function
	if len(args) > 1 && !isUndefined(args[1]) {
		f, err := hofFunc(args, 1)
		if err != nil {
			return nil, err
		}
		fn = f
	}
	hasFoundMatch := false
	var result Value
	for i, entry := range arr.Items {
		positiveResult := true
		if fn != nil {
			funcArgs := hofFuncArgs(fn, entry, float64(i), arr)
			res, err := focus.invoke(fn, funcArgs)
			if err != nil {
				return nil, err
			}
			truthy, err := boolValue(res)
			if err != nil {
				return nil, err
			}
			positiveResult = truthy
		}
		if positiveResult {
			if !hasFoundMatch {
				result = entry
				hasFoundMatch = true
			} else {
				err := newError("D3138")
				err.setIndex(i)
				return nil, err
			}
		}
	}
	if !hasFoundMatch {
		return nil, newError("D3139")
	}
	return result, nil
}

// zip implements the $zip function.
func zip(focus *Focus, args []Value) (Value, error) {
	result := &Array{}
	// length of the shortest array
	length := -1
	for _, arg := range args {
		size := 0
		if arr, ok := arg.(*Array); ok {
			size = arr.Len()
		}
		if length == -1 || size < length {
			length = size
		}
	}
	if length == -1 {
		length = 0
	}
	for i := 0; i < length; i++ {
		tuple := &Array{}
		for _, arg := range args {
			tuple.Items = append(tuple.Items, arg.(*Array).Items[i])
		}
		result.Items = append(result.Items, tuple)
	}
	return result, nil
}

// foldLeft implements the $reduce function.
func foldLeft(focus *Focus, args []Value) (Value, error) {
	sequence, ok := arrayArg(args)
	if !ok {
		return Undefined{}, nil
	}
	fn, err := hofFunc(args, 1)
	if err != nil {
		return nil, err
	}
	arity := functionArity(fn)
	if arity < 2 {
		err := newError("D3050")
		err.setIndex(1)
		return nil, err
	}
	var result Value
	index := 0
	init := argAt(args, 2)
	if isUndefined(init) && sequence.Len() > 0 {
		result = sequence.Items[0]
		index = 1
	} else {
		result = init
		index = 0
	}
	for index < sequence.Len() {
		funcArgs := []Value{result, sequence.Items[index]}
		if arity >= 3 {
			funcArgs = append(funcArgs, float64(index))
		}
		if arity >= 4 {
			funcArgs = append(funcArgs, sequence)
		}
		var err error
		result, err = focus.invoke(fn, funcArgs)
		if err != nil {
			return nil, err
		}
		index++
	}
	return result, nil
}

// keysImpl implements the $keys function.
func keysImpl(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	result := focus.createSequence()
	if arr, ok := arg.(*Array); ok {
		// merge the keys of all of the items in the array
		merge := NewObject()
		for _, item := range arr.Items {
			allkeys, err := keysImpl(focus, []Value{item})
			if err != nil {
				return nil, err
			}
			if allkeysArray, ok := allkeys.(*Array); ok {
				for _, key := range allkeysArray.Items {
					merge.Set(key.(string), true)
				}
			}
		}
		return keysImpl(focus, []Value{merge})
	}
	if isObject(arg) {
		for _, key := range keys(arg) {
			if err := result.push(key); err != nil {
				return nil, err
			}
		}
	}
	return result, nil
}

// exists implements the $exists function.
func exists(focus *Focus, args []Value) (Value, error) {
	return !isUndefined(argAt(args, 0)), nil
}

// spread implements the $spread function.
func spread(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	switch t := arg.(type) {
	case *Array:
		// spread all of the items in the array
		result := focus.createSequence()
		for _, item := range t.Items {
			spreadResult, err := spread(focus, []Value{item})
			if err != nil {
				return nil, err
			}
			appended, err := appendValues(focus, result, spreadResult)
			if err != nil {
				return nil, err
			}
			if arr, ok := appended.(*Array); ok {
				result = arr
			}
		}
		return result, nil
	case *Object:
		if !isFunction(t) {
			result := focus.createSequence()
			for _, key := range t.Keys() {
				obj := NewObject()
				if v, ok := t.Get(key); ok {
					obj.Set(key, v)
				}
				if err := result.push(obj); err != nil {
					return nil, err
				}
			}
			return result, nil
		}
	}
	return arg, nil
}

// merge implements the $merge function.
func merge(focus *Focus, args []Value) (Value, error) {
	arr, ok := arrayArg(args)
	if !ok {
		return Undefined{}, nil
	}
	result := NewObject()
	for _, item := range arr.Items {
		if obj, ok := item.(*Object); ok {
			for _, prop := range obj.Keys() {
				if v, ok := obj.Get(prop); ok {
					result.Set(prop, v)
				}
			}
		}
	}
	return result, nil
}

// reverse implements the $reverse function.
func reverse(focus *Focus, args []Value) (Value, error) {
	arr, ok := arrayArg(args)
	if !ok {
		return Undefined{}, nil
	}
	if arr.Len() <= 1 {
		return arr, nil
	}
	result := make([]Value, arr.Len())
	for i, item := range arr.Items {
		result[arr.Len()-i-1] = item
	}
	return &Array{Items: result, Sequence: arr.Sequence}, nil
}

// each implements the $each function.
func each(focus *Focus, args []Value) (Value, error) {
	obj, ok := argAt(args, 0).(*Object)
	if !ok {
		return Undefined{}, nil
	}
	fn, err := hofFunc(args, 1)
	if err != nil {
		return nil, err
	}
	result := focus.createSequence()
	for _, key := range obj.Keys() {
		value, _ := obj.Get(key)
		funcArgs := hofFuncArgs(fn, value, key, obj)
		val, err := focus.invoke(fn, funcArgs)
		if err != nil {
			return nil, err
		}
		if !isUndefined(val) {
			if err := result.push(val); err != nil {
				return nil, err
			}
		}
	}
	return result, nil
}

// errorImpl implements the $error function.
func errorImpl(focus *Focus, args []Value) (Value, error) {
	err := newError("D3137")
	message := argAt(args, 0)
	if isFalsy(message) {
		err.set("message", "$error() function evaluated")
	} else {
		err.set("message", message)
	}
	return nil, err
}

// assert implements the $assert function.
func assert(focus *Focus, args []Value) (Value, error) {
	condition := argAt(args, 0)
	if isFalsy(condition) {
		err := newError("D3141")
		message := argAt(args, 1)
		if isFalsy(message) {
			err.set("message", "$assert() statement failed")
		} else {
			err.set("message", message)
		}
		return nil, err
	}
	return Undefined{}, nil
}

// typeImpl implements the $type function.
func typeImpl(focus *Focus, args []Value) (Value, error) {
	value := argAt(args, 0)
	if isUndefined(value) {
		return Undefined{}, nil
	}
	if value == nil {
		return "null", nil
	}
	ok, err := isNumeric(value)
	if err != nil {
		return nil, err
	}
	if ok {
		return "number", nil
	}
	if isString(value) {
		return "string", nil
	}
	if isBool(value) {
		return "boolean", nil
	}
	if isArray(value) {
		return "array", nil
	}
	if isFunction(value) {
		return "function", nil
	}
	return "object", nil
}

// distinct implements the $distinct function.
func distinct(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	if isUndefined(arg) {
		return Undefined{}, nil
	}
	arr, ok := arg.(*Array)
	if !ok {
		// a value that is not an array is returned unchanged
		return arg, nil
	}
	if arr.Len() <= 1 {
		return arr, nil
	}
	var results *Array
	if isSequence(arr) {
		results = focus.createSequence()
	} else {
		results = &Array{}
	}
	for _, value := range arr.Items {
		// is this value already in the result sequence?
		includes := false
		for _, existing := range results.Items {
			if isDeepEqual(value, existing) {
				includes = true
				break
			}
		}
		if !includes {
			if err := results.push(value); err != nil {
				return nil, err
			}
		}
	}
	return results, nil
}

// base64encode implements the $base64encode function.
// base64EncodeLatin1 encodes the string the way the host runtime's Buffer does
// with the 'binary' encoding: every character contributes one byte, of which
// only the low eight bits are kept.
func base64EncodeLatin1(s string) string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	runes := []rune(s)
	var out []byte
	for i := 0; i < len(runes); i += 3 {
		var b0, b1, b2 byte
		n := 1
		b0 = byte(runes[i])
		if i+1 < len(runes) {
			b1 = byte(runes[i+1])
			n = 2
		}
		if i+2 < len(runes) {
			b2 = byte(runes[i+2])
			n = 3
		}
		out = append(out, alphabet[b0>>2])
		out = append(out, alphabet[(b0&0x03)<<4|b1>>4])
		if n > 1 {
			out = append(out, alphabet[(b1&0x0f)<<2|b2>>6])
		} else {
			out = append(out, '=')
		}
		if n > 2 {
			out = append(out, alphabet[b2&0x3f])
		} else {
			out = append(out, '=')
		}
	}
	return string(out)
}

// base64DecodeLatin1 decodes the string the way the host runtime's Buffer does
// with the 'base64' encoding: characters outside the alphabet are skipped, the
// first padding character ends the encoded data, and only whole bytes of the
// bit stream are kept.
func base64DecodeLatin1(s string) string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var decoded []rune
	var acc, bits uint
	for _, r := range s {
		if r == '=' {
			// the padding character ends the encoded data
			return string(decoded)
		}
		value := strings.IndexRune(alphabet, r)
		if value < 0 {
			continue
		}
		acc = acc<<6 | uint(value)
		bits += 6
		if bits >= 8 {
			bits -= 8
			// each decoded byte is one character of the result
			decoded = append(decoded, rune((acc>>bits)&0xff))
			acc &= (1 << bits) - 1
		}
	}
	return string(decoded)
}

func base64encode(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	return base64EncodeLatin1(str.(string)), nil

}

// base64decode implements the $base64decode function.
func base64decode(focus *Focus, args []Value) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	return base64DecodeLatin1(str.(string)), nil

}

// encodeURLComponent implements the $encodeUrlComponent function.
func encodeURLComponent(focus *Focus, args []Value) (Value, error) {
	return encodeURLString(args, componentUnreserved, "encodeUrlComponent")
}

// encodeURL implements the $encodeUrl function.
func encodeURL(focus *Focus, args []Value) (Value, error) {
	return encodeURLString(args, uriUnreserved, "encodeUrl")
}

// componentUnreserved are the characters that encodeURIComponent leaves alone.
const componentUnreserved = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.!~*'()"

// uriUnreserved are the characters that encodeURI leaves alone.
const uriUnreserved = componentUnreserved + ";/?:@&=+$,#"

// encodeURLString encodes a string as a URL, leaving the given characters
// alone, and reporting the error the original implementation reports for a
// malformed URI.
func encodeURLString(args []Value, unreserved string, name string) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	if strings.ContainsFunc(str.(string), func(r rune) bool { return r == utf8.RuneError }) {
		// the string holds a character that the host runtime cannot encode
		err := newError("D3140")
		err.set("value", str)
		err.set("functionName", name)
		return nil, err
	}
	var sb strings.Builder
	for _, r := range str.(string) {
		if strings.ContainsRune(unreserved, r) {
			sb.WriteRune(r)
			continue
		}
		for _, b := range []byte(string(r)) {
			fmt.Fprintf(&sb, "%%%02X", b)
		}
	}
	return sb.String(), nil
}

// utf8Replacement is the character that a lone surrogate becomes, which the URL
// functions reject.
const utf8Replacement = rune(0xFFFD)

// decodeURLComponent implements the $decodeUrlComponent function.
func decodeURLComponent(focus *Focus, args []Value) (Value, error) {
	return decodeURLString(args, decodeAll, "decodeUrlComponent")
}

// decodeURL implements the $decodeUrl function.
func decodeURL(focus *Focus, args []Value) (Value, error) {
	return decodeURLString(args, decodeExceptReserved, "decodeUrl")
}

// decodeURLString decodes a URL, reporting the error the original
// implementation reports for a malformed URI.
func decodeURLString(args []Value, decode func(string) (string, error), name string) (Value, error) {
	str := argAt(args, 0)
	if isUndefined(str) {
		return Undefined{}, nil
	}
	decoded, err := decode(str.(string))
	if err != nil {
		err := newError("D3140")
		err.set("value", str)
		err.set("functionName", name)
		return nil, err
	}
	return decoded, nil
}

// decodeAll decodes every percent escape in a URL component.
func decodeAll(s string) (string, error) {
	return percentUnescape(s, "")
}

// decodeExceptReserved decodes the percent escapes in a URL, leaving the
// reserved characters alone, as the host runtime's decodeURI does.
func decodeExceptReserved(s string) (string, error) {
	return percentUnescape(s, ";/?:@&=+$,#")
}

// percentUnescape decodes the percent escapes of a URL. The reserved
// characters are left as their escapes, as the host runtime's decodeURI does.
func percentUnescape(s, reserved string) (string, error) {
	var sb strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '%' {
			sb.WriteByte(s[i])
			i++
			continue
		}
		rest := s[i:]
		if len(rest) < 3 {
			return "", errMalformedURI
		}
		value, err := strconv.ParseUint(rest[1:3], 16, 8)
		if err != nil {
			return "", errMalformedURI
		}
		if reserved != "" && strings.IndexByte(reserved, byte(value)) >= 0 {
			// the escape is of a reserved character, which is left alone
			sb.WriteString(rest[:3])
			i += 3
			continue
		}
		sb.WriteByte(byte(value))
		i += 3
	}
	return sb.String(), nil
}

// errMalformedURI reports a URI that the host runtime's decode functions
// reject.
var errMalformedURI = errors.New("malformed URI")

// sortImpl implements the $sort function.
func sortImpl(focus *Focus, args []Value) (Value, error) {
	arr, ok := arrayArg(args)
	if !ok {
		return Undefined{}, nil
	}
	if arr.Len() <= 1 {
		return arr, nil
	}
	var comparator *Function
	if len(args) > 1 && !isUndefined(args[1]) {
		fn, err := hofFunc(args, 1)
		if err != nil {
			return nil, err
		}
		comparator = fn
	} else {
		// inject a default comparator - only works for numeric or string arrays
		if !isArrayOfNumbers(arr) && !isArrayOfStrings(arr) {
			err := newError("D3070")
			err.setIndex(1)
			return nil, err
		}
		comparator = defineFunction(func(focus *Focus, args []Value) (Value, error) {
			switch a := args[0].(type) {
			case float64:
				b, _ := args[1].(float64)
				return a > b, nil
			case string:
				b, _ := args[1].(string)
				return a > b, nil
			}
			return false, nil
		}, "", []string{"a", "b"})
	}
	return sortValues(focus, arr, comparator)
}

// shuffle implements the $shuffle function.
func shuffle(focus *Focus, args []Value) (Value, error) {
	arr, ok := arrayArg(args)
	if !ok {
		return Undefined{}, nil
	}
	if arr.Len() <= 1 {
		return arr, nil
	}
	// shuffle using the 'inside-out' variant of the Fisher-Yates algorithm
	result := make([]Value, arr.Len())
	for i := 0; i < arr.Len(); i++ {
		j := int(math.Floor(randSource() * float64(i+1)))
		if i != j {
			result[i] = result[j]
		}
		result[j] = arr.Items[i]
	}
	return &Array{Items: result, Sequence: arr.Sequence}, nil
}

// sift implements the $sift function.
func sift(focus *Focus, args []Value) (Value, error) {
	arg := argAt(args, 0)
	result := NewObject()
	var fn *Function
	if len(args) > 1 && !isUndefined(args[1]) {
		f, err := hofFunc(args, 1)
		if err != nil {
			return nil, err
		}
		fn = f
	}
	obj, _ := arg.(*Object)
	if obj != nil {
		for _, item := range obj.Keys() {
			entry, _ := obj.Get(item)
			var res Value = true
			if fn != nil {
				funcArgs := hofFuncArgs(fn, entry, item, obj)
				var err error
				res, err = focus.invoke(fn, funcArgs)
				if err != nil {
					return nil, err
				}
			}
			truthy, err := boolValue(res)
			if err != nil {
				return nil, err
			}
			if truthy {
				result.Set(item, entry)
			}
		}
	}
	// empty objects should be changed to undefined
	if result.Len() == 0 {
		return Undefined{}, nil
	}
	return result, nil
}

// insertChar inserts a character into an array of characters at a position.
func insertChar(chars []string, pos int, char string) []string {
	rest := append([]string{char}, chars[pos:]...)
	return append(chars[:pos:pos], rest...)
}

// indexOfString returns the position of a string in an array of characters, or
// -1 when it is not there.
func indexOfString(chars []string, s string) int {
	for i, c := range chars {
		if c == s {
			return i
		}
	}
	return -1
}
