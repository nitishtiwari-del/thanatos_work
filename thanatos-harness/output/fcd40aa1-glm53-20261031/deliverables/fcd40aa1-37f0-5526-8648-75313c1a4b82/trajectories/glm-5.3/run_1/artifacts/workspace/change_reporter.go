package sanitizer

import "unsafe"

// A ChangeListener receives events when an HTML tag, attribute or text is
// discarded.  This can be hooked into an intrusion detection system to alert code
// when suspicious HTML passes through the sanitizer.
//
// Note: if a string sanitizes with no change notifications, it is not the case
// that the input string is necessarily safe to use.  Only use the output of the
// sanitizer.  The sanitizer ensures that the output is in a sub-set of HTML that
// commonly used HTML parsers will agree on the meaning of, but the absence of
// notifications does not mean that the input is in such a sub-set, only that it
// does not contain structural features that were removed.
type ChangeListener interface {
	// DiscardedTag is called when a tag is discarded from the input, by the
	// policy, by the tag balancer, or by the renderer.  The tag balancer drops a
	// start tag that would nest the output past its limit, and a form start a
	// browser ignores because its form element pointer is already set.  The
	// renderer writes no tag whose name is not one HTML allows, which an element
	// policy can produce by renaming, and none that arrives inside literal content
	// it is writing, such as the tags inside an element a policy renamed into a
	// style.  Its drops are reported under the same conditions as its dropped
	// text: see DiscardedText.
	//
	// elementName is the tag's name as a policy is asked about it: lower case
	// unless it is a namespaced or mixed-case SVG or MathML name, however the
	// input or a preprocessor spelled it.  A tag the renderer drops is named as
	// the policy emitted it.
	DiscardedTag(elementName string)
	// DiscardedAttributes is called when attributes are discarded from a tag that
	// the policy allowed.
	//
	// Usually the tag itself survives without them.  When every attribute is
	// rejected and the element is one the policy skips when it has none, the tag
	// is discarded as a consequence: DiscardedTag reports the tag, and this method
	// still reports the attributes, since rejecting them is what the policy did.
	// Attributes on a tag that the policy did not allow are not reported;
	// DiscardedTag covers the whole tag.  An attribute the renderer leaves off a
	// tag it writes, because its name is not one HTML allows, is reported here
	// too, under the same conditions as the renderer's dropped text: see
	// DiscardedText.
	//
	// A repeated attribute name counts once per dropped copy.
	DiscardedAttributes(tagName string, attributeNames []string)
	// DiscardedAttribute is called once for each attribute named in a
	// DiscardedAttributes report, after that report, with the value the attribute
	// had in the input.  The value is as the author wrote it, after character
	// references have been decoded, and has not been vetted by any policy, so
	// treat it as untrusted.
	DiscardedAttribute(tagName, attributeName, attributeValue string)
	// DiscardedText is called when text is discarded from an element the policy
	// kept.  The policy removes tag-shaped ranges from literal content such as
	// <style>x<div>y</div></style>, because a browser would receive those ranges
	// as markup without their passing through element and attribute policies.  The
	// renderer may instead drop all the remaining content when a browser would
	// read it differently, such as a --> with no <!-- before it.
	//
	// Text inside a discarded element is not reported here; the DiscardedTag
	// report covers it.  Policy drops are reported with any output receiver.
	// Renderer drops are reported only with a stream renderer, seen through any
	// wrapper around it; PolicyFactory.Sanitize always uses one.
	//
	// One input text chunk may result in multiple calls.  Callers must not rely
	// on the boundaries between calls.  Treat the text as untrusted; it may
	// contain attacker-controlled markup.
	//
	// elementName is the name under which the policy kept the element.
	DiscardedText(elementName, text string)
}

// A changeReporter sits between the HTML parser, the policy and the renderer so
// that it can report dropped elements, attributes and text to a ChangeListener.
//
// The renderer receives events from the policy unchanged, but the reporter notices
// differences between the events from the lexer and those from the policy, and
// receives notice of text the policy or renderer drops.
type changeReporter struct {
	output *reporterOutputChannel
	input  *reporterInputChannel
}

func newChangeReporter(renderer streamEventReceiver, listener ChangeListener) *changeReporter {
	r := &changeReporter{}
	r.output = newReporterOutputChannel(renderer)
	r.input = newReporterInputChannel(r.output, listener)
	return r
}

// setPolicy associates the input channel: the reporter receives events and
// forwards them to the policy.
func (r *changeReporter) setPolicy(policy Policy) {
	r.input.policy = policy
}

// wrappedRenderer returns the underlying renderer.
func (r *changeReporter) wrappedRenderer() streamEventReceiver { return r.output }

// wrappedPolicy returns the underlying policy.
func (r *changeReporter) wrappedPolicy() Policy { return r.input }

// A reporterInputChannel is the policy the sanitizer drives, and forwards the
// balancer's and the renderer's own reports to the listener.
type reporterInputChannel struct {
	policy   Policy
	output   *reporterOutputChannel
	listener ChangeListener
	// pendingDroppedText gathers alternating element names and text, before the
	// user callbacks run.
	pendingDroppedText []string
	// preparedElementName and preparedElementAttrs hold the start whose policy
	// result was prepared before the output table context was balanced.
	preparedElementName  string
	hasPreparedElement   bool
	preparedElementAttrs []string
	// lastOutputElementName is the output name produced in response to the most
	// recent input start tag.
	lastOutputElementName string
	hasLastOutputElement  bool
}

func newReporterInputChannel(
	output *reporterOutputChannel, listener ChangeListener) *reporterInputChannel {
	return &reporterInputChannel{output: output, listener: listener}
}

// nestingLimitReached reports a start tag the balancer dropped, which the policy
// therefore never sees: one the nesting limit drops, or a form start a browser
// ignores while its form element pointer is set.
func (c *reporterInputChannel) nestingLimitReached(canonElementName string) {
	c.listener.DiscardedTag(canonElementName)
}

// suppressesTextWhenDropped answers the same question for a start tag the
// balancer drops at the nesting limit before the policy sees it.
func (c *reporterInputChannel) suppressesTextWhenDropped(canonElementName string) bool {
	if p, ok := c.policy.(textSuppressionPolicy); ok {
		return p.suppressesTextWhenDropped(canonElementName)
	}
	return false
}

// droppedText carries the renderer's report of literal content it cannot emit.
func (c *reporterInputChannel) droppedText(elementName, text string) {
	c.pendingDroppedText = append(c.pendingDroppedText, elementName, text)
}

// droppedTag carries the renderer's report that it wrote no tag for one the policy
// opened.
func (c *reporterInputChannel) droppedTag(elementName string) {
	c.output.refusedOpenedTag()
}

// droppedAttribute carries the renderer's report that it left an attribute off a
// tag it did write.
func (c *reporterInputChannel) droppedAttribute(elementName, name, value string) {
	c.output.attributeLeftOff(name, value)
}

func (c *reporterInputChannel) outputElementNameForLastOpenTag() (string, bool) {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.outputElementNameForLastOpenTag()
	}
	if c.hasLastOutputElement {
		return c.lastOutputElementName, true
	}
	return "", false
}

func (c *reporterInputChannel) outputElementForLastOpenTagUsedForeignContentRules() bool {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.outputElementForLastOpenTagUsedForeignContentRules()
	}
	return false
}

func (c *reporterInputChannel) outputSelectRetiredForLastOpenTag() bool {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.outputSelectRetiredForLastOpenTag()
	}
	return false
}

func (c *reporterInputChannel) inputSelectRetiredForLastOpenTag() bool {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.inputSelectRetiredForLastOpenTag()
	}
	return false
}

func (c *reporterInputChannel) hasOpenHTMLSelect() bool {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.hasOpenHTMLSelect()
	}
	return false
}

func (c *reporterInputChannel) hasOpenHTMLListItem() bool {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.hasOpenHTMLListItem()
	}
	return false
}

func (c *reporterInputChannel) hasOpenHTMLList() bool {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.hasOpenHTMLList()
	}
	return false
}

func (c *reporterInputChannel) outputNestingDepth() int {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.outputNestingDepth()
	}
	return 0
}

func (c *reporterInputChannel) outputContainerElementName() (string, bool) {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.outputContainerElementName()
	}
	return "", false
}

func (c *reporterInputChannel) supportsPushedOutTableOperations() bool {
	return c.pushedOutTablePolicy() != nil
}

func (c *reporterInputChannel) isOutputInForeignContent() bool {
	if p := c.pushedOutTablePolicy(); p != nil {
		return p.isOutputInForeignContent()
	}
	return false
}

func (c *reporterInputChannel) outputForeignContentRootName() (string, bool) {
	if p := c.pushedOutTablePolicy(); p != nil {
		return p.outputForeignContentRootName()
	}
	return "", false
}

func (c *reporterInputChannel) outputStartTagUsesForeignContentRules(
	elementName string, attrs []string) bool {
	if p := c.pushedOutTablePolicy(); p != nil {
		return p.outputStartTagUsesForeignContentRules(elementName, attrs)
	}
	return false
}

func (c *reporterInputChannel) outputTemplateStartTagUsesForeignContentRules(
	elementName string, attrs []string) bool {
	if p := c.pushedOutTablePolicy(); p != nil {
		return p.outputTemplateStartTagUsesForeignContentRules(elementName, attrs)
	}
	return false
}

func (c *reporterInputChannel) outputStartTagUsesHtmlIntegrationPointRules(
	elementName string, attrs []string) bool {
	if p := c.pushedOutTablePolicy(); p != nil {
		return p.outputStartTagUsesHtmlIntegrationPointRules(elementName, attrs)
	}
	return false
}

func (c *reporterInputChannel) pushedOutTablePolicy() pushedOutTablePolicy {
	if p, ok := c.policy.(pushedOutTablePolicy); ok &&
		p.supportsPushedOutTableOperations() {
		return p
	}
	return nil
}

func (c *reporterInputChannel) formStartTagUsesTableRules() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.formStartTagUsesTableRules()
	}
	return false
}

func (c *reporterInputChannel) outputFormElementPointerIsSet() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.outputFormElementPointerIsSet()
	}
	return false
}

func (c *reporterInputChannel) clearFormPointerWithBalancedPair() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.clearFormPointerWithBalancedPair()
	}
	return false
}

func (c *reporterInputChannel) retireOutputSelectForHtmlStart() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.retireOutputSelectForHtmlStart()
	}
	return false
}

func (c *reporterInputChannel) retireOutputTableForForm(allowInputTable bool) bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.retireOutputTableForForm(allowInputTable)
	}
	return false
}

func (c *reporterInputChannel) prepareForFormStart(attrs []string) bool {
	if _, ok := c.policy.(formPointerPolicy); !ok {
		return false
	}
	if c.hasPreparedElement {
		panic("A start tag is already prepared")
	}
	c.output.expectAttributes(attrs)
	c.preparedElementName = "form"
	c.hasPreparedElement = true
	c.preparedElementAttrs = attrs
	return c.policy.(formPointerPolicy).prepareForFormStart(attrs)
}

func (c *reporterInputChannel) prepareForStartTag(
	elementName string, attrs []string) (string, bool) {
	if _, ok := c.policy.(formPointerPolicy); !ok {
		return "", false
	}
	if c.hasPreparedElement {
		panic("A start tag is already prepared")
	}
	// Attribute policies run during preparation.  Snapshot first so the later
	// open call reports the attributes they removed exactly once.
	c.output.expectAttributes(attrs)
	c.preparedElementName = elementName
	c.hasPreparedElement = true
	c.preparedElementAttrs = attrs
	return c.policy.(formPointerPolicy).prepareForStartTag(elementName, attrs)
}

func (c *reporterInputChannel) isInKeptLiteralElement() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.isInKeptLiteralElement()
	}
	return false
}

func (c *reporterInputChannel) preparedFormStartWillEmitAsHTML() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.preparedFormStartWillEmitAsHTML()
	}
	return false
}

func (c *reporterInputChannel) discardPreparedFormStart() {
	c.preparedElementName = ""
	c.hasPreparedElement = false
	c.preparedElementAttrs = nil
	if p, ok := c.policy.(formPointerPolicy); ok {
		p.discardPreparedFormStart()
	}
}

func (c *reporterInputChannel) openRetiredFormTextContext() {
	if p, ok := c.policy.(formPointerPolicy); ok {
		p.openRetiredFormTextContext()
	}
}

func (c *reporterInputChannel) pushOutTableAroundRetiredForm() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.pushOutTableAroundRetiredForm()
	}
	return false
}

func (c *reporterInputChannel) closeRetiredFormTextContext() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.closeRetiredFormTextContext()
	}
	return false
}

func (c *reporterInputChannel) hasRetiredFormTextContext() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.hasRetiredFormTextContext()
	}
	return false
}

func (c *reporterInputChannel) retiredFormTextContextAllowsEndTag() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.retiredFormTextContextAllowsEndTag()
	}
	return true
}

func (c *reporterInputChannel) prepareOutputForHtmlStart(
	adjustedElementName string, attrs []string) {
	if p, ok := c.policy.(formPointerPolicy); ok {
		p.prepareOutputForHtmlStart(adjustedElementName, attrs)
	}
}

func (c *reporterInputChannel) openDocument() {
	c.pendingDroppedText = c.pendingDroppedText[:0]
	c.lastOutputElementName = ""
	c.hasLastOutputElement = false
	c.preparedElementName = ""
	c.hasPreparedElement = false
	c.preparedElementAttrs = nil
	c.policy.openDocument()
	if p, ok := c.policy.(*sanitizerPolicy); ok {
		p.reportDroppedTextTo(c)
		p.reportDiscardedAttributesTo(c.output)
	}
}

func (c *reporterInputChannel) closeDocument() {
	// Closing may flush and drop pending literal content, so listen until the
	// renderer is done.
	c.policy.closeDocument()
	if p, ok := c.policy.(*sanitizerPolicy); ok {
		p.reportDroppedTextTo(nil)
		p.reportDiscardedAttributesTo(nil)
	}
	c.output.listenForDrops(nil)
	c.dispatchDroppedText()
}

func (c *reporterInputChannel) openTag(elementName string, attrs []string) {
	c.openTagMode(elementName, attrs, openTagNormal)
}

func (c *reporterInputChannel) openTagWithoutOutput(elementName string, attrs []string) {
	c.openTagMode(elementName, attrs, openTagSuppress)
}

func (c *reporterInputChannel) openTagWithoutOutputWithInheritedTextGate(
	elementName string, attrs []string) {
	c.openTagMode(elementName, attrs, openTagSuppressInheritTextGate)
}

func (c *reporterInputChannel) openTagWithoutOutputOrContent(
	elementName string, attrs []string) {
	c.openTagMode(elementName, attrs, openTagSuppressSubtree)
}

func (c *reporterInputChannel) openTagWithSuppressedContent(
	elementName string, attrs []string) {
	c.openTagMode(elementName, attrs, openTagEmitSuppressSubtree)
}

func (c *reporterInputChannel) openTablePartWithInheritedTextGate(
	elementName string, attrs []string) {
	c.openTagMode(elementName, attrs, openTagInheritTextGate)
}

func (c *reporterInputChannel) isSuppressingOutputAndContent() bool {
	if p := c.pushedOutTablePolicy(); p != nil {
		return p.isSuppressingOutputAndContent()
	}
	return false
}

func (c *reporterInputChannel) isSuppressingText() bool {
	if p := c.pushedOutTablePolicy(); p != nil {
		return p.isSuppressingText()
	}
	return false
}

func (c *reporterInputChannel) openReopenedTable(attrs []string) {
	c.openTagMode("table", attrs, openTagReopenedTable)
}

func (c *reporterInputChannel) reopenedTableWasRenamed() bool {
	if p := c.pushedOutTablePolicy(); p != nil {
		return p.reopenedTableWasRenamed()
	}
	return false
}

// openTagMode forwards a start tag to the policy and reports what the policy
// dropped of it.
func (c *reporterInputChannel) openTagMode(
	elementName string, attrs []string, mode openTagMode) {
	c.output.openedElementName = noneOpt()
	// Copied before the policy runs: it removes rejected attributes from attrs in
	// place, and their values are wanted for the report.
	usesPreparedStart := mode != openTagReopenedTable &&
		c.hasPreparedElement && elementName == c.preparedElementName &&
		sameAttributeList(attrs, c.preparedElementAttrs)
	// Balancing the prepared output name can insert or reopen elements before the
	// original input start is emitted.  Keep the prepared start's attribute
	// accounting across those nested events.
	var preparedAccounting *attributeAccounting
	if c.hasPreparedElement && !usesPreparedStart {
		preparedAccounting = c.output.saveAttributeAccounting()
	}
	if !usesPreparedStart {
		c.output.expectAttributes(attrs)
	}
	switch mode {
	case openTagReopenedTable:
		tablePolicy := c.pushedOutTablePolicy()
		if tablePolicy == nil {
			panic("Policy cannot safely reopen a table")
		}
		tablePolicy.openReopenedTable(attrs)
	case openTagSuppress, openTagSuppressInheritTextGate, openTagSuppressSubtree,
		openTagEmitSuppressSubtree, openTagInheritTextGate:
		tablePolicy := c.pushedOutTablePolicy()
		if tablePolicy == nil {
			panic("Policy cannot suppress a table-structure tag")
		}
		switch mode {
		case openTagSuppressSubtree:
			tablePolicy.openTagWithoutOutputOrContent(elementName, attrs)
		case openTagEmitSuppressSubtree:
			tablePolicy.openTagWithSuppressedContent(elementName, attrs)
		case openTagInheritTextGate:
			tablePolicy.openTablePartWithInheritedTextGate(elementName, attrs)
		case openTagSuppressInheritTextGate:
			tablePolicy.openTagWithoutOutputWithInheritedTextGate(elementName, attrs)
		default:
			tablePolicy.openTagWithoutOutput(elementName, attrs)
		}
	default:
		c.policy.openTag(elementName, attrs)
	}
	{
		// Gather the notification details to avoid any problems with the listener
		// re-entering the stream event receiver.  This shouldn't occur, but if it
		// does it will be a source of subtle confusing bugs.
		//
		// The tag survived if the policy opened anything in response and the
		// renderer wrote it.  Its name is not compared with the input name: an
		// element policy may rename an ordinary element, and that renamed element
		// was kept.  A synthetic table reopen is the exception: its policy result
		// is deliberately suppressed unless it remains a table, so it is reported
		// as discarded here.
		discarded := !c.output.openedElementName.present
		if c.output.openedElementName.present {
			c.lastOutputElementName = c.output.openedElementName.value
			c.hasLastOutputElement = true
		} else {
			c.hasLastOutputElement = false
		}
		c.output.openedElementName = noneOpt()
		// Attributes go unreported with a tag the policy rejected: the tag report
		// covers them.  Not so when the policy allowed the element and dropped it
		// only because none of its attributes survived, or when the renderer
		// refused the tag the policy opened: rejecting them was the policy's
		// decision, and the tag went for another reason.
		attrsRejectedOnTheirOwn := !discarded || c.output.tagRefusedByRenderer
		if !attrsRejectedOnTheirOwn {
			if p, ok := c.policy.(interface{ skippedLastTagAsAttributeless() bool }); ok {
				attrsRejectedOnTheirOwn = p.skippedLastTagAsAttributeless()
			}
		}
		var discardedAttrs []string
		if attrsRejectedOnTheirOwn {
			discardedAttrs = c.output.discardedAttributes()
		}
		nDiscarded := len(discardedAttrs) / 2
		c.output.clearExpectedAttributes()
		if usesPreparedStart {
			c.preparedElementName = ""
			c.hasPreparedElement = false
			c.preparedElementAttrs = nil
		}
		// Dispatch notifications to the listener under the name this channel
		// received, which is the canonical name the tag balancer forwards every
		// start tag under.
		if discarded {
			c.listener.DiscardedTag(elementName)
		}
		if nDiscarded != 0 {
			discardedAttrNames := make([]string, nDiscarded)
			for i := 0; i < nDiscarded; i++ {
				discardedAttrNames[i] = discardedAttrs[i*2]
			}
			c.listener.DiscardedAttributes(elementName, discardedAttrNames)
			for i := 0; i < nDiscarded; i++ {
				c.listener.DiscardedAttribute(elementName,
					discardedAttrs[i*2], discardedAttrs[i*2+1])
			}
		}
		if preparedAccounting != nil {
			c.output.restoreAttributeAccounting(preparedAccounting)
		}
	}
}

func (c *reporterInputChannel) closeTag(elementName string) {
	c.policy.closeTag(elementName)
	c.dispatchDroppedText()
}

func (c *reporterInputChannel) text(textChunk string) {
	c.policy.text(textChunk)
	c.dispatchDroppedText()
}

// dispatchDroppedText reports the text that was dropped, outside the policy call
// that decided to drop it.
func (c *reporterInputChannel) dispatchDroppedText() {
	if len(c.pendingDroppedText) != 0 {
		dropped := c.pendingDroppedText
		c.pendingDroppedText = nil
		for i := 0; i < len(dropped); i += 2 {
			c.listener.DiscardedText(dropped[i], dropped[i+1])
		}
	}
}

// sameAttributeList reports whether both calls received the same attribute
// list, which the original decides by comparing the list objects
// themselves: the policy edits the list between the two calls, so what it
// holds cannot identify it.  The balancer hands both calls the same list, so
// two lists that hold nothing are still that same list.
func sameAttributeList(a, b []string) bool {
	return unsafe.SliceData(a) == unsafe.SliceData(b) && cap(a) == cap(b)
}

// A reporterOutputChannel forwards to the renderer, and keeps the accounting the
// reports need.
type reporterOutputChannel struct {
	underlying streamEventReceiver
	// openedElementName is the name of the tag the policy has opened in response
	// to the tag being opened, or absent while it has opened none.
	openedElementName optString
	// expectedAttrs are the attributes on the tag being opened, as original name
	// and value pairs.  A list rather than a map: a name repeated on one tag is
	// two attributes, and HTML forbids that, so the sanitizer keeps the first and
	// drops the rest.  Collapsing the copies here would leave the surviving one
	// accounting for all of them, and the drops would go unreported.  The values
	// ride along so that the drops can be reported with them.
	expectedAttrs []string
	// rejectedAttrs are the input pairs an attribute policy explicitly rejected.
	rejectedAttrs intSet
	// emittedAttrs are the input pairs accounted for by attributes the policy
	// emitted.
	emittedAttrs intSet
	// addedThenLeftOffAttrs are the name and value pairs the policy added to the
	// tag, so that no input pair accounts for them, and the renderer then left
	// off.
	addedThenLeftOffAttrs []string
	// tagRefusedByRenderer is true if the renderer refused the tag the policy
	// opened.
	tagRefusedByRenderer bool
}

func newReporterOutputChannel(renderer streamEventReceiver) *reporterOutputChannel {
	return &reporterOutputChannel{underlying: renderer}
}

// An attributeAccounting is the attribute-reporting state saved across a nested
// balancing event.
type attributeAccounting struct {
	expectedAttrs         []string
	rejectedAttrs         *intSet
	emittedAttrs          *intSet
	addedThenLeftOffAttrs []string
	tagRefusedByRenderer  bool
}

// expectAttributes starts accounting for the attributes on one input start tag.
func (c *reporterOutputChannel) expectAttributes(attrs []string) {
	c.expectedAttrs = append(c.expectedAttrs[:0], attrs...)
	c.rejectedAttrs.clearAll()
	c.emittedAttrs.clearAll()
	c.addedThenLeftOffAttrs = c.addedThenLeftOffAttrs[:0]
	c.tagRefusedByRenderer = false
}

func (c *reporterOutputChannel) saveAttributeAccounting() *attributeAccounting {
	return &attributeAccounting{
		expectedAttrs:         append([]string(nil), c.expectedAttrs...),
		rejectedAttrs:         c.rejectedAttrs.copy(),
		emittedAttrs:          c.emittedAttrs.copy(),
		addedThenLeftOffAttrs: append([]string(nil), c.addedThenLeftOffAttrs...),
		tagRefusedByRenderer:  c.tagRefusedByRenderer,
	}
}

func (c *reporterOutputChannel) restoreAttributeAccounting(saved *attributeAccounting) {
	c.expectedAttrs = append(c.expectedAttrs[:0], saved.expectedAttrs...)
	c.rejectedAttrs = *saved.rejectedAttrs.copy()
	c.emittedAttrs = *saved.emittedAttrs.copy()
	c.addedThenLeftOffAttrs = append(c.addedThenLeftOffAttrs[:0], saved.addedThenLeftOffAttrs...)
	c.tagRefusedByRenderer = saved.tagRefusedByRenderer
}

// refusedOpenedTag records that the renderer wrote no tag for the one the policy
// opened.
func (c *reporterOutputChannel) refusedOpenedTag() {
	c.openedElementName = noneOpt()
	c.tagRefusedByRenderer = true
}

// attributeLeftOff records that the renderer left an attribute off the tag it
// wrote.  The input copy that the policy's emitting it accounted for, if any, is
// discarded after all, with the value the author wrote; a pair the policy added is
// reported as the renderer received it.
func (c *reporterOutputChannel) attributeLeftOff(name, value string) {
	for i, n := 0, len(c.expectedAttrs)/2; i < n; i++ {
		if c.emittedAttrs.get(i) && name == c.expectedAttrs[i*2] {
			c.emittedAttrs.clear(i)
			return
		}
	}
	c.addedThenLeftOffAttrs = append(c.addedThenLeftOffAttrs, name, value)
}

// discardedAttribute records that an attribute policy rejected the named
// attribute.
func (c *reporterOutputChannel) discardedAttribute(name, value string) {
	for i, n := 0, len(c.expectedAttrs)/2; i < n; i++ {
		if c.rejectedAttrs.get(i) || c.emittedAttrs.get(i) {
			continue
		}
		if name == c.expectedAttrs[i*2] && value == c.expectedAttrs[i*2+1] {
			c.rejectedAttrs.set(i)
			return
		}
	}
}

// discardedAttributes returns the original pairs not accounted for by emitted
// attributes, then any pairs the policy added and the renderer left off.
func (c *reporterOutputChannel) discardedAttributes() []string {
	n := len(c.expectedAttrs) / 2
	nDiscarded := n - c.emittedAttrs.cardinality() + len(c.addedThenLeftOffAttrs)/2
	if nDiscarded == 0 {
		return nil
	}
	discarded := make([]string, 0, nDiscarded*2)
	for i := 0; i < n; i++ {
		if !c.emittedAttrs.get(i) {
			discarded = append(discarded, c.expectedAttrs[i*2], c.expectedAttrs[i*2+1])
		}
	}
	discarded = append(discarded, c.addedThenLeftOffAttrs...)
	return discarded
}

func (c *reporterOutputChannel) clearExpectedAttributes() {
	c.expectedAttrs = c.expectedAttrs[:0]
	c.rejectedAttrs.clearAll()
	c.emittedAttrs.clearAll()
	c.addedThenLeftOffAttrs = c.addedThenLeftOffAttrs[:0]
	c.tagRefusedByRenderer = false
}

// listenForDrops has the renderer report what it drops to the reporter, if it can.
func (c *reporterOutputChannel) listenForDrops(listener dropListener) {
	sink := c.underlying
	for {
		wrapper, ok := sink.(eventReceiverWrapper)
		if !ok {
			break
		}
		sink = wrapper.underlyingReceiver()
	}
	if renderer, ok := sink.(*streamRenderer); ok {
		renderer.reportDropsTo(listener)
	}
}

func (c *reporterOutputChannel) openDocument() {
	c.underlying.openDocument()
}

func (c *reporterOutputChannel) closeDocument() {
	c.underlying.closeDocument()
}

func (c *reporterOutputChannel) openTag(elementName string, attrs []string) {
	c.openedElementName = someOpt(elementName)
	for i := 0; i+1 < len(attrs); i += 2 {
		// Accounts for one copy of the name, so repeats the policy dropped stay
		// behind to be reported.
		c.markFirstEmitted(attrs[i])
	}
	c.underlying.openTag(elementName, attrs)
}

// markFirstEmitted accounts for the first eligible input copy of an emitted name.
func (c *reporterOutputChannel) markFirstEmitted(name string) {
	for i, n := 0, len(c.expectedAttrs)/2; i < n; i++ {
		if c.rejectedAttrs.get(i) || c.emittedAttrs.get(i) {
			continue
		}
		if name == c.expectedAttrs[i*2] {
			c.emittedAttrs.set(i)
			return
		}
	}
}

func (c *reporterOutputChannel) closeTag(elementName string) {
	c.underlying.closeTag(elementName)
}

func (c *reporterOutputChannel) text(text string) {
	c.underlying.text(text)
}
