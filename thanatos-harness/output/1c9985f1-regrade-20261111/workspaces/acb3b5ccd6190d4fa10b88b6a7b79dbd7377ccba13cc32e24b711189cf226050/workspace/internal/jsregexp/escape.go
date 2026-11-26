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

package jsregexp

import (
	"github.com/validatorjs/validator/internal/jsunicode"
)

// parseEscape parses a backslash escape outside a character class.
// p.pos is on the backslash.
func (p *parser) parseEscape() (node, error) {
	p.pos++ // backslash
	c, ok := p.peek(0)
	if !ok {
		return nil, p.err("\\ at end of pattern")
	}
	switch c {
	case 'd', 'D', 'w', 'W', 's', 'S':
		p.pos++
		return &nClass{set: classEscapeSet(c, p.u, p.i)}, nil
	case 'p', 'P':
		if p.u {
			p.pos++
			set, err := p.parsePropertyEscape(c == 'P')
			if err != nil {
				return nil, err
			}
			return &nClass{set: set}, nil
		}
		return p.identityEscape(c)
	case 'b':
		p.pos++
		return &nAssert{kind: aWordBoundary}, nil
	case 'B':
		p.pos++
		return &nAssert{kind: aNotWordBoundary}, nil
	case 'k':
		p.pos++
		if c2, ok := p.peek(0); ok && c2 == '<' {
			start := p.pos
			p.pos++ // '<'
			name, err := p.parseGroupName()
			if err != nil {
				return nil, err
			}
			n := &nPatch{}
			// The literal text k<name> is what the escape becomes when the
			// pattern turns out to have no named groups at all.
			lit := []uint16{'k', '<'}
			for _, r := range name {
				lit = append(lit, uint16(r))
			}
			lit = append(lit, '>')
			kind := "name"
			if p.u {
				// In u mode a named reference is always a reference.
				kind = "uref"
				lit = nil
			}
			p.pending = append(p.pending, pending{kind: kind, node: n, name: name, lit: lit, pos: start})
			return n, nil
		}
		if p.u {
			return nil, p.err("Invalid named reference")
		}
		// Without named groups \k is the character k; with them it is an
		// error. The decision waits for the whole pattern.
		n := &nPatch{}
		p.pending = append(p.pending, pending{kind: "bareK", node: n, pos: p.pos - 1})
		return n, nil
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return p.parseDecimalEscape()
	case '0':
		p.pos++
		if c2, ok := p.peek(0); ok && c2 >= '0' && c2 <= '9' {
			if p.u {
				return nil, p.err("Invalid decimal escape")
			}
			// A legacy octal escape: \0 followed by up to two octal digits.
			return p.legacyOctal(p.pos - 1), nil
		}
		return p.charOrClass(0), nil
	case 'x':
		p.pos++
		v, ok := p.readHex(2)
		if !ok {
			if p.u {
				return nil, p.err("Invalid escape")
			}
			return &nChar{cp: 'x'}, nil
		}
		return p.charOrClass(v), nil
	case 'u':
		return p.parseUnicodeEscape()
	case 'c':
		p.pos++
		if c2, ok := p.peek(0); ok && isLetter(c2) {
			p.pos++
			return p.charOrClass(uint32(c2 & 0x1F)), nil
		}
		if p.u {
			return nil, p.err("Invalid Unicode escape")
		}
		// Annex B: \c followed by anything else leaves the characters \ and
		// c in the pattern; the next character is read again.
		return p.litSeq([]uint16{'\\', 'c'}), nil
	case 'n', 't', 'v', 'f', 'r':
		p.pos++
		return p.charOrClass(controlEscapeValue(c)), nil
	default:
		return p.identityEscape(c)
	}
}

// legacyOctal reads a legacy octal escape whose first digit is at pos.
func (p *parser) legacyOctal(pos int) node {
	v := uint16(0)
	i := pos
	digits := 0
	for i < len(p.pat) && digits < 3 {
		d := p.pat[i]
		if d < '0' || d > '7' {
			break
		}
		nv := v*8 + (d - '0')
		if nv > 0xFF {
			break
		}
		v = nv
		i++
		digits++
	}
	p.pos = i
	return p.literalUnit(v)
}

func isLetter(c uint16) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func controlEscapeValue(c uint16) uint32 {
	switch c {
	case 'n':
		return '\n'
	case 't':
		return '\t'
	case 'v':
		return 0x0B
	case 'f':
		return '\f'
	case 'r':
		return '\r'
	}
	return uint32(c)
}

// charOrClass returns the node for a single matched character, expanding the
// case class when the i flag is set.
func (p *parser) charOrClass(cp uint32) node {
	if p.i {
		if p.u {
			if cls := jsunicode.CaseClassU(rune(cp)); cls != nil {
				return &nClass{set: newSetFromRunes(cls)}
			}
		} else if cls := jsunicode.CaseClassN(rune(cp)); cls != nil {
			return &nClass{set: newSetFromRunes(cls)}
		}
	}
	if !p.u {
		return p.literalUnit(uint16(cp))
	}
	return &nChar{cp: cp}
}

// identityEscape handles the escapes that match themselves outside a class.
func (p *parser) identityEscape(c uint16) (node, error) {
	if p.u {
		// In u mode only syntax characters and / may be identity-escaped.
		switch c {
		case '^', '$', '\\', '.', '*', '+', '?', '(', ')', '[', ']', '{', '}', '|', '/':
			p.pos++
			return p.charOrClass(uint32(c)), nil
		}
		return nil, p.err("Invalid escape")
	}
	// Annex B: the backslash is dropped and the character is matched as is.
	p.pos++
	return p.literalUnit(c), nil
}

// parseDecimalEscape parses a digit escape outside a class. Whether the digits
// name a group can depend on groups still to come, so the node is decided
// after parsing.
func (p *parser) parseDecimalEscape() (node, error) {
	start := p.pos
	num, ok := p.readDecimal()
	if !ok {
		return nil, p.err("Invalid escape")
	}
	n := &nPatch{}
	p.pending = append(p.pending, pending{kind: "decimal", node: n, num: num, pos: start})
	return n, nil
}

// readHex reads n hexadecimal digits.
func (p *parser) readHex(n int) (uint32, bool) {
	start := p.pos
	var v uint32
	for i := 0; i < n; i++ {
		c, ok := p.peek(i)
		if !ok {
			p.pos = start
			return 0, false
		}
		d := hexDigit(c)
		if d < 0 {
			p.pos = start
			return 0, false
		}
		v = v<<4 | uint32(d)
	}
	p.pos += n
	return v, true
}

func hexDigit(c uint16) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

// parseUnicodeEscape parses \uXXXX or, in u mode, \u{X...}. p.pos is on the
// 'u'.
func (p *parser) parseUnicodeEscape() (node, error) {
	c2, ok := p.peek(1)
	if !ok {
		p.pos++ // the 'u' becomes a literal
		if p.u {
			return nil, p.err("Invalid Unicode escape")
		}
		return &nChar{cp: 'u'}, nil
	}
	if c2 == '{' && p.u {
		p.pos += 2 // 'u' and '{'
		v, digits := p.readHexRun()
		if digits == 0 || v > 0x10FFFF {
			return nil, p.err("Invalid Unicode escape")
		}
		if c3, ok := p.peek(0); !ok || c3 != '}' {
			return nil, p.err("Invalid Unicode escape")
		}
		p.pos++
		return p.charOrClass(v), nil
	}
	p.pos++ // the 'u'
	v, ok2 := p.readHex(4)
	if !ok2 {
		// Annex B: the 'u' is literal and the digits remain in the pattern.
		if p.u {
			return nil, p.err("Invalid Unicode escape")
		}
		return &nChar{cp: 'u'}, nil
	}
	return p.unicodeCharOrPair(v)
}

// readHexRun reads a run of hexadecimal digits.
func (p *parser) readHexRun() (uint32, int) {
	var v uint32
	n := 0
	for {
		c, ok := p.peek(0)
		if !ok || hexDigit(c) < 0 || v > 0x10FFFF {
			break
		}
		v = v<<4 | uint32(hexDigit(c))
		p.pos++
		n++
	}
	return v, n
}

// unicodeCharOrPair handles a code unit read from a \uXXXX escape: in u mode a
// lead surrogate escape followed by a trail surrogate escape forms one code
// point.
func (p *parser) unicodeCharOrPair(v uint32) (node, error) {
	if p.u && v >= 0xD800 && v <= 0xDBFF {
		if c2, ok := p.peek(0); ok && c2 == '\\' {
			if c3, ok := p.peek(1); ok && c3 == 'u' {
				save := p.pos
				p.pos += 2
				v2, ok2 := p.readHex(4)
				if ok2 && v2 >= 0xDC00 && v2 <= 0xDFFF {
					cp := 0x10000 + (v-0xD800)<<10 + (v2 - 0xDC00)
					return p.charOrClass(cp), nil
				}
				p.pos = save
			}
		}
	}
	return p.charOrClass(v), nil
}

// parsePropertyEscapeMsg parses a property escape, reporting the given message
// for a name the dialect does not accept. Inside a character class the runtime
// words the error differently.
func (p *parser) parsePropertyEscapeMsg(neg bool, msg string) (*charSet, error) {
	s, err := p.parsePropertyEscape(neg)
	if err != nil {
		return nil, p.err(msg)
	}
	return s, nil
}

// parsePropertyEscape parses the {Name} or {Key=Value} body of \p or \P,
// complementing the set when neg is set.
func (p *parser) parsePropertyEscape(neg bool) (*charSet, error) {
	c, ok := p.peek(0)
	if !ok {
		return nil, p.err("Invalid property name")
	}
	if c != '{' {
		// V8 requires the brace form; \pL is rejected.
		return nil, p.err("Invalid property name")
	}
	p.pos++
	name, e := p.readPropertyBody()
	if e != nil {
		return nil, e
	}
	if len(name) == 0 {
		return nil, p.err("Invalid property name")
	}
	var s *charSet
	found := false
	for i := 0; i < len(name); i++ {
		if name[i] == '=' {
			r, ok := propertySet(name[:i], name[i+1:])
			if !ok {
				return nil, p.err("Invalid property name")
			}
			s = setFromRanges(r)
			found = true
			break
		}
	}
	if !found {
		r, ok := jsunicode.BinaryProperty(name)
		if !ok {
			r, ok = jsunicode.GCValue(name)
			if !ok {
				return nil, p.err("Invalid property name")
			}
		}
		s = setFromRanges(r)
	}
	if neg {
		s.negate()
	}
	return s, nil
}

func (p *parser) readPropertyBody() (string, error) {
	var b []byte
	for {
		c, ok := p.peek(0)
		if !ok {
			return "", p.err("Invalid property name")
		}
		if c == '}' {
			p.pos++
			return string(b), nil
		}
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '=' {
			b = append(b, byte(c))
			p.pos++
			continue
		}
		return "", p.err("Invalid property name")
	}
}

func propertySet(key, val string) (jsunicode.RangeList, bool) {
	switch key {
	case "General_Category", "gc":
		return jsunicode.GCValue(val)
	case "Script", "sc":
		return jsunicode.ScriptValue(val)
	case "Script_Extensions", "scx":
		return jsunicode.ScriptExtensionsValue(val)
	}
	return nil, false
}
