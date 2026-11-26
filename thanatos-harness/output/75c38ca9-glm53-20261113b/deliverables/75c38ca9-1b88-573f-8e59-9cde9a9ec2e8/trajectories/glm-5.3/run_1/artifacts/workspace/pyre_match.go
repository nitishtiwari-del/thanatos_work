package markdown2

// The pyre matcher: a backtracking matcher over the AST that reproduces
// Python's `re` match semantics, including greedy/lazy repetition with
// zero-width protection, capture groups, look-ahead and look-behind.

type cont func() bool

type matcher struct {
	re      *pyRegexp
	s       []rune
	pos     int // current position (absolute)
	end     int // endpos (exclusive)
	marks   []int
	markStk []int // saved marks stack for backtracking
}

// pushMarks saves the current marks on the backtracking stack, returning the
// stack depth to restore with.
func (m *matcher) pushMarks() int {
	base := len(m.markStk)
	m.markStk = append(m.markStk, m.marks...)
	return base
}

func (m *matcher) popMarks(base int) {
	n := len(m.marks)
	copy(m.marks, m.markStk[base:base+n])
	m.markStk = m.markStk[:base]
}

// resetMarks clears all marks.
func (m *matcher) resetMarks() {
	for i := range m.marks {
		m.marks[i] = -1
	}
}

func (re *pyRegexp) newMatcher(s []rune, pos, end int) *matcher {
	m := &matcher{re: re, s: s, pos: pos, end: end}
	m.marks = make([]int, 2*(re.ngroups+1))
	m.markStk = make([]int, 0, 4*len(m.marks))
	m.resetMarks()
	return m
}

// exec attempts to match node n at m.pos. On success it calls k (with m.pos at
// the end of the match) and returns its result. On failure m.pos is restored;
// marks are restored by the choice points.
func (m *matcher) exec(n pyNode, k cont) bool {
	pos0 := m.pos
	if m.execInner(n, k) {
		return true
	}
	m.pos = pos0
	return false
}

func (m *matcher) execInner(n pyNode, k cont) bool {
	switch t := n.(type) {
	case nil:
		return k()
	case *nSeq:
		if len(t.subs) == 0 {
			return k()
		}
		var run func(i int) bool
		run = func(i int) bool {
			if i == len(t.subs) {
				return k()
			}
			return m.exec(t.subs[i], func() bool { return run(i + 1) })
		}
		return run(0)
	case *nAlt:
		for _, sub := range t.subs {
			base := m.pushMarks()
			if m.exec(sub, k) {
				return true
			}
			m.popMarks(base)
		}
		return false
	case *nGroup:
		if t.idx == 0 {
			return m.exec(t.sub, k)
		}
		start := m.pos
		slot := t.idx * 2
		return m.exec(t.sub, func() bool {
			m.marks[slot] = start
			m.marks[slot+1] = m.pos
			return k()
		})
	case *nFlags:
		return m.exec(t.sub, k)
	case *nLiteral:
		if m.pos >= m.end {
			return false
		}
		c := m.s[m.pos]
		if t.ign {
			if !foldEqual(c, t.ch) {
				return false
			}
		} else if c != t.ch {
			return false
		}
		m.pos++
		if k() {
			return true
		}
		m.pos--
		return false
	case *nClass:
		if m.pos >= m.end {
			return false
		}
		c := m.s[m.pos]
		if !m.classMatch(t, c) {
			return false
		}
		m.pos++
		if k() {
			return true
		}
		m.pos--
		return false
	case *nAny:
		if m.pos >= m.end {
			return false
		}
		c := m.s[m.pos]
		if !t.all && c == '\n' {
			return false
		}
		m.pos++
		if k() {
			return true
		}
		m.pos--
		return false
	case *nAssert:
		if !m.assertOK(t.kind) {
			return false
		}
		return k()
	case *nBackref:
		st, en := m.marks[t.idx*2], m.marks[t.idx*2+1]
		if st < 0 || en < 0 {
			return false
		}
		length := en - st
		if length < 0 || m.pos+length > m.end {
			return false
		}
		ign := m.re.flags&pyI != 0
		if ign {
			for i := 0; i < length; i++ {
				if !foldEqual(m.s[m.pos+i], m.s[st+i]) {
					return false
				}
			}
		} else {
			for i := 0; i < length; i++ {
				if m.s[m.pos+i] != m.s[st+i] {
					return false
				}
			}
		}
		m.pos += length
		if k() {
			return true
		}
		m.pos -= length
		return false
	case *nLook:
		if t.behind {
			return m.lookBehind(t, k)
		}
		return m.lookAhead(t, k)
	case *nRepeat:
		if s1, ok := m.simpleBody(t.sub); ok {
			if t.lazy {
				return m.repeatSimpleLazy(s1, t.min, t.max, k)
			}
			return m.repeatSimpleGreedy(s1, t.min, t.max, k)
		}
		if t.lazy {
			return m.repeatLazy(t.sub, t.min, t.max, k)
		}
		return m.repeatGreedy(t.sub, t.min, t.max, k)
	default:
		return false
	}
}

func (m *matcher) lookAhead(t *nLook, k cont) bool {
	pos0 := m.pos
	base := m.pushMarks()
	ok := m.exec(t.sub, func() bool { return true })
	m.pos = pos0
	if t.neg {
		m.popMarks(base)
		if ok {
			return false
		}
		return k()
	}
	if !ok {
		m.popMarks(base)
		return false
	}
	// keep captures made inside the lookahead
	if k() {
		return true
	}
	m.popMarks(base)
	return false
}

// lookBehind matches (?<=...) and (?<!...). The body must end exactly at the
// current position and has a fixed width.
func (m *matcher) lookBehind(t *nLook, k cont) bool {
	target := m.pos
	start := target - t.width
	if start < 0 {
		if t.neg {
			return k()
		}
		return false
	}
	pos0 := m.pos
	base := m.pushMarks()
	m.pos = start
	ok := m.exec(t.sub, func() bool { return m.pos == target })
	m.pos = pos0
	if t.neg {
		m.popMarks(base)
		if ok {
			return false
		}
		return k()
	}
	if !ok {
		m.popMarks(base)
		return false
	}
	if k() {
		return true
	}
	m.popMarks(base)
	return false
}

// simpleBody reports whether n matches exactly one rune without captures, and
// returns a predicate for that rune.
func (m *matcher) simpleBody(n pyNode) (func(rune) bool, bool) {
	switch t := n.(type) {
	case *nLiteral:
		if t.ign {
			ch := t.ch
			return func(c rune) bool { return foldEqual(c, ch) }, true
		}
		ch := t.ch
		return func(c rune) bool { return c == ch }, true
	case *nClass:
		return func(c rune) bool { return m.classMatch(t, c) }, true
	case *nAny:
		if t.all {
			return func(rune) bool { return true }, true
		}
		return func(c rune) bool { return c != '\n' }, true
	case *nFlags:
		return m.simpleBody(t.sub)
	case *nGroup:
		if t.idx == 0 {
			return m.simpleBody(t.sub)
		}
	}
	return nil, false
}

// repeatSimpleGreedy handles repeats of a one-rune body, iteratively.
func (m *matcher) repeatSimpleGreedy(match1 func(rune) bool, min, max int, k cont) bool {
	start := m.pos
	limit := max
	if limit < 0 {
		limit = m.end - m.pos
	}
	end := m.pos
	count := 0
	for end < m.end && count < limit && match1(m.s[end]) {
		end++
		count++
	}
	base := m.pushMarks()
	for i := count; i >= min; i-- {
		m.pos = end
		if k() {
			return true
		}
		m.popMarks(base)
		end--
		if end < start {
			break
		}
	}
	m.pos = start
	return false
}

// repeatSimpleLazy handles lazy repeats of a one-rune body, iteratively.
func (m *matcher) repeatSimpleLazy(match1 func(rune) bool, min, max int, k cont) bool {
	limit := max
	if limit < 0 {
		limit = m.end - m.pos
	}
	pos := m.pos
	count := 0
	base := m.pushMarks()
	for {
		if count >= min {
			m.pos = pos
			if k() {
				return true
			}
			m.popMarks(base)
		}
		if count >= limit || pos >= m.end || !match1(m.s[pos]) {
			return false
		}
		pos++
		count++
	}
}

// repeatGreedy implements sre's MAX_UNTIL semantics for a general body: the
// body runs, then the decision whether to stop or iterate again is taken at
// the end of each iteration (zero-width protection compares the iteration's
// end with its start).
func (m *matcher) repeatGreedy(sub pyNode, min, max int, k cont) bool {
	// until is called at the end of iteration `count` (>= 1); lastStart is
	// where that iteration started and m.pos is where it ended.
	var until func(count int, lastStart int) bool
	until = func(count int, lastStart int) bool {
		if count < min {
			startPos := m.pos
			base := m.pushMarks()
			ok := m.exec(sub, func() bool { return until(count+1, startPos) })
			if !ok {
				m.popMarks(base)
				m.pos = startPos
			}
			return ok
		}
		if (max < 0 || count < max) && m.pos != lastStart {
			// try one more iteration; the backtracking point is the tail at
			// the current position
			savedPos := m.pos
			base := m.pushMarks()
			ok := m.exec(sub, func() bool { return until(count+1, savedPos) })
			if ok {
				return true
			}
			m.popMarks(base)
			m.pos = savedPos
			return k()
		}
		return k()
	}
	startPos := m.pos
	base := m.pushMarks()
	ok := m.exec(sub, func() bool { return until(1, startPos) })
	if ok {
		return true
	}
	m.popMarks(base)
	m.pos = startPos
	if min > 0 {
		return false
	}
	// zero iterations is a valid option
	return k()
}

// repeatLazy implements sre's MIN_UNTIL semantics for a general body.
func (m *matcher) repeatLazy(sub pyNode, min, max int, k cont) bool {
	var until func(count int, lastStart int) bool
	until = func(count int, lastStart int) bool {
		if count >= min {
			base := m.pushMarks()
			if k() {
				return true
			}
			m.popMarks(base)
			if max >= 0 && count >= max {
				return false
			}
			if m.pos == lastStart {
				// zero-width protection: the last iteration was empty
				return false
			}
		}
		startPos := m.pos
		base := m.pushMarks()
		ok := m.exec(sub, func() bool { return until(count+1, startPos) })
		if !ok {
			m.popMarks(base)
			m.pos = startPos
		}
		return ok
	}
	if min == 0 {
		// zero iterations first
		base := m.pushMarks()
		if k() {
			return true
		}
		m.popMarks(base)
	}
	startPos := m.pos
	base := m.pushMarks()
	ok := m.exec(sub, func() bool { return until(1, startPos) })
	if ok {
		return true
	}
	m.popMarks(base)
	m.pos = startPos
	return false
}

// assertOK evaluates zero-width assertions at m.pos.
func (m *matcher) assertOK(kind int) bool {
	switch kind {
	case assertBOL:
		return m.pos == 0 || m.s[m.pos-1] == '\n'
	case assertBOA:
		return m.pos == 0
	case assertEOLM:
		return m.pos == m.end || m.s[m.pos] == '\n'
	case assertEOLE:
		return m.pos == m.end || (m.pos == m.end-1 && m.s[m.pos] == '\n')
	case assertEOA:
		return m.pos == m.end
	case assertBoundary, assertNotBound:
		before := false
		if m.pos > 0 && m.pos <= len(m.s) {
			before = isReWordRune(m.s[m.pos-1])
		}
		after := false
		if m.pos < m.end {
			after = isReWordRune(m.s[m.pos])
		}
		b := before != after
		if kind == assertBoundary {
			return b
		}
		return !b
	}
	return false
}

func (m *matcher) classMatch(c *nClass, r rune) bool {
	match := m.classMatchPositive(c, r)
	if c.negate {
		return !match
	}
	return match
}

func (m *matcher) classMatchPositive(c *nClass, r rune) bool {
	for i := range c.items {
		item := &c.items[i]
		switch item.kind {
		case itemRune:
			if c.ign {
				if foldEqual(r, item.lo) {
					return true
				}
			} else if r == item.lo {
				return true
			}
		case itemRange:
			if item.lo <= r && r <= item.hi {
				return true
			}
			if c.ign {
				for _, p := range foldPartners(r) {
					if item.lo <= p && p <= item.hi {
						return true
					}
				}
			}
		case itemClass:
			if m.builtinClassMatch(item, r) {
				return true
			}
		}
	}
	return false
}

// builtinClassMatch matches \d \s \w (and their negations) for a class item.
func (m *matcher) builtinClassMatch(item *classItem, r rune) bool {
	var v bool
	switch item.lo {
	case classDigit:
		if item.hi == 1 { // locale
			v = r >= '0' && r <= '9'
		} else {
			v = isReDigitRune(r)
		}
	case classSpace:
		if item.hi == 1 {
			v = r == ' ' || (r >= '\t' && r <= '\r')
		} else {
			v = isReSpaceRune(r)
		}
	case classWord:
		if item.hi == 1 {
			v = (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'
		} else {
			v = isReWordRune(r)
		}
	}
	if item.neg {
		return !v
	}
	return v
}
