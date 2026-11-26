package regex

// Set operators which may appear between the items of a character class.
const (
	opIntersection = iota
	opDifference
	opSymmetricDifference
)

// span is a half open range of one-based character columns.
type span struct {
	start, end int
}

// classItem is one member of a character class.
type classItem interface{}

// classLiteral is a single character, or a single byte when it was written as
// a two digit hexadecimal escape.
type classLiteral struct {
	r      rune
	b      byte
	isByte bool
	span   span
}

// classRange is an inclusive range between two literals.
type classRange struct {
	lo, hi classLiteral
}

// classSet is a set of bytes contributed by a Perl class, a POSIX class or a
// nested character class.
type classSet struct {
	node *classNode
}

// classUnion is a sequence of items which are unioned together.
type classUnion struct {
	items []classItem
}

// classOperation applies a set operator to the items on either side of it.
type classOperation struct {
	op       int
	lhs, rhs classItem
}

// newClassNode builds an already resolved class.
func newClassNode(set byteSet) *classNode {
	return &classNode{set: set, ranges: set.ranges(), resolved: true}
}

// class parses a bracketed character class. The opening bracket has already
// been consumed and start is its column.
func (p *parser) class(start int) (*classNode, error) {
	negated, union, err := p.classOpen(start)
	if err != nil {
		return nil, err
	}

	// The span of the opening bracket, which is what an unclosed class is
	// reported against.
	open := span{start: start, end: p.pos}
	body := classItem(union)

	for {
		if p.eof() {
			return nil, p.errorAt(open.start, open.end, msgClassUnclosed)
		}

		switch c := p.peek(); {
		case c == '[':
			if item, ok := p.maybeAsciiClass(); ok {
				body = appendItem(body, item)
				continue
			}

			nestedStart := p.pos
			p.next()

			nested, err := p.class(nestedStart)
			if err != nil {
				return nil, err
			}
			body = appendItem(body, classSet{node: nested})
		case c == ']':
			p.next()
			return &classNode{negated: negated, body: body}, nil
		case c == '&' && p.peekAhead() == '&':
			p.next()
			p.next()
			body = &classOperation{op: opIntersection, lhs: body}
		case c == '-' && p.peekAhead() == '-':
			p.next()
			p.next()
			body = &classOperation{op: opDifference, lhs: body}
		case c == '~' && p.peekAhead() == '~':
			p.next()
			p.next()
			body = &classOperation{op: opSymmetricDifference, lhs: body}
		default:
			item, err := p.classRange(open)
			if err != nil {
				return nil, err
			}
			body = appendItem(body, item)
		}
	}
}

// classOpen consumes the negation marker and the characters which only stand
// for themselves at the very start of a class.
func (p *parser) classOpen(start int) (bool, *classUnion, error) {
	if p.eof() {
		return false, nil, p.errorAt(start, p.pos, msgClassUnclosed)
	}

	negated := p.peek() == '^'
	if negated {
		p.next()
		if p.eof() {
			return false, nil, p.errorAt(start, p.pos, msgClassUnclosed)
		}
	}

	union := &classUnion{}

	// Any number of leading dashes stand for a literal dash.
	for p.peek() == '-' {
		union.items = append(union.items, classLiteral{r: '-', span: span{p.pos, p.pos + 1}})
		p.next()
		if p.eof() {
			return false, nil, p.errorAt(start, start, msgClassUnclosed)
		}
	}

	// A leading closing bracket stands for a literal bracket, which is why an
	// empty class cannot be written.
	if len(union.items) == 0 && p.peek() == ']' {
		union.items = append(union.items, classLiteral{r: ']', span: span{p.pos, p.pos + 1}})
		p.next()
		if p.eof() {
			return false, nil, p.errorAt(start, p.pos, msgClassUnclosed)
		}
	}

	return negated, union, nil
}

// classRange parses a single item of a class, which is either a literal, a
// range between two literals or a class escape.
func (p *parser) classRange(open span) (classItem, error) {
	first, firstSpan, err := p.classItem()
	if err != nil {
		return nil, err
	}

	if p.eof() {
		return nil, p.errorAt(open.start, open.end, msgClassUnclosed)
	}

	// A dash is only a range when it is not the last character of the class
	// and is not the start of a difference operator.
	if p.peek() != '-' || p.peekAhead() == ']' || p.peekAhead() == '-' {
		if _, ok := first.(classAssertion); ok {
			return nil, p.errorAt(firstSpan.start, firstSpan.end, msgClassEscapeInvalid)
		}
		return first, nil
	}

	p.next()
	if p.eof() {
		return nil, p.errorAt(open.start, open.end, msgClassUnclosed)
	}

	second, secondSpan, err := p.classItem()
	if err != nil {
		return nil, err
	}

	lo, ok := first.(classLiteral)
	if !ok {
		return nil, p.errorAt(firstSpan.start, firstSpan.end, msgClassRangeLiteral)
	}
	hi, ok := second.(classLiteral)
	if !ok {
		return nil, p.errorAt(secondSpan.start, secondSpan.end, msgClassRangeLiteral)
	}

	if !validClassRange(lo, hi) {
		return nil, p.errorAt(firstSpan.start, secondSpan.end, msgClassRangeInvalid)
	}

	return classRange{lo: lo, hi: hi}, nil
}

// classItem parses one primitive of a class: a verbatim character or a single
// escape sequence.
func (p *parser) classItem() (classItem, span, error) {
	start := p.pos

	if p.peek() != '\\' {
		c := p.next()
		return classLiteral{r: c, span: span{start, p.pos}}, span{start, p.pos}, nil
	}
	p.next()

	primitive, err := p.primitive(start)
	if err != nil {
		return nil, span{}, err
	}

	at := span{start, p.pos}
	switch value := primitive.(type) {
	case escapedLiteral:
		return classLiteral{r: value.r, b: value.b, isByte: value.isByte, span: at}, at, nil
	case escapedClass:
		return classSet{node: newClassNode(value.set)}, at, nil
	default:
		return classAssertion{}, at, nil
	}
}

// classAssertion is a zero width escape sequence, such as `\b`, which is not
// a valid member of a character class.
type classAssertion struct{}

// maybeAsciiClass attempts to parse a POSIX class such as `[:alpha:]`. An
// incorrectly spelled name is not an error: the parser simply backs up and
// treats the brackets as a nested class.
func (p *parser) maybeAsciiClass() (classItem, bool) {
	at := p.pos + 1

	if at >= len(p.runes) || p.runes[at] != ':' {
		return nil, false
	}
	at++

	negated := at < len(p.runes) && p.runes[at] == '^'
	if negated {
		at++
	}

	nameStart := at
	for at < len(p.runes) && p.runes[at] != ':' {
		at++
	}
	if at+1 >= len(p.runes) || p.runes[at+1] != ']' {
		return nil, false
	}

	name := string(p.runes[nameStart:at])
	if !isAsciiClassName(name) {
		return nil, false
	}

	p.pos = at + 2

	return classSet{node: newClassNode(asciiClass(name, negated))}, true
}

func (p *parser) peekAhead() rune {
	if p.pos+1 >= len(p.runes) {
		return -1
	}
	return p.runes[p.pos+1]
}

// appendItem adds an item to the right hand side of the class body.
func appendItem(body classItem, item classItem) classItem {
	switch current := body.(type) {
	case *classUnion:
		current.items = append(current.items, item)
		return current
	case *classOperation:
		current.rhs = appendItem(current.rhs, item)
		return current
	default:
		return body
	}
}

// validClassRange reports whether the start of a range is not greater than
// its end.
func validClassRange(lo, hi classLiteral) bool {
	if lo.isByte || hi.isByte {
		return classLiteralByte(lo) <= classLiteralByte(hi)
	}
	return lo.r <= hi.r
}

// classLiteralByte returns the byte value a literal stands for, which is only
// meaningful once the literal is known to be representable as one.
func classLiteralByte(literal classLiteral) byte {
	if literal.isByte {
		return literal.b
	}
	return byte(literal.r)
}

// resolve turns the parsed body of every class in the expression into a set of
// bytes.
//
// Resolution is deliberately a second pass: the original engine parses the
// whole expression before translating it, so a syntax error anywhere is
// reported ahead of a character which cannot be represented as a byte.
func (p *parser) resolve(n node) error {
	switch current := n.(type) {
	case *classNode:
		return p.resolveClass(current)
	case *concatNode:
		for _, sub := range current.subs {
			if err := p.resolve(sub); err != nil {
				return err
			}
		}
	case *alternateNode:
		for _, sub := range current.subs {
			if err := p.resolve(sub); err != nil {
				return err
			}
		}
	case *captureNode:
		return p.resolve(current.sub)
	case *repeatNode:
		return p.resolve(current.sub)
	}

	return nil
}

func (p *parser) resolveClass(n *classNode) error {
	if n.resolved {
		return nil
	}

	set, err := p.resolveItem(n.body)
	if err != nil {
		return err
	}

	if n.negated {
		set = set.negate()
	}

	n.set = set
	n.ranges = set.ranges()
	n.resolved = true

	return nil
}

func (p *parser) resolveItem(item classItem) (byteSet, error) {
	switch current := item.(type) {
	case *classUnion:
		var set byteSet
		for _, sub := range current.items {
			resolved, err := p.resolveItem(sub)
			if err != nil {
				return set, err
			}
			set = set.union(resolved)
		}
		return set, nil
	case *classOperation:
		lhs, err := p.resolveItem(current.lhs)
		if err != nil {
			return lhs, err
		}
		rhs, err := p.resolveItem(current.rhs)
		if err != nil {
			return rhs, err
		}
		switch current.op {
		case opIntersection:
			return lhs.intersect(rhs), nil
		case opDifference:
			return lhs.difference(rhs), nil
		default:
			return lhs.symmetricDifference(rhs), nil
		}
	case classSet:
		if err := p.resolveClass(current.node); err != nil {
			return byteSet{}, err
		}
		return current.node.set, nil
	case classLiteral:
		b, err := p.classByte(current)
		if err != nil {
			return byteSet{}, err
		}
		return singleByte(b), nil
	case classRange:
		lo, err := p.classByte(current.lo)
		if err != nil {
			return byteSet{}, err
		}
		hi, err := p.classByte(current.hi)
		if err != nil {
			return byteSet{}, err
		}
		var set byteSet
		set.addRange(lo, hi)
		return set, nil
	default:
		return byteSet{}, nil
	}
}

// classByte returns the byte a class literal stands for. A class is matched
// byte by byte, so a character outside the ASCII range cannot be a member of
// one.
func (p *parser) classByte(literal classLiteral) (byte, error) {
	if literal.isByte {
		return literal.b, nil
	}
	if literal.r > 0x7F {
		return 0, p.errorAt(literal.span.start, literal.span.end, msgUnicodeNotAllowed)
	}
	return byte(literal.r), nil
}
