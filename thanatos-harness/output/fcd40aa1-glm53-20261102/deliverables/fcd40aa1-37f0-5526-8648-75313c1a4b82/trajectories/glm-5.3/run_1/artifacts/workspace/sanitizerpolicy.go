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

import (
	"reflect"
	"strings"
	"unicode/utf16"
)

// skippableElementContent holds the elements whose own text the policy does
// not surface when it drops them: script and style source, and fallback or
// metadata content that a browser would hide in place.  Children the policy
// keeps still render.  The tag balancer consults this list too, for start tags
// it drops at the nesting limit before the policy sees them.
var skippableElementContent = stringSet(
	"script", "style", "noscript", "nostyle", "noembed", "noframes",
	"iframe", "object", "frame", "frameset", "title",
)

// openTagMode tells one openTag how to treat the tag it is handed.
type openTagMode int

const (
	// openTagModeNormal writes the tag the policy leaves.
	openTagModeNormal openTagMode = iota
	// openTagModeReopenedTable writes a synthetic table only if the policy
	// keeps it as a table.
	openTagModeReopenedTable
	// openTagModeSuppress applies policy while deliberately emitting no tag.
	openTagModeSuppress
	// openTagModeSuppressInheritTextGate stacks no output element and keeps the
	// current output text gate.
	openTagModeSuppressInheritTextGate
	// openTagModeSuppressSubtree applies policy while deliberately emitting
	// neither tag nor contents.
	openTagModeSuppressSubtree
	// openTagModeEmitSuppressSubtree emits a kept start while suppressing
	// everything through its end.
	openTagModeEmitSuppressSubtree
	// openTagModeInheritTextGate emits a table part while retaining the
	// enclosing output text gate.
	openTagModeInheritTextGate
)

// openElementEntry is one logical element the policy has seen: the input name
// and, when it emitted one, the adjusted output name.
type openElementEntry struct {
	inputName string
	// adjustedName is the adjusted output element name, meaningful only when
	// hasAdjusted is set.
	adjustedName string
	hasAdjusted  bool
}

// elementAndAttributePolicyBasedSanitizerPolicy is a sanitizer policy that
// applies element and attribute policies to tags.
type elementAndAttributePolicyBasedSanitizerPolicy struct {
	elAndAttrPolicies        map[string]*elementAndAttributePolicies
	allowedTextContainers    map[string]bool
	disallowedTextContainers map[string]bool
	out                      htmlStreamEventReceiver

	// skipText is true to skip textual content, ignoring the content of
	// embedded CDATA content that is not meant to be human-readable.  While a
	// document is open, this is the gate openElements implies.
	skipText bool
	// inKeptLiteralElement is true while an emitted element whose content the
	// renderer writes literally is open.
	inKeptLiteralElement bool
	// inKeptCdataElement is true while a kept element whose text the renderer
	// emits unescaped is open as an allowed text container.
	inKeptCdataElement bool
	// keptCdataElementName is the adjusted name of the outermost kept
	// literal-content element, or "" outside one.
	keptCdataElementName string
	// inForeignContent is true while a kept svg or math element is open.
	inForeignContent bool
	// outputForeignContent is the browser tree-construction context for the
	// tags actually emitted.
	outputForeignContent foreignContentContext
	// outputTemplateForeignContents holds the exact contexts inside retained,
	// emitted HTML template elements.
	outputTemplateForeignContents []foreignContentContext
	// outputTemplateForeignContentDepths holds the output depth at each
	// corresponding retained HTML template start.
	outputTemplateForeignContentDepths intVector
	// literalTextTail is the last few UTF-16 code units emitted for the kept
	// literal-content element that is open.
	literalTextTail []uint16
	// openElements holds the input and adjusted names of elements opened by
	// the caller, for the input names a close tag can come for.
	openElements []openElementEntry
	// tableScopeOutputEntries holds raw indices into openElements of the output
	// names that bound the scope a form start is judged in, innermost last.
	tableScopeOutputEntries intVector
	// formScopeOutputEntries holds raw indices of emitted elements that bound
	// the output scope of a form end.
	formScopeOutputEntries intVector
	// skipTextBeforeOpen holds the value skipText had before each open.
	skipTextBeforeOpen *bitSet
	// inKeptLiteralBeforeOpen holds the value inKeptLiteralElement had before
	// each open.
	inKeptLiteralBeforeOpen *bitSet
	// suppressOutputAndContentBeforeOpen holds the value
	// suppressOutputAndContent had before each open.
	suppressOutputAndContentBeforeOpen *bitSet
	// suppressOutputAndContent is true inside a subtree the balancer cannot
	// serialize safely.
	suppressOutputAndContent bool
	// inKeptCdataBeforeOpen holds the value inKeptCdataElement had before each
	// open.
	inKeptCdataBeforeOpen *bitSet
	// inForeignContentBeforeOpen holds the value inForeignContent had before
	// each open.
	inForeignContentBeforeOpen *bitSet
	// outputElementInForeignContent holds whether each emitted, stacked output
	// element is in SVG or MathML.
	outputElementInForeignContent *bitSet
	// keptCdataNameBeforeOpen holds the value keptCdataElementName had before
	// each open.
	keptCdataNameBeforeOpen []string
	// outIsLibraryRenderer is true if out is the library's own renderer,
	// possibly behind decorators.
	outIsLibraryRenderer bool
	// droppedTextListener is told about filtered literal content; nil while
	// nobody is listening.
	droppedTextListener droppedTextListener
	// discardedAttributeListener is told exactly which input attributes an
	// attribute policy rejects.
	discardedAttributeListener discardedAttributeListener
	// lastOpenTagOutputName is the output name, if any, produced by the most
	// recent open-tag call.
	lastOpenTagOutputName string
	// lastOpenTagUsedForeignContentRules records whether that element was
	// inserted using SVG or MathML rules.
	lastOpenTagUsedForeignContentRules bool
	// lastOpenTagRetiredOutputSelect records whether the most recent open
	// closed a previously emitted HTML select.
	lastOpenTagRetiredOutputSelect bool
	// lastOpenTagRetiredInputSelect records whether that output select was also
	// the matching logical input select.
	lastOpenTagRetiredInputSelect bool
	// emittedNestingDepth is the number of non-void elements currently open in
	// the emitted event stream.
	emittedNestingDepth int
	// emittedContainerName is the innermost non-void element currently open in
	// the emitted event stream, or "" for none.
	emittedContainerName string
	// outputContainerBeforeOpen holds the output container before each logical
	// entry on openElements.
	outputContainerBeforeOpen []string
	// lastReopenedTableWasRenamed records whether the last synthetic table was
	// suppressed after being renamed.
	lastReopenedTableWasRenamed bool
	// preparedElementName and the following fields hold the policy result
	// prepared so output table context can be balanced first.
	preparedElementName            string
	preparedElementAttrs           []string
	preparedPolicies               *elementAndAttributePolicies
	preparedAdjustedElementName    string
	preparedHasAdjustedElementName bool
	preparedSkippedAsAttributeless bool
	// retiredFormInputIndex is the raw input-name index of the logical form
	// whose serialized start was popped by the in-table rule in a table the
	// balancer implied, or -1.
	retiredFormInputIndex int
	// retiredFormDefersToOutputFormatting records whether retained output
	// formatting supplies the current text gate.
	retiredFormDefersToOutputFormatting bool
	// lastTagSkippedAsAttributeless is true after openTag allowed the element
	// but emitted no tag because no attribute survived and the element is
	// skipped when it has none.
	lastTagSkippedAsAttributeless bool
	// unmatchedStarts is scratch for stripTags, reused across chunks.
	unmatchedStarts []int
	// droppedRanges holds the pairs of offsets into the chunk stripTags is
	// filtering that it has removed, and nDroppedRanges how much of it holds
	// ranges.
	droppedRanges  []int
	nDroppedRanges int
}

// discardedAttributeListener hears about the attributes an attribute policy
// rejected.
type discardedAttributeListener interface {
	discardedAttribute(name, value string)
}

// newElementAndAttributePolicyBasedSanitizerPolicy builds a policy that applies
// the given element and attribute policies.
func newElementAndAttributePolicyBasedSanitizerPolicy(
	out htmlStreamEventReceiver,
	elAndAttrPolicies map[string]*elementAndAttributePolicies,
	allowedTextContainers map[string]bool,
	disallowedTextContainers map[string]bool) *elementAndAttributePolicyBasedSanitizerPolicy {
	p := &elementAndAttributePolicyBasedSanitizerPolicy{
		elAndAttrPolicies:                  elAndAttrPolicies,
		allowedTextContainers:              allowedTextContainers,
		disallowedTextContainers:           disallowedTextContainers,
		out:                                out,
		skipText:                           true,
		retiredFormInputIndex:              -1,
		skipTextBeforeOpen:                 newBitSet(64),
		inKeptLiteralBeforeOpen:            newBitSet(64),
		suppressOutputAndContentBeforeOpen: newBitSet(64),
		inKeptCdataBeforeOpen:              newBitSet(64),
		inForeignContentBeforeOpen:         newBitSet(64),
		outputElementInForeignContent:      newBitSet(64),
		outputForeignContent:               newForeignContentContext(),
	}
	sink := out
	for {
		wrapper, ok := sink.(htmlStreamEventReceiverWrapper)
		if !ok {
			break
		}
		sink = wrapper.underlying()
	}
	_, p.outIsLibraryRenderer = sink.(*htmlStreamRenderer)
	return p
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) openDocument() {
	p.skipText = false
	p.inKeptLiteralElement = false
	p.suppressOutputAndContent = false
	p.inKeptCdataElement = false
	p.keptCdataElementName = ""
	p.inForeignContent = false
	p.outputForeignContent = newForeignContentContext()
	p.outputTemplateForeignContents = p.outputTemplateForeignContents[:0]
	p.outputTemplateForeignContentDepths.clear()
	p.literalTextTail = nil
	p.droppedTextListener = nil
	p.discardedAttributeListener = nil
	p.lastOpenTagOutputName = ""
	p.lastOpenTagUsedForeignContentRules = false
	p.lastOpenTagRetiredOutputSelect = false
	p.lastOpenTagRetiredInputSelect = false
	p.emittedNestingDepth = 0
	p.emittedContainerName = ""
	p.clearPreparedFormStart()
	p.retiredFormInputIndex = -1
	p.retiredFormDefersToOutputFormatting = false
	p.lastTagSkippedAsAttributeless = false
	p.lastReopenedTableWasRenamed = false
	p.openElements = p.openElements[:0]
	p.tableScopeOutputEntries.clear()
	p.formScopeOutputEntries.clear()
	p.skipTextBeforeOpen.clearAll()
	p.inKeptLiteralBeforeOpen.clearAll()
	p.suppressOutputAndContentBeforeOpen.clearAll()
	p.inKeptCdataBeforeOpen.clearAll()
	p.inForeignContentBeforeOpen.clearAll()
	p.outputElementInForeignContent.clearAll()
	p.outputContainerBeforeOpen = p.outputContainerBeforeOpen[:0]
	p.keptCdataNameBeforeOpen = p.keptCdataNameBeforeOpen[:0]
	p.out.openDocument()
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) closeDocument() {
	for i := len(p.openElements) - 1; i >= 0; i-- {
		if p.openElements[i].hasAdjusted {
			p.closeOutputElement(p.openElements[i].adjustedName, i*2)
		}
	}
	p.openElements = p.openElements[:0]
	p.tableScopeOutputEntries.clear()
	p.formScopeOutputEntries.clear()
	p.skipTextBeforeOpen.clearAll()
	p.inKeptLiteralBeforeOpen.clearAll()
	p.suppressOutputAndContentBeforeOpen.clearAll()
	p.inKeptCdataBeforeOpen.clearAll()
	p.inForeignContentBeforeOpen.clearAll()
	p.outputElementInForeignContent.clearAll()
	p.keptCdataNameBeforeOpen = p.keptCdataNameBeforeOpen[:0]
	p.skipText = true
	p.inKeptLiteralElement = false
	p.suppressOutputAndContent = false
	p.inKeptCdataElement = false
	p.keptCdataElementName = ""
	p.inForeignContent = false
	p.lastOpenTagOutputName = ""
	p.lastOpenTagUsedForeignContentRules = false
	p.lastOpenTagRetiredOutputSelect = false
	p.lastOpenTagRetiredInputSelect = false
	p.emittedNestingDepth = 0
	p.emittedContainerName = ""
	p.outputContainerBeforeOpen = p.outputContainerBeforeOpen[:0]
	p.clearPreparedFormStart()
	p.retiredFormInputIndex = -1
	p.retiredFormDefersToOutputFormatting = false
	p.lastReopenedTableWasRenamed = false
	p.outputTemplateForeignContents = p.outputTemplateForeignContents[:0]
	p.outputTemplateForeignContentDepths.clear()
	p.out.closeDocument()
}

// reportDroppedTextTo arranges for listener to hear about filtered literal
// content.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) reportDroppedTextTo(listener droppedTextListener) {
	p.droppedTextListener = listener
}

// reportDiscardedAttributesTo arranges for listener to hear exactly which
// input attributes an attribute policy rejects.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) reportDiscardedAttributesTo(listener discardedAttributeListener) {
	p.discardedAttributeListener = listener
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) outputElementNameForLastOpenTag() string {
	return p.lastOpenTagOutputName
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) outputElementForLastOpenTagUsedForeignContentRules() bool {
	return p.lastOpenTagUsedForeignContentRules
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) outputSelectRetiredForLastOpenTag() bool {
	return p.lastOpenTagRetiredOutputSelect
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) inputSelectRetiredForLastOpenTag() bool {
	return p.lastOpenTagRetiredInputSelect
}

// hasOpenHtmlOutputSelect reports whether the current serialized-output scope
// has an HTML select open.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) hasOpenHtmlOutputSelect() bool {
	for k := p.tableScopeOutputEntries.size() - 1; k >= 0; k-- {
		i := p.tableScopeOutputEntries.get(k)
		if p.outputElementInForeignContent.get(i / 2) {
			continue
		}
		adjustedElementName := p.openElements[i/2].adjustedName
		if adjustedElementName == "template" {
			return false
		}
		if adjustedElementName == "select" {
			return true
		}
	}
	return false
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) hasOpenHtmlOutputListItem() bool {
	return p.hasOpenHtmlOutputElement("li")
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) hasOpenHtmlOutputList() bool {
	return p.hasOpenHtmlOutputElement("ol") || p.hasOpenHtmlOutputElement("ul")
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) hasOpenHtmlOutputElement(elementName string) bool {
	outputContainer := p.emittedContainerName
	for i := len(p.openElements) - 1; i > 0 && outputContainer != ""; i-- {
		if outputContainer != p.openElements[i].adjustedName {
			continue
		}
		if !p.outputElementInForeignContent.get(i) && elementName == outputContainer {
			return true
		}
		outputContainer = p.outputContainerBeforeOpen[i]
	}
	return false
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) outputNestingDepth() int {
	if p.suppressOutputAndContent {
		depth := p.emittedNestingDepth
		if logical := len(p.openElements); logical > depth {
			return logical
		}
		return depth
	}
	return p.emittedNestingDepth
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) outputContainerElementName() string {
	return p.emittedContainerName
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) supportsPushedOutTableOperations() bool {
	return true
}

// formStartTagUsesTableRules reports whether the policy output is in a table
// mode that pops a form at once.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) formStartTagUsesTableRules() bool {
	// Only the indexed names can decide this; every other entry, dropped or
	// not, is skipped, so the walk is bounded by the emitted depth rather than
	// by the number of elements the policy dropped.
	for k := p.tableScopeOutputEntries.size() - 1; k >= 0; k-- {
		i := p.tableScopeOutputEntries.get(k)
		adjustedElementName := p.openElements[i/2].adjustedName
		if adjustedElementName == "table" {
			return true
		}
		if p.outputElementInForeignContent.get(i / 2) {
			continue
		}
		return false
	}
	return false
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) outputFormElementPointerIsSet() bool {
	return p.outputForeignContent.formElementPointerIsSet()
}

// openRetiredFormTextContext keeps a logical policy entry for an HTML form that
// the in-table rule popped from an implied table.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) openRetiredFormTextContext() {
	if p.retiredFormInputIndex >= 0 || !p.disallowedTextContainers["form"] {
		return
	}
	p.deferOpenTag("form")
	p.retiredFormInputIndex = len(p.openElements)*2 - 2
	p.deferRetiredFormToOutputFormatting()
}

// deferRetiredFormToOutputFormatting lets retained formatting around the
// fostered text apply its own gate.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) deferRetiredFormToOutputFormatting() {
	inputIndex := p.retiredFormInputIndex
	if inputIndex < 0 {
		return
	}
	depth := inputIndex / 2
	outputContainer := p.outputContainerBeforeOpen[depth]
	if outputContainer == "" ||
		!balancerMetadata.resumable(balancerMetadata.index(canonicalElementName(outputContainer))) {
		p.retiredFormDefersToOutputFormatting = false
		return
	}
	// Formatting that surrounds the implied table also surrounds its
	// foster-parented text in the serialized output.  Its own text policy is
	// therefore nearer than the logical form until that formatting closes.
	p.skipText = p.skipTextBeforeOpen.get(depth)
	p.retiredFormDefersToOutputFormatting = true
}

// pushOutTableAroundRetiredForm moves that logical form outside an output table
// as the table is pushed out for foster-parented content.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) pushOutTableAroundRetiredForm() bool {
	if p.retiredFormInputIndex < 0 ||
		p.retiredFormInputIndex != len(p.openElements)*2-2 {
		return false
	}
	tableInputIndex := -1
	for k := p.tableScopeOutputEntries.size() - 1; k >= 0; k-- {
		adjustedIndex := p.tableScopeOutputEntries.get(k)
		if adjustedIndex >= p.retiredFormInputIndex {
			continue
		}
		if p.outputElementInForeignContent.get(adjustedIndex / 2) {
			continue
		}
		if p.openElements[adjustedIndex/2].adjustedName == "table" {
			tableInputIndex = adjustedIndex - 1
		}
		break
	}
	if tableInputIndex < 0 {
		return false
	}
	// Closing the synthetic output table is not an input ancestor close: the
	// browser never opened that table.  Move the form's logical entry beside it
	// so the existing stack gate judges the foster-parented content.
	p.closeStackFromInputIndex(tableInputIndex)
	p.deferOpenTag("form")
	p.retiredFormInputIndex = len(p.openElements)*2 - 2
	p.deferRetiredFormToOutputFormatting()
	return true
}

// closeRetiredFormTextContext removes that logical form for an effective HTML
// form end tag without closing the output elements that remain above it.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) closeRetiredFormTextContext() bool {
	inputIndex := p.retiredFormInputIndex
	if inputIndex < 0 || inputIndex+1 >= len(p.openElements)*2 ||
		p.openElements[inputIndex/2].inputName != "form" ||
		p.openElements[inputIndex/2].hasAdjusted {
		p.retiredFormInputIndex = -1
		p.retiredFormDefersToOutputFormatting = false
		return false
	}
	depth := inputIndex / 2
	depthCount := len(p.openElements)
	outerSkipText := p.skipTextBeforeOpen.get(depth)
	p.removeOpenElementAt(depth)
	removeBitAt(p.skipTextBeforeOpen, depth, depthCount)
	removeBitAt(p.inKeptLiteralBeforeOpen, depth, depthCount)
	removeBitAt(p.suppressOutputAndContentBeforeOpen, depth, depthCount)
	removeBitAt(p.inKeptCdataBeforeOpen, depth, depthCount)
	removeBitAt(p.inForeignContentBeforeOpen, depth, depthCount)
	removeBitAt(p.outputElementInForeignContent, depth, depthCount)
	for k := 0; k < p.tableScopeOutputEntries.size(); k++ {
		adjustedIndex := p.tableScopeOutputEntries.get(k)
		if adjustedIndex > inputIndex {
			p.tableScopeOutputEntries.set(k, adjustedIndex-2)
		}
	}
	for k := 0; k < p.formScopeOutputEntries.size(); k++ {
		adjustedIndex := p.formScopeOutputEntries.get(k)
		if adjustedIndex > inputIndex {
			p.formScopeOutputEntries.set(k, adjustedIndex-2)
		}
	}
	if depth == depthCount-1 {
		p.skipText = outerSkipText
	} else {
		// The direct child's saved parent gate included the form.  It now
		// restores the gate that preceded the form when that child closes.
		p.skipTextBeforeOpen.setBit(depth, outerSkipText)
	}
	p.retiredFormInputIndex = -1
	p.retiredFormDefersToOutputFormatting = false
	return true
}

// removeOpenElementAt removes one logical depth from the parallel stacks.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) removeOpenElementAt(depth int) {
	p.openElements = append(p.openElements[:depth], p.openElements[depth+1:]...)
	p.keptCdataNameBeforeOpen = append(p.keptCdataNameBeforeOpen[:depth], p.keptCdataNameBeforeOpen[depth+1:]...)
	p.outputContainerBeforeOpen = append(p.outputContainerBeforeOpen[:depth], p.outputContainerBeforeOpen[depth+1:]...)
}

// removeBitAt removes one logical depth from a parallel stack bit set.
func removeBitAt(bits *bitSet, index, size int) {
	for i := index; i+1 < size; i++ {
		bits.setBit(i, bits.get(i+1))
	}
	bits.clear(size - 1)
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) hasRetiredFormTextContext() bool {
	return p.retiredFormInputIndex >= 0
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) retiredFormTextContextAllowsEndTag() bool {
	return p.retiredFormInputIndex < 0 || p.formScopeOutputEntries.isEmpty() ||
		p.formScopeOutputEntries.getLast() < p.retiredFormInputIndex
}

// retireOutputSelectForHtmlStart closes an output select before an HTML start
// changes insertion mode.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) retireOutputSelectForHtmlStart() bool {
	p.lastOpenTagRetiredInputSelect = false
	// The logical stack also contains every dropped unknown element and is not
	// depth-bounded.  The indexed output entries keep this check bounded by the
	// emitted depth when no select is open.
	for k := p.tableScopeOutputEntries.size() - 1; k >= 0; k-- {
		i := p.tableScopeOutputEntries.get(k)
		if p.outputElementInForeignContent.get(i / 2) {
			continue
		}
		adjustedElementName := p.openElements[i/2].adjustedName
		if adjustedElementName == "template" {
			// A retained HTML template bounds the scope of the select below it.
			return false
		}
		if adjustedElementName == "select" {
			inputNameIndex := i - 1
			if p.openElements[inputNameIndex/2].inputName == "select" {
				p.closeStackFromInputIndex(inputNameIndex)
				p.lastOpenTagRetiredInputSelect = true
			} else {
				p.retireOutputSuffixKeepingLogical(inputNameIndex)
			}
			return true
		}
	}
	return false
}

// retireOutputTableForForm closes an output table while preserving its logical
// descendants.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) retireOutputTableForForm(allowInputTable bool) bool {
	n := len(p.openElements) * 2
	tableInputIndex := -1
	for i := n - 1; i > 0; i -= 2 {
		entry := p.openElements[i/2]
		if entry.hasAdjusted && entry.adjustedName == "table" {
			if !allowInputTable && entry.inputName == "table" {
				return false
			}
			tableInputIndex = i - 1
			break
		}
		if entry.hasAdjusted &&
			!p.outputElementInForeignContent.get(i/2) &&
			(entry.adjustedName == "caption" ||
				entry.adjustedName == "select" ||
				entry.adjustedName == "td" ||
				entry.adjustedName == "template" ||
				entry.adjustedName == "th") {
			return false
		}
	}
	if tableInputIndex < 0 {
		return false
	}
	var logicalDescendants []string
	var descendantSuppression []bool
	for i := tableInputIndex + 2; i < n; i += 2 {
		logicalDescendants = append(logicalDescendants, p.openElements[i/2].inputName)
		descendantSuppression = append(descendantSuppression, p.suppressionAfterOpen(i/2, n/2))
	}
	if p.openElements[tableInputIndex/2].inputName == "table" {
		p.retireInputTableAtIndex(tableInputIndex)
	} else {
		p.closeStackFromInputIndex(tableInputIndex)
	}
	for i := 0; i < len(logicalDescendants); i++ {
		p.deferOpenTag(logicalDescendants[i])
		p.suppressOutputAndContent = descendantSuppression[i]
		if p.suppressOutputAndContent {
			p.skipText = true
		}
	}
	return true
}

// retireInputTableAtIndex closes an input table's output while keeping a
// dropped logical entry.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) retireInputTableAtIndex(tableInputIndex int) {
	n := len(p.openElements) * 2
	tableDepth := tableInputIndex / 2
	descendantDepth := tableDepth + 1
	hasDescendant := tableInputIndex+2 < n
	// The table's output closes here and its entry stays as a dropped element,
	// so text that then arrives inside that entry lands beside the table in the
	// output.  The gate in force before the table decides, as for any dropped
	// element.  The table's own gate, which never admits text, silently deleted
	// that text.
	tableSkipText := p.skipTextBeforeOpen.get(tableDepth) ||
		p.suppressesTextWhenDropped(p.openElements[tableDepth].inputName)
	tableSuppressOutputAndContent := p.suppressOutputAndContent
	if hasDescendant {
		tableSuppressOutputAndContent = p.suppressOutputAndContentBeforeOpen.get(descendantDepth)
	}
	tableInKeptLiteral := p.inKeptLiteralElement
	if hasDescendant {
		tableInKeptLiteral = p.inKeptLiteralBeforeOpen.get(descendantDepth)
	}
	tableInKeptCdata := p.inKeptCdataElement
	if hasDescendant {
		tableInKeptCdata = p.inKeptCdataBeforeOpen.get(descendantDepth)
	}
	tableInForeignContent := p.inForeignContent
	if hasDescendant {
		tableInForeignContent = p.inForeignContentBeforeOpen.get(descendantDepth)
	}
	tableKeptCdataName := p.keptCdataElementName
	if hasDescendant {
		tableKeptCdataName = p.keptCdataNameBeforeOpen[descendantDepth]
	}
	for j := n - 1; j > tableInputIndex; j -= 2 {
		if p.openElements[j/2].hasAdjusted {
			p.closeOutputElement(p.openElements[j/2].adjustedName, j)
		}
	}
	p.openElements = p.openElements[:tableDepth+1]
	p.openElements[tableDepth].hasAdjusted = false
	p.forgetIndexedOutputEntriesFrom(tableInputIndex + 1)
	p.outputElementInForeignContent.clearRange(tableDepth, n/2)
	p.skipText = tableSkipText
	p.suppressOutputAndContent = tableSuppressOutputAndContent
	if p.suppressOutputAndContent {
		p.skipText = true
	}
	p.suppressOutputAndContentBeforeOpen.clearRange(descendantDepth, n/2)
	p.inKeptLiteralElement = tableInKeptLiteral
	p.inKeptLiteralBeforeOpen.clearRange(descendantDepth, n/2)
	p.inKeptCdataElement = tableInKeptCdata
	p.inForeignContent = tableInForeignContent
	p.keptCdataElementName = tableKeptCdataName
	p.emittedContainerName = p.outputContainerBeforeOpen[tableDepth]
	p.outputContainerBeforeOpen = p.outputContainerBeforeOpen[:descendantDepth]
	p.keptCdataNameBeforeOpen = p.keptCdataNameBeforeOpen[:descendantDepth]
}

// prepareForFormStart prepares the next form open and reports whether it will
// emit an HTML form, along with the attribute list with the form's policies
// applied.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) prepareForFormStart(attrs []string) (bool, []string) {
	_, attrs = p.prepareForStartTag("form", attrs)
	return p.preparedFormStartWillEmitAsHtml(), attrs
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) isInKeptLiteralElement() bool {
	return p.inKeptLiteralElement
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) preparedFormStartWillEmitAsHtml() bool {
	return p.preparedHasAdjustedElementName &&
		p.preparedAdjustedElementName == "form" &&
		!p.preparedSkippedAsAttributeless &&
		!p.outputForeignContent.startTagUsesForeignContentRules(
			p.preparedAdjustedElementName, p.preparedElementAttrs) &&
		!p.hasOpenOutputTemplateBelow(len(p.openElements)*2)
}

// prepareForStartTag prepares any start tag and returns the output name, if
// emitted, and the attribute list with the tag's policies applied.
//
// The original stores the caller's list and later matches an open call to the
// prepared result by that list's identity; here the caller passes on the
// returned attribute list in its place.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) prepareForStartTag(elementName string, attrs []string) (string, []string) {
	p.lastOpenTagRetiredOutputSelect = false
	p.lastOpenTagRetiredInputSelect = false
	if p.preparedElementAttrs != nil {
		panic("A start tag is already prepared")
	}
	policies := p.elAndAttrPolicies[elementName]
	adjustedElementName, hasAdjusted, attrs := p.applyPolicies(elementName, attrs, policies)
	skippedAsAttributeless := hasAdjusted &&
		len(attrs) == 0 &&
		policies.htmlTagSkipType.skipAvailability()
	p.preparedElementName = elementName
	p.preparedElementAttrs = attrs
	p.preparedPolicies = policies
	p.preparedAdjustedElementName = adjustedElementName
	p.preparedHasAdjustedElementName = hasAdjusted
	p.preparedSkippedAsAttributeless = skippedAsAttributeless
	if skippedAsAttributeless {
		return "", attrs
	}
	return adjustedElementName, attrs
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) discardPreparedFormStart() {
	p.clearPreparedFormStart()
}

// clearFormPointerWithBalancedPair clears an output form pointer while table
// scope keeps its form element on the browser stack, using a balanced pair
// whose start is ignored.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) clearFormPointerWithBalancedPair() bool {
	if !p.outputForeignContent.formElementPointerIsSet() ||
		p.hasOpenOutputTemplateBelow(len(p.openElements)*2) ||
		!p.outputFormIsBlockedByTableScope() {
		return false
	}
	noAttrs := []string{}
	// The start is ignored because the pointer is set.  Its matching end tag
	// clears that pointer without removing the form below the table from the
	// browser's stack.  Sending both events keeps arbitrary output receivers
	// balanced, and no new DOM element is created.
	p.processOutputStartTag("form", noAttrs, false)
	p.out.openTag("form", noAttrs)
	p.processOutputEndTag("form")
	p.out.closeTag("form")
	p.outputForeignContent.clearFormElementPointer()
	return true
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) isOutputInForeignContent() bool {
	return p.outputForeignContent.isInForeignContent()
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) outputForeignContentRootName() string {
	return p.outputForeignContent.outermostForeignElementName()
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) outputStartTagUsesForeignContentRules(elementName string, attrs []string) bool {
	return p.outputForeignContent.startTagUsesForeignContentRules(elementName, attrs)
}

// outputTemplateStartTagUsesForeignContentRules reports whether this start
// would be foreign in retained HTML template contents.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) outputTemplateStartTagUsesForeignContentRules(elementName string, attrs []string) bool {
	context := p.currentOutputTemplateForeignContent()
	return context != nil &&
		context.startTagUsesForeignContentRules(elementName, attrs)
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) currentOutputTemplateForeignContent() *foreignContentContext {
	n := len(p.outputTemplateForeignContents)
	if n != 0 {
		return &p.outputTemplateForeignContents[n-1]
	}
	return nil
}

// opensHtmlOutputTemplate reports whether a retained input template starts an
// actual HTML template.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) opensHtmlOutputTemplate(
	inputElementName, adjustedElementName string, attrs []string) bool {
	if inputElementName != "template" || adjustedElementName != "template" {
		return false
	}
	parent := &p.outputForeignContent
	if templateContext := p.currentOutputTemplateForeignContent(); templateContext != nil {
		parent = templateContext
	}
	return !parent.startTagUsesForeignContentRules(adjustedElementName, attrs)
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) processOutputStartTag(
	elementName string, attrs []string, selfClosing bool) {
	p.outputForeignContent.processStartTag(elementName, attrs, selfClosing)
	templateContext := p.currentOutputTemplateForeignContent()
	if templateContext != nil {
		templateContext.processStartTag(elementName, attrs, selfClosing)
	}
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) processOutputEndTag(elementName string) {
	p.outputForeignContent.processEndTag(elementName)
	templateContext := p.currentOutputTemplateForeignContent()
	if templateContext != nil {
		templateContext.processEndTag(elementName)
	}
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) pushOutputTemplateForeignContent() {
	p.outputTemplateForeignContents = append(p.outputTemplateForeignContents, newForeignContentContext())
	p.outputTemplateForeignContentDepths.add(p.emittedNestingDepth)
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) closesActiveHtmlOutputTemplate(
	adjustedElementName string, elementIsForeign bool) bool {
	return adjustedElementName == "template" &&
		!elementIsForeign &&
		!p.outputTemplateForeignContentDepths.isEmpty() &&
		p.outputTemplateForeignContentDepths.getLast() == p.emittedNestingDepth
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) popOutputTemplateForeignContent() {
	n := len(p.outputTemplateForeignContents)
	p.outputTemplateForeignContents = p.outputTemplateForeignContents[:n-1]
	p.outputTemplateForeignContentDepths.removeLast()
}

// outputStartTagUsesHtmlIntegrationPointRules reports whether an HTML start is
// handled at a foreign integration point.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) outputStartTagUsesHtmlIntegrationPointRules(elementName string, attrs []string) bool {
	return p.outputForeignContent.isInForeignContent() &&
		!p.outputForeignContent.startTagUsesForeignContentRules(elementName, attrs) &&
		p.outputForeignContent.foreignElementsPoppedByStartTag(elementName, attrs) == 0
}

// text handles textual content.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) text(textChunk string) {
	if !p.skipText && !p.suppressOutputAndContent {
		// The renderer emits the text of a kept literal-content element as it
		// is, so a tag in it would reach the browser as written.  stripTags
		// says why none may.
		if p.inKeptCdataElement {
			elementName := p.keptCdataElementName
			if elementName == "" {
				panic("Missing literal-content element")
			}
			if strings.IndexByte(textChunk, '<') < 0 {
				p.rememberLiteralTextTail(textChunk)
				p.out.text(textChunk)
			} else {
				filtered := p.stripTags(textChunk, elementName)
				p.rememberLiteralTextTail(filtered)
				p.out.text(filtered)
			}
		} else {
			p.out.text(textChunk)
		}
	}
}

// maxUnmatchedStarts bounds how many unmatched start tags one chunk pairs end
// tags with.
const maxUnmatchedStarts = 64

// The fields stripTags keeps for an unmatched start tag.
const (
	startTagStart  = 0
	startNameStart = 1
	startNameEnd   = 2
	startResultLen = 3
	startFields    = 4
)

// stripTags removes every tag from a chunk of the text of a kept
// literal-content element such as style, script or iframe.
//
// The chunk and the output are both held as UTF-16 code units, as the original
// does, so that offsets recorded for the change listener are the same.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) stripTags(text, elementName string) string {
	units := utf16.Encode([]rune(text))
	n := len(units)
	result := make([]uint16, 0, n)
	if p.unmatchedStarts == nil {
		p.unmatchedStarts = make([]int, maxUnmatchedStarts*startFields)
	}
	starts := p.unmatchedStarts
	// How much of starts holds unmatched start tags, innermost last.
	nStarts := 0
	// Where the last comment delimiter in result ends, or 0 for none.
	lastDelimiterEnd := 0
	// Text before this has been appended to result or dropped.
	pos := 0
	// Where the text appended since the last removal began, in the chunk and in
	// result.
	runInputStart, runResultStart := 0, 0
	// Where dropTagStartsLeftAtTheEnd last left off.
	tagStartsCheckedTo := 0
	i := 0
	for i < n {
		tagStart := indexUnit(units, i, '<')
		if tagStart < 0 {
			break
		}
		q := skipBeforeTagName(units, tagStart+1, n)
		isEndTag := q < n && units[q] == '/'
		if isEndTag {
			q = skipBeforeTagName(units, q+1, n)
		}
		nameEnd := tagNameEnd(units, q, n)
		if nameEnd < 0 {
			// Not a tag: "<!-- -->", "</>", "<3", "< b) {" and the like.  The
			// '<' is text, and the scan resumes right after it: a '>' later in
			// the chunk may end a tag that starts inside the span.
			i = tagStart + 1
			continue
		}
		tagEnd := -1
		if nameEnd < n && units[nameEnd] == '>' {
			tagEnd = nameEnd
		} else if gt := indexUnit(units, nameEnd, '>'); gt >= 0 {
			tagEnd = gt
		}
		if tagEnd < 0 {
			break // No '<' from here on starts a tag.
		}
		// The text before the tag survives.
		if pos < tagStart {
			delimiterEnd := lastCommentDelimiterEnd(units, pos, tagStart)
			runInputStart = pos
			runResultStart = len(result)
			result = appendUnits(result, units[pos:tagStart])
			if delimiterEnd >= 0 {
				lastDelimiterEnd = len(result) - (tagStart - delimiterEnd)
			}
		}
		dropStart := tagStart
		// Any '<'s that the dropped tag followed would meet what follows the
		// tag.  Take the whole adjacent run, lest "<<<b>img" become "<img".
		last := len(result) - 1
		for last >= 0 && result[last] == '<' {
			result = result[:last]
			dropStart--
			last--
		}
		// Before the output is noted for an end tag to come back to, so that
		// what it comes back to is output this has already been over.
		result, tagStartsCheckedTo = p.dropTagStartsLeftAtTheEnd(
			result, tagStartsCheckedTo, runInputStart, runResultStart)
		matched := -1
		if isEndTag {
			matched = indexOfUnmatchedStart(units, starts, nStarts, q, nameEnd)
		}
		if matched >= 0 && lastDelimiterEnd <= starts[matched+startResultLen] {
			// The start tag's content goes with it, and so do the start tags
			// inside, which the text that went took with it.
			result = result[:starts[matched+startResultLen]]
			dropStart = starts[matched+startTagStart]
			nStarts = matched
			if len(result) < tagStartsCheckedTo {
				tagStartsCheckedTo = len(result)
			}
		} else if !isEndTag && nStarts+startFields <= len(starts) {
			starts[nStarts+startTagStart] = dropStart
			starts[nStarts+startNameStart] = q
			starts[nStarts+startNameEnd] = nameEnd
			starts[nStarts+startResultLen] = len(result)
			nStarts += startFields
		}
		pos = tagEnd + 1
		i = pos
		p.recordDroppedRange(dropStart, pos)
		result = p.appendSpaceIfJoinWouldMakeCommentDelimiter(result, units, pos)
	}
	// The rest holds no tag.  A '<' in it stays if a '>' follows it in this
	// chunk, since it opened no tag and nothing after it can change that, or if
	// HTML whitespace follows it, which starts no tag in any browser state.
	// Otherwise it is left dangling, and a later chunk could complete it, so it
	// goes.
	lastGt := lastIndexUnit(units, '>')
	if pos < n {
		runInputStart = pos
		runResultStart = len(result)
	}
	for c := pos; c < n; c++ {
		ch := units[c]
		if ch != '<' || c < lastGt ||
			(c+1 < n && isHtmlSpace(rune(units[c+1]))) {
			result = append(result, ch)
		} else {
			p.recordDroppedRange(c, c+1)
			result = p.appendSpaceIfJoinWouldMakeCommentDelimiter(result, units, c+1)
			runInputStart = c + 1
			runResultStart = len(result)
		}
	}
	// What the element's own end tag, or a later chunk, would finish into a tag
	// goes too.
	result, _ = p.dropTagStartsLeftAtTheEnd(
		result, tagStartsCheckedTo, runInputStart, runResultStart)
	p.reportDroppedRanges(elementName, units)
	return string(utf16.Decode(result))
}

// indexUnit returns the index of the first unit equal to want at or after
// from, or -1.
func indexUnit(units []uint16, from int, want uint16) int {
	for i := from; i < len(units); i++ {
		if units[i] == want {
			return i
		}
	}
	return -1
}

// lastIndexUnit returns the index of the last unit equal to want, or -1.
func lastIndexUnit(units []uint16, want uint16) int {
	for i := len(units) - 1; i >= 0; i-- {
		if units[i] == want {
			return i
		}
	}
	return -1
}

func appendUnits(dst, src []uint16) []uint16 {
	return append(dst, src...)
}

// indexOfUnmatchedStart returns where in starts the innermost unmatched start
// tag whose name is units[nameStart:nameEnd] sits, or -1.
func indexOfUnmatchedStart(units []uint16, starts []int, nStarts, nameStart, nameEnd int) int {
	nameLen := nameEnd - nameStart
	for k := nStarts - startFields; k >= 0; k -= startFields {
		start := starts[k+startNameStart]
		if starts[k+startNameEnd]-start == nameLen &&
			unitsRegionMatchesIgnoreCase(units, start, units, nameStart, nameLen) {
			return k
		}
	}
	return -1
}

// unitsRegionMatchesIgnoreCase reports whether the two ranges of UTF-16 code
// units match, ignoring ASCII case.
func unitsRegionMatchesIgnoreCase(a []uint16, aStart int, b []uint16, bStart, length int) bool {
	for i := 0; i < length; i++ {
		x, y := a[aStart+i], b[bStart+i]
		if x != y && toLowerUnit(x) != toLowerUnit(y) {
			return false
		}
	}
	return true
}

func toLowerUnit(u uint16) uint16 {
	if 'A' <= u && u <= 'Z' {
		return u + ('a' - 'A')
	}
	return u
}

// skipBeforeTagName skips what can lie between a tag's <, or its /, and its
// name.
func skipBeforeTagName(units []uint16, start, limit int) int {
	i := start
	for i < limit {
		ch := units[i]
		if !isHtmlSpace(rune(ch)) && !isPossiblyElidedCodeunit(rune(ch)) {
			break
		}
		i++
	}
	return i
}

// tagNameEnd returns where the tag name starting at nameStart ends, or -1 if
// what is there is not one.
func tagNameEnd(units []uint16, nameStart, limit int) int {
	if nameStart >= limit {
		return -1
	}
	if !isTagNameStart(rune(units[nameStart])) {
		return -1
	}
	for q := nameStart + 1; q < limit; q++ {
		ch := rune(units[q])
		if isTagNameChar(ch) {
			continue
		}
		if isHtmlSpace(ch) || ch == '/' || ch == '>' || isPossiblyElidedCodeunit(ch) {
			return q
		}
		return -1
	}
	return -1 // The chunk ends inside the name, so no '>' follows it.
}

func isTagNameStart(ch rune) bool {
	return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z')
}

func isTagNameChar(ch rune) bool {
	return isTagNameStart(ch) || ('0' <= ch && ch <= '9') ||
		ch == '-' || ch == '_' || ch == ':' || ch == '.'
}

// dropTagStartsLeftAtTheEnd removes the < of anything that a removal, or the
// end of the chunk, leaves able to open a tag.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) dropTagStartsLeftAtTheEnd(
	result []uint16, from, runInputStart, runResultStart int) ([]uint16, int) {
	limit := from
	if runResultStart > limit {
		limit = runResultStart
	}
	regionStart := len(result)
	for regionStart > limit && isTagRunChar(rune(result[regionStart-1])) {
		regionStart--
	}
	// What survives is written to the right of a cursor as the run is read, so
	// that the run is rewritten once rather than closed up around each '<'.
	w := len(result)
	after, afterThat := nothingUnit, nothingUnit
	for r := len(result) - 1; r >= regionStart; r-- {
		ch := result[r]
		if ch == '<' && startsTagName(after, afterThat) {
			lessThan := runInputStart + (r - runResultStart)
			p.recordDroppedRange(lessThan, lessThan+1)
		} else {
			w--
			result[w] = ch
			afterThat = after
			after = ch
		}
	}
	// What the dropped '<'s left behind is the region below the cursor,
	// which delete removes; a region with no drop is rewritten in place.
	result = append(result[:regionStart], result[w:]...)
	return result, len(result)
}

// nothingUnit stands for the end of the output in startsTagName.
const nothingUnit uint16 = 0

func isTagRunChar(ch rune) bool {
	return ch == '<' || ch == '/' || isTagNameChar(ch)
}

// startsTagName reports whether a tag name follows a <, where after and
// afterThat are the first two code units that survive after it.
func startsTagName(after, afterThat uint16) bool {
	if after == nothingUnit {
		return true
	}
	if after == '/' {
		return afterThat == nothingUnit || isTagNameStart(rune(afterThat))
	}
	return isTagNameStart(rune(after))
}

// lastCommentDelimiterEnd returns where the last <!-- or --> in
// units[start:end] ends, or -1 if it holds neither.
func lastCommentDelimiterEnd(units []uint16, start, end int) int {
	for i := end - 1; i > start; i-- {
		if units[i] == '-' && units[i-1] == '-' {
			if i+1 < end && units[i+1] == '>' {
				return i + 2
			}
			if i-3 >= start && units[i-2] == '!' && units[i-3] == '<' {
				return i + 1
			}
		}
	}
	return -1
}

// unseenUnit stands for a code unit in another chunk, which may be any
// character.
const unseenUnit uint16 = 0xFFFF

// appendSpaceIfJoinWouldMakeCommentDelimiter appends a space to result if the
// text from pos on would otherwise join what a removed range left before it
// into a <!-- or -->.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) appendSpaceIfJoinWouldMakeCommentDelimiter(
	result []uint16, units []uint16, pos int) []uint16 {
	n := len(units)
	r0 := unseenUnit
	if pos < n {
		r0 = units[pos]
	}
	r1 := unseenUnit
	if pos+1 < n {
		r1 = units[pos+1]
	}
	joins :=
		// "-->" split by the join, as "--" + ">" or as "-" + "->".
		(p.endsWith(result, "--") && (r0 == '>' || r0 == unseenUnit)) ||
			(p.endsWith(result, "-") &&
				(r0 == '-' || r0 == unseenUnit) && (r1 == '>' || r1 == unseenUnit)) ||
			// "<!--" the same way.  The third split, after the '<', cannot
			// happen: a '<' left before a removed range goes with it.
			(p.endsWith(result, "<!") &&
				(r0 == '-' || r0 == unseenUnit) && (r1 == '-' || r1 == unseenUnit)) ||
			(p.endsWith(result, "<!-") && (r0 == '-' || r0 == unseenUnit))
	if joins {
		result = append(result, ' ')
	}
	return result
}

// literalTextTailLength is the longest part of a comment delimiter that can
// precede a join.
const literalTextTailLength = 3

// endsWith reports whether the text emitted for this literal-content element so
// far ends with suffix, looking into literalTextTail for what an earlier chunk
// emitted.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) endsWith(result []uint16, suffix string) bool {
	resultLen := len(result)
	for k, n := 0, len(suffix); k < n; k++ {
		want := rune(suffix[n-1-k])
		var got rune
		if k < resultLen {
			got = rune(result[resultLen-1-k])
		} else {
			t := len(p.literalTextTail) - (k - resultLen) - 1
			if t < 0 {
				return false
			}
			got = rune(p.literalTextTail[t])
		}
		if got != want {
			return false
		}
	}
	return true
}

// rememberLiteralTextTail keeps the end of a chunk for endsWith to look back
// into.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) rememberLiteralTextTail(emitted string) {
	units := utf16.Encode([]rune(emitted))
	n := len(units)
	if n >= literalTextTailLength {
		p.literalTextTail = append(p.literalTextTail[:0], units[n-literalTextTailLength:]...)
		return
	}
	if n == 0 {
		return
	}
	tail := append(append([]uint16{}, p.literalTextTail...), units...)
	if len(tail) > literalTextTailLength {
		tail = tail[len(tail)-literalTextTailLength:]
	}
	p.literalTextTail = tail
}

// recordDroppedRange records one range removed from a literal-content text
// chunk.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) recordDroppedRange(start, end int) {
	if p.droppedTextListener == nil {
		return
	}
	n := p.nDroppedRanges
	// A range that covers ones already recorded replaces them: the text they
	// held went with it.
	for n >= 2 && p.droppedRanges[n-2] >= start && p.droppedRanges[n-1] <= end {
		n -= 2
	}
	if n+2 > len(p.droppedRanges) {
		newLen := 16
		if len(p.droppedRanges)*2 > newLen {
			newLen = len(p.droppedRanges) * 2
		}
		grown := make([]int, newLen)
		copy(grown, p.droppedRanges)
		p.droppedRanges = grown
	}
	p.droppedRanges[n] = start
	p.droppedRanges[n+1] = end
	p.nDroppedRanges = n + 2
}

// reportDroppedRanges reports the ranges removed from one chunk, in the order
// they lay.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) reportDroppedRanges(elementName string, units []uint16) {
	n := p.nDroppedRanges
	p.nDroppedRanges = 0
	// A '<' that a removal left able to open a tag is found after the text that
	// follows it has been looked at, so the ranges can be a little out of order.
	// Insertion sort, since they almost always are in it.
	for k := 2; k < n; k += 2 {
		start, end := p.droppedRanges[k], p.droppedRanges[k+1]
		j := k
		for j > 0 && p.droppedRanges[j-2] > start {
			p.droppedRanges[j] = p.droppedRanges[j-2]
			p.droppedRanges[j+1] = p.droppedRanges[j-1]
			j -= 2
		}
		p.droppedRanges[j] = start
		p.droppedRanges[j+1] = end
	}
	for k := 0; k < n; k += 2 {
		p.droppedTextListener.droppedText(
			elementName, string(utf16.Decode(units[p.droppedRanges[k]:p.droppedRanges[k+1]])))
	}
}

// isLiteralContentElement reports whether the text of an element kept as
// adjustedElementName reaches a browser as written, so that a tag in it would
// be a tag to the browser and stripTags has to run over it.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) isLiteralContentElement(adjustedElementName string) bool {
	if p.outIsLibraryRenderer {
		return emitsContentLiterally(safeName(adjustedElementName), p.inForeignContent)
	}
	return emitsContentLiterally(adjustedElementName, false)
}

// holdsTextAsForeignElement reports whether an element that the output parser
// inserts as SVG or MathML holds text although its HTML namesake does not by
// default.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) holdsTextAsForeignElement(
	elementName string, attrs []string) bool {
	if emitsContentLiterally(elementName, false) {
		return false
	}
	context := &p.outputForeignContent
	if templateContext := p.currentOutputTemplateForeignContent(); templateContext != nil {
		context = templateContext
	}
	return context.startTagUsesForeignContentRules(elementName, attrs)
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) openTag(elementName string, attrs []string) {
	p.openTagMode(elementName, attrs, openTagModeNormal)
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) openTagWithoutOutput(elementName string, attrs []string) {
	p.openTagMode(elementName, attrs, openTagModeSuppress)
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) openTagWithoutOutputWithInheritedTextGate(elementName string, attrs []string) {
	p.openTagMode(elementName, attrs, openTagModeSuppressInheritTextGate)
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) openTagWithoutOutputOrContent(elementName string, attrs []string) {
	p.openTagMode(elementName, attrs, openTagModeSuppressSubtree)
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) openTagWithSuppressedContent(elementName string, attrs []string) {
	p.openTagMode(elementName, attrs, openTagModeEmitSuppressSubtree)
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) openTablePartWithInheritedTextGate(elementName string, attrs []string) {
	p.openTagMode(elementName, attrs, openTagModeInheritTextGate)
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) isSuppressingOutputAndContent() bool {
	return p.suppressOutputAndContent
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) isSuppressingText() bool {
	return p.skipText
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) openReopenedTable(attrs []string) {
	p.openTagMode("table", attrs, openTagModeReopenedTable)
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) reopenedTableWasRenamed() bool {
	return p.lastReopenedTableWasRenamed
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) skippedLastTagAsAttributeless() bool {
	return p.lastTagSkippedAsAttributeless
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) openTagMode(elementName string, attrs []string, mode openTagMode) {
	usesPreparedStart := mode != openTagModeReopenedTable &&
		elementName == p.preparedElementName &&
		sameAttrs(attrs, p.preparedElementAttrs)
	p.lastOpenTagOutputName = ""
	p.lastOpenTagUsedForeignContentRules = false
	if !usesPreparedStart {
		p.lastOpenTagRetiredOutputSelect = false
		p.lastOpenTagRetiredInputSelect = false
	}
	p.lastReopenedTableWasRenamed = false
	if p.inKeptLiteralElement {
		p.lastTagSkippedAsAttributeless = false
		if usesPreparedStart {
			p.clearPreparedFormStart()
		}
		p.deferOpenTag(elementName)
		return
	}
	var policies *elementAndAttributePolicies
	adjustedElementName := ""
	hasAdjusted := false
	if usesPreparedStart {
		policies = p.preparedPolicies
		adjustedElementName = p.preparedAdjustedElementName
		hasAdjusted = p.preparedHasAdjustedElementName
		// The prepared start already applied the policies, which is why the
		// caller passed their result in place of its own list.
		attrs = p.preparedElementAttrs
		p.lastTagSkippedAsAttributeless = p.preparedSkippedAsAttributeless
		p.clearPreparedFormStart()
	} else {
		policies = p.elAndAttrPolicies[elementName]
		adjustedElementName, hasAdjusted, attrs = p.applyPolicies(elementName, attrs, policies)
		p.lastTagSkippedAsAttributeless = false
	}
	p.lastReopenedTableWasRenamed = mode == openTagModeReopenedTable &&
		hasAdjusted &&
		adjustedElementName != "table"
	if p.suppressOutputAndContent || mode == openTagModeSuppressSubtree {
		if !isVoidElement(elementName) {
			p.push(elementName, "", false)
			p.suppressOutputAndContent = true
			p.skipText = true
		}
		return
	}
	if hasAdjusted {
		if !p.lastTagSkippedAsAttributeless &&
			!(len(attrs) == 0 && policies.htmlTagSkipType.skipAvailability()) {
			inheritedTextGate := p.skipText
			ignoreNestedSelect := modeEmitsOutput(mode) &&
				p.prepareForSelectExit(adjustedElementName)
			inheritRetiredSelectTextGate := p.lastOpenTagRetiredInputSelect && p.skipText
			if ignoreNestedSelect {
				// The browser ignores an actual nested select start after it pops
				// the outer select.  A differently named input element mapped to
				// select still needs a logical entry for its own end tag.
				if elementName != "select" {
					p.deferOpenTag(elementName)
				}
				return
			}
			if mode == openTagModeNormal &&
				p.outputFormStartWouldBeIgnored(adjustedElementName, attrs) {
				// An element policy can introduce a form where the input parser has
				// no form start to ignore.  Do not serialize a start/end pair that a
				// browser would instead interpret as an ignored start followed by an
				// end that clears the existing pointer.
				p.deferOpenTag(elementName)
				return
			}
			if mode == openTagModeReopenedTable &&
				adjustedElementName == "table" &&
				!p.outputForeignContent.startTagUsesForeignContentRules(
					adjustedElementName, attrs) &&
				!(p.inForeignContent && !p.outputForeignContent.isInForeignContent()) {
				p.prepareOutputForHtmlStart(adjustedElementName, attrs)
			}
			if mode == openTagModeNormal ||
				mode == openTagModeEmitSuppressSubtree ||
				mode == openTagModeInheritTextGate ||
				(mode == openTagModeReopenedTable && adjustedElementName == "table") {
				p.writeOpenTag(policies, adjustedElementName, attrs)
				if inheritRetiredSelectTextGate {
					p.skipText = true
				}
				if mode == openTagModeInheritTextGate &&
					isHtmlTablePart(adjustedElementName) &&
					!p.lastOpenTagUsedForeignContentRules &&
					!isVoidElement(elementName) {
					// Outside a physical table a browser ignores these start tags, so
					// their ordinary structural text rules do not create containers.
					// Carry the gate from where their text lands, while retaining an
					// explicit rule on the author's current input name.
					p.skipText = inheritedTextGate || p.disallowedTextContainers[elementName]
				}
				if mode == openTagModeEmitSuppressSubtree {
					p.suppressOutputAndContent = true
					p.skipText = true
				}
			} else if !isVoidElement(elementName) {
				p.push(elementName, "", false)
				if mode != openTagModeSuppressInheritTextGate {
					p.skipText = p.disallowedTextContainers[elementName] ||
						(!p.allowedTextContainers[elementName] &&
							!p.holdsTextAsForeignElement(elementName, attrs)) ||
						// No tag is written for this element, so its text lands in
						// the nearest emitted element.  Text the policy disallows there
						// stays out: judging only by this element's gate let a
						// suppressed cell admit text into a form the policy disallows
						// text in, which the next pass then removed.
						(p.emittedContainerName != "" &&
							p.disallowedTextContainers[p.emittedContainerName]) ||
						// An emitted HTML breakout can leave the renderer's lexical
						// SVG/Math nesting open after the browser context has left it.
						// Text from a suppressed table part cannot be placed safely in
						// that stale lexical context, so fail closed for that text.
						// Inside an integration point the foreign root is still on the
						// browser's stack and HTML rules apply to what is inserted
						// there, so the text goes where it would in any HTML container.
						(p.inForeignContent &&
							!p.outputForeignContent.isInForeignContent() &&
							p.outputForeignContent.outermostForeignElementName() == "")
				}
			}
			return
		}
		// The element was allowed; it goes only because no attribute survived.
		p.lastTagSkippedAsAttributeless = true
	}
	p.deferOpenTag(elementName)
}

// prepareOutputForHtmlStart closes an output container that a browser would
// close before inserting adjustedElementName, while retaining its input names
// as dropped logical entries for later end tags and text-policy state.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) prepareOutputForHtmlStart(
	adjustedElementName string, attrs []string) {
	foreignElementsToClose :=
		p.outputForeignContent.foreignElementsPoppedByStartTag(adjustedElementName, attrs)
	if foreignElementsToClose != 0 {
		inputIndex := len(p.openElements) * 2
		for inputIndex > 0 && foreignElementsToClose != 0 {
			inputIndex -= 2
			if p.openElements[inputIndex/2].hasAdjusted {
				foreignElementsToClose--
			}
		}
		if foreignElementsToClose == 0 {
			p.retireOutputSuffixKeepingLogical(inputIndex)
		}
	}
	if adjustedElementName == "form" {
		for i := len(p.openElements)*2 - 1; i > 0; i -= 2 {
			if p.outputElementInForeignContent.get(i / 2) {
				continue
			}
			outputName := ""
			if p.openElements[i/2].hasAdjusted {
				outputName = p.openElements[i/2].adjustedName
			}
			if outputName == "p" {
				p.retireOutputSuffixKeepingLogical(i - 1)
				break
			}
			if isButtonScopeBoundary(outputName) {
				break
			}
		}
	}
	child := balancerMetadata.index(adjustedElementName)
	for {
		parentAdjustedIndex := -1
		for i := len(p.openElements)*2 - 1; i > 0; i -= 2 {
			if p.openElements[i/2].hasAdjusted {
				parentAdjustedIndex = i
				break
			}
		}
		if parentAdjustedIndex < 0 {
			return
		}
		parentName := p.openElements[parentAdjustedIndex/2].adjustedName
		parent := balancerMetadata.index(parentName)
		if balancerMetadata.canContain(parent, child) {
			return
		}
		p.retireOutputSuffixKeepingLogical(parentAdjustedIndex - 1)
	}
}

// isButtonScopeBoundary reports whether an HTML element bounds the scope in
// which a paragraph can end.
func isButtonScopeBoundary(name string) bool {
	switch name {
	case "applet", "button", "caption", "html", "marquee", "object",
		"table", "td", "template", "th":
		return true
	}
	return false
}

// retireOutputSuffixKeepingLogical retires an output suffix without consuming
// its logical input entries.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) retireOutputSuffixKeepingLogical(inputNameIndex int) {
	n := len(p.openElements) * 2
	retiredFormOffset := -1
	if p.retiredFormInputIndex >= inputNameIndex {
		retiredFormOffset = (p.retiredFormInputIndex - inputNameIndex) / 2
	}
	var logicalSuffix []string
	var suffixSuppression []bool
	for i := inputNameIndex; i < n; i += 2 {
		logicalSuffix = append(logicalSuffix, p.openElements[i/2].inputName)
		suffixSuppression = append(suffixSuppression, p.suppressionAfterOpen(i/2, n/2))
		if i+1 < n &&
			p.openElements[i/2].hasAdjusted &&
			p.openElements[i/2].adjustedName == "select" &&
			!p.outputElementInForeignContent.get(i/2) {
			p.lastOpenTagRetiredOutputSelect = true
		}
	}
	p.closeStackFromInputIndex(inputNameIndex)
	for i := 0; i < len(logicalSuffix); i++ {
		p.deferOpenTag(logicalSuffix[i])
		if i == retiredFormOffset {
			p.retiredFormInputIndex = len(p.openElements)*2 - 2
			p.deferRetiredFormToOutputFormatting()
		}
		p.suppressOutputAndContent = suffixSuppression[i]
		if p.suppressOutputAndContent {
			p.skipText = true
		}
	}
}

// suppressionAfterOpen returns the suppression state immediately after the open
// at depth.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) suppressionAfterOpen(depth, depthCount int) bool {
	if depth+1 < depthCount {
		return p.suppressOutputAndContentBeforeOpen.get(depth + 1)
	}
	return p.suppressOutputAndContent
}

// outputFormStartWouldBeIgnored reports whether the browser would ignore this
// policy-produced form start.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) outputFormStartWouldBeIgnored(
	adjustedElementName string, attrs []string) bool {
	return adjustedElementName == "form" &&
		p.outputForeignContent.formElementPointerIsSet() &&
		!p.outputForeignContent.startTagUsesForeignContentRules(
			adjustedElementName, attrs) &&
		!p.hasOpenOutputTemplateBelow(len(p.openElements)*2)
}

func (p *elementAndAttributePolicyBasedSanitizerPolicy) clearPreparedFormStart() {
	p.preparedElementName = ""
	p.preparedElementAttrs = nil
	p.preparedPolicies = nil
	p.preparedAdjustedElementName = ""
	p.preparedHasAdjustedElementName = false
	p.preparedSkippedAsAttributeless = false
}

// prepareForSelectExit prepares an emitted start that changes the HTML
// in-select insertion mode.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) prepareForSelectExit(adjustedElementName string) bool {
	htmlName := toLowerCase(adjustedElementName)
	exitsSelect := htmlName == "input" || htmlName == "keygen" ||
		htmlName == "select" || htmlName == "textarea"
	if !exitsSelect {
		return false
	}
	// Search the emitted stack for an HTML select instead of trusting the current
	// lexical namespace.  SVG and MathML roots written inside a select are
	// ignored by tree construction, although the lexical tracker enters them, so
	// an input after either root still exits the select.
	p.lastOpenTagRetiredOutputSelect = p.retireOutputSelectForHtmlStart()
	// A select start seen in the in-select insertion mode closes the open select
	// but is not reprocessed, so it produces no element of its own.
	return p.lastOpenTagRetiredOutputSelect && htmlName == "select"
}

// modeEmitsOutput reports whether this mode may serialize the adjusted start
// tag.
func modeEmitsOutput(mode openTagMode) bool {
	return mode == openTagModeNormal ||
		mode == openTagModeEmitSuppressSubtree ||
		mode == openTagModeInheritTextGate
}

// isHtmlTablePart reports whether HTML tree construction gives this local name
// table semantics.
func isHtmlTablePart(elementName string) bool {
	switch toLowerCase(elementName) {
	case "caption", "col", "colgroup", "table", "tbody", "td", "tfoot",
		"th", "thead", "tr":
		return true
	}
	return false
}

// applyPolicies applies the attribute and element policies for one start tag,
// removing disallowed attributes from attrs and returning the filtered slice,
// the adjusted element name, and whether the element is allowed at all.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) applyPolicies(
	elementName string, attrs []string, policies *elementAndAttributePolicies) (string, bool, []string) {
	if policies == nil {
		return "", false, attrs
	}
	for i := 0; i < len(attrs); i += 2 {
		name := attrs[i]
		attrPolicy, ok := policies.attrPolicies[name]
		if !ok {
			value := attrs[i+1]
			p.reportDiscardedAttribute(name, value)
			attrs = append(attrs[:i], attrs[i+2:]...)
			i -= 2
			continue
		}
		value := attrs[i+1]
		adjustedValue, ok := attrPolicy.apply(elementName, name, value)
		if !ok {
			p.reportDiscardedAttribute(name, value)
			attrs = append(attrs[:i], attrs[i+2:]...)
			i -= 2
			continue
		}
		attrs[i+1] = adjustedValue
	}
	// Now that we know which attributes are allowed, make sure the names are
	// unique.
	attrs = removeDuplicateAttributes(attrs)

	adjustedElementName, adjustedAttrs, ok := policies.elPolicy.apply(elementName, attrs)
	if ok {
		return canonicalElementName(adjustedElementName), true, adjustedAttrs
	}
	return "", false, attrs
}

// reportDiscardedAttribute reports an attribute-policy rejection without
// invoking user code.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) reportDiscardedAttribute(name, value string) {
	if p.discardedAttributeListener != nil {
		p.discardedAttributeListener.discardedAttribute(name, value)
	}
}

// closeTag handles an end tag.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) closeTag(elementName string) {
	n := len(p.openElements) * 2
	for i := n; i > 0; {
		i -= 2
		openElementName := p.openElements[i/2].inputName
		if elementName == openElementName {
			if p.retiredFormDefersToOutputFormatting &&
				p.retiredFormInputIndex == n-2 &&
				i == p.retiredFormInputIndex-2 &&
				balancerMetadata.resumable(balancerMetadata.index(canonicalElementName(elementName))) &&
				p.openElements[i/2].hasAdjusted &&
				balancerMetadata.resumable(balancerMetadata.index(canonicalElementName(
					p.openElements[i/2].adjustedName))) {
				// The serialized formatting element is outside the implied table,
				// but a browser's adoption-agency rules can put its fostered text
				// inside that formatting and its later text directly in the form.
				// Close the output formatting without consuming the logical form,
				// then make the form's own gate current again.
				p.closeRetiredFormTextContext()
				p.closeStackFromInputIndex(i)
				p.openRetiredFormTextContext()
				break
			}
			p.closeStackFromInputIndex(i)
			break
		}
	}
}

// closeStackFromInputIndex closes the output suffix for the exact input-name
// stack entry, including the entry itself.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) closeStackFromInputIndex(inputNameIndex int) {
	n := len(p.openElements) * 2
	// The original's stack interleaves each entry's input and adjusted names, so
	// its loop walks the adjusted-name slots from the top down to the entry's
	// own, closing every element above it and the entry itself.
	for j := n - 1; j > inputNameIndex; j -= 2 {
		if p.openElements[j/2].hasAdjusted {
			p.closeOutputElement(p.openElements[j/2].adjustedName, j)
		}
	}
	if p.retiredFormInputIndex >= inputNameIndex {
		p.retiredFormInputIndex = -1
		p.retiredFormDefersToOutputFormatting = false
	}
	depth := inputNameIndex / 2
	p.openElements = p.openElements[:depth]
	p.forgetIndexedOutputEntriesFrom(inputNameIndex)
	p.outputElementInForeignContent.clearRange(depth, n/2)
	p.skipText = p.skipTextBeforeOpen.get(depth)
	p.suppressOutputAndContent = p.suppressOutputAndContentBeforeOpen.get(depth)
	p.suppressOutputAndContentBeforeOpen.clearRange(depth, n/2)
	p.inKeptLiteralElement = p.inKeptLiteralBeforeOpen.get(depth)
	p.inKeptLiteralBeforeOpen.clearRange(depth, n/2)
	p.inKeptCdataElement = p.inKeptCdataBeforeOpen.get(depth)
	p.inForeignContent = p.inForeignContentBeforeOpen.get(depth)
	p.keptCdataElementName = p.keptCdataNameBeforeOpen[depth]
	p.emittedContainerName = p.outputContainerBeforeOpen[depth]
	p.outputContainerBeforeOpen = p.outputContainerBeforeOpen[:depth]
	p.keptCdataNameBeforeOpen = p.keptCdataNameBeforeOpen[:depth]
}

// writeOpenTag writes an allowed element with its surviving attributes.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) writeOpenTag(
	policies *elementAndAttributePolicies, adjustedElementName string, attrs []string) {
	p.lastOpenTagOutputName = adjustedElementName
	elementName := policies.elementName
	// Whether a close tag will come for this element depends on the name the
	// author wrote, which is the one the lexer and the tag balancer see, not on
	// the name the policy emitted it under.  The stack follows suit, so that
	// every entry on it is one a close tag can pop.
	if isVoidElement(elementName) {
		adjustedIsVoid := isVoidElement(adjustedElementName)
		p.processOutputStartTag(adjustedElementName, attrs, adjustedIsVoid)
		p.lastOpenTagUsedForeignContentRules =
			p.outputForeignContent.lastTagUsedForeignContentRules()
		p.out.openTag(adjustedElementName, attrs)
		if !adjustedIsVoid {
			// Renamed to an element that needs closing, which nothing upstream
			// will do: closed at once, so it does not swallow what follows.
			if adjustedElementName == "form" &&
				!p.lastOpenTagUsedForeignContentRules &&
				!p.hasOpenOutputTemplateBelow(len(p.openElements)*2) {
				p.outputForeignContent.markFormElementPointerSet()
			}
			p.processOutputEndTag(adjustedElementName)
			p.out.closeTag(adjustedElementName)
			if adjustedElementName == "form" &&
				!p.lastOpenTagUsedForeignContentRules &&
				!p.hasOpenOutputTemplateBelow(len(p.openElements)*2) {
				p.outputForeignContent.clearFormElementPointer()
			}
		}
		return
	}
	if isVoidElement(adjustedElementName) {
		// Renamed to a void element.  The close tag that comes for the input name
		// has nothing to close in the output, and the text between is not inside
		// the element there, so the gate stays as it was, as after a dropped
		// element.
		p.push(elementName, "", false)
		p.skipText = p.skipText || p.suppressesTextWhenDropped(elementName)
		p.processOutputStartTag(adjustedElementName, attrs, true)
		p.lastOpenTagUsedForeignContentRules =
			p.outputForeignContent.lastTagUsedForeignContentRules()
		p.out.openTag(adjustedElementName, attrs)
		return
	}
	p.push(elementName, adjustedElementName, true)
	// A kept element is the container for the text inside it.  Whether it may
	// hold text was said of the name the author wrote, which is the name the
	// builder's methods take, so that is the name judged.  An element the policy
	// emits under a name a browser reads literally, such as style, is held to the
	// same bar as one written under that name: text in it needs allowTextIn on
	// that name too.
	literal := p.isLiteralContentElement(adjustedElementName)
	p.skipText = p.disallowedTextContainers[elementName] ||
		(!p.allowedTextContainers[elementName] &&
			!p.holdsTextAsForeignElement(adjustedElementName, attrs)) ||
		(literal && !p.allowedTextContainers[adjustedElementName])
	enteringKeptCdata := literal && !p.skipText
	if !p.inKeptCdataElement && enteringKeptCdata {
		p.keptCdataElementName = adjustedElementName
		p.literalTextTail = nil
	}
	p.inKeptLiteralElement = p.inKeptLiteralElement || literal
	p.inKeptCdataElement = p.inKeptCdataElement || enteringKeptCdata
	// Judged before this element is in foreign content itself: a browser parses
	// the content of an svg or math element as markup, but the element's own tag
	// sits in whatever contains it.
	p.inForeignContent = p.inForeignContent ||
		foreignContentRootElementNames[adjustedElementName]
	opensHtmlTemplate := p.opensHtmlOutputTemplate(elementName, adjustedElementName, attrs)
	if opensHtmlTemplate {
		// Preserve the legacy conservative tracker at the template boundary,
		// while freezing any parent template context for later restoration.
		p.outputForeignContent.processStartTag(adjustedElementName, attrs, false)
	} else {
		p.processOutputStartTag(adjustedElementName, attrs, false)
	}
	p.lastOpenTagUsedForeignContentRules =
		p.outputForeignContent.lastTagUsedForeignContentRules()
	p.outputElementInForeignContent.setBit(
		len(p.openElements)-1,
		p.lastOpenTagUsedForeignContentRules)
	if isFormScopeOutputBoundary(
		adjustedElementName, p.lastOpenTagUsedForeignContentRules) {
		p.formScopeOutputEntries.add(len(p.openElements)*2 - 1)
	}
	p.out.openTag(adjustedElementName, attrs)
	p.emittedNestingDepth++
	p.emittedContainerName = adjustedElementName
	if opensHtmlTemplate {
		p.pushOutputTemplateForeignContent()
	}
	if adjustedElementName == "form" &&
		!p.lastOpenTagUsedForeignContentRules &&
		!p.hasOpenOutputTemplateBelow(len(p.openElements)*2-1) {
		p.outputForeignContent.markFormElementPointerSet()
	}
}

// closeOutputElement writes an end tag and keeps the modeled output form
// pointer in sync.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) closeOutputElement(
	adjustedElementName string, stackIndex int) {
	elementIsForeign := p.outputElementInForeignContent.get(stackIndex / 2)
	closesHtmlTemplate := p.closesActiveHtmlOutputTemplate(adjustedElementName, elementIsForeign)
	if closesHtmlTemplate {
		p.outputForeignContent.processEndTag(adjustedElementName)
	} else {
		p.processOutputEndTag(adjustedElementName)
	}
	p.out.closeTag(adjustedElementName)
	p.emittedNestingDepth--
	if closesHtmlTemplate {
		p.popOutputTemplateForeignContent()
	}
	if adjustedElementName == "form" &&
		!elementIsForeign &&
		!p.hasOpenOutputTemplateBelow(stackIndex) {
		p.outputForeignContent.clearFormElementPointer()
	}
}

// hasOpenOutputTemplateBelow reports whether an emitted template remains below
// stackIndex.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) hasOpenOutputTemplateBelow(stackIndex int) bool {
	for i := 1; i < stackIndex; i += 2 {
		if !p.outputElementInForeignContent.get(i/2) &&
			p.openElements[i/2].hasAdjusted &&
			p.openElements[i/2].adjustedName == "template" {
			return true
		}
	}
	return false
}

// outputFormIsBlockedByTableScope reports whether an emitted table keeps the
// output pointer's form out of scope.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) outputFormIsBlockedByTableScope() bool {
	sawTable := false
	for i := len(p.openElements)*2 - 1; i > 0; i -= 2 {
		if p.outputElementInForeignContent.get(i / 2) {
			continue
		}
		if !p.openElements[i/2].hasAdjusted {
			continue
		}
		adjustedElementName := p.openElements[i/2].adjustedName
		if adjustedElementName == "table" {
			sawTable = true
		} else if adjustedElementName == "form" {
			return sawTable
		}
	}
	return false
}

// deferOpenTag pushes a dropped element so its end tag still closes what it
// opened.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) deferOpenTag(elementName string) {
	if !isVoidElement(elementName) {
		p.push(elementName, "", false)
		// A dropped element is not a container in the output, so the gate stays
		// as it was -- unless the element's content must not surface as text.
		p.skipText = p.skipText || p.suppressesTextWhenDropped(elementName)
	}
}

// push pushes an element onto openElements, remembering the gates in effect
// before it so that closeTag can restore them.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) push(
	elementName, adjustedElementName string, hasAdjusted bool) {
	depth := len(p.openElements)
	p.skipTextBeforeOpen.setBit(depth, p.skipText)
	p.inKeptLiteralBeforeOpen.setBit(depth, p.inKeptLiteralElement)
	p.suppressOutputAndContentBeforeOpen.setBit(depth, p.suppressOutputAndContent)
	p.inKeptCdataBeforeOpen.setBit(depth, p.inKeptCdataElement)
	p.inForeignContentBeforeOpen.setBit(depth, p.inForeignContent)
	p.keptCdataNameBeforeOpen = append(p.keptCdataNameBeforeOpen, p.keptCdataElementName)
	p.outputContainerBeforeOpen = append(p.outputContainerBeforeOpen, p.emittedContainerName)
	p.outputElementInForeignContent.clear(depth)
	p.openElements = append(p.openElements, openElementEntry{
		inputName:    elementName,
		adjustedName: adjustedElementName,
		hasAdjusted:  hasAdjusted,
	})
	if hasAdjusted && isTableScopeOutputName(adjustedElementName) {
		p.tableScopeOutputEntries.add(len(p.openElements)*2 - 1)
	}
}

// isTableScopeOutputName reports the output names formStartTagUsesTableRules
// decides on.
func isTableScopeOutputName(adjustedElementName string) bool {
	switch adjustedElementName {
	case "table", "caption", "select", "td", "template", "th":
		return true
	}
	return false
}

// isFormScopeOutputBoundary reports whether an emitted element bounds the scope
// of an HTML form end tag.
func isFormScopeOutputBoundary(adjustedElementName string, usesForeignContentRules bool) bool {
	return usesForeignContentRules ||
		adjustedElementName == "applet" ||
		adjustedElementName == "caption" ||
		adjustedElementName == "html" ||
		adjustedElementName == "marquee" ||
		adjustedElementName == "object" ||
		adjustedElementName == "select" ||
		adjustedElementName == "table" ||
		adjustedElementName == "td" ||
		adjustedElementName == "template" ||
		adjustedElementName == "th"
}

// forgetIndexedOutputEntriesFrom drops the indexed output entries at or above
// stackIndex.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) forgetIndexedOutputEntriesFrom(stackIndex int) {
	for !p.tableScopeOutputEntries.isEmpty() &&
		p.tableScopeOutputEntries.getLast() >= stackIndex {
		p.tableScopeOutputEntries.removeLast()
	}
	for !p.formScopeOutputEntries.isEmpty() &&
		p.formScopeOutputEntries.getLast() >= stackIndex {
		p.formScopeOutputEntries.removeLast()
	}
}

// suppressesTextWhenDropped reports whether text directly inside a dropped
// elementName is suppressed rather than emitted where the element was: its
// content is never meant to be read as text, or the policy disallowed text in
// it.
func (p *elementAndAttributePolicyBasedSanitizerPolicy) suppressesTextWhenDropped(elementName string) bool {
	return skippableElementContent[elementName] || p.disallowedTextContainers[elementName]
}

// removeDuplicateAttributes removes attributes with the same name, keeping the
// first, as browsers do.
func removeDuplicateAttributes(attrs []string) []string {
	firstLetterMask := 0
	n := len(attrs)
	// attrs[:k] contains the non-duplicate parts of attrs that have been
	// processed thus far.
	k := 0
attrLoop:
	for i := 0; i < n; i += 2 {
		name := attrs[i]

		if len(name) == 0 {
			continue attrLoop
		}

		firstCharIndex := int(name[0]) - 'a'
		// Don't be O(n**2) in the common case by checking whether the first
		// letter has been seen on any other attribute.
		if 0 <= firstCharIndex && firstCharIndex < 26 {
			firstCharBit := 1 << uint(firstCharIndex)
			if firstLetterMask&firstCharBit == 0 {
				firstLetterMask |= firstCharBit
				// Preserve the attribute.
				if k != i {
					attrs[k] = name
					attrs[k+1] = attrs[i+1]
				}
				k += 2
				continue attrLoop
			}
		}
		// Look for a duplicate.  attrs alternates names and values, so step by two
		// to compare against names only; comparing against a value would drop an
		// attribute whose name matches an earlier value.
		for j := k - 2; j >= 0; j -= 2 {
			if attrs[j] == name {
				continue attrLoop
			}
		}

		// Preserve the attribute.
		if k != i {
			attrs[k] = name
			attrs[k+1] = attrs[i+1]
		}
		k += 2
	}
	return attrs[:k]
}

// sameAttrs reports whether a and b are the same attribute list: the one the
// original hands to every part of the pipeline as a single mutable list, so an
// open call can be matched to the prepared start that shares it.
//
// A nil or empty list the caller made is a different list from an empty one
// that was handed in, even though both hold nothing, so the identity is the
// address of the backing array and nothing else.
func sameAttrs(a, b []string) bool {
	if a == nil || b == nil {
		return false
	}
	return attrsIdentity(a) == attrsIdentity(b)
}

// attrsIdentity returns an identity for an attribute list, distinguishing lists
// that live at different addresses.
func attrsIdentity(a []string) uintptr {
	return reflect.ValueOf(a).Pointer()
}
