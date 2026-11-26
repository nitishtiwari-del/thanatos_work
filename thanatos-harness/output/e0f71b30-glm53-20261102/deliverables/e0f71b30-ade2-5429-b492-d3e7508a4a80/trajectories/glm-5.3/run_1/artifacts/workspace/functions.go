package jsonata

import (
	"encoding/base64"
	"math"
	"strings"
	"unicode/utf8"
)

// This file implements the built-in functions. Each one is registered in the
// static environment at the end of the file, with the signature that the
// reference implementation declares for it.

// defineNative builds a native function value. The params are the names of the
// function's parameters as its source declares them, which matters for partial
// application; the arity is the number of parameters that the implementation
// reads, as JavaScript's Function.length reports it.
func defineNative(name string, params []string, arity int, signature string, impl func(*Focus, []Value) (Value, error)) *Func {
	fn := &NativeFunc{Name: name, Params: params, Arity: arity, Impl: impl}
	if signature != "" {
		sig, err := parseSignature(signature)
		if err != nil {
			panic("jsonata: invalid signature for " + name + ": " + signature)
		}
		fn.Sig = sig
	}
	// a built-in function is an object in the reference implementation, which
	// an invocation stamps with the name and position of the call
	return &Func{Native: fn, Stampable: true}
}

// args returns the i-th argument, or the undefined value.
func arg(args []Value, i int) Value {
	if i < len(args) {
		return args[i]
	}
	return Undefined()
}

// fnString implements $string().
func fnString(v Value) string {
	s, _, _ := stringifyLanguage(v)
	return s
}

// stringifyLanguage renders a value the way $string() does.
func stringifyLanguage(v Value) (string, bool, error) {
	if v.IsUndefined() {
		return "", false, nil
	}
	if v.Kind == KindString {
		return v.S, true, nil
	}
	if isFunction(v) {
		// functions (built-in and lambda) convert to empty string
		return "", true, nil
	}
	if v.Kind == KindNumber && math.IsInf(v.N, 0) {
		return "", false, &Error{Code: "D3001", Value: v}
	}
	if v.IsArray() && v.A.OuterWrapper {
		v = v.A.Get(0)
	}
	return jsonStringify(v, languageStringify, 0)
}

// stringNative is the $string() function.
func stringNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	prettify := arg(args, 1)
	space := 0
	if !prettify.IsUndefined() && fnBooleanPlain(prettify) {
		space = 2
	}
	if v.Kind == KindString {
		return v, nil
	}
	if isFunction(v) {
		return Str(""), nil
	}
	if v.Kind == KindNumber && math.IsInf(v.N, 0) {
		return Undefined(), &Error{Code: "D3001", Value: v}
	}
	if v.IsArray() && v.A.OuterWrapper {
		v = v.A.Get(0)
	}
	s, _, err := jsonStringify(v, languageStringify, space)
	if err != nil {
		return Undefined(), err
	}
	return Str(s), nil
}

// substringNative implements $substring().
func substringNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	strArray := codePoints(str.S)
	strLength := len(strArray)
	start := int(arg(args, 1).N)
	if strLength+start < 0 {
		start = 0
	}
	length, hasLength := argAt(args, 2)
	if hasLength && !length.IsUndefined() {
		if length.N <= 0 {
			return Str(""), nil
		}
		var end int
		if start >= 0 {
			end = start + int(length.N)
		} else {
			end = strLength + start + int(length.N)
		}
		return Str(pointsToString(jsSlicePoints(strArray, start, end))), nil
	}
	return Str(pointsToString(jsSliceFrom(strArray, start))), nil
}

// argAt returns the i-th argument and reports whether it was supplied.
func argAt(args []Value, i int) (Value, bool) {
	if i < len(args) {
		return args[i], true
	}
	return Undefined(), false
}

// jsSlice slices an array the way JavaScript's Array.prototype.slice does.

// jsSlicePoints slices a code point array like Array.prototype.slice.
func jsSlicePoints(points []rune, start, end int) []rune {
	n := len(points)
	s := start
	if s < 0 {
		s += n
		if s < 0 {
			s = 0
		}
	} else if s > n {
		s = n
	}
	e := end
	if e < 0 {
		e += n
		if e < 0 {
			e = 0
		}
	} else if e > n {
		e = n
	}
	if s > e {
		s = e
	}
	return points[s:e]
}

// jsSliceFrom slices a code point array from an index to the end.
func jsSliceFrom(points []rune, start int) []rune {
	return jsSlicePoints(points, start, len(points))
}

// substringBeforeNative implements $substringBefore().
func substringBeforeNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	chars := arg(args, 1)
	pos := jsIndexOf(str.S, chars.S, 0)
	if pos > -1 {
		return Str(jsSubstring(str.S, 0, pos)), nil
	}
	return str, nil
}

// substringAfterNative implements $substringAfter().
func substringAfterNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	chars := arg(args, 1)
	pos := jsIndexOf(str.S, chars.S, 0)
	if pos > -1 {
		return Str(jsSubstr(str.S, pos+jsLength(chars.S))), nil
	}
	return str, nil
}

// lowercaseNative implements $lowercase().
func lowercaseNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	return Str(jsToLower(str.S)), nil
}

// uppercaseNative implements $uppercase().
func uppercaseNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	return Str(jsToUpper(str.S)), nil
}

// lengthNative implements $length().
func lengthNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	return Num(float64(len(codePoints(str.S)))), nil
}

// trimNative implements $trim().
func trimNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	// normalize whitespace
	result := trimPattern.ReplaceAllString(str.S, " ")
	if strings.HasPrefix(result, " ") {
		result = result[1:]
	}
	if strings.HasSuffix(result, " ") {
		result = result[:len(result)-1]
	}
	return Str(result), nil
}

// trimPattern matches the runs of whitespace that $trim() collapses.
var trimPattern = mustCompileRegex(`[ \t\n\r]+`, "gm")

// mustCompileRegex compiles a pattern for internal use.
func mustCompileRegex(pattern, flags string) *Regex {
	re, err := CompileRegex(pattern, flags)
	if err != nil {
		panic("jsonata: internal regex: " + err.Error())
	}
	return re
}

// padNative implements $pad().
func padNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	char := arg(args, 2)
	if char.IsUndefined() || jsLength(char.S) == 0 {
		char = Str(" ")
	}
	width := math.Trunc(arg(args, 1).N)
	padLength := math.Abs(width) - float64(len(codePoints(str.S)))
	if padLength > 0 {
		// limit the length of the padding to ten million characters (1e7) to
		// protect against excessive memory allocation, consistent with the
		// hard limit imposed by the range operator (see error D2014)
		if padLength > 1e7 {
			return Undefined(), &Error{Code: "D2016", Value: Num(padLength)}
		}
		padding := strings.Repeat(char.S, int(padLength))
		if jsLength(char.S) > 1 {
			// the reference implementation truncates the padding with
			// $substring(), which counts code points
			padding = substringByPoints(padding, 0, int(padLength))
		}
		if width > 0 {
			return Str(str.S + padding), nil
		}
		return Str(padding + str.S), nil
	}
	return str, nil
}

// substringByPoints returns the code points of a string between two
// positions, the way $substring() counts them.
func substringByPoints(s string, start, end int) string {
	points := codePoints(s)
	return pointsToString(jsSlicePoints(points, start, end))
}

// fnBooleanPlain reports the effective boolean value without the D1001 check;
// it is used where the reference implementation has already type-checked the
// value.
func fnBooleanPlain(v Value) bool {
	b, _ := fnBoolean(v)
	return b
}

// fnBoolean implements $boolean().
func fnBoolean(v Value) (bool, error) {
	if v.IsUndefined() {
		return false, nil
	}
	switch {
	case v.IsArray():
		if len(v.A.Items) == 1 {
			return fnBoolean(v.A.Items[0])
		} else if len(v.A.Items) > 1 {
			for _, item := range v.A.Items {
				b, err := fnBoolean(item)
				if err != nil {
					return false, err
				}
				if b {
					return true, nil
				}
			}
			return false, nil
		}
		return false, nil
	case v.Kind == KindString:
		return jsLength(v.S) > 0, nil
	case v.Kind == KindNumber:
		ok, err := isNumeric(v)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
		return v.N != 0, nil
	case v.Kind == KindObject:
		if !isFunction(v) {
			return len(valueKeys(v)) > 0, nil
		}
		return false, nil
	case v.Kind == KindBool:
		return v.B, nil
	}
	return false, nil
}

// booleanNative implements $boolean().
func booleanNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	b, err := fnBoolean(v)
	if err != nil {
		return Undefined(), err
	}
	return Bool(b), nil
}

// notNative implements $not().
func notNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	b, err := fnBoolean(v)
	if err != nil {
		return Undefined(), err
	}
	return Bool(!b), nil
}

// callFunc invokes a function value the way the higher order functions do:
// the focus is passed as `this`, so a lambda is applied in the environment of
// the invocation.
func callFunc(focus *Focus, fn Value, args []Value) (Value, error) {
	return applyFuncValue(focus, fn, args, true)
}

// callMatcher invokes a matcher function the way evaluateMatcher does: with
// `this` undefined.
func callMatcher(fn Value, str Value) (Value, error) {
	return applyFuncValue(&Focus{}, fn, []Value{str}, false)
}

// applyFuncValue applies a function value the way the reference
// implementation's Function.prototype.apply call does.
func applyFuncValue(focus *Focus, fn Value, args []Value, thisBound bool) (Value, error) {
	if fn.Kind != KindFunc || fn.F == nil {
		return Undefined(), &hostError{err: errNotCallable}
	}
	f := fn.F
	switch {
	case f.Closure:
		// the closure wraps a function that was passed as an argument; it
		// applies it with the input undefined and in its own environment
		return applyProc(FuncVal(f.Target), nil, args, Null(), f.Env, &invoke{})
	case f.Lambda != nil:
		// a lambda's apply method uses the environment of the invocation when
		// `this` is bound, and its own environment otherwise
		env := f.Lambda.Env
		if thisBound && focus != nil && focus.Environment != nil {
			env = focus.Environment
		}
		return applyProc(fn, nil, args, f.Lambda.Input, env, &invoke{})
	case f.Matcher:
		return f.Native.Impl(focus, args)
	case f.Native != nil:
		// a native function definition has no apply method
		return Undefined(), &hostError{err: errNotCallable}
	}
	return Undefined(), &hostError{err: errNotCallable}
}

// errNotCallable stands in for the TypeError that the host runtime raises
// when a value that is not a function is called.
var errNotCallable = &Error{Code: "D1003"}

// evaluateMatcher applies a matcher function to a string and checks the
// structure that it returns.
func evaluateMatcher(focus *Focus, matcher Value, str Value) (Value, error) {
	result, err := callMatcher(matcher, str)
	if err != nil {
		return Undefined(), err
	}
	if jsTruthy(result) {
		var start, end Value
		var groups Value
		var next Value
		if result.Kind == KindObject {
			start = result.O.Get("start")
			end = result.O.Get("end")
			groups = result.O.Get("groups")
			next = result.O.Get("next")
		}
		structured := start.Kind == KindNumber || end.Kind == KindNumber ||
			(groups.IsArray()) || isFunction(next)
		if !structured {
			// the matcher function didn't return the correct structure
			return Undefined(), &Error{Code: "T1010"}
		}
	}
	return result, nil
}

// jsTruthy reports whether a value is truthy in JavaScript.
func jsTruthy(v Value) bool {
	switch v.Kind {
	case KindUndefined, KindNull:
		return false
	case KindBool:
		return v.B
	case KindNumber:
		return v.N != 0 && !math.IsNaN(v.N)
	case KindString:
		return v.S != ""
	}
	return true
}

// containsNative implements $contains().
func containsNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	token := arg(args, 1)
	if str.IsUndefined() || token.IsUndefined() {
		return Undefined(), nil
	}
	if token.Kind == KindString {
		return Bool(jsIndexOf(str.S, token.S, 0) != -1), nil
	}
	matches, err := evaluateMatcher(focus, token, str)
	if err != nil {
		return Undefined(), err
	}
	return Bool(!matches.IsUndefined()), nil
}

// matchNative implements $match().
func matchNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	regex := arg(args, 1)
	limit := arg(args, 2)
	// limit, if specified, must be a non-negative number
	if !limit.IsUndefined() && limit.N < 0 {
		idx := float64(3)
		return Undefined(), &Error{Code: "D3040", Value: limit, Index: &idx}
	}
	result := focus.createSequence()
	if limit.IsUndefined() || limit.N > 0 {
		count := 0
		matches, err := evaluateMatcher(focus, regex, str)
		if err != nil {
			return Undefined(), err
		}
		if !matches.IsUndefined() {
			for !matches.IsUndefined() && (limit.IsUndefined() || float64(count) < limit.N) {
				m := NewObject()
				m.Set("match", matches.O.Get("match"))
				m.Set("index", matches.O.Get("start"))
				m.Set("groups", matches.O.Get("groups"))
				if err := result.Push(Obj(m)); err != nil {
					return Undefined(), err
				}
				matches, err = evaluateMatcher(focus, matches.O.Get("next"), str)
				if err != nil {
					return Undefined(), err
				}
				count++
			}
		}
	}
	return Arr(result), nil
}

// createSequence makes a sequence for the invocation.
func (f *Focus) createSequence() *Array {
	if f.base != nil {
		return f.base.createSequence(Undefined(), false)
	}
	return &Array{Sequence: true}
}

// createSequenceWith makes a sequence holding a value.
func (f *Focus) createSequenceWith(v Value) *Array {
	if f.base != nil {
		return f.base.createSequence(v, true)
	}
	return &Array{Sequence: true, Items: []Value{v}}
}

// replaceNative implements $replace().
func replaceNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	pattern := arg(args, 1)
	if str.IsUndefined() || pattern.IsUndefined() {
		return Undefined(), nil
	}
	replacement := arg(args, 2)
	limit := arg(args, 3)
	// pattern cannot be an empty string
	if pattern.Kind == KindString && pattern.S == "" {
		idx := float64(2)
		return Undefined(), &Error{Code: "D3010", Value: pattern, Index: &idx}
	}
	// limit, if specified, must be a non-negative number
	if !limit.IsUndefined() && limit.N < 0 {
		idx := float64(4)
		return Undefined(), &Error{Code: "D3011", Value: limit, Index: &idx}
	}
	var result strings.Builder
	position := 0
	if limit.IsUndefined() || limit.N > 0 {
		count := 0
		if pattern.Kind == KindString {
			index := jsIndexOf(str.S, pattern.S, position)
			for index != -1 && (limit.IsUndefined() || float64(count) < limit.N) {
				result.WriteString(jsSubstring(str.S, position, index))
				result.WriteString(replacement.S)
				position = index + jsLength(pattern.S)
				count++
				index = jsIndexOf(str.S, pattern.S, position)
			}
			result.WriteString(jsSubstring(str.S, position, jsLength(str.S)))
		} else {
			matches, err := evaluateMatcher(focus, pattern, str)
			if err != nil {
				return Undefined(), err
			}
			if !matches.IsUndefined() {
				for !matches.IsUndefined() && (limit.IsUndefined() || float64(count) < limit.N) {
					start := int(matches.O.Get("start").N)
					result.WriteString(jsSubstring(str.S, position, start))
					replacedWith, err := replaceWith(focus, replacement, matches)
					if err != nil {
						return Undefined(), err
					}
					// check replacedWith is a string
					if replacedWith.Kind != KindString {
						return Undefined(), &Error{Code: "D3012", Value: replacedWith}
					}
					result.WriteString(replacedWith.S)
					position = start + jsLength(matches.O.Get("match").S)
					count++
					matches, err = evaluateMatcher(focus, matches.O.Get("next"), str)
					if err != nil {
						return Undefined(), err
					}
				}
				result.WriteString(jsSubstring(str.S, position, jsLength(str.S)))
			} else {
				result.WriteString(str.S)
			}
		}
	} else {
		result.WriteString(str.S)
	}
	return Str(result.String()), nil
}

// replaceWith computes the replacement for one match, either from a string
// replacement with $n group references or by calling a function.
func replaceWith(focus *Focus, replacement Value, matches Value) (Value, error) {
	if replacement.Kind == KindString {
		return Str(substituteGroups(replacement.S, matches)), nil
	}
	return callFunc(focus, replacement, []Value{matches})
}

// substituteGroups replaces the $n references in a replacement string with
// the matched groups.
func substituteGroups(replacement string, matches Value) string {
	var substitute strings.Builder
	groups := matches.O.Get("groups")
	groupCount := 0
	if groups.IsArray() {
		groupCount = len(groups.A.Items)
	}
	position := 0
	index := jsIndexOf(replacement, "$", position)
	for index != -1 && position < jsLength(replacement) {
		substitute.WriteString(jsSubstring(replacement, position, index))
		position = index + 1
		dollarVal := jsCharAt(replacement, position)
		switch {
		case dollarVal == "$":
			// literal $
			substitute.WriteString("$")
			position++
		case dollarVal == "0":
			substitute.WriteString(matches.O.Get("match").S)
			position++
		default:
			maxDigits := 1
			if groupCount != 0 {
				maxDigits = int(math.Floor(math.Log(float64(groupCount))*math.Log10E)) + 1
			}
			n, ok := jsParseInt(jsSubstring(replacement, position, position+maxDigits))
			if maxDigits > 1 && ok && n > float64(groupCount) {
				n, ok = jsParseInt(jsSubstring(replacement, position, position+maxDigits-1))
			}
			if ok {
				if groupCount > 0 {
					submatch := groups.A.Get(int(n) - 1)
					if !submatch.IsUndefined() {
						substitute.WriteString(submatch.S)
					}
				}
				position += jsLength(jsNumberToString(n))
			} else {
				// not a capture group, treat the $ as literal
				substitute.WriteString("$")
			}
		}
		index = jsIndexOf(replacement, "$", position)
	}
	substitute.WriteString(jsSubstring(replacement, position, jsLength(replacement)))
	return substitute.String()
}

// splitNative implements $split().
func splitNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	separator := arg(args, 1)
	if str.IsUndefined() || separator.IsUndefined() {
		return Undefined(), nil
	}
	limit := arg(args, 2)
	// limit, if specified, must be a non-negative number
	if !limit.IsUndefined() && limit.N < 0 {
		idx := float64(3)
		return Undefined(), &Error{Code: "D3020", Value: limit, Index: &idx}
	}
	var result []Value
	if limit.IsUndefined() || limit.N > 0 {
		if separator.Kind == KindString {
			result = jsSplit(str.S, separator.S, limit)
		} else {
			count := 0
			matches, err := evaluateMatcher(focus, separator, str)
			if err != nil {
				return Undefined(), err
			}
			if !matches.IsUndefined() {
				start := 0
				for !matches.IsUndefined() && (limit.IsUndefined() || float64(count) < limit.N) {
					result = append(result, Str(jsSubstring(str.S, start, int(matches.O.Get("start").N))))
					start = int(matches.O.Get("end").N)
					matches, err = evaluateMatcher(focus, matches.O.Get("next"), str)
					if err != nil {
						return Undefined(), err
					}
					count++
				}
				if limit.IsUndefined() || float64(count) < limit.N {
					result = append(result, Str(jsSubstring(str.S, start, jsLength(str.S))))
				}
			} else {
				result = append(result, Str(str.S))
			}
		}
	}
	return Arr(&Array{Items: result}), nil
}

// jsSplit splits a string the way JavaScript's String.prototype.split does
// with a string separator and a limit.
func jsSplit(str, separator string, limit Value) []Value {
	var out []string
	if separator == "" {
		// an empty separator splits into single code units
		for _, u := range toUnits(str) {
			out = append(out, string(u))
		}
	} else {
		out = strings.Split(str, separator)
	}
	if !limit.IsUndefined() {
		n := int(limit.N)
		if n < len(out) {
			out = out[:n]
		}
	}
	items := make([]Value, len(out))
	for i, s := range out {
		items[i] = Str(s)
	}
	return items
}

// joinNative implements $join().
func joinNative(focus *Focus, args []Value) (Value, error) {
	strs := arg(args, 0)
	if strs.IsUndefined() {
		return Undefined(), nil
	}
	// if separator is not specified, default to empty string
	separator := ""
	if s := arg(args, 1); !s.IsUndefined() {
		separator = s.S
	}
	var parts []string
	if strs.IsArray() {
		for _, item := range strs.A.Items {
			parts = append(parts, jsToString(item))
		}
	}
	return Str(strings.Join(parts, separator)), nil
}

// base64encodeNative implements $base64encode().
func base64encodeNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	// the binary encoding takes the low byte of each code unit
	b := make([]byte, 0, jsLength(str.S))
	for _, u := range toUnits(str.S) {
		b = append(b, byte(u))
	}
	return Str(base64.StdEncoding.EncodeToString(b)), nil
}

// base64decodeNative implements $base64decode().
func base64decodeNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	// the decoding ignores characters that are not part of the alphabet
	b := make([]byte, 0, len(str.S))
	for _, r := range str.S {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9',
			r == '+', r == '/', r == '=':
			b = append(b, byte(r))
		}
	}
	data, err := base64.StdEncoding.DecodeString(string(b))
	if err != nil {
		data = nil
	}
	// the binary encoding maps each byte to the corresponding code unit
	units := make([]rune, len(data))
	for i, bb := range data {
		units[i] = rune(bb)
	}
	return Str(unitsToString(units)), nil
}

// encodeURLComponentNative implements $encodeUrlComponent().
func encodeURLComponentNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	if hasLoneSurrogate(str.S) {
		return Undefined(), &Error{Code: "D3140", Value: str, FunctionName: "encodeUrlComponent"}
	}
	return Str(encodeURIString(str.S, false)), nil
}

// encodeURLNative implements $encodeUrl().
func encodeURLNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	if hasLoneSurrogate(str.S) {
		return Undefined(), &Error{Code: "D3140", Value: str, FunctionName: "encodeUrl"}
	}
	return Str(encodeURIString(str.S, true)), nil
}

// hasLoneSurrogate reports whether the string contains an unpaired surrogate.
// encodeURI and encodeURIComponent throw a URIError for one, and the functions
// turn that into a D3140 error.
func hasLoneSurrogate(s string) bool {
	units := toUnits(s)
	for i := 0; i < len(units); i++ {
		if units[i] >= 0xD800 && units[i] <= 0xDFFF {
			if i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF && units[i] <= 0xDBFF {
				i++ // a complete surrogate pair
				continue
			}
			return true
		}
	}
	return false
}

// decodeURLComponentNative implements $decodeUrlComponent().
func decodeURLComponentNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	s, err := decodeURIString(str.S)
	if err != nil {
		return Undefined(), &Error{Code: "D3140", Value: str, FunctionName: "decodeUrlComponent"}
	}
	return Str(s), nil
}

// decodeURLNative implements $decodeUrl().
func decodeURLNative(focus *Focus, args []Value) (Value, error) {
	str := arg(args, 0)
	if str.IsUndefined() {
		return Undefined(), nil
	}
	s, err := decodeURIString(str.S)
	if err != nil {
		return Undefined(), &Error{Code: "D3140", Value: str, FunctionName: "decodeUrl"}
	}
	return Str(s), nil
}

// urlComponentSafe lists the characters that encodeURIComponent leaves alone.
const urlComponentSafe = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.!~*'()"

// urlSafe adds the reserved characters that encodeURI also leaves alone.
const urlSafe = urlComponentSafe + ";,/?:@&=+$#"

// encodeURIString percent-encodes a string the way encodeURIComponent or
// encodeURI does. Each character is encoded as its UTF-8 bytes.
func encodeURIString(s string, keepReserved bool) string {
	safe := urlComponentSafe
	if keepReserved {
		safe = urlSafe
	}
	var out strings.Builder
	for _, r := range s {
		if strings.ContainsRune(safe, r) {
			out.WriteRune(r)
			continue
		}
		var buf [4]byte
		n := utf8.EncodeRune(buf[:], r)
		for i := 0; i < n; i++ {
			out.WriteByte('%')
			out.WriteString(strings.ToUpper(hexByte(buf[i])))
		}
	}
	return out.String()
}

// hexByte returns the two hex digits of a byte.
func hexByte(b byte) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[b>>4], digits[b&0xf]})
}

// decodeURIString percent-decodes a string the way decodeURIComponent does,
// rejecting sequences that would not decode to valid text.
func decodeURIString(s string) (string, error) {
	bytes := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			bytes = append(bytes, s[i])
			continue
		}
		if i+2 >= len(s) {
			return "", errMalformedURI
		}
		hi, ok1 := hexDigit(s[i+1])
		lo, ok2 := hexDigit(s[i+2])
		if !ok1 || !ok2 {
			return "", errMalformedURI
		}
		bytes = append(bytes, hi<<4|lo)
		i += 2
	}
	// the decoded bytes must be valid UTF-8 without surrogate code points
	units, ok := decodeWTF8Bytes(bytes)
	if !ok {
		return "", errMalformedURI
	}
	return unitsToString(units), nil
}

// errMalformedURI stands in for the URIError that the host runtime raises for
// a malformed percent-encoded sequence.
var errMalformedURI = &Error{Code: "D3140"}

// hexDigit returns the value of a hex digit.
func hexDigit(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// decodeWTF8Bytes decodes UTF-8 bytes into code units, rejecting sequences
// that encode surrogate code points or are otherwise invalid.
func decodeWTF8Bytes(b []byte) ([]rune, bool) {
	var units []rune
	for i := 0; i < len(b); {
		c := b[i]
		switch {
		case c < 0x80:
			units = append(units, rune(c))
			i++
		case c >= 0xC2 && c <= 0xDF && i+1 < len(b):
			units = append(units, rune(c&0x1F)<<6|rune(b[i+1]&0x3F))
			i += 2
		case c >= 0xE0 && c <= 0xEF && i+2 < len(b):
			r := rune(c&0x0F)<<12 | rune(b[i+1]&0x3F)<<6 | rune(b[i+2]&0x3F)
			if r >= 0xD800 && r <= 0xDFFF {
				return nil, false
			}
			units = append(units, r)
			i += 3
		case c >= 0xF0 && c <= 0xF4 && i+3 < len(b):
			r := rune(c&0x07)<<18 | rune(b[i+1]&0x3F)<<12 | rune(b[i+2]&0x3F)<<6 | rune(b[i+3]&0x3F)
			units = append(units, r)
			i += 4
		default:
			return nil, false
		}
	}
	return units, true
}

// numberNative implements $number().
func numberNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	switch {
	case v.Kind == KindNumber:
		return v, nil
	case v.Kind == KindString && decimalLiteralPattern.MatchString(v.S):
		f, _ := jsParseFloat(v.S)
		if !math.IsInf(f, 0) && !math.IsNaN(f) {
			return Num(f), nil
		}
	}
	if v.Kind == KindString && radixLiteralPattern.MatchString(v.S) {
		return Num(parseRadixLiteral(v.S)), nil
	}
	if v.Kind == KindBool {
		if v.B {
			return Num(1), nil
		}
		return Num(0), nil
	}
	idx := float64(1)
	return Undefined(), &Error{Code: "D3030", Value: v, Index: &idx}
}

// decimalLiteralPattern matches the strings that $number() parses as decimal
// literals.
var decimalLiteralPattern = mustCompileRegex(`^-?[0-9]+(\.[0-9]+)?([Ee][-+]?[0-9]+)?$`, "")

// radixLiteralPattern matches the strings that $number() parses as
// hexadecimal, octal or binary literals.
var radixLiteralPattern = mustCompileRegex(`^(0[xX][0-9A-Fa-f]+)|(0[oO][0-7]+)|(0[bB][0-1]+)$`, "")

// parseRadixLiteral parses a 0x, 0o or 0b literal the way JavaScript's Number()
// does.
func parseRadixLiteral(s string) float64 {
	base := 0
	switch s[1] {
	case 'x', 'X':
		base = 16
	case 'o', 'O':
		base = 8
	case 'b', 'B':
		base = 2
	}
	n := 0.0
	for _, d := range s[2:] {
		var v float64
		switch {
		case d >= '0' && d <= '9':
			v = float64(d - '0')
		case d >= 'a' && d <= 'f':
			v = float64(d-'a') + 10
		case d >= 'A' && d <= 'F':
			v = float64(d-'A') + 10
		}
		n = n*float64(base) + v
	}
	return n
}

// floorNative implements $floor().
func floorNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	return Num(math.Floor(v.N)), nil
}

// ceilNative implements $ceil().
func ceilNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	return Num(math.Ceil(v.N)), nil
}

// roundNative implements $round().
func roundNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	precision := arg(args, 1)
	if !precision.IsUndefined() && precision.N != 0 {
		return Num(jsRoundWithPrecision(v.N, int(precision.N))), nil
	}
	return Num(jsRoundHalfEven(v.N)), nil
}

// jsRoundHalfEven rounds a number to the nearest integer, with halves going
// to the even neighbour, and normalises negative zero.
func jsRoundHalfEven(arg float64) float64 {
	result := jsMathRound(arg)
	diff := result - arg
	if math.Abs(diff) == 0.5 && math.Abs(jsRemainder(result, 2)) == 1 {
		// rounded the wrong way - adjust to nearest even number
		result = result - 1
	}
	if result == 0 && math.Signbit(result) {
		// JSON doesn't do -0
		result = 0
	}
	return result
}

// jsMathRound implements JavaScript's Math.round, which rounds halves towards
// positive infinity.
func jsMathRound(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return v
	}
	return math.Floor(v + 0.5)
}

// sumNative implements $sum().
func sumNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	total := 0.0
	for _, item := range v.A.Items {
		total += item.N
	}
	return Num(total), nil
}

// countNative implements $count().
func countNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Num(0), nil
	}
	return Num(float64(len(v.A.Items))), nil
}

// maxNative implements $max().
func maxNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() || len(v.A.Items) == 0 {
		return Undefined(), nil
	}
	result := v.A.Items[0].N
	for _, item := range v.A.Items {
		if jsGreaterThan(item.N, result) {
			result = item.N
		}
	}
	return Num(result), nil
}

// minNative implements $min().
func minNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() || len(v.A.Items) == 0 {
		return Undefined(), nil
	}
	result := v.A.Items[0].N
	for _, item := range v.A.Items {
		if jsLessThanNumber(item.N, result) {
			result = item.N
		}
	}
	return Num(result), nil
}

// jsGreaterThan implements Math.max's comparison.
func jsGreaterThan(a, b float64) bool {
	if math.IsNaN(a) || math.IsNaN(b) {
		return false
	}
	return a > b
}

// jsLessThanNumber implements Math.min's comparison.
func jsLessThanNumber(a, b float64) bool {
	if math.IsNaN(a) || math.IsNaN(b) {
		return false
	}
	return a < b
}

// averageNative implements $average().
func averageNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() || len(v.A.Items) == 0 {
		return Undefined(), nil
	}
	total := 0.0
	for _, item := range v.A.Items {
		total += item.N
	}
	return Num(total / float64(len(v.A.Items))), nil
}

// hofFuncArgs builds the arguments for a higher order function's callback,
// supplying the position and the whole structure only when the function can
// take them.
func hofFuncArgs(fn Value, arg1, arg2, arg3 Value) []Value {
	funcArgs := []Value{arg1}
	// the other two are optional - only supply it if the function can take it
	length := getFunctionArity(fn)
	if length >= 2 {
		funcArgs = append(funcArgs, arg2)
	}
	if length >= 3 {
		funcArgs = append(funcArgs, arg3)
	}
	return funcArgs
}

// mapNative implements $map().
func mapNative(focus *Focus, args []Value) (Value, error) {
	arr := arg(args, 0)
	if arr.IsUndefined() {
		return Undefined(), nil
	}
	fn := arg(args, 1)
	result := focus.createSequence()
	// do the map - iterate over the arrays, and invoke func
	for i := 0; i < len(arr.A.Items); i++ {
		funcArgs := hofFuncArgs(fn, arr.A.Get(i), Num(float64(i)), arr)
		// invoke func
		res, err := callFunc(focus, fn, funcArgs)
		if err != nil {
			return Undefined(), err
		}
		if !res.IsUndefined() {
			if err := result.Push(res); err != nil {
				return Undefined(), err
			}
		}
	}
	return Arr(result), nil
}

// filterNative implements $filter().
func filterNative(focus *Focus, args []Value) (Value, error) {
	arr := arg(args, 0)
	if arr.IsUndefined() {
		return Undefined(), nil
	}
	fn := arg(args, 1)
	result := focus.createSequence()
	for i := 0; i < len(arr.A.Items); i++ {
		entry := arr.A.Get(i)
		funcArgs := hofFuncArgs(fn, entry, Num(float64(i)), arr)
		// invoke func
		res, err := callFunc(focus, fn, funcArgs)
		if err != nil {
			return Undefined(), err
		}
		b, err := fnBoolean(res)
		if err != nil {
			return Undefined(), err
		}
		if b {
			if err := result.Push(entry); err != nil {
				return Undefined(), err
			}
		}
	}
	return Arr(result), nil
}

// singleNative implements $single().
func singleNative(focus *Focus, args []Value) (Value, error) {
	arr := arg(args, 0)
	if arr.IsUndefined() {
		return Undefined(), nil
	}
	fn := arg(args, 1)
	hasFoundMatch := false
	var result Value
	for i := 0; i < len(arr.A.Items); i++ {
		entry := arr.A.Get(i)
		positiveResult := true
		if !fn.IsUndefined() {
			funcArgs := hofFuncArgs(fn, entry, Num(float64(i)), arr)
			// invoke func
			res, err := callFunc(focus, fn, funcArgs)
			if err != nil {
				return Undefined(), err
			}
			b, err := fnBoolean(res)
			if err != nil {
				return Undefined(), err
			}
			positiveResult = b
		}
		if positiveResult {
			if !hasFoundMatch {
				result = entry
				hasFoundMatch = true
			} else {
				idx := float64(i)
				return Undefined(), &Error{Code: "D3138", Index: &idx}
			}
		}
	}
	if !hasFoundMatch {
		return Undefined(), &Error{Code: "D3139"}
	}
	return result, nil
}

// zipNative implements $zip().
func zipNative(focus *Focus, args []Value) (Value, error) {
	// this can take a variable number of arguments
	// length of the shortest array
	length := math.MaxFloat64
	for _, arg := range args {
		if arg.IsArray() {
			if float64(len(arg.A.Items)) < length {
				length = float64(len(arg.A.Items))
			}
		} else {
			length = 0
			break
		}
	}
	if length == math.MaxFloat64 {
		length = 0
	}
	result := &Array{}
	for i := 0; i < int(length); i++ {
		tuple := &Array{}
		for _, arg := range args {
			tuple.Items = append(tuple.Items, arg.A.Get(i))
		}
		result.Items = append(result.Items, Arr(tuple))
	}
	return Arr(result), nil
}

// foldLeftNative implements $reduce().
func foldLeftNative(focus *Focus, args []Value) (Value, error) {
	sequence := arg(args, 0)
	if sequence.IsUndefined() {
		return Undefined(), nil
	}
	fn := arg(args, 1)
	init := arg(args, 2)
	arity := getFunctionArity(fn)
	if arity < 2 {
		idx := float64(1)
		return Undefined(), &Error{Code: "D3050", Index: &idx}
	}
	var result Value
	index := 0
	if init.IsUndefined() && len(sequence.A.Items) > 0 {
		result = sequence.A.Get(0)
		index = 1
	} else {
		result = init
	}
	for index < len(sequence.A.Items) {
		funcArgs := []Value{result, sequence.A.Get(index)}
		if arity >= 3 {
			funcArgs = append(funcArgs, Num(float64(index)))
		}
		if arity >= 4 {
			funcArgs = append(funcArgs, sequence)
		}
		res, err := callFunc(focus, fn, funcArgs)
		if err != nil {
			return Undefined(), err
		}
		result = res
		index++
	}
	return result, nil
}

// keysNative implements $keys().
func keysNative(focus *Focus, args []Value) (Value, error) {
	return collectKeys(focus, arg(args, 0))
}

// collectKeys is the recursive body of $keys().
func collectKeys(focus *Focus, v Value) (Value, error) {
	result := focus.createSequence()
	if v.IsArray() {
		// merge the keys of all of the items in the array
		merge := NewObject()
		for i := 0; i < len(v.A.Items); i++ {
			allKeys, err := collectKeys(focus, v.A.Get(i))
			if err != nil {
				return Undefined(), err
			}
			if allKeys.IsArray() {
				for _, key := range allKeys.A.Items {
					merge.Set(key.S, Bool(true))
				}
			}
		}
		res, err := collectKeys(focus, Obj(merge))
		if err != nil {
			return Undefined(), err
		}
		return res, nil
	}
	if !v.IsNull() && isJSObject(v) && !isFunction(v) {
		for _, key := range valueKeys(v) {
			if err := result.Push(Str(key)); err != nil {
				return Undefined(), err
			}
		}
	}
	return Arr(result), nil
}

// lookupNative implements $lookup().
func lookupNative(focus *Focus, args []Value) (Value, error) {
	return fnLookup(focus, arg(args, 0), arg(args, 1))
}

// fnLookup looks up a key in an input, recursing into arrays.
func fnLookup(focus *Focus, input Value, key Value) (Value, error) {
	var result Value
	if input.IsArray() {
		result = Arr(focus.createSequence())
		for i := 0; i < len(input.A.Items); i++ {
			res, err := fnLookup(focus, input.A.Get(i), key)
			if err != nil {
				return Undefined(), err
			}
			if !res.IsUndefined() {
				if res.IsArray() {
					for _, val := range res.A.Items {
						if err := result.A.Push(val); err != nil {
							return Undefined(), err
						}
					}
				} else {
					if err := result.A.Push(res); err != nil {
						return Undefined(), err
					}
				}
			}
		}
	} else if input.Kind == KindObject && !input.IsNull() && input.O.Has(key.S) && !isFunction(input) {
		result = input.O.Get(key.S)
	}
	return result, nil
}

// appendNative implements $append().
func appendNative(focus *Focus, args []Value) (Value, error) {
	arg1 := arg(args, 0)
	arg2 := arg(args, 1)
	return fnAppend(focus, arg1, arg2)
}

// fnAppend appends the second argument to the first.
func fnAppend(focus *Focus, arg1, arg2 Value) (Value, error) {
	// disregard undefined args
	if arg1.IsUndefined() {
		return arg2, nil
	}
	if arg2.IsUndefined() {
		return arg1, nil
	}
	// if either argument is not an array, make it so
	if !arg1.IsArray() {
		arg1 = Arr(focus.createSequenceWith(arg1))
	}
	if !arg2.IsArray() {
		arg2 = Arr(&Array{Items: []Value{arg2}})
	}
	size := len(arg1.A.Items) + len(arg2.A.Items)
	if focus != nil && focus.Options != nil && focus.Options.Sequence > 0 && size > focus.Options.Sequence {
		return Undefined(), &Error{Code: "D2015", Value: Num(float64(size))}
	}
	items := make([]Value, 0, size)
	items = append(items, arg1.A.Items...)
	items = append(items, arg2.A.Items...)
	return Arr(&Array{Items: items}), nil
}

// existsNative implements $exists().
func existsNative(focus *Focus, args []Value) (Value, error) {
	return Bool(!arg(args, 0).IsUndefined()), nil
}

// spreadNative implements $spread().
func spreadNative(focus *Focus, args []Value) (Value, error) {
	return fnSpread(focus, arg(args, 0))
}

// fnSpread splits an object into an array of single-property objects.
func fnSpread(focus *Focus, v Value) (Value, error) {
	result := focus.createSequence()
	if v.IsArray() {
		// spread all of the items in the array
		for i := 0; i < len(v.A.Items); i++ {
			spread, err := fnSpread(focus, v.A.Get(i))
			if err != nil {
				return Undefined(), err
			}
			res, err := fnAppend(focus, Arr(result), spread)
			if err != nil {
				return Undefined(), err
			}
			result = res.A
		}
		return Arr(result), nil
	}
	if !v.IsNull() && isJSObject(v) && !isLambda(v) {
		for _, key := range valueKeys(v) {
			obj := NewObject()
			obj.Set(key, valueGet(v, key))
			if err := result.Push(Obj(obj)); err != nil {
				return Undefined(), err
			}
		}
		return Arr(result), nil
	}
	return v, nil
}

// valueGet returns the value of a property of an object or array value.
func valueGet(v Value, key string) Value {
	switch v.Kind {
	case KindObject:
		return v.O.Get(key)
	case KindArray:
		idx, ok := atoi(key)
		if !ok {
			return Undefined()
		}
		return v.A.Get(idx)
	}
	return Undefined()
}

// mergeNative implements $merge().
func mergeNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	result := NewObject()
	for _, obj := range v.A.Items {
		for _, prop := range valueKeys(obj) {
			result.Set(prop, valueGet(obj, prop))
		}
	}
	return Obj(result), nil
}

// reverseNative implements $reverse().
func reverseNative(focus *Focus, args []Value) (Value, error) {
	arr := arg(args, 0)
	if arr.IsUndefined() {
		return Undefined(), nil
	}
	if len(arr.A.Items) <= 1 {
		return arr, nil
	}
	length := len(arr.A.Items)
	result := make([]Value, length)
	for i := 0; i < length; i++ {
		result[length-i-1] = arr.A.Get(i)
	}
	return Arr(&Array{Items: result}), nil
}

// eachNative implements $each().
func eachNative(focus *Focus, args []Value) (Value, error) {
	obj := arg(args, 0)
	fn := arg(args, 1)
	result := focus.createSequence()
	for _, key := range valueKeys(obj) {
		funcArgs := hofFuncArgs(fn, valueGet(obj, key), Str(key), obj)
		// invoke func
		val, err := callFunc(focus, fn, funcArgs)
		if err != nil {
			return Undefined(), err
		}
		if !val.IsUndefined() {
			if err := result.Push(val); err != nil {
				return Undefined(), err
			}
		}
	}
	return Arr(result), nil
}

// errorNative implements $error().
func errorNative(focus *Focus, args []Value) (Value, error) {
	message := arg(args, 0)
	msg := "$error() function evaluated"
	if !message.IsUndefined() && message.S != "" {
		msg = message.S
	}
	return Undefined(), &Error{Code: "D3137", Message: strPtr(msg)}
}

// assertNative implements $assert().
func assertNative(focus *Focus, args []Value) (Value, error) {
	condition := arg(args, 0)
	message := arg(args, 1)
	if !fnBooleanPlain(condition) {
		msg := "$assert() statement failed"
		if !message.IsUndefined() && message.S != "" {
			msg = message.S
		}
		return Undefined(), &Error{Code: "D3141", Message: strPtr(msg)}
	}
	return Undefined(), nil
}

// typeNative implements $type().
func typeNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	if v.IsNull() {
		return Str("null"), nil
	}
	if v.Kind == KindNumber {
		ok, err := isNumeric(v)
		if err != nil {
			return Undefined(), err
		}
		if ok {
			return Str("number"), nil
		}
		return Undefined(), err
	}
	switch {
	case v.Kind == KindString:
		return Str("string"), nil
	case v.Kind == KindBool:
		return Str("boolean"), nil
	case v.IsArray():
		return Str("array"), nil
	case isFunction(v):
		return Str("function"), nil
	}
	return Str("object"), nil
}

// sortNative implements $sort().
func sortNative(focus *Focus, args []Value) (Value, error) {
	arr := arg(args, 0)
	if arr.IsUndefined() {
		return Undefined(), nil
	}
	if len(arr.A.Items) <= 1 {
		return arr, nil
	}
	comparator := arg(args, 1)
	var comp func(a, b Value) (bool, error)
	if comparator.IsUndefined() {
		// inject a default comparator - only works for numeric or string arrays
		nums, err := isArrayOfNumbers(arr)
		if err != nil {
			return Undefined(), err
		}
		if !nums && !isArrayOfStrings(arr) {
			idx := float64(1)
			return Undefined(), &Error{Code: "D3070", Index: &idx}
		}
		comp = func(a, b Value) (bool, error) {
			return jsLessThan(b, a), nil
		}
	} else {
		// for internal usage of functionSort (i.e. order-by syntax)
		comp = func(a, b Value) (bool, error) {
			res, err := callFunc(focus, comparator, []Value{a, b})
			if err != nil {
				return false, err
			}
			swap, err := boolize(res)
			if err != nil {
				return false, err
			}
			return swap, nil
		}
	}
	sorted, err := mergeSortWithError(arr.A.Items, comp)
	if err != nil {
		return Undefined(), err
	}
	return Arr(&Array{Items: sorted}), nil
}

// shuffleNative implements $shuffle(); its result is not reproducible.
func shuffleNative(focus *Focus, args []Value) (Value, error) {
	arr := arg(args, 0)
	if arr.IsUndefined() {
		return Undefined(), nil
	}
	if len(arr.A.Items) <= 1 {
		return arr, nil
	}
	// shuffle using the 'inside-out' variant of the Fisher-Yates algorithm
	result := make([]Value, len(arr.A.Items))
	for i := 0; i < len(arr.A.Items); i++ {
		j := int(math.Floor(nextRandom() * float64(i+1)))
		if i != j {
			result[i] = result[j]
		}
		result[j] = arr.A.Get(i)
	}
	return Arr(&Array{Items: result}), nil
}

// distinctNative implements $distinct().
func distinctNative(focus *Focus, args []Value) (Value, error) {
	arr := arg(args, 0)
	if arr.IsUndefined() {
		return Undefined(), nil
	}
	if !arr.IsArray() || len(arr.A.Items) <= 1 {
		return arr, nil
	}
	var results *Array
	if isSequence(arr) {
		results = focus.createSequence()
	} else {
		results = &Array{}
	}
	for ii := 0; ii < len(arr.A.Items); ii++ {
		value := arr.A.Get(ii)
		// is this value already in the result sequence?
		includes := false
		for jj := 0; jj < len(results.Items); jj++ {
			if isDeepEqual(value, results.Get(jj)) {
				includes = true
				break
			}
		}
		if !includes {
			if err := results.Push(value); err != nil {
				return Undefined(), err
			}
		}
	}
	return Arr(results), nil
}

// siftNative implements $sift().
func siftNative(focus *Focus, args []Value) (Value, error) {
	obj := arg(args, 0)
	fn := arg(args, 1)
	result := NewObject()
	for _, item := range valueKeys(obj) {
		entry := valueGet(obj, item)
		funcArgs := hofFuncArgs(fn, entry, Str(item), obj)
		// invoke func
		res, err := callFunc(focus, fn, funcArgs)
		if err != nil {
			return Undefined(), err
		}
		b, err := fnBoolean(res)
		if err != nil {
			return Undefined(), err
		}
		if b {
			result.Set(item, entry)
		}
	}
	// empty objects should be changed to undefined
	if len(result.Keys()) == 0 {
		return Undefined(), nil
	}
	return Obj(result), nil
}

// evalNative implements $eval().
func evalNative(focus *Focus, args []Value) (Value, error) {
	expr := arg(args, 0)
	if expr.IsUndefined() {
		return Undefined(), nil
	}
	input := focus.Input
	if a := arg(args, 1); !a.IsUndefined() {
		input = a
	}
	if input.IsArray() && !isSequence(input) {
		input = Arr(focus.createSequenceWith(input))
	}
	ast, _, err := parse(expr.S, false)
	if err != nil {
		return Undefined(), &Error{Code: "D3120", Value: Str(errorText(err)), Wrapped: asJSONataError(err)}
	}
	result, err := evaluateNode(ast, input, focus.Environment)
	if err != nil {
		return Undefined(), &Error{Code: "D3121", Value: Str(errorText(err)), Wrapped: asJSONataError(err)}
	}
	return result, nil
}

// errorText returns the message that the reference implementation would read
// from the error.
func errorText(err error) string {
	if jerr, ok := err.(*Error); ok {
		return jerr.Error()
	}
	return err.Error()
}

// asJSONataError returns the error as a JSONata error, or nil when it is not
// one.
func asJSONataError(err error) *Error {
	if jerr, ok := err.(*Error); ok {
		return jerr
	}
	return nil
}

// cloneNative implements $clone().
func cloneNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	s, _, err := stringifyLanguage(v)
	if err != nil {
		return Undefined(), err
	}
	parsed, ok := jsonParse(s)
	if !ok {
		return Undefined(), &hostError{err: &Error{Code: "D3110", Value: Str(s)}}
	}
	return parsed, nil
}

// formatNumberNative implements $formatNumber().
func formatNumberNative(focus *Focus, args []Value) (Value, error) {
	value := arg(args, 0)
	if value.IsUndefined() {
		return Undefined(), nil
	}
	picture := arg(args, 1)
	options := arg(args, 2)
	s, err := formatNumber(value.N, picture.S, options)
	if err != nil {
		return Undefined(), err
	}
	return Str(s), nil
}

// formatBaseNative implements $formatBase().
func formatBaseNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	radix := arg(args, 1)
	value := jsRoundHalfEven(v.N)
	if radix.IsUndefined() {
		radix = Num(10)
	} else {
		radix = Num(jsRoundHalfEven(radix.N))
	}
	if radix.N < 2 || radix.N > 36 {
		return Undefined(), &Error{Code: "D3100", Value: radix}
	}
	return Str(jsNumberToStringRadix(value, int(radix.N))), nil
}

// formatIntegerNative implements $formatInteger().
func formatIntegerNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	picture := arg(args, 1)
	s, err := formatInteger(v.N, picture.S)
	if err != nil {
		return Undefined(), err
	}
	return Str(s), nil
}

// parseIntegerNative implements $parseInteger().
func parseIntegerNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	picture := arg(args, 1)
	format, err := analyseIntegerPicture(picture.S)
	if err != nil {
		return Undefined(), err
	}
	n, err := parseIntegerFormat(v.S, format)
	if err != nil {
		return Undefined(), err
	}
	return Num(n), nil
}

// toMillisNative implements $toMillis().
func toMillisNative(focus *Focus, args []Value) (Value, error) {
	timestamp := arg(args, 0)
	if timestamp.IsUndefined() {
		return Undefined(), nil
	}
	picture := arg(args, 1)
	if picture.IsUndefined() {
		if !iso8601Pattern.MatchString(timestamp.S) {
			return Undefined(), &Error{Code: "D3110", Value: timestamp}
		}
		return Num(jsDateParse(timestamp.S)), nil
	}
	return parseDateTime(focus, timestamp.S, picture.S)
}

// fromMillisNative implements $fromMillis().
func fromMillisNative(focus *Focus, args []Value) (Value, error) {
	millis := arg(args, 0)
	if millis.IsUndefined() {
		return Undefined(), nil
	}
	s, err := formatDateTime(millis.N, arg(args, 1), arg(args, 2))
	if err != nil {
		return Undefined(), err
	}
	return Str(s), nil
}

// iso8601Pattern matches the timestamps that $toMillis() accepts by default.
var iso8601Pattern = mustCompileRegex(`^\d{4}(-[01]\d)?(-[0-3]\d)?(T[0-2]\d:[0-5]\d:[0-5]\d)?(\.\d+)?([+-][0-2]\d:?[0-5]\d|Z)?$`, "")

// staticEnvironmentFn builds the environment that holds the built-in
// functions. It is called once.
func staticEnvironmentFn() *Frame {
	frame := createFrame(nil)
	for _, fn := range []*Func{
		defineNative("sum", []string{"args"}, 1, "<a<n>:n>", sumNative),
		defineNative("count", []string{"args"}, 1, "<a:n>", countNative),
		defineNative("max", []string{"args"}, 1, "<a<n>:n>", maxNative),
		defineNative("min", []string{"args"}, 1, "<a<n>:n>", minNative),
		defineNative("average", []string{"args"}, 1, "<a<n>:n>", averageNative),
		defineNative("string", []string{"arg", "prettify = false"}, 1, "<x-b?:s>", stringNative),
		defineNative("substring", []string{"str", "start", "length"}, 3, "<s-nn?:s>", substringNative),
		defineNative("substringBefore", []string{"str", "chars"}, 2, "<s-s:s>", substringBeforeNative),
		defineNative("substringAfter", []string{"str", "chars"}, 2, "<s-s:s>", substringAfterNative),
		defineNative("lowercase", []string{"str"}, 1, "<s-:s>", lowercaseNative),
		defineNative("uppercase", []string{"str"}, 1, "<s-:s>", uppercaseNative),
		defineNative("length", []string{"str"}, 1, "<s-:n>", lengthNative),
		defineNative("trim", []string{"str"}, 1, "<s-:s>", trimNative),
		defineNative("pad", []string{"str", "width", "char"}, 3, "<s-ns?:s>", padNative),
		defineNative("match", []string{"str", "regex", "limit"}, 3, "<s-f<s:o>n?:a<o>>", matchNative),
		defineNative("contains", []string{"str", "token"}, 2, "<s-(sf):b>", containsNative),
		defineNative("replace", []string{"str", "pattern", "replacement", "limit"}, 4, "<s-(sf)(sf)n?:s>", replaceNative),
		defineNative("split", []string{"str", "separator", "limit"}, 3, "<s-(sf)n?:a<s>>", splitNative),
		defineNative("join", []string{"strs", "separator"}, 2, "<a<s>s?:s>", joinNative),
		defineNative("formatNumber", []string{"value", "picture", "options"}, 3, "<n-so?:s>", formatNumberNative),
		defineNative("formatBase", []string{"value", "radix"}, 2, "<n-n?:s>", formatBaseNative),
		defineNative("number", []string{"arg"}, 1, "<(nsb)-:n>", numberNative),
		defineNative("floor", []string{"arg"}, 1, "<n-:n>", floorNative),
		defineNative("ceil", []string{"arg"}, 1, "<n-:n>", ceilNative),
		defineNative("round", []string{"arg", "precision"}, 2, "<n-n?:n>", roundNative),
		defineNative("abs", []string{"arg"}, 1, "<n-:n>", absNative),
		defineNative("sqrt", []string{"arg"}, 1, "<n-:n>", sqrtNative),
		defineNative("power", []string{"arg", "exp"}, 2, "<n-n:n>", powerNative),
		defineNative("random", []string{""}, 0, "<:n>", randomNative),
		defineNative("boolean", []string{"arg"}, 1, "<x-:b>", booleanNative),
		defineNative("not", []string{"arg"}, 1, "<x-:b>", notNative),
		defineNative("map", []string{"arr", "func"}, 2, "<af>", mapNative),
		defineNative("zip", []string{""}, 0, "<a+>", zipNative),
		defineNative("filter", []string{"arr", "func"}, 2, "<af>", filterNative),
		defineNative("single", []string{"arr", "func"}, 2, "<af?>", singleNative),
		defineNative("reduce", []string{"sequence", "func", "init"}, 3, "<afj?:j>", foldLeftNative),
		defineNative("sift", []string{"arg", "func"}, 2, "<o-f?:o>", siftNative),
		defineNative("keys", []string{"arg"}, 1, "<x-:a<s>>", keysNative),
		defineNative("lookup", []string{"input", "key"}, 2, "<x-s:x>", lookupNative),
		defineNative("append", []string{"arg1", "arg2"}, 2, "<xx:a>", appendNative),
		defineNative("exists", []string{"arg"}, 1, "<x:b>", existsNative),
		defineNative("spread", []string{"arg"}, 1, "<x-:a<o>>", spreadNative),
		defineNative("merge", []string{"arg"}, 1, "<a<o>:o>", mergeNative),
		defineNative("reverse", []string{"arr"}, 1, "<a:a>", reverseNative),
		defineNative("each", []string{"obj", "func"}, 2, "<o-f:a>", eachNative),
		defineNative("error", []string{"message"}, 1, "<s?:x>", errorNative),
		defineNative("assert", []string{"condition", "message"}, 2, "<bs?:x>", assertNative),
		defineNative("type", []string{"value"}, 1, "<x:s>", typeNative),
		defineNative("sort", []string{"arr", "comparator"}, 2, "<af?:a>", sortNative),
		defineNative("shuffle", []string{"arr"}, 1, "<a:a>", shuffleNative),
		defineNative("distinct", []string{"arr"}, 1, "<x:x>", distinctNative),
		defineNative("base64encode", []string{"str"}, 1, "<s-:s>", base64encodeNative),
		defineNative("base64decode", []string{"str"}, 1, "<s-:s>", base64decodeNative),
		defineNative("encodeUrlComponent", []string{"str"}, 1, "<s-:s>", encodeURLComponentNative),
		defineNative("encodeUrl", []string{"str"}, 1, "<s-:s>", encodeURLNative),
		defineNative("decodeUrlComponent", []string{"str"}, 1, "<s-:s>", decodeURLComponentNative),
		defineNative("decodeUrl", []string{"str"}, 1, "<s-:s>", decodeURLNative),
		defineNative("eval", []string{"expr", "focus"}, 2, "<sx?:x>", evalNative),
		defineNative("toMillis", []string{"timestamp", "picture"}, 2, "<s-s?:n>", toMillisNative),
		defineNative("fromMillis", []string{"millis", "picture", "timezone"}, 3, "<n-s?s?:s>", fromMillisNative),
		defineNative("formatInteger", []string{"value", "picture"}, 2, "<n-s:s>", formatIntegerNative),
		defineNative("parseInteger", []string{"value", "picture"}, 2, "<s-s:n>", parseIntegerNative),
		defineNative("clone", []string{"arg"}, 1, "<(oa)-:o>", cloneNative),
	} {
		frame.bind(fn.Native.Name, FuncVal(fn))
	}
	return frame
}

// staticEnv is the environment that holds the built-in functions.
var staticEnv = staticEnvironmentFn()

// staticEnvironment returns the static environment.
func staticEnvironment() *Frame {
	return staticEnv
}

// jsRoundWithPrecision rounds a value to a number of decimal places, shifting
// the decimal point through a string to avoid floating point error.
func jsRoundWithPrecision(arg float64, precision int) float64 {
	// shift the decimal place
	shifted := shiftExponent(arg, precision)
	result := jsRoundHalfEven(shifted)
	// shift back
	return shiftBack(result, precision)
}

// shiftExponent multiplies a value by 10^precision the way the reference
// implementation does, by editing the exponent of its string form.
func shiftExponent(v float64, precision int) float64 {
	parts := strings.Split(jsNumberToString(v), "e")
	exp := precision
	if len(parts) > 1 {
		e, _ := jsParseInt(parts[1])
		exp = int(e) + precision
	}
	f, _ := jsParseFloat(parts[0] + "e" + itoa(exp))
	return f
}

// shiftBack divides by 10^precision the same way.
func shiftBack(v float64, precision int) float64 {
	parts := strings.Split(jsNumberToString(v), "e")
	exp := -precision
	if len(parts) > 1 {
		e, _ := jsParseInt(parts[1])
		exp = int(e) - precision
	}
	f, _ := jsParseFloat(parts[0] + "e" + itoa(exp))
	return f
}

// absNative implements $abs().
func absNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	return Num(math.Abs(v.N)), nil
}

// sqrtNative implements $sqrt().
func sqrtNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	if v.N < 0 {
		idx := float64(1)
		return Undefined(), &Error{Code: "D3060", Value: v, Index: &idx}
	}
	return Num(math.Sqrt(v.N)), nil
}

// powerNative implements $power().
func powerNative(focus *Focus, args []Value) (Value, error) {
	v := arg(args, 0)
	exp := arg(args, 1)
	if v.IsUndefined() {
		return Undefined(), nil
	}
	result := math.Pow(v.N, exp.N)
	if math.IsInf(result, 0) || math.IsNaN(result) {
		idx := float64(1)
		return Undefined(), &Error{Code: "D3061", Value: v, Exp: exp, Index: &idx}
	}
	return Num(result), nil
}

// randomNative implements $random(); its result is not reproducible.
func randomNative(focus *Focus, args []Value) (Value, error) {
	return Num(nextRandom()), nil
}
