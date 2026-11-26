// Copyright (c) 2013, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

import (
	"sort"
	"unicode"
	"unicode/utf16"
)

// cssTokenType identifies the kind of one CSS token.
type cssTokenType int

const (
	// cssIdentToken is an identifier.
	cssIdentToken cssTokenType = iota
	// cssDotIdentToken is an identifier prefixed with a period.
	cssDotIdentToken
	// cssFunctionToken is a function name and opening bracket.
	cssFunctionToken
	// cssAtToken is an @<identifier> directive token.
	cssAtToken
	// cssHashIdToken is a hash token that contains non-hex characters.
	cssHashIdToken
	// cssHashUnrestrictedToken is a hash token that could be a color literal.
	cssHashUnrestrictedToken
	// cssStringToken is a quoted string.
	cssStringToken
	// cssUrlToken is a URL of the form url("...").
	cssUrlToken
	// cssDelimToken is a single character.
	cssDelimToken
	// cssNumberToken is a scalar numeric value.
	cssNumberToken
	// cssPercentageToken is a percentage.
	cssPercentageToken
	// cssDimensionToken is a numeric value with a unit suffix.
	cssDimensionToken
	// cssBadDimensionToken is a numeric value with an unknown unit suffix.
	cssBadDimensionToken
	// cssUnicodeRangeToken is U+<hex-or-qmark>.
	cssUnicodeRangeToken
	// cssMatchToken is include-match, dash-match, prefix-match, suffix-match,
	// substring-match.
	cssMatchToken
	// cssColumnToken is ||.
	cssColumnToken
	// cssWhitespaceToken is a run of white-space, comment, CDO, and CDC tokens.
	cssWhitespaceToken
	// cssColonToken is :.
	cssColonToken
	// cssSemicolonToken is ;.
	cssSemicolonToken
	// cssCommaToken is ,.
	cssCommaToken
	// cssLeftSquareToken is [.
	cssLeftSquareToken
	// cssRightSquareToken is ].
	cssRightSquareToken
	// cssLeftParenToken is (.
	cssLeftParenToken
	// cssRightParenToken is ).
	cssRightParenToken
	// cssLeftCurlyToken is {.
	cssLeftCurlyToken
	// cssRightCurlyToken is }.
	cssRightCurlyToken
)

// cssBrackets maps tokens to their partners.  A close bracket token like ( may
// have a partner token like ) if properly nested, and vice-versa.
type cssBrackets struct {
	// brackets holds, for each bracket token index, the index of the indexed
	// token's partner or -1 if it has none.
	brackets []int
}

// partner returns the index of the partner token or -1 if none.
func (b *cssBrackets) partner(tokenIndex int) int {
	bracketIndex := b.bracketIndexForToken(tokenIndex)
	if bracketIndex < 0 {
		return -1
	}
	return b.brackets[(bracketIndex<<1)+1]
}

func (b *cssBrackets) bracketIndexForToken(target int) int {
	// Binary search by leftmost element of pair.
	left := 0
	right := len(b.brackets) >> 1
	for left < right {
		mid := left + ((right - left) >> 1)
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

// cssTokens is a run of CSS split into tokens with a normalized form.
//
// All runs of white-space and comment tokens (including CDO and CDC) have
// been replaced with a single space character; all strings are quoted and
// escapes escaped; all url(...) tokens are quoted; all keywords, identifiers
// and hex literals are lower-case with escapes decoded; all brackets nest
// properly; the output contains no case-insensitive variant of <!--, -->,
// <![CDATA[, ]]> or </style>; and all delimiters that can start longer tokens
// are followed by a space.
type cssTokens struct {
	normalizedCss string
	// unitsSlice is normalizedCss as UTF-16 code units, which token offsets
	// index.
	unitsSlice  []uint16
	brackets    cssBrackets
	tokenBreaks []int
	tokenTypes  []cssTokenType
}

// cssTokenIterator is a cursor into a list of tokens.
type cssTokenIterator struct {
	tokens     *cssTokens
	tokenIndex int
	limit      int
}

// start returns an iterator over every token.
func (t *cssTokens) start() *cssTokenIterator {
	return &cssTokenIterator{tokens: t, limit: len(t.tokenTypes)}
}

// hasToken reports whether the iterator has a token to read.
func (it *cssTokenIterator) hasToken() bool {
	return it.tokenIndex < it.limit
}

// token returns the current token.
func (it *cssTokenIterator) token() string {
	return string(utf16.Decode(it.tokens.unitsSlice[it.startOffset():it.endOffset()]))
}

// unitToken returns the current token as UTF-16 code units.
func (it *cssTokenIterator) unitToken() []uint16 {
	return it.tokens.unitsSlice[it.startOffset():it.endOffset()]
}

// spliceToEnd returns an iterator over the tokens between this bracket token
// and its partner, advancing this one past the partner, or nil if the bracket
// has no partner.
func (it *cssTokenIterator) spliceToEnd() *cssTokenIterator {
	if !it.hasToken() {
		panic("no token")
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

func (it *cssTokenIterator) startOffset() int {
	return it.tokens.tokenBreaks[it.tokenIndex]
}

func (it *cssTokenIterator) endOffset() int {
	return it.tokens.tokenBreaks[it.tokenIndex+1]
}

// hasTokenAfterSpace advances over whitespace and reports whether a token
// remains.
func (it *cssTokenIterator) hasTokenAfterSpace() bool {
	for it.hasToken() {
		if it.typ() != cssWhitespaceToken {
			return true
		}
		it.advance()
	}
	return false
}

// typ returns the type of the current token.
func (it *cssTokenIterator) typ() cssTokenType {
	return it.tokens.tokenTypes[it.tokenIndex]
}

func (it *cssTokenIterator) seek(newTokenIndex int) {
	it.tokenIndex = newTokenIndex
}

func (it *cssTokenIterator) advance() {
	if !it.hasToken() {
		panic("no token")
	}
	it.tokenIndex++
}

func (it *cssTokenIterator) backup() {
	if it.tokenIndex == 0 {
		panic("no token")
	}
	it.tokenIndex--
}

// cssLex lexes CSS, returning the tokens.
func cssLex(css string) *cssTokens {
	lexer := newCssLexer(css)
	lexer.lex()
	return lexer.build()
}

// cssLexer tokenizes according to section 4 of the CSS syntax specification.
type cssLexer struct {
	css      []uint16
	sb       []uint16
	pos      int
	cssLimit int

	tokenTypes       []cssTokenType
	tokenBreaks      []int
	tokenBreaksLimit int

	// brackets holds, for each bracket, 2 ints: the token index of the bracket
	// and the token index of its partner.  Sorted by the first int; the second
	// is -1 when the bracket has not yet been closed.
	brackets      []int
	bracketsLimit int
	// open holds, for each bracket that has not been closed, 2 ints: its index
	// in brackets and the character of its close bracket.
	open      []int
	openLimit int
	// openCounts holds, for each kind of close bracket, how many brackets on
	// open it would close, so that a close bracket with no open partner is
	// dropped without walking the stack.
	openCounts [3]int
}

func newCssLexer(css string) *cssLexer {
	units := utf16.Encode([]rune(css))
	return &cssLexer{
		css:         units,
		cssLimit:    len(units),
		tokenBreaks: make([]int, 0, 128),
	}
}

// cssBracketKind is an index into openCounts for a close bracket character.
func cssBracketKind(closeBracket uint16) int {
	switch closeBracket {
	case ')':
		return 0
	case ']':
		return 1
	case '}':
		return 2
	}
	panic("invalid close bracket")
}

func (l *cssLexer) openBracket(bracketChar uint16) cssTokenType {
	var close uint16
	var typ cssTokenType
	switch bracketChar {
	case '(':
		close, typ = ')', cssLeftParenToken
	case '[':
		close, typ = ']', cssLeftSquareToken
	case '{':
		close, typ = '}', cssLeftCurlyToken
	default:
		panic("invalid open bracket")
	}
	l.brackets = expandIntsIfNecessary(l.brackets, l.bracketsLimit, 2)
	l.open = expandIntsIfNecessary(l.open, l.openLimit, 2)
	l.open[l.openLimit] = l.bracketsLimit
	l.open[l.openLimit+1] = int(close)
	l.openLimit += 2
	l.openCounts[cssBracketKind(close)]++
	l.brackets[l.bracketsLimit] = l.tokenBreaksLimit
	l.brackets[l.bracketsLimit+1] = -1
	l.bracketsLimit += 2
	l.sb = append(l.sb, bracketChar)
	return typ
}

func (l *cssLexer) closeBracket(bracketChar uint16) {
	if l.openCounts[cssBracketKind(bracketChar)] == 0 {
		// Drop an orphaned close bracket.
		l.breakOutput()
		return
	}
	// The count says a partner is on the stack, so this walk ends at it.
	openLimitAfterClose := l.openLimit
	for {
		if openLimitAfterClose == 0 {
			l.breakOutput()
			return
		}
		openLimitAfterClose -= 2
		if uint16(l.open[openLimitAfterClose+1]) == bracketChar {
			break
		}
	}
	l.closeBrackets(openLimitAfterClose)
}

func (l *cssLexer) closeBrackets(openLimitAfterClose int) {
	spaceNeeded := l.openLimit - openLimitAfterClose
	l.brackets = expandIntsIfNecessary(l.brackets, l.bracketsLimit, spaceNeeded)

	closeTokenIndex := l.tokenBreaksLimit
	for l.openLimit > openLimitAfterClose {
		// Pop the stack.
		l.openLimit--
		closeBracket := l.open[l.openLimit]
		l.openLimit--
		openBracketIndex := l.open[l.openLimit]
		l.openCounts[cssBracketKind(uint16(closeBracket))]--
		openTokenIndex := l.brackets[openBracketIndex]
		// Update open bracket to point to its partner.
		l.brackets[openBracketIndex+1] = closeTokenIndex
		// Emit the close bracket.
		l.brackets[l.bracketsLimit] = closeTokenIndex
		l.brackets[l.bracketsLimit+1] = openTokenIndex
		l.bracketsLimit += 2
		l.sb = append(l.sb, uint16(closeBracket))
		closeTokenIndex++
	}
}

func (l *cssLexer) build() *cssTokens {
	// Close any still open brackets.
	startOfCloseBrackets := len(l.sb)
	l.closeBrackets(0)
	l.emitMergedTokens(startOfCloseBrackets, len(l.sb))

	if l.tokenTypes == nil {
		return &cssTokens{}
	}
	bracketsTrunc := truncateOrShareInts(l.brackets, l.bracketsLimit)

	// Strip any trailing space off, since it may have been inserted by a
	// breakOutput call anyway.
	cssEnd := len(l.sb)
	if cssEnd > 0 && l.sb[cssEnd-1] == ' ' {
		cssEnd--
		l.tokenBreaksLimit--
		l.tokenTypes = l.tokenTypes[:len(l.tokenTypes)-1]
	}
	normalizedUnits := l.sb[:cssEnd]
	normalizedCss := string(utf16.Decode(normalizedUnits))

	// Store the last character on the tokenBreaksList to simplify finding the
	// end of a token.  The breaks are UTF-16 code-unit offsets, like every
	// other offset into the normalized form.
	l.tokenBreaks = expandIntsIfNecessary(l.tokenBreaks, l.tokenBreaksLimit, 1)
	l.tokenBreaks[l.tokenBreaksLimit] = len(normalizedUnits)
	l.tokenBreaksLimit++

	tokenBreaksTrunc := truncateOrShareInts(l.tokenBreaks, l.tokenBreaksLimit)

	return &cssTokens{
		normalizedCss: normalizedCss,
		unitsSlice:    normalizedUnits,
		brackets:      cssBrackets{brackets: bracketsTrunc},
		tokenBreaks:   tokenBreaksTrunc,
		tokenTypes:    l.tokenTypes,
	}
}

func (l *cssLexer) lex() {
	// Fast-track no content.
	l.consumeIgnorable()
	l.sb = l.sb[:0]
	if l.pos == l.cssLimit {
		return
	}

	css := l.css
	cssLimit := l.cssLimit
	for l.pos < cssLimit {
		// SPEC: 4. Tokenization
		// The output of the tokenization step is a stream of zero or more of
		// the following tokens: <ident>, <function>, <at-keyword>, <hash>,
		// <string>, <bad-string>, <url>, <bad-url>, <delim>, <number>,
		// <percentage>, <dimension>, <unicode-range>, <include-match>,
		// <dash-match>, <prefix-match>, <suffix-match>, <substring-match>,
		// <column>, <whitespace>, <CDO>, <CDC>, <colon>, <semicolon>, <comma>,
		// <[>, <]>, <(>, <)>, <{>, and <}>.
		//
		// IMPLEMENTS: 4.3 Consume a token
		ch := css[l.pos]
		startOfToken := l.pos
		startOfOutputToken := len(l.sb)
		var typ cssTokenType
		typSet := false
		switch ch {
		case '\t', '\n', '\f', '\r', ' ', 0xFEFF:
			l.consumeIgnorable()
			typ = cssWhitespaceToken
			typSet = true
		case '/':
			lookahead := uint16(0)
			if l.pos+1 < cssLimit {
				lookahead = css[l.pos+1]
			}
			if lookahead == '/' || lookahead == '*' {
				l.consumeIgnorable()
				typ = cssWhitespaceToken
				typSet = true
			} else {
				l.consumeDelim(ch)
				typ = cssDelimToken
				typSet = true
			}
		case '<':
			if l.consumeIgnorable() { // <!--
				typ = cssWhitespaceToken
			} else {
				l.consumeDelim('<')
				typ = cssDelimToken
			}
			typSet = true
		case '>':
			l.breakOutput()
			l.sb = append(l.sb, '>')
			typ = cssDelimToken
			typSet = true
			l.pos++
		case '@':
			if l.consumeAtKeyword() {
				typ = cssAtToken
			} else {
				l.consumeDelim(ch)
				typ = cssDelimToken
			}
			typSet = true
		case '#':
			l.sb = append(l.sb, '#')
			hashType, ok := l.consumeHash()
			if ok {
				typ = hashType
			} else {
				l.pos++
				l.sb = append(l.sb, ' ')
				typ = cssDelimToken
			}
			typSet = true
		case '"', '\'':
			typ = l.consumeString()
			typSet = true
		case 'U', 'u':
			// SPEC handle URL under "ident like token".
			if l.consumeUnicodeRange() {
				typ = cssUnicodeRangeToken
				typSet = true
			} else {
				identType, ok := l.consumeIdentOrUrlOrFunction()
				typ = identType
				typSet = ok
			}
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			typ = l.consumeNumberOrPercentageOrDimension()
			typSet = true
		case '+', '-', '.':
			lookahead := uint16(0)
			if l.pos+1 < cssLimit {
				lookahead = css[l.pos+1]
			}
			if isCssDecimal(lookahead) ||
				(lookahead == '.' && l.pos+2 < cssLimit &&
					isCssDecimal(css[l.pos+2])) {
				typ = l.consumeNumberOrPercentageOrDimension()
				typSet = true
			} else if ch == '+' {
				l.consumeDelim(ch)
				typ = cssDelimToken
				typSet = true
			} else if ch == '-' {
				if l.consumeIgnorable() { // -->
					typ = cssWhitespaceToken
					typSet = true
				} else {
					identType, ok := l.consumeIdentOrUrlOrFunction()
					if !ok {
						l.breakOutput()
						l.consumeDelim(ch)
						typ = cssDelimToken
					} else {
						typ = identType
					}
					typSet = true
				}
			} else if isCssIdentPart(int(lookahead)) {
				// treat ".<IDENT>" as one token.
				l.sb = append(l.sb, '.')
				l.pos++
				l.consumeIdent(false)
				if l.pos != startOfToken+1 {
					typ = cssDotIdentToken
					if l.pos < cssLimit && css[l.pos] == '(' {
						// A dotted identifier followed by a parenthesis is
						// ambiguously a function.
						l.sb = append(l.sb, ' ')
					}
				} else {
					typ = cssDelimToken
					l.sb = append(l.sb, ' ')
				}
				typSet = true
			} else {
				l.consumeDelim('.')
				typ = cssDelimToken
				typSet = true
			}
		case ':':
			l.consumeDelim(ch)
			typ = cssColonToken
			typSet = true
		case ';':
			l.consumeDelim(ch)
			typ = cssSemicolonToken
			typSet = true
		case ',':
			l.consumeDelim(ch)
			typ = cssCommaToken
			typSet = true
		case '[', '(', '{':
			typ = l.openBracket(ch)
			typSet = true
			l.pos++
		case '}', ')', ']':
			l.closeBracket(ch)
			l.pos++
			// Use DELIM so that a later loop will split output into multiple
			// tokens since we may have inserted missing close brackets for
			// unclosed open brackets already on the stack.
			typ = cssDelimToken
			typSet = true
		case '~', '|', '^', '$', '*':
			lookahead := uint16(0)
			if l.pos+1 < cssLimit {
				lookahead = css[l.pos+1]
			}
			if lookahead == '=' {
				l.consumeMatch(ch)
				typ = cssMatchToken
				typSet = true
			} else if ch == '|' && lookahead == '|' {
				l.consumeColumn()
				typ = cssColumnToken
				typSet = true
			} else {
				l.consumeDelim(ch)
				typ = cssDelimToken
				typSet = true
			}
		case '_':
			identType, ok := l.consumeIdentOrUrlOrFunction()
			if ok {
				typ = identType
			} else {
				l.pos++ // drop
				l.breakOutput()
				typ = cssWhitespaceToken
			}
			typSet = true
		case '\\':
			// Optimistically parse as an ident.
			identType, ok := l.consumeIdentOrUrlOrFunction()
			if !ok {
				l.pos++ // drop
				l.breakOutput()
				typ = cssWhitespaceToken
			} else {
				typ = identType
			}
			typSet = true
		default:
			chlower := ch | 32
			if ('a' <= chlower && chlower <= 'z') || ch >= 0x80 {
				identType, ok := l.consumeIdentOrUrlOrFunction()
				if ok {
					typ = identType
				} else { // Occurs on undefined-codepoints.
					l.pos++
					l.breakOutput()
					typ = cssWhitespaceToken
				}
				typSet = true
			} else if ch > 0x20 {
				l.consumeDelim(ch)
				typ = cssDelimToken
				typSet = true
			} else { // Ignore.
				l.consumeIgnorable()
				typ = cssWhitespaceToken
				typSet = true
			}
		}
		// Make progress even in the face of errors above.
		if !typSet && l.pos == startOfToken {
			typ = cssWhitespaceToken
			l.breakOutput()
			l.pos++
		}
		endOfOutputToken := len(l.sb)
		if endOfOutputToken > startOfOutputToken {
			if typ == cssDelimToken {
				l.emitMergedTokens(startOfOutputToken, endOfOutputToken)
			} else {
				if typ != cssWhitespaceToken && l.sb[startOfOutputToken] == ' ' {
					l.emitToken(cssWhitespaceToken, startOfOutputToken)
					startOfOutputToken++
				}
				l.emitToken(typ, startOfOutputToken)
				// Token emitters can emit a space after a token to avoid
				// possible merges with following tokens
				if typ != cssWhitespaceToken {
					sbLen := len(l.sb)
					if startOfOutputToken+1 < sbLen && l.sb[sbLen-1] == ' ' {
						l.emitToken(cssWhitespaceToken, sbLen-1)
					}
				}
			}
		}
	}
}

func (l *cssLexer) emitMergedTokens(start, end int) {
	// Handle breakOutput and merging of output tokens.
	for e := start; e < end; e++ {
		var delimType cssTokenType
		switch l.sb[e] {
		case ' ':
			delimType = cssWhitespaceToken
		case '}':
			delimType = cssRightCurlyToken
		case ')':
			delimType = cssRightParenToken
		case ']':
			delimType = cssRightSquareToken
		default:
			delimType = cssDelimToken
		}
		l.emitToken(delimType, e)
	}
}

func (l *cssLexer) emitToken(typ cssTokenType, startOfOutputToken int) {
	if l.tokenBreaksLimit == 0 ||
		l.tokenBreaks[l.tokenBreaksLimit-1] != startOfOutputToken {
		l.tokenBreaks = expandIntsIfNecessary(l.tokenBreaks, l.tokenBreaksLimit, 1)
		l.tokenBreaks[l.tokenBreaksLimit] = startOfOutputToken
		l.tokenBreaksLimit++
		l.tokenTypes = append(l.tokenTypes, typ)
	}
}

func (l *cssLexer) consumeDelim(ch uint16) {
	l.sb = append(l.sb, ch)
	switch ch {
	// Prevent token merging.
	case '~', '|', '^', '$', '\\', '.', '+', '-', '@', '/', '<':
		l.sb = append(l.sb, ' ')
	}
	l.pos++
}

func (l *cssLexer) consumeIgnorable() bool {
	css := l.css
	cssLimit := l.cssLimit
	posBefore := l.pos
	for l.pos < cssLimit {
		ch := css[l.pos]
		if ch <= 0x20 || ch == 0xFEFF {
			// Treat a BOM as white-space so that it is ignored at the
			// beginning of a file.
			l.pos++
		} else if l.pos+1 == cssLimit {
			break
		} else if ch == '/' {
			next := css[l.pos+1]
			if next == '*' {
				l.pos += 2
				for l.pos < cssLimit {
					ast := -1
					for i := l.pos; i < cssLimit; i++ {
						if css[i] == '*' {
							ast = i
							break
						}
					}
					if ast < 0 {
						l.pos = cssLimit // Unclosed /* comment */
						break
					}
					// Advance over a run of '*'s.
					l.pos = ast + 1
					for l.pos < cssLimit && css[l.pos] == '*' {
						l.pos++
					}
					if l.pos < cssLimit && css[l.pos] == '/' {
						l.pos++
						break
					}
				}
			} else if next == '/' { // Non-standard but widely supported
				for l.pos++; l.pos < cssLimit; l.pos++ {
					if isCssLineTerminator(css[l.pos]) {
						break
					}
				}
			} else {
				break
			}
		} else if ch == '<' {
			if l.pos+3 < cssLimit &&
				'!' == css[l.pos+1] &&
				'-' == css[l.pos+2] &&
				'-' == css[l.pos+3] {
				l.pos += 4
			} else {
				break
			}
		} else if ch == '-' {
			if l.pos+2 < cssLimit &&
				'-' == css[l.pos+1] &&
				'>' == css[l.pos+2] {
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
	if n := len(l.sb); n > 0 && l.sb[n-1] != ' ' {
		l.sb = append(l.sb, ' ')
	}
}

func (l *cssLexer) consumeColumn() {
	l.pos += 2
	l.sb = append(l.sb, '|', '|')
}

func (l *cssLexer) consumeMatch(ch uint16) {
	l.pos += 2
	l.sb = append(l.sb, ch, '=')
}

func (l *cssLexer) consumeIdent(allowFirstDigit bool) {
	cssLimit := l.cssLimit
	last := -1
	nCodepoints := 0
	sbAtStart := len(l.sb)
	posAtStart := l.pos
	for l.pos < cssLimit {
		posBefore := l.pos

		decoded := l.readCodepoint()
		if decoded == '\\' {
			decoded = l.consumeAndDecodeEscapeSequence()
		} else {
			l.pos++
		}

		if decoded >= 0 && isCssIdentPart(decoded) {
			if !allowFirstDigit && nCodepoints < 2 &&
				'0' <= decoded && decoded <= '9' {
				// Don't allow encoded identifiers that look like numeric
				// tokens like \-1 or ones that start with an encoded decimal
				// digit.
				if last == '-' || last == -1 {
					l.pos = posAtStart
					l.sb = l.sb[:sbAtStart]
					return
				}
			}
			l.sb = appendCodepoint(l.sb, decoded)
			last = decoded
			nCodepoints++
		} else {
			l.pos = posBefore
			return
		}
	}
}

func (l *cssLexer) consumeAtKeyword() bool {
	bufferLengthBeforeWrite := len(l.sb)
	l.sb = append(l.sb, '@')
	l.pos++
	posBeforeKeyword := l.pos
	l.consumeIdent(false)
	if l.pos == posBeforeKeyword {
		l.pos--                               // back up over '@'
		l.sb = l.sb[:bufferLengthBeforeWrite] // Unwrite the '@'
		return false
	}
	return true
}

func (l *cssLexer) consumeAndDecodeEscapeSequence() int {
	css := l.css
	cssLimit := l.cssLimit
	if l.pos+1 >= cssLimit {
		return -1
	}
	esc := css[l.pos+1]
	if isCssLineTerminator(esc) {
		return -1
	}
	escLower := esc | 32
	if ('0' <= esc && esc <= '9') || ('a' <= escLower && escLower <= 'f') {
		hexValue := 0
		hexStart := l.pos + 1
		hexLimit := l.pos + 7
		if cssLimit < hexLimit {
			hexLimit = cssLimit
		}
		hexEnd := hexStart
		for {
			if esc <= '9' {
				hexValue = (hexValue << 4) | int(esc-'0')
			} else {
				hexValue = (hexValue << 4) | int(escLower-('a'-10))
			}
			hexEnd++
			if hexEnd == hexLimit {
				break
			}
			esc = css[hexEnd]
			escLower = esc | 32
			if !(('0' <= esc && esc <= '9') || ('a' <= escLower && escLower <= 'f')) {
				break
			}
		}
		if !isDefinedCodepoint(hexValue) {
			hexValue = 0xfffd
		}
		l.pos = hexEnd
		if l.pos < cssLimit {
			// A sequence of hex digits can be followed by a space that allows
			// so that code-point U+A followed by the letter 'b' can be
			// rendered as "\a b" since "\ab" specifies the single code-point
			// U+AB.
			next := css[l.pos]
			if next == ' ' || next == '\t' || isCssLineTerminator(next) {
				l.pos++
			}
		}
		return hexValue
	}
	l.pos += 2
	return int(esc)
}

// cssHexEncodedBitmask is the set of codepoints that an escape sequence in the
// output can follow with a hex digit.
const cssHexEncodedBitmask = (1 << 0) | cssLineTerminatorBitmask |
	(1 << '"') | (1 << '\'') | (1 << '&') | (1 << '<') | (1 << '>')

func isCssHexEncoded(codepoint int) bool {
	return 0 <= codepoint && codepoint < 63 &&
		0 != ((1<<uint(codepoint))&cssHexEncodedBitmask)
}

func (l *cssLexer) encodeCharOntoOutput(codepoint, last int) {
	switch codepoint {
	case '\\':
		l.sb = append(l.sb, '\\', '\\')
	case 0:
		l.sb = append(l.sb, '\\', '0')
	case '\n':
		l.sb = append(l.sb, '\\', 'a')
	case '\f':
		l.sb = append(l.sb, '\\', 'c')
	case '\r':
		l.sb = append(l.sb, '\\', 'd')
	case '"':
		l.sb = append(l.sb, '\\', '2', '2')
	case '&':
		l.sb = append(l.sb, '\\', '2', '6')
	case '\'':
		l.sb = append(l.sb, '\\', '2', '7')
	case '<':
		l.sb = append(l.sb, '\\', '3', 'c')
	case '>':
		l.sb = append(l.sb, '\\', '3', 'e')
	case '-':
		l.sb = append(l.sb, '-')
	default:
		if isCssHexEncoded(last) &&
			// We need to put a space after a trailing hex digit if the next
			// encoded character on the output would be another hex digit or a
			// space character.  The other space characters are handled above.
			(codepoint == ' ' || codepoint == '\t' ||
				('0' <= codepoint && codepoint <= '9') ||
				('a' <= (codepoint|32) && (codepoint|32) <= 'f')) {
			l.sb = append(l.sb, ' ')
		}
		l.sb = appendCodepoint(l.sb, codepoint)
	}
}

func (l *cssLexer) consumeNumberOrPercentageOrDimension() cssTokenType {
	css := l.css
	cssLimit := l.cssLimit
	isZero := true
	intStart := l.pos
	if intStart < cssLimit {
		ch := css[intStart]
		if ch == '-' || ch == '+' {
			intStart++
		}
	}
	// Find the integer part after any sign.
	intEnd := intStart
	for ; intEnd < cssLimit; intEnd++ {
		ch := css[intEnd]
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
	if fractionEnd < cssLimit && '.' == css[fractionEnd] {
		fractionEnd++
		for ; fractionEnd < cssLimit; fractionEnd++ {
			ch := css[fractionEnd]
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
	if exponentStart < cssLimit && 'e' == (css[exponentStart]|32) {
		// 'e' and 'e' in "5e-f" for a
		exponentEnd = exponentStart + 1
		if exponentEnd < cssLimit {
			ch := css[exponentEnd]
			if ch == '+' || ch == '-' {
				exponentEnd++
			}
		}
		exponentIntStart = exponentEnd
		for ; exponentEnd < cssLimit; exponentEnd++ {
			ch := css[exponentEnd]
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
			exponentIntStart = exponentStart
			exponentEnd = exponentStart
			isExponentZero = true
		}
	}

	unitStart := exponentEnd
	// Skip over space between number and unit.
	// Many user-agents allow "5 ex" instead of "5ex".
	for unitStart < cssLimit {
		ch := css[unitStart]
		if ch == ' ' || isCssLineTerminator(ch) {
			unitStart++
		} else {
			break
		}
	}

	if len(l.sb) != 0 && isCssIdentPart(int(l.sb[len(l.sb)-1])) {
		l.sb = append(l.sb, ' ')
	}
	// Normalize the number onto the buffer.
	// We will normalize and unit later.
	// Skip the sign if it is positive.
	if intStart != l.pos && '-' == css[l.pos] && !isZero {
		l.sb = append(l.sb, '-')
	}
	if isZero {
		l.sb = append(l.sb, '0')
	} else {
		// Strip leading zeroes from the integer and exponent and trailing
		// zeroes from the fraction.
		for intStart < intEnd && css[intStart] == '0' {
			intStart++
		}
		for fractionEnd > fractionStart && css[fractionEnd-1] == '0' {
			fractionEnd--
		}
		if intStart == intEnd {
			l.sb = append(l.sb, '0') // .5 -> 0.5
		} else {
			l.sb = append(l.sb, css[intStart:intEnd]...)
		}
		if fractionEnd > fractionStart+1 { // 5. -> 5; 5.0 -> 5
			l.sb = append(l.sb, css[fractionStart:fractionEnd]...)
		}
		if !isExponentZero {
			l.sb = append(l.sb, 'e')
			// 1e+1 -> 1e1
			if '-' == css[exponentIntStart-1] {
				l.sb = append(l.sb, '-')
			}
			for exponentIntStart < exponentEnd && css[exponentIntStart] == '0' {
				exponentIntStart++
			}
			l.sb = append(l.sb, css[exponentIntStart:exponentEnd]...)
		}
	}

	var unitEnd int
	var typ cssTokenType
	if unitStart < cssLimit && '%' == css[unitStart] {
		unitEnd = unitStart + 1
		typ = cssPercentageToken
		l.sb = append(l.sb, '%')
	} else {
		// The grammar says that any identifier following a number is a unit.
		bufferBeforeUnit := len(l.sb)
		l.pos = unitStart
		l.consumeIdent(false)
		bufferAfterUnit := len(l.sb)
		knownUnit := isWellKnownUnitUnits(l.sb, bufferBeforeUnit, bufferAfterUnit)
		if unitStart == exponentEnd || knownUnit { // No intervening space
			unitEnd = l.pos
			// 3IN -> 3in
			for i := bufferBeforeUnit; i < bufferAfterUnit; i++ {
				ch := l.sb[i]
				if 'A' <= ch && ch <= 'Z' {
					l.sb[i] = ch | 32
				}
			}
		} else {
			unitEnd = exponentEnd
			unitStart = exponentEnd
			l.sb = l.sb[:bufferBeforeUnit]
		}
		if unitStart == unitEnd {
			typ = cssNumberToken
		} else if knownUnit {
			typ = cssDimensionToken
		} else {
			typ = cssBadDimensionToken
		}
	}
	l.pos = unitEnd
	if typ != cssPercentageToken && l.pos < cssLimit && css[l.pos] == '.' {
		l.sb = append(l.sb, ' ')
	}
	return typ
}

func (l *cssLexer) consumeString() cssTokenType {
	css := l.css
	cssLimit := l.cssLimit

	delim := css[l.pos]
	l.pos++
	startOfStringOnOutput := len(l.sb)
	l.sb = append(l.sb, '\'')
	last := -1
	closed := false
	for l.pos < cssLimit {
		ch := css[l.pos]
		if ch == delim {
			l.pos++
			closed = true
			break
		}
		if isCssLineTerminator(ch) {
			break
		}
		decoded := int(ch)
		if ch == '\\' {
			if l.pos+1 < cssLimit && isCssLineTerminator(css[l.pos+1]) {
				// consume it but generate no tokens.
				// Lookahead to treat a \r\n sequence as one line-terminator.
				if l.pos+2 < cssLimit &&
					css[l.pos+1] == '\r' && css[l.pos+2] == '\n' {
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
		l.sb = append(l.sb, '\'')
		return cssStringToken
	}
	// Drop <bad-string>s
	l.sb = l.sb[:startOfStringOnOutput]
	l.breakOutput()
	return cssWhitespaceToken
}

func (l *cssLexer) consumeHash() (cssTokenType, bool) {
	l.pos++
	beforeIdent := l.pos
	l.consumeIdent(true)
	if l.pos == beforeIdent {
		l.pos = beforeIdent - 1
		return 0, false
	}
	for i := beforeIdent; i < l.pos; i++ {
		chLower := l.css[i] | 32
		if !(('0' <= chLower && chLower <= '9') ||
			('a' <= chLower && chLower <= 'f')) {
			return cssHashIdToken, true
		}
	}
	return cssHashUnrestrictedToken, true
}

func (l *cssLexer) consumeUnicodeRange() bool {
	css := l.css
	cssLimit := l.cssLimit

	start := l.pos
	startOfOutput := len(l.sb)
	l.pos++
	ok := false
	if l.pos != cssLimit && css[l.pos] == '+' {
		l.pos++
		l.sb = append(l.sb, 'U', '+')
		numStartDigits := 0
		for l.pos < cssLimit && numStartDigits < 6 {
			chLower := css[l.pos] | 32
			if ('0' <= chLower && chLower <= '9') ||
				('a' <= chLower && chLower <= 'f') {
				l.sb = append(l.sb, chLower)
				numStartDigits++
				l.pos++
			} else {
				break
			}
		}
		if numStartDigits != 0 {
			hasQmark := false
			for l.pos < cssLimit && numStartDigits < 6 && css[l.pos] == '?' {
				hasQmark = true
				l.sb = append(l.sb, '?')
				numStartDigits++
				l.pos++
			}
			if numStartDigits != 0 {
				if l.pos < cssLimit && css[l.pos] == '-' {
					if !hasQmark {
						// Look for end of range.
						l.pos++
						startOfDash := len(l.sb)
						l.sb = append(l.sb, '-')
						numEndDigits := 0
						for l.pos < cssLimit && numEndDigits < 6 {
							chLower := css[l.pos] | 32
							if ('0' <= chLower && chLower <= '9') ||
								('a' <= chLower && chLower <= 'f') {
								numEndDigits++
								l.pos++
								l.sb = append(l.sb, chLower)
							} else {
								break
							}
						}
						if numEndDigits == 0 {
							// Not a range after all.  Back up over the '-' so
							// it is lexed as its own token, and drop it from
							// the output as well, so that it is not emitted
							// twice.  Emitting it as part of the range meant
							// "U+a-x" normalized to "U+a- -x", which is not
							// idempotent (issue #245).  A trailing space keeps
							// the range from merging with whatever follows.
							l.pos--
							l.sb = append(l.sb[:startOfDash], ' ')
						}
					} else {
						l.sb = append(l.sb, ' ')
					}
				}
				ok = true
			}
		}
	}
	if !ok {
		l.pos = start
		l.sb = l.sb[:startOfOutput]
	}
	return ok
}

func (l *cssLexer) consumeIdentOrUrlOrFunction() (cssTokenType, bool) {
	bufferStart := len(l.sb)
	posBefore := l.pos
	l.consumeIdent(false)
	if l.pos == posBefore {
		return 0, false
	}
	parenAfter := l.pos < l.cssLimit && l.css[l.pos] == '('
	if len(l.sb)-bufferStart == 3 &&
		'u' == (l.sb[bufferStart]|32) &&
		'r' == (l.sb[bufferStart+1]|32) &&
		'l' == (l.sb[bufferStart+2]|32) {
		if parenAfter && l.consumeUrlValue() {
			l.sb[bufferStart] = 'u'
			l.sb[bufferStart+1] = 'r'
			l.sb[bufferStart+2] = 'l'
			return cssUrlToken, true
		}
		l.sb = l.sb[:bufferStart]
		l.breakOutput()
		return cssWhitespaceToken, true
	} else if parenAfter {
		l.openBracket('(')
		l.pos++
		return cssFunctionToken, true
	}
	if l.pos+1 < l.cssLimit && '.' == l.css[l.pos] {
		// Prevent merging of ident and number as in
		//     border:solid.1cm black
		// when .1 is rewritten to 0.1 becoming
		//     border:solid0.1cm black
		next := l.css[l.pos+1]
		if '0' <= next && next <= '9' {
			l.sb = append(l.sb, ' ')
		}
	}
	return cssIdentToken, true
}

func (l *cssLexer) consumeUrlValue() bool {
	css := l.css
	cssLimit := l.cssLimit
	if l.pos == cssLimit || css[l.pos] != '(' {
		return false
	}
	l.pos++
	// skip space.
	for ; l.pos < cssLimit; l.pos++ {
		ch := css[l.pos]
		if ch != ' ' && !isCssLineTerminator(ch) {
			break
		}
	}
	// Find the value.
	var delim uint16
	if l.pos < cssLimit {
		ch := css[l.pos]
		if ch == '"' || ch == '\'' {
			delim = ch
			l.pos++
		}
	} else {
		return false
	}
	l.sb = append(l.sb, '(', '\'')
	for l.pos < cssLimit {
		decoded := l.readCodepoint()
		if delim != 0 {
			if decoded == int(delim) {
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
		if decoded < len(cssUrlSafe) && cssUrlSafe[decoded] {
			l.sb = appendCodepoint(l.sb, decoded)
		} else {
			l.sb = appendPercentEncoded(l.sb, decoded)
		}
	}

	// skip space.
	for ; l.pos < cssLimit; l.pos++ {
		ch := css[l.pos]
		if ch != ' ' && !isCssLineTerminator(ch) {
			break
		}
	}
	if l.pos < cssLimit && css[l.pos] == ')' {
		l.pos++
	} else {
		// broken-url
	}
	l.sb = append(l.sb, '\'', ')')
	return true
}

// appendPercentEncoded appends the URL-percent-encoded form of codepoint.
func appendPercentEncoded(dst []uint16, decoded int) []uint16 {
	var octets []byte
	switch {
	case decoded < 0x80:
		octets = []byte{byte(decoded)}
	case decoded < 0x800:
		octets = []byte{
			byte(0xc0 | ((decoded >> 6) & 0x1f)),
			byte(0x80 | (decoded & 0x3f)),
		}
	case decoded < 0x10000:
		octets = []byte{
			byte(0xe0 | ((decoded >> 12) & 0xf)),
			byte(0x80 | ((decoded >> 6) & 0x3f)),
			byte(0x80 | (decoded & 0x3f)),
		}
	default:
		octets = []byte{
			byte(0xf0 | ((decoded >> 18) & 0x7)),
			byte(0x80 | ((decoded >> 12) & 0x3f)),
			byte(0x80 | ((decoded >> 6) & 0x3f)),
			byte(0x80 | (decoded & 0x3f)),
		}
	}
	const hexDigits = "0123456789abcdef"
	for _, octet := range octets {
		dst = append(dst, '%',
			uint16(hexDigits[(octet>>4)&0xf]),
			uint16(hexDigits[octet&0xf]))
	}
	return dst
}

// readCodepoint reads the codepoint at pos, leaving pos at the index of the last
// code unit.
func (l *cssLexer) readCodepoint() int {
	css := l.css
	ch := css[l.pos]
	if isHighSurrogate(rune(ch)) && l.pos+1 < l.cssLimit {
		next := css[l.pos+1]
		if isLowSurrogate(rune(next)) {
			l.pos++
			return 0x10000 + (((int(ch) - 0xd800) << 10) | (int(next) - 0xdc00))
		}
	}
	return int(ch)
}

// appendCodepoint appends a codepoint to a UTF-16 buffer.
func appendCodepoint(dst []uint16, cp int) []uint16 {
	if cp < 0x10000 {
		return append(dst, uint16(cp))
	}
	r := cp - 0x10000
	return append(dst, uint16(0xd800+(r>>10)), uint16(0xdc00+(r&0x3ff)))
}

// assignedCodepoints holds the ranges of codepoints Unicode defines, as the
// original determines them from its platform's tables.
var assignedCodepoints = func() [][2]int {
	var ranges [][2]int
	for _, cat := range unicode.Categories {
		for _, r16 := range cat.R16 {
			ranges = append(ranges, [2]int{int(r16.Lo), int(r16.Hi)})
		}
		for _, r32 := range cat.R32 {
			ranges = append(ranges, [2]int{int(r32.Lo), int(r32.Hi)})
		}
	}
	sort.Slice(ranges, func(i, j int) bool {
		if ranges[i][0] != ranges[j][0] {
			return ranges[i][0] < ranges[j][0]
		}
		return ranges[i][1] < ranges[j][1]
	})
	// Merge overlapping and adjacent ranges.
	merged := ranges[:0]
	for _, r := range ranges {
		if n := len(merged); n > 0 && r[0] <= merged[n-1][1]+1 {
			if r[1] > merged[n-1][1] {
				merged[n-1][1] = r[1]
			}
			continue
		}
		merged = append(merged, r)
	}
	return merged
}()

// isDefinedCodepoint reports whether a codepoint is one Unicode defines, which
// is how the original decides whether a codepoint can appear in an identifier.
func isDefinedCodepoint(cp int) bool {
	if cp < 0 || cp > 0x10FFFF {
		return false
	}
	i := sort.Search(len(assignedCodepoints), func(i int) bool {
		return assignedCodepoints[i][1] >= cp
	})
	return i < len(assignedCodepoints) && assignedCodepoints[i][0] <= cp
}

// cssIdentPartAscii is true for the ASCII codepoints an identifier can hold.
var cssIdentPartAscii = func() [128]bool {
	var a [128]bool
	for i := '0'; i <= '9'; i++ {
		a[i] = true
	}
	for i := 'A'; i <= 'Z'; i++ {
		a[i] = true
	}
	for i := 'a'; i <= 'z'; i++ {
		a[i] = true
	}
	a['_'] = true
	a['-'] = true
	return a
}()

// cssLineTerminatorBitmask is the set of line-terminator codepoints.
const cssLineTerminatorBitmask = (1 << '\n') | (1 << '\r') | (1 << '\f')

func isCssLineTerminator(ch uint16) bool {
	return ch < 0x20 && cssLineTerminatorBitmask&(1<<uint(ch)) != 0
}

func isCssIdentPart(cp int) bool {
	if cp >= 0x80 {
		return cp != 0xFEFF && isDefinedCodepoint(cp)
	}
	return cp >= 0 && cssIdentPartAscii[cp]
}

func isCssDecimal(ch uint16) bool {
	return '0' <= ch && ch <= '9'
}

func expandIntsIfNecessary(arr []int, limit, needed int) []int {
	neededLength := limit + needed
	length := len(arr)
	if length >= neededLength {
		return arr
	}
	newLen := 16
	if neededLength > newLen {
		newLen = neededLength
	}
	if length*2 > newLen {
		newLen = length * 2
	}
	newArr := make([]int, newLen)
	copy(newArr, arr[:limit])
	return newArr
}

func truncateOrShareInts(arr []int, limit int) []int {
	if limit == 0 {
		return nil
	}
	if limit == len(arr) {
		return arr
	}
	trunc := make([]int, limit)
	copy(trunc, arr[:limit])
	return trunc
}

// CSS unit types, per the CSS values specification.
const (
	cssLengthUnitType     = 0
	cssAngleUnitType      = 1
	cssTimeUnitType       = 2
	cssFrequencyUnitType  = 3
	cssResolutionUnitType = 4
)

// cssUnitTrie holds the units the lexer recognizes.
var cssUnitTrie = newTrie([]trieEntry[int]{
	{"em", cssLengthUnitType},
	{"ex", cssLengthUnitType},
	{"ch", cssLengthUnitType},  // Width of zero character
	{"rem", cssLengthUnitType}, // Root element font-size
	{"vh", cssLengthUnitType},
	{"vw", cssLengthUnitType},
	{"vmin", cssLengthUnitType},
	{"vmax", cssLengthUnitType},
	// Grid track flex factor.  Only meaningful in grid-template-* values,
	// which are not in DEFAULT, but the lexer has to recognize the unit for a
	// policy that opts into grid to see "1fr" at all.
	{"fr", cssLengthUnitType},
	{"px", cssLengthUnitType},
	{"mm", cssLengthUnitType},
	{"cm", cssLengthUnitType},
	{"in", cssLengthUnitType},
	{"pt", cssLengthUnitType},
	{"pc", cssLengthUnitType},
	{"deg", cssAngleUnitType},
	{"rad", cssAngleUnitType},
	{"grad", cssAngleUnitType},
	{"turn", cssAngleUnitType},
	{"s", cssTimeUnitType},
	{"ms", cssTimeUnitType},
	{"hz", cssFrequencyUnitType},
	{"khz", cssFrequencyUnitType},
	{"dpi", cssResolutionUnitType},
	{"dpcm", cssResolutionUnitType},
	{"dppx", cssResolutionUnitType},
})

// isWellKnownUnitUnits reports whether the output buffer between start and end
// holds a well-known unit.
func isWellKnownUnitUnits(s []uint16, start, end int) bool {
	if start == end {
		return false
	}
	t := cssUnitTrie
	for i := start; i < end; i++ {
		ch := s[i]
		if 'A' <= ch && ch <= 'Z' {
			ch |= 32
		}
		t = t.lookup(rune(ch))
		if t == nil {
			return false
		}
	}
	return t.isTerminal()
}

// isWellKnownUnit reports whether s holds a well-known unit.
func isWellKnownUnit(s string) bool {
	t := cssUnitTrie
	for _, ch := range s {
		if 'A' <= ch && ch <= 'Z' {
			ch |= 32
		}
		t = t.lookup(ch)
		if t == nil {
			return false
		}
	}
	return t.isTerminal()
}

// cssUrlSafe holds the RFC 3986 characters a URL may carry unescaped.
var cssUrlSafe = func() [128]bool {
	var a [128]bool
	// unreserved  = ALPHA / DIGIT / "-" / "." / "_" / "~"
	for i := 'A'; i <= 'Z'; i++ {
		a[i] = true
	}
	for i := 'a'; i <= 'z'; i++ {
		a[i] = true
	}
	for i := '0'; i <= '9'; i++ {
		a[i] = true
	}
	a['-'] = true
	a['.'] = true
	a['_'] = true
	a['~'] = true
	// gen-delims  = ":" / "/" / "?" / "#" / "[" / "]" / "@"
	a[':'] = true
	a['/'] = true
	a['?'] = true
	a['#'] = true
	a['['] = true
	a[']'] = true
	a['@'] = true
	// sub-delims  = "!" / "$" / "&" / "'" / "(" / ")" / "*" / "+" / "," / ";" / "="
	a['!'] = true
	a['$'] = true
	a['&'] = true
	a['+'] = true
	a[','] = true
	a[';'] = true
	a['='] = true
	// % is used to encode unsafe octets.
	a['%'] = true
	return a
}()
