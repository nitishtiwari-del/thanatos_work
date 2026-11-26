package jsval

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// ParseError is a JSON syntax error worded the way V8's JSON.parse words it, because the
// original servers pass those messages straight through to the caller.
type ParseError struct {
	Message string
}

func (e *ParseError) Error() string { return e.Message }

// Parse reads a JSON document, keeping object key order.
func Parse(src string) (Value, error) {
	p := &parser{src: []rune(src)}
	p.skipSpace()
	v, err := p.parseValue()
	if err != nil {
		return Undef(), err
	}
	p.skipSpace()
	if p.pos < len(p.src) {
		// This message is the one V8 words without the "in JSON" part.
		return Undef(), p.errorWithoutSuffix("Unexpected non-whitespace character after JSON", p.pos)
	}
	return v, nil
}

type parser struct {
	src []rune
	pos int
}

func (p *parser) skipSpace() {
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

func (p *parser) eof() bool { return p.pos >= len(p.src) }

func (p *parser) peek() rune { return p.src[p.pos] }

// errorAt formats "<what> in JSON at position N (line L column C)".
func (p *parser) errorAt(what string, pos int) error {
	return p.errorWithoutSuffix(what+" in JSON", pos)
}

// errorWithoutSuffix formats "<what> at position N (line L column C)".
func (p *parser) errorWithoutSuffix(what string, pos int) error {
	line := 1
	col := pos + 1
	for i := 0; i < pos && i < len(p.src); i++ {
		if p.src[i] == '\n' {
			line++
			col = pos - i
		}
	}
	return &ParseError{Message: fmt.Sprintf("%s at position %d (line %d column %d)", what, utf16Len(p.src[:pos]), line, col)}
}

func (p *parser) unexpectedEOS() error {
	return &ParseError{Message: "Unexpected end of JSON input"}
}

// unexpectedToken formats "Unexpected token 'x', <snippet> is not valid JSON" with the
// context window V8 uses: the whole source when it is short, else ten characters either side.
func (p *parser) unexpectedToken(pos int) error {
	const context = 10
	const wholeSourceUpTo = 20
	var snippet string
	if len(p.src) <= wholeSourceUpTo {
		snippet = `"` + string(p.src) + `"`
	} else {
		start := pos - context
		if start < 0 {
			start = 0
		}
		end := pos + context
		if end > len(p.src) {
			end = len(p.src)
		}
		snippet = `"` + string(p.src[start:end]) + `"`
		if start > 0 {
			snippet = "..." + snippet
		}
		if end < len(p.src) {
			snippet += "..."
		}
	}
	return &ParseError{Message: fmt.Sprintf("Unexpected token '%c', %s is not valid JSON", p.src[pos], snippet)}
}

func utf16Len(rs []rune) int {
	n := 0
	for _, r := range rs {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func (p *parser) parseValue() (Value, error) {
	if p.eof() {
		return Undef(), p.unexpectedEOS()
	}
	switch c := p.peek(); {
	case c == '{':
		return p.parseObject()
	case c == '[':
		return p.parseArray()
	case c == '"':
		s, err := p.parseString()
		if err != nil {
			return Undef(), err
		}
		return S(s), nil
	case c == '-' || (c >= '0' && c <= '9'):
		return p.parseNumber()
	case c == 't':
		return p.parseLiteral("true", B(true))
	case c == 'f':
		return p.parseLiteral("false", B(false))
	case c == 'n':
		return p.parseLiteral("null", NullValue())
	default:
		return Undef(), p.unexpectedToken(p.pos)
	}
}

func (p *parser) parseLiteral(word string, v Value) (Value, error) {
	for i, want := range word {
		if p.pos+i >= len(p.src) {
			return Undef(), p.unexpectedEOS()
		}
		if p.src[p.pos+i] != want {
			return Undef(), p.unexpectedToken(p.pos + i)
		}
	}
	p.pos += len(word)
	return v, nil
}

func (p *parser) parseObject() (Value, error) {
	p.pos++ // {
	o := NewObj()
	p.skipSpace()
	if p.eof() {
		return Undef(), p.errorAt("Expected property name or '}'", p.pos)
	}
	if p.peek() == '}' {
		p.pos++
		return o.Value(), nil
	}
	if p.peek() != '"' {
		return Undef(), p.errorAt("Expected property name or '}'", p.pos)
	}
	for {
		p.skipSpace()
		if p.eof() || p.peek() != '"' {
			return Undef(), p.errorAt("Expected double-quoted property name", p.pos)
		}
		key, err := p.parseString()
		if err != nil {
			return Undef(), err
		}
		p.skipSpace()
		if p.eof() || p.peek() != ':' {
			return Undef(), p.errorAt("Expected ':' after property name", p.pos)
		}
		p.pos++
		p.skipSpace()
		v, err := p.parseValue()
		if err != nil {
			return Undef(), err
		}
		o.Set(key, v)
		p.skipSpace()
		if p.eof() {
			return Undef(), p.errorAt("Expected ',' or '}' after property value", p.pos)
		}
		switch p.peek() {
		case ',':
			p.pos++
		case '}':
			p.pos++
			return o.Value(), nil
		default:
			return Undef(), p.errorAt("Expected ',' or '}' after property value", p.pos)
		}
	}
}

func (p *parser) parseArray() (Value, error) {
	p.pos++ // [
	items := []Value{}
	p.skipSpace()
	if p.eof() {
		return Undef(), p.errorAt("Expected ',' or ']' after array element", p.pos)
	}
	if p.peek() == ']' {
		p.pos++
		return A(items...), nil
	}
	for {
		p.skipSpace()
		v, err := p.parseValue()
		if err != nil {
			return Undef(), err
		}
		items = append(items, v)
		p.skipSpace()
		if p.eof() {
			return Undef(), p.errorAt("Expected ',' or ']' after array element", p.pos)
		}
		switch p.peek() {
		case ',':
			p.pos++
		case ']':
			p.pos++
			return A(items...), nil
		default:
			return Undef(), p.errorAt("Expected ',' or ']' after array element", p.pos)
		}
	}
}

func (p *parser) parseString() (string, error) {
	p.pos++ // opening quote
	var sb strings.Builder
	for {
		if p.eof() {
			return "", p.errorAt("Unterminated string", p.pos)
		}
		c := p.src[p.pos]
		switch {
		case c == '"':
			p.pos++
			return sb.String(), nil
		case c == '\\':
			p.pos++
			if p.eof() {
				return "", p.errorAt("Unterminated string", p.pos)
			}
			esc := p.src[p.pos]
			switch esc {
			case '"', '\\', '/':
				sb.WriteRune(esc)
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
				r, err := p.parseHex4()
				if err != nil {
					return "", err
				}
				if utf16.IsSurrogate(r) && p.pos+1 < len(p.src) && p.src[p.pos] == '\\' && p.src[p.pos+1] == 'u' {
					save := p.pos
					p.pos += 2
					r2, err := p.parseHex4()
					if err != nil {
						return "", err
					}
					if combined := utf16.DecodeRune(r, r2); combined != utf8.RuneError {
						sb.WriteRune(combined)
						continue
					}
					p.pos = save
				}
				if utf16.IsSurrogate(r) {
					sb.WriteRune(utf8.RuneError)
				} else {
					sb.WriteRune(r)
				}
			default:
				return "", p.errorAt("Bad escaped character", p.pos)
			}
		case c < 0x20:
			return "", p.errorAt("Bad control character in string literal", p.pos)
		default:
			sb.WriteRune(c)
			p.pos++
		}
	}
}

func (p *parser) parseHex4() (rune, error) {
	p.pos++ // u
	if p.pos+4 > len(p.src) {
		p.pos = len(p.src)
		return 0, p.errorAt("Bad Unicode escape", p.pos)
	}
	n, err := strconv.ParseUint(string(p.src[p.pos:p.pos+4]), 16, 32)
	if err != nil {
		return 0, p.errorAt("Bad Unicode escape", p.pos)
	}
	p.pos += 4
	return rune(n), nil
}

func (p *parser) parseNumber() (Value, error) {
	start := p.pos
	if p.peek() == '-' {
		p.pos++
		if p.eof() {
			return Undef(), p.errorAt("No number after minus sign", p.pos)
		}
		if c := p.peek(); c < '0' || c > '9' {
			return Undef(), p.errorAt("No number after minus sign", p.pos)
		}
	}
	if p.peek() == '0' {
		p.pos++
		if !p.eof() {
			if c := p.peek(); c >= '0' && c <= '9' {
				return Undef(), p.errorAt("Unexpected number", p.pos)
			}
		}
	} else {
		for !p.eof() {
			if c := p.peek(); c >= '0' && c <= '9' {
				p.pos++
				continue
			}
			break
		}
	}
	if !p.eof() && p.peek() == '.' {
		p.pos++
		digits := 0
		for !p.eof() {
			if c := p.peek(); c >= '0' && c <= '9' {
				p.pos++
				digits++
				continue
			}
			break
		}
		if digits == 0 {
			return Undef(), p.errorAt("Unterminated fractional number", p.pos)
		}
	}
	if !p.eof() && (p.peek() == 'e' || p.peek() == 'E') {
		p.pos++
		if !p.eof() && (p.peek() == '+' || p.peek() == '-') {
			p.pos++
		}
		digits := 0
		for !p.eof() {
			if c := p.peek(); c >= '0' && c <= '9' {
				p.pos++
				digits++
				continue
			}
			break
		}
		if digits == 0 {
			return Undef(), p.errorAt("Exponent part is missing a number", p.pos)
		}
	}
	text := string(p.src[start:p.pos])
	f, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return Undef(), p.errorAt("Unexpected number", start)
	}
	return N(f), nil
}
