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

// This file holds the tag balancer's containment queries.

// returnToTableContext returns a table part to the nearest table in table scope
// before implying wrappers.  A row inside a cell's div ends the cell and row; it
// does not start a second table in the div.  A template starts a separate
// context.
//
// It returns false if the nearest logical table was not emitted as a table, in
// which case the caller preserves the older implied-element path.
func (b *TagBalancer) returnToTableContext(elIndex int) bool {
	table := -1
	tableScope := scopeForEndTag[tableTagIndex]
	for i := b.openElements.length() - 1; i >= 0; i-- {
		openElementIndex := b.openElements.get(i)
		if openElementIndex == tableTagIndex {
			// A table that policy dropped or renamed does not establish table
			// context in the output.  Keep the older implied-table path for its
			// parts so the output does not acquire bare adjacent row groups.
			if b.outputElements.get(i) != tableTagIndex &&
				(b.outputElements.get(i) != colTagIndex ||
					b.outputElementsInForeignContent.get(i)) {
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
	for i := b.openElements.length() - 1; i > table; i-- {
		if b.canHold(elIndex, b.openElements.get(i), i) {
			break
		}
		unclosed := b.openElements.get(i)
		sendClose := b.shouldSendClose(i)
		b.closePassthroughsInside(i, true)
		b.forgetListOutputContextsFrom(i)
		b.openElements.remove(i)
		b.inputElementSerials.remove(i)
		b.outputElements.remove(i)
		b.resumedFormattingFromListItemStart.clear(i)
		if sendClose {
			b.underlying.CloseTag(tables.canonNameForIndex(unclosed))
		}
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
	return true
}

// endsAnOpenLink reports whether a link is open, no further down than
// lowerBound, that a browser ends before opening this one.
func (b *TagBalancer) endsAnOpenLink(elIndex int, lowerBound int) bool {
	return elIndex == aTag && b.hasOpenLinkInFormattingScope(lowerBound)
}

// startAfter returns the position in an implied path after the container itself,
// if the path runs through it, else the start of the path.
func startAfter(implied []int, top int) int {
	for i := 0; i < len(implied); i++ {
		if implied[i] == top {
			return i + 1
		}
	}
	return 0
}

// listItemToCloseForStart returns the open list item that a browser closes for a
// list item start tag, or -1 for none: the walk down the stack stops at the
// first barrier, and at the foreign root below which content is judged as in a
// fresh body.
//
// The item a select keeps for content it cannot hold is none of the input's, and
// the select below it is a barrier anyway.
func (b *TagBalancer) listItemToCloseForStart(foreignRootBoundary int) int {
	floor := maxInt(0, foreignRootBoundary)
	for i := b.openElements.length() - 1; i >= floor; i-- {
		if b.inputElementsInForeignContent.get(i) ||
			b.outputElementsInForeignContent.get(i) {
			// Neither parser is under HTML rules here.
			return -1
		}
		openElement := b.openElements.get(i)
		hasListItem := true
		if p, ok := b.underlying.(OpenTagOutputPolicy); ok {
			hasListItem = p.HasOpenHtmlOutputListItem()
		}
		if openElement == liTagIndex &&
			!b.isNeverSentImpliedListItem(i) &&
			b.shouldSendClose(i) &&
			b.outputElements.get(i) == liTagIndex &&
			!b.outputElementsInForeignContent.get(i) &&
			hasListItem {
			return i
		}
		// An element with no output, one the policy dropped or one this receiver
		// implied, and a table already closed in the output to put content in
		// front of it, bound nothing a browser reading that output can see, so
		// they bound nothing here: leaving them barriers made a first pass keep
		// an item that the second pass closed.
		if b.outputElements.get(i) == noOutputElement || b.pushedOut.get(i) {
			// A select that the policy drops, and the option or optgroup it implies
			// around content, still determine which list item the balancer
			// writes.  Crossing one here makes a first pass nest an item and the
			// next pass close it after the dropped wrapper is no longer present
			// (#494, #502).
			if b.outputElements.get(i) == noOutputElement &&
				(openElement == selectTag || openElement == optionTag ||
					openElement == optgroupTag) {
				return -1
			}
			continue
		}
		// The emitted element is what bounds the walk, not the name the input
		// wrote: a policy that renames a barrier to something else leaves no
		// barrier in the output to find.
		if listItemStartBarriers.get(b.outputElements.get(i)) {
			return -1
		}
	}
	return -1
}

// isInsideItemOpenedAfterListItemStart reports whether the current stack is
// inside the sibling opened by this rule.
func (b *TagBalancer) isInsideItemOpenedAfterListItemStart() bool {
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if b.openElements.get(i) == liTagIndex &&
			b.resumedFormattingFromListItemStart.get(i) {
			return true
		}
	}
	return false
}

// listItemStartPoppedForwardedForeignRoot reports whether this start just broke
// out of a forwarded output foreign root.
func (b *TagBalancer) listItemStartPoppedForwardedForeignRoot() bool {
	for i := b.passthroughForeignRoots.length() - 1; i >= 0; i-- {
		root := b.passthroughForeignRoots.get(i)
		if b.passthroughOutputForeign.get(root) &&
			!b.foreignContent.isNodeOpen(b.passthroughSerials.get(root)) {
			return true
		}
	}
	return false
}

// needsFosterParenting reports whether a browser would foster-parent this token
// out of an open table.
func (b *TagBalancer) needsFosterParenting(elIndex int, foreignRootBoundary int) bool {
	if !isFosterParented(elIndex) ||
		b.endsAnOpenLink(elIndex, foreignRootBoundary) {
		return false
	}
	tableIndex := b.containerIndex()
	return tableIndex >= 0 &&
		tableContextSet.get(b.openElements.get(tableIndex)) &&
		!b.canHold(elIndex, b.openElements.get(tableIndex), tableIndex)
}

// foreignRootArrivesInTableMode reports whether an SVG or MathML root arriving
// under HTML rules is in a table insertion mode: directly in a table, row group,
// row or column group, where a browser foster-parents it in front of the table.
func (b *TagBalancer) foreignRootArrivesInTableMode() bool {
	container := b.containerIndex()
	if container < 0 {
		return false
	}
	top := b.openElements.get(container)
	return tableContextSet.get(top) || top == colgroupTag
}

// isFosterParented reports whether a browser puts content of this kind that
// arrives inside a table, outside a cell or caption, in front of the table
// rather than in it: text, and any element that is not one of a table's own
// parts.
//
// What a table may hold directly, such as a script or a form, never reaches
// this: the containment tables say the table can contain it.
func isFosterParented(elIndex int) bool {
	return elIndex == textNode || !tableParts.get(elIndex)
}

// containerHasSpecialTextMode reports whether the entry content goes into is read
// as raw text by the lexer.
func (b *TagBalancer) containerHasSpecialTextMode() bool {
	container := b.containerIndex()
	return container >= 0 && hasSpecialTextMode(b.openElements.get(container))
}

// contentGoesIntoRawTextElement reports whether content arriving now goes into
// an element whose content this lexer reads as raw text, counting one forwarded
// under a name this receiver does not recognize, such as the SVG-cased
// textArea, which has no entry on the stack.
func (b *TagBalancer) contentGoesIntoRawTextElement() bool {
	// Every forwarded element still open contains what arrives now, so one
	// anywhere above it decides, not only the innermost.  Keep a count as starts
	// and ends arrive: scanning here makes a long run of forwarded elements
	// followed by list items quadratic.
	return b.passthroughSpecialTextModeDepth != 0 || b.containerHasSpecialTextMode()
}

// containerIndex returns the stack index of the element that content arriving now
// goes into: the top, unless a pushed-out table is at the top, in which case the
// content goes beside the table, so the element that contains the table is the
// one that contains the content.
func (b *TagBalancer) containerIndex() int {
	i := b.openElements.length()
	retiredOutputlessSuffix := b.hasRetiredOutputlessTableSuffix()
	for i--; i >= 0 &&
		(b.pushedOut.get(i) ||
			(retiredOutputlessSuffix &&
				b.outputElements.get(i) == noOutputElement)); i-- {
		// Skip a table closed in the output but still open here, and logical
		// descendants whose output was retired with such a table.
	}
	return i
}

// hasRetiredOutputlessTableSuffix reports whether the top suffix exists only
// logically above a retired table.
func (b *TagBalancer) hasRetiredOutputlessTableSuffix() bool {
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if b.openElements.get(i) == tableTagIndex &&
			b.pushedOut.get(i) &&
			b.outputTableUnavailable.get(i) {
			return true
		}
		if b.pushedOut.get(i) {
			continue
		}
		if b.outputElements.get(i) != noOutputElement {
			return false
		}
	}
	return false
}

// canHold reports whether container can hold elIndex, with elements implied
// between them where it needs them.
//
// The implied path has to run through the container: one that does not is a
// fresh table, or list, to open inside it rather than a way into the one that is
// already open.
func (b *TagBalancer) canHold(elIndex int, container int, containerIndexOnStack int) bool {
	if containerIndexOnStack >= 0 && containerIndexOnStack < b.openElements.length() {
		container = b.effectiveContainer(elIndex, containerIndexOnStack)
	}
	// A col goes directly in a table's implicit colgroup.  The canned implied
	// path omits the table itself, unlike the other paths handled below.
	if container == tableTagIndex && elIndex == colTagIndex {
		return true
	}
	implied := tables.impliedElementsFor(container, elIndex)
	for i := 0; i < len(implied); i++ {
		if implied[i] == container {
			return i+1 < len(implied) ||
				b.canContain(elIndex, container, containerIndexOnStack)
		}
	}
	return len(implied) == 0 &&
		b.canContain(elIndex, container, containerIndexOnStack)
}
