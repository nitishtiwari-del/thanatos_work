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

// closeTag handles an end tag.
func (t *tagBalancingHtmlStreamEventReceiver) closeTag(elementName string) {
	if t.pendingUnrecognizedHtmlTextElement != "" {
		closesPendingTextElement :=
			toLowerCase(t.pendingUnrecognizedHtmlTextElement) == toLowerCase(elementName)
		t.retirePendingUnrecognizedHtmlTextElement()
		if closesPendingTextElement {
			return
		}
	}
	t.resetMappedForeignTableSuppressionIfPolicyEnded()
	t.resetDroppedSuppressedTableIfPolicyEnded()
	t.syncOutputSelectState()
	canonElementName := canonicalElementName(elementName)

	elIndex := balancerMetadata.index(canonElementName)
	if elIndex == selectTag {
		t.retireOutputlessImpliedListBeforeContent()
		if !t.hasOpenTemplateElement() {
			t.htmlInputSelectIsOpen = false
		}
	}
	parsingTemplateContents := elIndex == formTag && t.hasOpenTemplateElement()
	formElementPointerWasSet := elIndex == formTag &&
		t.foreignContent.formElementPointerIsSet()
	var retiredFormPolicy formPointerPolicy
	if elIndex == formTag {
		if p, ok := t.underlying.(formPointerPolicy); ok {
			retiredFormPolicy = p
		}
	}
	hasRetiredFormTextContext := retiredFormPolicy != nil &&
		retiredFormPolicy.hasRetiredFormTextContext()
	retiredFormEndIsInScope := !hasRetiredFormTextContext ||
		retiredFormPolicy.retiredFormTextContextAllowsEndTag()
	foreignRootBefore := t.foreignContent.outermostForeignElementName()
	outputForeignRootBefore := t.outputForeignContentRootName()
	forwardedPart := -1
	if tablePartsSet.get(elIndex) {
		forwardedPart = t.indexOfPassthroughNamed(canonElementName)
	}
	if !t.pushedOut.isEmpty() &&
		t.foreignContent.isInForeignContent() &&
		!t.foreignContent.hasForeignElementNamed(canonElementName) &&
		!t.hasOpenElementInScope(elIndex) {
		// The foreign end-tag algorithm reprocesses this under HTML rules, but
		// the pushed-out table bounds its scope and there is no target before
		// that boundary, so the end tag is ignored.  Keeping the known foreign
		// current node prevents later foreign names from being balanced as
		// HTML or spuriously returning to the table.
		t.foreignContent.ignoreEndTagUnderHtmlRules()
	} else if forwardedPart >= 0 &&
		t.passthroughSerials.get(forwardedPart) == 0 &&
		t.foreignContent.isInForeignContent() &&
		!t.foreignContent.hasForeignElementNamed(canonElementName) {
		// A table part forwarded as the foreign element its output is, while
		// the input parser ignored its start at an integration point, has no
		// node in the input parser.  Its end tag is a stray table-scoped end
		// tag there, which a browser ignores without leaving the foreign
		// context, so the tracker is told so instead of giving up on the
		// context; giving up put the list item back inside the root for the
		// next foreign sibling (#492).  With a foreign node of that name open
		// further out, the foreign end-tag algorithm walks through the
		// integration point and pops that node instead, so the tracker
		// processes the end tag as usual.
		t.foreignContent.ignoreEndTagUnderHtmlRules()
	} else {
		t.foreignContent.processEndTag(canonElementName)
	}
	usesForeignContentRules := t.foreignContent.lastTagUsedForeignContentRules()
	// As for a start tag, judged by the output once the tracker is unknown,
	// unless the form that holds the pointer is still open: this end tag then
	// closes it under the HTML rules its start was judged by, whatever the
	// output namespace is now, and the pointer goes with it.  Judging the end
	// afresh left the pointer set when a form in an integration point closed
	// after the tracker gave up, and every later form was dropped for it.
	formUsesHtmlPointerRules := elIndex == formTag &&
		!usesForeignContentRules &&
		!parsingTemplateContents &&
		(!(t.foreignContent.isUnknown() && outputForeignRootBefore != "") ||
			t.formPointerTargets.previousSetBit(t.openElements.size()-1) >= 0)
	if formUsesHtmlPointerRules && retiredFormEndIsInScope {
		t.foreignContent.clearFormElementPointer()
	}
	if elIndex == tableTag && t.droppedSuppressedTableDepth != 0 {
		suppressedTable := t.suppressedMappedForeignTableIndex()
		if suppressedTable >= 0 && !t.hasOpenTableAbove(suppressedTable) {
			t.droppedSuppressedTableDepth--
			return
		}
	}
	if !t.pushedOut.isEmpty() &&
		foreignRootBefore != "" &&
		!usesForeignContentRules &&
		t.foreignContent.outermostForeignElementName() == "" {
		if outputForeignRootBefore != "" {
			t.foreignRootPendingTableReturn = foreignRootBefore
		} else {
			t.foreignRootPendingTableReturn = ""
		}
	}
	if t.droppedSuppressedOptionDepth != 0 {
		tablePolicy := t.pushedOutTablePolicy()
		if tablePolicy == nil || !tablePolicy.isSuppressingOutputAndContent() {
			t.resetDroppedSuppressedOption()
		} else if elIndex == optionTag &&
			!t.hasTrackedOptionAtOrAbove(t.droppedSuppressedOptionStackDepth) {
			t.droppedSuppressedOptionDepth--
			if t.droppedSuppressedOptionDepth == 0 {
				if t.droppedSuppressedOptionOwnsPolicyEntry {
					t.discardStackSuffix(t.droppedSuppressedOptionStackDepth)
					t.popPassthroughsForwardedSince(t.droppedSuppressedOptionPassthroughDepth)
					t.underlying.closeTag(canonElementName)
				}
				t.resetDroppedSuppressedOption()
			}
			return
		}
	}
	if t.droppedSkippableDepth != 0 && t.contentIsSkippable(canonElementName) {
		t.droppedSkippableDepth--
	}

	if usesForeignContentRules {
		// The end tag matched a foreign node, and a browser pops that node and
		// every node above it.  Close the entries for the popped nodes by
		// identity, innermost first.  Local names are never searched: a node
		// dropped at the nesting limit, or already closed, matches nothing and
		// so cannot reach an older element with the same name.
		t.closeForeignElementsPoppedByLastEndTag()
		return
	}
	if elIndex == formTag &&
		formUsesHtmlPointerRules &&
		formElementPointerWasSet &&
		hasRetiredFormTextContext {
		if !retiredFormEndIsInScope {
			return
		}
		if retiredFormPolicy.closeRetiredFormTextContext() {
			// The input form was inserted outside the table this receiver implied,
			// then popped only from the serialized output.  The policy kept its
			// logical text context, and this effective form end removes precisely
			// that entry without disturbing descendants left open by the browser.
			return
		}
	}
	if elIndex == unrecognizedTag {
		// Forwarded only for an element the receiver below still has open,
		// after everything opened inside it.  A stray end tag closes nothing.
		passthrough := t.indexOfPassthroughNamed(canonElementName)
		if passthrough >= 0 {
			t.closePassthroughByName(passthrough)
		}
		return
	}

	// Ensure that index is in the scope of closeable elements.
	// This approximates the "has an element in *** scope" predicates defined at
	// http://www.whatwg.org/specs/web-apps/current-work/multipage/syntax.html
	// #has-an-element-in-the-specific-scope
	blockingScopes := int(scopeForEndTag[elIndex])

	index := -1
	pointerTarget := -1
	formEndUsesPointer := formUsesHtmlPointerRules
	{
		if formEndUsesPointer {
			if !formElementPointerWasSet {
				// A foreign form can have been popped from the browser's stack by
				// an HTML breakout while its lexical output still needs balancing.
				// With no HTML form pointer to act on, close that logical entry by
				// name as the foreign end-tag path would have done.
				for i := t.openElements.size() - 1; i >= 0; i-- {
					if t.openElements.get(i) == formTag &&
						t.inputElementsInForeignContent.get(i) {
						index = i
						break
					}
				}
				if index < 0 {
					return
				}
			} else {
				pointerTarget = t.formPointerTargets.previousSetBit(t.openElements.size() - 1)
				if pointerTarget >= 0 {
					foreignForm := t.emittedForeignFormAbove(pointerTarget)
					if foreignForm >= 0 {
						// A later HTML breakout can leave a foreign form lexically
						// open after the browser has popped it.  Its explicit end tag
						// closes that lexical form but, under HTML rules, clears the
						// older form pointer without popping the descendants of the
						// older form.  Mirror both effects.
						outputFormOwnsPointer := t.sentToUnderlying.get(pointerTarget) &&
							t.outputElements.get(pointerTarget) == formTag &&
							!t.outputElementsInForeignContent.get(pointerTarget)
						t.formPointerTargets.clear(pointerTarget)
						if outputFormOwnsPointer {
							t.clearedFormPointerTargets.set(pointerTarget)
							t.staleOutputFormPointerTargets.clear(pointerTarget)
						}
						t.closeStackFrom(foreignForm, formTag)
						return
					}
					inScope := true
					for i := t.openElements.size() - 1; i > pointerTarget; i-- {
						openElement := t.openElements.get(i)
						if !t.inputElementsInForeignContent.get(i) &&
							!t.isOutputlessSyntheticScopeBoundary(i) &&
							int(scopesByElement[openElement])&blockingScopes != 0 {
							inScope = false
							break
						}
					}
					if inScope {
						index = pointerTarget
					}
				}
			}
		} else if isHeaderElementName(canonElementName) {
			// Let any of </h1>, </h2>, ... close other header tags.
			for i := t.openElements.size() - 1; i >= 0; i-- {
				openElementIndex := t.openElements.get(i)
				if isHeaderElement(openElementIndex) {
					elIndex = openElementIndex
					index = i
					canonElementName = balancerMetadata.canonNameForIndex(openElementIndex)
					break
				}
				openElementScope := int(scopesByElement[openElementIndex])
				if !t.isOutputlessSyntheticScopeBoundary(i) &&
					openElementScope&blockingScopes != 0 {
					break
				}
			}
		} else {
			for i := t.openElements.size() - 1; i >= 0; i-- {
				openElementIndex := t.openElements.get(i)
				if openElementIndex == elIndex {
					if elIndex == selectTag &&
						t.outputlessImpliedSelects.get(i) &&
						t.hasOpenHtmlOutputSelectBelow(i) {
						// This implied select established no scope in the output.  Its
						// end tag reaches the physical select below, so close both
						// logical entries together.
						continue
					}
					index = i
					break
				}
				openElementScope := int(scopesByElement[openElementIndex])
				if !t.isOutputlessSyntheticScopeBoundary(i) &&
					openElementScope&blockingScopes != 0 {
					break
				}
			}
		}
	}
	{
		// A table part forwarded directly into foreign output is closed by name
		// when the foreign tracker no longer knows it, as after an HTML
		// breakout.  It is the innermost element of this name if it was
		// forwarded after the entry found above.
		passthrough := t.indexOfPassthroughNamed(canonElementName)
		if passthrough >= 0 &&
			(index < 0 || t.passthroughDepths.get(passthrough) > index) {
			t.closePassthroughByName(passthrough)
			return
		}
	}
	if index < 0 {
		if formEndUsesPointer && pointerTarget >= 0 {
			t.formPointerTargets.clear(pointerTarget)
			outputFormOwnsPointer := t.sentToUnderlying.get(pointerTarget) &&
				t.outputElements.get(pointerTarget) == formTag &&
				!t.outputElementsInForeignContent.get(pointerTarget)
			if outputFormOwnsPointer {
				t.clearedFormPointerTargets.set(pointerTarget)
				paired := t.hasOpenHtmlOutputTableAbove(pointerTarget) &&
					t.clearFormPointerWithBalancedPair()
				if !paired {
					// Keep the form's extent unchanged unless a later output form
					// actually needs the pointer.  At that point the stale form is
					// closed immediately before the new one is emitted.
					t.staleOutputFormPointerTargets.set(pointerTarget)
				}
			}
		}
		// A formatting element closed with an earlier container and queued to
		// resume is not open, but the end tag is its: a browser drops such an
		// element from its list of active formatting elements, so it is not
		// reconstructed around later content.  Forget it here too.
		if balancerMetadata.resumable(elIndex) {
			t.forgetQueuedFormatting(elIndex)
		}
		return // Don't close unopened tags.
	}

	t.closeStackFrom(index, elIndex)
}

// hasOpenHtmlOutputSelectBelow reports whether an emitted HTML select is open
// below upperBound.
func (t *tagBalancingHtmlStreamEventReceiver) hasOpenHtmlOutputSelectBelow(upperBound int) bool {
	for i := upperBound - 1; i >= 0; i-- {
		if t.sentToUnderlying.get(i) &&
			!t.pushedOut.get(i) &&
			t.outputElements.get(i) == selectTag &&
			!t.outputElementsInForeignContent.get(i) {
			return true
		}
	}
	return false
}

// closeForeignElementsPoppedByLastEndTag closes, innermost first, the entries
// for the foreign nodes that the last end tag popped.
func (t *tagBalancingHtmlStreamEventReceiver) closeForeignElementsPoppedByLastEndTag() {
	n := len(t.foreignContent.foreignElementsPoppedByLastEndTag)
	for j := 0; j < n; j++ {
		serial := t.foreignContent.foreignElementSerialPoppedByLastEndTag(j)
		index := t.indexOfInputElementSerial(serial)
		if index >= 0 {
			t.closeStackFrom(index, t.openElements.get(index))
			continue
		}
		passthrough := t.indexOfPassthroughSerial(serial)
		if passthrough >= 0 {
			t.closePassthrough(passthrough, true)
		}
	}
}

// indexOfInputElementSerial returns the entry whose start tag pushed the node
// with this identity, or -1.
func (t *tagBalancingHtmlStreamEventReceiver) indexOfInputElementSerial(serial int) int {
	if serial == 0 {
		return -1
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.inputElementSerials.get(i) == serial {
			return i
		}
	}
	return -1
}

// pushPassthrough records an element forwarded below with no entry in
// openElements.
func (t *tagBalancingHtmlStreamEventReceiver) pushPassthrough(canonElementName string, serial int) {
	indices, ok := t.passthroughIndicesByName[canonElementName]
	if !ok {
		indices = &intVector{}
		t.passthroughIndicesByName[canonElementName] = indices
	}
	index := len(t.passthroughNames)
	indices.add(index)
	t.passthroughNames = append(t.passthroughNames, canonElementName)
	passthroughElement := balancerMetadata.index(toLowerCase(canonElementName))
	if hasSpecialTextModeForIndex(passthroughElement) {
		t.passthroughSpecialTextModeDepth++
	}
	t.passthroughDepths.add(t.openElements.size())
	t.passthroughSerials.add(serial)
	t.passthroughOutputForeign.setBit(index,
		t.lastOutputElementUsedForeignContentRules() ||
			t.lastOutputElementIsForeignRoot())
	if isForeignContentRoot(canonElementName) {
		t.passthroughForeignRoots.add(index)
	}
}

// lastOutputElementIsForeignRoot reports whether the most recently emitted
// element is an SVG or MathML root.
func (t *tagBalancingHtmlStreamEventReceiver) lastOutputElementIsForeignRoot() bool {
	p, ok := t.underlying.(openTagOutputPolicy)
	if !ok {
		return false
	}
	outputName := p.outputElementNameForLastOpenTag()
	return outputName != "" &&
		isForeignContentRoot(canonicalElementName(outputName))
}

// forwardedForeignRootEnteredOutput reports whether the output entered the
// input's current foreign region.
func (t *tagBalancingHtmlStreamEventReceiver) forwardedForeignRootEnteredOutput() bool {
	return !t.passthroughForeignRoots.isEmpty() &&
		t.passthroughOutputForeign.get(t.passthroughForeignRoots.getLast())
}

// indexOfPassthroughNamed returns the innermost forwarded element with this
// canonical name, or -1.
func (t *tagBalancingHtmlStreamEventReceiver) indexOfPassthroughNamed(canonElementName string) int {
	indices, ok := t.passthroughIndicesByName[canonElementName]
	if !ok || indices.isEmpty() {
		return -1
	}
	return indices.getLast()
}

// indexOfPassthroughSerial returns the forwarded element whose start pushed the
// node with this identity.
func (t *tagBalancingHtmlStreamEventReceiver) indexOfPassthroughSerial(serial int) int {
	if serial == 0 {
		return -1
	}
	for i := t.passthroughSerials.size() - 1; i >= 0; i-- {
		if t.passthroughSerials.get(i) == serial {
			return i
		}
	}
	return -1
}

// closePassthroughsInside closes, innermost first, the forwarded elements
// opened inside the entry at stackIndex.
func (t *tagBalancingHtmlStreamEventReceiver) closePassthroughsInside(stackIndex int, emitCloseTags bool) {
	for !t.passthroughDepths.isEmpty() && t.passthroughDepths.getLast() > stackIndex {
		t.popPassthrough(emitCloseTags)
	}
}

// popPassthrough closes the innermost forwarded element, sending its end tag if
// asked.
func (t *tagBalancingHtmlStreamEventReceiver) popPassthrough(emitCloseTag bool) {
	last := len(t.passthroughNames) - 1
	canonElementName := t.passthroughNames[last]
	t.passthroughNames = t.passthroughNames[:last]
	passthroughElement := balancerMetadata.index(toLowerCase(canonElementName))
	if hasSpecialTextModeForIndex(passthroughElement) {
		t.passthroughSpecialTextModeDepth--
	}
	indices := t.passthroughIndicesByName[canonElementName]
	indices.removeLast()
	if indices.isEmpty() {
		delete(t.passthroughIndicesByName, canonElementName)
	}
	t.passthroughDepths.removeLast()
	t.passthroughSerials.removeLast()
	t.passthroughOutputForeign.clear(last)
	if !t.passthroughForeignRoots.isEmpty() &&
		t.passthroughForeignRoots.getLast() == last {
		t.passthroughForeignRoots.removeLast()
	}
	if emitCloseTag {
		t.underlying.closeTag(canonElementName)
	}
	if t.foreignRootPendingTableReturn != "" &&
		t.foreignRootPendingTableReturn == canonElementName {
		t.foreignRootPendingTableReturn = ""
	}
}

// popPassthroughsForwardedSince forgets, without sending anything, the
// forwarded elements recorded after the first count.
func (t *tagBalancingHtmlStreamEventReceiver) popPassthroughsForwardedSince(count int) {
	for count >= 0 && len(t.passthroughNames) > count {
		t.popPassthrough(false)
	}
}

// closePassthroughByName closes a forwarded element whose end tag the foreign
// tracker did not treat as popping it.
func (t *tagBalancingHtmlStreamEventReceiver) closePassthroughByName(passthrough int) {
	serial := t.passthroughSerials.get(passthrough)
	t.closePassthrough(passthrough, true)
	t.foreignContent.popNodeWithSerial(serial)
}

// closePassthrough closes the forwarded element at passthrough, after every
// entry and forwarded element opened inside it, innermost first.
func (t *tagBalancingHtmlStreamEventReceiver) closePassthrough(passthrough int, emitCloseTags bool) {
	depth := t.passthroughDepths.get(passthrough)
	if depth < t.openElements.size() {
		t.closeStackEntriesFrom(depth, emitCloseTags)
	}
	for len(t.passthroughNames)-1 > passthrough {
		t.popPassthrough(emitCloseTags)
	}
	t.popPassthrough(emitCloseTags)
}

// closeStackEntriesFrom implicitly closes every entry from fromIndex up,
// innermost first, along with the forwarded elements inside each.
func (t *tagBalancingHtmlStreamEventReceiver) closeStackEntriesFrom(fromIndex int, emitCloseTags bool) {
	closesTemplate := false
	for i := fromIndex; i < t.openElements.size(); i++ {
		if t.openElements.get(i) == templateTag {
			closesTemplate = true
		}
	}
	if closesTemplate {
		// Formatting inside template content must not resume outside it.
		t.toResumeInReverse.clear()
		t.resumeOnlyOutsideRawText.clear()
	}
	for i := t.openElements.size() - 1; i >= fromIndex; i-- {
		unclosed := t.openElements.get(i)
		resumedFromListItemStart := t.resumedFormattingFromListItemStart.get(i)
		t.closePassthroughsInside(i, emitCloseTags)
		if emitCloseTags && t.shouldSendClose(i) {
			t.underlying.closeTag(balancerMetadata.canonNameForIndex(unclosed))
		}
		if unclosed == templateTag {
			closesTemplate = false
		} else if !closesTemplate && balancerMetadata.resumable(unclosed) {
			t.queueForResumptionFromListItemStart(unclosed, resumedFromListItemStart)
		}
		t.discardStackSuffix(i)
	}
}

// emittedForeignFormAbove returns the nearest emitted foreign form whose
// lexical close clears an older pointer.
func (t *tagBalancingHtmlStreamEventReceiver) emittedForeignFormAbove(pointerTarget int) int {
	for i := t.openElements.size() - 1; i > pointerTarget; i-- {
		if t.openElements.get(i) == formTag &&
			t.inputElementsInForeignContent.get(i) &&
			t.sentToUnderlying.get(i) &&
			t.outputElements.get(i) == formTag &&
			t.outputElementsInForeignContent.get(i) {
			return i
		}
	}
	return -1
}

// closeStackFrom closes and removes index and every logical descendant.
func (t *tagBalancingHtmlStreamEventReceiver) closeStackFrom(index, closedElement int) {
	t.closeStackFromEmitting(index, closedElement, true)
}

// closeStackFromEmitting removes a suffix, optionally emitting closes not
// already sent by policy.
func (t *tagBalancingHtmlStreamEventReceiver) closeStackFromEmitting(
	index, closedElement int, emitCloseTags bool) {
	freeItemAfterSelect := -1
	for i := index; i < t.openElements.size(); i++ {
		if t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
			t.outputElements.get(i) == selectTag &&
			!t.outputElementsInForeignContent.get(i) {
			candidate := t.freeOutputListItemBelow(i)
			if candidate >= 0 && candidate < index {
				freeItemAfterSelect = candidate
			}
			break
		}
	}
	emittedItemList := -1
	if closedElement == liTag && index > 0 &&
		t.openElements.get(index) == liTag &&
		t.sentToUnderlying.get(index) && !t.pushedOut.get(index) &&
		t.outputElements.get(index) == liTag &&
		!t.outputElementsInForeignContent.get(index) {
		parent := index - 1
		parentElement := t.openElements.get(parent)
		if (parentElement == ulTag || parentElement == olTag) &&
			t.inputElementSerials.get(parent) == 0 &&
			t.sentToUnderlying.get(parent) && !t.pushedOut.get(parent) &&
			t.outputElements.get(parent) == noOutputElement {
			emittedItemList = parent
		}
	}
	t.forgetListOutputContextsFrom(index)
	if closedElement == tableTag &&
		t.outputElements.get(index) == tableTag &&
		t.sentToUnderlying.get(index) &&
		!t.pushedOut.get(index) &&
		!t.outputElementsInForeignContent.get(index) {
		t.outputlessTablePartsMayBeOpen = false
		t.outputlessTablePartsOpenedAtEvent = -1
	}
	if closedElement == tableTag && t.outputElements.get(index) != tableTag {
		t.detachOutputlessTableWithEmittedParts(index)
		for i := index + 1; i < t.openElements.size(); i++ {
			outputElement := t.outputElements.get(i)
			if t.sentToUnderlying.get(i) &&
				!t.pushedOut.get(i) &&
				outputElement != noOutputElement &&
				tablePartsSet.get(outputElement) {
				t.markOutputlessTablePartsMayBeOpen()
				break
			}
		}
	}
	if closedElement == templateTag {
		// Formatting inside template content must not resume outside it.
		t.toResumeInReverse.clear()
		t.resumeOnlyOutsideRawText.clear()
	}
	last := t.openElements.size()
	for last--; last > index; last-- {
		unclosed := t.openElements.get(last)
		resumedFromListItemStart := t.resumedFormattingFromListItemStart.get(last)
		sendClose := emitCloseTags && t.shouldSendClose(last)
		t.closePassthroughsInside(last, emitCloseTags)
		t.openElements.remove(last)
		t.inputElementSerials.remove(last)
		t.outputElements.remove(last)
		t.resumedFormattingFromListItemStart.clear(last)
		if sendClose {
			t.underlying.closeTag(balancerMetadata.canonNameForIndex(unclosed))
		}
		t.sentToUnderlying.clear(last)
		t.inputElementsInForeignContent.clear(last)
		t.outputElementsInForeignContent.clear(last)
		t.outputElementsStartForeignContent.clear(last)
		t.formPointerTargets.clear(last)
		t.clearedFormPointerTargets.clear(last)
		t.staleOutputFormPointerTargets.clear(last)
		t.pushedOut.clear(last)
		t.impliedInputTables.clear(last)
		t.outputlessImpliedSelects.clear(last)
		t.outputTableUnavailable.clear(last)
		t.outputlessTablesWithEmittedParts.clear(last)
		t.pushedMappedTemplateOutputOpen.clear(last)
		t.suppressedMappedForeignSubtrees.clear(last)
		if closedElement != templateTag && balancerMetadata.resumable(unclosed) {
			t.queueForResumptionFromListItemStart(unclosed, resumedFromListItemStart)
		}
	}
	t.closePassthroughsInside(index, emitCloseTags)
	if emitCloseTags && t.shouldSendClose(index) {
		t.underlying.closeTag(balancerMetadata.canonNameForIndex(closedElement))
	}
	t.sentToUnderlying.clear(index)
	t.inputElementsInForeignContent.clear(index)
	t.outputElementsInForeignContent.clear(index)
	t.outputElementsStartForeignContent.clear(index)
	t.formPointerTargets.clear(index)
	t.clearedFormPointerTargets.clear(index)
	t.staleOutputFormPointerTargets.clear(index)
	t.pushedOut.clear(index)
	t.impliedInputTables.clear(index)
	t.outputlessImpliedSelects.clear(index)
	t.outputTableUnavailable.clear(index)
	t.outputlessTablesWithEmittedParts.clear(index)
	t.pushedMappedTemplateOutputOpen.clear(index)
	t.suppressedMappedForeignSubtrees.clear(index)
	t.openElements.remove(index)
	t.inputElementSerials.remove(index)
	t.outputElements.remove(index)
	t.resumedFormattingFromListItemStart.clear(index)
	if emittedItemList >= 0 {
		t.outputlessImpliedListAfterEmittedItem = emittedItemList
	}
	if freeItemAfterSelect >= 0 {
		t.outputListItemAfterClosedSelect = freeItemAfterSelect
	}
}

// formWillEmitAsHtml reports whether the policy will emit this input form as an
// HTML form, along with the attribute list with the form's policies applied.
func (t *tagBalancingHtmlStreamEventReceiver) formWillEmitAsHtml(attrs []string) (bool, []string) {
	if p, ok := t.underlying.(formPointerPolicy); ok {
		return p.prepareForFormStart(attrs)
	}
	// Without policy feedback, names pass through unchanged.
	_, isOpenTagPolicy := t.underlying.(openTagOutputPolicy)
	return !isOpenTagPolicy, attrs
}

// clearFormPointerWithBalancedPair emits the ignored start and
// pointer-clearing end as a balanced pair.
func (t *tagBalancingHtmlStreamEventReceiver) clearFormPointerWithBalancedPair() bool {
	if t.effectiveNestingDepth() >= t.nestingLimit {
		return false
	}
	if p, ok := t.underlying.(formPointerPolicy); ok {
		return p.clearFormPointerWithBalancedPair()
	}
	if _, ok := t.underlying.(openTagOutputPolicy); ok {
		return false
	}
	noAttrs := make([]string, 0, 2)
	t.underlying.openTag("form", noAttrs)
	t.underlying.closeTag("form")
	return true
}

// retireClearedOutputFormPointer makes a later emitted HTML form stable against
// another sanitization.
func (t *tagBalancingHtmlStreamEventReceiver) retireClearedOutputFormPointer() {
	index := t.clearedFormPointerTargets.previousSetBit(t.openElements.size() - 1)
	if index < 0 {
		return
	}
	if !t.staleOutputFormPointerTargets.get(index) {
		// The serialized reset pair already clears this pointer.  Keep the old
		// form open: a browser can insert the new form inside it, and the marker
		// remains useful after that new form closes.
		return
	}
	if t.hasOpenHtmlOutputTableAbove(index) {
		if !t.clearFormPointerWithBalancedPair() {
			t.closeStackFrom(index, formTag)
		} else {
			t.staleOutputFormPointerTargets.clear(index)
		}
		return
	}
	t.retireOutputFormKeepingLogicalDescendants(index)
}

// retireOutputFormKeepingLogicalDescendants closes a form and its output
// descendants while retaining their logical input entries.
func (t *tagBalancingHtmlStreamEventReceiver) retireOutputFormKeepingLogicalDescendants(formIndex int) {
	oldSize := t.openElements.size()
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
		descendants[i] = t.openElements.get(stackIndex)
		descendantSerials[i] = t.inputElementSerials.get(stackIndex)
		descendantOutputs[i] = t.outputElements.get(stackIndex)
		descendantsAreForeign[i] = t.inputElementsInForeignContent.get(stackIndex)
		descendantOutputsAreForeign[i] = t.outputElementsInForeignContent.get(stackIndex)
		descendantOutputsStartForeign[i] = t.outputElementsStartForeignContent.get(stackIndex)
		descendantsWereSent[i] = t.sentToUnderlying.get(stackIndex)
		descendantFormPointerTargets[i] = t.formPointerTargets.get(stackIndex)
		descendantClearedFormPointerTargets[i] = t.clearedFormPointerTargets.get(stackIndex)
		descendantStaleFormPointerTargets[i] = t.staleOutputFormPointerTargets.get(stackIndex)
		descendantsArePushedOut[i] = t.pushedOut.get(stackIndex)
		descendantsAreImpliedInputTables[i] = t.impliedInputTables.get(stackIndex)
		descendantsAreOutputlessImpliedSelects[i] = t.outputlessImpliedSelects.get(stackIndex)
		descendantOutputTablesWereUnavailable[i] = t.outputTableUnavailable.get(stackIndex)
		descendantOutputlessTablesHadEmittedParts[i] = t.outputlessTablesWithEmittedParts.get(stackIndex)
		descendantSuppressedMappedForeignTemplates[i] = t.suppressedMappedForeignSubtrees.get(stackIndex)
		descendantFormattingFromListItemStart[i] = t.resumedFormattingFromListItemStart.get(stackIndex)
	}
	// Close the output suffix explicitly.  The library policy would do this
	// itself when it sees </form>, but an arbitrary receiver only sees the
	// events we send it and must receive a balanced close for every open.
	for i := oldSize - 1; i > formIndex; i-- {
		t.closePassthroughsInside(i, true)
		if t.shouldSendClose(i) {
			t.underlying.closeTag(balancerMetadata.canonNameForIndex(t.openElements.get(i)))
		}
	}
	t.closePassthroughsInside(formIndex, true)
	if t.sentToUnderlying.get(formIndex) && !t.pushedOut.get(formIndex) {
		t.underlying.closeTag("form")
	}
	t.forgetListOutputContextsFrom(formIndex)
	for i := oldSize - 1; i >= formIndex; i-- {
		t.openElements.remove(i)
		t.inputElementSerials.remove(i)
		t.outputElements.remove(i)
		t.resumedFormattingFromListItemStart.clear(i)
		t.sentToUnderlying.clear(i)
		t.inputElementsInForeignContent.clear(i)
		t.outputElementsInForeignContent.clear(i)
		t.outputElementsStartForeignContent.clear(i)
		t.formPointerTargets.clear(i)
		t.clearedFormPointerTargets.clear(i)
		t.staleOutputFormPointerTargets.clear(i)
		t.pushedOut.clear(i)
		t.impliedInputTables.clear(i)
		t.outputlessImpliedSelects.clear(i)
		t.outputTableUnavailable.clear(i)
		t.outputlessTablesWithEmittedParts.clear(i)
		t.pushedMappedTemplateOutputOpen.clear(i)
		t.suppressedMappedForeignSubtrees.clear(i)
	}
	for i := descendantCount - 1; i >= 0; i-- {
		if balancerMetadata.resumable(descendants[i]) {
			t.queueForResumptionFromListItemStart(
				descendants[i], descendantFormattingFromListItemStart[i])
		}
	}
	for i := 0; i < descendantCount; i++ {
		if balancerMetadata.resumable(descendants[i]) {
			continue
		}
		stackIndex := t.openElements.size()
		t.openElements.add(descendants[i])
		t.inputElementSerials.add(descendantSerials[i])
		t.outputElements.add(descendantOutputs[i])
		t.resumedFormattingFromListItemStart.setBit(
			stackIndex, descendantFormattingFromListItemStart[i])
		t.sentToUnderlying.setBit(
			stackIndex, descendantsArePushedOut[i] && descendantsWereSent[i])
		t.inputElementsInForeignContent.setBit(stackIndex, descendantsAreForeign[i])
		t.outputElementsInForeignContent.setBit(stackIndex, descendantOutputsAreForeign[i])
		t.outputElementsStartForeignContent.setBit(stackIndex, descendantOutputsStartForeign[i])
		t.formPointerTargets.setBit(stackIndex, descendantFormPointerTargets[i])
		t.clearedFormPointerTargets.setBit(stackIndex, descendantClearedFormPointerTargets[i])
		t.staleOutputFormPointerTargets.setBit(stackIndex, descendantStaleFormPointerTargets[i])
		t.pushedOut.setBit(stackIndex, descendantsArePushedOut[i])
		t.impliedInputTables.setBit(stackIndex, descendantsAreImpliedInputTables[i])
		t.outputlessImpliedSelects.setBit(stackIndex, descendantsAreOutputlessImpliedSelects[i])
		t.outputTableUnavailable.setBit(stackIndex, descendantOutputTablesWereUnavailable[i])
		t.outputlessTablesWithEmittedParts.setBit(stackIndex, descendantOutputlessTablesHadEmittedParts[i])
		t.pushedMappedTemplateOutputOpen.clear(stackIndex)
		t.suppressedMappedForeignSubtrees.setBit(
			stackIndex, descendantSuppressedMappedForeignTemplates[i])
	}
}

// hasOpenHtmlOutputTableAbove reports whether an emitted HTML table is still
// physically open above the form, with no emitted HTML template changing the
// form-end-tag rules.
func (t *tagBalancingHtmlStreamEventReceiver) hasOpenHtmlOutputTableAbove(formIndex int) bool {
	sawTable := false
	for i := formIndex + 1; i < t.openElements.size(); i++ {
		if !t.sentToUnderlying.get(i) ||
			t.pushedOut.get(i) ||
			t.outputElementsInForeignContent.get(i) {
			continue
		}
		outputElement := t.outputElements.get(i)
		if outputElement == templateTag {
			return false
		}
		if outputElement == tableTag {
			sawTable = true
		}
	}
	return sawTable
}

// hasOpenHtmlOutputTemplate reports whether an emitted HTML template is open on
// the logical output stack.
func (t *tagBalancingHtmlStreamEventReceiver) hasOpenHtmlOutputTemplate() bool {
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.sentToUnderlying.get(i) &&
			!t.pushedOut.get(i) &&
			!t.outputElementsInForeignContent.get(i) &&
			t.outputElements.get(i) == templateTag {
			return true
		}
	}
	return false
}

// hasOpenElementInScope reports whether elIndex occurs before its end-tag scope
// is bounded.
func (t *tagBalancingHtmlStreamEventReceiver) hasOpenElementInScope(elIndex int) bool {
	blockingScopes := int(scopeForEndTag[elIndex])
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElementIndex := t.openElements.get(i)
		if openElementIndex == elIndex {
			return true
		}
		if int(scopesByElement[openElementIndex])&blockingScopes != 0 {
			return false
		}
	}
	return false
}

// mayHavePhysicalOutputTable reports whether downstream can still be in a
// physical table insertion mode.
func (t *tagBalancingHtmlStreamEventReceiver) mayHavePhysicalOutputTable() bool {
	if t.policyOnlyTableMayBeOpen {
		return true
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.sentToUnderlying.get(i) &&
			!t.pushedOut.get(i) &&
			t.outputElements.get(i) == tableTag &&
			!t.outputElementsInForeignContent.get(i) {
			return true
		}
	}
	return false
}

// outputTableNeedsTextPreparation reports whether input balancing missed text
// foster-parenting in the output.
func (t *tagBalancingHtmlStreamEventReceiver) outputTableNeedsTextPreparation(tableContext int) bool {
	// A literal-content element above a table consumes text in its own
	// tokenizer state instead of applying the table insertion mode.
	last := -1
	if tableContext >= 0 {
		last = tableContext
	}
	for i := t.openElements.size() - 1; i > last; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) {
			continue
		}
		outputElement := t.outputElements.get(i)
		if outputElement == noOutputElement {
			continue
		}
		if hasSpecialTextModeForIndex(outputElement) {
			return false
		}
		break
	}
	if tableContext == policyOnlyTableContext {
		return true
	}
	return tableContext >= 0 &&
		tableContext < t.openElements.size() &&
		(t.openElements.get(tableContext) != t.outputElements.get(tableContext) ||
			!t.outputSuffixMatchesInput(tableContext))
}

// text handles a text chunk.
func (t *tagBalancingHtmlStreamEventReceiver) text(text string) {
	t.resetMappedForeignTableSuppressionIfPolicyEnded()
	t.resetDroppedSuppressedTableIfPolicyEnded()
	t.syncOutputSelectState()
	isInterElementWhitespace := isInterElementWhitespace(text)
	tablePolicy := t.pushedOutTablePolicy()
	suppressingPolicySubtree := tablePolicy != nil &&
		tablePolicy.isSuppressingOutputAndContent()
	if isInterElementWhitespace {
		nOpenElements := t.openElements.size()
		if nOpenElements != 0 {
			top := t.openElements.get(nOpenElements - 1)
			if !balancerMetadata.canContainText(top) ||
				// Use this as a proxy for whether or not a manufactured node is
				// needed.  If it is, then skip the inter-element space and don't
				// manufacture a node.
				len(balancerMetadata.impliedElements(top, aTag)) != 0 {
				return
			}
		}
	} else if !suppressingPolicySubtree {
		t.insertionPointIsInForeignContent = t.textIsInForeignContent()
		t.prepareForContent(TextNode)
		if t.mayHavePhysicalOutputTable() {
			outputTableContext := t.outputTableContextForStart()
			if outputTableContext != -1 &&
				t.outputTableNeedsTextPreparation(outputTableContext) {
				t.retireOutputTableForFosteredContent(outputTableContext)
			}
		}
	}

	// The nesting limit bounds how deep the *output* nests; it is not a
	// licence to drop content.  Suppressing the text here meant that markup
	// nested past the limit came out as a well-formed stack of empty elements
	// with the author's text deleted from the middle of it, silently.  Emit
	// the text and let it flatten into the deepest element we did open, which
	// is what a browser's own depth limit does.  Text is escaped downstream,
	// so it cannot become markup.
	//
	// The exception is content the policy would have suppressed had it seen
	// the start tag we dropped: a script body must not resurface as visible
	// text just because it sat below the limit.
	stackTopIndex := t.openElements.size() - 1
	if t.droppedSkippableDepth == 0 &&
		(stackTopIndex < 0 || !t.suppressedMappedForeignSubtrees.get(stackTopIndex)) {
		if !isInterElementWhitespace && t.hasOpenHtmlOutputSelect() {
			t.outputSelectHasText = true
		}
		t.underlying.text(text)
	}
}

// isHeaderElement reports whether the element index names a header element.
func isHeaderElement(elIndex int) bool {
	canonElementName := balancerMetadata.canonNameForIndex(elIndex)
	return isHeaderElementName(canonElementName)
}

func isHeaderElementName(canonElementName string) bool {
	return len(canonElementName) == 2 &&
		(canonElementName[0]|32) == 'h' &&
		canonElementName[1] <= '9'
}

// pushOutTable pushes an open table out of the way, closing it in the output.
func (t *tagBalancingHtmlStreamEventReceiver) pushOutTable(topIndex int) {
	reachesTable := false
	for i := topIndex; i >= 0 && tableContextSet.get(t.openElements.get(i)); i-- {
		if t.openElements.get(i) == tableTag {
			reachesTable = true
			break
		}
	}
	if !reachesTable {
		t.closeStackFrom(topIndex, t.openElements.get(topIndex))
		return
	}
	var formPolicy formPointerPolicy
	if p, ok := t.underlying.(formPointerPolicy); ok {
		formPolicy = p
	}
	policyPushedOutTableAroundRetiredForm := false
	if formPolicy != nil && formPolicy.hasRetiredFormTextContext() {
		// Unrecognized descendants are forwarded without a balancer stack
		// entry.  End them first so the retired form is again the top logical
		// policy entry; this is the same close they would receive below before
		// the table itself is closed.
		t.closePassthroughsInside(topIndex, true)
		policyPushedOutTableAroundRetiredForm = formPolicy.pushOutTableAroundRetiredForm()
	}
	for i := topIndex; i >= 0; i-- {
		elIndex := t.openElements.get(i)
		if !tableContextSet.get(elIndex) {
			break
		}
		if !t.pushedOut.get(i) {
			leaveMappedTemplateOpen := elIndex == tableTag &&
				t.sentToUnderlying.get(i) &&
				t.outputElements.get(i) == templateTag &&
				!t.outputElementsInForeignContent.get(i) &&
				t.hasOutputlessTemplateBelow(i)
			if t.sentToUnderlying.get(i) && !leaveMappedTemplateOpen &&
				!policyPushedOutTableAroundRetiredForm {
				t.closePassthroughsInside(i, true)
				t.underlying.closeTag(balancerMetadata.canonNameForIndex(elIndex))
			}
			t.pushedOut.set(i)
			t.pushedMappedTemplateOutputOpen.setBit(i, leaveMappedTemplateOpen)
		}
		if elIndex == tableTag {
			break
		}
	}
}

// returnToPushedOutTable handles a table part, or a table, arriving while a
// table is pushed out, as a browser does.
func (t *tagBalancingHtmlStreamEventReceiver) returnToPushedOutTable(elIndex int) {
	top := t.pushedOut.length() - 1 // The nearest pushed-out entry.
	pushedTable := top
	for pushedTable >= 0 &&
		t.pushedOut.get(pushedTable) &&
		t.openElements.get(pushedTable) != tableTag {
		pushedTable--
	}
	tableWasPushedWithContext := pushedTable >= 0 && pushedTable < top
	tableScope := int(scopeForEndTag[tableTag])
	for i := t.openElements.size() - 1; i > top; i-- {
		if int(scopesByElement[t.openElements.get(i)])&tableScope != 0 {
			return
		}
	}
	for i := t.openElements.size() - 1; i > top; i-- {
		t.closePassthroughsInside(i, true)
		t.forgetListOutputContextsFrom(i)
		resumedFromListItemStart := t.resumedFormattingFromListItemStart.get(i)
		unclosed := t.openElements.remove(i)
		t.inputElementSerials.remove(i)
		t.outputElements.remove(i)
		t.resumedFormattingFromListItemStart.clear(i)
		if t.sentToUnderlying.get(i) {
			t.underlying.closeTag(balancerMetadata.canonNameForIndex(unclosed))
		}
		t.sentToUnderlying.clear(i)
		t.inputElementsInForeignContent.clear(i)
		t.outputElementsInForeignContent.clear(i)
		t.outputElementsStartForeignContent.clear(i)
		t.formPointerTargets.clear(i)
		t.clearedFormPointerTargets.clear(i)
		t.staleOutputFormPointerTargets.clear(i)
		t.impliedInputTables.clear(i)
		t.outputlessImpliedSelects.clear(i)
		if balancerMetadata.resumable(unclosed) {
			t.queueForResumptionFromListItemStart(unclosed, resumedFromListItemStart)
		}
		t.outputTableUnavailable.clear(i)
		t.outputlessTablesWithEmittedParts.clear(i)
		t.pushedMappedTemplateOutputOpen.clear(i)
		t.suppressedMappedForeignSubtrees.clear(i)
	}
	for top >= 0 && t.pushedOut.get(top) {
		if t.canHold(elIndex, t.openElements.get(top), top) {
			break
		}
		t.closePassthroughsInside(top, true)
		if t.isRetiredInputTable(top) || t.pushedMappedTemplateOutputOpen.get(top) {
			t.underlying.closeTag("table")
		}
		t.detachOutputlessTableWithEmittedParts(top)
		t.forgetListOutputContextsFrom(top)
		t.openElements.remove(top)
		t.inputElementSerials.remove(top)
		t.outputElements.remove(top)
		t.resumedFormattingFromListItemStart.clear(top)
		t.sentToUnderlying.clear(top)
		t.inputElementsInForeignContent.clear(top)
		t.outputElementsInForeignContent.clear(top)
		t.outputElementsStartForeignContent.clear(top)
		t.formPointerTargets.clear(top)
		t.clearedFormPointerTargets.clear(top)
		t.staleOutputFormPointerTargets.clear(top)
		t.pushedOut.clear(top)
		t.impliedInputTables.clear(top)
		t.outputlessImpliedSelects.clear(top)
		t.outputTableUnavailable.clear(top)
		t.pushedMappedTemplateOutputOpen.clear(top)
		t.suppressedMappedForeignSubtrees.clear(top)
		top--
	}
	if top < 0 || !t.pushedOut.get(top) {
		return
	}
	start := top
	for start > 0 && t.pushedOut.get(start-1) {
		start--
	}
	if pushedTable >= 0 &&
		t.outputElements.get(pushedTable) == tableTag &&
		!t.outputTableUnavailable.get(pushedTable) &&
		!t.outputElementsInForeignContent.get(pushedTable) {
		// A browser clears its stack back to the table context before it
		// reprocesses the part, so elements forwarded in front of the table
		// are closed before the table reopens.
		t.closePassthroughsInside(start, true)
	} else {
		// No table reopens in the output, so the elements forwarded in front
		// of the logical table stay open below and now precede its reopened
		// entries.
		for i := t.passthroughDepths.size() - 1; i >= 0 && t.passthroughDepths.get(i) > start; i-- {
			t.passthroughDepths.set(i, start)
		}
	}
	// Pop the run and push it back, outermost first, opening each again.
	n := top - start + 1
	run := make([]int, n)
	runSerials := make([]int, n)
	runInputForeign := make([]bool, n)
	runFormPointerTarget := make([]bool, n)
	runClearedFormPointerTarget := make([]bool, n)
	runStaleOutputFormPointerTarget := make([]bool, n)
	runImpliedInputTable := make([]bool, n)
	runOutputlessTableWithEmittedParts := make([]bool, n)
	runMappedTemplateOutputOpen := make([]bool, n)
	runSuppressedMappedForeignTemplates := make([]bool, n)
	runOutputElements := make([]int, n)
	runOutputForeign := make([]bool, n)
	runOutputStartsForeign := make([]bool, n)
	runFormattingFromListItemStart := make([]bool, n)
	for i := n - 1; i >= 0; i-- {
		runInputForeign[i] = t.inputElementsInForeignContent.get(start + i)
		runFormPointerTarget[i] = t.formPointerTargets.get(start + i)
		runClearedFormPointerTarget[i] = t.clearedFormPointerTargets.get(start + i)
		runStaleOutputFormPointerTarget[i] = t.staleOutputFormPointerTargets.get(start + i)
		runImpliedInputTable[i] = t.impliedInputTables.get(start + i)
		runOutputlessTableWithEmittedParts[i] = t.outputlessTablesWithEmittedParts.get(start + i)
		runMappedTemplateOutputOpen[i] = t.pushedMappedTemplateOutputOpen.get(start + i)
		runSuppressedMappedForeignTemplates[i] = t.suppressedMappedForeignSubtrees.get(start + i)
		runOutputElements[i] = t.outputElements.get(start + i)
		runOutputForeign[i] = t.outputElementsInForeignContent.get(start + i)
		runOutputStartsForeign[i] = t.outputElementsStartForeignContent.get(start + i)
		runFormattingFromListItemStart[i] = t.resumedFormattingFromListItemStart.get(start + i)
		if t.isRetiredInputTable(start + i) {
			t.underlying.closeTag("table")
		}
		runSerials[i] = t.inputElementSerials.get(start + i)
		t.forgetListOutputContextsFrom(start + i)
		run[i] = t.openElements.remove(start + i)
		t.inputElementSerials.remove(start + i)
		t.outputElements.remove(start + i)
		t.resumedFormattingFromListItemStart.clear(start + i)
		t.sentToUnderlying.clear(start + i)
		t.inputElementsInForeignContent.clear(start + i)
		t.outputElementsInForeignContent.clear(start + i)
		t.outputElementsStartForeignContent.clear(start + i)
		t.formPointerTargets.clear(start + i)
		t.clearedFormPointerTargets.clear(start + i)
		t.staleOutputFormPointerTargets.clear(start + i)
		t.pushedOut.clear(start + i)
		t.impliedInputTables.clear(start + i)
		t.outputlessImpliedSelects.clear(start + i)
		t.outputTableUnavailable.clear(start + i)
		t.outputlessTablesWithEmittedParts.clear(start + i)
		t.pushedMappedTemplateOutputOpen.clear(start + i)
		t.suppressedMappedForeignSubtrees.clear(start + i)
	}
	t.foreignRootPendingTableReturn = ""
	policy := t.pushedOutTablePolicy()
	for i := 0; i < n; i++ {
		mappedTemplateStillOpen := runMappedTemplateOutputOpen[i]
		outputElementIndex := noOutputElement
		if mappedTemplateStillOpen {
			outputElementIndex = runOutputElements[i]
		}
		sent := mappedTemplateStillOpen || t.effectiveNestingDepth() < t.nestingLimit
		if sent && !mappedTemplateStillOpen {
			attrs := make([]string, 0, 2)
			if run[i] == tableTag && policy != nil {
				policy.openReopenedTable(attrs)
				outputElementIndex = t.outputElementIndexForLastOpenTag(run[i])
			} else {
				outputElementIndex = t.openElement(run[i], attrs)
			}
		}
		outputElementIsForeign := mappedTemplateStillOpen && runOutputForeign[i]
		if !mappedTemplateStillOpen {
			outputElementIsForeign = sent && t.lastOutputElementUsedForeignContentRules()
		}
		stackIndex := t.openElements.size()
		t.openElements.add(run[i])
		t.inputElementSerials.add(runSerials[i])
		t.outputElements.add(outputElementIndex)
		t.resumedFormattingFromListItemStart.setBit(
			stackIndex, runFormattingFromListItemStart[i])
		t.sentToUnderlying.setBit(stackIndex, sent)
		t.inputElementsInForeignContent.setBit(stackIndex, runInputForeign[i])
		t.outputElementsInForeignContent.setBit(stackIndex, outputElementIsForeign)
		if mappedTemplateStillOpen {
			t.outputElementsStartForeignContent.setBit(stackIndex, runOutputStartsForeign[i])
		} else {
			t.outputElementsStartForeignContent.setBit(stackIndex,
				sent && outputElementIndex != noOutputElement &&
					t.lastOutputElementStartsForeignContent(
						balancerMetadata.canonNameForIndex(run[i])))
		}
		t.formPointerTargets.setBit(stackIndex, runFormPointerTarget[i])
		t.clearedFormPointerTargets.setBit(stackIndex, runClearedFormPointerTarget[i])
		t.staleOutputFormPointerTargets.setBit(stackIndex, runStaleOutputFormPointerTarget[i])
		t.impliedInputTables.setBit(stackIndex, runImpliedInputTable[i])
		t.outputlessImpliedSelects.clear(stackIndex)
		t.pushedMappedTemplateOutputOpen.clear(stackIndex)
		t.suppressedMappedForeignSubtrees.setBit(stackIndex, runSuppressedMappedForeignTemplates[i])
		if !mappedTemplateStillOpen &&
			policy != nil &&
			run[i] == tableTag &&
			outputElementIndex != tableTag &&
			(!runImpliedInputTable[i] ||
				tableWasPushedWithContext ||
				policy.reopenedTableWasRenamed()) {
			t.outputTableUnavailable.set(stackIndex)
		}
		t.outputlessTablesWithEmittedParts.setBit(stackIndex, runOutputlessTableWithEmittedParts[i])
	}
}
