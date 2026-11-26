// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the above conditions are met:
// Redistributions of source code must retain the above copyright notice, this
// list of conditions and the following disclaimer.  Redistributions in binary
// form must reproduce the above copyright notice, this list of conditions and
// the following disclaimer in the documentation and/or other materials
// provided with the distribution.  THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT
// HOLDERS AND CONTRIBUTORS "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES,
// INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND
// FITNESS FOR A PARTICULAR PURPOSE ARE DISCLAIMED.  IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR
// PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF
// LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING
// NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE,
// EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package sanitizer

import (
	"strings"
	"testing"
)

// The cases in this file come from the SanitizersTest suite of the original
// Java implementation.

func TestSanitizersFormatting(t *testing.T) {
	assertEquals(t, "", Sanitizers.Formatting.Sanitize(""))
	assertEquals(t, "Hello, World!", Sanitizers.Formatting.Sanitize("Hello, World!"))
	assertEquals(t, "Hello, <b>World</b>!",
		Sanitizers.Formatting.Sanitize("Hello, <b>World</b>!"))
	assertEquals(t, "Hello, <b>World</b>!",
		Sanitizers.Formatting.Sanitize(
			"<p>Hello, <b onclick=alert(1337)>World</b>!</p>"))
}

func TestSanitizersBlocks(t *testing.T) {
	assertEquals(t, "", Sanitizers.Blocks.Sanitize(""))
	assertEquals(t, "Hello, World!", Sanitizers.Blocks.Sanitize("Hello, World!"))
	assertEquals(t, "Hello, World!", Sanitizers.Blocks.Sanitize("Hello, <b>World</b>!"))
	assertEquals(t, "<p>Hello, World!</p>",
		Sanitizers.Blocks.Sanitize(
			"<p onclick=alert(1337)>Hello, <b>World</b>!</p>"))
}

func TestSanitizersBlockAndFormattingElements(t *testing.T) {
	s := Sanitizers.Blocks.And(Sanitizers.Formatting)
	r1 := Sanitizers.Blocks.And(Sanitizers.Formatting).And(Sanitizers.Blocks)
	r2 := Sanitizers.Blocks.And(Sanitizers.Formatting).And(Sanitizers.Formatting)
	for _, f := range []*PolicyFactory{s, r1, r2} {
		assertEquals(t, "", f.Sanitize(""))
		assertEquals(t, "Hello, World!", f.Sanitize("Hello, World!"))
		assertEquals(t, "Hello, <b>World</b>!", f.Sanitize("Hello, <b>World</b>!"))
		assertEquals(t, "<p>Hello, <b>World</b>!</p>",
			f.Sanitize("<p onclick=alert(1337)>Hello, <b>World</b>!</p>"))
	}
}

func TestSanitizersStylesAndFormatting(t *testing.T) {
	sanitizer := Sanitizers.Formatting.
		And(Sanitizers.Blocks).
		And(Sanitizers.Styles).
		And(Sanitizers.Links)
	input := "<span style=\"font-weight:bold;" +
		"text-decoration:underline;background-color:yellow\"" +
		">aaaaaaaaaaaaaaaaaaaaaaa</span>"
	assertEquals(t, input, sanitizer.Sanitize(input))
}

func TestSanitizersAndIntersects(t *testing.T) {
	restrictedLink := NewPolicyBuilder().
		AllowElements("a").
		AllowUrlProtocols("https").
		AllowAttributes("href", "title").OnElements("a").
		ToFactory()
	inline := Sanitizers.Formatting.And(Sanitizers.Links)
	inputHTML := "<a href='http://foo.com/'>Hello, <b>World</b></a>" +
		"<a title='!' href='https://foo.com/#!'>!</a>"
	and1 := restrictedLink.And(inline)
	and2 := inline.And(restrictedLink)
	assertEquals(t, "Hello, World<a title=\"!\" href=\"https://foo.com/#!\">!</a>",
		restrictedLink.Sanitize(inputHTML))
	want := "Hello, <b>World</b><a title=\"!\" href=\"https://foo.com/#!\">!</a>"
	assertEquals(t, want, and1.Sanitize(inputHTML))
	assertEquals(t, want, and2.Sanitize(inputHTML))
}

func TestSanitizersImages(t *testing.T) {
	s := Sanitizers.Images
	assertEquals(t, "foo", s.Sanitize("<a href=\"javascript:alert(1337)\">foo</a>"))
	assertEquals(t, "<img src=\"foo.gif\" />", s.Sanitize("<img src=\"foo.gif\">"))
	assertEquals(t, "", s.Sanitize("<img src=\"javascript://alert(1337)\">"))
	assertEquals(t,
		"<img src=\"x.gif\" alt=\"y\" width=\"96\" height=\"64\" border=\"0\" />",
		s.Sanitize("<img src=\"x.gif\" alt=\"y\" width=96 height=64 border=0>"))
	assertEquals(t,
		"<img src=\"x.png\" alt=\"y\" height=\"64\" border=\"0\" />",
		s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=64 border=0>"))
	assertEquals(t, "<img src=\"test.jpg\" loading=\"lazy\" />",
		s.Sanitize("<img src=\"test.jpg\" loading=\"lazy\">"))
	assertEquals(t, "<img src=\"test.jpg\" loading=\"eager\" />",
		s.Sanitize("<img src=\"test.jpg\" loading=\"eager\">"))
	assertEquals(t, "<img src=\"test.jpg\" />",
		s.Sanitize("<img src=\"test.jpg\" loading=\"auto\">"))
	assertEquals(t, "<img src=\"test.jpg\" />",
		s.Sanitize("<img src=\"test.jpg\" loading=\"javascript:alert(1337)\">"))
}

func TestSanitizersIntegerAttributePolicy(t *testing.T) {
	s := Sanitizers.Images
	assertEquals(t,
		"<img src=\"x.png\" alt=\"y\" height=\"0\" border=\"0\" />",
		s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=0 border=0>"))
	assertEquals(t,
		"<img src=\"x.png\" alt=\"y\" height=\"069\" border=\"0\" />",
		s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=069 border=0>"))
	assertEquals(t,
		"<img src=\"x.png\" alt=\"y\" height=\"64\" border=\"0\" />",
		s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=64.43 border=0>"))
	assertEquals(t,
		"<img src=\"x.png\" alt=\"y\" border=\"0\" />",
		s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=-64 border=0>"))
	assertEquals(t,
		"<img src=\"x.png\" alt=\"y\" border=\"0\" />",
		s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=\"\" border=0>"))
	assertEquals(t,
		"<img src=\"x.png\" alt=\"y\" border=\"0\" />",
		s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=.43 border=0>"))
	assertEquals(t,
		"<img src=\"x.png\" alt=\"y\" border=\"0\" />",
		s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=something border=0>"))
	assertEquals(t,
		"<img src=\"x.png\" alt=\"y\" border=\"0\" />",
		s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=596thin border=0>"))
}

func TestSanitizersTableColspanRowspan(t *testing.T) {
	s := Sanitizers.Tables
	assertEquals(t,
		"<table><tbody><tr><td colspan=\"3\">cell</td></tr></tbody></table>",
		s.Sanitize("<table><tr><td colspan=\"3\">cell</td></tr></table>"))
	assertEquals(t,
		"<table><tbody><tr><td rowspan=\"4\">cell</td></tr></tbody></table>",
		s.Sanitize("<table><tr><td rowspan=\"4\">cell</td></tr></table>"))
	assertEquals(t,
		"<table><tbody><tr><td>cell</td></tr></tbody></table>",
		s.Sanitize("<table><tr><td colspan=\"three\">cell</td></tr></table>"))
	assertEquals(t,
		"<table><tbody><tr><td colspan=\"3\">cell</td></tr></tbody></table>",
		s.Sanitize("<table><tr><td colspan=\"3.5\">cell</td></tr></table>"))
}

func TestSanitizersTableHeadersAndScope(t *testing.T) {
	s := Sanitizers.Tables
	// scope is limited to the four spec values and canonicalized to lower case.
	assertEquals(t,
		"<table><tbody><tr><th scope=\"col\">h</th></tr></tbody></table>",
		s.Sanitize("<table><tr><th scope=\"col\">h</th></tr></table>"))
	assertEquals(t,
		"<table><tbody><tr><th scope=\"rowgroup\">h</th></tr></tbody></table>",
		s.Sanitize("<table><tr><th scope=\"RowGroup\">h</th></tr></table>"))
	assertEquals(t,
		"<table><tbody><tr><th>h</th></tr></tbody></table>",
		s.Sanitize("<table><tr><th scope=\"random\">h</th></tr></table>"))
	assertEquals(t,
		"<table><tbody><tr><th>h</th></tr></tbody></table>",
		s.Sanitize("<table><tr><th scope=\"col row\">h</th></tr></table>"))
	// scope is only meaningful on th.
	assertEquals(t,
		"<table><tbody><tr><td>c</td></tr></tbody></table>",
		s.Sanitize("<table><tr><td scope=\"col\">c</td></tr></table>"))

	// headers is a space-separated list of ids, on both td and th.
	assertEquals(t,
		"<table><tbody><tr><th headers=\"h1\">h</th>"+
			"<td headers=\"h1 h2\">c</td></tr></tbody></table>",
		s.Sanitize(
			"<table><tr><th headers=\"h1\">h</th>"+
				"<td headers=\"h1 h2\">c</td></tr></table>"))
	assertEquals(t,
		"<table><tbody><tr><td headers=\"h-1 h.2:x\">c</td></tr></tbody></table>",
		s.Sanitize("<table><tr><td headers=\"  h-1 \t h.2:x  \">c</td></tr></table>"))
	assertEquals(t,
		"<table><tbody><tr><td>c</td></tr></tbody></table>",
		s.Sanitize("<table><tr><td headers=\"\">c</td></tr></table>"))
	assertEquals(t,
		"<table><tbody><tr><td>c</td></tr></tbody></table>",
		s.Sanitize("<table><tr><td headers=\"   \">c</td></tr></table>"))
	assertEquals(t,
		"<table><tbody><tr><td>c</td></tr></tbody></table>",
		s.Sanitize("<table><tr><td headers=\"h1,h2\">c</td></tr></table>"))
	assertEquals(t,
		"<table><tbody><tr><td>c</td></tr></tbody></table>",
		s.Sanitize("<table><tr><td headers=\"javascript:alert(1)\">c</td></tr></table>"))
	assertEquals(t,
		"<table><tbody><tr><td>c</td></tr></tbody></table>",
		s.Sanitize("<table><tr><td headers=\"h1&quot; onmouseover=&quot;alert(1)\">"+
			"c</td></tr></table>"))
	assertEquals(t,
		"<table><tbody><tr><td>c</td></tr></tbody></table>",
		s.Sanitize("<table><tr><td headers=\"hé\">c</td></tr></table>"))
}

func TestSanitizersLinks(t *testing.T) {
	s := Sanitizers.Links
	assertEquals(t, "<a href=\"foo.html\" rel=\"nofollow\">Link text</a>",
		s.Sanitize("<a href=\"foo.html\">Link text</a>"))
	assertEquals(t, "<a href=\"foo.html\" rel=\"nofollow\">Link text</a>",
		s.Sanitize("<a href=\"foo.html\" onclick=\"alert(1337)\">Link text</a>"))
	assertEquals(t,
		"<a href=\"http://example.com/x.html\" rel=\"nofollow\">Link text</a>",
		s.Sanitize("<a href=\"http://example.com/x.html\" onclick=\"alert(1337)\">Link text</a>"))
	assertEquals(t,
		"<a href=\"https://example.com/x.html\" rel=\"nofollow\">Link text</a>",
		s.Sanitize("<a href=\"https://example.com/x.html\" onclick=\"alert(1337)\">Link text</a>"))
	assertEquals(t,
		"<a href=\"HTTPS://example.com/x.html\" rel=\"nofollow\">Link text</a>",
		s.Sanitize("<a href=\"HTTPS://example.com/x.html\" onclick=\"alert(1337)\">Link text</a>"))
	assertEquals(t,
		"<a href=\"//example.com/x.html\" rel=\"nofollow\">Link text</a>",
		s.Sanitize("<a href=\"//example.com/x.html\" onclick=\"alert(1337)\">Link text</a>"))
	assertEquals(t, "Link text",
		s.Sanitize("<a href=\"javascript:alert(1337).html\" onclick=\"alert(1337)\">Link text</a>"))
	// Not a link.  Instead, an attempt to intercept URL references that has
	// not been explicitly allowed.
	assertEquals(t, "Header text",
		s.Sanitize("<a name=\"header\" id=\"header\">Header text</a>"))
}

func TestSanitizersLinksRelAttributeAdditionsOrder(t *testing.T) {
	pf := Sanitizers.Links.And(NewPolicyBuilder().
		AllowElements("a").
		RequireRelsOnLinks("noopener", "noreferrer").
		ToFactory())
	assertEquals(t,
		"<a href=\"foo.html\" rel=\"nofollow noopener noreferrer\">Link text</a>",
		pf.Sanitize("<a href=\"foo.html\">Link text</a>"))

	pf = Sanitizers.Links.And(NewPolicyBuilder().
		AllowElements("a").
		RequireRelsOnLinks("noreferrer", "noopener").
		ToFactory())
	assertEquals(t,
		"<a href=\"foo.html\" rel=\"nofollow noreferrer noopener\">Link text</a>",
		pf.Sanitize("<a href=\"foo.html\">Link text</a>"))
}

func TestSanitizersExplicitlyAllowedProtocolsAreCaseInsensitive(t *testing.T) {
	s := NewPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowStandardUrlProtocols().
		AllowUrlProtocols("file"). // Don't try this at home
		ToFactory()
	input := "<a href='file:///etc/passwd'>Copy and paste this into email</a>" +
		"<a href='FILE:///etc/passwd'>Or this one</a>" +
		"<a href='F\u0130LE:///etc/passwd'>not with Turkish dotted I's</a>" +
		"<a href='fail:///etc/passed'>The fail protocol needs to happen</a>"
	want := "<a href=\"file:///etc/passwd\">Copy and paste this into email</a>" +
		"<a href=\"FILE:///etc/passwd\">Or this one</a>" +
		"not with Turkish dotted I&#39;s" +
		"The fail protocol needs to happen"
	assertEquals(t, want, s.Sanitize(input))
}

func TestSanitizersIssue9StylesInTables(t *testing.T) {
	input := "" +
		"<table style=\"color: rgb(0, 0, 0);" +
		" font-family: Arial, Geneva, sans-serif;\">" +
		"<tbody>" +
		"<tr>" +
		"<th>Column One</th><th>Column Two</th>" +
		"</tr>" +
		"<tr>" +
		"<td align=\"center\"" +
		" style=\"background-color: rgb(255, 255, 254);\">" +
		"<font size=\"2\">Size 2</font></td>" +
		"<td align=\"center\"" +
		" style=\"background-color: rgb(255, 255, 254);\">" +
		"<font size=\"7\">Size 7</font></td>" +
		"</tr>" +
		"</tbody>" +
		"</table>"
	s := NewPolicyBuilder().
		AllowElements("table", "tbody", "thead", "tr", "td", "th").
		AllowCommonBlockElements().
		AllowCommonInlineFormattingElements().
		AllowStyling().
		AllowAttributes("align").MatchingValues(true, "left", "center", "right").
		OnElements("table", "tr", "td", "th").
		AllowAttributes("size").OnElements("font", "img").
		ToFactory()
	sanitized := "" +
		"<table style=\"color:rgb( 0 , 0 , 0 );" +
		"font-family:&#39;Arial&#39; , &#39;Geneva&#39; , sans-serif\">" +
		"<tbody>" +
		"<tr>" +
		"<th>Column One</th><th>Column Two</th>" +
		"</tr>" +
		"<tr>" +
		"<td align=\"center\"" +
		" style=\"background-color:rgb( 255 , 255 , 254 )\">" +
		"<font size=\"2\">Size 2</font></td>" +
		"<td align=\"center\"" +
		" style=\"background-color:rgb( 255 , 255 , 254 )\">" +
		"<font size=\"7\">Size 7</font></td>" +
		"</tr>" +
		"</tbody>" +
		"</table>"
	assertEquals(t, sanitized, s.Sanitize(input))
}

func TestSanitizersSkipIfEmptyUnionsProperly(t *testing.T) {
	extras := NewPolicyBuilder().
		AllowWithoutAttributes("span", "div").
		AllowElements("span", "div", "textarea").
		// This is not the proper way to require the attribute disabled on
		// textareas.  This is a test.  This is only a test.
		AllowAttributes("disabled").OnElements("textarea").
		DisallowWithoutAttributes("textarea").
		ToFactory()
	policy := Sanitizers.Formatting.
		And(Sanitizers.Blocks).
		And(Sanitizers.Images).
		And(Sanitizers.Styles).
		And(extras)
	input := "<textarea>text</textarea><textarea disabled></textarea>" +
		"<div onclick='redirect()'><span>Styled by span</span></div>"
	want := "text<textarea disabled=\"disabled\"></textarea>" +
		"<div><span>Styled by span</span></div>"
	assertEquals(t, want, policy.Sanitize(input))
}

// Deeply nested CSS functions in a style attribute used to overflow the stack
// in the CSS grammar and let the error escape sanitize.  The declaration is
// now dropped and the rest of the attribute kept.
func TestSanitizersDeeplyNestedCssFunctionsDoNotOverflowTheStack(t *testing.T) {
	policy := Sanitizers.Styles.And(Sanitizers.Blocks)
	const depth = 200000
	opens := strings.Repeat("rgb(", depth)
	closes := strings.Repeat(")", depth)
	assertEquals(t, "<div>x</div>",
		policy.Sanitize("<div style=\"color:"+opens+"1"+closes+"\">x</div>"))
	assertEquals(t, "<div style=\"color:red;background:blue\">x</div>",
		policy.Sanitize("<div style=\"color: red; width: "+opens+"1"+closes+
			"; background: blue\">x</div>"))
	// Unclosed, the lexer closes the functions at the end of the attribute.
	assertEquals(t, "<div style=\"color:red\">x</div>",
		policy.Sanitize("<div style=\"color: red; width: "+opens+"1\">x</div>"))
}

func TestSanitizersIssue30(t *testing.T) {
	policy := Sanitizers.Formatting.And(Sanitizers.Blocks).And(Sanitizers.Styles)
	assertEquals(t, "\u00a0&gt;", policy.Sanitize("&nbsp;&gt;"))
}

func TestSanitizersScriptInTable(t *testing.T) {
	input := "<table>Hallo\r\n<script>SCRIPT</script>\nEnde\n\r"
	pf := Sanitizers.Blocks.And(Sanitizers.Formatting).
		And(Sanitizers.Links).
		And(Sanitizers.Styles).
		And(Sanitizers.Images).
		And(Sanitizers.Tables)
	assertEquals(t, "<table></table>Hallo\n\nEnde\n\n", pf.Sanitize(input))
}

func TestSanitizersIssue30Dot2(t *testing.T) {
	input := "&nbsp;&gt;"
	policy := Sanitizers.Formatting.And(Sanitizers.Blocks).And(Sanitizers.Styles)
	assertEquals(t, "\u00a0&gt;", policy.Sanitize(input))
}

// assertEquals reports a failure when got differs from want.
func assertEquals(t *testing.T, want, got string) {
	t.Helper()
	if want != got {
		t.Errorf("got %q, want %q", got, want)
	}
}
