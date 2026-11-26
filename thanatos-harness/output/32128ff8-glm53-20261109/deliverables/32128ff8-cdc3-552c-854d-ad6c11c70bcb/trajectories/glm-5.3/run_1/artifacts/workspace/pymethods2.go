package jinja

import (
	"math"
	"math/big"
	"sort"
	"strings"
	"unicode"
)

// indexArg converts an argument to an index like __index__ semantics.
func indexArg(v Value) (int64, *Error) {
	switch x := v.(type) {
	case boolT:
		if bool(x) {
			return 1, nil
		}
		return 0, nil
	case intT:
		if !x.n.IsInt64() {
			return 0, overflowError("cannot fit 'int' into an index-sized integer")
		}
		return x.n.Int64(), nil
	}
	return 0, typeError("slice indices must be integers or None or have an __index__ method")
}

func adjustIndex(v Value, n int) (int, *Error) {
	if v == nil || v == None() {
		return n, nil
	}
	i, err := indexArg(v)
	if err != nil {
		return 0, err
	}
	ii := int(i)
	if ii < 0 {
		ii += n
		if ii < 0 {
			ii = 0
		}
	}
	if ii > n {
		ii = n
	}
	return ii, nil
}

// endsStartsWith implements startswith/endswith with optional bounds.
func endsStartsWith(s string, args []Value, end bool) (bool, *Error) {
	var pats []string
	switch x := args[0].(type) {
	case strT:
		pats = []string{x.s}
	case tupleT:
		for _, it := range x.items {
			if sv, ok := it.(strT); ok {
				pats = append(pats, sv.s)
			} else {
				return false, typeError("a str, bytes or tuple of str/bytes required, not %s", quoteStr(TypeName(it)))
			}
		}
	default:
		return false, typeError("a str, bytes or tuple of str/bytes required, not %s", quoteStr(TypeName(args[0])))
	}
	r := []rune(s)
	start, stop := 0, len(r)
	if len(args) > 1 {
		n, err := adjustIndex(args[1], len(r))
		if err != nil {
			return false, err
		}
		start = n
	}
	if len(args) > 2 {
		n, err := adjustIndex(args[2], len(r))
		if err != nil {
			return false, err
		}
		stop = n
	}
	if start > len(r) {
		start = len(r)
	}
	if stop > len(r) {
		stop = len(r)
	}
	sub := string(r[start:stop])
	for _, p := range pats {
		if end {
			if strings.HasSuffix(sub, p) {
				return true, nil
			}
		} else if strings.HasPrefix(sub, p) {
			return true, nil
		}
	}
	return false, nil
}

// strFind implements find/rfind with optional start/end.
func strFind(s string, args []Value, isR bool) (int64, bool, *Error) {
	sub, ok := strArg(args[0])
	if !ok {
		return 0, false, typeError("must be str, not %s", TypeName(args[0]))
	}
	r := []rune(s)
	start, stop := 0, len(r)
	if len(args) > 1 {
		n, err := adjustIndex(args[1], len(r))
		if err != nil {
			return 0, false, err
		}
		start = n
	}
	if len(args) > 2 {
		n, err := adjustIndex(args[2], len(r))
		if err != nil {
			return 0, false, err
		}
		stop = n
	}
	region := string(r[start:stop])
	var i int
	if isR {
		i = strings.LastIndex(region, sub)
	} else {
		i = strings.Index(region, sub)
	}
	if i < 0 {
		return -1, false, nil
	}
	return int64(start + len([]rune(region[:i]))), true, nil
}

func strCount(s string, args []Value) (int64, *Error) {
	sub, ok := strArg(args[0])
	if !ok {
		return 0, typeError("must be str, not %s", TypeName(args[0]))
	}
	r := []rune(s)
	start, stop := 0, len(r)
	if len(args) > 1 {
		n, err := adjustIndex(args[1], len(r))
		if err != nil {
			return 0, err
		}
		start = n
	}
	if len(args) > 2 {
		n, err := adjustIndex(args[2], len(r))
		if err != nil {
			return 0, err
		}
		stop = n
	}
	if start >= stop {
		if sub == "" && start == stop {
			return 1, nil
		}
		return 0, nil
	}
	region := string(r[start:stop])
	if sub == "" {
		return int64(len([]rune(region)) + 1), nil
	}
	return int64(strings.Count(region, sub)), nil
}

func expandTabs(s string, tabsize int) string {
	if tabsize < 0 {
		tabsize = 0
	}
	var b strings.Builder
	col := 0
	for _, c := range s {
		if c == '\t' {
			incr := tabsize - col%tabsize
			for i := 0; i < incr; i++ {
				b.WriteByte(' ')
			}
			col += incr
		} else {
			b.WriteRune(c)
			if c == '\n' || c == '\r' {
				col = 0
			} else {
				col++
			}
		}
	}
	return b.String()
}

func pyWhitespaceSplit(s string, maxsplit int, isR bool) []string {
	if isR {
		return splitWhitespaceR(s, maxsplit)
	}
	if maxsplit < 0 {
		return strings.FieldsFunc(s, isPySpace)
	}
	var out []string
	rest := s
	splits := 0
	for splits < maxsplit {
		i := strings.IndexFunc(rest, isPySpace)
		if i < 0 {
			break
		}
		end := i
		for end < len(rest) && isPySpace(rune(rest[end])) {
			end++
		}
		out = append(out, rest[:i])
		rest = rest[end:]
		splits++
	}
	return append(out, rest)
}

func splitWhitespaceR(s string, maxsplit int) []string {
	fields := strings.FieldsFunc(s, isPySpace)
	if maxsplit < 0 || len(fields) <= maxsplit {
		return fields
	}
	head := fields[:len(fields)-maxsplit]
	// The skipped separator text between words is preserved, joined
	// with a single space as the fields came from whitespace runs.
	joined := strings.Join(head, " ")
	out := []string{joined}
	return append(out, fields[len(fields)-maxsplit:]...)
}

func pySplitLines(s string, keepends bool) []string {
	var out []string
	start := 0
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if c == '\r' && i+1 < len(runes) && runes[i+1] == '\n' {
			if keepends {
				out = append(out, string(runes[start:i+2]))
			} else {
				out = append(out, string(runes[start:i]))
			}
			i++
			start = i + 1
			continue
		}
		if isLineBreak(c) {
			if keepends {
				out = append(out, string(runes[start:i+1]))
			} else {
				out = append(out, string(runes[start:i]))
			}
			start = i + 1
		}
	}
	// A trailing line boundary does not add an empty final line.
	if start < len(runes) {
		out = append(out, string(runes[start:]))
	}
	return out
}

func pySwapcase(s string) string {
	var b strings.Builder
	for _, c := range s {
		up := unicode.ToUpper(c)
		if up != c {
			b.WriteString(pyUpperRune(c))
			continue
		}
		lo := unicode.ToLower(c)
		if lo != c {
			b.WriteString(pyLowerRune(c))
			continue
		}
		b.WriteRune(c)
	}
	return b.String()
}

func isTitleCase(s string) bool {
	var hasCased, hasUpper bool
	prevCased := false
	for _, c := range s {
		cased := unicode.IsUpper(c) || unicode.IsLower(c) || unicode.IsTitle(c)
		if prevCased {
			if unicode.IsUpper(c) || unicode.IsTitle(c) {
				return false
			}
		} else if unicode.IsUpper(c) || unicode.IsTitle(c) {
			hasUpper = true
		}
		if cased {
			hasCased = true
		}
		prevCased = cased
	}
	return hasCased && hasUpper
}

func clampIdx(i, n int) int {
	if i < 0 {
		i += n
		if i < 0 {
			i = 0
		}
	}
	if i > n {
		i = n
	}
	return i
}

func pyEqBool(a, b Value) bool {
	v, err := pyEq(a, b)
	if err != nil {
		return false
	}
	if bt, ok := v.(boolT); ok {
		return bool(bt)
	}
	return false
}

// listMethod resolves a method on a list value.
func listMethod(x *listT, name string) (Value, bool) {
	switch name {
	case "count":
		return methodValueRecv("list", "count", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("count", args, kw, 1, 1); err != nil {
				return nil, err
			}
			n := 0
			for _, it := range x.items {
				if pyEqBool(it, args[0]) {
					n++
				}
			}
			return newInt(int64(n)), nil
		}), true
	case "index":
		return methodValueRecv("list", "index", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("index", args, kw, 1, 3); err != nil {
				return nil, err
			}
			start, stop, err := seqBounds(args, len(x.items))
			if err != nil {
				return nil, err
			}
			for i := start; i < stop && i < len(x.items); i++ {
				if pyEqBool(x.items[i], args[0]) {
					return newInt(int64(i)), nil
				}
			}
			return nil, valueError("%s is not in list", reprOf(args[0]))
		}), true
	case "append":
		return methodValueRecv("list", "append", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("append", args, kw, 1, 1); err != nil {
				return nil, err
			}
			x.items = append(x.items, args[0])
			return noneV, nil
		}), true
	case "clear":
		return methodValueRecv("list", "clear", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("clear", args, kw, 0, 0); err != nil {
				return nil, err
			}
			x.items = x.items[:0]
			return noneV, nil
		}), true
	case "copy":
		return methodValueRecv("list", "copy", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("copy", args, kw, 0, 0); err != nil {
				return nil, err
			}
			return &listT{items: append([]Value{}, x.items...)}, nil
		}), true
	case "extend":
		return methodValueRecv("list", "extend", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("extend", args, kw, 1, 1); err != nil {
				return nil, err
			}
			items, ok, gerr := iterableItems(args[0], true)
			if gerr != nil {
				return nil, gerr
			}
			if !ok {
				return nil, typeError("'%s' object is not iterable", TypeName(args[0]))
			}
			x.items = append(x.items, items...)
			return noneV, nil
		}), true
	case "insert":
		return methodValueRecv("list", "insert", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("insert", args, kw, 2, 2); err != nil {
				return nil, err
			}
			n, err := indexArg(args[0])
			if err != nil {
				return nil, err
			}
			i := int(n)
			if i < 0 {
				i += len(x.items)
				if i < 0 {
					i = 0
				}
			}
			if i > len(x.items) {
				i = len(x.items)
			}
			x.items = append(x.items, nil)
			copy(x.items[i+1:], x.items[i:])
			x.items[i] = args[1]
			return noneV, nil
		}), true
	case "pop":
		return methodValueRecv("list", "pop", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("pop", args, kw, 0, 1); err != nil {
				return nil, err
			}
			if len(x.items) == 0 {
				return nil, indexError("pop from empty list")
			}
			i := len(x.items) - 1
			if len(args) > 0 {
				n, err := indexArg(args[0])
				if err != nil {
					return nil, err
				}
				i = int(n)
				if i < 0 {
					i += len(x.items)
				}
				if i < 0 || i >= len(x.items) {
					return nil, indexError("pop index out of range")
				}
			}
			v := x.items[i]
			x.items = append(x.items[:i], x.items[i+1:]...)
			return v, nil
		}), true
	case "remove":
		return methodValueRecv("list", "remove", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("remove", args, kw, 1, 1); err != nil {
				return nil, err
			}
			for i, it := range x.items {
				if pyEqBool(it, args[0]) {
					x.items = append(x.items[:i], x.items[i+1:]...)
					return noneV, nil
				}
			}
			return nil, valueError("list.remove(x): x not in list")
		}), true
	case "reverse":
		return methodValueRecv("list", "reverse", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("reverse", args, kw, 0, 0); err != nil {
				return nil, err
			}
			for i, j := 0, len(x.items)-1; i < j; i, j = i+1, j-1 {
				x.items[i], x.items[j] = x.items[j], x.items[i]
			}
			return noneV, nil
		}), true
	case "sort":
		return methodValueRecv("list", "sort", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("sort", args, kw, 0, 0); err != nil {
				return nil, err
			}
			var keyFn Value
			var reverse bool
			if kw != nil {
				if v, ok := popKwarg(kw, "key"); ok {
					keyFn = v
				}
				if v, ok := popKwarg(kw, "reverse"); ok {
					b, err := Truthy(v)
					if err != nil {
						return nil, err2Error(err)
					}
					reverse = b
				}
			}
			if err := sortList(x.items, keyFn, reverse); err != nil {
				return nil, err
			}
			return noneV, nil
		}), true
	}
	return nil, false
}

func seqBounds(args []Value, n int) (int, int, *Error) {
	start, stop := 0, n
	if len(args) > 1 {
		i, err := indexArg(args[1])
		if err != nil {
			return 0, 0, err
		}
		start = clampIdx(int(i), n)
	}
	if len(args) > 2 {
		i, err := indexArg(args[2])
		if err != nil {
			return 0, 0, err
		}
		stop = clampIdx(int(i), n)
	}
	return start, stop, nil
}

// boundSeqMethod provides count/index for tuples.
func boundSeqMethod(items []Value, name string) (Value, bool) {
	switch name {
	case "count":
		return methodValueRecv("list", "count", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("count", args, kw, 1, 1); err != nil {
				return nil, err
			}
			n := 0
			for _, it := range items {
				if pyEqBool(it, args[0]) {
					n++
				}
			}
			return newInt(int64(n)), nil
		}), true
	case "index":
		return methodValueRecv("list", "index", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("index", args, kw, 1, 3); err != nil {
				return nil, err
			}
			start, stop, err := seqBounds(args, len(items))
			if err != nil {
				return nil, err
			}
			for i := start; i < stop && i < len(items); i++ {
				if pyEqBool(items[i], args[0]) {
					return newInt(int64(i)), nil
				}
			}
			return nil, valueError("tuple.index(x): x not in tuple")
		}), true
	}
	return nil, false
}

// dictMethod resolves a method on a dict value.
func dictMethod(x *Dict, name string) (Value, bool) {
	switch name {
	case "clear":
		return methodValueRecv("dict", "clear", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("clear", args, kw, 0, 0); err != nil {
				return nil, err
			}
			x.clear()
			return noneV, nil
		}), true
	case "copy":
		return methodValueRecv("dict", "copy", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("copy", args, kw, 0, 0); err != nil {
				return nil, err
			}
			return x.copy(), nil
		}), true
	case "get":
		return methodValueRecv("dict", "get", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("get", args, kw, 1, 2); err != nil {
				return nil, err
			}
			if v, ok := x.Get(args[0]); ok {
				return v, nil
			}
			if len(args) > 1 {
				return args[1], nil
			}
			return noneV, nil
		}), true
	case "items":
		return methodValueRecv("dict", "items", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("items", args, kw, 0, 0); err != nil {
				return nil, err
			}
			return x.itemsView(), nil
		}), true
	case "keys":
		return methodValueRecv("dict", "keys", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("keys", args, kw, 0, 0); err != nil {
				return nil, err
			}
			return x.keysView(), nil
		}), true
	case "pop":
		return methodValueRecv("dict", "pop", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("pop", args, kw, 1, 2); err != nil {
				return nil, err
			}
			if v, err := x.pop(args[0]); err == nil {
				return v, nil
			}
			if len(args) > 1 {
				return args[1], nil
			}
			return nil, keyErr(args[0])
		}), true
	case "popitem":
		return methodValueRecv("dict", "popitem", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("popitem", args, kw, 0, 0); err != nil {
				return nil, err
			}
			if x.Len() == 0 {
				return nil, keyErr(mkStr("popitem(): dictionary is empty"))
			}
			k, v := x.popitem()
			return tupleOf(k, v), nil
		}), true
	case "setdefault":
		return methodValueRecv("dict", "setdefault", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("setdefault", args, kw, 1, 2); err != nil {
				return nil, err
			}
			if v, ok := x.Get(args[0]); ok {
				return v, nil
			}
			var def Value = noneV
			if len(args) > 1 {
				def = args[1]
			}
			if err := x.Set(args[0], def); err != nil {
				return nil, err2Error(err)
			}
			return def, nil
		}), true
	case "update":
		return methodValueRecv("dict", "update", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("update", args, kw, 0, 1); err != nil {
				return nil, err
			}
			if kw != nil && kw.Len() > 0 {
				if err := x.updateFromDict(kw); err != nil {
					return nil, err2Error(err)
				}
			}
			if len(args) == 1 {
				if err := x.updateFrom(args[0]); err != nil {
					return nil, err2Error(err)
				}
			}
			return noneV, nil
		}), true
	case "values":
		return methodValueRecv("dict", "values", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("values", args, kw, 0, 0); err != nil {
				return nil, err
			}
			return x.valuesView(), nil
		}), true
	}
	return nil, false
}

// intMethod resolves methods and attributes on ints.
func intMethod(x intT, name string) (Value, bool) {
	switch name {
	case "bit_length":
		return methodValueRecv("int", "bit_length", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("bit_length", args, kw, 0, 0); err != nil {
				return nil, err
			}
			n := new(big.Int).Abs(x.n)
			return newInt(int64(n.BitLen())), nil
		}), true
	case "is_integer":
		return methodValueRecv("int", "is_integer", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("is_integer", args, kw, 0, 0); err != nil {
				return nil, err
			}
			return boolT(true), nil
		}), true
	case "real", "imag", "numerator", "denominator":
		return intAttr(x, name), true
	}
	return nil, false
}

func intAttr(x intT, name string) Value {
	switch name {
	case "real":
		return x
	case "imag":
		return newInt(0)
	case "numerator":
		return x
	case "denominator":
		return newInt(1)
	}
	return noneV
}

// floatMethod resolves methods and attributes on floats.
func floatMethod(x floatT, name string) (Value, bool) {
	switch name {
	case "is_integer":
		return methodValueRecv("float", "is_integer", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("is_integer", args, kw, 0, 0); err != nil {
				return nil, err
			}
			return boolT(floatIsInt(float64(x))), nil
		}), true
	case "real", "imag", "numerator", "denominator":
		return floatAttr(x, name), true
	}
	return nil, false
}

func floatAttr(x floatT, name string) Value {
	switch name {
	case "real":
		return x
	case "imag":
		return floatT(0)
	case "numerator", "denominator":
		r := floatToRat(float64(x))
		if name == "numerator" {
			return mkInt(r.Num())
		}
		return mkInt(r.Denom())
	}
	return noneV
}

// rangeMethod resolves methods and attributes on range objects.
func rangeMethod(x rangeT, name string) (Value, bool) {
	switch name {
	case "count":
		return methodValueRecv("range", "count", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("count", args, kw, 1, 1); err != nil {
				return nil, err
			}
			n := int64(0)
			for _, it := range x.items() {
				if pyEqBool(it, args[0]) {
					n++
				}
			}
			return newInt(n), nil
		}), true
	case "index":
		return methodValueRecv("range", "index", func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("index", args, kw, 1, 1); err != nil {
				return nil, err
			}
			for i, it := range x.items() {
				if pyEqBool(it, args[0]) {
					return newInt(int64(i)), nil
				}
			}
			return nil, valueError("%s is not in range", reprOf(args[0]))
		}), true
	case "start", "stop", "step":
		return x.attr(name), true
	}
	return nil, false
}

// loopMethod resolves methods on the loop context.
func loopMethod(x *loopT, name string) (Value, bool) {
	switch name {
	case "cycle":
		// LoopContext is a plain class, so its bound methods have
		// the type name "method", not "builtin_function_or_method".
		return methodValueBound("jinja2.runtime.LoopContext", "cycle", func(args []Value, kw *Dict) (Value, *Error) {
			if len(args) == 0 {
				return nil, typeError("no items for cycling given")
			}
			return args[int(x.index0%int64(len(args)))], nil
		}), true
	case "changed":
		return methodValueBound("jinja2.runtime.LoopContext", "changed", func(args []Value, kw *Dict) (Value, *Error) {
			return boolT(x.changed(args)), nil
		}), true
	}
	return nil, false
}

// sortList implements the list sort with Python comparison semantics.
func sortList(items []Value, keyFn Value, reverse bool) *Error {
	keys, err := sortKeys(items, keyFn)
	if err != nil {
		return err
	}
	idx := make([]int, len(items))
	for i := range idx {
		idx[i] = i
	}
	var sortErr *Error
	sort.SliceStable(idx, func(a, b int) bool {
		if sortErr != nil {
			return false
		}
		va, vb := items[idx[a]], items[idx[b]]
		if keys != nil {
			va, vb = keys[idx[a]], keys[idx[b]]
		}
		c, ok, err := cmpValues(va, vb)
		if err != nil {
			sortErr = err
			return false
		}
		if !ok {
			sortErr = unsupportedOp("<", va, vb)
			return false
		}
		if reverse {
			return c > 0
		}
		return c < 0
	})
	if sortErr != nil {
		return sortErr
	}
	out := make([]Value, len(items))
	for i, j := range idx {
		out[i] = items[j]
	}
	copy(items, out)
	return nil
}

func sortKeys(items []Value, keyFn Value) ([]Value, *Error) {
	if keyFn == nil {
		return nil, nil
	}
	keys := make([]Value, len(items))
	for i, it := range items {
		k, err := callSimple(keyFn, it)
		if err != nil {
			return nil, err
		}
		keys[i] = k
	}
	return keys, nil
}

// callSimple invokes a one-argument callable.
func callSimple(fn Value, arg Value) (Value, *Error) {
	return callValue(nil, fn, []Value{arg}, nil)
}

// mathUnused keeps math imported for indexArg range checks.
var _ = math.MaxInt64
