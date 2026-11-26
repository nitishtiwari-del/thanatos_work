package sanitize

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

func nest(inner string, depth int) string {
	var sb *jStringBuilder = &jStringBuilder{}
	for i := 0; i < depth; i++ {
		sb.Append("<div>")
	}
	sb.Append(inner)
	for i := 0; i < depth; i++ {
		sb.Append("</div>")
	}
	return sb.String()
}

func TestTextSurvivesPastTheNestingLimit(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("div").ToFactory()
	for _, depth := range []int{100, 255, 256, 257, 300, 1000} {
		assertTrueMsg(t, ("text should survive at depth " + jToString(depth)), strings.Contains(p.Sanitize(nest("MARKER", depth)), "MARKER"))
	}
	var deep string = p.Sanitize(nest("MARKER", 1000))
	assertEq(t, (jSplit(deep, "<div>").length - 1), 256)
	assertEq(t, (jSplit(deep, "</div>").length - 1), 256)
}

func TestElementAtDefaultNestingLimitRoundTrips(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("div", "span", "p").AllowWithoutAttributes("span").ToFactory()
	var input string = nest("<span>x</span><p>y</p>", 255)
	var out string = p.Sanitize(input)
	assertEq(t, out, input)
	assertEq(t, p.Sanitize(out), out)
	assertEq(t, parseAsBrowser(out), parseAsBrowser(input))
}

func TestTextKeptPastTheNestingLimitIsEscaped(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("div").ToFactory()
	var out string = p.Sanitize(nest("1<2 & <img src=x onerror=alert(1)>", 300))
	assertTrueMsg(t, out, strings.Contains(out, "1&lt;2"))
	assertFalseMsg(t, out, strings.Contains(out, "<img"))
	assertFalseMsg(t, out, strings.Contains(out, "onerror"))
}

func TestSuppressedContentDoesNotResurfacePastTheNestingLimit(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("div").ToFactory()
	for _, elementName := range []string{"script", "style", "noscript", "nostyle", "noembed", "noframes", "iframe", "object", "title"} {
		var out string = p.Sanitize(nest((((("<" + elementName) + ">SECRET</") + elementName) + ">"), 300))
		assertFalseMsg(t, ((elementName + " content should stay suppressed: ") + out), strings.Contains(out, "SECRET"))
	}
	assertFalse(t, strings.Contains(p.Sanitize(nest("<script>SECRET", 300)), "SECRET"))
	assertFalse(t, strings.Contains(p.Sanitize(nest("<script><script>SECRET</script></script>", 300)), "SECRET"))
	assertTrue(t, strings.Contains(p.Sanitize(nest("<script>S</script>VISIBLE", 300)), "VISIBLE"))
	var q *PolicyFactory = NewPolicyBuilder().AllowElements("div").DisallowTextIn("template").ToFactory()
	var deep string = nest("<template>SECRET</template>", 300)
	assertFalse(t, strings.Contains(q.Sanitize(deep), "SECRET"))
	// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
}

func TestLongRunOfUnknownTagsIsLinear(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("div").ToFactory()
	var n int = 200000
	var html *jStringBuilder = jStringBuilderOf("<div>")
	var expected *jStringBuilder = jStringBuilderOf("<div>")
	for i := 0; i < n; i++ {
		html.Append("<zz>a")
		expected.Append('a')
	}
	for i := 0; i < n; i++ {
		html.Append("</zz>")
	}
	html.Append("</div>")
	expected.Append("</div>")
	var input string = html.String()
	var out string = func() string { return p.Sanitize(input) }
	assertEq(t, out, expected.String())
}

func TestNestingLimitReportsDiscardedTags(t *testing.T) {
	var discarded []string
	// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
}

func TestEmpty(t *testing.T) {
	assertEq(t, sanitize(""), "")
	assertEq(t, sanitize(nil), "")
}

func TestSimpleText(t *testing.T) {
	assertEq(t, sanitize("hello world"), "hello world")
}

func TestEntities1(t *testing.T) {
	assertEq(t, sanitize("&lt;hello world&gt;"), "&lt;hello world&gt;")
}

func TestEntities2(t *testing.T) {
	assertEq(t, sanitize("<b>hello <i>world</i></b>"), "<b>hello <i>world</i></b>")
}

func TestC1NumericReferencesAreWindows1252(t *testing.T) {
	assertEq(t, Sanitizers.Formatting.Sanitize("<b>a&#x85;b</b>"), "<b>a&#x2026;b</b>")
	assertEq(t, Sanitizers.Formatting.Sanitize("<b>a&#128;b</b>"), "<b>a€b</b>")
	assertEq(t, Sanitizers.Formatting.Sanitize("<b>a&#x81;b</b>"), "<b>ab</b>")
}

func TestUnknownTagsRemoved(t *testing.T) {
	assertEq(t, sanitize("<b>hello <bogus></bogus><i>world</i></b>"), "<b>hello <i>world</i></b>")
}

func TestUnsafeTagsRemoved(t *testing.T) {
	assertEq(t, sanitize(("<b>hello <i>world</i>" + "<script src=foo.js></script></b>")), "<b>hello <i>world</i></b>")
}

func TestUnsafeAttributesRemoved(t *testing.T) {
	assertEq(t, sanitize("<b>hello <i onclick=\"takeOverWorld(this)\">world</i></b>"), "<b>hello <i>world</i></b>")
}

func TestCruftEscaped(t *testing.T) {
	assertEq(t, sanitize("<b>hello <i>world<</i></b> & tomorrow the universe"), "<b>hello <i>world&lt;</i></b> &amp; tomorrow the universe")
}

func TestTagCruftRemoved(t *testing.T) {
	assertEq(t, sanitize("<b id=\"foo\" / -->hello <i>world<</i></b>"), "<b id=\"p-foo\">hello <i>world&lt;</i></b>")
}

func TestIdsAndClassesPrefixed(t *testing.T) {
	assertEq(t, sanitize("<b id=\"foo\" class=\"boo bar baz\">hello <i>world<</i></b>"), ("<b id=\"p-foo\" class=\"p-boo p-bar p-baz\">" + "hello <i>world&lt;</i></b>"))
}

func TestSpecialCharsInAttributes(t *testing.T) {
	assertEq(t, sanitize("<b title=\"a<b && c>b\">bar</b>"), "<b title=\"a&lt;b &amp;&amp; c&gt;b\">bar</b>")
}

func TestUnclosedTags(t *testing.T) {
	assertEq(t, sanitize("<div id=\"foo\">Bar<br>Baz"), "<div id=\"p-foo\">Bar<br />Baz</div>")
}

func TestUnopenedTags(t *testing.T) {
	assertEq(t, sanitize("Foo<b></select>Bar</b></b>Baz</select>"), "Foo<b>Bar</b>Baz")
}

func TestUnsafeEndTags(t *testing.T) {
	assertEq(t, sanitize(("</meta http-equiv=\"refesh\"" + " content=\"1;URL=http://evilgadget.com\">")), "")
}

func TestEmptyEndTags(t *testing.T) {
	assertEq(t, sanitize("<input></input>"), "<input />")
}

func TestOnLoadStripped(t *testing.T) {
	assertEq(t, sanitize("<img src=http://foo.com/bar ONLOAD=alert(1)>"), "<img />")
}

func TestClosingTagParameters(t *testing.T) {
	assertEq(t, sanitize("<p>Hello world</b style=\"width:expression(alert(1))\">"), "<p>Hello world</p>")
}

func TestOptionalEndTags(t *testing.T) {
	assertEq(t, sanitize("<ol> <li>A</li> <li>B<li>C </ol>"), "<ol><li>A</li><li>B</li><li>C </li></ol>")
}

func TestFoldingOfHtmlAndBodyTags(t *testing.T) {
	assertEq(t, sanitize(("<html><head><title>Foo</title></head>" + "<body><p>P 1</p></body></html>")), "<p>P 1</p>")
	assertEq(t, sanitize("<body bgcolor=\"blue\">Hello</body>"), "Hello")
	assertEq(t, sanitize(((((((((((("<html>" + "<head>") + "<title>Blah</title>") + "<p>Foo</p>") + "</head>") + "<body>") + "<p>One") + "<p>Two</p>") + "Three") + "<p>Four</p>") + "</body>") + "</html>")), "<p>Foo</p><p>One</p><p>Two</p>Three<p>Four</p>")
}

func TestEmptyAndValuelessAttributes(t *testing.T) {
	assertEq(t, sanitize("<input checked type=checkbox id=\"\" class=>"), "<input checked=\"checked\" type=\"checkbox\" id=\"\" class=\"\" />")
}

func TestAllowedAttributes(t *testing.T) {
	assertEq(t, sanitize("<div __foo __bar=\"foo\" foo-bar></div>"), "<div __foo=\"__foo\" __bar=\"foo\" foo-bar=\"foo-bar\"></div>")
}

func TestSgmlShortTags(t *testing.T) {
	assertEq(t, sanitize("<p/b/"), "")
	assertEq(t, sanitize("<p<b>"), "<p></p>")
	assertEq(t, sanitize("<p<a href=\"/\">first part of the text</> second part"), "<p href=\"/\">first part of the text second part</p>")
}

func TestNul(t *testing.T) {
	assertEq(t, sanitize(("<A TITLE=" + "\"harmless\x00  SCRIPT=javascript:alert(1) ignored=ignored\">")), (("<a title=" + "\"harmless  SCRIPT&#61;javascript:alert(1) ignored&#61;ignored\">") + "</a>"))
}

func TestDigitsInAttrNames(t *testing.T) {
	assertEq(t, sanitize("<div style1=\"expression('alert(1)\")\">Hello</div>"), "<div>Hello</div>")
}

func TestSupplementaryCodepointEncoding(t *testing.T) {
	assertEq(t, sanitize("&#x2F81A; | 冬 | &#xd87e;&#xdc1a;"), "&#x2f81a; | &#x2f81a; | &#x2f81a;")
}

func TestDeeplyNestedTagsDoS(t *testing.T) {
	var sanitized string = sanitize(stringRepeatedTimes("<div>", 20000))
	var n int = (len(sanitized) / len("<div></div>"))
	// PORT-MANUAL(Unhandled): primary: = n && n < = 1000 , "" + n
}

func TestInnerHTMLIE8(t *testing.T) {
	assertEq(t, sanitize("<div title=\"``onmouseover=alert(1337)\">"), "<div title=\"&#96;&#96;onmouseover&#61;alert(1337) \"></div>")
}

func TestNabobsOfNegativism(t *testing.T) {
	assertEq(t, sanitize("<noscript><evil></noscript>"), "<noscript></noscript>")
	assertEq(t, sanitize("<noscript>I <b><3</b> Ponies</noscript>"), "<noscript>I <b>&lt;3</b> Ponies</noscript>")
	assertEq(t, sanitize("<NOSCRIPT>I <b><3</b> Ponies</noscript><evil>"), "<noscript>I <b>&lt;3</b> Ponies</noscript>")
	assertEq(t, sanitize("<noframes>I <b><3</b> Ponies</noframes><evil>"), "<noframes>I <b>&lt;3</b> Ponies</noframes>")
	assertEq(t, sanitize("<noembed>I <b><3</b> Ponies</noembed><evil>"), "<noembed>I <b>&lt;3</b> Ponies</noembed>")
	assertEq(t, sanitize("<noxss>I <b><3</b> Ponies</noxss><evil>"), "<noxss>I <b>&lt;3</b> Ponies</noxss>")
	assertEq(t, sanitize("<xmp><noscript>I <b><3</b> Ponies</noscript></xmp>"), "&lt;noscript&gt;I &lt;b&gt;&lt;3&lt;/b&gt; Ponies&lt;/noscript&gt;")
}

func TestNULs(t *testing.T) {
	assertEq(t, sanitize("<b>Hello, \x00</b>"), "<b>Hello, </b>")
	assertEq(t, sanitize("<b>Hello, \x00"), "<b>Hello, </b>")
	assertEq(t, sanitize("\x00"), "")
	assertEq(t, sanitize("<b>Hello, &#0;</b>"), "<b>Hello, </b>")
	assertEq(t, sanitize("&#0;"), "")
}

func TestDegenerateComments(t *testing.T) {
	assertEq(t, sanitize("<!----!><b>after</b>"), "<b>after</b>")
	assertEq(t, sanitize("<!-----!><b>after</b>"), "<b>after</b>")
	assertEq(t, sanitize("<!->c<b>after</b>"), "c<b>after</b>")
	assertEq(t, sanitize("<!>x"), "x")
	assertEq(t, sanitize("<!-->x"), "x")
	assertEq(t, sanitize("<!--->x"), "x")
	assertEq(t, sanitize("<!--!><b>after</b>"), "")
	assertEq(t, sanitize("<!---!><b>after</b>"), "")
	assertEq(t, sanitize("<!-- a -x-><b>after</b>"), "")
	assertEq(t, sanitize("<!-- a --b-><b>after</b>"), "")
	assertEq(t, sanitize("<!-- a -x--><b>after</b>"), "<b>after</b>")
}

func TestQMarkMeta(t *testing.T) {
	assertEq(t, sanitize(((((((("" + "<?xml version=\"1\" ?>") + "Hello, ") + "<?processing instruction?>") + "<b>World") + "<?xml:namespace prefix = o ns = ") + "\"urn:schemas-microsoft-com:office:office\" />") + "</b>!")), "Hello, <b>World</b>!")
}

func TestScriptInIframe(t *testing.T) {
	assertEq(t, sanitize((("<iframe>\x0a" + "  <script>alert(Hi)</script>\x0a") + "</iframe>")), "<iframe></iframe>")
}

func TestBalancingOfEmptyTags(t *testing.T) {
	assertEq(t, sanitize((((("<span style=\"color:rgb(72, 72, 72); font-family:helveticaneue\">" + " ") + "<span>my &nbsp;</span>") + " list of style names or a ") + "</span>")), (((("<span style=\"color:rgb( 72 , 72 , 72 );font-family:&#39;helveticaneue&#39;\">" + " ") + "my  ") + " list of style names or a ") + "</span>"))
}

func TestDuplicateAttributes(t *testing.T) {
	assertEq(t, sanitize("<br id=foo id=bar>"), sanitize("<br id=\"foo\">"))
}

func TestNbsps(t *testing.T) {
	var input string = "test&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;bob"
	var policy *PolicyFactory = NewPolicyBuilder().ToFactory()
	var got string = policy.Sanitize(input)
	// PORT-MANUAL(KeyError): 'got'
}

func TestIssue254SemicolonlessNamedCharactersInUrls(t *testing.T) {
	var input string = "<a href=\"/test/?param1=valueOne&param2=valueTwo\">click me</a>"
	var want string = "<a href=\"/test/?param1&#61;valueOne&amp;param2&#61;valueTwo\">click me</a>"
	assertEq(t, sanitize(input), want)
}

func TestStylingCornerCase(t *testing.T) {
	var input string = "<a style=\\006-\\000038"
	var want string = ""
	assertEq(t, sanitize(input), want)
}

func TestCVE202566021_1(t *testing.T) {
	var actualPayload string = "<noscript><style>/* user content */.x { font-size: 12px; }<div id=\"evil\">XSS?</div></style></noscript>"
	var expectedPayload string = "<noscript><style>/* user content */.x { font-size: 12px; }</style></noscript>"
	var htmlPolicyBuilder *PolicyBuilder = NewPolicyBuilder()
	var policy *PolicyFactory = htmlPolicyBuilder.AllowElements("style", "noscript").AllowTextIn("style").ToFactory()
	var sanitized string = policy.Sanitize(actualPayload)
	assertEq(t, sanitized, expectedPayload)
}

func TestCVE202566021_2(t *testing.T) {
	var actualPayload string = "<noscript><style>/* user content */.x { font-size: 12px; }<script>alert('XSS Attack!')</script></style></noscript>"
	var expectedPayload string = "<noscript><style>/* user content */.x { font-size: 12px; }</style></noscript>"
	var htmlPolicyBuilder *PolicyBuilder = NewPolicyBuilder()
	var policy *PolicyFactory = htmlPolicyBuilder.AllowElements("style", "noscript").AllowTextIn("style").ToFactory()
	var sanitized string = policy.Sanitize(actualPayload)
	assertEq(t, sanitized, expectedPayload)
}

func TestCVE202566021_3(t *testing.T) {
	var actualPayload string = "<noscript><style>/* user content */.x { font-size: 12px; }<div id=\"good\">ALLOWED?</div></style></noscript>"
	var expectedPayload string = "<noscript><style>/* user content */.x { font-size: 12px; }</style></noscript>"
	var htmlPolicyBuilder *PolicyBuilder = NewPolicyBuilder()
	var policy *PolicyFactory = htmlPolicyBuilder.AllowElements("style", "noscript", "div").AllowTextIn("style").ToFactory()
	var sanitized string = policy.Sanitize(actualPayload)
	assertEq(t, sanitized, expectedPayload)
}

func TestCVE202566021_4(t *testing.T) {
	var actualPayload string = "<noscript><style></noscript><script>alert(1)</script>"
	var expectedPayload string = "<noscript><style></style></noscript>"
	var htmlPolicyBuilder *PolicyBuilder = NewPolicyBuilder()
	var policy *PolicyFactory = htmlPolicyBuilder.AllowElements("style", "noscript", "p").AllowTextIn("style").ToFactory()
	var sanitized string = policy.Sanitize(actualPayload)
	assertEq(t, sanitized, expectedPayload)
}

func TestCVE202566021_5(t *testing.T) {
	var actualPayload string = "<p><style></p><script>alert(1)</script>"
	var expectedPayload string = "<p><style></style></p>"
	var htmlPolicyBuilder *PolicyBuilder = NewPolicyBuilder()
	var policy *PolicyFactory = htmlPolicyBuilder.AllowElements("style", "noscript", "p").AllowTextIn("style").ToFactory()
	var sanitized string = policy.Sanitize(actualPayload)
	assertEq(t, sanitized, expectedPayload)
}

func TestCVE202566021_6(t *testing.T) {
	var actualPayload string = "<noscript><style>/* user content */.x { font-size: 12px; }< script>alert('XSS Attack!')</script></style></noscript>"
	var expectedPayload string = "<noscript><style>/* user content */.x { font-size: 12px; }</style></noscript>"
	var htmlPolicyBuilder *PolicyBuilder = NewPolicyBuilder()
	var policy *PolicyFactory = htmlPolicyBuilder.AllowElements("style", "noscript").AllowTextIn("style").ToFactory()
	var sanitized string = policy.Sanitize(actualPayload)
	assertEq(t, sanitized, expectedPayload)
}

func TestCVE202566021_7AllowedElementInStyleTextKeepsNoAttributes(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("noscript", "style", "img", "b").AllowTextIn("style").AllowAttributes("src").OnElements("img").AllowUrlProtocols("https").ToFactory()
	assertEq(t, policy.Sanitize(("<noscript><style></noscript>" + "<img src=x onerror=alert(1)></style></noscript>")), "<noscript><style></style></noscript>")
	assertEq(t, policy.Sanitize(("<noscript><style></noscript>" + "<b onmouseover=alert(1)>x</b></style></noscript>")), "<noscript><style></style></noscript>")
	assertEq(t, policy.Sanitize("<style><img src=x onerror=alert(1)></style>"), "<style></style>")
}

func TestCVE202566021_8EveryEndTagLeavesStyleText(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("noframes", "noembed", "style", "b").AllowTextIn("style").ToFactory()
	assertEq(t, policy.Sanitize(("<noframes><style></noframes>" + "<b onmouseover=alert(1)>x</b></style></noframes>")), "<noframes><style></style></noframes>")
	assertEq(t, policy.Sanitize(("<noembed><style></NOEMBED ><b onclick=alert(1)>x</b>" + "</style></noembed>")), "<noembed><style></style></noembed>")
	assertEq(t, policy.Sanitize("<style>a{} </noembed/></div></ b>b{}</style>"), "<style>a{} b{}</style>")
}

func TestCVE202566021_9IframeContent(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("noscript", "iframe", "img").AllowTextIn("iframe").AllowAttributes("src").OnElements("img").AllowUrlProtocols("https").ToFactory()
	assertEq(t, policy.Sanitize(("<noscript><iframe></noscript>" + "<img src=x onerror=alert(1)></iframe></noscript>")), "<noscript><iframe></iframe></noscript>")
}

func TestCVE202566021_10CommentElementIsNotLiteralContent(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("comment", "img").AllowTextIn("comment").AllowAttributes("src").OnElements("img").AllowUrlProtocols("https").ToFactory()
	assertEq(t, policy.Sanitize("<comment><img src=x onerror=alert(1)></comment>"), "<comment><img src=\"x\" /></comment>")
	assertEq(t, policy.Sanitize("<comment>x<img src=x onerror=alert(1)//</comment>"), "<comment>x<img src=\"x\" /></comment>")
	assertEq(t, policy.Sanitize("<comment>a &lt;b&gt; c</comment>"), "<comment>a &lt;b&gt; c</comment>")
}

func TestCVE202566021_11ChunkBoundariesCannotAssembleAnEndTag(t *testing.T) {
	// PORT-MANUAL(Unhandled): anonymous class: receiverWrapper
}

func TestCVE202566021_12EndTagBehindAStrayBracket(t *testing.T) {
	var policy *PolicyFactory = noscriptStyleImg()
	assertEq(t, policy.Sanitize(("<noscript><style><</noscript>" + "<<img src=x onerror=alert(1)></style></noscript>")), "<noscript><style></style></noscript>")
	assertEq(t, policy.Sanitize(("<noscript><style>< </noscript>" + "<img src=x onerror=alert(1)></style></noscript>")), "<noscript><style>< </style></noscript>")
	assertEq(t, policy.Sanitize(("<noscript><style><3</noscript>" + "<img src=x onerror=alert(1)></style></noscript>")), "<noscript><style><3</style></noscript>")
	assertEq(t, policy.Sanitize(("<noscript><style><?</noscript>" + "<img src=x onerror=alert(1)>?></style></noscript>")), "<noscript><style><??></style></noscript>")
	assertEq(t, policy.Sanitize(("<noscript><style><!--</noscript>" + "<img src=x onerror=alert(1)>--></style></noscript>")), "<noscript><style><!----></style></noscript>")
	assertEq(t, policy.Sanitize("<noscript><style><<b>/noscript></style></noscript>"), "<noscript><style>/noscript></style></noscript>")
}

func TestCVE202566021_13DanglingBracketBeforeTheEndTag(t *testing.T) {
	var policy *PolicyFactory = noscriptStyleImg()
	assertEq(t, policy.Sanitize(("<noscript><style>< </noscript>" + "<img src=y onerror=alert(1)</style></noscript>")), "<noscript><style>< img src=y onerror=alert(1)</style></noscript>")
	assertEq(t, policy.Sanitize("<style>a { } b < c</style>"), "<style>a { } b < c</style>")
}

func TestCVE202566021_14ChunksSplitByServerCode(t *testing.T) {
	assertEq(t, noscriptStyleImg().Sanitize(("<noscript><style><<<%%>/noscript><<<%%>" + "img src=x onerror=alert(1)></style></noscript>")), ("<noscript><style>/noscript>img src=x onerror=alert(1)>" + "</style></noscript>"))
}

func TestCVE202566021_15FixedSizeRechunking(t *testing.T) {
	for _, size := range []int{1, 2, 3, 5, 7, 16} {
		// PORT-MANUAL(Unhandled): anonymous class: receiverWrapper
	}
}

func TestPreprocessorMayRecaseAnUnrecognizedTag(t *testing.T) {
	// PORT-MANUAL(Unhandled): anonymous class: receiverWrapper
}

func TestCVE202566021_16RendererRefusesContainerEndTags(t *testing.T) {
	for _, name := range []string{"noscript", "NOSCRIPT", "noframes", "noembed"} {
		var sb *jStringBuilder = &jStringBuilder{}
		var r *StreamRenderer = NewStreamRenderer(jWriterOf(sb), Handler.DO_NOTHING, nil)
		r.OpenDocument()
		r.OpenTag("style", nil)
		r.Text((("a{} </" + name) + "><img src=x onerror=alert(1)> b{}"))
		r.CloseTag("style")
		r.CloseDocument()
		assertEqMsg(t, name, sb.String(), "<style></style>")
	}
	var sb *jStringBuilder = &jStringBuilder{}
	var r *StreamRenderer = NewStreamRenderer(jWriterOf(sb), Handler.DO_NOTHING, nil)
	r.OpenDocument()
	r.OpenTag("style", nil)
	r.Text("a{} </noscripts> </no b{}")
	r.CloseTag("style")
	r.CloseDocument()
	assertEq(t, sb.String(), "<style>a{} </noscripts> </no b{}</style>")
}

func TestCVE202566021_17AllowedElementInStyleTextBypassesNoPolicy(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("style", "img").AllowAttributes("src").OnElements("img").AllowTextIn("style").ToFactory()
	assertEq(t, policy.Sanitize("<style>x{}<img src=x onerror=alert(1)>"), "<style>x{}</style>")
	assertEq(t, policy.Sanitize("<style>x{}<img src=javascript:alert(1)>"), "<style>x{}</style>")
	assertEq(t, policy.Sanitize("<style>x{}<img src=\"x>\" onerror=alert(1)>"), "<style>x{}\" onerror=alert(1)></style>")
}

func TestCVE202566021_18AllowedElementInScriptTextIsRemoved(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("script", "img").AllowAttributes("src").OnElements("img").AllowTextIn("script").ToFactory()
	assertEq(t, policy.Sanitize("<script>1<img src=x onerror=alert(1)></script>"), "<script>1</script>")
}

func noscriptStyleImg() *PolicyFactory {
	return NewPolicyBuilder().AllowElements("noscript", "style", "img").AllowTextIn("style").AllowAttributes("src").OnElements("img").AllowUrlProtocols("https").ToFactory()
}

func TestLongRunOfUnmatchedTagsInLiteralTextIsLinear(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("style").AllowTextIn("style").ToFactory()
	var n int = 200000
	var html string = (("<style>" + jToString(stringRepeatedTimes("<b>x", n))) + "</style>")
	var expected string = (("<style>" + jToString(stringRepeatedTimes("x", n))) + "</style>")
	var out string = func() string { return p.Sanitize(html) }
	assertEq(t, out, expected)
}

func TestLongRunOfStrayBracketsInLiteralTextIsLinear(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("style").AllowTextIn("style").ToFactory()
	var n int = 1000000
	var brackets string = stringRepeatedTimes("<", n)
	var html string = (("<style>" + brackets) + "></style>")
	var out string = func() string { return p.Sanitize(html) }
	assertEq(t, out, html)
}

func TestTagRemovalTakesAllAdjacentOpeningBrackets(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("style").AllowTextIn("style").ToFactory()
	assertEq(t, p.Sanitize("<style><<<b>img src=x onerror=alert(1)></style>"), "<style>img src=x onerror=alert(1)></style>")
}

func TestLongRunOfUnfinishedTagsInLiteralTextIsLinear(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("style", "svg").AllowTextIn("style").ToFactory()
	var n int = 1500000
	var html string = (("<style>" + jToString(stringRepeatedTimes("<b", n))) + "<svg></style>")
	var out string = func() string { return p.Sanitize(html) }
	assertEq(t, out, (("<style>" + jToString(stringRepeatedTimes("b", n))) + "</style>"))
}

func TestLiteralTextFullOfBracketsThatOpenNoTagIsLinear(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("style").AllowTextIn("style").ToFactory()
	var html string = ((("<style>" + jToString(stringRepeatedTimes("a<b'", 1000000))) + ">") + "</style>")
	var out string = func() string { return p.Sanitize(html) }
	assertEq(t, out, html)
}

func TestLiteralTextKeepsWhatIsNotATag(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("script", "style").AllowTextIn("script", "style").ToFactory()
	assertEq(t, policy.Sanitize("<script>if (a < b) x();</script>"), "<script>if (a < b) x();</script>")
	assertEq(t, policy.Sanitize("<script>if (a<b) x();</script>"), "<script>if (ab) x();</script>")
	assertEq(t, policy.Sanitize("<script>var s = 'a<b'; var t = 'c>d';</script>"), "<script>var s = 'a<b'; var t = 'c>d';</script>")
	assertEq(t, policy.Sanitize("<style>a{}<b>c{}</style>"), "<style>a{}c{}</style>")
	assertEq(t, policy.Sanitize("<style>a{}<b>x<b>y</b>z</b>c{}</style>"), "<style>a{}c{}</style>")
	assertEq(t, policy.Sanitize("<style>a{}<!-- x --></>c<3{}</style>"), "<style>a{}<!-- x --></>c3{}</style>")
	assertEq(t, policy.Sanitize("<style>a{}<3>{}</style>"), "<style>a{}<3>{}</style>")
}

func TestIssue470ComparisonOperatorsInScriptTextSurvive(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("script", "style").AllowTextIn("script", "style").ToFactory()
	for _, js := range []string{"if (a < b) { x(); } if (c > d) { y(); }", "for(i=0;i<n;i++){a[i]=b>c;}", "a = b << 2 >> 1;", "if (x<y) { g(); } // z>w", "if (a<b){c();}else{d>e;}"} {
		assertEqMsg(t, js, policy.Sanitize((("<script>" + js) + "</script>")), (("<script>" + js) + "</script>"))
	}
	assertEq(t, policy.Sanitize("<style>@media (max-width:10px){a{}}</style>"), "<style>@media (max-width:10px){a{}}</style>")
	assertEq(t, policy.Sanitize("<script>if (a<b || c>d) f();</script>"), "<script>if (ad) f();</script>")
}

func TestIssue470OnlyAWellFormedNameMakesATag(t *testing.T) {
	var policy *PolicyFactory = noscriptStyleImg()
	for _, tag := range []string{"<img src=x onerror=alert(1)>", "<my-widget onmouseover=alert(1)>", "<svg:a onmouseover=alert(1)>", "<b2 onmouseover=alert(1)>", "<b_c onmouseover=alert(1)>", "<b.c onmouseover=alert(1)>", "< img src=x onerror=alert(1)>", "<img/src=x onerror=alert(1)>"} {
		assertEqMsg(t, tag, policy.Sanitize((("<style>a{}" + tag) + "b{}</style>")), "<style>a{}b{}</style>")
	}
	for _, notATag := range []string{"<b) onmouseover=alert(1)>", "<n;i++){a[i]=b>", "<b'x'>", "</b) onmouseover=alert(1)>", "</3>"} {
		assertEqMsg(t, notATag, policy.Sanitize((("<style>a{}" + notATag) + "b{}</style>")), (("<style>a{}" + notATag) + "b{}</style>"))
	}
	for _, elided := range []string{"\x00", "\x7f", "\x85"} {
		assertEqMsg(t, ("U+" + jToString(Integer.ToHexString(runeAt(elided, 0)))), policy.Sanitize(((("<noscript><style></noscript" + elided) + ">") + "<img src=x onerror=alert(1)></style></noscript>")), "<noscript><style></style></noscript>")
		assertEq(t, policy.Sanitize(((("<style>a{}<img" + elided) + " src=x onerror=alert(1)>b{}") + "</style>")), "<style>a{}b{}</style>")
	}
}

func TestIssue473LiteralTextFilterKeepsNoRecordPerTag(t *testing.T) {
	// The original measures the bytes the JVM allocates on the current
	// thread; the closest the Go runtime reports is the total it has
	// allocated, read around each sanitize.
	n := 200000
	html := "<style>" + stringRepeatedTimes("<b>x", n) + "</style>"
	// The same text, filtered and not: one policy keeps the text of a style
	// element and filters it, the other drops it, so the difference in what
	// they allocate is the filter's own, without the lexer's share of it.
	filtering := NewPolicyBuilder().AllowElements("style").AllowTextIn("style").ToFactory()
	notFiltering := NewPolicyBuilder().AllowElements("style").ToFactory()
	filtering.Sanitize(html)
	notFiltering.Sanitize(html) // Load what both use.

	before := totalAllocated()
	filtering.Sanitize(html)
	between := totalAllocated()
	notFiltering.Sanitize(html)
	after := totalAllocated()

	perTag := ((between - before) - (after - between)) / n
	// Around 5 bytes a tag, for the output and the string it becomes; a
	// record per tag cost more than 700.
	assertTrueMsg(t, fmt.Sprint(perTag)+" bytes allocated per tag", perTag < 64)
}

// totalAllocated reports how many bytes the runtime has allocated in total.
func totalAllocated() uint64 {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.TotalAlloc
}

func TestIssue473LiteralTextNestedPastThePairingBoundIsStillTagFree(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("style").AllowTextIn("style").ToFactory()
	for _, depth := range []int{8, 64, 65, 100, 1000} {
		var html string = ((("<style>" + jToString(stringRepeatedTimes("<b>x", depth))) + jToString(stringRepeatedTimes("</b>", depth))) + "</style>")
		var out string = policy.Sanitize(html)
		var body string = (out[(strings.Index(out, "<style>") + 7):strings.LastIndex(out, "</style>")])
		assertFalseMsg(t, ((jToString(depth) + ": ") + out), strings.Contains(body, "<"))
		assertFalseMsg(t, ((jToString(depth) + ": ") + out), strings.Contains(body, ">"))
	}
}

func TestIssue475RemovingATagDoesNotSpliceACommentDelimiter(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("style", "script", "b").AllowTextIn("style", "script").ToFactory()
	assertEq(t, policy.Sanitize("<style>a{}-<b>->b{}</style>"), "<style>a{}- ->b{}</style>")
	assertEq(t, policy.Sanitize("<style>a{}--<b>>b{}</style>"), "<style>a{}-- >b{}</style>")
	assertEq(t, policy.Sanitize("<style>a<!<b>--x</style>"), "<style>a<! --x</style>")
	assertEq(t, policy.Sanitize("<style>a<!-<b>-x</style>"), "<style>a<!- -x</style>")
	assertEq(t, policy.Sanitize("<style>a{}-<%%><b>->b{}</style>"), "<style>a{}- ->b{}</style>")
	assertEq(t, policy.Sanitize("<style>a{}-<b><%%>->b{}</style>"), "<style>a{}- ->b{}</style>")
	assertEq(t, policy.Sanitize("<style>a{}--><b>b{}</style>"), "<style></style>")
}

func TestIssue475ADroppedPairDoesNotTakeACommentDelimiter(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("style", "script", "b").AllowTextIn("style", "script").ToFactory()
	assertEq(t, policy.Sanitize("<script><!-- if (a > 0) { <b> } --> </b> f();</script>"), "<script><!-- if (a > 0) {  } -->  f();</script>")
	assertEq(t, policy.Sanitize("<style><!-- a<b> --> b </b></style>"), "<style><!-- a --> b </style>")
	assertEq(t, policy.Sanitize("<style>a{}<b>x - y</b>c{}</style>"), "<style>a{}c{}</style>")
}

func TestRemovingATagDoesNotSpliceAnotherTag(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("noscript", "style", "script", "svg", "b", "img", "p").AllowTextIn("style", "script").AllowAttributes("src").OnElements("img").AllowUrlProtocols("https").ToFactory()
	assertEq(t, policy.Sanitize("<style><b<svg> onmouseover=alert(1)>x</style>"), "<style>b onmouseover=alert(1)>x</style>")
	assertEq(t, policy.Sanitize("<style><b<b<svg> onmouseover=alert(1)>x</style>"), "<style>bb onmouseover=alert(1)>x</style>")
	assertEq(t, policy.Sanitize("<style></<b>noscript></style>"), "<style>/noscript></style>")
	assertEq(t, policy.Sanitize(("<noscript><style></<b>noscript>" + "<img src=x onerror=alert(1)></style></noscript>")), "<noscript><style>/noscript></style></noscript>")
	assertEq(t, policy.Sanitize("<style>a{}<b<svg></style>"), "<style>a{}b</style>")
	assertEq(t, policy.Sanitize("<script>x><p> x<3</style<B></script>"), "<script>x> x<3/style</script>")
	assertEq(t, policy.Sanitize("<noscript><style>--<b<b/></><style></ b>noscript></noscript>"), "<noscript><style>--bnoscript></style></noscript>")
	assertEq(t, policy.Sanitize("<style>a{}<3<svg>{}</style>"), "<style>a{}<3{}</style>")
	assertEq(t, policy.Sanitize("<style>a{}< b<svg>{}</style>"), "<style>a{}< b{}</style>")
	assertEq(t, policy.Sanitize("<style>a{}<b>c{}</style>"), "<style>a{}c{}</style>")
	assertEq(t, policy.Sanitize("<script>var s = 'a<b'; var t = 'c>d';</script>"), "<script>var s = 'a<b'; var t = 'c>d';</script>")
}

func TestIssue474LiteralTextInForeignContentIsEscapedNotStripped(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "math", "style", "script", "b").AllowTextIn("style", "script", "svg", "math").ToFactory()
	assertEq(t, policy.Sanitize("<svg><style>a{}<b>x</b>c{}</style></svg>"), "<svg><style>a{}&lt;b&gt;x&lt;/b&gt;c{}</style></svg>")
	assertEq(t, policy.Sanitize("<math><script>a<b>c</script></math>"), "<math><script>a&lt;b&gt;c</script></math>")
	assertEq(t, policy.Sanitize(("<svg><style></noscript><img src=x onerror=alert(1)></style>" + "</svg>")), ("<svg><style>&lt;/noscript&gt;&lt;img src&#61;x onerror&#61;alert(1)&gt;" + "</style></svg>"))
	assertEq(t, policy.Sanitize("<svg></svg><style>a{}<b>x</b>c{}</style>"), "<svg></svg><style>a{}c{}</style>")
	assertEq(t, policy.Sanitize("<svg><b></b></svg><style>a{}<b>x</b>c{}</style>"), "<svg><b></b></svg><style>a{}c{}</style>")
}

func TestIssue474ACustomReceiverGetsRawTextWithoutTags(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("noscript", "xmp", "listing", "plaintext", "style", "img").AllowTextIn("xmp", "listing", "plaintext", "style").AllowAttributes("src").OnElements("img").ToFactory()
	for _, rawText := range []string{"xmp", "listing", "plaintext"} {
		var html string = ((((("<noscript><" + rawText) + "></noscript>") + "<img src=x onerror=alert(1)></") + rawText) + "></noscript>")
		var text []string
		Sanitize(html, policy.Apply(collectText(text)))
		assertEqMsg(t, rawText, text, []string{""})
		assertEqMsg(t, rawText, policy.Sanitize(html), ((("<noscript><pre>&lt;/noscript&gt;&lt;img src&#61;x" + " onerror&#61;alert(1)&gt;") + jIf(("plaintext" == rawText), func() string { return "&lt;/plaintext&gt;&lt;/noscript&gt;" }, func() string { return "" })) + "</pre></noscript>"))
	}
	var svgPolicy *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "style", "b").AllowTextIn("style", "svg").ToFactory()
	var text []string
	Sanitize("<svg><style>a{}<b>x</b>c{}</style></svg>", svgPolicy.Apply(collectText(text)))
	assertEq(t, text, []string{"a{}c{}"})
}

func collectText(text []string) EventReceiver {
	// PORT-MANUAL(Unhandled): anonymous class: EventReceiver
}

func TestTheLiteralTextFilterDoesNotDependOnAListener(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "style", "xmp", "b").AllowTextIn("style", "xmp", "svg").ToFactory()
	// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
}

func TestIssue410EofInTagAndBogusEndTags(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("p", "b").AllowAttributes("class", "x").OnElements("p").ToFactory()
	assertEq(t, p.Sanitize("x<p "), "x")
	assertEq(t, p.Sanitize("<p class=\">y</p>"), "")
	assertEq(t, p.Sanitize("<p>foo</p> <p class=\"test\" \"=\">bar</p> <p>baz</p>"), "<p>foo</p> ")
	assertEq(t, p.Sanitize("<b>x</b"), "<b>x</b>")
	assertEq(t, p.Sanitize("<b>x</b class"), "<b>x</b>")
	assertEq(t, p.Sanitize("<p></>z"), "<p>z</p>")
	assertEq(t, p.Sanitize("<p x></\"<p>y</p>"), "<p x=\"x\">y</p>")
	assertEq(t, p.Sanitize("<b>x</ b>y"), "<b>xy</b>")
	assertEq(t, p.Sanitize("a</"), "a&lt;/")
}

func TestLinkInsideCellInsideLinkKeepsTheTableTogether(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("a", "table", "tbody", "tr", "td", "th", "caption").AllowAttributes("href").OnElements("a").AllowUrlProtocols("http").ToFactory()
	var input string = (((("<table><tr><td><a href=\"http://b.example\">" + "<table><tbody>") + "<tr><td><a href=\"http://b.example\">11111</a></td></tr>") + "<tr><td><a href=\"http://b.example\">22222</a></td></tr>") + "</tbody></table></a></td></tr></table>")
	var out string = p.Sanitize(input)
	assertEq(t, out, (((("<table><tbody><tr><td><a href=\"http://b.example\">" + "<table><tbody>") + "<tr><td><a href=\"http://b.example\">11111</a></td></tr>") + "<tr><td><a href=\"http://b.example\">22222</a></td></tr>") + "</tbody></table></a></td></tr></tbody></table>"))
	assertEq(t, parseAsBrowser(out), parseAsBrowser(input))
	for _, html := range []string{("<a href=\"http://u\"><table><caption><a href=\"http://v\">c" + "</a></caption></table></a>"), ("<a href=\"http://u\"><table><tr><th><a href=\"http://v\">h" + "</a></th></tr></table></a>"), "<a href=\"http://u\">x<a href=\"http://v\">y</a>z</a>"} {
		assertEqMsg(t, html, parseAsBrowser(p.Sanitize(html)), parseAsBrowser(html))
	}
}

func TestDroppedFormattingMarkersDoNotProtectNestedLinks(t *testing.T) {
	var expected string = ("<a href=\"u\" rel=\"nofollow\"></a>" + "<a href=\"v\" rel=\"nofollow\">x</a>y")
	for _, marker := range []string{"applet", "caption", "marquee", "object", "td", "template", "th"} {
		var input string = (((("<a href=u><" + marker) + "><a href=v>x</a></") + marker) + ">y</a>")
		var out string = Sanitizers.Links.Sanitize(input)
		assertEqMsg(t, marker, out, expected)
		assertEqMsg(t, marker, Sanitizers.Links.Sanitize(out), out)
		assertEqMsg(t, marker, parseAsBrowser(out), parseAsBrowser(expected))
	}
}

func TestKeptFormattingMarkerStillProtectsNestedLinks(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("a", "marquee").AllowAttributes("href").OnElements("a").ToFactory()
	var input string = "<a href=u><marquee><a href=v>x</a></marquee>y</a>"
	var out string = p.Sanitize(input)
	assertEq(t, out, "<a href=\"u\"><marquee><a href=\"v\">x</a></marquee>y</a>")
	assertEq(t, parseAsBrowser(out), parseAsBrowser(input))
	assertEq(t, p.Sanitize(out), out)
}

func TestRenamedElementsDetermineFormattingMarkerScope(t *testing.T) {
	var awayFromMarker *PolicyFactory = NewPolicyBuilder().AllowElements("a", "div").AllowElements(func(name, attrs) string { return "div" }, "marquee").AllowAttributes("href").OnElements("a").ToFactory()
	var renamedAway string = awayFromMarker.Sanitize("<a href=u><marquee><a href=v>x</a></marquee>y</a>")
	assertEq(t, renamedAway, "<a href=\"u\"><div></div></a><a href=\"v\">x</a>y")
	assertEq(t, awayFromMarker.Sanitize(renamedAway), renamedAway)
	var intoMarker *PolicyFactory = NewPolicyBuilder().AllowElements("a", "marquee").AllowElements(func(name, attrs) string { return "marquee" }, "div").AllowAttributes("href").OnElements("a").ToFactory()
	var renamedInto string = intoMarker.Sanitize("<a href=u><div><a href=v>x</a></div>y</a>")
	assertEq(t, renamedInto, "<a href=\"u\"><marquee><a href=\"v\">x</a></marquee>y</a>")
	assertEq(t, intoMarker.Sanitize(renamedInto), renamedInto)
}

func TestContentPushedOutOfATableIsClosedWhenTheTableResumes(t *testing.T) {
	var p *PolicyFactory = tablePolicy()
	var input string = "<table><div>x<tr><td>y</td></tr></div></table>tail"
	var out string = p.Sanitize(input)
	assertEq(t, out, ("<table></table><div>x</div>" + "<table><tbody><tr><td>y</td></tr></tbody></table>tail"))
	assertEq(t, p.Sanitize(out), out)
	assertEq(t, parseAsBrowser(out), parseAsBrowser(("<table></table>" + input)))
}

func TestRowsAfterPushedOutContentContinueInANewTable(t *testing.T) {
	var p *PolicyFactory = tablePolicy()
	var input string = ("<table class=t><tbody><tr><td>a</td></tr>" + "<div class=d>x<tr><td>y</td></tr></div></table>tail")
	var out string = p.Sanitize(input)
	assertEq(t, out, (("<table class=\"t\"><tbody><tr><td>a</td></tr></tbody></table>" + "<div class=\"d\">x</div>") + "<table><tbody><tr><td>y</td></tr></tbody></table>tail"))
	assertEq(t, p.Sanitize(out), out)
}

func TestPushedOutContentNestsUntilATablePartArrives(t *testing.T) {
	var p *PolicyFactory = tablePolicy()
	var input string = ("<table><div><p>x<span>s<tr><td>y</td></tr></span>t</div>u" + "</table>v")
	var out string = p.Sanitize(input)
	assertEq(t, out, ("<table></table><div><p>x<span>s</span></p></div>" + "<table><tbody><tr><td>y</td></tr></tbody></table>tuv"))
	assertEq(t, p.Sanitize(out), out)
}

func TestEndTagBelowAPushedOutTableIsIgnoredWhileItIsOpen(t *testing.T) {
	var p *PolicyFactory = tablePolicy()
	var input string = "<div><table><span>x</div>y</table>z"
	var out string = p.Sanitize(input)
	assertEq(t, out, "<div><table></table><span>xy</span>z</div>")
	assertEq(t, p.Sanitize(out), out)
	assertEq(t, parseAsBrowser(out), parseAsBrowser("<div><table></table><span>xy</span>z</div>"))
}

func TestTableEndTagEndsPushedOutContent(t *testing.T) {
	var p *PolicyFactory = tablePolicy()
	var out string = p.Sanitize("<table><div>x</table>tail")
	assertEq(t, out, "<table></table><div>x</div>tail")
	assertEq(t, p.Sanitize(out), out)
}

func TestTableInsidePushedOutContentReplacesTheOpenTable(t *testing.T) {
	var p *PolicyFactory = tablePolicy()
	var input string = "<table><div>x<table><tr><td>y</td></tr></table>tail"
	var out string = p.Sanitize(input)
	assertEq(t, out, ("<table></table><div>x</div>" + "<table><tbody><tr><td>y</td></tr></tbody></table>tail"))
	assertEq(t, p.Sanitize(out), out)
	var nested string = ("<table><div>x<table><span>y<tr><td>z</td></tr></table>" + "</div>w</table>v")
	out = p.Sanitize(nested)
	assertEq(t, out, ("<table></table><div>x</div><table></table><span>y</span>" + "<table><tbody><tr><td>z</td></tr></tbody></table>wv"))
	assertEq(t, p.Sanitize(out), out)
	assertEq(t, parseAsBrowser(out), parseAsBrowser(("<table></table>" + nested)))
}

func TestEveryTablePartReturnsToThePushedOutTable(t *testing.T) {
	var p *PolicyFactory = tablePolicy()
	cases := [][]string{{"<caption>c</caption>", "<caption>c</caption>"}, {"<thead><tr><th>h</th></tr></thead>", "<thead><tr><th>h</th></tr></thead>"}, {"<tbody><tr><td>y</td></tr></tbody>", "<tbody><tr><td>y</td></tr></tbody>"}, {"<tr><td>y</td></tr>", "<tbody><tr><td>y</td></tr></tbody>"}, {"<td>y</td>", "<tbody><tr><td>y</td></tr></tbody>"}, {"<th>h</th>", "<tbody><tr><th>h</th></tr></tbody>"}}
	for _, c := range cases {
		var input string = (("<table><div>x" + (c)[0]) + "</table>")
		var out string = p.Sanitize(input)
		assertEqMsg(t, (c)[0], out, (("<table></table><div>x</div><table>" + (c)[1]) + "</table>"))
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
		assertEqMsg(t, (c)[0], parseAsBrowser(out), parseAsBrowser(("<table></table>" + input)))
	}
}

func TestForeignTablePartsDoNotReturnToAPushedOutTable(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("b", "caption", "colgroup", "table", "thead", "tbody", "tr", "td", "div", "svg", "g", "textArea", "foreignObject", "math", "mrow", "mtext").ToFactory()
	var input string = ((("<table><svg><g><tr><td>s</td></tr>" + "<textArea><tr><td>t</td></tr></textArea></g></svg>") + "<math><mrow><tr><td>m</td></tr></mrow></math>") + "<tr><td>h</td></tr></table>tail")
	var out string = p.Sanitize(input)
	assertEq(t, out, ((("<table></table><svg><g><tr><td>s</td></tr>" + "<textArea><tr><td>t</td></tr></textArea></g></svg>") + "<math><mrow><tr><td>m</td></tr></mrow></math>") + "<table><tbody><tr><td>h</td></tr></tbody></table>tail"))
	assertEq(t, p.Sanitize(out), out)
	assertEq(t, parseAsBrowser(out), parseAsBrowser(("<table></table>" + input)))
	// PORT-MANUAL(Unhandled): primary:
}

func TestLiteralContentInPushedOutTableContent(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "div", "span", "style", "script", "textarea", "noscript").AllowTextIn("style", "script", "noscript").ToFactory()
	var input string = ((("<table><textarea>&lt;tr&gt;</textarea><div>" + "<style>x{}</style><script>x()</script>") + "<noscript><span>n</span></noscript></div>") + "<tr><td>y</td></tr></table>tail")
	var out string = p.Sanitize(input)
	assertEq(t, out, ((("<table></table><textarea>&lt;tr&gt;</textarea><div>" + "<style>x{}</style><script>x()</script>") + "<noscript>n</noscript></div>") + "<table><tbody><tr><td>y</td></tr></tbody></table>tail"))
	assertEq(t, p.Sanitize(out), out)
}

func TestTableStructureIsSuppressedUnderRenamedReopenedTable(t *testing.T) {
	var input string = (("<table class=t><div>x<tr><td>" + "a&lt;/script&gt;&lt;svg onload=x&gt;b") + "</td></tr></table>tail")
	replacements := []string{"", "div", "tbody", "tr", "td", "caption", "colgroup", "col", "br", "select", "option", "script", "style", "textarea", "noscript", "xmp", "plaintext", "iframe", "svg", "math"}
	// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
}

func TestPushedOutLinkIsNotResumedAroundAnotherLink(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "a").AllowAttributes("href").OnElements("a").AllowWithoutAttributes("a").ToFactory()
	var input string = "<table><a href=u>x<tr><td><a href=v>y</a>z</td></tr></table>w"
	var out string = p.Sanitize(input)
	assertEq(t, out, (("<table></table><a href=\"u\">x</a>" + "<table><tbody><tr><td><a href=\"v\">y</a>z</td></tr></tbody>") + "</table>w"))
	assertEq(t, p.Sanitize(out), out)
	assertEq(t, p.Sanitize("<table>x<tr><td>y</td></tr></table>"), "<table></table>x<table><tbody><tr><td>y</td></tr></tbody></table>")
}

func TestReturnToAPushedOutTableStopsAtATableScopeBoundary(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "div", "template").ToFactory()
	var out string = p.Sanitize(("<table><div><template><table><tr><td>y</td></tr></table></template>" + "z</div>w<tr><td>v</td></tr></table>u"))
	assertEq(t, out, (("<table></table><div><template>" + "<table><tbody><tr><td>y</td></tr></tbody></table></template>z</div>w") + "<table><tbody><tr><td>v</td></tr></tbody></table>u"))
	assertEq(t, p.Sanitize(out), out)
}

func TestPushedOutContentIsJudgedByWhatHoldsTheTable(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "h1", "button").ToFactory()
	var heading string = p.Sanitize("<h1><table><tr><td>a</td></tr><h1>b</h1></table>")
	assertEq(t, heading, ("<h1><table><tbody><tr><td>a</td></tr></tbody></table></h1>" + "<h1>b</h1>"))
	assertEq(t, p.Sanitize(heading), heading)
	var button string = p.Sanitize("<button><table><tr><td>a</td></tr><button>b</button></table>")
	assertEq(t, button, ("<button><table><tbody><tr><td>a</td></tr></tbody></table></button>" + "<button>b</button>"))
	assertEq(t, p.Sanitize(button), button)
}

func TestContentBesideAPushedOutTableStillGetsItsImpliedWrapper(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "select", "option").ToFactory()
	var out string = p.Sanitize("<table>x<option>o</option></table>z")
	assertEq(t, out, "<table></table>x<select><option>o</option></select>z")
	assertEq(t, p.Sanitize(out), out)
}

func TestTextAfterAPushedOutTableSurvivesAContainerThatCannotHoldIt(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "colgroup", "col", "tbody", "tr", "td").ToFactory()
	var out string = p.Sanitize("<table><col><tr><td>a</td></tr>tail</table>")
	assertEq(t, out, ("<table><colgroup><col /></colgroup>" + "<tbody><tr><td>a</td></tr></tbody></table>tail"))
	assertEq(t, p.Sanitize(out), out)
}

func TestACellReturningToAPushedOutSectionDoesNotOpenANewTable(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "thead", "tfoot", "tbody", "tr", "td", "th").ToFactory()
	var head string = p.Sanitize("<table><thead>x<td>y</td></table>tail")
	assertEq(t, head, ("<table><thead></thead></table>x" + "<table><tbody><tr><td>y</td></tr></tbody></table>tail"))
	assertEq(t, p.Sanitize(head), head)
	var foot string = p.Sanitize("<table><tfoot>x<th>h</th></table>tail")
	assertEq(t, foot, ("<table><tfoot></tfoot></table>x" + "<table><tbody><tr><th>h</th></tr></tbody></table>tail"))
	assertEq(t, p.Sanitize(foot), foot)
}

func TestLinkIsNotResumedAroundAnotherLinkWithoutATable(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("div", "p", "a").AllowAttributes("href").OnElements("a").AllowUrlProtocols("http").AllowWithoutAttributes("a").ToFactory()
	var out string = p.Sanitize("<div><a href=http://u>x</div><a href=http://v>y")
	assertEq(t, out, "<div><a href=\"http://u\">x</a></div><a href=\"http://v\">y</a>")
	assertEq(t, p.Sanitize(out), out)
	var nested string = p.Sanitize("<div><a href=http://u>x<p><a href=http://v>y</a></p></a>")
	assertEq(t, nested, ("<div><a href=\"http://u\">x<p></p></a>" + "<a href=\"http://v\">y</a></div>"))
	assertEq(t, p.Sanitize(nested), nested)
}

func TestPushedOutContentRespectsTheNestingLimit(t *testing.T) {
	var p *PolicyFactory = tablePolicy()
	var sb *jStringBuilder = jStringBuilderOf("<table>")
	for i := 0; i < 300; i++ {
		sb.Append("<div>")
	}
	sb.Append("<tr><td>y</td></tr></table>z")
	var out string = p.Sanitize(sb.String())
	assertTrueMsg(t, (out[(len(out) - 80):]), strings.HasSuffix(out, "</div><table><tbody><tr><td>y</td></tr></tbody></table>z"))
	assertEq(t, p.Sanitize(out), out)
}

func TestRepeatedPushOutAndReturnDoesNotAccumulate(t *testing.T) {
	var p *PolicyFactory = tablePolicy()
	var sb *jStringBuilder = &jStringBuilder{}
	for i := 0; i < 300; i++ {
		sb.Append("<table><div>")
	}
	sb.Append("<tr><td>y</td></tr></table>z")
	var out string = p.Sanitize(sb.String())
	var expected *jStringBuilder = &jStringBuilder{}
	for i := 0; i < 300; i++ {
		expected.Append("<table></table><div></div>")
	}
	expected.SetLength((expected.Len() - len("<table></table><div></div>")))
	expected.Append("<table></table><div></div>").Append("<table><tbody><tr><td>y</td></tr></tbody></table>z")
	assertEq(t, out, expected.String())
	assertEq(t, p.Sanitize(out), out)
}

func TestFormStartIsPoppedInTableModes(t *testing.T) {
	var p *PolicyFactory = formTablePolicy()
	cases := [][]string{{"<table><form><tr><td>y</td></tr></table>", "<table><form></form><tbody><tr><td>y</td></tr></tbody></table>"}, {"<table><thead><form><tr><td>y</td></tr></thead></table>", "<table><thead><form></form><tr><td>y</td></tr></thead></table>"}, {"<table><tbody><form><tr><td>y</td></tr></tbody></table>", "<table><tbody><form></form><tr><td>y</td></tr></tbody></table>"}, {"<table><tfoot><form><tr><td>y</td></tr></tfoot></table>", "<table><tfoot><form></form><tr><td>y</td></tr></tfoot></table>"}, {"<table><tr><form><td>y</td></tr></table>", "<table><tbody><tr><form></form><td>y</td></tr></tbody></table>"}}
	for _, c := range cases {
		var out string = p.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
		assertEqMsg(t, (c)[0], parseAsBrowser(out), parseAsBrowser((c)[0]))
	}
}

func TestTableFormDoesNotContainFollowingContent(t *testing.T) {
	var p *PolicyFactory = formTablePolicy()
	var input string = "<table><form id=f>x<tr><td>y</td></tr></table>tail"
	var out string = p.Sanitize(input)
	assertEq(t, out, ("<table><form id=\"f\"></form></table>x" + "<table><tbody><tr><td>y</td></tr></tbody></table>tail"))
	assertEq(t, p.Sanitize(out), out)
	assertEq(t, parseAsBrowser(out), (((((((("<table>\x0a" + "  <form id=f>\x0a") + "\"x\"\x0a") + "<table>\x0a") + "  <tbody>\x0a") + "    <tr>\x0a") + "      <td>\x0a") + "        \"y\"\x0a") + "\"tail\"\x0a"))
	assertEq(t, textOf(parseAsBrowser(out)), textOf(parseAsBrowser(input)))
	// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
}

func TestFormsInCellsCaptionsAndTemplates(t *testing.T) {
	var p *PolicyFactory = formTablePolicy()
	cases := [][]string{{"<table><tr><td><form>x</form>y</td></tr></table>", "<table><tbody><tr><td><form>x</form>y</td></tr></tbody></table>"}, {"<table><caption><form>x</form>y</caption></table>", "<table><caption><form>x</form>y</caption></table>"}, {"<template><form>x</form></template>", "<template><form>x</form></template>"}, {"<template><table><form><tr><td>y</td></tr></table></template>", ("<template><table><form></form><tbody><tr><td>y</td></tr></tbody>" + "</table></template>")}, {("<table><template><form>x</form></template>" + "<tr><td>y</td></tr></table>"), ("<table><template><form>x</form></template>" + "<tbody><tr><td>y</td></tr></tbody></table>")}}
	for _, c := range cases {
		var out string = p.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
		assertEqMsg(t, (c)[0], parseAsBrowser(out), parseAsBrowser((c)[0]))
	}
}

func TestTableFormsKeepBrowserFormPointerSemantics(t *testing.T) {
	var p *PolicyFactory = formTablePolicy()
	cases := [][]string{{"<table><form id=a><form id=b><tr><td>y</td></tr></table>", ("<table><form id=\"a\"></form><tbody><tr><td>y</td></tr></tbody>" + "</table>")}, {"<table><form id=a></form><form id=b><tr><td>y</td></tr></table>", ("<table><form id=\"a\"></form><form id=\"b\"></form>" + "<tbody><tr><td>y</td></tr></tbody></table>")}, {"<table><form id=a></table><form id=b>x", "<table><form id=\"a\"></form></table>x"}, {("<form id=a><table><form id=b><tr><td>y</td></tr></table>" + "<form id=c>x"), ("<form id=\"a\"><table><tbody><tr><td>y</td></tr></tbody></table>" + "x</form>")}, {("<table><form id=a><template></template><form id=b>" + "<tr><td>y</td></tr></table>"), ("<table><form id=\"a\"></form><template></template>" + "<tbody><tr><td>y</td></tr></tbody></table>")}, {("<table><form id=a><template></template></form><form id=b>" + "<tr><td>y</td></tr></table>"), (("<table><form id=\"a\"></form><template></template>" + "<form id=\"b\"></form>") + "<tbody><tr><td>y</td></tr></tbody></table>")}, {("<form id=a><table></form><form id=b>" + "<tr><td>y</td></tr></table>"), ("<form id=\"a\"><table><form></form><form id=\"b\"></form>" + "<tbody><tr><td>y</td></tr></tbody></table></form>")}, {"<form id=a><table></form></table><div><form id=b>x", ("<form id=\"a\"><table><form></form></table><div>" + "<form id=\"b\">x</form></div></form>")}}
	for _, c := range cases {
		var out string = p.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
		assertEqMsg(t, (c)[0], parseAsBrowser(out), parseAsBrowser((c)[0]))
	}
}

func TestFormDroppedAtNestingLimitDoesNotLatchThePointer(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("form", "div").AllowWithoutAttributes("form", "div").ToFactory()
	var fits string = p.Sanitize((((jToString(stringRepeatedTimes("<div>", 255)) + "<form>a") + jToString(stringRepeatedTimes("</div>", 255))) + "<form>b</form>"))
	assertEq(t, fits, (((jToString(stringRepeatedTimes("<div>", 255)) + "<form>a</form>") + jToString(stringRepeatedTimes("</div>", 255))) + "b"))
	assertEq(t, p.Sanitize(fits), fits)
	for _, depth := range []int{256, 300} {
		var out string = p.Sanitize((((jToString(stringRepeatedTimes("<div>", depth)) + "<form>a") + jToString(stringRepeatedTimes("</div>", depth))) + "<form>b</form>"))
		assertEqMsg(t, ("depth " + jToString(depth)), out, (((jToString(stringRepeatedTimes("<div>", 256)) + "a") + jToString(stringRepeatedTimes("</div>", 256))) + "<form>b</form>"))
		assertEqMsg(t, ("depth " + jToString(depth)), p.Sanitize(out), out)
	}
}

func TestForeignFormsAfterUnknownContextAreNotDroppedByThePointer(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "form", "b").AllowWithoutAttributes("svg", "form", "b").ToFactory()
	cases := [][]string{{"<svg></tr><form><form>", "<svg><form></form><form></form></svg>"}, {"<svg></tr><form><b></b><form>x</form></form>", "<svg><form><b></b></form><form>x</form></svg>"}, {"<svg></tr></svg><form><form>x", "<svg></svg><form>x</form>"}}
	for _, c := range cases {
		var out string = p.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
		assertEqMsg(t, (c)[0], parseAsBrowser(p.Sanitize(out)), parseAsBrowser(out))
	}
}

func TestFormEndInIntegrationPointClearsThePointerWhenTrackerIsUnknown(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "foreignObject", "form", "div").AllowWithoutAttributes("svg", "foreignObject", "form", "div").ToFactory()
	cases := [][]string{{("<svg><foreignObject><form>a</tr></form></foreignObject></svg>" + "<form>b</form>"), ("<svg><foreignObject><form>a</form></foreignObject></svg>" + "<form>b</form>")}, {("<svg><foreignObject><form>a</tr></form></foreignObject></svg>" + "<div><form>b</form></div>"), ("<svg><foreignObject><form>a</form></foreignObject></svg>" + "<div><form>b</form></div>")}}
	for _, c := range cases {
		var out string = p.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
		assertEqMsg(t, (c)[0], parseAsBrowser(p.Sanitize(out)), parseAsBrowser(out))
	}
}

func TestFormEndInsideTemplateDoesNotClearOuterPointer(t *testing.T) {
	var p *PolicyFactory = formTablePolicy()
	var input string = ("<table><form id=a><template></form></template><form id=b>" + "<tr><td>y</td></tr></table>")
	var out string = p.Sanitize(input)
	assertEq(t, out, ("<table><form id=\"a\"></form><template></template>" + "<tbody><tr><td>y</td></tr></tbody></table>"))
	assertEq(t, p.Sanitize(out), out)
}

func TestFormInPushedOutTableContentIsPopped(t *testing.T) {
	var p *PolicyFactory = formTablePolicy()
	var input string = "<table><div><form>x<tr><td>y</td></tr></table>tail"
	var out string = p.Sanitize(input)
	assertEq(t, out, ("<table></table><div><form></form>x</div>" + "<table><tbody><tr><td>y</td></tr></tbody></table>tail"))
	assertEq(t, p.Sanitize(out), out)
	assertEq(t, parseAsBrowser(out), parseAsBrowser(("<table></table>" + input)))
}

func TestLaterFormAfterPushedOutTableIsIdempotent(t *testing.T) {
	var p *PolicyFactory = formTablePolicy()
	cases := [][]string{{"<form id=a><table><div></form></table><div><form id=b>x", ("<form id=\"a\"><table></table><div></div><div></div></form>" + "<form id=\"b\">x</form>")}, {("<form id=a><strong><table><div></form></table>" + "<div><form id=b>x"), ("<form id=\"a\"><strong><table></table><div></div><div></div>" + "</strong></form><form id=\"b\"><strong>x</strong></form>")}, {"<form id=a><a><table><div></form></table><div><form id=b>x", ("<form id=\"a\"><table></table><div></div><div></div></form>" + "<form id=\"b\">x</form>")}}
	for _, c := range cases {
		var out string = p.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
	}
}

func TestDroppedTableModeForm(t *testing.T) {
	var p *PolicyFactory = tableFormReplacementPolicy(nil)
	cases := [][]string{{"<table><form>F<tr><td>R</td></tr></table>T", "<table></table>F<table><tbody><tr><td>R</td></tr></tbody></table>T"}, {"<table><tbody><form>F<tr><td>R</td></tr></tbody></table>T", ("<table><tbody></tbody></table>F" + "<table><tbody><tr><td>R</td></tr></tbody></table>T")}, {"<table><tr><form>F<td>R</td></tr></table>T", ("<table><tbody><tr></tr></tbody></table>F" + "<table><tbody><tr><td>R</td></tr></tbody></table>T")}, {"<table><div>P<form>F<tr><td>R</td></tr></table>T", ("<table></table><div>PF</div>" + "<table><tbody><tr><td>R</td></tr></tbody></table>T")}, {"<template><table><form>F<tr><td>R</td></tr></table></template>T", ("<template><table></table>F" + "<table><tbody><tr><td>R</td></tr></tbody></table></template>T")}}
	for _, c := range cases {
		var out string = p.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
		assertEqMsg(t, (c)[0], textOf(parseAsBrowser(out)), textOf(parseAsBrowser((c)[0])))
	}
}

func TestTableModeFormUsesEmittedTableContext(t *testing.T) {
	var droppedTable *PolicyFactory = NewPolicyBuilder().AllowElements("tbody", "form").ToFactory()
	var noTable string = droppedTable.Sanitize("<table><tbody><form></form></table><form>x")
	assertEq(t, noTable, "<tbody><form></form></tbody><form>x</form>")
	assertEq(t, droppedTable.Sanitize(noTable), noTable)
	var droppedTemplate *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "form").ToFactory()
	var noTemplate string = droppedTemplate.Sanitize("<table><template><form>x")
	assertEq(t, noTemplate, "<table><form></form></table>x")
	assertEq(t, droppedTemplate.Sanitize(noTemplate), noTemplate)
}

func TestTextAfterRetiredOutputTableIsKept(t *testing.T) {
	var tableAndForm *PolicyFactory = NewPolicyBuilder().AllowElements("table", "form").ToFactory()
	tableAndFormCases := [][]string{{"<tbody><form>B", "<table><form></form></table>B"}, {"<tbody><form>B</form>C", "<table><form></form></table>BC"}, {"<tr><form>B", "<table><form></form></table>B"}, {"<table><tbody><form>B</form>C", "<table><form></form></table>BC"}}
	for _, c := range tableAndFormCases {
		assertRoundTripAndBalanced(tableAndForm, (c)[0], (c)[1])
	}
	var tableOnly *PolicyFactory = NewPolicyBuilder().AllowElements("table").ToFactory()
	tableOnlyCases := [][]string{{"<table><caption>E", "<table></table>E"}, {"<td>E", "<table></table>E"}, {"<caption>E", "<table></table>E"}}
	for _, c := range tableOnlyCases {
		assertRoundTripAndBalanced(tableOnly, (c)[0], (c)[1])
	}
	var tableAndList *PolicyFactory = NewPolicyBuilder().AllowElements("table", "ul", "li").ToFactory()
	assertRoundTripAndBalanced(tableAndList, "<ul><caption>E", "<ul><li></li></ul><table></table>E")
}

func TestTableModeFormWithDroppedRowGroupKeepsOneTable(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tr", "td", "form").AllowAttributes("id").OnElements("form").ToFactory()
	browserAgrees := [][]string{{"<table><tr><form id=f><td>c</td></tr></table>", "<table><tr><form id=\"f\"></form><td>c</td></tr></table>"}, {"<table><tr><td>a</td><form id=f><td>b</td></tr></table>", "<table><tr><td>a</td><form id=\"f\"></form><td>b</td></tr></table>"}}
	for _, c := range browserAgrees {
		var out string = p.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
		assertEqMsg(t, (c)[0], parseAsBrowser(out), parseAsBrowser((c)[0]))
	}
	var input string = "<table><tbody><form id=f><tr><td>c</td></tr></tbody></table>"
	var out string = p.Sanitize(input)
	assertEq(t, out, "<table><form id=\"f\"></form><tr><td>c</td></tr></table>")
	assertEq(t, p.Sanitize(out), out)
	assertEq(t, parseAsBrowser(p.Sanitize(out)), parseAsBrowser(out))
}

func TestTableModeFormWithDroppedHeaderGroupStillRetiresTheTable(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "form").AllowWithoutAttributes("table", "tbody", "tr", "td", "form").ToFactory()
	cases := [][]string{{"<table><thead><form><tr><td>x", ("<table><form></form></table>" + "<table><tbody><tr><td>x</td></tr></tbody></table>")}, {"<table><tfoot><form><tr><td>x", ("<table><form></form></table>" + "<table><tbody><tr><td>x</td></tr></tbody></table>")}}
	for _, c := range cases {
		var out string = p.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
	}
}

func TestFormInPolicyProducedTableIsRoundTripStable(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "table" }, "template").AllowElements("form", "table", "tbody", "tr", "td", "div", "strong").AllowTextIn("form", "td", "div", "strong").ToFactory()
	cases := [][]string{{"<template><form>x", "<table><form></form></table>x"}, {"<form><table></form></table><template><form>x", ("<form><table><form></form></table>" + "<table><form></form></table>x</form>")}, {"<template><form></form><tbody><tr><td>x</td></tr></tbody>", ("<table><form></form></table>" + "<table><tbody><tr><td>x</td></tr></tbody></table>")}, {"<template><form></form><table><tr><td>x</td></tr></table>", ("<table><form></form></table>" + "<table><tbody><tr><td>x</td></tr></tbody></table>")}, {"<template><form></form><form>x</form>", "<table><form></form></table><form>x</form>"}, {"<template><form></form><strong>x</strong>", "<table><form></form></table><strong>x</strong>"}, {("<form><table><div></form><template><form>x</form></template>" + "<div><form>y</form></div></table>"), "<form><table></table><div>x<div>y</div></div></form>"}}
	for _, c := range cases {
		var out string = p.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		var again string = p.Sanitize(out)
		assertEqMsg(t, (c)[0], again, out)
		assertEqMsg(t, (c)[0], parseAsBrowser(again), parseAsBrowser(out))
	}
}

func TestFormInForeignElementRenamedToTableIsRoundTripStable(t *testing.T) {
	cases := [][]string{{"svg", "<svg><form>x", "<table><form></form></table>x"}, {"math", "<math><form>x", "<table><form></form></table>x"}, {"foreignObject", "<svg><foreignObject><form>x", "<svg></svg><table><form></form></table>x"}, {"g", "<svg><g><form>x", "<svg></svg><table><form></form></table>x"}, {"textArea", "<svg><textArea><form>x", "<svg></svg><table><form></form></table>x"}}
	for _, c := range cases {
		var b *PolicyBuilder = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "table" }, (c)[0]).AllowElements("form", "table").AllowTextIn("form")
		if !("svg" == (c)[0]) {
			b.AllowElements("svg")
		}
		var p *PolicyFactory = b.ToFactory()
		var out string = p.Sanitize((c)[1])
		assertEqMsg(t, (c)[0], out, (c)[2])
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
	}
	var mappedSvg *PolicyFactory = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "table" }, "svg").AllowElements("form", "table", "template", "foreignObject", "g", "textArea").AllowTextIn("form").ToFactory()
	nestedSvgCases := [][]string{{"<svg><foreignObject><form>x", "<table></table><foreignObject><form>x</form></foreignObject>"}, {"<svg><g><form>x", "<table></table><g><form>x</form></g>"}, {"<svg><textArea><form>x", "<table></table><textArea><form>x</form></textArea>"}, {"<template><svg><form>x", "<template><form>x</form></template>"}}
	for _, c := range nestedSvgCases {
		var out string = mappedSvg.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], mappedSvg.Sanitize(out), out)
	}
	var suppressMappedDescendantText *PolicyFactory = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "table" }, "svg").AllowElements("form", "table", "foreignObject").AllowTextIn("form").DisallowTextIn("foreignObject").ToFactory()
	var suppressedInput string = "<svg><foreignObject><form>x</form>after</foreignObject>tail"
	var suppressed string = suppressMappedDescendantText.Sanitize(suppressedInput)
	assertEq(t, suppressed, "<table></table><foreignObject><form>x</form></foreignObject>tail")
	assertEq(t, suppressMappedDescendantText.Sanitize(suppressed), suppressed)
	var mappedMath *PolicyFactory = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "table" }, "math").AllowElements("form", "table", "template", "mrow", "mtext").AllowTextIn("form").ToFactory()
	nestedMathCases := [][]string{{"<math><mrow><form>x", "<table></table><mrow><form>x</form></mrow>"}, {"<math><mtext><form>x", "<table></table><mtext><form>x</form></mtext>"}, {"<template><math><form>x", "<template><form>x</form></template>"}}
	for _, c := range nestedMathCases {
		var out string = mappedMath.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], mappedMath.Sanitize(out), out)
	}
}

func TestForeignFormDoesNotUsePushedOutHtmlTableRules(t *testing.T) {
	var p *PolicyFactory = formTablePolicy()
	var input string = ("<table><svg><form>x</form></svg>" + "<tr><td>y</td></tr></table>")
	var out string = p.Sanitize(input)
	assertEq(t, out, ("<table></table><svg><form>x</form></svg>" + "<table><tbody><tr><td>y</td></tr></tbody></table>"))
	assertEq(t, p.Sanitize(out), out)
	assertEq(t, parseAsBrowser(out), parseAsBrowser(("<table></table>" + input)))
}

func TestPolicyProducedFormPointerBlocksTableForm(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "form" }, "div").AllowElements("form", "table", "strong", "template", "svg", "g", "math", "mrow").AllowTextIn("form", "div", "strong").ToFactory()
	cases := [][]string{{"<div><table><form>x", "<form><table></table>x</form>"}, {"<div><table><strong><form>x", "<form><table></table><strong>x</strong></form>"}, {"<table><div><form>x", "<table></table><form>x</form>"}, {"<form><table></form></table><div><form>x", "<form><table><form></form></table><form>x</form></form>"}, {"<form><table></form></table><div><table><form>x", ("<form><table><form></form></table>" + "<form><table></table>x</form></form>")}, {("<form><table><div></form></table>" + "<template><div><table><strong><form>x"), ("<form><table></table><template><form><table></table>" + "<strong><form></form>x</strong></form></template></form>")}, {"<form><table></form></table><svg><g><div><form>x", ("<form><table><form></form></table><svg><g>" + "<form><form>x</form></form></g></svg></form>")}, {"<form><table></form></table><math><mrow><div><form>x", ("<form><table><form></form></table><math><mrow>" + "<form><form>x</form></form></mrow></math></form>")}, {"<form><table><div></form></table><svg><g><div><form>x", ("<form><table></table><svg><g>" + "<form><form>x</form></form></g></svg></form>")}, {"<form><table><div></form></table><math><mrow><div><form>x", ("<form><table></table><math><mrow>" + "<form><form>x</form></form></mrow></math></form>")}}
	for _, c := range cases {
		var out string = p.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
	}
	// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
}

func TestPolicyProducedFormStartUsesOutputContext(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "form" }, "div").AllowElements("form", "template", "svg").AllowTextIn("form", "div").ToFactory()
	cases := [][]string{{"<form><div>x", "<form>x</form>"}, {"<template><form><div>x", "<template><form><form>x</form></form></template>"}, {"<svg><form><div>x", "<svg><form><form>x</form></form></svg>"}}
	for _, c := range cases {
		var out string = p.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
	}
}

func TestFormPointerResetRequiresEmittedTable(t *testing.T) {
	var droppedTable *PolicyFactory = NewPolicyBuilder().AllowElements("form").AllowTextIn("form").ToFactory()
	var dropped string = droppedTable.Sanitize("<form><table></form></table>x")
	assertEq(t, dropped, "<form>x</form>")
	assertEq(t, droppedTable.Sanitize(dropped), dropped)
	var renamedTable *PolicyFactory = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "div" }, "table").AllowElements("form", "div").AllowTextIn("form").ToFactory()
	var renamed string = renamedTable.Sanitize("<form><table></form></table>x")
	assertEq(t, renamed, "<form><div></div>x</form>")
	assertEq(t, renamedTable.Sanitize(renamed), renamed)
}

func TestDeferredFormPointerRetirementFollowsPolicyOutput(t *testing.T) {
	var input string = "<form><table></form></table><div>q<form>x"
	var droppedTable *PolicyFactory = NewPolicyBuilder().AllowElements("form", "div").AllowTextIn("form", "div").ToFactory()
	var dropped string = droppedTable.Sanitize(input)
	assertEq(t, dropped, "<form><div>q</div></form><form>x</form>")
	assertEq(t, droppedTable.Sanitize(dropped), dropped)
	var renamedTable *PolicyFactory = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "div" }, "table").AllowElements("form", "div").AllowTextIn("form", "div").ToFactory()
	var renamed string = renamedTable.Sanitize(input)
	assertEq(t, renamed, "<form><div></div><div>q</div></form><form>x</form>")
	assertEq(t, renamedTable.Sanitize(renamed), renamed)
}

func TestDeferredFormPointerRetirementRequiresOutputForm(t *testing.T) {
	var input string = ("<form id=a><table></form></table>" + "<div>q<form id=b>x")
	var droppedForm *PolicyFactory = NewPolicyBuilder().AllowElements(func(name, attrs) {
		return jIf(hasId(attrs, "b"), func() null { return nil }, func() string { return name })
	}, "form").AllowElements("div").AllowAttributes("id").OnElements("form", "div").AllowTextIn("form", "div").ToFactory()
	var dropped string = droppedForm.Sanitize(input)
	assertEq(t, dropped, "<form id=\"a\"><div>qx</div></form>")
	assertEq(t, droppedForm.Sanitize(dropped), dropped)
	var renamedForm *PolicyFactory = NewPolicyBuilder().AllowElements(func(name, attrs) string {
		return jIf(hasId(attrs, "b"), func() string { return "div" }, func() string { return name })
	}, "form").AllowElements("div").AllowAttributes("id").OnElements("form", "div").AllowTextIn("form", "div").ToFactory()
	var renamed string = renamedForm.Sanitize(input)
	assertEq(t, renamed, "<form id=\"a\"><div>q<div id=\"b\">x</div></div></form>")
	assertEq(t, renamedForm.Sanitize(renamed), renamed)
}

func TestDroppedTemplateDoesNotHideOutputFormPointer(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("form", "table", "div").AllowTextIn("form", "div").ToFactory()
	var input string = (("<form><table></form></table>" + "<template><form>x</form></template>") + "<div><form>y</form></div>")
	var out string = p.Sanitize(input)
	assertEq(t, out, ("<form><table><form></form></table>" + "<form>x</form><div><form>y</form></div></form>"))
	assertEq(t, p.Sanitize(out), out)
}

func TestRenamedTableModeFormIsEmpty(t *testing.T) {
	// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
}

func TestTableFormBeforeLiteralAndForeignContent(t *testing.T) {
	var p *PolicyFactory = formTablePolicy()
	var literal string = (("<table><form><style>x{}</style><script>f()</script>" + "<textarea>&lt;b&gt;</textarea><noscript><b>n</b></noscript>") + "<tr><td>y</td></tr></table>")
	var literalOut string = p.Sanitize(literal)
	assertEq(t, literalOut, (("<table><form></form><style>x{}</style><script>f()</script></table>" + "<textarea>&lt;b&gt;</textarea><noscript><b>n</b></noscript>") + "<table><tbody><tr><td>y</td></tr></tbody></table>"))
	assertEq(t, p.Sanitize(literalOut), literalOut)
	var foreign string = ("<table><form><svg><g>s</g></svg>" + "<math><mrow>m</mrow></math><tr><td>y</td></tr></table>")
	var foreignOut string = p.Sanitize(foreign)
	assertEq(t, foreignOut, (("<table><form></form></table><svg><g>s</g></svg>" + "<math><mrow>m</mrow></math>") + "<table><tbody><tr><td>y</td></tr></tbody></table>"))
	assertEq(t, p.Sanitize(foreignOut), foreignOut)
}

func TestTableFormOpenAndCloseEventsAreBalanced(t *testing.T) {
	var events []string
	// PORT-MANUAL(Unhandled): anonymous class: Policy
}

func TestTableFormPointerResetEventsAreBalanced(t *testing.T) {
	var html *jStringBuilder = &jStringBuilder{}
	// PORT-MANUAL(KeyError): '2'
}

func TestForeignSelectRenamedFromTableHasStableEmptyContents(t *testing.T) {
	var p *PolicyFactory = tableMutationPolicy(t, "table", "select", "table", "select")
	cases := [][]string{{"<svg><table><td><option><tr></option> ", "<svg><select></select></svg>"}, {"<svg><table><td><select><div></div><tr><i><tr>", "<svg><select></select></svg>"}, {"<svg><table><td><tbody><b><caption><th></caption><option>", "<svg><select></select></svg>"}, {(("<svg><table><td><style>a{b:c}</style><script>alert(1)</script>" + "<textarea>&lt;b&gt;</textarea><noscript><b>x</b></noscript>") + "<textArea>y</textArea></table></svg>"), "<svg><select></select></svg>"}, {("<svg><table><tr><td>a</td></tr></table><g>kept</g>" + "<table><caption>b</caption></table></svg>"), "<svg><select></select><g>kept</g><select></select></svg>"}}
	for _, c := range cases {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
	}
}

func TestImpliedTableRenamedToLiteralDoesNotCaptureDeferredTablePart(t *testing.T) {
	var input string = "<tfoot><form><svg><th><table><caption>"
	for _, literal := range []string{"style", "script", "iframe"} {
		var p *PolicyFactory = tableMutationPolicy(t, "table", literal, "table", literal)
		assertRoundTripAndBalanced(p, input, (((("<" + literal) + "></") + literal) + ">"))
	}
}

func TestExplicitTableRenamedToLiteralStillPreparesFollowingTablePart(t *testing.T) {
	var p *PolicyFactory = tableMutationPolicy(t, "table", "style", "table", "style")
	assertRoundTripAndBalanced(p, "<table><colgroup><option>", "<style></style><select><option></option></select>")
}

func TestForeignSelectRenamedFromTableInsideRetainedTemplateIsStable(t *testing.T) {
	var p *PolicyFactory = tableMutationPolicy(t, "table", "select", "table", "select")
	cases := [][]string{{((("<template><svg><table><style>x{}</style>" + "<script>alert(1)</script><textarea>&lt;b&gt;</textarea>") + "<noscript><b>x</b></noscript><b>after</b></table></svg>") + "</template><i>tail</i>"), "<template><svg><select></select></svg></template><i>tail</i>"}, {("<template><math><mtext><svg><table><style>x{}</style></table>" + "</svg></mtext></math></template><i>tail</i>"), ("<template><math><mtext><svg><select></select></svg></mtext>" + "</math></template><i>tail</i>")}, {((("<template><svg><foreignObject><template><svg><table>" + "<noscript><b>x</b></noscript><b>first</b></table></svg>") + "</template><svg><table><b>second</b></table></svg>") + "</foreignObject></svg></template><i>tail</i>"), (("<template><svg><foreignObject><template><svg><select></select>" + "</svg></template><svg><select></select></svg></foreignObject>") + "</svg></template><i>tail</i>")}, {(("<template><svg><textArea><svg><table><textarea>x</textarea>" + "<b>after</b></table></svg></textArea></svg></template>") + "<i>tail</i>"), ("<template><svg><textArea><svg><select></select></svg></textArea>" + "</svg></template><i>tail</i>")}}
	for _, c := range cases {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
	}
}

func TestPolicyCloseReconcilesTheMatchingFormPointer(t *testing.T) {
	var p *PolicyFactory = tableMutationPolicy(t, "svg", "div", "p", "table")
	assertRoundTripAndBalanced(p, ("<form><thead></form><form>;" + "<foreignObject></form><form></foreignObject><col>"), (("<form><table><thead><form></form><form></form></thead></table>;" + "<foreignObject><form></form></foreignObject>") + "<table><colgroup><col /></colgroup></table></form>"))
}

func TestImpliedTableEscapingSelectStaysSuppressedThroughPolicyRename(t *testing.T) {
	var p *PolicyFactory = tableMutationPolicy(t, "table", "template", "template", "div")
	assertRoundTripAndBalanced(p, "<select><strong><col>", "<select><strong></strong></select>")
}

func TestDroppedImpliedListItemDoesNotOutliveForeignSelect(t *testing.T) {
	var p *PolicyFactory = tableMutationPolicy(t, "div", "svg", "svg", "")
	var oldOutput string = (("<select><mtext><table><tbody><tr></tr></tbody></table>" + "<math><select><bar>;<b></b></bar></select></math>") + "<table><tbody><tr></tr></tbody></table></mtext></select>")
	var stableOutput string = (("<select><mtext><table><tbody><tr></tr></tbody></table>" + "<math></math></mtext></select><bar>;<b></b></bar>") + "<table><tbody><tr></tr></tbody></table>")
	assertRoundTripAndBalanced(p, "<select><mtext><tr><math><select><bar>;<b><tr>", stableOutput)
	assertEq(t, parseAsBrowserWithNamespaces(stableOutput), parseAsBrowserWithNamespaces(oldOutput))
}

func TestOrphanTableSectionIsClosedInsteadOfPushedOut(t *testing.T) {
	var p *PolicyFactory = tableMutationPolicy(t, "template", "div", "foo", "foo")
	assertRoundTripAndBalanced(p, ("<tr><math><template><foreignObject><em><thead>" + "</foreignObject>><tr>"), ("<table><tbody><tr></tr></tbody></table><math></math><div>&gt;" + "<table><tbody><tr></tr></tbody></table></div>"))
}

func TestImpliedWrapperUnderMappedSelectDoesNotRecurse(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "select" }, "table").AllowElements("select", "form", "noscript").ToFactory()
	assertRoundTripAndBalanced(p, "<table><form><noscript></form><form><col>", "<select><form><noscript></noscript></form><form></form></select>")
	for _, list := range []string{"ul", "ol"} {
		var q *PolicyFactory = NewPolicyBuilder().AllowElements(func(name, attrs) string { return list }, "table").AllowElements(list, "li", "form", "noscript").ToFactory()
		var input string = "<table><form><noscript></form><form><col>"
		var out string = q.Sanitize(input)
		assertEqMsg(t, list, out, ((((("<" + list) + "><form><noscript></noscript></form><form></form>") + "<li></li></") + list) + ">"))
		assertBalancedPolicyEvents(t, q, input)
		assertBalancedPolicyEvents(t, q, out)
		assertBalancedPolicyEvents(t, q, q.Sanitize(out))
	}
}

func TestForeignEndTagDoesNotReachOlderHtmlAncestor(t *testing.T) {
	names := []string{"noscript", "td", "svg", "tr", "table", "tbody"}
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).AllowTextIn("noscript").ToFactory()
	assertRoundTripAndBalanced(p, "<noscript><td><svg><noscript></svg><tr>", ("<noscript><table><tbody><tr><td><svg><noscript></noscript></svg>" + "</td></tr><tr></tr></tbody></table></noscript>"))
	var input string = "<noscript><svg><noscript></svg>x</noscript>y"
	var expected string = "<noscript><svg><noscript></noscript></svg>x</noscript>y"
	assertRoundTripAndBalanced(p, input, expected)
	assertEq(t, parseAsBrowser(expected), parseAsBrowser(input))
}

func TestPolicyClosedSyntheticWrapperDoesNotAliasOlderWrapper(t *testing.T) {
	names := []string{"select", "textArea", "foreignObject", "form", "table"}
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).ToFactory()
	assertRoundTripAndBalanced(p, "<select><textArea><select><foreignObject><form></textArea><table>", ("<select></select><textArea><select><foreignObject><form></form>" + "</foreignObject></select></textArea><table></table>"))
}

func TestForeignEndTagClosesPoppedElementsByIdentity(t *testing.T) {
	names := []string{"svg", "g", "path", "noscript", "select", "foreignObject", "td", "textArea"}
	var keep *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).AllowTextIn("noscript").ToFactory()
	browserAgrees := [][]string{{"<svg><noscript><noscript>x</noscript>y</noscript>z</svg>w", "<svg><noscript><noscript>x</noscript>y</noscript>z</svg>w"}, {"<svg><noscript><g><noscript></g></noscript><path></path></svg>", ("<svg><noscript><g><noscript></noscript></g></noscript>" + "<path></path></svg>")}, {"<svg><td><noscript></td>x</svg>", "<svg><td><noscript></noscript></td>x</svg>"}, {"<svg><textArea><noscript></textArea>x</svg>", "<svg><textArea><noscript></noscript></textArea>x</svg>"}}
	for _, c := range browserAgrees {
		assertRoundTripAndBalanced(keep, (c)[0], (c)[1])
		assertEqMsg(t, (c)[0], parseAsBrowser((c)[1]), parseAsBrowser((c)[0]))
	}
	var renamed *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "select", "foreignObject", "path").AllowElements(func(name, attrs) string { return "select" }, "noscript").AllowElements(func(name, attrs) string { return "foreignObject" }, "g").AllowWithoutAttributes("svg", "select", "foreignObject", "path", "noscript", "g").ToFactory()
	assertRoundTripAndBalanced(renamed, "<svg><noscript><g><noscript></g></noscript><path></path></svg>", ("<svg><select><foreignObject><select></select></foreignObject>" + "</select><path></path></svg>"))
}

func TestUnrecognizedEndTagMirrorsPolicyStack(t *testing.T) {
	names := []string{"foo", "b", "i", "template"}
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).ToFactory()
	browserAgrees := [][]string{{"<foo><b>x</foo>y", "<foo><b>x</b></foo><b>y</b>"}, {"<b><foo><b>x</foo>y</b>z", "<b><foo><b>x</b></foo><b>y</b>z</b>"}, {"<foo><i><b>x</foo>y", "<foo><i><b>x</b></i></foo><i><b>y</b></i>"}}
	for _, c := range browserAgrees {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
		assertEqMsg(t, (c)[0], parseAsBrowser((c)[1]), parseAsBrowser((c)[0]))
	}
	assertRoundTripAndBalanced(p, "<foo><template><b>x</foo>y", "<foo><template><b>x</b></template></foo>y")
}

func TestRunOfUnrecognizedTagsIsLinear(t *testing.T) {
	var p *PolicyFactory = Sanitizers.Blocks.And(Sanitizers.Formatting).And(Sanitizers.Links).And(Sanitizers.Tables)
	var tail string = "<p>kept <b>text</b></p>"
	for _, unit := range []string{"<foo></div>", "<x-y></b>"} {
		var html string = (jToString(stringRepeatedTimes(unit, 100000)) + tail)
		assertEqMsg(t, unit, func() string { return p.Sanitize(html) }, tail)
	}
}

func TestDroppedUnknownTagsDoNotConsumeTheNestingLimit(t *testing.T) {
	var p *PolicyFactory = Sanitizers.Blocks.And(Sanitizers.Formatting).And(Sanitizers.Links).And(Sanitizers.Tables)
	var tail string = "<p>Hello <b>world</b></p>"
	for _, n := range []int{255, 256, 300, 1000} {
		assertEqMsg(t, (jToString(n) + " dropped unknown tags"), p.Sanitize((jToString(stringRepeatedTimes("<o:p>", n)) + tail)), tail)
	}
	assertEq(t, p.Sanitize(((jToString(stringRepeatedTimes("<my-widget>", 256)) + "<p>para</p><a href=\"http://x/\">link</a>") + "<table><tr><td>c")), ("<p>para</p><a href=\"http://x/\" rel=\"nofollow\">link</a>" + "<table><tbody><tr><td>c</td></tr></tbody></table>"))
	var deep string = p.Sanitize((jToString(stringRepeatedTimes("<div>", 300)) + "x"))
	var divs int = 0
	// PORT-MANUAL(Unhandled): primary: = 0 ; i = deep . indexOf ( "<div>" , i + 1
}

func TestForeignRootIsNotWrappedOutsideTableModes(t *testing.T) {
	names := []string{"ul", "li", "select", "option", "svg", "math", "mi", "table", "tbody", "tr", "td", "colgroup", "col", "b"}
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).ToFactory()
	browserAgrees := [][]string{{"<ul><svg></svg></ul>", "<ul><svg></svg></ul>"}, {"<ul><math></math></ul>", "<ul><math></math></ul>"}, {"<ul><li><math><mi>x</mi></math></li></ul>", "<ul><li><math><mi>x</mi></math></li></ul>"}, {"<b>x<svg>y</svg></b>", "<b>x<svg>y</svg></b>"}}
	for _, c := range browserAgrees {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
		assertEqMsg(t, (c)[0], parseAsBrowser((c)[1]), parseAsBrowser((c)[0]))
	}
	fosterParented := [][]string{{"<table><svg>x</svg><tr><td>y", ("<table></table><svg>x</svg>" + "<table><tbody><tr><td>y</td></tr></tbody></table>")}, {"<table><colgroup><svg>x</svg><tr><td>y", ("<table><colgroup></colgroup></table><svg>x</svg>" + "<table><tbody><tr><td>y</td></tr></tbody></table>")}, {"<table><tr><svg>x</svg><td>y", ("<table><tbody><tr></tr></tbody></table><svg>x</svg>" + "<table><tbody><tr><td>y</td></tr></tbody></table>")}}
	for _, c := range fosterParented {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
	}
	assertRoundTripAndBalanced(p, "<select><svg>", "<select><svg></svg></select>")
	assertRoundTripAndBalanced(p, "<select><math>", "<select><math></math></select>")
}

func TestForeignEndTagAfterBreakoutReachesOuterRoot(t *testing.T) {
	names := []string{"svg", "foreignObject", "i", "b"}
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).ToFactory()
	var input string = "<svg><foreignObject><svg><i></i></svg><b>x</b></foreignObject></svg>y"
	var expected string = "<svg><foreignObject><svg><i></i></svg></foreignObject></svg><b>x</b>y"
	assertRoundTripAndBalanced(p, input, expected)
	assertEq(t, parseAsBrowser(expected), parseAsBrowser(input))
}

func TestFormattingIsNotResumedInForeignContent(t *testing.T) {
	names := []string{"svg", "desc", "foreignObject", "g", "math", "mtext", "mrow", "b", "i", "p"}
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).ToFactory()
	cases := [][]string{{"<svg><desc><b>x</desc><g>z</g></svg>w", "<svg><desc><b>x</b></desc><g>z</g></svg><b>w</b>"}, {"<math><mtext><i>x</mtext><mrow>z</mrow></math>w", "<math><mtext><i>x</i></mtext><mrow>z</mrow></math><i>w</i>"}, {"<svg><desc><b>x</desc><foreignObject>y</foreignObject></svg>", ("<svg><desc><b>x</b></desc><foreignObject><b>y</b></foreignObject>" + "</svg>")}, {"<svg><desc><b>x</desc><p>z</p></svg>", "<svg><desc><b>x</b></desc><p><b>z</b></p></svg>"}}
	for _, c := range cases {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
		assertEqMsg(t, (c)[0], parseAsBrowser((c)[1]), parseAsBrowser((c)[0]))
	}
}

func assertRoundTripAndBalanced(p *PolicyFactory, input string, expected string) {
	var out string = p.Sanitize(input)
	assertEqMsg(t, input, out, expected)
	var again string = p.Sanitize(out)
	assertEqMsg(t, input, again, out)
	assertEqMsg(t, input, parseAsBrowser(again), parseAsBrowser(out))
	// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
}

// assertBalancedPolicyEvents sanitizes input with p and checks that the events
// that reach the output nest: every element that opens, closes, in order, and
// nothing closes that has not opened.
func assertBalancedPolicyEvents(t *testing.T, p *PolicyFactory, input string) {
	checked := &balanceChecker{t: t}
	Sanitize(input, p.Apply(checked))
}

// balanceChecker is an event receiver that checks that the events it receives
// are balanced, which the original did with an anonymous
// EventReceiver.
type balanceChecker struct {
	t *testing.T
	// open holds the names of the elements that have opened and not closed.
	open []string
	// counts counts the opens in counts[0] and the closes in counts[1].
	counts [2]int
}

// OpenDocument checks that no element is open when a document opens.
func (c *balanceChecker) OpenDocument() {
	assertTrue(c.t, len(c.open) == 0)
}

// CloseDocument checks that every element that opened has closed.
func (c *balanceChecker) CloseDocument() {
	assertTrueMsg(c.t, "unclosed elements "+fmt.Sprint(c.open), len(c.open) == 0)
	assertEq(c.t, c.counts[0], c.counts[1])
}

// OpenTag records the opening of an element that is not void.
func (c *balanceChecker) OpenTag(elementName string, attrs *AttrList) {
	canonName := canonicalElementName(elementName)
	if !isVoidElement(canonName) {
		c.open = append(c.open, canonName)
		c.counts[0]++
	}
}

// CloseTag records the closing of an element.
func (c *balanceChecker) CloseTag(elementName string) {
	canonName := canonicalElementName(elementName)
	if len(c.open) == 0 {
		assertTrueMsg(c.t, "unmatched close "+canonName, false)
		return
	}
	assertEqMsg(c.t, c.open[len(c.open)-1], canonName, "close order")
	c.open = c.open[:len(c.open)-1]
	c.counts[1]++
}

// Text does nothing: only the balance of the events is under test.
func (c *balanceChecker) Text(text string) {}

// tableMutationPolicy builds a policy that allows the elements of the table and
// formatting structure except the two named, which it renames: firstInput to
// firstOutput and, when the two inputs differ, secondInput to secondOutput.
// An empty output name drops the element, which is what the original's null
// did.
func tableMutationPolicy(t *testing.T, firstInput, firstOutput, secondInput, secondOutput string) *PolicyFactory {
	_ = t
	all := []string{
		"table", "caption", "colgroup", "col", "thead", "tbody", "tfoot",
		"tr", "td", "th", "form", "template", "div", "p", "span", "b",
		"strong", "i", "select", "option", "svg", "g", "foreignObject",
		"textArea", "math", "mrow", "mtext", "style", "script", "textarea",
		"noscript", "title", "xmp", "iframe", "foo", "bar",
	}
	var unchanged []string
	for _, name := range all {
		if name == firstInput || (name == secondInput && secondInput != firstInput) {
			continue
		}
		unchanged = append(unchanged, name)
	}
	b := NewPolicyBuilder()
	b.AllowElements(unchanged...)
	b.AllowElementsWith(ElementPolicyFunc(
		func(elementName string, attrs *AttrList) (string, bool) {
			return firstOutput, firstOutput != ""
		}), firstInput)
	if secondInput != firstInput {
		b.AllowElementsWith(ElementPolicyFunc(
			func(elementName string, attrs *AttrList) (string, bool) {
				return secondOutput, secondOutput != ""
			}), secondInput)
	}
	return b.AllowTextIn(
		"form", "td", "th", "div", "p", "span", "b", "strong", "i",
		"style", "script", "textarea", "noscript", "title", "xmp",
		"iframe").
		AllowWithoutAttributes(all...).ToFactory()
}

func formTablePolicy() *PolicyFactory {
	return NewPolicyBuilder().AllowElements("table", "caption", "thead", "tbody", "tfoot", "tr", "td", "th", "form", "div", "template", "style", "script", "textarea", "noscript", "b", "strong", "a", "svg", "g", "foreignObject", "math", "mrow", "mtext").AllowAttributes("id").OnElements("form").AllowTextIn("style", "script", "noscript").ToFactory()
}

func hasId(attrs []string, value string) bool {
	for i := 0; (i + 1) < len(attrs); i += 2 {
		if ("id" == (attrs[i])) && (value == (attrs[(i + 1)])) {
			return true
		}
	}
	return false
}

func tableFormReplacementPolicy(replacement string) *PolicyFactory {
	return NewPolicyBuilder().AllowElementsWith(ElementPolicyFunc(
		func(elementName string, attrs *AttrList) (string, bool) {
			return replacement, true
		}), "form").AllowElements("table", "caption", "thead", "tbody", "tfoot", "tr", "td", "th", "div", "template", "style", "script", "textarea", "noscript", "svg", "math").AllowTextIn("form", "style", "script", "noscript").ToFactory()
}

func tablePolicy() *PolicyFactory {
	return NewPolicyBuilder().AllowElements("table", "caption", "thead", "tbody", "tfoot", "tr", "td", "th", "div", "p", "span").AllowAttributes("class").OnElements("table", "div").AllowWithoutAttributes("span").ToFactory()
}

func TestTablePartsInsideCellContentReturnToTheOpenTable(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "caption", "colgroup", "col", "thead", "tbody", "tfoot", "tr", "td", "th", "div", "b").ToFactory()
	var prefix string = "<table><tr><td><div><b>x"
	var closedCell string = "<table><tbody><tr><td><div><b>x</b></div></td>"
	cases := [][]string{{"<tr><td>y</td></tr></table>", (closedCell + "</tr><tr><td>y</td></tr></tbody></table>")}, {"<td>y</td></tr></table>", (closedCell + "<td>y</td></tr></tbody></table>")}, {"<th>y</th></tr></table>", (closedCell + "<th>y</th></tr></tbody></table>")}, {"<caption>y</caption></table>", (closedCell + "</tr></tbody><caption>y</caption></table>")}, {"<col></table>", (closedCell + "</tr></tbody><colgroup><col /></colgroup></table>")}, {"<colgroup><col></colgroup></table>", (closedCell + "</tr></tbody><colgroup><col /></colgroup></table>")}, {"<thead><tr><td>y</td></tr></thead></table>", (closedCell + "</tr></tbody><thead><tr><td>y</td></tr></thead></table>")}, {"<tbody><tr><td>y</td></tr></tbody></table>", (closedCell + "</tr></tbody><tbody><tr><td>y</td></tr></tbody></table>")}, {"<tfoot><tr><td>y</td></tr></tfoot></table>", (closedCell + "</tr></tbody><tfoot><tr><td>y</td></tr></tfoot></table>")}}
	for _, c := range cases {
		var input string = (prefix + (c)[0])
		var out string = p.Sanitize(input)
		assertEqMsg(t, input, out, (c)[1])
		assertEqMsg(t, input, p.Sanitize(out), out)
		assertEqMsg(t, input, parseAsBrowser(out), parseAsBrowser(input))
	}
}

func TestRowAfterColumnUsesTheExistingTable(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "colgroup", "col", "tbody", "tr", "td").ToFactory()
	var input string = "<table><col><tr><td>y</td></tr></table>"
	var out string = p.Sanitize(input)
	assertEq(t, out, ("<table><colgroup><col /></colgroup>" + "<tbody><tr><td>y</td></tr></tbody></table>"))
	assertEq(t, p.Sanitize(out), out)
	assertEq(t, parseAsBrowser(out), parseAsBrowser(input))
}

func TestTablePartReturnsToTheNearestNestedTable(t *testing.T) {
	var p *PolicyFactory = tablePolicy()
	var input string = ("<table><tr><td><table><tr><td><div>x" + "<tr><td>y</td></tr></table>z</td></tr></table>")
	var out string = p.Sanitize(input)
	assertEq(t, out, ("<table><tbody><tr><td><table><tbody><tr><td><div>x</div></td></tr>" + "<tr><td>y</td></tr></tbody></table>z</td></tr></tbody></table>"))
	assertEq(t, p.Sanitize(out), out)
	assertEq(t, parseAsBrowser(out), parseAsBrowser(input))
}

func TestImpliedTableClosesParagraphBeforeItsPartsOpen(t *testing.T) {
	var p *PolicyFactory = tablePolicy()
	var out string = p.Sanitize("<div><p>x<tr><td>y</td></tr>")
	var expected string = ("<div><p>x</p><table><tbody><tr><td>y</td></tr>" + "</tbody></table></div>")
	assertEq(t, out, expected)
	assertEq(t, p.Sanitize(out), out)
	assertEq(t, parseAsBrowser(out), parseAsBrowser(expected))
	assertEq(t, p.Sanitize("<div><p>x<table><tr><td>y</td></tr>"), out)
}

func TestMisnestedTablePartsStillApplyElementAndAttributePolicies(t *testing.T) {
	var p *PolicyFactory = tablePolicy()
	var out string = p.Sanitize(("<table onclick=blocked><tr><td><div data-denied=blocked>x" + "<tr onclick=blocked><td>y<script>blocked</script></table>"))
	assertEq(t, out, ("<table><tbody><tr><td><div>x</div></td></tr>" + "<tr><td>y</td></tr></tbody></table>"))
	assertEq(t, p.Sanitize(out), out)
	var textOnly *PolicyFactory = NewPolicyBuilder().AllowElements("p").ToFactory()
	var text string = textOnly.Sanitize("<p>x<tr onclick=blocked><td>y</td></tr>")
	assertEq(t, text, "<p>x</p>y")
	assertEq(t, textOnly.Sanitize(text), text)
}

func TestTableContextReturnStopsAtDroppedTable(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("tbody", "tr", "td", "div").ToFactory()
	var input string = ("<table><tr><td><table><tr><td><div>x" + "<tr><td>y</table>z</table>")
	var out string = p.Sanitize(input)
	assertEq(t, out, (("<tbody><tr><td><tbody><tr><td><div>x" + "<tbody><tr><td>y</td></tr></tbody>z</div></td></tr></tbody>") + "</td></tr></tbody>"))
	assertEq(t, p.Sanitize(out), out)
}

func TestTemplateEndsThroughItsTableStructure(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("template", "table", "tbody", "tr", "td", "div", "b").ToFactory()
	cases := [][]string{{"<template><tr><td>y</td></tr></template>z", ("<template><table><tbody><tr><td>y</td></tr></tbody></table>" + "</template>z")}, {"<template><table><tr><td><b>y</template>z", ("<template><table><tbody><tr><td><b>y</b></td></tr></tbody>" + "</table></template>z")}, {"<template><div><b>x</div></template>y", "<template><div><b>x</b></div></template>y"}, {"<template><template><tr><td>x</template>y</template>z", ("<template><template><table><tbody><tr><td>x</td></tr></tbody>" + "</table></template>y</template>z")}, {"<table><tr><td><template><tr><td>x</template>y<tr><td>z</table>w", (("<table><tbody><tr><td><template><table><tbody><tr><td>x</td></tr>" + "</tbody></table></template>y</td></tr><tr><td>z</td></tr>") + "</tbody></table>w")}, {"<table><div><template><tr><td>x</template>y<tr><td>z</table>w", (("<table></table><div><template><table><tbody><tr><td>x</td></tr>" + "</tbody></table></template>y</div><table><tbody><tr><td>z</td>") + "</tr></tbody></table>w")}, {"<table><tr><td>x</template>y</td></tr></table>z", "<table><tbody><tr><td>xy</td></tr></tbody></table>z"}, {"<template><noscript>x</template>y</noscript>z", "<template>z</template>"}, {"<template><noembed>x</template>y</noembed>z", "<template>z</template>"}, {"<template><noframes>x</template>y</noframes>z", "<template>z</template>"}}
	for _, c := range cases {
		var out string = p.Sanitize((c)[0])
		assertEqMsg(t, (c)[0], out, (c)[1])
		assertEqMsg(t, (c)[0], p.Sanitize(out), out)
	}
}

func TestTablePartsInForeignCellContentKeepTheirContext(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "svg", "math", "foreignObject", "mtext").ToFactory()
	// PORT-MANUAL(Unhandled): primary:
}

func TestIssue189StrayQuoteInTag(t *testing.T) {
	assertEq(t, sanitize("<p>foo</p> <p class=\"test\" \"=\"\">bar</p> <p>baz</p>"), "<p>foo</p> <p class=\"p-test\">bar</p> <p>baz</p>")
	assertEq(t, sanitize("<p class=\"test\" \">bar</p> <p>baz</p>"), "<p class=\"p-test\">bar</p> <p>baz</p>")
	assertEq(t, sanitize("<p \"a>b\">c</p>"), "<p>b&#34;&gt;c</p>")
	assertEq(t, sanitize("<p class=\"x\"=\">y</p>"), "<p class=\"p-x\">y</p>")
	assertEq(t, sanitize("<p =\"x\">y</p>"), "<p>y</p>")
	assertEq(t, sanitize("<p / \"x\">y</p>"), "<p>y</p>")
	assertEq(t, sanitize("<p class=\"x\"/=\">y</p>"), "<p class=\"p-x\">y</p>")
	assertEq(t, sanitize("<p title/=\">y</p>"), "<p>y</p>")
	assertEq(t, sanitize("<p>foo</p> <p class=\"test\" \"=\">bar</p> <p>baz</p>"), "<p>foo</p> ")
}

func TestSelfClosingTagsInForeignContent(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize((((("<svg width=\"24\" height=\"24\" viewBox=\"0 0 24 24\">\x0a" + "    <path id=\"bounds\" opacity=\"0\" d=\"M0 0h24v24H0z\"/>\x0a") + "    <path d=\"M2 2\"/>\x0a") + "    <path d=\"M3 3\"/>\x0a") + "</svg>")), (((("<svg width=\"24\" height=\"24\" viewBox=\"0 0 24 24\">\x0a" + "    <path id=\"bounds\" opacity=\"0\" d=\"M0 0h24v24H0z\"></path>\x0a") + "    <path d=\"M2 2\"></path>\x0a") + "    <path d=\"M3 3\"></path>\x0a") + "</svg>"))
	assertEq(t, p.Sanitize("<svg><path d=\"M0 0\"/>text<path d=\"M1 1\"/></svg>"), "<svg><path d=\"M0 0\"></path>text<path d=\"M1 1\"></path></svg>")
	assertEq(t, p.Sanitize("<svg><g><path d=\"M0 0\"/><rect/></g><path d=\"M1 1\"/></svg>"), ("<svg><g><path d=\"M0 0\"></path><rect></rect></g>" + "<path d=\"M1 1\"></path></svg>"))
	assertEq(t, p.Sanitize("<svg><clipPath/><g/>x</svg>"), "<svg><clipPath></clipPath><g></g>x</svg>")
	assertEq(t, p.Sanitize("<svg><textArea/>x</svg>"), "<svg><textArea></textArea>x</svg>")
	assertEq(t, p.Sanitize("<math><mi/>x<mrow/>y</math>"), "<math><mi></mi>x<mrow></mrow>y</math>")
	assertEq(t, p.Sanitize("<svg/>x"), "<svg></svg>x")
	assertEq(t, p.Sanitize("<SVG/>x"), "<svg></svg>x")
	assertEq(t, p.Sanitize("<math/>x"), "<math></math>x")
	assertEq(t, p.Sanitize("<svg><svg/><path d=\"M0 0\"/></svg>"), "<svg><svg></svg><path d=\"M0 0\"></path></svg>")
	assertEq(t, p.Sanitize("<svg><path d=M0 />x</svg>"), "<svg><path d=\"M0\"></path>x</svg>")
	assertEq(t, p.Sanitize("<svg><path d=\"M0/>\"/>x</svg>"), "<svg><path d=\"M0/&gt;\"></path>x</svg>")
	assertEq(t, p.Sanitize("<svg><path d=M0/>x</svg>"), "<svg><path d=\"M0/\">x</path></svg>")
	assertEq(t, p.Sanitize("<svg><path d=/>x</svg>"), "<svg><path d=\"/\">x</path></svg>")
	assertEq(t, p.Sanitize("<svg><path / >x</svg>"), "<svg><path>x</path></svg>")
}

func TestSelfClosingTagsOutsideForeignContent(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize("<path d=\"M0 0\"/>x"), "<path d=\"M0 0\">x</path>")
	assertEq(t, p.Sanitize("<p/>x"), "<p>x</p>")
	assertEq(t, p.Sanitize("<svg></svg><path d=\"M0 0\"/>x"), "<svg></svg><path d=\"M0 0\">x</path>")
	assertEq(t, p.Sanitize("<svg><path/></svg><path d=\"M0 0\"/>x"), "<svg><path></path></svg><path d=\"M0 0\">x</path>")
}

func TestSelfClosingTagsThatBreakOutOfForeignContent(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize("<svg><div/>x</svg>"), "<svg><div>x</div></svg>")
	assertEq(t, p.Sanitize("<svg><p/>x</svg>"), "<svg><p>x</p></svg>")
	assertEq(t, p.Sanitize("<svg><font color=\"red\"/>x</svg>"), "<svg><font color=\"red\">x</font></svg>")
	assertEq(t, p.Sanitize("<svg><font/>x</svg>"), "<svg><font></font>x</svg>")
	assertEq(t, p.Sanitize("<svg><br/>x</svg>"), "<svg><br />x</svg>")
}

func TestSelfClosingTagsAtHtmlIntegrationPoints(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize("<svg><foreignObject><path/>x</foreignObject></svg>"), "<svg><foreignObject><path>x</path></foreignObject></svg>")
	assertEq(t, p.Sanitize("<svg><desc><path/>x</desc></svg>"), "<svg><desc><path>x</path></desc></svg>")
	assertEq(t, p.Sanitize("<math><mi><path/>x</mi></math>"), "<math><mi><path>x</path></mi></math>")
	assertEq(t, p.Sanitize(("<math><annotation-xml encoding=text/html><path/>x" + "</annotation-xml></math>")), ("<math><annotation-xml encoding=\"text/html\"><path>x</path>" + "</annotation-xml></math>"))
	assertEq(t, p.Sanitize("<math><mi><mglyph/>x</mi></math>"), "<math><mi><mglyph></mglyph>x</mi></math>")
	assertEq(t, p.Sanitize("<svg><foreignObject><object/>hidden</foreignObject></svg>"), "<svg><foreignObject></foreignObject></svg>")
}

func TestForeignContentBreakoutUpdatesFollowingContext(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize("<svg><p/><path/>x</svg>"), "<svg><p><path>x</path></p></svg>")
	assertEq(t, p.Sanitize("<svg><p/>x<object/>hidden</svg>"), "<svg><p>x</p></svg>")
	assertEq(t, p.Sanitize("<svg><font color=red /><path/>x</svg>"), "<svg><font color=\"red\"><path>x</path></font></svg>")
	assertEq(t, p.Sanitize("<svg></p><path/>x</svg>"), "<svg><path>x</path></svg>")
}

func TestForeignContentEndTagsUpdateTheMatchingContext(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize("<math></svg><mi/>x</math>"), "<math><mi></mi>x</math>")
	assertEq(t, p.Sanitize("<svg><math></svg><path/>x"), "<svg><math></math></svg><path>x</path>")
	assertEq(t, p.Sanitize("<math><svg></math><path/>x"), "<math><svg></svg></math><path>x</path>")
	assertEq(t, p.Sanitize("<svg><math></math><path/>x</svg>"), "<svg><math></math><path></path>x</svg>")
	assertEq(t, p.Sanitize("<svg><math></svg><object/>hidden"), "<svg><math></math></svg>")
	assertEq(t, p.Sanitize("<math><mi><div><svg></div><path/>x</svg></div></mi></math>"), "<math><mi><div><svg></svg></div><path>x</path></mi></math>")
}

func TestEndTagsOfHtmlAncestorsEndForeignContent(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize("<div><svg></div><object/>hidden"), "<div><svg></svg></div>")
	assertEq(t, p.Sanitize("<div><svg><path></div><object/>hidden"), "<div><svg><path></path></svg></div>")
	assertEq(t, p.Sanitize("<p><svg></p><object/>hidden"), "<p><svg></svg></p>")
	assertEq(t, p.Sanitize("<div><svg><path></div><path/>x"), "<div><svg><path></path></svg></div><path>x</path>")
	assertEq(t, p.Sanitize("<div><svg><foreignObject></div><object/>hidden"), "<div><svg><foreignObject></foreignObject></svg></div>")
	assertEq(t, p.Sanitize("<div><math><mi></div><object/>hidden"), "<div><math><mi></mi></math></div>")
	assertEq(t, p.Sanitize(("<div><svg><foreignObject><div><svg></foreignObject>" + "<path/>x")), ("<div><svg><foreignObject><div><svg></svg></div></foreignObject>" + "<path></path>x</svg></div>"))
	assertEq(t, p.Sanitize("<div><math></svg><mi/>x</math></div>"), "<div><math><mi></mi>x</math></div>")
	assertEq(t, p.Sanitize("<svg></foo><path/>x</svg>"), "<svg><path>x</path></svg>")
}

func TestSelfClosingForeignLiteralContentNames(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize("<svg><title/>x</svg><p>after</p>"), "<svg><title></title>x</svg><p>after</p>")
	assertEq(t, p.Sanitize("<svg><style/>x</svg><p>after</p>"), "<svg><style></style>x</svg><p>after</p>")
	assertEq(t, p.Sanitize("<svg><textarea/>x</textarea></svg>"), "<svg><textarea></textarea>x</svg>")
	assertEq(t, p.Sanitize("<math><textarea/>x</math><p>after</p>"), "<math><textarea></textarea>x</math><p>after</p>")
	assertEq(t, p.Sanitize("<svg><script/>visible</svg><p>after</p>"), "<svg>visible</svg><p>after</p>")
	assertEq(t, p.Sanitize("<svg><plaintext/>visible</svg><p>after</p>"), "<svg>visible</svg><p>after</p>")
	assertEq(t, p.Sanitize("<svg><foreignObject><title/>x</title></foreignObject></svg>"), "<svg><foreignObject><title>x</title></foreignObject></svg>")
}

func TestSelfClosingTagsInForeignContentAreStillSanitized(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize("<svg><path onload=\"alert(1)\"/>x</svg>"), "<svg><path></path>x</svg>")
	assertEq(t, p.Sanitize("<svg><path/onload=alert(1)>x</svg>"), "<svg><path>x</path></svg>")
	assertEq(t, p.Sanitize("<svg><a href=\"javascript:alert(1)\"/>x</svg>"), "<svg>x</svg>")
	assertEq(t, p.Sanitize("<svg><a href=\"http://example.com/\"/>x</svg>"), "<svg><a href=\"http://example.com/\"></a>x</svg>")
	assertEq(t, p.Sanitize("<svg><g/><img src=x onerror=alert(1)></svg>"), "<svg><g></g></svg>")
	assertEq(t, p.Sanitize("<svg><foreignObject/><div>x</div></svg>"), "<svg><foreignObject></foreignObject><div>x</div></svg>")
	assertEq(t, p.Sanitize("<svg><title/><img src=x onerror=alert(1)></title></svg>"), "<svg><title></title></svg>")
	assertEq(t, p.Sanitize("<svg><style/><script>alert(1)</script></style></svg>"), "<svg><style></style></svg>")
	assertEq(t, p.Sanitize("<svg><noscript/>x</svg>"), "<svg>x</svg>")
	var sb *jStringBuilder = jStringBuilderOf("<svg>")
	for i := 0; i < 300; i++ {
		sb.Append("<g/>")
	}
	sb.Append("x</svg>")
	var out string = p.Sanitize(sb.String())
	assertEq(t, (jSplit(out, "<g></g>").length - 1), 300)
	assertTrue(t, strings.HasSuffix(out, "x</svg>"))
}

func TestSelfClosingTagEvents(t *testing.T) {
	var events []string
	// PORT-MANUAL(Unhandled): anonymous class: Policy
}

func TestTableScopeEndTagsEndForeignContent(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	for _, endTag := range []string{"</table>", "</tbody>", "</tr>", "</td>"} {
		assertEqMsg(t, endTag, p.Sanitize((("<table><tbody><tr><td><svg><foreignObject><svg>" + endTag) + "<object/>hidden")), "<svg><foreignObject><svg></svg></foreignObject></svg>")
	}
	assertEq(t, p.Sanitize(("<table><caption><svg><foreignObject><svg></caption>" + "<object/>hidden")), "<svg><foreignObject><svg></svg></foreignObject></svg>")
	assertEq(t, p.Sanitize("<table><tr><td><svg><desc><svg></table><object/>hidden"), "<svg><desc><svg></svg></desc></svg>")
	assertEq(t, p.Sanitize("<table><tr><td><math><mi><svg></table><object/>hidden"), "<math><mi><svg></svg></mi></math>")
	assertEq(t, p.Sanitize(("<table><tr><td><math><annotation-xml encoding=text/html><svg>" + "</table><object/>hidden")), ("<math><annotation-xml encoding=\"text/html\"><svg></svg>" + "</annotation-xml></math>"))
	assertEq(t, p.Sanitize("<table><tr><td><svg><foreignObject><svg></table><svg><path/>x"), ("<svg><foreignObject><svg></svg></foreignObject></svg>" + "<svg><path>x</path></svg>"))
	assertEq(t, p.Sanitize(("<svg><foreignObject><table><tr><td><svg></tbody>" + "<object/>hidden")), "<svg><foreignObject><svg></svg></foreignObject></svg>")
	assertEq(t, p.Sanitize("<svg><foreignObject><select><svg><object/>hidden"), "<svg><foreignObject><svg>hidden</svg></foreignObject></svg>")
	assertEq(t, p.Sanitize("<ul><li><svg><foreignObject><svg></li><object/>shown"), "<svg><foreignObject><svg></svg></foreignObject></svg>shown")
}

func TestHtmlStartTagsUpdateForeignContentContext(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	inputs := []string{"<svg><foreignObject><image><math></svg><object/>hidden", ("<svg><foreignObject><command><math></math></foreignObject>" + "<object/>hidden"), ("<svg><foreignObject><isindex><math></math></foreignObject>" + "<object/>hidden"), "<svg><foreignObject><p><div></div><math></svg><object/>hidden", "<svg><foreignObject><p><hr><math></svg><object/>hidden", "<svg><foreignObject><h2><h1></h1><math></svg><object/>hidden", ("<svg><foreignObject><button><div><button></button></div>" + "<math></svg><object/>hidden"), ("<svg><foreignObject><a><div><a></a></div><math></svg>" + "<object/>hidden"), ("<svg><foreignObject><nobr><div><nobr></nobr></div><math></svg>" + "<object/>hidden"), ("<svg><foreignObject><div><b></div><math></math>" + "</foreignObject><object/>hidden"), ("<svg><foreignObject><b><i></b><math></math></foreignObject>" + "<object/>hidden"), ("<svg><foreignObject><form><div><form></form></div><math></svg>" + "<object/>hidden"), "<svg><foreignObject><p><form></form><math></svg><object/>hidden", ("<svg><foreignObject><form><option></form><image><math></svg>" + "<object/>hidden"), ("<svg><foreignObject><li><div><li></li></div><math></svg>" + "<object/>hidden"), ("<svg><foreignObject><dd><div><dt></dt></div><math></svg>" + "<object/>hidden"), ("<svg><foreignObject><option><option></option><math></svg>" + "<object/>hidden"), "<svg><foreignObject><select><input><math></svg><object/>hidden", "<table><svg><foreignObject><form><math></svg><object/>hidden"}
	for _, input := range inputs {
		var output string = p.Sanitize(input)
		assertFalseMsg(t, ((input + " -> ") + output), strings.Contains(output, "hidden"))
	}
	assertEq(t, p.Sanitize(("<svg><foreignObject><bgsound><math></math></foreignObject>" + "<object/>hidden")), "<svg><foreignObject><math></math></foreignObject>hidden</svg>")
}

func TestFormEndTagInTemplatePopsThroughForm(t *testing.T) {
	assertEq(t, foreignContentPolicy().Sanitize("<body><template><form><svg></form><object/>hidden"), "<form><svg></svg></form>")
}

func TestForeignContentContextRecoversAfterHtmlIsland(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize(("<table><tr><td><svg><path/><rect/></svg></td></tr></table>" + "<svg><path/></svg>")), ("<svg><path></path><rect></rect></svg>" + "<svg><path></path></svg>"))
	assertEq(t, p.Sanitize(("<svg><foreignObject><table></table></foreignObject></svg>" + "<svg><path/><rect/></svg>")), ("<svg><foreignObject></foreignObject></svg>" + "<svg><path></path><rect></rect></svg>"))
	assertEq(t, p.Sanitize(("<svg><foreignObject><select></select></foreignObject></svg>" + "<svg><title/><path/></svg><p>after</p>")), ("<svg><foreignObject></foreignObject></svg>" + "<svg><title></title><path></path></svg><p>after</p>"))
}

func TestSpecialElementsBlockHtmlEndTagsInForeignContent(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize(("<svg><foreignObject><cite><div></cite></foreignObject>" + "<object/>hidden")), "<svg><foreignObject><cite><div></div></cite></foreignObject></svg>")
	assertEq(t, p.Sanitize("<math><mi><cite><div></cite></mi><object/>hidden"), "<math><mi><cite><div></div></cite></mi></math>")
	assertEq(t, p.Sanitize(("<svg><foreignObject><td><div></td></foreignObject>" + "<object/>hidden")), "<svg><foreignObject><div></div></foreignObject></svg>")
	assertEq(t, p.Sanitize(("<svg><foreignObject><cite><kbd></cite></foreignObject>" + "<path/>x")), ("<svg><foreignObject><cite><kbd></kbd></cite></foreignObject>" + "<path></path>x</svg>"))
	assertEq(t, p.Sanitize("<svg><foreignObject><h2><svg></h1><object/>hidden"), "<svg><foreignObject><h2><svg></svg></h2></foreignObject></svg>")
	assertEq(t, p.Sanitize(("<svg><foreignObject><form><cite></form></foreignObject>" + "<object/>hidden")), "<svg><foreignObject><form><cite></cite></form></foreignObject></svg>")
	assertEq(t, p.Sanitize("<svg><foreignObject><form><svg></form><object/>shown"), ("<svg><foreignObject><form><svg></svg></form>shown</foreignObject>" + "</svg>"))
	assertEq(t, p.Sanitize(("<svg><foreignObject><b><div><svg></b></foreignObject>" + "<object/>hidden")), ("<svg><foreignObject><b><div><svg></svg></div></b></foreignObject>" + "</svg>"))
	assertEq(t, p.Sanitize("<svg><foreignObject><cite><div><svg></cite><object/>shown"), ("<svg><foreignObject><cite><div><svg></svg></div></cite>shown" + "</foreignObject></svg>"))
}

func TestStrayEndTagLeavesForeignContentContextUnknown(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize(("<math><mrow></foo><svg><foreignObject><div></div>" + "</foreignObject><object/>hidden")), ("<math><mrow><svg><foreignObject><div></div></foreignObject></svg>" + "</mrow></math>"))
	assertEq(t, p.Sanitize("<svg><g></foo></g></svg><svg><path/>x</svg>"), "<svg><g></g></svg><svg><path>x</path></svg>")
	assertEq(t, p.Sanitize("<svg><g></foo></g></svg><svg/>x"), "<svg><g></g></svg><svg></svg>x")
}

func TestMoreHtmlStartTagRulesInForeignContentContext(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize("<svg><foreignObject><p><xmp></xmp><math></svg><object/>hidden"), "<svg><foreignObject><p></p><math></math></foreignObject></svg>")
	assertEq(t, p.Sanitize(("<svg><foreignObject><p><xmp></xmp></foreignObject></svg>" + "<svg><path/></p></foreignObject><object/>hidden")), ("<svg><foreignObject><p></p></foreignObject></svg>" + "<svg><path></path></svg>"))
	assertEq(t, p.Sanitize(("<svg><foreignObject><p><table></table></foreignObject>" + "<object/>hidden")), "<svg><foreignObject><p></p></foreignObject></svg>")
	assertEq(t, p.Sanitize((("<table><svg><foreignObject><select><input type=text type=hidden>" + "</foreignObject></svg></select></foreignObject>") + "<object/>hidden")), "<svg><foreignObject></foreignObject></svg>")
	assertEq(t, p.Sanitize(("<table><tr><td><svg><foreignObject><table></table>" + "<object/>hidden")), "<svg><foreignObject></foreignObject></svg>")
	assertEq(t, p.Sanitize("<svg><foreignObject><table><svg/>x"), "<svg><foreignObject><svg></svg>x</foreignObject></svg>")
}

func TestSearchElementCategoryIsNotReliedOn(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize(("<svg><foreignObject><cite><search><span></cite></foreignObject>" + "</svg></span></search></cite></foreignObject><object/>hidden")), "<svg><foreignObject><cite></cite></foreignObject></svg>")
	assertEq(t, p.Sanitize(("<svg><foreignObject><li><search><li></li></foreignObject></svg>" + "</search></li></foreignObject><object/>hidden")), "<svg><foreignObject></foreignObject></svg>")
}

func TestDialogElementCategoryIsNotReliedOn(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize(("<svg><foreignObject><cite><dialog></cite></foreignObject>" + "<object/>hidden")), "<svg><foreignObject><cite></cite></foreignObject></svg>")
	assertEq(t, p.Sanitize(("<svg><foreignObject><li><dialog><li></li></foreignObject>" + "<object/>hidden")), "<svg><foreignObject></foreignObject></svg>")
	assertEq(t, p.Sanitize(("<svg><foreignObject><b><dialog><svg></b></foreignObject>" + "<object/>hidden")), "<svg><foreignObject><b><svg></svg></b></foreignObject></svg>")
}

func TestUntrackedTableEndTagsMustNameTheOpenPart(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	var svgForm string = "<svg><foreignObject><form></foreignObject><object/>hidden"
	var hidden string = "<svg><foreignObject><form></form></foreignObject></svg>"
	for _, context := range []string{"<table><tr><th></td>", "<table><tr><td></th>", "<table><thead><tr><td></tbody>", "<table><tr><td></tfoot>", "<table><tr><td></caption>", "<table><caption></tr>", "<table><caption></tbody>", "<table><caption></td>", "<table><caption>", "<table><tr><td><table></table>", "<table><tr><td><table><tr><td></table>", "<table><tr><td><table><tr><td></td></tr></table>"} {
		assertEqMsg(t, context, p.Sanitize((context + svgForm)), hidden)
	}
	var shown string = "<svg><foreignObject><form></form></foreignObject>hidden</svg>"
	for _, context := range []string{"<table><tr><td></td>", "<table><tr><td></tr>", "<table><thead><tr><td></thead>", "<table><caption></caption>", "<table><tr><td><table></table></td>", "<table><tr><td><table><tr><td></td></tr></table></td>"} {
		assertEqMsg(t, context, p.Sanitize((context + svgForm)), shown)
	}
	assertEq(t, p.Sanitize(("<table><caption><svg><foreignObject><td></foreignObject>" + "<object/>hidden")), "<svg><foreignObject></foreignObject></svg>")
}

func TestForeignContentContextRecoversAfterNestedTables(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	assertEq(t, p.Sanitize(("<table><tr><td><table><tr><td>x</td></tr></table></td></tr>" + "</table><svg><path/><rect/></svg>")), "x<svg><path></path><rect></rect></svg>")
	assertEq(t, p.Sanitize("<table><caption>x</caption></table><svg><path/><rect/></svg>"), "x<svg><path></path><rect></rect></svg>")
	assertEq(t, p.Sanitize(("<table><caption><table></table></caption></table>" + "<svg><path/><rect/></svg>")), "<svg><path></path><rect></rect></svg>")
}

func TestModeledTransitionsKeepHonoringSelfClosingTags(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	inputs := []string{"<svg><foreignObject><p><div></div><math></svg><svg><path/>x", "<svg><foreignObject><h2><h1></h1><math></svg><svg><path/>x", ("<svg><foreignObject><button><div><button></button></div><math>" + "</svg><svg><path/>x"), ("<svg><foreignObject><form><div><form></form></div><math></svg>" + "<svg><path/>x"), ("<svg><foreignObject><li><div><li></li></div><math></svg>" + "<svg><path/>x"), ("<svg><foreignObject><dd><div><dt></dt></div><math></svg>" + "<svg><path/>x"), ("<svg><foreignObject><option><option></option><math></svg>" + "<svg><path/>x"), "<svg><foreignObject><select><input><math></svg><svg><path/>x", "<svg><foreignObject><p><hr><math></svg><svg><path/>x", "<svg><foreignObject><p><xmp></xmp><math></svg><svg><path/>x", "<svg><foreignObject><image><math></svg><svg><path/>x", ("<svg><foreignObject><form><option></form><image><math></svg>" + "<svg><path/>x"), "<svg><foreignObject><h2><svg></h1><svg><path/>x", ("<svg><foreignObject><form><cite></form></foreignObject>" + "<svg><path/>x"), ("<svg><foreignObject><cite><div></cite></foreignObject>" + "<svg><path/>x"), "<table><svg><foreignObject><form><math></svg><svg><path/>x", ("<table><tr><th></td><svg><foreignObject><form></foreignObject>" + "</svg><svg><path/>x"), ("<table><tr><td><table><tr><td>x</td></tr></table></td></tr></table>" + "<svg><foreignObject><form></foreignObject></svg><svg><path/>x")}
	for _, input := range inputs {
		var output string = p.Sanitize(input)
		assertTrueMsg(t, ((input + " -> ") + output), strings.Contains(output, "<path></path>x"))
	}
}

func TestDeepForeignContentContextFailsClosed(t *testing.T) {
	var p *PolicyFactory = foreignContentPolicy()
	var html *jStringBuilder = jStringBuilderOf("<svg>")
	for i := 0; i < 300; i++ {
		html.Append("<g>")
	}
	html.Append("<object/>hidden")
	var out string = p.Sanitize(html.String())
	assertFalseMsg(t, out, strings.Contains(out, "hidden"))
}

func foreignContentPolicy() *PolicyFactory {
	return NewPolicyBuilder().AllowElements("svg", "math", "path", "g", "rect", "clipPath", "foreignObject", "desc", "annotation-xml", "textArea", "textarea", "mi", "mrow", "mglyph", "a", "div", "p", "font", "br", "style", "title", "cite", "kbd", "b", "h2", "form").AllowAttributes("width", "height", "viewBox").OnElements("svg").AllowAttributes("id", "opacity", "d").OnElements("path").AllowAttributes("href").OnElements("a").AllowAttributes("color").OnElements("font").AllowAttributes("encoding").OnElements("annotation-xml").AllowWithoutAttributes("font").AllowStandardUrlProtocols().ToFactory()
}

func sanitize(html string) string {
	var sb *jStringBuilder = &jStringBuilder{}
	var renderer *StreamRenderer = NewStreamRenderer(jWriterOf(sb), func(errorMessage) void { return failNow(t, errorMessage) }, nil)
	var policy Policy = NewPolicyBuilder().AllowElements("a", "b", "br", "div", "i", "iframe", "img", "input", "li", "ol", "p", "span", "ul", "noscript", "noframes", "noembed", "noxss").AllowAttributes("dir", "checked", "class", "href", "id", "target", "title", "type", "__foo", "__bar", "foo-bar").Globally().AllowAttributes("id", "class").Matching(func(elementName, attributeName, value) string {
		return strings.TrimSpace(jReplaceAll(jReplaceAll(value, "(?:^|\\s)([a-zA-Z])", " p-$1"), "\\s+", " "))
	}).Globally().allowStyling().AllowWithoutAttributes("img", "input").Build(renderer)
	Sanitize(html, policy)
	return sb.String()
}

func stringRepeatedTimes(s string, n int) string {
	var sb *jStringBuilder = jStringBuilderOf((len(s) * n))
	// PORT-MANUAL(Unhandled): primary: = 0 ; ) { sb . append ( s ) ; } return
}

func TestDroppedSelectDoesNotImplyAListItem(t *testing.T) {
	var blocks *PolicyFactory = Sanitizers.Blocks.And(Sanitizers.Formatting)
	cases := [][]string{{"<select><option>x</option></select>", "x"}, {"<select><option>x</option><option>y</option></select>", "xy"}, {"<select><option>x</option></select><p>y</p><p>z</p>", "x<p>y</p><p>z</p>"}, {"<p>a</p><select><option>x</option></select><p>y</p>", "<p>a</p>x<p>y</p>"}, {"<form><select><option>x</option></select></form><p>y</p>", "x<p>y</p>"}, {"<select><option>x</select><p>y</p>", "x<p>y</p>"}, {"<select><option></option></select><p>y</p>", "<p>y</p>"}, {"<select><option>x</option></select><h1>y</h1><ul><li>z</li></ul>", "x<h1>y</h1><ul><li>z</li></ul>"}, {("<select name=s onchange=alert(1)><option value=1>One</option>" + "<option value=2>Two</option></select><b>after</b>"), "OneTwo<b>after</b>"}}
	for _, c := range cases {
		assertRoundTripAndBalanced(blocks, (c)[0], (c)[1])
	}
	var selects *PolicyFactory = NewPolicyBuilder().AllowElements("select", "option", "p", "div").ToFactory()
	assertRoundTripAndBalanced(selects, "<select><option>x</option></select><p>y</p>", "<select><option>x</option></select><p>y</p>")
	assertRoundTripAndBalanced(blocks, "<div><select><option>x</option></select></div><p>y</p>", "<div>x</div><p>y</p>")
	var options *PolicyFactory = NewPolicyBuilder().AllowElements("option", "p").ToFactory()
	assertEq(t, options.Sanitize("<select><option>x</option></select><p>y</p>"), "<option>x</option><p>y</p>")
}

func TestSelectContentDoesNotGrowAListLevelPerPass(t *testing.T) {
	names := []string{"select", "option", "optgroup", "svg", "math", "foreignObject", "table", "tbody", "tr", "td", "ul", "li", "div", "b"}
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).ToFactory()
	faithful := [][]string{{"<select><svg>x</svg></select>", "<select><svg>x</svg></select>"}, {"<select><math>x</math></select>", "<select><math>x</math></select>"}, {"<select><table><svg>x</svg>", "<select><table></table><svg>x</svg></select>"}, {"<select>x</select>", "<select>x</select>"}, {"<select><li>x", "<select><ul><li>x</li></ul></select>"}, {"<select><ul><li>x", "<select><ul><li>x</li></ul></select>"}, {"<select><div>x</div></select>", "<select><div>x</div></select>"}, {"<select><td>x", ("<select><table><tbody><tr><td>x</td></tr></tbody></table>" + "</select>")}, {"<select><option><svg>x</svg></option></select>", "<select><option><svg>x</svg></option></select>"}, {"<select><optgroup><svg>x</svg></optgroup></select>", "<select><optgroup><svg>x</svg></optgroup></select>"}, {("<select><optgroup><svg>x</svg></optgroup><option>y</option>" + "</select>"), ("<select><optgroup><svg>x</svg></optgroup><option>y</option>" + "</select>")}, {"<select><svg>x</svg><option>y</option></select>", "<select><svg>x</svg><option>y</option></select>"}, {"<select><option>a</option>x<option>b</option></select>", "<select><option>a</option>x<option>b</option></select>"}, {"<select><svg><foreignObject>x</foreignObject></svg></select>", "<select><svg><foreignObject>x</foreignObject></svg></select>"}, {"<table><tr><td><select>x</select></td></tr></table>", ("<table><tbody><tr><td><select>x</select></td></tr></tbody>" + "</table>")}, {"<select><select>x", "<select></select>x"}, {"<select>a<svg>x</svg>b</select>", "<select>a<svg>x</svg>b</select>"}, {"a<select>x</select>b", "a<select>x</select>b"}, {"<ul><li><select>x</select></li><li>y</li></ul>", "<ul><li><select>x</select></li><li>y</li></ul>"}}
	for _, c := range faithful {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
		assertEqMsg(t, (c)[0], parseAsBrowser((c)[1]), parseAsBrowser((c)[0]))
	}
	assertRoundTripAndBalanced(p, "<select>x</select><li>y", "<select>x</select><ul><li>y</li></ul>")
	hostile := [][]string{{"<select><li onclick=alert(1)><img src=x onerror=alert(1)>y", "<select><ul><li>y</li></ul></select>", "<select><li>y"}, {"<select><li><a href=javascript:alert(1)>y</a>", "<select><ul><li>y</li></ul></select>", "<select><li>y"}, {"<select><table><svg onload=alert(1)>x</svg>", "<select><table></table><svg>x</svg></select>", "<select><table><svg>x</svg>"}, {"a<select>x</select><b onmouseover=alert(1)>b</b>", "a<select>x</select><b>b</b>", "a<select>x</select><b>b</b>"}}
	for _, c := range hostile {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
		assertFalseMsg(t, (c)[1], strings.Contains((c)[1], "alert"))
		assertEqMsg(t, (c)[0], parseAsBrowser((c)[1]), parseAsBrowser((c)[2]))
	}
	var script string = "<select>x</select><script>alert(1)</script>y"
	assertRoundTripAndBalanced(p, script, "<select>x</select>y")
	assertEq(t, parseAsBrowser(p.Sanitize(script)), parseAsBrowser("<select>x</select>y"))
	var blocks *PolicyFactory = Sanitizers.Blocks.And(Sanitizers.Tables)
	dropped := [][]string{{"<select>x</select>", "x"}, {"<p>a</p><select>x</select><p>b</p>", "<p>a</p>x<p>b</p>"}, {"<select><svg>x</svg></select><p>y</p>", "x<p>y</p>"}, {"<select><table><svg>x</svg>", "<table></table>x"}, {"<ul><li><select>x</select></li><li>y</li></ul>", "<ul><li>x</li><li>y</li></ul>"}}
	for _, c := range dropped {
		assertRoundTripAndBalanced(blocks, (c)[0], (c)[1])
	}
	var discarded []string
	// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
}

func TestDroppedListAndSelectContextsAreStable(t *testing.T) {
	var liOnly *PolicyFactory = NewPolicyBuilder().AllowElements("li").ToFactory()
	var liOption *PolicyFactory = NewPolicyBuilder().AllowElements("li", "option").ToFactory()
	var liSelect *PolicyFactory = NewPolicyBuilder().AllowElements("li", "select").ToFactory()
	var droppedSelect string = ("<ul><li onclick=alert(1)></li></ul><select>" + "<img src=x onerror=alert(1)>tail</select>")
	assertRoundTripAndBalanced(liOnly, droppedSelect, "<li></li>tail")
	assertRoundTripAndBalanced(liOption, droppedSelect, "<li></li>tail")
	assertRoundTripAndBalanced(liOption, "<select><option>one<select><option>two", "<option>one</option><option>two</option>")
	assertRoundTripAndBalanced(liSelect, ("<form><li onclick=alert(1)></form><select>" + "<img src=x onerror=alert(1)>tail</select>"), "<li></li><select>tail</select>")
	assertRoundTripAndBalanced(liSelect, "<select>x<ul><img src=x onerror=alert(1)>tail", "<select>xtail</select>")
	assertRoundTripAndBalanced(liSelect, "<select><li></li></select>tail", "<select><li></li></select>tail")
	assertRoundTripAndBalanced(liSelect, "<ol><select></select><ul>tail", "<li><select></select></li>tail")
}

func TestDroppedTemplateListResidualsAreStable(t *testing.T) {
	var liOnly *PolicyFactory = NewPolicyBuilder().AllowElements("li").ToFactory()
	var liOption *PolicyFactory = NewPolicyBuilder().AllowElements("li", "option").ToFactory()
	var liSelect *PolicyFactory = NewPolicyBuilder().AllowElements("li", "select").ToFactory()
	var droppedTemplateColumn string = ("<template><col><ol><br><table><option>" + "<img src=x onerror=alert(1)>tail")
	assertRoundTripAndBalanced(liOnly, droppedTemplateColumn, "<li></li>tail")
	assertRoundTripAndBalanced(liOption, droppedTemplateColumn, "<li></li><option>tail</option>")
	assertRoundTripAndBalanced(liSelect, droppedTemplateColumn, "<li></li><select>tail</select>")
	assertRoundTripAndBalanced(liOnly, ("<svg><li onclick=alert(1)></svg><template>" + "<img src=x onerror=alert(1)>tail"), "<li></li>tail")
}

func TestDroppedNestedListKeepsBrowserItemContext(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("ul", "li", "p").ToFactory()
	var input string = ("<li onclick=alert(1)><ol><tbody></li>" + "<img src=x onerror=alert(1)>&amp;")
	var out string = p.Sanitize(input)
	var again string = p.Sanitize(out)
	assertEq(t, parseAsBrowser(again), parseAsBrowser(out))
	assertTrue(t, strings.Contains(out, "&amp;"))
	assertFalse(t, (strings.Contains(out, "alert") || strings.Contains(out, "<img")))
	assertBalancedPolicyEvents(t, p, input)
	assertBalancedPolicyEvents(t, p, out)
}

func TestSelectExitStartsRestoreTheBrowserTextGate(t *testing.T) {
	names := []string{"table", "tbody", "tr", "td", "th", "foo", "select", "option", "optgroup", "input", "keygen", "textarea", "hr", "button", "b", "svg", "math"}
	var noTextInFoo *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).DisallowTextIn("foo").ToFactory()
	blocked := [][]string{{"<th><FOO><option><input>hidden", ("<table><tbody><tr><th><foo><select><option></option></select>" + "<input /></foo></th></tr></tbody></table>")}, {"<foo><select><input>hidden", "<foo><select></select><input /></foo>"}, {"<foo><select><keygen>hidden", "<foo><select></select><keygen /></foo>"}, {"<foo><select><textarea>hidden", "<foo><select></select><textarea></textarea></foo>"}, {"<foo><select><select>hidden", "<foo><select></select></foo>"}, {"<foo><select><svg><input>hidden", "<foo><select><svg></svg></select><input /></foo>"}, {"<foo><select><math><input>hidden", "<foo><select><math></math></select><input /></foo>"}, {"<foo><select><option>safe<input>hidden<b>shown</b>hidden", ("<foo><select><option>safe</option></select><input />" + "<b>shown</b></foo>")}, {"<foo><select><template><b>safe</b><input>hidden", "<foo><select><b>safe</b></select><input /></foo>"}, {"<foo><select><table><input>hidden", "<foo><select><table></table></select><input /></foo>"}, {"<foo><select><mtext><tr><math><input>hidden<b>shown</b><tr>", (("<foo><select><table><tbody><tr></tr></tbody></table>" + "<math></math></select><input /><b>shown</b>") + "<table><tbody><tr></tr></tbody></table></foo>")}, {"<foo><select><option><optgroup><input>hidden", ("<foo><select><option><optgroup></optgroup></option></select>" + "<input /></foo>")}, {"<foo><select><select><option><input>hidden", ("<foo><select></select><select><option></option></select>" + "<input /></foo>")}, {"<foo><select><table><optgroup><tbody><input>hidden", ("<foo><select><table></table><optgroup></optgroup></select>" + "<table><tbody></tbody></table><input /></foo>")}, {"<foo><select><td><input><tr>", (("<foo><select><table><tbody><tr><td></td></tr></tbody></table>" + "</select><input /><table><tbody><tr></tr></tbody></table>") + "</foo>")}, {"<foo><select><tr><option><td><option>shown", (("<foo><select><table><tbody><tr></tr></tbody></table>" + "<option></option></select><table><tbody><tr><td><select>") + "<option>shown</option></select></td></tr></tbody></table></foo>")}, {"<foo><option><optgroup><option>", ("<foo><select><option><optgroup><option></option></optgroup>" + "</option></select></foo>")}, {"<foo><select><hr>kept", "<foo><select><hr />kept</select></foo>"}, {"<foo><select><button>kept", "<foo><select><button>kept</button></select></foo>"}}
	for _, c := range blocked {
		assertRoundTripAndBalanced(noTextInFoo, (c)[0], (c)[1])
	}
	assertEq(t, textOf(parseAsBrowser(noTextInFoo.Sanitize(((blocked)[7])[0]))), "safeshown")
	var textInFoo *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).ToFactory()
	retained := [][]string{{"<foo><select><option>safe<input>tail", "<foo><select><option>safe</option></select><input />tail</foo>"}, {"<foo><select><option>safe<select>tail", "<foo><select><option>safe</option></select>tail</foo>"}}
	for _, c := range retained {
		assertRoundTripAndBalanced(textInFoo, (c)[0], (c)[1])
		assertEqMsg(t, (c)[0], parseAsBrowser((c)[1]), parseAsBrowser((c)[0]))
	}
	templateNames := []string{"foo", "select", "template", "option", "input", "keygen", "textarea", "u"}
	var keptTemplate *PolicyFactory = NewPolicyBuilder().AllowElements(templateNames).AllowWithoutAttributes(templateNames).DisallowTextIn("foo").ToFactory()
	scopedByTemplate := [][]string{{"<foo><select><template><input>shown</template></select>hidden", "<foo><select><template><input />shown</template></select></foo>"}, {"<foo><select><template><keygen>shown</template></select>hidden", "<foo><select><template><keygen />shown</template></select></foo>"}, {("<foo><select><template><textarea>shown</textarea></template>" + "</select>hidden"), ("<foo><select><template><textarea></textarea>shown</template>" + "</select></foo>")}, {("<foo><select><template><select><option>shown</option></select>" + "</template></select>hidden"), ("<foo><select><template><select><option>shown</option></select>" + "</template></select></foo>")}, {"<foo><template><option><select><select><option>", ("<foo><template><option><select></select></option>" + "<option></option></template></foo>")}, {"<foo><select><template><u><option>shown", ("<foo><select><template><u><select><option>shown</option>" + "</select></u></template></select></foo>")}}
	for _, c := range scopedByTemplate {
		assertRoundTripAndBalanced(keptTemplate, (c)[0], (c)[1])
	}
	var ignoredSelectStarts *PolicyFactory = NewPolicyBuilder().AllowElements("foo", "select", "option", "math", "mtext", "table").AllowWithoutAttributes("foo", "select", "option", "math", "mtext", "table").DisallowTextIn("foo").ToFactory()
	assertRoundTripAndBalanced(ignoredSelectStarts, "<foo><option><math><mtext><mtext><table><option>", (("<foo><select><option><math><mtext><mtext><table></table>" + "</mtext></mtext></math></option><option></option></select>") + "</foo>"))
	var mappedToInput *PolicyFactory = NewPolicyBuilder().AllowElements("foo", "select", "option", "input", "b").AllowElements(func(name, attrs) string { return "input" }, "bar").AllowWithoutAttributes("bar", "input").DisallowTextIn("foo").ToFactory()
	assertRoundTripAndBalanced(mappedToInput, "<foo><select><option>safe<bar>hidden</bar><b>shown</b>hidden", ("<foo><select><option>safe</option></select><input />" + "<b>shown</b></foo>"))
	var mappedFromInput *PolicyFactory = NewPolicyBuilder().AllowElements("foo", "select", "option", "div", "b").AllowElements(func(name, attrs) string { return "div" }, "input").AllowWithoutAttributes("input").DisallowTextIn("foo").ToFactory()
	assertRoundTripAndBalanced(mappedFromInput, "<foo><select><option>safe<input>kept<b>shown</b></select>", ("<foo><select><option>safe<div></div>kept<b>shown</b></option>" + "</select></foo>"))
}

func TestSelectContentAtTheNestingLimitRoundTrips(t *testing.T) {
	names := []string{"div", "select", "svg", "ul", "li", "b"}
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).ToFactory()
	inners := []string{"<select>x</select>", "<select><svg>x</svg></select>", "<select><li>x</li></select>", "<select><ul><li>x</li></ul></select>", "<select><b>x</b></select>", "<select><div>x</div></select>", "<select><b>x</b></select>y"}
	for _, inner := range inners {
		for _, depth := range []int{252, 253, 254, 255, 256} {
			var label string = ((inner + " at depth ") + jToString(depth))
			var input string = nest(inner, depth)
			var out string = p.Sanitize(input)
			var again string = p.Sanitize(out)
			assertEqMsg(t, label, again, out)
			assertEqMsg(t, label, parseAsBrowser(again), parseAsBrowser(out))
			assertTrueMsg(t, label, strings.Contains(out, "x"))
			// PORT-MANUAL(Unhandled): primary: = 254
		}
	}
}

func TestFreeWrappersApplyUnderEveryOtherContainer(t *testing.T) {
	names := []string{"ul", "ol", "li", "select", "option", "optgroup", "table", "tbody", "tr", "td", "th", "span", "u", "var", "video", "tt", "div", "p", "b"}
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).ToFactory()
	cases := [][]string{{"<ul><option>x", "<ul><li><select><option>x</option></select></li></ul>"}, {"<ul><optgroup>x", "<ul><li><select><optgroup>x</optgroup></select></li></ul>"}, {"<span><option>x", "<span><select><option>x</option></select></span>"}, {"<u><optgroup>x", "<u><select><optgroup>x</optgroup></select></u>"}, {"<var><li>x", "<var><ul><li>x</li></ul></var>"}, {"<video><li>x", "<video><ul><li>x</li></ul></video>"}, {"<table><th><option>x", ("<table><tbody><tr><th><select><option>x</option></select></th></tr>" + "</tbody></table>")}, {"<table><td>x<option>y", ("<table><tbody><tr><td>x<select><option>y</option></select></td>" + "</tr></tbody></table>")}, {"<ul><li>x</li><option>y", "<ul><li>x</li><li><select><option>y</option></select></li></ul>"}, {"<div><option>x", "<div><select><option>x</option></select></div>"}, {"<u><li>x", "<u><ul><li>x</li></ul></u>"}, {"<ul><li>x", "<ul><li>x</li></ul>"}, {"<select><option>x", "<select><option>x</option></select>"}, {"<select><optgroup><option>x", "<select><optgroup><option>x</option></optgroup></select>"}, {"<table><tr><td>x", "<table><tbody><tr><td>x</td></tr></tbody></table>"}}
	for _, c := range cases {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
	}
	var noTable *PolicyFactory = NewPolicyBuilder().AllowElements("select", "option", "optgroup", "p", "b", "div", "ul", "li").AllowWithoutAttributes("select", "option", "optgroup", "p", "b", "div", "ul", "li").ToFactory()
	dropped := [][]string{{"<table><th><option>tail", "<select><option>tail</option></select>"}, {"<table><th><optgroup>tail", "<select><optgroup>tail</optgroup></select>"}, {"<table><tr><td><optgroup>a</optgroup><option>b", "<select><optgroup>a</optgroup><option>b</option></select>"}, {"<td><optgroup>tail", "<select><optgroup>tail</optgroup></select>"}, {"<table><td><ul><optgroup>x", "<ul><li><select><optgroup>x</optgroup></select></li></ul>"}}
	for _, c := range dropped {
		assertRoundTripAndBalanced(noTable, (c)[0], (c)[1])
	}
	var noCell *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "select", "option", "optgroup").AllowWithoutAttributes("table", "tbody", "tr", "td", "select", "option", "optgroup").ToFactory()
	droppedCell := [][]string{{"<table><th><option>tail", ("<table><tbody><tr></tr></tbody></table>" + "<select><option>tail</option></select>")}, {"<table><th><optgroup>tail", ("<table><tbody><tr></tr></tbody></table>" + "<select><optgroup>tail</optgroup></select>")}, {"<table><caption><option>tail", "<table></table><select><option>tail</option></select>"}, {"<table><td><table><th><option>tail", ("<table><tbody><tr><td><table><tbody><tr></tr></tbody></table>" + "<select><option>tail</option></select></td></tr></tbody></table>")}, {"<table><th><option>a</option></th><td>b", (("<table><tbody><tr></tr></tbody></table>" + "<select><option>a</option></select>") + "<table><tbody><tr><td>b</td></tr></tbody></table>")}, {"<table><th><option>a</th>b", ("<table><tbody><tr></tr></tbody></table>" + "<select><option>a</option></select>b")}, {"<table><th><p><option>a</p></th>b", ("<table><tbody><tr></tr></tbody></table>" + "<select><option>a</option></select>b")}, {"<table><th><b><i><optgroup>a", ("<table><tbody><tr></tr></tbody></table>" + "<select><optgroup>a</optgroup></select>")}, {"<table><th><template><option>a", ("<table><tbody><tr></tr></tbody></table>" + "<select><option>a</option></select>")}}
	for _, c := range droppedCell {
		assertRoundTripAndBalanced(noCell, (c)[0], (c)[1])
		parent, found := browserParentOf(noCell.Sanitize((c)[0]), "select")
		assertTrueMsg(t, ((c)[0] + " -> " + parent), found && (parent == "" || parent == "td"))
	}
	names3 := []string{"table", "tbody", "tr", "td", "select", "option", "div", "b"}
	var noCellDiv *PolicyFactory = NewPolicyBuilder().AllowElements(names3).AllowWithoutAttributes(names3).ToFactory()
	around := [][]string{{"<div><table><th><option>x", ("<div><table><tbody><tr></tr></tbody></table>" + "<select><option>x</option></select></div>")}, {"<table><th><b><option>x</b>y</th>z", ("<table><tbody><tr></tr></tbody></table>" + "<b><select><option>x</option></select></b>yz")}, {"<table><tr><option>x</option></tr><tr><td>y", (("<table><tbody><tr></tr></tbody></table>" + "<select><option>x</option></select>") + "<table><tbody><tr><td>y</td></tr></tbody></table>")}}
	for _, c := range around {
		assertRoundTripAndBalanced(noCellDiv, (c)[0], (c)[1])
	}
	parent, found := browserParentOf(noCellDiv.Sanitize("<div><table><th><option>x"), "select")
	assertTrueMsg(t, "select missing from the browser tree", found)
	assertEq(t, parent, "div")
	var withLinks *PolicyFactory = p.And(NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowStandardUrlProtocols().AllowWithoutAttributes("a").ToFactory())
	assertRoundTripAndBalanced(withLinks, ("<span><option onmouseover=alert(1)>x</option>" + "<a href=javascript:alert(1)>y</a><a href=https://e/>z</a></span>"), ("<span><select><option>x</option><a>y</a>" + "<a href=\"https://e/\">z</a></select></span>"))
	hostile := [][]string{{("<span><option onmouseover=alert(1)>x</option>" + "<a href=javascript:alert(1)>y</a></span>"), "<span><select><option>x</option>y</select></span>"}, {"<var><li onclick=alert(1)><img src=x onerror=alert(1)>x", "<var><ul><li>x</li></ul></var>"}, {("<table><th><option>x</option></th></tr></table>" + "<script>alert(1)</script>y"), ("<table><tbody><tr><th><select><option>x</option></select></th>" + "</tr></tbody></table>y")}, {"<u><option>x<style>*{}</style>y", "<u><select><option>x*{}y</option></select></u>"}}
	for _, c := range hostile {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
		assertFalseMsg(t, (c)[0], strings.Contains(p.Sanitize((c)[0]), "alert"))
	}
}

func TestOptionUnderDroppedTemplateGetsItsSelect(t *testing.T) {
	names := []string{"u", "table", "tbody", "tr", "td", "select", "option", "optgroup"}
	var noTemplate *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).ToFactory()
	dropped := [][]string{{"<u><template><option>x", "<u><select><option>x</option></select></u>"}, {"<u><template><optgroup>x", "<u><select><optgroup>x</optgroup></select></u>"}, {"<table><template><option>x", "<table></table><select><option>x</option></select>"}, {"<table><tr><template><option>x", ("<table><tbody><tr></tr></tbody></table>" + "<select><option>x</option></select>")}, {"<table><td><template><option>x", ("<table><tbody><tr><td><select><option>x</option></select></td></tr>" + "</tbody></table>")}, {"<table><template><option>a</option></template><tr><td>b", ("<table></table><select><option>a</option></select>" + "<table><tbody><tr><td>b</td></tr></tbody></table>")}, {"<u><template><option onclick=alert(1)>x<script>alert(1)</script>y", "<u><select><option>xalert(1)y</option></select></u>"}, {"<table><template><option>x<img src=x onerror=alert(1)>", "<table></table><select><option>x</option></select>"}}
	for _, c := range dropped {
		assertRoundTripAndBalanced(noTemplate, (c)[0], (c)[1])
		var out string = noTemplate.Sanitize((c)[0])
		assertFalseMsg(t, out, (((strings.Contains(out, "<script") || strings.Contains(out, "onclick")) || strings.Contains(out, "onerror")) || strings.Contains(out, "<img")))
		parent, found := browserParentOf(out, "select")
		assertTrueMsg(t, ((c)[0] + " -> " + parent), found && (parent == "" || parent == "td" || parent == "u"))
	}
	// PORT-MANUAL(Unhandled): anonymous class: ElementPolicy
}

func TestListItemStartClosesTheOpenItemThroughFormatting(t *testing.T) {
	names := []string{"ul", "ol", "li", "b", "i", "a", "span", "div", "p", "h1", "form", "table", "tbody", "tr", "td", "template"}
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).AllowAttributes("href").OnElements("a").AllowStandardUrlProtocols().ToFactory()
	faithful := [][]string{{"<ul><li><b>x<li>y", "<ul><li><b>x</b></li><li><b>y</b></li></ul>"}, {"<ul><li><b><i>x<li>y", "<ul><li><b><i>x</i></b></li><li><b><i>y</i></b></li></ul>"}, {"<ul><li><b>x<li>y<li>z", "<ul><li><b>x</b></li><li><b>y</b></li><li><b>z</b></li></ul>"}, {"<ol><li><b>x<li>y</b>z", "<ol><li><b>x</b></li><li><b>y</b>z</li></ol>"}, {"<ul><li><div>d<li>y", "<ul><li><div>d</div></li><li>y</li></ul>"}, {"<ul><li><p>p<li>y", "<ul><li><p>p</p></li><li>y</li></ul>"}, {"<ul><li><span>s<li>y", "<ul><li><span>s</span></li><li>y</li></ul>"}, {"<ul><li><b>x<div>d<li>y", "<ul><li><b>x<div>d</div></b></li><li><b>y</b></li></ul>"}, {"<ul><li><b>x</b><li>y", "<ul><li><b>x</b></li><li>y</li></ul>"}, {"<ul><li>x<li>y", "<ul><li>x</li><li>y</li></ul>"}, {"<ul><li><b>x<ul><li>y", "<ul><li><b>x<ul><li>y</li></ul></b></li></ul>"}}
	for _, c := range faithful {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
		assertEqMsg(t, (c)[0], parseAsBrowser((c)[1]), parseAsBrowser((c)[0]))
	}
	hostile := [][]string{{"<ul><li><a href=javascript:alert(1)>x<li>y", "<ul><li><a>x</a></li><li><a>y</a></li></ul>"}, {"<ul><li><b onmouseover=alert(1)>x<li>y", "<ul><li><b>x</b></li><li><b>y</b></li></ul>"}, {"<ul><li><a href=\"https://e/\">x<li>y", "<ul><li><a href=\"https://e/\">x</a></li><li><a>y</a></li></ul>"}}
	for _, c := range hostile {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
		assertFalseMsg(t, (c)[0], strings.Contains(p.Sanitize((c)[0]), "alert"))
	}
	assertRoundTripAndBalanced(p, "<ul><li><b>x<li><script>alert(1)</script>y", "<ul><li><b>x</b></li><li><b>y</b></li></ul>")
	barriers := [][]string{{"<ul><li><h1>h<li>y", "<ul><li><h1>h<ul><li>y</li></ul></h1></li></ul>"}, {"<ul><li><form>f<li>y", "<ul><li><form>f<ul><li>y</li></ul></form></li></ul>"}, {"<ul><li><template><li>y", "<ul><li><template><ul><li>y</li></ul></template></li></ul>"}}
	for _, c := range barriers {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
	}
	assertRoundTripAndBalanced(p, "<ul><li><b>x<table><li>y", "<ul><li><b>x<table></table></b></li><li><b>y</b></li></ul>")
	rawNames := []string{"ul", "li", "em", "span", "textarea", "style", "x-y", "textArea"}
	var raw *PolicyFactory = NewPolicyBuilder().AllowElements(rawNames).AllowWithoutAttributes(rawNames).AllowTextIn("style", "textarea").ToFactory()
	rawText := [][]string{{"<span><li><em>x<li><textarea>tail", ("<span><ul><li><em>x</em></li><li><textarea>tail</textarea></li>" + "</ul></span>")}, {"<span><li><em>x<li><style>tail", ("<span><ul><li><em>x</em></li><li><style>tail</style></li></ul>" + "</span>")}, {"<span><li><em>x<li><textarea>tail</textarea>after", ("<span><ul><li><em>x</em></li><li><textarea>tail</textarea>" + "<em>after</em></li></ul></span>")}, {"<span><li><em>x<li><textArea>tail", ("<span><ul><li><em>x</em></li><li><textArea>tail</textArea></li>" + "</ul></span>")}, {"<span><li><em>x<li><x-y><textArea>tail", ("<span><ul><li><em>x</em></li><li><x-y><textArea>tail</textArea>" + "</x-y></li></ul></span>")}, {"<span><li><em>x<li><textArea><x-y>tail", ("<span><ul><li><em>x</em></li><li><textArea><x-y>tail</x-y>" + "</textArea></li></ul></span>")}, {("<span><li><em>x<li><textarea>&lt;/textarea&gt;&lt;img src=x " + "onerror=alert(1)&gt;"), (("<span><ul><li><em>x</em></li><li><textarea>&lt;/textarea&gt;" + "&lt;img src&#61;x onerror&#61;alert(1)&gt;</textarea></li></ul>") + "</span>")}, {("<span><li><em>x<li><style>&lt;/style&gt;&lt;script&gt;alert(1)" + "&lt;/script&gt;"), ("<span><ul><li><em>x</em></li><li><style>&lt;/style&gt;&lt;script" + "&gt;alert(1)&lt;/script&gt;</style></li></ul></span>")}}
	for _, c := range rawText {
		assertRoundTripAndBalanced(raw, (c)[0], (c)[1])
		var out string = raw.Sanitize((c)[0])
		assertFalseMsg(t, out, (strings.Contains(out, "<img") || strings.Contains(out, "<script")))
	}
	assertRoundTripAndBalanced(raw, "<ul><li><em>x<li><textarea>tail</textarea>after", ("<ul><li><em>x</em></li><li><textarea>tail</textarea>" + "<em>after</em></li></ul>"))
	assertEq(t, parseAsBrowser(("<ul><li><em>x</em></li><li><textarea>tail</textarea>" + "<em>after</em></li></ul>")), parseAsBrowser("<ul><li><em>x<li><textarea>tail</textarea>after"))
	listRaw := []string{"ul", "ol", "li", "b", "style", "script"}
	var listRawPolicy *PolicyFactory = NewPolicyBuilder().AllowElements(listRaw).AllowWithoutAttributes(listRaw).AllowTextIn("style", "script").ToFactory()
	bareList := [][]string{{"<ul><li><b>x<li>y</li><style>s</style>", "<ul><li><b>x</b></li><li><b>y</b></li><style>s</style></ul>"}, {"<ol><li><b>x<li>y</li><script>t</script>", "<ol><li><b>x</b></li><li><b>y</b></li><script>t</script></ol>"}}
	for _, c := range bareList {
		assertRoundTripAndBalanced(listRawPolicy, (c)[0], (c)[1])
		assertEqMsg(t, (c)[0], parseAsBrowser((c)[1]), parseAsBrowser((c)[0]))
	}
	var manyItems *jStringBuilder = jStringBuilderOf("<ul>")
	for i := 0; i < 400; i++ {
		manyItems.Append("<li><b>")
	}
	var amplified string = Sanitizers.Blocks.And(Sanitizers.Formatting).Sanitize(manyItems.String())
	assertTrue(t, (len(amplified) < (manyItems.Len() * 8)))
	var itemsOnly *PolicyFactory = NewPolicyBuilder().AllowElements("li", "div", "b").AllowWithoutAttributes("li", "div", "b").ToFactory()
	assertRoundTripAndBalanced(itemsOnly, "<li><div><h1><li>", "<li><div></div></li><li></li>")
	assertRoundTripAndBalanced(itemsOnly, "<li><div><template><li>", "<li><div></div></li><li></li>")
	dialogNames := []string{"ul", "li", "dialog", "b"}
	var dialogs *PolicyFactory = NewPolicyBuilder().AllowElements(dialogNames).AllowWithoutAttributes(dialogNames).ToFactory()
	assertRoundTripAndBalanced(dialogs, "<ul><li><dialog>d<li>y", "<ul><li><dialog>d</dialog></li><li>y</li></ul>")
	assertEq(t, parseAsBrowser("<ul><li><dialog>d</dialog></li><li>y</li></ul>"), parseAsBrowser("<ul><li><dialog>d<li>y"))
	selectNames := []string{"select", "option", "ul", "li"}
	var selects *PolicyFactory = NewPolicyBuilder().AllowElements(selectNames).AllowWithoutAttributes(selectNames).ToFactory()
	assertRoundTripAndBalanced(selects, "<select>x<li>y", "<select>x</select><ul><li>y</li></ul>")
	assertRoundTripAndBalanced(selects, "<select><option>x<li>y", "<select><option>x<ul><li>y</li></ul></option></select>")
	var blocksFormatting *PolicyFactory = Sanitizers.Blocks.And(Sanitizers.Formatting)
	assertRoundTripAndBalanced(blocksFormatting, "<math><b>x</math><li>y<li>z", "<b>x</b><ul><li><b>y</b></li><li><b>z</b></li></ul>")
	assertRoundTripAndBalanced(blocksFormatting, "<ul><li><b>x<li>y</li></ul>after", "<ul><li><b>x</b></li><li><b>y</b></li></ul><b>after</b>")
	assertRoundTripAndBalanced(Sanitizers.Blocks, "<ul><li><b>x<li>y<li>z", "<ul><li>x</li><li>y</li><li>z</li></ul>")
}

func TestListItemStartKeepsSelectAndForeignOutputContexts(t *testing.T) {
	var droppedSelect *PolicyFactory = NewPolicyBuilder().AllowElements("ul", "li", "script").AllowWithoutAttributes("ul", "li", "script").AllowTextIn("script").ToFactory()
	assertRoundTripAndBalanced(droppedSelect, "<li><optgroup><li><script><hr>", "<ul><li><ul><li><script></script>&lt;hr&gt;</li></ul></li></ul>")
	var foreignRaw *PolicyFactory = NewPolicyBuilder().AllowElements("ul", "li", "u", "label", "svg", "script", "style").AllowWithoutAttributes("ul", "li", "u", "label", "svg", "script", "style").AllowTextIn("script", "style").ToFactory()
	var hostile string = "<li><u><Svg><li><script></col><img src=x onerror=alert(1)></script>"
	var escaped string = ("<ul><li><u><svg><ul><li><script>&lt;/col&gt;&lt;img src&#61;x " + "onerror&#61;alert(1)&gt;</script></li></ul></svg></u></li></ul>")
	assertRoundTripAndBalanced(foreignRaw, hostile, escaped)
	assertFalse(t, strings.Contains(foreignRaw.Sanitize(hostile), "<img"))
	assertRoundTripAndBalanced(foreignRaw, "<li><label><svg><li><svg></svg><style></ul>", ("<ul><li><label><svg><ul><li><svg></svg><style>&lt;/ul&gt;</style>" + "</li></ul></svg></label></li></ul>"))
	var itemsAndOptions *PolicyFactory = NewPolicyBuilder().AllowElements("li", "option").AllowWithoutAttributes("li", "option").ToFactory()
	assertRoundTripAndBalanced(itemsAndOptions, "<ul><option></select><strong><textArea><li>", "<li><option></option><li></li></li>")
}

func TestTablePartUnderDroppedTemplateGetsItsTable(t *testing.T) {
	tables := [][]string{{"<template><ul><math><caption>TEXT", "<table><caption>TEXT</caption></table>"}, {"<template><ul><svg><caption>TEXT", "<table><caption>TEXT</caption></table>"}, {"<template><ul><math><colgroup>TEXT", "<table><colgroup></colgroup></table>TEXT"}, {"<template><caption>TEXT", "<table><caption>TEXT</caption></table>"}, {"<template><caption>TEXT</caption></template>after", "<table><caption>TEXT</caption></table>after"}, {"<div><template><caption>TEXT", "<table><caption>TEXT</caption></table>"}, {"<template><ul><math><td>TEXT", "<table><tbody><tr><td>TEXT</td></tr></tbody></table>"}, {"<template><caption><script>alert(1)</script>TEXT", "<table><caption>TEXT</caption></table>"}, {("<template><ul><math><caption onclick=alert(1)>TEXT" + "<img src=x onerror=alert(1)>"), "<table><caption>TEXT</caption></table>"}}
	for _, c := range tables {
		assertRoundTripAndBalanced(Sanitizers.Tables, (c)[0], (c)[1])
	}
	inTable := [][]string{{"<table><colgroup><template><caption>x", ("<table><colgroup></colgroup></table>" + "<table><caption>x</caption></table>")}, {"<template><col>x", "<table><colgroup><col /></colgroup></table>x"}, {"<template><ul><math><col>x", "<table><colgroup><col /></colgroup></table>x"}, {("<template><colgroup onclick=alert(1)><col onclick=alert(1)>" + "<script>alert(1)</script>x"), "<table><colgroup><col /></colgroup></table>x"}}
	for _, c := range inTable {
		assertRoundTripAndBalanced(Sanitizers.Tables, (c)[0], (c)[1])
		assertFalseMsg(t, (c)[0], strings.Contains(Sanitizers.Tables.Sanitize((c)[0]), "alert"))
	}
	var noTemplateText *PolicyFactory = NewPolicyBuilder().AllowElements("table", "caption", "colgroup", "col").DisallowTextIn("template").ToFactory()
	assertEq(t, noTemplateText.Sanitize("<template><caption>TEXT</caption></template>"), noTemplateText.Sanitize("<caption>TEXT</caption>"))
	assertRoundTripAndBalanced(noTemplateText, "<template><caption>TEXT</caption></template>", "<table><caption>TEXT</caption></table>")
	inCell := []string{"<table><tr><td><template><caption>x", "<table><tbody><template><colgroup>x"}
	for _, c := range inCell {
		assertEqMsg(t, c, Sanitizers.Tables.Sanitize(Sanitizers.Tables.Sanitize(c)), Sanitizers.Tables.Sanitize(strings.ReplaceAll(c, "<template>", "")))
	}
	assertRoundTripAndBalanced(Sanitizers.Tables, "<u><template><caption>TEXT", "<table><caption>TEXT</caption></table>")
	assertRoundTripAndBalanced(Sanitizers.Tables, "<u><template><colgroup>TEXT", "<table><colgroup></colgroup></table>TEXT")
	var noCaption *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tr", "td", "u").ToFactory()
	assertEq(t, noCaption.Sanitize("<template><caption>x"), noCaption.Sanitize("<caption>x"))
	assertRoundTripAndBalanced(noCaption, "<template><caption>x", "<table></table>x")
	assertRoundTripAndBalanced(Sanitizers.Blocks.And(Sanitizers.Tables), "<template><ul><math><caption>TEXT", "<ul><li></li></ul><table><caption>TEXT</caption></table>")
	var withTemplate *PolicyFactory = NewPolicyBuilder().AllowElements("table", "caption", "colgroup", "template").ToFactory()
	assertRoundTripAndBalanced(withTemplate, "<template><caption>TEXT</caption></template>", "<template><caption>TEXT</caption></template>")
	assertEq(t, parseAsBrowser(withTemplate.Sanitize("<template><caption>TEXT</caption></template>")), parseAsBrowser("<template><caption>TEXT</caption></template>"))
}

func TestForeignRootContentDoesNotGetTheListsImpliedItem(t *testing.T) {
	names := []string{"ul", "ol", "li", "svg", "math", "textarea", "a", "mi", "mtext", "table", "tbody", "tr", "td", "b", "p", "div", "span", "foreignObject", "desc", "path", "select"}
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).ToFactory()
	faithful := []string{"<ul><svg><textarea>x</textarea></svg></ul>", "<ul><svg><a>x</a></svg></ul>", "<ul><math><mi>x</mi></math></ul>", "<ul><svg><tbody>D</tbody></svg></ul>", "<ul><svg>x</svg></ul>", "<ul><math>x</math></ul>", "<ol><svg><textarea>x</textarea></svg></ol>", "<ul><li>a</li><svg><textarea>x</textarea></svg></ul>", "<div><ul><svg><textarea>x</textarea></svg></ul></div>", "<ul><svg><desc>x</desc></svg></ul>", "<ul><svg><foreignObject>x</foreignObject></svg></ul>", "<ul><svg><foreignObject><li>x</li></foreignObject></svg></ul>", ("<ul><svg><foreignObject><p>a</p><div>b</div></foreignObject></svg>" + "</ul>"), "<ol><math><mtext>x</mtext></math></ol>", "<ul><math><mi>x</mi>y</math></ul>", "<ul><svg><a>x</a>y</svg></ul>", "<ul><svg><tr><td>x</td></tr></svg></ul>", "<ul><svg><select>x</select></svg></ul>", "<p><svg><a>x</a></svg>y</p>", "<a><svg><a>x</a></svg></a>", "<table><tbody><tr><td>a<svg>x</svg>b</td></tr></tbody></table>", "<select><svg>x</svg></select>"}
	for _, c := range faithful {
		assertRoundTripAndBalanced(p, c, c)
	}
	assertForeignInOutput(t, p, "<ul><svg><textarea>x</textarea><a>y</a></svg></ul>", []string{"textarea", "a"})
	assertForeignInOutput(t, p, "<ul><math><mi>x</mi><mtext>y</mtext></math></ul>", []string{"mi", "mtext"})
	assertForeignInOutput(t, p, "<ul><svg><tr><td>x</td></tr></svg></ul>", []string{"tr", "td"})
	unclosed := [][]string{{"<ul><svg><tbody>D", "<ul><svg><tbody>D</tbody></svg></ul>"}, {"<svg><tbody>D", "<svg><tbody>D</tbody></svg>"}, {"<ul><svg><foreignObject><p>a<div>b", ("<ul><svg><foreignObject><p>a</p><div>b</div></foreignObject></svg>" + "</ul>")}}
	for _, c := range unclosed {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
		assertEqMsg(t, (c)[0], parseAsBrowserWithNamespaces((c)[1]), parseAsBrowserWithNamespaces((c)[0]))
	}
	assertRoundTripAndBalanced(p, "<ul><svg>x</svg>y</ul>", "<ul><svg>x</svg><li>y</li></ul>")
	assertRoundTripAndBalanced(p, "<ul><svg><tbody>D</tbody>E</svg>F</ul>", "<ul><svg><tbody>D</tbody>E</svg><li>F</li></ul>")
	hostile := [][]string{{"<ul><svg><a href=javascript:alert(1)>x</a></svg></ul>", "<ul><svg><a>x</a></svg></ul>"}, {"<ul><svg onload=alert(1)><a>x</a></svg></ul>", "<ul><svg><a>x</a></svg></ul>"}, {"<ul><math><mi onclick=alert(1)>x</mi></math></ul>", "<ul><math><mi>x</mi></math></ul>"}, {("<ul><svg><foreignObject><iframe src=javascript:alert(1)></iframe>" + "x</foreignObject></svg></ul>"), "<ul><svg><foreignObject>x</foreignObject></svg></ul>"}, {("<ul><svg><textarea><b onmouseover=alert(1)>x</b></textarea></svg>" + "</ul>"), ("<ul><svg><textarea>&lt;b onmouseover&#61;alert(1)&gt;x&lt;/b&gt;" + "</textarea></svg></ul>")}}
	for _, c := range hostile {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
		assertFalseMsg(t, (c)[0], strings.Contains(p.Sanitize((c)[0]), "alert(1)>"))
	}
	assertRoundTripAndBalanced(p, "<ul><svg><a>x</a><img src=x onerror=alert(1)>y</svg></ul>", "<ul><svg><a>x</a><li>y</li></svg></ul>")
	var noTbodyText *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).DisallowTextIn("tbody").ToFactory()
	assertEq(t, noTbodyText.Sanitize("<svg><tbody>D"), "<svg><tbody></tbody></svg>")
	assertEq(t, noTbodyText.Sanitize("<ul><svg><tbody>D"), "<ul><svg><tbody></tbody></svg></ul>")
	assertEq(t, p.Sanitize("<table><tbody>D"), "<table><tbody></tbody></table>D")
	withStyle := []string{"ul", "li", "svg", "style"}
	var style *PolicyFactory = NewPolicyBuilder().AllowElements(withStyle).AllowWithoutAttributes(withStyle).ToFactory()
	assertEq(t, style.Sanitize("<svg><style>*{color:red}</style>"), "<svg><style></style></svg>")
	assertEq(t, style.Sanitize("<ul><svg><style>*{}</style></svg></ul>"), "<ul><svg><style></style></svg></ul>")
	noTbody := []string{"ul", "li", "svg", "b"}
	var dropTbody *PolicyFactory = NewPolicyBuilder().AllowElements(noTbody).AllowWithoutAttributes(noTbody).ToFactory()
	assertRoundTripAndBalanced(dropTbody, "<ul><svg><tbody>D", "<ul><svg>D</svg></ul>")
	noSvg := []string{"ul", "li", "a", "textarea"}
	var dropSvg *PolicyFactory = NewPolicyBuilder().AllowElements(noSvg).AllowWithoutAttributes(noSvg).ToFactory()
	assertRoundTripAndBalanced(dropSvg, "<ul><svg><textarea>x</textarea></svg></ul>", "<ul><li><textarea>x</textarea></li></ul>")
	assertRoundTripAndBalanced(dropSvg, "<ul><svg>x</svg></ul>", "<ul><li>x</li></ul>")
	var discarded []string
	// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
}

func TestForeignRootBoundaryFollowsBreakouts(t *testing.T) {
	names := []string{"a", "svg", "div", "p", "span", "b", "li", "ul", "foreignObject", "math", "option", "select"}
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).AllowAttributes("href").OnElements("a").AllowStandardUrlProtocols().ToFactory()
	breakouts := [][]string{{("<a href=\"https://good/\"><svg><div>x<a href=\"https://evil/\">" + "click</a></div></svg></a>"), ("<a href=\"https://good/\"><svg><div>x</div></svg></a>" + "<a href=\"https://evil/\">click</a>")}, {("<a href=\"https://good/\"><svg><p>x<a href=\"https://evil/\">" + "click</a></p></svg></a>"), ("<a href=\"https://good/\"><svg><p>x</p></svg></a>" + "<a href=\"https://evil/\">click</a>")}, {("<a href=\"https://good/\"><svg><span>x<a href=\"https://evil/\">" + "click</a></span></svg></a>"), ("<a href=\"https://good/\"><svg><span>x</span></svg></a>" + "<a href=\"https://evil/\">click</a>")}, {("<a href=\"https://good/\"><svg><b>x<a href=\"https://evil/\">" + "click</a></b></svg></a>"), ("<a href=\"https://good/\"><svg><b>x</b></svg></a>" + "<b><a href=\"https://evil/\">click</a></b>")}, {"<p><svg><div>x", "<p><svg></svg></p><div>x</div>"}}
	for _, c := range breakouts {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
	}
	faithful := []string{"<a><svg><foreignObject><b>x<a>y</a></b></foreignObject></svg></a>", "<a><svg><foreignObject><p>x<a>y</a></p></foreignObject></svg></a>", ("<ul><svg><foreignObject><p>a<svg></svg></p><div>b</div>" + "</foreignObject></svg></ul>")}
	for _, c := range faithful {
		assertRoundTripAndBalanced(p, c, c)
	}
	assertRoundTripAndBalanced(p, "<ul><svg><foreignObject><p>a<svg><div>b", ("<ul><svg><foreignObject><p>a<svg></svg></p><div>b</div>" + "</foreignObject></svg></ul>"))
	assertEq(t, parseAsBrowserWithNamespaces(p.Sanitize("<ul><svg><foreignObject><p>a<svg><div>b")), parseAsBrowserWithNamespaces("<ul><svg><foreignObject><p>a<svg><div>b"))
	nested := []string{("<ul><svg><foreignObject><svg><div>b</div></svg></foreignObject>" + "</svg></ul>"), ("<ul><svg><foreignObject><b>x</b><svg><div>y</div></svg>" + "</foreignObject></svg></ul>")}
	for _, c := range nested {
		assertRoundTripAndBalanced(p, c, c)
	}
	options := [][]string{{"<svg><option>x</option></svg>", "<svg><option>x</option></svg>"}, {"<ul><svg><option>x</option></svg></ul>", "<ul><svg><option>x</option></svg></ul>"}, {"<ul><svg><foreignObject><b><option>x", ("<ul><svg><foreignObject><b><select><option>x</option></select></b>" + "</foreignObject></svg></ul>")}}
	for _, c := range options {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
	}
	assertForeignInOutput(t, p, "<ul><svg><option>x</option></svg></ul>", []string{"option"})
	assertTrue(t, parseAsBrowserWithNamespaces(p.Sanitize("<ul><svg><foreignObject><b><option>x")).Contains("<select>"))
}

func TestTablePartUnderDroppedIntegrationPointStaysForeign(t *testing.T) {
	names := []string{"svg", "math", "tbody", "table", "a", "textarea", "tr", "td", "mtext", "ul", "li"}
	var p *PolicyFactory = NewPolicyBuilder().AllowElements(names).AllowWithoutAttributes(names).ToFactory()
	cases := [][]string{{("<svg><foreignObject><tbody></tbody></foreignObject><a>x</a>" + "<textarea>&lt;b&gt;y&lt;/b&gt;</textarea></svg>"), ("<svg><tbody></tbody><a>x</a><textarea>&lt;b&gt;y&lt;/b&gt;" + "</textarea></svg>")}, {"<math><mi><tbody>x</tbody></mi><mtext>y</mtext></math>", "<math><tbody>x</tbody><mtext>y</mtext></math>"}, {("<svg><foreignObject><tr><td>x</td></tr></foreignObject><a>y</a>" + "</svg>"), "<svg><tr><td>x</td></tr><a>y</a></svg>"}, {("<ul><svg><foreignObject><tbody>D</tbody></foreignObject></svg>" + "</ul>"), "<ul><svg><tbody>D</tbody></svg></ul>"}}
	for _, c := range cases {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
		assertForeignInOutput(t, p, (c)[0], foreignNamesIn((c)[1]))
	}
	names2 := []string{"ul", "li", "svg", "tbody", "tr", "td", "a", "textarea", "section", "label"}
	var q *PolicyFactory = NewPolicyBuilder().AllowElements(names2).AllowWithoutAttributes(names2).ToFactory()
	siblings := [][]string{{("<ul><svg><foreignObject><tbody>x</tbody></foreignObject><a>y</a>" + "</svg></ul>"), "<ul><svg><tbody>x</tbody><a>y</a></svg></ul>"}, {("<ul><svg><foreignObject><tr><td>x</td></tr></foreignObject>" + "<textarea>&lt;b&gt;z&lt;/b&gt;</textarea></svg></ul>"), ("<ul><svg><tr><td>x</td></tr><textarea>&lt;b&gt;z&lt;/b&gt;" + "</textarea></svg></ul>")}, {("<svg><foreignObject><section><tbody>x</tbody></section>" + "</foreignObject><a>y</a></svg>"), "<svg><section><tbody>x</tbody></section><a>y</a></svg>"}, {("<svg><foreignObject><label><tr><td>x</td></tr></label>" + "</foreignObject><a>y</a></svg>"), "<svg><label><tr><td>x</td></tr></label><a>y</a></svg>"}, {("<ul><svg><foreignObject><tbody></tbody></foreignObject>" + "<textarea>&lt;img src=x onerror=alert(1)&gt;</textarea></svg></ul>"), ("<ul><svg><tbody></tbody><textarea>&lt;img src&#61;x onerror&#61;" + "alert(1)&gt;</textarea></svg></ul>")}, {("<ul><svg><foreignObject><textarea>x</textarea></foreignObject>" + "<a>y</a></svg></ul>"), "<ul><svg><textarea>x</textarea><a>y</a></svg></ul>"}, {("<ul><svg><foreignObject><tbody><a>y</a></tbody></foreignObject>" + "</svg></ul>"), "<ul><svg><tbody><a>y</a></tbody></svg></ul>"}, {("<svg><tbody><foreignObject><tbody>x</tbody><a>y</a></foreignObject>" + "</svg>"), "<svg><tbody><tbody>x</tbody></tbody><a>y</a></svg>"}}
	for _, c := range siblings {
		assertRoundTripAndBalanced(q, (c)[0], (c)[1])
		assertForeignInOutput(t, q, (c)[0], foreignNamesIn((c)[1]))
		assertFalseMsg(t, (c)[0], strings.Contains(q.Sanitize((c)[0]), "<img"))
	}
	var r *PolicyFactory = NewPolicyBuilder().AllowElements("ul", "li", "svg", "tbody", "option", "select").AllowWithoutAttributes("ul", "li", "svg", "tbody", "option", "select").ToFactory()
	assertRoundTripAndBalanced(r, ("<ul><svg><foreignObject><tbody><option>x</option></tbody>" + "</foreignObject></svg></ul>"), "<ul><svg><tbody><option>x</option></tbody></svg></ul>")
	assertForeignInOutput(t, r, ("<ul><svg><foreignObject><tbody><option>x</option></tbody>" + "</foreignObject></svg></ul>"), []string{"tbody", "option"})
}

func TestOnlyTablePartsKeepTextAsForeignElements(t *testing.T) {
	var tables HtmlElementTables = HtmlElementTables.Get()
	var relaxed []string
	for i, n := 0, tables.NElementTypes(); i < n; i++ {
		if tables.CanContainPlainText(i) {
			continue
		}
		var name string = tables.CanonNameForIndex(i)
		for _, root := range []string{"svg", "math"} {
			var p *PolicyFactory = NewPolicyBuilder().AllowElements(root, name).AllowWithoutAttributes(root, name).ToFactory()
			var out string = p.Sanitize((((((((("<" + root) + "><") + name) + ">D</") + name) + "></") + root) + ">"))
			if strings.HasPrefix(out, (((("<" + root) + "><") + name) + ">D")) {
				jAdd(&relaxed, ((root + ":") + name))
			}
		}
	}
	assertEq(t, relaxed, []string{"svg:colgroup", "math:colgroup", "svg:tbody", "math:tbody", "svg:tfoot", "math:tfoot", "svg:thead", "math:thead", "svg:tr", "math:tr"})
}

func TestChildrenOfADroppedForeignRootBesideATableAreKept(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tfoot", "tr", "td", "colgroup", "col", "o:p", "foo", "b", "div").ToFactory()
	var before string = "<table><tbody><tr></tr></tbody></table>"
	var after string = "<table><tbody><tr><td>y</td></tr></tbody></table>"
	cases := [][]string{{"<table><tr><svg><o:p>x</o:p></svg><td>y", ((before + "<o:p>x</o:p>") + after)}, {"<table><tr><math><foo>x</foo></math><td>y", ((before + "<foo>x</foo>") + after)}, {"<table><tr><svg><g><foo>x</foo></g></svg><td>y", ((before + "<foo>x</foo>") + after)}, {"<table><tr><svg><foo>x</foo></svg><b>q</b><td>y", ((before + "<foo>x</foo><b>q</b>") + after)}, {"<table><tr><svg><foo><b>x</b></foo></svg><td>y", ((before + "<foo><b>x</b></foo>") + after)}, {"<table><tr><svg><foo>x", (before + "<foo>x</foo>")}, {"<table><svg><o:p>tail", "<table></table><o:p>tail</o:p>"}, {"<table><tfoot><svg><o:p>tail</o:p></svg><tr><td>y", ("<table><tfoot></tfoot></table><o:p>tail</o:p>" + "<table><tfoot><tr><td>y</td></tr></tfoot></table>")}, {"<table><tr><svg><o:p onclick=alert(1)>x</o:p></svg><td>y", ((before + "<o:p>x</o:p>") + after)}}
	for _, c := range cases {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
	}
	var renamed *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "o:p", "div").AllowElements(func(name, attrs) string { return "div" }, "svg").ToFactory()
	assertRoundTripAndBalanced(renamed, "<table><tr><svg><o:p>x</o:p></svg><td>y", ((before + "<div><o:p>x</o:p></div>") + after))
	var kept *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "svg", "foo", "b").ToFactory()
	assertRoundTripAndBalanced(kept, "<table><tr><svg><foo>x</foo></svg><td>y", ((before + "<svg><foo>x</foo></svg>") + after))
}

func TestCellTextOfADroppedTableInAnIntegrationPointIsKept(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "foreignObject", "desc", "math", "mtext", "form", "tbody", "tr", "td", "p", "b", "div").ToFactory()
	cases := [][]string{{"<svg><foreignObject><table><form><tr><td>y</td></tr></table>", "<svg><foreignObject><form>y</form></foreignObject></svg>"}, {"<svg><foreignObject><table><form>y<tr><td>z", "<svg><foreignObject><form>yz</form></foreignObject></svg>"}, {"<svg><foreignObject><table><tbody><form><tr><td>y", "<svg><foreignObject><form>y</form></foreignObject></svg>"}, {"<svg><foreignObject><table><tr><form><td>y</td></tr></table>z", "<svg><foreignObject><form>yz</form></foreignObject></svg>"}, {"<svg><desc><table><form><tr><td>y", "<svg><desc><form>y</form></desc></svg>"}, {"<math><mtext><table><form><tr><td>y</td></tr></table>", "<math><mtext><form>y</form></mtext></math>"}, {("<svg><foreignObject><table><form><tr><td>y</td></tr></table>" + "</foreignObject></svg><p>after</p>"), ("<svg><foreignObject><form>y</form></foreignObject></svg>" + "<p>after</p>")}, {("<svg><foreignObject><table><form action=x onsubmit=alert(1)>" + "<tr><td><p>para</p></td></tr></table>"), ("<svg><foreignObject><form><p>para</p></form></foreignObject>" + "</svg>")}}
	for _, c := range cases {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
	}
	assertRoundTripAndBalanced(p, "<div><table><form><tr><td>y</td></tr></table>", "<div><form><tbody><tr><td>y</td></tr></tbody></form></div>")
	var tables *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "foreignObject", "table", "form", "tbody", "tr", "td").ToFactory()
	var input string = ("<svg><foreignObject><table><form><tr><td>y</td></tr>" + "</table>")
	var out string = ("<svg><foreignObject><table><form></form><tbody><tr><td>y" + "</td></tr></tbody></table></foreignObject></svg>")
	assertRoundTripAndBalanced(tables, input, out)
	assertEqMsg(t, input, parseAsBrowser(out), parseAsBrowser(input))
}

func TestTextAfterDroppedTableWithIgnoredSecondFormIsKept(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "foreignObject", "math", "mtext", "form", "tr", "td", "p", "b").AllowAttributes("id").OnElements("form").ToFactory()
	cases := [][]string{{("<svg><foreignObject><table><form id=a><tr><form id=r>" + "<td>y</td></tr></table>z"), ("<svg><foreignObject><form id=\"a\">yz</form>" + "</foreignObject></svg>")}, {("<math><mtext><table><form id=a><tr><form id=r>" + "<td>y</td></tr></table>z"), "<math><mtext><form id=\"a\">yz</form></mtext></math>"}, {("<svg><foreignObject><table><form id=a><tr><form id=r></form>" + "<td>y</td></tr></table>z"), ("<svg><foreignObject><form id=\"a\"></form>yz" + "</foreignObject></svg>")}, {((("<svg><foreignObject><table><form id=a onsubmit=alert(1)>" + "<tr><form id=r onclick=alert(1)><td>") + "<p onclick=alert(1)>y<img src=x onerror=alert(1)></p>") + "</td></tr></table>z<script>alert(1)</script>"), ("<svg><foreignObject><form id=\"a\"><p>y</p>z</form>" + "</foreignObject></svg>")}, {("<svg><foreignObject><table><form id=a><tr><form id=r>" + "<td><b>y</b></td></tr></table>z"), ("<svg><foreignObject><form id=\"a\"><b>y</b>z</form>" + "</foreignObject></svg>")}}
	for _, c := range cases {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
		assertFalseMsg(t, (c)[0], strings.Contains(p.Sanitize((c)[0]), "alert"))
	}
}

func TestIgnoredSecondFormDoesNotExposeDroppedTableParts(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "foreignObject", "desc", "math", "mtext", "form", "tbody", "tr", "td", "p", "b", "div").DisallowTextIn("form").ToFactory()
	cases := [][]string{{("<svg><foreignObject><table><form><table></form><form><thead>" + "<tr><td>tail</td></tr></thead></table>z"), "<svg><foreignObject><form></form></foreignObject></svg>"}, {("<table><template><form><p><math><label><caption><mtext>" + "<form><mtext><td>tail"), ("<form><p><math><mtext><mtext>tail</mtext></mtext></math>" + "</p></form>")}}
	for _, c := range cases {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
	}
}

func TestFormattingIsNotResumedAroundAWrapperImpliedForTheNextTag(t *testing.T) {
	var blocks *PolicyFactory = Sanitizers.Blocks.And(Sanitizers.Formatting)
	published := [][]string{{"<math><b>x</math><li>y</li>", "<b>x</b><ul><li><b>y</b></li></ul>"}, {"<math><b>x</math><li>y</li><li>z</li>", "<b>x</b><ul><li><b>y</b></li><li><b>z</b></li></ul>"}, {"<math><i><b>x</math><li>y", "<i><b>x</b></i><ul><li><i><b>y</b></i></li></ul>"}, {"<math><b onclick=alert(1)>x</math><li onclick=alert(1)>y", "<b>x</b><ul><li><b>y</b></li></ul>"}, {"<ol><li><b>x</li><li>y</li></ol>", "<ol><li><b>x</b></li><li><b>y</b></li></ol>"}}
	for _, c := range published {
		assertRoundTripAndBalanced(blocks, (c)[0], (c)[1])
	}
	assertEq(t, parseAsBrowser(blocks.Sanitize("<ol><li><b>x</li><li>y</li></ol>")), parseAsBrowser("<ol><li><b>x</li><li>y</li></ol>"))
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "math", "foo", "b", "i", "ul", "li", "dt", "p", "select", "option", "hr", "table", "tbody", "tr", "td").ToFactory()
	cases := [][]string{{"<svg><b></svg><li>x", "<svg><b></b></svg><ul><li><b>x</b></li></ul>"}, {"<foo><b>x</foo><li>y", "<foo><b>x</b></foo><ul><li><b>y</b></li></ul>"}, {"<ul><li><b>x</li><li>y", "<ul><li><b>x</b></li><li><b>y</b></li></ul>"}, {"<foo><b>x</foo><option>y", "<foo><b>x</b></foo><select><option><b>y</b></option></select>"}, {"<foo><b>x</foo><td>y", ("<foo><b>x</b></foo>" + "<table><tbody><tr><td><b>y</b></td></tr></tbody></table>")}, {"<foo><b>x</foo><p>y</p>z", "<foo><b>x</b></foo><b><p>y</p>z</b>"}, {"<foo><b>x</foo><dt>y", "<foo><b>x</b></foo><b><dt>y</dt></b>"}, {"<foo><b><i>x</foo>y<hr>z", "<foo><b><i>x</i></b></foo><b><i>y<hr />z</i></b>"}, {"<b><foo>x</foo></b><li>y", "<b><foo>x</foo></b><ul><li>y</li></ul>"}}
	for _, c := range cases {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
	}
	for _, input := range []string{"<ul><li><b>x</li><li>y", "<foo><b><i>x</foo>y<hr>z"} {
		assertEq(t, parseAsBrowser(p.Sanitize(input)), parseAsBrowser(input))
	}
}

func TestRecognizedTagsAfterARunOfUnrecognizedTagsAreLinear(t *testing.T) {
	var p *PolicyFactory = Sanitizers.Blocks.And(Sanitizers.Formatting).And(Sanitizers.Links).And(Sanitizers.Tables)
	var n int = 200000
	var unknowns string = stringRepeatedTimes("<foo>", n)
	var items string = (unknowns + jToString(stringRepeatedTimes("<li>", n)))
	assertEqMsg(t, "list items after unknown tags", func() string { return p.Sanitize(items) }, (("<ul>" + jToString(stringRepeatedTimes("<li></li>", n))) + "</ul>"))
	var options string = (stringRepeatedTimes("<my-widget>", n) + jToString(stringRepeatedTimes("<option>x</option>", n)))
	assertEqMsg(t, "options after unknown tags", func() string { return p.Sanitize(options) }, stringRepeatedTimes("x", n))
	var inputPolicy *PolicyFactory = NewPolicyBuilder().AllowElements("input").AllowWithoutAttributes("input").ToFactory()
	var inputs string = (unknowns + jToString(stringRepeatedTimes("<input>", n)))
	assertEqMsg(t, "select-exit starts after unknown tags", func() string { return inputPolicy.Sanitize(inputs) }, stringRepeatedTimes("<input />", n))
	var forms *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "form", "select", "option").ToFactory()
	assertRoundTripAndBalanced(forms, (jToString(stringRepeatedTimes("<foo>", 300)) + "<table><form>x<tr><td>y"), ("<table><form></form></table>x" + "<table><tbody><tr><td>y</td></tr></tbody></table>"))
	assertRoundTripAndBalanced(forms, (jToString(stringRepeatedTimes("<foo>", 300)) + "<table><tr><td><select><form>x</form></select></td></tr></table>"), ("<table><tbody><tr><td><select><form>x</form></select></td></tr>" + "</tbody></table>"))
}

func TestRetiredImpliedTableFormKeepsItsTextPolicy(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "form").DisallowTextIn("form").ToFactory()
	var tableAndEmptyForm string = "<table><tbody><form></form></tbody></table>"
	cases := [][]string{{"<tbody><form>B", tableAndEmptyForm}, {"<tr><form>B", "<table><tbody><tr><form></form></tr></tbody></table>"}, {"<colgroup><form>B", "<table><form></form></table>"}, {"<thead><form>B", "<table><form></form></table>"}, {"<tfoot><form>B", "<table><form></form></table>"}, {"<caption><form>B", "<table><form></form></table>"}, {"<th><form>B", "<table><tbody><tr><form></form></tr></tbody></table>"}, {"<td><form>B", "<table><tbody><tr><td><form></form></td></tr></tbody></table>"}, {"<tbody><form><p>B", tableAndEmptyForm}, {"<tbody><form><my-widget>B", tableAndEmptyForm}, {"<tbody><form>B</form>C", (tableAndEmptyForm + "C")}, {"<tbody><form>B</tbody>C", tableAndEmptyForm}, {(("<tbody><form action=javascript:alert(1) onsubmit=alert(2)>" + "B<script>alert(3)</script><img src=x onerror=alert(4)>") + "&lt;img src=x onerror=alert(5)&gt;"), tableAndEmptyForm}, {"<table><tbody><form>B", (tableAndEmptyForm + "B")}}
	for _, c := range cases {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
		assertFalseMsg(t, (c)[0], strings.Contains(p.Sanitize((c)[0]), "alert"))
	}
	var droppedForm *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td").DisallowTextIn("form").ToFactory()
	assertRoundTripAndBalanced(droppedForm, "<tbody><form>B", "<table><tbody></tbody></table>")
	assertRoundTripAndBalanced(droppedForm, "<tbody><form>B</form>C", "<table><tbody></tbody></table>C")
	var discarded []string
	// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
}

func TestRetiredImpliedTableFormUsesTheNearestOutputTextPolicy(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "form", "template", "b", "div", "p", "select", "option", "object", "svg").DisallowTextIn("form").ToFactory()
	var prefix string = "<table><tbody><form></form></tbody></table>"
	cases := [][]string{{"<tbody><form><b>B</b>C", (prefix + "<b>B</b>")}, {"<tbody><form>B<b>x</b></form>C", (prefix + "<b>x</b>C")}, {"<tbody><form>B<b>x</form>y</b>C", (prefix + "<b>xy</b>C")}, {"<tbody><form><template><b>B</b></template>C", ("<table><tbody><form></form><template><b>B</b></template>" + "</tbody></table>")}, {"<tbody><form><template><form>B</form>C</template>D", ("<table><tbody><form></form><template><form></form>C</template>" + "</tbody></table>")}, {"<tbody><form><b>B</form>C</b>D", (prefix + "<b>BC</b>D")}, {"<tbody><form>B<svg></form></svg>D", (prefix + "<svg></svg>D")}, {"<tbody><form>A<table></form>B</table>C", (prefix + "<table></table>")}, {"<tbody><form>A<table><tr><td></form>B</td></tr></table>C", (prefix + "<table><tbody><tr><td>B</td></tr></tbody></table>")}, {"<tbody><form>A<my-widget><object></form>B</object>C", (prefix + "<object>B</object>")}, {"<b><tbody><form>B</b>C", (("<b>" + prefix) + "B</b>")}, {"<select><tbody><form>B</select>C", (("<select>" + prefix) + "BC</select>")}, {"<template><tbody><form>B</template>C", (("<template>" + prefix) + "B</template>C")}, {"<div><tbody><form>B</div>C</div>D", (("<div>" + prefix) + "</div>CD")}}
	for _, c := range cases {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
	}
	var droppedTemplate *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "form").DisallowTextIn("form").ToFactory()
	assertRoundTripAndBalanced(droppedTemplate, "<tbody><form><template>B</template>C", prefix)
	var textAllowed *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "form").ToFactory()
	assertRoundTripAndBalanced(textAllowed, "<tbody><form>B", (prefix + "B"))
	var droppedAncestor *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "form", "b").DisallowTextIn("form").ToFactory()
	assertRoundTripAndBalanced(droppedAncestor, "<b><div><tbody><form>A</div>B</b>C", (("<b>" + prefix) + "AB</b>C"))
	assertRoundTripAndBalanced(droppedAncestor, "<select><tbody><form>B</select>C", (prefix + "BC"))
	assertRoundTripAndBalanced(droppedAncestor, "<select><tbody></select><form>B</form>C", (prefix + "C"))
	assertRoundTripAndBalanced(droppedAncestor, "<select><tbody><input><form>B</form>C", "<table><tbody></tbody></table><form></form>C")
	assertRoundTripAndBalanced(droppedAncestor, "<select><tbody><select><form>B</form>C", "<table><tbody></tbody></table><form></form>C")
	assertRoundTripAndBalanced(droppedAncestor, "<template><tbody><form>B</template>C", (prefix + "BC"))
}

func TestRetiredImpliedTableFormTextIsLinear(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td", "form").DisallowTextIn("form").ToFactory()
	var n int = 600000
	var input string = ("<tbody><form>B" + jToString(stringRepeatedTimes("<zz>t", n)))
	assertEq(t, func() string { return p.Sanitize(input) }, "<table><tbody><form></form></tbody></table>")
}

func TestTablePartTextFollowsTheGateOfWhereItLands(t *testing.T) {
	var base *PolicyBuilder = NewPolicyBuilder().AllowElements("svg", "foreignObject", "desc", "math", "mtext", "form", "tbody", "tr", "td", "p", "b", "div")
	var noTextInForms *PolicyFactory = base.DisallowTextIn("form").ToFactory()
	var issueInput string = "<ul><mtext><option><Svg></select><FORM><td>hidden"
	cases := [][]string{{issueInput, ("<mtext><svg></svg><form><tbody><tr><td></td></tr></tbody>" + "</form></mtext>")}, {"<form><td>hidden", "<form><tbody><tr><td></td></tr></tbody></form>"}, {"<form><td><b>shown</b>hidden", "<form><tbody><tr><td><b>shown</b></td></tr></tbody></form>"}, {"<form><svg><tbody>shown</tbody></svg>hidden", "<form><svg><tbody>shown</tbody></svg></form>"}, {"<svg><foreignObject><table><form><tr><td>y", "<svg><foreignObject><form></form></foreignObject></svg>"}, {"<svg><foreignObject><table><form><tr><td><p>y</p>z", "<svg><foreignObject><form><p>y</p></form></foreignObject></svg>"}, {"<math><mtext><table><form><tr><td>y</td></tr></table>", "<math><mtext><form></form></mtext></math>"}, {"<svg><foreignObject><table><form><tr><td><b>y</b>", "<svg><foreignObject><form><b>y</b></form></foreignObject></svg>"}, {"<div><table><form><tr><td>y", "<div><form><tbody><tr><td></td></tr></tbody></form></div>"}, {"<form>y<b>z</b></form>", "<form><b>z</b></form>"}, {"<th>tail", "<tbody><tr></tr></tbody>tail"}, {"<tr><hr><foreignObject>tail", "<tbody><tr></tr></tbody><foreignObject>tail</foreignObject>"}}
	for _, c := range cases {
		assertRoundTripAndBalanced(noTextInForms, (c)[0], (c)[1])
	}
	assertEq(t, textOf(parseAsBrowser(noTextInForms.Sanitize(issueInput))), "")
	assertEq(t, textOf(parseAsBrowser(noTextInForms.Sanitize("<form><td><b>shown</b>hidden"))), "shown")
	var physicalTable *PolicyFactory = NewPolicyBuilder().AllowElements("form", "table", "tbody", "tr", "td").DisallowTextIn("form").ToFactory()
	assertRoundTripAndBalanced(physicalTable, "<form><table><td>shown</td></table>hidden", "<form><table><tbody><tr><td>shown</td></tr></tbody></table></form>")
	var renamed *PolicyFactory = NewPolicyBuilder().AllowElements("form", "tbody", "tr", "td", "div").AllowElements(func(name, attrs) string { return "div" }, "table").AllowAttributes("id").OnElements("form").ToFactory()
	assertRoundTripAndBalanced(renamed, "<table><form id=a></form><tr><td>y</td></tr></table>", "<div><form id=\"a\"></form>y</div>")
	var noTextInCells *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "foreignObject", "form", "tbody", "tr", "td", "div").DisallowTextIn("td").ToFactory()
	assertRoundTripAndBalanced(noTextInCells, "<svg><foreignObject><table><form><tr><td>y", "<svg><foreignObject><form></form></foreignObject></svg>")
	assertRoundTripAndBalanced(noTextInCells, "<div><table><form><tr><td>y", "<div><form><tbody><tr><td></td></tr></tbody></form></div>")
	assertRoundTripAndBalanced(noTextInCells, "<template><form><tbody><form>tail", "<form><tbody></tbody>tail</form>")
	var renamedPart *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowElements(func(name, attrs) string { return "div" }, "td").ToFactory()
	assertRoundTripAndBalanced(renamedPart, "<td>shown", "<div>shown</div>")
}

func TestQueuedFormattingIsForgottenByItsEndTagOrByANewLink(t *testing.T) {
	var blocks *PolicyFactory = Sanitizers.Blocks.And(Sanitizers.Formatting)
	assertRoundTripAndBalanced(blocks, "<math><b>x</math></b><li>y</li>", "<b>x</b><ul><li>y</li></ul>")
	assertRoundTripAndBalanced(blocks, "<math><b>x</math><li>y</li></b>z", "<b>x</b><ul><li><b>y</b></li><li>z</li></ul>")
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("foo", "b", "i", "div", "p", "ul", "li", "a").AllowAttributes("href").OnElements("a").AllowStandardUrlProtocols().ToFactory()
	cases := [][]string{{"<foo><b>x</foo></b>y", "<foo><b>x</b></foo>y"}, {"<div><b>x</div></b><p>y</p>", "<div><b>x</b></div><p>y</p>"}, {"<foo><a href=x>x</foo><li><a href=y>y</a>z", ("<foo><a href=\"x\">x</a></foo><ul><li><a href=\"y\">y</a>z</li>" + "</ul>")}, {"<foo><b>x</foo></i>y", "<foo><b>x</b></foo><b>y</b>"}}
	for _, c := range cases {
		assertRoundTripAndBalanced(p, (c)[0], (c)[1])
	}
	for _, input := range []string{"<foo><b>x</foo></b>y", "<div><b>x</div></b><p>y</p>"} {
		assertEqMsg(t, input, parseAsBrowser(p.Sanitize(input)), parseAsBrowser(input))
	}
}
