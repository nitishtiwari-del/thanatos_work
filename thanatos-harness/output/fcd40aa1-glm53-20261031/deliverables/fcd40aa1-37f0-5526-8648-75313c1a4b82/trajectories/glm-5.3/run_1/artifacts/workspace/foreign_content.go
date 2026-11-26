package sanitizer

// foreignContentContext tracks the tree-construction context needed for
// self-closing flags: whether a start tag is inserted as SVG or MathML, or
// under HTML rules.
//
// A browser's tree builder keeps this state on a stack whose depth follows
// the input.  This tracker bounds its stack, and marks the context unknown
// once it cannot derive it from what it tracked, so that a hostile document
// cannot grow it.
type foreignContentContext struct {
	// maxDepth matches the sanitizer's output nesting limit without growing
	// unchecked.
	maxDepth int
	// openElements are the elements from the first open foreign root through
	// the current node.
	openElements []*openElement
	// formElementPointerSet is whether the known HTML context has a non-null
	// form element pointer.  It is not bounded by an integration point.
	formElementPointerSet bool
	// trackedFormElement is the form pointer's target, when that element is in
	// the tracked region.
	trackedFormElement *openElement
	// simpleTable is a table inserted in known in-body mode, before any child
	// tag.
	simpleTable *openElement
	// simpleTableReturnMode is the mode to restore when simpleTable closes.
	simpleTableReturnMode insertionMode
	// htmlInsertionMode is the HTML mode that remains in force while foreign
	// rules run.
	htmlInsertionMode insertionMode
	// maxUntrackedTables bounds the memory spent on untracked tables that
	// never close.
	maxUntrackedTables int
	// untrackedTables are the tables open below the tracked region, innermost
	// last.  Each is in table scope, since a template makes the context
	// unknown.
	untrackedTables []untrackedTable
	// unknown is true once the browser's context can no longer be derived from
	// the tracked elements: the bounded stack was exhausted, or a tag's effect
	// depended on untracked ancestors or on the insertion mode.  The legacy
	// HTML behavior is the conservative fallback for ordinary tags from that
	// point onward.
	unknown bool
	// lastTagUsedForeignContentRules is whether the most recently processed tag
	// used foreign-content rules.
	lastTagUsedForeignContentRules bool
	// lastForeignStartTagPushedElement is whether the most recent foreign start
	// pushed a tracked element.
	lastForeignStartTagPushedElement bool
	// lastStartTagPushedSerial is the opaque identity of the node pushed by
	// the most recent start, or zero.
	lastStartTagPushedSerial int
	// nextElementSerial is the next opaque identity assigned to a tracked
	// tree-construction node.
	nextElementSerial int
	// foreignElementsPoppedByLastEndTag are the foreign element names popped by
	// the most recent end tag, inner first.
	foreignElementsPoppedByLastEndTag []string
	// foreignElementSerialsPoppedByLastEndTag are the identities parallel to
	// foreignElementsPoppedByLastEndTag.
	foreignElementSerialsPoppedByLastEndTag []int
}

// An openElement is one element relevant to the foreign-content
// tree-construction state.
type openElement struct {
	elementName              string
	namespace                namespace
	mathTextIntegrationPoint bool
	htmlIntegrationPoint     bool
	// special is whether the element is in the special category, which bounds
	// every scope.
	special bool
	// serial is the opaque identity assigned when this node enters the tracked
	// stack.
	serial int
}

// An untrackedTable is a table open below the tracked region, and the part of
// it being filled.
type untrackedTable struct {
	// cellName is td, th or caption while one is open.
	cellName string
	hasCell  bool
	// sectionName is tbody, thead or tfoot while one is open.
	sectionName string
	hasSection  bool
}

// An insertionMode is an HTML tree construction mode this tracker models
// closely enough to decide the table cases.
type insertionMode int

const (
	inBody insertionMode = iota
	inTable
	inCell
)

// A namespace is one of the three a browser tree builder works in.
type namespace int

const (
	namespaceHTML namespace = iota
	namespaceSVG
	namespaceMathML
)

func newForeignContentContext() foreignContentContext {
	return foreignContentContext{
		maxDepth:              256,
		simpleTableReturnMode: inBody,
		htmlInsertionMode:     inBody,
		maxUntrackedTables:    32,
		nextElementSerial:     1,
	}
}

// formElementPointerIsSet reports whether the known HTML context has a
// non-null form element pointer.
func (f *foreignContentContext) formElementPointerIsSet() bool {
	return f.formElementPointerSet
}

// isUnknown is true once the browser's context can no longer be derived from
// the tracked elements, after which tags are judged under the legacy HTML
// rules whatever namespace the browser is really in.
func (f *foreignContentContext) isUnknown() bool {
	return f.unknown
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
	if !f.lastTagUsedForeignContentRules || !f.lastForeignStartTagPushedElement {
		return false
	}
	current := f.currentElement()
	return current != nil &&
		(current.mathTextIntegrationPoint || current.htmlIntegrationPoint)
}

// popNodeWithSerial pops the node with this identity and every node above it.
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
		for _, popped := range f.openElements[i:] {
			if popped == f.trackedFormElement {
				f.trackedFormElement = nil
			}
			if f.simpleTable != nil && popped == f.simpleTable {
				f.simpleTable = nil
				f.htmlInsertionMode = f.simpleTableReturnMode
			}
		}
		f.openElements = f.openElements[:i]
		return
	}
}

// isNodeOpen reports whether the node with this identity is still on the
// tracked stack.  False once a breakout or an end tag has popped it, and when
// the context is unknown.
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

// isInForeignContent reports whether the tracked stack has a foreign root.
func (f *foreignContentContext) isInForeignContent() bool {
	return len(f.openElements) != 0
}

// outermostForeignElementName returns the name of the outermost tracked
// foreign element, or "" if the context is unknown or has none.
func (f *foreignContentContext) outermostForeignElementName() string {
	if f.unknown || len(f.openElements) == 0 {
		return ""
	}
	return f.openElements[0].elementName
}

// processStartTag updates the context with a start tag, and reports whether
// the tag closes itself, as a self-closing tag or a foreign root does.
func (f *foreignContentContext) processStartTag(elementName string, attrs []string, selfClosing bool) bool {
	f.lastTagUsedForeignContentRules = false
	f.lastForeignStartTagPushedElement = false
	f.lastStartTagPushedSerial = 0
	f.foreignElementsPoppedByLastEndTag = nil
	f.foreignElementSerialsPoppedByLastEndTag = nil
	if f.unknown {
		return selfClosing && isForeignContentRoot(elementName)
	}

	current := f.currentElement()
	usesHTMLRules := usesHTMLRulesForStartTag(current, elementName)
	if !usesHTMLRules && breaksOutOfForeignContent(elementName, attrs) {
		f.popToHTMLOrIntegrationPoint()
		usesHTMLRules = true
	}

	if usesHTMLRules {
		return f.processHTMLStartTag(elementName, attrs, selfClosing)
	}

	// Any other start tag in foreign content inherits the current namespace,
	// even one named "svg" or "math".
	f.lastTagUsedForeignContentRules = true
	if !selfClosing {
		opened := newOpenElement(elementName, current.namespace, attrs)
		f.push(&opened)
		f.lastForeignStartTagPushedElement = !f.unknown && f.currentElement() == &opened
	}
	return selfClosing
}

// processEndTag updates the context using the foreign-content or HTML end-tag
// rules.
func (f *foreignContentContext) processEndTag(elementName string) {
	f.lastTagUsedForeignContentRules = false
	f.foreignElementsPoppedByLastEndTag = nil
	f.foreignElementSerialsPoppedByLastEndTag = nil
	if f.unknown {
		return
	}
	if len(f.openElements) == 0 {
		if elementName == "form" {
			f.formElementPointerSet = false
			f.trackedFormElement = nil
		}
		f.trackUntrackedHTMLEndTag(elementName)
		return
	}

	if f.currentElement().namespace == namespaceHTML {
		f.processEndTagUnderHTMLRules(elementName)
		return
	}

	if elementName == "br" || elementName == "p" {
		f.popToHTMLOrIntegrationPoint()
		f.processEndTagUnderHTMLRules(elementName)
		return
	}

	// The foreign-content end-tag algorithm walks down from the current node.
	// A foreign node with the tag name closes, along with every node above it.
	// At the first HTML node the browser reprocesses the token under the rules
	// of its current HTML insertion mode instead.
	for i := len(f.openElements) - 1; i >= 0; i-- {
		open := f.openElements[i]
		if open.namespace == namespaceHTML {
			break
		}
		if asciiEqualsIgnoreCase(open.elementName, elementName) {
			f.lastTagUsedForeignContentRules = true
			for j := len(f.openElements) - 1; j >= i; j-- {
				popped := f.openElements[j]
				f.foreignElementsPoppedByLastEndTag = append(f.foreignElementsPoppedByLastEndTag, popped.elementName)
				f.foreignElementSerialsPoppedByLastEndTag = append(f.foreignElementSerialsPoppedByLastEndTag, popped.serial)
			}
			f.openElements = f.openElements[:i]
			return
		}
	}
	f.processEndTagUnderHTMLRules(elementName)
}

// startTagUsesForeignContentRules reports whether a start tag the input would
// place in foreign content is one the output also places there.
func (f *foreignContentContext) startTagUsesForeignContentRules(elementName string, attrs []string) bool {
	if f.unknown {
		return false
	}
	current := f.currentElement()
	if current == nil {
		return false
	}
	return !usesHTMLRulesForStartTag(current, elementName) &&
		!breaksOutOfForeignContent(elementName, attrs)
}

// processEndTagUnderHTMLRules applies an end tag that a browser processes
// under the rules of its current HTML insertion mode.  Only outcomes that follow
// from the tracked elements alone are modeled.  Anything that depends on the
// untracked ancestors of the foreign root, on the insertion mode, or on the
// list of active formatting elements makes the context unknown, which fails
// closed: self-closing flags are no longer honored.
func (f *foreignContentContext) processEndTagUnderHTMLRules(elementName string) {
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
	if tableScopedElementNames[elementName] || elementName == "template" {
		// Table scope is bounded only by html, table and template, so these
		// end tags reach past integration points to untracked ancestors, and
		// what they close depends on the insertion mode.
		f.becomeUnknown()
		return
	}
	if ignoredHTMLEndTagNames[elementName] {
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
	anyOther := !specificEndTagRuleNames[elementName]
	formatting := formattingElementNames[elementName]
	heading := isHeadingName(elementName)
	for i := len(f.openElements) - 1; i >= 0; i-- {
		open := f.openElements[i]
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
			f.popTrackedElementsFrom(
				i,
				activeFormattingMarkerElementNames[elementName],
				formattingOrNil(formatting, open))
			return
		}
		if anyOther {
			// "Any other end tag" stops at any element in the special
			// category.
			if ambiguouslySpecialHTMLElementNames[openName] {
				f.becomeUnknown()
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
			// Not in scope: the token is ignored, or for </p> an empty p is
			// inserted and closed at once.
			return
		}
		if formatting && specialHTMLElementNames[openName] {
			// The adoption agency algorithm restructures the stack around
			// this "furthest block", dropping the foreign nodes above it.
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

// formattingOrNil returns open when formatting is true, and nil otherwise.
func formattingOrNil(formatting bool, open *openElement) *openElement {
	if formatting {
		return open
	}
	return nil
}

// processHTMLStartTag applies the HTML start-tag rules the tracker models.
func (f *foreignContentContext) processHTMLStartTag(elementName string, attrs []string, selfClosing bool) bool {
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
		ns = namespaceSVG
	case "math":
		ns = namespaceMathML
	default:
		if len(f.openElements) == 0 {
			f.trackUntrackedHTMLStartTag(elementName)
			if f.unknown {
				return false
			}
		}
		if unmodeledContextChangingStartTagNames[elementName] {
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
		if tableStructureStartTagNames[elementName] {
			if f.htmlInsertionMode != inBody {
				f.becomeUnknown()
			}
			return false
		}
		if pClosingStartTagNames[elementName] || elementName == "pre" ||
			elementName == "listing" || elementName == "plaintext" ||
			elementName == "xmp" {
			if !f.closePIfInButtonScope() {
				return false
			}
		} else if isHeadingName(elementName) {
			if !f.closePIfInButtonScope() {
				return false
			}
			current := f.currentElement()
			if current.namespace == namespaceHTML && isHeadingName(current.elementName) {
				f.openElements = f.openElements[:len(f.openElements)-1]
			}
		} else if elementName == "li" {
			if !f.closeListOrDescriptionItemForStart(true) || !f.closePIfInButtonScope() {
				return false
			}
		} else if elementName == "dd" || elementName == "dt" {
			if !f.closeListOrDescriptionItemForStart(false) || !f.closePIfInButtonScope() {
				return false
			}
		} else if elementName == "button" {
			buttonIndex := f.findHTMLElementInDefaultScope("button", true)
			if buttonIndex >= 0 {
				if !f.popTrackedElementsFrom(buttonIndex, false, nil) {
					return false
				}
			}
		} else if elementName == "a" {
			if f.findOpenHTMLElement("a") >= 0 {
				f.becomeUnknown()
				return false
			}
		} else if elementName == "nobr" {
			if f.findHTMLElementInDefaultScope("nobr", false) >= 0 {
				f.becomeUnknown()
				return false
			}
		} else if elementName == "select" {
			selectIndex := f.findHTMLElementInDefaultScope("select", false)
			if selectIndex >= 0 {
				// A nested select start tag is ignored after popping the first.
				if !f.popTrackedElementsFrom(selectIndex, false, nil) {
					return false
				}
				return false
			}
		} else if elementName == "option" {
			if f.findHTMLElementInDefaultScope("select", false) >= 0 {
				f.generateImpliedEndTags("optgroup")
			} else if f.isCurrentHTMLElement("option") {
				f.openElements = f.openElements[:len(f.openElements)-1]
			}
		} else if elementName == "optgroup" {
			if f.findHTMLElementInDefaultScope("select", false) >= 0 {
				f.generateImpliedEndTags("")
			} else if f.isCurrentHTMLElement("option") {
				f.openElements = f.openElements[:len(f.openElements)-1]
			}
		} else if elementName == "input" {
			if f.htmlInsertionMode == inTable && hasHiddenInputType(attrs) {
				return false
			}
			selectIndex := f.findHTMLElementInDefaultScope("select", false)
			if selectIndex >= 0 {
				if !f.popTrackedElementsFrom(selectIndex, false, nil) {
					return false
				}
			}
		} else if elementName == "hr" {
			if !f.closePIfInButtonScope() {
				return false
			}
			if f.findHTMLElementInDefaultScope("select", false) >= 0 {
				f.generateImpliedEndTags("")
			}
		} else if unmodeledHTMLStartTagNames[elementName] {
			f.becomeUnknown()
			return false
		} else if elementName == "image" {
			// The in-body rules rewrite image to the void img element.
			return false
		} else if elementName == "table" {
			if f.htmlInsertionMode == inTable {
				f.becomeUnknown()
				return false
			}
			if f.findHTMLElementInDefaultScope("p", true) >= 0 {
				// Only a no-quirks document closes the p, and the sanitizer
				// cannot know the mode of the document that embeds its output.
				f.becomeUnknown()
				return false
			}
			table := newOpenElement(elementName, namespaceHTML, attrs)
			f.push(&table)
			if !f.unknown {
				f.simpleTable = f.openElements[len(f.openElements)-1]
				f.simpleTableReturnMode = f.htmlInsertionMode
				f.htmlInsertionMode = inTable
			}
			return false
		}

		if !htmlTreeBuilderVoidElementNames[elementName] &&
			!ignoredHTMLStartTagNames[elementName] {
			pushed := newOpenElement(elementName, namespaceHTML, attrs)
			f.push(&pushed)
		}
		// HTML ignores the self-closing flag on ordinary non-void elements.
		// Void elements are already empty and need no synthetic close event.
		return false
	}

	if !selfClosing {
		pushed := newOpenElement(elementName, ns, attrs)
		f.push(&pushed)
	}
	return selfClosing
}

// currentUntrackedTable returns the innermost untracked table.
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
	case table.hasCell:
		// The cell and caption modes hand everything else to the in-body
		// rules, but hand table structure to the table rules.
		f.htmlInsertionMode = inCell
	default:
		f.htmlInsertionMode = inTable
	}
}

// trackUntrackedHTMLStartTag updates the untracked table stack for a start tag.
func (f *foreignContentContext) trackUntrackedHTMLStartTag(elementName string) {
	table := f.currentUntrackedTable()
	switch {
	case elementName == "table":
		if table != nil && !table.hasCell {
			// The table modes pop the open table before reprocessing the
			// token; a cell or caption nests the new table instead.
			f.untrackedTables = f.untrackedTables[:len(f.untrackedTables)-1]
		}
		if len(f.untrackedTables) == f.maxUntrackedTables {
			f.becomeUnknown()
			return
		}
		f.untrackedTables = append(f.untrackedTables, untrackedTable{})
		table = f.currentUntrackedTable()
	case table == nil:
		return
	case elementName == "td" || elementName == "th":
		table.cellName, table.hasCell = elementName, true
		if !table.hasSection {
			table.sectionName, table.hasSection = "tbody", true
		}
	case elementName == "caption":
		table.cellName, table.hasCell = elementName, true
		table.sectionName, table.hasSection = "", false
	case elementName == "tr":
		table.cellName, table.hasCell = "", false
		if !table.hasSection {
			table.sectionName, table.hasSection = "tbody", true
		}
	case elementName == "tbody" || elementName == "thead" || elementName == "tfoot":
		table.cellName, table.hasCell = "", false
		table.sectionName, table.hasSection = elementName, true
	case elementName == "col" || elementName == "colgroup":
		table.cellName, table.hasCell = "", false
		table.sectionName, table.hasSection = "", false
	default:
		return
	}
	f.syncInsertionMode()
}

// trackUntrackedHTMLEndTag updates the untracked table stack for an end tag.
func (f *foreignContentContext) trackUntrackedHTMLEndTag(elementName string) {
	table := f.currentUntrackedTable()
	if table == nil {
		return
	}
	switch {
	case elementName == "table":
		f.untrackedTables = f.untrackedTables[:len(f.untrackedTables)-1]
	case elementName == "td" || elementName == "th" || elementName == "caption":
		// Ignored unless it names the open cell or caption.
		if elementName == table.cellName {
			table.cellName, table.hasCell = "", false
		}
	case elementName == "tr":
		// A caption ignores it; a cell closes along with the row.
		if table.cellName != "caption" {
			table.cellName, table.hasCell = "", false
		}
	case elementName == "tbody" || elementName == "thead" || elementName == "tfoot":
		// A caption ignores it, and so does a cell in another section.
		if table.cellName != "caption" && elementName == table.sectionName {
			table.cellName, table.hasCell = "", false
			table.sectionName, table.hasSection = "", false
		}
	default:
		return
	}
	f.syncInsertionMode()
}

// processFormStartTag applies the form start tag rules the tracker models.
func (f *foreignContentContext) processFormStartTag(attrs []string) {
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
	form := newOpenElement("form", namespaceHTML, attrs)
	f.push(&form)
	if !f.unknown {
		f.trackedFormElement = f.openElements[len(f.openElements)-1]
	}
}

// closePIfInButtonScope closes a p element in button scope.
func (f *foreignContentContext) closePIfInButtonScope() bool {
	pIndex := f.findHTMLElementInDefaultScope("p", true)
	if pIndex >= 0 {
		return f.popTrackedElementsFrom(pIndex, false, nil)
	}
	return true
}

// closeListOrDescriptionItemForStart closes an open list or description item
// for a start tag, as the in-body rules do.
func (f *foreignContentContext) closeListOrDescriptionItemForStart(listItem bool) bool {
	for i := len(f.openElements) - 1; i >= 0; i-- {
		open := f.openElements[i]
		if open.namespace == namespaceHTML &&
			(listItem && open.elementName == "li" ||
				!listItem && (open.elementName == "dd" || open.elementName == "dt")) {
			return f.popTrackedElementsFrom(i, false, nil)
		}
		if open.namespace == namespaceHTML &&
			ambiguouslySpecialHTMLElementNames[open.elementName] {
			f.becomeUnknown()
			return false
		}
		if isSpecialElement(open) && !isHTMLElement(open, "address") &&
			!isHTMLElement(open, "div") && !isHTMLElement(open, "p") {
			return true
		}
	}
	return true
}

// popTrackedElementsFrom pops a known suffix, or fails closed if doing so
// leaves formatting elements only in the active formatting list.  A later
// start tag could reconstruct those elements and put Chrome back in HTML
// content while this bounded tracker believed that the current node was
// foreign.
func (f *foreignContentContext) popTrackedElementsFrom(
	fromIndex int, allFormattingEntriesAreCleared bool, oneFormattingEntryRemoved *openElement) bool {
	if !allFormattingEntriesAreCleared {
		for i := len(f.openElements) - 1; i >= fromIndex; i-- {
			open := f.openElements[i]
			if open.namespace == namespaceHTML &&
				formattingElementNames[open.elementName] &&
				(oneFormattingEntryRemoved == nil || open != oneFormattingEntryRemoved) {
				f.becomeUnknown()
				return false
			}
		}
	}
	f.openElements = f.openElements[:fromIndex]
	return true
}

// generateImpliedEndTags pops the elements whose end tags the tree builder
// implies.
func (f *foreignContentContext) generateImpliedEndTags(except string) {
	for len(f.openElements) != 0 {
		current := f.currentElement()
		if current.namespace != namespaceHTML ||
			!impliedEndTagNames[current.elementName] ||
			current.elementName == except {
			return
		}
		f.openElements = f.openElements[:len(f.openElements)-1]
	}
}

// findHTMLElementInDefaultScope returns the index of the innermost HTML
// element with the given name in the default scope, or -1.
func (f *foreignContentContext) findHTMLElementInDefaultScope(elementName string, buttonScope bool) int {
	for i := len(f.openElements) - 1; i >= 0; i-- {
		open := f.openElements[i]
		if isHTMLElement(open, elementName) {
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

// isInDefaultScope reports whether the target is in the default scope.
func (f *foreignContentContext) isInDefaultScope(targetIndex int) bool {
	for i := len(f.openElements) - 1; i > targetIndex; i-- {
		open := f.openElements[i]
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

// findOpenHTMLElement returns the index of the innermost HTML element with the
// given name, or -1.
func (f *foreignContentContext) findOpenHTMLElement(elementName string) int {
	for i := len(f.openElements) - 1; i >= 0; i-- {
		if isHTMLElement(f.openElements[i], elementName) {
			return i
		}
	}
	return -1
}

// isCurrentHTMLElement reports whether the current element is the given HTML
// element.
func (f *foreignContentContext) isCurrentHTMLElement(elementName string) bool {
	current := f.currentElement()
	return current != nil && isHTMLElement(current, elementName)
}

// currentElement returns the innermost tracked element, or nil.
func (f *foreignContentContext) currentElement() *openElement {
	if len(f.openElements) == 0 {
		return nil
	}
	return f.openElements[len(f.openElements)-1]
}

// becomeUnknown marks the context as no longer derivable from what is tracked.
func (f *foreignContentContext) becomeUnknown() {
	f.openElements = nil
	// Whether the browser has a form pointer does not become unknowable with
	// the stack.  Keep the bit so the balancer can apply the form start rule
	// after an unmodeled context such as template contents.  Its target can
	// no longer be located within this bounded stack.
	f.trackedFormElement = nil
	f.simpleTable = nil
	f.untrackedTables = nil
	f.unknown = true
}

// popToHTMLOrIntegrationPoint pops foreign elements until an HTML element or
// an integration point is current.
func (f *foreignContentContext) popToHTMLOrIntegrationPoint() {
	for len(f.openElements) != 0 {
		current := f.currentElement()
		if current.namespace == namespaceHTML ||
			current.mathTextIntegrationPoint || current.htmlIntegrationPoint {
			return
		}
		f.openElements = f.openElements[:len(f.openElements)-1]
	}
}

// push pushes a tracked element, or makes the context unknown at the depth
// limit.
func (f *foreignContentContext) push(element *openElement) {
	if len(f.openElements) == f.maxDepth {
		f.becomeUnknown()
		return
	}
	element.serial = f.nextElementSerial
	f.nextElementSerial++
	if f.nextElementSerial == 0 {
		f.nextElementSerial = 1
	}
	f.lastStartTagPushedSerial = element.serial
	f.openElements = append(f.openElements, element)
}

// foreignElementsPoppedByStartTag returns how many tracked foreign elements a
// start tag breaks out of.
func (f *foreignContentContext) foreignElementsPoppedByStartTag(
	elementName string, attrs []string) int {
	if f.unknown {
		return 0
	}
	current := f.currentElement()
	if usesHTMLRulesForStartTag(current, elementName) ||
		!breaksOutOfForeignContent(elementName, attrs) {
		return 0
	}
	count := 0
	for i := len(f.openElements) - 1; i >= 0; i-- {
		open := f.openElements[i]
		if open.namespace == namespaceHTML ||
			open.mathTextIntegrationPoint || open.htmlIntegrationPoint {
			break
		}
		count++
	}
	return count
}

// hasForeignElementNamed reports whether a tracked foreign element with the
// given name is open, looking no further than the first HTML element.
func (f *foreignContentContext) hasForeignElementNamed(elementName string) bool {
	if !f.isInForeignContent() {
		return false
	}
	for i := len(f.openElements) - 1; i >= 0; i-- {
		open := f.openElements[i]
		if open.namespace == namespaceHTML {
			return false
		}
		if asciiEqualsIgnoreCase(open.elementName, elementName) {
			return true
		}
	}
	return false
}

// ignoreEndTagUnderHtmlRules drops the end tag the way the tracker's HTML rules
// would, without making the context unknown.
func (f *foreignContentContext) ignoreEndTagUnderHtmlRules() {
	f.lastTagUsedForeignContentRules = false
	f.foreignElementsPoppedByLastEndTag = nil
	f.foreignElementSerialsPoppedByLastEndTag = nil
}

// foreignElementSerialPoppedByLastEndTag returns the identity of the index-th
// node that the most recent end tag popped, inner first.
func (f *foreignContentContext) foreignElementSerialPoppedByLastEndTag(index int) int {
	return f.foreignElementSerialsPoppedByLastEndTag[index]
}

// newOpenElement builds a tracked element.
func newOpenElement(elementName string, ns namespace, attrs []string) openElement {
	return openElement{
		elementName:              elementName,
		namespace:                ns,
		mathTextIntegrationPoint: ns == namespaceMathML && mathMLTextIntegrationPointNames[elementName],
		htmlIntegrationPoint:     isHTMLIntegrationPoint(elementName, ns, attrs),
	}
}

// isSpecialElement reports whether the element is in the special category,
// which bounds every scope.
func isSpecialElement(open *openElement) bool {
	if open.namespace == namespaceHTML {
		return specialHTMLElementNames[open.elementName]
	}
	return open.special
}

func isHTMLElement(open *openElement, elementName string) bool {
	return open.namespace == namespaceHTML && open.elementName == elementName
}

// usesHTMLRulesForStartTag reports whether a browser inserts the named start
// tag under HTML tree construction rules.
func usesHTMLRulesForStartTag(current *openElement, elementName string) bool {
	if current == nil || current.namespace == namespaceHTML {
		return true
	}
	if current.mathTextIntegrationPoint && elementName != "mglyph" &&
		elementName != "malignmark" {
		return true
	}
	return current.htmlIntegrationPoint ||
		(current.namespace == namespaceMathML &&
			current.elementName == "annotation-xml" && elementName == "svg")
}

// hasHiddenInputType reports whether attrs names a hidden input.
func hasHiddenInputType(attrs []string) bool {
	for i := 0; i+1 < len(attrs); i += 2 {
		if attrs[i] == "type" {
			// The tokenizer drops all but the first of duplicate attributes.
			return asciiEqualsIgnoreCase("hidden", attrs[i+1])
		}
	}
	return false
}

// isForeignContentRoot reports whether the name roots SVG or MathML content.
func isForeignContentRoot(canonElementName string) bool {
	return canonElementName == "svg" || canonElementName == "math"
}

// isHTMLIntegrationPoint reports whether the named element in the given
// namespace is a point where a browser inserts HTML into foreign content.
func isHTMLIntegrationPoint(elementName string, ns namespace, attrs []string) bool {
	if ns == namespaceSVG {
		return elementName == "desc" || elementName == "title" ||
			asciiEqualsIgnoreCase("foreignObject", elementName)
	}
	if ns != namespaceMathML || elementName != "annotation-xml" {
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

// breaksOutOfForeignContent reports whether a start tag would make a browser
// pop out of foreign content.
//
// See https://html.spec.whatwg.org/multipage/parsing.html#parsing-main-inforeign
func breaksOutOfForeignContent(canonElementName string, attrs []string) bool {
	if foreignContentBreakoutElementNames[canonElementName] {
		return true
	}
	if canonElementName == "font" {
		for i := 0; i < len(attrs); i += 2 {
			name := attrs[i]
			if i+1 < len(attrs) {
				i++ // Skip the value.
			}
			if name == "color" || name == "face" || name == "size" {
				return true
			}
		}
	}
	return false
}

// isHeadingName reports whether the name is h1 through h6, any of which an
// h1 through h6 end tag closes.
func isHeadingName(canonElementName string) bool {
	if len(canonElementName) != 2 || canonElementName[0] != 'h' {
		return false
	}
	digit := canonElementName[1]
	return digit >= '1' && digit <= '6'
}

// asciiEqualsIgnoreCase compares two strings, ignoring the case of ASCII
// letters.
func asciiEqualsIgnoreCase(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return regionMatchesIgnoreCase(a, 0, b, 0, len(a))
}

// tableScopedElementNames are end tags whose effect is decided by table scope
// or the insertion mode.
var tableScopedElementNames = map[string]bool{
	"table": true, "caption": true, "tbody": true, "thead": true,
	"tfoot": true, "tr": true, "td": true, "th": true,
}

// ignoredHTMLEndTagNames are HTML end tags that never pop the stack.
var ignoredHTMLEndTagNames = map[string]bool{
	"svg": true, "math": true, "body": true, "html": true, "br": true,
	"col": true, "colgroup": true, "frame": true, "head": true,
}

// specificEndTagRuleNames are end tags with their own "in body" rules, which
// search a scope rather than stopping at the first element in the special
// category.
var specificEndTagRuleNames = map[string]bool{
	"address": true, "article": true, "aside": true, "blockquote": true,
	"button": true, "center": true, "details": true, "dialog": true,
	"dir": true, "div": true, "dl": true, "fieldset": true,
	"figcaption": true, "figure": true, "footer": true, "header": true,
	"hgroup": true, "listing": true, "main": true, "menu": true,
	"nav": true, "ol": true, "pre": true, "search": true,
	"section": true, "select": true, "summary": true, "ul": true,
	"form": true, "p": true, "li": true, "dd": true, "dt": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"a": true, "b": true, "big": true, "code": true, "em": true,
	"font": true, "i": true, "nobr": true, "s": true, "small": true,
	"strike": true, "strong": true, "tt": true, "u": true, "applet": true,
	"marquee": true, "object": true,
}

// formattingElementNames are the HTML elements the adoption agency algorithm
// reconstructs.
var formattingElementNames = map[string]bool{
	"a": true, "b": true, "big": true, "code": true, "em": true,
	"font": true, "i": true, "nobr": true, "s": true, "small": true,
	"strike": true, "strong": true, "tt": true, "u": true,
}

// activeFormattingMarkerElementNames are elements whose end tags clear the
// active formatting list to a marker.
var activeFormattingMarkerElementNames = map[string]bool{
	"applet": true, "marquee": true, "object": true,
}

// defaultScopeBoundaryNames are the HTML elements that bound the default
// scope.
var defaultScopeBoundaryNames = map[string]bool{
	"applet": true, "caption": true, "html": true, "table": true,
	"td": true, "th": true, "marquee": true, "object": true,
	"select": true, "template": true,
}

// specialHTMLElementNames are the HTML elements in the special category.
var specialHTMLElementNames = map[string]bool{
	"address": true, "applet": true, "area": true, "article": true,
	"aside": true, "base": true, "basefont": true, "bgsound": true,
	"blockquote": true, "body": true, "br": true, "button": true,
	"caption": true, "center": true, "col": true, "colgroup": true,
	"dd": true, "details": true, "dialog": true, "dir": true,
	"div": true, "dl": true, "dt": true, "embed": true, "fieldset": true,
	"figcaption": true, "figure": true, "footer": true, "form": true,
	"frame": true, "frameset": true, "h1": true, "h2": true, "h3": true,
	"h4": true, "h5": true, "h6": true, "head": true, "header": true,
	"hgroup": true, "hr": true, "html": true, "iframe": true, "img": true,
	"input": true, "keygen": true, "li": true, "link": true,
	"listing": true, "main": true, "marquee": true, "menu": true,
	"meta": true, "nav": true, "noembed": true, "noframes": true,
	"noscript": true, "object": true, "ol": true, "p": true,
	"param": true, "plaintext": true, "pre": true, "script": true,
	"search": true, "section": true, "select": true, "source": true,
	"style": true, "summary": true, "table": true, "tbody": true,
	"td": true, "template": true, "textarea": true, "tfoot": true,
	"th": true, "thead": true, "title": true, "tr": true, "track": true,
	"ul": true, "wbr": true, "xmp": true,
}

// ambiguouslySpecialHTMLElementNames are the names the specification puts in
// the special category but current Chrome does not, so a walk that reaches one
// has an uncertain outcome.  dialog and search are both special in the WHATWG
// parsing algorithm but absent from Chrome's special-node set.
var ambiguouslySpecialHTMLElementNames = map[string]bool{
	"dialog": true, "search": true,
}

// The keys of the sets above, listed separately so that code can range over
// the names in a defined order.
var (
	specialHTMLElementNamesList            = []string{"address", "applet", "area", "article", "aside", "base", "basefont", "bgsound", "blockquote", "body", "br", "button", "caption", "center", "col", "colgroup", "dd", "details", "dialog", "dir", "div", "dl", "dt", "embed", "fieldset", "figcaption", "figure", "footer", "form", "frame", "frameset", "h1", "h2", "h3", "h4", "h5", "h6", "head", "header", "hgroup", "hr", "html", "iframe", "img", "input", "keygen", "li", "link", "listing", "main", "marquee", "menu", "meta", "nav", "noembed", "noframes", "noscript", "object", "ol", "p", "param", "plaintext", "pre", "script", "search", "section", "select", "source", "style", "summary", "table", "tbody", "td", "template", "textarea", "tfoot", "th", "thead", "title", "tr", "track", "ul", "wbr", "xmp"}
	ambiguouslySpecialHTMLElementNamesList = []string{"dialog", "search"}
)

// unmodeledContextChangingStartTagNames are start tags whose HTML stack effect
// this bounded tracker cannot derive.
var unmodeledContextChangingStartTagNames = map[string]bool{
	"template": true, "frameset": true,
}

// unmodeledHTMLStartTagNames are the ruby starts that generate implied end
// tags using state outside this tracker.
var unmodeledHTMLStartTagNames = map[string]bool{
	"rb": true, "rtc": true, "rp": true, "rt": true,
}

// pClosingStartTagNames are start tags that close a p element in button scope
// before insertion.
var pClosingStartTagNames = map[string]bool{
	"address": true, "article": true, "aside": true, "blockquote": true,
	"center": true, "details": true, "dialog": true, "dir": true,
	"div": true, "dl": true, "fieldset": true, "figcaption": true,
	"figure": true, "footer": true, "header": true, "hgroup": true,
	"main": true, "menu": true, "nav": true, "ol": true, "p": true,
	"search": true, "section": true, "summary": true, "ul": true,
}

// impliedEndTagNames are the elements whose end tags the tree builder implies.
var impliedEndTagNames = map[string]bool{
	"dd": true, "dt": true, "li": true, "optgroup": true, "option": true,
	"p": true, "rb": true, "rp": true, "rt": true, "rtc": true,
}

// tableStructureStartTagNames are the starts that only the table modes place.
var tableStructureStartTagNames = map[string]bool{
	"caption": true, "col": true, "colgroup": true, "tbody": true,
	"thead": true, "tfoot": true, "tr": true, "td": true, "th": true,
}

// htmlTreeBuilderVoidElementNames are start tags the current HTML tree builder
// inserts and immediately pops.
var htmlTreeBuilderVoidElementNames = map[string]bool{
	"area": true, "base": true, "basefont": true, "bgsound": true,
	"br": true, "embed": true, "hr": true, "img": true, "input": true,
	"keygen": true, "link": true, "meta": true, "param": true,
	"source": true, "track": true, "wbr": true,
}

// ignoredHTMLStartTagNames are start tags that "in body" ignores or merges
// rather than inserting.
var ignoredHTMLStartTagNames = map[string]bool{
	"html": true, "body": true, "head": true, "frame": true, "caption": true,
	"col": true, "colgroup": true, "tbody": true, "thead": true,
	"tfoot": true, "tr": true, "td": true, "th": true,
}

// mathMLTextIntegrationPointNames are the MathML elements that accept HTML
// content.
var mathMLTextIntegrationPointNames = map[string]bool{
	"mi": true, "mo": true, "mn": true, "ms": true, "mtext": true,
}

// foreignContentBreakoutElementNames are the start tags that end foreign
// content: inside <svg> or <math>, a browser pops back out to HTML content and
// processes one of these as HTML.
//
// See https://html.spec.whatwg.org/multipage/parsing.html#parsing-main-inforeign
var foreignContentBreakoutElementNames = map[string]bool{
	"b": true, "big": true, "blockquote": true, "body": true, "br": true,
	"center": true, "code": true, "dd": true, "div": true, "dl": true,
	"dt": true, "em": true, "embed": true, "h1": true, "h2": true,
	"h3": true, "h4": true, "h5": true, "h6": true, "head": true,
	"hr": true, "i": true, "img": true, "li": true, "listing": true,
	"menu": true, "meta": true, "nobr": true, "ol": true, "p": true,
	"pre": true, "ruby": true, "s": true, "small": true, "span": true,
	"strong": true, "strike": true, "sub": true, "sup": true,
	"table": true, "tt": true, "u": true, "ul": true, "var": true,
}
