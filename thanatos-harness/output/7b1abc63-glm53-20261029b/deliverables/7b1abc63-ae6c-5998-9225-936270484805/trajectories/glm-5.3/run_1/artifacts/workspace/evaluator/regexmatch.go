package evaluator

// This file compiles a parsed regular expression into a small program and matches it
// against bytes with a Pike virtual machine, which finds a match in time linear in the
// length of the input for the patterns produced by the glob compiler.

// The instruction opcodes of the compiled program.
const (
	// opByte consumes one byte in the set.
	opByte = iota
	// opSplit tries two alternatives.
	opSplit
	// opJump continues at another instruction.
	opJump
	// opAssertStart succeeds only at the start of the input.
	opAssertStart
	// opAssertEnd succeeds only at the end of the input.
	opAssertEnd
	// opAssertWord succeeds only at the boundary of a word.
	opAssertWord
	// opAssertNotWord succeeds only away from the boundary of a word.
	opAssertNotWord
	// opAssertWordStart succeeds only at the start of a word.
	opAssertWordStart
	// opAssertWordEnd succeeds only at the end of a word.
	opAssertWordEnd
	// opMatch reports a successful match.
	opMatch
)

// reInst is a single instruction of a compiled program.
type reInst struct {
	op       int
	set      byteSet
	argument int
	// alternate is the second target of a split.
	alternate int
}

// reProg is a compiled regular expression program.
type reProg struct {
	insts []reInst
}

// compileRegex compiles a match tree into a program.
func compileRegex(node reNode) *reProg {
	prog := &reProg{}
	prog.emit(node)
	prog.insts = append(prog.insts, reInst{op: opMatch})
	return prog
}

// emit appends the instructions matching the node.
func (p *reProg) emit(node reNode) {
	switch node := node.(type) {
	case reConcat:
		for _, sub := range node.nodes {
			p.emit(sub)
		}
	case reAlt:
		// Each alternative is guarded by a split, jumping to the next one.
		var jumps []int
		for i, branch := range node.branches {
			if i < len(node.branches)-1 {
				split := len(p.insts)
				p.insts = append(p.insts, reInst{op: opSplit})
				p.insts[split].argument = split + 1
				p.emit(branch)
				jumps = append(jumps, len(p.insts))
				p.insts = append(p.insts, reInst{op: opJump})
				p.insts[split].alternate = len(p.insts)
			} else {
				p.emit(branch)
			}
		}
		for _, jump := range jumps {
			p.insts[jump].argument = len(p.insts)
		}
	case reRepeat:
		switch {
		case node.max < 0 && node.min == 0:
			// Zero or more repetitions.
			split := len(p.insts)
			p.insts = append(p.insts, reInst{op: opSplit})
			p.insts[split].argument = split + 1
			p.emit(node.sub)
			p.insts = append(p.insts, reInst{op: opJump, argument: split})
			p.insts[split].alternate = len(p.insts)
		case node.max < 0 && node.min == 1:
			// One or more repetitions.
			start := len(p.insts)
			p.emit(node.sub)
			split := len(p.insts)
			p.insts = append(p.insts, reInst{op: opSplit})
			p.insts[split].argument = start
			p.insts[split].alternate = split + 1
		default:
			// Bounded repetitions expand to copies of the sub-program.
			for i := 0; i < node.min; i++ {
				p.emit(node.sub)
			}
			if node.max > node.min {
				var splits []int
				for i := node.min; i < node.max; i++ {
					split := len(p.insts)
					p.insts = append(p.insts, reInst{op: opSplit})
					p.insts[split].argument = split + 1
					splits = append(splits, split)
					p.emit(node.sub)
				}
				for _, split := range splits {
					p.insts[split].alternate = len(p.insts)
				}
			}
		}
	case reClass:
		p.insts = append(p.insts, reInst{op: opByte, set: *node.set, argument: len(p.insts) + 1})
	case reLiteral:
		for _, b := range node.bytes {
			var set byteSet
			set.addByte(b)
			p.insts = append(p.insts, reInst{op: opByte, set: set, argument: len(p.insts) + 1})
		}
	case reDot:
		var set byteSet
		set.addByte('\n')
		set.negate()
		p.insts = append(p.insts, reInst{op: opByte, set: set, argument: len(p.insts) + 1})
	case reAssert:
		switch node.kind {
		case reAssertStart:
			p.insts = append(p.insts, reInst{op: opAssertStart})
		case reAssertEnd:
			p.insts = append(p.insts, reInst{op: opAssertEnd})
		case reAssertWord:
			p.insts = append(p.insts, reInst{op: opAssertWord})
		case reAssertNotWord:
			p.insts = append(p.insts, reInst{op: opAssertNotWord})
		case reAssertWordStart:
			p.insts = append(p.insts, reInst{op: opAssertWordStart})
		default:
			p.insts = append(p.insts, reInst{op: opAssertWordEnd})
		}
	}
}

// matches reports whether the program matches anywhere in the input.
func (p *reProg) matches(input []byte) bool {
	// The lists of threads, dense in their first "count" entries so that the epsilon
	// closure visits each instruction at most once per position.
	size := len(p.insts) + 1
	current := newThreadList(size)
	next := newThreadList(size)

	for pos := 0; pos <= len(input); pos++ {
		// An unanchored search may start a match at any position.
		p.addThread(current, 0, pos, input)

		for i := 0; i < current.count; i++ {
			inst := &p.insts[current.dense[i]]
			switch inst.op {
			case opMatch:
				return true
			case opByte:
				if pos < len(input) && inst.set.contains(input[pos]) {
					p.addThread(next, inst.argument, pos+1, input)
				}
			}
		}

		current, next = next, current
		next.clear()
	}
	return false
}

// addThread adds the instruction and everything reachable from it without consuming a
// byte to the list, at the given input position.
func (p *reProg) addThread(list *threadList, pc, pos int, input []byte) {
	if list.marked[pc] {
		return
	}
	list.marked[pc] = true

	inst := &p.insts[pc]
	switch inst.op {
	case opJump:
		p.addThread(list, inst.argument, pos, input)
	case opSplit:
		p.addThread(list, inst.argument, pos, input)
		p.addThread(list, inst.alternate, pos, input)
	case opAssertStart:
		if pos == 0 {
			p.addThread(list, pc+1, pos, input)
		}
	case opAssertEnd:
		if pos == len(input) {
			p.addThread(list, pc+1, pos, input)
		}
	case opAssertWord:
		if atWordBoundary(input, pos) {
			p.addThread(list, pc+1, pos, input)
		}
	case opAssertNotWord:
		if !atWordBoundary(input, pos) {
			p.addThread(list, pc+1, pos, input)
		}
	case opAssertWordStart:
		if atWordBoundary(input, pos) && (pos == 0 || !isWordByte(input[pos-1])) {
			p.addThread(list, pc+1, pos, input)
		}
	case opAssertWordEnd:
		if atWordBoundary(input, pos) && (pos == len(input) || !isWordByte(input[pos])) {
			p.addThread(list, pc+1, pos, input)
		}
	default:
		list.dense[list.count] = pc
		list.count++
	}
}

// atWordBoundary reports whether the position is at the boundary of a word, which is
// between a word byte and a byte which is not a word byte.
func atWordBoundary(input []byte, pos int) bool {
	before := pos > 0 && isWordByte(input[pos-1])
	after := pos < len(input) && isWordByte(input[pos])
	return before != after
}

// isWordByte reports whether the byte is part of a word.
func isWordByte(b byte) bool {
	switch {
	case b >= '0' && b <= '9':
		return true
	case b >= 'A' && b <= 'Z':
		return true
	case b >= 'a' && b <= 'z':
		return true
	case b == '_':
		return true
	}
	return false
}

// threadList is a list of pending threads which deduplicates instructions as they are
// added.
type threadList struct {
	dense  []int
	count  int
	marked []bool
}

// newThreadList creates a thread list for a program of the given size.
func newThreadList(size int) *threadList {
	return &threadList{
		dense:  make([]int, size),
		marked: make([]bool, size),
	}
}

// clear empties the list for the next input position.
func (l *threadList) clear() {
	for i := range l.marked {
		l.marked[i] = false
	}
	l.count = 0
}
