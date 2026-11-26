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

import "strings"

// This file parses a group of CSS property declarations.

// maxFunctionDepth is the deepest a declaration's value may nest functions
// before the declaration is dropped without being parsed.
//
// parsePropertyValue recurses once per function, so a value that nests
// functions without bound would grow the stack without limit: about 60KB of
// "rgb(" did on a default-sized stack in the original, and about 5KB on a
// 256KB one.  Nothing in the CSS schema has a use for anything like this
// depth: a colour function inside a gradient, or a calc() inside a transform,
// nests two or three levels.
const maxFunctionDepth = 16

// cssPropertyHandler receives the parts of a CSS property declaration.
type cssPropertyHandler interface {
	startProperty(propertyName string)
	quantity(token string)
	identifier(token string)
	hash(token string)
	quotedString(token string)
	url(token string)
	punctuation(token string)
	startFunction(token string)
	endFunction(token string)
	endProperty()
}

// errorRecoveryUntilSemiOrCloseBracket advances past a declaration the parser
// could not make sense of.
func errorRecoveryUntilSemiOrCloseBracket(it *cssTokenIterator) {
	bracketDepth := 0
	for ; it.hasToken(); it.advance() {
		switch it.typ() {
		case cssSemicolon:
			it.advance()
			return
		case cssLeftCurly, cssLeftParen, cssLeftSquare:
			bracketDepth++
		case cssRightCurly, cssRightParen, cssRightSquare:
			bracketDepth--
			if bracketDepth <= 0 {
				if bracketDepth != 0 {
					it.advance()
				}
				return
			}
		}
	}
}

// parsePropertyGroup splits tokens by semicolons and curly-braces, then by the
// first colon, dropping spaces and comments to identify property names and the
// token runs that form each value.
func parsePropertyGroup(css string, handler cssPropertyHandler) {
	tokens := lexCss(css)
	it := tokens.start()
propertyNameLoop:
	for it.hasTokenAfterSpace() {
		// Check that we have an identifier that might be a property name.
		if it.typ() != cssIdent {
			errorRecoveryUntilSemiOrCloseBracket(it)
			continue
		}

		name := it.token()
		it.advance()

		// Look for a colon.
		if !(it.hasTokenAfterSpace() && it.token() == ":") {
			errorRecoveryUntilSemiOrCloseBracket(it)
			continue propertyNameLoop
		}
		it.advance()

		if skipIfNestedTooDeeply(it) {
			continue
		}

		handler.startProperty(toLowerCase(name))
		parsePropertyValue(it, handler)
		handler.endProperty()
	}
}

// skipIfNestedTooDeeply reports whether the value at the iterator's position
// nests functions deeper than maxFunctionDepth, moving the iterator past the
// end of the declaration when it does, so the handler never hears of it.
// Otherwise it leaves the iterator where it was.
//
// The declaration ends where parsePropertyValue would stop: at the first
// semicolon that is inside no function, or at the end of the input.  A
// semicolon inside a function ends only that function's arguments, and one
// inside a bare bracket ends the declaration.  Stopping exactly there
// matters: stopping later and seeking back would read the same tokens again
// for the next declaration, and again for the one after, which is quadratic.
// Within a function, the value parse reads nothing after a semicolon, while
// this scan still counts the functions there, so a declaration can be dropped
// for nesting the parse would never have reached.  That can lose valid CSS:
// if() separates its branches with semicolons, and a declaration such as
// "margin: 1px if(media(print): 2px; else: calc(...))" is dropped whole, 1px
// and all, once its later branch nests deep enough to pass the limit.  The
// loss is conservative, dropping what could have been kept, and only a value
// nested that deeply is affected.
//
// The lexer pairs every bracket, closing what the input left open and dropping
// what it never opened, so a close bracket here always closes the innermost
// open one.  functionAt records, per depth, whether that open bracket is a
// function.  It is a plain array grown by doubling, so every open and close
// costs constant time however deep the value goes.
func skipIfNestedTooDeeply(it *cssTokenIterator) bool {
	start := it.tokenIndex
	functionAt := make([]bool, 16)
	depth := 0
	functionDepth := 0
	tooDeep := false
declaration:
	for it.hasToken() {
		typ := it.typ()
		it.advance()
		switch typ {
		case cssSemicolon:
			if functionDepth == 0 {
				break declaration
			}
		case cssFunction, cssLeftCurly, cssLeftParen, cssLeftSquare:
			if depth == len(functionAt) {
				grown := make([]bool, depth*2)
				copy(grown, functionAt)
				functionAt = grown
			}
			isFunction := typ == cssFunction
			functionAt[depth] = isFunction
			depth++
			if isFunction {
				functionDepth++
				if functionDepth > maxFunctionDepth {
					tooDeep = true
				}
			}
		case cssRightCurly, cssRightParen, cssRightSquare:
			if depth != 0 {
				depth--
				if functionAt[depth] {
					functionDepth--
				}
			}
		}
	}
	if !tooDeep {
		it.seek(start)
	}
	return tooDeep
}

// parsePropertyValue walks the tokens of one declaration's value.
func parsePropertyValue(it *cssTokenIterator, handler cssPropertyHandler) {
propertyValueLoop:
	for it.hasToken() {
		typ := it.typ()
		token := it.token()
		switch typ {
		case cssSemicolon:
			it.advance()
			break propertyValueLoop
		case cssFunction:
			actuals, _ := it.spliceToEnd()
			handler.startFunction(token)
			if actuals != nil {
				parsePropertyValue(actuals, handler)
			}
			handler.endFunction(token)
			continue // Skip the advance over token.
		case cssIdent:
			handler.identifier(token)
		case cssHashUnrestricted:
			if len(token) == 4 || len(token) == 7 {
				handler.hash(token)
			}
		case cssString:
			handler.quotedString(token)
		case cssURL:
			handler.url(token)
		case cssDimension, cssNumber, cssPercentage:
			handler.quantity(token)
		case cssAt, cssBadDimension, cssColumn, cssDotIdent, cssHashID,
			cssMatch, cssUnicodeRange, cssWhitespace:
		case cssLeftCurly, cssLeftParen, cssLeftSquare,
			cssRightCurly, cssRightParen, cssRightSquare,
			cssComma, cssColon, cssDelim:
			handler.punctuation(token)
		}
		it.advance()
	}
}

// cssContent decodes any escape sequences and strips any quotes from the input.
func cssContent(token string) string {
	n := len(token)
	pos := 0
	var sb []byte
	if n >= 2 {
		ch0 := token[0]
		if ch0 == '"' || ch0 == '\'' {
			if runeAt(token, n-1) == rune(ch0) {
				pos = 1
				n--
				sb = make([]byte, 0, n)
			}
		}
	}
	for {
		esc := strings.IndexByte(token[pos:], '\\')
		if esc < 0 {
			break
		}
		esc += pos
		end := esc + 2
		if esc > n {
			break
		}
		if sb == nil {
			sb = make([]byte, 0, n)
		}
		sb = append(sb, token[pos:esc]...)
		if end-1 >= len(token) {
			break
		}
		codepoint := int(runeAt(token, end-1))
		if isHexRune(codepoint) {
			// Parse \hhhhh<opt-break> where hhhhh is one or more hex digits
			// and <opt-break> is an optional space or tab character that can
			// be used to separate an escape sequence from a following literal
			// hex digit.
			for end < n && isHexRune(int(runeAt(token, end))) {
				end++
			}
			parsed, ok := parseHex(token[esc+1 : end])
			if !ok {
				codepoint = 0xfffd // Unknown codepoint.
			} else {
				codepoint = parsed
			}
			if end < n {
				ch := runeAt(token, end)
				if ch == ' ' || ch == '\t' { // Ignorable hex follower.
					end++
				}
			}
		}
		sb = appendCodePoint(sb, rune(codepoint))
		pos = end
	}
	if sb == nil {
		return token
	}
	return string(append(sb, token[pos:n]...))
}

// isHexRune reports whether a code point is a hexadecimal digit.
func isHexRune(codepoint int) bool {
	return ('0' <= codepoint && codepoint <= '9') ||
		('A' <= codepoint && codepoint <= 'F') ||
		('a' <= codepoint && codepoint <= 'f')
}

// parseHex parses a hexadecimal number, reporting whether it is well formed.
func parseHex(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	value := 0
	for i := 0; i < len(s); i++ {
		d := int(s[i])
		switch {
		case '0' <= d && d <= '9':
			d -= '0'
		case 'a' <= d && d <= 'f':
			d -= 'a' - 10
		case 'A' <= d && d <= 'F':
			d -= 'A' - 10
		default:
			return 0, false
		}
		value = value<<4 | d
	}
	return value, true
}
