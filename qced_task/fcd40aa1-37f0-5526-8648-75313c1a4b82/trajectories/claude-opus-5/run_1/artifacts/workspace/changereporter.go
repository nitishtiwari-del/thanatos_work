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

// ChangeListener is told about the elements, attributes and text that a
// policy drops.  The context value is the one handed to the sanitize call,
// which lets one listener serve several sanitizations.
type ChangeListener interface {
	// DiscardedTag is called with the name of an element whose start tag the
	// policy did not write.
	DiscardedTag(context any, elementName string)
	// DiscardedAttributes is called with the names of the attributes that the
	// policy did not write on a tag it wrote.
	DiscardedAttributes(context any, tagName string, attributeNames ...string)
	// DiscardedAttribute is called with each attribute, and its value, that
	// the policy did not write on a tag it wrote.
	DiscardedAttribute(context any, tagName, attributeName, attributeValue string)
	// DiscardedText is called with the literal content that the policy
	// filtered out of an element it kept.
	DiscardedText(context any, elementName, text string)
}

// ChangeReporter sits between a sanitizer policy and the renderer it writes
// to and reports to a ChangeListener everything the policy and the renderer
// leave out.
type ChangeReporter struct {
	output *reporterOutputChannel
	input  *reporterInputChannel
}

// NewChangeReporter returns a reporter that writes to renderer and reports to
// listener, passing it context with each report.
func NewChangeReporter(renderer StreamEventReceiver, listener ChangeListener, context any) *ChangeReporter {
	output := &reporterOutputChannel{}
	output.Underlying = renderer
	input := &reporterInputChannel{output: output, listener: listener, context: context}
	return &ChangeReporter{output: output, input: input}
}

// SetPolicy sets the policy whose drops are reported.  It is the policy built
// to write to WrappedRenderer.
func (r *ChangeReporter) SetPolicy(policy Policy) {
	r.input.policy = policy
}

// WrappedRenderer is the receiver the policy must write to for the reporter
// to see what the renderer leaves out.
func (r *ChangeReporter) WrappedRenderer() StreamEventReceiver { return r.output }

// WrappedPolicy is the policy to hand the document, which reports what the
// policy it wraps drops.
func (r *ChangeReporter) WrappedPolicy() Policy { return r.input }

// attributelessSkipPolicy is implemented by a policy that can say whether it
// skipped a start tag only because the tag had no attributes.
type attributelessSkipPolicy interface {
	skippedLastTagAsAttributeless() bool
}

// droppedTextSource is implemented by a policy that can report the literal
// content it filters out.
type droppedTextSource interface {
	// reportDroppedTextTo sends dropped text to listener, or to nobody when
	// nil.
	reportDroppedTextTo(listener droppedTextListener)
}

// discardedAttributeSource is implemented by a policy that can identify the
// attributes its attribute policies reject.
type discardedAttributeSource interface {
	// reportDiscardedAttributesTo sends rejections to listener, or to nobody
	// when nil.
	reportDiscardedAttributesTo(listener discardedAttributeListener)
}

// reporterInputChannel is the policy the document is handed.  It forwards
// each event to the wrapped policy and reports what that policy drops.
type reporterInputChannel struct {
	policy  Policy
	output  *reporterOutputChannel
	context any
	// listener is told about every drop.
	listener ChangeListener
	// pendingDroppedText alternates element names and text, gathered before
	// the listener is called.
	pendingDroppedText []string
	// outputElementNameForLastOpenTagValue is the output name produced in
	// response to the most recent input start tag.
	outputElementNameForLastOpenTagValue *string
}

// nestingLimitReached reports an element dropped because the output would
// otherwise nest too deeply.
func (c *reporterInputChannel) nestingLimitReached(canonElementName string) {
	c.listener.DiscardedTag(c.context, canonElementName)
}

// suppressesTextWhenDropped asks the wrapped policy whether dropping the
// element's start tag also drops its text.
func (c *reporterInputChannel) suppressesTextWhenDropped(canonElementName string) bool {
	if p, ok := c.policy.(textSuppressionPolicy); ok {
		return p.suppressesTextWhenDropped(canonElementName)
	}
	return false
}

// droppedText gathers literal content the policy filtered out, to report once
// the policy call that dropped it has returned.
func (c *reporterInputChannel) droppedText(elementName, text string) {
	c.pendingDroppedText = append(c.pendingDroppedText, elementName, text)
}

// droppedTag notes that the renderer wrote no tag for the one the policy
// opened.
func (c *reporterInputChannel) droppedTag(elementName string) {
	c.output.refusedOpenedTag()
}

// droppedAttribute notes an attribute that the renderer left off a tag it
// wrote.
func (c *reporterInputChannel) droppedAttribute(elementName, name, value string) {
	c.output.attributeLeftOff(name, value)
}

// outputElementNameForLastOpenTag is the name the output used for the most
// recent start tag, if any.
func (c *reporterInputChannel) outputElementNameForLastOpenTag() *string {
	if p, ok := c.policy.(interface{ outputElementNameForLastOpenTag() *string }); ok {
		return p.outputElementNameForLastOpenTag()
	}
	return c.outputElementNameForLastOpenTagValue
}

// OpenDocument starts the document and starts listening for drops.
func (c *reporterInputChannel) OpenDocument() {
	c.pendingDroppedText = c.pendingDroppedText[:0]
	c.outputElementNameForLastOpenTagValue = nil
	c.policy.OpenDocument()
	if p, ok := c.policy.(droppedTextSource); ok {
		p.reportDroppedTextTo(c)
	}
	if p, ok := c.policy.(discardedAttributeSource); ok {
		p.reportDiscardedAttributesTo(c.output)
	}
	c.output.listenForDrops(c)
}

// CloseDocument ends the document and stops listening for drops.
func (c *reporterInputChannel) CloseDocument() {
	c.policy.CloseDocument()
	if p, ok := c.policy.(droppedTextSource); ok {
		p.reportDroppedTextTo(nil)
	}
	if p, ok := c.policy.(discardedAttributeSource); ok {
		p.reportDiscardedAttributesTo(nil)
	}
	c.output.listenForDrops(nil)
	c.dispatchDroppedText()
}

// OpenTag forwards a start tag and reports what the policy left out of it.
func (c *reporterInputChannel) OpenTag(elementName string, attrs []string) {
	c.output.openedElementName = nil
	c.output.expectAttributes(attrs)
	c.policy.OpenTag(elementName, attrs)
	discarded := c.output.openedElementName == nil
	c.outputElementNameForLastOpenTagValue = c.output.openedElementName
	c.output.openedElementName = nil
	attrsRejectedOnTheirOwn := !discarded || c.output.tagRefusedByRenderer
	if !attrsRejectedOnTheirOwn {
		if p, ok := c.policy.(attributelessSkipPolicy); ok && p.skippedLastTagAsAttributeless() {
			attrsRejectedOnTheirOwn = true
		}
	}
	var discardedAttrs []string
	if attrsRejectedOnTheirOwn {
		discardedAttrs = c.output.discardedAttributes()
	}
	nDiscarded := len(discardedAttrs) / 2
	c.output.clearExpectedAttributes()
	if discarded {
		c.listener.DiscardedTag(c.context, elementName)
	}
	if nDiscarded != 0 {
		discardedAttrNames := make([]string, nDiscarded)
		for i := 0; i < nDiscarded; i++ {
			discardedAttrNames[i] = discardedAttrs[i*2]
		}
		c.listener.DiscardedAttributes(c.context, elementName, discardedAttrNames...)
		for i := 0; i < nDiscarded; i++ {
			c.listener.DiscardedAttribute(
				c.context, elementName, discardedAttrs[i*2], discardedAttrs[i*2+1])
		}
	}
}

// CloseTag forwards an end tag.
func (c *reporterInputChannel) CloseTag(elementName string) {
	c.policy.CloseTag(elementName)
	c.dispatchDroppedText()
}

// Text forwards a text node.
func (c *reporterInputChannel) Text(textChunk string) {
	c.policy.Text(textChunk)
	c.dispatchDroppedText()
}

// dispatchDroppedText reports the gathered text outside the policy call that
// decided to drop it.
func (c *reporterInputChannel) dispatchDroppedText() {
	if len(c.pendingDroppedText) != 0 {
		dropped := append([]string(nil), c.pendingDroppedText...)
		c.pendingDroppedText = c.pendingDroppedText[:0]
		for i := 0; i+1 < len(dropped); i += 2 {
			c.listener.DiscardedText(c.context, dropped[i], dropped[i+1])
		}
	}
}

// reporterOutputChannel sits between the policy and the renderer and notes
// which of the attributes of each start tag reached the output.
type reporterOutputChannel struct {
	ReceiverWrapper
	// openedElementName is the name of the element of the tag the policy
	// opened, or nil where it opened none.
	openedElementName *string
	// expectedAttrs alternates the names and values of the attributes of the
	// input start tag being accounted for.
	expectedAttrs []string
	// rejectedAttrs holds the input pairs an attribute policy explicitly
	// rejected.
	rejectedAttrs bitSet
	// emittedAttrs holds the input pairs accounted for by attributes the
	// policy emitted.
	emittedAttrs bitSet
	// addedThenLeftOffAttrs holds the attributes that the policy added and
	// the renderer then left off.
	addedThenLeftOffAttrs []string
	// tagRefusedByRenderer is true if the renderer refused the tag the policy
	// opened.
	tagRefusedByRenderer bool
}

// expectAttributes starts accounting for the attributes on one input start
// tag.
func (o *reporterOutputChannel) expectAttributes(attrs []string) {
	o.expectedAttrs = append(o.expectedAttrs[:0], attrs...)
	o.rejectedAttrs.clearAll()
	o.emittedAttrs.clearAll()
	o.addedThenLeftOffAttrs = o.addedThenLeftOffAttrs[:0]
	o.tagRefusedByRenderer = false
}

// refusedOpenedTag records that the renderer wrote no tag for the one the
// policy opened.
func (o *reporterOutputChannel) refusedOpenedTag() {
	o.openedElementName = nil
	o.tagRefusedByRenderer = true
}

// attributeLeftOff records that the renderer left an attribute off a tag it
// wrote.
func (o *reporterOutputChannel) attributeLeftOff(name, value string) {
	for i, n := 0, len(o.expectedAttrs)/2; i < n; i++ {
		if o.emittedAttrs.get(i) && name == o.expectedAttrs[i*2] {
			o.emittedAttrs.clear(i)
			return
		}
	}
	o.addedThenLeftOffAttrs = append(o.addedThenLeftOffAttrs, name, value)
}

// discardedAttribute records an attribute an attribute policy rejected.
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

// discardedAttributes returns the names and values of the attributes of the
// input start tag that did not reach the output.
func (o *reporterOutputChannel) discardedAttributes() []string {
	n := len(o.expectedAttrs) / 2
	emitted := 0
	for i := 0; i < n; i++ {
		if o.emittedAttrs.get(i) {
			emitted++
		}
	}
	nDiscarded := n - emitted + len(o.addedThenLeftOffAttrs)/2
	if nDiscarded == 0 {
		return nil
	}
	discarded := make([]string, 0, nDiscarded*2)
	for i := 0; i < n; i++ {
		if !o.emittedAttrs.get(i) {
			discarded = append(discarded, o.expectedAttrs[i*2], o.expectedAttrs[i*2+1])
		}
	}
	return append(discarded, o.addedThenLeftOffAttrs...)
}

func (o *reporterOutputChannel) clearExpectedAttributes() {
	o.expectedAttrs = o.expectedAttrs[:0]
	o.rejectedAttrs.clearAll()
	o.emittedAttrs.clearAll()
	o.addedThenLeftOffAttrs = o.addedThenLeftOffAttrs[:0]
	o.tagRefusedByRenderer = false
}

// listenForDrops tells the renderer below to report its drops to listener, or
// to nobody.
func (o *reporterOutputChannel) listenForDrops(listener dropListener) {
	r := o.Underlying
	for {
		wrapper, ok := r.(interface{ underlyingReceiver() StreamEventReceiver })
		if !ok {
			break
		}
		r = wrapper.underlyingReceiver()
	}
	if renderer, ok := r.(*StreamRenderer); ok {
		if listener == nil {
			renderer.reportDropsTo(nil)
		} else {
			renderer.reportDropsTo(listener)
		}
	}
}

// OpenTag notes the tag the policy opened and which of the input attributes
// it carried.
func (o *reporterOutputChannel) OpenTag(elementName string, attrs []string) {
	name := elementName
	o.openedElementName = &name
	for i := 0; i+1 < len(attrs); i += 2 {
		o.markFirstEmitted(attrs[i])
	}
	o.Underlying.OpenTag(elementName, attrs)
}

// markFirstEmitted accounts for the first eligible input copy of an emitted
// name.
func (o *reporterOutputChannel) markFirstEmitted(name string) {
	for i, n := 0, len(o.expectedAttrs)/2; i < n; i++ {
		if !o.rejectedAttrs.get(i) && !o.emittedAttrs.get(i) && name == o.expectedAttrs[i*2] {
			o.emittedAttrs.set(i)
			return
		}
	}
}

// underlyingReceiver returns the receiver this one writes to, which lets the
// policy and the reporter find the renderer at the end of the chain.
func (o *reporterOutputChannel) underlyingReceiver() StreamEventReceiver {
	return o.Underlying
}
