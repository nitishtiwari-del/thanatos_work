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

// Sanitize sanitizes the given HTML by applying the given policy to it.
//
// This method has no return value since policies are assumed to render things
// they accept and do nothing on things they reject.  Use [Renderer] to render
// content to an output buffer.
//
// html is a snippet of HTML to sanitize, and policy receives events based on
// the tokens in it.  Typically that policy ends up routing the events to a
// Renderer after filtering.  A PolicyBuilder provides an easy way to create
// policies.
func Sanitize(html string, policy Policy) {
	SanitizeWithProcessor(html, policy, Processors.Identity)
}

// SanitizeWithProcessor sanitizes the given HTML by applying the given policy
// to it, letting a processor reinterpret the parse events first.
//
// Since the policy encapsulates its output buffer, the preprocessor is not in
// the policy's trusted computing base.
func SanitizeWithProcessor(html string, policy Policy, preprocessor EventProcessor) {
	htmlContent := html

	receiver := initializePolicy(policy, preprocessor)

	receiver.OpenDocument()

	lex := newLexer(htmlContent)
	// The attribute list is reused so that a policy can remove attributes in
	// place without a copy per tag.
	attrs := newAttrList()
	foreignContent := newForeignContentContext()
	for lex.hasNext() {
		token := lex.next()
		switch token.typ {
		case textToken:
			receiver.Text(decodeHtml(htmlContent[token.start:token.end], false))
		case unescapedToken:
			receiver.Text(stripBannedCodeunitsString(htmlContent[token.start:token.end]))
		case tagBeginToken:
			if charAt(htmlContent, token.start+1) == '/' { // A close tag.
				elementName := canonicalElementName(
					htmlContent[token.start+2 : token.end])
				ended := false
				for lex.hasNext() {
					// skip tokens until we see a ">"
					if lex.next().typ == tagEndToken {
						ended = true
						break
					}
				}
				if !ended {
					// The input ended inside the tag.  A browser drops the tag
					// whole, so there is nothing to close.
					continue
				}
				receiver.CloseTag(elementName)
				foreignContent.processEndTag(elementName)
			} else {
				attrs.Clear()

				attrsReadyForName := true
				selfClosing := false
				ended := false
			tagBody:
				for lex.hasNext() {
					tagBodyToken := lex.next()
					switch tagBodyToken.typ {
					case attrNameToken:
						if !attrsReadyForName {
							// Last attribute added was valueless.
							attrs.AddValue(attrs.Last())
						} else {
							attrsReadyForName = false
						}
						attrs.AddName(canonicalAttributeName(
							htmlContent[tagBodyToken.start:tagBodyToken.end]))
					case attrValueToken:
						attributeContentRaw := stripQuotes(
							htmlContent[tagBodyToken.start:tagBodyToken.end])
						attrs.AddValue(decodeHtml(attributeContentRaw, true))
						attrsReadyForName = true
					case tagEndToken:
						// The splitter only combines the solidus with the
						// greater-than sign when the tokenizer is in a state
						// where the solidus sets the self-closing flag.
						selfClosing = htmlContent[tagBodyToken.start] == '/'
						ended = true
						break tagBody
					default:
						// Just drop anything not recognized
					}
				}
				if !ended {
					// The input ended inside the tag.  A browser drops the tag
					// whole, attributes and all; the text before it stands.
					continue
				}
				if !attrsReadyForName {
					attrs.AddValue(attrs.Last())
				}
				elementName := canonicalElementName(
					htmlContent[token.start+1 : token.end])
				// Decided before the policy sees the attributes, since it may
				// edit them.
				closesItself := foreignContent.processStartTag(elementName, attrs, selfClosing)
				if closesItself && isTagFollowedByLiteralContent(elementName) {
					// The splitter tentatively chose an HTML raw-text or
					// RCDATA mode from the name alone.  Foreign elements stay
					// in the data state, and this one has already closed.
					lex.cancelPendingLiteralContent()
				}
				receiver.OpenTag(elementName, attrs)
				if closesItself {
					receiver.CloseTag(elementName)
				}
			}
		default:
			// Ignore comments, XML prologues, processing instructions, and other
			// stuff that shouldn't show up in the output.
		}
	}

	receiver.CloseDocument()
}

// stripQuotes removes the quotes around an encoded attribute value.
func stripQuotes(encodedAttributeValue string) string {
	n := len(encodedAttributeValue)
	if n > 0 {
		last := encodedAttributeValue[n-1]
		if last == '"' || last == '\'' {
			start := 0
			if n != 1 && last == encodedAttributeValue[0] {
				start = 1
			}
			// A browser deals with a missing left quote, as in
			// <img src=foo.png">, but generally not with a missing right one,
			// as in <img src="foo.png>.
			return encodedAttributeValue[start : n-1]
		}
	}
	return encodedAttributeValue
}

func initializePolicy(policy Policy, preprocessor EventProcessor) EventReceiver {
	balancer := NewTagBalancer(policy)

	// According to Opera the maximum table nesting depth seen in the wild is
	// 795, but 99.99% of documents have a table nesting depth of less than 22.
	// Since each table has a nesting depth of 4 (incl. TBODY), this leads to a
	// document depth of 90 (incl. HTML & BODY).
	// Obviously table nesting depth is not the same as whole document depth,
	// but it is the best proxy I have available.
	// See http://devfiles.myopera.com/articles/590/maxtabledepth-url.htm for
	// the original data.

	// Webkit defines the maximum HTML parser tree depth as 512.
	// http://trac.webkit.org/browser/trunk/Source/WebCore/page/Settings.h#L408
	// static const unsigned defaultMaximumHTMLParserDOMTreeDepth = 512;

	// The first number gives us a lower bound on the nesting depth we allow,
	// 90, and the second gives us an upper bound: 512.
	// We do not want to bump right up against that limit.
	// 256 is substantially larger than the lower bound and well clear of the
	// upper bound.
	balancer.SetNestingLimit(256)
	return preprocessor.Wrap(balancer)
}

// htmlInsertionMode is the HTML insertion mode that remains in force while
// foreign rules run.
type htmlInsertionMode uint8

const (
	inBody htmlInsertionMode = iota
	inTable
	inCell
)

// namespace is the namespace of a tree-construction node.
type namespace uint8

const (
	htmlNamespace namespace = iota
	svgNamespace
	mathmlNamespace
)

// maxDepth matches the sanitizer's output nesting limit without growing
// unchecked.
const maxDepth = 256

// foreignContentContext tracks the tree-construction context needed for
// self-closing flags.
type foreignContentContext struct {
	// openElements holds the elements from the first open foreign root through
	// the current node.
	openElements []*openElement
	// formElementPointerSet reports whether the known HTML context has a
	// non-null form element pointer.
	formElementPointerSet bool
	// trackedFormElement is the form pointer's target, when that element is in
	// the tracked region.
	trackedFormElement *openElement
	// simpleTable is a table inserted in known in-body mode, before any child
	// tag.
	simpleTable *openElement
	// simpleTableReturnMode is the mode to restore when simpleTable closes.
	simpleTableReturnMode htmlInsertionMode
	// htmlInsertionMode is the HTML mode that remains in force while foreign
	// rules run.
	htmlInsertionMode htmlInsertionMode
	// untrackedTables holds the tables open below the tracked region, innermost
	// last.  Each is in table scope, since a template makes the context
	// unknown.  The number is bounded to limit the memory spent on untracked
	// tables that never close.
	untrackedTables []untrackedTable
	// unknown is true once the browser's context can no longer be derived from
	// the tracked elements: the bounded stack was exhausted, or a tag's effect
	// depended on untracked ancestors or on the insertion mode.  The legacy
	// HTML behavior is the conservative fallback for ordinary tags from that
	// point onward.
	unknown bool
	// lastTagUsedForeignRules reports whether the most recently processed tag was
	// processed in SVG or MathML rather than under the HTML tree-building rules.
	lastTagUsedForeignRules bool
	// lastForeignStartTagPushedElement reports whether the most recent foreign
	// start pushed a tracked element.
	lastForeignStartTagPushedElement bool
	// lastStartSerial is the opaque identity of the node pushed by the most
	// recent start, or zero.
	lastStartSerial int
	// nextElementSerial is the next opaque identity assigned to a tracked
	// tree-construction node.
	nextElementSerial int
	// foreignElementsPoppedByLastEndTag holds the foreign element names popped
	// by the most recent end tag, inner first.
	foreignElementsPoppedByLastEndTag []string
	// foreignElementSerialsPoppedByLastEndTag holds the identities parallel to
	// foreignElementsPoppedByLastEndTag.
	foreignElementSerialsPoppedByLastEndTag []int
}

// newForeignContentContext returns a context that tracks one document's
// foreign content, numbering the identities it mints from one: zero is the
// value for a node it does not track.
func newForeignContentContext() *foreignContentContext {
	return &foreignContentContext{nextElementSerial: 1}
}

// maxUntrackedTables bounds the memory spent on untracked tables that never
// close.
const maxUntrackedTables = 32

// formElementPointerIsSet reports whether the known HTML context has a
// non-null form element pointer.
func (f *foreignContentContext) formElementPointerIsSet() bool {
	return f.formElementPointerSet
}

// isUnknown reports whether the browser's context can no longer be derived
// from the tracked elements, after which tags are judged under the legacy HTML
// rules whatever namespace the browser is really in.
func (f *foreignContentContext) isUnknown() bool { return f.unknown }

// lastTagUsedForeignContentRules reports whether the most recently processed tag
// was processed in SVG or MathML rather than under the HTML tree-building rules.
func (f *foreignContentContext) lastTagUsedForeignContentRules() bool {
	return f.lastTagUsedForeignRules
}

// usesHtmlRulesForStartTag reports whether the start tag is processed under HTML
// tree-construction rules given the current node: under a MathML text
// integration point, or an HTML integration point, or in annotation-xml with an
// SVG foreignObject, HTML rules apply to names other than the two MathML marks.
func usesHtmlRulesForStartTag(current *openElement, elementName string) bool {
	if current == nil || current.namespace == htmlNamespace {
		return true
	}
	if current.mathTextIntegrationPoint &&
		elementName != "mglyph" &&
		elementName != "malignmark" {
		return true
	}
	return current.htmlIntegrationPoint ||
		(current.namespace == mathmlNamespace &&
			current.elementName == "annotation-xml" &&
			elementName == "svg")
}

// markFormElementPointerSet records a form pointer whose target may be outside
// the tracked region.
func (f *foreignContentContext) markFormElementPointerSet() {
	f.formElementPointerSet = true
}

// clearFormElementPointer clears the form pointer and any target that is still
// tracked.
func (f *foreignContentContext) clearFormElementPointer() {
	f.formElementPointerSet = false
	f.trackedFormElement = nil
}

// lastStartTagOpenedIntegrationPoint reports whether the most recent foreign
// start established an integration point.
func (f *foreignContentContext) lastStartTagOpenedIntegrationPoint() bool {
	if !f.lastTagUsedForeignRules || !f.lastForeignStartTagPushedElement {
		return false
	}
	current := f.currentElement()
	return current != nil &&
		(current.mathTextIntegrationPoint || current.htmlIntegrationPoint)
}

// lastStartTagPushedSerial returns the opaque identity of the
// tree-construction node pushed by the most recent start tag, in any namespace,
// or zero if that tag pushed nothing that is still tracked.
func (f *foreignContentContext) lastStartTagPushedSerial() int {
	return f.lastStartSerial
}

// popNodeWithSerial pops the node with this identity and every node above it.
//
// The balancer calls this after it has sent an end tag for a forwarded element
// that these rules ignored, so that this context keeps describing the output
// actually written rather than the tree a browser builds from the input, which
// the output no longer reproduces there.
func (f *foreignContentContext) popNodeWithSerial(serial int) {
	if f.unknown || serial == 0 {
		return
	}
	for i := len(f.openElements) - 1; i >= 0; i-- {
		if f.openElements[i].serial != serial {
			continue
		}
		for j := i; j < len(f.openElements); j++ {
			popped := f.openElements[j]
			if popped == f.trackedFormElement {
				f.trackedFormElement = nil
			}
			if popped == f.simpleTable {
				f.simpleTable = nil
				f.htmlInsertionMode = f.simpleTableReturnMode
			}
		}
		f.openElements = f.openElements[:i]
		return
	}
}

// isNodeOpen reports whether the node with this identity is still on the
// tracked stack.  It is false once a breakout or an end tag has popped it, and
// when the context is unknown.
func (f *foreignContentContext) isNodeOpen(serial int) bool {
	if f.unknown || serial == 0 {
		return false
	}
	for i := len(f.openElements) - 1; i >= 0; i-- {
		if f.openElements[i].serial == serial {
			return true
		}
	}
	return false
}

// isInForeignContent reports whether a known current node is in SVG or MathML.
func (f *foreignContentContext) isInForeignContent() bool {
	current := f.currentElement()
	return !f.unknown && current != nil && current.namespace != htmlNamespace
}

// startTagUsesForeignContentRules reports whether this start tag would use
// foreign-content tree-building rules.
func (f *foreignContentContext) startTagUsesForeignContentRules(elementName string, attrs *AttrList) bool {
	if f.unknown {
		return false
	}
	current := f.currentElement()
	return !usesHtmlRulesForStartTag(current, elementName) &&
		!breaksOutOfForeignContent(elementName, attrs)
}

// foreignElementsPoppedByStartTag returns the number of foreign elements an
// HTML breakout start would pop.
func (f *foreignContentContext) foreignElementsPoppedByStartTag(elementName string, attrs *AttrList) int {
	if f.unknown {
		return 0
	}
	current := f.currentElement()
	if usesHtmlRulesForStartTag(current, elementName) ||
		!breaksOutOfForeignContent(elementName, attrs) {
		return 0
	}
	count := 0
	for i := len(f.openElements) - 1; i >= 0; i-- {
		open := f.openElements[i]
		if open.namespace == htmlNamespace ||
			open.mathTextIntegrationPoint ||
			open.htmlIntegrationPoint {
			break
		}
		count++
	}
	return count
}

// outermostForeignElementName returns the outermost SVG or MathML element in
// the tracked foreign region, or "" if there is none.
func (f *foreignContentContext) outermostForeignElementName() string {
	if f.unknown {
		return ""
	}
	for _, open := range f.openElements {
		if open.namespace != htmlNamespace {
			return open.elementName
		}
	}
	return ""
}

// hasForeignElementNamed reports whether the foreign end-tag walk would find
// this local name.
func (f *foreignContentContext) hasForeignElementNamed(elementName string) bool {
	if !f.isInForeignContent() {
		return false
	}
	for i := len(f.openElements) - 1; i >= 0; i-- {
		open := f.openElements[i]
		if open.namespace == htmlNamespace {
			return false
		}
		if asciiEqualsIgnoreCase(open.elementName, elementName) {
			return true
		}
	}
	return false
}

// ignoreEndTagUnderHtmlRules records an HTML end tag known to be ignored
// without changing context.
func (f *foreignContentContext) ignoreEndTagUnderHtmlRules() {
	f.lastTagUsedForeignRules = false
	f.foreignElementsPoppedByLastEndTag = f.foreignElementsPoppedByLastEndTag[:0]
	f.foreignElementSerialsPoppedByLastEndTag = f.foreignElementSerialsPoppedByLastEndTag[:0]
}

// processStartTag updates the context for a start tag and returns whether its
// self-closing flag is honored by tree construction.
func (f *foreignContentContext) processStartTag(elementName string, attrs *AttrList, selfClosing bool) bool {
	f.lastTagUsedForeignRules = false
	f.lastForeignStartTagPushedElement = false
	f.lastStartSerial = 0
	f.foreignElementsPoppedByLastEndTag = f.foreignElementsPoppedByLastEndTag[:0]
	f.foreignElementSerialsPoppedByLastEndTag = f.foreignElementSerialsPoppedByLastEndTag[:0]
	if f.unknown {
		return selfClosing && isForeignContentRoot(elementName)
	}

	current := f.currentElement()
	usesHtmlRules := usesHtmlRulesForStartTag(current, elementName)
	if !usesHtmlRules && breaksOutOfForeignContent(elementName, attrs) {
		f.popToHtmlOrIntegrationPoint()
		usesHtmlRules = true
	}

	if usesHtmlRules {
		return f.processHtmlStartTag(elementName, attrs, selfClosing)
	}

	// Any other start tag in foreign content inherits the current namespace,
	// even one named "svg" or "math".
	f.lastTagUsedForeignRules = true
	if !selfClosing {
		ns := htmlNamespace
		if current != nil {
			ns = current.namespace
		}
		opened := newOpenElement(elementName, ns, attrs)
		f.push(opened)
		f.lastForeignStartTagPushedElement = !f.unknown && f.currentElement() == opened
	}
	return selfClosing
}

// processEndTag updates the context using the foreign-content or HTML end-tag
// rules.
func (f *foreignContentContext) processEndTag(elementName string) {
	f.lastTagUsedForeignRules = false
	f.foreignElementsPoppedByLastEndTag = f.foreignElementsPoppedByLastEndTag[:0]
	f.foreignElementSerialsPoppedByLastEndTag = f.foreignElementSerialsPoppedByLastEndTag[:0]
	if f.unknown {
		return
	}
	if len(f.openElements) == 0 {
		if elementName == "form" {
			f.formElementPointerSet = false
			f.trackedFormElement = nil
		}
		f.trackUntrackedHtmlEndTag(elementName)
		return
	}

	if f.currentElement().namespace == htmlNamespace {
		f.processEndTagUnderHtmlRules(elementName)
		return
	}

	if elementName == "br" || elementName == "p" {
		f.popToHtmlOrIntegrationPoint()
		f.processEndTagUnderHtmlRules(elementName)
		return
	}

	// The foreign-content end-tag algorithm walks down from the current node.
	// A foreign node with the tag name closes, along with every node above it.
	// At the first HTML node the browser reprocesses the token under the rules
	// of its current HTML insertion mode instead.
	for i := len(f.openElements) - 1; i >= 0; i-- {
		open := f.openElements[i]
		if open.namespace == htmlNamespace {
			break
		}
		if asciiEqualsIgnoreCase(open.elementName, elementName) {
			f.lastTagUsedForeignRules = true
			for j := len(f.openElements) - 1; j >= i; j-- {
				popped := f.openElements[j]
				f.foreignElementsPoppedByLastEndTag = append(
					f.foreignElementsPoppedByLastEndTag, popped.elementName)
				f.foreignElementSerialsPoppedByLastEndTag = append(
					f.foreignElementSerialsPoppedByLastEndTag, popped.serial)
			}
			f.openElements = f.openElements[:i]
			return
		}
	}
	f.processEndTagUnderHtmlRules(elementName)
}

// processEndTagUnderHtmlRules applies an end tag that a browser processes
// under the rules of its current HTML insertion mode.
//
// Only outcomes that follow from the tracked elements alone are modeled.
// Anything that depends on the untracked ancestors of the foreign root, on the
// insertion mode, or on the list of active formatting elements makes the
// context unknown, which fails closed: self-closing flags are no longer
// honored.
func (f *foreignContentContext) processEndTagUnderHtmlRules(elementName string) {
	if f.simpleTable != nil {
		if elementName == "table" && f.currentElement() == f.simpleTable {
			f.openElements = f.openElements[:len(f.openElements)-1]
			f.simpleTable = nil
			f.htmlInsertionMode = f.simpleTableReturnMode
		} else {
			f.becomeUnknown()
		}
		return
	}
	if setContains(tableScopedElementNames, elementName) || elementName == "template" {
		// Table scope is bounded only by html, table and template, so these end
		// tags reach past integration points to untracked ancestors, and what
		// they close depends on the insertion mode.
		f.becomeUnknown()
		return
	}
	if setContains(ignoredHtmlEndTagNames, elementName) {
		return
	}
	if elementName == "form" {
		form := f.trackedFormElement
		f.formElementPointerSet = false
		f.trackedFormElement = nil
		if form != nil {
			formIndex := -1
			for i, open := range f.openElements {
				if open == form {
					formIndex = i
					break
				}
			}
			if formIndex >= 0 && f.isInDefaultScope(formIndex) {
				// Outside template contents, </form> removes the form without
				// popping the elements above it.
				f.generateImpliedEndTags("")
				f.openElements = append(f.openElements[:formIndex], f.openElements[formIndex+1:]...)
			}
		}
		return
	}
	anyOther := !setContains(specificEndTagRuleNames, elementName)
	formatting := setContains(formattingElementNames, elementName)
	heading := isHeadingName(elementName)
	for i := len(f.openElements) - 1; i >= 0; i-- {
		open := f.openElements[i]
		if open.namespace != htmlNamespace {
			// Integration points and annotation-xml are in the special
			// category and bound every scope.  Other foreign elements are
			// transparent to both kinds of search.
			if open.special {
				return
			}
			continue
		}
		openName := open.elementName
		if asciiEqualsIgnoreCase(openName, elementName) ||
			(heading && isHeadingName(openName)) {
			oneFormattingEntryRemoved := (*openElement)(nil)
			if formatting {
				oneFormattingEntryRemoved = open
			}
			f.popTrackedElementsFrom(i, setContains(activeFormattingMarkerElementNames, elementName),
				oneFormattingEntryRemoved)
			return
		}
		if anyOther {
			// "Any other end tag" stops at any element in the special category.
			if setContains(ambiguouslySpecialHtmlElementNames, openName) {
				f.becomeUnknown()
				return
			}
			if setContains(specialHtmlElementNames, openName) {
				return
			}
			continue
		}
		if setContains(defaultScopeBoundaryNames, openName) ||
			(elementName == "li" && (openName == "ol" || openName == "ul")) ||
			(elementName == "p" && openName == "button") {
			// Not in scope: the token is ignored, or for </p> an empty p is
			// inserted and closed at once.
			return
		}
		if formatting && setContains(specialHtmlElementNames, openName) {
			// The adoption agency algorithm restructures the stack around this
			// "furthest block", dropping the foreign nodes above it.
			f.becomeUnknown()
			return
		}
	}
	if len(f.openElements) == 0 {
		return
	}
	// Nothing tracked bounded the search, so whether the token closes the whole
	// foreign region depends on the untracked HTML ancestors.
	f.becomeUnknown()
}

func (f *foreignContentContext) processHtmlStartTag(elementName string, attrs *AttrList, selfClosing bool) bool {
	if f.simpleTable != nil {
		// A child start tag is where the in-table modes start implying or
		// foster-parenting elements.  Keep the empty-table case exact and fail
		// closed for the rest.
		f.becomeUnknown()
		return selfClosing && isForeignContentRoot(elementName)
	}

	var ns namespace
	switch elementName {
	case "svg":
		ns = svgNamespace
	case "math":
		ns = mathmlNamespace
	default:
		if len(f.openElements) == 0 {
			f.trackUntrackedHtmlStartTag(elementName)
			if f.unknown {
				return false
			}
		}
		if setContains(unmodeledContextChangingStartTagNames, elementName) {
			f.becomeUnknown()
			return false
		}
		if elementName == "form" {
			if f.htmlInsertionMode == inTable {
				// "In table" inserts a new form and immediately pops it.
				if !f.formElementPointerSet {
					f.formElementPointerSet = true
					f.trackedFormElement = nil
				}
				return false
			}
			f.processFormStartTag(attrs)
			return false
		}
		if len(f.openElements) == 0 {
			return false
		}
		if setContains(tableStructureStartTagNames, elementName) {
			if f.htmlInsertionMode != inBody {
				f.becomeUnknown()
			}
			return false
		}
		switch {
		case setContains(pClosingStartTagNames, elementName) ||
			elementName == "pre" || elementName == "listing" ||
			elementName == "plaintext" || elementName == "xmp":
			if !f.closePIfInButtonScope() {
				return false
			}
		case isHeadingName(elementName):
			if !f.closePIfInButtonScope() {
				return false
			}
			current := f.currentElement()
			if current.namespace == htmlNamespace && isHeadingName(current.elementName) {
				f.openElements = f.openElements[:len(f.openElements)-1]
			}
		case elementName == "li":
			if !f.closeListOrDescriptionItemForStart(true) || !f.closePIfInButtonScope() {
				return false
			}
		case elementName == "dd" || elementName == "dt":
			if !f.closeListOrDescriptionItemForStart(false) || !f.closePIfInButtonScope() {
				return false
			}
		case elementName == "button":
			buttonIndex := f.findHtmlElementInDefaultScope("button", true)
			if buttonIndex >= 0 {
				if !f.popTrackedElementsFrom(buttonIndex, false, nil) {
					return false
				}
			}
		case elementName == "a":
			if f.findOpenHtmlElement("a") >= 0 {
				f.becomeUnknown()
				return false
			}
		case elementName == "nobr":
			if f.findHtmlElementInDefaultScope("nobr", false) >= 0 {
				f.becomeUnknown()
				return false
			}
		case elementName == "select":
			selectIndex := f.findHtmlElementInDefaultScope("select", false)
			if selectIndex >= 0 {
				// A nested select start tag is ignored after popping the first.
				if !f.popTrackedElementsFrom(selectIndex, false, nil) {
					return false
				}
				return false
			}
		case elementName == "option":
			if f.findHtmlElementInDefaultScope("select", false) >= 0 {
				f.generateImpliedEndTags("optgroup")
			} else if f.isCurrentHtmlElement("option") {
				f.openElements = f.openElements[:len(f.openElements)-1]
			}
		case elementName == "optgroup":
			if f.findHtmlElementInDefaultScope("select", false) >= 0 {
				f.generateImpliedEndTags("")
			} else if f.isCurrentHtmlElement("option") {
				f.openElements = f.openElements[:len(f.openElements)-1]
			}
		case elementName == "input":
			if f.htmlInsertionMode == inTable && hasHiddenInputType(attrs) {
				return false
			}
			selectIndex := f.findHtmlElementInDefaultScope("select", false)
			if selectIndex >= 0 {
				if !f.popTrackedElementsFrom(selectIndex, false, nil) {
					return false
				}
			}
		case elementName == "hr":
			if !f.closePIfInButtonScope() {
				return false
			}
			if f.findHtmlElementInDefaultScope("select", false) >= 0 {
				f.generateImpliedEndTags("")
			}
		case setContains(unmodeledHtmlStartTagNames, elementName):
			f.becomeUnknown()
			return false
		case elementName == "image":
			// The in-body rules rewrite image to the void img element.
			return false
		case elementName == "table":
			if f.htmlInsertionMode == inTable {
				f.becomeUnknown()
				return false
			}
			if f.findHtmlElementInDefaultScope("p", true) >= 0 {
				// Only a no-quirks document closes the p, and the sanitizer
				// cannot know the mode of the document that embeds its output.
				f.becomeUnknown()
				return false
			}
			table := newOpenElement(elementName, htmlNamespace, attrs)
			f.push(table)
			if !f.unknown {
				f.simpleTable = table
				f.simpleTableReturnMode = f.htmlInsertionMode
				f.htmlInsertionMode = inTable
			}
			return false
		}

		if !setContains(htmlTreeBuilderVoidElementNames, elementName) &&
			!setContains(ignoredHtmlStartTagNames, elementName) {
			f.push(newOpenElement(elementName, htmlNamespace, attrs))
		}
		// HTML ignores the self-closing flag on ordinary non-void elements.
		// Void elements are already empty and need no synthetic close event.
		return false
	}

	if !selfClosing {
		f.push(newOpenElement(elementName, ns, attrs))
	}
	return selfClosing
}

func (f *foreignContentContext) processFormStartTag(attrs *AttrList) {
	if f.formElementPointerSet {
		return
	}
	f.formElementPointerSet = true
	if len(f.openElements) == 0 {
		return
	}
	if !f.closePIfInButtonScope() {
		return
	}
	form := newOpenElement("form", htmlNamespace, attrs)
	f.push(form)
	if !f.unknown {
		f.trackedFormElement = form
	}
}

func (f *foreignContentContext) closePIfInButtonScope() bool {
	pIndex := f.findHtmlElementInDefaultScope("p", true)
	if pIndex >= 0 {
		return f.popTrackedElementsFrom(pIndex, false, nil)
	}
	return true
}

func (f *foreignContentContext) closeListOrDescriptionItemForStart(listItem bool) bool {
	for i := len(f.openElements) - 1; i >= 0; i-- {
		open := f.openElements[i]
		if open.namespace == htmlNamespace &&
			(listItem && open.elementName == "li" ||
				!listItem && (open.elementName == "dd" || open.elementName == "dt")) {
			return f.popTrackedElementsFrom(i, false, nil)
		}
		if open.namespace == htmlNamespace &&
			setContains(ambiguouslySpecialHtmlElementNames, open.elementName) {
			f.becomeUnknown()
			return false
		}
		if isSpecial(open) && !isHtmlElement(open, "address") &&
			!isHtmlElement(open, "div") && !isHtmlElement(open, "p") {
			return true
		}
	}
	return true
}

// popTrackedElementsFrom pops a known suffix, or fails closed if doing so
// leaves formatting elements only in the active formatting list.
//
// A later start tag could reconstruct those elements and put Chrome back in
// HTML content while this bounded tracker believed that the current node was
// foreign.
func (f *foreignContentContext) popTrackedElementsFrom(fromIndex int, allFormattingEntriesAreCleared bool, oneFormattingEntryRemoved *openElement) bool {
	if !allFormattingEntriesAreCleared {
		for i := len(f.openElements) - 1; i >= fromIndex; i-- {
			open := f.openElements[i]
			if open.namespace == htmlNamespace &&
				setContains(formattingElementNames, open.elementName) &&
				open != oneFormattingEntryRemoved {
				f.becomeUnknown()
				return false
			}
		}
	}
	f.openElements = f.openElements[:fromIndex]
	return true
}

func (f *foreignContentContext) generateImpliedEndTags(except string) {
	for len(f.openElements) != 0 {
		current := f.currentElement()
		if current.namespace != htmlNamespace ||
			!setContains(impliedEndTagNames, current.elementName) ||
			current.elementName == except {
			return
		}
		f.openElements = f.openElements[:len(f.openElements)-1]
	}
}

func (f *foreignContentContext) findHtmlElementInDefaultScope(elementName string, buttonScope bool) int {
	for i := len(f.openElements) - 1; i >= 0; i-- {
		open := f.openElements[i]
		if isHtmlElement(open, elementName) {
			return i
		}
		if open.namespace != htmlNamespace {
			if open.special {
				return -1
			}
		} else if setContains(defaultScopeBoundaryNames, open.elementName) ||
			(buttonScope && open.elementName == "button") {
			return -1
		}
	}
	return -1
}

func (f *foreignContentContext) isInDefaultScope(targetIndex int) bool {
	for i := len(f.openElements) - 1; i > targetIndex; i-- {
		open := f.openElements[i]
		if open.namespace != htmlNamespace {
			if open.special {
				return false
			}
		} else if setContains(defaultScopeBoundaryNames, open.elementName) {
			return false
		}
	}
	return true
}

func (f *foreignContentContext) findOpenHtmlElement(elementName string) int {
	for i := len(f.openElements) - 1; i >= 0; i-- {
		if isHtmlElement(f.openElements[i], elementName) {
			return i
		}
	}
	return -1
}

func (f *foreignContentContext) isCurrentHtmlElement(elementName string) bool {
	return isHtmlElement(f.currentElement(), elementName)
}

func isHtmlElement(open *openElement, elementName string) bool {
	return open != nil && open.namespace == htmlNamespace &&
		elementName == open.elementName
}

func isSpecial(open *openElement) bool {
	if open.namespace == htmlNamespace {
		return setContains(specialHtmlElementNames, open.elementName)
	}
	return open.special
}

func hasHiddenInputType(attrs *AttrList) bool {
	for i := 0; i+1 < len(attrs.Pairs); i += 2 {
		if attrs.Pairs[i] == "type" {
			// The tokenizer drops all but the first of duplicate attributes.
			return asciiEqualsIgnoreCase("hidden", attrs.Pairs[i+1])
		}
	}
	return false
}

func (f *foreignContentContext) becomeUnknown() {
	f.openElements = f.openElements[:0]
	// Whether the browser has a form pointer does not become unknowable with
	// the stack.  Keep the bit so the balancer can apply the form start rule
	// after an unmodeled context such as template contents.  Its target can no
	// longer be located within this bounded stack.
	f.trackedFormElement = nil
	f.simpleTable = nil
	f.untrackedTables = f.untrackedTables[:0]
	f.unknown = true
}

func (f *foreignContentContext) popToHtmlOrIntegrationPoint() {
	for len(f.openElements) != 0 {
		current := f.currentElement()
		if current.namespace == htmlNamespace ||
			current.mathTextIntegrationPoint ||
			current.htmlIntegrationPoint {
			return
		}
		f.openElements = f.openElements[:len(f.openElements)-1]
	}
}

func (f *foreignContentContext) push(element *openElement) {
	if len(f.openElements) == maxDepth {
		f.becomeUnknown()
	} else {
		element.serial = f.nextElementSerial
		f.nextElementSerial++
		if f.nextElementSerial == 0 {
			f.nextElementSerial = 1
		}
		f.lastStartSerial = element.serial
		f.openElements = append(f.openElements, element)
	}
}

func (f *foreignContentContext) currentElement() *openElement {
	if len(f.openElements) == 0 {
		return nil
	}
	return f.openElements[len(f.openElements)-1]
}

func (f *foreignContentContext) currentUntrackedTable() *untrackedTable {
	if len(f.untrackedTables) == 0 {
		return nil
	}
	return &f.untrackedTables[len(f.untrackedTables)-1]
}

// syncInsertionMode derives the HTML insertion mode from the innermost
// untracked table.
func (f *foreignContentContext) syncInsertionMode() {
	table := f.currentUntrackedTable()
	switch {
	case table == nil:
		f.htmlInsertionMode = inBody
	case table.cellName != "":
		// The cell and caption modes hand everything else to the in-body
		// rules, but hand table structure to the table rules.
		f.htmlInsertionMode = inCell
	default:
		f.htmlInsertionMode = inTable
	}
}

func (f *foreignContentContext) trackUntrackedHtmlStartTag(elementName string) {
	table := f.currentUntrackedTable()
	switch elementName {
	case "table":
		if table != nil && table.cellName == "" {
			// The table modes pop the open table before reprocessing the
			// token; a cell or caption nests the new table instead.
			f.untrackedTables = f.untrackedTables[:len(f.untrackedTables)-1]
		}
		if len(f.untrackedTables) == maxUntrackedTables {
			f.becomeUnknown()
			return
		}
		f.untrackedTables = append(f.untrackedTables, untrackedTable{})
	default:
		if table == nil {
			return
		}
		switch elementName {
		case "td", "th":
			table.cellName = elementName
			if table.sectionName == "" {
				table.sectionName = "tbody"
			}
		case "caption":
			table.cellName = elementName
			table.sectionName = ""
		case "tr":
			table.cellName = ""
			if table.sectionName == "" {
				table.sectionName = "tbody"
			}
		case "tbody", "thead", "tfoot":
			table.cellName = ""
			table.sectionName = elementName
		case "col", "colgroup":
			table.cellName = ""
			table.sectionName = ""
		}
	}
	f.syncInsertionMode()
}

func (f *foreignContentContext) trackUntrackedHtmlEndTag(elementName string) {
	table := f.currentUntrackedTable()
	if table == nil {
		return
	}
	switch elementName {
	case "table":
		f.untrackedTables = f.untrackedTables[:len(f.untrackedTables)-1]
	case "td", "th", "caption":
		// Ignored unless it names the open cell or caption.
		if elementName == table.cellName {
			table.cellName = ""
		}
	case "tr":
		// A caption ignores it; a cell closes along with the row.
		if table.cellName != "caption" {
			table.cellName = ""
		}
	case "tbody", "thead", "tfoot":
		// A caption ignores it, and so does a cell in another section.
		if table.cellName != "caption" && elementName == table.sectionName {
			table.cellName = ""
			table.sectionName = ""
		}
	}
	f.syncInsertionMode()
}

// openElement is one element relevant to the foreign-content tree-construction
// state.
type openElement struct {
	elementName string
	namespace   namespace
	// mathTextIntegrationPoint reports whether this MathML element is a text
	// integration point.
	mathTextIntegrationPoint bool
	// htmlIntegrationPoint reports whether this element is an HTML integration
	// point.
	htmlIntegrationPoint bool
	// special reports whether the element is in the special category, which
	// bounds every scope.
	special bool
	// serial is an opaque identity assigned when this node enters the tracked
	// stack.
	serial int
}

// untrackedTable is a table open below the tracked region, and the part of it
// being filled.
type untrackedTable struct {
	// cellName is td, th or caption while one is open.
	cellName string
	// sectionName is tbody, thead or tfoot while one is open.
	sectionName string
}

func newOpenElement(elementName string, ns namespace, attrs *AttrList) *openElement {
	el := &openElement{
		elementName: elementName,
		namespace:   ns,
		mathTextIntegrationPoint: ns == mathmlNamespace &&
			setContains(mathmlTextIntegrationPointNames, elementName),
		htmlIntegrationPoint: isHtmlIntegrationPoint(elementName, ns, attrs),
	}
	el.special = el.mathTextIntegrationPoint || el.htmlIntegrationPoint ||
		(ns == mathmlNamespace && elementName == "annotation-xml")
	return el
}

func isForeignContentRoot(canonElementName string) bool {
	return canonElementName == "svg" || canonElementName == "math"
}

func isHtmlIntegrationPoint(elementName string, ns namespace, attrs *AttrList) bool {
	if ns == svgNamespace {
		return elementName == "desc" || elementName == "title" ||
			asciiEqualsIgnoreCase("foreignObject", elementName)
	}
	if ns != mathmlNamespace || elementName != "annotation-xml" {
		return false
	}
	for i := 0; i+1 < len(attrs.Pairs); i += 2 {
		if attrs.Pairs[i] == "encoding" {
			return asciiEqualsIgnoreCase("text/html", attrs.Pairs[i+1]) ||
				asciiEqualsIgnoreCase("application/xhtml+xml", attrs.Pairs[i+1])
		}
	}
	return false
}

func asciiEqualsIgnoreCase(a, b string) bool {
	length := len(a)
	return len(b) == length && regionMatchesIgnoreCase(a, 0, b, 0, length)
}

func breaksOutOfForeignContent(canonElementName string, attrs *AttrList) bool {
	if setContains(foreignContentBreakoutElementNames, canonElementName) {
		return true
	}
	if canonElementName == "font" {
		for i := 0; i+1 < len(attrs.Pairs); i += 2 {
			name := attrs.Pairs[i]
			if name == "color" || name == "face" || name == "size" {
				return true
			}
		}
	}
	return false
}

// isHeadingName reports whether the name is h1 through h6, any of which an h1
// through h6 end tag closes.
func isHeadingName(canonElementName string) bool {
	if len(canonElementName) != 2 || canonElementName[0] != 'h' {
		return false
	}
	digit := canonElementName[1]
	return digit >= '1' && digit <= '6'
}

// tableScopedElementNames are end tags whose effect is decided by table scope
// or the insertion mode.
var tableScopedElementNames = stringSet(
	"table", "caption", "tbody", "thead", "tfoot", "tr", "td", "th")

// ignoredHtmlEndTagNames are HTML end tags that never pop the stack.
var ignoredHtmlEndTagNames = stringSet(
	"svg", "math", "body", "html", "br", "col", "colgroup", "frame", "head")

// specificEndTagRuleNames are end tags with their own "in body" rules, which
// search a scope rather than stopping at the first element in the special
// category.
var specificEndTagRuleNames = stringSet(
	"address", "article", "aside", "blockquote", "button", "center",
	"details", "dialog", "dir", "div", "dl", "fieldset", "figcaption",
	"figure", "footer", "header", "hgroup", "listing", "main", "menu",
	"nav", "ol", "pre", "search", "section", "select", "summary",
	"ul", "form", "p", "li", "dd", "dt", "h1", "h2", "h3", "h4",
	"h5", "h6",
	"a", "b", "big", "code", "em", "font", "i", "nobr", "s", "small",
	"strike", "strong", "tt", "u", "applet", "marquee", "object")

var formattingElementNames = stringSet(
	"a", "b", "big", "code", "em", "font", "i", "nobr", "s", "small",
	"strike", "strong", "tt", "u")

// activeFormattingMarkerElementNames are the elements whose end tags clear the
// active formatting list to a marker.
var activeFormattingMarkerElementNames = stringSet("applet", "marquee", "object")

// defaultScopeBoundaryNames are the HTML elements that bound the default scope.
var defaultScopeBoundaryNames = stringSet(
	"applet", "caption", "html", "table", "td", "th", "marquee",
	"object", "select", "template")

// specialHtmlElementNames are the HTML elements in the special category.
var specialHtmlElementNames = stringSet(
	"address", "applet", "area", "article", "aside", "base",
	"basefont", "bgsound", "blockquote", "body", "br", "button",
	"caption", "center", "col", "colgroup", "dd", "details",
	"dialog", "dir", "div", "dl", "dt", "embed", "fieldset",
	"figcaption", "figure", "footer", "form", "frame", "frameset",
	"h1", "h2", "h3", "h4",
	"h5", "h6", "head", "header", "hgroup", "hr", "html", "iframe",
	"img", "input", "keygen", "li", "link", "listing", "main",
	"marquee", "menu", "meta", "nav", "noembed", "noframes",
	"noscript", "object", "ol", "p", "param", "plaintext", "pre",
	"script", "search", "section", "select", "source", "style",
	"summary", "table", "tbody", "td", "template", "textarea",
	"tfoot", "th", "thead", "title", "tr", "track", "ul", "wbr",
	"xmp")

// ambiguouslySpecialHtmlElementNames are the elements the specification puts
// in the special category but current Chrome does not, so a walk that reaches
// one has an uncertain outcome.  dialog and search are both special in the
// WHATWG parsing algorithm but absent from Chrome's special-node set.
var ambiguouslySpecialHtmlElementNames = stringSet("dialog", "search")

// unmodeledContextChangingStartTagNames are the start tags whose HTML stack
// effect this bounded tracker cannot derive.
var unmodeledContextChangingStartTagNames = stringSet("template", "frameset")

// unmodeledHtmlStartTagNames are the ruby starts that generate implied end
// tags using state outside this tracker.
var unmodeledHtmlStartTagNames = stringSet("rb", "rtc", "rp", "rt")

// pClosingStartTagNames are the start tags that close a p element in button
// scope before insertion.
var pClosingStartTagNames = stringSet(
	"address", "article", "aside", "blockquote", "center", "details",
	"dialog", "dir", "div", "dl", "fieldset", "figcaption", "figure",
	"footer", "header", "hgroup", "main", "menu", "nav", "ol", "p",
	"search", "section", "summary", "ul")

var impliedEndTagNames = stringSet(
	"dd", "dt", "li", "optgroup", "option", "p", "rb", "rp", "rt",
	"rtc")

var tableStructureStartTagNames = stringSet(
	"caption", "col", "colgroup", "tbody", "thead", "tfoot", "tr",
	"td", "th")

// htmlTreeBuilderVoidElementNames are the start tags the current HTML tree
// builder inserts and immediately pops.
var htmlTreeBuilderVoidElementNames = stringSet(
	"area", "base", "basefont", "bgsound", "br", "embed", "hr",
	"img", "input", "keygen", "link", "meta", "param", "source",
	"track", "wbr")

// ignoredHtmlStartTagNames are the start tags that "in body" ignores or merges
// rather than inserting.
var ignoredHtmlStartTagNames = stringSet(
	"html", "body", "head", "frame", "caption", "col", "colgroup",
	"tbody", "thead", "tfoot", "tr", "td", "th")

var mathmlTextIntegrationPointNames = stringSet("mi", "mo", "mn", "ms", "mtext")

// foreignContentBreakoutElementNames are the start tags that end foreign
// content: inside <svg> or <math>, a browser pops back out to HTML content and
// processes one of these as HTML.  A <font> tag with a color, face or size
// attribute does the same.
//
// See https://html.spec.whatwg.org/multipage/parsing.html#parsing-main-inforeign
var foreignContentBreakoutElementNames = stringSet(
	"b", "big", "blockquote", "body", "br", "center", "code", "dd",
	"div", "dl", "dt", "em", "embed", "h1", "h2", "h3", "h4", "h5",
	"h6", "head", "hr", "i", "img", "li", "listing", "menu", "meta",
	"nobr", "ol", "p", "pre", "ruby", "s", "small", "span", "strong",
	"strike", "sub", "sup", "table", "tt", "u", "ul", "var")
