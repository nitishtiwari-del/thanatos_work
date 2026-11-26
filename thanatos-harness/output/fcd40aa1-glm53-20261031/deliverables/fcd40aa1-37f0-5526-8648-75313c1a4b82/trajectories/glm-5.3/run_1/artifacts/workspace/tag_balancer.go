package sanitizer

// Wraps an HTML stream event receiver to fill in missing close tags.
// If the balancer is given the HTML {@code <p>1<p>2}, the wrapped receiver will
// see events equivalent to {@code <p>1</p><p>2</p>}.

// A nestingLimitListener receives notice of start tags the balancer drops:
// those that would nest the output deeper than the nesting limit, and a form
// start a browser ignores while its form element pointer is set.
//
// It exists because the tag balancer runs upstream of the policy, and so
// upstream of the change reporter, which notices a discarded tag by watching
// for one that goes into the policy and does not come out.  A tag the balancer
// drops never reaches the policy at all, so without this it is invisible to a
// listener.
type nestingLimitListener interface {
	// nestingLimitReached receives the canonical name of the tag that was not
	// emitted, which is the name it would have been forwarded under.
	nestingLimitReached(canonElementName string)
}

// A textSuppressionPolicy is a policy that suppresses the text inside dropped
// elements beyond the fixed skippableElementContent list, such as one built
// with disallowTextIn.
type textSuppressionPolicy interface {
	// suppressesTextWhenDropped reports whether text directly inside a dropped
	// canonElementName is suppressed rather than emitted where the element was.
	suppressesTextWhenDropped(canonElementName string) bool
}

// An openTagOutputPolicy is a policy that can identify the element, if any,
// emitted by its most recent openTag call.  The balancer uses the output name
// when applying the formatting-marker rule for nested links: a marker the
// policy dropped cannot affect how a browser parses the sanitized output.
type openTagOutputPolicy interface {
	// outputElementNameForLastOpenTag returns the canonical emitted name, or
	// "" if no element was emitted.
	outputElementNameForLastOpenTag() (string, bool)

	// outputElementForLastOpenTagUsedForeignContentRules reports whether that
	// output element was inserted using SVG or MathML rules.
	outputElementForLastOpenTagUsedForeignContentRules() bool

	// outputSelectRetiredForLastOpenTag reports whether that call closed an
	// HTML select still open on this stack.
	outputSelectRetiredForLastOpenTag() bool

	// inputSelectRetiredForLastOpenTag reports whether the retired output
	// select was the matching input select.
	inputSelectRetiredForLastOpenTag() bool

	// hasOpenHTMLSelect reports whether the current serialized-output scope
	// has an HTML select open.
	hasOpenHTMLSelect() bool

	// hasOpenHTMLListItem reports whether an HTML list item is still open in
	// the emitted stream.
	hasOpenHTMLListItem() bool

	// hasOpenHTMLList reports whether an HTML ordered or unordered list is
	// open in the output.
	hasOpenHTMLList() bool

	// outputNestingDepth returns the number of non-void elements currently
	// open in the emitted stream.
	outputNestingDepth() int

	// outputContainerElementName returns the innermost non-void element
	// currently open in the emitted stream, or "" if there is none.
	outputContainerElementName() (string, bool)
}

// A pushedOutTablePolicy is the optional policy operations used to keep output
// around a pushed-out table in a browser context that matches the logical
// input context.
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

	// openTablePartWithInheritedTextGate emits a table part while retaining
	// the enclosing output text gate.
	openTablePartWithInheritedTextGate(elementName string, attrs []string)

	// isSuppressingOutputAndContent reports whether a prior suppressed start
	// still suppresses its input subtree.
	isSuppressingOutputAndContent() bool

	// isSuppressingText reports whether the current policy text gate
	// suppresses text.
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

	// outputForeignContentRootName returns the root of that context.
	outputForeignContentRootName() (string, bool)

	// outputStartTagUsesForeignContentRules reports whether a start tag would
	// be inserted as SVG or MathML in the output.
	outputStartTagUsesForeignContentRules(elementName string, attrs []string) bool

	// outputTemplateStartTagUsesForeignContentRules reports whether this start
	// is foreign inside retained HTML template contents.
	outputTemplateStartTagUsesForeignContentRules(elementName string, attrs []string) bool

	// outputStartTagUsesHtmlIntegrationPointRules reports whether an HTML
	// start is handled at a foreign integration point.
	outputStartTagUsesHtmlIntegrationPointRules(elementName string, attrs []string) bool
}

// A formPointerPolicy is the optional normalization for the HTML form-element
// pointer.
type formPointerPolicy interface {
	// formStartTagUsesTableRules reports whether the policy output is in a
	// table mode that pops a form at once.
	formStartTagUsesTableRules() bool

	// outputFormElementPointerIsSet reports whether the policy output already
	// has a non-null form pointer.
	outputFormElementPointerIsSet() bool

	// prepareForFormStart prepares the next form open and reports whether it
	// will emit an HTML form.  The following open call consumes the prepared
	// policy result.
	prepareForFormStart(attrs []string) bool

	// prepareForStartTag prepares any start tag and returns the output name,
	// if emitted.
	prepareForStartTag(elementName string, attrs []string) (string, bool)

	// preparedFormStartWillEmitAsHTML reports whether the prepared form would
	// be an HTML form outside a template.
	preparedFormStartWillEmitAsHTML() bool

	// discardPreparedFormStart discards a prepared form result when the output
	// ignores its start.
	discardPreparedFormStart()

	// openRetiredFormTextContext keeps a logical policy entry for an HTML form
	// that the in-table rule popped from an implied table.
	openRetiredFormTextContext()

	// pushOutTableAroundRetiredForm moves that logical form outside an output
	// table as the table is pushed out for foster-parented content.  It
	// returns true when it emitted the table suffix's close events itself.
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

	// isInKeptLiteralElement is true while an emitted literal-output element
	// suppresses nested starts.
	isInKeptLiteralElement() bool

	// prepareOutputForHtmlStart closes an incompatible output suffix before an
	// HTML start is emitted.
	prepareOutputForHtmlStart(adjustedElementName string, attrs []string)

	// clearFormPointerWithBalancedPair clears an output form pointer while
	// table scope keeps its form element on the browser stack, using a
	// balanced pair whose start is ignored.
	clearFormPointerWithBalancedPair() bool

	// retireOutputTableForForm closes an output table while preserving its
	// logical descendants.
	retireOutputTableForForm(allowInputTable bool) bool

	// retireOutputSelectForHtmlStart closes an output select before an HTML
	// start changes insertion mode.
	retireOutputSelectForHtmlStart() bool
}

// tagBalancer wraps an HTML stream event receiver to fill in missing close
// tags.
//
// It is not safe for concurrent use.
type tagBalancer struct {
	underlying     streamEventReceiver
	nestingLimit   int
	foreignContent foreignContentContext
	// foreignRootPendingTableReturn is the input name whose rendered foreign
	// root closes before the table reopens.
	foreignRootPendingTableReturn    string
	hasForeignRootPendingTableReturn bool
	// pendingUnrecognizedHtmlTextElement is an unrecognized input name emitted
	// as HTML textarea.  The input lexer does not enter RCDATA for that
	// case-sensitive foreign name, but a browser reparsing the output does.
	// Keep text in it, and close it before forwarding the next tag event so
	// markup cannot turn into RCDATA.
	pendingUnrecognizedHTMLTextElement    string
	hasPendingUnrecognizedHTMLTextElement bool
	// policyOnlyTableMayBeOpen: an unrecognized input may have produced a table
	// known only downstream.
	policyOnlyTableMayBeOpen bool
	// preparingPreparedPolicyStart prevents nested balancing from replacing a
	// prepared policy result.
	preparingPreparedPolicyStart bool
	// insertionPointIsInForeignContent is whether the tag or text being
	// balanced is inserted under SVG or MathML rules below.
	insertionPointIsInForeignContent bool
	// outputlessTablePartsMayBeOpen: whether emitted bare parts may keep a
	// browser-implied table open.
	outputlessTablePartsMayBeOpen bool
	// outputlessTablePartsOpenedAtEvent: public open-tag event in which
	// detached state first became true.
	outputlessTablePartsOpenedAtEvent int
	openTagEvent                      int
	// outputlessTablesWithEmittedParts: outputless logical tables into whose
	// browser-implied table parts emitted.
	outputlessTablesWithEmittedParts intSet
	// outputlessImpliedListAfterEmittedItem: outputless inferred list left
	// directly above its last emitted item.
	outputlessImpliedListAfterEmittedItem int
	// outputSelectHasText: whether non-whitespace text was seen in the open
	// HTML output select.
	outputSelectHasText bool
	// outputSelectWasOpen: output-select state observed before the preceding
	// public event.
	outputSelectWasOpen bool
	// outputListItemAfterClosedSelect: free output item that remains open
	// after an output select closes.
	outputListItemAfterClosedSelect int
	// htmlInputSelectIsOpen: whether the input parser is in an HTML select
	// outside template contents.
	htmlInputSelectIsOpen bool
	// pushedMappedTemplateOutputOpen: pushed logical tables whose mapped
	// template remains physically open.
	pushedMappedTemplateOutputOpen intSet
	// suppressedMappedForeignSubtrees: logical roots whose mapped foreign
	// output has suppressed contents.
	suppressedMappedForeignSubtrees intSet
	// suppressedMappedForeignTableResumeDepth: formatting-queue depth before
	// the active suppressed table started.
	suppressedMappedForeignTableResumeDepth int
	openElements                            intVector
	// inputElementSerials: for each entry in openElements, the opaque identity
	// that foreignContent gave the browser tree-construction node pushed by
	// the same start tag, or zero for an entry that was implied, resumed, or
	// not tracked there.
	inputElementSerials intVector
	// passthroughNames are elements forwarded to the receiver below with no
	// entry in openElements: names outside the containment metadata, such as
	// svg or a custom element, and table parts forwarded directly into SVG or
	// MathML output.  The receiver keeps each open until its end tag.
	passthroughNames                []string
	passthroughSpecialTextModeDepth int
	// passthroughIndicesByName indexes passthroughNames, innermost last, by
	// name, so an end tag finds its element without scanning the list, which a
	// long run of forwarded elements would otherwise make quadratic.
	passthroughIndicesByName map[string]*intVector
	passthroughDepths        intVector
	passthroughSerials       intVector
	// passthroughOutputForeign: whether the policy emitted each forwarded
	// element as an SVG or MathML element, by index into passthroughNames, and
	// passthroughForeignRoots: the indices of the forwarded SVG and MathML
	// roots, innermost last.
	passthroughOutputForeign intSet
	passthroughForeignRoots  intVector
	// outputElements: the element each entry in openElements became after
	// policy application, or noOutputElement when the policy dropped it or the
	// entry is an implied list item a browser would ignore, which is never
	// sent.
	outputElements intVector
	// sentToUnderlying: bit i is set when the open event for entry i of
	// openElements was sent to underlying.
	sentToUnderlying intSet
	// inputElementsInForeignContent: bit i is set when the input element at i
	// was inserted using SVG or MathML rules.
	inputElementsInForeignContent intSet
	// outputElementsInForeignContent: the corresponding namespace information
	// for the element policy emitted.
	outputElementsInForeignContent intSet
	// outputElementsStartForeignContent: whether the policy output at this
	// logical index starts SVG or MathML.
	outputElementsStartForeignContent intSet
	// formPointerTargets marks the stacked HTML form, if any, that the input
	// form pointer names.
	formPointerTargets intSet
	// clearedFormPointerTargets: stacked output forms whose form pointer was
	// cleared without popping.
	clearedFormPointerTargets intSet
	// staleOutputFormPointerTargets: a subset of clearedFormPointerTargets
	// whose corresponding output pointer could not yet be cleared without
	// changing the output tree.
	staleOutputFormPointerTargets intSet
	toResumeInReverse             intVector
	// resumeOnlyOutsideRawText: parallel flags: formatting queued by the
	// list-item-start walk.
	resumeOnlyOutsideRawText intVector
	// resumedFormattingFromListItemStart: formatting, or the item, opened
	// after a list-item-start closure.
	resumedFormattingFromListItemStart intSet
	// closingListItemForStart: true while that walk is closing the preceding
	// item.
	closingListItemForStart bool
	// currentStartClosedListItem: true when the current start closed the
	// preceding list item.
	currentStartClosedListItem bool
	// pushedOut: bit i is set while the element at i of openElements is closed
	// in the output but still open here.
	pushedOut intSet
	// impliedInputTables: logical tables inserted only to wrap orphan input
	// table parts.
	impliedInputTables intSet
	// outputlessImpliedSelects: implied selects kept logical because a real
	// output select was open.
	outputlessImpliedSelects intSet
	// outputTableUnavailable: bit i is set when no output table remains for a
	// logical entry whose descendants still use table rules.
	outputTableUnavailable intSet
	// droppedSkippableDepth is how many elements whose content the policy
	// would suppress -- <script>, <style>, <iframe> and friends, plus any the
	// policy names through a textSuppressionPolicy -- have been dropped for
	// exceeding the nesting limit and not yet closed.
	droppedSkippableDepth int
	// droppedSuppressedOptionDepth: number of untracked option starts inside a
	// suppressed mapped select.
	droppedSuppressedOptionDepth int
	// droppedSuppressedOptionOwnsPolicyEntry: whether the untracked option run
	// owns one policy-stack entry.
	droppedSuppressedOptionOwnsPolicyEntry bool
	// droppedSuppressedOptionStackDepth: logical depth below descendants of a
	// policy-only suppressed option.
	droppedSuppressedOptionStackDepth int
	// droppedSuppressedOptionPassthroughDepth: forwarded elements open before a
	// policy-only suppressed option.
	droppedSuppressedOptionPassthroughDepth int
	// droppedSuppressedOptionResumeDepth: formatting entries queued before a
	// policy-only suppressed option.
	droppedSuppressedOptionResumeDepth int
	// droppedSuppressedTableDepth: number of cap-dropped tables inside the
	// active suppressed table.
	droppedSuppressedTableDepth int
	// mayOpenAtNestingLimit is the running result of the current start tag's
	// containment preparation, which openRecognizedTag consults.
	mayOpenAtNestingLimit bool
}

// noOutputElement marks a policy-dropped or browser-ignored entry.
const noOutputElement = -1

// policyOnlyTableContext and inputOnlyTableContext are pseudo stack indices
// for a table context that only one side knows.
const (
	policyOnlyTableContext = -2
	inputOnlyTableContext  = -3
)

// tagBalancerMetadata holds the element indices the balancer uses, keyed by
// name so that a reader can see which element each constant is about.
type tagBalancerMetadata struct {
	metadata          *elementTables
	unrecognizedTag   int
	aTag, bodyTag     int
	colTag            int
	colgroupTag       int
	formTag           int
	liTag, olTag      int
	optionTag         int
	optgroupTag       int
	ulTag             int
	selectTag         int
	tableTag          int
	captionTag        int
	tdTag, thTag      int
	templateTag       int
	tbodyTag, trTag   int
	tableContext      intSet
	tableParts        intSet
	tableFormScopes   intSet
	listItemBarriers  intSet
	formattingMarkers intSet
	// transparent are the elements whose content model takes the union of their
	// parents' content models, which canContain walks through.
	transparent intSet
	// scopesByElement is the set of end-tag scopes each element bounds.
	scopesByElement []byte
	// scopeForEndTag is the scope each end tag searches.
	scopeForEndTag []byte
}

var tbMeta = func() *tagBalancerMetadata {
	m := &tagBalancerMetadata{metadata: elementTablesFor()}
	idx := m.metadata.indexForName
	m.unrecognizedTag = idx(customElementName)
	m.aTag = idx("a")
	m.bodyTag = idx("body")
	m.colTag = idx("col")
	m.colgroupTag = idx("colgroup")
	m.formTag = idx("form")
	m.liTag = idx("li")
	m.olTag = idx("ol")
	m.optionTag = idx("option")
	m.optgroupTag = idx("optgroup")
	m.ulTag = idx("ul")
	m.selectTag = idx("select")
	m.tableTag = idx("table")
	m.captionTag = idx("caption")
	m.tdTag = idx("td")
	m.thTag = idx("th")
	m.templateTag = idx("template")
	m.tbodyTag = idx("tbody")
	m.trTag = idx("tr")

	// tableContext: the elements a browser keeps open, and later clears its
	// stack back to, when it foster-parents content that arrives inside them:
	// a table and its row groups and rows.  Not the cell, caption or template,
	// inside which content nests normally.
	for _, name := range []string{"table", "tbody", "tfoot", "thead", "tr"} {
		m.tableContext.set(idx(name))
	}
	// tableParts: the elements whose arrival, in a browser, ends
	// foster-parented content and returns to the table: its parts, which
	// clear the stack back to the table, and a table itself, which pops the
	// open table and takes its place.
	for _, name := range []string{
		"caption", "col", "colgroup", "table", "tbody", "td", "tfoot",
		"th", "thead", "tr",
	} {
		m.tableParts.set(idx(name))
	}
	// tableFormScopes: elements that bound the table context used for the
	// special form rule.
	for _, name := range []string{"caption", "select", "td", "template", "th"} {
		m.tableFormScopes.set(idx(name))
	}
	// listItemBarriers: elements that stop the walk down the stack that a list
	// item start tag makes for an open item to close: the specification's
	// special category, less the address, div and p that the rule steps over.
	for _, name := range specialHTMLElementNamesList {
		i := idx(name)
		if i != m.unrecognizedTag {
			m.listItemBarriers.set(i)
		}
	}
	for _, name := range []string{"address", "div", "p"} {
		m.listItemBarriers.clear(idx(name))
	}
	// Names the specification calls special but current Chrome does not: this
	// receiver follows Chrome, as the input tracker does, so a list item start
	// walks past them.
	for _, name := range ambiguouslySpecialHTMLElementNamesList {
		m.listItemBarriers.clear(idx(name))
	}
	// An option is not special for a browser, but a list this receiver opens
	// inside one holds the item it writes for the list's content, and closing
	// that item for the next start tag would unwrite on the next pass what
	// this pass wrote.  The item stays where the output puts it.
	m.listItemBarriers.set(idx("option"))
	m.listItemBarriers.set(idx("optgroup"))
	// formattingMarkers: elements on entering which a browser puts a marker on
	// its list of active formatting elements, so that an <a> opened inside one
	// of them does not end an <a> open outside it: the cell, caption and
	// template elements, and the legacy applet, marquee and object.
	for _, name := range []string{
		"applet", "caption", "marquee", "object", "td", "template", "th",
	} {
		m.formattingMarkers.set(idx(name))
	}
	for _, name := range []string{
		"a", "audio", "canvas", "del", "ins", "map", "object", "video",
	} {
		m.transparent.set(idx(name))
	}

	// The scopes each element bounds, from
	// w3c.github.io/html/single-page.html#as-that-element-in-the-specific-scope.
	n := m.metadata.nElementTypes()
	m.scopesByElement = make([]byte, n)
	inScopeElements := []string{
		"applet", "caption", "html", "table", "td", "th", "marquee", "object",
		// template, and mathml and svg are not scope boundaries here.
		"template",
	}
	for _, tn := range inScopeElements {
		m.scopesByElement[idx(tn)] |= inScope
	}
	for _, tns := range [][]string{
		{"dir", "ol", "ul"},
		inScopeElements,
	} {
		for _, tn := range tns {
			m.scopesByElement[idx(tn)] |= listItemScope
		}
	}
	for _, tns := range [][]string{
		{"button"},
		inScopeElements,
	} {
		for _, tn := range tns {
			m.scopesByElement[idx(tn)] |= buttonScope
		}
	}
	for _, tn := range []string{"html", "table", "template"} {
		m.scopesByElement[idx(tn)] |= tableScope
	}
	for i := range m.scopesByElement {
		m.scopesByElement[i] |= selectScope
	}
	for _, tn := range []string{"optgroup", "option"} {
		m.scopesByElement[idx(tn)] &^= selectScope
	}

	// The <nofeature> elements are weird.
	//     <table><noscript></table></noscript>...
	// is equivalent to
	//     <table>...
	// when scripts are enabled and is equivalent to
	//     <table></table>...
	// when not.
	//
	// We scope <noscript> so that, even when we parse and filter the content as
	// if it were tag content, we don't treat that content as escaping which is
	// consistent with the view that that content is ignored by the browser as
	// is usually the case.
	nofeature := byte(allScopes)
	m.scopesByElement[idx("noembed")] = nofeature
	m.scopesByElement[idx("noframes")] = nofeature
	m.scopesByElement[idx("noscript")] = nofeature

	// The scope each end tag searches, derived by looking at
	//     //dev.w3.org/html5/github-html/heartbeat/tokenization.html
	// and scanning for all lines matching one of
	//     "element in scope"
	//     "element in button scope"
	//     "element in list item scope"
	//     "element in select scope"
	//     "element in table scope"
	m.scopeForEndTag = make([]byte, n)
	for i := range m.scopeForEndTag {
		m.scopeForEndTag[i] = inScope
	}
	for _, tn := range []string{
		"caption", "col", "colgroup", "table", "tbody", "tfoot", "thead", "tr",
		"td", "th",
	} {
		m.scopeForEndTag[idx(tn)] = tableScope
	}
	m.scopeForEndTag[idx("select")] = selectScope
	m.scopeForEndTag[idx("p")] = buttonScope // really.
	m.scopeForEndTag[idx("li")] = listItemScope
	// The in-head rule for </template> searches through table structure, but a
	// nofeature element remains a deliberate barrier so text its policy
	// suppresses cannot escape when a template end tag appears inside it.
	m.scopeForEndTag[m.templateTag] = nofeatureScope
	return m
}()

// newTagBalancer returns a balancer that forwards balanced events to
// underlying.
func newTagBalancer(underlying streamEventReceiver) *tagBalancer {
	return &tagBalancer{
		underlying:                              underlying,
		nestingLimit:                            int(^uint(0) >> 1), // max int
		foreignContent:                          newForeignContentContext(),
		outputlessTablePartsOpenedAtEvent:       -1,
		outputlessImpliedListAfterEmittedItem:   -1,
		outputListItemAfterClosedSelect:         -1,
		droppedSuppressedOptionStackDepth:       -1,
		droppedSuppressedOptionPassthroughDepth: -1,
		droppedSuppressedOptionResumeDepth:      -1,
		suppressedMappedForeignTableResumeDepth: -1,
		passthroughIndicesByName:                map[string]*intVector{},
	}
}

// setNestingLimit sets the maximum element nesting depth.  A start tag that
// would nest the output deeper is dropped.  When the receiver below reports
// drops, its listener hears of the dropped tag through
// ChangeListener.discardedTag.
//
// It panics if elements are already open deeper than limit.
func (t *tagBalancer) setNestingLimit(limit int) {
	t.resetMappedForeignTableSuppressionIfPolicyEnded()
	t.resetDroppedSuppressedTableIfPolicyEnded()
	t.resetDroppedSuppressedOptionIfPolicyEnded()
	depth := t.effectiveNestingDepth()
	if depth > limit {
		panic("Cannot set the nesting limit to " + itoa(limit) +
			": elements are already open " + itoa(depth) + " deep")
	}
	t.nestingLimit = limit
}

// effectiveNestingDepth is how deep the output nests, which is what the limit
// bounds.
//
// A policy counts every element it has open, the forwarded ones it emitted
// included, so its own depth already covers them.  One it dropped nests
// nothing and must not consume the budget: counting those made a run of
// unknown tags a policy drops, such as the o:p of pasted word processor markup,
// strip everything after it.  With no policy to ask, every forwarded element
// reached the receiver below and nests there.
func (t *tagBalancer) effectiveNestingDepth() int {
	depth := t.openElements.size() - t.neverSentImpliedListItemCount()
	if p, ok := t.underlying.(openTagOutputPolicy); ok {
		if p.outputNestingDepth() > depth {
			depth = p.outputNestingDepth()
		}
	} else {
		depth += len(t.passthroughNames)
	}
	return depth
}

// outputDepth is the number of elements that are physically open in the
// emitted stream.
func (t *tagBalancer) outputDepth() int {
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

// neverSentImpliedListItemCount is how many browser-ignored implied list items
// are on the stack.  They are never sent below, so they nest nothing in the
// output and must not consume the budget: content that fit the limit when its
// wrapper was implied has to fit again when the wrapper is explicit.
func (t *tagBalancer) neverSentImpliedListItemCount() int {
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
func (t *tagBalancer) isNeverSentImpliedListItem(stackIndex int) bool {
	return stackIndex >= 0 &&
		t.openElements.get(stackIndex) == tbMeta.liTag &&
		t.inputElementSerials.get(stackIndex) == 0 &&
		t.outputElements.get(stackIndex) == noOutputElement &&
		!t.sentToUnderlying.get(stackIndex)
}

func (t *tagBalancer) openDocument() {
	t.resetDocumentState()
	t.underlying.openDocument()
}

func (t *tagBalancer) closeDocument() {
	t.retirePendingUnrecognizedHTMLTextElement()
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
		t.underlying.closeTag(tbMeta.metadata.canonNameForIndex(elIndex))
	}
	for len(t.passthroughNames) != 0 {
		t.popPassthrough(true)
	}
	t.resetDocumentState()
	t.underlying.closeDocument()
}

// resetDocumentState returns every field that describes the document being
// balanced to its value in a new instance.  Both openDocument and closeDocument
// call this, so nothing of one document is left for a caller to see, or the
// next document to inherit, whichever of the two is called next.  The nesting
// limit is configuration rather than document state and is kept.
func (t *tagBalancer) resetDocumentState() {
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
	t.passthroughNames = nil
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
	t.hasForeignRootPendingTableReturn = false
	t.pendingUnrecognizedHTMLTextElement = ""
	t.hasPendingUnrecognizedHTMLTextElement = false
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

// contentIsSkippable reports whether a dropped element of this name would have
// its text suppressed by the policy.
func (t *tagBalancer) contentIsSkippable(canonElementName string) bool {
	if skippableElementContent[canonElementName] {
		return true
	}
	if p, ok := t.underlying.(textSuppressionPolicy); ok {
		return p.suppressesTextWhenDropped(canonElementName)
	}
	return false
}

// reportDroppedStartTag tells the listener, if any, of a start tag dropped here,
// which the policy therefore never sees: one the nesting limit drops, or a form
// start a browser ignores while its form element pointer is set.
func (t *tagBalancer) reportDroppedStartTag(canonElementName string) {
	if l, ok := t.underlying.(nestingLimitListener); ok {
		l.nestingLimitReached(canonElementName)
	}
}

// shouldSuppressUnalignedOutputStart reports whether a policy rename lacks
// enough input structure to balance safely.
func (t *tagBalancer) shouldSuppressUnalignedOutputStart(
	inputElementName, outputElementName string, tableContext int, policy formPointerPolicy) bool {
	if inputElementName == canonicalElementName(outputElementName) {
		return false
	}
	if _, ok := t.underlying.(pushedOutTablePolicy); !ok {
		return false
	}
	outputElement := tbMeta.metadata.indexForName(canonicalElementName(outputElementName))
	tableOrListStructure := tbMeta.tableParts.get(outputElement) ||
		outputElement == tbMeta.liTag || outputElement == tbMeta.optionTag
	if tableContext == -1 && t.pushedOut.isEmpty() &&
		!(t.hasOpenHTMLOutputTemplate() && tableOrListStructure) {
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
		return tableContext != -1 && policy.preparedFormStartWillEmitAsHTML()
	}
	return tableOrListStructure ||
		outputElement == tbMeta.selectTag ||
		outputElement == tbMeta.templateTag ||
		isForeignContentRoot(outputElementName)
}

// outputTableContextForStart returns the nearest represented or policy-only
// HTML table insertion context.
func (t *tagBalancer) outputTableContextForStart() int {
	if t.policyOnlyTableMayBeOpen {
		policyContext := t.policyOnlyFormTableContext()
		if policyContext != -1 {
			return policyContext
		}
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if !t.sentToUnderlying.get(i) ||
			t.pushedOut.get(i) ||
			t.outputElementsInForeignContent.get(i) {
			continue
		}
		outputElement := t.outputElements.get(i)
		if outputElement == noOutputElement {
			continue
		}
		if tbMeta.tableFormScopes.get(outputElement) {
			return -1
		}
		if outputElement == tbMeta.tableTag {
			return i
		}
	}
	return t.policyOnlyFormTableContext()
}

// preparePolicyStartInOutputTable prepares one policy result and balances the
// output table around it.
func (t *tagBalancer) preparePolicyStartInOutputTable(inputElementName string, attrs []string) bool {
	if t.preparingPreparedPolicyStart {
		return false
	}
	policy, ok := t.underlying.(formPointerPolicy)
	if !ok {
		return false
	}
	preparedOutputName, emitted := policy.prepareForStartTag(inputElementName, attrs)
	if !emitted {
		return false
	}
	outputTableContext := t.outputTableContextForStart()
	if outputTableContext == -1 {
		return false
	}
	if inputElementName != "form" && preparedOutputName == "form" {
		if _, ok := t.underlying.(pushedOutTablePolicy); ok && policy.preparedFormStartWillEmitAsHTML() {
			// The output parser would insert this mapped form in table mode and
			// pop it immediately, while the input element may remain open.
			// Keep the logical input entry but suppress the unstable mapped
			// start.
			return true
		}
	}
	if emitted && t.outputStartNeedsTablePreparation(inputElementName, preparedOutputName, outputTableContext) {
		t.prepareForOutputStart(preparedOutputName, attrs, outputTableContext)
	}
	return false
}

// outputStartNeedsTablePreparation reports whether input balancing alone cannot
// place this output start safely.
func (t *tagBalancer) outputStartNeedsTablePreparation(
	inputElementName, outputElementName string, tableContext int) bool {
	return inputElementName != canonicalElementName(outputElementName) ||
		tableContext < 0 ||
		tableContext >= t.openElements.size() ||
		t.openElements.get(tableContext) != t.outputElements.get(tableContext) ||
		!t.outputSuffixMatchesInput(tableContext)
}

// prepareForOutputStart balances a table before a prepared output tag that
// cannot stay in it.
func (t *tagBalancer) prepareForOutputStart(outputElementName string, attrs []string, tableContext int) {
	if t.outputStartTagUsesForeignContentRules(outputElementName, attrs) {
		return
	}
	outputElement := tbMeta.metadata.indexForName(canonicalElementName(outputElementName))
	if outputElement != tbMeta.tableTag &&
		tbMeta.metadata.canContain(tbMeta.tableTag, outputElement) {
		return
	}
	t.retireOutputTableForFosteredContent(tableContext)
}

// retireOutputTableForFosteredContent closes an output table before content its
// insertion mode fosters out.
func (t *tagBalancer) retireOutputTableForFosteredContent(tableContext int) {
	if tableContext == policyOnlyTableContext {
		t.underlying.(formPointerPolicy).retireOutputTableForForm(false)
		return
	}
	if tableContext < 0 || tableContext >= t.openElements.size() {
		return
	}
	if t.openElements.get(tableContext) != tbMeta.tableTag {
		t.retireMappedOutputTable(tableContext)
		return
	}
	if t.outputSuffixMatchesInput(tableContext) {
		top := tableContext
		for i, n := tableContext+1, t.openElements.size(); i < n; i++ {
			if t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
				!t.outputElementsInForeignContent.get(i) &&
				tbMeta.tableContext.get(t.outputElements.get(i)) {
				top = i
			}
		}
		t.pushOutTable(top)
		return
	}
	if policy, ok := t.underlying.(formPointerPolicy); ok &&
		policy.retireOutputTableForForm(true) {
		t.markRetiredTableDescendants(tableContext)
		t.pushedOut.set(tableContext)
		t.outputTableUnavailable.set(tableContext)
	}
}

// stackForeignFormWithoutOutput keeps an input foreign form from closing an
// older HTML form on its end.
func (t *tagBalancer) stackForeignFormWithoutOutput(serial int) {
	stackIndex := t.openElements.size()
	t.openElements.add(tbMeta.formTag)
	t.inputElementSerials.add(serial)
	t.outputElements.add(noOutputElement)
	t.resumedFormattingFromListItemStart.clear(stackIndex)
	t.outputlessTablesWithEmittedParts.clear(stackIndex)
	t.pushedMappedTemplateOutputOpen.clear(stackIndex)
	t.suppressedMappedForeignSubtrees.clear(stackIndex)
	t.sentToUnderlying.clear(stackIndex)
	t.inputElementsInForeignContent.set(stackIndex)
	t.outputElementsInForeignContent.clear(stackIndex)
	t.outputElementsStartForeignContent.clear(stackIndex)
	t.formPointerTargets.clear(stackIndex)
	t.clearedFormPointerTargets.clear(stackIndex)
	t.staleOutputFormPointerTargets.clear(stackIndex)
	t.pushedOut.clear(stackIndex)
	t.impliedInputTables.clear(stackIndex)
	t.outputlessImpliedSelects.clear(stackIndex)
	t.outputTableUnavailable.clear(stackIndex)
}

// stackElementWithoutOutput keeps a deliberately suppressed start available for
// its matching end.
func (t *tagBalancer) stackElementWithoutOutput(
	element int, inputUsesForeignContentRules bool, serial int) {
	stackIndex := t.openElements.size()
	t.openElements.add(element)
	t.inputElementSerials.add(serial)
	t.outputElements.add(noOutputElement)
	t.resumedFormattingFromListItemStart.clear(stackIndex)
	t.sentToUnderlying.set(stackIndex)
	t.inputElementsInForeignContent.setBit(stackIndex, inputUsesForeignContentRules)
	t.outputElementsInForeignContent.clear(stackIndex)
	t.outputElementsStartForeignContent.clear(stackIndex)
	t.formPointerTargets.clear(stackIndex)
	t.clearedFormPointerTargets.clear(stackIndex)
	t.staleOutputFormPointerTargets.clear(stackIndex)
	t.pushedOut.clear(stackIndex)
	t.impliedInputTables.clear(stackIndex)
	t.outputlessImpliedSelects.clear(stackIndex)
	t.outputTableUnavailable.clear(stackIndex)
	t.outputlessTablesWithEmittedParts.clear(stackIndex)
	t.pushedMappedTemplateOutputOpen.clear(stackIndex)
	t.suppressedMappedForeignSubtrees.clear(stackIndex)
}

// discardStackSuffix removes shadow entries whose policy-stack counterparts
// already closed.
func (t *tagBalancer) discardStackSuffix(fromIndex int) {
	t.forgetListOutputContextsFrom(fromIndex)
	for i := t.openElements.size() - 1; i >= fromIndex; i-- {
		t.closePassthroughsInside(i, false)
		t.openElements.remove(i)
		t.inputElementSerials.remove(i)
		t.outputElements.remove(i)
		t.resumedFormattingFromListItemStart.clear(i)
		t.sentToUnderlying.clear(i)
		t.inputElementsInForeignContent.clear(i)
		t.outputElementsInForeignContent.clear(i)
		t.outputElementsStartForeignContent.clear(i)
		t.formPointerTargets.clear(i)
		t.clearedFormPointerTargets.clear(i)
		t.staleOutputFormPointerTargets.clear(i)
		t.pushedOut.clear(i)
		t.impliedInputTables.clear(i)
		t.outputlessImpliedSelects.clear(i)
		t.outputTableUnavailable.clear(i)
		t.outputlessTablesWithEmittedParts.clear(i)
		t.pushedMappedTemplateOutputOpen.clear(i)
		t.suppressedMappedForeignSubtrees.clear(i)
	}
}

// forgetListOutputContextsFrom forgets list-output markers at or above a stack
// suffix being changed.
func (t *tagBalancer) forgetListOutputContextsFrom(fromIndex int) {
	if fromIndex <= t.outputlessImpliedListAfterEmittedItem {
		t.outputlessImpliedListAfterEmittedItem = -1
	}
	if fromIndex <= t.outputListItemAfterClosedSelect {
		t.outputListItemAfterClosedSelect = -1
	}
}

// suppressedMappedForeignTableIndex returns the table whose policy-produced
// foreign select suppresses its contents.
func (t *tagBalancer) suppressedMappedForeignTableIndex() int {
	// Asked on every event, and the scan can only find a marked table.
	if t.suppressedMappedForeignSubtrees.isEmpty() {
		return -1
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) == tbMeta.tableTag &&
			t.suppressedMappedForeignSubtrees.get(i) {
			return i
		}
	}
	return -1
}

// hasOpenTableAbove reports whether a tracked descendant table should consume the
// next table end.
func (t *tagBalancer) hasOpenTableAbove(stackIndex int) bool {
	for i := t.openElements.size() - 1; i > stackIndex; i-- {
		if t.openElements.get(i) == tbMeta.tableTag {
			return true
		}
	}
	return false
}

// resetMappedForeignTableSuppressionIfPolicyEnded removes logical state left
// after an ancestor end closed the policy's suppressed select before the input
// table itself ended.
func (t *tagBalancer) resetMappedForeignTableSuppressionIfPolicyEnded() {
	tableIndex := t.suppressedMappedForeignTableIndex()
	if tableIndex >= 0 {
		if policy, ok := t.underlying.(pushedOutTablePolicy); ok && policy.isSuppressingOutputAndContent() {
			return
		}
		t.discardStackSuffix(tableIndex)
	} else if t.suppressedMappedForeignTableResumeDepth < 0 {
		return
	}
	if t.suppressedMappedForeignTableResumeDepth >= 0 {
		for t.toResumeInReverse.size() > t.suppressedMappedForeignTableResumeDepth {
			t.toResumeInReverse.removeLast()
			t.resumeOnlyOutsideRawText.removeLast()
		}
	}
	t.droppedSuppressedTableDepth = 0
	t.droppedSuppressedOptionDepth = 0
	t.droppedSuppressedOptionOwnsPolicyEntry = false
	t.droppedSuppressedOptionStackDepth = -1
	t.droppedSuppressedOptionPassthroughDepth = -1
	t.droppedSuppressedOptionResumeDepth = -1
	t.suppressedMappedForeignTableResumeDepth = -1
}

// resetDroppedSuppressedTableIfPolicyEnded clears a dropped-table shadow when
// its suppression owner has ended.
func (t *tagBalancer) resetDroppedSuppressedTableIfPolicyEnded() {
	if t.droppedSuppressedTableDepth != 0 && t.suppressedMappedForeignTableIndex() < 0 {
		t.droppedSuppressedTableDepth = 0
	}
}

// resetDroppedSuppressedOption retires logical and formatting state from a
// policy-suppressed option.
func (t *tagBalancer) resetDroppedSuppressedOption() {
	if t.droppedSuppressedOptionOwnsPolicyEntry && t.droppedSuppressedOptionStackDepth >= 0 {
		t.discardStackSuffix(t.droppedSuppressedOptionStackDepth)
		t.popPassthroughsForwardedSince(t.droppedSuppressedOptionPassthroughDepth)
	}
	if t.droppedSuppressedOptionResumeDepth >= 0 {
		for t.toResumeInReverse.size() > t.droppedSuppressedOptionResumeDepth {
			t.toResumeInReverse.removeLast()
			t.resumeOnlyOutsideRawText.removeLast()
		}
	}
	t.droppedSuppressedOptionDepth = 0
	t.droppedSuppressedOptionOwnsPolicyEntry = false
	t.droppedSuppressedOptionStackDepth = -1
	t.droppedSuppressedOptionPassthroughDepth = -1
	t.droppedSuppressedOptionResumeDepth = -1
}

// resetDroppedSuppressedOptionIfPolicyEnded retires a virtual option after the
// policy has already closed it.
func (t *tagBalancer) resetDroppedSuppressedOptionIfPolicyEnded() {
	if t.droppedSuppressedOptionDepth == 0 {
		return
	}
	if policy, ok := t.underlying.(pushedOutTablePolicy); !ok || !policy.isSuppressingOutputAndContent() {
		t.resetDroppedSuppressedOption()
	}
}

// hasTrackedOptionAtOrAbove reports whether a normal stacked option is inside
// the untracked option run.
func (t *tagBalancer) hasTrackedOptionAtOrAbove(stackIndex int) bool {
	if stackIndex < 0 {
		return false
	}
	for i := t.openElements.size() - 1; i >= stackIndex; i-- {
		if t.openElements.get(i) == tbMeta.optionTag {
			return true
		}
	}
	return false
}

// formStartTagTableContext returns whether an HTML form start is handled by the
// special in-table rule.
func (t *tagBalancer) formStartTagTableContext(
	inputUsesForeignContentRules, outputUsesForeignContentRules bool) int {
	if inputUsesForeignContentRules && outputUsesForeignContentRules {
		return -1
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		inputElement := t.openElements.get(i)
		outputElement := t.outputElements.get(i)
		if t.outputTableUnavailable.get(i) {
			return -1
		}
		if inputElement == tbMeta.tableTag {
			if t.pushedOut.get(i) {
				policyContext := t.policyOnlyFormTableContext()
				if policyContext != -1 {
					return policyContext
				}
				if _, ok := t.outputForeignContentRootName(); ok {
					return -1
				}
				if t.impliedInputTables.get(i) {
					return -1
				}
				return inputOnlyTableContext
			}
			// A table that policy dropped or renamed cannot put the sanitized
			// output in a table insertion mode.  Following that output context
			// keeps a second sanitization from changing the form's extent.
			if outputElement == tbMeta.tableTag && !t.outputElementsInForeignContent.get(i) {
				return i
			}
			return -1
		}
		if outputElement != noOutputElement && tbMeta.tableFormScopes.get(outputElement) {
			return t.policyOnlyFormTableContext()
		}
		if outputElement == tbMeta.tableTag && !t.outputElementsInForeignContent.get(i) {
			return i
		}
	}
	return t.policyOnlyFormTableContext()
}

// policyOnlyFormTableContext returns a table context known only to the policy's
// more complete output stack.
func (t *tagBalancer) policyOnlyFormTableContext() int {
	if policy, ok := t.underlying.(formPointerPolicy); ok && policy.formStartTagUsesTableRules() {
		return policyOnlyTableContext
	}
	return -1
}

// retireOutputTableForForm retires a mapped table represented on either
// available output stack.
func (t *tagBalancer) retireOutputTableForForm(tableContext int) {
	switch {
	case tableContext == inputOnlyTableContext:
		return
	case tableContext == policyOnlyTableContext:
		t.underlying.(formPointerPolicy).retireOutputTableForForm(false)
	case tableContext >= 0 && t.openElements.get(tableContext) == tbMeta.tableTag:
		if tableContext+1 < t.openElements.size() &&
			t.sentToUnderlying.get(tableContext) &&
			!t.pushedOut.get(tableContext) &&
			t.outputElements.get(tableContext) == tbMeta.tableTag &&
			!t.outputElementsInForeignContent.get(tableContext) &&
			t.outputSuffixChangesTableInsertionMode(tableContext) &&
			t.underlying.(formPointerPolicy).retireOutputTableForForm(true) {
			// A dropped or renamed template can leave the logical input context
			// above a physical output table.  Content after an output-ignored
			// form would be foster-parented from that table even though the
			// logical template contains it, so close the table now as the text
			// path would if the dropped boundary were absent.  A dropped row
			// group or row is no such boundary: the output parser implies it
			// again, the form is inserted in the row and popped, and the table
			// stays open for the cells that follow.
			t.markRetiredTableDescendants(tableContext)
			t.pushedOut.set(tableContext)
			t.outputTableUnavailable.set(tableContext)
		}
	default:
		t.retireMappedOutputTable(tableContext)
	}
}

// outputSuffixMatchesInput reports whether the output suffix represents the same
// parser contexts as input.
func (t *tagBalancer) outputSuffixMatchesInput(tableContext int) bool {
	for i, n := tableContext+1, t.openElements.size(); i < n; i++ {
		if !t.sentToUnderlying.get(i) ||
			t.pushedOut.get(i) ||
			t.outputElements.get(i) != t.openElements.get(i) ||
			t.outputElementsInForeignContent.get(i) !=
				t.inputElementsInForeignContent.get(i) {
			return false
		}
	}
	return true
}

// outputSuffixChangesTableInsertionMode reports whether the output between this
// table and the current position parses in a different table insertion mode
// than the input did.  A tbody or tr the policy dropped does not change it:
// those are exactly what the output parser implies again for the row or cell
// that follows.  A dropped thead or tfoot does, since the parser implies a
// tbody in its place and a policy that keeps tbody then emits one on the next
// pass.  Anything else missing or renamed, such as a dropped template, does
// too.
func (t *tagBalancer) outputSuffixChangesTableInsertionMode(tableContext int) bool {
	for i, n := tableContext+1, t.openElements.size(); i < n; i++ {
		inputElement := t.openElements.get(i)
		if t.outputElements.get(i) == noOutputElement &&
			!t.pushedOut.get(i) &&
			(inputElement == tbMeta.tbodyTag || inputElement == tbMeta.trTag) {
			continue
		}
		if !t.sentToUnderlying.get(i) ||
			t.pushedOut.get(i) ||
			t.outputElements.get(i) != inputElement ||
			t.outputElementsInForeignContent.get(i) !=
				t.inputElementsInForeignContent.get(i) {
			return true
		}
	}
	return false
}

// markRetiredTableDescendants mirrors descendants that the policy retained
// without output elements.
func (t *tagBalancer) markRetiredTableDescendants(tableContext int) {
	for i, n := tableContext+1, t.openElements.size(); i < n; i++ {
		t.outputElements.set(i, noOutputElement)
		t.outputElementsInForeignContent.clear(i)
		t.outputElementsStartForeignContent.clear(i)
		t.clearedFormPointerTargets.clear(i)
		t.staleOutputFormPointerTargets.clear(i)
		t.pushedMappedTemplateOutputOpen.clear(i)
	}
}

// shouldSendClose reports whether the receiver below still has a logical entry
// to close.
func (t *tagBalancer) shouldSendClose(stackIndex int) bool {
	return t.sentToUnderlying.get(stackIndex) &&
		(!t.pushedOut.get(stackIndex) ||
			t.isRetiredInputTable(stackIndex) ||
			t.pushedMappedTemplateOutputOpen.get(stackIndex))
}

// isRetiredInputTable reports whether this pushed table was retained as an
// outputless policy-stack entry.
func (t *tagBalancer) isRetiredInputTable(stackIndex int) bool {
	return t.pushedOut.get(stackIndex) &&
		t.outputTableUnavailable.get(stackIndex) &&
		t.openElements.get(stackIndex) == tbMeta.tableTag
}

// isOutputlessSyntheticScopeBoundary reports whether this synthetic scope
// boundary established no boundary in the output.
func (t *tagBalancer) isOutputlessSyntheticScopeBoundary(stackIndex int) bool {
	if t.impliedInputTables.get(stackIndex) && t.pushedOut.get(stackIndex) {
		if policy, ok := t.underlying.(formPointerPolicy); ok && policy.hasRetiredFormTextContext() {
			// The form is outside this receiver's implied table in the input
			// browser.  Once that table is pushed out it cannot keep an end tag
			// from reaching the form's real input ancestor.
			return true
		}
	}
	if t.outputElements.get(stackIndex) != noOutputElement {
		return false
	}
	return (t.impliedInputTables.get(stackIndex) &&
		!(t.pushedOut.get(stackIndex) && t.hasForeignRootPendingTableReturn)) ||
		t.isNeverSentImpliedListItem(stackIndex)
}

// retireMappedOutputTable closes a policy-produced table whose logical input
// element must remain open.  Content after an in-table form is foster-parented
// out of that table when the output is parsed, so it must be serialized after
// the table on the first pass too.
func (t *tagBalancer) retireMappedOutputTable(tableContext int) {
	if tableContext < 0 ||
		tableContext >= t.openElements.size() ||
		t.openElements.get(tableContext) == tbMeta.tableTag ||
		t.outputElements.get(tableContext) != tbMeta.tableTag ||
		!t.sentToUnderlying.get(tableContext) ||
		t.pushedOut.get(tableContext) ||
		t.outputElementsInForeignContent.get(tableContext) {
		return
	}
	if tableContext+1 == t.openElements.size() {
		// The mapped table that triggers this rule is outside any row, cell or
		// caption context.  Closing by the input name keeps the policy's own
		// input/output stack synchronized.
		t.underlying.closeTag(tbMeta.metadata.canonNameForIndex(t.openElements.get(tableContext)))
	} else {
		if policy, ok := t.underlying.(formPointerPolicy); !ok || !policy.retireOutputTableForForm(false) {
			return
		}
		// The policy closed the mapped table and its output descendants, then
		// retained the descendants as dropped logical input entries.  Mirror
		// that state here so later context checks and end tags see the same
		// stack in both layers.
		t.markRetiredTableDescendants(tableContext)
	}
	t.sentToUnderlying.clear(tableContext)
	t.outputElementsInForeignContent.clear(tableContext)
	t.outputElementsStartForeignContent.clear(tableContext)
	t.clearedFormPointerTargets.clear(tableContext)
	t.staleOutputFormPointerTargets.clear(tableContext)
	t.outputTableUnavailable.set(tableContext)
}

// hasOpenTemplateElement reports whether the parser is currently processing
// template contents.
func (t *tagBalancer) hasOpenTemplateElement() bool {
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) == tbMeta.templateTag {
			return true
		}
	}
	return false
}

// hasOpenLinkInFormattingScope reports whether an a is open above the nearest
// formatting marker, which is when a browser ends it before opening another a:
// the adoption agency algorithm runs for an a on the list of active formatting
// elements after the last marker, and a link inside a table cell leaves one
// outside the table alone.  The scan looks no further down than lowerBound: a
// link below a forwarded foreign root is out of scope for a link inside the
// root's integration point, as it is for a browser's adoption agency
// algorithm.
func (t *tagBalancer) hasOpenLinkInFormattingScope(lowerBound int) bool {
	for i := t.outputElements.size() - 1; i >= maxInt(0, lowerBound); i-- {
		openElementIndex := t.outputElements.get(i)
		if openElementIndex == tbMeta.aTag {
			return true
		}
		if openElementIndex != noOutputElement &&
			tbMeta.formattingMarkers.get(openElementIndex) {
			return false
		}
	}
	return false
}

// outputElementIndexForLastOpenTag returns the output counterpart of an input
// element just sent downstream.  Receivers other than the library policy cannot
// provide this feedback, so preserve the traditional input-based balancing for
// them.
func (t *tagBalancer) outputElementIndexForLastOpenTag(inputElementIndex int) int {
	if policy, ok := t.underlying.(openTagOutputPolicy); ok {
		if policy.outputSelectRetiredForLastOpenTag() {
			t.markOutputSelectRetired()
		}
		if outputElementName, emitted := policy.outputElementNameForLastOpenTag(); emitted {
			return tbMeta.metadata.indexForName(canonicalElementName(outputElementName))
		}
		return noOutputElement
	}
	return inputElementIndex
}

// lastOutputElementUsedForeignContentRules reports whether the most recently
// emitted element is in SVG or MathML.
func (t *tagBalancer) lastOutputElementUsedForeignContentRules() bool {
	if policy, ok := t.underlying.(openTagOutputPolicy); ok {
		return policy.outputElementForLastOpenTagUsedForeignContentRules()
	}
	return false
}

// lastOutputElementStartsForeignContent reports whether policy renamed the most
// recent output to an SVG or MathML root.
func (t *tagBalancer) lastOutputElementStartsForeignContent(inputElementName string) bool {
	policy, ok := t.underlying.(openTagOutputPolicy)
	if !ok {
		return false
	}
	outputName, emitted := policy.outputElementNameForLastOpenTag()
	if !emitted {
		return false
	}
	canonOutputName := canonicalElementName(outputName)
	return inputElementName != canonOutputName && isForeignContentRoot(canonOutputName)
}

// isOutputInForeignContent reports whether a foreign table-part token will
// actually be written in foreign content.  A receiver without policy feedback
// keeps the legacy balancing behavior, including its nesting-limit accounting.
func (t *tagBalancer) isOutputInForeignContent() bool {
	if policy, ok := t.underlying.(pushedOutTablePolicy); ok {
		return policy.isOutputInForeignContent()
	}
	return false
}

// textIsInForeignContent reports whether the insertion point is under SVG or
// MathML rules: the current node below is foreign and not an integration point.
// Asked as a start tag for a, a name that does not break out of foreign content,
// so the answer describes the insertion point rather than any particular tag.
func (t *tagBalancer) textIsInForeignContent() bool {
	if policy, ok := t.underlying.(pushedOutTablePolicy); ok {
		return policy.outputStartTagUsesForeignContentRules("a", nil)
	}
	return t.foreignContent.startTagUsesForeignContentRules("a", nil)
}

// forwardedForeignRootBoundary returns the stack depth of the innermost
// forwarded SVG or MathML root that the output entered, when the content
// arriving now goes inside that root, or -1.  Entries below that depth were open
// before the root; a browser inserts the content into the foreign node, or the
// integration point, inside the root, so those entries imply no wrapper for it
// and do not close for it.  The list item implied for a list's content used to
// land inside a forwarded svg that way, and li is a breakout name, so a browser
// popped the svg and read the SVG textarea or a beside it as HTML (#492).
//
// Table parts keep their table structure wherever they are.
func (t *tagBalancer) forwardedForeignRootBoundary(elIndex int) int {
	if elIndex != textNode && tbMeta.tableParts.get(elIndex) {
		return -1
	}
	// Nothing is under a root the output parser has left: an emitted breakout
	// pops it there, and text or a later tag is HTML again.
	if _, ok := t.outputForeignContentRootName(); !ok {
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
	for i := t.passthroughForeignRoots.size() - 1; i >= 0; i-- {
		candidate := t.passthroughForeignRoots.get(i)
		if !t.passthroughOutputForeign.get(candidate) {
			continue
		}
		if root < 0 {
			root = candidate
		}
		if t.foreignContent.isNodeOpen(t.passthroughSerials.get(candidate)) {
			root = candidate
			rootIsOpen = true
			break
		}
		poppedInnerRoot = true
	}
	if root < 0 {
		return -1
	}
	rootDepth := t.passthroughDepths.get(root)
	// Text goes into the root's current node.  An element does when an HTML
	// entry is open above the root, at an integration point, or when it broke
	// out of an inner root only and so landed at the integration point inside
	// this one.  With neither, a foreign current node took the foreign path in
	// openTag before reaching here, and a breakout out of the last root is
	// judged against the HTML below it, as a browser inserts it there.
	inside := elIndex == textNode ||
		t.openElements.size() > rootDepth ||
		(rootIsOpen && poppedInnerRoot)
	if inside {
		return rootDepth
	}
	return -1
}

// outputForeignContentRootName returns the outermost foreign root the policy has
// actually emitted, if known.
func (t *tagBalancer) outputForeignContentRootName() (string, bool) {
	if policy, ok := t.underlying.(pushedOutTablePolicy); ok {
		return policy.outputForeignContentRootName()
	}
	return "", false
}

// outputStartTagUsesForeignContentRules reports whether the current output
// context applies foreign rules to this tag.
func (t *tagBalancer) outputStartTagUsesForeignContentRules(elementName string, attrs []string) bool {
	if policy, ok := t.underlying.(pushedOutTablePolicy); ok {
		return policy.outputStartTagUsesForeignContentRules(elementName, attrs)
	}
	return false
}

// outputTemplateStartTagUsesForeignContentRules reports whether retained template
// contents apply foreign rules to this start.
func (t *tagBalancer) outputTemplateStartTagUsesForeignContentRules(elementName string, attrs []string) bool {
	if policy, ok := t.underlying.(pushedOutTablePolicy); ok {
		return policy.outputTemplateStartTagUsesForeignContentRules(elementName, attrs)
	}
	return false
}

// outputStartTagUsesHTMLIntegrationPointRules reports whether output handles this
// HTML start at a foreign integration point.
func (t *tagBalancer) outputStartTagUsesHTMLIntegrationPointRules(elementName string, attrs []string) bool {
	if policy, ok := t.underlying.(pushedOutTablePolicy); ok {
		return policy.outputStartTagUsesHtmlIntegrationPointRules(elementName, attrs)
	}
	return false
}

// outputContainerIsParagraph reports whether an HTML form start must close a
// policy-produced paragraph.
func (t *tagBalancer) outputContainerIsParagraph() bool {
	if policy, ok := t.underlying.(openTagOutputPolicy); ok {
		if parentName, has := policy.outputContainerElementName(); has {
			return parentName == "p"
		}
	}
	return false
}

// outputContainerIsAnchor reports whether an HTML start must close a
// policy-produced link.
func (t *tagBalancer) outputContainerIsAnchor() bool {
	if policy, ok := t.underlying.(openTagOutputPolicy); ok {
		if parentName, has := policy.outputContainerElementName(); has {
			return parentName == "a"
		}
	}
	return false
}

// pushedOutTablePolicy returns the pushed-out-table operations supported by the
// current policy.
func (t *tagBalancer) pushedOutTablePolicy() pushedOutTablePolicy {
	if policy, ok := t.underlying.(pushedOutTablePolicy); ok && policy.supportsPushedOutTableOperations() {
		return policy
	}
	return nil
}

// openElement opens one logical element, suppressing unsafe table structure if
// needed.
func (t *tagBalancer) openElement(inputElementIndex int, attrs []string) int {
	return t.openElementImplied(inputElementIndex, attrs, false)
}

// openElementImplied opens one logical element, optionally treating an implied
// table as part of the structure below a synthetic table that the policy did
// not emit.
func (t *tagBalancer) openElementImplied(inputElementIndex int, attrs []string, implied bool) int {
	inputElementName := tbMeta.metadata.canonNameForIndex(inputElementIndex)
	policy := t.pushedOutTablePolicy()
	if policy != nil && t.shouldSuppressTablePartWithTable(inputElementIndex, implied) {
		policy.openTagWithoutOutput(inputElementName, attrs)
		return noOutputElement
	}
	if policy != nil && inputElementIndex != tbMeta.tableTag &&
		tbMeta.tableParts.get(inputElementIndex) &&
		t.outputTableContextForStart() == -1 {
		policy.openTablePartWithInheritedTextGate(inputElementName, attrs)
	} else {
		t.underlying.openTag(inputElementName, attrs)
	}
	return t.outputElementIndexForLastOpenTag(inputElementIndex)
}

// shouldSuppressTablePart reports whether the nearest logical table was not
// re-opened in the output, making an emitted row, cell, section or column
// invalid there.
func (t *tagBalancer) shouldSuppressTablePart(elIndex int) bool {
	return t.shouldSuppressTablePartWithTable(elIndex, false)
}

// shouldSuppressTablePartWithTable is shouldSuppressTablePart, with the table
// itself included when includeTable says so.
func (t *tagBalancer) shouldSuppressTablePartWithTable(elIndex int, includeTable bool) bool {
	if (elIndex == tbMeta.tableTag && !includeTable) || !tbMeta.tableParts.get(elIndex) {
		return false
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if includeTable && t.openElements.get(i) == tbMeta.templateTag {
			return false
		}
		if t.outputTableUnavailable.get(i) {
			return true
		}
		if t.openElements.get(i) == tbMeta.tableTag {
			outputElement := t.outputElements.get(i)
			return t.sentToUnderlying.get(i) &&
				outputElement != noOutputElement &&
				outputElement != tbMeta.tableTag &&
				outputElement != tbMeta.templateTag &&
				!t.outputElementsInForeignContent.get(i) &&
				!(t.outputElementsStartForeignContent.get(i) && t.isOutputInForeignContent())
		}
		if t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
			t.outputElements.get(i) == tbMeta.tableTag &&
			!t.outputElementsInForeignContent.get(i) {
			return false
		}
	}
	return false
}

// hasUnavailableOutputlessTable reports whether an unavailable logical table
// also emitted no element.
func (t *tagBalancer) hasUnavailableOutputlessTable() bool {
	for i := t.outputTableUnavailable.nextSetBit(0); i >= 0; i = t.outputTableUnavailable.nextSetBit(i + 1) {
		if t.outputElements.get(i) == noOutputElement {
			return true
		}
	}
	return false
}

// hasOutputlessTemplateAbove reports whether a dropped or renamed template
// separates an output table.
func (t *tagBalancer) hasOutputlessTemplateAbove(tableContext int) bool {
	for i := t.openElements.size() - 1; i > tableContext; i-- {
		if t.openElements.get(i) == tbMeta.templateTag &&
			t.outputElements.get(i) != tbMeta.templateTag {
			return true
		}
	}
	return false
}

// hasDroppedTemplateAbove reports whether policy suppressed a template that
// still affects input parsing.
func (t *tagBalancer) hasDroppedTemplateAbove(stackIndex int) bool {
	for i := t.openElements.size() - 1; i > stackIndex; i-- {
		if t.openElements.get(i) == tbMeta.templateTag &&
			t.outputElements.get(i) == noOutputElement {
			return true
		}
	}
	return false
}

// prepareForContent prepares the stack for content of the given element index,
// resuming queued formatting.
func (t *tagBalancer) prepareForContent(elIndex int) bool {
	return t.prepareForContentResume(elIndex, true)
}

// prepareForContentResume prepares the stack for content of the given element
// index, resuming queued formatting when resumeFormatting says so.
func (t *tagBalancer) prepareForContentResume(elIndex int, resumeFormatting bool) bool {
	return t.prepareForContentImplied(elIndex, resumeFormatting, false)
}

// prepareForContentImplied prepares the stack for content of the given element
// index; impliedTableEscapesSyntheticSelect says whether an implied table
// escapes a synthetic select list item context.
func (t *tagBalancer) prepareForContentImplied(
	elIndex int, resumeFormatting, impliedTableEscapesSyntheticSelect bool) bool {
	return t.prepareForContentBoundary(
		elIndex, resumeFormatting, impliedTableEscapesSyntheticSelect,
		t.forwardedForeignRootBoundary(elIndex))
}

// prepareForContentBoundary prepares the stack for content of the given element
// index; foreignRootBoundary is the depth of the forwarded foreign root that
// contains it, judged once for the content and kept while containers close for
// it.
func (t *tagBalancer) prepareForContentBoundary(
	elIndex int, resumeFormatting, impliedTableEscapesSyntheticSelect bool,
	foreignRootBoundary int) bool {
	return t.prepareForContentCore(
		elIndex, resumeFormatting, impliedTableEscapesSyntheticSelect,
		foreignRootBoundary, true)
}

// retireOutputlessImpliedListBeforeContent retires a browser-invisible list
// inferred for the preceding output item.
func (t *tagBalancer) retireOutputlessImpliedListBeforeContent() {
	top := t.openElements.size() - 1
	if top != t.outputlessImpliedListAfterEmittedItem {
		return
	}
	if top < 0 || t.inputElementSerials.get(top) != 0 ||
		!t.sentToUnderlying.get(top) || t.pushedOut.get(top) ||
		t.outputElements.get(top) != noOutputElement {
		t.outputlessImpliedListAfterEmittedItem = -1
		return
	}
	element := t.openElements.get(top)
	if element == tbMeta.ulTag || element == tbMeta.olTag {
		if policy, ok := t.underlying.(openTagOutputPolicy); ok {
			if container, has := policy.outputContainerElementName(); has && container == "li" {
				// A nested item start already ended that output item for a
				// browser.  Keep the logical list so later content gets its own
				// item too.
				t.outputlessImpliedListAfterEmittedItem = -1
				return
			}
		}
		// The inferred list established no output context.  Leaving it open
		// makes later content behave as its next item only on a subsequent
		// pass, after an emitted free item causes the same inference again.
		t.closeStackFrom(top, element)
	}
}

// closeFreeOutputItemBeforeSibling closes a free output item before a dropped
// list implies its sibling.
func (t *tagBalancer) closeFreeOutputItemBeforeSibling(elIndex int) {
	item := t.outputListItemAfterClosedSelect
	if item < 0 || item >= t.openElements.size() {
		return
	}
	policy, ok := t.underlying.(openTagOutputPolicy)
	if !ok {
		return
	}
	if container, has := policy.outputContainerElementName(); !has || container != "li" {
		return
	}
	if !t.sentToUnderlying.get(item) || t.pushedOut.get(item) ||
		t.outputElements.get(item) != tbMeta.liTag ||
		t.outputElementsInForeignContent.get(item) {
		return
	}
	container := t.containerIndex()
	if container < 0 {
		return
	}
	list := t.openElements.get(container)
	if list != tbMeta.ulTag && list != tbMeta.olTag {
		return
	}
	impliesItem := elIndex == tbMeta.liTag
	implied := tbMeta.metadata.impliedElementList(list, elIndex)
	for i := 0; !impliesItem && i < len(implied); i++ {
		impliesItem = implied[i] == tbMeta.liTag
	}
	if impliesItem {
		t.closeListItemForStart(item)
	}
}

// closeListItemForStart closes an item while marking its formatting as
// raw-text-sensitive.
func (t *tagBalancer) closeListItemForStart(item int) {
	t.currentStartClosedListItem = true
	wasClosingListItemForStart := t.closingListItemForStart
	t.closingListItemForStart = true
	t.closeStackFrom(item, tbMeta.liTag)
	t.closingListItemForStart = wasClosingListItemForStart
}

// prepareForContentCore prepares the stack for content of the given element
// index, opening implied elements and closing those that cannot contain it.
//
// foreignRootBoundary is the depth of the forwarded foreign root that contains
// the content, judged once and kept while containers close for it.
// mayCloseOpenListItem is false when preparation re-enters itself, which a
// browser's one walk down the stack for a list item start tag does not do: the
// barriers that walk honoured may have closed since.
func (t *tagBalancer) prepareForContentCore(
	elIndex int, resumeFormatting, impliedTableEscapesSyntheticSelect bool,
	foreignRootBoundary int, mayCloseOpenListItem bool) bool {
	mayOpenAtNestingLimit := true
	retiredFormattingForImplicitOutputTable := false
	if elIndex == textNode && t.hasOutputlessTableWithEmittedPartsInScope() {
		tablePolicy := t.pushedOutTablePolicy()
		if tablePolicy != nil && !tablePolicy.isSuppressingText() {
			textContainer := t.containerIndex()
			if textContainer >= 0 &&
				tbMeta.tableContext.get(t.openElements.get(textContainer)) &&
				t.textIsInLoneHTMLForeignObjectPassthrough(textContainer) {
				// The output has no physical table insertion mode.  Leave text
				// in this standalone integration point instead of
				// foster-parenting it only when the bare parts came directly
				// from the input.
				return true
			}
			maskedTableContext := t.tableContextMaskedForText()
			if maskedTableContext >= 0 {
				t.pushOutTable(maskedTableContext)
			}
		}
	}
	impliedTableEscapesSyntheticSelect = impliedTableEscapesSyntheticSelect ||
		(elIndex == tbMeta.colTag && t.isInSyntheticSelectListItemContext())
	// The flags and the marked-table checks are cheap and usually false; the
	// scan of the whole stack for an output scope boundary comes last.
	if elIndex != textNode && tbMeta.tableParts.get(elIndex) &&
		((t.outputlessTablePartsMayBeOpen &&
			t.outputlessTablePartsOpenedAtEvent != t.openTagEvent) ||
			t.hasPushedOutputlessTableWithEmittedParts() ||
			t.hasNestedOutputlessTableInCaptionWithEmittedParts()) &&
		t.outputAllowsImplicitTableReturn() {
		retiredFormattingForImplicitOutputTable = t.retireFormattingAboveImplicitOutputTable()
	}
	if !t.pushedOut.isEmpty() && elIndex != textNode && tbMeta.tableParts.get(elIndex) {
		t.returnToPushedOutTable(elIndex)
	}
	if elIndex != textNode && elIndex != tbMeta.tableTag && tbMeta.tableParts.get(elIndex) {
		preserveOuterOutputlessTableParts := t.hasNestedUnavailableTableAboveEmittedOutputlessTable()
		t.returnToTableContext(elIndex)
		container := t.containerIndex()
		if container >= 0 &&
			tbMeta.tableContext.get(t.openElements.get(container)) &&
			!t.hasUnavailableInputTableInScope() {
			// A table part clears a browser's stack back to the table context,
			// which pops any element forwarded inside it that has no entry
			// here.  A table the policy dropped or renamed establishes no such
			// context in the output, and its logical parts keep the older
			// path.
			t.closePassthroughsInside(container, true)
		}
		top := t.effectiveContainer(elIndex, container)
		implied := tbMeta.metadata.impliedElementList(top, elIndex)
		if !preserveOuterOutputlessTableParts && len(implied) != 0 &&
			implied[0] == tbMeta.tableTag &&
			(container < 0 || !t.canHold(elIndex, top, container)) {
			// A dropped raw-text container cannot hide an emitted paragraph
			// from the implied table that the output parser will place beside
			// it.  A dropped template is not such a container: the part under it
			// is judged where the template stood, and its own content is the
			// part's, so suppressing it would delete the text of a caption the
			// policy keeps (#492, item 2).
			if container >= 0 && !t.isDroppedTemplate(container) &&
				t.outputElements.get(container) == noOutputElement &&
				t.contentIsSkippable(tbMeta.metadata.canonNameForIndex(t.openElements.get(container))) {
				t.droppedSkippableDepth++
				t.closeStackFrom(container, t.openElements.get(container))
			}
			// An orphan table part still needs its table wrapper, but that table
			// must close containers such as p before any of its structure
			// opens.
			mayOpenAtNestingLimit = t.prepareForContentImplied(
				tbMeta.tableTag, false, impliedTableEscapesSyntheticSelect) && mayOpenAtNestingLimit
		}
	}
	// Push an open table out of the way before anything below asks what
	// contains the content: a browser puts content a table cannot hold in front
	// of the table, so what contains the table contains the content, and it is
	// what decides which elements are implied and what must close.
	if t.needsFosterParenting(elIndex, foreignRootBoundary) {
		tableIndex := t.containerIndex()
		t.pushOutTable(tableIndex)
	}

	// A browser's list item start tag closes an open list item before it
	// inserts the new one, walking down its stack past the formatting elements
	// open inside that item, so the two items are siblings and the formatting
	// is reconstructed inside the second.  Without this the containment
	// metadata answered the open formatting element with a fresh list inside
	// it, and each following item nested one level deeper (#492).
	closedListItemForStart := false
	if elIndex == tbMeta.liTag && mayCloseOpenListItem &&
		!t.contentGoesIntoRawTextElement() &&
		!t.listItemStartPoppedForwardedForeignRoot() {
		itemToClose := t.listItemToCloseForStart(foreignRootBoundary)
		if itemToClose >= 0 {
			t.closeListItemForStart(itemToClose)
			closedListItemForStart = true
		}
	}

	// Content that goes into a forwarded SVG or MathML root is contained by the
	// foreign element, or the integration point, inside that root, not by the
	// HTML entries below it: those imply nothing for it, so it is judged as in a
	// fresh body, where a list item or an option still gets the list or select
	// it must never be emitted without, and closing stops at the root.
	// Formatting still resumes for it below, as a browser reconstructs it at an
	// integration point.
	stackDepthBeforeImpliedElements := t.openElements.size()
	{
		container := t.containerIndex()
		top := tbMeta.bodyTag
		if container >= foreignRootBoundary {
			top = t.effectiveContainer(elIndex, container)
		}
		if closedListItemForStart {
			if policy, ok := t.underlying.(openTagOutputPolicy); ok {
				if policy.hasOpenHTMLList() || t.outputlessListIsCurrentContainer() {
					// The list-item start algorithm inserts the new item at the
					// current insertion point after popping the prior item, even
					// if non-special elements sit between that point and the
					// list.
					top = tbMeta.ulTag
				} else {
					outputContainer := t.outputContainerIndex()
					if outputContainer != tbMeta.unrecognizedTag {
						top = outputContainer
					} else {
						top = tbMeta.bodyTag
					}
				}
			}
		}
		// Open implied elements, such as list-items and table cells & rows.
		impliedElIndices := tbMeta.metadata.impliedElementList(top, elIndex)
		if len(impliedElIndices) != 0 {
			startPos := 0
			for i, impliedElIndex := range impliedElIndices {
				if impliedElIndex == top {
					startPos = i + 1
					break
				}
			}

			// An option can imply a select where the current table context
			// cannot contain one, for example after a colgroup.  Prepare that
			// implied select like an explicit start tag, then recompute the
			// path after it has closed or pushed out the table.
			if startPos < len(impliedElIndices) &&
				impliedElIndices[startPos] == tbMeta.selectTag &&
				top == tbMeta.colgroupTag &&
				container >= 0 &&
				t.openElements.get(container) != tbMeta.colgroupTag &&
				t.retireMappedOutputContainer(tbMeta.colgroupTag) {
				container = t.containerIndex()
				if container < foreignRootBoundary {
					top = tbMeta.bodyTag
				} else {
					top = t.effectiveContainer(elIndex, container)
				}
				impliedElIndices = tbMeta.metadata.impliedElementList(top, elIndex)
				startPos = startAfter(impliedElIndices, top)
			}
			// The select has to fit where the option's output goes.  An entry
			// the policy dropped, a cell, a caption, a template or any other
			// element, is no container in the output: what holds the option
			// there is the nearest entry below with output, and if that is
			// table structure, which holds no select, the table is pushed out
			// from there, as a browser foster-parents the select before the
			// table, while the dropped entries stay where they are, so that the
			// cell's end tag still closes the option it holds (#492).  A
			// container the policy renamed into table structure is closed
			// instead, since the select cannot go inside it either.
			outputTableEntry := -1
			if startPos < len(impliedElIndices) &&
				impliedElIndices[startPos] == tbMeta.selectTag &&
				container >= 0 &&
				t.sentToUnderlying.get(container) {
				below := container
				for below >= 0 && t.outputElements.get(below) == noOutputElement &&
					t.sentToUnderlying.get(below) {
					below--
				}
				// The scan stops at the select's own logical list item too,
				// which has no output and is not the policy's.
				if below >= 0 && !t.pushedOut.get(below) &&
					t.outputElements.get(below) != noOutputElement &&
					tbMeta.tableContext.get(t.outputElements.get(below)) {
					outputTableEntry = below
				}
			}
			if startPos < len(impliedElIndices) &&
				impliedElIndices[startPos] == tbMeta.selectTag &&
				container >= 0 &&
				(outputTableEntry >= 0 || !t.canHold(tbMeta.selectTag, top, container)) {
				if outputTableEntry < 0 {
					mayOpenAtNestingLimit = t.prepareForContentImplied(
						tbMeta.selectTag, false, impliedTableEscapesSyntheticSelect) && mayOpenAtNestingLimit
				} else if outputTableEntry < container ||
					tbMeta.tableContext.get(t.openElements.get(outputTableEntry)) {
					t.pushOutTable(outputTableEntry)
				} else {
					t.closeStackFrom(container, t.openElements.get(container))
				}
				container = t.containerIndex()
				if container < foreignRootBoundary {
					top = tbMeta.bodyTag
				} else {
					top = t.effectiveContainer(elIndex, container)
				}
				impliedElIndices = tbMeta.metadata.impliedElementList(top, elIndex)
				startPos = startAfter(impliedElIndices, top)
			}

			for i := startPos; i < len(impliedElIndices); i++ {
				impliedElIndex := impliedElIndices[i]
				// The containment metadata answers most children of a select
				// with a list item, so that they nest inside the select the way
				// a browser nests their text instead of closing it.  No browser
				// creates that element.  Below a policy it stays on this stack
				// as the container but is never sent, so it needs no room in
				// the output: a policy that allowed li emitted
				// <select><li>x</li></select>, the next pass wrapped that li in
				// a ul and the ul in a li without bound, and the emitted li
				// bounded the select end tag's scope search, so text after
				// </select> landed inside the select (#492).  A receiver with
				// no policy to drop it would serialize it, so it is skipped
				// there.  So is the item for an element beside a pushed-out
				// table: retaining it on the logical stack can hide the select
				// from its explicit end tag on a second sanitization.  Likewise,
				// an item implied under an outputless list while an output
				// select is open is ignored by the browser, so it remains
				// logical-only instead of serializing an element that a second
				// pass would put outside the select (#494).
				syntheticSelectListItem := top == tbMeta.selectTag && impliedElIndex == tbMeta.liTag
				keepsSyntheticSelectListItem := syntheticSelectListItem &&
					t.pushedOutTablePolicy() != nil &&
					(elIndex == textNode || !t.pushedTableRequiresSelectEscape())
				ignoredImpliedListItemInOutputSelect := !syntheticSelectListItem &&
					impliedElIndex == tbMeta.liTag &&
					t.outputlessListIsCurrentContainer() &&
					t.hasOpenHTMLOutputSelect()
				keepsLogicalOnlyListItem := keepsSyntheticSelectListItem || ignoredImpliedListItemInOutputSelect
				physicalListItemFits := impliedElIndex == tbMeta.liTag &&
					!t.pushedOut.isEmpty() &&
					t.isInsideItemOpenedAfterListItemStart() &&
					t.outputDepth() < t.nestingLimit
				if !keepsLogicalOnlyListItem && !physicalListItemFits &&
					t.effectiveNestingDepth() >= t.nestingLimit {
					mayOpenAtNestingLimit = false
					break
				}
				if syntheticSelectListItem && !keepsSyntheticSelectListItem {
					continue
				}
				attrs := []string{}
				suppressMappedImpliedTemplate := false
				if impliedElIndex == tbMeta.tableTag {
					outputTableContext := t.outputTableContextForStart()
					if outputTableContext >= 0 && t.hasOutputlessTemplateAbove(outputTableContext) {
						t.preparePolicyStartInOutputTable("table", attrs)
					} else if !t.preparingPreparedPolicyStart &&
						(t.hasOpenHTMLOutputTemplate() || impliedTableEscapesSyntheticSelect) {
						if formPolicy, ok := t.underlying.(formPointerPolicy); ok &&
							t.pushedOutTablePolicy() != nil {
							preparedOutputName, emitted := formPolicy.prepareForStartTag("table", attrs)
							suppressMappedImpliedTemplate = emitted &&
								canonicalElementName(preparedOutputName) == "template"
						}
					}
					if t.outputContainerIsParagraph() {
						if formPolicy, ok := t.underlying.(formPointerPolicy); ok {
							formPolicy.prepareOutputForHtmlStart("table", attrs)
						}
					}
				}
				suppressedImpliedTable := impliedElIndex == tbMeta.tableTag &&
					t.shouldSuppressTablePartWithTable(impliedElIndex, true)
				if (impliedElIndex == tbMeta.ulTag || impliedElIndex == tbMeta.olTag) &&
					t.outputContainerIsParagraph() {
					if formPolicy, ok := t.underlying.(formPointerPolicy); ok {
						formPolicy.prepareOutputForHtmlStart(
							tbMeta.metadata.canonNameForIndex(impliedElIndex), attrs)
					}
				}
				outputlessImpliedSelect := impliedElIndex == tbMeta.selectTag &&
					t.pushedOutTablePolicy() != nil &&
					t.hasOpenHTMLOutputSelect()
				var outputElementIndex int
				switch {
				case syntheticSelectListItem || ignoredImpliedListItemInOutputSelect:
					outputElementIndex = noOutputElement
				case outputlessImpliedSelect:
					t.pushedOutTablePolicy().openTagWithoutOutputWithInheritedTextGate("select", attrs)
					outputElementIndex = noOutputElement
				case suppressMappedImpliedTemplate:
					if impliedTableEscapesSyntheticSelect {
						t.pushedOutTablePolicy().openTagWithoutOutputOrContent("table", attrs)
					} else {
						t.pushedOutTablePolicy().openTagWithoutOutput("table", attrs)
					}
					outputElementIndex = noOutputElement
				default:
					outputElementIndex = t.openElementImplied(impliedElIndex, attrs, true)
				}
				outputElementIsForeign := t.lastOutputElementUsedForeignContentRules()
				stackIndex := t.openElements.size()
				t.openElements.add(impliedElIndex)
				t.inputElementSerials.add(0)
				t.outputElements.add(outputElementIndex)
				t.resumedFormattingFromListItemStart.clear(stackIndex)
				t.outputlessTablesWithEmittedParts.clear(stackIndex)
				t.pushedMappedTemplateOutputOpen.clear(stackIndex)
				t.suppressedMappedForeignSubtrees.clear(stackIndex)
				t.sentToUnderlying.setBit(stackIndex,
					!syntheticSelectListItem && !ignoredImpliedListItemInOutputSelect)
				t.inputElementsInForeignContent.clear(stackIndex)
				t.outputElementsInForeignContent.setBit(stackIndex, outputElementIsForeign)
				t.outputElementsStartForeignContent.setBit(stackIndex,
					outputElementIndex != noOutputElement &&
						t.lastOutputElementStartsForeignContent(
							tbMeta.metadata.canonNameForIndex(impliedElIndex)))
				t.formPointerTargets.clear(stackIndex)
				t.clearedFormPointerTargets.clear(stackIndex)
				t.staleOutputFormPointerTargets.clear(stackIndex)
				t.impliedInputTables.setBit(stackIndex, impliedElIndex == tbMeta.tableTag)
				t.outputlessImpliedSelects.setBit(stackIndex, outputlessImpliedSelect)
				if impliedElIndex == tbMeta.tableTag &&
					(suppressedImpliedTable ||
						(outputElementIndex != noOutputElement &&
							outputElementIndex != tbMeta.tableTag &&
							outputElementIndex != tbMeta.templateTag)) {
					t.outputTableUnavailable.set(stackIndex)
				}
				t.recordEmittedPartForOutputlessTable(stackIndex+1, outputElementIndex, outputElementIsForeign)
			}
		}
	}
	// Close all the elements that cannot contain the content to open.
	closedPreexistingContainer := false
	for {
		container := t.containerIndex()
		if container < 0 || container < foreignRootBoundary {
			break
		}
		top := t.openElements.get(container)
		// A link ends the link open before it, wherever that is: nested links
		// do not survive a browser's parse, so a table between them cannot stay
		// open either.
		endsLink := t.endsAnOpenLink(elIndex, foreignRootBoundary)
		if !endsLink && t.canContain(elIndex, top, container) {
			break
		}
		if !endsLink && tbMeta.tableContext.get(top) && t.isFosterParented(elIndex) {
			// As above, for a table uncovered by closing what held it.
			t.pushOutTable(container)
			continue
		}
		// Close the container, and with it anything put in front of a table it
		// holds, from the top down.
		closedPreexistingContainer = closedPreexistingContainer ||
			container < stackDepthBeforeImpliedElements
		t.forgetListOutputContextsFrom(container)
		for i := t.openElements.size() - 1; i >= container; i-- {
			unclosed := t.openElements.get(i)
			resumedFromListItemStart := t.resumedFormattingFromListItemStart.get(i)
			t.closePassthroughsInside(i, true)
			if t.shouldSendClose(i) {
				t.underlying.closeTag(tbMeta.metadata.canonNameForIndex(unclosed))
			}
			t.detachOutputlessTableWithEmittedParts(i)
			t.openElements.remove(i)
			t.inputElementSerials.remove(i)
			t.outputElements.remove(i)
			t.resumedFormattingFromListItemStart.clear(i)
			t.sentToUnderlying.clear(i)
			t.inputElementsInForeignContent.clear(i)
			t.outputElementsInForeignContent.clear(i)
			t.outputElementsStartForeignContent.clear(i)
			t.formPointerTargets.clear(i)
			t.clearedFormPointerTargets.clear(i)
			t.staleOutputFormPointerTargets.clear(i)
			t.pushedOut.clear(i)
			t.impliedInputTables.clear(i)
			t.outputlessImpliedSelects.clear(i)
			t.outputTableUnavailable.clear(i)
			t.outputlessTablesWithEmittedParts.clear(i)
			t.pushedMappedTemplateOutputOpen.clear(i)
			t.suppressedMappedForeignSubtrees.clear(i)
			if tbMeta.metadata.resumableElement(unclosed) && unclosed != elIndex {
				t.queueForResumptionFromListStart(unclosed, resumedFromListItemStart)
			}
		}
	}

	// Closing a container can uncover a context that needs a different implied
	// path.  For example, after a thead closes for a col, the table below it
	// needs to imply a colgroup.  Re-run preparation from that new top before
	// resuming formatting elements.
	if closedPreexistingContainer {
		mayOpenAtNestingLimit = t.prepareForContentCore(
			elIndex, false, impliedTableEscapesSyntheticSelect,
			foreignRootBoundary, false) && mayOpenAtNestingLimit
	}

	if retiredFormattingForImplicitOutputTable {
		resumeFormatting = false
	}
	formattingWaitsUntilAfterRawText := !t.toResumeInReverse.isEmpty() &&
		t.resumeOnlyOutsideRawText.getLast() != 0
	if formattingWaitsUntilAfterRawText &&
		elIndex != textNode && elIndex != tbMeta.unrecognizedTag &&
		writtenAsRawTextElement(elIndex) {
		// A browser does not reconstruct formatting for an element whose content
		// it reads as text: the element is inserted beside the formatting, which
		// is reconstructed again for the text after it.
		resumeFormatting = false
	}
	resumed := false
	// Formatting is not reconstructed inside an element whose content a browser
	// reads as text, such as textarea or style: a tag written inside it would
	// come out as that element's text (#492).  Asked once: nothing the loop
	// opens is such an element.
	intoRawTextElement := resumeFormatting && !t.toResumeInReverse.isEmpty() &&
		formattingWaitsUntilAfterRawText && t.contentGoesIntoRawTextElement()
	for resumeFormatting && !t.insertionPointIsInForeignContent &&
		!intoRawTextElement && !t.toResumeInReverse.isEmpty() {
		toResume := t.toResumeInReverse.getLast()
		nOpen := t.openElements.size()
		// If toResume can contain elIndex AND the top of the stack can contain
		// toResume, then we push toResume.  A link is not resumed around another
		// link, or where one is open: a browser ends a link when the next
		// begins, and nested links do not survive a browser's parse, so the
		// output would not read back as written.
		//
		// The resumed element has to hold the content directly.  One that would
		// need a wrapper implied inside it, such as the list around a list item,
		// stays queued for the content inside the tag, where a browser
		// reconstructs it.  Resuming it here put it inside the wrapper already
		// implied for the tag and then implied that wrapper again.
		if (nOpen == 0 ||
			(t.canContain(toResume, t.openElements.get(nOpen-1), nOpen) &&
				// And directly: one that would need a wrapper implied between
				// the container and it, such as the item a list gives its
				// content, is left queued for the content that implies that
				// wrapper, which is where a browser puts it.  Once the nesting
				// limit prevents emitting it, keeping the logical formatting
				// entry costs no output wrapper and preserves the stack seen by
				// a later dynamic limit change.
				(t.effectiveNestingDepth() >= t.nestingLimit ||
					len(tbMeta.metadata.impliedElementList(t.openElements.get(nOpen-1), toResume)) == 0))) &&
			t.canContain(elIndex, toResume, nOpen) &&
			t.canHold(elIndex, toResume, nOpen) &&
			!(toResume == tbMeta.aTag &&
				(elIndex == tbMeta.aTag || t.hasOpenLinkInFormattingScope(foreignRootBoundary))) {
			resumesFromListItemStart := t.resumeOnlyOutsideRawText.getLast() != 0
			t.toResumeInReverse.removeLast()
			t.resumeOnlyOutsideRawText.removeLast()
			outputElementIndex := noOutputElement
			sent := t.effectiveNestingDepth() < t.nestingLimit
			if sent {
				attrs := []string{}
				inputName := tbMeta.metadata.canonNameForIndex(toResume)
				if t.preparePolicyStartInOutputTable(inputName, attrs) {
					t.pushedOutTablePolicy().openTagWithoutOutput(inputName, attrs)
				} else {
					outputElementIndex = t.openElement(toResume, attrs)
				}
			}
			outputElementIsForeign := sent && t.lastOutputElementUsedForeignContentRules()
			stackIndex := t.openElements.size()
			t.openElements.add(toResume)
			t.inputElementSerials.add(0)
			t.outputElements.add(outputElementIndex)
			t.resumedFormattingFromListItemStart.setBit(stackIndex, resumesFromListItemStart)
			t.outputlessTablesWithEmittedParts.clear(stackIndex)
			t.outputlessImpliedSelects.clear(stackIndex)
			t.pushedMappedTemplateOutputOpen.clear(stackIndex)
			t.suppressedMappedForeignSubtrees.clear(stackIndex)
			t.sentToUnderlying.setBit(stackIndex, sent)
			t.inputElementsInForeignContent.clear(stackIndex)
			t.outputElementsInForeignContent.setBit(stackIndex, outputElementIsForeign)
			t.outputElementsStartForeignContent.setBit(stackIndex,
				sent && outputElementIndex != noOutputElement &&
					t.lastOutputElementStartsForeignContent(
						tbMeta.metadata.canonNameForIndex(toResume)))
			t.formPointerTargets.clear(stackIndex)
			t.clearedFormPointerTargets.clear(stackIndex)
			t.staleOutputFormPointerTargets.clear(stackIndex)
			t.impliedInputTables.clear(stackIndex)
			t.outputlessImpliedSelects.clear(stackIndex)
			resumed = true
		} else {
			break
		}
	}
	if resumed {
		mayOpenAtNestingLimit = t.prepareForContentCore(
			elIndex, false, impliedTableEscapesSyntheticSelect,
			foreignRootBoundary, false) && mayOpenAtNestingLimit
	}
	return mayOpenAtNestingLimit
}

// startAfter returns the index after the first entry of impliedElIndices that
// equals top, or 0 if there is none.
func startAfter(impliedElIndices []int, top int) int {
	for i, impliedElIndex := range impliedElIndices {
		if impliedElIndex == top {
			return i + 1
		}
	}
	return 0
}

// retirePendingUnrecognizedHTMLTextElement ends an HTML text element whose
// case-sensitive input name was not parsed as one.  A browser treats the
// serialized name case-insensitively, so any later tag would otherwise be
// swallowed as text on the next parse.
func (t *tagBalancer) retirePendingUnrecognizedHTMLTextElement() {
	if !t.hasPendingUnrecognizedHTMLTextElement {
		return
	}
	pending := t.pendingUnrecognizedHTMLTextElement
	t.pendingUnrecognizedHTMLTextElement = ""
	t.hasPendingUnrecognizedHTMLTextElement = false
	if passthrough := t.indexOfPassthroughNamed(pending); passthrough >= 0 {
		t.closePassthrough(passthrough, true)
	}
}

// queueForResumption queues a formatting element to reconstruct later, keeping
// at most three of a name as a browser's list of active formatting elements
// does: its Noah's Ark clause drops the earliest of four alike.  Without that
// bound one list item after another closing over the same open formatting
// element grew the output by a level each time (#492).  The queue holds the
// innermost first, so the earliest is the last of the alike.
func (t *tagBalancer) queueForResumption(elIndex int) {
	t.queueForResumptionFromListStart(elIndex, false)
}

// queueForResumptionFromListStart queues formatting and retains whether
// raw-text starts must precede it.
func (t *tagBalancer) queueForResumptionFromListStart(elIndex int, resumedFromListItemStart bool) {
	alike := 0
	earliest := -1
	for i := t.toResumeInReverse.size() - 1; i >= 0; i-- {
		if t.toResumeInReverse.get(i) == elIndex {
			alike++
			if earliest < 0 {
				earliest = i
			}
		}
	}
	if alike >= 3 {
		t.toResumeInReverse.remove(earliest)
		t.resumeOnlyOutsideRawText.remove(earliest)
	}
	t.toResumeInReverse.add(elIndex)
	if t.closingListItemForStart || resumedFromListItemStart {
		t.resumeOnlyOutsideRawText.add(1)
	} else {
		t.resumeOnlyOutsideRawText.add(0)
	}
}

// forgetQueuedFormatting drops the innermost queued formatting element with
// this index, if any.
func (t *tagBalancer) forgetQueuedFormatting(elIndex int) {
	for i := t.toResumeInReverse.size() - 1; i >= 0; i-- {
		if t.toResumeInReverse.get(i) == elIndex {
			t.toResumeInReverse.remove(i)
			t.resumeOnlyOutsideRawText.remove(i)
			return
		}
	}
}

// retireContainerForUnemittedListChild closes an output wrapper whose required
// child did not fit the limit.
func (t *tagBalancer) retireContainerForUnemittedListChild(child int) {
	if child != tbMeta.liTag && child != tbMeta.optionTag {
		return
	}
	container := t.containerIndex()
	if container < 0 {
		return
	}
	element := t.openElements.get(container)
	if (child == tbMeta.optionTag && element == tbMeta.selectTag) ||
		(child == tbMeta.liTag && (element == tbMeta.ulTag || element == tbMeta.olTag)) {
		t.closeStackFrom(container, element)
	}
}

// hasDroppedTableInSyntheticSelectListItemContext reports whether an outputless
// table is nested under the select's synthetic li.
func (t *tagBalancer) hasDroppedTableInSyntheticSelectListItemContext() bool {
	n := t.openElements.size()
	return n >= 3 &&
		t.openElements.get(n-1) == tbMeta.tableTag &&
		t.outputElements.get(n-1) == noOutputElement &&
		t.openElements.get(n-2) == tbMeta.liTag &&
		t.outputElements.get(n-2) == noOutputElement &&
		t.openElements.get(n-3) == tbMeta.selectTag &&
		t.outputElements.get(n-3) == tbMeta.selectTag &&
		t.sentToUnderlying.get(n-3) &&
		!t.pushedOut.get(n-3)
}

// isInSyntheticSelectListItemContext reports whether the canned implied list
// item is still below an HTML select.
func (t *tagBalancer) isInSyntheticSelectListItemContext() bool {
	for i := t.openElements.size() - 1; i > 0; i-- {
		element := t.openElements.get(i)
		if element == tbMeta.tableTag || element == tbMeta.templateTag ||
			element == tbMeta.tdTag || element == tbMeta.thTag {
			return false
		}
		if element == tbMeta.liTag &&
			t.outputElements.get(i) == noOutputElement &&
			t.openElements.get(i-1) == tbMeta.selectTag &&
			t.outputElements.get(i-1) == tbMeta.selectTag &&
			t.sentToUnderlying.get(i-1) &&
			!t.pushedOut.get(i-1) {
			return true
		}
	}
	return false
}

// hasOpenHTMLOutputTable reports whether the serialized output still has an
// HTML table open.
func (t *tagBalancer) hasOpenHTMLOutputTable() bool {
	if t.policyOnlyFormTableContext() != -1 {
		return true
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
			t.outputElements.get(i) == tbMeta.tableTag &&
			!t.outputElementsInForeignContent.get(i) {
			return true
		}
	}
	return false
}

// outputlessListIsCurrentContainer reports whether the current logical
// container is a list absent from output.
func (t *tagBalancer) outputlessListIsCurrentContainer() bool {
	container := t.containerIndex()
	if container < 0 || !t.sentToUnderlying.get(container) ||
		t.pushedOut.get(container) ||
		t.outputElements.get(container) != noOutputElement {
		return false
	}
	element := t.openElements.get(container)
	return element == tbMeta.ulTag || element == tbMeta.olTag
}

// hasOpenHTMLOutputSelect reports whether the current serialized-output scope
// has an HTML select open.
func (t *tagBalancer) hasOpenHTMLOutputSelect() bool {
	if policy, ok := t.underlying.(openTagOutputPolicy); ok {
		return policy.hasOpenHTMLSelect()
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) ||
			t.outputElementsInForeignContent.get(i) {
			continue
		}
		outputElement := t.outputElements.get(i)
		if outputElement == tbMeta.templateTag {
			return false
		}
		if outputElement == tbMeta.selectTag {
			return true
		}
	}
	return false
}

// exitsHTMLSelect reports whether a start token exits the HTML in-select
// insertion mode.
func exitsHTMLSelect(canonElementName string) bool {
	return canonElementName == "input" ||
		canonElementName == "keygen" ||
		canonElementName == "select" ||
		canonElementName == "textarea"
}

// hasOpenHTMLInputSelect reports whether a real input select makes a form start
// browser-ignored.
func (t *tagBalancer) hasOpenHTMLInputSelect() bool {
	return t.htmlInputSelectIsOpen
}

// syncOutputSelectState records output-select closure that happened in the
// preceding event.
func (t *tagBalancer) syncOutputSelectState() {
	outputSelectIsOpen := t.hasOpenHTMLOutputSelect()
	if t.outputSelectWasOpen && !outputSelectIsOpen {
		freeItem := t.freeOutputListItemBelow(t.openElements.size())
		if freeItem >= 0 {
			t.outputListItemAfterClosedSelect = freeItem
		}
	}
	t.outputSelectWasOpen = outputSelectIsOpen
	if t.outputSelectHasText && !outputSelectIsOpen {
		t.outputSelectHasText = false
	}
}

// closeOpenHTMLOptionForStart closes an output option that the next option
// start makes its sibling.
func (t *tagBalancer) closeOpenHTMLOptionForStart(elIndex int) {
	if elIndex != tbMeta.optionTag {
		return
	}
	if t.closeHTMLOutputContainer(tbMeta.optionTag) {
		return
	}
	if !t.hasOpenHTMLOutputSelect() {
		return
	}
	option := -1
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) {
			continue
		}
		if t.outputElementsInForeignContent.get(i) {
			return
		}
		outputElement := t.outputElements.get(i)
		if outputElement == tbMeta.templateTag {
			return
		}
		if outputElement == tbMeta.optionTag && option < 0 {
			option = i
		} else if outputElement == tbMeta.selectTag {
			closeFrom := -1
			if option >= 0 && option+1 < t.openElements.size() {
				onlyTableContextAbove := true
				for j, n := option+1, t.openElements.size(); j < n; j++ {
					stackedOutputElement := t.outputElements.get(j)
					if !t.sentToUnderlying.get(j) ||
						t.pushedOut.get(j) ||
						stackedOutputElement == noOutputElement ||
						t.outputElementsInForeignContent.get(j) ||
						!tbMeta.tableContext.get(stackedOutputElement) {
						onlyTableContextAbove = false
						break
					}
				}
				if onlyTableContextAbove {
					closeFrom = option
				}
			}
			if closeFrom >= 0 {
				t.closeStackFrom(closeFrom, t.openElements.get(closeFrom))
			}
			return
		}
	}
}

// closeHTMLOutputContainer closes the stacked entry for the current HTML output
// container.
func (t *tagBalancer) closeHTMLOutputContainer(element int) bool {
	policy, ok := t.underlying.(openTagOutputPolicy)
	if !ok {
		return false
	}
	if container, has := policy.outputContainerElementName(); !has ||
		tbMeta.metadata.canonNameForIndex(element) != container {
		return false
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) {
			continue
		}
		if t.outputElementsInForeignContent.get(i) {
			return false
		}
		outputElement := t.outputElements.get(i)
		if outputElement == tbMeta.templateTag {
			return false
		}
		if outputElement == element {
			t.closeStackFrom(i, t.openElements.get(i))
			return true
		}
	}
	return false
}

// markOutputSelectRetired mirrors an HTML select suffix the policy closed but
// kept logically.
func (t *tagBalancer) markOutputSelectRetired() {
	t.outputSelectHasText = false
	selectIndex := -1
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
			t.outputElements.get(i) == tbMeta.selectTag &&
			!t.outputElementsInForeignContent.get(i) {
			selectIndex = i
			break
		}
	}
	if selectIndex < 0 {
		return
	}
	freeItem := t.freeOutputListItemBelow(selectIndex)
	if freeItem >= 0 {
		t.outputListItemAfterClosedSelect = freeItem
	}
	if policy, ok := t.underlying.(openTagOutputPolicy); ok &&
		policy.inputSelectRetiredForLastOpenTag() {
		t.discardRetiredInputSelectKeepingPushedTables(selectIndex)
		return
	}
	// The policy already closed every forwarded output element inside the
	// policy-mapped select.  Keep the differently named input elements, but
	// forget them from this output mirror.
	t.closePassthroughsInside(selectIndex, false)
	for i, n := selectIndex, t.openElements.size(); i < n; i++ {
		// Table context temporarily pushed out of the output was not in the
		// suffix the policy closed.  Preserve it so a later table part can
		// reopen it in front of the now-retired select.
		if t.pushedOut.get(i) && !t.pushedMappedTemplateOutputOpen.get(i) {
			continue
		}
		t.outputElements.set(i, noOutputElement)
		t.outputElementsInForeignContent.clear(i)
		t.outputElementsStartForeignContent.clear(i)
		t.clearedFormPointerTargets.clear(i)
		t.staleOutputFormPointerTargets.clear(i)
		t.pushedMappedTemplateOutputOpen.clear(i)
	}
}

// freeOutputListItemBelow finds a kept item whose inferred or explicit list
// produced no output.
func (t *tagBalancer) freeOutputListItemBelow(stackIndex int) int {
	for i := stackIndex - 1; i >= 0; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) {
			continue
		}
		if t.outputElementsInForeignContent.get(i) {
			return -1
		}
		outputElement := t.outputElements.get(i)
		if outputElement == noOutputElement {
			continue
		}
		if outputElement != tbMeta.liTag || i == 0 {
			return -1
		}
		parent := i - 1
		parentElement := t.openElements.get(parent)
		if (parentElement == tbMeta.ulTag || parentElement == tbMeta.olTag) &&
			t.sentToUnderlying.get(parent) && !t.pushedOut.get(parent) &&
			t.outputElements.get(parent) == noOutputElement {
			return i
		}
		return -1
	}
	return -1
}

// discardRetiredInputSelectKeepingPushedTables drops a popped input select but
// retains table context already pushed out.
func (t *tagBalancer) discardRetiredInputSelectKeepingPushedTables(selectIndex int) {
	t.closePassthroughsInside(selectIndex, false)
	t.forgetListOutputContextsFrom(selectIndex)
	oldSize := t.openElements.size()
	destination := selectIndex
	for source := selectIndex + 1; source < oldSize; source++ {
		if !t.pushedOut.get(source) || t.pushedMappedTemplateOutputOpen.get(source) {
			continue
		}
		t.openElements.set(destination, t.openElements.get(source))
		t.inputElementSerials.set(destination, t.inputElementSerials.get(source))
		t.outputElements.set(destination, t.outputElements.get(source))
		t.resumedFormattingFromListItemStart.setBit(destination,
			t.resumedFormattingFromListItemStart.get(source))
		t.sentToUnderlying.setBit(destination, t.sentToUnderlying.get(source))
		t.inputElementsInForeignContent.setBit(destination,
			t.inputElementsInForeignContent.get(source))
		t.outputElementsInForeignContent.setBit(destination,
			t.outputElementsInForeignContent.get(source))
		t.outputElementsStartForeignContent.setBit(destination,
			t.outputElementsStartForeignContent.get(source))
		t.formPointerTargets.setBit(destination, t.formPointerTargets.get(source))
		t.clearedFormPointerTargets.setBit(destination,
			t.clearedFormPointerTargets.get(source))
		t.staleOutputFormPointerTargets.setBit(destination,
			t.staleOutputFormPointerTargets.get(source))
		t.pushedOut.set(destination)
		t.impliedInputTables.setBit(destination, t.impliedInputTables.get(source))
		t.outputlessImpliedSelects.setBit(destination,
			t.outputlessImpliedSelects.get(source))
		t.outputTableUnavailable.setBit(destination,
			t.outputTableUnavailable.get(source))
		t.outputlessTablesWithEmittedParts.setBit(destination,
			t.outputlessTablesWithEmittedParts.get(source))
		t.pushedMappedTemplateOutputOpen.clear(destination)
		t.suppressedMappedForeignSubtrees.setBit(destination,
			t.suppressedMappedForeignSubtrees.get(source))
		destination++
	}
	for t.openElements.size() > destination {
		t.resumedFormattingFromListItemStart.clear(t.openElements.size() - 1)
		t.openElements.removeLast()
		t.inputElementSerials.removeLast()
		t.outputElements.removeLast()
	}
	t.sentToUnderlying.clearRange(destination, oldSize)
	t.inputElementsInForeignContent.clearRange(destination, oldSize)
	t.outputElementsInForeignContent.clearRange(destination, oldSize)
	t.outputElementsStartForeignContent.clearRange(destination, oldSize)
	t.formPointerTargets.clearRange(destination, oldSize)
	t.clearedFormPointerTargets.clearRange(destination, oldSize)
	t.staleOutputFormPointerTargets.clearRange(destination, oldSize)
	t.pushedOut.clearRange(destination, oldSize)
	t.impliedInputTables.clearRange(destination, oldSize)
	t.outputlessImpliedSelects.clearRange(destination, oldSize)
	t.outputTableUnavailable.clearRange(destination, oldSize)
	t.outputlessTablesWithEmittedParts.clearRange(destination, oldSize)
	t.pushedMappedTemplateOutputOpen.clearRange(destination, oldSize)
	t.suppressedMappedForeignSubtrees.clearRange(destination, oldSize)
	t.resumedFormattingFromListItemStart.clearRange(destination, oldSize)
}

// retireMappedOutputContainer closes a mapped HTML output container and its
// logical descendants.
func (t *tagBalancer) retireMappedOutputContainer(outputElement int) bool {
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) ||
			t.outputElements.get(i) == noOutputElement {
			continue
		}
		if t.outputElementsInForeignContent.get(i) ||
			t.outputElements.get(i) != outputElement ||
			t.openElements.get(i) == outputElement {
			return false
		}
		t.closeStackFrom(i, t.openElements.get(i))
		return true
	}
	return false
}

// hasOpenLiteralOutputFromImpliedTable reports whether an implied logical table
// owns the kept literal output.
func (t *tagBalancer) hasOpenLiteralOutputFromImpliedTable() bool {
	for i := t.openElements.size() - 1; i >= 0; i-- {
		outputElement := t.outputElements.get(i)
		if t.impliedInputTables.get(i) && t.sentToUnderlying.get(i) &&
			!t.pushedOut.get(i) &&
			outputElement != noOutputElement &&
			!t.outputElementsInForeignContent.get(i) &&
			hasSpecialTextMode(outputElement) {
			return true
		}
	}
	return false
}

// hasUnavailableInputTableInScope reports whether the nearest input table in
// scope has no usable output table.
func (t *tagBalancer) hasUnavailableInputTableInScope() bool {
	tableScope := tbMeta.scopeForEndTag[tbMeta.tableTag]
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tbMeta.tableTag {
			return t.outputTableUnavailable.get(i) ||
				t.outputElements.get(i) != tbMeta.tableTag
		}
		if tbMeta.scopesByElement[openElement]&tableScope != 0 {
			return false
		}
	}
	return false
}

// markNearestInputTableUnavailable prevents later parts of the nearest missing
// input table from emitting.
func (t *tagBalancer) markNearestInputTableUnavailable() {
	tableScope := tbMeta.scopeForEndTag[tbMeta.tableTag]
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tbMeta.tableTag {
			t.outputTableUnavailable.set(i)
			return
		}
		if tbMeta.scopesByElement[openElement]&tableScope != 0 {
			return
		}
	}
}

// hasInputTableMappedToForeignSelectInScope reports whether the nearest input
// table became a foreign select.
func (t *tagBalancer) hasInputTableMappedToForeignSelectInScope() bool {
	tableScope := tbMeta.scopeForEndTag[tbMeta.tableTag]
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tbMeta.tableTag {
			return t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
				t.outputElements.get(i) == tbMeta.selectTag &&
				t.outputElementsInForeignContent.get(i)
		}
		if tbMeta.scopesByElement[openElement]&tableScope != 0 {
			return false
		}
	}
	return false
}

// topIsOutputlessInputTable reports whether the logical top is a table the
// policy did not emit.
func (t *tagBalancer) topIsOutputlessInputTable() bool {
	top := t.openElements.size() - 1
	return top >= 0 && !t.pushedOut.get(top) &&
		t.openElements.get(top) == tbMeta.tableTag &&
		t.outputElements.get(top) == noOutputElement
}

// hasOutputTemplateAboveOutputlessTable reports whether an output template
// exposes a missing table below it.
func (t *tagBalancer) hasOutputTemplateAboveOutputlessTable() bool {
	sawOutputTemplate := false
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) == tbMeta.templateTag &&
			t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
			t.outputElements.get(i) == tbMeta.templateTag &&
			!t.outputElementsInForeignContent.get(i) {
			sawOutputTemplate = true
		}
		if t.openElements.get(i) == tbMeta.tableTag {
			return sawOutputTemplate && t.outputElements.get(i) != tbMeta.tableTag
		}
	}
	return false
}

// recordEmittedPartForOutputlessTable records a part emitted into an outputless
// logical table in scope.
func (t *tagBalancer) recordEmittedPartForOutputlessTable(
	stackIndex int, outputElementIndex int, outputIsForeign bool) {
	if outputElementIndex == noOutputElement || outputIsForeign ||
		!tbMeta.tableParts.get(outputElementIndex) {
		return
	}
	tableScope := tbMeta.scopeForEndTag[tbMeta.tableTag]
	for i := stackIndex - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tbMeta.tableTag {
			if t.outputElements.get(i) != tbMeta.tableTag ||
				t.outputTableUnavailable.get(i) {
				t.outputlessTablesWithEmittedParts.set(i)
			}
			return
		}
		if tbMeta.scopesByElement[openElement]&tableScope != 0 {
			return
		}
	}
}

// hasNestedOutputlessTableInCaptionWithEmittedParts reports whether a nested
// outputless implied table inside a caption emitted parts.  A later table part
// exits the caption in the output parser, so formatting opened after the nested
// table cannot remain around that part.
func (t *tagBalancer) hasNestedOutputlessTableInCaptionWithEmittedParts() bool {
	if t.outputlessTablesWithEmittedParts.isEmpty() {
		return false
	}
	innerTable := -1
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tbMeta.tableTag {
			if !t.outputlessTablesWithEmittedParts.get(i) {
				return false
			}
			innerTable = i
			break
		}
		if openElement == tbMeta.templateTag ||
			openElement == tbMeta.tdTag || openElement == tbMeta.thTag {
			return false
		}
	}
	if innerTable < 0 {
		return false
	}
	sawOutputCaption := false
	for i := innerTable - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tbMeta.captionTag &&
			t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
			t.outputElements.get(i) == tbMeta.captionTag &&
			!t.outputElementsInForeignContent.get(i) {
			sawOutputCaption = true
		}
		if openElement == tbMeta.tableTag {
			return sawOutputCaption && t.outputlessTablesWithEmittedParts.get(i)
		}
		if openElement == tbMeta.templateTag {
			return false
		}
	}
	return false
}

// hasPushedOutputlessTableWithEmittedParts reports whether a marked outputless
// table is pushed out in table scope.
func (t *tagBalancer) hasPushedOutputlessTableWithEmittedParts() bool {
	if t.outputlessTablesWithEmittedParts.isEmpty() {
		return false
	}
	tableScope := tbMeta.scopeForEndTag[tbMeta.tableTag]
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tbMeta.tableTag {
			return t.pushedOut.get(i) && t.outputlessTablesWithEmittedParts.get(i)
		}
		if tbMeta.scopesByElement[openElement]&tableScope != 0 {
			return false
		}
	}
	return false
}

// hasOutputlessTableWithEmittedPartsInScope reports whether the nearest logical
// table emitted parts but no table element.
func (t *tagBalancer) hasOutputlessTableWithEmittedPartsInScope() bool {
	if t.outputlessTablesWithEmittedParts.isEmpty() {
		return false
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElement := t.openElements.get(i)
		if openElement == tbMeta.tableTag {
			return t.outputElements.get(i) != tbMeta.tableTag &&
				t.outputlessTablesWithEmittedParts.get(i)
		}
		if openElement == tbMeta.templateTag {
			return false
		}
	}
	return false
}

// textIsInLoneHTMLForeignObjectPassthrough reports whether text is in the only
// HTML foreignObject passthrough.
func (t *tagBalancer) textIsInLoneHTMLForeignObjectPassthrough(logicalContainer int) bool {
	policy, ok := t.underlying.(openTagOutputPolicy)
	if !ok {
		return false
	}
	name, has := policy.outputContainerElementName()
	if !has || name != "foreignObject" {
		return false
	}
	if _, ok := t.outputForeignContentRootName(); ok {
		return false
	}
	return len(t.passthroughNames) == 1 &&
		t.passthroughNames[0] == "foreignObject" &&
		t.passthroughDepths.get(0) == logicalContainer+1
}

// tableContextMaskedForText returns output table context hidden by logical
// entries that emitted no node.
func (t *tagBalancer) tableContextMaskedForText() int {
	policy, ok := t.underlying.(openTagOutputPolicy)
	if !ok {
		return -1
	}
	name, has := policy.outputContainerElementName()
	if !has {
		return -1
	}
	actualOutputContainer := tbMeta.metadata.indexForName(canonicalElementName(name))
	sawOutputlessEntry := false
	for i := t.containerIndex(); i >= 0; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) {
			continue
		}
		outputElement := t.outputElements.get(i)
		if outputElement == noOutputElement {
			sawOutputlessEntry = true
			continue
		}
		if sawOutputlessEntry && outputElement == actualOutputContainer &&
			tbMeta.tableContext.get(t.openElements.get(i)) &&
			tbMeta.tableContext.get(outputElement) {
			return i
		}
		return -1
	}
	return -1
}

// hasNestedUnavailableTableAboveEmittedOutputlessTable reports whether a nested
// missing table hides parts emitted for an outer one.
func (t *tagBalancer) hasNestedUnavailableTableAboveEmittedOutputlessTable() bool {
	if t.outputlessTablesWithEmittedParts.isEmpty() {
		return false
	}
	sawUnavailableTable := false
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) != tbMeta.tableTag {
			continue
		}
		if sawUnavailableTable && t.impliedInputTables.get(i) &&
			t.outputElements.get(i) == noOutputElement &&
			t.outputlessTablesWithEmittedParts.get(i) {
			return true
		}
		if t.outputTableUnavailable.get(i) && !t.impliedInputTables.get(i) &&
			t.outputElements.get(i) == noOutputElement {
			sawUnavailableTable = true
		}
	}
	return false
}

// outputAllowsImplicitTableReturn reports whether no output scope boundary
// separates a detached implied table.
func (t *tagBalancer) outputAllowsImplicitTableReturn() bool {
	if t.isOutputInForeignContent() {
		return false
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) {
			continue
		}
		outputElement := t.outputElements.get(i)
		if t.outputElementsInForeignContent.get(i) ||
			outputElement == tbMeta.templateTag ||
			(outputElement != noOutputElement &&
				(hasSpecialTextMode(outputElement) ||
					tbMeta.metadata.canonNameForIndex(outputElement) == "noscript")) {
			return false
		}
	}
	return true
}

// markOutputlessTablePartsMayBeOpen starts persistent state without making it
// visible recursively.
func (t *tagBalancer) markOutputlessTablePartsMayBeOpen() {
	if !t.outputlessTablePartsMayBeOpen {
		t.outputlessTablePartsMayBeOpen = true
		t.outputlessTablePartsOpenedAtEvent = t.openTagEvent
	}
}

// detachOutputlessTableWithEmittedParts carries an unclosed browser-implied
// table beyond its logical table.
func (t *tagBalancer) detachOutputlessTableWithEmittedParts(stackIndex int) {
	if t.openElements.get(stackIndex) == tbMeta.tableTag &&
		t.outputlessTablesWithEmittedParts.get(stackIndex) {
		t.markOutputlessTablePartsMayBeOpen()
	}
	t.outputlessTablesWithEmittedParts.clear(stackIndex)
}

// retireFormattingAboveImplicitOutputTable retires formatting fostered beside an
// output-only implied table.
func (t *tagBalancer) retireFormattingAboveImplicitOutputTable() bool {
	formatting := -1
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) == tbMeta.tableTag {
			return false
		}
		if tbMeta.metadata.resumableElement(t.openElements.get(i)) {
			formatting = i
			break
		}
	}
	if formatting < 0 {
		return false
	}
	formattingElement := t.openElements.get(formatting)
	resumedFromListItemStart := t.resumedFormattingFromListItemStart.get(formatting)
	t.closeStackFrom(formatting, formattingElement)
	t.queueForResumptionFromListStart(formattingElement, resumedFromListItemStart)
	return true
}

// pushedTableRequiresSelectEscape reports whether a hidden select wrapper must
// not block return to a real table.
func (t *tagBalancer) pushedTableRequiresSelectEscape() bool {
	for i := t.pushedOut.nextSetBit(0); i >= 0; i = t.pushedOut.nextSetBit(i + 1) {
		if t.openElements.get(i) == tbMeta.tableTag &&
			(!t.impliedInputTables.get(i) ||
				t.outputElements.get(i) != noOutputElement) {
			return true
		}
	}
	return false
}

// returnToTableContext returns a table part to the nearest table in table scope
// before implying wrappers.  A row inside a cell's div ends the cell and row;
// it does not start a second table in the div.  A template starts a separate
// context.
//
// It returns false if the nearest logical table was not emitted as a table, in
// which case the caller preserves the older implied-element path.
func (t *tagBalancer) returnToTableContext(elIndex int) bool {
	table := -1
	tableScope := tbMeta.scopeForEndTag[tbMeta.tableTag]
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElementIndex := t.openElements.get(i)
		if openElementIndex == tbMeta.tableTag {
			// A table that policy dropped or renamed does not establish table
			// context in the output.  Keep the older implied-table path for its
			// parts so the output does not acquire bare adjacent row groups.
			if t.outputElements.get(i) != tbMeta.tableTag &&
				(t.outputElements.get(i) != tbMeta.colTag ||
					t.outputElementsInForeignContent.get(i)) {
				return false
			}
			table = i
			break
		}
		if tbMeta.scopesByElement[openElementIndex]&tableScope != 0 {
			return true
		}
	}
	if table < 0 {
		return true
	}
	for i := t.openElements.size() - 1; i > table; i-- {
		if t.canHold(elIndex, t.openElements.get(i), i) {
			break
		}
		unclosed := t.openElements.get(i)
		sendClose := t.shouldSendClose(i)
		t.closePassthroughsInside(i, true)
		t.forgetListOutputContextsFrom(i)
		t.openElements.remove(i)
		t.inputElementSerials.remove(i)
		t.outputElements.remove(i)
		t.resumedFormattingFromListItemStart.clear(i)
		if sendClose {
			t.underlying.closeTag(tbMeta.metadata.canonNameForIndex(unclosed))
		}
		t.sentToUnderlying.clear(i)
		t.inputElementsInForeignContent.clear(i)
		t.outputElementsInForeignContent.clear(i)
		t.outputElementsStartForeignContent.clear(i)
		t.formPointerTargets.clear(i)
		t.clearedFormPointerTargets.clear(i)
		t.staleOutputFormPointerTargets.clear(i)
		t.pushedOut.clear(i)
		t.impliedInputTables.clear(i)
		t.outputlessImpliedSelects.clear(i)
		t.outputTableUnavailable.clear(i)
		t.outputlessTablesWithEmittedParts.clear(i)
		t.pushedMappedTemplateOutputOpen.clear(i)
		t.suppressedMappedForeignSubtrees.clear(i)
	}
	return true
}

// endsAnOpenLink reports whether a link is open, no further down than
// lowerBound, that a browser ends before opening this one.
func (t *tagBalancer) endsAnOpenLink(elIndex, lowerBound int) bool {
	return elIndex == tbMeta.aTag && t.hasOpenLinkInFormattingScope(lowerBound)
}

// listItemToCloseForStart returns the open list item that a browser closes for
// a list item start tag, or -1 for none: the walk down the stack stops at the
// first barrier, and at the foreign root below which content is judged as in a
// fresh body.  The item a select keeps for content it cannot hold is none of
// the input's, and the select below it is a barrier anyway.
func (t *tagBalancer) listItemToCloseForStart(foreignRootBoundary int) int {
	floor := maxInt(0, foreignRootBoundary)
	for i := t.openElements.size() - 1; i >= floor; i-- {
		if t.inputElementsInForeignContent.get(i) ||
			t.outputElementsInForeignContent.get(i) {
			// Neither parser is under HTML rules here.
			return -1
		}
		openElement := t.openElements.get(i)
		if openElement == tbMeta.liTag && !t.isNeverSentImpliedListItem(i) &&
			t.shouldSendClose(i) &&
			t.outputElements.get(i) == tbMeta.liTag &&
			!t.outputElementsInForeignContent.get(i) {
			hasOutputItem := true
			if policy, ok := t.underlying.(openTagOutputPolicy); ok {
				hasOutputItem = policy.hasOpenHTMLListItem()
			}
			if hasOutputItem {
				return i
			}
		}
		// An element with no output, one the policy dropped or one this
		// receiver implied, and a table already closed in the output to put
		// content in front of it, bound nothing a browser reading that output
		// can see, so they bound nothing here: leaving them barriers made a
		// first pass keep an item that the second pass closed.
		if t.outputElements.get(i) == noOutputElement || t.pushedOut.get(i) {
			// A select that the policy drops, and the option or optgroup it
			// implies around content, still determine which list item the
			// balancer writes.  Crossing one here makes a first pass nest an
			// item and the next pass close it after the dropped wrapper is no
			// longer present (#494, #502).
			if t.outputElements.get(i) == noOutputElement &&
				(openElement == tbMeta.selectTag || openElement == tbMeta.optionTag ||
					openElement == tbMeta.optgroupTag) {
				return -1
			}
			continue
		}
		// The emitted element is what bounds the walk, not the name the input
		// wrote: a policy that renames a barrier to something else leaves no
		// barrier in the output to find.
		if tbMeta.listItemBarriers.get(t.outputElements.get(i)) {
			return -1
		}
	}
	return -1
}

// isInsideItemOpenedAfterListItemStart reports whether the current stack is
// inside the sibling opened by this rule.
func (t *tagBalancer) isInsideItemOpenedAfterListItemStart() bool {
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) == tbMeta.liTag &&
			t.resumedFormattingFromListItemStart.get(i) {
			return true
		}
	}
	return false
}

// listItemStartPoppedForwardedForeignRoot reports whether this start just broke
// out of a forwarded output foreign root.
func (t *tagBalancer) listItemStartPoppedForwardedForeignRoot() bool {
	for i := t.passthroughForeignRoots.size() - 1; i >= 0; i-- {
		root := t.passthroughForeignRoots.get(i)
		if t.passthroughOutputForeign.get(root) &&
			!t.foreignContent.isNodeOpen(t.passthroughSerials.get(root)) {
			return true
		}
	}
	return false
}

// needsFosterParenting reports whether a browser would foster-parent this token
// out of an open table.
func (t *tagBalancer) needsFosterParenting(elIndex, foreignRootBoundary int) bool {
	if !t.isFosterParented(elIndex) || t.endsAnOpenLink(elIndex, foreignRootBoundary) {
		return false
	}
	tableIndex := t.containerIndex()
	return tableIndex >= 0 &&
		tbMeta.tableContext.get(t.openElements.get(tableIndex)) &&
		!t.canHold(elIndex, t.openElements.get(tableIndex), tableIndex)
}

// foreignRootArrivesInTableMode reports whether an SVG or MathML root arriving
// under HTML rules is in a table insertion mode: directly in a table, row group,
// row or column group, where a browser foster-parents it in front of the table.
func (t *tagBalancer) foreignRootArrivesInTableMode() bool {
	container := t.containerIndex()
	if container < 0 {
		return false
	}
	top := t.openElements.get(container)
	return tbMeta.tableContext.get(top) || top == tbMeta.colgroupTag
}

// isFosterParented reports whether a browser puts content of this kind that
// arrives inside a table, outside a cell or caption, in front of the table
// rather than in it: text, and any element that is not one of a table's own
// parts.  What a table may hold directly, such as a script or a form, never
// reaches this: the containment tables say the table can contain it.
func (t *tagBalancer) isFosterParented(elIndex int) bool {
	return elIndex == textNode || !tbMeta.tableParts.get(elIndex)
}

// containerHasSpecialTextMode reports whether the entry content goes into is
// read as raw text by the lexer.
func (t *tagBalancer) containerHasSpecialTextMode() bool {
	container := t.containerIndex()
	return container >= 0 && hasSpecialTextMode(t.openElements.get(container))
}

// contentGoesIntoRawTextElement reports whether content arriving now goes into
// an element whose content this lexer reads as raw text, counting one forwarded
// under a name this receiver does not recognize, such as the SVG-cased
// textArea, which has no entry on the stack.
func (t *tagBalancer) contentGoesIntoRawTextElement() bool {
	// Every forwarded element still open contains what arrives now, so one
	// anywhere above it decides, not only the innermost.  Keep a count as
	// starts and ends arrive: scanning here makes a long run of forwarded
	// elements followed by list items quadratic.
	return t.passthroughSpecialTextModeDepth != 0 || t.containerHasSpecialTextMode()
}

// containerIndex returns the stack index of the element that content arriving
// now goes into: the top, unless a pushed-out table is at the top, in which case
// the content goes beside the table, so the element that contains the table is
// the one that contains the content.
func (t *tagBalancer) containerIndex() int {
	i := t.openElements.size()
	retiredOutputlessSuffix := t.hasRetiredOutputlessTableSuffix()
	for i--; i >= 0 && (t.pushedOut.get(i) ||
		(retiredOutputlessSuffix && t.outputElements.get(i) == noOutputElement)); i-- {
		// Skip a table closed in the output but still open here, and logical
		// descendants whose output was retired with such a table.
	}
	return i
}

// hasRetiredOutputlessTableSuffix reports whether the top suffix exists only
// logically above a retired table.
func (t *tagBalancer) hasRetiredOutputlessTableSuffix() bool {
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) == tbMeta.tableTag && t.pushedOut.get(i) &&
			t.outputTableUnavailable.get(i) {
			return true
		}
		if t.pushedOut.get(i) {
			continue
		}
		if t.outputElements.get(i) != noOutputElement {
			return false
		}
	}
	return false
}

// canHold reports whether container can hold elIndex, with elements implied
// between them where it needs them.  The implied path has to run through the
// container: one that does not is a fresh table, or list, to open inside it
// rather than a way into the one that is already open.
func (t *tagBalancer) canHold(elIndex, container, containerIndexOnStack int) bool {
	if containerIndexOnStack >= 0 && containerIndexOnStack < t.openElements.size() {
		container = t.effectiveContainer(elIndex, containerIndexOnStack)
	}
	// A col goes directly in a table's implicit colgroup.  The canned implied
	// path omits the table itself, unlike the other paths handled below.
	if container == tbMeta.tableTag && elIndex == tbMeta.colTag {
		return true
	}
	implied := tbMeta.metadata.impliedElementList(container, elIndex)
	for i, n := 0, len(implied); i < n; i++ {
		if implied[i] == container {
			return i+1 < n || t.canContain(elIndex, container, containerIndexOnStack)
		}
	}
	return len(implied) == 0 && t.canContain(elIndex, container, containerIndexOnStack)
}

// effectiveContainer uses a physically open mapped table for its input
// table-part tokens.
func (t *tagBalancer) effectiveContainer(child, containerIndexOnStack int) int {
	policy, isOutputPolicy := t.underlying.(openTagOutputPolicy)
	inRange := containerIndexOnStack >= 0 && containerIndexOnStack < t.openElements.size()
	if child >= 0 && tbMeta.tableParts.get(child) && inRange &&
		t.suppressedMappedForeignSubtrees.get(containerIndexOnStack) &&
		!(t.policyOnlyTableMayBeOpen && isOutputPolicy &&
			t.policyOnlyFormTableContext() == policyOnlyTableContext &&
			outputContainerNameIs(policy, "table")) {
		return tbMeta.bodyTag
	}
	if child == tbMeta.optionTag && isOutputPolicy &&
		outputContainerNameIs(policy, "select") {
		return tbMeta.selectTag
	}
	if (child == tbMeta.optionTag || child == tbMeta.optgroupTag) && isOutputPolicy {
		if _, has := policy.outputContainerElementName(); has && inRange &&
			t.sentToUnderlying.get(containerIndexOnStack) &&
			t.outputElements.get(containerIndexOnStack) == noOutputElement &&
			(t.openElements.get(containerIndexOnStack) == tbMeta.selectTag ||
				t.openElements.get(containerIndexOnStack) == tbMeta.optgroupTag) {
			// A select the output parser closed is still present only as a
			// logical input entry.  Judge a later option where the output really
			// is, so it gets the wrapper that will also be present on the next
			// pass.
			outputContainer := t.outputContainerIndex()
			if outputContainer != tbMeta.unrecognizedTag {
				return outputContainer
			}
			return tbMeta.bodyTag
		}
	}
	if child == tbMeta.optionTag && isOutputPolicy {
		name, has := policy.outputContainerElementName()
		if !has {
			if inRange &&
				(t.openElements.get(containerIndexOnStack) == tbMeta.selectTag ||
					t.openElements.get(containerIndexOnStack) == tbMeta.optgroupTag) {
				// The option's select is open in the input; the policy dropped it
				// and everything around it.  A browser reading the output finds
				// an option with no select, which the containment metadata
				// answers with an implied select that the same policy drops
				// again.  Preparing that select under the dropped one also
				// implied a list item, which was emitted and held everything up
				// to the enclosing block.  Nothing needs implying: the option
				// goes where its select would have been.
				return t.openElements.get(containerIndexOnStack)
			}
			return tbMeta.bodyTag
		}
		if name == "noscript" {
			return tbMeta.metadata.indexForName("noscript")
		}
	}
	if child == tbMeta.optionTag && t.isOutputInForeignContent() &&
		t.hasUnavailableInputTableInScope() {
		return tbMeta.bodyTag
	}
	if child == tbMeta.optionTag && !t.isOutputInForeignContent() &&
		t.hasDroppedTemplateAbove(-1) && t.hasUnavailableOutputlessTable() {
		if outputContainer := t.outputContainerIndex(); outputContainer != tbMeta.unrecognizedTag {
			return outputContainer
		}
	}
	if child == tbMeta.optionTag && !t.isOutputInForeignContent() && inRange {
		inputContainer := t.openElements.get(containerIndexOnStack)
		if inputContainer == tbMeta.tdTag || inputContainer == tbMeta.thTag {
			if outputContainer := t.outputContainerIndex(); outputContainer != tbMeta.unrecognizedTag {
				return outputContainer
			}
		}
	}
	if child == tbMeta.optionTag && inRange &&
		t.outputElements.get(containerIndexOnStack) == noOutputElement &&
		(!t.pushedOut.isEmpty() ||
			tbMeta.tableParts.get(t.openElements.get(containerIndexOnStack))) &&
		t.hasUnavailableOutputlessTable() {
		return tbMeta.bodyTag
	}
	if child == tbMeta.optionTag && !t.pushedOut.isEmpty() && inRange &&
		t.openElements.get(containerIndexOnStack) == tbMeta.templateTag &&
		t.outputElements.get(containerIndexOnStack) != tbMeta.templateTag {
		return tbMeta.bodyTag
	}
	if (child == tbMeta.optionTag || child == tbMeta.optgroupTag ||
		child == tbMeta.captionTag || child == tbMeta.colgroupTag ||
		child == tbMeta.colTag) &&
		!t.isOutputInForeignContent() && inRange &&
		t.openElements.get(containerIndexOnStack) == tbMeta.templateTag &&
		t.outputElements.get(containerIndexOnStack) != tbMeta.templateTag &&
		t.sentToUnderlying.get(containerIndexOnStack) {
		// A template holds an option, optgroup, caption, column group or col
		// directly, so the containment metadata implies no select or table for
		// one there, but a template the policy dropped or renamed establishes
		// none in the output: the element lands where the template was, or in
		// what the template became, and is judged there, so it gets the select
		// or table it gets in that place instead of coming out bare, an orphan
		// caption that the output parser drops, for the next pass to wrap
		// (#492, items 9 and 2).  The other table parts already get their table
		// under a template through the metadata.
		outputContainer := t.outputContainerIndex()
		if outputContainer != tbMeta.unrecognizedTag {
			return outputContainer
		}
		return tbMeta.bodyTag
	}
	wrapperSensitiveChild := child >= 0 &&
		(tbMeta.tableParts.get(child) || child == tbMeta.optionTag)
	if wrapperSensitiveChild && inRange &&
		!t.sentToUnderlying.get(containerIndexOnStack) &&
		t.outputElements.get(containerIndexOnStack) != noOutputElement {
		for i := containerIndexOnStack - 1; i >= 0; i-- {
			if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) ||
				t.outputElements.get(i) == noOutputElement {
				continue
			}
			if t.outputElementsInForeignContent.get(i) {
				return t.openElements.get(containerIndexOnStack)
			}
			return t.outputElements.get(i)
		}
		return tbMeta.bodyTag
	}
	if child >= 0 && tbMeta.tableParts.get(child) && t.policyOnlyTableMayBeOpen &&
		isOutputPolicy &&
		t.policyOnlyFormTableContext() == policyOnlyTableContext &&
		outputContainerNameIs(policy, "table") {
		// An unrecognized input element can be kept as a table by policy.  It
		// has no balancer-stack entry, but its parts must use that physically
		// open table instead of implying a nested one beside the logical top.
		return tbMeta.tableTag
	}
	if child >= 0 && tbMeta.tableParts.get(child) && inRange &&
		t.sentToUnderlying.get(containerIndexOnStack) &&
		!t.pushedOut.get(containerIndexOnStack) &&
		!t.outputTableUnavailable.get(containerIndexOnStack) &&
		!t.outputElementsInForeignContent.get(containerIndexOnStack) &&
		t.outputElements.get(containerIndexOnStack) == tbMeta.tableTag {
		return tbMeta.tableTag
	}
	if child >= 0 && (tbMeta.tableParts.get(child) || child == tbMeta.optionTag) &&
		inRange &&
		t.sentToUnderlying.get(containerIndexOnStack) &&
		!t.pushedOut.get(containerIndexOnStack) &&
		!t.outputTableUnavailable.get(containerIndexOnStack) &&
		!t.outputElementsInForeignContent.get(containerIndexOnStack) &&
		!t.outputElementsStartForeignContent.get(containerIndexOnStack) {
		if _, ok := t.outputForeignContentRootName(); !ok {
			outputContainer := t.outputElements.get(containerIndexOnStack)
			if tbMeta.tableParts.get(child) &&
				t.openElements.get(containerIndexOnStack) == tbMeta.tableTag &&
				outputContainer != tbMeta.tableTag &&
				outputContainer != tbMeta.templateTag {
				// A table renamed to an ordinary HTML element cannot contain
				// its structural parts.  Keep using the logical table so those
				// parts are suppressed there instead of implying a second
				// renamed table.
				return tbMeta.tableTag
			}
			if outputContainer != noOutputElement &&
				outputContainer != t.openElements.get(containerIndexOnStack) &&
				!(outputContainer == tbMeta.selectTag && tbMeta.tableParts.get(child)) &&
				!(outputContainer == tbMeta.templateTag &&
					t.openElements.get(containerIndexOnStack) == tbMeta.tableTag &&
					(tbMeta.tableParts.get(child) ||
						(child == tbMeta.optionTag &&
							!t.hasOutputlessTemplateBelow(containerIndexOnStack)))) &&
				t.impliedPathEndsInContainer(outputContainer, child) {
				return outputContainer
			}
		}
	}
	if containerIndexOnStack >= 0 {
		return t.openElements.get(containerIndexOnStack)
	}
	return tbMeta.bodyTag
}

// outputContainerNameIs reports whether the policy's output container is the
// named element.
func outputContainerNameIs(policy openTagOutputPolicy, name string) bool {
	container, has := policy.outputContainerElementName()
	return has && container == name
}

// outputContainerIndex returns the index of the element the output is currently
// inside, as the policy reports it, or the unrecognized tag index when there is
// no policy to ask, nothing is open in the output, or its name has no index.
func (t *tagBalancer) outputContainerIndex() int {
	policy, ok := t.underlying.(openTagOutputPolicy)
	if !ok {
		return tbMeta.unrecognizedTag
	}
	name, has := policy.outputContainerElementName()
	if !has {
		return tbMeta.unrecognizedTag
	}
	return tbMeta.metadata.indexForName(canonicalElementName(name))
}

// impliedPathEndsInContainer reports whether a generated wrapper path can
// actually contain the child.
func (t *tagBalancer) impliedPathEndsInContainer(container, child int) bool {
	implied := tbMeta.metadata.impliedElementList(container, child)
	innermost := container
	if len(implied) != 0 {
		innermost = implied[len(implied)-1]
	}
	return tbMeta.metadata.canContain(innermost, child)
}

// isDroppedTemplate reports whether the entry is a template the policy dropped.
func (t *tagBalancer) isDroppedTemplate(stackIndex int) bool {
	return stackIndex >= 0 && stackIndex < t.openElements.size() &&
		t.openElements.get(stackIndex) == tbMeta.templateTag &&
		t.outputElements.get(stackIndex) == noOutputElement &&
		t.sentToUnderlying.get(stackIndex)
}

// hasOutputlessTemplateBelow reports whether a dropped logical template contains
// the stack entry.
func (t *tagBalancer) hasOutputlessTemplateBelow(stackIndex int) bool {
	for i := stackIndex - 1; i >= 0; i-- {
		if t.openElements.get(i) == tbMeta.templateTag {
			return t.outputElements.get(i) == noOutputElement
		}
	}
	return false
}

// pushOutTable closes in the output, innermost first, the row, row group and
// table that the top of the stack is in, and marks them pushed out, keeping
// them here.  Entries already pushed out, by earlier content beside the same
// table, are left as they are.
func (t *tagBalancer) pushOutTable(topIndex int) {
	reachesTable := false
	for i := topIndex; i >= 0 && tbMeta.tableContext.get(t.openElements.get(i)); i-- {
		if t.openElements.get(i) == tbMeta.tableTag {
			reachesTable = true
			break
		}
	}
	if !reachesTable {
		t.closeStackFrom(topIndex, t.openElements.get(topIndex))
		return
	}
	var formPolicy formPointerPolicy
	if p, ok := t.underlying.(formPointerPolicy); ok {
		formPolicy = p
	}
	policyPushedOutTableAroundRetiredForm := false
	if formPolicy != nil && formPolicy.hasRetiredFormTextContext() {
		// Unrecognized descendants are forwarded without a balancer stack
		// entry.  End them first so the retired form is again the top logical
		// policy entry; this is the same close they would receive below before
		// the table itself is closed.
		t.closePassthroughsInside(topIndex, true)
		policyPushedOutTableAroundRetiredForm = formPolicy.pushOutTableAroundRetiredForm()
	}
	for i := topIndex; i >= 0; i-- {
		elIndex := t.openElements.get(i)
		if !tbMeta.tableContext.get(elIndex) {
			break
		}
		if !t.pushedOut.get(i) {
			leaveMappedTemplateOpen := elIndex == tbMeta.tableTag &&
				t.sentToUnderlying.get(i) &&
				t.outputElements.get(i) == tbMeta.templateTag &&
				!t.outputElementsInForeignContent.get(i) &&
				t.hasOutputlessTemplateBelow(i)
			if t.sentToUnderlying.get(i) && !leaveMappedTemplateOpen &&
				!policyPushedOutTableAroundRetiredForm {
				t.closePassthroughsInside(i, true)
				t.underlying.closeTag(tbMeta.metadata.canonNameForIndex(elIndex))
			}
			t.pushedOut.set(i)
			t.pushedMappedTemplateOutputOpen.setBit(i, leaveMappedTemplateOpen)
		}
		if elIndex == tbMeta.tableTag {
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
// Not across a boundary of table scope, such as a template in the pushed-out
// content: a browser looks for the table within that scope only, so the part is
// handled where it arrived, as it would be with no table pushed out.
func (t *tagBalancer) returnToPushedOutTable(elIndex int) {
	top := t.pushedOut.length() - 1 // The nearest pushed-out entry.
	pushedTable := top
	for pushedTable >= 0 && t.pushedOut.get(pushedTable) &&
		t.openElements.get(pushedTable) != tbMeta.tableTag {
		pushedTable--
	}
	tableWasPushedWithContext := pushedTable >= 0 && pushedTable < top
	tableScope := tbMeta.scopeForEndTag[tbMeta.tableTag]
	for i := t.openElements.size() - 1; i > top; i-- {
		if tbMeta.scopesByElement[t.openElements.get(i)]&tableScope != 0 {
			return
		}
	}
	for i := t.openElements.size() - 1; i > top; i-- {
		t.closePassthroughsInside(i, true)
		t.forgetListOutputContextsFrom(i)
		resumedFromListItemStart := t.resumedFormattingFromListItemStart.get(i)
		unclosed := t.openElements.remove(i)
		t.inputElementSerials.remove(i)
		t.outputElements.remove(i)
		t.resumedFormattingFromListItemStart.clear(i)
		if t.sentToUnderlying.get(i) {
			t.underlying.closeTag(tbMeta.metadata.canonNameForIndex(unclosed))
		}
		t.sentToUnderlying.clear(i)
		t.inputElementsInForeignContent.clear(i)
		t.outputElementsInForeignContent.clear(i)
		t.outputElementsStartForeignContent.clear(i)
		t.formPointerTargets.clear(i)
		t.clearedFormPointerTargets.clear(i)
		t.staleOutputFormPointerTargets.clear(i)
		t.impliedInputTables.clear(i)
		t.outputlessImpliedSelects.clear(i)
		if tbMeta.metadata.resumableElement(unclosed) {
			t.queueForResumptionFromListStart(unclosed, resumedFromListItemStart)
		}
		t.outputTableUnavailable.clear(i)
		t.outputlessTablesWithEmittedParts.clear(i)
		t.pushedMappedTemplateOutputOpen.clear(i)
		t.suppressedMappedForeignSubtrees.clear(i)
	}
	for top >= 0 && t.pushedOut.get(top) {
		if t.canHold(elIndex, t.openElements.get(top), top) {
			break
		}
		t.closePassthroughsInside(top, true)
		if t.isRetiredInputTable(top) || t.pushedMappedTemplateOutputOpen.get(top) {
			t.underlying.closeTag("table")
		}
		t.detachOutputlessTableWithEmittedParts(top)
		t.forgetListOutputContextsFrom(top)
		t.openElements.remove(top)
		t.inputElementSerials.remove(top)
		t.outputElements.remove(top)
		t.resumedFormattingFromListItemStart.clear(top)
		t.sentToUnderlying.clear(top)
		t.inputElementsInForeignContent.clear(top)
		t.outputElementsInForeignContent.clear(top)
		t.outputElementsStartForeignContent.clear(top)
		t.formPointerTargets.clear(top)
		t.clearedFormPointerTargets.clear(top)
		t.staleOutputFormPointerTargets.clear(top)
		t.pushedOut.clear(top)
		t.impliedInputTables.clear(top)
		t.outputlessImpliedSelects.clear(top)
		t.outputTableUnavailable.clear(top)
		t.pushedMappedTemplateOutputOpen.clear(top)
		t.suppressedMappedForeignSubtrees.clear(top)
		top--
	}
	if top < 0 || !t.pushedOut.get(top) {
		return
	}
	start := top
	for start > 0 && t.pushedOut.get(start-1) {
		start--
	}
	if pushedTable >= 0 && t.outputElements.get(pushedTable) == tbMeta.tableTag &&
		!t.outputTableUnavailable.get(pushedTable) &&
		!t.outputElementsInForeignContent.get(pushedTable) {
		// A browser clears its stack back to the table context before it
		// reprocesses the part, so elements forwarded in front of the table are
		// closed before the table reopens.
		t.closePassthroughsInside(start, true)
	} else {
		// No table reopens in the output, so the elements forwarded in front of
		// the logical table stay open below and now precede its reopened
		// entries.
		for i := t.passthroughDepths.size() - 1; i >= 0 && t.passthroughDepths.get(i) > start; i-- {
			t.passthroughDepths.set(i, start)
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
		runInputForeign[i] = t.inputElementsInForeignContent.get(start + i)
		runFormPointerTarget[i] = t.formPointerTargets.get(start + i)
		runClearedFormPointerTarget[i] = t.clearedFormPointerTargets.get(start + i)
		runStaleOutputFormPointerTarget[i] = t.staleOutputFormPointerTargets.get(start + i)
		runImpliedInputTable[i] = t.impliedInputTables.get(start + i)
		runOutputlessTableWithEmittedParts[i] = t.outputlessTablesWithEmittedParts.get(start + i)
		runMappedTemplateOutputOpen[i] = t.pushedMappedTemplateOutputOpen.get(start + i)
		runSuppressedMappedForeignTemplates[i] = t.suppressedMappedForeignSubtrees.get(start + i)
		runOutputElements[i] = t.outputElements.get(start + i)
		runOutputForeign[i] = t.outputElementsInForeignContent.get(start + i)
		runOutputStartsForeign[i] = t.outputElementsStartForeignContent.get(start + i)
		runFormattingFromListItemStart[i] = t.resumedFormattingFromListItemStart.get(start + i)
		if t.isRetiredInputTable(start + i) {
			t.underlying.closeTag("table")
		}
		runSerials[i] = t.inputElementSerials.get(start + i)
		t.forgetListOutputContextsFrom(start + i)
		run[i] = t.openElements.remove(start + i)
		t.inputElementSerials.remove(start + i)
		t.outputElements.remove(start + i)
		t.resumedFormattingFromListItemStart.clear(start + i)
		t.sentToUnderlying.clear(start + i)
		t.inputElementsInForeignContent.clear(start + i)
		t.outputElementsInForeignContent.clear(start + i)
		t.outputElementsStartForeignContent.clear(start + i)
		t.formPointerTargets.clear(start + i)
		t.clearedFormPointerTargets.clear(start + i)
		t.staleOutputFormPointerTargets.clear(start + i)
		t.pushedOut.clear(start + i)
		t.impliedInputTables.clear(start + i)
		t.outputlessImpliedSelects.clear(start + i)
		t.outputTableUnavailable.clear(start + i)
		t.outputlessTablesWithEmittedParts.clear(start + i)
		t.pushedMappedTemplateOutputOpen.clear(start + i)
		t.suppressedMappedForeignSubtrees.clear(start + i)
	}
	t.hasForeignRootPendingTableReturn = false
	policy := t.pushedOutTablePolicy()
	for i := 0; i < n; i++ {
		mappedTemplateStillOpen := runMappedTemplateOutputOpen[i]
		outputElementIndex := noOutputElement
		if mappedTemplateStillOpen {
			outputElementIndex = runOutputElements[i]
		}
		sent := mappedTemplateStillOpen || t.effectiveNestingDepth() < t.nestingLimit
		if sent && !mappedTemplateStillOpen {
			attrs := []string{}
			if run[i] == tbMeta.tableTag && policy != nil {
				policy.openReopenedTable(attrs)
				outputElementIndex = t.outputElementIndexForLastOpenTag(run[i])
			} else {
				outputElementIndex = t.openElement(run[i], attrs)
			}
		}
		var outputElementIsForeign bool
		if mappedTemplateStillOpen {
			outputElementIsForeign = runOutputForeign[i]
		} else {
			outputElementIsForeign = sent && t.lastOutputElementUsedForeignContentRules()
		}
		stackIndex := t.openElements.size()
		t.openElements.add(run[i])
		t.inputElementSerials.add(runSerials[i])
		t.outputElements.add(outputElementIndex)
		t.resumedFormattingFromListItemStart.setBit(stackIndex, runFormattingFromListItemStart[i])
		t.sentToUnderlying.setBit(stackIndex, sent)
		t.inputElementsInForeignContent.setBit(stackIndex, runInputForeign[i])
		t.outputElementsInForeignContent.setBit(stackIndex, outputElementIsForeign)
		if mappedTemplateStillOpen {
			t.outputElementsStartForeignContent.setBit(stackIndex, runOutputStartsForeign[i])
		} else {
			t.outputElementsStartForeignContent.setBit(stackIndex,
				sent && outputElementIndex != noOutputElement &&
					t.lastOutputElementStartsForeignContent(tbMeta.metadata.canonNameForIndex(run[i])))
		}
		t.formPointerTargets.setBit(stackIndex, runFormPointerTarget[i])
		t.clearedFormPointerTargets.setBit(stackIndex, runClearedFormPointerTarget[i])
		t.staleOutputFormPointerTargets.setBit(stackIndex, runStaleOutputFormPointerTarget[i])
		t.impliedInputTables.setBit(stackIndex, runImpliedInputTable[i])
		t.outputlessImpliedSelects.clear(stackIndex)
		t.pushedMappedTemplateOutputOpen.clear(stackIndex)
		t.suppressedMappedForeignSubtrees.setBit(stackIndex, runSuppressedMappedForeignTemplates[i])
		if !mappedTemplateStillOpen && policy != nil && run[i] == tbMeta.tableTag &&
			outputElementIndex != tbMeta.tableTag &&
			(!runImpliedInputTable[i] || tableWasPushedWithContext ||
				policy.reopenedTableWasRenamed()) {
			t.outputTableUnavailable.set(stackIndex)
		}
		t.outputlessTablesWithEmittedParts.setBit(stackIndex, runOutputlessTableWithEmittedParts[i])
	}
}

// canContain takes into account transparency when figuring out what can be
// contained.
func (t *tagBalancer) canContain(child, container, containerIndexOnStack int) bool {
	if containerIndexOnStack < 0 {
		panic("negative container index")
	}
	if child == textNode && hasSpecialTextMode(container) {
		// If there's a select element on the stack, then we need to be extra
		// careful.
		selectElementIndex := tbMeta.metadata.indexForName("select")
		for i := containerIndexOnStack - 1; i >= 0; i-- {
			if selectElementIndex == t.openElements.get(i) {
				return false
			}
		}
	}
	if child == tbMeta.formTag {
		if container == tbMeta.formTag &&
			(t.hasOpenHTMLOutputTemplate() ||
				(t.clearedFormPointerTargets.get(containerIndexOnStack) &&
					!t.staleOutputFormPointerTargets.get(containerIndexOnStack))) {
			// Template contents do not use the form pointer, and an out-of-scope
			// form end can clear the pointer without removing its old target.
			// In either case a browser can insert this form inside the earlier
			// one.
			return true
		}
	}
	anc := container
	ancIndexOnStack := containerIndexOnStack
	for {
		if tbMeta.metadata.canContain(anc, child) {
			return true
		}
		if !tbMeta.transparent.get(anc) {
			return false
		}
		if ancIndexOnStack == 0 {
			return tbMeta.metadata.canContain(tbMeta.bodyTag, child)
		}
		ancIndexOnStack--
		anc = t.openElements.get(ancIndexOnStack)
	}
}

// hasOpenHTMLOutputSelectBelow reports whether an emitted HTML select is open
// below upperBound.
func (t *tagBalancer) hasOpenHTMLOutputSelectBelow(upperBound int) bool {
	for i := upperBound - 1; i >= 0; i-- {
		if t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
			t.outputElements.get(i) == tbMeta.selectTag &&
			!t.outputElementsInForeignContent.get(i) {
			return true
		}
	}
	return false
}

// closeForeignElementsPoppedByLastEndTag closes, innermost first, the entries
// for the foreign nodes that the last end tag popped, found by the identity of
// each node.  A popped node whose entry is gone, or was never made because the
// nesting limit dropped it, matches nothing and is never mistaken for an older
// node of the same local name.  A popped node listed in passthroughNames has its
// end tag forwarded after everything inside it is closed; the end tag of a
// popped node with an entry in openElements is sent for that entry as usual.
func (t *tagBalancer) closeForeignElementsPoppedByLastEndTag() {
	n := len(t.foreignContent.foreignElementsPoppedByLastEndTag)
	for j := 0; j < n; j++ {
		serial := t.foreignContent.foreignElementSerialPoppedByLastEndTag(j)
		index := t.indexOfInputElementSerial(serial)
		if index >= 0 {
			t.closeStackFrom(index, t.openElements.get(index))
			continue
		}
		passthrough := t.indexOfPassthroughSerial(serial)
		if passthrough >= 0 {
			t.closePassthrough(passthrough, true)
		}
	}
}

// indexOfInputElementSerial returns the entry whose start tag pushed the node
// with this identity, or -1.
func (t *tagBalancer) indexOfInputElementSerial(serial int) int {
	if serial == 0 {
		return -1
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.inputElementSerials.get(i) == serial {
			return i
		}
	}
	return -1
}

// pushPassthrough records an element forwarded below with no entry in
// openElements.
func (t *tagBalancer) pushPassthrough(canonElementName string, serial int) {
	indices := t.passthroughIndicesByName[canonElementName]
	if indices == nil {
		indices = &intVector{}
		t.passthroughIndicesByName[canonElementName] = indices
	}
	index := len(t.passthroughNames)
	indices.add(index)
	t.passthroughNames = append(t.passthroughNames, canonElementName)
	passthroughElement := tbMeta.metadata.indexForName(toLower(canonElementName))
	if hasSpecialTextMode(passthroughElement) {
		t.passthroughSpecialTextModeDepth++
	}
	t.passthroughDepths.add(t.openElements.size())
	t.passthroughSerials.add(serial)
	t.passthroughOutputForeign.setBit(index,
		t.lastOutputElementUsedForeignContentRules() || t.lastOutputElementIsForeignRoot())
	if isForeignContentRoot(canonElementName) {
		t.passthroughForeignRoots.add(index)
	}
}

// lastOutputElementIsForeignRoot reports whether the most recently emitted
// element is an SVG or MathML root.
func (t *tagBalancer) lastOutputElementIsForeignRoot() bool {
	policy, ok := t.underlying.(openTagOutputPolicy)
	if !ok {
		return false
	}
	outputName, emitted := policy.outputElementNameForLastOpenTag()
	return emitted && isForeignContentRoot(canonicalElementName(outputName))
}

// forwardedForeignRootEnteredOutput reports whether the output entered the
// input's current foreign region: the innermost forwarded SVG or MathML root
// was emitted as a foreign element.
func (t *tagBalancer) forwardedForeignRootEnteredOutput() bool {
	return !t.passthroughForeignRoots.isEmpty() &&
		t.passthroughOutputForeign.get(t.passthroughForeignRoots.getLast())
}

// indexOfPassthroughNamed returns the innermost forwarded element with this
// canonical name, or -1.
func (t *tagBalancer) indexOfPassthroughNamed(canonElementName string) int {
	indices := t.passthroughIndicesByName[canonElementName]
	if indices == nil || indices.isEmpty() {
		return -1
	}
	return indices.getLast()
}

// indexOfPassthroughSerial returns the forwarded element whose start pushed the
// node with this identity.
func (t *tagBalancer) indexOfPassthroughSerial(serial int) int {
	if serial == 0 {
		return -1
	}
	for i := t.passthroughSerials.size() - 1; i >= 0; i-- {
		if t.passthroughSerials.get(i) == serial {
			return i
		}
	}
	return -1
}

// closePassthroughsInside closes, innermost first, the forwarded elements opened
// inside the entry at stackIndex: those forwarded after it was added.  Called
// before that entry's own close is sent, or before it is removed because the
// receiver below already closed it, in which case nothing is sent.
func (t *tagBalancer) closePassthroughsInside(stackIndex int, emitCloseTags bool) {
	for !t.passthroughDepths.isEmpty() && t.passthroughDepths.getLast() > stackIndex {
		t.popPassthrough(emitCloseTags)
	}
}

// popPassthrough closes the innermost forwarded element, sending its end tag if
// asked.
func (t *tagBalancer) popPassthrough(emitCloseTag bool) {
	last := len(t.passthroughNames) - 1
	canonElementName := t.passthroughNames[last]
	t.passthroughNames = t.passthroughNames[:last]
	passthroughElement := tbMeta.metadata.indexForName(toLower(canonElementName))
	if hasSpecialTextMode(passthroughElement) {
		t.passthroughSpecialTextModeDepth--
	}
	indices := t.passthroughIndicesByName[canonElementName]
	indices.removeLast()
	if indices.isEmpty() {
		delete(t.passthroughIndicesByName, canonElementName)
	}
	t.passthroughDepths.removeLast()
	t.passthroughSerials.removeLast()
	t.passthroughOutputForeign.clear(last)
	if !t.passthroughForeignRoots.isEmpty() && t.passthroughForeignRoots.getLast() == last {
		t.passthroughForeignRoots.removeLast()
	}
	if emitCloseTag {
		t.underlying.closeTag(canonElementName)
	}
	if t.hasForeignRootPendingTableReturn && t.foreignRootPendingTableReturn == canonElementName {
		t.hasForeignRootPendingTableReturn = false
		t.foreignRootPendingTableReturn = ""
	}
}

// popPassthroughsForwardedSince forgets, without sending anything, the
// forwarded elements recorded after the first count: the receiver below has
// already popped them.
func (t *tagBalancer) popPassthroughsForwardedSince(count int) {
	for count >= 0 && len(t.passthroughNames) > count {
		t.popPassthrough(false)
	}
}

// closePassthroughByName closes a forwarded element whose end tag the foreign
// tracker did not treat as popping it, either because HTML content was open
// inside an integration point, where a browser ignores the end tag, or because
// the tracker never knew the element.  The receiver below honors the end tag, so
// the tracker follows what was written.
func (t *tagBalancer) closePassthroughByName(passthrough int) {
	serial := t.passthroughSerials.get(passthrough)
	t.closePassthrough(passthrough, true)
	t.foreignContent.popNodeWithSerial(serial)
}

// closePassthrough closes the forwarded element at passthrough, after every
// entry and forwarded element opened inside it, innermost first.  The entries
// inside it are closed implicitly, so formatting among them resumes around
// later content as a browser reconstructs it.
func (t *tagBalancer) closePassthrough(passthrough int, emitCloseTags bool) {
	depth := t.passthroughDepths.get(passthrough)
	if depth < t.openElements.size() {
		t.closeStackEntriesFrom(depth, emitCloseTags)
	}
	for len(t.passthroughNames)-1 > passthrough {
		t.popPassthrough(emitCloseTags)
	}
	t.popPassthrough(emitCloseTags)
}

// closeStackEntriesFrom implicitly closes every entry from fromIndex up,
// innermost first, along with the forwarded elements inside each, as the
// descendants of an explicitly closed element are closed in closeStackFrom.
func (t *tagBalancer) closeStackEntriesFrom(fromIndex int, emitCloseTags bool) {
	closesTemplate := false
	for i, n := fromIndex, t.openElements.size(); i < n; i++ {
		if t.openElements.get(i) == tbMeta.templateTag {
			closesTemplate = true
		}
	}
	if closesTemplate {
		// Formatting inside template content must not resume outside it.
		t.toResumeInReverse.clear()
		t.resumeOnlyOutsideRawText.clear()
	}
	for i := t.openElements.size() - 1; i >= fromIndex; i-- {
		unclosed := t.openElements.get(i)
		resumedFromListItemStart := t.resumedFormattingFromListItemStart.get(i)
		t.closePassthroughsInside(i, emitCloseTags)
		if emitCloseTags && t.shouldSendClose(i) {
			t.underlying.closeTag(tbMeta.metadata.canonNameForIndex(unclosed))
		}
		if unclosed == tbMeta.templateTag {
			closesTemplate = false
		} else if !closesTemplate && tbMeta.metadata.resumableElement(unclosed) {
			t.queueForResumptionFromListStart(unclosed, resumedFromListItemStart)
		}
		t.discardStackSuffix(i)
	}
}

// emittedForeignFormAbove returns the nearest emitted foreign form whose lexical
// close clears an older pointer.
func (t *tagBalancer) emittedForeignFormAbove(pointerTarget int) int {
	for i := t.openElements.size() - 1; i > pointerTarget; i-- {
		if t.openElements.get(i) == tbMeta.formTag &&
			t.inputElementsInForeignContent.get(i) &&
			t.sentToUnderlying.get(i) &&
			t.outputElements.get(i) == tbMeta.formTag &&
			t.outputElementsInForeignContent.get(i) {
			return i
		}
	}
	return -1
}

// closeStackFrom closes and removes index and every logical descendant.
func (t *tagBalancer) closeStackFrom(index, closedElement int) {
	t.closeStackFromEmitting(index, closedElement, true)
}

// closeStackFromEmitting removes a suffix, optionally emitting closes not
// already sent by policy.
func (t *tagBalancer) closeStackFromEmitting(index, closedElement int, emitCloseTags bool) {
	freeItemAfterSelect := -1
	for i, n := index, t.openElements.size(); i < n; i++ {
		if t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
			t.outputElements.get(i) == tbMeta.selectTag &&
			!t.outputElementsInForeignContent.get(i) {
			candidate := t.freeOutputListItemBelow(i)
			if candidate >= 0 && candidate < index {
				freeItemAfterSelect = candidate
			}
			break
		}
	}
	emittedItemList := -1
	if closedElement == tbMeta.liTag && index > 0 &&
		t.openElements.get(index) == tbMeta.liTag &&
		t.sentToUnderlying.get(index) && !t.pushedOut.get(index) &&
		t.outputElements.get(index) == tbMeta.liTag &&
		!t.outputElementsInForeignContent.get(index) {
		parent := index - 1
		parentElement := t.openElements.get(parent)
		if (parentElement == tbMeta.ulTag || parentElement == tbMeta.olTag) &&
			t.inputElementSerials.get(parent) == 0 &&
			t.sentToUnderlying.get(parent) && !t.pushedOut.get(parent) &&
			t.outputElements.get(parent) == noOutputElement {
			emittedItemList = parent
		}
	}
	t.forgetListOutputContextsFrom(index)
	if closedElement == tbMeta.tableTag &&
		t.outputElements.get(index) == tbMeta.tableTag &&
		t.sentToUnderlying.get(index) && !t.pushedOut.get(index) &&
		!t.outputElementsInForeignContent.get(index) {
		t.outputlessTablePartsMayBeOpen = false
		t.outputlessTablePartsOpenedAtEvent = -1
	}
	if closedElement == tbMeta.tableTag && t.outputElements.get(index) != tbMeta.tableTag {
		t.detachOutputlessTableWithEmittedParts(index)
		for i, n := index+1, t.openElements.size(); i < n; i++ {
			outputElement := t.outputElements.get(i)
			if t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
				outputElement != noOutputElement &&
				tbMeta.tableParts.get(outputElement) {
				t.markOutputlessTablePartsMayBeOpen()
				break
			}
		}
	}
	if closedElement == tbMeta.templateTag {
		// Formatting inside template content must not resume outside it.
		t.toResumeInReverse.clear()
		t.resumeOnlyOutsideRawText.clear()
	}
	for last := t.openElements.size() - 1; last > index; last-- {
		unclosed := t.openElements.get(last)
		resumedFromListItemStart := t.resumedFormattingFromListItemStart.get(last)
		sendClose := emitCloseTags && t.shouldSendClose(last)
		t.closePassthroughsInside(last, emitCloseTags)
		t.openElements.remove(last)
		t.inputElementSerials.remove(last)
		t.outputElements.remove(last)
		t.resumedFormattingFromListItemStart.clear(last)
		if sendClose {
			t.underlying.closeTag(tbMeta.metadata.canonNameForIndex(unclosed))
		}
		t.sentToUnderlying.clear(last)
		t.inputElementsInForeignContent.clear(last)
		t.outputElementsInForeignContent.clear(last)
		t.outputElementsStartForeignContent.clear(last)
		t.formPointerTargets.clear(last)
		t.clearedFormPointerTargets.clear(last)
		t.staleOutputFormPointerTargets.clear(last)
		t.pushedOut.clear(last)
		t.impliedInputTables.clear(last)
		t.outputlessImpliedSelects.clear(last)
		t.outputTableUnavailable.clear(last)
		t.outputlessTablesWithEmittedParts.clear(last)
		t.pushedMappedTemplateOutputOpen.clear(last)
		t.suppressedMappedForeignSubtrees.clear(last)
		if closedElement != tbMeta.templateTag && tbMeta.metadata.resumableElement(unclosed) {
			t.queueForResumptionFromListStart(unclosed, resumedFromListItemStart)
		}
	}
	t.closePassthroughsInside(index, emitCloseTags)
	if emitCloseTags && t.shouldSendClose(index) {
		t.underlying.closeTag(tbMeta.metadata.canonNameForIndex(closedElement))
	}
	t.sentToUnderlying.clear(index)
	t.inputElementsInForeignContent.clear(index)
	t.outputElementsInForeignContent.clear(index)
	t.outputElementsStartForeignContent.clear(index)
	t.formPointerTargets.clear(index)
	t.clearedFormPointerTargets.clear(index)
	t.staleOutputFormPointerTargets.clear(index)
	t.pushedOut.clear(index)
	t.impliedInputTables.clear(index)
	t.outputlessImpliedSelects.clear(index)
	t.outputTableUnavailable.clear(index)
	t.outputlessTablesWithEmittedParts.clear(index)
	t.pushedMappedTemplateOutputOpen.clear(index)
	t.suppressedMappedForeignSubtrees.clear(index)
	t.openElements.remove(index)
	t.inputElementSerials.remove(index)
	t.outputElements.remove(index)
	t.resumedFormattingFromListItemStart.clear(index)
	if emittedItemList >= 0 {
		t.outputlessImpliedListAfterEmittedItem = emittedItemList
	}
	if freeItemAfterSelect >= 0 {
		t.outputListItemAfterClosedSelect = freeItemAfterSelect
	}
}

// formWillEmitAsHTML reports whether the policy will emit this input form as an
// HTML form.
func (t *tagBalancer) formWillEmitAsHTML(attrs []string) bool {
	if policy, ok := t.underlying.(formPointerPolicy); ok {
		return policy.prepareForFormStart(attrs)
	}
	// Without policy feedback, names pass through unchanged.
	if _, ok := t.underlying.(openTagOutputPolicy); !ok {
		return true
	}
	return false
}

// clearFormPointerWithBalancedPair emits the ignored start and pointer-clearing
// end as a balanced pair.
func (t *tagBalancer) clearFormPointerWithBalancedPair() bool {
	if t.effectiveNestingDepth() >= t.nestingLimit {
		return false
	}
	if policy, ok := t.underlying.(formPointerPolicy); ok {
		return policy.clearFormPointerWithBalancedPair()
	}
	if _, ok := t.underlying.(openTagOutputPolicy); ok {
		return false
	}
	t.underlying.openTag("form", nil)
	t.underlying.closeTag("form")
	return true
}

// retireClearedOutputFormPointer makes a later emitted HTML form stable against
// another sanitization.
func (t *tagBalancer) retireClearedOutputFormPointer() {
	index := t.clearedFormPointerTargets.previousSetBit(t.openElements.size() - 1)
	if index < 0 {
		return
	}
	if !t.staleOutputFormPointerTargets.get(index) {
		// The serialized reset pair already clears this pointer.  Keep the old
		// form open: a browser can insert the new form inside it, and the
		// marker remains useful after that new form closes.
		return
	}
	if t.hasOpenHTMLOutputTableAbove(index) {
		if !t.clearFormPointerWithBalancedPair() {
			t.closeStackFrom(index, tbMeta.formTag)
		} else {
			t.staleOutputFormPointerTargets.clear(index)
		}
		return
	}
	t.retireOutputFormKeepingLogicalDescendants(index)
}

// retireOutputFormKeepingLogicalDescendants closes a form and its output
// descendants while retaining their logical input entries.  An input template or
// foreign element still determines how later input end tags are interpreted even
// when the policy dropped it or the output stack had to be retired first.
func (t *tagBalancer) retireOutputFormKeepingLogicalDescendants(formIndex int) {
	oldSize := t.openElements.size()
	descendantCount := oldSize - formIndex - 1
	descendants := make([]int, descendantCount)
	descendantSerials := make([]int, descendantCount)
	descendantOutputs := make([]int, descendantCount)
	descendantsAreForeign := make([]bool, descendantCount)
	descendantOutputsAreForeign := make([]bool, descendantCount)
	descendantOutputsStartForeign := make([]bool, descendantCount)
	descendantsWereSent := make([]bool, descendantCount)
	descendantFormPointerTargets := make([]bool, descendantCount)
	descendantClearedFormPointerTargets := make([]bool, descendantCount)
	descendantStaleFormPointerTargets := make([]bool, descendantCount)
	descendantsArePushedOut := make([]bool, descendantCount)
	descendantsAreImpliedInputTables := make([]bool, descendantCount)
	descendantsAreOutputlessImpliedSelects := make([]bool, descendantCount)
	descendantOutputTablesWereUnavailable := make([]bool, descendantCount)
	descendantOutputlessTablesHadEmittedParts := make([]bool, descendantCount)
	descendantSuppressedMappedForeignTemplates := make([]bool, descendantCount)
	descendantFormattingFromListItemStart := make([]bool, descendantCount)
	for i := 0; i < descendantCount; i++ {
		stackIndex := formIndex + 1 + i
		descendants[i] = t.openElements.get(stackIndex)
		descendantSerials[i] = t.inputElementSerials.get(stackIndex)
		descendantOutputs[i] = t.outputElements.get(stackIndex)
		descendantsAreForeign[i] = t.inputElementsInForeignContent.get(stackIndex)
		descendantOutputsAreForeign[i] = t.outputElementsInForeignContent.get(stackIndex)
		descendantOutputsStartForeign[i] = t.outputElementsStartForeignContent.get(stackIndex)
		descendantsWereSent[i] = t.sentToUnderlying.get(stackIndex)
		descendantFormPointerTargets[i] = t.formPointerTargets.get(stackIndex)
		descendantClearedFormPointerTargets[i] = t.clearedFormPointerTargets.get(stackIndex)
		descendantStaleFormPointerTargets[i] = t.staleOutputFormPointerTargets.get(stackIndex)
		descendantsArePushedOut[i] = t.pushedOut.get(stackIndex)
		descendantsAreImpliedInputTables[i] = t.impliedInputTables.get(stackIndex)
		descendantsAreOutputlessImpliedSelects[i] = t.outputlessImpliedSelects.get(stackIndex)
		descendantOutputTablesWereUnavailable[i] = t.outputTableUnavailable.get(stackIndex)
		descendantOutputlessTablesHadEmittedParts[i] = t.outputlessTablesWithEmittedParts.get(stackIndex)
		descendantSuppressedMappedForeignTemplates[i] = t.suppressedMappedForeignSubtrees.get(stackIndex)
		descendantFormattingFromListItemStart[i] = t.resumedFormattingFromListItemStart.get(stackIndex)
	}
	// Close the output suffix explicitly.  The library policy would do this
	// itself when it sees </form>, but an arbitrary receiver only sees the
	// events we send it and must receive a balanced close for every open.
	for i := oldSize - 1; i > formIndex; i-- {
		t.closePassthroughsInside(i, true)
		if t.shouldSendClose(i) {
			t.underlying.closeTag(tbMeta.metadata.canonNameForIndex(t.openElements.get(i)))
		}
	}
	t.closePassthroughsInside(formIndex, true)
	if t.sentToUnderlying.get(formIndex) && !t.pushedOut.get(formIndex) {
		t.underlying.closeTag("form")
	}
	t.forgetListOutputContextsFrom(formIndex)
	for i := oldSize - 1; i >= formIndex; i-- {
		t.openElements.remove(i)
		t.inputElementSerials.remove(i)
		t.outputElements.remove(i)
		t.resumedFormattingFromListItemStart.clear(i)
		t.sentToUnderlying.clear(i)
		t.inputElementsInForeignContent.clear(i)
		t.outputElementsInForeignContent.clear(i)
		t.outputElementsStartForeignContent.clear(i)
		t.formPointerTargets.clear(i)
		t.clearedFormPointerTargets.clear(i)
		t.staleOutputFormPointerTargets.clear(i)
		t.pushedOut.clear(i)
		t.impliedInputTables.clear(i)
		t.outputlessImpliedSelects.clear(i)
		t.outputTableUnavailable.clear(i)
		t.outputlessTablesWithEmittedParts.clear(i)
		t.pushedMappedTemplateOutputOpen.clear(i)
		t.suppressedMappedForeignSubtrees.clear(i)
	}
	for i := descendantCount - 1; i >= 0; i-- {
		if tbMeta.metadata.resumableElement(descendants[i]) {
			t.queueForResumptionFromListStart(descendants[i], descendantFormattingFromListItemStart[i])
		}
	}
	for i := 0; i < descendantCount; i++ {
		if tbMeta.metadata.resumableElement(descendants[i]) {
			continue
		}
		stackIndex := t.openElements.size()
		t.openElements.add(descendants[i])
		t.inputElementSerials.add(descendantSerials[i])
		t.outputElements.add(descendantOutputs[i])
		t.resumedFormattingFromListItemStart.setBit(stackIndex, descendantFormattingFromListItemStart[i])
		t.sentToUnderlying.setBit(stackIndex, descendantsArePushedOut[i] && descendantsWereSent[i])
		t.inputElementsInForeignContent.setBit(stackIndex, descendantsAreForeign[i])
		t.outputElementsInForeignContent.setBit(stackIndex, descendantOutputsAreForeign[i])
		t.outputElementsStartForeignContent.setBit(stackIndex, descendantOutputsStartForeign[i])
		t.formPointerTargets.setBit(stackIndex, descendantFormPointerTargets[i])
		t.clearedFormPointerTargets.setBit(stackIndex, descendantClearedFormPointerTargets[i])
		t.staleOutputFormPointerTargets.setBit(stackIndex, descendantStaleFormPointerTargets[i])
		t.pushedOut.setBit(stackIndex, descendantsArePushedOut[i])
		t.impliedInputTables.setBit(stackIndex, descendantsAreImpliedInputTables[i])
		t.outputlessImpliedSelects.setBit(stackIndex, descendantsAreOutputlessImpliedSelects[i])
		t.outputTableUnavailable.setBit(stackIndex, descendantOutputTablesWereUnavailable[i])
		t.outputlessTablesWithEmittedParts.setBit(stackIndex, descendantOutputlessTablesHadEmittedParts[i])
		t.pushedMappedTemplateOutputOpen.clear(stackIndex)
		t.suppressedMappedForeignSubtrees.setBit(stackIndex, descendantSuppressedMappedForeignTemplates[i])
	}
}

// hasOpenHTMLOutputTableAbove reports whether an emitted HTML table is still
// physically open above the form, with no emitted HTML template changing the
// form-end-tag rules.
func (t *tagBalancer) hasOpenHTMLOutputTableAbove(formIndex int) bool {
	sawTable := false
	for i, n := formIndex+1, t.openElements.size(); i < n; i++ {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) ||
			t.outputElementsInForeignContent.get(i) {
			continue
		}
		outputElement := t.outputElements.get(i)
		if outputElement == tbMeta.templateTag {
			return false
		}
		if outputElement == tbMeta.tableTag {
			sawTable = true
		}
	}
	return sawTable
}

// hasOpenHTMLOutputTemplate reports whether an emitted HTML template is open on
// the logical output stack.
func (t *tagBalancer) hasOpenHTMLOutputTemplate() bool {
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
			!t.outputElementsInForeignContent.get(i) &&
			t.outputElements.get(i) == tbMeta.templateTag {
			return true
		}
	}
	return false
}

// hasOpenElementInScope reports whether elIndex occurs before its end-tag scope
// is bounded.
func (t *tagBalancer) hasOpenElementInScope(elIndex int) bool {
	blockingScopes := tbMeta.scopeForEndTag[elIndex]
	for i := t.openElements.size() - 1; i >= 0; i-- {
		openElementIndex := t.openElements.get(i)
		if openElementIndex == elIndex {
			return true
		}
		if tbMeta.scopesByElement[openElementIndex]&blockingScopes != 0 {
			return false
		}
	}
	return false
}

// isInterElementWhitespace reports whether text is the value of an inter-element
// whitespace text node as defined by HTML5.
//
// This is the kind of text that is often inserted by HTML authors to nicely
// indent their HTML documents and which (modulo unconventional use of
// white-space:pre) are not apparent to the end-user.
func isInterElementWhitespace(text string) bool {
	for i := 0; i < len(text); i++ {
		if !isHTMLSpace(rune(text[i])) {
			return false
		}
	}
	return true
}

// mayHavePhysicalOutputTable reports whether downstream can still be in a
// physical table insertion mode.
func (t *tagBalancer) mayHavePhysicalOutputTable() bool {
	if t.policyOnlyTableMayBeOpen {
		return true
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
			t.outputElements.get(i) == tbMeta.tableTag &&
			!t.outputElementsInForeignContent.get(i) {
			return true
		}
	}
	return false
}

// outputTableNeedsTextPreparation reports whether input balancing missed text
// foster-parenting in the output.
func (t *tagBalancer) outputTableNeedsTextPreparation(tableContext int) bool {
	// A literal-content element above a table consumes text in its own
	// tokenizer state instead of applying the table insertion mode.
	last := -1
	if tableContext >= 0 {
		last = tableContext
	}
	for i := t.openElements.size() - 1; i > last; i-- {
		if !t.sentToUnderlying.get(i) || t.pushedOut.get(i) {
			continue
		}
		outputElement := t.outputElements.get(i)
		if outputElement == noOutputElement {
			continue
		}
		if hasSpecialTextMode(outputElement) {
			return false
		}
		break
	}
	if tableContext == policyOnlyTableContext {
		return true
	}
	return tableContext >= 0 && tableContext < t.openElements.size() &&
		(t.openElements.get(tableContext) != t.outputElements.get(tableContext) ||
			!t.outputSuffixMatchesInput(tableContext))
}

func (t *tagBalancer) text(text string) {
	t.resetMappedForeignTableSuppressionIfPolicyEnded()
	t.resetDroppedSuppressedTableIfPolicyEnded()
	t.syncOutputSelectState()
	isInterElementWhitespaceText := isInterElementWhitespace(text)
	tablePolicy := t.pushedOutTablePolicy()
	suppressingPolicySubtree := tablePolicy != nil && tablePolicy.isSuppressingOutputAndContent()
	if isInterElementWhitespaceText {
		nOpenElements := t.openElements.size()
		if nOpenElements != 0 {
			top := t.openElements.get(nOpenElements - 1)
			if !tbMeta.metadata.canContainText(top) ||
				// Use this as a proxy for whether or not a manufactured node is
				// needed.  If it is, then skip the inter-element space and don't
				// manufacture a node.
				len(tbMeta.metadata.impliedElementList(top, tbMeta.aTag)) != 0 {
				return
			}
		}
	} else if !suppressingPolicySubtree {
		t.insertionPointIsInForeignContent = t.textIsInForeignContent()
		t.prepareForContent(textNode)
		if t.mayHavePhysicalOutputTable() {
			outputTableContext := t.outputTableContextForStart()
			if outputTableContext != -1 && t.outputTableNeedsTextPreparation(outputTableContext) {
				t.retireOutputTableForFosteredContent(outputTableContext)
			}
		}
	}

	// The nesting limit bounds how deep the *output* nests; it is not a licence
	// to drop content.  Suppressing the text here meant that markup nested past
	// the limit came out as a well-formed stack of empty elements with the
	// author's text deleted from the middle of it, silently.  Emit the text and
	// let it flatten into the deepest element we did open, which is what a
	// browser's own depth limit does.  Text is escaped downstream, so it cannot
	// become markup.
	//
	// The exception is content the policy would have suppressed had it seen the
	// start tag we dropped: a <script> body must not resurface as visible text
	// just because it sat below the limit.
	stackTopIndex := t.openElements.size() - 1
	if t.droppedSkippableDepth == 0 &&
		(stackTopIndex < 0 || !t.suppressedMappedForeignSubtrees.get(stackTopIndex)) {
		if !isInterElementWhitespaceText && t.hasOpenHTMLOutputSelect() {
			t.outputSelectHasText = true
		}
		t.underlying.text(text)
	}
}

func isHeaderElement(elIndex int) bool {
	return isHeaderElementName(tbMeta.metadata.canonNameForIndex(elIndex))
}

func isHeaderElementName(canonElementName string) bool {
	return len(canonElementName) == 2 &&
		(canonElementName[0]|32) == 'h' &&
		canonElementName[1] <= '9'
}

// writtenAsRawTextElement reports whether content this element holds is read as
// text in the output too.  The renderer writes xmp, listing and plaintext as
// pre, whose content a browser reads as markup, so formatting is reconstructed
// for them as it is for any other element; one of them, xmp, is also the one
// raw-text start tag whose own rule reconstructs it.
func writtenAsRawTextElement(elementIndex int) bool {
	name := tbMeta.metadata.canonNameForIndex(elementIndex)
	return hasSpecialTextMode(elementIndex) && name == safeName(name)
}

func hasSpecialTextMode(elementIndex int) bool {
	name := tbMeta.metadata.canonNameForIndex(elementIndex)
	switch modeForTag(name) {
	case pcdata, voidElements:
		return false
	case cdata, cdataSometimes, rcdata, plainText:
		return true
	}
	panic("unreachable mode for " + name)
}

// The scopes an element bounds when a close tag searches the stack, from
// w3c.github.io/html/single-page.html#as-that-element-in-the-specific-scope.
const (
	inScope = 1
	// buttonScope is the in scope, plus button.
	buttonScope = 2
	// listItemScope is the in scope, plus dir, ol and ul.
	listItemScope = 4
	// tableScope is html, table and template.
	tableScope = 8
	// selectScope is every element but optgroup and option.
	selectScope = 16
	// nofeatureScope is the deliberate barrier the nofeature elements make.
	nofeatureScope = 32
	// allScopes is every scope bit set, as the nofeature elements are.
	allScopes = inScope | buttonScope | listItemScope | tableScope | selectScope | nofeatureScope
)

// closeTag ensures that the element with the given name, and every element
// opened inside it, are closed in the output, and that this receiver's stack
// agrees with what the output holds.
func (t *tagBalancer) closeTag(elementName string) {
	if t.hasPendingUnrecognizedHTMLTextElement {
		closesPendingTextElement :=
			toLower(t.pendingUnrecognizedHTMLTextElement) == toLower(elementName)
		t.retirePendingUnrecognizedHTMLTextElement()
		if closesPendingTextElement {
			return
		}
	}
	t.resetMappedForeignTableSuppressionIfPolicyEnded()
	t.resetDroppedSuppressedTableIfPolicyEnded()
	t.syncOutputSelectState()
	canonElementName := canonicalElementName(elementName)

	elIndex := tbMeta.metadata.indexForName(canonElementName)
	if elIndex == tbMeta.selectTag {
		t.retireOutputlessImpliedListBeforeContent()
		if !t.hasOpenTemplateElement() {
			t.htmlInputSelectIsOpen = false
		}
	}
	parsingTemplateContents := elIndex == tbMeta.formTag && t.hasOpenTemplateElement()
	formElementPointerWasSet := elIndex == tbMeta.formTag &&
		t.foreignContent.formElementPointerIsSet()
	var retiredFormPolicy formPointerPolicy
	if elIndex == tbMeta.formTag {
		if p, ok := t.underlying.(formPointerPolicy); ok {
			retiredFormPolicy = p
		}
	}
	hasRetiredFormTextContext := retiredFormPolicy != nil &&
		retiredFormPolicy.hasRetiredFormTextContext()
	retiredFormEndIsInScope := !hasRetiredFormTextContext ||
		retiredFormPolicy.retiredFormTextContextAllowsEndTag()
	foreignRootBefore := t.foreignContent.outermostForeignElementName()
	_, outputForeignRootBeforePresent := t.outputForeignContentRootName()
	forwardedPart := -1
	if tbMeta.tableParts.get(elIndex) {
		forwardedPart = t.indexOfPassthroughNamed(canonElementName)
	}
	if !t.pushedOut.isEmpty() && t.foreignContent.isInForeignContent() &&
		!t.foreignContent.hasForeignElementNamed(canonElementName) &&
		!t.hasOpenElementInScope(elIndex) {
		// The foreign end-tag algorithm reprocesses this under HTML rules, but
		// the pushed-out table bounds its scope and there is no target before
		// that boundary, so the end tag is ignored.  Keeping the known foreign
		// current node prevents later foreign names from being balanced as HTML
		// or spuriously returning to the table.
		t.foreignContent.ignoreEndTagUnderHtmlRules()
	} else if forwardedPart >= 0 && t.passthroughSerials.get(forwardedPart) == 0 &&
		t.foreignContent.isInForeignContent() &&
		!t.foreignContent.hasForeignElementNamed(canonElementName) {
		// A table part forwarded as the foreign element its output is, while
		// the input parser ignored its start at an integration point, has no
		// node in the input parser.  Its end tag is a stray table-scoped end tag
		// there, which a browser ignores without leaving the foreign context, so
		// the tracker is told so instead of giving up on the context; giving up
		// put the list item back inside the root for the next foreign sibling
		// (#492).  With a foreign node of that name open further out, the foreign
		// end-tag algorithm walks through the integration point and pops that
		// node instead, so the tracker processes the end tag as usual.
		t.foreignContent.ignoreEndTagUnderHtmlRules()
	} else {
		t.foreignContent.processEndTag(canonElementName)
	}
	usesForeignContentRules := t.foreignContent.lastTagUsedForeignContentRules
	// As for a start tag, judged by the output once the tracker is unknown,
	// unless the form that holds the pointer is still open: this end tag then
	// closes it under the HTML rules its start was judged by, whatever the
	// output namespace is now, and the pointer goes with it.  Judging the end
	// afresh left the pointer set when a form in an integration point closed
	// after the tracker gave up, and every later form was dropped for it.
	formUsesHTMLPointerRules := elIndex == tbMeta.formTag &&
		!usesForeignContentRules &&
		!parsingTemplateContents &&
		(!(t.foreignContent.isUnknown() && outputForeignRootBeforePresent) ||
			t.formPointerTargets.previousSetBit(t.openElements.size()-1) >= 0)
	if formUsesHTMLPointerRules && retiredFormEndIsInScope {
		t.foreignContent.clearFormElementPointer()
	}
	if elIndex == tbMeta.tableTag && t.droppedSuppressedTableDepth != 0 {
		suppressedTable := t.suppressedMappedForeignTableIndex()
		if suppressedTable >= 0 && !t.hasOpenTableAbove(suppressedTable) {
			t.droppedSuppressedTableDepth--
			return
		}
	}
	if !t.pushedOut.isEmpty() && foreignRootBefore != "" &&
		!usesForeignContentRules && t.foreignContent.outermostForeignElementName() == "" {
		if outputForeignRootBeforePresent {
			t.foreignRootPendingTableReturn = foreignRootBefore
			t.hasForeignRootPendingTableReturn = true
		} else {
			t.hasForeignRootPendingTableReturn = false
		}
	}
	if t.droppedSuppressedOptionDepth != 0 {
		tablePolicy := t.pushedOutTablePolicy()
		if tablePolicy == nil || !tablePolicy.isSuppressingOutputAndContent() {
			t.resetDroppedSuppressedOption()
		} else if elIndex == tbMeta.optionTag &&
			!t.hasTrackedOptionAtOrAbove(t.droppedSuppressedOptionStackDepth) {
			t.droppedSuppressedOptionDepth--
			if t.droppedSuppressedOptionDepth == 0 {
				if t.droppedSuppressedOptionOwnsPolicyEntry {
					t.discardStackSuffix(t.droppedSuppressedOptionStackDepth)
					t.popPassthroughsForwardedSince(t.droppedSuppressedOptionPassthroughDepth)
					t.underlying.closeTag(canonElementName)
				}
				t.resetDroppedSuppressedOption()
			}
			return
		}
	}
	if t.droppedSkippableDepth != 0 && t.contentIsSkippable(canonElementName) {
		t.droppedSkippableDepth--
	}

	if usesForeignContentRules {
		// The end tag matched a foreign node, and a browser pops that node and
		// every node above it.  Close the entries for the popped nodes by
		// identity, innermost first.  Local names are never searched: a node
		// dropped at the nesting limit, or already closed, matches nothing and
		// so cannot reach an older element with the same name.
		t.closeForeignElementsPoppedByLastEndTag()
		return
	}
	if elIndex == tbMeta.formTag && formUsesHTMLPointerRules &&
		formElementPointerWasSet && hasRetiredFormTextContext {
		if !retiredFormEndIsInScope {
			return
		}
		if retiredFormPolicy.closeRetiredFormTextContext() {
			// The input form was inserted outside the table this receiver
			// implied, then popped only from the serialized output.  The policy
			// kept its logical text context, and this effective form end removes
			// precisely that entry without disturbing descendants left open by
			// the browser.
			return
		}
	}
	if elIndex == tbMeta.unrecognizedTag {
		// Forwarded only for an element the receiver below still has open, after
		// everything opened inside it.  A stray end tag closes nothing.
		if passthrough := t.indexOfPassthroughNamed(canonElementName); passthrough >= 0 {
			t.closePassthroughByName(passthrough)
		}
		return
	}

	// Ensure that index is in the scope of closeable elements.  This
	// approximates the "has an element in *** scope" predicates defined at
	// http://www.whatwg.org/specs/web-apps/current-work/multipage/syntax.html
	// #has-an-element-in-the-specific-scope
	blockingScopes := tbMeta.scopeForEndTag[elIndex]

	index := -1
	pointerTarget := -1
	formEndUsesPointer := formUsesHTMLPointerRules
	{
		if formEndUsesPointer {
			if !formElementPointerWasSet {
				// A foreign form can have been popped from the browser's stack by
				// an HTML breakout while its lexical output still needs
				// balancing.  With no HTML form pointer to act on, close that
				// logical entry by name as the foreign end-tag path would have
				// done.
				for i := t.openElements.size() - 1; i >= 0; i-- {
					if t.openElements.get(i) == tbMeta.formTag &&
						t.inputElementsInForeignContent.get(i) {
						index = i
						break
					}
				}
				if index < 0 {
					return
				}
			} else {
				pointerTarget = t.formPointerTargets.previousSetBit(t.openElements.size() - 1)
				if pointerTarget >= 0 {
					foreignForm := t.emittedForeignFormAbove(pointerTarget)
					if foreignForm >= 0 {
						// A later HTML breakout can leave a foreign form lexically
						// open after the browser has popped it.  Its explicit end
						// tag closes that lexical form but, under HTML rules,
						// clears the older form pointer without popping the
						// descendants of the older form.  Mirror both effects.
						outputFormOwnsPointer := t.sentToUnderlying.get(pointerTarget) &&
							t.outputElements.get(pointerTarget) == tbMeta.formTag &&
							!t.outputElementsInForeignContent.get(pointerTarget)
						t.formPointerTargets.clear(pointerTarget)
						if outputFormOwnsPointer {
							t.clearedFormPointerTargets.set(pointerTarget)
							t.staleOutputFormPointerTargets.clear(pointerTarget)
						}
						t.closeStackFrom(foreignForm, tbMeta.formTag)
						return
					}
					inScope := true
					for i := t.openElements.size() - 1; i > pointerTarget; i-- {
						openElement := t.openElements.get(i)
						if !t.inputElementsInForeignContent.get(i) &&
							!t.isOutputlessSyntheticScopeBoundary(i) &&
							tbMeta.scopesByElement[openElement]&blockingScopes != 0 {
							inScope = false
							break
						}
					}
					if inScope {
						index = pointerTarget
					}
				}
			}
		} else if isHeaderElementName(canonElementName) {
			// Let any of </h1>, </h2>, ... close other header tags.
			for i := t.openElements.size() - 1; i >= 0; i-- {
				openElementIndex := t.openElements.get(i)
				if isHeaderElement(openElementIndex) {
					elIndex = openElementIndex
					index = i
					// This is a dead store, but not setting is a maintenance
					// hazard.
					canonElementName = tbMeta.metadata.canonNameForIndex(openElementIndex)
					break
				}
				openElementScope := tbMeta.scopesByElement[openElementIndex]
				if !t.isOutputlessSyntheticScopeBoundary(i) &&
					openElementScope&blockingScopes != 0 {
					break
				}
			}
		} else {
			for i := t.openElements.size() - 1; i >= 0; i-- {
				openElementIndex := t.openElements.get(i)
				if openElementIndex == elIndex {
					if elIndex == tbMeta.selectTag &&
						t.outputlessImpliedSelects.get(i) &&
						t.hasOpenHTMLOutputSelectBelow(i) {
						// This implied select established no scope in the output.
						// Its end tag reaches the physical select below, so close
						// both logical entries together.
						continue
					}
					index = i
					break
				}
				openElementScope := tbMeta.scopesByElement[openElementIndex]
				if !t.isOutputlessSyntheticScopeBoundary(i) &&
					openElementScope&blockingScopes != 0 {
					break
				}
			}
		}
	}
	{
		// A table part forwarded directly into foreign output is closed by name
		// when the foreign tracker no longer knows it, as after an HTML breakout.
		// It is the innermost element of this name if it was forwarded after the
		// entry found above.
		passthrough := t.indexOfPassthroughNamed(canonElementName)
		if passthrough >= 0 &&
			(index < 0 || t.passthroughDepths.get(passthrough) > index) {
			t.closePassthroughByName(passthrough)
			return
		}
	}
	if index < 0 {
		if formEndUsesPointer && pointerTarget >= 0 {
			t.formPointerTargets.clear(pointerTarget)
			outputFormOwnsPointer := t.sentToUnderlying.get(pointerTarget) &&
				t.outputElements.get(pointerTarget) == tbMeta.formTag &&
				!t.outputElementsInForeignContent.get(pointerTarget)
			if outputFormOwnsPointer {
				t.clearedFormPointerTargets.set(pointerTarget)
				paired := t.hasOpenHTMLOutputTableAbove(pointerTarget) &&
					t.clearFormPointerWithBalancedPair()
				if !paired {
					// Keep the form's extent unchanged unless a later output form
					// actually needs the pointer.  At that point the stale form is
					// closed immediately before the new one is emitted.
					t.staleOutputFormPointerTargets.set(pointerTarget)
				}
			}
		}
		// A formatting element closed with an earlier container and queued to
		// resume is not open, but the end tag is its: a browser drops such an
		// element from its list of active formatting elements, so it is not
		// reconstructed around later content.  Forget it here too.
		if tbMeta.metadata.resumableElement(elIndex) {
			t.forgetQueuedFormatting(elIndex)
		}
		return // Don't close unopened tags.
	}

	t.closeStackFrom(index, elIndex)
}

// openTag balances the stack for a start tag and forwards it, so that the
// receiver below sees a stream of balanced events that is as close as possible
// to the stream of events received by this.
func (t *tagBalancer) openTag(elementName string, attrs []string) {
	t.retirePendingUnrecognizedHTMLTextElement()
	t.resetMappedForeignTableSuppressionIfPolicyEnded()
	t.resetDroppedSuppressedTableIfPolicyEnded()
	t.syncOutputSelectState()
	t.currentStartClosedListItem = false
	t.openTagEvent++
	canonElementName := canonicalElementName(elementName)

	elIndex := tbMeta.metadata.indexForName(canonElementName)
	inputTemplateWasOpen := t.hasOpenTemplateElement()
	inputSelectWasOpen := t.htmlInputSelectIsOpen
	if inputSelectWasOpen && !inputTemplateWasOpen && exitsHTMLSelect(canonElementName) {
		t.htmlInputSelectIsOpen = false
	}
	t.closeOpenHTMLOptionForStart(elIndex)
	parsingTemplateContents := elIndex == tbMeta.formTag && t.hasOpenTemplateElement()
	formElementPointerWasSet := elIndex == tbMeta.formTag &&
		t.foreignContent.formElementPointerIsSet()
	foreignRootBefore := t.foreignContent.outermostForeignElementName()
	_, outputForeignRootBeforePresent := t.outputForeignContentRootName()
	outputUsesForeignContentRules := t.outputStartTagUsesForeignContentRules(canonElementName, attrs)
	outputUsesHTMLIntegrationPointRules := t.outputStartTagUsesHTMLIntegrationPointRules(canonElementName, attrs)
	// Judged before this tag: queued formatting is resumed in front of it, and a
	// tag that breaks out of foreign content is still inserted after the browser
	// pops the foreign nodes, not before.
	t.insertionPointIsInForeignContent = t.textIsInForeignContent()
	t.foreignContent.processStartTag(canonElementName, attrs, false)
	usesForeignContentRules := t.foreignContent.lastTagUsedForeignContentRules
	if elIndex == tbMeta.selectTag && !inputSelectWasOpen &&
		!inputTemplateWasOpen && !usesForeignContentRules {
		t.htmlInputSelectIsOpen = true
	}
	// The HTML form-pointer rules apply to an HTML form outside template
	// contents.  When the input tracker can no longer tell HTML from foreign
	// content, follow the output: a browser parsing it consults the pointer only
	// outside SVG and MathML, so a form emitted inside a foreign root must not
	// be dropped, or latch the pointer, as if it were HTML.
	formUsesHTMLPointerRules := elIndex == tbMeta.formTag &&
		!usesForeignContentRules &&
		!parsingTemplateContents &&
		!(t.foreignContent.isUnknown() && outputForeignRootBeforePresent)
	startSerial := t.foreignContent.lastStartTagPushedSerial
	tablePolicyAtStart := t.pushedOutTablePolicy()
	suppressingPolicySubtree := tablePolicyAtStart != nil &&
		tablePolicyAtStart.isSuppressingOutputAndContent()
	if t.droppedSuppressedOptionDepth != 0 && !suppressingPolicySubtree {
		t.resetDroppedSuppressedOption()
	}
	optionInForeignMappedSelect := elIndex == tbMeta.optionTag &&
		outputUsesForeignContentRules &&
		t.hasInputTableMappedToForeignSelectInScope()
	if optionInForeignMappedSelect {
		// The policy result cannot be queried without consuming its stateful
		// element policy.  If it renames option, the first and second parse use
		// different HTML/foreign insertion rules.  Fail closed for this rare
		// policy-produced context, including the option's contents.
		if t.droppedSuppressedOptionDepth != 0 {
			if t.droppedSuppressedOptionDepth != maxIntValue {
				t.droppedSuppressedOptionDepth++
			}
			t.reportDroppedStartTag(canonElementName)
		} else if t.effectiveNestingDepth() >= t.nestingLimit {
			if !suppressingPolicySubtree {
				// The policy-only suppression entry owns a stack entry below even
				// though nothing is emitted for it.
				tablePolicyAtStart.openTagWithoutOutputOrContent(canonElementName, attrs)
				t.droppedSuppressedOptionOwnsPolicyEntry = true
				t.droppedSuppressedOptionStackDepth = t.openElements.size()
				t.droppedSuppressedOptionPassthroughDepth = len(t.passthroughNames)
				t.droppedSuppressedOptionResumeDepth = t.toResumeInReverse.size()
			} else {
				t.droppedSuppressedOptionStackDepth = t.openElements.size()
				t.droppedSuppressedOptionResumeDepth = -1
				t.reportDroppedStartTag(canonElementName)
			}
			t.droppedSuppressedOptionDepth = 1
		} else {
			tablePolicyAtStart.openTagWithoutOutputOrContent(canonElementName, attrs)
			t.stackElementWithoutOutput(elIndex, usesForeignContentRules, startSerial)
		}
		return
	}
	if formUsesHTMLPointerRules {
		if formElementPointerWasSet {
			// Outside template contents, a browser ignores another form start
			// while its form element pointer is set.  It never reaches the
			// policy, so a listener hears of it from here, as of a tag the
			// nesting limit drops.
			t.reportDroppedStartTag(canonElementName)
			return
		}
		// foreignContent may have become unknown while retaining the
		// independently knowable pointer state, so keep that state synchronized
		// here for forms accepted after the unknown region.
		t.foreignContent.markFormElementPointerSet()
	}
	if !t.pushedOut.isEmpty() && foreignRootBefore != "" &&
		!usesForeignContentRules && t.foreignContent.outermostForeignElementName() == "" {
		if outputForeignRootBeforePresent {
			t.foreignRootPendingTableReturn = foreignRootBefore
			t.hasForeignRootPendingTableReturn = true
		} else {
			t.hasForeignRootPendingTableReturn = false
		}
	}
	mayOpenAtNestingLimit := true
	if isForeignContentRoot(canonElementName) && !usesForeignContentRules &&
		t.foreignRootArrivesInTableMode() {
		// An SVG or MathML root that HTML rules insert in a table insertion mode
		// is foster-parented like any other content there, after an open column
		// group is popped.  Anywhere else a browser inserts it where it is, so the
		// containment metadata, which has no entry for it and would imply a list
		// item or select wrapper around it, is not consulted.
		mayOpenAtNestingLimit = t.prepareForContent(elIndex)
	}
	if (usesForeignContentRules ||
		t.foreignContent.outermostForeignElementName() != "" ||
		t.hasForeignRootPendingTableReturn ||
		t.hasPushedOutputlessTableWithEmittedParts()) &&
		outputUsesForeignContentRules &&
		tbMeta.tableParts.get(elIndex) &&
		t.isOutputInForeignContent() &&
		!t.containerHasSpecialTextMode() {
		// HTML table balancing does not apply to SVG or MathML descendants, even
		// when a local name happens to be a table part.  A part whose output
		// would be foreign is forwarded as the foreign element the output parser
		// makes of it, whether the input had it under foreign rules too, or at an
		// integration point the policy dropped, or under an HTML element inside
		// one, where a browser ignores the part in the input and an implied HTML
		// table in the output would break out of the root and turn every SVG or
		// MathML sibling after it into HTML (#492).  An integration point the
		// output keeps makes the output rules HTML too, so the part takes the
		// table path; so does a part arriving once the input parser's context is
		// unknown, where the input tracker names no root, and one in a node this
		// receiver's lexer reads as raw text, a recased SVG textArea, where HTML
		// containment closes that node first.
		if t.effectiveNestingDepth() >= t.nestingLimit {
			t.reportDroppedStartTag(canonElementName)
			return
		}
		t.underlying.openTag(canonElementName, attrs)
		t.pushPassthrough(canonElementName, startSerial)
		return
	}
	// Treat unrecognized tags as void, but emit closing tags in closeTag().
	// They go below under their canonical name, like recognized tags: the policy
	// prepares its result under that name, and a preprocessor can hand this
	// receiver a name in a case the lexer would not.
	if elIndex == tbMeta.unrecognizedTag {
		t.openUnrecognizedTag(canonElementName, attrs, elIndex, startSerial,
			mayOpenAtNestingLimit, tablePolicyAtStart, suppressingPolicySubtree,
			usesForeignContentRules, outputForeignRootBeforePresent)
		return
	}

	if elIndex == tbMeta.aTag {
		// A browser ends a link when the next begins, and drops the old link from
		// its list of active formatting elements, so a link closed with an earlier
		// container and queued to resume is not resumed around content after the
		// new one either.
		t.forgetQueuedFormatting(tbMeta.aTag)
	}
	formTableContext := -1
	if elIndex == tbMeta.formTag {
		formTableContext = t.formStartTagTableContext(usesForeignContentRules, outputUsesForeignContentRules)
	}
	// HTML containment is for an HTML element.  A start tag that the output
	// parser inserts as an SVG or MathML element goes into the current foreign
	// node there: the HTML element below the foreign root implies no wrapper for
	// it and does not close for it, as for a start tag at an HTML integration
	// point.  The list item the metadata implies for a list's content used to
	// land inside a forwarded svg that way, and li is a breakout name, so a
	// browser popped the svg and read the SVG textarea or a that followed as
	// HTML (#492).  The output decides: an element the input parser read as HTML
	// at an integration point the policy dropped is foreign in the output all the
	// same.  A form there has no HTML form pointer either.  Three exceptions keep
	// HTML containment: an input whose parser context is unknown, where the
	// input tracker names no root, since the output alone is not trusted then (a
	// form under a root still closes the form before it); a table part, which is
	// forwarded above when the input names a root; and a foreign node whose name
	// this receiver's lexer reads as raw text, an SVG textArea written out in
	// lower case by a policy, where elements nested in it would be read back as
	// its text, so the HTML containment that closes it first stays.
	insertsIntoForeignNode := outputUsesForeignContentRules &&
		(usesForeignContentRules || t.foreignContent.outermostForeignElementName() != "") &&
		!tbMeta.tableParts.get(elIndex) &&
		!t.containerHasSpecialTextMode()
	if !suppressingPolicySubtree &&
		(!outputUsesHTMLIntegrationPointRules || tbMeta.tableParts.get(elIndex)) &&
		!insertsIntoForeignNode {
		mayOpenAtNestingLimit = t.prepareForContentResume(elIndex,
			elIndex != tbMeta.tableTag || !t.hasUnavailableInputTableInScope()) && mayOpenAtNestingLimit
	}
	suppressingPolicySubtree = tablePolicyAtStart != nil &&
		tablePolicyAtStart.isSuppressingOutputAndContent()

	t.mayOpenAtNestingLimit = mayOpenAtNestingLimit
	if mayOpenAtNestingLimit && t.effectiveNestingDepth() < t.nestingLimit {
		t.openRecognizedTag(canonElementName, attrs, elIndex, startSerial,
			formTableContext, tablePolicyAtStart,
			formUsesHTMLPointerRules, usesForeignContentRules,
			outputUsesForeignContentRules, outputForeignRootBeforePresent,
			parsingTemplateContents)
	} else {
		t.retireContainerForUnemittedListChild(elIndex)
		if formUsesHTMLPointerRules {
			// Dropped at the limit, as above: not in the output, so no pointer.
			t.foreignContent.clearFormElementPointer()
		}
		if elIndex == tbMeta.tableTag && suppressingPolicySubtree &&
			t.suppressedMappedForeignTableIndex() >= 0 &&
			t.droppedSuppressedTableDepth != maxIntValue {
			t.droppedSuppressedTableDepth++
		}
		if t.contentIsSkippable(canonElementName) {
			t.droppedSkippableDepth++
		}
		t.reportDroppedStartTag(canonElementName)
	}
}

// openRecognizedTag opens a start tag that the containment metadata knows, once
// its caller has prepared the stack for the content.
func (t *tagBalancer) openRecognizedTag(
	canonElementName string, attrs []string, elIndex, startSerial, formTableContext int,
	tablePolicyAtStart pushedOutTablePolicy,
	formUsesHTMLPointerRules, usesForeignContentRules, outputUsesForeignContentRules,
	outputForeignRootBeforePresent, parsingTemplateContents bool) {
	var formPolicy formPointerPolicy
	if p, ok := t.underlying.(formPointerPolicy); ok {
		formPolicy = p
	}
	haveFormPolicy := formPolicy != nil
	formStartPrepared := false
	preparedFormWillEmitAsHTML := false
	suppressPreparedOutputForm := false
	suppressedMappedForeignTemplateStart := false
	suppressMappedForeignTableContents := false
	preparedOutputName := ""
	preparedOutputEmitted := false
	outputTableContext := t.outputTableContextForStart()
	if haveFormPolicy && !t.isSuppressingPolicySubtree() {
		preparedOutputName, preparedOutputEmitted = formPolicy.prepareForStartTag(canonElementName, attrs)
		t.preparingPreparedPolicyStart = true
		formStartPrepared = elIndex == tbMeta.formTag
		preparedFormWillEmitAsHTML = formStartPrepared && formPolicy.preparedFormStartWillEmitAsHTML()
		if preparedOutputEmitted && canonicalElementName(preparedOutputName) == "li" &&
			t.outputSelectHasText && t.outputlessListIsCurrentContainer() &&
			formPolicy.retireOutputSelectForHtmlStart() {
			t.markOutputSelectRetired()
		}
		if preparedOutputEmitted && canonicalElementName(preparedOutputName) == "style" &&
			t.hasDroppedTableInSyntheticSelectListItemContext() {
			if formPolicy.retireOutputSelectForHtmlStart() {
				t.markOutputSelectRetired()
			}
		}
		if preparedOutputEmitted &&
			(usesForeignContentRules ||
				(t.outputContainerIsParagraph() &&
					(canonElementName != canonicalElementName(preparedOutputName) ||
						canonicalElementName(preparedOutputName) == "p" ||
						(elIndex == tbMeta.formTag && preparedFormWillEmitAsHTML &&
							!t.hasUnavailableInputTableInScope()))) ||
				(t.outputContainerIsAnchor() && canonicalElementName(preparedOutputName) == "a")) &&
			!(usesForeignContentRules &&
				t.foreignContent.lastStartTagOpenedIntegrationPoint() &&
				canonicalElementName(preparedOutputName) != "table") &&
			!t.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) {
			preparedOutputIndex := tbMeta.metadata.indexForName(canonicalElementName(preparedOutputName))
			if preparedOutputIndex != tbMeta.unrecognizedTag &&
				(canonElementName != preparedOutputName || usesForeignContentRules) {
				mayOpen := t.prepareForContentResume(preparedOutputIndex, false)
				t.mayOpenAtNestingLimit = t.mayOpenAtNestingLimit && mayOpen
			}
			// A table part inside literal output will be deferred by the policy,
			// so it must not retire that literal output during preflight.
			if !(tbMeta.tableParts.get(elIndex) && formPolicy.isInKeptLiteralElement() &&
				t.hasOpenLiteralOutputFromImpliedTable()) {
				formPolicy.prepareOutputForHtmlStart(preparedOutputName, attrs)
			}
			outputTableContext = t.outputTableContextForStart()
		}
		suppressPreparedOutputForm = elIndex != tbMeta.formTag && preparedOutputEmitted &&
			(t.shouldSuppressUnalignedOutputStart(canonElementName, preparedOutputName,
				outputTableContext, formPolicy) ||
				(canonElementName != canonicalElementName(preparedOutputName) &&
					(outputTableContext != -1 || !t.pushedOut.isEmpty() ||
						t.hasUnavailableInputTableInScope()) &&
					!t.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) &&
					hasSpecialTextMode(tbMeta.metadata.indexForName(toLower(preparedOutputName)))))
		suppressedMappedForeignTemplateStart = suppressPreparedOutputForm &&
			elIndex == tbMeta.templateTag && isForeignContentRoot(preparedOutputName)
		suppressMappedForeignTableContents = elIndex == tbMeta.tableTag &&
			preparedOutputEmitted &&
			canonicalElementName(preparedOutputName) == "select" &&
			!t.hasUnavailableInputTableInScope() &&
			(t.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) ||
				t.outputTemplateStartTagUsesForeignContentRules(preparedOutputName, attrs))
		if preparedOutputEmitted && outputTableContext != -1 &&
			t.outputStartNeedsTablePreparation(canonElementName, preparedOutputName, outputTableContext) {
			if !suppressPreparedOutputForm {
				t.prepareForOutputStart(preparedOutputName, attrs, outputTableContext)
			}
			if elIndex == tbMeta.formTag {
				formTableContext = t.formStartTagTableContext(usesForeignContentRules, outputUsesForeignContentRules)
			}
		}
		t.preparingPreparedPolicyStart = false
	}
	if elIndex == tbMeta.formTag && haveFormPolicy && formStartPrepared &&
		preparedFormWillEmitAsHTML && t.foreignContent.isUnknown() &&
		outputForeignRootBeforePresent && t.hasUnavailableInputTableInScope() &&
		formPolicy.outputFormElementPointerIsSet() {
		// The input tracker cannot decide whether this form is HTML, but the
		// prepared output is at an integration point and has a form pointer.  A
		// browser ignores the start there.  Do not leave a logical policy entry
		// that would imply a second dropped table around later cells, and do not
		// emit later table parts without the missing table.
		t.markNearestInputTableUnavailable()
		formPolicy.discardPreparedFormStart()
		t.reportDroppedStartTag(canonElementName)
		return
	}
	if !t.mayOpenAtNestingLimit || t.effectiveNestingDepth() >= t.nestingLimit {
		t.retireContainerForUnemittedListChild(elIndex)
		if haveFormPolicy {
			formPolicy.discardPreparedFormStart()
		}
		if formUsesHTMLPointerRules {
			// The pointer was set for this form above.  The form is not in the
			// output, so the output parser's pointer stays null, and a later form
			// must not be ignored on its account.
			t.foreignContent.clearFormElementPointer()
		}
		if t.contentIsSkippable(canonElementName) {
			t.droppedSkippableDepth++
		}
		t.reportDroppedStartTag(canonElementName)
		return
	}
	if elIndex == tbMeta.formTag && formTableContext != -1 && haveFormPolicy {
		if formPolicy.outputFormElementPointerIsSet() {
			if !formStartPrepared {
				preparedFormWillEmitAsHTML = formPolicy.prepareForFormStart(attrs)
				formStartPrepared = true
			}
			if preparedFormWillEmitAsHTML {
				// The output parser ignores this start because its pointer is set.
				// Do not send an end tag either: it would clear the existing
				// pointer.
				formPolicy.discardPreparedFormStart()
				t.retireOutputTableForForm(formTableContext)
				if usesForeignContentRules {
					t.stackForeignFormWithoutOutput(startSerial)
				}
				return
			}
		}
	}
	if elIndex == tbMeta.formTag && !t.clearedFormPointerTargets.isEmpty() &&
		(func() bool {
			if formStartPrepared {
				return preparedFormWillEmitAsHTML
			}
			return t.formWillEmitAsHTML(attrs)
		}()) {
		t.retireClearedOutputFormPointer()
		formTableContext = t.formStartTagTableContext(usesForeignContentRules, outputUsesForeignContentRules)
	}
	var outputElementIndex int
	if suppressPreparedOutputForm {
		tablePolicy := t.pushedOutTablePolicy()
		if preparedOutputEmitted && canonicalElementName(preparedOutputName) == "template" {
			tablePolicy.openTagWithoutOutputOrContent(canonElementName, attrs)
		} else {
			tablePolicy.openTagWithoutOutput(canonElementName, attrs)
		}
		outputElementIndex = noOutputElement
	} else if suppressMappedForeignTableContents {
		tablePolicyAtStart.openTagWithSuppressedContent(canonElementName, attrs)
		outputElementIndex = t.outputElementIndexForLastOpenTag(elIndex)
	} else {
		outputElementIndex = t.openElement(elIndex, attrs)
	}
	var ignoredNestedInputSelect bool
	if elIndex == tbMeta.selectTag && outputElementIndex == noOutputElement {
		if policy, ok := t.underlying.(openTagOutputPolicy); ok && policy.outputSelectRetiredForLastOpenTag() {
			ignoredNestedInputSelect = true
		}
	}
	outputElementIsForeign := t.lastOutputElementUsedForeignContentRules()
	if formTableContext != -1 {
		// The in-table rule inserts the form and immediately pops it.  Send a
		// balanced empty element downstream, but leave the input form pointer set
		// until an actual </form> arrives.
		keepRetiredFormTextContext := !usesForeignContentRules &&
			formTableContext >= 0 &&
			t.impliedInputTables.get(formTableContext) &&
			!outputElementIsForeign &&
			!t.hasOpenTemplateElement() &&
			!t.hasOpenHTMLInputSelect() &&
			!t.hasOpenHTMLOutputSelect() &&
			haveFormPolicy
		t.underlying.closeTag(canonElementName)
		t.retireOutputTableForForm(formTableContext)
		if keepRetiredFormTextContext {
			// The table exists only because this receiver supplied it.  A browser
			// reading the input has no table here, so its form stays on the stack
			// and owns later text even though the serialized form is the balanced
			// empty element above.  Keep that input context only in the policy;
			// putting it on this stack changes containment.
			formPolicy.openRetiredFormTextContext()
		}
		if usesForeignContentRules {
			t.stackForeignFormWithoutOutput(startSerial)
		}
	} else if !ignoredNestedInputSelect && !isVoidElement(canonElementName) {
		stackIndex := t.openElements.size()
		t.openElements.add(elIndex)
		t.inputElementSerials.add(startSerial)
		t.outputElements.add(outputElementIndex)
		t.resumedFormattingFromListItemStart.setBit(stackIndex,
			elIndex == tbMeta.liTag && t.currentStartClosedListItem)
		t.outputlessTablesWithEmittedParts.clear(stackIndex)
		t.outputlessImpliedSelects.clear(stackIndex)
		t.pushedMappedTemplateOutputOpen.clear(stackIndex)
		t.suppressedMappedForeignSubtrees.setBit(stackIndex,
			suppressedMappedForeignTemplateStart || suppressMappedForeignTableContents)
		if suppressMappedForeignTableContents {
			t.droppedSuppressedTableDepth = 0
			t.suppressedMappedForeignTableResumeDepth = t.toResumeInReverse.size()
		}
		t.sentToUnderlying.set(stackIndex)
		t.inputElementsInForeignContent.setBit(stackIndex, usesForeignContentRules)
		t.outputElementsInForeignContent.setBit(stackIndex, outputElementIsForeign)
		t.outputElementsStartForeignContent.setBit(stackIndex,
			outputElementIndex != noOutputElement &&
				t.lastOutputElementStartsForeignContent(canonElementName))
		t.clearedFormPointerTargets.clear(stackIndex)
		t.staleOutputFormPointerTargets.clear(stackIndex)
		t.impliedInputTables.clear(stackIndex)
		t.outputlessImpliedSelects.clear(stackIndex)
		if elIndex == tbMeta.tableTag && outputUsesForeignContentRules &&
			outputElementIndex != tbMeta.tableTag &&
			outputElementIndex != tbMeta.templateTag &&
			!outputElementIsForeign &&
			!t.outputElementsStartForeignContent.get(stackIndex) {
			t.outputTableUnavailable.set(stackIndex)
		}
		if formUsesHTMLPointerRules {
			t.formPointerTargets.clearAll()
			t.formPointerTargets.set(stackIndex)
		}
		t.recordEmittedPartForOutputlessTable(stackIndex+1, outputElementIndex, outputElementIsForeign)
	}
}

// isSuppressingPolicySubtree reports whether the policy is currently
// suppressing a subtree's output and content.
func (t *tagBalancer) isSuppressingPolicySubtree() bool {
	policy := t.pushedOutTablePolicy()
	return policy != nil && policy.isSuppressingOutputAndContent()
}

// openUnrecognizedTag opens a start tag the containment metadata has no entry
// for, forwarding it to the receiver below and tracking it in the passthrough
// list.
func (t *tagBalancer) openUnrecognizedTag(
	canonElementName string, attrs []string, elIndex, startSerial int,
	mayOpenAtNestingLimit bool, tablePolicyAtStart pushedOutTablePolicy,
	suppressingPolicySubtree, usesForeignContentRules, outputForeignRootBeforePresent bool) {
	if !mayOpenAtNestingLimit || t.effectiveNestingDepth() >= t.nestingLimit {
		if t.contentIsSkippable(canonElementName) {
			t.droppedSkippableDepth++
		}
		t.reportDroppedStartTag(canonElementName)
		return
	}
	var policy formPointerPolicy
	if p, ok := t.underlying.(formPointerPolicy); ok {
		policy = p
	}
	havePolicy := policy != nil
	suppressPreparedOutput := false
	suppressForeignBreakoutBesidePushedTable := false
	leaveHTMLTextElementPending := false
	preparedOutputName := ""
	preparedOutputEmitted := false
	if havePolicy && !suppressingPolicySubtree {
		preparedOutputName, preparedOutputEmitted = policy.prepareForStartTag(canonElementName, attrs)
		t.preparingPreparedPolicyStart = true
		if preparedOutputEmitted {
			outputTableContext := t.outputTableContextForStart()
			// A foreign element beside a pushed-out table whose output would be
			// HTML, because the output's foreign root was popped by an emitted
			// breakout or the policy renamed the element, lands where this
			// receiver cannot follow it, so it is suppressed with its contents.
			// That needs the output to have entered the foreign region at all:
			// when the policy dropped the root, or renamed it to an HTML element,
			// the elements inside it are ordinary HTML beside the table, like
			// their siblings, and go through like them.
			suppressForeignBreakoutBesidePushedTable =
				usesForeignContentRules &&
					!t.foreignContent.lastStartTagOpenedIntegrationPoint() &&
					!t.pushedOut.isEmpty() &&
					(outputForeignRootBeforePresent ||
						t.forwardedForeignRootEnteredOutput()) &&
					canonicalElementName(preparedOutputName) != "table" &&
					!t.outputStartTagUsesForeignContentRules(preparedOutputName, attrs)
			if (usesForeignContentRules ||
				canonicalElementName(preparedOutputName) == "form" ||
				(t.outputContainerIsParagraph() &&
					canonElementName != canonicalElementName(preparedOutputName)) ||
				(t.outputContainerIsAnchor() &&
					canonicalElementName(preparedOutputName) == "a")) &&
				!suppressForeignBreakoutBesidePushedTable &&
				!(usesForeignContentRules &&
					t.foreignContent.lastStartTagOpenedIntegrationPoint() &&
					canonicalElementName(preparedOutputName) != "table") &&
				!t.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) {
				if usesForeignContentRules && outputTableContext != -1 {
					t.prepareForOutputStart(preparedOutputName, attrs, outputTableContext)
				}
				policy.prepareOutputForHtmlStart(preparedOutputName, attrs)
				outputTableContext = t.outputTableContextForStart()
			}
			suppressPreparedOutput = t.shouldSuppressUnalignedOutputStart(
				canonElementName, preparedOutputName, outputTableContext, policy) ||
				suppressForeignBreakoutBesidePushedTable
			logicalTop := t.openElements.size() - 1
			exposedByExplicitOutputlessTable := t.topIsOutputlessInputTable() &&
				!t.impliedInputTables.get(logicalTop) &&
				(t.outputlessTablePartsMayBeOpen ||
					t.outputlessTablesWithEmittedParts.get(logicalTop))
			exposedByTemplateAboveOutputlessTable :=
				t.hasOutputTemplateAboveOutputlessTable() && !t.hasOpenHTMLOutputSelect()
			isDirectHTMLTextArea := canonElementName == preparedOutputName &&
				toLower(preparedOutputName) == "textarea" &&
				!t.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) &&
				!t.hasOpenHTMLOutputTable()
			deferHTMLTextElementClose := isDirectHTMLTextArea && exposedByTemplateAboveOutputlessTable
			directHTMLTextAreaOutsidePhysicalTable := isDirectHTMLTextArea &&
				!exposedByExplicitOutputlessTable && !exposedByTemplateAboveOutputlessTable
			if directHTMLTextAreaOutsidePhysicalTable && t.topIsOutputlessInputTable() {
				top := t.openElements.size() - 1
				t.closeStackFrom(top, tbMeta.tableTag)
			}
			if !directHTMLTextAreaOutsidePhysicalTable && !deferHTMLTextElementClose &&
				(outputTableContext != -1 || !t.pushedOut.isEmpty() ||
					t.hasUnavailableInputTableInScope() || exposedByExplicitOutputlessTable) &&
				!t.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) &&
				hasSpecialTextMode(tbMeta.metadata.indexForName(toLower(preparedOutputName))) {
				suppressPreparedOutput = true
			}
			leaveHTMLTextElementPending = deferHTMLTextElementClose
			if !suppressPreparedOutput && outputTableContext != -1 &&
				t.outputStartNeedsTablePreparation(canonElementName, preparedOutputName, outputTableContext) {
				t.prepareForOutputStart(preparedOutputName, attrs, outputTableContext)
			}
			preparedOutputIndex := tbMeta.metadata.indexForName(canonicalElementName(preparedOutputName))
			// A foreign root the policy emits is prepared like one the input
			// wrote: only where a browser foster-parents it.
			preparedForeignRootInTableMode := isForeignContentRoot(preparedOutputName) &&
				t.foreignRootArrivesInTableMode()
			if !suppressPreparedOutput &&
				(canonElementName != preparedOutputName || preparedForeignRootInTableMode) &&
				(preparedOutputIndex != tbMeta.unrecognizedTag || preparedForeignRootInTableMode) {
				may := t.prepareForContentResume(preparedOutputIndex, false)
				mayOpenAtNestingLimit = mayOpenAtNestingLimit && may
			}
		}
		t.preparingPreparedPolicyStart = false
	}
	if !mayOpenAtNestingLimit || t.effectiveNestingDepth() >= t.nestingLimit {
		if havePolicy {
			policy.discardPreparedFormStart()
		}
		if t.contentIsSkippable(canonElementName) {
			t.droppedSkippableDepth++
		}
		t.reportDroppedStartTag(canonElementName)
		return
	}
	if suppressPreparedOutput {
		tablePolicy := t.pushedOutTablePolicy()
		if suppressForeignBreakoutBesidePushedTable ||
			(preparedOutputEmitted && canonicalElementName(preparedOutputName) == "template") {
			tablePolicy.openTagWithoutOutputOrContent(canonElementName, attrs)
		} else {
			tablePolicy.openTagWithoutOutput(canonElementName, attrs)
		}
		t.pushPassthrough(canonElementName, startSerial)
		return
	}
	t.underlying.openTag(canonElementName, attrs)
	outputElementIndex := t.outputElementIndexForLastOpenTag(tbMeta.unrecognizedTag)
	t.pushPassthrough(canonElementName, startSerial)
	if leaveHTMLTextElementPending {
		if policy2, ok := t.underlying.(openTagOutputPolicy); ok {
			if name, emitted := policy2.outputElementNameForLastOpenTag(); emitted && name == preparedOutputName {
				t.pendingUnrecognizedHTMLTextElement = canonElementName
				t.hasPendingUnrecognizedHTMLTextElement = true
			}
		}
	}
	if outputElementIndex == tbMeta.tableTag {
		t.policyOnlyTableMayBeOpen = true
	}
}
