package jinja

// groupTupleT is the _GroupTuple namedtuple (grouper, list).
type groupTupleT struct {
	grouper Value
	list    *listT
}

func (*groupTupleT) value() {}

func (g *groupTupleT) getitem(key Value) (Value, *Error) {
	if i, err := indexValue(key); err == nil {
		switch i {
		case 0:
			return g.grouper, nil
		case 1:
			return g.list, nil
		}
	}
	if s, ok := key.(strT); ok {
		switch s.s {
		case "grouper":
			return g.grouper, nil
		case "list":
			return g.list, nil
		}
	}
	return nil, keyError(key)
}

func (g *groupTupleT) attr(name string) (Value, bool) {
	switch name {
	case "grouper":
		return g.grouper, true
	case "list":
		return g.list, true
	}
	return nil, false
}

func filterGroupby(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	caseSensitive := kwBool(kw, "case_sensitive")
	attr, hasAttr := kw.Get(mkStr("attribute"))
	def, hasDef := kw.Get(mkStr("default"))
	if !hasAttr {
		return nil, filterArgError("groupby() missing 1 required positional argument: 'attribute'")
	}
	var post func(Value) Value
	if !caseSensitive {
		post = ignoreCase
	}
	items, err := iterableOf(c, pos[0])
	if err != nil {
		return nil, err
	}
	hasDef = hasDef && !isNone(def)
	keys := make([]Value, len(items))
	for i, item := range items {
		key, err := attrGet(c.env, item, prepareAttrParts(attr), def, hasDef)
		if err != nil {
			return nil, err
		}
		keys[i] = applyPost(post, key)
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
	idx := make([]int, len(items))
	for i := range idx {
		idx[i] = i
	}
	sortIdx(idx, keys, false)
	type group struct {
		key    Value
		values []Value
	}
	var groups []group
	for _, ix := range idx {
		k := keys[ix]
		if len(groups) > 0 && eqValues(groups[len(groups)-1].key, k) {
			groups[len(groups)-1].values = append(groups[len(groups)-1].values, items[ix])
			continue
		}
		groups = append(groups, group{key: k, values: []Value{items[ix]}})
	}
	out := make([]Value, 0, len(groups))
	for _, g := range groups {
		grouper := g.key
		if !caseSensitive {
			grouper, err = attrGet(c.env, g.values[0], prepareAttrParts(attr), def, hasDef)
			if err != nil {
				return nil, err
			}
		}
		out = append(out, &groupTupleT{grouper: grouper, list: &listT{items: g.values}})
	}
	return &listT{items: out}, nil
}

// prepareMap mirrors filters.prepare_map.
func prepareMap(c *Context, args []Value, kw *Dict) (func(Value) (Value, *Error), *Error) {
	if len(args) == 0 {
		if v, ok := kw.Get(mkStr("attribute")); ok {
			def, hasDef := kw.Get(mkStr("default"))
			hasDef = hasDef && !isNone(def)
			return func(item Value) (Value, *Error) {
				return attrGet(c.env, item, prepareAttrParts(v), def, hasDef)
			}, nil
		}
		return nil, filterArgError("map requires a filter argument")
	}
	name := strOf(args[0])
	rest := args[1:]
	return func(item Value) (Value, *Error) {
		return c.env.callFilter(c, name, item, rest, kw)
	}, nil
}

func filterMap(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	truthy, terr := Truthy(pos[0])
	if terr != nil {
		return nil, err2Error(terr)
	}
	if !truthy {
		return generatorOfSlice(nil), nil
	}
	items, err := iterableOf(c, pos[0])
	if err != nil {
		return nil, err
	}
	fn, ferr := prepareMap(c, pos[1:], kw)
	if ferr != nil {
		return nil, ferr
	}
	return newMapGen(c, items, fn), nil
}

// newMapGen builds a lazy map generator like sync_do_map's yield.
func newMapGen(c *Context, items []Value, fn func(Value) (Value, *Error)) Value {
	i := 0
	return newGenerator(func() (Value, bool, *Error) {
		if i >= len(items) {
			return nil, true, nil
		}
		v, err := fn(items[i])
		i++
		if err != nil {
			return nil, false, err
		}
		return v, false, nil
	})
}

// prepareSelectOrReject mirrors filters.prepare_select_or_reject.
func prepareSelectOrReject(c *Context, args []Value, kw *Dict, invert bool, lookupAttr bool) (func(Value) (Value, *Error), *Error) {
	off := 0
	trans := func(x Value) Value { return x }
	if lookupAttr {
		if len(args) == 0 {
			return nil, filterArgError("Missing parameter for attribute name")
		}
		attr := args[0]
		off = 1
		trans = func(x Value) Value {
			v, _ := attrGet(c.env, x, prepareAttrParts(attr), nil, false)
			return v
		}
	}
	var fn func(Value) (Value, *Error)
	if off < len(args) {
		name := strOf(args[off])
		rest := args[off+1:]
		fn = func(item Value) (Value, *Error) {
			return c.env.callTest(c, name, item, rest, kw)
		}
	} else {
		fn = func(item Value) (Value, *Error) {
			b, err := Truthy(item)
			if err != nil {
				return nil, err2Error(err)
			}
			return boolT(b), nil
		}
	}
	return func(item Value) (Value, *Error) {
		v := trans(item)
		r, err := fn(v)
		if err != nil {
			return nil, err
		}
		b, terr := Truthy(r)
		if terr != nil {
			return nil, err2Error(terr)
		}
		if err != nil {
			return nil, err2Error(err)
		}
		if invert {
			return boolT(!b), nil
		}
		return boolT(b), nil
	}, nil
}

// selectOrReject implements select_or_reject.
func selectOrReject(c *Context, pos []Value, kw *Dict, invert, lookupAttr bool) (Value, *Error) {
	truthy, terr := Truthy(pos[0])
	if terr != nil {
		return nil, err2Error(terr)
	}
	if !truthy {
		return generatorOfSlice(nil), nil
	}
	fn, ferr := prepareSelectOrReject(c, pos[1:], kw, invert, lookupAttr)
	if ferr != nil {
		return nil, ferr
	}
	items, err := iterableOf(c, pos[0])
	if err != nil {
		return nil, err
	}
	i := 0
	return newGenerator(func() (Value, bool, *Error) {
		for {
			if i >= len(items) {
				return nil, true, nil
			}
			item := items[i]
			i++
			keep, err := fn(item)
			if err != nil {
				return nil, false, err
			}
			b, err2 := Truthy(keep)
			if err2 != nil {
				return nil, false, err2Error(err2)
			}
			if b {
				return item, false, nil
			}
		}
	}), nil
}

func filterSelect(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	return selectOrReject(c, pos, kw, false, false)
}

func filterReject(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	return selectOrReject(c, pos, kw, true, false)
}

func filterSelectattr(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	return selectOrReject(c, pos, kw, false, true)
}

func filterRejectattr(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	return selectOrReject(c, pos, kw, true, true)
}
