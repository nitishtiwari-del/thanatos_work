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
	"reflect"
	"strings"
	"testing"
)

// policyBuilderExample is the input the builder tests sanitize.
var policyBuilderExample = strings.Join([]string{
	"<h1 id='foo'>Header</h1>",
	"<p onclick='alert(42)'>Paragraph 1<script>evil()</script></p>",
	"<p><a href='java\000script:bad()'>Click</a> <a href='foo.html'>me</a>" +
		" <a href='http://outside.org/'>out</a></p>",
	"<p><img src=canary.png alt=local-canary>" +
		"<img src='http://canaries.org/canary.png'></p>",
	"<p><b style=font-size:bigger>Fancy</b> with <i><b>soupy</i> tags</b>.",
	"<p style='color: expression(foo()); text-align: center;",
	"          /* direction: ltr */; font-weight: bold'>Stylish Para 1</p>",
	"<p style='color: red; font-weight; expression(foo());",
	"          direction: rtl; font-weight: bold'>Stylish Para 2</p>",
	"",
}, "\n")

// applyPolicy runs the policy over the example input, or over src when given.
func applyPolicy(t *testing.T, b *HtmlPolicyBuilder) string {
	t.Helper()
	return applyPolicyTo(t, b, policyBuilderExample)
}

// applyPolicyTo sanitizes src with b's policy; any renderer error fails the test.
func applyPolicyTo(t *testing.T, b *HtmlPolicyBuilder, src string) string {
	t.Helper()
	factory := b.ToFactory()
	var sb strings.Builder
	renderer := newHtmlStreamRenderer(&sb, func(message string) {
		t.Fatal(message)
	})
	sanitizeWithPreprocessor(src, factory.Apply(renderer), factory.Preprocessor())
	return sb.String()
}

// cssSchemaWithNames builds a schema from the named built-in properties.
func cssSchemaWithNames(t *testing.T, names ...string) *CssSchema {
	t.Helper()
	s, err := CssSchemaWithProperties(names)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestBuilderGloballyDoesNotWidenAnExplicitStylingSchema checks that
// allowAttributes("style").globally() installs a default schema so that
// styling is sanitized at all, but it must not overrule a schema the caller
// named -- in either order.  Unioning silently handed back CssSchema.DEFAULT
// to a caller who asked for something narrower.
func TestBuilderGloballyDoesNotWidenAnExplicitStylingSchema(t *testing.T) {
	css := "color:red;font-weight:bold;width:10px"

	globallyFirst := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").Globally().
		AllowStylingWithSchema(cssSchemaWithNames(t, "color")).
		ToFactory()
	if got, want := globallyFirst.Sanitize("<div style=\""+css+"\">x</div>"),
		"<div style=\"color:red\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}

	stylingFirst := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowStylingWithSchema(cssSchemaWithNames(t, "color")).
		AllowAttributes("style").Globally().
		ToFactory()
	if got, want := stylingFirst.Sanitize("<div style=\""+css+"\">x</div>"),
		"<div style=\"color:red\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestBuilderGloballyStillInstallsADefaultStylingSchema checks that with no
// explicit schema, allowing style globally still sanitizes it.
func TestBuilderGloballyStillInstallsADefaultStylingSchema(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").Globally().
		ToFactory()
	if got, want := p.Sanitize("<div style=\"color:red;position:fixed\">x</div>"),
		"<div style=\"color:red\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestBuilderTwoExplicitStylingSchemasStillUnion checks that two explicit
// schemas still combine, which is the documented behaviour.
func TestBuilderTwoExplicitStylingSchemasStillUnion(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").OnElements("div").
		AllowStylingWithSchema(cssSchemaWithNames(t, "color")).
		AllowStylingWithSchema(cssSchemaWithNames(t, "font-weight")).
		ToFactory()
	if got, want := p.Sanitize("<div style=\"color:red;font-weight:bold;width:10px\">x</div>"),
		"<div style=\"color:red;font-weight:bold\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderTextFilter(t *testing.T) {
	want := strings.Join([]string{
		"Header",
		"Paragraph 1",
		"Click me out",
		"",
		"Fancy with soupy tags.",
		"Stylish Para 1",
		"Stylish Para 2",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder()); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderCannedFormattingTagFilter(t *testing.T) {
	want := strings.Join([]string{
		"Header",
		"Paragraph 1",
		"Click me out",
		"",
		"<b>Fancy</b> with <i><b>soupy</b></i><b> tags</b>.",
		"Stylish Para 1",
		"Stylish Para 2",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().AllowCommonInlineFormattingElements()); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderCannedFormattingTagFilterNoItalics(t *testing.T) {
	want := strings.Join([]string{
		"Header",
		"Paragraph 1",
		"Click me out",
		"",
		"<b>Fancy</b> with <b>soupy</b><b> tags</b>.",
		"Stylish Para 1",
		"Stylish Para 2",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().
		AllowCommonInlineFormattingElements().
		DisallowElements("I")); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderSimpleTagFilter(t *testing.T) {
	want := strings.Join([]string{
		"<h1>Header</h1>",
		"Paragraph 1",
		"Click me out",
		"",
		"Fancy with <i>soupy</i> tags.",
		"Stylish Para 1",
		"Stylish Para 2",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().AllowElements("h1", "i")); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderLinksAllowed(t *testing.T) {
	want := strings.Join([]string{
		"Header",
		"Paragraph 1",
		// We haven't allowed any protocols so only relative URLs are OK.
		"Click <a href=\"foo.html\">me</a> out",
		"",
		"Fancy with soupy tags.",
		"Stylish Para 1",
		"Stylish Para 2",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a")); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderExternalLinksAllowed(t *testing.T) {
	want := strings.Join([]string{
		"Header",
		"Paragraph 1",
		"Click <a href=\"foo.html\">me</a>" +
			" <a href=\"http://outside.org/\">out</a>",
		"",
		"Fancy with soupy tags.",
		"Stylish Para 1",
		"Stylish Para 2",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().
		AllowElements("a").
		// Allows http.
		AllowStandardUrlProtocols().
		AllowAttributes("href").OnElements("a")); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderLinksWithNofollow(t *testing.T) {
	want := strings.Join([]string{
		"Header",
		"Paragraph 1",
		"Click <a href=\"foo.html\" rel=\"nofollow\">me</a> out",
		"",
		"Fancy with soupy tags.",
		"Stylish Para 1",
		"Stylish Para 2",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().
		AllowElements("a").
		// Allows http.
		AllowAttributes("href").OnElements("a").
		RequireRelNofollowOnLinks()); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderLinksWithNofollowAlreadyPresent(t *testing.T) {
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		RequireRelNofollowOnLinks(),
		"html <a href='/' rel='nofollow'>link</a>"),
		"html <a href=\"/\" rel=\"nofollow\">link</a>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderImagesAllowed(t *testing.T) {
	want := strings.Join([]string{
		"Header",
		"Paragraph 1",
		"Click me out",
		"<img src=\"canary.png\" alt=\"local-canary\" />",
		// HTTP img not output because only HTTPS allowed.
		"Fancy with soupy tags.",
		"Stylish Para 1",
		"Stylish Para 2",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().
		AllowElements("img").
		AllowAttributes("src", "alt").OnElements("img").
		AllowUrlProtocols("https")); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderStyleFiltering(t *testing.T) {
	want := strings.Join([]string{
		"<h1>Header</h1>",
		"<p>Paragraph 1</p>",
		"<p>Click me out</p>",
		"<p></p>",
		"<p><b>Fancy</b> with <i><b>soupy</b></i><b> tags</b>.",
		"</p><p style=\"text-align:center;font-weight:bold\">" +
			"Stylish Para 1</p>",
		"<p style=\"color:red;direction:rtl;font-weight:bold\">" +
			"Stylish Para 2</p>",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().
		AllowCommonInlineFormattingElements().
		AllowCommonBlockElements().
		AllowStyling().
		AllowStandardUrlProtocols()); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderSpecificStyleFilterung(t *testing.T) {
	want := strings.Join([]string{
		"<h1>Header</h1>",
		"<p>Paragraph 1</p>",
		"<p>Click me out</p>",
		"<p></p>",
		"<p><b>Fancy</b> with <i><b>soupy</b></i><b> tags</b>.",
		"</p><p style=\"text-align:center\">Stylish Para 1</p>",
		"<p style=\"color:red\">Stylish Para 2</p>",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().
		AllowCommonInlineFormattingElements().
		AllowCommonBlockElements().
		AllowStylingWithSchema(cssSchemaWithNames(t, "color", "text-align", "font-size")).
		AllowStandardUrlProtocols()); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderCustomPropertyStyleFiltering(t *testing.T) {
	want := strings.Join([]string{
		"<h1>Header</h1>",
		"<p>Paragraph 1</p>",
		"<p>Click me out</p>",
		"<p></p>",
		"<p><b>Fancy</b> with <i><b>soupy</b></i><b> tags</b>.",
		"</p><p style=\"text-align:center\">Stylish Para 1</p>",
		"<p>Stylish Para 2</p>",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().
		AllowCommonInlineFormattingElements().
		AllowCommonBlockElements().
		AllowStylingWithSchema(&CssSchema{schema: mustCssSchemaWithPropertiesMap(t,
			map[string]*cssProperty{
				"text-align": newCssProperty(0, []string{"center"}, nil),
			})}).
		AllowStandardUrlProtocols()); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderUnionStyleFiltering(t *testing.T) {
	want := strings.Join([]string{
		"<h1>Header</h1>",
		"<p>Paragraph 1</p>",
		"<p>Click me out</p>",
		"<p></p>",
		"<p><b>Fancy</b> with <i><b>soupy</b></i><b> tags</b>.",
		"</p><p style=\"text-align:center\">Stylish Para 1</p>",
		"<p style=\"color:red\">Stylish Para 2</p>",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().
		AllowCommonInlineFormattingElements().
		AllowCommonBlockElements().
		AllowStylingWithSchema(cssSchemaWithNames(t, "color", "text-align")).
		AllowStylingWithSchema( // union allowed style properties
			cssSchemaWithNames(t, "font-size")).
		AllowStandardUrlProtocols()); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderCustomPropertyStyleFilteringDisallowed(t *testing.T) {
	want := strings.Join([]string{
		"<h1>Header</h1>",
		"<p>Paragraph 1</p>",
		"<p>Click me out</p>",
		"<p></p>",
		"<p><b>Fancy</b> with <i><b>soupy</b></i><b> tags</b>.",
		"</p><p>Stylish Para 1</p>",
		"<p>Stylish Para 2</p>",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().
		AllowCommonInlineFormattingElements().
		AllowCommonBlockElements().
		AllowStylingWithSchema(&CssSchema{schema: mustCssSchemaWithPropertiesMap(t,
			map[string]*cssProperty{
				"text-align": newCssProperty(0, []string{"left", "right"}, nil),
			})}).
		AllowStandardUrlProtocols()); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderElementTransforming(t *testing.T) {
	want := strings.Join([]string{
		"<div class=\"header-h1\">Header</div>",
		"<p>Paragraph 1</p>",
		"<p>Click me out</p>",
		"<p></p>",
		"<p>Fancy with soupy tags.",
		"</p><p>Stylish Para 1</p>",
		"<p>Stylish Para 2</p>",
		"",
	}, "\n")
	got := applyPolicy(t, NewHtmlPolicyBuilder().
		AllowElements("h1", "p", "div").
		AllowElementsWithPolicy(
			FuncElementPolicy(func(elementName string, attrs []string) (string, []string, bool) {
				attrs = append(attrs, "class", "header-"+elementName)
				return "div", attrs, true
			}), "h1"))
	if got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderBodyTransforming(t *testing.T) {
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(RenameElementPolicy("div"), "body").
		AllowElements("div"),
		"<body>foo</body>"), "<div>foo</div>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderAllowUrlProtocols(t *testing.T) {
	want := strings.Join([]string{
		"Header",
		"Paragraph 1",
		"Click me out",
		"<img src=\"canary.png\" alt=\"local-canary\" />" +
			"<img src=\"http://canaries.org/canary.png\" />",
		"Fancy with soupy tags.",
		"Stylish Para 1",
		"Stylish Para 2",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().
		AllowElements("img").
		AllowAttributes("src", "alt").OnElements("img").
		AllowUrlProtocols("http")); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderDisallowUrlProtocols(t *testing.T) {
	want := strings.Join([]string{
		"Header",
		"Paragraph 1",
		"Click me out",
		"<img src=\"canary.png\" alt=\"local-canary\" />",
		"Fancy with soupy tags.",
		"Stylish Para 1",
		"Stylish Para 2",
		"",
	}, "\n")
	if got := applyPolicy(t, NewHtmlPolicyBuilder().
		AllowElements("img").
		AllowAttributes("src", "alt").OnElements("img").
		AllowUrlProtocols("http", "https").
		DisallowUrlProtocols("http")); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderPossibleFalloutFromIssue5(t *testing.T) {
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowUrlProtocols("http"),
		"<a href='javascript:alert(1337)//:http'>Bad</a>"), "Bad"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderTextInOption(t *testing.T) {
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("select", "option"),
		"<select>\n  <option>1</option>\n  <option>2</option>\n</select>"),
		"<select><option>1</option><option>2</option></select>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderEntities(t *testing.T) {
	// The original's input holds a code point outside the BMP that Go spells
	// with a rune escape rather than a surrogate pair.
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder(),
		"(Foo)&nbsp;(Bar)&diams;&#9830;&#x2666;&#X2666;(Baz)"+
			"\U00014834&#x14834;&#x014834;(Boo)"),
		"(Foo)\u00a0(Bar)\u2666\u2666\u2666\u2666(Baz)"+
			"&#x14834;&#x14834;&#x14834;(Boo)"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderImageTag(t *testing.T) {
	want := "<img src=\"http://example.com/foo.png\" />" +
		"<img src=\"http://example.com/bar.png\" />" +
		"<img />" // OK if this isn't here too.
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("img").
		AllowElementsWithPolicy(RenameElementPolicy("img"), "image").
		AllowAttributes("src").OnElements("img", "image").
		AllowStandardUrlProtocols(),
		"<image src=\"http://example.com/foo.png\" />"+
			"<Image src=\"http://example.com/bar.png\">"+
			"<IMAGE>"), want; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderImgSrcsetSyntax(t *testing.T) {
	want := "<img srcset=\"http://example.com/foo.png\" />\n" +
		"<img srcset=\"http://example.com/foo.png 640w\" />\n" +
		"<img srcset=\"http://example.com/foo.png 48x\" />\n" +
		"<img srcset=\"http://example.com/foo.png .123x\" />\n" +
		"<img srcset=\"http://example.com/foo.png .123e2x\" />\n" +
		"<img srcset=\"http://example.com/foo.png 123.456E-1x\" />\n" +
		"<img srcset=\"http://example.com/foo.png -123x\" />\n" +
		"no float: \n" +
		"no fraction: \n" +
		"no exponent: \n" +
		"<img srcset=\"/big.png 64w , /little.png\" />\n" +
		"<img srcset=\"/big.png 64w , /little.png\" />\n" +
		"<img srcset=\"/big.png 64w , /little.png\" />\n" +
		"<img srcset=\"foo%2cbar.png\" />\n" +
		"empty: \n" +
		"only space: \n" +
		"only comma: \n" +
		"comma at end: <img srcset=\"foo.png\" />\n" +
		"comma stuck to url: \n" +
		"commas inside: <img srcset=\"foo.png%2c%2cbar.png\" />\n" +
		"double commas 1: \n" +
		"double commas 2: \n" +
		"bad url: <img srcset=\"foo.png 1w\" />\n"
	src := "<img srcset=\"http://example.com/foo.png\" />\n" +
		"<img srcset=\"http://example.com/foo.png 640w\" />\n" +
		"<img srcset=\"http://example.com/foo.png 48x\" />\n" +
		"<img srcset=\"http://example.com/foo.png .123x\" />\n" +
		"<img srcset=\"http://example.com/foo.png .123e2x\" />\n" +
		"<img srcset=\"http://example.com/foo.png 123.456E-1x\" />\n" +
		"<img srcset=\"http://example.com/foo.png -123x\" />\n" +
		"no float: <img srcset=\"http://example.com/foo.png -x\" />\n" +
		"no fraction: <img srcset=\"http://example.com/foo.png -.e1\" />\n" +
		"no exponent: <img srcset=\"http://example.com/foo.png -1e+x\" />\n" +
		"<img srcset=\"/big.png 64w, /little.png\" />\n" +
		"<img srcset=\" /big.png 64w , /little.png\" />\n" +
		"<img srcset=\"\t\t/big.png 64w\r\n,/little.png\t\t\" />\n" +
		"<img srcset=\"foo,bar.png\" />\n" +
		"empty: <img srcset=\"\" />\n" +
		"only space: <img srcset=\"  \" />\n" +
		"only comma: <img srcset=\",\" />\n" +
		"comma at end: <img srcset=\"foo.png ,\" />\n" + // ok
		"comma stuck to url: <img srcset=\"bar.png,\" />\n" + // not ok
		"commas inside: <img srcset=\"foo.png,,bar.png\" />\n" + // escaped
		"double commas 1: <img srcset=\"a ,, b\" />\n" + // not ok
		"double commas 2: <img srcset=\"a , , b\" />\n" + // not ok
		"bad url: <img srcset=\"foo.png 1w, javascript:evil()\" />\n"
	if got := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("img").
		AllowAttributes("srcset").OnElements("img").
		AllowStandardUrlProtocols(), src); got != want {
		t.Errorf("apply = %q,\nwant %q", got, want)
	}
}

func TestBuilderUrlChecksLayer(t *testing.T) {
	want := "<img src=\"http://example.com/OK.png\" />\n" +
		"\n" +
		"<img srcset=\"http://example.com/bar.png#OK 1w\" />"
	src := "<img src=\"http://example.com/OK.png\" />\n" +
		"<img src=\"http://example.com/\" />\n" +
		"<img srcset=\"http://example.com/bar.png#OK 1w, javascript:alert%28%27OK%27%29\">"
	if got := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("img").
		AllowAttributes("src", "srcset").
		MatchingPattern(MustCompilePattern(".*OK.*")).
		OnElements("img").
		AllowStandardUrlProtocols(), src); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderMatchingAfterDisallowAttributesHasNoEffect checks that
// disallowAttributes rejects every value, and joining a policy onto one that
// already rejects everything cannot widen it, so a matching call after
// disallowAttributes does nothing.  Pinned because it reads as though it
// should reject only the matching values.
func TestBuilderMatchingAfterDisallowAttributesHasNoEffect(t *testing.T) {
	withMatching := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowUrlProtocols("http", "https").
		AllowElements("img").
		AllowAttributes("src").OnElements("img").
		DisallowAttributes("src").
		MatchingPattern(MustCompilePattern(".*example.*")).OnElements("img"),
		"<img src=\"http://other.example/a.png\">")
	if withMatching != "" {
		t.Errorf("the non-matching src is dropped too, got %q", withMatching)
	}
}

// TestBuilderUrlProtocolGuardVetsWhatAMatchingPolicyProduces checks that the
// URL protocol guard runs after the policies an author attaches with matching,
// so it vets what they produce: a rewrite cannot hand the output a protocol
// the builder did not allow, while a rewrite to an allowed one survives.
func TestBuilderUrlProtocolGuardVetsWhatAMatchingPolicyProduces(t *testing.T) {
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").
		Matching(FuncAttributePolicy(
			func(elementName, attributeName, value string) (string, bool) {
				return "javascript:" + value, true
			})).
		OnElements("a").
		AllowUrlProtocols("http"),
		"<a href='/x'>x</a>"), "x"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").
		Matching(FuncAttributePolicy(
			func(elementName, attributeName, value string) (string, bool) {
				return "http://example.com" + value, true
			})).
		OnElements("a").
		AllowUrlProtocols("http"),
		"<a href='/x'>x</a>"), "<a href=\"http://example.com/x\">x</a>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderMatchingPoliciesSeeTheUrlAsWrittenBeforeTheProtocolGuard checks
// issue #454: a matching policy on a URL attribute runs before the protocol
// guard, so it sees the value as written, after entity decoding but before the
// guard trims whitespace and percent-encodes parentheses, and before the guard
// has rejected anything.  A pattern that expects the normalized form rejects
// the raw one, which fails closed.
func TestBuilderMatchingPoliciesSeeTheUrlAsWrittenBeforeTheProtocolGuard(t *testing.T) {
	var seen []string
	record := FuncAttributePolicy(
		func(elementName, attributeName, value string) (string, bool) {
			seen = append(seen, value)
			return value, true
		})
	links := "<a href=\" http://example.com/a&#40;b) \">x</a>" +
		"<a href=\"javascript:alert(1)\">y</a>"

	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").Matching(record).OnElements("a").
		AllowUrlProtocols("http"),
		links), "<a href=\"http://example.com/a%28b%29\">x</a>y"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := strings.Join(seen, "\n"),
		" http://example.com/a(b) \njavascript:alert(1)"; got != want {
		t.Errorf("seen = %q, want %q", got, want)
	}

	normalized := MustCompilePattern("http://example\\.com/a%28b%29")
	asWritten := MustCompilePattern(" http://example\\.com/a\\(b\\) ")
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").MatchingPattern(normalized).OnElements("a").
		AllowUrlProtocols("http"),
		links), "xy"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").MatchingPattern(asWritten).OnElements("a").
		AllowUrlProtocols("http"),
		links), "<a href=\"http://example.com/a%28b%29\">x</a>y"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderARewritingPolicyMustVetTheProtocolItself checks issue #454: a
// policy that rewrites one URL into another is handed the unvetted value, so a
// redirector that wraps it produces an allowed URL that carries a protocol the
// builder never allowed.  The guard passes that, as it should, so the rewriter
// has to vet the protocol itself, which putting a protocol filter ahead of it
// does.
func TestBuilderARewritingPolicyMustVetTheProtocolItself(t *testing.T) {
	redirector := FuncAttributePolicy(
		func(elementName, attributeName, url string) (string, bool) {
			return "https://example.com/go?u=" + url, true
		})
	links := "<a href=\"javascript:alert(1)\">x</a>" +
		"<a href=\"https://other.example/p\">y</a>"

	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").Matching(redirector).OnElements("a").
		AllowUrlProtocols("https"),
		links),
		"<a href=\"https://example.com/go?u&#61;javascript:alert%281%29\">x</a>"+
			"<a href=\"https://example.com/go?u&#61;https://other.example/p\">"+
			"y</a>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}

	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").
		Matching(newFilterUrlByProtocolAttributePolicy([]string{"https"})).
		Matching(redirector).
		OnElements("a").
		AllowUrlProtocols("https"),
		links),
		"x"+
			"<a href=\"https://example.com/go?u&#61;https://other.example/p\">"+
			"y</a>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderStyleUrlPolicyRunsBeforeTheProtocolGuard checks issue #454: the
// policy given to allowUrlsInStyles runs before the protocol guard too, so it
// is consulted even when no protocol was allowed, sees a javascript: URL the
// guard goes on to drop, and on its own admits only relative URLs.
func TestBuilderStyleUrlPolicyRunsBeforeTheProtocolGuard(t *testing.T) {
	var seen []string
	record := FuncAttributePolicy(
		func(elementName, attributeName, value string) (string, bool) {
			seen = append(seen, value)
			return value, true
		})
	images := cssSchemaWithNames(t, "background-image")

	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").OnElements("div").
		AllowStylingWithSchema(images).
		AllowUrlsInStyles(record),
		"<div style=\"background-image: url(javascript:alert%281%29)\">"+
			"x</div>"+
			"<div style=\"background-image: url(/i.png)\">y</div>"),
		"<div>x</div>"+
			"<div style=\"background-image:url(&#39;/i.png&#39;)\">y</div>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := strings.Join(seen, "\n"), "javascript:alert%281%29\n/i.png"; got != want {
		t.Errorf("seen = %q, want %q", got, want)
	}
}

// TestBuilderAnInvertedAllowRejectsOnlyTheMatchingValues checks that rejecting
// only some values means allowing the rest.
func TestBuilderAnInvertedAllowRejectsOnlyTheMatchingValues(t *testing.T) {
	b := NewHtmlPolicyBuilder().
		AllowUrlProtocols("http", "https").
		AllowElements("img").
		AllowAttributes("src").
		Matching(FuncAttributePolicy(
			func(elementName, attributeName, value string) (string, bool) {
				if strings.Contains(value, "example") {
					return "", false
				}
				return value, true
			})).
		OnElements("img")

	if got, want := applyPolicyTo(t, b, "<img src=\"http://other.test/a.png\">"),
		"<img src=\"http://other.test/a.png\" />"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got := applyPolicyTo(t, b, "<img src=\"http://other.example/a.png\">"); got != "" {
		t.Errorf("apply = %q, want empty", got)
	}
}

// TestBuilderMatchingPredicateKeepsOnlyAcceptedValues checks that the
// predicate overload of matching keeps the values the predicate accepts and
// drops the rest, just as the pattern one does.
func TestBuilderMatchingPredicateKeepsOnlyAcceptedValues(t *testing.T) {
	isNote := func(value string) bool { return strings.HasPrefix(value, "note-") }
	b := NewHtmlPolicyBuilder().
		AllowElements("p").
		AllowAttributes("class").
		MatchingPredicate(isNote).
		OnElements("p")

	if got, want := applyPolicyTo(t, b, "<p class=\"note-aside\">Hi</p>"),
		"<p class=\"note-aside\">Hi</p>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := applyPolicyTo(t, b, "<p class=\"warning\">Hi</p>"), "<p>Hi</p>"; got != want {
		t.Errorf("the attribute goes, the element stays: apply = %q, want %q", got, want)
	}
}

// TestBuilderMatchingAcceptsAPredicateOverASupertypeOfString checks that the
// predicate overload takes any predicate over the value, so one written against
// a supertype of string fits as well.
func TestBuilderMatchingAcceptsAPredicateOverASupertypeOfString(t *testing.T) {
	isNotEmpty := func(value string) bool { return len(value) != 0 }
	b := NewHtmlPolicyBuilder().
		AllowElements("p").
		AllowAttributes("title").
		MatchingPredicate(isNotEmpty).
		OnElements("p")

	if got, want := applyPolicyTo(t, b, "<p title=\"t\">Hi</p>"), "<p title=\"t\">Hi</p>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := applyPolicyTo(t, b, "<p title=\"\">Hi</p>"), "<p>Hi</p>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderMatchingComparesValuesAsWrittenUnlessIgnoringCase checks that the
// ignoreCase flag of the value-set overloads picks whether the value is
// lower-cased before it is looked up.  Every caller in the suite passed true,
// so the case-sensitive arm -- the one that compares the value as written --
// went unexercised.
func TestBuilderMatchingComparesValuesAsWrittenUnlessIgnoringCase(t *testing.T) {
	caseSensitive := NewHtmlPolicyBuilder().
		AllowElements("p").
		AllowAttributes("class").
		MatchingValues(false, "Note").
		OnElements("p")

	if got, want := applyPolicyTo(t, caseSensitive, "<p class=\"Note\">Hi</p>"),
		"<p class=\"Note\">Hi</p>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := applyPolicyTo(t, caseSensitive, "<p class=\"note\">Hi</p>"), "<p>Hi</p>"; got != want {
		t.Errorf("a value that differs in case is not one of the allowed values: "+
			"apply = %q, want %q", got, want)
	}

	ignoringCase := NewHtmlPolicyBuilder().
		AllowElements("p").
		AllowAttributes("class").
		MatchingValues(true, "note").
		OnElements("p")

	if got, want := applyPolicyTo(t, ignoringCase, "<p class=\"Note\">Hi</p>"),
		"<p class=\"note\">Hi</p>"; got != want {
		t.Errorf("ignoring case keeps the lower-cased value, not the one written: "+
			"apply = %q, want %q", got, want)
	}
}

// TestBuilderMatchingIgnoringCaseNeverMatchesAnUpperCaseAllowedValue checks
// that ignoreCase lower-cases the value it looks up but not the values it looks
// them up in, so an allowed value that is not already lower-case can never be
// matched and the policy rejects everything.  It fails closed, but silently:
// pinned so the asymmetry is visible to anyone changing it.
func TestBuilderMatchingIgnoringCaseNeverMatchesAnUpperCaseAllowedValue(t *testing.T) {
	b := NewHtmlPolicyBuilder().
		AllowElements("p").
		AllowAttributes("class").
		MatchingValues(true, "Note").
		OnElements("p")

	for _, written := range []string{"Note", "note", "NOTE"} {
		if got := applyPolicyTo(t, b, "<p class=\""+written+"\">Hi</p>"); got != "<p>Hi</p>" {
			t.Errorf("nothing matches the allowed value `Note`: got %q", got)
		}
	}
}

// TestBuilderAttributeNameMatchingAnEarlierValueIsNotADuplicate checks that the
// duplicate-attribute scan walks a flat list of alternating names and values,
// so it has to compare names against names.  It used to compare against values
// too, which dropped an attribute whose name matched an earlier attribute's
// value.  Reaching that comparison takes three attributes, not two: the scan
// only runs once the attribute's first letter has already been seen on the tag,
// so sizes is here to put s in play and send src down the scan path, where it
// used to collide with alt's value.
func TestBuilderAttributeNameMatchingAnEarlierValueIsNotADuplicate(t *testing.T) {
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("img").
		AllowAttributes("sizes", "alt", "src").OnElements("img").
		AllowUrlProtocols("http", "https"),
		"<img sizes=\"100vw\" alt=\"src\""+
			" src=\"http://example.com/a.png\">"),
		"<img sizes=\"100vw\" alt=\"src\""+
			" src=\"http://example.com/a.png\" />"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderRepeatedAttributeNamesStillCollapseToTheFirst checks that genuine
// repeats are still dropped, keeping the first.
func TestBuilderRepeatedAttributeNamesStillCollapseToTheFirst(t *testing.T) {
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("img").
		AllowAttributes("alt").OnElements("img"),
		"<img alt=\"first\" ALT=\"second\" alt=\"third\">"),
		"<img alt=\"first\" />"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderDuplicateAttributesDoNotReachElementPolicy(t *testing.T) {
	idCount := 0
	// The id that is emitted is the first that passes the attribute
	// starts-with-b filter.
	// The attribute policy sees 3 id elements, hence id-count=3.
	// The element policy sees 2 attributes, one "id" and one "href",
	// hence attr-count=2.
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(
			FuncElementPolicy(func(elementName string, attrs []string) (string, []string, bool) {
				nAttrs := len(attrs) / 2
				attrs = append(attrs, "attr-count", itoa(nAttrs), "id-count", itoa(idCount))
				return elementName, attrs, true
			}), "a").
		AllowAttributes("id").Matching(
		FuncAttributePolicy(func(elementName, attributeName, value string) (string, bool) {
			idCount++
			if strings.HasPrefix(value, "b") {
				return value, true
			}
			return "", false
		})).
		OnElements("a").
		AllowAttributes("href").OnElements("a"),
		"<a href=\"foo\" id='far' id=\"bar\" href=baz id=boo>link</a>"),
		"<a href=\"foo\" id=\"bar\" attr-count=\"2\" id-count=\"3\">link</a>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderPreprocessors(t *testing.T) {
	input := "<h1 title='foo'>one</h1> <h2>Two!</h2> <h3>three</h3>" +
		" <h4>Four</h4> <h5>5</h5> <h6>seis</h6>"
	// We upper-case all text nodes and increment all header elements.
	// Since h7 is not white-listed, the incremented version of <h6> is dropped.
	// The title attribute value is not upper-cased.
	expected := "<h2 title=\"foo\">ONE</h2> <h3>TWO!</h3> <h4>THREE</h4>" +
		" <h5>FOUR</h5> <h6>5</h6> SEIS"
	if got := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("h1", "h2", "h3", "h4", "h5", "h6").
		AllowAttributes("title").Globally().
		WithPreprocessor(HtmlStreamEventProcessorFunc(shoutyTextProcessor)).
		WithPreprocessor(HtmlStreamEventProcessorFunc(incrementHeadersProcessor)),
		input); got != expected {
		t.Errorf("apply = %q, want %q", got, expected)
	}
}

func TestBuilderPostprocessors(t *testing.T) {
	input := "<h1 title='foo'>one</h1> <h2>TWO!</h2> <h3>three</h3>" +
		" <h4>Four</h4> <h5>5</h5> <h6>seis</h6>"
	// We upper-case the first letter of each text nodes and increment all
	// header elements.
	// Since post-processors run after the policy, they can insert elements like
	// <h7> which are not white-listed.
	expected := "<h2 title=\"foo\">One</h2> <h3>TWO!</h3> <h4>Three</h4>" +
		" <h5>Four</h5> <h6>5</h6> <h7>Seis</h7>"
	if got := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("h1", "h2", "h3", "h4", "h5", "h6").
		AllowAttributes("title").Globally().
		WithPostprocessor(HtmlStreamEventProcessorFunc(capitalizeTextProcessor)).
		WithPostprocessor(HtmlStreamEventProcessorFunc(incrementHeadersProcessor)),
		input); got != expected {
		t.Errorf("apply = %q, want %q", got, expected)
	}
}

// shoutyTextProcessor upper-cases text nodes, as the original's test
// pre-processor does.
func shoutyTextProcessor(sink HtmlStreamEventReceiver) HtmlStreamEventReceiver {
	return &textTransformingProcessor{sink: sink, transform: strings.ToUpper}
}

// capitalizeTextProcessor upper-cases the first code point of each text node,
// as the original's test post-processor does.
func capitalizeTextProcessor(sink HtmlStreamEventReceiver) HtmlStreamEventReceiver {
	return &textTransformingProcessor{sink: sink, transform: func(s string) string {
		if s == "" {
			return s
		}
		r := []rune(s)
		r[0] = []rune(strings.ToUpper(string(r[0])))[0]
		return string(r)
	}}
}

// textTransformingProcessor rewrites each text node with transform, forwarding
// every other event, as the original's HtmlStreamEventReceiverWrapper subclass
// does.
type textTransformingProcessor struct {
	sink      HtmlStreamEventReceiver
	transform func(string) string
}

func (p *textTransformingProcessor) underlying() HtmlStreamEventReceiver { return p.sink }
func (p *textTransformingProcessor) openDocument()                       { p.sink.openDocument() }
func (p *textTransformingProcessor) closeDocument()                      { p.sink.closeDocument() }
func (p *textTransformingProcessor) openTag(name string, attrs []string) {
	p.sink.openTag(name, attrs)
}
func (p *textTransformingProcessor) closeTag(name string) { p.sink.closeTag(name) }
func (p *textTransformingProcessor) text(text string)     { p.sink.text(p.transform(text)) }

// incrementHeadersProcessor increments header element names, as the original's
// test processor does.
func incrementHeadersProcessor(sink HtmlStreamEventReceiver) HtmlStreamEventReceiver {
	return &headerIncrementingProcessor{sink: sink}
}

type headerIncrementingProcessor struct{ sink HtmlStreamEventReceiver }

func (p *headerIncrementingProcessor) underlying() HtmlStreamEventReceiver { return p.sink }
func (p *headerIncrementingProcessor) openDocument()                       { p.sink.openDocument() }
func (p *headerIncrementingProcessor) closeDocument()                      { p.sink.closeDocument() }
func (p *headerIncrementingProcessor) text(text string)                    { p.sink.text(text) }

func (p *headerIncrementingProcessor) openTag(elementName string, attrs []string) {
	p.sink.openTag(incrementHeaderName(elementName), attrs)
}

func (p *headerIncrementingProcessor) closeTag(elementName string) {
	p.sink.closeTag(incrementHeaderName(elementName))
}

// incrementHeaderName turns h1 into h2, h2 into h3, and so on.
func incrementHeaderName(name string) string {
	if len(name) == 2 {
		c0, c1 := name[0], name[1]
		if (c0 == 'h' || c0 == 'H') && '0' <= c1 && c1 <= '6' {
			return "h" + itoa(int(c1-'0')+1)
		}
	}
	return name
}

func TestBuilderBackgroundImageWithUrl(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowStandardUrlProtocols().
		AllowStyling().
		AllowUrlsInStyles(IdentityAttributePolicy()).
		AllowElements("div").
		ToFactory()
	unsafeHTML := policy.Sanitize(
		"<html><head><title>test</title></head><body>" +
			"<div style='" +
			"color: red; background-image: " +
			"url(http://example.com/foo.png)" +
			"'>div content" +
			"</div></body></html>")
	if got, want := policy.Sanitize(unsafeHTML),
		"<div style=\""+
			"color:red;background-image:"+
			"url(&#39;http://example.com/foo.png&#39;)"+
			"\">div content</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderCalcInStyleAttribute(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowStyling().
		AllowElements("div").
		ToFactory()
	if got, want := policy.Sanitize(
		"<div style=\"width: calc(100% - 20px);"+
			" max-height: calc((50% - 2em) / 2)\">x</div>"),
		"<div style=\"width:calc( 100% - 20px );"+
			"max-height:calc( ( 50% - 2em ) / 2 )\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// Nothing executable or URL-bearing survives inside calc().
	if got, want := policy.Sanitize(
		"<div style=\"width: calc(expression(alert(1)))\">x</div>"),
		"<div style=\"width:calc( )\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := policy.Sanitize(
		"<div style=\"width: calc(100% - url(//evil.org/x))\">x</div>"),
		"<div style=\"width:calc( 100% - )\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderBackgroundImageWithImageFunction(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowStandardUrlProtocols().
		AllowStyling().
		AllowUrlsInStyles(IdentityAttributePolicy()).
		AllowElements("div").
		ToFactory()
	unsafeHTML := policy.Sanitize(
		"<html><head><title>test</title></head><body>" +
			"<div style='" +
			"color: red; background-image: " +
			"image(\"blue sky.png\", blue)'>" +
			"div content" +
			"</div></body></html>")
	if got, want := policy.Sanitize(unsafeHTML),
		"<div style=\""+
			"color:red;background-image:"+
			"image( url(&#39;blue%20sky.png&#39;) , blue )"+
			"\">div content</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderBackgroundWithUrls(t *testing.T) {
	builder := NewHtmlPolicyBuilder().
		AllowStandardUrlProtocols().
		AllowStyling().
		AllowElements("div")

	noUrlsPolicy := builder.ToFactory()
	urlsPolicy := builder.
		AllowUrlsInStyles(IdentityAttributePolicy()).
		ToFactory()

	unsafeHTML := "<div style=\"background:&quot;//evil.org/foo.png&quot;\"></div>"

	if got, want := noUrlsPolicy.Sanitize(unsafeHTML), "<div></div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := urlsPolicy.Sanitize(unsafeHTML),
		"<div style=\"background:url(&#39;//evil.org/foo.png&#39;)\"></div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderBackgroundsThatViolateGlobalUrlPolicy(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowStandardUrlProtocols().
		AllowStyling().
		AllowElements("div").
		AllowUrlsInStyles(IdentityAttributePolicy()).
		ToFactory()

	if got, want := policy.Sanitize(
		"<div style=\"background:'javascript:alert(1337)'\"></div>"),
		"<div></div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderSpanTagFilter(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("span").
		AllowWithoutAttributes("span").
		ToFactory()
	if got, want := policy.Sanitize("<span>test1</span>"), "<span>test1</span>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderLinkRels(t *testing.T) {
	b := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowAttributes("rel").OnElements("a").
		AllowAttributes("target").OnElements("a").
		AllowStandardUrlProtocols()

	defaultLinkPolicy := b.ToFactory()
	externalLinkPolicy := b.
		RequireRelsOnLinks("external").
		ToFactory()
	noNoFollowPolicy := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowStandardUrlProtocols().
		AllowAttributes("target").OnElements("a").
		SkipRelsOnLinks("noreferrer").
		ToFactory()

	and0 := externalLinkPolicy.And(noNoFollowPolicy)
	and1 := noNoFollowPolicy.And(externalLinkPolicy)

	link := "<a target=T href=http://example.com/>eg</a>"

	if got, want := defaultLinkPolicy.Sanitize(link),
		"<a target=\"T\" href=\"http://example.com/\""+
			" rel=\"noopener noreferrer\">eg</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := externalLinkPolicy.Sanitize(link),
		"<a target=\"T\" href=\"http://example.com/\""+
			" rel=\"external noopener noreferrer\">eg</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := noNoFollowPolicy.Sanitize(link),
		"<a target=\"T\" href=\"http://example.com/\""+
			" rel=\"noopener\">eg</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := and0.Sanitize(link),
		"<a target=\"T\" href=\"http://example.com/\""+
			" rel=\"external noopener\">eg</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := and1.Sanitize(link),
		"<a target=\"T\" href=\"http://example.com/\""+
			" rel=\"external noopener\">eg</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderLinkRelsWhenRelPresent(t *testing.T) {
	pf := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowAttributes("rel").OnElements("a").
		AllowAttributes("target").OnElements("a").
		AllowStandardUrlProtocols().
		RequireRelNofollowOnLinks().
		ToFactory()

	if got, want := pf.Sanitize(
		"<a rel=external target=_blank href=http://example.com/>eg</a>"),
		"<a rel=\"external nofollow noopener noreferrer\""+
			" target=\"_blank\" href=\"http://example.com/\">eg</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}

	if got, want := pf.Sanitize(
		"<A REL=external TARGET=windowname HREF=//example.com/ >eg</A>"),
		"<a rel=\"external nofollow noopener noreferrer\""+
			" target=\"windowname\" href=\"//example.com/\">eg</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderRelLinksWhenRelIsPartOfData(t *testing.T) {
	pf := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowAttributes("rel").OnElements("a").
		AllowAttributes("target").OnElements("a").
		AllowStandardUrlProtocols().
		ToFactory()
	toSanitize := "<a target=\"_blank\" rel=\"noopener noreferrer\" href=\"https://google.com\">test</a>"
	if got := pf.Sanitize(toSanitize); got != toSanitize {
		t.Errorf("sanitize = %q, want %q", got, toSanitize)
	}
}

func TestBuilderRelLinksWithDuplicateRels(t *testing.T) {
	pf := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowAttributes("rel").OnElements("a").
		AllowAttributes("target").OnElements("a").
		AllowStandardUrlProtocols().
		ToFactory()
	if got, want := pf.Sanitize(
		"<a target=\"_blank\" rel=\"noopener noreferrer noreferrer\" href=\"https://google.com\">test</a>"),
		"<a target=\"_blank\" rel=\"noopener noreferrer\" href=\"https://google.com\">test</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderRelLinksWithDuplicateRelsRequired(t *testing.T) {
	pf := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowAttributes("rel").OnElements("a").
		AllowAttributes("target").OnElements("a").
		AllowStandardUrlProtocols().
		RequireRelsOnLinks("noreferrer").
		ToFactory()
	if got, want := pf.Sanitize(
		"<a target=\"_blank\" rel=\"noopener noreferrer noreferrer\" href=\"https://google.com\">test</a>"),
		"<a target=\"_blank\" rel=\"noopener noreferrer\" href=\"https://google.com\">test</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderFailFastOnSpaceSeparatedStrings(t *testing.T) {
	// Should be ("nofollow", "noreferrer")
	//
	// The original throws IllegalArgumentException for a value that contains
	// a space; this port records the same message for Err to report.
	if err := NewHtmlPolicyBuilder().RequireRelsOnLinks("nofollow noreferrer").Err(); err == nil {
		t.Error("expected requireRelsOnLinks to reject a space-separated string")
	} else if !strings.Contains(err.Error(), "spaces in input") {
		t.Errorf("error = %q, want one about spaces in input", err)
	}
	if err := NewHtmlPolicyBuilder().SkipRelsOnLinks("nofollow noreferrer").Err(); err == nil {
		t.Error("expected skipRelsOnLinks to reject a space-separated string")
	} else if !strings.Contains(err.Error(), "spaces in input") {
		t.Errorf("error = %q, want one about spaces in input", err)
	}
}

func TestBuilderEmptyDefaultLinkRelsSet(t *testing.T) {
	pf := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href", "target").OnElements("a").
		AllowStandardUrlProtocols().
		SkipRelsOnLinks("noopener", "noreferrer").
		ToFactory()

	if got, want := pf.Sanitize("<a href=\"http://example.com\" target=\"_blank\">eg</a>"),
		"<a href=\"http://example.com\" target=\"_blank\">eg</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderRequireAndSkipRels(t *testing.T) {
	pf := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href", "target").OnElements("a").
		AllowStandardUrlProtocols().
		RequireRelsOnLinks("noreferrer").
		SkipRelsOnLinks("noopener", "noreferrer").
		ToFactory()

	want := "<a href=\"http://example.com\" target=\"_blank\">eg</a>"
	for _, src := range []string{
		"<a href=\"http://example.com\" target=\"_blank\">eg</a>",
		"<a href=\"http://example.com\" rel=noreferrer target=\"_blank\">eg</a>",
		"<a href=\"http://example.com\" rel=noopener target=\"_blank\">eg</a>",
	} {
		if got := pf.Sanitize(src); got != want {
			t.Errorf("sanitize(%q) = %q, want %q", src, got, want)
		}
	}
}

func TestBuilderSkipAndRequireRels(t *testing.T) {
	pf := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href", "target").OnElements("a").
		AllowStandardUrlProtocols().
		SkipRelsOnLinks("noopener", "noreferrer").
		RequireRelsOnLinks("noreferrer").
		ToFactory()

	want := "<a href=\"http://example.com\" target=\"_blank\" rel=\"noreferrer\">eg</a>"
	for _, src := range []string{
		"<a href=\"http://example.com\" target=\"_blank\">eg</a>",
		"<a href=\"http://example.com\" rel=noreferrer target=\"_blank\">eg</a>",
		"<a href=\"http://example.com\" rel=noopener target=\"_blank\">eg</a>",
	} {
		if got := pf.Sanitize(src); got != want {
			t.Errorf("sanitize(%q) = %q, want %q", src, got, want)
		}
	}
}

func TestBuilderOverflowWrap(t *testing.T) {
	overflowSchema, err := CssSchemaWithProperties([]string{"overflow-wrap"})
	if err != nil {
		t.Fatal(err)
	}
	union, err := CssSchemaUnion(CssDefaultSchema(), overflowSchema)
	if err != nil {
		t.Fatal(err)
	}
	pf := NewHtmlPolicyBuilder().
		AllowElements("span").
		AllowStylingWithSchema(union).
		ToFactory()

	if got, want := pf.Sanitize("<span style=\"overflow-wrap: anywhere\">Something</span>"),
		"<span style=\"overflow-wrap:anywhere\">Something</span>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := pf.Sanitize("<span style=\"overflow-wrap: inherit\">Something</span>"),
		"<span style=\"overflow-wrap:inherit\">Something</span>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := pf.Sanitize("<span style=\"overflow-wrap: something\">Something</span>"),
		"Something"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderOverflowWrapNotAllowed(t *testing.T) {
	pf := NewHtmlPolicyBuilder().
		AllowElements("span").
		AllowStyling().
		ToFactory()

	if got, want := pf.Sanitize("<span style=\"overflow-wrap: anywhere\">Something</span>"),
		"Something"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderExplicitRelsSkip(t *testing.T) {
	pf := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href", "target", "rel").OnElements("a").
		AllowStandardUrlProtocols().
		SkipRelsOnLinks("noopener", "noreferrer").
		ToFactory()

	if got, want := pf.Sanitize(
		"<a href=\"http://example.com\" target=\"_blank\" rel=\"noopener\">text</a>"),
		"<a href=\"http://example.com\" target=\"_blank\">text</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := pf.Sanitize(
		"<a href=\"http://example.com\" target=\"_blank\" rel=\"noreferrer noopener\">text</a>"),
		"<a href=\"http://example.com\" target=\"_blank\">text</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := pf.Sanitize(
		"<a href=\"http://example.com\" target=\"_blank\""+
			" rel=\"nofoo noopener nobar  NOREFERRER nobaz \">text</a>"),
		"<a href=\"http://example.com\" target=\"_blank\" rel=\"nofoo nobar nobaz\">text</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderScopingExitInNoContent(t *testing.T) {
	pf := NewHtmlPolicyBuilder().
		AllowElements("table", "tr", "td", "noscript").
		ToFactory()

	if got, want := pf.Sanitize(
		"<table><tr><td>foo<noscript></table></noscript><td>bar"),
		"<table><tr><td>foo<noscript></noscript></td><td>bar</td></tr></table>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderIssue80(t *testing.T) {
	pf := NewHtmlPolicyBuilder().
		AllowElements("table", "tr", "td", "tbody").
		ToFactory()

	if got, want := pf.Sanitize(
		"<table><tbody>"+
			"<tr><td>td1</td><td>td2</tr>"+
			"<td>new line</tbody></table>"),
		"<table><tbody>"+
			"<tr><td>td1</td><td>td2</td></tr>"+
			"<tr><td>new line</td></tr>"+
			"</tbody></table>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderDirLi(t *testing.T) {
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("dir", "li", "ul").
		AllowAttributes("compact").OnElements("dir"),
		"<dir compact=\"compact\"><li>something</li></dir>"),
		"<dir compact=\"compact\"><li>something</li></dir>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

func TestBuilderDisallowTextIn(t *testing.T) {
	sharedPolicyBuilder := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").OnElements("div")

	allowPolicy := sharedPolicyBuilder.ToFactory()
	if got, want := allowPolicy.Sanitize("<div style=\"display:node\">Some Text</div>"),
		"<div style=\"display:node\">Some Text</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}

	disallowTextPolicy := sharedPolicyBuilder.DisallowTextIn("div").ToFactory()
	if got, want := disallowTextPolicy.Sanitize("<div style=\"display:node\">Some Text</div>"),
		"<div style=\"display:node\"></div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderDisallowAttribute(t *testing.T) {
	sharedPolicyBuilder := NewHtmlPolicyBuilder().
		AllowElements("div", "p").
		AllowAttributes("style").OnElements("div", "p")

	allowPolicy := sharedPolicyBuilder.ToFactory()
	if got, want := allowPolicy.Sanitize(
		"<p style=\"display:node\">Some</p><div style=\"display:node\">Text</div>"),
		"<p style=\"display:node\">Some</p><div style=\"display:node\">Text</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}

	disallowTextPolicy := sharedPolicyBuilder.
		DisallowAttributes("style").OnElements("p").ToFactory()
	if got, want := disallowTextPolicy.Sanitize(
		"<p style=\"display:node\">Some</p><div style=\"display:node\">Text</div>"),
		"<p>Some</p><div style=\"display:node\">Text</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderCreativeCSSStyling(t *testing.T) {
	policy := NewHtmlPolicyBuilder().
		AllowElements("p").
		AllowAttributes("style").OnElements("p").AllowStyling().ToFactory()

	if got, want := policy.Sanitize("<p style=\"{display:none\">Some</p>"),
		"<p>Some</p>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := policy.Sanitize("<p style=\"{display:none;};color:red\">Some</p>"),
		"<p style=\"color:red\">Some</p>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := policy.Sanitize("<p style=\"{display:none;}color:red\">Some</p>"),
		"<p style=\"color:red\">Some</p>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := policy.Sanitize("<p style=\"display:none }; color:red\">Some</p>"),
		"<p style=\"color:red\">Some</p>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := policy.Sanitize("<p style=\"{display:none;}}color:red\">Some</p>"),
		"<p style=\"color:red\">Some</p>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderScriptTagWithCommentBlockContainingHtmlCommentEnd(t *testing.T) {
	scriptSanitizer := NewHtmlPolicyBuilder().
		// allow scripts of type application/json
		AllowElementsWithPolicy(
			FuncElementPolicy(func(elementName string, attrs []string) (string, []string, bool) {
				typeIndex := -1
				for i := 0; i+1 < len(attrs); i += 2 {
					if attrs[i] == "type" {
						typeIndex = i
						break
					}
				}
				if typeIndex < 0 || typeIndex+1 >= len(attrs) ||
					attrs[typeIndex+1] != "application/json" {
					return "", nil, false
				}
				return elementName, attrs, true
			}), "script").
		// allow contents in this script tag
		AllowTextIn("script").
		// keep type attribute in application/json script tag
		AllowAttributes("type").MatchingValues(true, "application/json").OnElements("script").
		ToFactory()

	mismatchedHTMLComments := "<script type=\"application/json\">\n" +
		"<!--\n" +
		"{\"field\":\"-->\"}\n" +
		"// -->\n" +
		"</script>"
	if got, want := scriptSanitizer.Sanitize(mismatchedHTMLComments),
		"<script type=\"application/json\"></script>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}

	htmlMetaCharsEscaped := "<script type=\"application/json\">\n" +
		"<!--\n" +
		"{\"field\":\"--\\u003c\"}\n" +
		"// -->\n" +
		"</script>"
	if got := scriptSanitizer.Sanitize(htmlMetaCharsEscaped); got != htmlMetaCharsEscaped {
		t.Errorf("sanitize = %q, want %q", got, htmlMetaCharsEscaped)
	}
}

func TestBuilderNoscriptInAttribute(t *testing.T) {
	pf := NewHtmlPolicyBuilder().
		AllowElements("img", "p", "noscript").
		AllowAttributes("title").Globally().
		AllowAttributes("img").OnElements("img").
		ToFactory()

	if got, want := pf.Sanitize(
		"<noscript><p title=\"</noscript><img src=x onerror=alert(1)>\">"),
		"<noscript>"+
			"<p title=\"&lt;/noscript&gt;&lt;img src&#61;x onerror&#61;alert(1)&gt;\">"+
			"</p>"+
			"</noscript>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderTableStructure(t *testing.T) {
	input := "<TABLE>" +
		"<TR><TD>Foo<TD>Bar" +
		"<TR><TH>Baz<TH>Boo<TH>Far<TH>Faz" +
		"<TR><TD>Oink<TD>Doink<TD>Poink<TD>Toink"
	if got, want := Sanitizers.TABLES.Sanitize(input),
		"<table><tbody>"+
			"<tr><td>Foo</td><td>Bar</td></tr>"+
			"<tr><th>Baz</th><th>Boo</th><th>Far</th><th>Faz</th></tr>"+
			"<tr><td>Oink</td><td>Doink</td><td>Poink</td><td>Toink</td></tr>"+
			"</tbody></table>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderSvgNames(t *testing.T) {
	policyFactory := NewHtmlPolicyBuilder().
		AllowElements("svg", "animateColor").
		AllowAttributes("viewBox").OnElements("svg").
		ToFactory()
	svg := "<svg viewBox=\"0 0 0 0\"><animateColor></animateColor></svg>"
	if got := policyFactory.Sanitize(svg); got != svg {
		t.Errorf("sanitize = %q, want %q", got, svg)
	}
}

func TestBuilderRawTextElementsInsideForeignContent(t *testing.T) {
	policyFactory := NewHtmlPolicyBuilder().
		AllowElements("svg", "math", "style").
		AllowTextIn("style").
		ToFactory()
	// Outside svg/math, style content is raw text and is emitted verbatim.
	if got, want := policyFactory.Sanitize("<style>a &amp; b</style>"),
		"<style>a &amp; b</style>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// Inside svg/math, browsers decode character references in style content,
	// so it is escaped once, not twice.
	if got, want := policyFactory.Sanitize("<svg><style>a &amp; b &lt;c&gt;</style></svg>"),
		"<svg><style>a &amp; b &lt;c&gt;</style></svg>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := policyFactory.Sanitize("<math><style>a &amp; b</style></math>"),
		"<math><style>a &amp; b</style></math>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := policyFactory.Sanitize(
		"<svg><style>a &amp; b</style></svg><style>c &amp; d</style>"),
		"<svg><style>a &amp; b</style></svg><style>c &amp; d</style>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderTextareaIsNotTextArea(t *testing.T) {
	input := "<textarea>x</textarea><textArea>y</textArea>"
	textareaPolicy := NewHtmlPolicyBuilder().AllowElements("textarea").ToFactory()
	textAreaPolicy := NewHtmlPolicyBuilder().AllowElements("textArea").ToFactory()
	if got, want := textareaPolicy.Sanitize(input), "<textarea>x</textarea>y"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := textAreaPolicy.Sanitize(input), "x<textArea>y</textArea>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderHtmlPolicyBuilderDefinitionWithNoAttributesDefinedGlobally(t *testing.T) {
	// Does not crash with a runtime exception
	NewHtmlPolicyBuilder().AllowElements().AllowAttributes().Globally().ToFactory()
}

func TestBuilderCSSTextAlign(t *testing.T) {
	factory := NewHtmlPolicyBuilder().
		AllowElements("span").
		AllowAttributes("style").OnElements("span").AllowStyling().
		ToFactory()

	// Every value text-align accepts: the keywords from the CSS Text spec
	// followed by the CSS-wide keywords, which are valid on any property.
	for _, value := range []string{
		"center", "end", "inherit", "justify", "justify-all",
		"match-parent", "start", "left", "right", "initial", "revert",
		"revert-layer", "unset",
	} {
		toSanitize := "<span style=\"text-align:" + value + "\">x</span>"
		if got := factory.Sanitize(toSanitize); got != toSanitize {
			t.Errorf("%s: sanitize = %q, want %q", value, got, toSanitize)
		}
	}

	toSanitizeTextAlignFoo := "<span style=\"text-align:foo\">foo</span>"
	if got, want := factory.Sanitize(toSanitizeTextAlignFoo), "foo"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestBuilderCSSWideKeywords(t *testing.T) {
	factory := NewHtmlPolicyBuilder().
		AllowElements("span").
		AllowAttributes("style").OnElements("span").AllowStyling().
		ToFactory()

	// Not just text-align: the CSS-wide keywords reset any property.
	for _, property := range []string{"color", "font-size", "text-decoration"} {
		for _, keyword := range []string{
			"inherit", "initial", "revert", "revert-layer", "unset",
		} {
			toSanitize := "<span style=\"" + property + ":" + keyword + "\">x</span>"
			if got := factory.Sanitize(toSanitize); got != toSanitize {
				t.Errorf("%s:%s: sanitize = %q, want %q", property, keyword, got, toSanitize)
			}
		}
	}

	// They are whole values, not arguments to a function, so inside rgb(...)
	// "initial" is dropped like any other word the function does not take.
	if got, want := factory.Sanitize("<span style=\"color:rgb(foo,0,0)\">x</span>"),
		factory.Sanitize("<span style=\"color:rgb(initial,0,0)\">x</span>"); got != want {
		t.Errorf("rgb(foo,0,0) = %q, rgb(initial,0,0) = %q, want equal", got, want)
	}
}

func TestBuilderCSSFontSize(t *testing.T) {
	factory := NewHtmlPolicyBuilder().
		AllowElements("span").
		AllowAttributes("style").OnElements("span").AllowStyling().
		ToFactory()
	toSanitizeXXXLarge := "the <span style=\"font-size:xxx-large\">large</span> formatting issue with chrome"
	if got := factory.Sanitize(toSanitizeXXXLarge); got != toSanitizeXXXLarge {
		t.Errorf("sanitize = %q, want %q", got, toSanitizeXXXLarge)
	}

	toSanitizeMedium := "the <span style=\"font-size:medium\">medium</span> formatting issue with chrome"
	if got := factory.Sanitize(toSanitizeMedium); got != toSanitizeMedium {
		t.Errorf("sanitize = %q, want %q", got, toSanitizeMedium)
	}
}

func TestBuilderCSSChildCombinator(t *testing.T) {
	factory := NewHtmlPolicyBuilder().
		AllowElements("span", "style", "h1").AllowTextIn("style", "h1").
		AllowAttributes("type").OnElements("style").AllowStyling().
		ToFactory()

	toSanitize := "<style type=\"text/css\">\n" +
		"<!--\n" +
		".hdg-1 {\n" +
		"width:100%;\n" +
		"}\n" +
		"\n" +
		".hdg-1>._inner {\n" +
		"background-color: #999;\n" +
		"}\n" +
		"-->\n" +
		"</style>\n" +
		"<h1>Test</h1>\n" +
		"\n" +
		"<style>\n" +
		"<!--\n" +
		".hdg-1 {\n" +
		"width:100%;\n" +
		"}\n" +
		"\n" +
		".hdg-1>._inner {\n" +
		"background-color: #666;\n" +
		"}\n" +
		"-->\n" +
		"</style>"
	if got := factory.Sanitize(toSanitize); got != toSanitize {
		t.Errorf("sanitize = %q, want %q", got, toSanitize)
	}
}

// TestBuilderTemplateKeepsItsChildren uses the input from #113: children of a
// template came out as its siblings.
func TestBuilderTemplateKeepsItsChildren(t *testing.T) {
	b := NewHtmlPolicyBuilder().
		AllowElements("template", "b", "a").
		AllowAttributes("id").OnElements("template").
		AllowAttributes("href").OnElements("a").
		AllowStandardUrlProtocols()
	if got, want := applyPolicyTo(t, b,
		"<template id=\"something\"><b>"+
			"<a href=https://www.google.com> google </a></b></template>"),
		"<template id=\"something\"><b>"+
			"<a href=\"https://www.google.com\"> google </a></b></template>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderDisallowTextInTemplate checks the javadoc of disallowTextIn names
// template as the element it exists for.  While the tables said a template
// could hold no text, the balancer moved the text out before the policy could
// suppress it.
func TestBuilderDisallowTextInTemplate(t *testing.T) {
	b := NewHtmlPolicyBuilder().
		AllowElements("template", "h1").
		DisallowTextIn("template")
	if got, want := applyPolicyTo(t, b,
		"<h1>allowed text</h1><template>excluded-text</template>"),
		"<h1>allowed text</h1><template></template>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderDroppedTagInsideSuppressedContentDoesNotResetTheTextGate checks
// that the text gate was set from the last tag alone, so a dropped tag inside
// an element whose content is never shown reset it and let the content
// through.  Text now belongs to the nearest enclosing element the policy kept,
// and a dropped element in between suppresses it only if its content is never
// shown.  Regression test for #444.
func TestBuilderDroppedTagInsideSuppressedContentDoesNotResetTheTextGate(t *testing.T) {
	b := NewHtmlPolicyBuilder().AllowElements("h1", "div")
	if got := applyPolicyTo(t, b, "<noscript>text</noscript>"); got != "" {
		t.Errorf("apply = %q, want empty", got)
	}
	if got := applyPolicyTo(t, b, "<noscript><b>text</b></noscript>"); got != "" {
		t.Errorf("apply = %q, want empty", got)
	}
	if got := applyPolicyTo(t, b, "<noscript><b>a</b>b</noscript>"); got != "" {
		t.Errorf("apply = %q, want empty", got)
	}
	// A dropped void element never goes on the stack, so it must not reset the
	// gate either.
	if got := applyPolicyTo(t, b, "<noscript><img>text</noscript>"); got != "" {
		t.Errorf("apply = %q, want empty", got)
	}
	if got, want := applyPolicyTo(t, b, "<div><object><b>x</b>y</object>z</div>"),
		"<div>z</div>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	// A kept element inside is a text container in its own right.
	if got, want := applyPolicyTo(t, b, "<noscript><div>shown</div></noscript>"),
		"<div>shown</div>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderDisallowTextInReachesPastADroppedChild checks the same slip seen
// through disallowTextIn: a dropped p between the text and the kept template
// reset the gate.  Part of #444.
func TestBuilderDisallowTextInReachesPastADroppedChild(t *testing.T) {
	b := NewHtmlPolicyBuilder().
		AllowElements("template", "h1").
		DisallowTextIn("template")
	if got, want := applyPolicyTo(t, b, "<template><p>excluded-text</p></template>"),
		"<template></template>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := applyPolicyTo(t, b, "<template><h1>shown</h1></template>"),
		"<template><h1>shown</h1></template>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderDisallowTextInAppliesToADroppedElement checks that
// disallowTextIn(x) applies when the policy drops x too.  The builder used to
// discard the disallowed names when it compiled, so a policy that disallowed
// both the template element and text in it still emitted the template's text
// as bare text.  The policy and input are the ones reported in #194.
func TestBuilderDisallowTextInAppliesToADroppedElement(t *testing.T) {
	b := NewHtmlPolicyBuilder().
		DisallowElements("template").
		DisallowTextIn("template").
		AllowElements("h1")
	if got, want := applyPolicyTo(t, b,
		"<html><h1>allowed text</h1><template><p>excluded-text</p>"+
			"</template><script>script-text</script><html>"),
		"<h1>allowed text</h1>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	// Text after the dropped element resumes.
	if got, want := applyPolicyTo(t, b, "<template>hidden</template>after"),
		"after"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	// Text inside an allowed element nested in the dropped one belongs to that
	// element, and is not affected.
	if got, want := applyPolicyTo(t, b, "<template><h1>shown</h1></template>"),
		"<h1>shown</h1>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}

	// An allowed element that is dropped for having no attributes is dropped
	// all the same, so the text in it goes too.
	noBareSpans := NewHtmlPolicyBuilder().
		AllowElements("span").
		AllowAttributes("title").OnElements("span").
		DisallowTextIn("span")
	if got, want := applyPolicyTo(t, noBareSpans, "<span title=t>x</span>"),
		"<span title=\"t\"></span>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got := applyPolicyTo(t, noBareSpans, "<span>x</span>"); got != "" {
		t.Errorf("apply = %q, want empty", got)
	}
}

// TestBuilderAndCombinesDisallowedTextContainers checks that and carries a
// disallowTextIn over from either factory, unless the other allows text in
// that element: grants union under and, as they do for elements and attributes.
func TestBuilderAndCombinesDisallowedTextContainers(t *testing.T) {
	headings := NewHtmlPolicyBuilder().AllowElements("h1").ToFactory()
	noTemplateText := NewHtmlPolicyBuilder().DisallowTextIn("template").ToFactory()
	html := "<h1>a</h1><template>hidden</template>"
	if got, want := headings.Sanitize(html), "<h1>a</h1>hidden"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := headings.And(noTemplateText).Sanitize(html), "<h1>a</h1>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := noTemplateText.And(headings).Sanitize(html), "<h1>a</h1>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}

	templates := NewHtmlPolicyBuilder().AllowElements("template").ToFactory()
	if got, want := headings.And(noTemplateText).And(templates).Sanitize(html),
		"<h1>a</h1><template>hidden</template>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}

	// Disallowing the element in one factory grants nothing, so it does not
	// cancel the other factory's disallowTextIn.
	noDivs := NewHtmlPolicyBuilder().DisallowElements("div").ToFactory()
	noDivText := NewHtmlPolicyBuilder().DisallowTextIn("div").ToFactory()
	if got := noDivText.And(noDivs).Sanitize("<div>hidden</div>"); got != "" {
		t.Errorf("sanitize = %q, want empty", got)
	}
	if got := noDivs.And(noDivText).Sanitize("<div>hidden</div>"); got != "" {
		t.Errorf("sanitize = %q, want empty", got)
	}
}

// TestBuilderDisallowTextInFollowsARenamedElement checks that a kept element
// is judged by the name it was kept under, so a policy that renames span to
// div would otherwise honour disallowTextIn("span") only when the span happened
// to be dropped.  The rule follows the name the author wrote.
func TestBuilderDisallowTextInFollowsARenamedElement(t *testing.T) {
	b := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(RenameElementPolicy("div"), "span").
		AllowElements("div").
		AllowAttributes("title").OnElements("span").
		DisallowTextIn("span")
	if got, want := applyPolicyTo(t, b, "<span title=t>hi</span>"),
		"<div title=\"t\"></div>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got := applyPolicyTo(t, b, "<span>hi</span>"); got != "" {
		t.Errorf("apply = %q, want empty", got)
	}
	if got, want := applyPolicyTo(t, b, "<div>hi</div>"), "<div>hi</div>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderSuppressionResumesAfterAKeptChildCloses checks that once a kept
// child closes, the text that follows it is still inside the dropped element,
// and stays suppressed.  The old gate reset to the nearest kept ancestor at
// every close tag, so that text leaked.
func TestBuilderSuppressionResumesAfterAKeptChildCloses(t *testing.T) {
	b := NewHtmlPolicyBuilder().AllowElements("p")
	if got, want := applyPolicyTo(t, b, "<noscript>a<p>b</p>c</noscript>"),
		"<p>b</p>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	// Text after the dropped element itself is unaffected.
	if got, want := applyPolicyTo(t, b, "<noscript>a<p>b</p>c</noscript>d"),
		"<p>b</p>d"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := applyPolicyTo(t, b.DisallowTextIn("template"),
		"<template>a<p>b</p>c</template>"), "<p>b</p>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderTextInADroppedCellOfAKeptRowIsKeptBesideTheTable checks the other
// side of the gate following the nearest kept element: text inside a dropped
// child of a kept element that cannot hold text itself is not written straight
// into that element.  A browser would not keep text directly inside a <tr>
// either: it foster-parents the text out of the table.  The balancer closes the
// table's output ahead of such text, so it is written beside the table rather
// than dropped, and the output is a fixed point.  Policies that allow the cells
// are unaffected.
func TestBuilderTextInADroppedCellOfAKeptRowIsKeptBesideTheTable(t *testing.T) {
	table := "<table><tr><td>cell</td></tr></table>"
	out := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr"), table)
	if got, want := out, "<table><tbody><tr></tr></tbody></table>cell"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr"), out); got != out {
		t.Errorf("apply = %q, want %q", got, out)
	}
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td"), table),
		"<table><tbody><tr><td>cell</td></tr></tbody></table>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderTextSurvivesARenameToAnUnallowedName checks whether an element may
// hold text is said of the name the author wrote, which is the name
// allowElementsWithPolicy takes, so a rename to a name the policy does not
// allow in its own right keeps the text (#445).  The gate used to follow the
// emitted name, so the span survived as an empty div.
func TestBuilderTextSurvivesARenameToAnUnallowedName(t *testing.T) {
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(RenameElementPolicy("div"), "span").
		AllowWithoutAttributes("span"),
		"<span>hi</span>"), "<div>hi</div>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(RenameElementPolicy("div"), "b").
		AllowElements("i"),
		"<b>hi</b> <b>x<i>y</i>z</b>"), "<div>hi</div> <div>x<i>y</i>z</div>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderAllowTextInFollowsTheInputNameOfARenamedElement checks that
// allowTextIn takes the name the author wrote too, so it reaches a renamed
// element, and without it the text of a raw-text element written under that
// name stays out, whatever the policy renames it to.
func TestBuilderAllowTextInFollowsTheInputNameOfARenamedElement(t *testing.T) {
	styleToDiv := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(RenameElementPolicy("div"), "style")
	if got, want := applyPolicyTo(t, styleToDiv, "<style>a<b</style>"),
		"<div></div>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := applyPolicyTo(t, styleToDiv.AllowTextIn("style"), "<style>a<b</style>"),
		"<div>a&lt;b</div>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderRenameIntoALiteralContentElementStillNeedsAllowTextInOnTheTarget
// checks that a rename into an element whose content a browser reads literally
// is held to the bar the builder sets for that name: text in a style needs
// allowTextIn("style") whether the author wrote <style> or a <div> the policy
// turned into one.  Otherwise a rename would be a way to write raw stylesheet
// or script text without saying so.
func TestBuilderRenameIntoALiteralContentElementStillNeedsAllowTextInOnTheTarget(t *testing.T) {
	divToStyle := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(RenameElementPolicy("style"), "div")
	if got, want := applyPolicyTo(t, divToStyle, "<div>a{b:c}</div>"),
		"<style></style>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := applyPolicyTo(t, divToStyle.AllowTextIn("style"), "<div>a{b:c}</div>"),
		"<style>a{b:c}</style>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderNestedElementInsideRenamedLiteralContentUsesOuterTextGate checks
// that a nested kept element does not override a literal element's text gate.
func TestBuilderNestedElementInsideRenamedLiteralContentUsesOuterTextGate(t *testing.T) {
	divToStyle := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(RenameElementPolicy("style"), "div").
		AllowElements("b", "style")
	html := "<div>a<b>bold</b>c</div><b>after</b>"

	if got, want := applyPolicyTo(t, divToStyle, html), "<style></style><b>after</b>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := applyPolicyTo(t, divToStyle.AllowTextIn("style"), html),
		"<style>aboldc</style><b>after</b>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderVoidElementRenamedToANonVoidOneIsClosedAtOnce checks that a void
// element renamed to one that is not void is closed at once (#450).  The lexer
// never produces a close tag for br, and the balancer, which also goes by the
// input name, never synthesizes one, so the renamed element used to stay open
// until its parent closed and swallowed every sibling after it.  Same result
// whether or not the target may hold text: the text after the void element
// belongs to the paragraph.
func TestBuilderVoidElementRenamedToANonVoidOneIsClosedAtOnce(t *testing.T) {
	html := "<p>a<br>b<i>c</i>d</p><p>e</p>"
	want := "<p>a<span></span>bcd</p><p>e</p>"
	if got := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(RenameElementPolicy("span"), "br").
		AllowElements("p", "span"), html); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(RenameElementPolicy("span"), "br").
		AllowElements("p"), html); got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderVoidElementRenamedToANonVoidOneDoesNotNest checks that the
// balancer caps how deep the output nests, but it never counts a void input
// element, so the phantom entries of #450 nested past the cap: three hundred br
// renamed to span came out as three hundred spans inside one another.
func TestBuilderVoidElementRenamedToANonVoidOneDoesNotNest(t *testing.T) {
	var html, expected strings.Builder
	for i := 0; i < 300; i++ {
		html.WriteString("<br>")
		expected.WriteString("<span></span>")
	}
	if got := applyPolicyTo(t, NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(RenameElementPolicy("span"), "br").
		AllowElements("span"), html.String()); got != expected.String() {
		t.Errorf("apply = %q, want %q", got, expected.String())
	}
}

// TestBuilderNonVoidElementRenamedToAVoidOne checks that the reverse rename, to
// a void element, has nothing to close in the output, and the text after the
// void element belongs to the enclosing container, as it does after a dropped
// element.  Text was disallowed in the element by the name the author wrote, so
// that still holds.
func TestBuilderNonVoidElementRenamedToAVoidOne(t *testing.T) {
	spanToBr := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(RenameElementPolicy("br"), "span").
		AllowWithoutAttributes("span").
		AllowElements("p")
	if got, want := applyPolicyTo(t, spanToBr, "<p>x<span>y</span>z</p>"),
		"<p>x<br />yz</p>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if got, want := applyPolicyTo(t, spanToBr.DisallowTextIn("span"),
		"<p>x<span>y</span>z</p>"), "<p>x<br />z</p>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderCloseTagOfAnElementRenamedToAVoidOnePopsOnlyThatElement checks
// that the close tag of an element renamed to a void one pops that element and
// nothing else.  Before #450 the policy pushed nothing for it, so the close tag
// found the nearest open element of the same input name instead and ended the
// outer span early, leaving c outside it.
func TestBuilderCloseTagOfAnElementRenamedToAVoidOnePopsOnlyThatElement(t *testing.T) {
	classedSpanToBr := NewHtmlPolicyBuilder().
		AllowElementsWithPolicy(
			FuncElementPolicy(func(name string, attrs []string) (string, []string, bool) {
				if len(attrs) == 0 {
					return "span", attrs, true
				}
				return "br", attrs, true
			}), "span").
		AllowWithoutAttributes("span").
		AllowAttributes("class").OnElements("span")
	if got, want := applyPolicyTo(t, classedSpanToBr, "<span>a<span class=x>b</span>c</span>"),
		"<span>a<br class=\"x\" />bc</span>"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
}

// TestBuilderFactoryDoesNotRetainBuilder checks that a factory is typically
// parked in a package-level variable for the life of the program, so nothing it
// holds may point back at the throwaway builder.  The value policies behind
// matching used to capture the builder through the attribute builder.  The
// original walks the object graph with reflection; this port does the same with
// the reflect package, over the project's own types only, and reports a path
// for every builder found so a regression names the field that leaked it.
func TestBuilderFactoryDoesNotRetainBuilder(t *testing.T) {
	factory := NewHtmlPolicyBuilder().
		AllowElements("a", "p", "span", "img").
		AllowAttributes("href").OnElements("a").
		AllowAttributes("lang").MatchingPattern(MustCompilePattern("[a-z]{2}")).
		Globally().
		AllowAttributes("title").
		MatchingPredicate(func(v string) bool { return v != "" }).Globally().
		AllowAttributes("align").MatchingValues(true, "left", "right").
		OnElements("p").
		AllowAttributes("dir").MatchingValues(false, "ltr", "rtl").
		Globally().
		AllowAttributes("style").Globally().
		AllowUrlProtocols("https").
		AllowTextIn("span").
		RequireRelNofollowOnLinks().
		WithPreprocessor(HtmlStreamEventProcessorFunc(func(sink HtmlStreamEventReceiver) HtmlStreamEventReceiver {
			return sink
		})).
		ToFactory().
		And(NewHtmlPolicyBuilder().
			AllowAttributes("id").MatchingPattern(MustCompilePattern("[a-z]+")).
			OnElements("p").
			ToFactory())

	for _, root := range []struct {
		name string
		f    *PolicyFactory
	}{
		{"factory", factory},
		{"prepackaged", Sanitizers.FORMATTING.And(Sanitizers.BLOCKS).And(Sanitizers.STYLES).
			And(Sanitizers.LINKS).And(Sanitizers.TABLES).And(Sanitizers.IMAGES)},
	} {
		if found := buildersReachableFrom(root.f); len(found) != 0 {
			t.Errorf("%s retains a builder at %v", root.name, found)
		}
	}
}

// buildersReachableFrom walks the value graph under root and returns a path for
// every policy builder or attribute builder found, so a regression names the
// field that leaked it.  Strings, byte slices and the other standard library
// leaves carry no builder, so this port descends through the fields, slices,
// arrays and maps of this package's types only.
func buildersReachableFrom(root *PolicyFactory) []string {
	var found []string
	seen := map[interface{}]bool{}
	walkBuilderGraph(reflect.ValueOf(root), root, "factory", seen, &found)
	return found
}

// walkBuilderGraph reports every builder reachable from o, through paths this
// package's own types make up.
func walkBuilderGraph(v reflect.Value, from interface{}, path string, seen map[interface{}]bool, found *[]string) {
	switch v.Kind() {
	case reflect.Interface, reflect.Ptr:
		if v.IsNil() {
			return
		}
		if v.Kind() == reflect.Ptr {
			if seen[v.Interface()] {
				return
			}
			seen[v.Interface()] = true
		}
		if _, ok := v.Interface().(*HtmlPolicyBuilder); ok {
			*found = append(*found, path)
			return
		}
		if _, ok := v.Interface().(*AttributeBuilder); ok {
			*found = append(*found, path)
			return
		}
		t := v.Type()
		for t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		if t.PkgPath() != "github.com/owasp/java-html-sanitizer" {
			return
		}
		walkBuilderGraph(v.Elem(), from, path, seen, found)
	case reflect.Struct:
		t := v.Type()
		if t.PkgPath() != "github.com/owasp/java-html-sanitizer" {
			return
		}
		if seen[v.Addr().Interface()] {
			return
		}
		seen[v.Addr().Interface()] = true
		for i := 0; i < v.NumField(); i++ {
			walkBuilderGraph(v.Field(i), from, path+"."+t.Field(i).Name, seen, found)
		}
	case reflect.Map:
		for _, key := range v.MapKeys() {
			walkBuilderGraph(key, from, path+".key", seen, found)
			walkBuilderGraph(v.MapIndex(key), from, path+"["+fmt.Sprintf("%v", key.Interface())+"]",
				seen, found)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			walkBuilderGraph(v.Index(i), from, path+"["+itoa(i)+"]", seen, found)
		}
	}
}

// itoa formats n the way the original's string concatenation does.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append(digits, byte('0'+n%10))
		n /= 10
	}
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}
	return string(digits)
}

// mustCssSchemaWithPropertiesMap builds a schema from caller-supplied
// definitions, failing the test if it is not self-contained.
func mustCssSchemaWithPropertiesMap(t *testing.T, properties map[string]*cssProperty) *cssSchema {
	t.Helper()
	s, err := cssSchemaWithPropertiesMap(properties)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
