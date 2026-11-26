package jinja

import (
	"math"
	"math/big"
)

func method(recv Value, name string, fn Func) Value {
	return &boundMethod{recv: recv, name: name, fn: fn}
}

var listMethods = map[string]bool{
	"count": true, "index": true, "append": true, "clear": true, "copy": true,
	"extend": true, "insert": true, "pop": true, "remove": true, "reverse": true, "sort": true,
}

var dictMethods = map[string]bool{
	"clear": true, "copy": true, "get": true, "items": true, "keys": true, "pop": true,
	"popitem": true, "setdefault": true, "update": true, "values": true,
}

// getAttrOnValue performs attribute access limited to the names builtin values
// expose to templates.
func getAttrOnValue(obj Value, name string) (Value, bool, error) {
	switch t := obj.(type) {
	case strVal:
		if hasStrMethod(t, name) {
			return method(obj, name, func(args []Value, kwargs *Dict) (Value, error) {
				return callStrMethod(t, name, args, kwargs)
			}), true, nil
		}
		return nil, false, nil
	case boolVal, intVal:
		_, i, _, _ := numOf(obj)
		switch name {
		case "bit_length":
			return method(obj, name, func(args []Value, kwargs *Dict) (Value, error) {
				return intOf(new(big.Int).Abs(i).BitLen()), nil
			}), true, nil
		case "is_integer":
			return method(obj, name, func(args []Value, kwargs *Dict) (Value, error) {
				return Bool(true), nil
			}), true, nil
		case "real", "numerator":
			return bigOf(new(big.Int).Set(i)), true, nil
		case "imag":
			return intOf(0), true, nil
		case "denominator":
			return intOf(1), true, nil
		}
		return nil, false, nil
	case floatVal:
		switch name {
		case "is_integer":
			return method(obj, name, func(args []Value, kwargs *Dict) (Value, error) {
				f := float64(t)
				return Bool(!math.IsInf(f, 0) && !math.IsNaN(f) && f == math.Trunc(f)), nil
			}), true, nil
		case "real":
			return t, true, nil
		case "imag":
			return floatVal(0), true, nil
		}
		return nil, false, nil
	case *listVal:
		if listMethods[name] {
			return method(obj, name, func(args []Value, kwargs *Dict) (Value, error) {
				return callListMethod(t, name, args, kwargs)
			}), true, nil
		}
		return nil, false, nil
	case *tupleVal:
		if t.group {
			switch name {
			case "grouper":
				return t.items[0], true, nil
			case "list":
				return t.items[1], true, nil
			}
		}
		if name == "count" || name == "index" {
			return method(obj, name, func(args []Value, kwargs *Dict) (Value, error) {
				return seqCountIndex(t.items, name, "tuple", args)
			}), true, nil
		}
		return nil, false, nil
	case *Dict:
		if dictMethods[name] {
			return method(obj, name, func(args []Value, kwargs *Dict) (Value, error) {
				return callDictMethod(t, name, args, kwargs)
			}), true, nil
		}
		return nil, false, nil
	case *rangeVal:
		switch name {
		case "start":
			return Int(t.start), true, nil
		case "stop":
			return Int(t.stop), true, nil
		case "step":
			return Int(t.step), true, nil
		case "count", "index":
			return method(obj, name, func(args []Value, kwargs *Dict) (Value, error) {
				return seqCountIndex(t.values(), name, "range", args)
			}), true, nil
		}
		return nil, false, nil
	case *loopVal:
		return loopAttr(t, name)
	case *nsVal:
		if v, ok := t.attrs.getStr(name); ok {
			return v, true, nil
		}
		return nil, false, nil
	case *cyclerVal:
		switch name {
		case "current":
			return t.items[t.pos], true, nil
		case "next":
			return method(obj, name, func(args []Value, kwargs *Dict) (Value, error) {
				v := t.items[t.pos]
				t.pos = (t.pos + 1) % len(t.items)
				return v, nil
			}), true, nil
		case "reset":
			return method(obj, name, func(args []Value, kwargs *Dict) (Value, error) {
				t.pos = 0
				return None(), nil
			}), true, nil
		}
		return nil, false, nil
	case *moduleVal:
		if name == "__name__" {
			if t.name == "" {
				return None(), true, nil
			}
			return Str(t.name), true, nil
		}
		if v, ok := t.exported.getStr(name); ok {
			return v, true, nil
		}
		return nil, false, nil
	case *macroVal:
		switch name {
		case "name":
			if t.name == "" {
				return None(), true, nil
			}
			return Str(t.name), true, nil
		case "arguments":
			items := make([]Value, len(t.arguments))
			for i, a := range t.arguments {
				items[i] = Str(a)
			}
			return newTuple(items), true, nil
		case "catch_kwargs":
			return Bool(t.catchKwargs), true, nil
		case "catch_varargs":
			return Bool(t.catchVarargs), true, nil
		case "caller":
			return Bool(t.caller), true, nil
		}
		return nil, false, nil
	case *blockRefVal:
		if name == "super" {
			if t.depth+1 >= len(t.stack) {
				return newUndefined(t.ctx.env.undefinedKind, "there is no parent block called "+reprStr(t.name)+".", true, nil, false, Str("super"), true), true, nil
			}
			return &blockRefVal{name: t.name, ctx: t.ctx, stack: t.stack, depth: t.depth + 1}, true, nil
		}
		return nil, false, nil
	case *typeVal:
		return nil, false, nil
	}
	return nil, false, nil
}

func loopAttr(l *loopVal, name string) (Value, bool, error) {
	n := len(l.items)
	switch name {
	case "index0":
		return intOf(l.index0), true, nil
	case "index":
		return intOf(l.index0 + 1), true, nil
	case "revindex":
		return intOf(n - l.index0), true, nil
	case "revindex0":
		return intOf(n - l.index0 - 1), true, nil
	case "first":
		return Bool(l.index0 == 0), true, nil
	case "last":
		return Bool(l.index0 == n-1), true, nil
	case "length":
		return intOf(n), true, nil
	case "depth":
		return intOf(l.depth0 + 1), true, nil
	case "depth0":
		return intOf(l.depth0), true, nil
	case "previtem":
		if l.index0 == 0 {
			return newUndefined(l.undefKind, "there is no previous item", true, nil, false, nil, false), true, nil
		}
		return l.items[l.index0-1], true, nil
	case "nextitem":
		if l.index0+1 >= n {
			return newUndefined(l.undefKind, "there is no next item", true, nil, false, nil, false), true, nil
		}
		return l.items[l.index0+1], true, nil
	case "cycle":
		return method(l, name, func(args []Value, kwargs *Dict) (Value, error) {
			if len(args) == 0 {
				return nil, typeErrorf("no items for cycling given")
			}
			return args[l.index0%len(args)], nil
		}), true, nil
	case "changed":
		return method(l, name, func(args []Value, kwargs *Dict) (Value, error) {
			same := l.hasChanged && len(l.lastChanged) == len(args)
			if same {
				for i := range args {
					eq, err := pyEq(l.lastChanged[i], args[i])
					if err != nil {
						return nil, err
					}
					if !eq {
						same = false
						break
					}
				}
			}
			if same {
				return Bool(false), nil
			}
			l.lastChanged = append([]Value{}, args...)
			l.hasChanged = true
			return Bool(true), nil
		}), true, nil
	}
	return nil, false, nil
}

func seqCountIndex(items []Value, name, what string, args []Value) (Value, error) {
	if len(args) < 1 {
		return nil, typeErrorf("%s.%s() takes at least 1 argument (0 given)", what, name)
	}
	if name == "count" {
		count := 0
		for _, item := range items {
			eq, err := pyEq(item, args[0])
			if err != nil {
				return nil, err
			}
			if eq {
				count++
			}
		}
		return intOf(count), nil
	}
	start, end, err := sliceBounds(len(items), args, 1)
	if err != nil {
		return nil, err
	}
	for i := start; i < end; i++ {
		eq, err := pyEq(items[i], args[0])
		if err != nil {
			return nil, err
		}
		if eq {
			return intOf(i), nil
		}
	}
	if what == "range" {
		return nil, valueErrorf("%s is not in range", Repr(args[0]))
	}
	return nil, valueErrorf("%s is not in %s", Repr(args[0]), what)
}

func callListMethod(l *listVal, name string, args []Value, kwargs *Dict) (Value, error) {
	switch name {
	case "count", "index":
		return seqCountIndex(l.items, name, "list", args)
	case "append":
		if len(args) != 1 {
			return nil, typeErrorf("list.append() takes exactly one argument (%d given)", len(args))
		}
		l.items = append(l.items, args[0])
		return None(), nil
	case "clear":
		l.items = nil
		return None(), nil
	case "copy":
		items := make([]Value, len(l.items))
		copy(items, l.items)
		return newList(items), nil
	case "extend":
		if len(args) != 1 {
			return nil, typeErrorf("list.extend() takes exactly one argument (%d given)", len(args))
		}
		items, err := iterate(args[0])
		if err != nil {
			return nil, err
		}
		l.items = append(l.items, items...)
		return None(), nil
	case "insert":
		if len(args) != 2 {
			return nil, typeErrorf("list.insert() takes exactly 2 arguments (%d given)", len(args))
		}
		i, err := pyIndex(args[0], "list")
		if err != nil {
			return nil, err
		}
		if i < 0 {
			i += len(l.items)
			if i < 0 {
				i = 0
			}
		}
		if i > len(l.items) {
			i = len(l.items)
		}
		l.items = append(l.items, nil)
		copy(l.items[i+1:], l.items[i:])
		l.items[i] = args[1]
		return None(), nil
	case "pop":
		if len(l.items) == 0 {
			return nil, indexErrorf("pop from empty list")
		}
		i := len(l.items) - 1
		if len(args) > 0 {
			n, err := pyIndex(args[0], "list")
			if err != nil {
				return nil, err
			}
			i = n
			if i < 0 {
				i += len(l.items)
			}
			if i < 0 || i >= len(l.items) {
				return nil, indexErrorf("pop index out of range")
			}
		}
		v := l.items[i]
		l.items = append(l.items[:i], l.items[i+1:]...)
		return v, nil
	case "remove":
		if len(args) != 1 {
			return nil, typeErrorf("list.remove() takes exactly one argument (%d given)", len(args))
		}
		for i, item := range l.items {
			eq, err := pyEq(item, args[0])
			if err != nil {
				return nil, err
			}
			if eq {
				l.items = append(l.items[:i], l.items[i+1:]...)
				return None(), nil
			}
		}
		return nil, valueErrorf("list.remove(x): x not in list")
	case "reverse":
		for i, j := 0, len(l.items)-1; i < j; i, j = i+1, j-1 {
			l.items[i], l.items[j] = l.items[j], l.items[i]
		}
		return None(), nil
	case "sort":
		var keyFn func(Value) (Value, error)
		reverse := false
		if kwargs != nil {
			if k, ok := kwargs.getStr("key"); ok && k != Value(noneValue) {
				keyFn = func(v Value) (Value, error) {
					return callValueSimple(k, []Value{v}, nil)
				}
			}
			if r, ok := kwargs.getStr("reverse"); ok {
				b, err := Truthy(r)
				if err != nil {
					return nil, err
				}
				reverse = b
			}
		}
		if len(args) > 0 {
			return nil, typeErrorf("sort() takes no positional arguments")
		}
		if err := sortValues(l.items, keyFn, reverse); err != nil {
			return nil, err
		}
		return None(), nil
	}
	return nil, attrErrorf("'list' object has no attribute '%s'", name)
}

func callDictMethod(d *Dict, name string, args []Value, kwargs *Dict) (Value, error) {
	switch name {
	case "clear":
		d.clear()
		return None(), nil
	case "copy":
		return d.copy(), nil
	case "get":
		if len(args) < 1 {
			return nil, typeErrorf("get expected at least 1 argument, got 0")
		}
		if _, err := hashKey(args[0]); err != nil {
			return nil, err
		}
		if v, ok := d.Get(args[0]); ok {
			return v, nil
		}
		if len(args) > 1 {
			return args[1], nil
		}
		return None(), nil
	case "items":
		return &viewVal{kind: "dict_items", items: d.items()}, nil
	case "keys":
		return &viewVal{kind: "dict_keys", items: d.Keys()}, nil
	case "values":
		vals := make([]Value, len(d.values))
		copy(vals, d.values)
		return &viewVal{kind: "dict_values", items: vals}, nil
	case "pop":
		if len(args) < 1 {
			return nil, typeErrorf("pop expected at least 1 argument, got 0")
		}
		if _, err := hashKey(args[0]); err != nil {
			return nil, err
		}
		if v, ok := d.Get(args[0]); ok {
			d.delete(args[0])
			return v, nil
		}
		if len(args) > 1 {
			return args[1], nil
		}
		return nil, keyErrorf("%s", Repr(args[0]))
	case "popitem":
		if d.Len() == 0 {
			return nil, keyErrorf("'popitem(): dictionary is empty'")
		}
		i := d.Len() - 1
		k, v := d.keys[i], d.values[i]
		d.delete(k)
		return Tuple(k, v), nil
	case "setdefault":
		if len(args) < 1 {
			return nil, typeErrorf("setdefault expected at least 1 argument, got 0")
		}
		if _, err := hashKey(args[0]); err != nil {
			return nil, err
		}
		if v, ok := d.Get(args[0]); ok {
			return v, nil
		}
		var def Value = noneValue
		if len(args) > 1 {
			def = args[1]
		}
		if err := d.Set(args[0], def); err != nil {
			return nil, err
		}
		return def, nil
	case "update":
		if len(args) > 1 {
			return nil, typeErrorf("update expected at most 1 argument, got %d", len(args))
		}
		if len(args) == 1 {
			switch src := args[0].(type) {
			case *Dict:
				for i, k := range src.keys {
					if err := d.Set(k, src.values[i]); err != nil {
						return nil, err
					}
				}
			default:
				items, err := iterate(args[0])
				if err != nil {
					return nil, typeErrorf("'%s' object is not iterable", TypeName(args[0]))
				}
				for i, item := range items {
					pair, err := iterate(item)
					if err != nil {
						return nil, typeErrorf("cannot convert dictionary update sequence element #%d to a sequence", i)
					}
					if len(pair) != 2 {
						return nil, valueErrorf("dictionary update sequence element #%d has length %d; 2 is required", i, len(pair))
					}
					if err := d.Set(pair[0], pair[1]); err != nil {
						return nil, err
					}
				}
			}
		}
		if kwargs != nil {
			for i, k := range kwargs.keys {
				if err := d.Set(k, kwargs.values[i]); err != nil {
					return nil, err
				}
			}
		}
		return None(), nil
	}
	return nil, attrErrorf("'dict' object has no attribute '%s'", name)
}
