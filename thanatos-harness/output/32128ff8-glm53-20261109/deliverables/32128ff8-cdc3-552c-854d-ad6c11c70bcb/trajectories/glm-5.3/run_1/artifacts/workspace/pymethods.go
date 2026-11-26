package jinja

import (
	"strings"
	"unicode"
)

// pyMethod is a bound method of a builtin value.
type pyMethod func(args []Value, kwargs *Dict) (Value, *Error)

// methodCheck reproduces the argument errors of the original's C
// methods for the common shapes.
func methodCheck(name string, args []Value, kwargs *Dict, min, max int) *Error {
	if len(args) < min {
		return typeError("%s expected at least %d argument%s, got %d",
			name, min, pluralArg(min), len(args))
	}
	if max >= 0 && len(args) > max {
		return typeError("%s takes at most %d argument%s (%d given)",
			name, max, pluralArg(max), len(args))
	}
	return nil
}

// strMethod resolves a method on a string or Markup value.
func strMethod(x strT, name string) (Value, bool) {
	esc := x.esc
	recv := "str"
	if esc {
		recv = "Markup"
	}
	mk := func(f pyMethod) Value { return methodValueRecv(recv, name, f) }
	switch name {
	case "capitalize":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("capitalize", args, kw, 0, 0); err != nil {
				return nil, err
			}
			return strWrap(esc, pyCapitalize(x.s)), nil
		}), true
	case "casefold":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("casefold", args, kw, 0, 0); err != nil {
				return nil, err
			}
			return strWrap(esc, pyCasefold(x.s)), nil
		}), true
	case "center":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("center", args, kw, 1, 2); err != nil {
				return nil, err
			}
			n, err := indexArg(args[0])
			if err != nil {
				return nil, err
			}
			fill, err := fillArg(args, 1)
			if err != nil {
				return nil, err
			}
			if esc && len(args) > 1 && !hasHTML(args[1]) {
				// Markup.center escapes the fill character
				fill = escapeHTML(fill)
			}
			r := []rune(x.s)
			width := int(n)
			if width <= len(r) {
				return strWrap(esc, x.s), nil
			}
			total := width - len(r)
			left := total / 2
			out := strings.Repeat(fill, left) + x.s + strings.Repeat(fill, total-left)
			return strWrap(esc, out), nil
		}), true
	case "count":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("count", args, kw, 1, 3); err != nil {
				return nil, err
			}
			n, err := strCount(x.s, args)
			if err != nil {
				return nil, err
			}
			return newInt(n), nil
		}), true
	case "endswith":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("endswith", args, kw, 1, 3); err != nil {
				return nil, err
			}
			b, err := endsStartsWith(x.s, args, true)
			if err != nil {
				return nil, err
			}
			return boolT(b), nil
		}), true
	case "expandtabs":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("expandtabs", args, kw, 0, 1); err != nil {
				return nil, err
			}
			tabsize := 8
			if len(args) > 0 {
				n, err := indexArg(args[0])
				if err != nil {
					return nil, err
				}
				tabsize = int(n)
			}
			return strWrap(esc, expandTabs(x.s, tabsize)), nil
		}), true
	case "find", "rfind", "index", "rindex":
		isR := name == "rfind" || name == "rindex"
		isIdx := name == "index" || name == "rindex"
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck(name, args, kw, 1, 3); err != nil {
				return nil, err
			}
			n, found, err := strFind(x.s, args, isR)
			if err != nil {
				return nil, err
			}
			if !found && isIdx {
				return nil, valueError("substring not found")
			}
			return newInt(n), nil
		}), true
	case "format":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			s, err := strFormat(x.s, esc, args, kw, nil)
			if err != nil {
				return nil, err
			}
			return strWrap(esc, s), nil
		}), true
	case "format_map":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("format_map", args, kw, 1, 1); err != nil {
				return nil, err
			}
			s, err := strFormatMap(x.s, args[0], nil)
			if err != nil {
				return nil, err
			}
			return strWrap(esc, s), nil
		}), true
	case "isalnum", "isalpha", "isascii", "isdecimal", "isdigit", "isidentifier",
		"islower", "isnumeric", "isprintable", "isspace", "istitle", "isupper":
		check, ok := strCheckMethod(name, x.s)
		if !ok {
			return nil, false
		}
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck(name, args, kw, 0, 0); err != nil {
				return nil, err
			}
			return boolT(check()), nil
		}), true
	case "join":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("join", args, kw, 1, 1); err != nil {
				return nil, err
			}
			items, ok, jerr := joinItems(args[0])
			if jerr != nil {
				return nil, jerr
			}
			if !ok {
				return nil, typeError("can only join an iterable")
			}
			var parts []string
			for _, it := range items {
				s, isStr := it.(strT)
				if !isStr {
					if u, isU := it.(*undefinedT); isU {
						return nil, u.fail(nil)
					}
					return nil, typeError("sequence item %d: expected str instance, %s found",
						len(parts), quoteStr(TypeName(it)))
				}
				parts = append(parts, s.s)
			}
			return strWrap(esc, strings.Join(parts, x.s)), nil
		}), true
	case "ljust", "rjust":
		isR := name == "rjust"
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck(name, args, kw, 1, 2); err != nil {
				return nil, err
			}
			n, err := indexArg(args[0])
			if err != nil {
				return nil, err
			}
			fill, err := fillArg(args, 1)
			if err != nil {
				return nil, err
			}
			if esc && len(args) > 1 && !hasHTML(args[1]) {
				// Markup.ljust/rjust escape the fill character
				fill = escapeHTML(fill)
			}
			r := []rune(x.s)
			width := int(n)
			if width <= len(r) {
				return strWrap(esc, x.s), nil
			}
			pad := strings.Repeat(fill, width-len(r))
			if isR {
				return strWrap(esc, x.s+pad), nil
			}
			return strWrap(esc, pad+x.s), nil
		}), true
	case "lower":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("lower", args, kw, 0, 0); err != nil {
				return nil, err
			}
			return strWrap(esc, pyLower(x.s)), nil
		}), true
	case "lstrip", "rstrip", "strip":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck(name, args, kw, 0, 1); err != nil {
				return nil, err
			}
			if len(args) == 0 || args[0] == None() {
				return strWrap(esc, pyStrip(x.s, name)), nil
			}
			chars, ok := strArg(args[0])
			if !ok {
				return nil, typeError("%s() arg must be str, %s, or None", name, quoteStr(TypeName(args[0])))
			}
			return strWrap(esc, pyStripChars(x.s, name, chars)), nil
		}), true
	case "partition", "rpartition":
		isR := name == "rpartition"
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck(name, args, kw, 1, 1); err != nil {
				return nil, err
			}
			sep, ok := strArg(args[0])
			if !ok {
				return nil, typeError("must be str, not %s", TypeName(args[0]))
			}
			if sep == "" {
				return nil, valueError("empty separator")
			}
			var i int
			if isR {
				i = strings.LastIndex(x.s, sep)
			} else {
				i = strings.Index(x.s, sep)
			}
			if i < 0 {
				if isR {
					return tupleOf(strWrap(esc, ""), strWrap(esc, ""), strWrap(esc, x.s)), nil
				}
				return tupleOf(strWrap(esc, x.s), strWrap(esc, ""), strWrap(esc, "")), nil
			}
			return tupleOf(strWrap(esc, x.s[:i]), strWrap(esc, sep),
				strWrap(esc, x.s[i+len(sep):])), nil
		}), true
	case "removeprefix", "removesuffix":
		isPre := name == "removeprefix"
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck(name, args, kw, 1, 1); err != nil {
				return nil, err
			}
			sep, ok := strArg(args[0])
			if !ok {
				return nil, typeError("must be str, not %s", TypeName(args[0]))
			}
			if sep == "" {
				return strWrap(esc, x.s), nil
			}
			if isPre && strings.HasPrefix(x.s, sep) {
				return strWrap(esc, x.s[len(sep):]), nil
			}
			if !isPre && strings.HasSuffix(x.s, sep) {
				return strWrap(esc, x.s[:len(x.s)-len(sep)]), nil
			}
			return strWrap(esc, x.s), nil
		}), true
	case "replace":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("replace", args, kw, 2, 3); err != nil {
				return nil, err
			}
			old, ok1 := strArg(args[0])
			nw, ok2 := strArg(args[1])
			if !ok1 {
				return nil, typeError("replace() argument 1 must be str, not %s", TypeName(args[0]))
			}
			if !ok2 {
				return nil, typeError("replace() argument 2 must be str, not %s", TypeName(args[1]))
			}
			count := -1
			if len(args) > 2 {
				n, err := indexArg(args[2])
				if err != nil {
					return nil, err
				}
				count = int(n)
			}
			if old == nw {
				return strWrap(esc, x.s), nil
			}
			if esc && !hasHTML(args[1]) {
				// Markup.replace escapes the new text
				nw = escapeHTML(nw)
			}
			return strWrap(esc, strings.Replace(x.s, old, nw, count)), nil
		}), true
	case "split", "rsplit":
		isR := name == "rsplit"
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck(name, args, kw, 0, 2); err != nil {
				return nil, err
			}
			var sep Value
			if len(args) > 0 {
				sep = args[0]
			}
			maxsplit := -1
			if len(args) > 1 {
				n, err := indexArg(args[1])
				if err != nil {
					return nil, err
				}
				maxsplit = int(n)
			}
			if sep == nil || sep == None() {
				parts := pyWhitespaceSplit(x.s, maxsplit, isR)
				out := make([]Value, 0, len(parts))
				for _, p := range parts {
					out = append(out, strWrap(esc, p))
				}
				return &listT{items: out}, nil
			}
			sepS, ok := strArg(sep)
			if !ok {
				return nil, typeError("must be str or None, not %s", TypeName(sep))
			}
			if sepS == "" {
				return nil, valueError("empty separator")
			}
			var parts []string
			if isR {
				parts = splitSepR(x.s, sepS, maxsplit)
			} else if maxsplit < 0 {
				parts = strings.Split(x.s, sepS)
			} else {
				parts = strings.SplitN(x.s, sepS, maxsplit+1)
			}
			out := make([]Value, 0, len(parts))
			for _, p := range parts {
				out = append(out, strWrap(esc, p))
			}
			return &listT{items: out}, nil
		}), true
	case "splitlines":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("splitlines", args, kw, 0, 1); err != nil {
				return nil, err
			}
			keep := false
			if len(args) > 0 {
				b, err := Truthy(args[0])
				if err != nil {
					return nil, err2Error(err)
				}
				keep = b
			}
			lines := pySplitLines(x.s, keep)
			out := make([]Value, 0, len(lines))
			for _, p := range lines {
				out = append(out, strWrap(esc, p))
			}
			return &listT{items: out}, nil
		}), true
	case "startswith":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("startswith", args, kw, 1, 3); err != nil {
				return nil, err
			}
			b, err := endsStartsWith(x.s, args, false)
			if err != nil {
				return nil, err
			}
			return boolT(b), nil
		}), true
	case "swapcase":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("swapcase", args, kw, 0, 0); err != nil {
				return nil, err
			}
			return strWrap(esc, pySwapcase(x.s)), nil
		}), true
	case "title":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("title", args, kw, 0, 0); err != nil {
				return nil, err
			}
			return strWrap(esc, pyTitle(x.s)), nil
		}), true
	case "upper":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("upper", args, kw, 0, 0); err != nil {
				return nil, err
			}
			return strWrap(esc, pyUpper(x.s)), nil
		}), true
	case "zfill":
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			if err := methodCheck("zfill", args, kw, 1, 1); err != nil {
				return nil, err
			}
			n, err := indexArg(args[0])
			if err != nil {
				return nil, err
			}
			r := []rune(x.s)
			width := int(n)
			if width <= len(r) {
				return strWrap(esc, x.s), nil
			}
			out := strings.Repeat("0", width-len(r))
			if len(r) > 0 && (r[0] == '-' || r[0] == '+') {
				return strWrap(esc, string(r[0])+out+x.s[1:]), nil
			}
			return strWrap(esc, out+x.s), nil
		}), true
	case "escape":
		if !esc {
			return nil, false
		}
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			return x, nil
		}), true
	case "unescape":
		if !esc {
			return nil, false
		}
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			return mkStr(htmlUnescape(x.s)), nil
		}), true
	case "striptags":
		if !esc {
			return nil, false
		}
		return mk(func(args []Value, kw *Dict) (Value, *Error) {
			return mkMk(stripTags(x.s)), nil
		}), true
	}
	return nil, false
}

// fillArg reads the fill character argument at index i.
func fillArg(args []Value, i int) (string, *Error) {
	fill := " "
	if len(args) > i {
		s, ok := strArg(args[i])
		if !ok {
			return "", typeError("The fill character must be exactly one character long")
		}
		if len([]rune(s)) != 1 {
			return "", typeError("The fill character must be exactly one character long")
		}
		fill = s
	}
	return fill, nil
}

// joinItems collects the items of a join argument, strings included.
func joinItems(v Value) ([]Value, bool, *Error) {
	if s, ok := v.(strT); ok {
		r := []rune(s.s)
		out := make([]Value, 0, len(r))
		for _, c := range r {
			out = append(out, mkStr(string(c)))
		}
		return out, true, nil
	}
	if isUndefined(v) {
		return nil, false, nil
	}
	items, ok, gerr := iterableItems(v, true)
	if gerr != nil {
		return nil, false, gerr
	}
	if ok {
		return items, true, nil
	}
	return nil, false, nil
}

// strCheckMethod builds the is*() checks of str.
func strCheckMethod(name, s string) (func() bool, bool) {
	r := []rune(s)
	switch name {
	case "isalnum":
		return func() bool {
			if len(r) == 0 {
				return false
			}
			for _, c := range r {
				if !isAlnumRune(c) {
					return false
				}
			}
			return true
		}, true
	case "isalpha":
		return func() bool {
			if len(r) == 0 {
				return false
			}
			for _, c := range r {
				if !isAlphaRune(c) {
					return false
				}
			}
			return true
		}, true
	case "isascii":
		return func() bool {
			for _, c := range r {
				if c > 127 {
					return false
				}
			}
			return true
		}, true
	case "isdecimal":
		return func() bool {
			if len(r) == 0 {
				return false
			}
			for _, c := range r {
				if !unicode.Is(unicode.Nd, c) {
					return false
				}
			}
			return true
		}, true
	case "isdigit":
		return func() bool {
			if len(r) == 0 {
				return false
			}
			for _, c := range r {
				if !isDigitRune(c) {
					return false
				}
			}
			return true
		}, true
	case "isidentifier":
		return func() bool {
			if len(r) == 0 {
				return false
			}
			if !isIdentStart(r[0]) {
				return false
			}
			for _, c := range r[1:] {
				if !isIdentCont(c) {
					return false
				}
			}
			return true
		}, true
	case "islower":
		return func() bool {
			hasCased := false
			for _, c := range r {
				if unicode.IsUpper(c) || unicode.IsTitle(c) {
					return false
				}
				if unicode.IsLower(c) {
					hasCased = true
				}
			}
			return hasCased
		}, true
	case "isnumeric":
		return func() bool {
			if len(r) == 0 {
				return false
			}
			for _, c := range r {
				if !unicode.Is(unicode.N, c) {
					return false
				}
			}
			return true
		}, true
	case "isprintable":
		return func() bool {
			for _, c := range r {
				if c != ' ' && !isPrintable(c) {
					return false
				}
			}
			return true
		}, true
	case "isspace":
		return func() bool {
			if len(r) == 0 {
				return false
			}
			for _, c := range r {
				if !isPySpace(c) {
					return false
				}
			}
			return true
		}, true
	case "istitle":
		return func() bool { return isTitleCase(s) }, true
	case "isupper":
		return func() bool {
			hasCased := false
			for _, c := range r {
				if unicode.IsLower(c) {
					return false
				}
				if unicode.IsUpper(c) || unicode.IsTitle(c) {
					hasCased = true
				}
			}
			return hasCased
		}, true
	}
	return nil, false
}

func tupleOf(items ...Value) Value {
	out := make([]Value, 0, len(items))
	for _, it := range items {
		out = append(out, it)
	}
	return tupleT{items: out}
}

// methodValue wraps a bound method as a callable value.
func methodValue(name string, fn pyMethod) Value {
	return methodValueRecv("", name, fn)
}

// methodValueRecv wraps a method of a builtin value with its
// receiver type name.
func methodValueRecv(recv, name string, fn pyMethod) Value {
	return &boundMethodT{name: name, fn: fn, recv: recv}
}

// methodValueBound wraps a method of one of the original classes, like
// LoopContext.cycle, with the class name of its receiver.
func methodValueBound(recv, name string, fn pyMethod) Value {
	return &boundMethodT{name: name, fn: fn, recv: recv, bound: true}
}

type boundMethodT struct {
	name  string
	fn    pyMethod
	recv  string
	bound bool
}

func (*boundMethodT) value() {}

func strWrap(esc bool, s string) Value {
	if esc {
		return mkMk(s)
	}
	return mkStr(s)
}

func strArg(v Value) (string, bool) {
	if s, ok := v.(strT); ok {
		return s.s, true
	}
	return "", false
}

func isAlnumRune(c rune) bool {
	return unicode.IsLetter(c) || unicode.IsDigit(c) || unicode.IsNumber(c)
}

func isAlphaRune(c rune) bool {
	return unicode.IsLetter(c)
}

// isDigitRune covers Nd plus the characters whose Numeric_Type is
// Digit, which CPython's str.isdigit reports.
func isDigitRune(c rune) bool {
	if unicode.Is(unicode.Nd, c) {
		return true
	}
	switch {
	case c == 0xb2 || c == 0xb3 || c == 0xb9:
		return true
	case c >= 0x136b && c <= 0x1371:
		return true
	case c == 0x17da || c == 0x19da:
		return true
	case c == 0x2070:
		return true
	case c >= 0x2074 && c <= 0x2079:
		return true
	case c >= 0x2080 && c <= 0x2089:
		return true
	case c >= 0x2488 && c <= 0x249b:
		return true
	case c >= 0x24ea && c <= 0x24f9:
		return true
	case c >= 0x2776 && c <= 0x2793:
		return true
	case c == 0x2cfd:
		return true
	case c >= 0x3192 && c <= 0x3195:
		return true
	case c >= 0x3220 && c <= 0x3229:
		return true
	case c >= 0x3248 && c <= 0x324f:
		return true
	}
	return false
}

func isLineBreak(c rune) bool {
	switch c {
	case '\n', '\r', '\v', '\f', 0x85, 0x1c, 0x1d, 0x1e, 0x2028, 0x2029:
		return true
	}
	return false
}

func pyStrip(s, which string) string {
	switch which {
	case "strip":
		return strings.TrimFunc(s, isPySpace)
	case "lstrip":
		return strings.TrimLeftFunc(s, isPySpace)
	}
	return strings.TrimRightFunc(s, isPySpace)
}

func pyStripChars(s, which, chars string) string {
	f := func(r rune) bool { return strings.ContainsRune(chars, r) }
	switch which {
	case "strip":
		return strings.TrimFunc(s, f)
	case "lstrip":
		return strings.TrimLeftFunc(s, f)
	}
	return strings.TrimRightFunc(s, f)
}

func splitSepR(s, sep string, maxsplit int) []string {
	parts := strings.Split(s, sep)
	if maxsplit < 0 || len(parts) <= maxsplit {
		return parts
	}
	head := strings.Join(parts[:len(parts)-maxsplit], sep)
	out := []string{head}
	out = append(out, parts[len(parts)-maxsplit:]...)
	return out
}

// isPySpace reports Python whitespace: the lexer regex whitespace and
// str.isspace both cover it.
func isPySpace(c rune) bool {
	switch c {
	case ' ', '\t', '\n', '\r', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0xa0:
		return true
	}
	return unicode.In(c, unicode.Zs)
}

func isIdentCont(c rune) bool {
	return c == '_' || unicode.IsLetter(c) || unicode.IsDigit(c) || unicode.In(c, unicode.Nl, unicode.No, unicode.Mn, unicode.Mc)
}
