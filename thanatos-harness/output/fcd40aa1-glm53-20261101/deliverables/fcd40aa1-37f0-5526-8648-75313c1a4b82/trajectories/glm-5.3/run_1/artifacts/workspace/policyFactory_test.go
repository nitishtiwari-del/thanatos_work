package sanitize

import (
	"strings"
	"testing"
)
func TestAndIntersectsCssSchemas(t *testing.T) {
	var css string = "color: red; width: 10px"
	var html string = (("<div style=\"" + css) + "\">x</div>")
	var colorOnly *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").OnElements("div").allowStylingWithSchema(jCssSchemaOf([]string{"color"}...)).ToFactory()
	var widthOnly *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").OnElements("div").allowStylingWithSchema(jCssSchemaOf([]string{"width"}...)).ToFactory()
	var both *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").OnElements("div").allowStylingWithSchema(jCssSchemaOf([]string{"color", "width"}...)).ToFactory()
	assertEq(t, colorOnly.Sanitize(html), "<div style=\"color:red\">x</div>")
	assertEq(t, widthOnly.Sanitize(html), "<div style=\"width:10px\">x</div>")
	assertEq(t, colorOnly.And(widthOnly).Sanitize(html), "<div>x</div>")
	assertEq(t, widthOnly.And(colorOnly).Sanitize(html), "<div>x</div>")
	assertEq(t, both.And(colorOnly).Sanitize(html), "<div style=\"color:red\">x</div>")
	assertEq(t, colorOnly.And(both).Sanitize(html), "<div style=\"color:red\">x</div>")
}

func TestTwoAllowStylingCallsStillAccumulate(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").OnElements("div").allowStylingWithSchema(jCssSchemaOf([]string{"color"}...)).allowStylingWithSchema(jCssSchemaOf([]string{"width"}...)).ToFactory()
	assertEq(t, p.Sanitize("<div style=\"color: red; width: 10px\">x</div>"), "<div style=\"color:red;width:10px\">x</div>")
}

func TestAndDefaultUrlProtocolGuardYieldsToAnAllowlist(t *testing.T) {
	var links string = strings.Join([]string{
	"<a href='http://example.com/'>http</a>",
	"<a href='HTTP://example.com/'>HTTP</a>",
	"<a href='https://example.com/'>https</a>",
	"<a href='//example.com/'>scheme-relative</a>",
	"<a href='/local'>relative</a>",
	"<a href='javascript:alert(1)'>js</a>",
	"<a href='jAvAsCrIpT:alert(1)'>JS</a>",
	"<a href='\tjavascript:alert(1)'>tab js</a>",
	"<a href='java&#9;script:alert(1)'>split js</a>",
	"<a href='data:text/html,x'>data</a>",
	"<a href='vbscript:x'>vbs</a>",
}, "\n")
	var relativeOnly string = strings.Join([]string{
	"http",
	"HTTP",
	"https",
	"scheme-relative",
	"<a href=\"/local\">relative</a>",
	"js",
	"JS",
	"tab js",
	"split js",
	"data",
	"vbs",
}, "\n")
	var httpOnly string = strings.Join([]string{
	"<a href=\"http://example.com/\">http</a>",
	"<a href=\"HTTP://example.com/\">HTTP</a>",
	"https",
	"scheme-relative",
	"<a href=\"/local\">relative</a>",
	"js",
	"JS",
	"tab js",
	"split js",
	"data",
	"vbs",
}, "\n")
	var noProtocols *PolicyFactory = links()
	var http *PolicyFactory = links("http")
	var disallowedBackToDefault *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowUrlProtocols("http").DisallowUrlProtocols("http").ToFactory()
	assertEq(t, noProtocols.Sanitize(links), relativeOnly)
	assertEq(t, disallowedBackToDefault.Sanitize(links), relativeOnly)
	assertEq(t, http.Sanitize(links), httpOnly)
	assertEq(t, noProtocols.And(http).Sanitize(links), httpOnly)
	assertEq(t, http.And(noProtocols).Sanitize(links), httpOnly)
	assertEq(t, disallowedBackToDefault.And(http).Sanitize(links), httpOnly)
	assertEq(t, http.And(disallowedBackToDefault).Sanitize(links), httpOnly)
}

func TestAndExplicitRelativeOnlyUrlGuardIntersectsAnAllowlist(t *testing.T) {
	var links string = strings.Join([]string{
	"<a href='http://example.com/'>http</a>",
	"<a href='HTTPS://example.com/'>https</a>",
	"<a href='//example.com/'>scheme-relative</a>",
	"<a href='/local'>root-relative</a>",
	"<a href='child'>path-relative</a>",
	"<a href='?q=1'>query</a>",
	"<a href='#fragment'>fragment</a>",
	"<a href='jAvAsCrIpT:alert(1)'>js</a>",
	"<a href='java&#9;script:alert(1)'>split js</a>",
	"<a href='data:text/html,x'>data</a>",
}, "\n")
	var expected string = strings.Join([]string{
	"http",
	"https",
	"scheme-relative",
	"<a href=\"/local\">root-relative</a>",
	"<a href=\"child\">path-relative</a>",
	"<a href=\"?q&#61;1\">query</a>",
	"<a href=\"#fragment\">fragment</a>",
	"js",
	"split js",
	"data",
}, "\n")
	var relativeOnly *PolicyFactory = relativeOnlyLinks()
	var defaultGuard *PolicyFactory = links()
	var web *PolicyFactory = links("http", "https")
	assertEq(t, relativeOnly.Sanitize(links), expected)
	assertEq(t, relativeOnly.And(web).Sanitize(links), expected)
	assertEq(t, web.And(relativeOnly).Sanitize(links), expected)
	assertEq(t, defaultGuard.And(relativeOnly).And(web).Sanitize(links), expected)
	assertEq(t, defaultGuard.And(relativeOnly.And(web)).Sanitize(links), expected)
	var relativeThenWeb *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowOnlyRelativeUrls().AllowUrlProtocols("http", "https").ToFactory()
	var webThenRelative *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowUrlProtocols("http", "https").AllowOnlyRelativeUrls().ToFactory()
	assertEq(t, relativeThenWeb.Sanitize(links), expected)
	assertEq(t, webThenRelative.Sanitize(links), expected)
}

func TestRelativeOnlyRejectsBrowserAuthoritySpellings(t *testing.T) {
	authoritySpellings := [][]string{{"//evil.example/path", "//evil.example/path"}, {"/\\evil.example/path", "/\\evil.example/path"}, {"\\/evil.example/path", "\\/evil.example/path"}, {"\\\\evil.example/path", "\\\\evil.example/path"}, {"&#47;&#47;evil.example/path", "//evil.example/path"}, {"&#47;&#92;evil.example/path", "/\\evil.example/path"}, {"&#92;&#47;evil.example/path", "\\/evil.example/path"}, {"&#92;&#92;evil.example/path", "\\\\evil.example/path"}}
	var defaultGuard *PolicyFactory = links()
	var relativeOnly *PolicyFactory = relativeOnlyLinks()
	var httpOnly *PolicyFactory = links("http")
	var mailtoOnly *PolicyFactory = links("mailto")
	var web *PolicyFactory = links("http", "https")
	var relativeAndWeb *PolicyFactory = relativeOnly.And(web)
	var webAndRelative *PolicyFactory = web.And(relativeOnly)
	for _, spelling := range authoritySpellings {
		var html string = (("<a href='" + (spelling)[0]) + "'>external</a>")
		var webAllowed string = (("<a href=\"" + (spelling)[1]) + "\">external</a>")
		assertEqMsg(t, (spelling)[0], defaultGuard.Sanitize(html), "external")
		assertEqMsg(t, (spelling)[0], relativeOnly.Sanitize(html), "external")
		assertEqMsg(t, (spelling)[0], httpOnly.Sanitize(html), "external")
		assertEqMsg(t, (spelling)[0], mailtoOnly.Sanitize(html), "external")
		assertEqMsg(t, (spelling)[0], relativeAndWeb.Sanitize(html), "external")
		assertEqMsg(t, (spelling)[0], webAndRelative.Sanitize(html), "external")
		assertEqMsg(t, (spelling)[0], web.Sanitize(html), webAllowed)
	}
}

func TestRelativeOnlyDoesNotReachAttributesOnlyTheOtherFactoryAllows(t *testing.T) {
	var html string = ((("<a href='https://example.com/'>abs</a>" + "<a href='/local'>rel</a>") + "<img src='https://example.com/a.png'") + " srcset='//example.com/b.png 2x'>")
	var expected string = (("abs<a href=\"/local\">rel</a>" + "<img src=\"https://example.com/a.png\"") + " srcset=\"//example.com/b.png 2x\" />")
	var relativeLinks *PolicyFactory = relativeOnlyLinks()
	var webImages *PolicyFactory = images("http", "https")
	assertEq(t, relativeLinks.And(webImages).Sanitize(html), expected)
	assertEq(t, webImages.And(relativeLinks).Sanitize(html), expected)
}

func TestAndOfTwoDefaultUrlProtocolGuardsAllowsNoProtocol(t *testing.T) {
	var noProtocols *PolicyFactory = links()
	var noProtocolsWithTitle *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href", "title").OnElements("a").ToFactory()
	var links string = strings.Join([]string{
	"<a href='http://example.com/' title='t'>http</a>",
	"<a href='/local' title='t'>relative</a>",
}, "\n")
	var expected string = strings.Join([]string{
	"<a title=\"t\">http</a>",
	"<a href=\"/local\" title=\"t\">relative</a>",
}, "\n")
	assertEq(t, noProtocols.And(noProtocolsWithTitle).Sanitize(links), expected)
	assertEq(t, noProtocolsWithTitle.And(noProtocols).Sanitize(links), expected)
}

func TestAndIntersectsUrlProtocolAllowlists(t *testing.T) {
	var http *PolicyFactory = links("http")
	var https *PolicyFactory = links("https")
	var both *PolicyFactory = links("http", "https")
	var links string = strings.Join([]string{
	"<a href='http://example.com/'>http</a>",
	"<a href='https://example.com/'>https</a>",
	"<a href='//example.com/'>scheme-relative</a>",
	"<a href='/local'>relative</a>",
	"<a href='javascript:alert(1)'>js</a>",
}, "\n")
	var bothKept string = strings.Join([]string{
	"<a href=\"http://example.com/\">http</a>",
	"<a href=\"https://example.com/\">https</a>",
	"<a href=\"//example.com/\">scheme-relative</a>",
	"<a href=\"/local\">relative</a>",
	"js",
}, "\n")
	var httpKept string = strings.Join([]string{
	"<a href=\"http://example.com/\">http</a>",
	"https",
	"scheme-relative",
	"<a href=\"/local\">relative</a>",
	"js",
}, "\n")
	var noneKept string = strings.Join([]string{
	"http",
	"https",
	"scheme-relative",
	"<a href=\"/local\">relative</a>",
	"js",
}, "\n")
	assertEq(t, both.Sanitize(links), bothKept)
	assertEq(t, both.And(http).Sanitize(links), httpKept)
	assertEq(t, http.And(both).Sanitize(links), httpKept)
	assertEq(t, http.And(https).Sanitize(links), noneKept)
	assertEq(t, https.And(http).Sanitize(links), noneKept)
	assertEq(t, http.And(https).And(both).Sanitize(links), noneKept)
	assertEq(t, both.And(http.And(https)).Sanitize(links), noneKept)
	assertEq(t, http.And(both.And(https)).Sanitize(links), noneKept)
	assertEq(t, http.And(https).And(links()).Sanitize(links), noneKept)
}

func TestAndLinksWithAFactoryThatRestrictsHrefButAllowedNoProtocol(t *testing.T) {
	var exampleOnly *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href").Matching(jCompile("(?:https?://example\\.com)?/.*")).OnElements("a").ToFactory()
	var links string = strings.Join([]string{
	"<a href='http://example.com/a'>example</a>",
	"<a href='https://example.com/b'>secure example</a>",
	"<a href='http://evil.example/c'>elsewhere</a>",
	"<a href='/d'>local</a>",
	"<a href='javascript:alert(1)'>js</a>",
	"<a href='mailto:x@example.com'>mail</a>",
}, "\n")
	var expected string = strings.Join([]string{
	"<a href=\"http://example.com/a\" rel=\"nofollow\">example</a>",
	"<a href=\"https://example.com/b\" rel=\"nofollow\">secure example</a>",
	"elsewhere",
	"<a href=\"/d\" rel=\"nofollow\">local</a>",
	"js",
	"mail",
}, "\n")
	assertEq(t, exampleOnly.Sanitize(links), strings.Join([]string{
	"example",
	"secure example",
	"elsewhere",
	"<a href=\"/d\">local</a>",
	"js",
	"mail",
}, "\n"))
	assertEq(t, Sanitizers.Links.And(exampleOnly).Sanitize(links), expected)
	assertEq(t, exampleOnly.And(Sanitizers.Links).Sanitize(links), expected)
}

func TestAndLinksWithAGlobalHrefGrantThatAllowedNoProtocol(t *testing.T) {
	var hrefAnywhere *PolicyFactory = NewPolicyBuilder().AllowAttributes("href").Globally().ToFactory()
	var links string = strings.Join([]string{
	"<a href='http://example.com/'>http</a>",
	"<a href='javascript:alert(1)'>js</a>",
}, "\n")
	var expected string = strings.Join([]string{
	"<a href=\"http://example.com/\" rel=\"nofollow\">http</a>",
	"js",
}, "\n")
	assertEq(t, Sanitizers.Links.And(hrefAnywhere).Sanitize(links), expected)
	assertEq(t, hrefAnywhere.And(Sanitizers.Links).Sanitize(links), expected)
}

func TestDefaultUrlProtocolGuardDoesNotYieldToAMatchingPolicy(t *testing.T) {
	var httpsByMatching *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href").Matching(NewFilterUrlByProtocolAttributePolicy([]string{"https"})).OnElements("a").ToFactory()
	var links string = strings.Join([]string{
	"<a href='https://example.com/'>https</a>",
	"<a href='/local'>relative</a>",
}, "\n")
	var relativeOnly string = strings.Join([]string{
	"https",
	"<a href=\"/local\">relative</a>",
}, "\n")
	assertEq(t, httpsByMatching.Sanitize(links), relativeOnly)
	assertEq(t, httpsByMatching.And(links()).Sanitize(links), relativeOnly)
	assertEq(t, links().And(httpsByMatching).Sanitize(links), relativeOnly)
	assertEq(t, httpsByMatching.And(links("http")).Sanitize(links), relativeOnly)
	assertEq(t, httpsByMatching.And(links("https")).Sanitize(links), strings.Join([]string{
	"<a href=\"https://example.com/\">https</a>",
	"<a href=\"/local\">relative</a>",
}, "\n"))
}

func TestAndDefaultUrlProtocolGuardYieldsInSrcset(t *testing.T) {
	var noProtocols *PolicyFactory = images()
	var http *PolicyFactory = images("http")
	var relativeOnly *PolicyFactory = relativeOnlyImages()
	var img string = (((("<img src='http://example.com/a.png'" + " srcset='http://example.com/a.png 1x, javascript:alert(1) 2x,") + " /b.png 3x, //example.com/c.png 4x,") + " /\\example.com/d.png 5x, \\/example.com/e.png 6x,") + " \\\\example.com/f.png 7x'>")
	var httpKept string = ("<img src=\"http://example.com/a.png\"" + " srcset=\"http://example.com/a.png 1x , /b.png 3x\" />")
	var relativeKept string = "<img srcset=\"/b.png 3x\" />"
	assertEq(t, noProtocols.Sanitize(img), relativeKept)
	assertEq(t, http.Sanitize(img), httpKept)
	assertEq(t, noProtocols.And(http).Sanitize(img), httpKept)
	assertEq(t, http.And(noProtocols).Sanitize(img), httpKept)
	assertEq(t, relativeOnly.Sanitize(img), relativeKept)
	assertEq(t, relativeOnly.And(http).Sanitize(img), relativeKept)
	assertEq(t, http.And(relativeOnly).Sanitize(img), relativeKept)
}

func TestAndExplicitRelativeOnlyUrlGuardIntersectsInStyles(t *testing.T) {
	var images CssSchema = jCssSchemaOf([]string{"background-image"}...)
	var noProtocols *PolicyFactory = styled(images)
	var relativeOnly *PolicyFactory = relativeOnlyStyled(images)
	var web *PolicyFactory = styled(images, "http", "https")
	var divs string = (((((("<div style=\"background-image: url(https://example.com/i.png)\">" + "https</div>") + "<div style=\"background-image: url(//example.com/i.png)\">") + "scheme-relative</div>") + "<div style=\"background-image: url(/local.png)\">relative</div>") + "<div style=\"background-image: url(javascript:alert%281%29)\">") + "js</div>")
	var expected string = (((("<div>https</div>" + "<div>scheme-relative</div>") + "<div style=\"background-image:url(&#39;/local.png&#39;)\">") + "relative</div>") + "<div>js</div>")
	assertEq(t, relativeOnly.Sanitize(divs), expected)
	assertEq(t, relativeOnly.And(web).Sanitize(divs), expected)
	assertEq(t, web.And(relativeOnly).Sanitize(divs), expected)
	assertEq(t, noProtocols.And(relativeOnly).And(web).Sanitize(divs), expected)
	assertEq(t, noProtocols.And(relativeOnly.And(web)).Sanitize(divs), expected)
	var rewritesToAuthority *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").OnElements("div").allowStylingWithSchema(images).AllowUrlsInStyles(func(elementName, attributeName, url) string { return "\\\\evil.example/i.png" }).AllowOnlyRelativeUrls().ToFactory()
	assertEq(t, rewritesToAuthority.Sanitize("<div style=\"background-image:url(/local.png)\">x</div>"), "<div>x</div>")
}

func TestAndDefaultUrlProtocolGuardYieldsInStyles(t *testing.T) {
	var images CssSchema = jCssSchemaOf([]string{"background-image"}...)
	var noProtocols *PolicyFactory = styled(images)
	var https *PolicyFactory = styled(images, "https")
	var divs string = ((("<div style=\"background-image: url(https://example.com/i.png)\">" + "x</div>") + "<div style=\"background-image: url(javascript:alert%281%29)\">") + "y</div>")
	var httpsKept string = (("<div style=\"background-image:url(" + "&#39;https://example.com/i.png&#39;)\">") + "x</div><div>y</div>")
	assertEq(t, noProtocols.Sanitize(divs), "<div>x</div><div>y</div>")
	assertEq(t, https.Sanitize(divs), httpsKept)
	assertEq(t, noProtocols.And(https).Sanitize(divs), httpsKept)
	assertEq(t, https.And(noProtocols).Sanitize(divs), httpsKept)
	var vetted *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").Matching(images.ToAttributePolicy(func(url) string { return (jToString(url) + "?vetted") })).OnElements("div").ToFactory()
	var vettedKept string = (("<div style=\"background-image:url(" + "&#39;https://example.com/i.png?vetted&#39;)\">") + "x</div><div>y</div>")
	assertEq(t, noProtocols.And(vetted).Sanitize(divs), "<div>x</div><div>y</div>")
	assertEq(t, noProtocols.And(vetted).And(https).Sanitize(divs), vettedKept)
	assertEq(t, noProtocols.And(vetted.And(https)).Sanitize(divs), vettedKept)
	assertEq(t, vetted.And(https).And(noProtocols).Sanitize(divs), vettedKept)
	assertEq(t, https.And(noProtocols.And(vetted)).Sanitize(divs), vettedKept)
	var httpsInStylesOnly *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").OnElements("div").allowStylingWithSchema(images).AllowUrlsInStyles(NewFilterUrlByProtocolAttributePolicy([]string{"https"})).ToFactory()
	assertEq(t, httpsInStylesOnly.Sanitize(divs), "<div>x</div><div>y</div>")
	assertEq(t, httpsInStylesOnly.And(noProtocols).Sanitize(divs), "<div>x</div><div>y</div>")
	assertEq(t, httpsInStylesOnly.And(https).Sanitize(divs), httpsKept)
}

func links(protocols []string) *PolicyFactory {
	return NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowUrlProtocols(protocols).ToFactory()
}

func relativeOnlyLinks() *PolicyFactory {
	return NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowOnlyRelativeUrls().ToFactory()
}

func images(protocols []string) *PolicyFactory {
	return NewPolicyBuilder().AllowElements("img").AllowAttributes("src", "srcset").OnElements("img").AllowUrlProtocols(protocols).ToFactory()
}

func relativeOnlyImages() *PolicyFactory {
	return NewPolicyBuilder().AllowElements("img").AllowAttributes("src", "srcset").OnElements("img").AllowOnlyRelativeUrls().ToFactory()
}

func styled(schema CssSchema, protocols []string) *PolicyFactory {
	return NewPolicyBuilder().AllowElements("div").AllowAttributes("style").OnElements("div").allowStylingWithSchema(schema).AllowUrlsInStyles(IdentityAttributePolicy).AllowUrlProtocols(protocols).ToFactory()
}

func relativeOnlyStyled(schema CssSchema) *PolicyFactory {
	return NewPolicyBuilder().AllowElements("div").AllowAttributes("style").OnElements("div").allowStylingWithSchema(schema).AllowUrlsInStyles(IdentityAttributePolicy).AllowOnlyRelativeUrls().ToFactory()
}

func TestAnd(t *testing.T) {
	var f *PolicyFactory = NewPolicyBuilder().AllowElements("img").AllowAttributes("srcset").Matching(newSubstringFilter("foo")).Globally().AllowStandardUrlProtocols().ToFactory()
	var g *PolicyFactory = NewPolicyBuilder().AllowElements("img").AllowAttributes("srcset").Matching(newSubstringFilter("bar")).Globally().AllowStandardUrlProtocols().ToFactory()
	var html string = (("<img" + " srcset=\"/foo.png , /bar.png , javascript:alert('foobar') , /foobar.png\"") + " title=Hi>!")
	factories := []*PolicyFactory{f, g, f.And(g), g.And(f)}
	expectedOutputs := []string{"<img srcset=\"/foo.png , /foobar.png\" />", "<img srcset=\"/bar.png , /foobar.png\" />", "<img srcset=\"/foobar.png\" />", "<img srcset=\"/foobar.png\" />"}
	expectedLogs := []string{(("" + "discardedAttributes img, [title]\x0a") + "Handled IOException BANG\x0a"), (("" + "discardedAttributes img, [title]\x0a") + "Handled IOException BANG\x0a"), (("" + "discardedAttributes img, [title]\x0a") + "Handled IOException BANG\x0a"), (("" + "discardedAttributes img, [title]\x0a") + "Handled IOException BANG\x0a")}
	for i := 0; i < len(factories); i++ {
		var factory *PolicyFactory = (factories)[i]
		var expectedOutput string = (expectedOutputs)[i]
		var expectedLog string = (expectedLogs)[i]
		var context any = newObject()
		var log *jStringBuilder = &jStringBuilder{}
		var out *jStringBuilder = &jStringBuilder{}
		// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
	}
}

func TestHtmlTagSkipPolicy1(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("span").ToFactory()
	var spanTagString string = "<span>Hi</span>"
	var resultString string = beforePolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "Hi")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("span").ToFactory())
	resultString = afterPolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "Hi")
}

func TestHtmlTagSkipPolicy2(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("span").ToFactory()
	var spanTagString string = "<span>Hi</span>"
	var resultString string = beforePolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "Hi")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("span").AllowWithoutAttributes("span").ToFactory())
	resultString = afterPolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "<span>Hi</span>")
}

func TestHtmlTagSkipPolicy3(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("span").ToFactory()
	var spanTagString string = "<span>Hi</span>"
	var resultString string = beforePolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "Hi")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("span").DisallowWithoutAttributes("span").ToFactory())
	resultString = afterPolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "Hi")
}

func TestHtmlTagSkipPolicy4(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("span").AllowWithoutAttributes("span").ToFactory()
	var spanTagString string = "<span>Hi</span>"
	var resultString string = beforePolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "<span>Hi</span>")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("span").ToFactory())
	resultString = afterPolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "<span>Hi</span>")
}

func TestHtmlTagSkipPolicy5(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("span").AllowWithoutAttributes("span").ToFactory()
	var spanTagString string = "<span>Hi</span>"
	var resultString string = beforePolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "<span>Hi</span>")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("span").AllowWithoutAttributes("span").ToFactory())
	resultString = afterPolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "<span>Hi</span>")
}

func TestHtmlTagSkipPolicy6(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("span").AllowWithoutAttributes("span").ToFactory()
	var spanTagString string = "<span>Hi</span>"
	var resultString string = beforePolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "<span>Hi</span>")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("span").DisallowWithoutAttributes("span").ToFactory())
	resultString = afterPolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "Hi")
}

func TestHtmlTagSkipPolicy7(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("span").DisallowWithoutAttributes("span").ToFactory()
	var spanTagString string = "<span>Hi</span>"
	var resultString string = beforePolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "Hi")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("span").ToFactory())
	resultString = afterPolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "Hi")
}

func TestHtmlTagSkipPolicy8(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("span").DisallowWithoutAttributes("span").ToFactory()
	var spanTagString string = "<span>Hi</span>"
	var resultString string = beforePolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "Hi")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("span").AllowWithoutAttributes("span").ToFactory())
	resultString = afterPolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "<span>Hi</span>")
}

func TestHtmlTagSkipPolicy9(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("span").DisallowWithoutAttributes("span").ToFactory()
	var spanTagString string = "<span>Hi</span>"
	var resultString string = beforePolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "Hi")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("span").DisallowWithoutAttributes("span").ToFactory())
	resultString = afterPolicy.Sanitize(spanTagString)
	assertEq(t, resultString, "Hi")
}

func TestHtmlTagSkipPolicy10(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("p").ToFactory()
	var pTagString string = "<p>Hi</p>"
	var resultString string = beforePolicy.Sanitize(pTagString)
	assertEq(t, resultString, "<p>Hi</p>")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("p").ToFactory())
	resultString = afterPolicy.Sanitize(pTagString)
	assertEq(t, resultString, "<p>Hi</p>")
}

func TestHtmlTagSkipPolicy11(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("p").ToFactory()
	var pTagString string = "<p>Hi</p>"
	var resultString string = beforePolicy.Sanitize(pTagString)
	assertEq(t, resultString, "<p>Hi</p>")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("p").AllowWithoutAttributes("p").ToFactory())
	resultString = afterPolicy.Sanitize(pTagString)
	assertEq(t, resultString, "<p>Hi</p>")
}

func TestHtmlTagSkipPolicy12(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("p").ToFactory()
	var pTagString string = "<p>Hi</p>"
	var resultString string = beforePolicy.Sanitize(pTagString)
	assertEq(t, resultString, "<p>Hi</p>")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("p").DisallowWithoutAttributes("p").ToFactory())
	resultString = afterPolicy.Sanitize(pTagString)
	assertEq(t, resultString, "Hi")
}

func TestHtmlTagSkipPolicy13(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("p").AllowWithoutAttributes("p").ToFactory()
	var pTagString string = "<p>Hi</p>"
	var resultString string = beforePolicy.Sanitize(pTagString)
	assertEq(t, resultString, "<p>Hi</p>")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("p").ToFactory())
	resultString = afterPolicy.Sanitize(pTagString)
	assertEq(t, resultString, "<p>Hi</p>")
}

func TestHtmlTagSkipPolicy14(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("p").AllowWithoutAttributes("p").ToFactory()
	var pTagString string = "<p>Hi</p>"
	var resultString string = beforePolicy.Sanitize(pTagString)
	assertEq(t, resultString, "<p>Hi</p>")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("p").AllowWithoutAttributes("p").ToFactory())
	resultString = afterPolicy.Sanitize(pTagString)
	assertEq(t, resultString, "<p>Hi</p>")
}

func TestHtmlTagSkipPolicy15(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("p").AllowWithoutAttributes("p").ToFactory()
	var pTagString string = "<p>Hi</p>"
	var resultString string = beforePolicy.Sanitize(pTagString)
	assertEq(t, resultString, "<p>Hi</p>")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("p").DisallowWithoutAttributes("p").ToFactory())
	resultString = afterPolicy.Sanitize(pTagString)
	assertEq(t, resultString, "Hi")
}

func TestHtmlTagSkipPolicy16(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("p").DisallowWithoutAttributes("p").ToFactory()
	var pTagString string = "<p>Hi</p>"
	var resultString string = beforePolicy.Sanitize(pTagString)
	assertEq(t, resultString, "Hi")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("p").ToFactory())
	resultString = afterPolicy.Sanitize(pTagString)
	assertEq(t, resultString, "Hi")
}

func TestHtmlTagSkipPolicy17(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("p").DisallowWithoutAttributes("p").ToFactory()
	var pTagString string = "<p>Hi</p>"
	var resultString string = beforePolicy.Sanitize(pTagString)
	assertEq(t, resultString, "Hi")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("p").AllowWithoutAttributes("p").ToFactory())
	resultString = afterPolicy.Sanitize(pTagString)
	assertEq(t, resultString, "<p>Hi</p>")
}

func TestHtmlTagSkipPolicy18(t *testing.T) {
	var beforePolicy *PolicyFactory = NewPolicyBuilder().AllowElements("p").DisallowWithoutAttributes("p").ToFactory()
	var pTagString string = "<p>Hi</p>"
	var resultString string = beforePolicy.Sanitize(pTagString)
	assertEq(t, resultString, "Hi")
	var afterPolicy *PolicyFactory = beforePolicy.And(NewPolicyBuilder().AllowElements("p").DisallowWithoutAttributes("p").ToFactory())
	resultString = afterPolicy.Sanitize(pTagString)
	assertEq(t, resultString, "Hi")
}
