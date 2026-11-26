// Copyright (c) 2018 Chris O'Hara <cohara87@gmail.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package jsvalue

import (
	"strconv"
	"unicode/utf16"
)

// JSError is the error JSON.parse raises, with the message the runtime
// produces for the input it rejected.
type JSError struct{ Message string }

// Error returns the parse error's message.
func (e *JSError) Error() string { return e.Message }

// jsonParser holds the state of one parse.
type jsonParser struct {
	src []uint16
	pos int
}

// ParseJSON parses one JSON value, keeping the properties of an object in the
// order they were written. It reports the errors the language's own parser
// reports, in the same words.
func ParseJSON(src []uint16) (Value, *JSError) {
	p := &jsonParser{src: src}
	p.skipWhitespace()
	v, err := p.parseValue()
	if err != nil {
		return Value{}, err
	}
	p.skipWhitespace()
	if p.pos < len(p.src) {
		return Value{}, p.positioned("Unexpected non-whitespace character after JSON")
	}
	return v, nil
}

// skipWhitespace steps over the whitespace the language's parser accepts.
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

// positioned builds an error with a position, the way the language's own
// parser words them.
func (p *jsonParser) positioned(msg string) *JSError {
	line, column := 1, p.pos+1
	for i := 0; i < p.pos && i < len(p.src); i++ {
		if p.src[i] == '\n' {
			line++
			column = p.pos - i
		}
	}
	suffix := " in JSON at position " + strconv.Itoa(p.pos)
	if msg == "Unexpected non-whitespace character after JSON" {
		suffix = " at position " + strconv.Itoa(p.pos)
	}
	return &JSError{Message: msg + suffix +
		" (line " + strconv.Itoa(line) + " column " + strconv.Itoa(column) + ")"}
}

// unexpectedToken builds the error for a character the parser cannot accept,
// and for input that ends where a value was expected.
func (p *jsonParser) unexpectedToken() *JSError {
	if p.pos >= len(p.src) {
		return &JSError{Message: "Unexpected end of JSON input"}
	}
	c := p.src[p.pos]
	if (c >= '0' && c <= '9') || c == '-' {
		return p.positioned("Unexpected number")
	}
	if c == '"' {
		return p.positioned("Unexpected string")
	}
	s := "Unexpected token '" + unitsToString([]uint16{c}) + "', "
	if len(p.src) > 20 {
		if p.pos >= 10 {
			s += "..."
		}
		s += "\"" + p.snippet() + "\""
		if p.pos+10 < len(p.src) {
			s += "..."
		}
	} else {
		s += "\"" + p.snippet() + "\""
	}
	return &JSError{Message: s + " is not valid JSON"}
}

// snippet renders the window of the input the token error shows.
func (p *jsonParser) snippet() string {
	if len(p.src) <= 20 {
		return unitsToString(p.src)
	}
	start := p.pos - 10
	if start < 0 {
		start = 0
	}
	end := p.pos + 10
	if end > len(p.src) {
		end = len(p.src)
	}
	return unitsToString(p.src[start:end])
}

// unitsToString renders code units the way the language renders them, which
// the error messages embed: a valid surrogate pair becomes its code point and
// a lone surrogate becomes the replacement character.
func unitsToString(us []uint16) string {
	return string(utf16.Decode(us))
}

// parseValue parses one JSON value at the current position.
func (p *jsonParser) parseValue() (Value, *JSError) {
	if p.pos >= len(p.src) {
		return Value{}, p.unexpectedToken()
	}
	switch c := p.src[p.pos]; {
	case c == '{':
		return p.parseObject()
	case c == '[':
		return p.parseArray()
	case c == '"':
		units, err := p.parseString()
		if err != nil {
			return Value{}, err
		}
		return StringValue(units), nil
	case c == '-':
		return p.parseNumber()
	case c >= '0' && c <= '9':
		return p.parseNumber()
	case c == 't' || c == 'f' || c == 'n':
		return p.parseKeyword()
	}
	return Value{}, p.unexpectedToken()
}

// parseKeyword parses true, false and null, which the language's parser
// reads character by character.
func (p *jsonParser) parseKeyword() (Value, *JSError) {
	var kw string
	var val Value
	switch p.src[p.pos] {
	case 't':
		kw, val = "true", True
	case 'f':
		kw, val = "false", False
	default:
		kw, val = "null", NullValue
	}
	for i := 0; i < len(kw); i++ {
		if p.pos >= len(p.src) {
			return Value{}, &JSError{Message: "Unexpected end of JSON input"}
		}
		if p.src[p.pos] != uint16(kw[i]) {
			return Value{}, p.unexpectedToken()
		}
		p.pos++
	}
	return val, nil
}

// parseObject parses an object literal.
func (p *jsonParser) parseObject() (Value, *JSError) {
	p.pos++ // '{'
	obj := NewObject()
	p.skipWhitespace()
	if p.pos >= len(p.src) {
		return Value{}, p.positioned("Expected property name or '}'")
	}
	if p.src[p.pos] == '}' {
		p.pos++
		return ObjectValue(obj), nil
	}
	if p.src[p.pos] != '"' {
		return Value{}, p.positioned("Expected property name or '}'")
	}
	for {
		keyUnits, err := p.parseString()
		if err != nil {
			return Value{}, err
		}
		p.skipWhitespace()
		if p.pos >= len(p.src) || p.src[p.pos] != ':' {
			return Value{}, p.positioned("Expected ':' after property name")
		}
		p.pos++
		p.skipWhitespace()
		val, err := p.parseValue()
		if err != nil {
			return Value{}, err
		}
		obj.Set(keyUnits, val)
		p.skipWhitespace()
		if p.pos >= len(p.src) {
			return Value{}, p.positioned("Expected ',' or '}' after property value")
		}
		switch p.src[p.pos] {
		case ',':
			p.pos++
			p.skipWhitespace()
			if p.pos >= len(p.src) || p.src[p.pos] != '"' {
				return Value{}, p.positioned("Expected double-quoted property name")
			}
		case '}':
			p.pos++
			return ObjectValue(obj), nil
		default:
			return Value{}, p.positioned("Expected ',' or '}' after property value")
		}
	}
}

// parseArray parses an array literal.
func (p *jsonParser) parseArray() (Value, *JSError) {
	p.pos++ // '['
	var items []Value
	p.skipWhitespace()
	if p.pos >= len(p.src) {
		return Value{}, p.unexpectedToken()
	}
	if p.src[p.pos] == ']' {
		p.pos++
		return ArrayValue(nil), nil
	}
	for {
		p.skipWhitespace()
		val, err := p.parseValue()
		if err != nil {
			return Value{}, err
		}
		items = append(items, val)
		p.skipWhitespace()
		if p.pos >= len(p.src) {
			return Value{}, p.positioned("Expected ',' or ']' after array element")
		}
		switch p.src[p.pos] {
		case ',':
			p.pos++
			p.skipWhitespace()
			if p.pos >= len(p.src) {
				return Value{}, p.unexpectedToken()
			}
		case ']':
			p.pos++
			return ArrayValue(items), nil
		default:
			return Value{}, p.positioned("Expected ',' or ']' after array element")
		}
	}
}

// parseString parses a string literal, returning its code units.
func (p *jsonParser) parseString() ([]uint16, *JSError) {
	p.pos++ // '"'
	var out []uint16
	for {
		if p.pos >= len(p.src) {
			return nil, p.positioned("Unterminated string")
		}
		c := p.src[p.pos]
		switch {
		case c == '"':
			p.pos++
			return out, nil
		case c == '\\':
			p.pos++
			if p.pos >= len(p.src) {
				return nil, &JSError{Message: "Unexpected end of JSON input"}
			}
			e := p.src[p.pos]
			switch e {
			case '"', '\\', '/':
				out = append(out, e)
				p.pos++
			case 'b':
				out = append(out, '\b')
				p.pos++
			case 'f':
				out = append(out, '\f')
				p.pos++
			case 'n':
				out = append(out, '\n')
				p.pos++
			case 'r':
				out = append(out, '\r')
				p.pos++
			case 't':
				out = append(out, '\t')
				p.pos++
			case 'u':
				p.pos++
				cp, ok := p.parseUnicodeEscape()
				if !ok {
					return nil, p.positioned("Bad Unicode escape")
				}
				if cp >= 0x10000 {
					out = append(out, uint16(0xD800+((cp-0x10000)>>10)), uint16(0xDC00+((cp-0x10000)&0x3FF)))
				} else {
					out = append(out, uint16(cp))
				}
			default:
				return nil, p.positioned("Bad escaped character")
			}
		case c < 0x20:
			return nil, p.positioned("Bad control character in string literal")
		default:
			out = append(out, c)
			p.pos++
		}
	}
}

// parseUnicodeEscape reads the four hex digits of a \u escape.
func (p *jsonParser) parseUnicodeEscape() (int, bool) {
	cp := 0
	for i := 0; i < 4; i++ {
		if p.pos >= len(p.src) {
			return 0, false
		}
		c := p.src[p.pos]
		var d int
		switch {
		case c >= '0' && c <= '9':
			d = int(c - '0')
		case c >= 'a' && c <= 'f':
			d = int(c-'a') + 10
		case c >= 'A' && c <= 'F':
			d = int(c-'A') + 10
		default:
			return 0, false
		}
		cp = cp*16 + d
		p.pos++
	}
	return cp, true
}

// parseNumber parses a number literal.
func (p *jsonParser) parseNumber() (Value, *JSError) {
	start := p.pos
	if p.src[p.pos] == '-' {
		p.pos++
		if p.pos >= len(p.src) || p.src[p.pos] < '0' || p.src[p.pos] > '9' {
			return Value{}, p.positioned("No number after minus sign")
		}
	}
	if p.src[p.pos] == '0' {
		p.pos++
		if p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			return Value{}, p.positioned("Unexpected number")
		}
	} else {
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	}
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		p.pos++
		if p.pos >= len(p.src) || p.src[p.pos] < '0' || p.src[p.pos] > '9' {
			return Value{}, p.positioned("Unterminated fractional number")
		}
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	}
	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
			p.pos++
		}
		if p.pos >= len(p.src) || p.src[p.pos] < '0' || p.src[p.pos] > '9' {
			return Value{}, p.positioned("Exponent part is missing a number")
		}
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	}
	f, err := strconv.ParseFloat(string(utf16.Decode(p.src[start:p.pos])), 64)
	if err != nil {
		// A number the machine cannot hold is the language's own infinity.
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return NumberValue(f), nil
		}
		return Value{}, p.unexpectedToken()
	}
	return NumberValue(f), nil
}
