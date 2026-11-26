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

// This file holds the tag balancer's stack closing and passthrough
// bookkeeping.

// closeForeignElementsPoppedByLastEndTag closes, innermost first, the entries
// for the foreign nodes that the last end tag popped, found by the identity of
// each node.
//
// A popped node whose entry is gone, or was never made because the nesting limit
// dropped it, matches nothing and is never mistaken for an older node of the
// same local name.  A popped node listed in passthroughNames has its end tag
// forwarded after everything inside it is closed; the end tag of a popped node
// with an entry in openElements is sent for that entry as usual.
func (b *TagBalancer) closeForeignElementsPoppedByLastEndTag() {
	n := len(b.foreignContent.foreignElementsPoppedByLastEndTag)
	for j := 0; j < n; j++ {
		serial := b.foreignContent.foreignElementSerialsPoppedByLastEndTag[j]
		index := b.indexOfInputElementSerial(serial)
		if index >= 0 {
			b.closeStackFrom(index, b.openElements.get(index))
			continue
		}
		passthrough := b.indexOfPassthroughSerial(serial)
		if passthrough >= 0 {
			b.closePassthrough(passthrough, true)
		}
	}
}

// indexOfInputElementSerial returns the entry whose start tag pushed the node
// with this identity, or -1.
func (b *TagBalancer) indexOfInputElementSerial(serial int) int {
	if serial == 0 {
		return -1
	}
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if b.inputElementSerials.get(i) == serial {
			return i
		}
	}
	return -1
}

// pushPassthrough records an element forwarded below with no entry in
// openElements.
func (b *TagBalancer) pushPassthrough(canonElementName string, serial int) {
	indices := b.passthroughIndicesByName[canonElementName]
	if indices == nil {
		indices = &intVector{}
		b.passthroughIndicesByName[canonElementName] = indices
	}
	index := len(b.passthroughNames)
	indices.add(index)
	b.passthroughNames = append(b.passthroughNames, canonElementName)
	passthroughElement := tables.indexForName(toLowerCase(canonElementName))
	if hasSpecialTextMode(passthroughElement) {
		b.passthroughSpecialTextModeDepth++
	}
	b.passthroughDepths.add(b.openElements.length())
	b.passthroughSerials.add(serial)
	b.passthroughOutputForeign.setAt(index,
		b.lastOutputElementUsedForeignContentRules() ||
			b.lastOutputElementIsForeignRoot())
	if isForeignContentRoot(canonElementName) {
		b.passthroughForeignRoots.add(index)
	}
}

// lastOutputElementIsForeignRoot reports whether the most recently emitted
// element is an SVG or MathML root.
func (b *TagBalancer) lastOutputElementIsForeignRoot() bool {
	p, ok := b.underlying.(OpenTagOutputPolicy)
	if !ok {
		return false
	}
	outputName := p.OutputElementNameForLastOpenTag()
	return outputName != "" && isForeignContentRoot(canonicalElementName(outputName))
}

// forwardedForeignRootEnteredOutput reports whether the output entered the
// input's current foreign region: the innermost forwarded SVG or MathML root
// was emitted as a foreign element.
func (b *TagBalancer) forwardedForeignRootEnteredOutput() bool {
	return !b.passthroughForeignRoots.isEmpty() &&
		b.passthroughOutputForeign.get(b.passthroughForeignRoots.getLast())
}

// indexOfPassthroughNamed returns the innermost forwarded element with this
// canonical name, or -1.
func (b *TagBalancer) indexOfPassthroughNamed(canonElementName string) int {
	indices := b.passthroughIndicesByName[canonElementName]
	if indices == nil || indices.isEmpty() {
		return -1
	}
	return indices.getLast()
}

// indexOfPassthroughSerial returns the forwarded element whose start pushed the
// node with this identity, or -1.
func (b *TagBalancer) indexOfPassthroughSerial(serial int) int {
	if serial == 0 {
		return -1
	}
	for i := b.passthroughSerials.length() - 1; i >= 0; i-- {
		if b.passthroughSerials.get(i) == serial {
			return i
		}
	}
	return -1
}

// closePassthroughsInside closes, innermost first, the forwarded elements opened
// inside the entry at stackIndex: those forwarded after it was added.
//
// It is called before that entry's own close is sent, or before it is removed
// because the receiver below already closed it, in which case nothing is sent.
func (b *TagBalancer) closePassthroughsInside(stackIndex int, emitCloseTags bool) {
	for !b.passthroughDepths.isEmpty() && b.passthroughDepths.getLast() > stackIndex {
		b.popPassthrough(emitCloseTags)
	}
}

// popPassthrough closes the innermost forwarded element, sending its end tag if
// asked.
func (b *TagBalancer) popPassthrough(emitCloseTag bool) {
	last := len(b.passthroughNames) - 1
	canonElementName := b.passthroughNames[last]
	b.passthroughNames = b.passthroughNames[:last]
	passthroughElement := tables.indexForName(toLowerCase(canonElementName))
	if hasSpecialTextMode(passthroughElement) {
		b.passthroughSpecialTextModeDepth--
	}
	indices := b.passthroughIndicesByName[canonElementName]
	indices.removeLast()
	if indices.isEmpty() {
		delete(b.passthroughIndicesByName, canonElementName)
	}
	b.passthroughDepths.removeLast()
	b.passthroughSerials.removeLast()
	b.passthroughOutputForeign.clear(last)
	if !b.passthroughForeignRoots.isEmpty() &&
		b.passthroughForeignRoots.getLast() == last {
		b.passthroughForeignRoots.removeLast()
	}
	if emitCloseTag {
		b.underlying.CloseTag(canonElementName)
	}
	if b.foreignRootPendingTableReturn == canonElementName {
		b.foreignRootPendingTableReturn = ""
	}
}

// popPassthroughsForwardedSince forgets, without sending anything, the
// forwarded elements recorded after the first count: the receiver below has
// already popped them.
func (b *TagBalancer) popPassthroughsForwardedSince(count int) {
	for count >= 0 && len(b.passthroughNames) > count {
		b.popPassthrough(false)
	}
}

// closePassthroughByName closes a forwarded element whose end tag the foreign
// tracker did not treat as popping it, either because HTML content was open
// inside an integration point, where a browser ignores the end tag, or because
// the tracker never knew the element.
//
// The receiver below honors the end tag, so the tracker follows what was
// written.
func (b *TagBalancer) closePassthroughByName(passthrough int) {
	serial := b.passthroughSerials.get(passthrough)
	b.closePassthrough(passthrough, true)
	b.foreignContent.popNodeWithSerial(serial)
}

// closePassthrough closes the forwarded element at passthrough, after every
// entry and forwarded element opened inside it, innermost first.
//
// The entries inside it are closed implicitly, so formatting among them resumes
// around later content as a browser reconstructs it.
func (b *TagBalancer) closePassthrough(passthrough int, emitCloseTags bool) {
	depth := b.passthroughDepths.get(passthrough)
	if depth < b.openElements.length() {
		b.closeStackEntriesFrom(depth, emitCloseTags)
	}
	for len(b.passthroughNames)-1 > passthrough {
		b.popPassthrough(emitCloseTags)
	}
	b.popPassthrough(emitCloseTags)
}

// closeStackEntriesFrom implicitly closes every entry from fromIndex up,
// innermost first, along with the forwarded elements inside each, as the
// descendants of an explicitly closed element are closed in closeStackFrom.
func (b *TagBalancer) closeStackEntriesFrom(fromIndex int, emitCloseTags bool) {
	closesTemplate := false
	for i := fromIndex; i < b.openElements.length(); i++ {
		if b.openElements.get(i) == templateTag {
			closesTemplate = true
		}
	}
	if closesTemplate {
		// Formatting inside template content must not resume outside it.
		b.toResumeInReverse.clear()
		b.resumeOnlyOutsideRawText.clear()
	}
	for i := b.openElements.length() - 1; i >= fromIndex; i-- {
		unclosed := b.openElements.get(i)
		resumedFromListItemStart := b.resumedFormattingFromListItemStart.get(i)
		b.closePassthroughsInside(i, emitCloseTags)
		if emitCloseTags && b.shouldSendClose(i) {
			b.underlying.CloseTag(tables.canonNameForIndex(unclosed))
		}
		if unclosed == templateTag {
			closesTemplate = false
		} else if !closesTemplate && tables.resumableElement(unclosed) {
			b.queueForResumptionFrom(unclosed, resumedFromListItemStart)
		}
		b.discardStackSuffix(i)
	}
}

// emittedForeignFormAbove returns the nearest emitted foreign form whose lexical
// close clears an older pointer, or -1.
func (b *TagBalancer) emittedForeignFormAbove(pointerTarget int) int {
	for i := b.openElements.length() - 1; i > pointerTarget; i-- {
		if b.openElements.get(i) == formTag &&
			b.inputElementsInForeignContent.get(i) &&
			b.sentToUnderlying.get(i) &&
			b.outputElements.get(i) == formTag &&
			b.outputElementsInForeignContent.get(i) {
			return i
		}
	}
	return -1
}

// closeStackFrom closes and removes index and every logical descendant.
func (b *TagBalancer) closeStackFrom(index, closedElement int) {
	b.closeStackFromEmitting(index, closedElement, true)
}

// closeStackFromEmitting removes a suffix, optionally emitting closes not
// already sent by policy.
func (b *TagBalancer) closeStackFromEmitting(index, closedElement int, emitCloseTags bool) {
	freeItemAfterSelect := -1
	for i := index; i < b.openElements.length(); i++ {
		if b.sentToUnderlying.get(i) && !b.pushedOut.get(i) &&
			b.outputElements.get(i) == selectTag &&
			!b.outputElementsInForeignContent.get(i) {
			candidate := b.freeOutputListItemBelow(i)
			if candidate >= 0 && candidate < index {
				freeItemAfterSelect = candidate
			}
			break
		}
	}
	emittedItemList := -1
	if closedElement == liTagIndex && index > 0 &&
		b.openElements.get(index) == liTagIndex &&
		b.sentToUnderlying.get(index) && !b.pushedOut.get(index) &&
		b.outputElements.get(index) == liTagIndex &&
		!b.outputElementsInForeignContent.get(index) {
		parent := index - 1
		parentElement := b.openElements.get(parent)
		if (parentElement == ulTag || parentElement == olTag) &&
			b.inputElementSerials.get(parent) == 0 &&
			b.sentToUnderlying.get(parent) && !b.pushedOut.get(parent) &&
			b.outputElements.get(parent) == noOutputElement {
			emittedItemList = parent
		}
	}
	b.forgetListOutputContextsFrom(index)
	if closedElement == tableTagIndex &&
		b.outputElements.get(index) == tableTagIndex &&
		b.sentToUnderlying.get(index) &&
		!b.pushedOut.get(index) &&
		!b.outputElementsInForeignContent.get(index) {
		b.outputlessTablePartsMayBeOpen = false
		b.outputlessTablePartsOpenedAtEvent = -1
	}
	if closedElement == tableTagIndex &&
		b.outputElements.get(index) != tableTagIndex {
		b.detachOutputlessTableWithEmittedParts(index)
		for i := index + 1; i < b.openElements.length(); i++ {
			outputElement := b.outputElements.get(i)
			if b.sentToUnderlying.get(i) &&
				!b.pushedOut.get(i) &&
				outputElement != noOutputElement &&
				tableParts.get(outputElement) {
				b.markOutputlessTablePartsMayBeOpen()
				break
			}
		}
	}
	if closedElement == templateTag {
		// Formatting inside template content must not resume outside it.
		b.toResumeInReverse.clear()
		b.resumeOnlyOutsideRawText.clear()
	}
	last := b.openElements.length()
	for last--; last > index; last-- {
		unclosed := b.openElements.get(last)
		resumedFromListItemStart := b.resumedFormattingFromListItemStart.get(last)
		sendClose := emitCloseTags && b.shouldSendClose(last)
		b.closePassthroughsInside(last, emitCloseTags)
		b.openElements.remove(last)
		b.inputElementSerials.remove(last)
		b.outputElements.remove(last)
		b.resumedFormattingFromListItemStart.clear(last)
		if sendClose {
			b.underlying.CloseTag(tables.canonNameForIndex(unclosed))
		}
		b.sentToUnderlying.clear(last)
		b.inputElementsInForeignContent.clear(last)
		b.outputElementsInForeignContent.clear(last)
		b.outputElementsStartForeignContent.clear(last)
		b.formPointerTargets.clear(last)
		b.clearedFormPointerTargets.clear(last)
		b.staleOutputFormPointerTargets.clear(last)
		b.pushedOut.clear(last)
		b.impliedInputTables.clear(last)
		b.outputlessImpliedSelects.clear(last)
		b.outputTableUnavailable.clear(last)
		b.outputlessTablesWithEmittedParts.clear(last)
		b.pushedMappedTemplateOutputOpen.clear(last)
		b.suppressedMappedForeignSubtrees.clear(last)
		if closedElement != templateTag && tables.resumableElement(unclosed) {
			b.queueForResumptionFrom(unclosed, resumedFromListItemStart)
		}
	}
	b.closePassthroughsInside(index, emitCloseTags)
	if emitCloseTags && b.shouldSendClose(index) {
		b.underlying.CloseTag(tables.canonNameForIndex(closedElement))
	}
	b.sentToUnderlying.clear(index)
	b.inputElementsInForeignContent.clear(index)
	b.outputElementsInForeignContent.clear(index)
	b.outputElementsStartForeignContent.clear(index)
	b.formPointerTargets.clear(index)
	b.clearedFormPointerTargets.clear(index)
	b.staleOutputFormPointerTargets.clear(index)
	b.pushedOut.clear(index)
	b.impliedInputTables.clear(index)
	b.outputlessImpliedSelects.clear(index)
	b.outputTableUnavailable.clear(index)
	b.outputlessTablesWithEmittedParts.clear(index)
	b.pushedMappedTemplateOutputOpen.clear(index)
	b.suppressedMappedForeignSubtrees.clear(index)
	b.openElements.remove(index)
	b.inputElementSerials.remove(index)
	b.outputElements.remove(index)
	b.resumedFormattingFromListItemStart.clear(index)
	if emittedItemList >= 0 {
		b.outputlessImpliedListAfterEmittedItem = emittedItemList
	}
	if freeItemAfterSelect >= 0 {
		b.outputListItemAfterClosedSelect = freeItemAfterSelect
	}
}

// formWillEmitAsHtml reports whether the policy will emit this input form as an
// HTML form.
func (b *TagBalancer) formWillEmitAsHtml(attrs *AttrList) bool {
	if p, ok := b.underlying.(FormPointerPolicy); ok {
		return p.PrepareForFormStart(attrs)
	}
	// Without policy feedback, names pass through unchanged.
	_, isOutputPolicy := b.underlying.(OpenTagOutputPolicy)
	return !isOutputPolicy
}

// clearFormPointerWithBalancedPair emits the ignored start and
// pointer-clearing end as a balanced pair.
func (b *TagBalancer) clearFormPointerWithBalancedPair() bool {
	if b.effectiveNestingDepth() >= b.nestingLimit {
		return false
	}
	if p, ok := b.underlying.(FormPointerPolicy); ok {
		return p.ClearFormPointerWithBalancedPair()
	}
	if _, ok := b.underlying.(OpenTagOutputPolicy); ok {
		return false
	}
	noAttrs := newAttrList()
	b.underlying.OpenTag("form", noAttrs)
	b.underlying.CloseTag("form")
	return true
}

// retireClearedOutputFormPointer makes a later emitted HTML form stable against
// another sanitization.
func (b *TagBalancer) retireClearedOutputFormPointer() {
	index := b.clearedFormPointerTargets.previousSetBit(b.openElements.length() - 1)
	if index < 0 {
		return
	}
	if !b.staleOutputFormPointerTargets.get(index) {
		// The serialized reset pair already clears this pointer.  Keep the old
		// form open: a browser can insert the new form inside it, and the marker
		// remains useful after that new form closes.
		return
	}
	if b.hasOpenHtmlOutputTableAbove(index) {
		if !b.clearFormPointerWithBalancedPair() {
			b.closeStackFrom(index, formTag)
		} else {
			b.staleOutputFormPointerTargets.clear(index)
		}
		return
	}
	b.retireOutputFormKeepingLogicalDescendants(index)
}

// retireOutputFormKeepingLogicalDescendants closes a form and its output
// descendants while retaining their logical input entries.
//
// An input template or foreign element still determines how later input end
// tags are interpreted even when the policy dropped it or the output stack had
// to be retired first.
func (b *TagBalancer) retireOutputFormKeepingLogicalDescendants(formIndex int) {
	oldSize := b.openElements.length()
	descendantCount := oldSize - formIndex - 1
	descendants := make([]int, descendantCount)
	descendantSerials := make([]int, descendantCount)
	descendantOutputs := make([]int, descendantCount)
	descendantsAreForeign := make([]bool, descendantCount)
	descendantOutputsAreForeign := make([]bool, descendantCount)
	descendantOutputsStartForeign := make([]bool, descendantCount)
	descendantsWereSent := make([]bool, descendantCount)
	descendantFormPointerTargets := make([]bool, descendantCount)
	descendantClearedFormPointerTargets := make([]bool, descendantCount)
	descendantStaleFormPointerTargets := make([]bool, descendantCount)
	descendantsArePushedOut := make([]bool, descendantCount)
	descendantsAreImpliedInputTables := make([]bool, descendantCount)
	descendantsAreOutputlessImpliedSelects := make([]bool, descendantCount)
	descendantOutputTablesWereUnavailable := make([]bool, descendantCount)
	descendantOutputlessTablesHadEmittedParts := make([]bool, descendantCount)
	descendantSuppressedMappedForeignTemplates := make([]bool, descendantCount)
	descendantFormattingFromListItemStart := make([]bool, descendantCount)
	for i := 0; i < descendantCount; i++ {
		stackIndex := formIndex + 1 + i
		descendants[i] = b.openElements.get(stackIndex)
		descendantSerials[i] = b.inputElementSerials.get(stackIndex)
		descendantOutputs[i] = b.outputElements.get(stackIndex)
		descendantsAreForeign[i] = b.inputElementsInForeignContent.get(stackIndex)
		descendantOutputsAreForeign[i] = b.outputElementsInForeignContent.get(stackIndex)
		descendantOutputsStartForeign[i] = b.outputElementsStartForeignContent.get(stackIndex)
		descendantsWereSent[i] = b.sentToUnderlying.get(stackIndex)
		descendantFormPointerTargets[i] = b.formPointerTargets.get(stackIndex)
		descendantClearedFormPointerTargets[i] = b.clearedFormPointerTargets.get(stackIndex)
		descendantStaleFormPointerTargets[i] = b.staleOutputFormPointerTargets.get(stackIndex)
		descendantsArePushedOut[i] = b.pushedOut.get(stackIndex)
		descendantsAreImpliedInputTables[i] = b.impliedInputTables.get(stackIndex)
		descendantsAreOutputlessImpliedSelects[i] = b.outputlessImpliedSelects.get(stackIndex)
		descendantOutputTablesWereUnavailable[i] = b.outputTableUnavailable.get(stackIndex)
		descendantOutputlessTablesHadEmittedParts[i] =
			b.outputlessTablesWithEmittedParts.get(stackIndex)
		descendantSuppressedMappedForeignTemplates[i] =
			b.suppressedMappedForeignSubtrees.get(stackIndex)
		descendantFormattingFromListItemStart[i] =
			b.resumedFormattingFromListItemStart.get(stackIndex)
	}
	// Close the output suffix explicitly.  The library policy would do this
	// itself when it sees </form>, but an arbitrary receiver only sees the events
	// we send it and must receive a balanced close for every open.
	for i := oldSize - 1; i > formIndex; i-- {
		b.closePassthroughsInside(i, true)
		if b.shouldSendClose(i) {
			b.underlying.CloseTag(tables.canonNameForIndex(b.openElements.get(i)))
		}
	}
	b.closePassthroughsInside(formIndex, true)
	if b.sentToUnderlying.get(formIndex) && !b.pushedOut.get(formIndex) {
		b.underlying.CloseTag("form")
	}
	b.forgetListOutputContextsFrom(formIndex)
	for i := oldSize - 1; i >= formIndex; i-- {
		b.openElements.remove(i)
		b.inputElementSerials.remove(i)
		b.outputElements.remove(i)
		b.resumedFormattingFromListItemStart.clear(i)
		b.sentToUnderlying.clear(i)
		b.inputElementsInForeignContent.clear(i)
		b.outputElementsInForeignContent.clear(i)
		b.outputElementsStartForeignContent.clear(i)
		b.formPointerTargets.clear(i)
		b.clearedFormPointerTargets.clear(i)
		b.staleOutputFormPointerTargets.clear(i)
		b.pushedOut.clear(i)
		b.impliedInputTables.clear(i)
		b.outputlessImpliedSelects.clear(i)
		b.outputTableUnavailable.clear(i)
		b.outputlessTablesWithEmittedParts.clear(i)
		b.pushedMappedTemplateOutputOpen.clear(i)
		b.suppressedMappedForeignSubtrees.clear(i)
	}
	for i := descendantCount - 1; i >= 0; i-- {
		if tables.resumableElement(descendants[i]) {
			b.queueForResumptionFrom(descendants[i], descendantFormattingFromListItemStart[i])
		}
	}
	for i := 0; i < descendantCount; i++ {
		if tables.resumableElement(descendants[i]) {
			continue
		}
		stackIndex := b.openElements.length()
		b.openElements.add(descendants[i])
		b.inputElementSerials.add(descendantSerials[i])
		b.outputElements.add(descendantOutputs[i])
		b.resumedFormattingFromListItemStart.setAt(stackIndex,
			descendantFormattingFromListItemStart[i])
		b.sentToUnderlying.setAt(stackIndex,
			descendantsArePushedOut[i] && descendantsWereSent[i])
		b.inputElementsInForeignContent.setAt(stackIndex, descendantsAreForeign[i])
		b.outputElementsInForeignContent.setAt(stackIndex, descendantOutputsAreForeign[i])
		b.outputElementsStartForeignContent.setAt(stackIndex, descendantOutputsStartForeign[i])
		b.formPointerTargets.setAt(stackIndex, descendantFormPointerTargets[i])
		b.clearedFormPointerTargets.setAt(stackIndex, descendantClearedFormPointerTargets[i])
		b.staleOutputFormPointerTargets.setAt(stackIndex, descendantStaleFormPointerTargets[i])
		b.pushedOut.setAt(stackIndex, descendantsArePushedOut[i])
		b.impliedInputTables.setAt(stackIndex, descendantsAreImpliedInputTables[i])
		b.outputlessImpliedSelects.setAt(stackIndex, descendantsAreOutputlessImpliedSelects[i])
		b.outputTableUnavailable.setAt(stackIndex, descendantOutputTablesWereUnavailable[i])
		b.outputlessTablesWithEmittedParts.setAt(stackIndex,
			descendantOutputlessTablesHadEmittedParts[i])
		b.pushedMappedTemplateOutputOpen.clear(stackIndex)
		b.suppressedMappedForeignSubtrees.setAt(stackIndex,
			descendantSuppressedMappedForeignTemplates[i])
	}
}

// hasOpenHtmlOutputTableAbove reports whether an emitted HTML table is still
// physically open above the form, with no emitted HTML template changing the
// form-end-tag rules.
func (b *TagBalancer) hasOpenHtmlOutputTableAbove(formIndex int) bool {
	sawTable := false
	for i := formIndex + 1; i < b.openElements.length(); i++ {
		if !b.sentToUnderlying.get(i) ||
			b.pushedOut.get(i) ||
			b.outputElementsInForeignContent.get(i) {
			continue
		}
		outputElement := b.outputElements.get(i)
		if outputElement == templateTag {
			return false
		}
		if outputElement == tableTagIndex {
			sawTable = true
		}
	}
	return sawTable
}

// hasOpenHtmlOutputTemplate reports whether an emitted HTML template is open on
// the logical output stack.
func (b *TagBalancer) hasOpenHtmlOutputTemplate() bool {
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if b.sentToUnderlying.get(i) &&
			!b.pushedOut.get(i) &&
			!b.outputElementsInForeignContent.get(i) &&
			b.outputElements.get(i) == templateTag {
			return true
		}
	}
	return false
}

// hasOpenElementInScope reports whether elIndex occurs before its end-tag scope
// is bounded.
func (b *TagBalancer) hasOpenElementInScope(elIndex int) bool {
	blockingScopes := scopeForEndTag[elIndex]
	for i := b.openElements.length() - 1; i >= 0; i-- {
		openElementIndex := b.openElements.get(i)
		if openElementIndex == elIndex {
			return true
		}
		if scopesByElement[openElementIndex]&blockingScopes != 0 {
			return false
		}
	}
	return false
}

// IsInterElementWhitespace reports whether text is the value of an
// inter-element whitespace text node as defined by HTML5.
//
// This is the kind of text that is often inserted by HTML authors to nicely
// indent their HTML documents and which (modulo unconventional use of
// white-space:pre) are not apparent to the end-user.
func IsInterElementWhitespace(text string) bool {
	for _, r := range text {
		if !isHTMLSpace(r) {
			return false
		}
	}
	return true
}

// mayHavePhysicalOutputTable reports whether downstream can still be in a
// physical table insertion mode.
func (b *TagBalancer) mayHavePhysicalOutputTable() bool {
	if b.policyOnlyTableMayBeOpen {
		return true
	}
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if b.sentToUnderlying.get(i) &&
			!b.pushedOut.get(i) &&
			b.outputElements.get(i) == tableTagIndex &&
			!b.outputElementsInForeignContent.get(i) {
			return true
		}
	}
	return false
}

// outputTableNeedsTextPreparation reports whether input balancing missed text
// foster-parenting in the output.
func (b *TagBalancer) outputTableNeedsTextPreparation(tableContext int) bool {
	// A literal-content element above a table consumes text in its own tokenizer
	// state instead of applying the table insertion mode.
	last := -1
	if tableContext >= 0 {
		last = tableContext
	}
	for i := b.openElements.length() - 1; i > last; i-- {
		if !b.sentToUnderlying.get(i) || b.pushedOut.get(i) {
			continue
		}
		outputElement := b.outputElements.get(i)
		if outputElement == noOutputElement {
			continue
		}
		if hasSpecialTextMode(outputElement) {
			return false
		}
		break
	}
	if tableContext == policyOnlyTableContext {
		return true
	}
	return tableContext >= 0 &&
		tableContext < b.openElements.length() &&
		(b.openElements.get(tableContext) != b.outputElements.get(tableContext) ||
			!b.outputSuffixMatchesInput(tableContext))
}

// Text balances the input around a chunk of text and forwards it.
func (b *TagBalancer) Text(text string) {
	b.resetMappedForeignTableSuppressionIfPolicyEnded()
	b.resetDroppedSuppressedTableIfPolicyEnded()
	b.syncOutputSelectState()
	isInterElementWhitespace := IsInterElementWhitespace(text)
	tablePolicy := b.pushedOutTablePolicy()
	suppressingPolicySubtree := tablePolicy != nil &&
		tablePolicy.IsSuppressingOutputAndContent()
	if isInterElementWhitespace {
		nOpenElements := b.openElements.length()
		if nOpenElements != 0 {
			top := b.openElements.get(nOpenElements - 1)
			if !tables.canContainText(top) ||
				// Use this as a proxy for whether or not a manufactured node is
				// needed.  If it is, then skip the inter-element space and don't
				// manufacture a node.
				len(tables.impliedElementsFor(top, aTag)) != 0 {
				return
			}
		}
	} else if !suppressingPolicySubtree {
		b.insertionPointIsInForeignContent = b.textIsInForeignContent()
		b.prepareForContentElement(textNode)
		if b.mayHavePhysicalOutputTable() {
			outputTableContext := b.outputTableContextForStart()
			if outputTableContext != -1 &&
				b.outputTableNeedsTextPreparation(outputTableContext) {
				b.retireOutputTableForFosteredContent(outputTableContext)
			}
		}
	}

	// The nesting limit bounds how deep the *output* nests; it is not a licence
	// to drop content.  Suppressing the text here meant that markup nested past
	// the limit came out as a well-formed stack of empty elements with the
	// author's text deleted from the middle of it, silently.  Emit the text and
	// let it flatten into the deepest element we did open, which is what a
	// browser's own depth limit does.  Text is escaped downstream, so it cannot
	// become markup.
	//
	// The exception is content the policy would have suppressed had it seen the
	// start tag we dropped: a <script> body must not resurface as visible text
	// just because it sat below the limit.
	stackTopIndex := b.openElements.length() - 1
	if b.droppedSkippableDepth == 0 &&
		(stackTopIndex < 0 ||
			!b.suppressedMappedForeignSubtrees.get(stackTopIndex)) {
		if !isInterElementWhitespace && b.hasOpenHtmlOutputSelect() {
			b.outputSelectHasText = true
		}
		b.underlying.Text(text)
	}
}

// isHeaderElement reports whether the element is an h1 through h6.
func isHeaderElement(elIndex int) bool {
	canonElementName := tables.canonNameForIndex(elIndex)
	return isHeaderElementName(canonElementName)
}

// isHeaderElementName reports whether the name is that of an h1 through h6.
func isHeaderElementName(canonElementName string) bool {
	return len(canonElementName) == 2 &&
		(canonElementName[0]|32) == 'h' &&
		canonElementName[1] <= '9'
}

// writtenAsRawTextElement reports whether content this element holds is read as
// text in the output too.
//
// The renderer writes xmp, listing and plaintext as pre, whose content a browser
// reads as markup, so formatting is reconstructed for them as it is for any
// other element; one of them, xmp, is also the one raw-text start tag whose own
// rule reconstructs it.
func writtenAsRawTextElement(elementIndex int) bool {
	name := tables.canonNameForIndex(elementIndex)
	return hasSpecialTextMode(elementIndex) &&
		name == safeName(name)
}

// hasSpecialTextMode reports whether the lexer reads the element's content as
// text.
func hasSpecialTextMode(elementIndex int) bool {
	name := tables.canonNameForIndex(elementIndex)
	switch modeForTag(name) {
	case pcdata, voidMode:
		return false
	case cdata, cdataSometimes, rcdata, plainText:
		return true
	}
	panic("unknown text escaping mode for " + name)
}
