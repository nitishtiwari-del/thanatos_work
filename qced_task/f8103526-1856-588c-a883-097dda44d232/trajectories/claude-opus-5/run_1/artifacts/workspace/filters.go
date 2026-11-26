package nunjucks

import (
	"math"
	"math/rand"
	"regexp"
	"strconv"
	"strings"

	"github.com/mozilla/nunjucks/internal/jserr"
	"github.com/mozilla/nunjucks/internal/jsval"
)

// normalize replaces the empty values with a default, the way the filters of
// the original start.
func normalize(val, def jsval.Value) jsval.Value {
	if jsval.IsNullish(val) {
		return def
	}
	if b, ok := val.(bool); ok && !b {
		return def
	}
	return val
}

// text returns the string a value holds for the string methods the filters
// call on it, raising the error JavaScript raises when the value has no such
// method. The name of the variable and of the method appear in the message,
// as they do in the message of the original.
func text(val jsval.Value, variable, method string) string {
	switch v := val.(type) {
	case string:
		return v
	case *jsval.SafeString:
		return v.Val
	}
	throwNoMethod(val, variable, method)
	return ""
}

// throwNoMethod raises the error JavaScript raises for a method call on a
// value that has no such method.
func throwNoMethod(val jsval.Value, variable, method string) {
	if jsval.IsUndefined(val) {
		jserr.ThrowType("Cannot read properties of undefined (reading '%s')", method)
	}
	if jsval.IsNull(val) {
		jserr.ThrowType("Cannot read properties of null (reading '%s')", method)
	}
	jserr.ThrowType("%s.%s is not a function", variable, method)
}

// jsRepeat repeats a string the number of times the loop of the original
// repeats it, which rounds a fractional count up.
func jsRepeat(s string, n float64) string {
	if math.IsNaN(n) || n <= 0 {
		return ""
	}
	return strings.Repeat(s, int(math.Ceil(n)))
}

// libMap maps over the elements of an array, or over the values a non-array
// holds at the indexes its length announces, the way the map helper of the
// original does.
func libMap(obj jsval.Value, fn func(val jsval.Value, i int) jsval.Value) *jsval.Array {
	res := jsval.NewArray()
	if jsval.IsNullish(obj) {
		return res
	}
	if arr, ok := obj.(*jsval.Array); ok {
		for i, item := range arr.Items {
			res.Push(fn(item, i))
		}
		return res
	}
	length := jsval.GetProp(obj, "length")
	if _, isNumber := length.(float64); !isNumber {
		return res
	}
	n := jsval.ToInteger(length)
	for i := 0; i < n; i++ {
		res.Push(fn(jsval.GetProp(obj, strconv.Itoa(i)), i))
	}
	return res
}

// toArray copies an array like Array.prototype.slice does.
func toArray(obj jsval.Value) []jsval.Value {
	if jsval.IsNullish(obj) {
		jserr.ThrowType("Cannot convert undefined or null to object")
	}
	if arr, ok := obj.(*jsval.Array); ok {
		return append([]jsval.Value{}, arr.Items...)
	}
	var res []jsval.Value
	length := jsval.GetProp(obj, "length")
	if _, isNumber := length.(float64); !isNumber {
		return res
	}
	n := jsval.ToInteger(length)
	for i := 0; i < n; i++ {
		res = append(res, jsval.GetProp(obj, strconv.Itoa(i)))
	}
	return res
}

// mustArray returns the array a filter needs, raising the error JavaScript
// raises when the value has no such method.
func mustArray(val jsval.Value, variable, method string) *jsval.Array {
	arr, ok := val.(*jsval.Array)
	if !ok {
		throwNoMethod(val, variable, method)
	}
	return arr
}

// attrGetter returns the function that reads an attribute path, the one the
// filters that take an attribute name use.
func attrGetter(attribute jsval.Value) func(item jsval.Value) jsval.Value {
	var parts []string
	switch {
	case !jsval.ToBoolean(attribute):
		parts = nil
	default:
		if s, ok := attribute.(string); ok {
			parts = strings.Split(s, ".")
		} else {
			parts = []string{jsval.ToString(attribute)}
		}
	}

	return func(item jsval.Value) jsval.Value {
		cur := item
		for _, part := range parts {
			if !jsval.HasOwnProperty(cur, part) {
				return jsval.Undefined
			}
			cur = jsval.GetProp(cur, part)
		}
		return cur
	}
}

// enumerableEntries returns the keys and the values a for-in loop would visit
// on an object, which includes the ones it inherits. The second result is
// false for the values that are not objects.
func enumerableEntries(val jsval.Value) ([][2]jsval.Value, bool) {
	switch v := val.(type) {
	case *jsval.Object:
		var res [][2]jsval.Value
		for _, k := range v.Keys() {
			res = append(res, [2]jsval.Value{k, v.Get(k)})
		}
		return res, true
	case *jsval.SafeString:
		// A SafeString carries its string and its length, and inherits the
		// two methods its prototype defines.
		return [][2]jsval.Value{
			{"val", v.Val},
			{"length", float64(jsval.U16Len(v.Val))},
			{"valueOf", jsval.GetProp(v, "valueOf")},
			{"toString", jsval.GetProp(v, "toString")},
		}, true
	}
	return nil, false
}

// entriesOf returns the keys and values of a value, like the entries helper
// of the original.
func entriesOf(val jsval.Value) [][2]jsval.Value {
	var res [][2]jsval.Value
	switch v := val.(type) {
	case *jsval.Object:
		for _, k := range v.Keys() {
			res = append(res, [2]jsval.Value{k, v.Get(k)})
		}
	case *jsval.SafeString:
		res = append(res,
			[2]jsval.Value{"val", v.Val},
			[2]jsval.Value{"length", float64(jsval.U16Len(v.Val))})
	}
	return res
}

// addBuiltinFilters registers the filters of the original.
func (e *Env) addBuiltinFilters() {
	add := func(name string, fn func(args []jsval.Value) jsval.Value) {
		e.filters[name] = jsval.NewFunction(name, func(_ jsval.Value, args []jsval.Value) jsval.Value {
			return fn(args)
		})
	}
	arg := jsval.Arg

	add("abs", func(args []jsval.Value) jsval.Value {
		return math.Abs(jsval.ToNumber(arg(args, 0)))
	})

	add("batch", func(args []jsval.Value) jsval.Value {
		return batchFilter(arg(args, 0), arg(args, 1), arg(args, 2))
	})

	add("capitalize", func(args []jsval.Value) jsval.Value {
		str := normalize(arg(args, 0), "")
		lowered := jsval.ToLowerJS(text(str, "str", "toLowerCase"))
		head, _ := jsval.U16At(lowered, 0)
		return copySafeness(str, jsval.ToUpperJS(head)+jsval.U16Slice(lowered, 1, jsval.U16Len(lowered)))
	})

	add("center", func(args []jsval.Value) jsval.Value {
		str := normalize(arg(args, 0), "")
		width := arg(args, 1)
		if !jsval.ToBoolean(width) {
			width = float64(80)
		}
		length := jsval.GetProp(str, "length")
		if jsval.GreaterOrEqual(length, width) {
			return str
		}
		spaces := jsval.ToNumber(width) - jsval.ToNumber(length)
		pre := jsRepeat(" ", spaces/2-math.Mod(spaces, 2))
		post := jsRepeat(" ", spaces/2)
		return copySafeness(str, pre+jsval.ToString(str)+post)
	})

	defaultFilter := func(args []jsval.Value) jsval.Value {
		val, def, useBool := arg(args, 0), arg(args, 1), arg(args, 2)
		if jsval.ToBoolean(useBool) {
			if jsval.ToBoolean(val) {
				return val
			}
			return def
		}
		if !jsval.IsUndefined(val) {
			return val
		}
		return def
	}
	add("default", defaultFilter)
	add("d", defaultFilter)

	add("dictsort", func(args []jsval.Value) jsval.Value {
		return dictsortFilter(arg(args, 0), arg(args, 1), arg(args, 2))
	})

	add("dump", func(args []jsval.Value) jsval.Value {
		out, ok := jsval.StringifyJSON(arg(args, 0), jsonIndent(arg(args, 1)))
		if !ok {
			return jsval.Undefined
		}
		return out
	})

	escapeFilter := func(args []jsval.Value) jsval.Value {
		str := arg(args, 0)
		if safe, ok := str.(*jsval.SafeString); ok {
			return safe
		}
		if jsval.IsNullish(str) {
			str = ""
		}
		return markSafe(escapeString(toStringMethod(str)))
	}
	add("escape", escapeFilter)
	add("e", escapeFilter)

	add("safe", func(args []jsval.Value) jsval.Value {
		str := arg(args, 0)
		if safe, ok := str.(*jsval.SafeString); ok {
			return safe
		}
		if jsval.IsNullish(str) {
			str = ""
		}
		return markSafe(toStringMethod(str))
	})

	add("forceescape", func(args []jsval.Value) jsval.Value {
		str := arg(args, 0)
		if jsval.IsNullish(str) {
			str = ""
		}
		return markSafe(escapeString(toStringMethod(str)))
	})

	add("first", func(args []jsval.Value) jsval.Value {
		return jsval.GetProp(arg(args, 0), "0")
	})

	add("last", func(args []jsval.Value) jsval.Value {
		arr := arg(args, 0)
		length := jsval.GetProp(arr, "length")
		return jsval.GetProp(arr, jsval.PropertyKey(jsval.Sub(length, float64(1))))
	})

	add("groupby", func(args []jsval.Value) jsval.Value {
		arr, attribute := arg(args, 0), arg(args, 1)
		result := jsval.NewObject()
		getter := attrGetter(attribute)
		count := jsval.ToInteger(jsval.GetProp(arr, "length"))
		for i := 0; i < count; i++ {
			value := jsval.GetProp(arr, strconv.Itoa(i))
			key := getter(value)
			if jsval.IsUndefined(key) && e.opts.ThrowOnUndefined {
				jserr.ThrowType("groupby: attribute \"%s\" resolved to undefined", jsval.ToString(attribute))
			}
			name := jsval.PropertyKey(key)
			group, ok := result.Get(name).(*jsval.Array)
			if !ok {
				group = jsval.NewArray()
				result.Set(name, group)
			}
			group.Push(value)
		}
		return result
	})

	add("indent", func(args []jsval.Value) jsval.Value {
		str := normalize(arg(args, 0), "")
		width, indentfirst := arg(args, 1), arg(args, 2)
		if jsval.StrictEquals(str, "") {
			return ""
		}
		if !jsval.ToBoolean(width) {
			width = float64(4)
		}
		lines := strings.Split(text(str, "str", "split"), "\n")
		sp := jsRepeat(" ", jsval.ToNumber(width))
		for i := range lines {
			if i == 0 && !jsval.ToBoolean(indentfirst) {
				continue
			}
			lines[i] = sp + lines[i]
		}
		return copySafeness(str, strings.Join(lines, "\n"))
	})

	add("join", func(args []jsval.Value) jsval.Value {
		arr, del, attribute := arg(args, 0), arg(args, 1), arg(args, 2)
		sep := ""
		if jsval.ToBoolean(del) {
			sep = jsval.ToString(del)
		}
		if jsval.ToBoolean(attribute) {
			key := jsval.PropertyKey(attribute)
			arr = libMap(arr, func(v jsval.Value, _ int) jsval.Value {
				return jsval.GetProp(v, key)
			})
		}
		items := mustArray(arr, "arr", "join")
		return jsval.JoinValues(items.Items, sep)
	})

	add("length", func(args []jsval.Value) jsval.Value {
		value := normalize(arg(args, 0), "")
		if obj, ok := value.(*jsval.Object); ok {
			return float64(len(obj.Keys()))
		}
		return jsval.GetProp(value, "length")
	})

	add("list", func(args []jsval.Value) jsval.Value {
		val := arg(args, 0)
		switch v := val.(type) {
		case string:
			res := jsval.NewArray()
			for _, c := range jsval.U16Chars(v) {
				res.Push(c)
			}
			return res
		case *jsval.Object, *jsval.SafeString:
			res := jsval.NewArray()
			for _, entry := range entriesOf(v) {
				item := jsval.NewObject()
				item.Set("key", entry[0])
				item.Set("value", entry[1])
				res.Push(item)
			}
			return res
		case *jsval.Array:
			return v
		}
		jserr.Throw(jserr.Templatef("list filter: type not iterable"))
		return nil
	})

	add("lower", func(args []jsval.Value) jsval.Value {
		str := normalize(arg(args, 0), "")
		return jsval.ToLowerJS(text(str, "str", "toLowerCase"))
	})

	add("upper", func(args []jsval.Value) jsval.Value {
		str := normalize(arg(args, 0), "")
		return jsval.ToUpperJS(text(str, "str", "toUpperCase"))
	})

	add("nl2br", func(args []jsval.Value) jsval.Value {
		str := arg(args, 0)
		if jsval.IsNullish(str) {
			return ""
		}
		res := newlineRe.ReplaceAllString(text(str, "str", "replace"), "<br />\n")
		return copySafeness(str, res)
	})

	add("random", func(args []jsval.Value) jsval.Value {
		arr := arg(args, 0)
		count := jsval.ToInteger(jsval.GetProp(arr, "length"))
		if count <= 0 {
			return jsval.GetProp(arr, "0")
		}
		return jsval.GetProp(arr, strconv.Itoa(rand.Intn(count)))
	})

	selectOrReject := func(expected bool) func(args []jsval.Value) jsval.Value {
		return func(args []jsval.Value) jsval.Value {
			arr, testName, secondArg := arg(args, 0), arg(args, 1), arg(args, 2)
			name := "truthy"
			if !jsval.IsUndefined(testName) {
				name = jsval.ToString(testName)
			}
			test := e.getTest(name)
			res := jsval.NewArray()
			for _, item := range toArray(arr) {
				if jsval.StrictEquals(test.Fn(jsval.Undefined, []jsval.Value{item, secondArg}), expected) {
					res.Push(item)
				}
			}
			return res
		}
	}
	add("select", selectOrReject(true))
	add("reject", selectOrReject(false))

	add("selectattr", func(args []jsval.Value) jsval.Value {
		arr, attribute := arg(args, 0), arg(args, 1)
		key := jsval.PropertyKey(attribute)
		res := jsval.NewArray()
		for _, item := range mustArray(arr, "arr", "filter").Items {
			if jsval.ToBoolean(jsval.GetProp(item, key)) {
				res.Push(item)
			}
		}
		return res
	})

	add("rejectattr", func(args []jsval.Value) jsval.Value {
		arr, attribute := arg(args, 0), arg(args, 1)
		key := jsval.PropertyKey(attribute)
		res := jsval.NewArray()
		for _, item := range mustArray(arr, "arr", "filter").Items {
			if !jsval.ToBoolean(jsval.GetProp(item, key)) {
				res.Push(item)
			}
		}
		return res
	})

	add("replace", func(args []jsval.Value) jsval.Value {
		return replaceFilter(arg(args, 0), arg(args, 1), arg(args, 2), arg(args, 3))
	})

	add("reverse", func(args []jsval.Value) jsval.Value {
		val := arg(args, 0)
		if s, ok := val.(string); ok {
			chars := jsval.U16Chars(s)
			var b strings.Builder
			for i := len(chars) - 1; i >= 0; i-- {
				b.WriteString(chars[i])
			}
			return copySafeness(val, b.String())
		}
		items := libMap(val, func(v jsval.Value, _ int) jsval.Value { return v })
		for i, j := 0, len(items.Items)-1; i < j; i, j = i+1, j-1 {
			items.Items[i], items.Items[j] = items.Items[j], items.Items[i]
		}
		return items
	})

	add("round", func(args []jsval.Value) jsval.Value {
		val, precision, method := arg(args, 0), arg(args, 1), arg(args, 2)
		if !jsval.ToBoolean(precision) {
			precision = float64(0)
		}
		factor := math.Pow(10, jsval.ToNumber(precision))
		x := jsval.ToNumber(val) * factor
		var rounded float64
		switch {
		case jsval.StrictEquals(method, "ceil"):
			rounded = math.Ceil(x)
		case jsval.StrictEquals(method, "floor"):
			rounded = math.Floor(x)
		default:
			rounded = mathRound(x)
		}
		return rounded / factor
	})

	add("slice", func(args []jsval.Value) jsval.Value {
		return sliceFilter(arg(args, 0), arg(args, 1), arg(args, 2))
	})

	add("sum", func(args []jsval.Value) jsval.Value {
		arr, attribute, start := arg(args, 0), arg(args, 1), arg(args, 2)
		if jsval.IsUndefined(start) {
			start = float64(0)
		}
		if jsval.ToBoolean(attribute) {
			key := jsval.PropertyKey(attribute)
			arr = libMap(arr, func(v jsval.Value, _ int) jsval.Value {
				return jsval.GetProp(v, key)
			})
		}
		items := mustArray(arr, "arr", "reduce")
		var acc jsval.Value = float64(0)
		for _, item := range items.Items {
			acc = jsval.Add(acc, item)
		}
		return jsval.Add(start, acc)
	})

	e.filters["sort"] = makeMacro(
		[]string{"value", "reverse", "case_sensitive", "attribute"}, nil,
		func(args []jsval.Value, _ *jsval.Object) jsval.Value {
			return e.sortFilter(jsval.Arg(args, 0), jsval.Arg(args, 1), jsval.Arg(args, 2), jsval.Arg(args, 3))
		})

	add("string", func(args []jsval.Value) jsval.Value {
		obj := arg(args, 0)
		return copySafeness(obj, obj)
	})

	add("striptags", func(args []jsval.Value) jsval.Value {
		return striptagsFilter(arg(args, 0), arg(args, 1))
	})

	add("title", func(args []jsval.Value) jsval.Value {
		str := normalize(arg(args, 0), "")
		words := strings.Split(text(str, "str", "split"), " ")
		for i, word := range words {
			lowered := jsval.ToLowerJS(word)
			head, _ := jsval.U16At(lowered, 0)
			words[i] = jsval.ToUpperJS(head) + jsval.U16Slice(lowered, 1, jsval.U16Len(lowered))
		}
		return copySafeness(str, strings.Join(words, " "))
	})

	add("trim", func(args []jsval.Value) jsval.Value {
		str := arg(args, 0)
		return copySafeness(str, trimJS(text(str, "str", "replace")))
	})

	add("truncate", func(args []jsval.Value) jsval.Value {
		return truncateFilter(arg(args, 0), arg(args, 1), arg(args, 2), arg(args, 3))
	})

	add("urlencode", func(args []jsval.Value) jsval.Value {
		return urlencodeFilter(arg(args, 0))
	})

	add("urlize", func(args []jsval.Value) jsval.Value {
		return urlize(arg(args, 0), arg(args, 1), arg(args, 2))
	})

	add("wordcount", func(args []jsval.Value) jsval.Value {
		str := normalize(arg(args, 0), "")
		if !jsval.ToBoolean(str) {
			return jsval.Null
		}
		words := wordRe.FindAllString(text(str, "str", "match"), -1)
		if words == nil {
			return jsval.Null
		}
		return float64(len(words))
	})

	add("float", func(args []jsval.Value) jsval.Value {
		res := jsval.ParseFloatJS(arg(args, 0))
		if math.IsNaN(res) {
			return arg(args, 1)
		}
		return res
	})

	e.filters["int"] = makeMacro(
		[]string{"value", "default", "base"}, nil,
		func(args []jsval.Value, _ *jsval.Object) jsval.Value {
			value, def, base := jsval.Arg(args, 0), jsval.Arg(args, 1), jsval.Arg(args, 2)
			radix := 10
			if !jsval.IsUndefined(base) {
				radix = jsval.ToInteger(base)
			}
			res := jsval.ParseIntJS(value, radix)
			if math.IsNaN(res) {
				return def
			}
			return res
		})
}

// batchFilter groups the elements of a sequence into lists of a given size,
// filling the last one when it was given something to fill it with.
func batchFilter(arr, linecount, fillWith jsval.Value) jsval.Value {
	res := jsval.NewArray()
	tmp := jsval.NewArray()
	count := jsval.ToInteger(jsval.GetProp(arr, "length"))
	lines := jsval.ToNumber(linecount)

	for i := 0; i < count; i++ {
		if math.Mod(float64(i), lines) == 0 && len(tmp.Items) > 0 {
			res.Push(tmp)
			tmp = jsval.NewArray()
		}
		tmp.Push(jsval.GetProp(arr, strconv.Itoa(i)))
	}

	if len(tmp.Items) > 0 {
		if jsval.ToBoolean(fillWith) {
			for i := float64(len(tmp.Items)); i < lines; i++ {
				tmp.Push(fillWith)
			}
		}
		res.Push(tmp)
	}
	return res
}

// dictsortFilter turns an object into a list of key and value pairs, sorted by
// key or by value.
func dictsortFilter(val, caseSensitive, by jsval.Value) jsval.Value {
	entries, ok := enumerableEntries(val)
	if !ok {
		jserr.Throw(jserr.Templatef("dictsort filter: val must be an object"))
	}

	si := 0
	switch {
	case jsval.IsUndefined(by) || jsval.StrictEquals(by, "key"):
		si = 0
	case jsval.StrictEquals(by, "value"):
		si = 1
	default:
		jserr.Throw(jserr.Templatef("dictsort filter: You can only sort by either key or value"))
	}

	res := jsval.NewArray()
	for _, entry := range entries {
		res.Push(jsval.NewArray(entry[0], entry[1]))
	}

	jsval.Sort(res.Items, func(t1, t2 jsval.Value) float64 {
		a := jsval.GetProp(t1, strconv.Itoa(si))
		b := jsval.GetProp(t2, strconv.Itoa(si))
		if !jsval.ToBoolean(caseSensitive) {
			if s, isString := a.(string); isString {
				a = jsval.ToUpperJS(s)
			}
			if s, isString := b.(string); isString {
				b = jsval.ToUpperJS(s)
			}
		}
		switch {
		case jsval.GreaterThan(a, b):
			return 1
		case jsval.StrictEquals(a, b):
			return 0
		}
		return -1
	})
	return res
}

// sliceFilter cuts a sequence into a given number of lists of about the same
// size. A string is cut with the slice method of a string, so the parts are
// strings too.
func sliceFilter(arr, slices, fillWith jsval.Value) jsval.Value {
	count := jsval.ToNumber(jsval.GetProp(arr, "length"))
	sliceLength := math.Floor(count / jsval.ToNumber(slices))
	extra := math.Mod(count, jsval.ToNumber(slices))

	cut := sliceCutter(arr)

	res := jsval.NewArray()
	offset := float64(0)
	for i := float64(0); i < jsval.ToNumber(slices); i++ {
		start := offset + i*sliceLength
		if i < extra {
			offset++
		}
		end := offset + (i+1)*sliceLength
		currSlice := cut(start, end)
		if jsval.ToBoolean(fillWith) && i >= extra {
			if items, ok := currSlice.(*jsval.Array); ok {
				items.Push(fillWith)
			} else {
				currSlice = jsval.Add(currSlice, fillWith)
			}
		}
		res.Push(currSlice)
	}
	return res
}

// sliceCutter returns the function that cuts a part out of a value, which the
// slice filter calls as the slice method of the value.
func sliceCutter(val jsval.Value) func(start, end float64) jsval.Value {
	switch v := val.(type) {
	case string:
		return func(start, end float64) jsval.Value {
			return jsval.U16Slice(v, clampIndex(start, jsval.U16Len(v)), clampIndex(end, jsval.U16Len(v)))
		}
	case *jsval.SafeString:
		return func(start, end float64) jsval.Value {
			n := jsval.U16Len(v.Val)
			return jsval.U16Slice(v.Val, clampIndex(start, n), clampIndex(end, n))
		}
	case *jsval.Array:
		return func(start, end float64) jsval.Value {
			return sliceItems(v.Items, start, end)
		}
	}
	throwNoMethod(val, "arr", "slice")
	return nil
}

// striptagsFilter removes the HTML tags of a text and squashes the whitespace
// that is left.
func striptagsFilter(input, preserveLinebreaks jsval.Value) jsval.Value {
	input = normalize(input, "")
	stripped := htmlTagRe.ReplaceAllString(text(input, "input", "replace"), "")
	trimmed := trimJS(stripped)

	var res string
	if jsval.ToBoolean(preserveLinebreaks) {
		res = lineEdgeSpaceRe.ReplaceAllString(trimmed, "")
		res = multiSpaceRe.ReplaceAllString(res, " ")
		res = strings.ReplaceAll(res, "\r\n", "\n")
		res = manyNewlinesRe.ReplaceAllString(res, "\n\n")
	} else {
		res = whitespaceRunRe.ReplaceAllString(trimmed, " ")
	}
	return copySafeness(input, res)
}

// truncateFilter shortens a text, by default at the last word that fits.
func truncateFilter(orig, length, killwords, end jsval.Value) jsval.Value {
	input := normalize(orig, "")
	if !jsval.ToBoolean(length) {
		length = float64(255)
	}
	if jsval.LessOrEqual(jsval.GetProp(input, "length"), length) {
		return input
	}

	n := jsval.ToInteger(length)
	var res string
	if jsval.ToBoolean(killwords) {
		res = jsval.U16Slice(text(input, "input", "substring"), 0, n)
	} else {
		s := text(input, "input", "lastIndexOf")
		idx := jsval.U16LastIndexOf(s, " ", n)
		if idx == -1 {
			idx = n
		}
		res = jsval.U16Slice(s, 0, idx)
	}

	if jsval.IsNullish(end) {
		res += "..."
	} else {
		res += jsval.ToString(end)
	}
	return copySafeness(orig, res)
}

// urlencodeFilter escapes a string, or the keys and values of a sequence or an
// object, for a query string.
func urlencodeFilter(obj jsval.Value) jsval.Value {
	if s, ok := obj.(string); ok {
		return encodeURIComponent(s)
	}

	var pairs [][2]jsval.Value
	if arr, ok := obj.(*jsval.Array); ok {
		for _, item := range arr.Items {
			pairs = append(pairs, destructurePair(item))
		}
	} else {
		pairs = entriesOf(obj)
	}

	parts := make([]string, len(pairs))
	for i, pair := range pairs {
		parts[i] = encodeURIComponent(jsval.ToString(pair[0])) + "=" +
			encodeURIComponent(jsval.ToString(pair[1]))
	}
	return strings.Join(parts, "&")
}

// sortFilter sorts a copy of a sequence, by an attribute when one is given.
func (e *Env) sortFilter(arr, reversed, caseSens, attribute jsval.Value) jsval.Value {
	array := libMap(arr, func(v jsval.Value, _ int) jsval.Value { return v })
	getAttribute := attrGetter(attribute)
	byAttribute := jsval.ToBoolean(attribute)

	jsval.Sort(array.Items, func(a, b jsval.Value) float64 {
		x, y := a, b
		if byAttribute {
			x = getAttribute(a)
			y = getAttribute(b)
		}
		if e.opts.ThrowOnUndefined && byAttribute && (jsval.IsUndefined(x) || jsval.IsUndefined(y)) {
			jserr.ThrowType("sort: attribute \"%s\" resolved to undefined", jsval.ToString(attribute))
		}
		if !jsval.ToBoolean(caseSens) && jsval.IsString(x) && jsval.IsString(y) {
			x = jsval.ToLowerJS(x.(string))
			y = jsval.ToLowerJS(y.(string))
		}
		switch {
		case jsval.LessThan(x, y):
			if jsval.ToBoolean(reversed) {
				return 1
			}
			return -1
		case jsval.GreaterThan(x, y):
			if jsval.ToBoolean(reversed) {
				return -1
			}
			return 1
		}
		return 0
	})
	return array
}

// replaceFilter implements the replace filter.
func replaceFilter(str, old, new_, maxCount jsval.Value) jsval.Value {
	originalStr := str

	if re, ok := old.(*jsval.RegExp); ok {
		return re.ReplaceAllJS(text(str, "str", "replace"), jsval.ToString(new_))
	}

	count := -1
	if !jsval.IsUndefined(maxCount) {
		count = jsval.ToInteger(maxCount)
	}

	// Numbers in the search term become strings; anything else that is not a
	// string leaves the value alone.
	switch v := old.(type) {
	case float64:
		old = jsval.NumberToString(v)
	case string:
	default:
		return str
	}

	// Numbers in the subject become strings too.
	if v, ok := str.(float64); ok {
		str = jsval.NumberToString(v)
	}

	var subject string
	switch v := str.(type) {
	case string:
		subject = v
	case *jsval.SafeString:
		subject = v.Val
	default:
		return str
	}

	needle := old.(string)
	replacement := jsval.ToString(new_)

	if needle == "" {
		// The empty search term behaves like it does in Python: the
		// replacement lands between every character.
		return copySafeness(str, replacement+strings.Join(jsval.U16Chars(subject), replacement)+replacement)
	}

	nextIndex := strings.Index(subject, needle)
	if count == 0 || nextIndex == -1 {
		return str
	}

	var res strings.Builder
	pos := 0
	replacements := 0
	for nextIndex > -1 && (count == -1 || replacements < count) {
		res.WriteString(subject[pos:nextIndex])
		res.WriteString(replacement)
		pos = nextIndex + len(needle)
		replacements++
		rest := strings.Index(subject[pos:], needle)
		if rest == -1 {
			nextIndex = -1
		} else {
			nextIndex = pos + rest
		}
	}
	if pos < len(subject) {
		res.WriteString(subject[pos:])
	}

	return copySafeness(originalStr, res.String())
}

// urlize turns the links of a text into anchors.
func urlize(str, length, nofollow jsval.Value) jsval.Value {
	limit := -1
	if n, ok := length.(float64); ok && !math.IsNaN(n) {
		limit = int(n)
	}
	noFollowAttr := ""
	if jsval.StrictEquals(nofollow, true) {
		noFollowAttr = ` rel="nofollow"`
	}

	var out strings.Builder
	for _, word := range splitKeepingSpace(text(str, "str", "split")) {
		if word == "" {
			continue
		}
		possibleURL := word
		if m := puncRe.FindStringSubmatch(word); m != nil {
			possibleURL = m[1]
		}
		shortURL := possibleURL
		if limit >= 0 {
			shortURL = jsval.U16Slice(possibleURL, 0, limit)
		}

		switch {
		case httpHTTPSRe.MatchString(possibleURL):
			out.WriteString(`<a href="` + possibleURL + `"` + noFollowAttr + `>` + shortURL + `</a>`)
		case wwwRe.MatchString(possibleURL):
			out.WriteString(`<a href="http://` + possibleURL + `"` + noFollowAttr + `>` + shortURL + `</a>`)
		case emailRe.MatchString(possibleURL):
			out.WriteString(`<a href="mailto:` + possibleURL + `">` + possibleURL + `</a>`)
		case tldRe.MatchString(possibleURL):
			out.WriteString(`<a href="http://` + possibleURL + `"` + noFollowAttr + `>` + shortURL + `</a>`)
		default:
			out.WriteString(word)
		}
	}
	return out.String()
}

// splitKeepingSpace splits a text on runs of whitespace, keeping the runs as
// their own parts, the way a split with a capturing separator does.
func splitKeepingSpace(s string) []string {
	var parts []string
	last := 0
	for _, loc := range whitespaceRunRe.FindAllStringIndex(s, -1) {
		parts = append(parts, s[last:loc[0]], s[loc[0]:loc[1]])
		last = loc[1]
	}
	return append(parts, s[last:])
}

// destructurePair reads the key and the value of an entry the urlencode
// filter was given.
func destructurePair(item jsval.Value) [2]jsval.Value {
	switch v := item.(type) {
	case *jsval.Array:
		return [2]jsval.Value{v.Get(0), v.Get(1)}
	case string:
		chars := jsval.U16Chars(v)
		pair := [2]jsval.Value{jsval.Undefined, jsval.Undefined}
		if len(chars) > 0 {
			pair[0] = chars[0]
		}
		if len(chars) > 1 {
			pair[1] = chars[1]
		}
		return pair
	}
	jserr.ThrowType("%s is not iterable (cannot read property Symbol(Symbol.iterator))",
		describeValue(item))
	return [2]jsval.Value{}
}

// describeValue names a value the way V8 names it in the message of a failed
// destructuring: a primitive is named with its type and its text, an object
// or a function only with its type.
func describeValue(val jsval.Value) string {
	switch v := val.(type) {
	case nil:
		return "undefined"
	case bool:
		return "boolean " + jsval.ToString(v)
	case float64:
		return "number " + jsval.NumberToString(v)
	case string:
		return "string " + v
	case *jsval.Function:
		return "function"
	}
	if jsval.IsUndefined(val) {
		return "undefined"
	}
	if jsval.IsNull(val) {
		return "object null"
	}
	return "object"
}

// sliceItems copies the elements between two indexes.
func sliceItems(items []jsval.Value, start, end float64) *jsval.Array {
	from := clampIndex(start, len(items))
	to := clampIndex(end, len(items))
	if to < from {
		to = from
	}
	return jsval.NewArray(append([]jsval.Value{}, items[from:to]...)...)
}

func clampIndex(v float64, length int) int {
	if math.IsNaN(v) || v < 0 {
		return 0
	}
	if int(v) > length {
		return length
	}
	return int(v)
}

// mathRound rounds like Math.round, which rounds a half up.
func mathRound(x float64) float64 {
	return math.Floor(x + 0.5)
}

// jsonIndent returns the indentation the dump filter was asked for.
func jsonIndent(spaces jsval.Value) string {
	switch v := spaces.(type) {
	case float64:
		n := int(math.Floor(v))
		if n > 10 {
			n = 10
		}
		if n < 1 {
			return ""
		}
		return strings.Repeat(" ", n)
	case string:
		return jsval.U16Slice(v, 0, 10)
	}
	return ""
}

// trimJS removes the whitespace at both ends, as the trim filter does.
func trimJS(s string) string {
	return strings.Trim(s, jsWhitespaceChars)
}

// encodeURIComponent escapes a string the way the global function of the same
// name does.
func encodeURIComponent(s string) string {
	const unreserved = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.!~*'()"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if strings.IndexByte(unreserved, c) != -1 {
			b.WriteByte(c)
			continue
		}
		b.WriteString("%")
		const hex = "0123456789ABCDEF"
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&0x0f])
	}
	return b.String()
}

// jsWhitespaceChars is the set of characters JavaScript's \s matches.
const jsWhitespaceChars = " \t\n\v\f\r\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"

// The expressions the filters of the original use.
var (
	newlineRe       = regexp.MustCompile(`\r\n|\n`)
	htmlTagRe       = regexp.MustCompile(`(?is)</?[a-z][a-z0-9]*\b[^>]*>|<!--.*?-->`)
	lineEdgeSpaceRe = regexp.MustCompile(`(?m)^ +| +$`)
	multiSpaceRe    = regexp.MustCompile(` +`)
	manyNewlinesRe  = regexp.MustCompile("\n\n\n+")
	whitespaceRunRe = regexp.MustCompile("[" + jsSpaceClassBody + "]+")
	wordRe          = regexp.MustCompile(`\w+`)
	puncRe          = regexp.MustCompile(`^(?:\(|<|&lt;)?(.*?)(?:\.|,|\)|\n|&gt;)?$`)
	emailRe         = regexp.MustCompile("(?i)^[\\w.!#$%&'*+\\-/=?^`{|}~]+@[a-z\\d\\-]+(\\.[a-z\\d\\-]+)+$")
	httpHTTPSRe     = regexp.MustCompile(`^https?://`)
	wwwRe           = regexp.MustCompile(`^www\.`)
	tldRe           = regexp.MustCompile(`\.(?:org|net|com)(?::|/|$)`)
)

// jsSpaceClassBody is the body of a character class matching what \s matches
// in JavaScript.
const jsSpaceClassBody = `\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`
