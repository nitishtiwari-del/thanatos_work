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

// A flexible lexer for HTML.  This is hairy code, but it is outside the TCB
// for the HTML sanitizer.

// lexerState is an FSM that lets us reclassify text tokens inside tags as
// attribute names/values.
type lexerState int

const (
	outsideTag lexerState = iota
	inTag
	sawName
	sawEq
)

// htmlLexer is a flexible lexer for HTML.
type htmlLexer struct {
	input    string
	splitter htmlInputSplitter
	state    lexerState

	// lookahead holds tokens fetched ahead of what the consumer has taken,
	// with lookahead[0] next.
	lookahead []htmlToken

	tok    htmlToken
	hasTok bool
}

func newHtmlLexer(input string) *htmlLexer {
	l := &htmlLexer{input: input}
	l.splitter.init(input)
	return l
}

// cancelPendingLiteralContent cancels the literal-content mode tentatively
// selected from a start tag's name.  The tree-construction context can show
// that an HTML raw-text or RCDATA name actually denotes a foreign element,
// where those tokenizer modes do not apply.
func (l *htmlLexer) cancelPendingLiteralContent() {
	l.splitter.cancelPendingLiteralContent()
}

// canonicalElementName normalizes the case of names that are not name-spaced.
// This lower-cases HTML element names, but not ones for embedded SVG or
// MathML.
func canonicalElementName(elementName string) string {
	if containsByte(elementName, ':') || mixedCaseForeignElementNames[elementName] {
		return elementName
	}
	return toLowerCase(elementName)
}

// canonicalAttributeName normalizes the case of names that are not
// name-spaced.  This lower-cases HTML attribute names, but not ones for
// embedded SVG or MathML.
func canonicalAttributeName(attribName string) string {
	if containsByte(attribName, ':') || mixedCaseForeignAttributeNames[attribName] {
		return attribName
	}
	return toLowerCase(attribName)
}

// canonicalKeywordAttributeValue normalizes the case of keywords in attribute
// values.
func canonicalKeywordAttributeValue(keywordValue string) string {
	return toLowerCase(keywordValue)
}

func containsByte(s string, b byte) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return true
		}
	}
	return false
}

func (l *htmlLexer) hasNext() bool {
	if !l.hasTok {
		t, ok := l.produce()
		if !ok {
			return false
		}
		l.tok, l.hasTok = t, true
	}
	return true
}

func (l *htmlLexer) next() (htmlToken, bool) {
	if !l.hasTok {
		return l.produce()
	}
	t := l.tok
	l.hasTok = false
	return t, true
}

// produce makes sure that the next token is available, which may require
// fetching and combining multiple tokens from the underlying splitter.
func (l *htmlLexer) produce() (htmlToken, bool) {
	token, ok := l.readToken()
	if !ok {
		return htmlToken{}, false
	}

	switch token.typ {
	// Keep track of whether we're inside a tag or not.
	case tagBeginToken:
		l.state = inTag
	case tagEndToken:
		if l.state == sawEq {
			// Distinguish <input type=checkbox checked=> from
			// <input type=checkbox checked>
			l.pushbackToken(token)
			l.state = inTag
			return htmlTokenInstance(token.start, token.start, attrValueToken), true
		}
		l.state = outsideTag
	// Drop ignorable tokens by zeroing out the one received and recursing.
	case ignorableToken:
		return l.produce()
	default:
		switch l.state {
		case outsideTag:
			if token.typ == textToken || token.typ == unescapedToken {
				token = l.collapseSubsequent(token)
			}
		case inTag:
			if token.typ == textToken && !token.tokenInContextMatches(l.input, "=") {
				// Reclassify as attribute name
				token = reclassify(token, attrNameToken)
				l.state = sawName
			}
		case sawName:
			if token.typ == textToken {
				if token.tokenInContextMatches(l.input, "=") {
					l.state = sawEq
					// Skip the '=' token
					return l.produce()
				}
				// Reclassify as attribute name
				token = reclassify(token, attrNameToken)
			} else {
				l.state = inTag
			}
		case sawEq:
			if token.typ == textToken || token.typ == qstringToken {
				if token.typ == textToken {
					// Collapse adjacent text nodes to properly handle
					//   <a onclick=this.clicked=true>
					//   <a title=foo bar>
					token = l.collapseAttributeName(token)
				}
				// Reclassify as value
				token = reclassify(token, attrValueToken)
				l.state = inTag
			}
		}
	}
	return token, true
}

// collapseSubsequent collapses all the following tokens of the same type into
// token.
func (l *htmlLexer) collapseSubsequent(token htmlToken) htmlToken {
	collapsed := token
	for {
		next, ok := l.peekToken(0)
		if !ok || next.typ != token.typ {
			return collapsed
		}
		collapsed = joinTokens(collapsed, next)
		l.readToken()
	}
}

// collapseAttributeName collapses into the value tokens that are not parts of
// an attribute value.  It should include any space or text adjacent to the
// value, but should stop at any of the following constructions:
//
//	space end-of-file              e.g. name=foo_
//	space valueless-attrib-name    e.g. name=foo checked
//	space tag-end                  e.g. name=foo />
//	space text space? '='          e.g. name=foo bar=
func (l *htmlLexer) collapseAttributeName(token htmlToken) htmlToken {
	nToMerge := 0
	for {
		t, ok := l.peekToken(nToMerge)
		if !ok {
			break
		}
		if t.typ == ignorableToken {
			tok, ok := l.peekToken(nToMerge + 1)
			if !ok {
				break
			}
			if tok.typ != textToken {
				break
			}
			if isValuelessAttribute(l.input[tok.start:tok.end]) {
				break
			}
			eq, eqOk := l.peekToken(nToMerge + 2)
			if eqOk && eq.typ == ignorableToken {
				eq, eqOk = l.peekToken(nToMerge + 3)
			}
			if !eqOk || eq.tokenInContextMatches(l.input, "=") {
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

	return htmlTokenInstance(token.start, end, textToken)
}

func joinTokens(a, b htmlToken) htmlToken {
	return htmlTokenInstance(a.start, b.end, a.typ)
}

func (l *htmlLexer) readToken() (htmlToken, bool) {
	if len(l.lookahead) != 0 {
		t := l.lookahead[0]
		l.lookahead = l.lookahead[1:]
		return t, true
	}
	return l.splitter.next()
}

func (l *htmlLexer) peekToken(i int) (htmlToken, bool) {
	for len(l.lookahead) <= i {
		t, ok := l.splitter.next()
		if !ok {
			break
		}
		l.lookahead = append(l.lookahead, t)
	}
	if len(l.lookahead) > i {
		return l.lookahead[i], true
	}
	return htmlToken{}, false
}

func (l *htmlLexer) pushbackToken(token htmlToken) {
	l.lookahead = append([]htmlToken{token}, l.lookahead...)
}

// isValuelessAttribute reports whether the attribute can appear in HTML
// without a value.
//
// From http://issues.apache.org/jira/browse/XALANC-519
func isValuelessAttribute(attribName string) bool {
	return valuelessAttributeNames[canonicalAttributeName(attribName)]
}

var valuelessAttributeNames = map[string]bool{
	"checked": true, "compact": true, "declare": true, "defer": true,
	"disabled": true, "ismap": true, "multiple": true, "nohref": true,
	"noresize": true, "noshade": true, "nowrap": true, "readonly": true,
	"selected": true,
}

var mixedCaseForeignAttributeNames = map[string]bool{
	"attributeName":             true,
	"attributeType":             true,
	"baseFrequency":             true,
	"baseProfile":               true,
	"calcMode":                  true,
	"clipPathUnits":             true,
	"contentScriptType":         true,
	"defaultAction":             true,
	"definitionURL":             true,
	"diffuseConstant":           true,
	"edgeMode":                  true,
	"externalResourcesRequired": true,
	"filterUnits":               true,
	"focusHighlight":            true,
	"gradientTransform":         true,
	"gradientUnits":             true,
	"initialVisibility":         true,
	"kernelMatrix":              true,
	"kernelUnitLength":          true,
	"keyPoints":                 true,
	"keySplines":                true,
	"keyTimes":                  true,
	"lengthAdjust":              true,
	"limitingConeAngle":         true,
	"markerHeight":              true,
	"markerUnits":               true,
	"markerWidth":               true,
	"maskContentUnits":          true,
	"maskUnits":                 true,
	"mediaCharacterEncoding":    true,
	"mediaContentEncodings":     true,
	"mediaSize":                 true,
	"mediaTime":                 true,
	"numOctaves":                true,
	"pathLength":                true,
	"patternContentUnits":       true,
	"patternTransform":          true,
	"patternUnits":              true,
	"playbackOrder":             true,
	"pointsAtX":                 true,
	"pointsAtY":                 true,
	"pointsAtZ":                 true,
	"preserveAlpha":             true,
	"preserveAspectRatio":       true,
	"primitiveUnits":            true,
	"refX":                      true,
	"refY":                      true,
	"repeatCount":               true,
	"repeatDur":                 true,
	"requiredExtensions":        true,
	"requiredFeatures":          true,
	"requiredFonts":             true,
	"requiredFormats":           true,
	"schemaLocation":            true,
	"snapshotTime":              true,
	"specularConstant":          true,
	"specularExponent":          true,
	"spreadMethod":              true,
	"startOffset":               true,
	"stdDeviation":              true,
	"stitchTiles":               true,
	"surfaceScale":              true,
	"syncBehavior":              true,
	"syncBehaviorDefault":       true,
	"syncMaster":                true,
	"syncTolerance":             true,
	"syncToleranceDefault":      true,
	"systemLanguage":            true,
	"tableValues":               true,
	"targetX":                   true,
	"targetY":                   true,
	"textLength":                true,
	"timelineBegin":             true,
	"transformBehavior":         true,
	"viewBox":                   true,
	"xChannelSelector":          true,
	"yChannelSelector":          true,
	"zoomAndPan":                true,
}

var mixedCaseForeignElementNames = map[string]bool{
	"animateColor":        true,
	"animateMotion":       true,
	"animateTransform":    true,
	"clipPath":            true,
	"feBlend":             true,
	"feColorMatrix":       true,
	"feComponentTransfer": true,
	"feComposite":         true,
	"feConvolveMatrix":    true,
	"feDiffuseLighting":   true,
	"feDisplacementMap":   true,
	"feDistantLight":      true,
	"feDropShadow":        true,
	"feFlood":             true,
	"feFuncA":             true,
	"feFuncB":             true,
	"feFuncG":             true,
	"feFuncR":             true,
	"feGaussianBlur":      true,
	"feImage":             true,
	"feMerge":             true,
	"feMergeNode":         true,
	"feMorphology":        true,
	"feOffset":            true,
	"fePointLight":        true,
	"feSpecularLighting":  true,
	"feSpotLight":         true,
	"feTile":              true,
	"feTurbulence":        true,
	"foreignObject":       true,
	"linearGradient":      true,
	"radialGradient":      true,
	"solidColor":          true,
	"textArea":            true,
	"textPath":            true,
}

// splitterState is a state machine for optimistically identifying tags and
// other html/xml/phpish structures.
type splitterState int

const (
	stateTagName splitterState = iota
	stateSlash
	stateBang
	stateBangDash
	stateComment
	stateCommentDash
	stateCommentDashDash
	stateCommentDashDashBang
	stateCommentDashAfterBang
	stateCommentStartDash
	stateDirective
	stateDone
	stateBogusComment
	// stateEndTagBogusComment is after "</" and a character that cannot start
	// a tag name.
	stateEndTagBogusComment
	stateServerCode
	stateServerCodePct
	// stateNone marks the absence of a state, which leaves the token type
	// unset so that the token is scanned as text.
	stateNone splitterState = -1
)

// tagBodyState tells where the lexer is within a tag body, mirroring the
// WHATWG tokenizer's attribute states closely enough to decide whether a
// quote character delimits an attribute value or is just part of a name or
// unquoted value.
type tagBodyState int

const (
	// beforeNameTagBodyState is before an attribute name: after the tag name or
	// a completed value.
	beforeNameTagBodyState tagBodyState = iota
	// afterNameTagBodyState is after an attribute name, where '=' introduces
	// its value.
	afterNameTagBodyState
	// beforeValueTagBodyState is after an attribute name and '=', where a
	// quote starts a value.
	beforeValueTagBodyState
	// inUnquotedValueTagBodyState is in an unquoted attribute value, which
	// only whitespace or '>' ends.
	inUnquotedValueTagBodyState
)

// htmlInputSplitter is a token stream that breaks a character stream into
// text, tag-begin, tag-end, directive and comment tokens.  The matching of
// attribute names and values is done in a later step.
type htmlInputSplitter struct {
	// The source of HTML character data.
	input string
	// An offset into input.
	offset int
	// True iff the current character is inside a tag.
	inTag bool
	// True if inside a script, xmp, listing, or similar tag whose content does
	// not follow the normal escaping rules.
	inEscapeExemptBlock bool
	// escapeExemptTagName is the name of the close tag required to end the
	// current escape exempt block, or "" if none is required.
	// Preformatted tags include <script>, <xmp>, etc. that may contain
	// unescaped HTML input.
	escapeExemptTagName string
	haveEscapeExemptTag bool
	textEscapingMode    htmlTextEscapingMode
	tagBodyState        tagBodyState

	tok    htmlToken
	hasTok bool
}

func (s *htmlInputSplitter) init(input string) {
	s.input = input
}

func (s *htmlInputSplitter) next() (htmlToken, bool) {
	if !s.hasTok {
		return s.produce()
	}
	t := s.tok
	s.hasTok = false
	return t, true
}

// produce makes sure that there is a token ready to yield.
func (s *htmlInputSplitter) produce() (htmlToken, bool) {
	token, ok := s.parseToken()
	if !ok {
		return htmlToken{}, false
	}

	// Handle escape-exempt blocks.
	// parseToken is only dimly aware of escape-exempt blocks, so here we
	// detect the beginning and ends of escape exempt blocks, and reclassify
	// as unescaped, any tokens that appear in the middle.
	if s.inEscapeExemptBlock {
		if token.typ != serverCodeToken {
			// classify RCDATA as text since it can contain entities
			if s.textEscapingMode == rcdataMode {
				token = reclassify(token, textToken)
			} else {
				token = reclassify(token, unescapedToken)
			}
		}
	} else {
		switch token.typ {
		case tagBeginToken:
			canonTagName := s.canonicalElementName(token.start+1, token.end)
			if isTagFollowedByLiteralContent(canonTagName) {
				s.escapeExemptTagName = canonTagName
				s.haveEscapeExemptTag = true
				s.textEscapingMode = getModeForTag(canonTagName)
			}
		case tagEndToken:
			s.inEscapeExemptBlock = s.haveEscapeExemptTag
		}
	}
	return token, true
}

// parseToken breaks the character stream into tokens such that each token
// starts where the last token ended.
//
// This property is useful as it allows fetch to collapse and reclassify ranges
// of tokens based on state that is easy to maintain there.
//
// Later passes are responsible for throwing away useless tokens.
func (s *htmlInputSplitter) parseToken() (htmlToken, bool) {
	start := s.offset
	limit := len(s.input)
	if start == limit {
		return htmlToken{}, false
	}

	end := start + 1
	var typ htmlTokenType
	typSet := false

	ch, chW := decodeRuneAt(s.input, start)
	if s.inTag {
		if '>' == ch {
			typ = tagEndToken
			s.inTag = false
		} else if '/' == ch {
			if end != limit && '>' == byteAt(s.input, end) &&
				s.tagBodyState != beforeValueTagBodyState &&
				s.tagBodyState != inUnquotedValueTagBodyState {
				typ = tagEndToken
				s.inTag = false
				end++
			} else {
				typ = textToken
			}
		} else if '=' == ch {
			typ = textToken
		} else if ('"' == ch || '\'' == ch) && s.tagBodyState == beforeValueTagBodyState {
			// Only a quote that follows an attribute name and '=' delimits a
			// value.  Anywhere else in a tag the WHATWG tokenizer treats it as
			// an ordinary character of an attribute name or unquoted value, so
			// it must not pair with a later quote and swallow the tag's '>'
			// and whatever follows it (issue #189).
			typ = qstringToken
			delim := ch
			for ; end < limit; end++ {
				if runeAt(s.input, end) == delim {
					end++
					break
				}
			}
		} else if !isHtmlSpace(ch) {
			typ = textToken
			end += chW - 1
			for end < limit {
				c, w := decodeRuneAt(s.input, end)
				// End a text chunk before />
				if s.tagBodyState != beforeValueTagBodyState &&
					s.tagBodyState != inUnquotedValueTagBodyState &&
					'/' == c && end+1 < limit &&
					'>' == byteAt(s.input, end+1) {
					break
				} else if '>' == c || '=' == c || isHtmlSpace(c) {
					break
				} else if '"' == c || '\'' == c {
					if end+1 < limit {
						c2, _ := decodeRuneAt(s.input, end+1)
						if isHtmlSpace(c2) || c2 == '>' || c2 == '/' {
							end++
							break
						}
					}
				}
				end += w
			}
		} else {
			// We skip whitespace tokens inside tag bodies.
			typ = ignorableToken
			for end < limit && isHtmlSpace(runeAt(s.input, end)) {
				end++
			}
		}
		typSet = true
	} else {
		if ch == '<' {
			if end == limit {
				typ = textToken
				typSet = true
			} else {
				nextCh, _ := decodeRuneAt(s.input, end)
				state := stateNone
				switch nextCh {
				case '/': // close tag?
					state = stateSlash
					end++
				case '!': // Comment or declaration
					if !s.inEscapeExemptBlock {
						state = stateBang
					}
					end++
				case '?':
					if !s.inEscapeExemptBlock {
						state = stateBogusComment
					}
					end++
				case '%':
					state = stateServerCode
					end++
				default:
					if isIdentStart(nextCh) && !s.inEscapeExemptBlock {
						state = stateTagName
						end++
					} else if '<' == nextCh {
						typ = textToken
						typSet = true
					} else {
						_, w := decodeRuneAt(s.input, end)
						end += w
					}
				}
				if state != stateNone {
				charloop:
					for end < limit {
						c, w := decodeRuneAt(s.input, end)
						switch state {
						case stateTagName:
							if isHtmlSpace(c) || '>' == c || '/' == c || '<' == c {
								// End processing of an escape exempt block when we
								// see a corresponding end tag.
								if s.inEscapeExemptBlock &&
									'/' == byteAt(s.input, start+1) &&
									s.textEscapingMode != plainTextMode &&
									s.canonicalElementName(start+2, end) == s.escapeExemptTagName {
									s.inEscapeExemptBlock = false
									s.escapeExemptTagName = ""
									s.haveEscapeExemptTag = false
									s.textEscapingMode = 0
								}
								typ = tagBeginToken
								typSet = true
								// Don't process content as attributes if we're
								// inside an escape exempt block.
								s.inTag = !s.inEscapeExemptBlock
								state = stateDone
								break charloop
							}
						case stateSlash:
							if javaIsLetter(c) {
								state = stateTagName
							} else if s.inEscapeExemptBlock {
								// Literal content: "</" not followed by a letter
								// is text, as it is in a browser's RAWTEXT state.
								if '<' == c {
									typ = textToken
									typSet = true
								} else {
									end += w
								}
								break charloop
							} else if '>' == c {
								// "</>" is a missing-end-tag-name error for which
								// a browser emits nothing, so it is an empty
								// comment here.
								typ = commentToken
								typSet = true
								state = stateDone
							} else {
								// Anything else after "</" is an
								// invalid-first-character-of-tag-name error that
								// starts a bogus comment running to the next '>'.
								state = stateEndTagBogusComment
							}
						case stateBang:
							if '-' == c {
								state = stateBangDash
							} else if '>' == c { // <!> is a valid html comment
								state = stateDone
								typ = commentToken
								typSet = true
							} else {
								state = stateDirective
							}
						case stateBangDash:
							if '-' == c {
								state = stateCommentDashAfterBang
							} else if '>' == c {
								// <!-> is a bogus comment that ends at the first '>'
								state = stateDone
								typ = commentToken
								typSet = true
							} else {
								state = stateDirective
							}
						case stateCommentDashAfterBang: // Just after "<!--"
							if '>' == c { // <!--> is a valid html comment
								state = stateDone
								typ = commentToken
								typSet = true
							} else if '-' == c {
								state = stateCommentStartDash
							} else {
								state = stateComment
							}
						case stateCommentStartDash: // Just after "<!---"
							if '>' == c { // <!---> is a valid html comment
								state = stateDone
								typ = commentToken
								typSet = true
							} else if '-' == c {
								// <!---- is in the comment end state, so --!> or
								// more dashes followed by > will close the
								// comment.
								state = stateCommentDashDash
							} else {
								state = stateComment
							}
						case stateComment:
							if '-' == c {
								state = stateCommentDash
							} else {
								state = stateComment
							}
						case stateCommentDash:
							// Anything but a second dash is ordinary comment
							// content, so "-x->" must not close the comment.
							if '-' == c {
								state = stateCommentDashDash
							} else {
								state = stateComment
							}
						case stateCommentDashDash:
							if '>' == c {
								state = stateDone
								typ = commentToken
								typSet = true
							} else if '!' == c { // --!> is also valid closing sequence
								state = stateCommentDashDashBang
							} else if '-' == c {
								state = stateCommentDashDash
							} else {
								state = stateComment
							}
						case stateCommentDashDashBang:
							if '>' == c {
								state = stateDone
								typ = commentToken
								typSet = true
							} else if '-' == c {
								state = stateCommentDash
							} else {
								state = stateComment
							}
						case stateDirective:
							if '>' == c {
								typ = directiveToken
								typSet = true
								state = stateDone
							}
						case stateBogusComment:
							if '>' == c {
								typ = qmarkMetaToken
								typSet = true
								state = stateDone
							}
						case stateEndTagBogusComment:
							if '>' == c {
								typ = commentToken
								typSet = true
								state = stateDone
							}
						case stateServerCode:
							if '%' == c {
								state = stateServerCodePct
							}
						case stateServerCodePct:
							if '>' == c {
								typ = serverCodeToken
								typSet = true
								state = stateDone
							} else if '%' != c {
								state = stateServerCode
							}
						case stateDone:
							panic("Unexpectedly DONE while lexing HTML token stream")
						}
						end += w
						if stateDone == state {
							break
						}
					}
					if end == limit {
						switch state {
						case stateDone:
						case stateBogusComment:
							typ = qmarkMetaToken
						case stateEndTagBogusComment:
							// A bogus comment that runs to the end of input is
							// still a comment.
							typ = commentToken
						case stateComment, stateCommentDash, stateCommentDashDash:
							typ = commentToken
						case stateDirective, stateServerCode, stateServerCodePct:
							typ = serverCodeToken
						case stateTagName:
							typ = tagBeginToken
						default:
							typ = textToken
						}
						if state != stateDone {
							typSet = true
						}
					}
				}
			}
		}
	}
	if !typSet {
		// A token that the state machine did not classify is text up to the
		// next '<'.
		for end < limit {
			c, w := decodeRuneAt(s.input, end)
			if c == '<' {
				break
			}
			end += w
		}
		typ = textToken
	}

	s.offset = end
	result := htmlTokenInstance(start, end, typ)
	if s.inTag {
		s.tagBodyState = s.tagBodyStateAfter(result)
	} else {
		s.tagBodyState = beforeNameTagBodyState
	}
	return result, true
}

// cancelPendingLiteralContent stops treating content after the current start
// tag as literal text.
func (s *htmlInputSplitter) cancelPendingLiteralContent() {
	s.inEscapeExemptBlock = false
	s.escapeExemptTagName = ""
	s.haveEscapeExemptTag = false
	s.textEscapingMode = 0
}

// tagBodyStateAfter returns the tag body state after t, a token lexed inside
// a tag.
func (s *htmlInputSplitter) tagBodyStateAfter(t htmlToken) tagBodyState {
	switch t.typ {
	case ignorableToken:
		// Whitespace ends an unquoted value and is otherwise insignificant.
		if s.tagBodyState == inUnquotedValueTagBodyState {
			return beforeNameTagBodyState
		}
		return s.tagBodyState
	case textToken:
		if s.tagBodyState == beforeNameTagBodyState || s.tagBodyState == afterNameTagBodyState {
			if s.tagBodyState == afterNameTagBodyState && t.tokenInContextMatches(s.input, "=") {
				return beforeValueTagBodyState
			}
			// Any other character here, even '=', is part of an attribute
			// name, except that a '/' which does not close the tag puts the
			// tokenizer back before an attribute name, so a name ending in
			// one cannot take a value.
			if s.input[t.end-1] == '/' {
				return beforeNameTagBodyState
			}
			return afterNameTagBodyState
		}
		// Text after '=' starts an unquoted value; more text continues it.
		return inUnquotedValueTagBodyState
	default:
		// A quoted value, tag start, or tag end.
		return beforeNameTagBodyState
	}
}

func (s *htmlInputSplitter) canonicalElementName(start, end int) string {
	return canonicalElementName(s.input[start:end])
}

func isIdentStart(ch rune) bool {
	return ch >= 'A' && ch <= 'z' && (ch <= 'Z' || ch >= 'a')
}

func reclassify(token htmlToken, typ htmlTokenType) htmlToken {
	return htmlTokenInstance(token.start, token.end, typ)
}

// runeAt returns the code point that starts at byte i of s, or 0 if i is at
// the end of s.
func runeAt(s string, i int) rune {
	if i >= len(s) {
		return 0
	}
	r, _ := decodeRuneAt(s, i)
	return r
}

// byteAt returns the byte at i of s, or 0 if i is at the end of s.
func byteAt(s string, i int) byte {
	if i >= len(s) {
		return 0
	}
	return s[i]
}
