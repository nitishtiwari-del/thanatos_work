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
	"sort"

	"github.com/validatorjs/validator/internal/jsunicode"
)

// charSet is a set of code points (or code units in non-u mode) as merged
// ranges. maxUni selects the universe: 0x10FFFF in u mode, 0xFFFF otherwise.
type charSet struct {
	ranges [][2]uint32
	maxUni uint32
}

func newSetFromRunes(rs []rune) *charSet {
	s := &charSet{maxUni: 0x10FFFF}
	for _, r := range rs {
		s.addRange(uint32(r), uint32(r))
	}
	return s
}

func setFromRanges(r jsunicode.RangeList) *charSet {
	s := &charSet{maxUni: 0x10FFFF}
	for _, rg := range r {
		s.addRange(rg[0], rg[1])
	}
	return s
}

func (s *charSet) addRange(lo, hi uint32) {
	s.ranges = append(s.ranges, [2]uint32{lo, hi})
}

// finish sorts and merges the ranges.
func (s *charSet) finish() {
	if len(s.ranges) == 0 {
		return
	}
	sort.Slice(s.ranges, func(i, j int) bool {
		if s.ranges[i][0] != s.ranges[j][0] {
			return s.ranges[i][0] < s.ranges[j][0]
		}
		return s.ranges[i][1] < s.ranges[j][1]
	})
	out := s.ranges[:1]
	for _, r := range s.ranges[1:] {
		last := &out[len(out)-1]
		if r[0] <= last[1]+1 {
			if r[1] > last[1] {
				last[1] = r[1]
			}
			continue
		}
		out = append(out, r)
	}
	s.ranges = out
}

func (s *charSet) contains(cp uint32) bool {
	i := sort.Search(len(s.ranges), func(i int) bool { return s.ranges[i][1] >= cp })
	return i < len(s.ranges) && s.ranges[i][0] <= cp
}

// negate complements the set over its universe.
func (s *charSet) negate() {
	s.finish()
	if len(s.ranges) == 0 {
		s.ranges = [][2]uint32{{0, s.maxUni}}
		return
	}
	var out [][2]uint32
	next := uint32(0)
	for _, r := range s.ranges {
		if r[0] > next {
			out = append(out, [2]uint32{next, r[0] - 1})
		}
		if r[1]+1 > next {
			next = r[1] + 1
		}
	}
	if next <= s.maxUni {
		out = append(out, [2]uint32{next, s.maxUni})
	}
	s.ranges = out
}

// expandCase adds the case equivalence members of every code point in the set.
func (s *charSet) expandCase(u bool) {
	s.finish()
	var extra [][2]uint32
	sorted := jsunicode.CaseClassSortedU()
	if !u {
		sorted = jsunicode.CaseClassSortedN()
	}
	for _, r := range s.ranges {
		i := sort.Search(len(sorted), func(i int) bool { return sorted[i] >= rune(r[0]) })
		for ; i < len(sorted) && sorted[i] <= rune(r[1]); i++ {
			cp := sorted[i]
			var cls []rune
			if u {
				cls = jsunicode.CaseClassU(cp)
			} else {
				cls = jsunicode.CaseClassN(cp)
			}
			for _, m := range cls {
				if m < rune(r[0]) || m > rune(r[1]) {
					extra = append(extra, [2]uint32{uint32(m), uint32(m)})
				}
			}
		}
	}
	s.ranges = append(s.ranges, extra...)
	s.finish()
}

// classEscapeSet returns the set of \d, \D, \w, \W, \s or \S. In u mode with
// the i flag the case classes of the members are included.
func classEscapeSet(c uint16, u, i bool) *charSet {
	var s *charSet
	switch c {
	case 'd':
		s = &charSet{maxUni: 0x10FFFF}
		s.addRange('0', '9')
	case 'D':
		s = &charSet{maxUni: 0x10FFFF}
		s.addRange('0', '9')
		s.negate()
	case 'w':
		s = &charSet{maxUni: 0x10FFFF}
		s.addRange('0', '9')
		s.addRange('A', 'Z')
		s.addRange('a', 'z')
		s.addRange('_', '_')
	case 'W':
		s = &charSet{maxUni: 0x10FFFF}
		s.addRange('0', '9')
		s.addRange('A', 'Z')
		s.addRange('a', 'z')
		s.addRange('_', '_')
		s.negate()
	case 's':
		s = spaceSet(0x10FFFF)
	case 'S':
		s = spaceSet(0x10FFFF)
		s.negate()
	}
	if u {
		s.maxUni = 0x10FFFF
		if i {
			s.expandCase(true)
		}
	} else {
		s.maxUni = 0xFFFF
	}
	s.finish()
	return s
}

// spaceSet builds the set of \s: the ECMAScript WhiteSpace plus
// LineTerminator characters.
func spaceSet(uni uint32) *charSet {
	s := &charSet{maxUni: uni}
	for _, r := range []uint32{'\t', '\n', 0x0B, 0x0C, '\r', ' ', 0xA0, 0x1680,
		0x2000, 0x2001, 0x2002, 0x2003, 0x2004, 0x2005, 0x2006, 0x2007, 0x2008,
		0x2009, 0x200A, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF} {
		s.addRange(r, r)
	}
	s.finish()
	return s
}

// parseClass parses a character class starting at '['.
func (p *parser) parseClass() (node, error) {
	p.pos++ // '['
	negated := false
	if c, ok := p.peek(0); ok && c == '^' {
		negated = true
		p.pos++
	}
	set := &charSet{}
	if p.u {
		set.maxUni = 0x10FFFF
	} else {
		set.maxUni = 0xFFFF
	}
	for {
		c, ok := p.peek(0)
		if !ok {
			return nil, p.err("Unterminated character class")
		}
		if c == ']' {
			p.pos++
			break
		}
		cp1, cls1, err := p.parseClassAtom()
		if err != nil {
			return nil, err
		}
		// A range is attempted only when a '-' follows that is not the last
		// character of the class.
		if c2, ok2 := p.peek(0); ok2 && c2 == '-' {
			if c3, ok3 := p.peek(1); ok3 && c3 != ']' {
				p.pos++ // the dash
				cp2, cls2, err := p.parseClassAtom()
				if err != nil {
					return nil, err
				}
				if cls1 != nil || cls2 != nil {
					if p.u {
						return nil, p.err("Invalid character class")
					}
					// Annex B: the dash is a literal member between the
					// two atoms.
					set.addAtom(cp1, cls1)
					set.ranges = append(set.ranges, [2]uint32{'-', '-'})
					set.addAtom(cp2, cls2)
					continue
				}
				if cp1 > cp2 {
					return nil, p.err("Range out of order in character class")
				}
				set.ranges = append(set.ranges, [2]uint32{cp1, cp2})
				continue
			}
		}
		set.addAtom(cp1, cls1)
	}
	if p.i {
		set.expandCase(p.u)
	} else {
		set.finish()
	}
	if negated {
		set.negate()
	}
	return &nClass{set: set}, nil
}

// addAtom adds one parsed class member to the set.
func (s *charSet) addAtom(cp uint32, cls *charSet) {
	if cls != nil {
		s.ranges = append(s.ranges, cls.ranges...)
		return
	}
	s.ranges = append(s.ranges, [2]uint32{cp, cp})
}

// parseClassAtom parses one member of a character class: a code point, a code
// unit, or a class escape. cls is non-nil for class escapes.
func (p *parser) parseClassAtom() (cp uint32, cls *charSet, err error) {
	c, ok := p.peek(0)
	if !ok {
		return 0, nil, p.err("Unterminated character class")
	}
	switch c {
	case ']':
		return 0, nil, p.err("Unterminated character class")
	case '\\':
		p.pos++
		return p.parseClassEscape()
	default:
		if p.u {
			return p.readPatternCodePoint(), nil, nil
		}
		p.pos++
		return uint32(c), nil, nil
	}
}

// parseClassEscape parses a backslash escape inside a character class.
// p.pos is on the character after the backslash.
func (p *parser) parseClassEscape() (cp uint32, cls *charSet, err error) {
	c, ok := p.peek(0)
	if !ok {
		return 0, nil, p.err("\\ at end of pattern")
	}
	switch c {
	case 'b':
		p.pos++
		return 0x08, nil, nil
	case 'd', 'D', 'w', 'W', 's', 'S':
		p.pos++
		return 0, classEscapeSet(c, p.u, p.i), nil
	case 'p', 'P':
		if p.u {
			p.pos++
			set, e := p.parsePropertyEscapeMsg(c == 'P', "Invalid property name in character class")
			if e != nil {
				return 0, nil, e
			}
			return 0, set, nil
		}
		return p.classIdentityEscape(c)
	case '-':
		if p.u {
			p.pos++
			return '-', nil, nil
		}
		return p.classIdentityEscape(c)
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		if p.u {
			if c == '8' || c == '9' {
				return 0, nil, p.err("Invalid escape")
			}
			return 0, nil, p.err("Invalid class escape")
		}
		// Annex B: a class escape is a legacy octal escape, or the identity
		// digit for 8 and 9.
		return p.classLegacyOctal()
	case '0':
		p.pos++
		if c2, ok := p.peek(0); ok && c2 >= '0' && c2 <= '9' {
			if p.u {
				return 0, nil, p.err("Invalid class escape")
			}
			return p.classLegacyOctal()
		}
		return 0, nil, nil
	case 'c':
		p.pos++
		// Annex B accepts a digit or underscore here as well as a letter; in u
		// mode only a letter may follow.
		follow, has := p.peek(0)
		allowed := has && isLetter(follow)
		if !p.u {
			allowed = has && isWordChar(follow)
		}
		if allowed {
			p.pos++
			return uint32(follow & 0x1F), nil, nil
		}
		if p.u {
			return 0, nil, p.err("Invalid Unicode escape")
		}
		// Annex B: \c followed by anything else leaves the characters
		// \ and c in the class; the following character is not consumed.
		cls := &charSet{maxUni: 0xFFFF}
		cls.addRange('\\', '\\')
		cls.addRange('c', 'c')
		cls.finish()
		return 0, cls, nil
	case 'x':
		p.pos++
		v, ok := p.readHex(2)
		if !ok {
			if p.u {
				return 0, nil, p.err("Invalid escape")
			}
			return 'x', nil, nil
		}
		return v, nil, nil
	case 'u':
		return p.parseClassUnicodeEscape()
	case 'k':
		if p.u {
			return 0, nil, p.err("Invalid escape")
		}
		return p.classIdentityEscape(c)
	default:
		return p.classIdentityEscape(c)
	}
}

// classLegacyOctal reads the legacy octal escape (or identity digit) at the
// current position inside a class.
func (p *parser) classLegacyOctal() (uint32, *charSet, error) {
	c := p.pat[p.pos]
	if c == '8' || c == '9' {
		p.pos++
		return uint32(c), nil, nil
	}
	v := uint32(0)
	digits := 0
	for p.pos < len(p.pat) && digits < 3 {
		d := p.pat[p.pos]
		if d < '0' || d > '7' {
			break
		}
		nv := v*8 + uint32(d-'0')
		if nv > 0xFF {
			break
		}
		v = nv
		p.pos++
		digits++
	}
	return v, nil, nil
}

func isWordChar(c uint16) bool {
	return (c >= '0' && c <= '9') || isLetter(c) || c == '_'
}

// classIdentityEscape handles an escape that matches a single character
// inside a class. p.pos is on the character after the backslash.
func (p *parser) classIdentityEscape(c uint16) (uint32, *charSet, error) {
	if p.u {
		switch c {
		case '^', '$', '\\', '.', '*', '+', '?', '(', ')', '[', ']', '{', '}', '|', '/', '-':
			p.pos++
			return uint32(c), nil, nil
		case 'n':
			p.pos++
			return '\n', nil, nil
		case 't':
			p.pos++
			return '\t', nil, nil
		case 'v':
			p.pos++
			return 0x0B, nil, nil
		case 'f':
			p.pos++
			return '\f', nil, nil
		case 'r':
			p.pos++
			return '\r', nil, nil
		case 'x':
			p.pos++
			v, ok := p.readHex(2)
			if !ok {
				return 0, nil, p.err("Invalid escape")
			}
			return v, nil, nil
		case 'u':
			return p.parseClassUnicodeEscape()
		}
		return 0, nil, p.err("Invalid escape")
	}
	// Annex B: any character but 'c' is matched as itself.
	switch c {
	case 'n':
		p.pos++
		return '\n', nil, nil
	case 't':
		p.pos++
		return '\t', nil, nil
	case 'v':
		p.pos++
		return 0x0B, nil, nil
	case 'f':
		p.pos++
		return '\f', nil, nil
	case 'r':
		p.pos++
		return '\r', nil, nil
	case 'x':
		p.pos++
		v, ok := p.readHex(2)
		if !ok {
			return 'x', nil, nil
		}
		return v, nil, nil
	case 'u':
		return p.parseClassUnicodeEscape()
	}
	p.pos++
	return uint32(c), nil, nil
}

// parseClassUnicodeEscape parses \uXXXX or \u{...} inside a class. p.pos is
// on the 'u'.
func (p *parser) parseClassUnicodeEscape() (uint32, *charSet, error) {
	c2, ok := p.peek(1)
	if !ok {
		p.pos++ // the 'u' becomes a member
		if p.u {
			return 0, nil, p.err("Invalid Unicode escape")
		}
		return 'u', nil, nil
	}
	if c2 == '{' && p.u {
		p.pos += 2 // 'u' and '{'
		v, digits := p.readHexRun()
		if digits == 0 || v > 0x10FFFF {
			return 0, nil, p.err("Invalid Unicode escape")
		}
		if c3, ok := p.peek(0); !ok || c3 != '}' {
			return 0, nil, p.err("Invalid Unicode escape")
		}
		p.pos++
		return v, nil, nil
	}
	p.pos++ // the 'u'
	v, ok2 := p.readHex(4)
	if !ok2 {
		// Annex B: the 'u' is a member and the digits remain in the class.
		if p.u {
			return 0, nil, p.err("Invalid Unicode escape")
		}
		return 'u', nil, nil
	}
	// In u mode a lead surrogate escape followed by a trail surrogate escape
	// forms one code point.
	if p.u && v >= 0xD800 && v <= 0xDBFF {
		if c3, ok := p.peek(0); ok && c3 == '\\' {
			if c4, ok := p.peek(1); ok && c4 == 'u' {
				save := p.pos
				p.pos += 2
				v2, ok2 := p.readHex(4)
				if ok2 && v2 >= 0xDC00 && v2 <= 0xDFFF {
					return 0x10000 + (v-0xD800)<<10 + (v2 - 0xDC00), nil, nil
				}
				p.pos = save
			}
		}
	}
	return v, nil, nil
}
