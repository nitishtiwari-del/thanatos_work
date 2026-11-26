// Python str semantics: repr, and the str methods the original reaches.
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
	"strings"
	"unicode"
)

// strRepr implements repr(s) for str values.
func strRepr(s *pyStrT) string {
	quote := byte('\'')
	if strings.ContainsRune(s.v, '\'') && !strings.ContainsRune(s.v, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, r := range s.v {
		switch r {
		case '\\':
			b.WriteString("\\\\")
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case '\t':
			b.WriteString("\\t")
		case rune(quote):
			b.WriteByte('\\')
			b.WriteRune(r)
		default:
			if r < 0x20 || r == 0x7f {
				b.WriteString("\\x")
				const hexd = "0123456789abcdef"
				b.WriteByte(hexd[(r>>4)&0xf])
				b.WriteByte(hexd[r&0xf])
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte(quote)
	return b.String()
}

func bytesRepr(b []byte) string {
	var out strings.Builder
	out.WriteString("b'")
	for _, c := range b {
		switch c {
		case '\\':
			out.WriteString("\\\\")
		case '\'':
			out.WriteString("\\'")
		case '\n':
			out.WriteString("\\n")
		case '\r':
			out.WriteString("\\r")
		case '\t':
			out.WriteString("\\t")
		default:
			if c < 0x20 || c >= 0x7f {
				const hexd = "0123456789abcdef"
				out.WriteString("\\x")
				out.WriteByte(hexd[c>>4])
				out.WriteByte(hexd[c&0xf])
			} else {
				out.WriteByte(c)
			}
		}
	}
	out.WriteString("'")
	return out.String()
}

func seqRepr(items []Value, open, close string, self Value) (string, error) {
	parts := make([]string, 0, len(items))
	for _, it := range items {
		r, err := reprOf(it)
		if err != nil {
			return "", err
		}
		parts = append(parts, r)
	}
	return open + joinStrings(parts, ", ") + close, nil
}

func dictRepr(d *pyDictT, self Value) (string, error) {
	parts := []string{}
	for _, e := range d.entries {
		if e.key == tombstone {
			continue
		}
		kr, err := reprOf(e.key)
		if err != nil {
			return "", err
		}
		vr, err := reprOf(e.val)
		if err != nil {
			return "", err
		}
		parts = append(parts, kr+": "+vr)
	}
	return "{" + joinStrings(parts, ", ") + "}", nil
}

// ---------------------------------------------------------------- str methods

// strMethod dispatches a str method call.
func strMethodCall(s *pyStrT, name string, args []Value, kwargs []Keyword) (Value, error) {
	r := s.runesOf()
	get := func(i int) (Value, bool) {
		if i < len(args) {
			return args[i], true
		}
		if k := kwargLookup(kwargs, name); k != nil {
			return k, true
		}
		return nil, false
	}
	strArg := func(i int, dflt *pyStrT) (*pyStrT, error) {
		if a, ok := get(i); ok {
			if sv, ok := a.(*pyStrT); ok {
				return sv, nil
			}
			return nil, raiseTypeErr("must be str, not %s", typeName(a))
		}
		return dflt, nil
	}
	intArg := func(i int, dflt int) (int, error) {
		if a, ok := get(i); ok {
			n, err := pyIndexInt(a, "slice indices must be integers or None or have an __index__ method")
			if err != nil {
				return 0, err
			}
			return n, nil
		}
		return dflt, nil
	}
	switch name {
	case "upper":
		if len(args) > 0 {
			return nil, raiseTypeErr("upper() takes no arguments (%d given)", len(args))
		}
		return strVal(strings.ToUpper(s.v)), nil
	case "lower":
		if len(args) > 0 {
			return nil, raiseTypeErr("lower() takes no arguments (%d given)", len(args))
		}
		return strVal(strings.ToLower(s.v)), nil
	case "casefold":
		return strVal(casefold(s.v)), nil
	case "capitalize":
		if r == nil {
			return strVal(""), nil
		}
		out := make([]rune, len(r))
		out[0] = unicode.ToTitle(r[0])
		for i := 1; i < len(r); i++ {
			out[i] = unicode.ToLower(r[i])
		}
		return runeStr(out), nil
	case "title":
		return runeStr(strTitle(r)), nil
	case "swapcase":
		return runeStr(strSwapcase(r)), nil
	case "strip", "lstrip", "rstrip":
		chars, err := strArg(0, nil)
		if err != nil {
			return nil, err
		}
		switch name {
		case "strip":
			return strVal(strings.Trim(s.v, chars.v)), nil
		case "lstrip":
			return strVal(strings.TrimLeft(s.v, chars.v)), nil
		default:
			return strVal(strings.TrimRight(s.v, chars.v)), nil
		}
	case "split":
		sep, err := strArg(0, nil)
		if err != nil {
			return nil, err
		}
		maxsplit, err := intArg(1, -1)
		if err != nil {
			return nil, err
		}
		return strSplit(s, sep, maxsplit)
	case "rsplit":
		sep, err := strArg(0, nil)
		if err != nil {
			return nil, err
		}
		maxsplit, err := intArg(1, -1)
		if err != nil {
			return nil, err
		}
		return strRSplit(s, sep, maxsplit)
	case "splitlines":
		keepends, err := boolArg(args, 0)
		if err != nil {
			return nil, err
		}
		return strSplitlines(s, keepends)
	case "join":
		if len(args) != 1 {
			return nil, raiseTypeErr("join() takes exactly one argument (%d given)", len(args))
		}
		items, err := pyIterate(args[0])
		if err != nil {
			return nil, err
		}
		var b strings.Builder
		for i, it := range items {
			if i > 0 {
				b.WriteString(s.v)
			}
			sv, ok := it.(*pyStrT)
			if !ok {
				return nil, raiseTypeErr("sequence item %d: expected str instance, %s found", i, typeName(it))
			}
			b.WriteString(sv.v)
		}
		return strVal(b.String()), nil
	case "replace":
		if len(args) != 3 && len(args) != 2 {
			return nil, raiseTypeErr("replace() takes 2 or 3 arguments (%d given)", len(args))
		}
		old, ok1 := args[0].(*pyStrT)
		new, ok2 := args[1].(*pyStrT)
		if !ok1 || !ok2 {
			return nil, raiseTypeErr("replace() argument 1 must be str, not %s", typeName(args[0]))
		}
		count := -1
		if len(args) == 3 {
			var err error
			count, err = pyIndexInt(args[2], "an integer is required")
			if err != nil {
				return nil, err
			}
		}
		return strVal(strings.Replace(s.v, old.v, new.v, count)), nil
	case "startswith", "endswith":
		if len(args) < 1 {
			return nil, raiseTypeErr("%s expected at least 1 argument, got 0", name)
		}
		start := 0
		end := len(r)
		if len(args) >= 2 {
			n, err := pyIndexInt(args[1], "slice indices must be integers or have an __index__ method")
			if err != nil {
				return nil, err
			}
			start = adjustIndex(n, len(r)) // simplified below
		}
		_ = start
		_ = end
		return strStartEnd(s, name, args)
	case "find", "rfind", "index", "rindex":
		sep, err := strArg(0, nil)
		if err != nil {
			return nil, err
		}
		start, err := intArg(1, 0)
		if err != nil {
			return nil, err
		}
		end, err := intArg(2, len(r))
		if err != nil {
			return nil, err
		}
		start, end = clampRange(start, end, len(r))
		sub := string(r[start:end])
		var idx int
		if strings.HasPrefix(name, "r") {
			idx = strings.LastIndex(sub, sep.v)
		} else {
			idx = strings.Index(sub, sep.v)
		}
		if idx < 0 {
			if name == "index" || name == "rindex" {
				return nil, raiseValueErr("substring not found")
			}
			return intFromInt64(-1), nil
		}
		return intFromInt64(int64(start + len([]rune(sub[:idx])))), nil
	case "count":
		sep, err := strArg(0, nil)
		if err != nil {
			return nil, err
		}
		start, end, err := strRangeArgs(args, r)
		if err != nil {
			return nil, err
		}
		sub := string(r[start:end])
		c := strings.Count(sub, sep.v)
		return intFromInt64(int64(c)), nil
	case "center", "ljust", "rjust", "zfill":
		width, err := pyIndexInt(args[0], "%s() argument 1 must be int, not %s", name, typeName(args[0]))
		if err != nil {
			return nil, err
		}
		switch name {
		case "zfill":
			return strVal(zfill(s.v, width)), nil
		case "center":
			fill := " "
			if len(args) > 1 {
				f, ok := args[1].(*pyStrT)
				if !ok {
					return nil, raiseTypeErr("The fill character must be exactly one character long")
				}
				fill = f.v
			}
			return strVal(centerStr(s.v, width, fill)), nil
		case "ljust":
			fill := " "
			if len(args) > 1 {
				f, _ := args[1].(*pyStrT)
				fill = f.v
			}
			return strVal(ljustStr(s.v, width, fill)), nil
		default:
			fill := " "
			if len(args) > 1 {
				f, _ := args[1].(*pyStrT)
				fill = f.v
			}
			return strVal(rjustStr(s.v, width, fill)), nil
		}
	case "partition":
		sep, err := strArg(0, nil)
		if err != nil {
			return nil, err
		}
		i := strings.Index(s.v, sep.v)
		if sep.v == "" {
			return nil, raiseValueErr("empty separator")
		}
		if i < 0 {
			return &pyTupleT{[]Value{s, strVal(""), strVal("")}}, nil
		}
		return &pyTupleT{[]Value{
			strVal(s.v[:i]), strVal(s.v[i+len(sep.v):]), strVal(sep.v)}}, nil
	case "rpartition":
		sep, err := strArg(0, nil)
		if err != nil {
			return nil, err
		}
		if sep.v == "" {
			return nil, raiseValueErr("empty separator")
		}
		i := strings.LastIndex(s.v, sep.v)
		if i < 0 {
			return &pyTupleT{[]Value{strVal(""), strVal(""), s}}, nil
		}
		return &pyTupleT{[]Value{
			strVal(s.v[:i]), strVal(sep.v), strVal(s.v[i+len(sep.v):])}}, nil
	case "format":
		return strFormat(s, args, kwargs)
	case "format_map":
		if len(args) != 1 {
			return nil, raiseTypeErr("format_map() takes exactly one argument (%d given)", len(args))
		}
		return strFormatMap(s, args[0])
	case "encode":
		encoding := "utf-8"
		errors := "strict"
		if len(args) > 0 {
			e, ok := args[0].(*pyStrT)
			if !ok {
				return nil, raiseTypeErr("encode() argument 'encoding' must be str, not %s", typeName(args[0]))
			}
			encoding = e.v
		}
		if len(args) > 1 {
			e, _ := args[1].(*pyStrT)
			errors = e.v
		}
		b, err := encodeString(s.v, encoding, errors)
		if err != nil {
			return nil, err
		}
		return &pyBytesT{b}, nil
	case "expandtabs":
		tabsize := 8
		if len(args) > 0 {
			n, err := pyIndexInt(args[0], "an integer is required")
			if err != nil {
				return nil, err
			}
			tabsize = n
		}
		return strVal(expandTabs(s.v, tabsize)), nil
	case "isalpha", "isalnum", "isdigit", "isdecimal", "isnumeric", "islower",
		"isupper", "isspace", "istitle", "isidentifier", "isprintable", "isascii":
		return Bool(strPredicate(s.v, name)), nil
	case "removeprefix":
		p, err := strArg(0, nil)
		if err != nil {
			return nil, err
		}
		return strVal(strings.TrimPrefix(s.v, p.v)), nil
	case "removesuffix":
		p, err := strArg(0, nil)
		if err != nil {
			return nil, err
		}
		return strVal(strings.TrimSuffix(s.v, p.v)), nil
	}
	return nil, raiseAttrErr(s, name)
}

func kwargLookup(kwargs []Keyword, name string) Value { return nil }

func boolArg(args []Value, i int) (bool, error) {
	if i >= len(args) {
		return false, nil
	}
	return pyTruth(args[i])
}

func adjustIndex(n, length int) int {
	if n < 0 {
		n += length
		if n < 0 {
			return 0
		}
	}
	if n > length {
		return length
	}
	return n
}

func clampRange(start, end, length int) (int, int) {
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

func strStartEnd(s *pyStrT, name string, args []Value) (Value, error) {
	r := s.runesOf()
	start := 0
	end := len(r)
	if len(args) >= 2 {
		n, err := pyIndexInt(args[1], "slice indices must be integers or have an __index__ method")
		if err != nil {
			return nil, err
		}
		if n < 0 {
			n += len(r)
		}
		if n > 0 {
			start = n
		}
	}
	if len(args) >= 3 {
		n, err := pyIndexInt(args[2], "slice indices must be integers or have an __index__ method")
		if err != nil {
			return nil, err
		}
		if n < 0 {
			n += len(r)
		}
		if n < len(r) {
			end = n
		}
	}
	if start > len(r) {
		start = len(r)
	}
	if end < 0 {
		end = 0
	}
	sub := string(r[start:end])
	prefixes := []Value{args[0]}
	if tup, ok := args[0].(*pyTupleT); ok {
		prefixes = tup.items
	}
	for _, p := range prefixes {
		pv, ok := p.(*pyStrT)
		if !ok {
			return nil, raiseTypeErr("endswith first arg must be str or a tuple of str, not %s", typeName(p))
		}
		if name == "startswith" {
			if strings.HasPrefix(sub, pv.v) {
				return TrueVal, nil
			}
		} else {
			if strings.HasSuffix(sub, pv.v) {
				return TrueVal, nil
			}
		}
	}
	return FalseVal, nil
}

func strRangeArgs(args []Value, r []rune) (int, int, error) {
	start := 0
	end := len(r)
	if len(args) >= 2 {
		n, err := pyIndexInt(args[1], "slice indices must be integers or have an __index__ method")
		if err != nil {
			return 0, 0, err
		}
		start = adjustIndex(n, len(r))
	}
	if len(args) >= 3 {
		n, err := pyIndexInt(args[2], "slice indices must be integers or have an __index__ method")
		if err != nil {
			return 0, 0, err
		}
		end = adjustIndex(n, len(r))
	}
	st, en := clampRange(start, end, len(r))
	return st, en, nil
}

func strSplit(s *pyStrT, sep *pyStrT, maxsplit int) (Value, error) {
	var parts []string
	if sep == nil {
		parts = strings.Fields(s.v)
		if maxsplit >= 0 {
			// split on whitespace with maxsplit
			parts = nil
			i := 0
			n := 0
			rs := s.runesOf()
			for i < len(rs) {
				for i < len(rs) && isSpaceRune(rs[i]) {
					i++
				}
				if i >= len(rs) {
					break
				}
				j := i
				for j < len(rs) && !isSpaceRune(rs[j]) {
					j++
				}
				if n == maxsplit {
					parts = append(parts, string(rs[i:]))
					break
				}
				parts = append(parts, string(rs[i:j]))
				i = j
				n++
			}
		}
	} else {
		if sep.v == "" {
			return nil, raiseValueErr("empty separator")
		}
		parts = strings.SplitN(s.v, sep.v, maxsplit+1)
	}
	out := make([]Value, len(parts))
	for i, p := range parts {
		out[i] = strVal(p)
	}
	return &pyListT{out}, nil
}

func strRSplit(s *pyStrT, sep *pyStrT, maxsplit int) (Value, error) {
	var parts []string
	if sep == nil {
		parts = strings.Fields(s.v)
		if maxsplit >= 0 {
			parts = nil
			rs := s.runesOf()
			// right-to-left split on whitespace
			j := len(rs)
			n := 0
			var rev []string
			for j > 0 && n <= maxsplit {
				k := j
				for k > 0 && isSpaceRune(rs[k-1]) {
					k--
				}
				if k == 0 {
					break
				}
				if n == maxsplit {
					rev = append(rev, string(rs[:k]))
					n++
					break
				}
				i := k
				for i > 0 && !isSpaceRune(rs[i-1]) {
					i--
				}
				rev = append(rev, string(rs[i:k]))
				j = i
				n++
			}
			for i := len(rev) - 1; i >= 0; i-- {
				parts = append(parts, rev[i])
			}
		}
	} else {
		if sep.v == "" {
			return nil, raiseValueErr("empty separator")
		}
		parts = strings.Split(s.v, sep.v)
		if maxsplit >= 0 && len(parts) > maxsplit+1 {
			head := strings.Join(parts[:len(parts)-maxsplit], sep.v)
			parts = append([]string{head}, parts[len(parts)-maxsplit:]...)
		}
	}
	out := make([]Value, len(parts))
	for i, p := range parts {
		out[i] = strVal(p)
	}
	return &pyListT{out}, nil
}

func isSpaceRune(r rune) bool {
	// Python str.isspace set (Unicode White_Space plus some)
	switch r {
	case ' ', '\t', '\n', '\v', '\f', '\r', 0x1c, 0x1d, 0x1e, 0x85, 0xa0:
		return true
	}
	return unicode.IsSpace(r)
}

func strSplitlines(s *pyStrT, keepends bool) (Value, error) {
	var parts []string
	str := s.v
	for len(str) > 0 {
		i := strings.IndexAny(str, "\n\r\v\f\x1c\x1d\x1e\x85\u2028\u2029")
		if i < 0 {
			parts = append(parts, str)
			break
		}
		// find end of line
		j := i + 1
		if j < len(str) {
			// \r\n counts as one
			if str[i] == '\r' && str[j] == '\n' {
				j++
			}
		}
		if keepends {
			parts = append(parts, str[:j])
		} else {
			parts = append(parts, str[:i])
		}
		str = str[j:]
	}
	if len(s.v) == 0 {
		parts = nil
	}
	out := make([]Value, len(parts))
	for i, p := range parts {
		out[i] = strVal(p)
	}
	return &pyListT{out}, nil
}

func strTitle(r []rune) []rune {
	out := make([]rune, len(r))
	prevAlphaNum := false
	for i, c := range r {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && !unicode.IsNumber(c) {
			out[i] = c
			prevAlphaNum = false
		} else {
			if prevAlphaNum {
				out[i] = unicode.ToLower(c)
			} else {
				out[i] = unicode.ToTitle(c)
			}
			prevAlphaNum = true
		}
	}
	return out
}

func strSwapcase(r []rune) []rune {
	out := make([]rune, len(r))
	for i, c := range r {
		if unicode.IsUpper(c) {
			out[i] = unicode.ToLower(c)
		} else if unicode.IsLower(c) {
			out[i] = unicode.ToUpper(c)
		} else {
			out[i] = c
		}
	}
	return out
}

func strPredicate(s string, name string) bool {
	if s == "" {
		return name == "isascii"
	}
	switch name {
	case "isascii":
		for _, r := range s {
			if r >= 0x80 {
				return false
			}
		}
		return true
	case "isalpha":
		for _, r := range s {
			if !unicode.IsLetter(r) {
				return false
			}
		}
		return true
	case "isalnum":
		for _, r := range s {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsNumber(r) {
				return false
			}
		}
		return true
	case "isdigit":
		for _, r := range s {
			if !unicode.IsDigit(r) {
				return false
			}
		}
		return true
	case "isdecimal":
		for _, r := range s {
			if !unicode.IsDigit(r) && !unicode.IsNumber(r) {
				return false
			}
			if !isDecimalRune(r) {
				return false
			}
		}
		return true
	case "isnumeric":
		for _, r := range s {
			if !unicode.IsDigit(r) && !unicode.IsNumber(r) {
				return false
			}
		}
		return true
	case "islower":
		cased := false
		for _, r := range s {
			if unicode.IsUpper(r) {
				return false
			}
			if unicode.IsLower(r) {
				cased = true
			}
		}
		return cased
	case "isupper":
		cased := false
		for _, r := range s {
			if unicode.IsLower(r) {
				return false
			}
			if unicode.IsUpper(r) {
				cased = true
			}
		}
		return cased
	case "isspace":
		for _, r := range s {
			if !isSpaceRune(r) {
				return false
			}
		}
		return true
	case "istitle":
		cased := false
		prevCased := false
		for _, r := range s {
			if unicode.IsUpper(r) || unicode.IsTitle(r) {
				if prevCased {
					return false
				}
				prevCased = true
				cased = true
			} else if unicode.IsLower(r) {
				if !prevCased {
					return false
				}
				cased = true
			} else {
				prevCased = false
			}
		}
		return cased
	case "isidentifier":
		for i, r := range s {
			if i == 0 {
				if !isIdentStart(r) {
					return false
				}
			} else if !isIdentCont(r) {
				return false
			}
		}
		return true
	case "isprintable":
		for _, r := range s {
			if r != ' ' && (unicode.IsControl(r) || !isPrintableRune(r)) {
				return false
			}
		}
		return true
	}
	return false
}

func isDecimalRune(r rune) bool {
	return unicode.IsDigit(r) || (unicode.IsNumber(r) && !unicode.IsLetter(r))
}

func isPrintableRune(r rune) bool {
	return unicode.IsPrint(r)
}

func casefold(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case 'ß':
			b.WriteString("ss")
		case 'İ':
			b.WriteString("i̇")
		case 'Ĳ':
			b.WriteString("ĳ")
		case 'ƕ':
			b.WriteString("hv")
		case 'ǳ':
			b.WriteString("dz")
		case 'ﬅ':
			b.WriteString("st")
		default:
			b.WriteRune(unicode.ToLower(unicode.ToLower(r)))
		}
	}
	return b.String()
}

func expandTabs(s string, tabsize int) string {
	var b strings.Builder
	col := 0
	for _, r := range s {
		switch r {
		case '\t':
			if tabsize > 0 {
				n := tabsize - (col % tabsize)
				for i := 0; i < n; i++ {
					b.WriteByte(' ')
				}
				col = 0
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

func zfill(s string, width int) string {
	r := []rune(s)
	if width <= len(r) {
		return s
	}
	n := width - len(r)
	neg := len(r) > 0 && (r[0] == '-' || r[0] == '+')
	var out []rune
	if neg {
		out = append(out, r[0])
		r = r[1:]
	}
	for i := 0; i < n; i++ {
		out = append(out, '0')
	}
	return string(append(out, r...))
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func centerStr(s string, width int, fill string) string {
	r := []rune(s)
	if width <= len(r) {
		return s
	}
	f := []rune(fill)
	if len(f) != 1 {
		return s
	}
	total := width - len(r)
	left := total / 2
	right := total - left
	out := make([]rune, 0, width)
	for i := 0; i < left; i++ {
		out = append(out, f[0])
	}
	out = append(out, r...)
	for i := 0; i < right; i++ {
		out = append(out, f[0])
	}
	return string(out)
}

func ljustStr(s string, width int, fill string) string {
	r := []rune(s)
	if width <= len(r) {
		return s
	}
	f := []rune(fill)
	out := make([]rune, 0, width)
	out = append(out, r...)
	for i := len(r); i < width; i++ {
		out = append(out, f[0])
	}
	return string(out)
}

func rjustStr(s string, width int, fill string) string {
	r := []rune(s)
	if width <= len(r) {
		return s
	}
	f := []rune(fill)
	out := make([]rune, 0, width)
	for i := len(r); i < width; i++ {
		out = append(out, f[0])
	}
	out = append(out, r...)
	return string(out)
}

// runeIndexToByte maps a rune index to a byte offset.
func runeIndexToByte(s string, i int) int {
	n := 0
	for idx := range s {
		if n == i {
			return idx
		}
		n++
	}
	return len(s)
}
