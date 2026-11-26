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
	"strings"
	"testing"
)

func TestSanitizersFormatting(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"Hello, World!", "Hello, World!"},
		{"Hello, <b>World</b>!", "Hello, <b>World</b>!"},
		{"<p>Hello, <b onclick=alert(1337)>World</b>!</p>", "Hello, <b>World</b>!"},
	} {
		if got := Sanitizers.FORMATTING.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizersBlockElements(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"Hello, World!", "Hello, World!"},
		{"Hello, <b>World</b>!", "Hello, World!"},
		{"<p onclick=alert(1337)>Hello, <b>World</b>!</p>", "<p>Hello, World!</p>"},
	} {
		if got := Sanitizers.BLOCKS.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizersBlockAndFormattingElements(t *testing.T) {
	s := Sanitizers.BLOCKS.And(Sanitizers.FORMATTING)
	r1 := Sanitizers.BLOCKS.And(Sanitizers.FORMATTING).And(Sanitizers.BLOCKS)
	r2 := Sanitizers.BLOCKS.And(Sanitizers.FORMATTING).And(Sanitizers.FORMATTING)
	for _, f := range []*PolicyFactory{s, r1, r2} {
		for _, c := range []struct{ in, want string }{
			{"", ""},
			{"Hello, World!", "Hello, World!"},
			{"Hello, <b>World</b>!", "Hello, <b>World</b>!"},
			{"<p onclick=alert(1337)>Hello, <b>World</b>!</p>", "<p>Hello, <b>World</b>!</p>"},
		} {
			if got := f.Sanitize(c.in); got != c.want {
				t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
			}
		}
	}
}

func TestSanitizersStylesAndFormatting(t *testing.T) {
	sanitizer := Sanitizers.FORMATTING.
		And(Sanitizers.BLOCKS).And(Sanitizers.STYLES).And(Sanitizers.LINKS)
	input := "<span style=\"font-weight:bold;" +
		"text-decoration:underline;background-color:yellow\"" +
		">aaaaaaaaaaaaaaaaaaaaaaa</span>"
	if got := sanitizer.Sanitize(input); got != input {
		t.Errorf("sanitize = %q, want %q", got, input)
	}
}

func TestSanitizersAndIntersects(t *testing.T) {
	restrictedLink := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowUrlProtocols("https").
		AllowAttributes("href", "title").OnElements("a").
		ToFactory()
	inline := Sanitizers.FORMATTING.And(Sanitizers.LINKS)
	inputHTML := "<a href='http://foo.com/'>Hello, <b>World</b></a>" +
		"<a title='!' href='https://foo.com/#!'>!</a>"
	and1 := restrictedLink.And(inline)
	and2 := inline.And(restrictedLink)
	for _, c := range []struct {
		name, want string
		factory    *PolicyFactory
	}{
		{"https-only links",
			"Hello, World<a title=\"!\" href=\"https://foo.com/#!\">!</a>", restrictedLink},
		{"inline els",
			"<a href=\"http://foo.com/\" rel=\"nofollow\">Hello, <b>World</b></a>" +
				"<a href=\"https://foo.com/#!\" rel=\"nofollow\">!</a>", inline},
		{"https-only links and inline els",
			"Hello, <b>World</b>" +
				"<a title=\"!\" href=\"https://foo.com/#!\" rel=\"nofollow\">!</a>", and1},
		{"inline els and https-only links",
			"Hello, <b>World</b>" +
				"<a title=\"!\" href=\"https://foo.com/#!\" rel=\"nofollow\">!</a>", and2},
	} {
		if got := c.factory.Sanitize(inputHTML); got != c.want {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSanitizersImages(t *testing.T) {
	s := Sanitizers.IMAGES
	for _, c := range []struct{ in, want string }{
		{"<a href=\"javascript:alert(1337)\">foo</a>", "foo"},
		{"<img src=\"foo.gif\">", "<img src=\"foo.gif\" />"},
		{"<img src=\"javascript://alert(1337)\">", ""},
		{"<img src=\"x.gif\" alt=\"y\" width=96 height=64 border=0>",
			"<img src=\"x.gif\" alt=\"y\" width=\"96\" height=\"64\" border=\"0\" />"},
		{"<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=64 border=0>",
			"<img src=\"x.png\" alt=\"y\" height=\"64\" border=\"0\" />"},
		{"<img src=\"test.jpg\" loading=\"lazy\">",
			"<img src=\"test.jpg\" loading=\"lazy\" />"},
		{"<img src=\"test.jpg\" loading=\"eager\">",
			"<img src=\"test.jpg\" loading=\"eager\" />"},
		{"<img src=\"test.jpg\" loading=\"auto\">", "<img src=\"test.jpg\" />"},
		{"<img src=\"test.jpg\" loading=\"javascript:alert(1337)\">",
			"<img src=\"test.jpg\" />"},
	} {
		if got := s.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizersIntegerAttributePolicy(t *testing.T) {
	s := Sanitizers.IMAGES
	for _, c := range []struct{ in, want string }{
		{"<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=0 border=0>",
			"<img src=\"x.png\" alt=\"y\" height=\"0\" border=\"0\" />"},
		{"<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=069 border=0>",
			"<img src=\"x.png\" alt=\"y\" height=\"069\" border=\"0\" />"},
		{"<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=64.43 border=0>",
			"<img src=\"x.png\" alt=\"y\" height=\"64\" border=\"0\" />"},
		{"<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=-64 border=0>",
			"<img src=\"x.png\" alt=\"y\" border=\"0\" />"},
		{"<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=\"\" border=0>",
			"<img src=\"x.png\" alt=\"y\" border=\"0\" />"},
		{"<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=.43 border=0>",
			"<img src=\"x.png\" alt=\"y\" border=\"0\" />"},
		{"<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=something border=0>",
			"<img src=\"x.png\" alt=\"y\" border=\"0\" />"},
		{"<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=596thin border=0>",
			"<img src=\"x.png\" alt=\"y\" border=\"0\" />"},
	} {
		if got := s.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizersTableColspanRowspan(t *testing.T) {
	s := Sanitizers.TABLES
	for _, c := range []struct{ in, want string }{
		{"<table><tr><td colspan=\"3\">cell</td></tr></table>",
			"<table><tbody><tr><td colspan=\"3\">cell</td></tr></tbody></table>"},
		{"<table><tr><td rowspan=\"4\">cell</td></tr></table>",
			"<table><tbody><tr><td rowspan=\"4\">cell</td></tr></tbody></table>"},
		{"<table><tr><td colspan=\"three\">cell</td></tr></table>",
			"<table><tbody><tr><td>cell</td></tr></tbody></table>"},
		{"<table><tr><td colspan=\"3.5\">cell</td></tr></table>",
			"<table><tbody><tr><td colspan=\"3\">cell</td></tr></tbody></table>"},
	} {
		if got := s.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizersTableHeadersAndScope(t *testing.T) {
	s := Sanitizers.TABLES
	for _, c := range []struct{ in, want string }{
		// scope is limited to the four spec values and canonicalized to lower case.
		{"<table><tr><th scope=\"col\">h</th></tr></table>",
			"<table><tbody><tr><th scope=\"col\">h</th></tr></tbody></table>"},
		{"<table><tr><th scope=\"RowGroup\">h</th></tr></table>",
			"<table><tbody><tr><th scope=\"rowgroup\">h</th></tr></tbody></table>"},
		{"<table><tr><th scope=\"random\">h</th></tr></table>",
			"<table><tbody><tr><th>h</th></tr></tbody></table>"},
		{"<table><tr><th scope=\"col row\">h</th></tr></table>",
			"<table><tbody><tr><th>h</th></tr></tbody></table>"},
		// scope is only meaningful on th.
		{"<table><tr><td scope=\"col\">c</td></tr></table>",
			"<table><tbody><tr><td>c</td></tr></tbody></table>"},
		// headers is a space-separated list of ids, on both td and th.
		{"<table><tr><th headers=\"h1\">h</th><td headers=\"h1 h2\">c</td></tr></table>",
			"<table><tbody><tr><th headers=\"h1\">h</th>" +
				"<td headers=\"h1 h2\">c</td></tr></tbody></table>"},
		{"<table><tr><td headers=\"  h-1 \t h.2:x  \">c</td></tr></table>",
			"<table><tbody><tr><td headers=\"h-1 h.2:x\">c</td></tr></tbody></table>"},
		{"<table><tr><td headers=\"\">c</td></tr></table>",
			"<table><tbody><tr><td>c</td></tr></tbody></table>"},
		{"<table><tr><td headers=\"   \">c</td></tr></table>",
			"<table><tbody><tr><td>c</td></tr></tbody></table>"},
		{"<table><tr><td headers=\"h1,h2\">c</td></tr></table>",
			"<table><tbody><tr><td>c</td></tr></tbody></table>"},
		{"<table><tr><td headers=\"javascript:alert(1)\">c</td></tr></table>",
			"<table><tbody><tr><td>c</td></tr></tbody></table>"},
		{"<table><tr><td headers=\"h1&quot; onmouseover=&quot;alert(1)\">c</td></tr></table>",
			"<table><tbody><tr><td>c</td></tr></tbody></table>"},
		{"<table><tr><td headers=\"hé\">c</td></tr></table>",
			"<table><tbody><tr><td>c</td></tr></tbody></table>"},
	} {
		if got := s.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizersLinks(t *testing.T) {
	s := Sanitizers.LINKS
	for _, c := range []struct{ in, want string }{
		{"<a href=\"foo.html\">Link text</a>",
			"<a href=\"foo.html\" rel=\"nofollow\">Link text</a>"},
		{"<a href=\"foo.html\" onclick=\"alert(1337)\">Link text</a>",
			"<a href=\"foo.html\" rel=\"nofollow\">Link text</a>"},
		{"<a href=\"http://example.com/x.html\" onclick=\"alert(1337)\">Link text</a>",
			"<a href=\"http://example.com/x.html\" rel=\"nofollow\">Link text</a>"},
		{"<a href=\"https://example.com/x.html\" onclick=\"alert(1337)\">Link text</a>",
			"<a href=\"https://example.com/x.html\" rel=\"nofollow\">Link text</a>"},
		{"<a href=\"HTTPS://example.com/x.html\" onclick=\"alert(1337)\">Link text</a>",
			"<a href=\"HTTPS://example.com/x.html\" rel=\"nofollow\">Link text</a>"},
		{"<a href=\"//example.com/x.html\" onclick=\"alert(1337)\">Link text</a>",
			"<a href=\"//example.com/x.html\" rel=\"nofollow\">Link text</a>"},
		{"<a href=\"javascript:alert(1337).html\" onclick=\"alert(1337)\">Link text</a>",
			"Link text"},
		// Not a link.  Instead, an attempt to intercept URL references that has
		// not been explicitly allowed.
		{"<a name=\"header\" id=\"header\">Header text</a>", "Header text"},
	} {
		if got := s.Sanitize(c.in); got != c.want {
			t.Errorf("sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizersLinksRelAttributeAdditionsOrder(t *testing.T) {
	// Issue 336.
	pf := Sanitizers.LINKS.And(NewHtmlPolicyBuilder().
		AllowElements("a").
		RequireRelsOnLinks("noopener", "noreferrer").
		ToFactory())

	if got, want := pf.Sanitize("<a href=\"foo.html\">Link text</a>"),
		"<a href=\"foo.html\" rel=\"nofollow noopener noreferrer\">Link text</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}

	pf = Sanitizers.LINKS.And(NewHtmlPolicyBuilder().
		AllowElements("a").
		RequireRelsOnLinks("noreferrer", "noopener").
		ToFactory())

	if got, want := pf.Sanitize("<a href=\"foo.html\">Link text</a>"),
		"<a href=\"foo.html\" rel=\"nofollow noreferrer noopener\">Link text</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestSanitizersExplicitlyAllowedProtocolsAreCaseInsensitive(t *testing.T) {
	// Issue 24.
	s := NewHtmlPolicyBuilder().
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
	if got := s.Sanitize(input); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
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
	s := NewHtmlPolicyBuilder().
		AllowElements("table", "tbody", "thead", "tr", "td", "th").
		AllowCommonBlockElements().
		AllowCommonInlineFormattingElements().
		AllowStyling().
		AllowAttributes("align").MatchingValues(true, "left", "center", "right").
		OnElements("table", "tr", "td", "th").
		AllowAttributes("size").OnElements("font", "img").
		ToFactory()
	want := "" +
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
	if got := s.Sanitize(input); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestSanitizersSkipIfEmptyUnionsProperly(t *testing.T) {
	// Issue 23
	extras := NewHtmlPolicyBuilder().
		AllowWithoutAttributes("span", "div").
		AllowElements("span", "div", "textarea").
		// This is not the proper way to require the attribute disabled on
		// textareas.  This is a test.  This is only a test.
		AllowAttributes("disabled").OnElements("textarea").
		DisallowWithoutAttributes("textarea").
		ToFactory()
	policy := Sanitizers.FORMATTING.
		And(Sanitizers.BLOCKS).
		And(Sanitizers.IMAGES).
		And(Sanitizers.STYLES).
		And(extras)
	input := "<textarea>text</textarea><textarea disabled></textarea>" +
		"<div onclick='redirect()'><span>Styled by span</span></div>"
	want := "text<textarea disabled=\"disabled\"></textarea>" +
		"<div><span>Styled by span</span></div>"
	if got := policy.Sanitize(input); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestSanitizersDeeplyNestedCssFunctionsDoNotOverflowTheStack checks that
// deeply nested CSS functions in a style attribute, which used to overflow the
// stack in the CSS grammar and let the error escape sanitize(), are dropped
// while the rest of the attribute is kept.
func TestSanitizersDeeplyNestedCssFunctionsDoNotOverflowTheStack(t *testing.T) {
	policy := Sanitizers.STYLES.And(Sanitizers.BLOCKS)
	depth := 200000
	var opens, closes strings.Builder
	for i := 0; i < depth; i++ {
		opens.WriteString("rgb(")
		closes.WriteByte(')')
	}
	if got, want := policy.Sanitize(
		"<div style=\"color:"+opens.String()+"1"+closes.String()+"\">x</div>"),
		"<div>x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := policy.Sanitize(
		"<div style=\"color: red; width: "+opens.String()+"1"+closes.String()+
			"; background: blue\">x</div>"),
		"<div style=\"color:red;background:blue\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// Unclosed, the lexer closes the functions at the end of the attribute.
	if got, want := policy.Sanitize(
		"<div style=\"color: red; width: "+opens.String()+"1\">x</div>"),
		"<div style=\"color:red\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestSanitizersIssue30(t *testing.T) {
	test := "&nbsp;&gt;"

	policy := Sanitizers.FORMATTING.And(Sanitizers.BLOCKS).
		And(Sanitizers.STYLES)

	if got, want := policy.Sanitize(test), "\u00a0&gt;"; got != want {
		t.Errorf("sanitize(%q) = %q, want %q", test, got, want)
	}
}

func TestSanitizersScriptInTable(t *testing.T) {
	input := "<table>Hallo\r\n<script>SCRIPT</script>\nEnde\n\r"
	pf := Sanitizers.BLOCKS.And(Sanitizers.FORMATTING).
		And(Sanitizers.LINKS).
		And(Sanitizers.STYLES).
		And(Sanitizers.IMAGES).
		And(Sanitizers.TABLES)
	// The CRLF after "Hallo" becomes LF
	// The LF before "Ende" becomes LF
	// The LF CR after "Ende" becomes LF LF
	if got, want := pf.Sanitize(input), "<table></table>Hallo\n\nEnde\n\n"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestSanitizersAndOrdering(t *testing.T) {
	input := "" +
		"xss<a href=\"http://www.google.de\" style=\"color:red\"" +
		" onmouseover=alert(1) onmousemove=\"alert(2)\" onclick=alert(3)>" +
		"g" +
		"<img src=\"http://example.org\"/>oogle</a>"
	want := "" +
		"xss<a href=\"http://www.google.de\" style=\"color:red\"" +
		" rel=\"nofollow\">" +
		"g" +
		"<img src=\"http://example.org\" />oogle</a>"

	for _, permutation := range permutations([]*PolicyFactory{
		Sanitizers.BLOCKS, Sanitizers.IMAGES, Sanitizers.STYLES, Sanitizers.LINKS,
	}) {
		policyFactory := permutation[0]
		for _, p := range permutation[1:] {
			policyFactory = policyFactory.And(p)
		}
		if got := policyFactory.Sanitize(input); got != want {
			t.Errorf("%v: sanitize = %q, want %q", permutation, got, want)
		}
	}
}

func TestSanitizersAngularBindingsInSanitizedCode(t *testing.T) {
	s := NewHtmlPolicyBuilder().
		AllowElements("a", "b", "title").
		AllowAttributes("href").OnElements("a").
		AllowAttributes("title").Globally().
		AllowStandardUrlProtocols().
		ToFactory()

	unsafe := "" +
		"<title>\n" +
		"Prevent Side Effects Due to {{expressions}} in angle brackets\n" +
		"</title>\n" +
		"<b>Also in {{regularTextNodes}}</b>\n" +
		"<b>Text nodes can be {<!-- split -->{Sneaky}}</b>\n" +
		"<b>Elided {<tags>{CanSplitToo}<span></span>}</b>\n" +
		"<a href='/{{path}}'>link</a>\n" +
		"<b title='{{title}}'>tag with title</b>\n"

	sanitized := s.Sanitize(unsafe)

	safe := "" +
		"<title>\n" +
		"Prevent Side Effects Due to" +
		" {\u200B{expressions}} in angle brackets\n" +
		"</title>\n" +
		"<b>Also in {<!-- -->{regularTextNodes}}</b>\n" +
		"<b>Text nodes can be {<!-- -->{Sneaky}}</b>\n" +
		"<b>Elided {<!-- -->{CanSplitToo}}</b>\n" +
		"<a href=\"/%7b%7bpath%7d%7d\">link</a>\n" +
		"<b title=\"{\u200B{title}}\">tag with title</b>\n"

	if sanitized != safe {
		t.Errorf("sanitize = %q, want %q", sanitized, safe)
	}
}

func TestSanitizersIssue46(t *testing.T) {
	s := NewHtmlPolicyBuilder().
		AllowWithoutAttributes("span").
		AllowElements("span").
		ToFactory()

	unsafe := "<span onclick=alert(1337)>Foo</span>"
	safe := "<span>Foo</span>"
	if got := s.Sanitize(unsafe); got != safe {
		t.Errorf("sanitize = %q, want %q", got, safe)
	}
}

func TestSanitizersSpacesAroundURLAttributeValues(t *testing.T) {
	s := NewHtmlPolicyBuilder().
		AllowStandardUrlProtocols().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		ToFactory()

	unsafe := "<a href=\" http://example.com/ foo \t \">text</a>"
	safe := "<a href=\"http://example.com/%20foo\">text</a>"
	if got := s.Sanitize(unsafe); got != safe {
		t.Errorf("sanitize = %q, want %q", got, safe)
	}
}

func TestSanitizersStyleTagInTable(t *testing.T) {
	input := "" +
		"<table>" +
		"<style></style>" +
		"<tr><td>Foo</td></tr>" +
		"<tr><td>Bar</td></tr>" +
		"</table>"
	pf := Sanitizers.BLOCKS.
		And(Sanitizers.FORMATTING).
		And(Sanitizers.TABLES)
	want := "<table><tbody>" +
		"<tr><td>Foo</td></tr>" +
		"<tr><td>Bar</td></tr>" +
		"</tbody></table>"
	if got := pf.Sanitize(input); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestSanitizersStyleTagsInAllTheWrongPlaces(t *testing.T) {
	input := "" +
		"<select><option><style><script>alert(1)</script></style></option></select>" +
		"<svg><style>.r { color: red }</style></svg>" +
		"<style>.b { color: blue }</style>"
	pf := NewHtmlPolicyBuilder().
		AllowElements("option", "select", "style", "svg").
		AllowTextIn("style").
		ToFactory()
	want := "" +
		"<select><option>" +
		"<style></style>&lt;script&gt;alert(1)&lt;/script&gt;" +
		"</option></select>" +
		"<svg>" +
		"<style>.r { color: red }</style>" +
		"</svg>" +
		"<style>.b { color: blue }</style>"
	if got := pf.Sanitize(input); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestSanitizersSelectIsOdd(t *testing.T) {
	// Special text modes interact badly with select and option
	input := "<select><option><xmp><script>alert(1)</script></xmp></option></select>"
	pf := NewHtmlPolicyBuilder().
		AllowElements("option", "select", "xmp").
		AllowTextIn("xmp", "option").
		ToFactory()
	want := "" +
		"<select><option><pre></pre>" +
		"&lt;script&gt;alert(1)&lt;/script&gt;" +
		"</option></select>"
	if got := pf.Sanitize(input); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestSanitizersOptionAllowsText(t *testing.T) {
	input := "<select><option><pre>code goes here</pre></option></select>"
	pf := NewHtmlPolicyBuilder().
		AllowElements("option", "select", "pre").
		AllowTextIn("pre", "option").
		ToFactory()
	want := "" +
		"<select><option>" +
		"<pre>code goes here</pre>" +
		"</option></select>"
	if got := pf.Sanitize(input); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestSanitizersStyleGlobally(t *testing.T) {
	policyBuilder := NewHtmlPolicyBuilder().
		AllowAttributes("style").Globally().
		AllowElements("a", "label", "h1", "h2", "h3", "h4", "h5", "h6").
		ToFactory()
	input := "<h1 style=\"color:green ;name:user ;\">This is some green text</h1>"
	want := "<h1 style=\"color:green\">This is some green text</h1>"
	if got := policyBuilder.Sanitize(input); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestSanitizersStyleWithOtherAttributesGlobally is a regression test for #237:
// other attributes allowed globally alongside style must survive, and style
// must still be filtered through the CSS schema.
func TestSanitizersStyleWithOtherAttributesGlobally(t *testing.T) {
	policyBuilder := NewHtmlPolicyBuilder().
		AllowAttributes("style", "align").Globally().
		AllowElements("a", "label", "h1", "h2", "h3", "h4", "h5", "h6").
		ToFactory()
	input := "<h1 style=\"color:green ;name:user ;\" align=\"center\">" +
		"This is some green centered text</h1>"
	want := "<h1 style=\"color:green\" align=\"center\">" +
		"This is some green centered text</h1>"
	if got := policyBuilder.Sanitize(input); got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// permutations yields every length k partial permutation of elements, which the
// original's test ands together in every order to check that the result does
// not depend on it.
func permutations[T any](elements []T) [][]T {
	n := len(elements)
	if n == 0 {
		return nil
	}
	var out [][]T
	perm := make([]T, n)
	used := make([]bool, n)
	var fill func(depth int)
	fill = func(depth int) {
		if depth == n {
			cp := make([]T, n)
			copy(cp, perm)
			out = append(out, cp)
			return
		}
		for i, el := range elements {
			if used[i] {
				continue
			}
			used[i] = true
			perm[depth] = el
			fill(depth + 1)
			used[i] = false
		}
	}
	fill(0)
	return out
}
