// Utility functions from utils.py and loader support.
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
	"fmt"
	"os"
	"regexp"
	"strings"
)

// getAttrValue is the generic attribute lookup used by templates.
func getAttrValue(v Value, attr string) (Value, error) {
	return pyGetAttr(v, attr)
}

// XML namespace URIs used by the template language.
const (
	XMLNS_NS = "http://www.w3.org/2000/xmlns/"
	XML_NS   = "http://www.w3.org/XML/1998/namespace"
	XHTML_NS = "http://www.w3.org/1999/xhtml"
	TAL_NS   = "http://xml.zope.org/namespaces/tal"
	META_NS  = "http://xml.zope.org/namespaces/meta"
	METAL_NS = "http://xml.zope.org/namespaces/metal"
	XI_NS    = "http://www.w3.org/2001/XInclude"
	I18N_NS  = "http://xml.zope.org/namespaces/i18n"
	PY_NS    = "http://genshi.edgewall.org/"
)

// Boolean HTML attributes (zpt/template.py).
var booleanHTMLAttributes = map[string]bool{
	"compact": true, "nowrap": true, "ismap": true, "declare": true,
	"noshade": true, "checked": true, "disabled": true, "readonly": true,
	"multiple": true, "selected": true, "noresize": true, "defer": true,
}

// kvPair is a key/value pair used for formatted exception arguments.
type kvPair struct {
	key   string
	value Value
}

// readFileSource reads a file as UTF-8 text with replacement on error.
func readFileSource(filename string) ([]byte, error) {
	return os.ReadFile(filename)
}

// goSprintf formats a message like Python's str formatting of args via %.
func goSprintf(format string, args ...interface{}) string {
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}

var reMeta = regexp.MustCompile(
	`<meta\s+http-equiv=["']?Content-Type["']?\s+` +
		`content=["']?([^;]+);\s*charset=([^"'\s]+)\s*(?:["']\s*)?(?:/\s*)?>`)

var reEncodingBytes = regexp.MustCompile(`encoding\s*=\s*(?:"|')(?P<encoding>[\w\-]+)(?:"|')`)

// xmlPrefixes mirrors utils.xml_prefixes (reversed by _xml_prefixes), with
// the "<?xml" prefix encoded in each encoding.
var xmlPrefixes = []struct {
	bom      []byte
	prefix   []byte
	encoding string
}{
	{[]byte{0xFF, 0xFE, 0x00, 0x00}, utf32BOMLE, "utf-32"},
	{[]byte{0xFF, 0xFE, 0x00, 0x00}, utf32lePrefix, "utf-32-le"},
	{[]byte{0x00, 0x00, 0xFE, 0xFF}, utf32bePrefix, "utf-32-be"},
	{[]byte{0xFF, 0xFE}, utf16BOMLE, "utf-16"},
	{[]byte{0xFF, 0xFE}, utf16lePrefix, "utf-16-le"},
	{[]byte{0xFE, 0xFF}, utf16bePrefix, "utf-16-be"},
	{[]byte{0xEF, 0xBB, 0xBF}, utf8sigPrefix, "utf-8-sig"},
}

var utf16lePrefix = []byte{'<', 0, '?', 0, 'x', 0, 'm', 0, 'l', 0}
var utf16bePrefix = []byte{0, '<', 0, '?', 0, 'x', 0, 'm', 0, 'l'}
var utf32lePrefix = []byte{'<', 0, 0, 0, '?', 0, 0, 0, 'x', 0, 0, 0, 'm', 0, 0, 0, 'l', 0, 0, 0}
var utf32bePrefix = []byte{0, 0, 0, '<', 0, 0, 0, '?', 0, 0, 0, 'x', 0, 0, 0, 'm', 0, 0, 0, 'l'}
var utf16BOMLE = append(append([]byte{}, []byte{0xFF, 0xFE}...), utf16lePrefix...)
var utf32BOMLE = append(append([]byte{}, []byte{0xFF, 0xFE, 0x00, 0x00}...), utf32lePrefix...)
var utf8sigPrefix = append([]byte{0xEF, 0xBB, 0xBF}, []byte("<?xml")...)

// readBytesBody mirrors utils.read_bytes: (document, encoding, content_type).
func readBytesBody(body []byte, defaultEncoding string) (string, string, string, error) {
	plainXML := []byte("<?xml")
	for _, p := range xmlPrefixes {
		if bytesHasPrefix(body, p.bom) {
			doc, err := decodeBytes(body, p.encoding, "strict")
			if err != nil {
				return "", "", "", err
			}
			ct := ""
			if strings.HasPrefix(doc, "<?xml") {
				ct = "text/xml"
			}
			return doc, p.encoding, ct, nil
		}
		if string(p.prefix) != string(plainXML) && bytesHasPrefix(body, p.prefix) {
			doc, err := decodeBytes(body, p.encoding, "strict")
			if err != nil {
				return "", "", "", err
			}
			return doc, p.encoding, "text/xml", nil
		}
	}
	var ct, enc string
	if bytesHasPrefix(body, plainXML) {
		ct = "text/xml"
		enc = readXMLEncoding(body)
		if enc == "" {
			enc = defaultEncoding
		}
	} else {
		var err error
		ct, enc, err = detectEncoding(body, defaultEncoding)
		if err != nil {
			return "", "", "", err
		}
	}
	doc, err := decodeBytes(body, enc, "strict")
	if err != nil {
		return "", "", "", err
	}
	return doc, enc, ct, nil
}

func bytesHasPrefix(b, pre []byte) bool {
	if len(b) < len(pre) {
		return false
	}
	for i, c := range pre {
		if b[i] != c {
			return false
		}
	}
	return true
}

// readXMLEncoding mirrors read_xml_encoding.
func readXMLEncoding(body []byte) string {
	if bytesHasPrefix(body, []byte("<?xml")) {
		if m := reEncodingBytes.FindSubmatchIndex(body); m != nil {
			return string(body[m[2]:m[3]])
		}
	}
	return ""
}

// detectEncoding mirrors detect_encoding for a bytes body.
func detectEncoding(body []byte, defaultEncoding string) (string, string, error) {
	// decode ascii, ignore
	ascii := make([]byte, 0, len(body))
	for _, b := range body {
		if b < 0x80 {
			ascii = append(ascii, b)
		}
	}
	if m := reMeta.FindSubmatch(ascii); m != nil {
		return string(m[1]), string(m[2]), nil
	}
	return "", defaultEncoding, nil
}

// char2entity mirrors char2entity.
func char2entity(c rune) string {
	if name, ok := codepoint2name[int(c)]; ok {
		return "&" + name + ";"
	}
	return goSprintf("&#%d;", int(c))
}

var reEntity = regexp.MustCompile(`(&(#?)(x?)(\d{1,5}|\w{1,8});)`)

// decodeHTMLEntities mirrors decode_htmlentities.
func decodeHTMLEntities(s string) string {
	return reEntity.ReplaceAllStringFunc(s, func(m string) string {
		// m has the form &rest;
		body := m[1 : len(m)-1]
		if strings.HasPrefix(body, "#") {
			body = body[1:]
			if strings.HasPrefix(body, "x") || strings.HasPrefix(body, "X") {
				return string(rune(parseHex(body[1:])))
			}
			return string(rune(parseInt(body)))
		}
		if cp, ok := name2codepoint[body]; ok {
			return string(rune(cp))
		}
		return m
	})
}

func parseHex(s string) int {
	n := 0
	for _, c := range s {
		n *= 16
		switch {
		case c >= '0' && c <= '9':
			n += int(c - '0')
		case c >= 'a' && c <= 'f':
			n += int(c-'a') + 10
		case c >= 'A' && c <= 'F':
			n += int(c-'A') + 10
		}
	}
	return n
}

func parseInt(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return n
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// limitString mirrors limit_string.
func limitString(s string, maxLength int) string {
	if maxLength == 0 {
		maxLength = 53
	}
	if len(s) > maxLength {
		return s[:maxLength-3] + "..."
	}
	return s
}

// valueReprDefault mirrors utils.value_repr.
func valueReprDefault(v Value) (Value, error) {
	if s, ok := v.(*pyStrT); ok {
		short := limitString(s.v, 53)
		return strVal(strings.ReplaceAll(short, "\n", "\\n")), nil
	}
	if i, ok := v.(*pyIntT); ok {
		return i, nil
	}
	if f, ok := v.(*pyFloatT); ok {
		return f, nil
	}
	if d, ok := v.(*pyDictT); ok {
		return strVal(goSprintf("{...} (%d)", d.live())), nil
	}
	if sc, ok := v.(*pyScopeT); ok {
		return strVal(goSprintf("{...} (%d)", sc.len())), nil
	}
	// name = str(getattr(value, '__name__', None)),
	name := "None"
	if n, err := getAttrValue(v, "__name__"); err == nil {
		if ns, ok := n.(*pyStrT); ok {
			name = ns.v
		} else if n != nil {
			s, serr := strOf(n)
			if serr != nil {
				return nil, serr
			}
			name = s
		} else {
			name = "None"
		}
	} else {
		name = "-"
	}
	// Note the tuple quirk in the original: name is a 1-tuple.
	return strVal(goSprintf("<%s ('%s',) at %s>", typeName(v), name, hexOfValue(v))), nil
}

// hexOfValue formats a stable fake address like hex(abs(id(value))).
func hexOfValue(v Value) string {
	return "0x" + fakeAddr(v)
}

// joinStrs mirrors utils.join: concatenates a stream of strings.
func joinStrs(stream []Value) (string, error) {
	failIdx := -1
	var failName string
	for i, v := range stream {
		if _, ok := v.(*pyStrT); !ok {
			failIdx = i
			failName = typeName(v)
			break
		}
	}
	if failIdx < 0 {
		var b strings.Builder
		for _, v := range stream {
			b.WriteString(v.(*pyStrT).v)
		}
		return b.String(), nil
	}
	// Mirror the fallback: coerce each element with str(), which may
	// raise; if nothing raises, the original error is re-raised.
	for _, v := range stream {
		if _, err := strOf(v); err != nil {
			return "", err
		}
	}
	return "", raiseTypeErr("sequence item %d: expected str instance, %s found",
		failIdx, failName)
}

// lookupAttr mirrors utils.lookup_attr.
func lookupAttr(obj Value, key string) (Value, error) {
	v, err := getAttrValue(obj, key)
	if err == nil {
		return v, nil
	}
	if !excInstanceOf2(err, "AttributeError") {
		return nil, err
	}
	// try __getitem__
	if it, ok := obj.(interface {
		getItem(Value) (Value, error)
	}); ok {
		v, err2 := it.getItem(strVal(key))
		if err2 == nil {
			return v, nil
		}
		if excInstanceOf2(err2, "KeyError") {
			return nil, err
		}
		return nil, err2
	}
	return nil, err
}

func excInstanceOf2(err error, class string) bool {
	e := pyExcFrom(err)
	if e == nil {
		return false
	}
	return excIsSub(e.typ.name, class)
}

// mangleName mirrors compiler.mangle: RE_MANGLE.sub('_', str(string))
// where \w matches unicode word characters.
func mangleName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '_' || isIdentCont(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return b.String()
}
