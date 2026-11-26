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
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
// FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitizer

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// skippableElementContent holds the elements whose dropped start tag also
// drops their content, because that content is not prose.
var skippableElementContent = newStringSet(
	"script", "style", "noscript", "nostyle", "noembed", "noframes",
	"iframe", "object", "frame", "frameset", "title")

// openTagMode says how a start tag reaches the output: as itself, with no
// output, or with its content suppressed as well.
type openTagMode int

const (
	modeNormal openTagMode = iota
	modeReopenedTable
	modeSuppress
	modeSuppressInheritTextGate
	modeSuppressSubtree
	modeEmitSuppressSubtree
	modeInheritTextGate
)

// modeEmitsOutput reports whether the mode may serialize the adjusted start
// tag.
func (m openTagMode) emitsOutput() bool {
	return m == modeNormal || m == modeEmitSuppressSubtree || m == modeInheritTextGate
}

// discardedAttributeListener is told exactly which input attributes an
// attribute policy rejects.
type discardedAttributeListener interface {
	discardedAttribute(name, value string)
}

// sanitizerPolicy applies element and attribute policies to the events of a
// document and writes the events it keeps to an output receiver.
type sanitizerPolicy struct {
	elAndAttrPolicies map[string]*elementAndAttributePolicies
	// allowedTextContainers holds the elements whose text content is kept.
	allowedTextContainers map[string]bool
	// disallowedTextContainers holds the elements whose text content is
	// dropped even where the element itself is kept.
	disallowedTextContainers map[string]bool
	out                      StreamEventReceiver

	// skipText is true where text is not allowed.
	skipText bool
	// inKeptLiteralElement is true inside an element the output emits
	// literally.
	inKeptLiteralElement bool
	// inKeptCdataElement is true inside such an element whose text is kept.
	inKeptCdataElement bool
	// keptCdataElementName is the name of that element.
	keptCdataElementName *string
	// inForeignContent is true inside an emitted SVG or MathML root.
	inForeignContent bool
	// outputForeignContent is the browser tree-construction context for the
	// tags actually emitted.
	outputForeignContent *foreignContentContext
	// outputTemplateForeignContents holds the exact contexts inside retained,
	// emitted HTML template elements.
	outputTemplateForeignContents []*foreignContentContext
	// outputTemplateForeignContentDepths holds the output depth at each
	// corresponding retained HTML template start.
	outputTemplateForeignContentDepths intVector
	// literalTextTail keeps the end of the last emitted literal chunk.
	literalTextTail string
	// openElementStack holds, for each open input element, its input name and
	// then the name the output uses, which is nil where nothing was emitted.
	openElementStack []*string
	// tableScopeOutputEntries holds the stack indices of the emitted output
	// names that bound table scope.
	tableScopeOutputEntries intVector
	// formScopeOutputEntries holds the stack indices of the emitted output
	// names that bound the scope of a form end tag.
	formScopeOutputEntries intVector

	skipTextBeforeOpen                 bitSet
	inKeptLiteralBeforeOpen            bitSet
	suppressOutputAndContentBeforeOpen bitSet
	// suppressOutputAndContent is true inside a subtree the balancer cannot
	// serialize safely.
	suppressOutputAndContent      bool
	inKeptCdataBeforeOpen         bitSet
	inForeignContentBeforeOpen    bitSet
	outputElementInForeignContent bitSet
	keptCdataNameBeforeOpen       []*string

	// outIsLibraryRenderer says whether the output is this library's
	// renderer, which substitutes some element names.
	outIsLibraryRenderer bool
	// droppedTextListener is told about filtered literal content; it is nil
	// while nobody is listening.
	droppedTextListener droppedTextListener
	// discardedAttributeListener is told exactly which input attributes an
	// attribute policy rejects.
	discardedAttributeListener discardedAttributeListener

	outputElementNameForLastOpenTagValue              *string
	outputElementForLastOpenTagUsedForeignContentFlag bool
	outputSelectRetiredForLastOpenTagFlag             bool
	inputSelectRetiredForLastOpenTagFlag              bool
	// outputNestingDepthValue is the number of non-void elements currently
	// open in the emitted event stream.
	outputNestingDepthValue int
	// outputContainerElementNameValue is the innermost non-void element
	// currently open in the emitted event stream.
	outputContainerElementNameValue *string
	// outputContainerBeforeOpen holds the output container before each
	// logical entry on openElementStack.
	outputContainerBeforeOpen []*string

	reopenedTableWasRenamedFlag bool

	// preparedElementName and the fields that follow hold a policy result
	// prepared so that output table context can be balanced first.
	preparedElementName            *string
	preparedElementAttrs           *[]string
	preparedPolicies               *elementAndAttributePolicies
	preparedAdjustedElementName    *string
	preparedSkippedAsAttributeless bool

	// retiredFormInputIndex is the stack index of a logical form entry kept
	// after its output was closed, or -1.
	retiredFormInputIndex int
	// retiredFormDefersToOutputFormatting says whether retained output
	// formatting supplies the current text gate.
	retiredFormDefersToOutputFormatting bool

	skippedLastTagAsAttributelessFlag bool

	// unmatchedStarts and the fields that follow are scratch space for
	// stripTags.
	unmatchedStarts []int
	droppedRanges   []int
	nDroppedRanges  int
}

// maxUnmatchedStarts bounds the start tags stripTags remembers.
const maxUnmatchedStarts = 64

// The fields stripTags keeps for an unmatched start tag.
const (
	startTagStart  = 0
	startNameStart = 1
	startNameEnd   = 2
	startResultLen = 3
	startFields    = 4
)

// literalTextTailLength is the longest part of a comment delimiter that can
// precede a join.
const literalTextTailLength = 3

// newSanitizerPolicy returns a policy that writes the events it keeps to out.
func newSanitizerPolicy(
	out StreamEventReceiver,
	elAndAttrPolicies map[string]*elementAndAttributePolicies,
	allowedTextContainers, disallowedTextContainers map[string]bool,
) *sanitizerPolicy {
	policies := make(map[string]*elementAndAttributePolicies, len(elAndAttrPolicies))
	for name, p := range elAndAttrPolicies {
		policies[name] = p
	}
	sink := out
	for {
		wrapper, ok := sink.(interface{ underlyingReceiver() StreamEventReceiver })
		if !ok {
			break
		}
		sink = wrapper.underlyingReceiver()
	}
	_, isRenderer := sink.(*StreamRenderer)
	return &sanitizerPolicy{
		elAndAttrPolicies:        policies,
		allowedTextContainers:    copyStringSet(allowedTextContainers),
		disallowedTextContainers: copyStringSet(disallowedTextContainers),
		out:                      out,
		skipText:                 true,
		outputForeignContent:     newForeignContentContext(),
		outIsLibraryRenderer:     isRenderer,
		retiredFormInputIndex:    -1,
	}
}

// copyStringSet returns a copy of the set.
func copyStringSet(set map[string]bool) map[string]bool {
	out := make(map[string]bool, len(set))
	for s, on := range set {
		if on {
			out[s] = true
		}
	}
	return out
}

// OpenDocument starts a document.
func (p *sanitizerPolicy) OpenDocument() {
	p.skipText = false
	p.inKeptLiteralElement = false
	p.suppressOutputAndContent = false
	p.inKeptCdataElement = false
	p.keptCdataElementName = nil
	p.inForeignContent = false
	p.outputForeignContent = newForeignContentContext()
	p.outputTemplateForeignContents = p.outputTemplateForeignContents[:0]
	p.outputTemplateForeignContentDepths.clear()
	p.literalTextTail = ""
	p.droppedTextListener = nil
	p.discardedAttributeListener = nil
	p.outputElementNameForLastOpenTagValue = nil
	p.outputElementForLastOpenTagUsedForeignContentFlag = false
	p.outputSelectRetiredForLastOpenTagFlag = false
	p.inputSelectRetiredForLastOpenTagFlag = false
	p.outputNestingDepthValue = 0
	p.outputContainerElementNameValue = nil
	p.clearPreparedFormStart()
	p.retiredFormInputIndex = -1
	p.retiredFormDefersToOutputFormatting = false
	p.skippedLastTagAsAttributelessFlag = false
	p.reopenedTableWasRenamedFlag = false
	p.openElementStack = p.openElementStack[:0]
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
	p.out.OpenDocument()
}

// CloseDocument closes what is open and ends the document.
func (p *sanitizerPolicy) CloseDocument() {
	for i := len(p.openElementStack) - 1; i >= 0; i -= 2 {
		if tagNameToClose := p.openElementStack[i]; tagNameToClose != nil {
			p.closeOutputElement(*tagNameToClose, i)
		}
	}
	p.openElementStack = p.openElementStack[:0]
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
	p.keptCdataElementName = nil
	p.inForeignContent = false
	p.outputElementNameForLastOpenTagValue = nil
	p.outputElementForLastOpenTagUsedForeignContentFlag = false
	p.outputSelectRetiredForLastOpenTagFlag = false
	p.inputSelectRetiredForLastOpenTagFlag = false
	p.outputNestingDepthValue = 0
	p.outputContainerElementNameValue = nil
	p.outputContainerBeforeOpen = p.outputContainerBeforeOpen[:0]
	p.clearPreparedFormStart()
	p.retiredFormInputIndex = -1
	p.retiredFormDefersToOutputFormatting = false
	p.reopenedTableWasRenamedFlag = false
	p.outputTemplateForeignContents = p.outputTemplateForeignContents[:0]
	p.outputTemplateForeignContentDepths.clear()
	p.out.CloseDocument()
}

// reportDroppedTextTo sends the literal content the policy filters out to
// listener, or to nobody.
func (p *sanitizerPolicy) reportDroppedTextTo(listener droppedTextListener) {
	p.droppedTextListener = listener
}

// reportDiscardedAttributesTo sends the attributes the policies reject to
// listener, or to nobody.
func (p *sanitizerPolicy) reportDiscardedAttributesTo(listener discardedAttributeListener) {
	p.discardedAttributeListener = listener
}

func (p *sanitizerPolicy) outputElementNameForLastOpenTag() *string {
	return p.outputElementNameForLastOpenTagValue
}

func (p *sanitizerPolicy) outputElementForLastOpenTagUsedForeignContentRules() bool {
	return p.outputElementForLastOpenTagUsedForeignContentFlag
}

func (p *sanitizerPolicy) outputSelectRetiredForLastOpenTag() bool {
	return p.outputSelectRetiredForLastOpenTagFlag
}

func (p *sanitizerPolicy) inputSelectRetiredForLastOpenTag() bool {
	return p.inputSelectRetiredForLastOpenTagFlag
}

func (p *sanitizerPolicy) hasOpenHtmlOutputSelect() bool {
	for k := p.tableScopeOutputEntries.size() - 1; k >= 0; k-- {
		i := p.tableScopeOutputEntries.get(k)
		if p.outputElementInForeignContent.get(i / 2) {
			continue
		}
		adjustedElementName := p.openElementStack[i]
		if nameIs(adjustedElementName, "template") {
			return false
		}
		if nameIs(adjustedElementName, "select") {
			return true
		}
	}
	return false
}

func (p *sanitizerPolicy) hasOpenHtmlOutputListItem() bool {
	return p.hasOpenHtmlOutputElement("li")
}

func (p *sanitizerPolicy) hasOpenHtmlOutputList() bool {
	return p.hasOpenHtmlOutputElement("ol") || p.hasOpenHtmlOutputElement("ul")
}

func (p *sanitizerPolicy) hasOpenHtmlOutputElement(elementName string) bool {
	outputContainer := p.outputContainerElementNameValue
	for i := len(p.openElementStack) - 1; i > 0 && outputContainer != nil; i -= 2 {
		if !nameIs(p.openElementStack[i], *outputContainer) {
			continue
		}
		if !p.outputElementInForeignContent.get(i/2) && *outputContainer == elementName {
			return true
		}
		outputContainer = p.outputContainerBeforeOpen[i/2]
	}
	return false
}

func (p *sanitizerPolicy) outputNestingDepth() int {
	if p.suppressOutputAndContent {
		if depth := len(p.openElementStack) / 2; depth > p.outputNestingDepthValue {
			return depth
		}
	}
	return p.outputNestingDepthValue
}

func (p *sanitizerPolicy) outputContainerElementName() *string {
	return p.outputContainerElementNameValue
}

func (p *sanitizerPolicy) supportsPushedOutTableOperations() bool { return true }

func (p *sanitizerPolicy) formStartTagUsesTableRules() bool {
	for k := p.tableScopeOutputEntries.size() - 1; k >= 0; k-- {
		i := p.tableScopeOutputEntries.get(k)
		adjustedElementName := p.openElementStack[i]
		if nameIs(adjustedElementName, "table") {
			return true
		}
		if p.outputElementInForeignContent.get(i / 2) {
			continue
		}
		return false
	}
	return false
}

func (p *sanitizerPolicy) outputFormElementPointerIsSet() bool {
	return p.outputForeignContent.formElementPointerIsSet()
}

func (p *sanitizerPolicy) openRetiredFormTextContext() {
	if p.retiredFormInputIndex >= 0 || !p.disallowedTextContainers["form"] {
		return
	}
	p.deferOpenTag("form")
	p.retiredFormInputIndex = len(p.openElementStack) - 2
	p.deferRetiredFormToOutputFormatting()
}

// deferRetiredFormToOutputFormatting lets retained formatting around the
// fostered text apply its own gate.
func (p *sanitizerPolicy) deferRetiredFormToOutputFormatting() {
	inputIndex := p.retiredFormInputIndex
	if inputIndex < 0 {
		return
	}
	depth := inputIndex / 2
	outputContainer := p.outputContainerBeforeOpen[depth]
	if outputContainer == nil ||
		!htmlElementTables().resumable(htmlElementTables().indexForName(canonicalElementName(*outputContainer))) {
		p.retiredFormDefersToOutputFormatting = false
		return
	}
	p.skipText = p.skipTextBeforeOpen.get(depth)
	p.retiredFormDefersToOutputFormatting = true
}

func (p *sanitizerPolicy) pushOutTableAroundRetiredForm() bool {
	if p.retiredFormInputIndex < 0 || p.retiredFormInputIndex != len(p.openElementStack)-2 {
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
		if nameIs(p.openElementStack[adjustedIndex], "table") {
			tableInputIndex = adjustedIndex - 1
		}
		break
	}
	if tableInputIndex < 0 {
		return false
	}
	p.closeStackFromInputIndex(tableInputIndex)
	p.deferOpenTag("form")
	p.retiredFormInputIndex = len(p.openElementStack) - 2
	p.deferRetiredFormToOutputFormatting()
	return true
}

func (p *sanitizerPolicy) closeRetiredFormTextContext() bool {
	inputIndex := p.retiredFormInputIndex
	if inputIndex < 0 || inputIndex+1 >= len(p.openElementStack) ||
		!nameIs(p.openElementStack[inputIndex], "form") ||
		p.openElementStack[inputIndex+1] != nil {
		p.retiredFormInputIndex = -1
		p.retiredFormDefersToOutputFormatting = false
		return false
	}
	depth := inputIndex / 2
	depthCount := len(p.openElementStack) / 2
	outerSkipText := p.skipTextBeforeOpen.get(depth)
	p.openElementStack = append(p.openElementStack[:inputIndex], p.openElementStack[inputIndex+2:]...)
	p.keptCdataNameBeforeOpen = append(p.keptCdataNameBeforeOpen[:depth], p.keptCdataNameBeforeOpen[depth+1:]...)
	p.outputContainerBeforeOpen = append(p.outputContainerBeforeOpen[:depth], p.outputContainerBeforeOpen[depth+1:]...)
	removeBitAt(&p.skipTextBeforeOpen, depth, depthCount)
	removeBitAt(&p.inKeptLiteralBeforeOpen, depth, depthCount)
	removeBitAt(&p.suppressOutputAndContentBeforeOpen, depth, depthCount)
	removeBitAt(&p.inKeptCdataBeforeOpen, depth, depthCount)
	removeBitAt(&p.inForeignContentBeforeOpen, depth, depthCount)
	removeBitAt(&p.outputElementInForeignContent, depth, depthCount)
	for k := 0; k < p.tableScopeOutputEntries.size(); k++ {
		if adjustedIndex := p.tableScopeOutputEntries.get(k); adjustedIndex > inputIndex {
			p.tableScopeOutputEntries.set(k, adjustedIndex-2)
		}
	}
	for k := 0; k < p.formScopeOutputEntries.size(); k++ {
		if adjustedIndex := p.formScopeOutputEntries.get(k); adjustedIndex > inputIndex {
			p.formScopeOutputEntries.set(k, adjustedIndex-2)
		}
	}
	if depth == depthCount-1 {
		p.skipText = outerSkipText
	} else {
		p.skipTextBeforeOpen.setTo(depth, outerSkipText)
	}
	p.retiredFormInputIndex = -1
	p.retiredFormDefersToOutputFormatting = false
	return true
}

func (p *sanitizerPolicy) hasRetiredFormTextContext() bool {
	return p.retiredFormInputIndex >= 0
}

func (p *sanitizerPolicy) retiredFormTextContextAllowsEndTag() bool {
	return p.retiredFormInputIndex < 0 || p.formScopeOutputEntries.isEmpty() ||
		p.formScopeOutputEntries.getLast() < p.retiredFormInputIndex
}

// removeBitAt removes one logical depth from a parallel stack bit set.
func removeBitAt(bits *bitSet, index, size int) {
	for i := index; i+1 < size; i++ {
		bits.setTo(i, bits.get(i+1))
	}
	bits.clear(size - 1)
}

func (p *sanitizerPolicy) retireOutputSelectForHtmlStart() bool {
	p.inputSelectRetiredForLastOpenTagFlag = false
	for k := p.tableScopeOutputEntries.size() - 1; k >= 0; k-- {
		i := p.tableScopeOutputEntries.get(k)
		if p.outputElementInForeignContent.get(i / 2) {
			continue
		}
		adjustedElementName := p.openElementStack[i]
		if nameIs(adjustedElementName, "template") {
			return false
		}
		if nameIs(adjustedElementName, "select") {
			inputNameIndex := i - 1
			if nameIs(p.openElementStack[inputNameIndex], "select") {
				p.closeStackFromInputIndex(inputNameIndex)
				p.inputSelectRetiredForLastOpenTagFlag = true
			} else {
				p.retireOutputSuffixKeepingLogical(inputNameIndex)
			}
			return true
		}
	}
	return false
}

func (p *sanitizerPolicy) retireOutputTableForForm(allowInputTable bool) bool {
	n := len(p.openElementStack)
	tableInputIndex := -1
	for i := n - 1; i > 0; i -= 2 {
		adjustedElementName := p.openElementStack[i]
		if nameIs(adjustedElementName, "table") {
			if !allowInputTable && nameIs(p.openElementStack[i-1], "table") {
				return false
			}
			tableInputIndex = i - 1
			break
		}
		if adjustedElementName != nil && !p.outputElementInForeignContent.get(i/2) &&
			(*adjustedElementName == "caption" || *adjustedElementName == "select" ||
				*adjustedElementName == "td" || *adjustedElementName == "template" ||
				*adjustedElementName == "th") {
			return false
		}
	}
	if tableInputIndex < 0 {
		return false
	}
	var logicalDescendants []*string
	var descendantSuppression []bool
	for i := tableInputIndex + 2; i < n; i += 2 {
		logicalDescendants = append(logicalDescendants, p.openElementStack[i])
		descendantSuppression = append(descendantSuppression, p.suppressionAfterOpen(i/2, n/2))
	}
	if nameIs(p.openElementStack[tableInputIndex], "table") {
		p.retireInputTableAtIndex(tableInputIndex)
	} else {
		p.closeStackFromInputIndex(tableInputIndex)
	}
	for i, name := range logicalDescendants {
		if name != nil {
			p.deferOpenTag(*name)
		}
		p.suppressOutputAndContent = descendantSuppression[i]
		if p.suppressOutputAndContent {
			p.skipText = true
		}
	}
	return true
}

// retireInputTableAtIndex closes an input table's output while keeping a
// dropped logical entry.
func (p *sanitizerPolicy) retireInputTableAtIndex(tableInputIndex int) {
	n := len(p.openElementStack)
	tableDepth := tableInputIndex / 2
	descendantDepth := tableDepth + 1
	hasDescendant := tableInputIndex+2 < n
	tableSkipText := p.skipTextBeforeOpen.get(tableDepth) ||
		p.suppressesTextWhenDropped(nameOf(p.openElementStack[tableInputIndex]))
	tableSuppressOutputAndContent := p.suppressOutputAndContent
	tableInKeptLiteral := p.inKeptLiteralElement
	tableInKeptCdata := p.inKeptCdataElement
	tableInForeignContent := p.inForeignContent
	tableKeptCdataName := p.keptCdataElementName
	if hasDescendant {
		tableSuppressOutputAndContent = p.suppressOutputAndContentBeforeOpen.get(descendantDepth)
		tableInKeptLiteral = p.inKeptLiteralBeforeOpen.get(descendantDepth)
		tableInKeptCdata = p.inKeptCdataBeforeOpen.get(descendantDepth)
		tableInForeignContent = p.inForeignContentBeforeOpen.get(descendantDepth)
		tableKeptCdataName = p.keptCdataNameBeforeOpen[descendantDepth]
	}
	for j := n - 1; j > tableInputIndex; j -= 2 {
		if tagNameToClose := p.openElementStack[j]; tagNameToClose != nil {
			p.closeOutputElement(*tagNameToClose, j)
		}
	}
	p.openElementStack = p.openElementStack[:tableInputIndex+2]
	p.openElementStack[tableInputIndex+1] = nil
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
	p.outputContainerElementNameValue = p.outputContainerBeforeOpen[tableDepth]
	p.outputContainerBeforeOpen = p.outputContainerBeforeOpen[:descendantDepth]
	p.keptCdataNameBeforeOpen = p.keptCdataNameBeforeOpen[:descendantDepth]
}

func (p *sanitizerPolicy) prepareForFormStart(attrs *[]string) bool {
	p.prepareForStartTag("form", attrs)
	return p.preparedFormStartWillEmitAsHtml()
}

func (p *sanitizerPolicy) isInKeptLiteralElement() bool {
	return p.inKeptLiteralElement
}

func (p *sanitizerPolicy) preparedFormStartWillEmitAsHtml() bool {
	return nameIs(p.preparedAdjustedElementName, "form") &&
		!p.preparedSkippedAsAttributeless &&
		!p.outputForeignContent.startTagUsesForeignContentRules(
			*p.preparedAdjustedElementName, *p.preparedElementAttrs) &&
		!p.hasOpenOutputTemplateBelow(len(p.openElementStack))
}

func (p *sanitizerPolicy) prepareForStartTag(elementName string, attrs *[]string) *string {
	p.outputSelectRetiredForLastOpenTagFlag = false
	p.inputSelectRetiredForLastOpenTagFlag = false
	if p.preparedElementAttrs != nil {
		panic("a start tag is already prepared")
	}
	policies := p.elAndAttrPolicies[elementName]
	adjustedElementName := p.applyPolicies(elementName, attrs, policies)
	skippedAsAttributeless := adjustedElementName != nil && len(*attrs) == 0 &&
		policies.htmlTagSkipType.skipAvailability()
	name := elementName
	p.preparedElementName = &name
	p.preparedElementAttrs = attrs
	p.preparedPolicies = policies
	p.preparedAdjustedElementName = adjustedElementName
	p.preparedSkippedAsAttributeless = skippedAsAttributeless
	if skippedAsAttributeless {
		return nil
	}
	return adjustedElementName
}

func (p *sanitizerPolicy) discardPreparedFormStart() {
	p.clearPreparedFormStart()
}

func (p *sanitizerPolicy) clearFormPointerWithBalancedPair() bool {
	if !p.outputForeignContent.formElementPointerIsSet() ||
		p.hasOpenOutputTemplateBelow(len(p.openElementStack)) ||
		!p.outputFormIsBlockedByTableScope() {
		return false
	}
	noAttrs := []string{}
	p.processOutputStartTag("form", noAttrs, false)
	p.out.OpenTag("form", noAttrs)
	p.processOutputEndTag("form")
	p.out.CloseTag("form")
	p.outputForeignContent.clearFormElementPointer()
	return true
}

func (p *sanitizerPolicy) isOutputInForeignContent() bool {
	return p.outputForeignContent.isInForeignContent()
}

func (p *sanitizerPolicy) outputForeignContentRootName() string {
	return p.outputForeignContent.outermostForeignElementName()
}

func (p *sanitizerPolicy) outputStartTagUsesForeignContentRules(elementName string, attrs []string) bool {
	return p.outputForeignContent.startTagUsesForeignContentRules(elementName, attrs)
}

// outputTemplateStartTagUsesForeignContentRules reports whether this start
// would be foreign in retained HTML template contents.
func (p *sanitizerPolicy) outputTemplateStartTagUsesForeignContentRules(elementName string, attrs []string) bool {
	context := p.currentOutputTemplateForeignContent()
	return context != nil && context.startTagUsesForeignContentRules(elementName, attrs)
}

func (p *sanitizerPolicy) currentOutputTemplateForeignContent() *foreignContentContext {
	if n := len(p.outputTemplateForeignContents); n != 0 {
		return p.outputTemplateForeignContents[n-1]
	}
	return nil
}

// opensHtmlOutputTemplate reports whether a retained input template starts an
// actual HTML template.
func (p *sanitizerPolicy) opensHtmlOutputTemplate(inputElementName, adjustedElementName string, attrs []string) bool {
	if inputElementName != "template" || adjustedElementName != "template" {
		return false
	}
	parent := p.currentOutputTemplateForeignContent()
	if parent == nil {
		parent = p.outputForeignContent
	}
	return !parent.startTagUsesForeignContentRules(adjustedElementName, attrs)
}

func (p *sanitizerPolicy) processOutputStartTag(elementName string, attrs []string, selfClosing bool) {
	p.outputForeignContent.processStartTag(elementName, attrs, selfClosing)
	if templateContext := p.currentOutputTemplateForeignContent(); templateContext != nil {
		templateContext.processStartTag(elementName, attrs, selfClosing)
	}
}

func (p *sanitizerPolicy) processOutputEndTag(elementName string) {
	p.outputForeignContent.processEndTag(elementName)
	if templateContext := p.currentOutputTemplateForeignContent(); templateContext != nil {
		templateContext.processEndTag(elementName)
	}
}

func (p *sanitizerPolicy) pushOutputTemplateForeignContent() {
	p.outputTemplateForeignContents = append(p.outputTemplateForeignContents, newForeignContentContext())
	p.outputTemplateForeignContentDepths.add(p.outputNestingDepthValue)
}

func (p *sanitizerPolicy) closesActiveHtmlOutputTemplate(adjustedElementName string, elementIsForeign bool) bool {
	return adjustedElementName == "template" && !elementIsForeign &&
		!p.outputTemplateForeignContentDepths.isEmpty() &&
		p.outputTemplateForeignContentDepths.getLast() == p.outputNestingDepthValue
}

func (p *sanitizerPolicy) popOutputTemplateForeignContent() {
	p.outputTemplateForeignContents = p.outputTemplateForeignContents[:len(p.outputTemplateForeignContents)-1]
	p.outputTemplateForeignContentDepths.removeLast()
}

func (p *sanitizerPolicy) outputStartTagUsesHtmlIntegrationPointRules(elementName string, attrs []string) bool {
	return p.outputForeignContent.isInForeignContent() &&
		!p.outputForeignContent.startTagUsesForeignContentRules(elementName, attrs) &&
		p.outputForeignContent.foreignElementsPoppedByStartTag(elementName, attrs) == 0
}

// Text writes a text node where the policy allows text.
func (p *sanitizerPolicy) Text(textChunk string) {
	if !p.skipText && !p.suppressOutputAndContent {
		if p.inKeptCdataElement {
			if p.keptCdataElementName == nil {
				panic("missing literal-content element")
			}
			filtered := textChunk
			if strings.IndexByte(textChunk, '<') >= 0 {
				filtered = p.stripTags(textChunk, *p.keptCdataElementName)
			}
			p.rememberLiteralTextTail(filtered)
			p.out.Text(filtered)
		} else {
			p.out.Text(textChunk)
		}
	}
}

// stripTags removes from literal content anything a browser would read as a
// tag or comment, so that the content of a kept raw-text element cannot
// escape it.
func (p *sanitizerPolicy) stripTags(text, elementName string) string {
	length := len(text)
	result := make([]byte, 0, length)
	starts := p.unmatchedStarts
	if starts == nil {
		starts = make([]int, maxUnmatchedStarts*startFields)
		p.unmatchedStarts = starts
	}
	nStarts := 0
	lastDelimiterEnd := 0
	pos := 0
	runInputStart, runResultStart := 0, 0
	tagStartsCheckedTo := 0
	i := 0
	for i < length {
		rel := strings.IndexByte(text[i:], '<')
		if rel < 0 {
			break
		}
		tagStart := i + rel
		q := skipBeforeTagName(text, tagStart+1, length)
		isEndTag := q < length && text[q] == '/'
		if isEndTag {
			q = skipBeforeTagName(text, q+1, length)
		}
		nameEnd := tagNameEnd(text, q, length)
		if nameEnd < 0 {
			i = tagStart + 1
			continue
		}
		tagEnd := nameEnd
		if !(nameEnd < length && text[nameEnd] == '>') {
			rel := strings.IndexByte(text[nameEnd:], '>')
			if rel < 0 {
				break // No '<' from here on starts a tag.
			}
			tagEnd = nameEnd + rel
		}
		if pos < tagStart {
			delimiterEnd := lastCommentDelimiterEnd(text, pos, tagStart)
			runInputStart = pos
			runResultStart = len(result)
			result = append(result, text[pos:tagStart]...)
			if delimiterEnd >= 0 {
				lastDelimiterEnd = len(result) - (tagStart - delimiterEnd)
			}
		}
		dropStart := tagStart
		for len(result) > 0 && result[len(result)-1] == '<' {
			result = result[:len(result)-1]
			dropStart--
		}
		result, tagStartsCheckedTo = p.dropTagStartsLeftAtTheEnd(
			result, tagStartsCheckedTo, runInputStart, runResultStart)
		matched := -1
		if isEndTag {
			matched = indexOfUnmatchedStart(text, starts, nStarts, q, nameEnd)
		}
		if matched >= 0 && lastDelimiterEnd <= starts[matched+startResultLen] {
			result = result[:starts[matched+startResultLen]]
			dropStart = starts[matched+startTagStart]
			nStarts = matched
			if len(result) < tagStartsCheckedTo {
				tagStartsCheckedTo = len(result)
			}
		} else if !isEndTag && nStarts < len(starts) {
			starts[nStarts+startTagStart] = dropStart
			starts[nStarts+startNameStart] = q
			starts[nStarts+startNameEnd] = nameEnd
			starts[nStarts+startResultLen] = len(result)
			nStarts += startFields
		}
		pos = tagEnd + 1
		i = pos
		p.recordDroppedRange(dropStart, pos)
		result = p.appendSpaceIfJoinWouldMakeCommentDelimiter(result, text, pos)
	}
	lastGt := strings.LastIndexByte(text, '>')
	if pos < length {
		runInputStart = pos
		runResultStart = len(result)
	}
	for c := pos; c < length; {
		ch, size := utf8.DecodeRuneInString(text[c:])
		if ch != '<' || c < lastGt ||
			(c+1 < length && isHtmlSpace(rune(text[c+1]))) {
			result = append(result, text[c:c+size]...)
		} else {
			p.recordDroppedRange(c, c+1)
			result = p.appendSpaceIfJoinWouldMakeCommentDelimiter(result, text, c+1)
			runInputStart = c + 1
			runResultStart = len(result)
		}
		c += size
	}
	result, _ = p.dropTagStartsLeftAtTheEnd(result, tagStartsCheckedTo, runInputStart, runResultStart)
	p.reportDroppedRanges(elementName, text)
	return string(result)
}

// indexOfUnmatchedStart returns the remembered start tag with the given name,
// or -1.
func indexOfUnmatchedStart(text string, starts []int, nStarts, nameStart, nameEnd int) int {
	nameLen := nameEnd - nameStart
	for k := nStarts - startFields; k >= 0; k -= startFields {
		start := starts[k+startNameStart]
		if starts[k+startNameEnd]-start == nameLen &&
			regionMatchesIgnoreCase(text, start, text, nameStart, nameLen) {
			return k
		}
	}
	return -1
}

// skipBeforeTagName skips the characters a browser ignores between "<" and a
// tag name.
func skipBeforeTagName(text string, start, limit int) int {
	i := start
	for i < limit {
		ch, size := utf8.DecodeRuneInString(text[i:])
		if !isHtmlSpace(ch) && !isPossiblyElidedCodeunit(ch) {
			break
		}
		i += size
	}
	return i
}

// tagNameEnd returns the end of the tag name that starts at nameStart, or -1
// if no tag name does.
func tagNameEnd(text string, nameStart, limit int) int {
	if nameStart >= limit {
		return -1
	}
	if !isTagNameStart(rune(text[nameStart])) {
		return -1
	}
	for q := nameStart + 1; q < limit; {
		ch, size := utf8.DecodeRuneInString(text[q:])
		if isTagNameChar(ch) {
			q += size
			continue
		}
		if isHtmlSpace(ch) || ch == '/' || ch == '>' || isPossiblyElidedCodeunit(ch) {
			return q
		}
		return -1
	}
	return -1 // The chunk ends inside the name, so no '>' follows it.
}

// isTagNameStart reports whether a tag name can start with ch.
func isTagNameStart(ch rune) bool {
	return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z')
}

// isTagNameChar reports whether a tag name can go on with ch.
func isTagNameChar(ch rune) bool {
	return isTagNameStart(ch) || ('0' <= ch && ch <= '9') ||
		ch == '-' || ch == '_' || ch == ':' || ch == '.'
}

// dropTagStartsLeftAtTheEnd removes the "<" characters that the end of the
// chunk leaves looking like the start of a tag.
func (p *sanitizerPolicy) dropTagStartsLeftAtTheEnd(
	result []byte, from, runInputStart, runResultStart int,
) ([]byte, int) {
	limit := from
	if runResultStart > limit {
		limit = runResultStart
	}
	regionStart := len(result)
	for regionStart > limit && isTagRunChar(rune(result[regionStart-1])) {
		regionStart--
	}
	w := len(result)
	after, afterThat := nothingChar, nothingChar
	for r := len(result) - 1; r >= regionStart; r-- {
		ch := rune(result[r])
		if ch == '<' && startsTagName(after, afterThat) {
			lessThan := runInputStart + (r - runResultStart)
			p.recordDroppedRange(lessThan, lessThan+1)
		} else {
			w--
			result[w] = byte(ch)
			afterThat = after
			after = ch
		}
	}
	result = append(result[:regionStart], result[w:]...)
	return result, len(result)
}

// nothingChar stands for the absence of a character.
const nothingChar rune = 0

// isTagRunChar reports whether ch can be part of a tag that the output ends
// inside.
func isTagRunChar(ch rune) bool {
	return ch == '<' || ch == '/' || isTagNameChar(ch)
}

// startsTagName reports whether what follows a "<" could start a tag name.
func startsTagName(after, afterThat rune) bool {
	if after == nothingChar {
		return true
	}
	if after == '/' {
		return afterThat == nothingChar || isTagNameStart(afterThat)
	}
	return isTagNameStart(after)
}

// lastCommentDelimiterEnd returns the end of the last comment delimiter in
// text between start and end, or -1.
func lastCommentDelimiterEnd(text string, start, end int) int {
	for i := end - 1; i > start; i-- {
		if text[i] == '-' && text[i-1] == '-' {
			if i+1 < end && text[i+1] == '>' {
				return i + 2
			}
			if i-3 >= start && text[i-2] == '!' && text[i-3] == '<' {
				return i + 1
			}
		}
	}
	return -1
}

// unseenChar stands for a character in another chunk, which may be any
// character.
const unseenChar rune = 0xffff

// appendSpaceIfJoinWouldMakeCommentDelimiter keeps the text on either side of
// a removal from joining up into a comment delimiter.
func (p *sanitizerPolicy) appendSpaceIfJoinWouldMakeCommentDelimiter(
	result []byte, text string, pos int,
) []byte {
	length := len(text)
	r0, r1 := unseenChar, unseenChar
	if pos < length {
		r0 = rune(text[pos])
	}
	if pos+1 < length {
		r1 = rune(text[pos+1])
	}
	joins := (p.endsWith(result, "--") && (r0 == '>' || r0 == unseenChar)) ||
		(p.endsWith(result, "-") && (r0 == '-' || r0 == unseenChar) && (r1 == '>' || r1 == unseenChar)) ||
		(p.endsWith(result, "<!") && (r0 == '-' || r0 == unseenChar) && (r1 == '-' || r1 == unseenChar)) ||
		(p.endsWith(result, "<!-") && (r0 == '-' || r0 == unseenChar))
	if joins {
		result = append(result, ' ')
	}
	return result
}

// endsWith reports whether the text emitted so far, including the tail of the
// previous chunk, ends with the suffix.
func (p *sanitizerPolicy) endsWith(result []byte, suffix string) bool {
	resultLen := len(result)
	for k, n := 0, len(suffix); k < n; k++ {
		want := suffix[n-1-k]
		var got byte
		if k < resultLen {
			got = result[resultLen-1-k]
		} else {
			t := len(p.literalTextTail) - (k - resultLen) - 1
			if t < 0 {
				return false
			}
			got = p.literalTextTail[t]
		}
		if got != want {
			return false
		}
	}
	return true
}

// rememberLiteralTextTail keeps the end of a chunk for endsWith to look back
// into.
func (p *sanitizerPolicy) rememberLiteralTextTail(emitted string) {
	n := len(emitted)
	if n >= literalTextTailLength {
		p.literalTextTail = emitted[n-literalTextTailLength:]
	} else if n != 0 {
		tail := p.literalTextTail + emitted
		if len(tail) <= literalTextTailLength {
			p.literalTextTail = tail
		} else {
			p.literalTextTail = tail[len(tail)-literalTextTailLength:]
		}
	}
}

// recordDroppedRange records one range removed from a literal-content text
// chunk.
func (p *sanitizerPolicy) recordDroppedRange(start, end int) {
	if p.droppedTextListener == nil {
		return
	}
	n := p.nDroppedRanges
	for n >= 2 && p.droppedRanges[n-2] >= start && p.droppedRanges[n-1] <= end {
		n -= 2
	}
	for n+2 > len(p.droppedRanges) {
		grown := 16
		if 2*len(p.droppedRanges) > grown {
			grown = 2 * len(p.droppedRanges)
		}
		ranges := make([]int, grown)
		copy(ranges, p.droppedRanges)
		p.droppedRanges = ranges
	}
	p.droppedRanges[n] = start
	p.droppedRanges[n+1] = end
	p.nDroppedRanges = n + 2
}

// reportDroppedRanges reports the ranges removed from one chunk, in the order
// they lay.
func (p *sanitizerPolicy) reportDroppedRanges(elementName, text string) {
	n := p.nDroppedRanges
	p.nDroppedRanges = 0
	ranges := p.droppedRanges[:n]
	sort.Stable(&rangePairs{ranges})
	for k := 0; k < n; k += 2 {
		p.droppedTextListener.droppedText(elementName, text[ranges[k]:ranges[k+1]])
	}
}

// rangePairs sorts a flat list of start and end offsets by start.
type rangePairs struct {
	ranges []int
}

func (r *rangePairs) Len() int { return len(r.ranges) / 2 }

func (r *rangePairs) Less(i, j int) bool { return r.ranges[2*i] < r.ranges[2*j] }

func (r *rangePairs) Swap(i, j int) {
	r.ranges[2*i], r.ranges[2*j] = r.ranges[2*j], r.ranges[2*i]
	r.ranges[2*i+1], r.ranges[2*j+1] = r.ranges[2*j+1], r.ranges[2*i+1]
}

// isLiteralContentElement reports whether the output emits the content of the
// element as it is.
func (p *sanitizerPolicy) isLiteralContentElement(adjustedElementName string) bool {
	if p.outIsLibraryRenderer {
		return emitsContentLiterally(safeName(adjustedElementName), p.inForeignContent)
	}
	return emitsContentLiterally(adjustedElementName, false)
}

// holdsTextAsForeignElement reports whether the output element holds its text
// as SVG or MathML content.
func (p *sanitizerPolicy) holdsTextAsForeignElement(elementName string, attrs []string) bool {
	if emitsContentLiterally(elementName, false) {
		return false
	}
	context := p.currentOutputTemplateForeignContent()
	if context == nil {
		context = p.outputForeignContent
	}
	return context.startTagUsesForeignContentRules(elementName, attrs)
}

// OpenTag applies the policies to a start tag and writes what it allows.
func (p *sanitizerPolicy) OpenTag(elementName string, attrs []string) {
	p.openTag(elementName, &attrs, modeNormal)
}

func (p *sanitizerPolicy) openTagWithoutOutput(elementName string, attrs *[]string) {
	p.openTag(elementName, attrs, modeSuppress)
}

func (p *sanitizerPolicy) openTagWithoutOutputWithInheritedTextGate(elementName string, attrs *[]string) {
	p.openTag(elementName, attrs, modeSuppressInheritTextGate)
}

func (p *sanitizerPolicy) openTagWithoutOutputOrContent(elementName string, attrs *[]string) {
	p.openTag(elementName, attrs, modeSuppressSubtree)
}

func (p *sanitizerPolicy) openTagWithSuppressedContent(elementName string, attrs *[]string) {
	p.openTag(elementName, attrs, modeEmitSuppressSubtree)
}

func (p *sanitizerPolicy) openTablePartWithInheritedTextGate(elementName string, attrs *[]string) {
	p.openTag(elementName, attrs, modeInheritTextGate)
}

func (p *sanitizerPolicy) isSuppressingOutputAndContent() bool {
	return p.suppressOutputAndContent
}

func (p *sanitizerPolicy) isSuppressingText() bool {
	return p.skipText
}

func (p *sanitizerPolicy) openReopenedTable(attrs *[]string) {
	p.openTag("table", attrs, modeReopenedTable)
}

func (p *sanitizerPolicy) reopenedTableWasRenamed() bool {
	return p.reopenedTableWasRenamedFlag
}

func (p *sanitizerPolicy) openTag(elementName string, attrs *[]string, mode openTagMode) {
	usesPreparedStart := mode != modeReopenedTable &&
		nameIs(p.preparedElementName, elementName) && attrs == p.preparedElementAttrs
	p.outputElementNameForLastOpenTagValue = nil
	p.outputElementForLastOpenTagUsedForeignContentFlag = false
	if !usesPreparedStart {
		p.outputSelectRetiredForLastOpenTagFlag = false
		p.inputSelectRetiredForLastOpenTagFlag = false
	}
	p.reopenedTableWasRenamedFlag = false
	if p.inKeptLiteralElement {
		p.skippedLastTagAsAttributelessFlag = false
		if usesPreparedStart {
			p.clearPreparedFormStart()
		}
		p.deferOpenTag(elementName)
		return
	}
	var policies *elementAndAttributePolicies
	var adjustedElementName *string
	if usesPreparedStart {
		policies = p.preparedPolicies
		adjustedElementName = p.preparedAdjustedElementName
		p.skippedLastTagAsAttributelessFlag = p.preparedSkippedAsAttributeless
		p.clearPreparedFormStart()
	} else {
		policies = p.elAndAttrPolicies[elementName]
		adjustedElementName = p.applyPolicies(elementName, attrs, policies)
		p.skippedLastTagAsAttributelessFlag = false
	}
	p.reopenedTableWasRenamedFlag = mode == modeReopenedTable &&
		adjustedElementName != nil && *adjustedElementName != "table"
	if p.suppressOutputAndContent || mode == modeSuppressSubtree {
		if !isVoidElement(elementName) {
			p.push(elementName, nil)
			p.suppressOutputAndContent = true
			p.skipText = true
		}
		return
	}
	if adjustedElementName != nil {
		if !p.skippedLastTagAsAttributelessFlag &&
			!(len(*attrs) == 0 && policies.htmlTagSkipType.skipAvailability()) {
			inheritedTextGate := p.skipText
			ignoreNestedSelect := mode.emitsOutput() && p.prepareForSelectExit(*adjustedElementName)
			inheritRetiredSelectTextGate := p.inputSelectRetiredForLastOpenTagFlag && p.skipText
			if ignoreNestedSelect {
				if elementName != "select" {
					p.deferOpenTag(elementName)
				}
				return
			}
			if mode == modeNormal && p.outputFormStartWouldBeIgnored(*adjustedElementName, *attrs) {
				p.deferOpenTag(elementName)
				return
			}
			if mode == modeReopenedTable && *adjustedElementName == "table" &&
				!p.outputForeignContent.startTagUsesForeignContentRules(*adjustedElementName, *attrs) &&
				!(p.inForeignContent && !p.outputForeignContent.isInForeignContent()) {
				p.prepareOutputForHtmlStart(*adjustedElementName, *attrs)
			}
			if mode == modeNormal || mode == modeEmitSuppressSubtree || mode == modeInheritTextGate ||
				(mode == modeReopenedTable && *adjustedElementName == "table") {
				p.writeOpenTag(policies, *adjustedElementName, attrs)
				if inheritRetiredSelectTextGate {
					p.skipText = true
				}
				if mode == modeInheritTextGate && isHtmlTablePart(*adjustedElementName) &&
					!p.outputElementForLastOpenTagUsedForeignContentFlag && !isVoidElement(elementName) {
					p.skipText = inheritedTextGate || p.disallowedTextContainers[elementName]
				}
				if mode == modeEmitSuppressSubtree {
					p.suppressOutputAndContent = true
					p.skipText = true
				}
			} else if !isVoidElement(elementName) {
				p.push(elementName, nil)
				if mode != modeSuppressInheritTextGate {
					p.skipText = p.disallowedTextContainers[elementName] ||
						(!p.allowedTextContainers[elementName] &&
							!p.holdsTextAsForeignElement(elementName, *attrs)) ||
						(p.outputContainerElementNameValue != nil &&
							p.disallowedTextContainers[*p.outputContainerElementNameValue]) ||
						(p.inForeignContent && !p.outputForeignContent.isInForeignContent() &&
							p.outputForeignContent.outermostForeignElementName() == "")
				}
			}
			return
		}
		p.skippedLastTagAsAttributelessFlag = true
	}
	p.deferOpenTag(elementName)
}

// prepareOutputForHtmlStart closes the output elements that an HTML start tag
// would close in a browser, so that what is emitted nests as the input did.
func (p *sanitizerPolicy) prepareOutputForHtmlStart(adjustedElementName string, attrs []string) {
	foreignElementsToClose := p.outputForeignContent.foreignElementsPoppedByStartTag(adjustedElementName, attrs)
	if foreignElementsToClose != 0 {
		inputIndex := len(p.openElementStack)
		for inputIndex > 0 && foreignElementsToClose != 0 {
			inputIndex -= 2
			if p.openElementStack[inputIndex+1] != nil {
				foreignElementsToClose--
			}
		}
		if foreignElementsToClose == 0 {
			p.retireOutputSuffixKeepingLogical(inputIndex)
		}
	}
	if adjustedElementName == "form" {
		for i := len(p.openElementStack) - 1; i > 0; i -= 2 {
			if p.outputElementInForeignContent.get(i / 2) {
				continue
			}
			outputName := p.openElementStack[i]
			if nameIs(outputName, "p") {
				p.retireOutputSuffixKeepingLogical(i - 1)
				break
			}
			if outputName != nil && isButtonScopeBoundary(*outputName) {
				break
			}
		}
	}
	metadata := htmlElementTables()
	child := metadata.indexForName(adjustedElementName)
	for {
		parentAdjustedIndex := -1
		for i := len(p.openElementStack) - 1; i > 0; i -= 2 {
			if p.openElementStack[i] != nil {
				parentAdjustedIndex = i
				break
			}
		}
		if parentAdjustedIndex < 0 {
			return
		}
		parentName := *p.openElementStack[parentAdjustedIndex]
		parent := metadata.indexForName(parentName)
		if metadata.canContain(parent, child) {
			return
		}
		p.retireOutputSuffixKeepingLogical(parentAdjustedIndex - 1)
	}
}

// isButtonScopeBoundary reports whether an HTML element bounds the scope in
// which a paragraph can end.
func isButtonScopeBoundary(name string) bool {
	switch name {
	case "applet", "button", "caption", "html", "marquee", "object", "table", "td", "template", "th":
		return true
	}
	return false
}

// retireOutputSuffixKeepingLogical retires an output suffix without consuming
// its logical input entries.
func (p *sanitizerPolicy) retireOutputSuffixKeepingLogical(inputNameIndex int) {
	n := len(p.openElementStack)
	retiredFormOffset := -1
	if p.retiredFormInputIndex >= inputNameIndex {
		retiredFormOffset = (p.retiredFormInputIndex - inputNameIndex) / 2
	}
	var logicalSuffix []*string
	var suffixSuppression []bool
	for i := inputNameIndex; i < n; i += 2 {
		logicalSuffix = append(logicalSuffix, p.openElementStack[i])
		suffixSuppression = append(suffixSuppression, p.suppressionAfterOpen(i/2, n/2))
		if i+1 < n && nameIs(p.openElementStack[i+1], "select") &&
			!p.outputElementInForeignContent.get(i/2) {
			p.outputSelectRetiredForLastOpenTagFlag = true
		}
	}
	p.closeStackFromInputIndex(inputNameIndex)
	for i, name := range logicalSuffix {
		if name != nil {
			p.deferOpenTag(*name)
		}
		if i == retiredFormOffset {
			p.retiredFormInputIndex = len(p.openElementStack) - 2
			p.deferRetiredFormToOutputFormatting()
		}
		p.suppressOutputAndContent = suffixSuppression[i]
		if p.suppressOutputAndContent {
			p.skipText = true
		}
	}
}

// suppressionAfterOpen is the suppression state immediately after the open at
// depth.
func (p *sanitizerPolicy) suppressionAfterOpen(depth, depthCount int) bool {
	if depth+1 < depthCount {
		return p.suppressOutputAndContentBeforeOpen.get(depth + 1)
	}
	return p.suppressOutputAndContent
}

// outputFormStartWouldBeIgnored reports whether the browser would ignore this
// policy-produced form start.
func (p *sanitizerPolicy) outputFormStartWouldBeIgnored(adjustedElementName string, attrs []string) bool {
	return adjustedElementName == "form" &&
		p.outputForeignContent.formElementPointerIsSet() &&
		!p.outputForeignContent.startTagUsesForeignContentRules(adjustedElementName, attrs) &&
		!p.hasOpenOutputTemplateBelow(len(p.openElementStack))
}

func (p *sanitizerPolicy) clearPreparedFormStart() {
	p.preparedElementName = nil
	p.preparedElementAttrs = nil
	p.preparedPolicies = nil
	p.preparedAdjustedElementName = nil
	p.preparedSkippedAsAttributeless = false
}

// prepareForSelectExit prepares an emitted start that changes the HTML
// in-select insertion mode.
func (p *sanitizerPolicy) prepareForSelectExit(adjustedElementName string) bool {
	htmlName := lowerCase(adjustedElementName)
	exitsSelect := htmlName == "input" || htmlName == "keygen" ||
		htmlName == "select" || htmlName == "textarea"
	if !exitsSelect {
		return false
	}
	p.outputSelectRetiredForLastOpenTagFlag = p.retireOutputSelectForHtmlStart()
	return p.outputSelectRetiredForLastOpenTagFlag && htmlName == "select"
}

// isHtmlTablePart reports whether HTML tree construction gives this local
// name table semantics.
func isHtmlTablePart(elementName string) bool {
	switch lowerCase(elementName) {
	case "caption", "col", "colgroup", "table", "tbody", "td", "tfoot", "th", "thead", "tr":
		return true
	}
	return false
}

func (p *sanitizerPolicy) skippedLastTagAsAttributeless() bool {
	return p.skippedLastTagAsAttributelessFlag
}

// applyPolicies applies the attribute policies to attrs, in place, and then
// the element policy, and returns the name the output should use.
func (p *sanitizerPolicy) applyPolicies(
	elementName string, attrs *[]string, policies *elementAndAttributePolicies,
) *string {
	if policies == nil {
		return nil
	}
	list := *attrs
	k := 0
	for i := 0; i+1 < len(list); i += 2 {
		name, value := list[i], list[i+1]
		attrPolicy, ok := policies.attrPolicies[name]
		if !ok {
			p.reportDiscardedAttribute(name, value)
			continue
		}
		adjustedValue, allowed := attrPolicy.ApplyAttribute(elementName, name, value)
		if !allowed {
			p.reportDiscardedAttribute(name, value)
			continue
		}
		list[k], list[k+1] = name, adjustedValue
		k += 2
	}
	list = list[:k]
	list = removeDuplicateAttributes(list)
	*attrs = list
	adjustedElementName, out, allowed := policies.elPolicy.ApplyElement(elementName, list)
	*attrs = out
	if !allowed {
		return nil
	}
	canon := canonicalElementName(adjustedElementName)
	return &canon
}

// reportDiscardedAttribute reports an attribute-policy rejection without
// invoking user code.
func (p *sanitizerPolicy) reportDiscardedAttribute(name, value string) {
	if p.discardedAttributeListener != nil {
		p.discardedAttributeListener.discardedAttribute(name, value)
	}
}

// CloseTag closes the output of the innermost matching element.
func (p *sanitizerPolicy) CloseTag(elementName string) {
	metadata := htmlElementTables()
	n := len(p.openElementStack)
	for i := n; i > 0; {
		i -= 2
		openElementName := p.openElementStack[i]
		if nameIs(openElementName, elementName) {
			if p.retiredFormDefersToOutputFormatting &&
				p.retiredFormInputIndex == n-2 &&
				i == p.retiredFormInputIndex-2 &&
				metadata.resumable(metadata.indexForName(canonicalElementName(elementName))) &&
				p.openElementStack[i+1] != nil &&
				metadata.resumable(metadata.indexForName(*p.openElementStack[i+1])) {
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
// stack entry.
func (p *sanitizerPolicy) closeStackFromInputIndex(inputNameIndex int) {
	n := len(p.openElementStack)
	for j := n - 1; j > inputNameIndex; j -= 2 {
		if tagNameToClose := p.openElementStack[j]; tagNameToClose != nil {
			p.closeOutputElement(*tagNameToClose, j)
		}
	}
	if p.retiredFormInputIndex >= inputNameIndex {
		p.retiredFormInputIndex = -1
		p.retiredFormDefersToOutputFormatting = false
	}
	p.openElementStack = p.openElementStack[:inputNameIndex]
	p.forgetIndexedOutputEntriesFrom(inputNameIndex)
	depth := inputNameIndex / 2
	p.outputElementInForeignContent.clearRange(depth, n/2)
	p.skipText = p.skipTextBeforeOpen.get(depth)
	p.suppressOutputAndContent = p.suppressOutputAndContentBeforeOpen.get(depth)
	p.suppressOutputAndContentBeforeOpen.clearRange(depth, n/2)
	p.inKeptLiteralElement = p.inKeptLiteralBeforeOpen.get(depth)
	p.inKeptLiteralBeforeOpen.clearRange(depth, n/2)
	p.inKeptCdataElement = p.inKeptCdataBeforeOpen.get(depth)
	p.inForeignContent = p.inForeignContentBeforeOpen.get(depth)
	p.keptCdataElementName = p.keptCdataNameBeforeOpen[depth]
	p.outputContainerElementNameValue = p.outputContainerBeforeOpen[depth]
	p.outputContainerBeforeOpen = p.outputContainerBeforeOpen[:depth]
	p.keptCdataNameBeforeOpen = p.keptCdataNameBeforeOpen[:depth]
}

// writeOpenTag writes a start tag the policies allow.
func (p *sanitizerPolicy) writeOpenTag(
	policies *elementAndAttributePolicies, adjustedElementName string, attrs *[]string,
) {
	name := adjustedElementName
	p.outputElementNameForLastOpenTagValue = &name
	elementName := policies.elementName
	if isVoidElement(elementName) {
		adjustedIsVoid := isVoidElement(adjustedElementName)
		p.processOutputStartTag(adjustedElementName, *attrs, adjustedIsVoid)
		p.outputElementForLastOpenTagUsedForeignContentFlag =
			p.outputForeignContent.lastTagUsedForeignContentRules()
		p.out.OpenTag(adjustedElementName, *attrs)
		if !adjustedIsVoid {
			if adjustedElementName == "form" &&
				!p.outputElementForLastOpenTagUsedForeignContentFlag &&
				!p.hasOpenOutputTemplateBelow(len(p.openElementStack)) {
				p.outputForeignContent.markFormElementPointerSet()
			}
			p.processOutputEndTag(adjustedElementName)
			p.out.CloseTag(adjustedElementName)
			if adjustedElementName == "form" &&
				!p.outputElementForLastOpenTagUsedForeignContentFlag &&
				!p.hasOpenOutputTemplateBelow(len(p.openElementStack)) {
				p.outputForeignContent.clearFormElementPointer()
			}
		}
		return
	}
	if isVoidElement(adjustedElementName) {
		p.push(elementName, nil)
		p.skipText = p.skipText || p.suppressesTextWhenDropped(elementName)
		p.processOutputStartTag(adjustedElementName, *attrs, true)
		p.outputElementForLastOpenTagUsedForeignContentFlag =
			p.outputForeignContent.lastTagUsedForeignContentRules()
		p.out.OpenTag(adjustedElementName, *attrs)
		return
	}
	p.push(elementName, &name)
	literal := p.isLiteralContentElement(adjustedElementName)
	p.skipText = p.disallowedTextContainers[elementName] ||
		(!p.allowedTextContainers[elementName] &&
			!p.holdsTextAsForeignElement(adjustedElementName, *attrs)) ||
		(literal && !p.allowedTextContainers[adjustedElementName])
	enteringKeptCdata := literal && !p.skipText
	if !p.inKeptCdataElement && enteringKeptCdata {
		p.keptCdataElementName = &name
		p.literalTextTail = ""
	}
	p.inKeptLiteralElement = p.inKeptLiteralElement || literal
	p.inKeptCdataElement = p.inKeptCdataElement || enteringKeptCdata
	p.inForeignContent = p.inForeignContent || foreignContentRootElementNames[adjustedElementName]
	opensHtmlTemplate := p.opensHtmlOutputTemplate(elementName, adjustedElementName, *attrs)
	if opensHtmlTemplate {
		p.outputForeignContent.processStartTag(adjustedElementName, *attrs, false)
	} else {
		p.processOutputStartTag(adjustedElementName, *attrs, false)
	}
	p.outputElementForLastOpenTagUsedForeignContentFlag =
		p.outputForeignContent.lastTagUsedForeignContentRules()
	p.outputElementInForeignContent.setTo(
		len(p.openElementStack)/2-1,
		p.outputElementForLastOpenTagUsedForeignContentFlag)
	if isFormScopeOutputBoundary(adjustedElementName, p.outputElementForLastOpenTagUsedForeignContentFlag) {
		p.formScopeOutputEntries.add(len(p.openElementStack) - 1)
	}
	p.out.OpenTag(adjustedElementName, *attrs)
	p.outputNestingDepthValue++
	p.outputContainerElementNameValue = &name
	if opensHtmlTemplate {
		p.pushOutputTemplateForeignContent()
	}
	if adjustedElementName == "form" &&
		!p.outputElementForLastOpenTagUsedForeignContentFlag &&
		!p.hasOpenOutputTemplateBelow(len(p.openElementStack)-1) {
		p.outputForeignContent.markFormElementPointerSet()
	}
}

// closeOutputElement writes an end tag and keeps the modeled output form
// pointer in sync.
func (p *sanitizerPolicy) closeOutputElement(adjustedElementName string, stackIndex int) {
	elementIsForeign := p.outputElementInForeignContent.get(stackIndex / 2)
	closesHtmlTemplate := p.closesActiveHtmlOutputTemplate(adjustedElementName, elementIsForeign)
	if closesHtmlTemplate {
		p.outputForeignContent.processEndTag(adjustedElementName)
	} else {
		p.processOutputEndTag(adjustedElementName)
	}
	p.out.CloseTag(adjustedElementName)
	p.outputNestingDepthValue--
	if closesHtmlTemplate {
		p.popOutputTemplateForeignContent()
	}
	if adjustedElementName == "form" && !elementIsForeign && !p.hasOpenOutputTemplateBelow(stackIndex) {
		p.outputForeignContent.clearFormElementPointer()
	}
}

// hasOpenOutputTemplateBelow reports whether an emitted template remains
// below stackIndex.
func (p *sanitizerPolicy) hasOpenOutputTemplateBelow(stackIndex int) bool {
	for i := 1; i < stackIndex; i += 2 {
		if !p.outputElementInForeignContent.get(i/2) && nameIs(p.openElementStack[i], "template") {
			return true
		}
	}
	return false
}

// outputFormIsBlockedByTableScope reports whether an emitted table keeps the
// output pointer's form out of scope.
func (p *sanitizerPolicy) outputFormIsBlockedByTableScope() bool {
	sawTable := false
	for i := len(p.openElementStack) - 1; i > 0; i -= 2 {
		if p.outputElementInForeignContent.get(i / 2) {
			continue
		}
		adjustedElementName := p.openElementStack[i]
		if nameIs(adjustedElementName, "table") {
			sawTable = true
		} else if nameIs(adjustedElementName, "form") {
			return sawTable
		}
	}
	return false
}

// deferOpenTag stacks an input element that produced no output.
func (p *sanitizerPolicy) deferOpenTag(elementName string) {
	if !isVoidElement(elementName) {
		p.push(elementName, nil)
		p.skipText = p.skipText || p.suppressesTextWhenDropped(elementName)
	}
}

// push records an open input element and the name, if any, that the output
// uses for it.
func (p *sanitizerPolicy) push(elementName string, adjustedElementName *string) {
	depth := len(p.openElementStack) / 2
	p.skipTextBeforeOpen.setTo(depth, p.skipText)
	p.inKeptLiteralBeforeOpen.setTo(depth, p.inKeptLiteralElement)
	p.suppressOutputAndContentBeforeOpen.setTo(depth, p.suppressOutputAndContent)
	p.inKeptCdataBeforeOpen.setTo(depth, p.inKeptCdataElement)
	p.inForeignContentBeforeOpen.setTo(depth, p.inForeignContent)
	p.keptCdataNameBeforeOpen = append(p.keptCdataNameBeforeOpen, p.keptCdataElementName)
	p.outputContainerBeforeOpen = append(p.outputContainerBeforeOpen, p.outputContainerElementNameValue)
	p.outputElementInForeignContent.clear(depth)
	name := elementName
	p.openElementStack = append(p.openElementStack, &name, adjustedElementName)
	if adjustedElementName != nil && isTableScopeOutputName(*adjustedElementName) {
		p.tableScopeOutputEntries.add(len(p.openElementStack) - 1)
	}
}

// isTableScopeOutputName holds the output names formStartTagUsesTableRules
// decides on.
func isTableScopeOutputName(adjustedElementName string) bool {
	switch adjustedElementName {
	case "table", "caption", "select", "td", "template", "th":
		return true
	}
	return false
}

// isFormScopeOutputBoundary reports whether an emitted element bounds the
// scope of an HTML form end tag.
func isFormScopeOutputBoundary(adjustedElementName string, usesForeignContentRules bool) bool {
	if usesForeignContentRules {
		return true
	}
	switch adjustedElementName {
	case "applet", "caption", "html", "marquee", "object", "select", "table", "td", "template", "th":
		return true
	}
	return false
}

// forgetIndexedOutputEntriesFrom drops the indexed output entries at or above
// stackIndex.
func (p *sanitizerPolicy) forgetIndexedOutputEntriesFrom(stackIndex int) {
	for !p.tableScopeOutputEntries.isEmpty() && p.tableScopeOutputEntries.getLast() >= stackIndex {
		p.tableScopeOutputEntries.removeLast()
	}
	for !p.formScopeOutputEntries.isEmpty() && p.formScopeOutputEntries.getLast() >= stackIndex {
		p.formScopeOutputEntries.removeLast()
	}
}

// suppressesTextWhenDropped reports whether dropping the element's start tag
// also drops its text content.
func (p *sanitizerPolicy) suppressesTextWhenDropped(elementName string) bool {
	return skippableElementContent[elementName] || p.disallowedTextContainers[elementName]
}

// removeDuplicateAttributes keeps only the first of each repeated attribute.
func removeDuplicateAttributes(attrs []string) []string {
	firstLetterMask := 0
	n := len(attrs)
	k := 0
attrLoop:
	for i := 0; i+1 < n; i += 2 {
		name := attrs[i]
		if len(name) == 0 {
			continue
		}
		firstCharIndex := int(name[0]) - 'a'
		checkForDuplicate := true
		if 0 <= firstCharIndex && firstCharIndex < 26 {
			firstCharBit := 1 << firstCharIndex
			if firstLetterMask&firstCharBit == 0 {
				firstLetterMask |= firstCharBit
				checkForDuplicate = false
			}
		}
		if checkForDuplicate {
			for j := k - 2; j >= 0; j -= 2 {
				if attrs[j] == name {
					continue attrLoop
				}
			}
		}
		if k != i {
			attrs[k], attrs[k+1] = name, attrs[i+1]
		}
		k += 2
	}
	return attrs[:k]
}

// nameIs reports whether the stacked name is present and equal to name.
func nameIs(stacked *string, name string) bool {
	return stacked != nil && *stacked == name
}

// nameOf returns the stacked name, or the empty string where there is none.
func nameOf(stacked *string) string {
	if stacked == nil {
		return ""
	}
	return *stacked
}
