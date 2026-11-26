// The element parser, ported from chameleon/parser.py.
// Modified for the Go implementation: 2026-11-01.

package chameleon

import (
	"strings"
)

// XML namespace constants, ported from chameleon/namespaces.py.
const (
	nsXML   = "http://www.w3.org/XML/1998/namespace"
	nsXMLNS = "http://www.w3.org/2000/xmlns/"
	nsXHTML = "http://www.w3.org/1999/xhtml"
	nsTAL   = "http://xml.zope.org/namespaces/tal"
	nsMETA  = "http://xml.zope.org/namespaces/meta"
	nsMETAL = "http://xml.zope.org/namespaces/metal"
	nsI18N  = "http://xml.zope.org/namespaces/i18n"
)

// attrNode is one parsed attribute of a tag.
type attrNode struct {
	space *Token
	name  *Token
	eq    *Token
	quote *Token
	value *Token
}

// nsKey identifies a namespaced attribute.
type nsKey struct {
	ns   string
	name string
}

// nsAttrs is an insertion-ordered map of namespaced attributes.
type nsAttrs struct {
	keys []nsKey
	vals map[nsKey]*Token
}

func newNSAttrs() *nsAttrs {
	return &nsAttrs{vals: map[nsKey]*Token{}}
}

func (m *nsAttrs) Set(ns, name string, v *Token) {
	k := nsKey{ns, name}
	if _, ok := m.vals[k]; !ok {
		m.keys = append(m.keys, k)
	}
	m.vals[k] = v
}

func (m *nsAttrs) Get(ns, name string) (*Token, bool) {
	v, ok := m.vals[nsKey{ns, name}]
	return v, ok
}

// GetStr returns the attribute value, or nil when absent.
func (m *nsAttrs) GetOrNil(ns, name string) *Token {
	if v, ok := m.vals[nsKey{ns, name}]; ok {
		return v
	}
	return nil
}

func (m *nsAttrs) Keys() []nsKey { return m.keys }

// tagNode is a parsed start, end or empty tag.
type tagNode struct {
	prefix    *Token
	name      *Token
	suffix    *Token
	hasSuffix bool
	space     *Token
	attrs     []*attrNode
	namespace string
	ns        *nsAttrs
	nsMap     map[string]string
}

// ---------------------------------------------------------------------------
// tag matching

// matchTagPrefixAndName implements match_tag_prefix_and_name.
func matchTagPrefixAndName(tok *Token) (prefix, name, suffix, space *Token, hasSuffix bool, end int) {
	text := tok.text
	rs := []rune(text)
	i := 0
	if i < len(rs) && rs[i] == '<' {
		i++
		if i < len(rs) && rs[i] == '/' {
			i++
		}
	}
	prefixEnd := i
	// name: ([^:\n\t\r ]+:)? [^ \n\t\r>/]+
	nameStart := i
	// Try the optional prefix group greedily.
	j := i
	lastColon := -1
	for j < len(rs) {
		c := rs[j]
		if c == '\n' || c == '\t' || c == '\r' || c == ' ' {
			break
		}
		if c == ':' {
			lastColon = j
		}
		j++
	}
	if lastColon >= 0 {
		i = lastColon + 1
	}
	k := i
	for k < len(rs) {
		c := rs[k]
		if c == ' ' || c == '\n' || c == '\t' || c == '\r' || c == '>' || c == '/' {
			break
		}
		k++
	}
	if k == i {
		// The second part must match at least one character; retry without
		// the optional prefix.
		if lastColon >= 0 {
			i = nameStart
			k = i
			for k < len(rs) {
				c := rs[k]
				if c == ' ' || c == '\n' || c == '\t' || c == '\r' || c == '>' || c == '/' {
					break
				}
				k++
			}
		}
	}
	nameEnd := k
	// suffix: ((\s*)/?>)?
	sufStart := nameEnd
	sp := sufStart
	for sp < len(rs) && isPySpace(rs[sp]) {
		sp++
	}
	spaceEnd := sp
	sufEnd := -1
	if sp < len(rs) && rs[sp] == '/' && sp+1 < len(rs) && rs[sp+1] == '>' {
		sufEnd = sp + 2
	} else if sp < len(rs) && rs[sp] == '>' {
		sufEnd = sp + 1
	} else {
		// Backtrack: \s* may match less; the only other chance is an empty
		// space match directly followed by "/>" or ">".
		if sufStart < len(rs) && rs[sufStart] == '/' && sufStart+1 < len(rs) &&
			rs[sufStart+1] == '>' {
			spaceEnd = sufStart
			sufEnd = sufStart + 2
		} else if sufStart < len(rs) && rs[sufStart] == '>' {
			spaceEnd = sufStart
			sufEnd = sufStart + 1
		}
	}
	prefix = runeSlice(tok, 0, prefixEnd)
	name = runeSlice(tok, nameStart, nameEnd)
	if sufEnd >= 0 {
		suffix = runeSlice(tok, sufStart, sufEnd)
		space = runeSlice(tok, sufStart, spaceEnd)
		hasSuffix = true
		end = sufEnd
	} else {
		end = nameEnd
	}
	return
}

func isPySpace(c rune) bool {
	switch c {
	case ' ', '\t', '\n', '\r', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0xa0,
		0x1680, 0x2000, 0x2001, 0x2002, 0x2003, 0x2004, 0x2005, 0x2006,
		0x2007, 0x2008, 0x2009, 0x200a, 0x2028, 0x2029, 0x202f, 0x205f,
		0x3000:
		return true
	}
	return false
}

// runeSlice returns the token for the rune range [i, j).
func runeSlice(tok *Token, i, j int) *Token {
	rs := []rune(tok.text)
	if i < 0 {
		i = 0
	}
	if j > len(rs) {
		j = len(rs)
	}
	if j < i {
		j = i
	}
	byteOff := len(string(rs[:i]))
	return tok.derive(string(rs[i:j]), byteOff)
}

// matchSingleAttribute implements match_single_attribute at rune offset i,
// returning the attribute and the end offset, or nil.
func matchSingleAttribute(tok *Token, rs []rune, i int) (*attrNode, int) {
	start := i
	j := i
	for j < len(rs) && isPySpace(rs[j]) {
		j++
	}
	if j == start {
		return nil, -1
	}
	spaceEnd := j
	// (?!\d)
	if j < len(rs) && rs[j] >= '0' && rs[j] <= '9' {
		return nil, -1
	}
	nameStart := j
	for j < len(rs) {
		c := rs[j]
		if c == ' ' || c == '=' || c == '/' || c == '>' ||
			c == '\n' || c == '\t' || c == '\r' {
			break
		}
		j++
	}
	if j == nameStart {
		return nil, -1
	}
	nameEnd := j
	a := &attrNode{
		space: runeSlice(tok, start, spaceEnd),
		name:  runeSlice(tok, nameStart, nameEnd),
	}
	// Alternative 1: eq = \s*=\s* followed by a value.
	k := j
	for k < len(rs) && isPySpace(rs[k]) {
		k++
	}
	if k < len(rs) && rs[k] == '=' {
		eqStart := j
		k++
		for k < len(rs) && isPySpace(rs[k]) {
			k++
		}
		eqEnd := k
		if k < len(rs) && (rs[k] == '"' || rs[k] == '\'') {
			q := rs[k]
			for e := k + 1; e < len(rs); e++ {
				if rs[e] == q {
					a.eq = runeSlice(tok, eqStart, eqEnd)
					a.quote = runeSlice(tok, k, k+1)
					a.value = runeSlice(tok, k+1, e)
					return a, e + 1
				}
			}
		}
		// alt_value: [^\s'">/]+
		e := k
		for e < len(rs) {
			c := rs[e]
			if isPySpace(c) || c == '\'' || c == '"' || c == '>' || c == '/' {
				break
			}
			e++
		}
		if e > k {
			a.eq = runeSlice(tok, eqStart, eqEnd)
			a.value = runeSlice(tok, k, e)
			a.quote = tok.derive("", 0)
			return a, e
		}
		return nil, -1
	}
	// Alternative 2: simple_value with the original's negative lookahead,
	// whose character class is [ \\n\\t\\r] in a raw string, that is the
	// characters space, backslash, "n", "t" and "r".
	p := nameEnd
	for {
		if p < len(rs) && rs[p] == '=' {
			return nil, -1
		}
		if p < len(rs) && (rs[p] == ' ' || rs[p] == '\\' || rs[p] == 'n' ||
			rs[p] == 't' || rs[p] == 'r') {
			p++
			continue
		}
		break
	}
	a.quote = tok.derive("", 0)
	a.value = tok.derive("", 0)
	a.eq = tok.derive("", 0)
	return a, nameEnd
}

// matchTag implements match_tag.
func matchTag(tok *Token) *tagNode {
	prefix, name, suffix, space, hasSuffix, end := matchTagPrefixAndName(tok)
	node := &tagNode{prefix: prefix, name: name, suffix: suffix,
		space: space, hasSuffix: hasSuffix}
	rest := runeSlice(tok, end, len([]rune(tok.text)))
	rs := []rune(rest.text)
	i := 0
	for i < len(rs) {
		a, next := matchSingleAttribute(rest, rs, i)
		if a == nil {
			i++
			continue
		}
		node.attrs = append(node.attrs, a)
		node.suffix = runeSlice(rest, next, len(rs))
		node.hasSuffix = true
		if next == i {
			i++
		} else {
			i = next
		}
	}
	return node
}

// parseTag implements parse_tag.
func parseTag(tok *Token, namespace map[string]string, restricted bool) (*tagNode, error) {
	node := matchTag(tok)
	updateNamespace(node.attrs, namespace)
	prefix := ""
	hasPrefix := false
	if strings.Contains(node.name.text, ":") {
		prefix = strings.SplitN(node.name.text, ":", 2)[0]
		hasPrefix = true
	}
	def := nsXML
	if hasPrefix {
		if v, ok := namespace[prefix]; ok {
			def = v
		}
	} else if v, ok := namespace[""]; ok {
		def = v
	}
	node.namespace = def
	ns, err := unpackAttributes(node.attrs, namespace, def, restricted)
	if err != nil {
		return nil, err
	}
	node.ns = ns
	node.nsMap = namespace
	return node, nil
}

func updateNamespace(attrs []*attrNode, namespace map[string]string) {
	for _, a := range attrs {
		name := a.name.text
		value := a.value.text
		if name == "xmlns" {
			namespace[""] = value
		} else if strings.HasPrefix(name, "xmlns:") {
			namespace[name[6:]] = value
		}
	}
}

func unpackAttributes(attrs []*attrNode, namespace map[string]string,
	def string, restricted bool) (*nsAttrs, error) {

	out := newNSAttrs()
	for _, a := range attrs {
		name := a.name.text
		ns := def
		if i := strings.Index(name, ":"); i >= 0 {
			prefix := name[:i]
			name = name[i+1:]
			if v, ok := namespace[prefix]; ok {
				ns = v
			} else if restricted {
				return nil, &undefinedPrefixError{prefix: prefix}
			}
		}
		out.Set(ns, name, a.value)
	}
	return out, nil
}

type undefinedPrefixError struct{ prefix string }

func (e *undefinedPrefixError) Error() string {
	return "Undefined namespace prefix: " + e.prefix + "."
}

// identify classifies a token, as identify does.
func identify(s string) (string, error) {
	if strings.HasPrefix(s, "<") {
		if strings.HasPrefix(s, "<!--") {
			if i, j, ok := findDoubleHyphen(s[4:]); ok {
				return "", &parseErrInfo{
					msg: "The string '--' is not allowed in a comment.",
					lo:  4 + i, hi: 4 + j,
				}
			}
			return "comment", nil
		}
		if strings.HasPrefix(s, "<![CDATA[") {
			return "cdata", nil
		}
		if strings.HasPrefix(s, "<!") {
			return "declaration", nil
		}
		if strings.HasPrefix(s, "<?xml") {
			return "xml_declaration", nil
		}
		if strings.HasPrefix(s, "<?") {
			return "processing_instruction", nil
		}
		if strings.HasPrefix(s, "</") {
			return "end_tag", nil
		}
		if strings.HasSuffix(s, "/>") {
			return "empty_tag", nil
		}
		if strings.HasSuffix(s, ">") {
			return "start_tag", nil
		}
		return "error", nil
	}
	return "text", nil
}

type parseErrInfo struct {
	msg    string
	lo, hi int
}

func (e *parseErrInfo) Error() string { return e.msg }

// findDoubleHyphen implements the match_double_hyphen pattern: "--" not
// followed by any number of "-" and then ">".
func findDoubleHyphen(s string) (int, int, bool) {
	rs := []rune(s)
	for i := 0; i+1 < len(rs); i++ {
		if rs[i] != '-' || rs[i+1] != '-' {
			continue
		}
		j := i + 2
		for j < len(rs) && rs[j] == '-' {
			j++
		}
		if j < len(rs) && rs[j] == '>' {
			continue
		}
		return i, i + 2, true
	}
	return 0, 0, false
}

// ---------------------------------------------------------------------------
// element parser

// pevent is one parser event.
type pevent struct {
	kind     string
	token    *Token
	pi       map[string]*Token
	start    *tagNode
	end      *tagNode
	children []*pevent
}

type elementParser struct {
	stream     []*Token
	queue      []*pevent
	index      []indexEntry
	namespaces []map[string]string
	restricted bool
}

type indexEntry struct {
	name string
	pos  int
}

func newElementParser(stream []*Token, defaults map[string]string,
	restricted bool) *elementParser {

	ns := map[string]string{}
	for k, v := range defaults {
		ns[k] = v
	}
	return &elementParser{
		stream:     stream,
		namespaces: []map[string]string{ns},
		restricted: restricted,
	}
}

func copyNS(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func (p *elementParser) parseAll() ([]*pevent, error) {
	for _, tok := range p.stream {
		item, err := p.parse(tok)
		if err != nil {
			return nil, err
		}
		p.queue = append(p.queue, item)
	}
	return p.queue, nil
}

func (p *elementParser) parse(tok *Token) (*pevent, error) {
	kind, err := identify(tok.text)
	if err != nil {
		if info, ok := err.(*parseErrInfo); ok {
			return nil, newParseError(info.msg, runeSlice(tok, info.lo, info.hi))
		}
		return nil, err
	}
	switch kind {
	case "comment":
		return &pevent{kind: "comment", token: tok}, nil
	case "cdata":
		return &pevent{kind: "cdata", token: tok}, nil
	case "text":
		return &pevent{kind: "text", token: tok}, nil
	case "processing_instruction":
		pi := matchProcessingInstruction(tok)
		if pi == nil {
			return &pevent{kind: "default", token: tok}, nil
		}
		return &pevent{kind: "processing_instruction", pi: pi}, nil
	case "start_tag":
		namespace := copyNS(p.namespaces[len(p.namespaces)-1])
		p.namespaces = append(p.namespaces, namespace)
		node, err := parseTag(tok, namespace, p.restricted)
		if err != nil {
			return nil, err
		}
		p.index = append(p.index, indexEntry{node.name.text, len(p.queue)})
		return &pevent{kind: "start_tag", start: node}, nil
	case "end_tag":
		if len(p.namespaces) == 0 {
			return nil, newParseError("Unexpected end tag.", tok)
		}
		namespace := p.namespaces[len(p.namespaces)-1]
		p.namespaces = p.namespaces[:len(p.namespaces)-1]
		node, err := parseTag(tok, namespace, p.restricted)
		if err != nil {
			return nil, err
		}
		found := false
		var start *tagNode
		var children []*pevent
		for len(p.index) > 0 {
			e := p.index[len(p.index)-1]
			p.index = p.index[:len(p.index)-1]
			if e.name == node.name.text {
				start = p.queue[e.pos].start
				children = append(children, p.queue[e.pos+1:]...)
				p.queue = p.queue[:e.pos]
				found = true
				break
			}
		}
		if !found {
			return nil, newParseError("Unexpected end tag.", tok)
		}
		return &pevent{kind: "element", start: start, end: node, children: children}, nil
	case "empty_tag", "xml_declaration":
		namespace := copyNS(p.namespaces[len(p.namespaces)-1])
		node, err := parseTag(tok, namespace, p.restricted)
		if err != nil {
			return nil, err
		}
		return &pevent{kind: "element", start: node, end: nil}, nil
	}
	return &pevent{kind: "default", token: tok}, nil
}

// matchProcessingInstruction implements match_processing_instruction.
func matchProcessingInstruction(tok *Token) map[string]*Token {
	rs := []rune(tok.text)
	if len(rs) < 2 || rs[0] != '<' || rs[1] != '?' {
		return nil
	}
	i := 2
	nameStart := i
	for i < len(rs) && isWordRune(rs[i]) {
		i++
	}
	if i == nameStart {
		return nil
	}
	nameEnd := i
	// text: .*? up to "?>"
	for j := i; j+1 < len(rs); j++ {
		if rs[j] == '?' && rs[j+1] == '>' {
			return map[string]*Token{
				"name": runeSlice(tok, nameStart, nameEnd),
				"text": runeSlice(tok, nameEnd, j),
			}
		}
	}
	return nil
}

func isWordRune(c rune) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') || c >= 0x80
}
