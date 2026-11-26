// Package regexlab serves the regex-lab tools: testing a pattern against
// samples, explaining it and looking for catastrophic backtracking.
package regexlab

import (
	"strconv"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Node is one construct of a parsed pattern.
type Node interface{ isAstNode() }

type Alternation struct {
	Alternatives []Node
}

type Sequence struct {
	Items []Node
}

type Group struct {
	Kind  string // capture, non-capture, named, lookahead, negative-lookahead, lookbehind, negative-lookbehind
	Name  string
	Body  Node
	Index int // capture number, 0 when not capturing
}

type Quantified struct {
	Body Node
	Min  int
	Max  int // -1 for unbounded
	Lazy bool
	Raw  string
}

type CharNode struct {
	Value string
	Raw   string
}

type ClassNode struct {
	Negated bool
	Raw     string
	Members []string
}

type EscapeNode struct {
	Kind        string
	Raw         string
	Description string
}

type AnchorNode struct {
	Kind string // start, end, word-boundary, non-word-boundary
	Raw  string
}

func (*Alternation) isAstNode() {}
func (*Sequence) isAstNode()    {}
func (*Group) isAstNode()       {}
func (*Quantified) isAstNode()  {}
func (*CharNode) isAstNode()    {}
func (*ClassNode) isAstNode()   {}
func (*EscapeNode) isAstNode()  {}
func (*AnchorNode) isAstNode()  {}

// SyntaxError is a pattern the parser refuses, with its position.
type SyntaxError struct {
	Message  string
	Position int
}

func (e *SyntaxError) Error() string { return e.Message }

// astParser walks the pattern one rune at a time.
type astParser struct {
	src        []rune
	pos        int
	groupCount int
}

// Parse parses a pattern into an AST plus its capturing group count.
func Parse(pattern string) (Node, int, error) {
	p := &astParser{src: []rune(pattern)}
	ast, err := p.parseAlternation()
	if err != nil {
		return nil, 0, err
	}
	if p.pos < len(p.src) {
		if p.src[p.pos] == ')' {
			return nil, 0, &SyntaxError{Message: "unmatched )", Position: p.pos}
		}
		return nil, 0, &SyntaxError{Message: "unexpected " + jsQuote(string(p.src[p.pos])), Position: p.pos}
	}
	return ast, p.groupCount, nil
}

// jsQuote quotes a string the way JSON.stringify does.
func jsQuote(s string) string {
	text, err := jsval.Stringify(s, 0)
	if err != nil {
		return `"` + s + `"`
	}
	return text
}

func (p *astParser) eof() bool    { return p.pos >= len(p.src) }
func (p *astParser) peek() rune   { return p.src[p.pos] }
func (p *astParser) rest() []rune { return p.src[p.pos:] }

func (p *astParser) startsWith(s string) bool {
	return strings.HasPrefix(string(p.rest()), s)
}

func (p *astParser) syntaxError(message string, position int) error {
	return &SyntaxError{Message: message, Position: position}
}

func (p *astParser) parseAlternation() (Node, error) {
	alternatives := []Node{}
	first, err := p.parseSequence()
	if err != nil {
		return nil, err
	}
	alternatives = append(alternatives, first)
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
	return &Alternation{Alternatives: alternatives}, nil
}

func (p *astParser) parseSequence() (Node, error) {
	items := []Node{}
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
	return &Sequence{Items: items}, nil
}

func (p *astParser) parseQuantifier(atom Node) (Node, error) {
	if p.eof() {
		return atom, nil
	}
	start := p.pos
	c := p.peek()
	min, max := 0, -1
	switch c {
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
		m := braceMatch(string(p.rest()))
		if m == "" {
			return atom, nil
		}
		low, hasComma, high := parseBrace(m)
		min = low
		if !hasComma {
			max = low
		} else if high == "" {
			max = -1
		} else {
			n, err := strconv.Atoi(high)
			if err != nil {
				return nil, p.syntaxError("bad brace", start)
			}
			max = n
		}
		if max != -1 && max < min {
			return nil, p.syntaxError("quantifier {"+strconv.Itoa(min)+","+strconv.Itoa(max)+"} has max below min", p.pos)
		}
		p.pos += len([]rune(m))
	default:
		return atom, nil
	}
	if _, isAnchor := atom.(*AnchorNode); isAnchor {
		return nil, p.syntaxError("nothing to repeat", start)
	}
	if _, isQuant := atom.(*Quantified); isQuant {
		return nil, p.syntaxError("nothing to repeat", start)
	}
	lazy := false
	if !p.eof() && p.peek() == '?' {
		lazy = true
		p.pos++
	}
	return &Quantified{Body: atom, Min: min, Max: max, Lazy: lazy, Raw: string(p.src[start:p.pos])}, nil
}

// braceMatch returns the {n}/{n,}/{n,m} quantifier at the start of s.
func braceMatch(s string) string {
	// ^\{(\d+)(?:(,)(\d*))?\}
	if len(s) == 0 || s[0] != '{' {
		return ""
	}
	i := 1
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 1 {
		return ""
	}
	if i < len(s) && s[i] == '}' {
		return s[:i+1]
	}
	if i < len(s) && s[i] == ',' {
		j := i + 1
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j < len(s) && s[j] == '}' {
			return s[:j+1]
		}
	}
	return ""
}

func parseBrace(m string) (low int, hasComma bool, high string) {
	inner := strings.TrimSuffix(strings.TrimPrefix(m, "{"), "}")
	parts := strings.SplitN(inner, ",", 2)
	low, _ = strconv.Atoi(parts[0])
	if len(parts) == 2 {
		hasComma = true
		high = parts[1]
	}
	return low, hasComma, high
}

func (p *astParser) parseAtom() (Node, error) {
	c := p.peek()
	start := p.pos
	switch c {
	case '(':
		p.pos++
		kind := "capture"
		name := ""
		switch {
		case p.startsWith("?:"):
			kind = "non-capture"
			p.pos += 2
		case p.startsWith("?="):
			kind = "lookahead"
			p.pos += 2
		case p.startsWith("?!"):
			kind = "negative-lookahead"
			p.pos += 2
		case p.startsWith("?<="):
			kind = "lookbehind"
			p.pos += 3
		case p.startsWith("?<!"):
			kind = "negative-lookbehind"
			p.pos += 3
		case p.startsWith("?<"):
			p.pos += 2
			m := nameGroupMatch(string(p.rest()))
			if m == "" {
				return nil, p.syntaxError("invalid group name", p.pos)
			}
			kind = "named"
			name = m
			p.pos += len([]rune(m)) + 1
		case p.pos < len(p.src) && p.src[p.pos] == '?':
			return nil, p.syntaxError("unsupported group modifier", p.pos)
		}
		index := 0
		if kind == "capture" || kind == "named" {
			p.groupCount++
			index = p.groupCount
		}
		body, err := p.parseAlternation()
		if err != nil {
			return nil, err
		}
		if p.eof() || p.peek() != ')' {
			return nil, p.syntaxError("unterminated group", start)
		}
		p.pos++
		return &Group{Kind: kind, Name: name, Body: body, Index: index}, nil
	case '[':
		return p.parseClass()
	case '\\':
		return p.parseEscape()
	case '^':
		p.pos++
		return &AnchorNode{Kind: "start", Raw: "^"}, nil
	case '$':
		p.pos++
		return &AnchorNode{Kind: "end", Raw: "$"}, nil
	case '.':
		p.pos++
		return &EscapeNode{Kind: "any", Raw: ".", Description: "any character except line terminators (any character at all with the s flag)"}, nil
	case ')':
		return nil, p.syntaxError("unmatched )", p.pos)
	case '*', '+', '?':
		return nil, p.syntaxError("nothing to repeat", p.pos)
	}
	p.pos++
	return &CharNode{Value: string(c), Raw: string(c)}, nil
}

// nameGroupMatch returns the capture name at the start of s, after "(?<".
func nameGroupMatch(s string) string {
	if len(s) == 0 {
		return ""
	}
	if !(s[0] == '$' || s[0] == '_' || s[0] >= 'a' && s[0] <= 'z' || s[0] >= 'A' && s[0] <= 'Z') {
		return ""
	}
	i := 1
	for i < len(s) {
		c := s[i]
		if c == '$' || c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c > 127 {
			i++
			continue
		}
		break
	}
	if i < len(s) && s[i] == '>' {
		return s[:i]
	}
	return ""
}

func (p *astParser) parseClass() (Node, error) {
	start := p.pos
	p.pos++
	negated := false
	if !p.eof() && p.peek() == '^' {
		negated = true
		p.pos++
	}
	members := []string{}
	first := true
	for !p.eof() && (p.peek() != ']' || first) {
		first = false
		var item string
		if p.peek() == '\\' {
			e, err := p.parseEscape()
			if err != nil {
				return nil, err
			}
			if esc, ok := e.(*EscapeNode); ok {
				item = esc.Description
			} else {
				item = rawOf(e)
			}
		} else {
			item = string(p.src[p.pos])
			p.pos++
		}
		if !p.eof() && p.peek() == '-' && p.pos+1 < len(p.src) && p.src[p.pos+1] != ']' {
			p.pos++
			var hi string
			if p.peek() == '\\' {
				e, err := p.parseEscape()
				if err != nil {
					return nil, err
				}
				hi = rawOf(e)
			} else {
				hi = string(p.src[p.pos])
				p.pos++
			}
			members = append(members, item+" to "+hi)
		} else {
			members = append(members, item)
		}
	}
	if p.eof() {
		return nil, p.syntaxError("unterminated character class", start)
	}
	p.pos++
	return &ClassNode{Negated: negated, Raw: string(p.src[start:p.pos]), Members: members}, nil
}

func (p *astParser) parseEscape() (Node, error) {
	start := p.pos
	p.pos++
	if p.eof() {
		return nil, p.syntaxError("pattern ends with a backslash", start)
	}
	c := p.src[p.pos]
	p.pos++
	raw := string(p.src[start:p.pos])
	switch c {
	case 'd':
		return &EscapeNode{Kind: "digit", Raw: raw, Description: "a digit 0-9"}, nil
	case 'D':
		return &EscapeNode{Kind: "non-digit", Raw: raw, Description: "any character that is not a digit"}, nil
	case 'w':
		return &EscapeNode{Kind: "word", Raw: raw, Description: "a word character (letter, digit or underscore)"}, nil
	case 'W':
		return &EscapeNode{Kind: "non-word", Raw: raw, Description: "any character that is not a word character"}, nil
	case 's':
		return &EscapeNode{Kind: "space", Raw: raw, Description: "a whitespace character"}, nil
	case 'S':
		return &EscapeNode{Kind: "non-space", Raw: raw, Description: "any character that is not whitespace"}, nil
	case 'b':
		return &AnchorNode{Kind: "word-boundary", Raw: "\\b"}, nil
	case 'B':
		return &AnchorNode{Kind: "non-word-boundary", Raw: "\\B"}, nil
	case 'p', 'P':
		property := "?"
		if !p.eof() && p.peek() == '{' {
			rest := string(p.rest())
			end := strings.IndexRune(rest, '}')
			if end >= 0 {
				property = rest[1:end]
				p.pos += end + 1
			}
		}
		article := "a character with"
		if c == 'P' {
			article = "any character without"
		}
		return &EscapeNode{Kind: "unicode-property", Raw: string(p.src[start:p.pos]), Description: article + " the Unicode property " + property + " (needs the u or v flag)"}, nil
	case 'k':
		name := "?"
		if !p.eof() && p.peek() == '<' {
			rest := string(p.rest())
			end := strings.IndexRune(rest, '>')
			if end >= 0 {
				name = rest[1:end]
				p.pos += end + 1
			}
		}
		return &EscapeNode{Kind: "named-backreference", Raw: string(p.src[start:p.pos]), Description: "the same text as group " + name + " matched"}, nil
	}
	if c >= '1' && c <= '9' {
		for !p.eof() && p.peek() >= '0' && p.peek() <= '9' {
			p.pos++
		}
		text := string(p.src[start:p.pos])
		return &EscapeNode{Kind: "backreference", Raw: text, Description: "the same text as group " + text[1:] + " matched"}, nil
	}
	named := map[rune]string{
		'n': "a newline", 'r': "a carriage return", 't': "a tab",
		'f': "a form feed", 'v': "a vertical tab", '0': "a NUL character",
	}
	if description, ok := named[c]; ok {
		return &CharNode{Value: description, Raw: raw}, nil
	}
	switch c {
	case 'x':
		hex := ""
		for i := 0; i < 2 && p.pos < len(p.src); i++ {
			hex += string(p.src[p.pos])
			p.pos++
		}
		return &CharNode{Value: "the character with hex code " + hex, Raw: raw + hex}, nil
	case 'u':
		if !p.eof() && p.peek() == '{' {
			rest := string(p.rest())
			end := strings.IndexRune(rest, '}')
			if end >= 0 {
				p.pos += end + 1
			} else {
				p.pos = len(p.src)
			}
		} else {
			for i := 0; i < 4 && p.pos < len(p.src); i++ {
				p.pos++
			}
		}
		return &CharNode{Value: "the character with code point " + string(p.src[start+2:p.pos]), Raw: string(p.src[start:p.pos])}, nil
	case 'c':
		if p.pos < len(p.src) {
			p.pos++
		}
		return &CharNode{Value: "control character " + string(p.src[start+2:p.pos]), Raw: string(p.src[start:p.pos])}, nil
	}
	return &CharNode{Value: string(c), Raw: raw}, nil
}

func rawOf(node Node) string {
	switch n := node.(type) {
	case *CharNode:
		return n.Raw
	case *ClassNode:
		return n.Raw
	case *EscapeNode:
		return n.Raw
	case *AnchorNode:
		return n.Raw
	}
	return ""
}

// DescribeQuantifier words a quantifier's meaning.
func DescribeQuantifier(min, max int, lazy bool) string {
	var s string
	switch {
	case min == 0 && max == -1:
		s = "zero or more times"
	case min == 1 && max == -1:
		s = "one or more times"
	case min == 0 && max == 1:
		s = "optionally (zero or one time)"
	case max == -1:
		s = "at least " + strconv.Itoa(min) + " times"
	case min == max:
		s = "exactly " + strconv.Itoa(min) + " time"
		if min != 1 {
			s += "s"
		}
	default:
		s = "between " + strconv.Itoa(min) + " and " + strconv.Itoa(max) + " times"
	}
	if lazy {
		return s + ", as few as possible (lazy)"
	}
	return s
}

// Explain flattens the AST into indented explanation lines.
func Explain(node Node) []string {
	return explain(node, 0, nil)
}

func explain(node Node, depth int, lines []string) []string {
	pad := strings.Repeat("  ", depth)
	switch n := node.(type) {
	case *Alternation:
		lines = append(lines, pad+"one of the following "+strconv.Itoa(len(n.Alternatives))+" alternatives:")
		for i, alternative := range n.Alternatives {
			lines = append(lines, pad+"  alternative "+strconv.Itoa(i+1)+":")
			lines = explain(alternative, depth+2, lines)
		}
	case *Sequence:
		if len(n.Items) == 0 {
			lines = append(lines, pad+"(empty)")
		}
		for _, item := range n.Items {
			lines = explain(item, depth, lines)
		}
	case *Group:
		var label string
		switch n.Kind {
		case "capture":
			label = "capturing group " + strconv.Itoa(n.Index)
		case "named":
			label = `named capturing group "` + n.Name + `" (group ` + strconv.Itoa(n.Index) + ")"
		case "non-capture":
			label = "non-capturing group"
		case "lookahead":
			label = "lookahead: assert that what follows matches"
		case "negative-lookahead":
			label = "negative lookahead: assert that what follows does not match"
		case "lookbehind":
			label = "lookbehind: assert that what precedes matches"
		case "negative-lookbehind":
			label = "negative lookbehind: assert that what precedes does not match"
		}
		lines = append(lines, pad+label+":")
		lines = explain(n.Body, depth+1, lines)
	case *Quantified:
		lines = append(lines, pad+"repeat "+DescribeQuantifier(n.Min, n.Max, n.Lazy)+" ("+n.Raw+"):")
		lines = explain(n.Body, depth+1, lines)
	case *CharNode:
		if n.Raw == n.Value {
			lines = append(lines, pad+`the character "`+n.Value+`"`)
		} else {
			lines = append(lines, pad+n.Value+" ("+n.Raw+")")
		}
	case *ClassNode:
		quoted := make([]string, 0, len(n.Members))
		for _, member := range n.Members {
			quoted = append(quoted, jsQuote(member))
		}
		set := "one character from"
		if n.Negated {
			set = "any character NOT in"
		}
		lines = append(lines, pad+set+" the set: "+strings.Join(quoted, ", ")+" ("+n.Raw+")")
	case *EscapeNode:
		lines = append(lines, pad+n.Description+" ("+n.Raw+")")
	case *AnchorNode:
		var text string
		switch n.Kind {
		case "start":
			text = "start of input (start of a line with the m flag)"
		case "end":
			text = "end of input (end of a line with the m flag)"
		case "word-boundary":
			text = "a word boundary"
		case "non-word-boundary":
			text = "a position that is not a word boundary"
		}
		lines = append(lines, pad+text+" ("+n.Raw+")")
	}
	return lines
}
