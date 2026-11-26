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

// HtmlChangeListener receives events when an HTML tag, attribute, or text is
// discarded.  This can be hooked into an intrusion detection system to alert
// code when suspicious HTML passes through the sanitizer.
//
// Note: if a string sanitizes with no change notifications, it is not the case
// that the input string is necessarily safe to use.  Only use the output of the
// sanitizer.  The sanitizer ensures that the output is in a sub-set of HTML that
// commonly used HTML parsers will agree on the meaning of, but the absence of
// notifications does not mean that the input is in such a sub-set, only that it
// does not contain structural features that were removed.
type HtmlChangeListener interface {
	// DiscardedTag is called when a tag is discarded from the input, by the
	// policy, by the tag balancer, or by the renderer.  The tag balancer drops a
	// start tag that would nest the output past its limit, and a form start tag
	// a browser ignores because its form element pointer is already set.  The
	// renderer writes no tag whose name is not one HTML allows, which an
	// element policy can produce by renaming, and none that arrives inside
	// literal content it is writing, such as the tags inside an element a
	// policy renamed into a style.  Its drops are reported under the same
	// conditions as its dropped text.
	//
	// ElementName is the tag's name as a policy is asked about it: lower case
	// unless it is a namespaced or mixed-case SVG or MathML name, however the
	// input or a pre-processor spelled it.  A tag the renderer drops is named
	// as the policy emitted it.
	DiscardedTag(context interface{}, elementName string)

	// DiscardedAttributes is called when attributes are discarded from a tag
	// that the policy allowed.
	//
	// Usually the tag itself survives without them.  When every attribute is
	// rejected and the element is one the policy skips when it has none, the
	// default set unless AllowWithoutAttributes or DisallowWithoutAttributes
	// said otherwise, the tag is discarded as a consequence: DiscardedTag
	// reports the tag, and this method still reports the attributes, since
	// rejecting them is what the policy did.  Attributes on a tag that the
	// policy did not allow are not reported; DiscardedTag covers the whole tag.
	// An attribute the renderer leaves off a tag it writes, because its name is
	// not one HTML allows, is reported here too, under the same conditions as
	// the renderer's dropped text.
	//
	// A repeated attribute name counts once per dropped copy.
	DiscardedAttributes(context interface{}, tagName string, attributeNames []string)

	// DiscardedAttribute is called once for each attribute named in a
	// DiscardedAttributes report, after that report, with the value the
	// attribute had in the input.
	//
	// The value is as the author wrote it, after character references have been
	// decoded, and has not been vetted by any policy, so treat it as untrusted.
	DiscardedAttribute(context interface{}, tagName, attributeName, attributeValue string)

	// DiscardedText is called when text is discarded from an element the policy
	// kept.
	//
	// The policy removes tag-shaped ranges from literal content such as
	// "<style>x<div>y</div></style>", because a browser would receive those
	// ranges as markup without their passing through element and attribute
	// policies.  The renderer may instead drop all the remaining content when a
	// browser would read it differently, such as a --> with no <!-- before it.
	//
	// Text inside a discarded element is not reported here; the DiscardedTag
	// report covers it.  Policy drops are reported with any output receiver.
	// Renderer drops are reported only with a renderer, seen through any
	// decorators around it; Sanitize always uses one.
	//
	// One input text chunk may result in multiple calls.  Callers must not rely
	// on the boundaries between calls.  Treat the text as untrusted; it may
	// contain markup or scripts.
	DiscardedText(context interface{}, elementName, text string)
}

// htmlChangeReporter sits between the HTML parser, the policy, and the renderer
// so that it can report dropped elements, attributes and text to an
// HtmlChangeListener.
//
// The renderer receives events from the policy unchanged, but the reporter
// notices differences between the events from the lexer and those from the
// policy, and receives notice of text the policy or renderer drops.
type htmlChangeReporter struct {
	output *changeReporterOutputChannel
	input  *changeReporterInputChannel
}

func newHtmlChangeReporter(renderer htmlStreamEventReceiver, listener HtmlChangeListener, context interface{}) *htmlChangeReporter {
	r := &htmlChangeReporter{}
	r.output = newChangeReporterOutputChannel(renderer)
	r.input = newChangeReporterInputChannel(r.output, listener, context)
	return r
}

// setPolicy associates an input channel.  The reporter receives events and
// forwards them to the policy.
func (r *htmlChangeReporter) setPolicy(p policy) {
	r.input.policy = p
}

// getWrappedRenderer returns the underlying renderer.
func (r *htmlChangeReporter) getWrappedRenderer() htmlStreamEventReceiver {
	return r.output
}

// getWrappedPolicy returns the underlying policy.
func (r *htmlChangeReporter) getWrappedPolicy() policy {
	return r.input
}

// attributelessSkipPolicy is implemented by a policy that can say, after an
// openTag, whether it allowed the element but emitted no tag because every
// attribute had been rejected and the element is skipped when it has none.
// Attributes rejected from such an element are the policy's doing and are
// reported; attributes on a rejected element go with it and are not.
type attributelessSkipPolicy interface {
	skippedLastTagAsAttributeless() bool
}

// droppedTextSource is implemented by a policy that can report text it drops
// after keeping the element that contained it.
type droppedTextSource interface {
	// reportDroppedTextTo sends dropped text to listener, or to nobody when nil.
	reportDroppedTextTo(listener droppedTextListener)
}

// discardedAttributeSource is implemented by a policy that can identify
// attribute-policy rejections.
type discardedAttributeSource interface {
	// reportDiscardedAttributesTo sends rejections to listener, or to nobody
	// when nil.
	reportDiscardedAttributesTo(listener discardedAttributeListener)
}

// changeReporterOpenTagMode tells one openTag how to treat the tag it is
// handed.
type changeReporterOpenTagMode int

const (
	changeReporterOpenTagNormal changeReporterOpenTagMode = iota
	changeReporterOpenTagReopenedTable
	changeReporterOpenTagSuppress
	changeReporterOpenTagSuppressInheritTextGate
	changeReporterOpenTagSuppressSubtree
	changeReporterOpenTagEmitSuppressSubtree
	changeReporterOpenTagInheritTextGate
)

// changeReporterInputChannel forwards parse events to the policy and reports
// what the policy and renderer drop.
type changeReporterInputChannel struct {
	policy   policy
	output   *changeReporterOutputChannel
	context  interface{}
	listener HtmlChangeListener
	// pendingDroppedText holds alternating element names and text, gathered
	// before user callbacks.
	pendingDroppedText []string
	// lastOpenTagOutputName is the output name produced in response to the most
	// recent input start tag.
	lastOpenTagOutputName string
	// preparedElementName is the start whose policy result was prepared before
	// balancing output context.
	preparedElementName  string
	preparedElementAttrs []string
}

func newChangeReporterInputChannel(output *changeReporterOutputChannel, listener HtmlChangeListener, context interface{}) *changeReporterInputChannel {
	return &changeReporterInputChannel{
		output:   output,
		context:  context,
		listener: listener,
	}
}

// nestingLimitReached hears from the tag balancer, which sits upstream of this
// channel, so a tag it drops for exceeding the nesting limit never reaches the
// policy and would otherwise go unreported.  It tells us directly instead, under
// the canonical name it forwards every start tag under.  The same goes for a
// form start it ignores because the browser's form element pointer is set.
func (c *changeReporterInputChannel) nestingLimitReached(canonElementName string) {
	c.listener.DiscardedTag(c.context, canonElementName)
}

// suppressesTextWhenDropped answers for the policy: before dropping a start
// tag at the limit, the balancer asks whether the element's text is suppressed,
// and the policy that knows sits behind this channel.
func (c *changeReporterInputChannel) suppressesTextWhenDropped(canonElementName string) bool {
	if p, ok := c.policy.(textSuppressionPolicy); ok {
		return p.suppressesTextWhenDropped(canonElementName)
	}
	return false
}

// droppedText hears from the renderer, which sits downstream and drops literal
// content it cannot emit without a browser reading it differently.
func (c *changeReporterInputChannel) droppedText(elementName, text string) {
	c.pendingDroppedText = append(c.pendingDroppedText, elementName, text)
}

// droppedTag hears that the renderer refused a start tag whose name it cannot
// write or that arrives inside literal content, after the policy has opened it.
// No tag came out, so the input tag was discarded, and the report below says so;
// the end tag the renderer refuses later is the same loss.
func (c *changeReporterInputChannel) droppedTag(elementName string) {
	c.output.refusedOpenedTag()
}

// droppedAttribute hears that the renderer left an attribute whose name it
// cannot write off a tag it does write.  The policy's own accounting had counted
// it as emitted; this returns it to the discarded.
func (c *changeReporterInputChannel) droppedAttribute(elementName, name, value string) {
	c.output.attributeLeftOff(name, value)
}

// outputElementNameForLastOpenTag mirrors the policy's own stack, so this
// answers from the policy when it can say, not from what reached the renderer: a
// postprocessor between them can filter that, and attaching a listener must not
// change how the output is balanced.
func (c *changeReporterInputChannel) outputElementNameForLastOpenTag() string {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.outputElementNameForLastOpenTag()
	}
	return c.lastOpenTagOutputName
}

func (c *changeReporterInputChannel) outputElementForLastOpenTagUsedForeignContentRules() bool {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.outputElementForLastOpenTagUsedForeignContentRules()
	}
	return false
}

func (c *changeReporterInputChannel) outputSelectRetiredForLastOpenTag() bool {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.outputSelectRetiredForLastOpenTag()
	}
	return false
}

func (c *changeReporterInputChannel) inputSelectRetiredForLastOpenTag() bool {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.inputSelectRetiredForLastOpenTag()
	}
	return false
}

func (c *changeReporterInputChannel) hasOpenHtmlOutputSelect() bool {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.hasOpenHtmlOutputSelect()
	}
	return false
}

func (c *changeReporterInputChannel) hasOpenHtmlOutputListItem() bool {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.hasOpenHtmlOutputListItem()
	}
	return false
}

func (c *changeReporterInputChannel) hasOpenHtmlOutputList() bool {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.hasOpenHtmlOutputList()
	}
	return false
}

func (c *changeReporterInputChannel) outputNestingDepth() int {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.outputNestingDepth()
	}
	return 0
}

func (c *changeReporterInputChannel) outputContainerElementName() string {
	if p, ok := c.policy.(openTagOutputPolicy); ok {
		return p.outputContainerElementName()
	}
	return ""
}

func (c *changeReporterInputChannel) supportsPushedOutTableOperations() bool {
	t, ok := c.policy.(pushedOutTablePolicy)
	return ok && t.supportsPushedOutTableOperations()
}

func (c *changeReporterInputChannel) isOutputInForeignContent() bool {
	if t, ok := c.policy.(pushedOutTablePolicy); ok {
		return t.isOutputInForeignContent()
	}
	return false
}

func (c *changeReporterInputChannel) outputForeignContentRootName() string {
	if t, ok := c.policy.(pushedOutTablePolicy); ok {
		return t.outputForeignContentRootName()
	}
	return ""
}

func (c *changeReporterInputChannel) outputStartTagUsesForeignContentRules(elementName string, attrs []string) bool {
	if t, ok := c.policy.(pushedOutTablePolicy); ok {
		return t.outputStartTagUsesForeignContentRules(elementName, attrs)
	}
	return false
}

func (c *changeReporterInputChannel) outputTemplateStartTagUsesForeignContentRules(elementName string, attrs []string) bool {
	if t, ok := c.policy.(pushedOutTablePolicy); ok {
		return t.outputTemplateStartTagUsesForeignContentRules(elementName, attrs)
	}
	return false
}

func (c *changeReporterInputChannel) outputStartTagUsesHtmlIntegrationPointRules(elementName string, attrs []string) bool {
	if t, ok := c.policy.(pushedOutTablePolicy); ok {
		return t.outputStartTagUsesHtmlIntegrationPointRules(elementName, attrs)
	}
	return false
}

func (c *changeReporterInputChannel) isSuppressingOutputAndContent() bool {
	if t, ok := c.policy.(pushedOutTablePolicy); ok {
		return t.isSuppressingOutputAndContent()
	}
	return false
}

func (c *changeReporterInputChannel) isSuppressingText() bool {
	if t, ok := c.policy.(pushedOutTablePolicy); ok {
		return t.isSuppressingText()
	}
	return false
}

func (c *changeReporterInputChannel) reopenedTableWasRenamed() bool {
	if t, ok := c.policy.(pushedOutTablePolicy); ok {
		return t.reopenedTableWasRenamed()
	}
	return false
}

func (c *changeReporterInputChannel) formStartTagUsesTableRules() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.formStartTagUsesTableRules()
	}
	return false
}

func (c *changeReporterInputChannel) outputFormElementPointerIsSet() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.outputFormElementPointerIsSet()
	}
	return false
}

func (c *changeReporterInputChannel) clearFormPointerWithBalancedPair() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.clearFormPointerWithBalancedPair()
	}
	return false
}

func (c *changeReporterInputChannel) retireOutputSelectForHtmlStart() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.retireOutputSelectForHtmlStart()
	}
	return false
}

func (c *changeReporterInputChannel) retireOutputTableForForm(allowInputTable bool) bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.retireOutputTableForForm(allowInputTable)
	}
	return false
}

func (c *changeReporterInputChannel) prepareForFormStart(attrs []string) (bool, []string) {
	if _, ok := c.policy.(formPointerPolicy); !ok {
		return false, attrs
	}
	if c.preparedElementAttrs != nil {
		panic("A start tag is already prepared")
	}
	// Attribute policies run during preparation.  Snapshot first so the later
	// open call reports the attributes they removed exactly once.
	c.output.expectAttributes(attrs)
	c.preparedElementName = "form"
	emitsHtml, adjustedAttrs := c.policy.(formPointerPolicy).prepareForFormStart(attrs)
	c.preparedElementAttrs = adjustedAttrs
	return emitsHtml, adjustedAttrs
}

func (c *changeReporterInputChannel) prepareForStartTag(elementName string, attrs []string) (string, []string) {
	if _, ok := c.policy.(formPointerPolicy); !ok {
		return "", attrs
	}
	if c.preparedElementAttrs != nil {
		panic("A start tag is already prepared")
	}
	// Attribute policies run during preparation.  Snapshot first so the later
	// open call reports the attributes they removed exactly once.
	c.output.expectAttributes(attrs)
	c.preparedElementName = elementName
	outputName, adjustedAttrs := c.policy.(formPointerPolicy).prepareForStartTag(elementName, attrs)
	c.preparedElementAttrs = adjustedAttrs
	return outputName, adjustedAttrs
}

func (c *changeReporterInputChannel) isInKeptLiteralElement() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.isInKeptLiteralElement()
	}
	return false
}

func (c *changeReporterInputChannel) preparedFormStartWillEmitAsHtml() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.preparedFormStartWillEmitAsHtml()
	}
	return false
}

func (c *changeReporterInputChannel) discardPreparedFormStart() {
	c.preparedElementName = ""
	c.preparedElementAttrs = nil
	if p, ok := c.policy.(formPointerPolicy); ok {
		p.discardPreparedFormStart()
	}
}

func (c *changeReporterInputChannel) openRetiredFormTextContext() {
	if p, ok := c.policy.(formPointerPolicy); ok {
		p.openRetiredFormTextContext()
	}
}

func (c *changeReporterInputChannel) pushOutTableAroundRetiredForm() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.pushOutTableAroundRetiredForm()
	}
	return false
}

func (c *changeReporterInputChannel) closeRetiredFormTextContext() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.closeRetiredFormTextContext()
	}
	return false
}

func (c *changeReporterInputChannel) hasRetiredFormTextContext() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.hasRetiredFormTextContext()
	}
	return false
}

func (c *changeReporterInputChannel) retiredFormTextContextAllowsEndTag() bool {
	if p, ok := c.policy.(formPointerPolicy); ok {
		return p.retiredFormTextContextAllowsEndTag()
	}
	return true
}

func (c *changeReporterInputChannel) prepareOutputForHtmlStart(adjustedElementName string, attrs []string) {
	if p, ok := c.policy.(formPointerPolicy); ok {
		p.prepareOutputForHtmlStart(adjustedElementName, attrs)
	}
}

func (c *changeReporterInputChannel) openDocument() {
	c.pendingDroppedText = c.pendingDroppedText[:0]
	c.lastOpenTagOutputName = ""
	c.preparedElementName = ""
	c.preparedElementAttrs = nil
	c.policy.openDocument()
	if p, ok := c.policy.(droppedTextSource); ok {
		p.reportDroppedTextTo(c)
	}
	if p, ok := c.policy.(discardedAttributeSource); ok {
		p.reportDiscardedAttributesTo(c.output)
	}
	// The renderer decides on its own to drop literal content it cannot emit, a
	// tag it cannot write and an attribute it cannot write, so it has to tell us;
	// any other receiver keeps that to itself.  Bound once the renderer has
	// opened the document, which forgets any earlier listener, and for this
	// document only, so that a renderer reused without this reporter does not go
	// on reporting to it.
	c.output.listenForDrops(c)
}

func (c *changeReporterInputChannel) closeDocument() {
	// Closing may flush and drop pending literal content, so listen until the
	// renderer is done.
	c.policy.closeDocument()
	if p, ok := c.policy.(droppedTextSource); ok {
		p.reportDroppedTextTo(nil)
	}
	if p, ok := c.policy.(discardedAttributeSource); ok {
		p.reportDiscardedAttributesTo(nil)
	}
	c.output.listenForDrops(nil)
	c.dispatchDroppedText()
	c.preparedElementName = ""
	c.preparedElementAttrs = nil
}

func (c *changeReporterInputChannel) openTag(elementName string, attrs []string) {
	c.openTagMode(elementName, attrs, changeReporterOpenTagNormal)
}

func (c *changeReporterInputChannel) openTagWithoutOutput(elementName string, attrs []string) {
	c.openTagMode(elementName, attrs, changeReporterOpenTagSuppress)
}

func (c *changeReporterInputChannel) openTagWithoutOutputWithInheritedTextGate(elementName string, attrs []string) {
	c.openTagMode(elementName, attrs, changeReporterOpenTagSuppressInheritTextGate)
}

func (c *changeReporterInputChannel) openTagWithoutOutputOrContent(elementName string, attrs []string) {
	c.openTagMode(elementName, attrs, changeReporterOpenTagSuppressSubtree)
}

func (c *changeReporterInputChannel) openTagWithSuppressedContent(elementName string, attrs []string) {
	c.openTagMode(elementName, attrs, changeReporterOpenTagEmitSuppressSubtree)
}

func (c *changeReporterInputChannel) openTablePartWithInheritedTextGate(elementName string, attrs []string) {
	c.openTagMode(elementName, attrs, changeReporterOpenTagInheritTextGate)
}

func (c *changeReporterInputChannel) openReopenedTable(attrs []string) {
	c.openTagMode("table", attrs, changeReporterOpenTagReopenedTable)
}

func (c *changeReporterInputChannel) openTagMode(elementName string, attrs []string, mode changeReporterOpenTagMode) {
	c.output.openedElementName = ""
	// Copied before the policy runs: it removes rejected attributes from attrs
	// in place, and their values are wanted for the report.
	usesPreparedStart := mode != changeReporterOpenTagReopenedTable &&
		elementName == c.preparedElementName &&
		sameAttrs(attrs, c.preparedElementAttrs)
	// Balancing the prepared output name can insert or reopen elements before
	// the original input start is emitted.  Keep the prepared start's attribute
	// accounting across those nested events.
	var preparedAccounting *changeReporterAttributeAccounting
	if c.preparedElementAttrs != nil && !usesPreparedStart {
		preparedAccounting = c.output.saveAttributeAccounting()
	}
	if !usesPreparedStart {
		c.output.expectAttributes(attrs)
	}
	switch mode {
	case changeReporterOpenTagReopenedTable:
		t, ok := c.policy.(pushedOutTablePolicy)
		if !ok || !t.supportsPushedOutTableOperations() {
			panic("Policy cannot safely reopen a table")
		}
		t.openReopenedTable(attrs)
	case changeReporterOpenTagSuppress,
		changeReporterOpenTagSuppressInheritTextGate,
		changeReporterOpenTagSuppressSubtree,
		changeReporterOpenTagEmitSuppressSubtree,
		changeReporterOpenTagInheritTextGate:
		t, ok := c.policy.(pushedOutTablePolicy)
		if !ok || !t.supportsPushedOutTableOperations() {
			panic("Policy cannot suppress a table-structure tag")
		}
		switch mode {
		case changeReporterOpenTagSuppressSubtree:
			t.openTagWithoutOutputOrContent(elementName, attrs)
		case changeReporterOpenTagEmitSuppressSubtree:
			t.openTagWithSuppressedContent(elementName, attrs)
		case changeReporterOpenTagInheritTextGate:
			t.openTablePartWithInheritedTextGate(elementName, attrs)
		case changeReporterOpenTagSuppressInheritTextGate:
			t.openTagWithoutOutputWithInheritedTextGate(elementName, attrs)
		default:
			t.openTagWithoutOutput(elementName, attrs)
		}
	default:
		c.policy.openTag(elementName, attrs)
	}
	{
		// Gather the notification details to avoid any problems with the
		// listener re-entering the stream event receiver.  This shouldn't occur,
		// but if it does it will be a source of subtle confusing bugs.
		//
		// The tag survived if the policy opened anything in response and the
		// renderer wrote it.  Its name is not compared with the input name: an
		// element policy may rename an ordinary element, and that renamed element
		// was kept.  A synthetic table reopen is the exception: its policy result
		// is deliberately suppressed unless it remains a table, so it is reported
		// as discarded here.
		discarded := c.output.openedElementName == ""
		c.lastOpenTagOutputName = c.output.openedElementName
		c.output.openedElementName = ""
		// Attributes go unreported with a tag the policy rejected: the tag report
		// covers them.  Not so when the policy allowed the element and dropped it
		// only because none of its attributes survived, or when the renderer
		// refused the tag the policy opened: rejecting them was the policy's
		// decision, and the tag went for another reason.
		attrsRejectedOnTheirOwn := !discarded || c.output.tagRefusedByRenderer
		if !attrsRejectedOnTheirOwn {
			if p, ok := c.policy.(attributelessSkipPolicy); ok {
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
}

func (c *changeReporterInputChannel) closeTag(elementName string) {
	c.policy.closeTag(elementName)
	c.dispatchDroppedText()
}

func (c *changeReporterInputChannel) text(textChunk string) {
	c.policy.text(textChunk)
	c.dispatchDroppedText()
}

// dispatchDroppedText dispatches outside the policy call that decided to drop
// the text.
func (c *changeReporterInputChannel) dispatchDroppedText() {
	if len(c.pendingDroppedText) != 0 {
		dropped := c.pendingDroppedText
		c.pendingDroppedText = nil
		for i := 0; i < len(dropped); i += 2 {
			c.listener.DiscardedText(c.context, dropped[i], dropped[i+1])
		}
	}
}

// changeReporterAttributeAccounting is attribute-reporting state saved across a
// nested balancing event.
type changeReporterAttributeAccounting struct {
	expectedAttrs         []string
	rejectedAttrs         *bitSet
	emittedAttrs          *bitSet
	addedThenLeftOffAttrs []string
	tagRefusedByRenderer  bool
}

// changeReporterOutputChannel forwards to the renderer, and is one of the
// library's own decorators so that the policy can see the renderer behind it
// and know what it escapes.
type changeReporterOutputChannel struct {
	sink htmlStreamEventReceiver
	// openedElementName is the name of the tag the policy has opened in response
	// to the tag being opened, or "" while it has opened none.
	openedElementName string
	// expectedAttrs holds the attributes on the tag being opened, as original
	// name and value pairs.  A list rather than a map: a name repeated on one tag
	// is two attributes, and HTML forbids that, so the sanitizer keeps the first
	// and drops the rest.  Collapsing the copies here would leave the surviving
	// one accounting for all of them, and the drops would go unreported.  The
	// values ride along so that the drops can be reported with them.
	expectedAttrs []string
	// rejectedAttrs holds input pairs an attribute policy explicitly rejected.
	rejectedAttrs *bitSet
	// emittedAttrs holds input pairs accounted for by attributes the policy
	// emitted.
	emittedAttrs *bitSet
	// addedThenLeftOffAttrs holds name and value pairs the policy added to the
	// tag, so that no input pair accounts for them, and the renderer then left
	// off.
	addedThenLeftOffAttrs []string
	// tagRefusedByRenderer records that the renderer refused the tag the policy
	// opened.
	tagRefusedByRenderer bool
}

func newChangeReporterOutputChannel(renderer htmlStreamEventReceiver) *changeReporterOutputChannel {
	return &changeReporterOutputChannel{
		sink:          renderer,
		rejectedAttrs: newBitSet(64),
		emittedAttrs:  newBitSet(64),
	}
}

// underlying returns the receiver this channel forwards to, so that a policy
// above it can see the renderer behind the reporter and know what it escapes.
func (o *changeReporterOutputChannel) underlying() htmlStreamEventReceiver {
	return o.sink
}

// expectAttributes starts accounting for the attributes on one input start tag.
func (o *changeReporterOutputChannel) expectAttributes(attrs []string) {
	o.expectedAttrs = o.expectedAttrs[:0]
	o.expectedAttrs = append(o.expectedAttrs, attrs...)
	o.rejectedAttrs.clearAll()
	o.emittedAttrs.clearAll()
	o.addedThenLeftOffAttrs = o.addedThenLeftOffAttrs[:0]
	o.tagRefusedByRenderer = false
}

func (o *changeReporterOutputChannel) saveAttributeAccounting() *changeReporterAttributeAccounting {
	return &changeReporterAttributeAccounting{
		expectedAttrs:         append([]string{}, o.expectedAttrs...),
		rejectedAttrs:         o.rejectedAttrs.clone(),
		emittedAttrs:          o.emittedAttrs.clone(),
		addedThenLeftOffAttrs: append([]string{}, o.addedThenLeftOffAttrs...),
		tagRefusedByRenderer:  o.tagRefusedByRenderer,
	}
}

func (o *changeReporterOutputChannel) restoreAttributeAccounting(saved *changeReporterAttributeAccounting) {
	o.expectedAttrs = o.expectedAttrs[:0]
	o.expectedAttrs = append(o.expectedAttrs, saved.expectedAttrs...)
	o.rejectedAttrs = saved.rejectedAttrs.clone()
	o.emittedAttrs = saved.emittedAttrs.clone()
	o.addedThenLeftOffAttrs = o.addedThenLeftOffAttrs[:0]
	o.addedThenLeftOffAttrs = append(o.addedThenLeftOffAttrs, saved.addedThenLeftOffAttrs...)
	o.tagRefusedByRenderer = saved.tagRefusedByRenderer
}

// refusedOpenedTag records that the renderer wrote no tag for the one the policy
// opened.
func (o *changeReporterOutputChannel) refusedOpenedTag() {
	o.openedElementName = ""
	o.tagRefusedByRenderer = true
}

// attributeLeftOff records that the renderer left an attribute off the tag it
// wrote.  The input copy that the policy's emitting it accounted for, if any, is
// discarded after all, with the value the author wrote; a pair the policy added
// is reported as the renderer received it.
func (o *changeReporterOutputChannel) attributeLeftOff(name, value string) {
	n := len(o.expectedAttrs) / 2
	for i := 0; i < n; i++ {
		if o.emittedAttrs.get(i) && name == o.expectedAttrs[i*2] {
			o.emittedAttrs.clear(i)
			return
		}
	}
	o.addedThenLeftOffAttrs = append(o.addedThenLeftOffAttrs, name, value)
}

// discardedAttribute hears the exact input attributes an attribute policy
// rejected.
func (o *changeReporterOutputChannel) discardedAttribute(name, value string) {
	n := len(o.expectedAttrs) / 2
	for i := 0; i < n; i++ {
		pair := i * 2
		if !o.rejectedAttrs.get(i) && !o.emittedAttrs.get(i) &&
			name == o.expectedAttrs[pair] &&
			value == o.expectedAttrs[pair+1] {
			o.rejectedAttrs.set(i)
			return
		}
	}
}

// discardedAttributes returns original pairs not accounted for by emitted
// attributes, then any pairs the policy added and the renderer left off.
func (o *changeReporterOutputChannel) discardedAttributes() []string {
	n := len(o.expectedAttrs) / 2
	nDiscarded := n - o.emittedAttrs.cardinality() + len(o.addedThenLeftOffAttrs)/2
	if nDiscarded == 0 {
		return nil
	}
	discarded := make([]string, 0, nDiscarded*2)
	for i := 0; i < n; i++ {
		if !o.emittedAttrs.get(i) {
			discarded = append(discarded, o.expectedAttrs[i*2], o.expectedAttrs[i*2+1])
		}
	}
	discarded = append(discarded, o.addedThenLeftOffAttrs...)
	return discarded
}

func (o *changeReporterOutputChannel) clearExpectedAttributes() {
	o.expectedAttrs = o.expectedAttrs[:0]
	o.rejectedAttrs.clearAll()
	o.emittedAttrs.clearAll()
	o.addedThenLeftOffAttrs = o.addedThenLeftOffAttrs[:0]
	o.tagRefusedByRenderer = false
}

// listenForDrops has the renderer report what it drops to listener, or to nobody
// when nil, if it is one that can.  The library's own decorator, which a
// postprocessor or a logging wrapper is likely to extend, is seen through.
func (o *changeReporterOutputChannel) listenForDrops(listener dropListener) {
	r := o.sink
	for {
		wrapper, ok := r.(htmlStreamEventReceiverWrapper)
		if !ok {
			break
		}
		r = wrapper.underlying()
	}
	if renderer, ok := r.(*htmlStreamRenderer); ok {
		renderer.reportDropsTo(listener)
	}
}

func (o *changeReporterOutputChannel) openDocument() {
	o.sink.openDocument()
}

func (o *changeReporterOutputChannel) closeDocument() {
	o.sink.closeDocument()
}

func (o *changeReporterOutputChannel) openTag(elementName string, attrs []string) {
	o.openedElementName = elementName
	for i := 0; i < len(attrs); i += 2 {
		// Accounts for one copy of the name, so repeats the policy dropped stay
		// behind to be reported.
		o.markFirstEmitted(attrs[i])
	}
	o.sink.openTag(elementName, attrs)
}

func (o *changeReporterOutputChannel) closeTag(elementName string) {
	o.sink.closeTag(elementName)
}

func (o *changeReporterOutputChannel) text(text string) {
	o.sink.text(text)
}

// markFirstEmitted accounts for the first eligible input copy of an emitted
// name.
func (o *changeReporterOutputChannel) markFirstEmitted(name string) {
	n := len(o.expectedAttrs) / 2
	for i := 0; i < n; i++ {
		if !o.rejectedAttrs.get(i) && !o.emittedAttrs.get(i) &&
			name == o.expectedAttrs[i*2] {
			o.emittedAttrs.set(i)
			return
		}
	}
}
