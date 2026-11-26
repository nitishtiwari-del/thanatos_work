// TAL attribute parsing and the repeat machinery, ported from chameleon/tal.py
// and chameleon/i18n.py.
// Modified for the Go implementation: 2026-11-01.

package chameleon

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/malthe/chameleon/internal/py"
)

const talName = `[a-zA-Z_][-a-zA-Z0-9_]*`

var (
	reDefine = regexp.MustCompile(`(?s)^\s*(?:(global|local)\s+)?(` + talName +
		`|\(` + talName + `(?:,\s*` + talName + `)*\))\s+(.*)$`)
	reSubst  = regexp.MustCompile(`(?s)^\s*(?:(text|structure)\s+)?(.*)$`)
	reAttr   = regexp.MustCompile(`(?s)^\s*([^\s{}'"]+)\s+([^\s].*)$`)
	reEntity = regexp.MustCompile(`&(#?)(x?)([\p{Nd}]{1,5}|[\p{L}\p{Nd}_]{1,8});`)
)

var talWhitelist = map[string]bool{
	"define": true, "comment": true, "condition": true, "content": true,
	"replace": true, "repeat": true, "attributes": true, "on-error": true,
	"omit-tag": true, "script": true, "switch": true, "case": true,
	"xmlns": true, "xml": true,
}

var metalWhitelist = map[string]bool{
	"define-macro": true, "extend-macro": true, "use-macro": true,
	"define-slot": true, "fill-slot": true, "xmlns": true, "xml": true,
}

var i18nWhitelist = map[string]bool{
	"translate": true, "domain": true, "context": true, "target": true,
	"source": true, "attributes": true, "data": true, "name": true,
	"mode": true, "xmlns": true, "xml": true, "comment": true,
	"ignore": true, "ignore-attributes": true,
}

// splitParts implements tal.split_parts.
func splitParts(arg *Token) []*Token {
	// Double the semicolon of any entity reference so that it survives the
	// unescaping of doubled semicolons.
	text := arg.text
	i := 0
	for i < len(text) {
		loc := reEntity.FindStringIndex(text[i:])
		if loc == nil {
			break
		}
		end := i + loc[1]
		text = text[:end] + ";" + text[end:]
		i = end + 1
	}
	tok := arg.WithText(text)
	escaped := tok.Replace(";;", "\x00")
	parts := escaped.Split(";")
	out := make([]*Token, 0, len(parts))
	for _, p := range parts {
		out = append(out, p.Replace("\x00", ";"))
	}
	if len(out) > 1 && strings.TrimSpace(out[len(out)-1].text) == "" {
		out = out[:len(out)-1]
	}
	return out
}

// talAttr is one entry of a tal:attributes clause.
type talAttr struct {
	name    *Token
	hasName bool
	expr    *Token
}

// parseAttributes implements tal.parse_attributes.
func parseAttributes(clause *Token) ([]talAttr, error) {
	var attrs []talAttr
	seen := map[string]bool{}
	seenNil := false
	for _, part := range splitParts(clause) {
		m := reAttr.FindStringSubmatchIndex(part.text)
		var a talAttr
		if m == nil {
			a = talAttr{expr: part.Strip()}
		} else {
			a = talAttr{
				name:    part.SliceBytes(m[2], m[3]),
				hasName: true,
				expr:    part.SliceBytes(m[4], m[5]),
			}
		}
		if a.hasName {
			if seen[a.name.text] {
				return nil, newLanguageError(
					"Duplicate attribute name in attributes.", part)
			}
			seen[a.name.text] = true
		} else {
			if seenNil {
				return nil, newLanguageError(
					"Duplicate attribute name in attributes.", part)
			}
			seenNil = true
		}
		attrs = append(attrs, a)
	}
	return attrs, nil
}

// parseSubstitution implements tal.parse_substitution.
func parseSubstitution(clause *Token) (string, *Token, error) {
	m := reSubst.FindStringSubmatchIndex(clause.text)
	if m == nil {
		return "", nil, newLanguageError(
			"Invalid content substitution syntax.", clause)
	}
	key := "text"
	if m[2] >= 0 {
		key = clause.text[m[2]:m[3]]
	}
	if key == "" {
		key = "text"
	}
	return key, clause.SliceBytes(m[4], m[5]), nil
}

// talDefine is one entry of a tal:define clause.
type talDefine struct {
	context string
	names   []string
	expr    *Token
}

// parseDefines implements tal.parse_defines.
func parseDefines(clause *Token) ([]talDefine, error) {
	var defines []talDefine
	for _, part := range splitParts(clause) {
		m := reDefine.FindStringSubmatchIndex(part.text)
		if m == nil {
			return nil, newLanguageError("Invalid define syntax", part)
		}
		context := "local"
		if m[2] >= 0 {
			context = part.text[m[2]:m[3]]
		}
		nameText := part.text[m[4]:m[5]]
		var names []string
		if strings.HasPrefix(nameText, "(") {
			inner := strings.Trim(nameText, "()")
			for _, n := range strings.Split(inner, ",") {
				names = append(names, strings.TrimSpace(n))
			}
		} else {
			names = []string{nameText}
		}
		defines = append(defines, talDefine{
			context: context,
			names:   names,
			expr:    part.SliceBytes(m[6], m[7]),
		})
	}
	return defines, nil
}

// preparedAttr is one entry of the prepared attribute list.
type preparedAttr struct {
	name     *Token
	hasName  bool
	text     *Token
	hasText  bool
	quote    string
	space    *Token
	eq       string
	expr     *Token
	hasExpr  bool
	fromI18n bool
}

// prepareAttributes implements tal.prepare_attributes.
func prepareAttributes(attrs []*attrNode, dyn []talAttr, i18nAttrs *orderedStrMap,
	nsAttributes *nsAttrs, dropNS map[string]bool) []preparedAttr {

	drop := map[string]bool{}
	keys := nsAttributes.Keys()
	for i, a := range attrs {
		if i >= len(keys) {
			break
		}
		ns := keys[i].ns
		if dropNS[ns] {
			drop[a.name.text] = true
			continue
		}
		if ns == nsXMLNS && dropNS[a.value.text] {
			drop[a.name.text] = true
		}
	}
	var out []preparedAttr
	normalized := map[string]int{}
	for _, a := range attrs {
		name := a.name.text
		if drop[name] {
			continue
		}
		out = append(out, preparedAttr{
			name:    a.name,
			hasName: true,
			text:    a.value,
			hasText: true,
			quote:   a.quote.String(),
			space:   a.space,
			eq:      a.eq.String(),
		})
		normalized[strings.ToLower(name)] = len(out) - 1
	}
	for _, d := range dyn {
		index := -1
		if d.hasName {
			if i, ok := normalized[strings.ToLower(d.name.text)]; ok {
				index = i
			}
		}
		if index >= 0 {
			cur := out[index]
			out[index] = preparedAttr{
				name: d.name, hasName: d.hasName,
				text: cur.text, hasText: cur.hasText,
				quote: cur.quote, space: cur.space, eq: cur.eq,
				expr: d.expr, hasExpr: true,
			}
			continue
		}
		pa := preparedAttr{
			name: d.name, hasName: d.hasName,
			quote: "\"", space: NewToken(" "), eq: "=",
			expr: d.expr, hasExpr: true,
		}
		index = len(out)
		out = append(out, preparedAttr{})
		copy(out[index+1:], out[index:])
		out[index] = pa
		if d.hasName {
			normalized[strings.ToLower(d.name.text)] = len(out) - 1
		}
	}
	for _, name := range i18nAttrs.Keys() {
		attr := strings.ToLower(name)
		if _, ok := normalized[attr]; !ok {
			out = append(out, preparedAttr{
				name: NewToken(name), hasName: true,
				text: NewToken(name), hasText: true,
				quote: "\"", space: NewToken(" "), eq: "=",
			})
			normalized[attr] = len(out) - 1
		}
	}
	return out
}

// orderedStrMap is an insertion-ordered string map.
type orderedStrMap struct {
	keys []string
	vals map[string]*Token
	has  map[string]bool
}

func newOrderedStrMap() *orderedStrMap {
	return &orderedStrMap{vals: map[string]*Token{}, has: map[string]bool{}}
}

func (m *orderedStrMap) Set(k string, v *Token) {
	if !m.has[k] {
		m.keys = append(m.keys, k)
	}
	m.has[k] = true
	m.vals[k] = v
}

func (m *orderedStrMap) Get(k string) (*Token, bool) {
	v, ok := m.vals[k]
	return v, ok
}

func (m *orderedStrMap) Has(k string) bool { return m.has[k] }

func (m *orderedStrMap) Keys() []string { return m.keys }

func (m *orderedStrMap) Len() int { return len(m.keys) }

// parseI18NAttributes implements i18n.parse_attributes.
func parseI18NAttributes(attrs *Token, xml bool) (*orderedStrMap, error) {
	d := newOrderedStrMap()
	for _, spec := range attrs.Split(";") {
		if spec.text == "" {
			continue
		}
		if strings.Contains(spec.text, ",") {
			return nil, newCompilationError(
				"Attribute must not contain comma. Use semicolon to "+
					"list multiple attributes", spec)
		}
		parts := splitWhitespaceTokens(spec)
		var attr *Token
		var msgid *Token
		switch len(parts) {
		case 2:
			attr, msgid = parts[0], parts[1]
		case 1:
			attr = parts[0]
		default:
			return nil, newCompilationError(
				"Illegal i18n:attributes specification.", spec)
		}
		name := attr.text
		if !xml {
			name = strings.ToLower(name)
		}
		name = strings.TrimSpace(name)
		if d.Has(name) {
			return nil, newCompilationError(
				"Attribute may only be specified once in i18n:attributes",
				attr)
		}
		d.Set(name, msgid)
	}
	return d, nil
}

func splitWhitespaceTokens(tok *Token) []*Token {
	var out []*Token
	rs := []rune(tok.text)
	i := 0
	for i < len(rs) {
		for i < len(rs) && isPySpace(rs[i]) {
			i++
		}
		if i >= len(rs) {
			break
		}
		start := i
		for i < len(rs) && !isPySpace(rs[i]) {
			i++
		}
		out = append(out, runeSlice(tok, start, i))
	}
	return out
}

// ---------------------------------------------------------------------------
// repeat

// repeatItem is chameleon.tal.RepeatItem.
type repeatItem struct {
	py.Host
	it     *py.Iterator
	length int
}

func (r *repeatItem) PyTypeName() string { return "RepeatItem" }

func (r *repeatItem) PyRepr() string {
	return fmt.Sprintf("<chameleon.tal.RepeatItem object at 0x%x>", py.ID(r))
}

func (r *repeatItem) PyCall(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
	return nil, py.TypeErrorf("'RepeatItem' object is not callable")
}

func (r *repeatItem) PyGetItem(key py.Value) (py.Value, error) {
	return nil, py.TypeErrorf("'RepeatItem' object is not subscriptable")
}

func (r *repeatItem) index() int {
	remaining := r.it.LengthHint()
	return r.length - remaining - 1
}

func (r *repeatItem) PyGetAttr(name string) (py.Value, bool, error) {
	switch name {
	case "length":
		return py.NewInt(int64(r.length)), true, nil
	case "index":
		return py.NewCallableInt(int64(r.index())), true, nil
	case "number":
		return py.NewCallableInt(int64(r.index() + 1)), true, nil
	case "start":
		return py.NewCallableInt(boolInt(r.index() == 0)), true, nil
	case "end":
		return py.NewCallableInt(boolInt(r.index() == r.length-1)), true, nil
	case "odd":
		s := ""
		if r.index()%2 == 1 {
			s = "odd"
		}
		return callableStr(s), true, nil
	case "even":
		s := ""
		if r.index()%2 == 0 {
			s = "even"
		}
		return callableStr(s), true, nil
	case "parity":
		s := "odd"
		if r.index()%2 == 0 {
			s = "even"
		}
		return callableStr(s), true, nil
	case "letter":
		s, err := r.letter('a')
		if err != nil {
			return nil, false, err
		}
		return callableStr(s), true, nil
	case "Letter":
		s, err := r.letter('A')
		if err != nil {
			return nil, false, err
		}
		return callableStr(s), true, nil
	case "Roman":
		return callableStr(roman(r.index() + 1)), true, nil
	case "roman":
		return callableStr(strings.ToLower(roman(r.index() + 1))), true, nil
	case "next":
		return py.NewFunc("next", func(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
			return nil, py.Raise("NotImplementedError",
				py.NewStr("Method not implemented (can't update local variable)."))
		}), true, nil
	}
	return nil, false, nil
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func callableStr(s string) py.Value {
	return py.NewStrSub(s, py.CallableStrType)
}

func (r *repeatItem) letter(base rune) (string, error) {
	index := r.index()
	if index < 0 {
		return "", py.TypeErrorf("No iteration position")
	}
	s := ""
	for {
		off := index % 26
		index = index / 26
		s = string(base+rune(off)) + s
		if index == 0 {
			return s, nil
		}
	}
}

var romanValues = []struct {
	v int
	r string
}{
	{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
	{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
	{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
}

func roman(n int) string {
	var b strings.Builder
	for _, rv := range romanValues {
		cnt := n / rv.v
		n = n % rv.v
		b.WriteString(strings.Repeat(rv.r, cnt))
	}
	return b.String()
}

// repeatDict is chameleon.tal.RepeatDict.
type repeatDict struct {
	py.Host
	d *py.Dict
}

func newRepeatDict() *repeatDict {
	return &repeatDict{d: py.NewEmptyDict()}
}

func (r *repeatDict) PyTypeName() string { return "RepeatDict" }

func (r *repeatDict) PyRepr() string {
	return fmt.Sprintf("<chameleon.tal.RepeatDict object at 0x%x>", py.ID(r))
}

func (r *repeatDict) PyGetAttr(name string) (py.Value, bool, error) {
	v, ok, err := r.lookup(name)
	if err != nil {
		return nil, false, err
	}
	if !ok {
		// __getattr__ raises AttributeError(key), whose message is the key.
		return nil, false, py.AttributeErrorf("%s", name)
	}
	return v, true, nil
}

func (r *repeatDict) lookup(name string) (py.Value, bool, error) {
	v, ok, err := r.d.GetItem(py.NewStr(name))
	if err != nil {
		return nil, false, err
	}
	return v, ok, nil
}

func (r *repeatDict) PyGetItem(key py.Value) (py.Value, error) {
	v, ok, err := r.d.GetItem(key)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, py.KeyErrorV(key)
	}
	return v, nil
}

func (r *repeatDict) PyCall(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
	if len(args) != 2 {
		return nil, py.TypeErrorf("__call__() takes 3 positional arguments but %d were given",
			len(args)+1)
	}
	key := args[0]
	var items []py.Value
	if !py.IsNone(args[1]) {
		list, err := py.Iterate(args[1])
		if err != nil {
			return nil, err
		}
		items = list
	}
	length := len(items)
	it, err := py.GetIter(py.NewList(items...))
	if err != nil {
		return nil, err
	}
	if err := r.d.SetItem(key, &repeatItem{it: it, length: length}); err != nil {
		return nil, err
	}
	return py.NewTuple(it, py.NewInt(int64(length))), nil
}

// errorInfo is chameleon.tal.ErrorInfo.
type errorInfo struct {
	py.Host
	typ   py.Value
	value py.Value
	line  py.Value
	col   py.Value
}

func (e *errorInfo) PyTypeName() string { return "ErrorInfo" }

func (e *errorInfo) PyRepr() string {
	return fmt.Sprintf("<chameleon.tal.ErrorInfo object at 0x%x>", py.ID(e))
}

func (e *errorInfo) PyCall(args []py.Value, kwargs []py.Keyword) (py.Value, error) {
	return nil, py.TypeErrorf("'ErrorInfo' object is not callable")
}

func (e *errorInfo) PyGetItem(key py.Value) (py.Value, error) {
	return nil, py.TypeErrorf("'ErrorInfo' object is not subscriptable")
}

func (e *errorInfo) PyGetAttr(name string) (py.Value, bool, error) {
	switch name {
	case "type":
		return e.typ, true, nil
	case "value":
		return e.value, true, nil
	case "lineno":
		return e.line, true, nil
	case "offset":
		return e.col, true, nil
	}
	return nil, false, nil
}

// utf8Len returns the number of code points of a string.
func utf8Len(s string) int { return utf8.RuneCountInString(s) }
