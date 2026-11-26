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
	"testing"
)

// elementTables is the generated element table the tests examine, as the
// original's t field is.
var elementTables = htmlElementTablesInst

// elementTableIndex returns the table's index for a canonical name.
func elementTableIndex(nm string) int { return elementTables.index(nm) }

func TestElementTablesIndexForName(t *testing.T) {
	if elementTableIndex("a") == elementTableIndex("b") {
		t.Error("a and b have the same index")
	}
	if elementTableIndex("p") == elementTableIndex("q") {
		t.Error("p and q have the same index")
	}
	if elementTableIndex("customclass") < 0 {
		t.Error("customclass has no index")
	}

	for ei := 0; ei < elementTables.nElementTypes(); ei++ {
		s := elementTables.canonNameForIndex(ei)
		if got := elementTableIndex(s); got != ei {
			t.Errorf("index(%q) = %d, want %d", s, got, ei)
		}
	}
}

func TestElementTablesCanAppearIn(t *testing.T) {
	ix := elementTableIndex
	for _, c := range []struct {
		parent, child string
		want          bool
	}{
		{"a", "a", false},
		{"p", "p", false},
		{"a", "p", true},
		{"span", "div", true},
		{"div", "span", true},
		{"span", "span", true},
		{"tr", "td", true},
		{"span", "td", false},
		{"div", "td", false},
		{"html", "body", true},
		{"html", "head", true},
		{"body", "html", false},
		{"body", "p", true},
	} {
		if got := elementTables.canContain(ix(c.parent), ix(c.child)); got != c.want {
			t.Errorf("canContain(%s, %s) = %t, want %t", c.parent, c.child, got, c.want)
		}
	}
}

func TestElementTablesCanBodyContain(t *testing.T) {
	ix := elementTableIndex
	for _, c := range []struct {
		parent, child string
		want          bool
	}{
		{"body", "a", true},
		{"body", "p", true},
		{"body", "table", true},
		{"body", "tr", false},
		{"body", "html", false},
	} {
		if got := elementTables.canContain(ix(c.parent), ix(c.child)); got != c.want {
			t.Errorf("canContain(%s, %s) = %t, want %t", c.parent, c.child, got, c.want)
		}
	}
}

// TestElementTablesTemplateContainment checks that the browser probe that
// generates the tables cannot see into template.content, so it used to record
// template as holding nothing, and the balancer hoisted every child out to be
// a sibling (#113).  Its content model is that of flow content plus the table
// parts the "in template" insertion mode accepts.
func TestElementTablesTemplateContainment(t *testing.T) {
	template := elementTableIndex("template")
	for _, child := range []string{
		"a", "b", "div", "p", "span", "table", "template",
		"caption", "colgroup", "col", "thead", "tbody", "tr", "td", "th",
		"script", "style", "ul", "li",
	} {
		if !elementTables.canContain(template, elementTableIndex(child)) {
			t.Errorf("template cannot contain %s", child)
		}
	}
	for _, child := range []string{"html", "head", "body", "frameset", "frame"} {
		if elementTables.canContain(template, elementTableIndex(child)) {
			t.Errorf("template can contain %s", child)
		}
	}
	if !elementTables.canContainText(template) {
		t.Error("template cannot contain text")
	}
	if !elementTables.canContainComment(template) {
		t.Error("template cannot contain a comment")
	}
	if !elementTables.canContainPlainText(template) {
		t.Error("template cannot contain plain text")
	}
	if elementTables.isTextContentRaw(template) {
		t.Error("template text content is raw")
	}

	if !elementTables.canContain(elementTableIndex("div"), template) {
		t.Error("div cannot contain template")
	}
	if !elementTables.canContain(elementTableIndex("body"), template) {
		t.Error("body cannot contain template")
	}
	if !elementTables.canContain(elementTableIndex("table"), template) {
		t.Error("table cannot contain template")
	}
}

func TestElementTablesExplicitClosers(t *testing.T) {
	h1 := elementTableIndex("h1")
	headers := map[string]bool{"h2": true, "h3": true, "h4": true, "h5": true, "h6": true}
	for i := 0; i < elementTables.nElementTypes(); i++ {
		name := elementTables.canonNameForIndex(i)
		want := headers[name]
		if got := elementTables.isAlternateCloserFor(i, h1); got != want {
			t.Errorf("%s closes h1 = %t, want %t", name, got, want)
		}
		if elementTables.isAlternateCloserFor(i, elementTableIndex("template")) {
			t.Errorf("%s closes template", name)
		}
	}
}

func TestElementTablesImpliedElements(t *testing.T) {
	ix := elementTableIndex
	render := func(indices []int) string {
		return fmt.Sprintf("%v", indices)
	}
	for _, c := range []struct {
		anc, desc string
		want      []string
	}{
		{"table", "td", []string{"table", "tbody", "tr"}},
		{"table", "th", []string{"table", "tbody", "tr"}},
		{"table", "tr", []string{"table", "tbody"}},
		{"table", "thead", nil},
		{"ol", "span", []string{"li"}},
		{"ul", "span", []string{"li"}},
		{"td", "td", nil},
		// The select and list wrappers apply under a container past the end of
		// the wrapper's set of allowed containers too (#492, item 9).
		{"ul", "option", []string{"select"}},
		{"span", "optgroup", []string{"select"}},
		{"td", "option", []string{"select"}},
		{"var", "li", []string{"ul"}},
		// A table part keeps the old reading past the end of its set: the
		// balancer returns it to a table in scope first.
		{"ul", "td", []string{"li"}},
		// The containers that hold the element directly imply nothing.
		{"select", "option", nil},
		{"ul", "li", nil},
	} {
		want := []int{}
		for _, name := range c.want {
			want = append(want, ix(name))
		}
		got := elementTables.impliedElements(ix(c.anc), ix(c.desc))
		if render(got) != render(want) {
			t.Errorf("impliedElements(%s, %s) = %v, want %v", c.anc, c.desc, got, want)
		}
	}
}

func TestElementTablesTextContentModel(t *testing.T) {
	ix := elementTableIndex
	if !elementTables.canContainComment(ix("p")) {
		t.Error("p cannot contain a comment")
	}
	if elementTables.canContainComment(ix("script")) {
		t.Error("script can contain a comment")
	}

	if !elementTables.canContainCharacterReference(ix("p")) {
		t.Error("p cannot contain a character reference")
	}
	if !elementTables.canContainCharacterReference(ix("textarea")) {
		t.Error("textarea cannot contain a character reference")
	}
	if elementTables.canContainCharacterReference(ix("script")) {
		t.Error("script can contain a character reference")
	}

	if !elementTables.canContainText(ix("p")) {
		t.Error("p cannot contain text")
	}
	if !elementTables.canContainText(ix("script")) {
		t.Error("script cannot contain text")
	}
	if elementTables.canContainText(ix("br")) {
		t.Error("br can contain text")
	}

	if !elementTables.isTextContentRaw(ix("script")) {
		t.Error("script text content is not raw")
	}
	if !elementTables.isTextContentRaw(ix("iframe")) {
		t.Error("iframe text content is not raw")
	}
	if !elementTables.isTextContentRaw(ix("textarea")) {
		t.Error("textarea text content is not raw")
	}
	if elementTables.isTextContentRaw(ix("p")) {
		t.Error("p text content is raw")
	}

	if !elementTables.isUnended(ix("plaintext")) {
		t.Error("plaintext is not unended")
	}
	if elementTables.isUnended(ix("script")) {
		t.Error("script is unended")
	}
}

// TestOptgroupBug checks that a select holding an optgroup holding an option
// stays that way, rather than the balancer inserting an extra select for the
// option.
func TestOptgroupBug(t *testing.T) {
	factory := NewHtmlPolicyBuilder().
		AllowElements("select", "optgroup", "option").
		AllowAttributes("label").Globally().
		ToFactory()

	input := "<select><optgroup label=\"mygroup\"><option>My option</option></optgroup></select>"
	if got := factory.Sanitize(input); got != input {
		// The key assertion: no extra select tags should be inserted.
		t.Errorf("sanitize = %q, want %q", got, input)
	}
}
