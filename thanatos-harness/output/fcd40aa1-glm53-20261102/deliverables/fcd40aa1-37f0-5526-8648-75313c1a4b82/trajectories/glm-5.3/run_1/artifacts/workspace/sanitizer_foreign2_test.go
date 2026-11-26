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

// More tests for foreign content, carried over from the original's
// HtmlSanitizerTest.

package htmlsanitizer

import (
	"strings"
	"testing"
)

// TestForeignSelfClosingTagsInForeignContentAreStillSanitized: issue #122.  A
// self-closing tag is still subject to the policy, and what follows one is still
// text or markup that the policy sees, so the flag cannot smuggle anything past
// either.
func TestForeignSelfClosingTagsInForeignContentAreStillSanitized(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		{"<svg><path onload=\"alert(1)\"/>x</svg>", "<svg><path></path>x</svg>"},
		// The solidus does not end this tag, so what follows it is an attribute.
		{"<svg><path/onload=alert(1)>x</svg>", "<svg><path>x</path></svg>"},
		{"<svg><a href=\"javascript:alert(1)\"/>x</svg>", "<svg>x</svg>"},
		{"<svg><a href=\"http://example.com/\"/>x</svg>",
			"<svg><a href=\"http://example.com/\"></a>x</svg>"},
		{"<svg><g/><img src=x onerror=alert(1)></svg>", "<svg><g></g></svg>"},
		{"<svg><foreignObject/><div>x</div></svg>",
			"<svg><foreignObject></foreignObject><div>x</div></svg>"},
		// A self-closing foreign RCDATA element closes before the next tag.
		{"<svg><title/><img src=x onerror=alert(1)></title></svg>",
			"<svg><title></title></svg>"},
		{"<svg><style/><script>alert(1)</script></style></svg>",
			"<svg><style></style></svg>"},
		// Text after a dropped element that closed itself is shown, as in a
		// browser, where that element is empty.
		{"<svg><noscript/>x</svg>", "<svg>x</svg>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
	// Self-closing elements are siblings, so they never reach the nesting
	// limit.
	var sb strings.Builder
	sb.WriteString("<svg>")
	for i := 0; i < 300; i++ {
		sb.WriteString("<g/>")
	}
	sb.WriteString("x</svg>")
	out := p.Sanitize(sb.String())
	if got := strings.Count(out, "<g></g>"); got != 300 {
		t.Errorf("self-closing g count = %d, want 300", got)
	}
	if !strings.HasSuffix(out, "x</svg>") {
		t.Errorf("sanitize = %q, want a suffix x</svg>", out)
	}
}

// TestForeignSelfClosingTagEvents: issue #122.  The events a policy sees for a
// self-closing tag.
func TestForeignSelfClosingTagEvents(t *testing.T) {
	var events []string
	recorder := &eventRecorder{events: &events}
	sanitize("<svg><path d=\"M0 0\"/>x</svg><path/>y", recorder)
	want := []string{
		"openDocument",
		"openTag svg []",
		"openTag path [d, M0 0]",
		"closeTag path",
		"text x",
		"closeTag svg",
		"openTag path []",
		"text y",
		"closeTag path",
		"closeDocument",
	}
	if strings.Join(events, "\n") != strings.Join(want, "\n") {
		t.Errorf("events = %q, want %q", events, want)
	}
}

// eventRecorder records every event it receives.
type eventRecorder struct{ events *[]string }

func (r *eventRecorder) openDocument()  { *r.events = append(*r.events, "openDocument") }
func (r *eventRecorder) closeDocument() { *r.events = append(*r.events, "closeDocument") }
func (r *eventRecorder) openTag(elementName string, attrs []string) {
	*r.events = append(*r.events, "openTag "+elementName+" "+attrsToString(attrs))
}

func (r *eventRecorder) closeTag(elementName string) {
	*r.events = append(*r.events, "closeTag "+elementName)
}

func (r *eventRecorder) text(text string) {
	*r.events = append(*r.events, "text "+text)
}

// attrsToString renders an attribute list the way the original's List does.
func attrsToString(attrs []string) string {
	parts := make([]string, len(attrs))
	for i, a := range attrs {
		parts[i] = a
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// TestForeignTableScopeEndTagsEndForeignContent: issue #461.  Browsers process
// the end tags of table structure with table scope, which no integration point
// bounds, so they can close the foreign content around a cell along with the
// cell.
func TestForeignTableScopeEndTagsEndForeignContent(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, endTag := range []string{"</table>", "</tbody>", "</tr>", "</td>"} {
		want := "<svg><foreignObject><svg></svg></foreignObject></svg>"
		if got := p.Sanitize(
			"<table><tbody><tr><td><svg><foreignObject><svg>" + endTag +
				"<object/>hidden"); got != want {
			t.Errorf("%s: sanitize = %q, want %q", endTag, got, want)
		}
	}
	for _, c := range [][2]string{
		{"<table><caption><svg><foreignObject><svg></caption>" +
			"<object/>hidden",
			"<svg><foreignObject><svg></svg></foreignObject></svg>"},
		{"<table><tr><td><svg><desc><svg></table><object/>hidden",
			"<svg><desc><svg></svg></desc></svg>"},
		{"<table><tr><td><math><mi><svg></table><object/>hidden",
			"<math><mi><svg></svg></mi></math>"},
		{"<table><tr><td><math><annotation-xml encoding=text/html><svg>" +
			"</table><object/>hidden",
			"<math><annotation-xml encoding=\"text/html\"><svg></svg>" +
				"</annotation-xml></math>"},
		// This table began below the tracked foreign root, so the context stays
		// unknown after the end tag.
		{"<table><tr><td><svg><foreignObject><svg></table><svg><path/>x",
			"<svg><foreignObject><svg></svg></foreignObject></svg>" +
				"<svg><path>x</path></svg>"},
		// Table structure inside an integration point follows the inherited
		// table insertion mode, including implied elements and cell closing.
		{"<svg><foreignObject><table><tr><td><svg></tbody>" +
			"<object/>hidden",
			"<svg><foreignObject><svg></svg></foreignObject></svg>"},
		{"<svg><foreignObject><select><svg><object/>hidden",
			"<svg><foreignObject><svg>hidden</svg></foreignObject></svg>"},
		// An end tag searched in the default or list-item scope stops at the
		// integration point, so a browser ignores it and the dropped element
		// still closes itself in foreign content.
		{"<ul><li><svg><foreignObject><svg></li><object/>shown",
			"<svg><foreignObject><svg></svg></foreignObject></svg>shown"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignHtmlStartTagsUpdateForeignContentContext: issue #461.  HTML
// start-tag rules can remove tracked stack entries.
func TestForeignHtmlStartTagsUpdateForeignContentContext(t *testing.T) {
	p := fcForeignContentPolicy()
	inputs := []string{
		// image is rewritten to the void img element.
		"<svg><foreignObject><image><math></svg><object/>hidden",
		// command and isindex are ordinary elements in the current parser,
		// despite legacy serialization tables classifying them as void.
		"<svg><foreignObject><command><math></math></foreignObject>" +
			"<object/>hidden",
		"<svg><foreignObject><isindex><math></math></foreignObject>" +
			"<object/>hidden",
		// A block start closes p in button scope.
		"<svg><foreignObject><p><div></div><math></svg><object/>hidden",
		"<svg><foreignObject><p><hr><math></svg><object/>hidden",
		// A heading start pops a heading current node.
		"<svg><foreignObject><h2><h1></h1><math></svg><object/>hidden",
		// A second button pops the first button and everything above it.
		"<svg><foreignObject><button><div><button></button></div>" +
			"<math></svg><object/>hidden",
		// Duplicate formatting elements invoke the adoption agency rules.
		"<svg><foreignObject><a><div><a></a></div><math></svg>" +
			"<object/>hidden",
		"<svg><foreignObject><nobr><div><nobr></nobr></div><math></svg>" +
			"<object/>hidden",
		// A non-formatting end tag can strand b in the active formatting
		// list, from which a later start tag reconstructs it.
		"<svg><foreignObject><div><b></div><math></math>" +
			"</foreignObject><object/>hidden",
		// An adoption-agency end tag removes only its own formatting entry;
		// other formatting elements it pops can still be reconstructed.
		"<svg><foreignObject><b><i></b><math></math></foreignObject>" +
			"<object/>hidden",
		// A duplicate form is ignored while the form pointer is non-null.
		"<svg><foreignObject><form><div><form></form></div><math></svg>" +
			"<object/>hidden",
		// A form start closes p before inserting the form.
		"<svg><foreignObject><p><form></form><math></svg><object/>hidden",
		// A form end generates implied end tags before removing the form.
		"<svg><foreignObject><form><option></form><image><math></svg>" +
			"<object/>hidden",
		// New list and description items close an earlier item.
		"<svg><foreignObject><li><div><li></li></div><math></svg>" +
			"<object/>hidden",
		"<svg><foreignObject><dd><div><dt></dt></div><math></svg>" +
			"<object/>hidden",
		// A second option closes the current option even without a select.
		"<svg><foreignObject><option><option></option><math></svg>" +
			"<object/>hidden",
		// input pops a select that is in scope under the current rules.
		"<svg><foreignObject><select><input><math></svg><object/>hidden",
		// In table mode a form is inserted and immediately popped.
		"<table><svg><foreignObject><form><math></svg><object/>hidden",
	}
	for _, input := range inputs {
		if out := p.Sanitize(input); strings.Contains(out, "hidden") {
			t.Errorf("sanitize(%q) = %q, which shows the hidden text", input, out)
		}
	}
	// bgsound is still inserted and immediately popped by the tree builder,
	// even though it is absent from the sanitizer's legacy void table.
	want := "<svg><foreignObject><math></math></foreignObject>hidden</svg>"
	if got := p.Sanitize(
		"<svg><foreignObject><bgsound><math></math></foreignObject>" +
			"<object/>hidden"); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestForeignFormEndTagInTemplatePopsThroughForm: issue #461.  </form> has a
// different effect in a template.
func TestForeignFormEndTagInTemplatePopsThroughForm(t *testing.T) {
	want := "<form><svg></svg></form>"
	if got := fcForeignContentPolicy().Sanitize(
		"<body><template><form><svg></form><object/>hidden"); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestForeignContentContextRecoversAfterHtmlIsland: well-formed HTML islands do
// not poison later foreign-content tracking.
func TestForeignContentContextRecoversAfterHtmlIsland(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		{"<table><tr><td><svg><path/><rect/></svg></td></tr></table>" +
			"<svg><path/></svg>",
			"<svg><path></path><rect></rect></svg>" +
				"<svg><path></path></svg>"},
		{"<svg><foreignObject><table></table></foreignObject></svg>" +
			"<svg><path/><rect/></svg>",
			"<svg><foreignObject></foreignObject></svg>" +
				"<svg><path></path><rect></rect></svg>"},
		{"<svg><foreignObject><select></select></foreignObject></svg>" +
			"<svg><title/><path/></svg><p>after</p>",
			"<svg><foreignObject></foreignObject></svg>" +
				"<svg><title></title><path></path></svg><p>after</p>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignSpecialElementsBlockHtmlEndTagsInForeignContent: issue #461.
// Under the HTML rules an end tag search stops at an element in the special
// category, so the elements above it stay open, and the end tag of the
// integration point holding them is ignored while they do.
func TestForeignSpecialElementsBlockHtmlEndTagsInForeignContent(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		{"<svg><foreignObject><cite><div></cite></foreignObject>" +
			"<object/>hidden",
			"<svg><foreignObject><cite><div></div></cite></foreignObject></svg>"},
		{"<math><mi><cite><div></cite></mi><object/>hidden",
			"<math><mi><cite><div></div></cite></mi></math>"},
		// A td start tag is ignored in body, but the div it seems to hold is
		// still special.
		{"<svg><foreignObject><td><div></td></foreignObject>" +
			"<object/>hidden",
			"<svg><foreignObject><div></div></foreignObject></svg>"},
		// Without a special element in the way the end tags match, the
		// integration point closes, and the flag is honored again.
		{"<svg><foreignObject><cite><kbd></cite></foreignObject>" +
			"<path/>x",
			"<svg><foreignObject><cite><kbd></kbd></cite></foreignObject>" +
				"<path></path>x</svg>"},
		// Any h1 through h6 end tag closes an open heading.
		{"<svg><foreignObject><h2><svg></h1><object/>hidden",
			"<svg><foreignObject><h2><svg></svg></h2></foreignObject></svg>"},
		// </form> removes the form without closing what it holds.
		{"<svg><foreignObject><form><cite></form></foreignObject>" +
			"<object/>hidden",
			"<svg><foreignObject><form><cite></cite></form></foreignObject></svg>"},
		{"<svg><foreignObject><form><svg></form><object/>shown",
			"<svg><foreignObject><form><svg></svg></form>shown</foreignObject>" +
				"</svg>"},
		// The adoption agency algorithm rebuilds the stack around a special
		// element and drops the foreign nodes above it.
		{"<svg><foreignObject><b><div><svg></b></foreignObject>" +
			"<object/>hidden",
			"<svg><foreignObject><b><div><svg></svg></div></b></foreignObject>" +
				"</svg>"},
		// When a special element blocks the end tag, the foreign element above
		// it is still the current node, where the flag is honored.
		{"<svg><foreignObject><cite><div><svg></cite><object/>shown",
			"<svg><foreignObject><cite><div><svg></svg></div></cite>shown" +
				"</foreignObject></svg>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignStrayEndTagLeavesForeignContentContextUnknown: issue #461.  After a
// stray end tag the tracker cannot tell whether the browser left the foreign
// content, and the next svg start tag inside MathML is a MathML element whose
// foreignObject is not an integration point, so the tracker stays unknown rather
// than starting over.
func TestForeignStrayEndTagLeavesForeignContentContextUnknown(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		{"<math><mrow></foo><svg><foreignObject><div></div>" +
			"</foreignObject><object/>hidden",
			"<math><mrow><svg><foreignObject><div></div></foreignObject></svg>" +
				"</mrow></math>"},
		{"<svg><g></foo></g></svg><svg><path/>x</svg>",
			"<svg><g></g></svg><svg><path>x</path></svg>"},
		// A self-closing root is still empty in every context.
		{"<svg><g></foo></g></svg><svg/>x",
			"<svg><g></g></svg><svg></svg>x"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignMoreHtmlStartTagRulesInForeignContentContext: issue #461.  More
// start-tag rules that change the tracked stack, and those whose outcome the
// sanitizer cannot know.
func TestForeignMoreHtmlStartTagRulesInForeignContentContext(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		// xmp closes a p in button scope, as pre and listing do.
		{"<svg><foreignObject><p><xmp></xmp><math></svg><object/>hidden",
			"<svg><foreignObject><p></p><math></math></foreignObject></svg>"},
		{"<svg><foreignObject><p><xmp></xmp></foreignObject></svg>" +
			"<svg><path/></p></foreignObject><object/>hidden",
			"<svg><foreignObject><p></p></foreignObject></svg>" +
				"<svg><path></path></svg>"},
		// Whether a table start closes an open p depends on the quirks mode of
		// the document that embeds the output, so the context fails closed.
		{"<svg><foreignObject><p><table></table></foreignObject>" +
			"<object/>hidden",
			"<svg><foreignObject><p></p></foreignObject></svg>"},
		// The tokenizer keeps only the first of duplicate attributes, so this
		// input is not hidden: in table mode it still pops the open select.
		{"<table><svg><foreignObject><select><input type=text type=hidden>" +
			"</foreignObject></svg></select></foreignObject>" +
			"<object/>hidden",
			"<svg><foreignObject></foreignObject></svg>"},
		// A table inside a cell's foreign content is tracked exactly and hands
		// the cell's in-body rules back when it closes.
		{"<table><tr><td><svg><foreignObject><table></table>" +
			"<object/>hidden",
			"<svg><foreignObject></foreignObject></svg>"},
		// A self-closing root closes itself even where the tracker gives up.
		{"<svg><foreignObject><table><svg/>x",
			"<svg><foreignObject><svg></svg>x</foreignObject></svg>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignSearchElementCategoryIsNotReliedOn: issue #461.  The specification
// puts search in the special category but Chrome does not, so an end-tag or
// list-item walk that reaches one has no single right answer, and the context
// fails closed.
func TestForeignSearchElementCategoryIsNotReliedOn(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		{"<svg><foreignObject><cite><search><span></cite></foreignObject>" +
			"</svg></span></search></cite></foreignObject><object/>hidden",
			"<svg><foreignObject><cite></cite></foreignObject></svg>"},
		{"<svg><foreignObject><li><search><li></li></foreignObject></svg>" +
			"</search></li></foreignObject><object/>hidden",
			"<svg><foreignObject></foreignObject></svg>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignDialogElementCategoryIsNotReliedOn: issue #461.  Like search,
// dialog is in the special category of the WHATWG parsing algorithm but not in
// Chrome's special-node set, so a walk that reaches an open dialog has no single
// right answer across browsers and the context must fail closed.
func TestForeignDialogElementCategoryIsNotReliedOn(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		// "Any other end tag" (</cite>) walks past the open dialog.
		{"<svg><foreignObject><cite><dialog></cite></foreignObject>" +
			"<object/>hidden",
			"<svg><foreignObject><cite></cite></foreignObject></svg>"},
		// A list-item start (<li>) walks past the open dialog.
		{"<svg><foreignObject><li><dialog><li></li></foreignObject>" +
			"<object/>hidden",
			"<svg><foreignObject></foreignObject></svg>"},
		// The adoption agency's furthest-block search (</b>) reaches the dialog.
		{"<svg><foreignObject><b><dialog><svg></b></foreignObject>" +
			"<object/>hidden",
			"<svg><foreignObject><b><svg></svg></b></foreignObject></svg>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignUntrackedTableEndTagsMustNameTheOpenPart: issue #461.  The insertion
// mode inherited from an untracked table depends on which cell, caption or
// section is open, and browsers ignore the end tags that name something else.
func TestForeignUntrackedTableEndTagsMustNameTheOpenPart(t *testing.T) {
	p := fcForeignContentPolicy()
	svgForm := "<svg><foreignObject><form></foreignObject><object/>hidden"
	// Inside a cell or caption the in-body rules insert the form, which stays
	// open and keeps the object's fallback text hidden.
	hidden := "<svg><foreignObject><form></form></foreignObject></svg>"
	for _, context := range []string{
		"<table><tr><th></td>", "<table><tr><td></th>",
		"<table><thead><tr><td></tbody>", "<table><tr><td></tfoot>",
		"<table><tr><td></caption>", "<table><caption></tr>",
		"<table><caption></tbody>", "<table><caption></td>",
		"<table><caption>", "<table><tr><td><table></table>",
		"<table><tr><td><table><tr><td></table>",
		"<table><tr><td><table><tr><td></td></tr></table>",
	} {
		if got := p.Sanitize(context + svgForm); got != hidden {
			t.Errorf("%q: sanitize = %q, want %q", context, got, hidden)
		}
	}
	// Back in the table modes the form is inserted and popped at once, so the
	// foreignObject closes and the object is foreign.
	shown := "<svg><foreignObject><form></form></foreignObject>hidden</svg>"
	for _, context := range []string{
		"<table><tr><td></td>", "<table><tr><td></tr>",
		"<table><thead><tr><td></thead>", "<table><caption></caption>",
		"<table><tr><td><table></table></td>",
		"<table><tr><td><table><tr><td></td></tr></table></td>",
	} {
		if got := p.Sanitize(context + svgForm); got != shown {
			t.Errorf("%q: sanitize = %q, want %q", context, got, shown)
		}
	}
	// Table structure inside a caption closes the caption and everything above
	// it, which the tracker does not follow.
	want := "<svg><foreignObject></foreignObject></svg>"
	if got := p.Sanitize(
		"<table><caption><svg><foreignObject><td></foreignObject>" +
			"<object/>hidden"); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestForeignContentContextRecoversAfterNestedTables: well-formed nested tables
// and captions do not poison later SVG.
func TestForeignContentContextRecoversAfterNestedTables(t *testing.T) {
	p := fcForeignContentPolicy()
	for _, c := range [][2]string{
		{"<table><tr><td><table><tr><td>x</td></tr></table></td></tr>" +
			"</table><svg><path/><rect/></svg>",
			"x<svg><path></path><rect></rect></svg>"},
		{"<table><caption>x</caption></table><svg><path/><rect/></svg>",
			"x<svg><path></path><rect></rect></svg>"},
		{"<table><caption><table></table></caption></table>" +
			"<svg><path/><rect/></svg>",
			"<svg><path></path><rect></rect></svg>"},
	} {
		if got := p.Sanitize(c[0]); got != c[1] {
			t.Errorf("sanitize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestForeignModeledTransitionsKeepHonoringSelfClosingTags: issue #461.  The
// modeled transitions are followed exactly rather than by failing closed: a
// self-closing tag is still honored in later SVG.
func TestForeignModeledTransitionsKeepHonoringSelfClosingTags(t *testing.T) {
	p := fcForeignContentPolicy()
	inputs := []string{
		"<svg><foreignObject><p><div></div><math></svg><svg><path/>x",
		"<svg><foreignObject><h2><h1></h1><math></svg><svg><path/>x",
		"<svg><foreignObject><button><div><button></button></div><math>" +
			"</svg><svg><path/>x",
		"<svg><foreignObject><form><div><form></form></div><math></svg>" +
			"<svg><path/>x",
		"<svg><foreignObject><li><div><li></li></div><math></svg>" +
			"<svg><path/>x",
		"<svg><foreignObject><dd><div><dt></dt></div><math></svg>" +
			"<svg><path/>x",
		"<svg><foreignObject><option><option></option><math></svg>" +
			"<svg><path/>x",
		"<svg><foreignObject><select><input><math></svg><svg><path/>x",
		"<svg><foreignObject><p><hr><math></svg><svg><path/>x",
		"<svg><foreignObject><p><xmp></xmp><math></svg><svg><path/>x",
		"<svg><foreignObject><image><math></svg><svg><path/>x",
		"<svg><foreignObject><form><option></form><image><math></svg>" +
			"<svg><path/>x",
		"<svg><foreignObject><h2><svg></h1><svg><path/>x",
		"<svg><foreignObject><form><cite></form></foreignObject>" +
			"<svg><path/>x",
		"<svg><foreignObject><cite><div></cite></foreignObject>" +
			"<svg><path/>x",
		"<table><svg><foreignObject><form><math></svg><svg><path/>x",
		"<table><tr><th></td><svg><foreignObject><form></foreignObject>" +
			"</svg><svg><path/>x",
		"<table><tr><td><table><tr><td>x</td></tr></table></td></tr></table>" +
			"<svg><foreignObject><form></foreignObject></svg><svg><path/>x",
	}
	for _, input := range inputs {
		if out := p.Sanitize(input); !strings.Contains(out, "<path></path>x") {
			t.Errorf("sanitize(%q) = %q, which drops the path", input, out)
		}
	}
}

// TestForeignDeepForeignContentContextFailsClosed: the bounded context tracker
// falls back to suppressing dropped content.
func TestForeignDeepForeignContentContextFailsClosed(t *testing.T) {
	p := fcForeignContentPolicy()
	var html strings.Builder
	html.WriteString("<svg>")
	for i := 0; i < 300; i++ {
		html.WriteString("<g>")
	}
	html.WriteString("<object/>hidden")
	if out := p.Sanitize(html.String()); strings.Contains(out, "hidden") {
		t.Errorf("sanitize = %q, which shows the hidden text", out)
	}
}
