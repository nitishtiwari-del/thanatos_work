package sanitizer

import (
	"unicode"
)

// Given a string of CSS, cssTokens produces a string of normalized CSS with
// certain useful properties detailed below.
//   - All runs of white-space and comment tokens (including CDO and CDC) have
//     been replaced with a single space character.
//   - All strings are quoted and escapes are escaped according to the following
//     scheme:
//     NUL            \0
//     line feed      \a
//     vertical feed  \c
//     carriage return \d
//     double quote   \22
//     ampersand      \26
//     single quote   \27
//     left-angle     \3c
//     rt-angle       \3e
//     back slash     \\
//     all others     raw
//   - All url(...) tokens are quoted.
//   - All keywords, identifiers, and hex literals are lower-case and have
//     embedded escape sequences decoded.
//   - All brackets nest properly.
//   - Does not contain any case-insensitive variant of the sequences
//     <!--, -->, <![CDATA[, ]]>, or </style.
//   - All delimiters that can start longer tokens are followed by a space.
type cssTokens struct {
	normalizedCSS string
	brackets      cssBrackets
	tokenBreaks   []int
	tokenTypes    []cssTokenType
}

// start returns an iterator over the tokens.
func (t *cssTokens) start() *cssTokenIterator {
	return t.iterator()
}

func (t *cssTokens) iterator() *cssTokenIterator {
	return &cssTokenIterator{tokens: t, limit: len(t.tokenTypes)}
}

// lexCSS tokenizes css according to section 4 of
// http://dev.w3.org/csswg/css-syntax/
func lexCSS(css string) *cssTokens {
	lexer := newCSSLexer(css)
	lexer.lex()
	return lexer.build()
}

// A cssTokenIterator is a cursor into a list of tokens.
type cssTokenIterator struct {
	tokens     *cssTokens
	tokenIndex int
	limit      int
}

// hasNext reports whether another token follows.
func (it *cssTokenIterator) hasNext() bool {
	return it.hasToken()
}

// next returns the current token and advances past it.
func (it *cssTokenIterator) next() string {
	if !it.hasToken() {
		panic("css token iterator: no next token")
	}
	token := it.token()
	it.advance()
	return token
}

// spliceToEnd returns an iterator over the tokens between the current open
// bracket and its partner, and advances this iterator past both.  It returns nil
// when the current token has no partner.
func (it *cssTokenIterator) spliceToEnd() *cssTokenIterator {
	if !it.hasNext() {
		panic("css token iterator: no next token")
	}
	end := it.tokens.brackets.partner(it.tokenIndex)
	if end < 0 {
		return nil
	}
	between := &cssTokenIterator{tokens: it.tokens, limit: end}
	between.tokenIndex = it.tokenIndex + 1
	it.tokenIndex = end + 1
	return between
}

// tokenIndex returns the iterator's position.
func (it *cssTokenIterator) tokenIndexOf() int { return it.tokenIndex }

// startOffset returns the offset of the current token in the normalized CSS.
func (it *cssTokenIterator) startOffset() int {
	return it.tokens.tokenBreaks[it.tokenIndex]
}

// endOffset returns the offset just past the current token.
func (it *cssTokenIterator) endOffset() int {
	return it.tokens.tokenBreaks[it.tokenIndex+1]
}

// token returns the current token's text.
func (it *cssTokenIterator) token() string {
	return it.tokens.normalizedCSS[it.startOffset():it.endOffset()]
}

func (it *cssTokenIterator) hasToken() bool {
	return it.tokenIndex < it.limit
}

// hasTokenAfterSpace reports whether a non-space token follows, skipping the
// whitespace between.
func (it *cssTokenIterator) hasTokenAfterSpace() bool {
	for it.hasToken() {
		if it.typeOf() != cssWhitespace {
			return true
		}
		it.advance()
	}
	return false
}

// typeOf returns the type of the current token.
func (it *cssTokenIterator) typeOf() cssTokenType {
	return it.tokens.tokenTypes[it.tokenIndex]
}

// seek moves the iterator to the given token index.
func (it *cssTokenIterator) seek(newTokenIndex int) {
	it.tokenIndex = newTokenIndex
}

// advance moves past the current token.
func (it *cssTokenIterator) advance() {
	if !it.hasToken() {
		panic("css token iterator: no next token")
	}
	it.tokenIndex++
}

// backup moves back one token.
func (it *cssTokenIterator) backup() {
	if it.tokenIndex == 0 {
		panic("css token iterator: no previous token")
	}
	it.tokenIndex--
}

// A cssTokenType identifies the kind of a CSS token.
type cssTokenType int

const (
	// cssIdent is an identifier.
	cssIdent cssTokenType = iota
	// cssDotIdent is an identifier prefixed with a period.
	cssDotIdent
	// cssFunction is a function name and opening bracket.
	cssFunction
	// cssAt is an @<identifier> directive token.
	cssAt
	// cssHashID is a hash token that contains non-hex characters.
	cssHashID
	// cssHashUnrestricted is a hash token that could be a color literal.
	cssHashUnrestricted
	// cssString is a quoted string.
	cssString
	// cssURL is a URL of the form url("...").
	cssURL
	// cssDelim is a single character.
	cssDelim
	// cssNumber is a scalar numeric value.
	cssNumber
	// cssPercentage is a percentage.
	cssPercentage
	// cssDimension is a numeric value with a unit suffix.
	cssDimension
	// cssBadDimension is a numeric value with an unknown unit suffix.
	cssBadDimension
	// cssUnicodeRange is U+<hex-or-qmark>.
	cssUnicodeRange
	// cssMatch is include-match, dash-match, prefix-match, suffix-match,
	// substring-match.
	cssMatch
	// cssColumn is ||.
	cssColumn
	// cssWhitespace is a run of white-space, comment, CDO, and CDC tokens.
	cssWhitespace
	// cssColon is :.
	cssColon
	// cssSemicolon is ;.
	cssSemicolon
	// cssComma is ,.
	cssComma
	// cssLeftSquare is [.
	cssLeftSquare
	// cssRightSquare is ].
	cssRightSquare
	// cssLeftParen is (.
	cssLeftParen
	// cssRightParen is ).
	cssRightParen
	// cssLeftCurly is {.
	cssLeftCurly
	// cssRightCurly is }.
	cssRightCurly
)

var cssTokenTypeNames = [...]string{
	cssIdent: "IDENT", cssDotIdent: "DOT_IDENT", cssFunction: "FUNCTION",
	cssAt: "AT", cssHashID: "HASH_ID", cssHashUnrestricted: "HASH_UNRESTRICTED",
	cssString: "STRING", cssURL: "URL", cssDelim: "DELIM", cssNumber: "NUMBER",
	cssPercentage: "PERCENTAGE", cssDimension: "DIMENSION",
	cssBadDimension: "BAD_DIMENSION", cssUnicodeRange: "UNICODE_RANGE",
	cssMatch: "MATCH", cssColumn: "COLUMN", cssWhitespace: "WHITESPACE",
	cssColon: "COLON", cssSemicolon: "SEMICOLON", cssComma: "COMMA",
	cssLeftSquare: "LEFT_SQUARE", cssRightSquare: "RIGHT_SQUARE",
	cssLeftParen: "LEFT_PAREN", cssRightParen: "RIGHT_PAREN",
	cssLeftCurly: "LEFT_CURLY", cssRightCurly: "RIGHT_CURLY",
}

// String returns the token type's name, for the tests that report one.
func (t cssTokenType) String() string {
	if 0 <= int(t) && int(t) < len(cssTokenTypeNames) {
		return cssTokenTypeNames[t]
	}
	return "cssTokenType(" + itoa(int(t)) + ")"
}

// cssBrackets maps tokens to their partners.  A close bracket token like ( may
// have a partner token like ) if properly nested, and vice-versa.
type cssBrackets struct {
	// brackets holds, for each bracket token, two ints: the token index and the
	// index of its partner, or -1 for an open bracket that never closed.  The
	// array is sorted by the first element of each pair.
	brackets []int
}

// partner returns the index of the partner token, or -1 if it has none.
func (b cssBrackets) partner(tokenIndex int) int {
	bracketIndex := b.bracketIndexForToken(tokenIndex)
	if bracketIndex < 0 {
		return -1
	}
	return b.brackets[bracketIndex<<1+1]
}

func (b cssBrackets) bracketIndexForToken(target int) int {
	// Binary search by leftmost element of pair.
	left := 0
	right := len(b.brackets) >> 1
	for left < right {
		mid := left + (right-left)>>1
		value := b.brackets[mid<<1]
		if value == target {
			return mid
		}
		if value < target {
			left = mid + 1
		} else {
			right = mid
		}
	}
	return -1
}

// A cssLexer tokenizes a CSS string, building the normalized form and the token
// boundaries as it goes.
type cssLexer struct {
	// css is the input, one rune per element, so that positions count
	// characters as the original's code units did for the ASCII it inspects.
	css      []rune
	out      []rune
	pos      int
	cssLimit int

	tokenTypes       []cssTokenType
	tokenBreaks      []int
	tokenBreaksLimit int

	// brackets holds, for each bracket, 2 ints: the token index of the bracket
	// and the token index of its partner.  The array is sorted by the first int.
	// The second int is -1 when the bracket has not yet been closed.
	brackets      []int
	bracketsLimit int
	// open holds, for each bracket that has not been closed, 2 ints: its index
	// in brackets and the character of its close bracket.  This is a bracket
	// stack, so the array is sorted by the first int.
	open []int
	// openCounts holds, for each kind of close bracket, how many brackets on
	// open it would close, so that a close bracket with no open partner is
	// dropped without walking the stack.  Walking it made a run of unmatched
	// closes after a run of opens take time quadratic in the input.
	openCounts [3]int
}

func newCSSLexer(css string) *cssLexer {
	return &cssLexer{
		css:         []rune(css),
		tokenBreaks: make([]int, 0, 128),
		cssLimit:    len([]rune(css)),
	}
}

// bracketKind indexes openCounts for a close bracket character.
func cssBracketKind(closeBracket rune) int {
	switch closeBracket {
	case ')':
		return 0
	case ']':
		return 1
	case '}':
		return 2
	}
	panic("invalid close bracket " + string(closeBracket))
}

func (l *cssLexer) openBracket(bracketChar rune) cssTokenType {
	var close rune
	var kind cssTokenType
	switch bracketChar {
	case '(':
		close, kind = ')', cssLeftParen
	case '[':
		close, kind = ']', cssLeftSquare
	case '{':
		close, kind = '}', cssLeftCurly
	default:
		panic("invalid open bracket " + string(bracketChar))
	}
	l.open = append(l.open, l.bracketsLimit, int(close))
	l.openCounts[cssBracketKind(close)]++
	l.brackets = append(l.brackets, l.tokenBreaksLimit, -1)
	l.bracketsLimit += 2
	l.out = append(l.out, bracketChar)
	return kind
}

func (l *cssLexer) closeBracket(bracketChar rune) {
	if l.openCounts[cssBracketKind(bracketChar)] == 0 {
		// Drop an orphaned close bracket.
		l.breakOutput()
		return
	}
	// The count says a partner is on the stack, so this walk ends at it.  The
	// bound stays as a second line of defence: were the count ever to drift from
	// the stack, the bracket is dropped rather than the walk reading off the
	// bottom of the stack and throwing out of sanitize().
	openLimitAfterClose := len(l.open)
	for {
		if openLimitAfterClose == 0 {
			l.breakOutput()
			return
		}
		openLimitAfterClose -= 2
		if bracketChar == rune(l.open[openLimitAfterClose+1]) {
			break
		}
	}
	l.closeBrackets(openLimitAfterClose)
}

func (l *cssLexer) closeBrackets(openLimitAfterClose int) {
	closeTokenIndex := l.tokenBreaksLimit
	for len(l.open) > openLimitAfterClose {
		// Pop the stack.
		openLimit := len(l.open)
		closeBracket := rune(l.open[openLimit-1])
		openBracketIndex := l.open[openLimit-2]
		l.open = l.open[:openLimit-2]
		l.openCounts[cssBracketKind(closeBracket)]--
		openTokenIndex := l.brackets[openBracketIndex]
		// Update the open bracket to point to its partner.
		l.brackets[openBracketIndex+1] = closeTokenIndex
		// Emit the close bracket.
		l.brackets = append(l.brackets, closeTokenIndex, openTokenIndex)
		l.bracketsLimit += 2
		l.out = append(l.out, closeBracket)
		closeTokenIndex++
	}
}

func (l *cssLexer) build() *cssTokens {
	// Close any still open brackets.
	startOfCloseBrackets := len(l.out)
	l.closeBrackets(0)
	l.emitMergedTokens(startOfCloseBrackets, len(l.out))

	if l.tokenTypes == nil {
		return &cssTokens{}
	}
	bracketsTrunc := l.brackets[:l.bracketsLimit]

	// Strip any trailing space off, since it may have been inserted by a
	// breakOutput call anyway.
	cssEnd := len(l.out)
	if cssEnd > 0 && l.out[cssEnd-1] == ' ' {
		cssEnd--
		l.tokenBreaksLimit--
		l.tokenTypes = l.tokenTypes[:l.tokenBreaksLimit]
	}
	normalizedCSS := string(l.out[:cssEnd])

	// Store the last character on the tokenBreaksList to simplify finding the
	// end of a token.
	l.tokenBreaks = append(l.tokenBreaks, len(normalizedCSS))
	l.tokenBreaksLimit++

	return &cssTokens{
		normalizedCSS: normalizedCSS,
		brackets:      cssBrackets{brackets: bracketsTrunc},
		tokenBreaks:   l.tokenBreaks[:l.tokenBreaksLimit],
		tokenTypes:    l.tokenTypes,
	}
}

func (l *cssLexer) lex() {
	// Fast-track no content.
	l.consumeIgnorable()
	l.out = l.out[:0]
	if l.pos == l.cssLimit {
		return
	}

	l.tokenTypes = []cssTokenType{}

	for l.pos < l.cssLimit {
		// SPEC: 4. Tokenization
		// The output of the tokenization step is a stream of zero
		// or more of the following tokens: <ident>, <function>,
		// <at-keyword>, <hash>, <string>, <bad-string>, <url>,
		// <bad-url>, <delim>, <number>, <percentage>,
		// <dimension>, <unicode-range>, <include-match>,
		// <dash-match>, <prefix-match>, <suffix-match>,
		// <substring-match>, <column>, <whitespace>, <CDO>,
		// <CDC>, <colon>, <semicolon>, <comma>, <[>, <]>,
		// <(>, <)>, <{>, and and <}>.

		// IMPLEMENTS: 4.3 Consume a token
		ch := l.css[l.pos]
		startOfToken := l.pos
		startOfOutputToken := len(l.out)
		var kind cssTokenType
		switch ch {
		case '\t', '\n', '\f', '\r', ' ', 0xfeff:
			l.consumeIgnorable()
			kind = cssWhitespace
		case '/':
			var lookahead rune
			if l.pos+1 < l.cssLimit {
				lookahead = l.css[l.pos+1]
			}
			if lookahead == '/' || lookahead == '*' {
				l.consumeIgnorable()
				kind = cssWhitespace
			} else {
				l.consumeDelim(ch)
				kind = cssDelim
			}
		case '<':
			if l.consumeIgnorable() { // <!--
				kind = cssWhitespace
			} else {
				l.consumeDelim('<')
				kind = cssDelim
			}
		case '>':
			l.breakOutput()
			l.out = append(l.out, '>')
			kind = cssDelim
			l.pos++
		case '@':
			if l.consumeAtKeyword() {
				kind = cssAt
			} else {
				l.consumeDelim(ch)
				kind = cssDelim
			}
		case '#':
			l.out = append(l.out, '#')
			hashType, ok := l.consumeHash()
			if ok {
				kind = hashType
			} else {
				l.pos++
				l.out = append(l.out, ' ')
				kind = cssDelim
			}
		case '"', '\'':
			kind = l.consumeString()
		case 'U', 'u':
			// SPEC handle URL under "ident like token".
			if l.consumeUnicodeRange() {
				kind = cssUnicodeRange
			} else {
				kind = l.consumeIdentOrURLOrFunction()
			}
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			kind = l.consumeNumberOrPercentageOrDimension()
		case '+', '-', '.':
			var lookahead rune
			if l.pos+1 < l.cssLimit {
				lookahead = l.css[l.pos+1]
			}
			if isCSSDecimal(lookahead) ||
				(lookahead == '.' && l.pos+2 < l.cssLimit &&
					isCSSDecimal(l.css[l.pos+2])) {
				kind = l.consumeNumberOrPercentageOrDimension()
			} else if ch == '+' {
				l.consumeDelim(ch)
				kind = cssDelim
			} else if ch == '-' {
				if l.consumeIgnorable() { // -->
					kind = cssWhitespace
				} else {
					identType, ok := l.consumeIdentOrURLOrFunctionOK()
					if !ok {
						l.breakOutput()
						l.consumeDelim(ch)
						kind = cssDelim
					} else {
						kind = identType
					}
				}
			} else if isCSSIdentPart(lookahead) {
				// treat ".<IDENT>" as one token.
				l.out = append(l.out, '.')
				l.pos++
				l.consumeIdent(false)
				if l.pos != startOfToken+1 {
					kind = cssDotIdent
					if l.pos < l.cssLimit {
						next := l.css[l.pos]
						if next == '(' {
							// A dotted identifier followed by a parenthesis is
							// ambiguously a function.
							l.out = append(l.out, ' ')
						}
					}
				} else {
					kind = cssDelim
					l.out = append(l.out, ' ')
				}
			} else {
				l.consumeDelim('.')
				kind = cssDelim
			}
		case ':':
			l.consumeDelim(ch)
			kind = cssColon
		case ';':
			l.consumeDelim(ch)
			kind = cssSemicolon
		case ',':
			l.consumeDelim(ch)
			kind = cssComma
		case '[', '(', '{':
			kind = l.openBracket(ch)
			l.pos++
		case '}', ')', ']':
			l.closeBracket(ch)
			l.pos++
			// Use DELIM so that a later loop will split output into multiple
			// tokens since we may have inserted missing close brackets for
			// unclosed open brackets already on the stack.
			kind = cssDelim
		case '~', '|', '^', '$', '*':
			var lookahead rune
			if l.pos+1 < l.cssLimit {
				lookahead = l.css[l.pos+1]
			}
			if lookahead == '=' {
				l.consumeMatch(ch)
				kind = cssMatch
			} else if ch == '|' && lookahead == '|' {
				l.consumeColumn()
				kind = cssColumn
			} else {
				l.consumeDelim(ch)
				kind = cssDelim
			}
		case '_':
			identType, ok := l.consumeIdentOrURLOrFunctionOK()
			if ok {
				kind = identType
			} else {
				l.pos++ // drop
				l.breakOutput()
				kind = cssWhitespace
			}
		case '\\':
			// Optimistically parse as an ident.
			identType, ok := l.consumeIdentOrURLOrFunctionOK()
			if !ok {
				l.pos++ // drop
				l.breakOutput()
				kind = cssWhitespace
			} else {
				kind = identType
			}
		default:
			chlower := ch | 32
			if 'a' <= chlower && chlower <= 'z' || ch >= 0x80 {
				identType, ok := l.consumeIdentOrURLOrFunctionOK()
				if ok {
					kind = identType
				} else { // Occurs on undefined-codepoints.
					l.pos++
					l.breakOutput()
					kind = cssWhitespace
				}
			} else if ch > 0x20 {
				l.consumeDelim(ch)
				kind = cssDelim
			} else { // Ignore.
				l.consumeIgnorable()
				kind = cssWhitespace
			}
		}
		// Make progress even in the face of errors above.
		if l.pos == startOfToken {
			kind = cssWhitespace
			l.breakOutput()
			l.pos++
		}
		endOfOutputToken := len(l.out)
		if endOfOutputToken > startOfOutputToken {
			if kind == cssDelim {
				l.emitMergedTokens(startOfOutputToken, endOfOutputToken)
			} else {
				if kind != cssWhitespace && l.out[startOfOutputToken] == ' ' {
					l.emitToken(cssWhitespace, startOfOutputToken)
					startOfOutputToken++
				}
				l.emitToken(kind, startOfOutputToken)
				// Token emitters can emit a space after a token to avoid possible
				// merges with following tokens.
				if kind != cssWhitespace {
					outLen := len(l.out)
					if startOfOutputToken+1 < outLen && l.out[outLen-1] == ' ' {
						l.emitToken(cssWhitespace, outLen-1)
					}
				}
			}
		}
	}
}

// emitMergedTokens handles breakOutput and merging of output tokens.
func (l *cssLexer) emitMergedTokens(start, end int) {
	for e := start; e < end; e++ {
		var delimType cssTokenType
		switch l.out[e] {
		case ' ':
			delimType = cssWhitespace
		case '}':
			delimType = cssRightCurly
		case ')':
			delimType = cssRightParen
		case ']':
			delimType = cssRightSquare
		default:
			delimType = cssDelim
		}
		l.emitToken(delimType, e)
	}
}

func (l *cssLexer) emitToken(kind cssTokenType, startOfOutputToken int) {
	if l.tokenBreaksLimit == 0 ||
		l.tokenBreaks[l.tokenBreaksLimit-1] != startOfOutputToken {
		l.tokenBreaks = append(l.tokenBreaks, startOfOutputToken)
		l.tokenBreaksLimit++
		l.tokenTypes = append(l.tokenTypes, kind)
	}
}

func (l *cssLexer) consumeDelim(ch rune) {
	l.out = append(l.out, ch)
	switch ch {
	// Prevent token merging.
	case '~', '|', '^', '$', '\\', '.', '+', '-', '@', '/', '<':
		l.out = append(l.out, ' ')
	}
	l.pos++
}

func (l *cssLexer) consumeIgnorable() bool {
	posBefore := l.pos
	for l.pos < l.cssLimit {
		ch := l.css[l.pos]
		if ch <= 0x20 ||
			// Treat a BOM as white-space so that it is ignored at the beginning
			// of a file.
			ch == 0xfeff {
			l.pos++
		} else if l.pos+1 == l.cssLimit {
			break
		} else if ch == '/' {
			next := l.css[l.pos+1]
			if next == '*' {
				l.pos += 2
				for l.pos < l.cssLimit {
					ast := -1
					for i := l.pos; i < l.cssLimit; i++ {
						if l.css[i] == '*' {
							ast = i
							break
						}
					}
					if ast < 0 {
						l.pos = l.cssLimit // Unclosed /* comment */
						break
					}
					// Advance over a run of '*'s.
					l.pos = ast + 1
					for l.pos < l.cssLimit && l.css[l.pos] == '*' {
						l.pos++
					}
					if l.pos < l.cssLimit && l.css[l.pos] == '/' {
						l.pos++
						break
					}
				}
			} else if next == '/' { // Non-standard but widely supported
				for l.pos++; l.pos < l.cssLimit; l.pos++ {
					if isCSSLineTerminator(l.css[l.pos]) {
						break
					}
				}
			} else {
				break
			}
		} else if ch == '<' {
			if l.pos+3 < l.cssLimit &&
				'!' == l.css[l.pos+1] &&
				'-' == l.css[l.pos+2] &&
				'-' == l.css[l.pos+3] {
				l.pos += 4
			} else {
				break
			}
		} else if ch == '-' {
			if l.pos+2 < l.cssLimit &&
				'-' == l.css[l.pos+1] &&
				'>' == l.css[l.pos+2] {
				l.pos += 3
			} else {
				break
			}
		} else {
			break
		}
	}
	if l.pos == posBefore {
		return false
	}
	l.breakOutput()
	return true
}

func (l *cssLexer) breakOutput() {
	last := len(l.out) - 1
	if last >= 0 && l.out[last] != ' ' {
		l.out = append(l.out, ' ')
	}
}

func (l *cssLexer) consumeColumn() {
	l.pos += 2
	l.out = append(l.out, '|', '|')
}

func (l *cssLexer) consumeMatch(ch rune) {
	l.pos += 2
	l.out = append(l.out, ch, '=')
}

func (l *cssLexer) consumeIdent(allowFirstDigit bool) {
	var last rune = -1
	nCodepoints := 0
	sbAtStart := len(l.out)
	posAtStart := l.pos
	for l.pos < l.cssLimit {
		posBefore := l.pos

		decoded := l.readCodepoint()
		if decoded == '\\' {
			decoded = l.consumeAndDecodeEscapeSequence()
		} else {
			l.pos++
		}

		if decoded >= 0 && isCSSIdentPart(decoded) {
			if !allowFirstDigit && nCodepoints < 2 &&
				'0' <= decoded && decoded <= '9' {
				// Don't allow encoded identifiers that look like numeric tokens
				// like \-1 or ones that start with an encoded decimal digit.
				if last == '-' || last == -1 {
					l.pos = posAtStart
					l.out = l.out[:sbAtStart]
					return
				}
			}
			l.out = append(l.out, decoded)
			last = decoded
			nCodepoints++
		} else {
			l.pos = posBefore
			return
		}
	}
}

func (l *cssLexer) consumeAtKeyword() bool {
	if l.css[l.pos] != '@' {
		panic("expected @")
	}
	bufferLengthBeforeWrite := len(l.out)
	l.out = append(l.out, '@')
	l.pos++
	posBeforeKeyword := l.pos
	l.consumeIdent(false)
	if l.pos == posBeforeKeyword {
		l.pos--                                 // back up over '@'
		l.out = l.out[:bufferLengthBeforeWrite] // Unwrite the '@'
		return false
	}
	return true
}

// consumeAndDecodeEscapeSequence consumes a backslash escape at pos, returning
// the code point it names, or -1 if the escape is not one.
func (l *cssLexer) consumeAndDecodeEscapeSequence() rune {
	if l.css[l.pos] != '\\' {
		panic("expected backslash")
	}
	if l.pos+1 >= l.cssLimit {
		return -1
	}
	esc := l.css[l.pos+1]
	if isCSSLineTerminator(esc) {
		return -1
	}
	escLower := esc | 32
	if ('0' <= esc && esc <= '9') || ('a' <= escLower && escLower <= 'f') {
		hexValue := 0
		hexStart := l.pos + 1
		hexLimit := minInt(l.pos+7, l.cssLimit)
		hexEnd := hexStart
		for {
			if esc <= '9' {
				hexValue = hexValue<<4 | int(esc-'0')
			} else {
				hexValue = hexValue<<4 | int(escLower-('a'-10))
			}
			hexEnd++
			if hexEnd == hexLimit {
				break
			}
			esc = l.css[hexEnd]
			escLower = esc | 32
			if !(('0' <= esc && esc <= '9') || ('a' <= escLower && escLower <= 'f')) {
				break
			}
		}
		if !isDefinedCodePoint(hexValue) {
			hexValue = 0xfffd
		}
		l.pos = hexEnd
		if l.pos < l.cssLimit {
			// A sequence of hex digits can be followed by a space so that
			// code-point U+A followed by the letter 'b' can be rendered as
			// "\a b" since "\ab" specifies the single code-point U+AB.
			next := l.css[l.pos]
			if next == ' ' || next == '\t' || isCSSLineTerminator(next) {
				l.pos++
			}
		}
		// A CSS escape can name a surrogate, which Go strings cannot hold.  The
		// original keeps it and the HTML encoder later elides it; the replacement
		// character is also an identifier part, so token boundaries are the same.
		if hexValue >= 0xd800 && hexValue <= 0xdfff {
			return 0xfffd
		}
		return rune(hexValue)
	}
	l.pos += 2
	return esc
}

// hexEncodedBitmask is the set of code points after which an escape that ends
// in a hex digit needs a space before a following hex digit.
const hexEncodedBitmask = 1<<0 | cssLineTerminatorBitmask |
	1<<'"' | 1<<'\'' | 1<<'&' | 1<<'<' | 1<<'>'

func isHexEncoded(codepoint int) bool {
	return 0 <= codepoint && codepoint < 63 &&
		0 != 1<<uint(codepoint)&hexEncodedBitmask
}

func (l *cssLexer) encodeCharOntoOutput(codepoint, last rune) {
	switch codepoint {
	case '\\':
		l.out = append(l.out, '\\', '\\')
	case 0:
		l.out = append(l.out, '\\', '0')
	case '\n':
		l.out = append(l.out, '\\', 'a')
	case '\f':
		l.out = append(l.out, '\\', 'c')
	case '\r':
		l.out = append(l.out, '\\', 'd')
	case '"':
		l.out = append(l.out, '\\', '2', '2')
	case '&':
		l.out = append(l.out, '\\', '2', '6')
	case '\'':
		l.out = append(l.out, '\\', '2', '7')
	case '<':
		l.out = append(l.out, '\\', '3', 'c')
	case '>':
		l.out = append(l.out, '\\', '3', 'e')
	// The set of escapes above that end with a hex digit must appear in
	// hexEncodedBitmask.
	case '-':
		l.out = append(l.out, '-')
	default:
		// We need to put a space after a trailing hex digit if the next encoded
		// character on the output would be another hex digit or a space
		// character.  The other space characters are handled above.
		if isHexEncoded(int(last)) &&
			(codepoint == ' ' || codepoint == '\t' ||
				('0' <= codepoint && codepoint <= '9') ||
				('a' <= (codepoint|32) && (codepoint|32) <= 'f')) {
			l.out = append(l.out, ' ')
		}
		l.out = append(l.out, rune(codepoint))
	}
}

func (l *cssLexer) consumeNumberOrPercentageOrDimension() cssTokenType {
	isZero := true
	intStart := l.pos
	if intStart < l.cssLimit {
		ch := l.css[intStart]
		if ch == '-' || ch == '+' {
			intStart++
		}
	}
	// Find the integer part after any sign.
	intEnd := intStart
	for ; intEnd < l.cssLimit; intEnd++ {
		ch := l.css[intEnd]
		if !('0' <= ch && ch <= '9') {
			break
		}
		if ch != '0' {
			isZero = false
		}
	}
	// Find a fraction like ".5" or ".".
	fractionStart := intEnd
	fractionEnd := fractionStart
	if fractionEnd < l.cssLimit && '.' == l.css[fractionEnd] {
		fractionEnd++
		for ; fractionEnd < l.cssLimit; fractionEnd++ {
			ch := l.css[fractionEnd]
			if !('0' <= ch && ch <= '9') {
				break
			}
			if ch != '0' {
				isZero = false
			}
		}
	}
	exponentStart := fractionEnd
	exponentIntStart := exponentStart
	exponentEnd := exponentStart
	isExponentZero := true
	if exponentStart < l.cssLimit && 'e' == l.css[exponentStart]|32 {
		// 'e' and 'e' in "5e-f" for a dimension.
		exponentEnd = exponentStart + 1
		if exponentEnd < l.cssLimit {
			ch := l.css[exponentEnd]
			if ch == '+' || ch == '-' {
				exponentEnd++
			}
		}
		exponentIntStart = exponentEnd
		for ; exponentEnd < l.cssLimit; exponentEnd++ {
			ch := l.css[exponentEnd]
			if !('0' <= ch && ch <= '9') {
				break
			}
			if ch != '0' {
				isExponentZero = false
			}
		}
		// Since
		//    dimension := <number> <ident>
		// the below are technically valid dimensions even though they appear
		// to have incomplete exponents:
		//    5e
		//    5ex
		//    5e-
		if exponentEnd == exponentIntStart { // Incomplete exponent.
			exponentIntStart, exponentEnd = exponentStart, exponentStart
			isExponentZero = true
		}
	}

	unitStart := exponentEnd
	// Skip over space between number and unit.
	// Many user-agents allow "5 ex" instead of "5ex".
	for unitStart < l.cssLimit {
		ch := l.css[unitStart]
		if ch == ' ' || isCSSLineTerminator(ch) {
			unitStart++
		} else {
			break
		}
	}

	if len(l.out) != 0 && isCSSIdentPart(l.out[len(l.out)-1]) {
		l.out = append(l.out, ' ')
	}
	// Normalize the number onto the buffer.  We will normalize and unit later.
	// Skip the sign if it is positive.
	if intStart != l.pos && '-' == l.css[l.pos] && !isZero {
		l.out = append(l.out, '-')
	}
	if isZero {
		l.out = append(l.out, '0')
	} else {
		// Strip leading zeroes from the integer and exponent and trailing zeroes
		// from the fraction.
		for intStart < intEnd && l.css[intStart] == '0' {
			intStart++
		}
		for fractionEnd > fractionStart && l.css[fractionEnd-1] == '0' {
			fractionEnd--
		}
		if intStart == intEnd {
			l.out = append(l.out, '0') // .5 -> 0.5
		} else {
			l.out = append(l.out, l.css[intStart:intEnd]...)
		}
		if fractionEnd > fractionStart+1 { // 5. -> 5; 5.0 -> 5
			l.out = append(l.out, l.css[fractionStart:fractionEnd]...)
		}
		if !isExponentZero {
			l.out = append(l.out, 'e')
			// 1e+1 -> 1e1
			if '-' == l.css[exponentIntStart-1] {
				l.out = append(l.out, '-')
			}
			for exponentIntStart < exponentEnd && l.css[exponentIntStart] == '0' {
				exponentIntStart++
			}
			l.out = append(l.out, l.css[exponentIntStart:exponentEnd]...)
		}
	}

	var unitEnd int
	var kind cssTokenType
	if unitStart < l.cssLimit && '%' == l.css[unitStart] {
		unitEnd = unitStart + 1
		kind = cssPercentage
		l.out = append(l.out, '%')
	} else {
		// The grammar says that any identifier following a number is a unit.
		bufferBeforeUnit := len(l.out)
		l.pos = unitStart
		l.consumeIdent(false)
		bufferAfterUnit := len(l.out)
		knownUnit := isWellKnownUnitRange(l.out, bufferBeforeUnit, bufferAfterUnit)
		if unitStart == exponentEnd || knownUnit { // No intervening space
			unitEnd = l.pos
			// 3IN -> 3in
			for i := bufferBeforeUnit; i < bufferAfterUnit; i++ {
				if ch := l.out[i]; 'A' <= ch && ch <= 'Z' {
					l.out[i] = ch | 32
				}
			}
		} else {
			unitEnd, unitStart = exponentEnd, exponentEnd
			l.out = l.out[:bufferBeforeUnit]
		}
		switch {
		case unitStart == unitEnd:
			kind = cssNumber
		case knownUnit:
			kind = cssDimension
		default:
			kind = cssBadDimension
		}
	}
	l.pos = unitEnd
	if kind != cssPercentage && l.pos < l.cssLimit && l.css[l.pos] == '.' {
		l.out = append(l.out, ' ')
	}
	return kind
}

func (l *cssLexer) consumeString() cssTokenType {
	delim := l.css[l.pos]
	if delim != '"' && delim != '\'' {
		panic("expected a quote")
	}
	l.pos++
	startOfStringOnOutput := len(l.out)
	l.out = append(l.out, '\'')
	var last rune = -1
	closed := false
	for l.pos < l.cssLimit {
		ch := l.css[l.pos]
		if ch == delim {
			l.pos++
			closed = true
			break
		}
		if isCSSLineTerminator(ch) {
			break
		}
		decoded := ch
		if ch == '\\' {
			if l.pos+1 < l.cssLimit && isCSSLineTerminator(l.css[l.pos+1]) {
				// consume it but generate no tokens.
				// Lookahead to treat a \r\n sequence as one line-terminator.
				if l.pos+2 < l.cssLimit &&
					l.css[l.pos+1] == '\r' && l.css[l.pos+2] == '\n' {
					l.pos += 3
				} else {
					l.pos += 2
				}
				continue
			}
			decoded = l.consumeAndDecodeEscapeSequence()
			if decoded < 0 {
				break
			}
		} else {
			l.pos++
		}
		l.encodeCharOntoOutput(decoded, last)
		last = decoded
	}
	if closed {
		l.out = append(l.out, '\'')
		return cssString
	}
	// Drop <bad-string>s
	l.out = l.out[:startOfStringOnOutput]
	l.breakOutput()
	return cssWhitespace
}

func (l *cssLexer) consumeHash() (cssTokenType, bool) {
	if l.css[l.pos] != '#' {
		panic("expected #")
	}
	l.pos++
	beforeIdent := l.pos
	l.consumeIdent(true)
	if l.pos == beforeIdent {
		l.pos = beforeIdent - 1
		return 0, false
	}
	for i := beforeIdent; i < l.pos; i++ {
		chLower := l.css[i] | 32
		if !(('0' <= chLower && chLower <= '9') || ('a' <= chLower && chLower <= 'f')) {
			return cssHashID, true
		}
	}
	return cssHashUnrestricted, true
}

func (l *cssLexer) consumeUnicodeRange() bool {
	if !(l.pos < l.cssLimit && l.css[l.pos]|32 == 'u') {
		panic("expected u")
	}

	start := l.pos
	startOfOutput := len(l.out)
	l.pos++
	ok := false
	if l.pos == l.cssLimit || l.css[l.pos] != '+' {
		l.pos = start
		l.out = l.out[:startOfOutput]
		return false
	}
	l.pos++
	l.out = append(l.out, 'U', '+')
	numStartDigits := 0
	for l.pos < l.cssLimit && numStartDigits < 6 {
		chLower := l.css[l.pos] | 32
		if ('0' <= chLower && chLower <= '9') || ('a' <= chLower && chLower <= 'f') {
			l.out = append(l.out, chLower)
			numStartDigits++
			l.pos++
		} else {
			break
		}
	}
	if numStartDigits == 0 {
		l.pos = start
		l.out = l.out[:startOfOutput]
		return false
	}
	hasQmark := false
	for l.pos < l.cssLimit && numStartDigits < 6 && l.css[l.pos] == '?' {
		hasQmark = true
		l.out = append(l.out, '?')
		numStartDigits++
		l.pos++
	}
	if numStartDigits == 0 {
		l.pos = start
		l.out = l.out[:startOfOutput]
		return false
	}
	if l.pos < l.cssLimit && l.css[l.pos] == '-' {
		if !hasQmark {
			// Look for end of range.
			l.pos++
			startOfDash := len(l.out)
			l.out = append(l.out, '-')
			numEndDigits := 0
			for l.pos < l.cssLimit && numEndDigits < 6 {
				chLower := l.css[l.pos] | 32
				if ('0' <= chLower && chLower <= '9') ||
					('a' <= chLower && chLower <= 'f') {
					numEndDigits++
					l.pos++
					l.out = append(l.out, chLower)
				} else {
					break
				}
			}
			if numEndDigits == 0 {
				// Not a range after all.  Back up over the '-' so it is lexed as
				// its own token, and drop it from the output as well, so that it
				// is not emitted twice.  Emitting it as part of the range meant
				// "U+a-x" normalized to "U+a- -x", which is not idempotent
				// (issue #245).  A trailing space keeps the range from merging
				// with whatever follows.
				l.pos--
				l.out = l.out[:startOfDash]
				l.out = append(l.out, ' ')
			}
		} else {
			l.out = append(l.out, ' ')
		}
	}
	ok = true
	if !ok {
		l.pos = start
		l.out = l.out[:startOfOutput]
	}
	return ok
}

// consumeIdentOrURLOrFunction consumes an identifier, url(...) token or function
// name, returning the token type.
func (l *cssLexer) consumeIdentOrURLOrFunction() cssTokenType {
	kind, _ := l.consumeIdentOrURLOrFunctionOK()
	return kind
}

func (l *cssLexer) consumeIdentOrURLOrFunctionOK() (cssTokenType, bool) {
	bufferStart := len(l.out)
	posBefore := l.pos
	l.consumeIdent(false)
	if l.pos == posBefore {
		return 0, false
	}
	parenAfter := l.pos < l.cssLimit && l.css[l.pos] == '('
	if len(l.out)-bufferStart == 3 &&
		'u' == l.out[bufferStart]|32 &&
		'r' == l.out[bufferStart+1]|32 &&
		'l' == l.out[bufferStart+2]|32 {
		if parenAfter && l.consumeURLValue() {
			l.out[bufferStart] = 'u'
			l.out[bufferStart+1] = 'r'
			l.out[bufferStart+2] = 'l'
			return cssURL, true
		}
		l.out = l.out[:bufferStart]
		l.breakOutput()
		return cssWhitespace, true
	} else if parenAfter {
		l.openBracket('(')
		l.pos++
		return cssFunction, true
	} else {
		if l.pos+1 < l.cssLimit && '.' == l.css[l.pos] {
			// Prevent merging of ident and number as in
			//     border:solid.1cm black
			// when .1 is rewritten to 0.1 becoming
			//     border:solid0.1cm black
			next := l.css[l.pos+1]
			if '0' <= next && next <= '9' {
				l.out = append(l.out, ' ')
			}
		}
		return cssIdent, true
	}
}

func (l *cssLexer) consumeURLValue() bool {
	if l.pos == l.cssLimit || l.css[l.pos] != '(' {
		return false
	}
	l.pos++
	// skip space.
	for ; l.pos < l.cssLimit; l.pos++ {
		ch := l.css[l.pos]
		if ch != ' ' && !isCSSLineTerminator(ch) {
			break
		}
	}
	// Find the value.
	var delim rune
	if l.pos < l.cssLimit {
		ch := l.css[l.pos]
		if ch == '"' || ch == '\'' {
			delim = ch
			l.pos++
		} else {
			delim = 0
		}
	} else {
		return false
	}
	l.out = append(l.out, '(', '\'')
	for l.pos < l.cssLimit {
		decoded := l.readCodepoint()
		if delim != 0 {
			if decoded == delim {
				l.pos++
				break
			}
		} else if decoded <= ' ' || decoded == ')' {
			break
		}
		if decoded == '\\' {
			decoded = l.consumeAndDecodeEscapeSequence()
			if decoded < 0 {
				return false
			}
		} else {
			l.pos++
		}
		// Any character not in the RFC 3986 safe set is %-encoded.
		switch {
		case int(decoded) < len(cssURLSafe) && cssURLSafe[decoded]:
			l.out = append(l.out, rune(decoded))
		case decoded < 0x80:
			l.out = append(l.out, '%', rune(cssHexDigits[decoded>>4&0xf]), rune(cssHexDigits[decoded&0xf]))
		case decoded < 0x800:
			octet0 := 0xc0 | decoded>>6&0x1f
			octet1 := 0x80 | decoded&0x3f
			l.out = append(l.out, '%', rune(cssHexDigits[octet0>>4&0xf]), rune(cssHexDigits[octet0&0xf]),
				'%', rune(cssHexDigits[octet1>>4&0xf]), rune(cssHexDigits[octet1&0xf]))
		case decoded < 0x10000:
			octet0 := 0xe0 | decoded>>12&0xf
			octet1 := 0x80 | decoded>>6&0x3f
			octet2 := 0x80 | decoded&0x3f
			l.out = append(l.out, '%', rune(cssHexDigits[octet0>>4&0xf]), rune(cssHexDigits[octet0&0xf]),
				'%', rune(cssHexDigits[octet1>>4&0xf]), rune(cssHexDigits[octet1&0xf]),
				'%', rune(cssHexDigits[octet2>>4&0xf]), rune(cssHexDigits[octet2&0xf]))
		default:
			octet0 := 0xf0 | decoded>>18&0x7
			octet1 := 0x80 | decoded>>12&0x3f
			octet2 := 0x80 | decoded>>6&0x3f
			octet3 := 0x80 | decoded&0x3f
			l.out = append(l.out, '%', rune(cssHexDigits[octet0>>4&0xf]), rune(cssHexDigits[octet0&0xf]),
				'%', rune(cssHexDigits[octet1>>4&0xf]), rune(cssHexDigits[octet1&0xf]),
				'%', rune(cssHexDigits[octet2>>4&0xf]), rune(cssHexDigits[octet2&0xf]),
				'%', rune(cssHexDigits[octet3>>4&0xf]), rune(cssHexDigits[octet3&0xf]))
		}
	}

	// skip space.
	for ; l.pos < l.cssLimit; l.pos++ {
		ch := l.css[l.pos]
		if ch != ' ' && !isCSSLineTerminator(ch) {
			break
		}
	}
	if l.pos < l.cssLimit && l.css[l.pos] == ')' {
		l.pos++
	} else {
		// broken-url
	}
	l.out = append(l.out, '\'', ')')
	return true
}

// readCodepoint returns the code point at pos, without advancing.
func (l *cssLexer) readCodepoint() rune {
	return l.css[l.pos]
}

// isCSSIdentPart reports whether a code point can be part of a CSS identifier.
func isCSSIdentPart(cp rune) bool {
	if cp < 0 {
		return false
	}
	if cp < 0x80 {
		return cssIdentPartASCII[cp]
	}
	return isDefinedCodePoint(int(cp)) && cp != 0xfeff
}

func isCSSDecimal(ch rune) bool {
	return '0' <= ch && ch <= '9'
}

var cssIdentPartASCII = func() [0x80]bool {
	var ascii [0x80]bool
	for i := '0'; i <= '9'; i++ {
		ascii[i] = true
	}
	for i := 'A'; i <= 'Z'; i++ {
		ascii[i] = true
	}
	for i := 'a'; i <= 'z'; i++ {
		ascii[i] = true
	}
	ascii['_'] = true
	ascii['-'] = true
	return ascii
}()

const cssLineTerminatorBitmask = 1<<'\n' | 1<<'\r' | 1<<'\f'

func isCSSLineTerminator(ch rune) bool {
	return ch < 0x20 && 0 != cssLineTerminatorBitmask&(1<<uint(ch))
}

// isDefinedCodePoint reports whether the code point has an assigned entry in
// the Unicode tables, as the original's Character.isDefined did.  Surrogate
// code points are defined, and unassigned and noncharacter code points are not.
func isDefinedCodePoint(cp int) bool {
	if cp < 0 || cp > 0x10FFFF {
		return false
	}
	r := rune(cp)
	return unicodeIsGraphic(r) ||
		unicode.In(r, unicode.Cc, unicode.Cf, unicode.Co, unicode.Cs, unicode.Zl, unicode.Zp)
}

// unicodeIsGraphic reports whether the character is printable, as the original's
// Character.isGraphic did for the characters a CSS identifier may hold.
func unicodeIsGraphic(r rune) bool {
	return unicode.IsGraphic(r)
}

// unicodeIsLetter reports whether the character is a letter.
func unicodeIsLetter(r rune) bool {
	return unicode.IsLetter(r)
}

// unicodeIsDigit reports whether the character is a digit.
func unicodeIsDigit(r rune) bool {
	return unicode.IsDigit(r)
}

// The kinds of CSS unit the lexer recognizes, which is what makes a dimension
// known rather than bad.
const (
	cssLengthUnitType = iota
	cssAngleUnitType
	cssTimeUnitType
	cssFrequencyUnitType
	cssResolutionUnitType
)

// cssUnitTrie holds the units of
// http://dev.w3.org/csswg/css-values/#lengths and
// http://dev.w3.org/csswg/css-values/#other-units
var cssUnitTrie = newTrie(map[string]int{
	"em": cssLengthUnitType,
	"ex": cssLengthUnitType,
	// Width of zero character
	"ch": cssLengthUnitType,
	// Root element font-size
	"rem":  cssLengthUnitType,
	"vh":   cssLengthUnitType,
	"vw":   cssLengthUnitType,
	"vmin": cssLengthUnitType,
	"vmax": cssLengthUnitType,
	// Grid track flex factor.  Only meaningful in grid-template-* values, which
	// are not in DEFAULT, but the lexer has to recognize the unit for a policy
	// that opts into grid to see "1fr" at all.
	"fr":   cssLengthUnitType,
	"px":   cssLengthUnitType,
	"mm":   cssLengthUnitType,
	"cm":   cssLengthUnitType,
	"in":   cssLengthUnitType,
	"pt":   cssLengthUnitType,
	"pc":   cssLengthUnitType,
	"deg":  cssAngleUnitType,
	"rad":  cssAngleUnitType,
	"grad": cssAngleUnitType,
	"turn": cssAngleUnitType,
	"s":    cssTimeUnitType,
	"ms":   cssTimeUnitType,
	"hz":   cssFrequencyUnitType,
	"khz":  cssFrequencyUnitType,
	"dpi":  cssResolutionUnitType,
	"dpcm": cssResolutionUnitType,
	"dppx": cssResolutionUnitType,
})

// isWellKnownUnitRange reports whether s[start:end] is a well known CSS unit.
func isWellKnownUnitRange(s []rune, start, end int) bool {
	if start == end {
		return false
	}
	t := cssUnitTrie
	for i := start; i < end; i++ {
		ch := s[i]
		if 'A' <= ch && ch <= 'Z' {
			ch |= 32
		}
		t = t.lookupChar(ch)
		if t == nil {
			return false
		}
	}
	return t.isTerminal()
}

// isWellKnownUnit reports whether s is a well known CSS unit.
func isWellKnownUnit(s string) bool {
	return isWellKnownUnitRange([]rune(s), 0, len([]rune(s)))
}

// cssURLSafe holds the RFC 3986 characters that a url(...) token may contain
// without being percent-encoded.
var cssURLSafe = func() [128]bool {
	var safe [128]bool
	// From RFC 3986
	// unreserved  = ALPHA / DIGIT / "-" / "." / "_" / "~"
	for i := 'A'; i <= 'Z'; i++ {
		safe[i] = true
	}
	for i := 'a'; i <= 'z'; i++ {
		safe[i] = true
	}
	for i := '0'; i <= '9'; i++ {
		safe[i] = true
	}
	safe['-'] = true
	safe['.'] = true
	safe['_'] = true
	safe['~'] = true
	// gen-delims  = ":" / "/" / "?" / "#" / "[" / "]" / "@"
	safe[':'] = true
	safe['/'] = true
	safe['?'] = true
	safe['#'] = true
	safe['['] = true
	safe[']'] = true
	safe['@'] = true
	// sub-delims  = "!" / "$" / "&" / "'" / "(" / ")"
	//             / "*" / "+" / "," / ";" / "="
	safe['!'] = true
	safe['$'] = true
	safe['&'] = true
	// Only used in obsolete mark rule and special in unquoted URLs or comment
	// delimiters.
	// safe['\''] = true
	// safe['('] = true
	// safe[')'] = true
	// safe['*'] = true
	safe['+'] = true
	safe[','] = true
	safe[';'] = true
	safe['='] = true
	// % is used to encode unsafe octets.
	safe['%'] = true
	return safe
}()

const cssHexDigits = "0123456789abcdef"

// cssTokensString returns the normalized CSS, for the tests that report one.
func (t *cssTokens) cssTokensString() string {
	return t.normalizedCSS
}

// allTokens returns every token, for the tests that walk one.
func (t *cssTokens) allTokens() []string {
	it := t.iterator()
	var tokens []string
	for it.hasTokenAfterSpace() {
		tokens = append(tokens, it.token())
		it.advance()
	}
	return tokens
}

// bracketsOf returns the token indices of each bracket pair, for the tests that
// check nesting.
func (t *cssTokens) bracketsOf() [][2]int {
	var pairs [][2]int
	for i := 0; i < len(t.tokenTypes); i++ {
		if partner := t.brackets.partner(i); partner >= 0 {
			pairs = append(pairs, [2]int{i, partner})
		}
	}
	return pairs
}
