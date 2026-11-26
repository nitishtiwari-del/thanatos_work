package nunjucks

import (
	"math"
	"strconv"
	"strings"
)

// stringifyValue implements JSON.stringify, including the way it skips
// undefined values and functions, writes null for them inside arrays, and
// renders numbers as JavaScript does.
func stringifyValue(v Value, spaces Value) string {
	enc := &jsonEncoder{}
	if isNumber(spaces) {
		n := toNumeric(spaces)
		if n > 0 && !math.IsNaN(n) && !math.IsInf(n, 0) {
			enc.indent = int(math.Min(n, 10))
		}
	} else if isStringLike(spaces) {
		s := toString(spaces)
		if len(s) > 10 {
			s = s[:10]
		}
		enc.indentStr = s
		enc.indent = len(s)
	}
	out := enc.encode(v, 0)
	if out == "" {
		return "undefined"
	}
	return out
}

// jsonEncoder writes JSON with the quirks of the original's JSON.stringify.
type jsonEncoder struct {
	indent    int
	indentStr string
}

// encode renders one value, returning "" for values JSON cannot encode.
func (e *jsonEncoder) encode(v Value, depth int) string {
	switch t := v.(type) {
	case Undefined:
		return ""
	case Null:
		return "null"
	case Bool:
		if t {
			return "true"
		}
		return "false"
	case Num:
		return jsonNumber(float64(t))
	case Str:
		return quoteJSON(string(t))
	case SafeStr:
		return quoteJSON(t.S)
	case *Arr:
		return e.encodeArray(t.Items, depth)
	case *Obj:
		return e.encodeObject(t, depth)
	case *Func, *RegExp:
		return ""
	}
	return ""
}

// jsonNumber renders a number the way JSON.stringify does, turning NaN and
// infinities into null.
func jsonNumber(n float64) string {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return "null"
	}
	return formatNum(n)
}

// encodeArray renders the elements of an array.
func (e *jsonEncoder) encodeArray(items []Value, depth int) string {
	var b strings.Builder
	b.WriteString("[")
	if len(items) == 0 {
		b.WriteString("]")
		return b.String()
	}
	for i, item := range items {
		if i > 0 {
			b.WriteString(",")
		}
		e.writeNewline(&b, depth+1)
		s := e.encode(item, depth+1)
		if s == "" {
			s = "null"
		}
		b.WriteString(s)
	}
	e.writeNewline(&b, depth)
	b.WriteString("]")
	return b.String()
}

// encodeObject renders the keys of an object, skipping the ones that have no
// JSON representation.
func (e *jsonEncoder) encodeObject(o *Obj, depth int) string {
	var b strings.Builder
	b.WriteString("{")
	wrote := false
	for _, key := range o.Keys() {
		v, ok := o.Get(key)
		if !ok {
			continue
		}
		s := e.encode(v, depth+1)
		if s == "" {
			continue
		}
		if wrote {
			b.WriteString(",")
		}
		e.writeNewline(&b, depth+1)
		b.WriteString(quoteJSON(key))
		b.WriteString(":")
		if e.indent > 0 {
			b.WriteString(" ")
		}
		b.WriteString(s)
		wrote = true
	}
	if wrote {
		e.writeNewline(&b, depth)
	}
	b.WriteString("}")
	return b.String()
}

// writeNewline writes the indentation between array and object entries.
func (e *jsonEncoder) writeNewline(b *strings.Builder, depth int) {
	if e.indent == 0 {
		return
	}
	b.WriteString("\n")
	b.WriteString(strings.Repeat(e.indentStringOrSpaces(), depth))
}

// indentStringOrSpaces returns the indentation string.
func (e *jsonEncoder) indentStringOrSpaces() string {
	if e.indentStr != "" {
		return e.indentStr
	}
	return strings.Repeat(" ", e.indent)
}

// quoteJSON quotes a string as JSON does, escaping lone surrogates.
func quoteJSON(s string) string {
	var b strings.Builder
	b.WriteString("\"")
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString("\\\"")
		case '\\':
			b.WriteString("\\\\")
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case '\t':
			b.WriteString("\\t")
		case '\b':
			b.WriteString("\\b")
		case '\f':
			b.WriteString("\\f")
		default:
			if r < 0x20 {
				b.WriteString("\\u")
				b.WriteString(padHex4(r))
				continue
			}
			b.WriteRune(r)
		}
	}
	// Well formed JSON.stringify escapes unpaired surrogates, which appear in
	// the output as replacement characters.
	return b.String() + "\""
}

// padHex4 renders a rune as four hexadecimal digits.
func padHex4(r rune) string {
	s := strconv.FormatInt(int64(r), 16)
	for len(s) < 4 {
		s = "0" + s
	}
	return s
}

// parseJSON parses a JSON document into values, following the rules of
// JSON.parse: duplicate keys keep their first position and last value, and
// numbers become JavaScript numbers.
func parseJSON(text string) (Value, error) {
	p := &jsonParser{src: []rune(text)}
	p.skipSpace()
	v, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	p.skipSpace()
	if p.pos < len(p.src) {
		return nil, errUnexpectedToken
	}
	return v, nil
}

// errUnexpectedToken reports a JSON parse error.
var errUnexpectedToken = &jsError{name: "SyntaxError", message: "Unexpected token in JSON"}

// jsonParser reads a JSON document.
type jsonParser struct {
	src []rune
	pos int
}

// skipSpace skips JSON whitespace.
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

// parseValue parses one JSON value.
func (p *jsonParser) parseValue() (Value, error) {
	if p.pos >= len(p.src) {
		return nil, errUnexpectedToken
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
		return Str(s), nil
	case c == 't':
		if p.literal("true") {
			return Bool(true), nil
		}
		return nil, errUnexpectedToken
	case c == 'f':
		if p.literal("false") {
			return Bool(false), nil
		}
		return nil, errUnexpectedToken
	case c == 'n':
		if p.literal("null") {
			return Null{}, nil
		}
		return nil, errUnexpectedToken
	case c == '-', c >= '0' && c <= '9':
		return p.parseNumber()
	}
	return nil, errUnexpectedToken
}

// literal consumes a literal.
func (p *jsonParser) literal(s string) bool {
	if p.pos+len(s) > len(p.src) {
		return false
	}
	for i, r := range s {
		if p.src[p.pos+i] != r {
			return false
		}
	}
	p.pos += len(s)
	return true
}

// parseObject parses an object, keeping the first position of repeated keys.
func (p *jsonParser) parseObject() (Value, error) {
	p.pos++ // consume {
	obj := NewObj()
	p.skipSpace()
	if p.pos < len(p.src) && p.src[p.pos] == '}' {
		p.pos++
		return obj, nil
	}
	for {
		p.skipSpace()
		if p.pos >= len(p.src) || p.src[p.pos] != '"' {
			return nil, errUnexpectedToken
		}
		key, err := p.parseString()
		if err != nil {
			return nil, err
		}
		p.skipSpace()
		if p.pos >= len(p.src) || p.src[p.pos] != ':' {
			return nil, errUnexpectedToken
		}
		p.pos++
		p.skipSpace()
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		obj.Set(key, v)
		p.skipSpace()
		if p.pos >= len(p.src) {
			return nil, errUnexpectedToken
		}
		switch p.src[p.pos] {
		case ',':
			p.pos++
			continue
		case '}':
			p.pos++
			return obj, nil
		}
		return nil, errUnexpectedToken
	}
}

// parseArray parses an array.
func (p *jsonParser) parseArray() (Value, error) {
	p.pos++ // consume [
	arr := &Arr{}
	p.skipSpace()
	if p.pos < len(p.src) && p.src[p.pos] == ']' {
		p.pos++
		return arr, nil
	}
	for {
		p.skipSpace()
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		arr.Items = append(arr.Items, v)
		p.skipSpace()
		if p.pos >= len(p.src) {
			return nil, errUnexpectedToken
		}
		switch p.src[p.pos] {
		case ',':
			p.pos++
			continue
		case ']':
			p.pos++
			return arr, nil
		}
		return nil, errUnexpectedToken
	}
}

// parseString parses a JSON string.
func (p *jsonParser) parseString() (string, error) {
	p.pos++ // consume "
	var units []uint16
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch {
		case c == '"':
			p.pos++
			return unitsToStr(units), nil
		case c == '\\':
			p.pos++
			if p.pos >= len(p.src) {
				return "", errUnexpectedToken
			}
			switch p.src[p.pos] {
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
				if p.pos+4 >= len(p.src) {
					return "", errUnexpectedToken
				}
				v := 0
				for i := 1; i <= 4; i++ {
					d := hexVal(p.src[p.pos+i])
					if d < 0 {
						return "", errUnexpectedToken
					}
					v = v*16 + d
				}
				units = append(units, uint16(v))
				p.pos += 4
			default:
				return "", errUnexpectedToken
			}
			p.pos++
		case c < 0x20:
			return "", errUnexpectedToken
		default:
			if c >= 0x10000 {
				cp := c - 0x10000
				units = append(units, uint16(0xD800+(cp>>10)), uint16(0xDC00+(cp&0x3FF)))
				p.pos++
				continue
			}
			units = append(units, uint16(c))
			p.pos++
		}
	}
	return "", errUnexpectedToken
}

// parseNumber parses a JSON number.
func (p *jsonParser) parseNumber() (Value, error) {
	start := p.pos
	if p.pos < len(p.src) && p.src[p.pos] == '-' {
		p.pos++
	}
	digits := 0
	for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
		p.pos++
		digits++
	}
	if digits == 0 {
		return nil, errUnexpectedToken
	}
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		p.pos++
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	}
	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
			p.pos++
		}
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	}
	f, err := strconv.ParseFloat(string(p.src[start:p.pos]), 64)
	if err != nil {
		return nil, errUnexpectedToken
	}
	return Num(f), nil
}
