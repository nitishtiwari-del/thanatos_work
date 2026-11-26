// Package jsregexp implements the regular expressions of JavaScript, which
// are the regular expressions of JSONata.
//
// Patterns are matched by backtracking over UTF-16 code units, so the
// features that a backtracking engine provides - backreferences and
// lookaround - are available, and the offsets reported by a match count code
// units, exactly as they do in JavaScript.
package jsregexp

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// Match describes one match of a pattern against a string.
type Match struct {
	// Start and End are the offsets of the match, in UTF-16 code units.
	Start int
	End   int
	// Text is the matched text.
	Text string
	// Groups holds the text captured by each capturing group, in order.
	// A group that did not take part in the match is nil.
	Groups []any
}

// Regexp is a compiled pattern.
type Regexp interface {
	// Exec returns the first match in s that starts at or after the given
	// offset, which counts UTF-16 code units, or nil if there is none.
	Exec(s string, start int) *Match
}

type nodeKind int

const (
	kindEmpty nodeKind = iota
	kindChar
	kindAny
	kindClass
	kindSeq
	kindAlt
	kindRepeat
	kindGroup
	kindBackref
	kindStart
	kindEnd
	kindWordBoundary
	kindLook
)

type node struct {
	kind     nodeKind
	ch       uint16
	class    *charClass
	children []*node
	min, max int // repeat bounds; max < 0 means unbounded
	greedy   bool
	group    int // capturing group number, 0 for none
	negate   bool
	behind   bool
	// groups contained within this node, used to clear captures at the
	// start of each iteration of a quantifier
	firstGroup, lastGroup int
}

type classItem struct {
	lo, hi uint16
	kind   byte // 0 for a range of code units, otherwise d, D, s, S, w or W
}

type charClass struct {
	negated bool
	items   []classItem
}

type compiled struct {
	root       *node
	groups     int
	ignoreCase bool
	multiline  bool
	dotAll     bool
}

// Compile compiles a pattern with the given flags, which are the flag
// letters of a JavaScript regular expression literal.
func Compile(pattern, flags string) (Regexp, error) {
	re := &compiled{}
	for _, flag := range flags {
		switch flag {
		case 'i':
			re.ignoreCase = true
		case 'm':
			re.multiline = true
		case 's':
			re.dotAll = true
		case 'g', 'y', 'u', 'd', 'v':
			// No effect on a single match attempt.
		default:
			return nil, fmt.Errorf("jsregexp: invalid flag %q", string(flag))
		}
	}
	p := &parser{src: toUTF16(pattern)}
	root, err := p.parseDisjunction()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.src) {
		return nil, fmt.Errorf("jsregexp: unexpected %q in pattern", string(rune(p.src[p.pos])))
	}
	re.root = root
	re.groups = p.groups
	return re, nil
}

// MustCompile is like Compile but panics if the pattern cannot be compiled.
func MustCompile(pattern, flags string) Regexp {
	re, err := Compile(pattern, flags)
	if err != nil {
		panic(err)
	}
	return re
}

type parser struct {
	src    []uint16
	pos    int
	groups int
	names  map[string]int
}

func (p *parser) peek() (uint16, bool) {
	if p.pos < len(p.src) {
		return p.src[p.pos], true
	}
	return 0, false
}

func (p *parser) eat(c uint16) bool {
	if p.pos < len(p.src) && p.src[p.pos] == c {
		p.pos++
		return true
	}
	return false
}

func (p *parser) parseDisjunction() (*node, error) {
	first, err := p.parseAlternative()
	if err != nil {
		return nil, err
	}
	alternatives := []*node{first}
	for p.eat('|') {
		next, err := p.parseAlternative()
		if err != nil {
			return nil, err
		}
		alternatives = append(alternatives, next)
	}
	if len(alternatives) == 1 {
		return alternatives[0], nil
	}
	return &node{kind: kindAlt, children: alternatives}, nil
}

func (p *parser) parseAlternative() (*node, error) {
	var terms []*node
	for {
		c, ok := p.peek()
		if !ok || c == '|' || c == ')' {
			break
		}
		term, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		if term != nil {
			terms = append(terms, term)
		}
	}
	switch len(terms) {
	case 0:
		return &node{kind: kindEmpty}, nil
	case 1:
		return terms[0], nil
	default:
		return &node{kind: kindSeq, children: terms}, nil
	}
}

func (p *parser) parseTerm() (*node, error) {
	start := p.groups
	atom, quantifiable, err := p.parseAtom()
	if err != nil {
		return nil, err
	}
	if atom == nil {
		return nil, nil
	}
	atom.firstGroup = start + 1
	atom.lastGroup = p.groups
	if !quantifiable {
		return atom, nil
	}
	min, max, greedy, found, err := p.parseQuantifier()
	if err != nil {
		return nil, err
	}
	if !found {
		return atom, nil
	}
	return &node{
		kind: kindRepeat, children: []*node{atom}, min: min, max: max, greedy: greedy,
		firstGroup: start + 1, lastGroup: p.groups,
	}, nil
}

func (p *parser) parseQuantifier() (min, max int, greedy, found bool, err error) {
	c, ok := p.peek()
	if !ok {
		return 0, 0, false, false, nil
	}
	switch c {
	case '*':
		p.pos++
		min, max = 0, -1
	case '+':
		p.pos++
		min, max = 1, -1
	case '?':
		p.pos++
		min, max = 0, 1
	case '{':
		save := p.pos
		p.pos++
		lo, haveLo := p.parseDecimal()
		if !haveLo {
			p.pos = save
			return 0, 0, false, false, nil
		}
		min, max = lo, lo
		if p.eat(',') {
			if hi, haveHi := p.parseDecimal(); haveHi {
				max = hi
			} else {
				max = -1
			}
		}
		if !p.eat('}') {
			p.pos = save
			return 0, 0, false, false, nil
		}
		if max >= 0 && max < min {
			return 0, 0, false, false, fmt.Errorf("jsregexp: numbers out of order in {} quantifier")
		}
	default:
		return 0, 0, false, false, nil
	}
	greedy = !p.eat('?')
	return min, max, greedy, true, nil
}

func (p *parser) parseDecimal() (int, bool) {
	start := p.pos
	value := 0
	for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
		value = value*10 + int(p.src[p.pos]-'0')
		p.pos++
	}
	return value, p.pos > start
}

// parseAtom parses one atom or assertion. The second result reports whether
// a quantifier may follow.
func (p *parser) parseAtom() (*node, bool, error) {
	c, ok := p.peek()
	if !ok {
		return nil, false, nil
	}
	switch c {
	case '^':
		p.pos++
		return &node{kind: kindStart}, false, nil
	case '$':
		p.pos++
		return &node{kind: kindEnd}, false, nil
	case '.':
		p.pos++
		return &node{kind: kindAny}, true, nil
	case '[':
		class, err := p.parseClass()
		if err != nil {
			return nil, false, err
		}
		return &node{kind: kindClass, class: class}, true, nil
	case '(':
		return p.parseGroup()
	case '\\':
		return p.parseAtomEscape()
	case '*', '+', '?':
		return nil, false, fmt.Errorf("jsregexp: nothing to repeat")
	default:
		p.pos++
		return &node{kind: kindChar, ch: c}, true, nil
	}
}

func (p *parser) parseGroup() (*node, bool, error) {
	p.pos++ // (
	capture := 0
	var lookahead, lookbehind, negate bool
	if p.eat('?') {
		switch {
		case p.eat(':'):
		case p.eat('='):
			lookahead = true
		case p.eat('!'):
			lookahead, negate = true, true
		case p.eat('<'):
			switch {
			case p.eat('='):
				lookbehind = true
			case p.eat('!'):
				lookbehind, negate = true, true
			default:
				name, err := p.parseGroupName()
				if err != nil {
					return nil, false, err
				}
				p.groups++
				capture = p.groups
				if p.names == nil {
					p.names = map[string]int{}
				}
				p.names[name] = capture
			}
		default:
			return nil, false, fmt.Errorf("jsregexp: invalid group")
		}
	} else {
		p.groups++
		capture = p.groups
	}
	body, err := p.parseDisjunction()
	if err != nil {
		return nil, false, err
	}
	if !p.eat(')') {
		return nil, false, fmt.Errorf("jsregexp: unterminated group")
	}
	if lookahead || lookbehind {
		return &node{kind: kindLook, children: []*node{body}, negate: negate, behind: lookbehind}, true, nil
	}
	return &node{kind: kindGroup, children: []*node{body}, group: capture}, true, nil
}

func (p *parser) parseGroupName() (string, error) {
	var name []uint16
	for {
		c, ok := p.peek()
		if !ok {
			return "", fmt.Errorf("jsregexp: unterminated group name")
		}
		p.pos++
		if c == '>' {
			break
		}
		name = append(name, c)
	}
	return fromUTF16(name), nil
}

func (p *parser) parseAtomEscape() (*node, bool, error) {
	p.pos++ // backslash
	c, ok := p.peek()
	if !ok {
		return nil, false, fmt.Errorf("jsregexp: trailing backslash")
	}
	switch c {
	case 'b':
		p.pos++
		return &node{kind: kindWordBoundary}, false, nil
	case 'B':
		p.pos++
		return &node{kind: kindWordBoundary, negate: true}, false, nil
	case 'd', 'D', 's', 'S', 'w', 'W':
		p.pos++
		return &node{kind: kindClass, class: &charClass{items: []classItem{{kind: byte(c)}}}}, true, nil
	case 'k':
		p.pos++
		if !p.eat('<') {
			return nil, false, fmt.Errorf("jsregexp: invalid named backreference")
		}
		name, err := p.parseGroupName()
		if err != nil {
			return nil, false, err
		}
		index, ok := p.names[name]
		if !ok {
			// A reference to a group that is defined later in the pattern.
			index = p.findGroupName(name)
			if index == 0 {
				return nil, false, fmt.Errorf("jsregexp: unknown group name %q", name)
			}
		}
		return &node{kind: kindBackref, group: index}, true, nil
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		value, _ := p.parseDecimal()
		return &node{kind: kindBackref, group: value}, true, nil
	default:
		ch, err := p.parseCharacterEscape()
		if err != nil {
			return nil, false, err
		}
		return &node{kind: kindChar, ch: ch}, true, nil
	}
}

// findGroupName counts the capturing groups of the whole pattern to resolve a
// reference to a group that is defined later.
func (p *parser) findGroupName(name string) int {
	count := 0
	for i := 0; i < len(p.src); i++ {
		switch p.src[i] {
		case '\\':
			i++
		case '(':
			if i+1 < len(p.src) && p.src[i+1] == '?' {
				if i+3 < len(p.src) && p.src[i+2] == '<' && p.src[i+3] != '=' && p.src[i+3] != '!' {
					count++
					var got []uint16
					for j := i + 4; j < len(p.src) && p.src[j] != '>'; j++ {
						got = append(got, p.src[j])
					}
					if fromUTF16(got) == name {
						return count
					}
				}
				continue
			}
			count++
		}
	}
	return 0
}

// parseCharacterEscape parses the escape sequences that stand for a single
// character.
func (p *parser) parseCharacterEscape() (uint16, error) {
	c := p.src[p.pos]
	p.pos++
	switch c {
	case 'f':
		return '\f', nil
	case 'n':
		return '\n', nil
	case 'r':
		return '\r', nil
	case 't':
		return '\t', nil
	case 'v':
		return 0x0b, nil
	case '0':
		return 0, nil
	case 'c':
		if p.pos < len(p.src) {
			letter := p.src[p.pos]
			if (letter >= 'a' && letter <= 'z') || (letter >= 'A' && letter <= 'Z') {
				p.pos++
				return letter % 32, nil
			}
		}
		return '\\', nil
	case 'x':
		if p.pos+1 < len(p.src) {
			if value, ok := hexValue(p.src[p.pos : p.pos+2]); ok {
				p.pos += 2
				return uint16(value), nil
			}
		}
		return 'x', nil
	case 'u':
		if p.pos < len(p.src) && p.src[p.pos] == '{' {
			end := p.pos + 1
			for end < len(p.src) && p.src[end] != '}' {
				end++
			}
			if end < len(p.src) {
				if value, ok := hexValue(p.src[p.pos+1 : end]); ok {
					p.pos = end + 1
					return uint16(value), nil
				}
			}
			return 'u', nil
		}
		if p.pos+3 < len(p.src) {
			if value, ok := hexValue(p.src[p.pos : p.pos+4]); ok {
				p.pos += 4
				return uint16(value), nil
			}
		}
		return 'u', nil
	default:
		return c, nil
	}
}

func hexValue(units []uint16) (int, bool) {
	if len(units) == 0 {
		return 0, false
	}
	value := 0
	for _, u := range units {
		switch {
		case u >= '0' && u <= '9':
			value = value*16 + int(u-'0')
		case u >= 'a' && u <= 'f':
			value = value*16 + int(u-'a') + 10
		case u >= 'A' && u <= 'F':
			value = value*16 + int(u-'A') + 10
		default:
			return 0, false
		}
	}
	return value, true
}

func (p *parser) parseClass() (*charClass, error) {
	p.pos++ // [
	class := &charClass{}
	if p.eat('^') {
		class.negated = true
	}
	for {
		c, ok := p.peek()
		if !ok {
			return nil, fmt.Errorf("jsregexp: unterminated character class")
		}
		if c == ']' {
			p.pos++
			return class, nil
		}
		lo, shorthand, err := p.parseClassAtom()
		if err != nil {
			return nil, err
		}
		if shorthand != 0 {
			class.items = append(class.items, classItem{kind: shorthand})
			continue
		}
		// A range, unless the dash is the last character of the class.
		if p.pos+1 < len(p.src) && p.src[p.pos] == '-' && p.src[p.pos+1] != ']' {
			p.pos++
			hi, hiShorthand, err := p.parseClassAtom()
			if err != nil {
				return nil, err
			}
			if hiShorthand != 0 {
				class.items = append(class.items,
					classItem{lo: lo, hi: lo},
					classItem{lo: '-', hi: '-'},
					classItem{kind: hiShorthand})
				continue
			}
			if hi < lo {
				return nil, fmt.Errorf("jsregexp: range out of order in character class")
			}
			class.items = append(class.items, classItem{lo: lo, hi: hi})
			continue
		}
		class.items = append(class.items, classItem{lo: lo, hi: lo})
	}
}

// parseClassAtom parses one member of a character class. A shorthand class
// such as \d is reported by the second result.
func (p *parser) parseClassAtom() (uint16, byte, error) {
	c := p.src[p.pos]
	if c != '\\' {
		p.pos++
		return c, 0, nil
	}
	p.pos++
	if p.pos >= len(p.src) {
		return 0, 0, fmt.Errorf("jsregexp: trailing backslash")
	}
	switch next := p.src[p.pos]; next {
	case 'd', 'D', 's', 'S', 'w', 'W':
		p.pos++
		return 0, byte(next), nil
	case 'b':
		p.pos++
		return '\b', 0, nil
	default:
		ch, err := p.parseCharacterEscape()
		return ch, 0, err
	}
}

type matcher struct {
	re    *compiled
	input []uint16
	caps  []int
}

type continuation func(pos int) bool

func (re *compiled) Exec(s string, start int) *Match {
	input := toUTF16(s)
	if start < 0 {
		start = 0
	}
	if start > len(input) {
		return nil
	}
	m := &matcher{re: re, input: input, caps: make([]int, 2*(re.groups+1))}
	for pos := start; pos <= len(input); pos++ {
		for i := range m.caps {
			m.caps[i] = -1
		}
		m.caps[0] = pos
		end := -1
		if m.match(re.root, pos, func(at int) bool { end = at; return true }) {
			m.caps[1] = end
			return m.result()
		}
	}
	return nil
}

func (m *matcher) result() *Match {
	match := &Match{
		Start: m.caps[0],
		End:   m.caps[1],
		Text:  fromUTF16(m.input[m.caps[0]:m.caps[1]]),
	}
	for i := 1; i <= m.re.groups; i++ {
		lo, hi := m.caps[2*i], m.caps[2*i+1]
		if lo < 0 || hi < 0 {
			match.Groups = append(match.Groups, nil)
			continue
		}
		match.Groups = append(match.Groups, fromUTF16(m.input[lo:hi]))
	}
	return match
}

func (m *matcher) match(n *node, pos int, k continuation) bool {
	switch n.kind {
	case kindEmpty:
		return k(pos)
	case kindChar:
		if pos < len(m.input) && m.equal(m.input[pos], n.ch) {
			return k(pos + 1)
		}
		return false
	case kindAny:
		if pos < len(m.input) && (m.re.dotAll || !isLineTerminator(m.input[pos])) {
			return k(pos + 1)
		}
		return false
	case kindClass:
		if pos < len(m.input) && m.matchClass(n.class, m.input[pos]) {
			return k(pos + 1)
		}
		return false
	case kindSeq:
		return m.matchSeq(n.children, 0, pos, k)
	case kindAlt:
		saved := m.save()
		for _, child := range n.children {
			if m.match(child, pos, k) {
				return true
			}
			m.restore(saved)
		}
		return false
	case kindGroup:
		if n.group == 0 {
			// a group that does not capture
			return m.match(n.children[0], pos, k)
		}
		lo, hi := m.caps[2*n.group], m.caps[2*n.group+1]
		ok := m.match(n.children[0], pos, func(end int) bool {
			m.caps[2*n.group], m.caps[2*n.group+1] = pos, end
			return k(end)
		})
		if !ok {
			m.caps[2*n.group], m.caps[2*n.group+1] = lo, hi
		}
		return ok
	case kindRepeat:
		return m.matchRepeat(n, pos, 0, k)
	case kindBackref:
		return m.matchBackref(n, pos, k)
	case kindStart:
		if pos == 0 || (m.re.multiline && isLineTerminator(m.input[pos-1])) {
			return k(pos)
		}
		return false
	case kindEnd:
		if pos == len(m.input) || (m.re.multiline && isLineTerminator(m.input[pos])) {
			return k(pos)
		}
		return false
	case kindWordBoundary:
		before := pos > 0 && isWordChar(m.input[pos-1])
		after := pos < len(m.input) && isWordChar(m.input[pos])
		if (before != after) != n.negate {
			return k(pos)
		}
		return false
	case kindLook:
		return m.matchLook(n, pos, k)
	}
	return false
}

func (m *matcher) matchSeq(children []*node, index, pos int, k continuation) bool {
	if index == len(children) {
		return k(pos)
	}
	return m.match(children[index], pos, func(next int) bool {
		return m.matchSeq(children, index+1, next, k)
	})
}

func (m *matcher) matchRepeat(n *node, pos, count int, k continuation) bool {
	body := n.children[0]
	more := func() bool {
		saved := m.save()
		m.clearGroups(n.firstGroup, n.lastGroup)
		ok := m.match(body, pos, func(next int) bool {
			if next == pos && count >= n.min {
				// An iteration that consumes nothing would repeat for ever.
				return false
			}
			return m.matchRepeat(n, next, count+1, k)
		})
		if !ok {
			m.restore(saved)
		}
		return ok
	}
	if count < n.min {
		return more()
	}
	if n.max >= 0 && count >= n.max {
		return k(pos)
	}
	if n.greedy {
		if more() {
			return true
		}
		return k(pos)
	}
	if k(pos) {
		return true
	}
	return more()
}

func (m *matcher) matchBackref(n *node, pos int, k continuation) bool {
	if 2*n.group+1 >= len(m.caps) {
		return k(pos)
	}
	lo, hi := m.caps[2*n.group], m.caps[2*n.group+1]
	if lo < 0 || hi < 0 {
		// A group that has not taken part in the match matches the empty
		// string.
		return k(pos)
	}
	length := hi - lo
	if pos+length > len(m.input) {
		return false
	}
	for i := 0; i < length; i++ {
		if !m.equal(m.input[pos+i], m.input[lo+i]) {
			return false
		}
	}
	return k(pos + length)
}

func (m *matcher) matchLook(n *node, pos int, k continuation) bool {
	saved := m.save()
	matched := false
	if n.behind {
		// Try every start position that could end here.
		for start := pos; start >= 0 && !matched; start-- {
			m.restore(saved)
			matched = m.match(n.children[0], start, func(end int) bool { return end == pos })
		}
	} else {
		matched = m.match(n.children[0], pos, func(int) bool { return true })
	}
	if n.negate {
		m.restore(saved)
		if matched {
			return false
		}
		return k(pos)
	}
	if !matched {
		m.restore(saved)
		return false
	}
	if k(pos) {
		return true
	}
	m.restore(saved)
	return false
}

func (m *matcher) save() []int {
	saved := make([]int, len(m.caps))
	copy(saved, m.caps)
	return saved
}

func (m *matcher) restore(saved []int) {
	copy(m.caps, saved)
}

func (m *matcher) clearGroups(first, last int) {
	for g := first; g <= last; g++ {
		if 2*g+1 < len(m.caps) {
			m.caps[2*g], m.caps[2*g+1] = -1, -1
		}
	}
}

// equal compares two code units, honouring the ignore case flag.
func (m *matcher) equal(a, b uint16) bool {
	if a == b {
		return true
	}
	if !m.re.ignoreCase {
		return false
	}
	return canonicalize(a) == canonicalize(b)
}

// canonicalize maps a code unit to its upper case form, as case insensitive
// matching in JavaScript does.
func canonicalize(c uint16) uint16 {
	upper := unicode.ToUpper(rune(c))
	if upper > 0xffff {
		return c
	}
	if c >= 128 && upper < 128 {
		return c
	}
	return uint16(upper)
}

func (m *matcher) matchClass(class *charClass, c uint16) bool {
	matched := m.classContains(class, c)
	if !matched && m.re.ignoreCase {
		if upper := uint16(unicode.ToUpper(rune(c))); upper != c {
			matched = m.classContains(class, upper)
		}
		if !matched {
			if lower := uint16(unicode.ToLower(rune(c))); lower != c {
				matched = m.classContains(class, lower)
			}
		}
	}
	if class.negated {
		return !matched
	}
	return matched
}

func (m *matcher) classContains(class *charClass, c uint16) bool {
	for _, item := range class.items {
		switch item.kind {
		case 0:
			if c >= item.lo && c <= item.hi {
				return true
			}
		case 'd':
			if isDigit(c) {
				return true
			}
		case 'D':
			if !isDigit(c) {
				return true
			}
		case 'w':
			if isWordChar(c) {
				return true
			}
		case 'W':
			if !isWordChar(c) {
				return true
			}
		case 's':
			if isSpace(c) {
				return true
			}
		case 'S':
			if !isSpace(c) {
				return true
			}
		}
	}
	return false
}

func isDigit(c uint16) bool { return c >= '0' && c <= '9' }

func isWordChar(c uint16) bool {
	return c == '_' || isDigit(c) || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isSpace(c uint16) bool {
	switch c {
	case '\t', '\n', 0x0b, '\f', '\r', ' ', 0x00a0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return c >= 0x2000 && c <= 0x200a
}

func isLineTerminator(c uint16) bool {
	switch c {
	case '\n', '\r', 0x2028, 0x2029:
		return true
	}
	return false
}

// toUTF16 returns the UTF-16 code units of a string.
func toUTF16(s string) []uint16 {
	units := make([]uint16, 0, len(s))
	for i := 0; i < len(s); {
		if i+2 < len(s) && s[i] == 0xed && s[i+1] >= 0xa0 && s[i+1] <= 0xbf && s[i+2] >= 0x80 && s[i+2] <= 0xbf {
			units = append(units, uint16(rune(s[i]&0x0f)<<12|rune(s[i+1]&0x3f)<<6|rune(s[i+2]&0x3f)))
			i += 3
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r > 0xffff {
			hi, lo := utf16.EncodeRune(r)
			units = append(units, uint16(hi), uint16(lo))
		} else {
			units = append(units, uint16(r))
		}
		i += size
	}
	return units
}

// fromUTF16 returns the string holding the given UTF-16 code units.
func fromUTF16(units []uint16) string {
	var sb strings.Builder
	for i := 0; i < len(units); i++ {
		unit := units[i]
		switch {
		case unit >= 0xd800 && unit <= 0xdbff && i+1 < len(units) && units[i+1] >= 0xdc00 && units[i+1] <= 0xdfff:
			sb.WriteRune(utf16.DecodeRune(rune(unit), rune(units[i+1])))
			i++
		case unit >= 0xd800 && unit <= 0xdfff:
			cp := rune(unit)
			sb.Write([]byte{byte(0xe0 | (cp >> 12)), byte(0x80 | ((cp >> 6) & 0x3f)), byte(0x80 | (cp & 0x3f))})
		default:
			sb.WriteRune(rune(unit))
		}
	}
	return sb.String()
}
