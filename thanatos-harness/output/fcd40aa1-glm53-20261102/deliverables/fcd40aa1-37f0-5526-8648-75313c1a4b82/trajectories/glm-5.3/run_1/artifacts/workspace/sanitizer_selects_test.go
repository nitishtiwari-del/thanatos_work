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

// Tests for lists, selects and the wrappers the containment metadata implies,
// carried over from the original's HtmlSanitizerTest.  The browser-parse
// comparisons the original makes with nu.validator's parser have no counterpart
// here; the sanitized output and idempotence assertions carry the behaviour.

package htmlsanitizer

import (
	"strings"
	"testing"
)

// TestSelectOptgroupInsideSelectDoesNotAddExtraSelectTags: optgroup elements
// inside a select are not corrupted with extra select tags.
func TestSelectOptgroupInsideSelectDoesNotAddExtraSelectTags(t *testing.T) {
	factory := NewHtmlPolicyBuilder().
		AllowElements("select", "optgroup", "option").
		AllowAttributes("label").Globally().
		ToFactory()

	input := "<select><optgroup label=\"mygroup\"><option>My option</option></optgroup></select>"
	if result := factory.Sanitize(input); result != input {
		t.Errorf("sanitize = %q, want %q", result, input)
	}
}

// TestSelectDroppedSelectDoesNotImplyAListItem: a select the policy drops leaves
// no list item behind.
func TestSelectDroppedSelectDoesNotImplyAListItem(t *testing.T) {
	blocks := Sanitizers.BLOCKS.And(Sanitizers.FORMATTING)
	for _, c := range [][2]string{
		{"<select><option>x</option></select>", "x"},
		{"<select><option>x</option><option>y</option></select>", "xy"},
		{"<select><option>x</option></select><p>y</p><p>z</p>", "x<p>y</p><p>z</p>"},
		{"<p>a</p><select><option>x</option></select><p>y</p>", "<p>a</p>x<p>y</p>"},
		{"<form><select><option>x</option></select></form><p>y</p>", "x<p>y</p>"},
		{"<select><option>x</select><p>y</p>", "x<p>y</p>"},
		{"<select><option></option></select><p>y</p>", "<p>y</p>"},
		{"<select><option>x</option></select><h1>y</h1><ul><li>z</li></ul>",
			"x<h1>y</h1><ul><li>z</li></ul>"},
		{"<select name=s onchange=alert(1)><option value=1>One</option>" +
			"<option value=2>Two</option></select><b>after</b>",
			"OneTwo<b>after</b>"},
	} {
		assertRoundTripAndBalanced(t, blocks, c[0], c[1])
	}
	// Nothing changes for a select the policy keeps, or one nested in a
	// container the policy keeps.
	selects := NewHtmlPolicyBuilder().AllowElements("select", "option", "p", "div").ToFactory()
	assertRoundTripAndBalanced(t, selects,
		"<select><option>x</option></select><p>y</p>",
		"<select><option>x</option></select><p>y</p>")
	assertRoundTripAndBalanced(t, blocks,
		"<div><select><option>x</option></select></div><p>y</p>",
		"<div>x</div><p>y</p>")
	// An option the policy keeps under a dropped select is emitted where the
	// select was, with no implied wrapper around it.
	options := NewHtmlPolicyBuilder().AllowElements("option", "p").ToFactory()
	if got, want := options.Sanitize(
		"<select><option>x</option></select><p>y</p>"),
		"<option>x</option><p>y</p>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestSelectSelectContentDoesNotGrowAListLevelPerPass: item 5 of #492.  The
// containment metadata answers content a select cannot hold with a list item, so
// that it nests inside the select the way a browser nests its text.  No browser
// creates that item.
func TestSelectSelectContentDoesNotGrowAListLevelPerPass(t *testing.T) {
	names := []string{
		"select", "option", "optgroup", "svg", "math", "foreignObject",
		"table", "tbody", "tr", "td", "ul", "li", "div", "b"}
	p := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		ToFactory()
	for _, c := range [][2]string{
		// The reproductions from the issue.
		{"<select><svg>x</svg></select>", "<select><svg>x</svg></select>"},
		{"<select><math>x</math></select>", "<select><math>x</math></select>"},
		{"<select><table><svg>x</svg>",
			"<select><table></table><svg>x</svg></select>"},
		// The growth needs no foreign root: bare text, and any element the
		// select cannot hold, took the same wrappers.
		{"<select>x</select>", "<select>x</select>"},
		{"<select><li>x", "<select><ul><li>x</li></ul></select>"},
		{"<select><ul><li>x", "<select><ul><li>x</li></ul></select>"},
		{"<select><div>x</div></select>", "<select><div>x</div></select>"},
		{"<select><td>x",
			"<select><table><tbody><tr><td>x</td></tr></tbody></table></select>"},
		// An option or optgroup around the root, or beside it.
		{"<select><option><svg>x</svg></option></select>",
			"<select><option><svg>x</svg></option></select>"},
		{"<select><optgroup><svg>x</svg></optgroup></select>",
			"<select><optgroup><svg>x</svg></optgroup></select>"},
		{"<select><optgroup><svg>x</svg></optgroup><option>y</option></select>",
			"<select><optgroup><svg>x</svg></optgroup><option>y</option></select>"},
		{"<select><svg>x</svg><option>y</option></select>",
			"<select><svg>x</svg><option>y</option></select>"},
		{"<select><option>a</option>x<option>b</option></select>",
			"<select><option>a</option>x<option>b</option></select>"},
		// An integration point, a cell around the select, and a nested select,
		// which a browser reads as the end of the first.
		{"<select><svg><foreignObject>x</foreignObject></svg></select>",
			"<select><svg><foreignObject>x</foreignObject></svg></select>"},
		{"<table><tr><td><select>x</select></td></tr></table>",
			"<table><tbody><tr><td><select>x</select></td></tr></tbody></table>"},
		{"<select><select>x", "<select></select>x"},
		// Text before and after the root, and after the select.
		{"<select>a<svg>x</svg>b</select>", "<select>a<svg>x</svg>b</select>"},
		{"a<select>x</select>b", "a<select>x</select>b"},
		{"<ul><li><select>x</select></li><li>y</li></ul>",
			"<ul><li><select>x</select></li><li>y</li></ul>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
	// A free list item after the select gets the list it gets anywhere else.
	assertRoundTripAndBalanced(t, p, "<select>x</select><li>y",
		"<select>x</select><ul><li>y</li></ul>")

	// Hostile content in those positions is still removed.
	for _, c := range [][2]string{
		{"<select><li onclick=alert(1)><img src=x onerror=alert(1)>y",
			"<select><ul><li>y</li></ul></select>"},
		{"<select><li><a href=javascript:alert(1)>y</a>",
			"<select><ul><li>y</li></ul></select>"},
		{"<select><table><svg onload=alert(1)>x</svg>",
			"<select><table></table><svg>x</svg></select>"},
		{"a<select>x</select><b onmouseover=alert(1)>b</b>",
			"a<select>x</select><b>b</b>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
		if strings.Contains(c[1], "alert") {
			t.Errorf("%q keeps its payload", c[0])
		}
	}
	// With the item emitted, the select end tag was lost and the script body
	// came out as text inside the select.
	assertRoundTripAndBalanced(t, p,
		"<select>x</select><script>alert(1)</script>y", "<select>x</select>y")

	// The prepackaged policies drop the select and leave its text where the
	// select was.
	blocksPolicy := Sanitizers.BLOCKS.And(Sanitizers.TABLES)
	for _, c := range [][2]string{
		{"<select>x</select>", "x"},
		{"<p>a</p><select>x</select><p>b</p>", "<p>a</p>x<p>b</p>"},
		{"<select><svg>x</svg></select><p>y</p>", "x<p>y</p>"},
		{"<select><table><svg>x</svg>", "<table></table>x"},
		{"<ul><li><select>x</select></li><li>y</li></ul>",
			"<ul><li>x</li><li>y</li></ul>"},
	} {
		assertRoundTripAndBalanced(t, blocksPolicy, c[0], c[1])
	}

	// The item is never sent, so a policy without li has nothing to report.
	var discarded []string
	listener := tagCollector{tags: &discarded}
	selects := NewHtmlPolicyBuilder().AllowElements("select", "svg").ToFactory()
	if got, want := selects.SanitizeWithListener(
		"<select><svg>x</svg></select>", listener, nil),
		"<select><svg>x</svg></select>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if len(discarded) != 0 {
		t.Errorf("discarded tags = %q, want none", discarded)
	}
}

// TestSelectDroppedListAndSelectContextsAreStable: residuals from #494 under
// policies that keep li but drop its usual wrappers.
func TestSelectDroppedListAndSelectContextsAreStable(t *testing.T) {
	liOnly := NewHtmlPolicyBuilder().AllowElements("li").ToFactory()
	liOption := NewHtmlPolicyBuilder().AllowElements("li", "option").ToFactory()
	liSelect := NewHtmlPolicyBuilder().AllowElements("li", "select").ToFactory()
	droppedSelect :=
		"<ul><li onclick=alert(1)></li></ul><select>" +
			"<img src=x onerror=alert(1)>tail</select>"
	assertRoundTripAndBalanced(t, liOnly, droppedSelect, "<li></li>tail")
	assertRoundTripAndBalanced(t, liOption, droppedSelect, "<li></li>tail")
	assertRoundTripAndBalanced(t, liOption, "<select><option>one<select><option>two",
		"<option>one</option><option>two</option>")
	assertRoundTripAndBalanced(t, liSelect,
		"<form><li onclick=alert(1)></form><select>"+
			"<img src=x onerror=alert(1)>tail</select>",
		"<li></li><select>tail</select>")
	assertRoundTripAndBalanced(t, liSelect, "<select>x<ul><img src=x onerror=alert(1)>tail",
		"<select>xtail</select>")
	assertRoundTripAndBalanced(t, liSelect, "<select><li></li></select>tail",
		"<select><li></li></select>tail")
	assertRoundTripAndBalanced(t, liSelect, "<ol><select></select><ul>tail",
		"<li><select></select></li>tail")
}

// TestSelectDroppedTemplateListResidualsAreStable: the eight residual flags
// recorded for #499 reduce to an inferred list whose emitted item closes while
// the inferred wrapper produces no output.
func TestSelectDroppedTemplateListResidualsAreStable(t *testing.T) {
	liOnly := NewHtmlPolicyBuilder().AllowElements("li").ToFactory()
	liOption := NewHtmlPolicyBuilder().AllowElements("li", "option").ToFactory()
	liSelect := NewHtmlPolicyBuilder().AllowElements("li", "select").ToFactory()
	droppedTemplateColumn :=
		"<template><col><ol><br><table><option>" +
			"<img src=x onerror=alert(1)>tail"
	assertRoundTripAndBalanced(t, liOnly, droppedTemplateColumn, "<li></li>tail")
	assertRoundTripAndBalanced(t, liOption, droppedTemplateColumn,
		"<li></li><option>tail</option>")
	assertRoundTripAndBalanced(t, liSelect, droppedTemplateColumn,
		"<li></li><select>tail</select>")
	assertRoundTripAndBalanced(t, liOnly,
		"<svg><li onclick=alert(1)></svg><template>"+
			"<img src=x onerror=alert(1)>tail",
		"<li></li>tail")
}

// TestSelectDroppedNestedListKeepsBrowserItemContext: a nested item start has
// already ended the output item for a browser.
func TestSelectDroppedNestedListKeepsBrowserItemContext(t *testing.T) {
	p := NewHtmlPolicyBuilder().AllowElements("ul", "li", "p").ToFactory()
	input := "<li onclick=alert(1)><ol><tbody></li>" +
		"<img src=x onerror=alert(1)>&amp;"
	out := p.Sanitize(input)
	again := p.Sanitize(out)
	if third := p.Sanitize(again); third != again {
		t.Errorf("the second pass = %q, want %q", third, again)
	}
	if !strings.Contains(out, "&amp;") {
		t.Errorf("sanitize = %q, which loses the text", out)
	}
	if strings.Contains(out, "alert") || strings.Contains(out, "<img") {
		t.Errorf("sanitize = %q, which keeps the payload", out)
	}
	assertBalancedPolicyEvents(t, p, input)
	assertBalancedPolicyEvents(t, p, out)
}

// TestSelectSelectExitStartsRestoreTheBrowserTextGate: input, keygen and
// textarea starts make a browser leave its in-select insertion mode; another
// select start closes the open select and is ignored.
func TestSelectSelectExitStartsRestoreTheBrowserTextGate(t *testing.T) {
	names := []string{
		"table", "tbody", "tr", "td", "th", "foo", "select", "option",
		"optgroup", "input", "keygen", "textarea", "hr", "button", "b",
		"svg", "math",
	}
	noTextInFoo := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		DisallowTextIn("foo").
		ToFactory()
	for _, c := range [][2]string{
		{"<th><FOO><option><input>hidden",
			"<table><tbody><tr><th><foo><select><option></option></select>" +
				"<input /></foo></th></tr></tbody></table>"},
		{"<foo><select><input>hidden", "<foo><select></select><input /></foo>"},
		{"<foo><select><keygen>hidden", "<foo><select></select><keygen /></foo>"},
		{"<foo><select><textarea>hidden",
			"<foo><select></select><textarea></textarea></foo>"},
		{"<foo><select><select>hidden", "<foo><select></select></foo>"},
		// A browser ignores these roots in select mode.  They do not make the
		// following input foreign, even though a lexical tracker sees them.
		{"<foo><select><svg><input>hidden",
			"<foo><select><svg></svg></select><input /></foo>"},
		{"<foo><select><math><input>hidden",
			"<foo><select><math></math></select><input /></foo>"},
		// A real descendant after the exit owns and admits its own text.
		{"<foo><select><option>safe<input>hidden<b>shown</b>hidden",
			"<foo><select><option>safe</option></select><input />" +
				"<b>shown</b></foo>"},
		// A template or table ignored in select mode establishes no output
		// container; retained descendants still precede the exit.
		{"<foo><select><template><b>safe</b><input>hidden",
			"<foo><select><b>safe</b></select><input /></foo>"},
		{"<foo><select><table><input>hidden",
			"<foo><select><table></table></select><input /></foo>"},
		// A table pushed in front of foreign-looking select content remains
		// available to reopen after the select exit.
		{"<foo><select><mtext><tr><math><input>hidden<b>shown</b><tr>",
			"<foo><select><table><tbody><tr></tr></tbody></table>" +
				"<math></math></select><input /><b>shown</b>" +
				"<table><tbody><tr></tr></tbody></table></foo>"},
		// A select implied only for containment must neither retire a real
		// output select nor hide that select from its explicit end tag.
		{"<foo><select><option><optgroup><input>hidden",
			"<foo><select><option><optgroup></optgroup></option></select>" +
				"<input /></foo>"},
		{"<foo><select><select><option><input>hidden",
			"<foo><select></select><select><option></option></select>" +
				"<input /></foo>"},
		{"<foo><select><table><optgroup><tbody><input>hidden",
			"<foo><select><table></table><optgroup></optgroup></select>" +
				"<table><tbody></tbody></table><input /></foo>"},
		// Synthetic table context inside the select is gone after the exit; a
		// later table part gets a new, stable implied table.
		{"<foo><select><td><input><tr>",
			"<foo><select><table><tbody><tr><td></td></tr></tbody></table>" +
				"</select><input /><table><tbody><tr></tr></tbody></table>" +
				"</foo>"},
		// A select retired while table context is pushed out must not hide the
		// implied select around a later option in a cell.
		{"<foo><select><tr><option><td><option>shown",
			"<foo><select><table><tbody><tr></tr></tbody></table>" +
				"<option></option></select><table><tbody><tr><td><select>" +
				"<option>shown</option></select></td></tr></tbody></table></foo>"},
		// Outputless containment entries between an option and its implied select
		// are not element metadata and must not be indexed as such.
		{"<foo><option><optgroup><option>",
			"<foo><select><option><optgroup><option></option></optgroup>" +
				"</option></select></foo>"},
		// These starts stay in select mode, so their text remains in select.
		{"<foo><select><hr>kept", "<foo><select><hr />kept</select></foo>"},
		{"<foo><select><button>kept", "<foo><select><button>kept</button></select></foo>"},
	} {
		assertRoundTripAndBalanced(t, noTextInFoo, c[0], c[1])
	}

	textInFoo := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		ToFactory()
	for _, c := range [][2]string{
		{"<foo><select><option>safe<input>tail",
			"<foo><select><option>safe</option></select><input />tail</foo>"},
		{"<foo><select><option>safe<select>tail",
			"<foo><select><option>safe</option></select>tail</foo>"},
	} {
		assertRoundTripAndBalanced(t, textInFoo, c[0], c[1])
	}

	// A retained HTML template bounds the select's scope.
	templateNames := []string{
		"foo", "select", "template", "option",
		"input", "keygen", "textarea", "u",
	}
	keptTemplate := NewHtmlPolicyBuilder().
		AllowElements(templateNames...).
		AllowWithoutAttributes(templateNames...).
		DisallowTextIn("foo").
		ToFactory()
	for _, c := range [][2]string{
		{"<foo><select><template><input>shown</template></select>hidden",
			"<foo><select><template><input />shown</template></select></foo>"},
		{"<foo><select><template><keygen>shown</template></select>hidden",
			"<foo><select><template><keygen />shown</template></select></foo>"},
		{"<foo><select><template><textarea>shown</textarea></template>" +
			"</select>hidden",
			"<foo><select><template><textarea></textarea>shown</template>" +
				"</select></foo>"},
		{"<foo><select><template><select><option>shown</option></select>" +
			"</template></select>hidden",
			"<foo><select><template><select><option>shown</option></select>" +
				"</template></select></foo>"},
		// The nested select start is ignored after closing the outer one.
		{"<foo><template><option><select><select><option>",
			"<foo><template><option><select></select></option>" +
				"<option></option></template></foo>"},
		// The outer select is likewise out of scope when containment implies an
		// inner select for an option below another template descendant.
		{"<foo><select><template><u><option>shown",
			"<foo><select><template><u><select><option>shown</option>" +
				"</select></u></template></select></foo>"},
	} {
		assertRoundTripAndBalanced(t, keptTemplate, c[0], c[1])
	}

	// Table and MathML-looking starts are ignored by an output parser in select
	// mode, so the later option still closes the earlier option.
	ignoredSelectStarts := NewHtmlPolicyBuilder().
		AllowElements("foo", "select", "option", "math", "mtext", "table").
		AllowWithoutAttributes(
			"foo", "select", "option", "math", "mtext", "table").
		DisallowTextIn("foo").
		ToFactory()
	assertRoundTripAndBalanced(t, ignoredSelectStarts,
		"<foo><option><math><mtext><mtext><table><option>",
		"<foo><select><option><math><mtext><mtext><table></table>"+
			"</mtext></mtext></math></option><option></option></select>"+
			"</foo>")

	// The output name decides.
	mappedToInput := NewHtmlPolicyBuilder().
		AllowElements("foo", "select", "option", "input", "b").
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "input", attrs, true
			}), "bar").
		AllowWithoutAttributes("bar", "input").
		DisallowTextIn("foo").
		ToFactory()
	assertRoundTripAndBalanced(t, mappedToInput,
		"<foo><select><option>safe<bar>hidden</bar><b>shown</b>hidden",
		"<foo><select><option>safe</option></select><input />"+
			"<b>shown</b></foo>")
	mappedFromInput := NewHtmlPolicyBuilder().
		AllowElements("foo", "select", "option", "div", "b").
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "div", attrs, true
			}), "input").
		AllowWithoutAttributes("input").
		DisallowTextIn("foo").
		ToFactory()
	assertRoundTripAndBalanced(t, mappedFromInput,
		"<foo><select><option>safe<input>kept<b>shown</b></select>",
		"<foo><select><option>safe<div></div>kept<b>shown</b></option>"+
			"</select></foo>")
}

// TestSelectSelectContentAtTheNestingLimitRoundTrips: the synthetic item nests
// nothing in the output, so it does not consume the nesting budget.
func TestSelectSelectContentAtTheNestingLimitRoundTrips(t *testing.T) {
	names := []string{"div", "select", "svg", "ul", "li", "b"}
	p := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		ToFactory()
	inners := []string{
		"<select>x</select>", "<select><svg>x</svg></select>",
		"<select><li>x</li></select>", "<select><ul><li>x</li></ul></select>",
		"<select><b>x</b></select>", "<select><div>x</div></select>",
		"<select><b>x</b></select>y",
	}
	for _, inner := range inners {
		for _, depth := range []int{252, 253, 254, 255, 256} {
			input := nest(inner, depth)
			out := p.Sanitize(input)
			again := p.Sanitize(out)
			if out != again {
				t.Errorf("%s at depth %d: sanitize of the output = %q, want %q",
					inner, depth, again, out)
			}
			if !strings.Contains(out, "x") {
				t.Errorf("%s at depth %d: sanitize = %q, which loses the text",
					inner, depth, out)
			}
		}
	}
	// The li at the 256th level is emitted; one level deeper it is not, and the
	// text flattens into the list.  Both read back the same.
	if got, want := nest("<select><ul><li>x</li></ul></select>", 253),
		p.Sanitize(nest("<select><li>x</li></select>", 253)); got != want {
		t.Errorf("sanitize = %q, want %q", want, got)
	}
	if got, want := nest("<select><ul></ul>x</select>", 254),
		p.Sanitize(nest("<select><li>x</li></select>", 254)); got != want {
		t.Errorf("sanitize = %q, want %q", want, got)
	}
	// With the select itself at the limit, its item still holds the content the
	// child would have held, and the select is not closed for it.
	if got, want := nest("<select>x</select>y", 255),
		p.Sanitize(nest("<select><b>x</b></select>y", 255)); got != want {
		t.Errorf("sanitize = %q, want %q", want, got)
	}
	if got, want := nest("<select>x</select>", 255),
		p.Sanitize(nest("<select><div>x</div></select>", 255)); got != want {
		t.Errorf("sanitize = %q, want %q", want, got)
	}
}

// TestSelectFreeWrappersApplyUnderEveryOtherContainer: item 9 of #492.  The
// containment metadata's select around a free option or optgroup, and its list
// around a free list item, apply under any container that is not one of the few
// that hold the element directly.
func TestSelectFreeWrappersApplyUnderEveryOtherContainer(t *testing.T) {
	names := []string{
		"ul", "ol", "li", "select", "option", "optgroup", "table", "tbody",
		"tr", "td", "th", "span", "u", "var", "video", "tt", "div", "p", "b"}
	p := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		ToFactory()
	for _, c := range [][2]string{
		// Containers whose element index is past the wrapper's set.
		{"<ul><option>x", "<ul><li><select><option>x</option></select></li></ul>"},
		{"<ul><optgroup>x", "<ul><li><select><optgroup>x</optgroup></select></li></ul>"},
		{"<span><option>x", "<span><select><option>x</option></select></span>"},
		{"<u><optgroup>x", "<u><select><optgroup>x</optgroup></select></u>"},
		{"<var><li>x", "<var><ul><li>x</li></ul></var>"},
		{"<video><li>x", "<video><ul><li>x</li></ul></video>"},
		{"<table><th><option>x",
			"<table><tbody><tr><th><select><option>x</option></select></th></tr>" +
				"</tbody></table>"},
		{"<table><td>x<option>y",
			"<table><tbody><tr><td>x<select><option>y</option></select></td>" +
				"</tr></tbody></table>"},
		{"<ul><li>x</li><option>y",
			"<ul><li>x</li><li><select><option>y</option></select></li></ul>"},
		// Containers before it, and the containers that hold the element
		// directly, are as they were.
		{"<div><option>x", "<div><select><option>x</option></select></div>"},
		{"<u><li>x", "<u><ul><li>x</li></ul></u>"},
		{"<ul><li>x", "<ul><li>x</li></ul>"},
		{"<select><option>x", "<select><option>x</option></select>"},
		{"<select><optgroup><option>x",
			"<select><optgroup><option>x</option></optgroup></select>"},
		{"<table><tr><td>x", "<table><tbody><tr><td>x</td></tr></tbody></table>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
	// The issue's shape: the option's cell is dropped by the policy, and an
	// optgroup beside it, or in the cell's place, gets its select too.
	noTable := NewHtmlPolicyBuilder().
		AllowElements("select", "option", "optgroup", "p", "b", "div", "ul", "li").
		AllowWithoutAttributes("select", "option", "optgroup", "p", "b",
			"div", "ul", "li").
		ToFactory()
	for _, c := range [][2]string{
		{"<table><th><option>tail", "<select><option>tail</option></select>"},
		{"<table><th><optgroup>tail", "<select><optgroup>tail</optgroup></select>"},
		{"<table><tr><td><optgroup>a</optgroup><option>b",
			"<select><optgroup>a</optgroup><option>b</option></select>"},
		{"<td><optgroup>tail", "<select><optgroup>tail</optgroup></select>"},
		{"<table><td><ul><optgroup>x",
			"<ul><li><select><optgroup>x</optgroup></select></li></ul>"},
	} {
		assertRoundTripAndBalanced(t, noTable, c[0], c[1])
	}
	// With the table kept and only the cell dropped, the option's select lands
	// where a browser foster-parents one written in a row.
	noCell := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "select", "option", "optgroup").
		AllowWithoutAttributes("table", "tbody", "tr", "td", "select",
			"option", "optgroup").
		ToFactory()
	for _, c := range [][2]string{
		{"<table><th><option>tail",
			"<table><tbody><tr></tr></tbody></table>" +
				"<select><option>tail</option></select>"},
		{"<table><th><optgroup>tail",
			"<table><tbody><tr></tr></tbody></table>" +
				"<select><optgroup>tail</optgroup></select>"},
		{"<table><caption><option>tail",
			"<table></table><select><option>tail</option></select>"},
		{"<table><td><table><th><option>tail",
			"<table><tbody><tr><td><table><tbody><tr></tr></tbody></table>" +
				"<select><option>tail</option></select></td></tr></tbody></table>"},
		// The balancer closes a table it pushes content out of, as it does for
		// text, so the cell after the option opens a new one.
		{"<table><th><option>a</option></th><td>b",
			"<table><tbody><tr></tr></tbody></table>" +
				"<select><option>a</option></select>" +
				"<table><tbody><tr><td>b</td></tr></tbody></table>"},
		// The dropped cell still closes what it holds at its end tag: text after
		// it is not the option's.
		{"<table><th><option>a</th>b",
			"<table><tbody><tr></tr></tbody></table>" +
				"<select><option>a</option></select>b"},
		// Dropped elements between the cell and the option, of any name, change
		// nothing: the output's row is what holds the option.
		{"<table><th><p><option>a</p></th>b",
			"<table><tbody><tr></tr></tbody></table>" +
				"<select><option>a</option></select>b"},
		{"<table><th><b><i><optgroup>a",
			"<table><tbody><tr></tr></tbody></table>" +
				"<select><optgroup>a</optgroup></select>"},
		{"<table><th><template><option>a",
			"<table><tbody><tr></tr></tbody></table>" +
				"<select><option>a</option></select>"},
	} {
		assertRoundTripAndBalanced(t, noCell, c[0], c[1])
	}
	// A kept element around the table holds the select; a kept formatting element
	// inside the dropped cell is pushed out with it; a row holding the option
	// directly is closed and the next row opens a new table.
	names3 := []string{
		"table", "tbody", "tr", "td", "select", "option", "div", "b"}
	noCellDiv := NewHtmlPolicyBuilder().
		AllowElements(names3...).
		AllowWithoutAttributes(names3...).
		ToFactory()
	for _, c := range [][2]string{
		{"<div><table><th><option>x",
			"<div><table><tbody><tr></tr></tbody></table>" +
				"<select><option>x</option></select></div>"},
		{"<table><th><b><option>x</b>y</th>z",
			"<table><tbody><tr></tr></tbody></table>" +
				"<b><select><option>x</option></select></b>yz"},
		{"<table><tr><option>x</option></tr><tr><td>y",
			"<table><tbody><tr></tr></tbody></table>" +
				"<select><option>x</option></select>" +
				"<table><tbody><tr><td>y</td></tr></tbody></table>"},
	} {
		assertRoundTripAndBalanced(t, noCellDiv, c[0], c[1])
	}
	// Hostile content around the wrapper is still removed, with the link
	// allowed so that its URL is what the policy judges.
	withLinks := p.And(NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowStandardUrlProtocols().
		AllowWithoutAttributes("a").
		ToFactory())
	assertRoundTripAndBalanced(t, withLinks,
		"<span><option onmouseover=alert(1)>x</option>"+
			"<a href=javascript:alert(1)>y</a><a href=https://e/>z</a></span>",
		"<span><select><option>x</option><a>y</a>"+
			"<a href=\"https://e/\">z</a></select></span>")
	for _, c := range [][2]string{
		{"<span><option onmouseover=alert(1)>x</option>" +
			"<a href=javascript:alert(1)>y</a></span>",
			"<span><select><option>x</option>y</select></span>"},
		{"<var><li onclick=alert(1)><img src=x onerror=alert(1)>x",
			"<var><ul><li>x</li></ul></var>"},
		{"<table><th><option>x</option></th></tr></table>" +
			"<script>alert(1)</script>y",
			"<table><tbody><tr><th><select><option>x</option></select></th>" +
				"</tr></tbody></table>y"},
		// The style inside an option is text there, as CVE-2021-42575 requires,
		// with or without the select around it.
		{"<u><option>x<style>*{}</style>y",
			"<u><select><option>x*{}y</option></select></u>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
		if strings.Contains(p.Sanitize(c[0]), "alert") {
			t.Errorf("%q keeps its payload", c[0])
		}
	}
}

// TestSelectOptionUnderDroppedTemplateGetsItsSelect: items 9 and 2 of #492.  A
// template holds an option directly, as a browser's does, so no select is implied
// for one there.  A template the policy dropped or renamed establishes none in
// the output.
func TestSelectOptionUnderDroppedTemplateGetsItsSelect(t *testing.T) {
	names := []string{
		"u", "table", "tbody", "tr", "td", "select", "option", "optgroup"}
	noTemplate := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		ToFactory()
	for _, c := range [][2]string{
		{"<u><template><option>x", "<u><select><option>x</option></select></u>"},
		{"<u><template><optgroup>x", "<u><select><optgroup>x</optgroup></select></u>"},
		{"<table><template><option>x", "<table></table><select><option>x</option></select>"},
		{"<table><tr><template><option>x",
			"<table><tbody><tr></tr></tbody></table>" +
				"<select><option>x</option></select>"},
		{"<table><td><template><option>x",
			"<table><tbody><tr><td><select><option>x</option></select></td></tr>" +
				"</tbody></table>"},
		{"<table><template><option>a</option></template><tr><td>b",
			"<table></table><select><option>a</option></select>" +
				"<table><tbody><tr><td>b</td></tr></tbody></table>"},
		// Hostile content in the option's place is still removed.  The script
		// inside the option is text there, as CVE-2021-42575 requires.
		{"<u><template><option onclick=alert(1)>x<script>alert(1)</script>y",
			"<u><select><option>xalert(1)y</option></select></u>"},
		{"<table><template><option>x<img src=x onerror=alert(1)>",
			"<table></table><select><option>x</option></select>"},
	} {
		assertRoundTripAndBalanced(t, noTemplate, c[0], c[1])
		out := noTemplate.Sanitize(c[0])
		if strings.Contains(out, "<script") || strings.Contains(out, "onclick") ||
			strings.Contains(out, "onerror") || strings.Contains(out, "<img") {
			t.Errorf("%q keeps its payload: %q", c[0], out)
		}
	}
	// A template the policy renames is the option's container in the output.
	renamed := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "u", attrs, true
			}), "template").
		ToFactory()
	assertRoundTripAndBalanced(t, renamed, "<u><template><option>x",
		"<u><u><select><option>x</option></select></u></u>")
	renamedToTable := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "table", attrs, true
			}), "template").
		ToFactory()
	assertRoundTripAndBalanced(t, renamedToTable, "<u><template><option>x",
		"<u><table></table><select><option>x</option></select></u>")
	// With the cell dropped as well, the select is pushed out of the table that
	// remains.
	noCellNoTemplate := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "select", "option").
		AllowWithoutAttributes("table", "tbody", "tr", "select", "option").
		ToFactory()
	assertRoundTripAndBalanced(t, noCellNoTemplate, "<table><td><template><option>x",
		"<table><tbody><tr></tr></tbody></table><select><option>x</option></select>")
	// Under a select, the template sits above the select's own logical list
	// item, which has no output; the option's judgment stops there.
	pOnly := NewHtmlPolicyBuilder().AllowElements("p").ToFactory()
	selectOnly := NewHtmlPolicyBuilder().AllowElements("select", "option").ToFactory()
	for _, c := range [][2]string{
		{"<select><template><option>x", "x"},
		{"<select><optgroup><template><option>x", "x"},
	} {
		assertRoundTripAndBalanced(t, pOnly, c[0], c[1])
		assertRoundTripAndBalanced(t, selectOnly, c[0],
			"<select><option>x</option></select>")
		assertRoundTripAndBalanced(t, Sanitizers.BLOCKS.And(Sanitizers.TABLES),
			c[0], "x")
	}
	// A template the policy keeps still holds the option directly.
	withTemplate := NewHtmlPolicyBuilder().
		AllowElements("u", "template", "select", "option").
		ToFactory()
	assertRoundTripAndBalanced(t, withTemplate, "<u><template><option>x",
		"<u><template><option>x</option></template></u>")
}

// TestSelectListItemStartClosesTheOpenItemThroughFormatting: item 8 of #492.  A
// browser's list item start tag closes an open list item before it inserts the
// new one, walking down its stack past the formatting elements open inside that
// item.
func TestSelectListItemStartClosesTheOpenItemThroughFormatting(t *testing.T) {
	names := []string{
		"ul", "ol", "li", "b", "i", "a", "span", "div", "p", "h1", "form",
		"table", "tbody", "tr", "td", "template"}
	p := NewHtmlPolicyBuilder().
		AllowElements(names...).
		AllowWithoutAttributes(names...).
		AllowAttributes("href").OnElements("a").
		AllowStandardUrlProtocols().
		ToFactory()
	for _, c := range [][2]string{
		{"<ul><li><b>x<li>y", "<ul><li><b>x</b></li><li><b>y</b></li></ul>"},
		{"<ul><li><b><i>x<li>y",
			"<ul><li><b><i>x</i></b></li><li><b><i>y</i></b></li></ul>"},
		{"<ul><li><b>x<li>y<li>z",
			"<ul><li><b>x</b></li><li><b>y</b></li><li><b>z</b></li></ul>"},
		{"<ol><li><b>x<li>y</b>z", "<ol><li><b>x</b></li><li><b>y</b>z</li></ol>"},
		// The rule steps over address, div and p, and over anything that is not
		// special at all.
		{"<ul><li><div>d<li>y", "<ul><li><div>d</div></li><li>y</li></ul>"},
		{"<ul><li><p>p<li>y", "<ul><li><p>p</p></li><li>y</li></ul>"},
		{"<ul><li><span>s<li>y", "<ul><li><span>s</span></li><li>y</li></ul>"},
		{"<ul><li><b>x<div>d<li>y",
			"<ul><li><b>x<div>d</div></b></li><li><b>y</b></li></ul>"},
		// Formatting the input closed is not resumed, and an item with none open
		// was already closed by the containment rules.
		{"<ul><li><b>x</b><li>y", "<ul><li><b>x</b></li><li>y</li></ul>"},
		{"<ul><li>x<li>y", "<ul><li>x</li><li>y</li></ul>"},
		// A list inside the item is special, so the walk stops there.
		{"<ul><li><b>x<ul><li>y", "<ul><li><b>x<ul><li>y</li></ul></b></li></ul>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
	// Hostile content around the item is still removed.
	for _, c := range [][2]string{
		{"<ul><li><a href=javascript:alert(1)>x<li>y",
			"<ul><li><a>x</a></li><li><a>y</a></li></ul>"},
		{"<ul><li><b onmouseover=alert(1)>x<li>y",
			"<ul><li><b>x</b></li><li><b>y</b></li></ul>"},
		{"<ul><li><a href=\"https://e/\">x<li>y",
			"<ul><li><a href=\"https://e/\">x</a></li><li><a>y</a></li></ul>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
		if strings.Contains(p.Sanitize(c[0]), "alert") {
			t.Errorf("%q keeps its payload", c[0])
		}
	}
	// A script between the items is text the policy removes, and the item still
	// closes.
	assertRoundTripAndBalanced(t, p,
		"<ul><li><b>x<li><script>alert(1)</script>y",
		"<ul><li><b>x</b></li><li><b>y</b></li></ul>")
	// An element the parsing algorithm calls special, other than the three the
	// rule steps over, stops the walk.
	for _, c := range [][2]string{
		{"<ul><li><h1>h<li>y", "<ul><li><h1>h<ul><li>y</li></ul></h1></li></ul>"},
		{"<ul><li><form>f<li>y", "<ul><li><form>f<ul><li>y</li></ul></form></li></ul>"},
		{"<ul><li><template><li>y",
			"<ul><li><template><ul><li>y</li></ul></template></li></ul>"},
	} {
		assertRoundTripAndBalanced(t, p, c[0], c[1])
	}
	// A table this receiver closed in the output to put the item in front of it
	// bounds nothing a browser reading that output can see.
	assertRoundTripAndBalanced(t, p, "<ul><li><b>x<table><li>y",
		"<ul><li><b>x<table></table></b></li><li><b>y</b></li></ul>")
	// Formatting is not reconstructed inside an element whose content the lexer
	// reads as text.
	rawNames := []string{
		"ul", "li", "em", "span", "textarea", "style", "x-y", "textArea"}
	raw := NewHtmlPolicyBuilder().
		AllowElements(rawNames...).
		AllowWithoutAttributes(rawNames...).
		AllowTextIn("style", "textarea").
		ToFactory()
	for _, c := range [][2]string{
		{"<span><li><em>x<li><textarea>tail",
			"<span><ul><li><em>x</em></li><li><textarea>tail</textarea></li>" +
				"</ul></span>"},
		{"<span><li><em>x<li><style>tail",
			"<span><ul><li><em>x</em></li><li><style>tail</style></li></ul>" +
				"</span>"},
		{"<span><li><em>x<li><textarea>tail</textarea>after",
			"<span><ul><li><em>x</em></li><li><textarea>tail</textarea>" +
				"<em>after</em></li></ul></span>"},
		{"<span><li><em>x<li><textArea>tail",
			"<span><ul><li><em>x</em></li><li><textArea>tail</textArea></li>" +
				"</ul></span>"},
		{"<span><li><em>x<li><x-y><textArea>tail",
			"<span><ul><li><em>x</em></li><li><x-y><textArea>tail</textArea>" +
				"</x-y></li></ul></span>"},
		{"<span><li><em>x<li><textArea><x-y>tail",
			"<span><ul><li><em>x</em></li><li><textArea><x-y>tail</x-y>" +
				"</textArea></li></ul></span>"},
		// Hostile content in that text stays text.
		{"<span><li><em>x<li><textarea>&lt;/textarea&gt;&lt;img src=x " +
			"onerror=alert(1)&gt;",
			"<span><ul><li><em>x</em></li><li><textarea>&lt;/textarea&gt;" +
				"&lt;img src&#61;x onerror&#61;alert(1)&gt;</textarea></li></ul>" +
				"</span>"},
		{"<span><li><em>x<li><style>&lt;/style&gt;&lt;script&gt;alert(1)" +
			"&lt;/script&gt;",
			"<span><ul><li><em>x</em></li><li><style>&lt;/style&gt;&lt;script" +
				"&gt;alert(1)&lt;/script&gt;</style></li></ul></span>"},
	} {
		assertRoundTripAndBalanced(t, raw, c[0], c[1])
		out := raw.Sanitize(c[0])
		if strings.Contains(out, "<img") || strings.Contains(out, "<script") {
			t.Errorf("%q keeps its payload: %q", c[0], out)
		}
	}
	assertRoundTripAndBalanced(t, raw,
		"<ul><li><em>x<li><textarea>tail</textarea>after",
		"<ul><li><em>x</em></li><li><textarea>tail</textarea>"+
			"<em>after</em></li></ul>")
	// Formatting is reconstructed only where it needs no wrapper implied under
	// the container.
	listRaw := []string{"ul", "ol", "li", "b", "style", "script"}
	listRawPolicy := NewHtmlPolicyBuilder().
		AllowElements(listRaw...).
		AllowWithoutAttributes(listRaw...).
		AllowTextIn("style", "script").
		ToFactory()
	for _, c := range [][2]string{
		{"<ul><li><b>x<li>y</li><style>s</style>",
			"<ul><li><b>x</b></li><li><b>y</b></li><style>s</style></ul>"},
		{"<ol><li><b>x<li>y</li><script>t</script>",
			"<ol><li><b>x</b></li><li><b>y</b></li><script>t</script></ol>"},
	} {
		assertRoundTripAndBalanced(t, listRawPolicy, c[0], c[1])
	}
	// One list item after another over the same open formatting element keeps
	// at most three of a name, as a browser's Noah's Ark clause does.
	var manyItems strings.Builder
	manyItems.WriteString("<ul>")
	for i := 0; i < 400; i++ {
		manyItems.WriteString("<li><b>")
	}
	amplified := Sanitizers.BLOCKS.And(Sanitizers.FORMATTING).Sanitize(manyItems.String())
	if len(amplified) >= manyItems.Len()*8 {
		t.Errorf("amplified length %d from %d", len(amplified), manyItems.Len())
	}
	// An element the policy dropped bounds nothing in the output.
	itemsOnly := NewHtmlPolicyBuilder().
		AllowElements("li", "div", "b").
		AllowWithoutAttributes("li", "div", "b").
		ToFactory()
	assertRoundTripAndBalanced(t, itemsOnly, "<li><div><h1><li>",
		"<li><div></div></li><li></li>")
	assertRoundTripAndBalanced(t, itemsOnly, "<li><div><template><li>",
		"<li><div></div></li><li></li>")
	// A name the specification calls special but Chrome does not is not a
	// barrier here either.
	dialogNames := []string{"ul", "li", "dialog", "b"}
	dialogs := NewHtmlPolicyBuilder().
		AllowElements(dialogNames...).
		AllowWithoutAttributes(dialogNames...).
		ToFactory()
	assertRoundTripAndBalanced(t, dialogs, "<ul><li><dialog>d<li>y",
		"<ul><li><dialog>d</dialog></li><li>y</li></ul>")
	// The item a select keeps for content it cannot hold is none of the input's.
	selectNames := []string{"select", "option", "ul", "li"}
	selects := NewHtmlPolicyBuilder().
		AllowElements(selectNames...).
		AllowWithoutAttributes(selectNames...).
		ToFactory()
	assertRoundTripAndBalanced(t, selects, "<select>x<li>y",
		"<select>x</select><ul><li>y</li></ul>")
	assertRoundTripAndBalanced(t, selects, "<select><option>x<li>y",
		"<select><option>x<ul><li>y</li></ul></option></select>")
	// The issue's shape, and an item whose formatting the policy drops.
	blocksFormatting := Sanitizers.BLOCKS.And(Sanitizers.FORMATTING)
	assertRoundTripAndBalanced(t, blocksFormatting, "<math><b>x</math><li>y<li>z",
		"<b>x</b><ul><li><b>y</b></li><li><b>z</b></li></ul>")
	assertRoundTripAndBalanced(t, blocksFormatting, "<ul><li><b>x<li>y</li></ul>after",
		"<ul><li><b>x</b></li><li><b>y</b></li></ul><b>after</b>")
	assertRoundTripAndBalanced(t, Sanitizers.BLOCKS, "<ul><li><b>x<li>y<li>z",
		"<ul><li>x</li><li>y</li><li>z</li></ul>")
}

// TestSelectListItemStartKeepsSelectAndForeignOutputContexts: the item-start
// walk keeps the output contexts that make it a fixed point.
func TestSelectListItemStartKeepsSelectAndForeignOutputContexts(t *testing.T) {
	droppedSelect := NewHtmlPolicyBuilder().
		AllowElements("ul", "li", "script").
		AllowWithoutAttributes("ul", "li", "script").
		AllowTextIn("script").
		ToFactory()
	assertRoundTripAndBalanced(t, droppedSelect,
		"<li><optgroup><li><script><hr>",
		"<ul><li><ul><li><script></script>&lt;hr&gt;</li></ul></li></ul>")

	// A breakout start has already popped the input's SVG root, but closing the
	// output item across that still-open root would turn foreign PCDATA into
	// HTML raw text.
	foreignRaw := NewHtmlPolicyBuilder().
		AllowElements("ul", "li", "u", "label", "svg", "script", "style").
		AllowWithoutAttributes("ul", "li", "u", "label", "svg", "script", "style").
		AllowTextIn("script", "style").
		ToFactory()
	hostile := "<li><u><Svg><li><script></col><img src=x onerror=alert(1)></script>"
	escaped := "<ul><li><u><svg><ul><li><script>&lt;/col&gt;&lt;img src&#61;x " +
		"onerror&#61;alert(1)&gt;</script></li></ul></svg></u></li></ul>"
	assertRoundTripAndBalanced(t, foreignRaw, hostile, escaped)
	if strings.Contains(foreignRaw.Sanitize(hostile), "<img") {
		t.Errorf("sanitize keeps its payload")
	}
	assertRoundTripAndBalanced(t, foreignRaw,
		"<li><label><svg><li><svg></svg><style></ul>",
		"<ul><li><label><svg><ul><li><svg></svg><style>&lt;/ul&gt;</style>"+
			"</li></ul></svg></label></li></ul>")

	// The reduced li/option residual from #494 stays nested on both passes.
	itemsAndOptions := NewHtmlPolicyBuilder().
		AllowElements("li", "option").
		AllowWithoutAttributes("li", "option").
		ToFactory()
	assertRoundTripAndBalanced(t, itemsAndOptions,
		"<ul><option></select><strong><textArea><li>",
		"<li><option></option><li></li></li>")
}

// TestSelectTablePartUnderDroppedTemplateGetsItsTable: item 2 of #492.  A
// template holds a caption or column group directly, so the containment metadata
// implies no table for one there.
func TestSelectTablePartUnderDroppedTemplateGetsItsTable(t *testing.T) {
	for _, c := range [][2]string{
		{"<template><ul><math><caption>TEXT", "<table><caption>TEXT</caption></table>"},
		{"<template><ul><svg><caption>TEXT", "<table><caption>TEXT</caption></table>"},
		{"<template><ul><math><colgroup>TEXT", "<table><colgroup></colgroup></table>TEXT"},
		{"<template><caption>TEXT", "<table><caption>TEXT</caption></table>"},
		{"<template><caption>TEXT</caption></template>after",
			"<table><caption>TEXT</caption></table>after"},
		{"<div><template><caption>TEXT", "<table><caption>TEXT</caption></table>"},
		// A cell already got its table there.
		{"<template><ul><math><td>TEXT",
			"<table><tbody><tr><td>TEXT</td></tr></tbody></table>"},
		// Hostile content in the caption's place is still removed.
		{"<template><caption><script>alert(1)</script>TEXT",
			"<table><caption>TEXT</caption></table>"},
		{"<template><ul><math><caption onclick=alert(1)>TEXT" +
			"<img src=x onerror=alert(1)>",
			"<table><caption>TEXT</caption></table>"},
	} {
		assertRoundTripAndBalanced(t, Sanitizers.TABLES, c[0], c[1])
	}
	// A dropped template bounds no table scope in the output.
	for _, c := range [][2]string{
		{"<table><colgroup><template><caption>x",
			"<table><colgroup></colgroup></table>" +
				"<table><caption>x</caption></table>"},
		// A col is held directly by a template too.
		{"<template><col>x", "<table><colgroup><col /></colgroup></table>x"},
		{"<template><ul><math><col>x", "<table><colgroup><col /></colgroup></table>x"},
		{"<template><colgroup onclick=alert(1)><col onclick=alert(1)>" +
			"<script>alert(1)</script>x",
			"<table><colgroup><col /></colgroup></table>x"},
	} {
		assertRoundTripAndBalanced(t, Sanitizers.TABLES, c[0], c[1])
		if strings.Contains(Sanitizers.TABLES.Sanitize(c[0]), "alert") {
			t.Errorf("%q keeps its payload", c[0])
		}
	}
	// Text the policy disallows in the template is not the caption's.
	noTemplateText := NewHtmlPolicyBuilder().
		AllowElements("table", "caption", "colgroup", "col").
		DisallowTextIn("template").
		ToFactory()
	if noTemplateText.Sanitize("<caption>TEXT</caption>") !=
		noTemplateText.Sanitize("<template><caption>TEXT</caption></template>") {
		t.Errorf("the template changes the caption's text gate")
	}
	assertRoundTripAndBalanced(t, noTemplateText,
		"<template><caption>TEXT</caption></template>",
		"<table><caption>TEXT</caption></table>")
	// A part under a template inside an open table keeps the shape it has
	// without this change.
	for _, c := range []string{
		"<table><tr><td><template><caption>x",
		"<table><tbody><template><colgroup>x",
	} {
		want := Sanitizers.TABLES.Sanitize(strings.Replace(c, "<template>", "", 1))
		if got := Sanitizers.TABLES.Sanitize(Sanitizers.TABLES.Sanitize(c)); got != want {
			t.Errorf("%q: sanitize twice = %q, want %q", c, got, want)
		}
	}
	// The template's place is judged in the output.
	assertRoundTripAndBalanced(t, Sanitizers.TABLES, "<u><template><caption>TEXT",
		"<table><caption>TEXT</caption></table>")
	assertRoundTripAndBalanced(t, Sanitizers.TABLES, "<u><template><colgroup>TEXT",
		"<table><colgroup></colgroup></table>TEXT")
	// A policy that drops the caption itself still gets the part's table.
	noCaption := NewHtmlPolicyBuilder().
		AllowElements("table", "tr", "td", "u").
		ToFactory()
	if noCaption.Sanitize("<caption>x") != noCaption.Sanitize("<template><caption>x") {
		t.Errorf("the template changes the caption's judgment")
	}
	assertRoundTripAndBalanced(t, noCaption, "<template><caption>x", "<table></table>x")
	// With the list kept, the caption's table stands beside the list.
	assertRoundTripAndBalanced(t, Sanitizers.BLOCKS.And(Sanitizers.TABLES),
		"<template><ul><math><caption>TEXT",
		"<ul><li></li></ul><table><caption>TEXT</caption></table>")
	// A template the policy keeps still holds the caption directly.
	withTemplate := NewHtmlPolicyBuilder().
		AllowElements("table", "caption", "colgroup", "template").
		ToFactory()
	assertRoundTripAndBalanced(t, withTemplate,
		"<template><caption>TEXT</caption></template>",
		"<template><caption>TEXT</caption></template>")
}
