package jsregex

import (
	"strings"
	"time"
	"unicode"
)

// Match is one result of RegExp.prototype.exec: the index the match starts at,
// the full match, and the capture groups (nil for unmatched groups).
type Match struct {
	Index  int
	Text   string
	Groups []string
	// Start and End are the byte offsets of the full match and each group.
	Start, End           int
	GroupStart, GroupEnd []int
	// Named maps a group name to its text.
	Named map[string]string
}

// Test reports whether the pattern matches anywhere in s.
func (re *Regexp) Test(s string) bool {
	m := re.exec(s, 0, false)
	return m != nil
}

// Exec runs the pattern once from start, returning nil when there is no match.
// The sticky flag anchors the attempt at start; otherwise the engine advances.
func (re *Regexp) Exec(s string, start int) *Match {
	if start < 0 || start > len(s) {
		return nil
	}
	return re.exec(s, start, re.Flags.Sticky)
}

// ExecAll returns every non-overlapping match, as exec with the global flag
// would produce them.
func (re *Regexp) ExecAll(s string) []Match {
	var out []Match
	pos := 0
	for pos <= len(s) {
		m := re.exec(s, pos, false)
		if m == nil {
			break
		}
		out = append(out, *m)
		pos = m.End
		if m.End == m.Start {
			pos++
		}
	}
	return out
}

// ExecDeadline runs the pattern once from start, stopping when the deadline
// passes. The second result reports whether the run was cut short rather than
// simply failing to match.
func (re *Regexp) ExecDeadline(s string, start int, deadline time.Time) (*Match, bool) {
	runes := []rune(s)
	byteOffset := re.byteOffsets(runes)
	for at := start; at <= len(runes); at++ {
		st := re.newState(runes, byteOffset, deadline)
		end, ok := re.matchNode(re.AST, st, at, func(pos int, s *state) (int, bool) { return pos, true })
		if ok {
			return re.newMatch(st, at, end, runes, byteOffset), false
		}
		if st.aborted {
			return nil, true
		}
		if !deadline.IsZero() && !time.Now().Before(deadline) {
			return nil, true
		}
	}
	return nil, false
}

// byteOffsets maps each rune index of s to its byte offset.
func (re *Regexp) byteOffsets(runes []rune) []int {
	byteOffset := make([]int, len(runes)+1)
	off := 0
	for i, r := range runes {
		byteOffset[i] = off
		off += len(string(r))
	}
	byteOffset[len(runes)] = off
	return byteOffset
}

// newState builds the execution state for one attempt.
func (re *Regexp) newState(runes []rune, byteOffset []int, deadline time.Time) *state {
	st := &state{
		runes:      runes,
		byteOffset: byteOffset,
		groups:     make([]int, 2*(re.GroupCount+1)),
		flags:      re.Flags,
		deadline:   deadline,
	}
	for i := range st.groups {
		st.groups[i] = -1
	}
	return st
}

// newMatch builds the Match for a successful attempt.
func (re *Regexp) newMatch(st *state, at, end int, runes []rune, byteOffset []int) *Match {
	m := &Match{Index: byteOffset[at], Text: string(runes[at:end])}
	m.Start, m.End = byteOffset[at], byteOffset[end]
	for g := 1; g <= re.GroupCount; g++ {
		gs, ge := st.groups[2*g], st.groups[2*g+1]
		if gs < 0 || ge < 0 {
			m.Groups = append(m.Groups, "")
			m.GroupStart = append(m.GroupStart, -1)
			m.GroupEnd = append(m.GroupEnd, -1)
			continue
		}
		m.Groups = append(m.Groups, string(runes[gs:ge]))
		m.GroupStart = append(m.GroupStart, byteOffset[gs])
		m.GroupEnd = append(m.GroupEnd, byteOffset[ge])
	}
	if len(re.GroupNames) > 0 {
		m.Named = map[string]string{}
		for idx, name := range re.GroupNames {
			if idx >= 1 && idx <= re.GroupCount {
				if gs, ge := st.groups[2*idx], st.groups[2*idx+1]; gs >= 0 && ge >= 0 {
					m.Named[name] = string(runes[gs:ge])
				} else {
					m.Named[name] = ""
				}
			}
		}
	}
	return m
}

// exec tries to match from every position (or only from start when sticky).
func (re *Regexp) exec(s string, start int, sticky bool) *Match {
	runes := []rune(s)
	byteOffset := re.byteOffsets(runes)
	for at := start; at <= len(runes); at++ {
		st := re.newState(runes, byteOffset, time.Time{})
		end, ok := re.matchNode(re.AST, st, at, func(pos int, s *state) (int, bool) { return pos, true })
		if ok {
			return re.newMatch(st, at, end, runes, byteOffset)
		}
		if sticky {
			return nil
		}
	}
	return nil
}

// state is one execution's capture slots and the subject.
type state struct {
	runes      []rune
	byteOffset []int
	groups     []int // start,end per group; -1 for unset
	flags      Flags
	steps      int
	deadline   time.Time // zero for the step limit below
	aborted    bool      // the deadline passed mid-match
}

// cont is the continuation a term calls when it matched.
type cont func(pos int, s *state) (int, bool)

// matchNode matches node at pos, calling next on success.
func (re *Regexp) matchNode(node Node, st *state, pos int, next cont) (int, bool) {
	if st.aborted {
		return 0, false
	}
	st.steps++
	if !st.deadline.IsZero() {
		if st.steps&8191 == 0 && !time.Now().Before(st.deadline) {
			st.aborted = true
			return 0, false
		}
	} else if st.steps > 2_000_000 {
		return 0, false
	}
	switch n := node.(type) {
	case *Seq:
		return re.matchSeq(n, st, pos, 0, next)
	case *Alt:
		for _, opt := range n.Options {
			saved := append([]int(nil), st.groups...)
			if end, ok := re.matchNode(opt, st, pos, next); ok {
				return end, true
			}
			// A failed alternative leaves no captures behind.
			copy(st.groups, saved)
		}
		return 0, false
	case *Char:
		if n.Anchor != NoAnchor {
			if !re.matchAnchor(n, st, pos) {
				return 0, false
			}
			return next(pos, st)
		}
		if pos >= len(st.runes) {
			return 0, false
		}
		if !re.charMatches(n, st, pos) {
			return 0, false
		}
		return next(pos+1, st)
	case *Class:
		if pos >= len(st.runes) {
			return 0, false
		}
		if !re.classMatches(n, st, pos) {
			return 0, false
		}
		return next(pos+1, st)
	case *Group:
		if !n.Capture {
			return re.matchNode(n.Body, st, pos, next)
		}
		oldS, oldE := st.groups[2*n.Index], st.groups[2*n.Index+1]
		end, ok := re.matchNode(n.Body, st, pos, func(p int, s *state) (int, bool) {
			savedS, savedE := s.groups[2*n.Index], s.groups[2*n.Index+1]
			s.groups[2*n.Index], s.groups[2*n.Index+1] = pos, p
			e, ok := next(p, s)
			if !ok {
				s.groups[2*n.Index], s.groups[2*n.Index+1] = savedS, savedE
			}
			return e, ok
		})
		if !ok {
			st.groups[2*n.Index], st.groups[2*n.Index+1] = oldS, oldE
		}
		return end, ok
	case *Backref:
		idx := n.Index
		gs, ge := st.groups[2*idx], st.groups[2*idx+1]
		if gs < 0 || ge < 0 {
			// An unset backreference matches the empty string.
			return next(pos, st)
		}
		want := string(st.runes[gs:ge])
		got := ""
		if pos+(ge-gs) <= len(st.runes) {
			got = string(st.runes[pos : pos+(ge-gs)])
		}
		if n.IgnoreCase {
			if !strings.EqualFold(want, got) {
				return 0, false
			}
		} else if want != got {
			return 0, false
		}
		return next(pos+(ge-gs), st)
	case *Repeat:
		return re.matchRepeat(n, st, pos, 0, next)
	case *Look:
		return re.matchLook(n, st, pos, next)
	}
	return 0, false
}

// matchSeq matches the terms from index i onwards.
func (re *Regexp) matchSeq(seq *Seq, st *state, pos, i int, next cont) (int, bool) {
	if i >= len(seq.Terms) {
		return next(pos, st)
	}
	return re.matchNode(seq.Terms[i], st, pos, func(p int, s *state) (int, bool) {
		return re.matchSeq(seq, s, p, i+1, next)
	})
}

// matchRepeat matches a quantifier, greedily or lazily. Each iteration starts
// with the body's capture groups cleared, and a failed iteration restores
// them, as the ECMAScript RepeatMatcher does.
func (re *Regexp) matchRepeat(n *Repeat, st *state, pos, count int, next cont) (int, bool) {
	canMore := n.Max < 0 || count < n.Max
	mustMore := count < n.Min
	// Try one more iteration first when greedy.
	if canMore {
		order := []bool{true, false}
		if !n.Greedy {
			order = []bool{false, true}
		}
		for _, more := range order {
			if more {
				saved := append([]int(nil), st.groups...)
				for _, g := range n.Groups {
					st.groups[2*g] = -1
					st.groups[2*g+1] = -1
				}
				if end, ok := re.matchNode(n.Body, st, pos, func(p int, s *state) (int, bool) {
					if p == pos && !re.isZeroWidthSafe(n) {
						// A zero-width body would loop forever; the iteration
						// stops growing.
						return 0, false
					}
					return re.matchRepeat(n, s, p, count+1, next)
				}); ok {
					return end, true
				}
				copy(st.groups, saved)
			} else if !mustMore {
				if end, ok := next(pos, st); ok {
					return end, true
				}
			}
		}
		return 0, false
	}
	if mustMore {
		return 0, false
	}
	return next(pos, st)
}

// isZeroWidthSafe reports whether a repeated empty match is allowed to stop.
// V8's rule: an empty iteration ends the loop.
func (re *Regexp) isZeroWidthSafe(n *Repeat) bool { return false }

// matchLook matches lookahead and lookbehind.
func (re *Regexp) matchLook(n *Look, st *state, pos int, next cont) (int, bool) {
	matched := false
	saved := append([]int(nil), st.groups...)
	if n.Behind {
		// Try every start position at or before pos.
		for start := pos; start >= 0 && !matched; start-- {
			if _, ok := re.matchNode(n.Body, st, start, func(p int, s *state) (int, bool) {
				return p, p == pos
			}); ok {
				matched = true
			}
		}
	} else {
		if _, ok := re.matchNode(n.Body, st, pos, func(p int, s *state) (int, bool) {
			return p, true
		}); ok {
			matched = true
		}
	}
	if matched == n.Negative {
		// A lookaround that does not hold leaves no captures behind.
		copy(st.groups, saved)
		return 0, false
	}
	return next(pos, st)
}

// matchAnchor evaluates ^, $, \b and \B.
func (re *Regexp) matchAnchor(n *Char, st *state, pos int) bool {
	atStart := pos == 0
	atEnd := pos == len(st.runes)
	switch n.Anchor {
	case AnchorStart:
		if re.Flags.Multiline {
			return atStart || st.runes[pos-1] == '\n'
		}
		return atStart
	case AnchorEnd:
		if re.Flags.Multiline {
			return atEnd || st.runes[pos] == '\n'
		}
		return atEnd
	case WordBoundary, NotWordBoundary:
		before := pos > 0 && isWordChar(st.runes[pos-1])
		after := pos < len(st.runes) && isWordChar(st.runes[pos])
		boundary := before != after
		if n.Anchor == WordBoundary {
			return boundary
		}
		return !boundary
	}
	return true
}

// charMatches matches a single-character node at pos.
func (re *Regexp) charMatches(n *Char, st *state, pos int) bool {
	c := st.runes[pos]
	if n.Dot {
		if re.Flags.DotAll {
			return true
		}
		return c != '\n' && c != '\r' && c != '\u2028' && c != '\u2029'
	}
	if n.Class != nil {
		return classRefMatches(n.Class, c, re.Flags.IgnoreCase)
	}
	if n.IgnoreCase {
		return foldRune(c) == foldRune(n.Value)
	}
	return c == n.Value
}

// classMatches matches a [...] node at pos.
func (re *Regexp) classMatches(n *Class, st *state, pos int) bool {
	c := st.runes[pos]
	in := classContains(n, c, re.Flags.IgnoreCase)
	if n.Negated {
		return !in
	}
	return in
}

// classContains reports whether the class's ranges and builtins contain c.
func classContains(n *Class, c rune, ignoreCase bool) bool {
	if ignoreCase {
		if classContainsExact(n, foldRune(c)) || classContainsExact(n, c) {
			return true
		}
		return false
	}
	return classContainsExact(n, c)
}

func classContainsExact(n *Class, c rune) bool {
	for _, r := range n.Ranges {
		if c >= r.Lo && c <= r.Hi {
			return true
		}
	}
	for _, b := range n.Builtins {
		if classRefMatches(&b, c, false) {
			return true
		}
	}
	return false
}

// classRefMatches matches a built-in class: \d \w \s \D \W \S or \p{...}.
func classRefMatches(ref *ClassRef, c rune, ignoreCase bool) bool {
	pos := false
	switch ref.Name {
	case "d":
		pos = c >= '0' && c <= '9'
	case "D":
		return !(c >= '0' && c <= '9')
	case "w":
		pos = isWordChar(c)
	case "W":
		return !isWordChar(c)
	case "s":
		pos = isSpaceChar(c)
	case "S":
		return !isSpaceChar(c)
	default:
		return unicodePropertyMatches(ref, c)
	}
	return pos
}

func isWordChar(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
}

func isSpaceChar(c rune) bool {
	switch c {
	case ' ', '\t', '\n', '\v', '\f', '\r', 0x85, 0xA0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000:
		return true
	}
	return c >= 0x2000 && c <= 0x200A
}

// foldRune lower-cases a rune for case-insensitive comparison, using the
// simple case folding Go's unicode tables provide.
func foldRune(c rune) rune {
	lo := unicode.ToLower(c)
	if lo == c {
		lo = unicode.ToUpper(c)
		if lo != c {
			return unicode.ToLower(lo)
		}
	}
	return lo
}

// unicodePropertyMatches implements the \p{...} classes the servers rely on:
// the general categories and script names that appear in tool inputs.
func unicodePropertyMatches(ref *ClassRef, c rune) bool {
	return unicodeCategoryMatches(ref, c)
}

func unicodeCategoryMatches(ref *ClassRef, c rune) bool {
	name := ref.Name
	if idx := strings.Index(name, "="); idx >= 0 {
		key, value := name[:idx], name[idx+1:]
		switch key {
		case "General_Category", "gc":
			name = value
		case "Script", "sc":
			return unicode.Is(unicode.Scripts[value], c)
		default:
			return false
		}
	}
	if ref.Negated {
		return !categoryMatches(name, c)
	}
	return categoryMatches(name, c)
}

func categoryMatches(name string, c rune) bool {
	switch name {
	case "L", "Letter":
		return unicode.IsLetter(c)
	case "Lu", "Uppercase_Letter", "Uppercase":
		return unicode.IsUpper(c)
	case "Ll", "Lowercase_Letter", "Lowercase":
		return unicode.IsLower(c)
	case "Lt", "Titlecase_Letter", "Lm", "Modifier_Letter", "Lo", "Other_Letter":
		return unicode.IsLetter(c) && !unicode.IsUpper(c) && !unicode.IsLower(c)
	case "N", "Number":
		return unicode.IsNumber(c)
	case "Nd", "Decimal_Number", "digit":
		return unicode.IsDigit(c)
	case "Nl", "Letter_Number", "No", "Other_Number":
		return unicode.IsNumber(c) && !unicode.IsDigit(c)
	case "P", "Punctuation", "punct":
		return unicode.IsPunct(c)
	case "S", "Symbol":
		return unicode.IsSymbol(c)
	case "Zs", "Space_Separator":
		return unicode.Is(unicode.White_Space, c) && !unicode.IsControl(c)
	case "Z", "Separator":
		return unicode.Is(unicode.Zs, c) || unicode.Is(unicode.Zl, c) || unicode.Is(unicode.Zp, c)
	case "C", "Other":
		return unicode.IsControl(c) || unicode.Is(unicode.Cf, c) || unicode.Is(unicode.Co, c) ||
			unicode.Is(unicode.Cs, c)
	case "Cc", "Control":
		return unicode.IsControl(c)
	case "Cf", "Format":
		return unicode.Is(unicode.Cf, c)
	case "M", "Mark", "Mn", "Mc", "Me":
		return unicode.Is(unicode.Mn, c) || unicode.Is(unicode.Mc, c) || unicode.Is(unicode.Me, c)
	case "White_Space", "space":
		return unicode.IsSpace(c)
	case "ASCII":
		return c < 128
	case "Any":
		return true
	}
	// Two-letter general categories fall back to the unicode tables.
	return unicode.Is(unicode.Categories[name], c)
}

// Replace replaces matches with replacement, like JavaScript's
// String.prototype.replace: every match when the pattern has the global
// flag, only the first otherwise. $1, $2 ... substitute capture groups;
// $$ is a literal dollar sign.
func (re *Regexp) Replace(s, replacement string) string {
	if re.Flags.Global {
		return re.ReplaceAll(s, replacement)
	}
	m := re.exec(s, 0, false)
	if m == nil {
		return s
	}
	return s[:m.Start] + expandReplacement(replacement, m, s) + s[m.End:]
}

// ReplaceAll replaces every match with replacement, like JavaScript's
// String.prototype.replace on a regex with the global flag.
func (re *Regexp) ReplaceAll(s, replacement string) string {
	var out strings.Builder
	pos := 0
	for {
		m := re.exec(s, pos, false)
		if m == nil {
			out.WriteString(s[pos:])
			return out.String()
		}
		out.WriteString(s[pos:m.Start])
		out.WriteString(expandReplacement(replacement, m, s))
		pos = m.End
		if m.End == m.Start {
			if pos < len(s) {
				out.WriteByte(s[pos])
				pos++
			} else {
				return out.String()
			}
		}
	}
}

// ReplaceAllString is ReplaceAll with a name matching the standard library's.
func (re *Regexp) ReplaceAllString(s, replacement string) string {
	return re.ReplaceAll(s, replacement)
}

// expandReplacement substitutes group references in a replacement string the
// way JavaScript's GetSubstitution does: $& is the match, $` and $' the text
// around it, $n the numbered group ($1 up to the group count; a number past
// the count falls back to fewer digits or stays literal), $<name> the named
// group or the empty string when there is none, and $$ a dollar sign.
func expandReplacement(replacement string, m *Match, s string) string {
	var out strings.Builder
	for i := 0; i < len(replacement); i++ {
		c := replacement[i]
		if c != '$' || i+1 >= len(replacement) {
			out.WriteByte(c)
			continue
		}
		next := replacement[i+1]
		switch {
		case next == '$':
			out.WriteByte('$')
			i++
		case next == '&':
			out.WriteString(m.Text)
			i++
		case next == '`':
			out.WriteString(s[:m.Start])
			i++
		case next == '\'':
			out.WriteString(s[m.End:])
			i++
		case next == '<':
			end := strings.IndexByte(replacement[i+2:], '>')
			if end < 0 {
				out.WriteByte(c)
				continue
			}
			name := replacement[i+2 : i+2+end]
			if value, ok := m.Named[name]; ok {
				out.WriteString(value)
			}
			i += 2 + end
		case next >= '0' && next <= '9':
			n := 0
			j := i + 1
			for j < len(replacement) && replacement[j] >= '0' && replacement[j] <= '9' {
				more := n*10 + int(replacement[j]-'0')
				if more > len(m.Groups) {
					break
				}
				n = more
				j++
			}
			if n >= 1 && n <= len(m.Groups) {
				out.WriteString(m.Groups[n-1])
				i = j - 1
			} else {
				out.WriteByte(c)
			}
		default:
			out.WriteByte(c)
		}
	}
	return out.String()
}
