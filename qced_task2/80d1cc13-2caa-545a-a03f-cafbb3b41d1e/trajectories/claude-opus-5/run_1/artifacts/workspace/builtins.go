package glom

import (
	"fmt"
	"math"
	"math/big"
	"strings"
	"unicode"
)

const (
	kindBuiltin = iota
	kindMethodDescr
	kindBound
	kindNative
)

// pyFunc is a builtin function, a method descriptor or a bound method.
type pyFunc struct {
	name   string
	kind   int
	module string
	owner  *pyType
	self   Value
	fn     func(self Value, args []Value, kw []KW) Value
	// native is glom's internal _glom, kept in the scope.
	native func(target, spec Value, scope *pyScope) Value
	// builtinName is set for objects reachable by name in builtins.
	builtinName string
}

func (f *pyFunc) typ() *pyType {
	switch f.kind {
	case kindMethodDescr:
		return clsMethodDescr
	case kindNative:
		return clsFunction
	}
	return clsBuiltinFunc
}

func (f *pyFunc) reprStr() string {
	switch f.kind {
	case kindMethodDescr:
		return fmt.Sprintf("<method '%s' of '%s' objects>", f.name, f.owner.Name)
	case kindBound:
		return fmt.Sprintf("<built-in method %s of %s object at %#x>", f.name, f.owner.Name, objID(f.self))
	case kindNative:
		return fmt.Sprintf("<function %s at %#x>", f.name, objID(f))
	}
	return "<built-in function " + f.name + ">"
}

func (f *pyFunc) call(args []Value, kw []KW) Value {
	if f.kind == kindBound {
		return f.fn(f.self, args, kw)
	}
	if f.kind == kindMethodDescr {
		if len(args) == 0 {
			raiseExc(typeErr("descriptor '%s' of '%s' object needs an argument", f.name, f.owner.Name))
		}
		self := args[0]
		if !isInstance(self, f.owner) {
			raiseExc(typeErr("descriptor '%s' for '%s' objects doesn't apply to a '%s' object",
				f.name, f.owner.Name, self.typ().Name))
		}
		return f.fn(self, args[1:], kw)
	}
	return f.fn(nil, args, kw)
}

// pyCall calls any callable value.
func pyCall(fn Value, args []Value, kw []KW) Value {
	switch t := fn.(type) {
	case *pyFunc:
		return t.call(args, kw)
	case *pyType:
		if t.call == nil {
			raiseExc(typeErr("cannot create '%s' instances", t.Name))
		}
		return t.call(args, kw)
	}
	if c, ok := fn.(interface {
		callSpec(args []Value, kw []KW) Value
	}); ok {
		return c.callSpec(args, kw)
	}
	raiseExc(typeErr("'%s' object is not callable", fn.typ().Name))
	return nil
}

func pyCallable(v Value) bool {
	switch v.(type) {
	case *pyFunc:
		return true
	case *pyType:
		// every class is callable, even when calling it raises
		return true
	}
	if _, ok := v.(interface {
		callSpec(args []Value, kw []KW) Value
	}); ok {
		return true
	}
	return false
}

// ---------------------------------------------------------------- arg checks

func noKwargs(name string, kw []KW) {
	if len(kw) > 0 {
		raiseExc(typeErr("%s() takes no keyword arguments", name))
	}
}

func exactlyOne(name string, args []Value, kw []KW) Value {
	noKwargs(name, kw)
	if len(args) != 1 {
		raiseExc(typeErr("%s() takes exactly one argument (%d given)", name, len(args)))
	}
	return args[0]
}

func atMost(name string, args []Value, max int) {
	if len(args) > max {
		plural := "s"
		if max == 1 {
			plural = ""
		}
		raiseExc(typeErr("%s expected at most %d argument%s, got %d", name, max, plural, len(args)))
	}
}

func atLeast(name string, args []Value, min int) {
	if len(args) < min {
		raiseExc(typeErr("%s expected at least %d argument, got %d", name, min, len(args)))
	}
}

func getKW(kw []KW, name string) (Value, bool) {
	for _, k := range kw {
		if k.Name == name {
			return k.Value, true
		}
	}
	return nil, false
}

func checkKWNames(fname string, kw []KW, allowed ...string) {
	for _, k := range kw {
		ok := false
		for _, a := range allowed {
			if a == k.Name {
				ok = true
				break
			}
		}
		if !ok {
			raiseExc(typeErr("'%s' is an invalid keyword argument for %s()", k.Name, fname))
		}
	}
}

// ---------------------------------------------------------------- functions

var builtinFuncs = map[string]*pyFunc{}

func regBuiltin(name string, fn func(self Value, args []Value, kw []KW) Value) *pyFunc {
	f := &pyFunc{name: name, kind: kindBuiltin, module: "builtins", fn: fn, builtinName: name}
	builtinFuncs[name] = f
	return f
}

func regOperator(name, pyName string, fn func(self Value, args []Value, kw []KW) Value) *pyFunc {
	f := &pyFunc{name: name, kind: kindBuiltin, module: "_operator", fn: fn}
	builtinFuncs["operator."+pyName] = f
	return f
}

func twoArgs(name string, args []Value, kw []KW) (Value, Value) {
	noKwargs(name, kw)
	if len(args) != 2 {
		raiseExc(typeErr("%s expected 2 arguments, got %d", name, len(args)))
	}
	return args[0], args[1]
}

var (
	fnLen = regBuiltin("len", func(_ Value, args []Value, kw []KW) Value {
		v := exactlyOne("len", args, kw)
		n, ok := pyLen(v)
		if !ok {
			raiseExc(typeErr("object of type '%s' has no len()", v.typ().Name))
		}
		return Int(int64(n))
	})
	fnAbs = regBuiltin("abs", func(_ Value, args []Value, kw []KW) Value {
		v := exactlyOne("abs", args, kw)
		switch t := v.(type) {
		case *pyFloat:
			return Float(math.Abs(t.v))
		}
		if b, ok := asBig(v); ok {
			return intFromBig(new(big.Int).Abs(b))
		}
		raiseExc(typeErr("bad operand type for abs(): '%s'", v.typ().Name))
		return nil
	})
	fnRepr = regBuiltin("repr", func(_ Value, args []Value, kw []KW) Value {
		return str(pyRepr(exactlyOne("repr", args, kw)))
	})
	fnAll = regBuiltin("all", func(_ Value, args []Value, kw []KW) Value {
		v := exactlyOne("all", args, kw)
		for _, it := range iterableItems(v, "all") {
			if !pyTruth(it) {
				return Bool(false)
			}
		}
		return Bool(true)
	})
	fnAny = regBuiltin("any", func(_ Value, args []Value, kw []KW) Value {
		v := exactlyOne("any", args, kw)
		for _, it := range iterableItems(v, "any") {
			if pyTruth(it) {
				return Bool(true)
			}
		}
		return Bool(false)
	})
	fnSorted = regBuiltin("sorted", func(_ Value, args []Value, kw []KW) Value {
		if len(args) != 1 {
			raiseExc(typeErr("sorted expected 1 argument, got %d", len(args)))
		}
		checkKWNames("sorted", kw, "key", "reverse")
		items := iterableItems(args[0], "sorted")
		key, hasKey := getKW(kw, "key")
		if hasKey {
			if _, isNone := key.(*pyNone); isNone {
				hasKey = false
			}
		}
		if hasKey {
			keys := make([]Value, len(items))
			for i, it := range items {
				keys[i] = pyCall(key, []Value{it}, nil)
			}
			idx := make([]Value, len(items))
			for i := range items {
				idx[i] = newTuple([]Value{keys[i], Int(int64(i))})
			}
			// sort by key only, keeping the original order for ties
			sortedIdx := pySortBy(idx, func(v Value) Value { return v.(*pyTuple).items[0] })
			out := make([]Value, len(items))
			for i, v := range sortedIdx {
				pos := v.(*pyTuple).items[1].(*pyInt).v.Int64()
				out[i] = items[pos]
			}
			items = out
		} else {
			items = pySort(items)
		}
		if rev, ok := getKW(kw, "reverse"); ok && pyTruth(rev) {
			for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
				items[i], items[j] = items[j], items[i]
			}
		}
		return newList(items)
	})
	fnSum = regBuiltin("sum", func(_ Value, args []Value, kw []KW) Value {
		atLeast("sum", args, 1)
		atMost("sum", args, 2)
		checkKWNames("sum", kw, "start")
		var acc Value = Int(0)
		if len(args) == 2 {
			acc = args[1]
		} else if s, ok := getKW(kw, "start"); ok {
			acc = s
		}
		for _, it := range iterableItems(args[0], "sum") {
			acc = pyAdd(acc, it)
		}
		return acc
	})
	fnMax = regBuiltin("max", func(_ Value, args []Value, kw []KW) Value {
		return minmax("max", args, kw, true)
	})
	fnMin = regBuiltin("min", func(_ Value, args []Value, kw []KW) Value {
		return minmax("min", args, kw, false)
	})
	fnRound = regBuiltin("round", func(_ Value, args []Value, kw []KW) Value {
		if len(args) == 0 {
			raiseExc(typeErr("round() missing required argument 'number' (pos 1)"))
		}
		atMost("round", args, 2)
		var nd Value
		if len(args) == 2 {
			nd = args[1]
		} else if v, ok := getKW(kw, "ndigits"); ok {
			nd = v
		}
		return pyRound(args[0], nd)
	})
	fnGetattr = regBuiltin("getattr", func(_ Value, args []Value, kw []KW) Value {
		noKwargs("getattr", kw)
		if len(args) < 2 || len(args) > 3 {
			raiseExc(typeErr("getattr expected at least 2 arguments, got %d", len(args)))
		}
		name, ok := args[1].(*pyStr)
		if !ok {
			raiseExc(typeErr("attribute name must be string, not '%s'", args[1].typ().Name))
		}
		if v, found := pyGetAttrOK(args[0], name.s); found {
			return v
		}
		if len(args) == 3 {
			return args[2]
		}
		raiseExc(attrError(args[0], name.s))
		return nil
	})
	fnSetattr = regBuiltin("setattr", func(_ Value, args []Value, kw []KW) Value {
		noKwargs("setattr", kw)
		if len(args) != 3 {
			raiseExc(typeErr("setattr expected 3 arguments, got %d", len(args)))
		}
		name, ok := args[1].(*pyStr)
		if !ok {
			raiseExc(typeErr("attribute name must be string, not '%s'", args[1].typ().Name))
		}
		pySetAttr(args[0], name.s, args[2])
		return None()
	})
	fnDelattr = regBuiltin("delattr", func(_ Value, args []Value, kw []KW) Value {
		a, b := twoArgs("delattr", args, kw)
		name, ok := b.(*pyStr)
		if !ok {
			raiseExc(typeErr("attribute name must be string, not '%s'", b.typ().Name))
		}
		pyDelAttr(a, name.s)
		return None()
	})
	fnIter = regBuiltin("iter", func(_ Value, args []Value, kw []KW) Value {
		return pyIterate(exactlyOne("iter", args, kw))
	})
	fnOpAdd = regOperator("add", "add", func(_ Value, args []Value, kw []KW) Value {
		a, b := twoArgs("add", args, kw)
		return pyAdd(a, b)
	})
	fnOpIAdd = regOperator("iadd", "iadd", func(_ Value, args []Value, kw []KW) Value {
		a, b := twoArgs("iadd", args, kw)
		return pyIAdd(a, b)
	})
	fnOpMul = regOperator("mul", "mul", func(_ Value, args []Value, kw []KW) Value {
		a, b := twoArgs("mul", args, kw)
		return pyMul(a, b)
	})
	fnOpOr = regOperator("or_", "or_", func(_ Value, args []Value, kw []KW) Value {
		a, b := twoArgs("or_", args, kw)
		return bitOp("|", a, b)
	})
	fnOpGetitem = regOperator("getitem", "getitem", func(_ Value, args []Value, kw []KW) Value {
		a, b := twoArgs("getitem", args, kw)
		return pyGetItem(a, b)
	})
	fnOpSetitem = regOperator("setitem", "setitem", func(_ Value, args []Value, kw []KW) Value {
		noKwargs("setitem", kw)
		if len(args) != 3 {
			raiseExc(typeErr("setitem expected 3 arguments, got %d", len(args)))
		}
		pySetItem(args[0], args[1], args[2])
		return None()
	})
	fnOpDelitem = regOperator("delitem", "delitem", func(_ Value, args []Value, kw []KW) Value {
		a, b := twoArgs("delitem", args, kw)
		pyDelItem(a, b)
		return None()
	})
	fnOpNot = regOperator("not_", "not_", func(_ Value, args []Value, kw []KW) Value {
		v := exactlyOne("not_", args, kw)
		return Bool(!pyTruth(v))
	})
	fnOpNeg = regOperator("neg", "neg", func(_ Value, args []Value, kw []KW) Value {
		return pyNeg(exactlyOne("neg", args, kw))
	})
)

func pyIAdd(a, b Value) Value {
	switch t := a.(type) {
	case *pyList:
		t.items = append(t.items, iterableItems(b, "extend")...)
		return t
	}
	var res Value
	e := catchPy(func() { res = pyAdd(a, b) })
	if e != nil {
		// in-place addition reports the augmented operator
		if ex, ok := e.(*pyExc); ok && ex.cls == clsTypeError &&
			strings.HasPrefix(excMessage(ex), "unsupported operand type(s) for +:") {
			raiseExc(typeErr("unsupported operand type(s) for +=: '%s' and '%s'",
				a.typ().Name, b.typ().Name))
		}
		raiseExc(e)
	}
	return res
}

func minmax(name string, args []Value, kw []KW, isMax bool) Value {
	checkKWNames(name, kw, "key", "default")
	var items []Value
	if len(args) == 0 {
		raiseExc(typeErr("%s expected at least 1 argument, got 0", name))
	}
	if len(args) == 1 {
		items = iterableItems(args[0], name)
	} else {
		items = args
	}
	key, hasKey := getKW(kw, "key")
	if hasKey {
		if _, isNone := key.(*pyNone); isNone {
			hasKey = false
		}
	}
	if len(items) == 0 {
		if d, ok := getKW(kw, "default"); ok {
			return d
		}
		raiseExc(valueErr("%s() iterable argument is empty", name))
	}
	best := items[0]
	bestKey := best
	if hasKey {
		bestKey = pyCall(key, []Value{best}, nil)
	}
	for _, it := range items[1:] {
		k := it
		if hasKey {
			k = pyCall(key, []Value{it}, nil)
		}
		if (isMax && pyGreater(k, bestKey)) || (!isMax && pyLess(k, bestKey)) {
			best, bestKey = it, k
		}
	}
	return best
}

func pySortBy(items []Value, keyOf func(Value) Value) []Value {
	return sortBy(items, keyOf)
}

func pyRound(v Value, ndigits Value) Value {
	nd := 0
	hasND := false
	if ndigits != nil {
		if _, isNone := ndigits.(*pyNone); !isNone {
			b, ok := asBig(ndigits)
			if !ok {
				raiseExc(typeErr("'%s' object cannot be interpreted as an integer", ndigits.typ().Name))
			}
			nd = int(b.Int64())
			hasND = true
		}
	}
	switch t := v.(type) {
	case *pyInt, *pyBool:
		b, _ := asBig(v)
		if !hasND || nd >= 0 {
			return intFromBig(b)
		}
		scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-nd)), nil)
		r := new(big.Rat).SetFrac(b, scale)
		rounded := ratRoundHalfEven(r)
		return intFromBig(new(big.Int).Mul(rounded, scale))
	case *pyFloat:
		if math.IsInf(t.v, 0) || math.IsNaN(t.v) {
			if !hasND {
				raiseExc(newExc(clsOverflowError, "cannot convert float infinity to integer"))
			}
			return Float(t.v)
		}
		r := new(big.Rat).SetFloat64(t.v)
		if !hasND {
			return intFromBig(ratRoundHalfEven(r))
		}
		scale := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(abs64(int64(nd)))), nil))
		var scaled *big.Rat
		if nd >= 0 {
			scaled = new(big.Rat).Mul(r, scale)
		} else {
			scaled = new(big.Rat).Quo(r, scale)
		}
		i := ratRoundHalfEven(scaled)
		res := new(big.Rat).SetInt(i)
		if nd >= 0 {
			res.Quo(res, scale)
		} else {
			res.Mul(res, scale)
		}
		f, _ := res.Float64()
		return Float(f)
	}
	raiseExc(typeErr("type %s doesn't define __round__ method", v.typ().Name))
	return nil
}

func abs64(i int64) int64 {
	if i < 0 {
		return -i
	}
	return i
}

func ratRoundHalfEven(r *big.Rat) *big.Int {
	num, den := r.Num(), r.Denom()
	q, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	if rem.Sign() == 0 {
		return q
	}
	twice := new(big.Int).Abs(new(big.Int).Mul(rem, big.NewInt(2)))
	cmp := twice.Cmp(new(big.Int).Abs(den))
	roundAway := false
	switch {
	case cmp > 0:
		roundAway = true
	case cmp == 0:
		// ties to even
		if q.Bit(0) == 1 {
			roundAway = true
		}
	}
	if roundAway {
		if num.Sign()*den.Sign() < 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return q
}

// ---------------------------------------------------------------- type calls

func init() {
	clsBool.call = func(args []Value, kw []KW) Value {
		noKwargs("bool", kw)
		atMost("bool", args, 1)
		if len(args) == 0 {
			return Bool(false)
		}
		return Bool(pyTruth(args[0]))
	}
	clsInt.call = func(args []Value, kw []KW) Value {
		atMost("int", args, 2)
		if len(args) == 0 {
			return Int(0)
		}
		if len(args) == 2 {
			base, ok := asBig(args[1])
			if !ok {
				raiseExc(typeErr("'%s' object cannot be interpreted as an integer", args[1].typ().Name))
			}
			s, ok := args[0].(*pyStr)
			if !ok {
				raiseExc(typeErr("int() can't convert non-string with explicit base"))
			}
			return parseInt(s.s, int(base.Int64()))
		}
		return toInt(args[0])
	}
	clsFloat.call = func(args []Value, kw []KW) Value {
		atMost("float", args, 1)
		if len(args) == 0 {
			return Float(0)
		}
		switch t := args[0].(type) {
		case *pyFloat:
			return t
		case *pyStr:
			return parseFloat(t.s)
		}
		if _, ok := asBig(args[0]); ok {
			return Float(toFloat(args[0]))
		}
		raiseExc(typeErr("float() argument must be a string or a real number, not '%s'", args[0].typ().Name))
		return nil
	}
	clsStr.call = func(args []Value, kw []KW) Value {
		atMost("str", args, 3)
		if len(args) == 0 {
			return str("")
		}
		if s, ok := args[0].(*pyStr); ok && len(args) == 1 {
			return s
		}
		return str(pyStrOf(args[0]))
	}
	clsBytes.call = func(args []Value, kw []KW) Value {
		atMost("bytes", args, 3)
		if len(args) == 0 {
			return &pyBytes{}
		}
		switch t := args[0].(type) {
		case *pyBytes:
			return t
		case *pyInt:
			return &pyBytes{make([]byte, int(t.v.Int64()))}
		case *pyStr:
			raiseExc(typeErr("string argument without an encoding"))
		}
		out := []byte{}
		for _, it := range iterableItems(args[0], "bytes") {
			b, ok := asBig(it)
			if !ok {
				raiseExc(typeErr("'%s' object cannot be interpreted as an integer", it.typ().Name))
			}
			if b.Sign() < 0 || b.Int64() > 255 {
				raiseExc(valueErr("bytes must be in range(0, 256)"))
			}
			out = append(out, byte(b.Int64()))
		}
		return &pyBytes{out}
	}
	clsList.call = func(args []Value, kw []KW) Value {
		noKwargs("list", kw)
		atMost("list", args, 1)
		if len(args) == 0 {
			return newList(nil)
		}
		return newList(iterableItems(args[0], "list"))
	}
	clsTuple.call = func(args []Value, kw []KW) Value {
		noKwargs("tuple", kw)
		atMost("tuple", args, 1)
		if len(args) == 0 {
			return emptyTuple
		}
		if t, ok := args[0].(*pyTuple); ok {
			return t
		}
		return newTuple(iterableItems(args[0], "tuple"))
	}
	clsDict.call = func(args []Value, kw []KW) Value {
		atMost("dict", args, 1)
		d := newDict()
		if len(args) == 1 {
			d.update(args[0])
		}
		for _, k := range kw {
			d.setItem(str(k.Name), k.Value)
		}
		return d
	}
	clsSet.call = func(args []Value, kw []KW) Value {
		noKwargs("set", kw)
		atMost("set", args, 1)
		if len(args) == 0 {
			return newSet(false)
		}
		return setFromValue(args[0], false)
	}
	clsFrozen.call = func(args []Value, kw []KW) Value {
		noKwargs("frozenset", kw)
		atMost("frozenset", args, 1)
		if len(args) == 0 {
			return newSet(true)
		}
		if s, ok := args[0].(*pySet); ok && s.frozen {
			return s
		}
		return setFromValue(args[0], true)
	}
	clsObject.call = func(args []Value, kw []KW) Value {
		if len(args) > 0 || len(kw) > 0 {
			raiseExc(typeErr("object() takes no arguments"))
		}
		return &pyObj{cls: clsObject, dict: newDict()}
	}
	clsSlice.call = func(args []Value, kw []KW) Value {
		noKwargs("slice", kw)
		switch len(args) {
		case 1:
			return Slice(None(), args[0], None())
		case 2:
			return Slice(args[0], args[1], None())
		case 3:
			return Slice(args[0], args[1], args[2])
		}
		raiseExc(typeErr("slice expected at least 1 argument, got %d", len(args)))
		return nil
	}
	clsOrderedDict.call = func(args []Value, kw []KW) Value {
		atMost("OrderedDict", args, 1)
		d := newDict()
		d.cls = clsOrderedDict
		if len(args) == 1 {
			d.update(args[0])
		}
		for _, k := range kw {
			d.setItem(str(k.Name), k.Value)
		}
		return d
	}
	// exception classes are callable
	for _, c := range []*pyType{clsBaseException, clsException, clsArithmetic, clsZeroDiv,
		clsLookup, clsKeyError, clsIndexError, clsAttrError, clsTypeError, clsValueError,
		clsStopIteration, clsRuntimeError, clsOverflowError, clsReError} {
		cls := c
		cls.call = func(args []Value, kw []KW) Value {
			return newExcArgs(cls, args...)
		}
	}
}

func toInt(v Value) Value {
	switch t := v.(type) {
	case *pyInt:
		return t
	case *pyBool:
		if t.b {
			return Int(1)
		}
		return Int(0)
	case *pyFloat:
		if math.IsNaN(t.v) {
			raiseExc(valueErr("cannot convert float NaN to integer"))
		}
		if math.IsInf(t.v, 0) {
			raiseExc(newExc(clsOverflowError, "cannot convert float infinity to integer"))
		}
		bi, _ := big.NewFloat(math.Trunc(t.v)).Int(nil)
		return intFromBig(bi)
	case *pyStr:
		return parseInt(t.s, 10)
	case *pyBytes:
		return parseInt(string(t.b), 10)
	}
	raiseExc(typeErr("int() argument must be a string, a bytes-like object or a real number, not '%s'", v.typ().Name))
	return nil
}

func parseInt(s string, base int) Value {
	orig := s
	t := strings.TrimSpace(s)
	t = strings.ReplaceAll(t, "_", "")
	neg := false
	if strings.HasPrefix(t, "+") {
		t = t[1:]
	} else if strings.HasPrefix(t, "-") {
		neg = true
		t = t[1:]
	}
	if base == 16 {
		t = strings.TrimPrefix(strings.TrimPrefix(t, "0x"), "0X")
	} else if base == 8 {
		t = strings.TrimPrefix(strings.TrimPrefix(t, "0o"), "0O")
	} else if base == 2 {
		t = strings.TrimPrefix(strings.TrimPrefix(t, "0b"), "0B")
	}
	bi, ok := new(big.Int).SetString(t, base)
	if !ok || t == "" {
		raiseExc(valueErr("invalid literal for int() with base %d: %s", base, strRepr(orig)))
	}
	if neg {
		bi.Neg(bi)
	}
	return intFromBig(bi)
}

func parseFloat(s string) Value {
	t := strings.TrimSpace(s)
	t = strings.ReplaceAll(t, "_", "")
	lower := strings.ToLower(t)
	switch lower {
	case "inf", "infinity", "+inf", "+infinity":
		return Float(math.Inf(1))
	case "-inf", "-infinity":
		return Float(math.Inf(-1))
	case "nan", "+nan", "-nan":
		return Float(math.NaN())
	}
	f, err := parseFloatStrict(t)
	if err != nil {
		raiseExc(valueErr("could not convert string to float: %s", strRepr(s)))
	}
	return Float(f)
}

// ---------------------------------------------------------------- Builtin()

// Builtin returns the callable or class with the given name: a builtin such
// as "len" or "KeyError", "operator.add", a method descriptor such as
// "str.upper", or one of glom's error classes such as "glom.PathAccessError".
func Builtin(name string) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	if f, ok := builtinFuncs[name]; ok {
		return f, nil
	}
	if c, ok := builtinTypes[name]; ok {
		return c, nil
	}
	if i := strings.IndexByte(name, '.'); i > 0 {
		owner, ok := builtinTypes[name[:i]]
		if ok {
			if d := methodDescriptor(owner, name[i+1:]); d != nil {
				return d, nil
			}
		}
	}
	return nil, &Error{Class: "ValueError", Message: "unknown builtin: " + name,
		Str: "unknown builtin: " + name}
}

var builtinTypes = map[string]*pyType{
	"object":            clsObject,
	"type":              clsType,
	"bool":              clsBool,
	"int":               clsInt,
	"float":             clsFloat,
	"str":               clsStr,
	"bytes":             clsBytes,
	"list":              clsList,
	"tuple":             clsTuple,
	"dict":              clsDict,
	"set":               clsSet,
	"frozenset":         clsFrozen,
	"slice":             clsSlice,
	"OrderedDict":       clsOrderedDict,
	"BaseException":     clsBaseException,
	"Exception":         clsException,
	"ArithmeticError":   clsArithmetic,
	"ZeroDivisionError": clsZeroDiv,
	"LookupError":       clsLookup,
	"KeyError":          clsKeyError,
	"IndexError":        clsIndexError,
	"AttributeError":    clsAttrError,
	"TypeError":         clsTypeError,
	"ValueError":        clsValueError,
	"StopIteration":     clsStopIteration,
	"RuntimeError":      clsRuntimeError,
	"OverflowError":     clsOverflowError,

	"glom.GlomError":          clsGlomError,
	"glom.PathAccessError":    clsPathAccessError,
	"glom.PathAssignError":    clsPathAssignError,
	"glom.PathDeleteError":    clsPathDeleteError,
	"glom.CoalesceError":      clsCoalesceError,
	"glom.UnregisteredTarget": clsUnregisteredTarget,
	"glom.BadSpec":            clsBadSpec,
	"glom.MatchError":         clsMatchError,
	"glom.TypeMatchError":     clsTypeMatchError,
	"glom.CheckError":         clsCheckError,
	"glom.FoldError":          clsFoldError,
}

func builtinNameOf(v Value) (string, bool) {
	switch t := v.(type) {
	case *pyType:
		if t.Module == "builtins" {
			return t.Name, true
		}
	case *pyFunc:
		if t.builtinName != "" {
			return t.builtinName, true
		}
	}
	return "", false
}

// ---------------------------------------------------------------- methods

type methodTable map[string]*pyFunc

var typeMethods = map[*pyType]methodTable{}

func methodDescriptor(owner *pyType, name string) *pyFunc {
	for _, c := range append([]*pyType{owner}, ancestorsOf(owner)...) {
		if tbl, ok := typeMethods[c]; ok {
			if f, ok := tbl[name]; ok {
				return f
			}
		}
	}
	return nil
}

func ancestorsOf(c *pyType) []*pyType {
	var out []*pyType
	for _, b := range c.Bases {
		out = append(out, b)
		out = append(out, ancestorsOf(b)...)
	}
	return out
}

func regMethod(owner *pyType, name string, fn func(self Value, args []Value, kw []KW) Value) {
	tbl, ok := typeMethods[owner]
	if !ok {
		tbl = methodTable{}
		typeMethods[owner] = tbl
	}
	tbl[name] = &pyFunc{name: name, kind: kindMethodDescr, owner: owner, fn: fn}
}

func selfStr(self Value) string { return self.(*pyStr).s }

func strArg(name string, v Value) string {
	s, ok := v.(*pyStr)
	if !ok {
		raiseExc(typeErr("%s", name))
	}
	return s.s
}

func init() {
	// --- str
	simple := map[string]func(string) string{
		"upper":      strings.ToUpper,
		"lower":      strings.ToLower,
		"title":      pyTitle,
		"capitalize": pyCapitalize,
		"swapcase":   pySwapCase,
	}
	for n, f := range simple {
		fn := f
		name := n
		regMethod(clsStr, name, func(self Value, args []Value, kw []KW) Value {
			if len(args) != 0 {
				raiseExc(typeErr("str.%s() takes no arguments (%d given)", name, len(args)))
			}
			return str(fn(selfStr(self)))
		})
	}
	stripFns := map[string]func(string, string) string{
		"strip":  strings.Trim,
		"lstrip": strings.TrimLeft,
		"rstrip": strings.TrimRight,
	}
	for n, f := range stripFns {
		fn := f
		name := n
		regMethod(clsStr, name, func(self Value, args []Value, kw []KW) Value {
			s := selfStr(self)
			if len(args) == 0 {
				switch name {
				case "strip":
					return str(strings.TrimSpace(s))
				case "lstrip":
					return str(strings.TrimLeft(s, " \t\n\r\v\f"))
				default:
					return str(strings.TrimRight(s, " \t\n\r\v\f"))
				}
			}
			if len(args) > 1 {
				raiseExc(typeErr("str.%s() takes at most 1 argument (%d given)", name, len(args)))
			}
			if _, isNone := args[0].(*pyNone); isNone {
				return str(strings.TrimSpace(s))
			}
			cut, ok := args[0].(*pyStr)
			if !ok {
				raiseExc(typeErr("%s arg must be None or str", name))
			}
			return str(fn(s, cut.s))
		})
	}
	regMethod(clsStr, "split", func(self Value, args []Value, kw []KW) Value {
		return strSplit(selfStr(self), args, kw, false)
	})
	regMethod(clsStr, "rsplit", func(self Value, args []Value, kw []KW) Value {
		return strSplit(selfStr(self), args, kw, true)
	})
	regMethod(clsStr, "join", func(self Value, args []Value, kw []KW) Value {
		v := exactlyOne("join", args, kw)
		items := iterableItems(v, "join")
		parts := make([]string, len(items))
		for i, it := range items {
			s, ok := it.(*pyStr)
			if !ok {
				raiseExc(typeErr("sequence item %d: expected str instance, %s found", i, it.typ().Name))
			}
			parts[i] = s.s
		}
		return str(strings.Join(parts, selfStr(self)))
	})
	regMethod(clsStr, "replace", func(self Value, args []Value, kw []KW) Value {
		if len(args) < 2 || len(args) > 3 {
			raiseExc(typeErr("str.replace() takes at least 2 arguments (%d given)", len(args)))
		}
		old := strArg("replace() argument 1 must be str, not "+args[0].typ().Name, args[0])
		new_ := strArg("replace() argument 2 must be str, not "+args[1].typ().Name, args[1])
		n := -1
		if len(args) == 3 {
			b, ok := asBig(args[2])
			if !ok {
				raiseExc(typeErr("'%s' object cannot be interpreted as an integer", args[2].typ().Name))
			}
			n = int(b.Int64())
		}
		return str(strings.Replace(selfStr(self), old, new_, n))
	})
	regMethod(clsStr, "startswith", func(self Value, args []Value, kw []KW) Value {
		return strAffix(selfStr(self), args, true)
	})
	regMethod(clsStr, "endswith", func(self Value, args []Value, kw []KW) Value {
		return strAffix(selfStr(self), args, false)
	})
	regMethod(clsStr, "find", func(self Value, args []Value, kw []KW) Value {
		if len(args) < 1 {
			raiseExc(typeErr("str.find() takes at least 1 argument (0 given)"))
		}
		sub, ok := args[0].(*pyStr)
		if !ok {
			raiseExc(typeErr("must be str, not %s", args[0].typ().Name))
		}
		s := self.(*pyStr)
		idx := strings.Index(s.s, sub.s)
		if idx < 0 {
			return Int(-1)
		}
		return Int(int64(len([]rune(s.s[:idx]))))
	})
	regMethod(clsStr, "count", func(self Value, args []Value, kw []KW) Value {
		v := exactlyOne("count", args, kw)
		sub, ok := v.(*pyStr)
		if !ok {
			raiseExc(typeErr("must be str, not %s", v.typ().Name))
		}
		return Int(int64(strings.Count(selfStr(self), sub.s)))
	})
	regMethod(clsStr, "zfill", func(self Value, args []Value, kw []KW) Value {
		v := exactlyOne("zfill", args, kw)
		b, ok := asBig(v)
		if !ok {
			raiseExc(typeErr("'%s' object cannot be interpreted as an integer", v.typ().Name))
		}
		s := selfStr(self)
		width := int(b.Int64())
		sign := ""
		body := s
		if strings.HasPrefix(s, "+") || strings.HasPrefix(s, "-") {
			sign, body = s[:1], s[1:]
		}
		for len([]rune(sign))+len([]rune(body)) < width {
			body = "0" + body
		}
		return str(sign + body)
	})
	predicates := map[string]func(string) bool{
		"isdigit": func(s string) bool { return allRunes(s, unicode.IsDigit) },
		"isalpha": func(s string) bool { return allRunes(s, unicode.IsLetter) },
		"isalnum": func(s string) bool {
			return allRunes(s, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
		},
		"isspace": func(s string) bool { return allRunes(s, unicode.IsSpace) },
		"isupper": func(s string) bool { return casePred(s, unicode.IsUpper, unicode.IsLower) },
		"islower": func(s string) bool { return casePred(s, unicode.IsLower, unicode.IsUpper) },
	}
	for n, f := range predicates {
		fn := f
		name := n
		regMethod(clsStr, name, func(self Value, args []Value, kw []KW) Value {
			if len(args) != 0 {
				raiseExc(typeErr("str.%s() takes no arguments (%d given)", name, len(args)))
			}
			return Bool(fn(selfStr(self)))
		})
	}

	// --- dict
	regMethod(clsDict, "get", func(self Value, args []Value, kw []KW) Value {
		d := self.(*pyDict)
		if len(args) < 1 || len(args) > 2 {
			raiseExc(typeErr("get expected at most 2 arguments, got %d", len(args)))
		}
		if v, ok := d.getItemOK(args[0]); ok {
			return v
		}
		if len(args) == 2 {
			return args[1]
		}
		return None()
	})
	regMethod(clsDict, "keys", func(self Value, args []Value, kw []KW) Value {
		if len(args) != 0 {
			raiseExc(typeErr("keys() takes no arguments (%d given)", len(args)))
		}
		return &pyDictView{d: self.(*pyDict), kind: 0}
	})
	regMethod(clsDict, "values", func(self Value, args []Value, kw []KW) Value {
		if len(args) != 0 {
			raiseExc(typeErr("values() takes no arguments (%d given)", len(args)))
		}
		return &pyDictView{d: self.(*pyDict), kind: 1}
	})
	regMethod(clsDict, "items", func(self Value, args []Value, kw []KW) Value {
		if len(args) != 0 {
			raiseExc(typeErr("items() takes no arguments (%d given)", len(args)))
		}
		return &pyDictView{d: self.(*pyDict), kind: 2}
	})
	regMethod(clsDict, "copy", func(self Value, args []Value, kw []KW) Value {
		if len(args) != 0 {
			raiseExc(typeErr("copy() takes no arguments (%d given)", len(args)))
		}
		return self.(*pyDict).copy()
	})
	regMethod(clsDict, "pop", func(self Value, args []Value, kw []KW) Value {
		d := self.(*pyDict)
		if len(args) < 1 || len(args) > 2 {
			raiseExc(typeErr("pop expected at most 2 arguments, got %d", len(args)))
		}
		if v, ok := d.getItemOK(args[0]); ok {
			d.delItem(args[0])
			return v
		}
		if len(args) == 2 {
			return args[1]
		}
		raiseExc(newKeyError(args[0]))
		return nil
	})
	regMethod(clsDict, "update", func(self Value, args []Value, kw []KW) Value {
		d := self.(*pyDict)
		if len(args) > 1 {
			raiseExc(typeErr("update expected at most 1 argument, got %d", len(args)))
		}
		if len(args) == 1 {
			d.update(args[0])
		}
		for _, k := range kw {
			d.setItem(str(k.Name), k.Value)
		}
		return None()
	})

	// --- list
	regMethod(clsList, "append", func(self Value, args []Value, kw []KW) Value {
		l := self.(*pyList)
		noKwargs("append", kw)
		if len(args) != 1 {
			raiseExc(typeErr("list.append() takes exactly one argument (%d given)", len(args)))
		}
		l.items = append(l.items, args[0])
		return None()
	})
	regMethod(clsList, "extend", func(self Value, args []Value, kw []KW) Value {
		l := self.(*pyList)
		noKwargs("extend", kw)
		if len(args) != 1 {
			raiseExc(typeErr("list.extend() takes exactly one argument (%d given)", len(args)))
		}
		l.items = append(l.items, iterableItems(args[0], "extend")...)
		return None()
	})
	regMethod(clsList, "copy", func(self Value, args []Value, kw []KW) Value {
		if len(args) != 0 {
			raiseExc(typeErr("list.copy() takes no arguments (%d given)", len(args)))
		}
		return newList(append([]Value(nil), self.(*pyList).items...))
	})
	regMethod(clsList, "count", func(self Value, args []Value, kw []KW) Value {
		v := exactlyOne("count", args, kw)
		n := 0
		for _, it := range self.(*pyList).items {
			if eqOrIdentical(it, v) {
				n++
			}
		}
		return Int(int64(n))
	})
	regMethod(clsList, "index", func(self Value, args []Value, kw []KW) Value {
		noKwargs("index", kw)
		if len(args) < 1 {
			raiseExc(typeErr("index expected at least 1 argument, got 0"))
		}
		for i, it := range self.(*pyList).items {
			if eqOrIdentical(it, args[0]) {
				return Int(int64(i))
			}
		}
		raiseExc(valueErr("%s is not in list", pyRepr(args[0])))
		return nil
	})

	// --- set
	regMethod(clsSet, "add", func(self Value, args []Value, kw []KW) Value {
		s := self.(*pySet)
		noKwargs("add", kw)
		if len(args) != 1 {
			raiseExc(typeErr("set.add() takes exactly one argument (%d given)", len(args)))
		}
		s.add(args[0])
		return None()
	})
	regMethod(clsSet, "update", func(self Value, args []Value, kw []KW) Value {
		s := self.(*pySet)
		noKwargs("update", kw)
		for _, a := range args {
			if o, ok := a.(*pySet); ok {
				s.merge(o)
				continue
			}
			for _, it := range iterableItems(a, "update") {
				s.add(it)
			}
		}
		return None()
	})
	setUnion := func(self Value, args []Value, kw []KW) Value {
		s := self.(*pySet)
		noKwargs("union", kw)
		out := s.copySet()
		for _, a := range args {
			if o, ok := a.(*pySet); ok {
				out.merge(o)
				continue
			}
			for _, it := range iterableItems(a, "union") {
				out.add(it)
			}
		}
		return out
	}
	regMethod(clsSet, "union", setUnion)
	regMethod(clsFrozen, "union", setUnion)
	regMethod(clsFrozen, "copy", func(self Value, args []Value, kw []KW) Value {
		return self.(*pySet).copySet()
	})

	// --- int / bool / float
	regMethod(clsInt, "bit_length", func(self Value, args []Value, kw []KW) Value {
		if len(args) != 0 {
			raiseExc(typeErr("bit_length() takes no arguments (%d given)", len(args)))
		}
		b, _ := asBig(self)
		return Int(int64(new(big.Int).Abs(b).BitLen()))
	})
	regMethod(clsInt, "is_integer", func(self Value, args []Value, kw []KW) Value {
		if len(args) != 0 {
			raiseExc(typeErr("is_integer() takes no arguments (%d given)", len(args)))
		}
		return Bool(true)
	})
	regMethod(clsFloat, "is_integer", func(self Value, args []Value, kw []KW) Value {
		if len(args) != 0 {
			raiseExc(typeErr("is_integer() takes no arguments (%d given)", len(args)))
		}
		f := self.(*pyFloat).v
		return Bool(!math.IsInf(f, 0) && !math.IsNaN(f) && f == math.Trunc(f))
	})
}

var typeProperties = map[*pyType]map[string]func(self Value) Value{
	clsInt: {
		"real":        func(self Value) Value { b, _ := asBig(self); return intFromBig(b) },
		"imag":        func(self Value) Value { return Int(0) },
		"numerator":   func(self Value) Value { b, _ := asBig(self); return intFromBig(b) },
		"denominator": func(self Value) Value { return Int(1) },
	},
	clsFloat: {
		"real": func(self Value) Value { return self },
		"imag": func(self Value) Value { return Float(0) },
	},
}

func propertyOf(c *pyType, name string) func(Value) Value {
	for _, t := range append([]*pyType{c}, ancestorsOf(c)...) {
		if tbl, ok := typeProperties[t]; ok {
			if f, ok := tbl[name]; ok {
				return f
			}
		}
	}
	return nil
}

func allRunes(s string, f func(rune) bool) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !f(r) {
			return false
		}
	}
	return true
}

func casePred(s string, want, other func(rune) bool) bool {
	found := false
	for _, r := range s {
		if other(r) {
			return false
		}
		if want(r) {
			found = true
		}
	}
	return found
}

func pyTitle(s string) string {
	var b strings.Builder
	prevCased := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if prevCased {
				b.WriteRune(unicode.ToLower(r))
			} else {
				b.WriteRune(unicode.ToTitle(r))
			}
			prevCased = true
		default:
			b.WriteRune(r)
			prevCased = false
		}
	}
	return b.String()
}

func pyCapitalize(s string) string {
	rs := []rune(s)
	if len(rs) == 0 {
		return s
	}
	out := []rune{unicode.ToTitle(rs[0])}
	for _, r := range rs[1:] {
		out = append(out, unicode.ToLower(r))
	}
	return string(out)
}

func pySwapCase(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsUpper(r):
			b.WriteRune(unicode.ToLower(r))
		case unicode.IsLower(r):
			b.WriteRune(unicode.ToUpper(r))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func strSplit(s string, args []Value, kw []KW, right bool) Value {
	var sep Value = None()
	maxsplit := -1
	if len(args) > 0 {
		sep = args[0]
	}
	if v, ok := getKW(kw, "sep"); ok {
		sep = v
	}
	if len(args) > 1 {
		b, ok := asBig(args[1])
		if !ok {
			raiseExc(typeErr("'%s' object cannot be interpreted as an integer", args[1].typ().Name))
		}
		maxsplit = int(b.Int64())
	}
	if v, ok := getKW(kw, "maxsplit"); ok {
		b, ok := asBig(v)
		if !ok {
			raiseExc(typeErr("'%s' object cannot be interpreted as an integer", v.typ().Name))
		}
		maxsplit = int(b.Int64())
	}
	var parts []string
	if _, isNone := sep.(*pyNone); isNone {
		fields := strings.FieldsFunc(s, unicode.IsSpace)
		if maxsplit >= 0 {
			parts = splitWhitespaceMax(s, maxsplit, right)
		} else {
			parts = fields
		}
	} else {
		ss, ok := sep.(*pyStr)
		if !ok {
			raiseExc(typeErr("must be str or None, not %s", sep.typ().Name))
		}
		if ss.s == "" {
			raiseExc(valueErr("empty separator"))
		}
		if maxsplit < 0 {
			parts = strings.Split(s, ss.s)
		} else if right {
			parts = splitRightN(s, ss.s, maxsplit)
		} else {
			parts = strings.SplitN(s, ss.s, maxsplit+1)
		}
	}
	out := make([]Value, len(parts))
	for i, p := range parts {
		out[i] = str(p)
	}
	return newList(out)
}

func splitWhitespaceMax(s string, maxsplit int, right bool) []string {
	fields := strings.FieldsFunc(s, unicode.IsSpace)
	if maxsplit >= len(fields)-1 || len(fields) == 0 {
		return fields
	}
	if !right {
		head := fields[:maxsplit]
		// find the remainder after the maxsplit-th field
		rest := s
		for i := 0; i < maxsplit; i++ {
			idx := strings.Index(rest, fields[i])
			rest = rest[idx+len(fields[i]):]
		}
		rest = strings.TrimLeft(rest, " \t\n\r\v\f")
		return append(append([]string{}, head...), rest)
	}
	tail := fields[len(fields)-maxsplit:]
	rest := s
	for i := 0; i < maxsplit; i++ {
		idx := strings.LastIndex(rest, fields[len(fields)-1-i])
		rest = rest[:idx]
	}
	rest = strings.TrimRight(rest, " \t\n\r\v\f")
	return append([]string{rest}, tail...)
}

func splitRightN(s, sep string, maxsplit int) []string {
	var parts []string
	for maxsplit > 0 {
		i := strings.LastIndex(s, sep)
		if i < 0 {
			break
		}
		parts = append([]string{s[i+len(sep):]}, parts...)
		s = s[:i]
		maxsplit--
	}
	return append([]string{s}, parts...)
}

func strAffix(s string, args []Value, start bool) Value {
	if len(args) < 1 {
		raiseExc(typeErr("startswith() takes at least 1 argument (0 given)"))
	}
	test := func(prefix string) bool {
		if start {
			return strings.HasPrefix(s, prefix)
		}
		return strings.HasSuffix(s, prefix)
	}
	switch t := args[0].(type) {
	case *pyStr:
		return Bool(test(t.s))
	case *pyTuple:
		for _, it := range t.items {
			ss, ok := it.(*pyStr)
			if !ok {
				raiseExc(typeErr("tuple for startswith must only contain str, not %s", it.typ().Name))
			}
			if test(ss.s) {
				return Bool(true)
			}
		}
		return Bool(false)
	}
	kind := "startswith"
	if !start {
		kind = "endswith"
	}
	raiseExc(typeErr("%s first arg must be str or a tuple of str, not %s", kind, args[0].typ().Name))
	return nil
}
