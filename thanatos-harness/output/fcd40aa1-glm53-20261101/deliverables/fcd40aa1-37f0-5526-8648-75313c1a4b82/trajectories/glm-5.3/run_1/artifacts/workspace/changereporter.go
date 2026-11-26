// Copyright (c) 2013, Mike Samuel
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
// CAUSED ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitize

// This file sits between the HTML parser, the policy and the renderer so that
// it can report dropped elements, attributes and text to a ChangeListener.

// ChangeListener is notified when the sanitizer removes elements or attributes.
//
// context is the value the caller gave to the policy factory, which lets the
// listener know from which connection or request the questionable HTML was
// received.
type ChangeListener interface {
	// DiscardedTag reports an element that was not emitted.
	DiscardedTag(context interface{}, elementName string)
	// DiscardedAttributes reports the names of attributes that were not
	// emitted on the named element.
	DiscardedAttributes(
		context interface{}, tagName string, attributeNames []string)
	// DiscardedAttribute reports an attribute whose value was not emitted.
	DiscardedAttribute(
		context interface{}, tagName, attributeName, attributeValue string)
	// DiscardedText reports content the policy or the renderer could not emit.
	DiscardedText(context interface{}, elementName, text string)
}

// discardedAttributeListener receives exact input attributes rejected by an
// attribute policy.
type discardedAttributeListener interface {
	discardedAttribute(name, value string)
}

// attributelessSkipPolicy can say, after OpenTag, whether the policy allowed the
// element but emitted no tag because every attribute had been rejected and the
// element is skipped when it has none.  Attributes rejected from such an element
// are the policy's doing and are reported; attributes on a rejected element go
// with it and are not.
type attributelessSkipPolicy interface {
	SkippedLastTagAsAttributeless() bool
}

// droppedTextSource is implemented by a policy that can report text it drops
// after keeping the element that contained it.
type droppedTextSource interface {
	ReportDroppedTextTo(listener DroppedTextListener)
}

// discardedAttributeSource is implemented by a policy that can identify
// attribute-policy rejections.
type discardedAttributeSource interface {
	ReportDiscardedAttributesTo(listener discardedAttributeListener)
}

// ChangeReporter sits between the HTML parser, the policy, and the renderer so
// that it can report dropped elements, attributes and text to a ChangeListener.
//
// The renderer receives events from the policy unchanged, but the reporter
// notices differences between the events from the lexer and those from the
// policy, and receives notice of text the policy or renderer drops.
type ChangeReporter struct {
	output *reporterOutputChannel
	input  *reporterInputChannel
}

// NewChangeReporter returns a reporter that reports to listener, forwarding
// context to it.
func NewChangeReporter(
	renderer EventReceiver, listener ChangeListener, context interface{}) *ChangeReporter {
	output := &reporterOutputChannel{receiverWrapper: receiverWrapper{underlying: renderer}}
	input := &reporterInputChannel{
		output:   output,
		context:  context,
		listener: listener,
	}
	return &ChangeReporter{output: output, input: input}
}

// SetPolicy associates the policy that this reporter forwards events to.
func (r *ChangeReporter) SetPolicy(policy Policy) {
	r.input.policy = policy
}

// WrappedRenderer returns the receiver the policy writes to.
func (r *ChangeReporter) WrappedRenderer() EventReceiver { return r.output }

// WrappedPolicy returns the receiver that receives the lexer's events.
func (r *ChangeReporter) WrappedPolicy() Policy { return r.input }

// reporterInputChannel receives events and forwards them to the policy.
type reporterInputChannel struct {
	policy   EventReceiver
	output   *reporterOutputChannel
	context  interface{}
	listener ChangeListener
	// Alternating element names and text, gathered before user callbacks.
	pendingDroppedText []string
	// Output name produced in response to the most recent input start tag.
	outputElementNameForLastOpenTag string
	// Start whose policy result was prepared before balancing output context.
	preparedElementName  string
	preparedElementAttrs *AttrList
}

// NestingLimitReached reports a tag the balancer dropped for exceeding the
// nesting limit, which never reaches the policy and would otherwise go
// unreported.  It tells us directly instead, under the canonical name it
// forwards every start tag under.  The same goes for a form start it ignores
// because the browser's form element pointer is set.
func (c *reporterInputChannel) NestingLimitReached(canonElementName string) {
	c.listener.DiscardedTag(c.context, canonElementName)
}

// SuppressesTextWhenDropped answers for the policy behind this channel: before
// dropping a start tag at the limit, the balancer asks whether the element's
// text is suppressed, and the policy that knows sits behind this channel.
func (c *reporterInputChannel) SuppressesTextWhenDropped(canonElementName string) bool {
	p, ok := c.policy.(TextSuppressionPolicy)
	return ok && p.SuppressesTextWhenDropped(canonElementName)
}

// DroppedText collects literal content the renderer, which sits downstream,
// drops when it cannot emit it without a browser reading it differently.  It
// tells us directly, as the balancer does for the nesting limit.
func (c *reporterInputChannel) DroppedText(elementName, text string) {
	c.pendingDroppedText = append(c.pendingDroppedText, elementName, text)
}

// DroppedTag records that the renderer refused a start tag whose name it cannot
// write or that arrives inside literal content, after the policy has opened it.
// No tag came out, so the input tag was discarded, and the report below says
// so; the end tag the renderer refuses later is the same loss.
func (c *reporterInputChannel) DroppedTag(elementName string) {
	c.output.refusedOpenedTag()
}

// DroppedAttribute records an attribute whose name the renderer cannot write off
// a tag it does write.  The policy's own accounting had counted it as emitted;
// this returns it to the discarded.
func (c *reporterInputChannel) DroppedAttribute(elementName, name, value string) {
	c.output.attributeLeftOff(name, value)
}

// OutputElementNameForLastOpenTag answers from the policy when it can say, not
// from what reached the renderer: a postprocessor between them can filter that,
// and attaching a listener must not change how the output is balanced.
func (c *reporterInputChannel) OutputElementNameForLastOpenTag() string {
	if p, ok := c.policy.(OpenTagOutputPolicy); ok {
		return p.OutputElementNameForLastOpenTag()
	}
	return c.outputElementNameForLastOpenTag
}

// OutputElementForLastOpenTagUsedForeignContentRules answers for the policy.
func (c *reporterInputChannel) OutputElementForLastOpenTagUsedForeignContentRules() bool {
	p, ok := c.policy.(OpenTagOutputPolicy)
	return ok && p.OutputElementForLastOpenTagUsedForeignContentRules()
}

// OutputSelectRetiredForLastOpenTag answers for the policy.
func (c *reporterInputChannel) OutputSelectRetiredForLastOpenTag() bool {
	p, ok := c.policy.(OpenTagOutputPolicy)
	return ok && p.OutputSelectRetiredForLastOpenTag()
}

// InputSelectRetiredForLastOpenTag answers for the policy.
func (c *reporterInputChannel) InputSelectRetiredForLastOpenTag() bool {
	p, ok := c.policy.(OpenTagOutputPolicy)
	return ok && p.InputSelectRetiredForLastOpenTag()
}

// HasOpenHtmlOutputSelect answers for the policy.
func (c *reporterInputChannel) HasOpenHtmlOutputSelect() bool {
	p, ok := c.policy.(OpenTagOutputPolicy)
	return ok && p.HasOpenHtmlOutputSelect()
}

// HasOpenHtmlOutputListItem answers for the policy.
func (c *reporterInputChannel) HasOpenHtmlOutputListItem() bool {
	p, ok := c.policy.(OpenTagOutputPolicy)
	return ok && p.HasOpenHtmlOutputListItem()
}

// HasOpenHtmlOutputList answers for the policy.
func (c *reporterInputChannel) HasOpenHtmlOutputList() bool {
	p, ok := c.policy.(OpenTagOutputPolicy)
	return ok && p.HasOpenHtmlOutputList()
}

// OutputNestingDepth answers for the policy.
func (c *reporterInputChannel) OutputNestingDepth() int {
	if p, ok := c.policy.(OpenTagOutputPolicy); ok {
		return p.OutputNestingDepth()
	}
	return 0
}

// OutputContainerElementName answers for the policy.
func (c *reporterInputChannel) OutputContainerElementName() string {
	if p, ok := c.policy.(OpenTagOutputPolicy); ok {
		return p.OutputContainerElementName()
	}
	return ""
}

// SupportsPushedOutTableOperations answers for the policy.
func (c *reporterInputChannel) SupportsPushedOutTableOperations() bool {
	p, ok := c.policy.(PushedOutTablePolicy)
	return ok && p.SupportsPushedOutTableOperations()
}

// IsOutputInForeignContent answers for the policy.
func (c *reporterInputChannel) IsOutputInForeignContent() bool {
	p, ok := c.policy.(PushedOutTablePolicy)
	return ok && p.IsOutputInForeignContent()
}

// OutputForeignContentRootName answers for the policy.
func (c *reporterInputChannel) OutputForeignContentRootName() string {
	p, ok := c.policy.(PushedOutTablePolicy)
	if ok {
		return p.OutputForeignContentRootName()
	}
	return ""
}

// OutputStartTagUsesForeignContentRules answers for the policy.
func (c *reporterInputChannel) OutputStartTagUsesForeignContentRules(
	elementName string, attrs *AttrList) bool {
	p, ok := c.policy.(PushedOutTablePolicy)
	return ok && p.OutputStartTagUsesForeignContentRules(elementName, attrs)
}

// OutputTemplateStartTagUsesForeignContentRules answers for the policy.
func (c *reporterInputChannel) OutputTemplateStartTagUsesForeignContentRules(
	elementName string, attrs *AttrList) bool {
	p, ok := c.policy.(PushedOutTablePolicy)
	return ok && p.OutputTemplateStartTagUsesForeignContentRules(elementName, attrs)
}

// OutputStartTagUsesHtmlIntegrationPointRules answers for the policy.
func (c *reporterInputChannel) OutputStartTagUsesHtmlIntegrationPointRules(
	elementName string, attrs *AttrList) bool {
	p, ok := c.policy.(PushedOutTablePolicy)
	return ok && p.OutputStartTagUsesHtmlIntegrationPointRules(elementName, attrs)
}

// FormStartTagUsesTableRules answers for the policy.
func (c *reporterInputChannel) FormStartTagUsesTableRules() bool {
	p, ok := c.policy.(FormPointerPolicy)
	return ok && p.FormStartTagUsesTableRules()
}

// OutputFormElementPointerIsSet answers for the policy.
func (c *reporterInputChannel) OutputFormElementPointerIsSet() bool {
	p, ok := c.policy.(FormPointerPolicy)
	return ok && p.OutputFormElementPointerIsSet()
}

// ClearFormPointerWithBalancedPair answers for the policy.
func (c *reporterInputChannel) ClearFormPointerWithBalancedPair() bool {
	p, ok := c.policy.(FormPointerPolicy)
	return ok && p.ClearFormPointerWithBalancedPair()
}

// RetireOutputSelectForHtmlStart answers for the policy.
func (c *reporterInputChannel) RetireOutputSelectForHtmlStart() bool {
	p, ok := c.policy.(FormPointerPolicy)
	return ok && p.RetireOutputSelectForHtmlStart()
}

// RetireOutputTableForForm answers for the policy.
func (c *reporterInputChannel) RetireOutputTableForForm(allowInputTable bool) bool {
	p, ok := c.policy.(FormPointerPolicy)
	return ok && p.RetireOutputTableForForm(allowInputTable)
}

// PrepareForFormStart prepares the policy's next form open.
func (c *reporterInputChannel) PrepareForFormStart(attrs *AttrList) bool {
	p, ok := c.policy.(FormPointerPolicy)
	if !ok {
		return false
	}
	if c.preparedElementAttrs != nil {
		panic("A start tag is already prepared")
	}
	c.output.expectAttributes(attrs)
	c.preparedElementName = "form"
	c.preparedElementAttrs = attrs
	return p.PrepareForFormStart(attrs)
}

// PrepareForStartTag prepares the policy's next open and returns the output
// name, or "" if it will emit none.
func (c *reporterInputChannel) PrepareForStartTag(
	elementName string, attrs *AttrList) string {
	p, ok := c.policy.(FormPointerPolicy)
	if !ok {
		return ""
	}
	if c.preparedElementAttrs != nil {
		panic("A start tag is already prepared")
	}
	// Attribute policies run during preparation.  Snapshot first so the later
	// open call reports the attributes they removed exactly once.
	c.output.expectAttributes(attrs)
	c.preparedElementName = elementName
	c.preparedElementAttrs = attrs
	return p.PrepareForStartTag(elementName, attrs)
}

// IsInKeptLiteralElement answers for the policy.
func (c *reporterInputChannel) IsInKeptLiteralElement() bool {
	p, ok := c.policy.(FormPointerPolicy)
	return ok && p.IsInKeptLiteralElement()
}

// PreparedFormStartWillEmitAsHtml answers for the policy.
func (c *reporterInputChannel) PreparedFormStartWillEmitAsHtml() bool {
	p, ok := c.policy.(FormPointerPolicy)
	return ok && p.PreparedFormStartWillEmitAsHtml()
}

// DiscardPreparedFormStart forgets the prepared start.
func (c *reporterInputChannel) DiscardPreparedFormStart() {
	c.preparedElementName = ""
	c.preparedElementAttrs = nil
	if p, ok := c.policy.(FormPointerPolicy); ok {
		p.DiscardPreparedFormStart()
	}
}

// OpenRetiredFormTextContext forwards to the policy.
func (c *reporterInputChannel) OpenRetiredFormTextContext() {
	if p, ok := c.policy.(FormPointerPolicy); ok {
		p.OpenRetiredFormTextContext()
	}
}

// PushOutTableAroundRetiredForm forwards to the policy.
func (c *reporterInputChannel) PushOutTableAroundRetiredForm() bool {
	p, ok := c.policy.(FormPointerPolicy)
	return ok && p.PushOutTableAroundRetiredForm()
}

// CloseRetiredFormTextContext forwards to the policy.
func (c *reporterInputChannel) CloseRetiredFormTextContext() bool {
	p, ok := c.policy.(FormPointerPolicy)
	return ok && p.CloseRetiredFormTextContext()
}

// HasRetiredFormTextContext forwards to the policy.
func (c *reporterInputChannel) HasRetiredFormTextContext() bool {
	p, ok := c.policy.(FormPointerPolicy)
	return ok && p.HasRetiredFormTextContext()
}

// RetiredFormTextContextAllowsEndTag forwards to the policy.
func (c *reporterInputChannel) RetiredFormTextContextAllowsEndTag() bool {
	p, ok := c.policy.(FormPointerPolicy)
	return !ok || p.RetiredFormTextContextAllowsEndTag()
}

// PrepareOutputForHtmlStart forwards to the policy.
func (c *reporterInputChannel) PrepareOutputForHtmlStart(
	adjustedElementName string, attrs *AttrList) {
	if p, ok := c.policy.(FormPointerPolicy); ok {
		p.PrepareOutputForHtmlStart(adjustedElementName, attrs)
	}
}

// OpenDocument starts the run.
func (c *reporterInputChannel) OpenDocument() {
	c.pendingDroppedText = c.pendingDroppedText[:0]
	c.outputElementNameForLastOpenTag = ""
	c.preparedElementName = ""
	c.preparedElementAttrs = nil
	c.policy.OpenDocument()
	if p, ok := c.policy.(droppedTextSource); ok {
		p.ReportDroppedTextTo(c)
	}
	if p, ok := c.policy.(discardedAttributeSource); ok {
		p.ReportDiscardedAttributesTo(c.output)
	}
	// The renderer decides on its own to drop literal content it cannot emit, a
	// tag it cannot write and an attribute it cannot write, so it has to tell us;
	// any other receiver keeps that to itself.  Bound once the renderer has opened
	// the document, which forgets any earlier listener, and for this document
	// only, so that a renderer reused without this reporter does not go on
	// reporting to it.
	c.output.listenForDrops(c)
}

// CloseDocument ends the run.
func (c *reporterInputChannel) CloseDocument() {
	// Closing may flush and drop pending literal content, so listen until the
	// renderer is done.
	c.policy.CloseDocument()
	if p, ok := c.policy.(droppedTextSource); ok {
		p.ReportDroppedTextTo(nil)
	}
	if p, ok := c.policy.(discardedAttributeSource); ok {
		p.ReportDiscardedAttributesTo(nil)
	}
	c.output.listenForDrops(nil)
	c.dispatchDroppedText()
	c.preparedElementName = ""
	c.preparedElementAttrs = nil
}

// OpenTag applies the policy to a start tag and reports what it dropped.
func (c *reporterInputChannel) OpenTag(elementName string, attrs *AttrList) {
	c.openTag(elementName, attrs, reporterOpenTagModeNormal)
}

// OpenTagWithoutOutput forwards to the policy without emitting a tag.
func (c *reporterInputChannel) OpenTagWithoutOutput(elementName string, attrs *AttrList) {
	c.openTag(elementName, attrs, reporterOpenTagModeSuppress)
}

// OpenTagWithoutOutputWithInheritedTextGate forwards to the policy.
func (c *reporterInputChannel) OpenTagWithoutOutputWithInheritedTextGate(
	elementName string, attrs *AttrList) {
	c.openTag(elementName, attrs, reporterOpenTagModeSuppressInheritTextGate)
}

// OpenTagWithoutOutputOrContent forwards to the policy.
func (c *reporterInputChannel) OpenTagWithoutOutputOrContent(
	elementName string, attrs *AttrList) {
	c.openTag(elementName, attrs, reporterOpenTagModeSuppressSubtree)
}

// OpenTagWithSuppressedContent forwards to the policy.
func (c *reporterInputChannel) OpenTagWithSuppressedContent(
	elementName string, attrs *AttrList) {
	c.openTag(elementName, attrs, reporterOpenTagModeEmitSuppressSubtree)
}

// OpenTablePartWithInheritedTextGate forwards to the policy.
func (c *reporterInputChannel) OpenTablePartWithInheritedTextGate(
	elementName string, attrs *AttrList) {
	c.openTag(elementName, attrs, reporterOpenTagModeInheritTextGate)
}

// IsSuppressingOutputAndContent answers for the policy.
func (c *reporterInputChannel) IsSuppressingOutputAndContent() bool {
	p, ok := c.policy.(PushedOutTablePolicy)
	return ok && p.IsSuppressingOutputAndContent()
}

// IsSuppressingText answers for the policy.
func (c *reporterInputChannel) IsSuppressingText() bool {
	p, ok := c.policy.(PushedOutTablePolicy)
	return ok && p.IsSuppressingText()
}

// OpenReopenedTable forwards a synthetic table reopen to the policy.
func (c *reporterInputChannel) OpenReopenedTable(attrs *AttrList) {
	c.openTag("table", attrs, reporterOpenTagModeReopenedTable)
}

// ReopenedTableWasRenamed answers for the policy.
func (c *reporterInputChannel) ReopenedTableWasRenamed() bool {
	p, ok := c.policy.(PushedOutTablePolicy)
	return ok && p.ReopenedTableWasRenamed()
}

// reporterOpenTagMode names the ways the balancer can hand a start tag to this
// channel.
type reporterOpenTagMode int

const (
	reporterOpenTagModeNormal reporterOpenTagMode = iota
	reporterOpenTagModeReopenedTable
	reporterOpenTagModeSuppress
	reporterOpenTagModeSuppressInheritTextGate
	reporterOpenTagModeSuppressSubtree
	reporterOpenTagModeEmitSuppressSubtree
	reporterOpenTagModeInheritTextGate
)

// openTag applies the policy to one start tag and reports what it dropped.
func (c *reporterInputChannel) openTag(
	elementName string, attrs *AttrList, mode reporterOpenTagMode) {
	c.output.openedElementName = ""
	// Copied before the policy runs: it removes rejected attributes from attrs in
	// place, and their values are wanted for the report.
	usesPreparedStart := mode != reporterOpenTagModeReopenedTable &&
		elementName == c.preparedElementName && attrs == c.preparedElementAttrs
	// Balancing the prepared output name can insert or reopen elements before the
	// original input start is emitted.  Keep the prepared start's attribute
	// accounting across those nested events.
	var preparedAccounting *reporterAttributeAccounting
	if c.preparedElementAttrs != nil && !usesPreparedStart {
		preparedAccounting = c.output.saveAttributeAccounting()
	}
	if !usesPreparedStart {
		c.output.expectAttributes(attrs)
	}
	switch mode {
	case reporterOpenTagModeReopenedTable:
		p, ok := c.policy.(PushedOutTablePolicy)
		if !ok || !p.SupportsPushedOutTableOperations() {
			panic("Policy cannot safely reopen a table")
		}
		p.OpenReopenedTable(attrs)
	case reporterOpenTagModeSuppress,
		reporterOpenTagModeSuppressInheritTextGate,
		reporterOpenTagModeSuppressSubtree,
		reporterOpenTagModeEmitSuppressSubtree,
		reporterOpenTagModeInheritTextGate:
		p, ok := c.policy.(PushedOutTablePolicy)
		if !ok || !p.SupportsPushedOutTableOperations() {
			panic("Policy cannot suppress a table-structure tag")
		}
		switch mode {
		case reporterOpenTagModeSuppressSubtree:
			p.OpenTagWithoutOutputOrContent(elementName, attrs)
		case reporterOpenTagModeEmitSuppressSubtree:
			p.OpenTagWithSuppressedContent(elementName, attrs)
		case reporterOpenTagModeInheritTextGate:
			p.OpenTablePartWithInheritedTextGate(elementName, attrs)
		case reporterOpenTagModeSuppressInheritTextGate:
			p.OpenTagWithoutOutputWithInheritedTextGate(elementName, attrs)
		default:
			p.OpenTagWithoutOutput(elementName, attrs)
		}
	default:
		c.policy.OpenTag(elementName, attrs)
	}
	// Gather the notification details to avoid any problems with the listener
	// re-entering the stream event receiver.  This shouldn't occur, but if it
	// does it will be a source of subtle confusing bugs.
	//
	// The tag survived if the policy opened anything in response and the renderer
	// wrote it.  Its name is not compared with the input name: an ElementPolicy
	// may rename an ordinary element, and that renamed element was kept.  A
	// synthetic table reopen is the exception: its policy result is deliberately
	// suppressed unless it remains a table, so it is reported as discarded here.
	discarded := c.output.openedElementName == ""
	c.outputElementNameForLastOpenTag = c.output.openedElementName
	c.output.openedElementName = ""
	// Attributes go unreported with a tag the policy rejected: the tag report
	// covers them.  Not so when the policy allowed the element and dropped it only
	// because none of its attributes survived, or when the renderer refused the
	// tag the policy opened: rejecting them was the policy's decision, and the
	// tag went for another reason.
	attrsRejectedOnTheirOwn := !discarded || c.output.tagRefusedByRenderer
	if p, ok := c.policy.(attributelessSkipPolicy); ok {
		attrsRejectedOnTheirOwn = attrsRejectedOnTheirOwn ||
			p.SkippedLastTagAsAttributeless()
	}
	var discardedAttrs []string
	if attrsRejectedOnTheirOwn {
		discardedAttrs = c.output.discardedAttributes()
	}
	nDiscarded := len(discardedAttrs) / 2
	c.output.clearExpectedAttributes()
	if usesPreparedStart {
		c.preparedElementName = ""
		c.preparedElementAttrs = nil
	}
	// Dispatch notifications to the listener under the name this channel
	// received, which is the canonical name the tag balancer forwards every
	// start tag under and reports its own drops under.
	if discarded {
		c.listener.DiscardedTag(c.context, elementName)
	}
	if nDiscarded != 0 {
		discardedAttrNames := make([]string, nDiscarded)
		for i := 0; i < nDiscarded; i++ {
			discardedAttrNames[i] = discardedAttrs[i*2]
		}
		c.listener.DiscardedAttributes(c.context, elementName, discardedAttrNames)
		for i := 0; i < nDiscarded; i++ {
			c.listener.DiscardedAttribute(
				c.context, elementName, discardedAttrs[i*2], discardedAttrs[i*2+1])
		}
	}
	if preparedAccounting != nil {
		c.output.restoreAttributeAccounting(preparedAccounting)
	}
}

// CloseTag applies the policy to an end tag and reports dropped text.
func (c *reporterInputChannel) CloseTag(elementName string) {
	c.policy.CloseTag(elementName)
	c.dispatchDroppedText()
}

// Text applies the policy to a text chunk and reports dropped text.
func (c *reporterInputChannel) Text(textChunk string) {
	c.policy.Text(textChunk)
	c.dispatchDroppedText()
}

// dispatchDroppedText reports the dropped text outside the policy call that
// decided to drop it.
func (c *reporterInputChannel) dispatchDroppedText() {
	if len(c.pendingDroppedText) != 0 {
		dropped := c.pendingDroppedText
		c.pendingDroppedText = nil
		for i := 0; i < len(dropped); i += 2 {
			c.listener.DiscardedText(c.context, dropped[i], dropped[i+1])
		}
	}
}

// reporterOutputChannel forwards to the renderer, and is one of the library's
// own decorators so that the policy can see the renderer behind it and know what
// it escapes.
type reporterOutputChannel struct {
	receiverWrapper
	// The name of the tag the policy has opened in response to the tag being
	// opened, or "" while it has opened none.
	openedElementName string
	// The attributes on the tag being opened, as original name and value pairs.
	// A list rather than a map: a name repeated on one tag is two attributes,
	// and HTML forbids that, so the sanitizer keeps the first and drops the rest.
	// Collapsing the copies here would leave the surviving one accounting for all
	// of them, and the drops would go unreported.  The values ride along so that
	// the drops can be reported with them.
	expectedAttrs []string
	// Input pairs an attribute policy explicitly rejected.
	rejectedAttrs bitSet
	// Input pairs accounted for by attributes the policy emitted.
	emittedAttrs bitSet
	// Name and value pairs the policy added to the tag, so that no input pair
	// accounts for them, and the renderer then left off.
	addedThenLeftOffAttrs []string
	// True if the renderer refused the tag the policy opened.
	tagRefusedByRenderer bool
}

// reporterAttributeAccounting holds attribute-reporting state saved across a
// nested balancing event.
type reporterAttributeAccounting struct {
	expectedAttrs         []string
	rejectedAttrs         bitSet
	emittedAttrs          bitSet
	addedThenLeftOffAttrs []string
	tagRefusedByRenderer  bool
}

// saveAttributeAccounting snapshots the attribute accounting.
func (o *reporterOutputChannel) saveAttributeAccounting() *reporterAttributeAccounting {
	saved := &reporterAttributeAccounting{
		expectedAttrs:         append([]string(nil), o.expectedAttrs...),
		rejectedAttrs:         bitSet{words: append([]uint64(nil), o.rejectedAttrs.words...)},
		emittedAttrs:          bitSet{words: append([]uint64(nil), o.emittedAttrs.words...)},
		addedThenLeftOffAttrs: append([]string(nil), o.addedThenLeftOffAttrs...),
		tagRefusedByRenderer:  o.tagRefusedByRenderer,
	}
	return saved
}

// restoreAttributeAccounting restores a snapshot.
func (o *reporterOutputChannel) restoreAttributeAccounting(
	saved *reporterAttributeAccounting) {
	o.expectAttributes(&AttrList{Pairs: saved.expectedAttrs})
	o.rejectedAttrs = saved.rejectedAttrs
	o.emittedAttrs = saved.emittedAttrs
	o.addedThenLeftOffAttrs = saved.addedThenLeftOffAttrs
	o.tagRefusedByRenderer = saved.tagRefusedByRenderer
}

// expectAttributes starts accounting for the attributes on one input start tag.
func (o *reporterOutputChannel) expectAttributes(attrs *AttrList) {
	o.expectedAttrs = append(o.expectedAttrs[:0], attrs.Pairs...)
	o.rejectedAttrs.clearAll()
	o.emittedAttrs.clearAll()
	o.addedThenLeftOffAttrs = o.addedThenLeftOffAttrs[:0]
	o.tagRefusedByRenderer = false
}

// refusedOpenedTag records that the renderer wrote no tag for the one the policy
// opened.
func (o *reporterOutputChannel) refusedOpenedTag() {
	o.openedElementName = ""
	o.tagRefusedByRenderer = true
}

// attributeLeftOff records that the renderer left an attribute off the tag it
// wrote.  The input copy that the policy's emitting it accounted for, if any, is
// discarded after all, with the value the author wrote; a pair the policy added
// is reported as the renderer received it.
func (o *reporterOutputChannel) attributeLeftOff(name, value string) {
	for i, n := 0, len(o.expectedAttrs)/2; i < n; i++ {
		if o.emittedAttrs.get(i) && name == o.expectedAttrs[i*2] {
			o.emittedAttrs.clear(i)
			return
		}
	}
	o.addedThenLeftOffAttrs = append(o.addedThenLeftOffAttrs, name, value)
}

// discardedAttribute records one input pair an attribute policy rejected.
func (o *reporterOutputChannel) discardedAttribute(name, value string) {
	for i, n := 0, len(o.expectedAttrs)/2; i < n; i++ {
		pair := i * 2
		if !o.rejectedAttrs.get(i) && !o.emittedAttrs.get(i) &&
			name == o.expectedAttrs[pair] && value == o.expectedAttrs[pair+1] {
			o.rejectedAttrs.set(i)
			return
		}
	}
}

// discardedAttributes returns original pairs not accounted for by emitted
// attributes, then any pairs the policy added and the renderer left off.
func (o *reporterOutputChannel) discardedAttributes() []string {
	n := len(o.expectedAttrs) / 2
	nDiscarded := n - o.emittedAttrs.cardinality() +
		len(o.addedThenLeftOffAttrs)/2
	if nDiscarded == 0 {
		return nil
	}
	discarded := make([]string, nDiscarded*2)
	out := 0
	for i := 0; i < n; i++ {
		if !o.emittedAttrs.get(i) {
			discarded[out] = o.expectedAttrs[i*2]
			discarded[out+1] = o.expectedAttrs[i*2+1]
			out += 2
		}
	}
	discarded = append(discarded[:out], o.addedThenLeftOffAttrs...)
	return discarded
}

// clearExpectedAttributes forgets the accounting for one tag.
func (o *reporterOutputChannel) clearExpectedAttributes() {
	o.expectedAttrs = o.expectedAttrs[:0]
	o.rejectedAttrs.clearAll()
	o.emittedAttrs.clearAll()
	o.addedThenLeftOffAttrs = o.addedThenLeftOffAttrs[:0]
	o.tagRefusedByRenderer = false
}

// listenForDrops has the renderer report what it drops to listener, or to nobody
// when nil, if it is one that can.  The library's own decorator, which a
// postprocessor or a logging wrapper is likely to extend, is seen through.
func (o *reporterOutputChannel) listenForDrops(listener DropListener) {
	r := o.underlying
	r = unwrap(r)
	if renderer, ok := r.(*StreamRenderer); ok {
		renderer.ReportDropsTo(listener)
	}
}

// OpenTag forwards an open tag, remembering the output name.
func (o *reporterOutputChannel) OpenTag(elementName string, attrs *AttrList) {
	o.openedElementName = elementName
	for i, n := 0, len(attrs.Pairs); i < n; i += 2 {
		// Accounts for one copy of the name, so repeats the policy dropped stay
		// behind to be reported.
		o.markFirstEmitted(attrs.Pairs[i])
	}
	o.underlying.OpenTag(elementName, attrs)
}

// markFirstEmitted accounts for the first eligible input copy of an emitted name.
func (o *reporterOutputChannel) markFirstEmitted(name string) {
	for i, n := 0, len(o.expectedAttrs)/2; i < n; i++ {
		if !o.rejectedAttrs.get(i) && !o.emittedAttrs.get(i) &&
			name == o.expectedAttrs[i*2] {
			o.emittedAttrs.set(i)
			return
		}
	}
}
