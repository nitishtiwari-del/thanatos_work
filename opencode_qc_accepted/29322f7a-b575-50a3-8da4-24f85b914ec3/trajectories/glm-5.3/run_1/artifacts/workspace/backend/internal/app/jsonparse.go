// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// jsonKind describes the type of one decoded JSON value.
type jsonKind int

const (
	jsonNull jsonKind = iota
	jsonBool
	jsonNumber
	jsonString
	jsonArray
	jsonObject
)

// jsonToken is a decoded JSON value from a request body.
type jsonToken struct {
	kind jsonKind
	str  string
	num  int64
	// isFloat reports whether the number was written with a fraction or
	// exponent, or did not fit an integer.
	isFloat bool
	b       bool
	arr     []jsonToken
	// fields keeps object members in document order.
	fields []jsonField
}

// field returns the last member with the given name.
func (t *jsonToken) field(name string) (jsonToken, bool) {
	var found jsonToken
	ok := false
	for _, f := range t.fields {
		if f.name == name {
			found, ok = f.value, true
		}
	}
	return found, ok
}

// jsonField is one object member.
type jsonField struct {
	name  string
	value jsonToken
}

// jsonError is a parse failure; only its presence matters, since the
// reference answers every parse error the same way.
type jsonError struct {
	msg string
}

func (e *jsonError) Error() string { return e.msg }

func errJSON(msg string) error { return &jsonError{msg: msg} }

// maxJSONDepth is serde_json's recursion limit.
const maxJSONDepth = 128

// parseJSONBody parses a JSON document the way serde_json does.
func parseJSONBody(input string) (*jsonToken, error) {
	p := &jsonParser{src: input}
	p.skipWhitespace()
	value, err := p.parseValue(0)
	if err != nil {
		return nil, err
	}
	p.skipWhitespace()
	if p.pos < len(p.src) {
		return nil, errJSON("trailing characters")
	}
	return &value, nil
}

type jsonParser struct {
	src string
	pos int
}

func (p *jsonParser) skipWhitespace() {
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

func (p *jsonParser) parseValue(depth int) (jsonToken, error) {
	if depth > maxJSONDepth {
		return jsonToken{}, errJSON("recursion limit exceeded")
	}
	if p.pos >= len(p.src) {
		return jsonToken{}, errJSON("EOF while parsing a value")
	}
	switch c := p.src[p.pos]; {
	case c == '{':
		return p.parseObject(depth)
	case c == '[':
		return p.parseArray(depth)
	case c == '"':
		s, err := p.parseString()
		if err != nil {
			return jsonToken{}, err
		}
		return jsonToken{kind: jsonString, str: s}, nil
	case c == 't':
		if strings.HasPrefix(p.src[p.pos:], "true") {
			p.pos += 4
			return jsonToken{kind: jsonBool, b: true}, nil
		}
		return jsonToken{}, errJSON("expected ident")
	case c == 'f':
		if strings.HasPrefix(p.src[p.pos:], "false") {
			p.pos += 5
			return jsonToken{kind: jsonBool, b: false}, nil
		}
		return jsonToken{}, errJSON("expected ident")
	case c == 'n':
		if strings.HasPrefix(p.src[p.pos:], "null") {
			p.pos += 4
			return jsonToken{kind: jsonNull}, nil
		}
		return jsonToken{}, errJSON("expected ident")
	case c == '-' || (c >= '0' && c <= '9'):
		return p.parseNumber()
	default:
		return jsonToken{}, errJSON("expected value")
	}
}

func (p *jsonParser) parseObject(depth int) (jsonToken, error) {
	p.pos++ // consume '{'
	tok := jsonToken{kind: jsonObject}
	p.skipWhitespace()
	if p.pos < len(p.src) && p.src[p.pos] == '}' {
		p.pos++
		return tok, nil
	}
	for {
		p.skipWhitespace()
		if p.pos >= len(p.src) || p.src[p.pos] != '"' {
			return jsonToken{}, errJSON("key must be a string")
		}
		name, err := p.parseString()
		if err != nil {
			return jsonToken{}, err
		}
		p.skipWhitespace()
		if p.pos >= len(p.src) || p.src[p.pos] != ':' {
			return jsonToken{}, errJSON("expected `:`")
		}
		p.pos++
		p.skipWhitespace()
		value, err := p.parseValue(depth + 1)
		if err != nil {
			return jsonToken{}, err
		}
		tok.fields = append(tok.fields, jsonField{name: name, value: value})
		p.skipWhitespace()
		if p.pos >= len(p.src) {
			return jsonToken{}, errJSON("EOF while parsing an object")
		}
		switch p.src[p.pos] {
		case ',':
			p.pos++
		case '}':
			p.pos++
			return tok, nil
		default:
			return jsonToken{}, errJSON("expected `,` or `}`")
		}
	}
}

func (p *jsonParser) parseArray(depth int) (jsonToken, error) {
	p.pos++ // consume '['
	tok := jsonToken{kind: jsonArray}
	p.skipWhitespace()
	if p.pos < len(p.src) && p.src[p.pos] == ']' {
		p.pos++
		return tok, nil
	}
	for {
		p.skipWhitespace()
		value, err := p.parseValue(depth + 1)
		if err != nil {
			return jsonToken{}, err
		}
		tok.arr = append(tok.arr, value)
		p.skipWhitespace()
		if p.pos >= len(p.src) {
			return jsonToken{}, errJSON("EOF while parsing a list")
		}
		switch p.src[p.pos] {
		case ',':
			p.pos++
		case ']':
			p.pos++
			return tok, nil
		default:
			return jsonToken{}, errJSON("expected `,` or `]`")
		}
	}
}

// parseString reads a quoted string. Lone surrogates and invalid UTF-8
// become U+FFFD, the way serde_json's lossy handling does.
func (p *jsonParser) parseString() (string, error) {
	p.pos++ // consume '"'
	var b strings.Builder
	for {
		if p.pos >= len(p.src) {
			return "", errJSON("EOF while parsing a string")
		}
		c := p.src[p.pos]
		switch {
		case c == '"':
			p.pos++
			return b.String(), nil
		case c == '\\':
			if err := p.parseEscape(&b); err != nil {
				return "", err
			}
		case c < 0x20:
			return "", errJSON("control character while parsing a string")
		default:
			b.WriteByte(c)
			p.pos++
		}
	}
}

// parseEscape reads one escape sequence, leaving p.pos after it.
func (p *jsonParser) parseEscape(b *strings.Builder) error {
	p.pos++ // consume '\'
	if p.pos >= len(p.src) {
		return errJSON("EOF while parsing a string")
	}
	switch c := p.src[p.pos]; c {
	case '"':
		b.WriteByte('"')
	case '\\':
		b.WriteByte('\\')
	case '/':
		b.WriteByte('/')
	case 'b':
		b.WriteByte('\b')
	case 'f':
		b.WriteByte('\f')
	case 'n':
		b.WriteByte('\n')
	case 'r':
		b.WriteByte('\r')
	case 't':
		b.WriteByte('\t')
	case 'u':
		p.pos++
		r, err := p.parseUnicodeEscape()
		if err != nil {
			return err
		}
		if r >= 0xD800 && r <= 0xDBFF {
			// High surrogate: look for a low surrogate.
			if strings.HasPrefix(p.src[p.pos:], "\\u") {
				saved := p.pos
				p.pos += 2
				lo, err := p.parseUnicodeEscape()
				if err == nil && lo >= 0xDC00 && lo <= 0xDFFF {
					b.WriteRune(((r-0xD800)<<10 | (lo - 0xDC00)) + 0x10000)
					return nil
				}
				p.pos = saved
			}
			b.WriteRune(utf8.RuneError)
			return nil
		}
		if r >= 0xDC00 && r <= 0xDFFF {
			// A lone low surrogate becomes U+FFFD.
			b.WriteRune(utf8.RuneError)
			return nil
		}
		b.WriteRune(r)
		return nil
	default:
		return errJSON("invalid escape")
	}
	p.pos++
	return nil
}

// parseUnicodeEscape reads four hex digits, leaving p.pos after them.
func (p *jsonParser) parseUnicodeEscape() (rune, error) {
	if p.pos+4 > len(p.src) {
		return 0, errJSON("invalid unicode code point")
	}
	v := 0
	for i := 0; i < 4; i++ {
		c := p.src[p.pos+i]
		switch {
		case c >= '0' && c <= '9':
			v = v*16 + int(c-'0')
		case c >= 'a' && c <= 'f':
			v = v*16 + int(c-'a') + 10
		case c >= 'A' && c <= 'F':
			v = v*16 + int(c-'A') + 10
		default:
			return 0, errJSON("invalid escape")
		}
	}
	p.pos += 4
	return rune(v), nil
}

// parseNumber reads a number. Integers that fit an i64 keep their value;
// everything else is a float.
func (p *jsonParser) parseNumber() (jsonToken, error) {
	start := p.pos
	if p.pos < len(p.src) && p.src[p.pos] == '-' {
		p.pos++
	}
	if p.pos >= len(p.src) || p.src[p.pos] < '0' || p.src[p.pos] > '9' {
		return jsonToken{}, errJSON("invalid number")
	}
	if p.src[p.pos] == '0' {
		p.pos++
	} else {
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	}
	isFloat := false
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		isFloat = true
		p.pos++
		if p.pos >= len(p.src) || p.src[p.pos] < '0' || p.src[p.pos] > '9' {
			return jsonToken{}, errJSON("invalid number")
		}
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	}
	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		isFloat = true
		p.pos++
		if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
			p.pos++
		}
		if p.pos >= len(p.src) || p.src[p.pos] < '0' || p.src[p.pos] > '9' {
			return jsonToken{}, errJSON("invalid number")
		}
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	}
	text := p.src[start:p.pos]
	if isFloat {
		return jsonToken{kind: jsonNumber, isFloat: true, str: text}, nil
	}
	v, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return jsonToken{kind: jsonNumber, isFloat: true, str: text}, nil
	}
	return jsonToken{kind: jsonNumber, num: v}, nil
}
