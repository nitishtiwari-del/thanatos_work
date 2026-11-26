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

// This file holds the tag balancer's foster-parenting of an open table.

// pushOutTable closes in the output, innermost first, the row, row group and
// table that the top of the stack is in, and marks them pushed out, keeping them
// here.
//
// Entries already pushed out, by earlier content beside the same table, are left
// as they are.
func (b *TagBalancer) pushOutTable(topIndex int) {
	reachesTable := false
	for i := topIndex; i >= 0 && tableContextSet.get(b.openElements.get(i)); i-- {
		if b.openElements.get(i) == tableTagIndex {
			reachesTable = true
			break
		}
	}
	if !reachesTable {
		b.closeStackFrom(topIndex, b.openElements.get(topIndex))
		return
	}
	var formPolicy FormPointerPolicy
	policyPushedOutTableAroundRetiredForm := false
	if p, ok := b.underlying.(FormPointerPolicy); ok {
		formPolicy = p
	}
	if formPolicy != nil && formPolicy.HasRetiredFormTextContext() {
		// Unrecognized descendants are forwarded without a balancer stack
		// entry.  End them first so the retired form is again the top logical
		// policy entry; this is the same close they would receive below before
		// the table itself is closed.
		b.closePassthroughsInside(topIndex, true)
		policyPushedOutTableAroundRetiredForm =
			formPolicy.PushOutTableAroundRetiredForm()
	}
	for i := topIndex; i >= 0; i-- {
		elIndex := b.openElements.get(i)
		if !tableContextSet.get(elIndex) {
			break
		}
		if !b.pushedOut.get(i) {
			leaveMappedTemplateOpen := elIndex == tableTagIndex &&
				b.sentToUnderlying.get(i) &&
				b.outputElements.get(i) == templateTag &&
				!b.outputElementsInForeignContent.get(i) &&
				b.hasOutputlessTemplateBelow(i)
			if b.sentToUnderlying.get(i) && !leaveMappedTemplateOpen &&
				!policyPushedOutTableAroundRetiredForm {
				b.closePassthroughsInside(i, true)
				b.underlying.CloseTag(tables.canonNameForIndex(elIndex))
			}
			b.pushedOut.set(i)
			b.pushedMappedTemplateOutputOpen.setAt(i, leaveMappedTemplateOpen)
		}
		if elIndex == tableTagIndex {
			break
		}
	}
}

// returnToPushedOutTable handles a table part, or a table, arriving while a
// table is pushed out, as a browser does: closes the content that was put in
// front of the nearest pushed-out table, pops the pushed-out entries that cannot
// hold the part, even by implying elements between, which for a table is all of
// them, and writes the rest again as a new table for the part to go in.
//
// It does not act across a boundary of table scope, such as a template in the
// pushed-out content: a browser looks for the table within that scope only, so
// the part is handled where it arrived, as it would be with no table pushed out.
func (b *TagBalancer) returnToPushedOutTable(elIndex int) {
	top := b.pushedOut.length() - 1 // The nearest pushed-out entry.
	pushedTable := top
	for pushedTable >= 0 &&
		b.pushedOut.get(pushedTable) &&
		b.openElements.get(pushedTable) != tableTagIndex {
		pushedTable--
	}
	tableWasPushedWithContext := pushedTable >= 0 && pushedTable < top
	tableScope := scopeForEndTag[tableTagIndex]
	for i := b.openElements.length() - 1; i > top; i-- {
		if scopesByElement[b.openElements.get(i)]&tableScope != 0 {
			return
		}
	}
	for i := b.openElements.length() - 1; i > top; i-- {
		b.closePassthroughsInside(i, true)
		b.forgetListOutputContextsFrom(i)
		resumedFromListItemStart := b.resumedFormattingFromListItemStart.get(i)
		unclosed := b.openElements.remove(i)
		b.inputElementSerials.remove(i)
		b.outputElements.remove(i)
		b.resumedFormattingFromListItemStart.clear(i)
		if b.sentToUnderlying.get(i) {
			b.underlying.CloseTag(tables.canonNameForIndex(unclosed))
		}
		b.sentToUnderlying.clear(i)
		b.inputElementsInForeignContent.clear(i)
		b.outputElementsInForeignContent.clear(i)
		b.outputElementsStartForeignContent.clear(i)
		b.formPointerTargets.clear(i)
		b.clearedFormPointerTargets.clear(i)
		b.staleOutputFormPointerTargets.clear(i)
		b.impliedInputTables.clear(i)
		b.outputlessImpliedSelects.clear(i)
		if tables.resumableElement(unclosed) {
			b.queueForResumptionFrom(unclosed, resumedFromListItemStart)
		}
		b.outputTableUnavailable.clear(i)
		b.outputlessTablesWithEmittedParts.clear(i)
		b.pushedMappedTemplateOutputOpen.clear(i)
		b.suppressedMappedForeignSubtrees.clear(i)
	}
	for top >= 0 && b.pushedOut.get(top) {
		if b.canHold(elIndex, b.openElements.get(top), top) {
			break
		}
		b.closePassthroughsInside(top, true)
		if b.isRetiredInputTable(top) || b.pushedMappedTemplateOutputOpen.get(top) {
			b.underlying.CloseTag("table")
		}
		b.detachOutputlessTableWithEmittedParts(top)
		b.forgetListOutputContextsFrom(top)
		b.openElements.remove(top)
		b.inputElementSerials.remove(top)
		b.outputElements.remove(top)
		b.resumedFormattingFromListItemStart.clear(top)
		b.sentToUnderlying.clear(top)
		b.inputElementsInForeignContent.clear(top)
		b.outputElementsInForeignContent.clear(top)
		b.outputElementsStartForeignContent.clear(top)
		b.formPointerTargets.clear(top)
		b.clearedFormPointerTargets.clear(top)
		b.staleOutputFormPointerTargets.clear(top)
		b.pushedOut.clear(top)
		b.impliedInputTables.clear(top)
		b.outputlessImpliedSelects.clear(top)
		b.outputTableUnavailable.clear(top)
		b.pushedMappedTemplateOutputOpen.clear(top)
		b.suppressedMappedForeignSubtrees.clear(top)
		top--
	}
	if top < 0 || !b.pushedOut.get(top) {
		return
	}
	start := top
	for start > 0 && b.pushedOut.get(start-1) {
		start--
	}
	if pushedTable >= 0 &&
		b.outputElements.get(pushedTable) == tableTagIndex &&
		!b.outputTableUnavailable.get(pushedTable) &&
		!b.outputElementsInForeignContent.get(pushedTable) {
		// A browser clears its stack back to the table context before it
		// reprocesses the part, so elements forwarded in front of the table are
		// closed before the table reopens.
		b.closePassthroughsInside(start, true)
	} else {
		// No table reopens in the output, so the elements forwarded in front of
		// the logical table stay open below and now precede its reopened
		// entries.
		for i := b.passthroughDepths.length() - 1; i >= 0 &&
			b.passthroughDepths.get(i) > start; i-- {
			b.passthroughDepths.set(i, start)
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
		runInputForeign[i] = b.inputElementsInForeignContent.get(start + i)
		runFormPointerTarget[i] = b.formPointerTargets.get(start + i)
		runClearedFormPointerTarget[i] = b.clearedFormPointerTargets.get(start + i)
		runStaleOutputFormPointerTarget[i] =
			b.staleOutputFormPointerTargets.get(start + i)
		runImpliedInputTable[i] = b.impliedInputTables.get(start + i)
		runOutputlessTableWithEmittedParts[i] =
			b.outputlessTablesWithEmittedParts.get(start + i)
		runMappedTemplateOutputOpen[i] =
			b.pushedMappedTemplateOutputOpen.get(start + i)
		runSuppressedMappedForeignTemplates[i] =
			b.suppressedMappedForeignSubtrees.get(start + i)
		runOutputElements[i] = b.outputElements.get(start + i)
		runOutputForeign[i] = b.outputElementsInForeignContent.get(start + i)
		runOutputStartsForeign[i] =
			b.outputElementsStartForeignContent.get(start + i)
		runFormattingFromListItemStart[i] =
			b.resumedFormattingFromListItemStart.get(start + i)
		if b.isRetiredInputTable(start + i) {
			b.underlying.CloseTag("table")
		}
		runSerials[i] = b.inputElementSerials.get(start + i)
		b.forgetListOutputContextsFrom(start + i)
		run[i] = b.openElements.remove(start + i)
		b.inputElementSerials.remove(start + i)
		b.outputElements.remove(start + i)
		b.resumedFormattingFromListItemStart.clear(start + i)
		b.sentToUnderlying.clear(start + i)
		b.inputElementsInForeignContent.clear(start + i)
		b.outputElementsInForeignContent.clear(start + i)
		b.outputElementsStartForeignContent.clear(start + i)
		b.formPointerTargets.clear(start + i)
		b.clearedFormPointerTargets.clear(start + i)
		b.staleOutputFormPointerTargets.clear(start + i)
		b.pushedOut.clear(start + i)
		b.impliedInputTables.clear(start + i)
		b.outputlessImpliedSelects.clear(start + i)
		b.outputTableUnavailable.clear(start + i)
		b.outputlessTablesWithEmittedParts.clear(start + i)
		b.pushedMappedTemplateOutputOpen.clear(start + i)
		b.suppressedMappedForeignSubtrees.clear(start + i)
	}
	b.foreignRootPendingTableReturn = ""
	policy := b.pushedOutTablePolicy()
	for i := 0; i < n; i++ {
		mappedTemplateStillOpen := runMappedTemplateOutputOpen[i]
		outputElementIndex := noOutputElement
		if mappedTemplateStillOpen {
			outputElementIndex = runOutputElements[i]
		}
		sent := mappedTemplateStillOpen || b.effectiveNestingDepth() < b.nestingLimit
		if sent && !mappedTemplateStillOpen {
			attrs := newAttrList()
			if run[i] == tableTagIndex && policy != nil {
				policy.OpenReopenedTable(attrs)
				outputElementIndex = b.outputElementIndexForLastOpenTag(run[i])
			} else {
				outputElementIndex = b.openElement(run[i], attrs)
			}
		}
		outputElementIsForeign := runOutputForeign[i]
		if !mappedTemplateStillOpen {
			outputElementIsForeign = sent && b.lastOutputElementUsedForeignContentRules()
		}
		stackIndex := b.openElements.length()
		b.openElements.add(run[i])
		b.inputElementSerials.add(runSerials[i])
		b.outputElements.add(outputElementIndex)
		b.resumedFormattingFromListItemStart.setAt(stackIndex, runFormattingFromListItemStart[i])
		b.sentToUnderlying.setAt(stackIndex, sent)
		b.inputElementsInForeignContent.setAt(stackIndex, runInputForeign[i])
		b.outputElementsInForeignContent.setAt(stackIndex, outputElementIsForeign)
		if mappedTemplateStillOpen {
			b.outputElementsStartForeignContent.setAt(stackIndex, runOutputStartsForeign[i])
		} else {
			b.outputElementsStartForeignContent.setAt(stackIndex,
				sent && outputElementIndex != noOutputElement &&
					b.lastOutputElementStartsForeignContent(
						tables.canonNameForIndex(run[i])))
		}
		b.formPointerTargets.setAt(stackIndex, runFormPointerTarget[i])
		b.clearedFormPointerTargets.setAt(stackIndex, runClearedFormPointerTarget[i])
		b.staleOutputFormPointerTargets.setAt(stackIndex, runStaleOutputFormPointerTarget[i])
		b.impliedInputTables.setAt(stackIndex, runImpliedInputTable[i])
		b.outputlessImpliedSelects.clear(stackIndex)
		b.pushedMappedTemplateOutputOpen.clear(stackIndex)
		b.suppressedMappedForeignSubtrees.setAt(stackIndex,
			runSuppressedMappedForeignTemplates[i])
		if !mappedTemplateStillOpen &&
			policy != nil &&
			run[i] == tableTagIndex &&
			outputElementIndex != tableTagIndex &&
			(!runImpliedInputTable[i] ||
				tableWasPushedWithContext ||
				policy.ReopenedTableWasRenamed()) {
			b.outputTableUnavailable.set(stackIndex)
		}
		b.outputlessTablesWithEmittedParts.setAt(stackIndex,
			runOutputlessTableWithEmittedParts[i])
	}
}
