package pyre

type opcode uint8

const (
	iChar opcode = iota
	iSplit
	iJmp
	iSave
	iSetGuard
	iCheckGuard
	iMatch
	iBackref
	iAssert
	iLook
)

type inst struct {
	op   opcode
	x, y int
	cls  *charClass
	look *lookInfo
}

type lookInfo struct {
	prog     []inst
	negate   bool
	behind   bool
	min, max int // width bounds, max < 0 when unbounded
}

// Regexp is a compiled pattern.
type Regexp struct {
	pattern string
	flags   Flags
	ngroup  int
	names   map[string]int

	prog   []inst
	nguard int

	anchored bool
	filter   *prefilter
}

// prefilter is a conservative set of runes that can start a match.
type prefilter struct {
	ascii    [128]bool
	nonASCII bool
	nbytes   int  // number of distinct ASCII bytes that can start a match
	onlyByte byte // valid when nbytes == 1 && !nonASCII
}

type compiler struct {
	prog   []inst
	nguard *int // shared across the pattern and its lookaround subprograms
}

func (re *Regexp) compile(root *node) {
	total := 0
	c := &compiler{nguard: &total}
	c.emit(inst{op: iSave, x: 0})
	c.node(root)
	c.emit(inst{op: iSave, x: 1})
	c.emit(inst{op: iMatch})
	re.prog = c.prog
	re.nguard = total
	re.anchored = startsWithBOS(root)
	re.filter = firstFilter(root)
}

func (c *compiler) emit(i inst) int {
	c.prog = append(c.prog, i)
	return len(c.prog) - 1
}

func (c *compiler) node(n *node) {
	switch n.op {
	case opEmpty:
	case opLiteral, opClass:
		c.emit(inst{op: iChar, cls: n.cls})
	case opConcat:
		for _, s := range n.subs {
			c.node(s)
		}
	case opAlternate:
		var jumps []int
		for i, s := range n.subs {
			if i == len(n.subs)-1 {
				c.node(s)
				break
			}
			sp := c.emit(inst{op: iSplit})
			c.prog[sp].x = len(c.prog)
			c.node(s)
			jumps = append(jumps, c.emit(inst{op: iJmp}))
			c.prog[sp].y = len(c.prog)
		}
		for _, j := range jumps {
			c.prog[j].x = len(c.prog)
		}
	case opGroup:
		if n.group < 0 {
			c.node(n.subs[0])
			break
		}
		c.emit(inst{op: iSave, x: 2 * n.group})
		c.node(n.subs[0])
		c.emit(inst{op: iSave, x: 2*n.group + 1})
	case opAssert:
		c.emit(inst{op: iAssert, x: n.assert})
	case opBackref:
		c.emit(inst{op: iBackref, x: n.group})
	case opLook:
		sub := &compiler{nguard: c.nguard}
		sub.node(n.subs[0])
		sub.emit(inst{op: iMatch})
		min, max := widths(n.subs[0])
		li := &lookInfo{prog: sub.prog, negate: n.negate, behind: n.behind, min: min, max: max}
		c.emit(inst{op: iLook, look: li})
	case opRepeat:
		c.repeat(n)
	}
}

func (c *compiler) repeat(n *node) {
	sub := n.subs[0]
	for i := 0; i < n.min; i++ {
		c.node(sub)
	}
	if n.max < 0 {
		minW, _ := widths(sub)
		start := c.emit(inst{op: iSplit})
		var guard int
		if minW == 0 {
			guard = *c.nguard
			*c.nguard++
			c.emit(inst{op: iSetGuard, x: guard})
		}
		c.node(sub)
		check := -1
		if minW == 0 {
			check = c.emit(inst{op: iCheckGuard, x: guard})
		}
		c.emit(inst{op: iJmp, x: start})
		out := len(c.prog)
		if check >= 0 {
			// An iteration that consumed nothing leaves the loop, keeping
			// whatever its groups captured, as Python's engine does.
			c.prog[check].y = out
		}
		if n.lazy {
			c.prog[start].x, c.prog[start].y = out, start+1
		} else {
			c.prog[start].x, c.prog[start].y = start+1, out
		}
		return
	}
	var splits []int
	for i := n.min; i < n.max; i++ {
		sp := c.emit(inst{op: iSplit})
		splits = append(splits, sp)
		c.prog[sp].x = len(c.prog)
		c.node(sub)
	}
	out := len(c.prog)
	for _, sp := range splits {
		if n.lazy {
			c.prog[sp].x, c.prog[sp].y = out, c.prog[sp].x
		} else {
			c.prog[sp].y = out
		}
	}
}

// widths returns the minimum and maximum number of runes the node can match.
// A negative maximum means unbounded.
func widths(n *node) (int, int) {
	switch n.op {
	case opLiteral, opClass:
		return 1, 1
	case opConcat:
		lo, hi := 0, 0
		for _, s := range n.subs {
			a, b := widths(s)
			lo += a
			if hi >= 0 && b >= 0 {
				hi += b
			} else {
				hi = -1
			}
		}
		return lo, hi
	case opAlternate:
		lo, hi := -1, 0
		for _, s := range n.subs {
			a, b := widths(s)
			if lo < 0 || a < lo {
				lo = a
			}
			if hi >= 0 && b >= 0 {
				if b > hi {
					hi = b
				}
			} else {
				hi = -1
			}
		}
		if lo < 0 {
			lo = 0
		}
		return lo, hi
	case opGroup:
		return widths(n.subs[0])
	case opRepeat:
		a, b := widths(n.subs[0])
		lo := a * n.min
		if n.max < 0 || b < 0 {
			if n.max == 0 {
				return 0, 0
			}
			return lo, -1
		}
		return lo, b * n.max
	case opBackref:
		return 0, -1
	}
	return 0, 0
}

func startsWithBOS(n *node) bool {
	switch n.op {
	case opAssert:
		return n.assert == assertBOS
	case opConcat:
		if len(n.subs) == 0 {
			return false
		}
		return startsWithBOS(n.subs[0])
	case opAlternate:
		for _, s := range n.subs {
			if !startsWithBOS(s) {
				return false
			}
		}
		return len(n.subs) > 0
	case opGroup:
		return startsWithBOS(n.subs[0])
	case opRepeat:
		return n.min >= 1 && startsWithBOS(n.subs[0])
	}
	return false
}

// firstFilter computes the set of runes a match can start with, or nil when
// that cannot be determined.
func firstFilter(n *node) *prefilter {
	switch n.op {
	case opLiteral, opClass:
		f := &prefilter{nonASCII: n.cls.nonASCII}
		for i := 0; i < 128; i++ {
			f.ascii[i] = n.cls.ascii[i]
		}
		return f.finish()
	case opConcat:
		for _, s := range n.subs {
			lo, _ := widths(s)
			if lo == 0 && isZeroWidth(s) {
				continue // assertions do not consume input
			}
			return firstFilter(s)
		}
		return nil
	case opAlternate:
		var out *prefilter
		for _, s := range n.subs {
			f := firstFilter(s)
			if f == nil {
				return nil
			}
			if out == nil {
				out = f
				continue
			}
			out.nonASCII = out.nonASCII || f.nonASCII
			for i := 0; i < 128; i++ {
				out.ascii[i] = out.ascii[i] || f.ascii[i]
			}
		}
		if out == nil {
			return nil
		}
		return out.finish()
	case opGroup:
		return firstFilter(n.subs[0])
	case opRepeat:
		if n.min >= 1 {
			return firstFilter(n.subs[0])
		}
	}
	return nil
}

func isZeroWidth(n *node) bool {
	switch n.op {
	case opAssert, opLook, opEmpty:
		return true
	}
	return false
}

func (f *prefilter) finish() *prefilter {
	for i := 0; i < 128; i++ {
		if f.ascii[i] {
			f.nbytes++
			f.onlyByte = byte(i)
		}
	}
	if f.nbytes == 0 && !f.nonASCII {
		// matches nothing; keep the filter so the scan terminates quickly
		f.nbytes = 0
	}
	return f
}

// NumGroups returns the number of capturing groups in the pattern.
func (re *Regexp) NumGroups() int { return re.ngroup }

// String returns the source pattern.
func (re *Regexp) String() string { return re.pattern }

// GroupIndex returns the number of the named group, or -1.
func (re *Regexp) GroupIndex(name string) int {
	if i, ok := re.names[name]; ok {
		return i
	}
	return -1
}
