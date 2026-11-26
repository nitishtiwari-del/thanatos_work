package jsonata

import (
	"encoding/base64"
	"math"
	"net/url"
	"strconv"
	"strings"
)

// This file implements the built-in functions that operate on strings.

// createSequenceOf returns the sequence that a function's focus provides.
func (f *Focus) createSequence(values ...Value) *Sequence {
	if f != nil && f.Env != nil {
		return f.Env.createSequence(values...)
	}
	s := NewSequence()
	for _, v := range values {
		s.Items = append(s.Items, v)
	}
	return s
}

// argString returns the string value of an argument, which the function
// signature has already validated to be a string.
func argString(v Value) string {
	s, _ := v.(string)
	return s
}

// fnString implements $string: the JSON serialisation of a value.
func fnString(focus *Focus, args []Value) (Value, *Error) {
	arg := args[0]
	if arg == nil {
		return nil, nil
	}
	if s, ok := arg.(string); ok {
		return s, nil
	}
	if isFunction(arg) {
		return "", nil
	}
	if n, ok := arg.(float64); ok && (math.IsInf(n, 0) || math.IsNaN(n)) {
		return nil, newError("D3001").withValue(arg)
	}
	prettify := false
	if len(args) > 1 && args[1] != nil {
		if b, ok := args[1].(bool); ok && b {
			prettify = true
		}
	}
	space := 0
	if prettify {
		space = 2
	}
	if seq, ok := arg.(*Sequence); ok && seq.OuterWrapper && len(seq.Items) > 0 {
		arg = seq.Items[0]
	}
	replacer := func(key string, val Value) (Value, bool, error) {
		if n, ok := val.(float64); ok {
			if !jsIsInteger(n) {
				return toPrecisionValue(n), true, nil
			}
			return val, true, nil
		}
		if val != nil && isFunction(val) {
			return "", true, nil
		}
		return val, true, nil
	}
	return jsonStringify(arg, space, replacer)
}

// fnSubstring implements $substring.
func fnSubstring(focus *Focus, args []Value) (Value, *Error) {
	str := args[0]
	if str == nil {
		return nil, nil
	}
	runes := decodeRunes(argString(str))
	strLength := len(runes)
	start := numberArg(args, 1)
	var length float64
	hasLength := len(args) > 2 && args[2] != nil
	if hasLength {
		length = numberArg(args, 2)
	}
	if float64(strLength)+start < 0 {
		start = 0
	}
	if hasLength {
		if length <= 0 {
			return "", nil
		}
		var end float64
		if start >= 0 {
			end = start + length
		} else {
			end = float64(strLength) + start + length
		}
		return string(sliceRunes(runes, int(start), int(end))), nil
	}
	return string(sliceFromRunes(runes, int(start))), nil
}

// jsSlice implements JavaScript's Array.prototype.slice on a slice of code
// units, clamping negative indices to the ends of the slice.
func jsSlice(units []uint16, start, end int) []uint16 {
	length := len(units)
	if start < 0 {
		start += length
		if start < 0 {
			start = 0
		}
	}
	if start > length {
		start = length
	}
	if end < 0 {
		end += length
		if end < 0 {
			end = 0
		}
	}
	if end > length {
		end = length
	}
	if start >= end {
		return nil
	}
	return units[start:end]
}

// jsSliceFrom implements Array.prototype.slice with only a start index.
func jsSliceFrom(units []uint16, start int) []uint16 {
	length := len(units)
	if start < 0 {
		start += length
		if start < 0 {
			start = 0
		}
	}
	if start > length {
		start = length
	}
	return units[start:]
}

// sliceRunes implements JavaScript's Array.prototype.slice on a slice of code
// points, clamping negative indices to the ends of the slice.
func sliceRunes(runes []rune, start, end int) []rune {
	length := len(runes)
	if start < 0 {
		start += length
		if start < 0 {
			start = 0
		}
	}
	if start > length {
		start = length
	}
	if end < 0 {
		end += length
		if end < 0 {
			end = 0
		}
	}
	if end > length {
		end = length
	}
	if start >= end {
		return nil
	}
	return runes[start:end]
}

// sliceFromRunes implements Array.prototype.slice on code points with only a
// start index.
func sliceFromRunes(runes []rune, start int) []rune {
	length := len(runes)
	if start < 0 {
		start += length
		if start < 0 {
			start = 0
		}
	}
	if start > length {
		start = length
	}
	return runes[start:]
}

// fnSubstringBefore implements $substringBefore.
func fnSubstringBefore(focus *Focus, args []Value) (Value, *Error) {
	str := args[0]
	if str == nil {
		return nil, nil
	}
	s := argString(str)
	chars := argString(args[1])
	pos := strings.Index(s, chars)
	if pos > -1 {
		return s[:pos], nil
	}
	return s, nil
}

// fnSubstringAfter implements $substringAfter.
func fnSubstringAfter(focus *Focus, args []Value) (Value, *Error) {
	str := args[0]
	if str == nil {
		return nil, nil
	}
	s := argString(str)
	chars := argString(args[1])
	pos := strings.Index(s, chars)
	if pos > -1 {
		return s[pos+len(chars):], nil
	}
	return s, nil
}

// fnLowercase implements $lowercase.
func fnLowercase(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	return jsToLowerCase(argString(args[0])), nil
}

// fnUppercase implements $uppercase.
func fnUppercase(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	return jsToUpperCase(argString(args[0])), nil
}

// fnLength implements $length: the number of code points in a string.
func fnLength(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	return float64(len(decodeRunes(argString(args[0])))), nil
}

// fnTrim implements $trim: whitespace is collapsed and the leading and trailing
// space are removed.
func fnTrim(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	var b strings.Builder
	previousSpace := false
	for _, r := range argString(args[0]) {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			if !previousSpace {
				b.WriteByte(' ')
			}
			previousSpace = true
		} else {
			b.WriteRune(r)
			previousSpace = false
		}
	}
	result := b.String()
	if strings.HasPrefix(result, " ") {
		result = result[1:]
	}
	if strings.HasSuffix(result, " ") {
		result = result[:len(result)-1]
	}
	return result, nil
}

// fnPad implements $pad.
func fnPad(focus *Focus, args []Value) (Value, *Error) {
	str := args[0]
	if str == nil {
		return nil, nil
	}
	s := argString(str)
	char := " "
	if len(args) > 2 && args[2] != nil && argString(args[2]) != "" {
		char = argString(args[2])
	}
	width := math.Trunc(numberArg(args, 1))
	padLength := math.Abs(width) - float64(len(decodeRunes(s)))
	if padLength <= 0 {
		return s, nil
	}
	if padLength > 1e7 {
		return nil, newError("D2016").withValue(padLength)
	}
	padding := strings.Repeat(char, int(padLength))
	if len(char) > 1 {
		if v, err := fnSubstring(focus, []Value{padding, 0, padLength}); err == nil {
			padding = v.(string)
		}
	}
	if width > 0 {
		return s + padding, nil
	}
	return padding + s, nil
}

// fnContains implements $contains.
func fnContains(focus *Focus, args []Value) (Value, *Error) {
	str := args[0]
	if str == nil || args[1] == nil {
		return nil, nil
	}
	s := argString(str)
	if token, ok := args[1].(string); ok {
		return strings.Contains(s, token), nil
	}
	matches, err := evaluateMatcher(focus, args[1], s)
	if err != nil {
		return nil, err
	}
	return matches != nil, nil
}

// fnMatch implements $match.
func fnMatch(focus *Focus, args []Value) (Value, *Error) {
	str := args[0]
	if str == nil {
		return nil, nil
	}
	s := argString(str)
	var limit float64
	hasLimit := len(args) > 2 && args[2] != nil
	if hasLimit {
		limit = numberArg(args, 2)
		if limit < 0 {
			return nil, newError("D3040").withValue(limit).withIndex(3)
		}
	}
	result := focus.createSequence()
	if !hasLimit || limit > 0 {
		count := 0
		matches, err := evaluateMatcher(focus, args[1], s)
		if err != nil {
			return nil, err
		}
		for matches != nil && (!hasLimit || float64(count) < limit) {
			match := matches.(*Object)
			m, _ := match.Get("match")
			start, _ := match.Get("start")
			groups, _ := match.Get("groups")
			entry := NewObject()
			entry.Set("match", m)
			entry.Set("index", start)
			entry.Set("groups", groups)
			result.Items = append(result.Items, entry)
			next, _ := match.Get("next")
			nextMatches, err := evaluateMatcher(focus, next, s)
			if err != nil {
				return nil, err
			}
			matches = nextMatches
			count++
		}
	}
	return result, nil
}

// evaluateMatcher invokes a matcher function and validates its result.
func evaluateMatcher(focus *Focus, matcher Value, str Value) (Value, *Error) {
	if matcher == nil {
		return nil, nil
	}
	result, err := applyFunction(focus.Env, matcher, []Value{str}, nil)
	if err != nil {
		return nil, err
	}
	if result != nil {
		obj, ok := result.(*Object)
		if !ok {
			return nil, newError("T1010")
		}
		start, _ := obj.Get("start")
		end, _ := obj.Get("end")
		groups, _ := obj.Get("groups")
		next, _ := obj.Get("next")
		// the reference implementation tests the start for being a number,
		// the end for being the string "number", the groups for being an
		// array and the next for being a function
		_, startIsNumber := start.(float64)
		groupsIsArray := false
		if seq, ok := groups.(*Sequence); ok {
			groupsIsArray = seq != nil
		}
		nextIsFunction := isFunction(next)
		valid := startIsNumber || end == "number" || groupsIsArray || nextIsFunction
		if !valid {
			return nil, newError("T1010")
		}
	}
	return result, nil
}

// fnReplace implements $replace.
func fnReplace(focus *Focus, args []Value) (Value, *Error) {
	str := args[0]
	if str == nil || args[1] == nil {
		return nil, nil
	}
	s := argString(str)
	pattern := args[1]
	var limit float64
	hasLimit := len(args) > 3 && args[3] != nil
	if hasLimit {
		limit = numberArg(args, 3)
		if limit < 0 {
			return nil, newError("D3011").withValue(limit).withIndex(4)
		}
	}
	if p, ok := pattern.(string); ok && p == "" {
		return nil, newError("D3010").withValue(pattern).withIndex(2)
	}
	replacement := args[2]
	result := ""
	position := 0
	if !hasLimit || limit > 0 {
		count := 0
		if p, ok := pattern.(string); ok {
			index := strings.Index(s, p)
			for index != -1 && (!hasLimit || float64(count) < limit) {
				result += s[position:index]
				r, ok := replacement.(string)
				if !ok {
					return nil, newError("D3012").withValue(replacement)
				}
				result += r
				position = index + len(p)
				count++
				if next := strings.Index(s[position:], p); next == -1 {
					index = -1
				} else {
					index = position + next
				}
			}
			result += s[position:]
		} else {
			matches, err := evaluateMatcher(focus, pattern, s)
			if err != nil {
				return nil, err
			}
			if matches == nil {
				result = s
			} else {
				for matches != nil && (!hasLimit || float64(count) < limit) {
					match := matches.(*Object)
					start, _ := match.Get("start")
					m, _ := match.Get("match")
					result += s[position:int(start.(float64))]
					var replacedWith Value
					if r, ok := replacement.(string); ok {
						replacedWith = replaceSubstitute(r, match)
					} else {
						replacedWith, err = applyFunction(focus.Env, replacement, []Value{match}, nil)
						if err != nil {
							return nil, err
						}
					}
					rs, ok := replacedWith.(string)
					if !ok {
						return nil, newError("D3012").withValue(replacedWith)
					}
					result += rs
					position = int(start.(float64)) + len(m.(string))
					count++
					next, _ := match.Get("next")
					matches, err = evaluateMatcher(focus, next, s)
					if err != nil {
						return nil, err
					}
				}
				result += s[position:]
			}
		}
	} else {
		result = s
	}
	return result, nil
}

// replaceSubstitute expands the $n references in a replacement string using a
// match object produced by a matcher function.
func replaceSubstitute(replacement string, match *Object) string {
	groupsVal, _ := match.Get("groups")
	matchVal, _ := match.Get("match")
	var groups []Value
	if seq, ok := groupsVal.(*Sequence); ok {
		groups = seq.Items
	}
	substitute := ""
	position := 0
	index := strings.IndexByte(replacement, '$')
	for index != -1 && position < len(replacement) {
		substitute += replacement[position:index]
		position = index + 1
		dollarVal := codeUnitAt(replacement, position)
		if dollarVal == '$' {
			substitute += "$"
			position++
		} else if dollarVal == '0' {
			substitute += matchVal.(string)
			position++
		} else {
			maxDigits := 1
			if len(groups) > 0 {
				maxDigits = int(math.Floor(math.Log(float64(len(groups)))*math.Log10E)) + 1
			}
			parsed, digits := parseIntPrefix(replacement[position:min(position+maxDigits, len(replacement))])
			if maxDigits > 1 && parsed > float64(len(groups)) {
				parsed, digits = parseIntPrefix(replacement[position:min(position+maxDigits-1, len(replacement))])
			}
			if !math.IsNaN(parsed) {
				if len(groups) > 0 {
					index := int(parsed)
					if index >= 1 && index <= len(groups) {
						if submatch := groups[index-1]; submatch != nil {
							substitute += submatch.(string)
						}
					}
				}
				position += digits
			} else {
				substitute += "$"
			}
		}
		if next := strings.IndexByte(replacement[position:], '$'); next == -1 {
			index = -1
		} else {
			index = position + next
		}
	}
	substitute += replacement[position:]
	return substitute
}

// codeUnitAt returns the code unit at index i, or 0 if i is out of range.
func codeUnitAt(s string, i int) rune {
	units := toUnits(s)
	if i < 0 || i >= len(units) {
		return 0
	}
	return rune(units[i])
}

// min returns the smaller of two integers.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// parseIntPrefix parses a decimal integer from the start of a string and
// reports how many digits it consumed.
func parseIntPrefix(s string) (float64, int) {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 {
		return math.NaN(), 0
	}
	n, err := strconv.ParseFloat(s[:i], 64)
	if err != nil {
		return math.NaN(), 0
	}
	return n, i
}

// fnSplit implements $split.
func fnSplit(focus *Focus, args []Value) (Value, *Error) {
	str := args[0]
	if str == nil || args[1] == nil {
		return nil, nil
	}
	s := argString(str)
	var limit float64
	hasLimit := len(args) > 2 && args[2] != nil
	if hasLimit {
		limit = numberArg(args, 2)
		if limit < 0 {
			return nil, newError("D3020").withValue(limit).withIndex(3)
		}
	}
	var result []Value
	if !hasLimit || limit > 0 {
		if separator, ok := args[1].(string); ok {
			result = jsSplit(s, separator, limit)
		} else {
			count := 0
			matches, err := evaluateMatcher(focus, args[1], s)
			if err != nil {
				return nil, err
			}
			if matches == nil {
				result = append(result, s)
			} else {
				start := 0
				for matches != nil && (!hasLimit || float64(count) < limit) {
					match := matches.(*Object)
					matchStart, _ := match.Get("start")
					matchEnd, _ := match.Get("end")
					result = append(result, s[start:int(matchStart.(float64))])
					start = int(matchEnd.(float64))
					next, _ := match.Get("next")
					matches, err = evaluateMatcher(focus, next, s)
					if err != nil {
						return nil, err
					}
					count++
				}
				if !hasLimit || float64(count) < limit {
					result = append(result, s[start:])
				}
			}
		}
	}
	return &Sequence{Items: result}, nil
}

// jsSplit implements JavaScript's String.prototype.split with a string
// separator and an optional limit.
func jsSplit(s, separator string, limit float64) []Value {
	var parts []Value
	if separator == "" {
		units := toUnits(s)
		for i := range units {
			parts = append(parts, unitsToString(units[i:i+1]))
		}
		return parts
	}
	rest := s
	for {
		if !math.IsNaN(limit) && float64(len(parts)) >= limit {
			break
		}
		index := strings.Index(rest, separator)
		if index == -1 {
			break
		}
		parts = append(parts, rest[:index])
		rest = rest[index+len(separator):]
	}
	parts = append(parts, rest)
	return parts
}

// fnJoin implements $join.
func fnJoin(focus *Focus, args []Value) (Value, *Error) {
	strs := args[0]
	if strs == nil {
		return nil, nil
	}
	separator := ""
	if len(args) > 1 && args[1] != nil {
		separator = argString(args[1])
	}
	seq := strs.(*Sequence)
	var b strings.Builder
	for i, item := range seq.Items {
		if i > 0 {
			b.WriteString(separator)
		}
		b.WriteString(item.(string))
	}
	return b.String(), nil
}

// fnBase64encode implements $base64encode.
func fnBase64encode(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	return base64.StdEncoding.EncodeToString([]byte(argString(args[0]))), nil
}

// fnBase64decode implements $base64decode.
func fnBase64decode(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	s := argString(args[0])
	decoded, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		// the reference implementation lets the runtime decode as much as it
		// can; a malformed string yields whatever the runtime produced
		return s, nil
	}
	return string(decoded), nil
}

// fnEncodeUrlComponent implements $encodeUrlComponent.
func fnEncodeUrlComponent(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	return jsEncodeURIComponent(argString(args[0])), nil
}

// fnEncodeUrl implements $encodeUrl.
func fnEncodeUrl(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	return jsEncodeURI(argString(args[0])), nil
}

// fnDecodeUrlComponent implements $decodeUrlComponent.
func fnDecodeUrlComponent(focus *Focus, args []Value) (Value, *Error) {
	str := args[0]
	if str == nil {
		return nil, nil
	}
	decoded, err := url.QueryUnescape(argString(str))
	if err != nil {
		return nil, newError("D3140").withValue(str).withFunctionName("decodeUrlComponent")
	}
	return decoded, nil
}

// fnDecodeUrl implements $decodeUrl.
func fnDecodeUrl(focus *Focus, args []Value) (Value, *Error) {
	str := args[0]
	if str == nil {
		return nil, nil
	}
	decoded, err := url.PathUnescape(argString(str))
	if err != nil {
		return nil, newError("D3140").withValue(str).withFunctionName("decodeUrl")
	}
	return decoded, nil
}

// jsEncodeURIComponent mirrors JavaScript's encodeURIComponent.
func jsEncodeURIComponent(s string) string {
	const unescaped = "-_.!~*'()"
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case strings.ContainsRune(unescaped, r):
			b.WriteRune(r)
		default:
			for _, unit := range toUnits(string(r)) {
				b.WriteString("%")
				b.WriteString(strings.ToUpper(strconv.FormatUint(uint64(unit), 16)))
			}
		}
	}
	return b.String()
}

// jsEncodeURI mirrors JavaScript's encodeURI, which leaves the reserved URI
// characters unescaped.
func jsEncodeURI(s string) string {
	const unescaped = ";,/?:@&=+$-_.!~*'()#"
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case strings.ContainsRune(unescaped, r):
			b.WriteRune(r)
		default:
			for _, unit := range toUnits(string(r)) {
				b.WriteString("%")
				b.WriteString(strings.ToUpper(strconv.FormatUint(uint64(unit), 16)))
			}
		}
	}
	return b.String()
}
