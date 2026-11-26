package sanitize

import (
	"testing"
)
func TestFormatting(t *testing.T) {
	assertEq(t, Sanitizers.Formatting.Sanitize(nil), "")
	assertEq(t, Sanitizers.Formatting.Sanitize(""), "")
	assertEq(t, Sanitizers.Formatting.Sanitize("Hello, World!"), "Hello, World!")
	assertEq(t, Sanitizers.Formatting.Sanitize("Hello, <b>World</b>!"), "Hello, <b>World</b>!")
	assertEq(t, Sanitizers.Formatting.Sanitize("<p>Hello, <b onclick=alert(1337)>World</b>!</p>"), "Hello, <b>World</b>!")
}

func TestBlockElements(t *testing.T) {
	assertEq(t, Sanitizers.Blocks.Sanitize(nil), "")
	assertEq(t, Sanitizers.Blocks.Sanitize("Hello, World!"), "Hello, World!")
	assertEq(t, Sanitizers.Blocks.Sanitize("Hello, <b>World</b>!"), "Hello, World!")
	assertEq(t, Sanitizers.Blocks.Sanitize("<p onclick=alert(1337)>Hello, <b>World</b>!</p>"), "<p>Hello, World!</p>")
}

func TestBlockAndFormattingElements(t *testing.T) {
	var s *PolicyFactory = Sanitizers.Blocks.And(Sanitizers.Formatting)
	var r1 *PolicyFactory = Sanitizers.Blocks.And(Sanitizers.Formatting).And(Sanitizers.Blocks)
	var r2 *PolicyFactory = Sanitizers.Blocks.And(Sanitizers.Formatting).And(Sanitizers.Formatting)
	for _, f := range []*PolicyFactory{s, r1, r2} {
		assertEq(t, f.Sanitize(nil), "")
		assertEq(t, f.Sanitize("Hello, World!"), "Hello, World!")
		assertEq(t, f.Sanitize("Hello, <b>World</b>!"), "Hello, <b>World</b>!")
		assertEq(t, f.Sanitize("<p onclick=alert(1337)>Hello, <b>World</b>!</p>"), "<p>Hello, <b>World</b>!</p>")
	}
}

func TestStylesAndFormatting(t *testing.T) {
	var sanitizer *PolicyFactory = Sanitizers.Formatting.And(Sanitizers.Blocks).And(Sanitizers.Styles).And(Sanitizers.Links)
	var input string = (("<span style=\"font-weight:bold;" + "text-decoration:underline;background-color:yellow\"") + ">aaaaaaaaaaaaaaaaaaaaaaa</span>")
	var got string = sanitizer.Sanitize(input)
	var want string = input
	assertEq(t, got, want)
}

func TestAndIntersects(t *testing.T) {
	var restrictedLink *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowUrlProtocols("https").AllowAttributes("href", "title").OnElements("a").ToFactory()
	var inline *PolicyFactory = Sanitizers.Formatting.And(Sanitizers.Links)
	var inputHtml string = ("<a href='http://foo.com/'>Hello, <b>World</b></a>" + "<a title='!' href='https://foo.com/#!'>!</a>")
	var and1 *PolicyFactory = restrictedLink.And(inline)
	var and2 *PolicyFactory = inline.And(restrictedLink)
	assertEqMsg(t, "https-only links", restrictedLink.Sanitize(inputHtml), "Hello, World<a title=\"!\" href=\"https://foo.com/#!\">!</a>")
	assertEqMsg(t, "inline els", inline.Sanitize(inputHtml), ("<a href=\"http://foo.com/\" rel=\"nofollow\">Hello, <b>World</b></a>" + "<a href=\"https://foo.com/#!\" rel=\"nofollow\">!</a>"))
	assertEqMsg(t, "https-only links and inline els", and1.Sanitize(inputHtml), ("Hello, <b>World</b>" + "<a title=\"!\" href=\"https://foo.com/#!\" rel=\"nofollow\">!</a>"))
	assertEqMsg(t, "inline els and https-only links", and2.Sanitize(inputHtml), ("Hello, <b>World</b>" + "<a title=\"!\" href=\"https://foo.com/#!\" rel=\"nofollow\">!</a>"))
}

func TestImages(t *testing.T) {
	var s *PolicyFactory = Sanitizers.Images
	assertEq(t, s.Sanitize("<a href=\"javascript:alert(1337)\">foo</a>"), "foo")
	assertEq(t, s.Sanitize("<img src=\"foo.gif\">"), "<img src=\"foo.gif\" />")
	assertEq(t, s.Sanitize("<img src=\"javascript://alert(1337)\">"), "")
	assertEq(t, s.Sanitize("<img src=\"x.gif\" alt=\"y\" width=96 height=64 border=0>"), ("<img src=\"x.gif\" alt=\"y\"" + " width=\"96\" height=\"64\" border=\"0\" />"))
	assertEq(t, s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=64 border=0>"), "<img src=\"x.png\" alt=\"y\" height=\"64\" border=\"0\" />")
	assertEq(t, s.Sanitize("<img src=\"test.jpg\" loading=\"lazy\">"), "<img src=\"test.jpg\" loading=\"lazy\" />")
	assertEq(t, s.Sanitize("<img src=\"test.jpg\" loading=\"eager\">"), "<img src=\"test.jpg\" loading=\"eager\" />")
	assertEq(t, s.Sanitize("<img src=\"test.jpg\" loading=\"auto\">"), "<img src=\"test.jpg\" />")
	assertEq(t, s.Sanitize("<img src=\"test.jpg\" loading=\"javascript:alert(1337)\">"), "<img src=\"test.jpg\" />")
}

func TestIntegerAttributePolicy(t *testing.T) {
	var s *PolicyFactory = Sanitizers.Images
	assertEq(t, s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=0 border=0>"), "<img src=\"x.png\" alt=\"y\" height=\"0\" border=\"0\" />")
	assertEq(t, s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=069 border=0>"), "<img src=\"x.png\" alt=\"y\" height=\"069\" border=\"0\" />")
	assertEq(t, s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=64.43 border=0>"), "<img src=\"x.png\" alt=\"y\" height=\"64\" border=\"0\" />")
	assertEq(t, s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=-64 border=0>"), "<img src=\"x.png\" alt=\"y\" border=\"0\" />")
	assertEq(t, s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=\"\" border=0>"), "<img src=\"x.png\" alt=\"y\" border=\"0\" />")
	assertEq(t, s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=.43 border=0>"), "<img src=\"x.png\" alt=\"y\" border=\"0\" />")
	assertEq(t, s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=something border=0>"), "<img src=\"x.png\" alt=\"y\" border=\"0\" />")
	assertEq(t, s.Sanitize("<img src=\"x.png\" alt=\"y\" width=\"widgy\" height=596thin border=0>"), "<img src=\"x.png\" alt=\"y\" border=\"0\" />")
}

func TestTableColspanRowspan(t *testing.T) {
	var s *PolicyFactory = Sanitizers.Tables
	assertEq(t, s.Sanitize("<table><tr><td colspan=\"3\">cell</td></tr></table>"), "<table><tbody><tr><td colspan=\"3\">cell</td></tr></tbody></table>")
	assertEq(t, s.Sanitize("<table><tr><td rowspan=\"4\">cell</td></tr></table>"), "<table><tbody><tr><td rowspan=\"4\">cell</td></tr></tbody></table>")
	assertEq(t, s.Sanitize("<table><tr><td colspan=\"three\">cell</td></tr></table>"), "<table><tbody><tr><td>cell</td></tr></tbody></table>")
	assertEq(t, s.Sanitize("<table><tr><td colspan=\"3.5\">cell</td></tr></table>"), "<table><tbody><tr><td colspan=\"3\">cell</td></tr></tbody></table>")
}

func TestTableHeadersAndScope(t *testing.T) {
	var s *PolicyFactory = Sanitizers.Tables
	assertEq(t, s.Sanitize("<table><tr><th scope=\"col\">h</th></tr></table>"), "<table><tbody><tr><th scope=\"col\">h</th></tr></tbody></table>")
	assertEq(t, s.Sanitize("<table><tr><th scope=\"RowGroup\">h</th></tr></table>"), "<table><tbody><tr><th scope=\"rowgroup\">h</th></tr></tbody></table>")
	assertEq(t, s.Sanitize("<table><tr><th scope=\"random\">h</th></tr></table>"), "<table><tbody><tr><th>h</th></tr></tbody></table>")
	assertEq(t, s.Sanitize("<table><tr><th scope=\"col row\">h</th></tr></table>"), "<table><tbody><tr><th>h</th></tr></tbody></table>")
	assertEq(t, s.Sanitize("<table><tr><td scope=\"col\">c</td></tr></table>"), "<table><tbody><tr><td>c</td></tr></tbody></table>")
	assertEq(t, s.Sanitize(("<table><tr><th headers=\"h1\">h</th>" + "<td headers=\"h1 h2\">c</td></tr></table>")), ("<table><tbody><tr><th headers=\"h1\">h</th>" + "<td headers=\"h1 h2\">c</td></tr></tbody></table>"))
	assertEq(t, s.Sanitize("<table><tr><td headers=\"  h-1 \x09 h.2:x  \">c</td></tr></table>"), "<table><tbody><tr><td headers=\"h-1 h.2:x\">c</td></tr></tbody></table>")
	assertEq(t, s.Sanitize("<table><tr><td headers=\"\">c</td></tr></table>"), "<table><tbody><tr><td>c</td></tr></tbody></table>")
	assertEq(t, s.Sanitize("<table><tr><td headers=\"   \">c</td></tr></table>"), "<table><tbody><tr><td>c</td></tr></tbody></table>")
	assertEq(t, s.Sanitize("<table><tr><td headers=\"h1,h2\">c</td></tr></table>"), "<table><tbody><tr><td>c</td></tr></tbody></table>")
	assertEq(t, s.Sanitize("<table><tr><td headers=\"javascript:alert(1)\">c</td></tr></table>"), "<table><tbody><tr><td>c</td></tr></tbody></table>")
	assertEq(t, s.Sanitize(("<table><tr><td headers=\"h1&quot; onmouseover=&quot;alert(1)\">" + "c</td></tr></table>")), "<table><tbody><tr><td>c</td></tr></tbody></table>")
	assertEq(t, s.Sanitize("<table><tr><td headers=\"hé\">c</td></tr></table>"), "<table><tbody><tr><td>c</td></tr></tbody></table>")
}

func TestLinks(t *testing.T) {
	var s *PolicyFactory = Sanitizers.Links
	assertEq(t, s.Sanitize("<a href=\"foo.html\">Link text</a>"), "<a href=\"foo.html\" rel=\"nofollow\">Link text</a>")
	assertEq(t, s.Sanitize("<a href=\"foo.html\" onclick=\"alert(1337)\">Link text</a>"), "<a href=\"foo.html\" rel=\"nofollow\">Link text</a>")
	assertEq(t, s.Sanitize(("<a href=\"http://example.com/x.html\"" + " onclick=\"alert(1337)\">Link text</a>")), "<a href=\"http://example.com/x.html\" rel=\"nofollow\">Link text</a>")
	assertEq(t, s.Sanitize(("<a href=\"https://example.com/x.html\"" + " onclick=\"alert(1337)\">Link text</a>")), "<a href=\"https://example.com/x.html\" rel=\"nofollow\">Link text</a>")
	assertEq(t, s.Sanitize(("<a href=\"HTTPS://example.com/x.html\"" + " onclick=\"alert(1337)\">Link text</a>")), "<a href=\"HTTPS://example.com/x.html\" rel=\"nofollow\">Link text</a>")
	assertEq(t, s.Sanitize(("<a href=\"//example.com/x.html\"" + " onclick=\"alert(1337)\">Link text</a>")), "<a href=\"//example.com/x.html\" rel=\"nofollow\">Link text</a>")
	assertEq(t, s.Sanitize(("<a href=\"javascript:alert(1337).html\"" + " onclick=\"alert(1337)\">Link text</a>")), "Link text")
	assertEq(t, s.Sanitize("<a name=\"header\" id=\"header\">Header text</a>"), "Header text")
}

func TestLinksRelAttributeAdditionsOrder(t *testing.T) {
	var pf *PolicyFactory = Sanitizers.Links.And(NewPolicyBuilder().AllowElements("a").RequireRelsOnLinks("noopener", "noreferrer").ToFactory())
	assertEq(t, pf.Sanitize("<a href=\"foo.html\">Link text</a>"), "<a href=\"foo.html\" rel=\"nofollow noopener noreferrer\">Link text</a>")
	pf = Sanitizers.Links.And(NewPolicyBuilder().AllowElements("a").RequireRelsOnLinks("noreferrer", "noopener").ToFactory())
	assertEq(t, pf.Sanitize("<a href=\"foo.html\">Link text</a>"), "<a href=\"foo.html\" rel=\"nofollow noreferrer noopener\">Link text</a>")
}

func TestExplicitlyAllowedProtocolsAreCaseInsensitive(t *testing.T) {
	var s *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href").OnElements("a").AllowStandardUrlProtocols().AllowUrlProtocols("file").ToFactory()
	var input string = ((("<a href='file:///etc/passwd'>Copy and paste this into email</a>" + "<a href='FILE:///etc/passwd'>Or this one</a>") + "<a href='FİLE:///etc/passwd'>not with Turkish dotted I's</a>") + "<a href='fail:///etc/passed'>The fail protocol needs to happen</a>")
	var want string = ((("<a href=\"file:///etc/passwd\">Copy and paste this into email</a>" + "<a href=\"FILE:///etc/passwd\">Or this one</a>") + "not with Turkish dotted I&#39;s") + "The fail protocol needs to happen")
	assertEq(t, s.Sanitize(input), want)
}

func TestIssue9StylesInTables(t *testing.T) {
	var input string = (((((((((((((((("" + "<table style=\"color: rgb(0, 0, 0);") + " font-family: Arial, Geneva, sans-serif;\">") + "<tbody>") + "<tr>") + "<th>Column One</th><th>Column Two</th>") + "</tr>") + "<tr>") + "<td align=\"center\"") + " style=\"background-color: rgb(255, 255, 254);\">") + "<font size=\"2\">Size 2</font></td>") + "<td align=\"center\"") + " style=\"background-color: rgb(255, 255, 254);\">") + "<font size=\"7\">Size 7</font></td>") + "</tr>") + "</tbody>") + "</table>")
	var s *PolicyFactory = NewPolicyBuilder().AllowElements("table", "tbody", "thead", "tr", "td", "th").AllowCommonBlockElements().AllowCommonInlineFormattingElements().allowStyling().AllowAttributes("align").MatchingValues(true, "left", "center", "right").OnElements("table", "tr", "td", "th").AllowAttributes("size").OnElements("font", "img").ToFactory()
	var sanitized string = (((((((((((((((("" + "<table style=\"color:rgb( 0 , 0 , 0 );") + "font-family:&#39;Arial&#39; , &#39;Geneva&#39; , sans-serif\">") + "<tbody>") + "<tr>") + "<th>Column One</th><th>Column Two</th>") + "</tr>") + "<tr>") + "<td align=\"center\"") + " style=\"background-color:rgb( 255 , 255 , 254 )\">") + "<font size=\"2\">Size 2</font></td>") + "<td align=\"center\"") + " style=\"background-color:rgb( 255 , 255 , 254 )\">") + "<font size=\"7\">Size 7</font></td>") + "</tr>") + "</tbody>") + "</table>")
	assertEq(t, s.Sanitize(input), sanitized)
}

func TestSkipIfEmptyUnionsProperly(t *testing.T) {
	var extras *PolicyFactory = NewPolicyBuilder().AllowWithoutAttributes("span", "div").AllowElements("span", "div", "textarea").AllowAttributes("disabled").OnElements("textarea").DisallowWithoutAttributes("textarea").ToFactory()
	var policy *PolicyFactory = Sanitizers.Formatting.And(Sanitizers.Blocks).And(Sanitizers.Images).And(Sanitizers.Styles).And(extras)
	var input string = ("<textarea>text</textarea><textarea disabled></textarea>" + "<div onclick='redirect()'><span>Styled by span</span></div>")
	var want string = ("text<textarea disabled=\"disabled\"></textarea>" + "<div><span>Styled by span</span></div>")
	assertEq(t, policy.Sanitize(input), want)
}

func TestDeeplyNestedCssFunctionsDoNotOverflowTheStack(t *testing.T) {
	var policy *PolicyFactory = Sanitizers.Styles.And(Sanitizers.Blocks)
	var depth int = 200000
	var opens *jStringBuilder = jStringBuilderOf((depth * 4))
	var closes *jStringBuilder = jStringBuilderOf(depth)
	for i := 0; i < depth; i++ {
		opens.Append("rgb(")
		closes.Append(')')
	}
	assertEq(t, policy.Sanitize((((("<div style=\"color:" + jToString(opens)) + "1") + jToString(closes)) + "\">x</div>")), "<div>x</div>")
	assertEq(t, policy.Sanitize((((("<div style=\"color: red; width: " + jToString(opens)) + "1") + jToString(closes)) + "; background: blue\">x</div>")), "<div style=\"color:red;background:blue\">x</div>")
	assertEq(t, policy.Sanitize((("<div style=\"color: red; width: " + jToString(opens)) + "1\">x</div>")), "<div style=\"color:red\">x</div>")
}

func TestIssue30(t *testing.T) {
	var test string = "&nbsp;&gt;"
	var policy *PolicyFactory = Sanitizers.Formatting.And(Sanitizers.Blocks).And(Sanitizers.Styles)
	var safeHTML string = policy.Sanitize(test)
	assertEqMsg(t, test, safeHTML, " &gt;")
}

func TestScriptInTable(t *testing.T) {
	var input string = "<table>Hallo\x0d\x0a<script>SCRIPT</script>\x0aEnde\x0a\x0d"
	var pf *PolicyFactory = Sanitizers.Blocks.And(Sanitizers.Formatting).And(Sanitizers.Links).And(Sanitizers.Styles).And(Sanitizers.Images).And(Sanitizers.Tables)
	assertEq(t, pf.Sanitize(input), "<table></table>Hallo\x0a\x0aEnde\x0a\x0a")
}

func TestAndOrdering(t *testing.T) {
	var input string = (((("" + "xss<a href=\"http://www.google.de\" style=\"color:red\"") + " onmouseover=alert(1) onmousemove=\"alert(2)\" onclick=alert(3)>") + "g") + "<img src=\"http://example.org\"/>oogle</a>")
	var want string = (((("" + "xss<a href=\"http://www.google.de\" style=\"color:red\"") + " rel=\"nofollow\">") + "g") + "<img src=\"http://example.org\" />oogle</a>")
	for _, permutation := range newPermutations(Sanitizers.Blocks, Sanitizers.Images, Sanitizers.Styles, Sanitizers.Links) {
		var policyFactory *PolicyFactory = permutation.Get(0)
		for _, p := range permutation.SubList(1, permutation.Size()) {
			policyFactory = policyFactory.And(p)
		}
		var got string = policyFactory.Sanitize(input)
		assertEqMsg(t, permutation.String(), got, want)
	}
}

func TestAngularBindingsInSanitizedCode(t *testing.T) {
	var s *PolicyFactory = NewPolicyBuilder().AllowElements("a", "b", "title").AllowAttributes("href").OnElements("a").AllowAttributes("title").Globally().AllowStandardUrlProtocols().ToFactory()
	var unsafe string = (((((((("" + "<title>\x0a") + "Prevent Side Effects Due to {{expressions}} in angle brackets\x0a") + "</title>\x0a") + "<b>Also in {{regularTextNodes}}</b>\x0a") + "<b>Text nodes can be {<!-- split -->{Sneaky}}</b>\x0a") + "<b>Elided {<tags>{CanSplitToo}<span></span>}</b>\x0a") + "<a href='/{{path}}'>link</a>\x0a") + "<b title='{{title}}'>tag with title</b>\x0a")
	var sanitized string = s.Sanitize(unsafe)
	var safe string = ((((((((("" + "<title>\x0a") + "Prevent Side Effects Due to") + " {​{expressions}} in angle brackets\x0a") + "</title>\x0a") + "<b>Also in {<!-- -->{regularTextNodes}}</b>\x0a") + "<b>Text nodes can be {<!-- -->{Sneaky}}</b>\x0a") + "<b>Elided {<!-- -->{CanSplitToo}}</b>\x0a") + "<a href=\"/%7b%7bpath%7d%7d\">link</a>\x0a") + "<b title=\"{​{title}}\">tag with title</b>\x0a")
	assertEq(t, sanitized, safe)
}

func TestIssue46(t *testing.T) {
	var s *PolicyFactory = NewPolicyBuilder().AllowWithoutAttributes("span").AllowElements("span").ToFactory()
	var unsafe string = "<span onclick=alert(1337)>Foo</span>"
	var safe string = "<span>Foo</span>"
	var sanitized string = s.Sanitize(unsafe)
	assertEq(t, sanitized, safe)
}

func TestSpacesAroundURLAttributeValues(t *testing.T) {
	var s *PolicyFactory = NewPolicyBuilder().AllowStandardUrlProtocols().AllowElements("a").AllowAttributes("href").OnElements("a").ToFactory()
	var unsafe string = "<a href=\" http://example.com/ foo \x09 \">text</a>"
	var safe string = "<a href=\"http://example.com/%20foo\">text</a>"
	var sanitized string = s.Sanitize(unsafe)
	assertEq(t, sanitized, safe)
}

func TestStyleTagInTable(t *testing.T) {
	var input string = ((((("" + "<table>") + "<style></style>") + "<tr><td>Foo</td></tr>") + "<tr><td>Bar</td></tr>") + "</table>")
	var pf *PolicyFactory = Sanitizers.Blocks.And(Sanitizers.Formatting).And(Sanitizers.Tables)
	assertEq(t, pf.Sanitize(input), ((("<table><tbody>" + "<tr><td>Foo</td></tr>") + "<tr><td>Bar</td></tr>") + "</tbody></table>"))
}

func TestStyleTagsInAllTheWrongPlaces(t *testing.T) {
	var input string = ((("" + "<select><option><style><script>alert(1)</script></style></option></select>") + "<svg><style>.r { color: red }</style></svg>") + "<style>.b { color: blue }</style>")
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("option", "select", "style", "svg").AllowTextIn("style").ToFactory()
	assertEq(t, pf.Sanitize(input), ((((((("" + "<select><option>") + "<style></style>&lt;script&gt;alert(1)&lt;/script&gt;") + "</option></select>") + "<svg>") + "<style>.r { color: red }</style>") + "</svg>") + "<style>.b { color: blue }</style>"))
}

func TestSelectIsOdd(t *testing.T) {
	var input string = "<select><option><xmp><script>alert(1)</script></xmp></option></select>"
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("option", "select", "xmp").AllowTextIn("xmp", "option").ToFactory()
	assertEq(t, pf.Sanitize(input), ((("" + "<select><option><pre></pre>") + "&lt;script&gt;alert(1)&lt;/script&gt;") + "</option></select>"))
}

func TestOptionAllowsText(t *testing.T) {
	var input string = "<select><option><pre>code goes here</pre></option></select>"
	var pf *PolicyFactory = NewPolicyBuilder().AllowElements("option", "select", "pre").AllowTextIn("pre", "option").ToFactory()
	assertEq(t, pf.Sanitize(input), ((("" + "<select><option>") + "<pre>code goes here</pre>") + "</option></select>"))
}

func TestStyleGlobally(t *testing.T) {
	var policyBuilder *PolicyFactory = NewPolicyBuilder().AllowAttributes("style").Globally().AllowElements("a", "label", "h1", "h2", "h3", "h4", "h5", "h6").ToFactory()
	var input string = "<h1 style=\"color:green ;name:user ;\">This is some green text</h1>"
	var want string = "<h1 style=\"color:green\">This is some green text</h1>"
	assertEq(t, policyBuilder.Sanitize(input), want)
}

func TestStyleWithOtherAttributesGlobally(t *testing.T) {
	var policyBuilder *PolicyFactory = NewPolicyBuilder().AllowAttributes("style", "align").Globally().AllowElements("a", "label", "h1", "h2", "h3", "h4", "h5", "h6").ToFactory()
	var input string = ("<h1 style=\"color:green ;name:user ;\" align=\"center\">" + "This is some green centered text</h1>")
	var want string = ("<h1 style=\"color:green\" align=\"center\">" + "This is some green centered text</h1>")
	assertEq(t, policyBuilder.Sanitize(input), want)
}

func fac(n int) int {
	var ifac int = 1
	// PORT-MANUAL(Unhandled): primary: = n ; ++ i ) { int ifacp = ifac * i ;
}
