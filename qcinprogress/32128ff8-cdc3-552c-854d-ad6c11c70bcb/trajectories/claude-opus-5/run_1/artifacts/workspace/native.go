package jinja

import (
	"math/big"
	"strings"
)

// nativeConcat mirrors jinja2.nativetypes.native_concat.
func nativeConcat(values []Value) (Value, error) {
	if len(values) == 0 {
		return None(), nil
	}
	if len(values) == 1 {
		s, ok := values[0].(strVal)
		if !ok {
			return values[0], nil
		}
		if v, ok := literalEval(s.s); ok {
			return v, nil
		}
		// The original value is returned, so a Markup stays a Markup.
		return values[0], nil
	}
	var b strings.Builder
	for _, v := range values {
		s, err := ToString(v)
		if err != nil {
			return nil, err
		}
		b.WriteString(s)
	}
	raw := b.String()
	if v, ok := literalEval(raw); ok {
		return v, nil
	}
	return Str(raw), nil
}

// literalEval implements ast.literal_eval for the literals a template can produce.
func literalEval(s string) (Value, bool) {
	// ``ast.parse`` in eval mode rejects leading indentation.
	if strings.HasPrefix(s, " ") || strings.HasPrefix(s, "\t") {
		return nil, false
	}
	p := &litParser{src: s}
	p.skipSpace()
	v, ok := p.parseValue()
	if !ok {
		return nil, false
	}
	p.skipSpace()
	if p.pos != len(p.src) {
		return nil, false
	}
	return v, true
}

type litParser struct {
	src string
	pos int
}

func (p *litParser) skipSpace() {
	for p.pos < len(p.src) && isSpaceByte(p.src[p.pos]) {
		p.pos++
	}
}

func (p *litParser) peek() byte {
	if p.pos < len(p.src) {
		return p.src[p.pos]
	}
	return 0
}

func (p *litParser) parseValue() (Value, bool) {
	p.skipSpace()
	if p.pos >= len(p.src) {
		return nil, false
	}
	c := p.src[p.pos]
	switch {
	case c == '-' || c == '+':
		p.pos++
		p.skipSpace()
		v, ok := p.parseValue()
		if !ok || !isNumber(v) {
			return nil, false
		}
		if c == '-' {
			nv, err := unaryNeg(v)
			if err != nil {
				return nil, false
			}
			return nv, true
		}
		return v, true
	case c == '\'' || c == '"':
		return p.parseString()
	case c == '(':
		items, ok := p.parseSeq(')')
		if !ok {
			return nil, false
		}
		return newTuple(items), true
	case c == '[':
		items, ok := p.parseSeq(']')
		if !ok {
			return nil, false
		}
		return newList(items), true
	case c == '{':
		return p.parseDictOrSet()
	case isDigitByte(c) || c == '.':
		return p.parseNumber()
	}
	if end, ok := matchName(p.src, p.pos); ok {
		word := p.src[p.pos:end]
		p.pos = end
		switch word {
		case "True":
			return Bool(true), true
		case "False":
			return Bool(false), true
		case "None":
			return None(), true
		}
		return nil, false
	}
	return nil, false
}

func (p *litParser) parseSeq(close byte) ([]Value, bool) {
	p.pos++ // opening bracket
	var items []Value
	for {
		p.skipSpace()
		if p.peek() == close {
			p.pos++
			return items, true
		}
		v, ok := p.parseValue()
		if !ok {
			return nil, false
		}
		items = append(items, v)
		p.skipSpace()
		if p.peek() == ',' {
			p.pos++
			continue
		}
		if p.peek() == close {
			p.pos++
			return items, true
		}
		return nil, false
	}
}

func (p *litParser) parseDictOrSet() (Value, bool) {
	start := p.pos
	p.pos++
	p.skipSpace()
	if p.peek() == '}' {
		p.pos++
		return NewDict(), true
	}
	d := NewDict()
	for {
		p.skipSpace()
		k, ok := p.parseValue()
		if !ok {
			return nil, false
		}
		p.skipSpace()
		if p.peek() != ':' {
			// a set literal; templates rarely produce these
			p.pos = start
			return nil, false
		}
		p.pos++
		v, ok := p.parseValue()
		if !ok {
			return nil, false
		}
		if err := d.Set(k, v); err != nil {
			return nil, false
		}
		p.skipSpace()
		if p.peek() == ',' {
			p.pos++
			p.skipSpace()
			if p.peek() == '}' {
				p.pos++
				return d, true
			}
			continue
		}
		if p.peek() == '}' {
			p.pos++
			return d, true
		}
		return nil, false
	}
}

func (p *litParser) parseString() (Value, bool) {
	end, ok := matchString(p.src, p.pos)
	if !ok {
		return nil, false
	}
	inner := p.src[p.pos+1 : end-1]
	s, err := unescapeStringLiteral(inner)
	if err != nil {
		return nil, false
	}
	p.pos = end
	return Str(s), true
}

func (p *litParser) parseNumber() (Value, bool) {
	if end, ok := matchFloat(p.src, p.pos); ok {
		text := strings.ReplaceAll(p.src[p.pos:end], "_", "")
		f, ok := parseFloatString(text)
		if !ok {
			return nil, false
		}
		p.pos = end
		return Float(f), true
	}
	if end, ok := matchInteger(p.src, p.pos); ok {
		text := strings.ReplaceAll(p.src[p.pos:end], "_", "")
		base := 10
		lower := strings.ToLower(text)
		switch {
		case strings.HasPrefix(lower, "0b"):
			base, text = 2, text[2:]
		case strings.HasPrefix(lower, "0o"):
			base, text = 8, text[2:]
		case strings.HasPrefix(lower, "0x"):
			base, text = 16, text[2:]
		}
		i, ok := new(big.Int).SetString(text, base)
		if !ok {
			return nil, false
		}
		p.pos = end
		return bigOf(i), true
	}
	return nil, false
}
