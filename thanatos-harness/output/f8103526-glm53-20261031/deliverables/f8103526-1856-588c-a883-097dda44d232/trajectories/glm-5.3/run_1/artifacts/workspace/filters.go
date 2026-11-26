package nunjucks

import (
	"math"
	"strings"
)

// filterEntry is a named filter.
type filterEntry struct {
	name string
	fn   filterFn
}

// builtinFilters returns every filter of the original, including the aliases.
func builtinFilters() []filterEntry {
	entries := []filterEntry{
		{"abs", filterAbs},
		{"batch", filterBatch},
		{"capitalize", filterCapitalize},
		{"center", filterCenter},
		{"default", filterDefault},
		{"d", filterDefault},
		{"dictsort", filterDictsort},
		{"dump", filterDump},
		{"escape", filterEscape},
		{"e", filterEscape},
		{"safe", filterSafe},
		{"first", filterFirst},
		{"forceescape", filterForceescape},
		{"groupby", filterGroupby},
		{"indent", filterIndent},
		{"join", filterJoin},
		{"last", filterLast},
		{"length", filterLength},
		{"list", filterList},
		{"lower", filterLower},
		{"nl2br", filterNl2br},
		{"random", filterRandom},
		{"reject", makeSelectReject(false)},
		{"rejectattr", filterRejectattr},
		{"select", makeSelectReject(true)},
		{"selectattr", filterSelectattr},
		{"replace", filterReplace},
		{"reverse", filterReverse},
		{"round", filterRound},
		{"slice", filterSlice},
		{"sum", filterSum},
		{"sort", filterSort},
		{"string", filterString},
		{"striptags", filterStriptags},
		{"title", filterTitle},
		{"trim", filterTrim},
		{"truncate", filterTruncate},
		{"upper", filterUpper},
		{"urlencode", filterUrlencode},
		{"urlize", filterUrlize},
		{"wordcount", filterWordcount},
		{"float", filterFloat},
		{"int", filterInt},
	}
	return entries
}

// normalize returns the default value when the input is null, undefined or
// false, matching the helper of the original.
func normalize(v Value, def Value) Value {
	if isNullOrUndefined(v) {
		return def
	}
	if b, ok := v.(Bool); ok && !bool(b) {
		return def
	}
	return v
}

// arg returns the i-th argument or undefined.
func arg(args []Value, i int) Value {
	if len(args) > i {
		return args[i]
	}
	return Undefined{}
}

// filterAbs implements the abs filter, which is Math.abs and so coerces.
func filterAbs(ctx *Context, args []Value) (Value, *jsError) {
	n, _ := toNumber(arg(args, 0))
	return Num(math.Abs(n)), nil
}

// filterBatch implements the batch filter.
func filterBatch(ctx *Context, args []Value) (Value, *jsError) {
	arr, ok := arrayArg(args, 0)
	if !ok {
		return &Arr{}, nil
	}
	count := int(toNumeric(arg(args, 1)))
	if count == 0 {
		count = 0
	}
	var fillWith Value
	if len(args) > 2 {
		fillWith = args[2]
	} else {
		fillWith = Undefined{}
	}
	var res []*Arr
	var tmp *Arr
	for i, item := range arr.Items {
		if i%count == 0 && tmp != nil && len(tmp.Items) > 0 {
			res = append(res, tmp)
			tmp = nil
		}
		if tmp == nil {
			tmp = &Arr{}
		}
		tmp.Items = append(tmp.Items, item)
	}
	if tmp != nil && len(tmp.Items) > 0 {
		if truthy(fillWith) {
			for i := len(tmp.Items); i < count; i++ {
				tmp.Items = append(tmp.Items, fillWith)
			}
		}
		res = append(res, tmp)
	}
	out := &Arr{}
	for _, group := range res {
		out.Items = append(out.Items, group)
	}
	return out, nil
}

// arrayArg returns the array argument of a filter, which the original indexes
// into without checking.
func arrayArg(args []Value, i int) (*Arr, bool) {
	if len(args) <= i {
		return &Arr{}, true
	}
	switch t := arg(args, i).(type) {
	case *Arr:
		return t, true
	case Str:
		// String indexing walks the code units, as it does in the original.
		out := &Arr{}
		for _, unit := range splitByUnits(string(t)) {
			out.Items = append(out.Items, Str(unit))
		}
		return out, true
	}
	return &Arr{}, false
}

// filterCapitalize implements the capitalize filter.
func filterCapitalize(ctx *Context, args []Value) (Value, *jsError) {
	s := normalize(arg(args, 0), Str(""))
	str := toLowerJS(toString(s))
	if str == "" {
		return Str(""), nil
	}
	first, _ := strUnitAt(str, 0)
	rest := sliceByUnits(str, 1, jsStrLen(str))
	return copySafeness(s, toUpperJS(first)+rest), nil
}

// filterCenter implements the center filter.
func filterCenter(ctx *Context, args []Value) (Value, *jsError) {
	s := normalize(arg(args, 0), Str(""))
	str := toString(s)
	width := int(toNumeric(arg(args, 1)))
	if width == 0 || isUndefined(arg(args, 1)) {
		width = 80
	}
	length := jsStrLen(str)
	if length >= width {
		return s, nil
	}
	spaces := width - length
	pre := repeatCount(float64(spaces)/2 - float64(spaces%2))
	post := repeatCount(float64(spaces) / 2)
	return copySafeness(s, repeatSpaces(pre)+str+repeatSpaces(post)), nil
}

// filterDefault implements the default filter.
func filterDefault(ctx *Context, args []Value) (Value, *jsError) {
	val := arg(args, 0)
	def := arg(args, 1)
	if len(args) > 2 && truthy(args[2]) {
		if truthy(val) {
			return val, nil
		}
		return def, nil
	}
	if !isUndefined(val) {
		return val, nil
	}
	return def, nil
}

// repeatCount is the number of iterations of the original's repeat loop.
func repeatCount(n float64) int {
	count := int(n)
	if float64(count) < n {
		count++
	}
	return count
}

// repeatSpaces repeats a space as often as the original, whose loop
// stops once the counter reaches the count, rounding fractional counts
// up.
func repeatSpaces(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteByte(' ')
	}
	return b.String()
}

// filterDictsort implements the dictsort filter.
func filterDictsort(ctx *Context, args []Value) (Value, *jsError) {
	val := arg(args, 0)
	if !isObjectLike(val) {
		return nil, newTemplateError("dictsort filter: val must be an object", nil, nil)
	}
	obj := val.(*Obj)
	caseSensitive := truthy(arg(args, 1))
	by := toString(arg(args, 2))
	if isUndefined(arg(args, 2)) {
		by = "key"
	}
	var si int
	switch by {
	case "key":
		si = 0
	case "value":
		si = 1
	default:
		return nil, newTemplateError("dictsort filter: You can only sort by either key or value", nil, nil)
	}

	type pair struct {
		key Value
		val Value
	}
	var pairs []pair
	for _, k := range obj.Keys() {
		v, _ := obj.Get(k)
		pairs = append(pairs, pair{Str(k), v})
	}
	sortValues(pairs, func(a, b pair) int {
		x, y := a.key, b.key
		if si == 1 {
			x, y = a.val, b.val
		}
		if !caseSensitive {
			if isStringLike(x) {
				x = Str(toUpperJS(toString(x)))
			}
			if isStringLike(y) {
				y = Str(toUpperJS(toString(y)))
			}
		}
		return jsCompare(x, y)
	})

	out := &Arr{}
	for _, p := range pairs {
		out.Items = append(out.Items, &Arr{Items: []Value{p.key, p.val}})
	}
	return out, nil
}

// jsCompare compares two values the way the array sort of the original does:
// greater, equal or less.
func jsCompare(a, b Value) int {
	pa, pb := toPrimitive(a), toPrimitive(b)
	if isNumber(pa) && isNumber(pb) {
		x, y := float64(pa.(Num)), float64(pb.(Num))
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	}
	x, y := toString(pa), toString(pb)
	xu, yu := strUnits(x), strUnits(y)
	for i := 0; i < len(xu) && i < len(yu); i++ {
		if xu[i] != yu[i] {
			if xu[i] < yu[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(xu) < len(yu):
		return -1
	case len(xu) > len(yu):
		return 1
	}
	return 0
}

// sortValues sorts a slice with a comparison function using insertion order
// stability.
func sortValues[T any](items []T, cmp func(a, b T) int) {
	// Stable insertion sort keeps the order of equal elements, which the
	// original relies on for its array sort.
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && cmp(items[j], items[j-1]) < 0; j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
}

// filterDump implements the dump filter.
func filterDump(ctx *Context, args []Value) (Value, *jsError) {
	var spaces Value
	if len(args) > 1 {
		spaces = args[1]
	}
	return Str(stringifyValue(arg(args, 0), spaces)), nil
}

// filterEscape implements the escape filter, which respects SafeStrings.
func filterEscape(ctx *Context, args []Value) (Value, *jsError) {
	val := arg(args, 0)
	if isSafeString(val) {
		return val, nil
	}
	s := Str("")
	if !isNullOrUndefined(val) {
		s = Str(toString(val))
	}
	return markSafe(Str(escapeHTML(string(s)))), nil
}

// filterSafe implements the safe filter.
func filterSafe(ctx *Context, args []Value) (Value, *jsError) {
	val := arg(args, 0)
	if isSafeString(val) {
		return val, nil
	}
	s := Str("")
	if !isNullOrUndefined(val) {
		s = Str(toString(val))
	}
	return markSafe(s), nil
}

// filterForceescape implements the forceescape filter.
func filterForceescape(ctx *Context, args []Value) (Value, *jsError) {
	val := arg(args, 0)
	s := Str("")
	if !isNullOrUndefined(val) {
		s = Str(toString(val))
	}
	return markSafe(Str(escapeHTML(string(s)))), nil
}

// filterFirst implements the first filter.
func filterFirst(ctx *Context, args []Value) (Value, *jsError) {
	arr, _ := arrayArg(args, 0)
	if len(arr.Items) == 0 {
		return Undefined{}, nil
	}
	return arr.Items[0], nil
}

// filterGroupby implements the groupby filter.
func filterGroupby(ctx *Context, args []Value) (Value, *jsError) {
	arr, ok := arrayArg(args, 0)
	if !ok {
		arr = &Arr{}
	}
	attr := arg(args, 1)
	throwOnUndefined := ctx.env.opts.ThrowOnUndefined
	result := NewObj()
	for i, item := range arr.Items {
		key := attrGetterValue(item, attr, i)
		if isUndefined(key) && throwOnUndefined {
			return nil, newTypeError("groupby: attribute \"" + toString(attr) + "\" resolved to undefined")
		}
		keyStr := keyOf(key)
		group, present := result.Get(keyStr)
		if !present {
			group = &Arr{}
			result.Set(keyStr, group)
		}
		group.(*Arr).Items = append(group.(*Arr).Items, item)
	}
	return result, nil
}

// attrGetterValue resolves a dotted attribute path on an item, as the helper
// of the original does.
func attrGetterValue(item Value, attr Value, i int) Value {
	attrStr := toString(attr)
	var cur Value = item
	for _, part := range strings.Split(attrStr, ".") {
		obj, ok := cur.(*Obj)
		if !ok {
			return Undefined{}
		}
		v, present := obj.Get(part)
		if !present {
			return Undefined{}
		}
		cur = v
	}
	return cur
}

// filterIndent implements the indent filter.
func filterIndent(ctx *Context, args []Value) (Value, *jsError) {
	s := normalize(arg(args, 0), Str(""))
	str := toString(s)
	if str == "" {
		return Str(""), nil
	}
	width := 4
	if len(args) > 1 && !isUndefined(args[1]) {
		width = int(toNumeric(args[1]))
	}
	indentFirst := len(args) > 2 && truthy(args[2])
	sp := strings.Repeat(" ", width)
	lines := strings.Split(str, "\n")
	var b strings.Builder
	for i, line := range lines {
		if i > 0 {
			b.WriteString("\n")
		}
		if i == 0 && !indentFirst {
			b.WriteString(line)
			continue
		}
		b.WriteString(sp)
		b.WriteString(line)
	}
	return copySafeness(s, b.String()), nil
}

// filterJoin implements the join filter.
func filterJoin(ctx *Context, args []Value) (Value, *jsError) {
	arr, _ := arrayArg(args, 0)
	del := ""
	if len(args) > 1 && !isUndefined(args[1]) {
		del = toString(args[1])
	}
	items := arr.Items
	if len(args) > 2 && truthy(args[2]) {
		// The third argument is an attribute to join on.
		attr := args[2]
		items = make([]Value, 0, len(arr.Items))
		for _, v := range arr.Items {
			items = append(items, memberLookup(v, attr))
		}
	}
	var b strings.Builder
	for i, item := range items {
		if i > 0 {
			b.WriteString(del)
		}
		b.WriteString(toString(item))
	}
	return Str(b.String()), nil
}

// filterLast implements the last filter.
func filterLast(ctx *Context, args []Value) (Value, *jsError) {
	arr, _ := arrayArg(args, 0)
	if len(arr.Items) == 0 {
		return Undefined{}, nil
	}
	return arr.Items[len(arr.Items)-1], nil
}

// filterLength implements the length filter.
func filterLength(ctx *Context, args []Value) (Value, *jsError) {
	val := normalize(arg(args, 0), Str(""))
	switch t := val.(type) {
	case *Obj:
		return Num(float64(len(t.Keys()))), nil
	case *Arr:
		return Num(float64(len(t.Items))), nil
	case Str:
		return Num(float64(jsStrLen(string(t)))), nil
	case SafeStr:
		return Num(float64(jsStrLen(t.S))), nil
	case *Func, *RegExp:
		return Undefined{}, nil
	}
	return Undefined{}, nil
}

// filterList implements the list filter.
func filterList(ctx *Context, args []Value) (Value, *jsError) {
	val := arg(args, 0)
	switch t := val.(type) {
	case Str:
		out := &Arr{}
		for _, unit := range splitByUnits(string(t)) {
			out.Items = append(out.Items, Str(unit))
		}
		return out, nil
	case SafeStr:
		// A SafeString is an object, so the filter walks its own keys.
		return &Arr{Items: []Value{&Obj{}}}, nil
	case *Obj:
		out := &Arr{}
		for _, k := range t.Keys() {
			v, _ := t.Get(k)
			entry := NewObj()
			entry.Set("key", Str(k))
			entry.Set("value", v)
			out.Items = append(out.Items, entry)
		}
		return out, nil
	case *Arr:
		return t, nil
	case Undefined, Null:
		return nil, newTemplateError("list filter: type not iterable", nil, nil)
	}
	return nil, newTemplateError("list filter: type not iterable", nil, nil)
}

// filterLower implements the lower filter.
func filterLower(ctx *Context, args []Value) (Value, *jsError) {
	s := normalize(arg(args, 0), Str(""))
	return Str(toLowerJS(toString(s))), nil
}

// filterNl2br implements the nl2br filter.
func filterNl2br(ctx *Context, args []Value) (Value, *jsError) {
	val := arg(args, 0)
	if isNullOrUndefined(val) {
		return Str(""), nil
	}
	return copySafeness(val, replaceLineBreaks(toString(val))), nil
}

// replaceLineBreaks replaces line breaks with br tags.
func replaceLineBreaks(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\r' && i+1 < len(s) && s[i+1] == '\n' {
			b.WriteString("<br />\n")
			i++
			continue
		}
		if s[i] == '\n' {
			b.WriteString("<br />\n")
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// filterRandom implements the random filter, which returns undefined for empty
// input rather than crashing.
func filterRandom(ctx *Context, args []Value) (Value, *jsError) {
	arr, _ := arrayArg(args, 0)
	if len(arr.Items) == 0 {
		return Undefined{}, nil
	}
	idx := pseudoRandom(len(arr.Items))
	return arr.Items[idx], nil
}

// pseudoRandom picks a reproducible element so that runs are deterministic.
func pseudoRandom(n int) int {
	if n <= 0 {
		return 0
	}
	return int(rngState()) % n
}

// rngState produces a deterministic sequence of values.
var rngCounter uint64 = 0x9E3779B97F4A7C15

func rngState() uint64 {
	rngCounter = rngCounter*6364136223846793005 + 1442695040888963407
	return rngCounter >> 33
}

// makeSelectReject builds the select and reject filters.
func makeSelectReject(expected bool) filterFn {
	return func(ctx *Context, args []Value) (Value, *jsError) {
		arr, _ := arrayArg(args, 0)
		testName := "truthy"
		if len(args) > 1 && !isUndefined(args[1]) {
			testName = toString(args[1])
		}
		var secondArg Value = Undefined{}
		if len(args) > 2 {
			secondArg = args[2]
		}
		test, err := ctx.env.getTest(testName)
		if err != nil {
			return nil, err
		}
		out := &Arr{}
		for _, item := range arr.Items {
			res, err := test(ctx, []Value{item, secondArg})
			if err != nil {
				return nil, err
			}
			if strictEqual(res, Bool(expected)) {
				out.Items = append(out.Items, item)
			}
		}
		return out, nil
	}
}

// filterRejectattr implements the rejectattr filter.
func filterRejectattr(ctx *Context, args []Value) (Value, *jsError) {
	return attrFilter(args, false)
}

// filterSelectattr implements the selectattr filter.
func filterSelectattr(ctx *Context, args []Value) (Value, *jsError) {
	return attrFilter(args, true)
}

// attrFilter implements selectattr and rejectattr.
func attrFilter(args []Value, want bool) (Value, *jsError) {
	arr, _ := arrayArg(args, 0)
	attr := arg(args, 1)
	out := &Arr{}
	for _, item := range arr.Items {
		v := memberLookup(item, attr)
		if truthy(v) == want {
			out.Items = append(out.Items, item)
		}
	}
	return out, nil
}

// filterReplace implements the replace filter, including its short circuits and
// its Python style handling of an empty search string.
func filterReplace(ctx *Context, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Undefined{}, nil
	}
	original := args[0]
	str := original
	old := arg(args, 1)
	newStr := arg(args, 2)

	if re, ok := old.(*RegExp); ok {
		res, err := strReplace(toString(str), []Value{re, newStr})
		if err != nil {
			return nil, err
		}
		return res, nil
	}

	maxCount := -1
	if len(args) > 3 {
		if isUndefined(args[3]) {
			maxCount = -1
		} else {
			maxCount = int(toNumeric(args[3]))
		}
	}

	// Numbers in the search term become strings; anything else that is not a
	// string returns the input unchanged.
	switch old.(type) {
	case Num:
		old = Str(formatNum(float64(old.(Num))))
	case Str:
	default:
		return str, nil
	}
	if isSafeString(str) {
		// SafeStrings stay as they are for the string checks below.
	}
	switch t := str.(type) {
	case Num:
		str = Str(formatNum(float64(t)))
	case Str, SafeStr:
	default:
		return str, nil
	}

	search := toString(old)
	replacement := toString(newStr)
	subject := toString(str)

	if search == "" {
		return copySafeness(str, replacement+strings.Join(splitByUnits(subject), replacement)+replacement), nil
	}

	if maxCount == 0 || !strings.Contains(subject, search) {
		return str, nil
	}

	var b strings.Builder
	pos := 0
	count := 0
	next := indexByUnits(subject, search, 0)
	for next > -1 && (maxCount == -1 || count < maxCount) {
		b.WriteString(sliceByUnits(subject, pos, next))
		b.WriteString(replacement)
		pos = next + jsStrLen(search)
		count++
		next = indexByUnits(subject, search, pos)
	}
	if pos < jsStrLen(subject) {
		b.WriteString(sliceByUnits(subject, pos, jsStrLen(subject)))
	}
	return copySafeness(original, b.String()), nil
}

// filterReverse implements the reverse filter.
func filterReverse(ctx *Context, args []Value) (Value, *jsError) {
	val := arg(args, 0)
	if isStringLike(val) {
		units := splitByUnits(toString(val))
		var b strings.Builder
		for i := len(units) - 1; i >= 0; i-- {
			b.WriteString(units[i])
		}
		return copySafeness(val, b.String()), nil
	}
	arr, _ := arrayArg(args, 0)
	items := make([]Value, 0, len(arr.Items))
	for i := len(arr.Items) - 1; i >= 0; i-- {
		items = append(items, arr.Items[i])
	}
	return &Arr{Items: items}, nil
}

// filterRound implements the round filter.
func filterRound(ctx *Context, args []Value) (Value, *jsError) {
	val := toNumeric(arg(args, 0))
	precision := 0
	if len(args) > 1 && !isUndefined(args[1]) {
		precision = int(toNumeric(args[1]))
	}
	method := "common"
	if len(args) > 2 && !isUndefined(args[2]) {
		method = toString(args[2])
	}
	factor := math.Pow(10, float64(precision))
	var rounder func(float64) float64
	switch method {
	case "ceil":
		rounder = math.Ceil
	case "floor":
		rounder = math.Floor
	default:
		rounder = jsRound
	}
	return Num(rounder(val*factor) / factor), nil
}

// filterSlice implements the slice filter.
func filterSlice(ctx *Context, args []Value) (Value, *jsError) {
	arr, _ := arrayArg(args, 0)
	slices := int(toNumeric(arg(args, 1)))
	if slices <= 0 {
		return &Arr{}, nil
	}
	var fillWith Value
	if len(args) > 2 && !isUndefined(args[2]) {
		fillWith = args[2]
	}
	sliceLength := len(arr.Items) / slices
	extra := len(arr.Items) % slices
	var res []*Arr
	offset := 0
	for i := 0; i < slices; i++ {
		start := offset + i*sliceLength
		if i < extra {
			offset++
		}
		end := offset + (i+1)*sliceLength
		curr := &Arr{}
		if start <= end && end <= len(arr.Items) {
			curr.Items = append(curr.Items, arr.Items[start:end]...)
		}
		if truthy(fillWith) && i >= extra {
			curr.Items = append(curr.Items, fillWith)
		}
		res = append(res, curr)
	}
	out := &Arr{}
	for _, group := range res {
		out.Items = append(out.Items, group)
	}
	return out, nil
}

// filterSum implements the sum filter.
func filterSum(ctx *Context, args []Value) (Value, *jsError) {
	arr, _ := arrayArg(args, 0)
	items := arr.Items
	if len(args) > 1 && truthy(args[1]) {
		attr := args[1]
		items = make([]Value, 0, len(arr.Items))
		for _, v := range arr.Items {
			items = append(items, memberLookup(v, attr))
		}
	}
	total := 0.0
	for _, item := range items {
		n, _ := toNumber(item)
		total += n
	}
	start := 0.0
	if len(args) > 2 && !isUndefined(args[2]) {
		start = toNumeric(args[2])
	}
	return Num(start + total), nil
}

// filterSort implements the sort filter, which the original builds as a
// macro, so it also accepts its options as keyword arguments.
func filterSort(ctx *Context, args []Value) (Value, *jsError) {
	arr, _ := arrayArg(args, 0)
	positional, kwargs := splitMacroArgs(args)
	var reversed bool
	var caseSens bool
	var attr Value = Undefined{}
	if len(positional) > 1 {
		reversed = truthy(positional[1])
	}
	if len(positional) > 2 {
		caseSens = truthy(positional[2])
	}
	if len(positional) > 3 {
		attr = positional[3]
	}
	if kwargs != nil {
		if v, present := kwargs.Get("reverse"); present {
			reversed = truthy(v)
		}
		if v, present := kwargs.Get("case_sensitive"); present {
			caseSens = truthy(v)
		}
		if v, present := kwargs.Get("attribute"); present {
			attr = v
		}
	}
	throwOnUndefined := ctx.env.opts.ThrowOnUndefined

	items := make([]Value, len(arr.Items))
	copy(items, arr.Items)

	sortValues(items, func(a, b Value) int {
		x, y := a, b
		if !isUndefined(attr) {
			x, y = attrGetterValue(a, attr, 0), attrGetterValue(b, attr, 0)
		}
		if throwOnUndefined && !isUndefined(attr) && (isUndefined(x) || isUndefined(y)) {
			panic(newTypeError("sort: attribute " + toString(attr) + " resolved to undefined"))
		}
		if !caseSens && isStringLike(x) && isStringLike(y) {
			x, y = Str(toLowerJS(toString(x))), Str(toLowerJS(toString(y)))
		}
		cmp := jsCompare(x, y)
		if reversed {
			return -cmp
		}
		return cmp
	})
	return &Arr{Items: items}, nil
}

// filterString implements the string filter, which is the identity for strings
// and a copy of the value otherwise.
func filterString(ctx *Context, args []Value) (Value, *jsError) {
	v := arg(args, 0)
	return copySafeness(v, toString(v)), nil
}

// filterStriptags implements the striptags filter.
func filterStriptags(ctx *Context, args []Value) (Value, *jsError) {
	input := normalize(arg(args, 0), Str(""))
	str := toString(input)
	// The original trims the tags away before it collapses whitespace.
	trimmed := jsTrim(stripTags(str))
	preserveLinebreaks := len(args) > 1 && truthy(args[1])
	var res string
	if preserveLinebreaks {
		res = trimSpacesPerLine(trimmed)
		res = squashSpaces(res)
		res = strings.ReplaceAll(res, "\r\n", "\n")
		res = squashNewlines(res)
	} else {
		res = collapseSpaces(trimmed)
	}
	return copySafeness(input, res), nil
}

// filterTitle implements the title filter.
func filterTitle(ctx *Context, args []Value) (Value, *jsError) {
	s := normalize(arg(args, 0), Str(""))
	str := toString(s)
	var b strings.Builder
	for i, word := range strings.Split(str, " ") {
		if i > 0 {
			b.WriteString(" ")
		}
		cap, err := filterCapitalize(ctx, []Value{Str(word)})
		if err != nil {
			return nil, err
		}
		b.WriteString(toString(cap))
	}
	return copySafeness(s, b.String()), nil
}

// filterTrim implements the trim filter.
func filterTrim(ctx *Context, args []Value) (Value, *jsError) {
	val := arg(args, 0)
	if isNullOrUndefined(val) {
		return Str(""), nil
	}
	return copySafeness(val, jsTrim(toString(val))), nil
}

// filterTruncate implements the truncate filter.
func filterTruncate(ctx *Context, args []Value) (Value, *jsError) {
	orig := arg(args, 0)
	input := normalize(orig, Str(""))
	str := toString(input)
	length := 255
	if len(args) > 1 && !isUndefined(args[1]) {
		length = int(toNumeric(args[1]))
	}
	killwords := len(args) > 2 && truthy(args[2])
	end := "..."
	if len(args) > 3 && !isUndefined(args[3]) && !isNull(args[3]) {
		end = toString(args[3])
	}

	if jsStrLen(str) <= length {
		return input, nil
	}
	if killwords {
		str = sliceByUnits(str, 0, length)
	} else {
		idx := lastIndexByUnits(str, " ", length)
		if idx == -1 {
			idx = length
		}
		str = sliceByUnits(str, 0, idx)
	}
	return copySafeness(orig, str+end), nil
}

// filterUpper implements the upper filter.
func filterUpper(ctx *Context, args []Value) (Value, *jsError) {
	s := normalize(arg(args, 0), Str(""))
	return Str(toUpperJS(toString(s))), nil
}

// filterUrlencode implements the urlencode filter.
func filterUrlencode(ctx *Context, args []Value) (Value, *jsError) {
	val := arg(args, 0)
	if isStringLike(val) {
		return Str(urlEncode(toString(val))), nil
	}
	var pairs []struct{ k, v Value }
	switch t := val.(type) {
	case *Arr:
		for _, item := range t.Items {
			pairs = append(pairs, struct{ k, v Value }{
				destructureKey(item), destructureValue(item)})
		}
	case *Obj:
		for _, k := range t.Keys() {
			v, _ := t.Get(k)
			pairs = append(pairs, struct{ k, v Value }{Str(k), v})
		}
	default:
		return Str(""), nil
	}
	var b strings.Builder
	for i, p := range pairs {
		if i > 0 {
			b.WriteString("&")
		}
		b.WriteString(urlEncode(toString(p.k)))
		b.WriteString("=")
		b.WriteString(urlEncode(toString(p.v)))
	}
	return Str(b.String()), nil
}

// destructureKey returns the first element of a pair, which is what the
// array destructuring of the original reads from each item.
func destructureKey(v Value) Value {
	if arr, ok := v.(*Arr); ok && len(arr.Items) > 0 {
		return arr.Items[0]
	}
	if s, ok := v.(Str); ok {
		units := splitByUnits(string(s))
		if len(units) > 0 {
			return Str(units[0])
		}
	}
	return Undefined{}
}

// destructureValue returns the second element of a destructured pair.
func destructureValue(v Value) Value {
	if arr, ok := v.(*Arr); ok && len(arr.Items) > 1 {
		return arr.Items[1]
	}
	if s, ok := v.(Str); ok {
		units := splitByUnits(string(s))
		if len(units) > 1 {
			return Str(units[1])
		}
	}
	return Undefined{}
}

// urlEncode percent encodes a string the way encodeURIComponent does.
func urlEncode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			b.WriteByte(c)
		case c == '-', c == '_', c == '.', c == '!', c == '~', c == '*', c == '\'', c == '(', c == ')':
			b.WriteByte(c)
		default:
			b.WriteString("%")
			b.WriteString(strings.ToUpper(hex2(c)))
		}
	}
	return b.String()
}

// hex2 renders a byte as two hexadecimal digits.
func hex2(c byte) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[c>>4], digits[c&0xf]})
}

// filterWordcount implements the wordcount filter.
func filterWordcount(ctx *Context, args []Value) (Value, *jsError) {
	s := normalize(arg(args, 0), Str(""))
	str := toString(s)
	if str == "" {
		return Null{}, nil
	}
	return Num(float64(len(wordSplit(str)))), nil
}

// wordSplit splits a string into words the way \w+ does.
func wordSplit(s string) []string {
	var words []string
	var b strings.Builder
	for _, r := range s {
		if isWordRune(r) {
			b.WriteRune(r)
			continue
		}
		if b.Len() > 0 {
			words = append(words, b.String())
			b.Reset()
		}
	}
	if b.Len() > 0 {
		words = append(words, b.String())
	}
	return words
}

// isWordRune reports whether a rune is a word character.
func isWordRune(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
		return true
	}
	return r > 127 && isUnicodeWordRune(r)
}

// isUnicodeWordRune reports whether a non ASCII rune is a word character,
// following the Unicode word break property.
func isUnicodeWordRune(r rune) bool {
	return isLetterRune(r) || isDigitRune(r) || r == '_'
}

// filterFloat implements the float filter.
func filterFloat(ctx *Context, args []Value) (Value, *jsError) {
	res, ok := jsParseFloat(toString(arg(args, 0)))
	if !ok {
		return arg(args, 1), nil
	}
	return Num(res), nil
}

// filterInt implements the int filter, which the original builds as a
// macro, so it also accepts its base as a keyword argument.
func filterInt(ctx *Context, args []Value) (Value, *jsError) {
	positional, kwargs := splitMacroArgs(args)
	var base Value = Num(10)
	var value Value = Undefined{}
	var def Value = Undefined{}
	if len(positional) > 0 {
		value = positional[0]
	}
	if len(positional) > 1 {
		def = positional[1]
	}
	if len(positional) > 2 {
		base = positional[2]
	}
	if kwargs != nil {
		if v, present := kwargs.Get("base"); present {
			base = v
		}
		if v, present := kwargs.Get("default"); present {
			def = v
		}
	}
	res, ok := jsParseInt(toString(value), toNumeric(base))
	if !ok {
		return def, nil
	}
	return Num(res), nil
}
