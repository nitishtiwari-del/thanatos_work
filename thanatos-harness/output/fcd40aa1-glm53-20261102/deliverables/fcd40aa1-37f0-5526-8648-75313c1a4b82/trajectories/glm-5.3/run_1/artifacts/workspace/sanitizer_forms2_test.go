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

// More tests for forms and tables, carried over from the original's
// HtmlSanitizerTest.

package htmlsanitizer

import (
	"strings"
	"testing"
)

// tableMutationPolicy allows every element in the original's list, then maps
// firstInput to firstOutput and secondInput to secondOutput.
func tableMutationPolicy(firstInput, firstOutput, secondInput, secondOutput string) *PolicyFactory {
	all := []string{
		"table", "caption", "colgroup", "col", "thead", "tbody", "tfoot",
		"tr", "td", "th", "form", "template", "div", "p", "span", "b",
		"strong", "i", "select", "option", "svg", "g", "foreignObject",
		"textArea", "math", "mrow", "mtext", "style", "script",
		"textarea", "noscript", "title", "xmp", "iframe", "foo", "bar",
	}
	unchanged := make([]string, 0, len(all))
	for _, name := range all {
		if name == firstInput || (name == secondInput && secondInput != firstInput) {
			continue
		}
		unchanged = append(unchanged, name)
	}
	b := NewHtmlPolicyBuilder().
		AllowElements(unchanged...).
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return firstOutput, nil, firstOutput != ""
			}), firstInput)
	if secondInput != firstInput {
		b = b.AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return secondOutput, nil, secondOutput != ""
			}), secondInput)
	}
	return b.
		AllowTextIn(
			"form", "td", "th", "div", "p", "span", "b", "strong", "i",
			"style", "script", "textarea", "noscript", "title", "xmp",
			"iframe").
		AllowWithoutAttributes(all...).
		ToFactory()
}

// TestFormCVE10CommentElementIsNotLiteralContent: a comment element is not
// literal content, so its content is markup.
func TestFormCVE10CommentElementIsNotLiteralContent(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("comment", "img").
		AllowTextIn("comment").
		AllowAttributes("src").OnElements("img").
		AllowUrlProtocols("https").
		ToFactory()
	for _, c := range [][2]string{
		{"<comment><img src=x onerror=alert(1)></comment>",
			"<comment><img src=\"x\" /></comment>"},
		{"<comment>x<img src=x onerror=alert(1)//</comment>",
			"<comment>x<img src=\"x\" /></comment>"},
		{"<comment>a &lt;b&gt; c</comment>", "<comment>a &lt;b&gt; c</comment>"},
	} {
		if got := policy.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestFormTableModeFormWithDroppedRowGroupKeepsOneTable: with the form directly
// in a dropped tbody, the output parser implies the tbody only at the row, so
// the form becomes a child of the table rather than of the row group.
func TestFormTableModeFormWithDroppedRowGroupKeepsOneTable(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("table", "tr", "td", "form").
		AllowAttributes("id").OnElements("form").
		ToFactory()
	for _, c := range [][2]string{
		{"<table><tr><form id=f><td>c</td></tr></table>",
			"<table><tr><form id=\"f\"></form><td>c</td></tr></table>"},
		{"<table><tr><td>a</td><form id=f><td>b</td></tr></table>",
			"<table><tr><td>a</td><form id=\"f\"></form><td>b</td></tr></table>"},
	} {
		out := p.Sanitize(c[0])
		if out != c[1] {
			t.Errorf("%q: sanitize = %q, want %q", c[0], out, c[1])
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%q: sanitize of the output = %q, want %q", c[0], again, out)
		}
	}
	input := "<table><tbody><form id=f><tr><td>c</td></tr></tbody></table>"
	out := p.Sanitize(input)
	want := "<table><form id=\"f\"></form><tr><td>c</td></tr></table>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestFormTableModeFormWithDroppedHeaderGroupStillRetiresTheTable: a dropped
// thead or tfoot is not what the output parser implies again: it implies a tbody
// in its place, and a policy that keeps tbody emits one on the next pass.
func TestFormTableModeFormWithDroppedHeaderGroupStillRetiresTheTable(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "form").
		AllowWithoutAttributes("table", "tbody", "tr", "td", "form").
		ToFactory()
	for _, c := range [][2]string{
		{"<table><thead><form><tr><td>x",
			"<table><form></form></table>" +
				"<table><tbody><tr><td>x</td></tr></tbody></table>"},
		{"<table><tfoot><form><tr><td>x",
			"<table><form></form></table>" +
				"<table><tbody><tr><td>x</td></tr></tbody></table>"},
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

// TestFormInPolicyProducedTableIsRoundTripStable: content after a form cannot
// remain in a policy-produced output table.
func TestFormInPolicyProducedTableIsRoundTripStable(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "table", attrs, true
			}), "template").
		AllowElements("form", "table", "tbody", "tr", "td", "div", "strong").
		AllowTextIn("form", "td", "div", "strong").
		ToFactory()
	for _, c := range [][2]string{
		{"<template><form>x", "<table><form></form></table>x"},
		{"<form><table></form></table><template><form>x",
			"<form><table><form></form></table>" +
				"<table><form></form></table>x</form>"},
		{"<template><form></form><tbody><tr><td>x</td></tr></tbody>",
			"<table><form></form></table>" +
				"<table><tbody><tr><td>x</td></tr></tbody></table>"},
		{"<template><form></form><table><tr><td>x</td></tr></table>",
			"<table><form></form></table>" +
				"<table><tbody><tr><td>x</td></tr></tbody></table>"},
		{"<template><form></form><form>x</form>",
			"<table><form></form></table><form>x</form>"},
		{"<template><form></form><strong>x</strong>",
			"<table><form></form></table><strong>x</strong>"},
		{"<form><table><div></form><template><form>x</form></template>" +
			"<div><form>y</form></div></table>",
			"<form><table></table><div>x<div>y</div></div></form>"},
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

// TestFormInForeignElementRenamedToTableIsRoundTripStable: foreign input names
// renamed to an HTML table use its output form rules.
func TestFormInForeignElementRenamedToTableIsRoundTripStable(t *testing.T) {
	for _, c := range [][3]string{
		{"svg", "<svg><form>x", "<table><form></form></table>x"},
		{"math", "<math><form>x", "<table><form></form></table>x"},
		{"foreignObject", "<svg><foreignObject><form>x",
			"<svg></svg><table><form></form></table>x"},
		{"g", "<svg><g><form>x", "<svg></svg><table><form></form></table>x"},
		{"textArea", "<svg><textArea><form>x",
			"<svg></svg><table><form></form></table>x"},
	} {
		b := NewHtmlPolicyBuilder().
			AllowElementsWithPolicy(FuncElementPolicy(
				func(name string, attrs []string) (string, []string, bool) {
					return "table", attrs, true
				}), c[0]).
			AllowElements("form", "table").
			AllowTextIn("form")
		if c[0] != "svg" {
			b = b.AllowElements("svg")
		}
		p := b.ToFactory()
		out := p.Sanitize(c[1])
		if out != c[2] {
			t.Errorf("%s: sanitize = %q, want %q", c[0], out, c[2])
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%s: sanitize of the output = %q, want %q", c[0], again, out)
		}
	}

	mappedSvg := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "table", attrs, true
			}), "svg").
		AllowElements("form", "table", "template", "foreignObject", "g", "textArea").
		AllowTextIn("form").
		ToFactory()
	for _, c := range [][2]string{
		{"<svg><foreignObject><form>x",
			"<table></table><foreignObject><form>x</form></foreignObject>"},
		{"<svg><g><form>x", "<table></table><g><form>x</form></g>"},
		{"<svg><textArea><form>x", "<table></table><textArea><form>x</form></textArea>"},
		{"<template><svg><form>x", "<template><form>x</form></template>"},
	} {
		out := mappedSvg.Sanitize(c[0])
		if out != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], out, c[1])
		}
		if again := mappedSvg.Sanitize(out); again != out {
			t.Errorf("sanitize of the output = %q, want %q", again, out)
		}
	}

	suppressMappedDescendantText := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "table", attrs, true
			}), "svg").
		AllowElements("form", "table", "foreignObject").
		AllowTextIn("form").
		DisallowTextIn("foreignObject").
		ToFactory()
	suppressedInput := "<svg><foreignObject><form>x</form>after</foreignObject>tail"
	suppressed := suppressMappedDescendantText.Sanitize(suppressedInput)
	want := "<table></table><foreignObject><form>x</form></foreignObject>tail"
	if suppressed != want {
		t.Errorf("sanitize = %q, want %q", suppressed, want)
	}
	if again := suppressMappedDescendantText.Sanitize(suppressed); again != suppressed {
		t.Errorf("sanitize of the output = %q, want %q", again, suppressed)
	}

	mappedMath := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "table", attrs, true
			}), "math").
		AllowElements("form", "table", "template", "mrow", "mtext").
		AllowTextIn("form").
		ToFactory()
	for _, c := range [][2]string{
		{"<math><mrow><form>x", "<table></table><mrow><form>x</form></mrow>"},
		{"<math><mtext><form>x", "<table></table><mtext><form>x</form></mtext>"},
		{"<template><math><form>x", "<template><form>x</form></template>"},
	} {
		out := mappedMath.Sanitize(c[0])
		if out != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], out, c[1])
		}
		if again := mappedMath.Sanitize(out); again != out {
			t.Errorf("sanitize of the output = %q, want %q", again, out)
		}
	}
}

// TestFormForeignFormDoesNotUsePushedOutHtmlTableRules: a foreign form beside a
// pushed-out table keeps its text.
func TestFormForeignFormDoesNotUsePushedOutHtmlTableRules(t *testing.T) {
	p := formTablePolicy()
	input := "<table><svg><form>x</form></svg>" +
		"<tr><td>y</td></tr></table>"
	out := p.Sanitize(input)

	want := "<table></table><svg><form>x</form></svg>" +
		"<table><tbody><tr><td>y</td></tr></tbody></table>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestFormPolicyProducedFormPointerBlocksTableForm: a form introduced by policy
// can make a later table form start ignored.
func TestFormPolicyProducedFormPointerBlocksTableForm(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "form", attrs, true
			}), "div").
		AllowElements("form", "table", "strong", "template", "svg", "g", "math",
			"mrow").
		AllowTextIn("form", "div", "strong").
		ToFactory()
	cases := [][2]string{
		{"<div><table><form>x", "<form><table></table>x</form>"},
		{"<div><table><strong><form>x",
			"<form><table></table><strong>x</strong></form>"},
		{"<table><div><form>x", "<table></table><form>x</form>"},
		{"<form><table></form></table><div><form>x",
			"<form><table><form></form></table><form>x</form></form>"},
		{"<form><table></form></table><div><table><form>x",
			"<form><table><form></form></table>" +
				"<form><table></table>x</form></form>"},
		{"<form><table><div></form></table>" +
			"<template><div><table><strong><form>x",
			"<form><table></table><template><form><table></table>" +
				"<strong><form></form>x</strong></form></template></form>"},
		{"<form><table></form></table><svg><g><div><form>x",
			"<form><table><form></form></table><svg><g>" +
				"<form><form>x</form></form></g></svg></form>"},
		{"<form><table></form></table><math><mrow><div><form>x",
			"<form><table><form></form></table><math><mrow>" +
				"<form><form>x</form></form></mrow></math></form>"},
		{"<form><table><div></form></table><svg><g><div><form>x",
			"<form><table></table><svg><g>" +
				"<form><form>x</form></form></g></svg></form>"},
		{"<form><table><div></form></table><math><mrow><div><form>x",
			"<form><table></table><math><mrow>" +
				"<form><form>x</form></form></mrow></math></form>"},
	}
	for _, c := range cases {
		out := p.Sanitize(c[0])
		if out != c[1] {
			t.Errorf("%q: sanitize = %q, want %q", c[0], out, c[1])
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%q: sanitize of the output = %q, want %q", c[0], again, out)
		}
	}
	if withListener := p.SanitizeWithListener(cases[1][0], noopChangeListener{}, nil); withListener != cases[1][1] {
		t.Errorf("sanitize behind a listener = %q, want %q", withListener, cases[1][1])
	}
}

// TestFormPolicyProducedFormStartUsesOutputContext: policy-produced form starts
// obey output pointer and namespace rules.
func TestFormPolicyProducedFormStartUsesOutputContext(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "form", attrs, true
			}), "div").
		AllowElements("form", "template", "svg").
		AllowTextIn("form", "div").
		ToFactory()
	for _, c := range [][2]string{
		{"<form><div>x", "<form>x</form>"},
		{"<template><form><div>x", "<template><form><form>x</form></form></template>"},
		{"<svg><form><div>x", "<svg><form><form>x</form></form></svg>"},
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

// TestFormFormPointerResetRequiresEmittedTable: a pointer-reset pair requires a
// table in the policy's output scope.
func TestFormFormPointerResetRequiresEmittedTable(t *testing.T) {
	droppedTable := NewHtmlPolicyBuilder().
		AllowElements("form").
		AllowTextIn("form").
		ToFactory()
	dropped := droppedTable.Sanitize("<form><table></form></table>x")
	if want := "<form>x</form>"; dropped != want {
		t.Errorf("sanitize = %q, want %q", dropped, want)
	}
	if again := droppedTable.Sanitize(dropped); again != dropped {
		t.Errorf("sanitize of the output = %q, want %q", again, dropped)
	}

	renamedTable := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "div", attrs, true
			}), "table").
		AllowElements("form", "div").
		AllowTextIn("form").
		ToFactory()
	renamed := renamedTable.Sanitize("<form><table></form></table>x")
	if want := "<form><div></div>x</form>"; renamed != want {
		t.Errorf("sanitize = %q, want %q", renamed, want)
	}
	if again := renamedTable.Sanitize(renamed); again != renamed {
		t.Errorf("sanitize of the output = %q, want %q", again, renamed)
	}
}

// TestFormDeferredFormPointerRetirementFollowsPolicyOutput: a later emitted form
// retires a pointer that no output table could clear.
func TestFormDeferredFormPointerRetirementFollowsPolicyOutput(t *testing.T) {
	input := "<form><table></form></table><div>q<form>x"

	droppedTable := NewHtmlPolicyBuilder().
		AllowElements("form", "div").
		AllowTextIn("form", "div").
		ToFactory()
	dropped := droppedTable.Sanitize(input)
	want := "<form><div>q</div></form><form>x</form>"
	if dropped != want {
		t.Errorf("sanitize = %q, want %q", dropped, want)
	}
	if again := droppedTable.Sanitize(dropped); again != dropped {
		t.Errorf("sanitize of the output = %q, want %q", again, dropped)
	}

	renamedTable := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				return "div", attrs, true
			}), "table").
		AllowElements("form", "div").
		AllowTextIn("form", "div").
		ToFactory()
	renamed := renamedTable.Sanitize(input)
	want = "<form><div></div><div>q</div></form><form>x</form>"
	if renamed != want {
		t.Errorf("sanitize = %q, want %q", renamed, want)
	}
	if again := renamedTable.Sanitize(renamed); again != renamed {
		t.Errorf("sanitize of the output = %q, want %q", again, renamed)
	}
}

// hasId reports whether the attribute list carries id with the given value.
func hasId(attrs []string, value string) bool {
	for i := 0; i+1 < len(attrs); i += 2 {
		if attrs[i] == "id" && attrs[i+1] == value {
			return true
		}
	}
	return false
}

// TestFormDeferredFormPointerRetirementRequiresOutputForm: a dropped or renamed
// later form does not shorten the outer form.
func TestFormDeferredFormPointerRetirementRequiresOutputForm(t *testing.T) {
	input := "<form id=a><table></form></table>" +
		"<div>q<form id=b>x"

	droppedForm := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				if hasId(attrs, "b") {
					return "", nil, false
				}
				return name, attrs, true
			}), "form").
		AllowElements("div").
		AllowAttributes("id").OnElements("form", "div").
		AllowTextIn("form", "div").
		ToFactory()
	dropped := droppedForm.Sanitize(input)
	want := "<form id=\"a\"><div>qx</div></form>"
	if dropped != want {
		t.Errorf("sanitize = %q, want %q", dropped, want)
	}
	if again := droppedForm.Sanitize(dropped); again != dropped {
		t.Errorf("sanitize of the output = %q, want %q", again, dropped)
	}

	renamedForm := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(FuncElementPolicy(
			func(name string, attrs []string) (string, []string, bool) {
				if hasId(attrs, "b") {
					return "div", attrs, true
				}
				return name, attrs, true
			}), "form").
		AllowElements("div").
		AllowAttributes("id").OnElements("form", "div").
		AllowTextIn("form", "div").
		ToFactory()
	renamed := renamedForm.Sanitize(input)
	want = "<form id=\"a\"><div>q<div id=\"b\">x</div></div></form>"
	if renamed != want {
		t.Errorf("sanitize = %q, want %q", renamed, want)
	}
	if again := renamedForm.Sanitize(renamed); again != renamed {
		t.Errorf("sanitize of the output = %q, want %q", again, renamed)
	}
}

// TestFormDroppedTemplateDoesNotHideOutputFormPointer: dropping an input
// template makes its form ordinary in the output.
func TestFormDroppedTemplateDoesNotHideOutputFormPointer(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("form", "table", "div").
		AllowTextIn("form", "div").
		ToFactory()
	input := "<form><table></form></table>" +
		"<template><form>x</form></template>" +
		"<div><form>y</form></div>"
	out := p.Sanitize(input)

	want := "<form><table><form></form></table>" +
		"<form>x</form><div><form>y</form></div></form>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestFormRenamedTableModeFormIsEmpty: a renamed table-mode form is closed under
// its emitted output name.
func TestFormRenamedTableModeFormIsEmpty(t *testing.T) {
	for _, c := range [][3]string{
		{"style", "<table><form>F<tr><td>R</td></tr></table>T",
			"<table><style></style></table>F" +
				"<table><tbody><tr><td>R</td></tr></tbody></table>T"},
		{"div", "<table><div>P<form>F<tr><td>R</td></tr></table>T",
			"<table></table><div>P<div></div>F</div>" +
				"<table><tbody><tr><td>R</td></tr></tbody></table>T"},
		{"textarea", "<table><div>P<form>F<tr><td>R</td></tr></table>T",
			"<table></table><div>P<textarea></textarea>F</div>" +
				"<table><tbody><tr><td>R</td></tr></tbody></table>T"},
		{"svg", "<table><div>P<form>F<tr><td>R</td></tr></table>T",
			"<table></table><div>P<svg></svg>F</div>" +
				"<table><tbody><tr><td>R</td></tr></tbody></table>T"},
		{"math", "<table><div>P<form>F<tr><td>R</td></tr></table>T",
			"<table></table><div>P<math></math>F</div>" +
				"<table><tbody><tr><td>R</td></tr></tbody></table>T"},
		{"tbody", "<table><form>F<tr><td>R</td></tr></table>T",
			"<table><tbody></tbody></table>F" +
				"<table><tbody><tr><td>R</td></tr></tbody></table>T"},
		{"tr", "<table><tbody><form>F<tr><td>R</td></tr></tbody></table>T",
			"<table><tbody><tr></tr></tbody></table>F" +
				"<table><tbody><tr><td>R</td></tr></tbody></table>T"},
	} {
		p := tableFormReplacementPolicy(c[0])
		out := p.Sanitize(c[1])
		if out != c[2] {
			t.Errorf("%s: sanitize = %q, want %q", c[0], out, c[2])
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%s: sanitize of the output = %q, want %q", c[0], again, out)
		}
		if withListener := p.SanitizeWithListener(c[1], noopChangeListener{}, nil); withListener != out {
			t.Errorf("%s: sanitize behind a listener = %q, want %q", c[0], withListener, out)
		}
	}
}

// TestFormTableFormBeforeLiteralAndForeignContent: literal and foreign content
// after a table form remains separate from it.
func TestFormTableFormBeforeLiteralAndForeignContent(t *testing.T) {
	p := formTablePolicy()
	literal := "<table><form><style>x{}</style><script>f()</script>" +
		"<textarea>&lt;b&gt;</textarea><noscript><b>n</b></noscript>" +
		"<tr><td>y</td></tr></table>"
	literalOut := p.Sanitize(literal)
	want := "<table><form></form><style>x{}</style><script>f()</script></table>" +
		"<textarea>&lt;b&gt;</textarea><noscript><b>n</b></noscript>" +
		"<table><tbody><tr><td>y</td></tr></tbody></table>"
	if literalOut != want {
		t.Errorf("sanitize = %q, want %q", literalOut, want)
	}
	if again := p.Sanitize(literalOut); again != literalOut {
		t.Errorf("sanitize of the output = %q, want %q", again, literalOut)
	}

	foreign := "<table><form><svg><g>s</g></svg>" +
		"<math><mrow>m</mrow></math><tr><td>y</td></tr></table>"
	foreignOut := p.Sanitize(foreign)
	want = "<table><form></form></table><svg><g>s</g></svg>" +
		"<math><mrow>m</mrow></math>" +
		"<table><tbody><tr><td>y</td></tr></tbody></table>"
	if foreignOut != want {
		t.Errorf("sanitize = %q, want %q", foreignOut, want)
	}
	if again := p.Sanitize(foreignOut); again != foreignOut {
		t.Errorf("sanitize of the output = %q, want %q", again, foreignOut)
	}
}

// TestFormTableFormOpenAndCloseEventsAreBalanced: the balanced policy event
// stream contains an empty form.
func TestFormTableFormOpenAndCloseEventsAreBalanced(t *testing.T) {
	var events []string
	recorder := &eventRecorder{events: &events}
	sanitize("<table><form id=f><tr><td>y</td></tr></table>", recorder)

	want := []string{
		"openDocument", "openTag table []", "openTag form [id, f]", "closeTag form",
		"openTag tbody []", "openTag tr []", "openTag td []", "text y", "closeTag td",
		"closeTag tr", "closeTag tbody", "closeTag table", "closeDocument",
	}
	if strings.Join(events, "\n") != strings.Join(want, "\n") {
		t.Errorf("events = %q, want %q", events, want)
	}
}
