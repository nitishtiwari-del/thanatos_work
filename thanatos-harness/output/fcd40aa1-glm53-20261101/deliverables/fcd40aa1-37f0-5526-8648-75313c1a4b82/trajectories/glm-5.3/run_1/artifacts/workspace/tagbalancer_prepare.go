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

// This file holds the tag balancer's containment preparation.

// prepareForContentElement closes what cannot hold the content arriving, and
// returns whether the content may still open at the nesting limit.
func (b *TagBalancer) prepareForContentElement(elIndex int) bool {
	return b.prepareForContent(elIndex, true)
}

// prepareForContent closes what cannot hold the content arriving, and returns
// whether the content may still open at the nesting limit.
func (b *TagBalancer) prepareForContent(elIndex int, resumeFormatting bool) bool {
	return b.prepareForContentEscaping(elIndex, resumeFormatting, false)
}

// prepareForContentEscaping closes what cannot hold the content arriving, and
// returns whether the content may still open at the nesting limit.
//
// impliedTableEscapesSyntheticSelect reports whether an implied table must leave
// a synthetic select list item context.
func (b *TagBalancer) prepareForContentEscaping(elIndex int, resumeFormatting bool,
	impliedTableEscapesSyntheticSelect bool) bool {
	b.closeFreeOutputItemBeforeSibling(elIndex)
	if elIndex == textNode || elIndex == selectTag {
		b.retireOutputlessImpliedListBeforeContent()
	}
	return b.prepareForContentFull(elIndex, resumeFormatting,
		impliedTableEscapesSyntheticSelect,
		b.forwardedForeignRootBoundary(elIndex), true)
}

// retireOutputlessImpliedListBeforeContent retires a browser-invisible list
// inferred for the preceding output item.
func (b *TagBalancer) retireOutputlessImpliedListBeforeContent() {
	top := b.openElements.length() - 1
	if top != b.outputlessImpliedListAfterEmittedItem {
		return
	}
	if top < 0 || b.inputElementSerials.get(top) != 0 ||
		!b.sentToUnderlying.get(top) || b.pushedOut.get(top) ||
		b.outputElements.get(top) != noOutputElement {
		b.outputlessImpliedListAfterEmittedItem = -1
		return
	}
	element := b.openElements.get(top)
	if element == ulTag || element == olTag {
		if p, ok := b.underlying.(OpenTagOutputPolicy); ok &&
			p.OutputContainerElementName() == "li" {
			// A nested item start already ended that output item for a browser.
			// Keep the logical list so later content gets its own item too.
			b.outputlessImpliedListAfterEmittedItem = -1
			return
		}
		// The inferred list established no output context.  Leaving it open
		// makes later content behave as its next item only on a subsequent
		// pass, after an emitted free item causes the same inference again.
		b.closeStackFrom(top, element)
	}
}

// closeFreeOutputItemBeforeSibling closes a free output item before a dropped
// list implies its sibling.
func (b *TagBalancer) closeFreeOutputItemBeforeSibling(elIndex int) {
	item := b.outputListItemAfterClosedSelect
	p, hasPolicy := b.underlying.(OpenTagOutputPolicy)
	if item < 0 || item >= b.openElements.length() ||
		!hasPolicy ||
		p.OutputContainerElementName() != "li" ||
		!b.sentToUnderlying.get(item) || b.pushedOut.get(item) ||
		b.outputElements.get(item) != liTagIndex ||
		b.outputElementsInForeignContent.get(item) {
		return
	}
	container := b.containerIndex()
	if container < 0 {
		return
	}
	list := b.openElements.get(container)
	if list != ulTag && list != olTag {
		return
	}
	impliesItem := elIndex == liTagIndex
	implied := tables.impliedElementsFor(list, elIndex)
	for i := 0; !impliesItem && i < len(implied); i++ {
		impliesItem = implied[i] == liTagIndex
	}
	if impliesItem {
		b.closeListItemForStart(item)
	}
}

// closeListItemForStart closes an item while marking its formatting as
// raw-text-sensitive.
func (b *TagBalancer) closeListItemForStart(item int) {
	b.currentStartClosedListItem = true
	wasClosingListItemForStart := b.closingListItemForStart
	b.closingListItemForStart = true
	b.closeStackFrom(item, liTagIndex)
	b.closingListItemForStart = wasClosingListItemForStart
}

// prepareForContentFull closes what cannot hold the content arriving, and
// returns whether the content may still open at the nesting limit.
//
// foreignRootBoundary is the result of forwardedForeignRootBoundary, judged
// once for the content and kept while containers close for it.
//
// mayCloseOpenListItem is false when preparation re-enters itself, which a
// browser's one walk down the stack for a list item start tag does not do: the
// barriers that walk honoured may have closed since.
func (b *TagBalancer) prepareForContentFull(elIndex int, resumeFormatting bool,
	impliedTableEscapesSyntheticSelect bool, foreignRootBoundary int,
	mayCloseOpenListItem bool) bool {
	mayOpenAtNestingLimit := true
	retiredFormattingForImplicitOutputTable := false
	if elIndex == textNode && b.hasOutputlessTableWithEmittedPartsInScope() {
		tablePolicy := b.pushedOutTablePolicy()
		if tablePolicy != nil && !tablePolicy.IsSuppressingText() {
			textContainer := b.containerIndex()
			if textContainer >= 0 &&
				tableContextSet.get(b.openElements.get(textContainer)) &&
				b.textIsInLoneHtmlForeignObjectPassthrough(textContainer) {
				// The output has no physical table insertion mode.  Leave text in
				// this standalone integration point instead of foster-parenting it
				// only when the bare parts came directly from the input.
				return true
			}
			maskedTableContext := b.tableContextMaskedForText()
			if maskedTableContext >= 0 {
				b.pushOutTable(maskedTableContext)
			}
		}
	}
	impliedTableEscapesSyntheticSelect = impliedTableEscapesSyntheticSelect ||
		(elIndex == colTagIndex && b.isInSyntheticSelectListItemContext())
	// The flags and the marked-table checks are cheap and usually false; the
	// scan of the whole stack for an output scope boundary comes last.
	if elIndex != textNode &&
		tableParts.get(elIndex) &&
		((b.outputlessTablePartsMayBeOpen &&
			b.outputlessTablePartsOpenedAtEvent != b.openTagEvent) ||
			b.hasPushedOutputlessTableWithEmittedParts() ||
			b.hasNestedOutputlessTableInCaptionWithEmittedParts()) &&
		b.outputAllowsImplicitTableReturn() {
		retiredFormattingForImplicitOutputTable =
			b.retireFormattingAboveImplicitOutputTable()
	}
	if !b.pushedOut.isEmpty() &&
		elIndex != textNode &&
		tableParts.get(elIndex) {
		b.returnToPushedOutTable(elIndex)
	}
	if elIndex != textNode &&
		elIndex != tableTagIndex && tableParts.get(elIndex) {
		preserveOuterOutputlessTableParts :=
			b.hasNestedUnavailableTableAboveEmittedOutputlessTable()
		b.returnToTableContext(elIndex)
		container := b.containerIndex()
		if container >= 0 &&
			tableContextSet.get(b.openElements.get(container)) &&
			!b.hasUnavailableInputTableInScope() {
			// A table part clears a browser's stack back to the table context,
			// which pops any element forwarded inside it that has no entry here.
			// A table the policy dropped or renamed establishes no such context
			// in the output, and its logical parts keep the older path.
			b.closePassthroughsInside(container, true)
		}
		top := b.effectiveContainer(elIndex, container)
		implied := tables.impliedElementsFor(top, elIndex)
		if !preserveOuterOutputlessTableParts &&
			len(implied) != 0 && implied[0] == tableTagIndex &&
			(container < 0 || !b.canHold(elIndex, top, container)) {
			// A dropped raw-text container cannot hide an emitted paragraph from
			// the implied table that the output parser will place beside it.  A
			// dropped template is not such a container: the part under it is
			// judged where the template stood, and its own content is the part's,
			// so suppressing it would delete the text of a caption the policy
			// keeps (#492, item 2).
			if container >= 0 &&
				!b.isDroppedTemplate(container) &&
				b.outputElements.get(container) == noOutputElement &&
				b.contentIsSkippable(
					tables.canonNameForIndex(b.openElements.get(container))) {
				b.droppedSkippableDepth++
				b.closeStackFrom(container, b.openElements.get(container))
			}
			// An orphan table part still needs its table wrapper, but that table
			// must close containers such as p before any of its structure opens.
			mayOpenAtNestingLimit = mayOpenAtNestingLimit &&
				b.prepareForContentEscaping(tableTagIndex, false,
					impliedTableEscapesSyntheticSelect)
		}
	}
	// Push an open table out of the way before anything below asks what
	// contains the content: a browser puts content a table cannot hold in front
	// of the table, so what contains the table contains the content, and it is
	// what decides which elements are implied and what must close.
	if b.needsFosterParenting(elIndex, foreignRootBoundary) {
		tableIndex := b.containerIndex()
		b.pushOutTable(tableIndex)
	}

	// A browser's list item start tag closes an open list item before it
	// inserts the new one, walking down its stack past the formatting elements
	// open inside that item, so the two items are siblings and the formatting
	// is reconstructed inside the second.  Without this the containment metadata
	// answered the open formatting element with a fresh list inside it, and each
	// following item nested one level deeper (#492).
	closedListItemForStart := false
	if elIndex == liTagIndex && mayCloseOpenListItem &&
		!b.contentGoesIntoRawTextElement() &&
		!b.listItemStartPoppedForwardedForeignRoot() {
		itemToClose := b.listItemToCloseForStart(foreignRootBoundary)
		if itemToClose >= 0 {
			b.closeListItemForStart(itemToClose)
			closedListItemForStart = true
		}
	}

	// Content that goes into a forwarded SVG or MathML root is contained by the
	// foreign element, or the integration point, inside that root, not by the
	// HTML entries below it: those imply nothing for it, so it is judged as in a
	// fresh body, where a list item or an option still gets the list or select
	// it must never be emitted without, and closing stops at the root.
	// Formatting still resumes for it below, as a browser reconstructs it at an
	// integration point.
	stackDepthBeforeImpliedElements := b.openElements.length()
	{
		container := b.containerIndex()
		top := bodyTag
		if container >= foreignRootBoundary {
			top = b.effectiveContainer(elIndex, container)
		}
		if closedListItemForStart {
			if outputPolicy, ok := b.underlying.(OpenTagOutputPolicy); ok {
				if outputPolicy.HasOpenHtmlOutputList() || b.outputlessListIsCurrentContainer() {
					// The list-item start algorithm inserts the new item at the
					// current insertion point after popping the prior item, even if
					// non-special elements sit between that point and the list.
					top = ulTag
				} else {
					outputContainer := b.outputContainerIndex()
					if outputContainer != unrecognizedTag {
						top = outputContainer
					} else {
						top = bodyTag
					}
				}
			}
		}
		// Open implied elements, such as list-items and table cells & rows.
		impliedElIndices := tables.impliedElementsFor(top, elIndex)
		if len(impliedElIndices) != 0 {
			startPos := 0
			for i := 0; i < len(impliedElIndices); i++ {
				impliedElIndex := impliedElIndices[i]
				if impliedElIndex == top {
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
				b.openElements.get(container) != colgroupTag &&
				b.retireMappedOutputContainer(colgroupTag) {
				container = b.containerIndex()
				if container < foreignRootBoundary {
					top = bodyTag
				} else {
					top = b.effectiveContainer(elIndex, container)
				}
				impliedElIndices = tables.impliedElementsFor(top, elIndex)
				startPos = startAfter(impliedElIndices, top)
			}
			// The select has to fit where the option's output goes.  An entry the
			// policy dropped, a cell, a caption, a template or any other element,
			// is no container in the output: what holds the option there is the
			// nearest entry below with output, and if that is table structure,
			// which holds no select, the table is pushed out from there, as a
			// browser foster-parents the select before the table, while the dropped
			// entries stay where they are, so that the cell's end tag still closes
			// the option it holds (#492).  A container the policy renamed into
			// table structure is closed instead, since the select cannot go inside
			// it either.
			outputTableEntry := -1
			if startPos < len(impliedElIndices) &&
				impliedElIndices[startPos] == selectTag &&
				container >= 0 &&
				b.sentToUnderlying.get(container) {
				below := container
				for below >= 0 &&
					b.outputElements.get(below) == noOutputElement &&
					b.sentToUnderlying.get(below) {
					below--
				}
				// The scan stops at the select's own logical list item too, which
				// has no output and is not the policy's.
				if below >= 0 &&
					!b.pushedOut.get(below) &&
					b.outputElements.get(below) != noOutputElement &&
					tableContextSet.get(b.outputElements.get(below)) {
					outputTableEntry = below
				}
			}
			if startPos < len(impliedElIndices) &&
				impliedElIndices[startPos] == selectTag &&
				container >= 0 &&
				(outputTableEntry >= 0 ||
					!b.canHold(selectTag, top, container)) {
				if outputTableEntry < 0 {
					mayOpenAtNestingLimit = mayOpenAtNestingLimit &&
						b.prepareForContentEscaping(selectTag, false,
							impliedTableEscapesSyntheticSelect)
				} else if outputTableEntry < container ||
					tableContextSet.get(b.openElements.get(outputTableEntry)) {
					b.pushOutTable(outputTableEntry)
				} else {
					b.closeStackFrom(container, b.openElements.get(container))
				}
				container = b.containerIndex()
				if container < foreignRootBoundary {
					top = bodyTag
				} else {
					top = b.effectiveContainer(elIndex, container)
				}
				impliedElIndices = tables.impliedElementsFor(top, elIndex)
				startPos = startAfter(impliedElIndices, top)
			}

			attrs := newAttrList()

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
				// the select end tag's scope search, so text after </select> landed
				// inside the select (#492).  A receiver with no policy to drop it
				// would serialize it, so it is skipped there.  So is the item for
				// an element beside a pushed-out table: retaining it on the logical
				// stack can hide the select from its explicit end tag on a second
				// sanitization.  Likewise, an item implied under an outputless list
				// while an output select is open is ignored by the browser, so it
				// remains logical-only instead of serializing an element that a
				// second pass would put outside the select (#494).
				syntheticSelectListItem := top == selectTag && impliedElIndex == liTagIndex
				keepsSyntheticSelectListItem := syntheticSelectListItem &&
					b.pushedOutTablePolicy() != nil &&
					(elIndex == textNode || !b.pushedTableRequiresSelectEscape())
				ignoredImpliedListItemInOutputSelect := !syntheticSelectListItem &&
					impliedElIndex == liTagIndex &&
					b.outputlessListIsCurrentContainer() &&
					b.hasOpenHtmlOutputSelect()
				keepsLogicalOnlyListItem := keepsSyntheticSelectListItem ||
					ignoredImpliedListItemInOutputSelect
				physicalListItemFits := impliedElIndex == liTagIndex &&
					!b.pushedOut.isEmpty() &&
					b.isInsideItemOpenedAfterListItemStart() &&
					b.outputNestingDepth() < b.nestingLimit
				if !keepsLogicalOnlyListItem && !physicalListItemFits &&
					b.effectiveNestingDepth() >= b.nestingLimit {
					mayOpenAtNestingLimit = false
					break
				}
				if syntheticSelectListItem && !keepsSyntheticSelectListItem {
					continue
				}
				attrs.Clear()
				suppressMappedImpliedTemplate := false
				if impliedElIndex == tableTagIndex {
					outputTableContext := b.outputTableContextForStart()
					if outputTableContext >= 0 &&
						b.hasOutputlessTemplateAbove(outputTableContext) {
						b.preparePolicyStartInOutputTable("table", attrs)
					} else if !b.preparingPreparedPolicyStart &&
						(b.hasOpenHtmlOutputTemplate() ||
							impliedTableEscapesSyntheticSelect) {
						if p, ok := b.underlying.(FormPointerPolicy); ok &&
							b.pushedOutTablePolicy() != nil {
							preparedOutputName := p.PrepareForStartTag("table", attrs)
							suppressMappedImpliedTemplate = preparedOutputName != "" &&
								"template" == canonicalElementName(preparedOutputName)
						}
					}
					if b.outputContainerIsParagraph() {
						if p, ok := b.underlying.(FormPointerPolicy); ok {
							p.PrepareOutputForHtmlStart("table", attrs)
						}
					}
				}
				suppressedImpliedTable := impliedElIndex == tableTagIndex &&
					b.shouldSuppressTablePartImplied(impliedElIndex, true)
				if (impliedElIndex == ulTag || impliedElIndex == olTag) &&
					b.outputContainerIsParagraph() {
					if p, ok := b.underlying.(FormPointerPolicy); ok {
						p.PrepareOutputForHtmlStart(
							tables.canonNameForIndex(impliedElIndex), attrs)
					}
				}
				outputlessImpliedSelect := impliedElIndex == selectTag &&
					b.pushedOutTablePolicy() != nil &&
					b.hasOpenHtmlOutputSelect()
				var outputElementIndex int
				switch {
				case syntheticSelectListItem || ignoredImpliedListItemInOutputSelect:
					outputElementIndex = noOutputElement
				case outputlessImpliedSelect:
					b.pushedOutTablePolicy().OpenTagWithoutOutputWithInheritedTextGate(
						"select", attrs)
					outputElementIndex = noOutputElement
				case suppressMappedImpliedTemplate:
					if impliedTableEscapesSyntheticSelect {
						b.pushedOutTablePolicy().OpenTagWithoutOutputOrContent("table", attrs)
					} else {
						b.pushedOutTablePolicy().OpenTagWithoutOutput("table", attrs)
					}
					outputElementIndex = noOutputElement
				default:
					outputElementIndex = b.openElementImplied(impliedElIndex, attrs, true)
				}
				outputElementIsForeign := b.lastOutputElementUsedForeignContentRules()
				stackIndex := b.openElements.length()
				b.openElements.add(impliedElIndex)
				b.inputElementSerials.add(0)
				b.outputElements.add(outputElementIndex)
				b.resumedFormattingFromListItemStart.clear(stackIndex)
				b.outputlessTablesWithEmittedParts.clear(stackIndex)
				b.pushedMappedTemplateOutputOpen.clear(stackIndex)
				b.suppressedMappedForeignSubtrees.clear(stackIndex)
				b.sentToUnderlying.setAt(stackIndex,
					!syntheticSelectListItem && !ignoredImpliedListItemInOutputSelect)
				b.inputElementsInForeignContent.clear(stackIndex)
				b.outputElementsInForeignContent.setAt(stackIndex, outputElementIsForeign)
				b.outputElementsStartForeignContent.setAt(stackIndex,
					outputElementIndex != noOutputElement &&
						b.lastOutputElementStartsForeignContent(
							tables.canonNameForIndex(impliedElIndex)))
				b.formPointerTargets.clear(stackIndex)
				b.clearedFormPointerTargets.clear(stackIndex)
				b.staleOutputFormPointerTargets.clear(stackIndex)
				b.impliedInputTables.setAt(stackIndex, impliedElIndex == tableTagIndex)
				b.outputlessImpliedSelects.setAt(stackIndex, outputlessImpliedSelect)
				if impliedElIndex == tableTagIndex &&
					(suppressedImpliedTable ||
						(outputElementIndex != noOutputElement &&
							outputElementIndex != tableTagIndex &&
							outputElementIndex != templateTag)) {
					b.outputTableUnavailable.set(stackIndex)
				}
				b.recordEmittedPartForOutputlessTable(
					stackIndex+1, outputElementIndex, outputElementIsForeign)
			}
		}
	}
	// Close all the elements that cannot contain the content to open.
	closedPreexistingContainer := false
	for {
		container := b.containerIndex()
		if container < 0 || container < foreignRootBoundary {
			break
		}
		top := b.openElements.get(container)
		// A link ends the link open before it, wherever that is: nested links do
		// not survive a browser's parse, so a table between them cannot stay open
		// either.
		endsLink := b.endsAnOpenLink(elIndex, foreignRootBoundary)
		if !endsLink && b.canContain(elIndex, top, container) {
			break
		}
		if !endsLink && tableContextSet.get(top) && isFosterParented(elIndex) {
			// As above, for a table uncovered by closing what held it.
			b.pushOutTable(container)
			continue
		}
		// Close the container, and with it anything put in front of a table it
		// holds, from the top down.
		closedPreexistingContainer = closedPreexistingContainer ||
			container < stackDepthBeforeImpliedElements
		b.forgetListOutputContextsFrom(container)
		for i := b.openElements.length() - 1; i >= container; i-- {
			unclosed := b.openElements.get(i)
			resumedFromListItemStart := b.resumedFormattingFromListItemStart.get(i)
			b.closePassthroughsInside(i, true)
			if b.shouldSendClose(i) {
				b.underlying.CloseTag(tables.canonNameForIndex(unclosed))
			}
			b.detachOutputlessTableWithEmittedParts(i)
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
			if tables.resumableElement(unclosed) && unclosed != elIndex {
				b.queueForResumptionFrom(unclosed, resumedFromListItemStart)
			}
		}
	}

	// Closing a container can uncover a context that needs a different implied
	// path.  For example, after a thead closes for a col, the table below it
	// needs to imply a colgroup.  Re-run preparation from that new top before
	// resuming formatting elements.
	if closedPreexistingContainer {
		mayOpenAtNestingLimit = mayOpenAtNestingLimit &&
			b.prepareForContentFull(elIndex, false,
				impliedTableEscapesSyntheticSelect, foreignRootBoundary, false)
	}

	if retiredFormattingForImplicitOutputTable {
		resumeFormatting = false
	}
	formattingWaitsUntilAfterRawText := !b.toResumeInReverse.isEmpty() &&
		b.resumeOnlyOutsideRawText.getLast() != 0
	if formattingWaitsUntilAfterRawText &&
		elIndex != textNode &&
		elIndex != unrecognizedTag &&
		writtenAsRawTextElement(elIndex) {
		// A browser does not reconstruct formatting for an element whose content
		// it reads as text: the element is inserted beside the formatting, which
		// is reconstructed again for the text after it.
		resumeFormatting = false
	}
	resumed := false
	// Formatting is not reconstructed inside an element whose content a browser
	// reads as text, such as textarea or style: a tag written inside it would
	// come out as that element's text (#492).  Asked once: nothing the loop opens
	// is such an element.
	intoRawTextElement := resumeFormatting &&
		!b.toResumeInReverse.isEmpty() &&
		formattingWaitsUntilAfterRawText &&
		b.contentGoesIntoRawTextElement()
	for resumeFormatting &&
		!b.insertionPointIsInForeignContent &&
		!intoRawTextElement &&
		!b.toResumeInReverse.isEmpty() {
		toResume := b.toResumeInReverse.getLast()
		var nOpen int
		// If toResume can contain elInfo AND the top of the stack can contain
		// toResume, then we push toResume.  A link is not resumed around another
		// link, or where one is open: a browser ends a link when the next begins,
		// and nested links do not survive a browser's parse, so the output would
		// not read back as written.
		nOpen = b.openElements.length()
		// The resumed element has to hold the content directly.  One that would
		// need a wrapper implied inside it, such as the list around a list item,
		// stays queued for the content inside the tag, where a browser
		// reconstructs it.  Resuming it here put it inside the wrapper already
		// implied for the tag and then implied that wrapper again.
		if (nOpen == 0 ||
			(b.canContain(toResume, b.openElements.get(nOpen-1), nOpen) &&
				// And directly: one that would need a wrapper implied between the
				// container and it, such as the item a list gives its content, is
				// left queued for the content that implies that wrapper, which is
				// where a browser puts it.  Once the nesting limit prevents emitting
				// it, keeping the logical formatting entry costs no output wrapper
				// and preserves the stack seen by a later dynamic limit change.
				(b.effectiveNestingDepth() >= b.nestingLimit ||
					len(tables.impliedElementsFor(b.openElements.get(nOpen-1), toResume)) == 0))) &&
			b.canContain(elIndex, toResume, nOpen) &&
			b.canHold(elIndex, toResume, nOpen) &&
			!(toResume == aTag &&
				(elIndex == aTag ||
					b.hasOpenLinkInFormattingScope(foreignRootBoundary))) {
			resumesFromListItemStart := b.resumeOnlyOutsideRawText.getLast() != 0
			b.toResumeInReverse.removeLast()
			b.resumeOnlyOutsideRawText.removeLast()
			outputElementIndex := noOutputElement
			sent := b.effectiveNestingDepth() < b.nestingLimit
			if sent {
				attrs := newAttrList()
				inputName := tables.canonNameForIndex(toResume)
				if b.preparePolicyStartInOutputTable(inputName, attrs) {
					b.pushedOutTablePolicy().OpenTagWithoutOutput(inputName, attrs)
				} else {
					outputElementIndex = b.openElement(toResume, attrs)
				}
			}
			outputElementIsForeign := sent && b.lastOutputElementUsedForeignContentRules()
			stackIndex := b.openElements.length()
			b.openElements.add(toResume)
			b.inputElementSerials.add(0)
			b.outputElements.add(outputElementIndex)
			b.resumedFormattingFromListItemStart.setAt(stackIndex, resumesFromListItemStart)
			b.outputlessTablesWithEmittedParts.clear(stackIndex)
			b.outputlessImpliedSelects.clear(stackIndex)
			b.pushedMappedTemplateOutputOpen.clear(stackIndex)
			b.suppressedMappedForeignSubtrees.clear(stackIndex)
			b.sentToUnderlying.setAt(stackIndex, sent)
			b.inputElementsInForeignContent.clear(stackIndex)
			b.outputElementsInForeignContent.setAt(stackIndex, outputElementIsForeign)
			b.outputElementsStartForeignContent.setAt(stackIndex,
				sent && outputElementIndex != noOutputElement &&
					b.lastOutputElementStartsForeignContent(
						tables.canonNameForIndex(toResume)))
			b.formPointerTargets.clear(stackIndex)
			b.clearedFormPointerTargets.clear(stackIndex)
			b.staleOutputFormPointerTargets.clear(stackIndex)
			b.impliedInputTables.clear(stackIndex)
			b.outputlessImpliedSelects.clear(stackIndex)
			resumed = true
		} else {
			break
		}
	}
	if resumed {
		mayOpenAtNestingLimit = mayOpenAtNestingLimit &&
			b.prepareForContentFull(elIndex, false,
				impliedTableEscapesSyntheticSelect, foreignRootBoundary, false)
	}
	return mayOpenAtNestingLimit
}

// queueForResumption queues a formatting element to reconstruct later, keeping
// at most three of a name as a browser's list of active formatting elements
// does: its Noah's Ark clause drops the earliest of four alike.
//
// Without that bound one list item after another closing over the same open
// formatting element grew the output by a level each time (#492).  The queue
// holds the innermost first, so the earliest is the last of the alike.
func (b *TagBalancer) queueForResumption(elIndex int) {
	b.queueForResumptionFrom(elIndex, false)
}

// queueForResumptionFrom queues formatting and retains whether raw-text starts
// must precede it.
func (b *TagBalancer) queueForResumptionFrom(elIndex int, resumedFromListItemStart bool) {
	alike := 0
	earliest := -1
	for i := b.toResumeInReverse.length() - 1; i >= 0; i-- {
		if b.toResumeInReverse.get(i) == elIndex {
			alike++
			if earliest < 0 {
				earliest = i
			}
		}
	}
	if alike >= 3 {
		b.toResumeInReverse.remove(earliest)
		b.resumeOnlyOutsideRawText.remove(earliest)
	}
	b.toResumeInReverse.add(elIndex)
	flag := 0
	if b.closingListItemForStart || resumedFromListItemStart {
		flag = 1
	}
	b.resumeOnlyOutsideRawText.add(flag)
}

// forgetQueuedFormatting drops the innermost queued formatting element with this
// index, if any.
func (b *TagBalancer) forgetQueuedFormatting(elIndex int) {
	for i := b.toResumeInReverse.length() - 1; i >= 0; i-- {
		if b.toResumeInReverse.get(i) == elIndex {
			b.toResumeInReverse.remove(i)
			b.resumeOnlyOutsideRawText.remove(i)
			return
		}
	}
}

// retireContainerForUnemittedListChild closes an output wrapper whose required
// child did not fit the limit.
func (b *TagBalancer) retireContainerForUnemittedListChild(child int) {
	if child != liTagIndex && child != optionTag {
		return
	}
	container := b.containerIndex()
	if container < 0 {
		return
	}
	element := b.openElements.get(container)
	if (child == optionTag && element == selectTag) ||
		(child == liTagIndex && (element == ulTag || element == olTag)) {
		b.closeStackFrom(container, element)
	}
}

// hasDroppedTableInSyntheticSelectListItemContext reports whether an outputless
// table is nested under the select's synthetic li.
func (b *TagBalancer) hasDroppedTableInSyntheticSelectListItemContext() bool {
	n := b.openElements.length()
	return n >= 3 &&
		b.openElements.get(n-1) == tableTagIndex &&
		b.outputElements.get(n-1) == noOutputElement &&
		b.openElements.get(n-2) == liTagIndex &&
		b.outputElements.get(n-2) == noOutputElement &&
		b.openElements.get(n-3) == selectTag &&
		b.outputElements.get(n-3) == selectTag &&
		b.sentToUnderlying.get(n-3) &&
		!b.pushedOut.get(n-3)
}

// isInSyntheticSelectListItemContext reports whether the canned implied list
// item is still below an HTML select.
func (b *TagBalancer) isInSyntheticSelectListItemContext() bool {
	for i := b.openElements.length() - 1; i > 0; i-- {
		element := b.openElements.get(i)
		if element == tableTagIndex || element == templateTag ||
			element == tdTag || element == thTag {
			return false
		}
		if element == liTagIndex &&
			b.outputElements.get(i) == noOutputElement &&
			b.openElements.get(i-1) == selectTag &&
			b.outputElements.get(i-1) == selectTag &&
			b.sentToUnderlying.get(i-1) &&
			!b.pushedOut.get(i-1) {
			return true
		}
	}
	return false
}

// hasOpenHtmlOutputTable reports whether the serialized output still has an
// HTML table open.
func (b *TagBalancer) hasOpenHtmlOutputTable() bool {
	if b.policyOnlyFormTableContext() != -1 {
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

// outputlessListIsCurrentContainer reports whether the current logical container
// is a list absent from output.
func (b *TagBalancer) outputlessListIsCurrentContainer() bool {
	container := b.containerIndex()
	if container < 0 || !b.sentToUnderlying.get(container) ||
		b.pushedOut.get(container) ||
		b.outputElements.get(container) != noOutputElement {
		return false
	}
	element := b.openElements.get(container)
	return element == ulTag || element == olTag
}

// hasOpenHtmlOutputSelect reports whether the current serialized-output scope
// has an HTML select open.
func (b *TagBalancer) hasOpenHtmlOutputSelect() bool {
	if p, ok := b.underlying.(OpenTagOutputPolicy); ok {
		return p.HasOpenHtmlOutputSelect()
	}
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if !b.sentToUnderlying.get(i) ||
			b.pushedOut.get(i) ||
			b.outputElementsInForeignContent.get(i) {
			continue
		}
		outputElement := b.outputElements.get(i)
		if outputElement == templateTag {
			return false
		}
		if outputElement == selectTag {
			return true
		}
	}
	return false
}

// exitsHtmlSelect reports whether a start token exits the HTML in-select
// insertion mode.
func exitsHtmlSelect(canonElementName string) bool {
	return canonElementName == "input" ||
		canonElementName == "keygen" ||
		canonElementName == "select" ||
		canonElementName == "textarea"
}

// hasOpenHtmlInputSelect reports whether a real input select makes a form start
// browser-ignored.
func (b *TagBalancer) hasOpenHtmlInputSelect() bool {
	return b.htmlInputSelectIsOpen
}

// syncOutputSelectState records output-select closure that happened in the
// preceding event.
func (b *TagBalancer) syncOutputSelectState() {
	outputSelectIsOpen := b.hasOpenHtmlOutputSelect()
	if b.outputSelectWasOpen && !outputSelectIsOpen {
		freeItem := b.freeOutputListItemBelow(b.openElements.length())
		if freeItem >= 0 {
			b.outputListItemAfterClosedSelect = freeItem
		}
	}
	b.outputSelectWasOpen = outputSelectIsOpen
	if b.outputSelectHasText && !outputSelectIsOpen {
		b.outputSelectHasText = false
	}
}
