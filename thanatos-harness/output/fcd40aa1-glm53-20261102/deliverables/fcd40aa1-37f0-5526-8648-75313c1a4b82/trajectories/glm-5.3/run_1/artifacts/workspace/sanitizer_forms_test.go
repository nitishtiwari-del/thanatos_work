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

// Tests for forms in and around tables, carried over from the original's
// HtmlSanitizerTest.  The browser-parse comparisons the original makes with
// nu.validator's parser have no counterpart here; the sanitized output and
// idempotence assertions carry the behaviour.

package htmlsanitizer

import (
	"testing"
)

// formTablePolicy is the policy the original's form tests sanitize with.
func formTablePolicy() *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElements(
			"table", "caption", "thead", "tbody", "tfoot", "tr", "td", "th",
			"form", "div", "template", "style", "script", "textarea",
			"noscript", "b", "strong", "a", "svg", "g", "foreignObject",
			"math", "mrow", "mtext").
		AllowAttributes("id").OnElements("form").
		AllowTextIn("style", "script", "noscript").
		ToFactory()
}

// tableFormReplacementPolicy renames or drops every form.
func tableFormReplacementPolicy(replacement string) *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(elementName string, attrs []string) (string, []string, bool) {
				return replacement, nil, replacement != ""
			}), "form").
		AllowElements(
			"table", "caption", "thead", "tbody", "tfoot", "tr", "td", "th",
			"div", "template", "style", "script", "textarea", "noscript",
			"svg", "math").
		AllowTextIn("form", "style", "script", "noscript").
		ToFactory()
}

// assertRoundTripAndBalanced checks the sanitized output, that sanitizing the
// output is a fixed point, that a listener does not change it, and that the
// policy's event stream is balanced, as the original's helper of the same name
// does apart from its browser-parse comparison.
func assertRoundTripAndBalanced(t *testing.T, p *PolicyFactory, input, expected string) {
	t.Helper()
	out := p.Sanitize(input)
	if out != expected {
		t.Errorf("%q: sanitize = %q, want %q", input, out, expected)
		return
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("%q: sanitize of the output = %q, want %q", input, again, out)
	}
	if withListener := p.SanitizeWithListener(input, noopChangeListener{}, nil); withListener != out {
		t.Errorf("%q: sanitize behind a listener = %q, want %q", input, withListener, out)
	}
	assertBalancedPolicyEvents(t, p, input)
	assertBalancedPolicyEvents(t, p, out)
}

// TestFormStartIsPoppedInTableModes: issue #484: a form inserted by the table
// modes is popped at once.
func TestFormStartIsPoppedInTableModes(t *testing.T) {
	p := formTablePolicy()
	for _, c := range [][2]string{
		{"<table><form><tr><td>y</td></tr></table>",
			"<table><form></form><tbody><tr><td>y</td></tr></tbody></table>"},
		{"<table><thead><form><tr><td>y</td></tr></thead></table>",
			"<table><thead><form></form><tr><td>y</td></tr></thead></table>"},
		{"<table><tbody><form><tr><td>y</td></tr></tbody></table>",
			"<table><tbody><form></form><tr><td>y</td></tr></tbody></table>"},
		{"<table><tfoot><form><tr><td>y</td></tr></tfoot></table>",
			"<table><tfoot><form></form><tr><td>y</td></tr></tfoot></table>"},
		{"<table><tr><form><td>y</td></tr></table>",
			"<table><tbody><tr><form></form><td>y</td></tr></tbody></table>"},
	} {
		out := p.Sanitize(c[0])
		if out != c[1] {
			t.Errorf("%q: sanitize = %q, want %q", c[0], out, c[1])
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%q: sanitize of the output = %q, want %q", c[0], again, out)
		}
	}
}

// TestFormTableFormDoesNotContainFollowingContent: the reported text and row are
// not children of the table-mode form.
func TestFormTableFormDoesNotContainFollowingContent(t *testing.T) {
	p := formTablePolicy()
	input := "<table><form id=f>x<tr><td>y</td></tr></table>tail"
	out := p.Sanitize(input)

	want := "<table><form id=\"f\"></form></table>x" +
		"<table><tbody><tr><td>y</td></tr></tbody></table>tail"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
	if withListener := p.SanitizeWithListener(input, noopChangeListener{}, nil); withListener != out {
		t.Errorf("sanitize behind a listener = %q, want %q", withListener, out)
	}
}

// TestFormFormsInCellsCaptionsAndTemplates: cells and captions use in-body form
// nesting; templates bound the scope.
func TestFormFormsInCellsCaptionsAndTemplates(t *testing.T) {
	p := formTablePolicy()
	for _, c := range [][2]string{
		{"<table><tr><td><form>x</form>y</td></tr></table>",
			"<table><tbody><tr><td><form>x</form>y</td></tr></tbody></table>"},
		{"<table><caption><form>x</form>y</caption></table>",
			"<table><caption><form>x</form>y</caption></table>"},
		{"<template><form>x</form></template>",
			"<template><form>x</form></template>"},
		{"<template><table><form><tr><td>y</td></tr></table></template>",
			"<template><table><form></form><tbody><tr><td>y</td></tr></tbody>" +
				"</table></template>"},
		{"<table><template><form>x</form></template>" +
			"<tr><td>y</td></tr></table>",
			"<table><template><form>x</form></template>" +
				"<tbody><tr><td>y</td></tr></tbody></table>"},
	} {
		out := p.Sanitize(c[0])
		if out != c[1] {
			t.Errorf("%q: sanitize = %q, want %q", c[0], out, c[1])
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%q: sanitize of the output = %q, want %q", c[0], again, out)
		}
	}
}

// TestFormTableFormsKeepBrowserFormPointerSemantics: the input form pointer stays
// set until an input end tag clears it.
func TestFormTableFormsKeepBrowserFormPointerSemantics(t *testing.T) {
	p := formTablePolicy()
	for _, c := range [][2]string{
		{"<table><form id=a><form id=b><tr><td>y</td></tr></table>",
			"<table><form id=\"a\"></form><tbody><tr><td>y</td></tr></tbody>" +
				"</table>"},
		{"<table><form id=a></form><form id=b><tr><td>y</td></tr></table>",
			"<table><form id=\"a\"></form><form id=\"b\"></form>" +
				"<tbody><tr><td>y</td></tr></tbody></table>"},
		{"<table><form id=a></table><form id=b>x",
			"<table><form id=\"a\"></form></table>x"},
		{"<form id=a><table><form id=b><tr><td>y</td></tr></table>" +
			"<form id=c>x",
			"<form id=\"a\"><table><tbody><tr><td>y</td></tr></tbody></table>" +
				"x</form>"},
		{"<table><form id=a><template></template><form id=b>" +
			"<tr><td>y</td></tr></table>",
			"<table><form id=\"a\"></form><template></template>" +
				"<tbody><tr><td>y</td></tr></tbody></table>"},
		{"<table><form id=a><template></template></form><form id=b>" +
			"<tr><td>y</td></tr></table>",
			"<table><form id=\"a\"></form><template></template>" +
				"<form id=\"b\"></form>" +
				"<tbody><tr><td>y</td></tr></tbody></table>"},
		{"<form id=a><table></form><form id=b>" +
			"<tr><td>y</td></tr></table>",
			"<form id=\"a\"><table><form></form><form id=\"b\"></form>" +
				"<tbody><tr><td>y</td></tr></tbody></table></form>"},
		{"<form id=a><table></form></table><div><form id=b>x",
			"<form id=\"a\"><table><form></form></table><div>" +
				"<form id=\"b\">x</form></div></form>"},
	} {
		out := p.Sanitize(c[0])
		if out != c[1] {
			t.Errorf("%q: sanitize = %q, want %q", c[0], out, c[1])
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%q: sanitize of the output = %q, want %q", c[0], again, out)
		}
	}
}

// TestFormDroppedAtNestingLimitDoesNotLatchThePointer: a form the nesting limit
// drops is not in the output, so it must not latch the form pointer.
func TestFormDroppedAtNestingLimitDoesNotLatchThePointer(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("form", "div").
		AllowWithoutAttributes("form", "div").
		ToFactory()
	// At depth 255 the form fits, sets the pointer as a browser would, and the
	// later form is ignored for it.  From 256 on the form is dropped at the
	// limit, so the pointer stays clear and the later form is kept.
	fits := p.Sanitize(
		stringRepeatedTimes("<div>", 255) + "<form>a" +
			stringRepeatedTimes("</div>", 255) + "<form>b</form>")
	want := stringRepeatedTimes("<div>", 255) + "<form>a</form>" +
		stringRepeatedTimes("</div>", 255) + "b"
	if fits != want {
		t.Errorf("sanitize = %q, want %q", fits, want)
	}
	if again := p.Sanitize(fits); again != fits {
		t.Errorf("sanitize of the output = %q, want %q", again, fits)
	}
	for _, depth := range []int{256, 300} {
		out := p.Sanitize(
			stringRepeatedTimes("<div>", depth) + "<form>a" +
				stringRepeatedTimes("</div>", depth) + "<form>b</form>")
		want := stringRepeatedTimes("<div>", 256) + "a" +
			stringRepeatedTimes("</div>", 256) + "<form>b</form>"
		if out != want {
			t.Errorf("depth %d: sanitize = %q, want %q", depth, out, want)
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("depth %d: sanitize of the output = %q, want %q", depth, again, out)
		}
	}
}

// TestFormForeignFormsAfterUnknownContextAreNotDroppedByThePointer: a stray
// table end tag inside SVG makes the input tracker give up on the namespace.
// The forms that follow are still SVG elements, which a browser inserts without
// consulting the form pointer, so they are all kept.
func TestFormForeignFormsAfterUnknownContextAreNotDroppedByThePointer(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("svg", "form", "b").
		AllowWithoutAttributes("svg", "form", "b").
		ToFactory()
	for _, c := range [][2]string{
		{"<svg></tr><form><form>", "<svg><form></form><form></form></svg>"},
		{"<svg></tr><form><b></b><form>x</form></form>",
			"<svg><form><b></b></form><form>x</form></svg>"},
		// Once the foreign root is closed the output is HTML again, and the
		// pointer rule applies: the second form is ignored.
		{"<svg></tr></svg><form><form>x", "<svg></svg><form>x</form>"},
	} {
		out := p.Sanitize(c[0])
		if out != c[1] {
			t.Errorf("%q: sanitize = %q, want %q", c[0], out, c[1])
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%q: sanitize of the output = %q, want %q", c[0], again, out)
		}
	}
}

// TestFormFormEndInIntegrationPointClearsThePointerWhenTrackerIsUnknown: a form
// in an HTML integration point sets the pointer under HTML rules.  If the tracker
// then gives up, its end tag arrives while the output is still inside the foreign
// root, and judging the end tag by the output alone called it foreign.
func TestFormFormEndInIntegrationPointClearsThePointerWhenTrackerIsUnknown(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("svg", "foreignObject", "form", "div").
		AllowWithoutAttributes("svg", "foreignObject", "form", "div").
		ToFactory()
	for _, c := range [][2]string{
		{"<svg><foreignObject><form>a</tr></form></foreignObject></svg>" +
			"<form>b</form>",
			"<svg><foreignObject><form>a</form></foreignObject></svg>" +
				"<form>b</form>"},
		{"<svg><foreignObject><form>a</tr></form></foreignObject></svg>" +
			"<div><form>b</form></div>",
			"<svg><foreignObject><form>a</form></foreignObject></svg>" +
				"<div><form>b</form></div>"},
	} {
		out := p.Sanitize(c[0])
		if out != c[1] {
			t.Errorf("%q: sanitize = %q, want %q", c[0], out, c[1])
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%q: sanitize of the output = %q, want %q", c[0], again, out)
		}
	}
}

// TestFormFormEndInsideTemplateDoesNotClearOuterPointer: a form end inside
// template contents does not clear an outer pointer.
func TestFormFormEndInsideTemplateDoesNotClearOuterPointer(t *testing.T) {
	p := formTablePolicy()
	input := "<table><form id=a><template></form></template><form id=b>" +
		"<tr><td>y</td></tr></table>"
	out := p.Sanitize(input)

	want := "<table><form id=\"a\"></form><template></template>" +
		"<tbody><tr><td>y</td></tr></tbody></table>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestFormInPushedOutTableContentIsPopped: a form in content foster-parented out
// of a table is also popped at once.
func TestFormInPushedOutTableContentIsPopped(t *testing.T) {
	p := formTablePolicy()
	input := "<table><div><form>x<tr><td>y</td></tr></table>tail"
	out := p.Sanitize(input)

	want := "<table></table><div><form></form>x</div>" +
		"<table><tbody><tr><td>y</td></tr></tbody></table>tail"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestFormLaterFormAfterPushedOutTableIsIdempotent: a pushed-out table cannot
// leave its outer output form pointer stale.
func TestFormLaterFormAfterPushedOutTableIsIdempotent(t *testing.T) {
	p := formTablePolicy()
	for _, c := range [][2]string{
		{"<form id=a><table><div></form></table><div><form id=b>x",
			"<form id=\"a\"><table></table><div></div><div></div></form>" +
				"<form id=\"b\">x</form>"},
		{"<form id=a><strong><table><div></form></table>" +
			"<div><form id=b>x",
			"<form id=\"a\"><strong><table></table><div></div><div></div>" +
				"</strong></form><form id=\"b\"><strong>x</strong></form>"},
		{"<form id=a><a><table><div></form></table><div><form id=b>x",
			"<form id=\"a\"><table></table><div></div><div></div></form>" +
				"<form id=\"b\">x</form>"},
	} {
		out := p.Sanitize(c[0])
		if out != c[1] {
			t.Errorf("%q: sanitize = %q, want %q", c[0], out, c[1])
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%q: sanitize of the output = %q, want %q", c[0], again, out)
		}
	}
}

// TestFormDroppedTableModeForm: dropping an empty table-mode form does not leave
// a policy stack entry.  The text around it is pushed out of the table as a
// browser foster-parents it, and none of it is lost.
func TestFormDroppedTableModeForm(t *testing.T) {
	p := tableFormReplacementPolicy("")
	for _, c := range [][2]string{
		{"<table><form>F<tr><td>R</td></tr></table>T",
			"<table></table>F<table><tbody><tr><td>R</td></tr></tbody></table>T"},
		{"<table><tbody><form>F<tr><td>R</td></tr></tbody></table>T",
			"<table><tbody></tbody></table>F" +
				"<table><tbody><tr><td>R</td></tr></tbody></table>T"},
		{"<table><tr><form>F<td>R</td></tr></table>T",
			"<table><tbody><tr></tr></tbody></table>F" +
				"<table><tbody><tr><td>R</td></tr></tbody></table>T"},
		{"<table><div>P<form>F<tr><td>R</td></tr></table>T",
			"<table></table><div>PF</div>" +
				"<table><tbody><tr><td>R</td></tr></tbody></table>T"},
		{"<template><table><form>F<tr><td>R</td></tr></table></template>T",
			"<template><table></table>F" +
				"<table><tbody><tr><td>R</td></tr></tbody></table></template>T"},
	} {
		out := p.Sanitize(c[0])
		if out != c[1] {
			t.Errorf("%q: sanitize = %q, want %q", c[0], out, c[1])
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%q: sanitize of the output = %q, want %q", c[0], again, out)
		}
	}
}

// TestFormTableModeFormUsesEmittedTableContext: table-mode detection follows the
// table and template policy emitted.
func TestFormTableModeFormUsesEmittedTableContext(t *testing.T) {
	droppedTable := NewHtmlPolicyBuilder().AllowElements("tbody", "form").ToFactory()
	noTable := droppedTable.Sanitize("<table><tbody><form></form></table><form>x")
	if want := "<tbody><form></form></tbody><form>x</form>"; noTable != want {
		t.Errorf("sanitize = %q, want %q", noTable, want)
	}
	if again := droppedTable.Sanitize(noTable); again != noTable {
		t.Errorf("sanitize of the output = %q, want %q", again, noTable)
	}

	droppedTemplate := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "form").ToFactory()
	noTemplate := droppedTemplate.Sanitize("<table><template><form>x")
	// The dropped template changes the insertion mode, so the table is closed
	// for the content after the form; that content is kept.
	want := "<table><form></form></table>x"
	if noTemplate != want {
		t.Errorf("sanitize = %q, want %q", noTemplate, want)
	}
	if again := droppedTemplate.Sanitize(noTemplate); again != noTemplate {
		t.Errorf("sanitize of the output = %q, want %q", again, noTemplate)
	}
}

// TestFormTextAfterRetiredOutputTableIsKept: text after a table-mode form is
// foster-parented out of the table, and a table part the policy dropped between
// them does not change that.  When the output table is closed for it, the text
// lands beside the table; it used to be judged as if still inside the table and
// silently dropped.
func TestFormTextAfterRetiredOutputTableIsKept(t *testing.T) {
	tableAndForm := NewHtmlPolicyBuilder().AllowElements("table", "form").ToFactory()
	for _, c := range [][2]string{
		{"<tbody><form>B", "<table><form></form></table>B"},
		{"<tbody><form>B</form>C", "<table><form></form></table>BC"},
		{"<tr><form>B", "<table><form></form></table>B"},
		{"<table><tbody><form>B</form>C", "<table><form></form></table>BC"},
	} {
		assertRoundTripAndBalanced(t, tableAndForm, c[0], c[1])
	}
	tableOnly := NewHtmlPolicyBuilder().AllowElements("table").ToFactory()
	for _, c := range [][2]string{
		{"<table><caption>E", "<table></table>E"},
		{"<td>E", "<table></table>E"},
		{"<caption>E", "<table></table>E"},
	} {
		assertRoundTripAndBalanced(t, tableOnly, c[0], c[1])
	}
	tableAndList := NewHtmlPolicyBuilder().AllowElements("table", "ul", "li").ToFactory()
	assertRoundTripAndBalanced(t, tableAndList,
		"<ul><caption>E", "<ul><li></li></ul><table></table>E")
}
