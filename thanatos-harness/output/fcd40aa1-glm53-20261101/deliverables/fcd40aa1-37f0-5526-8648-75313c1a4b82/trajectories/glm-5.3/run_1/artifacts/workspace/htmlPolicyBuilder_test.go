package sanitize

import (
	"regexp"
	"strings"
	"testing"
)
var EXAMPLE string = strings.Join([]string{
	"<h1 id='foo'>Header</h1>",
	"<p onclick='alert(42)'>Paragraph 1<script>evil()</script></p>",
	"<p><a href='java\x00script:bad()'>Click</a> <a href='foo.html'>me</a> <a href='http://outside.org/'>out</a></p>",
	"<p><img src=canary.png alt=local-canary><img src='http://canaries.org/canary.png'></p>",
	"<p><b style=font-size:bigger>Fancy</b> with <i><b>soupy</i> tags</b>.",
	"<p style='color: expression(foo()); text-align: center;",
	"          /* direction: ltr */; font-weight: bold'>Stylish Para 1</p>",
	"<p style='color: red; font-weight; expression(foo());",
	"          direction: rtl; font-weight: bold'>Stylish Para 2</p>",
	"",
}, "\n")

func TestGloballyDoesNotWidenAnExplicitStylingSchema(t *testing.T) {
	var colorOnly CssSchema = jCssSchemaOf([]string{"color"}...)
	var css string = "color:red;font-weight:bold;width:10px"
	var globallyFirst *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").Globally().allowStylingWithSchema(colorOnly).ToFactory()
	assertEq(t, globallyFirst.Sanitize((("<div style=\"" + css) + "\">x</div>")), "<div style=\"color:red\">x</div>")
	var stylingFirst *PolicyFactory = NewPolicyBuilder().AllowElements("div").allowStylingWithSchema(colorOnly).AllowAttributes("style").Globally().ToFactory()
	assertEq(t, stylingFirst.Sanitize((("<div style=\"" + css) + "\">x</div>")), "<div style=\"color:red\">x</div>")
}

func TestGloballyStillInstallsADefaultStylingSchema(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").Globally().ToFactory()
	assertEq(t, p.Sanitize("<div style=\"color:red;position:fixed\">x</div>"), "<div style=\"color:red\">x</div>")
}

func TestTwoExplicitStylingSchemasStillUnion(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").OnElements("div").allowStylingWithSchema(jCssSchemaOf([]string{"color"}...)).allowStylingWithSchema(jCssSchemaOf([]string{"font-weight"}...)).ToFactory()
	assertEq(t, p.Sanitize("<div style=\"color:red;font-weight:bold;width:10px\">x</div>"), "<div style=\"color:red;font-weight:bold\">x</div>")
}

func TestTextFilter(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder()), strings.Join([]string{
	"Header",
	"Paragraph 1",
	"Click me out",
	"",
	"Fancy with soupy tags.",
	"Stylish Para 1",
	"Stylish Para 2",
	"",
}, "\n"))
}

func TestCannedFormattingTagFilter(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowCommonInlineFormattingElements()), strings.Join([]string{
	"Header",
	"Paragraph 1",
	"Click me out",
	"",
	"<b>Fancy</b> with <i><b>soupy</b></i><b> tags</b>.",
	"Stylish Para 1",
	"Stylish Para 2",
	"",
}, "\n"))
}

func TestCannedFormattingTagFilterNoItalics(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowCommonInlineFormattingElements().DisallowElements("I")), strings.Join([]string{
	"Header",
	"Paragraph 1",
	"Click me out",
	"",
	"<b>Fancy</b> with <b>soupy</b><b> tags</b>.",
	"Stylish Para 1",
	"Stylish Para 2",
	"",
}, "\n"))
}

func TestSimpleTagFilter(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowElements("h1", "i")), strings.Join([]string{
	"<h1>Header</h1>",
	"Paragraph 1",
	"Click me out",
	"",
	"Fancy with <i>soupy</i> tags.",
	"Stylish Para 1",
	"Stylish Para 2",
	"",
}, "\n"))
}

func TestLinksAllowed(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a")), strings.Join([]string{
	"Header",
	"Paragraph 1",
	"Click <a href=\"foo.html\">me</a> out",
	"",
	"Fancy with soupy tags.",
	"Stylish Para 1",
	"Stylish Para 2",
	"",
}, "\n"))
}

func TestExternalLinksAllowed(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowElements("a").AllowStandardUrlProtocols().AllowAttributes("href").OnElements("a")), strings.Join([]string{
	"Header",
	"Paragraph 1",
	"Click <a href=\"foo.html\">me</a> <a href=\"http://outside.org/\">out</a>",
	"",
	"Fancy with soupy tags.",
	"Stylish Para 1",
	"Stylish Para 2",
	"",
}, "\n"))
}

func TestLinksWithNofollow(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").RequireRelNofollowOnLinks()), strings.Join([]string{
	"Header",
	"Paragraph 1",
	"Click <a href=\"foo.html\" rel=\"nofollow\">me</a> out",
	"",
	"Fancy with soupy tags.",
	"Stylish Para 1",
	"Stylish Para 2",
	"",
}, "\n"))
}

func TestLinksWithNofollowAlreadyPresent(t *testing.T) {
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").RequireRelNofollowOnLinks(), "html <a href='/' rel='nofollow'>link</a>"), "html <a href=\"/\" rel=\"nofollow\">link</a>")
}

func TestImagesAllowed(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowElements("img").AllowAttributes("src", "alt").OnElements("img").AllowUrlProtocols("https")), strings.Join([]string{
	"Header",
	"Paragraph 1",
	"Click me out",
	"<img src=\"canary.png\" alt=\"local-canary\" />",
	"Fancy with soupy tags.",
	"Stylish Para 1",
	"Stylish Para 2",
	"",
}, "\n"))
}

func TestStyleFiltering(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowCommonInlineFormattingElements().AllowCommonBlockElements().allowStyling().AllowStandardUrlProtocols()), strings.Join([]string{
	"<h1>Header</h1>",
	"<p>Paragraph 1</p>",
	"<p>Click me out</p>",
	"<p></p>",
	"<p><b>Fancy</b> with <i><b>soupy</b></i><b> tags</b>.",
	"</p><p style=\"text-align:center;font-weight:bold\">Stylish Para 1</p>",
	"<p style=\"color:red;direction:rtl;font-weight:bold\">Stylish Para 2</p>",
	"",
}, "\n"))
}

func TestSpecificStyleFilterung(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowCommonInlineFormattingElements().AllowCommonBlockElements().allowStylingWithSchema(jCssSchemaOf([]string{"color", "text-align", "font-size"}...)).AllowStandardUrlProtocols()), strings.Join([]string{
	"<h1>Header</h1>",
	"<p>Paragraph 1</p>",
	"<p>Click me out</p>",
	"<p></p>",
	"<p><b>Fancy</b> with <i><b>soupy</b></i><b> tags</b>.",
	"</p><p style=\"text-align:center\">Stylish Para 1</p>",
	"<p style=\"color:red\">Stylish Para 2</p>",
	"",
}, "\n"))
}

func TestCustomPropertyStyleFiltering(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowCommonInlineFormattingElements().AllowCommonBlockElements().allowStylingWithSchema(jCssSchemaOfMap([]CssPropertyEntry{jCssPropertyEntry("text-align", jCssProperty(0, jSetOf("center"), jEmptyMap()))})).AllowStandardUrlProtocols()), strings.Join([]string{
	"<h1>Header</h1>",
	"<p>Paragraph 1</p>",
	"<p>Click me out</p>",
	"<p></p>",
	"<p><b>Fancy</b> with <i><b>soupy</b></i><b> tags</b>.",
	"</p><p style=\"text-align:center\">Stylish Para 1</p>",
	"<p>Stylish Para 2</p>",
	"",
}, "\n"))
}

func TestUnionStyleFiltering(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowCommonInlineFormattingElements().AllowCommonBlockElements().allowStylingWithSchema(jCssSchemaOf([]string{"color", "text-align"}...)).allowStylingWithSchema(jCssSchemaOf([]string{"font-size"}...)).AllowStandardUrlProtocols()), strings.Join([]string{
	"<h1>Header</h1>",
	"<p>Paragraph 1</p>",
	"<p>Click me out</p>",
	"<p></p>",
	"<p><b>Fancy</b> with <i><b>soupy</b></i><b> tags</b>.",
	"</p><p style=\"text-align:center\">Stylish Para 1</p>",
	"<p style=\"color:red\">Stylish Para 2</p>",
	"",
}, "\n"))
}

func TestCustomPropertyStyleFilteringDisallowed(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowCommonInlineFormattingElements().AllowCommonBlockElements().allowStylingWithSchema(jCssSchemaOfMap([]CssPropertyEntry{jCssPropertyEntry("text-align", jCssProperty(0, jSetOf("left", "right"), jEmptyMap()))})).AllowStandardUrlProtocols()), strings.Join([]string{
	"<h1>Header</h1>",
	"<p>Paragraph 1</p>",
	"<p>Click me out</p>",
	"<p></p>",
	"<p><b>Fancy</b> with <i><b>soupy</b></i><b> tags</b>.",
	"</p><p>Stylish Para 1</p>",
	"<p>Stylish Para 2</p>",
	"",
}, "\n"))
}

func TestElementTransforming(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowElements("h1", "p", "div").AllowElements(func(elementName, attrs) {
		attrs.Add("class")
		attrs.Add(("header-" + jToString(elementName)))
		return "div"
	}, "h1")), strings.Join([]string{
	"<div class=\"header-h1\">Header</div>",
	"<p>Paragraph 1</p>",
	"<p>Click me out</p>",
	"<p></p>",
	"<p>Fancy with soupy tags.",
	"</p><p>Stylish Para 1</p>",
	"<p>Stylish Para 2</p>",
	"",
}, "\n"))
}

func TestBodyTransforming(t *testing.T) {
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements(func(elementName, attrs) string { return "div" }, "body").AllowElements("div"), "<body>foo</body>"), "<div>foo</div>")
}

func TestAllowUrlProtocols(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowElements("img").AllowAttributes("src", "alt").OnElements("img").AllowUrlProtocols("http")), strings.Join([]string{
	"Header",
	"Paragraph 1",
	"Click me out",
	"<img src=\"canary.png\" alt=\"local-canary\" /><img src=\"http://canaries.org/canary.png\" />",
	"Fancy with soupy tags.",
	"Stylish Para 1",
	"Stylish Para 2",
	"",
}, "\n"))
}

func TestDisallowUrlProtocols(t *testing.T) {
	assertEq(t, applyToExample(t, NewPolicyBuilder().AllowElements("img").AllowAttributes("src", "alt").OnElements("img").AllowUrlProtocols("http", "https").DisallowUrlProtocols("http")), strings.Join([]string{
	"Header",
	"Paragraph 1",
	"Click me out",
	"<img src=\"canary.png\" alt=\"local-canary\" />",
	"Fancy with soupy tags.",
	"Stylish Para 1",
	"Stylish Para 2",
	"",
}, "\n"))
}

func TestPossibleFalloutFromIssue5(t *testing.T) {
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowUrlProtocols("http"), "<a href='javascript:alert(1337)//:http'>Bad</a>"), "Bad")
}

func TestTextInOption(t *testing.T) {
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("select", "option"), "<select>\x0a  <option>1</option>\x0a  <option>2</option>\x0a</select>"), "<select><option>1</option><option>2</option></select>")
}

func TestEntities(t *testing.T) {
	assertEq(t, apply(t, NewPolicyBuilder(), ("(Foo)&nbsp;(Bar)&diams;&#9830;&#x2666;&#X2666;(Baz)"+"𔠴&#x14834;&#x014834;(Boo)")), ("(Foo) (Bar)♦♦♦♦(Baz)" + "&#x14834;&#x14834;&#x14834;(Boo)"))
}

func TestImageTag(t *testing.T) {
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("img").AllowElements(func(elementName, attrs) string { return "img" }, "image").AllowAttributes("src").OnElements("img", "image").AllowStandardUrlProtocols(), (((""+"<image src=\"http://example.com/foo.png\" />")+"<Image src=\"http://example.com/bar.png\">")+"<IMAGE>")), ((("" + "<img src=\"http://example.com/foo.png\" />") + "<img src=\"http://example.com/bar.png\" />") + "<img />"))
}

func TestImgSrcsetSyntax(t *testing.T) {
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("img").AllowAttributes("srcset").OnElements("img").AllowStandardUrlProtocols(), (((((((((((((((((((((((""+"<img srcset=\"http://example.com/foo.png\" />\x0a")+"<img srcset=\"http://example.com/foo.png 640w\" />\x0a")+"<img srcset=\"http://example.com/foo.png 48x\" />\x0a")+"<img srcset=\"http://example.com/foo.png .123x\" />\x0a")+"<img srcset=\"http://example.com/foo.png .123e2x\" />\x0a")+"<img srcset=\"http://example.com/foo.png 123.456E-1x\" />\x0a")+"<img srcset=\"http://example.com/foo.png -123x\" />\x0a")+"no float: <img srcset=\"http://example.com/foo.png -x\" />\x0a")+"no fraction: <img srcset=\"http://example.com/foo.png -.e1\" />\x0a")+"no exponent: <img srcset=\"http://example.com/foo.png -1e+x\" />\x0a")+"<img srcset=\"/big.png 64w, /little.png\" />\x0a")+"<img srcset=\" /big.png 64w , /little.png\" />\x0a")+"<img srcset=\"\x09\x09/big.png 64w\x0d\x0a,/little.png\x09\x09\" />\x0a")+"<img srcset=\"foo,bar.png\" />\x0a")+"empty: <img srcset=\"\" />\x0a")+"only space: <img srcset=\"  \" />\x0a")+"only comma: <img srcset=\",\" />\x0a")+"comma at end: <img srcset=\"foo.png ,\" />\x0a")+"comma stuck to url: <img srcset=\"bar.png,\" />\x0a")+"commas inside: <img srcset=\"foo.png,,bar.png\" />\x0a")+"double commas 1: <img srcset=\"a ,, b\" />\x0a")+"double commas 2: <img srcset=\"a , , b\" />\x0a")+"bad url: <img srcset=\"foo.png 1w, javascript:evil()\" />\x0a")), ((((((((((((((((((((((("" + "<img srcset=\"http://example.com/foo.png\" />\x0a") + "<img srcset=\"http://example.com/foo.png 640w\" />\x0a") + "<img srcset=\"http://example.com/foo.png 48x\" />\x0a") + "<img srcset=\"http://example.com/foo.png .123x\" />\x0a") + "<img srcset=\"http://example.com/foo.png .123e2x\" />\x0a") + "<img srcset=\"http://example.com/foo.png 123.456E-1x\" />\x0a") + "<img srcset=\"http://example.com/foo.png -123x\" />\x0a") + "no float: \x0a") + "no fraction: \x0a") + "no exponent: \x0a") + "<img srcset=\"/big.png 64w , /little.png\" />\x0a") + "<img srcset=\"/big.png 64w , /little.png\" />\x0a") + "<img srcset=\"/big.png 64w , /little.png\" />\x0a") + "<img srcset=\"foo%2cbar.png\" />\x0a") + "empty: \x0a") + "only space: \x0a") + "only comma: \x0a") + "comma at end: <img srcset=\"foo.png\" />\x0a") + "comma stuck to url: \x0a") + "commas inside: <img srcset=\"foo.png%2c%2cbar.png\" />\x0a") + "double commas 1: \x0a") + "double commas 2: \x0a") + "bad url: <img srcset=\"foo.png 1w\" />\x0a"))
}

func TestUrlChecksLayer(t *testing.T) {
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("img").AllowAttributes("src", "srcset").Matching(jCompile(".*OK.*")).OnElements("img").AllowStandardUrlProtocols(), (((""+"<img src=\"http://example.com/OK.png\" />\x0a")+"<img src=\"http://example.com/\" />\x0a")+"<img srcset=\"http://example.com/bar.png#OK 1w, javascript:alert%28%27OK%27%29\">")), ((("" + "<img src=\"http://example.com/OK.png\" />\x0a") + "\x0a") + "<img srcset=\"http://example.com/bar.png#OK 1w\" />"))
}

func TestMatchingAfterDisallowAttributesHasNoEffect(t *testing.T) {
	var withMatching string = apply(t, NewPolicyBuilder().AllowUrlProtocols("http", "https").AllowElements("img").AllowAttributes("src").OnElements("img").DisallowAttributes("src").Matching(jCompile(".*example.*")).OnElements("img"), "<img src=\"http://other.example/a.png\">")
	assertEqMsg(t, "the non-matching src is dropped too", withMatching, "")
}

func TestUrlProtocolGuardVetsWhatAMatchingPolicyProduces(t *testing.T) {
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("a").AllowAttributes("href").Matching(func(elementName, attributeName, value) string { return ("javascript:" + jToString(value)) }).OnElements("a").AllowUrlProtocols("http"), "<a href='/x'>x</a>"), "x")
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("a").AllowAttributes("href").Matching(func(elementName, attributeName, value) string { return ("http://example.com" + jToString(value)) }).OnElements("a").AllowUrlProtocols("http"), "<a href='/x'>x</a>"), "<a href=\"http://example.com/x\">x</a>")
}

func TestMatchingPoliciesSeeTheUrlAsWrittenBeforeTheProtocolGuard(t *testing.T) {
	var seen []string
	var record AttributePolicy = func(elementName, attributeName, value) {
		jAdd(&seen, value)
		return value
	}
	var links string = ("<a href=\" http://example.com/a&#40;b) \">x</a>" + "<a href=\"javascript:alert(1)\">y</a>")
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("a").AllowAttributes("href").Matching(record).OnElements("a").AllowUrlProtocols("http"), links), "<a href=\"http://example.com/a%28b%29\">x</a>y")
	assertEq(t, seen, []string{" http://example.com/a(b) ", "javascript:alert(1)"})
	var normalized *regexp.Regexp = jCompile("http://example\\.com/a%28b%29")
	var asWritten *regexp.Regexp = jCompile(" http://example\\.com/a\\(b\\) ")
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("a").AllowAttributes("href").Matching(normalized).OnElements("a").AllowUrlProtocols("http"), links), "xy")
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("a").AllowAttributes("href").Matching(asWritten).OnElements("a").AllowUrlProtocols("http"), links), "<a href=\"http://example.com/a%28b%29\">x</a>y")
}

func TestARewritingPolicyMustVetTheProtocolItself(t *testing.T) {
	var redirector AttributePolicy = AttributePolicyFunc(func(elementName, attributeName, url) (string, bool) {
		return ("https://example.com/go?u=" + jToString(url)), true
	})
	var links string = ("<a href=\"javascript:alert(1)\">x</a>" + "<a href=\"https://other.example/p\">y</a>")
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("a").AllowAttributes("href").Matching(redirector).OnElements("a").AllowUrlProtocols("https"), links), (("<a href=\"https://example.com/go?u&#61;javascript:alert%281%29\">x</a>" + "<a href=\"https://example.com/go?u&#61;https://other.example/p\">") + "y</a>"))
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("a").AllowAttributes("href").Matching(NewFilterUrlByProtocolAttributePolicy([]string{"https"})).Matching(redirector).OnElements("a").AllowUrlProtocols("https"), links), (("x" + "<a href=\"https://example.com/go?u&#61;https://other.example/p\">") + "y</a>"))
}

func TestStyleUrlPolicyRunsBeforeTheProtocolGuard(t *testing.T) {
	var seen []string
	var record AttributePolicy = func(elementName, attributeName, value) {
		jAdd(&seen, value)
		return value
	}
	var images CssSchema = jCssSchemaOf([]string{"background-image"}...)
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("div").AllowAttributes("style").OnElements("div").allowStylingWithSchema(images).AllowUrlsInStyles(record), (("<div style=\"background-image: url(javascript:alert%281%29)\">"+"x</div>")+"<div style=\"background-image: url(/i.png)\">y</div>")), ("<div>x</div>" + "<div style=\"background-image:url(&#39;/i.png&#39;)\">y</div>"))
	assertEq(t, seen, []string{"javascript:alert%281%29", "/i.png"})
}

func TestAnInvertedAllowRejectsOnlyTheMatchingValues(t *testing.T) {
	b := NewPolicyBuilder().AllowUrlProtocols("http", "https").
		AllowElements("img").
		AllowAttributes("src").Matching(AttributePolicyFunc(
			func(elementName, attributeName, value string) (string, bool) {
				if strings.Contains(value, "example") {
					return "", false
				}
				return value, true
			})).OnElements("img")
	assertEq(t, apply(t, b, "<img src=\"http://other.test/a.png\">"), "<img src=\"http://other.test/a.png\" />")
	assertEq(t, apply(t, b, "<img src=\"http://other.example/a.png\">"), "")
}

func TestMatchingPredicateKeepsOnlyAcceptedValues(t *testing.T) {
	isNote := func(value string) bool { return strings.HasPrefix(value, "note-") }
	var b *PolicyBuilder = NewPolicyBuilder().AllowElements("p").AllowAttributes("class").Matching(isNote).OnElements("p")
	assertEq(t, apply(t, b, "<p class=\"note-aside\">Hi</p>"), "<p class=\"note-aside\">Hi</p>")
	assertEqMsg(t, "the attribute goes, the element stays", apply(t, b, "<p class=\"warning\">Hi</p>"), "<p>Hi</p>")
}

func TestMatchingAcceptsAPredicateOverASupertypeOfString(t *testing.T) {
	// PORT-MANUAL(Unhandled): expected ';': ! = 0 ; *PolicyBuilder b = new *PolicyBuilder ( ) . allowElements (
}

func TestMatchingComparesValuesAsWrittenUnlessIgnoringCase(t *testing.T) {
	var caseSensitive *PolicyBuilder = NewPolicyBuilder().AllowElements("p").AllowAttributes("class").MatchingValues(false, "Note").OnElements("p")
	assertEq(t, apply(t, caseSensitive, "<p class=\"Note\">Hi</p>"), "<p class=\"Note\">Hi</p>")
	assertEqMsg(t, "a value that differs in case is not one of the allowed values", apply(t, caseSensitive, "<p class=\"note\">Hi</p>"), "<p>Hi</p>")
	var ignoringCase *PolicyBuilder = NewPolicyBuilder().AllowElements("p").AllowAttributes("class").MatchingValues(true, "note").OnElements("p")
	assertEqMsg(t, "ignoring case keeps the lower-cased value, not the one written", apply(t, ignoringCase, "<p class=\"Note\">Hi</p>"), "<p class=\"note\">Hi</p>")
}

func TestMatchingIgnoringCaseNeverMatchesAnUpperCaseAllowedValue(t *testing.T) {
	var b *PolicyBuilder = NewPolicyBuilder().AllowElements("p").AllowAttributes("class").MatchingValues(true, "Note").OnElements("p")
	for _, written := range []string{"Note", "note", "NOTE"} {
		assertEqMsg(t, "nothing matches the allowed value `Note`", apply(t, b, (("<p class=\""+written)+"\">Hi</p>")), "<p>Hi</p>")
	}
}

func TestAttributeNameMatchingAnEarlierValueIsNotADuplicate(t *testing.T) {
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("img").AllowAttributes("sizes", "alt", "src").OnElements("img").AllowUrlProtocols("http", "https"), ("<img sizes=\"100vw\" alt=\"src\""+" src=\"http://example.com/a.png\">")), ("<img sizes=\"100vw\" alt=\"src\"" + " src=\"http://example.com/a.png\" />"))
}

func TestRepeatedAttributeNamesStillCollapseToTheFirst(t *testing.T) {
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("img").AllowAttributes("alt").OnElements("img"), "<img alt=\"first\" ALT=\"second\" alt=\"third\">"), "<img alt=\"first\" />")
}

func TestDuplicateAttributesDoNotReachElementPolicy(t *testing.T) {
	// PORT-MANUAL(KeyError): '1'
}

func TestPreprocessors(t *testing.T) {
	var input string = ("<h1 title='foo'>one</h1> <h2>Two!</h2> <h3>three</h3>" + " <h4>Four</h4> <h5>5</h5> <h6>seis</h6>")
	var expected string = ("<h2 title=\"foo\">ONE</h2> <h3>TWO!</h3> <h4>THREE</h4>" + " <h5>FOUR</h5> <h6>5</h6> SEIS")
	// PORT-MANUAL(Unhandled): anonymous class: receiverWrapper
}

func TestPostprocessors(t *testing.T) {
	var input string = ("<h1 title='foo'>one</h1> <h2>TWO!</h2> <h3>three</h3>" + " <h4>Four</h4> <h5>5</h5> <h6>seis</h6>")
	var expected string = ("<h2 title=\"foo\">One</h2> <h3>TWO!</h3> <h4>Three</h4>" + " <h5>Four</h5> <h6>5</h6> <h7>Seis</h7>")
	// PORT-MANUAL(Unhandled): anonymous class: receiverWrapper
}

func TestBackgroundImageWithUrl(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowStandardUrlProtocols().allowStyling().AllowUrlsInStyles(IdentityAttributePolicy).AllowElements("div").ToFactory()
	var unsafeHtml string = policy.Sanitize(((((("<html><head><title>test</title></head><body>" + "<div style='") + "color: red; background-image: ") + "url(http://example.com/foo.png)") + "'>div content") + "</div></body></html>"))
	var safeHtml string = policy.Sanitize(unsafeHtml)
	var expected string = ((("<div style=\"" + "color:red;background-image:") + "url(&#39;http://example.com/foo.png&#39;)") + "\">div content</div>")
	assertEq(t, safeHtml, expected)
}

func TestCalcInStyleAttribute(t *testing.T) {
	var policy *PolicyFactory = jBErr(NewPolicyBuilder().allowStyling()).AllowElements("div").ToFactory()
	assertEq(t, policy.Sanitize(("<div style=\"width: calc(100% - 20px);" + " max-height: calc((50% - 2em) / 2)\">x</div>")), ("<div style=\"width:calc( 100% - 20px );" + "max-height:calc( ( 50% - 2em ) / 2 )\">x</div>"))
	assertEq(t, policy.Sanitize("<div style=\"width: calc(expression(alert(1)))\">x</div>"), "<div style=\"width:calc( )\">x</div>")
	assertEq(t, policy.Sanitize("<div style=\"width: calc(100% - url(//evil.org/x))\">x</div>"), "<div style=\"width:calc( 100% - )\">x</div>")
}

func TestBackgroundImageWithImageFunction(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowStandardUrlProtocols().allowStyling().AllowUrlsInStyles(IdentityAttributePolicy).AllowElements("div").ToFactory()
	var unsafeHtml string = policy.Sanitize(((((("<html><head><title>test</title></head><body>" + "<div style='") + "color: red; background-image: ") + "image(\"blue sky.png\", blue)'>") + "div content") + "</div></body></html>"))
	var safeHtml string = policy.Sanitize(unsafeHtml)
	var expected string = ((("<div style=\"" + "color:red;background-image:") + "image( url(&#39;blue%20sky.png&#39;) , blue )") + "\">div content</div>")
	assertEq(t, safeHtml, expected)
}

func TestBackgroundWithUrls(t *testing.T) {
	var builder *PolicyBuilder = NewPolicyBuilder().AllowStandardUrlProtocols().allowStyling().AllowElements("div")
	var noUrlsPolicy *PolicyFactory = builder.ToFactory()
	var urlsPolicy *PolicyFactory = jBErr(builder.AllowUrlsInStyles(IdentityAttributePolicy)).ToFactory()
	var unsafeHtml string = "<div style=\"background:&quot;//evil.org/foo.png&quot;\"></div>"
	var safeWithUrls string = "<div style=\"background:url(&#39;//evil.org/foo.png&#39;)\"></div>"
	var safeWithoutUrls string = "<div></div>"
	assertEq(t, noUrlsPolicy.Sanitize(unsafeHtml), safeWithoutUrls)
	assertEq(t, urlsPolicy.Sanitize(unsafeHtml), safeWithUrls)
}

func TestBackgroundsThatViolateGlobalUrlPolicy(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowStandardUrlProtocols().allowStyling().AllowElements("div").AllowUrlsInStyles(IdentityAttributePolicy).ToFactory()
	var unsafeHtml string = "<div style=\"background:'javascript:alert(1337)'\"></div>"
	var safeHtml string = "<div></div>"
	assertEq(t, policy.Sanitize(unsafeHtml), safeHtml)
}

func TestSpanTagFilter(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("span").AllowWithoutAttributes("span").ToFactory()
	var unsafeHtml string = policy.Sanitize("<span>test1</span>")
	var safeHtml string = policy.Sanitize(unsafeHtml)
	var expected string = "<span>test1</span>"
	assertEq(t, safeHtml, expected)
}

func TestLinkRels(t *testing.T) {
	var b *PolicyBuilder = NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowAttributes("rel").OnElements("a").AllowAttributes("target").OnElements("a").AllowStandardUrlProtocols()
	var defaultLinkPolicy *PolicyFactory = b.ToFactory()
	var externalLinkPolicy *PolicyFactory = jBErr(b.RequireRelsOnLinks("external")).ToFactory()
	var noNoFollowPolicy *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowStandardUrlProtocols().AllowAttributes("target").OnElements("a").SkipRelsOnLinks("noreferrer").ToFactory()
	var and0 *PolicyFactory = externalLinkPolicy.And(noNoFollowPolicy)
	var and1 *PolicyFactory = noNoFollowPolicy.And(externalLinkPolicy)
	var link string = "<a target=T href=http://example.com/>eg</a>"
	assertEq(t, defaultLinkPolicy.Sanitize(link), ("<a target=\"T\" href=\"http://example.com/\"" + " rel=\"noopener noreferrer\">eg</a>"))
	assertEq(t, externalLinkPolicy.Sanitize(link), ("<a target=\"T\" href=\"http://example.com/\"" + " rel=\"external noopener noreferrer\">eg</a>"))
	assertEq(t, noNoFollowPolicy.Sanitize(link), ("<a target=\"T\" href=\"http://example.com/\"" + " rel=\"noopener\">eg</a>"))
	assertEq(t, and0.Sanitize(link), ("<a target=\"T\" href=\"http://example.com/\"" + " rel=\"external noopener\">eg</a>"))
	assertEq(t, and1.Sanitize(link), ("<a target=\"T\" href=\"http://example.com/\"" + " rel=\"external noopener\">eg</a>"))
}

func TestLinkRelsWhenRelPresent(t *testing.T) {
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowAttributes("rel").OnElements("a").AllowAttributes("target").OnElements("a").AllowStandardUrlProtocols().RequireRelNofollowOnLinks().ToFactory()
	assertEq(t, pf.Sanitize("<a rel=external target=_blank href=http://example.com/>eg</a>"), (("" + "<a rel=\"external nofollow noopener noreferrer\"") + " target=\"_blank\" href=\"http://example.com/\">eg</a>"))
	assertEq(t, pf.Sanitize("<A REL=external TARGET=windowname HREF=//example.com/ >eg</A>"), (("" + "<a rel=\"external nofollow noopener noreferrer\"") + " target=\"windowname\" href=\"//example.com/\">eg</a>"))
}

func TestRelLinksWhenRelIsPartOfData(t *testing.T) {
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowAttributes("rel").OnElements("a").AllowAttributes("target").OnElements("a").AllowStandardUrlProtocols().ToFactory()
	var toSanitize string = "<a target=\"_blank\" rel=\"noopener noreferrer\" href=\"https://google.com\">test</a>"
	assertEq(t, pf.Sanitize(toSanitize), toSanitize)
}

func TestRelLinksWithDuplicateRels(t *testing.T) {
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowAttributes("rel").OnElements("a").AllowAttributes("target").OnElements("a").AllowStandardUrlProtocols().ToFactory()
	assertEq(t, pf.Sanitize("<a target=\"_blank\" rel=\"noopener noreferrer noreferrer\" href=\"https://google.com\">test</a>"), "<a target=\"_blank\" rel=\"noopener noreferrer\" href=\"https://google.com\">test</a>")
}

func TestRelLinksWithDuplicateRelsRequired(t *testing.T) {
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowAttributes("rel").OnElements("a").AllowAttributes("target").OnElements("a").AllowStandardUrlProtocols().RequireRelsOnLinks("noreferrer").ToFactory()
	assertEq(t, pf.Sanitize("<a target=\"_blank\" rel=\"noopener noreferrer noreferrer\" href=\"https://google.com\">test</a>"), "<a target=\"_blank\" rel=\"noopener noreferrer\" href=\"https://google.com\">test</a>")
}

func TestFailFastOnSpaceSeparatedStrings(t *testing.T) {
	// PORT-MANUAL(Unhandled): assertThrows: assertThrows
}

func TestEmptyDefaultLinkRelsSet(t *testing.T) {
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href", "target").OnElements("a").AllowStandardUrlProtocols().SkipRelsOnLinks("noopener", "noreferrer").ToFactory()
	assertEq(t, pf.Sanitize("<a href=\"http://example.com\" target=\"_blank\">eg</a>"), "<a href=\"http://example.com\" target=\"_blank\">eg</a>")
}

func TestRequireAndSkipRels(t *testing.T) {
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href", "target").OnElements("a").AllowStandardUrlProtocols().RequireRelsOnLinks("noreferrer").SkipRelsOnLinks("noopener", "noreferrer").ToFactory()
	assertEq(t, pf.Sanitize("<a href=\"http://example.com\" target=\"_blank\">eg</a>"), "<a href=\"http://example.com\" target=\"_blank\">eg</a>")
	assertEq(t, pf.Sanitize("<a href=\"http://example.com\" rel=noreferrer target=\"_blank\">eg</a>"), "<a href=\"http://example.com\" target=\"_blank\">eg</a>")
	assertEq(t, pf.Sanitize("<a href=\"http://example.com\" rel=noopener target=\"_blank\">eg</a>"), "<a href=\"http://example.com\" target=\"_blank\">eg</a>")
}

func TestSkipAndRequireRels(t *testing.T) {
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href", "target").OnElements("a").AllowStandardUrlProtocols().SkipRelsOnLinks("noopener", "noreferrer").RequireRelsOnLinks("noreferrer").ToFactory()
	assertEq(t, pf.Sanitize("<a href=\"http://example.com\" target=\"_blank\">eg</a>"), "<a href=\"http://example.com\" target=\"_blank\" rel=\"noreferrer\">eg</a>")
	assertEq(t, pf.Sanitize("<a href=\"http://example.com\" rel=noreferrer target=\"_blank\">eg</a>"), "<a href=\"http://example.com\" target=\"_blank\" rel=\"noreferrer\">eg</a>")
	assertEq(t, pf.Sanitize("<a href=\"http://example.com\" rel=noopener target=\"_blank\">eg</a>"), "<a href=\"http://example.com\" target=\"_blank\" rel=\"noreferrer\">eg</a>")
}

func TestOverflowWrap(t *testing.T) {
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("span").allowStylingWithSchema(jCssSchemaUnion(CssDefaultSchema, jCssSchemaOf([]string{"overflow-wrap"}...))).ToFactory()
	assertEq(t, pf.Sanitize("<span style=\"overflow-wrap: anywhere\">Something</span>"), "<span style=\"overflow-wrap:anywhere\">Something</span>")
	assertEq(t, pf.Sanitize("<span style=\"overflow-wrap: inherit\">Something</span>"), "<span style=\"overflow-wrap:inherit\">Something</span>")
	assertEq(t, pf.Sanitize("<span style=\"overflow-wrap: something\">Something</span>"), "Something")
}

func TestOverflowWrapNotAllowed(t *testing.T) {
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("span").allowStyling().ToFactory()
	assertEq(t, pf.Sanitize("<span style=\"overflow-wrap: anywhere\">Something</span>"), "Something")
}

func TestExplicitRelsSkip(t *testing.T) {
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href", "target", "rel").OnElements("a").AllowStandardUrlProtocols().SkipRelsOnLinks("noopener", "noreferrer").ToFactory()
	assertEq(t, pf.Sanitize(("<a href=\"http://example.com\" target=\"_blank\"" + " rel=\"noopener\">text</a>")), "<a href=\"http://example.com\" target=\"_blank\">text</a>")
	assertEq(t, pf.Sanitize(("<a href=\"http://example.com\" target=\"_blank\"" + " rel=\"noreferrer noopener\">text</a>")), "<a href=\"http://example.com\" target=\"_blank\">text</a>")
	assertEq(t, pf.Sanitize(("<a href=\"http://example.com\" target=\"_blank\"" + " rel=\"nofoo noopener nobar  NOREFERRER nobaz \">text</a>")), "<a href=\"http://example.com\" target=\"_blank\" rel=\"nofoo nobar nobaz\">text</a>")
}

func TestScopingExitInNoContent(t *testing.T) {
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tr", "td", "noscript").ToFactory()
	assertEq(t, pf.Sanitize("<table><tr><td>foo<noscript></table></noscript><td>bar"), "<table><tr><td>foo<noscript></noscript></td><td>bar</td></tr></table>")
}

func TestIssue80(t *testing.T) {
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tr", "td", "tbody").ToFactory()
	assertEq(t, pf.Sanitize((("<table><tbody>" + "<tr><td>td1</td><td>td2</tr>") + "<td>new line</tbody></table>")), ((("<table><tbody>" + "<tr><td>td1</td><td>td2</td></tr>") + "<tr><td>new line</td></tr>") + "</tbody></table>"))
}

func TestDirLi(t *testing.T) {
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("dir", "li", "ul").AllowAttributes("compact").OnElements("dir"), "<dir compact=\"compact\"><li>something</li></dir>"), "<dir compact=\"compact\"><li>something</li></dir>")
}

func TestDisallowTextIn(t *testing.T) {
	var sharedPolicyBuilder *PolicyBuilder = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").OnElements("div")
	var allowPolicy *PolicyFactory = sharedPolicyBuilder.ToFactory()
	assertEq(t, allowPolicy.Sanitize("<div style=\"display:node\">Some Text</div>"), "<div style=\"display:node\">Some Text</div>")
	var disallowTextPolicy *PolicyFactory = sharedPolicyBuilder.DisallowTextIn("div").ToFactory()
	assertEq(t, disallowTextPolicy.Sanitize("<div style=\"display:node\">Some Text</div>"), "<div style=\"display:node\"></div>")
}

func TestDisallowAttribute(t *testing.T) {
	var sharedPolicyBuilder *PolicyBuilder = NewPolicyBuilder().AllowElements("div", "p").AllowAttributes("style").OnElements("div", "p")
	var allowPolicy *PolicyFactory = sharedPolicyBuilder.ToFactory()
	assertEq(t, allowPolicy.Sanitize("<p style=\"display:node\">Some</p><div style=\"display:node\">Text</div>"), "<p style=\"display:node\">Some</p><div style=\"display:node\">Text</div>")
	var disallowTextPolicy *PolicyFactory = sharedPolicyBuilder.DisallowAttributes("style").OnElements("p").ToFactory()
	assertEq(t, disallowTextPolicy.Sanitize("<p style=\"display:node\">Some</p><div style=\"display:node\">Text</div>"), "<p>Some</p><div style=\"display:node\">Text</div>")
}

func TestCreativeCSSStyling(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("p").AllowAttributes("style").OnElements("p").allowStyling().ToFactory()
	assertEq(t, policy.Sanitize("<p style=\"{display:none\">Some</p>"), "<p>Some</p>")
	assertEq(t, policy.Sanitize("<p style=\"{display:none;};color:red\">Some</p>"), "<p style=\"color:red\">Some</p>")
	assertEq(t, policy.Sanitize("<p style=\"{display:none;}color:red\">Some</p>"), "<p style=\"color:red\">Some</p>")
	assertEq(t, policy.Sanitize("<p style=\"display:none }; color:red\">Some</p>"), "<p style=\"color:red\">Some</p>")
	assertEq(t, policy.Sanitize("<p style=\"{display:none;}}color:red\">Some</p>"), "<p style=\"color:red\">Some</p>")
}

func TestScriptTagWithCommentBlockContainingHtmlCommentEnd(t *testing.T) {
	var scriptSanitizer *PolicyFactory = NewPolicyBuilder().AllowElements(func(elementName, attrs) {
		var typeIndex int = attrs.IndexOf("type")
		if ((typeIndex < 0) || (attrs.Size() < (typeIndex + 1))) || (!attrs.Get((typeIndex + 1)).Equals("application/json")) {
			return nil
		}
		return elementName
	}).AllowTextIn("script").AllowAttributes("type").MatchingValues(true, "application/json").OnElements("script").ToFactory()
	var mismatchedHtmlComments string = (((("<script type=\"application/json\">\x0a" + "<!--\x0a") + "{\"field\":\"-->\"}\x0a") + "// -->\x0a") + "</script>")
	assertEq(t, scriptSanitizer.Sanitize(mismatchedHtmlComments), "<script type=\"application/json\"></script>")
	var htmlMetaCharsEscaped string = (((("<script type=\"application/json\">\x0a" + "<!--\x0a") + "{\"field\":\"--\\u003c\"}\x0a") + "// -->\x0a") + "</script>")
	assertEq(t, scriptSanitizer.Sanitize(htmlMetaCharsEscaped), htmlMetaCharsEscaped)
}

func TestNoscriptInAttribute(t *testing.T) {
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("img", "p", "noscript").AllowAttributes("title").Globally().AllowAttributes("img").OnElements("img").ToFactory()
	assertEq(t, pf.Sanitize("<noscript><p title=\"</noscript><img src=x onerror=alert(1)>\">"), ((("<noscript>" + "<p title=\"&lt;/noscript&gt;&lt;img src&#61;x onerror&#61;alert(1)&gt;\">") + "</p>") + "</noscript>"))
}

func TestTableStructure(t *testing.T) {
	var input string = ((("<TABLE>" + "<TR><TD>Foo<TD>Bar") + "<TR><TH>Baz<TH>Boo<TH>Far<TH>Faz") + "<TR><TD>Oink<TD>Doink<TD>Poink<TD>Toink")
	var sanitized string = Sanitizers.Tables.Sanitize(input)
	assertEq(t, sanitized, (((("<table><tbody>" + "<tr><td>Foo</td><td>Bar</td></tr>") + "<tr><th>Baz</th><th>Boo</th><th>Far</th><th>Faz</th></tr>") + "<tr><td>Oink</td><td>Doink</td><td>Poink</td><td>Toink</td></tr>") + "</tbody></table>"))
}

func TestSvgNames(t *testing.T) {
	var policyFactory *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "animateColor").AllowAttributes("viewBox").OnElements("svg").ToFactory()
	var svg string = "<svg viewBox=\"0 0 0 0\"><animateColor></animateColor></svg>"
	assertEq(t, policyFactory.Sanitize(svg), svg)
}

func TestRawTextElementsInsideForeignContent(t *testing.T) {
	var policyFactory *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "math", "style").AllowTextIn("style").ToFactory()
	assertEq(t, policyFactory.Sanitize("<style>a &amp; b</style>"), "<style>a &amp; b</style>")
	assertEq(t, policyFactory.Sanitize("<svg><style>a &amp; b &lt;c&gt;</style></svg>"), "<svg><style>a &amp; b &lt;c&gt;</style></svg>")
	assertEq(t, policyFactory.Sanitize("<math><style>a &amp; b</style></math>"), "<math><style>a &amp; b</style></math>")
	assertEq(t, policyFactory.Sanitize("<svg><style>a &amp; b</style></svg><style>c &amp; d</style>"), "<svg><style>a &amp; b</style></svg><style>c &amp; d</style>")
}

func TestTextareaIsNotTextArea(t *testing.T) {
	var input string = "<textarea>x</textarea><textArea>y</textArea>"
	var textareaPolicy *PolicyFactory = NewPolicyBuilder().AllowElements("textarea").ToFactory()
	var textAreaPolicy *PolicyFactory = NewPolicyBuilder().AllowElements("textArea").ToFactory()
	assertEq(t, textareaPolicy.Sanitize(input), "<textarea>x</textarea>y")
	assertEq(t, textAreaPolicy.Sanitize(input), "x<textArea>y</textArea>")
}

func TestHtmlPolicyBuilderDefinitionWithNoAttributesDefinedGlobally(t *testing.T) {
	NewPolicyBuilder().AllowElements().AllowAttributes().Globally().ToFactory()
}

func TestCSSTextAlign(t *testing.T) {
	var builder *PolicyBuilder = NewPolicyBuilder()
	var factory *PolicyFactory = builder.AllowElements("span").AllowAttributes("style").OnElements("span").allowStyling().ToFactory()
	for _, value := range []string{"center", "end", "inherit", "justify", "justify-all", "match-parent", "start", "left", "right", "initial", "revert", "revert-layer", "unset"} {
		var toSanitize string = (("<span style=\"text-align:" + value) + "\">x</span>")
		assertEqMsg(t, value, factory.Sanitize(toSanitize), toSanitize)
	}
	var toSanitizeTextAlignFoo string = "<span style=\"text-align:foo\">foo</span>"
	assertEq(t, factory.Sanitize(toSanitizeTextAlignFoo), "foo")
}

func TestCSSWideKeywords(t *testing.T) {
	var builder *PolicyBuilder = NewPolicyBuilder()
	var factory *PolicyFactory = builder.AllowElements("span").AllowAttributes("style").OnElements("span").allowStyling().ToFactory()
	for _, property := range []string{"color", "font-size", "text-decoration"} {
		for _, keyword := range []string{"inherit", "initial", "revert", "revert-layer", "unset"} {
			var toSanitize string = (((("<span style=\"" + property) + ":") + keyword) + "\">x</span>")
			assertEqMsg(t, ((property + ":") + keyword), factory.Sanitize(toSanitize), toSanitize)
		}
	}
	assertEq(t, factory.Sanitize("<span style=\"color:rgb(initial,0,0)\">x</span>"), factory.Sanitize("<span style=\"color:rgb(foo,0,0)\">x</span>"))
}

func TestCSSFontSize(t *testing.T) {
	var builder *PolicyBuilder = NewPolicyBuilder()
	var factory *PolicyFactory = builder.AllowElements("span").AllowAttributes("style").OnElements("span").allowStyling().ToFactory()
	var toSanitizeXXXLarge string = "the <span style=\"font-size:xxx-large\">large</span> formatting issue with chrome"
	assertEq(t, factory.Sanitize(toSanitizeXXXLarge), toSanitizeXXXLarge)
	var toSanitizeMedium string = "the <span style=\"font-size:medium\">medium</span> formatting issue with chrome"
	assertEq(t, factory.Sanitize(toSanitizeMedium), toSanitizeMedium)
}

func TestCSSChildCombinator(t *testing.T) {
	var builder *PolicyBuilder = NewPolicyBuilder()
	var factory *PolicyFactory = builder.AllowElements("span", "style", "h1").AllowTextIn("style", "h1").AllowAttributes("type").OnElements("style").allowStyling().ToFactory()
	var toSanitize string = ((((((((((((((((((((((("<style type=\"text/css\">\x0a" + "<!--\x0a") + ".hdg-1 {\x0a") + "width:100%;\x0a") + "}\x0a") + "\x0a") + ".hdg-1>._inner {\x0a") + "background-color: #999;\x0a") + "}\x0a") + "-->\x0a") + "</style>\x0a") + "<h1>Test</h1>\x0a") + "\x0a") + "<style>\x0a") + "<!--\x0a") + ".hdg-1 {\x0a") + "width:100%;\x0a") + "}\x0a") + "\x0a") + ".hdg-1>._inner {\x0a") + "background-color: #666;\x0a") + "}\x0a") + "-->\x0a") + "</style>")
	assertEq(t, factory.Sanitize(toSanitize), toSanitize)
}

func TestTemplateKeepsItsChildren(t *testing.T) {
	var b *PolicyBuilder = NewPolicyBuilder().AllowElements("template", "b", "a").AllowAttributes("id").OnElements("template").AllowAttributes("href").OnElements("a").AllowStandardUrlProtocols()
	assertEq(t, apply(t, b, ("<template id=\"something\"><b>"+"<a href=https://www.google.com> google </a></b></template>")), ("<template id=\"something\"><b>" + "<a href=\"https://www.google.com\"> google </a></b></template>"))
}

func TestDisallowTextInTemplate(t *testing.T) {
	var b *PolicyBuilder = NewPolicyBuilder().AllowElements("template", "h1").DisallowTextIn("template")
	assertEq(t, apply(t, b, "<h1>allowed text</h1><template>excluded-text</template>"), "<h1>allowed text</h1><template></template>")
}

func TestDroppedTagInsideSuppressedContentDoesNotResetTheTextGate(t *testing.T) {
	var b *PolicyBuilder = NewPolicyBuilder().AllowElements("h1", "div")
	assertEq(t, apply(t, b, "<noscript>text</noscript>"), "")
	assertEq(t, apply(t, b, "<noscript><b>text</b></noscript>"), "")
	assertEq(t, apply(t, b, "<noscript><b>a</b>b</noscript>"), "")
	assertEq(t, apply(t, b, "<noscript><img>text</noscript>"), "")
	assertEq(t, apply(t, b, "<div><object><b>x</b>y</object>z</div>"), "<div>z</div>")
	assertEq(t, apply(t, b, "<noscript><div>shown</div></noscript>"), "<div>shown</div>")
}

func TestDisallowTextInReachesPastADroppedChild(t *testing.T) {
	var b *PolicyBuilder = NewPolicyBuilder().AllowElements("template", "h1").DisallowTextIn("template")
	assertEq(t, apply(t, b, "<template><p>excluded-text</p></template>"), "<template></template>")
	assertEq(t, apply(t, b, "<template><h1>shown</h1></template>"), "<template><h1>shown</h1></template>")
}

func TestDisallowTextInAppliesToADroppedElement(t *testing.T) {
	var b *PolicyBuilder = NewPolicyBuilder().DisallowElements("template").DisallowTextIn("template").AllowElements("h1")
	assertEq(t, apply(t, b, ("<html><h1>allowed text</h1><template><p>excluded-text</p>"+"</template><script>script-text</script><html>")), "<h1>allowed text</h1>")
	assertEq(t, apply(t, b, "<template>hidden</template>after"), "after")
	assertEq(t, apply(t, b, "<template><h1>shown</h1></template>"), "<h1>shown</h1>")
	var noBareSpans *PolicyBuilder = NewPolicyBuilder().AllowElements("span").AllowAttributes("title").OnElements("span").DisallowTextIn("span")
	assertEq(t, apply(t, noBareSpans, "<span title=t>x</span>"), "<span title=\"t\"></span>")
	assertEq(t, apply(t, noBareSpans, "<span>x</span>"), "")
}

func TestAndCombinesDisallowedTextContainers(t *testing.T) {
	var headings *PolicyFactory = NewPolicyBuilder().AllowElements("h1").ToFactory()
	var noTemplateText *PolicyFactory = NewPolicyBuilder().DisallowTextIn("template").ToFactory()
	var html string = "<h1>a</h1><template>hidden</template>"
	assertEq(t, headings.Sanitize(html), "<h1>a</h1>hidden")
	assertEq(t, headings.And(noTemplateText).Sanitize(html), "<h1>a</h1>")
	assertEq(t, noTemplateText.And(headings).Sanitize(html), "<h1>a</h1>")
	var templates *PolicyFactory = NewPolicyBuilder().AllowElements("template").ToFactory()
	assertEq(t, headings.And(noTemplateText).And(templates).Sanitize(html), "<h1>a</h1><template>hidden</template>")
	var noDivs *PolicyFactory = NewPolicyBuilder().DisallowElements("div").ToFactory()
	var noDivText *PolicyFactory = NewPolicyBuilder().DisallowTextIn("div").ToFactory()
	assertEq(t, noDivText.And(noDivs).Sanitize("<div>hidden</div>"), "")
	assertEq(t, noDivs.And(noDivText).Sanitize("<div>hidden</div>"), "")
}

func TestDisallowTextInFollowsARenamedElement(t *testing.T) {
	var b *PolicyBuilder = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "div" }, "span").AllowElements("div").AllowAttributes("title").OnElements("span").DisallowTextIn("span")
	assertEq(t, apply(t, b, "<span title=t>hi</span>"), "<div title=\"t\"></div>")
	assertEq(t, apply(t, b, "<span>hi</span>"), "")
	assertEq(t, apply(t, b, "<div>hi</div>"), "<div>hi</div>")
}

func TestSuppressionResumesAfterAKeptChildCloses(t *testing.T) {
	var b *PolicyBuilder = NewPolicyBuilder().AllowElements("p")
	assertEq(t, apply(t, b, "<noscript>a<p>b</p>c</noscript>"), "<p>b</p>")
	assertEq(t, apply(t, b, "<noscript>a<p>b</p>c</noscript>d"), "<p>b</p>d")
	assertEq(t, apply(t, b.DisallowTextIn("template"), "<template>a<p>b</p>c</template>"), "<p>b</p>")
}

func TestTextInADroppedCellOfAKeptRowIsKeptBesideTheTable(t *testing.T) {
	var table string = "<table><tr><td>cell</td></tr></table>"
	var out string = apply(t, NewPolicyBuilder().AllowElements("table", "tbody", "tr"), table)
	assertEq(t, out, "<table><tbody><tr></tr></tbody></table>cell")
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("table", "tbody", "tr"), out), out)
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements("table", "tbody", "tr", "td"), table), "<table><tbody><tr><td>cell</td></tr></tbody></table>")
}

func TestTextSurvivesARenameToAnUnallowedName(t *testing.T) {
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements(func(name, attrs) string { return "div" }, "span").AllowWithoutAttributes("span"), "<span>hi</span>"), "<div>hi</div>")
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements(func(name, attrs) string { return "div" }, "b").AllowElements("i"), "<b>hi</b> <b>x<i>y</i>z</b>"), "<div>hi</div> <div>x<i>y</i>z</div>")
}

func TestAllowTextInFollowsTheInputNameOfARenamedElement(t *testing.T) {
	var styleToDiv *PolicyBuilder = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "div" }, "style")
	assertEq(t, apply(t, styleToDiv, "<style>a<b</style>"), "<div></div>")
	assertEq(t, apply(t, styleToDiv.AllowTextIn("style"), "<style>a<b</style>"), "<div>a&lt;b</div>")
}

func TestRenameIntoALiteralContentElementStillNeedsAllowTextInOnTheTarget(t *testing.T) {
	var divToStyle *PolicyBuilder = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "style" }, "div")
	assertEq(t, apply(t, divToStyle, "<div>a{b:c}</div>"), "<style></style>")
	assertEq(t, apply(t, divToStyle.AllowTextIn("style"), "<div>a{b:c}</div>"), "<style>a{b:c}</style>")
}

func TestNestedElementInsideRenamedLiteralContentUsesOuterTextGate(t *testing.T) {
	var divToStyle *PolicyBuilder = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "style" }, "div").AllowElements("b", "style")
	var html string = "<div>a<b>bold</b>c</div><b>after</b>"
	assertEq(t, apply(t, divToStyle, html), "<style></style><b>after</b>")
	assertEq(t, apply(t, divToStyle.AllowTextIn("style"), html), "<style>aboldc</style><b>after</b>")
}

func TestVoidElementRenamedToANonVoidOneIsClosedAtOnce(t *testing.T) {
	var html string = "<p>a<br>b<i>c</i>d</p><p>e</p>"
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements(func(name, attrs) string { return "span" }, "br").AllowElements("p", "span"), html), "<p>a<span></span>bcd</p><p>e</p>")
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements(func(name, attrs) string { return "span" }, "br").AllowElements("p"), html), "<p>a<span></span>bcd</p><p>e</p>")
}

func TestVoidElementRenamedToANonVoidOneDoesNotNest(t *testing.T) {
	var html *jStringBuilder = &jStringBuilder{}
	var expected *jStringBuilder = &jStringBuilder{}
	for i := 0; i < 300; i++ {
		html.Append("<br>")
		expected.Append("<span></span>")
	}
	assertEq(t, apply(t, NewPolicyBuilder().AllowElements(func(name, attrs) string { return "span" }, "br").AllowElements("span"), html.String()), expected.String())
}

func TestNonVoidElementRenamedToAVoidOne(t *testing.T) {
	var spanToBr *PolicyBuilder = NewPolicyBuilder().AllowElements(func(name, attrs) string { return "br" }, "span").AllowWithoutAttributes("span").AllowElements("p")
	assertEq(t, apply(t, spanToBr, "<p>x<span>y</span>z</p>"), "<p>x<br />yz</p>")
	assertEq(t, apply(t, spanToBr.DisallowTextIn("span"), "<p>x<span>y</span>z</p>"), "<p>x<br />z</p>")
}

func TestCloseTagOfAnElementRenamedToAVoidOnePopsOnlyThatElement(t *testing.T) {
	var classedSpanToBr *PolicyBuilder = NewPolicyBuilder().AllowElements(func(name, attrs) string {
		return jIf(attrs.IsEmpty(), func() string { return "span" }, func() string { return "br" })
	}, "span").AllowWithoutAttributes("span").AllowAttributes("class").OnElements("span")
	assertEq(t, apply(t, classedSpanToBr, "<span>a<span class=x>b</span>c</span>"), "<span>a<br class=\"x\" />bc</span>")
}

func TestFactoryDoesNotRetainBuilder(t *testing.T) {
	var factory *PolicyFactory = NewPolicyBuilder().AllowElements("a", "p", "span", "img").AllowAttributes("href").OnElements("a").AllowAttributes("lang").Matching(jCompile("[a-z]{2}")).Globally().AllowAttributes("title").Matching(func(v) bool { return (!v.IsEmpty()) }).Globally().AllowAttributes("align").MatchingValues(true, "left", "right").OnElements("p").AllowAttributes("dir").MatchingValues(false, "ltr", "rtl").Globally().AllowAttributes("style").Globally().AllowUrlProtocols("https").AllowTextIn("span").RequireRelNofollowOnLinks().WithPreprocessor(func(r) { return r }).ToFactory().And(NewPolicyBuilder().AllowAttributes("id").Matching(jCompile("[a-z]+")).OnElements("p").ToFactory())
	assertEq(t, buildersReachableFrom(factory), nil)
	assertEq(t, buildersReachableFrom(Sanitizers.Formatting.And(Sanitizers.Blocks).And(Sanitizers.Styles).And(Sanitizers.Links).And(Sanitizers.Tables).And(Sanitizers.Images)), nil)
}

func buildersReachableFrom(root any) []string {
	var found []string
	var seen map[any]bool
	walk(root, root.GetClass().GetSimpleName(), seen, found)
	return found
}

func walk(o any, path string, seen map[any]bool, found []string) {
	// PORT-MANUAL(Unhandled): primary: = null || seen . put ( o , Boolean . TRUE ) !
}

// applyToExample sanitizes the example document with the policy b builds, which
// the original's one-argument apply did.
func applyToExample(t *testing.T, b *PolicyBuilder) string {
	t.Helper()
	return apply(t, b, EXAMPLE)
}

// apply sanitizes src with b's policy; any renderer error fails the test.
func apply(t *testing.T, b *PolicyBuilder, src string) string {
	t.Helper()
	factory := b.ToFactory()
	sb := &jStringBuilder{}
	renderer := NewStreamRenderer(jWriterOf(sb), nil,
		func(message string) { failNow(t, message) })
	SanitizeWithProcessor(src, factory.Apply(renderer), factory.Preprocessor())
	return sb.String()
}
