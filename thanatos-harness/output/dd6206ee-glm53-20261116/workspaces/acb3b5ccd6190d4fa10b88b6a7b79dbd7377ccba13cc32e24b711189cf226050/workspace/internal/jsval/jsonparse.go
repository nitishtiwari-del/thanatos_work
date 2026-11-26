package jsval

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseError describes a JSON parse failure with V8's exact message.
type ParseError struct{ msg string }

// Error returns the message V8's JSON.parse would report.
func (e *ParseError) Error() string { return e.msg }

// errNotJSON is the message V8 reports for the two bare words it names.
func errNotJSON(word string) *ParseError {
	return &ParseError{msg: fmt.Sprintf("\"%s\" is not valid JSON", word)}
}

// Parse parses s as JSON and returns the value, matching V8's JSON.parse:
// object key order is preserved and error messages are reproduced exactly.
func Parse(s string) (Value, *ParseError) {
	if s == "NaN" {
		return nil, errNotJSON("NaN")
	}
	if s == "Infinity" {
		return nil, errNotJSON("Infinity")
	}
	p := &parser{u: UTF16Of(s)}
	v, end, err := p.parseValue(0)
	if err != nil {
		return nil, err
	}
	if i := p.skip(end); i < len(p.u) {
		return nil, p.after(i)
	}
	return v, nil
}

// ParseBytes decodes bytes as UTF-8 (with WHATWG replacement) and parses them.
func ParseBytes(b []byte) (Value, *ParseError) {
	if string(b) == "NaN" {
		return nil, errNotJSON("NaN")
	}
	if string(b) == "Infinity" {
		return nil, errNotJSON("Infinity")
	}
	p := &parser{u: DecodeUTF8(b)}
	v, end, err := p.parseValue(0)
	if err != nil {
		return nil, err
	}
	if i := p.skip(end); i < len(p.u) {
		return nil, p.after(i)
	}
	return v, nil
}

// after reports trailing characters after a complete JSON document.
func (p *parser) after(pos int) *ParseError {
	line, col := p.lineCol(pos)
	return &ParseError{msg: fmt.Sprintf("Unexpected non-whitespace character after JSON at position %d (line %d column %d)", pos, line, col)}
}

type parser struct {
	u []uint16
}

// errEOS is V8's "Unexpected end of JSON input" with no position.
var errEOS = &ParseError{msg: "Unexpected end of JSON input"}

func (p *parser) skip(i int) int {
	for i < len(p.u) {
		switch p.u[i] {
		case ' ', '\t', '\n', '\r':
			i++
		default:
			return i
		}
	}
	return i
}

// structural builds V8's "… in JSON at position N (line L column C)" message.
func (p *parser) structural(pos int, what string) *ParseError {
	line, col := p.lineCol(pos)
	return &ParseError{msg: fmt.Sprintf("%s in JSON at position %d (line %d column %d)", what, pos, line, col)}
}

func (p *parser) lineCol(pos int) (int, int) {
	line, last := 1, -1
	for i := 0; i < pos && i < len(p.u); i++ {
		if p.u[i] == '\n' {
			line++
			last = i
		}
	}
	return line, pos - last
}

// token builds V8's "Unexpected token 'C', \"<snippet>\" is not valid JSON".
func (p *parser) token(pos int) *ParseError {
	var snippet strings.Builder
	if len(p.u) <= 20 {
		snippet.WriteString(U16ToUTF8(p.u))
	} else {
		start, end := pos-10, pos+10
		if start < 0 {
			start = 0
		}
		if end > len(p.u) {
			end = len(p.u)
		}
		if start > 0 {
			snippet.WriteString("...")
		}
		snippet.WriteString(U16ToUTF8(p.u[start:end]))
		if end < len(p.u) {
			snippet.WriteString("...")
		}
	}
	c := "EOF"
	if pos < len(p.u) {
		c = U16ToUTF8([]uint16{p.u[pos]})
	}
	return &ParseError{msg: fmt.Sprintf("Unexpected token '%s', \"%s\" is not valid JSON", c, snippet.String())}
}

// parseValue parses a JSON value at i and returns it with the position after it.
func (p *parser) parseValue(i int) (Value, int, *ParseError) {
	i = p.skip(i)
	if i >= len(p.u) {
		return nil, 0, errEOS
	}
	switch c := p.u[i]; c {
	case '{':
		return p.parseObject(i)
	case '[':
		return p.parseArray(i)
	case '"':
		return p.parseString(i)
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return p.parseNumber(i)
	case 'n':
		if err := p.matchLiteral(i, "null"); err != nil {
			return nil, 0, err
		}
		return nil, i + 4, nil
	case 't':
		if err := p.matchLiteral(i, "true"); err != nil {
			return nil, 0, err
		}
		return true, i + 4, nil
	case 'f':
		if err := p.matchLiteral(i, "false"); err != nil {
			return nil, 0, err
		}
		return false, i + 5, nil
	default:
		return nil, 0, p.token(i)
	}
}

// matchLiteral matches a bare literal at i; a mismatch mid-literal is a token
// error at the mismatching character, and the end of input is an EOS error.
func (p *parser) matchLiteral(i int, lit string) *ParseError {
	for j := 0; j < len(lit); j++ {
		if i+j >= len(p.u) {
			return errEOS
		}
		if rune(p.u[i+j]) != rune(lit[j]) {
			return p.token(i + j)
		}
	}
	return nil
}

func (p *parser) parseNumber(i int) (Value, int, *ParseError) {
	start := i
	if p.u[i] == '-' {
		i++
		if i >= len(p.u) || !isDigit(p.u[i]) {
			return nil, 0, p.structural(p.clamp(i), "No number after minus sign")
		}
	}
	if p.u[i] == '0' {
		i++
		if i < len(p.u) && isDigit(p.u[i]) {
			return nil, 0, p.structural(i, "Unexpected number")
		}
	} else {
		for i < len(p.u) && isDigit(p.u[i]) {
			i++
		}
	}
	if i < len(p.u) && p.u[i] == '.' {
		i++
		if i >= len(p.u) || !isDigit(p.u[i]) {
			return nil, 0, p.structural(p.clamp(i), "Unterminated fractional number")
		}
		for i < len(p.u) && isDigit(p.u[i]) {
			i++
		}
	}
	if i < len(p.u) && (p.u[i] == 'e' || p.u[i] == 'E') {
		i++
		if i < len(p.u) && (p.u[i] == '+' || p.u[i] == '-') {
			i++
		}
		if i >= len(p.u) || !isDigit(p.u[i]) {
			return nil, 0, p.structural(p.clamp(i), "Exponent part is missing a number")
		}
		for i < len(p.u) && isDigit(p.u[i]) {
			i++
		}
	}
	f, err := strconv.ParseFloat(U16ToUTF8(p.u[start:i]), 64)
	if err != nil {
		// Only possible on literals too large for float64; ParseFloat returns
		// the infinity the JavaScript runtime would produce on a range error.
		if ne, ok := err.(*strconv.NumError); !ok || ne.Err != strconv.ErrRange {
			return nil, 0, p.structural(i, "Unexpected number")
		}
	}
	return f, i, nil
}

// clamp returns i bounded to the input length, for errors at end of input.
func (p *parser) clamp(i int) int {
	if i > len(p.u) {
		return len(p.u)
	}
	return i
}

func (p *parser) parseString(i int) (Value, int, *ParseError) {
	// i points at the opening quote.
	i++
	var sb []uint16
	for {
		if i >= len(p.u) {
			return nil, 0, p.structural(len(p.u), "Unterminated string")
		}
		c := p.u[i]
		switch {
		case c == '"':
			return U16ToUTF8(sb), i + 1, nil
		case c == '\\':
			i++
			if i >= len(p.u) {
				return nil, 0, errEOS
			}
			switch e := p.u[i]; e {
			case '"', '\\', '/':
				sb = append(sb, e)
				i++
			case 'b':
				sb = append(sb, '\b')
				i++
			case 'f':
				sb = append(sb, '\f')
				i++
			case 'n':
				sb = append(sb, '\n')
				i++
			case 'r':
				sb = append(sb, '\r')
				i++
			case 't':
				sb = append(sb, '\t')
				i++
			case 'u':
				i++
				var r rune
				for k := 0; k < 4; k++ {
					if i >= len(p.u) || !isHex(p.u[i]) {
						return nil, 0, p.structural(p.clamp(i), "Bad Unicode escape")
					}
					r = r*16 + hexVal(p.u[i])
					i++
				}
				sb = append(sb, uint16(r))
			default:
				return nil, 0, p.structural(i, "Bad escaped character")
			}
		case c < 0x20:
			return nil, 0, p.structural(i, "Bad control character in string literal")
		default:
			sb = append(sb, c)
			i++
		}
	}
}

func (p *parser) parseObject(i int) (Value, int, *ParseError) {
	// i points at '{'.
	obj := NewObj()
	i = p.skip(i + 1)
	if i >= len(p.u) {
		return nil, 0, p.structural(len(p.u), "Expected property name or '}'")
	}
	if p.u[i] == '}' {
		return obj, i + 1, nil
	}
	for {
		if p.u[i] != '"' {
			return nil, 0, p.structural(i, "Expected property name or '}'")
		}
		key, next, err := p.parseString(i)
		if err != nil {
			return nil, 0, err
		}
		i = p.skip(next)
		if i >= len(p.u) {
			return nil, 0, p.structural(len(p.u), "Expected ':' after property name")
		}
		if p.u[i] != ':' {
			return nil, 0, p.structural(i, "Expected ':' after property name")
		}
		val, vnext, err := p.parseValue(i + 1)
		if err != nil {
			return nil, 0, err
		}
		obj.Set(key.(string), val)
		i = p.skip(vnext)
		if i >= len(p.u) {
			return nil, 0, p.structural(len(p.u), "Expected ',' or '}' after property value")
		}
		switch p.u[i] {
		case ',':
			i = p.skip(i + 1)
			if i >= len(p.u) {
				return nil, 0, p.structural(len(p.u), "Expected double-quoted property name")
			}
			if p.u[i] != '"' {
				return nil, 0, p.structural(i, "Expected double-quoted property name")
			}
		case '}':
			return obj, i + 1, nil
		default:
			return nil, 0, p.structural(i, "Expected ',' or '}' after property value")
		}
	}
}

func (p *parser) parseArray(i int) (Value, int, *ParseError) {
	// i points at '['.
	arr := &Arr{}
	i = p.skip(i + 1)
	if i >= len(p.u) {
		return nil, 0, errEOS
	}
	if p.u[i] == ']' {
		return arr, i + 1, nil
	}
	for {
		val, vnext, err := p.parseValue(i)
		if err != nil {
			return nil, 0, err
		}
		arr.Append(val)
		i = p.skip(vnext)
		if i >= len(p.u) {
			return nil, 0, p.structural(len(p.u), "Expected ',' or ']' after array element")
		}
		switch p.u[i] {
		case ',':
			i = p.skip(i + 1)
			if i >= len(p.u) {
				return nil, 0, errEOS
			}
		case ']':
			return arr, i + 1, nil
		default:
			return nil, 0, p.structural(i, "Expected ',' or ']' after array element")
		}
	}
}

func isDigit(c uint16) bool { return c >= '0' && c <= '9' }

func isHex(c uint16) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func hexVal(c uint16) rune {
	switch {
	case c >= '0' && c <= '9':
		return rune(c - '0')
	case c >= 'a' && c <= 'f':
		return rune(c - 'a' + 10)
	default:
		return rune(c - 'A' + 10)
	}
}
