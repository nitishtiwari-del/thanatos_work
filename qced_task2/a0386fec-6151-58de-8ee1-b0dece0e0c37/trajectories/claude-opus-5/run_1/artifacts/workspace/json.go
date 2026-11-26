package twig

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// jsonEncode implements the json_encode filter.
func jsonEncode(value jsValue) jsValue {
	if isNullish(value) {
		return "null"
	}

	switch t := value.(type) {
	case *jsArr:
		parts := make([]jsValue, t.Len())
		for i, v := range t.items {
			parts[i] = jsonEncode(v)
		}
		return "[" + arrayJoin(newArr(parts...), ",") + "]"

	case *jsDate:
		return "\"" + t.toISOString() + "\""
	}

	if typeofObject(value) {
		keyset := keysetOf(value)
		parts := []string{}
		for _, key := range keyset {
			v, _ := getMember(value, propertyKey(key))
			// The key is stringified as the value it is, so a numeric key
			// ends up unquoted.
			parts = append(parts, toStringValue(jsonStringify(key))+":"+
				toStringValue(jsonEncode(v)))
		}
		return "{" + strings.Join(parts, ",") + "}"
	}

	return jsonStringify(value)
}

// jsonStringify implements JSON.stringify for primitive values.
func jsonStringify(v jsValue) jsValue {
	switch t := v.(type) {
	case nil:
		return "null"
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		if math.IsNaN(t) || math.IsInf(t, 0) {
			return "null"
		}
		return numberToString(t)
	case string:
		return jsonStringifyString(t)
	case *jsMarkup:
		return jsonStringifyString(t.s)
	}
	return undefined
}

// jsonStringifyString quotes a string the way JSON.stringify does.
func jsonStringifyString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	units := toUTF16(s)
	for i := 0; i < len(units); i++ {
		unit := units[i]
		switch unit {
		case '"':
			b.WriteString("\\\"")
		case '\\':
			b.WriteString("\\\\")
		case '\b':
			b.WriteString("\\b")
		case '\f':
			b.WriteString("\\f")
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case '\t':
			b.WriteString("\\t")
		default:
			switch {
			case unit < 0x20:
				b.WriteString(fmt.Sprintf("\\u%04x", unit))
			case isSurrogate(unit) && pairedSurrogate(units, i):
				// A surrogate pair is kept as the character it encodes.
				b.WriteString(fromUTF16(units[i : i+2]))
				i++
			case isSurrogate(unit):
				b.WriteString(fmt.Sprintf("\\u%04x", unit))
			default:
				b.WriteString(fromUTF16([]uint16{unit}))
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func isSurrogate(unit uint16) bool {
	return unit >= 0xD800 && unit <= 0xDFFF
}

// pairedSurrogate reports whether the surrogate at index i is part of a
// surrogate pair.
func pairedSurrogate(units []uint16, i int) bool {
	u := units[i]
	if u <= 0xDBFF {
		return i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF
	}
	return i > 0 && units[i-1] >= 0xD800 && units[i-1] <= 0xDBFF
}

// jsonParse implements JSON.parse.
func jsonParse(text string) (jsValue, *Error) {
	p := &jsonParser{s: text}
	p.skipWS()
	v, err := p.value()
	if err != nil {
		return nil, err
	}
	p.skipWS()
	if p.i != len(p.s) {
		return nil, p.syntaxError()
	}
	return v, nil
}

type jsonParser struct {
	s string
	i int
}

func (p *jsonParser) syntaxError() *Error {
	if p.i >= len(p.s) {
		return &Error{Name: "SyntaxError", Message: "Unexpected end of JSON input"}
	}
	return &Error{
		Name: "SyntaxError",
		Message: fmt.Sprintf("Unexpected token %c in JSON at position %d",
			p.s[p.i], p.i),
	}
}

func (p *jsonParser) skipWS() {
	for p.i < len(p.s) {
		switch p.s[p.i] {
		case ' ', '\t', '\n', '\r':
			p.i++
		default:
			return
		}
	}
}

func (p *jsonParser) value() (jsValue, *Error) {
	if p.i >= len(p.s) {
		return nil, p.syntaxError()
	}
	switch c := p.s[p.i]; {
	case c == '{':
		return p.object()
	case c == '[':
		return p.array()
	case c == '"':
		s, err := p.string()
		if err != nil {
			return nil, err
		}
		return s, nil
	case strings.HasPrefix(p.s[p.i:], "true"):
		p.i += 4
		return true, nil
	case strings.HasPrefix(p.s[p.i:], "false"):
		p.i += 5
		return false, nil
	case strings.HasPrefix(p.s[p.i:], "null"):
		p.i += 4
		return nil, nil
	case c == '-' || (c >= '0' && c <= '9'):
		return p.number()
	}
	return nil, p.syntaxError()
}

func (p *jsonParser) object() (jsValue, *Error) {
	obj := newObj()
	p.i++ // {
	p.skipWS()
	if p.i < len(p.s) && p.s[p.i] == '}' {
		p.i++
		return obj, nil
	}
	for {
		p.skipWS()
		if p.i >= len(p.s) || p.s[p.i] != '"' {
			return nil, p.syntaxError()
		}
		key, err := p.string()
		if err != nil {
			return nil, err
		}
		p.skipWS()
		if p.i >= len(p.s) || p.s[p.i] != ':' {
			return nil, p.syntaxError()
		}
		p.i++
		p.skipWS()
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		obj.Set(key, v)
		p.skipWS()
		if p.i >= len(p.s) {
			return nil, p.syntaxError()
		}
		if p.s[p.i] == ',' {
			p.i++
			continue
		}
		if p.s[p.i] == '}' {
			p.i++
			return obj, nil
		}
		return nil, p.syntaxError()
	}
}

func (p *jsonParser) array() (jsValue, *Error) {
	arr := newArr()
	p.i++ // [
	p.skipWS()
	if p.i < len(p.s) && p.s[p.i] == ']' {
		p.i++
		return arr, nil
	}
	for {
		p.skipWS()
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		arr.Push(v)
		p.skipWS()
		if p.i >= len(p.s) {
			return nil, p.syntaxError()
		}
		if p.s[p.i] == ',' {
			p.i++
			continue
		}
		if p.s[p.i] == ']' {
			p.i++
			return arr, nil
		}
		return nil, p.syntaxError()
	}
}

func (p *jsonParser) string() (string, *Error) {
	p.i++ // opening quote
	var units []uint16
	for {
		if p.i >= len(p.s) {
			return "", p.syntaxError()
		}
		c := p.s[p.i]
		switch {
		case c == '"':
			p.i++
			return fromUTF16(units), nil
		case c == '\\':
			p.i++
			if p.i >= len(p.s) {
				return "", p.syntaxError()
			}
			switch p.s[p.i] {
			case '"':
				units = append(units, '"')
			case '\\':
				units = append(units, '\\')
			case '/':
				units = append(units, '/')
			case 'b':
				units = append(units, '\b')
			case 'f':
				units = append(units, '\f')
			case 'n':
				units = append(units, '\n')
			case 'r':
				units = append(units, '\r')
			case 't':
				units = append(units, '\t')
			case 'u':
				if p.i+4 >= len(p.s) {
					return "", p.syntaxError()
				}
				n, err := strconv.ParseUint(p.s[p.i+1:p.i+5], 16, 32)
				if err != nil {
					return "", p.syntaxError()
				}
				units = append(units, uint16(n))
				p.i += 4
			default:
				return "", p.syntaxError()
			}
			p.i++
		case c < 0x20:
			return "", p.syntaxError()
		case c < 0x80:
			units = append(units, uint16(c))
			p.i++
		default:
			r, size := decodeWTF8(p.s, p.i)
			if r > 0xFFFF {
				r1, r2 := splitSurrogate(r)
				units = append(units, r1, r2)
			} else {
				units = append(units, uint16(r))
			}
			p.i += size
		}
	}
}

func splitSurrogate(r rune) (uint16, uint16) {
	r -= 0x10000
	return uint16(0xD800 + (r >> 10)), uint16(0xDC00 + (r & 0x3FF))
}

func (p *jsonParser) number() (jsValue, *Error) {
	start := p.i
	if p.i < len(p.s) && p.s[p.i] == '-' {
		p.i++
	}
	for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
		p.i++
	}
	if p.i < len(p.s) && p.s[p.i] == '.' {
		p.i++
		for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
			p.i++
		}
	}
	if p.i < len(p.s) && (p.s[p.i] == 'e' || p.s[p.i] == 'E') {
		p.i++
		if p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
			p.i++
		}
		for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
			p.i++
		}
	}
	f, err := strconv.ParseFloat(p.s[start:p.i], 64)
	if err != nil {
		p.i = start
		return nil, p.syntaxError()
	}
	return f, nil
}
