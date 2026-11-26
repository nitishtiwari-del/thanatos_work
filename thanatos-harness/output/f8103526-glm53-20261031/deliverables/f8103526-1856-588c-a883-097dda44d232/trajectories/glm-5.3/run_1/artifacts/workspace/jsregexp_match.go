package nunjucks

import (
	"strings"
)

// find returns the first match position and capture groups at or after start,
// or -1 when there is no match.
func (p *regexPattern) find(s string, start int) (int, []captureGroup) {
	units := strUnits(s)
	for pos := start; pos <= len(units); pos++ {
		m := &matchState{units: units, pattern: p, groups: make([]captureGroup, p.numGroups+1)}
		if end, ok := m.match(p.node, pos, func(int) bool { return true }); ok {
			groups := make([]captureGroup, p.numGroups+1)
			copy(groups, m.groups)
			groups[0] = captureGroup{start: pos, end: end, matched: true}
			return pos, groups
		}
		if p.sticky {
			break
		}
	}
	return -1, nil
}

// matchState carries the state of one match attempt.
type matchState struct {
	units   []uint16
	pattern *regexPattern
	groups  []captureGroup
}

// unit returns the code unit at i, or 0 past the end.
func (m *matchState) unit(i int) uint16 {
	if i < 0 || i >= len(m.units) {
		return 0
	}
	return m.units[i]
}

// match attempts to match node at pos, calling next with the end position of
// the match. It returns the end position and whether the match succeeded.
func (m *matchState) match(node regexNode, pos int, next func(int) bool) (int, bool) {
	switch n := node.(type) {
	case *regexConcat:
		return m.matchSeq(n.parts, 0, pos, next)
	case *regexAlternate:
		for _, branch := range n.branches {
			if end, ok := m.match(branch, pos, next); ok {
				return end, true
			}
		}
		return 0, false
	case *regexChar:
		if !m.matchChar(n, pos) {
			return 0, false
		}
		if next(pos + 1) {
			return pos + 1, true
		}
		return 0, false
	case *regexAnchor:
		if !m.matchAnchor(n, pos) {
			return 0, false
		}
		if next(pos) {
			return pos, true
		}
		return 0, false
	case *regexWordBoundary:
		if m.matchBoundary(n, pos) {
			if next(pos) {
				return pos, true
			}
		}
		return 0, false
	case *regexGroup:
		saved := m.groups
		m.groups = append([]captureGroup{}, m.groups...)
		if n.index > 0 && n.index < len(m.groups) {
			m.groups[n.index] = captureGroup{start: pos}
		}
		end, ok := m.match(n.node, pos, func(end int) bool {
			if n.index > 0 && n.index < len(m.groups) {
				m.groups[n.index] = captureGroup{start: pos, end: end, matched: true}
			}
			return next(end)
		})
		if !ok {
			m.groups = saved
			return 0, false
		}
		return end, true
	case *regexRepeat:
		return m.matchRepeat(n, pos, 0, next)
	case *regexLookaround:
		if n.behind {
			return m.matchLookbehind(n, pos, next)
		}
		_, ok := m.match(n.node, pos, func(int) bool { return true })
		if ok == n.negative {
			return 0, false
		}
		if next(pos) {
			return pos, true
		}
		return 0, false
	case *regexBackref:
		if n.index >= len(m.groups) {
			if next(pos) {
				return pos, true
			}
			return 0, false
		}
		g := m.groups[n.index]
		if !g.matched {
			if next(pos) {
				return pos, true
			}
			return 0, false
		}
		want := m.slice(g.start, g.end)
		got := m.slice(pos, pos+g.end-g.start)
		if got != want {
			if m.pattern.ignoreCase {
				if strings.EqualFold(got, want) {
					end := pos + g.end - g.start
					if next(end) {
						return end, true
					}
				}
			}
			return 0, false
		}
		end := pos + g.end - g.start
		if next(end) {
			return end, true
		}
		return 0, false
	}
	return 0, false
}

// matchSeq matches a sequence of nodes, returning the position after the last
// one. The end of the whole sequence is only known once the trailing nodes
// have matched, so it is captured from the successful continuation.
func (m *matchState) matchSeq(parts []regexNode, idx, pos int, next func(int) bool) (int, bool) {
	if idx == len(parts) {
		if next(pos) {
			return pos, true
		}
		return 0, false
	}
	var total int
	_, matched := m.match(parts[idx], pos, func(end int) bool {
		rest, ok := m.matchSeq(parts, idx+1, end, next)
		if ok {
			total = rest
		}
		return ok
	})
	if !matched {
		return 0, false
	}
	return total, true
}

// slice returns the substring between two code unit positions.
func (m *matchState) slice(start, end int) string {
	if start < 0 || end > len(m.units) || start > end {
		return ""
	}
	return unitsToStr(m.units[start:end])
}

// matchChar matches a single character node at pos.
func (m *matchState) matchChar(n *regexChar, pos int) bool {
	if pos >= len(m.units) {
		return false
	}
	r := rune(m.units[pos])
	if n.any {
		if m.pattern.dotAll {
			return true
		}
		return r != '\n' && r != '\r' && r != 0x2028 && r != 0x2029
	}
	if n.class != nil {
		return n.class.containsRune(r, m.pattern.ignoreCase)
	}
	if m.pattern.ignoreCase {
		lo, hi := n.ch, n.ch
		if alt, ok := foldCase(n.ch); ok {
			lo, hi = alt, n.ch
			if lo > hi {
				lo, hi = hi, lo
			}
		}
		if r == lo || r == hi {
			return true
		}
		return false
	}
	return r == n.ch
}

// matchAnchor matches ^ and $.
func (m *matchState) matchAnchor(n *regexAnchor, pos int) bool {
	if n.start {
		if pos == 0 {
			return true
		}
		return m.pattern.multiline && m.unit(pos-1) == '\n'
	}
	if pos == len(m.units) {
		return true
	}
	return m.pattern.multiline && m.unit(pos) == '\n'
}

// matchBoundary matches \b and \B.
func (m *matchState) matchBoundary(n *regexWordBoundary, pos int) bool {
	before := pos > 0 && isWordUnit(m.unit(pos-1))
	after := pos < len(m.units) && isWordUnit(m.unit(pos))
	boundary := before != after
	if n.negated {
		return !boundary
	}
	return boundary
}

// isWordUnit reports whether a code unit is a word character.
func isWordUnit(u uint16) bool {
	switch {
	case u >= 'a' && u <= 'z':
		return true
	case u >= 'A' && u <= 'Z':
		return true
	case u >= '0' && u <= '9':
		return true
	case u == '_':
		return true
	}
	return false
}

// matchRepeat matches a quantified node, trying the greedy or lazy order. The
// end position of the whole repeat is only known once the trailing iterations
// and the rest of the pattern have matched, so it comes from the continuation.
func (m *matchState) matchRepeat(n *regexRepeat, pos, count int, next func(int) bool) (int, bool) {
	canMore := n.max < 0 || count < n.max
	tryMore := func() (int, bool) {
		if !canMore {
			return 0, false
		}
		var total int
		_, ok := m.match(n.node, pos, func(end int) bool {
			if end == pos && n.min <= count {
				// An empty match cannot make progress.
				return false
			}
			rest, ok := m.matchRepeat(n, end, count+1, next)
			if ok {
				total = rest
			}
			return ok
		})
		if !ok {
			return 0, false
		}
		return total, true
	}
	tryDone := func() (int, bool) {
		if count < n.min {
			return 0, false
		}
		if next(pos) {
			return pos, true
		}
		return 0, false
	}

	if n.lazy {
		if end, ok := tryDone(); ok {
			return end, true
		}
		return tryMore()
	}
	if end, ok := tryMore(); ok {
		return end, true
	}
	return tryDone()
}

// matchLookbehind matches a lookbehind assertion.
func (m *matchState) matchLookbehind(n *regexLookaround, pos int, next func(int) bool) (int, bool) {
	matched := false
	for start := pos; start >= 0 && !matched; start-- {
		_, ok := m.match(n.node, start, func(end int) bool { return end == pos })
		matched = ok
	}
	if matched == n.negative {
		return 0, false
	}
	if next(pos) {
		return pos, true
	}
	return 0, false
}
