package regex

import "strings"

// Diagnostics produced while parsing. The wording matches the engine the
// globs were originally compiled with.
const (
	msgClassEscapeInvalid     = "invalid escape sequence found in character class"
	msgClassRangeInvalid      = "invalid character class range, the start must be <= the end"
	msgClassRangeLiteral      = "invalid range boundary, must be a literal"
	msgClassUnclosed          = "unclosed character class"
	msgEscapeHexEmpty         = "hexadecimal literal empty"
	msgEscapeHexInvalid       = "hexadecimal literal is not a Unicode scalar value"
	msgEscapeHexInvalidDigit  = "invalid hexadecimal digit"
	msgEscapeUnexpectedEof    = "incomplete escape sequence, reached end of pattern prematurely"
	msgEscapeUnrecognized     = "unrecognized escape sequence"
	msgGroupUnclosed          = "unclosed group"
	msgGroupUnopened          = "unopened group"
	msgRepetitionMissing      = "repetition operator missing expression"
	msgUnicodeNotAllowed      = "Unicode not allowed here"
	msgUnsupportedBackref     = "backreferences are not supported"
	msgUnsupportedLookAround  = "look-around, including look-ahead and look-behind, is not supported"
	msgUnrecognizedFlag       = "unrecognized flag"
	msgSpecialWordUnsupported = "special word boundary assertion is either unclosed or contains an invalid character"
)

// node is a parsed expression.
type node interface{}

// literalNode matches a fixed sequence of bytes.
type literalNode struct {
	bytes []byte
}

// classNode matches a single byte drawn from a set.
type classNode struct {
	// negated and body describe the class as it was written, and are only set
	// for a bracketed class.
	negated bool
	body    classItem

	// resolved reports whether set and ranges have been computed from body.
	resolved bool

	set byteSet

	// ranges is the number of contiguous ranges in the set, which decides how
	// the set is represented once compiled and therefore its size.
	ranges int
}

// concatNode matches each of its sub-expressions in turn.
type concatNode struct {
	subs []node
}

// alternateNode matches any one of its sub-expressions.
type alternateNode struct {
	subs []node
}

// repeatNode matches its sub-expression repeatedly. A max of -1 means there
// is no upper bound.
type repeatNode struct {
	sub      node
	min, max int
}

// lookNode matches the empty string at a position satisfying an assertion.
type lookNode struct {
	look uint8
}

// captureNode is a capturing group. The text a group captures is never
// needed, but a group still costs something once compiled.
type captureNode struct {
	sub node
}

// parser walks an expression a character at a time, tracking the one-based
// column of each character so that diagnostics can point at it.
type parser struct {
	pattern string
	runes   []rune
	pos     int
}

func parse(pattern string) (node, error) {
	p := &parser{pattern: pattern, runes: []rune(pattern)}

	parsed, err := p.alternation()
	if err != nil {
		return nil, err
	}

	if !p.eof() {
		// The only character an alternation stops on without consuming it.
		return nil, p.errorAt(p.pos, p.pos+1, msgGroupUnopened)
	}

	if err := p.resolve(parsed); err != nil {
		return nil, err
	}

	return parsed, nil
}

func (p *parser) eof() bool {
	return p.pos >= len(p.runes)
}

func (p *parser) peek() rune {
	return p.runes[p.pos]
}

func (p *parser) next() rune {
	c := p.runes[p.pos]
	p.pos++
	return c
}

// errorAt builds an error whose span covers the characters in [start, end).
func (p *parser) errorAt(start, end int, message string) *SyntaxError {
	return &SyntaxError{Pattern: p.pattern, Message: message, Start: start + 1, End: end + 1}
}

func (p *parser) alternation() (node, error) {
	var subs []node

	for {
		sub, err := p.concat()
		if err != nil {
			return nil, err
		}
		subs = append(subs, sub)

		if p.eof() || p.peek() != '|' {
			break
		}
		p.next()
	}

	if len(subs) == 1 {
		return subs[0], nil
	}

	return &alternateNode{subs: subs}, nil
}

func (p *parser) concat() (node, error) {
	var subs []node

	for !p.eof() && p.peek() != '|' && p.peek() != ')' {
		sub, err := p.single()
		if err != nil {
			return nil, err
		}

		for !p.eof() {
			min, max := 0, -1
			switch p.peek() {
			case '*':
			case '+':
				min = 1
			case '?':
				max = 1
			default:
				min, max = -1, -1
			}
			if min < 0 {
				break
			}

			p.next()
			sub = &repeatNode{sub: sub, min: min, max: max}
		}

		subs = append(subs, sub)
	}

	if len(subs) == 1 {
		return subs[0], nil
	}

	return &concatNode{subs: subs}, nil
}

func (p *parser) single() (node, error) {
	start := p.pos

	switch c := p.next(); c {
	case '(':
		return p.group(start)
	case '[':
		return p.class(start)
	case '.':
		// Unicode mode is off, so a dot matches any byte other than a line
		// feed rather than any character.
		return newClassNode(anyByteExcept('\n')), nil
	case '^':
		return &lookNode{look: lookStart}, nil
	case '$':
		return &lookNode{look: lookEnd}, nil
	case '*', '+', '?':
		return nil, p.errorAt(start, p.pos, msgRepetitionMissing)
	case '\\':
		return p.escape(start)
	default:
		return &literalNode{bytes: []byte(string(c))}, nil
	}
}

func (p *parser) group(start int) (node, error) {
	capturing := true

	if !p.eof() && p.peek() == '?' {
		p.next()

		if p.eof() {
			return nil, p.errorAt(start, p.pos, msgGroupUnclosed)
		}
		switch p.next() {
		case ':':
			capturing = false
		case '=', '!':
			return nil, p.errorAt(start, p.pos, msgUnsupportedLookAround)
		default:
			return nil, p.errorAt(p.pos-1, p.pos, msgUnrecognizedFlag)
		}
	}

	inner, err := p.alternation()
	if err != nil {
		return nil, err
	}

	if p.eof() || p.peek() != ')' {
		return nil, p.errorAt(start, p.pos, msgGroupUnclosed)
	}
	p.next()

	if capturing {
		return &captureNode{sub: inner}, nil
	}

	return inner, nil
}

// escape parses an escape sequence outside of a character class, where only a
// literal is expected. The parser is positioned just after the backslash and
// start is its column.
func (p *parser) escape(start int) (node, error) {
	primitive, err := p.primitive(start)
	if err != nil {
		return nil, err
	}

	switch value := primitive.(type) {
	case escapedLiteral:
		// A literal outside a class is encoded as its bytes, so a character
		// that needs more than one byte matches that whole sequence.
		if value.isByte {
			return newClassNode(singleByte(value.b)), nil
		}
		return &literalNode{bytes: []byte(string(value.r))}, nil
	case escapedClass:
		return newClassNode(value.set), nil
	default:
		return primitive.(*lookNode), nil
	}
}

// escapedLiteral is an escape sequence which stands for a single literal.
type escapedLiteral struct {
	r      rune
	b      byte
	isByte bool
}

// escapedClass is an escape sequence which stands for a set of bytes.
type escapedClass struct {
	set byteSet
}

// primitive parses one escape sequence, returning either an escapedLiteral or
// an escapedClass.
func (p *parser) primitive(start int) (any, error) {
	if p.eof() {
		return nil, p.errorAt(start, p.pos, msgEscapeUnexpectedEof)
	}

	switch c := p.next(); {
	case c >= '0' && c <= '9':
		// Octal escapes are not enabled, so these look like backreferences.
		return nil, p.errorAt(start, p.pos, msgUnsupportedBackref)
	case c == 'x':
		return p.hex(start, 2)
	case c == 'u':
		return p.hex(start, 4)
	case c == 'U':
		return p.hex(start, 8)
	case c == 'p' || c == 'P':
		// Unicode classes are never allowed with Unicode mode off.
		for !p.eof() && p.peek() != '}' {
			p.next()
		}
		if !p.eof() {
			p.next()
		}
		return nil, p.errorAt(start, p.pos, msgUnicodeNotAllowed)
	case c == 'd':
		return escapedClass{set: asciiClass("digit", false)}, nil
	case c == 'D':
		return escapedClass{set: asciiClass("digit", true)}, nil
	case c == 's':
		return escapedClass{set: asciiClass("space", false)}, nil
	case c == 'S':
		return escapedClass{set: asciiClass("space", true)}, nil
	case c == 'w':
		return escapedClass{set: asciiClass("word", false)}, nil
	case c == 'W':
		return escapedClass{set: asciiClass("word", true)}, nil
	case isMetaCharacter(c), isEscapeableCharacter(c):
		return escapedLiteral{r: c}, nil
	case c == 'a':
		return escapedLiteral{r: '\a'}, nil
	case c == 'f':
		return escapedLiteral{r: '\f'}, nil
	case c == 't':
		return escapedLiteral{r: '\t'}, nil
	case c == 'n':
		return escapedLiteral{r: '\n'}, nil
	case c == 'r':
		return escapedLiteral{r: '\r'}, nil
	case c == 'v':
		return escapedLiteral{r: '\v'}, nil
	case c == 'A':
		return &lookNode{look: lookStart}, nil
	case c == 'z':
		return &lookNode{look: lookEnd}, nil
	case c == 'b':
		if !p.eof() && p.peek() == '{' {
			return nil, p.errorAt(start, p.pos, msgSpecialWordUnsupported)
		}
		return &lookNode{look: lookWord}, nil
	case c == 'B':
		return &lookNode{look: lookNotWord}, nil
	case c == '<':
		return &lookNode{look: lookWordStart}, nil
	case c == '>':
		return &lookNode{look: lookWordEnd}, nil
	default:
		return nil, p.errorAt(start, p.pos, msgEscapeUnrecognized)
	}
}

// hex parses the digits of a `\x`, `\u` or `\U` escape. The two digit form
// stands for a raw byte, which may be outside the ASCII range.
func (p *parser) hex(start, digits int) (any, error) {
	if !p.eof() && p.peek() == '{' {
		return p.hexBrace(start)
	}

	var value rune
	for i := 0; i < digits; i++ {
		if p.eof() {
			return nil, p.errorAt(start, p.pos, msgEscapeUnexpectedEof)
		}

		digit := hexDigit(p.next())
		if digit < 0 {
			return nil, p.errorAt(p.pos-1, p.pos, msgEscapeHexInvalidDigit)
		}
		value = value*16 + rune(digit)
	}

	if digits == 2 {
		return escapedLiteral{r: value, b: byte(value), isByte: true}, nil
	}
	if !validScalar(value) {
		return nil, p.errorAt(start, p.pos, msgEscapeHexInvalid)
	}

	return escapedLiteral{r: value}, nil
}

func (p *parser) hexBrace(start int) (any, error) {
	p.next()

	var value rune
	var count int
	for !p.eof() && p.peek() != '}' {
		digit := hexDigit(p.next())
		if digit < 0 {
			return nil, p.errorAt(p.pos-1, p.pos, msgEscapeHexInvalidDigit)
		}
		value = value*16 + rune(digit)
		count++
	}

	if p.eof() {
		return nil, p.errorAt(start, p.pos, msgEscapeUnexpectedEof)
	}
	p.next()

	if count == 0 {
		return nil, p.errorAt(start, p.pos, msgEscapeHexEmpty)
	}
	if !validScalar(value) {
		return nil, p.errorAt(start, p.pos, msgEscapeHexInvalid)
	}

	return escapedLiteral{r: value}, nil
}

func hexDigit(c rune) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	default:
		return -1
	}
}

func validScalar(r rune) bool {
	return r >= 0 && r <= 0x10FFFF && !(r >= 0xD800 && r <= 0xDFFF)
}

// isMetaCharacter reports whether the character carries special meaning in an
// expression and so needs escaping to stand for itself.
func isMetaCharacter(c rune) bool {
	return strings.ContainsRune(`\.+*?()|[]{}^$#&-~`, c)
}

// isEscapeableCharacter reports whether the character may be escaped even
// though it carries no special meaning.
func isEscapeableCharacter(c rune) bool {
	if isMetaCharacter(c) {
		return true
	}
	if c > 0x7F {
		return false
	}

	switch {
	case c >= '0' && c <= '9', c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z':
		return false
	case c == '<', c == '>':
		return false
	default:
		return true
	}
}

// Escape returns the text with every meta character escaped, so that it
// matches itself.
func Escape(text string) string {
	var out strings.Builder
	out.Grow(len(text))

	for _, c := range text {
		if isMetaCharacter(c) {
			out.WriteByte('\\')
		}
		out.WriteRune(c)
	}

	return out.String()
}
