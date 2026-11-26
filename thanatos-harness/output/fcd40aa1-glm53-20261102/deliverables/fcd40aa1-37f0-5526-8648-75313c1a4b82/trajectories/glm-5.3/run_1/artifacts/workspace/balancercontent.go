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

import "fmt"

// prepareForContent prepares the stack for content of this kind, resuming
// queued formatting.
func (t *tagBalancingHtmlStreamEventReceiver) prepareForContent(elIndex int) bool {
	return t.prepareForContentFull(elIndex, true)
}

// prepareForContentForElement is the two-argument form, which does not resume
// formatting.
func (t *tagBalancingHtmlStreamEventReceiver) prepareForContentForElement(
	elIndex int, resumeFormatting bool) bool {
	return t.prepareForContentWithTableEscape(elIndex, resumeFormatting, false)
}

func (t *tagBalancingHtmlStreamEventReceiver) prepareForContentFull(elIndex int, resumeFormatting bool) bool {
	return t.prepareForContentWithTableEscape(elIndex, resumeFormatting, false)
}

func (t *tagBalancingHtmlStreamEventReceiver) prepareForContentWithTableEscape(
	elIndex int, resumeFormatting bool,
	impliedTableEscapesSyntheticSelect bool) bool {
	t.closeFreeOutputItemBeforeSibling(elIndex)
	if elIndex == TextNode || elIndex == selectTag {
		t.retireOutputlessImpliedListBeforeContent()
	}
	return t.prepareForContentWithBoundary(elIndex, resumeFormatting,
		impliedTableEscapesSyntheticSelect,
		t.forwardedForeignRootBoundary(elIndex), true)
}

// retireOutputlessImpliedListBeforeContent retires a browser-invisible list
// inferred for the preceding output item.
func (t *tagBalancingHtmlStreamEventReceiver) retireOutputlessImpliedListBeforeContent() {
	top := t.openElements.size() - 1
	if top != t.outputlessImpliedListAfterEmittedItem {
		return
	}
	if top < 0 || t.inputElementSerials.get(top) != 0 ||
		!t.sentToUnderlying.get(top) || t.pushedOut.get(top) ||
		t.outputElements.get(top) != noOutputElement {
		t.outputlessImpliedListAfterEmittedItem = -1
		return
	}
	element := t.openElements.get(top)
	if element == ulTag || element == olTag {
		if p, ok := t.underlying.(openTagOutputPolicy); ok &&
			p.outputContainerElementName() == "li" {
			// A nested item start already ended that output item for a browser.
			// Keep the logical list so later content gets its own item too.
			t.outputlessImpliedListAfterEmittedItem = -1
			return
		}
		// The inferred list established no output context.  Leaving it open
		// makes later content behave as its next item only on a subsequent
		// pass, after an emitted free item causes the same inference again.
		t.closeStackFrom(top, element)
	}
}

// closeFreeOutputItemBeforeSibling closes a free output item before a dropped
// list implies its sibling.
func (t *tagBalancingHtmlStreamEventReceiver) closeFreeOutputItemBeforeSibling(elIndex int) {
	item := t.outputListItemAfterClosedSelect
	p, ok := t.underlying.(openTagOutputPolicy)
	if item < 0 || item >= t.openElements.size() || !ok ||
		p.outputContainerElementName() != "li" ||
		!t.sentToUnderlying.get(item) || t.pushedOut.get(item) ||
		t.outputElements.get(item) != liTag ||
		t.outputElementsInForeignContent.get(item) {
		return
	}
	container := t.containerIndex()
	if container < 0 {
		return
	}
	list := t.openElements.get(container)
	if list != ulTag && list != olTag {
		return
	}
	impliesItem := elIndex == liTag
	implied := balancerMetadata.impliedElements(list, elIndex)
	for i := 0; !impliesItem && i < len(implied); i++ {
		impliesItem = implied[i] == liTag
	}
	if impliesItem {
		t.closeListItemForStart(item)
	}
}

// closeListItemForStart closes an item while marking its formatting as
// raw-text-sensitive.
func (t *tagBalancingHtmlStreamEventReceiver) closeListItemForStart(item int) {
	t.currentStartClosedListItem = true
	wasClosingListItemForStart := t.closingListItemForStart
	t.closingListItemForStart = true
	defer func() { t.closingListItemForStart = wasClosingListItemForStart }()
	t.closeStackFrom(item, liTag)
}

// prepareForContentWithBoundary is the core preparation.
//
// foreignRootBoundary is judged once for the content and kept while containers
// close for it.  mayCloseOpenListItem is false when preparation re-enters
// itself, which a browser's one walk down the stack for a list item start tag
// does not do: the barriers that walk honoured may have closed since.
func (t *tagBalancingHtmlStreamEventReceiver) prepareForContentWithBoundary(
	elIndex int, resumeFormatting bool,
	impliedTableEscapesSyntheticSelect bool,
	foreignRootBoundary int, mayCloseOpenListItem bool) bool {
	mayOpenAtNestingLimit := true
	retiredFormattingForImplicitOutputTable := false
	if elIndex == TextNode && t.hasOutputlessTableWithEmittedPartsInScope() {
		tablePolicy := t.pushedOutTablePolicy()
		if tablePolicy != nil && !tablePolicy.isSuppressingText() {
			textContainer := t.containerIndex()
			if textContainer >= 0 &&
				tableContextSet.get(t.openElements.get(textContainer)) &&
				t.textIsInLoneHtmlForeignObjectPassthrough(textContainer) {
				// The output has no physical table insertion mode.  Leave text in
				// this standalone integration point instead of foster-parenting it
				// only when the bare parts came directly from the input.
				return true
			}
			maskedTableContext := t.tableContextMaskedForText()
			if maskedTableContext >= 0 {
				t.pushOutTable(maskedTableContext)
			}
		}
	}
	impliedTableEscapesSyntheticSelect = impliedTableEscapesSyntheticSelect ||
		(elIndex == colTag && t.isInSyntheticSelectListItemContext())
	// The flags and the marked-table checks are cheap and usually false; the
	// scan of the whole stack for an output scope boundary comes last.
	if elIndex != TextNode &&
		tablePartsSet.get(elIndex) &&
		((t.outputlessTablePartsMayBeOpen &&
			t.outputlessTablePartsOpenedAtEvent != t.openTagEvent) ||
			t.hasPushedOutputlessTableWithEmittedParts() ||
			t.hasNestedOutputlessTableInCaptionWithEmittedParts()) &&
		t.outputAllowsImplicitTableReturn() {
		retiredFormattingForImplicitOutputTable =
			t.retireFormattingAboveImplicitOutputTable()
	}
	if !t.pushedOut.isEmpty() && elIndex != TextNode && tablePartsSet.get(elIndex) {
		t.returnToPushedOutTable(elIndex)
	}
	if elIndex != TextNode && elIndex != tableTag && tablePartsSet.get(elIndex) {
		preserveOuterOutputlessTableParts :=
			t.hasNestedUnavailableTableAboveEmittedOutputlessTable()
		t.returnToTableContext(elIndex)
		container := t.containerIndex()
		if container >= 0 &&
			tableContextSet.get(t.openElements.get(container)) &&
			!t.hasUnavailableInputTableInScope() {
			// A table part clears a browser's stack back to the table context,
			// which pops any element forwarded inside it that has no entry here.
			// A table the policy dropped or renamed establishes no such context
			// in the output, and its logical parts keep the older path.
			t.closePassthroughsInside(container, true)
		}
		top := t.effectiveContainer(elIndex, container)
		implied := balancerMetadata.impliedElements(top, elIndex)
		if !preserveOuterOutputlessTableParts &&
			len(implied) != 0 && implied[0] == tableTag &&
			(container < 0 || !t.canHold(elIndex, top, container)) {
			// A dropped raw-text container cannot hide an emitted paragraph from
			// the implied table that the output parser will place beside it.
			// A dropped template is not such a container: the part under it is
			// judged where the template stood, and its own content is the
			// part's, so suppressing it would delete the text of a caption the
			// policy keeps (#492, item 2).
			if container >= 0 &&
				!t.isDroppedTemplate(container) &&
				t.outputElements.get(container) == noOutputElement &&
				t.contentIsSkippable(
					balancerMetadata.canonNameForIndex(t.openElements.get(container))) {
				t.droppedSkippableDepth++
				t.closeStackFrom(container, t.openElements.get(container))
			}
			// An orphan table part still needs its table wrapper, but that table
			// must close containers such as p before any of its structure opens.
			mayOpenAtNestingLimit = t.prepareForContentWithTableEscape(
				tableTag, false, impliedTableEscapesSyntheticSelect) && mayOpenAtNestingLimit
		}
	}
	// Push an open table out of the way before anything below asks what
	// contains the content: a browser puts content a table cannot hold in
	// front of the table, so what contains the table contains the content,
	// and it is what decides which elements are implied and what must close.
	if t.needsFosterParenting(elIndex, foreignRootBoundary) {
		tableIndex := t.containerIndex()
		t.pushOutTable(tableIndex)
	}

	// A browser's list item start tag closes an open list item before it
	// inserts the new one, walking down its stack past the formatting
	// elements open inside that item, so the two items are siblings and the
	// formatting is reconstructed inside the second.  Without this the
	// containment metadata answered the open formatting element with a
	// fresh list inside it, and each following item nested one level
	// deeper (#492).
	closedListItemForStart := false
	if elIndex == liTag && mayCloseOpenListItem &&
		!t.contentGoesIntoRawTextElement() &&
		!t.listItemStartPoppedForwardedForeignRoot() {
		itemToClose := t.listItemToCloseForStart(foreignRootBoundary)
		if itemToClose >= 0 {
			t.closeListItemForStart(itemToClose)
			closedListItemForStart = true
		}
	}

	// Content that goes into a forwarded SVG or MathML root is contained by
	// the foreign element, or the integration point, inside that root, not
	// by the HTML entries below it: those imply nothing for it, so it is
	// judged as in a fresh body, where a list item or an option still gets
	// the list or select it must never be emitted without, and closing
	// stops at the root.  Formatting still resumes for it below, as a
	// browser reconstructs it at an integration point.
	stackDepthBeforeImpliedElements := t.openElements.size()
	{
		container := t.containerIndex()
		top := bodyTag
		if container >= foreignRootBoundary {
			top = t.effectiveContainer(elIndex, container)
		}
		if closedListItemForStart {
			if p, ok := t.underlying.(openTagOutputPolicy); ok {
				if p.hasOpenHtmlOutputList() || t.outputlessListIsCurrentContainer() {
					// The list-item start algorithm inserts the new item at the
					// current insertion point after popping the prior item, even if
					// non-special elements sit between that point and the list.
					top = ulTag
				} else {
					outputContainer := t.outputContainerIndex()
					if outputContainer != unrecognizedTag {
						top = outputContainer
					} else {
						top = bodyTag
					}
				}
			}
		}
		// Open implied elements, such as list-items and table cells & rows.
		impliedElIndices := balancerMetadata.impliedElements(top, elIndex)
		if len(impliedElIndices) != 0 {
			startPos := 0
			for i := 0; i < len(impliedElIndices); i++ {
				if impliedElIndices[i] == top {
					startPos = i + 1
					break
				}
			}

			// An option can imply a select where the current table context cannot
			// contain one, for example after a colgroup.  Prepare that implied
			// select like an explicit start tag, then recompute the path after it
			// has closed or pushed out the table.
			if startPos < len(impliedElIndices) &&
				impliedElIndices[startPos] == selectTag &&
				top == colgroupTag &&
				container >= 0 &&
				t.openElements.get(container) != colgroupTag &&
				t.retireMappedOutputContainer(colgroupTag) {
				container = t.containerIndex()
				if container < foreignRootBoundary {
					top = bodyTag
				} else {
					top = t.effectiveContainer(elIndex, container)
				}
				impliedElIndices = balancerMetadata.impliedElements(top, elIndex)
				startPos = startAfter(impliedElIndices, top)
			}
			// The select has to fit where the option's output goes.  An entry
			// the policy dropped, a cell, a caption, a template or any other
			// element, is no container in the output: what holds the option
			// there is the nearest entry below with output, and if that is
			// table structure, which holds no select, the table is pushed out
			// from there, as a browser foster-parents the select before the
			// table, while the dropped entries stay where they are, so that the
			// cell's end tag still closes the option it holds (#492).  A
			// container the policy renamed into table structure is closed
			// instead, since the select cannot go inside it either.
			outputTableEntry := -1
			if startPos < len(impliedElIndices) &&
				impliedElIndices[startPos] == selectTag &&
				container >= 0 &&
				t.sentToUnderlying.get(container) {
				below := container
				for below >= 0 &&
					t.outputElements.get(below) == noOutputElement &&
					t.sentToUnderlying.get(below) {
					below--
				}
				// The scan stops at the select's own logical list item too, which
				// has no output and is not the policy's.
				if below >= 0 &&
					!t.pushedOut.get(below) &&
					t.outputElements.get(below) != noOutputElement &&
					tableContextSet.get(t.outputElements.get(below)) {
					outputTableEntry = below
				}
			}
			if startPos < len(impliedElIndices) &&
				impliedElIndices[startPos] == selectTag &&
				container >= 0 &&
				(outputTableEntry >= 0 || !t.canHold(selectTag, top, container)) {
				if outputTableEntry < 0 {
					mayOpenAtNestingLimit = t.prepareForContentWithTableEscape(
						selectTag, false, impliedTableEscapesSyntheticSelect) && mayOpenAtNestingLimit
				} else if outputTableEntry < container ||
					tableContextSet.get(t.openElements.get(outputTableEntry)) {
					t.pushOutTable(outputTableEntry)
				} else {
					t.closeStackFrom(container, t.openElements.get(container))
				}
				container = t.containerIndex()
				if container < foreignRootBoundary {
					top = bodyTag
				} else {
					top = t.effectiveContainer(elIndex, container)
				}
				impliedElIndices = balancerMetadata.impliedElements(top, elIndex)
				startPos = startAfter(impliedElIndices, top)
			}

			attrs := make([]string, 0, 2)

			for i := startPos; i < len(impliedElIndices); i++ {
				impliedElIndex := impliedElIndices[i]
				// The containment metadata answers most children of a select with
				// a list item, so that they nest inside the select the way a
				// browser nests their text instead of closing it.  No browser
				// creates that element.  Below a policy it stays on this stack as
				// the container but is never sent, so it needs no room in the
				// output: a policy that allowed li emitted
				// <select><li>x</li></select>, the next pass wrapped that li in a
				// ul and the ul in a li without bound, and the emitted li bounded
				// the select end tag's scope search, so text after </select>
				// landed inside the select (#492).  A receiver with no policy to
				// drop it would serialize it, so it is skipped there.  So is the
				// item for an element beside a pushed-out table: retaining it on
				// the logical stack can hide the select from its explicit end tag
				// on a second sanitization.  Likewise, an item implied under an
				// outputless list while an output select is open is ignored by the
				// browser, so it remains logical-only instead of serializing an
				// element that a second pass would put outside the select (#494).
				syntheticSelectListItem := top == selectTag && impliedElIndex == liTag
				keepsSyntheticSelectListItem := syntheticSelectListItem &&
					t.pushedOutTablePolicy() != nil &&
					(elIndex == TextNode || !t.pushedTableRequiresSelectEscape())
				ignoredImpliedListItemInOutputSelect := !syntheticSelectListItem &&
					impliedElIndex == liTag &&
					t.outputlessListIsCurrentContainer() &&
					t.hasOpenHtmlOutputSelect()
				keepsLogicalOnlyListItem := keepsSyntheticSelectListItem ||
					ignoredImpliedListItemInOutputSelect
				physicalListItemFits := impliedElIndex == liTag &&
					!t.pushedOut.isEmpty() &&
					t.isInsideItemOpenedAfterListItemStart() &&
					t.outputNestingDepth() < t.nestingLimit
				if !keepsLogicalOnlyListItem && !physicalListItemFits &&
					t.effectiveNestingDepth() >= t.nestingLimit {
					mayOpenAtNestingLimit = false
					break
				}
				if syntheticSelectListItem && !keepsSyntheticSelectListItem {
					continue
				}
				attrs = attrs[:0]
				suppressMappedImpliedTemplate := false
				if impliedElIndex == tableTag {
					outputTableContext := t.outputTableContextForStart()
					if outputTableContext >= 0 &&
						t.hasOutputlessTemplateAbove(outputTableContext) {
						t.preparePolicyStartInOutputTable("table", attrs)
					} else if !t.preparingPreparedPolicyStart &&
						(t.hasOpenHtmlOutputTemplate() ||
							impliedTableEscapesSyntheticSelect) {
						if _, ok := t.underlying.(formPointerPolicy); ok &&
							t.pushedOutTablePolicy() != nil {
							preparedOutputName, _ := t.underlying.(formPointerPolicy).prepareForStartTag("table", attrs)
							suppressMappedImpliedTemplate = preparedOutputName != "" &&
								canonicalElementName(preparedOutputName) == "template"
						}
					}
					if t.outputContainerIsParagraph() {
						if p, ok := t.underlying.(formPointerPolicy); ok {
							p.prepareOutputForHtmlStart("table", attrs)
						}
					}
				}
				suppressedImpliedTable := impliedElIndex == tableTag &&
					t.shouldSuppressTablePartIncludingTable(impliedElIndex, true)
				if (impliedElIndex == ulTag || impliedElIndex == olTag) &&
					t.outputContainerIsParagraph() {
					if p, ok := t.underlying.(formPointerPolicy); ok {
						p.prepareOutputForHtmlStart(
							balancerMetadata.canonNameForIndex(impliedElIndex), attrs)
					}
				}
				outputlessImpliedSelect := impliedElIndex == selectTag &&
					t.pushedOutTablePolicy() != nil &&
					t.hasOpenHtmlOutputSelect()
				var outputElementIndex int
				if syntheticSelectListItem || ignoredImpliedListItemInOutputSelect {
					outputElementIndex = noOutputElement
				} else if outputlessImpliedSelect {
					t.pushedOutTablePolicy().openTagWithoutOutputWithInheritedTextGate("select", attrs)
					outputElementIndex = noOutputElement
				} else if suppressMappedImpliedTemplate {
					if impliedTableEscapesSyntheticSelect {
						t.pushedOutTablePolicy().openTagWithoutOutputOrContent("table", attrs)
					} else {
						t.pushedOutTablePolicy().openTagWithoutOutput("table", attrs)
					}
					outputElementIndex = noOutputElement
				} else {
					outputElementIndex = t.openElementImplied(impliedElIndex, attrs, true)
				}
				outputElementIsForeign := t.lastOutputElementUsedForeignContentRules()
				stackIndex := t.openElements.size()
				t.openElements.add(impliedElIndex)
				t.inputElementSerials.add(0)
				t.outputElements.add(outputElementIndex)
				t.resumedFormattingFromListItemStart.clear(stackIndex)
				t.outputlessTablesWithEmittedParts.clear(stackIndex)
				t.pushedMappedTemplateOutputOpen.clear(stackIndex)
				t.suppressedMappedForeignSubtrees.clear(stackIndex)
				t.sentToUnderlying.setBit(
					stackIndex, !syntheticSelectListItem && !ignoredImpliedListItemInOutputSelect)
				t.inputElementsInForeignContent.clear(stackIndex)
				t.outputElementsInForeignContent.setBit(stackIndex, outputElementIsForeign)
				t.outputElementsStartForeignContent.setBit(
					stackIndex, outputElementIndex != noOutputElement &&
						t.lastOutputElementStartsForeignContent(
							balancerMetadata.canonNameForIndex(impliedElIndex)))
				t.formPointerTargets.clear(stackIndex)
				t.clearedFormPointerTargets.clear(stackIndex)
				t.staleOutputFormPointerTargets.clear(stackIndex)
				t.impliedInputTables.setBit(stackIndex, impliedElIndex == tableTag)
				t.outputlessImpliedSelects.setBit(stackIndex, outputlessImpliedSelect)
				if impliedElIndex == tableTag &&
					(suppressedImpliedTable ||
						(outputElementIndex != noOutputElement &&
							outputElementIndex != tableTag &&
							outputElementIndex != templateTag)) {
					t.outputTableUnavailable.set(stackIndex)
				}
				t.recordEmittedPartForOutputlessTable(
					stackIndex+1, outputElementIndex, outputElementIsForeign)
			}
		}
	}
	// Close all the elements that cannot contain the content to open.
	closedPreexistingContainer := false
	for {
		container := t.containerIndex()
		if container < 0 || container < foreignRootBoundary {
			break
		}
		top := t.openElements.get(container)
		// A link ends the link open before it, wherever that is: nested links
		// do not survive a browser's parse, so a table between them cannot
		// stay open either.
		endsLink := t.endsAnOpenLink(elIndex, foreignRootBoundary)
		if !endsLink && t.canContain(elIndex, top, container) {
			break
		}
		if !endsLink && tableContextSet.get(top) && isFosterParented(elIndex) {
			// As above, for a table uncovered by closing what held it.
			t.pushOutTable(container)
			continue
		}
		// Close the container, and with it anything put in front of a table
		// it holds, from the top down.
		closedPreexistingContainer = closedPreexistingContainer ||
			container < stackDepthBeforeImpliedElements
		t.forgetListOutputContextsFrom(container)
		for i := t.openElements.size() - 1; i >= container; i-- {
			unclosed := t.openElements.get(i)
			resumedFromListItemStart := t.resumedFormattingFromListItemStart.get(i)
			t.closePassthroughsInside(i, true)
			if t.shouldSendClose(i) {
				t.underlying.closeTag(balancerMetadata.canonNameForIndex(unclosed))
			}
			t.detachOutputlessTableWithEmittedParts(i)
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
			if balancerMetadata.resumable(unclosed) && unclosed != elIndex {
				t.queueForResumptionFromListItemStart(unclosed, resumedFromListItemStart)
			}
		}
	}

	// Closing a container can uncover a context that needs a different
	// implied path.  For example, after a thead closes for a col, the table
	// below it needs to imply a colgroup.  Re-run preparation from that new
	// top before resuming formatting elements.
	if closedPreexistingContainer {
		mayOpenAtNestingLimit = t.prepareForContentWithBoundary(
			elIndex, false, impliedTableEscapesSyntheticSelect,
			foreignRootBoundary, false) && mayOpenAtNestingLimit
	}

	if retiredFormattingForImplicitOutputTable {
		resumeFormatting = false
	}
	formattingWaitsUntilAfterRawText := !t.toResumeInReverse.isEmpty() &&
		t.resumeOnlyOutsideRawText.getLast() != 0
	if formattingWaitsUntilAfterRawText &&
		elIndex != TextNode &&
		elIndex != unrecognizedTag &&
		writtenAsRawTextElement(elIndex) {
		// A browser does not reconstruct formatting for an element whose
		// content it reads as text: the element is inserted beside the
		// formatting, which is reconstructed again for the text after it.
		resumeFormatting = false
	}
	resumed := false
	// Formatting is not reconstructed inside an element whose content a
	// browser reads as text, such as textarea or style: a tag written
	// inside it would come out as that element's text (#492).  Asked once:
	// nothing the loop opens is such an element.
	intoRawTextElement := resumeFormatting &&
		!t.toResumeInReverse.isEmpty() &&
		formattingWaitsUntilAfterRawText &&
		t.contentGoesIntoRawTextElement()
	for resumeFormatting &&
		!t.insertionPointIsInForeignContent &&
		!intoRawTextElement &&
		!t.toResumeInReverse.isEmpty() {
		toResume := t.toResumeInReverse.getLast()
		nOpen := t.openElements.size()
		// If toResume can contain elInfo AND the top of the stack can contain
		// toResume, then we push toResume.  A link is not resumed around
		// another link, or where one is open: a browser ends a link when the
		// next begins, and nested links do not survive a browser's parse, so
		// the output would not read back as written.
		// The resumed element has to hold the content directly.  One that
		// would need a wrapper implied inside it, such as the list around a
		// list item, stays queued for the content inside the tag, where a
		// browser reconstructs it.  Resuming it here put it inside the wrapper
		// already implied for the tag and then implied that wrapper again.
		if (nOpen == 0 ||
			(t.canContain(toResume, t.openElements.get(nOpen-1), nOpen) &&
				(t.effectiveNestingDepth() >= t.nestingLimit ||
					len(balancerMetadata.impliedElements(t.openElements.get(nOpen-1), toResume)) == 0))) &&
			t.canContain(elIndex, toResume, nOpen) &&
			t.canHold(elIndex, toResume, nOpen) &&
			!(toResume == aTag &&
				(elIndex == aTag || t.hasOpenLinkInFormattingScope(foreignRootBoundary))) {
			resumesFromListItemStart := t.resumeOnlyOutsideRawText.getLast() != 0
			t.toResumeInReverse.removeLast()
			t.resumeOnlyOutsideRawText.removeLast()
			outputElementIndex := noOutputElement
			sent := t.effectiveNestingDepth() < t.nestingLimit
			if sent {
				attrs := make([]string, 0, 2)
				inputName := balancerMetadata.canonNameForIndex(toResume)
				keep, preparedAttrs := t.preparePolicyStartInOutputTable(inputName, attrs)
				if keep {
					t.pushedOutTablePolicy().openTagWithoutOutput(inputName, preparedAttrs)
				} else {
					outputElementIndex = t.openElement(toResume, preparedAttrs)
				}
			}
			outputElementIsForeign := sent && t.lastOutputElementUsedForeignContentRules()
			stackIndex := t.openElements.size()
			t.openElements.add(toResume)
			t.inputElementSerials.add(0)
			t.outputElements.add(outputElementIndex)
			t.resumedFormattingFromListItemStart.setBit(stackIndex, resumesFromListItemStart)
			t.outputlessTablesWithEmittedParts.clear(stackIndex)
			t.outputlessImpliedSelects.clear(stackIndex)
			t.pushedMappedTemplateOutputOpen.clear(stackIndex)
			t.suppressedMappedForeignSubtrees.clear(stackIndex)
			t.sentToUnderlying.setBit(stackIndex, sent)
			t.inputElementsInForeignContent.clear(stackIndex)
			t.outputElementsInForeignContent.setBit(stackIndex, outputElementIsForeign)
			t.outputElementsStartForeignContent.setBit(
				stackIndex, sent && outputElementIndex != noOutputElement &&
					t.lastOutputElementStartsForeignContent(
						balancerMetadata.canonNameForIndex(toResume)))
			t.formPointerTargets.clear(stackIndex)
			t.clearedFormPointerTargets.clear(stackIndex)
			t.staleOutputFormPointerTargets.clear(stackIndex)
			t.impliedInputTables.clear(stackIndex)
			t.outputlessImpliedSelects.clear(stackIndex)
			resumed = true
		} else {
			break
		}
	}
	if resumed {
		mayOpenAtNestingLimit = t.prepareForContentWithBoundary(
			elIndex, false, impliedTableEscapesSyntheticSelect,
			foreignRootBoundary, false) && mayOpenAtNestingLimit
	}
	return mayOpenAtNestingLimit
}

// queueForResumption queues a formatting element to reconstruct later, keeping
// at most three of a name as a browser's list of active formatting elements
// does: its Noah's Ark clause drops the earliest of four alike.
func (t *tagBalancingHtmlStreamEventReceiver) queueForResumption(elIndex int) {
	t.queueForResumptionFromListItemStart(elIndex, false)
}

// queueForResumptionFromListItemStart queues formatting and retains whether
// raw-text starts must precede it.
func (t *tagBalancingHtmlStreamEventReceiver) queueForResumptionFromListItemStart(
	elIndex int, resumedFromListItemStart bool) {
	alike := 0
	earliest := -1
	for i := t.toResumeInReverse.size() - 1; i >= 0; i-- {
		if t.toResumeInReverse.get(i) == elIndex {
			alike++
			if earliest < 0 {
				earliest = i
			}
		}
	}
	if alike >= 3 {
		t.toResumeInReverse.remove(earliest)
		t.resumeOnlyOutsideRawText.remove(earliest)
	}
	t.toResumeInReverse.add(elIndex)
	if t.closingListItemForStart || resumedFromListItemStart {
		t.resumeOnlyOutsideRawText.add(1)
	} else {
		t.resumeOnlyOutsideRawText.add(0)
	}
}

// forgetQueuedFormatting drops the innermost queued formatting element with
// this index, if any.
func (t *tagBalancingHtmlStreamEventReceiver) forgetQueuedFormatting(elIndex int) {
	for i := t.toResumeInReverse.size() - 1; i >= 0; i-- {
		if t.toResumeInReverse.get(i) == elIndex {
			t.toResumeInReverse.remove(i)
			t.resumeOnlyOutsideRawText.remove(i)
			return
		}
	}
}

// retireContainerForUnemittedListChild closes an output wrapper whose required
// child did not fit the limit.
func (t *tagBalancingHtmlStreamEventReceiver) retireContainerForUnemittedListChild(child int) {
	if child != liTag && child != optionTag {
		return
	}
	container := t.containerIndex()
	if container < 0 {
		return
	}
	element := t.openElements.get(container)
	if (child == optionTag && element == selectTag) ||
		(child == liTag && (element == ulTag || element == olTag)) {
		t.closeStackFrom(container, element)
	}
}

// hasDroppedTableInSyntheticSelectListItemContext reports whether an
// outputless table is nested under the select's synthetic li.
func (t *tagBalancingHtmlStreamEventReceiver) hasDroppedTableInSyntheticSelectListItemContext() bool {
	n := t.openElements.size()
	return n >= 3 &&
		t.openElements.get(n-1) == tableTag &&
		t.outputElements.get(n-1) == noOutputElement &&
		t.openElements.get(n-2) == liTag &&
		t.outputElements.get(n-2) == noOutputElement &&
		t.openElements.get(n-3) == selectTag &&
		t.outputElements.get(n-3) == selectTag &&
		t.sentToUnderlying.get(n-3) &&
		!t.pushedOut.get(n-3)
}

// isInSyntheticSelectListItemContext reports whether the canned implied list
// item is still below an HTML select.
func (t *tagBalancingHtmlStreamEventReceiver) isInSyntheticSelectListItemContext() bool {
	for i := t.openElements.size() - 1; i > 0; i-- {
		element := t.openElements.get(i)
		if element == tableTag || element == templateTag ||
			element == tdTag || element == thTag {
			return false
		}
		if element == liTag &&
			t.outputElements.get(i) == noOutputElement &&
			t.openElements.get(i-1) == selectTag &&
			t.outputElements.get(i-1) == selectTag &&
			t.sentToUnderlying.get(i-1) &&
			!t.pushedOut.get(i-1) {
			return true
		}
	}
	return false
}

// hasOpenHtmlOutputTable reports whether the serialized output still has an
// HTML table open.
func (t *tagBalancingHtmlStreamEventReceiver) hasOpenHtmlOutputTable() bool {
	if t.policyOnlyFormTableContext() != -1 {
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

// outputlessListIsCurrentContainer reports whether the current logical
// container is a list absent from output.
func (t *tagBalancingHtmlStreamEventReceiver) outputlessListIsCurrentContainer() bool {
	container := t.containerIndex()
	if container < 0 || !t.sentToUnderlying.get(container) ||
		t.pushedOut.get(container) ||
		t.outputElements.get(container) != noOutputElement {
		return false
	}
	element := t.openElements.get(container)
	return element == ulTag || element == olTag
}

// hasOpenHtmlOutputSelect reports whether the current serialized-output scope
// has an HTML select open.
func (t *tagBalancingHtmlStreamEventReceiver) hasOpenHtmlOutputSelect() bool {
	if p, ok := t.underlying.(openTagOutputPolicy); ok {
		return p.hasOpenHtmlOutputSelect()
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if !t.sentToUnderlying.get(i) ||
			t.pushedOut.get(i) ||
			t.outputElementsInForeignContent.get(i) {
			continue
		}
		outputElement := t.outputElements.get(i)
		if outputElement == templateTag {
			return false
		}
		if outputElement == selectTag {
			return true
		}
	}
	return false
}

// hasOpenHtmlInputSelect reports whether a real input select makes a form
// start browser-ignored.
func (t *tagBalancingHtmlStreamEventReceiver) hasOpenHtmlInputSelect() bool {
	return t.htmlInputSelectIsOpen
}

// syncOutputSelectState records output-select closure that happened in the
// preceding event.
func (t *tagBalancingHtmlStreamEventReceiver) syncOutputSelectState() {
	outputSelectIsOpen := t.hasOpenHtmlOutputSelect()
	if t.outputSelectWasOpen && !outputSelectIsOpen {
		freeItem := t.freeOutputListItemBelow(t.openElements.size())
		if freeItem >= 0 {
			t.outputListItemAfterClosedSelect = freeItem
		}
	}
	t.outputSelectWasOpen = outputSelectIsOpen
	if t.outputSelectHasText && !outputSelectIsOpen {
		t.outputSelectHasText = false
	}
}

// closeOpenHtmlOptionForStart closes an output option that the next option
// start makes its sibling.
func (t *tagBalancingHtmlStreamEventReceiver) closeOpenHtmlOptionForStart(elIndex int) {
	if elIndex != optionTag {
		return
	}
	if t.closeHtmlOutputContainer(optionTag) {
		return
	}
	if !t.hasOpenHtmlOutputSelect() {
		return
	}
	option := -1
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) {
			continue
		}
		if t.outputElementsInForeignContent.get(i) {
			return
		}
		outputElement := t.outputElements.get(i)
		if outputElement == templateTag {
			return
		}
		if outputElement == optionTag && option < 0 {
			option = i
		} else if outputElement == selectTag {
			closeFrom := -1
			if option >= 0 && option+1 < t.openElements.size() {
				onlyTableContextAbove := true
				for j := option + 1; j < t.openElements.size(); j++ {
					stackedOutputElement := t.outputElements.get(j)
					if !t.sentToUnderlying.get(j) ||
						t.pushedOut.get(j) ||
						stackedOutputElement == noOutputElement ||
						t.outputElementsInForeignContent.get(j) ||
						!tableContextSet.get(stackedOutputElement) {
						onlyTableContextAbove = false
						break
					}
				}
				if onlyTableContextAbove {
					closeFrom = option
				}
			}
			if closeFrom >= 0 {
				t.closeStackFrom(closeFrom, t.openElements.get(closeFrom))
			}
			return
		}
	}
}

// closeHtmlOutputContainer closes the stacked entry for the current HTML
// output container.
func (t *tagBalancingHtmlStreamEventReceiver) closeHtmlOutputContainer(element int) bool {
	p, ok := t.underlying.(openTagOutputPolicy)
	if !ok || balancerMetadata.canonNameForIndex(element) != p.outputContainerElementName() {
		return false
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) {
			continue
		}
		if t.outputElementsInForeignContent.get(i) {
			return false
		}
		outputElement := t.outputElements.get(i)
		if outputElement == templateTag {
			return false
		}
		if outputElement == element {
			t.closeStackFrom(i, t.openElements.get(i))
			return true
		}
	}
	return false
}

// markOutputSelectRetired mirrors an HTML select suffix the policy closed but
// kept logically.
func (t *tagBalancingHtmlStreamEventReceiver) markOutputSelectRetired() {
	t.outputSelectHasText = false
	selectIndex := -1
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.sentToUnderlying.get(i) &&
			!t.pushedOut.get(i) &&
			t.outputElements.get(i) == selectTag &&
			!t.outputElementsInForeignContent.get(i) {
			selectIndex = i
			break
		}
	}
	if selectIndex < 0 {
		return
	}
	freeItem := t.freeOutputListItemBelow(selectIndex)
	if freeItem >= 0 {
		t.outputListItemAfterClosedSelect = freeItem
	}
	if p, ok := t.underlying.(openTagOutputPolicy); ok &&
		p.inputSelectRetiredForLastOpenTag() {
		t.discardRetiredInputSelectKeepingPushedTables(selectIndex)
		return
	}
	// The policy already closed every forwarded output element inside the
	// policy-mapped select.  Keep the differently named input elements, but
	// forget them from this output mirror.
	t.closePassthroughsInside(selectIndex, false)
	for i := selectIndex; i < t.openElements.size(); i++ {
		// Table context temporarily pushed out of the output was not in the
		// suffix the policy closed.  Preserve it so a later table part can
		// reopen it in front of the now-retired select.
		if t.pushedOut.get(i) && !t.pushedMappedTemplateOutputOpen.get(i) {
			continue
		}
		t.outputElements.set(i, noOutputElement)
		t.outputElementsInForeignContent.clear(i)
		t.outputElementsStartForeignContent.clear(i)
		t.clearedFormPointerTargets.clear(i)
		t.staleOutputFormPointerTargets.clear(i)
		t.pushedMappedTemplateOutputOpen.clear(i)
	}
}

// freeOutputListItemBelow finds a kept item whose inferred or explicit list
// produced no output.
func (t *tagBalancingHtmlStreamEventReceiver) freeOutputListItemBelow(stackIndex int) int {
	for i := stackIndex - 1; i >= 0; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) {
			continue
		}
		if t.outputElementsInForeignContent.get(i) {
			return -1
		}
		outputElement := t.outputElements.get(i)
		if outputElement == noOutputElement {
			continue
		}
		if outputElement != liTag || i == 0 {
			return -1
		}
		parent := i - 1
		parentElement := t.openElements.get(parent)
		if (parentElement == ulTag || parentElement == olTag) &&
			t.sentToUnderlying.get(parent) && !t.pushedOut.get(parent) &&
			t.outputElements.get(parent) == noOutputElement {
			return i
		}
		return -1
	}
	return -1
}

// discardRetiredInputSelectKeepingPushedTables drops a popped input select but
// retains table context already pushed out.
func (t *tagBalancingHtmlStreamEventReceiver) discardRetiredInputSelectKeepingPushedTables(selectIndex int) {
	t.closePassthroughsInside(selectIndex, false)
	t.forgetListOutputContextsFrom(selectIndex)
	oldSize := t.openElements.size()
	destination := selectIndex
	for source := selectIndex + 1; source < oldSize; source++ {
		if !t.pushedOut.get(source) || t.pushedMappedTemplateOutputOpen.get(source) {
			continue
		}
		t.openElements.set(destination, t.openElements.get(source))
		t.inputElementSerials.set(destination, t.inputElementSerials.get(source))
		t.outputElements.set(destination, t.outputElements.get(source))
		t.resumedFormattingFromListItemStart.setBit(
			destination, t.resumedFormattingFromListItemStart.get(source))
		t.sentToUnderlying.setBit(destination, t.sentToUnderlying.get(source))
		t.inputElementsInForeignContent.setBit(
			destination, t.inputElementsInForeignContent.get(source))
		t.outputElementsInForeignContent.setBit(
			destination, t.outputElementsInForeignContent.get(source))
		t.outputElementsStartForeignContent.setBit(
			destination, t.outputElementsStartForeignContent.get(source))
		t.formPointerTargets.setBit(destination, t.formPointerTargets.get(source))
		t.clearedFormPointerTargets.setBit(
			destination, t.clearedFormPointerTargets.get(source))
		t.staleOutputFormPointerTargets.setBit(
			destination, t.staleOutputFormPointerTargets.get(source))
		t.pushedOut.set(destination)
		t.impliedInputTables.setBit(destination, t.impliedInputTables.get(source))
		t.outputlessImpliedSelects.setBit(
			destination, t.outputlessImpliedSelects.get(source))
		t.outputTableUnavailable.setBit(
			destination, t.outputTableUnavailable.get(source))
		t.outputlessTablesWithEmittedParts.setBit(
			destination, t.outputlessTablesWithEmittedParts.get(source))
		t.pushedMappedTemplateOutputOpen.clear(destination)
		t.suppressedMappedForeignSubtrees.setBit(
			destination, t.suppressedMappedForeignSubtrees.get(source))
		destination++
	}
	for t.openElements.size() > destination {
		t.resumedFormattingFromListItemStart.clear(t.openElements.size() - 1)
		t.openElements.removeLast()
		t.inputElementSerials.removeLast()
		t.outputElements.removeLast()
	}
	t.sentToUnderlying.clearRange(destination, oldSize)
	t.inputElementsInForeignContent.clearRange(destination, oldSize)
	t.outputElementsInForeignContent.clearRange(destination, oldSize)
	t.outputElementsStartForeignContent.clearRange(destination, oldSize)
	t.formPointerTargets.clearRange(destination, oldSize)
	t.clearedFormPointerTargets.clearRange(destination, oldSize)
	t.staleOutputFormPointerTargets.clearRange(destination, oldSize)
	t.pushedOut.clearRange(destination, oldSize)
	t.impliedInputTables.clearRange(destination, oldSize)
	t.outputlessImpliedSelects.clearRange(destination, oldSize)
	t.outputTableUnavailable.clearRange(destination, oldSize)
	t.outputlessTablesWithEmittedParts.clearRange(destination, oldSize)
	t.pushedMappedTemplateOutputOpen.clearRange(destination, oldSize)
	t.suppressedMappedForeignSubtrees.clearRange(destination, oldSize)
	t.resumedFormattingFromListItemStart.clearRange(destination, oldSize)
}

// retireMappedOutputContainer closes a mapped HTML output container and its
// logical descendants.
func (t *tagBalancingHtmlStreamEventReceiver) retireMappedOutputContainer(outputElement int) bool {
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if !t.sentToUnderlying.get(i) ||
			t.pushedOut.get(i) ||
			t.outputElements.get(i) == noOutputElement {
			continue
		}
		if t.outputElementsInForeignContent.get(i) ||
			t.outputElements.get(i) != outputElement ||
			t.openElements.get(i) == outputElement {
			return false
		}
		t.closeStackFrom(i, t.openElements.get(i))
		return true
	}
	return false
}

// hasOpenLiteralOutputFromImpliedTable reports whether an implied logical table
// owns the kept literal output.
func (t *tagBalancingHtmlStreamEventReceiver) hasOpenLiteralOutputFromImpliedTable() bool {
	for i := t.openElements.size() - 1; i >= 0; i-- {
		outputElement := t.outputElements.get(i)
		if t.impliedInputTables.get(i) &&
			t.sentToUnderlying.get(i) &&
			!t.pushedOut.get(i) &&
			outputElement != noOutputElement &&
			!t.outputElementsInForeignContent.get(i) &&
			hasSpecialTextModeForIndex(outputElement) {
			return true
		}
	}
	return false
}

// hasUnavailableInputTableInScope reports whether the nearest input table in
// scope has no usable output table.
func (t *tagBalancingHtmlStreamEventReceiver) hasUnavailableInputTableInScope() bool {
	tableScope := scopeForEndTag[tableTag]
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tableTag {
			return t.outputTableUnavailable.get(i) ||
				t.outputElements.get(i) != tableTag
		}
		if scopesByElement[openElement]&tableScope != 0 {
			return false
		}
	}
	return false
}

// markNearestInputTableUnavailable prevents later parts of the nearest missing
// input table from emitting.
func (t *tagBalancingHtmlStreamEventReceiver) markNearestInputTableUnavailable() {
	tableScope := scopeForEndTag[tableTag]
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tableTag {
			t.outputTableUnavailable.set(i)
			return
		}
		if scopesByElement[openElement]&tableScope != 0 {
			return
		}
	}
}

// hasInputTableMappedToForeignSelectInScope reports whether the nearest input
// table became a foreign select.
func (t *tagBalancingHtmlStreamEventReceiver) hasInputTableMappedToForeignSelectInScope() bool {
	tableScope := scopeForEndTag[tableTag]
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tableTag {
			return t.sentToUnderlying.get(i) &&
				!t.pushedOut.get(i) &&
				t.outputElements.get(i) == selectTag &&
				t.outputElementsInForeignContent.get(i)
		}
		if scopesByElement[openElement]&tableScope != 0 {
			return false
		}
	}
	return false
}

// topIsOutputlessInputTable reports whether the logical top is a table the
// policy did not emit.
func (t *tagBalancingHtmlStreamEventReceiver) topIsOutputlessInputTable() bool {
	top := t.openElements.size() - 1
	return top >= 0 &&
		!t.pushedOut.get(top) &&
		t.openElements.get(top) == tableTag &&
		t.outputElements.get(top) == noOutputElement
}

// hasOutputTemplateAboveOutputlessTable reports whether an output template
// exposes a missing table below it.
func (t *tagBalancingHtmlStreamEventReceiver) hasOutputTemplateAboveOutputlessTable() bool {
	sawOutputTemplate := false
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) == templateTag &&
			t.sentToUnderlying.get(i) &&
			!t.pushedOut.get(i) &&
			t.outputElements.get(i) == templateTag &&
			!t.outputElementsInForeignContent.get(i) {
			sawOutputTemplate = true
		}
		if t.openElements.get(i) == tableTag {
			return sawOutputTemplate && t.outputElements.get(i) != tableTag
		}
	}
	return false
}

// recordEmittedPartForOutputlessTable records a part emitted into an
// outputless logical table in scope.
func (t *tagBalancingHtmlStreamEventReceiver) recordEmittedPartForOutputlessTable(
	stackIndex int, outputElementIndex int, outputIsForeign bool) {
	if outputElementIndex == noOutputElement ||
		outputIsForeign || !tablePartsSet.get(outputElementIndex) {
		return
	}
	tableScope := scopeForEndTag[tableTag]
	for i := stackIndex - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tableTag {
			if t.outputElements.get(i) != tableTag ||
				t.outputTableUnavailable.get(i) {
				t.outputlessTablesWithEmittedParts.set(i)
			}
			return
		}
		if scopesByElement[openElement]&tableScope != 0 {
			return
		}
	}
}

// hasNestedOutputlessTableInCaptionWithEmittedParts reports whether a nested
// outputless implied table inside a caption emitted parts.
func (t *tagBalancingHtmlStreamEventReceiver) hasNestedOutputlessTableInCaptionWithEmittedParts() bool {
	if t.outputlessTablesWithEmittedParts.isEmpty() {
		return false
	}
	innerTable := -1
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tableTag {
			if !t.outputlessTablesWithEmittedParts.get(i) {
				return false
			}
			innerTable = i
			break
		}
		if openElement == templateTag ||
			openElement == tdTag || openElement == thTag {
			return false
		}
	}
	if innerTable < 0 {
		return false
	}
	sawOutputCaption := false
	for i := innerTable - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == captionTag &&
			t.sentToUnderlying.get(i) &&
			!t.pushedOut.get(i) &&
			t.outputElements.get(i) == captionTag &&
			!t.outputElementsInForeignContent.get(i) {
			sawOutputCaption = true
		}
		if openElement == tableTag {
			return sawOutputCaption && t.outputlessTablesWithEmittedParts.get(i)
		}
		if openElement == templateTag {
			return false
		}
	}
	return false
}

// hasPushedOutputlessTableWithEmittedParts reports whether a marked outputless
// table is pushed out in table scope.
func (t *tagBalancingHtmlStreamEventReceiver) hasPushedOutputlessTableWithEmittedParts() bool {
	if t.outputlessTablesWithEmittedParts.isEmpty() {
		return false
	}
	tableScope := scopeForEndTag[tableTag]
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tableTag {
			return t.pushedOut.get(i) && t.outputlessTablesWithEmittedParts.get(i)
		}
		if scopesByElement[openElement]&tableScope != 0 {
			return false
		}
	}
	return false
}

// hasOutputlessTableWithEmittedPartsInScope reports whether the nearest logical
// table emitted parts but no table element.
func (t *tagBalancingHtmlStreamEventReceiver) hasOutputlessTableWithEmittedPartsInScope() bool {
	if t.outputlessTablesWithEmittedParts.isEmpty() {
		return false
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tableTag {
			return t.outputElements.get(i) != tableTag &&
				t.outputlessTablesWithEmittedParts.get(i)
		}
		if openElement == templateTag {
			return false
		}
	}
	return false
}

// textIsInLoneHtmlForeignObjectPassthrough reports whether text is in the only
// HTML foreignObject passthrough.
func (t *tagBalancingHtmlStreamEventReceiver) textIsInLoneHtmlForeignObjectPassthrough(
	logicalContainer int) bool {
	p, ok := t.underlying.(openTagOutputPolicy)
	if !ok {
		return false
	}
	name := p.outputContainerElementName()
	return name == "foreignObject" &&
		t.outputForeignContentRootName() == "" &&
		len(t.passthroughNames) == 1 &&
		t.passthroughNames[0] == "foreignObject" &&
		t.passthroughDepths.get(0) == logicalContainer+1
}

// tableContextMaskedForText returns the output table context hidden by logical
// entries that emitted no node.
func (t *tagBalancingHtmlStreamEventReceiver) tableContextMaskedForText() int {
	p, ok := t.underlying.(openTagOutputPolicy)
	if !ok {
		return -1
	}
	name := p.outputContainerElementName()
	if name == "" {
		return -1
	}
	actualOutputContainer := balancerMetadata.index(canonicalElementName(name))
	sawOutputlessEntry := false
	for i := t.containerIndex(); i >= 0; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) {
			continue
		}
		outputElement := t.outputElements.get(i)
		if outputElement == noOutputElement {
			sawOutputlessEntry = true
			continue
		}
		if sawOutputlessEntry &&
			outputElement == actualOutputContainer &&
			tableContextSet.get(t.openElements.get(i)) &&
			tableContextSet.get(outputElement) {
			return i
		}
		return -1
	}
	return -1
}

// hasNestedUnavailableTableAboveEmittedOutputlessTable reports whether a nested
// missing table hides parts emitted for an outer one.
func (t *tagBalancingHtmlStreamEventReceiver) hasNestedUnavailableTableAboveEmittedOutputlessTable() bool {
	if t.outputlessTablesWithEmittedParts.isEmpty() {
		return false
	}
	sawUnavailableTable := false
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) != tableTag {
			continue
		}
		if sawUnavailableTable &&
			t.impliedInputTables.get(i) &&
			t.outputElements.get(i) == noOutputElement &&
			t.outputlessTablesWithEmittedParts.get(i) {
			return true
		}
		if t.outputTableUnavailable.get(i) &&
			!t.impliedInputTables.get(i) &&
			t.outputElements.get(i) == noOutputElement {
			sawUnavailableTable = true
		}
	}
	return false
}

// outputAllowsImplicitTableReturn reports whether no output scope boundary
// separates a detached implied table.
func (t *tagBalancingHtmlStreamEventReceiver) outputAllowsImplicitTableReturn() bool {
	if t.isOutputInForeignContent() {
		return false
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) {
			continue
		}
		outputElement := t.outputElements.get(i)
		if t.outputElementsInForeignContent.get(i) ||
			outputElement == templateTag ||
			(outputElement != noOutputElement &&
				(hasSpecialTextModeForIndex(outputElement) ||
					balancerMetadata.canonNameForIndex(outputElement) == "noscript")) {
			return false
		}
	}
	return true
}

// markOutputlessTablePartsMayBeOpen starts persistent state without making it
// visible recursively.
func (t *tagBalancingHtmlStreamEventReceiver) markOutputlessTablePartsMayBeOpen() {
	if !t.outputlessTablePartsMayBeOpen {
		t.outputlessTablePartsMayBeOpen = true
		t.outputlessTablePartsOpenedAtEvent = t.openTagEvent
	}
}

// detachOutputlessTableWithEmittedParts carries an unclosed browser-implied
// table beyond its logical table.
func (t *tagBalancingHtmlStreamEventReceiver) detachOutputlessTableWithEmittedParts(stackIndex int) {
	if t.openElements.get(stackIndex) == tableTag &&
		t.outputlessTablesWithEmittedParts.get(stackIndex) {
		t.markOutputlessTablePartsMayBeOpen()
	}
	t.outputlessTablesWithEmittedParts.clear(stackIndex)
}

// retireFormattingAboveImplicitOutputTable retires formatting fostered beside
// an output-only implied table.
func (t *tagBalancingHtmlStreamEventReceiver) retireFormattingAboveImplicitOutputTable() bool {
	formatting := -1
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) == tableTag {
			return false
		}
		if balancerMetadata.resumable(t.openElements.get(i)) {
			formatting = i
			break
		}
	}
	if formatting < 0 {
		return false
	}
	formattingElement := t.openElements.get(formatting)
	resumedFromListItemStart := t.resumedFormattingFromListItemStart.get(formatting)
	t.closeStackFrom(formatting, formattingElement)
	t.queueForResumptionFromListItemStart(formattingElement, resumedFromListItemStart)
	return true
}

// pushedTableRequiresSelectEscape reports whether a hidden select wrapper must
// not block return to a real table.
func (t *tagBalancingHtmlStreamEventReceiver) pushedTableRequiresSelectEscape() bool {
	for i := t.pushedOut.nextSetBit(0); i >= 0; i = t.pushedOut.nextSetBit(i + 1) {
		if t.openElements.get(i) == tableTag &&
			(!t.impliedInputTables.get(i) ||
				t.outputElements.get(i) != noOutputElement) {
			return true
		}
	}
	return false
}

// returnToTableContext returns a table part to the nearest table in table
// scope before implying wrappers.
func (t *tagBalancingHtmlStreamEventReceiver) returnToTableContext(elIndex int) bool {
	table := -1
	tableScope := scopeForEndTag[tableTag]
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElementIndex := t.openElements.get(i)
		if openElementIndex == tableTag {
			// A table that policy dropped or renamed does not establish table
			// context in the output.  Keep the older implied-table path for its
			// parts so the output does not acquire bare adjacent row groups.
			if t.outputElements.get(i) != tableTag &&
				(t.outputElements.get(i) != colTag ||
					t.outputElementsInForeignContent.get(i)) {
				return false
			}
			table = i
			break
		}
		if scopesByElement[openElementIndex]&tableScope != 0 {
			return true
		}
	}
	if table < 0 {
		return true
	}
	for i := t.openElements.size() - 1; i > table; i-- {
		if t.canHold(elIndex, t.openElements.get(i), i) {
			break
		}
		unclosed := t.openElements.get(i)
		sendClose := t.shouldSendClose(i)
		t.closePassthroughsInside(i, true)
		t.forgetListOutputContextsFrom(i)
		t.openElements.remove(i)
		t.inputElementSerials.remove(i)
		t.outputElements.remove(i)
		t.resumedFormattingFromListItemStart.clear(i)
		if sendClose {
			t.underlying.closeTag(balancerMetadata.canonNameForIndex(unclosed))
		}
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
	return true
}

// endsAnOpenLink reports whether a link is open, no further down than
// lowerBound, that a browser ends before opening this one.
func (t *tagBalancingHtmlStreamEventReceiver) endsAnOpenLink(elIndex, lowerBound int) bool {
	return elIndex == aTag && t.hasOpenLinkInFormattingScope(lowerBound)
}

// startAfter returns the position in an implied path after the container
// itself, if the path runs through it, else the start of the path.
func startAfter(implied []int, top int) int {
	for i := 0; i < len(implied); i++ {
		if implied[i] == top {
			return i + 1
		}
	}
	return 0
}

// listItemToCloseForStart returns the open list item that a browser closes for
// a list item start tag, or -1 for none.
func (t *tagBalancingHtmlStreamEventReceiver) listItemToCloseForStart(foreignRootBoundary int) int {
	floor := max(0, foreignRootBoundary)
	for i := t.openElements.size() - 1; i >= floor; i-- {
		if t.inputElementsInForeignContent.get(i) ||
			t.outputElementsInForeignContent.get(i) {
			// Neither parser is under HTML rules here.
			return -1
		}
		openElement := t.openElements.get(i)
		if openElement == liTag &&
			!t.isNeverSentImpliedListItem(i) &&
			t.shouldSendClose(i) &&
			t.outputElements.get(i) == liTag &&
			!t.outputElementsInForeignContent.get(i) {
			keep := true
			if p, ok := t.underlying.(openTagOutputPolicy); ok {
				keep = p.hasOpenHtmlOutputListItem()
			}
			if keep {
				return i
			}
		}
		// An element with no output, one the policy dropped or one this
		// receiver implied, and a table already closed in the output to put
		// content in front of it, bound nothing a browser reading that
		// output can see, so they bound nothing here: leaving them barriers
		// made a first pass keep an item that the second pass closed.
		if t.outputElements.get(i) == noOutputElement || t.pushedOut.get(i) {
			// A select that the policy drops, and the option or optgroup it
			// implies around content, still determine which list item the
			// balancer writes.  Crossing one here makes a first pass nest an
			// item and the next pass close it after the dropped wrapper is no
			// longer present (#494, #502).
			if t.outputElements.get(i) == noOutputElement &&
				(openElement == selectTag || openElement == optionTag ||
					openElement == optgroupTag) {
				return -1
			}
			continue
		}
		// The emitted element is what bounds the walk, not the name the
		// input wrote: a policy that renames a barrier to something else
		// leaves no barrier in the output to find.
		if listItemStartBarriers.get(t.outputElements.get(i)) {
			return -1
		}
	}
	return -1
}

// isInsideItemOpenedAfterListItemStart reports whether the current stack is
// inside the sibling opened by this rule.
func (t *tagBalancingHtmlStreamEventReceiver) isInsideItemOpenedAfterListItemStart() bool {
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) == liTag &&
			t.resumedFormattingFromListItemStart.get(i) {
			return true
		}
	}
	return false
}

// listItemStartPoppedForwardedForeignRoot reports whether this start just broke
// out of a forwarded output foreign root.
func (t *tagBalancingHtmlStreamEventReceiver) listItemStartPoppedForwardedForeignRoot() bool {
	for i := t.passthroughForeignRoots.size() - 1; i >= 0; i-- {
		root := t.passthroughForeignRoots.get(i)
		if t.passthroughOutputForeign.get(root) &&
			!t.foreignContent.isNodeOpen(t.passthroughSerials.get(root)) {
			return true
		}
	}
	return false
}

// needsFosterParenting reports whether a browser would foster-parent this
// token out of an open table.
func (t *tagBalancingHtmlStreamEventReceiver) needsFosterParenting(elIndex, foreignRootBoundary int) bool {
	if !isFosterParented(elIndex) || t.endsAnOpenLink(elIndex, foreignRootBoundary) {
		return false
	}
	tableIndex := t.containerIndex()
	return tableIndex >= 0 &&
		tableContextSet.get(t.openElements.get(tableIndex)) &&
		!t.canHold(elIndex, t.openElements.get(tableIndex), tableIndex)
}

// foreignRootArrivesInTableMode reports whether an SVG or MathML root arriving
// under HTML rules is in a table insertion mode.
func (t *tagBalancingHtmlStreamEventReceiver) foreignRootArrivesInTableMode() bool {
	container := t.containerIndex()
	if container < 0 {
		return false
	}
	top := t.openElements.get(container)
	return tableContextSet.get(top) || top == colgroupTag
}

// isFosterParented reports whether a browser puts content of this kind that
// arrives inside a table, outside a cell or caption, in front of the table
// rather than in it.
func isFosterParented(elIndex int) bool {
	return elIndex == TextNode || !tablePartsSet.get(elIndex)
}

// containerHasSpecialTextMode reports whether the entry content goes into is
// read as raw text by the lexer.
func (t *tagBalancingHtmlStreamEventReceiver) containerHasSpecialTextMode() bool {
	container := t.containerIndex()
	return container >= 0 && hasSpecialTextModeForIndex(t.openElements.get(container))
}

// contentGoesIntoRawTextElement reports whether content arriving now goes into
// an element whose content this lexer reads as raw text.
func (t *tagBalancingHtmlStreamEventReceiver) contentGoesIntoRawTextElement() bool {
	// Every forwarded element still open contains what arrives now, so one
	// anywhere above it decides, not only the innermost.  Keep a count as
	// starts and ends arrive: scanning here makes a long run of forwarded
	// elements followed by list items quadratic.
	return t.passthroughSpecialTextModeDepth != 0 || t.containerHasSpecialTextMode()
}

// containerIndex returns the stack index of the element that content arriving
// now goes into.
func (t *tagBalancingHtmlStreamEventReceiver) containerIndex() int {
	i := t.openElements.size()
	retiredOutputlessSuffix := t.hasRetiredOutputlessTableSuffix()
	for i--; i >= 0 &&
		(t.pushedOut.get(i) ||
			(retiredOutputlessSuffix && t.outputElements.get(i) == noOutputElement)); i-- {
		// Skip a table closed in the output but still open here, and logical
		// descendants whose output was retired with such a table.
	}
	return i
}

// hasRetiredOutputlessTableSuffix reports whether the top suffix exists only
// logically above a retired table.
func (t *tagBalancingHtmlStreamEventReceiver) hasRetiredOutputlessTableSuffix() bool {
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) == tableTag &&
			t.pushedOut.get(i) &&
			t.outputTableUnavailable.get(i) {
			return true
		}
		if t.pushedOut.get(i) {
			continue
		}
		if t.outputElements.get(i) != noOutputElement {
			return false
		}
	}
	return false
}

// canHold reports whether container can hold elIndex, with elements implied
// between them where it needs them.
func (t *tagBalancingHtmlStreamEventReceiver) canHold(elIndex, container, containerIndexOnStack int) bool {
	if containerIndexOnStack >= 0 && containerIndexOnStack < t.openElements.size() {
		container = t.effectiveContainer(elIndex, containerIndexOnStack)
	}
	// A col goes directly in a table's implicit colgroup.  The canned implied
	// path omits the table itself, unlike the other paths handled below.
	if container == tableTag && elIndex == colTag {
		return true
	}
	implied := balancerMetadata.impliedElements(container, elIndex)
	for i := 0; i < len(implied); i++ {
		if implied[i] == container {
			if i+1 < len(implied) {
				return true
			}
			return t.canContain(elIndex, container, containerIndexOnStack)
		}
	}
	return len(implied) == 0 && t.canContain(elIndex, container, containerIndexOnStack)
}

// effectiveContainer uses a physically open mapped table for its input
// table-part tokens.
func (t *tagBalancingHtmlStreamEventReceiver) effectiveContainer(child, containerIndexOnStack int) int {
	p, hasPolicy := t.underlying.(openTagOutputPolicy)
	inRange := containerIndexOnStack >= 0 && containerIndexOnStack < t.openElements.size()
	if child >= 0 &&
		tablePartsSet.get(child) &&
		inRange &&
		t.suppressedMappedForeignSubtrees.get(containerIndexOnStack) {
		if !(t.policyOnlyTableMayBeOpen &&
			hasPolicy &&
			t.policyOnlyFormTableContext() == policyOnlyTableContext &&
			p.outputContainerElementName() == "table") {
			return bodyTag
		}
	}
	if child == optionTag && hasPolicy &&
		p.outputContainerElementName() == "select" {
		return selectTag
	}
	if (child == optionTag || child == optgroupTag) &&
		hasPolicy &&
		p.outputContainerElementName() != "" &&
		inRange &&
		t.sentToUnderlying.get(containerIndexOnStack) &&
		t.outputElements.get(containerIndexOnStack) == noOutputElement &&
		(t.openElements.get(containerIndexOnStack) == selectTag ||
			t.openElements.get(containerIndexOnStack) == optgroupTag) {
		// A select the output parser closed is still present only as a logical
		// input entry.  Judge a later option where the output really is, so it
		// gets the wrapper that will also be present on the next pass.
		outputContainer := t.outputContainerIndex()
		if outputContainer != unrecognizedTag {
			return outputContainer
		}
		return bodyTag
	}
	if child == optionTag && hasPolicy && p.outputContainerElementName() == "" {
		if inRange &&
			(t.openElements.get(containerIndexOnStack) == selectTag ||
				t.openElements.get(containerIndexOnStack) == optgroupTag) {
			// The option's select is open in the input; the policy dropped it and
			// everything around it.  A browser reading the output finds an option
			// with no select, which the containment metadata answers with an
			// implied select that the same policy drops again.  Preparing that
			// select under the dropped one also implied a list item, which was
			// emitted and held everything up to the enclosing block.  Nothing
			// needs implying: the option goes where its select would have been.
			return t.openElements.get(containerIndexOnStack)
		}
		return bodyTag
	}
	if child == optionTag && hasPolicy &&
		p.outputContainerElementName() == "noscript" {
		return balancerMetadata.index("noscript")
	}
	if child == optionTag && t.isOutputInForeignContent() &&
		t.hasUnavailableInputTableInScope() {
		return bodyTag
	}
	if child == optionTag && !t.isOutputInForeignContent() &&
		t.hasDroppedTemplateAbove(-1) &&
		t.hasUnavailableOutputlessTable() {
		outputContainer := t.outputContainerIndex()
		if outputContainer != unrecognizedTag {
			return outputContainer
		}
	}
	if child == optionTag && !t.isOutputInForeignContent() && inRange {
		inputContainer := t.openElements.get(containerIndexOnStack)
		if inputContainer == tdTag || inputContainer == thTag {
			outputContainer := t.outputContainerIndex()
			if outputContainer != unrecognizedTag {
				return outputContainer
			}
		}
	}
	if child == optionTag &&
		inRange &&
		t.outputElements.get(containerIndexOnStack) == noOutputElement &&
		(!t.pushedOut.isEmpty() ||
			tablePartsSet.get(t.openElements.get(containerIndexOnStack))) &&
		t.hasUnavailableOutputlessTable() {
		return bodyTag
	}
	if child == optionTag && !t.pushedOut.isEmpty() && inRange &&
		t.openElements.get(containerIndexOnStack) == templateTag &&
		t.outputElements.get(containerIndexOnStack) != templateTag {
		return bodyTag
	}
	if (child == optionTag || child == optgroupTag ||
		child == captionTag || child == colgroupTag ||
		child == colTag) &&
		!t.isOutputInForeignContent() &&
		inRange &&
		t.openElements.get(containerIndexOnStack) == templateTag &&
		t.outputElements.get(containerIndexOnStack) != templateTag &&
		t.sentToUnderlying.get(containerIndexOnStack) {
		// A template holds an option, optgroup, caption, column group or col
		// directly, so the containment metadata implies no select or table
		// for one there, but a template the policy dropped or renamed
		// establishes none in the output: the element lands where the
		// template was, or in what the template became, and is judged there,
		// so it gets the select or table it gets in that place instead of
		// coming out bare, an orphan caption that the output parser drops,
		// for the next pass to wrap (#492, items 9 and 2).  The other table
		// parts already get their table under a template through the
		// metadata.
		outputContainer := t.outputContainerIndex()
		if outputContainer != unrecognizedTag {
			return outputContainer
		}
		return bodyTag
	}
	wrapperSensitiveChild := child >= 0 &&
		(tablePartsSet.get(child) || child == optionTag)
	if wrapperSensitiveChild &&
		inRange &&
		!t.sentToUnderlying.get(containerIndexOnStack) &&
		t.outputElements.get(containerIndexOnStack) != noOutputElement {
		for i := containerIndexOnStack - 1; i >= 0; i-- {
			if !t.sentToUnderlying.get(i) ||
				t.pushedOut.get(i) ||
				t.outputElements.get(i) == noOutputElement {
				continue
			}
			if t.outputElementsInForeignContent.get(i) {
				return t.openElements.get(containerIndexOnStack)
			}
			return t.outputElements.get(i)
		}
		return bodyTag
	}
	if child >= 0 &&
		tablePartsSet.get(child) &&
		t.policyOnlyTableMayBeOpen &&
		hasPolicy &&
		t.policyOnlyFormTableContext() == policyOnlyTableContext &&
		p.outputContainerElementName() == "table" {
		// An unrecognized input element can be kept as a table by policy.  It
		// has no balancer-stack entry, but its parts must use that physically
		// open table instead of implying a nested one beside the logical top.
		return tableTag
	}
	if child >= 0 &&
		tablePartsSet.get(child) &&
		inRange &&
		t.sentToUnderlying.get(containerIndexOnStack) &&
		!t.pushedOut.get(containerIndexOnStack) &&
		!t.outputTableUnavailable.get(containerIndexOnStack) &&
		!t.outputElementsInForeignContent.get(containerIndexOnStack) &&
		t.outputElements.get(containerIndexOnStack) == tableTag {
		return tableTag
	}
	if child >= 0 &&
		(tablePartsSet.get(child) || child == optionTag) &&
		inRange &&
		t.sentToUnderlying.get(containerIndexOnStack) &&
		!t.pushedOut.get(containerIndexOnStack) &&
		!t.outputTableUnavailable.get(containerIndexOnStack) &&
		!t.outputElementsInForeignContent.get(containerIndexOnStack) &&
		!t.outputElementsStartForeignContent.get(containerIndexOnStack) &&
		t.outputForeignContentRootName() == "" {
		outputContainer := t.outputElements.get(containerIndexOnStack)
		if tablePartsSet.get(child) &&
			t.openElements.get(containerIndexOnStack) == tableTag &&
			outputContainer != tableTag &&
			outputContainer != templateTag {
			// A table renamed to an ordinary HTML element cannot contain its
			// structural parts.  Keep using the logical table so those parts are
			// suppressed there instead of implying a second renamed table.
			return tableTag
		}
		if outputContainer != noOutputElement &&
			outputContainer != t.openElements.get(containerIndexOnStack) &&
			!(outputContainer == selectTag && tablePartsSet.get(child)) &&
			!(outputContainer == templateTag &&
				t.openElements.get(containerIndexOnStack) == tableTag &&
				(tablePartsSet.get(child) ||
					(child == optionTag && !t.hasOutputlessTemplateBelow(containerIndexOnStack)))) &&
			t.impliedPathEndsInContainer(outputContainer, child) {
			return outputContainer
		}
	}
	if containerIndexOnStack >= 0 {
		return t.openElements.get(containerIndexOnStack)
	}
	return bodyTag
}

// outputContainerIndex returns the index of the element the output is
// currently inside, as the policy reports it, or unrecognizedTag when there is
// no policy to ask, nothing is open in the output, or its name has no index.
func (t *tagBalancingHtmlStreamEventReceiver) outputContainerIndex() int {
	p, ok := t.underlying.(openTagOutputPolicy)
	if !ok {
		return unrecognizedTag
	}
	name := p.outputContainerElementName()
	if name == "" {
		return unrecognizedTag
	}
	return balancerMetadata.index(canonicalElementName(name))
}

// impliedPathEndsInContainer reports whether a generated wrapper path can
// actually contain the child.
func (t *tagBalancingHtmlStreamEventReceiver) impliedPathEndsInContainer(container, child int) bool {
	implied := balancerMetadata.impliedElements(container, child)
	innermost := container
	if len(implied) != 0 {
		innermost = implied[len(implied)-1]
	}
	return balancerMetadata.canContain(innermost, child)
}

// isDroppedTemplate reports whether the entry is a template the policy
// dropped.
func (t *tagBalancingHtmlStreamEventReceiver) isDroppedTemplate(stackIndex int) bool {
	return stackIndex >= 0 &&
		stackIndex < t.openElements.size() &&
		t.openElements.get(stackIndex) == templateTag &&
		t.outputElements.get(stackIndex) == noOutputElement &&
		t.sentToUnderlying.get(stackIndex)
}

// hasOutputlessTemplateBelow reports whether a dropped logical template
// contains the stack entry.
func (t *tagBalancingHtmlStreamEventReceiver) hasOutputlessTemplateBelow(stackIndex int) bool {
	for i := stackIndex - 1; i >= 0; i-- {
		if t.openElements.get(i) == templateTag {
			return t.outputElements.get(i) == noOutputElement
		}
	}
	return false
}

// canContain takes transparency into account when figuring out what can be
// contained.
func (t *tagBalancingHtmlStreamEventReceiver) canContain(child, container, containerIndexOnStack int) bool {
	if containerIndexOnStack < 0 {
		panic("negative container index")
	}
	if child == TextNode && hasSpecialTextModeForIndex(container) {
		// If there's a select element on the stack, then we need to be extra careful.
		selectElementIndex := balancerMetadata.index("select")
		for i := containerIndexOnStack - 1; i >= 0; i-- {
			if selectElementIndex == t.openElements.get(i) {
				return false
			}
		}
	}
	if child == formTag {
		if container == formTag &&
			(t.hasOpenHtmlOutputTemplate() ||
				(t.clearedFormPointerTargets.get(containerIndexOnStack) &&
					!t.staleOutputFormPointerTargets.get(containerIndexOnStack))) {
			// Template contents do not use the form pointer, and an out-of-scope
			// form end can clear the pointer without removing its old target.  In
			// either case a browser can insert this form inside the earlier one.
			return true
		}
	}
	anc := container
	ancIndexOnStack := containerIndexOnStack
	for {
		if balancerMetadata.canContain(anc, child) {
			return true
		}
		if !transparentElements.get(anc) {
			return false
		}
		if ancIndexOnStack == 0 {
			return balancerMetadata.canContain(bodyTag, child)
		}
		ancIndexOnStack--
		anc = t.openElements.get(ancIndexOnStack)
	}
}

// unused guards against the unused import when this file is the only one using
// fmt.
var _ = fmt.Sprintf
