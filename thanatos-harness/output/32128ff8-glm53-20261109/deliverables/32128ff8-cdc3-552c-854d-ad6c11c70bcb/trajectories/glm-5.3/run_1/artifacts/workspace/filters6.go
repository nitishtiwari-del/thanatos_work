package jinja

import (
	"math/big"
	"sort"
	"strings"
)

// filterTruncate implements do_truncate.
func filterTruncate(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	s, err := softStrValue(pos[0])
	if err != nil {
		return nil, err
	}
	length := int64(255)
	if v, ok := kw.Get(mkStr("length")); ok && v != nil && !isNone(v) {
		if n, err2 := indexValue(v); err2 == nil {
			length = n
		}
	}
	killwords := kwBool(kw, "killwords")
	end := "..."
	if v, ok := kw.Get(mkStr("end")); ok && v != nil && !isNone(v) {
		if sv, err2 := softStrValue(v); err2 == nil {
			end = sv.(strT).s
		}
	}
	leeway := int64(5)
	hasLeeway := false
	if v, ok := kw.Get(mkStr("leeway")); ok && v != nil && !isNone(v) {
		if n, err2 := indexValue(v); err2 == nil {
			leeway = n
			hasLeeway = true
		}
	}
	_ = hasLeeway
	if length < int64(len([]rune(end))) {
		return nil, assertionError2("expected length >= %d, got %d", len([]rune(end)), length)
	}
	if leeway < 0 {
		return nil, assertionError2("expected leeway >= 0, got %d", leeway)
	}
	r := []rune(s.(strT).s)
	if int64(len(r)) <= length+leeway {
		return s, nil
	}
	if killwords {
		return strWrap(s.(strT).esc, string(r[:length-int64(len(end))])+end), nil
	}
	result := string(r[:length-int64(len(end))])
	if idx := strings.LastIndex(result, " "); idx >= 0 {
		result = result[:idx]
	}
	return strWrap(s.(strT).esc, result+end), nil
}

// filterIndent implements do_indent.
func filterIndent(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	sv, err := softStrValue(pos[0])
	if err != nil {
		return nil, err
	}
	s := sv.(strT)
	indention := "    "
	if v, ok := kw.Get(mkStr("width")); ok && v != nil && !isNone(v) {
		if vs, isStr := v.(strT); isStr {
			indention = vs.s
		} else if n, err2 := indexValue(v); err2 == nil {
			indention = strings.Repeat(" ", int(n))
		}
	}
	first := kwBool(kw, "first")
	blank := kwBool(kw, "blank")
	if s.esc {
		indention = markEscaped(indention)
	}
	newline := "\n"
	if s.esc {
		newline = markEscaped("\n")
	}
	text := s.s + newline
	var rv string
	if blank {
		rv = strings.Join(pySplitLines(text, false), newline+indention)
	} else {
		lines := pySplitLines(text, false)
		rv = ""
		if len(lines) > 0 {
			rv = lines[0]
			lines = lines[1:]
		}
		if len(lines) > 0 {
			var b strings.Builder
			b.WriteString(rv)
			b.WriteString(newline)
			parts := make([]string, 0, len(lines))
			for _, line := range lines {
				if line != "" {
					parts = append(parts, indention+line)
				} else {
					parts = append(parts, line)
				}
			}
			b.WriteString(strings.Join(parts, newline))
			rv = b.String()
		}
	}
	if first {
		rv = indention + rv
	}
	return strWrap(s.esc, rv), nil
}

// markEscaped marks a literal string as Markup content.
func markEscaped(s string) string { return s }

// filterStriptags implements do_striptags.
func filterStriptags(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	v := pos[0]
	text := strOf(v)
	if hasHTML(v) {
		if mk, ok := v.(strT); ok {
			text = mk.s
		}
	}
	return mkStr(markupStriptags(text)), nil
}

// markupStriptags implements MarkupSafe's striptags.
func markupStriptags(s string) string {
	for {
		start := strings.Index(s, "<!--")
		if start == -1 {
			break
		}
		end := strings.Index(s[start:], "-->")
		if end == -1 {
			break
		}
		s = s[:start] + s[start+end+3:]
	}
	for {
		start := strings.Index(s, "<")
		if start == -1 {
			break
		}
		end := strings.Index(s[start:], ">")
		if end == -1 {
			break
		}
		s = s[:start] + s[start+end+1:]
	}
	s = strings.Join(pyWhitespaceSplit(s, -1, false), " ")
	return htmlUnescape(s)
}

// filterUrlencode implements do_urlencode.
func filterUrlencode(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	v := pos[0]
	if s, ok := v.(strT); ok {
		return mkStr(urlQuote(s.s, false)), nil
	}
	if isUndefined(v) {
		return nil, v.(*undefinedT).fail(nil)
	}
	items, isIterable, gerr := iterableItems(v, true)
	if gerr != nil {
		return nil, gerr
	}
	if !isIterable {
		return mkStr(urlQuote(strOf(v), false)), nil
	}
	var pairs []Value
	if d, isDict := v.(*Dict); isDict {
		pairs = make([]Value, 0, d.Len())
		for _, p := range d.pairs() {
			pairs = append(pairs, tupleOf(p.key, p.val))
		}
	} else {
		pairs = items
	}
	var parts []string
	for _, item := range pairs {
		els, ok := sequenceItems(item)
		if !ok {
			if it, err := iterableOf(c, item); err == nil {
				els = it
				ok = true
			} else {
				return nil, typeError("cannot unpack non-iterable %.50s object", TypeName(item))
			}
		}
		if !ok {
			return nil, typeError("cannot unpack non-iterable %.50s object", TypeName(item))
		}
		if len(els) == 2 {
			parts = append(parts, urlQuote(strOf(els[0]), true)+"="+urlQuote(strOf(els[1]), true))
			continue
		}
		if len(els) < 2 {
			return nil, valueError("not enough values to unpack (expected 2, got %d)", len(els))
		}
		return nil, valueError("too many values to unpack (expected 2)")
	}
	return mkStr(strings.Join(parts, "&")), nil
}

// sequenceItems reads the items of a tuple or list.
func sequenceItems(v Value) ([]Value, bool) {
	switch x := v.(type) {
	case tupleT:
		return x.items, true
	case *listT:
		return x.items, true
	}
	return nil, false
}

// urlQuote implements utils.url_quote.
func urlQuote(obj string, forQS bool) string {
	safe := "/"
	if forQS {
		safe = ""
	}
	rv := urlQuoteFromBytes([]byte(obj), safe)
	if forQS {
		rv = strings.ReplaceAll(rv, "%20", "+")
	}
	return rv
}

// urlQuoteFromBytes implements urllib.parse.quote_from_bytes.
func urlQuoteFromBytes(bs []byte, safe string) string {
	if len(bs) == 0 {
		return ""
	}
	var b strings.Builder
	for _, c := range bs {
		if isAlwaysSafeByte(c) || strings.IndexByte(safe, c) >= 0 {
			b.WriteByte(c)
		} else {
			b.WriteString("%" + strings.ToUpper(hexByte(c)))
		}
	}
	return b.String()
}

func isAlwaysSafeByte(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') || c == '_' || c == '.' || c == '-' || c == '~'
}

func hexByte(c byte) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[c>>4], digits[c&0xf]})
}

// filterTojson implements do_tojson.
func filterTojson(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	// The indent argument becomes the encoder's indent string the way
	// JSONEncoder derives it: None stays None, a string is used as-is,
	// anything else is " " * n.
	hasIndent := false
	indent := ""
	if v, ok := kw.Get(mkStr("indent")); ok && v != nil && !isNone(v) {
		hasIndent = true
		if s, isStr := v.(strT); isStr {
			indent = s.s
		} else {
			n, err := indexValue(v)
			if err != nil {
				return nil, typeError("can't multiply sequence by non-int of type '%s'", TypeName(v))
			}
			indent = strings.Repeat(" ", int(n))
		}
	}
	s, err := pyJSONDumps(pos[0], indent, hasIndent, true)
	if err != nil {
		return nil, err
	}
	s = strings.ReplaceAll(s, "<", "\\u003c")
	s = strings.ReplaceAll(s, ">", "\\u003e")
	s = strings.ReplaceAll(s, "&", "\\u0026")
	s = strings.ReplaceAll(s, "'", "\\u0027")
	return mkMk(s), nil
}

// filterPprint implements do_pprint.
func filterPprint(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	// pprint.pformat defaults: width 80, indent 1, sort_dicts True.
	return mkStr(pyPformat(pos[0], 80, 1, 1)), nil
}

// filterInt and filterFloat live in filters.go.
var _ = sort.Strings
var _ = big.NewInt
