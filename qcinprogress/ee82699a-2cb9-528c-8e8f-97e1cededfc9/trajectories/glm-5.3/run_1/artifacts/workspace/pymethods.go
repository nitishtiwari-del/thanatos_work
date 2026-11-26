// Container method implementations for builtin values.
//
// Copyright (c) 2001, 2002 Zope Foundation and Contributors.
// All Rights Reserved.
//
// This software is subject to the provisions of the Zope Public License,
// Version 2.1 (ZPL).  A copy of the ZPL should accompany this distribution.
// THIS SOFTWARE IS PROVIDED "AS IS" AND ANY AND ALL EXPRESS OR IMPLIED
// WARRANTIES ARE DISCLAIMED, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
// WARRANTIES OF TITLE, MERCHANTABILITY, AGAINST INFRINGEMENT, AND FITNESS
// FOR A PARTICULAR PURPOSE.
//
// Modified 2026-11-10 as part of the migration of Chameleon to Go.

package chameleon

import "strings"

func listMethodCall(l *pyListT, name string, args []Value, kwargs []Keyword) (Value, error) {
	switch name {
	case "append":
		if len(args) != 1 {
			return nil, raiseTypeErr("append() takes exactly one argument (%d given)", len(args))
		}
		l.items = append(l.items, args[0])
		return NoneVal, nil
	case "clear":
		l.items = l.items[:0]
		return NoneVal, nil
	case "copy":
		out := make([]Value, len(l.items))
		copy(out, l.items)
		return &pyListT{out}, nil
	case "count":
		if len(args) != 1 {
			return nil, raiseTypeErr("count() takes exactly one argument (%d given)", len(args))
		}
		n := 0
		for _, it := range l.items {
			eq, err := pyEq(it, args[0])
			if err != nil {
				return nil, err
			}
			if eq {
				n++
			}
		}
		return intFromInt64(int64(n)), nil
	case "extend":
		if len(args) != 1 {
			return nil, raiseTypeErr("extend() takes exactly one argument (%d given)", len(args))
		}
		items, err := pyIterate(args[0])
		if err != nil {
			return nil, err
		}
		l.items = append(l.items, items...)
		return NoneVal, nil
	case "index":
		if len(args) == 0 {
			return nil, raiseTypeErr("index() takes at least 1 argument (0 given)")
		}
		start, end := 0, len(l.items)
		if len(args) >= 2 {
			n, err := pyIndexInt(args[1], "slice indices must be integers or have an __index__ method")
			if err != nil {
				return nil, err
			}
			start = adjustIndex(n, len(l.items))
		}
		if len(args) >= 3 {
			n, err := pyIndexInt(args[2], "slice indices must be integers or have an __index__ method")
			if err != nil {
				return nil, err
			}
			end = adjustIndex(n, len(l.items))
		}
		for i := start; i < end; i++ {
			eq, err := pyEq(l.items[i], args[0])
			if err != nil {
				return nil, err
			}
			if eq {
				return intFromInt64(int64(i)), nil
			}
		}
		return nil, raiseValueErr("%s is not in list", mustRepr(args[0]))
	case "insert":
		if len(args) != 2 {
			return nil, raiseTypeErr("insert() takes exactly 2 arguments (%d given)", len(args))
		}
		i, err := pyIndexInt(args[0], "'%s' object cannot be interpreted as an integer", typeName(args[0]))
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
		return NoneVal, nil
	case "pop":
		if len(args) > 1 {
			return nil, raiseTypeErr("pop() takes at most 1 argument (%d given)", len(args))
		}
		if len(l.items) == 0 {
			return nil, raiseIndexErr("pop from empty list")
		}
		i := len(l.items) - 1
		if len(args) == 1 {
			n, err := pyIndexInt(args[0], "'%s' object cannot be interpreted as an integer", typeName(args[0]))
			if err != nil {
				return nil, err
			}
			i = n
			if i < 0 {
				i += len(l.items)
			}
			if i < 0 || i >= len(l.items) {
				return nil, raiseIndexErr("pop index out of range")
			}
		}
		v := l.items[i]
		l.items = append(l.items[:i], l.items[i+1:]...)
		return v, nil
	case "remove":
		if len(args) != 1 {
			return nil, raiseTypeErr("remove() takes exactly one argument (%d given)", len(args))
		}
		for i, it := range l.items {
			eq, err := pyEq(it, args[0])
			if err != nil {
				return nil, err
			}
			if eq {
				l.items = append(l.items[:i], l.items[i+1:]...)
				return NoneVal, nil
			}
		}
		return nil, raiseValueErr("list.remove(x): x not in list")
	case "reverse":
		for i, j := 0, len(l.items)-1; i < j; i, j = i+1, j-1 {
			l.items[i], l.items[j] = l.items[j], l.items[i]
		}
		return NoneVal, nil
	case "sort":
		var reverse bool
		var keyFn Value
		for _, kv := range kwargs {
			switch kv.Name {
			case "reverse":
				truth, err := pyTruth(kv.Value)
				if err != nil {
					return nil, err
				}
				reverse = truth
			case "key":
				keyFn = kv.Value
			default:
				return nil, raiseTypeErr("sort() got an unexpected keyword argument '%s'", kv.Name)
			}
		}
		if len(args) > 0 {
			return nil, raiseTypeErr("sort() takes no positional arguments")
		}
		if err := sortValues(l.items, keyFn, reverse); err != nil {
			return nil, err
		}
		return NoneVal, nil
	}
	return nil, raiseAttrErr(l, name)
}

func tupleMethodCall(t *pyTupleT, name string, args []Value, kwargs []Keyword) (Value, error) {
	switch name {
	case "count":
		if len(args) != 1 {
			return nil, raiseTypeErr("count() takes exactly one argument (%d given)", len(args))
		}
		n := 0
		for _, it := range t.items {
			eq, err := pyEq(it, args[0])
			if err != nil {
				return nil, err
			}
			if eq {
				n++
			}
		}
		return intFromInt64(int64(n)), nil
	case "index":
		if len(args) == 0 {
			return nil, raiseTypeErr("index() takes at least 1 argument (0 given)")
		}
		for i, it := range t.items {
			eq, err := pyEq(it, args[0])
			if err != nil {
				return nil, err
			}
			if eq {
				return intFromInt64(int64(i)), nil
			}
		}
		return nil, raiseValueErr("tuple.index(x): x not in tuple")
	}
	return nil, raiseAttrErr(t, name)
}

func dictMethodCall(d *pyDictT, name string, args []Value, kwargs []Keyword) (Value, error) {
	switch name {
	case "clear":
		d.clear()
		return NoneVal, nil
	case "copy":
		out := newDict()
		out.update(d)
		return out, nil
	case "get":
		if len(args) < 1 || len(args) > 2 {
			return nil, raiseTypeErr("get() takes at most 2 arguments (%d given)", len(args))
		}
		v, ok := d.get(args[0])
		if !ok {
			if len(args) == 2 {
				return args[1], nil
			}
			return NoneVal, nil
		}
		return v, nil
	case "items":
		return &pyViewT{kind: "items", d: d}, nil
	case "keys":
		return &pyViewT{kind: "keys", d: d}, nil
	case "values":
		return &pyViewT{kind: "values", d: d}, nil
	case "pop":
		if len(args) < 1 || len(args) > 2 {
			return nil, raiseTypeErr("pop() takes at most 2 arguments (%d given)", len(args))
		}
		v, ok := d.get(args[0])
		if !ok {
			if len(args) == 2 {
				return args[1], nil
			}
			return nil, raiseKeyErr(args[0])
		}
		_, _ = d.del(args[0])
		return v, nil
	case "popitem":
		k, v, ok := d.popItem()
		if !ok {
			return nil, raiseKeyErr(strVal("dictionary is empty"))
		}
		return &pyTupleT{[]Value{k, v}}, nil
	case "setdefault":
		if len(args) < 1 || len(args) > 2 {
			return nil, raiseTypeErr("setdefault() takes at most 2 arguments (%d given)", len(args))
		}
		if v, ok := d.get(args[0]); ok {
			return v, nil
		}
		var v Value = NoneVal
		if len(args) == 2 {
			v = args[1]
		}
		if err := d.set(args[0], v); err != nil {
			return nil, err
		}
		return v, nil
	case "update":
		if len(args) > 1 {
			return nil, raiseTypeErr("update() takes at most 1 positional argument (%d given)", len(args))
		}
		for _, kv := range kwargs {
			_ = d.set(strVal(kv.Name), kv.Value)
		}
		if len(args) == 1 {
			switch src := args[0].(type) {
			case *pyDictT:
				d.update(src)
			default:
				items, err := pyIterate(args[0])
				if err != nil {
					return nil, raiseTypeErr("cannot convert dictionary update sequence element #0 to a sequence")
				}
				for _, it := range items {
					pair, err := pyIterate(it)
					if err != nil || len(pair) != 2 {
						return nil, raiseValueErr("dictionary update sequence element #0 has length %d; 2 is required", len(pair))
					}
					if err := d.set(pair[0], pair[1]); err != nil {
						return nil, err
					}
				}
			}
		}
		return NoneVal, nil
	case "fromkeys":
		if len(args) < 1 {
			return nil, raiseTypeErr("fromkeys() takes at least 1 argument (0 given)")
		}
		var v Value = NoneVal
		if len(args) == 2 {
			v = args[1]
		}
		out := newDict()
		items, err := pyIterate(args[0])
		if err != nil {
			return nil, err
		}
		for _, k := range items {
			if err := out.set(k, v); err != nil {
				return nil, err
			}
		}
		return out, nil
	}
	return nil, raiseAttrErr(d, name)
}

func setMethodCall(s *pySetT, name string, args []Value, kwargs []Keyword) (Value, error) {
	switch name {
	case "add":
		if len(args) != 1 {
			return nil, raiseTypeErr("add() takes exactly one argument (%d given)", len(args))
		}
		return NoneVal, s.add(args[0])
	case "clear":
		s.table = make([]setSlot, setMinSize)
		s.mask = setMinSize - 1
		s.fill = 0
		s.used = 0
		return NoneVal, nil
	case "copy":
		var vals []Value
		vals = append(vals, s.keys()...)
		return buildSetLike(s, vals)
	case "discard":
		if len(args) != 1 {
			return nil, raiseTypeErr("discard() takes exactly one argument (%d given)", len(args))
		}
		_, err := s.discard(args[0])
		if err != nil {
			return nil, err
		}
		return NoneVal, nil
	case "pop":
		v, ok := s.pop()
		if !ok {
			return nil, raiseKeyErr(strVal("pop from an empty set"))
		}
		return v, nil
	case "remove":
		if len(args) != 1 {
			return nil, raiseTypeErr("remove() takes exactly one argument (%d given)", len(args))
		}
		found, err := s.discard(args[0])
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, raiseKeyErr(args[0])
		}
		return NoneVal, nil
	case "union":
		if len(args) == 0 {
			return buildSetLike(s, s.keys())
		}
		var vals []Value
		vals = append(vals, s.keys()...)
		for _, a := range args {
			items, err := pyIterate(a)
			if err != nil {
				return nil, err
			}
			vals = append(vals, items...)
		}
		return buildSetLike(s, vals)
	case "update":
		for _, a := range args {
			items, err := pyIterate(a)
			if err != nil {
				return nil, err
			}
			for _, it := range items {
				if err := s.add(it); err != nil {
					return nil, err
				}
			}
		}
		return NoneVal, nil
	case "intersection", "difference", "symmetric_difference", "isdisjoint",
		"issubset", "issuperset", "intersection_update", "difference_update",
		"symmetric_difference_update":
		if len(args) != 1 {
			return nil, raiseTypeErr("%s() takes exactly one argument (%d given)", name, len(args))
		}
		otherItems, err := pyIterate(args[0])
		if err != nil {
			return nil, err
		}
		other := newSetVal()
		for _, it := range otherItems {
			if err := other.add(it); err != nil {
				return nil, err
			}
		}
		switch name {
		case "intersection":
			var vals []Value
			for _, k := range s.keys() {
				if ok, _ := other.contains(k); ok {
					vals = append(vals, k)
				}
			}
			return buildSetLike(s, vals)
		case "difference":
			var vals []Value
			for _, k := range s.keys() {
				if ok, _ := other.contains(k); !ok {
					vals = append(vals, k)
				}
			}
			return buildSetLike(s, vals)
		case "symmetric_difference":
			var vals []Value
			for _, k := range s.keys() {
				if ok, _ := other.contains(k); !ok {
					vals = append(vals, k)
				}
			}
			for _, k := range other.keys() {
				if ok, _ := s.contains(k); !ok {
					vals = append(vals, k)
				}
			}
			return buildSetLike(s, vals)
		case "isdisjoint":
			for _, k := range s.keys() {
				if ok, _ := other.contains(k); ok {
					return FalseVal, nil
				}
			}
			return TrueVal, nil
		case "issubset":
			for _, k := range s.keys() {
				if ok, _ := other.contains(k); !ok {
					return FalseVal, nil
				}
			}
			return TrueVal, nil
		case "issuperset":
			for _, k := range other.keys() {
				if ok, _ := s.contains(k); !ok {
					return FalseVal, nil
				}
			}
			return TrueVal, nil
		case "intersection_update":
			var toDiscard []Value
			for _, k := range s.keys() {
				if ok, _ := other.contains(k); !ok {
					toDiscard = append(toDiscard, k)
				}
			}
			for _, k := range toDiscard {
				s.discard(k)
			}
			return NoneVal, nil
		case "difference_update":
			for _, k := range other.keys() {
				s.discard(k)
			}
			return NoneVal, nil
		case "symmetric_difference_update":
			for _, k := range s.keys() {
				if ok, _ := other.contains(k); ok {
					s.discard(k)
				}
			}
			for _, k := range other.keys() {
				if ok, _ := s.contains(k); !ok {
					s.add(k)
				}
			}
			return NoneVal, nil
		}
	}
	return nil, raiseAttrErr(s, name)
}

func bytesMethodCall(b *pyBytesT, name string, args []Value, kwargs []Keyword) (Value, error) {
	switch name {
	case "decode":
		enc := "utf-8"
		if len(args) > 0 {
			s, ok := goStr(args[0])
			if !ok {
				return nil, raiseTypeErr("decode() argument 'encoding' must be str, not %s", typeName(args[0]))
			}
			enc = s
		}
		if len(args) > 1 {
			return nil, raiseTypeErr("decode() takes at most 2 arguments (%d given)", len(args))
		}
		s, err := decodeBytes(b.v, enc, "strict")
		if err != nil {
			return nil, err
		}
		return strVal(s), nil
	case "hex":
		const hexd = "0123456789abcdef"
		var out strings.Builder
		for _, c := range b.v {
			out.WriteByte(hexd[c>>4])
			out.WriteByte(hexd[c&0xf])
		}
		return strVal(out.String()), nil
	case "lower":
		return &pyBytesT{[]byte(strings.ToLower(string(b.v)))}, nil
	case "upper":
		return &pyBytesT{[]byte(strings.ToUpper(string(b.v)))}, nil
	case "count":
		if len(args) < 1 {
			return nil, raiseTypeErr("count() takes at least 1 argument (0 given)")
		}
		sub, err := bytesArg(args[0])
		if err != nil {
			return nil, err
		}
		return intFromInt64(int64(strings.Count(string(b.v), string(sub)))), nil
	case "endswith", "startswith":
		if len(args) < 1 {
			return nil, raiseTypeErr("%s() takes at least 1 argument (0 given)", name)
		}
		sub, err := bytesArg(args[0])
		if err != nil {
			return nil, err
		}
		if name == "startswith" {
			return Bool(strings.HasPrefix(string(b.v), string(sub))), nil
		}
		return Bool(strings.HasSuffix(string(b.v), string(sub))), nil
	case "find":
		if len(args) < 1 {
			return nil, raiseTypeErr("find() takes at least 1 argument (0 given)")
		}
		sub, err := bytesArg(args[0])
		if err != nil {
			return nil, err
		}
		return intFromInt64(int64(strings.Index(string(b.v), string(sub)))), nil
	}
	return nil, raiseAttrErr(b, name)
}

func bytesArg(v Value) ([]byte, error) {
	switch t := v.(type) {
	case *pyBytesT:
		return t.v, nil
	case *pyIntT:
		if t.v.IsInt64() && t.v.Int64() >= 0 && t.v.Int64() < 256 {
			return []byte{byte(t.v.Int64())}, nil
		}
		return nil, raiseValueErr("byte must be in range(0, 256)")
	}
	return nil, raiseTypeErr("cannot use '%s' in bytes-like context", typeName(v))
}
