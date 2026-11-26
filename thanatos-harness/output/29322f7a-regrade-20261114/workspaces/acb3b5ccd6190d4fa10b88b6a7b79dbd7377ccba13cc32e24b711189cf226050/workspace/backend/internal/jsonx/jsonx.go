// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package jsonx implements the subset of JSON parsing and serialisation the
// server needs, reproducing serde_json's acceptance rules and its output
// format byte for byte.
package jsonx

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Value is a decoded JSON value. Objects preserve their key order and reject
// duplicate keys the way serde does for structs.
type Value struct {
	Kind ValueKind
	// Str holds the string for KindString.
	Str string
	// Num holds the raw number text for KindNumber.
	Num string
	// Int holds the number when it fits an int64.
	Int   int64
	IsInt bool
	Obj   []ObjMember
	Arr   []Value
	Bool  bool
}

// ValueKind enumerates the JSON types.
type ValueKind int

const (
	// KindNull is the JSON null literal.
	KindNull ValueKind = iota
	// KindBool is the JSON true/false literal.
	KindBool
	// KindNumber is a JSON number.
	KindNumber
	// KindString is a JSON string.
	KindString
	// KindObject is a JSON object.
	KindObject
	// KindArray is a JSON array.
	KindArray
)

// ObjMember is one key/value pair of an object.
type ObjMember struct {
	Key string
	Val Value
}

// Get returns the value for key, or nil when it is absent.
func (v *Value) Get(key string) *Value {
	if v.Kind != KindObject {
		return nil
	}
	for i := range v.Obj {
		if v.Obj[i].Key == key {
			return &v.Obj[i].Val
		}
	}
	return nil
}

type parser struct {
	s   string
	pos int
}

// Parse decodes a complete JSON document. Trailing content, duplicate object
// keys, invalid numbers and unpaired surrogate escapes are rejected, matching
// serde_json's behaviour for the types the API requests use.
func Parse(s string) (Value, error) {
	p := &parser{s: s}
	p.skipWhitespace()
	v, err := p.parseValue()
	if err != nil {
		return Value{}, err
	}
	p.skipWhitespace()
	if p.pos != len(p.s) {
		return Value{}, fmt.Errorf("trailing characters")
	}
	return v, nil
}

func (p *parser) skipWhitespace() {
	for p.pos < len(p.s) {
		switch p.s[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

func (p *parser) parseValue() (Value, error) {
	if p.pos >= len(p.s) {
		return Value{}, fmt.Errorf("EOF while parsing a value")
	}
	switch c := p.s[p.pos]; {
	case c == '{':
		return p.parseObject()
	case c == '[':
		return p.parseArray()
	case c == '"':
		s, err := p.parseString()
		if err != nil {
			return Value{}, err
		}
		return Value{Kind: KindString, Str: s}, nil
	case c == 't':
		if err := p.expect("true"); err != nil {
			return Value{}, err
		}
		return Value{Kind: KindBool, Bool: true}, nil
	case c == 'f':
		if err := p.expect("false"); err != nil {
			return Value{}, err
		}
		return Value{Kind: KindBool, Bool: false}, nil
	case c == 'n':
		if err := p.expect("null"); err != nil {
			return Value{}, err
		}
		return Value{Kind: KindNull}, nil
	case c == '-' || (c >= '0' && c <= '9'):
		return p.parseNumber()
	default:
		return Value{}, fmt.Errorf("expected value")
	}
}

func (p *parser) expect(word string) error {
	if strings.HasPrefix(p.s[p.pos:], word) {
		p.pos += len(word)
		return nil
	}
	return fmt.Errorf("expected ident")
}

func (p *parser) parseObject() (Value, error) {
	p.pos++ // consume '{'
	out := Value{Kind: KindObject}
	seen := map[string]bool{}
	p.skipWhitespace()
	if p.pos < len(p.s) && p.s[p.pos] == '}' {
		p.pos++
		return out, nil
	}
	for {
		p.skipWhitespace()
		if p.pos >= len(p.s) || p.s[p.pos] != '"' {
			return Value{}, fmt.Errorf("key must be a string")
		}
		key, err := p.parseString()
		if err != nil {
			return Value{}, err
		}
		if seen[key] {
			// serde rejects duplicate fields while deserialising a struct.
			return Value{}, fmt.Errorf("duplicate field `%s`", key)
		}
		seen[key] = true
		p.skipWhitespace()
		if p.pos >= len(p.s) || p.s[p.pos] != ':' {
			return Value{}, fmt.Errorf("expected `:`")
		}
		p.pos++
		p.skipWhitespace()
		val, err := p.parseValue()
		if err != nil {
			return Value{}, err
		}
		out.Obj = append(out.Obj, ObjMember{Key: key, Val: val})
		p.skipWhitespace()
		if p.pos >= len(p.s) {
			return Value{}, fmt.Errorf("EOF while parsing an object")
		}
		switch p.s[p.pos] {
		case ',':
			p.pos++
		case '}':
			p.pos++
			return out, nil
		default:
			return Value{}, fmt.Errorf("expected `,` or `}`")
		}
	}
}

func (p *parser) parseArray() (Value, error) {
	p.pos++ // consume '['
	out := Value{Kind: KindArray}
	p.skipWhitespace()
	if p.pos < len(p.s) && p.s[p.pos] == ']' {
		p.pos++
		return out, nil
	}
	for {
		p.skipWhitespace()
		val, err := p.parseValue()
		if err != nil {
			return Value{}, err
		}
		out.Arr = append(out.Arr, val)
		p.skipWhitespace()
		if p.pos >= len(p.s) {
			return Value{}, fmt.Errorf("EOF while parsing a list")
		}
		switch p.s[p.pos] {
		case ',':
			p.pos++
		case ']':
			p.pos++
			return out, nil
		default:
			return Value{}, fmt.Errorf("expected `,` or `]`")
		}
	}
}

func (p *parser) parseString() (string, error) {
	p.pos++ // consume '"'
	var sb strings.Builder
	for {
		if p.pos >= len(p.s) {
			return "", fmt.Errorf("EOF while parsing a string")
		}
		c := p.s[p.pos]
		switch {
		case c == '"':
			p.pos++
			return sb.String(), nil
		case c == '\\':
			p.pos++
			if p.pos >= len(p.s) {
				return "", fmt.Errorf("EOF while parsing a string")
			}
			switch e := p.s[p.pos]; e {
			case '"', '\\', '/':
				sb.WriteByte(e)
				p.pos++
			case 'b':
				sb.WriteByte('\b')
				p.pos++
			case 'f':
				sb.WriteByte('\f')
				p.pos++
			case 'n':
				sb.WriteByte('\n')
				p.pos++
			case 'r':
				sb.WriteByte('\r')
				p.pos++
			case 't':
				sb.WriteByte('\t')
				p.pos++
			case 'u':
				p.pos++
				r, err := p.parseUnicodeEscape()
				if err != nil {
					return "", err
				}
				sb.WriteRune(r)
			default:
				return "", fmt.Errorf("invalid escape")
			}
		case c < 0x20:
			// Raw control characters are rejected by serde_json.
			return "", fmt.Errorf("control character in string")
		case c < utf8.RuneSelf:
			sb.WriteByte(c)
			p.pos++
		default:
			r, size := utf8.DecodeRuneInString(p.s[p.pos:])
			if r == utf8.RuneError && size == 1 {
				return "", fmt.Errorf("invalid utf-8 sequence")
			}
			sb.WriteRune(r)
			p.pos += size
		}
	}
}

// parseUnicodeEscape reads a \uXXXX escape, joining surrogate pairs the way
// serde_json does and rejecting unpaired surrogates.
func (p *parser) parseUnicodeEscape() (rune, error) {
	read := func() (rune, error) {
		if p.pos+4 > len(p.s) {
			return 0, fmt.Errorf("EOF while parsing a string")
		}
		v, err := strconv.ParseUint(p.s[p.pos:p.pos+4], 16, 32)
		if err != nil {
			return 0, fmt.Errorf("invalid escape")
		}
		p.pos += 4
		return rune(v), nil
	}
	r, err := read()
	if err != nil {
		return 0, err
	}
	if utf16.IsSurrogate(r) {
		if r < 0xDC00 {
			if p.pos+2 <= len(p.s) && p.s[p.pos] == '\\' && p.s[p.pos+1] == 'u' {
				p.pos += 2
				r2, err := read()
				if err != nil {
					return 0, err
				}
				if combined := utf16.DecodeRune(r, r2); combined != 0xFFFD {
					return combined, nil
				}
			}
			return 0, fmt.Errorf("unexpected end of hex escape")
		}
		return 0, fmt.Errorf("lone leading surrogate in hex escape")
	}
	return r, nil
}

func (p *parser) parseNumber() (Value, error) {
	start := p.pos
	if p.pos < len(p.s) && p.s[p.pos] == '-' {
		p.pos++
	}
	if p.pos >= len(p.s) {
		return Value{}, fmt.Errorf("invalid number")
	}
	switch {
	case p.s[p.pos] == '0':
		p.pos++
	case p.s[p.pos] >= '1' && p.s[p.pos] <= '9':
		for p.pos < len(p.s) && p.s[p.pos] >= '0' && p.s[p.pos] <= '9' {
			p.pos++
		}
	default:
		return Value{}, fmt.Errorf("invalid number")
	}
	if p.pos < len(p.s) && p.s[p.pos] == '.' {
		p.pos++
		if p.pos >= len(p.s) || p.s[p.pos] < '0' || p.s[p.pos] > '9' {
			return Value{}, fmt.Errorf("invalid number")
		}
		for p.pos < len(p.s) && p.s[p.pos] >= '0' && p.s[p.pos] <= '9' {
			p.pos++
		}
	}
	if p.pos < len(p.s) && (p.s[p.pos] == 'e' || p.s[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.s) && (p.s[p.pos] == '+' || p.s[p.pos] == '-') {
			p.pos++
		}
		if p.pos >= len(p.s) || p.s[p.pos] < '0' || p.s[p.pos] > '9' {
			return Value{}, fmt.Errorf("invalid number")
		}
		for p.pos < len(p.s) && p.s[p.pos] >= '0' && p.s[p.pos] <= '9' {
			p.pos++
		}
	}
	text := p.s[start:p.pos]
	out := Value{Kind: KindNumber, Num: text}
	if i, err := strconv.ParseInt(text, 10, 64); err == nil {
		out.Int, out.IsInt = i, true
	}
	return out, nil
}

// Quote escapes a string the way serde_json serialises it: only the mandatory
// escapes are used and non-ASCII characters pass through as UTF-8.
func Quote(s string) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			sb.WriteString(`\"`)
		case '\\':
			sb.WriteString(`\\`)
		case '\b':
			sb.WriteString(`\b`)
		case '\f':
			sb.WriteString(`\f`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case '\t':
			sb.WriteString(`\t`)
		default:
			if r < 0x20 {
				sb.WriteString(fmt.Sprintf(`\u%04x`, r))
				continue
			}
			sb.WriteRune(r)
		}
	}
	sb.WriteByte('"')
	return sb.String()
}
