package nunjucks

import (
	"fmt"
	"strings"
)

// regexPattern is a compiled JavaScript regular expression.
type regexPattern struct {
	source     string
	global     bool
	ignoreCase bool
	multiline  bool
	sticky     bool
	dotAll     bool
	node       regexNode
	numGroups  int
}

// regexNode is a node in the parsed pattern tree.
type regexNode interface{}

// regexConcat matches a sequence of nodes.
type regexConcat struct{ parts []regexNode }

// regexAlternate matches any one of its branches.
type regexAlternate struct{ branches []regexNode }

// regexChar matches a single code unit.
type regexChar struct {
	ch    rune
	class *charClass
	any   bool // "."
}

// regexAnchor matches a position, not a character.
type regexAnchor struct {
	start bool // "^"
	end   bool // "$"
}

// regexRepeat matches a node zero or more times.
type regexRepeat struct {
	node regexNode
	min  int
	max  int // -1 for unbounded
	lazy bool
}

// regexGroup is a capture group.
type regexGroup struct {
	node regexNode
	// index is the group's capture index; 0 means a non capturing group.
	index int
	name  string
}

// regexLookaround matches without consuming input.
type regexLookaround struct {
	node     regexNode
	negative bool
	behind   bool
}

// regexBackref matches the text of an earlier capture group.
type regexBackref struct{ index int }

// charClass is a character class. Its members are ranges and shorthand
// classes, and the class itself may be negated.
type charClass struct {
	negated    bool
	ranges     []rune // pairs of inclusive bounds
	shorthands []shorthand
}

// shorthand is a \d, \w or \s member of a character class, which may itself
// be negated, as in [\S].
type shorthand struct {
	kind    string // "d", "w" or "s"
	negated bool
}

// parseRegexPattern compiles a JavaScript regular expression.
func parseRegexPattern(source, flags string) (*regexPattern, error) {
	p := &regexParser{src: []rune(source), flags: flags}
	p.parseFlags()
	node, err := p.parseAlternation()
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.src) {
		return nil, fmt.Errorf("Unmatched ')'")
	}
	return &regexPattern{
		source:     source,
		global:     p.global,
		ignoreCase: p.ignoreCase,
		multiline:  p.multiline,
		sticky:     p.sticky,
		dotAll:     p.dotAll,
		node:       node,
		numGroups:  p.numGroups,
	}, nil
}

// regexParser parses a pattern into a tree.
type regexParser struct {
	src        []rune
	pos        int
	numGroups  int
	flags      string
	global     bool
	ignoreCase bool
	multiline  bool
	sticky     bool
	dotAll     bool
}

func (p *regexParser) parseFlags() {
	for _, f := range []struct {
		flag   string
		target *bool
	}{
		{"g", &p.global},
		{"i", &p.ignoreCase},
		{"m", &p.multiline},
		{"y", &p.sticky},
		{"s", &p.dotAll},
	} {
		if strings.Contains(p.flags, f.flag) {
			*f.target = true
		}
	}
}

// peek returns the character at the current position.
func (p *regexParser) peek() rune {
	if p.pos < len(p.src) {
		return p.src[p.pos]
	}
	return 0
}

// next consumes and returns the character at the current position.
func (p *regexParser) next() rune {
	r := p.peek()
	p.pos++
	return r
}

// parseAlternation parses a top level alternation.
func (p *regexParser) parseAlternation() (regexNode, error) {
	var branches []regexNode
	for {
		branch, err := p.parseConcat()
		if err != nil {
			return nil, err
		}
		branches = append(branches, branch)
		if p.peek() == '|' {
			p.pos++
			continue
		}
		break
	}
	if len(branches) == 1 {
		return branches[0], nil
	}
	return &regexAlternate{branches: branches}, nil
}

// parseConcat parses a sequence of terms.
func (p *regexParser) parseConcat() (regexNode, error) {
	var parts []regexNode
	for {
		if p.pos >= len(p.src) || p.peek() == '|' || p.peek() == ')' {
			break
		}
		term, err := p.parseRepeat()
		if err != nil {
			return nil, err
		}
		if term != nil {
			parts = append(parts, term)
		}
	}
	if len(parts) == 1 {
		return parts[0], nil
	}
	return &regexConcat{parts: parts}, nil
}

// parseRepeat parses a term with any quantifier attached to it.
func (p *regexParser) parseRepeat() (regexNode, error) {
	term, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	if term == nil {
		return nil, nil
	}
	for {
		switch p.peek() {
		case '*':
			p.pos++
			node, err := p.quantifier(term, 0, -1)
			return node, err
		case '+':
			p.pos++
			return p.quantifier(term, 1, -1)
		case '?':
			p.pos++
			return p.quantifier(term, 0, 1)
		case '{':
			saved := p.pos
			if min, max, ok := p.parseBraces(); ok {
				node, err := p.quantifier(term, min, max)
				return node, err
			}
			p.pos = saved
			return term, nil
		}
		return term, nil
	}
}

// quantifier applies lazy handling and quantifier bounds to a term.
func (p *regexParser) quantifier(node regexNode, min, max int) (regexNode, error) {
	lazy := false
	if p.peek() == '?' {
		p.pos++
		lazy = true
	}
	if max != -1 && min > max {
		return nil, fmt.Errorf("numbers out of order in {} quantifier")
	}
	return &regexRepeat{node: node, min: min, max: max, lazy: lazy}, nil
}

// parseBraces parses a {n}, {n,} or {n,m} quantifier.
func (p *regexParser) parseBraces() (int, int, bool) {
	p.pos++ // consume '{'
	min, okMin := p.parseNumber()
	if !okMin {
		return 0, 0, false
	}
	max := min
	if p.peek() == ',' {
		p.pos++
		if p.peek() == '}' {
			max = -1
		} else {
			var okMax bool
			max, okMax = p.parseNumber()
			if !okMax {
				return 0, 0, false
			}
		}
	}
	if p.peek() != '}' {
		return 0, 0, false
	}
	p.pos++
	return min, max, true
}

// parseNumber reads decimal digits.
func (p *regexParser) parseNumber() (int, bool) {
	start := p.pos
	n := 0
	for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
		n = n*10 + int(p.src[p.pos]-'0')
		p.pos++
	}
	return n, p.pos > start
}

// parseTerm parses a single atom of the pattern.
func (p *regexParser) parseTerm() (regexNode, error) {
	switch r := p.peek(); {
	case r == '^':
		p.pos++
		return &regexAnchor{start: true}, nil
	case r == '$':
		p.pos++
		return &regexAnchor{end: true}, nil
	case r == '.':
		p.pos++
		return &regexChar{any: true}, nil
	case r == '[':
		return p.parseCharClass()
	case r == '(':
		return p.parseGroup()
	case r == '\\':
		return p.parseEscape(false)
	case r == '*', r == '+', r == '?':
		return nil, fmt.Errorf("Nothing to repeat")
	case r == 0:
		return nil, nil
	default:
		p.pos++
		return &regexChar{ch: r}, nil
	}
}

// parseGroup parses a group, capturing or otherwise.
func (p *regexParser) parseGroup() (regexNode, error) {
	p.pos++ // consume '('
	if p.peek() == '?' {
		p.pos++
		switch p.peek() {
		case ':':
			p.pos++
			node, err := p.parseAlternation()
			if err != nil {
				return nil, err
			}
			if err := p.expect(')'); err != nil {
				return nil, err
			}
			return &regexGroup{node: node}, nil
		case '=', '!':
			negative := p.peek() == '!'
			p.pos++
			node, err := p.parseAlternation()
			if err != nil {
				return nil, err
			}
			if err := p.expect(')'); err != nil {
				return nil, err
			}
			return &regexLookaround{node: node, negative: negative}, nil
		case '<':
			if p.pos+1 < len(p.src) && (p.src[p.pos+1] == '=' || p.src[p.pos+1] == '!') {
				negative := p.src[p.pos+1] == '!'
				p.pos += 2
				node, err := p.parseAlternation()
				if err != nil {
					return nil, err
				}
				if err := p.expect(')'); err != nil {
					return nil, err
				}
				return &regexLookaround{node: node, negative: negative, behind: true}, nil
			}
			// Named group: (?<name>...)
			p.pos++
			start := p.pos
			for p.pos < len(p.src) && p.src[p.pos] != '>' {
				p.pos++
			}
			name := string(p.src[start:p.pos])
			if p.pos >= len(p.src) {
				return nil, fmt.Errorf("Unterminated group")
			}
			p.pos++ // consume '>'
			p.numGroups++
			index := p.numGroups
			node, err := p.parseAlternation()
			if err != nil {
				return nil, err
			}
			if err := p.expect(')'); err != nil {
				return nil, err
			}
			return &regexGroup{node: node, index: index, name: name}, nil
		default:
			return nil, fmt.Errorf("Invalid group")
		}
	}
	p.numGroups++
	index := p.numGroups
	node, err := p.parseAlternation()
	if err != nil {
		return nil, err
	}
	if err := p.expect(')'); err != nil {
		return nil, err
	}
	return &regexGroup{node: node, index: index}, nil
}

// expect consumes the given character or fails.
func (p *regexParser) expect(r rune) error {
	if p.pos >= len(p.src) || p.src[p.pos] != r {
		return fmt.Errorf("Unterminated group")
	}
	p.pos++
	return nil
}

// parseEscape parses a backslash escape.
func (p *regexParser) parseEscape(inClass bool) (regexNode, error) {
	p.pos++ // consume '\'
	if p.pos >= len(p.src) {
		return nil, fmt.Errorf("Lone backslash at end")
	}
	r := p.next()
	switch r {
	case 'd', 'D', 'w', 'W', 's', 'S':
		sh, _ := builtinShorthand(r)
		return &regexChar{class: &charClass{shorthands: []shorthand{sh}}}, nil
	case 'b':
		if inClass {
			return &regexChar{ch: '\b'}, nil
		}
		return regexWordBoundary{}, nil
	case 'B':
		if inClass {
			return nil, fmt.Errorf("Invalid escape in class")
		}
		return regexWordBoundary{negated: true}, nil
	case 'n':
		return &regexChar{ch: '\n'}, nil
	case 't':
		return &regexChar{ch: '\t'}, nil
	case 'r':
		return &regexChar{ch: '\r'}, nil
	case 'f':
		return &regexChar{ch: '\f'}, nil
	case 'v':
		return &regexChar{ch: '\v'}, nil
	case '0':
		return &regexChar{ch: 0}, nil
	case 'x':
		if p.pos+1 < len(p.src) {
			h := hexVal(p.src[p.pos])*16 + hexVal(p.src[p.pos+1])
			if h < 0 {
				return nil, fmt.Errorf("Invalid hexadecimal escape")
			}
			p.pos += 2
			return &regexChar{ch: rune(h)}, nil
		}
		return nil, fmt.Errorf("Invalid hexadecimal escape")
	case 'u':
		if p.peek() == '{' {
			p.pos++
			start := p.pos
			for p.pos < len(p.src) && p.src[p.pos] != '}' {
				p.pos++
			}
			if p.pos >= len(p.src) {
				return nil, fmt.Errorf("Invalid unicode escape")
			}
			v := 0
			for _, c := range p.src[start:p.pos] {
				d := hexVal(c)
				if d < 0 {
					return nil, fmt.Errorf("Invalid unicode escape")
				}
				v = v*16 + d
			}
			p.pos++
			if v > 0x10FFFF {
				return nil, fmt.Errorf("Invalid unicode escape")
			}
			return &regexChar{ch: rune(v)}, nil
		}
		if p.pos+3 < len(p.src) {
			v := 0
			for i := 0; i < 4; i++ {
				d := hexVal(p.src[p.pos+i])
				if d < 0 {
					return nil, fmt.Errorf("Invalid unicode escape")
				}
				v = v*16 + d
			}
			p.pos += 4
			return &regexChar{ch: rune(v)}, nil
		}
		return nil, fmt.Errorf("Invalid unicode escape")
	case 'c':
		if p.pos < len(p.src) {
			c := p.next()
			return &regexChar{ch: c % 32}, nil
		}
		return nil, fmt.Errorf("Invalid control escape")
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		if inClass {
			return nil, fmt.Errorf("Invalid backreference in class")
		}
		n := int(r - '0')
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			candidate := n*10 + int(p.src[p.pos]-'0')
			if candidate > p.numGroups {
				break
			}
			n = candidate
			p.pos++
		}
		if n > p.numGroups {
			return nil, fmt.Errorf("Invalid backreference")
		}
		return &regexBackref{index: n}, nil
	}
	return &regexChar{ch: r}, nil
}

// hexVal converts a hexadecimal digit, or -1.
func hexVal(r rune) int {
	switch {
	case r >= '0' && r <= '9':
		return int(r - '0')
	case r >= 'a' && r <= 'f':
		return int(r-'a') + 10
	case r >= 'A' && r <= 'F':
		return int(r-'A') + 10
	}
	return -1
}

// regexWordBoundary matches a word boundary.
type regexWordBoundary struct{ negated bool }

// builtinShorthand reports the shorthand class of the \\d, \\D, \\w, \\W,
// \\s and \\S escapes.
func builtinShorthand(r rune) (shorthand, bool) {
	switch r {
	case 'd':
		return shorthand{kind: "d"}, true
	case 'D':
		return shorthand{kind: "d", negated: true}, true
	case 'w':
		return shorthand{kind: "w"}, true
	case 'W':
		return shorthand{kind: "w", negated: true}, true
	case 's':
		return shorthand{kind: "s"}, true
	case 'S':
		return shorthand{kind: "s", negated: true}, true
	}
	return shorthand{}, false
}

// parseCharClass parses a bracketed character class.
func (p *regexParser) parseCharClass() (regexNode, error) {
	p.pos++ // consume '['
	cc := &charClass{}
	if p.peek() == '^' {
		cc.negated = true
		p.pos++
	}
	for {
		if p.pos >= len(p.src) {
			return nil, fmt.Errorf("Unterminated character class")
		}
		if p.peek() == ']' {
			p.pos++
			return &regexChar{class: cc}, nil
		}
		lo, err := p.classAtom()
		if err != nil {
			return nil, err
		}
		if p.peek() == '-' && p.pos+1 < len(p.src) && p.src[p.pos+1] != ']' {
			p.pos++
			hi, err := p.classAtom()
			if err != nil {
				return nil, err
			}
			if lo.sh.kind != "" || hi.sh.kind != "" {
				// A class shorthand inside a range is an error.
				return nil, fmt.Errorf("Invalid character class")
			}
			if hi.ch < lo.ch {
				return nil, fmt.Errorf("Range out of order in character class")
			}
			cc.ranges = append(cc.ranges, lo.ch, hi.ch)
			continue
		}
		if lo.sh.kind != "" {
			cc.shorthands = append(cc.shorthands, lo.sh)
			continue
		}
		cc.ranges = append(cc.ranges, lo.ch, lo.ch)
	}
}

// classMember is one member of a character class: either a single
// character, which a range is built from, or a shorthand class.
type classMember struct {
	ch rune
	sh shorthand
}

// classAtom parses a single member of a character class.
func (p *regexParser) classAtom() (*classMember, error) {
	r := p.peek()
	if r == '\\' {
		p.pos++ // consume '\\'
		if p.pos >= len(p.src) {
			return nil, fmt.Errorf("Lone backslash at end")
		}
		escaped := p.next()
		if sh, ok := builtinShorthand(escaped); ok {
			return &classMember{sh: sh}, nil
		}
		return &classMember{ch: unescapeChar(escaped, p)}, nil
	}
	p.pos++
	return &classMember{ch: r}, nil
}

// unescapeChar resolves the escapes that are valid inside a class.
func unescapeChar(r rune, p *regexParser) rune {
	switch r {
	case 'n':
		return '\n'
	case 't':
		return '\t'
	case 'r':
		return '\r'
	case 'f':
		return '\f'
	case 'v':
		return '\v'
	case '0':
		return 0
	case 'b':
		return '\b'
	case 'x':
		if p.pos+1 < len(p.src) {
			h := hexVal(p.src[p.pos])*16 + hexVal(p.src[p.pos+1])
			p.pos += 2
			if h >= 0 {
				return rune(h)
			}
		}
	case 'u':
		if p.pos+3 < len(p.src) {
			v := 0
			for i := 0; i < 4; i++ {
				d := hexVal(p.src[p.pos+i])
				if d < 0 {
					break
				}
				v = v*16 + d
			}
			p.pos += 4
			return rune(v)
		}
	}
	return r
}

// containsRune reports whether the class accepts r, honouring case folding.
func (c *charClass) containsRune(r rune, ignoreCase bool) bool {
	hit := c.hit(r)
	if !hit && ignoreCase {
		if alt, ok := foldCase(r); ok {
			hit = c.hit(alt)
		}
	}
	if c.negated {
		return !hit
	}
	return hit
}

// hit reports whether any member of the class matches r.
func (c *charClass) hit(r rune) bool {
	for i := 0; i+1 < len(c.ranges); i += 2 {
		if r >= c.ranges[i] && r <= c.ranges[i+1] {
			return true
		}
	}
	for _, sh := range c.shorthands {
		if shorthandMatches(sh, r) {
			return true
		}
	}
	return false
}

// shorthandMatches reports whether a shorthand class accepts r.
func shorthandMatches(sh shorthand, r rune) bool {
	hit := false
	switch sh.kind {
	case "d":
		hit = r >= '0' && r <= '9'
	case "w":
		hit = r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' ||
			r >= '0' && r <= '9' || r == '_'
	case "s":
		hit = isJSUnicodeSpace(r) || r == '\v' || r == '\f'
	}
	if sh.negated {
		return !hit
	}
	return hit
}

// foldCase returns the other case of r for case insensitive matching.
func foldCase(r rune) (rune, bool) {
	switch {
	case r >= 'a' && r <= 'z':
		return r - 32, true
	case r >= 'A' && r <= 'Z':
		return r + 32, true
	}
	lo := toLowerRune(r)
	if lo != r {
		return lo, true
	}
	up := toUpperRune(r)
	if up != r {
		return up, true
	}
	return r, false
}

func toLowerRune(r rune) rune {
	if r < 0x80 {
		if r >= 'A' && r <= 'Z' {
			return r + 32
		}
		return r
	}
	return r
}

func toUpperRune(r rune) rune {
	if r < 0x80 {
		if r >= 'a' && r <= 'z' {
			return r - 32
		}
		return r
	}
	return r
}
