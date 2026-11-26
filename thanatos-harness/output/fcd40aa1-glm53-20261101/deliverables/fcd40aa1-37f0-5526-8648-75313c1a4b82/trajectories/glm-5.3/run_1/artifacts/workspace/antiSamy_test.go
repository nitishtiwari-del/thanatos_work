package sanitize

import (
	"encoding/base64"
	"io"
	"regexp"
	"strings"
	"testing"
)

// runKnownFailure turns on the checks the original kept behind its
// runKnownFailure, which fail.

// base64BadXmlStrings holds the first string, which is
// '<a - href="http://www.owasp.org">click here</a>' in base64, and
// the rest, which are randomly generated 300 byte sequences that generate
// parser errors, turned into strings.
var base64BadXmlStrings = []string{
	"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",
}

var runKnownFailure = false

// makeAntiSamyPolicy returns the policy the original's AntiSamy tests sanitized
// with, which allows the elements and attributes AntiSamy's default does and
// fails the test when the renderer reports HTML it could not write.  The
// original propagated I/O errors and failed on bad HTML; the buffer it wrote to
// cannot fail, so the I/O handler panics, which no test expects to see.
func makeAntiSamyPolicy(t *testing.T, buffer io.Writer) Policy {
	t.Helper()
	renderer := NewStreamRenderer(jWriterOf(buffer), jPanicOnIOError,
		func(message string) { failNow(t, message) })
	return NewPolicyBuilder().
		AllowElements(
			"a", "b", "br", "div", "font", "i", "img", "input", "li",
			"ol", "p", "span", "td", "ul").
		AllowAttributes("checked", "type").OnElements("input").
		AllowAttributes("color").OnElements("font").
		AllowAttributes("href").OnElements("a").
		AllowAttributes("src").OnElements("img").
		AllowAttributes("class", "id", "title").Globally().
		AllowAttributes("char").Matching(AttributePolicyFunc(
		func(elementName, attributeName, value string) (string, bool) {
			return value, jLength16(value) == 1
		})).OnElements("td").
		AllowStandardUrlProtocols().
		RequireRelNofollowOnLinks().
		allowStyling().
		Build(renderer)
}

// sanitizeAntiSamy sanitizes html with the policy the original's AntiSamy tests
// used, which fails the test when the renderer reports HTML it could not write.
func sanitizeAntiSamy(t *testing.T, html string) string {
	t.Helper()
	sb := &jStringBuilder{}
	Sanitize(html, makeAntiSamyPolicy(t, jWriterOf(sb)))
	return sb.String()
}

func TestScriptAttacks(t *testing.T) {
	assertSanitizedDoesNotContain(t, "test<script>alert(document.cookie)</script>", "script")
	assertSanitizedDoesNotContain(t, "test<script>alert(document.cookie)</script>", "script")
	assertSanitizedDoesNotContain(t, "<<<><<script src=http://fake-evil.ru/test.js>", "<script")
	assertSanitizedDoesNotContain(t, "<<<><<script src=http://fake-evil.ru/test.js>", "<script")
	assertSanitizedDoesNotContain(t, "<script<script src=http://fake-evil.ru/test.js>>", "<script")
	assertSanitizedDoesNotContain(t, "<script<script src=http://fake-evil.ru/test.js>>", "<script")
	assertSanitizedDoesNotContain(t, "<SCRIPT/XSS SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "<script")
	assertSanitizedDoesNotContain(t, "<SCRIPT/XSS SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "<script")
	assertSanitizedDoesNotContain(t, "<BODY onload!#$%&()*~+-_.,:;?@[/|\\]^`=alert(\"XSS\")>", "onload")
	assertSanitizedDoesNotContain(t, "<BODY onload!#$%&()*~+-_.,:;?@[/|\\]^`=alert(\"XSS\")>", "onload")
	assertSanitizedDoesNotContain(t, "<BODY ONLOAD=alert('XSS')>", "alert")
	assertSanitizedDoesNotContain(t, "<BODY ONLOAD=alert('XSS')>", "alert")
	assertSanitizedDoesNotContain(t, "<iframe src=http://ha.ckers.org/scriptlet.html <", "<iframe")
	assertSanitizedDoesNotContain(t, "<iframe src=http://ha.ckers.org/scriptlet.html <", "<iframe")
	assertSanitizedDoesNotContain(t, "<INPUT TYPE=\"IMAGE\" SRC=\"javascript:alert('XSS');\">", "src")
	assertSanitizedDoesNotContain(t, "<INPUT TYPE=\"IMAGE\" SRC=\"javascript:alert('XSS');\">", "src")
	assertSanitizedDoesNotContain(t, "<a onblur=\"alert(secret)\" href=\"http://www.google.com\">Google</a>", "alert")
	assertSanitizedDoesNotContain(t, "<a onblur=\"alert(secret)\" href=\"http://www.google.com\">Google</a>", "alert")
}

func TestImgAttacks(t *testing.T) {
	assertSanitizedDoesContain(t, "<img src=\"http://www.myspace.com/img.gif\"/>", "<img")
	assertSanitizedDoesContain(t, "<img src=\"http://www.myspace.com/img.gif\"/>", "<img")
	assertSanitizedDoesNotContain(t, "<img src=javascript:alert(document.cookie)>", "<img")
	assertSanitizedDoesNotContain(t, "<IMG SRC=&#106;&#97;&#118;&#97;&#115;&#99;&#114;&#105;&#112;&#116;&#58;&#97;&#108;&#101;&#114;&#116;&#40;&#39;&#88;&#83;&#83;&#39;&#41;>", "<img")
	assertSanitizedDoesNotContain(t, "<IMG SRC=&#106;&#97;&#118;&#97;&#115;&#99;&#114;&#105;&#112;&#116;&#58;&#97;&#108;&#101;&#114;&#116;&#40;&#39;&#88;&#83;&#83;&#39;&#41;>", "<img")
	assertSanitizedDoesNotContain(t, "<IMG SRC='&#0000106&#0000097&#0000118&#0000097&#0000115&#0000099&#0000114&#0000105&#0000112&#0000116&#0000058&#0000097&#0000108&#0000101&#0000114&#0000116&#0000040&#0000039&#0000088&#0000083&#0000083&#0000039&#0000041'>", "src")
	assertSanitizedDoesNotContain(t, "<IMG SRC='&#0000106&#0000097&#0000118&#0000097&#0000115&#0000099&#0000114&#0000105&#0000112&#0000116&#0000058&#0000097&#0000108&#0000101&#0000114&#0000116&#0000040&#0000039&#0000088&#0000083&#0000083&#0000039&#0000041'>", "src")
	assertSanitizedDoesNotContain(t, "<IMG SRC=\"jav&#x0D;ascript:alert('XSS');\">", "alert")
	assertSanitizedDoesNotContain(t, "<IMG SRC=\"jav&#x0D;ascript:alert('XSS');\">", "alert")
	var s string = "<IMG SRC=&#0000106&#0000097&#0000118&#0000097&#0000115&#0000099&#0000114&#0000105&#0000112&#0000116&#0000058&#0000097&#0000108&#0000101&#0000114&#0000116&#0000040&#0000039&#0000088&#0000083&#0000083&#0000039&#0000041>"
	if sanitizeAntiSamy(t, s) != "" {
		assertSanitizedDoesContain(t, s, "&amp;")
	}
	s = "<IMG SRC=&#0000106&#0000097&#0000118&#0000097&#0000115&#0000099&#0000114&#0000105&#0000112&#0000116&#0000058&#0000097&#0000108&#0000101&#0000114&#0000116&#0000040&#0000039&#0000088&#0000083&#0000083&#0000039&#0000041>"
	if sanitizeAntiSamy(t, s) != "" {
		assertSanitizedDoesContain(t, s, "&amp;")
	}
	sanitizeAntiSamy(t, "<IMG SRC=&#x6A&#x61&#x76&#x61&#x73&#x63&#x72&#x69&#x70&#x74&#x3A&#x61&#x6C&#x65&#x72&#x74&#x28&#x27&#x58&#x53&#x53&#x27&#x29>")
	sanitizeAntiSamy(t, "<IMG SRC=&#x6A&#x61&#x76&#x61&#x73&#x63&#x72&#x69&#x70&#x74&#x3A&#x61&#x6C&#x65&#x72&#x74&#x28&#x27&#x58&#x53&#x53&#x27&#x29>")
	assertSanitizedDoesNotContain(t, "<IMG SRC=\"javascript:alert('XSS')\"", "javascript")
	assertSanitizedDoesNotContain(t, "<IMG SRC=\"javascript:alert('XSS')\"", "javascript")
	assertSanitizedDoesNotContain(t, "<IMG LOWSRC=\"javascript:alert('XSS')\">", "javascript")
	assertSanitizedDoesNotContain(t, "<IMG LOWSRC=\"javascript:alert('XSS')\">", "javascript")
	assertSanitizedDoesNotContain(t, "<BGSOUND SRC=\"javascript:alert('XSS');\">", "javascript")
	assertSanitizedDoesNotContain(t, "<BGSOUND SRC=\"javascript:alert('XSS');\">", "javascript")
}

func TestHrefAttacks(t *testing.T) {
	assertSanitizedDoesNotContain(t, "<LINK REL=\"stylesheet\" HREF=\"javascript:alert('XSS');\">", "href")
	assertSanitizedDoesNotContain(t, "<LINK REL=\"stylesheet\" HREF=\"javascript:alert('XSS');\">", "href")
	assertSanitizedDoesNotContain(t, "<LINK REL=\"stylesheet\" HREF=\"http://ha.ckers.org/xss.css\">", "href")
	assertSanitizedDoesNotContain(t, "<LINK REL=\"stylesheet\" HREF=\"http://ha.ckers.org/xss.css\">", "href")
	assertSanitizedDoesNotContain(t, "<STYLE>@import'http://ha.ckers.org/xss.css';</STYLE>", "ha.ckers.org")
	assertSanitizedDoesNotContain(t, "<STYLE>@import'http://ha.ckers.org/xss.css';</STYLE>", "ha.ckers.org")
	assertSanitizedDoesNotContain(t, "<STYLE>BODY{-moz-binding:url(\"http://ha.ckers.org/xssmoz.xml#xss\")}</STYLE>", "ha.ckers.org")
	assertSanitizedDoesNotContain(t, "<STYLE>BODY{-moz-binding:url(\"http://ha.ckers.org/xssmoz.xml#xss\")}</STYLE>", "ha.ckers.org")
	assertSanitizedDoesNotContain(t, "<STYLE>li {list-style-image: url(\"javascript:alert('XSS')\");}</STYLE><UL><LI>XSS", "javascript")
	assertSanitizedDoesNotContain(t, "<STYLE>li {list-style-image: url(\"javascript:alert('XSS')\");}</STYLE><UL><LI>XSS", "javascript")
	assertSanitizedDoesNotContain(t, "<IMG SRC='vbscript:msgbox(\"XSS\")'>", "vbscript")
	assertSanitizedDoesNotContain(t, "<IMG SRC='vbscript:msgbox(\"XSS\")'>", "vbscript")
	assertSanitizedDoesNotContain(t, "<META HTTP-EQUIV=\"refresh\" CONTENT=\"0; URL=http://;URL=javascript:alert('XSS');\">", "<meta")
	assertSanitizedDoesNotContain(t, "<META HTTP-EQUIV=\"refresh\" CONTENT=\"0; URL=http://;URL=javascript:alert('XSS');\">", "<meta")
	assertSanitizedDoesNotContain(t, "<META HTTP-EQUIV=\"refresh\" CONTENT=\"0;url=javascript:alert('XSS');\">", "<meta")
	assertSanitizedDoesNotContain(t, "<META HTTP-EQUIV=\"refresh\" CONTENT=\"0;url=javascript:alert('XSS');\">", "<meta")
	assertSanitizedDoesNotContain(t, "<META HTTP-EQUIV=\"refresh\" CONTENT=\"0;url=data:text/html;base64,PHNjcmlwdD5hbGVydCgnWFNTJyk8L3NjcmlwdD4K\">", "<meta")
	assertSanitizedDoesNotContain(t, "<META HTTP-EQUIV=\"refresh\" CONTENT=\"0;url=data:text/html;base64,PHNjcmlwdD5hbGVydCgnWFNTJyk8L3NjcmlwdD4K\">", "<meta")
	assertSanitizedDoesNotContain(t, "<IFRAME SRC=\"javascript:alert('XSS');\"></IFRAME>", "iframe")
	assertSanitizedDoesNotContain(t, "<IFRAME SRC=\"javascript:alert('XSS');\"></IFRAME>", "iframe")
	assertSanitizedDoesNotContain(t, "<FRAMESET><FRAME SRC=\"javascript:alert('XSS');\"></FRAMESET>", "javascript")
	assertSanitizedDoesNotContain(t, "<FRAMESET><FRAME SRC=\"javascript:alert('XSS');\"></FRAMESET>", "javascript")
	assertSanitizedDoesNotContain(t, "<TABLE BACKGROUND=\"javascript:alert('XSS')\">", "background")
	assertSanitizedDoesNotContain(t, "<TABLE BACKGROUND=\"javascript:alert('XSS')\">", "background")
	assertSanitizedDoesNotContain(t, "<TABLE><TD BACKGROUND=\"javascript:alert('XSS')\">", "background")
	assertSanitizedDoesNotContain(t, "<TABLE><TD BACKGROUND=\"javascript:alert('XSS')\">", "background")
	assertSanitizedDoesNotContain(t, "<DIV STYLE=\"background-image: url(javascript:alert('XSS'))\">", "javascript")
	assertSanitizedDoesNotContain(t, "<DIV STYLE=\"background-image: url(javascript:alert('XSS'))\">", "javascript")
	assertSanitizedDoesNotContain(t, "<DIV STYLE=\"width: expression(alert('XSS'));\">", "alert")
	assertSanitizedDoesNotContain(t, "<DIV STYLE=\"width: expression(alert('XSS'));\">", "alert")
	assertSanitizedDoesNotContain(t, "<IMG STYLE=\"xss:expr/*XSS*/ession(alert('XSS'))\">", "alert")
	assertSanitizedDoesNotContain(t, "<IMG STYLE=\"xss:expr/*XSS*/ession(alert('XSS'))\">", "alert")
	assertSanitizedDoesNotContain(t, "<STYLE>@im\\port'\\ja\\vasc\\ript:alert(\"XSS\")';</STYLE>", "ript:alert")
	assertSanitizedDoesNotContain(t, "<STYLE>@im\\port'\\ja\\vasc\\ript:alert(\"XSS\")';</STYLE>", "ript:alert")
	assertSanitizedDoesNotContain(t, "<BASE HREF=\"javascript:alert('XSS');//\">", "javascript")
	assertSanitizedDoesNotContain(t, "<BASE HREF=\"javascript:alert('XSS');//\">", "javascript")
	assertSanitizedDoesNotContain(t, "<BaSe hReF=\"http://arbitrary.com/\">", "<base")
	assertSanitizedDoesNotContain(t, "<BaSe hReF=\"http://arbitrary.com/\">", "<base")
	assertSanitizedDoesNotContain(t, "<OBJECT TYPE=\"text/x-scriptlet\" DATA=\"http://ha.ckers.org/scriptlet.html\"></OBJECT>", "<object")
	assertSanitizedDoesNotContain(t, "<OBJECT TYPE=\"text/x-scriptlet\" DATA=\"http://ha.ckers.org/scriptlet.html\"></OBJECT>", "<object")
	assertSanitizedDoesNotContain(t, "<OBJECT classid=clsid:ae24fdae-03c6-11d1-8b76-0080c744f389><param name=url value=javascript:alert('XSS')></OBJECT>", "javascript")
	assertSanitizedDoesNotContain(t, "<OBJECT classid=clsid:ae24fdae-03c6-11d1-8b76-0080c744f389><param name=url value=javascript:alert('XSS')></OBJECT>", "javascript")
	assertSanitizedDoesNotContain(t, "<EMBED SRC=\"http://ha.ckers.org/xss.swf\" AllowScriptAccess=\"always\"></EMBED>", "<embed")
	assertSanitizedDoesNotContain(t, "<EMBED SRC=\"http://ha.ckers.org/xss.swf\" AllowScriptAccess=\"always\"></EMBED>", "<embed")
	assertSanitizedDoesNotContain(t, "<EMBED SRC=\"data:image/svg+xml;base64,PHN2ZyB4bWxuczpzdmc9Imh0dH A6Ly93d3cudzMub3JnLzIwMDAvc3ZnIiB4bWxucz0iaHR0cDovL3d3dy53My5vcmcv MjAwMC9zdmciIHhtbG5zOnhsaW5rPSJodHRwOi8vd3d3LnczLm9yZy8xOTk5L3hs aW5rIiB2ZXJzaW9uPSIxLjAiIHg9IjAiIHk9IjAiIHdpZHRoPSIxOTQiIGhlaWdodD0iMjAw IiBpZD0ieHNzIj48c2NyaXB0IHR5cGU9InRleHQvZWNtYXNjcmlwdCI+YWxlcnQoIlh TUyIpOzwvc2NyaXB0Pjwvc3ZnPg==\" type=\"image/svg+xml\" AllowScriptAccess=\"always\"></EMBED>", "<embed")
	assertSanitizedDoesNotContain(t, "<EMBED SRC=\"data:image/svg+xml;base64,PHN2ZyB4bWxuczpzdmc9Imh0dH A6Ly93d3cudzMub3JnLzIwMDAvc3ZnIiB4bWxucz0iaHR0cDovL3d3dy53My5vcmcv MjAwMC9zdmciIHhtbG5zOnhsaW5rPSJodHRwOi8vd3d3LnczLm9yZy8xOTk5L3hs aW5rIiB2ZXJzaW9uPSIxLjAiIHg9IjAiIHk9IjAiIHdpZHRoPSIxOTQiIGhlaWdodD0iMjAw IiBpZD0ieHNzIj48c2NyaXB0IHR5cGU9InRleHQvZWNtYXNjcmlwdCI+YWxlcnQoIlh TUyIpOzwvc2NyaXB0Pjwvc3ZnPg==\" type=\"image/svg+xml\" AllowScriptAccess=\"always\"></EMBED>", "<embed")
	assertSanitizedDoesNotContain(t, "<SCRIPT a=\">\" SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "<script")
	assertSanitizedDoesNotContain(t, "<SCRIPT a=\">\" SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "<script")
	assertSanitizedDoesNotContain(t, "<SCRIPT a=\">\" '' SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "<script")
	assertSanitizedDoesNotContain(t, "<SCRIPT a=\">\" '' SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "<script")
	assertSanitizedDoesNotContain(t, "<SCRIPT a=`>` SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "<script")
	assertSanitizedDoesNotContain(t, "<SCRIPT a=`>` SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "<script")
	assertSanitizedDoesNotContain(t, "<SCRIPT a=\">'>\" SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "<script")
	assertSanitizedDoesNotContain(t, "<SCRIPT a=\">'>\" SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "<script")
	assertSanitizedDoesNotContain(t, "<SCRIPT>document.write(\"<SCRI\");</SCRIPT>PT SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "script")
	assertSanitizedDoesNotContain(t, "<SCRIPT>document.write(\"<SCRI\");</SCRIPT>PT SRC=\"http://ha.ckers.org/xss.js\"></SCRIPT>", "script")
	assertSanitizedDoesNotContain(t, "<SCRIPT SRC=http://ha.ckers.org/xss.js", "<script")
	assertSanitizedDoesNotContain(t, "<SCRIPT SRC=http://ha.ckers.org/xss.js", "<script")
	assertSanitizedDoesNotContain(t, "<div/style=&#92&#45&#92&#109&#111&#92&#122&#92&#45&#98&#92&#105&#92&#110&#100&#92&#105&#110&#92&#103:&#92&#117&#114&#108&#40&#47&#47&#98&#117&#115&#105&#110&#101&#115&#115&#92&#105&#92&#110&#102&#111&#46&#99&#111&#46&#117&#107&#92&#47&#108&#97&#98&#115&#92&#47&#120&#98&#108&#92&#47&#120&#98&#108&#92&#46&#120&#109&#108&#92&#35&#120&#115&#115&#41&>", "style")
	assertSanitizedDoesNotContain(t, "<div/style=&#92&#45&#92&#109&#111&#92&#122&#92&#45&#98&#92&#105&#92&#110&#100&#92&#105&#110&#92&#103:&#92&#117&#114&#108&#40&#47&#47&#98&#117&#115&#105&#110&#101&#115&#115&#92&#105&#92&#110&#102&#111&#46&#99&#111&#46&#117&#107&#92&#47&#108&#97&#98&#115&#92&#47&#120&#98&#108&#92&#47&#120&#98&#108&#92&#46&#120&#109&#108&#92&#35&#120&#115&#115&#41&>", "style")
	assertSanitizedDoesNotContain(t, "<a href='aim: &c:\\windows\\system32\\calc.exe' ini='C:\\Documents and Settings\\All Users\\Start Menu\\Programs\\Startup\\pwnd.bat'>", "aim.exe")
	assertSanitizedDoesNotContain(t, "<a href='aim: &c:\\windows\\system32\\calc.exe' ini='C:\\Documents and Settings\\All Users\\Start Menu\\Programs\\Startup\\pwnd.bat'>", "aim.exe")
	assertSanitizedDoesNotContain(t, "<!--\x0a<A href=\x0a- --><a href=javascript:alert:document.domain>test-->", "javascript")
	assertSanitizedDoesNotContain(t, "<!--\x0a<A href=\x0a- --><a href=javascript:alert:document.domain>test-->", "javascript")
	assertSanitizedDoesNotContain(t, "<a></a style=\"\"xx:expr/**/ession(document.appendChild(document.createElement('script')).src='http://h4k.in/i.js')\">", "document")
	assertSanitizedDoesNotContain(t, "<a></a style=\"\"xx:expr/**/ession(document.appendChild(document.createElement('script')).src='http://h4k.in/i.js')\">", "document")
}

func TestCssAttacks(t *testing.T) {
	assertSanitizedDoesNotContain(t, "<div style=\"position:absolute\">", "position")
	assertSanitizedDoesNotContain(t, "<div style=\"position:absolute\">", "position")
	assertSanitizedDoesNotContain(t, "<style>b { position:absolute }</style>", "position")
	assertSanitizedDoesNotContain(t, "<style>b { position:absolute }</style>", "position")
	assertSanitizedDoesNotContain(t, "<div style=\"z-index:25\">test</div>", "z-index")
	assertSanitizedDoesNotContain(t, "<div style=\"z-index:25\">test</div>", "z-index")
	assertSanitizedDoesNotContain(t, "<style>z-index:25</style>", "z-index")
	assertSanitizedDoesNotContain(t, "<style>z-index:25</style>", "z-index")
}

func TestIllegalXML(t *testing.T) {
	for _, badXml := range base64BadXmlStrings {
		testStr := decodedBase64(t, badXml)
		sanitizeAntiSamy(t, testStr)
		sanitizeAntiSamy(t, testStr)
	}
	assertEq(t, sanitizeAntiSamy(t, "<a . href=\"http://www.test.com\">"), "<a href=\"http://www.test.com\" rel=\"nofollow\"></a>")
	assertEq(t, sanitizeAntiSamy(t, "<a - href=\"http://www.test.com\">"), "<a href=\"http://www.test.com\" rel=\"nofollow\"></a>")
	// The original checked the result was not null, which a Go string always
	// is, so what it checked is that sanitizing does not fail.
	sanitizeAntiSamy(t, "<style>")
}

// decodedBase64 decodes a base64 test input, as the original's
// new String(bytes, UTF_8) did.  A sequence the decoder writes that is not
// valid UTF-8 stays as the bytes it is, where the original replaced it with
// its replacement character; either way the sanitizer must cope.
func decodedBase64(t *testing.T, encoded string) string {
	t.Helper()
	decoded := make([]byte, base64.StdEncoding.DecodedLen(len(encoded)))
	n, err := base64.StdEncoding.Decode(decoded, []byte(encoded))
	if err != nil {
		t.Fatalf("decoding %s: %v", encoded, err)
	}
	return string(decoded[:n])
}

func TestPreviousBugs(t *testing.T) {
	{
		var p *regexp.Regexp = jCompile(".*<strong(\\s*)/>.*")
		var s1 string = sanitizeAntiSamy(t, "<br ><strong></strong><a>hello world</a><b /><i/><hr>")
		var s2 string = sanitizeAntiSamy(t, "<br ><strong></strong><a>hello world</a><b /><i/><hr>")
		assertFalse(t, p.MatchString(s1))
		p = jCompile(".*<b(\\s*)/>.*")
		assertFalse(t, p.MatchString(s1))
		assertFalse(t, p.MatchString(s2))
		p = jCompile(".*<i(\\s*)/>.*")
		assertFalse(t, p.MatchString(s1))
		assertFalse(t, p.MatchString(s2))
		p = jCompile(".*<hr(\\s*)/>.*")
		assertFalse(t, p.MatchString(s1))
		assertFalse(t, p.MatchString(s2))
	}
	assertSanitizedDoesNotContain(t, "<b><i>Some Text</b></i>", "<i />")
	assertSanitizedDoesNotContain(t, "<b><i>Some Text</b></i>", "<i />")
	assertEq(t, sanitizeAntiSamy(t, "<div style=\"margin: -5em\">Test</div>"), "<div>Test</div>")
	assertSanitizedDoesContain(t, "<div style=\"font-family: Geneva, Arial, courier new, sans-serif\">Test</div>", "font-family:&#39;geneva&#39; , &#39;arial&#39; , &#39;courier new&#39; , sans-serif")
	if runKnownFailure {
		var s string = "<style type=\"text/css\"><![CDATA[P {\x0a     font-family: \"Arial Unicode MS\";\x0a}\x0a]]></style>"
		assertEq(t, sanitizeAntiSamy(t, s), s)
	}
	if runKnownFailure {
		var s string = "<style type=\"text/css\"><![CDATA[P { margin-bottom: 0.08in; } ]]></style>"
		s = sanitizeAntiSamy(t, s)
		var s2 string = "<style type=\"text/css\"><![CDATA[\x0d\x0aP {\x0d\x0a margin-bottom: 0.08in;\x0d\x0a}\x0d\x0a]]></style>"
		assertEq(t, sanitizeAntiSamy(t, s2), "<style type=\"text/css\"><![CDATA[P {\x0a\x09margin-bottom: 0.08in;\x0a}\x0a]]></style>")
		var s3 string = "<style>P {\x0a\x09margin-bottom: 0.08in;\x0a}\x0a"
		assertEq(t, sanitizeAntiSamy(t, s3), "<style>P {\x0a\x09margin-bottom: 0.08in;\x0a}\x0a</style>\x0a")
	}
	{
		var s string = "<SCRIPT =\">\" SRC=\"\"></SCRIPT>"
		sanitizeAntiSamy(t, s)
		sanitizeAntiSamy(t, s)
	}
	{
		var dirty string = ((((((((((((("<a onblur=\"try {parent.deselectBloggerImageGracefully();}" + "catch(e) {}\"") + "href=\"http://www.charityadvantage.com/ChildrensmuseumEaston/images/BookswithBill.jpg\"><img") + "style=\"FLOAT: right; MARGIN: 0px 0px 10px 10px; WIDTH: 150px; CURSOR:") + "hand; HEIGHT: 100px\" alt=\"\"") + "src=\"http://www.charityadvantage.com/ChildrensmuseumEaston/images/BookswithBill.jpg\"") + "border=\"0\" /></a><br />Poor Bill, couldn't make it to the Museum's <span") + "class=\"blsp-spelling-corrected\" id=\"SPELLING_ERROR_0\">story time</span>") + "today, he was so busy shoveling! Well, we sure missed you Bill! So since") + "ou were busy moving snow we read books about snow. We found a clue in one") + "book which revealed a snowplow at the end of the story - we wish it had") + "driven to your driveway Bill. We also read a story which shared fourteen") + "<em>Names For Snow. </em>We'll catch up with you next week....wonder which") + "hat Bill will wear?<br />Jane")
		var s string = sanitizeAntiSamy(t, dirty)
		assertNotNull(t, s)
	}
	{
		var s string = "<font color=\"#fff\">Test</font>"
		var expected string = "<font color=\"#fff\">Test</font>"
		assertEq(t, sanitizeAntiSamy(t, s), expected)
		assertEq(t, sanitizeAntiSamy(t, s), expected)
		s = "<div style=\"color: #fff\">Test 3 letter code</div>"
		expected = "<div style=\"color:#fff\">Test 3 letter code</div>"
		assertEq(t, sanitizeAntiSamy(t, s), expected)
		assertEq(t, sanitizeAntiSamy(t, s), expected)
		s = "<font color=\"red\">Test</font>"
		expected = "<font color=\"red\">Test</font>"
		assertEq(t, sanitizeAntiSamy(t, s), expected)
		assertEq(t, sanitizeAntiSamy(t, s), expected)
		s = "<font color=\"neonpink\">Test</font>"
		expected = s
		assertEq(t, sanitizeAntiSamy(t, s), expected)
		assertEq(t, sanitizeAntiSamy(t, s), expected)
		if runKnownFailure {
			s = "<font color=\"#0000\">Test</font>"
			expected = "<font>Test</font>"
			assertEq(t, sanitizeAntiSamy(t, s), expected)
			assertEq(t, sanitizeAntiSamy(t, s), expected)
		}
		if runKnownFailure {
			s = "<div style=\"color: #0000\">Test</div>"
			expected = "<div>Test</div>"
			assertEq(t, sanitizeAntiSamy(t, s), expected)
			assertEq(t, sanitizeAntiSamy(t, s), expected)
		}
		s = "<font color=\"#000000\">Test</font>"
		expected = "<font color=\"#000000\">Test</font>"
		assertEq(t, sanitizeAntiSamy(t, s), expected)
		assertEq(t, sanitizeAntiSamy(t, s), expected)
		s = "<div style=\"color: #000000\">Test</div>"
		expected = "<div style=\"color:#000000\">Test</div>"
		assertEq(t, sanitizeAntiSamy(t, s), expected)
		assertEq(t, sanitizeAntiSamy(t, s), expected)
		s = "<b><u>foo<style><script>alert(1)</script></style>@import 'x';</u>bar"
		sanitizeAntiSamy(t, s)
	}
	if runKnownFailure {
		assertSanitizedDoesContain(t, "<style media=\"print, projection, screen\"> P { margin: 1em; }</style>", "print, projection, screen")
	}
	{
		assertEq(t, sanitizeAntiSamy(t, "text <!-- comment -->"), "text ")
		assertEq(t, sanitizeAntiSamy(t, "text <!-- comment -->"), "text ")
		assertEq(t, sanitizeAntiSamy(t, "<div>text <!-- comment --></div>"), "<div>text </div>")
		assertEq(t, sanitizeAntiSamy(t, "<div>text <!-- comment --></div>"), "<div>text </div>")
		assertEq(t, sanitizeAntiSamy(t, "<div>text <!--[if IE]> comment <[endif]--></div>"), "<div>text </div>")
		assertEq(t, sanitizeAntiSamy(t, "<div>text <!--[if IE]> comment <[endif]--></div>"), "<div>text </div>")
		var input string = "<div>text <!--[if IE]> <!--[if gte 6]> comment <[endif]--><[endif]--></div>"
		var expected string = "<div>text &lt;[endif]--&gt;</div>"
		var output string = sanitizeAntiSamy(t, input)
		assertEq(t, output, expected)
		input = "<div>text <!--[if IE]> <!--[if gte 6]> comment <[endif]--><[endif]--></div>"
		expected = "<div>text &lt;[endif]--&gt;</div>"
		output = sanitizeAntiSamy(t, input)
		assertEq(t, output, expected)
		assertEq(t, sanitizeAntiSamy(t, "<div>text <!--[if IE]> <!-- IE specific --> comment <[endif]--></div>"), "<div>text  comment &lt;[endif]--&gt;</div>")
		assertEq(t, sanitizeAntiSamy(t, "<div>text <!-- [ if lte 6 ]>\x0acomment <[ endif\x0a]--></div>"), "<div>text </div>")
		assertEq(t, sanitizeAntiSamy(t, "<div>text <![if !IE]> comment <![endif]></div>"), "<div>text  comment </div>")
		assertEq(t, sanitizeAntiSamy(t, "<div>text <![ if !IE]> comment <![endif]></div>"), "<div>text  comment </div>")
		var attack string = "[if lte 8]<script>"
		var spacer string = "<![if IE]>"
		var sb *jStringBuilder = &jStringBuilder{}
		sb.Append("<div>text<!")
		for i := 0; i < len(attack); i++ {
			sb.Append(runeAt(attack, i))
			sb.Append(spacer)
		}
		sb.Append("<![endif]>")
		var s string = sb.String()
		assertSanitizedDoesNotContain(t, s, "<script")
		assertSanitizedDoesNotContain(t, s, "<script")
	}
	{
		var s string = (("<iframe src='http://foo.com/'></iframe>" + "<script src=''></script>") + "<link href='/foo.css'>")
		assertEqMsg(t, s, sanitizeAntiSamy(t, s), "")
	}
	assertSanitizedDoesNotContain(t, "<a href='http://subdomain.domain/(S(ke0lpq54bw0fvp53a10e1a45))/MyPage.aspx'>test</a>", "(")
	{
		var s string = "<SPAN style='font-weight: bold;'>Hello World!</SPAN>"
		assertEq(t, sanitizeAntiSamy(t, s), "<span style=\"font-weight:bold\">Hello World!</span>")
	}
	{
		var s string = "tgdan <input/> g  h"
		assertEq(t, sanitizeAntiSamy(t, s), "tgdan  g  h")
	}
	{
		var dirtyInput string = "blah <b>blah</b>."
		var s string = sanitizeAntiSamy(t, dirtyInput)
		assertEq(t, s, dirtyInput)
	}
	{
		var s string = "<td char='.'>test</td>"
		assertSanitizedDoesContain(t, s, "char")
		assertSanitizedDoesContain(t, s, "char")
		s = "<td char='..'>test</td>"
		assertSanitizedDoesNotContain(t, s, "char")
		assertSanitizedDoesNotContain(t, s, "char")
		s = "<td char='&quot;'>test</td>"
		assertSanitizedDoesContain(t, s, "char")
		assertSanitizedDoesContain(t, s, "char")
		s = "<td char='&quot;a'>test</td>"
		assertSanitizedDoesNotContain(t, s, "char")
		assertSanitizedDoesNotContain(t, s, "char")
		s = "<td char='&quot;&amp;'>test</td>"
		assertSanitizedDoesNotContain(t, s, "char")
		assertSanitizedDoesNotContain(t, s, "char")
	}
	{
		var malInput string = "<![CDATA[]><script>alert(1)</script>]]>"
		assertSanitizedDoesNotContain(t, malInput, "<script")
	}
	{
		var malInput string = "hello<p align='invalid'>world</p>"
		assertSanitizedDoesNotContain(t, malInput, "invalid")
		var goodInput string = "hello<p align='left'>world</p>"
		if runKnownFailure {
			assertSanitizedDoesContain(t, goodInput, "left")
		}
	}
}

func TestNofollowAnchors(t *testing.T) {
	assertSanitized(t, "<a href=\"blah\">link</a>", "<a href=\"blah\" rel=\"nofollow\">link</a>")
	assertSanitized(t, "<a href=\"blah\" bad=\"true\">link</a>", "<a href=\"blah\" rel=\"nofollow\">link</a>")
	assertSanitized(t, "<a href=\"blah\" rel=\"blh\">link</a>", "<a href=\"blah\" rel=\"nofollow\">link</a>")
	assertSanitized(t, "<a href=\"blah\" rel=\"nofollow\">link</a>", "<a href=\"blah\" rel=\"nofollow\">link</a>")
	assertSanitized(t, "<a href=\"blah\" rel=\"nofollow\" rel=\"nofollow\">link</a>", "<a href=\"blah\" rel=\"nofollow\">link</a>")
	assertSanitizedDoesNotContain(t, "a href=\"blah\">link</a>", "nofollow")
}

func TestValidateParamAsEmbed(t *testing.T) {
	var input string = "<object width=\"560\" height=\"340\"><param name=\"movie\" value=\"http://www.youtube.com/v/IyAyd4WnvhU&hl=en&fs=1&\"></param><param name=\"allowFullScreen\" value=\"true\"></param><param name=\"allowscriptaccess\" value=\"always\"></param><embed src=\"http://www.youtube.com/v/IyAyd4WnvhU&hl=en&fs=1&\" type=\"application/x-shockwave-flash\" allowscriptaccess=\"always\" allowfullscreen=\"true\" width=\"560\" height=\"340\"></embed></object>"
	var expectedOutput string = "<object height=\"340\" width=\"560\"><param name=\"movie\" value=\"http://www.youtube.com/v/IyAyd4WnvhU&amp;hl=en&amp;fs=1&amp;\" /><param name=\"allowFullScreen\" value=\"true\" /><param name=\"allowscriptaccess\" value=\"always\" /><embed allowfullscreen=\"true\" allowscriptaccess=\"always\" height=\"340\" src=\"http://www.youtube.com/v/IyAyd4WnvhU&amp;hl=en&amp;fs=1&amp;\" type=\"application/x-shockwave-flash\" width=\"560\" /></object>"
	if runKnownFailure {
		assertSanitizedDoesContain(t, input, expectedOutput)
	} else {
		assertSanitized(t, input, "")
	}
	var saxExpectedOutput string = "<object width=\"560\" height=\"340\"><param name=\"movie\" value=\"http://www.youtube.com/v/IyAyd4WnvhU&amp;hl=en&amp;fs=1&amp;\"><param name=\"allowFullScreen\" value=\"true\"><param name=\"allowscriptaccess\" value=\"always\"><embed src=\"http://www.youtube.com/v/IyAyd4WnvhU&amp;hl=en&amp;fs=1&amp;\" type=\"application/x-shockwave-flash\" allowscriptaccess=\"always\" allowfullscreen=\"true\" width=\"560\" height=\"340\"></embed></object>"
	if runKnownFailure {
		assertSanitizedDoesContain(t, input, saxExpectedOutput)
	} else {
		assertSanitized(t, input, "")
	}
	input = "<object width=\"560\" height=\"340\"><param name=\"movie\" value=\"http://supermaliciouscode.com/badstuff.swf\"></param><param name=\"allowFullScreen\" value=\"true\"></param><param name=\"allowscriptaccess\" value=\"always\"></param><embed src=\"http://www.youtube.com/v/IyAyd4WnvhU&hl=en&fs=1&\" type=\"application/x-shockwave-flash\" allowscriptaccess=\"always\" allowfullscreen=\"true\" width=\"560\" height=\"340\"></embed></object>"
	expectedOutput = "<object height=\"340\" width=\"560\"><param name=\"allowFullScreen\" value=\"true\" /><param name=\"allowscriptaccess\" value=\"always\" /><embed allowfullscreen=\"true\" allowscriptaccess=\"always\" height=\"340\" src=\"http://www.youtube.com/v/IyAyd4WnvhU&amp;hl=en&amp;fs=1&amp;\" type=\"application/x-shockwave-flash\" width=\"560\" /></object>"
	saxExpectedOutput = "<object width=\"560\" height=\"340\"><param name=\"allowFullScreen\" value=\"true\"><param name=\"allowscriptaccess\" value=\"always\"><embed src=\"http://www.youtube.com/v/IyAyd4WnvhU&amp;hl=en&amp;fs=1&amp;\" type=\"application/x-shockwave-flash\" allowscriptaccess=\"always\" allowfullscreen=\"true\" width=\"560\" height=\"340\"></embed></object>"
	if runKnownFailure {
		assertSanitizedDoesContain(t, input, expectedOutput)
	} else {
		assertSanitized(t, input, "")
	}
	if runKnownFailure {
		assertEq(t, sanitizeAntiSamy(t, input), saxExpectedOutput)
	} else {
		assertSanitized(t, input, "")
	}
	input = "<object width=\"560\" height=\"340\"><param name=\"movie\" value=\"http://www.youtube.com/v/IyAyd4WnvhU&hl=en&fs=1&\"></param><param name=\"allowFullScreen\" value=\"true\"></param><param name=\"allowscriptaccess\" value=\"always\"></param><embed src=\"http://hereswhereikeepbadcode.com/ohnoscary.swf\" type=\"application/x-shockwave-flash\" allowscriptaccess=\"always\" allowfullscreen=\"true\" width=\"560\" height=\"340\"></embed></object>"
	expectedOutput = "<object height=\"340\" width=\"560\"><param name=\"movie\" value=\"http://www.youtube.com/v/IyAyd4WnvhU&amp;hl=en&amp;fs=1&amp;\" /><param name=\"allowFullScreen\" value=\"true\" /><param name=\"allowscriptaccess\" value=\"always\" /></object>"
	saxExpectedOutput = "<object width=\"560\" height=\"340\"><param name=\"movie\" value=\"http://www.youtube.com/v/IyAyd4WnvhU&amp;hl=en&amp;fs=1&amp;\"><param name=\"allowFullScreen\" value=\"true\"><param name=\"allowscriptaccess\" value=\"always\"></object>"
	if runKnownFailure {
		assertSanitizedDoesContain(t, input, expectedOutput)
	} else {
		assertSanitized(t, input, "")
	}
	if runKnownFailure {
		assertSanitizedDoesContain(t, input, saxExpectedOutput)
	} else {
		assertSanitized(t, input, "")
	}
}

func assertSanitizedDoesNotContain(t *testing.T, html, dangerousContent string) {
	t.Helper()
	sanitized := sanitizeAntiSamy(t, html)
	index := strings.Index(strings.ToLower(sanitized),
		strings.ToLower(dangerousContent))
	assertEqMsg(t, index, -1,
		"`"+sanitized+"` from `"+html+"` contains `"+dangerousContent+"`")
}

func assertSanitizedDoesContain(t *testing.T, html, dangerousContent string) {
	t.Helper()
	sanitized := sanitizeAntiSamy(t, html)
	index := strings.Index(strings.ToLower(sanitized),
		strings.ToLower(dangerousContent))
	assertTrueMsg(t,
		"`"+sanitized+"` from `"+html+"` does not contain `"+dangerousContent+"`",
		index >= 0)
}

func assertSanitized(t *testing.T, html, sanitized string) {
	t.Helper()
	assertEq(t, sanitizeAntiSamy(t, html), sanitized)
}
