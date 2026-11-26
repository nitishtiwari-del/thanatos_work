package jsonata

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// This file implements the JSON reading and writing that the language and the
// command line rely on.  Both match JavaScript exactly: parsing preserves
// object key order and accepts lone surrogates in escapes; writing formats
// numbers as JavaScript does, treats non-finite numbers as null, and lets a
// replacer transform or drop values.

// ParseJSON parses text following JavaScript's JSON.parse.  The returned
// value is a JSONata value; objects keep their keys in JavaScript property
// enumeration order.
func ParseJSON(text string) (Value, error) {
	p := &jsonParser{src: []byte(text)}
	v, err := p.parse()
	if err != nil {
		return nil, err
	}
	p.skipSpace()
	if p.pos < len(p.src) {
		return nil, errors.New("unexpected input after JSON value")
	}
	return v, nil
}

type jsonParser struct {
	src []byte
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

func (p *jsonParser) parse() (Value, error) {
	p.skipSpace()
	if p.pos >= len(p.src) {
		return nil, errors.New("unexpected end of JSON input")
	}
	switch c := p.src[p.pos]; {
	case c == '{':
		return p.parseObject()
	case c == '[':
		return p.parseArray()
	case c == '"':
		s, err := p.parseString()
		if err != nil {
			return nil, err
		}
		return s, nil
	case c == 't':
		if err := p.literal("true"); err != nil {
			return nil, err
		}
		return true, nil
	case c == 'f':
		if err := p.literal("false"); err != nil {
			return nil, err
		}
		return false, nil
	case c == 'n':
		if err := p.literal("null"); err != nil {
			return nil, err
		}
		return Null{}, nil
	default:
		return p.parseNumber()
	}
}

func (p *jsonParser) literal(word string) error {
	if p.pos+len(word) > len(p.src) || string(p.src[p.pos:p.pos+len(word)]) != word {
		return errors.New("invalid JSON literal")
	}
	p.pos += len(word)
	return nil
}

func (p *jsonParser) parseObject() (Value, error) {
	p.pos++ // consume {
	obj := NewObject()
	p.skipSpace()
	if p.pos < len(p.src) && p.src[p.pos] == '}' {
		p.pos++
		return obj, nil
	}
	for {
		p.skipSpace()
		if p.pos >= len(p.src) || p.src[p.pos] != '"' {
			return nil, errors.New("expected object key")
		}
		key, err := p.parseString()
		if err != nil {
			return nil, err
		}
		p.skipSpace()
		if p.pos >= len(p.src) || p.src[p.pos] != ':' {
			return nil, errors.New("expected ':'")
		}
		p.pos++
		val, err := p.parse()
		if err != nil {
			return nil, err
		}
		obj.Set(key, val)
		p.skipSpace()
		if p.pos >= len(p.src) {
			return nil, errors.New("unterminated object")
		}
		if p.src[p.pos] == ',' {
			p.pos++
			continue
		}
		if p.src[p.pos] == '}' {
			p.pos++
			return obj, nil
		}
		return nil, errors.New("expected ',' or '}'")
	}
}

func (p *jsonParser) parseArray() (Value, error) {
	p.pos++ // consume [
	arr := &Sequence{}
	p.skipSpace()
	if p.pos < len(p.src) && p.src[p.pos] == ']' {
		p.pos++
		return arr, nil
	}
	for {
		val, err := p.parse()
		if err != nil {
			return nil, err
		}
		arr.Push(val)
		p.skipSpace()
		if p.pos >= len(p.src) {
			return nil, errors.New("unterminated array")
		}
		if p.src[p.pos] == ',' {
			p.pos++
			continue
		}
		if p.src[p.pos] == ']' {
			p.pos++
			return arr, nil
		}
		return nil, errors.New("expected ',' or ']'")
	}
}

func (p *jsonParser) parseString() (string, error) {
	p.pos++ // consume opening quote
	var units []uint16
	for {
		if p.pos >= len(p.src) {
			return "", errors.New("unterminated string")
		}
		c := p.src[p.pos]
		if c == '"' {
			p.pos++
			return unitsToString(units), nil
		}
		if c == '\\' {
			p.pos++
			if p.pos >= len(p.src) {
				return "", errors.New("unterminated escape")
			}
			e := p.src[p.pos]
			switch e {
			case '"', '\\', '/':
				units = append(units, uint16(e))
			case 'b':
				units = append(units, 0x0008)
			case 'f':
				units = append(units, 0x000C)
			case 'n':
				units = append(units, 0x000A)
			case 'r':
				units = append(units, 0x000D)
			case 't':
				units = append(units, 0x0009)
			case 'u':
				if p.pos+4 >= len(p.src) {
					return "", errors.New("bad unicode escape")
				}
				u, err := strconv.ParseUint(string(p.src[p.pos+1:p.pos+5]), 16, 32)
				if err != nil {
					return "", errors.New("bad unicode escape")
				}
				units = append(units, uint16(u))
				p.pos += 4
			default:
				return "", errors.New("bad escape in string")
			}
			p.pos++
			continue
		}
		if c < 0x20 {
			return "", errors.New("unescaped control character in string")
		}
		if c < 0x80 {
			units = append(units, uint16(c))
			p.pos++
			continue
		}
		// multi-byte sequence: decode and convert to code units
		r, width := decodeRuneAt(p.src, p.pos)
		if r < 0 {
			return "", errors.New("invalid UTF-8 in string")
		}
		if r >= 0x10000 {
			r -= 0x10000
			units = append(units, uint16(0xD800+(r>>10)), uint16(0xDC00+(r&0x3FF)))
		} else {
			units = append(units, uint16(r))
		}
		p.pos += width
	}
}

// decodeRuneAt decodes one UTF-8 sequence from b at i, returning the code point
// and its width, or -1 if the sequence is invalid.
func decodeRuneAt(b []byte, i int) (rune, int) {
	c := b[i]
	switch {
	case c < 0x80:
		return rune(c), 1
	case c < 0xC0:
		return -1, 1
	case c < 0xE0:
		if i+1 < len(b) && b[i+1]&0xC0 == 0x80 && c >= 0xC2 {
			return rune(c&0x1F)<<6 | rune(b[i+1]&0x3F), 2
		}
		return -1, 1
	case c < 0xF0:
		if i+2 < len(b) && b[i+1]&0xC0 == 0x80 && b[i+2]&0xC0 == 0x80 &&
			(c != 0xE0 || b[i+1] >= 0xA0) &&
			(c != 0xED || b[i+1] < 0xA0) {
			return rune(c&0x0F)<<12 | rune(b[i+1]&0x3F)<<6 | rune(b[i+2]&0x3F), 3
		}
		return -1, 1
	case c < 0xF5:
		if i+3 < len(b) && b[i+1]&0xC0 == 0x80 && b[i+2]&0xC0 == 0x80 && b[i+3]&0xC0 == 0x80 &&
			(c != 0xF0 || b[i+1] >= 0x90) &&
			(c != 0xF4 || b[i+1] < 0x90) {
			return rune(c&0x07)<<18 | rune(b[i+1]&0x3F)<<12 | rune(b[i+2]&0x3F)<<6 | rune(b[i+3]&0x3F), 4
		}
		return -1, 1
	}
	return -1, 1
}

func (p *jsonParser) parseNumber() (Value, error) {
	start := p.pos
	if p.pos < len(p.src) && p.src[p.pos] == '-' {
		p.pos++
	}
	// integer part
	if p.pos >= len(p.src) {
		return nil, errors.New("invalid number")
	}
	if p.src[p.pos] == '0' {
		p.pos++
	} else if p.src[p.pos] >= '1' && p.src[p.pos] <= '9' {
		for p.pos < len(p.src) && isDigit(p.src[p.pos]) {
			p.pos++
		}
	} else {
		return nil, errors.New("invalid number")
	}
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		p.pos++
		if p.pos >= len(p.src) || !isDigit(p.src[p.pos]) {
			return nil, errors.New("invalid number")
		}
		for p.pos < len(p.src) && isDigit(p.src[p.pos]) {
			p.pos++
		}
	}
	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
			p.pos++
		}
		if p.pos >= len(p.src) || !isDigit(p.src[p.pos]) {
			return nil, errors.New("invalid number")
		}
		for p.pos < len(p.src) && isDigit(p.src[p.pos]) {
			p.pos++
		}
	}
	v, err := strconv.ParseFloat(string(p.src[start:p.pos]), 64)
	if err != nil {
		return nil, errors.New("invalid number")
	}
	return v, nil
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// Replacer mirrors the function form of JSON.stringify's replacer argument.  It
// is invoked for every value, including the root (whose key is the empty
// string).  Returning ok=false drops the member.
type Replacer func(key string, val Value) (Value, bool, error)

// Stringify serialises v as JavaScript's JSON.stringify does.  indent gives
// the number of spaces to pretty print with; 0 produces compact output.  The
// second result is false when the result is undefined (a value that
// JSON.stringify cannot serialise at the top level).
func Stringify(v Value, indent int, replacer Replacer) (string, bool, error) {
	root, ok, err := applyReplacer(replacer, "", v)
	if err != nil {
		return "", false, err
	}
	if !ok || isUnserialisable(root) {
		return "", false, nil
	}
	var b strings.Builder
	if err := writeJSONValue(&b, root, indent, 0, replacer); err != nil {
		return "", false, err
	}
	return b.String(), true, nil
}

// isUnserialisable reports whether JSON.stringify would produce undefined for
// the value at the top level.
func isUnserialisable(v Value) bool {
	switch v.(type) {
	case nil, *Func, *Lambda:
		return true
	}
	return false
}

func applyReplacer(replacer Replacer, key string, val Value) (Value, bool, error) {
	if replacer == nil {
		return val, true, nil
	}
	return replacer(key, val)
}

// writeJSONValue writes an already-replaced value.
func writeJSONValue(b *strings.Builder, v Value, indent, depth int, replacer Replacer) error {
	switch val := v.(type) {
	case nil:
		b.WriteString("null")
	case Null:
		b.WriteString("null")
	case bool:
		if val {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case float64:
		if math.IsNaN(val) || math.IsInf(val, 0) {
			b.WriteString("null")
		} else {
			b.WriteString(numToString(val))
		}
	case string:
		writeJSONString(b, val)
	case *Sequence:
		if len(val.Items) == 0 {
			b.WriteString("[]")
			return nil
		}
		b.WriteByte('[')
		for i, item := range val.Items {
			if i > 0 {
				b.WriteByte(',')
			}
			if indent > 0 {
				writeIndent(b, indent, depth+1)
			}
			if err := writeJSONChild(b, item, itoa(i), indent, depth+1, replacer); err != nil {
				return err
			}
		}
		if indent > 0 {
			writeIndent(b, indent, depth)
		}
		b.WriteByte(']')
	case *Object:
		keys := val.Keys()
		b.WriteByte('{')
		first := true
		for _, k := range keys {
			item, _ := val.Get(k)
			nv, ok, err := applyReplacer(replacer, k, item)
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			if !first {
				b.WriteByte(',')
			}
			first = false
			if indent > 0 {
				writeIndent(b, indent, depth+1)
			}
			writeJSONString(b, k)
			b.WriteByte(':')
			if indent > 0 {
				b.WriteByte(' ')
			}
			if err := writeJSONValue(b, nv, indent, depth+1, replacer); err != nil {
				return err
			}
		}
		if first {
			b.WriteByte('}')
			return nil
		}
		if indent > 0 {
			writeIndent(b, indent, depth)
		}
		b.WriteByte('}')
	default:
		// functions and anything else JSON.stringify cannot serialise
		b.WriteString("null")
	}
	return nil
}

// writeJSONChild applies the replacer to a child value and writes it.  Dropped
// values become null inside arrays.
func writeJSONChild(b *strings.Builder, v Value, key string, indent, depth int, replacer Replacer) error {
	nv, ok, err := applyReplacer(replacer, key, v)
	if err != nil {
		return err
	}
	if !ok {
		b.WriteString("null")
		return nil
	}
	return writeJSONValue(b, nv, indent, depth, replacer)
}

func writeIndent(b *strings.Builder, indent, depth int) {
	b.WriteByte('\n')
	for i := 0; i < indent*depth; i++ {
		b.WriteByte(' ')
	}
}

func itoa(i int) string {
	return strconv.Itoa(i)
}

// writeJSONString escapes a string as JavaScript's JSON.stringify does:
// quotes, backslashes and control characters are escaped and lone surrogates
// are written as \u escapes (the "well-formed stringify" behaviour).
func writeJSONString(b *strings.Builder, s string) {
	b.WriteByte('"')
	for _, r := range decodeRunes(s) {
		switch r {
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
			if r < 0x20 || (r >= 0xD800 && r <= 0xDFFF) {
				writeHexUnit(b, r)
				continue
			}
			b.WriteString(encodeRunes([]rune{r}))
		}
	}
	b.WriteByte('"')
}

func writeHexUnit(b *strings.Builder, u rune) {
	b.WriteString("\\u")
	hex := strconv.FormatInt(int64(uint16(u)), 16)
	for len(hex) < 4 {
		b.WriteByte('0')
	}
	b.WriteString(hex)
}
