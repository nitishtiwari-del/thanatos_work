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
// CAUSED ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitize

import "strings"

// This file holds the sanitizer policy that applies element and attribute
// policies to tags.

// SkippableElementContent holds the elements whose own text the policy does not
// surface when it drops them: script and style source, and fallback or
// metadata content that a browser would hide in place.  Children the policy
// keeps still render.  The tag balancer consults this list too, for start tags
// it drops at the nesting limit before the policy sees them.
var SkippableElementContent = map[string]struct{}{
	"script":   {},
	"style":    {},
	"noscript": {},
	"nostyle":  {},
	"noembed":  {},
	"noframes": {},
	"iframe":   {},
	"object":   {},
	"frame":    {},
	"frameset": {},
	"title":    {},
}

// sanitizerPolicy is a sanitizer policy that applies element and attribute
// policies to tags.
type sanitizerPolicy struct {
	elAndAttrPolicies        map[string]*ElementAndAttributePolicies
	allowedTextContainers    map[string]struct{}
	disallowedTextContainers map[string]struct{}
	out                      EventReceiver

	// True to skip textual content.  Used to ignore the content of embedded
	// CDATA content that is not meant to be human-readable.
	//
	// While a document is open, this is the gate openElementStack implies.  Text
	// belongs to the nearest enclosing element the policy kept, and is emitted
	// only if that element is an allowed text container under the name the
	// author wrote, and, where the policy emitted it under a name a browser
	// reads literally, under that name too.  A dropped element between the text
	// and that container is not a container in the output, so it does not decide
	// -- unless its content is never meant to be read as text
	// (skippableElementContent) or text in it was disallowed, either of which
	// suppresses the text.  Outside a document it is true, so stray text is
	// dropped.
	//
	// The gate costs constant time per tag: each push derives the new value from
	// the old one, and skipTextBeforeOpen remembers the old one so a pop can
	// restore it.  Re-deriving it by walking the stack would be quadratic on a
	// long run of unknown tags, which the balancer forwards without counting
	// them toward its nesting limit.
	skipText bool
	// True while an emitted element whose content the renderer writes literally
	// is open.  A nested start tag cannot be emitted in that context, so it must
	// be treated as dropped before it can become a text container in the policy.
	inKeptLiteralElement bool
	// True while a kept element whose text the renderer emits unescaped, such
	// as style, script or iframe, is open as an allowed text container, so Text
	// knows to strip the tags the lexer hands over as text.  Maintained like
	// skipText.
	inKeptCdataElement bool
	// The adjusted name of the outermost kept literal-content element, or ""
	// outside one.  This accompanies inKeptCdataElement so a listener can
	// identify the element whose text the policy filtered.
	keptCdataElementName string
	// True while a kept svg or math element is open, so that a browser parses
	// the content of every element inside it as markup.  Maintained like
	// skipText, and in step with the renderer's own count of the same elements,
	// since the renderer sees the tags this policy emits.  isLiteralContentElement
	// says why it matters.
	inForeignContent bool
	// Browser tree-construction context for the tags actually emitted.
	outputForeignContent          *foreignContentContext
	outputTemplateForeignContents []*foreignContentContext
	outputTemplateForeignDepths   *intVector
	// The last few characters emitted for the kept literal-content element that
	// is open.  Text arrives in chunks, and stripTags needs them to see a
	// comment delimiter that removing a tag would otherwise splice together
	// across a chunk boundary.
	literalTextTail string
	// Alternating input names and adjusted names of elements opened by the
	// caller, for the input names a close tag can come for: the ones that are
	// not void.  The adjusted name is "" where there is nothing to close in the
	// output, because the element was dropped or emitted as a void one.
	openElementStack []string
	// Indices into openElementStack of the output names that bound the scope a
	// form start is judged in: table, caption, select, td, template and th,
	// innermost last.  formStartTagUsesTableRules walks these instead of the
	// whole stack, which holds an entry for every element the policy dropped and
	// is not bounded by the nesting limit: a run of unclosed unknown tags made
	// every later start tag rescan all of them.
	tableScopeOutputEntries *intVector
	// Indices of emitted elements that bound the output scope of a form end.
	// Keeping only boundaries makes the retired-form check constant-time even
	// when the logical stack contains an unbounded run of dropped elements.
	formScopeOutputEntries *intVector
	// Bit k is the value skipText had before the k-th element on
	// openElementStack was pushed, so that popping back to k elements restores
	// it.
	skipTextBeforeOpen                 bitSet
	inKeptLiteralBeforeOpen            bitSet
	suppressOutputAndContentBeforeOpen bitSet
	suppressOutputAndContent           bool
	inKeptCdataBeforeOpen              bitSet
	inForeignContentBeforeOpen         bitSet
	// Whether each emitted, stacked output element is in SVG or MathML.
	outputElementInForeignContent bitSet
	// The same for keptCdataElementName; entries may be "".
	keptCdataNameBeforeOpen []string
	// True if out is the library's own renderer, possibly behind wrappers, so
	// that what it escapes is known.  See isLiteralContentElement.
	outIsLibraryRenderer bool

	// Told about filtered literal content; nil while nobody is listening.
	droppedTextListener DroppedTextListener
	// Told exactly which input attributes an attribute policy rejects.
	discardedAttributeListener discardedAttributeListener
	// The output name, if any, produced by the most recent open-tag call.
	outputElementNameForLastOpenTag string
	// Whether that element was inserted using SVG or MathML rules.
	outputElementForLastOpenTagUsedForeignContentRules bool
	// Whether the most recent open closed a previously emitted HTML select.
	outputSelectRetiredForLastOpenTag bool
	// Whether that output select was also the matching logical input select.
	inputSelectRetiredForLastOpenTag bool
	// Number of non-void elements currently open in the emitted event stream.
	outputNestingDepth int
	// Innermost non-void element currently open in the emitted event stream.
	outputContainerElementName string
	// Output container before each logical entry on openElementStack.
	outputContainerBeforeOpen []string
	reopenedTableWasRenamed   bool
	// Policy result prepared so output table context can be balanced first.
	preparedElementName            string
	preparedElementAttrs           *AttrList
	preparedPolicies               *ElementAndAttributePolicies
	preparedAdjustedElementName    string
	preparedSkippedAsAttributeless bool
	preparedSomeElement            bool
	// Input-name index of the logical form whose serialized start was popped by
	// the in-table rule in a table the balancer implied, or -1.  This is a real
	// stack entry: the ordinary saved text gate applies in constant time.
	retiredFormInputIndex int
	// Whether retained output formatting supplies the current text gate.
	retiredFormDefersToOutputFormatting bool

	// True after OpenTag allowed the element but emitted no tag because no
	// attribute survived and the element is skipped when it has none.  The
	// change reporter asks, so that it can report the rejected attributes as the
	// policy's doing rather than the element's.
	skippedLastTagAsAttributeless bool

	// Scratch for stripTags, reused across chunks: the start tags it has not
	// matched an end tag to, as startFields ints each.
	unmatchedStarts []int

	// Pairs of offsets into the chunk stripTags is filtering that it has
	// removed, held until the chunk is done because removing a start tag's
	// content subsumes the ranges recorded inside it.  Empty while nobody is
	// listening, so that a chunk full of tags costs nothing but its output.
	droppedRanges  []int
	nDroppedRanges int
}

// maxUnmatchedStarts is how many unmatched start tags one chunk pairs end tags
// with.  Pairing only keeps a dropped element's content with it, which buys no
// safety, since whatever survives is tag-free text either way, so the
// bookkeeping is bounded rather than growing with a count of tags an attacker
// chooses: the filter's memory stays proportional to its output.  Literal text
// nested deeper than this drops each tag on its own.
const maxUnmatchedStarts = 64

// The fields stripTags keeps for an unmatched start tag.
const (
	startTagStart  = 0
	startNameStart = 1
	startNameEnd   = 2
	startResultLen = 3
	startFields    = 4
)

// newSanitizerPolicy returns a policy that applies the given element and
// attribute policies.
func newSanitizerPolicy(
	out EventReceiver,
	elAndAttrPolicies map[string]*ElementAndAttributePolicies,
	allowedTextContainers map[string]struct{},
	disallowedTextContainers map[string]struct{},
) *sanitizerPolicy {
	p := &sanitizerPolicy{
		out:                         out,
		elAndAttrPolicies:           copyPolicies(elAndAttrPolicies),
		allowedTextContainers:       setCopyOf(allowedTextContainers),
		disallowedTextContainers:    setCopyOf(disallowedTextContainers),
		tableScopeOutputEntries:     &intVector{},
		formScopeOutputEntries:      &intVector{},
		outputTemplateForeignDepths: &intVector{},
		skipText:                    true,
		retiredFormInputIndex:       -1,
	}
	sink := unwrap(out)
	_, p.outIsLibraryRenderer = sink.(*StreamRenderer)
	return p
}

// OpenDocument starts a run of HTML text.
func (p *sanitizerPolicy) OpenDocument() {
	p.skipText = false
	p.inKeptLiteralElement = false
	p.suppressOutputAndContent = false
	p.inKeptCdataElement = false
	p.keptCdataElementName = ""
	p.inForeignContent = false
	p.outputForeignContent = newForeignContentContext()
	p.outputTemplateForeignContents = nil
	p.outputTemplateForeignDepths.clear()
	p.literalTextTail = ""
	p.droppedTextListener = nil
	p.discardedAttributeListener = nil
	p.outputElementNameForLastOpenTag = ""
	p.outputElementForLastOpenTagUsedForeignContentRules = false
	p.outputSelectRetiredForLastOpenTag = false
	p.inputSelectRetiredForLastOpenTag = false
	p.outputNestingDepth = 0
	p.outputContainerElementName = ""
	p.clearPreparedFormStart()
	p.retiredFormInputIndex = -1
	p.retiredFormDefersToOutputFormatting = false
	p.skippedLastTagAsAttributeless = false
	p.reopenedTableWasRenamed = false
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

// CloseDocument ends a run of HTML text.
func (p *sanitizerPolicy) CloseDocument() {
	for i := len(p.openElementStack) - 1; i >= 0; i -= 2 {
		tagNameToClose := p.openElementStack[i]
		if tagNameToClose != "" {
			p.closeOutputElement(tagNameToClose, i)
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
	p.keptCdataElementName = ""
	p.inForeignContent = false
	p.outputElementNameForLastOpenTag = ""
	p.outputElementForLastOpenTagUsedForeignContentRules = false
	p.outputSelectRetiredForLastOpenTag = false
	p.inputSelectRetiredForLastOpenTag = false
	p.outputNestingDepth = 0
	p.outputContainerElementName = ""
	p.outputContainerBeforeOpen = p.outputContainerBeforeOpen[:0]
	p.clearPreparedFormStart()
	p.retiredFormInputIndex = -1
	p.retiredFormDefersToOutputFormatting = false
	p.reopenedTableWasRenamed = false
	p.outputTemplateForeignContents = nil
	p.outputTemplateForeignDepths.clear()
	p.out.CloseDocument()
}

// ReportDroppedTextTo tells the policy who to tell about filtered literal
// content.
func (p *sanitizerPolicy) ReportDroppedTextTo(listener DroppedTextListener) {
	p.droppedTextListener = listener
}

// ReportDiscardedAttributesTo tells the policy who to tell about the input
// attributes an attribute policy rejects.
func (p *sanitizerPolicy) ReportDiscardedAttributesTo(
	listener discardedAttributeListener) {
	p.discardedAttributeListener = listener
}

// OutputElementNameForLastOpenTag returns the canonical emitted name, or "" if
// no element was emitted.
func (p *sanitizerPolicy) OutputElementNameForLastOpenTag() string {
	return p.outputElementNameForLastOpenTag
}

// OutputElementForLastOpenTagUsedForeignContentRules reports whether that
// output element was inserted using SVG or MathML rules.
func (p *sanitizerPolicy) OutputElementForLastOpenTagUsedForeignContentRules() bool {
	return p.outputElementForLastOpenTagUsedForeignContentRules
}

// OutputSelectRetiredForLastOpenTag reports whether that call closed an HTML
// select still open on this stack.
func (p *sanitizerPolicy) OutputSelectRetiredForLastOpenTag() bool {
	return p.outputSelectRetiredForLastOpenTag
}

// InputSelectRetiredForLastOpenTag reports whether the retired output select
// was the matching input select.
func (p *sanitizerPolicy) InputSelectRetiredForLastOpenTag() bool {
	return p.inputSelectRetiredForLastOpenTag
}

// HasOpenHtmlOutputSelect reports whether the current serialized-output scope
// has an HTML select open.
func (p *sanitizerPolicy) HasOpenHtmlOutputSelect() bool {
	for k := p.tableScopeOutputEntries.length(); k > 0; k-- {
		i := p.tableScopeOutputEntries.get(k - 1)
		if p.outputElementInForeignContent.get(i / 2) {
			continue
		}
		adjustedElementName := p.openElementStack[i]
		if adjustedElementName == "template" {
			return false
		}
		if adjustedElementName == "select" {
			return true
		}
	}
	return false
}

// HasOpenHtmlOutputListItem reports whether an HTML list item is still open in
// the emitted stream.
func (p *sanitizerPolicy) HasOpenHtmlOutputListItem() bool {
	return p.hasOpenHtmlOutputElement("li")
}

// HasOpenHtmlOutputList reports whether an HTML ordered or unordered list is
// open in the output.
func (p *sanitizerPolicy) HasOpenHtmlOutputList() bool {
	return p.hasOpenHtmlOutputElement("ol") || p.hasOpenHtmlOutputElement("ul")
}

// hasOpenHtmlOutputElement reports whether elementName is open in the emitted
// stream.
func (p *sanitizerPolicy) hasOpenHtmlOutputElement(elementName string) bool {
	outputContainer := p.outputContainerElementName
	for i := len(p.openElementStack) - 1; i > 0 && outputContainer != ""; i -= 2 {
		if outputContainer != p.openElementStack[i] {
			continue
		}
		if !p.outputElementInForeignContent.get(i/2) &&
			elementName == outputContainer {
			return true
		}
		outputContainer = p.outputContainerBeforeOpen[i/2]
	}
	return false
}

// OutputNestingDepth returns the number of non-void elements currently open in
// the emitted stream.
func (p *sanitizerPolicy) OutputNestingDepth() int {
	if p.suppressOutputAndContent {
		d := p.outputNestingDepth
		if s := len(p.openElementStack) / 2; s > d {
			return s
		}
		return d
	}
	return p.outputNestingDepth
}

// OutputContainerElementName returns the innermost non-void element currently
// open in the emitted stream, or "".
func (p *sanitizerPolicy) OutputContainerElementName() string {
	return p.outputContainerElementName
}

// SupportsPushedOutTableOperations reports whether the pushed-out-table
// operations are available for this policy.
func (p *sanitizerPolicy) SupportsPushedOutTableOperations() bool {
	return true
}

// FormStartTagUsesTableRules reports whether the policy output is in a table
// mode that pops a form at once.
func (p *sanitizerPolicy) FormStartTagUsesTableRules() bool {
	// Only the indexed names can decide this; every other entry, dropped or
	// not, is skipped, so the walk is bounded by the emitted depth rather than by
	// the number of elements the policy dropped.
	for k := p.tableScopeOutputEntries.length(); k > 0; k-- {
		i := p.tableScopeOutputEntries.get(k - 1)
		adjustedElementName := p.openElementStack[i]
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

// OutputFormElementPointerIsSet reports whether the policy output already has a
// non-null form pointer.
func (p *sanitizerPolicy) OutputFormElementPointerIsSet() bool {
	return p.outputForeignContent.formElementPointerIsSet()
}

// OpenRetiredFormTextContext keeps a logical policy entry for an HTML form that
// the in-table rule popped from an implied table.
func (p *sanitizerPolicy) OpenRetiredFormTextContext() {
	if p.retiredFormInputIndex >= 0 ||
		!setContains(p.disallowedTextContainers, "form") {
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
	if outputContainer == "" || !tables.resumableElement(
		tables.indexForName(canonicalElementName(outputContainer))) {
		p.retiredFormDefersToOutputFormatting = false
		return
	}
	// Formatting that surrounds the implied table also surrounds its
	// foster-parented text in the serialized output.  Its own text policy is
	// therefore nearer than the logical form until that formatting closes.
	p.skipText = p.skipTextBeforeOpen.get(depth)
	p.retiredFormDefersToOutputFormatting = true
}

// PushOutTableAroundRetiredForm moves that logical form outside an output table
// as the table is pushed out for foster-parented content.
func (p *sanitizerPolicy) PushOutTableAroundRetiredForm() bool {
	if p.retiredFormInputIndex < 0 ||
		p.retiredFormInputIndex != len(p.openElementStack)-2 {
		return false
	}
	tableInputIndex := -1
	for k := p.tableScopeOutputEntries.length(); k > 0; k-- {
		adjustedIndex := p.tableScopeOutputEntries.get(k - 1)
		if adjustedIndex >= p.retiredFormInputIndex {
			continue
		}
		if p.outputElementInForeignContent.get(adjustedIndex / 2) {
			continue
		}
		adjustedElementName := p.openElementStack[adjustedIndex]
		if adjustedElementName == "table" {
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
	p.retiredFormInputIndex = len(p.openElementStack) - 2
	p.deferRetiredFormToOutputFormatting()
	return true
}

// CloseRetiredFormTextContext removes that logical form for an effective HTML
// form end tag without closing the output elements that remain above it.
func (p *sanitizerPolicy) CloseRetiredFormTextContext() bool {
	inputIndex := p.retiredFormInputIndex
	if inputIndex < 0 || inputIndex+1 >= len(p.openElementStack) ||
		p.openElementStack[inputIndex] != "form" ||
		p.openElementStack[inputIndex+1] != "" {
		p.retiredFormInputIndex = -1
		p.retiredFormDefersToOutputFormatting = false
		return false
	}
	depth := inputIndex / 2
	depthCount := len(p.openElementStack) / 2
	outerSkipText := p.skipTextBeforeOpen.get(depth)
	p.openElementStack = append(
		p.openElementStack[:inputIndex],
		p.openElementStack[inputIndex+2:]...)
	p.keptCdataNameBeforeOpen = append(
		p.keptCdataNameBeforeOpen[:depth],
		p.keptCdataNameBeforeOpen[depth+1:]...)
	p.outputContainerBeforeOpen = append(
		p.outputContainerBeforeOpen[:depth],
		p.outputContainerBeforeOpen[depth+1:]...)
	removeBitAt(&p.skipTextBeforeOpen, depth, depthCount)
	removeBitAt(&p.inKeptLiteralBeforeOpen, depth, depthCount)
	removeBitAt(&p.suppressOutputAndContentBeforeOpen, depth, depthCount)
	removeBitAt(&p.inKeptCdataBeforeOpen, depth, depthCount)
	removeBitAt(&p.inForeignContentBeforeOpen, depth, depthCount)
	removeBitAt(&p.outputElementInForeignContent, depth, depthCount)
	for k := 0; k < p.tableScopeOutputEntries.length(); k++ {
		adjustedIndex := p.tableScopeOutputEntries.get(k)
		if adjustedIndex > inputIndex {
			p.tableScopeOutputEntries.set(k, adjustedIndex-2)
		}
	}
	for k := 0; k < p.formScopeOutputEntries.length(); k++ {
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
		p.skipTextBeforeOpen.setAt(depth, outerSkipText)
	}
	p.retiredFormInputIndex = -1
	p.retiredFormDefersToOutputFormatting = false
	return true
}

// HasRetiredFormTextContext reports whether that logical form entry is still
// open in the policy.
func (p *sanitizerPolicy) HasRetiredFormTextContext() bool {
	return p.retiredFormInputIndex >= 0
}

// RetiredFormTextContextAllowsEndTag reports whether the current output scope
// lets an HTML form end reach it.
func (p *sanitizerPolicy) RetiredFormTextContextAllowsEndTag() bool {
	return p.retiredFormInputIndex < 0 ||
		p.formScopeOutputEntries.isEmpty() ||
		p.formScopeOutputEntries.getLast() < p.retiredFormInputIndex
}

// removeBitAt removes one logical depth from a parallel stack bit set.
func removeBitAt(bits *bitSet, index, size int) {
	for i := index; i+1 < size; i++ {
		bits.setAt(i, bits.get(i+1))
	}
	bits.clear(size - 1)
}

// RetireOutputSelectForHtmlStart closes an output select before an HTML start
// changes insertion mode.
func (p *sanitizerPolicy) RetireOutputSelectForHtmlStart() bool {
	p.inputSelectRetiredForLastOpenTag = false
	// The logical stack also contains every dropped unknown element and is not
	// depth-bounded.  The indexed output entries keep this check bounded by the
	// emitted depth when no select is open.
	for k := p.tableScopeOutputEntries.length(); k > 0; k-- {
		i := p.tableScopeOutputEntries.get(k - 1)
		if p.outputElementInForeignContent.get(i / 2) {
			continue
		}
		adjustedElementName := p.openElementStack[i]
		if adjustedElementName == "template" {
			// A retained HTML template bounds the scope of the select below it.
			return false
		}
		if adjustedElementName == "select" {
			inputNameIndex := i - 1
			if p.openElementStack[inputNameIndex] == "select" {
				p.closeStackFromInputIndex(inputNameIndex)
				p.inputSelectRetiredForLastOpenTag = true
			} else {
				p.retireOutputSuffixKeepingLogical(inputNameIndex)
			}
			return true
		}
	}
	return false
}

// RetireOutputTableForForm closes an output table while preserving its logical
// descendants.
func (p *sanitizerPolicy) RetireOutputTableForForm(allowInputTable bool) bool {
	n := len(p.openElementStack)
	tableInputIndex := -1
	for i := n - 1; i > 0; i -= 2 {
		adjustedElementName := p.openElementStack[i]
		if adjustedElementName == "table" {
			if !allowInputTable && p.openElementStack[i-1] == "table" {
				return false
			}
			tableInputIndex = i - 1
			break
		}
		if adjustedElementName != "" &&
			!p.outputElementInForeignContent.get(i/2) &&
			(adjustedElementName == "caption" ||
				adjustedElementName == "select" ||
				adjustedElementName == "td" ||
				adjustedElementName == "template" ||
				adjustedElementName == "th") {
			return false
		}
	}
	if tableInputIndex < 0 {
		return false
	}
	var logicalDescendants []string
	var descendantSuppression []bool
	for i := tableInputIndex + 2; i < n; i += 2 {
		logicalDescendants = append(logicalDescendants, p.openElementStack[i])
		descendantSuppression = append(descendantSuppression,
			p.suppressionAfterOpen(i/2, n/2))
	}
	if p.openElementStack[tableInputIndex] == "table" {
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
func (p *sanitizerPolicy) retireInputTableAtIndex(tableInputIndex int) {
	n := len(p.openElementStack)
	tableDepth := tableInputIndex / 2
	descendantDepth := tableDepth + 1
	hasDescendant := tableInputIndex+2 < n
	// The table's output closes here and its entry stays as a dropped element,
	// so text that then arrives inside that entry lands beside the table in the
	// output.  The gate in force before the table decides, as for any dropped
	// element.  The table's own gate, which never admits text, silently deleted
	// that text.
	tableSkipText := p.skipTextBeforeOpen.get(tableDepth) ||
		p.SuppressesTextWhenDropped(p.openElementStack[tableInputIndex])
	tableSuppressOutputAndContent := p.suppressOutputAndContent
	if hasDescendant {
		tableSuppressOutputAndContent =
			p.suppressOutputAndContentBeforeOpen.get(descendantDepth)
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
		tagNameToClose := p.openElementStack[j]
		if tagNameToClose != "" {
			p.closeOutputElement(tagNameToClose, j)
		}
	}
	p.openElementStack = p.openElementStack[:tableInputIndex+2]
	p.openElementStack[tableInputIndex+1] = ""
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
	p.outputContainerElementName = p.outputContainerBeforeOpen[tableDepth]
	p.outputContainerBeforeOpen =
		p.outputContainerBeforeOpen[:descendantDepth]
	p.keptCdataNameBeforeOpen = p.keptCdataNameBeforeOpen[:descendantDepth]
}

// PrepareForFormStart prepares the next form open and reports whether it will
// emit an HTML form.
func (p *sanitizerPolicy) PrepareForFormStart(attrs *AttrList) bool {
	p.PrepareForStartTag("form", attrs)
	return p.PreparedFormStartWillEmitAsHtml()
}

// IsInKeptLiteralElement is true while an emitted literal-output element
// suppresses nested starts.
func (p *sanitizerPolicy) IsInKeptLiteralElement() bool {
	return p.inKeptLiteralElement
}

// PreparedFormStartWillEmitAsHtml reports whether the prepared form would be an
// HTML form outside a template.
func (p *sanitizerPolicy) PreparedFormStartWillEmitAsHtml() bool {
	return p.preparedSomeElement &&
		p.preparedAdjustedElementName == "form" &&
		!p.preparedSkippedAsAttributeless &&
		!p.outputForeignContent.startTagUsesForeignContentRules(
			p.preparedAdjustedElementName, p.preparedElementAttrs) &&
		!p.hasOpenOutputTemplateBelow(len(p.openElementStack))
}

// PrepareForStartTag prepares any start tag and returns the output name, or ""
// if it will not emit one.
func (p *sanitizerPolicy) PrepareForStartTag(
	elementName string, attrs *AttrList) string {
	p.outputSelectRetiredForLastOpenTag = false
	p.inputSelectRetiredForLastOpenTag = false
	if p.preparedSomeElement {
		panic("A start tag is already prepared")
	}
	policies, ok := p.elAndAttrPolicies[elementName]
	adjustedElementName := p.applyPolicies(elementName, attrs, policies, ok)
	skippedAsAttributeless := adjustedElementName != "" &&
		attrs.IsEmpty() && policies.htmlTagSkipType.skipAvailability()
	p.preparedElementName = elementName
	p.preparedElementAttrs = attrs
	p.preparedPolicies = policies
	p.preparedAdjustedElementName = adjustedElementName
	p.preparedSkippedAsAttributeless = skippedAsAttributeless
	p.preparedSomeElement = true
	if !skippedAsAttributeless {
		return adjustedElementName
	}
	return ""
}

// DiscardPreparedFormStart discards a prepared form result when the output
// ignores its start.
func (p *sanitizerPolicy) DiscardPreparedFormStart() {
	p.clearPreparedFormStart()
}

// ClearFormPointerWithBalancedPair clears an output form pointer while table
// scope keeps its form element on the browser stack, using a balanced pair
// whose start is ignored.
func (p *sanitizerPolicy) ClearFormPointerWithBalancedPair() bool {
	if !p.outputForeignContent.formElementPointerIsSet() ||
		p.hasOpenOutputTemplateBelow(len(p.openElementStack)) ||
		!p.outputFormIsBlockedByTableScope() {
		return false
	}
	noAttrs := newAttrList()
	// The start is ignored because the pointer is set.  Its matching end tag
	// clears that pointer without removing the form below the table from the
	// browser's stack.  Sending both events keeps arbitrary output receivers
	// balanced, and no new DOM element is created.
	p.processOutputStartTag("form", noAttrs, false)
	p.out.OpenTag("form", noAttrs)
	p.processOutputEndTag("form")
	p.out.CloseTag("form")
	p.outputForeignContent.clearFormElementPointer()
	return true
}

// IsOutputInForeignContent reports the browser context of the elements actually
// emitted.
func (p *sanitizerPolicy) IsOutputInForeignContent() bool {
	return p.outputForeignContent.isInForeignContent()
}

// OutputForeignContentRootName returns the name of the foreign root in the
// output, or "".
func (p *sanitizerPolicy) OutputForeignContentRootName() string {
	return p.outputForeignContent.outermostForeignElementName()
}

// OutputStartTagUsesForeignContentRules reports whether the output would insert
// this start tag under SVG or MathML rules.
func (p *sanitizerPolicy) OutputStartTagUsesForeignContentRules(
	elementName string, attrs *AttrList) bool {
	return p.outputForeignContent.startTagUsesForeignContentRules(elementName, attrs)
}

// OutputTemplateStartTagUsesForeignContentRules reports whether this start is
// foreign inside retained HTML template contents.
func (p *sanitizerPolicy) OutputTemplateStartTagUsesForeignContentRules(
	elementName string, attrs *AttrList) bool {
	context := p.currentOutputTemplateForeignContent()
	return context != nil &&
		context.startTagUsesForeignContentRules(elementName, attrs)
}

// currentOutputTemplateForeignContent returns the context of the innermost
// retained HTML template.
func (p *sanitizerPolicy) currentOutputTemplateForeignContent() *foreignContentContext {
	n := len(p.outputTemplateForeignContents)
	if n != 0 {
		return p.outputTemplateForeignContents[n-1]
	}
	return nil
}

// opensHtmlOutputTemplate reports whether a retained input template starts an
// actual HTML template.
func (p *sanitizerPolicy) opensHtmlOutputTemplate(
	inputElementName, adjustedElementName string, attrs *AttrList) bool {
	if inputElementName != "template" || adjustedElementName != "template" {
		return false
	}
	templateContext := p.currentOutputTemplateForeignContent()
	parent := p.outputForeignContent
	if templateContext != nil {
		parent = templateContext
	}
	return !parent.startTagUsesForeignContentRules(adjustedElementName, attrs)
}

// processOutputStartTag feeds the output tree-construction trackers.
func (p *sanitizerPolicy) processOutputStartTag(
	elementName string, attrs *AttrList, selfClosing bool) {
	p.outputForeignContent.processStartTag(elementName, attrs, selfClosing)
	templateContext := p.currentOutputTemplateForeignContent()
	if templateContext != nil {
		templateContext.processStartTag(elementName, attrs, selfClosing)
	}
}

// processOutputEndTag feeds the output tree-construction trackers.
func (p *sanitizerPolicy) processOutputEndTag(elementName string) {
	p.outputForeignContent.processEndTag(elementName)
	templateContext := p.currentOutputTemplateForeignContent()
	if templateContext != nil {
		templateContext.processEndTag(elementName)
	}
}

// pushOutputTemplateForeignContent freezes the parent template context.
func (p *sanitizerPolicy) pushOutputTemplateForeignContent() {
	p.outputTemplateForeignContents = append(
		p.outputTemplateForeignContents, newForeignContentContext())
	p.outputTemplateForeignDepths.add(p.outputNestingDepth)
}

// closesActiveHtmlOutputTemplate reports whether this end closes the template
// whose context is current.
func (p *sanitizerPolicy) closesActiveHtmlOutputTemplate(
	adjustedElementName string, elementIsForeign bool) bool {
	return adjustedElementName == "template" && !elementIsForeign &&
		!p.outputTemplateForeignDepths.isEmpty() &&
		p.outputTemplateForeignDepths.getLast() == p.outputNestingDepth
}

// popOutputTemplateForeignContent drops the innermost template context.
func (p *sanitizerPolicy) popOutputTemplateForeignContent() {
	p.outputTemplateForeignContents = p.outputTemplateForeignContents[:len(
		p.outputTemplateForeignContents)-1]
	p.outputTemplateForeignDepths.removeLast()
}

// OutputStartTagUsesHtmlIntegrationPointRules reports whether an HTML start is
// handled at a foreign integration point.
func (p *sanitizerPolicy) OutputStartTagUsesHtmlIntegrationPointRules(
	elementName string, attrs *AttrList) bool {
	return p.outputForeignContent.isInForeignContent() &&
		!p.outputForeignContent.startTagUsesForeignContentRules(
			elementName, attrs) &&
		p.outputForeignContent.foreignElementsPoppedByStartTag(
			elementName, attrs) == 0
}

// Text applies the text gate.
func (p *sanitizerPolicy) Text(textChunk string) {
	if !p.skipText && !p.suppressOutputAndContent {
		// The renderer emits the text of a kept literal-content element as it
		// is, so a tag in it would reach the browser as written.  stripTags
		// says why none may.
		if p.inKeptCdataElement {
			elementName := p.keptCdataElementName
			if elementName == "" {
				panic("Missing literal-content element")
			}
			filtered := textChunk
			if strings.IndexByte(textChunk, '<') >= 0 {
				filtered = p.stripTags(textChunk, elementName)
			}
			p.rememberLiteralTextTail(filtered)
			p.out.Text(filtered)
		} else {
			p.out.Text(textChunk)
		}
	}
}

// stripTags removes every tag from a chunk of the text of a kept
// literal-content element such as style, script or iframe.
//
// A browser reads such text literally, so a tag in it is at best noise.  It is
// also where the sanitizer and a browser can disagree about which element the
// text is in: a browser with scripting on reads noscript as raw text up to the
// first </noscript>, and reads noframes and noembed that way always, while the
// sanitizer treats all three as ordinary containers.  A </noscript> inside a
// style nested in a noscript therefore ends the noscript for the browser, and
// whatever follows is parsed as markup (CVE-2025-66021).  So no end tag may
// survive, whatever element it names, and no start tag is re-emitted: an
// allowed element's start tag used to be copied through with its attributes
// unvetted, which put an event handler after the breakout.
//
// A tag is <, optional whitespace, an optional /, and a well-formed name: an
// ASCII letter and then letters, digits, -, _, : or . up to whitespace, a /
// or the >.  A < that opens no tag is text and stays, and the scan resumes
// right after it rather than at the next >, which may belong to a tag inside
// the span, as in < </noscript>.  Anything a browser would only read as a tag
// in a markup context, such as the < b) { x(); } if (c > in ordinary script
// text, therefore stays: the text reaches a browser inside an element whose
// content it reads literally, and the cases where it might not are closed
// elsewhere -- an end tag that would break out of a raw-text element has a
// well-formed name and goes, the renderer refuses content holding one anyway,
// text in a literal element under a select is dropped by the tag balancer
// (CVE-2021-42575), and in foreign content, where a browser parses everything
// as markup, the renderer escapes the text instead of emitting it as written.
//
// A start tag goes together with everything up to its matching end tag when
// this chunk has one, so that <script>alert(1)</script> inside a style block
// goes entirely; a start tag with no matching end tag goes alone and the text
// after it stays.  A < left at the end of the output when a tag is dropped goes
// with the tag, since it would otherwise meet whatever follows the tag, as
// <<b>/noscript> would otherwise yield </noscript>.  Removing a tag also must
// not splice a <!-- or --> together out of the text on either side, nor take
// one away, since the renderer refuses the whole content of an element whose
// comments are unbalanced: a space goes in where a join would make one, and a
// start tag that would take one along with its content is dropped on its own
// instead.
//
// Text arrives in chunks whose boundaries fall anywhere, so each chunk has to
// be safe on its own.  A < with no > after it in the chunk therefore goes,
// unless HTML whitespace follows it: a later chunk could otherwise complete it
// into an end tag, or into a start tag that the element's own end tag then
// closes for a browser already reading markup, whereas no browser state starts
// a tag at < followed by whitespace.
//
// Each exact range removed is also sent to the dropped-text listener.
func (p *sanitizerPolicy) stripTags(text, elementName string) string {
	len_ := len(text)
	result := make([]byte, 0, len_)
	starts := p.unmatchedStarts
	if starts == nil {
		starts = make([]int, maxUnmatchedStarts*startFields)
		p.unmatchedStarts = starts
	}
	// How much of starts holds unmatched start tags, innermost last.
	nStarts := 0
	// Where the last comment delimiter in result ends, or 0 for none, so that a
	// start tag that would take one with its content can be spotted.
	lastDelimiterEnd := 0
	// Text before this has been appended to result or dropped.
	pos := 0
	// Where the text appended since the last removal began, in the chunk and in
	// result, so that a '<' the removal leaves at the end of result can be
	// reported under the range it came from.  Nothing before it can end in one,
	// since every removal takes the one it would have left.
	runInputStart, runResultStart := 0, 0
	// Where dropTagStartsLeftAtTheEnd last left off.
	tagStartsCheckedTo := 0
	i := 0
	for i < len_ {
		tagStart := strings.IndexByte(text[i:], '<')
		if tagStart < 0 {
			break
		}
		tagStart += i
		q := skipBeforeTagName(text, tagStart+1, len_)
		isEndTag := q < len_ && text[q] == '/'
		if isEndTag {
			q = skipBeforeTagName(text, q+1, len_)
		}
		nameEnd := tagNameEnd(text, q, len_)
		if nameEnd < 0 {
			// Not a tag: "<!-- -->", "</>", "<3", "< b) {" and the like.  The
			// '<' is text, and the scan resumes right after it: a '>' later in
			// the chunk may end a tag that starts inside the span, as in
			// "< </noscript>".  The name is read before any '>' is looked for,
			// so that a chunk where no '<' opens a tag costs one pass over it
			// and not one pass for each '<'.
			i = tagStart + 1
			continue
		}
		tagEnd := -1
		if nameEnd < len_ && text[nameEnd] == '>' {
			tagEnd = nameEnd
		} else {
			if gt := strings.IndexByte(text[nameEnd:], '>'); gt >= 0 {
				tagEnd = nameEnd + gt
			}
		}
		if tagEnd < 0 {
			break // No '<' from here on starts a tag.
		}
		// The text before the tag survives.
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
		// Any '<'s that the dropped tag followed would meet what follows the
		// tag.  Take the whole adjacent run, lest "<<<b>img" become "<img".
		for last := len(result) - 1; last >= 0 && result[last] == '<'; last-- {
			result = result[:last]
			dropStart--
		}
		// Before the output is noted for an end tag to come back to, so that
		// what it comes back to is output this has already been over.
		result, tagStartsCheckedTo = p.dropTagStartsLeftAtTheEnd(
			result, tagStartsCheckedTo, runInputStart, runResultStart)
		matched := -1
		if isEndTag {
			matched = indexOfUnmatchedStart(text, starts, nStarts, q, nameEnd)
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
		result = p.appendSpaceIfJoinWouldMakeCommentDelimiter(result, text, pos)
	}
	// The rest holds no tag.  A '<' in it stays if a '>' follows it in this
	// chunk, since it opened no tag and nothing after it can change that, or if
	// HTML whitespace follows it, which starts no tag in any browser state.
	// Otherwise it is left dangling, and a later chunk could complete it, so it
	// goes.
	lastGt := strings.LastIndexByte(text, '>')
	if pos < len_ {
		runInputStart = pos
		runResultStart = len(result)
	}
	for c := pos; c < len_; c++ {
		ch := text[c]
		if ch != '<' || c < lastGt ||
			(c+1 < len_ && isHTMLSpace(rune(text[c+1]))) {
			result = append(result, ch)
		} else {
			p.recordDroppedRange(c, c+1)
			result = p.appendSpaceIfJoinWouldMakeCommentDelimiter(result, text, c+1)
			runInputStart = c + 1
			runResultStart = len(result)
		}
	}
	// What the element's own end tag, or a later chunk, would finish into a tag
	// goes too.
	result, _ = p.dropTagStartsLeftAtTheEnd(
		result, tagStartsCheckedTo, runInputStart, runResultStart)
	p.reportDroppedRanges(elementName, text)
	return string(result)
}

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

// skipBeforeTagName skips what can lie between a tag's <, or its /, and its
// name: HTML whitespace, which a browser tolerates in an end tag, and anything
// the renderer elides, which would otherwise hide a name behind a character
// that is not there in the output.
func skipBeforeTagName(text string, start, limit int) int {
	i := start
	for i < limit {
		ch := text[i]
		if !isHTMLSpace(rune(ch)) && !isPossiblyElidedCodeunit(rune(ch)) {
			break
		}
		i++
	}
	return i
}

// tagNameEnd returns where the tag name starting at nameStart ends, or -1 if
// what is there is not one.  A name is an ASCII letter and then letters,
// digits, -, _, : or ., and it ends at HTML whitespace, a / or a >; running
// into any other character the output keeps, or into the end of the chunk,
// makes it no name.  stripTags says why that is the right line to draw.
//
// A character the renderer elides ends the name instead, since eliding it joins
// the name to what follows: an end tag spelt </noscript, a NUL, > is
// </noscript> by the time it is emitted.
func tagNameEnd(text string, nameStart, limit int) int {
	if nameStart >= limit {
		return -1
	}
	if !isTagNameStart(text[nameStart]) {
		return -1
	}
	for q := nameStart + 1; q < limit; q++ {
		ch := text[q]
		if isTagNameChar(ch) {
			continue
		}
		if isHTMLSpace(rune(ch)) || ch == '/' || ch == '>' ||
			isPossiblyElidedCodeunit(rune(ch)) {
			return q
		}
		return -1
	}
	return -1 // The chunk ends inside the name, so no '>' follows it.
}

// isTagNameStart reports whether a tag name can start with ch.
func isTagNameStart(ch byte) bool {
	return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z')
}

// isTagNameChar reports whether a tag name can go on with ch.
func isTagNameChar(ch byte) bool {
	return isTagNameStart(ch) || ('0' <= ch && ch <= '9') ||
		ch == '-' || ch == '_' || ch == ':' || ch == '.'
}

// dropTagStartsLeftAtTheEnd removes the < of anything that a removal, or the end
// of the chunk, leaves able to open a tag.  Whatever comes next in the output --
// the text that followed a removed tag, the next chunk, or the > of the
// element's own end tag -- would otherwise finish a <b or </b that the text
// itself did not hold, and a browser that reads markup here would act on it:
// <b<svg> onmouseover=1> must not become <b onmouseover=1>, nor </<b>noscript>
// become </noscript>.
//
// Only the run of name characters, < and / that ends the output can hold one,
// and in it only a < that a name follows, or that the output ends before the
// name: a < before anything else opens no tag however the text goes on, so <3
// and < b stay.  The run is read from the right, since what a < opens depends
// on what survives after it, as the second < of <<b shows.  What follows one
// never changes once it has been read, so each is read once.
//
// from is where the last look left off, so that what it kept is not looked at
// again.  The return value is where this look left off.
func (p *sanitizerPolicy) dropTagStartsLeftAtTheEnd(
	result []byte, from, runInputStart, runResultStart int) ([]byte, int) {
	limit := from
	if runResultStart > limit {
		limit = runResultStart
	}
	regionStart := len(result)
	for regionStart > limit && isTagRunChar(result[regionStart-1]) {
		regionStart--
	}
	// What survives is written to the right of a cursor as the run is read, so
	// that the run is rewritten once rather than closed up around each '<'.
	w := len(result)
	after := byte(nothingChar)
	afterThat := byte(nothingChar)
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
	result = append(result[:regionStart], result[w:]...)
	return result, len(result)
}

// nothingChar stands for the end of the output in startsTagName.  No character
// of a run that can end in an unfinished tag is this one.
const nothingChar = '\x00'

// isTagRunChar reports whether ch can be part of a tag that the output ends
// inside.
func isTagRunChar(ch byte) bool {
	return ch == '<' || ch == '/' || isTagNameChar(ch)
}

// startsTagName reports whether a tag name follows a <, where after and
// afterThat are the first two characters that survive after it and nothingChar
// says the output ends there, which what comes next may continue into a name.
func startsTagName(after, afterThat byte) bool {
	if after == nothingChar {
		return true
	}
	if after == '/' {
		return afterThat == nothingChar || isTagNameStart(afterThat)
	}
	return isTagNameStart(after)
}

// lastCommentDelimiterEnd returns where the last <!-- or --> in
// text[start:end] ends, or -1 if it holds neither.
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

// appendSpaceIfJoinWouldMakeCommentDelimiter appends a space to result if the
// text from pos on would otherwise join what a removed range left before it
// into a <!-- or -->.  The renderer refuses the whole content of a literal
// element whose comment delimiters do not balance, so removing a tag must not
// make one.  What comes before may be in an earlier chunk and what follows may
// be in a later one, and an unseen character is taken to be the worst one.
func (p *sanitizerPolicy) appendSpaceIfJoinWouldMakeCommentDelimiter(
	result []byte, text string, pos int) []byte {
	len_ := len(text)
	r0 := unseenChar
	if pos < len_ {
		r0 = rune(text[pos])
	}
	r1 := unseenChar
	if pos+1 < len_ {
		r1 = rune(text[pos+1])
	}
	joins := false
	// "-->" split by the join, as "--" + ">" or as "-" + "->".
	if endsWithRunes(result, "--", p.literalTextTail) &&
		(r0 == '>' || r0 == unseenChar) {
		joins = true
	} else if endsWithRunes(result, "-", p.literalTextTail) &&
		(r0 == '-' || r0 == unseenChar) && (r1 == '>' || r1 == unseenChar) {
		joins = true
	} else if endsWithRunes(result, "<!", p.literalTextTail) &&
		(r0 == '-' || r0 == unseenChar) && (r1 == '-' || r1 == unseenChar) {
		// "<!--" the same way.  The third split, after the '<', cannot happen:
		// a '<' left before a removed range goes with it.
		joins = true
	} else if endsWithRunes(result, "<!-", p.literalTextTail) &&
		(r0 == '-' || r0 == unseenChar) {
		joins = true
	}
	if joins {
		result = append(result, ' ')
	}
	return result
}

// unseenChar stands for a character in another chunk, which may be any
// character.
const unseenChar = '\uFFFF'

// endsWithRunes reports whether the text emitted for this literal-content
// element so far ends with suffix, looking into literalTextTail for what an
// earlier chunk emitted.
func endsWithRunes(result []byte, suffix, literalTextTail string) bool {
	resultLen := len(result)
	for k, n := 0, len(suffix); k < n; k++ {
		want := suffix[n-1-k]
		var got byte
		if k < resultLen {
			got = result[resultLen-1-k]
		} else {
			t := len(literalTextTail) - (k - resultLen) - 1
			if t < 0 {
				return false
			}
			got = literalTextTail[t]
		}
		if got != want {
			return false
		}
	}
	return true
}

// rememberLiteralTextTail keeps the end of a chunk for endsWithRunes to look
// back into.
func (p *sanitizerPolicy) rememberLiteralTextTail(emitted string) {
	n := len(emitted)
	if n >= literalTextTailLength {
		p.literalTextTail = emitted[n-literalTextTailLength:]
	} else if n != 0 {
		tail := p.literalTextTail + emitted
		tailLen := len(tail)
		if tailLen <= literalTextTailLength {
			p.literalTextTail = tail
		} else {
			p.literalTextTail = tail[tailLen-literalTextTailLength:]
		}
	}
}

// literalTextTailLength is the longest part of a comment delimiter that can
// precede a join.
const literalTextTailLength = 3

// recordDroppedRange records one range removed from a literal-content text
// chunk.
func (p *sanitizerPolicy) recordDroppedRange(start, end int) {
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
		grown := make([]int, max(16, len(p.droppedRanges)*2))
		copy(grown, p.droppedRanges)
		p.droppedRanges = grown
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
		p.droppedTextListener.DroppedText(
			elementName, text[p.droppedRanges[k]:p.droppedRanges[k+1]])
	}
}

// isLiteralContentElement reports whether the text of an element kept as
// adjustedElementName reaches a browser as written, so that a tag in it would
// be a tag to the browser and stripTags has to run over it.
//
// The renderer escapes the text of the elements it renames -- xmp, listing and
// plaintext become pre -- and escapes the content of every element inside svg
// or math, which a browser parses as markup.  Where the output is one of those
// renderers the filter follows it exactly, so that nothing is stripped from text
// the renderer escapes anyway.  Any other EventReceiver may write the text as
// it stands, under the name the policy gives it, so for those every element
// whose content the lexer read as raw text is filtered, wherever it sits.
func (p *sanitizerPolicy) isLiteralContentElement(adjustedElementName string) bool {
	if p.outIsLibraryRenderer {
		return emitsContentLiterally(
			safeName(adjustedElementName), p.inForeignContent)
	}
	return emitsContentLiterally(adjustedElementName, false)
}

// holdsTextAsForeignElement reports whether an element that the output parser
// inserts as SVG or MathML holds text although its HTML namesake does not by
// default.  A tbody there is not a table part whose text a browser
// foster-parents out but an ordinary foreign element with a text child, so its
// text stays unless the author disallowed text in that name.  Without this, the
// text inside such an element under a list was kept only because the list item
// the balancer implied for it, which a browser never creates, was the container
// judged (#492).  A name a browser reads literally in HTML, such as style, is
// not relaxed: its text is a stylesheet or script wherever it is written, and
// needs AllowTextIn on that name.  Inside retained HTML template contents the
// template's own context answers, as it does for every other output namespace
// decision here.
func (p *sanitizerPolicy) holdsTextAsForeignElement(
	elementName string, attrs *AttrList) bool {
	if emitsContentLiterally(elementName, false) {
		return false
	}
	templateContext := p.currentOutputTemplateForeignContent()
	context := p.outputForeignContent
	if templateContext != nil {
		context = templateContext
	}
	return context.startTagUsesForeignContentRules(elementName, attrs)
}

// OpenTag applies policy to a start tag.
func (p *sanitizerPolicy) OpenTag(elementName string, attrs *AttrList) {
	p.openTag(elementName, attrs, openTagModeNormal)
}

// OpenTagWithoutOutput applies element and text policy while deliberately
// emitting no tag.
func (p *sanitizerPolicy) OpenTagWithoutOutput(
	elementName string, attrs *AttrList) {
	p.openTag(elementName, attrs, openTagModeSuppress)
}

// OpenTagWithoutOutputWithInheritedTextGate stacks no output element and keeps
// the current output text gate.
func (p *sanitizerPolicy) OpenTagWithoutOutputWithInheritedTextGate(
	elementName string, attrs *AttrList) {
	p.openTag(elementName, attrs, openTagModeSuppressInheritTextGate)
}

// OpenTagWithoutOutputOrContent applies policy while deliberately emitting
// neither tag nor contents.
func (p *sanitizerPolicy) OpenTagWithoutOutputOrContent(
	elementName string, attrs *AttrList) {
	p.openTag(elementName, attrs, openTagModeSuppressSubtree)
}

// OpenTagWithSuppressedContent emits a kept start while suppressing everything
// through its end.
func (p *sanitizerPolicy) OpenTagWithSuppressedContent(
	elementName string, attrs *AttrList) {
	p.openTag(elementName, attrs, openTagModeEmitSuppressSubtree)
}

// OpenTablePartWithInheritedTextGate emits a table part while retaining the
// enclosing output text gate.
func (p *sanitizerPolicy) OpenTablePartWithInheritedTextGate(
	elementName string, attrs *AttrList) {
	p.openTag(elementName, attrs, openTagModeInheritTextGate)
}

// IsSuppressingOutputAndContent reports whether a prior suppressed start still
// suppresses its input subtree.
func (p *sanitizerPolicy) IsSuppressingOutputAndContent() bool {
	return p.suppressOutputAndContent
}

// IsSuppressingText reports whether the current policy text gate suppresses
// text.
func (p *sanitizerPolicy) IsSuppressingText() bool {
	return p.skipText
}

// OpenReopenedTable emits a synthetic table only if policy keeps it as a table.
func (p *sanitizerPolicy) OpenReopenedTable(attrs *AttrList) {
	p.openTag("table", attrs, openTagModeReopenedTable)
}

// ReopenedTableWasRenamed reports whether the last synthetic table was
// suppressed after being renamed.
func (p *sanitizerPolicy) ReopenedTableWasRenamed() bool {
	return p.reopenedTableWasRenamed
}

// openTagMode names the ways the balancer can hand a start tag to the policy.
type openTagMode int

const (
	openTagModeNormal openTagMode = iota
	openTagModeReopenedTable
	openTagModeSuppress
	openTagModeSuppressInheritTextGate
	openTagModeSuppressSubtree
	openTagModeEmitSuppressSubtree
	openTagModeInheritTextGate
)

// openTag applies element and attribute policy to one start tag.
func (p *sanitizerPolicy) openTag(
	elementName string, attrs *AttrList, mode openTagMode) {
	usesPreparedStart := mode != openTagModeReopenedTable &&
		p.preparedSomeElement && elementName == p.preparedElementName &&
		attrs == p.preparedElementAttrs
	p.outputElementNameForLastOpenTag = ""
	p.outputElementForLastOpenTagUsedForeignContentRules = false
	if !usesPreparedStart {
		p.outputSelectRetiredForLastOpenTag = false
		p.inputSelectRetiredForLastOpenTag = false
	}
	p.reopenedTableWasRenamed = false
	if p.inKeptLiteralElement {
		p.skippedLastTagAsAttributeless = false
		if usesPreparedStart {
			p.clearPreparedFormStart()
		}
		p.deferOpenTag(elementName)
		return
	}
	var policies *ElementAndAttributePolicies
	var adjustedElementName string
	if usesPreparedStart {
		policies = p.preparedPolicies
		adjustedElementName = p.preparedAdjustedElementName
		p.skippedLastTagAsAttributeless = p.preparedSkippedAsAttributeless
		p.clearPreparedFormStart()
	} else {
		var ok bool
		policies, ok = p.elAndAttrPolicies[elementName]
		adjustedElementName = p.applyPolicies(elementName, attrs, policies, ok)
		p.skippedLastTagAsAttributeless = false
	}
	p.reopenedTableWasRenamed = mode == openTagModeReopenedTable &&
		adjustedElementName != "" && adjustedElementName != "table"
	if p.suppressOutputAndContent || mode == openTagModeSuppressSubtree {
		if !isVoidElement(elementName) {
			p.push(elementName, "")
			p.suppressOutputAndContent = true
			p.skipText = true
		}
		return
	}
	if adjustedElementName != "" {
		if !p.skippedLastTagAsAttributeless &&
			!(attrs.IsEmpty() && policies.htmlTagSkipType.skipAvailability()) {
			inheritedTextGate := p.skipText
			ignoreNestedSelect := modeEmitsOutput(mode) &&
				p.prepareForSelectExit(adjustedElementName)
			inheritRetiredSelectTextGate :=
				p.inputSelectRetiredForLastOpenTag && p.skipText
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
				// An element policy can introduce a form where the input parser
				// has no form start to ignore.  Do not serialize a start/end pair
				// that a browser would instead interpret as an ignored start
				// followed by an end that clears the existing pointer.
				p.deferOpenTag(elementName)
				return
			}
			if mode == openTagModeReopenedTable &&
				adjustedElementName == "table" &&
				!p.outputForeignContent.startTagUsesForeignContentRules(
					adjustedElementName, attrs) &&
				!(p.inForeignContent && !p.outputForeignContent.isInForeignContent()) {
				p.PrepareOutputForHtmlStart(adjustedElementName, attrs)
			}
			if mode == openTagModeNormal || mode == openTagModeEmitSuppressSubtree ||
				mode == openTagModeInheritTextGate ||
				(mode == openTagModeReopenedTable && adjustedElementName == "table") {
				p.writeOpenTag(policies, adjustedElementName, attrs)
				if inheritRetiredSelectTextGate {
					p.skipText = true
				}
				if mode == openTagModeInheritTextGate &&
					isHtmlTablePart(adjustedElementName) &&
					!p.outputElementForLastOpenTagUsedForeignContentRules &&
					!isVoidElement(elementName) {
					// Outside a physical table a browser ignores these start tags,
					// so their ordinary structural text rules do not create
					// containers.  Carry the gate from where their text lands,
					// while retaining an explicit rule on the author's current
					// input name.
					p.skipText = inheritedTextGate ||
						setContains(p.disallowedTextContainers, elementName)
				}
				if mode == openTagModeEmitSuppressSubtree {
					p.suppressOutputAndContent = true
					p.skipText = true
				}
			} else if !isVoidElement(elementName) {
				p.push(elementName, "")
				if mode != openTagModeSuppressInheritTextGate {
					p.skipText = setContains(p.disallowedTextContainers, elementName) ||
						(!setContains(p.allowedTextContainers, elementName) &&
							!p.holdsTextAsForeignElement(elementName, attrs)) ||
						// No tag is written for this element, so its text lands
						// in the nearest emitted element.  Text the policy
						// disallows there stays out: judging only by this
						// element's gate let a suppressed cell admit text into a
						// form the policy disallows text in, which the next pass
						// then removed.
						(p.outputContainerElementName != "" &&
							setContains(p.disallowedTextContainers,
								p.outputContainerElementName)) ||
						// An emitted HTML breakout can leave the renderer's lexical
						// SVG/Math nesting open after the browser context has left
						// it.  Text from a suppressed table part cannot be placed
						// safely in that stale lexical context, so fail closed for
						// that text.  Inside an integration point the foreign root
						// is still on the browser's stack and HTML rules apply to
						// what is inserted there, so the text goes where it would in
						// any HTML container.
						(p.inForeignContent &&
							!p.outputForeignContent.isInForeignContent() &&
							p.outputForeignContent.outermostForeignElementName() == "")
				}
			}
			return
		}
		// The element was allowed; it goes only because no attribute survived.
		p.skippedLastTagAsAttributeless = true
	}
	p.deferOpenTag(elementName)
}

// PrepareOutputForHtmlStart closes an output container that a browser would
// close before inserting adjustedElementName, while retaining its input names as
// dropped logical entries for later end tags and text-policy state.
func (p *sanitizerPolicy) PrepareOutputForHtmlStart(
	adjustedElementName string, attrs *AttrList) {
	foreignElementsToClose :=
		p.outputForeignContent.foreignElementsPoppedByStartTag(
			adjustedElementName, attrs)
	if foreignElementsToClose != 0 {
		inputIndex := len(p.openElementStack)
		for inputIndex > 0 && foreignElementsToClose != 0 {
			inputIndex -= 2
			if p.openElementStack[inputIndex+1] != "" {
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
			if outputName == "p" {
				p.retireOutputSuffixKeepingLogical(i - 1)
				break
			}
			if isButtonScopeBoundary(outputName) {
				break
			}
		}
	}
	child := tables.indexForName(adjustedElementName)
	for {
		parentAdjustedIndex := -1
		for i := len(p.openElementStack) - 1; i > 0; i -= 2 {
			if p.openElementStack[i] != "" {
				parentAdjustedIndex = i
				break
			}
		}
		if parentAdjustedIndex < 0 {
			return
		}
		parentName := p.openElementStack[parentAdjustedIndex]
		parent := tables.indexForName(parentName)
		if tables.canContain(parent, child) {
			return
		}
		p.retireOutputSuffixKeepingLogical(parentAdjustedIndex - 1)
	}
}

// isButtonScopeBoundary reports whether an HTML element bounds the scope in
// which a paragraph can end.
func isButtonScopeBoundary(name string) bool {
	return name == "applet" || name == "button" || name == "caption" ||
		name == "html" || name == "marquee" || name == "object" ||
		name == "table" || name == "td" || name == "template" ||
		name == "th"
}

// retireOutputSuffixKeepingLogical retires an output suffix without consuming
// its logical input entries.
func (p *sanitizerPolicy) retireOutputSuffixKeepingLogical(inputNameIndex int) {
	n := len(p.openElementStack)
	retiredFormOffset := -1
	if p.retiredFormInputIndex >= inputNameIndex {
		retiredFormOffset = (p.retiredFormInputIndex - inputNameIndex) / 2
	}
	var logicalSuffix []string
	var suffixSuppression []bool
	for i := inputNameIndex; i < n; i += 2 {
		logicalSuffix = append(logicalSuffix, p.openElementStack[i])
		suffixSuppression = append(suffixSuppression,
			p.suppressionAfterOpen(i/2, n/2))
		if i+1 < n && p.openElementStack[i+1] == "select" &&
			!p.outputElementInForeignContent.get(i/2) {
			p.outputSelectRetiredForLastOpenTag = true
		}
	}
	p.closeStackFromInputIndex(inputNameIndex)
	for i := 0; i < len(logicalSuffix); i++ {
		p.deferOpenTag(logicalSuffix[i])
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

// suppressionAfterOpen returns the suppression state immediately after the open
// at depth.
func (p *sanitizerPolicy) suppressionAfterOpen(depth, depthCount int) bool {
	if depth+1 < depthCount {
		return p.suppressOutputAndContentBeforeOpen.get(depth + 1)
	}
	return p.suppressOutputAndContent
}

// outputFormStartWouldBeIgnored reports whether the browser would ignore this
// policy-produced form start.
func (p *sanitizerPolicy) outputFormStartWouldBeIgnored(
	adjustedElementName string, attrs *AttrList) bool {
	return adjustedElementName == "form" &&
		p.outputForeignContent.formElementPointerIsSet() &&
		!p.outputForeignContent.startTagUsesForeignContentRules(
			adjustedElementName, attrs) &&
		!p.hasOpenOutputTemplateBelow(len(p.openElementStack))
}

// clearPreparedFormStart forgets a prepared start tag.
func (p *sanitizerPolicy) clearPreparedFormStart() {
	p.preparedElementName = ""
	p.preparedElementAttrs = nil
	p.preparedPolicies = nil
	p.preparedAdjustedElementName = ""
	p.preparedSkippedAsAttributeless = false
	p.preparedSomeElement = false
}

// prepareForSelectExit prepares an emitted start that changes the HTML
// in-select insertion mode.
func (p *sanitizerPolicy) prepareForSelectExit(adjustedElementName string) bool {
	htmlName := toLowerCase(adjustedElementName)
	exitsSelect := htmlName == "input" || htmlName == "keygen" ||
		htmlName == "select" || htmlName == "textarea"
	if !exitsSelect {
		return false
	}
	// Search the emitted stack for an HTML select instead of trusting the
	// current lexical namespace.  SVG and MathML roots written inside a select
	// are ignored by tree construction, although the lexical tracker enters
	// them, so an input after either root still exits the select.
	p.outputSelectRetiredForLastOpenTag = p.RetireOutputSelectForHtmlStart()
	// A select start seen in the in-select insertion mode closes the open
	// select but is not reprocessed, so it produces no element of its own.
	return p.outputSelectRetiredForLastOpenTag && htmlName == "select"
}

// modeEmitsOutput reports whether this mode may serialize the adjusted start
// tag.
func modeEmitsOutput(mode openTagMode) bool {
	return mode == openTagModeNormal || mode == openTagModeEmitSuppressSubtree ||
		mode == openTagModeInheritTextGate
}

// isHtmlTablePart reports whether HTML tree construction gives this local name
// table semantics.
func isHtmlTablePart(elementName string) bool {
	switch toLowerCase(elementName) {
	case "caption", "col", "colgroup", "table", "tbody", "td", "tfoot", "th",
		"thead", "tr":
		return true
	}
	return false
}

// SkippedLastTagAsAttributeless reports whether the last allowed element was
// skipped for having no attribute.
func (p *sanitizerPolicy) SkippedLastTagAsAttributeless() bool {
	return p.skippedLastTagAsAttributeless
}

// applyPolicies applies the attribute and element policies to a start tag,
// returning the adjusted element name, or "" when the element is dropped.
func (p *sanitizerPolicy) applyPolicies(
	elementName string, attrs *AttrList,
	policies *ElementAndAttributePolicies, ok bool) string {
	if !ok {
		return ""
	}
	for i := 0; i < attrs.Len(); i++ {
		name := attrs.Name(i)
		attrPolicy, allowed := policies.attrPolicies[name]
		if !allowed {
			value := attrs.Value(i)
			p.reportDiscardedAttribute(name, value)
			attrs.RemoveRange(2*i, 2*i+2)
			i--
			continue
		}
		value := attrs.Value(i)
		adjustedValue, allowedValue := attrPolicy.Apply(elementName, name, value)
		if !allowedValue {
			p.reportDiscardedAttribute(name, value)
			attrs.RemoveRange(2*i, 2*i+2)
			i--
			continue
		}
		attrs.SetValue(i, adjustedValue)
	}

	// Now that we know which attributes are allowed, make sure the names are
	// unique.
	removeDuplicateAttributes(attrs)

	adjustedElementName, allowed :=
		policies.elPolicy.Apply(elementName, attrs)
	if !allowed {
		return ""
	}
	return canonicalElementName(adjustedElementName)
}

// reportDiscardedAttribute reports an attribute-policy rejection without
// invoking user code.
func (p *sanitizerPolicy) reportDiscardedAttribute(name, value string) {
	if p.discardedAttributeListener != nil {
		p.discardedAttributeListener.discardedAttribute(name, value)
	}
}

// CloseTag applies policy to an end tag.
func (p *sanitizerPolicy) CloseTag(elementName string) {
	n := len(p.openElementStack)
	for i := n; i > 0; {
		i -= 2
		openElementName := p.openElementStack[i]
		if elementName == openElementName {
			if p.retiredFormDefersToOutputFormatting &&
				p.retiredFormInputIndex == n-2 &&
				i == p.retiredFormInputIndex-2 &&
				tables.resumableElement(
					tables.indexForName(canonicalElementName(elementName))) &&
				p.openElementStack[i+1] != "" &&
				tables.resumableElement(tables.indexForName(
					p.openElementStack[i+1])) {
				// The serialized formatting element is outside the implied table,
				// but a browser's adoption-agency rules can put its fostered text
				// inside that formatting and its later text directly in the form.
				// Close the output formatting without consuming the logical form,
				// then make the form's own gate current again.
				p.CloseRetiredFormTextContext()
				p.closeStackFromInputIndex(i)
				p.OpenRetiredFormTextContext()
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
		tagNameToClose := p.openElementStack[j]
		if tagNameToClose != "" {
			p.closeOutputElement(tagNameToClose, j)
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
	p.suppressOutputAndContent =
		p.suppressOutputAndContentBeforeOpen.get(depth)
	p.suppressOutputAndContentBeforeOpen.clearRange(depth, n/2)
	p.inKeptLiteralElement = p.inKeptLiteralBeforeOpen.get(depth)
	p.inKeptLiteralBeforeOpen.clearRange(depth, n/2)
	p.inKeptCdataElement = p.inKeptCdataBeforeOpen.get(depth)
	p.inForeignContent = p.inForeignContentBeforeOpen.get(depth)
	p.keptCdataElementName = p.keptCdataNameBeforeOpen[depth]
	p.outputContainerElementName = p.outputContainerBeforeOpen[depth]
	p.outputContainerBeforeOpen = p.outputContainerBeforeOpen[:depth]
	p.keptCdataNameBeforeOpen = p.keptCdataNameBeforeOpen[:depth]
}

// writeOpenTag writes a kept start tag to the output.
func (p *sanitizerPolicy) writeOpenTag(
	policies *ElementAndAttributePolicies, adjustedElementName string,
	attrs *AttrList) {
	p.outputElementNameForLastOpenTag = adjustedElementName
	elementName := policies.elementName
	// Whether a close tag will come for this element depends on the name the
	// author wrote, which is the one the lexer and the tag balancer see, not on
	// the name the policy emitted it under.  The stack follows suit, so that
	// every entry on it is one a close tag can pop.
	if isVoidElement(elementName) {
		adjustedIsVoid := isVoidElement(adjustedElementName)
		p.processOutputStartTag(adjustedElementName, attrs, adjustedIsVoid)
		p.outputElementForLastOpenTagUsedForeignContentRules =
			p.outputForeignContent.lastTagUsedForeignContentRules()
		p.out.OpenTag(adjustedElementName, attrs)
		if !adjustedIsVoid {
			// Renamed to an element that needs closing, which nothing upstream
			// will do: closed at once, so it does not swallow what follows.
			if adjustedElementName == "form" &&
				!p.outputElementForLastOpenTagUsedForeignContentRules &&
				!p.hasOpenOutputTemplateBelow(len(p.openElementStack)) {
				p.outputForeignContent.markFormElementPointerSet()
			}
			p.processOutputEndTag(adjustedElementName)
			p.out.CloseTag(adjustedElementName)
			if adjustedElementName == "form" &&
				!p.outputElementForLastOpenTagUsedForeignContentRules &&
				!p.hasOpenOutputTemplateBelow(len(p.openElementStack)) {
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
		p.push(elementName, "")
		p.skipText = p.skipText || p.SuppressesTextWhenDropped(elementName)
		p.processOutputStartTag(adjustedElementName, attrs, true)
		p.outputElementForLastOpenTagUsedForeignContentRules =
			p.outputForeignContent.lastTagUsedForeignContentRules()
		p.out.OpenTag(adjustedElementName, attrs)
		return
	}
	p.push(elementName, adjustedElementName)
	// A kept element is the container for the text inside it.  Whether it may
	// hold text was said of the name the author wrote, which is the name the
	// builder's methods take, so that is the name judged.  An element the policy
	// emits under a name a browser reads literally, such as style, is held to
	// the same bar as one written under that name: text in it needs AllowTextIn
	// on that name too.
	literal := p.isLiteralContentElement(adjustedElementName)
	p.skipText = setContains(p.disallowedTextContainers, elementName) ||
		(!setContains(p.allowedTextContainers, elementName) &&
			!p.holdsTextAsForeignElement(adjustedElementName, attrs)) ||
		(literal && !setContains(p.allowedTextContainers, adjustedElementName))
	enteringKeptCdata := literal && !p.skipText
	if !p.inKeptCdataElement && enteringKeptCdata {
		p.keptCdataElementName = adjustedElementName
		p.literalTextTail = ""
	}
	p.inKeptLiteralElement = p.inKeptLiteralElement || literal
	p.inKeptCdataElement = p.inKeptCdataElement || enteringKeptCdata
	// Judged before this element is in foreign content itself: a browser parses
	// the content of an svg or math element as markup, but the element's own tag
	// sits in whatever contains it.
	p.inForeignContent = p.inForeignContent ||
		setContains(foreignContentRootElementNames, adjustedElementName)
	opensHtmlTemplate := p.opensHtmlOutputTemplate(
		elementName, adjustedElementName, attrs)
	if opensHtmlTemplate {
		// Preserve the legacy conservative tracker at the template boundary,
		// while freezing any parent template context for later restoration.
		p.outputForeignContent.processStartTag(adjustedElementName, attrs, false)
	} else {
		p.processOutputStartTag(adjustedElementName, attrs, false)
	}
	p.outputElementForLastOpenTagUsedForeignContentRules =
		p.outputForeignContent.lastTagUsedForeignContentRules()
	p.outputElementInForeignContent.setAt(
		len(p.openElementStack)/2-1,
		p.outputElementForLastOpenTagUsedForeignContentRules)
	if isFormScopeOutputBoundary(adjustedElementName,
		p.outputElementForLastOpenTagUsedForeignContentRules) {
		p.formScopeOutputEntries.add(len(p.openElementStack) - 1)
	}
	p.out.OpenTag(adjustedElementName, attrs)
	p.outputNestingDepth++
	p.outputContainerElementName = adjustedElementName
	if opensHtmlTemplate {
		p.pushOutputTemplateForeignContent()
	}
	if adjustedElementName == "form" &&
		!p.outputElementForLastOpenTagUsedForeignContentRules &&
		!p.hasOpenOutputTemplateBelow(len(p.openElementStack)-1) {
		p.outputForeignContent.markFormElementPointerSet()
	}
}

// closeOutputElement writes an end tag and keeps the modeled output form pointer
// in sync.
func (p *sanitizerPolicy) closeOutputElement(
	adjustedElementName string, stackIndex int) {
	elementIsForeign := p.outputElementInForeignContent.get(stackIndex / 2)
	closesHtmlTemplate := p.closesActiveHtmlOutputTemplate(
		adjustedElementName, elementIsForeign)
	if closesHtmlTemplate {
		p.outputForeignContent.processEndTag(adjustedElementName)
	} else {
		p.processOutputEndTag(adjustedElementName)
	}
	p.out.CloseTag(adjustedElementName)
	p.outputNestingDepth--
	if closesHtmlTemplate {
		p.popOutputTemplateForeignContent()
	}
	if adjustedElementName == "form" && !elementIsForeign &&
		!p.hasOpenOutputTemplateBelow(stackIndex) {
		p.outputForeignContent.clearFormElementPointer()
	}
}

// hasOpenOutputTemplateBelow reports whether an emitted template remains below
// stackIndex.
func (p *sanitizerPolicy) hasOpenOutputTemplateBelow(stackIndex int) bool {
	for i := 1; i < stackIndex; i += 2 {
		if !p.outputElementInForeignContent.get(i/2) &&
			p.openElementStack[i] == "template" {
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
		if adjustedElementName == "table" {
			sawTable = true
		} else if adjustedElementName == "form" {
			return sawTable
		}
	}
	return false
}

// deferOpenTag stacks an element the policy is not emitting.
func (p *sanitizerPolicy) deferOpenTag(elementName string) {
	if !isVoidElement(elementName) {
		p.push(elementName, "")
		// A dropped element is not a container in the output, so the gate stays
		// as it was -- unless the element's content must not surface as text.
		p.skipText = p.skipText || p.SuppressesTextWhenDropped(elementName)
	}
}

// push pushes an element onto openElementStack, remembering the gates in effect
// before it so that CloseTag can restore them.
func (p *sanitizerPolicy) push(elementName, adjustedElementName string) {
	depth := len(p.openElementStack) / 2
	p.skipTextBeforeOpen.setAt(depth, p.skipText)
	p.inKeptLiteralBeforeOpen.setAt(depth, p.inKeptLiteralElement)
	p.suppressOutputAndContentBeforeOpen.setAt(depth, p.suppressOutputAndContent)
	p.inKeptCdataBeforeOpen.setAt(depth, p.inKeptCdataElement)
	p.inForeignContentBeforeOpen.setAt(depth, p.inForeignContent)
	p.keptCdataNameBeforeOpen = append(p.keptCdataNameBeforeOpen, p.keptCdataElementName)
	p.outputContainerBeforeOpen = append(p.outputContainerBeforeOpen, p.outputContainerElementName)
	p.outputElementInForeignContent.clear(depth)
	p.openElementStack = append(p.openElementStack, elementName, adjustedElementName)
	if adjustedElementName != "" &&
		isTableScopeOutputName(adjustedElementName) {
		p.tableScopeOutputEntries.add(len(p.openElementStack) - 1)
	}
}

// isTableScopeOutputName reports the output names that
// FormStartTagUsesTableRules decides on.
func isTableScopeOutputName(adjustedElementName string) bool {
	return adjustedElementName == "table" ||
		adjustedElementName == "caption" ||
		adjustedElementName == "select" ||
		adjustedElementName == "td" ||
		adjustedElementName == "template" ||
		adjustedElementName == "th"
}

// isFormScopeOutputBoundary reports whether an emitted element bounds the scope
// of an HTML form end tag.
func isFormScopeOutputBoundary(
	adjustedElementName string, usesForeignContentRules bool) bool {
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
func (p *sanitizerPolicy) forgetIndexedOutputEntriesFrom(stackIndex int) {
	for !p.tableScopeOutputEntries.isEmpty() &&
		p.tableScopeOutputEntries.getLast() >= stackIndex {
		p.tableScopeOutputEntries.removeLast()
	}
	for !p.formScopeOutputEntries.isEmpty() &&
		p.formScopeOutputEntries.getLast() >= stackIndex {
		p.formScopeOutputEntries.removeLast()
	}
}

// SuppressesTextWhenDropped reports whether text directly inside a dropped
// canonElementName is suppressed rather than emitted where the element was: its
// content is never meant to be read as text, or the policy disallowed text in
// it.
func (p *sanitizerPolicy) SuppressesTextWhenDropped(elementName string) bool {
	return setContains(SkippableElementContent, elementName) ||
		setContains(p.disallowedTextContainers, elementName)
}

// removeDuplicateAttributes removes attributes with the same name.
//
// HTML5 says "There must never be two or more attributes on the same start tag
// whose names are an ASCII case-insensitive match for each other."
//
// Empirically, given
//
//	<!doctype html><html><body>
//	<script id="first" id="last">
//	var scriptElement = document.getElementsByTagName('script')[0];
//	document.body.appendChild(
//	  document.createTextNode(scriptElement.getAttribute('id')));
//	</script>
//
// Firefox, Safari and Chrome all show "first" so we eliminate from the right.
func removeDuplicateAttributes(attrs *AttrList) {
	firstLetterMask := 0
	n := len(attrs.Pairs)
	// attrs.Pairs[:k] contains the non-duplicate parts of attrs that have been
	// processed thus far.
	k := 0
attrLoop:
	for i := 0; i < n; i += 2 {
		name := attrs.Pairs[i]

		if len(name) == 0 {
			continue attrLoop
		}

		firstCharIndex := int(name[0]) - 'a'
		// Don't be O(n**2) in the common case by checking whether the first
		// letter has been seen on any other attribute.
		if 0 <= firstCharIndex && firstCharIndex < 26 {
			firstCharBit := 1 << firstCharIndex
			if firstLetterMask&firstCharBit == 0 {
				firstLetterMask |= firstCharBit
				// Preserve the attribute.
				if k != i {
					attrs.Pairs[k] = name
					attrs.Pairs[k+1] = attrs.Pairs[i+1]
				}
				k += 2
				continue attrLoop
			}
		}
		// Look for a duplicate.  attrs alternates names and values, so step by
		// two to compare against names only; comparing against a value would drop
		// an attribute whose name matches an earlier value.
		for j := k - 2; j >= 0; j -= 2 {
			if attrs.Pairs[j] == name {
				continue attrLoop
			}
		}
		// Preserve the attribute.
		if k != i {
			attrs.Pairs[k] = name
			attrs.Pairs[k+1] = attrs.Pairs[i+1]
		}
		k += 2
	}
	if k != n {
		attrs.Pairs = attrs.Pairs[:k]
	}
}

// copyPolicies copies a map of element and attribute policies.
func copyPolicies(m map[string]*ElementAndAttributePolicies) map[string]*ElementAndAttributePolicies {
	out := make(map[string]*ElementAndAttributePolicies, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// setCopyOf copies a set of strings.
func setCopyOf(s map[string]struct{}) map[string]struct{} {
	out := make(map[string]struct{}, len(s))
	for k := range s {
		out[k] = struct{}{}
	}
	return out
}
