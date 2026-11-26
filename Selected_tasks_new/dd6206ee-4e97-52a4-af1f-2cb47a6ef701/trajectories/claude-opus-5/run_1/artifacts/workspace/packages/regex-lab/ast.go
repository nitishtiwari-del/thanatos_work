// Package regexlab tests, explains and stresses JavaScript regular expressions. The parser
// accepts what RegExp accepts for the common constructs; anything it does not understand is
// kept as a literal token with a note.
package regexlab

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// NodeType is the kind of an AST node.
type NodeType int

// The node kinds the parser produces.
const (
	NodeAlternation NodeType = iota
	NodeSequence
	NodeGroup
	NodeQuantified
	NodeChar
	NodeClass
	NodeEscape
	NodeAnchor
)

// Node is one node of the pattern's syntax tree.
type Node struct {
	Type NodeType

	// Alternation and sequence children.
	Alternatives []*Node
	Items        []*Node

	// Group fields.
	Kind     string
	Name     string
	Body     *Node
	Index    int
	HasIndex bool

	// Quantifier fields.
	Min     int
	Max     int
	Bounded bool
	Lazy    bool

	// Leaf fields.
	Value       string
	Raw         string
	Negated     bool
	Members     []string
	EscapeKind  string
	Description string
	AnchorKind  string

	// Class members as matchable pieces, filled in for the engine.
	classItems []classItem
}

// SyntaxError is a pattern the parser cannot read.
type SyntaxError struct {
	Message  string
	Position int
}

func (e *SyntaxError) Error() string { return e.Message }

type parser struct {
	src        []rune
	pos        int
	groupCount int
	// emptyClass accepts [] and [^], which RegExp allows but the explainer's parser does not.
	emptyClass bool
}

// Parse reads a pattern and returns its syntax tree and the number of capturing groups.
func Parse(pattern string) (*Node, int, error) {
	return parseWith(pattern, false)
}

// parseForEngine parses a pattern the way RegExp reads it.
func parseForEngine(pattern string) (*Node, int, error) {
	return parseWith(pattern, true)
}

func parseWith(pattern string, emptyClass bool) (*Node, int, error) {
	p := &parser{src: []rune(pattern), emptyClass: emptyClass}
	ast, err := p.parseAlternation()
	if err != nil {
		return nil, 0, err
	}
	if !p.eof() && p.peek() == ')' {
		return nil, 0, &SyntaxError{Message: "unmatched )", Position: p.pos}
	}
	if !p.eof() {
		return nil, 0, &SyntaxError{Message: fmt.Sprintf("unexpected %s", jsval.Quote(string(p.peek()))), Position: p.pos}
	}
	return ast, p.groupCount, nil
}

func (p *parser) eof() bool  { return p.pos >= len(p.src) }
func (p *parser) peek() rune { return p.src[p.pos] }

func (p *parser) rest() string { return string(p.src[p.pos:]) }

func (p *parser) parseAlternation() (*Node, error) {
	first, err := p.parseSequence()
	if err != nil {
		return nil, err
	}
	alternatives := []*Node{first}
	for !p.eof() && p.peek() == '|' {
		p.pos++
		next, err := p.parseSequence()
		if err != nil {
			return nil, err
		}
		alternatives = append(alternatives, next)
	}
	if len(alternatives) == 1 {
		return alternatives[0], nil
	}
	return &Node{Type: NodeAlternation, Alternatives: alternatives}, nil
}

func (p *parser) parseSequence() (*Node, error) {
	items := []*Node{}
	for !p.eof() && p.peek() != '|' && p.peek() != ')' {
		atom, err := p.parseAtom()
		if err != nil {
			return nil, err
		}
		quantified, err := p.parseQuantifier(atom)
		if err != nil {
			return nil, err
		}
		items = append(items, quantified)
	}
	return &Node{Type: NodeSequence, Items: items}, nil
}

var bracedQuantifier = regexp.MustCompile(`^\{(\d+)(?:(,)(\d*))?\}`)

func (p *parser) parseQuantifier(atom *Node) (*Node, error) {
	if p.eof() {
		return atom, nil
	}
	start := p.pos
	var min, max int
	bounded := true
	switch c := p.peek(); c {
	case '*':
		min, bounded = 0, false
		p.pos++
	case '+':
		min, bounded = 1, false
		p.pos++
	case '?':
		min, max = 0, 1
		p.pos++
	case '{':
		m := bracedQuantifier.FindStringSubmatch(p.rest())
		if m == nil {
			return atom, nil
		}
		min, _ = strconv.Atoi(m[1])
		switch {
		case m[2] == "":
			max = min
		case m[3] == "":
			bounded = false
		default:
			max, _ = strconv.Atoi(m[3])
		}
		if bounded && max < min {
			return nil, &SyntaxError{Message: fmt.Sprintf("quantifier {%d,%d} has max below min", min, max), Position: p.pos}
		}
		p.pos += len([]rune(m[0]))
	default:
		return atom, nil
	}
	if atom.Type == NodeAnchor || atom.Type == NodeQuantified {
		return nil, &SyntaxError{Message: "nothing to repeat", Position: start}
	}
	lazy := false
	if !p.eof() && p.peek() == '?' {
		lazy = true
		p.pos++
	}
	return &Node{
		Type: NodeQuantified, Body: atom, Min: min, Max: max, Bounded: bounded, Lazy: lazy,
		Raw: string(p.src[start:p.pos]),
	}, nil
}

var namedGroup = regexp.MustCompile(`^\?<([A-Za-z_$][\w$]*)>`)

func (p *parser) parseAtom() (*Node, error) {
	c := p.peek()
	start := p.pos
	if c == '(' {
		p.pos++
		kind := "capture"
		name := ""
		switch {
		case strings.HasPrefix(p.rest(), "?:"):
			kind = "non-capture"
			p.pos += 2
		case strings.HasPrefix(p.rest(), "?="):
			kind = "lookahead"
			p.pos += 2
		case strings.HasPrefix(p.rest(), "?!"):
			kind = "negative-lookahead"
			p.pos += 2
		case strings.HasPrefix(p.rest(), "?<="):
			kind = "lookbehind"
			p.pos += 3
		case strings.HasPrefix(p.rest(), "?<!"):
			kind = "negative-lookbehind"
			p.pos += 3
		case strings.HasPrefix(p.rest(), "?<"):
			m := namedGroup.FindStringSubmatch(p.rest())
			if m == nil {
				return nil, &SyntaxError{Message: "invalid group name", Position: p.pos}
			}
			kind = "named"
			name = m[1]
			p.pos += len([]rune(m[0]))
		case !p.eof() && p.peek() == '?':
			return nil, &SyntaxError{Message: "unsupported group modifier", Position: p.pos}
		}
		node := &Node{Type: NodeGroup, Kind: kind, Name: name}
		if kind == "capture" || kind == "named" {
			p.groupCount++
			node.Index = p.groupCount
			node.HasIndex = true
		}
		body, err := p.parseAlternation()
		if err != nil {
			return nil, err
		}
		node.Body = body
		if p.eof() || p.peek() != ')' {
			return nil, &SyntaxError{Message: "unterminated group", Position: start}
		}
		p.pos++
		return node, nil
	}
	switch c {
	case '[':
		return p.parseClass()
	case '\\':
		return p.parseEscape()
	case '^':
		p.pos++
		return &Node{Type: NodeAnchor, AnchorKind: "start", Raw: "^"}, nil
	case '$':
		p.pos++
		return &Node{Type: NodeAnchor, AnchorKind: "end", Raw: "$"}, nil
	case '.':
		p.pos++
		return &Node{Type: NodeEscape, EscapeKind: "any", Raw: ".",
			Description: "any character except line terminators (any character at all with the s flag)"}, nil
	case ')':
		return nil, &SyntaxError{Message: "unmatched )", Position: p.pos}
	case '*', '+', '?':
		return nil, &SyntaxError{Message: "nothing to repeat", Position: p.pos}
	}
	p.pos++
	return &Node{Type: NodeChar, Value: string(c), Raw: string(c)}, nil
}

func (p *parser) parseClass() (*Node, error) {
	start := p.pos
	p.pos++
	negated := false
	if !p.eof() && p.peek() == '^' {
		negated = true
		p.pos++
	}
	members := []string{}
	items := []classItem{}
	first := true
	for !p.eof() && (p.peek() != ']' || (first && !p.emptyClass)) {
		first = false
		var item string
		var piece classItem
		if p.peek() == '\\' {
			escape, err := p.parseEscape()
			if err != nil {
				return nil, err
			}
			if escape.Type == NodeEscape {
				item = escape.Description
			} else {
				item = escape.Raw
			}
			piece = classItemOf(escape)
		} else {
			item = string(p.peek())
			piece = classItem{kind: classChar, lo: p.peek(), hi: p.peek()}
			p.pos++
		}
		if !p.eof() && p.peek() == '-' && p.pos+1 < len(p.src) && p.src[p.pos+1] != ']' {
			p.pos++
			var hi string
			var hiPiece classItem
			if p.peek() == '\\' {
				escape, err := p.parseEscape()
				if err != nil {
					return nil, err
				}
				hi = escape.Raw
				hiPiece = classItemOf(escape)
			} else {
				hi = string(p.peek())
				hiPiece = classItem{kind: classChar, lo: p.peek(), hi: p.peek()}
				p.pos++
			}
			members = append(members, fmt.Sprintf("%s to %s", item, hi))
			if piece.kind == classChar && hiPiece.kind == classChar {
				items = append(items, classItem{kind: classRange, lo: piece.lo, hi: hiPiece.lo})
			} else {
				items = append(items, piece, hiPiece)
			}
			continue
		}
		members = append(members, item)
		items = append(items, piece)
	}
	if p.eof() {
		return nil, &SyntaxError{Message: "unterminated character class", Position: start}
	}
	p.pos++
	return &Node{
		Type: NodeClass, Negated: negated, Raw: string(p.src[start:p.pos]),
		Members: members, classItems: items,
	}, nil
}

var (
	unicodeProperty  = regexp.MustCompile(`^\{([^}]+)\}`)
	namedBackref     = regexp.MustCompile(`^<([^>]+)>`)
	digitRune        = regexp.MustCompile(`^\d$`)
	simpleEscapeDocs = map[string]struct {
		kind        string
		description string
	}{
		"d": {"digit", "a digit 0-9"},
		"D": {"non-digit", "any character that is not a digit"},
		"w": {"word", "a word character (letter, digit or underscore)"},
		"W": {"non-word", "any character that is not a word character"},
		"s": {"space", "a whitespace character"},
		"S": {"non-space", "any character that is not whitespace"},
	}
	namedChars = map[string]string{
		"n": "a newline", "r": "a carriage return", "t": "a tab", "f": "a form feed",
		"v": "a vertical tab", "0": "a NUL character",
	}
)

func (p *parser) parseEscape() (*Node, error) {
	start := p.pos
	p.pos++
	if p.eof() {
		return nil, &SyntaxError{Message: "pattern ends with a backslash", Position: start}
	}
	c := string(p.peek())
	p.pos++
	raw := func() string { return string(p.src[start:p.pos]) }
	if doc, ok := simpleEscapeDocs[c]; ok {
		return &Node{Type: NodeEscape, EscapeKind: doc.kind, Description: doc.description, Raw: raw()}, nil
	}
	switch {
	case c == "b":
		return &Node{Type: NodeAnchor, AnchorKind: "word-boundary", Raw: `\b`}, nil
	case c == "B":
		return &Node{Type: NodeAnchor, AnchorKind: "non-word-boundary", Raw: `\B`}, nil
	case c == "p" || c == "P":
		name := "?"
		if m := unicodeProperty.FindStringSubmatch(p.rest()); m != nil {
			p.pos += len([]rune(m[0]))
			name = m[1]
		}
		prefix := "a character with"
		if c == "P" {
			prefix = "any character without"
		}
		return &Node{Type: NodeEscape, EscapeKind: "unicode-property", Raw: raw(),
			Description: fmt.Sprintf("%s the Unicode property %s (needs the u or v flag)", prefix, name)}, nil
	case c == "k":
		name := "?"
		if m := namedBackref.FindStringSubmatch(p.rest()); m != nil {
			p.pos += len([]rune(m[0]))
			name = m[1]
		}
		return &Node{Type: NodeEscape, EscapeKind: "named-backreference", Raw: raw(),
			Description: fmt.Sprintf("the same text as group %s matched", name), Name: name}, nil
	case c >= "1" && c <= "9":
		for !p.eof() && digitRune.MatchString(string(p.peek())) {
			p.pos++
		}
		text := raw()
		return &Node{Type: NodeEscape, EscapeKind: "backreference", Raw: text,
			Description: fmt.Sprintf("the same text as group %s matched", text[1:]), Name: text[1:]}, nil
	}
	if value, ok := namedChars[c]; ok {
		return &Node{Type: NodeChar, Value: value, Raw: raw()}, nil
	}
	switch c {
	case "x":
		p.pos += 2
		if p.pos > len(p.src) {
			p.pos = len(p.src)
		}
		return &Node{Type: NodeChar, Value: fmt.Sprintf("the character with hex code %s", string(p.src[start+2:p.pos])), Raw: raw()}, nil
	case "u":
		if !p.eof() && p.peek() == '{' {
			end := indexRune(p.src[p.pos:], '}')
			if end == -1 {
				p.pos = len(p.src)
			} else {
				p.pos += end + 1
			}
		} else {
			p.pos += 4
			if p.pos > len(p.src) {
				p.pos = len(p.src)
			}
		}
		return &Node{Type: NodeChar, Value: fmt.Sprintf("the character with code point %s", string(p.src[start+2:p.pos])), Raw: raw()}, nil
	case "c":
		p.pos++
		if p.pos > len(p.src) {
			p.pos = len(p.src)
		}
		return &Node{Type: NodeChar, Value: fmt.Sprintf("control character %s", string(p.src[start+2:p.pos])), Raw: raw()}, nil
	}
	return &Node{Type: NodeChar, Value: c, Raw: raw()}, nil
}

func indexRune(runes []rune, want rune) int {
	for i, r := range runes {
		if r == want {
			return i
		}
	}
	return -1
}

// DescribeQuantifier renders a quantifier in English.
func DescribeQuantifier(min, max int, bounded, lazy bool) string {
	var s string
	switch {
	case min == 0 && !bounded:
		s = "zero or more times"
	case min == 1 && !bounded:
		s = "one or more times"
	case min == 0 && bounded && max == 1:
		s = "optionally (zero or one time)"
	case !bounded:
		s = fmt.Sprintf("at least %d times", min)
	case min == max:
		plural := "s"
		if min == 1 {
			plural = ""
		}
		s = fmt.Sprintf("exactly %d time%s", min, plural)
	default:
		s = fmt.Sprintf("between %d and %d times", min, max)
	}
	if lazy {
		return s + ", as few as possible (lazy)"
	}
	return s
}

var groupLabels = map[string]string{
	"non-capture":         "non-capturing group",
	"lookahead":           "lookahead: assert that what follows matches",
	"negative-lookahead":  "negative lookahead: assert that what follows does not match",
	"lookbehind":          "lookbehind: assert that what precedes matches",
	"negative-lookbehind": "negative lookbehind: assert that what precedes does not match",
}

var anchorLabels = map[string]string{
	"start":             "start of input (start of a line with the m flag)",
	"end":               "end of input (end of a line with the m flag)",
	"word-boundary":     "a word boundary",
	"non-word-boundary": "a position that is not a word boundary",
}

// Explain flattens the tree into indented explanation lines.
func Explain(node *Node, depth int, lines []string) []string {
	pad := strings.Repeat("  ", depth)
	switch node.Type {
	case NodeAlternation:
		lines = append(lines, fmt.Sprintf("%sone of the following %d alternatives:", pad, len(node.Alternatives)))
		for i, alternative := range node.Alternatives {
			lines = append(lines, fmt.Sprintf("%s  alternative %d:", pad, i+1))
			lines = Explain(alternative, depth+2, lines)
		}
	case NodeSequence:
		if len(node.Items) == 0 {
			lines = append(lines, pad+"(empty)")
		}
		for _, item := range node.Items {
			lines = Explain(item, depth, lines)
		}
	case NodeGroup:
		label := groupLabels[node.Kind]
		switch node.Kind {
		case "capture":
			label = fmt.Sprintf("capturing group %d", node.Index)
		case "named":
			label = fmt.Sprintf("named capturing group \"%s\" (group %d)", node.Name, node.Index)
		}
		lines = append(lines, pad+label+":")
		lines = Explain(node.Body, depth+1, lines)
	case NodeQuantified:
		lines = append(lines, fmt.Sprintf("%srepeat %s (%s):", pad, DescribeQuantifier(node.Min, node.Max, node.Bounded, node.Lazy), node.Raw))
		lines = Explain(node.Body, depth+1, lines)
	case NodeChar:
		if node.Raw == node.Value {
			lines = append(lines, pad+`the character "`+node.Value+`"`)
		} else {
			lines = append(lines, fmt.Sprintf("%s%s (%s)", pad, node.Value, node.Raw))
		}
	case NodeClass:
		kind := "one character from"
		if node.Negated {
			kind = "any character NOT in"
		}
		quoted := make([]string, 0, len(node.Members))
		for _, member := range node.Members {
			quoted = append(quoted, jsval.Quote(member))
		}
		lines = append(lines, fmt.Sprintf("%s%s the set: %s (%s)", pad, kind, strings.Join(quoted, ", "), node.Raw))
	case NodeEscape:
		lines = append(lines, fmt.Sprintf("%s%s (%s)", pad, node.Description, node.Raw))
	case NodeAnchor:
		lines = append(lines, fmt.Sprintf("%s%s (%s)", pad, anchorLabels[node.AnchorKind], node.Raw))
	}
	return lines
}

// Source renders a node back to pattern text.
func Source(node *Node) string {
	switch node.Type {
	case NodeChar, NodeClass, NodeEscape, NodeAnchor:
		return node.Raw
	case NodeQuantified:
		return Source(node.Body) + node.Raw
	case NodeGroup:
		open := map[string]string{
			"capture": "(", "non-capture": "(?:", "named": "(?<" + node.Name + ">",
			"lookahead": "(?=", "negative-lookahead": "(?!", "lookbehind": "(?<=", "negative-lookbehind": "(?<!",
		}[node.Kind]
		return open + Source(node.Body) + ")"
	case NodeAlternation:
		parts := make([]string, 0, len(node.Alternatives))
		for _, alternative := range node.Alternatives {
			parts = append(parts, Source(alternative))
		}
		return strings.Join(parts, "|")
	default:
		parts := make([]string, 0, len(node.Items))
		for _, item := range node.Items {
			parts = append(parts, Source(item))
		}
		return strings.Join(parts, "")
	}
}
