// Copyright (c) 2011, Mike Samuel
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
	"strings"
	"unicode"
)

// A flexible lexer for HTML.
// This is hairy code, but it is outside the TCB for the HTML sanitizer.

// lexState is an FSM that lets us reclassify text tokens inside tags as
// attribute names and values.
type lexState int

const (
	outsideTag lexState = iota
	inTagState
	sawName
	sawEq
)

// htmlLexer breaks an HTML document into tokens, classifying the text inside
// tags as attribute names and values.
type htmlLexer struct {
	input     string
	splitter  *htmlInputSplitter
	state     lexState
	lookahead []token
	buffered  *token
}

// newHTMLLexer returns a lexer over the given document.
func newHTMLLexer(input string) *htmlLexer {
	return &htmlLexer{input: input, splitter: newHTMLInputSplitter(input), state: outsideTag}
}

// hasNext reports whether another token is available.
func (l *htmlLexer) hasNext() bool {
	if l.buffered == nil {
		if t, ok := l.produce(); ok {
			l.buffered = &t
		}
	}
	return l.buffered != nil
}

// next returns the next token, which the caller must know is available.
func (l *htmlLexer) next() token {
	if !l.hasNext() {
		panic("no such token")
	}
	t := *l.buffered
	l.buffered = nil
	return t
}

// cancelPendingLiteralContent cancels the literal-content mode tentatively
// selected from a start tag's name.  The tree-construction context can show
// that an HTML raw-text or RCDATA name actually denotes a foreign element,
// where those tokenizer modes do not apply.
func (l *htmlLexer) cancelPendingLiteralContent() {
	l.splitter.cancelPendingLiteralContent()
}

// canonicalElementName normalizes the case of names that are not
// name-spaced.  This lower-cases HTML element names, but not ones for
// embedded SVG or MathML.
func canonicalElementName(elementName string) string {
	if strings.IndexByte(elementName, ':') >= 0 || mixedCaseForeignElementNames[elementName] {
		return elementName
	}
	return lowerCase(elementName)
}

// canonicalAttributeName normalizes the case of names that are not
// name-spaced.  This lower-cases HTML attribute names, but not ones for
// embedded SVG or MathML.
func canonicalAttributeName(attribName string) string {
	if strings.IndexByte(attribName, ':') >= 0 || mixedCaseForeignAttributeNames[attribName] {
		return attribName
	}
	return lowerCase(attribName)
}

// canonicalKeywordAttributeValue normalizes the case of keywords in
// attribute values.
func canonicalKeywordAttributeValue(keywordValue string) string {
	return lowerCase(keywordValue)
}

// produce makes sure that a token is returned if one is available.  This may
// require fetching and combining multiple tokens from the underlying
// splitter.
func (l *htmlLexer) produce() (token, bool) {
	t, ok := l.readToken()
	if !ok {
		return token{}, false
	}
	switch t.typ {
	case tokenTagBegin:
		l.state = inTagState
	case tokenTagEnd:
		if l.state == sawEq {
			l.pushbackToken(t)
			l.state = inTagState
			return token{t.start, t.start, tokenAttrValue}, true
		}
		l.state = outsideTag
	case tokenIgnorable:
		return l.produce()
	default:
		switch l.state {
		case outsideTag:
			if t.typ == tokenText || t.typ == tokenUnescaped {
				t = l.collapseSubsequent(t)
			}
		case inTagState:
			if t.typ == tokenText && !t.inContextMatches(l.input, "=") {
				t = t.reclassify(tokenAttrName)
				l.state = sawName
			}
		case sawName:
			if t.typ == tokenText {
				if t.inContextMatches(l.input, "=") {
					l.state = sawEq
					return l.produce()
				}
				t = t.reclassify(tokenAttrName)
			} else {
				l.state = inTagState
			}
		case sawEq:
			if t.typ == tokenText || t.typ == tokenQString {
				if t.typ == tokenText {
					t = l.collapseAttributeName(t)
				}
				t = t.reclassify(tokenAttrValue)
				l.state = inTagState
			}
		}
	}
	return t, true
}

// collapseSubsequent collapses all the following tokens of the same type into
// the given token.
func (l *htmlLexer) collapseSubsequent(t token) token {
	collapsed := t
	for {
		next, ok := l.peekToken(0)
		if !ok || next.typ != t.typ {
			break
		}
		l.readToken()
		collapsed = token{collapsed.start, next.end, collapsed.typ}
	}
	return collapsed
}

func (l *htmlLexer) collapseAttributeName(t token) token {
	nToMerge := 0
	for {
		tok, ok := l.peekToken(nToMerge)
		if !ok {
			break
		}
		if tok.typ == tokenIgnorable {
			next, ok := l.peekToken(nToMerge + 1)
			if !ok {
				break
			}
			if next.typ != tokenText {
				break
			}
			if isValuelessAttribute(l.input[next.start:next.end]) {
				break
			}
			eq, ok := l.peekToken(nToMerge + 2)
			if ok && eq.typ == tokenIgnorable {
				eq, ok = l.peekToken(nToMerge + 3)
			}
			if !ok || eq.inContextMatches(l.input, "=") {
				break
			}
		} else if tok.typ != tokenText {
			break
		}
		nToMerge++
	}
	if nToMerge == 0 {
		return t
	}
	end := t.end
	for ; nToMerge > 0; nToMerge-- {
		read, _ := l.readToken()
		end = read.end
	}
	return token{t.start, end, tokenText}
}

func (l *htmlLexer) readToken() (token, bool) {
	if len(l.lookahead) != 0 {
		t := l.lookahead[0]
		l.lookahead = l.lookahead[1:]
		return t, true
	}
	if l.splitter.hasNext() {
		return l.splitter.next(), true
	}
	return token{}, false
}

func (l *htmlLexer) peekToken(i int) (token, bool) {
	for len(l.lookahead) <= i && l.splitter.hasNext() {
		l.lookahead = append(l.lookahead, l.splitter.next())
	}
	if len(l.lookahead) > i {
		return l.lookahead[i], true
	}
	return token{}, false
}

func (l *htmlLexer) pushbackToken(t token) {
	l.lookahead = append([]token{t}, l.lookahead...)
}

// isValuelessAttribute reports whether the attribute can appear in HTML
// without a value.
func isValuelessAttribute(attribName string) bool {
	return valuelessAttribNames[canonicalAttributeName(attribName)]
}

var valuelessAttribNames = newStringSet(
	"checked", "compact", "declare", "defer", "disabled",
	"ismap", "multiple", "nohref", "noresize", "noshade",
	"nowrap", "readonly", "selected")

var mixedCaseForeignAttributeNames = newStringSet(
	"attributeName",
	"attributeType",
	"baseFrequency",
	"baseProfile",
	"calcMode",
	"clipPathUnits",
	"contentScriptType",
	"defaultAction",
	"definitionURL",
	"diffuseConstant",
	"edgeMode",
	"externalResourcesRequired",
	"filterUnits",
	"focusHighlight",
	"gradientTransform",
	"gradientUnits",
	"initialVisibility",
	"kernelMatrix",
	"kernelUnitLength",
	"keyPoints",
	"keySplines",
	"keyTimes",
	"lengthAdjust",
	"limitingConeAngle",
	"markerHeight",
	"markerUnits",
	"markerWidth",
	"maskContentUnits",
	"maskUnits",
	"mediaCharacterEncoding",
	"mediaContentEncodings",
	"mediaSize",
	"mediaTime",
	"numOctaves",
	"pathLength",
	"patternContentUnits",
	"patternTransform",
	"patternUnits",
	"playbackOrder",
	"pointsAtX",
	"pointsAtY",
	"pointsAtZ",
	"preserveAlpha",
	"preserveAspectRatio",
	"primitiveUnits",
	"refX",
	"refY",
	"repeatCount",
	"repeatDur",
	"requiredExtensions",
	"requiredFeatures",
	"requiredFonts",
	"requiredFormats",
	"schemaLocation",
	"snapshotTime",
	"specularConstant",
	"specularExponent",
	"spreadMethod",
	"startOffset",
	"stdDeviation",
	"stitchTiles",
	"surfaceScale",
	"syncBehavior",
	"syncBehaviorDefault",
	"syncMaster",
	"syncTolerance",
	"syncToleranceDefault",
	"systemLanguage",
	"tableValues",
	"targetX",
	"targetY",
	"textLength",
	"timelineBegin",
	"transformBehavior",
	"viewBox",
	"xChannelSelector",
	"yChannelSelector",
	"zoomAndPan")

var mixedCaseForeignElementNames = newStringSet(
	"animateColor",
	"animateMotion",
	"animateTransform",
	"clipPath",
	"feBlend",
	"feColorMatrix",
	"feComponentTransfer",
	"feComposite",
	"feConvolveMatrix",
	"feDiffuseLighting",
	"feDisplacementMap",
	"feDistantLight",
	"feDropShadow",
	"feFlood",
	"feFuncA",
	"feFuncB",
	"feFuncG",
	"feFuncR",
	"feGaussianBlur",
	"feImage",
	"feMerge",
	"feMergeNode",
	"feMorphology",
	"feOffset",
	"fePointLight",
	"feSpecularLighting",
	"feSpotLight",
	"feTile",
	"feTurbulence",
	"foreignObject",
	"linearGradient",
	"radialGradient",
	"solidColor",
	"textArea",
	"textPath")

// splitterState holds the states of a state machine for optimistically
// identifying tags and other html/xml/phpish structures.
type splitterState int

const (
	stTagName splitterState = iota
	stSlash
	stBang
	stBangDash
	stComment
	stCommentDash
	stCommentDashDash
	stCommentDashDashBang
	stCommentDashAfterBang
	stCommentStartDash
	stDirective
	stDone
	stBogusComment
	// stEndTagBogusComment is the state after "</" and a character that
	// cannot start a tag name.
	stEndTagBogusComment
	stServerCode
	stServerCodePct
	// stNone stands for the absence of a state, where Java used null.
	stNone
)

// tagBodyState is where the lexer is within a tag body, mirroring the WHATWG
// tokenizer's attribute states closely enough to decide whether a quote
// character delimits an attribute value or is just part of a name or
// unquoted value.
type tagBodyState int

const (
	// beforeName is before an attribute name: after the tag name or a
	// completed value.
	beforeName tagBodyState = iota
	// afterName is after an attribute name, where "=" introduces its value.
	afterName
	// beforeValue is after an attribute name and "=", where a quote starts a
	// value.
	beforeValue
	// inUnquotedValue is in an unquoted attribute value, which only
	// whitespace or ">" ends.
	inUnquotedValue
)

// htmlInputSplitter is a token stream that breaks a character stream into
// text, tag, comment and directive tokens.  The matching of attribute names
// and values is done in a later step.
type htmlInputSplitter struct {
	// input is the source of HTML character data.
	input string
	// offset is an offset into input.
	offset int
	// inTag is true iff the current character is inside a tag.
	inTag bool
	// inEscapeExemptBlock is true if inside a script, xmp, listing, or
	// similar tag whose content does not follow the normal escaping rules.
	inEscapeExemptBlock bool
	// escapeExemptTagName is empty or the name of the close tag required to
	// end the current escape exempt block.
	escapeExemptTagName string
	textEscapingMode    TextEscapingMode
	tagBodyState        tagBodyState
	buffered            *token
}

func newHTMLInputSplitter(input string) *htmlInputSplitter {
	return &htmlInputSplitter{input: input, tagBodyState: beforeName}
}

func (s *htmlInputSplitter) hasNext() bool {
	if s.buffered == nil {
		if t, ok := s.produce(); ok {
			s.buffered = &t
		}
	}
	return s.buffered != nil
}

func (s *htmlInputSplitter) next() token {
	if !s.hasNext() {
		panic("no such token")
	}
	t := *s.buffered
	s.buffered = nil
	return t
}

// produce makes sure that there is a token ready to yield.
func (s *htmlInputSplitter) produce() (token, bool) {
	t, ok := s.parseToken()
	if !ok {
		return token{}, false
	}
	if s.inEscapeExemptBlock {
		if t.typ != tokenServerCode {
			if s.textEscapingMode == RCDATA {
				t = t.reclassify(tokenText)
			} else {
				t = t.reclassify(tokenUnescaped)
			}
		}
	} else {
		switch t.typ {
		case tokenTagBegin:
			canonTagName := canonicalElementName(s.input[t.start+1 : t.end])
			if isTagFollowedByLiteralContent(canonTagName) {
				s.escapeExemptTagName = canonTagName
				s.textEscapingMode = ModeForTag(canonTagName)
			}
		case tokenTagEnd:
			s.inEscapeExemptBlock = s.escapeExemptTagName != ""
		}
	}
	return t, true
}

// parseToken breaks the character stream into tokens.  It returns a stream of
// tokens such that each token starts where the last token ended.
//
// This property is useful as it allows the lexer to collapse and reclassify
// ranges of tokens based on state that is easy to maintain there.  Later
// passes are responsible for throwing away useless tokens.
func (s *htmlInputSplitter) parseToken() (token, bool) {
	input := s.input
	start := s.offset
	limit := len(input)
	if start == limit {
		return token{}, false
	}
	ch, chSize := decodeRuneAllowSurrogate(input[start:])
	end := start + chSize
	typ := tokenType(-1)
	hasType := false
	setType := func(t tokenType) {
		typ, hasType = t, true
	}
	if s.inTag {
		switch {
		case ch == '>':
			setType(tokenTagEnd)
			s.inTag = false
		case ch == '/':
			if end != limit && input[end] == '>' &&
				s.tagBodyState != beforeValue && s.tagBodyState != inUnquotedValue {
				setType(tokenTagEnd)
				s.inTag = false
				end++
			} else {
				setType(tokenText)
			}
		case ch == '=':
			setType(tokenText)
		case (ch == '"' || ch == '\'') && s.tagBodyState == beforeValue:
			setType(tokenQString)
			delim := ch
			for end < limit {
				c, size := decodeRuneAllowSurrogate(input[end:])
				end += size
				if c == delim {
					break
				}
			}
		case !isHtmlSpace(ch):
			setType(tokenText)
			for end < limit {
				c, size := decodeRuneAllowSurrogate(input[end:])
				if s.tagBodyState != beforeValue && s.tagBodyState != inUnquotedValue &&
					c == '/' && end+1 < limit && input[end+1] == '>' {
					break
				} else if c == '>' || c == '=' || isHtmlSpace(c) {
					break
				} else if c == '"' || c == '\'' {
					if end+size < limit {
						c2, _ := decodeRuneAllowSurrogate(input[end+size:])
						if isHtmlSpace(c2) || c2 == '>' || c2 == '/' {
							end += size
							break
						}
					}
				}
				end += size
			}
		default:
			setType(tokenIgnorable)
			for end < limit {
				c, size := decodeRuneAllowSurrogate(input[end:])
				if !isHtmlSpace(c) {
					break
				}
				end += size
			}
		}
	} else if ch == '<' {
		if end == limit {
			setType(tokenText)
		} else {
			ch, chSize = decodeRuneAllowSurrogate(input[end:])
			state := stNone
			switch {
			case ch == '/': // close tag?
				state = stSlash
				end += chSize
			case ch == '!': // Comment or declaration
				if !s.inEscapeExemptBlock {
					state = stBang
				}
				end += chSize
			case ch == '?':
				if !s.inEscapeExemptBlock {
					state = stBogusComment
				}
				end += chSize
			case ch == '%':
				state = stServerCode
				end += chSize
			default:
				if isIdentStart(ch) && !s.inEscapeExemptBlock {
					state = stTagName
					end += chSize
				} else if ch == '<' {
					setType(tokenText)
				} else {
					end += chSize
				}
			}
			if state != stNone {
			charloop:
				for end < limit {
					ch, chSize = decodeRuneAllowSurrogate(input[end:])
					switch state {
					case stTagName:
						if isHtmlSpace(ch) || ch == '>' || ch == '/' || ch == '<' {
							if s.inEscapeExemptBlock && input[start+1] == '/' &&
								s.textEscapingMode != PlainText &&
								canonicalElementName(input[start+2:end]) == s.escapeExemptTagName {
								s.inEscapeExemptBlock = false
								s.escapeExemptTagName = ""
								s.textEscapingMode = PCDATA
							}
							setType(tokenTagBegin)
							s.inTag = !s.inEscapeExemptBlock
							state = stDone
							break charloop
						}
					case stSlash:
						if isUnicodeLetter(ch) {
							state = stTagName
						} else if s.inEscapeExemptBlock {
							if ch == '<' {
								setType(tokenText)
							} else {
								end += chSize
							}
							break charloop
						} else if ch == '>' {
							setType(tokenComment)
							state = stDone
						} else {
							state = stEndTagBogusComment
						}
					case stBang:
						if ch == '-' {
							state = stBangDash
						} else if ch == '>' { // <!> is a valid html comment
							state = stDone
							setType(tokenComment)
						} else {
							state = stDirective
						}
					case stBangDash:
						if ch == '-' {
							state = stCommentDashAfterBang
						} else if ch == '>' {
							state = stDone
							setType(tokenComment)
						} else {
							state = stDirective
						}
					case stCommentDashAfterBang: // Just after "<!--"
						if ch == '>' { // <!--> is a valid html comment
							state = stDone
							setType(tokenComment)
						} else if ch == '-' {
							state = stCommentStartDash
						} else {
							state = stComment
						}
					case stCommentStartDash: // Just after "<!---"
						if ch == '>' { // <!---> is a valid html comment
							state = stDone
							setType(tokenComment)
						} else if ch == '-' {
							state = stCommentDashDash
						} else {
							state = stComment
						}
					case stComment:
						if ch == '-' {
							state = stCommentDash
						} else {
							state = stComment
						}
					case stCommentDash:
						if ch == '-' {
							state = stCommentDashDash
						} else {
							state = stComment
						}
					case stCommentDashDash:
						if ch == '>' {
							state = stDone
							setType(tokenComment)
						} else if ch == '!' { // --!> is also valid closing sequence
							state = stCommentDashDashBang
						} else if ch == '-' {
							state = stCommentDashDash
						} else {
							state = stComment
						}
					case stCommentDashDashBang:
						if ch == '>' {
							state = stDone
							setType(tokenComment)
						} else if ch == '-' {
							state = stCommentDash
						} else {
							state = stComment
						}
					case stDirective:
						if ch == '>' {
							setType(tokenDirective)
							state = stDone
						}
					case stBogusComment:
						if ch == '>' {
							setType(tokenQMarkMeta)
							state = stDone
						}
					case stEndTagBogusComment:
						if ch == '>' {
							setType(tokenComment)
							state = stDone
						}
					case stServerCode:
						if ch == '%' {
							state = stServerCodePct
						}
					case stServerCodePct:
						if ch == '>' {
							setType(tokenServerCode)
							state = stDone
						} else if ch != '%' {
							state = stServerCode
						}
					case stDone:
						panic("unexpectedly done while lexing HTML token stream")
					}
					end += chSize
					if state == stDone {
						break
					}
				}
				if end == limit {
					switch state {
					case stDone:
					case stBogusComment:
						setType(tokenQMarkMeta)
					case stEndTagBogusComment:
						setType(tokenComment)
					case stComment, stCommentDash, stCommentDashDash:
						setType(tokenComment)
					case stDirective, stServerCode, stServerCodePct:
						setType(tokenServerCode)
					case stTagName:
						setType(tokenTagBegin)
					default:
						setType(tokenText)
					}
				}
			}
		}
	}
	if !hasType {
		for end < limit && input[end] != '<' {
			end++
		}
		typ = tokenText
	}
	s.offset = end
	result := token{start, end, typ}
	if s.inTag {
		s.tagBodyState = s.tagBodyStateAfter(result)
	} else {
		s.tagBodyState = beforeName
	}
	return result, true
}

// cancelPendingLiteralContent stops treating content after the current start
// tag as literal text.
func (s *htmlInputSplitter) cancelPendingLiteralContent() {
	s.inEscapeExemptBlock = false
	s.escapeExemptTagName = ""
	s.textEscapingMode = PCDATA
}

// tagBodyStateAfter returns the tag body state after t, a token lexed inside
// a tag.
func (s *htmlInputSplitter) tagBodyStateAfter(t token) tagBodyState {
	switch t.typ {
	case tokenIgnorable:
		if s.tagBodyState == inUnquotedValue {
			return beforeName
		}
		return s.tagBodyState
	case tokenText:
		if s.tagBodyState == beforeName || s.tagBodyState == afterName {
			if s.tagBodyState == afterName && t.inContextMatches(s.input, "=") {
				return beforeValue
			}
			if s.input[t.end-1] == '/' {
				return beforeName
			}
			return afterName
		}
		return inUnquotedValue
	default:
		return beforeName
	}
}

func isIdentStart(ch rune) bool {
	return ch >= 'A' && ch <= 'z' && (ch <= 'Z' || ch >= 'a')
}

// isUnicodeLetter reports whether ch is a letter in the basic multilingual
// plane, the characters an HTML tag name can start with where the lexer looks
// for one.
func isUnicodeLetter(ch rune) bool {
	return ch <= 0xffff && unicode.IsLetter(ch)
}

// isLetterOrDigit reports whether ch is a letter or a digit in the basic
// multilingual plane.
func isLetterOrDigit(ch rune) bool {
	return ch <= 0xffff && (unicode.IsLetter(ch) || unicode.IsDigit(ch))
}

// newStringSet returns the set of the given strings.
func newStringSet(elements ...string) map[string]bool {
	set := make(map[string]bool, len(elements))
	for _, e := range elements {
		set[e] = true
	}
	return set
}
