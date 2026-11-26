// Element parser: parser.py.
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

import "strings"

// attribute mirrors the parsed attribute dicts of the original parser.
type attribute struct {
	space string
	name  string
	eq    string
	quote string
	value string
}

// parseNode is a parsed start- or end-tag node.
type parseNode struct {
	prefix    string
	name      string
	suffix    string
	attrs     []attribute
	space     string
	namespace string
	nsAttrs   map[nsKey]string
	nsOrder   []nsKey
	nsMap     map[string]string
	pos       int
}

type nsKey struct {
	ns   string
	name string
}

// matchTagName parses a tag token into prefix/name, returning the index
// where the name ends.
func matchTagName(s string) (prefix, name string, nameEnd int) {
	i := 0
	prefix = ""
	if len(s) > 0 && s[0] == '<' {
		i = 1
		prefix = "<"
		if len(s) > 1 && s[1] == '/' {
			i = 2
			prefix = "</"
		}
	}
	j := i
	for j < len(s) {
		c := s[j]
		if c == ' ' || c == '\n' || c == '\t' || c == '\r' || c == '/' || c == '>' {
			break
		}
		j++
	}
	name = s[i:j]
	return prefix, name, j
}

// parseAttrs extracts attributes from the remainder of the tag token,
// mirroring match_single_attribute.finditer.
func parseAttrs(s string) (attrs []attribute, lastEnd int) {
	i := 0
	lastEnd = 0
	for {
		start := i
		for i < len(s) && (s[i] == ' ' || s[i] == '\n' || s[i] == '\t' || s[i] == '\r') {
			i++
		}
		if i == start || i >= len(s) {
			return attrs, lastEnd
		}
		if s[i] >= '0' && s[i] <= '9' {
			i = start + 1
			continue
		}
		ns := i
		for ns < len(s) && s[ns] != ' ' && s[ns] != '=' && s[ns] != '/' &&
			s[ns] != '>' && s[ns] != '\n' && s[ns] != '\t' && s[ns] != '\r' {
			ns++
		}
		if ns == i {
			i = start + 1
			continue
		}
		a := attribute{space: s[start:i], name: s[i:ns]}
		i = ns
		j := i
		for j < len(s) && (s[j] == ' ' || s[j] == '\n' || s[j] == '\t' || s[j] == '\r') {
			j++
		}
		if j < len(s) && s[j] == '=' {
			k := j + 1
			for k < len(s) && (s[k] == ' ' || s[k] == '\n' || s[k] == '\t' || s[k] == '\r') {
				k++
			}
			if k < len(s) && (s[k] == '"' || s[k] == '\'') {
				q := s[k]
				e := k + 1
				for e < len(s) && s[e] != q {
					e++
				}
				if e < len(s) {
					a.eq = s[i:k]
					a.quote = string(q)
					a.value = s[k+1 : e]
					i = e + 1
					attrs = append(attrs, a)
					lastEnd = i
					continue
				}
			} else {
				e := k
				for e < len(s) && s[e] != ' ' && s[e] != '\'' && s[e] != '"' && s[e] != '>' && s[e] != '/' {
					e++
				}
				if e > k {
					a.eq = s[i:k]
					a.quote = ""
					a.value = s[k:e]
					i = e
					attrs = append(attrs, a)
					lastEnd = i
					continue
				}
			}
			i = start + 1
			continue
		}
		k := i
		for k < len(s) && (s[k] == ' ' || s[k] == '\n' || s[k] == '\t' || s[k] == '\r') {
			k++
		}
		if k < len(s) && s[k] == '=' {
			i = start + 1
			continue
		}
		a.quote = ""
		a.value = ""
		a.eq = ""
		attrs = append(attrs, a)
		i = ns
		lastEnd = i
	}
}

// matchTagSuffix matches the trailing (?P<space>\s*)/?>) of the tag regex.
func matchTagSuffix(s string) (suffix, space string) {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\n' || s[i] == '\t' || s[i] == '\r') {
		i++
	}
	space = s[:i]
	if i < len(s) && s[i] == '/' {
		i++
	}
	if i < len(s) && s[i] == '>' {
		i++
		return s[:i], space
	}
	return "", ""
}

// findDoubleHyphen searches for "--" not followed by "->" (with any
// number of extra '-' allowed before '>').
func findDoubleHyphen(s string) int {
	i := 0
	for i+1 < len(s) {
		if s[i] == '-' && s[i+1] == '-' {
			j := i + 2
			for j < len(s) && s[j] == '-' {
				j++
			}
			if j < len(s) && s[j] == '>' {
				i = j
				continue
			}
			return i
		}
		i++
	}
	return -1
}

// elemItem is one parsed item in the element queue.
type elemItem struct {
	kind     string
	start    *parseNode
	end      *parseNode
	token    *Token
	children []*elemItem
	pi       *piData
}

type piData struct {
	name string
	text string
}

// elementParser mirrors ElementParser.
type elementParser struct {
	defaultNamespaces map[string]string
	restrictedNS      bool
	queue             []*elemItem
	index             []indexEntry
	namespaces        []map[string]string
}

type indexEntry struct {
	name string
	pos  int
}

// parseElementProgram runs the parser, returning the queue.
func parseElementProgram(tokens []*Token, defaultNamespaces map[string]string, restricted bool) ([]*elemItem, error) {
	p := &elementParser{
		defaultNamespaces: defaultNamespaces,
		restrictedNS:      restricted,
		namespaces:        []map[string]string{copyNS(defaultNamespaces)},
	}
	for _, tok := range tokens {
		item, err := p.parse(tok)
		if err != nil {
			return nil, err
		}
		p.queue = append(p.queue, item)
	}
	return p.queue, nil
}

// identify determines the token kind, as identify() in parser.py.
func identify(s string) string {
	if strings.HasPrefix(s, "<") {
		if strings.HasPrefix(s, "<!--") {
			rest := s[4:]
			if idx := findDoubleHyphen(rest); idx >= 0 {
				// The "comment!" kind signals the double-hyphen error.
				return "comment!"
			}
			return "comment"
		}
		if strings.HasPrefix(s, "<![CDATA[") {
			return "cdata"
		}
		if strings.HasPrefix(s, "<!") {
			return "declaration"
		}
		if strings.HasPrefix(s, "<?xml") {
			return "xml_declaration"
		}
		if strings.HasPrefix(s, "<?") {
			return "processing_instruction"
		}
		if strings.HasPrefix(s, "</") {
			return "end_tag"
		}
		if strings.HasSuffix(s, "/>") {
			return "empty_tag"
		}
		if strings.HasSuffix(s, ">") {
			return "start_tag"
		}
		return "error"
	}
	return "text"
}

func copyNS(m map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

func (p *elementParser) parse(tok *Token) (*elemItem, error) {
	kind := identify(tok.s)
	item := &elemItem{kind: kind, token: tok}
	switch kind {
	case "comment!":
		rest := tok.s[4:]
		idx := findDoubleHyphen(rest)
		return nil, newParseError("The string '--' is not allowed in a comment.",
			newToken(rest[idx:idx+2], tok.pos+4+idx, tok.source, tok.filename))
	case "comment", "cdata", "text":
		return item, nil
	case "declaration":
		item.kind = "default"
		return item, nil
	case "processing_instruction":
		name, text, ok := matchProcessingInstruction(tok.s)
		if !ok {
			item.kind = "default"
			return item, nil
		}
		item.pi = &piData{name: name, text: text}
		return item, nil
	case "xml_declaration", "empty_tag":
		ns := copyNS(p.namespaces[len(p.namespaces)-1])
		node, err := p.parseTag(tok, ns)
		if err != nil {
			return nil, err
		}
		item.kind = "element"
		item.start = node
		return item, nil
	case "start_tag":
		ns := copyNS(p.namespaces[len(p.namespaces)-1])
		p.namespaces = append(p.namespaces, ns)
		node, err := p.parseTag(tok, ns)
		if err != nil {
			return nil, err
		}
		p.index = append(p.index, indexEntry{name: node.name, pos: len(p.queue)})
		item.start = node
		return item, nil
	case "end_tag":
		if len(p.namespaces) == 0 {
			return nil, newParseError("Unexpected end tag.", tok)
		}
		ns := p.namespaces[len(p.namespaces)-1]
		p.namespaces = p.namespaces[:len(p.namespaces)-1]
		node, err := p.parseTag(tok, ns)
		if err != nil {
			return nil, err
		}
		var start *parseNode
		var children []*elemItem
		found := false
		for len(p.index) > 0 {
			e := p.index[len(p.index)-1]
			p.index = p.index[:len(p.index)-1]
			if e.name == node.name {
				start = p.queue[e.pos].start
				// Copy: the queue's backing array is reused by
				// later appends, which would otherwise rewrite
				// the children collected here.
				children = append([]*elemItem{}, p.queue[e.pos+1:]...)
				p.queue = p.queue[:e.pos]
				found = true
				break
			}
		}
		if !found {
			return nil, newParseError("Unexpected end tag.", tok)
		}
		return &elemItem{kind: "element", start: start, end: node, token: tok, children: children}, nil
	}
	item.kind = "default"
	return item, nil
}

func matchProcessingInstruction(s string) (string, string, bool) {
	if !strings.HasPrefix(s, "<?") {
		return "", "", false
	}
	rest := s[2:]
	i := 0
	for i < len(rest) {
		c := rest[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
			i++
			continue
		}
		break
	}
	if i == 0 {
		return "", "", false
	}
	name := rest[:i]
	if idx := strings.Index(rest[i:], "?>"); idx >= 0 {
		return name, rest[i : i+idx], true
	}
	return "", "", false
}

// NonePrefixKey represents the None key of the Python namespace dict.
const NonePrefixKey = "\x00none"

// parseTag parses a start/end tag token into a parseNode.
func (p *elementParser) parseTag(tok *Token, namespace map[string]string) (*parseNode, error) {
	node := &parseNode{pos: tok.pos}
	prefix, name, nameEnd := matchTagName(tok.s)
	node.prefix = prefix
	node.name = name
	// The initial suffix comes from the tag regex; the attribute loop
	// overrides it whenever at least one attribute matches.
	initSuffix, initSpace := matchTagSuffix(tok.s[nameEnd:])
	attrs, lastEnd := parseAttrs(tok.s[nameEnd:])
	node.attrs = attrs
	if len(attrs) > 0 {
		node.suffix = tok.s[nameEnd+lastEnd:]
	} else {
		node.suffix = initSuffix
		node.space = initSpace
	}
	updateNamespace(attrs, namespace)
	pfx := ""
	if idx := strings.Index(name, ":"); idx >= 0 {
		pfx = name[:idx]
	}
	def, ok := namespace[pfx]
	if !ok {
		def = XMLNS_NS
	}
	node.namespace = def
	node.nsMap = namespace
	var err error
	node.nsAttrs, node.nsOrder, err = unpackAttributes(attrs, namespace, def, p.restrictedNS)
	if err != nil {
		return nil, err
	}
	return node, nil
}

func updateNamespace(attrs []attribute, namespace map[string]string) {
	for _, a := range attrs {
		if a.name == "xmlns" {
			namespace[NonePrefixKey] = a.value
		} else if strings.HasPrefix(a.name, "xmlns:") {
			namespace[a.name[6:]] = a.value
		}
	}
}

func unpackAttributes(attrs []attribute, namespace map[string]string, def string, restricted bool) (map[nsKey]string, []nsKey, error) {
	out := map[nsKey]string{}
	var order []nsKey
	for _, a := range attrs {
		name := a.name
		var ns string
		if idx := strings.Index(name, ":"); idx >= 0 {
			prefix := name[:idx]
			name = name[idx+1:]
			if v, ok := namespace[prefix]; ok {
				ns = v
			} else if restricted {
				return nil, nil, newKeyError(goSprintf("Undefined namespace prefix: %s.", prefix))
			} else {
				ns = def
			}
		} else {
			ns = def
		}
		if _, exists := out[nsKey{ns, name}]; !exists {
			order = append(order, nsKey{ns, name})
		}
		out[nsKey{ns, name}] = a.value
	}
	return out, order, nil
}
