package jinja

import "strings"

// iterate returns the elements of an iterable value.
func iterate(v Value) ([]Value, error) {
	switch t := v.(type) {
	case strVal:
		runes := []rune(t.s)
		out := make([]Value, len(runes))
		for i, r := range runes {
			if t.html {
				out[i] = Markup(string(r))
			} else {
				out[i] = Str(string(r))
			}
		}
		return out, nil
	case *listVal:
		out := make([]Value, len(t.items))
		copy(out, t.items)
		return out, nil
	case *tupleVal:
		out := make([]Value, len(t.items))
		copy(out, t.items)
		return out, nil
	case *Dict:
		return t.Keys(), nil
	case *rangeVal:
		return t.values(), nil
	case *viewVal:
		out := make([]Value, len(t.items))
		copy(out, t.items)
		return out, nil
	case *genVal:
		return t.drain(), nil
	case *undefinedVal:
		if t.strict {
			return nil, t.fail()
		}
		return nil, nil
	case *loopVal:
		return t.remaining()
	}
	return nil, typeErrorf("'%s' object is not iterable", TypeName(v))
}

func isIterable(v Value) bool {
	switch v.(type) {
	case strVal, *listVal, *tupleVal, *Dict, *rangeVal, *viewVal, *genVal:
		return true
	}
	return false
}

// pyLen is the builtin len().
func pyLen(v Value) (int, error) {
	switch t := v.(type) {
	case strVal:
		return len([]rune(t.s)), nil
	case *listVal:
		return len(t.items), nil
	case *tupleVal:
		return len(t.items), nil
	case *Dict:
		return t.Len(), nil
	case *rangeVal:
		return t.len(), nil
	case *viewVal:
		return len(t.items), nil
	case *undefinedVal:
		if t.strict {
			return 0, t.fail()
		}
		return 0, nil
	case *loopVal:
		return t.length()
	}
	return 0, typeErrorf("object of type '%s' has no len()", TypeName(v))
}

type sliceVal struct {
	start, stop, step Value
}

func (*sliceVal) typeName() string { return "slice" }

func resolveSlice(s *sliceVal, length int) (int, int, int, error) {
	step := 1
	if s.step != nil && s.step != Value(noneValue) {
		n, err := pyIndex(s.step, "slice")
		if err != nil {
			return 0, 0, 0, typeErrorf("slice indices must be integers or None or have an __index__ method")
		}
		if n == 0 {
			return 0, 0, 0, valueErrorf("slice step cannot be zero")
		}
		step = n
	}
	var start, stop int
	if step > 0 {
		start, stop = 0, length
	} else {
		start, stop = length-1, -length-1
	}
	if s.start != nil && s.start != Value(noneValue) {
		n, err := pyIndex(s.start, "slice")
		if err != nil {
			return 0, 0, 0, typeErrorf("slice indices must be integers or None or have an __index__ method")
		}
		if n < 0 {
			n += length
			if n < 0 {
				if step > 0 {
					n = 0
				} else {
					n = -1
				}
			}
		} else if n > length {
			if step > 0 {
				n = length
			} else {
				n = length - 1
			}
		}
		start = n
	}
	if s.stop != nil && s.stop != Value(noneValue) {
		n, err := pyIndex(s.stop, "slice")
		if err != nil {
			return 0, 0, 0, typeErrorf("slice indices must be integers or None or have an __index__ method")
		}
		if n < 0 {
			n += length
			if n < 0 {
				if step > 0 {
					n = 0
				} else {
					n = -1
				}
			}
		} else if n > length {
			if step > 0 {
				n = length
			} else {
				n = length - 1
			}
		}
		stop = n
	}
	return start, stop, step, nil
}

func sliceIndices(s *sliceVal, length int) ([]int, error) {
	start, stop, step, err := resolveSlice(s, length)
	if err != nil {
		return nil, err
	}
	var out []int
	if step > 0 {
		for i := start; i < stop; i += step {
			if i >= 0 && i < length {
				out = append(out, i)
			}
		}
	} else {
		for i := start; i > stop; i += step {
			if i >= 0 && i < length {
				out = append(out, i)
			}
		}
	}
	return out, nil
}

func sliceSeq(items []Value, s *sliceVal) ([]Value, error) {
	idx, err := sliceIndices(s, len(items))
	if err != nil {
		return nil, err
	}
	out := make([]Value, 0, len(idx))
	for _, i := range idx {
		out = append(out, items[i])
	}
	return out, nil
}

// pyGetItem implements obj[key] with Python's exceptions.
func pyGetItem(obj, key Value) (Value, error) {
	if sl, ok := key.(*sliceVal); ok {
		switch t := obj.(type) {
		case strVal:
			runes := []rune(t.s)
			idx, err := sliceIndices(sl, len(runes))
			if err != nil {
				return nil, err
			}
			var b strings.Builder
			for _, i := range idx {
				b.WriteRune(runes[i])
			}
			if t.html {
				return Markup(b.String()), nil
			}
			return Str(b.String()), nil
		case *listVal:
			items, err := sliceSeq(t.items, sl)
			if err != nil {
				return nil, err
			}
			return newList(items), nil
		case *tupleVal:
			items, err := sliceSeq(t.items, sl)
			if err != nil {
				return nil, err
			}
			return newTuple(items), nil
		case *rangeVal:
			items, err := sliceSeq(t.values(), sl)
			if err != nil {
				return nil, err
			}
			return newList(items), nil
		case *undefinedVal:
			if t.kind == ChainableUndefined {
				return t, nil
			}
			return nil, t.fail()
		case *Dict:
			return nil, typeErrorf("unhashable type: 'slice'")
		}
		return nil, typeErrorf("'%s' object is not subscriptable", TypeName(obj))
	}
	switch t := obj.(type) {
	case strVal:
		i, err := indexFor(key, "string")
		if err != nil {
			return nil, err
		}
		runes := []rune(t.s)
		j, ok := normIndex(i, len(runes))
		if !ok {
			return nil, indexErrorf("string index out of range")
		}
		if t.html {
			return Markup(string(runes[j])), nil
		}
		return Str(string(runes[j])), nil
	case *listVal:
		i, err := indexFor(key, "list")
		if err != nil {
			return nil, err
		}
		j, ok := normIndex(i, len(t.items))
		if !ok {
			return nil, indexErrorf("list index out of range")
		}
		return t.items[j], nil
	case *tupleVal:
		i, err := indexFor(key, "tuple")
		if err != nil {
			return nil, err
		}
		j, ok := normIndex(i, len(t.items))
		if !ok {
			return nil, indexErrorf("tuple index out of range")
		}
		return t.items[j], nil
	case *rangeVal:
		i, err := indexFor(key, "range")
		if err != nil {
			return nil, err
		}
		j, ok := normIndex(i, t.len())
		if !ok {
			return nil, indexErrorf("range object index out of range")
		}
		return Int(t.start + int64(j)*t.step), nil
	case *Dict:
		if _, err := hashKey(key); err != nil {
			return nil, err
		}
		if v, ok := t.Get(key); ok {
			return v, nil
		}
		return nil, keyErrorf("%s", Repr(key))
	case *undefinedVal:
		if t.kind == ChainableUndefined {
			return t, nil
		}
		return nil, t.fail()
	case *selfRefVal:
		name, ok := asString(key)
		if !ok {
			return nil, keyErrorf("%s", Repr(key))
		}
		stack, ok := t.ctx.blocks[name]
		if !ok {
			return nil, keyErrorf("%s", reprStr(name))
		}
		return &blockRefVal{name: name, ctx: t.ctx, stack: stack, depth: 0}, nil
	case *nsVal:
		return nil, typeErrorf("'Namespace' object is not subscriptable")
	}
	return nil, typeErrorf("'%s' object is not subscriptable", TypeName(obj))
}

func indexFor(key Value, what string) (int, error) {
	switch t := key.(type) {
	case boolVal, intVal:
		return pyIndex(key, what)
	case *undefinedVal:
		return 0, t.fail()
	}
	if what == "string" {
		return 0, typeErrorf("string indices must be integers, not '%s'", TypeName(key))
	}
	return 0, typeErrorf("%s indices must be integers or slices, not %s", what, TypeName(key))
}

func normIndex(i, length int) (int, bool) {
	if i < 0 {
		i += length
	}
	if i < 0 || i >= length {
		return 0, false
	}
	return i, true
}

// envGetItem is Environment.getitem: prefer the item, fall back to the attribute.
func (e *Environment) envGetItem(obj, key Value) (Value, error) {
	v, err := pyGetItem(obj, key)
	if err == nil {
		return v, nil
	}
	if !isLookupLike(err) {
		return nil, err
	}
	if name, ok := asString(key); ok {
		av, aerr := e.attrOf(obj, name)
		if aerr == nil {
			return av, nil
		}
		if !isAttributeError(aerr) {
			return nil, aerr
		}
	}
	return e.undefined("", false, obj, true, key, true), nil
}

// envGetAttr is Environment.getattr: prefer the attribute, fall back to the item.
func (e *Environment) envGetAttr(obj Value, name string) (Value, error) {
	v, err := e.attrOf(obj, name)
	if err == nil {
		return v, nil
	}
	if !isAttributeError(err) {
		return nil, err
	}
	iv, ierr := pyGetItem(obj, Str(name))
	if ierr == nil {
		return iv, nil
	}
	if !isLookupLike(ierr) {
		return nil, ierr
	}
	return e.undefined("", false, obj, true, Str(name), true), nil
}

func isLookupLike(err error) bool {
	e, ok := err.(*Error)
	if !ok {
		return false
	}
	switch e.Class {
	case "TypeError", "KeyError", "IndexError", "AttributeError":
		return true
	}
	return false
}

func isAttributeError(err error) bool {
	e, ok := err.(*Error)
	return ok && e.Class == "AttributeError"
}

// attrOf performs Python attribute access, including the sandbox checks.
func (e *Environment) attrOf(obj Value, name string) (Value, error) {
	if u, ok := obj.(*undefinedVal); ok {
		if strings.HasPrefix(name, "__") && strings.HasSuffix(name, "__") {
			return nil, attrErrorf("%s", name)
		}
		if u.kind == ChainableUndefined {
			return u, nil
		}
		return nil, u.fail()
	}
	if e.sandboxed && (name == "format" || name == "format_map") {
		if s, ok := obj.(strVal); ok {
			return e.sandboxFormatMethod(s, name), nil
		}
	}
	v, found, err := getAttrOnValue(obj, name)
	if err != nil {
		return nil, err
	}
	if !found {
		// Every Python object has the dunder attributes, so the sandbox
		// rejects them rather than reporting a missing attribute.
		if e.sandboxed && isDunderName(name) {
			return e.unsafeUndefined(obj, name), nil
		}
		return nil, attrErrorf("'%s' object has no attribute '%s'", TypeName(obj), name)
	}
	if e.sandboxed && !e.isSafeAttribute(obj, name) {
		return e.unsafeUndefined(obj, name), nil
	}
	return v, nil
}

func isDunderName(name string) bool {
	return len(name) > 4 && strings.HasPrefix(name, "__") && strings.HasSuffix(name, "__")
}
