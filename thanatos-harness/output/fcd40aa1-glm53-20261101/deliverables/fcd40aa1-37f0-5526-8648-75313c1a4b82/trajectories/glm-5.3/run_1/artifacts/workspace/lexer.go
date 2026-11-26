// Copyright (c) 2011, Mike Samuel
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
	"unicode"
	"unicode/utf8"
)

// nullToken marks the absence of a token, where the original returns null.
var nullToken = htmlToken{typ: nullTokenType}

// runeLen returns the number of bytes the rune occupies in UTF-8.
func runeLen(ch rune) int {
	if n := utf8.RuneLen(ch); n > 0 {
		return n
	}
	return 1
}

// isLetterUnit reports whether a UTF-16 code unit is a letter, as the original's
// Character.isLetter does: a surrogate code unit is not.
func isLetterUnit(ch rune) bool {
	return ch <= 0xffff && unicode.IsLetter(ch)
}

// lexerState is the state of an FSM that lets the lexer reclassify text tokens
// inside tags as attribute names and values.
type lexerState uint8

const (
	outsideTagState lexerState = iota
	inTagState
	sawNameState
	sawEqState
)

// lexer is a flexible lexer for HTML.
//
// This is hairy code, but it is outside the TCB for the HTML sanitizer.
//
// A lexer is not safe for concurrent use.
type lexer struct {
	input     string
	splitter  htmlInputSplitter
	state     lexerState
	lookahead []htmlToken
	tok       *htmlToken
}

func newLexer(input string) *lexer {
	return &lexer{input: input, splitter: newInputSplitter(input)}
}

// cancelPendingLiteralContent stops treating content after the current start
// tag as literal text.
//
// The tree-construction context can show that an HTML raw-text or RCDATA name
// actually denotes a foreign element, where those tokenizer modes do not apply.
func (l *lexer) cancelPendingLiteralContent() {
	l.splitter.cancelPendingLiteralContent()
}

func (l *lexer) hasNext() bool {
	if l.tok == nil {
		t := l.produce()
		l.tok = &t
	}
	return l.tok.typ != nullTokenType
}

func (l *lexer) next() htmlToken {
	if l.tok == nil {
		t := l.produce()
		l.tok = &t
	}
	t := *l.tok
	l.tok = nil
	return t
}

// produce makes sure that this.token contains a token if one is available.
// This may require fetching and combining multiple tokens from the underlying
// splitter.
func (l *lexer) produce() htmlToken {
	token, ok := l.readToken()
	if !ok {
		return nullToken
	}

	switch token.typ {
	// Keep track of whether we're inside a tag or not.
	case tagBeginToken:
		l.state = inTagState
	case tagEndToken:
		if l.state == sawEqState {
			// Distinguish <input type=checkbox checked=> from
			// <input type=checkbox checked>
			l.pushbackToken(token)
			l.state = inTagState
			return newToken(token.start, token.start, attrValueToken)
		}
		l.state = outsideTagState
	// Drop ignorable tokens by zeroing out the one received and recursing.
	case ignorableToken:
		return l.produce()
	default:
		switch l.state {
		case outsideTagState:
			if textToken == token.typ || unescapedToken == token.typ {
				token = l.collapseSubsequent(token)
			}
		case inTagState:
			if textToken == token.typ && !token.tokenInContextMatches(l.input, "=") {
				// Reclassify as attribute name
				token = token.reclassify(attrNameToken)
				l.state = sawNameState
			}
		case sawNameState:
			if textToken == token.typ {
				if token.tokenInContextMatches(l.input, "=") {
					l.state = sawEqState
					// Skip the '=' token
					return l.produce()
				}
				// Reclassify as attribute name
				token = token.reclassify(attrNameToken)
			} else {
				l.state = inTagState
			}
		case sawEqState:
			if textToken == token.typ || qstringToken == token.typ {
				if textToken == token.typ {
					// Collapse adjacent text nodes to properly handle
					//   <a onclick=this.clicked=true>
					//   <a title=foo bar>
					token = l.collapseAttributeName(token)
				}
				// Reclassify as value
				token = token.reclassify(attrValueToken)
				l.state = inTagState
			}
		}
	}

	return token
}

// collapseSubsequent collapses all the following tokens of the same type into
// this.token.
func (l *lexer) collapseSubsequent(token htmlToken) htmlToken {
	collapsed := token
	for {
		next := l.peekToken(0)
		if next == nil || next.typ != token.typ {
			break
		}
		collapsed = joinTokens(collapsed, *next)
		l.readToken()
	}
	return collapsed
}

// collapseAttributeName collapses into the value being read any text tokens
// that are not parts of another attribute.
func (l *lexer) collapseAttributeName(token htmlToken) htmlToken {
	// We want to collapse tokens into the value that are not parts of an
	// attribute value.  We should include any space or text adjacent to the
	// value, but should stop at any of the following constructions:
	//   space end-of-file              e.g. name=foo_
	//   space valueless-attrib-name    e.g. name=foo checked
	//   space tag-end                  e.g. name=foo />
	//   space text space? '='          e.g. name=foo bar=
	nToMerge := 0
	for {
		t := l.peekToken(nToMerge)
		if t == nil {
			break
		}
		if t.typ == ignorableToken {
			tok := l.peekToken(nToMerge + 1)
			if tok == nil {
				break
			}
			if tok.typ != textToken {
				break
			}
			if isValuelessAttribute(l.input[tok.start:tok.end]) {
				break
			}
			eq := l.peekToken(nToMerge + 2)
			if eq != nil && eq.typ == ignorableToken {
				eq = l.peekToken(nToMerge + 3)
			}
			if eq == nil || eq.tokenInContextMatches(l.input, "=") {
				break
			}
		} else if t.typ != textToken {
			break
		}
		nToMerge++
	}
	if nToMerge == 0 {
		return token
	}

	end := token.end
	for nToMerge > 0 {
		t, ok := l.readToken()
		if !ok {
			break
		}
		end = t.end
		nToMerge--
	}
	return newToken(token.start, end, textToken)
}

func joinTokens(a, b htmlToken) htmlToken {
	return newToken(a.start, b.end, a.typ)
}

func (l *lexer) readToken() (htmlToken, bool) {
	if len(l.lookahead) != 0 {
		t := l.lookahead[0]
		l.lookahead = l.lookahead[1:]
		return t, true
	}
	if l.splitter.hasNext() {
		return l.splitter.next(), true
	}
	return nullToken, false
}

func (l *lexer) peekToken(i int) *htmlToken {
	for len(l.lookahead) <= i && l.splitter.hasNext() {
		l.lookahead = append(l.lookahead, l.splitter.next())
	}
	if len(l.lookahead) > i {
		return &l.lookahead[i]
	}
	return nil
}

func (l *lexer) pushbackToken(token htmlToken) {
	l.lookahead = append([]htmlToken{token}, l.lookahead...)
}

// isValuelessAttribute reports whether the attribute can appear in HTML
// without a value.
func isValuelessAttribute(attribName string) bool {
	_, ok := valuelessAttributeNames[canonicalAttributeName(attribName)]
	return ok
}

// valuelessAttributeNames are attributes that can appear in HTML without a
// value, from http://issues.apache.org/jira/browse/XALANC-519
var valuelessAttributeNames = map[string]struct{}{
	"checked": {}, "compact": {}, "declare": {}, "defer": {}, "disabled": {},
	"ismap": {}, "multiple": {}, "nohref": {}, "noresize": {}, "noshade": {},
	"nowrap": {}, "readonly": {}, "selected": {},
}

// canonicalElementName normalizes the case of names that are not name-spaced.
// This lower-cases HTML element names, but not ones for embedded SVG or MathML.
func canonicalElementName(elementName string) string {
	if indexOfByte(elementName, ':') >= 0 {
		return elementName
	}
	if _, ok := mixedCaseForeignElementNames[elementName]; ok {
		return elementName
	}
	return toLowerCase(elementName)
}

// canonicalAttributeName normalizes the case of names that are not
// name-spaced.  This lower-cases HTML attribute names, but not ones for
// embedded SVG or MathML.
func canonicalAttributeName(attribName string) string {
	if indexOfByte(attribName, ':') >= 0 {
		return attribName
	}
	if _, ok := mixedCaseForeignAttributeNames[attribName]; ok {
		return attribName
	}
	return toLowerCase(attribName)
}

// canonicalKeywordAttributeValue normalizes the case of keywords in attribute
// values.
func canonicalKeywordAttributeValue(keywordValue string) string {
	return toLowerCase(keywordValue)
}

// indexOfByte returns the byte index of c in s, or -1.
func indexOfByte(s string, c byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			return i
		}
	}
	return -1
}

var mixedCaseForeignAttributeNames = map[string]struct{}{
	"attributeName":             {},
	"attributeType":             {},
	"baseFrequency":             {},
	"baseProfile":               {},
	"calcMode":                  {},
	"clipPathUnits":             {},
	"contentScriptType":         {},
	"defaultAction":             {},
	"definitionURL":             {},
	"diffuseConstant":           {},
	"edgeMode":                  {},
	"externalResourcesRequired": {},
	"filterUnits":               {},
	"focusHighlight":            {},
	"gradientTransform":         {},
	"gradientUnits":             {},
	"initialVisibility":         {},
	"kernelMatrix":              {},
	"kernelUnitLength":          {},
	"keyPoints":                 {},
	"keySplines":                {},
	"keyTimes":                  {},
	"lengthAdjust":              {},
	"limitingConeAngle":         {},
	"markerHeight":              {},
	"markerUnits":               {},
	"markerWidth":               {},
	"maskContentUnits":          {},
	"maskUnits":                 {},
	"mediaCharacterEncoding":    {},
	"mediaContentEncodings":     {},
	"mediaSize":                 {},
	"mediaTime":                 {},
	"numOctaves":                {},
	"pathLength":                {},
	"patternContentUnits":       {},
	"patternTransform":          {},
	"patternUnits":              {},
	"playbackOrder":             {},
	"pointsAtX":                 {},
	"pointsAtY":                 {},
	"pointsAtZ":                 {},
	"preserveAlpha":             {},
	"preserveAspectRatio":       {},
	"primitiveUnits":            {},
	"refX":                      {},
	"refY":                      {},
	"repeatCount":               {},
	"repeatDur":                 {},
	"requiredExtensions":        {},
	"requiredFeatures":          {},
	"requiredFonts":             {},
	"requiredFormats":           {},
	"schemaLocation":            {},
	"snapshotTime":              {},
	"specularConstant":          {},
	"specularExponent":          {},
	"spreadMethod":              {},
	"startOffset":               {},
	"stdDeviation":              {},
	"stitchTiles":               {},
	"surfaceScale":              {},
	"syncBehavior":              {},
	"syncBehaviorDefault":       {},
	"syncMaster":                {},
	"syncTolerance":             {},
	"syncToleranceDefault":      {},
	"systemLanguage":            {},
	"tableValues":               {},
	"targetX":                   {},
	"targetY":                   {},
	"textLength":                {},
	"timelineBegin":             {},
	"transformBehavior":         {},
	"viewBox":                   {},
	"xChannelSelector":          {},
	"yChannelSelector":          {},
	"zoomAndPan":                {},
}

var mixedCaseForeignElementNames = map[string]struct{}{
	"animateColor":        {},
	"animateMotion":       {},
	"animateTransform":    {},
	"clipPath":            {},
	"feBlend":             {},
	"feColorMatrix":       {},
	"feComponentTransfer": {},
	"feComposite":         {},
	"feConvolveMatrix":    {},
	"feDiffuseLighting":   {},
	"feDisplacementMap":   {},
	"feDistantLight":      {},
	"feDropShadow":        {},
	"feFlood":             {},
	"feFuncA":             {},
	"feFuncB":             {},
	"feFuncG":             {},
	"feFuncR":             {},
	"feGaussianBlur":      {},
	"feImage":             {},
	"feMerge":             {},
	"feMergeNode":         {},
	"feMorphology":        {},
	"feOffset":            {},
	"fePointLight":        {},
	"feSpecularLighting":  {},
	"feSpotLight":         {},
	"feTile":              {},
	"feTurbulence":        {},
	"foreignObject":       {},
	"linearGradient":      {},
	"radialGradient":      {},
	"solidColor":          {},
	"textArea":            {},
	"textPath":            {},
}

// splitterState enumerates the states for a state machine for optimistically
// identifying tags and other html/xml/phpish structures.
type splitterState uint8

const (
	// noState means the machine has not started: the character after '<'
	// cannot start one of the structures it recognizes.
	noState splitterState = iota
	tagNameState
	slashState
	bangState
	bangDashState
	commentState
	commentDashState
	commentDashDashState
	commentDashDashBangState
	commentDashAfterBangState
	commentStartDashState
	directiveState
	doneState
	bogusCommentState
	// endTagBogusCommentState is after "</" and a character that cannot start
	// a tag name.
	endTagBogusCommentState
	serverCodeState
	serverCodePctState
)

// tagBodyState is where the lexer is within a tag body, mirroring the WHATWG
// tokenizer's attribute states closely enough to decide whether a quote
// character delimits an attribute value or is just part of a name or unquoted
// value.
type tagBodyState uint8

const (
	// beforeNameState is before an attribute name: after the tag name or a
	// completed value.
	beforeNameState tagBodyState = iota
	// afterNameState is after an attribute name, where '=' introduces its
	// value.
	afterNameState
	// beforeValueState is after an attribute name and '=', where a quote
	// starts a value.
	beforeValueState
	// inUnquotedValueState is in an unquoted attribute value, which only
	// whitespace or '>' ends.
	inUnquotedValueState
)

// htmlInputSplitter breaks a character stream into TEXT, TAGBEGIN, TAGEND,
// DIRECTIVE, COMMENT, CDATA and SERVERCODE tokens.  The matching of attribute
// names and values is done in a later step.
type htmlInputSplitter struct {
	// input is the source of HTML character data.
	input string
	// offset is a byte offset into input.
	offset int
	// inTag is true iff the current character is inside a tag.
	inTag bool
	// inEscapeExemptBlock is true if inside a script, xmp, listing, or similar
	// tag whose content does not follow the normal escaping rules.
	inEscapeExemptBlock bool
	// escapeExemptTagName is the name of the close tag required to end the
	// current escape exempt block, or "" if none.  Preformatted tags include
	// script, xmp, etc. that may contain unescaped HTML input.
	escapeExemptTagName string
	textEscapingMode    textEscapingMode
	tagBodyState        tagBodyState
	tok                 *htmlToken
}

func newInputSplitter(input string) htmlInputSplitter {
	return htmlInputSplitter{input: input}
}

func (s *htmlInputSplitter) hasNext() bool {
	if s.tok == nil {
		t := s.produce()
		s.tok = &t
	}
	return s.tok.typ != nullTokenType
}

func (s *htmlInputSplitter) next() htmlToken {
	if s.tok == nil {
		t := s.produce()
		s.tok = &t
	}
	t := *s.tok
	s.tok = nil
	return t
}

// cancelPendingLiteralContent stops treating content after the current start
// tag as literal text.
func (s *htmlInputSplitter) cancelPendingLiteralContent() {
	s.inEscapeExemptBlock = false
	s.escapeExemptTagName = ""
	s.textEscapingMode = pcdata
}

// produce makes sure that there is a token ready to yield in this.token.
func (s *htmlInputSplitter) produce() htmlToken {
	token := s.parseToken()
	if token.typ == nullTokenType {
		return token
	}

	// Handle escape-exempt blocks.
	// The parse method is only dimly aware of escape-exempt blocks, so
	// here we detect the beginning and ends of escape exempt blocks, and
	// reclassify as UNESCAPED, any tokens that appear in the middle.
	if s.inEscapeExemptBlock {
		if token.typ != serverCodeToken {
			// classify RCDATA as text since it can contain entities
			typ := unescapedToken
			if s.textEscapingMode == rcdata {
				typ = textToken
			}
			token = token.reclassify(typ)
		}
	} else {
		switch token.typ {
		case tagBeginToken:
			canonTagName := canonicalElementName(
				s.input[token.start+1 : token.end])
			if isTagFollowedByLiteralContent(canonTagName) {
				s.escapeExemptTagName = canonTagName
				s.textEscapingMode = modeForTag(canonTagName)
			}
		case tagEndToken:
			s.inEscapeExemptBlock = s.escapeExemptTagName != ""
		}
	}
	return token
}

// parseToken breaks the character stream into tokens.
//
// This method returns a stream of tokens such that each token starts where the
// last token ended.
//
// This property is useful as it allows fetch to collapse and reclassify ranges
// of tokens based on state that is easy to maintain there.
//
// Later passes are responsible for throwing away useless tokens.
func (s *htmlInputSplitter) parseToken() htmlToken {
	start := s.offset
	limit := len(s.input)
	if start == limit {
		return nullToken
	}

	end := start + runeLen(charAt(s.input, start))
	typ := nullTokenType

	ch := charAt(s.input, start)
	if s.inTag {
		if '>' == ch {
			typ = tagEndToken
			s.inTag = false
		} else if '/' == ch {
			if end != limit && '>' == charAt(s.input, end) &&
				s.tagBodyState != beforeValueState &&
				s.tagBodyState != inUnquotedValueState {
				typ = tagEndToken
				s.inTag = false
				end++
			} else {
				typ = textToken
			}
		} else if '=' == ch {
			typ = textToken
		} else if ('"' == ch || '\'' == ch) && s.tagBodyState == beforeValueState {
			// Only a quote that follows an attribute name and '=' delimits a
			// value.  Anywhere else in a tag the WHATWG tokenizer treats it as
			// an ordinary character of an attribute name or unquoted value, so
			// it must not pair with a later quote and swallow the tag's '>'
			// and whatever follows it (issue #189).
			typ = qstringToken
			delim := ch
			for end < limit {
				c := charAt(s.input, end)
				end += runeLen(c)
				if c == delim {
					break
				}
			}
		} else if !isHTMLSpace(ch) {
			typ = textToken
			for end < limit {
				ch = charAt(s.input, end)
				// End a text chunk before />
				if s.tagBodyState != beforeValueState &&
					s.tagBodyState != inUnquotedValueState &&
					'/' == ch && end+1 < limit &&
					'>' == charAt(s.input, end+1) {
					break
				} else if '>' == ch || '=' == ch || isHTMLSpace(ch) {
					break
				} else if '"' == ch || '\'' == ch {
					if end+1 < limit {
						ch2 := charAt(s.input, end+1)
						if isHTMLSpace(ch2) || ch2 == '>' || ch2 == '/' {
							end++
							break
						}
					}
				}
				end += runeLen(ch)
			}
		} else {
			// We skip whitespace tokens inside tag bodies.
			typ = ignorableToken
			for end < limit && isHTMLSpace(charAt(s.input, end)) {
				end += runeLen(charAt(s.input, end))
			}
		}
	} else {
		if ch == '<' {
			if end == limit {
				typ = textToken
			} else {
				ch = charAt(s.input, end)
				state := noState
				switch ch {
				case '/': // close tag?
					state = slashState
					end += runeLen(ch)
				case '!': // Comment or declaration
					if !s.inEscapeExemptBlock {
						state = bangState
					}
					end += runeLen(ch)
				case '?':
					if !s.inEscapeExemptBlock {
						state = bogusCommentState
					}
					end += runeLen(ch)
				case '%':
					state = serverCodeState
					end += runeLen(ch)
				default:
					if isIdentStart(ch) && !s.inEscapeExemptBlock {
						state = tagNameState
						end += runeLen(ch)
					} else if '<' == ch {
						typ = textToken
					} else {
						end += runeLen(ch)
					}
				}
				if state != noState {
					typ, end = s.runCharLoop(start, end, limit, state, typ)
				}
			}
		} else {
			typ = nullTokenType
		}
	}
	if typ == nullTokenType {
		for end < limit && '<' != charAt(s.input, end) {
			end += runeLen(charAt(s.input, end))
		}
		typ = textToken
	}

	s.offset = end
	result := newToken(start, end, typ)
	if s.inTag {
		s.tagBodyState = s.tagBodyStateAfter(result)
	} else {
		s.tagBodyState = beforeNameState
	}
	return result
}

// runCharLoop scans the characters after the start of a tag-like structure
// until the structure ends or the input does, and returns the token type and
// the offset the loop stopped at.
//
// start and end are the byte offsets of the token so far, limit the end of the
// input, state the machine's state after the first character or two and typ the
// type already known, if any.
func (s *htmlInputSplitter) runCharLoop(
	start, end, limit int, state splitterState, typ tokenType) (tokenType, int) {
charloop:
	for end < limit {
		ch := charAt(s.input, end)
		switch state {
		case tagNameState:
			if isHTMLSpace(ch) || '>' == ch || '/' == ch || '<' == ch {
				// End processing of an escape exempt block when we see
				// a corresponding end tag.
				if s.inEscapeExemptBlock && '/' == charAt(s.input, start+1) &&
					s.textEscapingMode != plainText &&
					canonicalElementName(s.input[start+2:end]) == s.escapeExemptTagName {
					s.inEscapeExemptBlock = false
					s.escapeExemptTagName = ""
					s.textEscapingMode = pcdata
				}
				typ = tagBeginToken
				// Don't process content as attributes if we're inside
				// an escape exempt block.
				s.inTag = !s.inEscapeExemptBlock
				state = doneState
				break charloop
			}
		case slashState:
			if isLetterUnit(ch) {
				state = tagNameState
			} else if s.inEscapeExemptBlock {
				// Literal content: "</" not followed by a letter is
				// text, as it is in a browser's RAWTEXT state.
				if '<' == ch {
					typ = textToken
				} else {
					end += runeLen(ch)
				}
				break charloop
			} else if '>' == ch {
				// "</>" is a missing-end-tag-name error for which a
				// browser emits nothing, so it is an empty comment here.
				typ = commentToken
				state = doneState
			} else {
				// Anything else after "</" is an
				// invalid-first-character-of-tag-name error that starts
				// a bogus comment running to the next '>'.
				state = endTagBogusCommentState
			}
		case bangState:
			if '-' == ch {
				state = bangDashState
			} else if '>' == ch { // <!> is a valid html comment
				state = doneState
				typ = commentToken
			} else {
				state = directiveState
			}
		case bangDashState:
			if '-' == ch {
				state = commentDashAfterBangState
			} else if '>' == ch {
				// <!-> is a bogus comment that ends at the first '>'
				state = doneState
				typ = commentToken
			} else {
				state = directiveState
			}
		case commentDashAfterBangState: // Just after "<!--"
			if '>' == ch { // <!--> is a valid html comment
				state = doneState
				typ = commentToken
			} else if '-' == ch {
				state = commentStartDashState
			} else {
				state = commentState
			}
		case commentStartDashState: // Just after "<!---"
			if '>' == ch { // <!---> is a valid html comment
				state = doneState
				typ = commentToken
			} else if '-' == ch {
				// <!---- is in the comment end state, so --!> or more
				// dashes followed by > will close the comment.
				state = commentDashDashState
			} else {
				state = commentState
			}
		case commentState:
			if '-' == ch {
				state = commentDashState
			} else {
				state = commentState
			}
		case commentDashState:
			// Anything but a second dash is ordinary comment content,
			// so "-x->" must not close the comment.
			if '-' == ch {
				state = commentDashDashState
			} else {
				state = commentState
			}
		case commentDashDashState:
			if '>' == ch {
				state = doneState
				typ = commentToken
			} else if '!' == ch { // --!> is also valid closing sequence
				state = commentDashDashBangState
			} else if '-' == ch {
				state = commentDashDashState
			} else {
				state = commentState
			}
		case commentDashDashBangState:
			if '>' == ch {
				state = doneState
				typ = commentToken
			} else if '-' == ch {
				state = commentDashState
			} else {
				state = commentState
			}
		case directiveState:
			if '>' == ch {
				typ = directiveToken
				state = doneState
			}
		case bogusCommentState:
			if '>' == ch {
				typ = qmarkMetaToken
				state = doneState
			}
		case endTagBogusCommentState:
			if '>' == ch {
				typ = commentToken
				state = doneState
			}
		case serverCodeState:
			if '%' == ch {
				state = serverCodePctState
			}
		case serverCodePctState:
			if '>' == ch {
				typ = serverCodeToken
				state = doneState
			} else if '%' != ch {
				state = serverCodeState
			}
		case doneState:
			panic("Unexpectedly DONE while lexing HTML token stream")
		}
		end += runeLen(ch)
		if doneState == state {
			break
		}
	}
	if end == limit {
		switch state {
		case doneState:
		case bogusCommentState:
			typ = qmarkMetaToken
		case endTagBogusCommentState:
			// A bogus comment that runs to the end of input is still a
			// comment.
			typ = commentToken
		case commentState, commentDashState, commentDashDashState:
			typ = commentToken
		case directiveState, serverCodeState, serverCodePctState:
			typ = serverCodeToken
		case tagNameState:
			typ = tagBeginToken
		default:
			typ = textToken
		}
	}
	return typ, end
}

// tagBodyStateAfter returns the tag body state after t, a token lexed inside a
// tag.
func (s *htmlInputSplitter) tagBodyStateAfter(t htmlToken) tagBodyState {
	switch t.typ {
	case ignorableToken:
		// Whitespace ends an unquoted value and is otherwise insignificant.
		if s.tagBodyState == inUnquotedValueState {
			return beforeNameState
		}
		return s.tagBodyState
	case textToken:
		if s.tagBodyState == beforeNameState || s.tagBodyState == afterNameState {
			if s.tagBodyState == afterNameState && t.tokenInContextMatches(s.input, "=") {
				return beforeValueState
			}
			// Any other character here, even '=', is part of an attribute
			// name, except that a '/' which does not close the tag puts the
			// tokenizer back before an attribute name, so a name ending in
			// one cannot take a value.
			if charAt(s.input, t.end-1) == '/' {
				return beforeNameState
			}
			return afterNameState
		}
		// Text after '=' starts an unquoted value; more text continues it.
		return inUnquotedValueState
	default:
		// A quoted value, tag start, or tag end.
		return beforeNameState
	}
}

func isIdentStart(ch rune) bool {
	return ch >= 'A' && ch <= 'z' && (ch <= 'Z' || ch >= 'a')
}
