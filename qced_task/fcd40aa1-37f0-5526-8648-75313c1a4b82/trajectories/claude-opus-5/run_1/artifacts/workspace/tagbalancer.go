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

// tagBalancer wraps an HTML stream event receiver to fill in missing close
// tags.  If the balancer is given the HTML "<p>1<p>2", the wrapped receiver
// sees events equivalent to "<p>1</p><p>2</p>".
//
// It keeps the elements a browser would have open, closing the ones that
// cannot hold the content that follows and opening the ones a browser would
// imply, so that the output nests as the input meant even where the input
// does not nest at all.  Formatting elements that an end tag ends early are
// queued and resumed around the content that follows, as a browser
// reconstructs its active formatting elements.
type tagBalancer struct {
	underlying StreamEventReceiver
	// nestingLimit bounds how deeply elements may nest in the output.
	nestingLimit int
	// openElements holds the indices of the elements that are open, outermost
	// first.
	openElements intVector
	// toResumeInReverse holds the formatting elements that an end tag ended
	// early, innermost last, to resume around the content that follows.
	toResumeInReverse intVector
	// passthroughNames holds the elements forwarded with no entry on
	// openElements: the names outside the containment metadata, such as svg
	// or a custom element.  The receiver keeps each open until its end tag.
	passthroughNames []string
	// passthroughDepths records, for each forwarded element, the size of
	// openElements when it was forwarded, so that everything added after it
	// is known to be inside it.
	passthroughDepths intVector
}

// maxFormattingResumptionsAlike bounds how many copies of one formatting
// element the balancer queues for resumption, as the noah's ark clause of the
// HTML parser bounds its active formatting elements.
const maxFormattingResumptionsAlike = 3

// newTagBalancer returns a balancer that forwards balanced events to
// underlying.
func newTagBalancer(underlying StreamEventReceiver) *tagBalancer {
	return &tagBalancer{underlying: underlying, nestingLimit: int(^uint(0) >> 1)}
}

// setNestingLimit limits how deeply elements may nest in the output.  It
// panics if elements are already open more deeply than the limit.
func (b *tagBalancer) setNestingLimit(limit int) {
	if depth := b.effectiveNestingDepth(); depth > limit {
		panic("cannot set the nesting limit below the depth of the open elements")
	}
	b.nestingLimit = limit
}

// effectiveNestingDepth is the number of elements open in the output.
func (b *tagBalancer) effectiveNestingDepth() int {
	depth := b.openElements.size() + len(b.passthroughNames)
	if policy, ok := b.underlying.(openTagOutputPolicy); ok {
		if outputDepth := policy.outputNestingDepth(); outputDepth > depth {
			return outputDepth
		}
	}
	return depth
}

// openTagOutputPolicy is implemented by a receiver that can say how deeply
// the elements it emitted nest, which may differ from the input's nesting
// where a policy renamed or dropped elements.
type openTagOutputPolicy interface {
	// outputNestingDepth is the number of non-void elements currently open in
	// the emitted stream.
	outputNestingDepth() int
}

// OpenDocument starts a document.
func (b *tagBalancer) OpenDocument() {
	b.resetDocumentState()
	b.underlying.OpenDocument()
}

// CloseDocument closes the elements left open and ends the document.
func (b *tagBalancer) CloseDocument() {
	for i := b.openElements.size() - 1; i >= 0; i-- {
		b.closePassthroughsInside(i)
		b.underlying.CloseTag(htmlElementTables().canonNameForIndex(b.openElements.get(i)))
	}
	for len(b.passthroughNames) != 0 {
		b.popPassthrough()
	}
	b.resetDocumentState()
	b.underlying.CloseDocument()
}

// resetDocumentState forgets everything about the document being balanced.
func (b *tagBalancer) resetDocumentState() {
	b.openElements.clear()
	b.toResumeInReverse.clear()
	b.passthroughNames = b.passthroughNames[:0]
	b.passthroughDepths.clear()
}

// isOutsideMetadata reports whether the element name is one the containment
// metadata says nothing about, such as svg or a custom element.
func isOutsideMetadata(canonElementName string, elIndex int) bool {
	metadata := htmlElementTables()
	return elIndex == metadata.names.customIndex && canonElementName != customElementName
}

// OpenTag balances a start tag and forwards it.
func (b *tagBalancer) OpenTag(elementName string, attrs []string) {
	metadata := htmlElementTables()
	canonElementName := canonicalElementName(elementName)
	elIndex := metadata.indexForName(canonElementName)
	if isOutsideMetadata(canonElementName, elIndex) {
		// An element outside the containment metadata is opaque: forward it
		// and let the receiver keep it open until its end tag.
		if b.effectiveNestingDepth() >= b.nestingLimit {
			b.reportDroppedStartTag(canonElementName)
			return
		}
		b.underlying.OpenTag(canonElementName, attrs)
		if !isVoidElement(canonElementName) {
			b.passthroughNames = append(b.passthroughNames, canonElementName)
			b.passthroughDepths.add(b.openElements.size())
		}
		return
	}
	b.prepareForContent(elIndex, true)
	if b.effectiveNestingDepth() >= b.nestingLimit {
		b.reportDroppedStartTag(canonElementName)
		return
	}
	if !isVoidElement(canonElementName) {
		b.openElements.add(elIndex)
	}
	b.underlying.OpenTag(canonElementName, attrs)
}

// CloseTag balances an end tag and forwards it.
func (b *tagBalancer) CloseTag(elementName string) {
	metadata := htmlElementTables()
	canonElementName := canonicalElementName(elementName)
	elIndex := metadata.indexForName(canonElementName)
	for i := len(b.passthroughNames) - 1; i >= 0; i-- {
		// An opaque element ends only at its own end tag, which closes
		// everything opened inside it.
		if b.passthroughNames[i] == canonElementName {
			for j := len(b.passthroughNames) - 1; j >= i; j-- {
				b.closeStackFrom(b.passthroughDepths.get(j))
				b.popPassthrough()
			}
			return
		}
	}
	if isOutsideMetadata(canonElementName, elIndex) || isVoidElement(canonElementName) {
		// The element was never opened, so there is nothing to close.
		return
	}
	index := b.openElements.lastIndexOf(elIndex)
	if index < 0 {
		for i := b.openElements.size() - 1; i >= 0; i-- {
			if metadata.isAlternateCloserFor(elIndex, b.openElements.get(i)) {
				index = i
				break
			}
		}
	}
	if index < 0 {
		// A browser ignores an end tag for an element that is not open.
		return
	}
	b.forgetQueuedFormatting(elIndex)
	b.closeStackFrom(index)
}

// Text balances a text node and forwards it.
func (b *tagBalancer) Text(text string) {
	metadata := htmlElementTables()
	if isInterElementWhitespace(text) {
		if n := b.openElements.size(); n != 0 {
			top := b.openElements.get(n - 1)
			if !metadata.canContainText(top) ||
				len(metadata.impliedElements(top, metadata.indexForName("a"))) != 0 {
				return
			}
		}
	} else {
		b.prepareForContent(textNode, true)
	}
	b.underlying.Text(text)
}

// prepareForContent closes the elements that cannot hold the content, opens
// the ones a browser would imply around it and resumes the formatting
// elements that an end tag closed early.  It returns false where the nesting
// limit stopped it from opening an implied element.
func (b *tagBalancer) prepareForContent(elIndex int, resumeFormatting bool) bool {
	metadata := htmlElementTables()
	mayOpenAtNestingLimit := true
	// Close the elements that cannot contain the content.
	for !b.openElements.isEmpty() {
		if metadata.canContain(b.openElements.getLast(), elIndex) {
			break
		}
		b.closeTopElement()
	}
	// Open the elements a browser would imply around the content.
	container := b.containerElement()
	implied := metadata.impliedElements(container, elIndex)
	for i := startAfter(implied, container); i < len(implied); i++ {
		if b.effectiveNestingDepth() >= b.nestingLimit {
			mayOpenAtNestingLimit = false
			break
		}
		impliedElIndex := implied[i]
		b.openElements.add(impliedElIndex)
		b.underlying.OpenTag(metadata.canonNameForIndex(impliedElIndex), nil)
		if !metadata.canContain(b.containerElement(), elIndex) {
			// An implied element may itself imply others.
			mayOpenAtNestingLimit = b.prepareForContent(elIndex, false) && mayOpenAtNestingLimit
			break
		}
	}
	// Resume the formatting elements an end tag closed early.
	resumed := false
	anchor := metadata.indexForName("a")
	for resumeFormatting && !b.toResumeInReverse.isEmpty() {
		toResume := b.toResumeInReverse.getLast()
		top := b.containerElement()
		fits := b.openElements.isEmpty() ||
			(metadata.canContain(top, toResume) &&
				(b.effectiveNestingDepth() >= b.nestingLimit ||
					len(metadata.impliedElements(top, toResume)) == 0))
		if !fits || !metadata.canContain(toResume, elIndex) ||
			(toResume == anchor && (elIndex == anchor || b.hasOpenLink())) {
			break
		}
		b.toResumeInReverse.removeLast()
		if b.effectiveNestingDepth() < b.nestingLimit {
			b.openElements.add(toResume)
			b.underlying.OpenTag(metadata.canonNameForIndex(toResume), nil)
			resumed = true
		}
	}
	if resumed {
		mayOpenAtNestingLimit = b.prepareForContent(elIndex, false) && mayOpenAtNestingLimit
	}
	return mayOpenAtNestingLimit
}

// containerElement is the element that content would go into, or the body
// element where none is open.
func (b *tagBalancer) containerElement() int {
	if b.openElements.isEmpty() {
		return htmlElementTables().indexForName("body")
	}
	return b.openElements.getLast()
}

// hasOpenLink reports whether an anchor is open, which stops another from
// being resumed inside it.
func (b *tagBalancer) hasOpenLink() bool {
	return b.openElements.lastIndexOf(htmlElementTables().indexForName("a")) >= 0
}

// startAfter returns the index just after the element of implied that is the
// container itself, since that one is already open.
func startAfter(implied []int, container int) int {
	for i, elIndex := range implied {
		if elIndex == container {
			return i + 1
		}
	}
	return 0
}

// closeTopElement closes the innermost open element and queues it for
// resumption if a browser would reconstruct it.
func (b *tagBalancer) closeTopElement() {
	metadata := htmlElementTables()
	b.closePassthroughsInside(b.openElements.size() - 1)
	elIndex := b.openElements.removeLast()
	b.underlying.CloseTag(metadata.canonNameForIndex(elIndex))
	if metadata.resumable(elIndex) {
		b.queueForResumption(elIndex)
	}
}

// closeStackFrom closes the elements from the given index on, queueing the
// formatting elements inside the outermost one for resumption.
func (b *tagBalancer) closeStackFrom(index int) {
	for b.openElements.size() > index+1 {
		b.closeTopElement()
	}
	if b.openElements.size() == index+1 {
		b.closePassthroughsInside(index)
		elIndex := b.openElements.removeLast()
		b.underlying.CloseTag(htmlElementTables().canonNameForIndex(elIndex))
	}
}

// queueForResumption remembers a formatting element to resume around the
// content that follows it.
func (b *tagBalancer) queueForResumption(elIndex int) {
	alike, earliest := 0, -1
	for i := b.toResumeInReverse.size() - 1; i >= 0; i-- {
		if b.toResumeInReverse.get(i) == elIndex {
			alike++
			if earliest < 0 {
				earliest = i
			}
		}
	}
	if alike >= maxFormattingResumptionsAlike {
		b.toResumeInReverse.remove(earliest)
	}
	b.toResumeInReverse.add(elIndex)
}

// forgetQueuedFormatting drops the innermost queued formatting element with
// this index, if any, because its own end tag arrived.
func (b *tagBalancer) forgetQueuedFormatting(elIndex int) {
	for i := b.toResumeInReverse.size() - 1; i >= 0; i-- {
		if b.toResumeInReverse.get(i) == elIndex {
			b.toResumeInReverse.remove(i)
			return
		}
	}
}

// closePassthroughsInside closes the opaque elements forwarded inside the
// element at the given index of the stack.
func (b *tagBalancer) closePassthroughsInside(stackIndex int) {
	for len(b.passthroughNames) != 0 && b.passthroughDepths.getLast() > stackIndex {
		b.popPassthrough()
	}
}

// popPassthrough closes the innermost opaque element.
func (b *tagBalancer) popPassthrough() {
	name := b.passthroughNames[len(b.passthroughNames)-1]
	b.passthroughNames = b.passthroughNames[:len(b.passthroughNames)-1]
	b.passthroughDepths.removeLast()
	b.underlying.CloseTag(name)
}

// reportDroppedStartTag tells a listening receiver about an element that the
// nesting limit dropped.
func (b *tagBalancer) reportDroppedStartTag(canonElementName string) {
	if listener, ok := b.underlying.(nestingLimitListener); ok {
		listener.nestingLimitReached(canonElementName)
	}
}

// isInterElementWhitespace reports whether the text is only the whitespace
// that lays out markup, which a browser may move or drop.
func isInterElementWhitespace(text string) bool {
	for i := 0; i < len(text); i++ {
		if !isHtmlSpace(rune(text[i])) {
			return false
		}
	}
	return true
}

// nestingLimitListener is implemented by a receiver that wants to hear about
// the elements the balancer drops because the output would otherwise nest too
// deeply.
type nestingLimitListener interface {
	nestingLimitReached(canonElementName string)
}

// textSuppressionPolicy is implemented by a receiver that drops the text of
// some elements along with their start tags.
type textSuppressionPolicy interface {
	// suppressesTextWhenDropped reports whether dropping the element's start
	// tag also drops its text content.
	suppressesTextWhenDropped(canonElementName string) bool
}
