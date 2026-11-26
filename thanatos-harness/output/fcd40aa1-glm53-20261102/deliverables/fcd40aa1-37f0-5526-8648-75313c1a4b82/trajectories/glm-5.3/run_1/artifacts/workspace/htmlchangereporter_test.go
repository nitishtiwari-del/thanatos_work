// Copyright (c) 2019, Mike Samuel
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
// A PARTICULAR PURPOSE ARE DISCLAIMED.  IN NO EVENT SHALL THE COPYRIGHT
// HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

import (
	"strings"
	"testing"
)

// hcrContext is an opaque test value compared via identity.
type hcrContext struct{}

// hcrResult is the sanitized HTML and the log of what the listener was told
// about it.
type hcrResult struct {
	html string
	log  string
}

// hcrLoggingListener appends each notification to log as "<tag>" for a
// discarded tag or "<tag attr...>" for discarded attributes.
type hcrLoggingListener struct {
	expectedContext interface{}
	log             *strings.Builder
}

func (l *hcrLoggingListener) DiscardedTag(context interface{}, elementName string) {
	if context != l.expectedContext {
		l.log.WriteString("unexpected context ")
	}
	l.log.WriteString("<" + elementName + "> ")
}

func (l *hcrLoggingListener) DiscardedAttributes(context interface{}, tagName string, attributeNames []string) {
	if context != l.expectedContext {
		l.log.WriteString("unexpected context ")
	}
	l.log.WriteString("<" + tagName)
	for _, attributeName := range attributeNames {
		l.log.WriteString(" " + attributeName)
	}
	l.log.WriteString("> ")
}

func (l *hcrLoggingListener) DiscardedAttribute(context interface{}, tagName, attributeName, attributeValue string) {
}

func (l *hcrLoggingListener) DiscardedText(context interface{}, elementName, text string) {
}

// hcrVerboseListener logs as hcrLoggingListener does, and additionally each
// discarded attribute's value as tag.attr="value" and dropped text as
// element{text}.
type hcrVerboseListener struct {
	hcrLoggingListener
}

func (l *hcrVerboseListener) DiscardedAttribute(context interface{}, tagName, attributeName, attributeValue string) {
	if context != l.expectedContext {
		l.log.WriteString("unexpected context ")
	}
	l.log.WriteString(tagName + "." + attributeName + "=\"" + attributeValue + "\" ")
}

func (l *hcrVerboseListener) DiscardedText(context interface{}, elementName, text string) {
	if context != l.expectedContext {
		l.log.WriteString("unexpected context ")
	}
	l.log.WriteString(elementName + "{" + text + "} ")
}

// hcrSanitize sanitizes html under policy, recording every listener
// notification.
func hcrSanitize(policy *PolicyFactory, html string, verbose bool) hcrResult {
	testContext := &hcrContext{}
	var out strings.Builder
	var log strings.Builder
	renderer := newHtmlStreamRenderer(&out, nil)
	var listener HtmlChangeListener
	if verbose {
		listener = &hcrVerboseListener{hcrLoggingListener{testContext, &log}}
	} else {
		listener = &hcrLoggingListener{testContext, &log}
	}
	hcr := newHtmlChangeReporter(renderer, listener, testContext)
	hcr.setPolicy(policy.Apply(hcr.getWrappedRenderer()))
	sanitize(html, hcr.getWrappedPolicy())
	return hcrResult{out.String(), log.String()}
}

func hcrSanitizeDefault(policy *PolicyFactory, html string) hcrResult {
	return hcrSanitize(policy, html, false)
}

func hcrSanitizeVerbose(policy *PolicyFactory, html string) hcrResult {
	return hcrSanitize(policy, html, true)
}

// hcrTextAndTagCollector collects dropped text as element:text and discarded
// tags.
type hcrTextAndTagCollector struct {
	dropped *[]string
	tags    *[]string
}

func (l *hcrTextAndTagCollector) DiscardedTag(context interface{}, elementName string) {
	*l.tags = append(*l.tags, elementName)
}

func (l *hcrTextAndTagCollector) DiscardedAttributes(context interface{}, tagName string, attributeNames []string) {
	// Not under test.
}

func (l *hcrTextAndTagCollector) DiscardedAttribute(context interface{}, tagName, attributeName, attributeValue string) {
}

func (l *hcrTextAndTagCollector) DiscardedText(context interface{}, elementName, text string) {
	*l.dropped = append(*l.dropped, elementName+":"+text)
}

// hcrScriptAndStyleWithText keeps script and style with their content, as a
// template host might.
func hcrScriptAndStyleWithText() *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElements("script", "style").
		AllowTextIn("script", "style").
		ToFactory()
}

// hcrRenamingSpanToDiv renames span to div.  div is allowed as well so that
// text inside the renamed element is kept: the policy decides whether an
// element may hold text by the name it is emitted under.
func hcrRenamingSpanToDiv() *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(elementName string, attrs []string) (string, []string, bool) {
				return "div", attrs, true
			}), "span").
		AllowElements("div").
		AllowAttributes("id").OnElements("span").
		ToFactory()
}

func TestChangeReporting(t *testing.T) {
	result := hcrSanitizeDefault(Sanitizers.FORMATTING,
		"<textarea>Hello</textarea>,<b onclick=alert(42)>World</B>!"+
			"<Script type=text/javascript>doEvil()</script><PLAINTEXT>")

	if got, want := result.html, "Hello,<b>World</b>!"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log,
		"<textarea> <b onclick> <script> <plaintext> "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestDuplicateAttributesAreReported: HTML forbids repeating an attribute name
// on one tag, so the sanitizer keeps the first and drops the rest.  Those drops
// used to be invisible to the listener because the surviving attribute left the
// name in the output.
func TestDuplicateAttributesAreReported(t *testing.T) {
	result := hcrSanitizeDefault(Sanitizers.LINKS,
		"<a href=\"https://www.example.org/\" HREF=\"javascript:alert(1)\">"+
			"legal link</a>")

	if got, want := result.html,
		"<a href=\"https://www.example.org/\" rel=\"nofollow\">legal link</a>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<a href> "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

func TestDuplicateAttributesReportedOncePerExtraCopy(t *testing.T) {
	result := hcrSanitizeDefault(Sanitizers.LINKS,
		"<a href=\"https://www.example.org/\" href=\"/one\" href=\"/two\">"+
			"link</a>")

	if got, want := result.html,
		"<a href=\"https://www.example.org/\" rel=\"nofollow\">link</a>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<a href href> "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestRejectedAndDuplicateAttributesReportedTogether: attributes the policy
// rejects and duplicates arrive in one report.
func TestRejectedAndDuplicateAttributesReportedTogether(t *testing.T) {
	result := hcrSanitizeDefault(Sanitizers.LINKS,
		"<a onclick=alert(42) href=\"https://www.example.org/\" href=\"/x\">"+
			"link</a>")

	if got, want := result.html,
		"<a href=\"https://www.example.org/\" rel=\"nofollow\">link</a>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<a onclick href> "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestDuplicateAttributesOnADiscardedTagReportOnlyTheTag: when the whole tag
// goes, it is reported as a discarded tag and its attributes are not reported
// separately, duplicates included.
func TestDuplicateAttributesOnADiscardedTagReportOnlyTheTag(t *testing.T) {
	result := hcrSanitizeDefault(Sanitizers.FORMATTING,
		"<script src=\"a.js\" SRC=\"b.js\">doEvil()</script>")

	if got, want := result.html, ""; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<script> "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestRepeatsThePolicyKeepsAreNotReported: the report is a diff against what
// the policy actually emitted, not a prediction from the input, so a policy that
// keeps a repeated attribute is not reported as having dropped one.
func TestRepeatsThePolicyKeepsAreNotReported(t *testing.T) {
	testContext := &hcrContext{}
	var out strings.Builder
	var log strings.Builder
	renderer := newHtmlStreamRenderer(&out, nil)
	hcr := newHtmlChangeReporter(renderer, &hcrLoggingListener{testContext, &log}, testContext)
	wrapped := hcr.getWrappedRenderer()
	// A policy that forwards every event through untouched, deduping nothing.
	hcr.setPolicy(forwardingPolicy{wrapped})

	sanitize("<b id=one id=two>x</b>", hcr.getWrappedPolicy())

	if got, want := out.String(), "<b id=\"one\" id=\"two\">x</b>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got := log.String(); got != "" {
		t.Errorf("log = %q, want empty", got)
	}
}

// forwardingPolicy forwards every event through untouched, as the original's
// test does with an anonymous policy that dedups nothing.
type forwardingPolicy struct{ out htmlStreamEventReceiver }

func (p forwardingPolicy) openDocument()  { p.out.openDocument() }
func (p forwardingPolicy) closeDocument() { p.out.closeDocument() }
func (p forwardingPolicy) openTag(elementName string, attrs []string) {
	p.out.openTag(elementName, attrs)
}
func (p forwardingPolicy) closeTag(elementName string) { p.out.closeTag(elementName) }
func (p forwardingPolicy) text(text string)            { p.out.text(text) }

// TestPolicyDecoratorDoesNotClaimPushedOutTableOperations: a public policy
// decorator cannot implement the package-private feedback.
func TestPolicyDecoratorDoesNotClaimPushedOutTableOperations(t *testing.T) {
	testContext := &hcrContext{}
	var out strings.Builder
	var log strings.Builder
	renderer := newHtmlStreamRenderer(&out, nil)
	hcr := newHtmlChangeReporter(renderer, &hcrLoggingListener{testContext, &log}, testContext)
	delegate := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "div").
		ToFactory().
		Apply(hcr.getWrappedRenderer())
	hcr.setPolicy(forwardingPolicy{delegate})

	sanitize("<table><div>x<tr><td>y</td></tr></table>tail", hcr.getWrappedPolicy())

	if got, want := out.String(),
		"<table></table><div>x</div>"+
			"<table><tbody><tr><td>y</td></tr></tbody></table>tail"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got := log.String(); got != "" {
		t.Errorf("log = %q, want empty", got)
	}
}

// TestRenamedElementIsNotReportedAsDiscarded: ElementPolicy.apply may return
// another element name, and the reporter used to decide whether a tag survived
// by comparing names, so a renamed element was reported as discarded and,
// because a discarded tag's attributes are not reported, its attribute drops
// went unreported too (#435).
func TestRenamedElementIsNotReportedAsDiscarded(t *testing.T) {
	result := hcrSanitizeDefault(hcrRenamingSpanToDiv(), "<span id=a id=b>hi</span>")

	if got, want := result.html, "<div id=\"a\">hi</div>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<span id> "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestRejectedAttributesOnARenamedElementAreReported: attribute reports on a
// renamed element carry the input element name.
func TestRejectedAttributesOnARenamedElementAreReported(t *testing.T) {
	result := hcrSanitizeDefault(hcrRenamingSpanToDiv(),
		"<span id=a onclick=alert(1)>hi</span>")

	if got, want := result.html, "<div id=\"a\">hi</div>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<span onclick> "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

func TestRenamedElementWithNothingDroppedReportsNothing(t *testing.T) {
	result := hcrSanitizeDefault(hcrRenamingSpanToDiv(), "<span id=a>hi</span>")

	if got, want := result.html, "<div id=\"a\">hi</div>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got := result.log; got != "" {
		t.Errorf("log = %q, want empty", got)
	}
}

// TestDroppedFormattingMarkerDoesNotProtectLinksWithAReporter: reporter
// indirection preserves output-aware nested-link balancing.
func TestDroppedFormattingMarkerDoesNotProtectLinksWithAReporter(t *testing.T) {
	result := hcrSanitizeDefault(Sanitizers.LINKS,
		"<a href=u><marquee><a href=v>x</a></marquee>y</a>")

	if got, want := result.html,
		"<a href=\"u\" rel=\"nofollow\"></a>"+
			"<a href=\"v\" rel=\"nofollow\">x</a>y"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<marquee> "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestAttributesRejectedFromAnElementThenSkippedAreReported: an element the
// policy allows but skips when attribute-less goes when every attribute on it is
// rejected.  The attributes are still reported: rejecting them was the policy's
// decision, and the tag went as a consequence (#447).  Each is also reported
// with its value (#243).
func TestAttributesRejectedFromAnElementThenSkippedAreReported(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("span").
		AllowAttributes("id").OnElements("span").
		ToFactory()
	result := hcrSanitizeVerbose(p, "<span onclick=x>hi</span>")

	if got, want := result.html, "hi"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<span> <span onclick> span.onclick=\"x\" "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestRejectedUrlOnASkippedLinkIsReportedWithItsValue is the
// intrusion-detection case from #447: the rejected URL is the signal.
func TestRejectedUrlOnASkippedLinkIsReportedWithItsValue(t *testing.T) {
	result := hcrSanitizeVerbose(Sanitizers.LINKS,
		"<a href=\"javascript:alert(1)\">x</a>")

	if got, want := result.html, "x"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log,
		"<a> <a href> a.href=\"javascript:alert(1)\" "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestAttributesOnADisallowedElementAreNotReported: attributes on an element
// the policy does not allow go with the tag.
func TestAttributesOnADisallowedElementAreNotReported(t *testing.T) {
	result := hcrSanitizeVerbose(Sanitizers.FORMATTING, "<div onclick=x>hi</div>")

	if got, want := result.html, "hi"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<div> "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestSkippedAttributelessElementReportsOnlyTheTag: nothing to report but the
// tag when it had no attributes to begin with.
func TestSkippedAttributelessElementReportsOnlyTheTag(t *testing.T) {
	result := hcrSanitizeVerbose(Sanitizers.LINKS, "<a>x</a>")

	if got, want := result.html, "x"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<a> "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestRejectedAttributesOnAKeptElementAreReportedWithValues: a kept element
// reports as before, and now with the values.
func TestRejectedAttributesOnAKeptElementAreReportedWithValues(t *testing.T) {
	result := hcrSanitizeVerbose(Sanitizers.FORMATTING,
		"<b onclick=\"alert(42)\" title=t>x</b>")

	if got, want := result.html, "<b>x</b>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log,
		"<b onclick title> b.onclick=\"alert(42)\" b.title=\"t\" "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestEachDroppedCopyOfARepeatedAttributeReportsItsOwnValue: each dropped copy
// of a repeated attribute carries its own value.
func TestEachDroppedCopyOfARepeatedAttributeReportsItsOwnValue(t *testing.T) {
	result := hcrSanitizeVerbose(Sanitizers.LINKS,
		"<a href=\"https://www.example.org/\" href=\"/one\" href=\"/two\">"+
			"link</a>")

	if got, want := result.html,
		"<a href=\"https://www.example.org/\" rel=\"nofollow\">link</a>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log,
		"<a href href> a.href=\"/one\" a.href=\"/two\" "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestRejectedDuplicateReportsTheRejectedValue: a rejected first copy must not
// borrow a surviving duplicate's value.
func TestRejectedDuplicateReportsTheRejectedValue(t *testing.T) {
	result := hcrSanitizeVerbose(Sanitizers.LINKS,
		"<a href=\"javascript:alert(1)\" href=\"https://safe.example/\">link</a>")

	if got, want := result.html,
		"<a href=\"https://safe.example/\" rel=\"nofollow\">link</a>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log,
		"<a href> a.href=\"javascript:alert(1)\" "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestReportedValueIsTheDecodedInputValue: the value reported is the input
// value after character references.
func TestReportedValueIsTheDecodedInputValue(t *testing.T) {
	result := hcrSanitizeVerbose(Sanitizers.FORMATTING,
		"<b onclick=\"a&amp;b&lt;c\">x</b>")

	if got, want := result.html, "<b>x</b>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<b onclick> b.onclick=\"a&b<c\" "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestARewrittenAttributeIsNotReported: an attribute the policy rewrote was
// kept, so nothing is reported.
func TestARewrittenAttributeIsNotReported(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").
		Matching(FuncAttributePolicy(
			func(element, attribute, url string) (string, bool) {
				return "https://example.com/go?u=" + url, true
			})).
		OnElements("a").
		AllowUrlProtocols("https").
		ToFactory()
	result := hcrSanitizeVerbose(p, "<a href=\"x\">l</a>")

	if got, want := result.html,
		"<a href=\"https://example.com/go?u&#61;x\">l</a>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got := result.log; got != "" {
		t.Errorf("log = %q, want empty", got)
	}
}

// TestUnrenderableScriptContentIsReported: the renderer drops the content of a
// script or style element that it cannot emit without a browser reading it
// differently, such as a --> with no comment open.  That loss happens
// downstream of the policy and used to be invisible to the listener (#155, from
// #153).
func TestUnrenderableScriptContentIsReported(t *testing.T) {
	result := hcrSanitizeVerbose(hcrScriptAndStyleWithText(),
		"<script>x --> y</script>")

	if got, want := result.html, "<script></script>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "script{x --> y} "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestUnrenderableStyleContentIsReported: a comment opened and never closed is
// the other unrenderable shape.
func TestUnrenderableStyleContentIsReported(t *testing.T) {
	result := hcrSanitizeVerbose(hcrScriptAndStyleWithText(),
		"<style>a{} <!-- b > c</style>")

	if got, want := result.html, "<style></style>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "style{a{} <!-- b > c} "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestRenderableScriptContentIsNotReported: content the renderer can emit is
// not reported.
func TestRenderableScriptContentIsNotReported(t *testing.T) {
	result := hcrSanitizeVerbose(hcrScriptAndStyleWithText(),
		"<script><!-- x --></script>")

	if got, want := result.html, "<script><!-- x --></script>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got := result.log; got != "" {
		t.Errorf("log = %q, want empty", got)
	}
}

// TestTagRemovedFromKeptLiteralContentIsReportedAsText: a tag in kept literal
// content reaches the policy as text, so the policy's removal of it must use the
// text channel rather than the tag channel.  Issue #468.
func TestTagRemovedFromKeptLiteralContentIsReportedAsText(t *testing.T) {
	result := hcrSanitizeVerbose(hcrScriptAndStyleWithText(),
		"<style>.x{}<div id=\"evil\">XSS?</div>y{}</style>")

	if got, want := result.html, "<style>.x{}y{}</style>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "style{<div id=\"evil\">XSS?</div>} "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestPolicyReportsSeparateLiteralTextDropsExactly: each report contains only
// the exact input range the policy removed.
func TestPolicyReportsSeparateLiteralTextDropsExactly(t *testing.T) {
	result := hcrSanitizeVerbose(hcrScriptAndStyleWithText(),
		"<style>a<div>x</div>b</noscript>c</style>")

	if got, want := result.html, "<style>abc</style>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log,
		"style{<div>x</div>} style{</noscript>} "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestPolicyReportsLiteralTextBackstopDropsExactly: the filter also reports
// brackets removed to prevent assembled tags.
func TestPolicyReportsLiteralTextBackstopDropsExactly(t *testing.T) {
	result := hcrSanitizeVerbose(hcrScriptAndStyleWithText(),
		"<style>a<</noscript>b<</style>")

	if got, want := result.html, "<style>ab</style>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "style{<</noscript>} style{<} "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestPolicyReportsAllAdjacentBracketsRemovedWithATag: every adjacent bracket
// removed with a tag belongs to the same report.
func TestPolicyReportsAllAdjacentBracketsRemovedWithATag(t *testing.T) {
	result := hcrSanitizeVerbose(hcrScriptAndStyleWithText(),
		"<style><<<b>payload</style>")

	if got, want := result.html, "<style>payload</style>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "style{<<<b>} "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestPolicyAndRendererTextDropsAreBothReported: policy and renderer drops are
// both reported, without overlap.
func TestPolicyAndRendererTextDropsAreBothReported(t *testing.T) {
	result := hcrSanitizeVerbose(hcrScriptAndStyleWithText(),
		"<style>a<div>x</div>-->b</style>")

	if got, want := result.html, "<style></style>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log,
		"style{<div>x</div>} style{a-->b} "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestPostprocessorTextRewriteIsNotReported: a postprocessor rewrite is not a
// policy rejection and is not reported.
func TestPostprocessorTextRewriteIsNotReported(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("style").
		AllowTextIn("style").
		WithPostprocessor(HtmlStreamEventProcessorFunc(func(sink htmlStreamEventReceiver) htmlStreamEventReceiver {
			return textRewriter{newForwardingReceiver(sink)}
		})).
		ToFactory()
	result := hcrSanitizeVerbose(policy, "<style>.x{color:red}</style>")

	if got, want := result.html, "<style>.x{color:blue}</style>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got := result.log; got != "" {
		t.Errorf("log = %q, want empty", got)
	}
}

// textRewriter rewrites text as it forwards it, as the original's test does
// with an HtmlStreamEventReceiverWrapper.
type textRewriter struct{ forwardingReceiver }

func (r textRewriter) text(text string) {
	r.sink.text(strings.ReplaceAll(text, "red", "blue"))
}

// forwardingReceiver forwards every event to the receiver it wraps, so tests can
// override the one method they care about.
type forwardingReceiver struct{ sink htmlStreamEventReceiver }

func (r forwardingReceiver) underlying() htmlStreamEventReceiver { return r.sink }
func (r forwardingReceiver) openDocument()                       { r.sink.openDocument() }
func (r forwardingReceiver) closeDocument()                      { r.sink.closeDocument() }
func (r forwardingReceiver) openTag(elementName string, attrs []string) {
	r.sink.openTag(elementName, attrs)
}
func (r forwardingReceiver) closeTag(elementName string) { r.sink.closeTag(elementName) }
func (r forwardingReceiver) text(text string)            { r.sink.text(text) }

func newForwardingReceiver(sink htmlStreamEventReceiver) forwardingReceiver {
	return forwardingReceiver{sink}
}

// TestListenerDoesNotChangeOutputBehindAPostprocessor: the balancer asks this
// channel what the policy emitted, and the channel used to answer from what
// reached the renderer.  Behind a postprocessor that drops an element the two
// differ, so merely attaching a listener changed the sanitized output.  An
// audit listener must never do that.
func TestListenerDoesNotChangeOutputBehindAPostprocessor(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements(
			"table", "colgroup", "col", "ul", "li", "div", "textarea", "tr",
			"td").
		WithPostprocessor(HtmlStreamEventProcessorFunc(func(sink htmlStreamEventReceiver) htmlStreamEventReceiver {
			return tagDropper{newForwardingReceiver(sink), "div"}
		})).
		ToFactory()
	input := "<table><col><li><div></tr><textarea><foreignObject>"
	plain := policy.Sanitize(input)
	result := hcrSanitizeVerbose(policy, input)

	if got := result.html; got != plain {
		t.Errorf("html = %q, want %q", got, plain)
	}
}

// tagDropper forwards every event but one element's tags.
type tagDropper struct {
	forwardingReceiver
	dropped string
}

func (r tagDropper) openTag(elementName string, attrs []string) {
	if elementName != r.dropped {
		r.underlying().openTag(elementName, attrs)
	}
}

func (r tagDropper) closeTag(elementName string) {
	if elementName != r.dropped {
		r.underlying().closeTag(elementName)
	}
}

// TestFormStartIgnoredForTheFormPointerIsReported: a form start the balancer
// ignores because the form element pointer is already set never reaches the
// policy, so, as for a tag dropped at the nesting limit, the balancer reports it
// here itself.  It used to vanish without a notification.
func TestFormStartIgnoredForTheFormPointerIsReported(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("form").
		AllowAttributes("id").OnElements("form").
		ToFactory()
	result := hcrSanitizeDefault(policy, "<form id=a><form id=b>x</form></form>")

	if got, want := result.html, "<form id=\"a\">x</form>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<form> "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestPolicyDropUsesAdjustedLiteralElementName: the reported container is the
// literal name emitted by an element policy.
func TestPolicyDropUsesAdjustedLiteralElementName(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(elementName string, attrs []string) (string, []string, bool) {
				return "style", attrs, true
			}), "div").
		AllowTextIn("style").
		ToFactory()
	result := hcrSanitizeVerbose(policy,
		"<div>a&lt;img onerror=alert(1)&gt;b</div>")

	if got, want := result.html, "<style>ab</style>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "style{<img onerror=alert(1)>} "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestPolicyDroppedTextReachesListenerWithAForeignReceiver: policy-side drops
// do not depend on HtmlStreamRenderer's callback.
func TestPolicyDroppedTextReachesListenerWithAForeignReceiver(t *testing.T) {
	var dropped []string
	listener := &hcrTextAndTagCollector{&dropped, &[]string{}}
	var out strings.Builder
	renderer := newHtmlStreamRenderer(&out, nil)
	foreign := forwardingPolicy{renderer}

	sanitize("<style>a<div>x</div>b</style>",
		hcrScriptAndStyleWithText().ApplyWithListener(foreign, listener, nil))

	if got, want := out.String(), "<style>ab</style>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := strings.Join(dropped, ","), "style:<div>x</div>"; got != want {
		t.Errorf("dropped = %q, want %q", got, want)
	}
}

// TestDroppedTextReachesTheListenerOnlyThroughTheRenderer: the convenience
// method renders with HtmlStreamRenderer, so dropped content reaches the
// listener, as it does through the library's own receiver wrapper around one.
// A sanitizer built on some other receiver has no renderer to hear from and
// reports tags and attributes only.
func TestDroppedTextReachesTheListenerOnlyThroughTheRenderer(t *testing.T) {
	var dropped []string
	var tags []string
	listener := &hcrTextAndTagCollector{&dropped, &tags}
	p := hcrScriptAndStyleWithText()
	html := "<script>x --> y</script><b>z</b>"

	if got, want := p.SanitizeWithListener(html, listener, nil),
		"<script></script>z"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := strings.Join(dropped, ","), "script:x --> y"; got != want {
		t.Errorf("dropped = %q, want %q", got, want)
	}
	if got, want := strings.Join(tags, ","), "b"; got != want {
		t.Errorf("tags = %q, want %q", got, want)
	}

	// Through the library's wrapper, which a postprocessor would extend.
	dropped, tags = nil, nil
	var out strings.Builder
	wrapped := newForwardingReceiver(newHtmlStreamRenderer(&out, nil))
	sanitize(html, p.ApplyWithListener(wrapped, listener, nil))

	if got, want := out.String(), "<script></script>z"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := strings.Join(dropped, ","), "script:x --> y"; got != want {
		t.Errorf("dropped = %q, want %q", got, want)
	}
	if got, want := strings.Join(tags, ","), "b"; got != want {
		t.Errorf("tags = %q, want %q", got, want)
	}

	// Through a receiver of some other kind, which cannot be seen through.
	dropped, tags = nil, nil
	var out2 strings.Builder
	renderer := newHtmlStreamRenderer(&out2, nil)
	foreign := forwardingPolicy{renderer}
	sanitize(html, p.ApplyWithListener(foreign, listener, nil))

	if got, want := out2.String(), "<script></script>z"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if len(dropped) != 0 {
		t.Errorf("dropped = %q, want empty", strings.Join(dropped, ","))
	}
	if got, want := strings.Join(tags, ","), "b"; got != want {
		t.Errorf("tags = %q, want %q", got, want)
	}
}

// TestARenderersNextDocumentDoesNotReportToTheLastReporter: a reporter listens
// to the renderer for one document.  The renderer, reused for another document
// without that reporter, must not go on reporting to it under the old context.
func TestARenderersNextDocumentDoesNotReportToTheLastReporter(t *testing.T) {
	var dropped []string
	listener := &hcrTextAndTagCollector{&dropped, &[]string{}}
	p := hcrScriptAndStyleWithText()
	var out strings.Builder
	renderer := newHtmlStreamRenderer(&out, nil)
	html := "<script>x --> y</script>"

	sanitize(html, p.ApplyWithListener(renderer, listener, nil))
	if got, want := strings.Join(dropped, ","), "script:x --> y"; got != want {
		t.Errorf("dropped = %q, want %q", got, want)
	}

	dropped = nil
	sanitize(html, p.Apply(renderer))
	if got, want := out.String(), "<script></script><script></script>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if len(dropped) != 0 {
		t.Errorf("dropped = %q, want empty", strings.Join(dropped, ","))
	}
}

// TestTagRenamedToAnInvalidNameIsReported: the renderer writes no tag whose
// name is not one HTML allows, which an element policy can produce by renaming
// (#469).  The policy had opened the tag, so the reporter counted it as kept and
// the listener heard nothing.  The attributes the policy rejected on it were its
// own decisions and are still reported, as for a tag skipped for having none.
func TestTagRenamedToAnInvalidNameIsReported(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(elementName string, attrs []string) (string, []string, bool) {
				return "a@b", attrs, true
			}), "b").
		AllowElements("p").
		ToFactory()
	result := hcrSanitizeVerbose(policy, "<p><b onclick=x>hi</b>y</p>")

	if got, want := result.html, "<p>hiy</p>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<b> <b onclick> b.onclick=\"x\" "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestAttributeWithAnInvalidNameIsReported: the renderer leaves an attribute
// whose name is not one HTML allows off the tag it writes.  It is reported with
// the value the author wrote.
func TestAttributeWithAnInvalidNameIsReported(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("b").
		AllowAttributes("x@y", "title").OnElements("b").
		ToFactory()
	result := hcrSanitizeVerbose(policy, "<b x@y=1 title=t>hi</b>")

	if got, want := result.html, "<b title=\"t\">hi</b>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<b x@y> b.x@y=\"1\" "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestAddedAttributeWithAnInvalidNameIsReported: an attribute a policy added is
// reported as the renderer received it.
func TestAddedAttributeWithAnInvalidNameIsReported(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(elementName string, attrs []string) (string, []string, bool) {
				attrs = append(attrs, "x@y", "1")
				return elementName, attrs, true
			}), "b").
		ToFactory()
	result := hcrSanitizeVerbose(policy, "<b>hi</b>")

	if got, want := result.html, "<b>hi</b>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<b x@y> b.x@y=\"1\" "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

// TestTagInsideRenamedLiteralContentElementIsReported: a tag arriving inside
// literal content the renderer is writing is dropped before its attributes are
// judged, which a policy that renames an element into style brings about.
// Reported under the input name.
func TestTagInsideRenamedLiteralContentElementIsReported(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(elementName string, attrs []string) (string, []string, bool) {
				return "style", attrs, true
			}), "div").
		AllowElements("b").
		AllowTextIn("style").
		ToFactory()
	result := hcrSanitizeVerbose(policy,
		"<div>a<b onclick=alert(1)>bold</b>c</div>")

	if got, want := result.html, "<style>aboldc</style>"; got != want {
		t.Errorf("html = %q, want %q", got, want)
	}
	if got, want := result.log, "<b> "; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}
