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

// This file holds the tag balancer's table and stack bookkeeping methods.

// shouldSuppressUnalignedOutputStart reports whether a policy rename lacks
// enough input structure to balance safely.
func (b *TagBalancer) shouldSuppressUnalignedOutputStart(
	inputElementName, outputElementName string, tableContext int,
	policy FormPointerPolicy) bool {
	if inputElementName == canonicalElementName(outputElementName) ||
		b.pushedOutTablePolicy() == nil {
		return false
	}
	outputElement := tables.indexForName(canonicalElementName(outputElementName))
	tableOrListStructure := tableParts.get(outputElement) ||
		outputElement == liTagIndex || outputElement == optionTag
	if tableContext == -1 && b.pushedOut.isEmpty() &&
		!(b.hasOpenHtmlOutputTemplate() && tableOrListStructure) {
		return false
	}
	if inputElementName == "table" && isForeignContentRoot(outputElementName) {
		// SVG and MathML use their own insertion rules, so table-part local
		// names can remain children of the mapped root without table recovery.
		return false
	}
	if hasSpecialTextMode(outputElement) {
		return true
	}
	if outputElementName == "form" {
		return tableContext != -1 && policy.PreparedFormStartWillEmitAsHtml()
	}
	return tableOrListStructure ||
		outputElement == selectTag ||
		outputElement == templateTag ||
		isForeignContentRoot(outputElementName)
}

// outputTableContextForStart returns the nearest represented or policy-only
// HTML table insertion context.
func (b *TagBalancer) outputTableContextForStart() int {
	if b.policyOnlyTableMayBeOpen {
		policyContext := b.policyOnlyFormTableContext()
		if policyContext != -1 {
			return policyContext
		}
	}
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if !b.sentToUnderlying.get(i) ||
			b.pushedOut.get(i) ||
			b.outputElementsInForeignContent.get(i) {
			continue
		}
		outputElement := b.outputElements.get(i)
		if outputElement == noOutputElement {
			continue
		}
		if tableFormScopeBoundaries.get(outputElement) {
			return -1
		}
		if outputElement == tableTagIndex {
			return i
		}
	}
	return b.policyOnlyFormTableContext()
}

// preparePolicyStartInOutputTable prepares one policy result and balances the
// output table around it.
func (b *TagBalancer) preparePolicyStartInOutputTable(inputElementName string, attrs *AttrList) bool {
	if b.preparingPreparedPolicyStart {
		return false
	}
	policy, ok := b.underlying.(FormPointerPolicy)
	if !ok {
		return false
	}
	preparedOutputName := policy.PrepareForStartTag(inputElementName, attrs)
	if preparedOutputName == "" {
		return false
	}
	outputTableContext := b.outputTableContextForStart()
	if outputTableContext == -1 {
		return false
	}
	if inputElementName != "form" && preparedOutputName == "form" &&
		b.pushedOutTablePolicy() != nil && policy.PreparedFormStartWillEmitAsHtml() {
		// The output parser would insert this mapped form in table mode and pop
		// it immediately, while the input element may remain open.  Keep the
		// logical input entry but suppress the unstable mapped start.
		return true
	}
	if b.outputStartNeedsTablePreparation(inputElementName, preparedOutputName, outputTableContext) {
		b.prepareForOutputStart(preparedOutputName, attrs, outputTableContext)
	}
	return false
}

// outputStartNeedsTablePreparation reports whether input balancing alone cannot
// place this output start safely.
func (b *TagBalancer) outputStartNeedsTablePreparation(
	inputElementName, outputElementName string, tableContext int) bool {
	return inputElementName != canonicalElementName(outputElementName) ||
		tableContext < 0 ||
		tableContext >= b.openElements.length() ||
		b.openElements.get(tableContext) != b.outputElements.get(tableContext) ||
		!b.outputSuffixMatchesInput(tableContext)
}

// prepareForOutputStart balances a table before a prepared output tag that
// cannot stay in it.
func (b *TagBalancer) prepareForOutputStart(outputElementName string, attrs *AttrList, tableContext int) {
	if b.outputStartTagUsesForeignContentRules(outputElementName, attrs) {
		return
	}
	outputElement := tables.indexForName(canonicalElementName(outputElementName))
	if outputElement != tableTagIndex && tables.canContain(tableTagIndex, outputElement) {
		return
	}
	b.retireOutputTableForFosteredContent(tableContext)
}

// retireOutputTableForFosteredContent closes an output table before content
// its insertion mode fosters out.
func (b *TagBalancer) retireOutputTableForFosteredContent(tableContext int) {
	if tableContext == policyOnlyTableContext {
		b.underlying.(FormPointerPolicy).RetireOutputTableForForm(false)
		return
	}
	if tableContext < 0 || tableContext >= b.openElements.length() {
		return
	}
	if b.openElements.get(tableContext) != tableTagIndex {
		b.retireMappedOutputTable(tableContext)
		return
	}
	if b.outputSuffixMatchesInput(tableContext) {
		top := tableContext
		for i := tableContext + 1; i < b.openElements.length(); i++ {
			if b.sentToUnderlying.get(i) &&
				!b.pushedOut.get(i) &&
				!b.outputElementsInForeignContent.get(i) &&
				tableContextSet.get(b.outputElements.get(i)) {
				top = i
			}
		}
		b.pushOutTable(top)
		return
	}
	if p, ok := b.underlying.(FormPointerPolicy); ok && p.RetireOutputTableForForm(true) {
		b.markRetiredTableDescendants(tableContext)
		b.pushedOut.set(tableContext)
		b.outputTableUnavailable.set(tableContext)
	}
}

// stackForeignFormWithoutOutput keeps an input foreign form from closing an
// older HTML form on its end.
func (b *TagBalancer) stackForeignFormWithoutOutput(serial int) {
	stackIndex := b.openElements.length()
	b.openElements.add(formTag)
	b.inputElementSerials.add(serial)
	b.outputElements.add(noOutputElement)
	b.resumedFormattingFromListItemStart.clear(stackIndex)
	b.outputlessTablesWithEmittedParts.clear(stackIndex)
	b.pushedMappedTemplateOutputOpen.clear(stackIndex)
	b.suppressedMappedForeignSubtrees.clear(stackIndex)
	b.sentToUnderlying.clear(stackIndex)
	b.inputElementsInForeignContent.set(stackIndex)
	b.outputElementsInForeignContent.clear(stackIndex)
	b.outputElementsStartForeignContent.clear(stackIndex)
	b.formPointerTargets.clear(stackIndex)
	b.clearedFormPointerTargets.clear(stackIndex)
	b.staleOutputFormPointerTargets.clear(stackIndex)
	b.pushedOut.clear(stackIndex)
	b.impliedInputTables.clear(stackIndex)
	b.outputlessImpliedSelects.clear(stackIndex)
	b.outputTableUnavailable.clear(stackIndex)
}

// stackElementWithoutOutput keeps a deliberately suppressed start available for
// its matching end.
func (b *TagBalancer) stackElementWithoutOutput(element int, inputUsesForeignContentRules bool, serial int) {
	stackIndex := b.openElements.length()
	b.openElements.add(element)
	b.inputElementSerials.add(serial)
	b.outputElements.add(noOutputElement)
	b.resumedFormattingFromListItemStart.clear(stackIndex)
	b.sentToUnderlying.set(stackIndex)
	b.inputElementsInForeignContent.setAt(stackIndex, inputUsesForeignContentRules)
	b.outputElementsInForeignContent.clear(stackIndex)
	b.outputElementsStartForeignContent.clear(stackIndex)
	b.formPointerTargets.clear(stackIndex)
	b.clearedFormPointerTargets.clear(stackIndex)
	b.staleOutputFormPointerTargets.clear(stackIndex)
	b.pushedOut.clear(stackIndex)
	b.impliedInputTables.clear(stackIndex)
	b.outputlessImpliedSelects.clear(stackIndex)
	b.outputTableUnavailable.clear(stackIndex)
	b.outputlessTablesWithEmittedParts.clear(stackIndex)
	b.pushedMappedTemplateOutputOpen.clear(stackIndex)
	b.suppressedMappedForeignSubtrees.clear(stackIndex)
}

// discardStackSuffix removes shadow entries whose policy-stack counterparts
// already closed.
func (b *TagBalancer) discardStackSuffix(fromIndex int) {
	b.forgetListOutputContextsFrom(fromIndex)
	for i := b.openElements.length() - 1; i >= fromIndex; i-- {
		b.closePassthroughsInside(i, false)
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
}

// forgetListOutputContextsFrom forgets list-output markers at or above a stack
// suffix being changed.
func (b *TagBalancer) forgetListOutputContextsFrom(fromIndex int) {
	if fromIndex <= b.outputlessImpliedListAfterEmittedItem {
		b.outputlessImpliedListAfterEmittedItem = -1
	}
	if fromIndex <= b.outputListItemAfterClosedSelect {
		b.outputListItemAfterClosedSelect = -1
	}
}

// suppressedMappedForeignTableIndex returns the table whose policy-produced
// foreign select suppresses its contents.
func (b *TagBalancer) suppressedMappedForeignTableIndex() int {
	// Asked on every event, and the scan can only find a marked table.
	if b.suppressedMappedForeignSubtrees.isEmpty() {
		return -1
	}
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if b.openElements.get(i) == tableTagIndex &&
			b.suppressedMappedForeignSubtrees.get(i) {
			return i
		}
	}
	return -1
}

// hasOpenTableAbove reports whether a tracked descendant table should consume
// the next table end.
func (b *TagBalancer) hasOpenTableAbove(stackIndex int) bool {
	for i := b.openElements.length() - 1; i > stackIndex; i-- {
		if b.openElements.get(i) == tableTagIndex {
			return true
		}
	}
	return false
}

// resetMappedForeignTableSuppressionIfPolicyEnded removes logical state left
// after an ancestor end closed the policy's suppressed select before the input
// table itself ended.
func (b *TagBalancer) resetMappedForeignTableSuppressionIfPolicyEnded() {
	tableIndex := b.suppressedMappedForeignTableIndex()
	if tableIndex >= 0 {
		policy := b.pushedOutTablePolicy()
		if policy != nil && policy.IsSuppressingOutputAndContent() {
			return
		}
		b.discardStackSuffix(tableIndex)
	} else if b.suppressedMappedForeignTableResumeDepth < 0 {
		return
	}
	if b.suppressedMappedForeignTableResumeDepth >= 0 {
		for b.toResumeInReverse.length() > b.suppressedMappedForeignTableResumeDepth {
			b.toResumeInReverse.removeLast()
			b.resumeOnlyOutsideRawText.removeLast()
		}
	}
	b.droppedSuppressedTableDepth = 0
	b.droppedSuppressedOptionDepth = 0
	b.droppedSuppressedOptionOwnsPolicyEntry = false
	b.droppedSuppressedOptionStackDepth = -1
	b.droppedSuppressedOptionPassthroughDepth = -1
	b.droppedSuppressedOptionResumeDepth = -1
	b.suppressedMappedForeignTableResumeDepth = -1
}

// resetDroppedSuppressedTableIfPolicyEnded clears a dropped-table shadow when
// its suppression owner has ended.
func (b *TagBalancer) resetDroppedSuppressedTableIfPolicyEnded() {
	if b.droppedSuppressedTableDepth != 0 &&
		b.suppressedMappedForeignTableIndex() < 0 {
		b.droppedSuppressedTableDepth = 0
	}
}

// resetDroppedSuppressedOption retires logical and formatting state from a
// policy-suppressed option.
func (b *TagBalancer) resetDroppedSuppressedOption() {
	if b.droppedSuppressedOptionOwnsPolicyEntry && b.droppedSuppressedOptionStackDepth >= 0 {
		b.discardStackSuffix(b.droppedSuppressedOptionStackDepth)
		b.popPassthroughsForwardedSince(b.droppedSuppressedOptionPassthroughDepth)
	}
	if b.droppedSuppressedOptionResumeDepth >= 0 {
		for b.toResumeInReverse.length() > b.droppedSuppressedOptionResumeDepth {
			b.toResumeInReverse.removeLast()
			b.resumeOnlyOutsideRawText.removeLast()
		}
	}
	b.droppedSuppressedOptionDepth = 0
	b.droppedSuppressedOptionOwnsPolicyEntry = false
	b.droppedSuppressedOptionStackDepth = -1
	b.droppedSuppressedOptionPassthroughDepth = -1
	b.droppedSuppressedOptionResumeDepth = -1
}

// resetDroppedSuppressedOptionIfPolicyEnded retires a virtual option after the
// policy has already closed it.
func (b *TagBalancer) resetDroppedSuppressedOptionIfPolicyEnded() {
	if b.droppedSuppressedOptionDepth == 0 {
		return
	}
	policy := b.pushedOutTablePolicy()
	if policy == nil || !policy.IsSuppressingOutputAndContent() {
		b.resetDroppedSuppressedOption()
	}
}

// hasTrackedOptionAtOrAbove reports whether a normal stacked option is inside
// the untracked option run.
func (b *TagBalancer) hasTrackedOptionAtOrAbove(stackIndex int) bool {
	if stackIndex < 0 {
		return false
	}
	for i := b.openElements.length() - 1; i >= stackIndex; i-- {
		if b.openElements.get(i) == optionTag {
			return true
		}
	}
	return false
}

// formStartTagTableContext reports whether an HTML form start is handled by the
// special in-table rule, as the stack index of the table in question, or one of
// the special context constants, or -1.
func (b *TagBalancer) formStartTagTableContext(
	inputUsesForeignContentRules bool, outputUsesForeignContentRules bool) int {
	if inputUsesForeignContentRules && outputUsesForeignContentRules {
		return -1
	}
	for i := b.openElements.length() - 1; i >= 0; i-- {
		inputElement := b.openElements.get(i)
		outputElement := b.outputElements.get(i)
		if b.outputTableUnavailable.get(i) {
			return -1
		}
		if inputElement == tableTagIndex {
			if b.pushedOut.get(i) {
				policyContext := b.policyOnlyFormTableContext()
				if policyContext != -1 {
					return policyContext
				}
				if b.outputForeignContentRootName() != "" {
					return -1
				}
				if b.impliedInputTables.get(i) {
					return -1
				}
				return inputOnlyTableContext
			}
			// A table that policy dropped or renamed cannot put the sanitized
			// output in a table insertion mode.  Following that output context
			// keeps a second sanitization from changing the form's extent.
			if outputElement == tableTagIndex && !b.outputElementsInForeignContent.get(i) {
				return i
			}
			return -1
		}
		if outputElement != noOutputElement &&
			tableFormScopeBoundaries.get(outputElement) {
			return b.policyOnlyFormTableContext()
		}
		if outputElement == tableTagIndex && !b.outputElementsInForeignContent.get(i) {
			return i
		}
	}
	return b.policyOnlyFormTableContext()
}

// policyOnlyFormTableContext returns table context known only to the policy's
// more complete output stack.
func (b *TagBalancer) policyOnlyFormTableContext() int {
	if p, ok := b.underlying.(FormPointerPolicy); ok && p.FormStartTagUsesTableRules() {
		return policyOnlyTableContext
	}
	return -1
}

// retireOutputTableForForm retires a mapped table represented on either
// available output stack.
func (b *TagBalancer) retireOutputTableForForm(tableContext int) {
	switch {
	case tableContext == inputOnlyTableContext:
		return
	case tableContext == policyOnlyTableContext:
		b.underlying.(FormPointerPolicy).RetireOutputTableForForm(false)
	case tableContext >= 0 && b.openElements.get(tableContext) == tableTagIndex:
		p, ok := b.underlying.(FormPointerPolicy)
		if tableContext+1 < b.openElements.length() &&
			b.sentToUnderlying.get(tableContext) &&
			!b.pushedOut.get(tableContext) &&
			b.outputElements.get(tableContext) == tableTagIndex &&
			!b.outputElementsInForeignContent.get(tableContext) &&
			b.outputSuffixChangesTableInsertionMode(tableContext) &&
			ok && p.RetireOutputTableForForm(true) {
			// A dropped or renamed template can leave the logical input context
			// above a physical output table.  Content after an output-ignored
			// form would be foster-parented from that table even though the
			// logical template contains it, so close the table now as the text
			// path would if the dropped boundary were absent.  A dropped row
			// group or row is no such boundary: the output parser implies it
			// again, the form is inserted in the row and popped, and the table
			// stays open for the cells that follow.
			b.markRetiredTableDescendants(tableContext)
			b.pushedOut.set(tableContext)
			b.outputTableUnavailable.set(tableContext)
		}
	default:
		b.retireMappedOutputTable(tableContext)
	}
}

// outputSuffixMatchesInput reports whether the output suffix represents the same
// parser contexts as the input.
func (b *TagBalancer) outputSuffixMatchesInput(tableContext int) bool {
	for i := tableContext + 1; i < b.openElements.length(); i++ {
		if !b.sentToUnderlying.get(i) ||
			b.pushedOut.get(i) ||
			b.outputElements.get(i) != b.openElements.get(i) ||
			b.outputElementsInForeignContent.get(i) !=
				b.inputElementsInForeignContent.get(i) {
			return false
		}
	}
	return true
}

// outputSuffixChangesTableInsertionMode reports whether the output between this
// table and the current position parses in a different table insertion mode
// than the input did.
//
// A tbody or tr the policy dropped does not change it: those are exactly what
// the output parser implies again for the row or cell that follows.  A dropped
// thead or tfoot does, since the parser implies a tbody in its place and a
// policy that keeps tbody then emits one on the next pass.  Anything else
// missing or renamed, such as a dropped template, does too.
func (b *TagBalancer) outputSuffixChangesTableInsertionMode(tableContext int) bool {
	for i := tableContext + 1; i < b.openElements.length(); i++ {
		inputElement := b.openElements.get(i)
		if b.outputElements.get(i) == noOutputElement &&
			!b.pushedOut.get(i) &&
			(inputElement == tbodyTag || inputElement == trTag) {
			continue
		}
		if !b.sentToUnderlying.get(i) ||
			b.pushedOut.get(i) ||
			b.outputElements.get(i) != inputElement ||
			b.outputElementsInForeignContent.get(i) !=
				b.inputElementsInForeignContent.get(i) {
			return true
		}
	}
	return false
}

// markRetiredTableDescendants mirrors descendants that the policy retained
// without output elements.
func (b *TagBalancer) markRetiredTableDescendants(tableContext int) {
	for i := tableContext + 1; i < b.openElements.length(); i++ {
		b.outputElements.set(i, noOutputElement)
		b.outputElementsInForeignContent.clear(i)
		b.outputElementsStartForeignContent.clear(i)
		b.clearedFormPointerTargets.clear(i)
		b.staleOutputFormPointerTargets.clear(i)
		b.pushedMappedTemplateOutputOpen.clear(i)
	}
}

// shouldSendClose reports whether the receiver below still has a logical entry
// to close.
func (b *TagBalancer) shouldSendClose(stackIndex int) bool {
	return b.sentToUnderlying.get(stackIndex) &&
		(!b.pushedOut.get(stackIndex) ||
			b.isRetiredInputTable(stackIndex) ||
			b.pushedMappedTemplateOutputOpen.get(stackIndex))
}

// isRetiredInputTable reports whether a pushed table was retained as an
// outputless policy-stack entry.
func (b *TagBalancer) isRetiredInputTable(stackIndex int) bool {
	return b.pushedOut.get(stackIndex) &&
		b.outputTableUnavailable.get(stackIndex) &&
		b.openElements.get(stackIndex) == tableTagIndex
}

// isOutputlessSyntheticScopeBoundary reports whether a synthetic scope boundary
// established no boundary in the output.
func (b *TagBalancer) isOutputlessSyntheticScopeBoundary(stackIndex int) bool {
	if b.impliedInputTables.get(stackIndex) && b.pushedOut.get(stackIndex) {
		if p, ok := b.underlying.(FormPointerPolicy); ok && p.HasRetiredFormTextContext() {
			// The form is outside this receiver's implied table in the input
			// browser.  Once that table is pushed out it cannot keep an end tag
			// from reaching the form's real input ancestor.
			return true
		}
	}
	if b.outputElements.get(stackIndex) != noOutputElement {
		return false
	}
	return (b.impliedInputTables.get(stackIndex) &&
		!(b.pushedOut.get(stackIndex) && b.foreignRootPendingTableReturn != "")) ||
		b.isNeverSentImpliedListItem(stackIndex)
}

// retireMappedOutputTable closes a policy-produced table whose logical input
// element must remain open.
//
// Content after an in-table form is foster-parented out of that table when the
// output is parsed, so it must be serialized after the table on the first pass
// too.
func (b *TagBalancer) retireMappedOutputTable(tableContext int) {
	if tableContext < 0 ||
		tableContext >= b.openElements.length() ||
		b.openElements.get(tableContext) == tableTagIndex ||
		b.outputElements.get(tableContext) != tableTagIndex ||
		!b.sentToUnderlying.get(tableContext) ||
		b.pushedOut.get(tableContext) ||
		b.outputElementsInForeignContent.get(tableContext) {
		return
	}
	if tableContext+1 == b.openElements.length() {
		// The mapped table that triggers this rule is outside any row, cell or
		// caption context.  Closing by the input name keeps the policy's own
		// input/output stack synchronized.
		b.underlying.CloseTag(
			tables.canonNameForIndex(b.openElements.get(tableContext)))
	} else {
		p, ok := b.underlying.(FormPointerPolicy)
		if !ok || !p.RetireOutputTableForForm(false) {
			return
		}
		// The policy closed the mapped table and its output descendants, then
		// retained the descendants as dropped logical input entries.  Mirror
		// that state here so later context checks and end tags see the same
		// stack in both layers.
		b.markRetiredTableDescendants(tableContext)
	}
	b.sentToUnderlying.clear(tableContext)
	b.outputElementsInForeignContent.clear(tableContext)
	b.outputElementsStartForeignContent.clear(tableContext)
	b.clearedFormPointerTargets.clear(tableContext)
	b.staleOutputFormPointerTargets.clear(tableContext)
	b.outputTableUnavailable.set(tableContext)
}

// hasOpenTemplateElement reports whether the parser is currently processing
// template contents.
func (b *TagBalancer) hasOpenTemplateElement() bool {
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if b.openElements.get(i) == templateTag {
			return true
		}
	}
	return false
}
