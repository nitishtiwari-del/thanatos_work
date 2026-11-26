package jsonata

import (
	"errors"
	"strings"
	"unicode/utf16"
)

// JSON input is read with JavaScript's JSON.parse and results are printed
// with JSON.stringify, so both are reimplemented here with JavaScript's
// semantics: numbers are doubles (including Infinity for huge literals),
// object properties keep their insertion order except that array index keys
// come first, unpaired surrogates are preserved, and serialisation drops
// undefined values and nulls out non-finite numbers.

// maxJSONDepth bounds the nesting that the parser accepts. The host
// runtimes parse deeply nested documents without trouble, so the limit is
// set high enough to be irrelevant in practice.
const maxJSONDepth = 100000

// errNotSerializable stands in for the TypeError that JSON.stringify throws
// when it is given a value that it cannot serialise.
var errNotSerializable = errors.New("jsonata: value is not serialisable")

// errCyclicValue stands in for the TypeError that JSON.stringify throws when
// it meets a cyclic structure.
var errCyclicValue = errors.New("jsonata: cyclic value")

// jsonParse parses text as JSON.parse does. It returns the undefined value
// and false when the text is not valid JSON.
func jsonParse(text string) (Value, bool) {
	p := &jsonParser{src: toUnits(text)}
	p.skipWS()
	v, ok := p.parseValue(0)
	if !ok {
		return Undefined(), false
	}
	p.skipWS()
	if p.pos != len(p.src) {
		return Undefined(), false
	}
	return v, true
}

type jsonParser struct {
	src []rune
	pos int
}

func (p *jsonParser) skipWS() {
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

func (p *jsonParser) parseValue(depth int) (Value, bool) {
	if depth > maxJSONDepth {
		return Undefined(), false
	}
	if p.pos >= len(p.src) {
		return Undefined(), false
	}
	switch p.src[p.pos] {
	case '{':
		return p.parseObject(depth)
	case '[':
		return p.parseArray(depth)
	case '"':
		return p.parseString()
	case 't':
		return p.parseKeyword("true", Bool(true))
	case 'f':
		return p.parseKeyword("false", Bool(false))
	case 'n':
		return p.parseKeyword("null", Null())
	default:
		return p.parseNumber()
	}
}

// parseKeyword matches one of the JSON keywords at the current position.
func (p *jsonParser) parseKeyword(word string, v Value) (Value, bool) {
	for i, r := range word {
		if p.pos+i >= len(p.src) || p.src[p.pos+i] != r {
			return Undefined(), false
		}
	}
	p.pos += len(word)
	return v, true
}

func (p *jsonParser) parseObject(depth int) (Value, bool) {
	p.pos++ // consume '{'
	o := NewObject()
	p.skipWS()
	if p.pos < len(p.src) && p.src[p.pos] == '}' {
		p.pos++
		return Obj(o), true
	}
	for {
		p.skipWS()
		if p.pos >= len(p.src) || p.src[p.pos] != '"' {
			return Undefined(), false
		}
		k, ok := p.parseString()
		if !ok {
			return Undefined(), false
		}
		p.skipWS()
		if p.pos >= len(p.src) || p.src[p.pos] != ':' {
			return Undefined(), false
		}
		p.pos++
		p.skipWS()
		v, ok := p.parseValue(depth + 1)
		if !ok {
			return Undefined(), false
		}
		o.Set(k.S, v)
		p.skipWS()
		if p.pos >= len(p.src) {
			return Undefined(), false
		}
		switch p.src[p.pos] {
		case ',':
			p.pos++
		case '}':
			p.pos++
			return Obj(o), true
		default:
			return Undefined(), false
		}
	}
}

func (p *jsonParser) parseArray(depth int) (Value, bool) {
	p.pos++ // consume '['
	a := &Array{}
	p.skipWS()
	if p.pos < len(p.src) && p.src[p.pos] == ']' {
		p.pos++
		return Arr(a), true
	}
	for {
		p.skipWS()
		v, ok := p.parseValue(depth + 1)
		if !ok {
			return Undefined(), false
		}
		a.Items = append(a.Items, v)
		p.skipWS()
		if p.pos >= len(p.src) {
			return Undefined(), false
		}
		switch p.src[p.pos] {
		case ',':
			p.pos++
		case ']':
			p.pos++
			return Arr(a), true
		default:
			return Undefined(), false
		}
	}
}

// parseString reads a JSON string literal. Unpaired surrogates in \u escapes
// are allowed, as they are in JavaScript.
func (p *jsonParser) parseString() (Value, bool) {
	p.pos++ // consume '"'
	var units []rune
	for {
		if p.pos >= len(p.src) {
			return Undefined(), false
		}
		c := p.src[p.pos]
		switch c {
		case '"':
			p.pos++
			return Str(unitsToString(units)), true
		case '\\':
			p.pos++
			if p.pos >= len(p.src) {
				return Undefined(), false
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
					return Undefined(), false
				}
				cp, ok := hex4(unitsToString(p.src[p.pos+1 : p.pos+5]))
				if !ok {
					return Undefined(), false
				}
				units = append(units, rune(cp))
				p.pos += 4
			default:
				return Undefined(), false
			}
			p.pos++
		default:
			if c < 0x20 {
				return Undefined(), false
			}
			units = append(units, c)
			p.pos++
		}
	}
}

func hex4(s string) (int, bool) {
	v := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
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
		v = v*16 + d
	}
	return v, true
}

func (p *jsonParser) parseNumber() (Value, bool) {
	start := p.pos
	if p.pos < len(p.src) && p.src[p.pos] == '-' {
		p.pos++
	}
	if p.pos >= len(p.src) {
		return Undefined(), false
	}
	switch p.src[p.pos] {
	case '0':
		p.pos++
	default:
		if p.src[p.pos] >= '1' && p.src[p.pos] <= '9' {
			for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
				p.pos++
			}
		} else {
			return Undefined(), false
		}
	}
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		p.pos++
		if p.pos >= len(p.src) || p.src[p.pos] < '0' || p.src[p.pos] > '9' {
			return Undefined(), false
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
			return Undefined(), false
		}
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	}
	text := unitsToString(p.src[start:p.pos])
	v, ok := jsParseNumberString(text)
	if !ok {
		return Undefined(), false
	}
	return Num(v), true
}

// stringifyMode selects how values are replaced while serialising.
type stringifyMode int

const (
	// plainStringify matches JSON.stringify with no replacer. Function values
	// are omitted (or nulled inside arrays) and a regular expression
	// serialises as an empty object.
	plainStringify stringifyMode = iota
	// resultStringify matches the command line output: functions print as
	// empty strings and members named "stack" are dropped.
	resultStringify
	// languageStringify matches $string(): non-integer numbers are rounded to
	// 15 significant digits and functions print as empty strings.
	languageStringify
)

// jsonStringify serialises a value as JSON.stringify does. The second result
// is false when JSON.stringify would have returned undefined (or nothing at
// all), and the error is non-nil when the value is cyclic or otherwise
// unserialisable.
func jsonStringify(v Value, mode stringifyMode, indent int) (string, bool, error) {
	w := &jsonWriter{indent: strings.Repeat(" ", indent)}
	r, drop, err := replaceValue(mode, "", v)
	if err != nil {
		return "", false, err
	}
	if drop {
		return "", false, nil
	}
	if err := w.write(r, mode, 0, ""); err != nil {
		return "", false, err
	}
	return w.sb.String(), true, nil
}

// ParseJSON parses text as JSON.parse does. The bool result reports whether
// the text is valid JSON.
func ParseJSON(text string) (Value, bool) {
	return jsonParse(text)
}

// Stringify serialises a value the way the command line prints a result:
// JSON.stringify with a replacer that writes function values as empty strings
// and leaves out members named "stack". The bool result is false when the
// value would be left out altogether, and the error is non-nil when the value
// is cyclic or otherwise unserialisable.
func Stringify(v Value) (string, bool, error) {
	return jsonStringify(v, resultStringify, 0)
}

// StringifyPretty serialises a value with each level indented, the way
// JSON.stringify does with a space argument. It applies the same replacements
// as Stringify.
func StringifyPretty(v Value, indent int) (string, bool, error) {
	return jsonStringify(v, resultStringify, indent)
}

// LanguageStringify serialises a value the way $string() does.
func LanguageStringify(v Value, indent int) (string, bool, error) {
	return jsonStringify(v, languageStringify, indent)
}

// replaceValue applies the replacement rules for one value. A true result
// means that the value is left out of the output altogether.
func replaceValue(mode stringifyMode, key string, v Value) (Value, bool, error) {
	switch mode {
	case resultStringify:
		if key == "stack" {
			return Value{}, true, nil
		}
		if v.IsFunction() {
			return Str(""), false, nil
		}
	case languageStringify:
		if v.Kind == KindNumber {
			if isNaN(v.N) || isInf(v.N) {
				// $string() runs every number it serialises through
				// isNumeric(), which rejects non-finite values with a D1001
				// error.
				return Value{}, false, &Error{Code: "D1001", Value: v}
			}
			return Num(jsToPrecision15(v.N)), false, nil
		}
		if v.IsFunction() {
			return Str(""), false, nil
		}
	}
	return v, false, nil
}

type jsonWriter struct {
	sb      strings.Builder
	indent  string
	visited map[interface{}]bool
}

func (w *jsonWriter) newline(level int) {
	if w.indent == "" {
		return
	}
	w.sb.WriteByte('\n')
	w.sb.WriteString(strings.Repeat(w.indent, level))
}

func (w *jsonWriter) write(v Value, mode stringifyMode, level int, key string) error {
	if err := w.checkCycle(v); err != nil {
		return err
	}
	switch v.Kind {
	case KindUndefined, KindFunc:
		// Undefined values are written as null inside arrays; within objects
		// the caller omits them. Functions never get here in the modes that
		// replace them, and plain JSON.stringify omits them too.
		w.sb.WriteString("null")
	case KindNull:
		w.sb.WriteString("null")
	case KindBool:
		if v.B {
			w.sb.WriteString("true")
		} else {
			w.sb.WriteString("false")
		}
	case KindNumber:
		if isNaN(v.N) || isInf(v.N) {
			w.sb.WriteString("null")
		} else {
			w.sb.WriteString(jsNumberToString(v.N))
		}
	case KindString:
		w.writeString(v.S)
	case KindRegex:
		// A RegExp object has no enumerable properties, so JSON.stringify
		// prints it as an empty object (the replacing modes turn it into an
		// empty string before it gets here).
		w.sb.WriteString("{}")
	case KindArray:
		if len(v.A.Items) == 0 {
			w.sb.WriteString("[]")
			return nil
		}
		w.sb.WriteByte('[')
		for i, item := range v.A.Items {
			if i > 0 {
				w.sb.WriteByte(',')
			}
			w.newline(level + 1)
			if err := w.writeMember(item, mode, level+1, itoa(i)); err != nil {
				return err
			}
		}
		w.newline(level)
		w.sb.WriteByte(']')
	case KindObject:
		if v.O.Len() == 0 {
			w.sb.WriteString("{}")
			return nil
		}
		w.sb.WriteByte('{')
		first := true
		for _, k := range v.O.Keys() {
			item := v.O.Get(k)
			r, drop, err := replaceValue(mode, k, item)
			if err != nil {
				return err
			}
			if drop || r.IsUndefined() || r.Kind == KindFunc {
				continue
			}
			if !first {
				w.sb.WriteByte(',')
			}
			first = false
			w.newline(level + 1)
			w.writeString(k)
			w.sb.WriteByte(':')
			if w.indent != "" {
				w.sb.WriteByte(' ')
			}
			if err := w.write(r, mode, level+1, k); err != nil {
				return err
			}
		}
		w.newline(level)
		w.sb.WriteByte('}')
	}
	return nil
}

// writeMember writes one array element, which keeps undefined values as null.
func (w *jsonWriter) writeMember(v Value, mode stringifyMode, level int, key string) error {
	r, drop, err := replaceValue(mode, key, v)
	if err != nil {
		return err
	}
	if drop {
		r = Undefined()
	}
	return w.write(r, mode, level, key)
}

func (w *jsonWriter) checkCycle(v Value) error {
	var id interface{}
	switch v.Kind {
	case KindArray:
		id = v.A
	case KindObject:
		id = v.O
	default:
		return nil
	}
	if w.visited == nil {
		w.visited = make(map[interface{}]bool)
	}
	if w.visited[id] {
		return errCyclicValue
	}
	w.visited[id] = true
	defer delete(w.visited, id)
	return nil
}

// writeString escapes a string the way JSON.stringify does: the two quotes
// and the backslash, the named control escapes, other control characters as
// \u00xx, and unpaired surrogate halves (paired ones are written as the
// character they form).
func (w *jsonWriter) writeString(s string) {
	w.sb.WriteByte('"')
	for _, r := range codePoints(s) {
		switch r {
		case '"':
			w.sb.WriteString("\\\"")
		case '\\':
			w.sb.WriteString("\\\\")
		case '\b':
			w.sb.WriteString("\\b")
		case '\f':
			w.sb.WriteString("\\f")
		case '\n':
			w.sb.WriteString("\\n")
		case '\r':
			w.sb.WriteString("\\r")
		case '\t':
			w.sb.WriteString("\\t")
		default:
			if r < 0x20 || utf16.IsSurrogate(rune(r)) {
				w.sb.WriteString("\\u")
				w.sb.WriteString(hexUnit(r))
			} else {
				w.sb.WriteString(encodeWTF8(r))
			}
		}
	}
	w.sb.WriteByte('"')
}

func hexUnit(u rune) string {
	const digits = "0123456789abcdef"
	return string([]byte{
		digits[(u>>12)&0xF],
		digits[(u>>8)&0xF],
		digits[(u>>4)&0xF],
		digits[u&0xF],
	})
}
