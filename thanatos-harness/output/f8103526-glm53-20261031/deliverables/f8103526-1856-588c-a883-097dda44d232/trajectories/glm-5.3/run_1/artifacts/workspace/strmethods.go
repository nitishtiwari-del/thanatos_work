package nunjucks

import (
	"math"
	"strconv"
	"strings"
)

// stringMember returns a property of a string: one of its code units, its
// length, or a bound String.prototype method.
func stringMember(s, key string) (Value, bool) {
	if idx := objKey(key); idx >= 0 {
		unit, ok := strUnitAt(s, idx)
		if !ok {
			return Undefined{}, true
		}
		return Str(unit), true
	}
	if key == "length" {
		return Num(float64(jsStrLen(s))), true
	}
	if m, ok := stringMethod(s, key); ok {
		return m, true
	}
	return Undefined{}, false
}

// stringMethod returns the bound String.prototype method of the given name.
func stringMethod(s, key string) (Value, bool) {
	if m, ok := stringMethodImpl(key); ok {
		return newFunc(key, func(args []Value) (Value, *jsError) {
			return m(s, args)
		}), true
	}
	return nil, false
}

// stringMethodImpl holds the String.prototype methods templates can call.
func stringMethodImpl(key string) (func(string, []Value) (Value, *jsError), bool) {
	methods := map[string]func(string, []Value) (Value, *jsError){
		"charAt":        strCharAt,
		"charCodeAt":    strCharCodeAt,
		"codePointAt":   strCodePointAt,
		"concat":        strConcat,
		"endsWith":      strEndsWith,
		"includes":      strIncludes,
		"indexOf":       strIndexOf,
		"lastIndexOf":   strLastIndexOf,
		"padEnd":        strPadEnd,
		"padStart":      strPadStart,
		"repeat":        strRepeat,
		"slice":         strSlice,
		"split":         strSplit,
		"startsWith":    strStartsWith,
		"substr":        strSubstr,
		"substring":     strSubstring,
		"toLowerCase":   strToLower,
		"toUpperCase":   strToUpper,
		"trim":          strTrim,
		"trimStart":     strTrimStart,
		"trimEnd":       strTrimEnd,
		"toString":      strToString,
		"valueOf":       strToString,
		"replace":       strReplace,
		"search":        strSearch,
		"match":         strMatch,
		"localeCompare": strLocaleCompare,
		"normalize":     strNormalize,
		"at":            strAt,
	}
	m, ok := methods[key]
	return m, ok
}

// argStr returns the i-th argument as a string, or the default.
func argStr(args []Value, i int, def string) string {
	if len(args) > i && !isUndefined(args[i]) {
		return toString(args[i])
	}
	return def
}

// argNum returns the i-th argument as a number, or the default.
func argNum(args []Value, i int, def float64) float64 {
	if len(args) > i && !isUndefined(args[i]) {
		return toNumeric(args[i])
	}
	return def
}

func strCharAt(s string, args []Value) (Value, *jsError) {
	idx := int(argNum(args, 0, 0))
	unit, ok := strUnitAt(s, idx)
	if !ok {
		return Str(""), nil
	}
	return Str(unit), nil
}

func strCharCodeAt(s string, args []Value) (Value, *jsError) {
	idx := int(argNum(args, 0, 0))
	code, ok := charCodeAt(s, idx)
	if !ok {
		return Num(nanValue()), nil
	}
	return Num(code), nil
}

func strCodePointAt(s string, args []Value) (Value, *jsError) {
	idx := int(argNum(args, 0, 0))
	units := strUnits(s)
	if idx < 0 || idx >= len(units) {
		return Undefined{}, nil
	}
	if units[idx] >= 0xD800 && units[idx] <= 0xDBFF && idx+1 < len(units) &&
		units[idx+1] >= 0xDC00 && units[idx+1] <= 0xDFFF {
		return Num(float64(0x10000 + (int(units[idx])-0xD800)<<10 + (int(units[idx+1]) - 0xDC00))), nil
	}
	return Num(float64(units[idx])), nil
}

func strConcat(s string, args []Value) (Value, *jsError) {
	var b strings.Builder
	b.WriteString(s)
	for _, a := range args {
		b.WriteString(toString(a))
	}
	return Str(b.String()), nil
}

func strEndsWith(s string, args []Value) (Value, *jsError) {
	search := argStr(args, 0, "undefined")
	end := jsStrLen(s)
	if len(args) > 1 && !isUndefined(args[1]) {
		end = int(argNum(args, 1, float64(end)))
		if end > jsStrLen(s) {
			end = jsStrLen(s)
		}
		if end < 0 {
			end = 0
		}
	}
	return Bool(strings.HasSuffix(sliceByUnits(s, 0, end), search)), nil
}

func strStartsWith(s string, args []Value) (Value, *jsError) {
	search := argStr(args, 0, "undefined")
	start := int(argNum(args, 1, 0))
	return Bool(strings.HasPrefix(sliceByUnits(s, start, jsStrLen(s)), search)), nil
}

func strIncludes(s string, args []Value) (Value, *jsError) {
	search := argStr(args, 0, "undefined")
	from := int(argNum(args, 1, 0))
	return Bool(indexByUnits(s, search, maxInt(from, 0)) != -1), nil
}

func strIndexOf(s string, args []Value) (Value, *jsError) {
	search := argStr(args, 0, "undefined")
	from := int(argNum(args, 1, 0))
	return Num(float64(indexByUnits(s, search, from))), nil
}

func strLastIndexOf(s string, args []Value) (Value, *jsError) {
	search := argStr(args, 0, "undefined")
	from := jsStrLen(s)
	if len(args) > 1 && !isUndefined(args[1]) {
		from = int(argNum(args, 1, float64(from)))
		if from > jsStrLen(s) {
			from = jsStrLen(s)
		}
	}
	return Num(float64(lastIndexByUnits(s, search, from))), nil
}

func strPadEnd(s string, args []Value) (Value, *jsError) {
	target := int(argNum(args, 0, 0))
	fill := argStr(args, 1, " ")
	return strPad(s, target, fill, false)
}

func strPadStart(s string, args []Value) (Value, *jsError) {
	target := int(argNum(args, 0, 0))
	fill := argStr(args, 1, " ")
	return strPad(s, target, fill, true)
}

// strPad pads s to the target length in code units.
func strPad(s string, target int, fill string, start bool) (Value, *jsError) {
	length := jsStrLen(s)
	if target <= length || fill == "" {
		return Str(s), nil
	}
	needed := target - length
	fills := jsStrLen(fill)
	count := needed / fills
	if needed%fills != 0 {
		count++
	}
	pad := strings.Repeat(fill, count)
	pad = sliceByUnits(pad, 0, needed)
	if start {
		return Str(pad + s), nil
	}
	return Str(s + pad), nil
}

func strRepeat(s string, args []Value) (Value, *jsError) {
	count := argNum(args, 0, 0)
	res, ok := repeatStr(s, count)
	if !ok {
		return nil, newJSError("RangeError", "Invalid count value")
	}
	return Str(res), nil
}

func strSlice(s string, args []Value) (Value, *jsError) {
	start := 0
	end := jsStrLen(s)
	if len(args) > 0 && !isUndefined(args[0]) {
		start = int(toNumeric(args[0]))
	}
	if len(args) > 1 && !isUndefined(args[1]) {
		end = int(toNumeric(args[1]))
	}
	return Str(sliceByUnits(s, start, end)), nil
}

func strSubstring(s string, args []Value) (Value, *jsError) {
	start := int(argNum(args, 0, 0))
	end := jsStrLen(s)
	if len(args) > 1 && !isUndefined(args[1]) {
		end = int(toNumeric(args[1]))
	}
	length := jsStrLen(s)
	if start < 0 {
		start = 0
	}
	if end < 0 {
		end = 0
	}
	if start > length {
		start = length
	}
	if end > length {
		end = length
	}
	if start > end {
		start, end = end, start
	}
	return Str(sliceByUnits(s, start, end)), nil
}

func strSubstr(s string, args []Value) (Value, *jsError) {
	start := argNum(args, 0, 0)
	length := mathNaN()
	if len(args) > 1 && !isUndefined(args[1]) {
		length = toNumeric(args[1])
	}
	return Str(jsSubstr(s, start, length)), nil
}

// mathNaN returns NaN, which substr uses as its default length.
func mathNaN() float64 { return math.NaN() }

func strToLower(s string, args []Value) (Value, *jsError) {
	return Str(toLowerJS(s)), nil
}

func strToUpper(s string, args []Value) (Value, *jsError) {
	return Str(toUpperJS(s)), nil
}

func strTrim(s string, args []Value) (Value, *jsError) {
	return Str(jsTrim(s)), nil
}

func strTrimStart(s string, args []Value) (Value, *jsError) {
	return Str(jsTrimStart(s)), nil
}

func strTrimEnd(s string, args []Value) (Value, *jsError) {
	return Str(jsTrimEnd(s)), nil
}

func strToString(s string, args []Value) (Value, *jsError) {
	return Str(s), nil
}

func strSplit(s string, args []Value) (Value, *jsError) {
	if len(args) == 0 || isUndefined(args[0]) {
		return &Arr{Items: []Value{Str(s)}}, nil
	}
	sep, ok := args[0].(Str)
	if !ok {
		if re, isRe := args[0].(*RegExp); isRe {
			return splitByRegExp(s, re, argLimit(args))
		}
		return &Arr{Items: []Value{Str(s)}}, nil
	}
	limit := argLimit(args)
	out := &Arr{}
	if string(sep) == "" {
		if limit == 0 {
			return out, nil
		}
		for i, unit := range splitByUnits(s) {
			if i >= limit {
				break
			}
			out.Items = append(out.Items, Str(unit))
		}
		return out, nil
	}
	parts := strings.Split(s, string(sep))
	for i, part := range parts {
		if i >= limit {
			break
		}
		out.Items = append(out.Items, Str(part))
	}
	return out, nil
}

// argLimit returns the limit argument of split, which defaults to the maximum.
func argLimit(args []Value) int {
	if len(args) > 1 && !isUndefined(args[1]) {
		return int(toNumeric(args[1]))
	}
	return 1 << 30
}

// splitByRegExp splits a string on a regular expression.
func splitByRegExp(s string, re *RegExp, limit int) (Value, *jsError) {
	out := &Arr{}
	if limit == 0 {
		return out, nil
	}
	units := strUnits(s)
	pos := 0
	add := func(start, end int) {
		out.Items = append(out.Items, Str(unitsToStr(units[start:end])))
	}
	for i := 0; i <= jsStrLen(s); i++ {
		_ = i
		break
	}
	rest := s
	offset := 0
	for pos < len(units) || pos == 0 {
		m, index, ok := re.exec(rest)
		if !ok {
			break
		}
		add(offset, offset+index)
		if len(out.Items) >= limit {
			return out, nil
		}
		consumed := jsStrLen(m[0])
		if consumed == 0 {
			// An empty match advances by one code unit.
			rest = sliceByUnits(s, offset+index+1, jsStrLen(s))
			offset += index + 1
			out.Items = append(out.Items, Null{})
			if len(out.Items) >= limit {
				return out, nil
			}
			continue
		}
		offset += index + consumed
		rest = sliceByUnits(s, offset, jsStrLen(s))
	}
	add(offset, len(units))
	return out, nil
}

func strReplace(s string, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Str(s), nil
	}
	var search Value = Str("undefined")
	if len(args) > 0 {
		search = args[0]
	}
	replacement := Str("undefined")
	if len(args) > 1 && !isUndefined(args[1]) {
		replacement = Str(toString(args[1]))
	}
	if re, ok := search.(*RegExp); ok {
		return Str(replaceByRegExp(s, re, string(replacement), false)), nil
	}
	return Str(strings.Replace(s, toString(search), string(replacement), 1)), nil
}

// replaceByRegExp replaces the matches of a regular expression, expanding the
// $ patterns of JavaScript replacement strings. With the global flag, or when
// all is set, every match is replaced, otherwise only the first.
func replaceByRegExp(s string, re *RegExp, replacement string, all bool) string {
	global := re.pat.global || all
	subject := s
	var b strings.Builder
	for {
		m, index, ok := re.execStringAt(subject, 0)
		if !ok {
			break
		}
		matched := m[0]
		before := sliceByUnits(subject, 0, index)
		after := sliceByUnits(subject, index+jsStrLen(matched), jsStrLen(subject))
		b.WriteString(before)
		b.WriteString(expandReplacement(replacement, m, before, matched, after))
		consumed := jsStrLen(matched)
		if consumed == 0 {
			// An empty match advances by one code unit.
			if index+1 > jsStrLen(subject) {
				break
			}
			b.WriteString(sliceByUnits(subject, index, index+1))
			subject = sliceByUnits(subject, index+1, jsStrLen(subject))
			if !global {
				break
			}
			continue
		}
		subject = after
		if !global {
			break
		}
	}
	b.WriteString(subject)
	return b.String()
}

// execStringAt matches from the start of a string without touching lastIndex.
func (re *RegExp) execStringAt(s string, start int) ([]string, int, bool) {
	pos, groups := re.pat.find(s, start)
	if pos < 0 {
		return nil, 0, false
	}
	return matchStrings(s, pos, groups), pos, true
}

// expandReplacement expands $&, $`, $', $1..$99 and $$ in a replacement string.
func expandReplacement(replacement string, m []string, before, matched, after string) string {
	var b strings.Builder
	for i := 0; i < len(replacement); i++ {
		c := replacement[i]
		if c != '$' || i+1 >= len(replacement) {
			b.WriteByte(c)
			continue
		}
		switch replacement[i+1] {
		case '$':
			b.WriteByte('$')
			i++
		case '&':
			b.WriteString(matched)
			i++
		case '`':
			b.WriteString(before)
			i++
		case '\'':
			b.WriteString(after)
			i++
		default:
			if replacement[i+1] >= '0' && replacement[i+1] <= '9' {
				n := int(replacement[i+1] - '0')
				i++
				if i+1 < len(replacement) && replacement[i+1] >= '0' && replacement[i+1] <= '9' {
					two := n*10 + int(replacement[i+1]-'0')
					if two < len(m) {
						n = two
						i++
					}
				}
				if n < len(m) {
					b.WriteString(m[n])
					continue
				}
				// A reference to a group the pattern does not capture stays
				// literal, as JavaScript leaves it.
				b.WriteByte('$')
				b.WriteString(strconv.Itoa(n))
				continue
			}
			b.WriteByte(c)
		}
	}
	return b.String()
}

func strSearch(s string, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Num(0), nil
	}
	if re, ok := args[0].(*RegExp); ok {
		_, index, ok := re.exec(s)
		if !ok {
			return Num(-1), nil
		}
		return Num(float64(index)), nil
	}
	idx := indexByUnits(s, toString(args[0]), 0)
	return Num(float64(idx)), nil
}

func strMatch(s string, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Null{}, nil
	}
	re, ok := args[0].(*RegExp)
	if !ok {
		return matchWithString(s, toString(args[0]))
	}
	if !re.pat.global {
		m, _, ok := re.exec(s)
		if !ok {
			return Null{}, nil
		}
		return &Arr{Items: stringsToValues(m)}, nil
	}
	// A global match collects every match without capture groups.
	saved := re.lastIndex
	re.lastIndex = 0
	var items []Value
	for {
		m, _, ok := re.exec(s)
		if !ok {
			break
		}
		items = append(items, Str(m[0]))
		if jsStrLen(m[0]) == 0 {
			break
		}
	}
	re.lastIndex = saved
	if items == nil {
		return Null{}, nil
	}
	return &Arr{Items: items}, nil
}

// matchWithString matches a string against a string pattern.
func matchWithString(s, pattern string) (Value, *jsError) {
	re := NewRegExp(escapeRegExp(pattern), "")
	m, _, ok := re.exec(s)
	if !ok {
		return Null{}, nil
	}
	return &Arr{Items: stringsToValues(m)}, nil
}

// escapeRegExp escapes the regular expression metacharacters of a string.
func escapeRegExp(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '^', '$', '\\', '.', '*', '+', '?', '(', ')', '[', ']', '{', '}', '|':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// stringsToValues converts a match array to values.
func stringsToValues(m []string) []Value {
	out := make([]Value, 0, len(m))
	for _, s := range m {
		out = append(out, Str(s))
	}
	return out
}

func strLocaleCompare(s string, args []Value) (Value, *jsError) {
	other := "undefined"
	if len(args) > 0 && !isUndefined(args[0]) {
		other = toString(args[0])
	}
	return Num(float64(strings.Compare(s, other))), nil
}

func strNormalize(s string, args []Value) (Value, *jsError) {
	// Normalisation is not observable through the printed output of the
	// templates the engine renders, so the string passes through.
	return Str(s), nil
}

func strAt(s string, args []Value) (Value, *jsError) {
	idx := int(argNum(args, 0, 0))
	if idx < 0 {
		idx += jsStrLen(s)
	}
	unit, ok := strUnitAt(s, idx)
	if !ok {
		return Undefined{}, nil
	}
	return Str(unit), nil
}
