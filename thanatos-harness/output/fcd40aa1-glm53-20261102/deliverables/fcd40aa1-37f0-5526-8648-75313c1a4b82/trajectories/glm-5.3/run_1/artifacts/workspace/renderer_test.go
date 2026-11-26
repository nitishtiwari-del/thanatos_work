// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source code and binary forms, with or without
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
	"strings"
	"testing"
)

// rendererFixture is one renderer with its output and error list, as the
// original's test class is.
type rendererFixture struct {
	rendered strings.Builder
	errors   []string
	renderer *htmlStreamRenderer
}

func newRendererFixture() *rendererFixture {
	f := &rendererFixture{}
	f.renderer = newHtmlStreamRenderer(&f.rendered, func(message string) {
		f.errors = append(f.errors, message)
	})
	return f
}

// assertNoErrors fails the test if the renderer reported errors the test did
// not check, as the original's @AfterEach method does.
func (f *rendererFixture) assertNoErrors(t *testing.T) {
	t.Helper()
	if len(f.errors) != 0 {
		t.Errorf("unchecked renderer errors: %q", f.errors)
	}
}

// assertNormalized feeds html through the sanitizer's lexer and renderer and
// checks the output, as the original's assertNormalized does.  It leaves the
// renderer's errors for the test to check, as the original's tests do before
// the framework checks that none are left.
func (f *rendererFixture) assertNormalized(t *testing.T, want, html string) {
	t.Helper()
	sanitize(html, f.renderer)
	if got := f.rendered.String(); got != want {
		t.Errorf("sanitize(%q) rendered %q, want %q", html, got, want)
	}
}

func TestRendererEmptyDocument(t *testing.T) {
	f := newRendererFixture()
	f.renderer.openDocument()
	f.renderer.closeDocument()
	if got := f.rendered.String(); got != "" {
		t.Errorf("got %q, want \"\"", got)
	}
}

func TestRendererElementNamesNormalized(t *testing.T) {
	for _, c := range []struct{ want, in string }{
		{"<br />", "<br>"},
		{"<br />", "<BR>"},
		{"<br />", "<Br />"},
		{"<br />", "<br\n>"},
	} {
		f := newRendererFixture()
		f.assertNormalized(t, c.want, c.in)
	}
}

func TestRendererAttributeNamesNormalized(t *testing.T) {
	for _, c := range []struct{ want, in string }{
		{`<input id="foo" />`, "<input  id=foo>"},
		{`<input id="foo" />`, `<input id="foo">`},
		{`<input id="foo" />`, "<input\nID='foo'>"},
		{`<input id="foo" />`, "<input\nid=foo'>"},
	} {
		f := newRendererFixture()
		f.assertNormalized(t, c.want, c.in)
	}
}

func TestRendererAttributeValuesEscaped(t *testing.T) {
	f := newRendererFixture()
	f.assertNormalized(t, `<div title="a&lt;b"></div>`, "<div title=a<b></div>")
}

func TestRendererRcdataEscaped(t *testing.T) {
	f := newRendererFixture()
	f.assertNormalized(
		t, "<title>I &lt;3 PONIES, OMG!!!</title>", "<TITLE>I <3 PONIES, OMG!!!</TITLE>")
}

func TestRendererCdataNotEscaped(t *testing.T) {
	f := newRendererFixture()
	f.assertNormalized(
		t, "<script>I <3\n!!!PONIES, OMG</script>", "<script>I <3\n!!!PONIES, OMG</script>")
}

func TestRendererIllegalElementName(t *testing.T) {
	f := newRendererFixture()
	f.renderer.openDocument()
	f.renderer.openTag(":svg", nil)
	f.renderer.openTag("svg:", nil)
	f.renderer.openTag("-1", nil)
	f.renderer.openTag("svg::svg", nil)
	f.renderer.openTag("a@b", nil)
	f.renderer.closeDocument()

	if strings.Contains(f.rendered.String(), "<") {
		t.Errorf("rendered %q, which contains a start tag", f.rendered.String())
	}
	want := []string{
		"Invalid element name : :svg",
		"Invalid element name : svg:",
		"Invalid element name : -1",
		"Invalid element name : svg::svg",
		"Invalid element name : a@b",
	}
	if strings.Join(f.errors, "\n") != strings.Join(want, "\n") {
		t.Errorf("errors = %q, want %q", f.errors, want)
	}
	f.errors = nil
	f.assertNoErrors(t)
}

func TestRendererIllegalAttributeName(t *testing.T) {
	f := newRendererFixture()
	f.renderer.openDocument()
	for _, name := range []string{":svg", "svg:", "-1", "svg::svg", "a@b"} {
		f.renderer.openTag("div", []string{name, "x"})
	}
	f.renderer.closeDocument()

	if strings.Contains(f.rendered.String(), "=") {
		t.Errorf("rendered %q, which contains an attribute", f.rendered.String())
	}
	want := []string{
		"Invalid attr name : :svg",
		"Invalid attr name : svg:",
		"Invalid attr name : -1",
		"Invalid attr name : svg::svg",
		"Invalid attr name : a@b",
	}
	if strings.Join(f.errors, "\n") != strings.Join(want, "\n") {
		t.Errorf("errors = %q, want %q", f.errors, want)
	}
	f.errors = nil
	f.assertNoErrors(t)
}

// recordingDropListener records the drops the renderer reports.
type recordingDropListener struct {
	drops []string
}

func (l *recordingDropListener) droppedText(elementName, text string) {
	l.drops = append(l.drops, elementName+"{"+text+"}")
}

func (l *recordingDropListener) droppedTag(elementName string) {
	l.drops = append(l.drops, "<"+elementName+">")
}

func (l *recordingDropListener) droppedAttribute(elementName, name, value string) {
	l.drops = append(l.drops, elementName+"."+name+"="+value)
}

// TestRendererDropsReachTheDropListener checks that what the renderer drops
// reaches its drop listener as well as the bad-HTML handler, so that the
// change reporter can report it.
func TestRendererDropsReachTheDropListener(t *testing.T) {
	f := newRendererFixture()
	drops := &recordingDropListener{}
	f.renderer.openDocument()
	f.renderer.reportDropsTo(drops)
	f.renderer.openTag("a@b", []string{"id", "x"})
	f.renderer.text("t")
	f.renderer.closeTag("a@b")
	f.renderer.openTag("div", []string{"x@y", "1", "id", "z"})
	f.renderer.openTag("style", nil)
	f.renderer.text("a")
	f.renderer.openTag("b", nil)
	f.renderer.text("bold")
	f.renderer.closeTag("b")
	f.renderer.closeTag("style")
	f.renderer.closeTag("div")
	f.renderer.closeDocument()

	if got, want := f.rendered.String(), `t<div id="z"><style>abold</style></div>`; got != want {
		t.Errorf("rendered %q, want %q", got, want)
	}
	wantDrops := []string{"<a@b>", "div.x@y=1", "<b>"}
	if strings.Join(drops.drops, "\n") != strings.Join(wantDrops, "\n") {
		t.Errorf("drops = %q, want %q", drops.drops, wantDrops)
	}
	wantErrors := []string{
		"Invalid element name : a@b",
		"Invalid element name : a@b",
		"Invalid attr name : x@y",
		"Tag content cannot appear inside CDATA element : b",
		"Tag content cannot appear inside CDATA element : b",
	}
	if strings.Join(f.errors, "\n") != strings.Join(wantErrors, "\n") {
		t.Errorf("errors = %q, want %q", f.errors, wantErrors)
	}
	f.errors = nil
	f.assertNoErrors(t)
}

func TestRendererCdataContainsEndTag1(t *testing.T) {
	f := newRendererFixture()
	f.renderer.openDocument()
	f.renderer.openTag("script", []string{"type", "text/javascript"})
	f.renderer.text("document.write('<SCRIPT>alert(42)</SCRIPT>')")
	f.renderer.closeTag("script")
	f.renderer.closeDocument()

	if got, want := f.rendered.String(), `<script type="text/javascript"></script>`; got != want {
		t.Errorf("rendered %q, want %q", got, want)
	}
	want := []string{"Invalid CDATA text content : </SCRIPT>'"}
	if strings.Join(f.errors, "\n") != strings.Join(want, "\n") {
		t.Errorf("errors = %q, want %q", f.errors, want)
	}
	f.errors = nil
	f.assertNoErrors(t)
}

func TestRendererCdataContainsEndTag2(t *testing.T) {
	f := newRendererFixture()
	f.renderer.openDocument()
	f.renderer.openTag("style", []string{"type", "text/css"})
	f.renderer.text("/* </St")
	// Split into two text chunks, and insert NULs.
	f.renderer.text("\x00yle> */")
	f.renderer.closeTag("style")
	f.renderer.closeDocument()

	if got, want := f.rendered.String(), `<style type="text/css"></style>`; got != want {
		t.Errorf("rendered %q, want %q", got, want)
	}
	want := []string{"Invalid CDATA text content : </Style> *"}
	if strings.Join(f.errors, "\n") != strings.Join(want, "\n") {
		t.Errorf("errors = %q, want %q", f.errors, want)
	}
	f.errors = nil
	f.assertNoErrors(t)
}

func TestRendererRcdataContainsEndTag(t *testing.T) {
	f := newRendererFixture()
	f.renderer.openDocument()
	f.renderer.openTag("textarea", nil)
	f.renderer.text("<textarea></textarea>")
	f.renderer.closeTag("textarea")
	f.renderer.closeDocument()

	if got, want := f.rendered.String(),
		"<textarea>&lt;textarea&gt;&lt;/textarea&gt;</textarea>"; got != want {
		t.Errorf("rendered %q, want %q", got, want)
	}
	f.assertNoErrors(t)
}

func TestRendererEndTagInsideScriptBodyInner(t *testing.T) {
	f := newRendererFixture()
	f.assertNormalized(
		t, "<script></script>&#39;)--&gt;",
		"<script><!--document.write('<SCRIPT>alert(42)</SCRIPT>')--></script>")
	want := []string{"Invalid CDATA text content : <SCRIPT>al"}
	if strings.Join(f.errors, "\n") != strings.Join(want, "\n") {
		t.Errorf("errors = %q, want %q", f.errors, want)
	}
	f.errors = nil
	f.assertNoErrors(t)
}

// TestRendererHtml51SemanticsScriptingExample5Part1 is a testcase from
// www.w3.org/TR/html51/semantics-scripting.html#restrictions-for-contents-of-script-elements.
func TestRendererHtml51SemanticsScriptingExample5Part1(t *testing.T) {
	js := "  var example = 'Consider this string: <!-- <script>';\n" +
		"  console.log(example);\n"
	f := newRendererFixture()
	f.renderer.openDocument()
	f.renderer.openTag("script", nil)
	f.renderer.text(js)
	f.renderer.closeTag("script")
	f.renderer.closeDocument()

	if got, want := f.rendered.String(), "<script></script>"; got != want {
		t.Errorf("rendered %q, want %q", got, want)
	}
	wantErrors := []string{"Invalid CDATA text content : <script>';"}
	if strings.Join(f.errors, "\n") != strings.Join(wantErrors, "\n") {
		t.Errorf("errors = %q, want %q", f.errors, wantErrors)
	}
	f.errors = nil
	f.assertNoErrors(t)
}

func TestRendererHtml51SemanticsScriptingExample5Part2(t *testing.T) {
	js := "if (x<!--y) { ... }\n"
	f := newRendererFixture()
	f.renderer.openDocument()
	f.renderer.openTag("script", nil)
	f.renderer.text(js)
	f.renderer.closeTag("script")
	f.renderer.closeDocument()

	if got, want := f.rendered.String(), "<script></script>"; got != want {
		t.Errorf("rendered %q, want %q", got, want)
	}
	wantErrors := []string{"Invalid CDATA text content : <!--y) { ."}
	if strings.Join(f.errors, "\n") != strings.Join(wantErrors, "\n") {
		t.Errorf("errors = %q, want %q", f.errors, wantErrors)
	}
	f.errors = nil
	f.assertNoErrors(t)
}
