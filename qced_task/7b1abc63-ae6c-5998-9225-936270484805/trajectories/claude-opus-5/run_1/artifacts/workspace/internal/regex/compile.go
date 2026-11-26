package regex

// Instruction kinds of a compiled expression.
const (
	opByte = iota
	opSplit
	opJump
	opLook
	opMatch
)

// Look-around assertions.
const (
	lookStart = iota
	lookEnd
	lookWord
	lookNotWord
	lookWordStart
	lookWordEnd
)

// inst is one instruction of a compiled expression.
type inst struct {
	op   uint8
	look uint8
	set  byteSet

	// next is the following instruction, and alt the second branch of a
	// split.
	next, alt int
}

// program is an expression under construction.
type program struct {
	insts []inst
}

func (prog *program) emit(in inst) int {
	prog.insts = append(prog.insts, in)
	return len(prog.insts) - 1
}

// compile lays the expression out as a program whose first instruction is the
// entry point and which ends in a match.
func compile(n node) []inst {
	prog := &program{}
	prog.node(n)
	prog.emit(inst{op: opMatch})

	return prog.insts
}

// node appends the instructions for one expression. Every instruction it
// emits falls through to whatever is emitted next.
func (prog *program) node(n node) {
	switch current := n.(type) {
	case *literalNode:
		for _, b := range current.bytes {
			at := prog.emit(inst{op: opByte, set: singleByte(b)})
			prog.insts[at].next = at + 1
		}
	case *classNode:
		at := prog.emit(inst{op: opByte, set: current.set})
		prog.insts[at].next = at + 1
	case *lookNode:
		at := prog.emit(inst{op: opLook, look: current.look})
		prog.insts[at].next = at + 1
	case *captureNode:
		prog.node(current.sub)
	case *concatNode:
		for _, sub := range current.subs {
			prog.node(sub)
		}
	case *alternateNode:
		// Each branch jumps to a shared continuation once it is done.
		var jumps []int
		for i, sub := range current.subs {
			if i == len(current.subs)-1 {
				prog.node(sub)
				break
			}

			split := prog.emit(inst{op: opSplit})
			prog.insts[split].next = split + 1
			prog.node(sub)
			jumps = append(jumps, prog.emit(inst{op: opJump}))
			prog.insts[split].alt = len(prog.insts)
		}

		for _, jump := range jumps {
			prog.insts[jump].next = len(prog.insts)
		}
	case *repeatNode:
		prog.repeat(current)
	}
}

func (prog *program) repeat(n *repeatNode) {
	switch {
	case n.min == 0 && n.max == 1:
		split := prog.emit(inst{op: opSplit})
		prog.insts[split].next = split + 1
		prog.node(n.sub)
		prog.insts[split].alt = len(prog.insts)
	case n.min == 0:
		split := prog.emit(inst{op: opSplit})
		prog.insts[split].next = split + 1
		prog.node(n.sub)
		jump := prog.emit(inst{op: opJump})
		prog.insts[jump].next = split
		prog.insts[split].alt = len(prog.insts)
	default:
		start := len(prog.insts)
		prog.node(n.sub)
		split := prog.emit(inst{op: opSplit})
		prog.insts[split].next = start
		prog.insts[split].alt = len(prog.insts)
	}
}

// Sizes, in bytes, of the parts of a compiled expression in the engine whose
// size limit is being reproduced.
const (
	stateSize      = 32
	transitionSize = 8
	alternateSize  = 4

	// captureSize covers the states which wrap the whole expression: the two
	// capture markers for the implicit group around it and its match state.
	captureSize = 3 * stateSize
)

// nfaSize estimates how much memory the expression would occupy once
// compiled, which is what the size limit is measured against.
//
// The estimate follows the structure of the original engine: every state
// costs stateSize, a set of bytes spanning more than one range costs a
// transition per range plus a state to leave it by, and an alternation costs
// one slot per branch. A pattern which is not anchored to the start of the
// haystack also carries a prefix which lets a match begin anywhere.
func nfaSize(n node) int {
	size := captureSize + nodeSize(n)

	if anchoredAtStart(n) {
		return size + stateSize
	}

	// The unanchored prefix is a lazy repetition of any byte.
	return size + nodeSize(&repeatNode{sub: newClassNode(anyByte()), min: 0, max: -1})
}

func nodeSize(n node) int {
	switch current := n.(type) {
	case *literalNode:
		return stateSize * len(current.bytes)
	case *classNode:
		// A set holding a single byte is indistinguishable from a literal.
		if _, single := current.set.singleRange(); single {
			return stateSize
		}
		return 2*stateSize + transitionSize*current.ranges
	case *lookNode:
		return stateSize
	case *captureNode:
		return 2*stateSize + nodeSize(current.sub)
	case *concatNode:
		size := 0
		for _, sub := range current.subs {
			size += nodeSize(sub)
		}
		return size
	case *alternateNode:
		size := 2*stateSize + alternateSize*len(current.subs)
		for _, sub := range current.subs {
			size += nodeSize(sub)
		}
		return size
	case *repeatNode:
		if current.max == 1 {
			// An optional expression is a branch into it or past it.
			return 2*stateSize + 2*alternateSize + nodeSize(current.sub)
		}
		// A repetition is a single branch which either repeats or moves on.
		return stateSize + 2*alternateSize + nodeSize(current.sub)
	default:
		return 0
	}
}

// anchoredAtStart reports whether every match of the expression has to begin
// at the start of the haystack.
func anchoredAtStart(n node) bool {
	switch current := n.(type) {
	case *lookNode:
		return current.look == lookStart
	case *concatNode:
		for _, sub := range current.subs {
			if anchoredAtStart(sub) {
				return true
			}
			if !matchesEmpty(sub) {
				return false
			}
		}
		return false
	case *alternateNode:
		for _, sub := range current.subs {
			if !anchoredAtStart(sub) {
				return false
			}
		}
		return len(current.subs) > 0
	case *captureNode:
		return anchoredAtStart(current.sub)
	case *repeatNode:
		return current.min > 0 && anchoredAtStart(current.sub)
	default:
		return false
	}
}

// matchesEmpty reports whether the expression can match without consuming any
// of the haystack.
func matchesEmpty(n node) bool {
	switch current := n.(type) {
	case *literalNode:
		return len(current.bytes) == 0
	case *classNode:
		return false
	case *lookNode:
		return true
	case *concatNode:
		for _, sub := range current.subs {
			if !matchesEmpty(sub) {
				return false
			}
		}
		return true
	case *alternateNode:
		for _, sub := range current.subs {
			if matchesEmpty(sub) {
				return true
			}
		}
		return false
	case *captureNode:
		return matchesEmpty(current.sub)
	case *repeatNode:
		return current.min == 0 || matchesEmpty(current.sub)
	default:
		return true
	}
}
