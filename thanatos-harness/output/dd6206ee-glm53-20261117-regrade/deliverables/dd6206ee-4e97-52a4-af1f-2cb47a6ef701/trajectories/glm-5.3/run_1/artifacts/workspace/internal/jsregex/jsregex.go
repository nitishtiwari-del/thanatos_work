// Package jsregex implements JavaScript regular expressions: a parser that
// reports V8's syntax errors and a backtracking matcher with the semantics of
// RegExp.prototype.exec (capture groups, lastIndex, flags i m s u y,
// lookaround and backreferences). The AST is exported so patterns can be
// explained and inspected for catastrophic backtracking.
package jsregex

import (
	"fmt"
	"strconv"
	"strings"
)

// Flags are the RegExp flags this engine supports.
type Flags struct {
	IgnoreCase  bool // i
	Global      bool // g
	Multiline   bool // m
	DotAll      bool // s
	Unicode     bool // u
	UnicodeSets bool // v
	Sticky      bool // y
	HasIndices  bool // d
}

// ParseFlags splits a flag string, reporting the first unknown flag.
func ParseFlags(s string) (Flags, error) {
	var f Flags
	for _, c := range s {
		switch c {
		case 'i':
			f.IgnoreCase = true
		case 'g':
			f.Global = true
		case 'm':
			f.Multiline = true
		case 's':
			f.DotAll = true
		case 'u':
			f.Unicode = true
		case 'v':
			f.UnicodeSets = true
		case 'y':
			f.Sticky = true
		case 'd':
			f.HasIndices = true
		default:
			return f, fmt.Errorf("Invalid flags supplied to RegExp constructor '%c'", c)
		}
	}
	return f, nil
}

// SyntaxError is a pattern V8 refuses, with V8's message.
type SyntaxError struct{ Message string }

func (e *SyntaxError) Error() string { return e.Message }

// --- AST ---

type Node interface{ isNode() }

// Char matches a single code point, a built-in class, or an assertion.
type Char struct {
	Value      rune
	Class      *ClassRef
	Dot        bool
	Anchor     AnchorKind
	IgnoreCase bool
}

// AnchorKind enumerates zero-width assertions.
type AnchorKind int

const (
	NoAnchor AnchorKind = iota
	AnchorStart
	AnchorEnd
	WordBoundary
	NotWordBoundary
)

// ClassRef refers to a built-in character class.
type ClassRef struct {
	Name    string // "d", "w", "s" or a \p{...} property
	Negated bool
	Unicode bool
}

// Class matches a character set [...] (including negated sets).
type Class struct {
	Negated    bool
	Ranges     []ClassRange
	Builtins   []ClassRef
	IgnoreCase bool
}

type ClassRange struct{ Lo, Hi rune }

// Group is (...), (?:...), or (?<name>...).
type Group struct {
	Index   int
	Name    string
	Body    Node
	Capture bool
}

// Backref matches the text an earlier capture group matched.
type Backref struct {
	Index      int
	Name       string
	Forward    bool // a reference to a group defined later in the pattern
	IgnoreCase bool
}

// Alt is alternation; Seq is a sequence.
type Alt struct{ Options []Node }
type Seq struct{ Terms []Node }

// Repeat is a quantified term; Max < 0 means unbounded.
type Repeat struct {
	Min, Max int
	Greedy   bool
	Body     Node
	// Groups holds the capture numbers inside Body, which every iteration
	// starts with cleared.
	Groups []int
}

// Look is a lookahead or lookbehind.
type Look struct {
	Behind, Negative bool
	Body             Node
}

func (*Char) isNode()    {}
func (*Class) isNode()   {}
func (*Group) isNode()   {}
func (*Backref) isNode() {}
func (*Alt) isNode()     {}
func (*Seq) isNode()     {}
func (*Repeat) isNode()  {}
func (*Look) isNode()    {}

// Regexp is a compiled pattern.
type Regexp struct {
	Source     string
	Flags      Flags
	AST        Node
	GroupCount int
	GroupNames map[int]string
}

// Compile parses pattern with flags, reporting V8's syntax error on failure.
func Compile(pattern string, flags Flags) (*Regexp, error) {
	p := &parser{src: []rune(pattern), flags: flags, groupNames: map[int]string{}}
	if flags.Unicode {
		p.src = []rune(pattern)
	}
	ast, err := p.parseAlt()
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.src) {
		if p.src[p.pos] == ')' {
			return nil, &SyntaxError{Message: fmt.Sprintf("Invalid regular expression: /%s/%s: Unmatched ')'", pattern, flagSuffix(flags))}
		}
		return nil, &SyntaxError{Message: fmt.Sprintf("Invalid regular expression: /%s/%s: Invalid regular expression", pattern, flagSuffix(flags))}
	}
	if err := p.resolveForwards(ast); err != nil {
		return nil, err
	}
	fillRepeatGroups(ast)
	return &Regexp{
		Source:     pattern,
		Flags:      flags,
		AST:        ast,
		GroupCount: p.groupCount,
		GroupNames: p.groupNames,
	}, nil
}

// resolveForwards binds forward named references to the groups that define
// them, rejecting the ones no group defines.
func (p *parser) resolveForwards(node Node) error {
	switch n := node.(type) {
	case *Backref:
		if !n.Forward {
			return nil
		}
		for idx, name := range p.groupNames {
			if name == n.Name {
				n.Index = idx
				n.Forward = false
				return nil
			}
		}
		return p.syntaxErrorAt("Invalid named capture referenced")
	case *Alt:
		for _, option := range n.Options {
			if err := p.resolveForwards(option); err != nil {
				return err
			}
		}
	case *Seq:
		for _, term := range n.Terms {
			if err := p.resolveForwards(term); err != nil {
				return err
			}
		}
	case *Group:
		return p.resolveForwards(n.Body)
	case *Repeat:
		return p.resolveForwards(n.Body)
	case *Look:
		return p.resolveForwards(n.Body)
	}
	return nil
}

func flagSuffix(f Flags) string {
	s := ""
	for _, c := range []struct {
		on bool
		ch byte
	}{{f.IgnoreCase, 'i'}, {f.Global, 'g'}, {f.Multiline, 'm'}, {f.DotAll, 's'}, {f.Unicode, 'u'}, {f.Sticky, 'y'}, {f.HasIndices, 'd'}} {
		if c.on {
			s += string(c.ch)
		}
	}
	return s
}

// parser turns a pattern into an AST.
type parser struct {
	src        []rune
	pos        int
	flags      Flags
	groupCount int
	groupNames map[int]string
}

func (p *parser) syntaxError(reason string) error {
	return &SyntaxError{Message: fmt.Sprintf("Invalid regular expression: /%s/%s: %s", string(p.src), flagSuffix(p.flags), reason)}
}

func (p *parser) syntaxErrorAt(reason string) error {
	return p.syntaxError(reason)
}

// fillRepeatGroups records the capture numbers inside each quantifier's body.
func fillRepeatGroups(node Node) {
	switch n := node.(type) {
	case *Repeat:
		n.Groups = bodyGroups(n.Body, nil)
		fillRepeatGroups(n.Body)
	case *Alt:
		for _, option := range n.Options {
			fillRepeatGroups(option)
		}
	case *Seq:
		for _, term := range n.Terms {
			fillRepeatGroups(term)
		}
	case *Group:
		fillRepeatGroups(n.Body)
	case *Look:
		fillRepeatGroups(n.Body)
	}
}

// bodyGroups lists the capture numbers a node contains.
func bodyGroups(node Node, out []int) []int {
	switch n := node.(type) {
	case *Group:
		if n.Capture {
			out = append(out, n.Index)
		}
		return bodyGroups(n.Body, out)
	case *Alt:
		for _, option := range n.Options {
			out = bodyGroups(option, out)
		}
	case *Seq:
		for _, term := range n.Terms {
			out = bodyGroups(term, out)
		}
	case *Repeat:
		return bodyGroups(n.Body, out)
	case *Look:
		return bodyGroups(n.Body, out)
	}
	return out
}

// parseAlt parses alternation: seq ('|' seq)*.
func (p *parser) parseAlt() (Node, error) {
	var options []Node
	for {
		seq, err := p.parseSeq()
		if err != nil {
			return nil, err
		}
		options = append(options, seq)
		if p.pos < len(p.src) && p.src[p.pos] == '|' {
			p.pos++
			continue
		}
		break
	}
	if len(options) == 1 {
		return options[0], nil
	}
	return &Alt{Options: options}, nil
}

// parseSeq parses a sequence of terms until '|' or ')' or the end.
func (p *parser) parseSeq() (Node, error) {
	var terms []Node
	for p.pos < len(p.src) && p.src[p.pos] != '|' && p.src[p.pos] != ')' {
		term, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		terms = append(terms, term)
	}
	if len(terms) == 0 {
		return &Seq{}, nil
	}
	if len(terms) == 1 {
		return terms[0], nil
	}
	return &Seq{Terms: terms}, nil
}

// parseTerm parses one atom with any number of quantifiers applied.
func (p *parser) parseTerm() (Node, error) {
	atom, err := p.parseAtom()
	if err != nil {
		return nil, err
	}
	for p.pos < len(p.src) {
		var min, max int
		switch p.src[p.pos] {
		case '*':
			min, max = 0, -1
		case '+':
			min, max = 1, -1
		case '?':
			min, max = 0, 1
		case '{':
			saved := p.pos
			q, ok, err := p.tryBraceQuantifier()
			if err != nil {
				return nil, err
			}
			if !ok {
				p.pos = saved
				return atom, nil
			}
			min, max = q.min, q.max
			// tryBraceQuantifier leaves p.pos on the closing brace.
		default:
			return atom, nil
		}
		if look, ok := atom.(*Look); ok && look.Behind {
			// V8 rejects a quantified lookbehind.
			return nil, p.syntaxError("Invalid quantifier")
		}
		if !quantifiable(atom) {
			return nil, p.syntaxError("Nothing to repeat")
		}
		p.pos++
		greedy := true
		if p.pos < len(p.src) && p.src[p.pos] == '?' {
			p.pos++
			greedy = false
		}
		atom = &Repeat{Min: min, Max: max, Greedy: greedy, Body: atom}
	}
	return atom, nil
}

type braceQuant struct{ min, max int }

// tryBraceQuantifier parses "{n}", "{n,}" or "{n,m}"; a '{' that does not start
// a quantifier is a literal brace, reported as not-a-quantifier.
func (p *parser) tryBraceQuantifier() (braceQuant, bool, error) {
	i := p.pos + 1
	start := i
	for i < len(p.src) && p.src[i] >= '0' && p.src[i] <= '9' {
		i++
	}
	if i == start {
		return braceQuant{}, false, nil
	}
	min, err := strconv.Atoi(string(p.src[start:i]))
	if err != nil {
		return braceQuant{}, false, nil
	}
	max := min
	if i < len(p.src) && p.src[i] == ',' {
		i++
		start2 := i
		for i < len(p.src) && p.src[i] >= '0' && p.src[i] <= '9' {
			i++
		}
		if i > start2 {
			max, _ = strconv.Atoi(string(p.src[start2:i]))
		} else {
			max = -1
		}
	}
	if i >= len(p.src) || p.src[i] != '}' {
		return braceQuant{}, false, nil
	}
	if max != -1 && max < min {
		return braceQuant{}, false, p.syntaxError("numbers out of order in {} quantifier")
	}
	p.pos = i
	return braceQuant{min: min, max: max}, true, nil
}

func quantifiable(n Node) bool {
	switch t := n.(type) {
	case *Char:
		return t.Anchor == NoAnchor
	case *Class, *Group, *Backref, *Look:
		return true
	}
	return false
}

// parseAtom parses one atom: a group, class, escape, literal or assertion.
func (p *parser) parseAtom() (Node, error) {
	if p.pos >= len(p.src) {
		return nil, p.syntaxError("Invalid regular expression")
	}
	c := p.src[p.pos]
	switch c {
	case '^':
		p.pos++
		return &Char{Anchor: AnchorStart}, nil
	case '$':
		p.pos++
		return &Char{Anchor: AnchorEnd}, nil
	case '.':
		p.pos++
		return &Char{Dot: true}, nil
	case '[':
		return p.parseClass()
	case '(':
		return p.parseGroup()
	case ')':
		return nil, p.syntaxError("Unmatched ')'")
	case '*', '+', '?':
		return nil, p.syntaxError("Nothing to repeat")
	case '{':
		saved := p.pos
		if _, ok, err := p.tryBraceQuantifier(); err == nil && ok {
			// A valid quantifier with nothing before it.
			p.pos = saved
			return nil, p.syntaxError("Nothing to repeat")
		}
		p.pos = saved + 1
		return &Char{Value: '{'}, nil
	case '\\':
		return p.parseEscape(false)
	default:
		p.pos++
		return &Char{Value: c, IgnoreCase: p.flags.IgnoreCase}, nil
	}
}

// parseGroup parses (, (?:, (?<name>, (?=, (?! and (?<= and (?<!.
func (p *parser) parseGroup() (Node, error) {
	// p.src[p.pos] == '('
	p.pos++
	// A bare "(" at the end is an unterminated group.
	if p.pos >= len(p.src) {
		return nil, p.syntaxError("Unterminated group")
	}
	capture := true
	name := ""
	var look *Look
	if p.src[p.pos] == '?' {
		p.pos++
		if p.pos >= len(p.src) {
			return nil, p.syntaxError("Invalid group")
		}
		switch p.src[p.pos] {
		case ':':
			p.pos++
			capture = false
		case '=':
			p.pos++
			capture = false
			look = &Look{}
		case '!':
			p.pos++
			capture = false
			look = &Look{Negative: true}
		case '<':
			if p.pos+1 < len(p.src) && (p.src[p.pos+1] == '=' || p.src[p.pos+1] == '!') {
				p.pos++
				neg := p.src[p.pos] == '!'
				p.pos++
				capture = false
				look = &Look{Behind: true, Negative: neg}
				break
			}
			p.pos++
			start := p.pos
			for p.pos < len(p.src) && p.src[p.pos] != '>' {
				p.pos++
			}
			if p.pos >= len(p.src) {
				return nil, p.syntaxError("Invalid capture group name")
			}
			name = string(p.src[start:p.pos])
			if !validGroupName(name) {
				return nil, p.syntaxError("Invalid capture group name")
			}
			p.pos++
		default:
			return nil, p.syntaxError("Invalid group")
		}
	}
	index := 0
	if capture {
		p.groupCount++
		index = p.groupCount
		if name != "" {
			for _, existing := range p.groupNames {
				if existing == name {
					return nil, p.syntaxError("Duplicate capture group name")
				}
			}
			p.groupNames[index] = name
		}
	}
	body, err := p.parseAlt()
	if err != nil {
		return nil, err
	}
	if p.pos >= len(p.src) || p.src[p.pos] != ')' {
		return nil, p.syntaxError("Unterminated group")
	}
	p.pos++
	if look != nil {
		look.Body = body
		return look, nil
	}
	return &Group{Index: index, Name: name, Body: body, Capture: capture}, nil
}

func validGroupName(name string) bool {
	if name == "" {
		return false
	}
	for i, c := range name {
		if i == 0 {
			if !(c == '$' || c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
				return false
			}
			continue
		}
		if !(c == '$' || c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c > 127) {
			return false
		}
	}
	return true
}

// parseClass parses a [...] character class.
func (p *parser) parseClass() (Node, error) {
	// p.src[p.pos] == '['
	p.pos++
	negated := false
	if p.pos < len(p.src) && p.src[p.pos] == '^' {
		negated = true
		p.pos++
	}
	class := &Class{Negated: negated, IgnoreCase: p.flags.IgnoreCase}
	for {
		if p.pos >= len(p.src) {
			return nil, p.syntaxError("Unterminated character class")
		}
		c := p.src[p.pos]
		if c == ']' {
			// A "]" right after "[" or "[^" closes an empty class, and one
			// after members closes them; a later "]" is a literal.
			p.pos++
			return class, nil
		}
		var lo rune
		memberIsEscape := false
		switch c {
		case '\\':
			node, err := p.parseEscape(true)
			if err != nil {
				return nil, err
			}
			ch, ok := node.(*Char)
			if !ok {
				return nil, p.syntaxError("Invalid character class")
			}
			if ch.Class != nil {
				class.Builtins = append(class.Builtins, *ch.Class)
				memberIsEscape = true
			} else {
				lo = ch.Value
			}
		default:
			p.pos++
			lo = c
		}
		if memberIsEscape {
			// A class escape cannot start a range, so a dash after one is a
			// literal.
			if p.pos < len(p.src) && p.src[p.pos] == '-' && p.pos+1 < len(p.src) && p.src[p.pos+1] != ']' {
				p.pos++
				class.Ranges = append(class.Ranges, ClassRange{Lo: '-', Hi: '-'})
			}
			continue
		}
		// A range: a-b (a literal dash at the end is a literal).
		if p.pos+1 < len(p.src) && p.src[p.pos] == '-' && p.src[p.pos+1] != ']' {
			p.pos++
			// A dash before a class escape is a literal too, and the escape
			// becomes its own member.
			saved := p.pos
			if p.pos < len(p.src) && p.src[p.pos] == '\\' {
				node, err := p.parseEscape(true)
				if err != nil {
					return nil, err
				}
				ch, ok := node.(*Char)
				if ok && ch.Class != nil {
					p.pos = saved
					class.Ranges = append(class.Ranges, ClassRange{Lo: lo, Hi: lo}, ClassRange{Lo: '-', Hi: '-'})
					continue
				}
				if !ok {
					return nil, p.syntaxError("Invalid character class")
				}
				if ch.Value < lo {
					return nil, p.syntaxError("Range out of order in character class")
				}
				class.Ranges = append(class.Ranges, ClassRange{Lo: lo, Hi: ch.Value})
				continue
			}
			hi, err := p.parseClassChar()
			if err != nil {
				return nil, err
			}
			if hi < lo {
				return nil, p.syntaxError("Range out of order in character class")
			}
			class.Ranges = append(class.Ranges, ClassRange{Lo: lo, Hi: hi})
			continue
		}
		if p.pos < len(p.src) && p.src[p.pos] == '-' && p.pos+1 < len(p.src) && p.src[p.pos+1] == ']' {
			// A trailing dash is a literal.
			p.pos++
			class.Ranges = append(class.Ranges, ClassRange{Lo: lo, Hi: lo})
			class.Ranges = append(class.Ranges, ClassRange{Lo: '-', Hi: '-'})
			continue
		}
		if p.pos < len(p.src) && p.src[p.pos] == '-' && p.pos+1 >= len(p.src) {
			return nil, p.syntaxError("Unterminated character class")
		}
		class.Ranges = append(class.Ranges, ClassRange{Lo: lo, Hi: lo})
	}
}

// parseClassChar parses one character inside a class after a '-'.
func (p *parser) parseClassChar() (rune, error) {
	if p.pos >= len(p.src) {
		return 0, p.syntaxError("Unterminated character class")
	}
	c := p.src[p.pos]
	if c == '\\' {
		node, err := p.parseEscape(true)
		if err != nil {
			return 0, err
		}
		ch, ok := node.(*Char)
		if !ok || ch.Class != nil {
			return 0, p.syntaxError("Invalid character class")
		}
		return ch.Value, nil
	}
	if c == ']' {
		return 0, p.syntaxError("Range out of order in character class")
	}
	p.pos++
	return c, nil
}

// parseEscape parses a backslash escape; inClass selects the character-class
// grammar (where \b is backspace and assertions are invalid).
func (p *parser) parseEscape(inClass bool) (Node, error) {
	// p.src[p.pos] == '\\'
	p.pos++
	if p.pos >= len(p.src) {
		return nil, p.syntaxError("\\ at end of pattern")
	}
	c := p.src[p.pos]
	p.pos++
	switch c {
	case 'd', 'D', 'w', 'W', 's', 'S':
		return &Char{Class: &ClassRef{Name: string(c)}}, nil
	case 'p', 'P':
		if !p.flags.Unicode && !p.flags.UnicodeSets {
			// Without the u or v flag \p and \P are identity escapes.
			return &Char{Value: c}, nil
		}
		if p.pos < len(p.src) && p.src[p.pos] == '{' {
			start := p.pos + 1
			end := start
			for end < len(p.src) && p.src[end] != '}' {
				end++
			}
			if end >= len(p.src) {
				return nil, p.syntaxError("Invalid property name")
			}
			name := string(p.src[start:end])
			p.pos = end + 1
			return &Char{Class: &ClassRef{Name: name, Unicode: true, Negated: c == 'P'}}, nil
		}
		if inClass {
			return &Char{Value: c}, nil
		}
		return nil, p.syntaxError("Invalid property name")
	case 'b':
		if inClass {
			return &Char{Value: 8}, nil // backspace
		}
		return &Char{Anchor: WordBoundary}, nil
	case 'B':
		if inClass {
			return nil, p.syntaxError("Invalid escape")
		}
		return &Char{Anchor: NotWordBoundary}, nil
	case 'n':
		return &Char{Value: '\n', IgnoreCase: p.flags.IgnoreCase}, nil
	case 'r':
		return &Char{Value: '\r', IgnoreCase: p.flags.IgnoreCase}, nil
	case 't':
		return &Char{Value: '\t', IgnoreCase: p.flags.IgnoreCase}, nil
	case 'f':
		return &Char{Value: '\f', IgnoreCase: p.flags.IgnoreCase}, nil
	case 'v':
		return &Char{Value: '\v', IgnoreCase: p.flags.IgnoreCase}, nil
	case '0':
		if p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			return nil, p.syntaxError("Invalid decimal escape")
		}
		return &Char{Value: 0}, nil
	case 'c':
		if p.pos < len(p.src) && ((p.src[p.pos] >= 'a' && p.src[p.pos] <= 'z') || (p.src[p.pos] >= 'A' && p.src[p.pos] <= 'Z')) {
			letter := p.src[p.pos]
			p.pos++
			return &Char{Value: letter % 32}, nil
		}
		if p.flags.Unicode {
			return nil, p.syntaxError("Invalid unicode escape")
		}
		return &Char{Value: '\\'}, nil
	case 'x':
		if p.pos+1 < len(p.src) && isHex(p.src[p.pos]) && isHex(p.src[p.pos+1]) {
			v := hexVal(p.src[p.pos])*16 + hexVal(p.src[p.pos+1])
			p.pos += 2
			return &Char{Value: rune(v)}, nil
		}
		if p.flags.Unicode {
			return nil, p.syntaxError("Invalid hexadecimal escape")
		}
		return &Char{Value: 'x'}, nil
	case 'u':
		if p.pos+1 < len(p.src) && p.src[p.pos] == '{' && p.flags.Unicode {
			end := p.pos + 1
			for end < len(p.src) && p.src[end] != '}' {
				end++
			}
			if end >= len(p.src) {
				return nil, p.syntaxError("Invalid unicode escape")
			}
			v, err := strconv.ParseInt(string(p.src[p.pos+1:end]), 16, 32)
			if err != nil {
				return nil, p.syntaxError("Invalid unicode escape")
			}
			if v > 0x10FFFF {
				return nil, p.syntaxError("Invalid unicode escape")
			}
			p.pos = end + 1
			return &Char{Value: rune(v)}, nil
		}
		if p.pos+3 < len(p.src) && isHex(p.src[p.pos]) && isHex(p.src[p.pos+1]) && isHex(p.src[p.pos+2]) && isHex(p.src[p.pos+3]) {
			v := hexVal(p.src[p.pos])*4096 + hexVal(p.src[p.pos+1])*256 + hexVal(p.src[p.pos+2])*16 + hexVal(p.src[p.pos+3])
			p.pos += 4
			return &Char{Value: rune(v)}, nil
		}
		if p.flags.Unicode {
			return nil, p.syntaxError("Invalid unicode escape")
		}
		return &Char{Value: 'u'}, nil
	case 'k':
		if p.pos < len(p.src) && p.src[p.pos] == '<' {
			start := p.pos + 1
			end := start
			for end < len(p.src) && p.src[end] != '>' {
				end++
			}
			if end < len(p.src) {
				name := string(p.src[start:end])
				p.pos = end + 1
				return p.namedBackref(name)
			}
		}
		return &Char{Value: 'k'}, nil
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		// A backreference, when the group exists; otherwise a legacy octal.
		idx := int(c - '0')
		if inClass {
			if p.flags.Unicode {
				return nil, p.syntaxError("Invalid decimal escape")
			}
			return &Char{Value: c}, nil
		}
		if idx <= p.groupCount {
			return &Backref{Index: idx, IgnoreCase: p.flags.IgnoreCase}, nil
		}
		if p.flags.Unicode {
			return nil, p.syntaxError("Invalid escape")
		}
		// Annex B octal escape: up to three digits.
		v := idx
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '7' && v < 32 {
			v = v*8 + int(p.src[p.pos]-'0')
			p.pos++
		}
		return &Char{Value: rune(v)}, nil
	default:
		if p.flags.Unicode {
			// In unicode mode only syntax characters may be escaped.
			if !isSyntaxChar(c) {
				return nil, p.syntaxError("Invalid escape")
			}
		}
		return &Char{Value: c, IgnoreCase: p.flags.IgnoreCase}, nil
	}
}

func (p *parser) namedBackref(name string) (Node, error) {
	for idx, n := range p.groupNames {
		if n == name {
			return &Backref{Index: idx, Name: name, IgnoreCase: p.flags.IgnoreCase}, nil
		}
	}
	// A forward reference to a group defined later in the pattern.
	return &Backref{Index: 0, Name: name, Forward: true, IgnoreCase: p.flags.IgnoreCase}, nil
}

func isHex(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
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

func isSyntaxChar(c rune) bool {
	switch c {
	case '^', '$', '\\', '.', '*', '+', '?', '(', ')', '[', ']', '{', '}', '|', '/':
		return true
	}
	return false
}

var _ = strings.TrimSpace
