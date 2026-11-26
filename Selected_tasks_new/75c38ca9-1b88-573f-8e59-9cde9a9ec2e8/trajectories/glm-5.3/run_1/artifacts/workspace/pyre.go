package markdown2

// A Python `re`-compatible regular expression engine.
//
// The engine implements the subset of Python's regular expression syntax used
// by this package and by user-supplied link patterns, including groups,
// backreferences, look-ahead and look-behind assertions, lazy and greedy
// quantifiers, character classes and Python's Unicode character class
// semantics. Matching is done over code points (runes), mirroring Python
// string indexing.

import (
	"fmt"
	"strings"
)

type pyFlags int

const (
	pyI pyFlags = 1 << iota // re.IGNORECASE
	pyL                     // re.LOCALE
	pyM                     // re.MULTILINE
	pyS                     // re.DOTALL
	pyU                     // re.UNICODE
	pyX                     // re.VERBOSE
)

func (f pyFlags) String() string {
	var names []string
	if f&pyI != 0 {
		names = append(names, "IGNORECASE")
	}
	if f&pyL != 0 {
		names = append(names, "LOCALE")
	}
	if f&pyM != 0 {
		names = append(names, "MULTILINE")
	}
	if f&pyS != 0 {
		names = append(names, "DOTALL")
	}
	if f&pyU != 0 {
		names = append(names, "UNICODE")
	}
	if f&pyX != 0 {
		names = append(names, "VERBOSE")
	}
	return strings.Join(names, "|")
}

// pyError mirrors Python's re.error.
type pyError struct {
	msg  string
	pos  int
	name string
}

func (e *pyError) Error() string {
	if e.pos < 0 {
		return e.msg
	}
	if e.name != "" {
		return fmt.Sprintf("%s in %s at position %d", e.msg, e.name, e.pos)
	}
	return fmt.Sprintf("%s at position %d", e.msg, e.pos)
}

func regexErrorf(pos int, format string, args ...any) *pyError {
	return &pyError{msg: fmt.Sprintf(format, args...), pos: pos}
}

// ---- AST ----

type pyNode interface{}

type nSeq struct {
	subs []pyNode
}

type nAlt struct {
	subs []pyNode
}

type nRepeat struct {
	sub  pyNode
	min  int
	max  int // max == -1 means unbounded
	lazy bool
}

type nGroup struct {
	idx  int // 0 for non-capturing
	sub  pyNode
	name string
}

// nFlags marks a local-flags group ((?i:...)); the flags were applied at parse
// time so matching just descends.
type nFlags struct {
	sub pyNode
}

type nLook struct {
	sub    pyNode
	neg    bool
	behind bool
	width  int // fixed width for lookbehind
}

type nBackref struct {
	idx  int
	name string
}

type nLiteral struct {
	ch  rune
	ign bool
}

type nClass struct {
	items  []classItem
	negate bool
	ign    bool
}

// class item kinds
const (
	itemRune  = iota // literal rune
	itemRange        // rune range
	itemClass        // builtin class; lo selects which, neg says negated
)

// builtin classes (classItem.lo for itemClass)
const (
	classDigit = iota
	classSpace
	classWord
)

type classItem struct {
	kind int
	neg  bool
	lo   rune
	hi   rune
}

type nAny struct{ all bool }

type nAssert struct {
	kind int
}

const (
	assertBOL      = iota // ^ with re.M
	assertBOA             // ^ without re.M, and \A
	assertEOLM            // $ with re.M
	assertEOLE            // $ without re.M
	assertEOA             // \Z
	assertBoundary        // \b
	assertNotBound        // \B
)

// ---- compiled pattern ----

type pyRegexp struct {
	src        string
	flags      pyFlags
	root       pyNode
	ngroups    int
	groupNames map[string]int
	firstSet   map[rune]bool // possible first runes
	firstKnown bool          // whether firstSet is complete for skipping
	firstAny   bool          // pattern starts with a construct matching any rune
}

// ---- parser ----

type pyParser struct {
	src        []rune
	pos        int
	flags      pyFlags
	ngroups    int
	names      map[string]int
	firstToken bool // global inline flags still allowed at this point
}

func pyCompile(pattern string, flags pyFlags) (*pyRegexp, error) {
	p := &pyParser{src: []rune(pattern), flags: flags, names: map[string]int{}, firstToken: true}
	root, err := p.parse()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.src) {
		return nil, regexErrorf(p.pos, "unbalanced parenthesis")
	}
	re := &pyRegexp{
		src:        pattern,
		flags:      flags,
		root:       root,
		ngroups:    p.ngroups,
		groupNames: p.names,
	}
	re.computeFirst()
	return re, nil
}

func (p *pyParser) errorf(pos int, format string, args ...any) error {
	return regexErrorf(pos, format, args...)
}

func (p *pyParser) eof() bool { return p.pos >= len(p.src) }

func (p *pyParser) peek() rune {
	if p.eof() {
		return -1
	}
	return p.src[p.pos]
}

func (p *pyParser) next() rune {
	r := p.src[p.pos]
	p.pos++
	return r
}

// parse parses the whole pattern.
func (p *pyParser) parse() (pyNode, error) {
	return p.parseAlt(false)
}

func (p *pyParser) parseAlt(group bool) (pyNode, error) {
	var branches []pyNode
	for {
		p.firstToken = p.firstToken && len(branches) == 0
		b, err := p.parseSeq(group)
		if err != nil {
			return nil, err
		}
		branches = append(branches, b)
		if !p.eof() && p.src[p.pos] == '|' {
			p.pos++
			continue
		}
		break
	}
	if len(branches) == 1 {
		return branches[0], nil
	}
	return &nAlt{subs: branches}, nil
}

func (p *pyParser) parseSeq(group bool) (pyNode, error) {
	var seq []pyNode
	for !p.eof() {
		p.skipVerbose()
		if p.eof() {
			break
		}
		c := p.src[p.pos]
		if c == '|' || c == ')' {
			break
		}
		item, err := p.parseAtom()
		if err != nil {
			return nil, err
		}
		if item == nil { // flag-only construct or comment
			continue
		}
		q, err := p.parseQuant(item)
		if err != nil {
			return nil, err
		}
		seq = append(seq, q)
	}
	if len(seq) == 1 {
		return seq[0], nil
	}
	return &nSeq{subs: seq}, nil
}

// skipVerbose skips whitespace and comments in verbose mode.
func (p *pyParser) skipVerbose() {
	if p.flags&pyX == 0 {
		return
	}
	for !p.eof() {
		c := p.src[p.pos]
		if c == '#' {
			for !p.eof() && p.src[p.pos] != '\n' {
				p.pos++
			}
			continue
		}
		if !isPySpaceRune(c) {
			break
		}
		p.pos++
	}
}

func (p *pyParser) parseQuant(item pyNode) (pyNode, error) {
	p.skipVerbose()
	start := p.pos
	min, max := 0, -1
	c := p.peek()
	switch c {
	case '*':
		min, max = 0, -1
	case '+':
		min, max = 1, -1
	case '?':
		min, max = 0, 1
	case '{':
		save := p.pos
		p.pos++
		mn, mx, ok := p.parseBraces()
		if !ok {
			p.pos = save
			return item, nil
		}
		min, max = mn, mx
	default:
		return item, nil
	}
	p.pos++ // consume quantifier character
	if max != -1 && min > max {
		return nil, p.errorf(start, "min repeat greater than max repeat")
	}
	lazy := false
	if p.peek() == '?' {
		lazy = true
		p.pos++
	}
	return &nRepeat{sub: item, min: min, max: max, lazy: lazy}, nil
}

// parseBraces parses {m}, {m,}, {,n}, {m,n} after '{'. Returns ok=false when
// this is not a quantifier.
func (p *pyParser) parseBraces() (min, max int, ok bool) {
	lo := ""
	for !p.eof() && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
		lo += string(p.src[p.pos])
		p.pos++
	}
	if p.eof() {
		return 0, 0, false
	}
	if p.src[p.pos] == '}' {
		if lo == "" {
			return 0, 0, false
		}
		v := atoiSafe(lo)
		return v, v, true
	}
	if p.src[p.pos] != ',' {
		return 0, 0, false
	}
	p.pos++
	hi := ""
	for !p.eof() && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
		hi += string(p.src[p.pos])
		p.pos++
	}
	if p.eof() || p.src[p.pos] != '}' {
		return 0, 0, false
	}
	if lo == "" && hi == "" {
		return 0, 0, false
	}
	minv := 0
	if lo != "" {
		minv = atoiSafe(lo)
	}
	if hi == "" {
		return minv, -1, true
	}
	return minv, atoiSafe(hi), true
}

func atoiSafe(s string) int {
	v := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return v
		}
		v = v*10 + int(c-'0')
		if v > 1<<30 {
			return 1 << 30
		}
	}
	return v
}

// firstSetInfo describes which runes can start a match, so that scanning can
// skip positions cheaply.
type firstSetInfo struct {
	set      map[rune]bool // possible first runes
	complete bool          // the set is complete for skipping
	canEmpty bool          // the pattern can match empty
	anyRune  bool          // any rune can start a match
}

func (re *pyRegexp) computeFirst() {
	info := firstSetNode(re.root)
	re.firstSet = info.set
	re.firstKnown = info.complete && !info.canEmpty
	re.firstAny = info.anyRune
}

// emptyInfo is the result for a construct that consumes nothing (an empty
// pattern, an assertion or a look-around): it can match empty, and the runes
// that can start a match are those of whatever follows it.
var emptyInfo = firstSetInfo{complete: true, canEmpty: true}

// unknownInfo is the result for a construct whose first runes cannot be
// enumerated (and which cannot match empty).
var unknownInfo = firstSetInfo{complete: false}

func unionInto(dst, src map[rune]bool) {
	for r := range src {
		dst[r] = true
	}
}

func firstSetNode(n pyNode) firstSetInfo {
	switch t := n.(type) {
	case nil:
		return emptyInfo
	case *nSeq:
		info := firstSetInfo{complete: true, canEmpty: true}
		set := map[rune]bool{}
		for _, sub := range t.subs {
			si := firstSetNode(sub)
			unionInto(set, si.set)
			info.complete = info.complete && si.complete
			info.anyRune = info.anyRune || si.anyRune
			if !si.canEmpty {
				info.canEmpty = false
				info.set = set
				return info
			}
		}
		info.set = set
		return info
	case *nAlt:
		info := firstSetInfo{complete: true, canEmpty: false}
		set := map[rune]bool{}
		for _, sub := range t.subs {
			si := firstSetNode(sub)
			unionInto(set, si.set)
			info.complete = info.complete && si.complete
			info.canEmpty = info.canEmpty || si.canEmpty
			info.anyRune = info.anyRune || si.anyRune
		}
		info.set = set
		return info
	case *nLiteral:
		set := map[rune]bool{}
		if t.ign {
			addFoldChars(t.ch, set)
		} else {
			set[t.ch] = true
		}
		return firstSetInfo{set: set, complete: true}
	case *nClass:
		if t.ign || t.negate {
			return unknownInfo
		}
		set := map[rune]bool{}
		for _, item := range t.items {
			switch item.kind {
			case itemRune:
				set[item.lo] = true
			case itemRange:
				if item.hi-item.lo > 4096 {
					return unknownInfo
				}
				for r := item.lo; r <= item.hi; r++ {
					set[r] = true
				}
			case itemClass:
				// builtin classes are not expanded
				return unknownInfo
			}
		}
		return firstSetInfo{set: set, complete: true}
	case *nAny:
		return firstSetInfo{complete: true, anyRune: true}
	case *nGroup:
		return firstSetNode(t.sub)
	case *nFlags:
		return firstSetNode(t.sub)
	case *nRepeat:
		si := firstSetNode(t.sub)
		if t.min == 0 {
			si.canEmpty = true
			return si
		}
		return si
	case *nLook:
		return emptyInfo
	case *nAssert:
		return emptyInfo
	case *nBackref:
		return firstSetInfo{complete: false, canEmpty: true}
	default:
		return unknownInfo
	}
}

// addFoldChars adds c and all runes it can match case-insensitively.
func addFoldChars(c rune, set map[rune]bool) {
	set[c] = true
	for _, cls := range foldClasses {
		for _, m := range cls {
			if m == c {
				for _, x := range cls {
					set[x] = true
				}
				return
			}
		}
	}
	set[pyLowerRune(c)] = true
	set[pyUpperRune(c)] = true
}
