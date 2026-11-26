package sanitize

import (
	"testing"
)
var TEXT_SCHEMA CssSchema = jCssSchemaOf([]string{"color", "background-color"}...)
var BOX_SCHEMA CssSchema = jCssSchemaOf([]string{"width", "height"}...)
var IMAGE_SCHEMA CssSchema = jCssSchemaOf([]string{"background-image", "background-position"}...)

func TestDifferentSchemasOnDifferentElements(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("span", "div").AllowAttributes("style").Matching(TEXT_SCHEMA.ToAttributePolicy()).OnElements("span").AllowAttributes("style").Matching(BOX_SCHEMA.ToAttributePolicy()).OnElements("div").ToFactory()
	assertEq(t, policy.Sanitize("<span style=\"color: red; width: 10px\">x</span>"), "<span style=\"color:red\">x</span>")
	assertEq(t, policy.Sanitize("<div style=\"color: red; width: 10px\">x</div>"), "<div style=\"width:10px\">x</div>")
}

func TestStyleDroppedEntirelyWhenNothingSurvives(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("span", "div").AllowAttributes("style").Matching(BOX_SCHEMA.ToAttributePolicy()).OnElements("div").ToFactory()
	assertEq(t, policy.Sanitize("<div style=\"color: red\">x</div>"), "<div>x</div>")
	assertEq(t, policy.Sanitize("<span style=\"width: 10px\">x</span>"), "x")
}

func TestUrlsDroppedByDefault(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowStandardUrlProtocols().AllowAttributes("style").Matching(IMAGE_SCHEMA.ToAttributePolicy()).OnElements("div").ToFactory()
	assertEq(t, policy.Sanitize(("<div style=\"background-image: url(http://example.com/i.png)\">" + "x</div>")), "<div>x</div>")
	assertEq(t, policy.Sanitize(("<div style=\"background-image: url(http://example.com/i.png);" + " background-position: left\">x</div>")), "<div style=\"background-position:left\">x</div>")
}

func TestUrlRewriterHonored(t *testing.T) {
	// PORT-MANUAL(Unhandled): anonymous class: Function<String,String>
}

func TestCssEscapedQuoteStaysInsideUrl(t *testing.T) {
	var urlPolicy AttributePolicy = NewFilterUrlByProtocolAttributePolicy([]string{"https"})
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").Matching(IMAGE_SCHEMA.ToAttributePolicy(func(url) { return urlPolicy.Apply("img", "src", url) })).OnElements("div").ToFactory()
	var sanitized string = policy.Sanitize(("<div style=\"background-image:url('https://example.com/i\\27)" + ";color:red;x:(')\">x</div>"))
	assertEq(t, sanitized, ("<div style=\"background-image:url(&#39;" + "https://example.com/i%27%29;color:red;x:%28&#39;)\">x</div>"))
	assertEq(t, policy.Sanitize(sanitized), sanitized)
}

func TestUrlRewriterOutputIsCssEncoded(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").Matching(IMAGE_SCHEMA.ToAttributePolicy(func(url) string { return "https://example.com/a'\\\x0d\x0a b" })).OnElements("div").ToFactory()
	assertEq(t, policy.Sanitize(("<div style=\"background-image:url(https://example.com/i.png)\">" + "x</div>")), ("<div style=\"background-image:url(&#39;" + "https://example.com/a%27%5c%0d%0a%20b&#39;)\">x</div>"))
}

func TestNullUrlRewriterRejected(t *testing.T) {
	// PORT-MANUAL(Unhandled): assertThrows: assertThrows
}

func TestJoinsWithGlobalAllowStyling(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("span", "div").allowStylingWithSchema(BOX_SCHEMA).AllowAttributes("style").Matching(TEXT_SCHEMA.ToAttributePolicy()).OnElements("span").ToFactory()
	assertEq(t, policy.Sanitize("<span style=\"color: red; width: 10px\">x</span>"), "x")
	assertEq(t, policy.Sanitize("<div style=\"color: red; width: 10px\">x</div>"), "<div style=\"width:10px\">x</div>")
	var overlapping *PolicyFactory = NewPolicyBuilder().AllowElements("span").allowStylingWithSchema(jCssSchemaOf([]string{"color", "width"}...)).AllowAttributes("style").Matching(jCssSchemaOf([]string{"color"}...).ToAttributePolicy()).OnElements("span").ToFactory()
	assertEq(t, overlapping.Sanitize("<span style=\"color: red; width: 10px\">x</span>"), "<span style=\"color:red\">x</span>")
}

func TestJoiningDoesNotWidenUrlPolicy(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("p", "div").AllowStandardUrlProtocols().allowStylingWithSchema(IMAGE_SCHEMA).AllowUrlsInStyles(IdentityAttributePolicy).AllowAttributes("style").Matching(IMAGE_SCHEMA.ToAttributePolicy()).OnElements("div").ToFactory()
	assertEq(t, policy.Sanitize(("<p style=\"background-image: url(http://example.com/i.png)\">" + "x</p>")), ("<p style=\"background-image:url(&#39;http://example.com/i.png&#39;)\">" + "x</p>"))
	assertEq(t, policy.Sanitize(("<div style=\"background-image: url(http://example.com/i.png)\">" + "x</div>")), "<div>x</div>")
}

func TestCallerRewriterNeverSeesADroppedUrl(t *testing.T) {
	// PORT-MANUAL(Unhandled): anonymous class: Function<String,String>
}

func TestReusingFilterUrlByProtocol(t *testing.T) {
	var urlPolicy AttributePolicy = NewFilterUrlByProtocolAttributePolicy([]string{"https", "mailto"})
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("div").AllowAttributes("style").Matching(IMAGE_SCHEMA.ToAttributePolicy(func(url) { return urlPolicy.Apply("img", "src", url) })).OnElements("div").ToFactory()
	assertEq(t, policy.Sanitize(("<div style=\"background-image: url(https://example.com/i.png)\">" + "x</div>")), ("<div style=\"background-image:url(&#39;" + "https://example.com/i.png&#39;)\">x</div>"))
	assertEq(t, policy.Sanitize(("<div style=\"background-image: url(http://example.com/i.png)\">" + "x</div>")), "<div>x</div>")
}

func TestJoinedRewritersRunInTurn(t *testing.T) {
	// PORT-MANUAL(Unhandled): anonymous class: Function<String,String>
}
