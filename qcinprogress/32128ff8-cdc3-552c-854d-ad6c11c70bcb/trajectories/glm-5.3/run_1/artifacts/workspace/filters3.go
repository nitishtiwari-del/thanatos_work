package jinja

import (
	"sort"
	"strings"
)

// filterJoin implements sync_do_join.
func filterJoin(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	d := mkStr("")
	if v, ok := kw.Get(mkStr("d")); ok && v != nil && !isNone(v) {
		d = v
	}
	attr, hasAttr := kw.Get(mkStr("attribute"))
	items, err := iterableOf(c, pos[0])
	if err != nil {
		return nil, err
	}
	if hasAttr && attr != nil && !isNone(attr) {
		mapped := make([]Value, len(items))
		for i, item := range items {
			v, err := attrGet(c.env, item, prepareAttrParts(attr), nil, false)
			if err != nil {
				return nil, err
			}
			mapped[i] = v
		}
		items = mapped
	}
	// Without autoescaping the original joins plainly, without any
	// Markup handling.
	if !c.evalCtx.autoescape() {
		ds, err := softStrValue(d)
		if err != nil {
			return nil, err
		}
		sep := ds.(strT)
		parts := make([]string, 0, len(items))
		for _, item := range items {
			sv, err := softStrValue(item)
			if err != nil {
				return nil, err
			}
			parts = append(parts, sv.(strT).s)
		}
		return mkStr(strings.Join(parts, sep.s)), nil
	}
	// The original has three paths depending on the delimiter and the
	// items carrying __html__.
	if hasHTML(d) {
		ds, err := softStrValue(d)
		if err != nil {
			return nil, err
		}
		sep := ds.(strT)
		parts := make([]string, 0, len(items))
		for _, item := range items {
			s, err := joinItemStr(item)
			if err != nil {
				return nil, err
			}
			parts = append(parts, s)
		}
		return strWrap(sep.esc, strings.Join(parts, sep.s)), nil
	}
	ds, err := softStrValue(d)
	if err != nil {
		return nil, err
	}
	sep := ds.(strT)
	doEscape := false
	parts := make([]string, len(items))
	for i, item := range items {
		if hasHTML(item) {
			doEscape = true
			continue
		}
		sv, err := softStrValue(item)
		if err != nil {
			return nil, err
		}
		parts[i] = sv.(strT).s
	}
	if !doEscape {
		return mkStr(strings.Join(parts, sep.s)), nil
	}
	sepEsc, err := escapeValue(d)
	if err != nil {
		return nil, err
	}
	escSep := sepEsc.(strT)
	out := make([]string, 0, len(items))
	for i, item := range items {
		var s string
		if hasHTML(item) {
			s, err = joinItemStr(item)
		} else {
			s = escapeHTML(parts[i])
		}
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return strWrap(escSep.esc, strings.Join(out, escSep.s)), nil
}

// joinItemStr renders one item of a Markup join.
func joinItemStr(v Value) (string, *Error) {
	if s, ok := v.(strT); ok && s.esc {
		return s.s, nil
	}
	sv, err := softStrValue(v)
	if err != nil {
		return "", err
	}
	return escapeHTML(sv.(strT).s), nil
}

func filterReverse(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	v := pos[0]
	if s, ok := v.(strT); ok {
		return strWrap(s.esc, reverseString(s.s)), nil
	}
	items, err := iterableOf(c, pos[0])
	if err != nil {
		if isUndefined(v) {
			return nil, v.(*undefinedT).fail(nil)
		}
		return nil, filterArgError("argument must be iterable")
	}
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}
	return &listT{items: items}, nil
}

func reverseString(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func filterItems(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	v := pos[0]
	if isUndefined(v) {
		if err := v.(*undefinedT).failIfStrict(); err != nil {
			return nil, err
		}
		return generatorOfSlice(nil), nil
	}
	d, ok := v.(*Dict)
	if !ok {
		return nil, typeError("Can only get item pairs from a mapping.")
	}
	pairs := d.pairs()
	out := make([]Value, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, tupleOf(p.key, p.val))
	}
	return generatorOfSlice(out), nil
}

func filterAttr(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	obj := pos[0]
	nameV, _ := kw.Get(mkStr("name"))
	name := strOf(nameV)
	if hasBuiltinAttr(obj, name) {
		return c.env.getattrValue(obj, name)
	}
	return c.env.undefined2("", obj, true, mkStr(name)), nil
}

func filterBatch(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	linecountV, _ := kw.Get(mkStr("linecount"))
	linecount, err := indexValue(linecountV)
	if err != nil {
		return nil, err
	}
	fill, hasFill := kw.Get(mkStr("fill_with"))
	items, err := iterableOf(c, pos[0])
	if err != nil {
		return nil, err
	}
	var rows [][]Value
	var tmp []Value
	for _, item := range items {
		if int64(len(tmp)) == linecount {
			rows = append(rows, tmp)
			tmp = nil
		}
		tmp = append(tmp, item)
	}
	if len(tmp) > 0 {
		if hasFill && !isNone(fill) && int64(len(tmp)) < linecount {
			for int64(len(tmp)) < linecount {
				tmp = append(tmp, fill)
			}
		}
		rows = append(rows, tmp)
	}
	return generatorOfRows(rows), nil
}

func generatorOfRows(rows [][]Value) Value {
	i := 0
	return newGenerator(func() (Value, bool, *Error) {
		if i >= len(rows) {
			return nil, true, nil
		}
		v := &listT{items: rows[i]}
		i++
		return v, false, nil
	})
}

func filterSlice(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	slicesV, _ := kw.Get(mkStr("slices"))
	slices, err := indexValue(slicesV)
	if err != nil {
		return nil, err
	}
	fill, hasFill := kw.Get(mkStr("fill_with"))
	seq, err := iterableOf(c, pos[0])
	if err != nil {
		return nil, err
	}
	length := int64(len(seq))
	itemsPerSlice := length / slices
	slicesWithExtra := length % slices
	offset := int64(0)
	var rows [][]Value
	for sliceNumber := int64(0); sliceNumber < slices; sliceNumber++ {
		start := offset + sliceNumber*itemsPerSlice
		if sliceNumber < slicesWithExtra {
			offset++
		}
		end := offset + (sliceNumber+1)*itemsPerSlice
		tmp := append([]Value{}, seq[start:end]...)
		if hasFill && !isNone(fill) && sliceNumber >= slicesWithExtra {
			tmp = append(tmp, fill)
		}
		rows = append(rows, tmp)
	}
	return generatorOfRows(rows), nil
}

func filterDictsort(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	caseSensitive := kwBool(kw, "case_sensitive")
	by := "key"
	if v, ok := kw.Get(mkStr("by")); ok && v != nil && !isNone(v) {
		by = strOf(v)
	}
	reverse := kwBool(kw, "reverse")
	pos2 := 0
	switch by {
	case "key":
		pos2 = 0
	case "value":
		pos2 = 1
	default:
		return nil, filterArgError("You can only sort by either \"key\" or \"value\"")
	}
	d, ok := pos[0].(*Dict)
	if !ok {
		if isUndefined(pos[0]) {
			return nil, pos[0].(*undefinedT).fail(nil)
		}
		return nil, typeError("'%.200s' object is not iterable", TypeName(pos[0]))
	}
	pairs := d.pairs()
	keys := make([]Value, len(pairs))
	for i, p := range pairs {
		k := p.key
		if pos2 == 1 {
			k = p.val
		}
		if !caseSensitive {
			k = ignoreCase(k)
		}
		keys[i] = k
	}
	idx := make([]int, len(pairs))
	for i := range idx {
		idx[i] = i
	}
	for i := 0; i+1 < len(keys); i++ {
		_, ok2, err := cmpValues(keys[i+1], keys[i])
		if err != nil {
			return nil, err
		}
		if !ok2 {
			return nil, typeError("'<' not supported between instances of '%s' and '%s'",
				TypeName(keys[i+1]), TypeName(keys[i]))
		}
	}
	sortIdx(idx, keys, reverse)
	out := make([]Value, 0, len(pairs))
	for _, ix := range idx {
		out = append(out, tupleOf(pairs[ix].key, pairs[ix].val))
	}
	return &listT{items: out}, nil
}

// sortIdx sorts indexes by keys with Python comparisons.
func sortIdx(idx []int, keys []Value, reverse bool) {
	sort.SliceStable(idx, func(a, b int) bool {
		cmp, ok, err := cmpValues(keys[idx[a]], keys[idx[b]])
		if err != nil || !ok {
			return false
		}
		if reverse {
			return cmp > 0
		}
		return cmp < 0
	})
}
