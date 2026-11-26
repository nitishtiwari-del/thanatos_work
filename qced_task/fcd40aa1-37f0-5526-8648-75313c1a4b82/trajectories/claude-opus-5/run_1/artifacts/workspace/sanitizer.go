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

// Policy receives the events of a document being sanitized and decides which
// of them reach the output.
type Policy interface {
	StreamEventReceiver
}

// SanitizeHTML lexes html and sends the events it holds to the policy, which
// decides what reaches the policy's output.
func SanitizeHTML(html string, policy Policy) {
	SanitizeHTMLWithPreprocessor(html, policy, IdentityProcessor)
}

// SanitizeHTMLWithPreprocessor lexes html and sends the events it holds,
// through the preprocessor, to the policy.
func SanitizeHTMLWithPreprocessor(html string, policy Policy, preprocessor StreamEventProcessor) {
	balancer := newTagBalancer(policy)
	balancer.setNestingLimit(256)
	receiver := preprocessor.Wrap(balancer)
	receiver.OpenDocument()
	lexer := newHTMLLexer(html)
	var attrs []string
	foreignContent := newForeignContentContext()
	for lexer.hasNext() {
		t := lexer.next()
		switch t.typ {
		case tokenText:
			receiver.Text(DecodeHTML(html[t.start:t.end], false))
		case tokenUnescaped:
			receiver.Text(stripBannedCodeunits(html[t.start:t.end]))
		case tokenTagBegin:
			if html[t.start+1] == '/' { // A close tag.
				elementName := canonicalElementName(html[t.start+2 : t.end])
				ended := false
				for lexer.hasNext() {
					if lexer.next().typ == tokenTagEnd {
						ended = true
						break
					}
				}
				if !ended {
					break
				}
				receiver.CloseTag(elementName)
				foreignContent.processEndTag(elementName)
			} else {
				attrs = attrs[:0]
				attrsReadyForName := true
				selfClosing := false
				ended := false
			tagBody:
				for lexer.hasNext() {
					tagBodyToken := lexer.next()
					switch tagBodyToken.typ {
					case tokenAttrName:
						if !attrsReadyForName {
							attrs = append(attrs, attrs[len(attrs)-1])
						} else {
							attrsReadyForName = false
						}
						attrs = append(attrs, canonicalAttributeName(
							html[tagBodyToken.start:tagBodyToken.end]))
					case tokenAttrValue:
						attributeContentRaw := stripQuotes(
							html[tagBodyToken.start:tagBodyToken.end])
						attrs = append(attrs, DecodeHTML(attributeContentRaw, true))
						attrsReadyForName = true
					case tokenTagEnd:
						selfClosing = html[tagBodyToken.start] == '/'
						ended = true
						break tagBody
					}
				}
				if !ended {
					break
				}
				if !attrsReadyForName {
					attrs = append(attrs, attrs[len(attrs)-1])
				}
				elementName := canonicalElementName(html[t.start+1 : t.end])
				closesItself := foreignContent.processStartTag(elementName, attrs, selfClosing)
				if closesItself && isTagFollowedByLiteralContent(elementName) {
					lexer.cancelPendingLiteralContent()
				}
				receiver.OpenTag(elementName, attrs)
				if closesItself {
					receiver.CloseTag(elementName)
				}
			}
		}
	}
	receiver.CloseDocument()
}

// stripQuotes removes the quotes around an attribute value as the lexer left
// them.
func stripQuotes(encodedAttributeValue string) string {
	n := len(encodedAttributeValue)
	if n > 0 {
		last := encodedAttributeValue[n-1]
		if last == '"' || last == '\'' {
			start := 0
			if n != 1 && last == encodedAttributeValue[0] {
				start = 1
			}
			return encodedAttributeValue[start : n-1]
		}
	}
	return encodedAttributeValue
}

// htmlInsertionMode is the part of the HTML tree construction state that the
// foreign content context tracks.
type htmlInsertionMode int

const (
	inBody htmlInsertionMode = iota
	inTable
	inCell
)

// namespace is the namespace of a tracked element.
type namespace int

const (
	nsHTML namespace = iota
	nsSVG
	nsMathML
)

// openElement is one element relevant to the foreign-content
// tree-construction state.
type openElement struct {
	elementName              string
	ns                       namespace
	mathTextIntegrationPoint bool
	htmlIntegrationPoint     bool
	// special says whether the element is in the special category, which
	// bounds every scope.
	special bool
	// serial is the opaque identity assigned when this node enters the
	// tracked stack.
	serial int
}

func newOpenElement(elementName string, ns namespace, attrs []string) *openElement {
	mathText := ns == nsMathML && mathmlTextIntegrationPointNames[elementName]
	htmlPoint := isHTMLIntegrationPoint(elementName, ns, attrs)
	return &openElement{
		elementName:              elementName,
		ns:                       ns,
		mathTextIntegrationPoint: mathText,
		htmlIntegrationPoint:     htmlPoint,
		special: mathText || htmlPoint ||
			(ns == nsMathML && elementName == "annotation-xml"),
	}
}

// untrackedTable is a table open below the tracked region, and the part of it
// being filled.
type untrackedTable struct {
	// cellName is td, th or caption while one is open.
	cellName string
	// sectionName is tbody, thead or tfoot while one is open.
	sectionName string
}

// maxForeignContentDepth matches the sanitizer's output nesting limit without
// growing unchecked.
const maxForeignContentDepth = 256

// maxUntrackedTables bounds the memory spent on untracked tables that never
// close.
const maxUntrackedTables = 32

// foreignContentContext tracks the tree-construction context needed for
// self-closing flags.
type foreignContentContext struct {
	// openElements holds the elements from the first open foreign root
	// through the current node.
	openElements []*openElement
	// formElementPointerSet records a form pointer whose target may be
	// outside the tracked region; the form pointer is not bounded by an
	// integration point.
	formElementPointerSet bool
	// trackedFormElement is the form pointer's target, when that element is
	// in the tracked region.
	trackedFormElement *openElement
	// simpleTable is a table inserted in known in-body mode, before any child
	// tag.
	simpleTable *openElement
	// simpleTableReturnMode is the mode to restore when simpleTable closes.
	simpleTableReturnMode htmlInsertionMode
	// htmlInsertionMode is the HTML mode that remains in force while foreign
	// rules run.
	htmlInsertionMode htmlInsertionMode
	// untrackedTables holds the tables open below the tracked region.
	untrackedTables []*untrackedTable
	// unknown says whether the context is no longer known, after which the
	// tracker stops answering questions about it.
	unknown bool
	// lastTagUsedForeignContentRulesFlag says whether the most recently
	// processed tag used foreign-content rules.
	lastTagUsedForeignContentRulesFlag bool
	// lastForeignStartTagPushedElement says whether the most recent foreign
	// start pushed a tracked element.
	lastForeignStartTagPushedElement bool
	// lastStartTagPushedSerialValue is the opaque identity of the node pushed
	// by the most recent start, or zero.
	lastStartTagPushedSerialValue int
	// nextElementSerial is the next opaque identity assigned to a tracked
	// tree-construction node.
	nextElementSerial int
	// foreignElementsPoppedByLastEndTagNames holds the foreign element names
	// popped by the most recent end tag, inner first.
	foreignElementsPoppedByLastEndTagNames []string
	// foreignElementSerialsPoppedByLastEndTag holds the identities parallel
	// to the popped names.
	foreignElementSerialsPoppedByLastEndTag []int
}

func newForeignContentContext() *foreignContentContext {
	return &foreignContentContext{
		simpleTableReturnMode: inBody,
		htmlInsertionMode:     inBody,
		nextElementSerial:     1,
	}
}

// formElementPointerIsSet reports whether the known HTML context has a
// non-nil form element pointer.
func (c *foreignContentContext) formElementPointerIsSet() bool {
	return c.formElementPointerSet
}

// isUnknown reports whether the tracked context has been lost.
func (c *foreignContentContext) isUnknown() bool {
	return c.unknown
}

// markFormElementPointerSet records a form pointer whose target may be
// outside the tracked region.
func (c *foreignContentContext) markFormElementPointerSet() {
	c.formElementPointerSet = true
}

// clearFormElementPointer clears the form pointer and any target that is
// still tracked.
func (c *foreignContentContext) clearFormElementPointer() {
	c.formElementPointerSet = false
	c.trackedFormElement = nil
}

// lastTagUsedForeignContentRules reports whether the most recently processed
// tag used foreign-content rules.
func (c *foreignContentContext) lastTagUsedForeignContentRules() bool {
	return c.lastTagUsedForeignContentRulesFlag
}

// lastStartTagOpenedIntegrationPoint reports whether the most recent foreign
// start established an integration point.
func (c *foreignContentContext) lastStartTagOpenedIntegrationPoint() bool {
	if !c.lastTagUsedForeignContentRulesFlag || !c.lastForeignStartTagPushedElement {
		return false
	}
	current := c.currentElement()
	return current != nil && (current.mathTextIntegrationPoint || current.htmlIntegrationPoint)
}

// lastStartTagPushedSerial is the opaque identity of the node pushed by the
// most recent start tag, or zero.
func (c *foreignContentContext) lastStartTagPushedSerial() int {
	return c.lastStartTagPushedSerialValue
}

// popNodeWithSerial pops the node with the given identity and everything
// below it.
func (c *foreignContentContext) popNodeWithSerial(serial int) {
	if c.unknown || serial == 0 {
		return
	}
	for i := len(c.openElements) - 1; i >= 0; i-- {
		if c.openElements[i].serial != serial {
			continue
		}
		for _, popped := range c.openElements[i:] {
			if popped == c.trackedFormElement {
				c.trackedFormElement = nil
			}
			if popped == c.simpleTable {
				c.simpleTable = nil
				c.htmlInsertionMode = c.simpleTableReturnMode
			}
		}
		c.openElements = c.openElements[:i]
		return
	}
}

// isNodeOpen reports whether the node with the given identity is still open.
func (c *foreignContentContext) isNodeOpen(serial int) bool {
	if c.unknown || serial == 0 {
		return false
	}
	for i := len(c.openElements) - 1; i >= 0; i-- {
		if c.openElements[i].serial == serial {
			return true
		}
	}
	return false
}

// foreignElementsPoppedByLastEndTag holds the foreign element names popped by
// the most recent end tag, inner first.
func (c *foreignContentContext) foreignElementsPoppedByLastEndTag() []string {
	return c.foreignElementsPoppedByLastEndTagNames
}

// foreignElementSerialPoppedByLastEndTag is the opaque identity of the
// foreign element popped at index.
func (c *foreignContentContext) foreignElementSerialPoppedByLastEndTag(index int) int {
	return c.foreignElementSerialsPoppedByLastEndTag[index]
}

// isInForeignContent reports whether a known current node is in SVG or
// MathML.
func (c *foreignContentContext) isInForeignContent() bool {
	current := c.currentElement()
	return !c.unknown && current != nil && current.ns != nsHTML
}

// startTagUsesForeignContentRules reports whether this start tag would use
// foreign-content tree-building rules.
func (c *foreignContentContext) startTagUsesForeignContentRules(elementName string, attrs []string) bool {
	if c.unknown {
		return false
	}
	current := c.currentElement()
	return !usesHTMLRulesForStartTag(current, elementName) &&
		!breaksOutOfForeignContent(elementName, attrs)
}

// foreignElementsPoppedByStartTag is the number of foreign elements an HTML
// breakout start would pop.
func (c *foreignContentContext) foreignElementsPoppedByStartTag(elementName string, attrs []string) int {
	if c.unknown {
		return 0
	}
	current := c.currentElement()
	if usesHTMLRulesForStartTag(current, elementName) ||
		!breaksOutOfForeignContent(elementName, attrs) {
		return 0
	}
	count := 0
	for i := len(c.openElements) - 1; i >= 0; i-- {
		open := c.openElements[i]
		if open.ns == nsHTML || open.mathTextIntegrationPoint || open.htmlIntegrationPoint {
			break
		}
		count++
	}
	return count
}

// outermostForeignElementName is the outermost SVG or MathML element in the
// tracked foreign region.
func (c *foreignContentContext) outermostForeignElementName() string {
	if c.unknown {
		return ""
	}
	for _, open := range c.openElements {
		if open.ns != nsHTML {
			return open.elementName
		}
	}
	return ""
}

// hasForeignElementNamed reports whether the foreign end-tag walk would find
// this local name.
func (c *foreignContentContext) hasForeignElementNamed(elementName string) bool {
	if !c.isInForeignContent() {
		return false
	}
	for i := len(c.openElements) - 1; i >= 0; i-- {
		open := c.openElements[i]
		if open.ns == nsHTML {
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
func (c *foreignContentContext) ignoreEndTagUnderHtmlRules() {
	c.lastTagUsedForeignContentRulesFlag = false
	c.foreignElementsPoppedByLastEndTagNames = c.foreignElementsPoppedByLastEndTagNames[:0]
	c.foreignElementSerialsPoppedByLastEndTag = c.foreignElementSerialsPoppedByLastEndTag[:0]
}

// processStartTag updates the context using the foreign-content or HTML
// start-tag rules and reports whether the tag closes itself.
func (c *foreignContentContext) processStartTag(elementName string, attrs []string, selfClosing bool) bool {
	c.lastTagUsedForeignContentRulesFlag = false
	c.lastForeignStartTagPushedElement = false
	c.lastStartTagPushedSerialValue = 0
	c.foreignElementsPoppedByLastEndTagNames = c.foreignElementsPoppedByLastEndTagNames[:0]
	c.foreignElementSerialsPoppedByLastEndTag = c.foreignElementSerialsPoppedByLastEndTag[:0]
	if c.unknown {
		return selfClosing && isForeignContentRoot(elementName)
	}
	current := c.currentElement()
	usesHTMLRules := usesHTMLRulesForStartTag(current, elementName)
	if !usesHTMLRules && breaksOutOfForeignContent(elementName, attrs) {
		c.popToHTMLOrIntegrationPoint()
		usesHTMLRules = true
	}
	if usesHTMLRules {
		return c.processHTMLStartTag(elementName, attrs, selfClosing)
	}
	c.lastTagUsedForeignContentRulesFlag = true
	if !selfClosing {
		opened := newOpenElement(elementName, current.ns, attrs)
		c.push(opened)
		c.lastForeignStartTagPushedElement = !c.unknown && c.currentElement() == opened
	}
	return selfClosing
}

// processEndTag updates the context using the foreign-content or HTML end-tag
// rules.
func (c *foreignContentContext) processEndTag(elementName string) {
	c.lastTagUsedForeignContentRulesFlag = false
	c.foreignElementsPoppedByLastEndTagNames = c.foreignElementsPoppedByLastEndTagNames[:0]
	c.foreignElementSerialsPoppedByLastEndTag = c.foreignElementSerialsPoppedByLastEndTag[:0]
	if c.unknown {
		return
	}
	if len(c.openElements) == 0 {
		if elementName == "form" {
			c.formElementPointerSet = false
			c.trackedFormElement = nil
		}
		c.trackUntrackedHTMLEndTag(elementName)
		return
	}
	if c.currentElement().ns == nsHTML {
		c.processEndTagUnderHTMLRules(elementName)
		return
	}
	if elementName == "br" || elementName == "p" {
		c.popToHTMLOrIntegrationPoint()
		c.processEndTagUnderHTMLRules(elementName)
		return
	}
	for i := len(c.openElements) - 1; i >= 0; i-- {
		open := c.openElements[i]
		if open.ns == nsHTML {
			break
		}
		if asciiEqualsIgnoreCase(open.elementName, elementName) {
			c.lastTagUsedForeignContentRulesFlag = true
			for j := len(c.openElements) - 1; j >= i; j-- {
				popped := c.openElements[j]
				c.foreignElementsPoppedByLastEndTagNames = append(
					c.foreignElementsPoppedByLastEndTagNames, popped.elementName)
				c.foreignElementSerialsPoppedByLastEndTag = append(
					c.foreignElementSerialsPoppedByLastEndTag, popped.serial)
			}
			c.openElements = c.openElements[:i]
			return
		}
	}
	c.processEndTagUnderHTMLRules(elementName)
}

// processEndTagUnderHTMLRules updates the context for an end tag that the
// HTML rules apply to.
func (c *foreignContentContext) processEndTagUnderHTMLRules(elementName string) {
	if c.simpleTable != nil {
		if elementName == "table" && c.currentElement() == c.simpleTable {
			c.openElements = c.openElements[:len(c.openElements)-1]
			c.simpleTable = nil
			c.htmlInsertionMode = c.simpleTableReturnMode
		} else {
			c.becomeUnknown()
		}
		return
	}
	if tableScopedElementNames[elementName] || elementName == "template" {
		c.becomeUnknown()
		return
	}
	if ignoredHTMLEndTagNames[elementName] {
		return
	}
	if elementName == "form" {
		form := c.trackedFormElement
		c.formElementPointerSet = false
		c.trackedFormElement = nil
		if form != nil {
			formIndex := c.indexOfOpenElement(form)
			if formIndex >= 0 && c.isInDefaultScope(formIndex) {
				c.generateImpliedEndTags("")
				c.openElements = append(c.openElements[:formIndex], c.openElements[formIndex+1:]...)
			}
		}
		return
	}
	anyOther := !specificEndTagRuleNames[elementName]
	formatting := formattingElementNames[elementName]
	heading := isHeadingName(elementName)
	for i := len(c.openElements) - 1; i >= 0; i-- {
		open := c.openElements[i]
		if open.ns != nsHTML {
			if open.special {
				return
			}
			continue
		}
		openName := open.elementName
		if asciiEqualsIgnoreCase(openName, elementName) || (heading && isHeadingName(openName)) {
			var oneFormattingEntryRemoved *openElement
			if formatting {
				oneFormattingEntryRemoved = open
			}
			c.popTrackedElementsFrom(i,
				activeFormattingMarkerElementNames[elementName],
				oneFormattingEntryRemoved)
			return
		}
		if anyOther {
			if ambiguouslySpecialHTMLElementNames[openName] {
				c.becomeUnknown()
				return
			}
			if specialHTMLElementNames[openName] {
				return
			}
			continue
		}
		if defaultScopeBoundaryNames[openName] ||
			(elementName == "li" && (openName == "ol" || openName == "ul")) ||
			(elementName == "p" && openName == "button") {
			return
		}
		if formatting && specialHTMLElementNames[openName] {
			c.becomeUnknown()
			return
		}
	}
	if len(c.openElements) == 0 {
		return
	}
	c.becomeUnknown()
}

// processHTMLStartTag updates the context for a start tag that the HTML rules
// apply to and reports whether the tag closes itself.
func (c *foreignContentContext) processHTMLStartTag(elementName string, attrs []string, selfClosing bool) bool {
	if c.simpleTable != nil {
		c.becomeUnknown()
		return selfClosing && isForeignContentRoot(elementName)
	}
	var ns namespace
	switch elementName {
	case "svg":
		ns = nsSVG
	case "math":
		ns = nsMathML
	default:
		if len(c.openElements) == 0 {
			c.trackUntrackedHTMLStartTag(elementName)
			if c.unknown {
				return false
			}
		}
		if unmodeledContextChangingStartTagNames[elementName] {
			c.becomeUnknown()
			return false
		}
		if elementName == "form" {
			if c.htmlInsertionMode == inTable {
				if !c.formElementPointerSet {
					c.formElementPointerSet = true
					c.trackedFormElement = nil
				}
				return false
			}
			c.processFormStartTag(attrs)
			return false
		}
		if len(c.openElements) == 0 {
			return false
		}
		if tableStructureStartTagNames[elementName] {
			if c.htmlInsertionMode != inBody {
				c.becomeUnknown()
			}
			return false
		}
		switch {
		case pClosingStartTagNames[elementName] || elementName == "pre" ||
			elementName == "listing" || elementName == "plaintext" || elementName == "xmp":
			if !c.closePIfInButtonScope() {
				return false
			}
		case isHeadingName(elementName):
			if !c.closePIfInButtonScope() {
				return false
			}
			current := c.currentElement()
			if current.ns == nsHTML && isHeadingName(current.elementName) {
				c.openElements = c.openElements[:len(c.openElements)-1]
			}
		case elementName == "li":
			if !c.closeListOrDescriptionItemForStart(true) || !c.closePIfInButtonScope() {
				return false
			}
		case elementName == "dd" || elementName == "dt":
			if !c.closeListOrDescriptionItemForStart(false) || !c.closePIfInButtonScope() {
				return false
			}
		case elementName == "button":
			buttonIndex := c.findHTMLElementInDefaultScope("button", true)
			if buttonIndex >= 0 {
				if !c.popTrackedElementsFrom(buttonIndex, false, nil) {
					return false
				}
			}
		case elementName == "a":
			if c.findOpenHTMLElement("a") >= 0 {
				c.becomeUnknown()
				return false
			}
		case elementName == "nobr":
			if c.findHTMLElementInDefaultScope("nobr", false) >= 0 {
				c.becomeUnknown()
				return false
			}
		case elementName == "select":
			selectIndex := c.findHTMLElementInDefaultScope("select", false)
			if selectIndex >= 0 {
				c.popTrackedElementsFrom(selectIndex, false, nil)
				return false
			}
		case elementName == "option":
			if c.findHTMLElementInDefaultScope("select", false) >= 0 {
				c.generateImpliedEndTags("optgroup")
			} else if c.isCurrentHTMLElement("option") {
				c.openElements = c.openElements[:len(c.openElements)-1]
			}
		case elementName == "optgroup":
			if c.findHTMLElementInDefaultScope("select", false) >= 0 {
				c.generateImpliedEndTags("")
			} else if c.isCurrentHTMLElement("option") {
				c.openElements = c.openElements[:len(c.openElements)-1]
			}
		case elementName == "input":
			if c.htmlInsertionMode == inTable && hasHiddenInputType(attrs) {
				return false
			}
			selectIndex := c.findHTMLElementInDefaultScope("select", false)
			if selectIndex >= 0 {
				if !c.popTrackedElementsFrom(selectIndex, false, nil) {
					return false
				}
			}
		case elementName == "hr":
			if !c.closePIfInButtonScope() {
				return false
			}
			if c.findHTMLElementInDefaultScope("select", false) >= 0 {
				c.generateImpliedEndTags("")
			}
		case unmodeledHTMLStartTagNames[elementName]:
			c.becomeUnknown()
			return false
		case elementName == "image":
			return false
		case elementName == "table":
			if c.htmlInsertionMode == inTable {
				c.becomeUnknown()
				return false
			}
			if c.findHTMLElementInDefaultScope("p", true) >= 0 {
				c.becomeUnknown()
				return false
			}
			table := newOpenElement(elementName, nsHTML, attrs)
			c.push(table)
			if !c.unknown {
				c.simpleTable = table
				c.simpleTableReturnMode = c.htmlInsertionMode
				c.htmlInsertionMode = inTable
			}
			return false
		}
		if !htmlTreeBuilderVoidElementNames[elementName] &&
			!ignoredHTMLStartTagNames[elementName] {
			c.push(newOpenElement(elementName, nsHTML, attrs))
		}
		return false
	}
	if !selfClosing {
		c.push(newOpenElement(elementName, ns, attrs))
	}
	return selfClosing
}

func (c *foreignContentContext) currentUntrackedTable() *untrackedTable {
	if n := len(c.untrackedTables); n != 0 {
		return c.untrackedTables[n-1]
	}
	return nil
}

// syncInsertionMode derives the HTML insertion mode from the innermost
// untracked table.
func (c *foreignContentContext) syncInsertionMode() {
	table := c.currentUntrackedTable()
	switch {
	case table == nil:
		c.htmlInsertionMode = inBody
	case table.cellName != "":
		c.htmlInsertionMode = inCell
	default:
		c.htmlInsertionMode = inTable
	}
}

func (c *foreignContentContext) trackUntrackedHTMLStartTag(elementName string) {
	table := c.currentUntrackedTable()
	switch {
	case elementName == "table":
		if table != nil && table.cellName == "" {
			c.untrackedTables = c.untrackedTables[:len(c.untrackedTables)-1]
		}
		if len(c.untrackedTables) == maxUntrackedTables {
			c.becomeUnknown()
			return
		}
		c.untrackedTables = append(c.untrackedTables, &untrackedTable{})
	case table == nil:
		return
	case elementName == "td" || elementName == "th":
		table.cellName = elementName
		if table.sectionName == "" {
			table.sectionName = "tbody"
		}
	case elementName == "caption":
		table.cellName = elementName
		table.sectionName = ""
	case elementName == "tr":
		table.cellName = ""
		if table.sectionName == "" {
			table.sectionName = "tbody"
		}
	case elementName == "tbody" || elementName == "thead" || elementName == "tfoot":
		table.cellName = ""
		table.sectionName = elementName
	case elementName == "col" || elementName == "colgroup":
		table.cellName = ""
		table.sectionName = ""
	}
	c.syncInsertionMode()
}

func (c *foreignContentContext) trackUntrackedHTMLEndTag(elementName string) {
	table := c.currentUntrackedTable()
	if table == nil {
		return
	}
	switch {
	case elementName == "table":
		c.untrackedTables = c.untrackedTables[:len(c.untrackedTables)-1]
	case elementName == "td" || elementName == "th" || elementName == "caption":
		if elementName == table.cellName {
			table.cellName = ""
		}
	case elementName == "tr":
		if table.cellName != "caption" {
			table.cellName = ""
		}
	case elementName == "tbody" || elementName == "thead" || elementName == "tfoot":
		if table.cellName != "caption" && elementName == table.sectionName {
			table.cellName = ""
			table.sectionName = ""
		}
	}
	c.syncInsertionMode()
}

func (c *foreignContentContext) processFormStartTag(attrs []string) {
	if c.formElementPointerSet {
		return
	}
	c.formElementPointerSet = true
	if len(c.openElements) == 0 {
		return
	}
	if !c.closePIfInButtonScope() {
		return
	}
	form := newOpenElement("form", nsHTML, attrs)
	c.push(form)
	if !c.unknown {
		c.trackedFormElement = form
	}
}

func (c *foreignContentContext) closePIfInButtonScope() bool {
	if pIndex := c.findHTMLElementInDefaultScope("p", true); pIndex >= 0 {
		return c.popTrackedElementsFrom(pIndex, false, nil)
	}
	return true
}

func (c *foreignContentContext) closeListOrDescriptionItemForStart(listItem bool) bool {
	for i := len(c.openElements) - 1; i >= 0; i-- {
		open := c.openElements[i]
		if open.ns == nsHTML {
			if listItem {
				if open.elementName == "li" {
					return c.popTrackedElementsFrom(i, false, nil)
				}
			} else if open.elementName == "dd" || open.elementName == "dt" {
				return c.popTrackedElementsFrom(i, false, nil)
			}
		}
		if open.ns == nsHTML && ambiguouslySpecialHTMLElementNames[open.elementName] {
			c.becomeUnknown()
			return false
		}
		if isSpecial(open) && !isHTMLElement(open, "address") &&
			!isHTMLElement(open, "div") && !isHTMLElement(open, "p") {
			return true
		}
	}
	return true
}

// popTrackedElementsFrom pops the elements from fromIndex on, unless doing so
// would lose track of an active formatting element, in which case the context
// becomes unknown.
func (c *foreignContentContext) popTrackedElementsFrom(
	fromIndex int, allFormattingEntriesAreCleared bool,
	oneFormattingEntryRemoved *openElement,
) bool {
	if !allFormattingEntriesAreCleared {
		for i := len(c.openElements) - 1; i >= fromIndex; i-- {
			open := c.openElements[i]
			if open.ns == nsHTML && formattingElementNames[open.elementName] &&
				open != oneFormattingEntryRemoved {
				c.becomeUnknown()
				return false
			}
		}
	}
	c.openElements = c.openElements[:fromIndex]
	return true
}

func (c *foreignContentContext) generateImpliedEndTags(except string) {
	for len(c.openElements) != 0 {
		current := c.currentElement()
		if current.ns != nsHTML || !impliedEndTagNames[current.elementName] ||
			current.elementName == except {
			return
		}
		c.openElements = c.openElements[:len(c.openElements)-1]
	}
}

func (c *foreignContentContext) findHTMLElementInDefaultScope(elementName string, buttonScope bool) int {
	for i := len(c.openElements) - 1; i >= 0; i-- {
		open := c.openElements[i]
		if isHTMLElement(open, elementName) {
			return i
		}
		if open.ns != nsHTML {
			if open.special {
				return -1
			}
		} else if defaultScopeBoundaryNames[open.elementName] ||
			(buttonScope && open.elementName == "button") {
			return -1
		}
	}
	return -1
}

func (c *foreignContentContext) isInDefaultScope(targetIndex int) bool {
	for i := len(c.openElements) - 1; i > targetIndex; i-- {
		open := c.openElements[i]
		if open.ns != nsHTML {
			if open.special {
				return false
			}
		} else if defaultScopeBoundaryNames[open.elementName] {
			return false
		}
	}
	return true
}

func (c *foreignContentContext) findOpenHTMLElement(elementName string) int {
	for i := len(c.openElements) - 1; i >= 0; i-- {
		if isHTMLElement(c.openElements[i], elementName) {
			return i
		}
	}
	return -1
}

func (c *foreignContentContext) indexOfOpenElement(element *openElement) int {
	for i, open := range c.openElements {
		if open == element {
			return i
		}
	}
	return -1
}

func (c *foreignContentContext) isCurrentHTMLElement(elementName string) bool {
	current := c.currentElement()
	return current != nil && isHTMLElement(current, elementName)
}

func isHTMLElement(open *openElement, elementName string) bool {
	return open.ns == nsHTML && open.elementName == elementName
}

func isSpecial(open *openElement) bool {
	if open.ns == nsHTML {
		return specialHTMLElementNames[open.elementName]
	}
	return open.special
}

func hasHiddenInputType(attrs []string) bool {
	for i := 0; i+1 < len(attrs); i += 2 {
		if attrs[i] == "type" {
			return asciiEqualsIgnoreCase("hidden", attrs[i+1])
		}
	}
	return false
}

func (c *foreignContentContext) becomeUnknown() {
	c.openElements = c.openElements[:0]
	c.trackedFormElement = nil
	c.simpleTable = nil
	c.untrackedTables = c.untrackedTables[:0]
	c.unknown = true
}

func (c *foreignContentContext) popToHTMLOrIntegrationPoint() {
	for len(c.openElements) != 0 {
		current := c.currentElement()
		if current.ns == nsHTML || current.mathTextIntegrationPoint || current.htmlIntegrationPoint {
			return
		}
		c.openElements = c.openElements[:len(c.openElements)-1]
	}
}

func (c *foreignContentContext) push(element *openElement) {
	if len(c.openElements) == maxForeignContentDepth {
		c.becomeUnknown()
	} else {
		element.serial = c.nextElementSerial
		c.nextElementSerial++
		if c.nextElementSerial == 0 {
			c.nextElementSerial = 1
		}
		c.lastStartTagPushedSerialValue = element.serial
		c.openElements = append(c.openElements, element)
	}
}

func (c *foreignContentContext) currentElement() *openElement {
	if n := len(c.openElements); n != 0 {
		return c.openElements[n-1]
	}
	return nil
}

func usesHTMLRulesForStartTag(current *openElement, elementName string) bool {
	if current == nil || current.ns == nsHTML {
		return true
	}
	if current.mathTextIntegrationPoint && elementName != "mglyph" && elementName != "malignmark" {
		return true
	}
	return current.htmlIntegrationPoint ||
		(current.ns == nsMathML && current.elementName == "annotation-xml" && elementName == "svg")
}

func isForeignContentRoot(canonElementName string) bool {
	return canonElementName == "svg" || canonElementName == "math"
}

func isHTMLIntegrationPoint(elementName string, ns namespace, attrs []string) bool {
	if ns == nsSVG {
		return elementName == "desc" || elementName == "title" ||
			asciiEqualsIgnoreCase("foreignObject", elementName)
	}
	if ns != nsMathML || elementName != "annotation-xml" {
		return false
	}
	for i := 0; i < len(attrs); i += 2 {
		name := attrs[i]
		value := ""
		if i+1 < len(attrs) {
			value = attrs[i+1]
		}
		if name == "encoding" {
			return asciiEqualsIgnoreCase("text/html", value) ||
				asciiEqualsIgnoreCase("application/xhtml+xml", value)
		}
	}
	return false
}

func asciiEqualsIgnoreCase(a, b string) bool {
	return len(a) == len(b) && regionMatchesIgnoreCase(a, 0, b, 0, len(a))
}

func breaksOutOfForeignContent(canonElementName string, attrs []string) bool {
	if foreignContentBreakoutElementNames[canonElementName] {
		return true
	}
	if canonElementName == "font" {
		for i := 0; i < len(attrs); i += 2 {
			name := attrs[i]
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

// tableScopedElementNames holds the end tags whose effect is decided by table
// scope or the insertion mode.
var tableScopedElementNames = newStringSet(
	"table", "caption", "tbody", "thead", "tfoot", "tr", "td", "th")

// ignoredHTMLEndTagNames holds the HTML end tags that never pop the stack.
var ignoredHTMLEndTagNames = newStringSet(
	"svg", "math", "body", "html", "br", "col", "colgroup", "frame", "head")

// specificEndTagRuleNames holds the elements whose end tag has a rule of its
// own, as opposed to the "any other end tag" rule.
var specificEndTagRuleNames = newStringSet(
	"address", "article", "aside", "blockquote", "button", "center",
	"details", "dialog", "dir", "div", "dl", "fieldset", "figcaption",
	"figure", "footer", "header", "hgroup", "listing", "main", "menu",
	"nav", "ol", "pre", "search", "section", "select", "summary",
	"ul", "form", "p", "li", "dd", "dt", "h1", "h2", "h3", "h4",
	"h5", "h6",
	"a", "b", "big", "code", "em", "font", "i", "nobr", "s", "small",
	"strike", "strong", "tt", "u", "applet", "marquee", "object")

var formattingElementNames = newStringSet(
	"a", "b", "big", "code", "em", "font", "i", "nobr", "s", "small",
	"strike", "strong", "tt", "u")

// activeFormattingMarkerElementNames holds the elements whose end tags clear
// the active formatting list to a marker.
var activeFormattingMarkerElementNames = newStringSet("applet", "marquee", "object")

// defaultScopeBoundaryNames holds the HTML elements that bound the default
// scope.
var defaultScopeBoundaryNames = newStringSet(
	"applet", "caption", "html", "table", "td", "th", "marquee",
	"object", "select", "template")

// specialHTMLElementNames holds the HTML elements in the special category.
var specialHTMLElementNames = newStringSet(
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

// ambiguouslySpecialHTMLElementNames holds the names that browsers disagree
// about: dialog and search are special in Chrome but not everywhere.
var ambiguouslySpecialHTMLElementNames = newStringSet("dialog", "search")

// unmodeledContextChangingStartTagNames holds the start tags whose HTML stack
// effect this bounded tracker cannot derive.
var unmodeledContextChangingStartTagNames = newStringSet("template", "frameset")

// unmodeledHTMLStartTagNames holds the ruby starts that generate implied end
// tags using state outside this tracker.
var unmodeledHTMLStartTagNames = newStringSet("rb", "rtc", "rp", "rt")

// pClosingStartTagNames holds the start tags that close a p element in button
// scope before insertion.
var pClosingStartTagNames = newStringSet(
	"address", "article", "aside", "blockquote", "center", "details",
	"dialog", "dir", "div", "dl", "fieldset", "figcaption", "figure",
	"footer", "header", "hgroup", "main", "menu", "nav", "ol", "p",
	"search", "section", "summary", "ul")

var impliedEndTagNames = newStringSet(
	"dd", "dt", "li", "optgroup", "option", "p", "rb", "rp", "rt", "rtc")

var tableStructureStartTagNames = newStringSet(
	"caption", "col", "colgroup", "tbody", "thead", "tfoot", "tr", "td", "th")

// htmlTreeBuilderVoidElementNames holds the start tags the current HTML tree
// builder inserts and immediately pops.
var htmlTreeBuilderVoidElementNames = newStringSet(
	"area", "base", "basefont", "bgsound", "br", "embed", "hr",
	"img", "input", "keygen", "link", "meta", "param", "source",
	"track", "wbr")

// ignoredHTMLStartTagNames holds the start tags that "in body" ignores or
// merges rather than inserting.
var ignoredHTMLStartTagNames = newStringSet(
	"html", "body", "head", "frame", "caption", "col", "colgroup",
	"tbody", "thead", "tfoot", "tr", "td", "th")

var mathmlTextIntegrationPointNames = newStringSet("mi", "mo", "mn", "ms", "mtext")

// foreignContentBreakoutElementNames holds the HTML start tags that pop
// foreign content before they are inserted.
var foreignContentBreakoutElementNames = newStringSet(
	"b", "big", "blockquote", "body", "br", "center", "code", "dd",
	"div", "dl", "dt", "em", "embed", "h1", "h2", "h3", "h4", "h5",
	"h6", "head", "hr", "i", "img", "li", "listing", "menu", "meta",
	"nobr", "ol", "p", "pre", "ruby", "s", "small", "span", "strong",
	"strike", "sub", "sup", "table", "tt", "u", "ul", "var")
