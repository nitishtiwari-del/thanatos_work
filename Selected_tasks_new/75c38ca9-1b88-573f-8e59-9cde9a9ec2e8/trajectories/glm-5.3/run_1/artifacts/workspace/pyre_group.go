package markdown2

// Atom, group, assertion, escape and character-class parsing for the pyre
// engine.

func (p *pyParser) parseAtom() (pyNode, error) {
	c := p.peek()
	switch c {
	case '(':
		return p.parseGroup()
	case '[':
		return p.parseClass()
	case '.':
		p.pos++
		p.firstToken = false
		return &nAny{all: p.flags&pyS != 0}, nil
	case '^':
		p.pos++
		p.firstToken = false
		if p.flags&pyM != 0 {
			return &nAssert{kind: assertBOL}, nil
		}
		return &nAssert{kind: assertBOA}, nil
	case '$':
		p.pos++
		p.firstToken = false
		if p.flags&pyM != 0 {
			return &nAssert{kind: assertEOLM}, nil
		}
		return &nAssert{kind: assertEOLE}, nil
	case '\\':
		n, err := p.parseEscape()
		if err != nil {
			return nil, err
		}
		p.firstToken = false
		return n, nil
	case '*', '+', '?':
		return nil, p.errorf(p.pos, "nothing to repeat")
	case '{':
		save := p.pos
		p.pos++
		_, _, ok := p.parseBraces()
		p.pos = save
		if ok {
			return nil, p.errorf(p.pos, "nothing to repeat")
		}
		p.pos++
		p.firstToken = false
		return &nLiteral{ch: '{', ign: p.flags&pyI != 0}, nil
	case ')':
		return nil, p.errorf(p.pos, "unbalanced parenthesis")
	default:
		if c < 0 {
			return nil, p.errorf(p.pos, "unexpected end of pattern")
		}
		p.pos++
		p.firstToken = false
		return &nLiteral{ch: c, ign: p.flags&pyI != 0}, nil
	}
}

func (p *pyParser) parseGroup() (pyNode, error) {
	start := p.pos
	p.pos++ // consume '('
	if p.eof() {
		return nil, p.errorf(start, "missing ), unterminated subpattern")
	}
	if p.peek() == '?' {
		p.pos++
		if p.eof() {
			return nil, p.errorf(start+3, "missing -, : or )")
		}
		switch p.peek() {
		case ':':
			p.pos++
			p.firstToken = false
			sub, err := p.parseGroupBody(start)
			if err != nil {
				return nil, err
			}
			return &nGroup{sub: sub}, nil
		case '=':
			p.pos++
			p.firstToken = false
			sub, err := p.parseGroupBody(start)
			if err != nil {
				return nil, err
			}
			return &nLook{sub: sub}, nil
		case '!':
			p.pos++
			p.firstToken = false
			sub, err := p.parseGroupBody(start)
			if err != nil {
				return nil, err
			}
			return &nLook{sub: sub, neg: true}, nil
		case '<':
			if p.pos+1 < len(p.src) && p.src[p.pos+1] != '=' && p.src[p.pos+1] != '!' {
				return p.parseNamedGroup(start)
			}
			p.pos++
			if p.eof() {
				return nil, p.errorf(start, "unknown extension")
			}
			neg := false
			switch p.peek() {
			case '=':
			case '!':
				neg = true
			default:
				return nil, p.errorf(start, "unknown extension")
			}
			p.pos++
			p.firstToken = false
			sub, err := p.parseGroupBody(start)
			if err != nil {
				return nil, err
			}
			width, ok := fixedWidth(sub)
			if !ok {
				return nil, p.errorf(start, "look-behind requires fixed-width pattern")
			}
			return &nLook{sub: sub, neg: neg, behind: true, width: width}, nil
		case 'P':
			p.pos++
			if p.eof() {
				return nil, p.errorf(start, "missing ), unterminated subpattern")
			}
			switch p.peek() {
			case '<':
				return p.parseNamedGroup(start)
			case '=':
				p.pos++
				name := ""
				for !p.eof() && p.src[p.pos] != ')' {
					name += string(p.src[p.pos])
					p.pos++
				}
				if p.eof() {
					return nil, p.errorf(start, "missing ), unterminated subpattern")
				}
				p.pos++
				p.firstToken = false
				idx, ok := p.names[name]
				if !ok {
					return nil, p.errorf(start, "unknown group name '%s'", name)
				}
				return &nBackref{idx: idx, name: name}, nil
			}
			return nil, p.errorf(start, "unknown extension")
		case '#':
			for !p.eof() && p.src[p.pos] != ')' {
				p.pos++
			}
			if p.eof() {
				return nil, p.errorf(start, "missing ), unterminated subpattern")
			}
			p.pos++
			return nil, nil // comment: nothing to match
		default:
			// inline flags: (?flags) or (?flags:...)
			add, del, err := p.parseFlags()
			if err != nil {
				return nil, err
			}
			if p.eof() {
				return nil, p.errorf(start+3, "missing -, : or )")
			}
			switch p.peek() {
			case ')':
				if !p.firstToken {
					return nil, p.errorf(start, "global flags not at the start of the expression")
				}
				p.pos++
				p.flags = (p.flags | add) &^ del
				return nil, nil
			case ':':
				p.pos++
				p.firstToken = false
				saveFlags := p.flags
				p.flags = (p.flags | add) &^ del
				sub, err := p.parseGroupBody(start)
				if err != nil {
					return nil, err
				}
				p.flags = saveFlags
				return &nFlags{sub: sub}, nil
			default:
				return nil, p.errorf(start+3, "missing -, : or )")
			}
		}
	}
	p.firstToken = false
	p.ngroups++
	idx := p.ngroups
	sub, err := p.parseGroupBody(start)
	if err != nil {
		return nil, err
	}
	return &nGroup{idx: idx, sub: sub}, nil
}

func (p *pyParser) parseGroupBody(start int) (pyNode, error) {
	sub, err := p.parseAlt(true)
	if err != nil {
		return nil, err
	}
	if p.eof() || p.src[p.pos] != ')' {
		return nil, p.errorf(start, "missing ), unterminated subpattern")
	}
	p.pos++
	return sub, nil
}

func (p *pyParser) parseNamedGroup(start int) (pyNode, error) {
	// positioned at '<'
	p.pos++
	nameStart := p.pos
	name := ""
	for !p.eof() && p.src[p.pos] != '>' {
		name += string(p.src[p.pos])
		p.pos++
	}
	if p.eof() {
		return nil, p.errorf(start, "missing >, unterminated name")
	}
	p.pos++ // '>'
	if name == "" {
		return nil, p.errorf(nameStart, "missing group name")
	}
	for _, ch := range name {
		if !(ch == '_' || isReWordRune(ch)) {
			return nil, p.errorf(nameStart, "bad character in group name '%s'", name)
		}
	}
	if _, dup := p.names[name]; dup {
		return nil, p.errorf(nameStart, "redefinition of group name '%s' as group %d", name, p.ngroups+1)
	}
	p.firstToken = false
	p.ngroups++
	idx := p.ngroups
	p.names[name] = idx
	sub, err := p.parseGroupBody(start)
	if err != nil {
		return nil, err
	}
	return &nGroup{idx: idx, sub: sub, name: name}, nil
}

func (p *pyParser) parseFlags() (add, del pyFlags, err error) {
	for !p.eof() {
		switch p.peek() {
		case 'i':
			add |= pyI
		case 'L':
			add |= pyL
		case 'm':
			add |= pyM
		case 's':
			add |= pyS
		case 'u':
			add |= pyU
		case 'x':
			add |= pyX
		default:
			return add, del, nil
		}
		p.pos++
	}
	return add, del, nil
}

// ---- escapes ----

var pyEscapeChars = map[rune]rune{
	'n': '\n', 'r': '\r', 't': '\t', 'f': '\f', 'v': '\v', 'a': '\a',
}

// parseEscape parses a backslash escape at p.pos (which points at '\').
func (p *pyParser) parseEscape() (pyNode, error) {
	start := p.pos
	p.pos++ // consume '\'
	if p.eof() {
		return nil, p.errorf(start, "bad escape (end of pattern)")
	}
	c := p.next()
	switch c {
	case 'A':
		return &nAssert{kind: assertBOA}, nil
	case 'Z':
		return &nAssert{kind: assertEOA}, nil
	case 'b':
		return &nAssert{kind: assertBoundary}, nil
	case 'B':
		return &nAssert{kind: assertNotBound}, nil
	case 'd', 'D', 's', 'S', 'w', 'W':
		return p.builtinClassNode(c), nil
	case 'x':
		v, err := p.parseHex(2)
		if err != nil {
			return nil, err
		}
		return &nLiteral{ch: v, ign: p.flags&pyI != 0}, nil
	case 'u':
		v, err := p.parseHex(4)
		if err != nil {
			return nil, err
		}
		return &nLiteral{ch: v, ign: p.flags&pyI != 0}, nil
	case 'U':
		v, err := p.parseHex(8)
		if err != nil {
			return nil, err
		}
		return &nLiteral{ch: v, ign: p.flags&pyI != 0}, nil
	default:
		if c >= '1' && c <= '9' {
			num := int(c - '0')
			if c >= '8' {
				if num <= p.ngroups {
					return &nBackref{idx: num}, nil
				}
				return &nLiteral{ch: c}, nil
			}
			// take as many digits as possible while it is a valid backref
			digits := string(c)
			save := p.pos
			for !p.eof() && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
				digits += string(p.src[p.pos])
				p.pos++
			}
			if v := atoiSafe(digits); v <= p.ngroups && v > 0 {
				return &nBackref{idx: v}, nil
			}
			p.pos = save
			if num <= p.ngroups {
				return &nBackref{idx: num}, nil
			}
			// not a group: octal escape
			oct := string(c)
			for !p.eof() && len(oct) < 3 && p.src[p.pos] >= '0' && p.src[p.pos] <= '7' {
				oct += string(p.src[p.pos])
				p.pos++
			}
			v := 0
			for _, d := range oct {
				v = v*8 + int(d-'0')
			}
			return &nLiteral{ch: rune(v)}, nil
		}
		if c == '0' {
			oct := ""
			for !p.eof() && len(oct) < 2 && p.src[p.pos] >= '0' && p.src[p.pos] <= '7' {
				oct += string(p.src[p.pos])
				p.pos++
			}
			v := 0
			for _, d := range oct {
				v = v*8 + int(d-'0')
			}
			return &nLiteral{ch: rune(v)}, nil
		}
		if esc, ok := pyEscapeChars[c]; ok {
			return &nLiteral{ch: esc, ign: p.flags&pyI != 0}, nil
		}
		if isReWordRune(c) {
			return nil, p.errorf(start, "bad escape \\%c", c)
		}
		return &nLiteral{ch: c, ign: p.flags&pyI != 0}, nil
	}
}

func (p *pyParser) parseHex(n int) (rune, error) {
	start := p.pos - 2
	v := rune(0)
	if !p.eof() && p.peek() == '{' {
		p.pos++
		digits := ""
		for !p.eof() && isPyHexDigit(p.src[p.pos]) {
			digits += string(p.src[p.pos])
			p.pos++
		}
		if p.eof() || p.peek() != '}' {
			return 0, p.errorf(start, "incomplete escape")
		}
		p.pos++
		for _, d := range digits {
			v = v*16 + rune(hexVal(d))
		}
		if v > 0x10FFFF {
			return 0, p.errorf(start, "\\U%08x is not a valid code point", v)
		}
		return v, nil
	}
	for i := 0; i < n; i++ {
		if p.eof() || !isPyHexDigit(p.src[p.pos]) {
			return 0, p.errorf(start, "incomplete escape")
		}
		v = v*16 + rune(hexVal(p.src[p.pos]))
		p.pos++
	}
	return v, nil
}

func hexVal(c rune) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	default:
		return int(c-'A') + 10
	}
}

func isPyHexDigit(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// builtinClassNode returns the node for \d \D \s \S \w \W honouring LOCALE.
func (p *pyParser) builtinClassNode(c rune) pyNode {
	var kind int
	var neg bool
	switch c {
	case 'd':
		kind, neg = classDigit, false
	case 'D':
		kind, neg = classDigit, true
	case 's':
		kind, neg = classSpace, false
	case 'S':
		kind, neg = classSpace, true
	case 'w':
		kind, neg = classWord, false
	case 'W':
		kind, neg = classWord, true
	}
	loc := p.flags&pyL != 0
	items := []classItem{{kind: itemClass, lo: rune(kind), neg: neg, hi: rune(boolToInt(loc))}}
	return &nClass{items: items}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ---- character classes ----

func (p *pyParser) parseClass() (pyNode, error) {
	start := p.pos
	p.pos++ // consume '['
	neg := false
	if !p.eof() && p.peek() == '^' {
		neg = true
		p.pos++
	}
	var items []classItem
	first := true
	for {
		if p.eof() {
			return nil, p.errorf(start, "unterminated character set")
		}
		if p.peek() == ']' && !first {
			p.pos++
			break
		}
		first = false
		item, lit, isLit, err := p.classElement()
		if err != nil {
			return nil, err
		}
		// a range: "-" followed by something other than "]" (a trailing "-"
		// is a literal)
		if isLit && !p.eof() && p.peek() == '-' && p.pos+1 < len(p.src) && p.src[p.pos+1] != ']' {
			p.pos++ // '-'
			item2, lit2, isLit2, err := p.classElement()
			if err != nil {
				return nil, err
			}
			if !isLit2 {
				return nil, p.errorf(start, "bad character range %s-%s", runeRepr(lit), string(item2.lo))
			}
			if lit2 < lit {
				return nil, p.errorf(start, "bad character range %s-%s", runeRepr(lit), runeRepr(lit2))
			}
			items = append(items, classItem{kind: itemRange, lo: lit, hi: lit2})
			continue
		}
		if isLit {
			items = append(items, classItem{kind: itemRune, lo: lit, hi: lit})
		} else {
			items = append(items, item)
		}
	}
	return &nClass{items: items, negate: neg, ign: p.flags&pyI != 0}, nil
}

// classElement parses one class element, which is either a literal rune
// (isLit true) or a builtin class like \d.
func (p *pyParser) classElement() (item classItem, lit rune, isLit bool, err error) {
	c := p.peek()
	if c != '\\' {
		p.pos++
		return classItem{}, c, true, nil
	}
	p.pos++ // consume the backslash
	return p.parseClassEscape()
}

// parseClassEscape parses the escape after a backslash inside a character
// class. It returns either a builtin class item (isLit false) or a literal
// rune (isLit true).
func (p *pyParser) parseClassEscape() (item classItem, lit rune, isLit bool, err error) {
	start := p.pos - 1
	e := p.next()
	switch e {
	case 'd', 'D', 's', 'S', 'w', 'W':
		kind := classDigit
		switch e {
		case 's', 'S':
			kind = classSpace
		case 'w', 'W':
			kind = classWord
		}
		return classItem{kind: itemClass, lo: rune(kind), neg: e == 'D' || e == 'S' || e == 'W', hi: rune(boolToInt(p.flags&pyL != 0))}, 0, false, nil
	case 'b':
		return classItem{}, '\x08', true, nil
	case 'n':
		return classItem{}, '\n', true, nil
	case 'r':
		return classItem{}, '\r', true, nil
	case 't':
		return classItem{}, '\t', true, nil
	case 'f':
		return classItem{}, '\f', true, nil
	case 'v':
		return classItem{}, '\v', true, nil
	case 'a':
		return classItem{}, '\a', true, nil
	case 'x':
		v, err := p.parseHex(2)
		return classItem{}, v, true, err
	case 'u':
		v, err := p.parseHex(4)
		return classItem{}, v, true, err
	case 'U':
		v, err := p.parseHex(8)
		return classItem{}, v, true, err
	case '0':
		v := 0
		for !p.eof() && p.src[p.pos] >= '0' && p.src[p.pos] <= '7' && p.pos-start < 3 {
			v = v*8 + int(p.src[p.pos]-'0')
			p.pos++
		}
		return classItem{}, rune(v), true, nil
	default:
		if e >= '1' && e <= '9' {
			// inside a class these are octal escapes in Python
			num := string(e)
			for !p.eof() && len(num) < 3 && p.src[p.pos] >= '0' && p.src[p.pos] <= '7' {
				num += string(p.src[p.pos])
				p.pos++
			}
			v := 0
			for _, d := range num {
				v = v*8 + int(d-'0')
			}
			return classItem{}, rune(v), true, nil
		}
		if isReWordRune(e) {
			return classItem{}, 0, false, p.errorf(start, "bad escape \\%c", e)
		}
		return classItem{}, e, true, nil
	}
}

func runeRepr(r rune) string {
	if r >= 0x20 && r < 0x7F {
		return string(r)
	}
	return hexRune(r)
}

func hexRune(r rune) string {
	const digits = "0123456789abcdef"
	out := []rune("\\x")
	v := uint32(r)
	shift := 28
	for shift > 0 && (v>>uint(shift))&0xF == 0 {
		shift -= 4
		out = append(out, '0')
	}
	for ; shift >= 0; shift -= 4 {
		out = append(out, rune(digits[(v>>uint(shift))&0xF]))
	}
	return string(out)
}

// fixedWidth returns the fixed match width of a look-behind body, or ok=false
// when the width is not fixed.
func fixedWidth(n pyNode) (int, bool) {
	w, ok := widthOf(n)
	return w, ok
}

// widthOf computes a fixed width for the node, or reports that it varies.
func widthOf(n pyNode) (int, bool) {
	switch t := n.(type) {
	case nil:
		return 0, true
	case *nSeq:
		total := 0
		for _, sub := range t.subs {
			w, ok := widthOf(sub)
			if !ok {
				return 0, false
			}
			total += w
		}
		return total, true
	case *nAlt:
		w, ok := widthOf(t.subs[0])
		if !ok {
			return 0, false
		}
		for _, sub := range t.subs[1:] {
			w2, ok2 := widthOf(sub)
			if !ok2 || w2 != w {
				return 0, false
			}
		}
		return w, true
	case *nLiteral:
		return 1, true
	case *nClass:
		return 1, true
	case *nAny:
		return 1, true
	case *nGroup:
		return widthOf(t.sub)
	case *nFlags:
		return widthOf(t.sub)
	case *nAssert:
		return 0, true
	case *nLook:
		return 0, true
	case *nRepeat:
		w, ok := widthOf(t.sub)
		if !ok {
			return 0, false
		}
		if t.min != t.max || t.max < 0 || t.max > 1000 {
			return 0, false
		}
		return w * t.min, true
	case *nBackref:
		return 0, false
	default:
		return 0, false
	}
}
