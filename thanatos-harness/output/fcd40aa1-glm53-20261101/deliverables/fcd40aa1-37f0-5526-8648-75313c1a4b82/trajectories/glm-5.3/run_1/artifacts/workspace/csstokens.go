// Copyright (c) 2013, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitize

import (
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// This file tokenizes CSS.
//
// Given a string of CSS, CssTokens produces a string of normalized CSS with
// certain useful properties detailed below.
//   - All runs of white-space and comment tokens (including CDO and CDC) have
//     been replaced with a single space character.
//   - All strings are quoted and escapes are escaped according to the
//     following scheme:
//     NUL: \0, line feed: \a, vertical feed: \c, carriage return: \d,
//     double quote: \22, ampersand: \26, single quote: \27, left-angle: \3c,
//     rt-angle: \3e, back slash: \\, all others: raw.
//   - All url(...) tokens are quoted.
//   - All keywords, identifiers, and hex literals are lower-case and have
//     embedded escape sequences decoded, except that .
//   - All brackets nest properly.
//   - Does not contain any case-insensitive variant of the sequences <!--,
//     -->, <![CDATA[, ]]>, or </style>.
//   - All delimiters that can start longer tokens are followed by a space.

// cssTokenType is the type of a CSS token.
type cssTokenType int

// The kinds of CSS token.
const (
	cssIdent cssTokenType = iota
	cssDotIdent
	cssFunction
	cssAt
	cssHashID
	cssHashUnrestricted
	cssString
	cssURL
	cssDelim
	cssNumber
	cssPercentage
	cssDimension
	cssBadDimension
	cssUnicodeRange
	cssMatch
	cssColumn
	cssWhitespace
	cssColon
	cssSemicolon
	cssComma
	cssLeftSquare
	cssRightSquare
	cssLeftParen
	cssRightParen
	cssLeftCurly
	cssRightCurly
)

// cssTokens is the result of lexing a string of CSS: the normalized CSS, and
// the token boundaries and types within it.
type cssTokens struct {
	// normalizedCss is the CSS with the properties described above.
	normalizedCss string
	// brackets maps each bracket token to its partner, or to -1 if it has
	// none: two ints per bracket, the token index and its partner's.
	brackets []int
	// tokenBreaks holds the offset of the start of each token, and one more
	// entry holding the end of the last.
	tokenBreaks []int
	// tokenTypes holds the type of each token.
	tokenTypes []cssTokenType
}

// cssBracketsPartner returns the index of the partner of the bracket at
// tokenIndex, or -1 if it has none.
func (t *cssTokens) partner(tokenIndex int) int {
	bracketIndex := t.bracketIndexForToken(tokenIndex)
	if bracketIndex < 0 {
		return -1
	}
	return t.brackets[(bracketIndex<<1)+1]
}

// bracketIndexForToken binary searches the bracket list for the token.
func (t *cssTokens) bracketIndexForToken(target int) int {
	left, right := 0, len(t.brackets)>>1
	for left < right {
		mid := left + ((right - left) >> 1)
		value := t.brackets[mid<<1]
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

// cssTokenIterator is a cursor into a list of tokens.
type cssTokenIterator struct {
	tokens     *cssTokens
	tokenIndex int
	limit      int
}

// start returns an iterator over all the tokens.
func (t *cssTokens) start() *cssTokenIterator {
	return &cssTokenIterator{tokens: t, limit: len(t.tokenTypes)}
}

// hasToken reports whether there is a current token.
func (it *cssTokenIterator) hasToken() bool {
	return it.tokenIndex < it.limit
}

// hasTokenAfterSpace advances over whitespace and comments, then reports
// whether there is a token.
func (it *cssTokenIterator) hasTokenAfterSpace() bool {
	for it.hasToken() {
		if it.typ() != cssWhitespace {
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

// token returns the current token.
func (it *cssTokenIterator) token() string {
	return it.tokens.normalizedCss[it.startOffset():it.endOffset()]
}

// startOffset returns the offset in the normalized CSS of the current token's
// start.
func (it *cssTokenIterator) startOffset() int {
	return it.tokens.tokenBreaks[it.tokenIndex]
}

// endOffset returns the offset in the normalized CSS of the current token's
// end.
func (it *cssTokenIterator) endOffset() int {
	return it.tokens.tokenBreaks[it.tokenIndex+1]
}

// seek moves the cursor to the given token index.
func (it *cssTokenIterator) seek(newTokenIndex int) {
	it.tokenIndex = newTokenIndex
}

// advance moves past the current token.
func (it *cssTokenIterator) advance() {
	it.tokenIndex++
}

// backup moves back one token.
func (it *cssTokenIterator) backup() {
	it.tokenIndex--
}

// spliceToEnd returns an iterator over the tokens between the current bracket
// and its partner, leaving this iterator past the partner, or reports that the
// bracket is unclosed.
func (it *cssTokenIterator) spliceToEnd() (*cssTokenIterator, bool) {
	end := it.tokens.partner(it.tokenIndex)
	if end < 0 {
		return nil, false
	}
	between := &cssTokenIterator{tokens: it.tokens, limit: end}
	between.tokenIndex = it.tokenIndex + 1
	it.tokenIndex = end + 1
	return between, true
}

// lexCss tokenizes css according to section 4 of
// http://dev.w3.org/csswg/css-syntax/
func lexCss(css string) *cssTokens {
	lexer := &cssLexer{css: css, cssLimit: len(css)}
	lexer.lex()
	return lexer.build()
}

// cssLexer tokenizes a string of CSS.
type cssLexer struct {
	css      string
	sb       []byte
	pos      int
	cssLimit int

	tokenTypes       []cssTokenType
	tokenBreaks      []int
	tokenBreaksLimit int

	// For each bracket, 2 ints: the token index of the bracket, and the token
	// index of its partner.  The array is sorted by the first int.  The second
	// int is -1 when the bracket has not yet been closed.
	brackets      []int
	bracketsLimit int
	// For each bracket that has not been closed, 2 ints: its index in brackets
	// and the character of its close bracket.  This is a bracket stack so the
	// array is sorted by the first int.
	open      []int
	openLimit int
	// For each kind of close bracket, how many brackets on open it would close,
	// so that a close bracket with no open partner is dropped without walking
	// the stack.
	openCounts [3]int
}

// bracketKind returns an index into openCounts for a close bracket character.
func bracketKind(closeBracket rune) int {
	switch closeBracket {
	case ')':
		return 0
	case ']':
		return 1
	case '}':
		return 2
	}
	panic("Invalid close bracket")
}

// openBracket records an open bracket, appending it to the output.
func (l *cssLexer) openBracket(bracketChar rune) cssTokenType {
	var close rune
	var typ cssTokenType
	switch bracketChar {
	case '(':
		close, typ = ')', cssLeftParen
	case '[':
		close, typ = ']', cssLeftSquare
	case '{':
		close, typ = '}', cssLeftCurly
	default:
		panic("Invalid open bracket")
	}
	l.brackets = expandIntsIfNecessary(l.brackets, l.bracketsLimit, 2)
	l.open = expandIntsIfNecessary(l.open, l.openLimit, 2)
	l.open[l.openLimit] = l.bracketsLimit
	l.openLimit++
	l.open[l.openLimit] = int(close)
	l.openLimit++
	l.openCounts[bracketKind(close)]++
	l.brackets[l.bracketsLimit] = l.tokenBreaksLimit
	l.bracketsLimit++
	l.brackets[l.bracketsLimit] = -1
	l.bracketsLimit++
	l.sb = append(l.sb, byte(bracketChar))
	return typ
}

// closeBracket records a close bracket, emitting any that were left unclosed.
func (l *cssLexer) closeBracket(bracketChar rune) {
	if l.openCounts[bracketKind(bracketChar)] == 0 {
		// Drop an orphaned close bracket.
		l.breakOutput()
		return
	}
	// The count says a partner is on the stack, so this walk ends at it.
	// The bound stays as a second line of defence: were the count ever to
	// drift from the stack, the bracket is dropped rather than the walk
	// reading off the bottom of the stack and throwing out of the
	// sanitizer.
	openLimitAfterClose := l.openLimit
	for {
		if openLimitAfterClose == 0 {
			l.breakOutput()
			return
		}
		openLimitAfterClose -= 2
		if rune(l.open[openLimitAfterClose+1]) == bracketChar {
			break
		}
	}
	l.closeBrackets(openLimitAfterClose)
}

// closeBrackets closes every open bracket above openLimitAfterClose.
func (l *cssLexer) closeBrackets(openLimitAfterClose int) {
	// Make sure we've got space on brackets.
	spaceNeeded := l.openLimit - openLimitAfterClose
	l.brackets = expandIntsIfNecessary(l.brackets, l.bracketsLimit, spaceNeeded)
	closeTokenIndex := l.tokenBreaksLimit
	for l.openLimit > openLimitAfterClose {
		// Pop the stack.
		l.openLimit--
		closeBracket := l.open[l.openLimit]
		l.openLimit--
		openBracketIndex := l.open[l.openLimit]
		l.openCounts[bracketKind(rune(closeBracket))]--
		openTokenIndex := l.brackets[openBracketIndex]
		// Update open bracket to point to its partner.
		l.brackets[openBracketIndex+1] = closeTokenIndex
		// Emit the close bracket.
		l.brackets[l.bracketsLimit] = closeTokenIndex
		l.bracketsLimit++
		l.brackets[l.bracketsLimit] = openTokenIndex
		l.bracketsLimit++
		l.sb = appendCodePoint(l.sb, rune(closeBracket))
		closeTokenIndex++
	}
}

// build returns the tokens lexed so far.
func (l *cssLexer) build() *cssTokens {
	// Close any still open brackets.
	startOfCloseBrackets := len(l.sb)
	l.closeBrackets(0)
	l.emitMergedTokens(startOfCloseBrackets, len(l.sb))

	if l.tokenTypes == nil {
		return &cssTokens{}
	}
	bracketsTrunc := truncateIntsOrShare(l.brackets, l.bracketsLimit)

	// Strip any trailing space off, since it may have been inserted by a
	// breakAfter call anyway.
	cssEnd := len(l.sb)
	if cssEnd > 0 && l.sb[cssEnd-1] == ' ' {
		cssEnd--
		l.tokenTypes = l.tokenTypes[:l.tokenBreaksLimit-1]
		l.tokenBreaksLimit--
	}
	normalizedCss := string(l.sb[:cssEnd])

	// Store the last character on the tokenBreaksList to simplify finding the
	// end of a token.
	l.tokenBreaks = expandIntsIfNecessary(l.tokenBreaks, l.tokenBreaksLimit, 1)
	l.tokenBreaks[l.tokenBreaksLimit] = len(normalizedCss)
	l.tokenBreaksLimit++

	return &cssTokens{
		normalizedCss: normalizedCss,
		brackets:      bracketsTrunc,
		tokenBreaks:   truncateIntsOrShare(l.tokenBreaks, l.tokenBreaksLimit),
		tokenTypes:    l.tokenTypes,
	}
}

// lex tokenizes the whole input.
func (l *cssLexer) lex() {
	// Fast-track no content.
	l.consumeIgnorable()
	l.sb = l.sb[:0]
	if l.pos == l.cssLimit {
		return
	}
	l.tokenTypes = []cssTokenType{}

	css, cssLimit := l.css, l.cssLimit
	for l.pos < cssLimit {
		// SPEC: 4. Tokenization
		// The output of the tokenization step is a stream of zero
		// or more of the following tokens: <ident>, <function>,
		// <at-keyword>, <hash>, <string>, <bad-string>, <url>,
		// <bad-url>, <delim>, <number>, <percentage>,
		// <dimension>, <unicode-range>, <include-match>,
		// <dash-match>, <prefix-match>, <suffix-match>,
		// <substring-match>, <column>, <whitespace>, <CDO>,
		// <CDC>, <colon>, <semicolon>, <comma>, <[>, <]>,
		// <(>, <)>, <{>, and <}>.

		// IMPLEMENTS: 4.3 Consume a token
		ch := runeAt(css, l.pos)
		startOfToken := l.pos
		startOfOutputToken := len(l.sb)
		var typ cssTokenType
		switch ch {
		case '\t', '\n', '\f', '\r', ' ', '\uFEFF':
			l.consumeIgnorable()
			typ = cssWhitespace
		case '/':
			lookahead := byteAtOr0(css, l.pos+1)
			if lookahead == '/' || lookahead == '*' {
				l.consumeIgnorable()
				typ = cssWhitespace
			} else {
				l.consumeDelim(ch)
				typ = cssDelim
			}
		case '<':
			if l.consumeIgnorable() { // <!--
				typ = cssWhitespace
			} else {
				l.consumeDelim('<')
				typ = cssDelim
			}
		case '>':
			l.breakOutput()
			l.sb = append(l.sb, '>')
			typ = cssDelim
			l.pos++
		case '@':
			if l.consumeAtKeyword() {
				typ = cssAt
			} else {
				l.consumeDelim(ch)
				typ = cssDelim
			}
		case '#':
			l.sb = append(l.sb, '#')
			if hashType, ok := l.consumeHash(); ok {
				typ = hashType
			} else {
				l.pos++
				l.sb = append(l.sb, ' ')
				typ = cssDelim
			}
		case '"', '\'':
			typ = l.consumeString()
		case 'U', 'u':
			// SPEC handle URL under "ident like token".
			if l.consumeUnicodeRange() {
				typ = cssUnicodeRange
			} else {
				typ, _ = l.consumeIdentOrURLFunction()
			}
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			typ = l.consumeNumberOrPercentageOrDimension()
		case '+', '-', '.':
			lookahead := byteAtOr0(css, l.pos+1)
			if isDecimal(lookahead) || (lookahead == '.' && l.pos+2 < cssLimit &&
				isDecimal(byteAtOr0(css, l.pos+2))) {
				typ = l.consumeNumberOrPercentageOrDimension()
			} else if ch == '+' {
				l.consumeDelim(ch)
				typ = cssDelim
			} else if ch == '-' {
				if l.consumeIgnorable() { // -->
					typ = cssWhitespace
				} else {
					if identType, ok := l.consumeIdentOrURLFunction(); ok {
						typ = identType
					} else {
						l.breakOutput()
						l.consumeDelim(ch)
						typ = cssDelim
					}
				}
			} else if isIdentPart(int(lookahead)) {
				// treat ".<IDENT>" as one token.
				l.sb = append(l.sb, '.')
				l.pos++
				l.consumeIdent(false)
				if l.pos != startOfToken+1 {
					typ = cssDotIdent
					if l.pos < cssLimit {
						next := byteAtOr0(css, l.pos)
						if next == '(' {
							// A dotted identifier followed by a parenthesis is
							// ambiguously a function.
							l.sb = append(l.sb, ' ')
						}
					}
				} else {
					typ = cssDelim
					l.sb = append(l.sb, ' ')
				}
			} else {
				l.consumeDelim('.')
				typ = cssDelim
			}
		case ':':
			l.consumeDelim(ch)
			typ = cssColon
		case ';':
			l.consumeDelim(ch)
			typ = cssSemicolon
		case ',':
			l.consumeDelim(ch)
			typ = cssComma
		case '[', '(', '{':
			typ = l.openBracket(ch)
			l.pos++
		case '}', ')', ']':
			l.closeBracket(ch)
			l.pos++
			// Use DELIM so that a later loop will split output into multiple
			// tokens since we may have inserted missing close brackets for
			// unclosed open brackets already on the stack.
			typ = cssDelim
		case '~', '|', '^', '$', '*':
			lookahead := byteAtOr0(css, l.pos+1)
			if lookahead == '=' {
				l.consumeMatch(ch)
				typ = cssMatch
			} else if ch == '|' && lookahead == '|' {
				l.consumeColumn()
				typ = cssColumn
			} else {
				l.consumeDelim(ch)
				typ = cssDelim
			}
		case '_':
			if identType, ok := l.consumeIdentOrURLFunction(); ok {
				typ = identType
			} else {
				l.pos++ // drop
				l.breakOutput()
				typ = cssWhitespace
			}
		case '\\':
			// Optimistically parse as an ident.
			if identType, ok := l.consumeIdentOrURLFunction(); ok {
				typ = identType
			} else {
				l.pos++ // drop
				l.breakOutput()
				typ = cssWhitespace
			}
		default:
			chlower := ch | 32
			if ('a' <= chlower && chlower <= 'z') || ch >= 0x80 {
				if identType, ok := l.consumeIdentOrURLFunction(); ok {
					typ = identType
				} else { // Occurs on undefined-codepoints.
					l.pos++
					l.breakOutput()
					typ = cssWhitespace
				}
			} else if ch > 0x20 {
				l.consumeDelim(ch)
				typ = cssDelim
			} else { // Ignore.
				l.consumeIgnorable()
				typ = cssWhitespace
			}
		}
		// Make progress even in the face of errors above.
		if l.pos == startOfToken {
			typ = cssWhitespace
			l.breakOutput()
			l.pos++
		}
		endOfOutputToken := len(l.sb)
		if endOfOutputToken > startOfOutputToken {
			if typ == cssDelim {
				l.emitMergedTokens(startOfOutputToken, endOfOutputToken)
			} else {
				if typ != cssWhitespace && l.sb[startOfOutputToken] == ' ' {
					l.emitToken(cssWhitespace, startOfOutputToken)
					startOfOutputToken++
				}
				l.emitToken(typ, startOfOutputToken)
				// Token emitters can emit a space after a token to avoid possible
				// merges with following tokens
				if typ != cssWhitespace {
					sbLen := len(l.sb)
					if startOfOutputToken+1 < sbLen && l.sb[sbLen-1] == ' ' {
						l.emitToken(cssWhitespace, sbLen-1)
					}
				}
			}
		}
	}
}

// emitMergedTokens handles breakOutput and merging of output tokens.
func (l *cssLexer) emitMergedTokens(start, end int) {
	// Handle breakOutput and merging of output tokens.
	for e := start; e < end; e++ {
		var delimType cssTokenType
		switch l.sb[e] {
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

// emitToken records the start of a token of the given type.
func (l *cssLexer) emitToken(typ cssTokenType, startOfOutputToken int) {
	if l.tokenBreaksLimit == 0 ||
		l.tokenBreaks[l.tokenBreaksLimit-1] != startOfOutputToken {
		l.tokenBreaks = expandIntsIfNecessary(l.tokenBreaks, l.tokenBreaksLimit, 1)
		l.tokenBreaks[l.tokenBreaksLimit] = startOfOutputToken
		l.tokenBreaksLimit++
		l.tokenTypes = append(l.tokenTypes, typ)
	}
}

// consumeDelim consumes a single delimiter character.
func (l *cssLexer) consumeDelim(ch rune) {
	l.sb = appendCodePoint(l.sb, ch)
	switch ch {
	// Prevent token merging.
	case '~', '|', '^', '$', '\\', '.', '+', '-', '@', '/', '<':
		l.sb = append(l.sb, ' ')
	}
	l.pos++
}

// consumeIgnorable consumes white-space and comments, reporting whether it
// consumed anything.
func (l *cssLexer) consumeIgnorable() bool {
	css, cssLimit := l.css, l.cssLimit
	posBefore := l.pos
	for l.pos < cssLimit {
		ch := runeAt(css, l.pos)
		if ch <= 0x20 || ch == '\uFEFF' {
			l.pos += runeLenAt(css, l.pos)
		} else if l.pos+1 >= cssLimit {
			break
		} else if ch == '/' {
			next := byteAtOr0(css, l.pos+1)
			if next == '*' {
				l.pos += 2
				for l.pos < cssLimit {
					ast := strings.IndexByte(css[l.pos:], '*')
					if ast < 0 {
						l.pos = cssLimit // Unclosed /* comment */
						break
					}
					ast += l.pos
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
					if isLineTerminator(runeAt(css, l.pos)) {
						break
					}
				}
			} else {
				break
			}
		} else if ch == '<' {
			if l.pos+3 < cssLimit && '!' == css[l.pos+1] &&
				'-' == css[l.pos+2] && '-' == css[l.pos+3] {
				l.pos += 4
			} else {
				break
			}
		} else if ch == '-' {
			if l.pos+2 < cssLimit && '-' == css[l.pos+1] && '>' == css[l.pos+2] {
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

// breakOutput inserts a space in the output unless it already ends with one, so
// that tokens cannot merge.
func (l *cssLexer) breakOutput() {
	if len(l.sb) > 0 && l.sb[len(l.sb)-1] != ' ' {
		l.sb = append(l.sb, ' ')
	}
}

// consumeColumn consumes a || token.
func (l *cssLexer) consumeColumn() {
	l.pos += 2
	l.sb = append(l.sb, "||"...)
}

// consumeMatch consumes an include-, dash-, prefix-, suffix- or
// substring-match token.
func (l *cssLexer) consumeMatch(ch rune) {
	l.pos += 2
	l.sb = appendCodePoint(l.sb, ch)
	l.sb = append(l.sb, '=')
}

// consumeIdent consumes an identifier, decoding escapes.
func (l *cssLexer) consumeIdent(allowFirstDigit bool) {
	cssLimit := l.cssLimit
	last := -1
	nCodepoints := 0
	sbAtStart := len(l.sb)
	posAtStart := l.pos
	for l.pos < cssLimit {
		posBefore := l.pos
		decoded := int(l.readCodepoint())
		if decoded == '\\' {
			decoded = l.consumeAndDecodeEscapeSequence()
		} else {
			l.pos += runeLenAt(l.css, l.pos)
		}
		if decoded >= 0 && isIdentPart(decoded) {
			if !allowFirstDigit && nCodepoints < 2 && '0' <= decoded && decoded <= '9' {
				// Don't allow encoded identifiers that look like numeric tokens
				// like \-1 or ones that start with an encoded decimal digit.
				if last == '-' || last == -1 {
					l.pos = posAtStart
					l.sb = l.sb[:sbAtStart]
					return
				}
			}
			l.sb = appendCodePoint(l.sb, rune(decoded))
			last = decoded
			nCodepoints++
		} else {
			l.pos = posBefore
			return
		}
	}
}

// consumeAtKeyword consumes an @<identifier> directive token, reporting
// whether it found one.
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

// consumeAndDecodeEscapeSequence consumes a backslash escape, returning the
// code point it denotes, or -1 if the escape is malformed.
func (l *cssLexer) consumeAndDecodeEscapeSequence() int {
	css, cssLimit := l.css, l.cssLimit
	if l.pos+1 >= cssLimit {
		return -1
	}
	esc := runeAt(css, l.pos+1)
	if isLineTerminator(esc) {
		return -1
	}
	escLower := esc | 32
	if ('0' <= esc && esc <= '9') || ('a' <= escLower && escLower <= 'f') {
		hexValue := 0
		hexStart := l.pos + 1
		hexLimit := minOf(l.pos+7, cssLimit)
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
			esc = runeAt(css, hexEnd)
			escLower = esc | 32
			if !(('0' <= esc && esc <= '9') ||
				('a' <= escLower && escLower <= 'f')) {
				break
			}
		}
		if !isDefinedRune(rune(hexValue)) {
			hexValue = 0xfffd
		}
		l.pos = hexEnd
		if l.pos < cssLimit {
			// A sequence of hex digits can be followed by a space that allows
			// so that code-point U+A followed by the letter 'b' can be rendered
			// as "\a b" since "\ab" specifies the single code-point U+AB.
			next := runeAt(css, l.pos)
			if next == ' ' || next == '\t' || isLineTerminator(next) {
				l.pos++
			}
		}
		return hexValue
	}
	l.pos += 2
	return int(esc)
}

// isHexEncoded reports whether a code point ends with a hex digit when encoded,
// so that a space is needed after it.
func isHexEncoded(codepoint int) bool {
	return 0 <= codepoint && codepoint < 63 &&
		0 != ((1<<uint(codepoint))&hexEncodedBitmask)
}

// hexEncodedBitmask holds the code points whose encoding ends in a hex digit.
var hexEncodedBitmask = (1 << 0) | lineTerminatorBitmask |
	(1 << '"') | (1 << '\'') | (1 << '&') | (1 << '<') | (1 << '>')

// encodeCharOntoOutput appends codepoint, escaping it as the CSS scheme
// requires, given the code point that preceded it.
func (l *cssLexer) encodeCharOntoOutput(codepoint, last int) {
	switch codepoint {
	case '\\':
		l.sb = append(l.sb, "\\\\"...)
	case 0:
		l.sb = append(l.sb, "\\0"...)
	case '\n':
		l.sb = append(l.sb, "\\a"...)
	case '\f':
		l.sb = append(l.sb, "\\c"...)
	case '\r':
		l.sb = append(l.sb, "\\d"...)
	case '"':
		l.sb = append(l.sb, "\\22"...)
	case '&':
		l.sb = append(l.sb, "\\26"...)
	case '\'':
		l.sb = append(l.sb, "\\27"...)
	case '<':
		l.sb = append(l.sb, "\\3c"...)
	case '>':
		l.sb = append(l.sb, "\\3e"...)
	// The set of escapes above that end with a hex digit must appear in
	// hexEncodedBitmask.
	case '-':
		l.sb = append(l.sb, '-')
	default:
		if isHexEncoded(last) &&
			// We need to put a space after a trailing hex digit if the
			// next encoded character on the output would be another hex
			// digit or a space character.  The other space characters
			// are handled above.
			(codepoint == ' ' || codepoint == '\t' ||
				('0' <= codepoint && codepoint <= '9') ||
				('a' <= (codepoint|32) && (codepoint|32) <= 'f')) {
			l.sb = append(l.sb, ' ')
		}
		l.sb = appendCodePoint(l.sb, rune(codepoint))
	}
}

// consumeNumberOrPercentageOrDimension consumes a numeric token, normalizing
// the number and its unit.
func (l *cssLexer) consumeNumberOrPercentageOrDimension() cssTokenType {
	css, cssLimit := l.css, l.cssLimit
	isZero := true
	intStart := l.pos
	if intStart < cssLimit {
		ch := runeAt(css, intStart)
		if ch == '-' || ch == '+' {
			intStart++
		}
	}
	// Find the integer part after any sign.
	intEnd := intStart
	for ; intEnd < cssLimit; intEnd++ {
		ch := runeAt(css, intEnd)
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
	if fractionEnd < cssLimit && '.' == runeAt(css, fractionEnd) {
		fractionEnd++
		for ; fractionEnd < cssLimit; fractionEnd++ {
			ch := runeAt(css, fractionEnd)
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
	if exponentStart < cssLimit && 'e' == (runeAt(css, exponentStart)|32) {
		// 'e' and 'E' in "5e-f" for a
		exponentEnd = exponentStart + 1
		if exponentEnd < cssLimit {
			ch := runeAt(css, exponentEnd)
			if ch == '+' || ch == '-' {
				exponentEnd++
			}
		}
		exponentIntStart = exponentEnd
		for ; exponentEnd < cssLimit; exponentEnd++ {
			ch := runeAt(css, exponentEnd)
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
	for unitStart < cssLimit {
		ch := runeAt(css, unitStart)
		if ch == ' ' || isLineTerminator(ch) {
			unitStart++
		} else {
			break
		}
	}

	if len(l.sb) != 0 && isIdentPart(lastUnit(l.sb)) {
		l.sb = append(l.sb, ' ')
	}
	// Normalize the number onto the buffer.
	// We will normalize the unit later.
	// Skip the sign if it is positive.
	if intStart != l.pos && '-' == runeAt(css, l.pos) && !isZero {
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
			if '-' == runeAt(css, exponentIntStart-1) {
				l.sb = append(l.sb, '-')
			}
			for exponentIntStart < exponentEnd && css[exponentIntStart] == '0' {
				exponentIntStart++
			}
			l.sb = append(l.sb, css[exponentIntStart:exponentEnd]...)
		}
	}

	var unitEnd int
	typ := cssNumber
	if unitStart < cssLimit && '%' == runeAt(css, unitStart) {
		unitEnd = unitStart + 1
		typ = cssPercentage
		l.sb = append(l.sb, '%')
	} else {
		// The grammar says that any identifier following a number is a unit.
		bufferBeforeUnit := len(l.sb)
		l.pos = unitStart
		l.consumeIdent(false)
		bufferAfterUnit := len(l.sb)
		knownUnit := isWellKnownUnit(l.sb, bufferBeforeUnit, bufferAfterUnit)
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
			unitEnd, unitStart = exponentEnd, exponentEnd
			l.sb = l.sb[:bufferBeforeUnit]
		}
		switch {
		case unitStart == unitEnd:
			typ = cssNumber
		case knownUnit:
			typ = cssDimension
		default:
			typ = cssBadDimension
		}
	}
	l.pos = unitEnd
	if typ != cssPercentage && l.pos < cssLimit && runeAt(css, l.pos) == '.' {
		l.sb = append(l.sb, ' ')
	}
	return typ
}

// consumeString consumes a quoted string token, returning the type of token it
// found: a STRING, or WHITESPACE for a bad string.
func (l *cssLexer) consumeString() cssTokenType {
	css, cssLimit := l.css, l.cssLimit

	delim := runeAt(css, l.pos)
	l.pos++
	startOfStringOnOutput := len(l.sb)
	l.sb = append(l.sb, '\'')
	last := -1
	closed := false
	for l.pos < cssLimit {
		ch := runeAt(css, l.pos)
		if ch == delim {
			l.pos++
			closed = true
			break
		}
		if isLineTerminator(ch) {
			break
		}
		decoded := int(ch)
		if ch == '\\' {
			if l.pos+1 < cssLimit && isLineTerminator(runeAt(css, l.pos+1)) {
				// consume it but generate no tokens.
				// Lookahead to treat a \r\n sequence as one line-terminator.
				if l.pos+2 < cssLimit &&
					runeAt(css, l.pos+1) == '\r' && runeAt(css, l.pos+2) == '\n' {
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
			l.pos += runeLenAt(css, l.pos)
		}
		l.encodeCharOntoOutput(decoded, last)
		last = decoded
	}
	if closed {
		l.sb = append(l.sb, '\'')
		return cssString
	}
	// Drop <bad-string>s
	l.sb = l.sb[:startOfStringOnOutput]
	l.breakOutput()
	return cssWhitespace
}

// consumeHash consumes a hash token, reporting whether it found one.
func (l *cssLexer) consumeHash() (cssTokenType, bool) {
	l.pos++
	beforeIdent := l.pos
	l.consumeIdent(true)
	if l.pos == beforeIdent {
		l.pos = beforeIdent - 1
		return 0, false
	}
	for i := beforeIdent; i < l.pos; i++ {
		chLower := runeAt(l.css, i) | 32
		if !(('0' <= chLower && chLower <= '9') ||
			('a' <= chLower && chLower <= 'f')) {
			return cssHashID, true
		}
	}
	return cssHashUnrestricted, true
}

// consumeUnicodeRange consumes a U+<hex-or-qmark> token, reporting whether it
// found one.
func (l *cssLexer) consumeUnicodeRange() bool {
	css, cssLimit := l.css, l.cssLimit
	start := l.pos
	startOfOutput := len(l.sb)
	l.pos++
	if l.pos == cssLimit || runeAt(css, l.pos) != '+' {
		l.pos = start
		l.sb = l.sb[:startOfOutput]
		return false
	}
	l.pos++
	l.sb = append(l.sb, "U+"...)
	numStartDigits := 0
	for l.pos < cssLimit && numStartDigits < 6 {
		chLower := runeAt(css, l.pos) | 32
		if ('0' <= chLower && chLower <= '9') ||
			('a' <= chLower && chLower <= 'f') {
			l.sb = append(l.sb, byte(chLower))
			numStartDigits++
			l.pos++
		} else {
			break
		}
	}
	if numStartDigits == 0 {
		l.pos = start
		l.sb = l.sb[:startOfOutput]
		return false
	}
	hasQmark := false
	for l.pos < cssLimit && numStartDigits < 6 && runeAt(css, l.pos) == '?' {
		hasQmark = true
		l.sb = append(l.sb, '?')
		numStartDigits++
		l.pos++
	}
	if l.pos < cssLimit && runeAt(css, l.pos) == '-' {
		if !hasQmark {
			// Look for end of range.
			l.pos++
			startOfDash := len(l.sb)
			l.sb = append(l.sb, '-')
			numEndDigits := 0
			for l.pos < cssLimit && numEndDigits < 6 {
				chLower := runeAt(css, l.pos) | 32
				if ('0' <= chLower && chLower <= '9') ||
					('a' <= chLower && chLower <= 'f') {
					numEndDigits++
					l.pos++
					l.sb = append(l.sb, byte(chLower))
				} else {
					break
				}
			}
			if numEndDigits == 0 {
				// Not a range after all.  Back up over the '-' so it is lexed
				// as its own token, and drop it from the output as well, so
				// that it is not emitted twice.  Emitting it as part of the
				// range meant "U+a-x" normalized to "U+a- -x", which is not
				// idempotent (issue #245).  A trailing space keeps the range
				// from merging with whatever follows.
				l.pos--
				l.sb = l.sb[:startOfDash]
				l.sb = append(l.sb, ' ')
			}
		} else {
			l.sb = append(l.sb, ' ')
		}
	}
	return true
}

// consumeIdentOrURLFunction consumes an identifier, a function name, or a URL
// token, reporting whether it found one.
func (l *cssLexer) consumeIdentOrURLFunction() (cssTokenType, bool) {
	bufferStart := len(l.sb)
	posBefore := l.pos
	l.consumeIdent(false)
	if l.pos == posBefore {
		return 0, false
	}
	parenAfter := l.pos < l.cssLimit && runeAt(l.css, l.pos) == '('
	if len(l.sb)-bufferStart == 3 &&
		'u' == (l.sb[bufferStart]|32) &&
		'r' == (l.sb[bufferStart+1]|32) &&
		'l' == (l.sb[bufferStart+2]|32) {
		if parenAfter && l.consumeURLValue() {
			l.sb[bufferStart] = 'u'
			l.sb[bufferStart+1] = 'r'
			l.sb[bufferStart+2] = 'l'
			return cssURL, true
		}
		l.sb = l.sb[:bufferStart]
		l.breakOutput()
		return cssWhitespace, true
	} else if parenAfter {
		l.openBracket('(')
		l.pos++
		return cssFunction, true
	} else {
		if l.pos+1 < l.cssLimit && '.' == runeAt(l.css, l.pos) {
			// Prevent merging of ident and number as in
			//     border:solid.1cm black
			// when .1 is rewritten to 0.1 becoming
			//     border:solid0.1cm black
			next := runeAt(l.css, l.pos+1)
			if '0' <= next && next <= '9' {
				l.sb = append(l.sb, ' ')
			}
		}
		return cssIdent, true
	}
}

// consumeURLValue consumes the value of a url(...) token, reporting whether it
// found a well-formed one.
func (l *cssLexer) consumeURLValue() bool {
	css, cssLimit := l.css, l.cssLimit
	if l.pos == cssLimit || runeAt(css, l.pos) != '(' {
		return false
	}
	l.pos++
	// skip space.
	for ; l.pos < cssLimit; l.pos++ {
		ch := runeAt(css, l.pos)
		if ch != ' ' && !isLineTerminator(ch) {
			break
		}
	}
	// Find the value.
	var delim rune
	if l.pos < cssLimit {
		ch := runeAt(css, l.pos)
		if ch == '"' || ch == '\'' {
			delim = ch
			l.pos++
		} else {
			delim = 0
		}
	} else {
		return false
	}
	l.sb = append(l.sb, "('"...)
	for l.pos < cssLimit {
		decoded := int(l.readCodepoint())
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
			l.pos += runeLenAt(css, l.pos)
		}
		// Any character not in the RFC 3986 safe set is %-encoded.
		l.sb = appendPercentEncoded(l.sb, decoded)
	}
	// skip space.
	for ; l.pos < cssLimit; l.pos++ {
		ch := runeAt(css, l.pos)
		if ch != ' ' && !isLineTerminator(ch) {
			break
		}
	}
	if l.pos < cssLimit && runeAt(css, l.pos) == ')' {
		l.pos++
	} else {
		// broken-url
	}
	l.sb = append(l.sb, "')"...)
	return true
}

// readCodepoint returns the code point at pos, leaving pos at the start of the
// last unit of it.
func (l *cssLexer) readCodepoint() rune {
	return runeAt(l.css, l.pos)
}

// isIdentPart reports whether a code point can appear in an identifier.
func isIdentPart(cp int) bool {
	if cp >= 0x80 {
		return isDefinedRune(rune(cp)) && cp != 0xFEFF
	}
	return identPartASCII[cp]
}

// isDecimal reports whether ch is a decimal digit.
func isDecimal(ch byte) bool { return '0' <= ch && ch <= '9' }

// identPartASCII holds the ASCII code points that can appear in an identifier.
var identPartASCII = func() [128]bool {
	var t [128]bool
	for i := '0'; i <= '9'; i++ {
		t[i] = true
	}
	for i := 'A'; i <= 'Z'; i++ {
		t[i] = true
	}
	for i := 'a'; i <= 'z'; i++ {
		t[i] = true
	}
	t['_'] = true
	t['-'] = true
	return t
}()

// lineTerminatorBitmask holds the line terminator code points.
const lineTerminatorBitmask = (1 << '\n') | (1 << '\r') | (1 << '\f')

// isLineTerminator reports whether ch ends a line.
func isLineTerminator(ch rune) bool {
	return ch < 0x20 && 0 != (lineTerminatorBitmask&(1<<uint(ch)))
}

// expandIntsIfNecessary grows arr so that it can hold needed more ints.
func expandIntsIfNecessary(arr []int, limit, needed int) []int {
	neededLength := limit + needed
	length := len(arr)
	if length >= neededLength {
		return arr
	}
	newLength := 16
	if neededLength > newLength {
		newLength = neededLength
	}
	if length*2 > newLength {
		newLength = length * 2
	}
	newArr := make([]int, newLength)
	copy(newArr, arr[:limit])
	return newArr
}

// truncateIntsOrShare returns the first limit ints of arr.
func truncateIntsOrShare(arr []int, limit int) []int {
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

// The kinds of unit a CSS dimension can carry.
const (
	lengthUnitType     = 0
	angleUnitType      = 1
	timeUnitType       = 2
	frequencyUnitType  = 3
	resolutionUnitType = 4
)

// unitTrie holds the well-known CSS units.
// See http://dev.w3.org/csswg/css-values/#lengths and
// http://dev.w3.org/csswg/css-values/#other-units
var unitTrie = newTrie(map[string]int{
	"em":   lengthUnitType,
	"ex":   lengthUnitType,
	"ch":   lengthUnitType, // Width of zero character
	"rem":  lengthUnitType, // Root element font-size
	"vh":   lengthUnitType,
	"vw":   lengthUnitType,
	"vmin": lengthUnitType,
	"vmax": lengthUnitType,
	// Grid track flex factor.  Only meaningful in grid-template-* values,
	// which are not in the default schema, but the lexer has to recognize the
	// unit for a policy that opts into grid to see "1fr" at all.
	"fr":   lengthUnitType,
	"px":   lengthUnitType,
	"mm":   lengthUnitType,
	"cm":   lengthUnitType,
	"in":   lengthUnitType,
	"pt":   lengthUnitType,
	"pc":   lengthUnitType,
	"deg":  angleUnitType,
	"rad":  angleUnitType,
	"grad": angleUnitType,
	"turn": angleUnitType,
	"s":    timeUnitType,
	"ms":   timeUnitType,
	"hz":   frequencyUnitType,
	"khz":  frequencyUnitType,
	"dpi":  resolutionUnitType,
	"dpcm": resolutionUnitType,
	"dppx": resolutionUnitType,
})

// isWellKnownUnit reports whether s[start:end] is a well-known CSS unit.
func isWellKnownUnit(s []byte, start, end int) bool {
	if start == end {
		return false
	}
	t := unitTrie
	for i := start; i < end; i++ {
		ch := s[i]
		if 'A' <= ch && ch <= 'Z' {
			ch |= 32
		}
		t = t.lookupRune(rune(ch))
		if t == nil {
			return false
		}
	}
	return t.isTerminal()
}

// isWellKnownUnitString reports whether s is a well-known CSS unit.
func isWellKnownUnitString(s string) bool {
	return isWellKnownUnit([]byte(s), 0, len(s))
}

// urlSafe holds the characters that may appear in a URL without encoding.
// From RFC 3986: unreserved = ALPHA / DIGIT / "-" / "." / "_" / "~";
// gen-delims = ":" / "/" / "?" / "#" / "[" / "]" / "@";
// sub-delims = "!" / "$" / "&" / "'" / "(" / ")" / "*" / "+" / "," / ";" / "=".
var urlSafe = func() [128]bool {
	var t [128]bool
	for i := 'A'; i <= 'Z'; i++ {
		t[i] = true
	}
	for i := 'a'; i <= 'z'; i++ {
		t[i] = true
	}
	for i := '0'; i <= '9'; i++ {
		t[i] = true
	}
	t['-'] = true
	t['.'] = true
	t['_'] = true
	t['~'] = true
	t[':'] = true
	t['/'] = true
	t['?'] = true
	t['#'] = true
	t['['] = true
	t[']'] = true
	t['@'] = true
	t['!'] = true
	t['$'] = true
	t['&'] = true
	// Only used in obsolete mark rule and special in unquoted URLs or comment
	// delimiters.
	// t['\''] = true
	// t['('] = true
	// t[')'] = true
	// t['*'] = true
	t['+'] = true
	t[','] = true
	t[';'] = true
	t['='] = true
	// % is used to encode unsafe octets.
	t['%'] = true
	return t
}()

// hexDigits holds the digits used for percent encoding.
const hexDigits = "0123456789abcdef"

// appendPercentEncoded appends the percent-encoded form of decoded, which is
// a code point in a URL, to sb.
func appendPercentEncoded(sb []byte, decoded int) []byte {
	if decoded < len(urlSafe) && urlSafe[decoded] {
		return appendCodePoint(sb, rune(decoded))
	}
	var octets [4]byte
	n := 0
	switch {
	case decoded < 0x80:
		octets[0] = byte(decoded)
		n = 1
	case decoded < 0x800:
		octets[0] = 0xc0 | byte((decoded>>6)&0x1f)
		octets[1] = 0x80 | byte(decoded&0x3f)
		n = 2
	case decoded < 0x10000:
		octets[0] = 0xe0 | byte((decoded>>12)&0xf)
		octets[1] = 0x80 | byte((decoded>>6)&0x3f)
		octets[2] = 0x80 | byte(decoded&0x3f)
		n = 3
	default:
		octets[0] = 0xf0 | byte((decoded>>18)&0x7)
		octets[1] = 0x80 | byte((decoded>>12)&0x3f)
		octets[2] = 0x80 | byte((decoded>>6)&0x3f)
		octets[3] = 0x80 | byte(decoded&0x3f)
		n = 4
	}
	for i := 0; i < n; i++ {
		sb = append(sb, '%', hexDigits[(octets[i]>>4)&0xf], hexDigits[octets[i]&0xf])
	}
	return sb
}

// appendCodePoint appends the UTF-8 encoding of r to sb.
func appendCodePoint(sb []byte, r rune) []byte {
	var buf [4]byte
	n := utf8.EncodeRune(buf[:], r)
	return append(sb, buf[:n]...)
}

// runeAt returns the rune starting at the i'th byte of s.
func runeAt(s string, i int) rune {
	if i < 0 || i >= len(s) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(s[i:])
	return r
}

// lastUnit returns the code unit the original would see at the end of sb.  The
// original reads UTF-16 code units, so the last half of a surrogate pair counts
// as a unit; such a unit is always a defined code point, so the caller's
// isIdentPart agrees with the original's.
func lastUnit(sb []byte) int {
	if len(sb) == 0 {
		return -1
	}
	r, _ := utf8.DecodeLastRune(sb)
	if r >= 0x10000 {
		return 0xDC00
	}
	return int(r)
}

// byteAtOr0 returns the byte at i, or 0 if i is out of range.
func byteAtOr0(s string, i int) byte {
	if i < 0 || i >= len(s) {
		return 0
	}
	return s[i]
}

// runeLenAt returns the number of bytes the rune at i occupies.
func runeLenAt(s string, i int) int {
	if i < 0 || i >= len(s) {
		return 0
	}
	_, size := utf8.DecodeRuneInString(s[i:])
	if size == 0 {
		return 1
	}
	return size
}

// minOf returns the smaller of a and b.
func minOf(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// codePointRange is a range of assigned code points.
type codePointRange struct {
	lo, hi rune
}

// definedRanges holds the code points that the Unicode standard assigns, which
// is what the original's Character.isDefined reports.
var definedRanges = sync.OnceValue(func() []codePointRange {
	var rs []codePointRange
	for _, table := range unicode.Categories {
		for _, r := range table.R16 {
			rs = append(rs, codePointRange{rune(r.Lo), rune(r.Hi)})
		}
		for _, r := range table.R32 {
			rs = append(rs, codePointRange{rune(r.Lo), rune(r.Hi)})
		}
	}
	// Sort and merge the ranges so that lookup can binary search.
	sort.Slice(rs, func(i, j int) bool {
		if rs[i].lo != rs[j].lo {
			return rs[i].lo < rs[j].lo
		}
		return rs[i].hi < rs[j].hi
	})
	merged := rs[:0]
	for _, r := range rs {
		if n := len(merged); n > 0 &&
			r.lo <= merged[n-1].hi+1 {
			if r.hi > merged[n-1].hi {
				merged[n-1].hi = r.hi
			}
			continue
		}
		merged = append(merged, r)
	}
	return merged
})

// isDefinedRune reports whether the Unicode standard assigns r.
func isDefinedRune(r rune) bool {
	if r < 0 {
		return false
	}
	if r <= 0x7f {
		// The ASCII range is fully assigned in the tables' complement, but
		// include the C0 controls, which Java also counts as defined.
		return true
	}
	if r >= 0xd800 && r <= 0xdfff {
		// Surrogate code points are assigned, as the original reports.
		return true
	}
	rs := definedRanges()
	// Binary search for the range holding r.
	lo, hi := 0, len(rs)
	for lo < hi {
		mid := (lo + hi) / 2
		if rs[mid].hi < r {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo < len(rs) && rs[lo].lo <= r
}
