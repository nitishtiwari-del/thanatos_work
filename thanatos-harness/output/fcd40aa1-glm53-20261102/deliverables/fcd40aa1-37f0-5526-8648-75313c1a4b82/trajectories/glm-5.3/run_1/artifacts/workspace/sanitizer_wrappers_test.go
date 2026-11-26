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
// HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

// Tests for the wrappers the balancer implies and for the text policies that
// follow retired tables, carried over from the original's HtmlSanitizerTest.

package htmlsanitizer

import (
	"strings"
	"testing"
	"time"
)

// TestWrappersForeignRootContentDoesNotGetTheListsImpliedItem: item 1 of #492.
// The list item the containment metadata implies for a list's content landed
// inside a forwarded SVG or MathML root.
func TestWrappersForeignRootContentDoesNotGetTheListsImpliedItem(t *testing.T) {
	names := []string{
		"ul", "ol", "li", "svg", "math", "textarea", "a", "mi", "mtext",
		"table", "tbody", "tr", "td", "b", "p", "div", "span",
		"foreignObject", "desc", "path", "select"}
	p := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		ToFactory()
	// Each is its own output.
	for _, c := range []string{
		// The reproductions from the issue.
		"<ul><svg><textarea>x</textarea></svg></ul>",
		"<ul><svg><a>x</a></svg></ul>",
		"<ul><math><mi>x</mi></math></ul>",
		"<ul><svg><tbody>D</tbody></svg></ul>",
		// Text in the root itself, in an ordered list, after an item, in a
		// nested block, and in an integration point, with HTML inside it.
		"<ul><svg>x</svg></ul>",
		"<ul><math>x</math></ul>",
		"<ol><svg><textarea>x</textarea></svg></ol>",
		"<ul><li>a</li><svg><textarea>x</textarea></svg></ul>",
		"<div><ul><svg><textarea>x</textarea></svg></ul></div>",
		"<ul><svg><desc>x</desc></svg></ul>",
		"<ul><svg><foreignObject>x</foreignObject></svg></ul>",
		"<ul><svg><foreignObject><li>x</li></foreignObject></svg></ul>",
		"<ul><svg><foreignObject><p>a</p><div>b</div></foreignObject></svg></ul>",
		"<ol><math><mtext>x</mtext></math></ol>",
		"<ul><math><mi>x</mi>y</math></ul>",
		// Foreign children with HTML names, and text after one.
		"<ul><svg><a>x</a>y</svg></ul>",
		"<ul><svg><tr><td>x</td></tr></svg></ul>",
		"<ul><svg><select>x</select></svg></ul>",
		// Other HTML containers below the root.
		"<p><svg><a>x</a></svg>y</p>",
		"<a><svg><a>x</a></svg></a>",
		"<table><tbody><tr><td>a<svg>x</svg>b</td></tr></tbody></table>",
		"<select><svg>x</svg></select>",
	} {
		assertRoundTripAndBalanced(t, p, c, c)
	}
	// Unclosed forms reach the same outputs.
	for _, c := range [][2]string{
		{"<ul><svg><tbody>D", "<ul><svg><tbody>D</tbody></svg></ul>"},
		{"<svg><tbody>D", "<svg><tbody>D</tbody></svg>"},
		{"<ul><svg><foreignObject><p>a<div>b",
			"<ul><svg><foreignObject><p>a</p><div>b</div></foreignObject></svg></ul>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
	// Text after the root is the list's own content and gets the list's item.
	assertRoundTripAndBalanced(t, p, "<ul><svg>x</svg>y</ul>",
		"<ul><svg>x</svg><li>y</li></ul>")
	assertRoundTripAndBalanced(t, p, "<ul><svg><tbody>D</tbody>E</svg>F</ul>",
		"<ul><svg><tbody>D</tbody>E</svg><li>F</li></ul>")

	// Hostile content in those positions is still removed.
	for _, c := range [][2]string{
		{"<ul><svg><a href=javascript:alert(1)>x</a></svg></ul>",
			"<ul><svg><a>x</a></svg></ul>"},
		{"<ul><svg onload=alert(1)><a>x</a></svg></ul>",
			"<ul><svg><a>x</a></svg></ul>"},
		{"<ul><math><mi onclick=alert(1)>x</mi></math></ul>",
			"<ul><math><mi>x</mi></math></ul>"},
		{"<ul><svg><foreignObject><iframe src=javascript:alert(1)></iframe>" +
			"x</foreignObject></svg></ul>",
			"<ul><svg><foreignObject>x</foreignObject></svg></ul>"},
		{"<ul><svg><textarea><b onmouseover=alert(1)>x</b></textarea></svg></ul>",
			"<ul><svg><textarea>&lt;b onmouseover&#61;alert(1)&gt;x&lt;/b&gt;" +
				"</textarea></svg></ul>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
		if strings.Contains(p.Sanitize(c[0]), "alert(1)>") {
			t.Errorf("%q keeps its payload", c[0])
		}
	}
	// A breakout inside the root is the list's content again.
	assertRoundTripAndBalanced(t, p,
		"<ul><svg><a>x</a><img src=x onerror=alert(1)>y</svg></ul>",
		"<ul><svg><a>x</a><li>y</li></svg></ul>")

	// The gate: a tbody the output parser inserts as an SVG element holds text
	// like any other foreign element, the author's disallowTextIn still wins, an
	// HTML table part still holds none, and style keeps its bar wherever it is
	// written.
	noTbodyText := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		DisallowTextIn("tbody").
		ToFactory()
	if got, want := noTbodyText.Sanitize("<svg><tbody>D"),
		"<svg><tbody></tbody></svg>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := noTbodyText.Sanitize("<ul><svg><tbody>D"),
		"<ul><svg><tbody></tbody></svg></ul>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := p.Sanitize("<table><tbody>D"),
		"<table><tbody></tbody></table>D"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	withStyle := []string{"ul", "li", "svg", "style"}
	style := NewHtmlPolicyBuilder().
		AllowElements(withStyle...).
		AllowWithoutAttributes(withStyle...).
		ToFactory()
	if got, want := style.Sanitize("<svg><style>*{color:red}</style>"),
		"<svg><style></style></svg>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := style.Sanitize("<ul><svg><style>*{}</style></svg></ul>"),
		"<ul><svg><style></style></svg></ul>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// A dropped foreign tbody leaves its text in the root.
	noTbody := []string{"ul", "li", "svg", "b"}
	dropTbody := NewHtmlPolicyBuilder().
		AllowElements(noTbody...).
		AllowWithoutAttributes(noTbody...).
		ToFactory()
	assertRoundTripAndBalanced(t, dropTbody, "<ul><svg><tbody>D", "<ul><svg>D</svg></ul>")
	// A dropped root leaves the content in the list, where the item applies.
	noSvg := []string{"ul", "li", "a", "textarea"}
	dropSvg := NewHtmlPolicyBuilder().
		AllowElements(noSvg...).
		AllowWithoutAttributes(noSvg...).
		ToFactory()
	assertRoundTripAndBalanced(t, dropSvg,
		"<ul><svg><textarea>x</textarea></svg></ul>",
		"<ul><li><textarea>x</textarea></li></ul>")
	assertRoundTripAndBalanced(t, dropSvg, "<ul><svg>x</svg></ul>", "<ul><li>x</li></ul>")
	// Nothing is implied, so a policy without li has nothing to report.
	var discarded []string
	listener := tagCollector{tags: &discarded}
	ulSvg := NewHtmlPolicyBuilder().AllowElements("ul", "svg", "textarea").ToFactory()
	if got, want := ulSvg.SanitizeWithListener(
		"<ul><svg><textarea>x</textarea></svg></ul>", listener, nil),
		"<ul><svg><textarea>x</textarea></svg></ul>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if len(discarded) != 0 {
		t.Errorf("discarded tags = %q, want none", discarded)
	}
}

// TestWrappersForeignRootBoundaryFollowsBreakouts: the root is a boundary only
// while the output parser is still inside it.
func TestWrappersForeignRootBoundaryFollowsBreakouts(t *testing.T) {
	names := []string{
		"a", "svg", "div", "p", "span", "b", "li", "ul", "foreignObject",
		"math", "option", "select"}
	p := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		AllowAttributes("href").OnElements("a").
		AllowStandardUrlProtocols().
		ToFactory()
	// A breakout, then a link: the outer link ends, as on main.
	for _, c := range [][2]string{
		{"<a href=\"https://good/\"><svg><div>x<a href=\"https://evil/\">" +
			"click</a></div></svg></a>",
			"<a href=\"https://good/\"><svg><div>x</div></svg></a>" +
				"<a href=\"https://evil/\">click</a>"},
		{"<a href=\"https://good/\"><svg><p>x<a href=\"https://evil/\">" +
			"click</a></p></svg></a>",
			"<a href=\"https://good/\"><svg><p>x</p></svg></a>" +
				"<a href=\"https://evil/\">click</a>"},
		{"<a href=\"https://good/\"><svg><span>x<a href=\"https://evil/\">" +
			"click</a></span></svg></a>",
			"<a href=\"https://good/\"><svg><span>x</span></svg></a>" +
				"<a href=\"https://evil/\">click</a>"},
		{"<a href=\"https://good/\"><svg><b>x<a href=\"https://evil/\">" +
			"click</a></b></svg></a>",
			"<a href=\"https://good/\"><svg><b>x</b></svg></a>" +
				"<b><a href=\"https://evil/\">click</a></b>"},
		{"<p><svg><div>x", "<p><svg></svg></p><div>x</div>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
	// Inside an integration point, and after a breakout out of an inner root
	// only: the output is its own.
	for _, c := range []string{
		"<a><svg><foreignObject><b>x<a>y</a></b></foreignObject></svg></a>",
		"<a><svg><foreignObject><p>x<a>y</a></p></foreignObject></svg></a>",
		"<ul><svg><foreignObject><p>a<svg></svg></p><div>b</div>" +
			"</foreignObject></svg></ul>",
	} {
		assertRoundTripAndBalanced(t, p, c, c)
	}
	assertRoundTripAndBalanced(t, p, "<ul><svg><foreignObject><p>a<svg><div>b",
		"<ul><svg><foreignObject><p>a<svg></svg></p><div>b</div>"+
			"</foreignObject></svg></ul>")
	// A breakout directly in a nested root inside an integration point lands at
	// the integration point, inside the outer root, with no item from the list
	// below.
	for _, c := range []string{
		"<ul><svg><foreignObject><svg><div>b</div></svg></foreignObject></svg></ul>",
		"<ul><svg><foreignObject><b>x</b><svg><div>y</div></svg></foreignObject></svg></ul>",
	} {
		assertRoundTripAndBalanced(t, p, c, c)
	}
	// An option that is a foreign element gets no select: an SVG option is not
	// an HTML option.  One inside HTML at an integration point does, and the
	// list below the root implies nothing for it.
	for _, c := range [][2]string{
		{"<svg><option>x</option></svg>", "<svg><option>x</option></svg>"},
		{"<ul><svg><option>x</option></svg></ul>",
			"<ul><svg><option>x</option></svg></ul>"},
		{"<ul><svg><foreignObject><b><option>x",
			"<ul><svg><foreignObject><b><select><option>x</option></select></b>" +
				"</foreignObject></svg></ul>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
}

// TestWrappersTablePartUnderDroppedIntegrationPointStaysForeign: a table part
// at an integration point that the policy dropped is HTML in the input, where a
// browser ignores it, but its output would sit directly in the foreign root.
func TestWrappersTablePartUnderDroppedIntegrationPointStaysForeign(t *testing.T) {
	names := []string{
		"svg", "math", "tbody", "table", "a", "textarea", "tr", "td",
		"mtext", "ul", "li"}
	p := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		ToFactory()
	for _, c := range [][2]string{
		{"<svg><foreignObject><tbody></tbody></foreignObject><a>x</a>" +
			"<textarea>&lt;b&gt;y&lt;/b&gt;</textarea></svg>",
			"<svg><tbody></tbody><a>x</a><textarea>&lt;b&gt;y&lt;/b&gt;" +
				"</textarea></svg>"},
		{"<math><mi><tbody>x</tbody></mi><mtext>y</mtext></math>",
			"<math><tbody>x</tbody><mtext>y</mtext></math>"},
		{"<svg><foreignObject><tr><td>x</td></tr></foreignObject><a>y</a>" +
			"</svg>",
			"<svg><tr><td>x</td></tr><a>y</a></svg>"},
		{"<ul><svg><foreignObject><tbody>D</tbody></foreignObject></svg>" +
			"</ul>",
			"<ul><svg><tbody>D</tbody></svg></ul>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
	// The part's stray end tag does not lose the input parser its context, so a
	// foreign sibling under a list still gets no list item; an HTML element
	// between the dropped integration point and the part changes nothing, since
	// the output decides; and a hostile sibling stays text.
	names2 := []string{
		"ul", "li", "svg", "tbody", "tr", "td", "a", "textarea", "section",
		"label"}
	q := NewHtmlPolicyBuilder().
		AllowElements(names2...).
		AllowWithoutAttributes(names2...).
		ToFactory()
	for _, c := range [][2]string{
		{"<ul><svg><foreignObject><tbody>x</tbody></foreignObject><a>y</a>" +
			"</svg></ul>",
			"<ul><svg><tbody>x</tbody><a>y</a></svg></ul>"},
		{"<ul><svg><foreignObject><tr><td>x</td></tr></foreignObject>" +
			"<textarea>&lt;b&gt;z&lt;/b&gt;</textarea></svg></ul>",
			"<ul><svg><tr><td>x</td></tr><textarea>&lt;b&gt;z&lt;/b&gt;" +
				"</textarea></svg></ul>"},
		{"<svg><foreignObject><section><tbody>x</tbody></section>" +
			"</foreignObject><a>y</a></svg>",
			"<svg><section><tbody>x</tbody></section><a>y</a></svg>"},
		{"<svg><foreignObject><label><tr><td>x</td></tr></label>" +
			"</foreignObject><a>y</a></svg>",
			"<svg><label><tr><td>x</td></tr></label><a>y</a></svg>"},
		{"<ul><svg><foreignObject><tbody></tbody></foreignObject>" +
			"<textarea>&lt;img src=x onerror=alert(1)&gt;</textarea></svg></ul>",
			"<ul><svg><tbody></tbody><textarea>&lt;img src&#61;x onerror&#61;" +
				"alert(1)&gt;</textarea></svg></ul>"},
		// An HTML-named element at the dropped integration point is foreign in
		// the output, so it gets no list item either, and neither does one
		// inside a forwarded part.
		{"<ul><svg><foreignObject><textarea>x</textarea></foreignObject>" +
			"<a>y</a></svg></ul>",
			"<ul><svg><textarea>x</textarea><a>y</a></svg></ul>"},
		{"<ul><svg><foreignObject><tbody><a>y</a></tbody></foreignObject>" +
			"</svg></ul>",
			"<ul><svg><tbody><a>y</a></tbody></svg></ul>"},
		// The forwarded part's end tag pops an outer foreign node of the same
		// name through the integration point, as a browser's foreign end-tag
		// algorithm does.
		{"<svg><tbody><foreignObject><tbody>x</tbody><a>y</a></foreignObject>" +
			"</svg>",
			"<svg><tbody><tbody>x</tbody></tbody><a>y</a></svg>"},
	} {
		assertRoundTripAndBalanced(t, q, c[0], c[1])
		if strings.Contains(q.Sanitize(c[0]), "<img") {
			t.Errorf("%q keeps its payload", c[0])
		}
	}
	// An option there is a foreign option: no select, and a fixed point.
	r := NewHtmlPolicyBuilder().
		AllowElements("ul", "li", "svg", "tbody", "option", "select").
		AllowWithoutAttributes("ul", "li", "svg", "tbody", "option", "select").
		ToFactory()
	assertRoundTripAndBalanced(t, r,
		"<ul><svg><foreignObject><tbody><option>x</option></tbody>"+
			"</foreignObject></svg></ul>",
		"<ul><svg><tbody><option>x</option></tbody></svg></ul>")
}

// TestWrappersOnlyTablePartsKeepTextAsForeignElements: the text gate's
// relaxation for foreign elements reaches exactly the HTML names whose default
// is no text because a browser foster-parents text out of them.
func TestWrappersOnlyTablePartsKeepTextAsForeignElements(t *testing.T) {
	var relaxed []string
	tables := metadata()
	for i, n := 0, tables.nElementTypes(); i < n; i++ {
		if tables.canContainPlainText(i) {
			continue
		}
		name := tables.canonNameForIndex(i)
		for _, root := range []string{"svg", "math"} {
			p := NewHtmlPolicyBuilder().
				AllowElements(root, name).
				AllowWithoutAttributes(root, name).
				ToFactory()
			out := p.Sanitize("<" + root + "><" + name + ">D</" + name + "></" + root + ">")
			if strings.HasPrefix(out, "<"+root+"><"+name+">D") {
				relaxed = append(relaxed, root+":"+name)
			}
		}
	}
	want := []string{
		"svg:colgroup", "math:colgroup", "svg:tbody", "math:tbody",
		"svg:tfoot", "math:tfoot", "svg:thead", "math:thead",
		"svg:tr", "math:tr",
	}
	if strings.Join(relaxed, ",") != strings.Join(want, ",") {
		t.Errorf("relaxed names = %q, want %q", relaxed, want)
	}
}

// TestWrappersFormattingIsNotResumedAroundAWrapperImpliedForTheNextTag:
// formatting closed by a foreign or unrecognized end tag resumes around later
// content, as a browser reconstructs it.
func TestWrappersFormattingIsNotResumedAroundAWrapperImpliedForTheNextTag(t *testing.T) {
	blocks := Sanitizers.BLOCKS.And(Sanitizers.FORMATTING)
	for _, c := range [][2]string{
		{"<math><b>x</math><li>y</li>", "<b>x</b><ul><li><b>y</b></li></ul>"},
		{"<math><b>x</math><li>y</li><li>z</li>",
			"<b>x</b><ul><li><b>y</b></li><li><b>z</b></li></ul>"},
		{"<math><i><b>x</math><li>y",
			"<i><b>x</b></i><ul><li><i><b>y</b></i></li></ul>"},
		{"<math><b onclick=alert(1)>x</math><li onclick=alert(1)>y",
			"<b>x</b><ul><li><b>y</b></li></ul>"},
		// The same rule for a list item that closes the item before it.
		{"<ol><li><b>x</li><li>y</li></ol>",
			"<ol><li><b>x</b></li><li><b>y</b></li></ol>"},
	} {
		assertRoundTripAndBalanced(t, blocks, c[0], c[1])
	}
	p := NewHtmlPolicyBuilder().
		AllowElements(
			"svg", "math", "foo", "b", "i", "ul", "li", "dt", "p",
			"select", "option", "hr", "table", "tbody", "tr", "td").
		ToFactory()
	for _, c := range [][2]string{
		{"<svg><b></svg><li>x", "<svg><b></b></svg><ul><li><b>x</b></li></ul>"},
		{"<foo><b>x</foo><li>y", "<foo><b>x</b></foo><ul><li><b>y</b></li></ul>"},
		{"<ul><li><b>x</li><li>y", "<ul><li><b>x</b></li><li><b>y</b></li></ul>"},
		{"<foo><b>x</foo><option>y",
			"<foo><b>x</b></foo><select><option><b>y</b></option></select>"},
		{"<foo><b>x</foo><td>y",
			"<foo><b>x</b></foo>" +
				"<table><tbody><tr><td><b>y</b></td></tr></tbody></table>"},
		// An element that holds the tag directly still resumes around it.
		{"<foo><b>x</foo><p>y</p>z", "<foo><b>x</b></foo><b><p>y</p>z</b>"},
		{"<foo><b>x</foo><dt>y", "<foo><b>x</b></foo><b><dt>y</dt></b>"},
		{"<foo><b><i>x</foo>y<hr>z",
			"<foo><b><i>x</i></b></foo><b><i>y<hr />z</i></b>"},
		// Nothing to resume once the formatting element closed itself.
		{"<b><foo>x</foo></b><li>y", "<b><foo>x</foo></b><ul><li>y</li></ul>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
}

// TestWrappersChildrenOfADroppedForeignRootBesideATableAreKept: a foreign root
// that HTML rules foster-parent out of a table is dropped or renamed by the
// policy, and holds an element the policy keeps but this receiver does not
// recognize.
func TestWrappersChildrenOfADroppedForeignRootBesideATableAreKept(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements(
			"table", "tbody", "tfoot", "tr", "td", "colgroup", "col",
			"o:p", "foo", "b", "div").
		ToFactory()
	before := "<table><tbody><tr></tr></tbody></table>"
	after := "<table><tbody><tr><td>y</td></tr></tbody></table>"
	for _, c := range [][2]string{
		{"<table><tr><svg><o:p>x</o:p></svg><td>y", before + "<o:p>x</o:p>" + after},
		{"<table><tr><math><foo>x</foo></math><td>y", before + "<foo>x</foo>" + after},
		{"<table><tr><svg><g><foo>x</foo></g></svg><td>y", before + "<foo>x</foo>" + after},
		{"<table><tr><svg><foo>x</foo></svg><b>q</b><td>y",
			before + "<foo>x</foo><b>q</b>" + after},
		{"<table><tr><svg><foo><b>x</b></foo></svg><td>y",
			before + "<foo><b>x</b></foo>" + after},
		{"<table><tr><svg><foo>x", before + "<foo>x</foo>"},
		{"<table><svg><o:p>tail", "<table></table><o:p>tail</o:p>"},
		{"<table><tfoot><svg><o:p>tail</o:p></svg><tr><td>y",
			"<table><tfoot></tfoot></table><o:p>tail</o:p>" +
				"<table><tfoot><tr><td>y</td></tr></tfoot></table>"},
		{"<table><tr><svg><o:p onclick=alert(1)>x</o:p></svg><td>y",
			before + "<o:p>x</o:p>" + after},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
	// The same when the root is renamed to an HTML element.
	renamed := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "o:p", "div").
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "div", attrs, true
			}), "svg").
		ToFactory()
	assertRoundTripAndBalanced(t, renamed, "<table><tr><svg><o:p>x</o:p></svg><td>y",
		before+"<div><o:p>x</o:p></div>"+after)
	// A root the policy keeps still carries its children with it.
	kept := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "svg", "foo", "b").
		ToFactory()
	assertRoundTripAndBalanced(t, kept, "<table><tr><svg><foo>x</foo></svg><td>y",
		before+"<svg><foo>x</foo></svg>"+after)
}

// TestWrappersCellTextOfADroppedTableInAnIntegrationPointIsKept: a table the
// policy drops inside an SVG or MathML integration point has its rows and cells
// suppressed, since a browser reading the output drops them there, but their
// text still goes where the browser puts it.
func TestWrappersCellTextOfADroppedTableInAnIntegrationPointIsKept(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements(
			"svg", "foreignObject", "desc", "math", "mtext",
			"form", "tbody", "tr", "td", "p", "b", "div").
		ToFactory()
	for _, c := range [][2]string{
		{"<svg><foreignObject><table><form><tr><td>y</td></tr></table>",
			"<svg><foreignObject><form>y</form></foreignObject></svg>"},
		{"<svg><foreignObject><table><form>y<tr><td>z",
			"<svg><foreignObject><form>yz</form></foreignObject></svg>"},
		{"<svg><foreignObject><table><tbody><form><tr><td>y",
			"<svg><foreignObject><form>y</form></foreignObject></svg>"},
		{"<svg><foreignObject><table><tr><form><td>y</td></tr></table>z",
			"<svg><foreignObject><form>yz</form></foreignObject></svg>"},
		{"<svg><desc><table><form><tr><td>y",
			"<svg><desc><form>y</form></desc></svg>"},
		{"<math><mtext><table><form><tr><td>y</td></tr></table>",
			"<math><mtext><form>y</form></mtext></math>"},
		{"<svg><foreignObject><table><form><tr><td>y</td></tr></table>" +
			"</foreignObject></svg><p>after</p>",
			"<svg><foreignObject><form>y</form></foreignObject></svg>" +
				"<p>after</p>"},
		{"<svg><foreignObject><table><form action=x onsubmit=alert(1)>" +
			"<tr><td><p>para</p></td></tr></table>",
			"<svg><foreignObject><form><p>para</p></form></foreignObject></svg>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
	// Outside an integration point the parts themselves survive, as before.
	assertRoundTripAndBalanced(t, p, "<div><table><form><tr><td>y</td></tr></table>",
		"<div><form><tbody><tr><td>y</td></tr></tbody></form></div>")
	// A table the policy keeps is unchanged.
	tables := NewHtmlPolicyBuilder().
		AllowElements("svg", "foreignObject", "table", "form", "tbody", "tr", "td").
		ToFactory()
	input := "<svg><foreignObject><table><form><tr><td>y</td></tr></table>"
	out := "<svg><foreignObject><table><form></form><tbody><tr><td>y" +
		"</td></tr></tbody></table></foreignObject></svg>"
	assertRoundTripAndBalanced(t, tables, input, out)
}

// TestWrappersTextAfterDroppedTableWithIgnoredSecondFormIsKept: an ignored second
// form must not make text after a dropped table vanish.
func TestWrappersTextAfterDroppedTableWithIgnoredSecondFormIsKept(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements(
			"svg", "foreignObject", "math", "mtext", "form", "tr", "td",
			"p", "b").
		AllowAttributes("id").OnElements("form").
		ToFactory()
	for _, c := range [][2]string{
		{"<svg><foreignObject><table><form id=a><tr><form id=r>" +
			"<td>y</td></tr></table>z",
			"<svg><foreignObject><form id=\"a\">yz</form></foreignObject></svg>"},
		{"<math><mtext><table><form id=a><tr><form id=r>" +
			"<td>y</td></tr></table>z",
			"<math><mtext><form id=\"a\">yz</form></mtext></math>"},
		{"<svg><foreignObject><table><form id=a><tr><form id=r></form>" +
			"<td>y</td></tr></table>z",
			"<svg><foreignObject><form id=\"a\"></form>yz" +
				"</foreignObject></svg>"},
		{"<svg><foreignObject><table><form id=a onsubmit=alert(1)>" +
			"<tr><form id=r onclick=alert(1)><td>" +
			"<p onclick=alert(1)>y<img src=x onerror=alert(1)></p>" +
			"</td></tr></table>z<script>alert(1)</script>",
			"<svg><foreignObject><form id=\"a\"><p>y</p>z</form>" +
				"</foreignObject></svg>"},
		{"<svg><foreignObject><table><form id=a><tr><form id=r>" +
			"<td><b>y</b></td></tr></table>z",
			"<svg><foreignObject><form id=\"a\"><b>y</b>z</form>" +
				"</foreignObject></svg>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
		if strings.Contains(p.Sanitize(c[0]), "alert") {
			t.Errorf("%q keeps its payload", c[0])
		}
	}
}

// TestWrappersIgnoredSecondFormDoesNotExposeDroppedTableParts: an ignored form
// must not expose parts of the table that contains it.
func TestWrappersIgnoredSecondFormDoesNotExposeDroppedTableParts(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements(
			"svg", "foreignObject", "desc", "math", "mtext", "form",
			"tbody", "tr", "td", "p", "b", "div").
		DisallowTextIn("form").
		ToFactory()
	for _, c := range [][2]string{
		{"<svg><foreignObject><table><form><table></form><form><thead>" +
			"<tr><td>tail</td></tr></thead></table>z",
			"<svg><foreignObject><form></form></foreignObject></svg>"},
		{"<table><template><form><p><math><label><caption><mtext>" +
			"<form><mtext><td>tail",
			"<form><p><math><mtext><mtext>tail</mtext></mtext></math>" +
				"</p></form>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
}

// TestWrappersRecognizedTagsAfterARunOfUnrecognizedTagsAreLinear: the policy
// keeps a logical entry for every element it drops, including unknown tags, and
// that stack is not bounded by the nesting limit.
func TestWrappersRecognizedTagsAfterARunOfUnrecognizedTagsAreLinear(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping the timing-sensitive linear run in short mode")
	}
	p := Sanitizers.BLOCKS.And(Sanitizers.FORMATTING).
		And(Sanitizers.LINKS).And(Sanitizers.TABLES)
	const n = 200_000
	unknowns := stringRepeatedTimes("<foo>", n)
	items := unknowns + stringRepeatedTimes("<li>", n)
	started := time.Now()
	if got, want := p.Sanitize(items),
		"<ul>"+stringRepeatedTimes("<li></li>", n)+"</ul>"; got != want {
		t.Errorf("list items after unknown tags: sanitize = %q..., want %q...",
			got[:100], want[:100])
	}
	if elapsed := time.Since(started); elapsed > 20*time.Second {
		t.Fatalf("sanitize took %s", elapsed)
	}
	options := stringRepeatedTimes("<my-widget>", n) +
		stringRepeatedTimes("<option>x</option>", n)
	started = time.Now()
	if got, want := p.Sanitize(options), stringRepeatedTimes("x", n); got != want {
		t.Errorf("options after unknown tags: sanitize = %q..., want %q...",
			got[:100], want[:100])
	}
	if elapsed := time.Since(started); elapsed > 20*time.Second {
		t.Fatalf("sanitize took %s", elapsed)
	}
	inputPolicy := NewHtmlPolicyBuilder().
		AllowElements("input").
		AllowWithoutAttributes("input").
		ToFactory()
	inputs := unknowns + stringRepeatedTimes("<input>", n)
	started = time.Now()
	if got, want := inputPolicy.Sanitize(inputs),
		stringRepeatedTimes("<input />", n); got != want {
		t.Errorf("select-exit starts after unknown tags: sanitize = %q..., want %q...",
			got[:100], want[:100])
	}
	if elapsed := time.Since(started); elapsed > 20*time.Second {
		t.Fatalf("sanitize took %s", elapsed)
	}
	// The scope check itself still answers as before, across a run of dropped
	// unknown tags: a form directly in a table is popped at once, one inside a
	// cell is an ordinary container.
	forms := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "form", "select", "option").
		ToFactory()
	assertRoundTripAndBalanced(t, forms,
		stringRepeatedTimes("<foo>", 300)+"<table><form>x<tr><td>y",
		"<table><form></form></table>x"+
			"<table><tbody><tr><td>y</td></tr></tbody></table>")
	assertRoundTripAndBalanced(t, forms,
		stringRepeatedTimes("<foo>", 300)+
			"<table><tr><td><select><form>x</form></select></td></tr></table>",
		"<table><tbody><tr><td><select><form>x</form></select></td></tr>"+
			"</tbody></table>")
}

// TestWrappersRetiredImpliedTableFormKeepsItsTextPolicy: item 3 of #492.  A form
// written in a table the balancer implied is inserted and popped by that table's
// rules, but a browser reading the input sees no table and leaves the form open.
func TestWrappersRetiredImpliedTableFormKeepsItsTextPolicy(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "form").
		DisallowTextIn("form").
		ToFactory()
	tableAndEmptyForm := "<table><tbody><form></form></tbody></table>"
	for _, c := range [][2]string{
		{"<tbody><form>B", tableAndEmptyForm},
		{"<tr><form>B", "<table><tbody><tr><form></form></tr></tbody></table>"},
		{"<colgroup><form>B", "<table><form></form></table>"},
		{"<thead><form>B", "<table><form></form></table>"},
		{"<tfoot><form>B", "<table><form></form></table>"},
		{"<caption><form>B", "<table><form></form></table>"},
		{"<th><form>B", "<table><tbody><tr><form></form></tr></tbody></table>"},
		{"<td><form>B",
			"<table><tbody><tr><td><form></form></td></tr></tbody></table>"},
		// A descendant the policy drops does not hide the form's gate.
		{"<tbody><form><p>B", tableAndEmptyForm},
		{"<tbody><form><my-widget>B", tableAndEmptyForm},
		// The form end restores the gate outside it; a stray row-group end does
		// not end the form a browser opened without a table.
		{"<tbody><form>B</form>C", tableAndEmptyForm + "C"},
		{"<tbody><form>B</tbody>C", tableAndEmptyForm},
		// Tags, attributes, raw-text bodies and encoded markup cannot use the
		// retired output context to surface hostile text or markup.
		{"<tbody><form action=javascript:alert(1) onsubmit=alert(2)>" +
			"B<script>alert(3)</script><img src=x onerror=alert(4)>" +
			"&lt;img src=x onerror=alert(5)&gt;", tableAndEmptyForm},
		// A table the author supplied is a negative control.
		{"<table><tbody><form>B", tableAndEmptyForm + "B"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
		if strings.Contains(p.Sanitize(c[0]), "alert") {
			t.Errorf("%q keeps its payload", c[0])
		}
	}

	// disallowTextIn applies to a named input element even when the policy drops
	// that element itself.
	droppedForm := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td").
		DisallowTextIn("form").
		ToFactory()
	assertRoundTripAndBalanced(t, droppedForm, "<tbody><form>B",
		"<table><tbody></tbody></table>")
	assertRoundTripAndBalanced(t, droppedForm, "<tbody><form>B</form>C",
		"<table><tbody></tbody></table>C")

	var discarded []string
	listener := tagCollector{tags: &discarded}
	if got := p.SanitizeWithListener("<tbody><form>B", listener, nil); got != tableAndEmptyForm {
		t.Errorf("sanitize behind a listener = %q, want %q", got, tableAndEmptyForm)
	}
	if len(discarded) != 0 {
		t.Errorf("discarded tags = %q, want none", discarded)
	}
}

// TestWrappersRetiredImpliedTableFormUsesTheNearestOutputTextPolicy: kept
// descendants and template contents retain their own text policy.
func TestWrappersRetiredImpliedTableFormUsesTheNearestOutputTextPolicy(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements(
			"table", "tbody", "tr", "td", "form", "template", "b",
			"div", "p", "select", "option", "object", "svg").
		DisallowTextIn("form").
		ToFactory()
	prefix := "<table><tbody><form></form></tbody></table>"
	for _, c := range [][2]string{
		{"<tbody><form><b>B</b>C", prefix + "<b>B</b>"},
		{"<tbody><form>B<b>x</b></form>C", prefix + "<b>x</b>C"},
		{"<tbody><form>B<b>x</form>y</b>C", prefix + "<b>xy</b>C"},
		// A retained template has a separate contents document: its text is not
		// direct text in the outer form, while C is.
		{"<tbody><form><template><b>B</b></template>C",
			"<table><tbody><form></form><template><b>B</b></template>" +
				"</tbody></table>"},
		{"<tbody><form><template><form>B</form>C</template>D",
			"<table><tbody><form></form><template><form></form>C</template>" +
				"</tbody></table>"},
		// An effective end tag may remove the form from the middle of the logical
		// policy stack without closing a retained descendant.
		{"<tbody><form><b>B</form>C</b>D", prefix + "<b>BC</b>D"},
		{"<tbody><form>B<svg></form></svg>D", prefix + "<svg></svg>D"},
		// A form end behind a real table or cell scope boundary is ignored.
		{"<tbody><form>A<table></form>B</table>C", prefix + "<table></table>"},
		{"<tbody><form>A<table><tr><td></form>B</td></tr></table>C",
			prefix + "<table><tbody><tr><td>B</td></tr></tbody></table>"},
		{"<tbody><form>A<my-widget><object></form>B</object>C",
			prefix + "<object>B</object>"},
		// Formatting around the implied table is still the nearest retained
		// output context for its text.
		{"<b><tbody><form>B</b>C", "<b>" + prefix + "B</b>"},
		// In select and template modes the input form does not establish this
		// retired context.
		{"<select><tbody><form>B</select>C", "<select>" + prefix + "BC</select>"},
		{"<template><tbody><form>B</template>C",
			"<template>" + prefix + "B</template>C"},
		// Closing the real input ancestor ends the logical form too.
		{"<div><tbody><form>B</div>C</div>D", "<div>" + prefix + "</div>CD"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}

	droppedTemplate := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "form").
		DisallowTextIn("form").
		ToFactory()
	assertRoundTripAndBalanced(t, droppedTemplate,
		"<tbody><form><template>B</template>C", prefix)

	textAllowed := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "form").
		ToFactory()
	assertRoundTripAndBalanced(t, textAllowed, "<tbody><form>B", prefix+"B")

	droppedAncestor := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "form", "b").
		DisallowTextIn("form").
		ToFactory()
	assertRoundTripAndBalanced(t, droppedAncestor,
		"<b><div><tbody><form>A</div>B</b>C", "<b>"+prefix+"AB</b>C")
	assertRoundTripAndBalanced(t, droppedAncestor,
		"<select><tbody><form>B</select>C", prefix+"BC")
	// The parser-context check is not a text gate: an explicit select end or a
	// select-exit start makes the following form effective again.
	assertRoundTripAndBalanced(t, droppedAncestor,
		"<select><tbody></select><form>B</form>C", prefix+"C")
	assertRoundTripAndBalanced(t, droppedAncestor,
		"<select><tbody><input><form>B</form>C",
		"<table><tbody></tbody></table><form></form>C")
	assertRoundTripAndBalanced(t, droppedAncestor,
		"<select><tbody><select><form>B</form>C",
		"<table><tbody></tbody></table><form></form>C")
	assertRoundTripAndBalanced(t, droppedAncestor,
		"<template><tbody><form>B</template>C", prefix+"BC")
}

// TestWrappersRetiredImpliedTableFormTextIsLinear: the retired form's ordinary
// stack gate makes each text run constant-time.
func TestWrappersRetiredImpliedTableFormTextIsLinear(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping the timing-sensitive linear run in short mode")
	}
	p := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "form").
		DisallowTextIn("form").
		ToFactory()
	const n = 600_000
	input := "<tbody><form>B" + stringRepeatedTimes("<zz>t", n)
	started := time.Now()
	if got, want := p.Sanitize(input),
		"<table><tbody><form></form></tbody></table>"; got != want {
		t.Errorf("sanitize = %q..., want %q", got[:100], want)
	}
	if elapsed := time.Since(started); elapsed > 20*time.Second {
		t.Fatalf("sanitize took %s", elapsed)
	}
}

// TestWrappersTablePartTextFollowsTheGateOfWhereItLands: a table part that
// produces no browser node, whether the policy suppresses it or it is serialized
// outside a physical table, sends its text to the nearest real output element.
func TestWrappersTablePartTextFollowsTheGateOfWhereItLands(t *testing.T) {
	base := NewHtmlPolicyBuilder().
		AllowElements(
			"svg", "foreignObject", "desc", "math", "mtext",
			"form", "tbody", "tr", "td", "p", "b", "div")
	noTextInForms := base.DisallowTextIn("form").ToFactory()
	issueInput := "<ul><mtext><option><Svg></select><FORM><td>hidden"
	for _, c := range [][2]string{
		{issueInput,
			"<mtext><svg></svg><form><tbody><tr><td></td></tr></tbody>" +
				"</form></mtext>"},
		{"<form><td>hidden", "<form><tbody><tr><td></td></tr></tbody></form>"},
		{"<form><td><b>shown</b>hidden",
			"<form><tbody><tr><td><b>shown</b></td></tr></tbody></form>"},
		// A foreign element with the same local name is a real container.
		{"<form><svg><tbody>shown</tbody></svg>hidden",
			"<form><svg><tbody>shown</tbody></svg></form>"},
		{"<svg><foreignObject><table><form><tr><td>y",
			"<svg><foreignObject><form></form></foreignObject></svg>"},
		{"<svg><foreignObject><table><form><tr><td><p>y</p>z",
			"<svg><foreignObject><form><p>y</p></form></foreignObject></svg>"},
		{"<math><mtext><table><form><tr><td>y</td></tr></table>",
			"<math><mtext><form></form></mtext></math>"},
		{"<svg><foreignObject><table><form><tr><td><b>y</b>",
			"<svg><foreignObject><form><b>y</b></form></foreignObject></svg>"},
		// These tags are serialized, but a browser ignores them without a physical
		// table, so their text lands directly in the form.
		{"<div><table><form><tr><td>y",
			"<div><form><tbody><tr><td></td></tr></tbody></form></div>"},
		{"<form>y<b>z</b></form>", "<form><b>z</b></form>"},
		// Reduced probe cases: bare table parts must not move later text on a
		// second pass.
		{"<th>tail", "<tbody><tr></tr></tbody>tail"},
		{"<tr><hr><foreignObject>tail",
			"<tbody><tr></tr></tbody><foreignObject>tail</foreignObject>"},
	} {
		assertRoundTripAndBalanced(t, noTextInForms, c[0], c[1])
	}
	// So is a cell when the output has a physical table for it.
	physicalTable := NewHtmlPolicyBuilder().
		AllowElements("form", "table", "tbody", "tr", "td").
		DisallowTextIn("form").
		ToFactory()
	assertRoundTripAndBalanced(t, physicalTable,
		"<form><table><td>shown</td></table>hidden",
		"<form><table><tbody><tr><td>shown</td></tr></tbody></table></form>")
	renamed := NewHtmlPolicyBuilder().
		AllowElements("form", "tbody", "tr", "td", "div").
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "div", attrs, true
			}), "table").
		AllowAttributes("id").OnElements("form").
		ToFactory()
	assertRoundTripAndBalanced(t, renamed,
		"<table><form id=a></form><tr><td>y</td></tr></table>",
		"<div><form id=\"a\"></form>y</div>")
	// A part that writes no tag still applies its own gate.
	noTextInCells := NewHtmlPolicyBuilder().
		AllowElements("svg", "foreignObject", "form", "tbody", "tr", "td", "div").
		DisallowTextIn("td").
		ToFactory()
	assertRoundTripAndBalanced(t, noTextInCells,
		"<svg><foreignObject><table><form><tr><td>y",
		"<svg><foreignObject><form></form></foreignObject></svg>")
	assertRoundTripAndBalanced(t, noTextInCells, "<div><table><form><tr><td>y",
		"<div><form><tbody><tr><td></td></tr></tbody></form></div>")
	assertRoundTripAndBalanced(t, noTextInCells, "<template><form><tbody><form>tail",
		"<form><tbody></tbody>tail</form>")

	renamedPart := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "div", attrs, true
			}), "td").
		ToFactory()
	assertRoundTripAndBalanced(t, renamedPart, "<td>shown", "<div>shown</div>")
}

// TestWrappersQueuedFormattingIsForgottenByItsEndTagOrByANewLink: a formatting
// element closed with an earlier container is queued to resume around later
// content, as a browser reconstructs its active formatting elements.  A browser
// also drops such an element from that list when its own end tag arrives, and
// drops a link when the next link starts, so neither is reconstructed
// afterwards; the queue now forgets them too.
func TestWrappersQueuedFormattingIsForgottenByItsEndTagOrByANewLink(t *testing.T) {
	blocks := Sanitizers.BLOCKS.And(Sanitizers.FORMATTING)
	assertRoundTripAndBalanced(t, blocks, "<math><b>x</math></b><li>y</li>",
		"<b>x</b><ul><li>y</li></ul>")
	assertRoundTripAndBalanced(t, blocks, "<math><b>x</math><li>y</li></b>z",
		"<b>x</b><ul><li><b>y</b></li><li>z</li></ul>")
	p := NewHtmlPolicyBuilder().
		AllowElements("foo", "b", "i", "div", "p", "ul", "li", "a").
		AllowAttributes("href").OnElements("a").
		AllowStandardUrlProtocols().
		ToFactory()
	for _, c := range [][2]string{
		{"<foo><b>x</foo></b>y", "<foo><b>x</b></foo>y"},
		{"<div><b>x</div></b><p>y</p>", "<div><b>x</b></div><p>y</p>"},
		{"<foo><a href=x>x</foo><li><a href=y>y</a>z",
			"<foo><a href=\"x\">x</a></foo><ul><li><a href=\"y\">y</a>z</li>" +
				"</ul>"},
		// An end tag for another element leaves the queue alone.
		{"<foo><b>x</foo></i>y", "<foo><b>x</b></foo><b>y</b>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
}
