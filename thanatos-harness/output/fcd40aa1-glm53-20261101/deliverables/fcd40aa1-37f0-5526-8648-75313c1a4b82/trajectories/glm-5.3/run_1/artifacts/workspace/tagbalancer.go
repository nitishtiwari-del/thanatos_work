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

import (
	"math"
	"strconv"
)

// bitSet is a growable set of small non-negative integers, as the original's
// java.util.BitSet.
type bitSet struct {
	words []uint64
}

// set adds i to the set.
func (b *bitSet) set(i int) {
	b.setAt(i, true)
}

// setAt adds i to the set when value, and removes it otherwise.
func (b *bitSet) setAt(i int, value bool) {
	word := i >> 6
	if value {
		for len(b.words) <= word {
			b.words = append(b.words, 0)
		}
		b.words[word] |= 1 << uint(i&63)
	} else if word < len(b.words) {
		b.words[word] &^= 1 << uint(i&63)
	}
}

// clear removes i from the set.
func (b *bitSet) clear(i int) { b.setAt(i, false) }

// get reports whether i is in the set.
func (b *bitSet) get(i int) bool {
	word := i >> 6
	return word < len(b.words) && b.words[word]&(1<<uint(i&63)) != 0
}

// clearAll removes every element from the set.
func (b *bitSet) clearAll() {
	for i := range b.words {
		b.words[i] = 0
	}
}

// isEmpty reports whether the set holds no element.
func (b *bitSet) isEmpty() bool {
	for _, w := range b.words {
		if w != 0 {
			return false
		}
	}
	return true
}

// cardinality returns the number of elements in the set.
func (b *bitSet) cardinality() int {
	n := 0
	for _, w := range b.words {
		for ; w != 0; w &= w - 1 {
			n++
		}
	}
	return n
}

// and sets this set to the intersection of it and other.
func (b *bitSet) and(other *bitSet) {
	for i := range b.words {
		if i < len(other.words) {
			b.words[i] &= other.words[i]
		} else {
			b.words[i] = 0
		}
	}
}

// or adds every element of other to this set.
func (b *bitSet) or(other *bitSet) {
	for i, w := range other.words {
		for len(b.words) <= i {
			b.words = append(b.words, 0)
		}
		b.words[i] |= w
	}
}

// nextSetBit returns the smallest element of the set at least from, or -1.
func (b *bitSet) nextSetBit(from int) int {
	word := from >> 6
	if word >= len(b.words) {
		return -1
	}
	for w := word; w < len(b.words); w++ {
		bits := b.words[w]
		if w == word {
			bits &^= (1 << uint(from&63)) - 1
		}
		if bits != 0 {
			return w<<6 + trailingZeros(bits)
		}
	}
	return -1
}

// previousSetBit returns the largest element of the set at most from, or -1.
func (b *bitSet) previousSetBit(from int) int {
	if from < 0 {
		return -1
	}
	word := from >> 6
	start := word
	if start >= len(b.words) {
		start = len(b.words) - 1
	}
	for w := start; w >= 0; w-- {
		bits := b.words[w]
		if w == word {
			// Only the bits at or before from are in scope.
			bits &= (uint64(1) << uint(from&63) << 1) - 1
		}
		if bits != 0 {
			return w<<6 + bitLength(bits) - 1
		}
	}
	return -1
}

// length returns the index of the highest set bit plus one.
func (b *bitSet) length() int {
	for w := len(b.words) - 1; w >= 0; w-- {
		if b.words[w] != 0 {
			return w<<6 + bitLength(b.words[w])
		}
	}
	return 0
}

// clearRange removes every element of the set in [from, to).
func (b *bitSet) clearRange(from, to int) {
	if to <= from || len(b.words) == 0 {
		return
	}
	fromWord := from >> 6
	toWord := (to - 1) >> 6
	if fromWord >= len(b.words) {
		return
	}
	if toWord >= len(b.words) {
		to = len(b.words) << 6
		toWord = len(b.words) - 1
	}
	for w := fromWord; w <= toWord; w++ {
		// keep holds the bits outside [from, to) in this word.
		var keep uint64 = ^uint64(0)
		if w == fromWord {
			keep &= (1 << uint(from&63)) - 1
		}
		if w == toWord {
			keep &^= (1 << uint(to&63)) - 1
		}
		b.words[w] &= keep
	}
}

func trailingZeros(bits uint64) int {
	n := 0
	for bits&1 == 0 {
		bits >>= 1
		n++
	}
	return n
}

func bitLength(bits uint64) int {
	n := 0
	for bits != 0 {
		bits >>= 1
		n++
	}
	return n
}

// TagBalancer wraps an EventReceiver to fill in missing close tags.
//
// If the balancer is given the HTML <p>1<p>2, the wrapped receiver will see
// events equivalent to <p>1</p><p>2</p>.
//
// A TagBalancer is in the trusted computing base, and is not safe for
// concurrent use.
type TagBalancer struct {
	underlying                    EventReceiver
	nestingLimit                  int
	foreignContent                *foreignContentContext
	foreignRootPendingTableReturn string
	// pendingUnrecognizedHtmlTextElement is an unrecognized input name emitted
	// as HTML textarea.  The input lexer does not enter RCDATA for that
	// case-sensitive foreign name, but a browser reparsing the output does.
	// Keep text in it, and close it before forwarding the next tag event so
	// markup cannot turn into RCDATA.
	pendingUnrecognizedHtmlTextElement string
	// policyOnlyTableMayBeOpen reports whether an unrecognized input may have
	// produced a table known only downstream.
	policyOnlyTableMayBeOpen bool
	// preparingPreparedPolicyStart prevents nested balancing from replacing a
	// prepared policy result.
	preparingPreparedPolicyStart bool
	// insertionPointIsInForeignContent reports whether the tag or text being
	// balanced is inserted under SVG or MathML rules below.  A browser
	// reconstructs its active formatting elements only where it inserts HTML
	// content, and an HTML formatting start tag in foreign content would
	// instead pop the foreign root, so no queued formatting is resumed there.
	insertionPointIsInForeignContent bool
	// outputlessTablePartsMayBeOpen reports whether emitted bare parts may keep
	// a browser-implied table open.
	outputlessTablePartsMayBeOpen bool
	// outputlessTablePartsOpenedAtEvent is the public open-tag event in which
	// detached state first became true, or -1.
	outputlessTablePartsOpenedAtEvent int
	openTagEvent                      int
	// outputlessTablesWithEmittedParts holds outputless logical tables into
	// whose browser-implied table parts emitted.
	outputlessTablesWithEmittedParts bitSet
	// outputlessImpliedListAfterEmittedItem is an outputless inferred list left
	// directly above its last emitted item, or -1.
	outputlessImpliedListAfterEmittedItem int
	// outputSelectHasText reports whether non-whitespace text was seen in the
	// open HTML output select.
	outputSelectHasText bool
	// outputSelectWasOpen holds output-select state observed before the
	// preceding public event.
	outputSelectWasOpen bool
	// outputListItemAfterClosedSelect is a free output item that remains open
	// after an output select closes, or -1.
	outputListItemAfterClosedSelect int
	// htmlInputSelectIsOpen reports whether the input parser is in an HTML
	// select outside template contents.  This is parser context, not an output
	// text gate: the containment stack may remove a dropped select while
	// browsers keep using its insertion mode.
	htmlInputSelectIsOpen bool
	// pushedMappedTemplateOutputOpen holds pushed logical tables whose mapped
	// template remains physically open.
	pushedMappedTemplateOutputOpen bitSet
	// suppressedMappedForeignSubtrees holds logical roots whose mapped foreign
	// output has suppressed contents.
	suppressedMappedForeignSubtrees bitSet
	// suppressedMappedForeignTableResumeDepth is the formatting-queue depth
	// before the active suppressed table started, or -1.
	suppressedMappedForeignTableResumeDepth int
	openElements                            intVector
	// inputElementSerials holds, for each entry in openElements, the opaque
	// identity that foreignContent gave the browser tree-construction node
	// pushed by the same start tag, or zero for an entry that was implied,
	// resumed, or not tracked there.  A foreign end tag pops nodes, and the
	// entries it closes are found by this identity rather than by local name,
	// which a dropped or already closed element with the same name could alias.
	inputElementSerials intVector
	// passthroughNames holds elements forwarded to the receiver below with no
	// entry in openElements: names outside the containment metadata, such as
	// svg or a custom element, and table parts forwarded directly into SVG or
	// MathML output.  The receiver keeps each open until its end tag.
	//
	// Every name here is canonical: each is forwarded under the name the policy
	// is asked about.  passthroughIndicesByName indexes them, so an end tag
	// finds its element without scanning the list, which a long run of
	// forwarded elements would otherwise make quadratic.
	//
	// A forwarded element counts toward the nesting limit only where it is
	// known to nest the output: see effectiveNestingDepth.
	passthroughNames                []string
	passthroughSpecialTextModeDepth int
	passthroughIndicesByName        map[string]*intVector
	passthroughDepths               intVector
	passthroughSerials              intVector
	passthroughOutputForeign        bitSet
	passthroughForeignRoots         intVector
	// outputElements holds the element each entry in openElements became after
	// policy application, or noOutputElement when the policy dropped it or the
	// entry is an implied list item a browser would ignore, which is never
	// sent.  When the receiver below cannot report that, the input name is
	// used.
	outputElements intVector
	// sentToUnderlying has bit i set when the open event for entry i of
	// openElements was sent to underlying.  Resumed formatting and returned
	// table entries can remain on the logical stack at or beyond the nesting
	// limit without an open event, and the limit may later change.
	// Browser-ignored implied list items are kept on the logical stack only.
	sentToUnderlying bitSet
	// inputElementsInForeignContent has bit i set when the input element at i
	// was inserted using SVG or MathML rules.  Local names such as form and
	// table do not have their HTML scope behavior there.
	inputElementsInForeignContent bitSet
	// outputElementsInForeignContent holds the corresponding namespace
	// information for the element policy emitted.
	outputElementsInForeignContent bitSet
	// outputElementsStartForeignContent reports whether the policy output at
	// this logical index starts SVG or MathML.
	outputElementsStartForeignContent bitSet
	// formPointerTargets marks the stacked HTML form, if any, that the input
	// form pointer names.  A form inserted directly in table structure is
	// popped at once and has no marked stack entry even though the pointer
	// remains set.
	formPointerTargets bitSet
	// clearedFormPointerTargets holds stacked output forms whose form pointer
	// was cleared without popping.
	clearedFormPointerTargets bitSet
	// staleOutputFormPointerTargets is a subset of clearedFormPointerTargets
	// whose corresponding output pointer could not yet be cleared without
	// changing the output tree.
	staleOutputFormPointerTargets bitSet
	toResumeInReverse             intVector
	// resumeOnlyOutsideRawText holds parallel flags: formatting queued by the
	// list-item-start walk.
	resumeOnlyOutsideRawText intVector
	// resumedFormattingFromListItemStart holds formatting, or the item, opened
	// after a list-item-start closure.
	resumedFormattingFromListItemStart bitSet
	// closingListItemForStart is true while that walk is closing the preceding
	// item.
	closingListItemForStart bool
	// currentStartClosedListItem is true when the current start closed the
	// preceding list item.
	currentStartClosedListItem bool
	// pushedOut has bit i set while the element at i of openElements is closed
	// in the output but still open here.
	//
	// A browser keeps a table, and any row group and row open in it, on its
	// stack when content arrives that cannot go inside a table: it puts the
	// content in front of the table instead, foster parenting, and later table
	// content pops that content and carries on in the same table.  The output
	// cannot put anything in front of a tag already written, so the table is
	// closed there and the content written after it, and the table is written
	// again, as a new table, when its content resumes (#342).  Meanwhile its
	// entries stay here, so that table content finds them and comes back to
	// them, and so that they bound end tags for elements below them as they do
	// in a browser.  Such entries are contiguous, from a table up, and are the
	// only pushed-out entries below the content pushed out of them.
	pushedOut bitSet
	// impliedInputTables holds logical tables inserted only to wrap orphan input
	// table parts.
	impliedInputTables bitSet
	// outputlessImpliedSelects holds implied selects kept logical because a real
	// output select was open.
	outputlessImpliedSelects bitSet
	// outputTableUnavailable has bit i set when no output table remains for a
	// logical entry whose descendants still use table rules.  This happens when
	// policy does not emit a synthetic table while returning from pushedOut, or
	// when an element renamed to table has to close before foster-parented
	// content.  Table-structure descendants cannot be emitted in that output
	// context without changing when a browser reparses them.
	outputTableUnavailable bitSet
	// droppedSkippableDepth counts how many elements whose content the policy
	// would suppress -- script, style, iframe and friends, plus any the policy
	// names through TextSuppressionPolicy -- have been dropped for exceeding
	// the nesting limit and not yet closed.
	//
	// The policy decides to skip such an element's text when it sees the
	// element's start tag.  A tag this receiver drops never reaches the policy,
	// so the policy would render the content as ordinary text.  Counting them
	// here keeps that content suppressed.
	droppedSkippableDepth int
	// droppedSuppressedOptionDepth is the number of untracked option starts
	// inside a suppressed mapped select.
	droppedSuppressedOptionDepth int
	// droppedSuppressedOptionOwnsPolicyEntry reports whether the untracked
	// option run owns one policy-stack entry.
	droppedSuppressedOptionOwnsPolicyEntry bool
	// droppedSuppressedOptionStackDepth is the logical depth below descendants
	// of a policy-only suppressed option, or -1.
	droppedSuppressedOptionStackDepth int
	// droppedSuppressedOptionPassthroughDepth counts forwarded elements open
	// before a policy-only suppressed option, or -1.
	droppedSuppressedOptionPassthroughDepth int
	// droppedSuppressedOptionResumeDepth counts formatting entries queued before
	// a policy-only suppressed option, or -1.
	droppedSuppressedOptionResumeDepth int
	// droppedSuppressedTableDepth counts cap-dropped tables inside the active
	// suppressed table.
	droppedSuppressedTableDepth int
}

// Element index constants for the balancer's own tags.
const (
	noOutputElement        = -1
	policyOnlyTableContext = -2
	inputOnlyTableContext  = -3
)

var (
	unrecognizedTag       = tables.indexForName(customElementName)
	aTag                  = tables.indexForName("a")
	bodyTag               = tables.indexForName("body")
	colTagIndex           = tables.indexForName("col")
	colgroupTag           = tables.indexForName("colgroup")
	formTag               = tables.indexForName("form")
	liTagIndex            = tables.indexForName("li")
	olTag                 = tables.indexForName("ol")
	optionTag             = tables.indexForName("option")
	optgroupTag           = tables.indexForName("optgroup")
	ulTag                 = tables.indexForName("ul")
	selectTag             = tables.indexForName("select")
	tableTagIndex         = tables.indexForName("table")
	captionTag            = tables.indexForName("caption")
	tdTag                 = tables.indexForName("td")
	thTag                 = tables.indexForName("th")
	templateTag           = tables.indexForName("template")
	tbodyTag              = tables.indexForName("tbody")
	trTag                 = tables.indexForName("tr")
	listItemStartBarriers = func() *bitSet {
		b := &bitSet{}
		for name := range specialHtmlElementNames {
			index := tables.indexForName(name)
			if index != unrecognizedTag {
				b.set(index)
			}
		}
		for _, name := range []string{"address", "div", "p"} {
			b.clear(tables.indexForName(name))
		}
		// Names the specification calls special but current Chrome does not:
		// this receiver follows Chrome, as the input tracker does, so a list
		// item start walks past them.
		for name := range ambiguouslySpecialHtmlElementNames {
			b.clear(tables.indexForName(name))
		}
		// An option is not special for a browser, but a list this receiver
		// opens inside one holds the item it writes for the list's content,
		// and closing that item for the next start tag would unwrite on the
		// next pass what this pass wrote.  The item stays where the output
		// puts it.
		b.set(tables.indexForName("option"))
		b.set(tables.indexForName("optgroup"))
		return b
	}()
	// tableContextSet is the set of elements a browser keeps open, and later
	// clears its stack back to, when it foster-parents content that arrives
	// inside them: a table and its row groups and rows.  Not the cell, caption
	// or template, inside which content nests normally.
	tableContextSet = func() *bitSet {
		b := &bitSet{}
		for _, name := range []string{"table", "tbody", "tfoot", "thead", "tr"} {
			b.set(tables.indexForName(name))
		}
		return b
	}()
	// tableParts holds the elements whose arrival, in a browser, ends
	// foster-parented content and returns to the table: its parts, which clear
	// the stack back to the table, and a table itself, which pops the open
	// table and takes its place.
	//
	// These are the same elements whose end tags are scoped to a table in
	// scopeForEndTag, built far below; the two lists are written out separately
	// because that one is not initialized yet here.
	tableParts = func() *bitSet {
		b := &bitSet{}
		for _, name := range []string{
			"caption", "col", "colgroup", "table", "tbody", "td", "tfoot",
			"th", "thead", "tr",
		} {
			b.set(tables.indexForName(name))
		}
		return b
	}()
	// tableFormScopeBoundaries holds elements that bound the table context used
	// for the special form rule.
	tableFormScopeBoundaries = func() *bitSet {
		b := &bitSet{}
		for _, name := range []string{
			"caption", "select", "td", "template", "th",
		} {
			b.set(tables.indexForName(name))
		}
		return b
	}()
	// formattingMarkers holds the elements on entering which a browser puts a
	// marker on its list of active formatting elements, so that an a opened
	// inside one of them does not end an a open outside it: the cell, caption
	// and template elements, and the legacy applet, marquee and object.
	formattingMarkers = func() *bitSet {
		b := &bitSet{}
		for _, name := range []string{
			"applet", "caption", "marquee", "object", "td", "template", "th",
		} {
			b.set(tables.indexForName(name))
		}
		return b
	}()
)

// itoa formats an integer as its decimal representation.
func itoa(i int) string { return strconv.Itoa(i) }

// NestingLimitListener receives notice of start tags this receiver drops: those
// that would nest the output deeper than SetNestingLimit, and a form start a
// browser ignores while its form element pointer is set.
//
// This exists because the tag balancer runs upstream of the policy, and so
// upstream of ChangeReporter, which notices a discarded tag by watching for one
// that goes into the policy and does not come out.  A tag the balancer drops
// never reaches the policy at all, so without this it is invisible to a
// listener.
type NestingLimitListener interface {
	// NestingLimitReached receives the canonical name of the tag that was not
	// emitted, which is the name it would have been forwarded under.
	NestingLimitReached(canonElementName string)
}

// TextSuppressionPolicy is implemented by a policy that suppresses the text
// inside dropped elements beyond the fixed skippableElementContent list, such
// as one built with DisallowTextIn.
//
// This receiver drops a start tag that would exceed the nesting limit before the
// policy sees it, and keeps the content of such an element suppressed on the
// policy's behalf (see droppedSkippableDepth).  It knows the fixed list itself;
// for anything else it has to ask.
type TextSuppressionPolicy interface {
	// SuppressesTextWhenDropped reports whether text directly inside a dropped
	// canonElementName is suppressed rather than emitted where the element was.
	SuppressesTextWhenDropped(canonElementName string) bool
}

// OpenTagOutputPolicy is implemented by a policy that can identify the element,
// if any, emitted by its most recent OpenTag call.
//
// The balancer uses the output name when applying the formatting-marker rule
// for nested links: a marker the policy dropped cannot affect how a browser
// parses the sanitized output.
type OpenTagOutputPolicy interface {
	// OutputElementNameForLastOpenTag returns the canonical emitted name, or
	// "" if no element was emitted.
	OutputElementNameForLastOpenTag() string
	// OutputElementForLastOpenTagUsedForeignContentRules reports whether that
	// output element was inserted using SVG or MathML rules.
	OutputElementForLastOpenTagUsedForeignContentRules() bool
	// OutputSelectRetiredForLastOpenTag reports whether that call closed an
	// HTML select still open on this stack.
	OutputSelectRetiredForLastOpenTag() bool
	// InputSelectRetiredForLastOpenTag reports whether the retired output select
	// was the matching input select.
	InputSelectRetiredForLastOpenTag() bool
	// HasOpenHtmlOutputSelect reports whether the current serialized-output
	// scope has an HTML select open.
	HasOpenHtmlOutputSelect() bool
	// HasOpenHtmlOutputListItem reports whether an HTML list item is still open
	// in the emitted stream.
	HasOpenHtmlOutputListItem() bool
	// HasOpenHtmlOutputList reports whether an HTML ordered or unordered list is
	// open in the output.
	HasOpenHtmlOutputList() bool
	// OutputNestingDepth returns the number of non-void elements currently open
	// in the emitted stream.
	OutputNestingDepth() int
	// OutputContainerElementName returns the innermost non-void element
	// currently open in the emitted stream, or "".
	OutputContainerElementName() string
}

// PushedOutTablePolicy holds optional policy operations used to keep output
// around a pushed-out table in a browser context that matches the logical input
// context.
type PushedOutTablePolicy interface {
	// SupportsPushedOutTableOperations reports whether the operations below are
	// available for the current policy.
	SupportsPushedOutTableOperations() bool
	// OpenTagWithoutOutput applies element and text policy while deliberately
	// emitting no tag.
	OpenTagWithoutOutput(elementName string, attrs *AttrList)
	// OpenTagWithoutOutputWithInheritedTextGate stacks no output element and
	// keeps the current output text gate.
	OpenTagWithoutOutputWithInheritedTextGate(elementName string, attrs *AttrList)
	// OpenTagWithoutOutputOrContent applies policy while deliberately emitting
	// neither tag nor contents.
	OpenTagWithoutOutputOrContent(elementName string, attrs *AttrList)
	// OpenTagWithSuppressedContent emits a kept start while suppressing
	// everything through its end.
	OpenTagWithSuppressedContent(elementName string, attrs *AttrList)
	// OpenTablePartWithInheritedTextGate emits a table part while retaining the
	// enclosing output text gate.
	OpenTablePartWithInheritedTextGate(elementName string, attrs *AttrList)
	// IsSuppressingOutputAndContent reports whether a prior suppressed start
	// still suppresses its input subtree.
	IsSuppressingOutputAndContent() bool
	// IsSuppressingText reports whether the current policy text gate suppresses
	// text.
	IsSuppressingText() bool
	// OpenReopenedTable emits a synthetic table only if policy keeps it as a
	// table.
	OpenReopenedTable(attrs *AttrList)
	// ReopenedTableWasRenamed reports whether the last synthetic table was
	// suppressed after being renamed.
	ReopenedTableWasRenamed() bool
	// IsOutputInForeignContent reports the browser context of the elements
	// actually emitted.
	IsOutputInForeignContent() bool
	// OutputForeignContentRootName returns the name of the foreign root in the
	// output, or "".
	OutputForeignContentRootName() string
	// OutputStartTagUsesForeignContentRules reports whether the output would
	// insert this start tag under SVG or MathML rules.
	OutputStartTagUsesForeignContentRules(elementName string, attrs *AttrList) bool
	// OutputTemplateStartTagUsesForeignContentRules reports whether this start
	// is foreign inside retained HTML template contents.
	OutputTemplateStartTagUsesForeignContentRules(elementName string, attrs *AttrList) bool
	// OutputStartTagUsesHtmlIntegrationPointRules reports whether an HTML start
	// is handled at a foreign integration point.
	OutputStartTagUsesHtmlIntegrationPointRules(elementName string, attrs *AttrList) bool
}

// FormPointerPolicy holds optional normalization for the HTML form-element
// pointer.
type FormPointerPolicy interface {
	// FormStartTagUsesTableRules reports whether the policy output is in a table
	// mode that pops a form at once.
	FormStartTagUsesTableRules() bool
	// OutputFormElementPointerIsSet reports whether the policy output already
	// has a non-null form pointer.
	OutputFormElementPointerIsSet() bool
	// PrepareForFormStart prepares the next form open and reports whether it
	// will emit an HTML form.  The following open call consumes the prepared
	// policy result.
	PrepareForFormStart(attrs *AttrList) bool
	// PrepareForStartTag prepares any start tag and returns the output name, or
	// "" if it will not emit one.
	PrepareForStartTag(elementName string, attrs *AttrList) string
	// PreparedFormStartWillEmitAsHtml reports whether the prepared form would be
	// an HTML form outside a template.
	PreparedFormStartWillEmitAsHtml() bool
	// DiscardPreparedFormStart discards a prepared form result when the output
	// ignores its start.
	DiscardPreparedFormStart()
	// OpenRetiredFormTextContext keeps a logical policy entry for an HTML form
	// that the in-table rule popped from an implied table.  The form was already
	// opened, closed and reported; this entry carries only its input-name text
	// policy.
	OpenRetiredFormTextContext()
	// PushOutTableAroundRetiredForm moves that logical form outside an output
	// table as the table is pushed out for foster-parented content.  It returns
	// true when this method emitted the table suffix's close events itself.
	PushOutTableAroundRetiredForm() bool
	// CloseRetiredFormTextContext removes that logical form for an effective
	// HTML form end tag without closing the output elements that remain above
	// it.
	CloseRetiredFormTextContext() bool
	// HasRetiredFormTextContext reports whether that logical form entry is still
	// open in the policy.
	HasRetiredFormTextContext() bool
	// RetiredFormTextContextAllowsEndTag reports whether the current output
	// scope lets an HTML form end reach it.
	RetiredFormTextContextAllowsEndTag() bool
	// IsInKeptLiteralElement is true while an emitted literal-output element
	// suppresses nested starts.
	IsInKeptLiteralElement() bool
	// PrepareOutputForHtmlStart closes an incompatible output suffix before an
	// HTML start is emitted.
	PrepareOutputForHtmlStart(adjustedElementName string, attrs *AttrList)
	// ClearFormPointerWithBalancedPair clears an output form pointer while table
	// scope keeps its form element on the browser stack, using a balanced pair
	// whose start is ignored.
	ClearFormPointerWithBalancedPair() bool
	// RetireOutputTableForForm closes an output table while preserving its
	// logical descendants.
	RetireOutputTableForForm(allowInputTable bool) bool
	// RetireOutputSelectForHtmlStart closes an output select before an HTML
	// start changes insertion mode.
	RetireOutputSelectForHtmlStart() bool
}

// NewTagBalancer returns a balancer that forwards a stream of balanced events,
// as close as possible to the stream of events it receives, to underlying.
func NewTagBalancer(underlying EventReceiver) *TagBalancer {
	return &TagBalancer{
		underlying:                              underlying,
		nestingLimit:                            math.MaxInt32,
		foreignContent:                          newForeignContentContext(),
		passthroughIndicesByName:                map[string]*intVector{},
		outputlessTablePartsOpenedAtEvent:       -1,
		outputlessImpliedListAfterEmittedItem:   -1,
		outputListItemAfterClosedSelect:         -1,
		droppedSuppressedOptionStackDepth:       -1,
		droppedSuppressedOptionPassthroughDepth: -1,
		droppedSuppressedOptionResumeDepth:      -1,
		suppressedMappedForeignTableResumeDepth: -1,
	}
}

// SetNestingLimit sets the maximum element nesting depth.  A start tag that
// would nest the output deeper is dropped.  When the receiver below was built by
// PolicyFactory.Apply, its listener hears of the dropped tag through
// ChangeListener.DiscardedTag.  The limit may be changed while a document is
// open, but not to less than the depth already open.
//
// It panics if elements are already open deeper than limit.  With no policy
// below to count its own output, the elements outside this receiver's
// containment metadata that it has forwarded, such as custom elements, count
// toward that depth.
func (b *TagBalancer) SetNestingLimit(limit int) {
	b.resetMappedForeignTableSuppressionIfPolicyEnded()
	b.resetDroppedSuppressedTableIfPolicyEnded()
	b.resetDroppedSuppressedOptionIfPolicyEnded()
	depth := b.effectiveNestingDepth()
	if depth > limit {
		panic("Cannot set the nesting limit to " + itoa(limit) +
			": elements are already open " + itoa(depth) + " deep")
	}
	b.nestingLimit = limit
}

// effectiveNestingDepth returns how deep the output nests, which is what the
// limit bounds.
//
// A policy counts every element it has open, the forwarded ones it emitted
// included, so its own depth already covers them.  One it dropped nests nothing
// and must not consume the budget: counting those made a run of unknown tags a
// policy drops, such as the o:p of pasted word processor markup, strip
// everything after it.  With no policy to ask, every forwarded element reached
// the receiver below and nests there.
func (b *TagBalancer) effectiveNestingDepth() int {
	depth := b.openElements.length() - b.neverSentImpliedListItemCount()
	if p, ok := b.underlying.(OpenTagOutputPolicy); ok {
		depth = max(depth, p.OutputNestingDepth())
	} else {
		depth += len(b.passthroughNames)
	}
	return depth
}

// outputNestingDepth returns the number of elements that are physically open in
// the emitted stream.
func (b *TagBalancer) outputNestingDepth() int {
	if p, ok := b.underlying.(OpenTagOutputPolicy); ok {
		return p.OutputNestingDepth()
	}
	depth := len(b.passthroughNames)
	for i := b.openElements.length() - 1; i >= 0; i-- {
		if b.sentToUnderlying.get(i) && !b.pushedOut.get(i) &&
			b.outputElements.get(i) != noOutputElement {
			depth++
		}
	}
	return depth
}

// neverSentImpliedListItemCount returns how many browser-ignored implied list
// items are on the stack.  They are never sent below, so they nest nothing in
// the output and must not consume the budget: content that fit the limit when
// its wrapper was implied has to fit again when the wrapper is explicit.
func (b *TagBalancer) neverSentImpliedListItemCount() int {
	n := 0
	for i := b.openElements.length() - 1; i > 0; i-- {
		if b.isNeverSentImpliedListItem(i) {
			n++
		}
	}
	return n
}

// isNeverSentImpliedListItem reports whether the entry is an implied item that
// nests no output.
func (b *TagBalancer) isNeverSentImpliedListItem(stackIndex int) bool {
	return stackIndex >= 0 &&
		b.openElements.get(stackIndex) == liTagIndex &&
		b.inputElementSerials.get(stackIndex) == 0 &&
		b.outputElements.get(stackIndex) == noOutputElement &&
		!b.sentToUnderlying.get(stackIndex)
}

// OpenDocument resets the document state and forwards the event.
func (b *TagBalancer) OpenDocument() {
	b.resetDocumentState()
	b.underlying.OpenDocument()
}

// CloseDocument closes everything left open and forwards the event.
func (b *TagBalancer) CloseDocument() {
	b.retirePendingUnrecognizedHtmlTextElement()
	b.resetMappedForeignTableSuppressionIfPolicyEnded()
	b.resetDroppedSuppressedTableIfPolicyEnded()
	b.syncOutputSelectState()
	b.resetDroppedSuppressedOptionIfPolicyEnded()
	for i := b.openElements.length() - 1; i >= 0; i-- {
		b.closePassthroughsInside(i, true)
		if !b.shouldSendClose(i) {
			continue
		}
		elIndex := b.openElements.get(i)
		elname := tables.canonNameForIndex(elIndex)
		b.underlying.CloseTag(elname)
	}
	for len(b.passthroughNames) != 0 {
		b.popPassthrough(true)
	}
	b.resetDocumentState()
	b.underlying.CloseDocument()
}

// resetDocumentState returns every field that describes the document being
// balanced to its value in a new instance.  Both OpenDocument and CloseDocument
// call this, so nothing of one document is left for a caller to see, or the next
// document to inherit, whichever of the two is called next.  The nesting limit
// is configuration rather than document state and is kept.
func (b *TagBalancer) resetDocumentState() {
	b.openElements.clear()
	b.inputElementSerials.clear()
	b.outputElements.clear()
	b.sentToUnderlying.clearAll()
	b.inputElementsInForeignContent.clearAll()
	b.outputElementsInForeignContent.clearAll()
	b.outputElementsStartForeignContent.clearAll()
	b.formPointerTargets.clearAll()
	b.clearedFormPointerTargets.clearAll()
	b.staleOutputFormPointerTargets.clearAll()
	b.pushedOut.clearAll()
	b.impliedInputTables.clearAll()
	b.outputlessImpliedSelects.clearAll()
	b.outputTableUnavailable.clearAll()
	b.toResumeInReverse.clear()
	b.resumeOnlyOutsideRawText.clear()
	b.resumedFormattingFromListItemStart.clearAll()
	b.closingListItemForStart = false
	b.currentStartClosedListItem = false
	b.passthroughNames = b.passthroughNames[:0]
	b.passthroughSpecialTextModeDepth = 0
	b.passthroughIndicesByName = map[string]*intVector{}
	b.passthroughDepths.clear()
	b.passthroughSerials.clear()
	b.passthroughOutputForeign.clearAll()
	b.passthroughForeignRoots.clear()
	b.outputlessTablesWithEmittedParts.clearAll()
	b.outputlessImpliedListAfterEmittedItem = -1
	b.outputSelectHasText = false
	b.outputSelectWasOpen = false
	b.outputListItemAfterClosedSelect = -1
	b.htmlInputSelectIsOpen = false
	b.pushedMappedTemplateOutputOpen.clearAll()
	b.suppressedMappedForeignSubtrees.clearAll()
	b.foreignContent = newForeignContentContext()
	b.foreignRootPendingTableReturn = ""
	b.pendingUnrecognizedHtmlTextElement = ""
	b.policyOnlyTableMayBeOpen = false
	b.preparingPreparedPolicyStart = false
	b.insertionPointIsInForeignContent = false
	b.outputlessTablePartsMayBeOpen = false
	b.outputlessTablePartsOpenedAtEvent = -1
	b.openTagEvent = 0
	b.droppedSkippableDepth = 0
	b.droppedSuppressedOptionDepth = 0
	b.droppedSuppressedOptionOwnsPolicyEntry = false
	b.droppedSuppressedOptionStackDepth = -1
	b.droppedSuppressedOptionPassthroughDepth = -1
	b.droppedSuppressedOptionResumeDepth = -1
	b.droppedSuppressedTableDepth = 0
	b.suppressedMappedForeignTableResumeDepth = -1
}

// contentIsSkippable reports whether the content of a dropped start tag must be
// suppressed.
func (b *TagBalancer) contentIsSkippable(canonElementName string) bool {
	if setContains(skippableElementContent, canonElementName) {
		return true
	}
	if p, ok := b.underlying.(TextSuppressionPolicy); ok {
		return p.SuppressesTextWhenDropped(canonElementName)
	}
	return false
}

// skippableElementContent holds the elements whose own text the policy does not
// surface when it drops them: script and style source, and fallback or metadata
// content that a browser would hide in place.
//
// Children the policy keeps still render.  This receiver consults the list too,
// for start tags it drops at the nesting limit before the policy sees them.
var skippableElementContent = stringSet(
	"script", "style", "noscript", "nostyle", "noembed", "noframes",
	"iframe", "object", "frame", "frameset", "title")

// reportDroppedStartTag tells the listener, if any, of a start tag dropped here,
// which the policy therefore never sees: one the nesting limit drops, or a form
// start a browser ignores while its form element pointer is set.
//
// canonElementName is the dropped tag's canonical name.  Every start tag is
// forwarded under its canonical name, so that is the name the policy would have
// been asked about, and the name a tag the policy drops is reported under.
// Reporting the same name here lets a listener hear one name for a tag however
// it was dropped, even when a pre-processor handed this receiver the name in
// another case.
func (b *TagBalancer) reportDroppedStartTag(canonElementName string) {
	if p, ok := b.underlying.(NestingLimitListener); ok {
		p.NestingLimitReached(canonElementName)
	}
}

// OpenTag balances the input around a start tag and forwards it.
func (b *TagBalancer) OpenTag(elementName string, attrs *AttrList) {
	b.retirePendingUnrecognizedHtmlTextElement()
	b.resetMappedForeignTableSuppressionIfPolicyEnded()
	b.resetDroppedSuppressedTableIfPolicyEnded()
	b.syncOutputSelectState()
	b.currentStartClosedListItem = false
	b.openTagEvent++
	canonElementName := canonicalElementName(elementName)

	elIndex := tables.indexForName(canonElementName)
	inputTemplateWasOpen := b.hasOpenTemplateElement()
	inputSelectWasOpen := b.htmlInputSelectIsOpen
	if inputSelectWasOpen && !inputTemplateWasOpen && exitsHtmlSelect(canonElementName) {
		b.htmlInputSelectIsOpen = false
	}
	b.closeOpenHtmlOptionForStart(elIndex)
	parsingTemplateContents := elIndex == formTag && b.hasOpenTemplateElement()
	formElementPointerWasSet := elIndex == formTag && b.foreignContent.formElementPointerIsSet()
	foreignRootBefore := b.foreignContent.outermostForeignElementName()
	outputForeignRootBefore := b.outputForeignContentRootName()
	outputUsesForeignContentRules :=
		b.outputStartTagUsesForeignContentRules(canonElementName, attrs)
	outputUsesHtmlIntegrationPointRules :=
		b.outputStartTagUsesHtmlIntegrationPointRules(canonElementName, attrs)
	// Judged before this tag: queued formatting is resumed in front of it, and a
	// tag that breaks out of foreign content is still inserted after the
	// browser pops the foreign nodes, not before.
	b.insertionPointIsInForeignContent = b.textIsInForeignContent()
	b.foreignContent.processStartTag(canonElementName, attrs, false)
	usesForeignContentRules := b.foreignContent.lastTagUsedForeignContentRules()
	if elIndex == selectTag && !inputSelectWasOpen && !inputTemplateWasOpen &&
		!usesForeignContentRules {
		b.htmlInputSelectIsOpen = true
	}
	// The HTML form-pointer rules apply to an HTML form outside template
	// contents.  When the input tracker can no longer tell HTML from foreign
	// content, follow the output: a browser parsing it consults the pointer only
	// outside SVG and MathML, so a form emitted inside a foreign root must not
	// be dropped, or latch the pointer, as if it were HTML.
	formUsesHtmlPointerRules := elIndex == formTag &&
		!usesForeignContentRules &&
		!parsingTemplateContents &&
		!(b.foreignContent.isUnknown() && outputForeignRootBefore != "")
	startSerial := b.foreignContent.lastStartTagPushedSerial()
	tablePolicyAtStart := b.pushedOutTablePolicy()
	suppressingPolicySubtree := tablePolicyAtStart != nil &&
		tablePolicyAtStart.IsSuppressingOutputAndContent()
	if b.droppedSuppressedOptionDepth != 0 && !suppressingPolicySubtree {
		b.resetDroppedSuppressedOption()
	}
	optionInForeignMappedSelect := elIndex == optionTag &&
		outputUsesForeignContentRules &&
		b.hasInputTableMappedToForeignSelectInScope()
	if optionInForeignMappedSelect {
		// The policy result cannot be queried without consuming its stateful
		// element policy.  If it renames option, the first and second parse use
		// different HTML/foreign insertion rules.  Fail closed for this rare
		// policy-produced context, including the option's contents.
		if b.droppedSuppressedOptionDepth != 0 {
			if b.droppedSuppressedOptionDepth != math.MaxInt32 {
				b.droppedSuppressedOptionDepth++
			}
			b.reportDroppedStartTag(canonElementName)
		} else if b.effectiveNestingDepth() >= b.nestingLimit {
			if !suppressingPolicySubtree {
				// The policy-only suppression entry owns a stack entry below even
				// though nothing is emitted for it.
				tablePolicyAtStart.OpenTagWithoutOutputOrContent(canonElementName, attrs)
				b.droppedSuppressedOptionOwnsPolicyEntry = true
				b.droppedSuppressedOptionStackDepth = b.openElements.length()
				b.droppedSuppressedOptionPassthroughDepth = len(b.passthroughNames)
				b.droppedSuppressedOptionResumeDepth = b.toResumeInReverse.length()
			} else {
				b.droppedSuppressedOptionStackDepth = b.openElements.length()
				b.droppedSuppressedOptionResumeDepth = -1
				b.reportDroppedStartTag(canonElementName)
			}
			b.droppedSuppressedOptionDepth = 1
		} else {
			tablePolicyAtStart.OpenTagWithoutOutputOrContent(canonElementName, attrs)
			b.stackElementWithoutOutput(elIndex, usesForeignContentRules, startSerial)
		}
		return
	}
	if formUsesHtmlPointerRules {
		if formElementPointerWasSet {
			// Outside template contents, a browser ignores another form start
			// while its form element pointer is set.  It never reaches the
			// policy, so a listener hears of it from here, as of a tag the
			// nesting limit drops.
			b.reportDroppedStartTag(canonElementName)
			return
		}
		// ForeignContentContext may have become unknown while retaining the
		// independently knowable pointer state, so keep that state synchronized
		// here for forms accepted after the unknown region.
		b.foreignContent.markFormElementPointerSet()
	}
	if !b.pushedOut.isEmpty() &&
		foreignRootBefore != "" &&
		!usesForeignContentRules &&
		b.foreignContent.outermostForeignElementName() == "" {
		if outputForeignRootBefore != "" {
			b.foreignRootPendingTableReturn = foreignRootBefore
		} else {
			b.foreignRootPendingTableReturn = ""
		}
	}
	mayOpenAtNestingLimit := true
	if isForeignContentRoot(canonElementName) &&
		!usesForeignContentRules &&
		b.foreignRootArrivesInTableMode() {
		// An SVG or MathML root that HTML rules insert in a table insertion
		// mode is foster-parented like any other content there, after an open
		// column group is popped.  Anywhere else a browser inserts it where it
		// is, so the containment metadata, which has no entry for it and would
		// imply a list item or select wrapper around it, is not consulted.
		mayOpenAtNestingLimit = b.prepareForContentElement(elIndex)
	}
	if (usesForeignContentRules ||
		b.foreignContent.outermostForeignElementName() != "" ||
		b.foreignRootPendingTableReturn != "" ||
		b.hasPushedOutputlessTableWithEmittedParts()) &&
		outputUsesForeignContentRules &&
		tableParts.get(elIndex) &&
		b.isOutputInForeignContent() &&
		!b.containerHasSpecialTextMode() {
		// HTML table balancing does not apply to SVG or MathML descendants, even
		// when a local name happens to be a table part.  A part whose output
		// would be foreign is forwarded as the foreign element the output parser
		// makes of it, whether the input had it under foreign rules too, or at
		// an integration point the policy dropped, or under an HTML element
		// inside one, where a browser ignores the part in the input and an
		// implied HTML table in the output would break out of the root and turn
		// every SVG or MathML sibling after it into HTML (#492).  An integration
		// point the output keeps makes the output rules HTML too, so the part
		// takes the table path; so does a part arriving once the input parser's
		// context is unknown, where the input tracker names no root, and one in a
		// node this receiver's lexer reads as raw text, a recased SVG textArea,
		// where HTML containment closes that node first.
		if b.effectiveNestingDepth() >= b.nestingLimit {
			b.reportDroppedStartTag(canonElementName)
			return
		}
		b.underlying.OpenTag(canonElementName, attrs)
		b.pushPassthrough(canonElementName, startSerial)
		return
	}
	// Treat unrecognized tags as void, but emit closing tags in closeTag().
	// They go below under their canonical name, like recognized tags: the
	// policy prepares its result under that name, and a preprocessor can hand
	// this receiver a name in a case the lexer would not.
	if elIndex == unrecognizedTag {
		b.openUnrecognizedTag(canonElementName, elIndex, attrs, usesForeignContentRules,
			startSerial, mayOpenAtNestingLimit, outputForeignRootBefore,
			suppressingPolicySubtree)
		return
	}

	if elIndex == aTag {
		// A browser ends a link when the next begins, and drops the old link
		// from its list of active formatting elements, so a link closed with an
		// earlier container and queued to resume is not resumed around content
		// after the new one either.
		b.forgetQueuedFormatting(aTag)
	}
	formTableContext := -1
	if elIndex == formTag {
		formTableContext = b.formStartTagTableContext(usesForeignContentRules, outputUsesForeignContentRules)
	}
	// HTML containment is for an HTML element.  A start tag that the output
	// parser inserts as an SVG or MathML element goes into the current foreign
	// node there: the HTML element below the foreign root implies no wrapper for
	// it and does not close for it, as for a start tag at an HTML integration
	// point.  The list item the metadata implies for a list's content used to
	// land inside a forwarded svg that way, and li is a breakout name, so a
	// browser popped the svg and read the SVG textarea or a that followed as
	// HTML (#492).  The output decides: an element the input parser read as HTML
	// at an integration point the policy dropped is foreign in the output all
	// the same.  A form there has no HTML form pointer either.  Three
	// exceptions keep HTML containment: an input whose parser context is unknown,
	// where the input tracker names no root, since the output alone is not
	// trusted then (a form under a root still closes the form before it); a
	// table part, which is forwarded above when the input names a root; and a
	// foreign node whose name this receiver's lexer reads as raw text, an SVG
	// textArea written out in lower case by a policy, where elements nested in
	// it would be read back as its text, so the HTML containment that closes it
	// first stays.
	insertsIntoForeignNode := outputUsesForeignContentRules &&
		(usesForeignContentRules ||
			b.foreignContent.outermostForeignElementName() != "") &&
		!tableParts.get(elIndex) &&
		!b.containerHasSpecialTextMode()
	if !suppressingPolicySubtree &&
		(!outputUsesHtmlIntegrationPointRules || tableParts.get(elIndex)) &&
		!insertsIntoForeignNode {
		mayOpenAtNestingLimit = mayOpenAtNestingLimit &&
			b.prepareForContent(elIndex, elIndex != tableTagIndex || !b.hasUnavailableInputTableInScope())
	}
	suppressingPolicySubtree = tablePolicyAtStart != nil &&
		tablePolicyAtStart.IsSuppressingOutputAndContent()

	if mayOpenAtNestingLimit && b.effectiveNestingDepth() < b.nestingLimit {
		b.openRecognizedTag(canonElementName, elIndex, attrs, usesForeignContentRules,
			outputUsesForeignContentRules, startSerial, formTableContext,
			formUsesHtmlPointerRules, outputForeignRootBefore, tablePolicyAtStart,
			suppressingPolicySubtree, outputUsesHtmlIntegrationPointRules,
			mayOpenAtNestingLimit)
	} else {
		b.retireContainerForUnemittedListChild(elIndex)
		if formUsesHtmlPointerRules {
			// Dropped at the limit, as above: not in the output, so no pointer.
			b.foreignContent.clearFormElementPointer()
		}
		if elIndex == tableTagIndex &&
			suppressingPolicySubtree &&
			b.suppressedMappedForeignTableIndex() >= 0 &&
			b.droppedSuppressedTableDepth != math.MaxInt32 {
			b.droppedSuppressedTableDepth++
		}
		if b.contentIsSkippable(canonElementName) {
			b.droppedSkippableDepth++
		}
		b.reportDroppedStartTag(canonElementName)
	}
}

// openUnrecognizedTag forwards a start tag the containment metadata has no
// entry for, such as a custom element.
func (b *TagBalancer) openUnrecognizedTag(canonElementName string, elIndex int,
	attrs *AttrList, usesForeignContentRules bool, startSerial int,
	mayOpenAtNestingLimit bool, outputForeignRootBefore string,
	suppressingPolicySubtree bool) {
	if mayOpenAtNestingLimit && b.effectiveNestingDepth() < b.nestingLimit {
		policy, _ := b.underlying.(FormPointerPolicy)
		suppressPreparedOutput := false
		suppressForeignBreakoutBesidePushedTable := false
		leaveHtmlTextElementPending := false
		preparedOutputName := ""
		if policy != nil && !suppressingPolicySubtree {
			preparedOutputName = policy.PrepareForStartTag(canonElementName, attrs)
			b.preparingPreparedPolicyStart = true
			if preparedOutputName != "" {
				outputTableContext := b.outputTableContextForStart()
				// A foreign element beside a pushed-out table whose output
				// would be HTML, because the output's foreign root was popped by
				// an emitted breakout or the policy renamed the element, lands
				// where this receiver cannot follow it, so it is suppressed with
				// its contents.  That needs the output to have entered the
				// foreign region at all: when the policy dropped the root, or
				// renamed it to an HTML element, the elements inside it are
				// ordinary HTML beside the table, like their siblings, and go
				// through like them.
				suppressForeignBreakoutBesidePushedTable =
					usesForeignContentRules &&
						!b.foreignContent.lastStartTagOpenedIntegrationPoint() &&
						!b.pushedOut.isEmpty() &&
						(outputForeignRootBefore != "" ||
							b.forwardedForeignRootEnteredOutput()) &&
						"table" != canonicalElementName(preparedOutputName) &&
						!b.outputStartTagUsesForeignContentRules(preparedOutputName, attrs)
				if (usesForeignContentRules ||
					"form" == canonicalElementName(preparedOutputName) ||
					(b.outputContainerIsParagraph() &&
						canonElementName != canonicalElementName(preparedOutputName)) ||
					(b.outputContainerIsAnchor() &&
						"a" == canonicalElementName(preparedOutputName))) &&
					!suppressForeignBreakoutBesidePushedTable &&
					!(usesForeignContentRules &&
						b.foreignContent.lastStartTagOpenedIntegrationPoint() &&
						"table" != canonicalElementName(preparedOutputName)) &&
					!b.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) {
					if usesForeignContentRules && outputTableContext != -1 {
						b.prepareForOutputStart(preparedOutputName, attrs, outputTableContext)
					}
					policy.PrepareOutputForHtmlStart(preparedOutputName, attrs)
					outputTableContext = b.outputTableContextForStart()
				}
				suppressPreparedOutput =
					b.shouldSuppressUnalignedOutputStart(
						canonElementName, preparedOutputName, outputTableContext, policy) ||
						suppressForeignBreakoutBesidePushedTable
				logicalTop := b.openElements.length() - 1
				exposedByExplicitOutputlessTable :=
					b.topIsOutputlessInputTable() &&
						!b.impliedInputTables.get(logicalTop) &&
						(b.outputlessTablePartsMayBeOpen ||
							b.outputlessTablesWithEmittedParts.get(logicalTop))
				exposedByTemplateAboveOutputlessTable :=
					b.hasOutputTemplateAboveOutputlessTable() &&
						!b.hasOpenHtmlOutputSelect()
				isDirectHtmlTextArea :=
					canonElementName == preparedOutputName &&
						"textarea" == toLowerCase(preparedOutputName) &&
						!b.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) &&
						!b.hasOpenHtmlOutputTable()
				deferHtmlTextElementClose :=
					isDirectHtmlTextArea && exposedByTemplateAboveOutputlessTable
				directHtmlTextAreaOutsidePhysicalTable :=
					isDirectHtmlTextArea &&
						!exposedByExplicitOutputlessTable &&
						!exposedByTemplateAboveOutputlessTable
				if directHtmlTextAreaOutsidePhysicalTable && b.topIsOutputlessInputTable() {
					top := b.openElements.length() - 1
					b.closeStackFrom(top, tableTagIndex)
				}
				if !directHtmlTextAreaOutsidePhysicalTable &&
					!deferHtmlTextElementClose &&
					(outputTableContext != -1 ||
						!b.pushedOut.isEmpty() ||
						b.hasUnavailableInputTableInScope() ||
						exposedByExplicitOutputlessTable) &&
					!b.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) &&
					hasSpecialTextMode(tables.indexForName(toLowerCase(preparedOutputName))) {
					suppressPreparedOutput = true
				}
				leaveHtmlTextElementPending = deferHtmlTextElementClose
				if !suppressPreparedOutput && outputTableContext != -1 &&
					b.outputStartNeedsTablePreparation(
						canonElementName, preparedOutputName, outputTableContext) {
					b.prepareForOutputStart(preparedOutputName, attrs, outputTableContext)
				}
				preparedOutputIndex := tables.indexForName(
					canonicalElementName(preparedOutputName))
				// A foreign root the policy emits is prepared like one the input
				// wrote: only where a browser foster-parents it.
				preparedForeignRootInTableMode :=
					isForeignContentRoot(preparedOutputName) &&
						b.foreignRootArrivesInTableMode()
				if !suppressPreparedOutput &&
					(canonElementName != preparedOutputName ||
						preparedForeignRootInTableMode) &&
					(preparedOutputIndex != unrecognizedTag ||
						preparedForeignRootInTableMode) {
					mayOpenAtNestingLimit = mayOpenAtNestingLimit &&
						b.prepareForContent(preparedOutputIndex, false)
				}
			}
			b.preparingPreparedPolicyStart = false
		}
		if !mayOpenAtNestingLimit || b.effectiveNestingDepth() >= b.nestingLimit {
			if policy != nil {
				policy.DiscardPreparedFormStart()
			}
			if b.contentIsSkippable(canonElementName) {
				b.droppedSkippableDepth++
			}
			b.reportDroppedStartTag(canonElementName)
		} else if suppressPreparedOutput {
			tablePolicy := b.pushedOutTablePolicy()
			if suppressForeignBreakoutBesidePushedTable ||
				(preparedOutputName != "" &&
					"template" == canonicalElementName(preparedOutputName)) {
				tablePolicy.OpenTagWithoutOutputOrContent(canonElementName, attrs)
			} else {
				tablePolicy.OpenTagWithoutOutput(canonElementName, attrs)
			}
			b.pushPassthrough(canonElementName, startSerial)
		} else {
			b.underlying.OpenTag(canonElementName, attrs)
			outputElementIndex := b.outputElementIndexForLastOpenTag(unrecognizedTag)
			b.pushPassthrough(canonElementName, startSerial)
			if leaveHtmlTextElementPending {
				if p, ok := b.underlying.(OpenTagOutputPolicy); ok &&
					preparedOutputName == p.OutputElementNameForLastOpenTag() {
					b.pendingUnrecognizedHtmlTextElement = canonElementName
				}
			}
			if outputElementIndex == tableTagIndex {
				b.policyOnlyTableMayBeOpen = true
			}
		}
	} else {
		if b.contentIsSkippable(canonElementName) {
			b.droppedSkippableDepth++
		}
		b.reportDroppedStartTag(canonElementName)
	}
}

// openRecognizedTag forwards a start tag the containment metadata knows.
func (b *TagBalancer) openRecognizedTag(canonElementName string, elIndex int,
	attrs *AttrList, usesForeignContentRules bool, outputUsesForeignContentRules bool,
	startSerial int, formTableContext int, formUsesHtmlPointerRules bool,
	outputForeignRootBefore string, tablePolicyAtStart PushedOutTablePolicy,
	suppressingPolicySubtree bool, outputUsesHtmlIntegrationPointRules bool,
	mayOpenAtNestingLimit bool) {
	var formPolicy FormPointerPolicy
	formStartPrepared := false
	preparedFormWillEmitAsHtml := false
	suppressPreparedOutputForm := false
	suppressedMappedForeignTemplateStart := false
	suppressMappedForeignTableContents := false
	preparedOutputName := ""
	outputTableContext := b.outputTableContextForStart()
	if p, ok := b.underlying.(FormPointerPolicy); ok && !suppressingPolicySubtree {
		formPolicy = p
		preparedOutputName = formPolicy.PrepareForStartTag(canonElementName, attrs)
		b.preparingPreparedPolicyStart = true
		formStartPrepared = elIndex == formTag
		preparedFormWillEmitAsHtml = formStartPrepared &&
			formPolicy.PreparedFormStartWillEmitAsHtml()
		if preparedOutputName != "" &&
			"li" == canonicalElementName(preparedOutputName) &&
			b.outputSelectHasText &&
			b.outputlessListIsCurrentContainer() &&
			formPolicy.RetireOutputSelectForHtmlStart() {
			b.markOutputSelectRetired()
		}
		if preparedOutputName != "" &&
			"style" == canonicalElementName(preparedOutputName) &&
			b.hasDroppedTableInSyntheticSelectListItemContext() &&
			formPolicy.RetireOutputSelectForHtmlStart() {
			b.markOutputSelectRetired()
		}
		if preparedOutputName != "" &&
			(usesForeignContentRules ||
				(b.outputContainerIsParagraph() &&
					(canonElementName != canonicalElementName(preparedOutputName) ||
						"p" == canonicalElementName(preparedOutputName) ||
						(elIndex == formTag &&
							preparedFormWillEmitAsHtml &&
							!b.hasUnavailableInputTableInScope()))) ||
				(b.outputContainerIsAnchor() &&
					"a" == canonicalElementName(preparedOutputName))) &&
			!(usesForeignContentRules &&
				b.foreignContent.lastStartTagOpenedIntegrationPoint() &&
				"table" != canonicalElementName(preparedOutputName)) &&
			!b.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) {
			preparedOutputIndex := tables.indexForName(
				canonicalElementName(preparedOutputName))
			if preparedOutputIndex != unrecognizedTag &&
				(canonElementName != preparedOutputName || usesForeignContentRules) {
				mayOpenAtNestingLimit = mayOpenAtNestingLimit &&
					b.prepareForContent(preparedOutputIndex, false)
			}
			// A table part inside literal output will be deferred by the
			// policy, so it must not retire that literal output during preflight.
			if !(tableParts.get(elIndex) &&
				formPolicy.IsInKeptLiteralElement() &&
				b.hasOpenLiteralOutputFromImpliedTable()) {
				formPolicy.PrepareOutputForHtmlStart(preparedOutputName, attrs)
			}
			outputTableContext = b.outputTableContextForStart()
		}
		suppressPreparedOutputForm = elIndex != formTag &&
			preparedOutputName != "" &&
			(b.shouldSuppressUnalignedOutputStart(
				canonElementName, preparedOutputName, outputTableContext, formPolicy) ||
				(canonElementName != canonicalElementName(preparedOutputName) &&
					(outputTableContext != -1 ||
						!b.pushedOut.isEmpty() ||
						b.hasUnavailableInputTableInScope()) &&
					!b.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) &&
					hasSpecialTextMode(tables.indexForName(toLowerCase(preparedOutputName)))))
		suppressedMappedForeignTemplateStart = suppressPreparedOutputForm &&
			elIndex == templateTag &&
			isForeignContentRoot(preparedOutputName)
		suppressMappedForeignTableContents = elIndex == tableTagIndex &&
			preparedOutputName != "" &&
			"select" == canonicalElementName(preparedOutputName) &&
			!b.hasUnavailableInputTableInScope() &&
			(b.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) ||
				b.outputTemplateStartTagUsesForeignContentRules(preparedOutputName, attrs))
		if preparedOutputName != "" &&
			outputTableContext != -1 &&
			b.outputStartNeedsTablePreparation(
				canonElementName, preparedOutputName, outputTableContext) {
			if !suppressPreparedOutputForm {
				b.prepareForOutputStart(preparedOutputName, attrs, outputTableContext)
			}
			if elIndex == formTag {
				formTableContext = b.formStartTagTableContext(
					usesForeignContentRules, outputUsesForeignContentRules)
			}
		}
		b.preparingPreparedPolicyStart = false
	}
	if elIndex == formTag &&
		formPolicy != nil &&
		formStartPrepared &&
		preparedFormWillEmitAsHtml &&
		b.foreignContent.isUnknown() &&
		outputForeignRootBefore != "" &&
		b.hasUnavailableInputTableInScope() &&
		formPolicy.OutputFormElementPointerIsSet() {
		// The input tracker cannot decide whether this form is HTML, but the
		// prepared output is at an integration point and has a form pointer.
		// A browser ignores the start there.  Do not leave a logical policy
		// entry that would imply a second dropped table around later cells, and
		// do not emit later table parts without the missing table.
		b.markNearestInputTableUnavailable()
		formPolicy.DiscardPreparedFormStart()
		b.reportDroppedStartTag(canonElementName)
		return
	}
	if !mayOpenAtNestingLimit || b.effectiveNestingDepth() >= b.nestingLimit {
		b.retireContainerForUnemittedListChild(elIndex)
		if formPolicy != nil {
			formPolicy.DiscardPreparedFormStart()
		}
		if formUsesHtmlPointerRules {
			// The pointer was set for this form above.  The form is not in the
			// output, so the output parser's pointer stays null, and a later
			// form must not be ignored on its account.
			b.foreignContent.clearFormElementPointer()
		}
		if b.contentIsSkippable(canonElementName) {
			b.droppedSkippableDepth++
		}
		b.reportDroppedStartTag(canonElementName)
		return
	}
	if elIndex == formTag && formTableContext != -1 && formPolicy != nil &&
		formPolicy.OutputFormElementPointerIsSet() {
		if !formStartPrepared {
			preparedFormWillEmitAsHtml = formPolicy.PrepareForFormStart(attrs)
			formStartPrepared = true
		}
		if preparedFormWillEmitAsHtml {
			// The output parser ignores this start because its pointer is set.
			// Do not send an end tag either: it would clear the existing
			// pointer.
			formPolicy.DiscardPreparedFormStart()
			b.retireOutputTableForForm(formTableContext)
			if usesForeignContentRules {
				b.stackForeignFormWithoutOutput(startSerial)
			}
			return
		}
	}
	if elIndex == formTag && !b.clearedFormPointerTargets.isEmpty() {
		emitsAsHtml := preparedFormWillEmitAsHtml
		if !formStartPrepared {
			emitsAsHtml = b.formWillEmitAsHtml(attrs)
		}
		if emitsAsHtml {
			b.retireClearedOutputFormPointer()
			formTableContext = b.formStartTagTableContext(
				usesForeignContentRules, outputUsesForeignContentRules)
		}
	}
	var outputElementIndex int
	switch {
	case suppressPreparedOutputForm:
		tablePolicy := b.pushedOutTablePolicy()
		if preparedOutputName != "" &&
			"template" == canonicalElementName(preparedOutputName) {
			tablePolicy.OpenTagWithoutOutputOrContent(canonElementName, attrs)
		} else {
			tablePolicy.OpenTagWithoutOutput(canonElementName, attrs)
		}
		outputElementIndex = noOutputElement
	case suppressMappedForeignTableContents:
		tablePolicyAtStart.OpenTagWithSuppressedContent(canonElementName, attrs)
		outputElementIndex = b.outputElementIndexForLastOpenTag(elIndex)
	default:
		outputElementIndex = b.openElement(elIndex, attrs)
	}
	ignoredNestedInputSelect := false
	if elIndex == selectTag && outputElementIndex == noOutputElement {
		if p, ok := b.underlying.(OpenTagOutputPolicy); ok {
			ignoredNestedInputSelect = p.OutputSelectRetiredForLastOpenTag()
		}
	}
	outputElementIsForeign := b.lastOutputElementUsedForeignContentRules()
	if formTableContext != -1 {
		// The in-table rule inserts the form and immediately pops it.  Send a
		// balanced empty element downstream, but leave the input form pointer set
		// until an actual </form> arrives.
		keepRetiredFormTextContext := !usesForeignContentRules &&
			formTableContext >= 0 &&
			b.impliedInputTables.get(formTableContext) &&
			!outputElementIsForeign &&
			!b.hasOpenTemplateElement() &&
			!b.hasOpenHtmlInputSelect() &&
			!b.hasOpenHtmlOutputSelect() &&
			formPolicy != nil
		b.underlying.CloseTag(canonElementName)
		b.retireOutputTableForForm(formTableContext)
		if keepRetiredFormTextContext {
			// The table exists only because this receiver supplied it.  A
			// browser reading the input has no table here, so its form stays on
			// the stack and owns later text even though the serialized form is
			// the balanced empty element above.  Keep that input context only in
			// the policy; putting it on this stack changes containment.
			formPolicy.OpenRetiredFormTextContext()
		}
		if usesForeignContentRules {
			b.stackForeignFormWithoutOutput(startSerial)
		}
	} else if !ignoredNestedInputSelect && !isVoidElement(canonElementName) {
		stackIndex := b.openElements.length()
		b.openElements.add(elIndex)
		b.inputElementSerials.add(startSerial)
		b.outputElements.add(outputElementIndex)
		b.resumedFormattingFromListItemStart.setAt(stackIndex,
			elIndex == liTagIndex && b.currentStartClosedListItem)
		b.outputlessTablesWithEmittedParts.clear(stackIndex)
		b.outputlessImpliedSelects.clear(stackIndex)
		b.pushedMappedTemplateOutputOpen.clear(stackIndex)
		b.suppressedMappedForeignSubtrees.setAt(stackIndex,
			suppressedMappedForeignTemplateStart || suppressMappedForeignTableContents)
		if suppressMappedForeignTableContents {
			b.droppedSuppressedTableDepth = 0
			b.suppressedMappedForeignTableResumeDepth = b.toResumeInReverse.length()
		}
		b.sentToUnderlying.set(stackIndex)
		b.inputElementsInForeignContent.setAt(stackIndex, usesForeignContentRules)
		b.outputElementsInForeignContent.setAt(stackIndex, outputElementIsForeign)
		b.outputElementsStartForeignContent.setAt(stackIndex,
			outputElementIndex != noOutputElement &&
				b.lastOutputElementStartsForeignContent(canonElementName))
		b.clearedFormPointerTargets.clear(stackIndex)
		b.staleOutputFormPointerTargets.clear(stackIndex)
		b.impliedInputTables.clear(stackIndex)
		b.outputlessImpliedSelects.clear(stackIndex)
		if elIndex == tableTagIndex &&
			outputUsesHtmlIntegrationPointRules &&
			outputElementIndex != tableTagIndex &&
			outputElementIndex != templateTag &&
			!outputElementIsForeign &&
			!b.outputElementsStartForeignContent.get(stackIndex) {
			b.outputTableUnavailable.set(stackIndex)
		}
		if formUsesHtmlPointerRules {
			b.formPointerTargets.clearAll()
			b.formPointerTargets.set(stackIndex)
		}
		b.recordEmittedPartForOutputlessTable(stackIndex+1, outputElementIndex, outputElementIsForeign)
	}
}
