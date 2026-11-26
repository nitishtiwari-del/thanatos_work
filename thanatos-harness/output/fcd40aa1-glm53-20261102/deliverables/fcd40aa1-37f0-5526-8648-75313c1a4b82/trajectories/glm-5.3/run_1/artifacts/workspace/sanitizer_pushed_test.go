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

// Tests for formatting elements and content pushed out of a table, carried
// over from the original's HtmlSanitizerTest.  The browser-parse comparisons the
// original makes with nu.validator's parser have no counterpart here; the
// sanitized output and idempotence assertions carry the behaviour.

package htmlsanitizer

import (
	"strings"
	"testing"
)

// tbTablePolicy is the table policy the original's table tests sanitize with.
func tbTablePolicy() *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElements(
			"table", "caption", "thead", "tbody", "tfoot", "tr", "td", "th",
			"div", "p", "span").
		AllowAttributes("class").OnElements("table", "div").
		AllowWithoutAttributes("span").
		ToFactory()
}

// TestFormattingLinkInsideCellInsideLinkKeepsTheTableTogether: a link inside a
// table cell inside a link stays where it is: a browser clears its active
// formatting elements to a marker on entering the cell, so the inner a does not
// end the outer one (#333).
func TestFormattingLinkInsideCellInsideLinkKeepsTheTableTogether(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("a", "table", "tbody", "tr", "td", "th", "caption").
		AllowAttributes("href").OnElements("a").
		AllowUrlProtocols("http").
		ToFactory()
	input := "<table><tr><td><a href=\"http://b.example\">" +
		"<table><tbody>" +
		"<tr><td><a href=\"http://b.example\">11111</a></td></tr>" +
		"<tr><td><a href=\"http://b.example\">22222</a></td></tr>" +
		"</tbody></table></a></td></tr></table>"
	out := p.Sanitize(input)

	want := "<table><tbody><tr><td><a href=\"http://b.example\">" +
		"<table><tbody>" +
		"<tr><td><a href=\"http://b.example\">11111</a></td></tr>" +
		"<tr><td><a href=\"http://b.example\">22222</a></td></tr>" +
		"</tbody></table></a></td></tr></tbody></table>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
}

// TestFormattingDroppedFormattingMarkersDoNotProtectNestedLinks: a formatting
// marker matters only when the policy keeps it in output.
func TestFormattingDroppedFormattingMarkersDoNotProtectNestedLinks(t *testing.T) {
	expected := "<a href=\"u\" rel=\"nofollow\"></a>" +
		"<a href=\"v\" rel=\"nofollow\">x</a>y"
	for _, marker := range []string{
		"applet", "caption", "marquee", "object", "td", "template", "th",
	} {
		input := "<a href=u><" + marker + "><a href=v>x</a></" + marker + ">y</a>"
		out := Sanitizers.LINKS.Sanitize(input)
		if out != expected {
			t.Errorf("%s: sanitize = %q, want %q", marker, out, expected)
		}
		if again := Sanitizers.LINKS.Sanitize(out); again != out {
			t.Errorf("%s: sanitize of the output = %q, want %q", marker, again, out)
		}
	}
}

// TestFormattingKeptFormattingMarkerStillProtectsNestedLinks: a marker that
// survives policy still permits the browser's nested links.
func TestFormattingKeptFormattingMarkerStillProtectsNestedLinks(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("a", "marquee").
		AllowAttributes("href").OnElements("a").
		ToFactory()
	input := "<a href=u><marquee><a href=v>x</a></marquee>y</a>"
	out := p.Sanitize(input)

	want := "<a href=\"u\"><marquee><a href=\"v\">x</a></marquee>y</a>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestFormattingRenamedElementsDetermineFormattingMarkerScope: marker scope
// follows an element policy's output name, not its input.
func TestFormattingRenamedElementsDetermineFormattingMarkerScope(t *testing.T) {
	awayFromMarker := NewHtmlPolicyBuilder().
		AllowElements("a", "div").
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "div", attrs, true
			}), "marquee").
		AllowAttributes("href").OnElements("a").
		ToFactory()
	renamedAway := awayFromMarker.Sanitize(
		"<a href=u><marquee><a href=v>x</a></marquee>y</a>")
	want := "<a href=\"u\"><div></div></a><a href=\"v\">x</a>y"
	if renamedAway != want {
		t.Errorf("sanitize = %q, want %q", renamedAway, want)
	}
	if again := awayFromMarker.Sanitize(renamedAway); again != renamedAway {
		t.Errorf("sanitize of the output = %q, want %q", again, renamedAway)
	}

	intoMarker := NewHtmlPolicyBuilder().
		AllowElements("a", "marquee").
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "marquee", attrs, true
			}), "div").
		AllowAttributes("href").OnElements("a").
		ToFactory()
	renamedInto := intoMarker.Sanitize(
		"<a href=u><div><a href=v>x</a></div>y</a>")
	want = "<a href=\"u\"><marquee><a href=\"v\">x</a></marquee>y</a>"
	if renamedInto != want {
		t.Errorf("sanitize = %q, want %q", renamedInto, want)
	}
	if again := intoMarker.Sanitize(renamedInto); again != renamedInto {
		t.Errorf("sanitize of the output = %q, want %q", again, renamedInto)
	}
}

// TestPushedContentPushedOutOfATableIsClosedWhenTheTableResumes: a browser puts
// content that cannot go inside a table in front of the table and keeps the
// table open, so that the next row pops the content and carries on in the same
// table (#342).
func TestPushedContentPushedOutOfATableIsClosedWhenTheTableResumes(t *testing.T) {
	p := tbTablePolicy()
	input := "<table><div>x<tr><td>y</td></tr></div></table>tail"
	out := p.Sanitize(input)

	want := "<table></table><div>x</div>" +
		"<table><tbody><tr><td>y</td></tr></tbody></table>tail"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestPushedRowsAfterPushedOutContentContinueInANewTable: the shape reported in
// #342: the table had rows before the content and attributes of its own.  The
// rows before stay in the first table, and the table written again for the rows
// after has no attributes, as a formatting element written again after being
// closed has none.
func TestPushedRowsAfterPushedOutContentContinueInANewTable(t *testing.T) {
	p := tbTablePolicy()
	input := "<table class=t><tbody><tr><td>a</td></tr>" +
		"<div class=d>x<tr><td>y</td></tr></div></table>tail"
	out := p.Sanitize(input)

	want := "<table class=\"t\"><tbody><tr><td>a</td></tr></tbody></table>" +
		"<div class=\"d\">x</div>" +
		"<table><tbody><tr><td>y</td></tr></tbody></table>tail"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestPushedContentNestsUntilATablePartArrives: content pushed out of a table
// nests as usual until a part of the table arrives, which closes all of it.
func TestPushedContentNestsUntilATablePartArrives(t *testing.T) {
	p := tbTablePolicy()
	input := "<table><div><p>x<span>s<tr><td>y</td></tr></span>t</div>u" +
		"</table>v"
	out := p.Sanitize(input)

	want := "<table></table><div><p>x<span>s</span></p></div>" +
		"<table><tbody><tr><td>y</td></tr></tbody></table>tuv"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestPushedEndTagBelowAPushedOutTableIsIgnoredWhileItIsOpen: a browser keeps
// the table open below the content it pushed out, so an end tag for an element
// enclosing the table is ignored meanwhile.
func TestPushedEndTagBelowAPushedOutTableIsIgnoredWhileItIsOpen(t *testing.T) {
	p := tbTablePolicy()
	input := "<div><table><span>x</div>y</table>z"
	out := p.Sanitize(input)

	want := "<div><table></table><span>xy</span>z</div>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestPushedTableEndTagEndsPushedOutContent: the table's own end tag ends the
// content pushed out of it.
func TestPushedTableEndTagEndsPushedOutContent(t *testing.T) {
	p := tbTablePolicy()
	out := p.Sanitize("<table><div>x</table>tail")

	if want := "<table></table><div>x</div>tail"; out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestPushedTableInsidePushedOutContentReplacesTheOpenTable: a table arriving
// inside pushed-out content pops the open table in a browser and takes its
// place, rather than nesting in the content; and with tables pushed out at two
// levels, a row returns to the nearest.
func TestPushedTableInsidePushedOutContentReplacesTheOpenTable(t *testing.T) {
	p := tbTablePolicy()
	input := "<table><div>x<table><tr><td>y</td></tr></table>tail"
	out := p.Sanitize(input)
	want := "<table></table><div>x</div>" +
		"<table><tbody><tr><td>y</td></tr></tbody></table>tail"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}

	nested := "<table><div>x<table><span>y<tr><td>z</td></tr></table>" +
		"</div>w</table>v"
	out = p.Sanitize(nested)
	want = "<table></table><div>x</div><table></table><span>y</span>" +
		"<table><tbody><tr><td>z</td></tr></tbody></table>wv"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestPushedEveryTablePartReturnsToThePushedOutTable: every part of a table
// brings the pushed-out table back.
func TestPushedEveryTablePartReturnsToThePushedOutTable(t *testing.T) {
	p := tbTablePolicy()
	for _, c := range [][2]string{
		{"<caption>c</caption>", "<caption>c</caption>"},
		{"<thead><tr><th>h</th></tr></thead>", "<thead><tr><th>h</th></tr></thead>"},
		{"<tbody><tr><td>y</td></tr></tbody>", "<tbody><tr><td>y</td></tr></tbody>"},
		{"<tr><td>y</td></tr>", "<tbody><tr><td>y</td></tr></tbody>"},
		{"<td>y</td>", "<tbody><tr><td>y</td></tr></tbody>"},
		{"<th>h</th>", "<tbody><tr><th>h</th></tr></tbody>"},
	} {
		input := "<table><div>x" + c[0] + "</table>"
		out := p.Sanitize(input)
		want := "<table></table><div>x</div><table>" + c[1] + "</table>"
		if out != want {
			t.Errorf("%s: sanitize = %q, want %q", c[0], out, want)
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%s: sanitize of the output = %q, want %q", c[0], again, out)
		}
	}
}

// TestPushedForeignTablePartsDoNotReturnToAPushedOutTable: table-part names in
// SVG and MathML stay in foreign content.  At an HTML integration point the same
// names do use HTML rules and still return to the table.
func TestPushedForeignTablePartsDoNotReturnToAPushedOutTable(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements(
			"b", "caption", "colgroup", "table", "thead", "tbody",
			"tr", "td", "div", "svg", "g", "textArea", "foreignObject",
			"math", "mrow", "mtext").
		ToFactory()
	input := "<table><svg><g><tr><td>s</td></tr>" +
		"<textArea><tr><td>t</td></tr></textArea></g></svg>" +
		"<math><mrow><tr><td>m</td></tr></mrow></math>" +
		"<tr><td>h</td></tr></table>tail"
	out := p.Sanitize(input)

	want := "<table></table><svg><g><tr><td>s</td></tr>" +
		"<textArea><tr><td>t</td></tr></textArea></g></svg>" +
		"<math><mrow><tr><td>m</td></tr></mrow></math>" +
		"<table><tbody><tr><td>h</td></tr></tbody></table>tail"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}

	for _, integrationPoint := range [][2]string{
		{"<svg><foreignObject>", "</foreignObject></svg>"},
		{"<math><mtext>", "</mtext></math>"},
	} {
		input = "<table><div>" + integrationPoint[0] +
			"<tr><td>i</td></tr>" + integrationPoint[1] +
			"<tr><td>h</td></tr></table>tail"
		out = p.Sanitize(input)
		if again := p.Sanitize(out); again != out {
			t.Errorf("%s: sanitize of the output = %q, want %q",
				integrationPoint[0], again, out)
		}
	}

	// An emitted HTML breakout leaves the rendered foreign root before the
	// table is written again.  Its later end tag must not close that table in
	// the policy's stack and strand the following section outside it.
	input = "<table><svg><b><thead></svg>" +
		"<tbody><tr><td>y</td></tr></table>tail"
	out = p.Sanitize(input)
	want = "<table></table><svg><b></b></svg>" +
		"<table><thead></thead><tbody><tr><td><b>y</b></td></tr>" +
		"</tbody></table><b>tail</b>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}

	// A stray table end tag cannot lose foreign context and send a later
	// table part back into the pushed-out table.
	foreign := "<table><svg><colgroup></thead>" +
		"<caption>c</caption></colgroup></svg>" +
		"<tr><td>y</td></tr></table>tail"
	out = p.Sanitize(foreign)
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestPushedLiteralContentInPushedOutTableContent: raw-text and RCDATA elements
// stay bounded by a pushed-out run.
func TestPushedLiteralContentInPushedOutTableContent(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements(
			"table", "tbody", "tr", "td", "div", "span", "style",
			"script", "textarea", "noscript").
		AllowTextIn("style", "script", "noscript").
		ToFactory()
	input := "<table><textarea>&lt;tr&gt;</textarea><div>" +
		"<style>x{}</style><script>x()</script>" +
		"<noscript><span>n</span></noscript></div>" +
		"<tr><td>y</td></tr></table>tail"
	out := p.Sanitize(input)

	want := "<table></table><textarea>&lt;tr&gt;</textarea><div>" +
		"<style>x{}</style><script>x()</script>" +
		"<noscript>n</noscript></div>" +
		"<table><tbody><tr><td>y</td></tr></tbody></table>tail"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestPushedTableStructureIsSuppressedUnderRenamedReopenedTable: a policy may
// drop or rename the attribute-free table written when table content resumes.
// A renamed synthetic table and its row structure cannot safely be emitted, but
// allowed cell text still survives.
func TestPushedTableStructureIsSuppressedUnderRenamedReopenedTable(t *testing.T) {
	input := "<table class=t><div>x<tr><td>" +
		"a&lt;/script&gt;&lt;svg onload=x&gt;b" +
		"</td></tr></table>tail"
	replacements := []string{
		"", "div", "tbody", "tr", "td", "caption", "colgroup", "col",
		"br", "select", "option", "script", "style", "textarea",
		"noscript", "xmp", "plaintext", "iframe", "svg", "math",
	}
	for _, c := range replacements {
		p := NewHtmlPolicyBuilder().
			AllowElementsWithPolicy(FuncElementPolicy(
				func(elementName string, attrs []string) (string, []string, bool) {
					if len(attrs) == 0 {
						return c, nil, c != ""
					}
					return elementName, attrs, true
				}), "table").
			AllowElements("tbody", "tr", "td", "div").
			AllowAttributes("class").OnElements("table").
			AllowTextIn("table").
			ToFactory()
		out := p.Sanitize(input)

		want := "<table class=\"t\"></table><div>x</div>" +
			"a&lt;/script&gt;&lt;svg onload&#61;x&gt;btail"
		if out != want {
			t.Errorf("%s: sanitize = %q, want %q", c, out, want)
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%s: sanitize of the output = %q, want %q", c, again, out)
		}
		if withListener := p.SanitizeWithListener(input, noopChangeListener{}, nil); withListener != out {
			t.Errorf("%s: sanitize behind a listener = %q, want %q", c, withListener, out)
		}
	}
}

// TestPushedPushedOutLinkIsNotResumedAroundAnotherLink: a link pushed out of a
// table is closed when the table resumes, and is not written again around
// another link or inside one: nested links do not survive a browser's parse.
func TestPushedPushedOutLinkIsNotResumedAroundAnotherLink(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "a").
		AllowAttributes("href").OnElements("a").
		AllowWithoutAttributes("a").
		ToFactory()
	input := "<table><a href=u>x<tr><td><a href=v>y</a>z</td></tr></table>w"
	out := p.Sanitize(input)

	want := "<table></table><a href=\"u\">x</a>" +
		"<table><tbody><tr><td><a href=\"v\">y</a>z</td></tr></tbody>" +
		"</table>w"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
	want = "<table></table>x<table><tbody><tr><td>y</td></tr></tbody></table>"
	if got := p.Sanitize("<table>x<tr><td>y</td></tr></table>"); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestPushedReturnToAPushedOutTableStopsAtATableScopeBoundary: a browser looks
// for the table to return to within table scope only, so a table or row inside a
// template in the pushed-out content stays in the template, and the pushed-out
// table waits for a part arriving outside it.
func TestPushedReturnToAPushedOutTableStopsAtATableScopeBoundary(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "div", "template").
		ToFactory()
	out := p.Sanitize(
		"<table><div><template><table><tr><td>y</td></tr></table></template>" +
			"z</div>w<tr><td>v</td></tr></table>u")

	want := "<table></table><div><template>" +
		"<table><tbody><tr><td>y</td></tr></tbody></table></template>z</div>w" +
		"<table><tbody><tr><td>v</td></tr></tbody></table>u"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestPushedContentIsJudgedByWhatHoldsTheTable: content is judged by what holds
// the table it was pushed out of, since that is where a browser puts it.  An
// element that cannot hold the content closes instead of nesting it.
func TestPushedContentIsJudgedByWhatHoldsTheTable(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "h1", "button").
		ToFactory()
	heading := p.Sanitize(
		"<h1><table><tr><td>a</td></tr><h1>b</h1></table>")
	want := "<h1><table><tbody><tr><td>a</td></tr></tbody></table></h1>" +
		"<h1>b</h1>"
	if heading != want {
		t.Errorf("sanitize = %q, want %q", heading, want)
	}
	if again := p.Sanitize(heading); again != heading {
		t.Errorf("sanitize of the output = %q, want %q", again, heading)
	}

	button := p.Sanitize(
		"<button><table><tr><td>a</td></tr><button>b</button></table>")
	want = "<button><table><tbody><tr><td>a</td></tr></tbody></table></button>" +
		"<button>b</button>"
	if button != want {
		t.Errorf("sanitize = %q, want %q", button, want)
	}
	if again := p.Sanitize(button); again != button {
		t.Errorf("sanitize of the output = %q, want %q", again, button)
	}
}

// TestPushedContentBesideAPushedOutTableStillGetsItsImpliedWrapper: content gets
// the elements a browser would imply around it there: an option needs its select
// whether or not a table was pushed out of the way.
func TestPushedContentBesideAPushedOutTableStillGetsItsImpliedWrapper(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "select", "option").
		ToFactory()
	out := p.Sanitize("<table>x<option>o</option></table>z")

	want := "<table></table>x<select><option>o</option></select>z"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestPushedTextAfterAPushedOutTableSurvivesAContainerThatCannotHoldIt: text
// that follows a pushed-out table reaches the output even where the element
// holding the table cannot hold text.  The row after a column closes the
// colgroup and continues in the existing table (#483), and tail survives.
func TestPushedTextAfterAPushedOutTableSurvivesAContainerThatCannotHoldIt(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("table", "colgroup", "col", "tbody", "tr", "td").
		ToFactory()
	out := p.Sanitize("<table><col><tr><td>a</td></tr>tail</table>")

	want := "<table><colgroup><col /></colgroup>" +
		"<tbody><tr><td>a</td></tr></tbody></table>tail"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestPushedACellReturningToAPushedOutSectionDoesNotOpenANewTable: a cell
// returning to a pushed-out table lands in the table, not in a fresh one.
func TestPushedACellReturningToAPushedOutSectionDoesNotOpenANewTable(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("table", "thead", "tfoot", "tbody", "tr", "td", "th").
		ToFactory()
	head := p.Sanitize("<table><thead>x<td>y</td></table>tail")
	want := "<table><thead></thead></table>x" +
		"<table><tbody><tr><td>y</td></tr></tbody></table>tail"
	if head != want {
		t.Errorf("sanitize = %q, want %q", head, want)
	}
	if again := p.Sanitize(head); again != head {
		t.Errorf("sanitize of the output = %q, want %q", again, head)
	}

	foot := p.Sanitize("<table><tfoot>x<th>h</th></table>tail")
	want = "<table><tfoot></tfoot></table>x" +
		"<table><tbody><tr><th>h</th></tr></tbody></table>tail"
	if foot != want {
		t.Errorf("sanitize = %q, want %q", foot, want)
	}
	if again := p.Sanitize(foot); again != foot {
		t.Errorf("sanitize of the output = %q, want %q", again, foot)
	}
}

// TestPushedLinkIsNotResumedAroundAnotherLinkWithoutATable: the rule that a link
// is not written again around or inside another link is not about tables: an end
// tag that closes the element a link was misnested in queues the link for
// resumption, and resuming it around the next link used to produce nested links.
func TestPushedLinkIsNotResumedAroundAnotherLinkWithoutATable(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("div", "p", "a").
		AllowAttributes("href").OnElements("a").
		AllowUrlProtocols("http").
		AllowWithoutAttributes("a").
		ToFactory()
	out := p.Sanitize("<div><a href=http://u>x</div><a href=http://v>y")
	want := "<div><a href=\"http://u\">x</a></div><a href=\"http://v\">y</a>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}

	nested := p.Sanitize("<div><a href=http://u>x<p><a href=http://v>y</a></p></a>")
	want = "<div><a href=\"http://u\">x<p></p></a>" +
		"<a href=\"http://v\">y</a></div>"
	if nested != want {
		t.Errorf("sanitize = %q, want %q", nested, want)
	}
	if again := p.Sanitize(nested); again != nested {
		t.Errorf("sanitize of the output = %q, want %q", again, nested)
	}
}

// TestPushedContentRespectsTheNestingLimit: pushed-out content is bounded by the
// nesting limit like any other.
func TestPushedContentRespectsTheNestingLimit(t *testing.T) {
	p := tbTablePolicy()
	var sb strings.Builder
	sb.WriteString("<table>")
	for i := 0; i < 300; i++ {
		sb.WriteString("<div>")
	}
	sb.WriteString("<tr><td>y</td></tr></table>z")
	out := p.Sanitize(sb.String())
	want := "</div><table><tbody><tr><td>y</td></tr></tbody></table>z"
	if !strings.HasSuffix(out, want) {
		t.Errorf("sanitize = %q..., want a suffix %q", out[len(out)-80:], want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestPushedRepeatedPushOutAndReturnDoesNotAccumulate: a table arriving beside a
// pushed-out table replaces it, so a long run of them leaves nothing behind.
func TestPushedRepeatedPushOutAndReturnDoesNotAccumulate(t *testing.T) {
	p := tbTablePolicy()
	var sb strings.Builder
	for i := 0; i < 300; i++ {
		sb.WriteString("<table><div>")
	}
	sb.WriteString("<tr><td>y</td></tr></table>z")
	out := p.Sanitize(sb.String())

	var expected strings.Builder
	for i := 0; i < 300; i++ {
		expected.WriteString("<table></table><div></div>")
	}
	expected.WriteString("<table><tbody><tr><td>y</td></tr></tbody></table>z")
	if out != expected.String() {
		t.Errorf("sanitize = %q..., want %q...",
			out[len(out)-120:], expected.String()[len(expected.String())-120:])
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}
