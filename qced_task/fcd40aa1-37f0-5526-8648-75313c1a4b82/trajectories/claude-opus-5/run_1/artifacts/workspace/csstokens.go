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
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
// FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitizer

import (
	"unicode"
	"unicode/utf8"
)

// cssTokenType enumerates the kinds of CSS token the lexer produces.
type cssTokenType int

const (
	// cssIdent is an identifier.
	cssIdent cssTokenType = iota
	// cssDotIdent is an identifier prefixed with a period.
	cssDotIdent
	// cssFunction is a function name and opening bracket.
	cssFunction
	// cssAt is an "@<identifier>" directive token.
	cssAt
	// cssHashID is a hash token that contains non-hex characters.
	cssHashID
	// cssHashUnrestricted is a hash token that could be a colour literal.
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
	// cssUnicodeRange is "U+<hex-or-qmark>".
	cssUnicodeRange
	// cssMatch is an attribute matching operator like "|=".
	cssMatch
	// cssColumn is "||".
	cssColumn
	// cssWhitespace is a run of white-space, comment, CDO, and CDC tokens.
	cssWhitespace
	// cssColon is ":".
	cssColon
	// cssSemicolon is ";".
	cssSemicolon
	// cssComma is ",".
	cssComma
	// cssLeftSquare is "[".
	cssLeftSquare
	// cssRightSquare is "]".
	cssRightSquare
	// cssLeftParen is "(".
	cssLeftParen
	// cssRightParen is ")".
	cssRightParen
	// cssLeftCurly is "{".
	cssLeftCurly
	// cssRightCurly is "}".
	cssRightCurly
	// cssNoToken stands for the absence of a token type, where Java used
	// null.
	cssNoToken
)

// cssTokens holds a normalized CSS string and the tokens it breaks into.
type cssTokens struct {
	normalizedCSS string
	brackets      *cssBrackets
	tokenBreaks   []int
	tokenTypes    []cssTokenType
}

// lexCSS breaks the CSS into tokens, normalizing it as it goes.
func lexCSS(css string) *cssTokens {
	lexer := newCSSLexer(css)
	lexer.lex()
	return lexer.build()
}

// iterator returns a cursor over all the tokens.
func (t *cssTokens) iterator() *cssTokenIterator {
	return &cssTokenIterator{tokens: t, limit: len(t.tokenTypes)}
}

// cssTokenIterator is a cursor into a list of tokens.
type cssTokenIterator struct {
	tokens     *cssTokens
	tokenIndex int
	limit      int
}

// hasNext reports whether a token remains.
func (it *cssTokenIterator) hasNext() bool { return it.hasToken() }

// next returns the current token and advances.
func (it *cssTokenIterator) next() string {
	token := it.token()
	it.advance()
	return token
}

// spliceToEnd returns a cursor over the tokens between the bracket at the
// cursor and its partner, and moves the cursor past the partner.  It returns
// nil if the bracket has no partner.
func (it *cssTokenIterator) spliceToEnd() *cssTokenIterator {
	end := it.tokens.brackets.partner(it.tokenIndex)
	if end < 0 {
		return nil
	}
	between := &cssTokenIterator{tokens: it.tokens, tokenIndex: it.tokenIndex + 1, limit: end}
	it.tokenIndex = end + 1
	return between
}

// tokenIndexValue is the index of the current token.
func (it *cssTokenIterator) tokenIndexValue() int { return it.tokenIndex }

// startOffset is the offset of the current token in the normalized CSS.
func (it *cssTokenIterator) startOffset() int { return it.tokens.tokenBreaks[it.tokenIndex] }

// endOffset is the offset just past the current token.
func (it *cssTokenIterator) endOffset() int { return it.tokens.tokenBreaks[it.tokenIndex+1] }

// token is the text of the current token.
func (it *cssTokenIterator) token() string {
	return it.tokens.normalizedCSS[it.startOffset():it.endOffset()]
}

// hasToken reports whether the cursor is on a token.
func (it *cssTokenIterator) hasToken() bool { return it.tokenIndex < it.limit }

// hasTokenAfterSpace skips any white-space and reports whether a token
// remains.
func (it *cssTokenIterator) hasTokenAfterSpace() bool {
	for it.hasToken() {
		if it.typ() != cssWhitespace {
			return true
		}
		it.advance()
	}
	return false
}

// typ is the type of the current token.
func (it *cssTokenIterator) typ() cssTokenType { return it.tokens.tokenTypes[it.tokenIndex] }

// seek moves the cursor to the given token index.
func (it *cssTokenIterator) seek(newTokenIndex int) { it.tokenIndex = newTokenIndex }

// advance moves the cursor to the next token.
func (it *cssTokenIterator) advance() { it.tokenIndex++ }

// cssBrackets relates the index of a bracket token to that of its partner.
// Its entries are pairs sorted by the first element.
type cssBrackets struct {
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
	left, right := 0, len(b.brackets)>>1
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

// cssLexer normalizes and tokenizes CSS.
type cssLexer struct {
	css      string
	sb       textBuffer
	pos      int
	cssLimit int
	// tokenTypes is nil until the first token is emitted.
	tokenTypes  []cssTokenType
	hasTokens   bool
	tokenBreaks []int
	brackets    []int
	open        []int
	openCounts  [3]int
}

func newCSSLexer(css string) *cssLexer {
	return &cssLexer{css: css, cssLimit: len(css)}
}

// bracketKind is an index into openCounts for a close bracket character.
func bracketKind(closeBracket byte) int {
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

func (l *cssLexer) openBracket(bracketChar byte) cssTokenType {
	var closeBracket byte
	var typ cssTokenType
	switch bracketChar {
	case '(':
		closeBracket, typ = ')', cssLeftParen
	case '[':
		closeBracket, typ = ']', cssLeftSquare
	case '{':
		closeBracket, typ = '}', cssLeftCurly
	default:
		panic("invalid open bracket")
	}
	l.open = append(l.open, len(l.brackets), int(closeBracket))
	l.openCounts[bracketKind(closeBracket)]++
	l.brackets = append(l.brackets, len(l.tokenBreaks), -1)
	l.sb.appendByte(bracketChar)
	return typ
}

func (l *cssLexer) closeBracket(bracketChar byte) {
	if l.openCounts[bracketKind(bracketChar)] == 0 {
		l.breakOutput()
		return
	}
	openLimitAfterClose := len(l.open)
	for {
		if openLimitAfterClose == 0 {
			l.breakOutput()
			return
		}
		openLimitAfterClose -= 2
		if int(bracketChar) == l.open[openLimitAfterClose+1] {
			break
		}
	}
	l.closeBrackets(openLimitAfterClose)
}

func (l *cssLexer) closeBrackets(openLimitAfterClose int) {
	closeTokenIndex := len(l.tokenBreaks)
	for len(l.open) > openLimitAfterClose {
		closeBracket := l.open[len(l.open)-1]
		openBracketIndex := l.open[len(l.open)-2]
		l.open = l.open[:len(l.open)-2]
		l.openCounts[bracketKind(byte(closeBracket))]--
		openTokenIndex := l.brackets[openBracketIndex]
		l.brackets[openBracketIndex+1] = closeTokenIndex
		l.brackets = append(l.brackets, closeTokenIndex, openTokenIndex)
		l.sb.appendCodePoint(rune(closeBracket))
		closeTokenIndex++
	}
}

func (l *cssLexer) build() *cssTokens {
	startOfCloseBrackets := l.sb.length()
	l.closeBrackets(0)
	l.emitMergedTokens(startOfCloseBrackets, l.sb.length())
	if !l.hasTokens {
		return &cssTokens{brackets: &cssBrackets{}}
	}
	cssEnd := l.sb.length()
	if cssEnd > 0 && l.sb.charAt(cssEnd-1) == ' ' {
		cssEnd--
		l.tokenBreaks = l.tokenBreaks[:len(l.tokenBreaks)-1]
		l.tokenTypes = l.tokenTypes[:len(l.tokenTypes)-1]
	}
	normalizedCSS := l.sb.substring(0, cssEnd)
	l.tokenBreaks = append(l.tokenBreaks, len(normalizedCSS))
	return &cssTokens{
		normalizedCSS: normalizedCSS,
		brackets:      &cssBrackets{brackets: l.brackets},
		tokenBreaks:   l.tokenBreaks,
		tokenTypes:    l.tokenTypes,
	}
}

func (l *cssLexer) lex() {
	l.consumeIgnorable()
	l.sb.setLength(0)
	if l.pos == l.cssLimit {
		return
	}
	l.hasTokens = true
	css := l.css
	cssLimit := l.cssLimit
	for l.pos < cssLimit {
		ch := css[l.pos]
		startOfToken := l.pos
		startOfOutputToken := l.sb.length()
		typ := cssNoToken
		switch ch {
		case '\t', '\n', '\f', '\r', ' ':
			l.consumeIgnorable()
			typ = cssWhitespace
		case '/':
			var lookahead byte
			if l.pos+1 < cssLimit {
				lookahead = css[l.pos+1]
			}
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
			l.sb.appendByte('>')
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
			l.sb.appendByte('#')
			hashType := l.consumeHash()
			if hashType != cssNoToken {
				typ = hashType
			} else {
				l.pos++
				l.sb.appendByte(' ')
				typ = cssDelim
			}
		case '"', '\'':
			typ = l.consumeString()
		case 'U', 'u':
			if l.consumeUnicodeRange() {
				typ = cssUnicodeRange
			} else {
				typ = l.consumeIdentOrURLOrFunction()
			}
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			typ = l.consumeNumberOrPercentageOrDimension()
		case '+', '-', '.':
			var lookahead byte
			if l.pos+1 < cssLimit {
				lookahead = css[l.pos+1]
			}
			switch {
			case isDecimalByte(lookahead) ||
				(lookahead == '.' && l.pos+2 < cssLimit && isDecimalByte(css[l.pos+2])):
				typ = l.consumeNumberOrPercentageOrDimension()
			case ch == '+':
				l.consumeDelim(ch)
				typ = cssDelim
			case ch == '-':
				if l.consumeIgnorable() { // -->
					typ = cssWhitespace
				} else {
					identType := l.consumeIdentOrURLOrFunction()
					if identType == cssNoToken {
						l.breakOutput()
						l.consumeDelim(ch)
						typ = cssDelim
					} else {
						typ = identType
					}
				}
			case isIdentPart(rune(lookahead)):
				l.sb.appendByte('.')
				l.pos++
				l.consumeIdent(false)
				if l.pos != startOfToken+1 {
					typ = cssDotIdent
					if l.pos < cssLimit && css[l.pos] == '(' {
						l.sb.appendByte(' ')
					}
				} else {
					typ = cssDelim
					l.sb.appendByte(' ')
				}
			default:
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
			typ = cssDelim
		case '~', '|', '^', '$', '*':
			var lookahead byte
			if l.pos+1 < cssLimit {
				lookahead = css[l.pos+1]
			}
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
			identType := l.consumeIdentOrURLOrFunction()
			if identType != cssNoToken {
				typ = identType
			} else {
				l.pos++ // drop
				l.breakOutput()
				typ = cssWhitespace
			}
		case '\\':
			identType := l.consumeIdentOrURLOrFunction()
			if identType == cssNoToken {
				l.pos++ // drop
				l.breakOutput()
				typ = cssWhitespace
			} else {
				typ = identType
			}
		default:
			chlower := ch | 32
			if 'a' <= chlower && chlower <= 'z' || ch >= 0x80 {
				identType := l.consumeIdentOrURLOrFunction()
				if identType != cssNoToken {
					typ = identType
				} else { // Occurs on undefined code points.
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
		if typ == cssNoToken && l.pos == startOfToken {
			typ = cssWhitespace
			l.breakOutput()
			l.pos++
		}
		if l.pos <= startOfToken {
			// Every branch above consumes at least one character; stop rather
			// than loop forever if one does not.
			l.pos = startOfToken + 1
		}
		endOfOutputToken := l.sb.length()
		if endOfOutputToken > startOfOutputToken {
			if typ == cssDelim {
				l.emitMergedTokens(startOfOutputToken, endOfOutputToken)
			} else {
				if typ != cssWhitespace && l.sb.charAt(startOfOutputToken) == ' ' {
					l.emitToken(cssWhitespace, startOfOutputToken)
					startOfOutputToken++
				}
				l.emitToken(typ, startOfOutputToken)
				if typ != cssWhitespace {
					sbLen := l.sb.length()
					if startOfOutputToken+1 < sbLen && l.sb.charAt(sbLen-1) == ' ' {
						l.emitToken(cssWhitespace, sbLen-1)
					}
				}
			}
		}
	}
}

func (l *cssLexer) emitMergedTokens(start, end int) {
	for e := start; e < end; e++ {
		var delimType cssTokenType
		switch l.sb.charAt(e) {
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

func (l *cssLexer) emitToken(typ cssTokenType, startOfOutputToken int) {
	if len(l.tokenBreaks) == 0 || l.tokenBreaks[len(l.tokenBreaks)-1] != startOfOutputToken {
		l.tokenBreaks = append(l.tokenBreaks, startOfOutputToken)
		l.tokenTypes = append(l.tokenTypes, typ)
	}
}

func (l *cssLexer) consumeDelim(ch byte) {
	l.sb.appendByte(ch)
	switch ch {
	case '~', '|', '^', '$', '\\', '.', '+', '-', '@', '/', '<':
		l.sb.appendByte(' ')
	}
	l.pos++
}

func (l *cssLexer) consumeIgnorable() bool {
	css := l.css
	cssLimit := l.cssLimit
	posBefore := l.pos
	for l.pos < cssLimit {
		ch, size := utf8.DecodeRuneInString(css[l.pos:])
		if ch <= 0x20 || ch == '\ufeff' {
			l.pos += size
		} else if l.pos+1 == cssLimit {
			break
		} else if ch == '/' {
			next := css[l.pos+1]
			if next == '*' {
				l.pos += 2
				for l.pos < cssLimit {
					ast := indexByteFrom(css, '*', l.pos)
					if ast < 0 {
						l.pos = cssLimit // Unclosed /* comment */
						break
					}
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
				for {
					l.pos++
					if l.pos >= cssLimit || isCSSLineTerminator(css[l.pos]) {
						break
					}
				}
			} else {
				break
			}
		} else if ch == '<' {
			if l.pos+3 < cssLimit && css[l.pos+1] == '!' &&
				css[l.pos+2] == '-' && css[l.pos+3] == '-' {
				l.pos += 4
			} else {
				break
			}
		} else if ch == '-' {
			if l.pos+2 < cssLimit && css[l.pos+1] == '-' && css[l.pos+2] == '>' {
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

// indexByteFrom returns the index of the first ch in s at or after from, or
// -1.
func indexByteFrom(s string, ch byte, from int) int {
	for i := from; i < len(s); i++ {
		if s[i] == ch {
			return i
		}
	}
	return -1
}

func (l *cssLexer) breakOutput() {
	if l.sb.length() != 0 && !l.sb.endsWithByte(' ') {
		l.sb.appendByte(' ')
	}
}

func (l *cssLexer) consumeColumn() {
	l.pos += 2
	l.sb.appendString("||")
}

func (l *cssLexer) consumeMatch(ch byte) {
	l.pos += 2
	l.sb.appendByte(ch)
	l.sb.appendByte('=')
}

func (l *cssLexer) consumeIdent(allowFirstDigit bool) {
	cssLimit := l.cssLimit
	last, nCodepoints := rune(-1), 0
	sbAtStart := l.sb.length()
	posAtStart := l.pos
	for l.pos < cssLimit {
		posBefore := l.pos
		decoded, size := l.readCodepoint()
		if decoded == '\\' {
			decoded = l.consumeAndDecodeEscapeSequence()
		} else {
			l.pos += size
		}
		if decoded >= 0 && isIdentPart(decoded) {
			if !allowFirstDigit && nCodepoints < 2 && '0' <= decoded && decoded <= '9' {
				if last == '-' || last == -1 {
					l.pos = posAtStart
					l.sb.setLength(sbAtStart)
					return
				}
			}
			l.sb.appendCodePoint(decoded)
			last = decoded
			nCodepoints++
		} else {
			l.pos = posBefore
			return
		}
	}
}

func (l *cssLexer) consumeAtKeyword() bool {
	bufferLengthBeforeWrite := l.sb.length()
	l.sb.appendByte('@')
	l.pos++
	posBeforeKeyword := l.pos
	l.consumeIdent(false)
	if l.pos == posBeforeKeyword {
		l.pos-- // back up over '@'
		l.sb.setLength(bufferLengthBeforeWrite)
		return false
	}
	return true
}

func (l *cssLexer) consumeAndDecodeEscapeSequence() rune {
	css := l.css
	cssLimit := l.cssLimit
	if l.pos+1 >= cssLimit {
		return -1
	}
	esc := css[l.pos+1]
	if isCSSLineTerminator(esc) {
		return -1
	}
	escLower := esc | 32
	if ('0' <= esc && esc <= '9') || ('a' <= escLower && escLower <= 'f') {
		hexValue := rune(0)
		hexStart := l.pos + 1
		hexLimit := l.pos + 7
		if hexLimit > cssLimit {
			hexLimit = cssLimit
		}
		hexEnd := hexStart
		for {
			if esc <= '9' {
				hexValue = (hexValue << 4) | rune(esc-'0')
			} else {
				hexValue = (hexValue << 4) | rune(escLower-('a'-10))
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
		if !isDefinedCodePoint(hexValue) {
			hexValue = 0xfffd
		}
		l.pos = hexEnd
		if l.pos < cssLimit {
			next := css[l.pos]
			if next == ' ' || next == '\t' || isCSSLineTerminator(next) {
				l.pos++
			}
		}
		return hexValue
	}
	escaped, size := utf8.DecodeRuneInString(css[l.pos+1:])
	l.pos += 1 + size
	return escaped
}

// isHexEncoded reports whether encodeCharOntoOutput writes the code point as
// a hex escape, which a following hex digit or space would extend.
func isHexEncoded(codepoint rune) bool {
	switch codepoint {
	case 0, '\n', '\r', '\f', '"', '\'', '&', '<', '>':
		return true
	}
	return false
}

func (l *cssLexer) encodeCharOntoOutput(codepoint, last rune) {
	switch codepoint {
	case '\\':
		l.sb.appendString(`\\`)
	case 0:
		l.sb.appendString(`\0`)
	case '\n':
		l.sb.appendString(`\a`)
	case '\f':
		l.sb.appendString(`\c`)
	case '\r':
		l.sb.appendString(`\d`)
	case '"':
		l.sb.appendString(`\22`)
	case '&':
		l.sb.appendString(`\26`)
	case '\'':
		l.sb.appendString(`\27`)
	case '<':
		l.sb.appendString(`\3c`)
	case '>':
		l.sb.appendString(`\3e`)
	case '-':
		l.sb.appendByte('-')
	default:
		if isHexEncoded(last) &&
			(codepoint == ' ' || codepoint == '\t' ||
				('0' <= codepoint && codepoint <= '9') ||
				('a' <= (codepoint|32) && (codepoint|32) <= 'f')) {
			l.sb.appendByte(' ')
		}
		l.sb.appendCodePoint(codepoint)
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
	fractionStart := intEnd
	fractionEnd := fractionStart
	if fractionEnd < cssLimit && css[fractionEnd] == '.' {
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
	if exponentStart < cssLimit && css[exponentStart]|32 == 'e' {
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
		if exponentEnd == exponentIntStart { // Incomplete exponent.
			exponentIntStart = exponentStart
			exponentEnd = exponentStart
			isExponentZero = true
		}
	}
	unitStart := exponentEnd
	for unitStart < cssLimit {
		ch := css[unitStart]
		if ch == ' ' || isCSSLineTerminator(ch) {
			unitStart++
		} else {
			break
		}
	}
	if l.sb.length() != 0 && isIdentPart(rune(l.sb.charAt(l.sb.length()-1))) {
		l.sb.appendByte(' ')
	}
	if intStart != l.pos && css[l.pos] == '-' && !isZero {
		l.sb.appendByte('-')
	}
	if isZero {
		l.sb.appendByte('0')
	} else {
		for intStart < intEnd && css[intStart] == '0' {
			intStart++
		}
		for fractionEnd > fractionStart && css[fractionEnd-1] == '0' {
			fractionEnd--
		}
		if intStart == intEnd {
			l.sb.appendByte('0') // .5 -> 0.5
		} else {
			l.sb.appendString(css[intStart:intEnd])
		}
		if fractionEnd > fractionStart+1 { // 5. -> 5; 5.0 -> 5
			l.sb.appendString(css[fractionStart:fractionEnd])
		}
		if !isExponentZero {
			l.sb.appendByte('e')
			if css[exponentIntStart-1] == '-' {
				l.sb.appendByte('-')
			}
			for exponentIntStart < exponentEnd && css[exponentIntStart] == '0' {
				exponentIntStart++
			}
			l.sb.appendString(css[exponentIntStart:exponentEnd])
		}
	}
	var unitEnd int
	var typ cssTokenType
	if unitStart < cssLimit && css[unitStart] == '%' {
		unitEnd = unitStart + 1
		typ = cssPercentage
		l.sb.appendByte('%')
	} else {
		bufferBeforeUnit := l.sb.length()
		l.pos = unitStart
		l.consumeIdent(false)
		bufferAfterUnit := l.sb.length()
		knownUnit := isWellKnownUnitIn(&l.sb, bufferBeforeUnit, bufferAfterUnit)
		if unitStart == exponentEnd /* No intervening space */ || knownUnit {
			unitEnd = l.pos
			for i := bufferBeforeUnit; i < bufferAfterUnit; i++ {
				ch := l.sb.charAt(i)
				if 'A' <= ch && ch <= 'Z' {
					l.sb.setCharAt(i, ch|32)
				}
			}
		} else {
			unitStart = exponentEnd
			unitEnd = exponentEnd
			l.sb.setLength(bufferBeforeUnit)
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
	if typ != cssPercentage && l.pos < cssLimit && css[l.pos] == '.' {
		l.sb.appendByte(' ')
	}
	return typ
}

func (l *cssLexer) consumeString() cssTokenType {
	css := l.css
	cssLimit := l.cssLimit
	delim := css[l.pos]
	l.pos++
	startOfStringOnOutput := l.sb.length()
	l.sb.appendByte('\'')
	last := rune(-1)
	closed := false
	for l.pos < cssLimit {
		ch := css[l.pos]
		if ch == delim {
			l.pos++
			closed = true
			break
		}
		if isCSSLineTerminator(ch) {
			break
		}
		decoded, size := l.readCodepoint()
		if ch == '\\' {
			if l.pos+1 < cssLimit && isCSSLineTerminator(css[l.pos+1]) {
				if l.pos+2 < cssLimit && css[l.pos+1] == '\r' && css[l.pos+2] == '\n' {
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
			l.pos += size
		}
		l.encodeCharOntoOutput(decoded, last)
		last = decoded
	}
	if closed {
		l.sb.appendByte('\'')
		return cssString
	}
	l.sb.setLength(startOfStringOnOutput)
	l.breakOutput()
	return cssWhitespace
}

func (l *cssLexer) consumeHash() cssTokenType {
	l.pos++
	beforeIdent := l.pos
	l.consumeIdent(true)
	if l.pos == beforeIdent {
		l.pos = beforeIdent - 1
		return cssNoToken
	}
	for i := beforeIdent; i < l.pos; i++ {
		chLower := l.css[i] | 32
		if !(('0' <= chLower && chLower <= '9') || ('a' <= chLower && chLower <= 'f')) {
			return cssHashID
		}
	}
	return cssHashUnrestricted
}

func (l *cssLexer) consumeUnicodeRange() bool {
	css := l.css
	cssLimit := l.cssLimit
	start := l.pos
	startOfOutput := l.sb.length()
	l.pos++
	ok := false
	// The parse block below leaves ok false where the range is malformed.
	func() {
		if l.pos == cssLimit || css[l.pos] != '+' {
			return
		}
		l.pos++
		l.sb.appendString("U+")
		numStartDigits := 0
		for l.pos < cssLimit && numStartDigits < 6 {
			chLower := css[l.pos] | 32
			if ('0' <= chLower && chLower <= '9') || ('a' <= chLower && chLower <= 'f') {
				l.sb.appendByte(chLower)
				numStartDigits++
				l.pos++
			} else {
				break
			}
		}
		if numStartDigits == 0 {
			return
		}
		hasQmark := false
		for l.pos < cssLimit && numStartDigits < 6 && css[l.pos] == '?' {
			hasQmark = true
			l.sb.appendByte('?')
			numStartDigits++
			l.pos++
		}
		if l.pos < cssLimit && css[l.pos] == '-' {
			if !hasQmark {
				l.pos++
				startOfDash := l.sb.length()
				l.sb.appendByte('-')
				numEndDigits := 0
				for l.pos < cssLimit && numEndDigits < 6 {
					chLower := css[l.pos] | 32
					if ('0' <= chLower && chLower <= '9') || ('a' <= chLower && chLower <= 'f') {
						numEndDigits++
						l.pos++
						l.sb.appendByte(chLower)
					} else {
						break
					}
				}
				if numEndDigits == 0 {
					l.pos--
					l.sb.setLength(startOfDash)
					l.sb.appendByte(' ')
				}
			} else {
				l.sb.appendByte(' ')
			}
		}
		ok = true
	}()
	if !ok {
		l.pos = start
		l.sb.setLength(startOfOutput)
	}
	return ok
}

func (l *cssLexer) consumeIdentOrURLOrFunction() cssTokenType {
	bufferStart := l.sb.length()
	posBefore := l.pos
	l.consumeIdent(false)
	if l.pos == posBefore {
		return cssNoToken
	}
	parenAfter := l.pos < l.cssLimit && l.css[l.pos] == '('
	if l.sb.length()-bufferStart == 3 &&
		'u' == l.sb.charAt(bufferStart)|32 &&
		'r' == l.sb.charAt(bufferStart+1)|32 &&
		'l' == l.sb.charAt(bufferStart+2)|32 {
		if parenAfter && l.consumeURLValue() {
			l.sb.setCharAt(bufferStart, 'u')
			l.sb.setCharAt(bufferStart+1, 'r')
			l.sb.setCharAt(bufferStart+2, 'l')
			return cssURL
		}
		l.sb.setLength(bufferStart)
		l.breakOutput()
		return cssWhitespace
	} else if parenAfter {
		l.openBracket('(')
		l.pos++
		return cssFunction
	}
	if l.pos+1 < l.cssLimit && l.css[l.pos] == '.' {
		next := l.css[l.pos+1]
		if '0' <= next && next <= '9' {
			l.sb.appendByte(' ')
		}
	}
	return cssIdent
}

func (l *cssLexer) consumeURLValue() bool {
	css := l.css
	cssLimit := l.cssLimit
	if l.pos == cssLimit || css[l.pos] != '(' {
		return false
	}
	l.pos++
	for ; l.pos < cssLimit; l.pos++ {
		ch := css[l.pos]
		if ch != ' ' && !isCSSLineTerminator(ch) {
			break
		}
	}
	var delim rune
	if l.pos < cssLimit {
		ch := css[l.pos]
		if ch == '"' || ch == '\'' {
			delim = rune(ch)
			l.pos++
		}
	} else {
		return false
	}
	l.sb.appendString("('")
	for l.pos < cssLimit {
		decoded, size := l.readCodepoint()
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
			l.pos += size
		}
		switch {
		case decoded < 0x80 && urlSafe[decoded]:
			l.sb.appendCodePoint(decoded)
		case decoded < 0x80:
			l.appendPercentEncoded(int(decoded))
		case decoded < 0x800:
			l.appendPercentEncoded(0xc0 | int(decoded>>6)&0x1f)
			l.appendPercentEncoded(0x80 | int(decoded)&0x3f)
		case decoded < 0x10000:
			l.appendPercentEncoded(0xe0 | int(decoded>>12)&0xf)
			l.appendPercentEncoded(0x80 | int(decoded>>6)&0x3f)
			l.appendPercentEncoded(0x80 | int(decoded)&0x3f)
		default:
			l.appendPercentEncoded(0xf0 | int(decoded>>18)&0x7)
			l.appendPercentEncoded(0x80 | int(decoded>>12)&0x3f)
			l.appendPercentEncoded(0x80 | int(decoded>>6)&0x3f)
			l.appendPercentEncoded(0x80 | int(decoded)&0x3f)
		}
	}
	for ; l.pos < cssLimit; l.pos++ {
		ch := css[l.pos]
		if ch != ' ' && !isCSSLineTerminator(ch) {
			break
		}
	}
	if l.pos < cssLimit && css[l.pos] == ')' {
		l.pos++
	}
	l.sb.appendString("')")
	return true
}

// appendPercentEncoded appends one percent-encoded octet.
func (l *cssLexer) appendPercentEncoded(octet int) {
	l.sb.appendByte('%')
	l.sb.appendByte(cssHexDigits[(octet>>4)&0xf])
	l.sb.appendByte(cssHexDigits[octet&0xf])
}

// readCodepoint returns the code point at the cursor, and the number of bytes
// it takes, without consuming it.
func (l *cssLexer) readCodepoint() (rune, int) {
	return utf8.DecodeRuneInString(l.css[l.pos:])
}

// isIdentPart reports whether the code point can appear in an identifier.
func isIdentPart(cp rune) bool {
	if cp >= 0x80 {
		return isDefinedCodePoint(cp) && cp != '\ufeff'
	}
	if cp < 0 {
		return false
	}
	return identPartASCII[cp]
}

func isDecimalByte(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

// identPartASCII holds the ASCII characters that can appear in an identifier.
var identPartASCII = func() [128]bool {
	var parts [128]bool
	for i := '0'; i <= '9'; i++ {
		parts[i] = true
	}
	for i := 'A'; i <= 'Z'; i++ {
		parts[i] = true
	}
	for i := 'a'; i <= 'z'; i++ {
		parts[i] = true
	}
	parts['_'] = true
	parts['-'] = true
	return parts
}()

// isDefinedCodePoint reports whether Unicode assigns the code point, the
// question Character.isDefined answers.
func isDefinedCodePoint(cp rune) bool {
	if cp < 0 || cp > maxCodePoint {
		return false
	}
	return unicode.IsGraphic(cp) || unicode.IsControl(cp) ||
		unicode.Is(unicode.Cf, cp) || unicode.Is(unicode.Co, cp) ||
		unicode.Is(unicode.Cs, cp) || unicode.Is(unicode.Zl, cp) ||
		unicode.Is(unicode.Zp, cp)
}

func isCSSLineTerminator(ch byte) bool {
	return ch == '\n' || ch == '\r' || ch == '\f'
}

// The kinds of unit a dimension token may have.
const (
	lengthUnitType = iota
	angleUnitType
	timeUnitType
	frequencyUnitType
	resolutionUnitType
)

// cssUnits maps the well known units to their kind.
var cssUnits = map[string]int{
	"em":   lengthUnitType,
	"ex":   lengthUnitType,
	"ch":   lengthUnitType, // Width of zero character
	"rem":  lengthUnitType, // Root element font-size
	"vh":   lengthUnitType,
	"vw":   lengthUnitType,
	"vmin": lengthUnitType,
	"vmax": lengthUnitType,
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
}

// isWellKnownUnitIn reports whether the text between the two offsets of the
// buffer is a unit the lexer knows, ignoring the case of its letters.
func isWellKnownUnitIn(b *textBuffer, start, end int) bool {
	if start == end {
		return false
	}
	return isWellKnownUnit(b.substring(start, end))
}

// isWellKnownUnit reports whether s is a unit the lexer knows, ignoring the
// case of its letters.
func isWellKnownUnit(s string) bool {
	if s == "" {
		return false
	}
	_, ok := cssUnits[lowerCase(s)]
	return ok
}

// urlSafe holds the ASCII characters a URL in a CSS value may hold as they
// are.
var urlSafe = func() [128]bool {
	var safe [128]bool
	for i := 'A'; i <= 'Z'; i++ {
		safe[i] = true
	}
	for i := 'a'; i <= 'z'; i++ {
		safe[i] = true
	}
	for i := '0'; i <= '9'; i++ {
		safe[i] = true
	}
	for _, ch := range "-._~:/?#[]@!$&+,;=%" {
		safe[ch] = true
	}
	return safe
}()

var cssHexDigits = [16]byte{
	'0', '1', '2', '3',
	'4', '5', '6', '7',
	'8', '9', 'a', 'b',
	'c', 'd', 'e', 'f',
}
