package sanitizer

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// A flexible lexer for HTML.
// This is hairy code, but it is outside the TCB for the HTML sanitizer.

// valuelessAttribNames are attributes that can appear in HTML without a value.
//
// From http://issues.apache.org/jira/browse/XALANC-519
var valuelessAttribNames = map[string]bool{
	"checked": true, "compact": true, "declare": true, "defer": true,
	"disabled": true, "ismap": true, "multiple": true, "nohref": true,
	"noresize": true, "noshade": true, "nowrap": true, "readonly": true,
	"selected": true,
}

// mixedCaseForeignAttributeNames are SVG and MathML attribute names that are
// not lower-cased, because a browser distinguishes their case.
var mixedCaseForeignAttributeNames = map[string]bool{
	"attributeName": true, "attributeType": true, "baseFrequency": true,
	"baseProfile": true, "calcMode": true, "clipPathUnits": true,
	"contentScriptType": true, "defaultAction": true, "definitionURL": true,
	"diffuseConstant": true, "edgeMode": true, "externalResourcesRequired": true,
	"filterUnits": true, "focusHighlight": true, "gradientTransform": true,
	"gradientUnits": true, "initialVisibility": true, "kernelMatrix": true,
	"kernelUnitLength": true, "keyPoints": true, "keySplines": true,
	"keyTimes": true, "lengthAdjust": true, "limitingConeAngle": true,
	"markerHeight": true, "markerUnits": true, "markerWidth": true,
	"maskContentUnits": true, "maskUnits": true, "mediaCharacterEncoding": true,
	"mediaContentEncodings": true, "mediaSize": true, "mediaTime": true,
	"numOctaves": true, "pathLength": true, "patternContentUnits": true,
	"patternTransform": true, "patternUnits": true, "playbackOrder": true,
	"pointsAtX": true, "pointsAtY": true, "pointsAtZ": true,
	"preserveAlpha": true, "preserveAspectRatio": true, "primitiveUnits": true,
	"refX": true, "refY": true, "repeatCount": true, "repeatDur": true,
	"requiredExtensions": true, "requiredFeatures": true, "requiredFonts": true,
	"requiredFormats": true, "schemaLocation": true, "snapshotTime": true,
	"specularConstant": true, "specularExponent": true, "spreadMethod": true,
	"startOffset": true, "stdDeviation": true, "stitchTiles": true,
	"surfaceScale": true, "syncBehavior": true, "syncBehaviorDefault": true,
	"syncMaster": true, "syncTolerance": true, "syncToleranceDefault": true,
	"systemLanguage": true, "tableValues": true, "targetX": true, "targetY": true,
	"textLength": true, "timelineBegin": true, "transformBehavior": true,
	"viewBox": true, "xChannelSelector": true, "yChannelSelector": true,
	"zoomAndPan": true,
}

// mixedCaseForeignElementNames are SVG and MathML element names that are not
// lower-cased, because a browser distinguishes their case.
var mixedCaseForeignElementNames = map[string]bool{
	"animateColor": true, "animateMotion": true, "animateTransform": true,
	"clipPath": true, "feBlend": true, "feColorMatrix": true,
	"feComponentTransfer": true, "feComposite": true, "feConvolveMatrix": true,
	"feDiffuseLighting": true, "feDisplacementMap": true, "feDistantLight": true,
	"feDropShadow": true, "feFlood": true, "feFuncA": true, "feFuncB": true,
	"feFuncG": true, "feFuncR": true, "feGaussianBlur": true, "feImage": true,
	"feMerge": true, "feMergeNode": true, "feMorphology": true, "feOffset": true,
	"fePointLight": true, "feSpecularLighting": true, "feSpotLight": true,
	"feTile": true, "feTurbulence": true, "foreignObject": true,
	"linearGradient": true, "radialGradient": true, "solidColor": true,
	"textArea": true, "textPath": true,
}

// canonicalElementName normalizes the case of a name that is not name-spaced.
// This lower-cases HTML element names, but not ones for embedded SVG or
// MathML.
func canonicalElementName(elementName string) string {
	if strings.ContainsRune(elementName, ':') ||
		mixedCaseForeignElementNames[elementName] {
		return elementName
	}
	return toLower(elementName)
}

// canonicalAttributeName normalizes the case of a name that is not
// name-spaced.  This lower-cases HTML attribute names, but not ones for
// embedded SVG or MathML.
func canonicalAttributeName(attribName string) string {
	if strings.ContainsRune(attribName, ':') ||
		mixedCaseForeignAttributeNames[attribName] {
		return attribName
	}
	return toLower(attribName)
}

// canonicalKeywordAttributeValue normalizes the case of a keyword in an
// attribute value.
func canonicalKeywordAttributeValue(keywordValue string) string {
	return toLower(keywordValue)
}

// lexerState is the FSM that lets the lexer reclassify text tokens inside
// tags as attribute names and values.
type lexerState int

const (
	outsideTag lexerState = iota
	inTag
	sawName
	sawEq
)

// splitState is a state of the splitter's state machine for optimistically
// identifying tags and other html/xml/phpish structures.
type splitState int

const (
	stateTagname splitState = iota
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
	// stateEndTagBogusComment is after "</" and a character that cannot
	// start a tag name.
	stateEndTagBogusComment
	stateServerCode
	stateServerCodePct
)

// tagBodyState is where the splitter is within a tag body, mirroring the
// WHATWG tokenizer's attribute states closely enough to decide whether a
// quote character delimits an attribute value or is just part of a name or
// unquoted value.
type tagBodyState int

const (
	// beforeName is before an attribute name: after the tag name or a
	// completed value.
	beforeName tagBodyState = iota
	// afterName is after an attribute name, where '=' introduces its value.
	afterName
	// beforeValue is after an attribute name and '=', where a quote starts a
	// value.
	beforeValue
	// inUnquotedValue is in an unquoted attribute value, which only
	// whitespace or '>' ends.
	inUnquotedValue
)

// htmlInputSplitter breaks a document into tagBegin, tagEnd, directive,
// comment, serverCode and text tokens.  The matching of attribute names and
// values is done in a later step.
type htmlInputSplitter struct {
	// The source of HTML character data.
	input string
	// An offset into input.
	offset int
	// True iff the current character is inside a tag.
	inTag bool
	// True if inside a script, xmp, listing, or similar tag whose content
	// does not follow the normal escaping rules.
	inEscapeExemptBlock bool
	// escapeExemptTagName is the name of the close tag required to end the
	// current escape exempt block, or "" if there is none.  Preformatted
	// tags include <script>, <xmp>, etc. that may contain unescaped HTML
	// input.
	escapeExemptTagName string
	textEscapingMode    textEscapingMode
	// hasEscapeExemptTagName mirrors the original's null escapeExemptTagName.
	hasEscapeExemptTagName bool
	tagBodyState           tagBodyState
	// One token of buffering, as the original's AbstractTokenStream had.
	pending token
	valid   bool
}

func newHTMLInputSplitter(input string) *htmlInputSplitter {
	return &htmlInputSplitter{input: input, escapeExemptTagName: ""}
}

func (s *htmlInputSplitter) hasNext() bool {
	if !s.valid {
		s.pending, s.valid = s.produce()
	}
	return s.valid
}

func (s *htmlInputSplitter) next() token {
	if !s.hasNext() {
		panic("htmlInputSplitter: no next token")
	}
	t := s.pending
	s.valid = false
	return t
}

// cancelPendingLiteralContent stops treating content after the current start
// tag as literal text.
func (s *htmlInputSplitter) cancelPendingLiteralContent() {
	s.inEscapeExemptBlock = false
	s.escapeExemptTagName = ""
	s.hasEscapeExemptTagName = false
	s.textEscapingMode = pcdata
}

// produce makes sure that there is a token ready to yield.
func (s *htmlInputSplitter) produce() (token, bool) {
	t, ok := s.parseToken()
	if !ok {
		return token{}, false
	}

	// Handle escape-exempt blocks.  parseToken is only dimly aware of
	// escape-exempt blocks, so here we detect the beginning and ends of
	// escape exempt blocks, and reclassify as unescaped any tokens that
	// appear in the middle.
	if s.inEscapeExemptBlock {
		if t.kind != serverCode {
			// classify RCDATA as text since it can contain entities
			kind := unescaped
			if s.textEscapingMode == rcdata {
				kind = text
			}
			t = reclassify(t, kind)
		}
	} else {
		switch t.kind {
		case tagBegin:
			canonTagName := canonicalElementName(s.input[t.start+1 : t.end])
			if isTagFollowedByLiteralContent(canonTagName) {
				s.escapeExemptTagName = canonTagName
				s.hasEscapeExemptTagName = true
				s.textEscapingMode = modeForTag(canonTagName)
			}
		case tagEnd:
			s.inEscapeExemptBlock = s.hasEscapeExemptTagName
		}
	}
	return t, true
}

// parseToken reads one token from the input at offset, and reports whether it
// found one.  It leaves the splitter's tag body state as the token's kind and
// position require.
func (s *htmlInputSplitter) parseToken() (token, bool) {
	input := s.input
	start := s.offset
	limit := len(input)
	if start == limit {
		return token{}, false
	}

	ch, size := utf8.DecodeRuneInString(input[start:])
	end := start + size
	var kind tokenKind
	haveKind := false
	if s.inTag {
		switch {
		case '>' == ch:
			kind, haveKind = tagEnd, true
			s.inTag = false
		case '/' == ch:
			if end != limit && input[end] == '>' &&
				s.tagBodyState != beforeValue &&
				s.tagBodyState != inUnquotedValue {
				kind, haveKind = tagEnd, true
				s.inTag = false
				end++
			} else {
				kind, haveKind = text, true
			}
		case '=' == ch:
			kind, haveKind = text, true
		case ('"' == ch || '\'' == ch) && s.tagBodyState == beforeValue:
			// Only a quote that follows an attribute name and '=' delimits a
			// value.  Anywhere else in a tag the WHATWG tokenizer treats it
			// as an ordinary character of an attribute name or unquoted
			// value, so it must not pair with a later quote and swallow the
			// tag's '>' and whatever follows it (issue #189).
			kind, haveKind = qstring, true
			delim := ch
			for end < limit {
				c, csize := utf8.DecodeRuneInString(input[end:])
				if c == delim {
					end += csize
					break
				}
				end += csize
			}
		case !isHTMLSpace(ch):
			kind, haveKind = text, true
			for end < limit {
				c, csize := utf8.DecodeRuneInString(input[end:])
				// End a text chunk before />
				if s.tagBodyState != beforeValue &&
					s.tagBodyState != inUnquotedValue &&
					'/' == c && end+csize < limit &&
					input[end+csize] == '>' {
					break
				} else if '>' == c || '=' == c || isHTMLSpace(c) {
					break
				} else if '"' == c || '\'' == c {
					if end+csize < limit {
						ch2 := input[end+csize]
						if isHTMLSpace(rune(ch2)) || ch2 == '>' || ch2 == '/' {
							end += csize
							break
						}
					}
				}
				end += csize
			}
		default:
			// We skip whitespace tokens inside tag bodies.
			kind, haveKind = ignorable, true
			for end < limit && isHTMLSpace(rune(input[end])) {
				end++
			}
		}
	} else if '<' == ch {
		if end == limit {
			kind, haveKind = text, true
		} else {
			c, csize := utf8.DecodeRuneInString(input[end:])
			var state splitState
			hasState := false
			switch c {
			case '/': // close tag?
				state = stateSlash
				hasState = true
				end += csize
			case '!': // Comment or declaration
				if !s.inEscapeExemptBlock {
					state = stateBang
					hasState = true
				}
				end += csize
			case '?':
				if !s.inEscapeExemptBlock {
					state = stateBogusComment
					hasState = true
				}
				end += csize
			case '%':
				state = stateServerCode
				hasState = true
				end += csize
			default:
				if isIdentStart(c) && !s.inEscapeExemptBlock {
					state = stateTagname
					hasState = true
					end += csize
				} else if '<' == c {
					// A second '<' makes the first one text, and the text
					// token holds just that one character: the second starts
					// a token of its own.
					kind, haveKind = text, true
				} else {
					end += csize
				}
			}
			if hasState {
			charloop:
				for end < limit {
					c, csize := utf8.DecodeRuneInString(input[end:])
					switch state {
					case stateTagname:
						if isHTMLSpace(c) || '>' == c || '/' == c || '<' == c {
							// End processing of an escape exempt block when
							// we see a corresponding end tag.
							if s.inEscapeExemptBlock &&
								'/' == input[start+1] &&
								s.textEscapingMode != plainText &&
								s.escapeExemptTagName ==
									canonicalElementName(input[start+2:end]) {
								s.inEscapeExemptBlock = false
								s.escapeExemptTagName = ""
								s.hasEscapeExemptTagName = false
								s.textEscapingMode = pcdata
							}
							kind, haveKind = tagBegin, true
							// Don't process content as attributes if we're
							// inside an escape exempt block.
							s.inTag = !s.inEscapeExemptBlock
							state = stateDone
							break charloop
						}
					case stateSlash:
						if isLetterCodeUnit(c) {
							state = stateTagname
						} else if s.inEscapeExemptBlock {
							// Literal content: "</" not followed by a letter
							// is text, as it is in a browser's RAWTEXT state.
							if '<' == c {
								kind, haveKind = text, true
							} else {
								end += csize
							}
							break charloop
						} else if '>' == c {
							// "</>" is a missing-end-tag-name error for which
							// a browser emits nothing, so it is an empty
							// comment here.
							kind, haveKind = comment, true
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
							kind, haveKind = comment, true
						} else {
							state = stateDirective
						}
					case stateBangDash:
						if '-' == c {
							state = stateCommentDashAfterBang
						} else if '>' == c {
							// <!-> is a bogus comment that ends at the first
							// '>'
							kind, haveKind = comment, true
							state = stateDone
						} else {
							state = stateDirective
						}
					case stateCommentDashAfterBang: // Just after "<!--"
						if '>' == c { // <!--> is a valid html comment
							state = stateDone
							kind, haveKind = comment, true
						} else if '-' == c {
							state = stateCommentStartDash
						} else {
							state = stateComment
						}
					case stateCommentStartDash: // Just after "<!---"
						if '>' == c { // <!---> is a valid html comment
							state = stateDone
							kind, haveKind = comment, true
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
							kind, haveKind = comment, true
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
							kind, haveKind = comment, true
						} else if '-' == c {
							state = stateCommentDash
						} else {
							state = stateComment
						}
					case stateDirective:
						if '>' == c {
							kind, haveKind = directive, true
							state = stateDone
						}
					case stateBogusComment:
						if '>' == c {
							kind, haveKind = qmarkMeta, true
							state = stateDone
						}
					case stateEndTagBogusComment:
						if '>' == c {
							kind, haveKind = comment, true
							state = stateDone
						}
					case stateServerCode:
						if '%' == c {
							state = stateServerCodePct
						}
					case stateServerCodePct:
						if '>' == c {
							kind, haveKind = serverCode, true
							state = stateDone
						} else if '%' != c {
							state = stateServerCode
						}
					case stateDone:
						panic("Unexpectedly DONE while lexing HTML token stream")
					}
					end += csize
					if stateDone == state {
						break
					}
				}
				if end == limit {
					switch state {
					case stateDone:
					case stateBogusComment:
						kind, haveKind = qmarkMeta, true
					case stateEndTagBogusComment:
						// A bogus comment that runs to the end of input is
						// still a comment.
						kind, haveKind = comment, true
					case stateComment, stateCommentDash, stateCommentDashDash:
						kind, haveKind = comment, true
					case stateDirective, stateServerCode, stateServerCodePct:
						kind, haveKind = serverCode, true
					case stateTagname:
						kind, haveKind = tagBegin, true
					default:
						kind, haveKind = text, true
					}
				}
			}
		}
	}

	s.offset = end
	if !haveKind {
		for end < limit && input[end] != '<' {
			end++
		}
		s.offset = end
		kind = text
	}
	result := token{start: start, end: end, kind: kind}
	if s.inTag {
		s.tagBodyState = s.tagBodyStateAfter(result)
	} else {
		s.tagBodyState = beforeName
	}
	return result, true
}

// tagBodyStateAfter returns the tag body state after t, a token lexed inside
// a tag.
func (s *htmlInputSplitter) tagBodyStateAfter(t token) tagBodyState {
	switch t.kind {
	case ignorable:
		// Whitespace ends an unquoted value and is otherwise insignificant.
		if s.tagBodyState == inUnquotedValue {
			return beforeName
		}
		return s.tagBodyState
	case text:
		if s.tagBodyState == beforeName || s.tagBodyState == afterName {
			if s.tagBodyState == afterName &&
				t.tokenInContextMatches(s.input, "=") {
				return beforeValue
			}
			// Any other character here, even '=', is part of an attribute
			// name, except that a '/' which does not close the tag puts the
			// tokenizer back before an attribute name, so a name ending in
			// one cannot take a value.
			if s.input[t.end-1] == '/' {
				return beforeName
			}
			return afterName
		}
		// Text after '=' starts an unquoted value; more text continues it.
		return inUnquotedValue
	default:
		// A quoted value, tag start, or tag end.
		return beforeName
	}
}

func isIdentStart(ch rune) bool {
	return ch >= 'A' && ch <= 'z' && (ch <= 'Z' || ch >= 'a')
}

// isLetterCodeUnit reports whether the character that starts ch is a letter
// in the original's eyes.  It saw only UTF-16 code units, so a character
// outside the BMP is two surrogates, neither of which is a letter.
func isLetterCodeUnit(ch rune) bool {
	return ch < 0x10000 && unicode.IsLetter(ch)
}

// isValuelessAttribute reports whether the attribute can appear in HTML
// without a value.
func isValuelessAttribute(attribName string) bool {
	return valuelessAttribNames[canonicalAttributeName(attribName)]
}

// htmlLexer is the lexer that classifies tokens inside tags as attribute
// names and values.
type htmlLexer struct {
	input    string
	splitter *htmlInputSplitter
	state    lexerState
	// The splitter's tokens that have been read but not yet returned, in
	// order.
	lookahead []token
	// The token that produce has been asked for but not returned.
	pending token
	valid   bool
}

func newHTMLLexer(input string) *htmlLexer {
	return &htmlLexer{input: input, splitter: newHTMLInputSplitter(input)}
}

// cancelPendingLiteralContent cancels the literal-content mode tentatively
// selected from a start tag's name.  The tree-construction context can show
// that an HTML raw-text or RCDATA name actually denotes a foreign element,
// where those tokenizer modes do not apply.
func (l *htmlLexer) cancelPendingLiteralContent() {
	l.splitter.cancelPendingLiteralContent()
}

func (l *htmlLexer) hasNext() bool {
	if !l.valid {
		l.pending, l.valid = l.produce()
	}
	return l.valid
}

func (l *htmlLexer) next() token {
	if !l.hasNext() {
		panic("htmlLexer: no next token")
	}
	t := l.pending
	l.valid = false
	return t
}

// readToken returns the next splitter token, from the lookahead buffer if
// there is one, and reports whether one was available.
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

// peekToken returns the i-th splitter token after the current position
// without consuming it, or false if there is none.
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

// produce makes sure that there is a token ready to yield.  This may require
// fetching and combining multiple tokens from the underlying splitter.
func (l *htmlLexer) produce() (token, bool) {
	t, ok := l.readToken()
	if !ok {
		return token{}, false
	}

	// Keep track of whether we're inside a tag or not.
	switch t.kind {
	case tagBegin:
		l.state = inTag
	case tagEnd:
		if l.state == sawEq {
			// Distinguish <input type=checkbox checked=> from
			// <input type=checkbox checked>
			l.pushbackToken(t)
			l.state = inTag
			return token{start: t.start, end: t.start, kind: attrValue}, true
		}
		l.state = outsideTag
	case ignorable:
		// Drop ignorable tokens by reading the next one.
		return l.produce()
	default:
		switch l.state {
		case outsideTag:
			if t.kind == text || t.kind == unescaped {
				t = l.collapseSubsequent(t)
			}
		case inTag:
			if t.kind == text && !t.tokenInContextMatches(l.input, "=") {
				// Reclassify as attribute name
				t = reclassify(t, attrName)
				l.state = sawName
			}
		case sawName:
			if t.kind == text {
				if t.tokenInContextMatches(l.input, "=") {
					l.state = sawEq
					// Skip the '=' token
					return l.produce()
				}
				// Reclassify as attribute name
				t = reclassify(t, attrName)
			} else {
				l.state = inTag
			}
		case sawEq:
			if t.kind == text || t.kind == qstring {
				if t.kind == text {
					// Collapse adjacent text nodes to properly handle
					//   <a onclick=this.clicked=true>
					//   <a title=foo bar>
					t = l.collapseAttributeName(t)
				}
				// Reclassify as value
				t = reclassify(t, attrValue)
				l.state = inTag
			}
		}
	}
	return t, true
}

// collapseSubsequent collapses all the following tokens of the same type into
// t.
func (l *htmlLexer) collapseSubsequent(t token) token {
	collapsed := t
	for {
		next, ok := l.peekToken(0)
		if !ok || next.kind != t.kind {
			return collapsed
		}
		collapsed = joinTokens(collapsed, next)
		l.readToken()
	}
}

// collapseAttributeName collapses into the attribute value t the tokens that
// are not parts of an attribute value.  We should include any space or text
// adjacent to the value, but should stop at any of the following
// constructions:
//
//	space end-of-file              e.g. name=foo_
//	space valueless-attrib-name    e.g. name=foo checked
//	space tag-end                  e.g. name=foo />
//	space text space? '='          e.g. name=foo bar=
func (l *htmlLexer) collapseAttributeName(t token) token {
	nToMerge := 0
	for {
		peeked, ok := l.peekToken(nToMerge)
		if !ok {
			break
		}
		if peeked.kind == ignorable {
			tok, ok2 := l.peekToken(nToMerge + 1)
			if !ok2 {
				break
			}
			if tok.kind != text {
				break
			}
			if isValuelessAttribute(l.input[tok.start:tok.end]) {
				break
			}
			eq, ok3 := l.peekToken(nToMerge + 2)
			if ok3 && eq.kind == ignorable {
				eq, ok3 = l.peekToken(nToMerge + 3)
			}
			if !ok3 || eq.tokenInContextMatches(l.input, "=") {
				break
			}
		} else if peeked.kind != text {
			break
		}
		nToMerge++
	}
	if nToMerge == 0 {
		return t
	}
	end := t.end
	for ; nToMerge > 0; nToMerge-- {
		read, ok := l.readToken()
		if !ok {
			break
		}
		end = read.end
	}
	return token{start: t.start, end: end, kind: text}
}
