// Template tokenizer: Token and the XML shallow parser from tokenize.py.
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

// Token is a str subclass that remembers where in the source it came from.
type Token struct {
	s        string
	pos      int
	source   string
	filename string
}

// String returns the token text.
func (t *Token) String() string { return t.s }

// Pos returns the token's offset in the source.
func (t *Token) Pos() int { return t.pos }

// Location returns the (line, column) of the token in its source.
func (t *Token) Location() (int, int) {
	if t.source == "" {
		return 0, t.pos
	}
	body := t.source[:t.pos]
	line := strings.Count(body, "\n")
	return line + 1, t.pos - strings.LastIndex(body, "\n") - 1
}

func newToken(s string, pos int, source, filename string) *Token {
	return &Token{s: s, pos: pos, source: source, filename: filename}
}

func (t *Token) slice(start, end int) *Token {
	if start < 0 {
		start = 0
	}
	if end > len(t.s) {
		end = len(t.s)
	}
	if start > end {
		start = end
	}
	return newToken(t.s[start:end], t.pos+start, t.source, t.filename)
}

// ---------------------------------------------------------------- XML lexer

// isNameStrt matches the NameStrt character class of the XML scanner.
func isNameStrt(r rune) bool {
	if r < 0x80 {
		return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') ||
			r == '_' || r == ':' || r == '@'
	}
	return true
}

// isNameChar matches the NameChar class.
func isNameChar(r rune) bool {
	if r < 0x80 {
		return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') ||
			(r >= '0' && r <= '9') || r == '_' || r == ':' || r == '.' || r == '-'
	}
	return true
}

// isSpaceChar matches the whitespace class used by the scanner.
func isSpaceChar(r rune) bool {
	return r == ' ' || r == '\n' || r == '\t' || r == '\r'
}

// xmlScanner walks the source producing markup tokens, mirroring the
// XML_SPE regular expression of the original tokenizer.
type xmlScanner struct {
	src  []rune
	file string
}

func newXMLScanner(body, filename string) *xmlScanner {
	return &xmlScanner{src: []rune(body), file: filename}
}

// scanName consumes a Name production, returning its length (0 if none).
func (x *xmlScanner) scanName(at int) int {
	i := at
	if i >= len(x.src) || !isNameStrt(x.src[i]) {
		return 0
	}
	i++
	for i < len(x.src) && isNameChar(x.src[i]) {
		i++
	}
	return i - at
}

// scanS consumes whitespace, returning its length.
func (x *xmlScanner) scanS(at int) int {
	i := at
	for i < len(x.src) && isSpaceChar(x.src[i]) {
		i++
	}
	return i - at
}

// scanS1 matches [\n\r\t ] (single char).
func (x *xmlScanner) scanS1(at int) int {
	if at < len(x.src) {
		switch x.src[at] {
		case '\n', '\r', '\t', ' ':
			return 1
		}
	}
	return 0
}

// scanQuoted consumes a quoted attribute value, returning its length.
func (x *xmlScanner) scanQuoted(at int) int {
	if at >= len(x.src) {
		return 0
	}
	q := x.src[at]
	if q != '"' && q != '\'' {
		return 0
	}
	i := at + 1
	for i < len(x.src) {
		if x.src[i] == q {
			return i + 1 - at
		}
		i++
	}
	return 0
}

// scanSimple consumes an unquoted attribute value (Simple).
func (x *xmlScanner) scanSimple(at int) int {
	i := at
	for i < len(x.src) {
		r := x.src[i]
		if r == '"' || r == '\'' || r == '>' || r == '/' {
			break
		}
		i++
	}
	return i - at
}

// scanAttVal consumes an attribute value (quoted or simple).
func (x *xmlScanner) scanAttVal(at int) int {
	if n := x.scanQuoted(at); n > 0 {
		return n
	}
	return x.scanSimple(at)
}

// scanCommentContent matches Until2Hyphens with optional ">".
func (x *xmlScanner) scanCommentContent(at int) int {
	i := at
	for {
		for i < len(x.src) && x.src[i] != '-' {
			i++
		}
		if i >= len(x.src) {
			return -1
		}
		i++
		if i < len(x.src) && x.src[i] == '-' {
			i++
			if i < len(x.src) && x.src[i] == '>' {
				i++
			}
			return i - at
		}
		if i >= len(x.src) {
			return -1
		}
		i++
	}
}

// scanCDATAContent matches CDATA_CE after "<![CDATA[".
func (x *xmlScanner) scanCDATAContent(at int) int {
	i := at
	for {
		for i < len(x.src) && x.src[i] != ']' {
			i++
		}
		if i >= len(x.src) {
			return -1
		}
		i++
		if i < len(x.src) && x.src[i] == ']' {
			i++
			if i < len(x.src) && x.src[i] == '>' {
				i++
				return i - at
			}
		}
		if i < len(x.src) && x.src[i] != ']' && x.src[i] != '>' {
			i++
			continue
		}
		if i < len(x.src) && x.src[i] == '>' {
			i++
			return i - at
		}
		if i >= len(x.src) {
			return -1
		}
	}
}

// scanPI matches PI_CE: Name (PI_Tail)?
func (x *xmlScanner) scanPI(at int) int {
	n := x.scanName(at)
	if n == 0 {
		return 0
	}
	i := at + n
	for {
		if strings.HasPrefix(x.str(i), "?>") {
			return i + 2 - at
		}
		s := x.scanS1(i)
		if s == 0 {
			return i - at
		}
		j := i + s
		for j < len(x.src) && x.src[j] != '?' {
			j++
		}
		for j < len(x.src) && x.src[j] == '?' {
			j++
		}
		if j >= len(x.src) {
			return j - at
		}
		if x.src[j] == '>' {
			return j + 1 - at
		}
		if x.src[j] != '?' {
			j++
			continue
		}
		return j - at
	}
}

// scanEndTag matches EndTagCE: Name (S)? ">"?
func (x *xmlScanner) scanEndTag(at int) int {
	n := x.scanName(at)
	if n == 0 {
		return 0
	}
	i := at + n
	i += x.scanS(i)
	if i < len(x.src) && x.src[i] == '>' {
		i++
	}
	return i - at
}

// scanMarkupDecl matches MarkupDeclCE: (?:[^\]"'><]+|QuoteSE)* ">"
func (x *xmlScanner) scanMarkupDecl(at int) int {
	i := at
	for i < len(x.src) {
		switch x.src[i] {
		case '>':
			return i + 1 - at
		case '"', '\'':
			q := x.src[i]
			j := i + 1
			for j < len(x.src) && x.src[j] != q {
				j++
			}
			if j < len(x.src) {
				i = j + 1
				continue
			}
			return -1
		default:
			i++
		}
	}
	return -1
}

// scanDocType matches DocTypeCE after "DOCTYPE".
func (x *xmlScanner) scanDocType(at int) int {
	i := at
	s := x.scanS(i)
	if s == 0 {
		return i - at
	}
	i += s
	n := x.scanName(i)
	if n == 0 {
		return i - at
	}
	i += n
	for {
		s := x.scanS(i)
		if s == 0 {
			break
		}
		j := i + s
		n := x.scanName(j)
		if n > 0 {
			i = j + n
			continue
		}
		q := x.scanQuoted(j)
		if q > 0 {
			i = j + q
			continue
		}
		break
	}
	i += x.scanS(i)
	if i < len(x.src) && x.src[i] == '[' {
		i++
		for i < len(x.src) {
			if x.src[i] == ']' {
				i++
				break
			}
			if x.src[i] == '<' {
				if strings.HasPrefix(x.str(i), "<!--") {
					c := x.scanCommentContent(i + 4)
					if c < 0 {
						return -1
					}
					i += 4 + c
					continue
				}
				if strings.HasPrefix(x.str(i), "<!") && i+2 < len(x.src) && x.src[i+2] != '-' {
					c := x.scanMarkupDecl(i + 2)
					if c < 0 {
						return -1
					}
					i += 2 + c
					continue
				}
				if strings.HasPrefix(x.str(i), "<?") {
					c := x.scanPI(i + 2)
					if c < 0 {
						return -1
					}
					i += 2 + c
					continue
				}
				i++
				continue
			}
			if x.src[i] == '%' {
				n := x.scanName(i + 1)
				if n > 0 {
					i += 1 + n
					if i < len(x.src) && x.src[i] == ';' {
						i++
					}
					continue
				}
			}
			if s := x.scanS(i); s > 0 {
				i += s
				continue
			}
			i++
		}
		i += x.scanS(i)
	}
	if i < len(x.src) && x.src[i] == '>' {
		i++
	}
	return i - at
}

// scanDecl matches DeclCE after "<!".
func (x *xmlScanner) scanDecl(at int) int {
	if strings.HasPrefix(x.str(at), "--") {
		c := x.scanCommentContent(at + 2)
		if c < 0 {
			return len(x.src) - at
		}
		return 2 + c
	}
	if strings.HasPrefix(x.str(at), "[CDATA[") {
		c := x.scanCDATAContent(at + 7)
		if c < 0 {
			return len(x.src) - at
		}
		return 7 + c
	}
	if strings.HasPrefix(x.str(at), "DOCTYPE") {
		c := x.scanDocType(at + 7)
		if c < 0 {
			return len(x.src) - at
		}
		return 7 + c
	}
	return 0
}

func (x *xmlScanner) str(at int) string {
	if at > len(x.src) {
		return ""
	}
	if at < 0 {
		at = 0
	}
	return string(x.src[at:])
}

// scanElemTag matches the ElemTagCE production.
func (x *xmlScanner) scanElemTag(at int) (total int, nameLen int) {
	n := x.scanName(at)
	if n == 0 {
		return 0, 0
	}
	i := at + n
	nameLen = n
	for {
		s := x.scanS(i)
		if s == 0 {
			break
		}
		j := i + s
		n2 := x.scanName(j)
		if n2 == 0 {
			i = j
			break
		}
		k := j + n2
		m := x.scanS(k)
		if k+m < len(x.src) && x.src[k+m] == '=' {
			v := k + m + 1
			v += x.scanS(v)
			av := x.scanAttVal(v)
			if av == 0 {
				av = x.scanSimple(v)
			}
			i = v + av
			continue
		}
		i = k
	}
	i += x.scanS(i)
	if i < len(x.src) && x.src[i] == '/' {
		i++
	}
	if i < len(x.src) && x.src[i] == '>' {
		i++
	}
	return i - at, nameLen
}

// scanMarkup matches MarkupSPE at the given position, returning its length.
func (x *xmlScanner) scanMarkup(at int) int {
	rest := x.str(at)
	if strings.HasPrefix(rest, "<!") {
		c := x.scanDecl(at + 2)
		return 2 + c
	}
	if strings.HasPrefix(rest, "<?") {
		return 2 + x.scanPI(at+2)
	}
	if strings.HasPrefix(rest, "</") {
		return 2 + x.scanEndTag(at+2)
	}
	if strings.HasPrefix(rest, "<") {
		total, _ := x.scanElemTag(at + 1)
		if total == 0 {
			return 1
		}
		return 1 + total
	}
	return 0
}

// iterXML yields tokens for the whole document.
func iterXML(body, filename string) []*Token {
	x := newXMLScanner(body, filename)
	var out []*Token
	for i := 0; i < len(x.src); {
		if x.src[i] == '<' {
			n := x.scanMarkup(i)
			if n <= 0 {
				n = 1
			}
			out = append(out, newToken(string(x.src[i:i+n]), i, body, filename))
			i += n
			continue
		}
		j := i
		for j < len(x.src) && x.src[j] != '<' {
			j++
		}
		if j == i {
			j++
		}
		out = append(out, newToken(string(x.src[i:j]), i, body, filename))
		i = j
	}
	return out
}

func iterText(body, filename string) []*Token {
	return []*Token{newToken(body, 0, body, filename)}
}
