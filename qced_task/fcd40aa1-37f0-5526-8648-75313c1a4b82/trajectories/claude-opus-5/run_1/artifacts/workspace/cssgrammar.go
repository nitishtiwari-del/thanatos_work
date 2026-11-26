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
	"strconv"
	"strings"
)

// maxFunctionDepth bounds how deeply function calls may nest in a property
// value.  Beyond it the whole declaration is dropped, because a browser
// bails out of deeply nested CSS functions in ways that differ, so what a
// value means there cannot be known.
const maxFunctionDepth = 16

// cssPropertyHandler receives the parts of a CSS property group as the parser
// reads them.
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

// errorRecoveryUntilSemiOrCloseBracket skips the rest of a declaration that
// the parser could not read.
func errorRecoveryUntilSemiOrCloseBracket(it *cssTokenIterator) {
	bracketDepth := 0
	for ; it.hasNext(); it.advance() {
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

// parseCSSPropertyGroup parses a run of CSS property declarations, as a style
// attribute holds, and reports what it reads to the handler.
func parseCSSPropertyGroup(css string, handler cssPropertyHandler) {
	tokens := lexCSS(css)
	it := tokens.iterator()
	for it.hasTokenAfterSpace() {
		if it.typ() != cssIdent {
			errorRecoveryUntilSemiOrCloseBracket(it)
			continue
		}
		name := it.next()
		if !(it.hasTokenAfterSpace() && it.token() == ":") {
			errorRecoveryUntilSemiOrCloseBracket(it)
			continue
		}
		it.advance()
		if skipIfNestedTooDeeply(it) {
			continue
		}
		handler.startProperty(lowerCase(name))
		parseCSSPropertyValue(it, handler)
		handler.endProperty()
	}
}

// skipIfNestedTooDeeply moves the cursor past a declaration whose functions
// nest more deeply than maxFunctionDepth, and reports whether it did.
func skipIfNestedTooDeeply(it *cssTokenIterator) bool {
	start := it.tokenIndexValue()
	functionAt := make([]bool, 16)
	depth := 0
	functionDepth := 0
	tooDeep := false
declaration:
	for it.hasNext() {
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

// parseCSSPropertyValue parses the value of one declaration.
func parseCSSPropertyValue(it *cssTokenIterator, handler cssPropertyHandler) {
propertyValueLoop:
	for it.hasNext() {
		typ := it.typ()
		token := it.token()
		switch typ {
		case cssSemicolon:
			it.advance()
			break propertyValueLoop
		case cssFunction:
			actuals := it.spliceToEnd()
			handler.startFunction(token)
			if actuals != nil {
				parseCSSPropertyValue(actuals, handler)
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
			// Nothing to do: these cannot appear in a safe value.
		case cssLeftCurly, cssLeftParen, cssLeftSquare,
			cssRightCurly, cssRightParen, cssRightSquare,
			cssComma, cssColon, cssDelim:
			handler.punctuation(token)
		}
		it.advance()
	}
}

// cssContent returns the content of a CSS string or URL token with its quotes
// removed and its escape sequences decoded.
func cssContent(token string) string {
	n := len(token)
	pos := 0
	var sb *strings.Builder
	if n >= 2 {
		ch0 := token[0]
		if ch0 == '"' || ch0 == '\'' {
			if ch0 == token[n-1] {
				pos = 1
				n--
				sb = &strings.Builder{}
			}
		}
	}
	for {
		esc := indexByteFrom(token, '\\', pos)
		if esc < 0 {
			break
		}
		end := esc + 2
		if esc > n {
			break
		}
		if sb == nil {
			sb = &strings.Builder{}
		}
		sb.WriteString(token[pos:esc])
		if end > len(token) {
			// The token ends with the backslash, which stands for nothing.
			pos = len(token)
			break
		}
		codepoint := rune(token[end-1])
		if isCSSHex(codepoint) {
			for end < n && isCSSHex(rune(token[end])) {
				end++
			}
			if parsed, err := strconv.ParseInt(token[esc+1:end], 16, 32); err == nil {
				codepoint = rune(parsed)
			} else {
				codepoint = 0xfffd // Unknown code point.
			}
			if end < n {
				ch := token[end]
				if ch == ' ' || ch == '\t' { // Ignorable hex follower.
					end++
				}
			}
		}
		sb.WriteRune(codepoint)
		pos = end
	}
	if sb == nil {
		return token
	}
	if pos < n {
		sb.WriteString(token[pos:n])
	}
	return sb.String()
}

func isCSSHex(codepoint rune) bool {
	return ('0' <= codepoint && codepoint <= '9') ||
		('A' <= codepoint && codepoint <= 'F') ||
		('a' <= codepoint && codepoint <= 'f')
}
