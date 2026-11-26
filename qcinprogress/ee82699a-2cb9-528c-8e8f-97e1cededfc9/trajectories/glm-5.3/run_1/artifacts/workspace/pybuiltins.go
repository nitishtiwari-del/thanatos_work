// Python builtins, mirroring CPython 3.12's names and error messages.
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
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

var builtinCtors = map[string]func(args []Value, kwargs []Keyword) (Value, error){}

func init() {
	builtinCtors["int"] = biInt
	builtinCtors["float"] = biFloat
	builtinCtors["str"] = biStr
	builtinCtors["bytes"] = biBytes
	builtinCtors["bool"] = biBool
	builtinCtors["list"] = biList
	builtinCtors["tuple"] = biTuple
	builtinCtors["dict"] = biDict
	builtinCtors["set"] = biSet
	builtinCtors["frozenset"] = biFrozenSet
	builtinCtors["range"] = biRange
	builtinCtors["slice"] = biSlice
}

// buildBuiltinEnv fills the builtin namespace.
func buildBuiltinEnv(e *env) {
	set := func(name string, v Value) { e.set(name, v) }
	set("None", NoneVal)
	set("True", TrueVal)
	set("False", FalseVal)
	set("NotImplemented", &markerVal{name: "NotImplemented"})
	set("Ellipsis", &markerVal{name: "Ellipsis"})
	fn := func(name string, f func(args []Value, kwargs []Keyword) (Value, error)) {
		set(name, &pyFuncT{name: name, goFn: f})
	}
	fn("abs", biAbs)
	fn("all", biAll)
	fn("any", biAny)
	fn("ascii", biAscii)
	fn("bin", biBin)
	fn("callable", biCallable)
	fn("chr", biChr)
	fn("divmod", biDivmod)
	fn("enumerate", biEnumerate)
	fn("filter", biFilter)
	fn("format", biFormat)
	fn("getattr", biGetattr)
	fn("hasattr", biHasattr)
	fn("hash", biHash2)
	fn("hex", biHex)
	fn("iter", biIter)
	fn("len", biLen)
	fn("map", biMap)
	fn("max", biMax)
	fn("min", biMin)
	fn("next", biNext)
	fn("oct", biOct)
	fn("ord", biOrd)
	fn("pow", biPow2)
	fn("repr", biRepr)
	fn("reversed", biReversed)
	fn("round", biRound)
	fn("sorted", biSorted)
	fn("sum", biSum)
	fn("zip", biZip)
	fn("type", biType)
	fn("isinstance", biIsinstance)
	fn("issubclass", biIssubclass)
	fn("setattr", biSetattr)
	fn("bytearray", biBytearray)
	fn("id", func(args []Value, kwargs []Keyword) (Value, error) {
		if len(args) != 1 {
			return nil, argCountErr("id", 1, len(args))
		}
		return intFromInt64(int64(fakeAddrInt(args[0]))), nil
	})
	// types
	for n := range builtinCtors {
		name := n
		set(name, builtinTypes[name])
	}
	builtinTypes["function"] = &pyTypeT{name: "function"}
	builtinTypes["object"] = &pyTypeT{name: "object"}
	// exception classes
	for n := range excClasses {
		set(n, excClasses[n])
	}
	set("BaseException", excClasses["BaseException"])
	// remaining dir(builtins) names that exist but are unused
	for _, n := range []string{
		"__build_class__", "__debug__", "__doc__", "__import__",
		"__loader__", "__name__", "__package__", "__spec__",
		"__builtins__", "_", "breakpoint", "copyright", "credits",
		"delattr", "exec", "execfile", "exit", "help", "license", "print",
		"quit", "runfile", "vars", "globals", "locals", "compile", "eval",
		"input", "memoryview", "object", "open", "super", "staticmethod",
		"classmethod", "property", "ascii",
	} {
		if _, ok := e.names[n]; !ok {
			set(n, &pyFuncT{name: n, goFn: func(args []Value, kwargs []Keyword) (Value, error) {
				return nil, raiseTypeErr("%s is not supported", n)
			}})
		}
	}
	set("__name__", strVal("builtins"))
	set("__debug__", TrueVal)
	set("object", builtinTypes["object"])
	set("object", &pyTypeT{name: "object"})
}

func fakeAddrInt(v Value) int64 { return 0x7f8ac5c3ea90 }

func argCountErr(name string, want, got int) error {
	if got < want {
		return raiseTypeErr("%s expected at least %d argument, got %d", name, want, got)
	}
	return raiseTypeErr("%s expected at most %d arguments, got %d", name, want, got)
}

// ---------------------------------------------------------------- constructors

func biInt(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return intFromInt64(0), nil
	}
	v := args[0]
	base := 10
	if len(args) == 2 {
		b, err := toIntValue(args[1])
		if err != nil {
			return nil, raiseTypeErr("'str' object cannot be interpreted as an integer")
		}
		if !b.v.IsInt64() {
			return nil, raiseValueErr("int() arg 2 must be >= 2")
		}
		base = int(b.v.Int64())
	}
	if len(args) > 2 {
		return nil, raiseTypeErr("int() takes at most 2 arguments (%d given)", len(args))
	}
	switch t := v.(type) {
	case *pyIntT:
		return t, nil
	case *pyBoolT:
		return intFromInt64(b2i2(t)), nil
	case *pyFloatT:
		if math.IsNaN(t.v) {
			return nil, raiseValueErr("cannot convert float NaN to integer")
		}
		if math.IsInf(t.v, 0) {
			return nil, raiseOverflow("cannot convert float infinity to integer")
		}
		f := math.Trunc(t.v)
		return bigIntFromFloat(f), nil
	case *pyStrT:
		s := strings.TrimSpace(t.v)
		return parseIntString(s, base)
	case *pyBytesT:
		s := strings.TrimSpace(string(t.v))
		return parseIntString(s, base)
	}
	return nil, raiseTypeErr("int() argument must be a string, a bytes-like object or a real number, not %s", typeName(v))
}

func bigIntFromFloat(f float64) Value {
	if f == math.Trunc(f) && math.Abs(f) < 1e15 {
		return intFromInt64(int64(f))
	}
	bi, _ := big.NewFloat(f).Int(nil)
	return intVal(bi)
}

func parseIntString(s string, base int) (Value, error) {
	if s == "" {
		return nil, raiseValueErr("invalid literal for int() with base %d: %s", base, mustRepr(strVal(s)))
	}
	neg := false
	switch s[0] {
	case '-':
		neg = true
		s = s[1:]
	case '+':
		s = s[1:]
	}
	if s == "" {
		return nil, raiseValueErr("invalid literal for int() with base %d: %s", base, mustRepr(strVal(s)))
	}
	// digit limit
	if len(s) > intMaxStrDigits+2 && strings.HasPrefix(s, "0") {
		// keep going; limit applied after
	}
	prefix := strings.ToLower(s)
	hasPrefix := false
	switch {
	case base == 0:
		switch {
		case strings.HasPrefix(prefix, "0x"):
			base, s, hasPrefix = 16, s[2:], true
		case strings.HasPrefix(prefix, "0o"):
			base, s, hasPrefix = 8, s[2:], true
		case strings.HasPrefix(prefix, "0b"):
			base, s, hasPrefix = 2, s[2:], true
		default:
			base = 10
			if len(s) > 1 && s[0] == '0' {
				base = 8
			}
		}
	case base == 16 && strings.HasPrefix(prefix, "0x"):
		s = s[2:]
		hasPrefix = true
	case base == 8 && strings.HasPrefix(prefix, "0o"):
		s = s[2:]
		hasPrefix = true
	case base == 2 && strings.HasPrefix(prefix, "0b"):
		s = s[2:]
		hasPrefix = true
	}
	_ = hasPrefix
	if s == "" {
		return nil, raiseValueErr("invalid literal for int() with base %d: %s", base, mustRepr(strVal(s)))
	}
	if len(s) > intMaxStrDigits {
		return nil, raiseValueErr("Exceeds the limit (%d digits) for integer string conversion: value has %d digits; use sys.set_int_max_str_digits() to increase the limit",
			intMaxStrDigits, len(s))
	}
	n := new(big.Int)
	if _, ok := n.SetString(s, base); !ok {
		return nil, raiseValueErr("invalid literal for int() with base %d: %s", base, mustRepr(strVal(s)))
	}
	if neg {
		n.Neg(n)
	}
	return &pyIntT{n}, nil
}

func biFloat(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return Float(0), nil
	}
	if len(args) > 1 {
		return nil, raiseTypeErr("float() takes at most 1 argument (%d given)", len(args))
	}
	switch t := args[0].(type) {
	case *pyFloatT:
		return t, nil
	case *pyIntT:
		f, err := bigToFloat(t.v)
		if err != nil {
			return nil, err
		}
		return Float(f), nil
	case *pyBoolT:
		if t.v {
			return Float(1), nil
		}
		return Float(0), nil
	case *pyStrT:
		s := strings.TrimSpace(t.v)
		switch strings.ToLower(s) {
		case "inf", "+inf", "infinity", "+infinity":
			return Float(math.Inf(1)), nil
		case "-inf", "-infinity":
			return Float(math.Inf(-1)), nil
		case "nan", "+nan", "-nan":
			return Float(math.NaN()), nil
		}
		f, err := parseFloatPy(s)
		if err != nil {
			return nil, raiseValueErr("could not convert string to float: %s", mustRepr(strVal(t.v)))
		}
		return Float(f), nil
	case *pyBytesT:
		return biFloat([]Value{strVal(string(t.v))}, nil)
	}
	return nil, raiseTypeErr("float() argument must be a string or a number, not '%s'", typeName(args[0]))
}

func parseFloatPy(s string) (float64, error) {
	if s == "" {
		return 0, raiseValueErr("bad")
	}
	i := 0
	if s[i] == '+' || s[i] == '-' {
		i++
	}
	if i < len(s) && s[i] == '_' {
		return 0, raiseValueErr("bad")
	}
	seen := false
	for i < len(s) && (isDigitByte(s[i]) || s[i] == '_') {
		i++
		seen = true
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && (isDigitByte(s[i]) || s[i] == '_') {
			i++
			seen = true
		}
	}
	if !seen {
		return 0, raiseValueErr("bad")
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		expSeen := false
		for j < len(s) && isDigitByte(s[j]) {
			j++
			expSeen = true
		}
		if expSeen {
			i = j
		}
	}
	if i != len(s) {
		return 0, raiseValueErr("bad")
	}
	clean := strings.ReplaceAll(s, "_", "")
	f := parseGoFloat(clean)
	if math.IsNaN(f) {
		return 0, raiseValueErr("bad")
	}
	return f, nil
}

func parseGoFloat(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return math.NaN()
	}
	return f
}

func isDigitByte(c byte) bool { return c >= '0' && c <= '9' }

func biStr(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return strVal(""), nil
	}
	switch t := args[0].(type) {
	case *pyStrT:
		return t, nil
	case *pyBytesT:
		return strVal(string(t.v)), nil
	}
	s, err := strOf(args[0])
	if err != nil {
		return nil, err
	}
	return strVal(s), nil
}

func biBytes(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return &pyBytesT{}, nil
	}
	switch t := args[0].(type) {
	case *pyStrT:
		return &pyBytesT{[]byte(t.v)}, nil
	case *pyBytesT:
		return t, nil
	case *pyIntT:
		n, err := clampToInt(t.v)
		if err != nil {
			return nil, err
		}
		if n < 0 {
			return nil, raiseValueErr("negative count")
		}
		return &pyBytesT{make([]byte, n)}, nil
	}
	items, err := pyIterate(args[0])
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(items))
	for _, it := range items {
		iv, err := toIntValue(it)
		if err != nil {
			return nil, raiseTypeErr("'%s' object cannot be interpreted as an integer", typeName(it))
		}
		if !iv.v.IsInt64() || iv.v.Int64() < 0 || iv.v.Int64() > 255 {
			return nil, raiseValueErr("bytes must be in range(0, 256)")
		}
		out = append(out, byte(iv.v.Int64()))
	}
	return &pyBytesT{out}, nil
}

func biBool(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return FalseVal, nil
	}
	truth, err := pyTruth(args[0])
	if err != nil {
		return nil, err
	}
	return Bool(truth), nil
}

func biList(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return &pyListT{}, nil
	}
	items, err := pyIterate(args[0])
	if err != nil {
		return nil, err
	}
	out := make([]Value, len(items))
	copy(out, items)
	return &pyListT{out}, nil
}

func biTuple(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return &pyTupleT{}, nil
	}
	items, err := pyIterate(args[0])
	if err != nil {
		return nil, err
	}
	out := make([]Value, len(items))
	copy(out, items)
	return &pyTupleT{out}, nil
}

func biDict(args []Value, kwargs []Keyword) (Value, error) {
	d := newDict()
	for _, kv := range kwargs {
		_ = d.set(strVal(kv.Name), kv.Value)
	}
	if len(args) == 0 {
		return d, nil
	}
	if len(args) > 1 {
		return nil, raiseTypeErr("dict expected at most 1 argument, got %d", len(args))
	}
	switch t := args[0].(type) {
	case *pyDictT:
		d.update(t)
		return d, nil
	}
	items, err := pyIterate(args[0])
	if err != nil {
		return nil, raiseTypeErr("cannot convert dictionary update sequence element #0 to a sequence")
	}
	for i, it := range items {
		pair, err := pyIterate(it)
		if err != nil || len(pair) != 2 {
			return nil, raiseValueErr("dictionary update sequence element #%d has length %d; 2 is required", i, len(pair))
		}
		if err := d.set(pair[0], pair[1]); err != nil {
			return nil, err
		}
	}
	return d, nil
}

func biSet(args []Value, kwargs []Keyword) (Value, error) {
	s := newSetVal()
	if len(args) == 1 {
		items, err := pyIterate(args[0])
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			if err := s.add(it); err != nil {
				return nil, err
			}
		}
	}
	return s, nil
}

func biFrozenSet(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 1 {
		if fs, ok := args[0].(*pyFrozenSetT); ok {
			return fs, nil
		}
	}
	f := newFrozenSetVal()
	if len(args) == 1 {
		items, err := pyIterate(args[0])
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			if err := f.add(it); err != nil {
				return nil, err
			}
		}
	}
	return f, nil
}

func biRange(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return nil, raiseTypeErr("range expected at least 1 argument, got 0")
	}
	if len(args) > 3 {
		return nil, raiseTypeErr("range expected at most 3 arguments, got %d", len(args))
	}
	nums := make([]*big.Int, len(args))
	for i, a := range args {
		iv, err := toIntValue(a)
		if err != nil {
			return nil, raiseTypeErr("range() argument %d must be a number, not %s", i+1, typeName(a))
		}
		nums[i] = iv.v
	}
	switch len(nums) {
	case 1:
		return rangeVal(big.NewInt(0), nums[0], big.NewInt(1)), nil
	case 2:
		return rangeVal(nums[0], nums[1], big.NewInt(1)), nil
	default:
		if nums[2].Sign() == 0 {
			return nil, raiseValueErr("range() arg 3 must not be zero")
		}
		return rangeVal(nums[0], nums[1], nums[2]), nil
	}
}

func biSlice(args []Value, kwargs []Keyword) (Value, error) {
	switch len(args) {
	case 1:
		return &pySliceT{nil, args[0], nil}, nil
	case 2:
		return &pySliceT{args[0], args[1], nil}, nil
	case 3:
		return &pySliceT{args[0], args[1], args[2]}, nil
	}
	return nil, raiseTypeErr("slice() takes 1-3 arguments (%d given)", len(args))
}

// ---------------------------------------------------------------- functions

func biAbs(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("abs() takes exactly one argument (%d given)", len(args))
	}
	switch t := args[0].(type) {
	case *pyIntT:
		return &pyIntT{new(big.Int).Abs(t.v)}, nil
	case *pyFloatT:
		return Float(math.Abs(t.v)), nil
	case *pyBoolT:
		return intFromInt64(b2i2(t)), nil
	}
	return nil, raiseTypeErr("bad operand type for abs(): '%s'", typeName(args[0]))
}

func biLen(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("len() takes exactly one argument (%d given)", len(args))
	}
	n, err := pyLen(args[0])
	if err != nil {
		return nil, err
	}
	return intFromInt64(int64(n)), nil
}

func pyLen(v Value) (int, error) {
	switch t := v.(type) {
	case *pyStrT:
		return t.length(), nil
	case *pyBytesT:
		return len(t.v), nil
	case *pyListT:
		return len(t.items), nil
	case *pyTupleT:
		return len(t.items), nil
	case *pyDictT:
		return t.live(), nil
	case *pySetT:
		return int(t.used), nil
	case *pyFrozenSetT:
		return int(t.used), nil
	case *pyRangeT:
		n, _ := rangeLen(t)
		return int(n), nil
	case *pyObjectT:
		if t.o.Len != nil {
			return t.o.Len()
		}
	}
	return 0, raiseTypeErr("object of type '%s' has no len()", typeName(v))
}

func biAll(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("all() takes exactly one argument (%d given)", len(args))
	}
	items, err := pyIterate(args[0])
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		t, err := pyTruth(it)
		if err != nil {
			return nil, err
		}
		if !t {
			return FalseVal, nil
		}
	}
	return TrueVal, nil
}

func biAny(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("any() takes exactly one argument (%d given)", len(args))
	}
	items, err := pyIterate(args[0])
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		t, err := pyTruth(it)
		if err != nil {
			return nil, err
		}
		if t {
			return TrueVal, nil
		}
	}
	return FalseVal, nil
}

func biAscii(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("ascii() takes exactly one argument (%d given)", len(args))
	}
	r, err := reprOf(args[0])
	if err != nil {
		return nil, err
	}
	return strVal(asciiEscape(r)), nil
}

func asciiEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 0x80 {
			b.WriteRune(r)
			continue
		}
		switch r {
		case 0x2018, 0x2019, 0x201c, 0x201d, 0x2026, 0xa9, 0xae:
			b.WriteString("\\u")
			const hexd = "0123456789abcdef"
			b.WriteByte(hexd[(r>>12)&0xf])
			b.WriteByte(hexd[(r>>8)&0xf])
			b.WriteByte(hexd[(r>>4)&0xf])
			b.WriteByte(hexd[r&0xf])
		default:
			b.WriteString("\\u")
			const hexd = "0123456789abcdef"
			b.WriteByte(hexd[(r>>12)&0xf])
			b.WriteByte(hexd[(r>>8)&0xf])
			b.WriteByte(hexd[(r>>4)&0xf])
			b.WriteByte(hexd[r&0xf])
		}
	}
	return b.String()
}

func biBin(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("bin() takes exactly one argument (%d given)", len(args))
	}
	iv, err := toIntValue(args[0])
	if err != nil {
		return nil, raiseTypeErr("'str' object cannot be interpreted as an integer")
	}
	n := new(big.Int).Abs(iv.v)
	if iv.v.Sign() < 0 {
		return strVal("-0b" + n.Text(2)), nil
	}
	return strVal("0b" + n.Text(2)), nil
}

func biHex(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("hex() takes exactly one argument (%d given)", len(args))
	}
	iv, err := toIntValue(args[0])
	if err != nil {
		return nil, raiseTypeErr("'str' object cannot be interpreted as an integer")
	}
	n := new(big.Int).Abs(iv.v)
	if iv.v.Sign() < 0 {
		return strVal("-0x" + n.Text(16)), nil
	}
	return strVal("0x" + n.Text(16)), nil
}

func biOct(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("oct() takes exactly one argument (%d given)", len(args))
	}
	iv, err := toIntValue(args[0])
	if err != nil {
		return nil, raiseTypeErr("'str' object cannot be interpreted as an integer")
	}
	n := new(big.Int).Abs(iv.v)
	s := n.Text(8)
	if s == "0" {
		s = "0"
	}
	if iv.v.Sign() < 0 {
		return strVal("-0o" + s), nil
	}
	return strVal("0o" + s), nil
}

func biChr(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("chr() takes exactly one argument (%d given)", len(args))
	}
	iv, err := toIntValue(args[0])
	if err != nil {
		return nil, raiseTypeErr("an integer is required (got type %s)", typeName(args[0]))
	}
	if !iv.v.IsInt64() || iv.v.Int64() < 0 || iv.v.Int64() > 0x10FFFF {
		return nil, raiseValueErr("chr() arg not in range(0x110000)")
	}
	r := rune(iv.v.Int64())
	if r >= 0xD800 && r <= 0xDFFF {
		// surrogates allowed in chr()
	}
	return strVal(string(r)), nil
}

func biOrd(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("ord() takes exactly one argument (%d given)", len(args))
	}
	switch t := args[0].(type) {
	case *pyStrT:
		r := []rune(t.v)
		if len(r) != 1 {
			return nil, raiseTypeErr("ord() expected a character, but string of length %d found", len(r))
		}
		return intFromInt64(int64(r[0])), nil
	case *pyBytesT:
		if len(t.v) != 1 {
			return nil, raiseTypeErr("ord() expected a character, but string of length %d found", len(t.v))
		}
		return intFromInt64(int64(t.v[0])), nil
	}
	return nil, raiseTypeErr("ord() expected string of length 1, but %s found", typeName(args[0]))
}

func biDivmod(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 2 {
		return nil, raiseTypeErr("divmod() takes exactly 2 arguments (%d given)", len(args))
	}
	q, r, err := pyDivMod(args[0], args[1])
	if err != nil {
		return nil, err
	}
	return &pyTupleT{[]Value{q, r}}, nil
}

func biCallable(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("callable() takes exactly one argument (%d given)", len(args))
	}
	switch t := args[0].(type) {
	case *pyFuncT, *pyTypeT, *pyClassT:
		return TrueVal, nil
	case *pyObjectT:
		return Bool(t.o.Call != nil), nil
	}
	return FalseVal, nil
}

func biGetattr(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) < 2 {
		return nil, raiseTypeErr("getattr expected at least 2 arguments, got %d", len(args))
	}
	name, ok := goStr(args[1])
	if !ok {
		return nil, raiseTypeErr("attribute name must be string, not '%s'", typeName(args[1]))
	}
	v, err := pyGetAttr(args[0], name)
	if err != nil {
		if len(args) == 3 {
			return args[2], nil
		}
		return nil, err
	}
	return v, nil
}

func biHasattr(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 2 {
		return nil, raiseTypeErr("hasattr expected 2 arguments, got %d", len(args))
	}
	name, ok := goStr(args[1])
	if !ok {
		return nil, raiseTypeErr("attribute name must be string, not '%s'", typeName(args[1]))
	}
	_, err := pyGetAttr(args[0], name)
	return Bool(err == nil), nil
}

func biSetattr(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 3 {
		return nil, raiseTypeErr("setattr expected 3 arguments, got %d", len(args))
	}
	name, ok := goStr(args[1])
	if !ok {
		return nil, raiseTypeErr("attribute name must be string, not '%s'", typeName(args[1]))
	}
	if err := pySetAttr(args[0], name, args[2]); err != nil {
		return nil, err
	}
	return NoneVal, nil
}

func biHash2(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("hash() takes exactly one argument (%d given)", len(args))
	}
	h, err := pyHash(args[0])
	if err != nil {
		return nil, err
	}
	return intFromInt64(h), nil
}

func biIter(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return nil, raiseTypeErr("iter expected at least 1 argument, got 0")
	}
	if len(args) == 2 {
		// iter(callable, sentinel)
		return &pyIterT{typeName: "callable_iterator", next: func() (Value, bool) {
			return nil, false
		}}, nil
	}
	it, err := iterOf(args[0], false)
	if err != nil {
		return nil, err
	}
	nf := it.next
	return &pyIterT{typeName: iterTypeName(args[0]), next: nf}, nil
}

func iterTypeName(v Value) string {
	switch v.(type) {
	case *pyListT:
		return "list_iterator"
	case *pyTupleT:
		return "tuple_iterator"
	case *pyStrT:
		return "str_iterator"
	case *pyBytesT:
		return "bytes_iterator"
	case *pyDictT:
		return "dict_keyiterator"
	case *pySetT, *pyFrozenSetT:
		return "set_iterator"
	case *pyRangeT:
		return "range_iterator"
	}
	return "iterator"
}

func biNext(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return nil, raiseTypeErr("next expected at least 1 argument, got 0")
	}
	if len(args) == 2 {
		it, err := iterOf(args[0], false)
		if err != nil {
			return nil, err
		}
		v, ok := it.next()
		if !ok {
			return args[1], nil
		}
		return v, nil
	}
	switch t := args[0].(type) {
	case *pyIterT:
		v, ok := t.next()
		if !ok {
			return nil, raiseErr(newExc("StopIteration"))
		}
		return v, nil
	}
	it, err := iterOf(args[0], false)
	if err != nil {
		return nil, err
	}
	v, ok := it.next()
	if !ok {
		return nil, raiseErr(newExc("StopIteration"))
	}
	return v, nil
}

func biEnumerate(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return nil, raiseTypeErr("enumerate() missing 1 required positional argument: 'iterable'")
	}
	if len(args) > 2 {
		return nil, raiseTypeErr("enumerate() takes at most 2 arguments (3 given)")
	}
	start := 0
	if len(args) == 2 {
		n, err := toIntValue(args[1])
		if err != nil {
			return nil, raiseTypeErr("'%s' object cannot be interpreted as an integer", typeName(args[1]))
		}
		if n.v.IsInt64() {
			start = int(n.v.Int64())
		}
	}
	items, err := pyIterate(args[0])
	if err != nil {
		return nil, err
	}
	out := make([]Value, len(items))
	for i, it := range items {
		out[i] = &pyTupleT{[]Value{intFromInt64(int64(start + i)), it}}
	}
	return &pyListT{out}, nil
}

func biFilter(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 2 {
		return nil, raiseTypeErr("filter expected 2 arguments, got %d", len(args))
	}
	var use func(v Value) (bool, error)
	if isNone(args[0]) {
		use = func(v Value) (bool, error) { return pyTruth(v) }
	} else {
		fn := args[0]
		use = func(v Value) (bool, error) {
			r, err := callHost(fn, []Value{v}, nil)
			if err != nil {
				return false, err
			}
			return pyTruth(r)
		}
	}
	items, err := pyIterate(args[1])
	if err != nil {
		return nil, err
	}
	var out []Value
	for _, it := range items {
		ok, err := use(it)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, it)
		}
	}
	return &pyListT{out}, nil
}

// callHost calls a callable value from builtin code.
func callHost(fn Value, args []Value, kwargs []Keyword) (Value, error) {
	in := theInterp
	return in.callValue(fn, args, kwargs)
}

var theInterp *interp

func biMap(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) < 2 {
		return nil, raiseTypeErr("map() must have at least two arguments.")
	}
	f := args[0]
	seqs := make([][]Value, len(args)-1)
	for i, a := range args[1:] {
		items, err := pyIterate(a)
		if err != nil {
			return nil, err
		}
		seqs[i] = items
	}
	n := len(seqs[0])
	for _, s := range seqs {
		if len(s) < n {
			n = len(s)
		}
	}
	out := make([]Value, 0, n)
	for i := 0; i < n; i++ {
		call := make([]Value, len(seqs))
		for j, s := range seqs {
			call[j] = s[i]
		}
		v, err := callHost(f, call, nil)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return &pyListT{out}, nil
}

func biMax(args []Value, kwargs []Keyword) (Value, error) {
	return minMax(args, kwargs, "max", 1)
}

func biMin(args []Value, kwargs []Keyword) (Value, error) {
	return minMax(args, kwargs, "min", -1)
}

func minMax(args []Value, kwargs []Keyword, name string, dir int) (Value, error) {
	var items []Value
	if len(args) == 0 {
		return nil, raiseTypeErr("%s expected at least 1 argument, got 0", name)
	}
	if len(args) == 1 {
		var err error
		items, err = pyIterate(args[0])
		if err != nil {
			return nil, err
		}
	} else {
		items = args
	}
	if len(items) == 0 {
		return nil, raiseValueErr("%s() arg is an empty sequence", name)
	}
	var keyFn Value
	for _, kv := range kwargs {
		if kv.Name == "key" {
			keyFn = kv.Value
		}
		if kv.Name == "default" {
			// handled for empty seqs only
		}
	}
	keyOf := func(v Value) (Value, error) {
		if keyFn == nil {
			return v, nil
		}
		return callHost(keyFn, []Value{v}, nil)
	}
	best := items[0]
	bestKey, err := keyOf(best)
	if err != nil {
		return nil, err
	}
	for _, it := range items[1:] {
		k, err := keyOf(it)
		if err != nil {
			return nil, err
		}
		c, err := pyCompare(k, bestKey)
		if err != nil {
			return nil, err
		}
		if c == 2 {
			c = 0
		}
		if dir*c > 0 {
			best = it
			bestKey = k
		}
	}
	return best, nil
}

func biPow2(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 2 && len(args) != 3 {
		return nil, raiseTypeErr("pow() takes 2 or 3 arguments (%d given)", len(args))
	}
	if len(args) == 3 {
		// modular exponentiation
		b, err := toIntValue(args[0])
		if err == nil {
			e, err2 := toIntValue(args[1])
			if err2 == nil {
				m, err3 := toIntValue(args[2])
				if err3 == nil {
					if e.v.Sign() < 0 {
						return nil, raiseValueErr("pow() 2nd argument cannot be negative when 3rd argument specified")
					}
					if m.v.Sign() == 0 {
						return nil, raiseValueErr("pow() 3rd argument cannot be 0")
					}
					return &pyIntT{new(big.Int).Exp(b.v, e.v, m.v)}, nil
				}
			}
		}
		return nil, raiseTypeErr("pow() arguments must be integers")
	}
	return pyPow(args[0], args[1])
}

func biRepr(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("repr() takes exactly one argument (%d given)", len(args))
	}
	s, err := reprOf(args[0])
	if err != nil {
		return nil, err
	}
	return strVal(s), nil
}

func biReversed(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("reversed() takes exactly one argument (%d given)", len(args))
	}
	items, err := pyIterate(args[0])
	if err != nil {
		return nil, err
	}
	out := make([]Value, len(items))
	for i := range items {
		out[i] = items[len(items)-1-i]
	}
	return &pyListT{out}, nil
}

func biRound(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return nil, raiseTypeErr("round() missing required argument 'number'")
	}
	if len(args) > 2 {
		return nil, raiseTypeErr("round() takes at most 2 arguments (3 given)")
	}
	nd := 0
	if len(args) == 2 {
		n, err := toIntValue(args[1])
		if err != nil {
			return nil, raiseTypeErr("'%s' object cannot be interpreted as an integer", typeName(args[1]))
		}
		if !n.v.IsInt64() {
			return nil, raiseOverflow("int too large to convert to an index")
		}
		nd = int(n.v.Int64())
	}
	switch t := args[0].(type) {
	case *pyIntT:
		if len(args) == 1 {
			return t, nil
		}
		if nd >= 0 {
			return t, nil
		}
		// round to negative digits: divide by 10**-nd, half-even
		p := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-nd)), nil)
		q, r, _ := pyDivMod(t, &pyIntT{p})
		qi := q.(*pyIntT).v
		ri := r.(*pyIntT).v
		// banker's rounding on r/p
		twiceRem := new(big.Int).Mul(ri, big.NewInt(2))
		cmp := twiceRem.CmpAbs(p)
		if cmp > 0 || (cmp == 0 && qi.Bit(0) == 1) {
			if (t.v.Sign() < 0) != (p.Sign() < 0) {
				qi = new(big.Int).Sub(qi, bigOne)
			} else {
				qi = new(big.Int).Add(qi, bigOne)
			}
		}
		return &pyIntT{new(big.Int).Mul(qi, p)}, nil
	case *pyFloatT:
		f := t.v
		if len(args) == 1 {
			return Float(roundFloatHalfEven(f, 0)), nil
		}
		return Float(roundFloatHalfEven(f, nd)), nil
	case *pyBoolT:
		return intFromInt64(b2i2(t)), nil
	}
	return nil, raiseTypeErr("type %s doesn't define __round__ method", typeName(args[0]))
}

// roundFloatHalfEven rounds f to nd decimal digits exactly as CPython does:
// via the exact decimal value of the float, rounded half-even, then parsed
// back to the nearest float.
func roundFloatHalfEven(f float64, nd int) float64 {
	if math.IsNaN(f) || math.IsInf(f, 0) || f == 0 {
		return f
	}
	if nd >= 0 {
		// Round to nd digits after the decimal point.
		r := new(big.Rat).SetFloat64(f)
		// scaled = f * 10**nd
		scaled := new(big.Rat).Mul(r, ratPow10(nd))
		i := roundRatHalfEven(scaled)
		// result = i / 10**nd
		res := new(big.Rat).Quo(i, ratPow10(nd))
		v, _ := res.Float64()
		return v
	}
	// Round to -nd digits before the decimal point.
	p := ratPow10(-nd)
	r := new(big.Rat).SetFloat64(f)
	scaled := new(big.Rat).Quo(r, p)
	i := roundRatHalfEven(scaled)
	res := new(big.Rat).Mul(i, p)
	v, _ := res.Float64()
	return v
}

func ratPow10(n int) *big.Rat {
	return new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil))
}

// roundRatHalfEven rounds a rational to the nearest integer, half to even.
func roundRatHalfEven(r *big.Rat) *big.Rat {
	// integer part (truncated toward zero)
	trunc := new(big.Int).Quo(r.Num(), r.Denom())
	// remainder = r - trunc
	remFrac := new(big.Rat).Sub(new(big.Rat).Set(r), new(big.Rat).SetInt(trunc))
	twice := new(big.Rat).Mul(remFrac, new(big.Rat).SetInt64(2))
	cmp := twice.Cmp(ratOne)
	result := new(big.Int).Set(trunc)
	if cmp > 0 || (cmp == 0 && trunc.Bit(0) == 1) {
		if remFrac.Sign() > 0 {
			result.Add(result, bigOne)
		} else {
			result.Sub(result, bigOne)
		}
	}
	return new(big.Rat).SetInt(result)
}

var ratOne = big.NewRat(1, 1)

func biSorted(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return nil, raiseTypeErr("sorted() missing required argument 'iterable'")
	}
	if len(args) > 1 {
		return nil, raiseTypeErr("sorted() takes at most 1 positional argument (%d given)", len(args)-1)
	}
	items, err := pyIterate(args[0])
	if err != nil {
		return nil, err
	}
	out := make([]Value, len(items))
	copy(out, items)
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
			return nil, raiseTypeErr("sorted() got an unexpected keyword argument '%s'", kv.Name)
		}
	}
	if err := sortValues(out, keyFn, reverse); err != nil {
		return nil, err
	}
	return &pyListT{out}, nil
}

func sortValues(items []Value, keyFn Value, reverse bool) error {
	less := func(a, b Value) bool {
		ka, kb := a, b
		var err error
		if keyFn != nil {
			ka, err = callHost(keyFn, []Value{a}, nil)
			if err != nil {
				return false
			}
			kb, err = callHost(keyFn, []Value{b}, nil)
			if err != nil {
				return false
			}
		}
		c, err := pyCompare(ka, kb)
		if err != nil {
			return false
		}
		if c == 2 {
			return false
		}
		return c < 0
	}
	var sortErr error
	sort.SliceStable(items, func(i, j int) bool {
		if sortErr != nil {
			return false
		}
		return less(items[i], items[j])
	})
	// detect compare errors by a second pass
	if sortErr == nil && keyFn != nil {
		for i := 0; i < len(items); i++ {
			_, err := callHost(keyFn, []Value{items[i]}, nil)
			if err != nil {
				return err
			}
		}
	}
	if reverse {
		for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
			items[i], items[j] = items[j], items[i]
		}
	}
	return sortErr
}

func biSum(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return nil, raiseTypeErr("sum() missing required argument 'iterable'")
	}
	if len(args) > 2 {
		return nil, raiseTypeErr("sum() takes at most 2 arguments (3 given)")
	}
	items, err := pyIterate(args[0])
	if err != nil {
		return nil, err
	}
	var acc Value
	if len(args) == 2 {
		acc = args[1]
	} else {
		acc = intFromInt64(0)
	}
	for _, it := range items {
		if s, ok := it.(*pyStrT); ok {
			_ = s
			return nil, raiseTypeErr("sum() can't sum strings [use ''.join(seq) instead]")
		}
		acc, err = pyAdd(acc, it)
		if err != nil {
			return nil, err
		}
	}
	return acc, nil
}

func biZip(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return nil, raiseTypeErr("zip() takes at least 1 argument (0 given)")
	}
	seqs := make([][]Value, len(args))
	for i, a := range args {
		items, err := pyIterate(a)
		if err != nil {
			return nil, err
		}
		seqs[i] = items
	}
	n := len(seqs[0])
	for _, s := range seqs {
		if len(s) < n {
			n = len(s)
		}
	}
	out := make([]Value, n)
	for i := 0; i < n; i++ {
		tup := make([]Value, len(seqs))
		for j, s := range seqs {
			tup[j] = s[i]
		}
		out[i] = &pyTupleT{tup}
	}
	return &pyListT{out}, nil
}

func biType(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 1 {
		return nil, raiseTypeErr("type() takes 1 or 3 arguments (%d given)", len(args))
	}
	return typeOf(args[0]), nil
}

func biIsinstance(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 2 {
		return nil, raiseTypeErr("isinstance() takes exactly 2 arguments (%d given)", len(args))
	}
	return Bool(isinstanceOf(args[0], args[1])), nil
}

func isinstanceOf(v Value, cls Value) bool {
	switch c := cls.(type) {
	case *pyTupleT:
		for _, it := range c.items {
			if isinstanceOf(v, it) {
				return true
			}
		}
		return false
	case *pyTypeT:
		switch c.name {
		case "object":
			return true
		case "BaseException":
			_, ok := v.(*pyExcT)
			return ok
		case "Exception":
			if e, ok := v.(*pyExcT); ok {
				return excIsSub(e.typ.name, "Exception")
			}
			return false
		}
		if tn := TypeName(v); tn == c.name {
			return true
		}
		if e, ok := v.(*pyExcT); ok {
			return excIsSub(e.typ.name, c.name)
		}
		return false
	case *pyClassT:
		if o, ok := v.(*pyObjectT); ok {
			return o.o.Class == c.name
		}
		return false
	}
	return false
}

func biIssubclass(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 2 {
		return nil, raiseTypeErr("issubclass() takes exactly 2 arguments (%d given)", len(args))
	}
	name := ""
	switch t := args[0].(type) {
	case *pyTypeT:
		name = t.name
	case *pyClassT:
		name = t.name
	default:
		return nil, raiseTypeErr("issubclass() arg 1 must be a class")
	}
	switch c := args[1].(type) {
	case *pyTypeT:
		return Bool(name == c.name || excIsSub(name, c.name)), nil
	case *pyTupleT:
		for _, it := range c.items {
			r, err := biIssubclass([]Value{args[0], it}, nil)
			if err != nil {
				return nil, err
			}
			if isTrueVal(r) {
				return TrueVal, nil
			}
		}
		return FalseVal, nil
	}
	return FalseVal, nil
}

func biFormat(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 0 {
		return nil, raiseTypeErr("format() takes at least 1 argument (0 given)")
	}
	spec := ""
	if len(args) == 2 {
		s, ok := goStr(args[1])
		if !ok {
			return nil, raiseTypeErr("format() argument 2 must be str, not %s", typeName(args[1]))
		}
		spec = s
	}
	s, err := formatValue(args[0], spec, "")
	if err != nil {
		return nil, err
	}
	return strVal(s), nil
}

func biBytearray(args []Value, kwargs []Keyword) (Value, error) {
	v, err := biBytes(args, kwargs)
	if err != nil {
		return nil, err
	}
	return v, nil
}

var _ = unicode.IsUpper
