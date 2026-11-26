package pyre

import (
	"fmt"
	"strconv"
	"strings"
)

// Error mirrors Python's re.error.
type Error struct {
	msg     string
	pattern string
	pos     int
}

func (e *Error) Error() string {
	if e.pattern != "" && e.pos >= 0 {
		return fmt.Sprintf("%s at position %d", e.msg, e.pos)
	}
	return e.msg
}

func newError(pos int, format string, args ...any) *Error {
	return &Error{msg: fmt.Sprintf(format, args...), pos: pos}
}

// node is an AST node kind.
type nodeKind uint8

const (
	nEmpty nodeKind = iota
	nLiteral
	nClass
	nAny
	nBeginText
	nEndText
	nEndStr
	nBeginLine
	nEndLine
	nWordB
	nNotWordB
	nCat
	nAlt
	nRepeat
	nGroup
	nBackref
	nLook
	nCond
	nAtomic
)

type node struct {
	kind nodeKind
	// literal
	r rune
	// class
	cls *charClass
	// any: dotall
	nl bool
	// flags active at this node (for ic/ascii-sensitive nodes)
	ic    bool
	ascii bool
	// cat/alt
	subs []*node
	// repeat
	min, max int // max == -1 means unbounded
	lazy     bool
	poss     bool
	// group
	idx  int
	name string
	// backref
	// look
	ahead bool
	neg   bool
	fixed int // lookbehind width
	// cond
	groupIdx int
	yes, no  *node
}

type parser struct {
	pat    string
	pos    int
	flags  Flags
	groups int
	names  map[string]int
	// stopBar makes parseAlt stop at a top-level '|' (used inside
	// conditionals, where '|' separates the yes and no branches).
	stopBar bool
}

func (p *parser) errorf(pos int, format string, args ...any) *Error {
	return newError(pos, format, args...)
}

func (p *parser) peek() rune {
	if p.pos >= len(p.pat) {
		return -1
	}
	r, _ := decodeRune(p.pat, p.pos)
	return r
}

func (p *parser) next() rune {
	if p.pos >= len(p.pat) {
		return -1
	}
	r, w := decodeRune(p.pat, p.pos)
	p.pos += w
	return r
}

func (p *parser) eat(s string) bool {
	if strings.HasPrefix(p.pat[p.pos:], s) {
		p.pos += len(s)
		return true
	}
	return false
}

func (p *parser) hasPrefix(s string) bool { return strings.HasPrefix(p.pat[p.pos:], s) }

// parse parses the whole pattern. flags are the extra flags from Compile.
func parse(pat string, flags Flags) (*node, int, map[string]int, error) {
	p := &parser{pat: pat, flags: flags, names: make(map[string]int)}
	n, err := p.parseAlt()
	if err != nil {
		return nil, 0, nil, err
	}
	if p.pos < len(p.pat) {
		if p.peek() == ')' {
			return nil, 0, nil, p.errorf(p.pos, "unbalanced parenthesis at position %d", p.pos)
		}
		return nil, 0, nil, p.errorf(p.pos, "unexpected %c", p.peek())
	}
	return n, p.groups, p.names, nil
}

func (p *parser) skipVerbose() {
	// In verbose mode whitespace and comments are ignored (outside classes).
	for {
		r := p.peek()
		if r < 0 {
			return
		}
		if p.flags&Verbose != 0 {
			if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\v' || r == '\f' {
				p.pos += runeLen(r)
				continue
			}
			if r == '#' {
				for p.pos < len(p.pat) {
					c, w := decodeRune(p.pat, p.pos)
					p.pos += w
					if c == '\n' {
						break
					}
				}
				continue
			}
		}
		return
	}
}

func (p *parser) parseAlt() (*node, error) {
	var alts []*node
	for {
		n, err := p.parseCat()
		if err != nil {
			return nil, err
		}
		alts = append(alts, n)
		p.skipVerbose()
		if p.pos < len(p.pat) && p.peek() == '|' {
			if p.stopBar {
				break
			}
			p.pos++
			continue
		}
		break
	}
	if len(alts) == 1 {
		return alts[0], nil
	}
	return &node{kind: nAlt, subs: alts}, nil
}

func (p *parser) parseCat() (*node, error) {
	var items []*node
	for {
		p.skipVerbose()
		if p.pos >= len(p.pat) {
			break
		}
		r := p.peek()
		if r == '|' || r == ')' {
			break
		}
		if r == '*' || r == '+' || r == '?' {
			return nil, p.errorf(p.pos, "nothing to repeat at position %d", p.pos)
		}
		atom, err := p.parseAtom()
		if err != nil {
			return nil, err
		}
		// quantifiers
		atom, err = p.parseQuantifiers(atom)
		if err != nil {
			return nil, err
		}
		items = append(items, atom)
	}
	if len(items) == 0 {
		return &node{kind: nEmpty}, nil
	}
	if len(items) == 1 {
		return items[0], nil
	}
	return &node{kind: nCat, subs: items}, nil
}

func (p *parser) parseQuantifiers(atom *node) (*node, error) {
	for {
		p.skipVerbose()
		if p.pos >= len(p.pat) {
			return atom, nil
		}
		var min, max int
		r := p.peek()
		switch r {
		case '*':
			min, max = 0, -1
			p.pos++
		case '+':
			min, max = 1, -1
			p.pos++
		case '?':
			min, max = 0, 1
			p.pos++
		case '{':
			mn, mx, ok, err := p.parseRepeatCount()
			if err != nil {
				return nil, err
			}
			if !ok {
				return atom, nil // literal '{' handled elsewhere
			}
			min, max = mn, mx
		default:
			return atom, nil
		}
		if atom == nil {
			return nil, p.errorf(p.pos, "nothing to repeat at position %d", p.pos)
		}
		if atom.kind == nBeginText || atom.kind == nEndText || atom.kind == nBeginLine || atom.kind == nEndLine {
			return nil, p.errorf(p.pos, "nothing to repeat at position %d", p.pos)
		}
		lazy, poss := false, false
		if p.pos < len(p.pat) && p.peek() == '?' {
			lazy = true
			p.pos++
		} else if p.pos < len(p.pat) && p.peek() == '+' {
			poss = true
			p.pos++
		}
		if min > 0 && max != -1 && min > max {
			return nil, p.errorf(p.pos, "min repeat greater than max repeat at position %d", p.pos)
		}
		atom = &node{kind: nRepeat, subs: []*node{atom}, min: min, max: max, lazy: lazy, poss: poss}
		// Python allows a further quantifier after a quantifier? e.g. a*? is
		// handled above; a** is an error. Stop after one.
		return atom, nil
	}
}

// parseRepeatCount parses {n}, {n,}, {,m} or {n,m}. ok=false means the brace
// is a literal.
func (p *parser) parseRepeatCount() (min, max int, ok bool, err error) {
	start := p.pos
	save := p.pos
	p.pos++ // consume '{'
	digits := func() (int, bool) {
		s := p.pos
		for p.pos < len(p.pat) && p.pat[p.pos] >= '0' && p.pat[p.pos] <= '9' {
			p.pos++
		}
		if s == p.pos {
			return 0, false
		}
		v, _ := strconv.Atoi(p.pat[s:p.pos])
		return v, true
	}
	if p.flags&Verbose != 0 {
		// whitespace is allowed inside the braces in verbose mode
		p.skipVerboseInsideBraces()
	}
	hadMin := false
	if v, has := digits(); has {
		min = v
		hadMin = true
	}
	if p.flags&Verbose != 0 {
		p.skipVerboseInsideBraces()
	}
	if p.pos >= len(p.pat) || p.pat[p.pos] != ',' {
		// {n}
		if !hadMin {
			p.pos = save
			return 0, 0, false, nil
		}
		if p.pos >= len(p.pat) || p.pat[p.pos] != '}' {
			p.pos = save
			return 0, 0, false, nil
		}
		p.pos++
		return min, min, true, nil
	}
	p.pos++ // ','
	if p.flags&Verbose != 0 {
		p.skipVerboseInsideBraces()
	}
	if v, has := digits(); has {
		max = v
	} else {
		max = -1
	}
	if p.flags&Verbose != 0 {
		p.skipVerboseInsideBraces()
	}
	if p.pos >= len(p.pat) || p.pat[p.pos] != '}' {
		p.pos = save
		return 0, 0, false, nil
	}
	p.pos++
	if !hadMin && max == -1 {
		// "{,}" is a literal in Python
		p.pos = save
		return 0, 0, false, nil
	}
	if !hadMin {
		min = 0
	}
	_ = start
	return min, max, true, nil
}

func (p *parser) skipVerboseInsideBraces() {
	for p.pos < len(p.pat) {
		r := p.pat[p.pos]
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\v' || r == '\f' {
			p.pos++
			continue
		}
		if r == '#' {
			for p.pos < len(p.pat) && p.pat[p.pos] != '\n' {
				p.pos++
			}
			continue
		}
		return
	}
}

func (p *parser) parseAtom() (*node, error) {
	pos := p.pos
	r := p.next()
	switch r {
	case '(':
		return p.parseGroup()
	case '[':
		return p.parseClass()
	case '.':
		return &node{kind: nAny, nl: p.flags&DotAll != 0}, nil
	case '^':
		if p.flags&MultiLine != 0 {
			return &node{kind: nBeginLine}, nil
		}
		return &node{kind: nBeginText}, nil
	case '$':
		if p.flags&MultiLine != 0 {
			return &node{kind: nEndLine}, nil
		}
		return &node{kind: nEndStr}, nil
	case '\\':
		return p.parseEscape(pos)
	default:
		return &node{kind: nLiteral, r: r, ic: p.flags&IgnoreCase != 0, ascii: p.flags&ASCII != 0}, nil
	}
}

func (p *parser) parseGroup() (*node, error) {
	start := p.pos - 1 // position of '('
	// (?...)
	if p.hasPrefix("?") {
		p.pos++
		switch {
		case p.hasPrefix(":"):
			p.pos++
			n, err := p.parseAltChecked()
			if err != nil {
				return nil, err
			}
			return n, nil
		case p.hasPrefix("#"):
			// comment
			for p.pos < len(p.pat) {
				if p.pat[p.pos] == ')' {
					p.pos++
					return &node{kind: nEmpty}, nil
				}
				_, w := decodeRune(p.pat, p.pos)
				p.pos += w
			}
			return nil, p.errorf(p.pos, "missing ), unterminated comment")
		case p.hasPrefix("P="):
			p.pos += 2
			name := p.parseGroupName(")")
			if !p.eat(")") {
				return nil, p.errorf(p.pos, "missing ), unterminated name")
			}
			idx, ok := p.names[name]
			if !ok {
				return nil, p.errorf(start, "unknown extension ?P=%s", name)
			}
			return &node{kind: nBackref, idx: idx, ic: p.flags&IgnoreCase != 0}, nil
		case p.hasPrefix("P<"):
			p.pos += 2
			name := p.parseGroupName(">")
			if !p.eat(">") {
				return nil, p.errorf(p.pos, "bad character in group name")
			}
			if old, dup := p.names[name]; dup {
				return nil, p.errorf(start, "redefinition of group name %q as group %d; was group %d",
					name, p.groups+1, old)
			}
			p.groups++
			idx := p.groups
			p.names[name] = idx
			n, err := p.parseAltChecked()
			if err != nil {
				return nil, err
			}
			return &node{kind: nGroup, idx: idx, name: name, subs: []*node{n}}, nil
		case p.hasPrefix("="):
			p.pos++
			n, err := p.parseAltChecked()
			if err != nil {
				return nil, err
			}
			return &node{kind: nLook, ahead: true, neg: false, subs: []*node{n}}, nil
		case p.hasPrefix("!"):
			p.pos++
			n, err := p.parseAltChecked()
			if err != nil {
				return nil, err
			}
			return &node{kind: nLook, ahead: true, neg: true, subs: []*node{n}}, nil
		case p.hasPrefix("<="):
			p.pos += 2
			n, err := p.parseAltChecked()
			if err != nil {
				return nil, err
			}
			width, multi, err := nodeWidth(n)
			if err != nil {
				return nil, p.errorf(start, "%s", err.Error())
			}
			if multi {
				return nil, p.errorf(start, "look-behind requires fixed-width pattern")
			}
			return &node{kind: nLook, ahead: false, neg: false, subs: []*node{n}, fixed: width}, nil
		case p.hasPrefix("<!"):
			p.pos += 2
			n, err := p.parseAltChecked()
			if err != nil {
				return nil, err
			}
			width, multi, err := nodeWidth(n)
			if err != nil {
				return nil, p.errorf(start, "%s", err.Error())
			}
			if multi {
				return nil, p.errorf(start, "look-behind requires fixed-width pattern")
			}
			return &node{kind: nLook, ahead: false, neg: true, subs: []*node{n}, fixed: width}, nil
		case p.hasPrefix(">"):
			// atomic group
			p.pos++
			n, err := p.parseAltChecked()
			if err != nil {
				return nil, err
			}
			return &node{kind: nAtomic, subs: []*node{n}}, nil
		case p.hasPrefix("("):
			// conditional (?(id)yes|no)
			p.pos++
			return p.parseCond(start)
		}
		// flags: (?imsx-imsx) or (?imsx-imsx:...)
		return p.parseFlags(start)
	}
	// capturing group
	p.groups++
	idx := p.groups
	n, err := p.parseAltChecked()
	if err != nil {
		return nil, err
	}
	return &node{kind: nGroup, idx: idx, subs: []*node{n}}, nil
}

func (p *parser) parseCond(start int) (*node, error) {
	// name or number up to ')'
	numStart := p.pos
	for p.pos < len(p.pat) && p.pat[p.pos] != ')' {
		p.pos++
	}
	spec := p.pat[numStart:p.pos]
	if !p.eat(")") {
		return nil, p.errorf(p.pos, "missing ), unterminated name")
	}
	var gidx int
	if spec == "" {
		return nil, p.errorf(start, "missing group name")
	}
	if spec[0] >= '0' && spec[0] <= '9' {
		v, err := strconv.Atoi(spec)
		if err != nil || v < 0 {
			return nil, p.errorf(start, "invalid group reference %d", v)
		}
		if v > p.groups {
			return nil, p.errorf(start, "invalid group reference %d", v)
		}
		gidx = v
	} else {
		if strings.HasPrefix(spec, "'") && strings.HasSuffix(spec, "'") {
			spec = spec[1 : len(spec)-1]
		}
		idx, ok := p.names[spec]
		if !ok {
			return nil, p.errorf(start, "unknown group name %q", spec)
		}
		gidx = idx
	}
	// The yes branch is an alternation that stops at the top-level '|'
	// separating it from the no branch.
	p.stopBar = true
	yes, err := p.parseAlt()
	p.stopBar = false
	if err != nil {
		return nil, err
	}
	var no *node
	if p.pos < len(p.pat) && p.pat[p.pos] == '|' {
		p.pos++
		p.stopBar = true
		noBranch, err := p.parseAlt()
		p.stopBar = false
		if err != nil {
			return nil, err
		}
		no = noBranch
	}
	if !p.eat(")") {
		return nil, p.errorf(p.pos, "missing ), unterminated subpattern")
	}
	return &node{kind: nCond, groupIdx: gidx, yes: yes, no: no}, nil
}

func (p *parser) parseFlags(start int) (*node, error) {
	neg := false
	sawFlags := false
	var on, off Flags
	for {
		if p.pos >= len(p.pat) {
			return nil, p.errorf(start, "unexpected end of pattern")
		}
		c := p.pat[p.pos]
		switch c {
		case 'i':
			if neg {
				off |= IgnoreCase
			} else {
				on |= IgnoreCase
			}
		case 'm':
			if neg {
				off |= MultiLine
			} else {
				on |= MultiLine
			}
		case 's':
			if neg {
				off |= DotAll
			} else {
				on |= DotAll
			}
		case 'x':
			if neg {
				off |= Verbose
			} else {
				on |= Verbose
			}
		case 'a':
			if neg {
				off |= ASCII
			} else {
				on |= ASCII
			}
		case 'u':
			if neg {
				off |= Unicode
			} else {
				on |= Unicode
			}
		case 'L':
			if neg {
				off |= Locale
			} else {
				on |= Locale
			}
		case '-':
			if neg {
				return nil, p.errorf(p.pos, "unknown flag")
			}
			neg = true
			p.pos++
			continue
		case ':':
			p.pos++
			saved := p.flags
			p.flags = (p.flags | on) &^ off
			n, err := p.parseAltChecked()
			p.flags = saved
			if err != nil {
				return nil, err
			}
			return n, nil
		case ')':
			p.pos++
			// global flag set: only allowed at the start of the pattern
			if start != 0 {
				return nil, p.errorf(start, "global flags not at the start of the expression")
			}
			p.flags = (p.flags | on) &^ off
			return &node{kind: nEmpty}, nil
		default:
			return nil, p.errorf(p.pos, "unknown flag %c", c)
		}
		sawFlags = true
		p.pos++
		_ = sawFlags
	}
}

// parseAltChecked parses an alternation and requires a closing ')'.
func (p *parser) parseAltChecked() (*node, error) {
	n, err := p.parseAlt()
	if err != nil {
		return nil, err
	}
	if !p.eat(")") {
		return nil, p.errorf(p.pos, "missing ), unterminated subpattern")
	}
	return n, nil
}

func (p *parser) parseGroupName(end string) string {
	start := p.pos
	for p.pos < len(p.pat) && !strings.ContainsRune(end, rune(p.pat[p.pos])) &&
		(p.pat[p.pos] == '_' || p.pat[p.pos] == '-' || p.pat[p.pos] == '.' ||
			p.pat[p.pos] >= '0' && p.pat[p.pos] <= '9' ||
			p.pat[p.pos] >= 'a' && p.pat[p.pos] <= 'z' ||
			p.pat[p.pos] >= 'A' && p.pat[p.pos] <= 'Z') {
		p.pos++
	}
	return p.pat[start:p.pos]
}

func (p *parser) parseEscape(pos int) (*node, error) {
	c := p.next()
	if c < 0 {
		return nil, p.errorf(pos, "bad escape (end of pattern)")
	}
	switch c {
	case 'A':
		return &node{kind: nBeginText}, nil
	case 'Z':
		return &node{kind: nEndText}, nil
	case 'b':
		return &node{kind: nWordB, ascii: p.flags&ASCII != 0}, nil
	case 'B':
		return &node{kind: nNotWordB, ascii: p.flags&ASCII != 0}, nil
	case 'd':
		cls := &charClass{items: []classItem{{kind: ckDigit}}}
		return &node{kind: nClass, cls: cls, ic: p.flags&IgnoreCase != 0, ascii: p.flags&ASCII != 0}, nil
	case 'D':
		cls := &charClass{items: []classItem{{kind: ckNotDigit}}}
		return &node{kind: nClass, cls: cls, ic: p.flags&IgnoreCase != 0, ascii: p.flags&ASCII != 0}, nil
	case 's':
		cls := &charClass{items: []classItem{{kind: ckSpace}}}
		return &node{kind: nClass, cls: cls, ic: p.flags&IgnoreCase != 0, ascii: p.flags&ASCII != 0}, nil
	case 'S':
		cls := &charClass{items: []classItem{{kind: ckNotSpace}}}
		return &node{kind: nClass, cls: cls, ic: p.flags&IgnoreCase != 0, ascii: p.flags&ASCII != 0}, nil
	case 'w':
		cls := &charClass{items: []classItem{{kind: ckWord}}}
		return &node{kind: nClass, cls: cls, ic: p.flags&IgnoreCase != 0, ascii: p.flags&ASCII != 0}, nil
	case 'W':
		cls := &charClass{items: []classItem{{kind: ckNotWord}}}
		return &node{kind: nClass, cls: cls, ic: p.flags&IgnoreCase != 0, ascii: p.flags&ASCII != 0}, nil
	case 'n':
		return p.literal('\n'), nil
	case 'r':
		return p.literal('\r'), nil
	case 't':
		return p.literal('\t'), nil
	case 'f':
		return p.literal('\f'), nil
	case 'v':
		return p.literal('\v'), nil
	case 'a':
		return p.literal('\a'), nil
	case 'x':
		v, err := p.parseHex(2)
		if err != nil {
			return nil, err
		}
		return p.literal(rune(v)), nil
	case 'u':
		v, err := p.parseHex(4)
		if err != nil {
			return nil, err
		}
		return p.literal(rune(v)), nil
	case 'U':
		v, err := p.parseHex(8)
		if err != nil {
			return nil, err
		}
		return p.literal(rune(v)), nil
	case '0':
		v, err := p.parseOctal(3, 0)
		if err != nil {
			return nil, err
		}
		return p.literal(rune(v)), nil
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		// group reference (up to two digits), else octal
		num := int(c - '0')
		if p.pos < len(p.pat) && p.pat[p.pos] >= '0' && p.pat[p.pos] <= '9' {
			num = num*10 + int(p.pat[p.pos]-'0')
			p.pos++
		}
		if num > p.groups {
			return nil, p.errorf(pos, "invalid group reference %d", num)
		}
		return &node{kind: nBackref, idx: num, ic: p.flags&IgnoreCase != 0}, nil
	default:
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			return nil, p.errorf(pos, "bad escape \\%c", c)
		}
		return p.literal(c), nil
	}
}

func (p *parser) literal(r rune) *node {
	return &node{kind: nLiteral, r: r, ic: p.flags&IgnoreCase != 0, ascii: p.flags&ASCII != 0}
}

func (p *parser) parseHex(n int) (int, error) {
	start := p.pos
	v := 0
	for i := 0; i < n; i++ {
		if p.pos >= len(p.pat) {
			return 0, p.errorf(start, "incomplete escape")
		}
		d := hexDigit(p.pat[p.pos])
		if d < 0 {
			return 0, p.errorf(start, "incomplete escape \\x")
		}
		v = v*16 + d
		p.pos++
	}
	return v, nil
}

func hexDigit(c byte) int {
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

func (p *parser) parseOctal(maxDigits int, minDigits int) (int, error) {
	v := 0
	n := 0
	for n < maxDigits && p.pos < len(p.pat) && p.pat[p.pos] >= '0' && p.pat[p.pos] <= '7' {
		v = v*8 + int(p.pat[p.pos]-'0')
		p.pos++
		n++
	}
	if n < minDigits {
		return 0, p.errorf(p.pos, "incomplete escape")
	}
	return v, nil
}

func (p *parser) parseClass() (*node, error) {
	start := p.pos - 1
	cls := &charClass{}
	if p.pos < len(p.pat) && p.pat[p.pos] == '^' {
		cls.negate = true
		p.pos++
	}
	first := true
	for {
		if p.pos >= len(p.pat) {
			return nil, p.errorf(start, "unterminated character set at position %d", start)
		}
		if p.pat[p.pos] == ']' {
			if first {
				return nil, p.errorf(start, "unterminated character set at position %d", start)
			}
			p.pos++
			break
		}
		first = false
		item, err := p.parseClassItem()
		if err != nil {
			return nil, err
		}
		if item.kind != ckRange {
			cls.items = append(cls.items, item)
			continue
		}
		lo, hi := item.lo, item.hi
		if p.pos+1 < len(p.pat) && p.pat[p.pos] == '-' && p.pat[p.pos+1] != ']' {
			p.pos++
			item2, err := p.parseClassItem()
			if err != nil {
				return nil, err
			}
			if item2.kind != ckRange {
				return nil, p.errorf(start, "bad character range")
			}
			hi = item2.lo
			if hi < lo {
				return nil, p.errorf(start, "bad character range")
			}
		}
		cls.items = append(cls.items, classItem{kind: ckRange, lo: lo, hi: hi})
	}
	return &node{kind: nClass, cls: cls, ic: p.flags&IgnoreCase != 0, ascii: p.flags&ASCII != 0}, nil
}

// parseClassItem parses a single class element, either a special set like \w
// or one character.
func (p *parser) parseClassItem() (classItem, error) {
	c := p.next()
	if c != '\\' {
		return classItem{kind: ckRange, lo: c, hi: c}, nil
	}
	c = p.next()
	if c < 0 {
		return classItem{}, p.errorf(p.pos, "bad escape (end of pattern)")
	}
	switch c {
	case 'd', 'D', 's', 'S', 'w', 'W':
		var kind classKind
		switch c {
		case 'd':
			kind = ckDigit
		case 'D':
			kind = ckNotDigit
		case 's':
			kind = ckSpace
		case 'S':
			kind = ckNotSpace
		case 'w':
			kind = ckWord
		case 'W':
			kind = ckNotWord
		}
		return classItem{kind: kind}, nil
	case 'b':
		return classItem{kind: ckRange, lo: '\b', hi: '\b'}, nil
	case 'n':
		return classItem{kind: ckRange, lo: '\n', hi: '\n'}, nil
	case 'r':
		return classItem{kind: ckRange, lo: '\r', hi: '\r'}, nil
	case 't':
		return classItem{kind: ckRange, lo: '\t', hi: '\t'}, nil
	case 'f':
		return classItem{kind: ckRange, lo: '\f', hi: '\f'}, nil
	case 'v':
		return classItem{kind: ckRange, lo: '\v', hi: '\v'}, nil
	case 'a':
		return classItem{kind: ckRange, lo: '\a', hi: '\a'}, nil
	case 'x':
		v, err := p.parseHex(2)
		if err != nil {
			return classItem{}, err
		}
		return classItem{kind: ckRange, lo: rune(v), hi: rune(v)}, nil
	case 'u':
		v, err := p.parseHex(4)
		if err != nil {
			return classItem{}, err
		}
		return classItem{kind: ckRange, lo: rune(v), hi: rune(v)}, nil
	case 'U':
		v, err := p.parseHex(8)
		if err != nil {
			return classItem{}, err
		}
		return classItem{kind: ckRange, lo: rune(v), hi: rune(v)}, nil
	case '0':
		v, err := p.parseOctal(3, 1)
		if err != nil {
			return classItem{}, err
		}
		return classItem{kind: ckRange, lo: rune(v), hi: rune(v)}, nil
	default:
		if c >= '0' && c <= '9' {
			return classItem{}, p.errorf(p.pos, "bad escape \\%c", c)
		}
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			return classItem{}, p.errorf(p.pos, "bad escape \\%c", c)
		}
		return classItem{kind: ckRange, lo: c, hi: c}, nil
	}
}

// nodeWidth computes the set of possible match widths of a node. It returns
// width, multiple (true if more than one width is possible) and err if the
// width is unbounded.
func nodeWidth(n *node) (int, bool, error) {
	w, has, err := widthOf(n)
	if err != nil {
		return 0, false, err
	}
	if !has {
		return 0, false, fmt.Errorf("look-behind requires fixed-width pattern")
	}
	return w, false, nil
}

func widthOf(n *node) (w int, exact bool, err error) {
	switch n.kind {
	case nEmpty, nBeginText, nEndText, nEndStr, nBeginLine, nEndLine, nWordB, nNotWordB:
		return 0, true, nil
	case nLiteral, nClass, nAny:
		return 1, true, nil
	case nBackref:
		return 0, false, fmt.Errorf("look-behind requires fixed-width pattern")
	case nCat:
		total := 0
		for _, s := range n.subs {
			w, ok, err := widthOf(s)
			if err != nil {
				return 0, false, err
			}
			if !ok {
				return 0, false, nil
			}
			total += w
		}
		return total, true, nil
	case nAlt:
		w, ok, err := widthOf(n.subs[0])
		if err != nil {
			return 0, false, err
		}
		if !ok {
			return 0, false, nil
		}
		for _, s := range n.subs[1:] {
			w2, ok2, err := widthOf(s)
			if err != nil {
				return 0, false, err
			}
			if !ok2 || w2 != w {
				return 0, false, nil
			}
		}
		return w, true, nil
	case nGroup:
		return widthOf(n.subs[0])
	case nRepeat:
		w, ok, err := widthOf(n.subs[0])
		if err != nil {
			return 0, false, err
		}
		if !ok {
			return 0, false, nil
		}
		if n.min != n.max || n.max == -1 || w == 0 && n.max != 0 {
			if w == 0 {
				// zero-width repeated: width is 0 for all counts
				return 0, n.min == n.max, nil
			}
			return 0, false, nil
		}
		return w * n.min, true, nil
	case nLook:
		return 0, true, nil
	case nCond:
		w, ok, err := widthOf(n.yes)
		if err != nil {
			return 0, false, err
		}
		if !ok {
			return 0, false, nil
		}
		if n.no != nil {
			w2, ok2, err := widthOf(n.no)
			if err != nil {
				return 0, false, err
			}
			if !ok2 || w2 != w {
				return 0, false, nil
			}
		}
		return w, true, nil
	case nAtomic:
		return widthOf(n.subs[0])
	}
	return 0, false, fmt.Errorf("unknown node")
}
