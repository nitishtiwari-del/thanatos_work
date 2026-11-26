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

// This file holds the tag balancer's bookkeeping for tables whose output is
// missing or hidden.

// recordEmittedPartForOutputlessTable records a part emitted into an outputless
// logical table in scope.
func (b *TagBalancer) recordEmittedPartForOutputlessTable(
	stackIndex int, outputElementIndex int, outputIsForeign bool) {
	if outputElementIndex == noOutputElement ||
		outputIsForeign || !tableParts.get(outputElementIndex) {
		return
	}
	tableScope := scopeForEndTag[tableTagIndex]
	for i := stackIndex - 1; i >= 0; i-- {
		openElement := b.openElements.get(i)
		if openElement == tableTagIndex {
			if b.outputElements.get(i) != tableTagIndex ||
				b.outputTableUnavailable.get(i) {
				b.outputlessTablesWithEmittedParts.set(i)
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
//
// A later table part exits the caption in the output parser, so formatting
// opened after the nested table cannot remain around that part.
func (b *TagBalancer) hasNestedOutputlessTableInCaptionWithEmittedParts() bool {
	if b.outputlessTablesWithEmittedParts.isEmpty() {
		return false
	}
	innerTable := -1
	for i := b.openElements.length() - 1; i >= 0; i-- {
		openElement := b.openElements.get(i)
		if openElement == tableTagIndex {
			if !b.outputlessTablesWithEmittedParts.get(i) {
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
		openElement := b.openElements.get(i)
		if openElement == captionTag &&
			b.sentToUnderlying.get(i) &&
			!b.pushedOut.get(i) &&
			b.outputElements.get(i) == captionTag &&
			!b.outputElementsInForeignContent.get(i) {
			sawOutputCaption = true
		}
		if openElement == tableTagIndex {
			return sawOutputCaption && b.outputlessTablesWithEmittedParts.get(i)
		}
		if openElement == templateTag {
			return false
		}
	}
	return false
}

// hasPushedOutputlessTableWithEmittedParts reports whether a marked outputless
// table is pushed out in table scope.
func (b *TagBalancer) hasPushedOutputlessTableWithEmittedParts() bool {
	if b.outputlessTablesWithEmittedParts.isEmpty() {
		return false
	}
	tableScope := scopeForEndTag[tableTagIndex]
	for i := b.openElements.length() - 1; i >= 0; i-- {
		openElement := b.openElements.get(i)
		if openElement == tableTagIndex {
			return b.pushedOut.get(i) && b.outputlessTablesWithEmittedParts.get(i)
		}
		if scopesByElement[openElement]&tableScope != 0 {
			return false
		}
	}
	return false
}

// hasOutputlessTableWithEmittedPartsInScope reports whether the nearest logical
// table emitted parts but no table element.
func (b *TagBalancer) hasOutputlessTableWithEmittedPartsInScope() bool {
	if b.outputlessTablesWithEmittedParts.isEmpty() {
		return false
	}
	for i := b.openElements.length() - 1; i >= 0; i-- {
		openElement := b.openElements.get(i)
		if openElement == tableTagIndex {
			return b.outputElements.get(i) != tableTagIndex &&
				b.outputlessTablesWithEmittedParts.get(i)
		}
		if openElement == templateTag {
			return false
		}
	}
	return false
}

// textIsInLoneHtmlForeignObjectPassthrough reports whether text is in the only
// HTML foreignObject passthrough.
func (b *TagBalancer) textIsInLoneHtmlForeignObjectPassthrough(logicalContainer int) bool {
	p, ok := b.underlying.(OpenTagOutputPolicy)
	if !ok {
		return false
	}
	name := p.OutputContainerElementName()
	return name == "foreignObject" &&
		b.outputForeignContentRootName() == "" &&
		len(b.passthroughNames) == 1 &&
		b.passthroughNames[0] == "foreignObject" &&
		b.passthroughDepths.get(0) == logicalContainer+1
}

// tableContextMaskedForText returns output table context hidden by logical
// entries that emitted no node, or -1.
func (b *TagBalancer) tableContextMaskedForText() int {
	p, ok := b.underlying.(OpenTagOutputPolicy)
	if !ok {
		return -1
	}
	name := p.OutputContainerElementName()
	if name == "" {
		return -1
	}
	actualOutputContainer := tables.indexForName(canonicalElementName(name))
	sawOutputlessEntry := false
	for i := b.containerIndex(); i >= 0; i-- {
		if !b.sentToUnderlying.get(i) || b.pushedOut.get(i) {
			continue
		}
		outputElement := b.outputElements.get(i)
		if outputElement == noOutputElement {
			sawOutputlessEntry = true
			continue
		}
		if sawOutputlessEntry &&
			outputElement == actualOutputContainer &&
			tableContextSet.get(b.openElements.get(i)) &&
			tableContextSet.get(outputElement) {
			return i
		}
		return -1
	}
	return -1
}

// hasNestedUnavailableTableAboveEmittedOutputlessTable reports whether a nested
// missing table hides parts emitted for an outer one.
func (b *TagBalancer) hasNestedUnavailableTableAboveEmittedOutputlessTable() bool {
	if b.outputlessTablesWithEmittedParts.isEmpty() {
		return false
	}
	sawUnavailableTable := false
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if b.openElements.get(i) != tableTagIndex {
			continue
		}
		if sawUnavailableTable &&
			b.impliedInputTables.get(i) &&
			b.outputElements.get(i) == noOutputElement &&
			b.outputlessTablesWithEmittedParts.get(i) {
			return true
		}
		if b.outputTableUnavailable.get(i) &&
			!b.impliedInputTables.get(i) &&
			b.outputElements.get(i) == noOutputElement {
			sawUnavailableTable = true
		}
	}
	return false
}

// outputAllowsImplicitTableReturn reports whether no output scope boundary
// separates a detached implied table.
func (b *TagBalancer) outputAllowsImplicitTableReturn() bool {
	if b.isOutputInForeignContent() {
		return false
	}
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if !b.sentToUnderlying.get(i) || b.pushedOut.get(i) {
			continue
		}
		outputElement := b.outputElements.get(i)
		if b.outputElementsInForeignContent.get(i) ||
			outputElement == templateTag ||
			(outputElement != noOutputElement &&
				(hasSpecialTextMode(outputElement) ||
					tables.canonNameForIndex(outputElement) == "noscript")) {
			return false
		}
	}
	return true
}

// markOutputlessTablePartsMayBeOpen starts persistent state without making it
// visible recursively.
func (b *TagBalancer) markOutputlessTablePartsMayBeOpen() {
	if !b.outputlessTablePartsMayBeOpen {
		b.outputlessTablePartsMayBeOpen = true
		b.outputlessTablePartsOpenedAtEvent = b.openTagEvent
	}
}

// detachOutputlessTableWithEmittedParts carries an unclosed browser-implied table
// beyond its logical table.
func (b *TagBalancer) detachOutputlessTableWithEmittedParts(stackIndex int) {
	if b.openElements.get(stackIndex) == tableTagIndex &&
		b.outputlessTablesWithEmittedParts.get(stackIndex) {
		b.markOutputlessTablePartsMayBeOpen()
	}
	b.outputlessTablesWithEmittedParts.clear(stackIndex)
}

// retireFormattingAboveImplicitOutputTable retires formatting fostered beside an
// output-only implied table.
func (b *TagBalancer) retireFormattingAboveImplicitOutputTable() bool {
	formatting := -1
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if b.openElements.get(i) == tableTagIndex {
			return false
		}
		if tables.resumableElement(b.openElements.get(i)) {
			formatting = i
			break
		}
	}
	if formatting < 0 {
		return false
	}
	formattingElement := b.openElements.get(formatting)
	resumedFromListItemStart := b.resumedFormattingFromListItemStart.get(formatting)
	b.closeStackFrom(formatting, formattingElement)
	b.queueForResumptionFrom(formattingElement, resumedFromListItemStart)
	return true
}

// pushedTableRequiresSelectEscape reports whether a hidden select wrapper must
// not block return to a real table.
func (b *TagBalancer) pushedTableRequiresSelectEscape() bool {
	for i := b.pushedOut.nextSetBit(0); i >= 0; i = b.pushedOut.nextSetBit(i + 1) {
		if b.openElements.get(i) == tableTagIndex &&
			(!b.impliedInputTables.get(i) ||
				b.outputElements.get(i) != noOutputElement) {
			return true
		}
	}
	return false
}
