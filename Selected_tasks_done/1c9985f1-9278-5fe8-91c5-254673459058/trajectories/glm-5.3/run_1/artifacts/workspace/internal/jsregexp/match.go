// Copyright (c) 2018 Chris O'Hara <cohara87@gmail.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package jsregexp

// continuation is called with the position after a node matched.
type continuation func(pos int) bool

// matcher holds the state of one match attempt.
type matcher struct {
	in   []uint16
	n    int
	re   *RegExp
	u    bool
	caps []int // 2*(nCaps+1) slots, -1 when unset
}

func newMatcher(re *RegExp, in []uint16) *matcher {
	return &matcher{
		in:   in,
		n:    len(in),
		re:   re,
		u:    re.f.unicode,
		caps: make([]int, 2*(re.nCaps+1)),
	}
}

func (m *matcher) resetCaps() {
	for i := range m.caps {
		m.caps[i] = -1
	}
}

func (m *matcher) snapshot() []int {
	s := make([]int, len(m.caps))
	copy(s, m.caps)
	return s
}

func (m *matcher) restore(s []int) { copy(m.caps, s) }

// match attempts to match n at pos, moving in dir (1 or -1), and calls k with
// the end position on success.
func (m *matcher) match(n node, pos, dir int, k continuation) bool {
	switch t := n.(type) {
	case *nEmpty:
		return k(pos)
	case *nChar:
		w, ok := m.matchChar(t, pos, dir)
		if !ok {
			return false
		}
		return k(pos + dir*w)
	case *nClass:
		w, ok := m.matchClass(t, pos, dir)
		if !ok {
			return false
		}
		return k(pos + dir*w)
	case *nDot:
		w, ok := m.matchDot(pos, dir)
		if !ok {
			return false
		}
		return k(pos + dir*w)
	case *nAssert:
		if !m.matchAssert(t.kind, pos) {
			return false
		}
		return k(pos)
	case *nPatch:
		return m.match(t.inner, pos, dir, k)
	case *nGroup:
		return m.matchGroup(t, pos, dir, k)
	case *nBackref:
		w, ok := m.matchBackref(t, pos, dir)
		if !ok {
			return false
		}
		return k(pos + dir*w)
	case *nRepeat:
		return m.repeat(t, pos, dir, t.min, t.max, k)
	case *nSeq:
		return m.matchSeq(t, 0, pos, dir, k)
	case *nAlt:
		for _, alt := range t.alts {
			saved := m.snapshot()
			if m.match(alt, pos, dir, k) {
				return true
			}
			m.restore(saved)
		}
		return false
	}
	return false
}

func (m *matcher) matchSeq(s *nSeq, i, pos, dir int, k continuation) bool {
	if i == len(s.items) {
		return k(pos)
	}
	return m.match(s.items[i], pos, dir, func(p int) bool {
		return m.matchSeq(s, i+1, p, dir, k)
	})
}

// readForward reads one code point (u mode) or code unit forward from pos.
func (m *matcher) readForward(pos int) (uint32, int) {
	c := m.in[pos]
	if m.u && c >= 0xD800 && c <= 0xDBFF && pos+1 < m.n {
		c2 := m.in[pos+1]
		if c2 >= 0xDC00 && c2 <= 0xDFFF {
			return 0x10000 + (uint32(c)-0xD800)<<10 + (uint32(c2) - 0xDC00), 2
		}
	}
	return uint32(c), 1
}

// readBackward reads one code point (u mode) or code unit ending at pos.
func (m *matcher) readBackward(pos int) (uint32, int) {
	c := m.in[pos-1]
	if m.u && c >= 0xDC00 && c <= 0xDFFF && pos >= 2 {
		c2 := m.in[pos-2]
		if c2 >= 0xD800 && c2 <= 0xDBFF {
			return 0x10000 + (uint32(c2)-0xD800)<<10 + (uint32(c) - 0xDC00), 2
		}
	}
	return uint32(c), 1
}

func (m *matcher) matchChar(c *nChar, pos, dir int) (int, bool) {
	if dir > 0 {
		if pos >= m.n {
			return 0, false
		}
		if cp, w := m.readForward(pos); cp == c.cp {
			return w, true
		}
		return 0, false
	}
	if pos <= 0 {
		return 0, false
	}
	if cp, w := m.readBackward(pos); cp == c.cp {
		return w, true
	}
	return 0, false
}

func (m *matcher) matchClass(c *nClass, pos, dir int) (int, bool) {
	if dir > 0 {
		if pos >= m.n {
			return 0, false
		}
		if cp, w := m.readForward(pos); c.set.contains(cp) {
			return w, true
		}
		return 0, false
	}
	if pos <= 0 {
		return 0, false
	}
	if cp, w := m.readBackward(pos); c.set.contains(cp) {
		return w, true
	}
	return 0, false
}

func isLineTerminator(c uint32) bool {
	return c == '\n' || c == '\r' || c == 0x2028 || c == 0x2029
}

func (m *matcher) matchDot(pos, dir int) (int, bool) {
	if dir > 0 {
		if pos >= m.n {
			return 0, false
		}
		cp, w := m.readForward(pos)
		if !m.re.f.dotAll && isLineTerminator(cp) {
			return 0, false
		}
		return w, true
	}
	if pos <= 0 {
		return 0, false
	}
	cp, w := m.readBackward(pos)
	if !m.re.f.dotAll && isLineTerminator(cp) {
		return 0, false
	}
	return w, true
}

func (m *matcher) isWordAt(p int) bool {
	if p < 0 || p >= m.n {
		return false
	}
	c := m.in[p]
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func (m *matcher) matchAssert(kind, pos int) bool {
	switch kind {
	case aCaret:
		if pos == 0 {
			return true
		}
		return m.re.f.multiline && pos <= m.n && isLineTerminator(uint32(m.in[pos-1]))
	case aDollar:
		if pos == m.n {
			return true
		}
		return m.re.f.multiline && isLineTerminator(uint32(m.in[pos]))
	case aWordBoundary:
		return m.isWordAt(pos-1) != m.isWordAt(pos)
	default: // aNotWordBoundary
		return m.isWordAt(pos-1) == m.isWordAt(pos)
	}
}

func (m *matcher) matchGroup(g *nGroup, pos, dir int, k continuation) bool {
	switch g.kind {
	case gCapture:
		return m.match(g.body, pos, dir, func(p int) bool {
			oldS, oldE := m.caps[2*g.idx], m.caps[2*g.idx+1]
			lo, hi := pos, p
			if lo > hi {
				lo, hi = hi, lo
			}
			m.caps[2*g.idx], m.caps[2*g.idx+1] = lo, hi
			if k(p) {
				return true
			}
			m.caps[2*g.idx], m.caps[2*g.idx+1] = oldS, oldE
			return false
		})
	case gNonCapture:
		return m.match(g.body, pos, dir, k)
	case gLookahead:
		saved := m.snapshot()
		if m.match(g.body, pos, 1, func(int) bool { return k(pos) }) {
			return true
		}
		m.restore(saved)
		return false
	case gNegLookahead:
		saved := m.snapshot()
		if m.match(g.body, pos, 1, func(int) bool { return true }) {
			m.restore(saved)
			return false
		}
		m.restore(saved)
		return k(pos)
	case gLookbehind:
		saved := m.snapshot()
		if m.match(g.rev, pos, -1, func(int) bool { return k(pos) }) {
			return true
		}
		m.restore(saved)
		return false
	default: // gNegLookbehind
		saved := m.snapshot()
		if m.match(g.rev, pos, -1, func(int) bool { return true }) {
			m.restore(saved)
			return false
		}
		m.restore(saved)
		return k(pos)
	}
}

// matchBackref matches the content of a capture group, forward or backward.
func (m *matcher) matchBackref(b *nBackref, pos, dir int) (int, bool) {
	s, e := m.caps[2*b.idx], m.caps[2*b.idx+1]
	if s < 0 || e < 0 {
		return 0, true // an unset backreference matches the empty string
	}
	length := e - s
	if dir > 0 {
		if pos+length > m.n {
			return 0, false
		}
		for i := 0; i < length; i++ {
			if m.in[pos+i] != m.in[s+i] {
				return 0, false
			}
		}
		return length, true
	}
	if pos-length < 0 {
		return 0, false
	}
	for i := 0; i < length; i++ {
		if m.in[pos-1-i] != m.in[e-1-i] {
			return 0, false
		}
	}
	return length, true
}

func decMin(v int64) int64 {
	if v > 0 {
		return v - 1
	}
	return 0
}

// singleConsumer reports whether n consumes exactly one character.
func singleConsumer(n node) bool {
	switch n.(type) {
	case *nChar, *nClass, *nDot:
		return true
	}
	return false
}

// repeat implements a quantifier with the spec's per-iteration capture
// clearing and empty-match protection.
func (m *matcher) repeat(r *nRepeat, pos, dir int, minLeft, maxLeft int64, k continuation) bool {
	if singleConsumer(r.child) && r.capHi <= r.capLo {
		return m.repeatSingle(r, pos, dir, k)
	}
	if r.greedy {
		if maxLeft > 0 {
			// The captures of the repeated group are cleared for each
			// iteration, before the group is matched.
			saved := m.snapshot()
			m.clearCaps(r.capLo, r.capHi)
			ok := m.match(r.child, pos, dir, func(p int) bool {
				if minLeft == 0 && p == pos {
					return false
				}
				return m.repeat(r, p, dir, decMin(minLeft), maxLeft-1, k)
			})
			if ok {
				return true
			}
			m.restore(saved)
		}
		if minLeft > 0 {
			return false
		}
		return k(pos)
	}
	// Lazy: try the shorter match first.
	if minLeft == 0 {
		saved := m.snapshot()
		if k(pos) {
			return true
		}
		m.restore(saved)
	}
	if maxLeft > 0 {
		saved := m.snapshot()
		m.clearCaps(r.capLo, r.capHi)
		ok := m.match(r.child, pos, dir, func(p int) bool {
			if minLeft == 0 && p == pos {
				return false
			}
			return m.repeat(r, p, dir, decMin(minLeft), maxLeft-1, k)
		})
		if ok {
			return true
		}
		m.restore(saved)
	}
	return false
}

func (m *matcher) clearCaps(lo, hi int) {
	if hi <= lo {
		return
	}
	for i := 2 * lo; i <= 2*hi+1; i++ {
		m.caps[i] = -1
	}
}

// stepBackWidth returns the width of the character that ends (or, when
// matching backwards, starts) at pos, for backing one iteration out.
func (m *matcher) stepBackWidth(p, dir int) int {
	if dir > 0 {
		if p <= 0 {
			return 0
		}
		_, w := m.readBackward(p)
		return w
	}
	if p >= m.n {
		return 0
	}
	_, w := m.readForward(p)
	return w
}

// repeatSingle handles a quantifier over a one-character atom without
// recursion per iteration.
func (m *matcher) repeatSingle(r *nRepeat, pos, dir int, k continuation) bool {
	end := pos
	cnt := int64(0)
	for cnt < r.max {
		var w int
		var ok bool
		switch c := r.child.(type) {
		case *nChar:
			w, ok = m.matchChar(c, end, dir)
		case *nClass:
			w, ok = m.matchClass(c, end, dir)
		case *nDot:
			w, ok = m.matchDot(end, dir)
		}
		if !ok {
			break
		}
		end += dir * w
		cnt++
	}
	if cnt < r.min {
		return false
	}
	if r.greedy {
		p := end
		for c := cnt; c >= r.min; c-- {
			saved := m.snapshot()
			if k(p) {
				return true
			}
			m.restore(saved)
			if c == r.min {
				break
			}
			w := m.stepBackWidth(p, dir)
			if w == 0 {
				return false
			}
			p -= dir * w
		}
		return false
	}
	// Lazy.
	p := pos
	for c := int64(0); c <= cnt; c++ {
		if c >= r.min {
			saved := m.snapshot()
			if k(p) {
				return true
			}
			m.restore(saved)
		}
		var w int
		var ok bool
		switch ch := r.child.(type) {
		case *nChar:
			w, ok = m.matchChar(ch, p, dir)
		case *nClass:
			w, ok = m.matchClass(ch, p, dir)
		case *nDot:
			w, ok = m.matchDot(p, dir)
		}
		if !ok {
			break
		}
		p += dir * w
	}
	return false
}
