package evaluator

// This file implements the character class parser, following the original regular expression
// engine's class grammar: negation, leading "-" and "]" literals, ranges, nested classes,
// POSIX classes, Perl classes, escape sequences, and the "&&", "--" and "~~" set
// operations.

// The class set operations.
const (
	classOpIntersection = iota
	classOpDifference
	classOpSymmetricDifference
)

// classSet is a set of class items, being either a union or the result of a set operation.
type classSet interface{}

// classUnion is a union of class items.
type classUnion struct {
	items []classItem
}

// classBinaryOp is a set operation applied to two sets.
type classBinaryOp struct {
	kind int
	lhs  classSet
	rhs  classSet
}

// classEmpty is an empty class set.
type classEmpty struct{}

// classItem is a single item of a character class.
type classItem interface{}

// classLiteral is a single literal character or byte in a class.
type classLiteral struct {
	span reSpan
	// char is the literal character.
	char rune
	// byteValue is the literal byte, when isByte is set.
	byteValue byte
	// isByte records that the literal is a raw byte, as produced by a two digit
	// hexadecimal escape outside of the ASCII range.
	isByte bool
}

// classPerl is a Perl class such as "\d" inside a class.
type classPerl struct {
	span    reSpan
	kind    int
	negated bool
}

// classASCII is a POSIX class such as "[:alpha:]" inside a class.
type classASCII struct {
	span    reSpan
	kind    asciiClassKind
	negated bool
}

// classUnicode is a Unicode class such as "\p{L}" inside a class.
type classUnicode struct {
	span reSpan
}

// classRange is a range between two literals, such as "a-z".
type classRange struct {
	span  reSpan
	start classLiteral
	end   classLiteral
}

// classBracketed is a nested character class, such as "[a-z]".
type classBracketed struct {
	span    reSpan
	negated bool
	set     classSet
}

// classState is a state on the class parser's stack: an open class, or a pending set
// operation.
type classState interface {
	// classState marks the states of the class parser's stack.
	classState()
}

// classStackOpen is an open class on the parser's stack.
type classStackOpen struct {
	union classUnion
	set   classBracketed
}

// classState marks an open class.
func (classStackOpen) classState() {}

// classStackOp is a pending set operation on the parser's stack.
type classStackOp struct {
	kind int
	lhs  classSet
}

// classState marks a pending set operation.
func (classStackOp) classState() {}

// parseClass parses a character class, positioned at the opening "[".
func (p *reParser) parseClass() (reNode, *reError) {
	class, err := p.parseSetClass()
	if err != nil {
		return nil, err
	}

	// The class is translated once the whole pattern is parsed, so its set is filled in
	// then.
	node := reClass{set: new(byteSet)}
	p.classes = append(p.classes, parsedClass{class: class, set: node.set})

	return node, nil
}

// parseSetClass parses the structure of a character class, positioned at the opening "[".
func (p *reParser) parseSetClass() (classBracketed, *reError) {
	union := classUnion{}

	for {
		if p.eof() {
			return classBracketed{}, p.unclosedClassError()
		}
		switch char := p.char(); {
		case char == '[':
			// When already inside a class, this may be the start of a POSIX class.
			if len(p.classStack) > 0 {
				if item, ok := p.maybeParseASCIIClass(); ok {
					union.items = append(union.items, item)
					continue
				}
			}
			nested, err := p.pushClassOpen(union)
			if err != nil {
				return classBracketed{}, err
			}
			union = nested

		case char == ']':
			nested, completed, closed, err := p.popClass(union)
			if err != nil {
				return classBracketed{}, err
			}
			if closed {
				return completed, nil
			}
			union = nested

		case char == '&' && p.peekIs('&'):
			p.bumpIf("&&")
			union = p.pushClassOp(classOpIntersection, union)

		case char == '-' && p.peekIs('-'):
			p.bumpIf("--")
			union = p.pushClassOp(classOpDifference, union)

		case char == '~' && p.peekIs('~'):
			p.bumpIf("~~")
			union = p.pushClassOp(classOpSymmetricDifference, union)

		default:
			item, err := p.parseSetClassRange()
			if err != nil {
				return classBracketed{}, err
			}
			union.items = append(union.items, item)
		}
	}
}

// peekIs reports whether the next Unicode scalar value is the given character.
func (p *reParser) peekIs(char rune) bool {
	next, ok := p.peek()
	return ok && next == char
}

// pushClassOpen opens a nested character class, keeping the parent's union on the stack
// and returning the new working union.
func (p *reParser) pushClassOpen(parent classUnion) (classUnion, *reError) {
	start := p.pos
	if !p.bump() {
		return classUnion{}, p.errorAt(reSpan{start: start, end: p.pos}, reClassUnclosed)
	}

	negated := false
	if p.char() == '^' {
		negated = true
		if !p.bump() {
			return classUnion{}, p.errorAt(reSpan{start: start, end: p.pos}, reClassUnclosed)
		}
	}

	// Any number of leading "-" characters are literal.
	var union classUnion
	for p.char() == '-' {
		union.items = append(union.items, classLiteral{span: p.spanChar(), char: '-'})
		if !p.bump() {
			return classUnion{}, p.errorAt(reSpan{start: start, end: start}, reClassUnclosed)
		}
	}

	// A "]" as the first item is a literal, so an empty class cannot be written.
	if len(union.items) == 0 && p.char() == ']' {
		union.items = append(union.items, classLiteral{span: p.spanChar(), char: ']'})
		if !p.bump() {
			return classUnion{}, p.errorAt(reSpan{start: start, end: p.pos}, reClassUnclosed)
		}
	}

	set := classBracketed{span: reSpan{start: start, end: p.pos}, negated: negated}
	p.classStack = append(p.classStack, classStackOpen{union: parent, set: set})
	return union, nil
}

// popClass pops the most recently opened class off the stack, positioned at the closing
// "]". It returns the working union of the class which contains it, the completed class
// when the top level class has been closed, and whether that happened.
func (p *reParser) popClass(union classUnion) (classUnion, classBracketed, bool, *reError) {
	set := p.popClassOp(unionIntoSet(union))

	top := p.classStack[len(p.classStack)-1]
	p.classStack = p.classStack[:len(p.classStack)-1]

	// The state must be an open class, as pending set operations are popped beforehand.
	open, ok := top.(classStackOpen)
	if !ok {
		return classUnion{}, classBracketed{}, false, p.errorAt(p.span(), reInternal)
	}
	p.bump()
	completed := open.set
	completed.span.end = p.pos
	completed.set = set

	if len(p.classStack) == 0 {
		return classUnion{}, completed, true, nil
	}

	// The completed class becomes an item of the class which contains it, whose union
	// becomes the working union again.
	open.union.items = append(open.union.items, completed)
	return open.union, classBracketed{}, false, nil
}

// popClassOp pops a pending set operation off the stack, if the top of the stack holds
// one, and applies it to the given set.
func (p *reParser) popClassOp(set classSet) classSet {
	if len(p.classStack) == 0 {
		return set
	}
	if op, ok := p.classStack[len(p.classStack)-1].(classStackOp); ok {
		p.classStack = p.classStack[:len(p.classStack)-1]
		return classBinaryOp{kind: op.kind, lhs: op.lhs, rhs: set}
	}
	return set
}

// pushClassOp pushes a set operation onto the stack, keeping the given union as its left
// hand side, and returns a fresh union for the right hand side.
func (p *reParser) pushClassOp(kind int, union classUnion) classUnion {
	lhs := p.popClassOp(unionIntoSet(union))
	p.classStack = append(p.classStack, classStackOp{kind: kind, lhs: lhs})
	return classUnion{}
}

// unionIntoSet converts a union into a set, unwrapping single item unions.
func unionIntoSet(union classUnion) classSet {
	switch len(union.items) {
	case 0:
		return classEmpty{}
	case 1:
		return union.items[0]
	default:
		return union
	}
}

// unclosedClassError returns an error pointing at the most recently opened class.
func (p *reParser) unclosedClassError() *reError {
	for i := len(p.classStack) - 1; i >= 0; i-- {
		if open, ok := p.classStack[i].(classStackOpen); ok {
			return p.errorAt(open.set.span, reClassUnclosed)
		}
	}
	return p.errorAt(p.span(), reClassUnclosed)
}

// parseSetClassRange parses a single item of a character class, which may be a range.
func (p *reParser) parseSetClassRange() (classItem, *reError) {
	first, err := p.parseSetClassItem()
	if err != nil {
		return nil, err
	}

	if p.eof() {
		return nil, p.unclosedClassError()
	}
	// A "-" is literal when it is the last item of a class, or when it starts a set
	// operation.
	next, hasNext := p.peek()
	if p.char() != '-' || (hasNext && (next == ']' || next == '-')) {
		return p.intoClassSetItem(first)
	}

	// A range, so bump past the "-" and parse the second boundary.
	if !p.bump() {
		return nil, p.unclosedClassError()
	}
	second, err := p.parseSetClassItem()
	if err != nil {
		return nil, err
	}

	span := reSpan{start: primSpan(first).start, end: primSpan(second).end}
	start, err := p.intoClassLiteral(first)
	if err != nil {
		return nil, err
	}
	end, err := p.intoClassLiteral(second)
	if err != nil {
		return nil, err
	}
	if start.char > end.char {
		return nil, p.errorAt(span, reClassRangeInvalid)
	}
	return classRange{span: span, start: start, end: end}, nil
}

// parseSetClassItem parses a single primitive item of a character class.
func (p *reParser) parseSetClassItem() (rePrim, *reError) {
	if p.char() == '\\' {
		return p.parseEscape()
	}
	prim := rePrimLiteral{span: p.spanChar(), char: p.char()}
	p.bump()
	return prim, nil
}

// maybeParseASCIIClass parses a POSIX class such as "[:alpha:]", positioned at the opening
// "[". When it is not a POSIX class, the parser is left untouched.
func (p *reParser) maybeParseASCIIClass() (classItem, bool) {
	start := p.pos
	negated := false
	if !p.bump() || p.char() != ':' {
		p.pos = start
		return nil, false
	}
	if !p.bump() {
		p.pos = start
		return nil, false
	}
	if p.char() == '^' {
		negated = true
		if !p.bump() {
			p.pos = start
			return nil, false
		}
	}
	nameStart := p.pos.offset
	for p.char() != ':' && p.bump() {
	}
	if p.eof() {
		p.pos = start
		return nil, false
	}
	name := p.pattern[nameStart:p.pos.offset]
	if !p.bumpIf(":]") {
		p.pos = start
		return nil, false
	}
	kind, ok := asciiClassByName(name)
	if !ok {
		p.pos = start
		return nil, false
	}
	return classASCII{span: reSpan{start: start, end: p.pos}, kind: kind, negated: negated}, true
}

// primSpan returns the span of a primitive.
func primSpan(prim rePrim) reSpan {
	switch prim := prim.(type) {
	case rePrimLiteral:
		return prim.span
	case rePrimPerl:
		return prim.span
	case rePrimUnicode:
		return prim.span
	case rePrimDot:
		return prim.span
	case rePrimAssert:
		return prim.span
	}
	return reSpan{}
}

// intoClassSetItem converts the primitive into an item of a character class.
func (p *reParser) intoClassSetItem(prim rePrim) (classItem, *reError) {
	switch prim := prim.(type) {
	case rePrimLiteral:
		return classLiteral{span: prim.span, char: prim.char, byteValue: prim.byteValue, isByte: prim.isByte}, nil
	case rePrimPerl:
		return classPerl{span: prim.span, kind: prim.kind, negated: prim.negated}, nil
	case rePrimUnicode:
		return classUnicode{span: prim.span}, nil
	default:
		// Assertions and the dot are not valid inside a character class.
		return nil, p.errorAt(primSpan(prim), reClassEscapeInvalid)
	}
}

// intoClassLiteral converts the primitive into a literal, as one boundary of a range.
func (p *reParser) intoClassLiteral(prim rePrim) (classLiteral, *reError) {
	switch prim := prim.(type) {
	case rePrimLiteral:
		return classLiteral{span: prim.span, char: prim.char, byteValue: prim.byteValue, isByte: prim.isByte}, nil
	default:
		return classLiteral{}, p.errorAt(primSpan(prim), reClassRangeLiteral)
	}
}

// translateClassSet converts a parsed class set into a byte set.
func (p *reParser) translateClassSet(set classSet) (byteSet, *reError) {
	switch set := set.(type) {
	case classUnion:
		var bytes byteSet
		for _, item := range set.items {
			itemBytes, err := p.translateClassItem(item)
			if err != nil {
				return byteSet{}, err
			}
			bytes.addSet(itemBytes)
		}
		return bytes, nil
	case classBinaryOp:
		lhs, err := p.translateClassSet(set.lhs)
		if err != nil {
			return byteSet{}, err
		}
		rhs, err := p.translateClassSet(set.rhs)
		if err != nil {
			return byteSet{}, err
		}
		switch set.kind {
		case classOpIntersection:
			lhs.intersect(rhs)
		case classOpDifference:
			lhs.subtract(rhs)
		case classOpSymmetricDifference:
			lhs.symmetricSubtract(rhs)
		}
		return lhs, nil
	case classEmpty:
		return byteSet{}, nil
	default:
		return p.translateClassItem(set)
	}
}

// translateClassItem converts a parsed class item into a byte set.
func (p *reParser) translateClassItem(item classItem) (byteSet, *reError) {
	switch item := item.(type) {
	case classLiteral:
		// Single literals contribute a single byte.
		value, err := p.literalBytes(item)
		if err != nil {
			return byteSet{}, err
		}
		var bytes byteSet
		bytes.addByte(value)
		return bytes, nil
	case classPerl:
		return perlClassSet(item.kind, item.negated), nil
	case classASCII:
		return asciiClassSet(item.kind, item.negated), nil
	case classUnicode:
		// Unicode classes are never allowed in byte oriented classes.
		return byteSet{}, p.errorAt(item.span, reUnicodeNotAllowed)
	case classRange:
		start, err := p.literalBytes(item.start)
		if err != nil {
			return byteSet{}, err
		}
		end, err := p.literalBytes(item.end)
		if err != nil {
			return byteSet{}, err
		}
		var bytes byteSet
		bytes.addRange(start, end)
		return bytes, nil
	case classBracketed:
		bytes, err := p.translateClassSet(item.set)
		if err != nil {
			return byteSet{}, err
		}
		if item.negated {
			bytes.negate()
		}
		return bytes, nil
	default:
		return byteSet{}, nil
	}
}

// literalBytes converts a class literal into its single byte, rejecting literals which are
// not bytes.
func (p *reParser) literalBytes(literal classLiteral) (byte, *reError) {
	if literal.isByte {
		return literal.byteValue, nil
	}
	if literal.char > 0x7F {
		// Byte oriented classes cannot hold non-ASCII characters, as they cannot be case
		// folded.
		return 0, p.errorAt(literal.span, reUnicodeNotAllowed)
	}
	return byte(literal.char), nil
}
