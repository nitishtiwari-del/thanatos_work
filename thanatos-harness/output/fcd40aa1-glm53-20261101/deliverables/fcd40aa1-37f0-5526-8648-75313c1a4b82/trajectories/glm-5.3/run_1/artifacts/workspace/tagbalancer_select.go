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

// This file holds the tag balancer's select, option and list-item bookkeeping.

// closeOpenHtmlOptionForStart closes an output option that the next option
// start makes its sibling.
func (b *TagBalancer) closeOpenHtmlOptionForStart(elIndex int) {
	if elIndex != optionTag {
		return
	}
	if b.closeHtmlOutputContainer(optionTag) {
		return
	}
	if !b.hasOpenHtmlOutputSelect() {
		return
	}
	option := -1
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if !b.sentToUnderlying.get(i) || b.pushedOut.get(i) {
			continue
		}
		if b.outputElementsInForeignContent.get(i) {
			return
		}
		outputElement := b.outputElements.get(i)
		if outputElement == templateTag {
			return
		}
		if outputElement == optionTag && option < 0 {
			option = i
		} else if outputElement == selectTag {
			closeFrom := -1
			if option >= 0 && option+1 < b.openElements.length() {
				onlyTableContextAbove := true
				for j := option + 1; j < b.openElements.length(); j++ {
					stackedOutputElement := b.outputElements.get(j)
					if !b.sentToUnderlying.get(j) ||
						b.pushedOut.get(j) ||
						stackedOutputElement == noOutputElement ||
						b.outputElementsInForeignContent.get(j) ||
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
				b.closeStackFrom(closeFrom, b.openElements.get(closeFrom))
			}
			return
		}
	}
}

// closeHtmlOutputContainer closes the stacked entry for the current HTML output
// container.
func (b *TagBalancer) closeHtmlOutputContainer(element int) bool {
	p, ok := b.underlying.(OpenTagOutputPolicy)
	if !ok || tables.canonNameForIndex(element) != p.OutputContainerElementName() {
		return false
	}
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if !b.sentToUnderlying.get(i) || b.pushedOut.get(i) {
			continue
		}
		if b.outputElementsInForeignContent.get(i) {
			return false
		}
		outputElement := b.outputElements.get(i)
		if outputElement == templateTag {
			return false
		}
		if outputElement == element {
			b.closeStackFrom(i, b.openElements.get(i))
			return true
		}
	}
	return false
}

// markOutputSelectRetired mirrors an HTML select suffix the policy closed but
// kept logically.
func (b *TagBalancer) markOutputSelectRetired() {
	b.outputSelectHasText = false
	selectIndex := -1
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if b.sentToUnderlying.get(i) &&
			!b.pushedOut.get(i) &&
			b.outputElements.get(i) == selectTag &&
			!b.outputElementsInForeignContent.get(i) {
			selectIndex = i
			break
		}
	}
	if selectIndex < 0 {
		return
	}
	freeItem := b.freeOutputListItemBelow(selectIndex)
	if freeItem >= 0 {
		b.outputListItemAfterClosedSelect = freeItem
	}
	if p, ok := b.underlying.(OpenTagOutputPolicy); ok &&
		p.InputSelectRetiredForLastOpenTag() {
		b.discardRetiredInputSelectKeepingPushedTables(selectIndex)
		return
	}
	// The policy already closed every forwarded output element inside the
	// policy-mapped select.  Keep the differently named input elements, but
	// forget them from this output mirror.
	b.closePassthroughsInside(selectIndex, false)
	for i := selectIndex; i < b.openElements.length(); i++ {
		// Table context temporarily pushed out of the output was not in the
		// suffix the policy closed.  Preserve it so a later table part can
		// reopen it in front of the now-retired select.
		if b.pushedOut.get(i) && !b.pushedMappedTemplateOutputOpen.get(i) {
			continue
		}
		b.outputElements.set(i, noOutputElement)
		b.outputElementsInForeignContent.clear(i)
		b.outputElementsStartForeignContent.clear(i)
		b.clearedFormPointerTargets.clear(i)
		b.staleOutputFormPointerTargets.clear(i)
		b.pushedMappedTemplateOutputOpen.clear(i)
	}
}

// freeOutputListItemBelow finds a kept item whose inferred or explicit list
// produced no output, or -1.
func (b *TagBalancer) freeOutputListItemBelow(stackIndex int) int {
	for i := stackIndex - 1; i >= 0; i-- {
		if !b.sentToUnderlying.get(i) || b.pushedOut.get(i) {
			continue
		}
		if b.outputElementsInForeignContent.get(i) {
			return -1
		}
		outputElement := b.outputElements.get(i)
		if outputElement == noOutputElement {
			continue
		}
		if outputElement != liTagIndex || i == 0 {
			return -1
		}
		parent := i - 1
		parentElement := b.openElements.get(parent)
		if (parentElement == ulTag || parentElement == olTag) &&
			b.sentToUnderlying.get(parent) && !b.pushedOut.get(parent) &&
			b.outputElements.get(parent) == noOutputElement {
			return i
		}
		return -1
	}
	return -1
}

// discardRetiredInputSelectKeepingPushedTables drops a popped input select but
// retains table context already pushed out.
func (b *TagBalancer) discardRetiredInputSelectKeepingPushedTables(selectIndex int) {
	b.closePassthroughsInside(selectIndex, false)
	b.forgetListOutputContextsFrom(selectIndex)
	oldSize := b.openElements.length()
	destination := selectIndex
	for source := selectIndex + 1; source < oldSize; source++ {
		if !b.pushedOut.get(source) ||
			b.pushedMappedTemplateOutputOpen.get(source) {
			continue
		}
		b.openElements.set(destination, b.openElements.get(source))
		b.inputElementSerials.set(destination, b.inputElementSerials.get(source))
		b.outputElements.set(destination, b.outputElements.get(source))
		b.resumedFormattingFromListItemStart.setAt(destination,
			b.resumedFormattingFromListItemStart.get(source))
		b.sentToUnderlying.setAt(destination, b.sentToUnderlying.get(source))
		b.inputElementsInForeignContent.setAt(destination,
			b.inputElementsInForeignContent.get(source))
		b.outputElementsInForeignContent.setAt(destination,
			b.outputElementsInForeignContent.get(source))
		b.outputElementsStartForeignContent.setAt(destination,
			b.outputElementsStartForeignContent.get(source))
		b.formPointerTargets.setAt(destination, b.formPointerTargets.get(source))
		b.clearedFormPointerTargets.setAt(destination,
			b.clearedFormPointerTargets.get(source))
		b.staleOutputFormPointerTargets.setAt(destination,
			b.staleOutputFormPointerTargets.get(source))
		b.pushedOut.set(destination)
		b.impliedInputTables.setAt(destination, b.impliedInputTables.get(source))
		b.outputlessImpliedSelects.setAt(destination,
			b.outputlessImpliedSelects.get(source))
		b.outputTableUnavailable.setAt(destination,
			b.outputTableUnavailable.get(source))
		b.outputlessTablesWithEmittedParts.setAt(destination,
			b.outputlessTablesWithEmittedParts.get(source))
		b.pushedMappedTemplateOutputOpen.clear(destination)
		b.suppressedMappedForeignSubtrees.setAt(destination,
			b.suppressedMappedForeignSubtrees.get(source))
		destination++
	}
	for b.openElements.length() > destination {
		b.resumedFormattingFromListItemStart.clear(b.openElements.length() - 1)
		b.openElements.removeLast()
		b.inputElementSerials.removeLast()
		b.outputElements.removeLast()
	}
	b.sentToUnderlying.clearRange(destination, oldSize)
	b.inputElementsInForeignContent.clearRange(destination, oldSize)
	b.outputElementsInForeignContent.clearRange(destination, oldSize)
	b.outputElementsStartForeignContent.clearRange(destination, oldSize)
	b.formPointerTargets.clearRange(destination, oldSize)
	b.clearedFormPointerTargets.clearRange(destination, oldSize)
	b.staleOutputFormPointerTargets.clearRange(destination, oldSize)
	b.pushedOut.clearRange(destination, oldSize)
	b.impliedInputTables.clearRange(destination, oldSize)
	b.outputlessImpliedSelects.clearRange(destination, oldSize)
	b.outputTableUnavailable.clearRange(destination, oldSize)
	b.outputlessTablesWithEmittedParts.clearRange(destination, oldSize)
	b.pushedMappedTemplateOutputOpen.clearRange(destination, oldSize)
	b.suppressedMappedForeignSubtrees.clearRange(destination, oldSize)
	b.resumedFormattingFromListItemStart.clearRange(destination, oldSize)
}

// retireMappedOutputContainer closes a mapped HTML output container and its
// logical descendants.
func (b *TagBalancer) retireMappedOutputContainer(outputElement int) bool {
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if !b.sentToUnderlying.get(i) ||
			b.pushedOut.get(i) ||
			b.outputElements.get(i) == noOutputElement {
			continue
		}
		if b.outputElementsInForeignContent.get(i) ||
			b.outputElements.get(i) != outputElement ||
			b.openElements.get(i) == outputElement {
			return false
		}
		b.closeStackFrom(i, b.openElements.get(i))
		return true
	}
	return false
}

// hasOpenLiteralOutputFromImpliedTable reports whether an implied logical table
// owns the kept literal output.
func (b *TagBalancer) hasOpenLiteralOutputFromImpliedTable() bool {
	for i := b.openElements.length() - 1; i >= 0; i-- {
		outputElement := b.outputElements.get(i)
		if b.impliedInputTables.get(i) &&
			b.sentToUnderlying.get(i) &&
			!b.pushedOut.get(i) &&
			outputElement != noOutputElement &&
			!b.outputElementsInForeignContent.get(i) &&
			hasSpecialTextMode(outputElement) {
			return true
		}
	}
	return false
}

// hasUnavailableInputTableInScope reports whether the nearest input table in
// scope has no usable output table.
func (b *TagBalancer) hasUnavailableInputTableInScope() bool {
	tableScope := scopeForEndTag[tableTagIndex]
	for i := b.openElements.length() - 1; i >= 0; i-- {
		openElement := b.openElements.get(i)
		if openElement == tableTagIndex {
			return b.outputTableUnavailable.get(i) ||
				b.outputElements.get(i) != tableTagIndex
		}
		if scopesByElement[openElement]&tableScope != 0 {
			return false
		}
	}
	return false
}

// markNearestInputTableUnavailable prevents later parts of the nearest missing
// input table from emitting.
func (b *TagBalancer) markNearestInputTableUnavailable() {
	tableScope := scopeForEndTag[tableTagIndex]
	for i := b.openElements.length() - 1; i >= 0; i-- {
		openElement := b.openElements.get(i)
		if openElement == tableTagIndex {
			b.outputTableUnavailable.set(i)
			return
		}
		if scopesByElement[openElement]&tableScope != 0 {
			return
		}
	}
}

// hasInputTableMappedToForeignSelectInScope reports whether the nearest input
// table became a foreign select.
func (b *TagBalancer) hasInputTableMappedToForeignSelectInScope() bool {
	tableScope := scopeForEndTag[tableTagIndex]
	for i := b.openElements.length() - 1; i >= 0; i-- {
		openElement := b.openElements.get(i)
		if openElement == tableTagIndex {
			return b.sentToUnderlying.get(i) &&
				!b.pushedOut.get(i) &&
				b.outputElements.get(i) == selectTag &&
				b.outputElementsInForeignContent.get(i)
		}
		if scopesByElement[openElement]&tableScope != 0 {
			return false
		}
	}
	return false
}

// topIsOutputlessInputTable reports whether the logical top is a table the
// policy did not emit.
func (b *TagBalancer) topIsOutputlessInputTable() bool {
	top := b.openElements.length() - 1
	return top >= 0 &&
		!b.pushedOut.get(top) &&
		b.openElements.get(top) == tableTagIndex &&
		b.outputElements.get(top) == noOutputElement
}

// hasOutputTemplateAboveOutputlessTable reports whether an output template
// exposes a missing table below it.
func (b *TagBalancer) hasOutputTemplateAboveOutputlessTable() bool {
	sawOutputTemplate := false
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if b.openElements.get(i) == templateTag &&
			b.sentToUnderlying.get(i) &&
			!b.pushedOut.get(i) &&
			b.outputElements.get(i) == templateTag &&
			!b.outputElementsInForeignContent.get(i) {
			sawOutputTemplate = true
		}
		if b.openElements.get(i) == tableTagIndex {
			return sawOutputTemplate && b.outputElements.get(i) != tableTagIndex
		}
	}
	return false
}
