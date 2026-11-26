// Attribute access and the methods of builtin types.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

import (
	"math"
	"math/big"
	"strings"
	"unicode"
)

// GetAttr implements attribute access.
func GetAttr(v Value, name string) (Value, error) {
	if name == "__class__" {
		return TypeOf(v), nil
	}
	switch t := v.(type) {
	case *Str:
		if m, ok := strMethod(t, name); ok {
			return m, nil
		}
		if t.cls == MarkupType && name == "__html__" {
			return newMethod("__html__", t, func(args []Value, kwargs []Keyword) (Value, error) {
				return NewStr(t.s), nil
			}), nil
		}
	case *Bytes:
		if m, ok := bytesMethod(t, name); ok {
			return m, nil
		}
	case *Int:
		if m, ok := intAttr(t, name); ok {
			return m, nil
		}
	case *boolVal:
		if m, ok := intAttr(&Int{i: boolBig(t)}, name); ok {
			return m, nil
		}
	case *Float:
		if m, ok := floatAttr(t, name); ok {
			return m, nil
		}
	case *List:
		if m, ok := listMethod(t, name); ok {
			return m, nil
		}
	case *Tuple:
		if m, ok := tupleMethod(t, name); ok {
			return m, nil
		}
	case *Dict:
		if m, ok := dictMethod(t, name); ok {
			return m, nil
		}
		if t.IsScope() {
			if m, ok := scopeMethod(t, name); ok {
				return m, nil
			}
		}
	case *Set:
		if m, ok := setMethod(t, name); ok {
			return m, nil
		}
	case *Range:
		if m, ok := rangeAttr(t, name); ok {
			return m, nil
		}
	case *Slice:
		switch name {
		case "start":
			return t.start, nil
		case "stop":
			return t.stop, nil
		case "step":
			return t.step, nil
		}
	case *DictView:
		if name == "mapping" {
			return t.d, nil
		}
	case *Func:
		switch name {
		case "__name__":
			return NewStr(t.Name), nil
		}
	case *Type:
		if r, ok, err := t.PyGetAttr(name); err != nil {
			return nil, err
		} else if ok {
			return r, nil
		}
		if t.IsExc {
			return nil, AttributeErrorf("type object '%s' has no attribute '%s'", t.Name, name)
		}
		return nil, AttributeErrorf("type object '%s' has no attribute '%s'", t.Name, name)
	case *Exc:
		if r, ok := t.getAttr(name); ok {
			return r, nil
		}
	case *Object:
		if t.Attrs != nil {
			if r, ok := t.Attrs[name]; ok {
				return r, nil
			}
		}
		switch name {
		case "__str__":
			if t.Str != nil {
				return newMethod("__str__", t, func(args []Value, kwargs []Keyword) (Value, error) {
					s, err := t.Str()
					if err != nil {
						return nil, err
					}
					return NewStr(s), nil
				}), nil
			}
		case "__repr__":
			if t.Repr != nil {
				return newMethod("__repr__", t, func(args []Value, kwargs []Keyword) (Value, error) {
					s, err := t.Repr()
					if err != nil {
						return nil, err
					}
					return NewStr(s), nil
				}), nil
			}
		}
	case *Iterator:
		if name == "__next__" {
			return newMethod("__next__", t, func(args []Value, kwargs []Keyword) (Value, error) {
				return t.next()
			}), nil
		}
	case HostObject:
		r, ok, err := t.PyGetAttr(name)
		if err != nil {
			return nil, err
		}
		if ok {
			return r, nil
		}
	}
	return nil, AttributeErrorf("'%s' object has no attribute '%s'", TypeName(v), name)
}

// HasAttr reports whether getattr succeeds.
func HasAttr(v Value, name string) bool {
	_, err := GetAttr(v, name)
	return err == nil
}

// SetAttr implements attribute assignment on host objects.
func SetAttr(v Value, name string, val Value) error {
	switch t := v.(type) {
	case *Object:
		if t.Attrs == nil {
			t.Attrs = map[string]Value{}
		}
		t.Attrs[name] = val
		return nil
	case *Exc:
		if t.dict == nil {
			t.dict = map[string]Value{}
		}
		t.dict[name] = val
		return nil
	}
	return AttributeErrorf("'%s' object has no attribute '%s'", TypeName(v), name)
}

func boolBig(b *boolVal) *big.Int {
	if b.b {
		return big.NewInt(1)
	}
	return big.NewInt(0)
}

// ---------------------------------------------------------------------------
// conversion helpers

// ToIndex converts a value to an int index.
func ToIndex(v Value) (int, error) {
	i, ok := asIntBig(v)
	if !ok {
		return 0, TypeErrorf("'%s' object cannot be interpreted as an integer", TypeName(v))
	}
	if !i.IsInt64() {
		return 0, OverflowErrorf("cannot fit 'int' into an index-sized integer")
	}
	return int(i.Int64()), nil
}

func optIndex(v Value, def int) (int, error) {
	if v == nil {
		return def, nil
	}
	if _, ok := v.(*noneType); ok {
		return def, nil
	}
	return ToIndex(v)
}

// clipRange normalises start/end arguments of string methods.
func clipRange(start, end, length int) (int, int) {
	if start < 0 {
		start += length
		if start < 0 {
			start = 0
		}
	} else if start > length {
		start = length
	}
	if end < 0 {
		end += length
		if end < 0 {
			end = 0
		}
	} else if end > length {
		end = length
	}
	if end < start {
		end = start
	}
	return start, end
}

// ---------------------------------------------------------------------------
// str methods

func strMethod(s *Str, name string) (Value, bool) {
	qual := "str." + name
	mk := func(fn func(args []Value, kwargs []Keyword) (Value, error)) (Value, bool) {
		return newMethod(name, s, fn), true
	}
	switch name {
	case "capitalize":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			rs := s.Runes()
			if len(rs) == 0 {
				return NewStr(""), nil
			}
			out := []rune{unicode.ToTitle(rs[0])}
			for _, r := range rs[1:] {
				out = append(out, unicode.ToLower(r))
			}
			return NewStr(string(out)), nil
		})
	case "casefold":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			return NewStr(caseFold(s.s)), nil
		})
	case "center", "ljust", "rjust":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 2); err != nil {
				return nil, err
			}
			width, err := ToIndex(a[0])
			if err != nil {
				return nil, err
			}
			fill := " "
			if len(a) > 1 {
				f, ok := a[1].(*Str)
				if !ok || f.Len() != 1 {
					return nil, TypeErrorf("The fill character must be exactly one character long")
				}
				fill = f.s
			}
			n := s.Len()
			if width <= n {
				return NewStr(s.s), nil
			}
			pad := width - n
			switch name {
			case "ljust":
				return NewStr(s.s + strings.Repeat(fill, pad)), nil
			case "rjust":
				return NewStr(strings.Repeat(fill, pad) + s.s), nil
			}
			left := pad / 2
			if pad%2 == 1 && n%2 == 1 {
				left++
			}
			return NewStr(strings.Repeat(fill, left) + s.s + strings.Repeat(fill, pad-left)), nil
		})
	case "count":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 3); err != nil {
				return nil, err
			}
			sub, ok := a[0].(*Str)
			if !ok {
				return nil, TypeErrorf("must be str, not %s", TypeName(a[0]))
			}
			rs := s.Runes()
			start, err := optIndex(argAt(a, 1), 0)
			if err != nil {
				return nil, err
			}
			end, err := optIndex(argAt(a, 2), len(rs))
			if err != nil {
				return nil, err
			}
			start, end = clipRange(start, end, len(rs))
			hay := string(rs[start:end])
			if sub.s == "" {
				return NewInt(int64(len([]rune(hay)) + 1)), nil
			}
			return NewInt(int64(strings.Count(hay, sub.s))), nil
		})
	case "encode":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			enc := "utf-8"
			errs := "strict"
			vals, err := bindKwOnly(qual, a, k, []string{"encoding", "errors"})
			if err != nil {
				return nil, err
			}
			if vals[0] != nil {
				e, ok := vals[0].(*Str)
				if !ok {
					return nil, TypeErrorf("encode() argument 'encoding' must be str, not %s", TypeName(vals[0]))
				}
				enc = e.s
			}
			if vals[1] != nil {
				e, ok := vals[1].(*Str)
				if !ok {
					return nil, TypeErrorf("encode() argument 'errors' must be str, not %s", TypeName(vals[1]))
				}
				errs = e.s
			}
			b, err := Encode(s.s, enc, errs)
			if err != nil {
				return nil, err
			}
			return NewBytes(b), nil
		})
	case "endswith", "startswith":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 3); err != nil {
				return nil, err
			}
			rs := s.Runes()
			start, err := optIndex(argAt(a, 1), 0)
			if err != nil {
				return nil, err
			}
			end, err := optIndex(argAt(a, 2), len(rs))
			if err != nil {
				return nil, err
			}
			start, end = clipRange(start, end, len(rs))
			hay := string(rs[start:end])
			var subs []string
			switch t := a[0].(type) {
			case *Str:
				subs = []string{t.s}
			case *Tuple:
				for _, it := range t.items {
					si, ok := it.(*Str)
					if !ok {
						return nil, TypeErrorf("tuple for %s must only contain str, not %s", name, TypeName(it))
					}
					subs = append(subs, si.s)
				}
			default:
				return nil, TypeErrorf("%s first arg must be str or a tuple of str, not %s", name, TypeName(a[0]))
			}
			for _, sub := range subs {
				if name == "endswith" && strings.HasSuffix(hay, sub) {
					return True, nil
				}
				if name == "startswith" && strings.HasPrefix(hay, sub) {
					return True, nil
				}
			}
			return False, nil
		})
	case "expandtabs":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			vals, err := bindKwOnly(qual, a, k, []string{"tabsize"})
			if err != nil {
				return nil, err
			}
			size := 8
			if vals[0] != nil {
				size, err = ToIndex(vals[0])
				if err != nil {
					return nil, err
				}
			}
			var b strings.Builder
			col := 0
			for _, r := range s.s {
				switch r {
				case '\t':
					if size > 0 {
						n := size - col%size
						b.WriteString(strings.Repeat(" ", n))
						col += n
					}
				case '\n', '\r':
					b.WriteRune(r)
					col = 0
				default:
					b.WriteRune(r)
					col++
				}
			}
			return NewStr(b.String()), nil
		})
	case "find", "index", "rfind", "rindex":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 3); err != nil {
				return nil, err
			}
			sub, ok := a[0].(*Str)
			if !ok {
				return nil, TypeErrorf("must be str, not %s", TypeName(a[0]))
			}
			rs := s.Runes()
			start, err := optIndex(argAt(a, 1), 0)
			if err != nil {
				return nil, err
			}
			end, err := optIndex(argAt(a, 2), len(rs))
			if err != nil {
				return nil, err
			}
			start, end = clipRange(start, end, len(rs))
			window := rs[start:end]
			idx := runeIndex(window, []rune(sub.s), strings.HasPrefix(name, "r"))
			if idx < 0 {
				if name == "index" || name == "rindex" {
					return nil, ValueErrorf("substring not found")
				}
				return NewInt(-1), nil
			}
			return NewInt(int64(start + idx)), nil
		})
	case "format":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			return strDotFormat(s.s, a, k)
		})
	case "format_map":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			return strFormatMap(s.s, a[0])
		})
	case "isalnum", "isalpha", "isascii", "isdecimal", "isdigit",
		"isidentifier", "islower", "isnumeric", "isprintable", "isspace",
		"istitle", "isupper":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			return NewBool(strPredicate(name, s.s)), nil
		})
	case "join":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			items, err := Iterate(a[0])
			if err != nil {
				return nil, TypeErrorf("can only join an iterable")
			}
			parts := make([]string, 0, len(items))
			for i, it := range items {
				si, ok := it.(*Str)
				if !ok {
					return nil, TypeErrorf("sequence item %d: expected str instance, %s found",
						i, TypeName(it))
				}
				parts = append(parts, si.s)
			}
			return NewStr(strings.Join(parts, s.s)), nil
		})
	case "lower":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			return NewStr(strings.ToLower(s.s)), nil
		})
	case "upper":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			return NewStr(upperFull(s.s)), nil
		})
	case "swapcase":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			var b strings.Builder
			for _, r := range s.s {
				switch {
				case unicode.IsUpper(r):
					b.WriteRune(unicode.ToLower(r))
				case unicode.IsLower(r):
					b.WriteRune(unicode.ToUpper(r))
				default:
					b.WriteRune(r)
				}
			}
			return NewStr(b.String()), nil
		})
	case "title":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			var b strings.Builder
			prevCased := false
			for _, r := range s.s {
				if isCased(r) {
					if prevCased {
						b.WriteRune(unicode.ToLower(r))
					} else {
						b.WriteRune(unicode.ToTitle(r))
					}
					prevCased = true
				} else {
					b.WriteRune(r)
					prevCased = false
				}
			}
			return NewStr(b.String()), nil
		})
	case "lstrip", "rstrip", "strip":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 0, 1); err != nil {
				return nil, err
			}
			chars := ""
			useSpace := true
			if len(a) > 0 {
				if _, ok := a[0].(*noneType); !ok {
					c, ok := a[0].(*Str)
					if !ok {
						return nil, TypeErrorf("%s arg must be None or str", name)
					}
					chars = c.s
					useSpace = false
				}
			}
			cut := func(r rune) bool {
				if useSpace {
					return unicode.IsSpace(r)
				}
				return strings.ContainsRune(chars, r)
			}
			out := s.s
			if name != "rstrip" {
				out = strings.TrimLeftFunc(out, cut)
			}
			if name != "lstrip" {
				out = strings.TrimRightFunc(out, cut)
			}
			return NewStr(out), nil
		})
	case "partition", "rpartition":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			sep, ok := a[0].(*Str)
			if !ok {
				return nil, TypeErrorf("must be str, not %s", TypeName(a[0]))
			}
			if sep.s == "" {
				return nil, ValueErrorf("empty separator")
			}
			var i int
			if name == "partition" {
				i = strings.Index(s.s, sep.s)
			} else {
				i = strings.LastIndex(s.s, sep.s)
			}
			if i < 0 {
				if name == "partition" {
					return NewTuple(NewStr(s.s), NewStr(""), NewStr("")), nil
				}
				return NewTuple(NewStr(""), NewStr(""), NewStr(s.s)), nil
			}
			return NewTuple(NewStr(s.s[:i]), NewStr(sep.s), NewStr(s.s[i+len(sep.s):])), nil
		})
	case "removeprefix", "removesuffix":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			sub, ok := a[0].(*Str)
			if !ok {
				return nil, TypeErrorf("must be str, not %s", TypeName(a[0]))
			}
			if name == "removeprefix" {
				return NewStr(strings.TrimPrefix(s.s, sub.s)), nil
			}
			if sub.s == "" {
				return NewStr(s.s), nil
			}
			return NewStr(strings.TrimSuffix(s.s, sub.s)), nil
		})
	case "replace":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 2, 3); err != nil {
				return nil, err
			}
			old, ok := a[0].(*Str)
			if !ok {
				return nil, TypeErrorf("replace() argument 1 must be str, not %s", TypeName(a[0]))
			}
			nw, ok := a[1].(*Str)
			if !ok {
				return nil, TypeErrorf("replace() argument 2 must be str, not %s", TypeName(a[1]))
			}
			count := -1
			if len(a) > 2 {
				var err error
				count, err = ToIndex(a[2])
				if err != nil {
					return nil, err
				}
			}
			return NewStr(pyReplace(s.s, old.s, nw.s, count)), nil
		})
	case "split", "rsplit":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			vals, err := bindKwOnly(qual, a, k, []string{"sep", "maxsplit"})
			if err != nil {
				return nil, err
			}
			maxsplit := -1
			if vals[1] != nil {
				maxsplit, err = ToIndex(vals[1])
				if err != nil {
					return nil, err
				}
			}
			if vals[0] == nil {
				if _, ok := vals[0].(*noneType); !ok {
					return splitWhitespace(s.s, maxsplit, name == "rsplit")
				}
			}
			if _, ok := vals[0].(*noneType); ok {
				return splitWhitespace(s.s, maxsplit, name == "rsplit")
			}
			sep, ok := vals[0].(*Str)
			if !ok {
				return nil, TypeErrorf("must be str or None, not %s", TypeName(vals[0]))
			}
			if sep.s == "" {
				return nil, ValueErrorf("empty separator")
			}
			var parts []string
			if maxsplit < 0 {
				parts = strings.Split(s.s, sep.s)
			} else if name == "split" {
				parts = strings.SplitN(s.s, sep.s, maxsplit+1)
			} else {
				parts = rsplitN(s.s, sep.s, maxsplit)
			}
			out := make([]Value, 0, len(parts))
			for _, p := range parts {
				out = append(out, NewStr(p))
			}
			return NewList(out...), nil
		})
	case "splitlines":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			vals, err := bindKwOnly(qual, a, k, []string{"keepends"})
			if err != nil {
				return nil, err
			}
			keep := false
			if vals[0] != nil {
				keep, err = Truth(vals[0])
				if err != nil {
					return nil, err
				}
			}
			lines := splitLines(s.s, keep)
			out := make([]Value, 0, len(lines))
			for _, l := range lines {
				out = append(out, NewStr(l))
			}
			return NewList(out...), nil
		})
	case "zfill":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			width, err := ToIndex(a[0])
			if err != nil {
				return nil, err
			}
			n := s.Len()
			if n >= width {
				return NewStr(s.s), nil
			}
			pad := strings.Repeat("0", width-n)
			if strings.HasPrefix(s.s, "+") || strings.HasPrefix(s.s, "-") {
				return NewStr(s.s[:1] + pad + s.s[1:]), nil
			}
			return NewStr(pad + s.s), nil
		})
	}
	return nil, false
}

func runeIndex(hay, needle []rune, fromEnd bool) int {
	n := len(needle)
	if n == 0 {
		if fromEnd {
			return len(hay)
		}
		return 0
	}
	if fromEnd {
		for i := len(hay) - n; i >= 0; i-- {
			if runesEqual(hay[i:i+n], needle) {
				return i
			}
		}
		return -1
	}
	for i := 0; i+n <= len(hay); i++ {
		if runesEqual(hay[i:i+n], needle) {
			return i
		}
	}
	return -1
}

func runesEqual(a, b []rune) bool {
	for i := range b {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func pyReplace(s, old, nw string, count int) string {
	if count < 0 {
		return strings.ReplaceAll(s, old, nw)
	}
	return strings.Replace(s, old, nw, count)
}

func rsplitN(s, sep string, maxsplit int) []string {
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

func splitWhitespace(s string, maxsplit int, fromEnd bool) (Value, error) {
	if fromEnd && maxsplit >= 0 {
		var parts []string
		rest := s
		for maxsplit > 0 {
			rest = strings.TrimRightFunc(rest, unicode.IsSpace)
			i := strings.LastIndexFunc(rest, unicode.IsSpace)
			if i < 0 {
				break
			}
			parts = append([]string{rest[i+1:]}, parts...)
			rest = rest[:i]
			maxsplit--
		}
		rest = strings.TrimRightFunc(rest, unicode.IsSpace)
		if strings.TrimSpace(rest) != "" || len(parts) == 0 {
			rest = strings.TrimLeftFunc(rest, unicode.IsSpace)
			if rest != "" {
				parts = append([]string{rest}, parts...)
			}
		}
		out := make([]Value, 0, len(parts))
		for _, p := range parts {
			out = append(out, NewStr(p))
		}
		return NewList(out...), nil
	}
	fields := strings.FieldsFunc(s, unicode.IsSpace)
	if maxsplit >= 0 && len(fields) > maxsplit {
		// Re-split honouring maxsplit.
		var parts []string
		rest := s
		for i := 0; i < maxsplit; i++ {
			rest = strings.TrimLeftFunc(rest, unicode.IsSpace)
			j := strings.IndexFunc(rest, unicode.IsSpace)
			if j < 0 {
				break
			}
			parts = append(parts, rest[:j])
			rest = rest[j:]
		}
		rest = strings.TrimLeftFunc(rest, unicode.IsSpace)
		if rest != "" {
			parts = append(parts, rest)
		}
		fields = parts
	}
	out := make([]Value, 0, len(fields))
	for _, p := range fields {
		out = append(out, NewStr(p))
	}
	return NewList(out...), nil
}

func isLineBoundary(r rune) bool {
	switch r {
	case '\n', '\r', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

func splitLines(s string, keep bool) []string {
	var out []string
	rs := []rune(s)
	start := 0
	for i := 0; i < len(rs); i++ {
		if !isLineBoundary(rs[i]) {
			continue
		}
		end := i
		next := i + 1
		if rs[i] == '\r' && next < len(rs) && rs[next] == '\n' {
			next++
		}
		if keep {
			out = append(out, string(rs[start:next]))
		} else {
			out = append(out, string(rs[start:end]))
		}
		start = next
		i = next - 1
	}
	if start < len(rs) {
		out = append(out, string(rs[start:]))
	}
	return out
}

func isCased(r rune) bool {
	return unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r)
}

func caseFold(s string) string {
	s = strings.ReplaceAll(s, "ß", "ss")
	return strings.ToLower(s)
}

func upperFull(s string) string {
	s = strings.ReplaceAll(s, "ß", "SS")
	return strings.ToUpper(s)
}

func strPredicate(name, s string) bool {
	rs := []rune(s)
	switch name {
	case "isascii":
		return isASCII(s)
	case "isidentifier":
		if len(rs) == 0 {
			return false
		}
		for i, r := range rs {
			if i == 0 {
				if !unicode.IsLetter(r) && r != '_' {
					return false
				}
				continue
			}
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' &&
				!unicode.Is(unicode.Mn, r) && !unicode.Is(unicode.Mc, r) &&
				!unicode.Is(unicode.Nd, r) && !unicode.Is(unicode.Pc, r) {
				return false
			}
		}
		return true
	case "istitle":
		if len(rs) == 0 {
			return false
		}
		cased := false
		prevCased := false
		for _, r := range rs {
			switch {
			case unicode.IsUpper(r) || unicode.IsTitle(r):
				if prevCased {
					return false
				}
				prevCased = true
				cased = true
			case unicode.IsLower(r):
				if !prevCased {
					return false
				}
				prevCased = true
				cased = true
			default:
				prevCased = false
			}
		}
		return cased
	}
	if len(rs) == 0 {
		return false
	}
	switch name {
	case "isalnum":
		for _, r := range rs {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) &&
				!unicode.Is(unicode.Nl, r) && !unicode.Is(unicode.No, r) {
				return false
			}
		}
		return true
	case "isalpha":
		for _, r := range rs {
			if !unicode.IsLetter(r) {
				return false
			}
		}
		return true
	case "isdecimal":
		for _, r := range rs {
			if !unicode.Is(unicode.Nd, r) {
				return false
			}
		}
		return true
	case "isdigit":
		for _, r := range rs {
			if !unicode.Is(unicode.Nd, r) && !unicode.Is(unicode.No, r) {
				return false
			}
		}
		return true
	case "isnumeric":
		for _, r := range rs {
			if !unicode.Is(unicode.Nd, r) && !unicode.Is(unicode.Nl, r) &&
				!unicode.Is(unicode.No, r) {
				return false
			}
		}
		return true
	case "islower":
		cased := false
		for _, r := range rs {
			if unicode.IsUpper(r) || unicode.IsTitle(r) {
				return false
			}
			if unicode.IsLower(r) {
				cased = true
			}
		}
		return cased
	case "isupper":
		cased := false
		for _, r := range rs {
			if unicode.IsLower(r) || unicode.IsTitle(r) {
				return false
			}
			if unicode.IsUpper(r) {
				cased = true
			}
		}
		return cased
	case "isprintable":
		for _, r := range rs {
			if !unicode.IsPrint(r) {
				return false
			}
		}
		return true
	case "isspace":
		for _, r := range rs {
			if !unicode.IsSpace(r) {
				return false
			}
		}
		return true
	}
	return false
}

// bindKwOnly binds positional and keyword arguments by name.
func bindKwOnly(qual string, args []Value, kwargs []Keyword, names []string) ([]Value, error) {
	out := make([]Value, len(names))
	if len(args) > len(names) {
		return nil, argCountErr(qual, len(args), 0, len(names))
	}
	copy(out, args)
	for _, kw := range kwargs {
		found := false
		for i, n := range names {
			if n == kw.Name {
				if out[i] != nil {
					return nil, TypeErrorf("argument for %s() given by name ('%s') and position (%d)",
						qual, n, i+1)
				}
				out[i] = kw.Value
				found = true
				break
			}
		}
		if !found {
			return nil, TypeErrorf("'%s' is an invalid keyword argument for %s()", kw.Name, qual)
		}
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// bytes methods

func bytesMethod(b *Bytes, name string) (Value, bool) {
	qual := "bytes." + name
	mk := func(fn func(args []Value, kwargs []Keyword) (Value, error)) (Value, bool) {
		return newMethod(name, b, fn), true
	}
	switch name {
	case "decode":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			vals, err := bindKwOnly(qual, a, k, []string{"encoding", "errors"})
			if err != nil {
				return nil, err
			}
			enc := "utf-8"
			errs := "strict"
			if vals[0] != nil {
				e, ok := vals[0].(*Str)
				if !ok {
					return nil, TypeErrorf("decode() argument 'encoding' must be str, not %s", TypeName(vals[0]))
				}
				enc = e.s
			}
			if vals[1] != nil {
				e, ok := vals[1].(*Str)
				if !ok {
					return nil, TypeErrorf("decode() argument 'errors' must be str, not %s", TypeName(vals[1]))
				}
				errs = e.s
			}
			s, err := Decode(b.b, enc, errs)
			if err != nil {
				return nil, err
			}
			return NewStr(s), nil
		})
	case "hex":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			const digits = "0123456789abcdef"
			var sb strings.Builder
			for _, c := range b.b {
				sb.WriteByte(digits[c>>4])
				sb.WriteByte(digits[c&0xf])
			}
			return NewStr(sb.String()), nil
		})
	case "lower", "upper":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			out := make([]byte, len(b.b))
			for i, c := range b.b {
				if name == "lower" && c >= 'A' && c <= 'Z' {
					c += 32
				} else if name == "upper" && c >= 'a' && c <= 'z' {
					c -= 32
				}
				out[i] = c
			}
			return NewBytes(out), nil
		})
	case "count", "find":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 3); err != nil {
				return nil, err
			}
			sub, err := bytesArg(a[0])
			if err != nil {
				return nil, err
			}
			start, err := optIndex(argAt(a, 1), 0)
			if err != nil {
				return nil, err
			}
			end, err := optIndex(argAt(a, 2), len(b.b))
			if err != nil {
				return nil, err
			}
			start, end = clipRange(start, end, len(b.b))
			hay := string(b.b[start:end])
			if name == "count" {
				if len(sub) == 0 {
					return NewInt(int64(len(hay) + 1)), nil
				}
				return NewInt(int64(strings.Count(hay, string(sub)))), nil
			}
			i := strings.Index(hay, string(sub))
			if i < 0 {
				return NewInt(-1), nil
			}
			return NewInt(int64(start + i)), nil
		})
	case "startswith", "endswith":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 3); err != nil {
				return nil, err
			}
			sub, err := bytesArg(a[0])
			if err != nil {
				return nil, err
			}
			start, err := optIndex(argAt(a, 1), 0)
			if err != nil {
				return nil, err
			}
			end, err := optIndex(argAt(a, 2), len(b.b))
			if err != nil {
				return nil, err
			}
			start, end = clipRange(start, end, len(b.b))
			hay := string(b.b[start:end])
			if name == "startswith" {
				return NewBool(strings.HasPrefix(hay, string(sub))), nil
			}
			return NewBool(strings.HasSuffix(hay, string(sub))), nil
		})
	}
	return nil, false
}

func bytesArg(v Value) ([]byte, error) {
	switch t := v.(type) {
	case *Bytes:
		return t.b, nil
	}
	return nil, TypeErrorf("argument should be integer or bytes-like object, not '%s'", TypeName(v))
}

// ---------------------------------------------------------------------------
// int and float attributes

func intAttr(i *Int, name string) (Value, bool) {
	switch name {
	case "numerator", "real":
		return &Int{i: i.i}, true
	case "denominator":
		return NewInt(1), true
	case "imag":
		return NewInt(0), true
	case "bit_length":
		return newMethod("bit_length", i, func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs("int.bit_length", a, k); err != nil {
				return nil, err
			}
			return NewInt(int64(new(big.Int).Abs(i.i).BitLen())), nil
		}), true
	}
	return nil, false
}

func floatAttr(f *Float, name string) (Value, bool) {
	switch name {
	case "real":
		return NewFloat(f.f), true
	case "imag":
		return NewFloat(0), true
	case "is_integer":
		return newMethod("is_integer", f, func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs("float.is_integer", a, k); err != nil {
				return nil, err
			}
			return NewBool(!math.IsInf(f.f, 0) && !math.IsNaN(f.f) && f.f == math.Trunc(f.f)), nil
		}), true
	}
	return nil, false
}

// ---------------------------------------------------------------------------
// list methods

func listMethod(l *List, name string) (Value, bool) {
	qual := "list." + name
	mk := func(fn func(args []Value, kwargs []Keyword) (Value, error)) (Value, bool) {
		return newMethod(name, l, fn), true
	}
	switch name {
	case "append":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			l.items = append(l.items, a[0])
			return None, nil
		})
	case "clear":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			l.items = nil
			return None, nil
		})
	case "copy":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			out := make([]Value, len(l.items))
			copy(out, l.items)
			return NewList(out...), nil
		})
	case "count":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			n := 0
			for _, it := range l.items {
				eq, err := eqValues(a[0], it)
				if err != nil {
					return nil, err
				}
				if eq {
					n++
				}
			}
			return NewInt(int64(n)), nil
		})
	case "extend":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			items, err := Iterate(a[0])
			if err != nil {
				return nil, err
			}
			l.items = append(l.items, items...)
			return None, nil
		})
	case "index":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 3); err != nil {
				return nil, err
			}
			start, err := optIndex(argAt(a, 1), 0)
			if err != nil {
				return nil, err
			}
			end, err := optIndex(argAt(a, 2), len(l.items))
			if err != nil {
				return nil, err
			}
			start, end = clipRange(start, end, len(l.items))
			for i := start; i < end; i++ {
				eq, err := eqValues(a[0], l.items[i])
				if err != nil {
					return nil, err
				}
				if eq {
					return NewInt(int64(i)), nil
				}
			}
			r, _ := Repr(a[0])
			return nil, ValueErrorf("%s is not in list", r)
		})
	case "insert":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 2, 2); err != nil {
				return nil, err
			}
			i, err := ToIndex(a[0])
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
			l.items[i] = a[1]
			return None, nil
		})
	case "pop":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 0, 1); err != nil {
				return nil, err
			}
			if len(l.items) == 0 {
				return nil, IndexErrorf("pop from empty list")
			}
			i := len(l.items) - 1
			if len(a) > 0 {
				var err error
				i, err = ToIndex(a[0])
				if err != nil {
					return nil, err
				}
				if i < 0 {
					i += len(l.items)
				}
				if i < 0 || i >= len(l.items) {
					return nil, IndexErrorf("pop index out of range")
				}
			}
			v := l.items[i]
			l.items = append(l.items[:i], l.items[i+1:]...)
			return v, nil
		})
	case "remove":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			for i, it := range l.items {
				eq, err := eqValues(a[0], it)
				if err != nil {
					return nil, err
				}
				if eq {
					l.items = append(l.items[:i], l.items[i+1:]...)
					return None, nil
				}
			}
			return nil, ValueErrorf("list.remove(x): x not in list")
		})
	case "reverse":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			for i, j := 0, len(l.items)-1; i < j; i, j = i+1, j-1 {
				l.items[i], l.items[j] = l.items[j], l.items[i]
			}
			return None, nil
		})
	case "sort":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if len(a) > 0 {
				return nil, TypeErrorf("sort() takes no positional arguments")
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
					return nil, TypeErrorf("'%s' is an invalid keyword argument for sort()", kw.Name)
				}
			}
			var kf func(Value) (Value, error)
			if keyFn != nil {
				if _, isNone := keyFn.(*noneType); !isNone {
					kf = func(v Value) (Value, error) {
						return Call(keyFn, []Value{v}, nil)
					}
				}
			}
			if err := SortValues(l.items, kf, reverse); err != nil {
				return nil, err
			}
			return None, nil
		})
	}
	return nil, false
}

// ---------------------------------------------------------------------------
// tuple methods

func tupleMethod(t *Tuple, name string) (Value, bool) {
	qual := "tuple." + name
	switch name {
	case "count":
		return newMethod(name, t, func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			n := 0
			for _, it := range t.items {
				eq, err := eqValues(a[0], it)
				if err != nil {
					return nil, err
				}
				if eq {
					n++
				}
			}
			return NewInt(int64(n)), nil
		}), true
	case "index":
		return newMethod(name, t, func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 3); err != nil {
				return nil, err
			}
			start, err := optIndex(argAt(a, 1), 0)
			if err != nil {
				return nil, err
			}
			end, err := optIndex(argAt(a, 2), len(t.items))
			if err != nil {
				return nil, err
			}
			start, end = clipRange(start, end, len(t.items))
			for i := start; i < end; i++ {
				eq, err := eqValues(a[0], t.items[i])
				if err != nil {
					return nil, err
				}
				if eq {
					return NewInt(int64(i)), nil
				}
			}
			return nil, ValueErrorf("tuple.index(x): x not in tuple")
		}), true
	}
	return nil, false
}

// ---------------------------------------------------------------------------
// dict methods

func dictMethod(d *Dict, name string) (Value, bool) {
	qual := "dict." + name
	mk := func(fn func(args []Value, kwargs []Keyword) (Value, error)) (Value, bool) {
		return newMethod(name, d, fn), true
	}
	switch name {
	case "clear":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			d.entries = nil
			return None, nil
		})
	case "copy":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			if d.IsScope() {
				return d.ScopeCopy(), nil
			}
			return d.Copy(), nil
		})
	case "fromkeys":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 2); err != nil {
				return nil, err
			}
			items, err := Iterate(a[0])
			if err != nil {
				return nil, err
			}
			val := Value(None)
			if len(a) > 1 {
				val = a[1]
			}
			out := NewEmptyDict()
			for _, it := range items {
				if err := out.SetItem(it, val); err != nil {
					return nil, err
				}
			}
			return out, nil
		})
	case "get":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 2); err != nil {
				return nil, err
			}
			if d.IsScope() {
				if s, ok := a[0].(*Str); ok {
					if v, found := d.ScopeGet(s.s); found {
						return v, nil
					}
					if len(a) > 1 {
						return a[1], nil
					}
					return None, nil
				}
			}
			v, found, err := d.GetItem(a[0])
			if err != nil {
				return nil, err
			}
			if found {
				return v, nil
			}
			if len(a) > 1 {
				return a[1], nil
			}
			return None, nil
		})
	case "items":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			return &DictView{d: d, kind: viewItems}, nil
		})
	case "keys":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			return &DictView{d: d, kind: viewKeys}, nil
		})
	case "values":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			return &DictView{d: d, kind: viewValues}, nil
		})
	case "pop":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 2); err != nil {
				return nil, err
			}
			v, found, err := d.GetItem(a[0])
			if err != nil {
				return nil, err
			}
			if found {
				if _, err := d.DelItem(a[0]); err != nil {
					return nil, err
				}
				return v, nil
			}
			if len(a) > 1 {
				return a[1], nil
			}
			return nil, KeyErrorV(a[0])
		})
	case "popitem":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			if len(d.entries) == 0 {
				return nil, NewExc(KeyErrorType, NewStr("popitem(): dictionary is empty"))
			}
			e := d.entries[len(d.entries)-1]
			d.entries = d.entries[:len(d.entries)-1]
			return NewTuple(e.key, e.val), nil
		})
	case "setdefault":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 2); err != nil {
				return nil, err
			}
			v, found, err := d.GetItem(a[0])
			if err != nil {
				return nil, err
			}
			if found {
				return v, nil
			}
			val := Value(None)
			if len(a) > 1 {
				val = a[1]
			}
			if err := d.SetItem(a[0], val); err != nil {
				return nil, err
			}
			return val, nil
		})
	case "update":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if len(a) > 1 {
				return nil, TypeErrorf("update expected at most 1 argument, got %d", len(a))
			}
			if len(a) == 1 {
				switch t := a[0].(type) {
				case *Dict:
					for _, e := range t.entries {
						if err := d.SetItem(e.key, e.val); err != nil {
							return nil, err
						}
					}
				default:
					items, err := Iterate(a[0])
					if err != nil {
						return nil, err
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
			for _, kw := range k {
				if err := d.SetItem(NewStr(kw.Name), kw.Value); err != nil {
					return nil, err
				}
			}
			return None, nil
		})
	}
	return nil, false
}

func scopeMethod(d *Dict, name string) (Value, bool) {
	switch name {
	case "get_name":
		return newMethod(name, d, func(a []Value, k []Keyword) (Value, error) {
			if len(a) != 1 {
				return nil, TypeErrorf("get_name() takes exactly one argument (%d given)", len(a))
			}
			s, ok := a[0].(*Str)
			if !ok {
				return nil, TypeErrorf("get_name() argument must be str")
			}
			v, found := d.ScopeGet(s.s)
			if !found {
				return nil, NameErrorf("%s", s.s)
			}
			return v, nil
		}), true
	case "set_local", "setLocal":
		return newMethod(name, d, func(a []Value, k []Keyword) (Value, error) {
			if len(a) != 2 {
				return nil, TypeErrorf("set_local() takes exactly 2 arguments (%d given)", len(a))
			}
			return None, d.SetItem(a[0], a[1])
		}), true
	case "set_global", "setGlobal":
		return newMethod(name, d, func(a []Value, k []Keyword) (Value, error) {
			if len(a) != 2 {
				return nil, TypeErrorf("set_global() takes exactly 2 arguments (%d given)", len(a))
			}
			s, ok := a[0].(*Str)
			if !ok {
				return nil, TypeErrorf("set_global() argument must be str")
			}
			d.ScopeSetGlobal(s.s, a[1])
			return None, nil
		}), true
	case "vars":
		return d, true
	}
	return nil, false
}

// ---------------------------------------------------------------------------
// set methods

func setMethod(s *Set, name string) (Value, bool) {
	qual := "set." + name
	if s.frozen {
		switch name {
		case "add", "clear", "difference_update", "discard",
			"intersection_update", "pop", "remove",
			"symmetric_difference_update", "update":
			return nil, false
		}
	}
	mk := func(fn func(args []Value, kwargs []Keyword) (Value, error)) (Value, bool) {
		return newMethod(name, s, fn), true
	}
	switch name {
	case "add":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			return None, s.Add(a[0])
		})
	case "clear":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			s.Clear()
			return None, nil
		})
	case "copy":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			return s.Copy(), nil
		})
	case "difference":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			return setDifference(s, a)
		})
	case "difference_update":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			other, err := setDifference(s, a)
			if err != nil {
				return nil, err
			}
			replaceSet(s, other.(*Set))
			return None, nil
		})
	case "discard":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			_, err := s.Discard(a[0])
			return None, err
		})
	case "intersection":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			return setIntersection(s, a)
		})
	case "intersection_update":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			other, err := setIntersection(s, a)
			if err != nil {
				return nil, err
			}
			replaceSet(s, other.(*Set))
			return None, nil
		})
	case "isdisjoint":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			items, err := setArgItems(a[0])
			if err != nil {
				return nil, err
			}
			for _, it := range items {
				ok, err := s.Contains(it)
				if err != nil {
					return nil, err
				}
				if ok {
					return False, nil
				}
			}
			return True, nil
		})
	case "issubset":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			other, err := setFromArg(a[0])
			if err != nil {
				return nil, err
			}
			b, err := s.IsSubset(other)
			return NewBool(b), err
		})
	case "issuperset":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			other, err := setFromArg(a[0])
			if err != nil {
				return nil, err
			}
			b, err := other.IsSubset(s)
			return NewBool(b), err
		})
	case "pop":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := noArgs(qual, a, k); err != nil {
				return nil, err
			}
			return s.Pop()
		})
	case "remove":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			ok, err := s.Discard(a[0])
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, KeyErrorV(a[0])
			}
			return None, nil
		})
	case "symmetric_difference":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			other, err := setFromArg(a[0])
			if err != nil {
				return nil, err
			}
			return setSymmetricDifference(s, other)
		})
	case "symmetric_difference_update":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs(qual, a, k, 1, 1); err != nil {
				return nil, err
			}
			other, err := setFromArg(a[0])
			if err != nil {
				return nil, err
			}
			out, err := setSymmetricDifference(s, other)
			if err != nil {
				return nil, err
			}
			replaceSet(s, out.(*Set))
			return None, nil
		})
	case "union":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			return setUnion(s, a)
		})
	case "update":
		return mk(func(a []Value, k []Keyword) (Value, error) {
			for _, arg := range a {
				items, err := setArgItems(arg)
				if err != nil {
					return nil, err
				}
				for _, it := range items {
					if err := s.Add(it); err != nil {
						return nil, err
					}
				}
			}
			return None, nil
		})
	}
	return nil, false
}

func replaceSet(dst, src *Set) {
	frozen := dst.frozen
	*dst = *src
	dst.frozen = frozen
}

func setArgItems(v Value) ([]Value, error) {
	if s, ok := v.(*Set); ok {
		return s.List(), nil
	}
	return Iterate(v)
}

func setFromArg(v Value) (*Set, error) {
	if s, ok := v.(*Set); ok {
		return s, nil
	}
	items, err := Iterate(v)
	if err != nil {
		return nil, TypeErrorf("'%s' object is not iterable", TypeName(v))
	}
	return SetFromValues(items, false)
}

func setUnion(s *Set, others []Value) (Value, error) {
	out := s.Copy()
	out.frozen = s.frozen
	for _, o := range others {
		items, err := setArgItems(o)
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			if err := out.Add(it); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func setIntersection(s *Set, others []Value) (Value, error) {
	cur := s
	for _, o := range others {
		other, err := setFromArg(o)
		if err != nil {
			return nil, err
		}
		next := NewSet()
		for _, it := range cur.List() {
			ok, err := other.Contains(it)
			if err != nil {
				return nil, err
			}
			if ok {
				if err := next.Add(it); err != nil {
					return nil, err
				}
			}
		}
		cur = next
	}
	if cur == s {
		cur = s.Copy()
	}
	cur.frozen = s.frozen
	return cur, nil
}

func setDifference(s *Set, others []Value) (Value, error) {
	out := NewSet()
	out.frozen = s.frozen
	for _, it := range s.List() {
		found := false
		for _, o := range others {
			other, err := setFromArg(o)
			if err != nil {
				return nil, err
			}
			ok, err := other.Contains(it)
			if err != nil {
				return nil, err
			}
			if ok {
				found = true
				break
			}
		}
		if !found {
			if err := out.Add(it); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func setSymmetricDifference(a *Set, b *Set) (Value, error) {
	out := NewSet()
	out.frozen = a.frozen
	for _, it := range a.List() {
		ok, err := b.Contains(it)
		if err != nil {
			return nil, err
		}
		if !ok {
			if err := out.Add(it); err != nil {
				return nil, err
			}
		}
	}
	for _, it := range b.List() {
		ok, err := a.Contains(it)
		if err != nil {
			return nil, err
		}
		if !ok {
			if err := out.Add(it); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// range attributes

func rangeAttr(r *Range, name string) (Value, bool) {
	switch name {
	case "start":
		return bigToValue(r.start), true
	case "stop":
		return bigToValue(r.stop), true
	case "step":
		return bigToValue(r.step), true
	case "count":
		return newMethod(name, r, func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs("range.count", a, k, 1, 1); err != nil {
				return nil, err
			}
			ok, err := rangeContains(r, a[0])
			if err != nil {
				return nil, err
			}
			if ok {
				return NewInt(1), nil
			}
			return NewInt(0), nil
		}), true
	case "index":
		return newMethod(name, r, func(a []Value, k []Keyword) (Value, error) {
			if err := posArgs("range.index", a, k, 1, 1); err != nil {
				return nil, err
			}
			items, err := Iterate(r)
			if err != nil {
				return nil, err
			}
			for i, it := range items {
				eq, err := eqValues(a[0], it)
				if err != nil {
					return nil, err
				}
				if eq {
					return NewInt(int64(i)), nil
				}
			}
			rp, _ := Repr(a[0])
			return nil, ValueErrorf("%s is not in range", rp)
		}), true
	}
	return nil, false
}
