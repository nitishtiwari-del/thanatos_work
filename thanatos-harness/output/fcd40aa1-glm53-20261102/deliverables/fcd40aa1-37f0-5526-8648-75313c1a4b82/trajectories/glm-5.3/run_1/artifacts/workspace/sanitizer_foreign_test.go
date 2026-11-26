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

// Tests for foreign content, carried over from the original's
// HtmlSanitizerTest.  The browser-parse comparisons the original makes with
// nu.validator's parser have no counterpart here; the sanitized output and
// idempotence assertions carry the behaviour.

package htmlsanitizer

import (
	"testing"
)

// fcForeignContentPolicy is the foreign-content policy the original's tests
// sanitize with.
func fcForeignContentPolicy() *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElements(
			"svg", "math", "path", "g", "rect", "clipPath", "foreignObject",
			"desc", "annotation-xml", "textArea", "textarea", "mi", "mrow",
			"mglyph", "a", "div", "p", "font", "br", "style", "title",
			"cite", "kbd", "b", "h2", "form").
		AllowAttributes("width", "height", "viewBox").OnElements("svg").
		AllowAttributes("id", "opacity", "d").OnElements("path").
		AllowAttributes("href").OnElements("a").
		AllowAttributes("color").OnElements("font").
		AllowAttributes("encoding").OnElements("annotation-xml").
		AllowWithoutAttributes("font").
		AllowStandardUrlProtocols().
		ToFactory()
}

// TestForeignIssue189StrayQuoteInTag: issue #189.  A quote that does not
// directly follow an attribute name and '=' is part of an attribute name in the
// WHATWG tokenizer, so it must not pair with a later quote and swallow the rest
// of the document.
func TestForeignIssue189StrayQuoteInTag(t *testing.T) {
	for _, c := range [][2]string{
		{"<p>foo</p> <p class=\"test\" \"=\"\">bar</p> <p>baz</p>",
			"<p>foo</p> <p class=\"p-test\">bar</p> <p>baz</p>"},
		{"<p class=\"test\" \">bar</p> <p>baz</p>",
			"<p class=\"p-test\">bar</p> <p>baz</p>"},
		{"<p \"a>b\">c</p>", "<p>b&#34;&gt;c</p>"},
		{"<p class=\"x\"=\">y</p>", "<p class=\"p-x\">y</p>"},
		{"<p =\"x\">y</p>", "<p>y</p>"},
		{"<p / \"x\">y</p>", "<p>y</p>"},
		{"<p class=\"x\"/=\">y</p>", "<p class=\"p-x\">y</p>"},
		{"<p title/=\">y</p>", "<p>y</p>"},
		// Here the second quote does follow '=', so it begins a value that
		// never closes; browsers hit EOF inside the tag and drop everything
		// from it on, and so does the sanitizer (#410).
		{"<p>foo</p> <p class=\"test\" \"=\">bar</p> <p>baz</p>", "<p>foo</p> "},
	} {
		if got := testSanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignSelfClosingTagsInForeignContent: issue #122.  Browsers honor the
// self-closing flag on <svg/> and <math/>, and on most start tags inside them,
// where <path/> is a complete, empty element.
func TestForeignSelfClosingTagsInForeignContent(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		// The markup from the issue.
		{"<svg width=\"24\" height=\"24\" viewBox=\"0 0 24 24\">\n" +
			"    <path id=\"bounds\" opacity=\"0\" d=\"M0 0h24v24H0z\"/>\n" +
			"    <path d=\"M2 2\"/>\n" +
			"    <path d=\"M3 3\"/>\n" +
			"</svg>",
			"<svg width=\"24\" height=\"24\" viewBox=\"0 0 24 24\">\n" +
				"    <path id=\"bounds\" opacity=\"0\" d=\"M0 0h24v24H0z\"></path>\n" +
				"    <path d=\"M2 2\"></path>\n" +
				"    <path d=\"M3 3\"></path>\n" +
				"</svg>"},
		// What follows a self-closing tag is a sibling, not content.
		{"<svg><path d=\"M0 0\"/>text<path d=\"M1 1\"/></svg>",
			"<svg><path d=\"M0 0\"></path>text<path d=\"M1 1\"></path></svg>"},
		{"<svg><g><path d=\"M0 0\"/><rect/></g><path d=\"M1 1\"/></svg>",
			"<svg><g><path d=\"M0 0\"></path><rect></rect></g>" +
				"<path d=\"M1 1\"></path></svg>"},
		// Names that keep their case are foreign content too, and SVG's
		// textArea is not HTML's textarea.
		{"<svg><clipPath/><g/>x</svg>", "<svg><clipPath></clipPath><g></g>x</svg>"},
		{"<svg><textArea/>x</svg>", "<svg><textArea></textArea>x</svg>"},
		{"<math><mi/>x<mrow/>y</math>", "<math><mi></mi>x<mrow></mrow>y</math>"},
		// The flag is honored on <svg/> and <math/> themselves, anywhere.
		{"<svg/>x", "<svg></svg>x"},
		{"<SVG/>x", "<svg></svg>x"},
		{"<math/>x", "<math></math>x"},
		{"<svg><svg/><path d=\"M0 0\"/></svg>",
			"<svg><svg></svg><path d=\"M0 0\"></path></svg>"},
		// Only a solidus right before the '>' sets the flag.
		{"<svg><path d=M0 />x</svg>", "<svg><path d=\"M0\"></path>x</svg>"},
		{"<svg><path d=\"M0/>\"/>x</svg>",
			"<svg><path d=\"M0/&gt;\"></path>x</svg>"},
		// In an unquoted value the solidus is part of the value.
		{"<svg><path d=M0/>x</svg>", "<svg><path d=\"M0/\">x</path></svg>"},
		{"<svg><path d=/>x</svg>", "<svg><path d=\"/\">x</path></svg>"},
		{"<svg><path / >x</svg>", "<svg><path>x</path></svg>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignSelfClosingTagsOutsideForeignContent: issue #122.  In HTML content
// the self-closing flag means nothing on a non-void element, so outside svg and
// math nothing changes.
func TestForeignSelfClosingTagsOutsideForeignContent(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		{"<path d=\"M0 0\"/>x", "<path d=\"M0 0\">x</path>"},
		{"<p/>x", "<p>x</p>"},
		// Foreign content ends with the element that started it.
		{"<svg></svg><path d=\"M0 0\"/>x", "<svg></svg><path d=\"M0 0\">x</path>"},
		{"<svg><path/></svg><path d=\"M0 0\"/>x",
			"<svg><path></path></svg><path d=\"M0 0\">x</path>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignSelfClosingTagsThatBreakOutOfForeignContent: issue #122.  Browsers
// process the start tags that break out of foreign content as HTML, where the
// flag is ignored again; a void element is empty with or without it.
func TestForeignSelfClosingTagsThatBreakOutOfForeignContent(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		{"<svg><div/>x</svg>", "<svg><div>x</div></svg>"},
		{"<svg><p/>x</svg>", "<svg><p>x</p></svg>"},
		// <font> breaks out only with a color, face or size attribute.
		{"<svg><font color=\"red\"/>x</svg>", "<svg><font color=\"red\">x</font></svg>"},
		{"<svg><font/>x</svg>", "<svg><font></font>x</svg>"},
		{"<svg><br/>x</svg>", "<svg><br />x</svg>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignSelfClosingTagsAtHtmlIntegrationPoints: issue #457.  Start tags at
// integration points use the HTML rules.
func TestForeignSelfClosingTagsAtHtmlIntegrationPoints(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		{"<svg><foreignObject><path/>x</foreignObject></svg>",
			"<svg><foreignObject><path>x</path></foreignObject></svg>"},
		{"<svg><desc><path/>x</desc></svg>",
			"<svg><desc><path>x</path></desc></svg>"},
		{"<math><mi><path/>x</mi></math>", "<math><mi><path>x</path></mi></math>"},
		{"<math><annotation-xml encoding=text/html><path/>x" +
			"</annotation-xml></math>",
			"<math><annotation-xml encoding=\"text/html\"><path>x</path>" +
				"</annotation-xml></math>"},
		{"<math><mi><mglyph/>x</mi></math>", "<math><mi><mglyph></mglyph>x</mi></math>"},
		// A dropped object remains open under HTML rules, so its fallback text
		// stays suppressed.
		{"<svg><foreignObject><object/>hidden</foreignObject></svg>",
			"<svg><foreignObject></foreignObject></svg>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignForeignContentBreakoutUpdatesFollowingContext: issue #457.  A
// breakout token ends the surrounding foreign context.
func TestForeignForeignContentBreakoutUpdatesFollowingContext(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		{"<svg><p/><path/>x</svg>", "<svg><p><path>x</path></p></svg>"},
		{"<svg><p/>x<object/>hidden</svg>", "<svg><p>x</p></svg>"},
		{"<svg><font color=red /><path/>x</svg>",
			"<svg><font color=\"red\"><path>x</path></font></svg>"},
		{"<svg></p><path/>x</svg>", "<svg><path>x</path></svg>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignForeignContentEndTagsUpdateTheMatchingContext: issue #457.  Foreign
// end tags match against the open-element stack.
func TestForeignForeignContentEndTagsUpdateTheMatchingContext(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		{"<math></svg><mi/>x</math>", "<math><mi></mi>x</math>"},
		{"<svg><math></svg><path/>x", "<svg><math></math></svg><path>x</path>"},
		{"<math><svg></math><path/>x", "<math><svg></svg></math><path>x</path>"},
		{"<svg><math></math><path/>x</svg>",
			"<svg><math></math><path></path>x</svg>"},
		{"<svg><math></svg><object/>hidden", "<svg><math></math></svg>"},
		// The end tag of an HTML element that is open below a foreign element
		// closes both, and puts the parser back under the HTML rules.
		{"<math><mi><div><svg></div><path/>x</svg></div></mi></math>",
			"<math><mi><div><svg></svg></div><path>x</path></mi></math>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignEndTagsOfHtmlAncestorsEndForeignContent: issue #457.  An end tag
// that names none of the open foreign elements may close an HTML ancestor of the
// foreign root, which is not tracked.  The context is then unknown and the
// sanitizer falls back to the HTML rules, unless the browser would ignore the
// tag.
func TestForeignEndTagsOfHtmlAncestorsEndForeignContent(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		{"<div><svg></div><object/>hidden", "<div><svg></svg></div>"},
		{"<div><svg><path></div><object/>hidden",
			"<div><svg><path></path></svg></div>"},
		{"<p><svg></p><object/>hidden", "<p><svg></svg></p>"},
		{"<div><svg><path></div><path/>x",
			"<div><svg><path></path></svg></div><path>x</path>"},
		// An integration point is in the special category and stops the search
		// for the named element, so the tag is ignored and the content of the
		// integration point stays under the HTML rules.
		{"<div><svg><foreignObject></div><object/>hidden",
			"<div><svg><foreignObject></foreignObject></svg></div>"},
		{"<div><math><mi></div><object/>hidden",
			"<div><math><mi></mi></math></div>"},
		// The path is still empty and closes at once.  Where the tag balancer
		// then puts it is its own concern.
		{"<div><svg><foreignObject><div><svg></foreignObject>" +
			"<path/>x",
			"<div><svg><foreignObject><div><svg></svg></div></foreignObject>" +
				"<path></path>x</svg></div>"},
		// No HTML element is named svg or math, so a stray foreign end tag is
		// ignored rather than taken as closing an ancestor.
		{"<div><math></svg><mi/>x</math></div>",
			"<div><math><mi></mi>x</math></div>"},
		// A stray end tag that names nothing open is ignored by browsers, and
		// the self-closing flag is still honored after it.
		{"<svg></foo><path/>x</svg>", "<svg><path>x</path></svg>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignSelfClosingForeignLiteralContentNames: issue #457.  HTML raw-text
// and RCDATA modes do not apply to self-closing foreign elements that happen to
// have the same names.
func TestForeignSelfClosingForeignLiteralContentNames(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		{"<svg><title/>x</svg><p>after</p>",
			"<svg><title></title>x</svg><p>after</p>"},
		{"<svg><style/>x</svg><p>after</p>",
			"<svg><style></style>x</svg><p>after</p>"},
		{"<svg><textarea/>x</textarea></svg>",
			"<svg><textarea></textarea>x</svg>"},
		{"<math><textarea/>x</math><p>after</p>",
			"<math><textarea></textarea>x</math><p>after</p>"},
		// The dropped script closes before ordinary text, so that text survives.
		{"<svg><script/>visible</svg><p>after</p>",
			"<svg>visible</svg><p>after</p>"},
		{"<svg><plaintext/>visible</svg><p>after</p>",
			"<svg>visible</svg><p>after</p>"},
		// At an HTML integration point, the same name really is RCDATA and a
		// solidus does not close it.
		{"<svg><foreignObject><title/>x</title></foreignObject></svg>",
			"<svg><foreignObject><title>x</title></foreignObject></svg>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignRootIsNotWrappedOutsideTableModes: the balancer does not wrap
// content in a foreign root unless it must.
func TestForeignRootIsNotWrappedOutsideTableModes(t *testing.T) {
	names := []string{
		"ul", "li", "select", "option", "svg", "math", "mi", "table", "tbody",
		"tr", "td", "colgroup", "col", "b",
	}
	p := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		ToFactory()
	for _, c := range [][2]string{
		{"<ul><svg></svg></ul>", "<ul><svg></svg></ul>"},
		{"<ul><math></math></ul>", "<ul><math></math></ul>"},
		{"<ul><li><math><mi>x</mi></math></li></ul>",
			"<ul><li><math><mi>x</mi></math></li></ul>"},
		{"<b>x<svg>y</svg></b>", "<b>x<svg>y</svg></b>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
	// In a table mode the root is foster-parented in front of the table,
	// popping an open column group first.
	for _, c := range [][2]string{
		{"<table><svg>x</svg><tr><td>y",
			"<table></table><svg>x</svg>" +
				"<table><tbody><tr><td>y</td></tr></tbody></table>"},
		{"<table><colgroup><svg>x</svg><tr><td>y",
			"<table><colgroup></colgroup></table><svg>x</svg>" +
				"<table><tbody><tr><td>y</td></tr></tbody></table>"},
		{"<table><tr><svg>x</svg><td>y",
			"<table><tbody><tr></tr></tbody></table><svg>x</svg>" +
				"<table><tbody><tr><td>y</td></tr></tbody></table>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
	// A browser drops an svg inside a select, so these too are compared with
	// their own reparse only; the point is that they no longer grow.
	assertRoundTripAndBalanced(t, p, "<select><svg>", "<select><svg></svg></select>")
	assertRoundTripAndBalanced(t, p, "<select><math>", "<select><math></math></select>")
}

// TestForeignEndTagAfterBreakoutReachesOuterRoot: after an HTML breakout pops a
// nested foreign root, its end tag reaches the outer foreign root, as in a
// browser, rather than the nearest element that happens to share its name.
func TestForeignEndTagAfterBreakoutReachesOuterRoot(t *testing.T) {
	names := []string{"svg", "foreignObject", "i", "b"}
	p := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		ToFactory()
	input := "<svg><foreignObject><svg><i></i></svg><b>x</b></foreignObject></svg>y"
	expected := "<svg><foreignObject><svg><i></i></svg></foreignObject></svg><b>x</b>y"
	assertRoundTripAndBalanced(t, p, input, expected)
}

// TestForeignFormattingIsNotResumedInForeignContent: formatting closed by the
// end tag of an integration point stays queued while content is inserted under
// SVG or MathML rules, where a browser neither reconstructs it nor keeps a
// formatting start tag inside the foreign root, and resumes where HTML content
// is inserted again.
func TestForeignFormattingIsNotResumedInForeignContent(t *testing.T) {
	names := []string{
		"svg", "desc", "foreignObject", "g", "math", "mtext", "mrow", "b",
		"i", "p",
	}
	p := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		ToFactory()
	for _, c := range [][2]string{
		{"<svg><desc><b>x</desc><g>z</g></svg>w",
			"<svg><desc><b>x</b></desc><g>z</g></svg><b>w</b>"},
		{"<math><mtext><i>x</mtext><mrow>z</mrow></math>w",
			"<math><mtext><i>x</i></mtext><mrow>z</mrow></math><i>w</i>"},
		{"<svg><desc><b>x</desc><foreignObject>y</foreignObject></svg>",
			"<svg><desc><b>x</b></desc><foreignObject><b>y</b></foreignObject>" +
				"</svg>"},
		// A tag that breaks out of foreign content is inserted after the
		// browser pops the foreign nodes, so the formatting resumes for the
		// text inside it rather than in front of it.
		{"<svg><desc><b>x</desc><p>z</p></svg>",
			"<svg><desc><b>x</b></desc><p><b>z</b></p></svg>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
}
