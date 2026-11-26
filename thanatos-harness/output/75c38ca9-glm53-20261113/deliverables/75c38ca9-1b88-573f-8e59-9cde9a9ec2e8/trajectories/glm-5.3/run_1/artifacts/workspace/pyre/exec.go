package pyre

import "sync"

// The matcher is a backtracking virtual machine. Every state that can be
// re-entered (the target of a backward jump, and every deferred alternative)
// is looked up in a memo table of failed states, so the amount of work is
// bounded by the number of distinct (pc, position) states instead of growing
// exponentially with backtracking.

type frameKind uint8

const (
	frameAlt  frameKind = iota // deferred alternative: start exploring it when popped
	frameMemo                  // records the failure of a state when popped
)

type frame struct {
	kind     frameKind
	pc       int32
	sp       int32
	trailLen int
	refKey   string
}

type trailEntry struct {
	isLoop bool
	idx    int32
	val    int32
}

// matcherPool recycles matchers between matches. A match allocates its
// capture, stack and trail slices, and reusing them keeps repeated matches
// (as the ReDoS cases perform) from spending most of their time in the
// garbage collector.
var matcherPool = sync.Pool{New: func() any { return new(matcher) }}

// memoTable remembers states that cannot match. When the pattern has no
// backreferences a flat bitmap is used; otherwise an exact map keyed on the
// content of the referenced groups.
type memoTable struct {
	base     int32
	nSP      int32
	nInst    int32
	bits     []uint64
	hasExact bool
	exact    map[memoKey]struct{}
}

type memoKey struct {
	pc int32
	sp int32
	rf string
}

func newMemoTable(nInst, base, endpos int, hasExact bool) *memoTable {
	t := &memoTable{base: int32(base), nInst: int32(nInst), hasExact: hasExact}
	n := int32(endpos) - int32(base) + 2
	if n < 2 {
		n = 2
	}
	t.nSP = n
	if hasExact {
		t.exact = make(map[memoKey]struct{})
	} else {
		words := (int(nInst)*int(n) + 63) / 64
		if words < 1 {
			words = 1
		}
		t.bits = make([]uint64, words)
	}
	return t
}

func (t *memoTable) failed(pc, sp int32, key memoKey) {
	if t.hasExact {
		t.exact[key] = struct{}{}
		return
	}
	off := (sp - t.base)
	if off < 0 || off >= t.nSP {
		return
	}
	if pc < 0 || pc >= t.nInst {
		return
	}
	idx := int(pc)*int(t.nSP) + int(off)
	t.bits[idx/64] |= 1 << uint(idx%64)
}

func (t *memoTable) isFailed(pc, sp int32, key memoKey) bool {
	if t.hasExact {
		_, ok := t.exact[key]
		return ok
	}
	off := (sp - t.base)
	if off < 0 || off >= t.nSP {
		return false
	}
	if pc < 0 || pc >= t.nInst {
		return false
	}
	idx := int(pc)*int(t.nSP) + int(off)
	return t.bits[idx/64]&(1<<uint(idx%64)) != 0
}

type matcher struct {
	re     *Regexp
	prog   []inst
	text   string
	start  int
	endpos int
	target int // position a lookbehind sub-match must end at
	caps   []int32
	trail  []trailEntry
	stack  []frame
	loopSP []int32
	memo   *memoTable
	exact  bool // pattern has backreferences: keys include group contents
}

func newMatcher(re *Regexp, prog []inst, text string, start, endpos int, memo *memoTable) *matcher {
	m := matcherPool.Get().(*matcher)
	m.re = re
	m.prog = prog
	m.text = text
	m.start = start
	m.endpos = endpos
	m.memo = memo
	m.caps = resetInt32(m.caps, re.info.nSlots)
	if re.info.nLoops > 0 {
		m.loopSP = resetInt32(m.loopSP, re.info.nLoops)
	}
	m.exact = re.info.hasBackref
	m.target = endpos
	m.stack = m.stack[:0]
	m.trail = m.trail[:0]
	return m
}

// release returns a matcher to the pool. The captures it recorded are
// copied out before a match is handed back, so nothing aliases its slices.
func (m *matcher) release() {
	matcherPool.Put(m)
}

// resetInt32 resizes s to n entries, reallocating when needed, and fills it
// with -1.
func resetInt32(s []int32, n int) []int32 {
	if cap(s) < n {
		s = make([]int32, n)
	}
	s = s[:n]
	for i := range s {
		s[i] = -1
	}
	return s
}

func (m *matcher) keyFor(pc, sp int32) memoKey {
	if !m.exact {
		return memoKey{}
	}
	k := memoKey{pc: pc, sp: sp}
	if len(m.re.info.refGroups) == 0 {
		return k
	}
	buf := make([]byte, 0, 16)
	for _, g := range m.re.info.refGroups {
		s, e := m.caps[2*g], m.caps[2*g+1]
		switch {
		case s < 0 && e < 0:
			// The group has not been entered.
			buf = append(buf, 0xFF)
		case s >= 0 && e < 0:
			// The group is currently open (a loop head inside its body):
			// the start offset matters, because it decides what the group
			// will contain once it closes.
			buf = append(buf, 0xFD)
			buf = append(buf, byte(s), byte(s>>8), byte(s>>16), byte(s>>24))
		default:
			buf = append(buf, 0xFE)
			buf = append(buf, m.text[s:e]...)
		}
	}
	k.rf = string(buf)
	return k
}

func (m *matcher) unwindTo(n int) {
	for len(m.trail) > n {
		e := m.trail[len(m.trail)-1]
		m.trail = m.trail[:len(m.trail)-1]
		if e.isLoop {
			m.loopSP[e.idx] = e.val
		} else {
			m.caps[e.idx] = e.val
		}
	}
}

// adoptCaps copies the capture slots that the sub-match set into the current
// capture state, recording the previous values in the trail so that
// backtracking restores them.
func (m *matcher) adoptCaps(sm *matcher) {
	for i := 0; i+1 < len(sm.caps); i += 2 {
		if sm.caps[i] >= 0 && sm.caps[i+1] >= 0 {
			m.trail = append(m.trail, trailEntry{idx: int32(i), val: m.caps[i]})
			m.trail = append(m.trail, trailEntry{idx: int32(i + 1), val: m.caps[i+1]})
			m.caps[i] = sm.caps[i]
			m.caps[i+1] = sm.caps[i+1]
		}
	}
}

// run executes the program from sp and returns the end position, or -1.
func (m *matcher) run(sp int32) int32 {
	pc := int32(0)
	// The initial state may also be worth memoizing when it is a memo point,
	// which is handled below through the normal dispatch.
	for {
		in := &m.prog[pc]
		if in.memo {
			key := m.keyFor(pc, sp)
			if m.memo.isFailed(pc, sp, key) {
				goto fail
			}
			m.stack = append(m.stack, frame{kind: frameMemo, pc: pc, sp: sp,
				trailLen: len(m.trail), refKey: key.rf})
		}
		switch in.op {
		case opChar:
			if sp >= int32(m.endpos) {
				goto fail
			}
			r, w := decodeRune(m.text, int(sp))
			if r != in.r {
				goto fail
			}
			sp += int32(w)
			pc++
		case opCharIC:
			if sp >= int32(m.endpos) {
				goto fail
			}
			r, w := decodeRune(m.text, int(sp))
			if !equalIC(r, in.r) {
				goto fail
			}
			sp += int32(w)
			pc++
		case opClass:
			if sp >= int32(m.endpos) {
				goto fail
			}
			r, w := decodeRune(m.text, int(sp))
			if !in.cls.matches(r, in.ic, in.ascii) {
				goto fail
			}
			sp += int32(w)
			pc++
		case opAny:
			if sp >= int32(m.endpos) {
				goto fail
			}
			r, w := decodeRune(m.text, int(sp))
			if r == '\n' {
				goto fail
			}
			sp += int32(w)
			pc++
		case opAnyNL:
			if sp >= int32(m.endpos) {
				goto fail
			}
			_, w := decodeRune(m.text, int(sp))
			sp += int32(w)
			pc++
		case opSplit:
			var pref, alt int32
			if in.flags&fLazy != 0 {
				pref, alt = in.pc2, in.pc
			} else {
				pref, alt = in.pc, in.pc2
			}
			key := m.keyFor(alt, sp)
			if !m.memo.isFailed(alt, sp, key) {
				m.stack = append(m.stack, frame{kind: frameAlt, pc: alt, sp: sp,
					trailLen: len(m.trail), refKey: key.rf})
			}
			if in.flags&fLoop != 0 {
				m.trail = append(m.trail, trailEntry{isLoop: true, idx: in.idx, val: m.loopSP[in.idx]})
				m.loopSP[in.idx] = sp
			}
			pc = pref
		case opJmp:
			pc = in.pc
		case opJmpLoop:
			// A loop body that matched without consuming anything ends the
			// loop (Python's semantics: the empty iteration is accepted and
			// the repeat terminates).
			if m.loopSP[in.idx] == sp {
				pc = in.pc2
			} else {
				pc = in.pc
			}
		case opSave:
			m.trail = append(m.trail, trailEntry{idx: in.idx, val: m.caps[in.idx]})
			m.caps[in.idx] = sp
			pc++
		case opBeginText:
			if sp != 0 {
				goto fail
			}
			pc++
		case opEndText:
			// \Z: end of the (truncated) string only
			if sp != int32(m.endpos) {
				goto fail
			}
			pc++
		case opEndStr:
			// $ without re.M: end of the string, or just before a newline at
			// the end of the string
			if sp != int32(m.endpos) {
				if sp != int32(m.endpos)-1 || m.endpos == 0 || m.text[m.endpos-1] != '\n' {
					goto fail
				}
			}
			pc++
		case opBeginLine:
			// ^ with re.M: start of string or after any newline
			if sp != 0 && m.text[sp-1] != '\n' {
				goto fail
			}
			pc++
		case opEndLine:
			// $ with re.M: end of string or before any newline
			if sp != int32(m.endpos) {
				if sp >= int32(len(m.text)) || m.text[sp] != '\n' {
					goto fail
				}
			}
			pc++
		case opWordB, opNotWordB:
			before := false
			if sp > 0 {
				r, _ := decodeLastRune(m.text, int(sp))
				before = isWordSet(r, in.ascii)
			}
			after := false
			if sp < int32(m.endpos) {
				r, _ := decodeRune(m.text, int(sp))
				after = isWordSet(r, in.ascii)
			}
			isB := before != after
			if (in.op == opWordB) != isB {
				goto fail
			}
			pc++
		case opBackref, opBackrefIC:
			s, e := m.caps[2*in.idx], m.caps[2*in.idx+1]
			if s < 0 || e < 0 {
				goto fail
			}
			ref := m.text[s:e]
			n := e - s
			if sp+n > int32(m.endpos) {
				goto fail
			}
			if in.op == opBackref {
				if m.text[sp:sp+n] != ref {
					goto fail
				}
			} else {
				if !m.equalICRange(sp, ref) {
					goto fail
				}
			}
			sp += n
			pc++
		case opLook, opLookNeg:
			sub := m.re.info.subs[in.idx]
			// A fresh memo table: the sub-program's (pc, sp) space is
			// unrelated to the outer program's, so they must not share one.
			tbl := newMemoTable(len(sub.prog), int(sp), m.endpos, m.exact)
			sm := newMatcher(m.re, sub.prog, m.text, int(sp), m.endpos, tbl)
			copy(sm.caps, m.caps)
			r := sm.run(sp)
			ok := r >= 0
			if ok && in.op == opLook {
				m.adoptCaps(sm)
			}
			sm.release()
			if ok == (in.op == opLookNeg) {
				goto fail
			}
			pc++
		case opLookBeh, opLookBehNeg:
			sub := m.re.info.subs[in.idx]
			ok := false
			var sm *matcher
			if in.pc == 0 {
				// zero-width lookbehind: the body must match the empty string
				tbl := newMemoTable(len(sub.prog), int(sp), int(sp)+1, m.exact)
				sm = newMatcher(m.re, sub.prog, m.text, int(sp), int(sp), tbl)
				sm.target = int(sp)
				copy(sm.caps, m.caps)
				if sm.run(sp) == sp {
					ok = true
				}
			} else {
				startPos, valid := m.backBy(sp, int(in.pc))
				if valid {
					tbl := newMemoTable(len(sub.prog), int(startPos), int(sp), m.exact)
					sm = newMatcher(m.re, sub.prog, m.text, int(startPos), int(sp), tbl)
					sm.target = int(sp)
					copy(sm.caps, m.caps)
					if sm.run(startPos) == sp {
						ok = true
					}
				}
			}
			if ok {
				m.adoptCaps(sm)
			}
			if sm != nil {
				sm.release()
			}
			if ok == (in.op == opLookBehNeg) {
				goto fail
			}
			pc++
		case opAtomic:
			sub := m.re.info.subs[in.idx]
			// A fresh memo table: the sub-program's (pc, sp) space is
			// unrelated to the outer program's, so they must not share one.
			tbl := newMemoTable(len(sub.prog), int(sp), m.endpos, m.exact)
			sm := newMatcher(m.re, sub.prog, m.text, int(sp), m.endpos, tbl)
			copy(sm.caps, m.caps)
			r := sm.run(sp)
			if r < 0 {
				sm.release()
				goto fail
			}
			m.adoptCaps(sm)
			sm.release()
			sp = r
			pc++
		case opCond:
			if m.caps[2*in.idx] >= 0 && m.caps[2*in.idx+1] >= 0 {
				pc = in.pc
			} else {
				pc = in.pc2
			}
		case opEndAt:
			if sp != int32(m.target) {
				goto fail
			}
			pc++
		case opMatch:
			return sp
		}
		continue
	fail:
		if len(m.stack) == 0 {
			return -1
		}
		f := m.stack[len(m.stack)-1]
		m.stack = m.stack[:len(m.stack)-1]
		if f.kind == frameMemo {
			// the state that this frame was pushed for cannot match
			m.memo.failed(f.pc, f.sp, memoKey{pc: f.pc, sp: f.sp, rf: f.refKey})
			continue
		}
		// A deferred alternative: if the state has already failed elsewhere
		// there is no point exploring it again.
		key := memoKey{pc: f.pc, sp: f.sp, rf: f.refKey}
		if m.memo.isFailed(f.pc, f.sp, key) {
			continue
		}
		m.unwindTo(f.trailLen)
		// Record the failure of this state once its exploration unwinds.
		m.stack = append(m.stack, frame{kind: frameMemo, pc: f.pc, sp: f.sp,
			trailLen: len(m.trail), refKey: f.refKey})
		pc = f.pc
		sp = f.sp
	}
}

func (m *matcher) equalICRange(sp int32, ref string) bool {
	i := 0
	for i < len(ref) {
		r1, w1 := decodeRune(ref, i)
		r2, w2 := decodeRune(m.text, int(sp)+i)
		if !equalIC(r1, r2) {
			return false
		}
		i += w1
		if w1 != w2 {
			// differing rune widths mean the strings cannot match
			return false
		}
	}
	return true
}

// backBy moves back n characters from sp.
func (m *matcher) backBy(sp int32, n int) (int32, bool) {
	pos := int(sp)
	for i := 0; i < n; i++ {
		if pos == 0 {
			return 0, false
		}
		_, w := decodeLastRune(m.text, pos)
		pos -= w
	}
	return int32(pos), true
}

// matchAt runs the program anchored at pos. It returns a match or nil.
func (re *Regexp) matchAt(text string, pos, endpos int, memo *memoTable) *Match {
	m := newMatcher(re, re.info.insts, text, pos, endpos, memo)
	e := m.run(int32(pos))
	if e < 0 {
		m.release()
		return nil
	}
	spans := make([]int, re.info.nSlots)
	for i := range spans {
		spans[i] = int(m.caps[i])
	}
	spans[0] = pos
	spans[1] = int(e)
	m.release()
	return &Match{re: re, text: text, start: pos, end: int(e), spans: spans}
}
