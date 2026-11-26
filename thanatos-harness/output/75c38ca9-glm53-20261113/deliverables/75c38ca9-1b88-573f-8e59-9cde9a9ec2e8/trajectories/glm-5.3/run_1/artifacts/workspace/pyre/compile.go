package pyre

import "fmt"

type opcode uint8

const (
	opChar opcode = iota
	opCharIC
	opClass
	opAny
	opAnyNL
	opSplit
	opJmp
	opJmpLoop
	opSave
	opBeginText
	opEndText
	opEndStr
	opBeginLine
	opEndLine
	opWordB
	opNotWordB
	opBackref
	opBackrefIC
	opLook
	opLookNeg
	opLookBeh
	opLookBehNeg
	opCond
	opAtomic
	opEndAt
	opMatch
)

type instFlag uint8

const (
	fLazy instFlag = 1 << iota // split prefers the exit branch
	fLoop                      // split is the head of a loop (tracks entry pos)
)

type inst struct {
	op    opcode
	flags instFlag
	memo  bool // target of a backward jump: state failures are memoized here
	r     rune
	cls   *charClass
	ic    bool
	ascii bool
	pc    int32 // jump target / loop head / preferred target
	pc2   int32 // alternative target / loop exit
	idx   int32 // group index, loop id, sub index, slot index
}

// lookSub is a sub-program used by lookarounds and atomic groups.
type lookSub struct {
	prog  []inst
	width int // lookbehind width in characters
}

type progInfo struct {
	insts      []inst
	nGroups    int
	names      map[string]int
	subs       []*lookSub
	hasBackref bool
	refGroups  []int
	nSlots     int // 2*(nGroups+1)
	nLoops     int
}

type compiler struct {
	info *progInfo
}

const maxRepeatExpand = 1 << 16

func newCompiler() *compiler { return &compiler{info: &progInfo{}} }

func (c *compiler) emit(i inst) int {
	c.info.insts = append(c.info.insts, i)
	return len(c.info.insts) - 1
}

func (c *compiler) here() int { return len(c.info.insts) }

func (c *compiler) compile(n *node) error {
	switch n.kind {
	case nEmpty:
		return nil
	case nLiteral:
		if n.ic {
			c.emit(inst{op: opCharIC, r: n.r})
		} else {
			c.emit(inst{op: opChar, r: n.r})
		}
		return nil
	case nClass:
		c.emit(inst{op: opClass, cls: n.cls, ic: n.ic, ascii: n.ascii})
		return nil
	case nAny:
		if n.nl {
			c.emit(inst{op: opAnyNL})
		} else {
			c.emit(inst{op: opAny})
		}
		return nil
	case nBeginText:
		c.emit(inst{op: opBeginText})
		return nil
	case nEndText:
		c.emit(inst{op: opEndText})
		return nil
	case nEndStr:
		c.emit(inst{op: opEndStr})
		return nil
	case nBeginLine:
		c.emit(inst{op: opBeginLine})
		return nil
	case nEndLine:
		c.emit(inst{op: opEndLine})
		return nil
	case nWordB:
		c.emit(inst{op: opWordB, ascii: n.ascii})
		return nil
	case nNotWordB:
		c.emit(inst{op: opNotWordB, ascii: n.ascii})
		return nil
	case nCat:
		for _, s := range n.subs {
			if err := c.compile(s); err != nil {
				return err
			}
		}
		return nil
	case nAlt:
		return c.compileAlt(n)
	case nGroup:
		slot := int32(2 * n.idx)
		c.emit(inst{op: opSave, idx: slot})
		if err := c.compile(n.subs[0]); err != nil {
			return err
		}
		c.emit(inst{op: opSave, idx: slot + 1})
		return nil
	case nBackref:
		c.info.hasBackref = true
		addRefGroup(c.info, n.idx)
		if n.ic {
			c.emit(inst{op: opBackrefIC, idx: int32(n.idx)})
		} else {
			c.emit(inst{op: opBackref, idx: int32(n.idx)})
		}
		return nil
	case nLook:
		return c.compileLook(n)
	case nAtomic:
		return c.compileAtomic(n.subs[0])
	case nCond:
		return c.compileCond(n)
	case nRepeat:
		return c.compileRepeat(n)
	}
	return fmt.Errorf("pyre: cannot compile node kind %d", n.kind)
}

func addRefGroup(info *progInfo, idx int) {
	for _, g := range info.refGroups {
		if g == idx {
			return
		}
	}
	info.refGroups = append(info.refGroups, idx)
}

func (c *compiler) compileAlt(n *node) error {
	if len(n.subs) == 1 {
		return c.compile(n.subs[0])
	}
	var jumps []int
	for i := 0; i < len(n.subs)-1; i++ {
		sp := c.emit(inst{op: opSplit, pc: 0, pc2: 0})
		c.info.insts[sp].pc = int32(sp + 1) // preferred: this alternative
		if err := c.compile(n.subs[i]); err != nil {
			return err
		}
		jumps = append(jumps, c.emit(inst{op: opJmp, pc: 0}))
		// the deferred branch starts here
		c.info.insts[sp].pc2 = int32(c.here())
	}
	// last alternative falls through
	if err := c.compile(n.subs[len(n.subs)-1]); err != nil {
		return err
	}
	end := int32(c.here())
	for _, j := range jumps {
		c.info.insts[j].pc = end
	}
	return nil
}

func (c *compiler) compileLook(n *node) error {
	idx := int32(len(c.info.subs))
	c.info.subs = append(c.info.subs, &lookSub{width: n.fixed})
	if err := c.compileSub(idx, n.subs[0], n.fixed > 0 && !n.ahead); err != nil {
		return err
	}
	var op opcode
	switch {
	case n.ahead && !n.neg:
		op = opLook
	case n.ahead && n.neg:
		op = opLookNeg
	case !n.ahead && !n.neg:
		op = opLookBeh
	default:
		op = opLookBehNeg
	}
	c.emit(inst{op: op, idx: idx, pc: int32(n.fixed)})
	return nil
}

func (c *compiler) compileAtomic(n *node) error {
	idx := int32(len(c.info.subs))
	c.info.subs = append(c.info.subs, &lookSub{})
	if err := c.compileSub(idx, n, false); err != nil {
		return err
	}
	c.emit(inst{op: opAtomic, idx: idx})
	return nil
}

// compileSub compiles n into sub-program idx. If endAt is set, the
// sub-program must end exactly where the lookbehind started (i.e. it must
// consume exactly the fixed width).
func (c *compiler) compileSub(idx int32, n *node, endAt bool) error {
	saved := c.info.insts
	c.info.insts = nil
	if err := c.compile(n); err != nil {
		c.info.insts = saved
		return err
	}
	prog := c.info.insts
	c.info.insts = saved
	if endAt {
		prog = append(prog, inst{op: opEndAt})
	}
	prog = append(prog, inst{op: opMatch})
	c.info.subs[idx].prog = prog
	return nil
}

func (c *compiler) compileCond(n *node) error {
	sp := c.emit(inst{op: opCond, idx: int32(n.groupIdx), pc: 0, pc2: 0})
	if err := c.compile(n.yes); err != nil {
		return err
	}
	jumpToEnd := c.emit(inst{op: opJmp, pc: 0})
	c.info.insts[sp].pc = int32(sp + 1)
	c.info.insts[sp].pc2 = int32(c.here())
	if n.no != nil {
		if err := c.compile(n.no); err != nil {
			return err
		}
	}
	end := int32(c.here())
	c.info.insts[jumpToEnd].pc = end
	return nil
}

// compileRepeat compiles X{min,max}.
func (c *compiler) compileRepeat(n *node) error {
	body := n.subs[0]
	if n.poss {
		inner := *n
		inner.poss = false
		return c.compileAtomic(&inner)
	}
	if n.max != -1 && n.max > maxRepeatExpand {
		return fmt.Errorf("pyre: pattern too large to expand")
	}
	if n.min > maxRepeatExpand {
		return fmt.Errorf("pyre: pattern too large to expand")
	}
	for i := 0; i < n.min; i++ {
		if err := c.compile(body); err != nil {
			return err
		}
	}
	if n.max == -1 {
		return c.compileStar(body, n.lazy)
	}
	rest := n.max - n.min
	if rest <= 0 {
		return nil
	}
	return c.compileNestedOptional(body, rest, n.lazy)
}

func (c *compiler) compileNestedOptional(body *node, count int, lazy bool) error {
	if count <= 0 {
		return nil
	}
	sp := c.emit(inst{op: opSplit, pc: 0, pc2: 0})
	if lazy {
		c.info.insts[sp].flags |= fLazy
	}
	if err := c.compile(body); err != nil {
		return err
	}
	if err := c.compileNestedOptional(body, count-1, lazy); err != nil {
		return err
	}
	c.info.insts[sp].pc = int32(sp + 1)
	c.info.insts[sp].pc2 = int32(c.here())
	return nil
}

// compileStar compiles X* (unbounded repeat).
func (c *compiler) compileStar(body *node, lazy bool) error {
	loopID := int32(c.info.nLoops)
	c.info.nLoops++
	head := c.emit(inst{op: opSplit, pc: 0, pc2: 0, idx: loopID})
	if lazy {
		c.info.insts[head].flags |= fLazy
	}
	c.info.insts[head].flags |= fLoop
	// The loop head is the target of a backward jump, so its states are
	// memoized to bound backtracking.
	c.info.insts[head].memo = true
	bodyStart := int32(c.here())
	if err := c.compile(body); err != nil {
		return err
	}
	back := c.emit(inst{op: opJmpLoop, pc: int32(head), idx: loopID})
	exit := int32(c.here())
	c.info.insts[head].pc = bodyStart
	c.info.insts[head].pc2 = exit
	c.info.insts[back].pc2 = exit
	return nil
}

// compileProgram compiles the whole pattern into a program.
func compileProgram(root *node, nGroups int, names map[string]int) (*progInfo, error) {
	c := newCompiler()
	c.info.nGroups = nGroups
	c.info.names = names
	c.info.nSlots = 2 * (nGroups + 1)
	if err := c.compile(root); err != nil {
		return nil, err
	}
	c.emit(inst{op: opMatch})
	return c.info, nil
}
