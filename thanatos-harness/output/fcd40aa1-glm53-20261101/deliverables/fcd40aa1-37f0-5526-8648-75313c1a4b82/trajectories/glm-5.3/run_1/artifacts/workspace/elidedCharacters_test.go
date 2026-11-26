package sanitize

import (
	"testing"
)
var DISCOURAGED []string
var LINKS_WITH_TITLES *PolicyFactory = NewPolicyBuilder().AllowElements("a", "b").AllowAttributes("href", "title").OnElements("a").AllowStandardUrlProtocols().ToFactory()

func describe(d string) string {
	// PORT-MANUAL(Unhandled): String.format: format
}

func TestRemoveDiscouragedCharacterFromTagStart(t *testing.T) {
	for _, d := range DISCOURAGED {
		var html string = Sanitizers.Blocks.Sanitize((("<" + d) + "h1></h1>"))
		assertEqMsg(t, describe(d), html, "&lt;h1&gt;")
	}
	assertEq(t, Sanitizers.Blocks.Sanitize("<h1></h1>"), "<h1></h1>")
}

func TestRemoveDiscouragedCharacterFromInsideTag(t *testing.T) {
	for _, d := range DISCOURAGED {
		var html string = Sanitizers.Blocks.Sanitize((("<h" + d) + "1></h1>"))
		assertEqMsg(t, describe(d), html, "")
	}
	assertEq(t, Sanitizers.Blocks.Sanitize("<h1></h1>"), "<h1></h1>")
}

func TestRemoveDiscouragedCharacterFromTagEnd(t *testing.T) {
	for _, d := range DISCOURAGED {
		var html string = Sanitizers.Blocks.Sanitize((("<h1" + d) + "></h1>"))
		assertEqMsg(t, describe(d), html, "")
	}
	assertEq(t, Sanitizers.Blocks.Sanitize("<h1></h1>"), "<h1></h1>")
}

func TestRemoveDiscouragedCharacterFromEndWhenEncoding(t *testing.T) {
	for _, d := range DISCOURAGED {
		var builder *jStringBuilder = &jStringBuilder{}
		encodePcdataOnto(("Hello" + d), builder)
		assertEqMsg(t, describe(d), builder.String(), "Hello")
	}
}

func TestRemoveDiscouragedCharacterFromMiddleWhenEncoding(t *testing.T) {
	for _, d := range DISCOURAGED {
		var builder *jStringBuilder = &jStringBuilder{}
		encodePcdataOnto((("Hel" + d) + "lo"), builder)
		assertEqMsg(t, describe(d), builder.String(), "Hello")
	}
}

func TestRemoveDiscouragedCharacterFromStartWhenEncoding(t *testing.T) {
	for _, d := range DISCOURAGED {
		var builder *jStringBuilder = &jStringBuilder{}
		encodePcdataOnto((d + "Hello"), builder)
		assertEqMsg(t, describe(d), builder.String(), "Hello")
	}
}

func TestDiscouragedCharacterIsStrippedWhenDecoding(t *testing.T) {
	for _, d := range DISCOURAGED {
		var m string = describe(d)
		assertEqMsg(t, m, decodeHtml((("Hel"+d)+"lo"), false), "Hello")
		assertEqMsg(t, m, decodeHtml((("Hel"+d)+"lo"), true), "Hello")
		assertEqMsg(t, m, decodeHtml((("&l"+d)+"t;"), false), "&lt;")
	}
}

func TestDiscouragedCharacterDoesNotHideAScriptTag(t *testing.T) {
	for _, d := range DISCOURAGED {
		var m string = describe(d)
		assertEqMsg(t, m, LINKS_WITH_TITLES.Sanitize((("<" + d) + "script>alert(1)</script>")), "&lt;script&gt;alert(1)")
		assertEqMsg(t, m, LINKS_WITH_TITLES.Sanitize((("<s" + d) + "cript>alert(1)</script>")), "alert(1)")
		assertEqMsg(t, m, LINKS_WITH_TITLES.Sanitize((("<b" + d) + ">x</b>")), "x")
	}
}

func TestDiscouragedCharacterDoesNotSplitAnAttribute(t *testing.T) {
	for _, d := range DISCOURAGED {
		var m string = describe(d)
		assertEqMsg(t, m, LINKS_WITH_TITLES.Sanitize((("<a" + d) + "href=\"javascript:alert(1)\">x</a>")), "x")
		assertEqMsg(t, m, LINKS_WITH_TITLES.Sanitize((("<a href=\"/\" title=" + d) + "onclick=alert(1)>x</a>")), "<a href=\"/\" title=\"onclick&#61;alert(1)\">x</a>")
		assertEqMsg(t, m, LINKS_WITH_TITLES.Sanitize((("<a href=\"/\" title=\"" + d) + "onclick=alert(1)\">x</a>")), "<a href=\"/\" title=\"onclick&#61;alert(1)\">x</a>")
	}
}

func TestDiscouragedCharacterDoesNotHideAUrlProtocol(t *testing.T) {
	for _, d := range DISCOURAGED {
		var m string = describe(d)
		assertEqMsg(t, m, LINKS_WITH_TITLES.Sanitize((("<a href=\"java" + d) + "script:alert(1)\">x</a>")), "x")
		assertEqMsg(t, m, LINKS_WITH_TITLES.Sanitize((("<a href=\"javascript&" + d) + "#58;alert(1)\">x</a>")), "<a href=\"javascript&amp;#58;alert%281%29\">x</a>")
	}
}

func TestSurrogatePairsAreKept(t *testing.T) {
	var sb *jStringBuilder = &jStringBuilder{}
	encodePcdataOnto("a😀b", sb)
	assertEq(t, sb.String(), "a&#x1f600;b")
	assertEq(t, LINKS_WITH_TITLES.Sanitize("<b>a😀b</b>"), "<b>a&#x1f600;b</b>")
	sb.SetLength(0)
	encodePcdataOnto("a🿽b🿾🿿", sb)
	assertEq(t, sb.String(), "a&#x1fffd;b")
}

func TestFormFeedIsTagWhitespaceButElidedFromText(t *testing.T) {
	assertEq(t, LINKS_WITH_TITLES.Sanitize("<b\x0c>x</b>"), "<b>x</b>")
	var sb *jStringBuilder = &jStringBuilder{}
	encodePcdataOnto("a\x0cb", sb)
	assertEq(t, sb.String(), "ab")
}

func TestCarriageReturnsAreNormalizedToLineFeeds(t *testing.T) {
	assertEq(t, LINKS_WITH_TITLES.Sanitize("a\x0d\x0ab\x0dc\x0a\x0d"), "a\x0ab\x0ac\x0a\x0a")
	assertEq(t, LINKS_WITH_TITLES.Sanitize("a&#13;b"), "a\x0ab")
	assertEq(t, LINKS_WITH_TITLES.Sanitize("<a href=\"/\" title=\"a\x0d\x0ab\">x</a>"), "<a href=\"/\" title=\"a\x0ab\">x</a>")
}
