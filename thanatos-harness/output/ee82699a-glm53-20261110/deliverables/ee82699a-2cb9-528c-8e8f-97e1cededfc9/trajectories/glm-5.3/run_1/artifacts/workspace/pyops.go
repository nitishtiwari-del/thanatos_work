// Attribute and subscript protocols, calls, and iteration.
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

import (
	"math/big"
	"strings"
)

// pyClassT is a user-defined or host class (also used for ErrorInfo etc).
type pyClassT struct {
	name string
}

func (pyClassT) pyval() {}

// ---------------------------------------------------------------- getattr

// pyGetAttr implements attribute lookup on a value.
func pyGetAttr(v Value, attr string) (Value, error) {
	switch t := v.(type) {
	case *pyStrT:
		if m, ok := strAttr(t, attr); ok {
			return m, nil
		}
	case *pyBytesT:
		if m, ok := bytesAttr(t, attr); ok {
			return m, nil
		}
	case *pyListT:
		if m, ok := listAttr(t, attr); ok {
			return m, nil
		}
	case *pyTupleT:
		if m, ok := tupleAttr(t, attr); ok {
			return m, nil
		}
	case *pyDictT:
		if m, ok := dictAttr(t, attr); ok {
			return m, nil
		}
	case *pySetT:
		if m, ok := setAttr(t, attr); ok {
			return m, nil
		}
	case *pyFrozenSetT:
		if m, ok := setAttr(&t.pySetT, attr); ok {
			return m, nil
		}
	case *pyRangeT:
		switch attr {
		case "start":
			return &pyIntT{t.start}, nil
		case "stop":
			return &pyIntT{t.stop}, nil
		case "step":
			return &pyIntT{t.step}, nil
		}
	case *pySliceT:
		switch attr {
		case "start":
			return t.start, nil
		case "stop":
			return t.stop, nil
		case "step":
			return t.step, nil
		}
	case *pyIntT:
		switch attr {
		case "bit_length":
			return boundMethod("bit_length", t, intBitLength), nil
		case "denominator":
			return intFromInt64(1), nil
		case "numerator":
			return &pyIntT{t.v}, nil
		case "real":
			return t, nil
		case "imag":
			return intFromInt64(0), nil
		}
	case *pyFloatT:
		switch attr {
		case "is_integer":
			return boundMethod("is_integer", t, floatIsInteger), nil
		case "real":
			return t, nil
		case "imag":
			return Float(0), nil
		}
	case *pyBoolT:
		switch attr {
		case "bit_length":
			return boundMethod("bit_length", t, boolBitLength), nil
		case "denominator":
			return intFromInt64(1), nil
		case "numerator":
			return intFromInt64(b2i2(t)), nil
		case "real":
			return intFromInt64(b2i2(t)), nil
		case "imag":
			return intFromInt64(0), nil
		}
	case *pyObjectT:
		if a, ok := t.o.Attrs[attr]; ok {
			return a, nil
		}
	case *pyFuncT:
		if attr == "__name__" {
			return strVal(t.name), nil
		}
	case *pyClassT:
		if attr == "__name__" {
			return strVal(t.name), nil
		}
	case *pyTypeT:
		if attr == "__name__" {
			return strVal(t.name), nil
		}
	case *pyMacroT:
		if attr == "include" {
			return t.fn, nil
		}
	case *pyMacrosT:
		if attr == "names" {
			names, err := t.t.MacroNames()
			if err != nil {
				return nil, err
			}
			out := make([]Value, len(names))
			for i, n := range names {
				out[i] = strVal(n)
			}
			return &pyListT{out}, nil
		}
	case *pyTemplateT:
		return t.t.attr(attr)
	case *pyExcT:
		switch attr {
		case "args":
			return &pyTupleT{t.args}, nil
		case "__class__":
			return t.typ, nil
		case "lineno":
			if t.line != 0 {
				return intFromInt64(int64(t.line)), nil
			}
			return NoneVal, nil
		case "offset":
			if t.col != 0 {
				return intFromInt64(int64(t.col)), nil
			}
			return NoneVal, nil
		}
		if len(t.args) >= 3 {
			switch attr {
			case "errno":
				return t.args[0], nil
			case "strerror":
				return t.args[1], nil
			}
		}
		if t.typ.name == "StopIteration" && t.args != nil {
			if attr == "value" {
				return t.args[0], nil
			}
		}
	case *pyViewT:
		if attr == "mapping" {
			return t.d, nil
		}
	}
	// __class__ for every value
	if attr == "__class__" {
		return typeOf(v), nil
	}
	return nil, raiseAttrErr(v, attr)
}

// boundMethod wraps a Go function as a bound builtin method value.
func boundMethod(name string, self Value, fn func(args []Value, kwargs []Keyword) (Value, error)) *pyFuncT {
	return &pyFuncT{name: name, self: self, bound: true, goFn: fn}
}

func typeOf(v Value) *pyTypeT {
	switch v.(type) {
	case *pyNoneT:
		return builtinTypes["NoneType"]
	case *pyBoolT:
		return builtinTypes["bool"]
	case *pyIntT:
		return builtinTypes["int"]
	case *pyFloatT:
		return builtinTypes["float"]
	case *pyStrT:
		return builtinTypes["str"]
	case *pyBytesT:
		return builtinTypes["bytes"]
	case *pyListT:
		return builtinTypes["list"]
	case *pyTupleT:
		return builtinTypes["tuple"]
	case *pyDictT:
		return builtinTypes["dict"]
	case *pySetT:
		return builtinTypes["set"]
	case *pyFrozenSetT:
		return builtinTypes["frozenset"]
	case *pyRangeT:
		return builtinTypes["range"]
	case *pySliceT:
		return builtinTypes["slice"]
	case *pyObjectT:
		n := v.(*pyObjectT).o.Class
		if t, ok := builtinTypes[n]; ok {
			return t
		}
		return &pyTypeT{name: n}
	case *pyExcT:
		return v.(*pyExcT).typ
	}
	return &pyTypeT{name: TypeName(v)}
}

func intBitLength(args []Value, kwargs []Keyword) (Value, error) {
	self, _ := args[0].(*pyIntT)
	return intFromInt64(int64(self.v.BitLen())), nil
}

func boolBitLength(args []Value, kwargs []Keyword) (Value, error) {
	b := args[0].(*pyBoolT)
	if b.v {
		return intFromInt64(1), nil
	}
	return intFromInt64(0), nil
}

func floatIsInteger(args []Value, kwargs []Keyword) (Value, error) {
	f := args[0].(*pyFloatT)
	return Bool(f.v == float64(int64(f.v))), nil
}

// strAttr returns bound str methods.
func strAttr(s *pyStrT, attr string) (Value, bool) {
	switch attr {
	case "upper", "lower", "casefold", "capitalize", "title", "swapcase",
		"strip", "lstrip", "rstrip", "split", "rsplit", "splitlines", "join",
		"replace", "startswith", "endswith", "find", "rfind", "index", "rindex",
		"count", "center", "ljust", "rjust", "zfill", "partition", "rpartition",
		"format", "format_map", "encode", "expandtabs", "isalpha", "isalnum",
		"isidentifier", "isprintable", "isascii", "isdigit", "isdecimal",
		"isnumeric", "islower", "isupper", "isspace", "istitle",
		"removeprefix", "removesuffix":
		return boundMethod(attr, s, func(args []Value, kwargs []Keyword) (Value, error) {
			return strMethodCall(s, attr, args, kwargs)
		}), true
	}
	return nil, false
}

func bytesAttr(b *pyBytesT, attr string) (Value, bool) {
	switch attr {
	case "decode", "hex", "lower", "upper", "count", "endswith", "startswith", "find":
		return boundMethod(attr, b, func(args []Value, kwargs []Keyword) (Value, error) {
			return bytesMethodCall(b, attr, args, kwargs)
		}), true
	}
	return nil, false
}

func listAttr(l *pyListT, attr string) (Value, bool) {
	switch attr {
	case "append", "clear", "copy", "count", "extend", "index", "insert",
		"pop", "remove", "reverse", "sort":
		return boundMethod(attr, l, func(args []Value, kwargs []Keyword) (Value, error) {
			return listMethodCall(l, attr, args, kwargs)
		}), true
	}
	return nil, false
}

func tupleAttr(t *pyTupleT, attr string) (Value, bool) {
	switch attr {
	case "count", "index":
		return boundMethod(attr, t, func(args []Value, kwargs []Keyword) (Value, error) {
			return tupleMethodCall(t, attr, args, kwargs)
		}), true
	}
	return nil, false
}

func dictAttr(d *pyDictT, attr string) (Value, bool) {
	switch attr {
	case "clear", "copy", "fromkeys", "get", "items", "keys", "pop",
		"popitem", "setdefault", "update", "values":
		return boundMethod(attr, d, func(args []Value, kwargs []Keyword) (Value, error) {
			return dictMethodCall(d, attr, args, kwargs)
		}), true
	}
	return nil, false
}

func setAttr(s *pySetT, attr string) (Value, bool) {
	switch attr {
	case "add", "clear", "copy", "difference", "difference_update", "discard",
		"intersection", "intersection_update", "isdisjoint", "issubset",
		"issuperset", "pop", "remove", "symmetric_difference",
		"symmetric_difference_update", "union", "update":
		return boundMethod(attr, s, func(args []Value, kwargs []Keyword) (Value, error) {
			return setMethodCall(s, attr, args, kwargs)
		}), true
	}
	return nil, false
}

// ---------------------------------------------------------------- setattr

func pySetAttr(v Value, attr string, val Value) error {
	if t, ok := v.(*pyObjectT); ok {
		if t.o.Attrs == nil {
			t.o.Attrs = map[string]Value{}
		}
		t.o.Attrs[attr] = val
		return nil
	}
	if attr == "__dict__" {
		return nil
	}
	return raiseAttrErr(v, attr)
}

func pyDelAttr(v Value, attr string) error {
	if t, ok := v.(*pyObjectT); ok {
		if _, ok := t.o.Attrs[attr]; ok {
			delete(t.o.Attrs, attr)
			return nil
		}
		return raiseAttrErr(v, attr)
	}
	return raiseAttrErr(v, attr)
}

// ---------------------------------------------------------------- getitem

// pyGetItem implements v[key].
func pyGetItem(v Value, key Value) (Value, error) {
	switch t := v.(type) {
	case *pyListT:
		if sl, ok := key.(*pySliceT); ok {
			return listSlice(t, sl)
		}
		i, err := indexArg(key, "list indices must be integers or slices, not %s")
		if err != nil {
			return nil, err
		}
		if i < 0 {
			i += len(t.items)
		}
		if i < 0 || i >= len(t.items) {
			return nil, raiseIndexErr("list")
		}
		return t.items[i], nil
	case *pyTupleT:
		if sl, ok := key.(*pySliceT); ok {
			return tupleSlice(t, sl)
		}
		i, err := indexArg(key, "tuple indices must be integers or slices, not %s")
		if err != nil {
			return nil, err
		}
		if i < 0 {
			i += len(t.items)
		}
		if i < 0 || i >= len(t.items) {
			return nil, raiseIndexErr("tuple")
		}
		return t.items[i], nil
	case *pyStrT:
		if sl, ok := key.(*pySliceT); ok {
			return strSlice(t, sl)
		}
		i, err := indexArg(key, "string indices must be integers, not %s")
		if err != nil {
			return nil, err
		}
		r := t.runesOf()
		if i < 0 {
			i += len(r)
		}
		if i < 0 || i >= len(r) {
			return nil, raiseIndexErr("string")
		}
		return strVal(string(r[i])), nil
	case *pyBytesT:
		if sl, ok := key.(*pySliceT); ok {
			return bytesSlice(t, sl)
		}
		i, err := indexArg(key, "index must be int, not %s")
		if err != nil {
			return nil, err
		}
		if i < 0 {
			i += len(t.v)
		}
		if i < 0 || i >= len(t.v) {
			return nil, raiseIndexErr("index")
		}
		return intFromInt64(int64(t.v[i])), nil
	case *pyDictT:
		val, ok := t.get(key)
		if !ok {
			return nil, raiseKeyErr(key)
		}
		return val, nil
	case *pyRangeT:
		if sl, ok := key.(*pySliceT); ok {
			return rangeSlice(t, sl)
		}
		i, err := indexArg(key, "range indices must be integers or slices, not %s")
		if err != nil {
			return nil, err
		}
		n, _ := rangeLen(t)
		idx := i
		if idx < 0 {
			idx += int(n)
		}
		if idx < 0 || idx >= int(n) {
			return nil, raiseIndexErr("range")
		}
		return &pyIntT{new(big.Int).Add(t.start, new(big.Int).Mul(big.NewInt(int64(idx)), t.step))}, nil
	case *pyObjectT:
		if t.o.GetItem != nil {
			return t.o.GetItem(key)
		}
		return nil, raiseTypeErr("'%s' object is not subscriptable", typeName(v))
	case *pyTemplateT:
		if s, ok := key.(*pyStrT); ok {
			return t.t.macroValue(s.v)
		}
		return nil, raiseTypeErr("'%s' object is not subscriptable", typeName(v))
	case *pyMacrosT:
		if s, ok := key.(*pyStrT); ok {
			return t.t.macroValue(s.v)
		}
		return nil, raiseTypeErr("'%s' object is not subscriptable", typeName(v))
	case *pyExcT:
		if s, ok := key.(*pyStrT); ok {
			if s.v == "args" {
				return &pyTupleT{t.args}, nil
			}
		}
		return nil, raiseTypeErr("'%s' object is not subscriptable", typeName(v))
	}
	return nil, raiseTypeErr("'%s' object is not subscriptable", typeName(v))
}

func indexArg(key Value, format string) (int, error) {
	switch k := key.(type) {
	case *pyIntT:
		return clampToInt(k.v)
	case *pyBoolT:
		return int(b2i2(k)), nil
	}
	return 0, raiseTypeErr(format, typeName(key))
}

// sliceIndices computes the slice bounds for a length.
func sliceIndices(sl *pySliceT, length int) (start, stop, step int, err error) {
	step = 1
	if sl.step != nil {
		switch s := sl.step.(type) {
		case *pyIntT:
			step, err = clampToInt(s.v)
			if err != nil {
				return 0, 0, 0, raiseValueErr("slice step cannot be zero or of wrong type")
			}
		case *pyBoolT:
			step = int(b2i2(s))
		default:
			return 0, 0, 0, raiseTypeErr("slice indices must be integers or None or have an __index__ method")
		}
		if step == 0 {
			return 0, 0, 0, raiseValueErr("slice step cannot be zero")
		}
	}
	conv := func(v Value, dflt int) (int, error) {
		if v == nil {
			return dflt, nil
		}
		switch s := v.(type) {
		case *pyIntT:
			n, cerr := clampToInt(s.v)
			if cerr != nil {
				return 0, cerr
			}
			if n < 0 {
				n += length
				if n < 0 {
					if step > 0 {
						n = -1
					} else {
						n = length - 1
					}
				}
			} else if n > length {
				if step > 0 {
					n = length
				} else {
					n = length - 1
				}
			}
			return n, nil
		case *pyBoolT:
			n := int(b2i2(s))
			if n < 0 {
				n += length
			}
			return n, nil
		case *pyNoneT:
			return dflt, nil
		}
		return 0, raiseTypeErr("slice indices must be integers or None or have an __index__ method")
	}
	if step > 0 {
		start, err = conv(sl.start, 0)
		if err != nil {
			return 0, 0, 0, err
		}
		stop, err = conv(sl.stop, length)
		if err != nil {
			return 0, 0, 0, err
		}
	} else {
		start, err = conv(sl.start, length-1)
		if err != nil {
			return 0, 0, 0, err
		}
		stop, err = conv(sl.stop, -1)
		if err != nil {
			return 0, 0, 0, err
		}
	}
	return start, stop, step, nil
}

func sliceItems(start, stop, step int) []int {
	var out []int
	if step > 0 {
		for i := start; i < stop; i += step {
			out = append(out, i)
		}
	} else {
		for i := start; i > stop; i += step {
			out = append(out, i)
		}
	}
	return out
}

func listSlice(l *pyListT, sl *pySliceT) (Value, error) {
	start, stop, step, err := sliceIndices(sl, len(l.items))
	if err != nil {
		return nil, err
	}
	idxs := sliceItems(start, stop, step)
	out := make([]Value, len(idxs))
	for i, ix := range idxs {
		out[i] = l.items[ix]
	}
	return &pyListT{out}, nil
}

func tupleSlice(t *pyTupleT, sl *pySliceT) (Value, error) {
	start, stop, step, err := sliceIndices(sl, len(t.items))
	if err != nil {
		return nil, err
	}
	idxs := sliceItems(start, stop, step)
	out := make([]Value, len(idxs))
	for i, ix := range idxs {
		out[i] = t.items[ix]
	}
	return &pyTupleT{out}, nil
}

func strSlice(s *pyStrT, sl *pySliceT) (Value, error) {
	r := s.runesOf()
	start, stop, step, err := sliceIndices(sl, len(r))
	if err != nil {
		return nil, err
	}
	idxs := sliceItems(start, stop, step)
	out := make([]rune, len(idxs))
	for i, ix := range idxs {
		out[i] = r[ix]
	}
	return strVal(string(out)), nil
}

func bytesSlice(b *pyBytesT, sl *pySliceT) (Value, error) {
	start, stop, step, err := sliceIndices(sl, len(b.v))
	if err != nil {
		return nil, err
	}
	idxs := sliceItems(start, stop, step)
	out := make([]byte, len(idxs))
	for i, ix := range idxs {
		out[i] = b.v[ix]
	}
	return &pyBytesT{out}, nil
}

func rangeSlice(r *pyRangeT, sl *pySliceT) (Value, error) {
	n, _ := rangeLen(r)
	start, stop, step, err := sliceIndices(sl, int(n))
	if err != nil {
		return nil, err
	}
	idxs := sliceItems(start, stop, step)
	var out []Value
	for _, ix := range idxs {
		out = append(out, &pyIntT{new(big.Int).Add(r.start, new(big.Int).Mul(big.NewInt(int64(ix)), r.step))})
	}
	return &pyListT{out}, nil
}

// ---------------------------------------------------------------- setitem

func pySetItem(obj Value, key Value, val Value) error {
	switch t := obj.(type) {
	case *pyListT:
		i, err := indexArg(key, "list indices must be integers or slices, not %s")
		if err != nil {
			return err
		}
		if i < 0 {
			i += len(t.items)
		}
		if i < 0 || i >= len(t.items) {
			return raiseIndexErr("list")
		}
		t.items[i] = val
		return nil
	case *pyDictT:
		return t.set(key, val)
	case *pyObjectT:
		return raiseTypeErr("'%s' object does not support item assignment", typeName(obj))
	}
	return raiseTypeErr("'%s' object does not support item assignment", typeName(obj))
}

func pyDelItem(obj Value, key Value) error {
	switch t := obj.(type) {
	case *pyListT:
		i, err := indexArg(key, "list indices must be integers or slices, not %s")
		if err != nil {
			return err
		}
		if i < 0 {
			i += len(t.items)
		}
		if i < 0 || i >= len(t.items) {
			return raiseIndexErr("list")
		}
		t.items = append(t.items[:i], t.items[i+1:]...)
		return nil
	case *pyDictT:
		found, err := t.del(key)
		if err != nil {
			return err
		}
		if !found {
			return raiseKeyErr(key)
		}
		return nil
	}
	return raiseTypeErr("'%s' object does not support item deletion", typeName(obj))
}

// ---------------------------------------------------------------- calls

// evalCall evaluates a call expression.
func (in *interp) evalCall(f *frame, t *callExpr) (Value, error) {
	fn, err := in.evalExpr(f, t.fn)
	if err != nil {
		return nil, err
	}
	var args []Value
	for _, a := range t.args {
		if st, ok := a.(*starredExpr); ok {
			v, err := in.evalExpr(f, st.val)
			if err != nil {
				return nil, err
			}
			items, err := pyIterate(v)
			if err != nil {
				return nil, err
			}
			args = append(args, items...)
			continue
		}
		v, err := in.evalExpr(f, a)
		if err != nil {
			return nil, err
		}
		args = append(args, v)
	}
	var kwargs []Keyword
	for _, kw := range t.kwargs {
		v, err := in.evalExpr(f, kw.value)
		if err != nil {
			return nil, err
		}
		kwargs = append(kwargs, Keyword{Name: kw.name, Value: v})
	}
	if t.star != nil {
		v, err := in.evalExpr(f, t.star)
		if err != nil {
			return nil, err
		}
		items, err := pyIterate(v)
		if err != nil {
			return nil, err
		}
		args = append(args, items...)
	}
	if t.dstar != nil {
		v, err := in.evalExpr(f, t.dstar)
		if err != nil {
			return nil, err
		}
		if d, ok := v.(*pyDictT); ok {
			keys, vals := d.items()
			for i := range keys {
				if ks, ok := goStr(keys[i]); ok {
					kwargs = append(kwargs, Keyword{Name: ks, Value: vals[i]})
				} else {
					return nil, raiseTypeErr("keywords must be strings")
				}
			}
		} else {
			return nil, raiseTypeErr("argument after ** must be a mapping, not %s", typeName(v))
		}
	}
	return in.callValue(fn, args, kwargs)
}

// callType implements calling a type like int(), str(), list() etc.
func (in *interp) callType(t *pyTypeT, args []Value, kwargs []Keyword) (Value, error) {
	if f, ok := builtinCtors[t.name]; ok {
		return f(args, kwargs)
	}
	if _, isExc := excClasses[t.name]; isExc {
		return in.callExcClass(t, args, kwargs)
	}
	return nil, raiseTypeErr("cannot create '%s' instances", t.name)
}

// callExcClass creates an exception instance.
func (in *interp) callExcClass(t *pyTypeT, args []Value, kwargs []Keyword) (*pyExcT, error) {
	e := newExc(t.name, args...)
	// specialized exceptions carry structured attributes
	switch t.name {
	case "UnicodeDecodeError", "UnicodeEncodeError":
		if len(args) == 5 {
			e.encoding, _ = goStr(args[0])
			e.object = args[1]
			if i, ok := args[2].(*pyIntT); ok {
				e.start = int(i.v.Int64())
			}
			if i, ok := args[3].(*pyIntT); ok {
				e.end = int(i.v.Int64())
			}
			e.reason, _ = goStr(args[4])
		}
	case "SyntaxError", "IndentationError", "TabError":
		if len(args) >= 1 {
			e.msg, _ = goStr(args[0])
		}
	}
	return e, nil
}

// callClass instantiates a host-defined class.
func (in *interp) callClass(t *pyClassT, args []Value, kwargs []Keyword) (Value, error) {
	return nil, raiseTypeErr("cannot create '%s' instances", t.name)
}

// ---------------------------------------------------------------- iteration

// iterator is a lazy iteration state.
type iterator struct {
	next func() (Value, bool)
	end  func()
}

func (it *iterator) cleanup() {
	if it.end != nil {
		it.end()
		it.end = nil
	}
}

// iterOf returns a lazy iterator over v.
func iterOf(v Value, materialize bool) (*iterator, error) {
	switch t := v.(type) {
	case *pyListT:
		i := 0
		return &iterator{next: func() (Value, bool) {
			if i < len(t.items) {
				v := t.items[i]
				i++
				return v, true
			}
			return nil, false
		}}, nil
	case *pyTupleT:
		i := 0
		return &iterator{next: func() (Value, bool) {
			if i < len(t.items) {
				v := t.items[i]
				i++
				return v, true
			}
			return nil, false
		}}, nil
	case *pyStrT:
		r := t.runesOf()
		i := 0
		return &iterator{next: func() (Value, bool) {
			if i < len(r) {
				v := strVal(string(r[i]))
				i++
				return v, true
			}
			return nil, false
		}}, nil
	case *pyBytesT:
		i := 0
		return &iterator{next: func() (Value, bool) {
			if i < len(t.v) {
				v := intFromInt64(int64(t.v[i]))
				i++
				return v, true
			}
			return nil, false
		}}, nil
	case *pyDictT:
		keys, _ := t.items()
		i := 0
		return &iterator{next: func() (Value, bool) {
			if i < len(keys) {
				v := keys[i]
				i++
				return v, true
			}
			return nil, false
		}}, nil
	case *pySetT:
		keys := t.keys()
		i := 0
		return &iterator{next: func() (Value, bool) {
			if i < len(keys) {
				v := keys[i]
				i++
				return v, true
			}
			return nil, false
		}}, nil
	case *pyFrozenSetT:
		keys := t.keys()
		i := 0
		return &iterator{next: func() (Value, bool) {
			if i < len(keys) {
				v := keys[i]
				i++
				return v, true
			}
			return nil, false
		}}, nil
	case *pyRangeT:
		if t.step.Sign() == 0 {
			return nil, raiseValueErr("range() arg 3 must not be zero")
		}
		i := big.NewInt(0)
		return &iterator{next: func() (Value, bool) {
			cur := new(big.Int).Add(t.start, new(big.Int).Mul(i, t.step))
			if t.step.Sign() > 0 && cur.Cmp(t.stop) >= 0 {
				return nil, false
			}
			if t.step.Sign() < 0 && cur.Cmp(t.stop) <= 0 {
				return nil, false
			}
			i.Add(i, bigOne)
			return &pyIntT{cur}, true
		}}, nil
	case *pyGenT:
		done := false
		return &iterator{next: func() (Value, bool) {
			if done {
				return nil, false
			}
			v, err, d := t.next()
			if err != nil {
				// surface the error by stopping iteration; the error is
				// re-raised via the materialized path
				done = true
				return nil, false
			}
			if d {
				done = true
				return nil, false
			}
			return v, true
		}}, nil
	case *pyIterT:
		return &iterator{next: t.next}, nil
	case *pyViewT:
		switch t.kind {
		case "values":
			_, vals := t.d.items()
			i := 0
			return &iterator{next: func() (Value, bool) {
				if i < len(vals) {
					v := vals[i]
					i++
					return v, true
				}
				return nil, false
			}}, nil
		case "keys":
			keys, _ := t.d.items()
			i := 0
			return &iterator{next: func() (Value, bool) {
				if i < len(keys) {
					v := keys[i]
					i++
					return v, true
				}
				return nil, false
			}}, nil
		default:
			keys, vals := t.d.items()
			i := 0
			return &iterator{next: func() (Value, bool) {
				if i < len(keys) {
					v := &pyTupleT{[]Value{keys[i], vals[i]}}
					i++
					return v, true
				}
				return nil, false
			}}, nil
		}
	case *pyObjectT:
		if t.o.Iter != nil {
			items, err := t.o.Iter()
			if err != nil {
				return nil, err
			}
			i := 0
			return &iterator{next: func() (Value, bool) {
				if i < len(items) {
					v := items[i]
					i++
					return v, true
				}
				return nil, false
			}}, nil
		}
	case nil:
		return nil, raiseTypeErr("'NoneType' object is not iterable")
	}
	return nil, raiseTypeErr("'%s' object is not iterable", typeName(v))
}

// pyIterate materializes all items of an iterable.
func pyIterate(v Value) ([]Value, error) {
	switch t := v.(type) {
	case *pyListT:
		return t.items, nil
	case *pyTupleT:
		return t.items, nil
	case *pyDictT:
		keys, _ := t.items()
		return keys, nil
	case *pySetT:
		return t.keys(), nil
	case *pyFrozenSetT:
		return t.keys(), nil
	case *pyStrT:
		r := t.runesOf()
		out := make([]Value, len(r))
		for i, c := range r {
			out[i] = strVal(string(c))
		}
		return out, nil
	case *pyBytesT:
		out := make([]Value, len(t.v))
		for i, c := range t.v {
			out[i] = intFromInt64(int64(c))
		}
		return out, nil
	case *pyViewT:
		if t.kind == "keys" {
			keys, _ := t.d.items()
			return keys, nil
		}
		if t.kind == "values" {
			_, vals := t.d.items()
			return vals, nil
		}
		keys, vals := t.d.items()
		out := make([]Value, len(keys))
		for i := range keys {
			out[i] = &pyTupleT{[]Value{keys[i], vals[i]}}
		}
		return out, nil
	case *pyObjectT:
		if t.o.Iter != nil {
			return t.o.Iter()
		}
		return nil, raiseTypeErr("'%s' object is not iterable", typeName(v))
	}
	it, err := iterOf(v, true)
	if err != nil {
		return nil, err
	}
	defer it.cleanup()
	var out []Value
	for {
		item, ok := it.next()
		if !ok {
			break
		}
		out = append(out, item)
	}
	return out, nil
}

var _ = strings.Compare
