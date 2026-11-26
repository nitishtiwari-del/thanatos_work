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
	"strconv"
	"strings"
)

// cssMaxFunctionDepth is the deepest a declaration's value may nest functions
// before the declaration is dropped without being parsed.
//
// parsePropertyValue recurses once per function, so a value that nests
// functions without bound would overflow the thread's stack.  Nothing in the
// schema has a use for anything like this depth: a colour function inside a
// gradient, or a calc() inside a transform, nests two or three levels.
const cssMaxFunctionDepth = 16

// cssPropertyHandler hears the parts of one CSS property group.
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

func cssErrorRecoveryUntilSemiOrCloseBracket(it *cssTokenIterator) {
	bracketDepth := 0
	for ; it.hasToken(); it.advance() {
		switch it.typ() {
		case cssSemicolonToken:
			it.advance()
			return
		case cssLeftCurlyToken, cssLeftParenToken, cssLeftSquareToken:
			bracketDepth++
		case cssRightCurlyToken, cssRightParenToken, cssRightSquareToken:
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

// cssParsePropertyGroup splits a run of CSS properties and hands each to the
// handler.
func cssParsePropertyGroup(css string, handler cssPropertyHandler) {
	// Split tokens by semicolons/curly-braces, then by first colon, dropping
	// spaces and comments to identify property names and token runs that form
	// the value.

	tokens := cssLex(css)
	it := tokens.start()
	for it.hasTokenAfterSpace() {
		// Check that we have an identifier that might be a property name.
		if it.typ() != cssIdentToken {
			cssErrorRecoveryUntilSemiOrCloseBracket(it)
			continue
		}

		name := it.token()
		it.advance()

		// Look for a colon.
		if !(it.hasTokenAfterSpace() && it.token() == ":") {
			cssErrorRecoveryUntilSemiOrCloseBracket(it)
			continue
		}
		it.advance()

		if cssSkipIfNestedTooDeeply(it) {
			continue
		}

		handler.startProperty(toLowerCase(name))
		cssParsePropertyValue(it, handler)
		handler.endProperty()
	}
}

// cssSkipIfNestedTooDeeply moves the iterator past the end of the declaration
// if the value at its position nests functions deeper than
// cssMaxFunctionDepth, so the handler never hears of it, and reports whether
// it did.  Otherwise it leaves the iterator where it was.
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
// function.  It is a plain slice grown by doubling, so every open and close
// costs constant time however deep the value goes.  A close bracket with no
// open partner in this value is left over from an earlier declaration that
// ended inside it, and is ignored, as the value parse ignores it.
//
// Every function the value parse recurses into lies in this range and is
// counted here, so the recursion that follows goes no more than
// cssMaxFunctionDepth frames deep, however long the input.
func cssSkipIfNestedTooDeeply(it *cssTokenIterator) bool {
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
		case cssSemicolonToken:
			if functionDepth == 0 {
				break declaration
			}
		case cssFunctionToken, cssLeftCurlyToken, cssLeftParenToken, cssLeftSquareToken:
			if depth == len(functionAt) {
				// The lexer's tables, several ints per bracket, give out long
				// before depth could get near overflowing this.
				grown := make([]bool, depth*2)
				copy(grown, functionAt)
				functionAt = grown
			}
			isFunction := typ == cssFunctionToken
			functionAt[depth] = isFunction
			depth++
			if isFunction {
				functionDepth++
				if functionDepth > cssMaxFunctionDepth {
					tooDeep = true
				}
			}
		case cssRightCurlyToken, cssRightParenToken, cssRightSquareToken:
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

func cssParsePropertyValue(it *cssTokenIterator, handler cssPropertyHandler) {
propertyValueLoop:
	for it.hasToken() {
		typ := it.typ()
		token := it.token()
		switch typ {
		case cssSemicolonToken:
			it.advance()
			break propertyValueLoop
		case cssFunctionToken:
			actuals := it.spliceToEnd()
			handler.startFunction(token)
			cssParsePropertyValue(actuals, handler)
			handler.endFunction(token)
			continue // Skip the advance over token.
		case cssIdentToken:
			handler.identifier(token)
		case cssHashUnrestrictedToken:
			if len(token) == 4 || len(token) == 7 {
				handler.hash(token)
			}
		case cssStringToken:
			handler.quotedString(token)
		case cssUrlToken:
			handler.url(token)
		case cssDimensionToken, cssNumberToken, cssPercentageToken:
			handler.quantity(token)
		case cssAtToken, cssBadDimensionToken, cssColumnToken, cssDotIdentToken,
			cssHashIdToken, cssMatchToken, cssUnicodeRangeToken, cssWhitespaceToken:
		case cssLeftCurlyToken, cssLeftParenToken, cssLeftSquareToken,
			cssRightCurlyToken, cssRightParenToken, cssRightSquareToken,
			cssCommaToken, cssColonToken, cssDelimToken:
			handler.punctuation(token)
		}
		it.advance()
	}
}

// cssContent decodes any escape sequences and strips any quotes from the input.
func cssContent(token string) string {
	n := len(token)
	pos := 0
	var sb []rune
	if n >= 2 {
		ch0 := token[0]
		if ch0 == '"' || ch0 == '\'' {
			if token[n-1] == ch0 {
				pos = 1
				n--
				// The quotes are not part of the content, so the token cannot be
				// returned as is.
				sb = make([]rune, 0, n)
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
			sb = make([]rune, 0, n)
		}
		sb = appendRunes(sb, token[pos:esc])
		codepoint := int(token[end-1])
		if isCssHex(codepoint) {
			// Parse \hhhhh<opt-break> where hhhhh is one or more hex digits
			// and <opt-break> is an optional space or tab character that can
			// be used to separate an escape sequence from a following literal
			// hex digit.
			for end < n && isCssHex(int(token[end])) {
				end++
			}
			parsed, err := strconv.ParseUint(token[esc+1:end], 16, 32)
			if err != nil {
				codepoint = 0xfffd // Unknown codepoint.
			} else {
				codepoint = int(parsed)
			}
			if end < n {
				ch := token[end]
				if ch == ' ' || ch == '\t' { // Ignorable hex follower.
					end++
				}
			}
		}
		sb = appendRune(sb, codepoint)
		pos = end
	}
	if sb == nil {
		return token
	}
	sb = appendRunes(sb, token[pos:n])
	return string(sb)
}

// appendRune appends one codepoint to a rune buffer.
func appendRune(dst []rune, cp int) []rune {
	return append(dst, rune(cp))
}

// appendRunes appends the codepoints of a string to a rune buffer.
func appendRunes(dst []rune, s string) []rune {
	for _, r := range s {
		dst = append(dst, r)
	}
	return dst
}

func isCssHex(codepoint int) bool {
	return ('0' <= codepoint && codepoint <= '9') ||
		('A' <= codepoint && codepoint <= 'F') ||
		('a' <= codepoint && codepoint <= 'f')
}
