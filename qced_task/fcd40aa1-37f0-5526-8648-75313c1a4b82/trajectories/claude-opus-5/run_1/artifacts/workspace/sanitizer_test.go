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
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
// FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitizer

import (
	"strings"
	"testing"
)

// formattingAndBlocks allows the markup of prose: the inline formatting
// elements, the block elements, links, tables, images and styling.
func formattingAndBlocks(t *testing.T) *PolicyFactory {
	t.Helper()
	return Formatting().And(Blocks()).And(Links()).And(Tables()).And(Images()).And(Styles())
}

func TestSanitizeDocuments(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{
			"misnested formatting is balanced and resumed",
			"<b>hi <i>there</b> you</i>",
			"<b>hi <i>there</i></b><i> you</i>",
		},
		{
			"character references are decoded and re-encoded",
			"plain text &amp; entities &#x41; &unknown;",
			"plain text &amp; entities A &amp;unknown;",
		},
		{
			"a paragraph ends where the next one starts",
			"<p>one<p>two<div>three</div>",
			"<p>one</p><p>two</p><div>three</div>",
		},
		{
			"list items close one another",
			"<ul><li>a<li>b</ul>",
			"<ul><li>a</li><li>b</li></ul>",
		},
		{
			"a table gets the parts a browser would imply",
			"<table><tr><td>cell</table>",
			"<table><tbody><tr><td>cell</td></tr></tbody></table>",
		},
		{
			"a stray cell is wrapped in a table",
			"<td>stray cell</td><tr>stray row",
			"<table><tbody><tr><td>stray cell</td></tr><tr></tr></tbody></table>stray row",
		},
		{
			"scripts and styles are dropped with their content",
			"<script>alert('<b>')</script><style>p{color:red}</style>",
			"",
		},
		{
			"a link gets the rel values the policy requires",
			"<a href='http://e.com' target=_blank>x</a>",
			`<a href="http://e.com" rel="nofollow">x</a>`,
		},
		{
			"a javascript URL is dropped",
			`<a href="javascript:alert(1)">bad</a><a href="/rel">ok</a>`,
			`bad<a href="/rel" rel="nofollow">ok</a>`,
		},
		{
			"an image keeps the attributes the policy allows",
			`<img src="javascript:alert(1)" alt=hi>`,
			`<img alt="hi" />`,
		},
		{
			"an attribute that no policy allows leaves an image with nothing to say",
			`<img srcset="a.png 1x, b.png 2x">`,
			"",
		},
		{
			"comments, doctypes and processing instructions are dropped",
			"<!-- comment --><!doctype html><?pi?><![CDATA[x]]>",
			"",
		},
		{
			"unknown elements are dropped but their text is kept",
			"<custom-el attr=1>text</custom-el>",
			"text",
		},
		{
			"style declarations outside the schema are dropped",
			`<span style='display:none;color:#fff'>x</span>`,
			`<span style="color:#fff">x</span>`,
		},
		{
			"a style value keeps the properties the schema allows and drops URLs",
			`<span style='color: red; background: url(http://e.com/x.png); font-size: 12pt'>s</span>`,
			`<span style="color:red;font-size:12pt">s</span>`,
		},
		{
			"text that looks like a tag is escaped",
			"&lt;not a tag&gt; <b>&</b>",
			"&lt;not a tag&gt; <b>&amp;</b>",
		},
		{
			"an unclosed element is closed",
			"<div>unclosed",
			"<div>unclosed</div>",
		},
		{
			"end tags for elements that are not open are ignored",
			"</div></b>stray closes",
			"stray closes",
		},
		{
			"foreign content is dropped by a policy that allows none of it",
			"<svg><text>hi</text></svg><math><mi>x</mi></math>",
			"hix",
		},
		{
			"raw text elements keep their content as text",
			"<xmp><b>raw</b></xmp><plaintext>rest",
			"&lt;b&gt;raw&lt;/b&gt;rest",
		},
		{
			"a formatting element holds the paragraph that starts inside it",
			"<i>a<p>b</i>c</p>",
			"<i>a<p>b</p></i>c",
		},
		{
			"nested lists are kept",
			"<ol><li><ul><li>nested</ul></ol>",
			"<ol><li><ul><li>nested</li></ul></li></ol>",
		},
		{
			"astral characters are written as references",
			"<b>\u00e9\u20ac\U0001f600</b>",
			"<b>\u00e9\u20ac&#x1f600;</b>",
		},
		{
			"a quote in an attribute value is escaped",
			`<p title='a"b'>q</p>`,
			"<p>q</p>",
		},
		{
			"a table keeps the parts the input spells out",
			"<table><caption>c</caption><colgroup><col></colgroup><tbody><tr><th>h<td>d</table>",
			"<table><caption>c</caption><colgroup><col /></colgroup><tbody><tr><th>h</th><td>d</td></tr></tbody></table>",
		},
	}
	policy := formattingAndBlocks(t)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := policy.Sanitize(test.input); got != test.want {
				t.Errorf("Sanitize(%q)\n = %q\nwant %q", test.input, got, test.want)
			}
		})
	}
}

func TestNestingLimit(t *testing.T) {
	policy := Formatting()
	deep := strings.Repeat("<b>", 300) + "x"
	got := policy.Sanitize(deep)
	if opened := strings.Count(got, "<b>"); opened != 256 {
		t.Errorf("Sanitize of 300 nested elements opened %d, want 256", opened)
	}
	if closed := strings.Count(got, "</b>"); closed != 256 {
		t.Errorf("Sanitize of 300 nested elements closed %d, want 256", closed)
	}
	if !strings.HasSuffix(strings.TrimSuffix(got, strings.Repeat("</b>", 256)), "x") {
		t.Errorf("Sanitize of 300 nested elements dropped the text: %q", got)
	}
}

// recordingListener gathers the change reports a sanitization makes.
type recordingListener struct {
	events []string
}

func (l *recordingListener) DiscardedTag(context any, elementName string) {
	l.events = append(l.events, "tag:"+elementName)
}

func (l *recordingListener) DiscardedAttributes(context any, tagName string, attributeNames ...string) {
	l.events = append(l.events, "attrs:"+tagName+":"+strings.Join(attributeNames, ","))
}

func (l *recordingListener) DiscardedAttribute(context any, tagName, attributeName, attributeValue string) {
	l.events = append(l.events, "attr:"+tagName+":"+attributeName+"="+attributeValue)
}

func (l *recordingListener) DiscardedText(context any, elementName, text string) {
	l.events = append(l.events, "text:"+elementName+":"+text)
}

func TestChangeListenerHearsEveryDrop(t *testing.T) {
	tests := []struct {
		input string
		want  []string
	}{
		{
			`<b onclick="alert(1)" id=x>hi</b><script>x</script>`,
			[]string{
				"attrs:b:onclick,id",
				"attr:b:onclick=alert(1)",
				"attr:b:id=x",
				"tag:script",
			},
		},
		{
			"<div><b>kept</b></div>",
			[]string{"tag:div"},
		},
	}
	policy := Formatting()
	for _, test := range tests {
		listener := &recordingListener{}
		policy.SanitizeWithListener(test.input, listener, nil)
		if strings.Join(listener.events, "|") != strings.Join(test.want, "|") {
			t.Errorf("SanitizeWithListener(%q) reported %v, want %v",
				test.input, listener.events, test.want)
		}
	}
}

func TestPolicyFactoryAndCombinesPolicies(t *testing.T) {
	html := `<b>b</b><p>p</p><a href="http://e.com/">a</a>`
	if got := Formatting().Sanitize(html); got != "<b>b</b>pa" {
		t.Errorf("formatting alone = %q", got)
	}
	if got := Formatting().And(Blocks()).Sanitize(html); got != "<b>b</b><p>p</p>a" {
		t.Errorf("formatting and blocks = %q", got)
	}
	// The policies intersect, so a protocol neither allows is still dropped.
	relative, err := NewPolicyBuilder().
		AllowElements("a").AllowAttributes("href").OnElements("a").
		AllowOnlyRelativeURLs().ToFactory()
	if err != nil {
		t.Fatal(err)
	}
	got := Links().And(relative).Sanitize(`<a href="http://e.com/">x</a><a href="/y">y</a>`)
	if want := `x<a href="/y" rel="nofollow">y</a>`; got != want {
		t.Errorf("links and relative-only = %q, want %q", got, want)
	}
}

func TestSanitizeIsRepeatable(t *testing.T) {
	policy := formattingAndBlocks(t)
	input := "<p>a<b>b</b><table><tr><td>c</table>"
	first := policy.Sanitize(input)
	if second := policy.Sanitize(input); first != second {
		t.Errorf("the same document sanitized differently the second time: %q then %q",
			first, second)
	}
	if third := policy.Sanitize(first); third != first {
		t.Errorf("sanitized output is not stable: %q became %q", first, third)
	}
}
