package evaluator

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// This file implements the subset of the regular expression language which the glob
// compiler emits, with byte oriented matching semantics (the "unicode disabled" mode of the
// original engine) and with that engine's diagnostics, so that invalid patterns are reported
// identically.
//
// The supported syntax covers everything the glob compiler can produce: anchors ("^" and
// "$"), non-capturing groups with alternation, repetition ("*", "+" and "?"), the dot,
// escaped and verbatim literals, and character classes - including nested classes, POSIX
// classes, Perl classes, ranges and class set operations. Class contents originate from
// ".gitignore" patterns, so classes are parsed exactly as the original engine parses them,
// producing the same error kinds and spans.

// rePosition is a position within a regular expression pattern.
type rePosition struct {
	// offset is the byte offset from the beginning of the pattern.
	offset int
	// line is the line number, starting at 1.
	line int
	// column is the approximate column number, starting at 1 and counted in Unicode
	// scalar values.
	column int
}

// reSpan is a range of positions within a regular expression pattern.
type reSpan struct {
	start rePosition
	end   rePosition
}

// reErrorKind identifies a regular expression parse or translation error.
type reErrorKind int

const (
	reClassUnclosed reErrorKind = iota
	reClassRangeInvalid
	reClassRangeLiteral
	reClassEscapeInvalid
	reEscapeHexInvalidDigit
	reEscapeHexEmpty
	reEscapeHexInvalid
	reEscapeUnexpectedEOF
	reEscapeUnrecognized
	reUnsupportedBackreference
	reUnicodeNotAllowed
	reGroupUnopened
	reGroupUnclosed
	reRepetitionMissing
	reRepetitionCountUnclosed
	reRepetitionCountDecimalEmpty
	reRepetitionCountInvalid
	reUnicodeClassInvalid
	reInternal
)

// message returns the diagnostic text of the error kind.
func (k reErrorKind) message() string {
	switch k {
	case reClassUnclosed:
		return "unclosed character class"
	case reClassRangeInvalid:
		return "invalid character class range, the start must be <= the end"
	case reClassRangeLiteral:
		return "invalid range boundary, must be a literal"
	case reClassEscapeInvalid:
		return "invalid escape sequence found in character class"
	case reEscapeHexInvalidDigit:
		return "invalid hexadecimal digit"
	case reEscapeHexEmpty:
		return "hexadecimal literal empty"
	case reEscapeHexInvalid:
		return "hexadecimal literal is not a Unicode scalar value"
	case reEscapeUnexpectedEOF:
		return "incomplete escape sequence, reached end of pattern prematurely"
	case reEscapeUnrecognized:
		return "unrecognized escape sequence"
	case reUnsupportedBackreference:
		return "backreferences are not supported"
	case reUnicodeNotAllowed:
		return "Unicode not allowed here"
	case reGroupUnopened:
		return "unopened group"
	case reGroupUnclosed:
		return "unclosed group"
	case reRepetitionMissing:
		return "repetition operator missing expression"
	case reRepetitionCountUnclosed:
		return "unclosed counted repetition"
	case reRepetitionCountDecimalEmpty:
		return "repetition quantifier expects a valid decimal"
	case reRepetitionCountInvalid:
		return "invalid repetition count range, the start must be <= the end"
	case reUnicodeClassInvalid:
		return "invalid Unicode character class"
	default:
		return "internal error"
	}
}

// reError is a regular expression parse or translation error.
type reError struct {
	kind reErrorKind
	span reSpan
	// pattern is the regular expression the error occurred in.
	pattern string
}

// Error renders the error the way the original regular expression engine does, pointing
// out the offending position in the pattern with carets.
func (e *reError) Error() string {
	var notated strings.Builder
	notated.WriteString("regex parse error:\n")
	// The patterns produced here never contain newlines, so a single annotated line
	// without line numbers is printed.
	notated.WriteString("    ")
	notated.WriteString(e.pattern)
	notated.WriteByte('\n')
	notated.WriteString("    ")
	carets := e.span.end.column - e.span.start.column
	if carets < 1 {
		carets = 1
	}
	if e.span.start.column > 1 {
		notated.WriteString(strings.Repeat(" ", e.span.start.column-1))
	}
	notated.WriteString(strings.Repeat("^", carets))
	notated.WriteByte('\n')
	notated.WriteString("error: ")
	notated.WriteString(e.kind.message())
	return notated.String()
}

// debug renders the error as the original engine's debug representation, which spans
// several lines framed with tildes.
func (e *reError) debug() string {
	hr := strings.Repeat("~", 79)
	var out strings.Builder
	out.WriteString("Syntax(\n")
	out.WriteString(hr)
	out.WriteByte('\n')
	out.WriteString(e.Error())
	out.WriteByte('\n')
	out.WriteString(hr)
	out.WriteByte('\n')
	out.WriteByte(')')
	return out.String()
}

// reNode is a node of the parsed regular expression.
type reNode interface{}

// reConcat matches a sequence of nodes.
type reConcat struct {
	nodes []reNode
}

// reAlt matches any one of its branches.
type reAlt struct {
	branches []reNode
}

// reRepeat matches its sub-node between min and max times, where a max of -1 means
// unbounded.
type reRepeat struct {
	min int
	max int
	sub reNode
}

// reDot matches any byte except a new line.
type reDot struct{}

// The supported zero width assertions: the start and end of the input, and the word
// boundaries.
const (
	reAssertStart = iota
	reAssertEnd
	reAssertWord
	reAssertNotWord
	reAssertWordStart
	reAssertWordEnd
)

// reAssert is a zero width assertion.
type reAssert struct {
	kind int
}

// reClass matches a single byte in the set.
//
// The set is filled in once the whole pattern has been parsed, so that the classes of the
// pattern are only translated when the syntax of the pattern is valid.
type reClass struct {
	set *byteSet
}

// parsedClass is a class of the pattern which is yet to be translated.
type parsedClass struct {
	class classBracketed
	set   *byteSet
}

// reLiteral matches a sequence of literal bytes.
type reLiteral struct {
	bytes []byte
}

// reParser parses a regular expression pattern into a match tree.
type reParser struct {
	pattern string
	pos     rePosition
	// classStack holds the open classes and pending set operations while parsing a
	// character class.
	classStack []classState
	// classes holds the parsed classes which are yet to be translated, in the order they
	// were parsed in.
	classes []parsedClass
}

// parseRegex parses a pattern into a match tree, reporting the same errors as the
// original regular expression engine.
func parseRegex(pattern string) (reNode, *reError) {
	p := &reParser{pattern: pattern, pos: rePosition{line: 1, column: 1}}
	node, err := p.parseAlternation()
	if err != nil {
		return nil, err
	}
	if !p.eof() {
		if p.char() == ')' {
			return nil, p.errorAt(p.spanChar(), reGroupUnopened)
		}
		return nil, p.errorAt(p.spanChar(), reInternal)
	}

	// The classes are translated once the whole pattern is parsed, as the original engine
	// reports errors of the syntax of the pattern before it rejects any class for what it
	// contains.
	for _, parsed := range p.classes {
		set, err := p.translateClassSet(parsed.class.set)
		if err != nil {
			return nil, err
		}
		if parsed.class.negated {
			set.negate()
		}
		*parsed.set = set
	}

	return node, nil
}

// eof reports whether the parser is at the end of the pattern.
func (p *reParser) eof() bool {
	return p.pos.offset >= len(p.pattern)
}

// char returns the Unicode scalar value at the current position.
func (p *reParser) char() rune {
	if p.eof() {
		return 0
	}
	char, _ := utf8.DecodeRuneInString(p.pattern[p.pos.offset:])
	return char
}

// peek returns the Unicode scalar value following the current one, and whether there is
// one.
func (p *reParser) peek() (rune, bool) {
	if p.eof() {
		return 0, false
	}
	_, size := utf8.DecodeRuneInString(p.pattern[p.pos.offset:])
	if p.pos.offset+size >= len(p.pattern) {
		return 0, false
	}
	char, _ := utf8.DecodeRuneInString(p.pattern[p.pos.offset+size:])
	return char, true
}

// bump advances the parser to the next Unicode scalar value, reporting whether the
// pattern continues afterwards.
func (p *reParser) bump() bool {
	if p.eof() {
		return false
	}
	_, size := utf8.DecodeRuneInString(p.pattern[p.pos.offset:])
	if p.char() == '\n' {
		p.pos.line++
		p.pos.column = 1
	} else {
		p.pos.column++
	}
	p.pos.offset += size
	return !p.eof()
}

// bumpIf advances the parser past the given prefix when the pattern continues with it.
func (p *reParser) bumpIf(prefix string) bool {
	if strings.HasPrefix(p.pattern[p.pos.offset:], prefix) {
		for range prefix {
			p.bump()
		}
		return true
	}
	return false
}

// span returns a span at the current position.
func (p *reParser) span() reSpan {
	return reSpan{start: p.pos, end: p.pos}
}

// spanChar returns a span covering the Unicode scalar value at the current position.
func (p *reParser) spanChar() reSpan {
	_, size := utf8.DecodeRuneInString(p.pattern[p.pos.offset:])
	next := rePosition{offset: p.pos.offset + size, line: p.pos.line, column: p.pos.column + 1}
	if p.char() == '\n' {
		next.line++
		next.column = 1
	}
	return reSpan{start: p.pos, end: next}
}

// errorAt creates an error for the given span.
func (p *reParser) errorAt(span reSpan, kind reErrorKind) *reError {
	return &reError{kind: kind, span: span, pattern: p.pattern}
}

// parseAlternation parses an alternation of concatenations.
func (p *reParser) parseAlternation() (reNode, *reError) {
	first, err := p.parseConcat()
	if err != nil {
		return nil, err
	}
	branches := []reNode{first}
	for !p.eof() && p.char() == '|' {
		p.bump()
		branch, err := p.parseConcat()
		if err != nil {
			return nil, err
		}
		branches = append(branches, branch)
	}
	if len(branches) == 1 {
		return branches[0], nil
	}
	return reAlt{branches: branches}, nil
}

// parseConcat parses a concatenation of literals, classes, groups, assertions and
// repetitions.
func (p *reParser) parseConcat() (reNode, *reError) {
	var nodes []reNode
	var literal []byte

	// flush pushes any pending literal bytes onto the node list.
	flush := func() {
		if len(literal) > 0 {
			nodes = append(nodes, reLiteral{bytes: literal})
			literal = nil
		}
	}

	for {
		if p.eof() {
			break
		}
		switch char := p.char(); char {
		case '|', ')':
			flush()
			return reConcat{nodes: nodes}, nil

		case '(':
			node, err := p.parseGroup()
			if err != nil {
				return nil, err
			}
			flush()
			nodes = append(nodes, node)

		case '[':
			node, err := p.parseClass()
			if err != nil {
				return nil, err
			}
			flush()
			nodes = append(nodes, node)

		case '.':
			p.bump()
			flush()
			nodes = append(nodes, reDot{})

		case '^':
			p.bump()
			flush()
			nodes = append(nodes, reAssert{kind: reAssertStart})

		case '$':
			p.bump()
			flush()
			nodes = append(nodes, reAssert{kind: reAssertEnd})

		case '?', '*', '+':
			if len(nodes) == 0 && len(literal) == 0 {
				return nil, p.errorAt(p.span(), reRepetitionMissing)
			}
			if len(literal) > 0 {
				nodes = append(nodes, reLiteral{bytes: literal})
				literal = nil
			}
			sub := nodes[len(nodes)-1]
			nodes = nodes[:len(nodes)-1]
			node, err := p.parseUncountedRepetition(sub, char)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)

		case '{':
			if len(nodes) == 0 && len(literal) == 0 {
				return nil, p.errorAt(p.span(), reRepetitionMissing)
			}
			if len(literal) > 0 {
				nodes = append(nodes, reLiteral{bytes: literal})
				literal = nil
			}
			sub := nodes[len(nodes)-1]
			nodes = nodes[:len(nodes)-1]
			node, err := p.parseCountedRepetition(sub)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)

		case '\\':
			prim, err := p.parseEscape()
			if err != nil {
				return nil, err
			}
			switch prim := prim.(type) {
			case rePrimLiteral:
				if prim.isByte {
					literal = append(literal, prim.byteValue)
				} else {
					literal = append(literal, string(prim.char)...)
				}
			case rePrimPerl:
				flush()
				set := perlClassSet(prim.kind, prim.negated)
				nodes = append(nodes, reClass{set: &set})
			case rePrimUnicode:
				return nil, p.errorAt(prim.span, reUnicodeNotAllowed)
			case rePrimDot:
				flush()
				nodes = append(nodes, reDot{})
			case rePrimAssert:
				flush()
				nodes = append(nodes, reAssert{kind: prim.kind})
			}

		default:
			literal = append(literal, string(char)...)
			p.bump()
		}
	}
	flush()
	return reConcat{nodes: nodes}, nil
}

// parseUncountedRepetition applies a "*", "+" or "?" operator to the given node.
func (p *reParser) parseUncountedRepetition(sub reNode, operator rune) (reNode, *reError) {
	p.bump()
	// Only greedy repetitions are produced here, but a trailing "?" still needs to be
	// consumed.
	if !p.eof() && p.char() == '?' {
		p.bump()
	}
	switch operator {
	case '*':
		return reRepeat{min: 0, max: -1, sub: sub}, nil
	case '+':
		return reRepeat{min: 1, max: -1, sub: sub}, nil
	default:
		return reRepeat{min: 0, max: 1, sub: sub}, nil
	}
}

// parseCountedRepetition applies a "{m,n}" operator to the given node.
func (p *reParser) parseCountedRepetition(sub reNode) (reNode, *reError) {
	start := p.pos
	p.bump()
	if p.eof() {
		return nil, p.errorAt(reSpan{start: start, end: p.pos}, reRepetitionCountUnclosed)
	}
	min, err := p.parseDecimal()
	if err != nil {
		return nil, err
	}
	rep := reRepeat{sub: sub}
	switch {
	case p.char() == ',':
		p.bump()
		if p.eof() {
			return nil, p.errorAt(reSpan{start: start, end: p.pos}, reRepetitionCountUnclosed)
		}
		if p.char() != '}' {
			max, err := p.parseDecimal()
			if err != nil {
				return nil, err
			}
			rep.min, rep.max = min, max
		} else {
			rep.min, rep.max = min, -1
		}
	default:
		rep.min, rep.max = min, min
	}
	if p.eof() || p.char() != '}' {
		return nil, p.errorAt(reSpan{start: start, end: p.pos}, reRepetitionCountUnclosed)
	}
	p.bump()
	if rep.max >= 0 && rep.min > rep.max {
		return nil, p.errorAt(reSpan{start: start, end: p.pos}, reRepetitionCountInvalid)
	}
	return rep, nil
}

// parseDecimal parses a decimal number, as used by counted repetitions.
func (p *reParser) parseDecimal() (int, *reError) {
	start := p.pos
	var digits []byte
	for !p.eof() && p.char() >= '0' && p.char() <= '9' {
		digits = append(digits, byte(p.char()))
		p.bump()
	}
	span := reSpan{start: start, end: p.pos}
	if len(digits) == 0 {
		return 0, p.errorAt(span, reRepetitionCountDecimalEmpty)
	}
	value, err := strconv.Atoi(string(digits))
	if err != nil {
		return 0, p.errorAt(span, reRepetitionCountDecimalEmpty)
	}
	return value, nil
}

// parseGroup parses a group. Both capturing groups and non-capturing groups are produced
// by the glob compiler, and are matched identically here.
func (p *reParser) parseGroup() (reNode, *reError) {
	open := p.spanChar()
	p.bump()

	// Non-capturing groups are marked with "(?:", while capturing groups start with their
	// contents directly. No other forms are produced here.
	p.bumpIf("?:")

	node, err := p.parseAlternation()
	if err != nil {
		return nil, err
	}
	if p.eof() || p.char() != ')' {
		return nil, p.errorAt(open, reGroupUnclosed)
	}
	p.bump()
	return node, nil
}

// rePrim is a primitive produced by an escape sequence, by a single character, or by the
// dot.
type rePrim interface{}

// rePrimLiteral is a literal character or byte.
type rePrimLiteral struct {
	span reSpan
	// char is the literal character.
	char rune
	// byteValue is the literal byte, when isByte is set.
	byteValue byte
	// isByte records that the literal is a raw byte, as produced by a two digit
	// hexadecimal escape outside of the ASCII range.
	isByte bool
}

// rePrimPerl is a Perl class such as "\d".
type rePrimPerl struct {
	span    reSpan
	kind    int
	negated bool
}

// rePrimUnicode is a Unicode class such as "\p{L}", which is not allowed in byte mode.
type rePrimUnicode struct {
	span reSpan
}

// rePrimDot is the dot.
type rePrimDot struct {
	span reSpan
}

// rePrimAssert is a zero width assertion such as "\b".
type rePrimAssert struct {
	span reSpan
	kind int
}

// parseEscape parses an escape sequence, positioned at the backslash.
func (p *reParser) parseEscape() (rePrim, *reError) {
	start := p.pos
	if !p.bump() {
		return nil, p.errorAt(reSpan{start: start, end: p.pos}, reEscapeUnexpectedEOF)
	}
	char := p.char()

	switch {
	case char >= '0' && char <= '9':
		// Octal escapes are disabled, so these are reported as backreferences.
		return nil, p.errorAt(reSpan{start: start, end: p.spanChar().end}, reUnsupportedBackreference)
	case char == 'x' || char == 'u' || char == 'U':
		return p.parseHex(start)
	case char == 'p' || char == 'P':
		return p.parseUnicodeClass(start)
	case char == 'd' || char == 's' || char == 'w' || char == 'D' || char == 'S' || char == 'W':
		span := p.spanChar()
		p.bump()
		prim := rePrimPerl{span: reSpan{start: start, end: span.end}}
		switch char {
		case 'd':
			prim.kind = perlDigit
		case 'D':
			prim.kind, prim.negated = perlDigit, true
		case 's':
			prim.kind = perlSpace
		case 'S':
			prim.kind, prim.negated = perlSpace, true
		case 'w':
			prim.kind = perlWord
		case 'W':
			prim.kind, prim.negated = perlWord, true
		}
		return prim, nil
	}

	p.bump()
	span := reSpan{start: start, end: p.pos}

	if isMetaCharacter(char) || isEscapeableCharacter(char) {
		return rePrimLiteral{span: span, char: char}, nil
	}

	switch char {
	case 'a':
		return rePrimLiteral{span: span, char: '\x07'}, nil
	case 'f':
		return rePrimLiteral{span: span, char: '\x0C'}, nil
	case 't':
		return rePrimLiteral{span: span, char: '\t'}, nil
	case 'n':
		return rePrimLiteral{span: span, char: '\n'}, nil
	case 'r':
		return rePrimLiteral{span: span, char: '\r'}, nil
	case 'v':
		return rePrimLiteral{span: span, char: '\x0B'}, nil
	case 'A':
		return rePrimAssert{span: span, kind: reAssertStart}, nil
	case 'z':
		return rePrimAssert{span: span, kind: reAssertEnd}, nil
	case 'b':
		return rePrimAssert{span: span, kind: reAssertWord}, nil
	case 'B':
		return rePrimAssert{span: span, kind: reAssertNotWord}, nil
	case '<':
		return rePrimAssert{span: span, kind: reAssertWordStart}, nil
	case '>':
		return rePrimAssert{span: span, kind: reAssertWordEnd}, nil
	default:
		return nil, p.errorAt(span, reEscapeUnrecognized)
	}
}

// parseHex parses a hexadecimal escape sequence, positioned at the "x", "u" or "U".
func (p *reParser) parseHex(start rePosition) (rePrim, *reError) {
	kind := p.char()
	digits := 2
	switch kind {
	case 'u':
		digits = 4
	case 'U':
		digits = 8
	}

	if !p.bump() {
		return nil, p.errorAt(p.span(), reEscapeUnexpectedEOF)
	}

	if p.char() == '{' {
		return p.parseHexBrace(start)
	}

	// Parse a fixed number of digits, positioned at the first digit.
	var scratch []byte
	digitStart := p.pos
	for i := 0; i < digits; i++ {
		if i > 0 && !p.bump() {
			return nil, p.errorAt(p.span(), reEscapeUnexpectedEOF)
		}
		if !isHexDigit(p.char()) {
			return nil, p.errorAt(p.spanChar(), reEscapeHexInvalidDigit)
		}
		scratch = append(scratch, byte(p.char()))
	}
	p.bump()
	end := p.pos
	value, err := strconv.ParseUint(string(scratch), 16, 64)
	if err != nil || !isUnicodeScalar(rune(value)) {
		return nil, p.errorAt(reSpan{start: digitStart, end: end}, reEscapeHexInvalid)
	}
	literal := rePrimLiteral{span: reSpan{start: start, end: end}, char: rune(value)}
	if kind == 'x' && value > 0x7F {
		literal.isByte, literal.byteValue = true, byte(value)
	}
	return literal, nil
}

// parseHexBrace parses a brace delimited hexadecimal escape sequence, positioned at the
// opening brace.
func (p *reParser) parseHexBrace(start rePosition) (rePrim, *reError) {
	bracePos := p.pos
	firstDigitPos := p.spanChar().end
	var scratch []byte
	for p.bump() && p.char() != '}' {
		if !isHexDigit(p.char()) {
			return nil, p.errorAt(p.spanChar(), reEscapeHexInvalidDigit)
		}
		scratch = append(scratch, byte(p.char()))
	}
	if p.eof() {
		return nil, p.errorAt(reSpan{start: bracePos, end: p.pos}, reEscapeUnexpectedEOF)
	}
	lastDigitPos := p.pos
	p.bump()
	end := p.pos

	if len(scratch) == 0 {
		return nil, p.errorAt(reSpan{start: bracePos, end: p.pos}, reEscapeHexEmpty)
	}
	value, err := strconv.ParseUint(string(scratch), 16, 64)
	if err != nil || !isUnicodeScalar(rune(value)) {
		return nil, p.errorAt(reSpan{start: firstDigitPos, end: lastDigitPos}, reEscapeHexInvalid)
	}
	return rePrimLiteral{span: reSpan{start: start, end: end}, char: rune(value)}, nil
}

// parseUnicodeClass parses a Unicode class escape, positioned at the "p" or "P".
func (p *reParser) parseUnicodeClass(start rePosition) (rePrim, *reError) {
	if !p.bump() {
		return nil, p.errorAt(p.span(), reEscapeUnexpectedEOF)
	}
	if p.char() == '\\' {
		return nil, p.errorAt(p.spanChar(), reUnicodeClassInvalid)
	}
	if p.char() == '{' {
		for p.bump() && p.char() != '}' {
		}
		if p.eof() {
			return nil, p.errorAt(p.span(), reEscapeUnexpectedEOF)
		}
		p.bump()
	} else {
		p.bump()
	}
	// Unicode classes are never allowed in byte mode, so their contents are not validated
	// any further.
	return rePrimUnicode{span: reSpan{start: start, end: p.pos}}, nil
}

// isMetaCharacter reports whether the character is significant in a regular expression.
func isMetaCharacter(char rune) bool {
	switch char {
	case '\\', '.', '+', '*', '?', '(', ')', '|', '[', ']', '{', '}', '^', '$', '#', '&', '-', '~':
		return true
	}
	return false
}

// isEscapeableCharacter reports whether the character may be escaped, even when it has no
// special meaning.
func isEscapeableCharacter(char rune) bool {
	if isMetaCharacter(char) {
		return true
	}
	if char > 0x7F {
		return false
	}
	switch {
	case char >= '0' && char <= '9':
		return false
	case char >= 'A' && char <= 'Z':
		return false
	case char >= 'a' && char <= 'z':
		return false
	case char == '<' || char == '>':
		return false
	}
	return true
}

// isHexDigit reports whether the character is a hexadecimal digit.
func isHexDigit(char rune) bool {
	return (char >= '0' && char <= '9') || (char >= 'a' && char <= 'f') || (char >= 'A' && char <= 'F')
}

// isUnicodeScalar reports whether the value is a valid Unicode scalar value.
func isUnicodeScalar(char rune) bool {
	return char >= 0 && char <= 0x10FFFF && !(char >= 0xD800 && char <= 0xDFFF)
}
