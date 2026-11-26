package twig

import (
	"strconv"
	"strings"
	"unicode"
)

// jsRegexp is a regular expression with JavaScript semantics. Only the subset
// the `matches` operator needs is supported: the engine backtracks over UTF-16
// code units, like a regular expression without the unicode flag.
type jsRegexp struct {
	root       reNode
	groupCount int
	ignoreCase bool
	multiline  bool
	dotAll     bool
}

type reNode interface{}

type reSeq struct{ items []reNode }

type reAlt struct{ options []reNode }

type reClass struct {
	ranges []reRange
	negate bool
}

type reRange struct{ lo, hi uint16 }

type reDot struct{}

type reStart struct{}

type reEnd struct{}

type reWordBoundary struct{ negate bool }

type reGroup struct {
	idx  int
	node reNode
}

type reLook struct {
	node   reNode
	behind bool
	negate bool
}

type reRepeat struct {
	node     reNode
	min, max int
	lazy     bool
}

type reBackref struct{ idx int }

// regexSyntaxError builds the SyntaxError the engine reports.
func regexSyntaxError(body, flags, reason string) *thrown {
	return &thrown{
		name:    "SyntaxError",
		message: "Invalid regular expression: /" + body + "/" + flags + ": " + reason,
	}
}

type reParser struct {
	src    []uint16
	pos    int
	groups int
	body   string
	flags  string
}

func (p *reParser) fail(reason string) {
	panic(regexSyntaxError(p.body, p.flags, reason))
}

func (p *reParser) eof() bool { return p.pos >= len(p.src) }

func (p *reParser) peek() uint16 {
	if p.eof() {
		return 0
	}
	return p.src[p.pos]
}

func (p *reParser) next() uint16 {
	c := p.peek()
	p.pos++
	return c
}

// compileJSRegexp compiles a regular expression body and flags.
func compileJSRegexp(body, flags string) *jsRegexp {
	for _, f := range flags {
		if !strings.ContainsRune("gimsuyd", f) {
			panic(regexSyntaxError(body, flags, "Invalid flags supplied to RegExp constructor '"+flags+"'"))
		}
	}

	p := &reParser{src: toUTF16(body), body: body, flags: flags}
	node := p.parseAlternation()
	if !p.eof() {
		if p.peek() == ')' {
			p.fail("Unmatched ')'")
		}
		p.fail("Unexpected character")
	}

	return &jsRegexp{
		root:       node,
		groupCount: p.groups,
		ignoreCase: strings.Contains(flags, "i"),
		multiline:  strings.Contains(flags, "m"),
		dotAll:     strings.Contains(flags, "s"),
	}
}

func (p *reParser) parseAlternation() reNode {
	options := []reNode{p.parseSequence()}
	for !p.eof() && p.peek() == '|' {
		p.next()
		options = append(options, p.parseSequence())
	}
	if len(options) == 1 {
		return options[0]
	}
	return &reAlt{options: options}
}

func (p *reParser) parseSequence() reNode {
	items := []reNode{}
	for !p.eof() && p.peek() != '|' && p.peek() != ')' {
		item := p.parseTerm()
		if item == nil {
			continue
		}
		items = append(items, item)
	}
	return &reSeq{items: items}
}

func (p *reParser) parseTerm() reNode {
	atom, quantifiable := p.parseAtom()

	if p.eof() {
		return atom
	}

	min, max, lazy, ok := p.parseQuantifier()
	if !ok {
		return atom
	}
	if !quantifiable {
		p.fail("Nothing to repeat")
	}
	if max >= 0 && min > max {
		p.fail("numbers out of order in {} quantifier")
	}

	return &reRepeat{node: atom, min: min, max: max, lazy: lazy}
}

func (p *reParser) parseQuantifier() (min, max int, lazy, ok bool) {
	switch p.peek() {
	case '*':
		p.next()
		min, max = 0, -1
	case '+':
		p.next()
		min, max = 1, -1
	case '?':
		p.next()
		min, max = 0, 1
	case '{':
		save := p.pos
		p.next()
		start := p.pos
		for !p.eof() && p.peek() >= '0' && p.peek() <= '9' {
			p.next()
		}
		if p.pos == start {
			p.pos = save
			return 0, 0, false, false
		}
		lo, _ := strconv.Atoi(fromUTF16(p.src[start:p.pos]))
		hi := lo
		if !p.eof() && p.peek() == ',' {
			p.next()
			s2 := p.pos
			for !p.eof() && p.peek() >= '0' && p.peek() <= '9' {
				p.next()
			}
			if p.pos == s2 {
				hi = -1
			} else {
				hi, _ = strconv.Atoi(fromUTF16(p.src[s2:p.pos]))
			}
		}
		if p.eof() || p.peek() != '}' {
			p.pos = save
			return 0, 0, false, false
		}
		p.next()
		min, max = lo, hi
	default:
		return 0, 0, false, false
	}

	if !p.eof() && p.peek() == '?' {
		p.next()
		lazy = true
	}
	return min, max, lazy, true
}

func (p *reParser) parseAtom() (reNode, bool) {
	c := p.next()
	switch c {
	case '^':
		return &reStart{}, false
	case '$':
		return &reEnd{}, false
	case '.':
		return &reDot{}, true
	case '(':
		return p.parseGroup(), true
	case '[':
		return p.parseClass(), true
	case '\\':
		return p.parseEscape(), true
	case ')':
		p.fail("Unmatched ')'")
	case '*', '+', '?':
		p.fail("Nothing to repeat")
	}
	return singleChar(c), true
}

func (p *reParser) parseGroup() reNode {
	if !p.eof() && p.peek() == '?' {
		p.next()
		switch p.peek() {
		case ':':
			p.next()
			node := p.parseAlternation()
			p.expect(')')
			return &reGroup{idx: 0, node: node}
		case '=':
			p.next()
			node := p.parseAlternation()
			p.expect(')')
			return &reLook{node: node}
		case '!':
			p.next()
			node := p.parseAlternation()
			p.expect(')')
			return &reLook{node: node, negate: true}
		case '<':
			p.next()
			switch p.peek() {
			case '=':
				p.next()
				node := p.parseAlternation()
				p.expect(')')
				return &reLook{node: node, behind: true}
			case '!':
				p.next()
				node := p.parseAlternation()
				p.expect(')')
				return &reLook{node: node, behind: true, negate: true}
			default:
				// A named group: the name is not used for matching.
				for !p.eof() && p.peek() != '>' {
					p.next()
				}
				p.expect('>')
				p.groups++
				idx := p.groups
				node := p.parseAlternation()
				p.expect(')')
				return &reGroup{idx: idx, node: node}
			}
		default:
			p.fail("Invalid group")
		}
	}

	p.groups++
	idx := p.groups
	node := p.parseAlternation()
	p.expect(')')
	return &reGroup{idx: idx, node: node}
}

func (p *reParser) expect(c uint16) {
	if p.eof() || p.peek() != c {
		if c == ')' {
			p.fail("Unterminated group")
		}
		p.fail("Invalid group")
	}
	p.next()
}

func (p *reParser) parseClass() reNode {
	cls := &reClass{}
	if !p.eof() && p.peek() == '^' {
		p.next()
		cls.negate = true
	}

	for {
		if p.eof() {
			p.fail("Unterminated character class")
		}
		if p.peek() == ']' {
			p.next()
			return cls
		}

		lo, isSet, set := p.parseClassAtom()
		if isSet {
			cls.ranges = append(cls.ranges, set...)
			continue
		}

		if !p.eof() && p.peek() == '-' && p.pos+1 < len(p.src) && p.src[p.pos+1] != ']' {
			p.next()
			hi, isSet2, set2 := p.parseClassAtom()
			if isSet2 {
				cls.ranges = append(cls.ranges, reRange{lo, lo}, reRange{'-', '-'})
				cls.ranges = append(cls.ranges, set2...)
				continue
			}
			if hi < lo {
				p.fail("Range out of order in character class")
			}
			cls.ranges = append(cls.ranges, reRange{lo, hi})
			continue
		}

		cls.ranges = append(cls.ranges, reRange{lo, lo})
	}
}

// parseClassAtom parses one element of a character class. When the element is
// a predefined class the ranges are returned instead of a single character.
func (p *reParser) parseClassAtom() (uint16, bool, []reRange) {
	c := p.next()
	if c != '\\' {
		return c, false, nil
	}
	if p.eof() {
		p.fail("\\ at end of pattern")
	}
	e := p.next()
	switch e {
	case 'd':
		return 0, true, digitRanges
	case 'D':
		return 0, true, negateRanges(digitRanges)
	case 'w':
		return 0, true, wordRanges
	case 'W':
		return 0, true, negateRanges(wordRanges)
	case 's':
		return 0, true, spaceRanges
	case 'S':
		return 0, true, negateRanges(spaceRanges)
	case 'b':
		return 0x08, false, nil
	case 'n':
		return '\n', false, nil
	case 'r':
		return '\r', false, nil
	case 't':
		return '\t', false, nil
	case 'f':
		return '\f', false, nil
	case 'v':
		return 0x0B, false, nil
	case '0':
		return 0, false, nil
	case 'x':
		return p.readHex(2), false, nil
	case 'u':
		return p.readHex(4), false, nil
	case 'c':
		if !p.eof() {
			letter := p.peek()
			if (letter >= 'a' && letter <= 'z') || (letter >= 'A' && letter <= 'Z') {
				p.next()
				return letter % 32, false, nil
			}
		}
		return '\\', false, nil
	}
	return e, false, nil
}

func (p *reParser) readHex(n int) uint16 {
	value := 0
	for i := 0; i < n; i++ {
		if p.eof() {
			p.fail("Invalid escape")
		}
		d := digitValue(byte(p.next()))
		if d < 0 || d > 15 {
			p.fail("Invalid escape")
		}
		value = value*16 + d
	}
	return uint16(value)
}

func (p *reParser) parseEscape() reNode {
	if p.eof() {
		p.fail("\\ at end of pattern")
	}
	c := p.peek()
	switch {
	case c == 'b':
		p.next()
		return &reWordBoundary{}
	case c == 'B':
		p.next()
		return &reWordBoundary{negate: true}
	case c >= '1' && c <= '9':
		start := p.pos
		for !p.eof() && p.peek() >= '0' && p.peek() <= '9' {
			p.next()
		}
		idx, _ := strconv.Atoi(fromUTF16(p.src[start:p.pos]))
		return &reBackref{idx: idx}
	case c == 'k':
		p.next()
		if !p.eof() && p.peek() == '<' {
			for !p.eof() && p.peek() != '>' {
				p.next()
			}
			p.expect('>')
		}
		// Named backreferences are not resolved; match the empty string.
		return &reSeq{}
	}

	p.pos--
	ch, isSet, set := p.parseClassAtom()
	if isSet {
		return &reClass{ranges: set}
	}
	return singleChar(ch)
}

func singleChar(c uint16) reNode {
	return &reClass{ranges: []reRange{{c, c}}}
}

var digitRanges = []reRange{{'0', '9'}}
var wordRanges = []reRange{{'0', '9'}, {'A', 'Z'}, {'_', '_'}, {'a', 'z'}}
var spaceRanges = []reRange{
	{0x09, 0x0D}, {0x20, 0x20}, {0xA0, 0xA0}, {0x1680, 0x1680},
	{0x2000, 0x200A}, {0x2028, 0x2029}, {0x202F, 0x202F}, {0x205F, 0x205F},
	{0x3000, 0x3000}, {0xFEFF, 0xFEFF},
}
var lineTerminatorRanges = []reRange{{0x0A, 0x0A}, {0x0D, 0x0D}, {0x2028, 0x2029}}

func negateRanges(ranges []reRange) []reRange {
	var out []reRange
	var prev uint32
	sorted := append([]reRange{}, ranges...)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].lo < sorted[i].lo {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	for _, r := range sorted {
		if uint32(r.lo) > prev {
			out = append(out, reRange{uint16(prev), r.lo - 1})
		}
		prev = uint32(r.hi) + 1
	}
	if prev <= 0xFFFF {
		out = append(out, reRange{uint16(prev), 0xFFFF})
	}
	return out
}

// matcher holds the state of one match attempt.
type matcher struct {
	re       *jsRegexp
	input    []uint16
	captures []int
}

// test implements RegExp.prototype.test.
func (r *jsRegexp) test(s string) bool {
	input := toUTF16(s)
	m := &matcher{re: r, input: input, captures: make([]int, 2*(r.groupCount+1))}
	for start := 0; start <= len(input); start++ {
		for i := range m.captures {
			m.captures[i] = -1
		}
		if m.match(r.root, start, func(int) bool { return true }) {
			return true
		}
	}
	return false
}

func (m *matcher) match(node reNode, pos int, k func(int) bool) bool {
	switch n := node.(type) {
	case *reSeq:
		return m.matchSeq(n.items, pos, k)

	case *reAlt:
		for _, option := range n.options {
			saved := append([]int{}, m.captures...)
			if m.match(option, pos, k) {
				return true
			}
			copy(m.captures, saved)
		}
		return false

	case *reClass:
		if pos >= len(m.input) {
			return false
		}
		if !m.classMatches(n, m.input[pos]) {
			return false
		}
		return k(pos + 1)

	case *reDot:
		if pos >= len(m.input) {
			return false
		}
		if !m.re.dotAll && inRanges(lineTerminatorRanges, m.input[pos]) {
			return false
		}
		return k(pos + 1)

	case *reStart:
		if pos == 0 {
			return k(pos)
		}
		if m.re.multiline && inRanges(lineTerminatorRanges, m.input[pos-1]) {
			return k(pos)
		}
		return false

	case *reEnd:
		if pos == len(m.input) {
			return k(pos)
		}
		if m.re.multiline && inRanges(lineTerminatorRanges, m.input[pos]) {
			return k(pos)
		}
		return false

	case *reWordBoundary:
		before := pos > 0 && isWordUnit(m.input[pos-1])
		after := pos < len(m.input) && isWordUnit(m.input[pos])
		atBoundary := before != after
		if atBoundary == !n.negate {
			return k(pos)
		}
		return false

	case *reGroup:
		if n.idx == 0 {
			return m.match(n.node, pos, k)
		}
		savedStart := m.captures[2*n.idx]
		savedEnd := m.captures[2*n.idx+1]
		ok := m.match(n.node, pos, func(end int) bool {
			m.captures[2*n.idx] = pos
			m.captures[2*n.idx+1] = end
			if k(end) {
				return true
			}
			m.captures[2*n.idx] = savedStart
			m.captures[2*n.idx+1] = savedEnd
			return false
		})
		if !ok {
			m.captures[2*n.idx] = savedStart
			m.captures[2*n.idx+1] = savedEnd
		}
		return ok

	case *reLook:
		saved := append([]int{}, m.captures...)
		var found bool
		if n.behind {
			found = false
			for start := pos; start >= 0 && !found; start-- {
				found = m.match(n.node, start, func(end int) bool { return end == pos })
			}
		} else {
			found = m.match(n.node, pos, func(int) bool { return true })
		}
		if n.negate {
			copy(m.captures, saved)
			if found {
				return false
			}
			return k(pos)
		}
		if !found {
			copy(m.captures, saved)
			return false
		}
		return k(pos)

	case *reRepeat:
		return m.matchRepeat(n, pos, 0, k)

	case *reBackref:
		if n.idx > m.re.groupCount {
			return k(pos)
		}
		start, end := m.captures[2*n.idx], m.captures[2*n.idx+1]
		if start < 0 || end < 0 {
			return k(pos)
		}
		length := end - start
		if pos+length > len(m.input) {
			return false
		}
		for i := 0; i < length; i++ {
			if !m.unitsEqual(m.input[start+i], m.input[pos+i]) {
				return false
			}
		}
		return k(pos + length)
	}

	return k(pos)
}

func (m *matcher) matchSeq(items []reNode, pos int, k func(int) bool) bool {
	if len(items) == 0 {
		return k(pos)
	}
	return m.match(items[0], pos, func(next int) bool {
		return m.matchSeq(items[1:], next, k)
	})
}

func (m *matcher) matchRepeat(n *reRepeat, pos, count int, k func(int) bool) bool {
	canMore := n.max < 0 || count < n.max

	tryMore := func() bool {
		if !canMore {
			return false
		}
		return m.match(n.node, pos, func(next int) bool {
			if next == pos && count >= n.min {
				// Avoid looping forever on empty matches.
				return false
			}
			return m.matchRepeat(n, next, count+1, k)
		})
	}

	if count < n.min {
		return tryMore()
	}

	if n.lazy {
		if k(pos) {
			return true
		}
		return tryMore()
	}

	if tryMore() {
		return true
	}
	return k(pos)
}

func (m *matcher) classMatches(cls *reClass, unit uint16) bool {
	inside := inRanges(cls.ranges, unit)
	if !inside && m.re.ignoreCase {
		for _, variant := range caseVariants(unit) {
			if inRanges(cls.ranges, variant) {
				inside = true
				break
			}
		}
	}
	if cls.negate {
		return !inside
	}
	return inside
}

func (m *matcher) unitsEqual(a, b uint16) bool {
	if a == b {
		return true
	}
	if !m.re.ignoreCase {
		return false
	}
	return canonicalizeUnit(a) == canonicalizeUnit(b)
}

func caseVariants(unit uint16) []uint16 {
	r := rune(unit)
	var out []uint16
	if up := unicode.ToUpper(r); up != r && up <= 0xFFFF {
		out = append(out, uint16(up))
	}
	if low := unicode.ToLower(r); low != r && low <= 0xFFFF {
		out = append(out, uint16(low))
	}
	return out
}

// canonicalizeUnit implements the Canonicalize operation for case insensitive
// matching without the unicode flag.
func canonicalizeUnit(unit uint16) uint16 {
	r := rune(unit)
	up := unicode.ToUpper(r)
	if up > 0xFFFF {
		return unit
	}
	if r >= 128 && up < 128 {
		return unit
	}
	return uint16(up)
}

func inRanges(ranges []reRange, unit uint16) bool {
	for _, r := range ranges {
		if unit >= r.lo && unit <= r.hi {
			return true
		}
	}
	return false
}

func isWordUnit(unit uint16) bool {
	return inRanges(wordRanges, unit)
}

// parseRegexLiteral parses a regular expression written as /body/flags, as the
// matches operator expects.
func parseRegexLiteral(s string) *jsRegexp {
	units := toUTF16(s)
	if len(units) < 2 || units[0] != '/' {
		panic(typeError("Cannot read properties of null (reading '1')"))
	}

	for i := len(units) - 1; i >= 1; i-- {
		if units[i] != '/' {
			continue
		}
		body := units[1:i]
		flags := units[i+1:]
		if len(flags) > 1 {
			continue
		}
		if len(flags) == 1 && !strings.ContainsRune("gims", rune(flags[0])) {
			continue
		}
		if containsLineTerminator(body) {
			continue
		}
		return compileJSRegexp(fromUTF16(body), fromUTF16(flags))
	}

	panic(typeError("Cannot read properties of null (reading '1')"))
}

func containsLineTerminator(units []uint16) bool {
	for _, u := range units {
		if inRanges(lineTerminatorRanges, u) {
			return true
		}
	}
	return false
}
