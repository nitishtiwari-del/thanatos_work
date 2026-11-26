package pyre

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type undoEntry struct{ slot, val int }

type btEntry struct {
	pc, pos, undo int
}

type machine struct {
	re        *Regexp
	s         string
	slots     []int
	undo      []undoEntry
	guardBase int
	end       int
	stacks    [][]btEntry
	depth     int
}

func (re *Regexp) newMachine(s string) *machine {
	n := 2*(re.ngroup+1) + re.nguard
	m := &machine{re: re, s: s, slots: make([]int, n), guardBase: 2 * (re.ngroup + 1)}
	for i := range m.slots {
		m.slots[i] = -1
	}
	return m
}

func (m *machine) reset() {
	for i := range m.slots {
		m.slots[i] = -1
	}
	m.undo = m.undo[:0]
}

func (m *machine) set(slot, val int) {
	m.undo = append(m.undo, undoEntry{slot, m.slots[slot]})
	m.slots[slot] = val
}

func (m *machine) unwind(to int) {
	for len(m.undo) > to {
		e := m.undo[len(m.undo)-1]
		m.undo = m.undo[:len(m.undo)-1]
		m.slots[e.slot] = e.val
	}
}

func (m *machine) getStack() []btEntry {
	if m.depth < len(m.stacks) {
		return m.stacks[m.depth][:0]
	}
	m.stacks = append(m.stacks, nil)
	return nil
}

func (m *machine) putStack(depth int, st []btEntry) {
	m.stacks[depth] = st
}

// run executes prog from pc at pos. When endAnchor is non-negative the match
// must finish exactly there (used to implement lookbehind).
func (m *machine) run(prog []inst, pc, pos, endAnchor int) bool {
	depth := m.depth
	stack := m.getStack()
	m.depth++
	defer func() {
		m.depth--
		m.putStack(depth, stack)
	}()

	base := len(m.undo)
	for {
		fail := false
		in := &prog[pc]
		switch in.op {
		case iChar:
			if pos < len(m.s) {
				r := rune(m.s[pos])
				w := 1
				if r >= utf8.RuneSelf {
					r, w = utf8.DecodeRuneInString(m.s[pos:])
				}
				if in.cls.matches(r) {
					pos += w
					pc++
				} else {
					fail = true
				}
			} else {
				fail = true
			}
		case iSplit:
			stack = append(stack, btEntry{in.y, pos, len(m.undo)})
			pc = in.x
		case iJmp:
			pc = in.x
		case iSave:
			m.set(in.x, pos)
			pc++
		case iSetGuard:
			m.set(m.guardBase+in.x, pos)
			pc++
		case iCheckGuard:
			if m.slots[m.guardBase+in.x] == pos {
				// The iteration consumed nothing: leave the loop.
				pc = in.y
			} else {
				pc++
			}
		case iAssert:
			if m.assert(in.x, pos) {
				pc++
			} else {
				fail = true
			}
		case iBackref:
			s, e := m.slots[2*in.x], m.slots[2*in.x+1]
			if s < 0 || e < 0 {
				fail = true
				break
			}
			n, ok := m.matchBackref(m.s[s:e], pos)
			if !ok {
				fail = true
			} else {
				pos += n
				pc++
			}
		case iLook:
			if m.look(in.look, pos) {
				pc++
			} else {
				fail = true
			}
		case iMatch:
			if endAnchor >= 0 && pos != endAnchor {
				fail = true
			} else {
				m.end = pos
				return true
			}
		}
		if fail {
			if len(stack) == 0 {
				m.unwind(base)
				return false
			}
			e := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			m.unwind(e.undo)
			pc, pos = e.pc, e.pos
		}
	}
}

func (m *machine) matchBackref(want string, pos int) (int, bool) {
	if m.re.flags&IgnoreCase == 0 {
		if strings.HasPrefix(m.s[pos:], want) {
			return len(want), true
		}
		return 0, false
	}
	n := 0
	for _, wr := range want {
		if pos+n >= len(m.s) {
			return 0, false
		}
		gr, w := utf8.DecodeRuneInString(m.s[pos+n:])
		if !runeEqualFold(gr, wr) {
			return 0, false
		}
		n += w
	}
	return n, true
}

func runeEqualFold(a, b rune) bool {
	if a == b {
		return true
	}
	for f := unicode.SimpleFold(a); f != a; f = unicode.SimpleFold(f) {
		if f == b {
			return true
		}
	}
	return false
}

func (m *machine) assert(kind, pos int) bool {
	switch kind {
	case assertBOS:
		return pos == 0
	case assertBOL:
		return pos == 0 || m.s[pos-1] == '\n'
	case assertEOS:
		return pos == len(m.s)
	case assertEOL:
		if pos == len(m.s) {
			return true
		}
		if m.s[pos] == '\n' {
			return m.re.flags&Multiline != 0 || pos == len(m.s)-1
		}
		return false
	case assertWordB, assertNotWB:
		before := false
		if pos > 0 {
			r, _ := utf8.DecodeLastRuneInString(m.s[:pos])
			before = isWordRune(r)
		}
		after := false
		if pos < len(m.s) {
			r, _ := utf8.DecodeRuneInString(m.s[pos:])
			after = isWordRune(r)
		}
		if kind == assertWordB {
			return before != after
		}
		return before == after
	}
	return false
}

func (m *machine) look(li *lookInfo, pos int) bool {
	undoBase := len(m.undo)
	matched := false
	if !li.behind {
		matched = m.run(li.prog, 0, pos, -1)
	} else {
		max := li.max
		if max < 0 {
			max = pos
		}
		// Walk backwards rune by rune, trying the widest candidate first.
		starts := make([]int, 0, max+1)
		p := pos
		for n := 0; n <= max && p >= 0; n++ {
			if n >= li.min {
				starts = append(starts, p)
			}
			if p == 0 {
				break
			}
			_, w := utf8.DecodeLastRuneInString(m.s[:p])
			p -= w
		}
		for i := len(starts) - 1; i >= 0; i-- {
			if m.run(li.prog, 0, starts[i], pos) {
				matched = true
				break
			}
		}
	}
	if li.negate {
		m.unwind(undoBase)
		return !matched
	}
	if !matched {
		m.unwind(undoBase)
	}
	return matched
}

// Match is the result of a successful match, mirroring re.Match.
type Match struct {
	Str  string
	caps []int
	re   *Regexp
}

// Start returns the start offset of the whole match.
func (m *Match) Start() int { return m.caps[0] }

// End returns the end offset of the whole match.
func (m *Match) End() int { return m.caps[1] }

// Group returns the text of group i, empty if the group did not participate.
func (m *Match) Group(i int) string {
	s, _ := m.GroupOK(i)
	return s
}

// GroupOK returns the text of group i and whether it participated in the match.
func (m *Match) GroupOK(i int) (string, bool) {
	if i < 0 || 2*i+1 >= len(m.caps) {
		return "", false
	}
	s, e := m.caps[2*i], m.caps[2*i+1]
	if s < 0 || e < 0 {
		return "", false
	}
	return m.Str[s:e], true
}

// Has reports whether group i participated in the match.
func (m *Match) Has(i int) bool {
	_, ok := m.GroupOK(i)
	return ok
}

// StartOf returns the start offset of group i, or -1.
func (m *Match) StartOf(i int) int {
	if 2*i+1 >= len(m.caps) {
		return -1
	}
	return m.caps[2*i]
}

// EndOf returns the end offset of group i, or -1.
func (m *Match) EndOf(i int) int {
	if 2*i+1 >= len(m.caps) {
		return -1
	}
	return m.caps[2*i+1]
}

// Named returns the text of the named group.
func (m *Match) Named(name string) string {
	s, _ := m.NamedOK(name)
	return s
}

// NamedOK returns the text of the named group and whether it participated.
func (m *Match) NamedOK(name string) (string, bool) {
	i := m.re.GroupIndex(name)
	if i < 0 {
		return "", false
	}
	return m.GroupOK(i)
}

// Regs returns the (start, end) pairs of every group, like Match.regs.
func (m *Match) Regs() [][2]int {
	out := make([][2]int, len(m.caps)/2)
	for i := range out {
		out[i] = [2]int{m.caps[2*i], m.caps[2*i+1]}
	}
	return out
}

// NumGroups returns the number of capturing groups of the pattern.
func (m *Match) NumGroups() int { return m.re.ngroup }

func (m *machine) capture() []int {
	caps := make([]int, 2*(m.re.ngroup+1))
	copy(caps, m.slots[:len(caps)])
	caps[1] = m.end
	return caps
}

// MatchAt anchors the pattern at pos, like Pattern.match(s, pos).
func (re *Regexp) MatchAt(s string, pos int) *Match {
	if pos > len(s) || pos < 0 {
		return nil
	}
	m := re.newMachine(s)
	if !m.run(re.prog, 0, pos, -1) {
		return nil
	}
	return &Match{Str: s, caps: m.capture(), re: re}
}

// Find searches for the leftmost match at or after pos, like
// Pattern.search(s, pos).
func (re *Regexp) Find(s string, pos int) *Match {
	if pos < 0 {
		pos = 0
	}
	if pos > len(s) {
		return nil
	}
	m := re.newMachine(s)
	if re.search(m, s, pos) {
		return &Match{Str: s, caps: m.capture(), re: re}
	}
	return nil
}

func (re *Regexp) search(m *machine, s string, pos int) bool {
	for p := pos; p <= len(s); {
		if f := re.filter; f != nil {
			p = f.advance(s, p)
			if p < 0 {
				return false
			}
		}
		m.reset()
		if m.run(re.prog, 0, p, -1) {
			return true
		}
		if re.anchored || p >= len(s) {
			return false
		}
		_, w := utf8.DecodeRuneInString(s[p:])
		p += w
	}
	return false
}

// advance returns the first position at or after p holding a rune that can
// start a match, or -1 when there is none.
func (f *prefilter) advance(s string, p int) int {
	if f.nbytes == 1 && !f.nonASCII {
		idx := strings.IndexByte(s[p:], f.onlyByte)
		if idx < 0 {
			return -1
		}
		return p + idx
	}
	for p < len(s) {
		b := s[p]
		if b < utf8.RuneSelf {
			if f.ascii[b] {
				return p
			}
			p++
			continue
		}
		if f.nonASCII {
			return p
		}
		_, w := utf8.DecodeRuneInString(s[p:])
		p += w
	}
	return -1
}

// FindAll returns all non-overlapping matches, like finditer.
func (re *Regexp) FindAll(s string) []*Match {
	return re.FindAllFrom(s, 0)
}

// FindAllFrom returns all non-overlapping matches starting at pos.
func (re *Regexp) FindAllFrom(s string, pos int) []*Match {
	var out []*Match
	re.iterate(s, pos, func(m *Match) bool {
		out = append(out, m)
		return true
	})
	return out
}

// iterate walks non-overlapping matches using Python's scanning rules: after
// an empty match the scan resumes one character later.
func (re *Regexp) iterate(s string, pos int, fn func(*Match) bool) {
	m := re.newMachine(s)
	for pos <= len(s) {
		if !re.search(m, s, pos) {
			return
		}
		mt := &Match{Str: s, caps: m.capture(), re: re}
		if !fn(mt) {
			return
		}
		if mt.End() == mt.Start() {
			pos = mt.End()
			if pos >= len(s) {
				return
			}
			_, w := utf8.DecodeRuneInString(s[pos:])
			pos += w
		} else {
			pos = mt.End()
		}
	}
}
