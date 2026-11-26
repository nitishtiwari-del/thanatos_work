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

import "fmt"

// Wraps an HTML stream event receiver to fill in missing close tags.  If the
// balancer is given the HTML {@code <p>1<p>2}, the wrapped receiver will see
// events equivalent to {@code <p>1</p><p>2</p>}.

// nestingLimitListener receives notice of start tags the balancer drops: those
// that would nest the output deeper than the nesting limit, and a form start a
// browser ignores while its form element pointer is set.
type nestingLimitListener interface {
	// nestingLimitReached is called with the canonical name of the tag that
	// was not emitted, which is the name it would have been forwarded under.
	nestingLimitReached(canonElementName string)
}

// textSuppressionPolicy is implemented by a policy that suppresses the text
// inside dropped elements beyond the fixed skippableElementContent list, such
// as one built with disallowTextIn.
type textSuppressionPolicy interface {
	// suppressesTextWhenDropped reports whether text directly inside a dropped
	// canonElementName is suppressed rather than emitted where the element was.
	suppressesTextWhenDropped(canonElementName string) bool
}

// openTagOutputPolicy is implemented by a policy that can identify the
// element, if any, emitted by its most recent openTag call.
type openTagOutputPolicy interface {
	// outputElementNameForLastOpenTag returns the canonical emitted name, or
	// "" if no element was emitted.
	outputElementNameForLastOpenTag() string

	// outputElementForLastOpenTagUsedForeignContentRules reports whether that
	// output element was inserted using SVG or MathML rules.
	outputElementForLastOpenTagUsedForeignContentRules() bool

	// outputSelectRetiredForLastOpenTag reports whether that call closed an
	// HTML select still open on this stack.
	outputSelectRetiredForLastOpenTag() bool

	// inputSelectRetiredForLastOpenTag reports whether the retired output
	// select was the matching input select.
	inputSelectRetiredForLastOpenTag() bool

	// hasOpenHtmlOutputSelect reports whether the current serialized-output
	// scope has an HTML select open.
	hasOpenHtmlOutputSelect() bool

	// hasOpenHtmlOutputListItem reports whether an HTML list item is still
	// open in the emitted stream.
	hasOpenHtmlOutputListItem() bool

	// hasOpenHtmlOutputList reports whether an HTML ordered or unordered list
	// is open in the output.
	hasOpenHtmlOutputList() bool

	// outputNestingDepth returns the number of non-void elements currently
	// open in the emitted stream.
	outputNestingDepth() int

	// outputContainerElementName returns the innermost non-void element
	// currently open in the emitted stream, or "" for none.
	outputContainerElementName() string
}

// pushedOutTablePolicy holds the optional policy operations used to keep
// output around a pushed-out table in a browser context that matches the
// logical input context.
type pushedOutTablePolicy interface {
	// supportsPushedOutTableOperations reports whether the operations below
	// are available for the current policy.
	supportsPushedOutTableOperations() bool

	// openTagWithoutOutput applies element and text policy while deliberately
	// emitting no tag.
	openTagWithoutOutput(elementName string, attrs []string)

	// openTagWithoutOutputWithInheritedTextGate stacks no output element and
	// keeps the current output text gate.
	openTagWithoutOutputWithInheritedTextGate(elementName string, attrs []string)

	// openTagWithoutOutputOrContent applies policy while deliberately emitting
	// neither tag nor contents.
	openTagWithoutOutputOrContent(elementName string, attrs []string)

	// openTagWithSuppressedContent emits a kept start while suppressing
	// everything through its end.
	openTagWithSuppressedContent(elementName string, attrs []string)

	// openTablePartWithInheritedTextGate emits a table part while retaining the
	// enclosing output text gate.
	openTablePartWithInheritedTextGate(elementName string, attrs []string)

	// isSuppressingOutputAndContent reports whether a prior suppressed start
	// still suppresses its input subtree.
	isSuppressingOutputAndContent() bool

	// isSuppressingText reports whether the current policy text gate suppresses
	// text.
	isSuppressingText() bool

	// openReopenedTable emits a synthetic table only if policy keeps it as a
	// table.
	openReopenedTable(attrs []string)

	// reopenedTableWasRenamed reports whether the last synthetic table was
	// suppressed after being renamed.
	reopenedTableWasRenamed() bool

	// isOutputInForeignContent reports the browser context of the elements
	// actually emitted.
	isOutputInForeignContent() bool

	outputForeignContentRootName() string

	outputStartTagUsesForeignContentRules(elementName string, attrs []string) bool

	// outputTemplateStartTagUsesForeignContentRules reports whether this start
	// is foreign inside retained HTML template contents.
	outputTemplateStartTagUsesForeignContentRules(elementName string, attrs []string) bool

	// outputStartTagUsesHtmlIntegrationPointRules reports whether an HTML
	// start is handled at a foreign integration point.
	outputStartTagUsesHtmlIntegrationPointRules(elementName string, attrs []string) bool
}

// formPointerPolicy holds the optional normalization for the HTML form-element
// pointer.
type formPointerPolicy interface {
	// formStartTagUsesTableRules reports whether the policy output is in a
	// table mode that pops a form at once.
	formStartTagUsesTableRules() bool

	// outputFormElementPointerIsSet reports whether the policy output already
	// has a non-null form pointer.
	outputFormElementPointerIsSet() bool

	// prepareForFormStart prepares the next form open and reports whether it
	// will emit an HTML form.  It also returns the attribute list with the
	// form's policies applied, which the caller passes on in place of the one
	// it gave: the original mutates its list, so every later use of it sees
	// that result.
	prepareForFormStart(attrs []string) (bool, []string)

	// prepareForStartTag prepares any start tag and returns the output name,
	// if emitted, or "", and the attribute list with the tag's policies
	// applied, which the caller passes on in place of the one it gave.  The
	// following open call consumes the prepared policy result.
	prepareForStartTag(elementName string, attrs []string) (string, []string)

	// preparedFormStartWillEmitAsHtml reports whether the prepared form would
	// be an HTML form outside a template.
	preparedFormStartWillEmitAsHtml() bool

	// discardPreparedFormStart discards a prepared form result when the output
	// ignores its start.
	discardPreparedFormStart()

	// openRetiredFormTextContext keeps a logical policy entry for an HTML form
	// that the in-table rule popped from an implied table.
	openRetiredFormTextContext()

	// pushOutTableAroundRetiredForm moves that logical form outside an output
	// table as the table is pushed out for foster-parented content.  It
	// returns true when this method emitted the table suffix's close events
	// itself.
	pushOutTableAroundRetiredForm() bool

	// closeRetiredFormTextContext removes that logical form for an effective
	// HTML form end tag without closing the output elements that remain above
	// it.
	closeRetiredFormTextContext() bool

	// hasRetiredFormTextContext reports whether that logical form entry is
	// still open in the policy.
	hasRetiredFormTextContext() bool

	// retiredFormTextContextAllowsEndTag reports whether the current output
	// scope lets an HTML form end reach it.
	retiredFormTextContextAllowsEndTag() bool

	// isInKeptLiteralElement reports whether an emitted literal-output element
	// suppresses nested starts.
	isInKeptLiteralElement() bool

	// prepareOutputForHtmlStart closes an incompatible output suffix before an
	// HTML start is emitted.
	prepareOutputForHtmlStart(adjustedElementName string, attrs []string)

	// clearFormPointerWithBalancedPair clears an output form pointer while
	// table scope keeps its form element on the browser stack, using a balanced
	// pair whose start is ignored.
	clearFormPointerWithBalancedPair() bool

	// retireOutputTableForForm closes an output table while preserving its
	// logical descendants.
	retireOutputTableForForm(allowInputTable bool) bool

	// retireOutputSelectForHtmlStart closes an output select before an HTML
	// start changes insertion mode.
	retireOutputSelectForHtmlStart() bool
}

const (
	noOutputElement        = -1
	policyOnlyTableContext = -2
	inputOnlyTableContext  = -3
)

var balancerMetadata = metadata()

var (
	unrecognizedTag = balancerMetadata.index(CustomElementName)
	aTag            = balancerMetadata.index("a")
	bodyTag         = balancerMetadata.index("body")
	colTag          = balancerMetadata.index("col")
	colgroupTag     = balancerMetadata.index("colgroup")
	formTag         = balancerMetadata.index("form")
	liTag           = balancerMetadata.index("li")
	olTag           = balancerMetadata.index("ol")
	optionTag       = balancerMetadata.index("option")
	optgroupTag     = balancerMetadata.index("optgroup")
	ulTag           = balancerMetadata.index("ul")
	selectTag       = balancerMetadata.index("select")
	tableTag        = balancerMetadata.index("table")
	captionTag      = balancerMetadata.index("caption")
	tdTag           = balancerMetadata.index("td")
	thTag           = balancerMetadata.index("th")
	templateTag     = balancerMetadata.index("template")
	tbodyTag        = balancerMetadata.index("tbody")
	trTag           = balancerMetadata.index("tr")
)

// listItemStartBarriers holds the elements that stop the walk down the stack
// that a list item start tag makes for an open item to close: the
// specification's special category, less the address, div and p that the rule
// steps over.  A formatting element is not one of them, which is the point: a
// browser closes the item through it (#492).
var listItemStartBarriers = func() *bitSet {
	b := newBitSet(balancerMetadata.nElementTypes())
	for name := range specialHtmlElementNames {
		index := balancerMetadata.index(name)
		if index != unrecognizedTag {
			b.set(index)
		}
	}
	for _, name := range []string{"address", "div", "p"} {
		b.clear(balancerMetadata.index(name))
	}
	// Names the specification calls special but current Chrome does not: this
	// receiver follows Chrome, as the input tracker does, so a list item start
	// walks past them.
	for name := range ambiguouslySpecialHtmlElementNames {
		b.clear(balancerMetadata.index(name))
	}
	// An option is not special for a browser, but a list this receiver opens
	// inside one holds the item it writes for the list's content, and closing
	// that item for the next start tag would unwrite on the next pass what this
	// pass wrote.  The item stays where the output puts it.
	b.set(balancerMetadata.index("option"))
	b.set(balancerMetadata.index("optgroup"))
	return b
}()

// tableContextSet holds the elements a browser keeps open, and later clears its
// stack back to, when it foster-parents content that arrives inside them: a
// table and its row groups and rows.  Not the cell, caption or template, inside
// which content nests normally.
var tableContextSet = func() *bitSet {
	b := newBitSet(balancerMetadata.nElementTypes())
	for _, name := range []string{"table", "tbody", "tfoot", "thead", "tr"} {
		b.set(balancerMetadata.index(name))
	}
	return b
}()

// tablePartsSet holds the elements whose arrival, in a browser, ends
// foster-parented content and returns to the table: its parts, which clear the
// stack back to the table, and a table itself, which pops the open table and
// takes its place.
var tablePartsSet = func() *bitSet {
	b := newBitSet(balancerMetadata.nElementTypes())
	for _, name := range []string{
		"caption", "col", "colgroup", "table", "tbody", "td", "tfoot",
		"th", "thead", "tr",
	} {
		b.set(balancerMetadata.index(name))
	}
	return b
}()

// tableFormScopeBoundaries holds the elements that bound the table context used
// for the special form rule.
var tableFormScopeBoundaries = func() *bitSet {
	b := newBitSet(balancerMetadata.nElementTypes())
	for _, name := range []string{"caption", "select", "td", "template", "th"} {
		b.set(balancerMetadata.index(name))
	}
	return b
}()

// formattingMarkers holds the elements on entering which a browser puts a marker
// on its list of active formatting elements, so that an a opened inside one of
// them does not end an a open outside it: the cell, caption and template
// elements, and the legacy applet, marquee and object.
var formattingMarkers = func() *bitSet {
	b := newBitSet(balancerMetadata.nElementTypes())
	for _, name := range []string{
		"applet", "caption", "marquee", "object", "td", "template", "th",
	} {
		b.set(balancerMetadata.index(name))
	}
	return b
}()

// transparentElements holds the elements that the containment rules treat as
// transparent when figuring out what can be contained.
var transparentElements = func() *bitSet {
	b := newBitSet(balancerMetadata.nElementTypes())
	for _, name := range []string{
		"a", "audio", "canvas", "del", "ins", "map", "object", "video",
	} {
		b.set(balancerMetadata.index(name))
	}
	return b
}()

// Scope bits, from
// w3c.github.io/html/single-page.html#as-that-element-in-the-specific-scope.
const (
	scopeIn        = 1
	scopeButton    = 2
	scopeListItem  = 4
	scopeTable     = 8
	scopeSelect    = 16
	scopeNoFeature = 32
)

// allScopes is the union of every scope bit.
const allScopes = scopeIn | scopeButton | scopeListItem | scopeTable | scopeSelect | scopeNoFeature

// scopesByElement maps an element index to the scopes it bounds.
var scopesByElement = func() []byte {
	m := balancerMetadata
	scopes := make([]byte, m.nElementTypes())
	inScopeElements := []string{
		"applet", "caption", "html", "table", "td", "th", "marquee",
		"object", "template",
	}
	for _, tn := range inScopeElements {
		scopes[m.index(tn)] |= scopeIn
	}
	listItemScopeExtras := []string{"dir", "ol", "ul"}
	for _, tns := range [][]string{listItemScopeExtras, inScopeElements} {
		for _, tn := range tns {
			scopes[m.index(tn)] |= scopeListItem
		}
	}
	buttonScopeExtras := []string{"button"}
	for _, tns := range [][]string{buttonScopeExtras, inScopeElements} {
		for _, tn := range tns {
			scopes[m.index(tn)] |= scopeButton
		}
	}
	tableScopeElements := []string{"html", "table", "template"}
	for _, tn := range tableScopeElements {
		scopes[m.index(tn)] |= scopeTable
	}
	selectScopeExceptions := []string{"optgroup", "option"}
	for i := range scopes {
		scopes[i] |= scopeSelect
	}
	for _, tn := range selectScopeExceptions {
		scopes[m.index(tn)] &^= scopeSelect
	}
	// The <nofeature> elements are weird.
	//     <table><noscript></table></noscript>...
	// is equivalent to
	//     <table>...
	// when scripts are enabled and is equivalent to
	//     <table></table>...
	// when not.
	scopes[m.index("noembed")] = allScopes
	scopes[m.index("noframes")] = allScopes
	scopes[m.index("noscript")] = allScopes
	return scopes
}()

// scopeForEndTag maps an element index to the scopes that bound the search for
// its open element.
var scopeForEndTag = func() []byte {
	m := balancerMetadata
	scopes := make([]byte, m.nElementTypes())
	for i := range scopes {
		scopes[i] = scopeIn
	}
	for _, name := range []string{
		"caption", "col", "colgroup", "table", "tbody", "tfoot", "thead",
		"tr", "td", "th",
	} {
		scopes[m.index(name)] = scopeTable
	}
	scopes[m.index("select")] = scopeSelect
	scopes[m.index("p")] = scopeButton // really.
	scopes[m.index("li")] = scopeListItem
	// The in-head rule for </template> searches through table structure, but a
	// nofeature element remains a deliberate barrier so text its policy
	// suppresses cannot escape when a template end tag appears inside it.
	scopes[templateTag] = scopeNoFeature
	return scopes
}()

// tagBalancingHtmlStreamEventReceiver wraps an HTML stream event receiver to
// fill in missing close tags.
type tagBalancingHtmlStreamEventReceiver struct {
	underlying     htmlStreamEventReceiver
	nestingLimit   int
	foreignContent foreignContentContext
	// foreignRootPendingTableReturn is the input name whose rendered foreign
	// root closes before the table reopens.
	foreignRootPendingTableReturn string
	// pendingUnrecognizedHtmlTextElement is an unrecognized input name emitted
	// as HTML textarea.
	pendingUnrecognizedHtmlTextElement string
	// policyOnlyTableMayBeOpen is set when an unrecognized input may have
	// produced a table known only downstream.
	policyOnlyTableMayBeOpen bool
	// preparingPreparedPolicyStart prevents nested balancing from replacing a
	// prepared policy result.
	preparingPreparedPolicyStart bool
	// insertionPointIsInForeignContent is set when the tag or text being
	// balanced is inserted under SVG or MathML rules below.
	insertionPointIsInForeignContent bool
	// outputlessTablePartsMayBeOpen is set when emitted bare parts may keep a
	// browser-implied table open.
	outputlessTablePartsMayBeOpen bool
	// outputlessTablePartsOpenedAtEvent is the public open-tag event in which
	// detached state first became true.
	outputlessTablePartsOpenedAtEvent int
	openTagEvent                      int
	// outputlessTablesWithEmittedParts holds the outputless logical tables into
	// whose browser-implied table parts were emitted.
	outputlessTablesWithEmittedParts *bitSet
	// outputlessImpliedListAfterEmittedItem is the outputless inferred list
	// left directly above its last emitted item.
	outputlessImpliedListAfterEmittedItem int
	// outputSelectHasText is set when non-whitespace text was seen in the open
	// HTML output select.
	outputSelectHasText bool
	// outputSelectWasOpen is the output-select state observed before the
	// preceding public event.
	outputSelectWasOpen bool
	// outputListItemAfterClosedSelect is the free output item that remains open
	// after an output select closes.
	outputListItemAfterClosedSelect int
	// htmlInputSelectIsOpen is set when the input parser is in an HTML select
	// outside template contents.
	htmlInputSelectIsOpen bool
	// pushedMappedTemplateOutputOpen holds pushed logical tables whose mapped
	// template remains physically open.
	pushedMappedTemplateOutputOpen *bitSet
	// suppressedMappedForeignSubtrees holds logical roots whose mapped foreign
	// output has suppressed contents.
	suppressedMappedForeignSubtrees *bitSet
	// suppressedMappedForeignTableResumeDepth is the formatting-queue depth
	// before the active suppressed table started.
	suppressedMappedForeignTableResumeDepth int
	// openElements is the logical stack of element indices.
	openElements intVector
	// inputElementSerials holds, for each entry in openElements, the opaque
	// identity that foreignContent gave the browser tree-construction node
	// pushed by the same start tag, or zero for an entry that was implied,
	// resumed, or not tracked there.
	inputElementSerials intVector
	// passthroughNames holds the elements forwarded to the receiver below with
	// no entry in openElements.
	passthroughNames                []string
	passthroughSpecialTextModeDepth int
	// passthroughIndicesByName indexes passthroughNames, innermost last.
	passthroughIndicesByName map[string]*intVector
	passthroughDepths        intVector
	passthroughSerials       intVector
	// passthroughOutputForeign holds whether the policy emitted each forwarded
	// element as an SVG or MathML element, and passthroughForeignRoots the
	// indices of the forwarded SVG and MathML roots, innermost last.
	passthroughOutputForeign *bitSet
	passthroughForeignRoots  intVector
	// outputElements holds the element each entry in openElements became after
	// policy application, or noOutputElement when the policy dropped it.
	outputElements intVector
	// sentToUnderlying is set when the open event for an entry was sent to the
	// receiver below.
	sentToUnderlying *bitSet
	// inputElementsInForeignContent is set when the input element at an index
	// was inserted using SVG or MathML rules.
	inputElementsInForeignContent *bitSet
	// outputElementsInForeignContent holds the corresponding namespace
	// information for the element the policy emitted.
	outputElementsInForeignContent *bitSet
	// outputElementsStartForeignContent is set when the policy output at a
	// logical index starts SVG or MathML.
	outputElementsStartForeignContent *bitSet
	// formPointerTargets marks the stacked HTML form, if any, that the input
	// form pointer names.
	formPointerTargets *bitSet
	// clearedFormPointerTargets holds stacked output forms whose form pointer
	// was cleared without popping.
	clearedFormPointerTargets *bitSet
	// staleOutputFormPointerTargets is a subset of
	// clearedFormPointerTargets whose corresponding output pointer could not
	// yet be cleared without changing the output tree.
	staleOutputFormPointerTargets *bitSet
	// toResumeInReverse queues formatting elements to reconstruct later, with
	// resumeOnlyOutsideRawText as parallel flags.
	toResumeInReverse        intVector
	resumeOnlyOutsideRawText intVector
	// resumedFormattingFromListItemStart holds formatting, or the item, opened
	// after a list-item-start closure.
	resumedFormattingFromListItemStart *bitSet
	// closingListItemForStart is true while that walk is closing the preceding
	// item.
	closingListItemForStart bool
	// currentStartClosedListItem is true when the current start closed the
	// preceding list item.
	currentStartClosedListItem bool
	// pushedOut is set while the element at an index is closed in the output
	// but still open here.
	pushedOut *bitSet
	// impliedInputTables holds logical tables inserted only to wrap orphan
	// input table parts.
	impliedInputTables *bitSet
	// outputlessImpliedSelects holds implied selects kept logical because a
	// real output select was open.
	outputlessImpliedSelects *bitSet
	// outputTableUnavailable is set when no output table remains for a logical
	// entry whose descendants still use table rules.
	outputTableUnavailable *bitSet
	// droppedSkippableDepth counts how many elements whose content the policy
	// would suppress have been dropped for exceeding the nesting limit and not
	// yet closed.
	droppedSkippableDepth int
	// droppedSuppressedOptionDepth counts untracked option starts inside a
	// suppressed mapped select.
	droppedSuppressedOptionDepth int
	// droppedSuppressedOptionOwnsPolicyEntry is set when the untracked option
	// run owns one policy-stack entry.
	droppedSuppressedOptionOwnsPolicyEntry bool
	// droppedSuppressedOptionStackDepth is the logical depth below descendants
	// of a policy-only suppressed option.
	droppedSuppressedOptionStackDepth int
	// droppedSuppressedOptionPassthroughDepth holds forwarded elements open
	// before a policy-only suppressed option.
	droppedSuppressedOptionPassthroughDepth int
	// droppedSuppressedOptionResumeDepth holds formatting entries queued before
	// a policy-only suppressed option.
	droppedSuppressedOptionResumeDepth int
	// droppedSuppressedTableDepth counts cap-dropped tables inside the active
	// suppressed table.
	droppedSuppressedTableDepth int
}

// newTagBalancingHtmlStreamEventReceiver returns a balancer that forwards
// balanced events to underlying.
func newTagBalancingHtmlStreamEventReceiver(underlying htmlStreamEventReceiver) *tagBalancingHtmlStreamEventReceiver {
	b := &tagBalancingHtmlStreamEventReceiver{
		underlying:                              underlying,
		nestingLimit:                            maxInt,
		foreignContent:                          newForeignContentContext(),
		outputlessTablesWithEmittedParts:        newBitSet(64),
		pushedMappedTemplateOutputOpen:          newBitSet(64),
		suppressedMappedForeignSubtrees:         newBitSet(64),
		passthroughIndicesByName:                map[string]*intVector{},
		passthroughOutputForeign:                newBitSet(64),
		sentToUnderlying:                        newBitSet(64),
		inputElementsInForeignContent:           newBitSet(64),
		outputElementsInForeignContent:          newBitSet(64),
		outputElementsStartForeignContent:       newBitSet(64),
		formPointerTargets:                      newBitSet(64),
		clearedFormPointerTargets:               newBitSet(64),
		staleOutputFormPointerTargets:           newBitSet(64),
		resumedFormattingFromListItemStart:      newBitSet(64),
		pushedOut:                               newBitSet(64),
		impliedInputTables:                      newBitSet(64),
		outputlessImpliedSelects:                newBitSet(64),
		outputTableUnavailable:                  newBitSet(64),
		outputlessTablePartsOpenedAtEvent:       -1,
		outputlessImpliedListAfterEmittedItem:   -1,
		outputListItemAfterClosedSelect:         -1,
		droppedSuppressedOptionStackDepth:       -1,
		droppedSuppressedOptionPassthroughDepth: -1,
		droppedSuppressedOptionResumeDepth:      -1,
		suppressedMappedForeignTableResumeDepth: -1,
	}
	return b
}

const maxInt = int(^uint(0) >> 1)

// contentIsSkippable reports whether a dropped element with this name has its
// content suppressed.
func (t *tagBalancingHtmlStreamEventReceiver) contentIsSkippable(canonElementName string) bool {
	if skippableElementContent[canonElementName] {
		return true
	}
	if p, ok := t.underlying.(textSuppressionPolicy); ok {
		return p.suppressesTextWhenDropped(canonElementName)
	}
	return false
}

// reportDroppedStartTag tells the listener, if any, of a start tag dropped here,
// which the policy therefore never sees.
func (t *tagBalancingHtmlStreamEventReceiver) reportDroppedStartTag(canonElementName string) {
	if p, ok := t.underlying.(nestingLimitListener); ok {
		p.nestingLimitReached(canonElementName)
	}
}

// setNestingLimit sets the maximum element nesting depth.  A start tag that
// would nest the output deeper is dropped.
func (t *tagBalancingHtmlStreamEventReceiver) setNestingLimit(limit int) {
	t.resetMappedForeignTableSuppressionIfPolicyEnded()
	t.resetDroppedSuppressedTableIfPolicyEnded()
	t.resetDroppedSuppressedOptionIfPolicyEnded()
	depth := t.effectiveNestingDepth()
	if depth > limit {
		panic(fmt.Sprintf("Cannot set the nesting limit to %d: elements are already open %d deep", limit, depth))
	}
	t.nestingLimit = limit
}

// effectiveNestingDepth reports how deep the output nests, which is what the
// limit bounds.
func (t *tagBalancingHtmlStreamEventReceiver) effectiveNestingDepth() int {
	depth := t.openElements.size() - t.neverSentImpliedListItemCount()
	if p, ok := t.underlying.(openTagOutputPolicy); ok {
		depth = max(depth, p.outputNestingDepth())
	} else {
		depth += len(t.passthroughNames)
	}
	return depth
}

// outputNestingDepth reports the number of elements that are physically open in
// the emitted stream.
func (t *tagBalancingHtmlStreamEventReceiver) outputNestingDepth() int {
	if p, ok := t.underlying.(openTagOutputPolicy); ok {
		return p.outputNestingDepth()
	}
	depth := len(t.passthroughNames)
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
			t.outputElements.get(i) != noOutputElement {
			depth++
		}
	}
	return depth
}

// neverSentImpliedListItemCount reports how many browser-ignored implied list
// items are on the stack.
func (t *tagBalancingHtmlStreamEventReceiver) neverSentImpliedListItemCount() int {
	n := 0
	for i := t.openElements.size() - 1; i > 0; i-- {
		if t.isNeverSentImpliedListItem(i) {
			n++
		}
	}
	return n
}

// isNeverSentImpliedListItem reports whether the entry is an implied item that
// nests no output.
func (t *tagBalancingHtmlStreamEventReceiver) isNeverSentImpliedListItem(stackIndex int) bool {
	return stackIndex >= 0 &&
		t.openElements.get(stackIndex) == liTag &&
		t.inputElementSerials.get(stackIndex) == 0 &&
		t.outputElements.get(stackIndex) == noOutputElement &&
		!t.sentToUnderlying.get(stackIndex)
}

func (t *tagBalancingHtmlStreamEventReceiver) openDocument() {
	t.resetDocumentState()
	t.underlying.openDocument()
}

func (t *tagBalancingHtmlStreamEventReceiver) closeDocument() {
	t.retirePendingUnrecognizedHtmlTextElement()
	t.resetMappedForeignTableSuppressionIfPolicyEnded()
	t.resetDroppedSuppressedTableIfPolicyEnded()
	t.syncOutputSelectState()
	t.resetDroppedSuppressedOptionIfPolicyEnded()
	for i := t.openElements.size() - 1; i >= 0; i-- {
		t.closePassthroughsInside(i, true)
		if !t.shouldSendClose(i) {
			continue
		}
		elIndex := t.openElements.get(i)
		t.underlying.closeTag(balancerMetadata.canonNameForIndex(elIndex))
	}
	for len(t.passthroughNames) != 0 {
		t.popPassthrough(true)
	}
	t.resetDocumentState()
	t.underlying.closeDocument()
}

// resetDocumentState returns every field that describes the document being
// balanced to its value in a new instance.
func (t *tagBalancingHtmlStreamEventReceiver) resetDocumentState() {
	t.openElements.clear()
	t.inputElementSerials.clear()
	t.outputElements.clear()
	t.sentToUnderlying.clearAll()
	t.inputElementsInForeignContent.clearAll()
	t.outputElementsInForeignContent.clearAll()
	t.outputElementsStartForeignContent.clearAll()
	t.formPointerTargets.clearAll()
	t.clearedFormPointerTargets.clearAll()
	t.staleOutputFormPointerTargets.clearAll()
	t.pushedOut.clearAll()
	t.impliedInputTables.clearAll()
	t.outputlessImpliedSelects.clearAll()
	t.outputTableUnavailable.clearAll()
	t.toResumeInReverse.clear()
	t.resumeOnlyOutsideRawText.clear()
	t.resumedFormattingFromListItemStart.clearAll()
	t.closingListItemForStart = false
	t.currentStartClosedListItem = false
	t.passthroughNames = t.passthroughNames[:0]
	t.passthroughSpecialTextModeDepth = 0
	t.passthroughIndicesByName = map[string]*intVector{}
	t.passthroughDepths.clear()
	t.passthroughSerials.clear()
	t.passthroughOutputForeign.clearAll()
	t.passthroughForeignRoots.clear()
	t.outputlessTablesWithEmittedParts.clearAll()
	t.outputlessImpliedListAfterEmittedItem = -1
	t.outputSelectHasText = false
	t.outputSelectWasOpen = false
	t.outputListItemAfterClosedSelect = -1
	t.htmlInputSelectIsOpen = false
	t.pushedMappedTemplateOutputOpen.clearAll()
	t.suppressedMappedForeignSubtrees.clearAll()
	t.foreignContent = newForeignContentContext()
	t.foreignRootPendingTableReturn = ""
	t.pendingUnrecognizedHtmlTextElement = ""
	t.policyOnlyTableMayBeOpen = false
	t.preparingPreparedPolicyStart = false
	t.insertionPointIsInForeignContent = false
	t.outputlessTablePartsMayBeOpen = false
	t.outputlessTablePartsOpenedAtEvent = -1
	t.openTagEvent = 0
	t.droppedSkippableDepth = 0
	t.droppedSuppressedOptionDepth = 0
	t.droppedSuppressedOptionOwnsPolicyEntry = false
	t.droppedSuppressedOptionStackDepth = -1
	t.droppedSuppressedOptionPassthroughDepth = -1
	t.droppedSuppressedOptionResumeDepth = -1
	t.droppedSuppressedTableDepth = 0
	t.suppressedMappedForeignTableResumeDepth = -1
}
