package twig

import (
	"math"
	"sort"
	"strings"
)

type filterFn func(st *parseState, value jsValue, params jsValue) jsValue

var filters map[string]filterFn

// applyFilter mirrors Twig.filter.
func applyFilter(st *parseState, name string, value jsValue, params jsValue) jsValue {
	fn, ok := filters[name]
	if !ok {
		throwTwig("Unable to find filter " + name)
	}
	return fn(st, value, params)
}

// pArr returns the parameter array, or nil when there are no parameters.
func pArr(params jsValue) *jsArr {
	a, _ := params.(*jsArr)
	return a
}

// pLen returns the number of parameters, or -1 when `params.length` would be
// undefined.
func pLen(params jsValue) int {
	if a := pArr(params); a != nil {
		return a.Len()
	}
	return -1
}

// pAt returns the parameter at index i.
func pAt(params jsValue, i int) jsValue {
	if a := pArr(params); a != nil {
		return a.At(i)
	}
	return undefined
}

func init() {
	filters = map[string]filterFn{
		"upper": func(st *parseState, value jsValue, params jsValue) jsValue {
			s, ok := value.(string)
			if !ok {
				return value
			}
			return jsToUpperCase(s)
		},
		"lower": func(st *parseState, value jsValue, params jsValue) jsValue {
			s, ok := value.(string)
			if !ok {
				return value
			}
			return jsToLowerCase(s)
		},
		"capitalize": func(st *parseState, value jsValue, params jsValue) jsValue {
			s, ok := value.(string)
			if !ok {
				return value
			}
			lower := jsToLowerCase(s)
			return jsToUpperCase(utf16Slice(s, 0, 1)) + utf16Slice(lower, 1, utf16Len(lower))
		},
		"title": func(st *parseState, value jsValue, params jsValue) jsValue {
			s, ok := value.(string)
			if !ok {
				return value
			}
			return titleCase(jsToLowerCase(s))
		},
		"length": filterLength,

		"reverse":    filterReverse,
		"sort":       filterSort,
		"keys":       filterKeys,
		"url_encode": filterURLEncode,
		"join":       filterJoin,
		"default": func(st *parseState, value jsValue, params jsValue) jsValue {
			if pLen(params) > 1 {
				throwTwig("default filter expects one argument")
			}
			if isNullish(value) || isEmptyString(value) {
				return pAt(params, 0)
			}
			return value
		},
		"json_encode": func(st *parseState, value jsValue, params jsValue) jsValue {
			return jsonEncode(value)
		},
		"merge":       filterMerge,
		"date":        filterDate,
		"date_modify": filterDateModify,
		"replace":     filterReplace,
		"format": func(st *parseState, value jsValue, params jsValue) jsValue {
			if isNullish(value) || isEmptyString(value) {
				return undefined
			}
			return vsprintf(value, params)
		},
		"striptags": func(st *parseState, value jsValue, params jsValue) jsValue {
			if isNullish(value) {
				return undefined
			}
			return stripTags(value, params)
		},
		"escape": func(st *parseState, value jsValue, params jsValue) jsValue {
			return filterEscape(st, value, paramsSlice(params))
		},
		"e": func(st *parseState, value jsValue, params jsValue) jsValue {
			return filterEscape(st, value, paramsSlice(params))
		},
		"nl2br":         filterNl2br,
		"number_format": filterNumberFormat,
		"trim":          filterTrim,
		"truncate":      filterTruncate,
		"slice":         filterSlice,
		"abs": func(st *parseState, value jsValue, params jsValue) jsValue {
			if isNullish(value) {
				return undefined
			}
			return math.Abs(toNumber(value))
		},
		"first": filterFirst,
		"split": filterSplit,
		"last":  filterLast,
		"raw": func(st *parseState, value jsValue, params jsValue) jsValue {
			if !truthy(value) {
				return markup("", nil)
			}
			switch value.(type) {
			case string:
				return markup(value, nil)
			case float64, bool:
				// The markup constructor returns the value unchanged, and
				// since a primitive cannot be the result of `new`, the fresh
				// empty object is used instead.
				return newObj()
			}
			return value
		},
		"batch": filterBatch,
		"round": filterRound,
		"spaceless": func(st *parseState, value jsValue, params jsValue) jsValue {
			return trimJSWhitespace(removeSpaceBetweenTags(requireReplace(value, "value")))
		},
	}
}

// requireReplace reads the string of a value that the original calls replace
// on, failing the way the runtime does for values without the method.
func requireReplace(v jsValue, name string) string {
	switch v.(type) {
	case nil:
		panic(typeError("Cannot read properties of null (reading 'replace')"))
	case undefinedT:
		panic(typeError("Cannot read properties of undefined (reading 'replace')"))
	}
	if s, ok := stringValue(v); ok {
		return s
	}
	panic(typeError(name + ".replace is not a function"))
}

func paramsSlice(params jsValue) []jsValue {
	if a := pArr(params); a != nil {
		return a.items
	}
	return nil
}

func isEmptyString(v jsValue) bool {
	s, ok := v.(string)
	return ok && s == ""
}

// titleCase upper cases the first letter of every word.
func titleCase(s string) string {
	out := make([]byte, 0, len(s))
	atStart := true
	for i := 0; i < len(s); {
		r, size := decodeWTF8(s, i)
		if atStart && r >= 'a' && r <= 'z' {
			out = append(out, byte(r-32))
		} else {
			out = append(out, s[i:i+size]...)
		}
		atStart = jsIsSpace(r)
		i += size
	}
	return string(out)
}

func filterLength(st *parseState, value jsValue, params jsValue) jsValue {
	if isArrayValue(value) {
		return float64(value.(*jsArr).Len())
	}
	if s, ok := value.(string); ok {
		return float64(utf16Len(s))
	}
	if isInstanceOfObject(value) {
		if o, ok := value.(*jsObj); ok {
			if keys, has := o.GetOk("_keys"); has {
				if arr, isArr := keys.(*jsArr); isArr {
					return float64(arr.Len())
				}
				if n, hasLen := lengthOf(keys); hasLen {
					return float64(n)
				}
				return undefined
			}
		}
		return float64(len(jsObjectKeys(value)))
	}
	return float64(0)
}

func filterReverse(st *parseState, value jsValue, params jsValue) jsValue {
	if arr, ok := value.(*jsArr); ok {
		for i, j := 0, arr.Len()-1; i < j; i, j = i+1, j-1 {
			arr.items[i], arr.items[j] = arr.items[j], arr.items[i]
		}
		return arr
	}
	if s, ok := stringValue(value); ok {
		parts := jsSplit(s, "")
		for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
			parts[i], parts[j] = parts[j], parts[i]
		}
		return strings.Join(parts, "")
	}
	if o, ok := value.(*jsObj); ok {
		if keys, has := o.GetOk("_keys"); has && truthy(keys) {
			o.Set("_keys", keys)
		} else {
			names := o.Keys()
			reversed := make([]jsValue, 0, len(names))
			for i := len(names) - 1; i >= 0; i-- {
				reversed = append(reversed, names[i])
			}
			o.Set("_keys", newArr(reversed...))
		}
		return o
	}
	return undefined
}

func filterSort(st *parseState, value jsValue, params jsValue) jsValue {
	if arr, ok := value.(*jsArr); ok {
		sortDefault(arr.items)
		return arr
	}
	if o, ok := value.(*jsObj); ok {
		o.Delete("_keys")
		keys := o.Keys()
		sorted := append([]string{}, keys...)
		sort.SliceStable(sorted, func(i, j int) bool {
			return objectSortCompare(o, sorted[i], sorted[j]) < 0
		})
		values := make([]jsValue, len(sorted))
		for i, k := range sorted {
			values[i] = k
		}
		o.Set("_keys", newArr(values...))
		return o
	}
	return undefined
}

// objectSortCompare mirrors the comparator the sort filter uses for objects.
func objectSortCompare(o *jsObj, a, b string) float64 {
	va, vb := o.Get(a), o.Get(b)

	if jsGreater(va, vb) == !jsLessEqual(va, vb) {
		if jsGreater(va, vb) {
			return 1
		}
		if jsLess(va, vb) {
			return -1
		}
		return 0
	}

	a1 := jsParseFloat(va)
	b1 := jsParseFloat(vb)
	if !math.IsNaN(a1) && !math.IsNaN(b1) {
		if a1 > b1 {
			return 1
		}
		if a1 < b1 {
			return -1
		}
		return 0
	}

	if _, ok := va.(string); ok {
		vbs := requireToString(vb)
		if jsGreater(va, vbs) {
			return 1
		}
		if jsLess(va, vbs) {
			return -1
		}
		return 0
	}

	if _, ok := vb.(string); ok {
		vas := requireToString(va)
		if jsGreater(vas, vb) {
			return 1
		}
		if jsLess(vas, vb) {
			return -1
		}
		return 0
	}

	// The comparator returns null, which sorts as zero.
	return 0
}

// requireToString mirrors calling .toString() on a value, which fails for
// null and undefined.
func requireToString(v jsValue) jsValue {
	switch v.(type) {
	case nil:
		panic(typeError("Cannot read properties of null (reading 'toString')"))
	case undefinedT:
		panic(typeError("Cannot read properties of undefined (reading 'toString')"))
	}
	return toStringValue(v)
}

func filterKeys(st *parseState, value jsValue, params jsValue) jsValue {
	if isNullish(value) {
		return undefined
	}

	output := []jsValue{}
	for _, key := range keysetOf(value) {
		if s, ok := key.(string); ok && s == "_keys" {
			continue
		}
		if hasOwn(value, propertyKey(key)) {
			output = append(output, key)
		}
	}
	return newArr(output...)
}

func filterURLEncode(st *parseState, value jsValue, params jsValue) jsValue {
	if isNullish(value) {
		return undefined
	}

	if isInstanceOfObject(value) {
		return urlEncodeSerialize(value, "")
	}

	result := encodeURIComponentJS(toStringValue(value))
	return replaceFirst(result, "'", "%27")
}

func urlEncodeSerialize(obj jsValue, prefix string) string {
	result := []string{}
	for _, key := range keysetOf(obj) {
		k := propertyKey(key)
		if !hasOwn(obj, k) {
			continue
		}
		resultKey := k
		if prefix != "" {
			resultKey = prefix + "[" + k + "]"
		}
		resultValue, _ := getMember(obj, k)
		if isPlainObject(resultValue) || isArrayValue(resultValue) {
			result = append(result, urlEncodeSerialize(resultValue, resultKey))
		} else {
			result = append(result, encodeURIComponentJS(resultKey)+"="+
				encodeURIComponentJS(toStringValue(resultValue)))
		}
	}

	return strings.Join(result, "&amp;")
}

func filterJoin(st *parseState, value jsValue, params jsValue) jsValue {
	if isNullish(value) {
		return undefined
	}

	joinStr := ""
	if p := pAt(params, 0); truthy(p) {
		joinStr = toStringValue(p)
	}

	if arr, ok := value.(*jsArr); ok {
		return arrayJoin(arr, joinStr)
	}

	output := []jsValue{}
	for _, key := range keysetOf(value) {
		if s, ok := key.(string); ok && s == "_keys" {
			continue
		}
		k := propertyKey(key)
		if hasOwn(value, k) {
			v, _ := getMember(value, k)
			output = append(output, v)
		}
	}
	return arrayJoin(newArr(output...), joinStr)
}

func filterMerge(st *parseState, value jsValue, params jsValue) jsValue {
	paramList := paramsSlice(params)
	if pArr(params) == nil {
		panic(typeError("params.forEach is not a function"))
	}

	isArrayResult := isArrayValue(value)
	if isArrayResult {
		for _, param := range paramList {
			if !isArrayValue(param) {
				isArrayResult = false
				break
			}
		}
	}

	arrIndex := 0
	resultArr := newArr()
	resultObj := newObj()
	if !isArrayResult {
		resultObj.Set("_keys", newArr())
	}

	pushKey := func(key jsValue) {
		keys := resultObj.Get("_keys").(*jsArr)
		keys.Push(key)
	}

	if arr, ok := value.(*jsArr); ok {
		for _, val := range arr.items {
			if isArrayResult {
				resultArr.Push(val)
			} else {
				pushKey(float64(arrIndex))
				resultObj.Set(numberToString(float64(arrIndex)), val)
			}
			arrIndex++
		}
	} else {
		if isNullish(value) {
			panic(typeError("Cannot read properties of " + toStringValue(value) +
				" (reading '_keys')"))
		}
		keyset := keysetOf(value)
		for _, key := range keyset {
			k := propertyKey(key)
			v, _ := getMember(value, k)
			resultObj.Set(k, v)
			pushKey(key)
			intKey := jsParseInt(key)
			if !math.IsNaN(intKey) && intKey >= float64(arrIndex) {
				arrIndex = int(intKey) + 1
			}
		}
	}

	for _, param := range paramList {
		if arr, ok := param.(*jsArr); ok {
			for _, val := range arr.items {
				if isArrayResult {
					resultArr.Push(val)
				} else {
					pushKey(float64(arrIndex))
					resultObj.Set(numberToString(float64(arrIndex)), val)
				}
				arrIndex++
			}
			continue
		}
		keyset := keysetOf(param)
		for _, key := range keyset {
			k := propertyKey(key)
			if !truthy(resultObj.Get(k)) {
				pushKey(key)
			}
			v, _ := getMember(param, k)
			resultObj.Set(k, v)
			intKey := jsParseInt(key)
			if !math.IsNaN(intKey) && intKey >= float64(arrIndex) {
				arrIndex = int(intKey) + 1
			}
		}
	}

	if len(paramList) == 0 {
		throwTwig("Filter merge expects at least one parameter")
	}

	if isArrayResult {
		return resultArr
	}
	return resultObj
}

// keysetOf returns the key list the original iterates with forEach: the _keys
// property when present, the own keys otherwise. A _keys property that is not
// an array has no forEach method.
func keysetOf(value jsValue) []jsValue {
	if keys, has := ownKeysProperty(value); has {
		if arr, isArr := keys.(*jsArr); isArr {
			return arr.items
		}
		panic(typeError("keyset.forEach is not a function"))
	}
	var out []jsValue
	for _, k := range jsObjectKeys(value) {
		out = append(out, k)
	}
	return out
}

// keysetIndexed returns the key list the original iterates by index, which
// walks any value that has a length.
func keysetIndexed(value jsValue) []jsValue {
	if keys, has := ownKeysProperty(value); has {
		switch t := keys.(type) {
		case *jsArr:
			return t.items
		case string:
			out := make([]jsValue, 0, utf16Len(t))
			for i := 0; i < utf16Len(t); i++ {
				out = append(out, utf16CharAt(t, i))
			}
			return out
		case *jsMarkup:
			out := make([]jsValue, 0, utf16Len(t.s))
			for i := 0; i < utf16Len(t.s); i++ {
				out = append(out, utf16CharAt(t.s, i))
			}
			return out
		}
		return nil
	}
	var out []jsValue
	for _, k := range jsObjectKeys(value) {
		out = append(out, k)
	}
	return out
}

// ownKeysProperty returns the _keys property when it is present and truthy.
func ownKeysProperty(value jsValue) (jsValue, bool) {
	o, ok := value.(*jsObj)
	if !ok {
		return nil, false
	}
	keys, has := o.GetOk("_keys")
	if !has || !truthy(keys) {
		return nil, false
	}
	return keys, true
}

func filterReplace(st *parseState, value jsValue, params jsValue) jsValue {
	if isNullish(value) {
		return undefined
	}
	pairs := pAt(params, 0)
	result := value
	for _, key := range jsObjectKeys(pairs) {
		if key == "_keys" {
			continue
		}
		v, _ := getMember(pairs, key)
		result = replaceAllWithPattern(toStringValue(result), key, toStringValue(v))
	}
	return result
}

func filterNl2br(st *parseState, value jsValue, params jsValue) jsValue {
	if isNullish(value) || isEmptyString(value) {
		return undefined
	}

	const linebreakTag = "BACKSLASH_n_replace"
	br := "<br />" + linebreakTag

	escaped := filterEscape(st, value, nil)
	s := toStringValue(escaped)
	s = replaceAllLiteral(s, "\r\n", br)
	s = replaceAllLiteral(s, "\r", br)
	s = replaceAllLiteral(s, "\n", br)
	s = replaceAllWithPattern(s, linebreakTag, "\n")

	return markup(s, nil)
}

func filterNumberFormat(st *parseState, value jsValue, params jsValue) jsValue {
	decimals := pAt(params, 0)
	if !truthy(decimals) {
		decimals = undefined
	}
	var dec jsValue = "."
	if v := pAt(params, 1); !isUndef(v) {
		dec = v
	}
	var sep jsValue = ","
	if v := pAt(params, 2); !isUndef(v) {
		sep = v
	}

	number := stripNumberChars(toStringValue(value))
	n := stringToNumber(number)
	if math.IsNaN(n) || math.IsInf(n, 0) {
		n = 0
	}
	prec := 0
	decNum := toNumber(decimals)
	if !math.IsNaN(decNum) && !math.IsInf(decNum, 0) {
		prec = int(math.Abs(decNum))
	}

	var s []string
	if prec != 0 {
		k := math.Pow(10, float64(prec))
		// The conversion keeps the product from being fused with the addition
		// inside the rounding.
		s = strings.SplitN(numberToString(jsMathRound(float64(n*k))/k), ".", 2)
	} else {
		s = strings.SplitN(numberToString(jsMathRound(n)), ".", 2)
	}

	if len(s[0]) > 3 {
		s[0] = insertThousandsSeparator(s[0], toStringValue(sep))
	}

	frac := ""
	if len(s) > 1 {
		frac = s[1]
	}
	if len(frac) < prec {
		frac += strings.Repeat("0", prec-len(frac))
	}
	if len(s) > 1 || frac != "" {
		return s[0] + toStringValue(dec) + frac
	}
	return s[0]
}

// stripNumberChars removes everything but the characters of a number.
func stripNumberChars(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= '0' && c <= '9') || c == '+' || c == '-' || c == 'E' || c == 'e' || c == '.' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// insertThousandsSeparator implements the grouping regular expression of
// number_format.
func insertThousandsSeparator(s, sep string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if thousandsBoundary(s, i) {
			b.WriteString(sep)
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func thousandsBoundary(s string, i int) bool {
	// \B: not a word boundary.
	prevWord := i > 0 && isWordByte(s[i-1])
	curWord := i < len(s) && isWordByte(s[i])
	if prevWord != curWord {
		return false
	}
	// (?=(?:\d{3})+(?!\d))
	j := i
	for j < len(s) && isDigitByte(s[j]) {
		j++
	}
	n := j - i
	return n >= 3 && n%3 == 0
}

func filterTrim(st *parseState, value jsValue, params jsValue) jsValue {
	if isNullish(value) {
		return undefined
	}

	str := toStringValue(value)
	whitespace := " \n\r\t\f\u000B\u00A0\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u200b\u2028\u2029\u3000"
	if p := pAt(params, 0); truthy(p) {
		whitespace = toStringValue(p)
	}

	units := toUTF16(str)
	start := 0
	for i := 0; i < len(units); i++ {
		if !containsUnit(whitespace, units[i]) {
			start = i
			break
		}
	}
	units = units[start:]
	end := len(units)
	for i := len(units) - 1; i >= 0; i-- {
		if !containsUnit(whitespace, units[i]) {
			end = i + 1
			break
		}
	}
	units = units[:end]

	if len(units) > 0 && containsUnit(whitespace, units[0]) {
		return ""
	}
	return fromUTF16(units)
}

func containsUnit(s string, unit uint16) bool {
	for _, u := range toUTF16(s) {
		if u == unit {
			return true
		}
	}
	return false
}

func filterTruncate(st *parseState, value jsValue, params jsValue) jsValue {
	length := 30
	var preserve jsValue = false
	separator := "..."

	s := toStringValue(value)
	if pArr(params) != nil {
		if p := pAt(params, 0); truthy(p) {
			length = toIntegerOrZero(p)
		}
		if p := pAt(params, 1); truthy(p) {
			preserve = p
		}
		if p := pAt(params, 2); truthy(p) {
			separator = toStringValue(p)
		}
	}

	total := utf16Len(s)
	if total > length {
		if truthy(preserve) {
			idx := indexOfFrom(s, " ", length)
			if idx == -1 {
				return s
			}
			length = idx
		}
		return utf16Slice(s, 0, length) + separator
	}

	return s
}

// indexOfFrom implements String.prototype.indexOf with a start position.
func indexOfFrom(s, search string, from int) int {
	units := toUTF16(s)
	if from < 0 {
		from = 0
	}
	if from > len(units) {
		from = len(units)
	}
	target := toUTF16(search)
	for i := from; i+len(target) <= len(units); i++ {
		match := true
		for j := range target {
			if units[i+j] != target[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func filterSlice(st *parseState, value jsValue, params jsValue) jsValue {
	if isNullish(value) {
		return undefined
	}
	// Without parentheses the parameters are false, whose length is undefined,
	// so the check does not trigger.
	if pLen(params) == 0 {
		throwTwig("slice filter expects at least 1 argument")
	}

	valueLen, hasLen := lengthOf(value)
	var lengthVal jsValue = undefined
	if hasLen {
		lengthVal = float64(valueLen)
	}

	var start jsValue = float64(0)
	if p := pAt(params, 0); truthy(p) {
		start = p
	}

	if pLen(params) > 1 {
		lengthVal = pAt(params, 1)
	}

	var startIndex jsValue
	if jsGreaterEqual(start, float64(0)) {
		startIndex = start
	} else {
		startIndex = math.Max(float64(valueLen)+toNumber(start), 0)
	}

	if jsLess(lengthVal, float64(0)) {
		lengthVal = toNumber(lengthVal) + float64(valueLen) - toNumber(startIndex)
	}

	limit := jsAdd(startIndex, lengthVal)

	if arr, ok := value.(*jsArr); ok {
		output := []jsValue{}
		for i := toIntegerOrZero(startIndex); float64(i) < toNumber(limit) && i < arr.Len(); i++ {
			if i < 0 {
				continue
			}
			output = append(output, arr.items[i])
		}
		return newArr(output...)
	}

	if s, ok := stringValue(value); ok {
		from := toIntegerOrZero(startIndex)
		to := toIntegerOrZero(limit)
		if from < 0 {
			from = 0
		}
		if to < from {
			to = from
		}
		return utf16Slice(s, from, to)
	}

	throwTwig("slice filter expects value to be an array or string")
	return nil
}

func filterFirst(st *parseState, value jsValue, params jsValue) jsValue {
	if arr, ok := value.(*jsArr); ok {
		return arr.At(0)
	}
	if o, ok := value.(*jsObj); ok {
		if keys, has := o.GetOk("_keys"); has {
			if a, isArr := keys.(*jsArr); isArr {
				return o.Get(propertyKey(a.At(0)))
			}
			return undefined
		}
		return undefined
	}
	if s, ok := value.(string); ok {
		return utf16Slice(s, 0, 1)
	}
	return undefined
}

func filterSplit(st *parseState, value jsValue, params jsValue) jsValue {
	if isNullish(value) {
		return undefined
	}
	if n := pLen(params); n == 0 || n > 2 {
		throwTwig("split filter expects 1 or 2 argument")
	}

	s, ok := stringValue(value)
	if !ok {
		throwTwig("split filter expects value to be a string")
	}

	delimiterValue := pAt(params, 0)
	if isUndef(delimiterValue) {
		// Splitting on undefined returns the whole string.
		return newArr(s)
	}
	delimiter := toStringValue(delimiterValue)
	limitValue := pAt(params, 1)
	split := jsSplit(s, delimiter)

	if isUndef(limitValue) {
		return stringsToArr(split)
	}

	limit := toNumber(limitValue)
	if limit < 0 {
		n := len(split) + int(limit)
		if n < 0 {
			n = 0
		}
		return stringsToArr(split[:min(n, len(split))])
	}

	limited := []string{}
	if delimiter == "" {
		for len(split) > 0 {
			temp := ""
			for i := 0; float64(i) < limit && len(split) > 0; i++ {
				temp += split[0]
				split = split[1:]
			}
			limited = append(limited, temp)
		}
	} else {
		for i := 0; float64(i) < limit-1 && len(split) > 0; i++ {
			limited = append(limited, split[0])
			split = split[1:]
		}
		if len(split) > 0 {
			limited = append(limited, strings.Join(split, delimiter))
		}
	}

	return stringsToArr(limited)
}

func stringsToArr(list []string) *jsArr {
	out := make([]jsValue, len(list))
	for i, s := range list {
		out[i] = s
	}
	return newArr(out...)
}

func filterLast(st *parseState, value jsValue, params jsValue) jsValue {
	if isInstanceOfObject(value) {
		keys := keysetIndexed(value)
		if len(keys) == 0 {
			return undefined
		}
		v, _ := getMember(value, propertyKey(keys[len(keys)-1]))
		return v
	}

	if n, ok := value.(float64); ok {
		s := numberToString(n)
		return utf16Slice(s, utf16Len(s)-1, utf16Len(s))
	}

	switch value.(type) {
	case nil:
		panic(typeError("Cannot read properties of null (reading 'length')"))
	case undefinedT:
		panic(typeError("Cannot read properties of undefined (reading 'length')"))
	}

	if n, ok := lengthOf(value); ok {
		v, _ := getMember(value, numberToString(float64(n-1)))
		return v
	}
	return undefined
}

func filterBatch(st *parseState, value jsValue, params jsValue) jsValue {
	arr := pArr(params)
	if arr == nil {
		panic(typeError("params.shift is not a function"))
	}
	var size, fill jsValue = undefined, undefined
	if arr.Len() > 0 {
		size = arr.items[0]
		arr.items = arr.items[1:]
	}
	if arr.Len() > 0 {
		fill = arr.items[0]
		arr.items = arr.items[1:]
	}

	items, ok := value.(*jsArr)
	if !ok {
		throwTwig("batch filter expects items to be an array")
	}
	sizeNum, isNum := size.(float64)
	if !isNum {
		throwTwig("batch filter expects size to be a number")
	}

	sizeNum = math.Ceil(sizeNum)
	result := chunkArray(items, sizeNum)

	if truthy(fill) && math.Mod(float64(items.Len()), sizeNum) != 0 {
		if result.Len() == 0 {
			panic(typeError("Cannot read properties of undefined (reading 'length')"))
		}
		last := result.items[result.Len()-1].(*jsArr)
		result.items = result.items[:result.Len()-1]
		missing := int(sizeNum) - last.Len()
		for ; missing > 0; missing-- {
			last.Push(fill)
		}
		result.Push(last)
	}

	return result
}

func chunkArray(arr *jsArr, size float64) *jsArr {
	out := newArr()
	if size < 1 {
		return out
	}
	step := int(size)
	for x := 0; x < arr.Len(); x += step {
		end := x + step
		if end > arr.Len() {
			end = arr.Len()
		}
		chunk := newArr(append([]jsValue{}, arr.items[x:end]...)...)
		out.Push(chunk)
	}
	return out
}

func filterRound(st *parseState, value jsValue, params jsValue) jsValue {
	var precision jsValue = float64(0)
	var method jsValue = "common"
	if pLen(params) > 0 {
		precision = pAt(params, 0)
	}
	if pLen(params) > 1 {
		method = pAt(params, 1)
	}

	num := jsParseFloat(value)

	if truthy(precision) {
		if _, ok := precision.(float64); !ok {
			throwTwig("round filter expects precision to be a number")
		}
	}

	if m, ok := method.(string); ok && m == "common" {
		return locutusRound(num, precision)
	}

	fn, ok := mathFunctions[toStringValue(method)]
	if !ok {
		throwTwig("round filter expects method to be 'floor', 'ceil', or 'common'")
	}

	p := math.Pow(10, toNumber(precision))
	return fn(num*p) / p
}

var mathFunctions = map[string]func(float64) float64{
	"abs":   math.Abs,
	"acos":  math.Acos,
	"acosh": math.Acosh,
	"asin":  math.Asin,
	"asinh": math.Asinh,
	"atan":  math.Atan,
	"atanh": math.Atanh,
	"cbrt":  math.Cbrt,
	"ceil":  math.Ceil,
	"cos":   math.Cos,
	"cosh":  math.Cosh,
	"exp":   math.Exp,
	"expm1": math.Expm1,
	"floor": math.Floor,
	"log":   math.Log,
	"log10": math.Log10,
	"log1p": math.Log1p,
	"log2":  math.Log2,
	"max":   func(f float64) float64 { return f },
	"min":   func(f float64) float64 { return f },
	"round": jsMathRound,
	"sign": func(f float64) float64 {
		switch {
		case math.IsNaN(f):
			return f
		case f > 0:
			return 1
		case f < 0:
			return -1
		}
		return f
	},
	"sin":   math.Sin,
	"sinh":  math.Sinh,
	"sqrt":  math.Sqrt,
	"tan":   math.Tan,
	"tanh":  math.Tanh,
	"trunc": math.Trunc,
}

// removeSpaceBetweenTags implements the />\s+</g replacement.
func removeSpaceBetweenTags(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '>' {
			j := i + 1
			for {
				n := spaceLen(s, j)
				if n == 0 {
					break
				}
				j += n
			}
			if j > i+1 && j < len(s) && s[j] == '<' {
				b.WriteString("><")
				i = j + 1
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
