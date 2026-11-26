package jinja

import (
	"math/big"
	"strings"
)

// literalEval implements ast.literal_eval on a Python expression
// string.  It reports false where the original raises ValueError,
// SyntaxError or MemoryError.
func literalEval(src string) (Value, bool) {
	p := &litParser{s: src}
	p.ws()
	v, ok := p.expr()
	if !ok {
		return nil, false
	}
	p.ws()
	if p.i != len(p.s) {
		return nil, false
	}
	return v, true
}

type litParser struct {
	s string
	i int
}

func (p *litParser) ws() {
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == ' ' || c == '\t' || c == '\f' {
			p.i++
			continue
		}
		break
	}
}

// expr parses the top level: a value with optional unary signs and
// additive chains over numeric values, like _convert does.
func (p *litParser) expr() (Value, bool) {
	p.ws()
	neg := false
	signed := true
	for p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
		if p.s[p.i] == '-' {
			neg = !neg
		}
		p.i++
		p.ws()
		signed = true
	}
	v, ok := p.atom()
	if !ok {
		return nil, false
	}
	if signed {
		// the operand of a sign must be a plain number
		n, isNum := litNumber(v)
		if !isNum {
			return nil, false
		}
		v = n
		if neg {
			v = litNeg(v)
		}
	}
	for {
		p.ws()
		if p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
			op := p.s[p.i]
			p.i++
			p.ws()
			innerNeg := false
			for p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
				if p.s[p.i] == '-' {
					innerNeg = !innerNeg
				}
				p.i++
				p.ws()
			}
			rhs, ok2 := p.atom()
			if !ok2 {
				return nil, false
			}
			if innerNeg {
				n, isNum := litNumber(rhs)
				if !isNum {
					return nil, false
				}
				rhs = litNeg(n)
			}
			ln, lok := litNumber(v)
			rn, rok := litNumber(rhs)
			if !lok || !rok {
				return nil, false
			}
			if op == '+' {
				v = litAdd(ln, rn)
			} else {
				v = litSub(ln, rn)
			}
			continue
		}
		return v, true
	}
}

// atom parses one literal atom.
func (p *litParser) atom() (Value, bool) {
	p.ws()
	if p.i >= len(p.s) {
		return nil, false
	}
	switch c := p.s[p.i]; {
	case c == '(':
		return p.tupleOrParen()
	case c == '[':
		return p.listLit()
	case c == '{':
		return p.setOrDict()
	case c == '"' || c == '\'':
		return p.strLit(false)
	case c == 'r' || c == 'R':
		if p.i+1 < len(p.s) && (p.s[p.i+1] == '"' || p.s[p.i+1] == '\'') {
			return p.strLit(true)
		}
		return p.nameLit()
	case c == 'b' || c == 'B':
		if p.i+1 < len(p.s) && (p.s[p.i+1] == '"' || p.s[p.i+1] == '\'') {
			return p.bytesLit()
		}
		return p.nameLit()
	case c == 'u' || c == 'U':
		if p.i+1 < len(p.s) && (p.s[p.i+1] == '"' || p.s[p.i+1] == '\'') {
			return p.strLit(false)
		}
		return p.nameLit()
	case c == 'f' || c == 'F':
		return nil, false
	default:
		return p.nameLit()
	}
}

// nameLit parses numbers and the three constant names.
func (p *litParser) nameLit() (Value, bool) {
	start := p.i
	for p.i < len(p.s) {
		c := p.s[p.i]
		if isIdentCont(rune(c)) {
			p.i++
			continue
		}
		break
	}
	if p.i == start {
		// maybe a number starting with a digit
		if p.i < len(p.s) && isDigitRune(rune(p.s[p.i])) {
			return p.numberLit()
		}
		return nil, false
	}
	name := p.s[start:p.i]
	switch name {
	case "True":
		return boolT(true), true
	case "False":
		return boolT(false), true
	case "None":
		return noneV, true
	}
	// not a name: maybe a number like 1j, 0x1f
	if name[0] >= '0' && name[0] <= '9' {
		p.i = start
		return p.numberLit()
	}
	return nil, false
}

// numberLit parses int, float and imaginary literals.
func (p *litParser) numberLit() (Value, bool) {
	start := p.i
	sawDot := false
	sawExp := false
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c >= '0' && c <= '9' {
			p.i++
			continue
		}
		if c == '_' {
			p.i++
			continue
		}
		if (c == 'x' || c == 'X' || c == 'o' || c == 'O' || c == 'b' || c == 'B') &&
			p.s[start] == '0' && p.i == start+1 {
			p.i++
			for p.i < len(p.s) {
				c2 := p.s[p.i]
				if isHexDigitByte(c2) || c2 == '_' {
					p.i++
					continue
				}
				break
			}
			text := p.s[start:p.i]
			v, err := parsePyInt(text, 10)
			if err != nil {
				return nil, false
			}
			return v, true
		}
		if c == '.' && !sawDot && !sawExp {
			sawDot = true
			p.i++
			continue
		}
		if (c == 'e' || c == 'E') && !sawExp {
			sawExp = true
			p.i++
			if p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
				p.i++
			}
			continue
		}
		if c == 'j' || c == 'J' {
			p.i++
			text := p.s[start : p.i-1]
			f, err := parsePyFloat(text)
			if err != nil {
				return nil, false
			}
			return complexT{re: 0, im: f}, true
		}
		break
	}
	text := p.s[start:p.i]
	if text == "" {
		return nil, false
	}
	if sawDot || sawExp {
		f, err := parsePyFloat(text)
		if err != nil {
			return nil, false
		}
		return Float(f), true
	}
	v, err := parsePyInt(text, 10)
	if err != nil {
		return nil, false
	}
	return v, true
}

func isHexDigitByte(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// strLit parses a string literal, possibly concatenated with more.
func (p *litParser) strLit(raw bool) (Value, bool) {
	var b strings.Builder
	for {
		p.ws()
		if p.i >= len(p.s) {
			break
		}
		if p.s[p.i] == 'r' || p.s[p.i] == 'R' || p.s[p.i] == 'u' || p.s[p.i] == 'U' {
			if p.i+1 >= len(p.s) || (p.s[p.i+1] != '"' && p.s[p.i+1] != '\'') {
				break
			}
			p.i++
		}
		if p.i >= len(p.s) || (p.s[p.i] != '"' && p.s[p.i] != '\'') {
			break
		}
		start := p.i
		quote := p.s[p.i : p.i+1]
		triple := false
		if p.i+2 < len(p.s) && p.s[p.i+1] == quote[0] && p.s[p.i+2] == quote[0] {
			triple = true
		}
		if !p.scanString(quote[0], triple) {
			return nil, false
		}
		lit := p.s[start:p.i]
		var text string
		if raw {
			body := lit
			body = strings.TrimPrefix(body, "r")
			body = strings.TrimPrefix(body, "R")
			body = body[1 : len(body)-len(quote)]
			if triple {
				body = body[3 : len(body)-3]
				if strings.HasPrefix(body, quote) {
					body = body[len(quote):]
				}
			}
			text = strings.ReplaceAll(body, "\\"+quote, quote)
		} else {
			s, err := unescapeStringLit(lit, "\n")
			if err != nil {
				return nil, false
			}
			text = s
		}
		b.WriteString(text)
	}
	s := b.String()
	if s == "" && p.i == 0 {
		return nil, false
	}
	return mkStr(s), true
}

// scanString consumes a string literal including its quotes.
func (p *litParser) scanString(quote byte, triple bool) bool {
	p.i++
	if triple {
		p.i += 2
	}
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == '\\' {
			p.i += 2
			continue
		}
		if c == quote {
			if !triple {
				p.i++
				return true
			}
			if p.i+2 < len(p.s) && p.s[p.i+1] == quote && p.s[p.i+2] == quote {
				p.i += 3
				return true
			}
			p.i++
			continue
		}
		if !triple && c == '\n' {
			return false
		}
		p.i++
	}
	return false
}

// bytesLit parses bytes literals.
func (p *litParser) bytesLit() (Value, bool) {
	var parts []byte
	for {
		p.ws()
		if p.i >= len(p.s) || (p.s[p.i] != '"' && p.s[p.i] != '\'') {
			break
		}
		p.i++ // the b prefix
		start := p.i
		quote := p.s[start-1]
		if !p.scanString(quote, false) {
			return nil, false
		}
		lit := p.s[start-1 : p.i]
		s, err := unescapeStringLit(lit, "\n")
		if err != nil {
			return nil, false
		}
		parts = append(parts, s...)
	}
	if len(parts) == 0 {
		return nil, false
	}
	return bytesT{b: string(parts)}, true
}

// tupleOrParen parses (expr), (expr,) and (a, b).
func (p *litParser) tupleOrParen() (Value, bool) {
	p.i++ // (
	var items []Value
	sawComma := false
	for {
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == ')' {
			p.i++
			break
		}
		v, ok := p.expr()
		if !ok {
			return nil, false
		}
		items = append(items, v)
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == ',' {
			sawComma = true
			p.i++
			continue
		}
		if p.i < len(p.s) && p.s[p.i] == ')' {
			p.i++
			break
		}
		return nil, false
	}
	if len(items) == 1 && !sawComma {
		return items[0], true
	}
	return tupleT{items: items}, true
}

// listLit parses [a, b].
func (p *litParser) listLit() (Value, bool) {
	p.i++ // [
	var items []Value
	for {
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == ']' {
			p.i++
			break
		}
		v, ok := p.expr()
		if !ok {
			return nil, false
		}
		items = append(items, v)
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == ',' {
			p.i++
			continue
		}
		if p.i < len(p.s) && p.s[p.i] == ']' {
			p.i++
			break
		}
		return nil, false
	}
	return &listT{items: items}, true
}

// setOrDict parses {1, 2}, {a: 1} and mixed forms.
func (p *litParser) setOrDict() (Value, bool) {
	p.i++ // {
	p.ws()
	if p.i < len(p.s) && p.s[p.i] == '}' {
		p.i++
		return mkDictEmpty(), true
	}
	// detect a dict by a colon before the closing brace
	if p.peekIsDict() {
		var keys []Value
		var vals []Value
		for {
			p.ws()
			if p.i < len(p.s) && p.s[p.i] == '}' {
				p.i++
				break
			}
			k, ok := p.expr()
			if !ok {
				return nil, false
			}
			p.ws()
			if p.i >= len(p.s) || p.s[p.i] != ':' {
				return nil, false
			}
			p.i++
			v, ok2 := p.expr()
			if !ok2 {
				return nil, false
			}
			keys = append(keys, k)
			vals = append(vals, v)
			p.ws()
			if p.i < len(p.s) && p.s[p.i] == ',' {
				p.i++
				continue
			}
			if p.i < len(p.s) && p.s[p.i] == '}' {
				p.i++
				break
			}
			return nil, false
		}
		d := NewDict()
		for i := range keys {
			if err := d.Set(keys[i], vals[i]); err != nil {
				return nil, false
			}
		}
		return d, true
	}
	var items []Value
	for {
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == '}' {
			p.i++
			break
		}
		v, ok := p.expr()
		if !ok {
			return nil, false
		}
		items = append(items, v)
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == ',' {
			p.i++
			continue
		}
		if p.i < len(p.s) && p.s[p.i] == '}' {
			p.i++
			break
		}
		return nil, false
	}
	if len(items) == 0 {
		return nil, false
	}
	d := NewDict()
	for _, it := range items {
		if err := d.Set(it, boolT(true)); err != nil {
			return nil, false
		}
	}
	return setT{items: items}, true
}

// peekIsDict reports whether the brace opens a dict.
func (p *litParser) peekIsDict() bool {
	depth := 0
	for j := p.i; j < len(p.s); j++ {
		c := p.s[j]
		switch c {
		case '(', '[', '{':
			depth++
		case ')', ']':
			depth--
		case '}':
			if depth == 0 {
				return false
			}
			depth--
		case ':':
			if depth == 0 {
				return true
			}
		case '"', '\'':
			q := c
			j++
			for j < len(p.s) && p.s[j] != q {
				if p.s[j] == '\\' {
					j++
				}
				j++
			}
		}
	}
	return false
}

// litNumber reports the numeric value of a literal result.
func litNumber(v Value) (Value, bool) {
	switch x := v.(type) {
	case intT:
		return x, true
	case floatT:
		return x, true
	case boolT:
		return x, true
	case complexT:
		return x, true
	}
	return nil, false
}

func litNeg(v Value) Value {
	switch x := v.(type) {
	case intT:
		return intT{n: new(big.Int).Neg(x.n)}
	case floatT:
		return Float(-float64(x))
	case complexT:
		return complexT{re: -x.re, im: -x.im}
	case boolT:
		return intT{n: new(big.Int).Neg(big.NewInt(b2i(bool(x))))}
	}
	return v
}

func litAdd(a, b Value) Value {
	if c1, ok := a.(complexT); ok {
		if c2, ok2 := b.(complexT); ok2 {
			return complexT{re: c1.re + c2.re, im: c1.im + c2.im}
		}
		if f2, ok2 := b.(floatT); ok2 {
			return complexT{re: c1.re + float64(f2), im: c1.im}
		}
	}
	if f1, ok := a.(floatT); ok {
		if c2, ok2 := b.(complexT); ok2 {
			return complexT{re: float64(f1) + c2.re, im: c2.im}
		}
		if f2, ok2 := b.(floatT); ok2 {
			return Float(float64(f1) + float64(f2))
		}
	}
	if i1, ok := a.(intT); ok {
		if i2, ok2 := b.(intT); ok2 {
			return intT{n: new(big.Int).Add(i1.n, i2.n)}
		}
	}
	return a
}

func litSub(a, b Value) Value {
	if c1, ok := a.(complexT); ok {
		if c2, ok2 := b.(complexT); ok2 {
			return complexT{re: c1.re - c2.re, im: c1.im - c2.im}
		}
		if f2, ok2 := b.(floatT); ok2 {
			return complexT{re: c1.re - float64(f2), im: c1.im}
		}
	}
	if f1, ok := a.(floatT); ok {
		if c2, ok2 := b.(complexT); ok2 {
			return complexT{re: float64(f1) - c2.re, im: -c2.im}
		}
		if f2, ok2 := b.(floatT); ok2 {
			return Float(float64(f1) - float64(f2))
		}
	}
	if i1, ok := a.(intT); ok {
		if i2, ok2 := b.(intT); ok2 {
			return intT{n: new(big.Int).Sub(i1.n, i2.n)}
		}
	}
	return a
}

func mkDictEmpty() Value { return NewDict() }
