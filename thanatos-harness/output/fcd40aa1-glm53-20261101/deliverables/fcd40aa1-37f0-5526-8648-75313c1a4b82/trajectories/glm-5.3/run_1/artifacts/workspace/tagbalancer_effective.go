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

// This file holds the tag balancer's mapping of a logical container to the
// element the output is actually in.

// effectiveContainer returns the element that a table-part token should use as
// its container, so it nests inside the table that is physically open rather than
// a table the policy dropped or renamed.
func (b *TagBalancer) effectiveContainer(child int, containerIndexOnStack int) int {
	if child >= 0 &&
		tableParts.get(child) &&
		containerIndexOnStack >= 0 &&
		containerIndexOnStack < b.openElements.length() &&
		b.suppressedMappedForeignSubtrees.get(containerIndexOnStack) &&
		!(b.policyOnlyTableMayBeOpen &&
			func() bool {
				p, ok := b.underlying.(OpenTagOutputPolicy)
				return ok &&
					b.policyOnlyFormTableContext() == policyOnlyTableContext &&
					p.OutputContainerElementName() == "table"
			}()) {
		return bodyTag
	}
	p, isOutputPolicy := b.underlying.(OpenTagOutputPolicy)
	outputContainerName := ""
	if isOutputPolicy {
		outputContainerName = p.OutputContainerElementName()
	}
	if child == optionTag && outputContainerName == "select" {
		return selectTag
	}
	if (child == optionTag || child == optgroupTag) &&
		outputContainerName != "" &&
		containerIndexOnStack >= 0 &&
		containerIndexOnStack < b.openElements.length() &&
		b.sentToUnderlying.get(containerIndexOnStack) &&
		b.outputElements.get(containerIndexOnStack) == noOutputElement &&
		(b.openElements.get(containerIndexOnStack) == selectTag ||
			b.openElements.get(containerIndexOnStack) == optgroupTag) {
		// A select the output parser closed is still present only as a logical
		// input entry.  Judge a later option where the output really is, so it
		// gets the wrapper that will also be present on the next pass.
		outputContainer := b.outputContainerIndex()
		if outputContainer != unrecognizedTag {
			return outputContainer
		}
		return bodyTag
	}
	if child == optionTag {
		if outputContainerName == "" {
			if containerIndexOnStack >= 0 &&
				containerIndexOnStack < b.openElements.length() &&
				(b.openElements.get(containerIndexOnStack) == selectTag ||
					b.openElements.get(containerIndexOnStack) == optgroupTag) {
				// The option's select is open in the input; the policy dropped it
				// and everything around it.  A browser reading the output finds an
				// option with no select, which the containment metadata answers
				// with an implied select that the same policy drops again.
				// Preparing that select under the dropped one also implied a list
				// item, which was emitted and held everything up to the enclosing
				// block.  Nothing needs implying: the option goes where its select
				// would have been.
				return b.openElements.get(containerIndexOnStack)
			}
			return bodyTag
		}
		if outputContainerName == "noscript" {
			return tables.indexForName("noscript")
		}
		if b.isOutputInForeignContent() && b.hasUnavailableInputTableInScope() {
			return bodyTag
		}
		if !b.isOutputInForeignContent() &&
			b.hasDroppedTemplateAbove(-1) &&
			b.hasUnavailableOutputlessTable() {
			outputContainer := b.outputContainerIndex()
			if outputContainer != unrecognizedTag {
				return outputContainer
			}
		}
		if !b.isOutputInForeignContent() &&
			containerIndexOnStack >= 0 &&
			containerIndexOnStack < b.openElements.length() {
			inputContainer := b.openElements.get(containerIndexOnStack)
			if inputContainer == tdTag || inputContainer == thTag {
				outputContainer := b.outputContainerIndex()
				if outputContainer != unrecognizedTag {
					return outputContainer
				}
			}
		}
		if containerIndexOnStack >= 0 &&
			containerIndexOnStack < b.openElements.length() &&
			b.outputElements.get(containerIndexOnStack) == noOutputElement &&
			(!b.pushedOut.isEmpty() ||
				tableParts.get(b.openElements.get(containerIndexOnStack))) &&
			b.hasUnavailableOutputlessTable() {
			return bodyTag
		}
		if !b.pushedOut.isEmpty() &&
			containerIndexOnStack >= 0 &&
			containerIndexOnStack < b.openElements.length() &&
			b.openElements.get(containerIndexOnStack) == templateTag &&
			b.outputElements.get(containerIndexOnStack) != templateTag {
			return bodyTag
		}
	}
	if (child == optionTag || child == optgroupTag ||
		child == captionTag || child == colgroupTag ||
		child == colTagIndex) &&
		!b.isOutputInForeignContent() &&
		containerIndexOnStack >= 0 &&
		containerIndexOnStack < b.openElements.length() &&
		b.openElements.get(containerIndexOnStack) == templateTag &&
		b.outputElements.get(containerIndexOnStack) != templateTag &&
		b.sentToUnderlying.get(containerIndexOnStack) {
		// A template holds an option, optgroup, caption, column group or col
		// directly, so the containment metadata implies no select or table for
		// one there, but a template the policy dropped or renamed establishes
		// none in the output: the element lands where the template was, or in
		// what the template became, and is judged there, so it gets the select
		// or table it gets in that place instead of coming out bare, an orphan
		// caption that the output parser drops, for the next pass to wrap
		// (#492, items 9 and 2).  The other table parts already get their table
		// under a template through the metadata.
		outputContainer := b.outputContainerIndex()
		if outputContainer != unrecognizedTag {
			return outputContainer
		}
		return bodyTag
	}
	wrapperSensitiveChild := child >= 0 &&
		(tableParts.get(child) || child == optionTag)
	if wrapperSensitiveChild &&
		containerIndexOnStack >= 0 &&
		containerIndexOnStack < b.openElements.length() &&
		!b.sentToUnderlying.get(containerIndexOnStack) &&
		b.outputElements.get(containerIndexOnStack) != noOutputElement {
		for i := containerIndexOnStack - 1; i >= 0; i-- {
			if !b.sentToUnderlying.get(i) ||
				b.pushedOut.get(i) ||
				b.outputElements.get(i) == noOutputElement {
				continue
			}
			if b.outputElementsInForeignContent.get(i) {
				return b.openElements.get(containerIndexOnStack)
			}
			return b.outputElements.get(i)
		}
		return bodyTag
	}
	if child >= 0 &&
		tableParts.get(child) &&
		b.policyOnlyTableMayBeOpen &&
		func() bool {
			p, ok := b.underlying.(OpenTagOutputPolicy)
			return ok &&
				b.policyOnlyFormTableContext() == policyOnlyTableContext &&
				p.OutputContainerElementName() == "table"
		}() {
		// An unrecognized input element can be kept as a table by policy.  It
		// has no balancer-stack entry, but its parts must use that physically
		// open table instead of implying a nested one beside the logical top.
		return tableTagIndex
	}
	if child >= 0 &&
		tableParts.get(child) &&
		containerIndexOnStack >= 0 &&
		containerIndexOnStack < b.openElements.length() &&
		b.sentToUnderlying.get(containerIndexOnStack) &&
		!b.pushedOut.get(containerIndexOnStack) &&
		!b.outputTableUnavailable.get(containerIndexOnStack) &&
		!b.outputElementsInForeignContent.get(containerIndexOnStack) &&
		b.outputElements.get(containerIndexOnStack) == tableTagIndex {
		return tableTagIndex
	}
	if child >= 0 &&
		(tableParts.get(child) || child == optionTag) &&
		containerIndexOnStack >= 0 &&
		containerIndexOnStack < b.openElements.length() &&
		b.sentToUnderlying.get(containerIndexOnStack) &&
		!b.pushedOut.get(containerIndexOnStack) &&
		!b.outputTableUnavailable.get(containerIndexOnStack) &&
		!b.outputElementsInForeignContent.get(containerIndexOnStack) &&
		!b.outputElementsStartForeignContent.get(containerIndexOnStack) &&
		b.outputForeignContentRootName() == "" {
		outputContainer := b.outputElements.get(containerIndexOnStack)
		if tableParts.get(child) &&
			b.openElements.get(containerIndexOnStack) == tableTagIndex &&
			outputContainer != tableTagIndex &&
			outputContainer != templateTag {
			// A table renamed to an ordinary HTML element cannot contain its
			// structural parts.  Keep using the logical table so those parts are
			// suppressed there instead of implying a second renamed table.
			return tableTagIndex
		}
		if outputContainer != noOutputElement &&
			outputContainer != b.openElements.get(containerIndexOnStack) &&
			!(outputContainer == selectTag && tableParts.get(child)) &&
			!(outputContainer == templateTag &&
				b.openElements.get(containerIndexOnStack) == tableTagIndex &&
				(tableParts.get(child) ||
					(child == optionTag &&
						!b.hasOutputlessTemplateBelow(containerIndexOnStack)))) &&
			b.impliedPathEndsInContainer(outputContainer, child) {
			return outputContainer
		}
	}
	if containerIndexOnStack >= 0 {
		return b.openElements.get(containerIndexOnStack)
	}
	return bodyTag
}

// outputContainerIndex returns the index of the element the output is currently
// inside, as the policy reports it, or the unrecognized index when there is no
// policy to ask, nothing is open in the output, or its name has no index.
func (b *TagBalancer) outputContainerIndex() int {
	p, ok := b.underlying.(OpenTagOutputPolicy)
	if !ok {
		return unrecognizedTag
	}
	name := p.OutputContainerElementName()
	if name == "" {
		return unrecognizedTag
	}
	return tables.indexForName(canonicalElementName(name))
}

// impliedPathEndsInContainer reports whether a generated wrapper path can
// actually contain the child.
func (b *TagBalancer) impliedPathEndsInContainer(container, child int) bool {
	implied := tables.impliedElementsFor(container, child)
	innermost := container
	if len(implied) != 0 {
		innermost = implied[len(implied)-1]
	}
	return tables.canContain(innermost, child)
}

// isDroppedTemplate reports whether the entry is a template the policy dropped.
func (b *TagBalancer) isDroppedTemplate(stackIndex int) bool {
	return stackIndex >= 0 &&
		stackIndex < b.openElements.length() &&
		b.openElements.get(stackIndex) == templateTag &&
		b.outputElements.get(stackIndex) == noOutputElement &&
		b.sentToUnderlying.get(stackIndex)
}

// hasOutputlessTemplateBelow reports whether a dropped logical template contains
// the stack entry.
func (b *TagBalancer) hasOutputlessTemplateBelow(stackIndex int) bool {
	for i := stackIndex - 1; i >= 0; i-- {
		if b.openElements.get(i) == templateTag {
			return b.outputElements.get(i) == noOutputElement
		}
	}
	return false
}
