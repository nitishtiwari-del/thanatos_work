// Package pyre implements the subset of Python's `re` regular expression
// dialect and API that markdown2 relies on: backtracking (leftmost, not
// leftmost-longest) matching, lookaround, backreferences, named groups,
// lazy quantifiers and Python's substitution, split and findall semantics.
package pyre

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Flags mirror the re module's compilation flags.
type Flags uint32

const (
	IgnoreCase Flags = 1 << iota // re.I
	Locale                       // re.L
	Multiline                    // re.M
	DotAll                       // re.S
	Unicode                      // re.U
	Verbose                      // re.X
)

type nodeOp int

const (
	opEmpty nodeOp = iota
	opLiteral
	opClass
	opConcat
	opAlternate
	opRepeat
	opGroup
	opAssert
	opLook
	opBackref
)

// assertion kinds
const (
	assertBOL   = iota // ^
	assertEOL          // $
	assertBOS          // \A
	assertEOS          // \Z
	assertWordB        // \b
	assertNotWB        // \B
)

type node struct {
	op       nodeOp
	subs     []*node
	cls      *charClass
	min, max int // repeat bounds, max < 0 means unbounded
	lazy     bool
	group    int // capture group number, -1 for non-capturing
	assert   int
	negate   bool // negative lookaround
	behind   bool // lookbehind
}

type parser struct {
	pat    []rune
	pos    int
	flags  Flags
	ngroup int
	names  map[string]int
}

// Compile parses pattern using the given flags.
func Compile(pattern string, flags Flags) (*Regexp, error) {
	p := &parser{pat: []rune(pattern), flags: flags, names: map[string]int{}}
	p.parseGlobalFlags()
	root, err := p.parseAlternate()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.pat) {
		return nil, fmt.Errorf("pyre: unbalanced parenthesis in %q at %d", pattern, p.pos)
	}
	re := &Regexp{
		pattern: pattern,
		flags:   p.flags,
		ngroup:  p.ngroup,
		names:   p.names,
	}
	re.compile(root)
	return re, nil
}

// MustCompile is like Compile but panics on error.
func MustCompile(pattern string, flags Flags) *Regexp {
	re, err := Compile(pattern, flags)
	if err != nil {
		panic(err)
	}
	return re
}

// parseGlobalFlags consumes leading inline flag groups such as "(?m)".
func (p *parser) parseGlobalFlags() {
	for p.pos+3 < len(p.pat) && p.pat[p.pos] == '(' && p.pat[p.pos+1] == '?' {
		j := p.pos + 2
		var f Flags
		for j < len(p.pat) {
			switch p.pat[j] {
			case 'i':
				f |= IgnoreCase
			case 'L':
				f |= Locale
			case 'm':
				f |= Multiline
			case 's':
				f |= DotAll
			case 'u':
				f |= Unicode
			case 'x':
				f |= Verbose
			default:
				goto done
			}
			j++
		}
	done:
		if j < len(p.pat) && p.pat[j] == ')' && j > p.pos+2 {
			p.flags |= f
			p.pos = j + 1
			continue
		}
		return
	}
}

func (p *parser) eof() bool { return p.pos >= len(p.pat) }

func (p *parser) peek() rune { return p.pat[p.pos] }

func (p *parser) parseAlternate() (*node, error) {
	var alts []*node
	for {
		n, err := p.parseConcat()
		if err != nil {
			return nil, err
		}
		alts = append(alts, n)
		if !p.eof() && p.peek() == '|' {
			p.pos++
			continue
		}
		break
	}
	if len(alts) == 1 {
		return alts[0], nil
	}
	return &node{op: opAlternate, subs: alts}, nil
}

func (p *parser) parseConcat() (*node, error) {
	var subs []*node
	for !p.eof() && p.peek() != '|' && p.peek() != ')' {
		n, err := p.parseRepeat()
		if err != nil {
			return nil, err
		}
		if n != nil {
			subs = append(subs, n)
		}
	}
	switch len(subs) {
	case 0:
		return &node{op: opEmpty}, nil
	case 1:
		return subs[0], nil
	}
	return &node{op: opConcat, subs: subs}, nil
}

func (p *parser) parseRepeat() (*node, error) {
	atom, err := p.parseAtom()
	if err != nil {
		return nil, err
	}
	if atom == nil {
		return nil, nil
	}
	for !p.eof() {
		var min, max int
		switch p.peek() {
		case '*':
			min, max = 0, -1
		case '+':
			min, max = 1, -1
		case '?':
			min, max = 0, 1
		case '{':
			lo, hi, ok := p.tryParseBraces()
			if !ok {
				return atom, nil
			}
			min, max = lo, hi
			p.pos-- // compensate for the shared increment below
		default:
			return atom, nil
		}
		p.pos++
		rep := &node{op: opRepeat, subs: []*node{atom}, min: min, max: max}
		if !p.eof() && p.peek() == '?' {
			rep.lazy = true
			p.pos++
		}
		atom = rep
	}
	return atom, nil
}

// tryParseBraces parses a {m,n} quantifier. It reports false (without
// consuming input) when the brace is a literal, as Python allows.
func (p *parser) tryParseBraces() (int, int, bool) {
	start := p.pos
	i := p.pos + 1
	readNum := func() (int, bool) {
		n, got := 0, false
		for i < len(p.pat) && p.pat[i] >= '0' && p.pat[i] <= '9' {
			n = n*10 + int(p.pat[i]-'0')
			i++
			got = true
		}
		return n, got
	}
	lo, haveLo := readNum()
	hi, haveHi := lo, haveLo
	if i < len(p.pat) && p.pat[i] == ',' {
		i++
		hi, haveHi = readNum()
		if !haveHi {
			hi = -1
			haveHi = true
		}
		if !haveLo {
			lo = 0
		}
	}
	if i >= len(p.pat) || p.pat[i] != '}' || (!haveLo && !haveHi) {
		p.pos = start
		return 0, 0, false
	}
	p.pos = i + 1
	return lo, hi, true
}

func (p *parser) parseAtom() (*node, error) {
	r := p.pat[p.pos]
	if p.flags&Verbose != 0 {
		if isVerboseSpace(r) {
			p.pos++
			return nil, nil
		}
		if r == '#' {
			for p.pos < len(p.pat) && p.pat[p.pos] != '\n' {
				p.pos++
			}
			return nil, nil
		}
	}
	switch r {
	case '(':
		return p.parseGroup()
	case '[':
		cls, err := p.parseClass()
		if err != nil {
			return nil, err
		}
		return &node{op: opClass, cls: cls}, nil
	case '.':
		p.pos++
		return &node{op: opClass, cls: dotClass(p.flags&DotAll != 0)}, nil
	case '^':
		p.pos++
		if p.flags&Multiline != 0 {
			return &node{op: opAssert, assert: assertBOL}, nil
		}
		return &node{op: opAssert, assert: assertBOS}, nil
	case '$':
		p.pos++
		return &node{op: opAssert, assert: assertEOL}, nil
	case '\\':
		return p.parseEscape()
	case '*', '+', '?':
		return nil, fmt.Errorf("pyre: nothing to repeat at position %d", p.pos)
	}
	p.pos++
	return p.literal(r), nil
}

func (p *parser) literal(r rune) *node {
	return &node{op: opLiteral, cls: literalClass(r, p.flags&IgnoreCase != 0)}
}

func (p *parser) parseGroup() (*node, error) {
	p.pos++ // consume '('
	idx := -1
	name := ""
	negate, behind, look := false, false, false
	if !p.eof() && p.peek() == '?' {
		p.pos++
		if p.eof() {
			return nil, fmt.Errorf("pyre: unexpected end of pattern")
		}
		switch p.peek() {
		case ':':
			p.pos++
		case '=':
			p.pos++
			look = true
		case '!':
			p.pos++
			look, negate = true, true
		case '#':
			for !p.eof() && p.peek() != ')' {
				p.pos++
			}
			if p.eof() {
				return nil, fmt.Errorf("pyre: unterminated comment group")
			}
			p.pos++
			return nil, nil
		case '<':
			p.pos++
			if p.eof() {
				return nil, fmt.Errorf("pyre: unexpected end of pattern")
			}
			switch p.peek() {
			case '=':
				p.pos++
				look, behind = true, true
			case '!':
				p.pos++
				look, behind, negate = true, true, true
			default:
				return nil, fmt.Errorf("pyre: unknown extension (?<%c", p.peek())
			}
		case 'P':
			p.pos++
			if p.eof() || p.peek() != '<' {
				return nil, fmt.Errorf("pyre: unknown extension (?P")
			}
			p.pos++
			var sb strings.Builder
			for !p.eof() && p.peek() != '>' {
				sb.WriteRune(p.peek())
				p.pos++
			}
			if p.eof() {
				return nil, fmt.Errorf("pyre: unterminated group name")
			}
			p.pos++
			name = sb.String()
			p.ngroup++
			idx = p.ngroup
			p.names[name] = idx
		default:
			// inline flags for the rest of the group, e.g. "(?i)"
			var f Flags
			for !p.eof() {
				switch p.peek() {
				case 'i':
					f |= IgnoreCase
				case 'L':
					f |= Locale
				case 'm':
					f |= Multiline
				case 's':
					f |= DotAll
				case 'u':
					f |= Unicode
				case 'x':
					f |= Verbose
				case ')':
					p.pos++
					p.flags |= f
					return nil, nil
				default:
					return nil, fmt.Errorf("pyre: unknown flag %c", p.peek())
				}
				p.pos++
			}
			return nil, fmt.Errorf("pyre: unterminated flag group")
		}
	} else {
		p.ngroup++
		idx = p.ngroup
	}

	sub, err := p.parseAlternate()
	if err != nil {
		return nil, err
	}
	if p.eof() || p.peek() != ')' {
		return nil, fmt.Errorf("pyre: missing closing parenthesis")
	}
	p.pos++
	if look {
		return &node{op: opLook, subs: []*node{sub}, negate: negate, behind: behind}, nil
	}
	return &node{op: opGroup, subs: []*node{sub}, group: idx}, nil
}

func (p *parser) parseEscape() (*node, error) {
	p.pos++ // consume '\'
	if p.eof() {
		return nil, fmt.Errorf("pyre: trailing backslash")
	}
	r := p.pat[p.pos]
	switch r {
	case 'A':
		p.pos++
		return &node{op: opAssert, assert: assertBOS}, nil
	case 'Z':
		p.pos++
		return &node{op: opAssert, assert: assertEOS}, nil
	case 'b':
		p.pos++
		return &node{op: opAssert, assert: assertWordB}, nil
	case 'B':
		p.pos++
		return &node{op: opAssert, assert: assertNotWB}, nil
	case 'd', 'D', 's', 'S', 'w', 'W':
		p.pos++
		return &node{op: opClass, cls: perlClass(r, p.flags&IgnoreCase != 0)}, nil
	}
	if r >= '1' && r <= '9' {
		n := 0
		for !p.eof() && p.peek() >= '0' && p.peek() <= '9' && n < 100 {
			n = n*10 + int(p.peek()-'0')
			p.pos++
		}
		return &node{op: opBackref, group: n}, nil
	}
	lit, err := p.escapedRune()
	if err != nil {
		return nil, err
	}
	return p.literal(lit), nil
}

// escapedRune decodes the character escape at p.pos (the character after the
// backslash) and advances past it.
func (p *parser) escapedRune() (rune, error) {
	r := p.pat[p.pos]
	p.pos++
	switch r {
	case 'n':
		return '\n', nil
	case 't':
		return '\t', nil
	case 'r':
		return '\r', nil
	case 'f':
		return '\f', nil
	case 'v':
		return '\v', nil
	case 'a':
		return 7, nil
	case '0':
		return 0, nil
	case 'x':
		if p.pos+1 >= len(p.pat) {
			return 0, fmt.Errorf("pyre: incomplete \\x escape")
		}
		v := 0
		for i := 0; i < 2; i++ {
			d, ok := hexVal(p.pat[p.pos])
			if !ok {
				return 0, fmt.Errorf("pyre: invalid \\x escape")
			}
			v = v*16 + d
			p.pos++
		}
		return rune(v), nil
	case 'u', 'U':
		width := 4
		if r == 'U' {
			width = 8
		}
		v := 0
		for i := 0; i < width; i++ {
			if p.pos >= len(p.pat) {
				return 0, fmt.Errorf("pyre: incomplete \\%c escape", r)
			}
			d, ok := hexVal(p.pat[p.pos])
			if !ok {
				return 0, fmt.Errorf("pyre: invalid \\%c escape", r)
			}
			v = v*16 + d
			p.pos++
		}
		return rune(v), nil
	}
	return r, nil
}

func hexVal(r rune) (int, bool) {
	switch {
	case r >= '0' && r <= '9':
		return int(r - '0'), true
	case r >= 'a' && r <= 'f':
		return int(r-'a') + 10, true
	case r >= 'A' && r <= 'F':
		return int(r-'A') + 10, true
	}
	return 0, false
}

func (p *parser) parseClass() (*charClass, error) {
	p.pos++ // consume '['
	cls := &charClass{fold: p.flags&IgnoreCase != 0}
	if !p.eof() && p.peek() == '^' {
		cls.negate = true
		p.pos++
	}
	first := true
	for {
		if p.eof() {
			return nil, fmt.Errorf("pyre: unterminated character class")
		}
		r := p.peek()
		if r == ']' && !first {
			p.pos++
			break
		}
		first = false
		var lo rune
		if r == '\\' {
			p.pos++
			if p.eof() {
				return nil, fmt.Errorf("pyre: trailing backslash in class")
			}
			switch p.peek() {
			case 'd', 'D', 's', 'S', 'w', 'W':
				cls.perl = append(cls.perl, byte(p.peek()))
				p.pos++
				continue
			case 'b':
				p.pos++
				lo = 8
			default:
				var err error
				lo, err = p.escapedRune()
				if err != nil {
					return nil, err
				}
			}
		} else {
			lo = r
			p.pos++
		}
		hi := lo
		if p.pos+1 < len(p.pat) && p.peek() == '-' && p.pat[p.pos+1] != ']' {
			p.pos++
			if p.peek() == '\\' {
				p.pos++
				var err error
				hi, err = p.escapedRune()
				if err != nil {
					return nil, err
				}
			} else {
				hi = p.peek()
				p.pos++
			}
		}
		cls.ranges = append(cls.ranges, rrange{lo, hi})
	}
	cls.finish()
	return cls, nil
}

func isVerboseSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' || r == '\v'
}

// QuoteMeta escapes regexp metacharacters the way Python's re.escape does.
func QuoteMeta(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if r < utf8.RuneSelf && !(r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)) {
			if r == 0 {
				sb.WriteString(`\x00`)
				continue
			}
			sb.WriteByte('\\')
		}
		sb.WriteRune(r)
	}
	return sb.String()
}
