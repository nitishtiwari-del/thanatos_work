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
// A PARTICULAR PURPOSE ARE DISCLAIMED.  IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

import (
	"fmt"
	"strings"
	"testing"
)

// balancerTest holds the state one test built up: the output buffer and the
// balancer over a renderer that counts the elements it emitted.
type balancerTest struct {
	out          *strings.Builder
	balancer     *tagBalancingHtmlStreamEventReceiver
	emittedOpen  int
	emittedClose int
}

// newBalancerTest builds a balancer over a renderer, counting emitted elements
// like the original's createBalancer.
func newBalancerTest() *balancerTest {
	t := &balancerTest{out: &strings.Builder{}}
	renderer := newHtmlStreamRenderer(t.out, func(x string) {
		panic("Unexpected renderer error: " + x)
	})
	t.balancer = newTagBalancingHtmlStreamEventReceiver(
		&balancerCountingWrapper{sink: renderer, test: t})
	return t
}

// balancerCountingWrapper forwards to the renderer and counts the elements that
// reach it, as the original's HtmlStreamEventReceiverWrapper subclass does.
type balancerCountingWrapper struct {
	sink htmlStreamEventReceiver
	test *balancerTest
}

func (w *balancerCountingWrapper) underlying() htmlStreamEventReceiver { return w.sink }
func (w *balancerCountingWrapper) openDocument()                       { w.sink.openDocument() }
func (w *balancerCountingWrapper) closeDocument()                      { w.sink.closeDocument() }
func (w *balancerCountingWrapper) text(text string)                    { w.sink.text(text) }

func (w *balancerCountingWrapper) openTag(elementName string, attrs []string) {
	w.sink.openTag(elementName, attrs)
	if !isVoidElement(canonicalElementName(elementName)) {
		w.test.emittedOpen++
	}
}

func (w *balancerCountingWrapper) closeTag(elementName string) {
	w.sink.closeTag(elementName)
	w.test.emittedClose++
}

// attrs builds one name and value pair per pair of arguments, as j8().listOf
// spells a flat list.
func attrs(pairs ...string) []string { return pairs }

func TestBalancerTagBalancing(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("html", nil)
	b.balancer.openTag("head", nil)
	b.balancer.openTag("title", nil)
	b.balancer.text("Hello, <<World>>!")
	// TITLE closed with case-sensitively different name.
	b.balancer.closeTag("TITLE")
	b.balancer.closeTag("head")
	b.balancer.openTag("body", nil)
	b.balancer.openTag("p", attrs("id", "p'0"))
	b.balancer.text("Hello,")
	b.balancer.openTag("Br", nil)
	b.balancer.text("<<World>>!")
	// HTML, P, and BODY unclosed, but BR not.
	b.balancer.closeDocument()

	want := "<html><head><title>Hello, &lt;&lt;World&gt;&gt;!</title></head>" +
		"<body><p id=\"p&#39;0\">Hello," +
		"<br />&lt;&lt;World&gt;&gt;!</p></body></html>"
	if got := b.out.String(); got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerTagSoupIronedOut(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("i", nil)
	b.balancer.text("x")
	b.balancer.openTag("b", nil)
	b.balancer.text("y")
	b.balancer.closeTag("i")
	b.balancer.text("z")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<i>x<b>y</b></i><b>z</b>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerListInListDirectly(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("ul", nil)
	b.balancer.openTag("li", nil)
	b.balancer.text("foo")
	b.balancer.closeTag("li")
	b.balancer.openTag("ul", nil)
	b.balancer.openTag("li", nil)
	b.balancer.text("bar")
	b.balancer.closeTag("li")
	b.balancer.closeTag("ul")
	b.balancer.closeTag("ul")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<ul><li>foo</li><li><ul><li>bar</li></ul></li></ul>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerTextContent(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("title", nil)
	b.balancer.text("Hello, World!")
	b.balancer.closeTag("title")
	b.balancer.text("Hello, ")
	b.balancer.openTag("b", nil)
	b.balancer.text("World!")
	b.balancer.closeTag("b")
	b.balancer.openTag("p", nil)
	b.balancer.text("Hello, ")
	b.balancer.openTag("textarea", nil)
	b.balancer.text("World!")
	b.balancer.closeTag("textarea")
	b.balancer.closeTag("p")
	b.balancer.openTag("h1", nil)
	b.balancer.text("Hello")
	b.balancer.openTag("style", attrs("type", "text/css"))
	b.balancer.text("\n.World {\n  color: blue\n}\n")
	b.balancer.closeTag("style")
	b.balancer.closeTag("h1")
	b.balancer.openTag("ul", nil)
	b.balancer.text("\n  ")
	b.balancer.openTag("li", nil)
	b.balancer.text("Hello,")
	b.balancer.closeTag("li")
	b.balancer.text("\n  ")
	b.balancer.text("World!")
	b.balancer.closeDocument()

	want := // Text and only text allowed in title
		"<title>Hello, World!</title>" +
			// Text allowed at top level and in phrasing content
			"Hello, <b>World!</b>" +
			// Text allowed in block elements and in text areas.
			"<p>Hello, <textarea>World!</textarea></p>" +
			"<h1>Hello" +
			// Text allowed in special style tag.
			"<style type=\"text/css\">\n" +
			".World {\n  color: blue\n}\n" +
			"</style></h1>" +
			// Whitespace allowed inside <ul> but non-whitespace text nodes are
			// moved inside <li>.
			"<ul><li>Hello,</li><li>World!</li></ul>"
	if got := b.out.String(); got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerMismatchedHeaders(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("H1", nil)
	b.balancer.text("header")
	b.balancer.closeTag("h1")
	b.balancer.text("body")
	b.balancer.openTag("H2", nil)
	b.balancer.text("sub-header")
	b.balancer.closeTag("h3")
	b.balancer.text("sub-body")
	b.balancer.openTag("h3", nil)
	b.balancer.text("sub-sub-")
	b.balancer.closeTag("hr") // hr is not a header tag so does not close an h3.
	b.balancer.text("header")
	// <h3> is not allowed in h3.
	b.balancer.openTag("h3", nil)
	b.balancer.closeTag("h3")
	b.balancer.text("sub-sub-body")
	b.balancer.closeTag("H4")
	b.balancer.closeTag("h2")
	b.balancer.closeDocument()

	if got, want := b.out.String(),
		"<h1>header</h1>body"+
			"<h2>sub-header</h2>sub-body"+
			"<h3>sub-sub-header</h3><h3></h3>sub-sub-body"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerListNesting(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("ul", nil)
	b.balancer.openTag("li", nil)
	b.balancer.openTag("ul", nil)
	b.balancer.openTag("li", nil)
	b.balancer.text("foo")
	b.balancer.closeTag("li")
	// Does not closes the second <ul> since only </ol> and </ul> can close a
	// <ul> based on the "has an element in list scope test" used by the HTML5
	// tree building algo.
	b.balancer.closeTag("li")
	// This would append inside a list, not an item.  We insert an <li>.
	b.balancer.openTag("ul", nil)
	b.balancer.openTag("li", nil)
	b.balancer.text("bar")
	b.balancer.closeDocument()

	if got, want := b.out.String(),
		"<ul><li><ul><li>foo</li><li><ul><li>bar</li></ul></li></ul></li></ul>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerTableNesting(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("table", nil)
	b.balancer.openTag("tbody", nil)
	b.balancer.openTag("tr", nil)
	b.balancer.openTag("td", nil)
	b.balancer.text("foo")
	b.balancer.closeTag("td")
	// Chrome does not insert a td to contain this mis-nested table.
	// Instead, it ends one table and starts another.
	b.balancer.openTag("table", nil)
	b.balancer.openTag("tbody", nil)
	b.balancer.openTag("tr", nil)
	b.balancer.openTag("th", nil)
	b.balancer.text("bar")
	b.balancer.closeTag("table")
	b.balancer.closeTag("table")
	b.balancer.closeDocument()

	want := "<table><tbody><tr><td>foo</td></tr></tbody></table>" +
		"<table><tbody><tr><th>bar</th></tr></tbody></table>"
	if got := b.out.String(); got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

// TestBalancerContentPushedOutOfATableIsClosedWhenTheTableResumes checks that a
// browser puts content that cannot go inside a table in front of the table and
// keeps the table open, so that the next row pops the content and carries on in
// the same table (#342).  The output cannot put anything in front of a tag
// already written, so the table is closed there and written again for the row;
// the content is closed when the row comes, where it used to stay open and
// swallow the row and everything after.
func TestBalancerContentPushedOutOfATableIsClosedWhenTheTableResumes(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("table", nil)
	b.balancer.openTag("div", nil)
	b.balancer.text("x")
	b.balancer.openTag("tr", nil)
	b.balancer.openTag("td", nil)
	b.balancer.text("y")
	b.balancer.closeTag("td")
	b.balancer.closeTag("tr")
	b.balancer.closeTag("div") // Ignored: no div in table scope.
	b.balancer.closeTag("table")
	b.balancer.text("tail")
	b.balancer.closeDocument()

	want := "<table></table><div>x</div>" +
		"<table><tbody><tr><td>y</td></tr></tbody></table>tail"
	if got := b.out.String(); got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

// TestBalancerPushedOutRowAndRowGroupReturnWithTheTable checks that the row
// group and row the content was pushed out of return as well.
func TestBalancerPushedOutRowAndRowGroupReturnWithTheTable(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("table", nil)
	b.balancer.openTag("tbody", nil)
	b.balancer.openTag("tr", nil)
	b.balancer.openTag("td", nil)
	b.balancer.text("a")
	b.balancer.closeTag("td")
	b.balancer.openTag("div", nil)
	b.balancer.text("x")
	b.balancer.openTag("td", nil)
	b.balancer.text("b")
	b.balancer.closeTag("td")
	b.balancer.closeTag("tr")
	b.balancer.closeTag("table")
	b.balancer.closeDocument()

	want := "<table><tbody><tr><td>a</td></tr></tbody></table><div>x</div>" +
		"<table><tbody><tr><td>b</td></tr></tbody></table>"
	if got := b.out.String(); got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

// TestBalancerPushedOutTableEndsWithItsEndTag checks that the table's own end
// tag ends the content pushed out of it.
func TestBalancerPushedOutTableEndsWithItsEndTag(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("table", nil)
	b.balancer.openTag("div", nil)
	b.balancer.text("x")
	b.balancer.closeTag("table")
	b.balancer.text("tail")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<table></table><div>x</div>tail"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

// TestBalancerPushedOutTableCountsTowardTheNestingLimit checks that a pushed-out
// table is closed in the output but still counts toward the nesting limit,
// which is a conservative reading of the limit.
func TestBalancerPushedOutTableCountsTowardTheNestingLimit(t *testing.T) {
	b := newBalancerTest()
	b.balancer.setNestingLimit(3)
	b.balancer.openDocument()
	b.balancer.openTag("table", nil)
	b.balancer.openTag("div", nil)
	b.balancer.openTag("p", nil)
	b.balancer.openTag("span", nil) // Past the limit.
	b.balancer.text("x")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<table></table><div><p>x</p></div>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

// TestBalancerListItemSiblingAtNestingLimitKeepsNestedListStable checks that a
// sibling item keeps enough physical budget for its nested list item.
func TestBalancerListItemSiblingAtNestingLimitKeepsNestedListStable(t *testing.T) {
	got := renderBalancedEvents(t, 7, "form", "label", "li", "span", "li", "tbody", "ol", "#x")
	want := "<form><label><ul><li><span></span></li><li><table><tbody>" +
		"</tbody></table><ol><li>x</li></ol></li></ul></label></form>"
	if got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

// TestBalancerDeferredFormattingKeepsDynamicNestingDepth checks that unemitted
// queued formatting retains the depth of a later limit change.
func TestBalancerDeferredFormattingKeepsDynamicNestingDepth(t *testing.T) {
	b := newBalancerTest()
	b.balancer.setNestingLimit(5)
	b.balancer.openDocument()
	b.balancer.openTag("table", nil)
	b.balancer.openTag("form", nil)
	b.balancer.openTag("b", nil)
	b.balancer.setNestingLimit(5)
	b.balancer.openTag("pre", nil)
	b.balancer.openTag("s", nil)
	b.balancer.openTag("col", nil)
	b.balancer.setNestingLimit(2)
	b.balancer.openTag("ul", nil)
	b.balancer.openTag("br", nil)
	b.balancer.text("x")
	b.balancer.setNestingLimit(8)
	b.balancer.openTag("ul", nil)
	b.balancer.openTag("noscript", nil)
	b.balancer.text("x")
	assertPanicsWithMessage(t, func() { b.balancer.setNestingLimit(5) },
		"Cannot set the nesting limit to 5: elements are already open 7 deep")
	b.balancer.closeDocument()
	if b.emittedOpen != b.emittedClose {
		t.Errorf("emitted %d open elements but %d close", b.emittedOpen, b.emittedClose)
	}
}

// TestBalancerPushedOutTableImpliedElementsRespectSmallNestingLimits checks
// that implied table structure never opens past a small nesting limit.
func TestBalancerPushedOutTableImpliedElementsRespectSmallNestingLimits(t *testing.T) {
	expected := []string{
		"xytail",
		"<table></table>x<table></table>ytail",
		"<table></table><div>x</div>" +
			"<table><tbody></tbody></table>ytail",
		"<table></table><div>x</div>" +
			"<table><tbody><tr></tr></tbody></table>ytail",
	}
	for limit := 0; limit < len(expected); limit++ {
		var out strings.Builder
		limited := newTagBalancingHtmlStreamEventReceiver(
			newHtmlStreamRenderer(&out, func(x string) {
				t.Fatalf("Unexpected renderer error: %s", x)
			}))
		limited.setNestingLimit(limit)
		limited.openDocument()
		limited.openTag("table", nil)
		limited.openTag("div", nil)
		limited.text("x")
		limited.openTag("tr", nil)
		limited.openTag("td", nil)
		limited.text("y")
		limited.closeTag("td")
		limited.closeTag("tr")
		limited.closeTag("table")
		limited.text("tail")
		limited.closeDocument()
		if got := out.String(); got != expected[limit] {
			t.Errorf("limit %d: balancing = %q, want %q", limit, got, expected[limit])
		}
	}
}

// TestBalancerTableFormRespectsSmallNestingLimits checks that an empty
// table-mode form does not consume nesting depth.
func TestBalancerTableFormRespectsSmallNestingLimits(t *testing.T) {
	expected := []string{
		"xy",
		"<table></table>x<table></table>y",
		"<table><form></form></table>x<table><tbody></tbody></table>y",
		"<table><form></form></table>x" +
			"<table><tbody><tr></tr></tbody></table>y",
		"<table><form></form></table>x" +
			"<table><tbody><tr><td>y</td></tr></tbody></table>",
	}
	for limit := 0; limit < len(expected); limit++ {
		var out strings.Builder
		limited := newTagBalancingHtmlStreamEventReceiver(
			newHtmlStreamRenderer(&out, func(x string) {
				t.Fatalf("Unexpected renderer error: %s", x)
			}))
		limited.setNestingLimit(limit)
		limited.openDocument()
		limited.openTag("table", nil)
		limited.openTag("form", nil)
		limited.text("x")
		limited.openTag("tr", nil)
		limited.openTag("td", nil)
		limited.text("y")
		limited.closeDocument()
		if got := out.String(); got != expected[limit] {
			t.Errorf("limit %d: balancing = %q, want %q", limit, got, expected[limit])
		}
	}
}

// TestBalancerFormPointerResetPairRespectsTheNestingLimit checks that the
// form-pointer reset pair also stays within the nesting limit.
func TestBalancerFormPointerResetPairRespectsTheNestingLimit(t *testing.T) {
	if got, want := renderBalancedEvents(t, 3, "form", "table", "tbody", "/form"),
		"<form><table><tbody></tbody></table></form>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}

	factory := NewHtmlPolicyBuilder().
		AllowElements("form", "table", "tbody").
		AllowTextIn("form", "table", "tbody").
		AllowWithoutAttributes("form", "table", "tbody").
		ToFactory()
	var output strings.Builder
	strict := newStrictRenderer(t, &output)
	limited := newTagBalancingHtmlStreamEventReceiver(factory.Apply(strict))
	limited.setNestingLimit(3)
	limited.openDocument()
	limited.openTag("form", nil)
	limited.openTag("table", nil)
	limited.openTag("tbody", nil)
	limited.closeTag("form")
	limited.closeDocument()

	if got, want := output.String(), "<form><table><tbody></tbody></table></form>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if strict.opens != strict.closes {
		t.Errorf("%d open tags but %d close", strict.opens, strict.closes)
	}
	if strict.maxDepth != 3 {
		t.Errorf("max depth %d, want 3", strict.maxDepth)
	}
}

// TestBalancerDeferredFormRetirementKeepsRawEventsBalanced checks that retiring
// a stale form closes every emitted descendant at a small limit.
func TestBalancerDeferredFormRetirementKeepsRawEventsBalanced(t *testing.T) {
	b := newBalancerTest()
	b.balancer.setNestingLimit(3)
	b.balancer.openDocument()
	b.balancer.openTag("form", nil)
	b.balancer.openTag("table", nil)
	b.balancer.openTag("form", nil)
	b.balancer.text("x")
	b.balancer.closeTag("form")
	b.balancer.openTag("tr", nil)
	b.balancer.openTag("td", nil)
	b.balancer.text("y")
	b.balancer.closeTag("td")
	b.balancer.closeTag("tr")
	b.balancer.closeTag("table")
	b.balancer.openTag("div", nil)
	b.balancer.openTag("form", nil)
	b.balancer.text("z")
	b.balancer.closeTag("form")
	b.balancer.closeTag("div")
	b.balancer.closeTag("form")
	b.balancer.closeDocument()

	want := "<form><table></table>x<table><tbody></tbody></table>y" +
		"<div></div></form><form>z</form>"
	if got := b.out.String(); got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if b.emittedOpen != b.emittedClose {
		t.Errorf("emitted %d open elements but %d close", b.emittedOpen, b.emittedClose)
	}
}

func TestBalancerNestingLimits(t *testing.T) {
	// Some browsers can be DoSed by deeply nested structures.
	// See Issue 3, "Deeply nested elements crash FF 8, Chrome 11"
	// @ https://github.com/OWASP/java-html-sanitizer/issues/3

	b := newBalancerTest()
	b.balancer.setNestingLimit(10)
	b.balancer.openDocument()
	for i := 0; i < 20000; i++ {
		b.balancer.openTag("div", nil)
	}
	b.balancer.openTag("hr", nil)
	b.balancer.closeDocument()
	want := "<div><div><div><div><div><div><div><div><div><div>" +
		"</div></div></div></div></div></div></div></div></div></div>"
	if got := b.out.String(); got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if b.emittedOpen != b.emittedClose {
		t.Errorf("emitted %d open elements but %d close", b.emittedOpen, b.emittedClose)
	}
}

// TestBalancerExplicitCloseAtNestingLimit checks that an explicit end tag
// closes an element written at the nesting limit.
func TestBalancerExplicitCloseAtNestingLimit(t *testing.T) {
	b := newBalancerTest()
	b.balancer.setNestingLimit(3)
	b.balancer.openDocument()
	b.balancer.openTag("div", nil)
	b.balancer.openTag("div", nil)
	b.balancer.openTag("span", nil)
	b.balancer.text("x")
	b.balancer.closeTag("span")
	b.balancer.openTag("p", nil)
	b.balancer.text("y")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<div><div><span>x</span><p>y</p></div></div>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if b.emittedOpen != b.emittedClose {
		t.Errorf("emitted %d open elements but %d close", b.emittedOpen, b.emittedClose)
	}
}

// TestBalancerImplicitCloseAtNestingLimit checks that a sibling implicitly
// closes an incompatible element at the limit.
func TestBalancerImplicitCloseAtNestingLimit(t *testing.T) {
	b := newBalancerTest()
	b.balancer.setNestingLimit(3)
	b.balancer.openDocument()
	b.balancer.openTag("div", nil)
	b.balancer.openTag("div", nil)
	b.balancer.openTag("textarea", nil)
	b.balancer.text("x")
	b.balancer.openTag("p", nil)
	b.balancer.text("y")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<div><div><textarea>x</textarea><p>y</p></div></div>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if b.emittedOpen != b.emittedClose {
		t.Errorf("emitted %d open elements but %d close", b.emittedOpen, b.emittedClose)
	}
}

// TestBalancerAncestorCloseAtNestingLimit checks that closing an ancestor also
// closes descendants written at the limit.
func TestBalancerAncestorCloseAtNestingLimit(t *testing.T) {
	b := newBalancerTest()
	b.balancer.setNestingLimit(3)
	b.balancer.openDocument()
	b.balancer.openTag("div", nil)
	b.balancer.openTag("div", nil)
	b.balancer.openTag("span", nil)
	b.balancer.text("x")
	b.balancer.closeTag("div")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<div><div><span>x</span></div></div>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if b.emittedOpen != b.emittedClose {
		t.Errorf("emitted %d open elements but %d close", b.emittedOpen, b.emittedClose)
	}
}

// TestBalancerRaisedLimitDoesNotCloseUnemittedResumedElement checks that raising
// the limit must not close a resumed element that was not written.
func TestBalancerRaisedLimitDoesNotCloseUnemittedResumedElement(t *testing.T) {
	b := newBalancerTest()
	b.balancer.setNestingLimit(3)
	b.balancer.openDocument()
	b.balancer.openTag("table", nil)
	b.balancer.openTag("caption", nil)
	b.balancer.openTag("strong", nil)
	b.balancer.closeTag("caption")
	b.balancer.text("x")
	b.balancer.openTag("strong", nil)
	b.balancer.openTag("caption", nil)
	b.balancer.closeTag("caption")
	b.balancer.openTag("strong", nil)
	b.balancer.openTag("span", nil)
	b.balancer.setNestingLimit(4)
	b.balancer.closeTag("table")
	b.balancer.closeDocument()

	want := "<table><caption><strong></strong></caption></table>" +
		"x<strong></strong><table><caption></caption></table>" +
		"<strong><strong></strong></strong>"
	if got := b.out.String(); got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if b.emittedOpen != b.emittedClose {
		t.Errorf("emitted %d open elements but %d close", b.emittedOpen, b.emittedClose)
	}
}

func TestBalancerTablesGuarded(t *testing.T) {
	// Derived from issue 12.
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("html", nil)
	b.balancer.openTag("head", nil)
	b.balancer.openTag("meta", nil)
	b.balancer.closeTag("head")
	b.balancer.openTag("body", nil)
	b.balancer.openTag("p", nil)
	b.balancer.text("Hi")
	b.balancer.closeTag("p")
	b.balancer.openTag("p", nil)
	b.balancer.text("How are you")
	b.balancer.closeTag("p")
	b.balancer.text("\n")
	b.balancer.openTag("ul", nil)
	b.balancer.openTag("li", nil)
	b.balancer.openTag("table", nil)
	b.balancer.openTag("tbody", nil)
	b.balancer.openTag("tr", nil)
	for i := 0; i < 2; i++ {
		b.balancer.openTag("td", nil)
		b.balancer.openTag("b", nil)
		b.balancer.openTag("font", nil)
		b.balancer.openTag("font", nil)
		b.balancer.openTag("p", nil)
		b.balancer.text("Cell")
		b.balancer.closeTag("p")
		b.balancer.closeTag("font")
		b.balancer.closeTag("font")
		b.balancer.closeTag("li")
		b.balancer.text("\n")
		b.balancer.closeTag("td")
	}
	b.balancer.closeTag("tr")
	b.balancer.closeTag("tbody")
	b.balancer.closeTag("table")
	b.balancer.closeTag("ul")
	b.balancer.text("\n")
	b.balancer.openTag("p", nil)
	b.balancer.text("x")
	b.balancer.closeTag("p")
	b.balancer.closeTag("body")
	b.balancer.closeTag("html")
	b.balancer.closeDocument()

	want := "<html><head><meta /></head><body><p>Hi</p><p>How are you</p>\n" +
		"<ul><li><table><tbody><tr>" +
		"<td><b><font><font><p>Cell</p></font></font>\n" +
		"</b></td>" +
		// The close </li> tag does not close the whole table.
		"<td><b><b><font><font><p>Cell</p></font></font>\n" +
		"</b></b></td>" +
		"</tr></tbody></table></li></ul>\n" +
		"<b><b><p>x</p></b></b></body></html>"
	if got := b.out.String(); got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerIsInterElementWhitespace(t *testing.T) {
	for _, s := range []string{"", " ", "\t", "\n", " \n", "\r\n", "\r", " \t "} {
		if !isInterElementWhitespace(s) {
			t.Errorf("isInterElementWhitespace(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"foo", " foo ", "\u00a0", "\x00"} {
		if isInterElementWhitespace(s) {
			t.Errorf("isInterElementWhitespace(%q) = true, want false", s)
		}
	}
}

func TestBalancerAnchorTransparentToBlock(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("div", nil)
	b.balancer.openTag("a", attrs("href", ""))
	b.balancer.openTag("div", nil)
	b.balancer.text("...")
	b.balancer.closeTag("div")
	b.balancer.closeTag("a")
	b.balancer.closeTag("div")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<div><a href=\"\"><div>...</div></a></div>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerAnchorTransparentToSpans(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("span", nil)
	b.balancer.openTag("a", attrs("href", ""))
	b.balancer.openTag("span", nil)
	b.balancer.text("...")
	b.balancer.closeTag("span")
	b.balancer.closeTag("a")
	b.balancer.closeTag("span")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<span><a href=\"\"><span>...</span></a></span>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerAnchorWithInlineInBlock(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("div", nil)
	b.balancer.openTag("a", attrs("href", ""))
	b.balancer.openTag("span", nil)
	b.balancer.text("...")
	b.balancer.closeTag("span")
	b.balancer.closeTag("a")
	b.balancer.closeTag("div")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<div><a href=\"\"><span>...</span></a></div>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerDirectlyNestedAnchor(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("span", nil)
	b.balancer.openTag("a", attrs("href", ""))
	b.balancer.openTag("a", attrs("href", ""))
	b.balancer.text("...")
	b.balancer.closeTag("a")
	b.balancer.closeTag("a")
	b.balancer.closeTag("span")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<span><a href=\"\"></a><a href=\"\">...</a></span>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerAnchorClosedWhenBlockInInline(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("span", nil)
	b.balancer.openTag("a", attrs("href", ""))
	b.balancer.openTag("div", nil)
	b.balancer.text("...")
	b.balancer.closeTag("div")
	b.balancer.closeTag("a")
	b.balancer.closeTag("span")
	b.balancer.closeDocument()

	// According to the spec, div is not nestable within span, but
	// browsers allow it.
	if got, want := b.out.String(), "<span><a href=\"\"><div>...</div></a></span>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerAnchorInAnchorIndirectly(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("div", nil)
	b.balancer.openTag("a", attrs("href", ""))
	b.balancer.openTag("div", nil)
	b.balancer.openTag("a", attrs("href", ""))
	b.balancer.text("...")
	b.balancer.closeTag("a")
	b.balancer.closeTag("div")
	b.balancer.closeTag("a")
	b.balancer.closeTag("div")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<div><a href=\"\"><div></div></a><a href=\"\">...</a></div>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerInteractiveInAnchorIndirectly(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("div", nil)
	b.balancer.openTag("a", attrs("href", ""))
	b.balancer.openTag("div", nil)
	b.balancer.openTag("video", nil)
	b.balancer.closeTag("video")
	b.balancer.closeTag("div")
	b.balancer.closeTag("a")
	b.balancer.closeTag("div")
	b.balancer.closeDocument()
	if got, want := b.out.String(), "<div><a href=\"\"><div><video></video></div></a></div>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerAnchorWithBlockAtTopLevel(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("a", attrs("href", ""))
	b.balancer.openTag("div", nil)
	b.balancer.text("...")
	b.balancer.closeTag("div")
	b.balancer.closeTag("a")
	b.balancer.closeDocument()
	if got, want := b.out.String(), "<a href=\"\"><div>...</div></a>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerResumedElementsAllowedWhereResumed(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("a", nil)
	b.balancer.openTag("b", nil)
	b.balancer.text("foo")
	b.balancer.openTag("i", nil)
	b.balancer.openTag("a", nil)
	b.balancer.text("bar")
	b.balancer.closeTag("a")
	b.balancer.closeTag("i")
	b.balancer.closeTag("b")
	b.balancer.closeTag("a")
	b.balancer.closeDocument()
	if got, want := b.out.String(), "<a><b>foo<i></i></b></a><b><i><a>bar</a></i></b>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

// TestBalancerTemplateKeepsItsChildren checks that <template> used to be tabled
// as unable to contain anything, so its children were hoisted out to be its
// siblings (#113).
func TestBalancerTemplateKeepsItsChildren(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("template", attrs("id", "t"))
	b.balancer.openTag("b", nil)
	b.balancer.openTag("a", attrs("href", "https://example.com/"))
	b.balancer.text("link")
	b.balancer.closeTag("a")
	b.balancer.closeTag("b")
	b.balancer.closeTag("template")
	b.balancer.closeDocument()
	want := "<template id=\"t\"><b><a href=\"https://example.com/\">link</a></b>" +
		"</template>"
	if got := b.out.String(); got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerTemplateHoldsTextAndNestedTemplates(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("template", nil)
	b.balancer.text("outer ")
	b.balancer.openTag("template", nil)
	b.balancer.text("inner")
	b.balancer.closeTag("template")
	b.balancer.closeTag("template")
	b.balancer.closeDocument()
	if got, want := b.out.String(), "<template>outer <template>inner</template></template>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerUnclosedTemplateClosesAtEndOfDocument(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("template", nil)
	b.balancer.openTag("b", nil)
	b.balancer.text("x")
	b.balancer.closeDocument()
	if got, want := b.out.String(), "<template><b>x</b></template>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

// TestBalancerTablePartsInsideTemplateStayInsideIt checks that a browser leaves
// table parts bare in template.content.  Here they stay inside the template,
// but get the implied <table><tbody> they get anywhere else: the balancer never
// emits a row or cell without a table on the stack, since it cannot know what
// the output is embedded in.
func TestBalancerTablePartsInsideTemplateStayInsideIt(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("div", nil)
	b.balancer.openTag("template", nil)
	b.balancer.openTag("tr", nil)
	b.balancer.openTag("td", nil)
	b.balancer.text("x")
	b.balancer.closeTag("td")
	b.balancer.closeTag("tr")
	b.balancer.closeTag("template")
	b.balancer.closeTag("div")
	b.balancer.closeDocument()
	want := "<div><template><table><tbody><tr><td>x</td></tr></tbody></table>" +
		"</template></div>"
	if got := b.out.String(); got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

func TestBalancerMenuItemNesting(t *testing.T) {
	// issue 96
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("div", nil)
	b.balancer.openTag("menu", nil)
	b.balancer.openTag("menuitem", nil)
	b.balancer.closeTag("menuitem")
	b.balancer.openTag("menuitem", nil)
	b.balancer.closeTag("menuitem")
	b.balancer.closeTag("menu")
	b.balancer.closeTag("div")
	if got, want := b.out.String(),
		"<div><menu><menuitem></menuitem><menuitem></menuitem></menu></div>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

// TestBalancerLinkInsideCellInsideLinkStaysNested checks that a browser clears
// its list of active formatting elements to a marker on entering a table cell,
// so an a opened inside the cell does not end an a open outside the table
// (#333).  The balancer used to close back to any open a, taking the cell, row
// and table with it.
func TestBalancerLinkInsideCellInsideLinkStaysNested(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("a", attrs("href", "u"))
	b.balancer.openTag("table", nil)
	b.balancer.openTag("tr", nil)
	b.balancer.openTag("td", nil)
	b.balancer.openTag("a", attrs("href", "v"))
	b.balancer.text("1")
	b.balancer.closeTag("a")
	b.balancer.closeTag("td")
	b.balancer.closeTag("tr")
	b.balancer.closeTag("table")
	b.balancer.closeTag("a")
	b.balancer.closeDocument()

	want := "<a href=\"u\"><table><tbody><tr><td><a href=\"v\">1</a></td></tr>" +
		"</tbody></table></a>"
	if got := b.out.String(); got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

// TestBalancerLinkInsideFormattingMarkerInsideLinkStaysNested checks that the
// other elements a browser puts a marker on entering do the same.
func TestBalancerLinkInsideFormattingMarkerInsideLinkStaysNested(t *testing.T) {
	for _, marker := range []string{"applet", "marquee", "object", "template"} {
		b := newBalancerTest()
		b.balancer.openDocument()
		b.balancer.openTag("a", attrs("href", "u"))
		b.balancer.openTag(marker, nil)
		b.balancer.openTag("a", attrs("href", "v"))
		b.balancer.text("x")
		b.balancer.closeTag("a")
		b.balancer.closeTag(marker)
		b.balancer.closeTag("a")
		b.balancer.closeDocument()

		want := "<a href=\"u\"><" + marker + "><a href=\"v\">x</a></" + marker + "></a>"
		if got := b.out.String(); got != want {
			t.Errorf("%s: balancing = %q, want %q", marker, got, want)
		}
	}
}

// TestBalancerLinkInsideLinkStillEndsIt checks that with no marker between
// them, a second a still ends the first.
func TestBalancerLinkInsideLinkStillEndsIt(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("a", attrs("href", "u"))
	b.balancer.text("x")
	b.balancer.openTag("a", attrs("href", "v"))
	b.balancer.text("y")
	b.balancer.closeTag("a")
	b.balancer.text("z")
	b.balancer.closeTag("a")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<a href=\"u\">x</a><a href=\"v\">y</a>z"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

// TestBalancerTableContextChangesHaveBalancedReceiverEvents checks that
// table-context returns emit a properly nested stream of receiver events.
func TestBalancerTableContextChangesHaveBalancedReceiverEvents(t *testing.T) {
	for _, c := range []struct {
		events []string
		want   string
	}{
		{[]string{"table", "tr", "td", "div", "#x", "tr", "td", "#y", "/table", "#z"},
			"<table><tbody><tr><td><div>x</div></td></tr>" +
				"<tr><td>y</td></tr></tbody></table>z"},
		{[]string{"div", "p", "#x", "tr", "td", "#y"},
			"<div><p>x</p><table><tbody><tr><td>y</td></tr></tbody></table></div>"},
		{[]string{"table", "col", "tr", "td", "#y"},
			"<table><colgroup><col /></colgroup><tbody><tr><td>y</td></tr>" +
				"</tbody></table>"},
		{[]string{"template", "tr", "td", "b", "#y", "/template", "#z"},
			"<template><table><tbody><tr><td><b>y</b></td></tr></tbody></table>" +
				"</template>z"},
	} {
		if got := renderBalancedEvents(t, 20, c.events...); got != c.want {
			t.Errorf("events %v: balancing = %q, want %q", c.events, got, c.want)
		}
	}
}

// TestBalancerTableContextReturnsRespectSmallNestingLimits checks that the
// return walk closes every emitted element, including at the limit.
func TestBalancerTableContextReturnsRespectSmallNestingLimits(t *testing.T) {
	expected := []string{
		"xy",
		"<table></table>x<table></table>y",
		"<table><tbody></tbody></table>x<table><tbody></tbody></table>y",
		"<table><tbody><tr></tr></tbody></table>x" +
			"<table><tbody><tr></tr></tbody></table>y",
		"<table><tbody><tr><td>x</td></tr><tr><td>y</td></tr></tbody></table>",
		"<table><tbody><tr><td><div>x</div></td></tr>" +
			"<tr><td>y</td></tr></tbody></table>",
	}
	for limit := 0; limit < len(expected); limit++ {
		got := renderBalancedEvents(t, limit, "table", "tr", "td", "div", "#x", "tr", "td", "#y")
		if got != expected[limit] {
			t.Errorf("limit %d: balancing = %q, want %q", limit, got, expected[limit])
		}
	}
}

// TestBalancerUnrecognizedElementsAreBalancedForPlainReceiver checks that
// elements outside the containment metadata are forwarded as written, so their
// end tags are balanced against what was forwarded: everything opened inside one
// closes first, a stray end tag closes nothing, and whatever is still open ends
// with the document.
func TestBalancerUnrecognizedElementsAreBalancedForPlainReceiver(t *testing.T) {
	for _, c := range []struct {
		events []string
		want   string
	}{
		{[]string{"foo", "b", "#x", "/foo", "#y"}, "<foo><b>x</b></foo><b>y</b>"},
		{[]string{"/foo", "b", "#x"}, "<b>x</b>"},
		{[]string{"foo", "bar", "#x"}, "<foo><bar>x</bar></foo>"},
		{[]string{"foo", "foo", "foo", "#x", "/foo", "/foo", "/foo"},
			"<foo><foo><foo>x</foo></foo></foo>"},
		// A table part clears a browser's stack back to the table context.  The
		// balancer does not foster-parent the unrecognized element out of the
		// table, so it is written inside the table rather than in front of it.
		{[]string{"table", "foo", "tr", "td", "#x"},
			"<table><foo></foo><tbody><tr><td>x</td></tr></tbody></table>"},
		// Formatting closed with an integration point is not resumed while
		// content is inserted under SVG rules.
		{[]string{"svg", "desc", "b", "#x", "/desc", "#y", "/svg", "#w"},
			"<svg><desc><b>x</b></desc>y</svg><b>w</b>"},
		// A void breakout element adds no empty formatting element in front of
		// it; the text after it, now in HTML content, resumes the formatting.
		{[]string{"svg", "desc", "b", "#x", "/desc", "hr", "#y", "/svg"},
			"<svg><desc><b>x</b></desc><hr /><b>y</b></svg>"},
	} {
		if got := renderBalancedEvents(t, 256, c.events...); got != c.want {
			t.Errorf("events %v: balancing = %q, want %q", c.events, got, c.want)
		}
	}
}

// TestBalancerForeignEndTagClosesPoppedEntriesForPlainReceiver checks that a
// foreign end tag closes the entries it pops before it is forwarded.
func TestBalancerForeignEndTagClosesPoppedEntriesForPlainReceiver(t *testing.T) {
	for _, c := range []struct {
		events []string
		want   string
	}{
		{[]string{"svg", "noscript", "/svg", "#x"}, "<svg><noscript></noscript></svg>x"},
		{[]string{"svg", "noscript", "noscript", "/svg"},
			"<svg><noscript><noscript></noscript></noscript></svg>"},
		// The inner end tag closes only the inner element.
		{[]string{"svg", "noscript", "noscript", "/noscript", "path", "/path", "/svg"},
			"<svg><noscript><noscript></noscript><path></path></noscript></svg>"},
	} {
		if got := renderBalancedEvents(t, 256, c.events...); got != c.want {
			t.Errorf("events %v: balancing = %q, want %q", c.events, got, c.want)
		}
	}
}

// TestBalancerForwardedElementsCountTowardTheNestingLimit checks that with no
// policy to report what it emitted, every element forwarded without a stack
// entry reaches the receiver below and nests there, so it counts toward the
// nesting limit like any other open element.  Otherwise the limit is not a
// bound at all for unrecognized names.
func TestBalancerForwardedElementsCountTowardTheNestingLimit(t *testing.T) {
	for _, c := range []struct {
		limit  int
		events []string
		want   string
	}{
		{2, []string{"foo", "foo", "foo", "#x", "b", "#y"}, "<foo><foo>xy</foo></foo>"},
		{1, []string{"svg", "path", "#x", "/path", "/svg"}, "<svg>x</svg>"},
		// Closing a forwarded element frees its depth again.
		{1, []string{"foo", "bar", "/foo", "bar"}, "<foo></foo><bar></bar>"},
	} {
		if got := renderBalancedEvents(t, c.limit, c.events...); got != c.want {
			t.Errorf("limit %d events %v: balancing = %q, want %q",
				c.limit, c.events, got, c.want)
		}
	}
}

// TestBalancerDroppedForeignRootEndTagIsNotForwardedAfterLimitIncreases checks
// that a root dropped at the limit owns nothing below for its end tag to close.
func TestBalancerDroppedForeignRootEndTagIsNotForwardedAfterLimitIncreases(t *testing.T) {
	var output strings.Builder
	strict := newStrictRenderer(t, &output)
	limited := newTagBalancingHtmlStreamEventReceiver(strict)
	limited.setNestingLimit(0)
	limited.openDocument()
	limited.openTag("svg", nil)
	limited.setNestingLimit(2)
	limited.openTag("noscript", nil)
	limited.closeTag("svg")
	limited.openTag("path", nil)
	limited.closeTag("path")
	limited.closeDocument()

	if got, want := output.String(), "<noscript></noscript><path></path>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if strict.opens != strict.closes {
		t.Errorf("%d open tags but %d close", strict.opens, strict.closes)
	}

	factory := NewHtmlPolicyBuilder().
		AllowElements("svg", "path", "select").
		AllowElementsWithPolicy(RenameElementPolicy("select"), "noscript").
		AllowWithoutAttributes("svg", "path", "select", "noscript").
		ToFactory()
	if got, want := renderPolicyEvents(t, factory, "@0", "svg", "@2", "noscript", "/svg", "path", "/path"),
		"<select></select><path></path>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

// TestBalancerDroppedForeignElementDoesNotAliasOlderElementAtNestingLimit
// checks that a node dropped at the limit cannot alias an older node with its
// name.
func TestBalancerDroppedForeignElementDoesNotAliasOlderElementAtNestingLimit(t *testing.T) {
	renamed := NewHtmlPolicyBuilder().
		AllowElements("svg", "g", "path", "select").
		AllowElementsWithPolicy(RenameElementPolicy("select"), "noscript").
		AllowWithoutAttributes("svg", "g", "path", "select", "noscript").
		ToFactory()
	if got, want := renderPolicyEvents(t, renamed,
		"@3", "svg", "noscript", "g", "noscript", "/g",
		"/noscript", "path", "/path", "/svg"),
		"<svg><select><g></g></select><path></path></svg>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}

	// Without a rename, the limit drops the inner noscript.  Its end tag must
	// leave the outer one open for the path once the limit allows it.
	keep := NewHtmlPolicyBuilder().
		AllowElements("svg", "noscript", "path").
		AllowWithoutAttributes("svg", "noscript", "path").
		ToFactory()
	if got, want := renderPolicyEvents(t, keep,
		"@2", "svg", "noscript", "noscript", "/noscript", "@3",
		"path", "/path", "/svg"),
		"<svg><noscript><path></path></noscript></svg>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if got, want := renderPolicyEvents(t, keep,
		"@3", "svg", "noscript", "noscript", "/noscript", "path",
		"/path", "/svg"),
		"<svg><noscript><noscript></noscript><path></path></noscript></svg>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
}

// TestBalancerNestingLimitCannotBeSetBelowTheOpenDepth checks that the limit
// cannot be set below what is open.  With no policy below to count its own
// output, the elements outside the containment metadata that were forwarded
// count too, since each nests the output.
func TestBalancerNestingLimitCannotBeSetBelowTheOpenDepth(t *testing.T) {
	b := newBalancerTest()
	b.balancer.openDocument()
	b.balancer.openTag("foo", nil)
	b.balancer.openTag("div", nil)
	assertPanicsWithMessage(t, func() { b.balancer.setNestingLimit(1) },
		"Cannot set the nesting limit to 1: elements are already open 2 deep")
	b.balancer.setNestingLimit(2)
	b.balancer.openTag("p", nil)
	b.balancer.text("x")
	b.balancer.closeDocument()

	if got, want := b.out.String(), "<foo><div>x</div></foo>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if b.emittedOpen != b.emittedClose {
		t.Errorf("emitted %d open elements but %d close", b.emittedOpen, b.emittedClose)
	}
}

// TestBalancerDroppedTagsAreReportedUnderTheCanonicalName checks that a
// pre-processor can hand the balancer a name in a case the lexer would not.
// Every start tag is forwarded under its canonical name, so a tag the policy
// drops is reported to the listener under that name.  The tags the balancer
// drops itself, a form ignored while the form element pointer is set and a tag
// past the nesting limit, are reported the same way, whether or not the
// element is in the containment metadata.
func TestBalancerDroppedTagsAreReportedUnderTheCanonicalName(t *testing.T) {
	var discarded []string
	listener := &testListener{tag: func(name string) { discarded = append(discarded, name) }}
	factory := NewHtmlPolicyBuilder().
		AllowElements("form", "div", "foo").
		WithPreprocessor(HtmlStreamEventProcessorFunc(func(sink HtmlStreamEventReceiver) HtmlStreamEventReceiver {
			return &upperCasingProcessor{sink: sink}
		})).
		ToFactory()

	// The second form start is ignored under the form element pointer rule
	// before it reaches the policy; the b is dropped by the policy.
	if got, want := factory.SanitizeWithListener(
		"<form><form></form></form><b></b>", listener, nil),
		"<form></form>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := strings.Join(discarded, ","), "form,b"; got != want {
		t.Errorf("discarded = %q, want %q", got, want)
	}

	// One start past the limit HtmlSanitizer sets, for an element in the
	// containment metadata and for one outside it.
	const limit = 256
	for _, name := range []string{"div", "foo"} {
		discarded = nil
		var input, expected strings.Builder
		for i := 0; i <= limit; i++ {
			input.WriteString("<" + name + ">")
			if i < limit {
				expected.WriteString("<" + name + ">")
			}
		}
		input.WriteString("x")
		expected.WriteString("x")
		for i := 0; i <= limit; i++ {
			input.WriteString("</" + name + ">")
			if i < limit {
				expected.WriteString("</" + name + ">")
			}
		}
		if got := factory.SanitizeWithListener(input.String(), listener, nil); got != expected.String() {
			t.Errorf("%s: sanitize = %q, want %q", name, got, expected.String())
		}
		if got, want := strings.Join(discarded, ","), name; got != want {
			t.Errorf("%s: discarded = %q, want %q", name, got, want)
		}
	}
}

// TestBalancerStartsEachDocumentClean checks that a balancer can be reused for
// another document.  The first leaves a dropped element whose text is
// suppressed, the form element pointer set, and a foreign root open; the next
// document starts with none of that.
func TestBalancerStartsEachDocumentClean(t *testing.T) {
	b := newBalancerTest()
	b.balancer.setNestingLimit(2)
	b.balancer.openDocument()
	b.balancer.openTag("form", nil)
	b.balancer.openTag("svg", nil)
	b.balancer.openTag("script", nil)
	b.balancer.text("alert(1)")
	b.balancer.closeDocument()
	if got, want := b.out.String(), "<form><svg></svg></form>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if b.emittedOpen != b.emittedClose {
		t.Errorf("emitted %d open elements but %d close", b.emittedOpen, b.emittedClose)
	}

	b.out.Reset()
	b.balancer.openDocument()
	b.balancer.text("x")
	b.balancer.openTag("form", nil)
	b.balancer.openTag("p", nil)
	b.balancer.text("y")
	b.balancer.closeDocument()
	if got, want := b.out.String(), "x<form><p>y</p></form>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if b.emittedOpen != b.emittedClose {
		t.Errorf("emitted %d open elements but %d close", b.emittedOpen, b.emittedClose)
	}
}

// TestBalancerOpenDocumentResetsWhatAThrowingReceiverLeftOpen checks item 4 of
// #492: a receiver that throws leaves the document without its closeDocument.
// openDocument used to start the next document with the previous document's
// open elements, so that document's output began with the previous document's
// close tags.  Both lifecycle calls now reset the document state.
func TestBalancerOpenDocumentResetsWhatAThrowingReceiverLeftOpen(t *testing.T) {
	events := &strings.Builder{}
	b := newTagBalancingHtmlStreamEventReceiver(&balancerRecordingReceiver{
		events: events,
		onCloseTag: func(name string) {
			if name == "tr" {
				panic("receiver failed")
			}
		},
	})
	b.openDocument()
	b.openTag("form", nil)
	b.openTag("foo", nil)
	b.openTag("table", nil)
	b.openTag("tr", nil)
	b.openTag("td", nil)
	b.openTag("b", nil)
	b.text("x")
	// Closing the cell pops the b, which is queued to resume; the row's close is
	// where the receiver fails.
	b.closeTag("td")
	assertPanicsWithMessage(t, func() { b.closeTag("tr") }, "receiver failed")
	if got, want := events.String(), "[open]<form><foo><table><tbody><tr><td><b>x</b></td>"; got != want {
		t.Errorf("events = %q, want %q", got, want)
	}
	events.Reset()

	// The next document starts clean: the text is not wrapped in the queued b,
	// the form is not ignored for a pointer the last document set, no close tag
	// comes for the custom element or the table, and the nesting limit, set
	// once the new document is open, applies from depth zero.
	b.openDocument()
	b.setNestingLimit(3)
	b.text("y")
	b.openTag("form", nil)
	b.openTag("p", nil)
	b.openTag("span", nil)
	b.openTag("span", nil)
	b.text("z")
	b.closeDocument()
	if got, want := events.String(), "[open]y<form><p><span>z</span></p></form>[close]"; got != want {
		t.Errorf("events = %q, want %q", got, want)
	}
}

// TestBalancerSuppressedOptionAtLimitIsForwardedUnderTheCanonicalName checks
// that an option suppressed at the limit inside a table mapped to a foreign
// select owns a policy entry.  That entry is opened under the canonical name,
// like every other start tag, so the end tag the balancer sends under that name
// closes it, and the listener hears the same name a pre-processor's recasing
// cannot change.
func TestBalancerSuppressedOptionAtLimitIsForwardedUnderTheCanonicalName(t *testing.T) {
	var discarded []string
	listener := &testListener{tag: func(name string) { discarded = append(discarded, name) }}
	factory := NewHtmlPolicyBuilder().
		AllowElements("svg", "table", "option").
		AllowElementsWithPolicy(RenameElementPolicy("select"), "table").
		AllowTextIn("svg", "table", "option").
		AllowWithoutAttributes("svg", "table", "option").
		ToFactory()
	var output strings.Builder
	strict := newStrictRenderer(t, &output)
	limited := newTagBalancingHtmlStreamEventReceiver(
		factory.ApplyWithListener(strict, listener, nil))
	limited.setNestingLimit(2)
	limited.openDocument()
	limited.openTag("svg", nil)
	limited.openTag("table", nil)
	limited.openTag("OPTION", nil)
	limited.text("dropped")
	limited.closeTag("OPTION")
	limited.closeTag("table")
	limited.closeTag("svg")
	limited.closeDocument()

	if got, want := output.String(), "<svg><select></select></svg>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if got, want := strings.Join(discarded, ","), "option"; got != want {
		t.Errorf("discarded = %q, want %q", got, want)
	}
	if strict.opens != strict.closes {
		t.Errorf("%d open tags but %d close", strict.opens, strict.closes)
	}
}

// TestBalancerMappedForeignSelectOptionsAtNestingLimitAreBoundedAndReported
// checks that a suppressed option run at the limit uses bounded policy state.
func TestBalancerMappedForeignSelectOptionsAtNestingLimitAreBoundedAndReported(t *testing.T) {
	const optionCount = 10000
	for _, limit := range []int{2, 5} {
		optionPolicyCalls := 0
		discardedOptions := 0
		discardedOther := 0
		factory := NewHtmlPolicyBuilder().
			AllowElements("svg", "table", "tbody", "tr", "td", "option", "span").
			AllowElementsWithPolicy(RenameElementPolicy("select"), "table").
			AllowElementsWithPolicy(
				FuncElementPolicy(func(name string, attrs []string) (string, []string, bool) {
					optionPolicyCalls++
					return "option", attrs, true
				}), "option").
			AllowTextIn("svg", "table", "tbody", "tr", "td", "option", "span").
			AllowWithoutAttributes("svg", "table", "tbody", "tr", "td", "option", "span").
			ToFactory()

		var output strings.Builder
		strict := newStrictRenderer(t, &output)
		listener := &testListener{
			tag: func(name string) {
				if name == "option" {
					discardedOptions++
				} else {
					discardedOther++
				}
			},
			attributes: func(tagName string, names []string) {
				t.Fatalf("Unexpected discarded attributes on %s", tagName)
			},
		}
		limited := newTagBalancingHtmlStreamEventReceiver(
			factory.ApplyWithListener(strict, listener, nil))
		limited.setNestingLimit(limit)
		limited.openDocument()
		limited.openTag("svg", nil)
		limited.openTag("table", nil)
		limited.openTag("tr", nil)
		limited.openTag("td", nil)
		for i := 0; i < optionCount; i++ {
			limited.openTag("option", nil)
		}

		// Re-applying the limit proves the untracked run did not grow the
		// balancer's effective stack depth.
		limited.setNestingLimit(limit)
		for i := 0; i < optionCount; i++ {
			limited.closeTag("option")
		}
		limited.closeTag("td")
		limited.closeTag("tr")
		limited.closeTag("table")
		limited.closeTag("svg")
		limited.closeDocument()

		wantOptionCalls := 0
		if limit != 2 {
			wantOptionCalls = 1
		}
		if got, want := output.String(), "<svg><select></select></svg>"; got != want {
			t.Errorf("limit %d: balancing = %q, want %q", limit, got, want)
		}
		if optionPolicyCalls != wantOptionCalls {
			t.Errorf("limit %d: option policy calls = %d, want %d", limit, optionPolicyCalls, wantOptionCalls)
		}
		if discardedOptions != optionCount {
			t.Errorf("limit %d: discarded options = %d, want %d", limit, discardedOptions, optionCount)
		}
		if discardedOther != 2 {
			t.Errorf("limit %d: discarded other = %d, want 2", limit, discardedOther)
		}
		if strict.opens != strict.closes {
			t.Errorf("limit %d: %d open tags but %d close", limit, strict.opens, strict.closes)
		}
		if strict.maxDepth > limit {
			t.Errorf("limit %d: max depth %d exceeds it", limit, strict.maxDepth)
		}
	}
}

// TestBalancerMappedForeignSelectUnknownChildrenAreBoundedAndReported checks
// that suppressed unrecognized starts still count toward the nesting limit.
func TestBalancerMappedForeignSelectUnknownChildrenAreBoundedAndReported(t *testing.T) {
	const childCount = 10000
	for _, limit := range []int{2, 3} {
		policyCalls := 0
		discarded := 0
		factory := NewHtmlPolicyBuilder().
			AllowElements("svg").
			AllowElementsWithPolicy(RenameElementPolicy("select"), "table").
			AllowElementsWithPolicy(
				FuncElementPolicy(func(name string, attrs []string) (string, []string, bool) {
					policyCalls++
					return "foo", attrs, true
				}), "foo").
			AllowTextIn("svg", "table", "foo").
			AllowWithoutAttributes("svg", "table", "foo").
			ToFactory()
		listener := &testListener{
			tag: func(name string) {
				if name != "foo" {
					t.Errorf("discarded tag %q, want foo", name)
				}
				discarded++
			},
			attributes: func(tagName string, names []string) {
				t.Fatalf("Unexpected discarded attributes on %s", tagName)
			},
		}
		var output strings.Builder
		strict := newStrictRenderer(t, &output)
		limited := newTagBalancingHtmlStreamEventReceiver(
			factory.ApplyWithListener(strict, listener, nil))
		limited.setNestingLimit(limit)
		limited.openDocument()
		limited.openTag("svg", nil)
		limited.openTag("table", nil)
		for i := 0; i < childCount; i++ {
			limited.openTag("foo", nil)
		}
		limited.setNestingLimit(limit)
		limited.closeDocument()

		wantCalls := 0
		if limit != 2 {
			wantCalls = 1
		}
		if got, want := output.String(), "<svg><select></select></svg>"; got != want {
			t.Errorf("limit %d: balancing = %q, want %q", limit, got, want)
		}
		if policyCalls != wantCalls {
			t.Errorf("limit %d: policy calls = %d, want %d", limit, policyCalls, wantCalls)
		}
		if discarded != childCount {
			t.Errorf("limit %d: discarded = %d, want %d", limit, discarded, childCount)
		}
		if strict.opens != strict.closes {
			t.Errorf("limit %d: %d open tags but %d close", limit, strict.opens, strict.closes)
		}
		if strict.maxDepth > limit {
			t.Errorf("limit %d: max depth %d exceeds it", limit, strict.maxDepth)
		}
	}
}

// TestBalancerMappedForeignSelectShadowsNestedTablesAtTheLimit checks that a
// cap-dropped nested table end cannot close the suppression owner.
func TestBalancerMappedForeignSelectShadowsNestedTablesAtTheLimit(t *testing.T) {
	for _, c := range []struct {
		events []string
		want   string
	}{
		{[]string{"@2", "svg", "table", "table", "/table",
			"b", "#must-drop", "/b", "/table", "/svg"},
			"<svg><select></select></svg>"},
		{[]string{"@3", "svg", "table", "b", "table", "/table",
			"i", "#must-drop", "/i", "/b", "/table", "/svg"},
			"<svg><select></select></svg>"},
		{[]string{"@3", "template", "svg", "table", "b", "#must-drop", "/b",
			"/table", "/svg", "/template"},
			"<template><svg><select></select></svg></template>"},
	} {
		if got := renderMappedSelectPolicyEvents(t, c.events...); got != c.want {
			t.Errorf("events %v: balancing = %q, want %q", c.events, got, c.want)
		}
	}
}

// TestBalancerSuppressedOptionAllowsNestingLimitToBeLoweredAfterClose checks
// that closing a suppressed option discards policy-only descendants.
func TestBalancerSuppressedOptionAllowsNestingLimitToBeLoweredAfterClose(t *testing.T) {
	factory := NewHtmlPolicyBuilder().
		AllowElements("svg", "table", "tbody", "tr", "td", "option", "span").
		AllowElementsWithPolicy(RenameElementPolicy("select"), "table").
		AllowTextIn("svg", "table", "tbody", "tr", "td", "option", "span").
		AllowWithoutAttributes("svg", "table", "tbody", "tr", "td", "option", "span").
		ToFactory()
	var output strings.Builder
	strict := newStrictRenderer(t, &output)
	limited := newTagBalancingHtmlStreamEventReceiver(factory.Apply(strict))

	limited.setNestingLimit(5)
	limited.openDocument()
	limited.openTag("svg", nil)
	limited.openTag("table", nil)
	limited.openTag("tr", nil)
	limited.openTag("td", nil)
	limited.openTag("option", nil)
	limited.setNestingLimit(100)
	for i := 0; i < 90; i++ {
		limited.openTag("span", nil)
	}
	limited.closeTag("option")

	// This panics if the descendants removed with the suppressed option remain
	// on either stack.
	limited.setNestingLimit(5)
	limited.closeDocument()

	if got, want := output.String(), "<svg><select></select></svg>"; got != want {
		t.Errorf("balancing = %q, want %q", got, want)
	}
	if strict.opens != strict.closes {
		t.Errorf("%d open tags but %d close", strict.opens, strict.closes)
	}
	if strict.maxDepth != 2 {
		t.Errorf("max depth %d, want 2", strict.maxDepth)
	}
}

// TestBalancerSuppressedOptionDiscardsItsFormattingResumeEntries checks that
// formatting queued inside a suppressed option cannot resume after it.
func TestBalancerSuppressedOptionDiscardsItsFormattingResumeEntries(t *testing.T) {
	want := "<svg><select></select></svg>"
	for _, c := range []struct {
		events []string
		want   string
	}{
		{[]string{"@5", "svg", "table", "tr", "td", "option", "@30",
			"form", "a", "/form", "/option", "div", "#after", "/div"}, want},
		// The policy may end the suppressed option implicitly.  The next start
		// observes that and must discard the same queued formatting suffix.
		{[]string{"@5", "svg", "table", "tr", "td", "option", "@30",
			"i", "em", "/tbody", "div", "#after", "/div"}, want},
		// A formatting entry queued before the virtual option still resumes.
		{[]string{"@5", "svg", "table", "tr", "td", "@30", "form", "a",
			"/form", "@5", "option", "/option", "@30", "div", "#after", "/div"}, want},
		// If an ancestor end makes the policy end suppression first, the next
		// event also retires every logical descendant of the virtual option.
		{[]string{"@5", "svg", "table", "tr", "td", "option", "@30", "a",
			"em", "/svg", "@5"}, want},
		// A template bounds the table-to-select lookup, so the inner option is
		// tracked normally and its end must not consume the outer option
		// counter.
		{[]string{"@2", "svg", "table", "option", "@10", "template", "option",
			"/option", "/template", "/option", "div", "#after", "/div"}, want},
	} {
		if got := renderMappedSelectPolicyEvents(t, c.events...); got != c.want {
			t.Errorf("events %v: balancing = %q, want %q", c.events, got, c.want)
		}
	}
}

// renderMappedSelectPolicyEvents runs events through a balancer over the policy
// of the mapped select tests, checking that the emitted events stay balanced.
func renderMappedSelectPolicyEvents(t *testing.T, events ...string) string {
	t.Helper()
	factory := NewHtmlPolicyBuilder().
		AllowElements("svg", "table", "tbody", "tr", "td", "option", "form", "a",
			"div", "i", "em", "template").
		AllowElementsWithPolicy(RenameElementPolicy("select"), "table").
		AllowTextIn("svg", "table", "tbody", "tr", "td", "option", "form", "a",
			"div", "i", "em", "template").
		AllowWithoutAttributes("svg", "table", "tbody", "tr", "td", "option", "form", "a",
			"div", "i", "em", "template").
		ToFactory()
	return renderPolicyEvents(t, factory, events...)
}

// renderPolicyEvents runs events through a balancer over the policy, both
// directly and through the change reporter, checking that the emitted events
// stay balanced.
func renderPolicyEvents(t *testing.T, factory *PolicyFactory, events ...string) string {
	t.Helper()
	var direct string
	for _, reported := range []bool{false, true} {
		var output strings.Builder
		strict := newStrictRenderer(t, &output)
		ignore := &testListener{}
		var receiver *tagBalancingHtmlStreamEventReceiver
		if reported {
			receiver = newTagBalancingHtmlStreamEventReceiver(
				factory.ApplyWithListener(strict, ignore, nil))
		} else {
			receiver = newTagBalancingHtmlStreamEventReceiver(factory.Apply(strict))
		}
		receiver.openDocument()
		for _, event := range events {
			switch {
			case strings.HasPrefix(event, "@"):
				n, err := parseLimit(event[1:])
				if err != nil {
					t.Fatal(err)
				}
				receiver.setNestingLimit(n)
			case strings.HasPrefix(event, "#"):
				receiver.text(event[1:])
			case strings.HasPrefix(event, "/"):
				receiver.closeTag(event[1:])
			default:
				receiver.openTag(event, nil)
			}
		}
		receiver.closeDocument()
		if strict.opens != strict.closes {
			t.Errorf("events %v: %d open tags but %d close", events, strict.opens, strict.closes)
		}
		if reported {
			if output.String() != direct {
				t.Errorf("events %v: reporter parity broke: %q vs %q", events, output.String(), direct)
			}
		} else {
			direct = output.String()
		}
	}
	return direct
}

// renderBalancedEvents runs events through a balancer over a renderer, checking
// that the events themselves stay balanced, since a renderer can hide missing
// closes.
func renderBalancedEvents(t *testing.T, limit int, events ...string) string {
	t.Helper()
	var output strings.Builder
	checked := &balancerBalanceCheckingWrapper{sink: newHtmlStreamRenderer(&output, func(x string) {
		t.Fatalf("Unexpected renderer error: %s", x)
	})}
	receiver := newTagBalancingHtmlStreamEventReceiver(checked)
	receiver.setNestingLimit(limit)
	receiver.openDocument()
	for _, event := range events {
		switch {
		case strings.HasPrefix(event, "#"):
			receiver.text(event[1:])
		case strings.HasPrefix(event, "/"):
			receiver.closeTag(event[1:])
		default:
			receiver.openTag(event, nil)
		}
	}
	receiver.closeDocument()
	return output.String()
}

// strictRenderer builds a receiver that refuses events that do not balance, as
// the original's strictRenderer does.
func newStrictRenderer(t *testing.T, output *strings.Builder) *strictRenderer {
	t.Helper()
	return &strictRenderer{
		t:    t,
		sink: newHtmlStreamRenderer(output, func(x string) { t.Fatal(x) }),
	}
}

// strictRenderer is a receiver that checks that the events it forwards balance,
// and counts them.
type strictRenderer struct {
	t        *testing.T
	sink     *htmlStreamRenderer
	open     []string
	opens    int
	closes   int
	maxDepth int
}

func (r *strictRenderer) underlying() htmlStreamEventReceiver { return r.sink }

func (r *strictRenderer) openDocument() { r.sink.openDocument() }

func (r *strictRenderer) closeDocument() {
	if len(r.open) != 0 {
		r.t.Errorf("unclosed elements %v", r.open)
	}
	r.sink.closeDocument()
}

func (r *strictRenderer) openTag(name string, attrs []string) {
	canonName := canonicalElementName(name)
	if !isVoidElement(canonName) {
		r.open = append(r.open, canonName)
		r.opens++
		if len(r.open) > r.maxDepth {
			r.maxDepth = len(r.open)
		}
	}
	r.sink.openTag(name, attrs)
}

func (r *strictRenderer) closeTag(name string) {
	canonName := canonicalElementName(name)
	if len(r.open) == 0 {
		r.t.Fatalf("unmatched close %s", canonName)
	}
	last := r.open[len(r.open)-1]
	r.open = r.open[:len(r.open)-1]
	if last != canonName {
		r.t.Fatalf("close order: %s closed where %s was open", canonName, last)
	}
	r.closes++
	r.sink.closeTag(name)
}

func (r *strictRenderer) text(text string) { r.sink.text(text) }

// balancerBalanceCheckingWrapper checks the balance of the events a balancer
// emits, as the original's HtmlStreamEventReceiverWrapper subclass does.
type balancerBalanceCheckingWrapper struct {
	sink  htmlStreamEventReceiver
	open  []string
	limit int
}

func (w *balancerBalanceCheckingWrapper) underlying() htmlStreamEventReceiver { return w.sink }
func (w *balancerBalanceCheckingWrapper) openDocument()                       { w.sink.openDocument() }
func (w *balancerBalanceCheckingWrapper) closeDocument()                      { w.sink.closeDocument() }
func (w *balancerBalanceCheckingWrapper) text(text string)                    { w.sink.text(text) }

func (w *balancerBalanceCheckingWrapper) openTag(name string, attrs []string) {
	if !isVoidElement(name) {
		w.open = append(w.open, name)
	}
	if len(w.open) > w.limit {
		w.limit = len(w.open)
	}
	w.sink.openTag(name, attrs)
}

func (w *balancerBalanceCheckingWrapper) closeTag(name string) {
	if len(w.open) == 0 {
		panic("unmatched close " + name)
	}
	last := w.open[len(w.open)-1]
	w.open = w.open[:len(w.open)-1]
	if last != name {
		panic("close order: " + name)
	}
	w.sink.closeTag(name)
}

// balancerRecordingReceiver records the events it receives, as the original's
// anonymous HtmlStreamEventReceiver does, and can fail on one close tag.
type balancerRecordingReceiver struct {
	events     *strings.Builder
	onCloseTag func(name string)
}

func (r *balancerRecordingReceiver) openDocument() { r.events.WriteString("[open]") }
func (r *balancerRecordingReceiver) closeDocument() {
	r.events.WriteString("[close]")
}
func (r *balancerRecordingReceiver) openTag(elementName string, attrs []string) {
	r.events.WriteString("<" + elementName + ">")
}
func (r *balancerRecordingReceiver) closeTag(elementName string) {
	if r.onCloseTag != nil {
		r.onCloseTag(elementName)
	}
	r.events.WriteString("</" + elementName + ">")
}
func (r *balancerRecordingReceiver) text(text string) { r.events.WriteString(text) }

// upperCasingProcessor is a pre-processor that hands the balancer tag names in a
// case the lexer would not, as the original's test pre-processor does.
type upperCasingProcessor struct{ sink HtmlStreamEventReceiver }

func (p *upperCasingProcessor) underlying() HtmlStreamEventReceiver { return p.sink }

func (p *upperCasingProcessor) openDocument() { p.sink.openDocument() }
func (p *upperCasingProcessor) closeDocument() {
	p.sink.closeDocument()
}
func (p *upperCasingProcessor) openTag(elementName string, attrs []string) {
	p.sink.openTag(strings.ToUpper(elementName), attrs)
}
func (p *upperCasingProcessor) closeTag(elementName string) {
	p.sink.closeTag(strings.ToUpper(elementName))
}
func (p *upperCasingProcessor) text(text string) { p.sink.text(text) }

// testListener is an HtmlChangeListener whose handlers record what they hear.
type testListener struct {
	tag        func(elementName string)
	attributes func(tagName string, attributeNames []string)
	attribute  func(tagName, attributeName, attributeValue string)
	text       func(elementName, text string)
}

func (l *testListener) DiscardedTag(context interface{}, elementName string) {
	if l.tag != nil {
		l.tag(elementName)
	}
}

func (l *testListener) DiscardedAttributes(
	context interface{}, tagName string, attributeNames []string) {
	if l.attributes != nil {
		l.attributes(tagName, attributeNames)
	}
}

func (l *testListener) DiscardedAttribute(
	context interface{}, tagName, attributeName, attributeValue string) {
	if l.attribute != nil {
		l.attribute(tagName, attributeName, attributeValue)
	}
}

func (l *testListener) DiscardedText(context interface{}, elementName, text string) {
	if l.text != nil {
		l.text(elementName, text)
	}
}

// noopTestListener is a listener that records nothing, for the reporter parity
// runs.
func assertPanicsWithMessage(t *testing.T, fn func(), want string) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Errorf("expected a panic with %q", want)
			return
		}
		got, ok := r.(string)
		if !ok {
			if err, ok := r.(error); ok {
				got = err.Error()
			} else {
				got = fmt.Sprintf("%v", r)
			}
		}
		if got != want {
			t.Errorf("panic = %q, want %q", got, want)
		}
	}()
	fn()
}

// parseLimit reads a nesting limit from an event string, as
// Integer.parseInt does.
func parseLimit(s string) (int, error) {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("bad limit %q", s)
		}
		n = n*10 + int(s[i]-'0')
	}
	return n, nil
}
