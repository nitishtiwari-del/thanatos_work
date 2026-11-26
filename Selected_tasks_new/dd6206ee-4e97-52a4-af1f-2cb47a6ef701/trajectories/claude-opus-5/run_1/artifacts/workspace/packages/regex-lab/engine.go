package regexlab

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// classKind is the kind of one character class member.
type classKind int

const (
	classChar classKind = iota
	classRange
	classDigit
	classNonDigit
	classWord
	classNonWord
	classSpace
	classNonSpace
	classAny
	classNever
)

type classItem struct {
	kind classKind
	lo   rune
	hi   rune
}

// classItemOf turns an escape node into a matchable class member.
func classItemOf(node *Node) classItem {
	if node.Type == NodeEscape {
		switch node.EscapeKind {
		case "digit":
			return classItem{kind: classDigit}
		case "non-digit":
			return classItem{kind: classNonDigit}
		case "word":
			return classItem{kind: classWord}
		case "non-word":
			return classItem{kind: classNonWord}
		case "space":
			return classItem{kind: classSpace}
		case "non-space":
			return classItem{kind: classNonSpace}
		case "any":
			return classItem{kind: classAny}
		default:
			return classItem{kind: classNever}
		}
	}
	if node.Type == NodeAnchor {
		// \b inside a class means a backspace.
		if node.AnchorKind == "word-boundary" {
			return classItem{kind: classChar, lo: '\b', hi: '\b'}
		}
		return classItem{kind: classNever}
	}
	if r, ok := literalRune(node); ok {
		return classItem{kind: classChar, lo: r, hi: r}
	}
	return classItem{kind: classNever}
}

// literalRune decodes the character a literal node matches.
func literalRune(node *Node) (rune, bool) {
	raw := []rune(node.Raw)
	if len(raw) == 1 {
		return raw[0], true
	}
	if len(raw) < 2 || raw[0] != '\\' {
		return 0, false
	}
	switch raw[1] {
	case 'n':
		return '\n', true
	case 'r':
		return '\r', true
	case 't':
		return '\t', true
	case 'f':
		return '\f', true
	case 'v':
		return '\v', true
	case '0':
		return 0, true
	case 'x':
		if len(raw) >= 4 {
			if n, err := strconv.ParseUint(string(raw[2:4]), 16, 32); err == nil {
				return rune(n), true
			}
		}
		return 0, false
	case 'u':
		text := string(raw[2:])
		text = strings.TrimSuffix(strings.TrimPrefix(text, "{"), "}")
		if n, err := strconv.ParseUint(text, 16, 32); err == nil {
			return rune(n), true
		}
		return 0, false
	case 'c':
		if len(raw) >= 3 {
			return rune(raw[2] % 32), true
		}
		return 0, false
	default:
		return raw[1], true
	}
}

// Regexp is a compiled pattern with JavaScript semantics.
type Regexp struct {
	ast        *Node
	Source     string
	Flags      string
	groups     int
	names      []string
	nameIndex  map[string]int
	ignoreCase bool
	multiline  bool
	dotAll     bool
	global     bool
	sticky     bool
}

// PatternError reports a pattern RegExp would refuse, worded the way V8 words it.
type PatternError struct{ Message string }

func (e *PatternError) Error() string { return e.Message }

var validFlags = "dgimsuvy"

// CompileRegexp parses a pattern and its flags.
func CompileRegexp(pattern, flags string) (*Regexp, error) {
	seen := map[rune]bool{}
	for _, f := range flags {
		if !strings.ContainsRune(validFlags, f) {
			return nil, &PatternError{Message: "Invalid regular expression flags"}
		}
		if seen[f] {
			return nil, &PatternError{Message: "Invalid regular expression flags"}
		}
		seen[f] = true
	}
	ast, groups, err := parseForEngine(pattern)
	if err != nil {
		return nil, &PatternError{Message: fmt.Sprintf("Invalid regular expression: /%s/%s: %s", pattern, flags, v8Reason(err))}
	}
	re := &Regexp{
		ast: ast, Source: pattern, Flags: flags, groups: groups, nameIndex: map[string]int{},
		ignoreCase: seen['i'], multiline: seen['m'], dotAll: seen['s'], global: seen['g'], sticky: seen['y'],
	}
	collectNames(ast, re)
	return re, nil
}

// v8Reason maps a parser complaint onto the wording V8 uses.
func v8Reason(err error) string {
	var syntax *SyntaxError
	if parsed, ok := err.(*SyntaxError); ok {
		syntax = parsed
	} else {
		return err.Error()
	}
	switch {
	case syntax.Message == "unterminated group":
		return "Unterminated group"
	case syntax.Message == "unmatched )":
		return "Unmatched ')'"
	case syntax.Message == "nothing to repeat":
		return "Nothing to repeat"
	case syntax.Message == "unterminated character class":
		return "Unterminated character class"
	case syntax.Message == "invalid group name":
		return "Invalid capture group name"
	case syntax.Message == "pattern ends with a backslash":
		return `\ at end of pattern`
	case strings.HasPrefix(syntax.Message, "quantifier"):
		return "numbers out of order in {} quantifier"
	case strings.HasPrefix(syntax.Message, "unsupported group modifier"):
		return "Invalid group"
	default:
		return syntax.Message
	}
}

func collectNames(node *Node, re *Regexp) {
	switch node.Type {
	case NodeGroup:
		if node.Kind == "named" {
			re.names = append(re.names, node.Name)
			re.nameIndex[node.Name] = node.Index
		}
		collectNames(node.Body, re)
	case NodeAlternation:
		for _, alternative := range node.Alternatives {
			collectNames(alternative, re)
		}
	case NodeSequence:
		for _, item := range node.Items {
			collectNames(item, re)
		}
	case NodeQuantified:
		collectNames(node.Body, re)
	}
}

// Groups returns the number of capturing groups.
func (re *Regexp) Groups() int { return re.groups }

// Names returns the named groups in declaration order.
func (re *Regexp) Names() []string { return re.names }

// Match is one successful match with its capture positions.
type Match struct {
	// Start and End of the whole match and of every group, as rune offsets.
	// Index 0 is the whole match; an unset group has -1.
	Caps []int
}

type matchState struct {
	input    []rune
	caps     []int
	steps    int
	deadline time.Time
	timedOut bool
}

const stepsPerDeadlineCheck = 2048

func (st *matchState) tick() bool {
	st.steps++
	if st.steps%stepsPerDeadlineCheck == 0 && !st.deadline.IsZero() && time.Now().After(st.deadline) {
		st.timedOut = true
	}
	return !st.timedOut
}

// FindAt searches for a match at or after start. The second result is false when there is
// none; the third reports that the deadline passed.
func (re *Regexp) FindAt(input []rune, start int, deadline time.Time) (*Match, bool, bool) {
	st := &matchState{input: input, caps: make([]int, 2*(re.groups+1)), deadline: deadline}
	for from := start; from <= len(input); from++ {
		for i := range st.caps {
			st.caps[i] = -1
		}
		st.caps[0] = from
		if re.matchNode(st, re.ast, from, func(end int) bool {
			st.caps[1] = end
			return true
		}) {
			caps := append([]int(nil), st.caps...)
			return &Match{Caps: caps}, true, false
		}
		if st.timedOut {
			return nil, false, true
		}
		if re.sticky {
			break
		}
	}
	return nil, false, st.timedOut
}

// Test reports whether the pattern matches anywhere in the input.
func (re *Regexp) Test(input string, deadline time.Time) (bool, bool) {
	_, ok, timedOut := re.FindAt([]rune(input), 0, deadline)
	return ok, timedOut
}

func (re *Regexp) matchNode(st *matchState, node *Node, pos int, k func(int) bool) bool {
	if !st.tick() {
		return false
	}
	switch node.Type {
	case NodeSequence:
		return re.matchSequence(st, node.Items, pos, k)
	case NodeAlternation:
		for _, alternative := range node.Alternatives {
			saved := append([]int(nil), st.caps...)
			if re.matchNode(st, alternative, pos, k) {
				return true
			}
			copy(st.caps, saved)
			if st.timedOut {
				return false
			}
		}
		return false
	case NodeGroup:
		return re.matchGroup(st, node, pos, k)
	case NodeQuantified:
		return re.matchQuantified(st, node, pos, 0, k)
	case NodeChar:
		r, ok := literalRune(node)
		if !ok || pos >= len(st.input) || !runeEqual(st.input[pos], r, re.ignoreCase) {
			return false
		}
		return k(pos + 1)
	case NodeClass:
		if pos >= len(st.input) {
			return false
		}
		if !re.classMatches(node, st.input[pos]) {
			return false
		}
		return k(pos + 1)
	case NodeEscape:
		return re.matchEscape(st, node, pos, k)
	case NodeAnchor:
		if re.anchorHolds(st, node, pos) {
			return k(pos)
		}
		return false
	}
	return false
}

func (re *Regexp) matchSequence(st *matchState, items []*Node, pos int, k func(int) bool) bool {
	if len(items) == 0 {
		return k(pos)
	}
	return re.matchNode(st, items[0], pos, func(next int) bool {
		return re.matchSequence(st, items[1:], next, k)
	})
}

func (re *Regexp) matchGroup(st *matchState, node *Node, pos int, k func(int) bool) bool {
	switch node.Kind {
	case "lookahead", "negative-lookahead":
		saved := append([]int(nil), st.caps...)
		matched := re.matchNode(st, node.Body, pos, func(int) bool { return true })
		if node.Kind == "lookahead" {
			if !matched {
				copy(st.caps, saved)
				return false
			}
			if k(pos) {
				return true
			}
			copy(st.caps, saved)
			return false
		}
		copy(st.caps, saved)
		if matched {
			return false
		}
		return k(pos)
	case "lookbehind", "negative-lookbehind":
		saved := append([]int(nil), st.caps...)
		matched := false
		for from := pos; from >= 0 && !matched; from-- {
			if re.matchNode(st, node.Body, from, func(end int) bool { return end == pos }) {
				matched = true
			}
			if st.timedOut {
				return false
			}
		}
		if node.Kind == "lookbehind" {
			if !matched {
				copy(st.caps, saved)
				return false
			}
			if k(pos) {
				return true
			}
			copy(st.caps, saved)
			return false
		}
		copy(st.caps, saved)
		if matched {
			return false
		}
		return k(pos)
	}
	if !node.HasIndex {
		return re.matchNode(st, node.Body, pos, k)
	}
	index := node.Index
	savedStart, savedEnd := st.caps[2*index], st.caps[2*index+1]
	ok := re.matchNode(st, node.Body, pos, func(end int) bool {
		st.caps[2*index], st.caps[2*index+1] = pos, end
		if k(end) {
			return true
		}
		st.caps[2*index], st.caps[2*index+1] = savedStart, savedEnd
		return false
	})
	if !ok {
		st.caps[2*index], st.caps[2*index+1] = savedStart, savedEnd
	}
	return ok
}

// matchQuantified applies a quantifier, trying more repetitions first unless it is lazy.
func (re *Regexp) matchQuantified(st *matchState, node *Node, pos, done int, k func(int) bool) bool {
	if !st.tick() {
		return false
	}
	canStop := done >= node.Min
	canRepeat := !node.Bounded || done < node.Max
	repeat := func() bool {
		if !canRepeat {
			return false
		}
		saved := append([]int(nil), st.caps...)
		clearGroups(st, node.Body)
		if re.matchNode(st, node.Body, pos, func(end int) bool {
			if end == pos && done >= node.Min {
				// An empty iteration cannot make progress.
				return false
			}
			return re.matchQuantified(st, node, end, done+1, k)
		}) {
			return true
		}
		copy(st.caps, saved)
		return false
	}
	if node.Lazy {
		if canStop && k(pos) {
			return true
		}
		return repeat()
	}
	if repeat() {
		return true
	}
	if st.timedOut {
		return false
	}
	if canStop {
		return k(pos)
	}
	return false
}

// clearGroups resets the captures inside a quantified body, as each iteration starts fresh.
func clearGroups(st *matchState, node *Node) {
	switch node.Type {
	case NodeGroup:
		if node.HasIndex {
			st.caps[2*node.Index], st.caps[2*node.Index+1] = -1, -1
		}
		clearGroups(st, node.Body)
	case NodeAlternation:
		for _, alternative := range node.Alternatives {
			clearGroups(st, alternative)
		}
	case NodeSequence:
		for _, item := range node.Items {
			clearGroups(st, item)
		}
	case NodeQuantified:
		clearGroups(st, node.Body)
	}
}

func (re *Regexp) matchEscape(st *matchState, node *Node, pos int, k func(int) bool) bool {
	switch node.EscapeKind {
	case "backreference", "named-backreference":
		index := 0
		if node.EscapeKind == "backreference" {
			parsed, err := strconv.Atoi(node.Name)
			if err != nil {
				return false
			}
			index = parsed
		} else {
			index = re.nameIndex[node.Name]
		}
		if index <= 0 || index > re.groups {
			return k(pos)
		}
		start, end := st.caps[2*index], st.caps[2*index+1]
		if start < 0 || end < 0 {
			return k(pos)
		}
		length := end - start
		if pos+length > len(st.input) {
			return false
		}
		for i := 0; i < length; i++ {
			if !runeEqual(st.input[pos+i], st.input[start+i], re.ignoreCase) {
				return false
			}
		}
		return k(pos + length)
	default:
		if pos >= len(st.input) {
			return false
		}
		if !re.escapeMatches(node, st.input[pos]) {
			return false
		}
		return k(pos + 1)
	}
}

func (re *Regexp) escapeMatches(node *Node, r rune) bool {
	switch node.EscapeKind {
	case "digit":
		return r >= '0' && r <= '9'
	case "non-digit":
		return !(r >= '0' && r <= '9')
	case "word":
		return isWordRune(r)
	case "non-word":
		return !isWordRune(r)
	case "space":
		return isSpaceRune(r)
	case "non-space":
		return !isSpaceRune(r)
	case "any":
		return re.dotAll || !isLineTerminator(r)
	default:
		return false
	}
}

func (re *Regexp) classMatches(node *Node, r rune) bool {
	inside := false
	for _, item := range node.classItems {
		if re.classItemMatches(item, r) {
			inside = true
			break
		}
	}
	if node.Negated {
		return !inside
	}
	return inside
}

func (re *Regexp) classItemMatches(item classItem, r rune) bool {
	switch item.kind {
	case classChar:
		return runeEqual(r, item.lo, re.ignoreCase)
	case classRange:
		if r >= item.lo && r <= item.hi {
			return true
		}
		if !re.ignoreCase {
			return false
		}
		for _, folded := range []rune{unicode.ToLower(r), unicode.ToUpper(r)} {
			if folded >= item.lo && folded <= item.hi {
				return true
			}
		}
		return false
	case classDigit:
		return r >= '0' && r <= '9'
	case classNonDigit:
		return !(r >= '0' && r <= '9')
	case classWord:
		return isWordRune(r)
	case classNonWord:
		return !isWordRune(r)
	case classSpace:
		return isSpaceRune(r)
	case classNonSpace:
		return !isSpaceRune(r)
	case classAny:
		return true
	default:
		return false
	}
}

func (re *Regexp) anchorHolds(st *matchState, node *Node, pos int) bool {
	switch node.AnchorKind {
	case "start":
		if pos == 0 {
			return true
		}
		return re.multiline && isLineTerminator(st.input[pos-1])
	case "end":
		if pos == len(st.input) {
			return true
		}
		return re.multiline && isLineTerminator(st.input[pos])
	case "word-boundary", "non-word-boundary":
		before := pos > 0 && isWordRune(st.input[pos-1])
		after := pos < len(st.input) && isWordRune(st.input[pos])
		boundary := before != after
		if node.AnchorKind == "word-boundary" {
			return boundary
		}
		return !boundary
	}
	return false
}

func runeEqual(a, b rune, ignoreCase bool) bool {
	if a == b {
		return true
	}
	if !ignoreCase {
		return false
	}
	return unicode.ToUpper(a) == unicode.ToUpper(b) || unicode.ToLower(a) == unicode.ToLower(b)
}

func isWordRune(r rune) bool {
	return r == '_' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isSpaceRune(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\v', '\f', '\r', 0x00a0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	if r >= 0x2000 && r <= 0x200a {
		return true
	}
	return false
}

func isLineTerminator(r rune) bool {
	return r == '\n' || r == '\r' || r == 0x2028 || r == 0x2029
}
