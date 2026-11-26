// The builtin namespace.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

import (
	"math"
	"math/big"
	"strings"
	"unicode"
)

var builtinMap map[string]Value

// Builtin returns a builtin value by name.
func Builtin(name string) (Value, bool) {
	v, ok := builtinMap[name]
	return v, ok
}

// IsBuiltinName reports whether the name is in dir(builtins).
func IsBuiltinName(name string) bool {
	_, ok := builtinNames[name]
	return ok
}

// builtinNames is dir(builtins) under CPython 3.12.
var builtinNames = map[string]bool{}

var builtinNameList = []string{
	"ArithmeticError", "AssertionError", "AttributeError", "BaseException",
	"BaseExceptionGroup", "BlockingIOError", "BrokenPipeError", "BufferError",
	"BytesWarning", "ChildProcessError", "ConnectionAbortedError",
	"ConnectionError", "ConnectionRefusedError", "ConnectionResetError",
	"DeprecationWarning", "EOFError", "Ellipsis", "EncodingWarning",
	"EnvironmentError", "Exception", "ExceptionGroup", "False",
	"FileExistsError", "FileNotFoundError", "FloatingPointError",
	"FutureWarning", "GeneratorExit", "IOError", "ImportError",
	"ImportWarning", "IndentationError", "IndexError", "InterruptedError",
	"IsADirectoryError", "KeyError", "KeyboardInterrupt", "LookupError",
	"MemoryError", "ModuleNotFoundError", "NameError", "None",
	"NotADirectoryError", "NotImplemented", "NotImplementedError", "OSError",
	"OverflowError", "PendingDeprecationWarning", "PermissionError",
	"ProcessLookupError", "RecursionError", "ReferenceError",
	"ResourceWarning", "RuntimeError", "RuntimeWarning", "StopAsyncIteration",
	"StopIteration", "SyntaxError", "SyntaxWarning", "SystemError",
	"SystemExit", "TabError", "TimeoutError", "True", "TypeError",
	"UnboundLocalError", "UnicodeDecodeError", "UnicodeEncodeError",
	"UnicodeError", "UnicodeTranslateError", "UnicodeWarning", "UserWarning",
	"ValueError", "Warning", "ZeroDivisionError", "__build_class__",
	"__debug__", "__doc__", "__import__", "__loader__", "__name__",
	"__package__", "__spec__", "abs", "aiter", "all", "anext", "any", "ascii",
	"bin", "bool", "breakpoint", "bytearray", "bytes", "callable", "chr",
	"classmethod", "compile", "complex", "copyright", "credits", "delattr",
	"dict", "dir", "divmod", "enumerate", "eval", "exec", "exit", "filter",
	"float", "format", "frozenset", "getattr", "globals", "hasattr", "hash",
	"help", "hex", "id", "input", "int", "isinstance", "issubclass", "iter",
	"len", "license", "list", "locals", "map", "max", "memoryview", "min",
	"next", "object", "oct", "open", "ord", "pow", "print", "property",
	"quit", "range", "repr", "reversed", "round", "set", "setattr", "slice",
	"sorted", "staticmethod", "str", "sum", "super", "tuple", "type", "vars",
	"zip",
}

func init() {
	for _, n := range builtinNameList {
		builtinNames[n] = true
	}
	initTypes()
	builtinMap = map[string]Value{
		"None":           None,
		"True":           True,
		"False":          False,
		"NotImplemented": NotImplemented,
		"Ellipsis":       Ellipsis,
		"object":         ObjectType,
		"type":           TypeType,
		"int":            IntType,
		"float":          FloatType,
		"complex":        ComplexType,
		"bool":           BoolType,
		"str":            StrType,
		"bytes":          BytesType,
		"bytearray":      ByteArrayType,
		"list":           ListType,
		"tuple":          TupleType,
		"dict":           DictType,
		"set":            SetType,
		"frozenset":      FrozenSetType,
		"range":          RangeType,
		"slice":          SliceType,
	}
	for name, t := range excTypes {
		builtinMap[name] = t
	}
	for name, fn := range builtinFuncs() {
		builtinMap[name] = newBuiltin(name, fn)
	}
	// Names in dir(builtins) that the engine does not implement still have to
	// resolve as builtins; calling them reports the same kind of failure a
	// missing feature would.
	for _, n := range builtinNameList {
		if _, ok := builtinMap[n]; ok {
			continue
		}
		if strings.HasPrefix(n, "__") {
			continue
		}
		name := n
		builtinMap[name] = newBuiltin(name, func(args []Value, kwargs []Keyword) (Value, error) {
			return nil, RuntimeErrorf("%s() is not available", name)
		})
	}
}

func initTypes() {
	IntType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		vals, err := bindKwOnly("int", args, kwargs, []string{"x", "base"})
		if err != nil {
			return nil, err
		}
		if vals[0] == nil {
			if vals[1] != nil {
				return nil, TypeErrorf("int() missing string argument")
			}
			return NewInt(0), nil
		}
		if vals[1] != nil {
			base, err := ToIndex(vals[1])
			if err != nil {
				return nil, err
			}
			var text string
			switch s := vals[0].(type) {
			case *Str:
				text = s.s
			case *Bytes:
				text = string(s.b)
			default:
				return nil, TypeErrorf("int() can't convert non-string with explicit base")
			}
			return parseIntText(text, base)
		}
		switch v := vals[0].(type) {
		case *Int:
			if v.cls != nil {
				return &Int{i: v.i}, nil
			}
			return v, nil
		case *boolVal:
			return bigToValue(boolBig(v)), nil
		case *Float:
			if math.IsInf(v.f, 0) {
				return nil, OverflowErrorf("cannot convert float infinity to integer")
			}
			if math.IsNaN(v.f) {
				return nil, ValueErrorf("cannot convert float NaN to integer")
			}
			bf := new(big.Float).SetFloat64(math.Trunc(v.f))
			i, _ := bf.Int(nil)
			return bigToValue(i), nil
		case *Str:
			return parseIntText(v.s, 10)
		case *Bytes:
			return parseIntText(string(v.b), 10)
		}
		return nil, TypeErrorf("int() argument must be a string, a bytes-like object or a real number, not '%s'",
			TypeName(vals[0]))
	}
	FloatType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		vals, err := bindKwOnly("float", args, kwargs, []string{"x"})
		if err != nil {
			return nil, err
		}
		if vals[0] == nil {
			return NewFloat(0), nil
		}
		switch v := vals[0].(type) {
		case *Float:
			return v, nil
		case *Int:
			f, err := bigToFloat(v.i)
			if err != nil {
				return nil, err
			}
			return NewFloat(f), nil
		case *boolVal:
			f, _ := asFloat(v)
			return NewFloat(f), nil
		case *Str:
			return parseFloatValue(v.s)
		case *Bytes:
			return parseFloatValue(string(v.b))
		}
		return nil, TypeErrorf("float() argument must be a string or a real number, not '%s'",
			TypeName(vals[0]))
	}
	BoolType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		if err := posArgs("bool", args, kwargs, 0, 1); err != nil {
			return nil, err
		}
		if len(args) == 0 {
			return False, nil
		}
		b, err := Truth(args[0])
		if err != nil {
			return nil, err
		}
		return NewBool(b), nil
	}
	StrType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		vals, err := bindKwOnly("str", args, kwargs, []string{"object", "encoding", "errors"})
		if err != nil {
			return nil, err
		}
		if vals[0] == nil {
			return NewStr(""), nil
		}
		if vals[1] != nil || vals[2] != nil {
			b, ok := vals[0].(*Bytes)
			if !ok {
				return nil, TypeErrorf("decoding to str: need a bytes-like object, %s found",
					TypeName(vals[0]))
			}
			enc := "utf-8"
			errs := "strict"
			if vals[1] != nil {
				e, _ := vals[1].(*Str)
				if e != nil {
					enc = e.s
				}
			}
			if vals[2] != nil {
				e, _ := vals[2].(*Str)
				if e != nil {
					errs = e.s
				}
			}
			s, err := Decode(b.b, enc, errs)
			if err != nil {
				return nil, err
			}
			return NewStr(s), nil
		}
		s, err := ToStr(vals[0])
		if err != nil {
			return nil, err
		}
		return NewStr(s), nil
	}
	BytesType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		return makeBytes("bytes", args, kwargs)
	}
	ByteArrayType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		v, err := makeBytes("bytearray", args, kwargs)
		if err != nil {
			return nil, err
		}
		b := v.(*Bytes)
		b.cls = ByteArrayType
		return b, nil
	}
	ListType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		if err := posArgs("list", args, kwargs, 0, 1); err != nil {
			return nil, err
		}
		if len(args) == 0 {
			return NewList(), nil
		}
		items, err := Iterate(args[0])
		if err != nil {
			return nil, err
		}
		return NewList(items...), nil
	}
	TupleType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		if err := posArgs("tuple", args, kwargs, 0, 1); err != nil {
			return nil, err
		}
		if len(args) == 0 {
			return NewTuple(), nil
		}
		items, err := Iterate(args[0])
		if err != nil {
			return nil, err
		}
		return NewTuple(items...), nil
	}
	DictType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		if len(args) > 1 {
			return nil, TypeErrorf("dict expected at most 1 argument, got %d", len(args))
		}
		d := NewEmptyDict()
		if len(args) == 1 {
			switch src := args[0].(type) {
			case *Dict:
				for _, e := range src.entries {
					if err := d.SetItem(e.key, e.val); err != nil {
						return nil, err
					}
				}
			default:
				items, err := Iterate(args[0])
				if err != nil {
					return nil, TypeErrorf("'%s' object is not iterable", TypeName(args[0]))
				}
				for i, it := range items {
					pair, err := Iterate(it)
					if err != nil {
						return nil, TypeErrorf("cannot convert dictionary update sequence element #%d to a sequence", i)
					}
					if len(pair) != 2 {
						return nil, ValueErrorf("dictionary update sequence element #%d has length %d; 2 is required", i, len(pair))
					}
					if err := d.SetItem(pair[0], pair[1]); err != nil {
						return nil, err
					}
				}
			}
		}
		for _, kw := range kwargs {
			if err := d.SetItem(NewStr(kw.Name), kw.Value); err != nil {
				return nil, err
			}
		}
		return d, nil
	}
	SetType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		return makeSet("set", args, kwargs, false)
	}
	FrozenSetType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		return makeSet("frozenset", args, kwargs, true)
	}
	RangeType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		if len(kwargs) > 0 {
			return nil, TypeErrorf("range() takes no keyword arguments")
		}
		if len(args) == 0 || len(args) > 3 {
			return nil, TypeErrorf("range expected at least 1 argument, got %d", len(args))
		}
		nums := make([]*big.Int, len(args))
		for i, a := range args {
			n, ok := asIntBig(a)
			if !ok {
				return nil, TypeErrorf("'%s' object cannot be interpreted as an integer", TypeName(a))
			}
			nums[i] = n
		}
		switch len(nums) {
		case 1:
			return NewRange(big.NewInt(0), nums[0], big.NewInt(1)), nil
		case 2:
			return NewRange(nums[0], nums[1], big.NewInt(1)), nil
		default:
			if nums[2].Sign() == 0 {
				return nil, ValueErrorf("range() arg 3 must not be zero")
			}
			return NewRange(nums[0], nums[1], nums[2]), nil
		}
	}
	SliceType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		if len(kwargs) > 0 {
			return nil, TypeErrorf("slice() takes no keyword arguments")
		}
		switch len(args) {
		case 1:
			return NewSlice(None, args[0], None), nil
		case 2:
			return NewSlice(args[0], args[1], None), nil
		case 3:
			return NewSlice(args[0], args[1], args[2]), nil
		}
		return nil, TypeErrorf("slice expected at least 1 argument, got %d", len(args))
	}
	TypeType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		if len(args) != 1 {
			return nil, TypeErrorf("type() takes 1 or 3 arguments")
		}
		return TypeOf(args[0]), nil
	}
	ObjectType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		if len(args) > 0 || len(kwargs) > 0 {
			return nil, TypeErrorf("object() takes no arguments")
		}
		return &Object{Class: "object"}, nil
	}
	ComplexType.New = func(t *Type, args []Value, kwargs []Keyword) (Value, error) {
		vals, err := bindKwOnly("complex", args, kwargs, []string{"real", "imag"})
		if err != nil {
			return nil, err
		}
		re, im := 0.0, 0.0
		if vals[0] != nil {
			if c, ok := vals[0].(*Complex); ok {
				re, im = c.re, c.im
			} else if f, ok := asFloat(vals[0]); ok {
				re = f
			} else {
				return nil, TypeErrorf("complex() first argument must be a string or a number, not '%s'",
					TypeName(vals[0]))
			}
		}
		if vals[1] != nil {
			if f, ok := asFloat(vals[1]); ok {
				im += f
			} else {
				return nil, TypeErrorf("complex() second argument must be a number, not '%s'",
					TypeName(vals[1]))
			}
		}
		return NewComplex(re, im), nil
	}
}

func makeBytes(name string, args []Value, kwargs []Keyword) (Value, error) {
	vals, err := bindKwOnly(name, args, kwargs, []string{"source", "encoding", "errors"})
	if err != nil {
		return nil, err
	}
	if vals[0] == nil {
		return NewBytes(nil), nil
	}
	switch src := vals[0].(type) {
	case *Str:
		if vals[1] == nil {
			return nil, TypeErrorf("string argument without an encoding")
		}
		enc, _ := vals[1].(*Str)
		errs := "strict"
		if e, ok := vals[2].(*Str); ok {
			errs = e.s
		}
		b, err := Encode(src.s, enc.s, errs)
		if err != nil {
			return nil, err
		}
		return NewBytes(b), nil
	case *Bytes:
		out := make([]byte, len(src.b))
		copy(out, src.b)
		return NewBytes(out), nil
	case *Int:
		n, err := ToIndex(src)
		if err != nil {
			return nil, err
		}
		if n < 0 {
			return nil, ValueErrorf("negative count")
		}
		return NewBytes(make([]byte, n)), nil
	}
	items, err := Iterate(vals[0])
	if err != nil {
		return nil, TypeErrorf("cannot convert '%s' object to bytes", TypeName(vals[0]))
	}
	out := make([]byte, 0, len(items))
	for _, it := range items {
		n, err := ToIndex(it)
		if err != nil {
			return nil, err
		}
		if n < 0 || n > 255 {
			return nil, ValueErrorf("bytes must be in range(0, 256)")
		}
		out = append(out, byte(n))
	}
	return NewBytes(out), nil
}

func makeSet(name string, args []Value, kwargs []Keyword, frozen bool) (Value, error) {
	if err := posArgs(name, args, kwargs, 0, 1); err != nil {
		return nil, err
	}
	s := NewSet()
	s.frozen = frozen
	if len(args) == 0 {
		return s, nil
	}
	if other, ok := args[0].(*Set); ok {
		if err := s.Merge(other); err != nil {
			return nil, err
		}
		return s, nil
	}
	items, err := Iterate(args[0])
	if err != nil {
		return nil, TypeErrorf("'%s' object is not iterable", TypeName(args[0]))
	}
	for _, it := range items {
		if err := s.Add(it); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func parseIntText(text string, base int) (Value, error) {
	s := strings.TrimSpace(text)
	s = strings.ReplaceAll(s, "_", "")
	neg := false
	if strings.HasPrefix(s, "+") {
		s = s[1:]
	} else if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}
	lower := strings.ToLower(s)
	if base == 0 {
		switch {
		case strings.HasPrefix(lower, "0x"):
			base = 16
			s = s[2:]
		case strings.HasPrefix(lower, "0o"):
			base = 8
			s = s[2:]
		case strings.HasPrefix(lower, "0b"):
			base = 2
			s = s[2:]
		default:
			base = 10
		}
	} else if base == 16 && strings.HasPrefix(lower, "0x") {
		s = s[2:]
	} else if base == 8 && strings.HasPrefix(lower, "0o") {
		s = s[2:]
	} else if base == 2 && strings.HasPrefix(lower, "0b") {
		s = s[2:]
	}
	if base < 2 || base > 36 {
		return nil, ValueErrorf("int() base must be >= 2 and <= 36, or 0")
	}
	if s == "" {
		return nil, intLiteralError(text, base)
	}
	i, ok := new(big.Int).SetString(s, base)
	if !ok {
		return nil, intLiteralError(text, base)
	}
	if neg {
		i.Neg(i)
	}
	return bigToValue(i), nil
}

func intLiteralError(text string, base int) *Exc {
	r := StrRepr(text)
	return ValueErrorf("invalid literal for int() with base %d: %s", base, r)
}

func parseFloatValue(text string) (Value, error) {
	s := strings.TrimSpace(text)
	s = strings.ReplaceAll(s, "_", "")
	low := strings.ToLower(s)
	switch low {
	case "inf", "+inf", "infinity", "+infinity":
		return NewFloat(math.Inf(1)), nil
	case "-inf", "-infinity":
		return NewFloat(math.Inf(-1)), nil
	case "nan", "+nan":
		return NewFloat(math.NaN()), nil
	case "-nan":
		return NewFloat(-math.NaN()), nil
	}
	f, err := parseFloatStrict(s)
	if err != nil {
		return nil, ValueErrorf("could not convert string to float: %s", StrRepr(text))
	}
	return NewFloat(f), nil
}

func builtinFuncs() map[string]func(args []Value, kwargs []Keyword) (Value, error) {
	m := map[string]func(args []Value, kwargs []Keyword) (Value, error){}

	m["abs"] = func(a []Value, k []Keyword) (Value, error) {
		if err := methOArgs("abs", a, k); err != nil {
			return nil, err
		}
		switch t := a[0].(type) {
		case *Int:
			return bigToValue(new(big.Int).Abs(t.i)), nil
		case *boolVal:
			return bigToValue(boolBig(t)), nil
		case *Float:
			return NewFloat(math.Abs(t.f)), nil
		case *Complex:
			return NewFloat(math.Hypot(t.re, t.im)), nil
		}
		return nil, TypeErrorf("bad operand type for abs(): '%s'", TypeName(a[0]))
	}
	m["all"] = func(a []Value, k []Keyword) (Value, error) {
		if err := methOArgs("all", a, k); err != nil {
			return nil, err
		}
		it, err := GetIter(a[0])
		if err != nil {
			return nil, err
		}
		for {
			v, err := it.Next()
			if err != nil {
				if e, ok := err.(*Exc); ok && e.IsInstanceOf("StopIteration") {
					return True, nil
				}
				return nil, err
			}
			b, err := Truth(v)
			if err != nil {
				return nil, err
			}
			if !b {
				return False, nil
			}
		}
	}
	m["any"] = func(a []Value, k []Keyword) (Value, error) {
		if err := methOArgs("any", a, k); err != nil {
			return nil, err
		}
		it, err := GetIter(a[0])
		if err != nil {
			return nil, err
		}
		for {
			v, err := it.Next()
			if err != nil {
				if e, ok := err.(*Exc); ok && e.IsInstanceOf("StopIteration") {
					return False, nil
				}
				return nil, err
			}
			b, err := Truth(v)
			if err != nil {
				return nil, err
			}
			if b {
				return True, nil
			}
		}
	}
	m["ascii"] = func(a []Value, k []Keyword) (Value, error) {
		if err := methOArgs("ascii", a, k); err != nil {
			return nil, err
		}
		s, err := Repr(a[0])
		if err != nil {
			return nil, err
		}
		return NewStr(asciiEscape(s)), nil
	}
	m["bin"] = func(a []Value, k []Keyword) (Value, error) {
		return radix("bin", "0b", 2, a, k)
	}
	m["oct"] = func(a []Value, k []Keyword) (Value, error) {
		return radix("oct", "0o", 8, a, k)
	}
	m["hex"] = func(a []Value, k []Keyword) (Value, error) {
		return radix("hex", "0x", 16, a, k)
	}
	m["callable"] = func(a []Value, k []Keyword) (Value, error) {
		if err := methOArgs("callable", a, k); err != nil {
			return nil, err
		}
		return NewBool(IsCallable(a[0])), nil
	}
	m["chr"] = func(a []Value, k []Keyword) (Value, error) {
		if err := methOArgs("chr", a, k); err != nil {
			return nil, err
		}
		n, err := ToIndex(a[0])
		if err != nil {
			return nil, err
		}
		if n < 0 || n > 0x10FFFF {
			return nil, ValueErrorf("chr() arg not in range(0x110000)")
		}
		return NewStr(string(rune(n))), nil
	}
	m["ord"] = func(a []Value, k []Keyword) (Value, error) {
		if err := methOArgs("ord", a, k); err != nil {
			return nil, err
		}
		switch t := a[0].(type) {
		case *Str:
			rs := t.Runes()
			if len(rs) != 1 {
				return nil, TypeErrorf("ord() expected a character, but string of length %d found", len(rs))
			}
			return NewInt(int64(rs[0])), nil
		case *Bytes:
			if len(t.b) != 1 {
				return nil, TypeErrorf("ord() expected a character, but string of length %d found", len(t.b))
			}
			return NewInt(int64(t.b[0])), nil
		}
		return nil, TypeErrorf("ord() expected string of length 1, but %s found", TypeName(a[0]))
	}
	m["divmod"] = func(a []Value, k []Keyword) (Value, error) {
		if err := exactArgs("divmod", a, k, 2); err != nil {
			return nil, err
		}
		if ia, ok := asIntBig(a[0]); ok {
			if ib, ok := asIntBig(a[1]); ok {
				if ib.Sign() == 0 {
					return nil, ZeroDivisionErrorf("integer division or modulo by zero")
				}
				q, err := opFloorDiv(a[0], a[1])
				if err != nil {
					return nil, err
				}
				r, err := opMod(a[0], a[1])
				if err != nil {
					return nil, err
				}
				_ = ia
				return NewTuple(q, r), nil
			}
		}
		if !isNumber(a[0]) || !isNumber(a[1]) {
			return nil, unsupportedOperand("divmod()", a[0], a[1])
		}
		q, err := opFloorDiv(a[0], a[1])
		if err != nil {
			return nil, err
		}
		r, err := opMod(a[0], a[1])
		if err != nil {
			return nil, err
		}
		return NewTuple(q, r), nil
	}
	m["enumerate"] = func(a []Value, k []Keyword) (Value, error) {
		vals, err := bindKwOnly("enumerate", a, k, []string{"iterable", "start"})
		if err != nil {
			return nil, err
		}
		if vals[0] == nil {
			return nil, TypeErrorf("enumerate() missing required argument 'iterable' (pos 1)")
		}
		start := big.NewInt(0)
		if vals[1] != nil {
			n, ok := asIntBig(vals[1])
			if !ok {
				return nil, TypeErrorf("'%s' object cannot be interpreted as an integer", TypeName(vals[1]))
			}
			start = n
		}
		it, err := GetIter(vals[0])
		if err != nil {
			return nil, err
		}
		idx := new(big.Int).Set(start)
		return NewIterator("enumerate", func() (Value, error) {
			v, err := it.Next()
			if err != nil {
				return nil, err
			}
			cur := new(big.Int).Set(idx)
			idx.Add(idx, big.NewInt(1))
			return NewTuple(bigToValue(cur), v), nil
		}), nil
	}
	m["filter"] = func(a []Value, k []Keyword) (Value, error) {
		if err := exactArgs("filter", a, k, 2); err != nil {
			return nil, err
		}
		it, err := GetIter(a[1])
		if err != nil {
			return nil, err
		}
		fn := a[0]
		return NewIterator("filter", func() (Value, error) {
			for {
				v, err := it.Next()
				if err != nil {
					return nil, err
				}
				keep := true
				if _, isNone := fn.(*noneType); isNone {
					b, err := Truth(v)
					if err != nil {
						return nil, err
					}
					keep = b
				} else {
					r, err := Call(fn, []Value{v}, nil)
					if err != nil {
						return nil, err
					}
					b, err := Truth(r)
					if err != nil {
						return nil, err
					}
					keep = b
				}
				if keep {
					return v, nil
				}
			}
		}), nil
	}
	m["map"] = func(a []Value, k []Keyword) (Value, error) {
		if len(k) > 0 {
			return nil, TypeErrorf("map() takes no keyword arguments")
		}
		if len(a) < 2 {
			return nil, TypeErrorf("map() must have at least two arguments.")
		}
		fn := a[0]
		its := make([]*Iterator, 0, len(a)-1)
		for _, arg := range a[1:] {
			it, err := GetIter(arg)
			if err != nil {
				return nil, err
			}
			its = append(its, it)
		}
		return NewIterator("map", func() (Value, error) {
			args := make([]Value, 0, len(its))
			for _, it := range its {
				v, err := it.Next()
				if err != nil {
					return nil, err
				}
				args = append(args, v)
			}
			return Call(fn, args, nil)
		}), nil
	}
	m["zip"] = func(a []Value, k []Keyword) (Value, error) {
		strict := false
		for _, kw := range k {
			if kw.Name != "strict" {
				return nil, TypeErrorf("'%s' is an invalid keyword argument for zip()", kw.Name)
			}
			b, err := Truth(kw.Value)
			if err != nil {
				return nil, err
			}
			strict = b
		}
		its := make([]*Iterator, 0, len(a))
		for _, arg := range a {
			it, err := GetIter(arg)
			if err != nil {
				return nil, err
			}
			its = append(its, it)
		}
		exhausted := false
		return NewIterator("zip", func() (Value, error) {
			if len(its) == 0 || exhausted {
				return nil, StopIterationErr()
			}
			args := make([]Value, 0, len(its))
			for i, it := range its {
				v, err := it.Next()
				if err != nil {
					if e, ok := err.(*Exc); ok && e.IsInstanceOf("StopIteration") {
						exhausted = true
						if strict && i > 0 {
							return nil, ValueErrorf("zip() argument %d is shorter than argument%s 1", i+1, pluralS(i))
						}
					}
					return nil, err
				}
				args = append(args, v)
			}
			return NewTuple(args...), nil
		}), nil
	}
	m["format"] = func(a []Value, k []Keyword) (Value, error) {
		if err := posArgs("format", a, k, 1, 2); err != nil {
			return nil, err
		}
		spec := ""
		if len(a) > 1 {
			s, ok := a[1].(*Str)
			if !ok {
				return nil, TypeErrorf("format() argument 2 must be str, not %s", TypeName(a[1]))
			}
			spec = s.s
		}
		s, err := Format(a[0], spec)
		if err != nil {
			return nil, err
		}
		return NewStr(s), nil
	}
	m["getattr"] = func(a []Value, k []Keyword) (Value, error) {
		if err := posArgs("getattr", a, k, 2, 3); err != nil {
			return nil, err
		}
		name, ok := a[1].(*Str)
		if !ok {
			return nil, TypeErrorf("attribute name must be string, not '%s'", TypeName(a[1]))
		}
		v, err := GetAttr(a[0], name.s)
		if err != nil {
			if len(a) > 2 {
				if e, ok := err.(*Exc); ok && e.IsInstanceOf("AttributeError") {
					return a[2], nil
				}
			}
			return nil, err
		}
		return v, nil
	}
	m["hasattr"] = func(a []Value, k []Keyword) (Value, error) {
		if err := exactArgs("hasattr", a, k, 2); err != nil {
			return nil, err
		}
		name, ok := a[1].(*Str)
		if !ok {
			return nil, TypeErrorf("attribute name must be string, not '%s'", TypeName(a[1]))
		}
		return NewBool(HasAttr(a[0], name.s)), nil
	}
	m["setattr"] = func(a []Value, k []Keyword) (Value, error) {
		if err := exactArgs("setattr", a, k, 3); err != nil {
			return nil, err
		}
		name, ok := a[1].(*Str)
		if !ok {
			return nil, TypeErrorf("attribute name must be string, not '%s'", TypeName(a[1]))
		}
		if err := SetAttr(a[0], name.s, a[2]); err != nil {
			return nil, err
		}
		return None, nil
	}
	m["hash"] = func(a []Value, k []Keyword) (Value, error) {
		if err := methOArgs("hash", a, k); err != nil {
			return nil, err
		}
		h, err := Hash(a[0])
		if err != nil {
			return nil, err
		}
		return NewInt(h), nil
	}
	m["id"] = func(a []Value, k []Keyword) (Value, error) {
		if err := methOArgs("id", a, k); err != nil {
			return nil, err
		}
		return NewInt(int64(ID(a[0]))), nil
	}
	m["isinstance"] = func(a []Value, k []Keyword) (Value, error) {
		if err := exactArgs("isinstance", a, k, 2); err != nil {
			return nil, err
		}
		b, err := isInstance(a[0], a[1])
		if err != nil {
			return nil, err
		}
		return NewBool(b), nil
	}
	m["issubclass"] = func(a []Value, k []Keyword) (Value, error) {
		if err := exactArgs("issubclass", a, k, 2); err != nil {
			return nil, err
		}
		cls, ok := a[0].(*Type)
		if !ok {
			return nil, TypeErrorf("issubclass() arg 1 must be a class")
		}
		b, err := isSubclassOf(cls, a[1])
		if err != nil {
			return nil, err
		}
		return NewBool(b), nil
	}
	m["iter"] = func(a []Value, k []Keyword) (Value, error) {
		if err := posArgs("iter", a, k, 1, 2); err != nil {
			return nil, err
		}
		if len(a) == 2 {
			fn := a[0]
			sentinel := a[1]
			done := false
			return NewIterator("callable_iterator", func() (Value, error) {
				if done {
					return nil, StopIterationErr()
				}
				v, err := Call(fn, nil, nil)
				if err != nil {
					return nil, err
				}
				eq, err := eqValues(v, sentinel)
				if err != nil {
					return nil, err
				}
				if eq {
					done = true
					return nil, StopIterationErr()
				}
				return v, nil
			}), nil
		}
		return GetIter(a[0])
	}
	m["next"] = func(a []Value, k []Keyword) (Value, error) {
		if err := posArgs("next", a, k, 1, 2); err != nil {
			return nil, err
		}
		it, ok := a[0].(*Iterator)
		if !ok {
			return nil, TypeErrorf("'%s' object is not an iterator", TypeName(a[0]))
		}
		v, err := it.Next()
		if err != nil {
			if e, ok := err.(*Exc); ok && e.IsInstanceOf("StopIteration") && len(a) > 1 {
				return a[1], nil
			}
			return nil, err
		}
		return v, nil
	}
	m["len"] = func(a []Value, k []Keyword) (Value, error) {
		if len(k) > 0 {
			return nil, TypeErrorf("len() takes no keyword arguments")
		}
		if len(a) != 1 {
			return nil, TypeErrorf("len() takes exactly one argument (%d given)", len(a))
		}
		n, err := Len(a[0])
		if err != nil {
			return nil, err
		}
		return NewInt(int64(n)), nil
	}
	m["max"] = func(a []Value, k []Keyword) (Value, error) {
		return minmax("max", a, k, true)
	}
	m["min"] = func(a []Value, k []Keyword) (Value, error) {
		return minmax("min", a, k, false)
	}
	m["pow"] = func(a []Value, k []Keyword) (Value, error) {
		if err := posArgs("pow", a, k, 2, 3); err != nil {
			return nil, err
		}
		if len(a) == 3 {
			x, ok1 := asIntBig(a[0])
			y, ok2 := asIntBig(a[1])
			z, ok3 := asIntBig(a[2])
			if !ok1 || !ok2 || !ok3 {
				return nil, TypeErrorf("pow() 3rd argument not allowed unless all arguments are integers")
			}
			if z.Sign() == 0 {
				return nil, ValueErrorf("pow() 3rd argument cannot be 0")
			}
			if y.Sign() < 0 {
				return nil, ValueErrorf("base is not invertible for the given modulus")
			}
			return bigToValue(new(big.Int).Exp(x, y, z)), nil
		}
		return opPow(a[0], a[1])
	}
	m["repr"] = func(a []Value, k []Keyword) (Value, error) {
		if err := methOArgs("repr", a, k); err != nil {
			return nil, err
		}
		s, err := Repr(a[0])
		if err != nil {
			return nil, err
		}
		return NewStr(s), nil
	}
	m["reversed"] = func(a []Value, k []Keyword) (Value, error) {
		if err := exactArgs("reversed", a, k, 1); err != nil {
			return nil, err
		}
		switch a[0].(type) {
		case *List, *Tuple, *Str, *Bytes, *Range:
		default:
			return nil, TypeErrorf("argument to reversed() must be a sequence")
		}
		items, err := Iterate(a[0])
		if err != nil {
			return nil, err
		}
		i := len(items)
		return NewIterator("reversed", func() (Value, error) {
			if i == 0 {
				return nil, StopIterationErr()
			}
			i--
			return items[i], nil
		}), nil
	}
	m["round"] = func(a []Value, k []Keyword) (Value, error) {
		vals, err := bindKwOnly("round", a, k, []string{"number", "ndigits"})
		if err != nil {
			return nil, err
		}
		if vals[0] == nil {
			return nil, TypeErrorf("round() missing required argument 'number' (pos 1)")
		}
		return roundValue(vals[0], vals[1])
	}
	m["sorted"] = func(a []Value, k []Keyword) (Value, error) {
		if len(a) != 1 {
			return nil, TypeErrorf("sorted expected 1 argument, got %d", len(a))
		}
		items, err := Iterate(a[0])
		if err != nil {
			return nil, err
		}
		var keyFn Value
		reverse := false
		for _, kw := range k {
			switch kw.Name {
			case "key":
				keyFn = kw.Value
			case "reverse":
				b, err := Truth(kw.Value)
				if err != nil {
					return nil, err
				}
				reverse = b
			default:
				return nil, TypeErrorf("'%s' is an invalid keyword argument for sorted()", kw.Name)
			}
		}
		var kf func(Value) (Value, error)
		if keyFn != nil {
			if _, isNone := keyFn.(*noneType); !isNone {
				kf = func(v Value) (Value, error) { return Call(keyFn, []Value{v}, nil) }
			}
		}
		if err := SortValues(items, kf, reverse); err != nil {
			return nil, err
		}
		return NewList(items...), nil
	}
	m["sum"] = func(a []Value, k []Keyword) (Value, error) {
		vals, err := bindKwOnly("sum", a, k, []string{"iterable", "start"})
		if err != nil {
			return nil, err
		}
		if vals[0] == nil {
			return nil, TypeErrorf("sum() missing required argument 'iterable' (pos 1)")
		}
		var acc Value = NewInt(0)
		if vals[1] != nil {
			if s, ok := vals[1].(*Str); ok {
				_ = s
				return nil, TypeErrorf("sum() can't sum strings [use ''.join(seq) instead]")
			}
			acc = vals[1]
		}
		items, err := Iterate(vals[0])
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			acc, err = BinaryOp("+", acc, it)
			if err != nil {
				return nil, err
			}
		}
		return acc, nil
	}
	m["print"] = func(a []Value, k []Keyword) (Value, error) {
		// Output written by a template is discarded.
		return None, nil
	}
	return m
}

func exactArgs(name string, a []Value, k []Keyword, n int) error {
	if len(k) > 0 {
		return TypeErrorf("%s() takes no keyword arguments", name)
	}
	if len(a) != n {
		return TypeErrorf("%s expected %d argument%s, got %d", name, n, pluralS(n), len(a))
	}
	return nil
}

// methOArgs reports the error a builtin taking a single argument raises.
func methOArgs(name string, a []Value, k []Keyword) error {
	if len(k) > 0 {
		return TypeErrorf("%s() takes no keyword arguments", name)
	}
	if len(a) != 1 {
		return TypeErrorf("%s() takes exactly one argument (%d given)", name, len(a))
	}
	return nil
}

func radix(name, prefix string, base int, a []Value, k []Keyword) (Value, error) {
	if err := methOArgs(name, a, k); err != nil {
		return nil, err
	}
	i, ok := asIntBig(a[0])
	if !ok {
		return nil, TypeErrorf("'%s' object cannot be interpreted as an integer", TypeName(a[0]))
	}
	s := absDigits(i, base, false)
	if i.Sign() < 0 {
		return NewStr("-" + prefix + s), nil
	}
	return NewStr(prefix + s), nil
}

func minmax(name string, a []Value, k []Keyword, isMax bool) (Value, error) {
	var keyFn Value
	var def Value
	hasDefault := false
	for _, kw := range k {
		switch kw.Name {
		case "key":
			keyFn = kw.Value
		case "default":
			def = kw.Value
			hasDefault = true
		default:
			return nil, TypeErrorf("'%s' is an invalid keyword argument for %s()", kw.Name, name)
		}
	}
	var items []Value
	if len(a) == 0 {
		return nil, TypeErrorf("%s expected at least 1 argument, got 0", name)
	}
	if len(a) == 1 {
		var err error
		items, err = Iterate(a[0])
		if err != nil {
			return nil, err
		}
	} else {
		items = a
	}
	if len(items) == 0 {
		if hasDefault {
			return def, nil
		}
		return nil, ValueErrorf("%s() iterable argument is empty", name)
	}
	best := items[0]
	bestKey := best
	var err error
	if keyFn != nil {
		if _, isNone := keyFn.(*noneType); !isNone {
			bestKey, err = Call(keyFn, []Value{best}, nil)
			if err != nil {
				return nil, err
			}
		}
	}
	for _, it := range items[1:] {
		key := it
		if keyFn != nil {
			if _, isNone := keyFn.(*noneType); !isNone {
				key, err = Call(keyFn, []Value{it}, nil)
				if err != nil {
					return nil, err
				}
			}
		}
		op := "<"
		if isMax {
			op = ">"
		}
		r, err := Compare(key, bestKey, op)
		if err != nil {
			return nil, err
		}
		b, err := Truth(r)
		if err != nil {
			return nil, err
		}
		if b {
			best = it
			bestKey = key
		}
	}
	return best, nil
}

func roundValue(v Value, nd Value) (Value, error) {
	digits := 0
	hasDigits := false
	if nd != nil {
		if _, isNone := nd.(*noneType); !isNone {
			n, err := ToIndex(nd)
			if err != nil {
				return nil, err
			}
			digits = n
			hasDigits = true
		}
	}
	switch t := v.(type) {
	case *Int:
		if !hasDigits || digits >= 0 {
			return bigToValue(new(big.Int).Set(t.i)), nil
		}
		scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-digits)), nil)
		q := new(big.Int)
		r := new(big.Int)
		q.QuoRem(t.i, scale, r)
		half := new(big.Int).Div(scale, big.NewInt(2))
		ar := new(big.Int).Abs(r)
		cmp := ar.Cmp(half)
		roundUp := cmp > 0 || (cmp == 0 && q.Bit(0) == 1)
		if roundUp {
			if t.i.Sign() < 0 {
				q.Sub(q, big.NewInt(1))
			} else {
				q.Add(q, big.NewInt(1))
			}
		}
		return bigToValue(q.Mul(q, scale)), nil
	case *boolVal:
		return bigToValue(boolBig(t)), nil
	case *Float:
		if !hasDigits {
			r := roundHalfEven(t.f)
			if math.IsInf(r, 0) || math.IsNaN(r) {
				if math.IsNaN(t.f) {
					return nil, ValueErrorf("cannot convert float NaN to integer")
				}
				return nil, OverflowErrorf("cannot convert float infinity to integer")
			}
			bf := new(big.Float).SetFloat64(r)
			i, _ := bf.Int(nil)
			return bigToValue(i), nil
		}
		if math.IsInf(t.f, 0) || math.IsNaN(t.f) {
			return NewFloat(t.f), nil
		}
		return NewFloat(roundFloatDigits(t.f, digits)), nil
	}
	return nil, TypeErrorf("type %s doesn't define __round__ method", TypeName(v))
}

func roundHalfEven(f float64) float64 {
	r := math.Floor(f)
	diff := f - r
	switch {
	case diff > 0.5:
		return r + 1
	case diff < 0.5:
		return r
	}
	if math.Mod(r, 2) == 0 {
		return r
	}
	return r + 1
}

func roundFloatDigits(f float64, digits int) float64 {
	// Use decimal string rounding to match CPython's correctly rounded result.
	s := bigRoundString(f, digits)
	r, err := parseFloatStrict(s)
	if err != nil {
		return f
	}
	return r
}

func bigRoundString(f float64, digits int) string {
	bf := new(big.Float).SetPrec(200).SetFloat64(f)
	neg := bf.Sign() < 0
	if neg {
		bf.Neg(bf)
	}
	scale := new(big.Float).SetPrec(200).SetFloat64(1)
	ten := new(big.Float).SetPrec(200).SetFloat64(10)
	n := digits
	if n >= 0 {
		for i := 0; i < n; i++ {
			scale.Mul(scale, ten)
		}
		bf.Mul(bf, scale)
	} else {
		for i := 0; i < -n; i++ {
			scale.Mul(scale, ten)
		}
		bf.Quo(bf, scale)
	}
	i, acc := bf.Int(nil)
	frac := new(big.Float).SetPrec(200).Sub(bf, new(big.Float).SetPrec(200).SetInt(i))
	half := big.NewFloat(0.5)
	cmp := frac.Cmp(half)
	if cmp > 0 || (cmp == 0 && i.Bit(0) == 1) {
		i.Add(i, big.NewInt(1))
	}
	_ = acc
	out := new(big.Float).SetPrec(200).SetInt(i)
	if n >= 0 {
		out.Quo(out, scale)
	} else {
		out.Mul(out, scale)
	}
	if neg {
		out.Neg(out)
	}
	return out.Text('g', 25)
}

func isInstance(v Value, cls Value) (bool, error) {
	switch t := cls.(type) {
	case *Type:
		vt := TypeOf(v)
		if vt.IsSubtype(t) {
			return true, nil
		}
		if e, ok := v.(*Exc); ok {
			return e.cls.IsSubtype(t), nil
		}
		return false, nil
	case *Tuple:
		for _, it := range t.items {
			ok, err := isInstance(v, it)
			if err != nil {
				return false, err
			}
			if ok {
				return true, nil
			}
		}
		return false, nil
	}
	return false, TypeErrorf("isinstance() arg 2 must be a type, a tuple of types, or a union")
}

func isSubclassOf(cls *Type, other Value) (bool, error) {
	switch t := other.(type) {
	case *Type:
		return cls.IsSubtype(t), nil
	case *Tuple:
		for _, it := range t.items {
			ok, err := isSubclassOf(cls, it)
			if err != nil {
				return false, err
			}
			if ok {
				return true, nil
			}
		}
		return false, nil
	}
	return false, TypeErrorf("issubclass() arg 2 must be a class, a tuple of classes, or a union")
}

// unusedUnicode keeps the unicode import in use for case helpers.
var _ = unicode.IsLetter
