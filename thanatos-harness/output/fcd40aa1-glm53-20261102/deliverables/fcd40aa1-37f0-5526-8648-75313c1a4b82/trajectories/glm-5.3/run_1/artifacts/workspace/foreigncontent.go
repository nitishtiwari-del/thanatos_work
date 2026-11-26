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

// foreignContentContext tracks the tree-construction context needed for
// self-closing flags.
type foreignContentContext struct {
	// openElements holds the elements from the first open foreign root
	// through the current node.
	openElements []*openElement
	// formElementPointerSet is set when the known HTML context has a non-null
	// form element pointer.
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
	// untrackedTables holds the tables open below the tracked region,
	// innermost last.  Each is in table scope, since a template makes the
	// context unknown.
	untrackedTables []*untrackedTable
	// unknown is true once the browser's context can no longer be derived
	// from the tracked elements.
	unknown bool
	// lastTagForeignRules is set when the most recently processed tag used
	// foreign-content rules.
	lastTagForeignRules bool
	// lastForeignStartTagPushedElement is set when the most recent foreign
	// start pushed a tracked element.
	lastForeignStartTagPushedElement bool
	// lastStartTagSerial is the opaque identity of the node pushed by the
	// most recent start, or zero.
	lastStartTagSerial int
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

// maxTrackedDepth matches the sanitizer's output nesting limit without growing
// unchecked.
const maxTrackedDepth = 256

// maxUntrackedTables bounds the memory spent on untracked tables that never
// close.
const maxUntrackedTables = 32

// openElement is one element relevant to the foreign-content
// tree-construction state.
type openElement struct {
	elementName              string
	namespace                namespace
	mathTextIntegrationPoint bool
	htmlIntegrationPoint     bool
	// special is set when the element is in the special category, which bounds
	// every scope.
	special bool
	// serial is the opaque identity assigned when this node enters the tracked
	// stack.
	serial int
}

// untrackedTable is a table open below the tracked region, and the part of it
// being filled.
type untrackedTable struct {
	// cellName holds td, th or caption while one is open.
	cellName string
	// sectionName holds tbody, thead or tfoot while one is open.
	sectionName string
}

// htmlInsertionMode is the HTML insertion mode that remains in force while
// foreign rules run.
type htmlInsertionMode int

const (
	inBody htmlInsertionMode = iota
	inTable
	inCell
)

// namespace is the namespace of an element relevant to foreign content.
type namespace int

const (
	namespaceHTML namespace = iota
	namespaceSVG
	namespaceMathML
)

func newForeignContentContext() foreignContentContext {
	return foreignContentContext{
		htmlInsertionMode: inBody,
		nextElementSerial: 1,
	}
}

// formElementPointerIsSet reports whether the known HTML context has a
// non-null form element pointer.
func (c *foreignContentContext) formElementPointerIsSet() bool {
	return c.formElementPointerSet
}

// isUnknown reports whether the browser's context can no longer be derived
// from the tracked elements, after which tags are judged under the legacy HTML
// rules whatever namespace the browser is really in.
func (c *foreignContentContext) isUnknown() bool {
	return c.unknown
}

// markFormElementPointerSet records a form pointer whose target may be outside
// the tracked region.
func (c *foreignContentContext) markFormElementPointerSet() {
	c.formElementPointerSet = true
}

// clearFormElementPointer clears the form pointer and any target that is still
// tracked.
func (c *foreignContentContext) clearFormElementPointer() {
	c.formElementPointerSet = false
	c.trackedFormElement = nil
}

// lastTagUsedForeignContentRules reports whether the most recent start or end
// tag was processed in SVG or MathML rather than under the HTML tree-building
// rules.
func (c *foreignContentContext) lastTagUsedForeignContentRules() bool {
	return c.lastTagForeignRules
}

// lastStartTagOpenedIntegrationPoint reports whether the most recent foreign
// start established an integration point.
func (c *foreignContentContext) lastStartTagOpenedIntegrationPoint() bool {
	if !c.lastTagForeignRules || !c.lastForeignStartTagPushedElement {
		return false
	}
	current := c.currentElement()
	return current != nil &&
		(current.mathTextIntegrationPoint || current.htmlIntegrationPoint)
}

// lastStartTagPushedSerial returns the opaque identity of the
// tree-construction node pushed by the most recent start tag, in any namespace,
// or zero if that tag pushed nothing that is still tracked.
func (c *foreignContentContext) lastStartTagPushedSerial() int {
	return c.lastStartTagSerial
}

// popNodeWithSerial pops the node with this identity and every node above it.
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

// isNodeOpen reports whether the node with this identity is still on the
// tracked stack.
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

// foreignElementSerialPoppedByLastEndTag returns the opaque identity of the
// foreign element popped at index.
func (c *foreignContentContext) foreignElementSerialPoppedByLastEndTag(index int) int {
	return c.foreignElementSerialsPoppedByLastEndTag[index]
}

// isInForeignContent reports whether a known current node is in SVG or MathML.
func (c *foreignContentContext) isInForeignContent() bool {
	current := c.currentElement()
	return !c.unknown && current != nil && current.namespace != namespaceHTML
}

// startTagUsesForeignContentRules reports whether this start tag would use
// foreign-content tree-building rules.
func (c *foreignContentContext) startTagUsesForeignContentRules(elementName string, attrs []string) bool {
	if c.unknown {
		return false
	}
	current := c.currentElement()
	return !usesHtmlRulesForStartTag(current, elementName) &&
		!breaksOutOfForeignContent(elementName, attrs)
}

// foreignElementsPoppedByStartTag returns the number of foreign elements an
// HTML breakout start would pop.
func (c *foreignContentContext) foreignElementsPoppedByStartTag(elementName string, attrs []string) int {
	if c.unknown {
		return 0
	}
	current := c.currentElement()
	if usesHtmlRulesForStartTag(current, elementName) ||
		!breaksOutOfForeignContent(elementName, attrs) {
		return 0
	}
	count := 0
	for i := len(c.openElements) - 1; i >= 0; i-- {
		open := c.openElements[i]
		if open.namespace == namespaceHTML ||
			open.mathTextIntegrationPoint ||
			open.htmlIntegrationPoint {
			break
		}
		count++
	}
	return count
}

// outermostForeignElementName returns the outermost SVG or MathML element in
// the tracked foreign region, or "".
func (c *foreignContentContext) outermostForeignElementName() string {
	if c.unknown {
		return ""
	}
	for _, open := range c.openElements {
		if open.namespace != namespaceHTML {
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
		if open.namespace == namespaceHTML {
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
	c.lastTagForeignRules = false
	c.foreignElementsPoppedByLastEndTag = c.foreignElementsPoppedByLastEndTag[:0]
	c.foreignElementSerialsPoppedByLastEndTag = c.foreignElementSerialsPoppedByLastEndTag[:0]
}

// processStartTag updates the context for a start tag and returns whether its
// self-closing flag is honored by tree construction.
func (c *foreignContentContext) processStartTag(elementName string, attrs []string, selfClosing bool) bool {
	c.lastTagForeignRules = false
	c.lastForeignStartTagPushedElement = false
	c.lastStartTagSerial = 0
	c.foreignElementsPoppedByLastEndTag = c.foreignElementsPoppedByLastEndTag[:0]
	c.foreignElementSerialsPoppedByLastEndTag = c.foreignElementSerialsPoppedByLastEndTag[:0]
	if c.unknown {
		return selfClosing && isForeignContentRoot(elementName)
	}

	current := c.currentElement()
	usesHtmlRules := usesHtmlRulesForStartTag(current, elementName)
	if !usesHtmlRules && breaksOutOfForeignContent(elementName, attrs) {
		c.popToHtmlOrIntegrationPoint()
		usesHtmlRules = true
	}

	if usesHtmlRules {
		return c.processHtmlStartTag(elementName, attrs, selfClosing)
	}

	// Any other start tag in foreign content inherits the current namespace,
	// even one named "svg" or "math".
	c.lastTagForeignRules = true
	if !selfClosing {
		opened := newOpenElement(elementName, current.namespace, attrs)
		c.push(opened)
		c.lastForeignStartTagPushedElement = !c.unknown && c.currentElement() == opened
	}
	return selfClosing
}

// processEndTag updates the context using the foreign-content or HTML end-tag
// rules.
func (c *foreignContentContext) processEndTag(elementName string) {
	c.lastTagForeignRules = false
	c.foreignElementsPoppedByLastEndTag = c.foreignElementsPoppedByLastEndTag[:0]
	c.foreignElementSerialsPoppedByLastEndTag = c.foreignElementSerialsPoppedByLastEndTag[:0]
	if c.unknown {
		return
	}
	if len(c.openElements) == 0 {
		if elementName == "form" {
			c.formElementPointerSet = false
			c.trackedFormElement = nil
		}
		c.trackUntrackedHtmlEndTag(elementName)
		return
	}

	if c.currentElement().namespace == namespaceHTML {
		c.processEndTagUnderHtmlRules(elementName)
		return
	}

	if elementName == "br" || elementName == "p" {
		c.popToHtmlOrIntegrationPoint()
		c.processEndTagUnderHtmlRules(elementName)
		return
	}

	// The foreign-content end-tag algorithm walks down from the current node.
	// A foreign node with the tag name closes, along with every node above it.
	// At the first HTML node the browser reprocesses the token under the rules
	// of its current HTML insertion mode instead.
	for i := len(c.openElements) - 1; i >= 0; i-- {
		open := c.openElements[i]
		if open.namespace == namespaceHTML {
			break
		}
		if asciiEqualsIgnoreCase(open.elementName, elementName) {
			c.lastTagForeignRules = true
			for j := len(c.openElements) - 1; j >= i; j-- {
				popped := c.openElements[j]
				c.foreignElementsPoppedByLastEndTag = append(c.foreignElementsPoppedByLastEndTag, popped.elementName)
				c.foreignElementSerialsPoppedByLastEndTag = append(c.foreignElementSerialsPoppedByLastEndTag, popped.serial)
			}
			c.openElements = c.openElements[:i]
			return
		}
	}
	c.processEndTagUnderHtmlRules(elementName)
}

// processEndTagUnderHtmlRules applies an end tag that a browser processes
// under the rules of its current HTML insertion mode.  Only outcomes that
// follow from the tracked elements alone are modeled.
func (c *foreignContentContext) processEndTagUnderHtmlRules(elementName string) {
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
		// Table scope is bounded only by html, table and template, so these
		// end tags reach past integration points to untracked ancestors, and
		// what they close depends on the insertion mode.
		c.becomeUnknown()
		return
	}
	if ignoredHtmlEndTagNames[elementName] {
		return
	}
	if elementName == "form" {
		form := c.trackedFormElement
		c.formElementPointerSet = false
		c.trackedFormElement = nil
		if form != nil {
			formIndex := -1
			for i, open := range c.openElements {
				if open == form {
					formIndex = i
					break
				}
			}
			if formIndex >= 0 && c.isInDefaultScope(formIndex) {
				// Outside template contents, </form> removes the form without
				// popping the elements above it.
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
		if open.namespace != namespaceHTML {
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
			c.popTrackedElementsFrom(
				i,
				activeFormattingMarkerElementNames[elementName],
				map[bool]*openElement{true: open, false: nil}[formatting])
			return
		}
		if anyOther {
			// "Any other end tag" stops at any element in the special
			// category.
			if ambiguouslySpecialHtmlElementNames[openName] {
				c.becomeUnknown()
				return
			}
			if specialHtmlElementNames[openName] {
				return
			}
			continue
		}
		if defaultScopeBoundaryNames[openName] ||
			(elementName == "li" && (openName == "ol" || openName == "ul")) ||
			(elementName == "p" && openName == "button") {
			// Not in scope: the token is ignored, or for </p> an empty p is
			// inserted and closed at once.
			return
		}
		if formatting && specialHtmlElementNames[openName] {
			// The adoption agency algorithm restructures the stack around this
			// "furthest block", dropping the foreign nodes above it.
			c.becomeUnknown()
			return
		}
	}
	if len(c.openElements) == 0 {
		return
	}
	// Nothing tracked bounded the search, so whether the token closes the
	// whole foreign region depends on the untracked HTML ancestors.
	c.becomeUnknown()
}

// processHtmlStartTag applies a start tag under the HTML tree-construction
// rules.
func (c *foreignContentContext) processHtmlStartTag(elementName string, attrs []string, selfClosing bool) bool {
	if c.simpleTable != nil {
		// A child start tag is where the in-table modes start implying or
		// foster-parenting elements.  Keep the empty-table case exact and fail
		// closed for the rest.
		c.becomeUnknown()
		return selfClosing && isForeignContentRoot(elementName)
	}

	var ns namespace
	if elementName == "svg" {
		ns = namespaceSVG
	} else if elementName == "math" {
		ns = namespaceMathML
	} else {
		if len(c.openElements) == 0 {
			c.trackUntrackedHtmlStartTag(elementName)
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
				// "In table" inserts a new form and immediately pops it.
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
		if pClosingStartTagNames[elementName] ||
			elementName == "pre" ||
			elementName == "listing" ||
			elementName == "plaintext" ||
			elementName == "xmp" {
			if !c.closePIfInButtonScope() {
				return false
			}
		} else if isHeadingName(elementName) {
			if !c.closePIfInButtonScope() {
				return false
			}
			current := c.currentElement()
			if current.namespace == namespaceHTML &&
				isHeadingName(current.elementName) {
				c.openElements = c.openElements[:len(c.openElements)-1]
			}
		} else if elementName == "li" {
			if !c.closeListOrDescriptionItemForStart(true) ||
				!c.closePIfInButtonScope() {
				return false
			}
		} else if elementName == "dd" || elementName == "dt" {
			if !c.closeListOrDescriptionItemForStart(false) ||
				!c.closePIfInButtonScope() {
				return false
			}
		} else if elementName == "button" {
			buttonIndex := c.findHtmlElementInDefaultScope("button", true)
			if buttonIndex >= 0 {
				if !c.popTrackedElementsFrom(buttonIndex, false, nil) {
					return false
				}
			}
		} else if elementName == "a" {
			if c.findOpenHtmlElement("a") >= 0 {
				c.becomeUnknown()
				return false
			}
		} else if elementName == "nobr" {
			if c.findHtmlElementInDefaultScope("nobr", false) >= 0 {
				c.becomeUnknown()
				return false
			}
		} else if elementName == "select" {
			selectIndex := c.findHtmlElementInDefaultScope("select", false)
			if selectIndex >= 0 {
				// A nested select start tag is ignored after popping the first.
				if !c.popTrackedElementsFrom(selectIndex, false, nil) {
					return false
				}
				return false
			}
		} else if elementName == "option" {
			if c.findHtmlElementInDefaultScope("select", false) >= 0 {
				c.generateImpliedEndTags("optgroup")
			} else if c.isCurrentHtmlElement("option") {
				c.openElements = c.openElements[:len(c.openElements)-1]
			}
		} else if elementName == "optgroup" {
			if c.findHtmlElementInDefaultScope("select", false) >= 0 {
				c.generateImpliedEndTags("")
			} else if c.isCurrentHtmlElement("option") {
				c.openElements = c.openElements[:len(c.openElements)-1]
			}
		} else if elementName == "input" {
			if c.htmlInsertionMode == inTable && hasHiddenInputType(attrs) {
				return false
			}
			selectIndex := c.findHtmlElementInDefaultScope("select", false)
			if selectIndex >= 0 {
				if !c.popTrackedElementsFrom(selectIndex, false, nil) {
					return false
				}
			}
		} else if elementName == "hr" {
			if !c.closePIfInButtonScope() {
				return false
			}
			if c.findHtmlElementInDefaultScope("select", false) >= 0 {
				c.generateImpliedEndTags("")
			}
		} else if unmodeledHtmlStartTagNames[elementName] {
			c.becomeUnknown()
			return false
		} else if elementName == "image" {
			// The in-body rules rewrite image to the void img element.
			return false
		} else if elementName == "table" {
			if c.htmlInsertionMode == inTable {
				c.becomeUnknown()
				return false
			}
			if c.findHtmlElementInDefaultScope("p", true) >= 0 {
				// Only a no-quirks document closes the p, and the sanitizer
				// cannot know the mode of the document that embeds its output.
				c.becomeUnknown()
				return false
			}
			table := newOpenElement(elementName, namespaceHTML, attrs)
			c.push(table)
			if !c.unknown {
				c.simpleTable = table
				c.simpleTableReturnMode = c.htmlInsertionMode
				c.htmlInsertionMode = inTable
			}
			return false
		}

		if !htmlTreeBuilderVoidElementNames[elementName] &&
			!ignoredHtmlStartTagNames[elementName] {
			c.push(newOpenElement(elementName, namespaceHTML, attrs))
		}
		// HTML ignores the self-closing flag on ordinary non-void elements.
		// Void elements are already empty and need no synthetic close event.
		return false
	}

	if !selfClosing {
		c.push(newOpenElement(elementName, ns, attrs))
	}
	return selfClosing
}

// currentUntrackedTable returns the innermost untracked table.
func (c *foreignContentContext) currentUntrackedTable() *untrackedTable {
	size := len(c.untrackedTables)
	if size != 0 {
		return c.untrackedTables[size-1]
	}
	return nil
}

// syncInsertionMode derives the HTML insertion mode from the innermost
// untracked table.
func (c *foreignContentContext) syncInsertionMode() {
	table := c.currentUntrackedTable()
	if table == nil {
		c.htmlInsertionMode = inBody
	} else if table.cellName != "" {
		// The cell and caption modes hand everything else to the in-body
		// rules, but hand table structure to the table rules.
		c.htmlInsertionMode = inCell
	} else {
		c.htmlInsertionMode = inTable
	}
}

// trackUntrackedHtmlStartTag updates the untracked table state for an HTML
// start tag.
func (c *foreignContentContext) trackUntrackedHtmlStartTag(elementName string) {
	table := c.currentUntrackedTable()
	if elementName == "table" {
		if table != nil && table.cellName == "" {
			// The table modes pop the open table before reprocessing the
			// token; a cell or caption nests the new table instead.
			c.untrackedTables = c.untrackedTables[:len(c.untrackedTables)-1]
		}
		if len(c.untrackedTables) == maxUntrackedTables {
			c.becomeUnknown()
			return
		}
		c.untrackedTables = append(c.untrackedTables, &untrackedTable{})
	} else if table == nil {
		return
	} else if elementName == "td" || elementName == "th" {
		table.cellName = elementName
		if table.sectionName == "" {
			table.sectionName = "tbody"
		}
	} else if elementName == "caption" {
		table.cellName = elementName
		table.sectionName = ""
	} else if elementName == "tr" {
		table.cellName = ""
		if table.sectionName == "" {
			table.sectionName = "tbody"
		}
	} else if elementName == "tbody" || elementName == "thead" || elementName == "tfoot" {
		table.cellName = ""
		table.sectionName = elementName
	} else if elementName == "col" || elementName == "colgroup" {
		table.cellName = ""
		table.sectionName = ""
	}
	c.syncInsertionMode()
}

// trackUntrackedHtmlEndTag updates the untracked table state for an HTML end
// tag.
func (c *foreignContentContext) trackUntrackedHtmlEndTag(elementName string) {
	table := c.currentUntrackedTable()
	if table == nil {
		return
	}
	if elementName == "table" {
		c.untrackedTables = c.untrackedTables[:len(c.untrackedTables)-1]
	} else if elementName == "td" || elementName == "th" || elementName == "caption" {
		// Ignored unless it names the open cell or caption.
		if elementName == table.cellName {
			table.cellName = ""
		}
	} else if elementName == "tr" {
		// A caption ignores it; a cell closes along with the row.
		if table.cellName != "caption" {
			table.cellName = ""
		}
	} else if elementName == "tbody" || elementName == "thead" || elementName == "tfoot" {
		// A caption ignores it, and so does a cell in another section.
		if table.cellName != "caption" && elementName == table.sectionName {
			table.cellName = ""
			table.sectionName = ""
		}
	}
	c.syncInsertionMode()
}

// processFormStartTag applies the in-body form start tag rules.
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
	form := newOpenElement("form", namespaceHTML, attrs)
	c.push(form)
	if !c.unknown {
		c.trackedFormElement = form
	}
}

// closePIfInButtonScope closes an HTML p element in button scope.
func (c *foreignContentContext) closePIfInButtonScope() bool {
	pIndex := c.findHtmlElementInDefaultScope("p", true)
	if pIndex >= 0 {
		return c.popTrackedElementsFrom(pIndex, false, nil)
	}
	return true
}

// closeListOrDescriptionItemForStart closes an open list item or description
// item for a start tag.
func (c *foreignContentContext) closeListOrDescriptionItemForStart(listItem bool) bool {
	for i := len(c.openElements) - 1; i >= 0; i-- {
		open := c.openElements[i]
		if open.namespace == namespaceHTML &&
			(listItem && open.elementName == "li" ||
				!listItem && (open.elementName == "dd" || open.elementName == "dt")) {
			return c.popTrackedElementsFrom(i, false, nil)
		}
		if open.namespace == namespaceHTML &&
			ambiguouslySpecialHtmlElementNames[open.elementName] {
			c.becomeUnknown()
			return false
		}
		if isSpecialElement(open) &&
			!isHtmlElementNamed(open, "address") &&
			!isHtmlElementNamed(open, "div") &&
			!isHtmlElementNamed(open, "p") {
			return true
		}
	}
	return true
}

// popTrackedElementsFrom pops a known suffix, or fails closed if doing so
// leaves formatting elements only in the active formatting list.
func (c *foreignContentContext) popTrackedElementsFrom(
	fromIndex int,
	allFormattingEntriesAreCleared bool,
	oneFormattingEntryRemoved *openElement) bool {
	if !allFormattingEntriesAreCleared {
		for i := len(c.openElements) - 1; i >= fromIndex; i-- {
			open := c.openElements[i]
			if open.namespace == namespaceHTML &&
				formattingElementNames[open.elementName] &&
				open != oneFormattingEntryRemoved {
				c.becomeUnknown()
				return false
			}
		}
	}
	c.openElements = c.openElements[:fromIndex]
	return true
}

// generateImpliedEndTags pops the elements whose end tags the tree builder
// implies, except the one named.
func (c *foreignContentContext) generateImpliedEndTags(except string) {
	for len(c.openElements) != 0 {
		current := c.currentElement()
		if current.namespace != namespaceHTML ||
			!impliedEndTagNames[current.elementName] ||
			current.elementName == except {
			return
		}
		c.openElements = c.openElements[:len(c.openElements)-1]
	}
}

// findHtmlElementInDefaultScope returns the index of the innermost HTML
// element with this name in default scope, or -1.
func (c *foreignContentContext) findHtmlElementInDefaultScope(elementName string, buttonScope bool) int {
	for i := len(c.openElements) - 1; i >= 0; i-- {
		open := c.openElements[i]
		if isHtmlElementNamed(open, elementName) {
			return i
		}
		if open.namespace != namespaceHTML {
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

// isInDefaultScope reports whether the entry at targetIndex is in default
// scope.
func (c *foreignContentContext) isInDefaultScope(targetIndex int) bool {
	for i := len(c.openElements) - 1; i > targetIndex; i-- {
		open := c.openElements[i]
		if open.namespace != namespaceHTML {
			if open.special {
				return false
			}
		} else if defaultScopeBoundaryNames[open.elementName] {
			return false
		}
	}
	return true
}

// findOpenHtmlElement returns the index of the innermost HTML element with
// this name, or -1.
func (c *foreignContentContext) findOpenHtmlElement(elementName string) int {
	for i := len(c.openElements) - 1; i >= 0; i-- {
		if isHtmlElementNamed(c.openElements[i], elementName) {
			return i
		}
	}
	return -1
}

// isCurrentHtmlElement reports whether the current element is an HTML element
// with this name.
func (c *foreignContentContext) isCurrentHtmlElement(elementName string) bool {
	return isHtmlElementNamed(c.currentElement(), elementName)
}

func isHtmlElementNamed(open *openElement, elementName string) bool {
	return open.namespace == namespaceHTML && elementName == open.elementName
}

func isSpecialElement(open *openElement) bool {
	if open.namespace == namespaceHTML {
		return specialHtmlElementNames[open.elementName]
	}
	return open.special
}

// hasHiddenInputType reports whether attrs has a type attribute naming
// "hidden".
func hasHiddenInputType(attrs []string) bool {
	for i := 0; i+1 < len(attrs); i += 2 {
		if attrs[i] == "type" {
			// The tokenizer drops all but the first of duplicate attributes.
			return asciiEqualsIgnoreCase("hidden", attrs[i+1])
		}
	}
	return false
}

// becomeUnknown gives up on deriving the browser's context from this bounded
// stack.
func (c *foreignContentContext) becomeUnknown() {
	c.openElements = c.openElements[:0]
	// Whether the browser has a form pointer does not become unknowable with
	// the stack.  Keep the bit so the balancer can apply the form start rule
	// after an unmodeled context such as template contents.  Its target can no
	// longer be located within this bounded stack.
	c.trackedFormElement = nil
	c.simpleTable = nil
	c.untrackedTables = c.untrackedTables[:0]
	c.unknown = true
}

// popToHtmlOrIntegrationPoint pops foreign elements until an HTML element or
// integration point is current.
func (c *foreignContentContext) popToHtmlOrIntegrationPoint() {
	for len(c.openElements) != 0 {
		current := c.currentElement()
		if current.namespace == namespaceHTML ||
			current.mathTextIntegrationPoint ||
			current.htmlIntegrationPoint {
			return
		}
		c.openElements = c.openElements[:len(c.openElements)-1]
	}
}

// push adds element to the tracked stack, giving it the next serial.
func (c *foreignContentContext) push(element *openElement) {
	if len(c.openElements) == maxTrackedDepth {
		c.becomeUnknown()
	} else {
		element.serial = c.nextElementSerial
		c.nextElementSerial++
		if c.nextElementSerial == 0 {
			c.nextElementSerial = 1
		}
		c.lastStartTagSerial = element.serial
		c.openElements = append(c.openElements, element)
	}
}

func (c *foreignContentContext) currentElement() *openElement {
	size := len(c.openElements)
	if size != 0 {
		return c.openElements[size-1]
	}
	return nil
}

// usesHtmlRulesForStartTag reports whether a start tag is processed under the
// HTML tree-building rules.
func usesHtmlRulesForStartTag(current *openElement, elementName string) bool {
	if current == nil || current.namespace == namespaceHTML {
		return true
	}
	if current.mathTextIntegrationPoint &&
		elementName != "mglyph" &&
		elementName != "malignmark" {
		return true
	}
	return current.htmlIntegrationPoint ||
		(current.namespace == namespaceMathML &&
			current.elementName == "annotation-xml" &&
			elementName == "svg")
}

// newOpenElement builds one element relevant to the foreign-content
// tree-construction state.
func newOpenElement(elementName string, ns namespace, attrs []string) *openElement {
	e := &openElement{
		elementName: elementName,
		namespace:   ns,
		mathTextIntegrationPoint: ns == namespaceMathML &&
			mathTextIntegrationPointNames[elementName],
		htmlIntegrationPoint: isHtmlIntegrationPoint(elementName, ns, attrs),
	}
	e.special = e.mathTextIntegrationPoint || e.htmlIntegrationPoint ||
		(ns == namespaceMathML && elementName == "annotation-xml")
	return e
}

// isForeignContentRoot reports whether this name establishes SVG or MathML
// foreign content.
func isForeignContentRoot(canonElementName string) bool {
	return canonElementName == "svg" || canonElementName == "math"
}

func isHtmlIntegrationPoint(elementName string, ns namespace, attrs []string) bool {
	if ns == namespaceSVG {
		return elementName == "desc" || elementName == "title" ||
			asciiEqualsIgnoreCase("foreignObject", elementName)
	}
	if ns != namespaceMathML || elementName != "annotation-xml" {
		return false
	}
	for i := 0; i+1 < len(attrs); i += 2 {
		name := attrs[i]
		value := attrs[i+1]
		if name == "encoding" {
			return asciiEqualsIgnoreCase("text/html", value) ||
				asciiEqualsIgnoreCase("application/xhtml+xml", value)
		}
	}
	return false
}

func asciiEqualsIgnoreCase(a, b string) bool {
	length := len(a)
	return len(b) == length && regionMatchesIgnoreCase(a, 0, b, 0, length)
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

// isHeadingName reports whether this is h1 through h6, any of which an h1
// through h6 end tag closes.
func isHeadingName(canonElementName string) bool {
	if len(canonElementName) != 2 || canonElementName[0] != 'h' {
		return false
	}
	digit := canonElementName[1]
	return digit >= '1' && digit <= '6'
}
