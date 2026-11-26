package jinja

import (
	"sort"
	"strings"
)

// filterDefault implements do_default.
func filterDefault(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	v := pos[0]
	boolean := false
	if b, ok := kw.Get(mkStr("boolean")); ok {
		boolean = truthyOf(b)
	}
	if isUndefined(v) || (boolean && !truthyOf(v)) {
		if dv, ok := kw.Get(mkStr("default_value")); ok {
			return dv, nil
		}
		return mkStr(""), nil
	}
	return v, nil
}

func truthyOf(v Value) bool {
	b, err := Truthy(v)
	if err != nil {
		return false
	}
	return b
}

// prepareAttrParts implements _prepare_attribute_parts.
func prepareAttrParts(attr Value) []Value {
	if isNone(attr) || attr == nil {
		return nil
	}
	if s, ok := attr.(strT); ok {
		parts := strings.Split(s.s, ".")
		out := make([]Value, 0, len(parts))
		for _, p := range parts {
			if strIsDigit(p) {
				out = append(out, newInt(int64(mustAtoi(p))))
			} else {
				out = append(out, mkStr(p))
			}
		}
		return out
	}
	return []Value{attr}
}

// attrGet implements make_attrgetter's lookup for one item.
func attrGet(e *Environment, item Value, parts []Value, defaultV Value, hasDefault bool) (Value, *Error) {
	var rv Value = item
	for _, part := range parts {
		v, err := e.getItemValue(rv, part)
		if err != nil {
			return nil, err
		}
		rv = v
		if hasDefault && isUndefined(rv) {
			rv = defaultV
		}
	}
	return rv, nil
}

// ignoreCase applies the postprocess of the data filters.
func ignoreCase(v Value) Value {
	if s, ok := v.(strT); ok {
		return mkStr(pyLower(s.s))
	}
	return v
}

// multiAttrGet implements make_multi_attrgetter.
func multiAttrGet(e *Environment, attr Value, post func(Value) Value, item Value) ([]Value, *Error) {
	var groups [][]Value
	if s, ok := attr.(strT); ok {
		for _, part := range strings.Split(s.s, ",") {
			groups = append(groups, prepareAttrParts(mkStr(part)))
		}
	} else {
		groups = append(groups, prepareAttrParts(attr))
	}
	out := make([]Value, 0, len(groups))
	for _, parts := range groups {
		v, err := attrGet(e, item, parts, nil, false)
		if err != nil {
			return nil, err
		}
		if post != nil {
			v = post(v)
		}
		out = append(out, v)
	}
	return out, nil
}

func filterSort(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	reverse := kwBool(kw, "reverse")
	caseSensitive := kwBool(kw, "case_sensitive")
	attr, _ := kw.Get(mkStr("attribute"))
	items, err := iterableOf(c, pos[0])
	if err != nil {
		return nil, err
	}
	var post func(Value) Value
	if !caseSensitive {
		post = ignoreCase
	}
	keys := make([]Value, len(items))
	for i, item := range items {
		ks, err := multiAttrGet(c.env, attr, post, item)
		if err != nil {
			return nil, err
		}
		keys[i] = &listT{items: ks}
	}
	if err := pySort(items, keys, reverse); err != nil {
		return nil, err
	}
	return &listT{items: items}, nil
}

func kwBool(kw *Dict, name string) bool {
	if v, ok := kw.Get(mkStr(name)); ok {
		return truthyOf(v)
	}
	return false
}

// pySort implements Python's sorted with a stable sort and Python
// comparisons.  A failed comparison raises the TypeError the original
// reports, found the way its binary insertion sort first touches the
// values.
func pySort(items []Value, keys []Value, reverse bool) *Error {
	for i := 0; i+1 < len(keys); i++ {
		_, ok, err := cmpValues(keys[i+1], keys[i])
		if err != nil {
			return err
		}
		if !ok {
			return typeError("'<' not supported between instances of '%s' and '%s'",
				TypeName(keys[i+1]), TypeName(keys[i]))
		}
	}
	idx := make([]int, len(items))
	for i := range idx {
		idx[i] = i
	}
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
	outItems := make([]Value, len(items))
	outKeys := make([]Value, len(keys))
	for i, ix := range idx {
		if ix < len(items) {
			outItems[i] = items[ix]
		}
		if ix < len(keys) {
			outKeys[i] = keys[ix]
		}
	}
	copy(items, outItems)
	copy(keys, outKeys)
	return nil
}

func filterUnique(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	caseSensitive := kwBool(kw, "case_sensitive")
	attr, _ := kw.Get(mkStr("attribute"))
	items, err := iterableOf(c, pos[0])
	if err != nil {
		return nil, err
	}
	seen := NewDict()
	var out []Value
	for _, item := range items {
		key, err := attrGet(c.env, item, prepareAttrParts(attr), nil, false)
		if err != nil {
			return nil, err
		}
		if !caseSensitive {
			key = ignoreCase(key)
		}
		if err := seen.checkHashable(key); err != nil {
			return nil, err2Error(err)
		}
		if _, dup := seen.get(key); dup {
			continue
		}
		if err := seen.Set(key, boolT(true)); err != nil {
			return nil, err2Error(err)
		}
		out = append(out, item)
	}
	return generatorOfSlice(out), nil
}

// generatorOfSlice builds a generator over a private copy of items.
func generatorOfSlice(items []Value) Value {
	i := 0
	return newGenerator(func() (Value, bool, *Error) {
		if i >= len(items) {
			return nil, true, nil
		}
		v := items[i]
		i++
		return v, false, nil
	})
}

func filterMin(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	return minOrMax(c, pos, kw, true)
}

func filterMax(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	return minOrMax(c, pos, kw, false)
}

func minOrMax(c *Context, pos []Value, kw *Dict, wantMin bool) (Value, *Error) {
	caseSensitive := kwBool(kw, "case_sensitive")
	attr, _ := kw.Get(mkStr("attribute"))
	items, err := iterableOf(c, pos[0])
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return c.env.undefined2("No aggregated item, sequence was empty.", nil, false, nil), nil
	}
	var post func(Value) Value
	if !caseSensitive {
		post = ignoreCase
	}
	best := items[0]
	bestKey, err := attrGet(c.env, best, prepareAttrParts(attr), nil, false)
	if err != nil {
		return nil, err
	}
	bestKey = applyPost(post, bestKey)
	for _, item := range items[1:] {
		key, err := attrGet(c.env, item, prepareAttrParts(attr), nil, false)
		if err != nil {
			return nil, err
		}
		key = applyPost(post, key)
		cmp, ok, err2 := cmpValues(key, bestKey)
		if err2 != nil {
			return nil, err2
		}
		if !ok {
			op := "<"
			if !wantMin {
				op = ">"
			}
			return nil, typeError("'%s' not supported between instances of '%s' and '%s'",
				op, TypeName(key), TypeName(bestKey))
		}
		if (wantMin && cmp < 0) || (!wantMin && cmp > 0) {
			best = item
			bestKey = key
		}
	}
	return best, nil
}

func applyPost(post func(Value) Value, v Value) Value {
	if post == nil {
		return v
	}
	return post(v)
}

func filterFirst(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	it, err := iterOf(pos[0])
	if err != nil {
		return nil, err
	}
	v, done, err2 := it()
	if err2 != nil {
		return nil, err2
	}
	if done {
		return c.env.undefined2("No first item, sequence was empty.", nil, false, nil), nil
	}
	return v, nil
}

func filterLast(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	items, err := iterableOf(c, pos[0])
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return c.env.undefined2("No last item, sequence was empty.", nil, false, nil), nil
	}
	return items[len(items)-1], nil
}

func filterList(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	items, err := iterableOf(c, pos[0])
	if err != nil {
		return nil, err
	}
	return &listT{items: items}, nil
}

func filterSum(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	attr, hasAttr := kw.Get(mkStr("attribute"))
	start, hasStart := kw.Get(mkStr("start"))
	rv := newInt(0)
	if hasStart {
		rv = start
	}
	items, err := iterableOf(c, pos[0])
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		v := item
		if hasAttr && attr != nil && !isNone(attr) {
			v, err = attrGet(c.env, item, prepareAttrParts(attr), nil, false)
			if err != nil {
				return nil, err
			}
		}
		sum, err2 := addOp(rv, v)
		if err2 != nil {
			return nil, err2
		}
		rv = sum
	}
	return rv, nil
}
