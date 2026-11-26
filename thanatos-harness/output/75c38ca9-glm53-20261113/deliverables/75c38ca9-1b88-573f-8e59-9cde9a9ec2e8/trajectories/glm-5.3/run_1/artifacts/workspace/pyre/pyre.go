package pyre

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Flags mirrors Python's re module flags.
type Flags uint32

const (
	IgnoreCase Flags = 1 << iota
	MultiLine
	DotAll
	Verbose
	ASCII
	Unicode
	Locale
)

// Regexp is a compiled pattern, mirroring Python's re.Pattern.
type Regexp struct {
	pattern string
	flags   Flags
	info    *progInfo
}

// Compile compiles a pattern with Python regular expression semantics.
func Compile(pattern string, flags Flags) (*Regexp, error) {
	root, nGroups, names, err := parse(pattern, flags)
	if err != nil {
		return nil, err
	}
	info, err := compileProgram(root, nGroups, names)
	if err != nil {
		return nil, err
	}
	return &Regexp{pattern: pattern, flags: flags, info: info}, nil
}

// MustCompile is like Compile but panics on error.
func MustCompile(pattern string, flags Flags) *Regexp {
	re, err := Compile(pattern, flags)
	if err != nil {
		panic(err)
	}
	return re
}

// Pattern returns the source pattern.
func (re *Regexp) Pattern() string { return re.pattern }

// Flags returns the flags the pattern was compiled with.
func (re *Regexp) Flags() Flags { return re.flags }

// GroupIndex returns the number of capturing groups and the name map.
func (re *Regexp) NumGroups() int { return re.info.nGroups }

func (re *Regexp) groupByName(name string) (int, bool) {
	if re.info.names == nil {
		return 0, false
	}
	idx, ok := re.info.names[name]
	return idx, ok
}

// Match holds the result of one successful match. Positions are byte offsets
// into the matched text, matching Python's semantics of indexing the string.
type Match struct {
	re    *Regexp
	text  string
	start int
	end   int
	spans []int // 2*(nGroups+1) entries; -1 for unset groups
}

// Start returns the start offset of the whole match.
func (m *Match) Start() int { return m.start }

// End returns the end offset of the whole match.
func (m *Match) End() int { return m.end }

// Span returns the span of group i (0 for the whole match). Unset groups give
// (-1, -1).
func (m *Match) Span(i int) (int, int) {
	if i < 0 || 2*i+1 >= len(m.spans) {
		return -1, -1
	}
	return m.spans[2*i], m.spans[2*i+1]
}

// IsSet reports whether group i participated in the match.
func (m *Match) IsSet(i int) bool {
	s, e := m.Span(i)
	return s >= 0 && e >= 0
}

// Group returns the text of group i ("" when unset), mirroring
// m.group(i) or None distinctions handled by IsSet.
func (m *Match) Group(i int) string {
	s, e := m.Span(i)
	if s < 0 || e < 0 {
		return ""
	}
	return m.text[s:e]
}

// GroupByName returns the text of the named group.
func (m *Match) GroupByName(name string) string {
	idx, ok := m.re.groupByName(name)
	if !ok {
		return ""
	}
	return m.Group(idx)
}

// NamedGroup returns the text and participation of a named group.
func (m *Match) NamedGroup(name string) (string, bool) {
	idx, ok := m.re.groupByName(name)
	if !ok {
		return "", false
	}
	return m.Group(idx), m.IsSet(idx)
}

// NumGroups returns the number of capturing groups.
func (m *Match) NumGroups() int { return m.re.info.nGroups }

// Text returns the matched text (group 0).
func (m *Match) Text() string { return m.text[m.start:m.end] }

// String returns the text the match was made against (match.string).
func (m *Match) String() string { return m.text }

// Regex returns the compiled pattern that produced this match.
func (m *Match) Regex() *Regexp { return m.re }

// StartOf returns the start offset of group i (-1 when unset).
func (m *Match) StartOf(i int) int {
	s, _ := m.Span(i)
	return s
}

// EndOf returns the end offset of group i (-1 when unset).
func (m *Match) EndOf(i int) int {
	_, e := m.Span(i)
	return e
}

// search runs the pattern from pos, trying successive start positions.
func (re *Regexp) search(text string, pos, endpos int, memo *memoTable) *Match {
	if pos < 0 {
		pos = 0
	}
	if endpos < 0 || endpos > len(text) {
		endpos = len(text)
	}
	for start := pos; start <= endpos; {
		m := re.matchAt(text, start, endpos, memo)
		if m != nil {
			return m
		}
		if start == endpos {
			break
		}
		_, w := decodeRune(text, start)
		start += w
	}
	return nil
}

// Search finds the first match in s at or after pos. A negative endpos means
// the end of the string.
func (re *Regexp) Search(s string, pos int, endpos int) *Match {
	if endpos < 0 {
		endpos = len(s)
	}
	memo := newMemoTable(len(re.info.insts), 0, endpos, re.info.hasBackref)
	return re.search(s, pos, endpos, memo)
}

// SearchString is Search over the whole string.
func (re *Regexp) SearchString(s string) *Match { return re.Search(s, 0, -1) }

// MatchAt anchors a match at pos, like Python's re.Pattern.match(string, pos).
func (re *Regexp) MatchAt(s string, pos int, endpos int) *Match {
	if pos < 0 {
		pos = 0
	}
	if endpos < 0 || endpos > len(s) {
		endpos = len(s)
	}
	if pos > endpos {
		return nil
	}
	memo := newMemoTable(len(re.info.insts), 0, endpos, re.info.hasBackref)
	return re.matchAt(s, pos, endpos, memo)
}

// MatchString mirrors Python's re.match over the whole string.
func (re *Regexp) MatchString(s string) *Match { return re.MatchAt(s, 0, -1) }

// FindAll returns successive matches, mirroring re.finditer.
func (re *Regexp) FindAll(s string, pos int, endpos int) []*Match {
	if endpos < 0 {
		endpos = len(s)
	}
	memo := newMemoTable(len(re.info.insts), 0, endpos, re.info.hasBackref)
	var out []*Match
	scanPos := pos
	last := -1
	for scanPos <= endpos {
		m := re.search(s, scanPos, endpos, memo)
		if m == nil {
			break
		}
		out = append(out, m)
		_ = last
		if m.start == m.end {
			if m.end == endpos {
				break
			}
			_, w := decodeRune(s, m.end)
			scanPos = m.end + w
		} else {
			scanPos = m.end
		}
	}
	return out
}

// FindAllIndex returns [start, end] pairs of all matches.
func (re *Regexp) FindAllIndex(s string, pos int, endpos int) [][]int {
	ms := re.FindAll(s, pos, endpos)
	out := make([][]int, 0, len(ms))
	for _, m := range ms {
		out = append(out, []int{m.start, m.end})
	}
	return out
}

// FindAllString returns all matched texts (or, when the pattern has groups,
// the group texts as Python's findall does).
func (re *Regexp) FindAllString(s string, pos int, endpos int) []string {
	ms := re.FindAll(s, pos, endpos)
	n := re.info.nGroups
	var out []string
	for _, m := range ms {
		if n == 0 {
			out = append(out, m.text[m.start:m.end])
			continue
		}
		var b strings.Builder
		b.WriteByte('(')
		for i := 1; i <= n; i++ {
			if i > 1 {
				b.WriteString(", ")
			}
			if m.IsSet(i) {
				b.WriteString(strconv.Quote(m.Group(i)))
			} else {
				b.WriteString("''")
			}
		}
		b.WriteByte(')')
		out = append(out, b.String())
	}
	return out
}

// FindAllSubmatch returns the group texts for each match. Unset groups are
// empty strings, matching Python's findall behaviour.
func (re *Regexp) FindAllSubmatch(s string, pos int, endpos int) [][]string {
	ms := re.FindAll(s, pos, endpos)
	n := re.info.nGroups
	out := make([][]string, 0, len(ms))
	for _, m := range ms {
		row := make([]string, n)
		for i := 1; i <= n; i++ {
			row[i-1] = m.Group(i)
		}
		out = append(out, row)
	}
	return out
}

// SubCount replaces at most count matches (count < 0 means all).
func (re *Regexp) subN(s string, count int, repl func(m *Match) string) string {
	if count == 0 {
		return s
	}
	endpos := len(s)
	memo := newMemoTable(len(re.info.insts), 0, endpos, re.info.hasBackref)
	var b strings.Builder
	pos := 0
	n := 0
	for pos <= endpos {
		m := re.search(s, pos, endpos, memo)
		if m == nil {
			break
		}
		b.WriteString(s[pos:m.start])
		b.WriteString(repl(m))
		n++
		if m.start == m.end {
			if m.end == endpos {
				pos = endpos
				b.WriteString("")
				pos = endpos + 1
				break
			}
			_, w := decodeRune(s, m.end)
			b.WriteString(s[m.end : m.end+w])
			pos = m.end + w
		} else {
			pos = m.end
		}
		if count > 0 && n >= count {
			break
		}
	}
	if pos <= endpos {
		b.WriteString(s[pos:])
	} else {
		b.WriteString(s[endpos:])
	}
	return b.String()
}

// Sub replaces every match of the pattern in s using the template repl.
func (re *Regexp) Sub(s string, repl string) (string, error) {
	t, err := parseTemplate(repl, re.info.nGroups, re.info.names)
	if err != nil {
		return "", err
	}
	return re.subN(s, -1, func(m *Match) string {
		return m.expand(t)
	}), nil
}

// SubFunc replaces every match using repl to build the replacement text.
func (re *Regexp) SubFunc(s string, repl func(m *Match) string) string {
	return re.subN(s, -1, repl)
}

// SubCount replaces at most count matches using the template repl.
func (re *Regexp) SubCount(s string, repl string, count int) (string, error) {
	t, err := parseTemplate(repl, re.info.nGroups, re.info.names)
	if err != nil {
		return "", err
	}
	return re.subN(s, count, func(m *Match) string {
		return m.expand(t)
	}), nil
}

// Split mirrors Python's re.split.
func (re *Regexp) Split(s string, maxsplit int) []string {
	hasGroups := re.info.nGroups > 0
	var out []string
	if maxsplit == 0 {
		maxsplit = -1
	}
	endpos := len(s)
	memo := newMemoTable(len(re.info.insts), 0, endpos, re.info.hasBackref)
	pos := 0
	last := 0
	splits := 0
	for pos <= endpos {
		m := re.search(s, pos, endpos, memo)
		if m == nil {
			break
		}
		if maxsplit > 0 && splits >= maxsplit {
			break
		}
		out = append(out, s[last:m.start])
		if hasGroups {
			for i := 1; i <= re.info.nGroups; i++ {
				out = append(out, m.Group(i))
			}
		}
		last = m.end
		splits++
		if m.start == m.end {
			if m.end == endpos {
				pos = endpos + 1
				break
			}
			_, w := decodeRune(s, m.end)
			pos = m.end + w
		} else {
			pos = m.end
		}
	}
	out = append(out, s[last:])
	return out
}

// Expand expands a replacement template with this match, like
// re.Match.expand.
func (m *Match) Expand(template string) (string, error) {
	t, err := parseTemplate(template, m.re.info.nGroups, m.re.info.names)
	if err != nil {
		return "", err
	}
	return m.expand(t), nil
}

func decodeRune(s string, pos int) (rune, int) {
	if pos >= len(s) {
		return -1, 0
	}
	if s[pos] < utf8.RuneSelf {
		return rune(s[pos]), 1
	}
	r, w := utf8.DecodeRuneInString(s[pos:])
	return r, w
}

func decodeLastRune(s string, pos int) (rune, int) {
	if pos <= 0 {
		return -1, 0
	}
	if s[pos-1] < utf8.RuneSelf {
		return rune(s[pos-1]), 1
	}
	r, w := utf8.DecodeLastRuneInString(s[:pos])
	return r, w
}

func runeLen(r rune) int { return utf8.RuneLen(r) }
