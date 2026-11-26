package jsval

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// ParseJSON parses JSON text into values, keeping the order in which the keys
// of an object appear.
func ParseJSON(text string) (Value, error) {
	p := &jsonParser{src: text}
	p.skipSpace()
	v, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	p.skipSpace()
	if p.pos != len(p.src) {
		return nil, fmt.Errorf("unexpected token at position %d", p.pos)
	}
	return v, nil
}

type jsonParser struct {
	src string
	pos int
}

func (p *jsonParser) skipSpace() {
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

func (p *jsonParser) parseValue() (Value, error) {
	if p.pos >= len(p.src) {
		return nil, errors.New("unexpected end of JSON input")
	}
	switch c := p.src[p.pos]; {
	case c == '{':
		return p.parseObject()
	case c == '[':
		return p.parseArray()
	case c == '"':
		return p.parseString()
	case strings.HasPrefix(p.src[p.pos:], "true"):
		p.pos += 4
		return true, nil
	case strings.HasPrefix(p.src[p.pos:], "false"):
		p.pos += 5
		return false, nil
	case strings.HasPrefix(p.src[p.pos:], "null"):
		p.pos += 4
		return Null, nil
	case c == '-' || (c >= '0' && c <= '9'):
		return p.parseNumber()
	}
	return nil, fmt.Errorf("unexpected token %q at position %d", p.src[p.pos], p.pos)
}

func (p *jsonParser) parseObject() (Value, error) {
	p.pos++
	obj := NewObject()
	p.skipSpace()
	if p.pos < len(p.src) && p.src[p.pos] == '}' {
		p.pos++
		return obj, nil
	}
	for {
		p.skipSpace()
		if p.pos >= len(p.src) || p.src[p.pos] != '"' {
			return nil, fmt.Errorf("expected a property name at position %d", p.pos)
		}
		key, err := p.parseString()
		if err != nil {
			return nil, err
		}
		p.skipSpace()
		if p.pos >= len(p.src) || p.src[p.pos] != ':' {
			return nil, fmt.Errorf("expected ':' at position %d", p.pos)
		}
		p.pos++
		p.skipSpace()
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		obj.Set(key.(string), val)
		p.skipSpace()
		if p.pos >= len(p.src) {
			return nil, errors.New("unexpected end of JSON input")
		}
		switch p.src[p.pos] {
		case ',':
			p.pos++
		case '}':
			p.pos++
			return obj, nil
		default:
			return nil, fmt.Errorf("unexpected token %q at position %d", p.src[p.pos], p.pos)
		}
	}
}

func (p *jsonParser) parseArray() (Value, error) {
	p.pos++
	arr := NewArray()
	p.skipSpace()
	if p.pos < len(p.src) && p.src[p.pos] == ']' {
		p.pos++
		return arr, nil
	}
	for {
		p.skipSpace()
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		arr.Push(val)
		p.skipSpace()
		if p.pos >= len(p.src) {
			return nil, errors.New("unexpected end of JSON input")
		}
		switch p.src[p.pos] {
		case ',':
			p.pos++
		case ']':
			p.pos++
			return arr, nil
		default:
			return nil, fmt.Errorf("unexpected token %q at position %d", p.src[p.pos], p.pos)
		}
	}
}

func (p *jsonParser) parseString() (Value, error) {
	p.pos++
	var b strings.Builder
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch {
		case c == '"':
			p.pos++
			return b.String(), nil
		case c == '\\':
			p.pos++
			if p.pos >= len(p.src) {
				return nil, errors.New("unexpected end of JSON input")
			}
			switch p.src[p.pos] {
			case '"', '\\', '/':
				b.WriteByte(p.src[p.pos])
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
				if p.pos+4 >= len(p.src) {
					return nil, errors.New("bad Unicode escape")
				}
				n, err := strconv.ParseUint(p.src[p.pos+1:p.pos+5], 16, 32)
				if err != nil {
					return nil, errors.New("bad Unicode escape")
				}
				p.pos += 4
				r := rune(n)
				if utf16.IsSurrogate(r) && p.pos+6 < len(p.src) && p.src[p.pos+1] == '\\' && p.src[p.pos+2] == 'u' {
					if n2, err2 := strconv.ParseUint(p.src[p.pos+3:p.pos+7], 16, 32); err2 == nil {
						if combined := utf16.DecodeRune(r, rune(n2)); combined != utf8.RuneError {
							r = combined
							p.pos += 6
						}
					}
				}
				if utf16.IsSurrogate(r) {
					r = utf8.RuneError
				}
				b.WriteRune(r)
			default:
				return nil, fmt.Errorf("bad escape at position %d", p.pos)
			}
			p.pos++
		case c < 0x20:
			return nil, fmt.Errorf("bad control character in string at position %d", p.pos)
		default:
			b.WriteByte(c)
			p.pos++
		}
	}
	return nil, errors.New("unterminated string in JSON")
}

// parseNumber reads a JSON number, which may not have a leading zero, an
// empty fraction or an empty exponent.
func (p *jsonParser) parseNumber() (Value, error) {
	start := p.pos
	digits := func() int {
		n := 0
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
			n++
		}
		return n
	}

	if p.pos < len(p.src) && p.src[p.pos] == '-' {
		p.pos++
	}
	switch {
	case p.pos < len(p.src) && p.src[p.pos] == '0':
		p.pos++
	case digits() == 0:
		return nil, fmt.Errorf("invalid number at position %d", start)
	}
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		p.pos++
		if digits() == 0 {
			return nil, fmt.Errorf("invalid number at position %d", start)
		}
	}
	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
			p.pos++
		}
		if digits() == 0 {
			return nil, fmt.Errorf("invalid number at position %d", start)
		}
	}
	text := p.src[start:p.pos]
	f, err := strconv.ParseFloat(text, 64)
	if err != nil {
		var numErr *strconv.NumError
		// A number too large or too small for a float becomes an infinity or
		// a zero, as it does in JavaScript.
		if errors.As(err, &numErr) && numErr.Err == strconv.ErrRange {
			return f, nil
		}
		return nil, fmt.Errorf("invalid number at position %d", start)
	}
	return f, nil
}

// StringifyJSON implements JSON.stringify with an indentation argument. The
// second result is false when the value itself has no JSON form, which is what
// JSON.stringify(undefined) returns.
func StringifyJSON(v Value, indent string) (string, bool) {
	var b strings.Builder
	ok := stringifyValue(&b, v, indent, "")
	return b.String(), ok
}

func stringifyValue(b *strings.Builder, v Value, indent, cur string) bool {
	switch x := v.(type) {
	case undefinedType, *Function:
		return false
	case nullType:
		b.WriteString("null")
	case bool:
		b.WriteString(ToString(x))
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			b.WriteString("null")
		} else {
			b.WriteString(NumberToString(x))
		}
	case string:
		b.WriteString(QuoteJSON(x))
	case *RegExp:
		b.WriteString("{}")
	case *SafeString:
		// A SafeString is a plain object holding the string and its length.
		obj := NewObject()
		obj.Set("val", x.Val)
		obj.Set("length", float64(U16Len(x.Val)))
		stringifyValue(b, obj, indent, cur)
	case *Array:
		inner := cur + indent
		if len(x.Items) == 0 {
			b.WriteString("[]")
			return true
		}
		b.WriteString("[")
		for i, item := range x.Items {
			if i > 0 {
				b.WriteString(",")
			}
			if indent != "" {
				b.WriteString("\n" + inner)
			}
			if !stringifyValue(b, item, indent, inner) {
				b.WriteString("null")
			}
		}
		if indent != "" {
			b.WriteString("\n" + cur)
		}
		b.WriteString("]")
	case *Object:
		inner := cur + indent
		keys := x.Keys()
		first := true
		var body strings.Builder
		for _, k := range keys {
			var valBuf strings.Builder
			if !stringifyValue(&valBuf, x.Get(k), indent, inner) {
				continue
			}
			if !first {
				body.WriteString(",")
			}
			first = false
			if indent != "" {
				body.WriteString("\n" + inner)
			}
			body.WriteString(QuoteJSON(k))
			body.WriteString(":")
			if indent != "" {
				body.WriteString(" ")
			}
			body.WriteString(valBuf.String())
		}
		if first {
			b.WriteString("{}")
			return true
		}
		b.WriteString("{")
		b.WriteString(body.String())
		if indent != "" {
			b.WriteString("\n" + cur)
		}
		b.WriteString("}")
	default:
		return false
	}
	return true
}

// QuoteJSON renders a string as a JSON string literal, escaping what
// JSON.stringify escapes.
func QuoteJSON(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			if r < 0x20 {
				b.WriteString(fmt.Sprintf(`\u%04x`, r))
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
