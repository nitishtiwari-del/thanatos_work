package glom

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------- iteration

func pyIterate(v Value) *pyIter {
	switch t := v.(type) {
	case *pyStr:
		n := t.length()
		i := 0
		return newIter(func() (Value, bool) {
			if i >= n {
				return nil, false
			}
			s := t.slice(i, i+1)
			i++
			return str(s), true
		})
	case *pyBytes:
		i := 0
		return newIter(func() (Value, bool) {
			if i >= len(t.b) {
				return nil, false
			}
			c := t.b[i]
			i++
			return Int(int64(c)), true
		})
	case *pyList:
		i := 0
		return newIter(func() (Value, bool) {
			if i >= len(t.items) {
				return nil, false
			}
			v := t.items[i]
			i++
			return v, true
		})
	case *pyTuple:
		return iterOf(t.items)
	case *pyDict:
		return iterOf(t.keys())
	case *pySet:
		return iterOf(t.elems())
	case *pyDictView:
		return iterOf(t.list())
	case *pyIter:
		return t
	case *pyScopeVars:
		var items []Value
		for _, e := range t.dict.items() {
			items = append(items, newTuple([]Value{e.key, e.val}))
		}
		return iterOf(items)
	case *pyScope:
		return iterOf(t.flatten().keys())
	}
	raiseExc(typeErr("'%s' object is not iterable", v.typ().Name))
	return nil
}

// isIterable is boltons.iterutils.is_iterable.
func isIterable(v Value) bool {
	switch v.(type) {
	case *pyStr, *pyBytes, *pyList, *pyTuple, *pyDict, *pySet, *pyDictView, *pyIter, *pyScopeVars, *pyScope:
		return true
	}
	return false
}

func drain(it *pyIter) []Value {
	out := []Value{}
	for {
		v, ok := it.next()
		if !ok {
			return out
		}
		out = append(out, v)
	}
}

func iterableItems(v Value, _ string) []Value {
	return drain(pyIterate(v))
}

func sequenceAsSlice(v Value) []Value {
	switch t := v.(type) {
	case *pyList:
		return t.items
	case *pyTuple:
		return t.items
	}
	return nil
}

// ---------------------------------------------------------------- indexing

func asIndex(v Value, kind string) int {
	switch t := v.(type) {
	case *pyInt:
		if !t.v.IsInt64() {
			raiseExc(newExc(clsIndexError, "cannot fit 'int' into an index-sized integer"))
		}
		return int(t.v.Int64())
	case *pyBool:
		if t.b {
			return 1
		}
		return 0
	}
	raiseExc(typeErr("%s indices must be integers or slices, not %s", kind, v.typ().Name))
	return 0
}

func sliceIndices(s *pySlice, length int) (start, stop, step int) {
	step = 1
	if _, ok := s.step.(*pyNone); !ok {
		step = asIndex(s.step, "slice")
		if step == 0 {
			raiseExc(valueErr("slice step cannot be zero"))
		}
	}
	if step > 0 {
		start, stop = 0, length
	} else {
		start, stop = length-1, -length-1
	}
	if _, ok := s.start.(*pyNone); !ok {
		start = asIndex(s.start, "slice")
		if start < 0 {
			start += length
			if start < 0 {
				if step > 0 {
					start = 0
				} else {
					start = -1
				}
			}
		} else if start >= length {
			if step > 0 {
				start = length
			} else {
				start = length - 1
			}
		}
	}
	if _, ok := s.stop.(*pyNone); !ok {
		stop = asIndex(s.stop, "slice")
		if stop < 0 {
			stop += length
			if stop < 0 {
				if step > 0 {
					stop = 0
				} else {
					stop = -1
				}
			}
		} else if stop >= length {
			if step > 0 {
				stop = length
			} else {
				stop = length - 1
			}
		}
	}
	return
}

func sliceRange(s *pySlice, length int) []int {
	start, stop, step := sliceIndices(s, length)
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

func seqIndex(i int, length int, kind string) int {
	if i < 0 {
		i += length
	}
	if i < 0 || i >= length {
		if kind == "string" {
			raiseExc(newExc(clsIndexError, "string index out of range"))
		}
		raiseExc(newExc(clsIndexError, kind+" index out of range"))
	}
	return i
}

func pyGetItem(obj, key Value) Value {
	switch t := obj.(type) {
	case *pyDict:
		return t.getItem(key)
	case *pyList:
		if s, ok := key.(*pySlice); ok {
			idxs := sliceRange(s, len(t.items))
			out := make([]Value, 0, len(idxs))
			for _, i := range idxs {
				out = append(out, t.items[i])
			}
			return newList(out)
		}
		return t.items[seqIndex(asIndex(key, "list"), len(t.items), "list")]
	case *pyTuple:
		if s, ok := key.(*pySlice); ok {
			idxs := sliceRange(s, len(t.items))
			out := make([]Value, 0, len(idxs))
			for _, i := range idxs {
				out = append(out, t.items[i])
			}
			return newTuple(out)
		}
		return t.items[seqIndex(asIndex(key, "tuple"), len(t.items), "tuple")]
	case *pyStr:
		if s, ok := key.(*pySlice); ok {
			idxs := sliceRange(s, t.length())
			var b strings.Builder
			for _, i := range idxs {
				b.WriteString(t.slice(i, i+1))
			}
			return str(b.String())
		}
		if !isIntLike(key) {
			raiseExc(typeErr("string indices must be integers, not '%s'", key.typ().Name))
		}
		i := seqIndex(asIndex(key, "string"), t.length(), "string")
		return str(t.slice(i, i+1))
	case *pyBytes:
		if s, ok := key.(*pySlice); ok {
			idxs := sliceRange(s, len(t.b))
			out := make([]byte, 0, len(idxs))
			for _, i := range idxs {
				out = append(out, t.b[i])
			}
			return &pyBytes{out}
		}
		if !isIntLike(key) {
			raiseExc(typeErr("byte indices must be integers or slices, not %s", key.typ().Name))
		}
		i := asIndex(key, "byte")
		if i < 0 {
			i += len(t.b)
		}
		if i < 0 || i >= len(t.b) {
			raiseExc(newExc(clsIndexError, "index out of range"))
		}
		return Int(int64(t.b[i]))
	case *pyScope:
		return t.getItem(key)
	}
	raiseExc(typeErr("'%s' object is not subscriptable", obj.typ().Name))
	return nil
}

func isIntLike(v Value) bool {
	switch v.(type) {
	case *pyInt, *pyBool:
		return true
	}
	return false
}

func pySetItem(obj, key, val Value) {
	switch t := obj.(type) {
	case *pyDict:
		t.setItem(key, val)
		return
	case *pyList:
		i := asIndex(key, "list")
		orig := i
		if i < 0 {
			i += len(t.items)
		}
		if i < 0 || i >= len(t.items) {
			_ = orig
			raiseExc(newExc(clsIndexError, "list assignment index out of range"))
		}
		t.items[i] = val
		return
	case *pyObj:
		t.dict.setItem(key, val)
		return
	case *pyScope:
		t.setItem(key, val)
		return
	}
	raiseExc(typeErr("'%s' object does not support item assignment", obj.typ().Name))
}

func pyDelItem(obj, key Value) {
	switch t := obj.(type) {
	case *pyDict:
		if !t.delItem(key) {
			raiseExc(newKeyError(key))
		}
		return
	case *pyList:
		i := asIndex(key, "list")
		if i < 0 {
			i += len(t.items)
		}
		if i < 0 || i >= len(t.items) {
			raiseExc(newExc(clsIndexError, "list assignment index out of range"))
		}
		t.items = append(t.items[:i], t.items[i+1:]...)
		return
	case *pyScope:
		t.delItem(key)
		return
	}
	raiseExc(typeErr("'%s' object doesn't support item deletion", obj.typ().Name))
}

// ---------------------------------------------------------------- attributes

func attrError(obj Value, name string) *pyExc {
	if t, ok := obj.(*pyType); ok {
		return newExc(clsAttrError, "type object '"+t.Name+"' has no attribute '"+name+"'")
	}
	return newExc(clsAttrError, "'"+obj.typ().Name+"' object has no attribute '"+name+"'")
}

func pyGetAttr(obj Value, name string) Value {
	if v, ok := pyGetAttrOK(obj, name); ok {
		return v
	}
	raiseExc(attrError(obj, name))
	return nil
}

func pyGetAttrOK(obj Value, name string) (Value, bool) {
	if name == "__class__" {
		return obj.typ(), true
	}
	switch t := obj.(type) {
	case *pyType:
		switch name {
		case "__name__":
			return str(t.Name), true
		case "__qualname__":
			return str(t.Name), true
		case "__module__":
			return str(t.Module), true
		}
		if d := methodDescriptor(t, name); d != nil {
			return d, true
		}
		return nil, false
	case *pyObj:
		if name == "__dict__" {
			return t.dict, true
		}
		if v, ok := t.dict.getItemOK(str(name)); ok {
			return v, true
		}
		return nil, false
	case *pySentinel:
		if name == "__dict__" {
			return t.dict, true
		}
		if v, ok := t.dict.getItemOK(str(name)); ok {
			return v, true
		}
		return nil, false
	case *pyScopeVars:
		if name == "__dict__" {
			return t.dict, true
		}
		if v, ok := t.dict.getItemOK(str(name)); ok {
			return v, true
		}
		return nil, false
	case *pyScope:
		if t.attrs != nil {
			if v, ok := t.attrs.getItemOK(str(name)); ok {
				return v, true
			}
		}
		if name == "maps" {
			items := make([]Value, len(t.maps))
			for i, m := range t.maps {
				items[i] = m
			}
			return newList(items), true
		}
		return nil, false
	case *pyFunc:
		switch name {
		case "__name__", "__qualname__":
			return str(t.name), true
		case "__module__":
			return str(t.module), true
		}
		return nil, false
	case *pyExc:
		switch name {
		case "args":
			return newTuple(t.args), true
		case "path":
			if t.path != nil {
				return t.path, true
			}
		case "exc":
			if t.inner != nil {
				return t.inner, true
			}
		case "part_idx":
			if t.gkind == "access" {
				return Int(int64(t.partIdx)), true
			}
		case "msgs":
			if t.checkMsg != nil {
				return newList(t.checkMsg), true
			}
		}
	}
	// bound methods of builtin types
	if d := methodDescriptor(obj.typ(), name); d != nil {
		return &pyFunc{name: name, kind: kindBound, owner: d.owner, self: obj, fn: d.fn}, true
	}
	if v, ok := specAttr(obj, name); ok {
		return v, true
	}
	return nil, false
}

func pySetAttr(obj Value, name string, val Value) {
	switch t := obj.(type) {
	case *pyObj:
		if t.cls == clsObject {
			// a plain object() has no instance __dict__
			raiseExc(newExc(clsAttrError, "'object' object has no attribute '"+name+
				"' and no __dict__ for setting new attributes"))
		}
		t.dict.setItem(str(name), val)
		return
	case *pyScopeVars:
		t.dict.setItem(str(name), val)
		return
	case *pyExc:
		if name == "args" {
			if tup, ok := val.(*pyTuple); ok {
				t.args = tup.items
				return
			}
			raiseExc(typeErr("args must be a tuple"))
		}
	case *pyScope:
		// a ChainMap is a plain Python object: it takes attributes, which
		// are invisible to item access
		if t.attrs == nil {
			t.attrs = newDict()
		}
		t.attrs.setItem(str(name), val)
		return
	}
	raiseExc(typeErr("'%s' object has no attribute '%s'", obj.typ().Name, name))
}

func pyDelAttr(obj Value, name string) {
	switch t := obj.(type) {
	case *pyObj:
		if t.cls == clsObject || !t.dict.delItem(str(name)) {
			raiseExc(attrError(obj, name))
		}
		return
	case *pyScopeVars:
		if !t.dict.delItem(str(name)) {
			raiseExc(attrError(obj, name))
		}
		return
	}
	raiseExc(attrError(obj, name))
}

// hasDict reports whether the value has an instance __dict__ with keys().
func hasDict(v Value) bool {
	switch t := v.(type) {
	case *pyObj:
		// a plain object() has no instance __dict__
		return t.cls != clsObject
	case *pySentinel, *pyScopeVars, *pyType:
		return true
	}
	return false
}

func instanceDict(v Value) *pyDict {
	switch t := v.(type) {
	case *pyObj:
		return t.dict
	case *pySentinel:
		return t.dict
	case *pyScopeVars:
		return t.dict
	case *pyType:
		d := newDict()
		d.setItem(str("__name__"), str(t.Name))
		d.setItem(str("__module__"), str(t.Module))
		return d
	}
	return newDict()
}

// ---------------------------------------------------------------- arithmetic

func unsupportedBinOp(op string, a, b Value) {
	raiseExc(typeErr("unsupported operand type(s) for %s: '%s' and '%s'", op, a.typ().Name, b.typ().Name))
}

func bothNumbers(a, b Value) bool { return isNumber(a) && isNumber(b) }

func toFloat(v Value) float64 {
	switch t := v.(type) {
	case *pyFloat:
		return t.v
	case *pyInt:
		f, _ := new(big.Float).SetInt(t.v).Float64()
		return f
	case *pyBool:
		if t.b {
			return 1
		}
		return 0
	}
	raiseExc(typeErr("must be real number, not %s", v.typ().Name))
	return 0
}

func anyFloat(a, b Value) bool {
	_, af := a.(*pyFloat)
	_, bf := b.(*pyFloat)
	return af || bf
}

func pyAdd(a, b Value) Value {
	if bothNumbers(a, b) {
		if anyFloat(a, b) {
			return Float(toFloat(a) + toFloat(b))
		}
		x, _ := asBig(a)
		y, _ := asBig(b)
		return intFromBig(new(big.Int).Add(x, y))
	}
	switch x := a.(type) {
	case *pyStr:
		if y, ok := b.(*pyStr); ok {
			return str(x.s + y.s)
		}
		raiseExc(typeErr("can only concatenate str (not \"%s\") to str", b.typ().Name))
	case *pyBytes:
		if y, ok := b.(*pyBytes); ok {
			return &pyBytes{append(append([]byte{}, x.b...), y.b...)}
		}
		raiseExc(typeErr("can't concat %s to bytes", b.typ().Name))
	case *pyList:
		if y, ok := b.(*pyList); ok {
			return newList(append(append([]Value{}, x.items...), y.items...))
		}
		raiseExc(typeErr("can only concatenate list (not \"%s\") to list", b.typ().Name))
	case *pyTuple:
		if y, ok := b.(*pyTuple); ok {
			return newTuple(append(append([]Value{}, x.items...), y.items...))
		}
		raiseExc(typeErr("can only concatenate tuple (not \"%s\") to tuple", b.typ().Name))
	}
	unsupportedBinOp("+", a, b)
	return nil
}

func pySub(a, b Value) Value {
	if bothNumbers(a, b) {
		if anyFloat(a, b) {
			return Float(toFloat(a) - toFloat(b))
		}
		x, _ := asBig(a)
		y, _ := asBig(b)
		return intFromBig(new(big.Int).Sub(x, y))
	}
	if x, ok := a.(*pySet); ok {
		if y, ok := b.(*pySet); ok {
			out := newSet(x.frozen)
			for _, e := range x.elems() {
				if !y.contains(e) {
					out.add(e)
				}
			}
			return out
		}
	}
	unsupportedBinOp("-", a, b)
	return nil
}

func repeatSeq(v Value, n int) Value {
	if n < 0 {
		n = 0
	}
	switch t := v.(type) {
	case *pyStr:
		return str(strings.Repeat(t.s, n))
	case *pyBytes:
		out := []byte{}
		for i := 0; i < n; i++ {
			out = append(out, t.b...)
		}
		return &pyBytes{out}
	case *pyList:
		out := []Value{}
		for i := 0; i < n; i++ {
			out = append(out, t.items...)
		}
		return newList(out)
	case *pyTuple:
		out := []Value{}
		for i := 0; i < n; i++ {
			out = append(out, t.items...)
		}
		return newTuple(out)
	}
	return nil
}

func isSequence(v Value) bool {
	switch v.(type) {
	case *pyStr, *pyBytes, *pyList, *pyTuple:
		return true
	}
	return false
}

func pyMul(a, b Value) Value {
	if bothNumbers(a, b) {
		if anyFloat(a, b) {
			return Float(toFloat(a) * toFloat(b))
		}
		x, _ := asBig(a)
		y, _ := asBig(b)
		return intFromBig(new(big.Int).Mul(x, y))
	}
	if isSequence(a) {
		if isIntLike(b) {
			return repeatSeq(a, asIndex(b, "sequence"))
		}
		raiseExc(typeErr("can't multiply sequence by non-int of type '%s'", b.typ().Name))
	}
	if isSequence(b) {
		if isIntLike(a) {
			return repeatSeq(b, asIndex(a, "sequence"))
		}
		raiseExc(typeErr("can't multiply sequence by non-int of type '%s'", a.typ().Name))
	}
	unsupportedBinOp("*", a, b)
	return nil
}

func pyTrueDiv(a, b Value) Value {
	if bothNumbers(a, b) {
		if anyFloat(a, b) {
			y := toFloat(b)
			if y == 0 {
				raiseExc(newExc(clsZeroDiv, "float division by zero"))
			}
			return Float(toFloat(a) / y)
		}
		x, _ := asBig(a)
		y, _ := asBig(b)
		if y.Sign() == 0 {
			raiseExc(newExc(clsZeroDiv, "division by zero"))
		}
		q := new(big.Rat).SetFrac(x, y)
		f, _ := q.Float64()
		return Float(f)
	}
	unsupportedBinOp("/", a, b)
	return nil
}

func pyFloorDiv(a, b Value) Value {
	if bothNumbers(a, b) {
		if anyFloat(a, b) {
			y := toFloat(b)
			if y == 0 {
				raiseExc(newExc(clsZeroDiv, "float floor division by zero"))
			}
			return Float(math.Floor(toFloat(a) / y))
		}
		x, _ := asBig(a)
		y, _ := asBig(b)
		if y.Sign() == 0 {
			raiseExc(newExc(clsZeroDiv, "integer division or modulo by zero"))
		}
		q := new(big.Int).Quo(new(big.Int).Sub(x, pyFloorMod(x, y)), y)
		return intFromBig(q)
	}
	unsupportedBinOp("//", a, b)
	return nil
}

func pyFloorMod(x, y *big.Int) *big.Int {
	m := new(big.Int).Mod(x, y) // 0 <= m < |y|
	if m.Sign() != 0 && y.Sign() < 0 {
		m.Add(m, y)
	}
	return m
}

func pyMod(a, b Value) Value {
	if s, ok := a.(*pyStr); ok {
		return str(strFormat(s.s, b))
	}
	if bothNumbers(a, b) {
		if anyFloat(a, b) {
			y := toFloat(b)
			if y == 0 {
				raiseExc(newExc(clsZeroDiv, "float modulo"))
			}
			m := math.Mod(toFloat(a), y)
			if m != 0 && (m < 0) != (y < 0) {
				m += y
			}
			return Float(m)
		}
		x, _ := asBig(a)
		y, _ := asBig(b)
		if y.Sign() == 0 {
			raiseExc(newExc(clsZeroDiv, "integer modulo by zero"))
		}
		return intFromBig(pyFloorMod(x, y))
	}
	unsupportedBinOp("%", a, b)
	return nil
}

func pyPow(a, b Value) Value {
	if bothNumbers(a, b) {
		if !anyFloat(a, b) {
			x, _ := asBig(a)
			y, _ := asBig(b)
			if y.Sign() >= 0 {
				if !y.IsInt64() {
					raiseExc(newExc(clsOverflowError, "exponent too large"))
				}
				return intFromBig(new(big.Int).Exp(x, y, nil))
			}
			if x.Sign() == 0 {
				raiseExc(newExc(clsZeroDiv, "0.0 cannot be raised to a negative power"))
			}
			return Float(math.Pow(toFloat(a), toFloat(b)))
		}
		base, exp := toFloat(a), toFloat(b)
		if base == 0 && exp < 0 {
			raiseExc(newExc(clsZeroDiv, "0.0 cannot be raised to a negative power"))
		}
		return Float(math.Pow(base, exp))
	}
	unsupportedBinOp("**", a, b)
	return nil
}

func bitOp(op string, a, b Value) Value {
	ab, aok := asBig(a)
	bb, bok := asBig(b)
	if aok && bok {
		_, aIsBool := a.(*pyBool)
		_, bIsBool := b.(*pyBool)
		res := new(big.Int)
		switch op {
		case "&":
			res.And(ab, bb)
		case "|":
			res.Or(ab, bb)
		case "^":
			res.Xor(ab, bb)
		}
		if aIsBool && bIsBool {
			return Bool(res.Sign() != 0)
		}
		return intFromBig(res)
	}
	if x, ok := a.(*pySet); ok {
		if y, ok := b.(*pySet); ok {
			out := newSet(x.frozen)
			switch op {
			case "&":
				for _, e := range x.elems() {
					if y.contains(e) {
						out.add(e)
					}
				}
			case "|":
				for _, e := range x.elems() {
					out.add(e)
				}
				for _, e := range y.elems() {
					out.add(e)
				}
			case "^":
				for _, e := range x.elems() {
					if !y.contains(e) {
						out.add(e)
					}
				}
				for _, e := range y.elems() {
					if !x.contains(e) {
						out.add(e)
					}
				}
			}
			return out
		}
	}
	if op == "|" {
		if x, ok := a.(*pyDict); ok {
			if y, ok := b.(*pyDict); ok {
				out := x.copy()
				out.update(y)
				return out
			}
		}
	}
	unsupportedBinOp(op, a, b)
	return nil
}

func pyInvert(a Value) Value {
	if x, ok := asBig(a); ok {
		return intFromBig(new(big.Int).Not(x))
	}
	raiseExc(typeErr("bad operand type for unary ~: '%s'", a.typ().Name))
	return nil
}

func pyNeg(a Value) Value {
	switch t := a.(type) {
	case *pyFloat:
		return Float(-t.v)
	}
	if x, ok := asBig(a); ok {
		return intFromBig(new(big.Int).Neg(x))
	}
	raiseExc(typeErr("bad operand type for unary -: '%s'", a.typ().Name))
	return nil
}

func pyContains(container, item Value) bool {
	switch t := container.(type) {
	case *pyStr:
		s, ok := item.(*pyStr)
		if !ok {
			raiseExc(typeErr("'in <string>' requires string as left operand, not %s", item.typ().Name))
		}
		return strings.Contains(t.s, s.s)
	case *pyBytes:
		if s, ok := item.(*pyBytes); ok {
			return strings.Contains(string(t.b), string(s.b))
		}
		if isIntLike(item) {
			return bytesContains(t.b, byte(asIndex(item, "byte")))
		}
		raiseExc(typeErr("a bytes-like object is required, not '%s'", item.typ().Name))
	case *pyList:
		for _, v := range t.items {
			if eqOrIdentical(v, item) {
				return true
			}
		}
		return false
	case *pyTuple:
		for _, v := range t.items {
			if eqOrIdentical(v, item) {
				return true
			}
		}
		return false
	case *pyDict:
		return t.contains(item)
	case *pySet:
		return t.contains(item)
	case *pyDictView:
		for _, v := range t.list() {
			if eqOrIdentical(v, item) {
				return true
			}
		}
		return false
	case *pyIter:
		for {
			v, ok := t.next()
			if !ok {
				return false
			}
			if eqOrIdentical(v, item) {
				return true
			}
		}
	}
	raiseExc(typeErr("argument of type '%s' is not iterable", container.typ().Name))
	return false
}

// ---------------------------------------------------------------- % formatting

func strFormat(format string, arg Value) string {
	var args []Value
	var mapping *pyDict
	switch t := arg.(type) {
	case *pyTuple:
		args = t.items
	case *pyDict:
		mapping = t
		args = []Value{arg}
	default:
		args = []Value{arg}
	}
	var b strings.Builder
	ai := 0
	nextArg := func() Value {
		if ai >= len(args) {
			raiseExc(typeErr("not enough arguments for format string"))
		}
		v := args[ai]
		ai++
		return v
	}
	i := 0
	for i < len(format) {
		c := format[i]
		if c != '%' {
			b.WriteByte(c)
			i++
			continue
		}
		i++
		if i >= len(format) {
			raiseExc(valueErr("incomplete format"))
		}
		if format[i] == '%' {
			b.WriteByte('%')
			i++
			continue
		}
		if format[i] == '(' && mapping != nil {
			j := strings.IndexByte(format[i:], ')')
			if j < 0 {
				raiseExc(valueErr("incomplete format key"))
			}
			key := format[i+1 : i+j]
			i += j + 1
			v := mapping.getItem(str(key))
			args = []Value{v}
			ai = 0
		}
		// flags, width and precision
		start := i
		for i < len(format) && strings.ContainsRune("-+ #0123456789.*", rune(format[i])) {
			i++
		}
		spec := format[start:i]
		if i >= len(format) {
			raiseExc(valueErr("incomplete format"))
		}
		conv := format[i]
		i++
		v := nextArg()
		switch conv {
		case 's':
			b.WriteString(padStr(pyStrOf(v), spec))
		case 'r':
			b.WriteString(padStr(pyRepr(v), spec))
		case 'a':
			b.WriteString(padStr(pyRepr(v), spec))
		case 'd', 'i', 'u':
			if !isNumber(v) {
				raiseExc(typeErr("%%%c format: a real number is required, not %s", conv, v.typ().Name))
			}
			if f, ok := v.(*pyFloat); ok {
				b.WriteString(padStr(intRepr(big.NewInt(int64(math.Trunc(f.v)))), spec))
			} else {
				bi, _ := asBig(v)
				b.WriteString(padStr(intRepr(bi), spec))
			}
		case 'f', 'F', 'e', 'E', 'g', 'G':
			if !isNumber(v) {
				raiseExc(typeErr("must be real number, not %s", v.typ().Name))
			}
			prec := 6
			if k := strings.IndexByte(spec, '.'); k >= 0 {
				prec = 0
				for _, d := range spec[k+1:] {
					if d >= '0' && d <= '9' {
						prec = prec*10 + int(d-'0')
					}
				}
			}
			b.WriteString(padStr(formatFloatConv(toFloat(v), conv, prec), spec))
		case 'x', 'X', 'o':
			bi, ok := asBig(v)
			if !ok {
				raiseExc(typeErr("%%%c format: an integer is required, not %s", conv, v.typ().Name))
			}
			var s string
			switch conv {
			case 'x':
				s = bi.Text(16)
			case 'X':
				s = strings.ToUpper(bi.Text(16))
			default:
				s = bi.Text(8)
			}
			b.WriteString(padStr(s, spec))
		default:
			raiseExc(valueErr("unsupported format character '%c' (0x%x) at index %d", conv, conv, i-1))
		}
	}
	if mapping == nil && ai < len(args) {
		raiseExc(typeErr("not all arguments converted during string formatting"))
	}
	return b.String()
}

func formatFloatConv(f float64, conv byte, prec int) string {
	switch conv {
	case 'F':
		conv = 'f'
	case 'G':
		conv = 'G'
	}
	return strconv.FormatFloat(f, conv, prec, 64)
}

func padStr(s, spec string) string {
	left := false
	zero := false
	width := 0
	k := 0
	for k < len(spec) {
		switch spec[k] {
		case '-':
			left = true
		case '0':
			if width == 0 {
				zero = true
			} else {
				width = width * 10
			}
		case '+', ' ', '#':
		case '.':
			k = len(spec)
			continue
		default:
			if spec[k] >= '1' && spec[k] <= '9' {
				width = width*10 + int(spec[k]-'0')
			}
		}
		k++
	}
	for len(s) < width {
		if left {
			s = s + " "
		} else if zero {
			s = "0" + s
		} else {
			s = " " + s
		}
	}
	return s
}
