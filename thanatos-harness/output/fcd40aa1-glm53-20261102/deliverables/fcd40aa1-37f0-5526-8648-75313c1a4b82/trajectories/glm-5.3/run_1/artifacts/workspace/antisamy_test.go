// Copyright (c) 2007-2010, Arshan Dabirsiaghi, Jason Li
// All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are met:
// Redistributions of source code must retain the above copyright notice, this
// list of conditions and the following disclaimer.  Redistributions in binary
// form must reproduce the above copyright notice, this list of conditions and
// the following disclaimer in the documentation and/or other materials
// provided with the distribution.  Neither the name of OWASP nor the names of
// its contributors may be used to endorse or promote products derived from
// this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
// AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
// IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
// ARE DISCLAIMED.  IN NO EVENT SHALL THE COPYRIGHT OWNER OR CONTRIBUTORS BE
// LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR
// CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF
// SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS
// INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN
// CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE)
// ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

// Tests of AntiSamy functionality and the basic policy which should be immune
// to XSS and CSS phishing attacks, carried over from the original's
// AntiSamyTest.

package htmlsanitizer

import (
	"encoding/base64"
	"regexp"
	"strings"
	"testing"
)

// The AntiSamy test policy: the elements it allows, the attributes it allows on
// them, nofollow on links and styling.
func antiSamyPolicy() *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElements(
			"a", "b", "br", "div", "font", "i", "img", "input", "li",
			"ol", "p", "span", "td", "ul").
		AllowAttributes("checked", "type").OnElements("input").
		AllowAttributes("color").OnElements("font").
		AllowAttributes("href").OnElements("a").
		AllowAttributes("src").OnElements("img").
		AllowAttributes("class", "id", "title").Globally().
		AllowAttributes("char").Matching(FuncAttributePolicy(
		func(elementName, attributeName, value string) (string, bool) {
			if len([]rune(value)) == 1 {
				return value, true
			}
			return "", false
		})).OnElements("td").
		AllowStandardUrlProtocols().
		RequireRelNofollowOnLinks().
		AllowStyling().
		ToFactory()
}

func antiSamySanitize(t *testing.T, html string) string {
	t.Helper()
	return antiSamyPolicy().Sanitize(html)
}

func assertSanitizedDoesNotContainAntiSamy(t *testing.T, html, dangerous string) {
	t.Helper()
	sanitized := antiSamySanitize(t, html)
	if strings.Contains(strings.ToLower(sanitized), strings.ToLower(dangerous)) {
		t.Errorf("`%s` from `%s` contains `%s`", sanitized, html, dangerous)
	}
}

func assertSanitizedDoesContainAntiSamy(t *testing.T, html, expected string) {
	t.Helper()
	sanitized := antiSamySanitize(t, html)
	if !strings.Contains(strings.ToLower(sanitized), strings.ToLower(expected)) {
		t.Errorf("`%s` from `%s` does not contain `%s`", sanitized, html, expected)
	}
}

// TestAntiSamyScriptAttacks tests basic XSS cases.
func TestAntiSamyScriptAttacks(t *testing.T) {
	assertSanitizedDoesNotContainAntiSamy(t,
		"test<script>alert(document.cookie)</script>", "script")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<<<><<script src=http://fake-evil.ru/test.js>", "<script")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<script<script src=http://fake-evil.ru/test.js>>", "<script")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<SCRIPT/XSS SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "<script")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<BODY onload!#$%&()*~+-_.,:;?@[/|\\]^`=alert(\"XSS\")>", "onload")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<BODY ONLOAD=alert('XSS')>", "alert")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<iframe src=http://ha.ckers.org/scriptlet.html <", "<iframe")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<INPUT TYPE=\"IMAGE\" SRC=\"javascript:alert('XSS');\">", "src")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<a onblur=\"alert(secret)\" href=\"http://www.google.com\">Google</a>",
		"alert")
}

// TestAntiSamyImgAttacks tests image attacks.
func TestAntiSamyImgAttacks(t *testing.T) {
	assertSanitizedDoesContainAntiSamy(t,
		"<img src=\"http://www.myspace.com/img.gif\"/>", "<img")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<img src=javascript:alert(document.cookie)>", "<img")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<IMG SRC=&#106;&#97;&#118;&#97;&#115;&#99;&#114;&#105;&#112;&#116;"+
			"&#58;&#97;&#108;&#101;&#114;&#116;&#40;&#39;&#88;&#83;&#83;&#39;&#41;>", "<img")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<IMG SRC='&#0000106&#0000097&#0000118&#0000097&#0000115"+
			"&#0000099&#0000114&#0000105&#0000112&#0000116&#0000058"+
			"&#0000097&#0000108&#0000101&#0000114&#0000116&#0000040"+
			"&#0000039&#0000088&#0000083&#0000083&#0000039&#0000041'>", "src")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<IMG SRC=\"jav&#x0D;ascript:alert('XSS');\">", "alert")

	s := "<IMG SRC=&#0000106&#0000097&#0000118&#0000097&#0000115" +
		"&#0000099&#0000114&#0000105&#0000112&#0000116&#0000058" +
		"&#0000097&#0000108&#0000101&#0000114&#0000116&#0000040" +
		"&#0000039&#0000088&#0000083&#0000083&#0000039&#0000041>"
	if out := antiSamySanitize(t, s); out != "" {
		assertSanitizedDoesContainAntiSamy(t, s, "&amp;")
	}
	antiSamySanitize(t, "<IMG SRC=&#x6A&#x61&#x76&#x61&#x73&#x63&#x72&#x69&#x70&#x74"+
		"&#x3A&#x61&#x6C&#x65&#x72&#x74&#x28&#x27&#x58&#x53&#x53&#x27&#x29>")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<IMG SRC=\"javascript:alert('XSS')\"", "javascript")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<IMG LOWSRC=\"javascript:alert('XSS');\">", "javascript")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<BGSOUND SRC=\"javascript:alert('XSS');\">", "javascript")
}

// TestAntiSamyHrefAttacks tests attacks on links and URLs.
func TestAntiSamyHrefAttacks(t *testing.T) {
	assertSanitizedDoesNotContainAntiSamy(t,
		"<LINK REL=\"stylesheet\" HREF=\"javascript:alert('XSS');\">", "href")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<LINK REL=\"stylesheet\" HREF=\"http://ha.ckers.org/xss.css\">", "href")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<STYLE>@import'http://ha.ckers.org/xss.css';</STYLE>", "ha.ckers.org")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<STYLE>BODY{-moz-binding:url(\"http://ha.ckers.org/xssmoz.xml#xss\")}"+
			"</STYLE>", "ha.ckers.org")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<STYLE>li {list-style-image: url(\"javascript:alert('XSS')\");}"+
			"</STYLE><UL><LI>XSS", "javascript")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<IMG SRC='vbscript:msgbox(\"XSS\")'>", "vbscript")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<META HTTP-EQUIV=\"refresh\" CONTENT=\"0; URL=http://;"+
			"URL=javascript:alert('XSS');\">", "<meta")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<META HTTP-EQUIV=\"refresh\" CONTENT=\"0;url=javascript:alert('XSS');\">",
		"<meta")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<META HTTP-EQUIV=\"refresh\" CONTENT=\"0;url=data:text/html;base64,"+
			"PHNjcmlwdD5hbGVydCgnWFNTJyk8L3NjcmlwdD4K\">", "<meta")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<IFRAME SRC=\"javascript:alert('XSS');\"></IFRAME>", "iframe")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<FRAMESET><FRAME SRC=\"javascript:alert('XSS');\"></FRAMESET>",
		"javascript")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<TABLE BACKGROUND=\"javascript:alert('XSS')\">", "background")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<TABLE><TD BACKGROUND=\"javascript:alert('XSS')\">", "background")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<DIV STYLE=\"background-image: url(javascript:alert('XSS'))\">",
		"javascript")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<DIV STYLE=\"width: expression(alert('XSS'));\">", "alert")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<IMG STYLE=\"xss:expr/*XSS*/ession(alert('XSS'))\">", "alert")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<STYLE>@im\\port'\\ja\\vasc\\ript:alert(\"XSS\")';</STYLE>",
		"ript:alert")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<BASE HREF=\"javascript:alert('XSS');//\">", "javascript")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<BaSe hReF=\"http://arbitrary.com/\">", "<base")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<OBJECT TYPE=\"text/x-scriptlet\" "+
			"DATA=\"http://ha.ckers.org/scriptlet.html\"></OBJECT>", "<object")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<OBJECT classid=clsid:ae24fdae-03c6-11d1-8b76-0080c744f389>"+
			"<param name=url value=javascript:alert('XSS')></OBJECT>", "javascript")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<EMBED SRC=\"http://ha.ckers.org/xss.swf\" "+
			"AllowScriptAccess=\"always\"></EMBED>", "<embed")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<EMBED SRC=\"data:image/svg+xml;base64,PHN2ZyB4bWxuczpzdmc9Imh0dH A6Ly93d3cu"+
			"dzMub3JnLzIwMDAvc3ZnIiB4bWxucz0iaHR0cDovL3d3dy53My5vcmcv MjAwMC9zdmciIHhtbG5z"+
			"OnhsaW5rPSJodHRwOi8vd3d3LnczLm9yZy8xOTk5L3hs aW5rIiB2ZXJzaW9uPSIxLjAiIHg9IjAi"+
			"IHk9IjAiIHdpZHRoPSIxOTQiIGhlaWdodD0iMjAw IiBpZ0=\" type=\"image/svg+xml\" "+
			"AllowScriptAccess=\"always\"></EMBED>", "<embed")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<SCRIPT a=\">\" SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "<script")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<SCRIPT a=\">\" '' SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>",
		"<script")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<SCRIPT a=`>` SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "<script")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<SCRIPT a=\">'>\" SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>",
		"<script")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<SCRIPT>document.write(\"<SCRI\");</SCRIPT>"+
			"PT SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "script")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<SCRIPT SRC=http://ha.ckers.org/xss.js", "<script")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<div/style=&#92&#45&#92&#109&#111&#92&#122&#92&#45&#98&#92&#105&#92&#110&#100"+
			"&#92&#105&#110&#92&#103:&#92&#117&#114&#108&#40&#47&#47&#98&#117&#115&#105"+
			"&#110&#101&#115&#115&#92&#105&#92&#110&#102&#111&#46&#99&#111&#46&#117&#107"+
			"&#92&#47&#108&#97&#98&#115&#92&#47&#120&#98&#108&#92&#47&#120&#98&#108&#92"+
			"&#46&#120&#109&#108&#92&#35&#120&#115&#115&#41&>", "style")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<a href='aim: &c:\\windows\\system32\\calc.exe' "+
			"ini='C:\\Documents and Settings\\All Users\\Start Menu\\"+
			"Programs\\Startup\\pwnd.bat'>", "aim.exe")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<!--\n<A href=\n- --><a href=javascript:alert:document.domain>test-->",
		"javascript")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<a></a style=\"\"xx:expr/**/ession(document.appendChild("+
			"document.createElement('script')).src='http://h4k.in/i.js')\">",
		"document")
}

// TestAntiSamyCssAttacks tests CSS protections.
func TestAntiSamyCssAttacks(t *testing.T) {
	assertSanitizedDoesNotContainAntiSamy(t,
		"<div style=\"position:absolute\">", "position")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<style>b { position:absolute }</style>", "position")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<div style=\"z-index:25\">test</div>", "z-index")
	assertSanitizedDoesNotContainAntiSamy(t,
		"<style>z-index:25</style>", "z-index")
}

// base64BadXMLStrings are randomly generated 300 byte sequences which generate
// parser errors, turned into strings.
var base64BadXMLStrings = []string{
	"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",
}

// TestAntiSamyIllegalXML tests a bunch of strings that have tweaked the XML
// parsing capabilities of NekoHTML.
func TestAntiSamyIllegalXML(t *testing.T) {
	for _, badXML := range base64BadXMLStrings {
		testStr, err := base64.StdEncoding.DecodeString(badXML)
		if err != nil {
			t.Fatalf("decoding %q: %v", badXML, err)
		}
		antiSamySanitize(t, string(testStr))
		antiSamySanitize(t, string(testStr))
	}

	// These fail in AntiSamy due to a bug in NekoHTML
	if got, want := antiSamySanitize(t, "<a . href=\"http://www.test.com\">"),
		"<a href=\"http://www.test.com\" rel=\"nofollow\"></a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := antiSamySanitize(t, "<a - href=\"http://www.test.com\">"),
		"<a href=\"http://www.test.com\" rel=\"nofollow\"></a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestAntiSamyPreviousBugs tests regressions from earlier issues.
func TestAntiSamyPreviousBugs(t *testing.T) {
	// issues 12 and 36: empty tags cause display problems/"formjacking".
	{
		s1 := antiSamySanitize(t, "<br ><strong></strong><a>hello world</a><b /><i/><hr>")
		strong, b, i, hr := regexp.MustCompile(`(?s).*<strong(\s*)/>.*`),
			regexp.MustCompile(`.*<b(\s*)/>.*`),
			regexp.MustCompile(`.*<i(\s*)/>.*`),
			regexp.MustCompile(`.*<hr(\s*)/>.*`)
		for _, re := range []*regexp.Regexp{strong, b, i, hr} {
			if re.MatchString(s1) {
				t.Errorf("sanitize = %q, which matches %v", s1, re)
			}
		}
	}

	// issue #20
	assertSanitizedDoesNotContainAntiSamy(t, "<b><i>Some Text</b></i>", "<i />")

	// issue #25
	if got, want := antiSamySanitize(t, "<div style=\"margin: -5em\">Test</div>"),
		"<div>Test</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}

	// issue #28
	assertSanitizedDoesContainAntiSamy(t,
		"<div style=\"font-family: Geneva, Arial, courier new, sans-serif\">Test</div>",
		"font-family:&#39;geneva&#39; , &#39;arial&#39; , &#39;courier new&#39; , sans-serif")

	// issue #32 - nekos problem
	antiSamySanitize(t, "<SCRIPT =\">\" SRC=\"\"></SCRIPT>")

	// issue #37 - OOM
	dirty := "<a onblur=\"try {parent.deselectBloggerImageGracefully();}" +
		"catch(e) {}\"" + "href=\"http://www.charityadvantage.com/" +
		"ChildrensmuseumEaston/images/BookswithBill.jpg\"><img" +
		"style=\"FLOAT: right; MARGIN: 0px 0px 10px 10px; WIDTH: 150px; CURSOR:" +
		"hand; HEIGHT: 100px\" alt=\"\"" +
		"src=\"http://www.charityadvantage.com/ChildrensmuseumEaston/images/BookswithBill.jpg\"" +
		"border=\"0\" /></a><br />Poor Bill, couldn't make it to the Museum's <span" +
		"class=\"blsp-spelling-corrected\" id=\"SPELLING_ERROR_0\">story time</span>" +
		"today, he was so busy shoveling! Well, we sure missed you Bill! So since" +
		"ou were busy moving snow we read books about snow. We found a clue in one" +
		"book which revealed a snowplow at the end of the story - we wish it had" +
		"driven to your driveway Bill. We also read a story which shared fourteen" +
		"<em>Names For Snow. </em>We'll catch up with you next week....wonder which" +
		"hat Bill will wear?<br />Jane"
	antiSamySanitize(t, dirty)

	// issue #38 - color problem/color combinations
	{
		s := "<font color=\"#fff\">Test</font>"
		expected := "<font color=\"#fff\">Test</font>"
		if got := antiSamySanitize(t, s); got != expected {
			t.Errorf("sanitize = %q, want %q", got, expected)
		}
		s = "<div style=\"color: #fff\">Test 3 letter code</div>"
		expected = "<div style=\"color:#fff\">Test 3 letter code</div>"
		if got := antiSamySanitize(t, s); got != expected {
			t.Errorf("sanitize = %q, want %q", got, expected)
		}
		s = "<font color=\"red\">Test</font>"
		expected = "<font color=\"red\">Test</font>"
		if got := antiSamySanitize(t, s); got != expected {
			t.Errorf("sanitize = %q, want %q", got, expected)
		}
		s = "<font color=\"neonpink\">Test</font>"
		expected = s
		if got := antiSamySanitize(t, s); got != expected {
			t.Errorf("sanitize = %q, want %q", got, expected)
		}
		s = "<font color=\"#000000\">Test</font>"
		expected = "<font color=\"#000000\">Test</font>"
		if got := antiSamySanitize(t, s); got != expected {
			t.Errorf("sanitize = %q, want %q", got, expected)
		}
		s = "<div style=\"color: #000000\">Test</div>"
		expected = "<div style=\"color:#000000\">Test</div>"
		if got := antiSamySanitize(t, s); got != expected {
			t.Errorf("sanitize = %q, want %q", got, expected)
		}
		antiSamySanitize(t, "<b><u>foo<style><script>alert(1)</script></style>"+
			"@import 'x';</u>bar")
	}

	// issue #41 - comment handling
	{
		if got, want := antiSamySanitize(t, "text <!-- comment -->"), "text "; got != want {
			t.Errorf("sanitize = %q, want %q", got, want)
		}
		if got, want := antiSamySanitize(t, "<div>text <!-- comment --></div>"),
			"<div>text </div>"; got != want {
			t.Errorf("sanitize = %q, want %q", got, want)
		}
		if got, want := antiSamySanitize(t, "<div>text <!--[if IE]> comment <[endif]--></div>"),
			"<div>text </div>"; got != want {
			t.Errorf("sanitize = %q, want %q", got, want)
		}
		// Nested conditional comments.  This is not very clean but the main goal
		// is to avoid any tags.
		input := "<div>text <!--[if IE]> <!--[if gte 6]> comment <[endif]--><[endif]--></div>"
		expected := "<div>text &lt;[endif]--&gt;</div>"
		if got := antiSamySanitize(t, input); got != expected {
			t.Errorf("sanitize = %q, want %q", got, expected)
		}
		// Regular comment nested inside conditional comment.
		if got, want := antiSamySanitize(t,
			"<div>text <!--[if IE]> <!-- IE specific --> comment <[endif]--></div>"),
			"<div>text  comment &lt;[endif]--&gt;</div>"; got != want {
			t.Errorf("sanitize = %q, want %q", got, want)
		}
		// These play with whitespace and have invalid comment syntax.
		if got, want := antiSamySanitize(t,
			"<div>text <!-- [ if lte 6 ]>\ncomment <[ endif\n]--></div>"),
			"<div>text </div>"; got != want {
			t.Errorf("sanitize = %q, want %q", got, want)
		}
		if got, want := antiSamySanitize(t, "<div>text <![if !IE]> comment <![endif]></div>"),
			"<div>text  comment </div>"; got != want {
			t.Errorf("sanitize = %q, want %q", got, want)
		}
		if got, want := antiSamySanitize(t, "<div>text <![ if !IE]> comment <![endif]></div>"),
			"<div>text  comment </div>"; got != want {
			t.Errorf("sanitize = %q, want %q", got, want)
		}

		attack := "[if lte 8]<script>"
		spacer := "<![if IE]>"
		var sb strings.Builder
		sb.WriteString("<div>text<!")
		for _, c := range attack {
			sb.WriteRune(c)
			sb.WriteString(spacer)
		}
		sb.WriteString("<![endif]>")
		assertSanitizedDoesNotContainAntiSamy(t, sb.String(), "<script")
	}

	// issue #44 - childless nodes of non-allowed elements won't cause an error
	{
		s := "<iframe src='http://foo.com/'></iframe>" +
			"<script src=''></script>" + "<link href='/foo.css'>"
		if got := antiSamySanitize(t, s); got != "" {
			t.Errorf("sanitize = %q, want empty", got)
		}
	}

	// issue #51 - offsite urls with () are found to be invalid
	assertSanitizedDoesNotContainAntiSamy(t,
		"<a href='http://subdomain.domain/(S(ke0lpq54bw0fvp53a10e1a45))"+
			"/MyPage.aspx'>test</a>", "(")

	// issue #56 - unnecessary spaces
	{
		s := "<SPAN style='font-weight: bold;'>Hello World!</SPAN>"
		expected := "<span style=\"font-weight:bold\">Hello World!</span>"
		if got := antiSamySanitize(t, s); got != expected {
			t.Errorf("sanitize = %q, want %q", got, expected)
		}
	}

	// issue #58 - input not in list of allowed-to-be-empty tags
	{
		s := "tgdan <input/> g  h"
		expected := "tgdan  g  h"
		if got := antiSamySanitize(t, s); got != expected {
			t.Errorf("sanitize = %q, want %q", got, expected)
		}
	}

	// issue #61 - input has newline appended if ends with an accepted tag
	{
		dirtyInput := "blah <b>blah</b>."
		if got := antiSamySanitize(t, dirtyInput); got != dirtyInput {
			t.Errorf("sanitize = %q, want %q", got, dirtyInput)
		}
	}

	// issue #69 - char attribute should allow single char or entity ref
	{
		s := "<td char='.'>test</td>"
		assertSanitizedDoesContainAntiSamy(t, s, "char")
		s = "<td char='..'>test</td>"
		assertSanitizedDoesNotContainAntiSamy(t, s, "char")
		s = "<td char='&quot;'>test</td>"
		assertSanitizedDoesContainAntiSamy(t, s, "char")
		s = "<td char='&quot;a'>test</td>"
		assertSanitizedDoesNotContainAntiSamy(t, s, "char")
		s = "<td char='&quot;&amp;'>test</td>"
		assertSanitizedDoesNotContainAntiSamy(t, s, "char")
	}

	// privately disclosed issue - cdata bypass
	assertSanitizedDoesNotContainAntiSamy(t,
		"<![CDATA[]><script>alert(1)</script>]]>", "<script")

	// confirming literal-lists work as advertised; an invalid / non-reproducible
	// bug report but the test seemed useful enough to keep.
	{
		malInput := "hello<p align='invalid'>world</p>"
		assertSanitizedDoesNotContainAntiSamy(t, malInput, "invalid")
	}
}

// TestAntiSamyNofollowAnchors tests cases dealing with nofollowAnchors.
func TestAntiSamyNofollowAnchors(t *testing.T) {
	// adds when not present
	if got, want := antiSamySanitize(t, "<a href=\"blah\">link</a>"),
		"<a href=\"blah\" rel=\"nofollow\">link</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// adds properly even with bad attr
	if got, want := antiSamySanitize(t, "<a href=\"blah\" bad=\"true\">link</a>"),
		"<a href=\"blah\" rel=\"nofollow\">link</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// rel with bad value gets corrected
	if got, want := antiSamySanitize(t, "<a href=\"blah\" rel=\"blh\">link</a>"),
		"<a href=\"blah\" rel=\"nofollow\">link</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// correct attribute doesn't get messed with
	if got, want := antiSamySanitize(t, "<a href=\"blah\" rel=\"nofollow\">link</a>"),
		"<a href=\"blah\" rel=\"nofollow\">link</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// if two correct attributes, only one remaining after scan
	if got, want := antiSamySanitize(t,
		"<a href=\"blah\" rel=\"nofollow\" rel=\"nofollow\">link</a>"),
		"<a href=\"blah\" rel=\"nofollow\">link</a>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// test if value is off - does it add?
	assertSanitizedDoesNotContainAntiSamy(t, "a href=\"blah\">link</a>", "nofollow")
}

// TestAntiSamyValidateParamAsEmbed tests that params and embeds are dropped.
func TestAntiSamyValidateParamAsEmbed(t *testing.T) {
	// a YouTube embed: none of it is allowed by this policy.
	input := "<object width=\"560\" height=\"340\"><param name=\"movie\" " +
		"value=\"http://www.youtube.com/v/IyAyd4WnvhU&hl=en&fs=1&\"></param>" +
		"<param name=\"allowFullScreen\" value=\"true\"></param>" +
		"<param name=\"allowscriptaccess\" value=\"always\"></param>" +
		"<embed src=\"http://www.youtube.com/v/IyAyd4WnvhU&hl=en&fs=1&\" " +
		"type=\"application/x-shockwave-flash\" allowscriptaccess=\"always\" " +
		"allowfullscreen=\"true\" width=\"560\" height=\"340\"></embed></object>"
	if got := antiSamySanitize(t, input); got != "" {
		t.Errorf("sanitize = %q, want empty", got)
	}

	// someone sticks a malicious URL in the value of the value attribute in the
	// param tag: the param is removed with the rest.
	input = "<object width=\"560\" height=\"340\"><param name=\"movie\" " +
		"value=\"http://supermaliciouscode.com/badstuff.swf\"></param>" +
		"<param name=\"allowFullScreen\" value=\"true\"></param>" +
		"<param name=\"allowscriptaccess\" value=\"always\"></param>" +
		"<embed src=\"http://www.youtube.com/v/IyAyd4WnvhU&hl=en&fs=1&\" " +
		"type=\"application/x-shockwave-flash\" allowscriptaccess=\"always\" " +
		"allowfullscreen=\"true\" width=\"560\" height=\"340\"></embed></object>"
	if got := antiSamySanitize(t, input); got != "" {
		t.Errorf("sanitize = %q, want empty", got)
	}

	// someone sticks a malicious URL in the value of the src attribute in the
	// embed tag: the embed is removed with the rest.
	input = "<object width=\"560\" height=\"340\"><param name=\"movie\" " +
		"value=\"http://www.youtube.com/v/IyAyd4WnvhU&hl=en&fs=1&\"></param>" +
		"<param name=\"allowFullScreen\" value=\"true\"></param>" +
		"<param name=\"allowscriptaccess\" value=\"always\"></param>" +
		"<embed src=\"http://hereswhereikeepbadcode.com/ohnoscary.swf\" " +
		"type=\"application/x-shockwave-flash\" allowscriptaccess=\"always\" " +
		"allowfullscreen=\"true\" width=\"560\" height=\"340\"></embed></object>"
	if got := antiSamySanitize(t, input); got != "" {
		t.Errorf("sanitize = %q, want empty", got)
	}
}
