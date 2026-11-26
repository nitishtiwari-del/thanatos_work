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

func (t *tagBalancingHtmlStreamEventReceiver) openTag(elementName string, attrs []string) {
	t.retirePendingUnrecognizedHtmlTextElement()
	t.resetMappedForeignTableSuppressionIfPolicyEnded()
	t.resetDroppedSuppressedTableIfPolicyEnded()
	t.syncOutputSelectState()
	t.currentStartClosedListItem = false
	t.openTagEvent++
	canonElementName := canonicalElementName(elementName)

	elIndex := balancerMetadata.index(canonElementName)
	inputTemplateWasOpen := t.hasOpenTemplateElement()
	inputSelectWasOpen := t.htmlInputSelectIsOpen
	if inputSelectWasOpen && !inputTemplateWasOpen &&
		exitsHtmlSelect(canonElementName) {
		t.htmlInputSelectIsOpen = false
	}
	t.closeOpenHtmlOptionForStart(elIndex)
	parsingTemplateContents := elIndex == formTag && t.hasOpenTemplateElement()
	formElementPointerWasSet := elIndex == formTag && t.foreignContent.formElementPointerIsSet()
	foreignRootBefore := t.foreignContent.outermostForeignElementName()
	outputForeignRootBefore := t.outputForeignContentRootName()
	outputUsesForeignContentRules := t.outputStartTagUsesForeignContentRules(canonElementName, attrs)
	outputUsesHtmlIntegrationPointRules := t.outputStartTagUsesHtmlIntegrationPointRules(canonElementName, attrs)
	// Judged before this tag: queued formatting is resumed in front of it, and
	// a tag that breaks out of foreign content is still inserted after the
	// browser pops the foreign nodes, not before.
	t.insertionPointIsInForeignContent = t.textIsInForeignContent()
	t.foreignContent.processStartTag(canonElementName, attrs, false)
	usesForeignContentRules := t.foreignContent.lastTagUsedForeignContentRules()
	if elIndex == selectTag && !inputSelectWasOpen && !inputTemplateWasOpen &&
		!usesForeignContentRules {
		t.htmlInputSelectIsOpen = true
	}
	// The HTML form-pointer rules apply to an HTML form outside template
	// contents.  When the input tracker can no longer tell HTML from foreign
	// content, follow the output: a browser parsing it consults the pointer
	// only outside SVG and MathML, so a form emitted inside a foreign root
	// must not be dropped, or latch the pointer, as if it were HTML.
	formUsesHtmlPointerRules := elIndex == formTag &&
		!usesForeignContentRules &&
		!parsingTemplateContents &&
		!(t.foreignContent.isUnknown() && outputForeignRootBefore != "")
	startSerial := t.foreignContent.lastStartTagPushedSerial()
	tablePolicyAtStart := t.pushedOutTablePolicy()
	suppressingPolicySubtree := tablePolicyAtStart != nil &&
		tablePolicyAtStart.isSuppressingOutputAndContent()
	if t.droppedSuppressedOptionDepth != 0 && !suppressingPolicySubtree {
		t.resetDroppedSuppressedOption()
	}
	optionInForeignMappedSelect := elIndex == optionTag &&
		outputUsesForeignContentRules &&
		t.hasInputTableMappedToForeignSelectInScope()
	if optionInForeignMappedSelect {
		// The policy result cannot be queried without consuming its stateful
		// element policy.  If it renames option, the first and second parse use
		// different HTML/foreign insertion rules.  Fail closed for this rare
		// policy-produced context, including the option's contents.
		if t.droppedSuppressedOptionDepth != 0 {
			if t.droppedSuppressedOptionDepth != maxInt {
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
	if formUsesHtmlPointerRules {
		if formElementPointerWasSet {
			// Outside template contents, a browser ignores another form start
			// while its form element pointer is set.  It never reaches the
			// policy, so a listener hears of it from here, as of a tag the
			// nesting limit drops.
			t.reportDroppedStartTag(canonElementName)
			return
		}
		// ForeignContentContext may have become unknown while retaining the
		// independently knowable pointer state, so keep that state synchronized
		// here for forms accepted after the unknown region.
		t.foreignContent.markFormElementPointerSet()
	}
	if !t.pushedOut.isEmpty() && foreignRootBefore != "" &&
		!usesForeignContentRules &&
		t.foreignContent.outermostForeignElementName() == "" {
		if outputForeignRootBefore != "" {
			t.foreignRootPendingTableReturn = foreignRootBefore
		} else {
			t.foreignRootPendingTableReturn = ""
		}
	}
	mayOpenAtNestingLimit := true
	if isForeignContentRoot(canonElementName) &&
		!usesForeignContentRules &&
		t.foreignRootArrivesInTableMode() {
		// An SVG or MathML root that HTML rules insert in a table insertion
		// mode is foster-parented like any other content there, after an open
		// column group is popped.  Anywhere else a browser inserts it where it
		// is, so the containment metadata, which has no entry for it and would
		// imply a list item or select wrapper around it, is not consulted.
		mayOpenAtNestingLimit = t.prepareForContent(elIndex)
	}
	if (usesForeignContentRules ||
		t.foreignContent.outermostForeignElementName() != "" ||
		t.foreignRootPendingTableReturn != "" ||
		t.hasPushedOutputlessTableWithEmittedParts()) &&
		outputUsesForeignContentRules &&
		tablePartsSet.get(elIndex) &&
		t.isOutputInForeignContent() &&
		!t.containerHasSpecialTextMode() {
		// HTML table balancing does not apply to SVG or MathML descendants, even
		// when a local name happens to be a table part.  A part whose output
		// would be foreign is forwarded as the foreign element the output
		// parser makes of it, whether the input had it under foreign rules too,
		// or at an integration point the policy dropped, or under an HTML
		// element inside one, where a browser ignores the part in the input
		// and an implied HTML table in the output would break out of the root
		// and turn every SVG or MathML sibling after it into HTML (#492).  An
		// integration point the output keeps makes the output rules HTML too,
		// so the part takes the table path; so does a part arriving once the
		// input parser's context is unknown, where the input tracker names no
		// root, and one in a node this receiver's lexer reads as raw text, a
		// recased SVG textArea, where HTML containment closes that node first.
		if t.effectiveNestingDepth() >= t.nestingLimit {
			t.reportDroppedStartTag(canonElementName)
			return
		}
		t.underlying.openTag(canonElementName, attrs)
		t.pushPassthrough(canonElementName, startSerial)
		return
	}
	// Treat unrecognized tags as void, but emit closing tags in closeTag().
	// They go below under their canonical name, like recognized tags: the
	// policy prepares its result under that name, and a preprocessor can
	// hand this receiver a name in a case the lexer would not.
	if elIndex == unrecognizedTag {
		if mayOpenAtNestingLimit && t.effectiveNestingDepth() < t.nestingLimit {
			var formPolicy formPointerPolicy
			if p, ok := t.underlying.(formPointerPolicy); ok {
				formPolicy = p
			}
			suppressPreparedOutput := false
			suppressForeignBreakoutBesidePushedTable := false
			leaveHtmlTextElementPending := false
			preparedOutputName := ""
			if formPolicy != nil && !suppressingPolicySubtree {
				var preparedAttrs []string
				preparedOutputName, preparedAttrs = formPolicy.prepareForStartTag(canonElementName, attrs)
				attrs = preparedAttrs
				t.preparingPreparedPolicyStart = true
				func() {
					defer func() { t.preparingPreparedPolicyStart = false }()
					if preparedOutputName != "" {
						outputTableContext := t.outputTableContextForStart()
						// A foreign element beside a pushed-out table whose output
						// would be HTML, because the output's foreign root was popped
						// by an emitted breakout or the policy renamed the element,
						// lands where this receiver cannot follow it, so it is
						// suppressed with its contents.  That needs the output to have
						// entered the foreign region at all: when the policy dropped
						// the root, or renamed it to an HTML element, the elements
						// inside it are ordinary HTML beside the table, like their
						// siblings, and go through like them.
						suppressForeignBreakoutBesidePushedTable =
							usesForeignContentRules &&
								!t.foreignContent.lastStartTagOpenedIntegrationPoint() &&
								!t.pushedOut.isEmpty() &&
								(outputForeignRootBefore != "" ||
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
							formPolicy.prepareOutputForHtmlStart(preparedOutputName, attrs)
							outputTableContext = t.outputTableContextForStart()
						}
						suppressPreparedOutput = t.shouldSuppressUnalignedOutputStart(
							canonElementName, preparedOutputName, outputTableContext, formPolicy) ||
							suppressForeignBreakoutBesidePushedTable
						logicalTop := t.openElements.size() - 1
						exposedByExplicitOutputlessTable := t.topIsOutputlessInputTable() &&
							!t.impliedInputTables.get(logicalTop) &&
							(t.outputlessTablePartsMayBeOpen ||
								t.outputlessTablesWithEmittedParts.get(logicalTop))
						exposedByTemplateAboveOutputlessTable := t.hasOutputTemplateAboveOutputlessTable() &&
							!t.hasOpenHtmlOutputSelect()
						isDirectHtmlTextArea := canonElementName == preparedOutputName &&
							toLowerCase(preparedOutputName) == "textarea" &&
							!t.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) &&
							!t.hasOpenHtmlOutputTable()
						deferHtmlTextElementClose := isDirectHtmlTextArea &&
							exposedByTemplateAboveOutputlessTable
						directHtmlTextAreaOutsidePhysicalTable := isDirectHtmlTextArea &&
							!exposedByExplicitOutputlessTable &&
							!exposedByTemplateAboveOutputlessTable
						if directHtmlTextAreaOutsidePhysicalTable && t.topIsOutputlessInputTable() {
							top := t.openElements.size() - 1
							t.closeStackFrom(top, tableTag)
						}
						if !directHtmlTextAreaOutsidePhysicalTable &&
							!deferHtmlTextElementClose &&
							(outputTableContext != -1 ||
								!t.pushedOut.isEmpty() ||
								t.hasUnavailableInputTableInScope() ||
								exposedByExplicitOutputlessTable) &&
							!t.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) &&
							hasSpecialTextModeForIndex(balancerMetadata.index(toLowerCase(preparedOutputName))) {
							suppressPreparedOutput = true
						}
						leaveHtmlTextElementPending = deferHtmlTextElementClose
						if !suppressPreparedOutput &&
							outputTableContext != -1 &&
							t.outputStartNeedsTablePreparation(
								canonElementName, preparedOutputName, outputTableContext) {
							t.prepareForOutputStart(preparedOutputName, attrs, outputTableContext)
						}
						preparedOutputIndex := balancerMetadata.index(canonicalElementName(preparedOutputName))
						// A foreign root the policy emits is prepared like one the
						// input wrote: only where a browser foster-parents it.
						preparedForeignRootInTableMode :=
							isForeignContentRoot(preparedOutputName) &&
								t.foreignRootArrivesInTableMode()
						if !suppressPreparedOutput &&
							(canonElementName != preparedOutputName || preparedForeignRootInTableMode) &&
							(preparedOutputIndex != unrecognizedTag || preparedForeignRootInTableMode) {
							mayOpenAtNestingLimit = t.prepareForContentForElement(preparedOutputIndex, false) && mayOpenAtNestingLimit
						}
					}
				}()
			}
			if !mayOpenAtNestingLimit || t.effectiveNestingDepth() >= t.nestingLimit {
				if formPolicy != nil {
					formPolicy.discardPreparedFormStart()
				}
				if t.contentIsSkippable(canonElementName) {
					t.droppedSkippableDepth++
				}
				t.reportDroppedStartTag(canonElementName)
			} else if suppressPreparedOutput {
				tablePolicy := t.pushedOutTablePolicy()
				if suppressForeignBreakoutBesidePushedTable ||
					(preparedOutputName != "" &&
						canonicalElementName(preparedOutputName) == "template") {
					tablePolicy.openTagWithoutOutputOrContent(canonElementName, attrs)
				} else {
					tablePolicy.openTagWithoutOutput(canonElementName, attrs)
				}
				t.pushPassthrough(canonElementName, startSerial)
			} else {
				t.underlying.openTag(canonElementName, attrs)
				outputElementIndex := t.outputElementIndexForLastOpenTag(unrecognizedTag)
				t.pushPassthrough(canonElementName, startSerial)
				if leaveHtmlTextElementPending {
					if p, ok := t.underlying.(openTagOutputPolicy); ok && preparedOutputName == p.outputElementNameForLastOpenTag() {
						t.pendingUnrecognizedHtmlTextElement = canonElementName
					}
				}
				if outputElementIndex == tableTag {
					t.policyOnlyTableMayBeOpen = true
				}
			}
		} else {
			if t.contentIsSkippable(canonElementName) {
				t.droppedSkippableDepth++
			}
			t.reportDroppedStartTag(canonElementName)
		}
		return
	}

	if elIndex == aTag {
		// A browser ends a link when the next begins, and drops the old link
		// from its list of active formatting elements, so a link closed with an
		// earlier container and queued to resume is not resumed around content
		// after the new one either.
		t.forgetQueuedFormatting(aTag)
	}
	formTableContext := -1
	if elIndex == formTag {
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
	// at an integration point the policy dropped is foreign in the output all
	// the same.  A form there has no HTML form pointer either.  Three exceptions
	// keep HTML containment: an input whose parser context is unknown, where the
	// input tracker names no root, since the output alone is not trusted then (a
	// form under a root still closes the form before it); a table part, which is
	// forwarded above when the input names a root; and a foreign node whose name
	// this receiver's lexer reads as raw text, an SVG textArea written out in
	// lower case by a policy, where elements nested in it would be read back as
	// its text, so the HTML containment that closes it first stays.
	insertsIntoForeignNode := outputUsesForeignContentRules &&
		(usesForeignContentRules ||
			t.foreignContent.outermostForeignElementName() != "") &&
		!tablePartsSet.get(elIndex) &&
		!t.containerHasSpecialTextMode()
	if !suppressingPolicySubtree &&
		(!outputUsesHtmlIntegrationPointRules || tablePartsSet.get(elIndex)) &&
		!insertsIntoForeignNode {
		mayOpenAtNestingLimit = t.prepareForContentForElement(
			elIndex,
			elIndex != tableTag || !t.hasUnavailableInputTableInScope()) && mayOpenAtNestingLimit
	}
	suppressingPolicySubtree = tablePolicyAtStart != nil &&
		tablePolicyAtStart.isSuppressingOutputAndContent()

	if mayOpenAtNestingLimit && t.effectiveNestingDepth() < t.nestingLimit {
		var formPolicy formPointerPolicy
		if p, ok := t.underlying.(formPointerPolicy); ok {
			formPolicy = p
		}
		formStartPrepared := false
		preparedFormWillEmitAsHtml := false
		suppressPreparedOutputForm := false
		suppressedMappedForeignTemplateStart := false
		suppressMappedForeignTableContents := false
		preparedOutputName := ""
		outputTableContext := t.outputTableContextForStart()
		if formPolicy != nil && !suppressingPolicySubtree {
			var preparedAttrs []string
			preparedOutputName, preparedAttrs = formPolicy.prepareForStartTag(canonElementName, attrs)
			attrs = preparedAttrs
			t.preparingPreparedPolicyStart = true
			func() {
				defer func() { t.preparingPreparedPolicyStart = false }()
				formStartPrepared = elIndex == formTag
				preparedFormWillEmitAsHtml = formStartPrepared &&
					formPolicy.preparedFormStartWillEmitAsHtml()
				if preparedOutputName != "" &&
					canonicalElementName(preparedOutputName) == "li" &&
					t.outputSelectHasText &&
					t.outputlessListIsCurrentContainer() &&
					formPolicy.retireOutputSelectForHtmlStart() {
					t.markOutputSelectRetired()
				}
				if preparedOutputName != "" &&
					canonicalElementName(preparedOutputName) == "style" &&
					t.hasDroppedTableInSyntheticSelectListItemContext() {
					if formPolicy.retireOutputSelectForHtmlStart() {
						t.markOutputSelectRetired()
					}
				}
				if preparedOutputName != "" &&
					(usesForeignContentRules ||
						(t.outputContainerIsParagraph() &&
							(canonElementName != canonicalElementName(preparedOutputName) ||
								canonicalElementName(preparedOutputName) == "p" ||
								(elIndex == formTag &&
									preparedFormWillEmitAsHtml &&
									!t.hasUnavailableInputTableInScope()))) ||
						(t.outputContainerIsAnchor() &&
							canonicalElementName(preparedOutputName) == "a")) &&
					!(usesForeignContentRules &&
						t.foreignContent.lastStartTagOpenedIntegrationPoint() &&
						canonicalElementName(preparedOutputName) != "table") &&
					!t.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) {
					preparedOutputIndex := balancerMetadata.index(canonicalElementName(preparedOutputName))
					if preparedOutputIndex != unrecognizedTag &&
						(canonElementName != preparedOutputName || usesForeignContentRules) {
						mayOpenAtNestingLimit = t.prepareForContentForElement(preparedOutputIndex, false) && mayOpenAtNestingLimit
					}
					// A table part inside literal output will be deferred by the policy,
					// so it must not retire that literal output during preflight.
					if !(tablePartsSet.get(elIndex) &&
						formPolicy.isInKeptLiteralElement() &&
						t.hasOpenLiteralOutputFromImpliedTable()) {
						formPolicy.prepareOutputForHtmlStart(preparedOutputName, attrs)
					}
					outputTableContext = t.outputTableContextForStart()
				}
				suppressPreparedOutputForm = elIndex != formTag &&
					preparedOutputName != "" &&
					(t.shouldSuppressUnalignedOutputStart(
						canonElementName, preparedOutputName, outputTableContext, formPolicy) ||
						(canonElementName != canonicalElementName(preparedOutputName) &&
							(outputTableContext != -1 ||
								!t.pushedOut.isEmpty() ||
								t.hasUnavailableInputTableInScope()) &&
							!t.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) &&
							hasSpecialTextModeForIndex(balancerMetadata.index(toLowerCase(preparedOutputName)))))
				suppressedMappedForeignTemplateStart = suppressPreparedOutputForm &&
					elIndex == templateTag &&
					isForeignContentRoot(preparedOutputName)
				suppressMappedForeignTableContents = elIndex == tableTag &&
					preparedOutputName != "" &&
					canonicalElementName(preparedOutputName) == "select" &&
					!t.hasUnavailableInputTableInScope() &&
					(t.outputStartTagUsesForeignContentRules(preparedOutputName, attrs) ||
						t.outputTemplateStartTagUsesForeignContentRules(preparedOutputName, attrs))
				if preparedOutputName != "" &&
					outputTableContext != -1 &&
					t.outputStartNeedsTablePreparation(
						canonElementName, preparedOutputName, outputTableContext) {
					if !suppressPreparedOutputForm {
						t.prepareForOutputStart(preparedOutputName, attrs, outputTableContext)
					}
					if elIndex == formTag {
						formTableContext = t.formStartTagTableContext(
							usesForeignContentRules, outputUsesForeignContentRules)
					}
				}
			}()
		}
		if elIndex == formTag && formPolicy != nil && formStartPrepared &&
			preparedFormWillEmitAsHtml &&
			t.foreignContent.isUnknown() &&
			outputForeignRootBefore != "" &&
			t.hasUnavailableInputTableInScope() &&
			formPolicy.outputFormElementPointerIsSet() {
			// The input tracker cannot decide whether this form is HTML, but the
			// prepared output is at an integration point and has a form pointer.
			// A browser ignores the start there.  Do not leave a logical policy
			// entry that would imply a second dropped table around later cells,
			// and do not emit later table parts without the missing table.
			t.markNearestInputTableUnavailable()
			formPolicy.discardPreparedFormStart()
			t.reportDroppedStartTag(canonElementName)
			return
		}
		if !mayOpenAtNestingLimit || t.effectiveNestingDepth() >= t.nestingLimit {
			t.retireContainerForUnemittedListChild(elIndex)
			if formPolicy != nil {
				formPolicy.discardPreparedFormStart()
			}
			if formUsesHtmlPointerRules {
				// The pointer was set for this form above.  The form is not in
				// the output, so the output parser's pointer stays null, and a
				// later form must not be ignored on its account.
				t.foreignContent.clearFormElementPointer()
			}
			if t.contentIsSkippable(canonElementName) {
				t.droppedSkippableDepth++
			}
			t.reportDroppedStartTag(canonElementName)
			return
		}
		if elIndex == formTag && formTableContext != -1 && formPolicy != nil {
			if formPolicy.outputFormElementPointerIsSet() {
				if !formStartPrepared {
					var preparedAttrs []string
					preparedFormWillEmitAsHtml, preparedAttrs = formPolicy.prepareForFormStart(attrs)
					attrs = preparedAttrs
					formStartPrepared = true
				}
				if preparedFormWillEmitAsHtml {
					// The output parser ignores this start because its pointer is set.
					// Do not send an end tag either: it would clear the existing pointer.
					formPolicy.discardPreparedFormStart()
					t.retireOutputTableForForm(formTableContext)
					if usesForeignContentRules {
						t.stackForeignFormWithoutOutput(startSerial)
					}
					return
				}
			}
		}
		if elIndex == formTag && !t.clearedFormPointerTargets.isEmpty() {
			willEmitAsHtml := preparedFormWillEmitAsHtml
			if !formStartPrepared {
				var preparedAttrs []string
				willEmitAsHtml, preparedAttrs = t.formWillEmitAsHtml(attrs)
				attrs = preparedAttrs
			}
			if willEmitAsHtml {
				t.retireClearedOutputFormPointer()
				formTableContext = t.formStartTagTableContext(
					usesForeignContentRules, outputUsesForeignContentRules)
			}
		}
		var outputElementIndex int
		if suppressPreparedOutputForm {
			tablePolicy := t.pushedOutTablePolicy()
			if preparedOutputName != "" &&
				canonicalElementName(preparedOutputName) == "template" {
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
		ignoredNestedInputSelect := elIndex == selectTag &&
			outputElementIndex == noOutputElement &&
			func() bool {
				p, ok := t.underlying.(openTagOutputPolicy)
				return ok && p.outputSelectRetiredForLastOpenTag()
			}()
		outputElementIsForeign := t.lastOutputElementUsedForeignContentRules()
		if formTableContext != -1 {
			// The in-table rule inserts the form and immediately pops it.  Send a
			// balanced empty element downstream, but leave the input form pointer
			// set until an actual </form> arrives.
			keepRetiredFormTextContext := !usesForeignContentRules &&
				formTableContext >= 0 &&
				t.impliedInputTables.get(formTableContext) &&
				!outputElementIsForeign &&
				!t.hasOpenTemplateElement() &&
				!t.hasOpenHtmlInputSelect() &&
				!t.hasOpenHtmlOutputSelect() &&
				formPolicy != nil
			t.underlying.closeTag(canonElementName)
			t.retireOutputTableForForm(formTableContext)
			if keepRetiredFormTextContext {
				// The table exists only because this receiver supplied it.  A
				// browser reading the input has no table here, so its form stays on
				// the stack and owns later text even though the serialized form is
				// the balanced empty element above.  Keep that input context only
				// in the policy; putting it on this stack changes containment.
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
			t.resumedFormattingFromListItemStart.setBit(
				stackIndex, elIndex == liTag && t.currentStartClosedListItem)
			t.outputlessTablesWithEmittedParts.clear(stackIndex)
			t.outputlessImpliedSelects.clear(stackIndex)
			t.pushedMappedTemplateOutputOpen.clear(stackIndex)
			t.suppressedMappedForeignSubtrees.setBit(
				stackIndex, suppressedMappedForeignTemplateStart || suppressMappedForeignTableContents)
			if suppressMappedForeignTableContents {
				t.droppedSuppressedTableDepth = 0
				t.suppressedMappedForeignTableResumeDepth = t.toResumeInReverse.size()
			}
			t.sentToUnderlying.set(stackIndex)
			t.inputElementsInForeignContent.setBit(stackIndex, usesForeignContentRules)
			t.outputElementsInForeignContent.setBit(stackIndex, outputElementIsForeign)
			t.outputElementsStartForeignContent.setBit(
				stackIndex, outputElementIndex != noOutputElement &&
					t.lastOutputElementStartsForeignContent(canonElementName))
			t.clearedFormPointerTargets.clear(stackIndex)
			t.staleOutputFormPointerTargets.clear(stackIndex)
			t.impliedInputTables.clear(stackIndex)
			t.outputlessImpliedSelects.clear(stackIndex)
			if elIndex == tableTag &&
				outputUsesHtmlIntegrationPointRules &&
				outputElementIndex != tableTag &&
				outputElementIndex != templateTag &&
				!outputElementIsForeign &&
				!t.outputElementsStartForeignContent.get(stackIndex) {
				t.outputTableUnavailable.set(stackIndex)
			}
			if formUsesHtmlPointerRules {
				t.formPointerTargets.clearAll()
				t.formPointerTargets.set(stackIndex)
			}
			t.recordEmittedPartForOutputlessTable(
				stackIndex+1, outputElementIndex, outputElementIsForeign)
		}
	} else {
		t.retireContainerForUnemittedListChild(elIndex)
		if formUsesHtmlPointerRules {
			// Dropped at the limit, as above: not in the output, so no pointer.
			t.foreignContent.clearFormElementPointer()
		}
		if elIndex == tableTag && suppressingPolicySubtree &&
			t.suppressedMappedForeignTableIndex() >= 0 &&
			t.droppedSuppressedTableDepth != maxInt {
			t.droppedSuppressedTableDepth++
		}
		if t.contentIsSkippable(canonElementName) {
			t.droppedSkippableDepth++
		}
		t.reportDroppedStartTag(canonElementName)
	}
}

func exitsHtmlSelect(canonElementName string) bool {
	return canonElementName == "input" ||
		canonElementName == "keygen" ||
		canonElementName == "select" ||
		canonElementName == "textarea"
}

// shouldSuppressUnalignedOutputStart reports whether a policy rename lacks
// enough input structure to balance safely.
func (t *tagBalancingHtmlStreamEventReceiver) shouldSuppressUnalignedOutputStart(
	inputElementName, outputElementName string, tableContext int,
	policy formPointerPolicy) bool {
	if inputElementName == canonicalElementName(outputElementName) ||
		t.pushedOutTablePolicy() == nil {
		return false
	}
	outputElement := balancerMetadata.index(canonicalElementName(outputElementName))
	tableOrListStructure := tablePartsSet.get(outputElement) ||
		outputElement == liTag || outputElement == optionTag
	if tableContext == -1 &&
		t.pushedOut.isEmpty() &&
		!(t.hasOpenHtmlOutputTemplate() && tableOrListStructure) {
		return false
	}
	if inputElementName == "table" && isForeignContentRoot(outputElementName) {
		// SVG and MathML use their own insertion rules, so table-part local
		// names can remain children of the mapped root without table recovery.
		return false
	}
	if hasSpecialTextModeForIndex(outputElement) {
		return true
	}
	if outputElementName == "form" {
		return tableContext != -1 && policy.preparedFormStartWillEmitAsHtml()
	}
	return tableOrListStructure ||
		outputElement == selectTag ||
		outputElement == templateTag ||
		isForeignContentRoot(outputElementName)
}

// outputTableContextForStart returns the nearest represented or policy-only
// HTML table insertion context.
func (t *tagBalancingHtmlStreamEventReceiver) outputTableContextForStart() int {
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
		if tableFormScopeBoundaries.get(outputElement) {
			return -1
		}
		if outputElement == tableTag {
			return i
		}
	}
	return t.policyOnlyFormTableContext()
}

// preparePolicyStartInOutputTable prepares one policy result and balances the
// output table around it.  It returns whether the prepared start is kept for
// the caller to open, and the attribute list with the tag's policies applied,
// which the caller passes on in place of the one it gave.
func (t *tagBalancingHtmlStreamEventReceiver) preparePolicyStartInOutputTable(
	inputElementName string, attrs []string) (bool, []string) {
	if t.preparingPreparedPolicyStart {
		return false, attrs
	}
	policy, ok := t.underlying.(formPointerPolicy)
	if !ok {
		return false, attrs
	}
	preparedOutputName, preparedAttrs := policy.prepareForStartTag(inputElementName, attrs)
	outputTableContext := t.outputTableContextForStart()
	if outputTableContext == -1 {
		return false, preparedAttrs
	}
	if inputElementName != "form" && preparedOutputName == "form" &&
		t.pushedOutTablePolicy() != nil && policy.preparedFormStartWillEmitAsHtml() {
		// The output parser would insert this mapped form in table mode and
		// pop it immediately, while the input element may remain open.  Keep
		// the logical input entry but suppress the unstable mapped start.
		return true, preparedAttrs
	}
	if preparedOutputName != "" {
		if t.outputStartNeedsTablePreparation(inputElementName, preparedOutputName, outputTableContext) {
			t.prepareForOutputStart(preparedOutputName, preparedAttrs, outputTableContext)
		}
	}
	return false, preparedAttrs
}

// outputStartNeedsTablePreparation reports whether input balancing alone cannot
// place this output start safely.
func (t *tagBalancingHtmlStreamEventReceiver) outputStartNeedsTablePreparation(
	inputElementName, outputElementName string, tableContext int) bool {
	return inputElementName != canonicalElementName(outputElementName) ||
		tableContext < 0 ||
		tableContext >= t.openElements.size() ||
		t.openElements.get(tableContext) != t.outputElements.get(tableContext) ||
		!t.outputSuffixMatchesInput(tableContext)
}

// prepareForOutputStart balances a table before a prepared output tag that
// cannot stay in it.
func (t *tagBalancingHtmlStreamEventReceiver) prepareForOutputStart(
	outputElementName string, attrs []string, tableContext int) {
	if t.outputStartTagUsesForeignContentRules(outputElementName, attrs) {
		return
	}
	outputElement := balancerMetadata.index(canonicalElementName(outputElementName))
	if outputElement != tableTag &&
		balancerMetadata.canContain(tableTag, outputElement) {
		return
	}
	t.retireOutputTableForFosteredContent(tableContext)
}

// retireOutputTableForFosteredContent closes an output table before content
// its insertion mode fosters out.
func (t *tagBalancingHtmlStreamEventReceiver) retireOutputTableForFosteredContent(tableContext int) {
	if tableContext == policyOnlyTableContext {
		t.underlying.(formPointerPolicy).retireOutputTableForForm(false)
		return
	}
	if tableContext < 0 || tableContext >= t.openElements.size() {
		return
	}
	if t.openElements.get(tableContext) != tableTag {
		t.retireMappedOutputTable(tableContext)
		return
	}
	if t.outputSuffixMatchesInput(tableContext) {
		top := tableContext
		for i := tableContext + 1; i < t.openElements.size(); i++ {
			if t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
				!t.outputElementsInForeignContent.get(i) &&
				tableContextSet.get(t.outputElements.get(i)) {
				top = i
			}
		}
		t.pushOutTable(top)
		return
	}
	if p, ok := t.underlying.(formPointerPolicy); ok &&
		p.retireOutputTableForForm(true) {
		t.markRetiredTableDescendants(tableContext)
		t.pushedOut.set(tableContext)
		t.outputTableUnavailable.set(tableContext)
	}
}

// stackForeignFormWithoutOutput keeps an input foreign form from closing an
// older HTML form on its end.
func (t *tagBalancingHtmlStreamEventReceiver) stackForeignFormWithoutOutput(serial int) {
	stackIndex := t.openElements.size()
	t.openElements.add(formTag)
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

// stackElementWithoutOutput keeps a deliberately suppressed start available
// for its matching end.
func (t *tagBalancingHtmlStreamEventReceiver) stackElementWithoutOutput(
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
func (t *tagBalancingHtmlStreamEventReceiver) discardStackSuffix(fromIndex int) {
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

// forgetListOutputContextsFrom forgets list-output markers at or above a
// stack suffix being changed.
func (t *tagBalancingHtmlStreamEventReceiver) forgetListOutputContextsFrom(fromIndex int) {
	if fromIndex <= t.outputlessImpliedListAfterEmittedItem {
		t.outputlessImpliedListAfterEmittedItem = -1
	}
	if fromIndex <= t.outputListItemAfterClosedSelect {
		t.outputListItemAfterClosedSelect = -1
	}
}

// suppressedMappedForeignTableIndex returns the table whose policy-produced
// foreign select suppresses its contents.
func (t *tagBalancingHtmlStreamEventReceiver) suppressedMappedForeignTableIndex() int {
	// Asked on every event, and the scan can only find a marked table.
	if t.suppressedMappedForeignSubtrees.isEmpty() {
		return -1
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) == tableTag &&
			t.suppressedMappedForeignSubtrees.get(i) {
			return i
		}
	}
	return -1
}

// hasOpenTableAbove reports whether a tracked descendant table should consume
// the next table end.
func (t *tagBalancingHtmlStreamEventReceiver) hasOpenTableAbove(stackIndex int) bool {
	for i := t.openElements.size() - 1; i > stackIndex; i-- {
		if t.openElements.get(i) == tableTag {
			return true
		}
	}
	return false
}

// resetMappedForeignTableSuppressionIfPolicyEnded removes logical state left
// after an ancestor end closed the policy's suppressed select before the input
// table itself ended.
func (t *tagBalancingHtmlStreamEventReceiver) resetMappedForeignTableSuppressionIfPolicyEnded() {
	tableIndex := t.suppressedMappedForeignTableIndex()
	if tableIndex >= 0 {
		policy := t.pushedOutTablePolicy()
		if policy != nil && policy.isSuppressingOutputAndContent() {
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
func (t *tagBalancingHtmlStreamEventReceiver) resetDroppedSuppressedTableIfPolicyEnded() {
	if t.droppedSuppressedTableDepth != 0 &&
		t.suppressedMappedForeignTableIndex() < 0 {
		t.droppedSuppressedTableDepth = 0
	}
}

// resetDroppedSuppressedOption retires logical and formatting state from a
// policy-suppressed option.
func (t *tagBalancingHtmlStreamEventReceiver) resetDroppedSuppressedOption() {
	if t.droppedSuppressedOptionOwnsPolicyEntry &&
		t.droppedSuppressedOptionStackDepth >= 0 {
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
func (t *tagBalancingHtmlStreamEventReceiver) resetDroppedSuppressedOptionIfPolicyEnded() {
	if t.droppedSuppressedOptionDepth == 0 {
		return
	}
	policy := t.pushedOutTablePolicy()
	if policy == nil || !policy.isSuppressingOutputAndContent() {
		t.resetDroppedSuppressedOption()
	}
}

// hasTrackedOptionAtOrAbove reports whether a normal stacked option is inside
// the untracked option run.
func (t *tagBalancingHtmlStreamEventReceiver) hasTrackedOptionAtOrAbove(stackIndex int) bool {
	if stackIndex < 0 {
		return false
	}
	for i := t.openElements.size() - 1; i >= stackIndex; i-- {
		if t.openElements.get(i) == optionTag {
			return true
		}
	}
	return false
}

// formStartTagTableContext reports whether an HTML form start is handled by
// the special in-table rule.
func (t *tagBalancingHtmlStreamEventReceiver) formStartTagTableContext(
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
		if inputElement == tableTag {
			if t.pushedOut.get(i) {
				policyContext := t.policyOnlyFormTableContext()
				if policyContext != -1 {
					return policyContext
				}
				if t.outputForeignContentRootName() != "" {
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
			if outputElement == tableTag && !t.outputElementsInForeignContent.get(i) {
				return i
			}
			return -1
		}
		if outputElement != noOutputElement &&
			tableFormScopeBoundaries.get(outputElement) {
			return t.policyOnlyFormTableContext()
		}
		if outputElement == tableTag && !t.outputElementsInForeignContent.get(i) {
			return i
		}
	}
	return t.policyOnlyFormTableContext()
}

// policyOnlyFormTableContext returns the table context known only to the
// policy's more complete output stack.
func (t *tagBalancingHtmlStreamEventReceiver) policyOnlyFormTableContext() int {
	if p, ok := t.underlying.(formPointerPolicy); ok && p.formStartTagUsesTableRules() {
		return policyOnlyTableContext
	}
	return -1
}

// retireOutputTableForForm retires a mapped table represented on either
// available output stack.
func (t *tagBalancingHtmlStreamEventReceiver) retireOutputTableForForm(tableContext int) {
	if tableContext == inputOnlyTableContext {
		return
	} else if tableContext == policyOnlyTableContext {
		t.underlying.(formPointerPolicy).retireOutputTableForForm(false)
	} else if tableContext >= 0 &&
		t.openElements.get(tableContext) == tableTag {
		if tableContext+1 < t.openElements.size() &&
			t.sentToUnderlying.get(tableContext) &&
			!t.pushedOut.get(tableContext) &&
			t.outputElements.get(tableContext) == tableTag &&
			!t.outputElementsInForeignContent.get(tableContext) &&
			t.outputSuffixChangesTableInsertionMode(tableContext) {
			if p, ok := t.underlying.(formPointerPolicy); ok &&
				p.retireOutputTableForForm(true) {
				// A dropped or renamed template can leave the logical input context
				// above a physical output table.  Content after an output-ignored form
				// would be foster-parented from that table even though the logical
				// template contains it, so close the table now as the text path would
				// if the dropped boundary were absent.  A dropped row group or row is
				// no such boundary: the output parser implies it again, the form is
				// inserted in the row and popped, and the table stays open for the
				// cells that follow.
				t.markRetiredTableDescendants(tableContext)
				t.pushedOut.set(tableContext)
				t.outputTableUnavailable.set(tableContext)
			}
		}
	} else {
		t.retireMappedOutputTable(tableContext)
	}
}

// outputSuffixMatchesInput reports whether the output suffix represents the
// same parser contexts as input.
func (t *tagBalancingHtmlStreamEventReceiver) outputSuffixMatchesInput(tableContext int) bool {
	for i := tableContext + 1; i < t.openElements.size(); i++ {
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

// outputSuffixChangesTableInsertionMode reports whether the output between
// this table and the current position parses in a different table insertion
// mode than the input did.
func (t *tagBalancingHtmlStreamEventReceiver) outputSuffixChangesTableInsertionMode(tableContext int) bool {
	for i := tableContext + 1; i < t.openElements.size(); i++ {
		inputElement := t.openElements.get(i)
		if t.outputElements.get(i) == noOutputElement &&
			!t.pushedOut.get(i) &&
			(inputElement == tbodyTag || inputElement == trTag) {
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
func (t *tagBalancingHtmlStreamEventReceiver) markRetiredTableDescendants(tableContext int) {
	for i := tableContext + 1; i < t.openElements.size(); i++ {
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
func (t *tagBalancingHtmlStreamEventReceiver) shouldSendClose(stackIndex int) bool {
	return t.sentToUnderlying.get(stackIndex) &&
		(!t.pushedOut.get(stackIndex) ||
			t.isRetiredInputTable(stackIndex) ||
			t.pushedMappedTemplateOutputOpen.get(stackIndex))
}

// isRetiredInputTable reports whether a pushed table was retained as an
// outputless policy-stack entry.
func (t *tagBalancingHtmlStreamEventReceiver) isRetiredInputTable(stackIndex int) bool {
	return t.pushedOut.get(stackIndex) &&
		t.outputTableUnavailable.get(stackIndex) &&
		t.openElements.get(stackIndex) == tableTag
}

// isOutputlessSyntheticScopeBoundary reports whether the entry is a synthetic
// scope boundary that established no boundary in the output.
func (t *tagBalancingHtmlStreamEventReceiver) isOutputlessSyntheticScopeBoundary(stackIndex int) bool {
	if t.impliedInputTables.get(stackIndex) && t.pushedOut.get(stackIndex) {
		if p, ok := t.underlying.(formPointerPolicy); ok && p.hasRetiredFormTextContext() {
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
		!(t.pushedOut.get(stackIndex) && t.foreignRootPendingTableReturn != "")) ||
		t.isNeverSentImpliedListItem(stackIndex)
}

// retireMappedOutputTable closes a policy-produced table whose logical input
// element must remain open.
func (t *tagBalancingHtmlStreamEventReceiver) retireMappedOutputTable(tableContext int) {
	if tableContext < 0 ||
		tableContext >= t.openElements.size() ||
		t.openElements.get(tableContext) == tableTag ||
		t.outputElements.get(tableContext) != tableTag ||
		!t.sentToUnderlying.get(tableContext) ||
		t.pushedOut.get(tableContext) ||
		t.outputElementsInForeignContent.get(tableContext) {
		return
	}
	if tableContext+1 == t.openElements.size() {
		// The mapped table that triggers this rule is outside any row, cell or
		// caption context.  Closing by the input name keeps the policy's own
		// input/output stack synchronized.
		t.underlying.closeTag(balancerMetadata.canonNameForIndex(t.openElements.get(tableContext)))
	} else {
		p, ok := t.underlying.(formPointerPolicy)
		if !ok || !p.retireOutputTableForForm(false) {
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
func (t *tagBalancingHtmlStreamEventReceiver) hasOpenTemplateElement() bool {
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if t.openElements.get(i) == templateTag {
			return true
		}
	}
	return false
}

// hasOpenLinkInFormattingScope reports whether an a is open above the nearest
// formatting marker.
func (t *tagBalancingHtmlStreamEventReceiver) hasOpenLinkInFormattingScope(lowerBound int) bool {
	for i := t.outputElements.size() - 1; i >= max(0, lowerBound); i-- {
		openElementIndex := t.outputElements.get(i)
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
func (t *tagBalancingHtmlStreamEventReceiver) outputElementIndexForLastOpenTag(inputElementIndex int) int {
	if p, ok := t.underlying.(openTagOutputPolicy); ok {
		if p.outputSelectRetiredForLastOpenTag() {
			t.markOutputSelectRetired()
		}
		outputElementName := p.outputElementNameForLastOpenTag()
		if outputElementName != "" {
			return balancerMetadata.index(canonicalElementName(outputElementName))
		}
		return noOutputElement
	}
	return inputElementIndex
}

// lastOutputElementUsedForeignContentRules reports whether the most recently
// emitted element is in SVG or MathML.
func (t *tagBalancingHtmlStreamEventReceiver) lastOutputElementUsedForeignContentRules() bool {
	if p, ok := t.underlying.(openTagOutputPolicy); ok {
		return p.outputElementForLastOpenTagUsedForeignContentRules()
	}
	return false
}

// lastOutputElementStartsForeignContent reports whether policy renamed the
// most recent output to an SVG or MathML root.
func (t *tagBalancingHtmlStreamEventReceiver) lastOutputElementStartsForeignContent(inputElementName string) bool {
	p, ok := t.underlying.(openTagOutputPolicy)
	if !ok {
		return false
	}
	outputName := p.outputElementNameForLastOpenTag()
	if outputName == "" {
		return false
	}
	canonOutputName := canonicalElementName(outputName)
	return inputElementName != canonOutputName && isForeignContentRoot(canonOutputName)
}

// isOutputInForeignContent reports whether a foreign table-part token will
// actually be written in foreign content.
func (t *tagBalancingHtmlStreamEventReceiver) isOutputInForeignContent() bool {
	policy := t.pushedOutTablePolicy()
	return policy != nil && policy.isOutputInForeignContent()
}

// textIsInForeignContent reports whether the insertion point is under SVG or
// MathML rules.
func (t *tagBalancingHtmlStreamEventReceiver) textIsInForeignContent() bool {
	policy := t.pushedOutTablePolicy()
	if policy != nil {
		return policy.outputStartTagUsesForeignContentRules("a", nil)
	}
	return t.foreignContent.startTagUsesForeignContentRules("a", nil)
}

// forwardedForeignRootBoundary returns the stack depth of the innermost
// forwarded SVG or MathML root that the output entered, when the content
// arriving now goes inside that root, or -1.
func (t *tagBalancingHtmlStreamEventReceiver) forwardedForeignRootBoundary(elIndex int) int {
	if elIndex != TextNode && tablePartsSet.get(elIndex) {
		return -1
	}
	// Nothing is under a root the output parser has left: an emitted
	// breakout pops it there, and text or a later tag is HTML again.
	if t.outputForeignContentRootName() == "" {
		return -1
	}
	// The innermost forwarded root that the output entered and that the
	// input parser still has open.  A breakout pops the roots it breaks out
	// of, so after one the boundary is the next root out, if any.  When the
	// input parser has none open, but the output parser still does because
	// the policy dropped the breakout, the innermost emitted root stands.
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
	// entry is open above the root, at an integration point, or when it
	// broke out of an inner root only and so landed at the integration
	// point inside this one.  With neither, a foreign current node took the
	// foreign path in openTag before reaching here, and a breakout out of
	// the last root is judged against the HTML below it, as a browser
	// inserts it there.
	inside := elIndex == TextNode ||
		t.openElements.size() > rootDepth ||
		(rootIsOpen && poppedInnerRoot)
	if inside {
		return rootDepth
	}
	return -1
}

// outputForeignContentRootName returns the outermost foreign root the policy
// has actually emitted, if known.
func (t *tagBalancingHtmlStreamEventReceiver) outputForeignContentRootName() string {
	policy := t.pushedOutTablePolicy()
	if policy != nil {
		return policy.outputForeignContentRootName()
	}
	return ""
}

// outputStartTagUsesForeignContentRules reports whether the current output
// context applies foreign rules to this tag.
func (t *tagBalancingHtmlStreamEventReceiver) outputStartTagUsesForeignContentRules(
	elementName string, attrs []string) bool {
	policy := t.pushedOutTablePolicy()
	return policy != nil && policy.outputStartTagUsesForeignContentRules(elementName, attrs)
}

// outputTemplateStartTagUsesForeignContentRules reports whether retained
// template contents apply foreign rules to this start.
func (t *tagBalancingHtmlStreamEventReceiver) outputTemplateStartTagUsesForeignContentRules(
	elementName string, attrs []string) bool {
	policy := t.pushedOutTablePolicy()
	return policy != nil &&
		policy.outputTemplateStartTagUsesForeignContentRules(elementName, attrs)
}

// outputStartTagUsesHtmlIntegrationPointRules reports whether output handles
// this HTML start at a foreign integration point.
func (t *tagBalancingHtmlStreamEventReceiver) outputStartTagUsesHtmlIntegrationPointRules(
	elementName string, attrs []string) bool {
	policy := t.pushedOutTablePolicy()
	return policy != nil &&
		policy.outputStartTagUsesHtmlIntegrationPointRules(elementName, attrs)
}

// outputContainerIsParagraph reports whether an HTML form start must close a
// policy-produced paragraph.
func (t *tagBalancingHtmlStreamEventReceiver) outputContainerIsParagraph() bool {
	if p, ok := t.underlying.(openTagOutputPolicy); ok {
		return p.outputContainerElementName() == "p"
	}
	return false
}

// outputContainerIsAnchor reports whether an HTML start must close a
// policy-produced link.
func (t *tagBalancingHtmlStreamEventReceiver) outputContainerIsAnchor() bool {
	if p, ok := t.underlying.(openTagOutputPolicy); ok {
		return p.outputContainerElementName() == "a"
	}
	return false
}

// pushedOutTablePolicy returns the pushed-out-table operations supported by
// the current policy.
func (t *tagBalancingHtmlStreamEventReceiver) pushedOutTablePolicy() pushedOutTablePolicy {
	if p, ok := t.underlying.(pushedOutTablePolicy); ok && p.supportsPushedOutTableOperations() {
		return p
	}
	return nil
}

// retirePendingUnrecognizedHtmlTextElement ends an HTML text element whose
// case-sensitive input name was not parsed as one.
func (t *tagBalancingHtmlStreamEventReceiver) retirePendingUnrecognizedHtmlTextElement() {
	pending := t.pendingUnrecognizedHtmlTextElement
	if pending == "" {
		return
	}
	t.pendingUnrecognizedHtmlTextElement = ""
	passthrough := t.indexOfPassthroughNamed(pending)
	if passthrough >= 0 {
		t.closePassthrough(passthrough, true)
	}
}

// openElement opens one logical element, suppressing unsafe table structure if
// needed.
func (t *tagBalancingHtmlStreamEventReceiver) openElement(inputElementIndex int, attrs []string) int {
	return t.openElementImplied(inputElementIndex, attrs, false)
}

// openElementImplied opens one logical element, optionally treating an implied
// table as part of the structure below a synthetic table that the policy did
// not emit.
func (t *tagBalancingHtmlStreamEventReceiver) openElementImplied(
	inputElementIndex int, attrs []string, implied bool) int {
	inputElementName := balancerMetadata.canonNameForIndex(inputElementIndex)
	policy := t.pushedOutTablePolicy()
	if policy != nil && t.shouldSuppressTablePartIncludingTable(inputElementIndex, implied) {
		policy.openTagWithoutOutput(inputElementName, attrs)
		return noOutputElement
	}
	if policy != nil &&
		inputElementIndex != tableTag &&
		tablePartsSet.get(inputElementIndex) &&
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
func (t *tagBalancingHtmlStreamEventReceiver) shouldSuppressTablePart(elIndex int) bool {
	return t.shouldSuppressTablePartIncludingTable(elIndex, false)
}

func (t *tagBalancingHtmlStreamEventReceiver) shouldSuppressTablePartIncludingTable(
	elIndex int, includeTable bool) bool {
	if (elIndex == tableTag && !includeTable) || !tablePartsSet.get(elIndex) {
		return false
	}
	for i := t.openElements.size() - 1; i >= 0; i-- {
		if includeTable && t.openElements.get(i) == templateTag {
			return false
		}
		if t.outputTableUnavailable.get(i) {
			return true
		}
		if t.openElements.get(i) == tableTag {
			outputElement := t.outputElements.get(i)
			return t.sentToUnderlying.get(i) &&
				outputElement != noOutputElement &&
				outputElement != tableTag &&
				outputElement != templateTag &&
				!t.outputElementsInForeignContent.get(i) &&
				!(t.outputElementsStartForeignContent.get(i) &&
					t.isOutputInForeignContent())
		}
		if t.sentToUnderlying.get(i) && !t.pushedOut.get(i) &&
			t.outputElements.get(i) == tableTag &&
			!t.outputElementsInForeignContent.get(i) {
			return false
		}
	}
	return false
}

// hasUnavailableOutputlessTable reports whether an unavailable logical table
// also emitted no element.
func (t *tagBalancingHtmlStreamEventReceiver) hasUnavailableOutputlessTable() bool {
	for i := t.outputTableUnavailable.nextSetBit(0); i >= 0; i = t.outputTableUnavailable.nextSetBit(i + 1) {
		if t.outputElements.get(i) == noOutputElement {
			return true
		}
	}
	return false
}

// hasOutputlessTemplateAbove reports whether a dropped or renamed template
// separates an output table.
func (t *tagBalancingHtmlStreamEventReceiver) hasOutputlessTemplateAbove(tableContext int) bool {
	for i := t.openElements.size() - 1; i > tableContext; i-- {
		if t.openElements.get(i) == templateTag &&
			t.outputElements.get(i) != templateTag {
			return true
		}
	}
	return false
}

// hasDroppedTemplateAbove reports whether policy suppressed a template that
// still affects input parsing.
func (t *tagBalancingHtmlStreamEventReceiver) hasDroppedTemplateAbove(stackIndex int) bool {
	for i := t.openElements.size() - 1; i > stackIndex; i-- {
		if t.openElements.get(i) == templateTag &&
			t.outputElements.get(i) == noOutputElement {
			return true
		}
	}
	return false
}

// hasSpecialTextModeForIndex reports whether content this element holds is
// read as text by the lexer.
func hasSpecialTextModeForIndex(elementIndex int) bool {
	name := balancerMetadata.canonNameForIndex(elementIndex)
	switch getModeForTag(name) {
	case pcdataMode, voidMode:
		return false
	case cdataMode, cdataSometimesMode, rcdataMode, plainTextMode:
		return true
	}
	panic(fmt.Sprintf("unknown element %s", name))
}

// writtenAsRawTextElement reports whether content this element holds is read
// as text in the output too.
func writtenAsRawTextElement(elementIndex int) bool {
	name := balancerMetadata.canonNameForIndex(elementIndex)
	return hasSpecialTextModeForIndex(elementIndex) && name == safeName(name)
}

// isInterElementWhitespace reports whether text is the value of an
// inter-element whitespace text node as defined by HTML5.
func isInterElementWhitespace(text string) bool {
	for i := 0; i < len(text); i++ {
		if !isHtmlSpace(rune(text[i])) {
			return false
		}
	}
	return true
}
