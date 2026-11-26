package jinja

import (
	"strings"
	"unicode"
)

func isPySpaceRune(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}

var upperSpecial = map[rune]string{
	'ß': "SS", 'ﬀ': "FF", 'ﬁ': "FI", 'ﬂ': "FL", 'ﬃ': "FFI", 'ﬄ': "FFL", 'ﬅ': "ST", 'ﬆ': "ST",
	'ŉ': "ʼN", 'ǰ': "J̌", 'ẖ': "H̱", 'ẗ': "T̈", 'ẘ': "W̊", 'ẙ': "Y̊", 'ẚ': "Aʾ",
}

func pyUpper(s string) string {
	var b strings.Builder
	for _, r := range s {
		if sp, ok := upperSpecial[r]; ok {
			b.WriteString(sp)
			continue
		}
		b.WriteRune(unicode.ToUpper(r))
	}
	return b.String()
}

func pyLower(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == 'İ' {
			b.WriteString("i\u0307")
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

func pyCasefold(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case 'ß':
			b.WriteString("ss")
			continue
		case 'ς':
			b.WriteRune('σ')
			continue
		case 'ﬁ':
			b.WriteString("fi")
			continue
		}
		b.WriteRune(unicode.ToLower(unicode.ToUpper(r)))
	}
	return b.String()
}

func pyCapitalize(s string) string {
	runes := []rune(s)
	if len(runes) == 0 {
		return s
	}
	var b strings.Builder
	first := runes[0]
	if sp, ok := upperSpecial[first]; ok {
		b.WriteString(sp)
	} else {
		b.WriteRune(unicode.ToTitle(first))
	}
	b.WriteString(pyLower(string(runes[1:])))
	return b.String()
}

func isCased(r rune) bool {
	return unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r)
}

func pyTitle(s string) string {
	var b strings.Builder
	prevCased := false
	for _, r := range s {
		if isCased(r) {
			if prevCased {
				b.WriteRune(unicode.ToLower(r))
			} else {
				b.WriteRune(unicode.ToTitle(r))
			}
			prevCased = true
			continue
		}
		b.WriteRune(r)
		prevCased = false
	}
	return b.String()
}

func pySwapcase(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsUpper(r) || unicode.IsTitle(r):
			b.WriteRune(unicode.ToLower(r))
		case unicode.IsLower(r):
			if sp, ok := upperSpecial[r]; ok {
				b.WriteString(sp)
			} else {
				b.WriteRune(unicode.ToUpper(r))
			}
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func pySplitWhitespace(s string, maxsplit int) []string {
	var out []string
	runes := []rune(s)
	i := 0
	for i < len(runes) {
		for i < len(runes) && isPySpaceRune(runes[i]) {
			i++
		}
		if i >= len(runes) {
			break
		}
		if maxsplit >= 0 && len(out) == maxsplit {
			out = append(out, string(runes[i:]))
			return out
		}
		start := i
		for i < len(runes) && !isPySpaceRune(runes[i]) {
			i++
		}
		out = append(out, string(runes[start:i]))
	}
	return out
}

func pyRSplitWhitespace(s string, maxsplit int) []string {
	if maxsplit < 0 {
		return pySplitWhitespace(s, -1)
	}
	runes := []rune(s)
	var out []string
	i := len(runes) - 1
	for i >= 0 {
		for i >= 0 && isPySpaceRune(runes[i]) {
			i--
		}
		if i < 0 {
			break
		}
		if len(out) == maxsplit {
			out = append([]string{string(runes[:i+1])}, out...)
			return out
		}
		end := i + 1
		for i >= 0 && !isPySpaceRune(runes[i]) {
			i--
		}
		out = append([]string{string(runes[i+1 : end])}, out...)
	}
	return out
}

func pySplitSep(s, sep string, maxsplit int) []string {
	if maxsplit < 0 {
		return strings.Split(s, sep)
	}
	return strings.SplitN(s, sep, maxsplit+1)
}

func pyRSplitSep(s, sep string, maxsplit int) []string {
	if maxsplit < 0 {
		return strings.Split(s, sep)
	}
	var out []string
	rest := s
	for maxsplit > 0 {
		idx := strings.LastIndex(rest, sep)
		if idx < 0 {
			break
		}
		out = append([]string{rest[idx+len(sep):]}, out...)
		rest = rest[:idx]
		maxsplit--
	}
	return append([]string{rest}, out...)
}

var lineBreaks = []string{"\r\n", "\n", "\r", "\v", "\f", "\x1c", "\x1d", "\x1e", "\u0085", "\u2028", "\u2029"}

func pySplitlines(s string, keepends bool) []string {
	var out []string
	start := 0
	i := 0
	for i < len(s) {
		matched := ""
		for _, br := range lineBreaks {
			if strings.HasPrefix(s[i:], br) {
				matched = br
				break
			}
		}
		if matched == "" {
			i++
			continue
		}
		if keepends {
			out = append(out, s[start:i+len(matched)])
		} else {
			out = append(out, s[start:i])
		}
		i += len(matched)
		start = i
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

func pyExpandtabs(s string, tabsize int) string {
	var b strings.Builder
	col := 0
	for _, r := range s {
		switch r {
		case '\t':
			if tabsize > 0 {
				n := tabsize - col%tabsize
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
	return b.String()
}

func pyZfill(s string, width int) string {
	runes := []rune(s)
	if len(runes) >= width {
		return s
	}
	pad := strings.Repeat("0", width-len(runes))
	if len(runes) > 0 && (runes[0] == '+' || runes[0] == '-') {
		return string(runes[0]) + pad + string(runes[1:])
	}
	return pad + s
}

func pyCenter(s string, width int, fill string) string {
	runes := []rune(s)
	n := width - len(runes)
	if n <= 0 {
		return s
	}
	left := n / 2
	if n%2 == 1 && len(runes)%2 == 1 {
		left = n/2 + 1
	}
	return strings.Repeat(fill, left) + s + strings.Repeat(fill, n-left)
}

func sliceBounds(length int, args []Value, from int) (int, int, error) {
	start, end := 0, length
	if len(args) > from && args[from] != Value(noneValue) {
		n, err := pyIndex(args[from], "slice")
		if err != nil {
			return 0, 0, err
		}
		if n < 0 {
			n += length
			if n < 0 {
				n = 0
			}
		}
		if n > length {
			n = length
		}
		start = n
	}
	if len(args) > from+1 && args[from+1] != Value(noneValue) {
		n, err := pyIndex(args[from+1], "slice")
		if err != nil {
			return 0, 0, err
		}
		if n < 0 {
			n += length
			if n < 0 {
				n = 0
			}
		}
		if n > length {
			n = length
		}
		end = n
	}
	if end < start {
		end = start
	}
	return start, end, nil
}

func countOccurrences(s, sub string) int {
	if sub == "" {
		return len([]rune(s)) + 1
	}
	return strings.Count(s, sub)
}

var markupEscapingMethods = map[string]bool{
	"capitalize": true, "title": true, "lower": true, "upper": true, "replace": true,
	"ljust": true, "rjust": true, "lstrip": true, "rstrip": true, "center": true,
	"strip": true, "expandtabs": true, "swapcase": true, "zfill": true, "casefold": true,
	"removeprefix": true, "removesuffix": true,
}

var markupSeqMethods = map[string]bool{
	"split": true, "rsplit": true, "splitlines": true, "partition": true, "rpartition": true,
}

var strMethodNames = map[string]bool{
	"capitalize": true, "casefold": true, "center": true, "count": true, "endswith": true,
	"expandtabs": true, "find": true, "format": true, "format_map": true, "index": true,
	"isalnum": true, "isalpha": true, "isascii": true, "isdecimal": true, "isdigit": true,
	"isidentifier": true, "islower": true, "isnumeric": true, "isprintable": true,
	"isspace": true, "istitle": true, "isupper": true, "join": true, "ljust": true,
	"lower": true, "lstrip": true, "partition": true, "removeprefix": true,
	"removesuffix": true, "replace": true, "rfind": true, "rindex": true, "rjust": true,
	"rpartition": true, "rsplit": true, "rstrip": true, "split": true, "splitlines": true,
	"startswith": true, "strip": true, "swapcase": true, "title": true, "upper": true,
	"zfill": true,
}

var markupExtraMethods = map[string]bool{
	"escape": true, "unescape": true, "striptags": true,
}

func hasStrMethod(recv strVal, name string) bool {
	if strMethodNames[name] {
		return true
	}
	return recv.html && markupExtraMethods[name]
}

func wrapStr(recv strVal, name, s string) Value {
	if recv.html && markupEscapingMethods[name] {
		return Markup(s)
	}
	return Str(s)
}

func wrapStrList(recv strVal, name string, items []string) []Value {
	out := make([]Value, len(items))
	for i, s := range items {
		if recv.html && markupSeqMethods[name] {
			out[i] = Markup(s)
		} else {
			out[i] = Str(s)
		}
	}
	return out
}

// escapeArgs escapes the str arguments of methods markupsafe wraps.
func escapeArgs(recv strVal, name string, args []Value) ([]Value, error) {
	if !recv.html || !(markupEscapingMethods[name] || markupSeqMethods[name]) {
		return args, nil
	}
	out := make([]Value, len(args))
	for i, a := range args {
		if s, ok := a.(strVal); ok && !s.html {
			out[i] = Markup(escapeString(s.s))
		} else {
			out[i] = a
		}
	}
	return out, nil
}

func noArgs(name string, args []Value, kwargs *Dict) error {
	if len(args) > 0 || (kwargs != nil && kwargs.Len() > 0) {
		return typeErrorf("str.%s() takes no arguments (%d given)", name, len(args)+kwargsLen(kwargs))
	}
	return nil
}

func kwargsLen(kwargs *Dict) int {
	if kwargs == nil {
		return 0
	}
	return kwargs.Len()
}

// argAsString extracts a str argument, reporting CPython's message for the
// method it belongs to.
func argAsString(v Value, method, what string) (string, error) {
	s, ok := asString(v)
	if !ok {
		if u, isU := v.(*undefinedVal); isU {
			return "", u.fail()
		}
		switch what {
		case "sep":
			return "", typeErrorf("must be str or None, not %s", TypeName(v))
		case "chars":
			return "", typeErrorf("%s arg must be None or str", method)
		case "fill":
			return "", typeErrorf("The fill character must be a unicode character, not %s", TypeName(v))
		case "arg1", "arg2":
			n := 1
			if what == "arg2" {
				n = 2
			}
			return "", typeErrorf("%s() argument %d must be str, not %s", method, n, TypeName(v))
		}
		return "", typeErrorf("must be str, not %s", TypeName(v))
	}
	return s, nil
}

// callStrMethod dispatches a method call on a str or Markup value.
func callStrMethod(recv strVal, name string, args []Value, kwargs *Dict) (Value, error) {
	s := recv.s
	var err error
	args, err = escapeArgs(recv, name, args)
	if err != nil {
		return nil, err
	}
	switch name {
	case "upper":
		if err := noArgs(name, args, kwargs); err != nil {
			return nil, err
		}
		return wrapStr(recv, name, pyUpper(s)), nil
	case "lower":
		if err := noArgs(name, args, kwargs); err != nil {
			return nil, err
		}
		return wrapStr(recv, name, pyLower(s)), nil
	case "casefold":
		if err := noArgs(name, args, kwargs); err != nil {
			return nil, err
		}
		return wrapStr(recv, name, pyCasefold(s)), nil
	case "capitalize":
		if err := noArgs(name, args, kwargs); err != nil {
			return nil, err
		}
		return wrapStr(recv, name, pyCapitalize(s)), nil
	case "title":
		if err := noArgs(name, args, kwargs); err != nil {
			return nil, err
		}
		return wrapStr(recv, name, pyTitle(s)), nil
	case "swapcase":
		if err := noArgs(name, args, kwargs); err != nil {
			return nil, err
		}
		return wrapStr(recv, name, pySwapcase(s)), nil
	case "strip", "lstrip", "rstrip":
		if len(args) > 1 {
			return nil, typeErrorf("str.%s() takes at most 1 argument (%d given)", name, len(args))
		}
		cut := isPySpaceRune
		if len(args) == 1 && args[0] != Value(noneValue) {
			chars, err := argAsString(args[0], name, "chars")
			if err != nil {
				return nil, err
			}
			set := map[rune]bool{}
			for _, r := range chars {
				set[r] = true
			}
			cut = func(r rune) bool { return set[r] }
		}
		var out string
		switch name {
		case "strip":
			out = strings.TrimFunc(s, cut)
		case "lstrip":
			out = strings.TrimLeftFunc(s, cut)
		default:
			out = strings.TrimRightFunc(s, cut)
		}
		return wrapStr(recv, name, out), nil
	case "center", "ljust", "rjust":
		if len(args) < 1 {
			return nil, typeErrorf("str.%s() takes at least 1 argument (0 given)", name)
		}
		width, err := pyIndex(args[0], "str")
		if err != nil {
			return nil, err
		}
		fill := " "
		if len(args) > 1 {
			f, err := argAsString(args[1], name, "fill")
			if err != nil {
				return nil, err
			}
			if len([]rune(f)) != 1 {
				return nil, typeErrorf("The fill character must be exactly one character long")
			}
			fill = f
		}
		var out string
		switch name {
		case "center":
			out = pyCenter(s, width, fill)
		case "ljust":
			out = s + strings.Repeat(fill, maxInt(0, width-len([]rune(s))))
		default:
			out = strings.Repeat(fill, maxInt(0, width-len([]rune(s)))) + s
		}
		return wrapStr(recv, name, out), nil
	case "zfill":
		if len(args) < 1 {
			return nil, typeErrorf("str.zfill() takes exactly one argument (0 given)")
		}
		width, err := pyIndex(args[0], "str")
		if err != nil {
			return nil, err
		}
		return wrapStr(recv, name, pyZfill(s, width)), nil
	case "expandtabs":
		size := 8
		if len(args) > 0 {
			n, err := pyIndex(args[0], "str")
			if err != nil {
				return nil, err
			}
			size = n
		} else if kwargs != nil {
			if v, ok := kwargs.getStr("tabsize"); ok {
				n, err := pyIndex(v, "str")
				if err != nil {
					return nil, err
				}
				size = n
			}
		}
		return wrapStr(recv, name, pyExpandtabs(s, size)), nil
	case "count":
		if len(args) < 1 {
			return nil, typeErrorf("str.count() takes at least 1 argument (0 given)")
		}
		sub, err := argAsString(args[0], "count", "sub")
		if err != nil {
			return nil, err
		}
		runes := []rune(s)
		start, end, err := sliceBounds(len(runes), args, 1)
		if err != nil {
			return nil, err
		}
		return intOf(countOccurrences(string(runes[start:end]), sub)), nil
	case "find", "rfind", "index", "rindex":
		if len(args) < 1 {
			return nil, typeErrorf("str.%s() takes at least 1 argument (0 given)", name)
		}
		sub, err := argAsString(args[0], name, "sub")
		if err != nil {
			return nil, err
		}
		runes := []rune(s)
		start, end, err := sliceBounds(len(runes), args, 1)
		if err != nil {
			return nil, err
		}
		hay := string(runes[start:end])
		var idx int
		if name == "find" || name == "index" {
			idx = strings.Index(hay, sub)
		} else {
			idx = strings.LastIndex(hay, sub)
		}
		if idx < 0 {
			if name == "index" || name == "rindex" {
				return nil, valueErrorf("substring not found")
			}
			return intOf(-1), nil
		}
		return intOf(start + len([]rune(hay[:idx]))), nil
	case "startswith", "endswith":
		if len(args) < 1 {
			return nil, typeErrorf("%s() takes at least 1 argument (0 given)", name)
		}
		runes := []rune(s)
		start, end, err := sliceBounds(len(runes), args, 1)
		if err != nil {
			return nil, err
		}
		target := string(runes[start:end])
		var prefixes []Value
		if t, ok := args[0].(*tupleVal); ok {
			prefixes = t.items
		} else {
			prefixes = []Value{args[0]}
		}
		for _, p := range prefixes {
			ps, ok := asString(p)
			if !ok {
				return nil, typeErrorf("%s first arg must be str or a tuple of str, not %s", name, TypeName(p))
			}
			if name == "startswith" && strings.HasPrefix(target, ps) {
				return Bool(true), nil
			}
			if name == "endswith" && strings.HasSuffix(target, ps) {
				return Bool(true), nil
			}
		}
		return Bool(false), nil
	case "replace":
		if len(args) < 2 {
			return nil, typeErrorf("str.replace() takes at least 2 arguments (%d given)", len(args))
		}
		old, err := argAsString(args[0], "replace", "arg1")
		if err != nil {
			return nil, err
		}
		nw, err := argAsString(args[1], "replace", "arg2")
		if err != nil {
			return nil, err
		}
		count := -1
		if len(args) > 2 {
			n, err := pyIndex(args[2], "str")
			if err != nil {
				return nil, err
			}
			count = n
		}
		var out string
		if count < 0 {
			out = strings.ReplaceAll(s, old, nw)
		} else {
			out = strings.Replace(s, old, nw, count)
		}
		return wrapStr(recv, name, out), nil
	case "split", "rsplit":
		maxsplit := -1
		var sep Value = noneValue
		if len(args) > 0 {
			sep = args[0]
		}
		if len(args) > 1 {
			n, err := pyIndex(args[1], "str")
			if err != nil {
				return nil, err
			}
			maxsplit = n
		}
		if kwargs != nil {
			if v, ok := kwargs.getStr("sep"); ok {
				sep = v
			}
			if v, ok := kwargs.getStr("maxsplit"); ok {
				n, err := pyIndex(v, "str")
				if err != nil {
					return nil, err
				}
				maxsplit = n
			}
		}
		var parts []string
		if sep == Value(noneValue) {
			if name == "split" {
				parts = pySplitWhitespace(s, maxsplit)
			} else {
				parts = pyRSplitWhitespace(s, maxsplit)
			}
		} else {
			sp, err := argAsString(sep, name, "sep")
			if err != nil {
				return nil, err
			}
			if sp == "" {
				return nil, valueErrorf("empty separator")
			}
			if name == "split" {
				parts = pySplitSep(s, sp, maxsplit)
			} else {
				parts = pyRSplitSep(s, sp, maxsplit)
			}
		}
		return newList(wrapStrList(recv, name, parts)), nil
	case "splitlines":
		keepends := false
		if len(args) > 0 {
			b, err := Truthy(args[0])
			if err != nil {
				return nil, err
			}
			keepends = b
		}
		if kwargs != nil {
			if v, ok := kwargs.getStr("keepends"); ok {
				b, err := Truthy(v)
				if err != nil {
					return nil, err
				}
				keepends = b
			}
		}
		return newList(wrapStrList(recv, name, pySplitlines(s, keepends))), nil
	case "partition", "rpartition":
		if len(args) < 1 {
			return nil, typeErrorf("str.%s() takes exactly one argument (0 given)", name)
		}
		sep, err := argAsString(args[0], name, "sub")
		if err != nil {
			return nil, err
		}
		if sep == "" {
			return nil, valueErrorf("empty separator")
		}
		var before, mid, after string
		if name == "partition" {
			if idx := strings.Index(s, sep); idx >= 0 {
				before, mid, after = s[:idx], sep, s[idx+len(sep):]
			} else {
				before, mid, after = s, "", ""
			}
		} else {
			if idx := strings.LastIndex(s, sep); idx >= 0 {
				before, mid, after = s[:idx], sep, s[idx+len(sep):]
			} else {
				before, mid, after = "", "", s
			}
		}
		items := wrapStrList(recv, name, []string{before, mid, after})
		return newTuple(items), nil
	case "removeprefix", "removesuffix":
		if len(args) < 1 {
			return nil, typeErrorf("str.%s() takes exactly one argument (0 given)", name)
		}
		p, err := argAsString(args[0], name, "sub")
		if err != nil {
			return nil, err
		}
		out := s
		if name == "removeprefix" {
			out = strings.TrimPrefix(s, p)
		} else if p != "" {
			out = strings.TrimSuffix(s, p)
		}
		return wrapStr(recv, name, out), nil
	case "join":
		if len(args) < 1 {
			return nil, typeErrorf("str.join() takes exactly one argument (0 given)")
		}
		items, err := iterate(args[0])
		if err != nil {
			return nil, err
		}
		parts := make([]string, 0, len(items))
		anyMarkup := recv.html
		for i, item := range items {
			is, ok := asString(item)
			if !ok {
				return nil, typeErrorf("sequence item %d: expected str instance, %s found", i, TypeName(item))
			}
			if recv.html && !isMarkup(item) {
				is = escapeString(is)
			}
			parts = append(parts, is)
		}
		out := strings.Join(parts, s)
		if anyMarkup {
			return Markup(out), nil
		}
		return Str(out), nil
	case "format", "format_map":
		var fargs []Value
		var fkwargs *Dict
		if name == "format" {
			fargs = args
			fkwargs = kwargs
		} else {
			if len(args) < 1 {
				return nil, typeErrorf("str.format_map() takes exactly one argument (0 given)")
			}
			d, ok := args[0].(*Dict)
			if !ok {
				return nil, typeErrorf("descriptor 'format_map' for 'str' objects doesn't apply to a '%s' object", TypeName(args[0]))
			}
			fkwargs = d
		}
		out, err := strFormat(s, fargs, fkwargs, recv.html, pyGetItem, func(v Value, n string) (Value, error) {
			r, found, err := getAttrOnValue(v, n)
			if err != nil {
				return nil, err
			}
			if !found {
				return nil, attrErrorf("'%s' object has no attribute '%s'", TypeName(v), n)
			}
			return r, nil
		})
		if err != nil {
			return nil, err
		}
		if recv.html {
			return Markup(out), nil
		}
		return Str(out), nil
	case "isalnum", "isalpha", "isascii", "isdecimal", "isdigit", "isidentifier",
		"islower", "isnumeric", "isprintable", "isspace", "istitle", "isupper":
		if err := noArgs(name, args, kwargs); err != nil {
			return nil, err
		}
		return Bool(strPredicate(name, s)), nil
	case "escape":
		return Markup(escapeString(s)), nil
	case "unescape":
		return Str(htmlUnescape(s)), nil
	case "striptags":
		return Str(stripTags(s)), nil
	}
	return nil, attrErrorf("'%s' object has no attribute '%s'", recv.typeName(), name)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func strPredicate(name, s string) bool {
	runes := []rune(s)
	switch name {
	case "isascii":
		for _, r := range runes {
			if r > 0x7f {
				return false
			}
		}
		return true
	case "isprintable":
		for _, r := range runes {
			if !isPrintableRune(r) {
				return false
			}
		}
		return true
	case "isidentifier":
		if len(runes) == 0 {
			return false
		}
		if !(unicode.IsLetter(runes[0]) || runes[0] == '_' || unicode.Is(unicode.Nl, runes[0])) {
			return false
		}
		for _, r := range runes[1:] {
			if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || unicode.Is(unicode.Mn, r) ||
				unicode.Is(unicode.Mc, r) || unicode.Is(unicode.Nd, r) || unicode.Is(unicode.Pc, r)) {
				return false
			}
		}
		return true
	}
	if len(runes) == 0 {
		return false
	}
	switch name {
	case "isalnum":
		for _, r := range runes {
			if !(unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Nl, r) || unicode.Is(unicode.No, r)) {
				return false
			}
		}
		return true
	case "isalpha":
		for _, r := range runes {
			if !unicode.IsLetter(r) {
				return false
			}
		}
		return true
	case "isdecimal":
		for _, r := range runes {
			if !unicode.Is(unicode.Nd, r) {
				return false
			}
		}
		return true
	case "isdigit":
		for _, r := range runes {
			if !(unicode.Is(unicode.Nd, r) || unicode.Is(unicode.No, r)) {
				return false
			}
		}
		return true
	case "isnumeric":
		for _, r := range runes {
			if !(unicode.Is(unicode.Nd, r) || unicode.Is(unicode.Nl, r) || unicode.Is(unicode.No, r)) {
				return false
			}
		}
		return true
	case "isspace":
		for _, r := range runes {
			if !isPySpaceRune(r) {
				return false
			}
		}
		return true
	case "islower":
		hasCased := false
		for _, r := range runes {
			if unicode.IsUpper(r) || unicode.IsTitle(r) {
				return false
			}
			if isCased(r) {
				hasCased = true
			}
		}
		return hasCased
	case "isupper":
		hasCased := false
		for _, r := range runes {
			if unicode.IsLower(r) || unicode.IsTitle(r) {
				return false
			}
			if isCased(r) {
				hasCased = true
			}
		}
		return hasCased
	case "istitle":
		hasCased := false
		prevCased := false
		for _, r := range runes {
			switch {
			case unicode.IsUpper(r) || unicode.IsTitle(r):
				if prevCased {
					return false
				}
				prevCased = true
				hasCased = true
			case unicode.IsLower(r):
				if !prevCased {
					return false
				}
				hasCased = true
			default:
				prevCased = false
			}
		}
		return hasCased
	}
	return false
}
