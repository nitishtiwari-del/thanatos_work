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

// More tests for tables, carried over from the original's HtmlSanitizerTest.

package htmlsanitizer

import (
	"testing"
)

// TestTablesTablePartsInsideCellContentReturnToTheOpenTable: issue #483: table
// parts clear back to the table before implying tags.
func TestTablesTablePartsInsideCellContentReturnToTheOpenTable(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("table", "caption", "colgroup", "col", "thead", "tbody",
			"tfoot", "tr", "td", "th", "div", "b").
		ToFactory()
	prefix := "<table><tr><td><div><b>x"
	closedCell := "<table><tbody><tr><td><div><b>x</b></div></td>"
	for _, c := range [][2]string{
		{"<tr><td>y</td></tr></table>",
			closedCell + "</tr><tr><td>y</td></tr></tbody></table>"},
		{"<td>y</td></tr></table>", closedCell + "<td>y</td></tr></tbody></table>"},
		{"<th>y</th></tr></table>", closedCell + "<th>y</th></tr></tbody></table>"},
		{"<caption>y</caption></table>",
			closedCell + "</tr></tbody><caption>y</caption></table>"},
		{"<col></table>", closedCell + "</tr></tbody><colgroup><col /></colgroup></table>"},
		{"<colgroup><col></colgroup></table>",
			closedCell + "</tr></tbody><colgroup><col /></colgroup></table>"},
		{"<thead><tr><td>y</td></tr></thead></table>",
			closedCell + "</tr></tbody><thead><tr><td>y</td></tr></thead></table>"},
		{"<tbody><tr><td>y</td></tr></tbody></table>",
			closedCell + "</tr></tbody><tbody><tr><td>y</td></tr></tbody></table>"},
		{"<tfoot><tr><td>y</td></tr></tfoot></table>",
			closedCell + "</tr></tbody><tfoot><tr><td>y</td></tr></tfoot></table>"},
	} {
		input := prefix + c[0]
		out := p.Sanitize(input)
		if out != c[1] {
			t.Errorf("%q: sanitize = %q, want %q", input, out, c[1])
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%q: sanitize of the output = %q, want %q", input, again, out)
		}
	}
}

// TestTablesRowAfterColumnUsesTheExistingTable: issue #483, the row after a
// column.
func TestTablesRowAfterColumnUsesTheExistingTable(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("table", "colgroup", "col", "tbody", "tr", "td").
		ToFactory()
	input := "<table><col><tr><td>y</td></tr></table>"
	out := p.Sanitize(input)
	want := "<table><colgroup><col /></colgroup>" +
		"<tbody><tr><td>y</td></tr></tbody></table>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestTablesTablePartReturnsToTheNearestNestedTable: an explicit table in a cell
// stays nested, and owns its later rows.
func TestTablesTablePartReturnsToTheNearestNestedTable(t *testing.T) {
	p := tbTablePolicy()
	input := "<table><tr><td><table><tr><td><div>x" +
		"<tr><td>y</td></tr></table>z</td></tr></table>"
	out := p.Sanitize(input)
	want := "<table><tbody><tr><td><table><tbody><tr><td><div>x</div></td></tr>" +
		"<tr><td>y</td></tr></tbody></table>z</td></tr></tbody></table>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestTablesImpliedTableClosesParagraphBeforeItsPartsOpen: the existing
// orphan-part wrapper must obey the containment of the policy.
func TestTablesImpliedTableClosesParagraphBeforeItsPartsOpen(t *testing.T) {
	p := tbTablePolicy()
	out := p.Sanitize("<div><p>x<tr><td>y</td></tr>")
	want := "<div><p>x</p><table><tbody><tr><td>y</td></tr>" +
		"</tbody></table></div>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
	// The balancer still supplies the wrapper needed when an orphan part is
	// embedded in an unknown context.
	if got := p.Sanitize("<div><p>x<table><tr><td>y</td></tr>"); got != out {
		t.Errorf("sanitize = %q, want %q", got, out)
	}
}

// TestTablesMisnestedTablePartsStillApplyElementAndAttributePolicies:
// balancing never exempts table parts or their implied tags from policy.
func TestTablesMisnestedTablePartsStillApplyElementAndAttributePolicies(t *testing.T) {
	p := tbTablePolicy()
	out := p.Sanitize(
		"<table onclick=blocked><tr><td><div data-denied=blocked>x" +
			"<tr onclick=blocked><td>y<script>blocked</script></table>")
	want := "<table><tbody><tr><td><div>x</div></td></tr>" +
		"<tr><td>y</td></tr></tbody></table>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}

	textOnly := NewHtmlPolicyBuilder().AllowElements("p").ToFactory()
	text := textOnly.Sanitize("<p>x<tr onclick=blocked><td>y</td></tr>")
	if want := "<p>x</p>y"; text != want {
		t.Errorf("sanitize = %q, want %q", text, want)
	}
	if again := textOnly.Sanitize(text); again != text {
		t.Errorf("sanitize of the output = %q, want %q", again, text)
	}
}

// TestTablesTableContextReturnStopsAtDroppedTable: a logical table omitted by
// policy does not establish output context.
func TestTablesTableContextReturnStopsAtDroppedTable(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("tbody", "tr", "td", "div").
		ToFactory()
	input := "<table><tr><td><table><tr><td><div>x" +
		"<tr><td>y</table>z</table>"
	out := p.Sanitize(input)

	want := "<tbody><tr><td><tbody><tr><td><div>x" +
		"<tbody><tr><td>y</td></tr></tbody>z</div></td></tr></tbody>" +
		"</td></tr></tbody>"
	if out != want {
		t.Errorf("sanitize = %q, want %q", out, want)
	}
	if again := p.Sanitize(out); again != out {
		t.Errorf("sanitize of the output = %q, want %q", again, out)
	}
}

// TestTablesTemplateEndsThroughItsTableStructure: a template bounds table scope
// and its end tag closes all its content.
func TestTablesTemplateEndsThroughItsTableStructure(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("template", "table", "tbody", "tr", "td", "div", "b").
		ToFactory()
	for _, c := range [][2]string{
		{"<template><tr><td>y</td></tr></template>z",
			"<template><table><tbody><tr><td>y</td></tr></tbody></table>" +
				"</template>z"},
		{"<template><table><tr><td><b>y</template>z",
			"<template><table><tbody><tr><td><b>y</b></td></tr></tbody>" +
				"</table></template>z"},
		{"<template><div><b>x</div></template>y",
			"<template><div><b>x</b></div></template>y"},
		{"<template><template><tr><td>x</template>y</template>z",
			"<template><template><table><tbody><tr><td>x</td></tr></tbody>" +
				"</table></template>y</template>z"},
		{"<table><tr><td><template><tr><td>x</template>y<tr><td>z</table>w",
			"<table><tbody><tr><td><template><table><tbody><tr><td>x</td></tr>" +
				"</tbody></table></template>y</td></tr><tr><td>z</td></tr>" +
				"</tbody></table>w"},
		{"<table><div><template><tr><td>x</template>y<tr><td>z</table>w",
			"<table></table><div><template><table><tbody><tr><td>x</td></tr>" +
				"</tbody></table></template>y</div><table><tbody><tr><td>z</td>" +
				"</tr></tbody></table>w"},
		{"<table><tr><td>x</template>y</td></tr></table>z",
			"<table><tbody><tr><td>xy</td></tr></tbody></table>z"},
		{"<template><noscript>x</template>y</noscript>z", "<template>z</template>"},
		{"<template><noembed>x</template>y</noembed>z", "<template>z</template>"},
		{"<template><noframes>x</template>y</noframes>z", "<template>z</template>"},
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

// TestTablesTablePartsInForeignCellContentKeepTheirContext: foreign table names
// remain foreign; integration points use HTML rules.
func TestTablesTablePartsInForeignCellContentKeepTheirContext(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "svg", "math",
			"foreignObject", "mtext").
		ToFactory()
	for _, names := range [][2]string{
		{"svg", "foreignObject"}, {"math", "mtext"},
	} {
		foreign := "<" + names[0] + "><tr><td>x</td></tr></" + names[0] + ">"
		input := "<table><tr><td>" + foreign + "<tr><td>y</table>"
		out := p.Sanitize(input)
		want := "<table><tbody><tr><td>" + foreign +
			"</td></tr><tr><td>y</td></tr></tbody></table>"
		if out != want {
			t.Errorf("%q: sanitize = %q, want %q", input, out, want)
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%q: sanitize of the output = %q, want %q", input, again, out)
		}

		input = "<table><tr><td><" + names[0] + "><" + names[1] +
			"><tr><td>x</table>"
		out = p.Sanitize(input)
		want = "<table><tbody><tr><td><" + names[0] + "><" + names[1] +
			"></" + names[1] + "></" + names[0] +
			"></td></tr><tr><td>x</td></tr></tbody></table>"
		if out != want {
			t.Errorf("%q: sanitize = %q, want %q", input, out, want)
		}
		if again := p.Sanitize(out); again != out {
			t.Errorf("%q: sanitize of the output = %q, want %q", input, again, out)
		}
	}
}
