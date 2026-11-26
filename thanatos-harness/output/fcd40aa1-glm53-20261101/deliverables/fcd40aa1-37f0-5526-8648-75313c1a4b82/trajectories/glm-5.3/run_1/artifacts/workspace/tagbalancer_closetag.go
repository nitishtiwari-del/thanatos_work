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

// CloseTag balances the input around an end tag and forwards it.
func (b *TagBalancer) CloseTag(elementName string) {
	if b.pendingUnrecognizedHtmlTextElement != "" {
		closesPendingTextElement :=
			toLowerCase(b.pendingUnrecognizedHtmlTextElement) == toLowerCase(elementName)
		b.retirePendingUnrecognizedHtmlTextElement()
		if closesPendingTextElement {
			return
		}
	}
	b.resetMappedForeignTableSuppressionIfPolicyEnded()
	b.resetDroppedSuppressedTableIfPolicyEnded()
	b.syncOutputSelectState()
	canonElementName := canonicalElementName(elementName)

	elIndex := tables.indexForName(canonElementName)
	if elIndex == selectTag {
		b.retireOutputlessImpliedListBeforeContent()
		if !b.hasOpenTemplateElement() {
			b.htmlInputSelectIsOpen = false
		}
	}
	parsingTemplateContents := elIndex == formTag && b.hasOpenTemplateElement()
	formElementPointerWasSet := elIndex == formTag && b.foreignContent.formElementPointerIsSet()
	var retiredFormPolicy FormPointerPolicy
	if elIndex == formTag {
		if p, ok := b.underlying.(FormPointerPolicy); ok {
			retiredFormPolicy = p
		}
	}
	hasRetiredFormTextContext := retiredFormPolicy != nil &&
		retiredFormPolicy.HasRetiredFormTextContext()
	retiredFormEndIsInScope := !hasRetiredFormTextContext ||
		retiredFormPolicy.RetiredFormTextContextAllowsEndTag()
	foreignRootBefore := b.foreignContent.outermostForeignElementName()
	outputForeignRootBefore := b.outputForeignContentRootName()
	forwardedPart := -1
	if tableParts.get(elIndex) {
		forwardedPart = b.indexOfPassthroughNamed(canonElementName)
	}
	if !b.pushedOut.isEmpty() &&
		b.foreignContent.isInForeignContent() &&
		!b.foreignContent.hasForeignElementNamed(canonElementName) &&
		!b.hasOpenElementInScope(elIndex) {
		// The foreign end-tag algorithm reprocesses this under HTML rules, but
		// the pushed-out table bounds its scope and there is no target before
		// that boundary, so the end tag is ignored.  Keeping the known foreign
		// current node prevents later foreign names from being balanced as
		// HTML or spuriously returning to the table.
		b.foreignContent.ignoreEndTagUnderHtmlRules()
	} else if forwardedPart >= 0 &&
		b.passthroughSerials.get(forwardedPart) == 0 &&
		b.foreignContent.isInForeignContent() &&
		!b.foreignContent.hasForeignElementNamed(canonElementName) {
		// A table part forwarded as the foreign element its output is, while
		// the input parser ignored its start at an integration point, has no
		// node in the input parser.  Its end tag is a stray table-scoped end tag
		// there, which a browser ignores without leaving the foreign context,
		// so the tracker is told so instead of giving up on the context; giving
		// up put the list item back inside the root for the next foreign sibling
		// (#492).  With a foreign node of that name open further out, the
		// foreign end-tag algorithm walks through the integration point and pops
		// that node instead, so the tracker processes the end tag as usual.
		b.foreignContent.ignoreEndTagUnderHtmlRules()
	} else {
		b.foreignContent.processEndTag(canonElementName)
	}
	usesForeignContentRules := b.foreignContent.lastTagUsedForeignContentRules()
	// As for a start tag, judged by the output once the tracker is unknown,
	// unless the form that holds the pointer is still open: this end tag then
	// closes it under the HTML rules its start was judged by, whatever the
	// output namespace is now, and the pointer goes with it.  Judging the end
	// afresh left the pointer set when a form in an integration point closed
	// after the tracker gave up, and every later form was dropped for it.
	formUsesHtmlPointerRules := elIndex == formTag &&
		!usesForeignContentRules &&
		!parsingTemplateContents &&
		(!(b.foreignContent.isUnknown() && outputForeignRootBefore != "") ||
			b.formPointerTargets.previousSetBit(b.openElements.length()-1) >= 0)
	if formUsesHtmlPointerRules && retiredFormEndIsInScope {
		b.foreignContent.clearFormElementPointer()
	}
	if elIndex == tableTagIndex && b.droppedSuppressedTableDepth != 0 {
		suppressedTable := b.suppressedMappedForeignTableIndex()
		if suppressedTable >= 0 && !b.hasOpenTableAbove(suppressedTable) {
			b.droppedSuppressedTableDepth--
			return
		}
	}
	if !b.pushedOut.isEmpty() &&
		foreignRootBefore != "" &&
		!usesForeignContentRules &&
		b.foreignContent.outermostForeignElementName() == "" {
		if outputForeignRootBefore != "" {
			b.foreignRootPendingTableReturn = foreignRootBefore
		} else {
			b.foreignRootPendingTableReturn = ""
		}
	}
	if b.droppedSuppressedOptionDepth != 0 {
		tablePolicy := b.pushedOutTablePolicy()
		if tablePolicy == nil || !tablePolicy.IsSuppressingOutputAndContent() {
			b.resetDroppedSuppressedOption()
		} else if elIndex == optionTag &&
			!b.hasTrackedOptionAtOrAbove(b.droppedSuppressedOptionStackDepth) {
			b.droppedSuppressedOptionDepth--
			if b.droppedSuppressedOptionDepth == 0 {
				if b.droppedSuppressedOptionOwnsPolicyEntry {
					b.discardStackSuffix(b.droppedSuppressedOptionStackDepth)
					b.popPassthroughsForwardedSince(
						b.droppedSuppressedOptionPassthroughDepth)
					b.underlying.CloseTag(canonElementName)
				}
				b.resetDroppedSuppressedOption()
			}
			return
		}
	}
	if b.droppedSkippableDepth != 0 && b.contentIsSkippable(canonElementName) {
		b.droppedSkippableDepth--
	}

	if usesForeignContentRules {
		// The end tag matched a foreign node, and a browser pops that node and
		// every node above it.  Close the entries for the popped nodes by
		// identity, innermost first.  Local names are never searched: a node
		// dropped at the nesting limit, or already closed, matches nothing and so
		// cannot reach an older element with the same name.
		b.closeForeignElementsPoppedByLastEndTag()
		return
	}
	if elIndex == formTag &&
		formUsesHtmlPointerRules &&
		formElementPointerWasSet &&
		hasRetiredFormTextContext {
		if !retiredFormEndIsInScope {
			return
		}
		if retiredFormPolicy.CloseRetiredFormTextContext() {
			// The input form was inserted outside the table this receiver implied,
			// then popped only from the serialized output.  The policy kept its
			// logical text context, and this effective form end removes precisely
			// that entry without disturbing descendants left open by the browser.
			return
		}
	}
	if elIndex == unrecognizedTag {
		// Forwarded only for an element the receiver below still has open, after
		// everything opened inside it.  A stray end tag closes nothing.
		passthrough := b.indexOfPassthroughNamed(canonElementName)
		if passthrough >= 0 {
			b.closePassthroughByName(passthrough)
		}
		return
	}

	// Ensure that index is in the scope of closeable elements.
	// This approximates the "has an element in *** scope" predicates defined at
	// https://html.spec.whatwg.org/multipage/parsing.html#has-an-element-in-the-specific-scope
	blockingScopes := scopeForEndTag[elIndex]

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
				for i := b.openElements.length() - 1; i >= 0; i-- {
					if b.openElements.get(i) == formTag &&
						b.inputElementsInForeignContent.get(i) {
						index = i
						break
					}
				}
				if index < 0 {
					return
				}
			} else {
				pointerTarget = b.formPointerTargets.previousSetBit(b.openElements.length() - 1)
				if pointerTarget >= 0 {
					foreignForm := b.emittedForeignFormAbove(pointerTarget)
					if foreignForm >= 0 {
						// A later HTML breakout can leave a foreign form lexically
						// open after the browser has popped it.  Its explicit end
						// tag closes that lexical form but, under HTML rules, clears
						// the older form pointer without popping the descendants of
						// the older form.  Mirror both effects.
						outputFormOwnsPointer :=
							b.sentToUnderlying.get(pointerTarget) &&
								b.outputElements.get(pointerTarget) == formTag &&
								!b.outputElementsInForeignContent.get(pointerTarget)
						b.formPointerTargets.clear(pointerTarget)
						if outputFormOwnsPointer {
							b.clearedFormPointerTargets.set(pointerTarget)
							b.staleOutputFormPointerTargets.clear(pointerTarget)
						}
						b.closeStackFrom(foreignForm, formTag)
						return
					}
					inScope := true
					for i := b.openElements.length() - 1; i > pointerTarget; i-- {
						openElement := b.openElements.get(i)
						if !b.inputElementsInForeignContent.get(i) &&
							!b.isOutputlessSyntheticScopeBoundary(i) &&
							scopesByElement[openElement]&blockingScopes != 0 {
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
			for i := b.openElements.length() - 1; i >= 0; i-- {
				openElementIndex := b.openElements.get(i)
				if isHeaderElement(openElementIndex) {
					elIndex = openElementIndex
					index = i
					break
				}
				openElementScope := scopesByElement[openElementIndex]
				if !b.isOutputlessSyntheticScopeBoundary(i) &&
					openElementScope&blockingScopes != 0 {
					break
				}
			}
		} else {
			for i := b.openElements.length() - 1; i >= 0; i-- {
				openElementIndex := b.openElements.get(i)
				if openElementIndex == elIndex {
					if elIndex == selectTag &&
						b.outputlessImpliedSelects.get(i) &&
						b.hasOpenHtmlOutputSelectBelow(i) {
						// This implied select established no scope in the output.
						// Its end tag reaches the physical select below, so close
						// both logical entries together.
						continue
					}
					index = i
					break
				}
				openElementScope := scopesByElement[openElementIndex]
				if !b.isOutputlessSyntheticScopeBoundary(i) &&
					openElementScope&blockingScopes != 0 {
					break
				}
			}
		}
	}
	{
		// A table part forwarded directly into foreign output is closed by name
		// when the foreign tracker no longer knows it, as after an HTML breakout.
		// It is the innermost element of this name if it was forwarded after the
		// entry found above.
		passthrough := b.indexOfPassthroughNamed(canonElementName)
		if passthrough >= 0 &&
			(index < 0 || b.passthroughDepths.get(passthrough) > index) {
			b.closePassthroughByName(passthrough)
			return
		}
	}
	if index < 0 {
		if formEndUsesPointer && pointerTarget >= 0 {
			b.formPointerTargets.clear(pointerTarget)
			outputFormOwnsPointer := b.sentToUnderlying.get(pointerTarget) &&
				b.outputElements.get(pointerTarget) == formTag &&
				!b.outputElementsInForeignContent.get(pointerTarget)
			if outputFormOwnsPointer {
				b.clearedFormPointerTargets.set(pointerTarget)
				paired := b.hasOpenHtmlOutputTableAbove(pointerTarget) &&
					b.clearFormPointerWithBalancedPair()
				if !paired {
					// Keep the form's extent unchanged unless a later output form
					// actually needs the pointer.  At that point the stale form is
					// closed immediately before the new one is emitted.
					b.staleOutputFormPointerTargets.set(pointerTarget)
				}
			}
		}
		// A formatting element closed with an earlier container and queued to
		// resume is not open, but the end tag is its: a browser drops such an
		// element from its list of active formatting elements, so it is not
		// reconstructed around later content.  Forget it here too.
		if tables.resumableElement(elIndex) {
			b.forgetQueuedFormatting(elIndex)
		}
		return // Don't close unopened tags.
	}

	b.closeStackFrom(index, elIndex)
}

// hasOpenHtmlOutputSelectBelow reports whether an emitted HTML select is open
// below upperBound.
func (b *TagBalancer) hasOpenHtmlOutputSelectBelow(upperBound int) bool {
	for i := upperBound - 1; i >= 0; i-- {
		if b.sentToUnderlying.get(i) &&
			!b.pushedOut.get(i) &&
			b.outputElements.get(i) == selectTag &&
			!b.outputElementsInForeignContent.get(i) {
			return true
		}
	}
	return false
}
