package sanitizer

import "strings"

// A sanitizerPolicy applies element and attribute policies to tags.
//
// It is the policy the policy builder compiles its configuration into, and it
// also implements the optional operations the tag balancer asks of the policy
// below it, so that the two layers agree on the output they are both
// describing.
type sanitizerPolicy struct {
	elAndAttrPolicies     map[string]*elementAndAttributePolicies
	allowedTextContainers map[string]bool
	// disallowedTextContainers are the elements in which text is disallowed,
	// from disallowTextIn, by the name the author wrote: the rule holds whether
	// the policy keeps, renames or drops the element.  Disjoint from
	// allowedTextContainers.
	disallowedTextContainers map[string]bool
	out                      streamEventReceiver
	// skipText is true to skip textual content.  Used to ignore the content of
	// embedded CDATA content that is not meant to be human-readable.
	//
	// While a document is open, this is the gate the open element stack implies.
	// Text belongs to the nearest enclosing element the policy kept, and is
	// emitted only if that element is an allowed text container under the name
	// the author wrote, and, where the policy emitted it under a name a browser
	// reads literally, under that name too.  A dropped element between the text
	// and that container is not a container in the output, so it does not decide
	// -- unless its content is never meant to be read as text
	// (skippableElementContent) or text in it was disallowed, either of which
	// suppresses the text.  Outside a document it is true, so stray text is
	// dropped.
	//
	// The gate costs constant time per tag: each push derives the new value from
	// the old one, and skipTextBeforeOpen remembers the old one so a pop can
	// restore it.  Re-deriving it by walking the stack would be quadratic on a
	// long run of unknown tags, which the balancer forwards without counting
	// them toward its nesting limit.
	skipText bool
	// inKeptLiteralElement is true while an emitted element whose content the
	// renderer writes literally is open.  A nested start tag cannot be emitted
	// in that context, so it must be treated as dropped before it can become a
	// text container in the policy.
	inKeptLiteralElement bool
	// inKeptCdataElement is true while a kept element whose text the renderer
	// emits unescaped, such as style, script or iframe, is open as an allowed
	// text container, so text knows to strip the tags the lexer hands over as
	// text.  Maintained like skipText.
	inKeptCdataElement bool
	// keptCdataElementName is the adjusted name of the outermost kept
	// literal-content element, or absent outside one.  This accompanies
	// inKeptCdataElement so a listener can identify the element whose text the
	// policy filtered.
	keptCdataElementName optString
	// inForeignContent is true while a kept svg or math element is open, so
	// that a browser parses the content of every element inside it as markup.
	// Maintained like skipText, and in step with the renderer's own count of the
	// same elements, since the renderer sees the tags this policy emits.
	inForeignContent bool
	// outputForeignContent is the browser tree-construction context for the
	// tags actually emitted.
	outputForeignContent foreignContentContext
	// outputTemplateForeignContents are the exact contexts inside retained,
	// emitted HTML template elements.
	outputTemplateForeignContents []foreignContentContext
	// outputTemplateForeignContentDepths are the output depth at each
	// corresponding retained HTML template start.
	outputTemplateForeignContentDepths intVector
	// literalTextTail is the last few characters emitted for the kept
	// literal-content element that is open.  Text arrives in chunks, and
	// stripTags needs them to see a comment delimiter that removing a tag would
	// otherwise splice together across a chunk boundary.
	literalTextTail string
	// stack holds the elements opened by the caller.  Each entry records the
	// name the author wrote and the adjusted name the policy emitted it under,
	// which is absent where there is nothing to close in the output, because the
	// element was dropped or emitted as a void one.
	stack []policyStackEntry
	// tableScopeOutputEntries are the indices into stack of the output names
	// that bound the scope a form start is judged in: table, caption, select,
	// td, template and th, innermost last.  formStartTagUsesTableRules walks
	// these instead of the whole stack, which holds an entry for every element
	// the policy dropped and is not bounded by the nesting limit: a run of
	// unclosed unknown tags made every later start tag rescan all of them.
	tableScopeOutputEntries intVector
	// formScopeOutputEntries are the indices of emitted elements that bound the
	// output scope of a form end.  Keeping only boundaries makes the
	// retired-form check constant-time even when the logical stack contains an
	// unbounded run of dropped elements.
	formScopeOutputEntries intVector
	// skipTextBeforeOpen records, for each entry on stack, the value skipText
	// had before that entry was pushed, so that popping back to k entries
	// restores it.
	skipTextBeforeOpen                 intSet
	inKeptLiteralBeforeOpen            intSet
	suppressOutputAndContentBeforeOpen intSet
	// suppressOutputAndContent is true inside a subtree the balancer cannot
	// serialize safely.
	suppressOutputAndContent   bool
	inKeptCdataBeforeOpen      intSet
	inForeignContentBeforeOpen intSet
	// outputElementInForeignContent records whether each emitted, stacked
	// output element is in SVG or MathML.
	outputElementInForeignContent intSet
	// keptCdataNameBeforeOpen is keptCdataElementName before each open; an
	// entry may be absent.
	keptCdataNameBeforeOpen []optString
	// outIsLibraryRenderer is true if out is the library's own renderer,
	// possibly behind wrappers, so that what it escapes is known.
	outIsLibraryRenderer bool

	// droppedTextListener is told about filtered literal content; nil while
	// nobody is listening.
	droppedTextListener droppedTextListener
	// discardedAttributeListener is told exactly which input attributes an
	// attribute policy rejects.
	discardedAttributeListener discardedAttributeListener
	// lastOutputElementName is the output name, if any, produced by the most
	// recent open-tag call.
	lastOutputElementName optString
	// lastOutputUsedForeignRules records whether that element was inserted using
	// SVG or MathML rules.
	lastOutputUsedForeignRules bool
	// lastOutputSelectRetired records whether the most recent open closed a
	// previously emitted HTML select.
	lastOutputSelectRetired bool
	// lastInputSelectRetired records whether that output select was also the
	// matching logical input select.
	lastInputSelectRetired bool
	// openOutputDepth is the number of non-void elements currently open in
	// the emitted event stream.
	openOutputDepth int
	// outputContainer is the innermost non-void element currently open in
	// the emitted event stream.
	outputContainer optString
	// outputContainerBeforeOpen is the output container before each logical
	// entry on stack.
	outputContainerBeforeOpen []optString
	// renamedReopenedTable records whether the last synthetic table was renamed
	// by policy.
	renamedReopenedTable bool
	// The fields of the prepared start tag: the policy result prepared so the
	// balancer can balance the output table context first.
	prepareElementName            optString
	prepareElementAttrs           []string
	preparePolicies               *elementAndAttributePolicies
	prepareAdjustedElementName    optString
	prepareSkippedAsAttributeless bool
	// retiredFormInputIndex is the stack index of the logical form whose
	// serialized start was popped by the in-table rule in a table the balancer
	// implied, or -1.  This is a real stack entry: the ordinary saved text gate
	// applies in constant time.
	retiredFormInputIndex int
	// retiredFormDefersToOutputFormatting records whether retained output
	// formatting supplies the current text gate.
	retiredFormDefersToOutputFormatting bool
	// skippedLastTag is true after openTag allowed the element but emitted no tag
	// because no attribute survived and the element is skipped when it has none.
	// The change reporter asks, so that it can report the rejected attributes as
	// the policy's doing rather than the element's.
	skippedLastTag bool

	// The scratch stripTags keeps for unmatched start tags, reused across
	// chunks: the start tags it has not matched an end tag to, as
	// startTagFields ints each.
	unmatchedStarts []int
	// droppedRanges records the ranges stripTags removed from one chunk.
	droppedRanges []int
}

// A policyStackEntry is one element the policy opened on behalf of an input tag.
type policyStackEntry struct {
	// inputName is the name the author wrote, which a close tag can come for.
	inputName string
	// outputName is the name the policy emitted it under, absent when the
	// policy dropped it or emitted it as a void element.
	outputName optString
}

// An optString is a string value that may be absent, the original's nullable
// string.
type optString struct {
	value   string
	present bool
}

// someOpt returns an optional string holding value.
func someOpt(value string) optString {
	return optString{value: value, present: true}
}

// noneOpt returns an absent optional string.
func noneOpt() optString {
	return optString{}
}

// String renders the optional string for a test failure message.
func (o optString) String() string {
	if !o.present {
		return "(none)"
	}
	return o.value
}

// newSanitizerPolicy returns a policy that applies the given element and
// attribute policies, allowing text in the given containers.
func newSanitizerPolicy(
	out streamEventReceiver,
	elAndAttrPolicies map[string]*elementAndAttributePolicies,
	allowedTextContainers, disallowedTextContainers map[string]bool) *sanitizerPolicy {
	p := &sanitizerPolicy{
		out:                      out,
		elAndAttrPolicies:        elAndAttrPolicies,
		allowedTextContainers:    allowedTextContainers,
		disallowedTextContainers: disallowedTextContainers,
		retiredFormInputIndex:    -1,
	}
	sink := out
	for {
		wrapper, ok := sink.(eventReceiverWrapper)
		if !ok {
			break
		}
		sink = wrapper.underlyingReceiver()
	}
	_, p.outIsLibraryRenderer = sink.(*streamRenderer)
	return p
}

func (p *sanitizerPolicy) openDocument() {
	p.skipText = false
	p.inKeptLiteralElement = false
	p.suppressOutputAndContent = false
	p.inKeptCdataElement = false
	p.keptCdataElementName = noneOpt()
	p.inForeignContent = false
	p.outputForeignContent = newForeignContentContext()
	p.outputTemplateForeignContents = nil
	p.outputTemplateForeignContentDepths.clear()
	p.literalTextTail = ""
	p.droppedTextListener = nil
	p.discardedAttributeListener = nil
	p.lastOutputElementName = noneOpt()
	p.lastOutputUsedForeignRules = false
	p.lastOutputSelectRetired = false
	p.lastInputSelectRetired = false
	p.openOutputDepth = 0
	p.outputContainer = noneOpt()
	p.clearPreparedFormStart()
	p.retiredFormInputIndex = -1
	p.retiredFormDefersToOutputFormatting = false
	p.skippedLastTag = false
	p.renamedReopenedTable = false
	p.stack = p.stack[:0]
	p.tableScopeOutputEntries.clear()
	p.formScopeOutputEntries.clear()
	p.skipTextBeforeOpen.clearAll()
	p.inKeptLiteralBeforeOpen.clearAll()
	p.suppressOutputAndContentBeforeOpen.clearAll()
	p.inKeptCdataBeforeOpen.clearAll()
	p.inForeignContentBeforeOpen.clearAll()
	p.outputElementInForeignContent.clearAll()
	p.outputContainerBeforeOpen = p.outputContainerBeforeOpen[:0]
	p.keptCdataNameBeforeOpen = p.keptCdataNameBeforeOpen[:0]
	p.out.openDocument()
}

func (p *sanitizerPolicy) closeDocument() {
	for i := len(p.stack) - 1; i >= 0; i-- {
		if p.stack[i].outputName.present {
			p.closeOutputElement(p.stack[i].outputName.value, i)
		}
	}
	p.stack = p.stack[:0]
	p.tableScopeOutputEntries.clear()
	p.formScopeOutputEntries.clear()
	p.skipTextBeforeOpen.clearAll()
	p.inKeptLiteralBeforeOpen.clearAll()
	p.suppressOutputAndContentBeforeOpen.clearAll()
	p.inKeptCdataBeforeOpen.clearAll()
	p.inForeignContentBeforeOpen.clearAll()
	p.outputElementInForeignContent.clearAll()
	p.keptCdataNameBeforeOpen = p.keptCdataNameBeforeOpen[:0]
	p.skipText = true
	p.inKeptLiteralElement = false
	p.suppressOutputAndContent = false
	p.inKeptCdataElement = false
	p.keptCdataElementName = noneOpt()
	p.inForeignContent = false
	p.lastOutputElementName = noneOpt()
	p.lastOutputUsedForeignRules = false
	p.lastOutputSelectRetired = false
	p.lastInputSelectRetired = false
	p.openOutputDepth = 0
	p.outputContainer = noneOpt()
	p.outputContainerBeforeOpen = p.outputContainerBeforeOpen[:0]
	p.clearPreparedFormStart()
	p.retiredFormInputIndex = -1
	p.retiredFormDefersToOutputFormatting = false
	p.renamedReopenedTable = false
	p.outputTemplateForeignContents = nil
	p.outputTemplateForeignContentDepths.clear()
	p.out.closeDocument()
}

// reportDroppedTextTo sends the text the policy drops to listener, or to nobody
// when it is nil.
func (p *sanitizerPolicy) reportDroppedTextTo(listener droppedTextListener) {
	p.droppedTextListener = listener
}

// reportDiscardedAttributesTo sends rejections to listener, or to nobody when
// it is nil.
func (p *sanitizerPolicy) reportDiscardedAttributesTo(
	listener discardedAttributeListener) {
	p.discardedAttributeListener = listener
}

// outputElementNameForLastOpenTag returns the canonical emitted name, or no
// value if no element was emitted.
func (p *sanitizerPolicy) outputElementNameForLastOpenTag() (string, bool) {
	return p.lastOutputElementName.value, p.lastOutputElementName.present
}

func (p *sanitizerPolicy) outputElementForLastOpenTagUsedForeignContentRules() bool {
	return p.lastOutputUsedForeignRules
}

func (p *sanitizerPolicy) outputSelectRetiredForLastOpenTag() bool {
	return p.lastOutputSelectRetired
}

func (p *sanitizerPolicy) inputSelectRetiredForLastOpenTag() bool {
	return p.lastInputSelectRetired
}

func (p *sanitizerPolicy) skippedLastTagAsAttributeless() bool {
	return p.skippedLastTag
}

// hasOpenHTMLSelect reports whether the current serialized-output scope has an
// HTML select open.
func (p *sanitizerPolicy) hasOpenHTMLSelect() bool {
	outputContainer := p.outputContainer
	for i := len(p.stack) - 1; i >= 0 && outputContainer.present; i-- {
		if outputContainer.value != p.stack[i].outputName.value {
			// The stack entry's output name is not the container that held it,
			// so this entry is not on the path to the container.
			outputContainer = p.outputContainerBeforeOpen[i]
			continue
		}
		if !p.outputElementInForeignContent.get(i) {
			return true
		}
		outputContainer = p.outputContainerBeforeOpen[i]
	}
	return false
}

// hasOpenHTMLListItem reports whether an HTML list item is still open in the
// emitted stream.
func (p *sanitizerPolicy) hasOpenHTMLListItem() bool {
	return p.hasOpenHTMLOutputElement("li")
}

// hasOpenHTMLList reports whether an HTML ordered or unordered list is open in
// the output.
func (p *sanitizerPolicy) hasOpenHTMLList() bool {
	return p.hasOpenHTMLOutputElement("ol") || p.hasOpenHTMLOutputElement("ul")
}

func (p *sanitizerPolicy) hasOpenHTMLOutputElement(elementName string) bool {
	outputContainer := p.outputContainer
	for i := len(p.stack) - 1; i >= 0 && outputContainer.present; i-- {
		if !outputContainer.present || outputContainer.value != p.stack[i].outputName.value {
			outputContainer = p.outputContainerBeforeOpen[i]
			continue
		}
		if !p.outputElementInForeignContent.get(i) && elementName == outputContainer.value {
			return true
		}
		outputContainer = p.outputContainerBeforeOpen[i]
	}
	return false
}

// outputNestingDepth returns the number of non-void elements currently open
// in the emitted stream.
func (p *sanitizerPolicy) outputNestingDepth() int {
	if p.suppressOutputAndContent {
		return maxInt(p.openOutputDepth, len(p.stack))
	}
	return p.openOutputDepth
}

// outputContainerElementName returns the innermost non-void element currently
// open in the emitted stream.
func (p *sanitizerPolicy) outputContainerElementName() (string, bool) {
	return p.outputContainer.value, p.outputContainer.present
}

func (p *sanitizerPolicy) supportsPushedOutTableOperations() bool { return true }

// formStartTagUsesTableRules reports whether the policy output is in a table
// mode that pops a form at once.
func (p *sanitizerPolicy) formStartTagUsesTableRules() bool {
	// Only the indexed names can decide this; every other entry, dropped or not,
	// is skipped, so the walk is bounded by the emitted depth rather than by the
	// number of elements the policy dropped.
	for k := p.tableScopeOutputEntries.size() - 1; k >= 0; k-- {
		i := p.tableScopeOutputEntries.get(k)
		adjustedElementName := p.stack[i].outputName
		if adjustedElementName.present && adjustedElementName.value == "table" {
			return true
		}
		if p.outputElementInForeignContent.get(i) {
			continue
		}
		return false
	}
	return false
}

func (p *sanitizerPolicy) outputFormElementPointerIsSet() bool {
	return p.outputForeignContent.formElementPointerIsSet()
}

// openRetiredFormTextContext keeps a logical policy entry for an HTML form that
// the in-table rule popped from an implied table.  The form was already opened,
// closed and reported; this entry carries only its input-name text policy.
func (p *sanitizerPolicy) openRetiredFormTextContext() {
	if p.retiredFormInputIndex >= 0 || !p.disallowedTextContainers["form"] {
		return
	}
	p.deferOpenTag("form")
	p.retiredFormInputIndex = len(p.stack) - 1
	p.deferRetiredFormToOutputFormatting()
}

// deferRetiredFormToOutputFormatting lets retained formatting around the
// fostered text apply its own gate.
func (p *sanitizerPolicy) deferRetiredFormToOutputFormatting() {
	inputIndex := p.retiredFormInputIndex
	if inputIndex < 0 {
		return
	}
	depth := inputIndex
	outputContainer := p.outputContainerBeforeOpen[depth]
	if !outputContainer.present ||
		!tbMeta.metadata.resumableElement(tbMeta.metadata.indexForName(
			canonicalElementName(outputContainer.value))) {
		p.retiredFormDefersToOutputFormatting = false
		return
	}
	// Formatting that surrounds the implied table also surrounds its
	// foster-parented text in the serialized output.  Its own text policy is
	// therefore nearer than the logical form until that formatting closes.
	p.skipText = p.skipTextBeforeOpen.get(depth)
	p.retiredFormDefersToOutputFormatting = true
}

// pushOutTableAroundRetiredForm moves the logical form outside an output table
// as the table is pushed out for foster-parented content.  It returns true when
// it emitted the table suffix's close events itself.
func (p *sanitizerPolicy) pushOutTableAroundRetiredForm() bool {
	if p.retiredFormInputIndex < 0 || p.retiredFormInputIndex != len(p.stack)-1 {
		return false
	}
	tableInputIndex := -1
	for k := p.tableScopeOutputEntries.size() - 1; k >= 0; k-- {
		adjustedIndex := p.tableScopeOutputEntries.get(k)
		if adjustedIndex >= p.retiredFormInputIndex {
			continue
		}
		if p.outputElementInForeignContent.get(adjustedIndex) {
			continue
		}
		adjustedElementName := p.stack[adjustedIndex].outputName
		if adjustedElementName.present && adjustedElementName.value == "table" {
			tableInputIndex = adjustedIndex
		}
		break
	}
	if tableInputIndex < 0 {
		return false
	}
	// Closing the synthetic output table is not an input ancestor close: the
	// browser never opened that table.  Move the form's logical entry beside it
	// so the existing stack gate judges the foster-parented content.
	p.closeStackFromInputIndex(tableInputIndex)
	p.deferOpenTag("form")
	p.retiredFormInputIndex = len(p.stack) - 1
	p.deferRetiredFormToOutputFormatting()
	return true
}

// closeRetiredFormTextContext removes that logical form for an effective HTML
// form end tag without closing the output elements that remain above it.
func (p *sanitizerPolicy) closeRetiredFormTextContext() bool {
	inputIndex := p.retiredFormInputIndex
	if inputIndex < 0 || inputIndex+1 >= len(p.stack) ||
		p.stack[inputIndex].inputName != "form" ||
		p.stack[inputIndex+1].outputName.present {
		p.retiredFormInputIndex = -1
		p.retiredFormDefersToOutputFormatting = false
		return false
	}
	depth := inputIndex
	depthCount := len(p.stack)
	outerSkipText := p.skipTextBeforeOpen.get(depth)
	p.removeStackEntry(inputIndex)
	p.keptCdataNameBeforeOpen = append(p.keptCdataNameBeforeOpen[:depth],
		p.keptCdataNameBeforeOpen[depth+1:]...)
	p.outputContainerBeforeOpen = append(p.outputContainerBeforeOpen[:depth],
		p.outputContainerBeforeOpen[depth+1:]...)
	removeBitAt(&p.skipTextBeforeOpen, depth, depthCount)
	removeBitAt(&p.inKeptLiteralBeforeOpen, depth, depthCount)
	removeBitAt(&p.suppressOutputAndContentBeforeOpen, depth, depthCount)
	removeBitAt(&p.inKeptCdataBeforeOpen, depth, depthCount)
	removeBitAt(&p.inForeignContentBeforeOpen, depth, depthCount)
	removeBitAt(&p.outputElementInForeignContent, depth, depthCount)
	for k := 0; k < p.tableScopeOutputEntries.size(); k++ {
		adjustedIndex := p.tableScopeOutputEntries.get(k)
		if adjustedIndex > inputIndex {
			p.tableScopeOutputEntries.set(k, adjustedIndex-1)
		}
	}
	for k := 0; k < p.formScopeOutputEntries.size(); k++ {
		adjustedIndex := p.formScopeOutputEntries.get(k)
		if adjustedIndex > inputIndex {
			p.formScopeOutputEntries.set(k, adjustedIndex-1)
		}
	}
	if depth == depthCount-1 {
		p.skipText = outerSkipText
	} else {
		// The direct child's saved parent gate included the form.  It now
		// restores the gate that preceded the form when that child closes.
		p.skipTextBeforeOpen.setBit(depth, outerSkipText)
	}
	p.retiredFormInputIndex = -1
	p.retiredFormDefersToOutputFormatting = false
	return true
}

func (p *sanitizerPolicy) hasRetiredFormTextContext() bool {
	return p.retiredFormInputIndex >= 0
}

func (p *sanitizerPolicy) retiredFormTextContextAllowsEndTag() bool {
	return p.retiredFormInputIndex < 0 || p.formScopeOutputEntries.isEmpty() ||
		p.formScopeOutputEntries.getLast() < p.retiredFormInputIndex
}

// removeBitAt removes one depth from a parallel stack bit set.
func removeBitAt(bits *intSet, index, size int) {
	for i := index; i+1 < size; i++ {
		bits.setBit(i, bits.get(i+1))
	}
	bits.clear(size - 1)
}

// removeStackEntry removes one entry from the logical stack.
func (p *sanitizerPolicy) removeStackEntry(index int) {
	p.stack = append(p.stack[:index], p.stack[index+1:]...)
}

// retireOutputSelectForHtmlStart closes an output select before an HTML start
// changes insertion mode.
func (p *sanitizerPolicy) retireOutputSelectForHtmlStart() bool {
	p.lastInputSelectRetired = false
	// The logical stack also contains every dropped unknown element and is not
	// depth-bounded.  The indexed output entries keep this check bounded by the
	// emitted depth when no select is open.
	for k := p.tableScopeOutputEntries.size() - 1; k >= 0; k-- {
		i := p.tableScopeOutputEntries.get(k)
		if p.outputElementInForeignContent.get(i) {
			continue
		}
		adjustedElementName := p.stack[i].outputName
		if !adjustedElementName.present {
			continue
		}
		if adjustedElementName.value == "template" {
			// A retained HTML template bounds the scope of the select below it.
			return false
		}
		if adjustedElementName.value == "select" {
			if p.stack[i].inputName == "select" {
				p.closeStackFromInputIndex(i)
				p.lastInputSelectRetired = true
			} else {
				p.retireOutputSuffixKeepingLogical(i)
			}
			return true
		}
	}
	return false
}

// retireOutputTableForForm closes an output table while preserving its logical
// descendants.
func (p *sanitizerPolicy) retireOutputTableForForm(allowInputTable bool) bool {
	n := len(p.stack)
	tableInputIndex := -1
	for i := n - 1; i >= 0; i-- {
		adjustedElementName := p.stack[i].outputName
		if adjustedElementName.present && adjustedElementName.value == "table" {
			if !allowInputTable && p.stack[i].inputName == "table" {
				return false
			}
			tableInputIndex = i
			break
		}
		if adjustedElementName.present &&
			!p.outputElementInForeignContent.get(i) &&
			(adjustedElementName.value == "caption" ||
				adjustedElementName.value == "select" ||
				adjustedElementName.value == "td" ||
				adjustedElementName.value == "template" ||
				adjustedElementName.value == "th") {
			return false
		}
	}
	if tableInputIndex < 0 {
		return false
	}
	var logicalDescendants []string
	var descendantSuppression []bool
	for i := tableInputIndex + 1; i < n; i++ {
		logicalDescendants = append(logicalDescendants, p.stack[i].inputName)
		descendantSuppression = append(descendantSuppression,
			p.suppressionAfterOpen(i, n))
	}
	if p.stack[tableInputIndex].inputName == "table" {
		p.retireInputTableAtIndex(tableInputIndex)
	} else {
		p.closeStackFromInputIndex(tableInputIndex)
	}
	for i := 0; i < len(logicalDescendants); i++ {
		p.deferOpenTag(logicalDescendants[i])
		p.suppressOutputAndContent = descendantSuppression[i]
		if p.suppressOutputAndContent {
			p.skipText = true
		}
	}
	return true
}

// retireInputTableAtIndex closes an input table's output while keeping a dropped
// logical entry.
func (p *sanitizerPolicy) retireInputTableAtIndex(tableInputIndex int) {
	n := len(p.stack)
	tableDepth := tableInputIndex
	descendantDepth := tableDepth + 1
	hasDescendant := tableInputIndex+1 < n
	// The table's output closes here and its entry stays as a dropped element,
	// so text that then arrives inside that entry lands beside the table in the
	// output.  The gate in force before the table decides, as for any dropped
	// element.  The table's own gate, which never admits text, silently deleted
	// that text.
	tableSkipText := p.skipTextBeforeOpen.get(tableDepth) ||
		p.suppressesTextWhenDropped(p.stack[tableInputIndex].inputName)
	var tableSuppressOutputAndContent bool
	if hasDescendant {
		tableSuppressOutputAndContent = p.suppressOutputAndContentBeforeOpen.get(descendantDepth)
	} else {
		tableSuppressOutputAndContent = p.suppressOutputAndContent
	}
	tableInKeptLiteral := hasDescendant && p.inKeptLiteralBeforeOpen.get(descendantDepth)
	tableInKeptCdata := hasDescendant && p.inKeptCdataBeforeOpen.get(descendantDepth)
	tableInForeignContent := hasDescendant && p.inForeignContentBeforeOpen.get(descendantDepth)
	tableKeptCdataName := noneOpt()
	if hasDescendant && p.keptCdataNameBeforeOpen[descendantDepth].present {
		tableKeptCdataName = p.keptCdataNameBeforeOpen[descendantDepth]
	}
	for j := n - 1; j >= tableInputIndex; j-- {
		if p.stack[j].outputName.present {
			p.closeOutputElement(p.stack[j].outputName.value, j)
		}
	}
	p.stack = p.stack[:tableInputIndex+1]
	p.stack[tableInputIndex].outputName = noneOpt()
	p.forgetIndexedOutputEntriesFrom(tableInputIndex + 1)
	p.outputElementInForeignContent.clearRange(tableDepth, n)
	p.skipText = tableSkipText
	p.suppressOutputAndContent = tableSuppressOutputAndContent
	if p.suppressOutputAndContent {
		p.skipText = true
	}
	p.suppressOutputAndContentBeforeOpen.clearRange(descendantDepth, n)
	p.inKeptLiteralElement = tableInKeptLiteral
	p.inKeptLiteralBeforeOpen.clearRange(descendantDepth, n)
	p.inKeptCdataElement = tableInKeptCdata
	p.inForeignContent = tableInForeignContent
	p.keptCdataElementName = tableKeptCdataName
	p.outputContainer = p.outputContainerBeforeOpen[tableDepth]
	p.outputContainerBeforeOpen = p.outputContainerBeforeOpen[:descendantDepth]
	p.keptCdataNameBeforeOpen = p.keptCdataNameBeforeOpen[:descendantDepth]
}

// prepareForFormStart prepares the next form open and reports whether it will
// emit an HTML form.  The following open call consumes the prepared policy
// result.
func (p *sanitizerPolicy) prepareForFormStart(attrs []string) bool {
	p.prepareForStartTag("form", attrs)
	return p.preparedFormStartWillEmitAsHTML()
}

// isInKeptLiteralElement is true while an emitted literal-output element
// suppresses nested starts.
func (p *sanitizerPolicy) isInKeptLiteralElement() bool {
	return p.inKeptLiteralElement
}

// preparedFormStartWillEmitAsHTML reports whether the prepared form would be an
// HTML form outside a template.
func (p *sanitizerPolicy) preparedFormStartWillEmitAsHTML() bool {
	return p.prepareAdjustedElementName.present &&
		p.prepareAdjustedElementName.value == "form" &&
		!p.prepareSkippedAsAttributeless &&
		!p.outputForeignContent.startTagUsesForeignContentRules(
			p.prepareAdjustedElementName.value, p.prepareElementAttrs) &&
		!p.hasOpenOutputTemplateBelow(len(p.stack))
}

// prepareForStartTag prepares any start tag and returns the output name, if
// emitted.
func (p *sanitizerPolicy) prepareForStartTag(elementName string, attrs []string) (string, bool) {
	p.lastOutputSelectRetired = false
	p.lastInputSelectRetired = false
	if p.prepareElementName.present {
		panic("A start tag is already prepared")
	}
	policies := p.elAndAttrPolicies[elementName]
	adjustedElementName, emitted, adjustedAttrs := p.applyPolicies(elementName, attrs, policies)
	skippedAsAttributeless := emitted && len(adjustedAttrs) == 0 &&
		policies.htmlTagSkipType.skipAvailability()
	p.prepareElementName = someOpt(elementName)
	p.prepareElementAttrs = adjustedAttrs
	p.preparePolicies = policies
	if emitted {
		p.prepareAdjustedElementName = someOpt(adjustedElementName)
	} else {
		p.prepareAdjustedElementName = noneOpt()
	}
	p.prepareSkippedAsAttributeless = skippedAsAttributeless
	if skippedAsAttributeless {
		return "", false
	}
	return adjustedElementName, emitted
}

// discardPreparedFormStart discards a prepared form result when the output
// ignores its start.
func (p *sanitizerPolicy) discardPreparedFormStart() {
	p.clearPreparedFormStart()
}

// clearFormPointerWithBalancedPair clears an output form pointer while table
// scope keeps its form element on the browser's stack, using a balanced pair
// whose start is ignored.
func (p *sanitizerPolicy) clearFormPointerWithBalancedPair() bool {
	if !p.outputForeignContent.formElementPointerIsSet() ||
		p.hasOpenOutputTemplateBelow(len(p.stack)) ||
		!p.outputFormIsBlockedByTableScope() {
		return false
	}
	noAttrs := []string{}
	// The start is ignored because the pointer is set.  Its matching end tag
	// clears that pointer without removing the form below the table from the
	// browser's stack.  Sending both events keeps arbitrary output receivers
	// balanced, and no new DOM element is created.
	p.processOutputStartTag("form", noAttrs, false)
	p.out.openTag("form", noAttrs)
	p.processOutputEndTag("form")
	p.out.closeTag("form")
	p.outputForeignContent.clearFormElementPointer()
	return true
}

func (p *sanitizerPolicy) isOutputInForeignContent() bool {
	return p.outputForeignContent.isInForeignContent()
}

func (p *sanitizerPolicy) outputForeignContentRootName() (string, bool) {
	return p.outputForeignContent.outermostForeignElementName(), true
}

// outputStartTagUsesForeignContentRules reports whether a start tag the input
// would place in foreign content is one the output also places there.
func (p *sanitizerPolicy) outputStartTagUsesForeignContentRules(
	elementName string, attrs []string) bool {
	return p.outputForeignContent.startTagUsesForeignContentRules(elementName, attrs)
}

// outputTemplateStartTagUsesForeignContentRules reports whether this start
// would be foreign in retained HTML template contents.
func (p *sanitizerPolicy) outputTemplateStartTagUsesForeignContentRules(
	elementName string, attrs []string) bool {
	context := p.currentOutputTemplateForeignContent()
	return context != nil &&
		context.startTagUsesForeignContentRules(elementName, attrs)
}

func (p *sanitizerPolicy) currentOutputTemplateForeignContent() *foreignContentContext {
	n := len(p.outputTemplateForeignContents)
	if n == 0 {
		return nil
	}
	return &p.outputTemplateForeignContents[n-1]
}

// opensHTMLOutputTemplate reports whether a retained input template starts an
// actual HTML template.
func (p *sanitizerPolicy) opensHTMLOutputTemplate(
	inputElementName, adjustedElementName string, attrs []string) bool {
	if inputElementName != "template" || adjustedElementName != "template" {
		return false
	}
	templateContext := p.currentOutputTemplateForeignContent()
	parent := p.outputForeignContent
	if templateContext != nil {
		parent = *templateContext
	}
	return !parent.startTagUsesForeignContentRules(adjustedElementName, attrs)
}

func (p *sanitizerPolicy) processOutputStartTag(
	elementName string, attrs []string, selfClosing bool) {
	p.outputForeignContent.processStartTag(elementName, attrs, selfClosing)
	if templateContext := p.currentOutputTemplateForeignContent(); templateContext != nil {
		templateContext.processStartTag(elementName, attrs, selfClosing)
	}
}

func (p *sanitizerPolicy) processOutputEndTag(elementName string) {
	p.outputForeignContent.processEndTag(elementName)
	if templateContext := p.currentOutputTemplateForeignContent(); templateContext != nil {
		templateContext.processEndTag(elementName)
	}
}

func (p *sanitizerPolicy) pushOutputTemplateForeignContent() {
	p.outputTemplateForeignContents = append(p.outputTemplateForeignContents,
		newForeignContentContext())
	p.outputTemplateForeignContentDepths.add(p.openOutputDepth)
}

func (p *sanitizerPolicy) closesActiveHTMLOutputTemplate(
	adjustedElementName string, elementIsForeign bool) bool {
	return adjustedElementName == "template" && !elementIsForeign &&
		!p.outputTemplateForeignContentDepths.isEmpty() &&
		p.outputTemplateForeignContentDepths.getLast() == p.openOutputDepth
}

func (p *sanitizerPolicy) popOutputTemplateForeignContent() {
	n := len(p.outputTemplateForeignContents)
	p.outputTemplateForeignContents = p.outputTemplateForeignContents[:n-1]
	p.outputTemplateForeignContentDepths.removeLast()
}

// outputStartTagUsesHTMLIntegrationPointRules reports whether an HTML start is
// handled at a foreign integration point.
func (p *sanitizerPolicy) outputStartTagUsesHtmlIntegrationPointRules(
	elementName string, attrs []string) bool {
	return p.outputForeignContent.isInForeignContent() &&
		!p.outputForeignContent.startTagUsesForeignContentRules(elementName, attrs) &&
		p.outputForeignContent.foreignElementsPoppedByStartTag(elementName, attrs) == 0
}

func (p *sanitizerPolicy) text(textChunk string) {
	if !p.skipText && !p.suppressOutputAndContent {
		// The renderer emits the text of a kept literal-content element as it is,
		// so a tag in it would reach the browser as written.  stripTags says why
		// none may.
		if p.inKeptCdataElement && textChunk != "" {
			if !p.keptCdataElementName.present {
				panic("Missing literal-content element")
			}
			elementName := p.keptCdataElementName.value
			var filtered string
			if strings.IndexByte(textChunk, '<') < 0 {
				filtered = textChunk
			} else {
				filtered = p.stripTags(textChunk, elementName)
			}
			p.rememberLiteralTextTail(filtered)
			p.out.text(filtered)
		} else {
			p.out.text(textChunk)
		}
	}
}

// stripTags removes every tag from a chunk of the text of a kept
// literal-content element such as style, script or iframe.
//
// A browser reads such text literally, so a tag in it is at best noise.  It is
// also where the sanitizer and a browser can disagree about which element the
// text is in: a browser with scripting on reads noscript as raw text up to the
// first </noscript>, and reads noframes and noembed that way always, while the
// sanitizer treats all three as ordinary containers.  A </noscript> inside a
// style nested in a noscript therefore ends the noscript for the browser, and
// whatever follows is parsed as markup (CVE-2025-66021).  So no end tag may
// survive, whatever element it names, and no start tag is re-emitted: an
// allowed element's start tag used to be copied through with its attributes
// unvetted, which put an event handler after the breakout.
//
// A tag is <, optional whitespace, an optional /, and a well-formed name: an
// ASCII letter and then letters, digits, -, _, : or . up to whitespace, a / or
// the >.  A < that opens no tag is text and stays, and the scan resumes right
// after it rather than at the next >, which may belong to a tag inside the
// span, as in < </noscript>.  Anything a browser would only read as a tag in a
// markup context, such as the < b) { x(); } if (c > in ordinary script text,
// therefore stays: the text reaches a browser inside an element whose content
// it reads literally, and the cases where it might not are closed elsewhere --
// an end tag that would break out of a raw-text element has a well-formed name
// and goes, the renderer refuses content holding one anyway, text in a literal
// element under a select is dropped by the tag balancer (CVE-2021-42575), and
// in foreign content, where a browser parses everything as markup, the renderer
// escapes the text instead of emitting it as written.
//
// A start tag goes together with everything up to its matching end tag when
// this chunk has one, so that <script>alert(1)</script> inside a style block
// goes entirely; a start tag with no matching end tag goes alone and the text
// after it stays.  A < left at the end of the output when a tag is dropped goes
// with the tag, since it would otherwise meet whatever follows the tag, as
// <<b>/noscript> would otherwise yield </noscript>.  Removing a tag also must
// not splice a <!-- or --> together out of the text on either side, nor take
// one away, since the renderer refuses the whole content of an element whose
// comments are unbalanced: a space goes in where a join would make one, and a
// start tag that would take one along with its content is dropped on its own
// instead.
//
// Text arrives in chunks whose boundaries fall anywhere, so each chunk has to
// be safe on its own.  A < with no > after it in the chunk therefore goes,
// unless HTML whitespace follows it: a later chunk could otherwise complete it
// into an end tag, or into a start tag that the element's own end tag then
// closes for a browser already reading markup, whereas no browser state starts
// a tag at < followed by whitespace.
//
// Each exact range removed is also sent to the dropped text listener.
func (p *sanitizerPolicy) stripTags(text, elementName string) string {
	length := len(text)
	var result []byte
	if p.unmatchedStarts == nil {
		p.unmatchedStarts = make([]int, maxUnmatchedStarts*startTagFields)
	}
	starts := p.unmatchedStarts
	// How much of starts holds unmatched start tags, innermost last.
	nStarts := 0
	// Where the last comment delimiter in result ends, or 0 for none, so that a
	// start tag that would take one with its content can be spotted.
	lastDelimiterEnd := 0
	// Text before this has been appended to result or dropped.
	pos := 0
	// Where the text appended since the last removal began, in the chunk and in
	// result, so that a '<' the removal leaves at the end of result can be
	// reported under the range it came from.  Nothing before it can end in one,
	// since every removal takes the one it would have left.
	runInputStart, runResultStart := 0, 0
	// Where dropTagStartsLeftAtTheEnd last left off.
	tagStartsCheckedTo := 0
	i := 0
	for i < length {
		tagStart := strings.IndexByte(text[i:], '<')
		if tagStart < 0 {
			break
		}
		tagStart += i
		nameStart := skipBeforeTagName(text, tagStart+1, length)
		isEndTag := nameStart < length && text[nameStart] == '/'
		if isEndTag {
			nameStart = skipBeforeTagName(text, nameStart+1, length)
		}
		nameEnd := p.tagNameEnd(text, nameStart, length)
		if nameEnd < 0 {
			// Not a tag: "<!-- -->", "</>", "<3", "< b) {" and the like.  The
			// '<' is text, and the scan resumes right after it: a '>' later in
			// the chunk may end a tag that starts inside the span, as in
			// "< </noscript>".  The name is read before any '>' is looked for, so
			// that a chunk where no '<' opens a tag costs one pass over it and
			// not one pass for each '<'.
			i = tagStart + 1
			continue
		}
		tagEnd := -1
		if nameEnd < length && text[nameEnd] == '>' {
			tagEnd = nameEnd
		} else {
			tagEnd = strings.IndexByte(text[nameEnd:], '>')
			if tagEnd >= 0 {
				tagEnd += nameEnd
			}
		}
		if tagEnd < 0 {
			break // No '<' from here on starts a tag.
		}
		// The text before the tag survives.
		if pos < tagStart {
			delimiterEnd := lastCommentDelimiterEnd(text, pos, tagStart)
			runInputStart = pos
			runResultStart = len(result)
			result = append(result, text[pos:tagStart]...)
			if delimiterEnd >= 0 {
				lastDelimiterEnd = len(result) - (tagStart - delimiterEnd)
			}
		}
		dropStart := tagStart
		// Any '<'s that the dropped tag followed would meet what follows the
		// tag.  Take the whole adjacent run, lest "<<<b>img" become "<img".
		last := len(result) - 1
		for last >= 0 && result[last] == '<' {
			result = result[:last]
			dropStart--
			last--
		}
		// Before the output is noted for an end tag to come back to, so that what
		// it comes back to is output this has already been over.
		result, tagStartsCheckedTo = p.dropTagStartsLeftAtTheEnd(
			result, tagStartsCheckedTo, runInputStart, runResultStart)
		matched := -1
		if isEndTag {
			matched = indexOfUnmatchedStart(text, starts, nStarts, nameStart, nameEnd)
		}
		if matched >= 0 && lastDelimiterEnd <= starts[matched+startTagResultLen] {
			// The start tag's content goes with it, and so do the start tags
			// inside, which the text that went took with it.
			result = result[:starts[matched+startTagResultLen]]
			dropStart = starts[matched+startTagStart]
			nStarts = matched
			tagStartsCheckedTo = minInt(tagStartsCheckedTo, len(result))
		} else if !isEndTag && nStarts+startTagFields <= len(starts) {
			starts[nStarts+startTagStart] = dropStart
			starts[nStarts+startTagNameStart] = nameStart
			starts[nStarts+startTagNameEnd] = nameEnd
			starts[nStarts+startTagResultLen] = len(result)
			nStarts += startTagFields
		}
		pos = tagEnd + 1
		i = pos
		p.recordDroppedRange(dropStart, pos)
		result = p.appendSpaceIfJoinWouldMakeCommentDelimiter(result, text, pos)
	}
	// The rest holds no tag.  A '<' in it stays if a '>' follows it in this
	// chunk, since it opened no tag and nothing after it can change that, or if
	// HTML whitespace follows it, which starts no tag in any browser state.
	// Otherwise it is left dangling, and a later chunk could complete it, so it
	// goes.
	lastGt := strings.LastIndexByte(text, '>')
	if pos < length {
		runInputStart = pos
		runResultStart = len(result)
	}
	for c := pos; c < length; c++ {
		ch := text[c]
		if ch != '<' || c < lastGt ||
			(c+1 < length && isHTMLSpace(rune(text[c+1]))) {
			result = append(result, ch)
		} else {
			p.recordDroppedRange(c, c+1)
			result = p.appendSpaceIfJoinWouldMakeCommentDelimiter(result, text, c+1)
			runInputStart = c + 1
			runResultStart = len(result)
		}
	}
	// What the element's own end tag, or a later chunk, would finish into a tag
	// goes too.
	result, _ = p.dropTagStartsLeftAtTheEnd(
		result, tagStartsCheckedTo, runInputStart, runResultStart)
	p.reportDroppedRanges(elementName, text)
	return string(result)
}

// maxUnmatchedStarts is how many unmatched start tags one chunk pairs end tags
// with.  Pairing only keeps a dropped element's content with it, which buys no
// safety, since whatever survives is tag-free text either way, so the
// bookkeeping is bounded rather than growing with a count of tags an attacker
// chooses: the filter's memory stays proportional to its output.  Literal text
// nested deeper than this drops each tag on its own.
const maxUnmatchedStarts = 64

// The fields stripTags keeps for an unmatched start tag.
const (
	startTagStart     = 0
	startTagNameStart = 1
	startTagNameEnd   = 2
	startTagResultLen = 3
	startTagFields    = 4
)

// indexOfUnmatchedStart returns where in starts the innermost unmatched start
// tag whose name is text[nameStart:nameEnd] sits, or -1 if there is none.
// Names are compared where they lie, so that pairing allocates nothing, and
// case-insensitively, as a browser matches an end tag to a start tag.
func indexOfUnmatchedStart(text string, starts []int, nStarts, nameStart, nameEnd int) int {
	nameLen := nameEnd - nameStart
	for k := nStarts - startTagFields; k >= 0; k -= startTagFields {
		start := starts[k+startTagNameStart]
		if starts[k+startTagNameEnd]-start == nameLen &&
			regionMatchesIgnoreCase(text, start, text, nameStart, nameLen) {
			return k
		}
	}
	return -1
}

// skipBeforeTagName skips what can lie between a tag's <, or its /, and its
// name: HTML whitespace, which a browser tolerates in an end tag, and anything
// the renderer elides, which would otherwise hide a name behind a character that
// is not there in the output.
func skipBeforeTagName(text string, start, limit int) int {
	i := start
	for i < limit {
		ch, size := charAt2(text, i)
		if !isHTMLSpace(ch) && !isPossiblyElidedCodeUnit(ch) {
			break
		}
		i += size
	}
	return i
}

// tagNameEnd returns where the tag name starting at nameStart ends, or -1 if
// what is there is not one.  A name is an ASCII letter and then letters,
// digits, -, _, : or ., and it ends at HTML whitespace, a / or a >; running into
// any other character the output keeps, or into the end of the chunk, makes it
// no name.  stripTags says why that is the right line to draw.
//
// A character the renderer elides ends the name instead, since eliding it joins
// the name to what follows: an end tag spelt </noscript, a NUL, > is
// </noscript> by the time it is emitted.
func (p *sanitizerPolicy) tagNameEnd(text string, nameStart, limit int) int {
	if nameStart >= limit {
		return -1
	}
	if !isTagNameStart(text[nameStart]) {
		return -1
	}
	for p := nameStart + 1; p < limit; p++ {
		ch := text[p]
		if isTagNameChar(ch) {
			continue
		}
		if isHTMLSpace(rune(ch)) || ch == '/' || ch == '>' ||
			isPossiblyElidedCodeUnit(rune(ch)) {
			return p
		}
		return -1
	}
	return -1 // The chunk ends inside the name, so no '>' follows it.
}

// isTagNameStart reports whether a tag name can start with ch.
func isTagNameStart(ch byte) bool {
	return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z')
}

// isTagNameChar reports whether a tag name can go on with ch.
func isTagNameChar(ch byte) bool {
	return isTagNameStart(ch) || ('0' <= ch && ch <= '9') ||
		ch == '-' || ch == '_' || ch == ':' || ch == '.'
}

// lastCommentDelimiterEnd returns where the last <!-- or --> that ends at or
// before end and lies after start ends, or -1 if there is none.
func lastCommentDelimiterEnd(text string, start, end int) int {
	for i := end - 1; i > start; i-- {
		if text[i] == '-' && text[i-1] == '-' {
			if i+1 < end && text[i+1] == '>' {
				return i + 2
			}
			if i-3 >= start && text[i-2] == '!' && text[i-3] == '<' {
				return i + 1
			}
		}
	}
	return -1
}

// nothingChar stands for a character that is not there, the end of the run.
const nothingChar = 0

// isTagRunChar reports whether ch can be part of a tag that the output ends
// inside.
func isTagRunChar(ch byte) bool {
	return ch == '<' || ch == '/' || isTagNameChar(ch)
}

// startsTagName reports whether a '<' at the end of the output, followed by
// after and afterThat, starts a tag name.
func startsTagName(after, afterThat byte) bool {
	if after == nothingChar {
		return true
	}
	if after == '/' {
		return afterThat == nothingChar || isTagNameStart(afterThat)
	}
	return isTagNameStart(after)
}

// dropTagStartsLeftAtTheEnd removes the start tags that the text at the end of
// the chunk would finish into a tag: a start tag that the element's own end tag,
// or a later chunk, would close for a browser already reading markup, and a '<'
// that a later chunk could complete into one.  It returns where it left off, so
// a later call can resume without rescanning what it has been over.
func (p *sanitizerPolicy) dropTagStartsLeftAtTheEnd(
	result []byte, from, runInputStart, runResultStart int) ([]byte, int) {
	limit := maxInt(from, runResultStart)
	regionStart := len(result)
	for regionStart > limit && isTagRunChar(result[regionStart-1]) {
		regionStart--
	}
	// What survives is written to the right of a cursor as the run is read, so
	// that the run is rewritten once rather than closed up around each '<'.
	w := len(result)
	var after, afterThat byte = nothingChar, nothingChar
	for r := len(result) - 1; r >= regionStart; r-- {
		ch := result[r]
		if ch == '<' && startsTagName(after, afterThat) {
			lessThan := runInputStart + (r - runResultStart)
			p.recordDroppedRange(lessThan, lessThan+1)
		} else {
			w--
			result[w] = ch
			afterThat = after
			after = ch
		}
	}
	result = result[:regionStart]
	return result, regionStart
}

// appendSpaceIfJoinWouldMakeCommentDelimiter appends a space to result if the
// text from pos on would otherwise join what a removed range left before it into
// a <!-- or -->.  The renderer refuses the whole content of a literal element
// whose comment delimiters do not balance, so removing a tag must not make one.
// What comes before may be in an earlier chunk and what follows may be in a
// later one, and an unseen character is taken to be the worst one.
func (p *sanitizerPolicy) appendSpaceIfJoinWouldMakeCommentDelimiter(
	result []byte, text string, pos int) []byte {
	// unseenChar stands for a character in another chunk, which may be any
	// character, so it is taken to be whichever character would make the join.
	var is0, is1 byte = unseenByte, unseenByte
	if pos < len(text) {
		is0 = text[pos]
	}
	if pos+1 < len(text) {
		is1 = text[pos+1]
	}
	matches := func(got, want byte) bool { return got == unseenByte || got == want }
	joins :=
		// "-->" split by the join, as "--" + ">" or as "-" + "->".
		(p.endsWith(result, "--") && matches(is0, '>')) ||
			(p.endsWith(result, "-") && matches(is0, '-') && matches(is1, '>')) ||
			// "<!--" the same way.  The third split, after the '<', cannot happen:
			// a '<' left before a removed range goes with it.
			(p.endsWith(result, "<!") && matches(is0, '-') && matches(is1, '-')) ||
			(p.endsWith(result, "<!-") && matches(is0, '-'))
	if joins {
		result = append(result, ' ')
	}
	return result
}

// unseenByte stands for a character in another chunk, which may be any
// character.
const unseenByte = 0

// endsWith reports whether the text emitted for this literal-content element so
// far ends with suffix, looking into literalTextTail for what an earlier chunk
// emitted.
func (p *sanitizerPolicy) endsWith(result []byte, suffix string) bool {
	resultLen := len(result)
	for k, n := 0, len(suffix); k < n; k++ {
		want := suffix[n-1-k]
		var got byte
		if k < resultLen {
			got = result[resultLen-1-k]
		} else {
			t := len(p.literalTextTail) - (k - resultLen) - 1
			if t < 0 {
				return false
			}
			got = p.literalTextTail[t]
		}
		if got != want {
			return false
		}
	}
	return true
}

// literalTextTailLength is how much of the last chunk literalTextTail keeps.
const literalTextTailLength = 8

// rememberLiteralTextTail keeps the end of a chunk for endsWith to look back
// into.
func (p *sanitizerPolicy) rememberLiteralTextTail(emitted string) {
	n := len(emitted)
	if n >= literalTextTailLength {
		p.literalTextTail = emitted[n-literalTextTailLength:]
	} else {
		tail := p.literalTextTail
		if len(tail)+n > literalTextTailLength {
			tail = tail[len(tail)+n-literalTextTailLength:]
		}
		p.literalTextTail = tail + emitted
	}
}

// recordDroppedRange records a range of the chunk that was dropped.
func (p *sanitizerPolicy) recordDroppedRange(start, end int) {
	if p.droppedTextListener == nil {
		return
	}
	n := len(p.droppedRanges)
	// A range that covers ones already recorded replaces them: the text they
	// held went with it.
	for n >= 2 && p.droppedRanges[n-2] >= start && p.droppedRanges[n-1] <= end {
		n -= 2
	}
	p.droppedRanges = append(p.droppedRanges[:n], start, end)
}

// reportDroppedRanges reports the ranges removed from one chunk, in the order
// they lay.
func (p *sanitizerPolicy) reportDroppedRanges(elementName, text string) {
	n := len(p.droppedRanges)
	p.droppedRanges = p.droppedRanges[:0]
	// A '<' that a removal left able to open a tag is found after the text that
	// follows it has been looked at, so the ranges can be a little out of order.
	// Insertion sort, since they almost always are in it.
	for k := 2; k < n; k += 2 {
		start, end := p.droppedRanges[k], p.droppedRanges[k+1]
		j := k
		for j > 0 && p.droppedRanges[j-2] > start {
			p.droppedRanges[j] = p.droppedRanges[j-2]
			p.droppedRanges[j+1] = p.droppedRanges[j-1]
			j -= 2
		}
		p.droppedRanges[j] = start
		p.droppedRanges[j+1] = end
	}
	for k := 0; k < n; k += 2 {
		p.droppedTextListener.droppedText(
			elementName, text[p.droppedRanges[k]:p.droppedRanges[k+1]])
	}
	p.droppedRanges = p.droppedRanges[:0]
}

// isLiteralContentElement reports whether the text of an element kept as
// adjustedElementName reaches a browser as written, so that a tag in it would be
// a tag to the browser and stripTags has to run over it.
//
// The renderer escapes the text of the elements it renames -- xmp, listing and
// plaintext become pre -- and escapes the content of every element inside svg or
// math, which a browser parses as markup.  Where the output is one of those
// renderers the filter follows it exactly, so that nothing is stripped from text
// the renderer escapes anyway.  Any other event receiver may write the text as it
// stands, under the name the policy gives it, so for those every element whose
// content the lexer read as raw text is filtered, wherever it sits.
func (p *sanitizerPolicy) isLiteralContentElement(adjustedElementName string) bool {
	if p.outIsLibraryRenderer {
		return emitsContentLiterally(safeName(adjustedElementName), p.inForeignContent)
	}
	return emitsContentLiterally(adjustedElementName, false)
}

// holdsTextAsForeignElement reports whether an element that the output parser
// inserts as SVG or MathML holds text although its HTML namesake does not by
// default.  A tbody there is not a table part whose text a browser
// foster-parents out but an ordinary foreign element with a text child, so its
// text stays unless the author disallowed text in that name.  Without this, the
// text inside such an element under a list was kept only because the list item
// the balancer implied for it, which a browser never creates, was the container
// judged (#492).  A name a browser reads literally in HTML, such as style, is
// not relaxed: its text is a stylesheet or script wherever it is written, and
// needs allowTextIn on that name.  Inside retained HTML template contents the
// template's own context answers, as it does for every other output namespace
// decision here.
func (p *sanitizerPolicy) holdsTextAsForeignElement(elementName string, attrs []string) bool {
	if emitsContentLiterally(elementName, false) {
		return false
	}
	context := p.outputForeignContent
	if templateContext := p.currentOutputTemplateForeignContent(); templateContext != nil {
		context = *templateContext
	}
	return context.startTagUsesForeignContentRules(elementName, attrs)
}

// An openTagMode says how a start tag the balancer forwards is serialized.
type openTagMode int

const (
	// openTagNormal serializes the policy's adjusted start tag.
	openTagNormal openTagMode = iota
	// openTagReopenedTable emits a synthetic table only if the policy keeps it
	// as a table.
	openTagReopenedTable
	// openTagSuppress applies element and text policy while deliberately
	// emitting no tag.
	openTagSuppress
	// openTagSuppressInheritTextGate stacks no output element and keeps the
	// current output text gate.
	openTagSuppressInheritTextGate
	// openTagSuppressSubtree applies policy while deliberately emitting neither
	// tag nor contents.
	openTagSuppressSubtree
	// openTagEmitSuppressSubtree emits a kept start while suppressing
	// everything through its end.
	openTagEmitSuppressSubtree
	// openTagInheritTextGate emits a table part while retaining the enclosing
	// output text gate.
	openTagInheritTextGate
)

// modeEmitsOutput reports whether this mode may serialize the adjusted start
// tag.
func modeEmitsOutput(mode openTagMode) bool {
	return mode == openTagNormal || mode == openTagEmitSuppressSubtree ||
		mode == openTagInheritTextGate
}

// isHTMLTablePart reports whether HTML tree construction gives this local name
// table semantics.
func isHTMLTablePart(elementName string) bool {
	htmlName := toLower(elementName)
	switch htmlName {
	case "caption", "col", "colgroup", "table", "tbody", "td", "tfoot", "th",
		"thead", "tr":
		return true
	}
	return false
}

func (p *sanitizerPolicy) openTag(elementName string, attrs []string) {
	p.openTagMode(elementName, attrs, openTagNormal)
}

func (p *sanitizerPolicy) openTagWithoutOutput(elementName string, attrs []string) {
	p.openTagMode(elementName, attrs, openTagSuppress)
}

func (p *sanitizerPolicy) openTagWithoutOutputWithInheritedTextGate(
	elementName string, attrs []string) {
	p.openTagMode(elementName, attrs, openTagSuppressInheritTextGate)
}

func (p *sanitizerPolicy) openTagWithoutOutputOrContent(elementName string, attrs []string) {
	p.openTagMode(elementName, attrs, openTagSuppressSubtree)
}

func (p *sanitizerPolicy) openTagWithSuppressedContent(elementName string, attrs []string) {
	p.openTagMode(elementName, attrs, openTagEmitSuppressSubtree)
}

func (p *sanitizerPolicy) openTablePartWithInheritedTextGate(
	elementName string, attrs []string) {
	p.openTagMode(elementName, attrs, openTagInheritTextGate)
}

func (p *sanitizerPolicy) isSuppressingOutputAndContent() bool {
	return p.suppressOutputAndContent
}

func (p *sanitizerPolicy) isSuppressingText() bool {
	return p.skipText
}

func (p *sanitizerPolicy) openReopenedTable(attrs []string) {
	p.openTagMode("table", attrs, openTagReopenedTable)
}

func (p *sanitizerPolicy) reopenedTableWasRenamed() bool {
	return p.renamedReopenedTable
}

// openTagMode applies the policy to a start tag and serializes the result as
// the mode says.
func (p *sanitizerPolicy) openTagMode(elementName string, attrs []string, mode openTagMode) {
	// The balancer prepares a start tag and then forwards the same tag, so a
	// prepared start is recognised by its element name: every path the balancer
	// takes either forwards the same tag or discards the prepared result before
	// forwarding another.
	usesPreparedStart := mode != openTagReopenedTable &&
		p.prepareElementName.present && elementName == p.prepareElementName.value
	// The balancer prepares a start tag and then forwards the same tag, carrying
	// the attribute list the policy's preparation already filtered, so the
	// prepared list is the one to emit.
	if usesPreparedStart {
		attrs = p.prepareElementAttrs
	}
	p.lastOutputElementName = noneOpt()
	p.lastOutputUsedForeignRules = false
	if !usesPreparedStart {
		p.lastOutputSelectRetired = false
		p.lastInputSelectRetired = false
	}
	p.renamedReopenedTable = false
	if p.inKeptLiteralElement {
		p.skippedLastTag = false
		if usesPreparedStart {
			p.clearPreparedFormStart()
		}
		p.deferOpenTag(elementName)
		return
	}
	var policies *elementAndAttributePolicies
	var adjustedElementName optString
	if usesPreparedStart {
		policies = p.preparePolicies
		adjustedElementName = p.prepareAdjustedElementName
		p.skippedLastTag = p.prepareSkippedAsAttributeless
		p.clearPreparedFormStart()
	} else {
		policies = p.elAndAttrPolicies[elementName]
		var emitted bool
		var adjusted string
		adjusted, emitted, attrs = p.applyPolicies(elementName, attrs, policies)
		if emitted {
			adjustedElementName = someOpt(adjusted)
		} else {
			adjustedElementName = noneOpt()
		}
		p.skippedLastTag = false
	}
	p.renamedReopenedTable = mode == openTagReopenedTable &&
		adjustedElementName.present && adjustedElementName.value != "table"
	if p.suppressOutputAndContent || mode == openTagSuppressSubtree {
		if !isVoidElement(elementName) {
			p.push(elementName, noneOpt())
			p.suppressOutputAndContent = true
			p.skipText = true
		}
		return
	}
	if adjustedElementName.present {
		if !p.skippedLastTag &&
			!(len(attrs) == 0 && policies.htmlTagSkipType.skipAvailability()) {
			inheritedTextGate := p.skipText
			ignoreNestedSelect := modeEmitsOutput(mode) &&
				p.prepareForSelectExit(adjustedElementName.value)
			inheritRetiredSelectTextGate := p.lastInputSelectRetired && p.skipText
			if ignoreNestedSelect {
				// The browser ignores an actual nested select start after it pops
				// the outer select.  A differently named input element mapped to
				// select still needs a logical entry for its own end tag.
				if elementName != "select" {
					p.deferOpenTag(elementName)
				}
				return
			}
			if mode == openTagNormal &&
				p.outputFormStartWouldBeIgnored(adjustedElementName.value, attrs) {
				// An element policy can introduce a form where the input parser
				// has no form start to ignore.  Do not serialize a start/end pair
				// that a browser would instead interpret as an ignored start
				// followed by an end that clears the existing pointer.
				p.deferOpenTag(elementName)
				return
			}
			if mode == openTagReopenedTable && adjustedElementName.value == "table" &&
				!p.outputForeignContent.startTagUsesForeignContentRules(
					adjustedElementName.value, attrs) &&
				!(p.inForeignContent && !p.outputForeignContent.isInForeignContent()) {
				p.prepareOutputForHtmlStart(adjustedElementName.value, attrs)
			}
			if mode == openTagNormal || mode == openTagEmitSuppressSubtree ||
				mode == openTagInheritTextGate ||
				(mode == openTagReopenedTable && adjustedElementName.value == "table") {
				p.writeOpenTag(policies, adjustedElementName.value, attrs)
				if inheritRetiredSelectTextGate {
					p.skipText = true
				}
				if mode == openTagInheritTextGate &&
					isHTMLTablePart(adjustedElementName.value) &&
					!p.lastOutputUsedForeignRules &&
					!isVoidElement(elementName) {
					// Outside a physical table a browser ignores these start
					// tags, so their ordinary structural text rules do not create
					// containers.  Carry the gate from where their text lands,
					// while retaining an explicit rule on the author's current
					// input name.
					p.skipText = inheritedTextGate ||
						p.disallowedTextContainers[elementName]
				}
				if mode == openTagEmitSuppressSubtree {
					p.suppressOutputAndContent = true
					p.skipText = true
				}
			} else if !isVoidElement(elementName) {
				p.push(elementName, noneOpt())
				if mode != openTagSuppressInheritTextGate {
					p.skipText = p.disallowedTextContainers[elementName] ||
						(!p.allowedTextContainers[elementName] &&
							!p.holdsTextAsForeignElement(elementName, attrs)) ||
						// No tag is written for this element, so its text lands in
						// the nearest emitted element.  Text the policy disallows
						// there stays out: judging only by this element's gate let
						// a suppressed cell admit text into a form the policy
						// disallows text in, which the next pass then removed.
						(p.outputContainer.present &&
							p.disallowedTextContainers[p.outputContainer.value]) ||
						// An emitted HTML breakout can leave the renderer's lexical
						// SVG/Math nesting open after the browser context has left
						// it.  Text from a suppressed table part cannot be placed
						// safely in that stale lexical context, so fail closed for
						// that text.  Inside an integration point the foreign root
						// is still on the browser's stack and HTML rules apply to
						// what is inserted there, so the text goes where it would in
						// any HTML container.
						(p.inForeignContent &&
							!p.outputForeignContent.isInForeignContent() &&
							p.outputForeignContent.outermostForeignElementName() == "")
				}
			}
			return
		}
		// The element was allowed; it goes only because no attribute survived.
		p.skippedLastTag = true
	}
	p.deferOpenTag(elementName)
}

// prepareOutputForHtmlStart closes an output container that a browser would
// close before inserting adjustedElementName, while retaining its input names as
// dropped logical entries for later end tags and text-policy state.
func (p *sanitizerPolicy) prepareOutputForHtmlStart(
	adjustedElementName string, attrs []string) {
	foreignElementsToClose :=
		p.outputForeignContent.foreignElementsPoppedByStartTag(adjustedElementName, attrs)
	if foreignElementsToClose != 0 {
		inputIndex := len(p.stack)
		for inputIndex > 0 && foreignElementsToClose != 0 {
			inputIndex--
			if p.stack[inputIndex].outputName.present {
				foreignElementsToClose--
			}
		}
		if foreignElementsToClose == 0 {
			p.retireOutputSuffixKeepingLogical(inputIndex)
		}
	}
	if adjustedElementName == "form" {
		for i := len(p.stack) - 1; i >= 0; i-- {
			if p.outputElementInForeignContent.get(i) {
				continue
			}
			outputName := p.stack[i].outputName
			if !outputName.present {
				continue
			}
			if outputName.value == "p" {
				p.retireOutputSuffixKeepingLogical(i)
				break
			}
			if isButtonScopeBoundary(outputName.value) {
				break
			}
		}
	}
	child := tbMeta.metadata.indexForName(adjustedElementName)
	for {
		parentAdjustedIndex := -1
		for i := len(p.stack) - 1; i >= 0; i-- {
			if p.stack[i].outputName.present {
				parentAdjustedIndex = i
				break
			}
		}
		if parentAdjustedIndex < 0 {
			return
		}
		parentName := p.stack[parentAdjustedIndex].outputName.value
		parent := tbMeta.metadata.indexForName(parentName)
		if tbMeta.metadata.canContain(parent, child) {
			return
		}
		p.retireOutputSuffixKeepingLogical(parentAdjustedIndex)
	}
}

// isButtonScopeBoundary reports whether an HTML element bounds the scope in
// which a paragraph can end.
func isButtonScopeBoundary(name string) bool {
	switch name {
	case "applet", "button", "caption", "html", "marquee", "object", "table",
		"td", "template", "th":
		return true
	}
	return false
}

// retireOutputSuffixKeepingLogical retires an output suffix without consuming
// its logical input entries.
func (p *sanitizerPolicy) retireOutputSuffixKeepingLogical(inputNameIndex int) {
	n := len(p.stack)
	retiredFormOffset := -1
	if p.retiredFormInputIndex >= inputNameIndex {
		retiredFormOffset = p.retiredFormInputIndex - inputNameIndex
	}
	var logicalSuffix []string
	var suffixSuppression []bool
	for i := inputNameIndex; i < n; i++ {
		logicalSuffix = append(logicalSuffix, p.stack[i].inputName)
		suffixSuppression = append(suffixSuppression, p.suppressionAfterOpen(i, n))
		if p.stack[i].outputName.present && p.stack[i].outputName.value == "select" &&
			!p.outputElementInForeignContent.get(i) {
			p.lastOutputSelectRetired = true
		}
	}
	p.closeStackFromInputIndex(inputNameIndex)
	for i := 0; i < len(logicalSuffix); i++ {
		p.deferOpenTag(logicalSuffix[i])
		if i == retiredFormOffset {
			p.retiredFormInputIndex = len(p.stack) - 1
			p.deferRetiredFormToOutputFormatting()
		}
		p.suppressOutputAndContent = suffixSuppression[i]
		if p.suppressOutputAndContent {
			p.skipText = true
		}
	}
}

// suppressionAfterOpen returns the suppression state immediately after the open
// at depth.
func (p *sanitizerPolicy) suppressionAfterOpen(depth, depthCount int) bool {
	if depth+1 < depthCount {
		return p.suppressOutputAndContentBeforeOpen.get(depth + 1)
	}
	return p.suppressOutputAndContent
}

// outputFormStartWouldBeIgnored reports whether the browser would ignore this
// policy-produced form start.
func (p *sanitizerPolicy) outputFormStartWouldBeIgnored(
	adjustedElementName string, attrs []string) bool {
	return adjustedElementName == "form" &&
		p.outputForeignContent.formElementPointerIsSet() &&
		!p.outputForeignContent.startTagUsesForeignContentRules(adjustedElementName, attrs) &&
		!p.hasOpenOutputTemplateBelow(len(p.stack))
}

func (p *sanitizerPolicy) clearPreparedFormStart() {
	p.prepareElementName = noneOpt()
	p.prepareElementAttrs = nil
	p.preparePolicies = nil
	p.prepareAdjustedElementName = noneOpt()
	p.prepareSkippedAsAttributeless = false
}

// prepareForSelectExit prepares an emitted start that changes the HTML
// in-select insertion mode.
func (p *sanitizerPolicy) prepareForSelectExit(adjustedElementName string) bool {
	htmlName := toLower(adjustedElementName)
	exitsSelect := htmlName == "input" || htmlName == "keygen" ||
		htmlName == "select" || htmlName == "textarea"
	if !exitsSelect {
		return false
	}
	// Search the emitted stack for an HTML select instead of trusting the current
	// lexical namespace.  SVG and MathML roots written inside a select are ignored
	// by tree construction, although the lexical tracker enters them, so an input
	// after either root still exits the select.
	p.lastOutputSelectRetired = p.retireOutputSelectForHtmlStart()
	// A select start seen in the in-select insertion mode closes the open select
	// but is not reprocessed, so it produces no element of its own.
	return p.lastOutputSelectRetired && htmlName == "select"
}

// applyPolicies applies the element's attribute policies and its element policy,
// returning the adjusted element name, whether the element was allowed, and the
// attribute list with the rejected attributes removed.
func (p *sanitizerPolicy) applyPolicies(
	elementName string, attrs []string, policies *elementAndAttributePolicies) (
	adjustedName string, allowed bool, adjustedAttrs []string) {
	if policies == nil {
		return "", false, attrs
	}
	kept := attrs[:0:0]
	for i := 0; i+1 < len(attrs); i += 2 {
		name := attrs[i]
		value := attrs[i+1]
		attrPolicy, ok := policies.attrPolicies[name]
		if !ok {
			p.reportDiscardedAttribute(name, value)
			continue
		}
		adjustedValue, ok2 := attrPolicy.Apply(elementName, name, value)
		if !ok2 {
			p.reportDiscardedAttribute(name, value)
			continue
		}
		kept = append(kept, name, adjustedValue)
	}
	attrs = kept

	// Now that we know which attributes are allowed, make sure the names are
	// unique.
	attrs = removeDuplicateAttributes(attrs)

	adjustedElementName, adjustedAttrs, ok := policies.elPolicy.Apply(elementName, attrs)
	if !ok {
		return "", false, attrs
	}
	return canonicalElementName(adjustedElementName), true, adjustedAttrs
}

// reportDiscardedAttribute reports an attribute-policy rejection without
// invoking user code.
func (p *sanitizerPolicy) reportDiscardedAttribute(name, value string) {
	if p.discardedAttributeListener != nil {
		p.discardedAttributeListener.discardedAttribute(name, value)
	}
}

func (p *sanitizerPolicy) closeTag(elementName string) {
	n := len(p.stack)
	for i := n - 1; i >= 0; i-- {
		if elementName == p.stack[i].inputName {
			if p.retiredFormDefersToOutputFormatting &&
				p.retiredFormInputIndex == n-1 && i == p.retiredFormInputIndex-1 &&
				tbMeta.metadata.resumableElement(tbMeta.metadata.indexForName(
					canonicalElementName(elementName))) &&
				p.stack[i+1].outputName.present &&
				tbMeta.metadata.resumableElement(tbMeta.metadata.indexForName(
					p.stack[i+1].outputName.value)) {
				// The serialized formatting element is outside the implied table,
				// but a browser's adoption-agency rules can put its fostered text
				// inside that formatting and its later text directly in the form.
				// Close the output formatting without consuming the logical form,
				// then make the form's own gate current again.
				p.closeRetiredFormTextContext()
				p.closeStackFromInputIndex(i)
				p.openRetiredFormTextContext()
				break
			}
			p.closeStackFromInputIndex(i)
			break
		}
	}
}

// closeStackFromInputIndex closes the output suffix for the exact input-name
// stack entry.
func (p *sanitizerPolicy) closeStackFromInputIndex(inputNameIndex int) {
	n := len(p.stack)
	for j := n - 1; j >= inputNameIndex; j-- {
		if p.stack[j].outputName.present {
			p.closeOutputElement(p.stack[j].outputName.value, j)
		}
	}
	if p.retiredFormInputIndex >= inputNameIndex {
		p.retiredFormInputIndex = -1
		p.retiredFormDefersToOutputFormatting = false
	}
	p.stack = p.stack[:inputNameIndex]
	p.forgetIndexedOutputEntriesFrom(inputNameIndex)
	depth := inputNameIndex
	p.outputElementInForeignContent.clearRange(depth, n)
	p.skipText = p.skipTextBeforeOpen.get(depth)
	p.suppressOutputAndContent = p.suppressOutputAndContentBeforeOpen.get(depth)
	p.suppressOutputAndContentBeforeOpen.clearRange(depth, n)
	p.inKeptLiteralElement = p.inKeptLiteralBeforeOpen.get(depth)
	p.inKeptLiteralBeforeOpen.clearRange(depth, n)
	p.inKeptCdataElement = p.inKeptCdataBeforeOpen.get(depth)
	p.inForeignContent = p.inForeignContentBeforeOpen.get(depth)
	p.keptCdataElementName = p.keptCdataNameBeforeOpen[depth]
	p.outputContainer = p.outputContainerBeforeOpen[depth]
	p.outputContainerBeforeOpen = p.outputContainerBeforeOpen[:depth]
	p.keptCdataNameBeforeOpen = p.keptCdataNameBeforeOpen[:depth]
}

// forgetIndexedOutputEntriesFrom forgets the table- and form-scope entries at or
// above a stack index.
func (p *sanitizerPolicy) forgetIndexedOutputEntriesFrom(fromIndex int) {
	for k := p.tableScopeOutputEntries.size() - 1; k >= 0; k-- {
		if p.tableScopeOutputEntries.get(k) >= fromIndex {
			p.tableScopeOutputEntries.remove(k)
		}
	}
	for k := p.formScopeOutputEntries.size() - 1; k >= 0; k-- {
		if p.formScopeOutputEntries.get(k) >= fromIndex {
			p.formScopeOutputEntries.remove(k)
		}
	}
}

// writeOpenTag writes the policy's adjusted start tag, and records the state the
// output stack and the text gate need.
func (p *sanitizerPolicy) writeOpenTag(
	policies *elementAndAttributePolicies, adjustedElementName string, attrs []string) {
	p.lastOutputElementName = someOpt(adjustedElementName)
	elementName := policies.elementName
	// Whether a close tag will come for this element depends on the name the
	// author wrote, which is the one the lexer and the tag balancer see, not on
	// the name the policy emitted it under.  The stack follows suit, so that
	// every entry on it is one a close tag can pop.
	if isVoidElement(elementName) {
		adjustedIsVoid := isVoidElement(adjustedElementName)
		p.processOutputStartTag(adjustedElementName, attrs, adjustedIsVoid)
		p.lastOutputUsedForeignRules =
			p.outputForeignContent.lastTagUsedForeignContentRules
		p.out.openTag(adjustedElementName, attrs)
		if !adjustedIsVoid {
			// Renamed to an element that needs closing, which nothing upstream
			// will do: closed at once, so it does not swallow what follows.
			if adjustedElementName == "form" &&
				!p.lastOutputUsedForeignRules &&
				!p.hasOpenOutputTemplateBelow(len(p.stack)) {
				p.outputForeignContent.markFormElementPointerSet()
			}
			p.processOutputEndTag(adjustedElementName)
			p.out.closeTag(adjustedElementName)
			if adjustedElementName == "form" &&
				!p.lastOutputUsedForeignRules &&
				!p.hasOpenOutputTemplateBelow(len(p.stack)) {
				p.outputForeignContent.clearFormElementPointer()
			}
		}
		return
	}
	if isVoidElement(adjustedElementName) {
		// Renamed to a void element.  The close tag that comes for the input name
		// has nothing to close in the output, and the text between is not inside
		// the element there, so the gate stays as it was, as after a dropped
		// element.
		p.push(elementName, noneOpt())
		p.skipText = p.skipText || p.suppressesTextWhenDropped(elementName)
		p.processOutputStartTag(adjustedElementName, attrs, true)
		p.lastOutputUsedForeignRules =
			p.outputForeignContent.lastTagUsedForeignContentRules
		p.out.openTag(adjustedElementName, attrs)
		return
	}
	p.push(elementName, someOpt(adjustedElementName))
	// A kept element is the container for the text inside it.  Whether it may hold
	// text was said of the name the author wrote, which is the name the builder's
	// methods take, so that is the name judged.  An element the policy emits under
	// a name a browser reads literally, such as style, is held to the same bar as
	// one written under that name: text in it needs allowTextIn on that name too.
	literal := p.isLiteralContentElement(adjustedElementName)
	p.skipText = p.disallowedTextContainers[elementName] ||
		(!p.allowedTextContainers[elementName] &&
			!p.holdsTextAsForeignElement(adjustedElementName, attrs)) ||
		(literal && !p.allowedTextContainers[adjustedElementName])
	enteringKeptCdata := literal && !p.skipText
	if !p.inKeptCdataElement && enteringKeptCdata {
		p.keptCdataElementName = someOpt(adjustedElementName)
		p.literalTextTail = ""
	}
	p.inKeptLiteralElement = p.inKeptLiteralElement || literal
	p.inKeptCdataElement = p.inKeptCdataElement || enteringKeptCdata
	// Judged before this element is in foreign content itself: a browser parses
	// the content of an svg or math element as markup, but the element's own tag
	// sits in whatever contains it.
	p.inForeignContent = p.inForeignContent ||
		foreignContentRootElementNames[adjustedElementName]
	opensHTMLTemplate := p.opensHTMLOutputTemplate(elementName, adjustedElementName, attrs)
	if opensHTMLTemplate {
		// Preserve the legacy conservative tracker at the template boundary,
		// while freezing any parent template context for later restoration.
		p.outputForeignContent.processStartTag(adjustedElementName, attrs, false)
	} else {
		p.processOutputStartTag(adjustedElementName, attrs, false)
	}
	p.lastOutputUsedForeignRules =
		p.outputForeignContent.lastTagUsedForeignContentRules
	p.outputElementInForeignContent.setBit(len(p.stack)-1,
		p.lastOutputUsedForeignRules)
	if isFormScopeOutputBoundary(adjustedElementName,
		p.lastOutputUsedForeignRules) {
		p.formScopeOutputEntries.add(len(p.stack) - 1)
	}
	p.out.openTag(adjustedElementName, attrs)
	p.openOutputDepth++
	p.outputContainer = someOpt(adjustedElementName)
	if opensHTMLTemplate {
		p.pushOutputTemplateForeignContent()
	}
	if adjustedElementName == "form" &&
		!p.lastOutputUsedForeignRules &&
		!p.hasOpenOutputTemplateBelow(len(p.stack)-1) {
		p.outputForeignContent.markFormElementPointerSet()
	}
}

// closeOutputElement writes an end tag and keeps the modeled output form pointer
// in sync.
func (p *sanitizerPolicy) closeOutputElement(adjustedElementName string, stackIndex int) {
	elementIsForeign := p.outputElementInForeignContent.get(stackIndex)
	closesHTMLTemplate := p.closesActiveHTMLOutputTemplate(adjustedElementName, elementIsForeign)
	if closesHTMLTemplate {
		p.outputForeignContent.processEndTag(adjustedElementName)
	} else {
		p.processOutputEndTag(adjustedElementName)
	}
	p.out.closeTag(adjustedElementName)
	p.openOutputDepth--
	if closesHTMLTemplate {
		p.popOutputTemplateForeignContent()
	}
	if adjustedElementName == "form" && !elementIsForeign &&
		!p.hasOpenOutputTemplateBelow(stackIndex) {
		p.outputForeignContent.clearFormElementPointer()
	}
}

// hasOpenOutputTemplateBelow reports whether an emitted template remains below
// stackIndex.
func (p *sanitizerPolicy) hasOpenOutputTemplateBelow(stackIndex int) bool {
	for i := 0; i < stackIndex; i++ {
		if !p.outputElementInForeignContent.get(i) &&
			p.stack[i].outputName.present && p.stack[i].outputName.value == "template" {
			return true
		}
	}
	return false
}

// outputFormIsBlockedByTableScope reports whether an emitted table keeps the
// output pointer's form out of scope.
func (p *sanitizerPolicy) outputFormIsBlockedByTableScope() bool {
	sawTable := false
	for i := len(p.stack) - 1; i >= 0; i-- {
		if p.outputElementInForeignContent.get(i) {
			continue
		}
		outputName := p.stack[i].outputName
		if !outputName.present {
			continue
		}
		if outputName.value == "table" {
			sawTable = true
		} else if outputName.value == "form" {
			return sawTable
		}
	}
	return false
}

// deferOpenTag pushes an element that produced no output, so that its close tag
// and the text inside it are handled.
func (p *sanitizerPolicy) deferOpenTag(elementName string) {
	if !isVoidElement(elementName) {
		p.push(elementName, noneOpt())
		// A dropped element is not a container in the output, so the gate stays as
		// it was -- unless the element's content must not surface as text.
		p.skipText = p.skipText || p.suppressesTextWhenDropped(elementName)
	}
}

// push pushes an element onto the stack, remembering the gates in effect before
// it so that closeTag can restore them.
func (p *sanitizerPolicy) push(elementName string, adjustedElementName optString) {
	depth := len(p.stack)
	p.skipTextBeforeOpen.setBit(depth, p.skipText)
	p.inKeptLiteralBeforeOpen.setBit(depth, p.inKeptLiteralElement)
	p.suppressOutputAndContentBeforeOpen.setBit(depth, p.suppressOutputAndContent)
	p.inKeptCdataBeforeOpen.setBit(depth, p.inKeptCdataElement)
	p.inForeignContentBeforeOpen.setBit(depth, p.inForeignContent)
	p.keptCdataNameBeforeOpen = append(p.keptCdataNameBeforeOpen, p.keptCdataElementName)
	p.outputContainerBeforeOpen = append(p.outputContainerBeforeOpen, p.outputContainer)
	p.outputElementInForeignContent.clear(depth)
	p.stack = append(p.stack, policyStackEntry{inputName: elementName, outputName: adjustedElementName})
	if adjustedElementName.present && isTableScopeOutputName(adjustedElementName.value) {
		p.tableScopeOutputEntries.add(len(p.stack) - 1)
	}
}

// isTableScopeOutputName returns the output names that
// formStartTagUsesTableRules decides on.
func isTableScopeOutputName(adjustedElementName string) bool {
	switch adjustedElementName {
	case "table", "caption", "select", "td", "template", "th":
		return true
	}
	return false
}

// isFormScopeOutputBoundary reports whether an emitted element bounds the scope
// of an HTML form end tag.
func isFormScopeOutputBoundary(adjustedElementName string, usesForeignContentRules bool) bool {
	return usesForeignContentRules ||
		adjustedElementName == "applet" ||
		adjustedElementName == "caption" ||
		adjustedElementName == "html" ||
		adjustedElementName == "marquee" ||
		adjustedElementName == "object" ||
		adjustedElementName == "select" ||
		adjustedElementName == "table" ||
		adjustedElementName == "td" ||
		adjustedElementName == "template" ||
		adjustedElementName == "th"
}

// suppressesTextWhenDropped reports whether text directly inside a dropped
// element of this name is suppressed rather than emitted where the element was.
func (p *sanitizerPolicy) suppressesTextWhenDropped(canonElementName string) bool {
	return skippableElementContent[canonElementName]
}

// removeDuplicateAttributes removes the duplicate attributes from attrs, keeping
// the first of each name, since a browser keeps the first.
//
// Browsers differ in their handling of duplicate attributes, but they all keep
// the first of a name.  What counts as the same name: HTML attribute names are
// matched case-insensitively, but the lexer has already lower-cased the ones it
// passes here, so the comparison is exact.
func removeDuplicateAttributes(attrs []string) []string {
	firstLetterMask := 0
	n := len(attrs)
	// attrs[:k] contains the non-duplicate parts of attrs that have been
	// processed thus far.
	k := 0
attrLoop:
	for i := 0; i < n; i += 2 {
		name := attrs[i]

		if len(name) == 0 {
			continue attrLoop
		}

		firstCharIndex := int(name[0]) - 'a'
		// Don't be O(n**2) in the common case by checking whether the first
		// letter has been seen on any other attribute.
		if 0 <= firstCharIndex && firstCharIndex < 26 {
			firstCharBit := 1 << uint(firstCharIndex)
			if firstLetterMask&firstCharBit == 0 {
				firstLetterMask |= firstCharBit
				// Preserve the attribute.
				attrs[k] = name
				attrs[k+1] = attrs[i+1]
				k += 2
				continue attrLoop
			}
		}
		// Look for a duplicate.  attrs alternates names and values, so step by
		// two to compare against names only; comparing against a value would drop
		// an attribute whose name matches an earlier value.
		for j := k - 2; j >= 0; j -= 2 {
			if attrs[j] == name {
				continue attrLoop
			}
		}

		// Preserve the attribute.
		attrs[k] = name
		attrs[k+1] = attrs[i+1]
		k += 2
	}
	return attrs[:k]
}
