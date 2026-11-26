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

// This file holds the tag balancer's queries about the policy's emitted output.

// hasOpenLinkInFormattingScope reports whether an a is open above the nearest
// formatting marker, which is when a browser ends it before opening another a:
// the adoption agency algorithm runs for an a on the list of active formatting
// elements after the last marker, and a link inside a table cell leaves one
// outside the table alone.
//
// The scan looks no further down than lowerBound: a link below a forwarded
// foreign root is out of scope for a link inside the root's integration point,
// as it is for a browser's adoption agency algorithm.
func (b *TagBalancer) hasOpenLinkInFormattingScope(lowerBound int) bool {
	for i := b.outputElements.length() - 1; i >= maxInt(0, lowerBound); i-- {
		openElementIndex := b.outputElements.get(i)
		if openElementIndex == aTag {
			return true
		}
		if openElementIndex != noOutputElement &&
			formattingMarkers.get(openElementIndex) {
			return false
		}
	}
	return false
}

// outputElementIndexForLastOpenTag returns the output counterpart of an input
// element just sent downstream.
//
// Receivers other than the library policy cannot provide this feedback, so the
// traditional input-based balancing is preserved for them.
func (b *TagBalancer) outputElementIndexForLastOpenTag(inputElementIndex int) int {
	if p, ok := b.underlying.(OpenTagOutputPolicy); ok {
		if p.OutputSelectRetiredForLastOpenTag() {
			b.markOutputSelectRetired()
		}
		outputElementName := p.OutputElementNameForLastOpenTag()
		if outputElementName != "" {
			return tables.indexForName(canonicalElementName(outputElementName))
		}
		return noOutputElement
	}
	return inputElementIndex
}

// lastOutputElementUsedForeignContentRules reports whether the most recently
// emitted element is in SVG or MathML.
func (b *TagBalancer) lastOutputElementUsedForeignContentRules() bool {
	p, ok := b.underlying.(OpenTagOutputPolicy)
	return ok && p.OutputElementForLastOpenTagUsedForeignContentRules()
}

// lastOutputElementStartsForeignContent reports whether policy renamed the most
// recent output to an SVG or MathML root.
func (b *TagBalancer) lastOutputElementStartsForeignContent(inputElementName string) bool {
	p, ok := b.underlying.(OpenTagOutputPolicy)
	if !ok {
		return false
	}
	outputName := p.OutputElementNameForLastOpenTag()
	if outputName == "" {
		return false
	}
	canonOutputName := canonicalElementName(outputName)
	return inputElementName != canonOutputName && isForeignContentRoot(canonOutputName)
}

// isOutputInForeignContent reports whether a foreign table-part token will
// actually be written in foreign content.  A receiver without policy feedback
// keeps the legacy balancing behavior, including its nesting-limit accounting.
func (b *TagBalancer) isOutputInForeignContent() bool {
	policy := b.pushedOutTablePolicy()
	return policy != nil && policy.IsOutputInForeignContent()
}

// textIsInForeignContent reports whether the insertion point is under SVG or
// MathML rules: the current node below is foreign and not an integration point.
//
// It is asked as a start tag for a, a name that does not break out of foreign
// content, so the answer describes the insertion point rather than any
// particular tag.
func (b *TagBalancer) textIsInForeignContent() bool {
	noAttrs := newAttrList()
	policy := b.pushedOutTablePolicy()
	if policy != nil {
		return policy.OutputStartTagUsesForeignContentRules("a", noAttrs)
	}
	return b.foreignContent.startTagUsesForeignContentRules("a", noAttrs)
}

// forwardedForeignRootBoundary returns the stack depth of the innermost
// forwarded SVG or MathML root that the output entered, when the content
// arriving now goes inside that root, or -1.
//
// Entries below that depth were open before the root; a browser inserts the
// content into the foreign node, or the integration point, inside the root, so
// those entries imply no wrapper for it and do not close for it.  The list item
// implied for a list's content used to land inside a forwarded svg that way, and
// li is a breakout name, so a browser popped the svg and read the SVG textarea
// or a beside it as HTML (#492).
//
// Table parts keep their table structure wherever they are.
func (b *TagBalancer) forwardedForeignRootBoundary(elIndex int) int {
	if elIndex != textNode && tableParts.get(elIndex) {
		return -1
	}
	// Nothing is under a root the output parser has left: an emitted breakout
	// pops it there, and text or a later tag is HTML again.
	if b.outputForeignContentRootName() == "" {
		return -1
	}
	// The innermost forwarded root that the output entered and that the input
	// parser still has open.  A breakout pops the roots it breaks out of, so
	// after one the boundary is the next root out, if any.  When the input
	// parser has none open, but the output parser still does because the policy
	// dropped the breakout, the innermost emitted root stands.
	root := -1
	poppedInnerRoot := false
	rootIsOpen := false
	for i := b.passthroughForeignRoots.length() - 1; i >= 0; i-- {
		candidate := b.passthroughForeignRoots.get(i)
		if !b.passthroughOutputForeign.get(candidate) {
			continue
		}
		if root < 0 {
			root = candidate
		}
		if b.foreignContent.isNodeOpen(b.passthroughSerials.get(candidate)) {
			root = candidate
			rootIsOpen = true
			break
		}
		poppedInnerRoot = true
	}
	if root < 0 {
		return -1
	}
	rootDepth := b.passthroughDepths.get(root)
	// Text goes into the root's current node.  An element does when an HTML
	// entry is open above the root, at an integration point, or when it broke
	// out of an inner root only and so landed at the integration point inside
	// this one.  With neither, a foreign current node took the foreign path in
	// openTag before reaching here, and a breakout out of the last root is
	// judged against the HTML below it, as a browser inserts it there.
	inside := elIndex == textNode ||
		b.openElements.length() > rootDepth ||
		(rootIsOpen && poppedInnerRoot)
	if inside {
		return rootDepth
	}
	return -1
}

// outputForeignContentRootName returns the outermost foreign root the policy has
// actually emitted, or "" if that is not known.
func (b *TagBalancer) outputForeignContentRootName() string {
	policy := b.pushedOutTablePolicy()
	if policy != nil {
		return policy.OutputForeignContentRootName()
	}
	return ""
}

// outputStartTagUsesForeignContentRules reports whether the current output
// context applies foreign rules to this tag.
func (b *TagBalancer) outputStartTagUsesForeignContentRules(elementName string, attrs *AttrList) bool {
	policy := b.pushedOutTablePolicy()
	return policy != nil && policy.OutputStartTagUsesForeignContentRules(elementName, attrs)
}

// outputTemplateStartTagUsesForeignContentRules reports whether retained
// template contents apply foreign rules to this start.
func (b *TagBalancer) outputTemplateStartTagUsesForeignContentRules(elementName string, attrs *AttrList) bool {
	policy := b.pushedOutTablePolicy()
	return policy != nil && policy.OutputTemplateStartTagUsesForeignContentRules(elementName, attrs)
}

// outputStartTagUsesHtmlIntegrationPointRules reports whether output handles
// this HTML start at a foreign integration point.
func (b *TagBalancer) outputStartTagUsesHtmlIntegrationPointRules(elementName string, attrs *AttrList) bool {
	policy := b.pushedOutTablePolicy()
	return policy != nil && policy.OutputStartTagUsesHtmlIntegrationPointRules(elementName, attrs)
}

// outputContainerIsParagraph reports whether an HTML form start must close a
// policy-produced paragraph.
func (b *TagBalancer) outputContainerIsParagraph() bool {
	p, ok := b.underlying.(OpenTagOutputPolicy)
	if !ok {
		return false
	}
	return p.OutputContainerElementName() == "p"
}

// outputContainerIsAnchor reports whether an HTML start must close a
// policy-produced link.
func (b *TagBalancer) outputContainerIsAnchor() bool {
	p, ok := b.underlying.(OpenTagOutputPolicy)
	if !ok {
		return false
	}
	return p.OutputContainerElementName() == "a"
}

// pushedOutTablePolicy returns the pushed-out-table operations supported by the
// current policy, or nil.
func (b *TagBalancer) pushedOutTablePolicy() PushedOutTablePolicy {
	if policy, ok := b.underlying.(PushedOutTablePolicy); ok &&
		policy.SupportsPushedOutTableOperations() {
		return policy
	}
	return nil
}

// retirePendingUnrecognizedHtmlTextElement ends an HTML text element whose
// case-sensitive input name was not parsed as one.
//
// A browser treats the serialized name case-insensitively, so any later tag
// would otherwise be swallowed as text on the next parse.
func (b *TagBalancer) retirePendingUnrecognizedHtmlTextElement() {
	pending := b.pendingUnrecognizedHtmlTextElement
	if pending == "" {
		return
	}
	b.pendingUnrecognizedHtmlTextElement = ""
	passthrough := b.indexOfPassthroughNamed(pending)
	if passthrough >= 0 {
		b.closePassthrough(passthrough, true)
	}
}

// openElement opens one logical element, suppressing unsafe table structure if
// needed.
func (b *TagBalancer) openElement(inputElementIndex int, attrs *AttrList) int {
	return b.openElementImplied(inputElementIndex, attrs, false)
}

// openElementImplied opens one logical element, optionally treating an implied
// table as part of the structure below a synthetic table that the policy did not
// emit.
func (b *TagBalancer) openElementImplied(inputElementIndex int, attrs *AttrList, implied bool) int {
	inputElementName := tables.canonNameForIndex(inputElementIndex)
	policy := b.pushedOutTablePolicy()
	if policy != nil && b.shouldSuppressTablePartImplied(inputElementIndex, implied) {
		policy.OpenTagWithoutOutput(inputElementName, attrs)
		return noOutputElement
	}
	if policy != nil &&
		inputElementIndex != tableTagIndex &&
		tableParts.get(inputElementIndex) &&
		b.outputTableContextForStart() == -1 {
		policy.OpenTablePartWithInheritedTextGate(inputElementName, attrs)
	} else {
		b.underlying.OpenTag(inputElementName, attrs)
	}
	return b.outputElementIndexForLastOpenTag(inputElementIndex)
}

// shouldSuppressTablePart reports whether the nearest logical table was not
// re-opened in the output, making an emitted row, cell, section or column
// invalid there.
func (b *TagBalancer) shouldSuppressTablePart(elIndex int) bool {
	return b.shouldSuppressTablePartImplied(elIndex, false)
}

func (b *TagBalancer) shouldSuppressTablePartImplied(elIndex int, includeTable bool) bool {
	if (elIndex == tableTagIndex && !includeTable) || !tableParts.get(elIndex) {
		return false
	}
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if includeTable && b.openElements.get(i) == templateTag {
			return false
		}
		if b.outputTableUnavailable.get(i) {
			return true
		}
		if b.openElements.get(i) == tableTagIndex {
			outputElement := b.outputElements.get(i)
			return b.sentToUnderlying.get(i) &&
				outputElement != noOutputElement &&
				outputElement != tableTagIndex &&
				outputElement != templateTag &&
				!b.outputElementsInForeignContent.get(i) &&
				!(b.outputElementsStartForeignContent.get(i) &&
					b.isOutputInForeignContent())
		}
		if b.sentToUnderlying.get(i) &&
			!b.pushedOut.get(i) &&
			b.outputElements.get(i) == tableTagIndex &&
			!b.outputElementsInForeignContent.get(i) {
			return false
		}
	}
	return false
}

// hasUnavailableOutputlessTable reports whether an unavailable logical table also
// emitted no element.
func (b *TagBalancer) hasUnavailableOutputlessTable() bool {
	for i := b.outputTableUnavailable.nextSetBit(0); i >= 0; i = b.outputTableUnavailable.nextSetBit(i + 1) {
		if b.outputElements.get(i) == noOutputElement {
			return true
		}
	}
	return false
}

// hasOutputlessTemplateAbove reports whether a dropped or renamed template
// separates an output table.
func (b *TagBalancer) hasOutputlessTemplateAbove(tableContext int) bool {
	for i := b.openElements.length() - 1; i > tableContext; i-- {
		if b.openElements.get(i) == templateTag &&
			b.outputElements.get(i) != templateTag {
			return true
		}
	}
	return false
}

// hasDroppedTemplateAbove reports whether policy suppressed a template that
// still affects input parsing.
func (b *TagBalancer) hasDroppedTemplateAbove(stackIndex int) bool {
	for i := b.openElements.length() - 1; i > stackIndex; i-- {
		if b.openElements.get(i) == templateTag &&
			b.outputElements.get(i) == noOutputElement {
			return true
		}
	}
	return false
}

// maxInt returns the greater of two ints.
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
