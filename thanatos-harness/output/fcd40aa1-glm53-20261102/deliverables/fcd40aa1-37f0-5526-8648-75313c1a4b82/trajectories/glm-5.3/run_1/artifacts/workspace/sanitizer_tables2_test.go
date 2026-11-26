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

// More tests for tables, forms and foreign content, carried over from the
// original's HtmlSanitizerTest.

package htmlsanitizer

import (
	"strings"
	"testing"
	"time"
)

// TestTableForeignSelectRenamedFromTableHasStableEmptyContents: an HTML table
// renamed to a foreign select cannot safely preserve its table-shaped contents.
// Keep the renamed element, but fail closed for the subtree so a second browser
// parse cannot rearrange it.
func TestTableForeignSelectRenamedFromTableHasStableEmptyContents(t *testing.T) {
	p := tableMutationPolicy("table", "select", "table", "select")
	for _, c := range [][2]string{
		{"<svg><table><td><option><tr></option> ", "<svg><select></select></svg>"},
		{"<svg><table><td><select><div></div><tr><i><tr>",
			"<svg><select></select></svg>"},
		{"<svg><table><td><tbody><b><caption><th></caption><option>",
			"<svg><select></select></svg>"},
		{"<svg><table><td><style>a{b:c}</style><script>alert(1)</script>" +
			"<textarea>&lt;b&gt;</textarea><noscript><b>x</b></noscript>" +
			"<textArea>y</textArea></table></svg>",
			"<svg><select></select></svg>"},
		{"<svg><table><tr><td>a</td></tr></table><g>kept</g>" +
			"<table><caption>b</caption></table></svg>",
			"<svg><select></select><g>kept</g><select></select></svg>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
}

// TestTableImpliedTableRenamedToLiteralDoesNotCaptureDeferredTablePart: a
// literal replacement closes before a part of its implied table returns.
func TestTableImpliedTableRenamedToLiteralDoesNotCaptureDeferredTablePart(t *testing.T) {
	input := "<tfoot><form><svg><th><table><caption>"
	for _, literal := range []string{"style", "script", "iframe"} {
		p := tableMutationPolicy("table", literal, "table", literal)
		assertRoundTripAndBalanced(t, p, input, "<"+literal+"></"+literal+">")
	}
}

// TestTableExplicitTableRenamedToLiteralStillPreparesFollowingTablePart: an
// explicit literal table owner must not hide a later orphan option.
func TestTableExplicitTableRenamedToLiteralStillPreparesFollowingTablePart(t *testing.T) {
	p := tableMutationPolicy("table", "style", "table", "style")
	assertRoundTripAndBalanced(t, p,
		"<table><colgroup><option>",
		"<style></style><select><option></option></select>")
}

// TestTableForeignSelectRenamedFromTableInsideRetainedTemplateIsStable:
// retained template contents have their own foreign-content context.
func TestTableForeignSelectRenamedFromTableInsideRetainedTemplateIsStable(t *testing.T) {
	p := tableMutationPolicy("table", "select", "table", "select")
	for _, c := range [][2]string{
		{"<template><svg><table><style>x{}</style>" +
			"<script>alert(1)</script><textarea>&lt;b&gt;</textarea>" +
			"<noscript><b>x</b></noscript><b>after</b></table></svg>" +
			"</template><i>tail</i>",
			"<template><svg><select></select></svg></template><i>tail</i>"},
		{"<template><math><mtext><svg><table><style>x{}</style></table>" +
			"</svg></mtext></math></template><i>tail</i>",
			"<template><math><mtext><svg><select></select></svg></mtext>" +
				"</math></template><i>tail</i>"},
		{"<template><svg><foreignObject><template><svg><table>" +
			"<noscript><b>x</b></noscript><b>first</b></table></svg>" +
			"</template><svg><table><b>second</b></table></svg>" +
			"</foreignObject></svg></template><i>tail</i>",
			"<template><svg><foreignObject><template><svg><select></select>" +
				"</svg></template><svg><select></select></svg></foreignObject>" +
				"</svg></template><i>tail</i>"},
		{"<template><svg><textArea><svg><table><textarea>x</textarea>" +
			"<b>after</b></table></svg></textArea></svg></template>" +
			"<i>tail</i>",
			"<template><svg><textArea><svg><select></select></svg></textArea>" +
				"</svg></template><i>tail</i>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
}

// TestTablePolicyCloseReconcilesTheMatchingFormPointer: a policy close can clear
// the form pointer below a synthetic table.
func TestTablePolicyCloseReconcilesTheMatchingFormPointer(t *testing.T) {
	p := tableMutationPolicy("svg", "div", "p", "table")
	assertRoundTripAndBalanced(t, p,
		"<form><thead></form><form>;"+
			"<foreignObject></form><form></foreignObject><col>",
		"<form><table><thead><form></form><form></form></thead></table>;"+
			"<foreignObject><form></form></foreignObject>"+
			"<table><colgroup><col /></colgroup></table></form>")
}

// TestTableImpliedTableEscapingSelectStaysSuppressedThroughPolicyRename: a
// policy-produced template cannot leak an implied table from a select.
func TestTableImpliedTableEscapingSelectStaysSuppressedThroughPolicyRename(t *testing.T) {
	p := tableMutationPolicy("table", "template", "template", "div")
	assertRoundTripAndBalanced(t, p,
		"<select><strong><col>",
		"<select><strong></strong></select>")
}

// TestTableDroppedImpliedListItemDoesNotOutliveForeignSelect: a dropped implied
// item cannot hide a table pushed past a retired select.
func TestTableDroppedImpliedListItemDoesNotOutliveForeignSelect(t *testing.T) {
	p := tableMutationPolicy("div", "svg", "svg", "")
	assertRoundTripAndBalanced(t, p,
		"<select><mtext><tr><math><select><bar>;<b><tr>",
		"<select><mtext><table><tbody><tr></tr></tbody></table>"+
			"<math></math></mtext></select><bar>;<b></b></bar>"+
			"<table><tbody><tr></tr></tbody></table>")
}

// TestTableOrphanTableSectionIsClosedInsteadOfPushedOut: a table section cannot
// be pushed out after losing its owning table.
func TestTableOrphanTableSectionIsClosedInsteadOfPushedOut(t *testing.T) {
	p := tableMutationPolicy("template", "div", "foo", "foo")
	assertRoundTripAndBalanced(t, p,
		"<tr><math><template><foreignObject><em><thead>"+
			"</foreignObject>><tr>",
		"<table><tbody><tr></tr></tbody></table><math></math><div>&gt;"+
			"<table><tbody><tr></tr></tbody></table></div>")
}

// TestTableImpliedWrapperUnderMappedSelectDoesNotRecurse: an implied wrapper
// under a policy-produced select must not recurse.
func TestTableImpliedWrapperUnderMappedSelectDoesNotRecurse(t *testing.T) {
	// Input select is allowed so the policy accepts its own emitted names.
	p := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "select", attrs, true
			}), "table").
		AllowElements("select", "form", "noscript").
		ToFactory()
	assertRoundTripAndBalanced(t, p,
		"<table><form><noscript></form><form><col>",
		"<select><form><noscript></noscript></form><form></form></select>")

	// The same shape recursed with the table mapped to a list.  A list can hold
	// a form only through an item on the next pass, so that pass is checked for
	// balance rather than for exact idempotence.
	for _, list := range []string{"ul", "ol"} {
		q := NewHtmlPolicyBuilder().
			AllowElementsWithPolicy(FuncElementPolicy(
				func(name string, attrs []string) (string, []string, bool) {
					return list, attrs, true
				}), "table").
			AllowElements(list, "li", "form", "noscript").
			ToFactory()
		input := "<table><form><noscript></form><form><col>"
		out := q.Sanitize(input)
		want := "<" + list + "><form><noscript></noscript></form><form></form>" +
			"<li></li></" + list + ">"
		if out != want {
			t.Errorf("%s: sanitize = %q, want %q", list, out, want)
		}
		assertBalancedPolicyEvents(t, q, input)
		assertBalancedPolicyEvents(t, q, out)
		assertBalancedPolicyEvents(t, q, q.Sanitize(out))
	}
}

// TestTableForeignEndTagDoesNotReachOlderHtmlAncestor: a foreign end tag must
// not close an older HTML element of its name.
func TestTableForeignEndTagDoesNotReachOlderHtmlAncestor(t *testing.T) {
	names := []string{"noscript", "td", "svg", "tr", "table", "tbody"}
	p := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		AllowTextIn("noscript").
		ToFactory()
	assertRoundTripAndBalanced(t, p,
		"<noscript><td><svg><noscript></svg><tr>",
		"<noscript><table><tbody><tr><td><svg><noscript></noscript></svg>"+
			"</td></tr><tr></tr></tbody></table></noscript>")

	// Content after the foreign close belongs to the outer noscript, and its end
	// tag still finds that element.
	assertRoundTripAndBalanced(t, p,
		"<noscript><svg><noscript></svg>x</noscript>y",
		"<noscript><svg><noscript></noscript></svg>x</noscript>y")
}

// TestTablePolicyClosedSyntheticWrapperDoesNotAliasOlderWrapper: a wrapper the
// policy already closed cannot alias an older wrapper.
func TestTablePolicyClosedSyntheticWrapperDoesNotAliasOlderWrapper(t *testing.T) {
	names := []string{"select", "textArea", "foreignObject", "form", "table"}
	p := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		ToFactory()
	assertRoundTripAndBalanced(t, p,
		"<select><textArea><select><foreignObject><form></textArea><table>",
		"<select></select><textArea><select><foreignObject><form></form>"+
			"</foreignObject></select></textArea><table></table>")
}

// TestTableForeignEndTagClosesPoppedElementsByIdentity: a foreign end tag pops
// nodes by identity.  A node the nesting limit dropped or the policy already
// closed matches nothing, so it cannot reach an older element with the same
// local name.
func TestTableForeignEndTagClosesPoppedElementsByIdentity(t *testing.T) {
	names := []string{
		"svg", "g", "path", "noscript", "select", "foreignObject", "td",
		"textArea",
	}
	keep := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		AllowTextIn("noscript").
		ToFactory()
	for _, c := range [][2]string{
		{"<svg><noscript><noscript>x</noscript>y</noscript>z</svg>w",
			"<svg><noscript><noscript>x</noscript>y</noscript>z</svg>w"},
		{"<svg><noscript><g><noscript></g></noscript><path></path></svg>",
			"<svg><noscript><g><noscript></noscript></g></noscript>" +
				"<path></path></svg>"},
		// Table parts forwarded directly into foreign output have no entry on
		// the balancer's stack, so their end tags are forwarded for them.
		{"<svg><td><noscript></td>x</svg>",
			"<svg><td><noscript></noscript></td>x</svg>"},
		{"<svg><textArea><noscript></textArea>x</svg>",
			"<svg><textArea><noscript></noscript></textArea>x</svg>"},
	} {
		assertRoundTripAndBalanced(t, keep, c[0], c[1])
	}

	// The policy closes the inner mapped select at </g>.  That entry must not
	// be mistaken for the outer one, which </noscript> then closes, so the path
	// follows the outer select instead of nesting inside it.
	renamed := NewHtmlPolicyBuilder().
		AllowElements("svg", "select", "foreignObject", "path").
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "select", attrs, true
			}), "noscript").
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "foreignObject", attrs, true
			}), "g").
		AllowWithoutAttributes(
			"svg", "select", "foreignObject", "path", "noscript", "g").
		ToFactory()
	assertRoundTripAndBalanced(t, renamed,
		"<svg><noscript><g><noscript></g></noscript><path></path></svg>",
		"<svg><select><foreignObject><select></select></foreignObject>"+
			"</select><path></path></svg>")
}

// TestTableUnrecognizedEndTagMirrorsPolicyStack: an unrecognized end tag closes
// the policy's stack down to its target.  The balancer mirrors exactly the
// entries closed there, so no stale entry can later close an older element with
// the same name, and formatting closed that way resumes as a browser
// reconstructs it.
func TestTableUnrecognizedEndTagMirrorsPolicyStack(t *testing.T) {
	names := []string{"foo", "b", "i", "template"}
	p := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		ToFactory()
	for _, c := range [][2]string{
		{"<foo><b>x</foo>y", "<foo><b>x</b></foo><b>y</b>"},
		{"<b><foo><b>x</foo>y</b>z", "<b><foo><b>x</b></foo><b>y</b>z</b>"},
		{"<foo><i><b>x</foo>y", "<foo><i><b>x</b></i></foo><i><b>y</b></i>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
	// Formatting inside template contents does not resume outside them.  A
	// browser ignores this end tag at the template boundary, so the output is
	// compared with its own reparse only.
	assertRoundTripAndBalanced(t, p,
		"<foo><template><b>x</foo>y",
		"<foo><template><b>x</b></template></foo>y")
}

// TestTableRunOfUnrecognizedTagsIsLinear: a long run of unrecognized tags the
// policy drops must not make each later end tag rescan every one of them.  They
// are indexed by name, so finding the element an end tag closes takes constant
// time however many are open, and the run is linear in the input.
func TestTableRunOfUnrecognizedTagsIsLinear(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping the timing-sensitive linear run in short mode")
	}
	p := Sanitizers.BLOCKS.And(Sanitizers.FORMATTING).
		And(Sanitizers.LINKS).And(Sanitizers.TABLES)
	tail := "<p>kept <b>text</b></p>"
	for _, unit := range []string{"<foo></div>", "<x-y></b>"} {
		html := stringRepeatedTimes(unit, 100_000) + tail
		started := time.Now()
		out := p.Sanitize(html)
		if elapsed := time.Since(started); elapsed > 20*time.Second {
			t.Fatalf("sanitize took %s", elapsed)
		}
		if out != tail {
			t.Errorf("%s: sanitize = %q, want %q", unit, out, tail)
		}
	}
}

// TestTableDroppedUnknownTagsDoNotConsumeTheNestingLimit: nothing is emitted for
// an unknown tag the policy drops, so it nests nothing and must not consume the
// output nesting budget.
func TestTableDroppedUnknownTagsDoNotConsumeTheNestingLimit(t *testing.T) {
	p := Sanitizers.BLOCKS.And(Sanitizers.FORMATTING).
		And(Sanitizers.LINKS).And(Sanitizers.TABLES)
	tail := "<p>Hello <b>world</b></p>"
	for _, n := range []int{255, 256, 300, 1000} {
		if got := p.Sanitize(stringRepeatedTimes("<o:p>", n) + tail); got != tail {
			t.Errorf("%d dropped unknown tags: sanitize = %q, want %q", n, got, tail)
		}
	}
	want := "<p>para</p><a href=\"http://x/\" rel=\"nofollow\">link</a>" +
		"<table><tbody><tr><td>c</td></tr></tbody></table>"
	if got := p.Sanitize(
		stringRepeatedTimes("<my-widget>", 256) +
			"<p>para</p><a href=\"http://x/\">link</a>" +
			"<table><tr><td>c"); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// The elements the policy keeps are still bounded by the limit.
	deep := p.Sanitize(stringRepeatedTimes("<div>", 300) + "x")
	if divs := strings.Count(deep, "<div>"); divs != 256 {
		t.Errorf("kept divs = %d, want 256", divs)
	}
}
