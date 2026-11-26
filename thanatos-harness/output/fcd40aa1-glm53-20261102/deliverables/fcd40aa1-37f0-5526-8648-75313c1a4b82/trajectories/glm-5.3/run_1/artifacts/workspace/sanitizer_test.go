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

// testSanitize is the policy the original's test suite sanitizes with: it
// prefixes ids and classes with "p-", and allows a selection of formatting
// elements and attributes.
func testSanitize(html string) string {
	f := NewHtmlPolicyBuilder().
		AllowElements(
			"a", "b", "br", "div", "i", "iframe", "img", "input", "li",
			"ol", "p", "span", "ul", "noscript", "noframes", "noembed", "noxss").
		AllowAttributes(
			"dir", "checked", "class", "href", "id", "target", "title", "type",
			"__foo", "__bar", "foo-bar").
		Globally().
		AllowAttributes("id", "class").
		Matching(FuncAttributePolicy(func(elementName, attributeName, value string) (string, bool) {
			value = idClassPrefixPattern.ReplaceAllString(value, " p-$1")
			value = whitespacePattern.ReplaceAllString(value, " ")
			return strings.TrimSpace(value), true
		})).
		Globally().
		AllowStyling().
		AllowWithoutAttributes("img", "input").
		ToFactory()
	return f.Sanitize(html)
}

// idClassPrefixPattern prefixes every identifier in an id or class list, and
// whitespacePattern collapses the runs of whitespace between them, as the
// original's test policy does with java.util.regex.
var idClassPrefixPattern = MustCompilePattern("(?:^|\\s)([a-zA-Z])")
var whitespacePattern = MustCompilePattern("\\s+")

func TestSanitizeEmpty(t *testing.T) {
	if got := testSanitize(""); got != "" {
		t.Errorf("sanitize(\"\") = %q, want \"\"", got)
	}
	if got := testSanitize(""); got != "" {
		t.Errorf("sanitize(nil) = %q, want \"\"", got)
	}
}

func TestSanitizeSimpleText(t *testing.T) {
	if got := testSanitize("hello world"); got != "hello world" {
		t.Errorf("got %q", got)
	}
}

func TestSanitizeEntities1(t *testing.T) {
	if got := testSanitize("&lt;hello world&gt;"); got != "&lt;hello world&gt;" {
		t.Errorf("got %q", got)
	}
}

func TestSanitizeEntities2(t *testing.T) {
	if got := testSanitize("<b>hello <i>world</i></b>"); got != "<b>hello <i>world</i></b>" {
		t.Errorf("got %q", got)
	}
}

func TestSanitizeC1NumericReferencesAreWindows1252(t *testing.T) {
	// "&#x85;" is an ellipsis in a browser, not the NEL control.  The
	// ellipsis is written back as a reference since its compatibility
	// decomposition is three full stops.
	for _, c := range []struct{ in, want string }{
		{"<b>a&#x85;b</b>", "<b>a&#x2026;b</b>"},
		{"<b>a&#128;b</b>", "<b>a\u20acb</b>"},
		{"<b>a&#x81;b</b>", "<b>ab</b>"},
	} {
		if got := Sanitizers.FORMATTING.Sanitize(c.in); got != c.want {
			t.Errorf("Sanitizers.FORMATTING.sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizeUnknownTagsRemoved(t *testing.T) {
	const in = "<b>hello <bogus></bogus><i>world</i></b>"
	const want = "<b>hello <i>world</i></b>"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeUnsafeTagsRemoved(t *testing.T) {
	const in = "<b>hello <i>world</i><script src=foo.js></script></b>"
	const want = "<b>hello <i>world</i></b>"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeUnsafeAttributesRemoved(t *testing.T) {
	const in = `<b>hello <i onclick="takeOverWorld(this)">world</i></b>`
	const want = "<b>hello <i>world</i></b>"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeCruftEscaped(t *testing.T) {
	const in = "<b>hello <i>world<</i></b> & tomorrow the universe"
	const want = "<b>hello <i>world&lt;</i></b> &amp; tomorrow the universe"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeTagCruftRemoved(t *testing.T) {
	const in = `<b id="foo" / -->hello <i>world<</i></b>`
	const want = `<b id="p-foo">hello <i>world&lt;</i></b>`
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeIdsAndClassesPrefixed(t *testing.T) {
	const in = `<b id="foo" class="boo bar baz">hello <i>world<</i></b>`
	const want = `<b id="p-foo" class="p-boo p-bar p-baz">hello <i>world&lt;</i></b>`
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeSpecialCharsInAttributes(t *testing.T) {
	const in = `<b title="a<b && c>b">bar</b>`
	const want = `<b title="a&lt;b &amp;&amp; c&gt;b">bar</b>`
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeUnclosedTags(t *testing.T) {
	const in = `<div id="foo">Bar<br>Baz`
	const want = `<div id="p-foo">Bar<br />Baz</div>`
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeUnopenedTags(t *testing.T) {
	const in = "Foo<b></select>Bar</b></b>Baz</select>"
	const want = "Foo<b>Bar</b>Baz"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeUnsafeEndTags(t *testing.T) {
	const in = `</meta http-equiv="refesh" content="1;URL=http://evilgadget.com">`
	if got := testSanitize(in); got != "" {
		t.Errorf("got %q, want \"\"", got)
	}
}

func TestSanitizeEmptyEndTags(t *testing.T) {
	const in = "<input></input>"
	const want = "<input />"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeOnLoadStripped(t *testing.T) {
	const in = "<img src=http://foo.com/bar ONLOAD=alert(1)>"
	const want = "<img />"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeClosingTagParameters(t *testing.T) {
	const in = `<p>Hello world</b style="width:expression(alert(1))">`
	const want = "<p>Hello world</p>"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeOptionalEndTags(t *testing.T) {
	const in = "<ol> <li>A</li> <li>B<li>C </ol>"
	const want = "<ol><li>A</li><li>B</li><li>C </li></ol>"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeFoldingOfHtmlAndBodyTags(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{
			"<html><head><title>Foo</title></head><body><p>P 1</p></body></html>",
			"<p>P 1</p>",
		},
		{
			`<body bgcolor="blue">Hello</body>`,
			"Hello",
		},
		{
			"<html><head><title>Blah</title><p>Foo</p></head><body><p>One<p>Two</p>Three<p>Four</p></body></html>",
			"<p>Foo</p><p>One</p><p>Two</p>Three<p>Four</p>",
		},
	} {
		if got := testSanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizeEmptyAndValuelessAttributes(t *testing.T) {
	const in = `<input checked type=checkbox id="" class=>`
	const want = `<input checked="checked" type="checkbox" id="" class="" />`
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeAllowedAttributes(t *testing.T) {
	const in = `<div __foo __bar="foo" foo-bar></div>`
	const want = `<div __foo="__foo" __bar="foo" foo-bar="foo-bar"></div>`
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeSgmlShortTags(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"<p/b/", ""},
		{"<p<b>", "<p></p>"},
		{"<p<a href=\"/\">first part of the text</> second part",
			`<p href="/">first part of the text second part</p>`},
	} {
		if got := testSanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizeNul(t *testing.T) {
	const in = "<A TITLE=" + "\"harmless\x00  SCRIPT=javascript:alert(1) ignored=ignored\">"
	const want = `<a title="harmless  SCRIPT&#61;javascript:alert(1) ignored&#61;ignored"></a>`
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeDigitsInAttrNames(t *testing.T) {
	const in = `<div style1="expression('alert(1)')">Hello</div>`
	const want = "<div>Hello</div>"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeSupplementaryCodepointEncoding(t *testing.T) {
	const in = "&#x2F81A; | \U0002F81A | &#xd87e;&#xdc1a;"
	const want = "&#x2f81a; | &#x2f81a; | &#x2f81a;"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeDeeplyNestedTagsDoS(t *testing.T) {
	sanitized := testSanitize(strings.Repeat("<div>", 20000))
	n := len(sanitized) / len("<div></div>")
	if n < 50 || n > 1000 {
		t.Errorf("got %d nested divs", n)
	}
	if got, want := sanitized[:n*len("<div>")], strings.Repeat("<div>", n); got != want {
		t.Errorf("prefix = %q..., want %q...", got[:80], want[:80])
	}
	if got, want := sanitized[n*len("<div>"):], strings.Repeat("</div>", n); got != want {
		t.Errorf("suffix does not match")
	}
}

func TestSanitizeInnerHTMLIE8(t *testing.T) {
	const in = "<div title=\"``onmouseover=alert(1337)\">"
	const want = "<div title=\"&#96;&#96;onmouseover&#61;alert(1337) \"></div>"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeNabobsOfNegativism(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"<noscript><evil></noscript>", "<noscript></noscript>"},
		{"<noscript>I <b><3</b> Ponies</noscript>", "<noscript>I <b>&lt;3</b> Ponies</noscript>"},
		{"<NOSCRIPT>I <b><3</b> Ponies</NOSCRIPT><evil>", "<noscript>I <b>&lt;3</b> Ponies</noscript>"},
		{"<noframes>I <b><3</b> Ponies</noframes><evil>", "<noframes>I <b>&lt;3</b> Ponies</noframes>"},
		{"<noembed>I <b><3</b> Ponies</noembed><evil>", "<noembed>I <b>&lt;3</b> Ponies</noembed>"},
		{"<noxss>I <b><3</b> Ponies</noxss><evil>", "<noxss>I <b>&lt;3</b> Ponies</noxss>"},
		{"<xmp><noscript>I <b><3</b> Ponies</noscript></xmp>",
			"&lt;noscript&gt;I &lt;b&gt;&lt;3&lt;/b&gt; Ponies&lt;/noscript&gt;"},
	} {
		if got := testSanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizeNULs(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"<b>Hello, \u0000</b>", "<b>Hello, </b>"},
		{"<b>Hello, \u0000", "<b>Hello, </b>"},
		{"\u0000", ""},
		{"<b>Hello, &#0;</b>", "<b>Hello, </b>"},
		{"&#0;", ""},
	} {
		if got := testSanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizeDegenerateComments(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"<!----!><b>after</b>", "<b>after</b>"},
		{"<!-----!><b>after</b>", "<b>after</b>"},
	} {
		if got := testSanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizeQMarkMeta(t *testing.T) {
	const in = "" +
		`<?xml version="1" ?>` +
		"Hello, " +
		`<?processing instruction?>` +
		"<b>World" +
		`<?xml:namespace prefix = o ns = ` +
		`"urn:schemas-microsoft-com:office:office" />` +
		"</b>!"
	const want = "Hello, <b>World</b>!"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeScriptInIframe(t *testing.T) {
	const in = "<iframe>\n  <script>alert(Hi)</script>\n</iframe>"
	const want = "<iframe></iframe>"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeBalancingOfEmptyTags(t *testing.T) {
	const in = `<span style="color:rgb(72, 72, 72); font-family:helveticaneue">` +
		" " +
		"<span>my &nbsp;</span>" +
		" list of style names or a " +
		"</span>"
	const want = `<span style="color:rgb( 72 , 72 , 72 );font-family:&#39;helveticaneue&#39;">` +
		" " +
		"my \u00A0" +
		" list of style names or a " +
		"</span>"
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeDuplicateAttributes(t *testing.T) {
	got := testSanitize(`<br id="foo">`)
	if other := testSanitize("<br id=foo id=bar>"); other != got {
		t.Errorf("sanitize(<br id=foo id=bar>) = %q, want %q", other, got)
	}
}

func TestSanitizeNbsps(t *testing.T) {
	got := NewHtmlPolicyBuilder().ToFactory().Sanitize("test&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;bob")
	want := "test\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0bob"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeIssue254SemicolonlessNamedCharactersInUrls(t *testing.T) {
	const in = `<a href="/test/?param1=valueOne&param2=valueTwo">click me</a>`
	const want = `<a href="/test/?param1&#61;valueOne&amp;param2&#61;valueTwo">click me</a>`
	if got := testSanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSanitizeStylingCornerCase(t *testing.T) {
	const in = `<a style=\006-\000038`
	if got := testSanitize(in); got != "" {
		t.Errorf("got %q, want \"\"", got)
	}
}

// cve202566021Policy is the policy the CVE-2025-66021 regression tests use.
func cve202566021Policy(elements ...string) *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElements(elements...).
		AllowTextIn("style").
		ToFactory()
}

func TestSanitizeCVE202566021(t *testing.T) {
	for _, c := range []struct {
		policy *PolicyFactory
		in     string
		want   string
	}{
		{
			cve202566021Policy("style", "noscript"),
			`<noscript><style>/* user content */.x { font-size: 12px; }<div id="evil">XSS?</div></style></noscript>`,
			`<noscript><style>/* user content */.x { font-size: 12px; }</style></noscript>`,
		},
		{
			cve202566021Policy("style", "noscript"),
			`<noscript><style>/* user content */.x { font-size: 12px; }<script>alert('XSS Attack!')</script></style></noscript>`,
			`<noscript><style>/* user content */.x { font-size: 12px; }</style></noscript>`,
		},
		{
			cve202566021Policy("style", "noscript", "div"),
			`<noscript><style>/* user content */.x { font-size: 12px; }<div id="good">ALLOWED?</div></style></noscript>`,
			`<noscript><style>/* user content */.x { font-size: 12px; }</style></noscript>`,
		},
		{
			cve202566021Policy("style", "noscript", "p"),
			`<noscript><style></noscript><script>alert(1)</script>`,
			`<noscript><style></style></noscript>`,
		},
		{
			cve202566021Policy("style", "noscript", "p"),
			`<p><style></p><script>alert(1)</script>`,
			`<p><style></style></p>`,
		},
		{
			cve202566021Policy("style", "noscript"),
			`<noscript><style>/* user content */.x { font-size: 12px; }< script>alert('XSS Attack!')</script></style></noscript>`,
			`<noscript><style>/* user content */.x { font-size: 12px; }</style></noscript>`,
		},
	} {
		if got := c.policy.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizeCVE202566021AllowedElementInStyleTextKeepsNoAttributes(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("noscript", "style", "img", "b").
		AllowTextIn("style").
		AllowAttributes("src").OnElements("img").
		AllowUrlProtocols("https").
		ToFactory()
	for _, c := range []struct{ in, want string }{
		{
			"<noscript><style></noscript><img src=x onerror=alert(1)></style></noscript>",
			"<noscript><style></style></noscript>",
		},
		{
			"<noscript><style></noscript><b onmouseover=alert(1)>x</b></style></noscript>",
			"<noscript><style></style></noscript>",
		},
		{
			"<style><img src=x onerror=alert(1)></style>",
			"<style></style>",
		},
	} {
		if got := policy.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizeCVE202566021EveryEndTagLeavesStyleText(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("noframes", "noembed", "style", "b").
		AllowTextIn("style").
		ToFactory()
	for _, c := range []struct{ in, want string }{
		{
			"<noframes><style></noframes><b onmouseover=alert(1)>x</b></style></noframes>",
			"<noframes><style></style></noframes>",
		},
		{
			"<noembed><style></NOEMBED ><b onclick=alert(1)>x</b></style></noembed>",
			"<noembed><style></style></noembed>",
		},
		{
			"<style>a{} </noembed/></div></ b>b{}</style>",
			"<style>a{} b{}</style>",
		},
	} {
		if got := policy.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizeCVE202566021IframeContent(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("noscript", "iframe", "img").
		AllowTextIn("iframe").
		AllowAttributes("src").OnElements("img").
		AllowUrlProtocols("https").
		ToFactory()
	const in = "<noscript><iframe></noscript><img src=x onerror=alert(1)></iframe></noscript>"
	const want = "<noscript><iframe></iframe></noscript>"
	if got := policy.Sanitize(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
