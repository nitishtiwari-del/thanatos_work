package sanitize

import (
	"testing"
)
// balancerTest holds the balancer a tag balancing test writes through, and the
// open and close tags that reach the renderer.  The original held these in
// fields of the test class and built them afresh before each test with
// an @BeforeEach.
type balancerTest struct {
	t                   *testing.T
	htmlOutputBuffer *jStringBuilder
	balancer            *TagBalancer
	emittedOpenElements int
	emittedCloseElements int
}

// newBalancerTest builds the balancer a test writes through: one that counts
// the tags the renderer emits, over a renderer that fails the test on any error
// it reports.
func newBalancerTest(t *testing.T) *balancerTest {
	bt := &balancerTest{t: t, htmlOutputBuffer: &jStringBuilder{}}
	renderer := NewStreamRenderer(jWriterOf(bt.htmlOutputBuffer), nil,
		func(message string) {
			failNow(t, "Unexpected renderer error: "+message)
		})
	counting := &countingWrapper{receiverWrapper{underlying: renderer}, bt}
	bt.balancer = NewTagBalancer(counting)
	return bt
}

// countingWrapper counts the open and close tags that pass through it, so that
// a test can check that the balancer emitted a document that balances.
type countingWrapper struct {
	receiverWrapper
	test *balancerTest
}

// OpenTag forwards the tag and counts it, unless it is a void element.
func (w *countingWrapper) OpenTag(elementName string, attrs *AttrList) {
	w.receiverWrapper.OpenTag(elementName, attrs)
	if !isVoidElement(canonicalElementName(elementName)) {
		w.test.emittedOpenElements++
	}
}

// CloseTag forwards the tag and counts it.
func (w *countingWrapper) CloseTag(elementName string) {
	w.receiverWrapper.CloseTag(elementName)
	w.test.emittedCloseElements++
}

func TestTagBalancing(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("html", newAttrList())
	balancer.OpenTag("head", newAttrList())
	balancer.OpenTag("title", newAttrList())
	balancer.Text("Hello, <<World>>!")
	balancer.CloseTag("TITLE")
	balancer.CloseTag("head")
	balancer.OpenTag("body", newAttrList())
	balancer.OpenTag("p", attrListOfPairs("id", "p'0"))
	balancer.Text("Hello,")
	balancer.OpenTag("Br", newAttrList())
	balancer.Text("<<World>>!")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), (("<html><head><title>Hello, &lt;&lt;World&gt;&gt;!</title></head>" + "<body><p id=\"p&#39;0\">Hello,") + "<br />&lt;&lt;World&gt;&gt;!</p></body></html>"))
}

func TestTagSoupIronedOut(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("i", newAttrList())
	balancer.Text("x")
	balancer.OpenTag("b", newAttrList())
	balancer.Text("y")
	balancer.CloseTag("i")
	balancer.Text("z")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<i>x<b>y</b></i><b>z</b>")
}

func TestListInListDirectly(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("ul", newAttrList())
	balancer.OpenTag("li", newAttrList())
	balancer.Text("foo")
	balancer.CloseTag("li")
	balancer.OpenTag("ul", newAttrList())
	balancer.OpenTag("li", newAttrList())
	balancer.Text("bar")
	balancer.CloseTag("li")
	balancer.CloseTag("ul")
	balancer.CloseTag("ul")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<ul><li>foo</li><li><ul><li>bar</li></ul></li></ul>")
}

func TestTextContent(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("title", newAttrList())
	balancer.Text("Hello, World!")
	balancer.CloseTag("title")
	balancer.Text("Hello, ")
	balancer.OpenTag("b", newAttrList())
	balancer.Text("World!")
	balancer.CloseTag("b")
	balancer.OpenTag("p", newAttrList())
	balancer.Text("Hello, ")
	balancer.OpenTag("textarea", newAttrList())
	balancer.Text("World!")
	balancer.CloseTag("textarea")
	balancer.CloseTag("p")
	balancer.OpenTag("h1", newAttrList())
	balancer.Text("Hello")
	balancer.OpenTag("style", attrListOfPairs("type", "text/css"))
	balancer.Text("\x0a.World {\x0a  color: blue\x0a}\x0a")
	balancer.CloseTag("style")
	balancer.CloseTag("h1")
	balancer.OpenTag("ul", newAttrList())
	balancer.Text("\x0a  ")
	balancer.OpenTag("li", newAttrList())
	balancer.Text("Hello,")
	balancer.CloseTag("li")
	balancer.Text("\x0a  ")
	balancer.Text("World!")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), ((((((("<title>Hello, World!</title>" + "Hello, <b>World!</b>") + "<p>Hello, <textarea>World!</textarea></p>") + "<h1>Hello") + "<style type=\"text/css\">\x0a") + ".World {\x0a  color: blue\x0a}\x0a") + "</style></h1>") + "<ul><li>Hello,</li><li>World!</li></ul>"))
}

func TestMismatchedHeaders(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("H1", newAttrList())
	balancer.Text("header")
	balancer.CloseTag("h1")
	balancer.Text("body")
	balancer.OpenTag("H2", newAttrList())
	balancer.Text("sub-header")
	balancer.CloseTag("h3")
	balancer.Text("sub-body")
	balancer.OpenTag("h3", newAttrList())
	balancer.Text("sub-sub-")
	balancer.CloseTag("hr")
	balancer.Text("header")
	balancer.OpenTag("h3", newAttrList())
	balancer.CloseTag("h3")
	balancer.Text("sub-sub-body")
	balancer.CloseTag("H4")
	balancer.CloseTag("h2")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), (("<h1>header</h1>body" + "<h2>sub-header</h2>sub-body") + "<h3>sub-sub-header</h3><h3></h3>sub-sub-body"))
}

func TestListNesting(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("ul", newAttrList())
	balancer.OpenTag("li", newAttrList())
	balancer.OpenTag("ul", newAttrList())
	balancer.OpenTag("li", newAttrList())
	balancer.Text("foo")
	balancer.CloseTag("li")
	balancer.CloseTag("li")
	balancer.OpenTag("ul", newAttrList())
	balancer.OpenTag("li", newAttrList())
	balancer.Text("bar")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<ul><li><ul><li>foo</li><li><ul><li>bar</li></ul></li></ul></li></ul>")
}

func TestTableNesting(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("table", newAttrList())
	balancer.OpenTag("tbody", newAttrList())
	balancer.OpenTag("tr", newAttrList())
	balancer.OpenTag("td", newAttrList())
	balancer.Text("foo")
	balancer.CloseTag("td")
	balancer.OpenTag("table", newAttrList())
	balancer.OpenTag("tbody", newAttrList())
	balancer.OpenTag("tr", newAttrList())
	balancer.OpenTag("th", newAttrList())
	balancer.Text("bar")
	balancer.CloseTag("table")
	balancer.CloseTag("table")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), ("<table><tbody><tr><td>foo</td></tr></tbody></table>" + "<table><tbody><tr><th>bar</th></tr></tbody></table>"))
}

func TestTagBalancingContentPushedOutOfATableIsClosedWhenTheTableResumes(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("table", newAttrList())
	balancer.OpenTag("div", newAttrList())
	balancer.Text("x")
	balancer.OpenTag("tr", newAttrList())
	balancer.OpenTag("td", newAttrList())
	balancer.Text("y")
	balancer.CloseTag("td")
	balancer.CloseTag("tr")
	balancer.CloseTag("div")
	balancer.CloseTag("table")
	balancer.Text("tail")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), ("<table></table><div>x</div>" + "<table><tbody><tr><td>y</td></tr></tbody></table>tail"))
}

func TestPushedOutRowAndRowGroupReturnWithTheTable(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("table", newAttrList())
	balancer.OpenTag("tbody", newAttrList())
	balancer.OpenTag("tr", newAttrList())
	balancer.OpenTag("td", newAttrList())
	balancer.Text("a")
	balancer.CloseTag("td")
	balancer.OpenTag("div", newAttrList())
	balancer.Text("x")
	balancer.OpenTag("td", newAttrList())
	balancer.Text("b")
	balancer.CloseTag("td")
	balancer.CloseTag("tr")
	balancer.CloseTag("table")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), ("<table><tbody><tr><td>a</td></tr></tbody></table><div>x</div>" + "<table><tbody><tr><td>b</td></tr></tbody></table>"))
}

func TestPushedOutTableEndsWithItsEndTag(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("table", newAttrList())
	balancer.OpenTag("div", newAttrList())
	balancer.Text("x")
	balancer.CloseTag("table")
	balancer.Text("tail")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<table></table><div>x</div>tail")
}

func TestPushedOutTableCountsTowardTheNestingLimit(t *testing.T) {
	bt := newBalancerTest(t)
	balancer.SetNestingLimit(3)
	balancer.OpenDocument()
	balancer.OpenTag("table", newAttrList())
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("p", newAttrList())
	balancer.OpenTag("span", newAttrList())
	balancer.Text("x")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<table></table><div><p>x</p></div>")
}

func TestListItemSiblingAtNestingLimitKeepsNestedListStable(t *testing.T) {
	bt := newBalancerTest(t)
	assertEq(t, renderBalancedEvents(7, "form", "label", "li", "span", "li", "tbody", "ol", "#x"), ("<form><label><ul><li><span></span></li><li><table><tbody>" + "</tbody></table><ol><li>x</li></ol></li></ul></label></form>"))
}

func TestDeferredFormattingKeepsDynamicNestingDepth(t *testing.T) {
	bt := newBalancerTest(t)
	balancer.SetNestingLimit(5)
	balancer.OpenDocument()
	balancer.OpenTag("table", newAttrList())
	balancer.OpenTag("form", newAttrList())
	balancer.OpenTag("b", newAttrList())
	balancer.SetNestingLimit(5)
	balancer.OpenTag("pre", newAttrList())
	balancer.OpenTag("s", newAttrList())
	balancer.OpenTag("col", newAttrList())
	balancer.SetNestingLimit(2)
	balancer.OpenTag("ul", newAttrList())
	balancer.OpenTag("br", newAttrList())
	balancer.Text("x")
	balancer.SetNestingLimit(8)
	balancer.OpenTag("ul", newAttrList())
	balancer.OpenTag("noscript", newAttrList())
	balancer.Text("x")
	// PORT-MANUAL(Unhandled): assertThrows: assertThrows
}

func TestPushedOutTableImpliedElementsRespectSmallNestingLimits(t *testing.T) {
	bt := newBalancerTest(t)
	expected := []string{"xytail", "<table></table>x<table></table>ytail", ("<table></table><div>x</div>" + "<table><tbody></tbody></table>ytail"), ("<table></table><div>x</div>" + "<table><tbody><tr></tr></tbody></table>ytail")}
	for limit := 0; limit < len(expected); limit++ {
		var out *jStringBuilder = &jStringBuilder{}
		var limited TagBalancer = NewTagBalancer(NewStreamRenderer(jWriterOf(out), func(x) void { return failNow(t, ("Unexpected renderer error: " + jToString(x))) }, nil))
		limited.SetNestingLimit(limit)
		limited.OpenDocument()
		limited.OpenTag("table", newAttrList())
		limited.OpenTag("div", newAttrList())
		limited.Text("x")
		limited.OpenTag("tr", newAttrList())
		limited.OpenTag("td", newAttrList())
		limited.Text("y")
		limited.CloseTag("td")
		limited.CloseTag("tr")
		limited.CloseTag("table")
		limited.Text("tail")
		limited.CloseDocument()
		assertEqMsg(t, ("limit " + jToString(limit)), out.String(), (expected)[limit])
	}
}

func TestTableFormRespectsSmallNestingLimits(t *testing.T) {
	bt := newBalancerTest(t)
	expected := []string{"xy", "<table></table>x<table></table>y", "<table><form></form></table>x<table><tbody></tbody></table>y", ("<table><form></form></table>x" + "<table><tbody><tr></tr></tbody></table>y"), ("<table><form></form></table>x" + "<table><tbody><tr><td>y</td></tr></tbody></table>")}
	for limit := 0; limit < len(expected); limit++ {
		var out *jStringBuilder = &jStringBuilder{}
		var limited TagBalancer = NewTagBalancer(NewStreamRenderer(jWriterOf(out), func(x) void { return failNow(t, ("Unexpected renderer error: " + jToString(x))) }, nil))
		limited.SetNestingLimit(limit)
		limited.OpenDocument()
		limited.OpenTag("table", newAttrList())
		limited.OpenTag("form", newAttrList())
		limited.Text("x")
		limited.OpenTag("tr", newAttrList())
		limited.OpenTag("td", newAttrList())
		limited.Text("y")
		limited.CloseDocument()
		assertEqMsg(t, ("limit " + jToString(limit)), out.String(), (expected)[limit])
	}
}

func TestFormPointerResetPairRespectsTheNestingLimit(t *testing.T) {
	bt := newBalancerTest(t)
	assertEq(t, renderBalancedEvents(3, "form", "table", "tbody", "/form"), "<form><table><tbody></tbody></table></form>")
	var factory *PolicyFactory = NewPolicyBuilder().AllowElements("form", "table", "tbody").AllowTextIn("form", "table", "tbody").AllowWithoutAttributes("form", "table", "tbody").ToFactory()
	var output *jStringBuilder = &jStringBuilder{}
	var open []string
	// PORT-MANUAL(KeyError): '3'
}

func TestDeferredFormRetirementKeepsRawEventsBalanced(t *testing.T) {
	bt := newBalancerTest(t)
	balancer.SetNestingLimit(3)
	balancer.OpenDocument()
	balancer.OpenTag("form", newAttrList())
	balancer.OpenTag("table", newAttrList())
	balancer.OpenTag("form", newAttrList())
	balancer.Text("x")
	balancer.CloseTag("form")
	balancer.OpenTag("tr", newAttrList())
	balancer.OpenTag("td", newAttrList())
	balancer.Text("y")
	balancer.CloseTag("td")
	balancer.CloseTag("tr")
	balancer.CloseTag("table")
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("form", newAttrList())
	balancer.Text("z")
	balancer.CloseTag("form")
	balancer.CloseTag("div")
	balancer.CloseTag("form")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), ("<form><table></table>x<table><tbody></tbody></table>y" + "<div></div></form><form>z</form>"))
	assertEq(t, bt.emittedCloseElements, bt.emittedOpenElements)
}

func TestNestingLimits(t *testing.T) {
	bt := newBalancerTest(t)
	balancer.SetNestingLimit(10)
	balancer.OpenDocument()
	var attrs []string = j8().ListOf()
	// PORT-MANUAL(Unhandled): primary: = 0 ; ) { balancer . openTag ( "div" , attrs ) ;
}

func TestExplicitCloseAtNestingLimit(t *testing.T) {
	bt := newBalancerTest(t)
	balancer.SetNestingLimit(3)
	balancer.OpenDocument()
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("span", newAttrList())
	balancer.Text("x")
	balancer.CloseTag("span")
	balancer.OpenTag("p", newAttrList())
	balancer.Text("y")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<div><div><span>x</span><p>y</p></div></div>")
	assertEq(t, bt.emittedCloseElements, bt.emittedOpenElements)
}

func TestImplicitCloseAtNestingLimit(t *testing.T) {
	bt := newBalancerTest(t)
	balancer.SetNestingLimit(3)
	balancer.OpenDocument()
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("textarea", newAttrList())
	balancer.Text("x")
	balancer.OpenTag("p", newAttrList())
	balancer.Text("y")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<div><div><textarea>x</textarea><p>y</p></div></div>")
	assertEq(t, bt.emittedCloseElements, bt.emittedOpenElements)
}

func TestAncestorCloseAtNestingLimit(t *testing.T) {
	bt := newBalancerTest(t)
	balancer.SetNestingLimit(3)
	balancer.OpenDocument()
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("span", newAttrList())
	balancer.Text("x")
	balancer.CloseTag("div")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<div><div><span>x</span></div></div>")
	assertEq(t, bt.emittedCloseElements, bt.emittedOpenElements)
}

func TestRaisedLimitDoesNotCloseUnemittedResumedElement(t *testing.T) {
	bt := newBalancerTest(t)
	balancer.SetNestingLimit(3)
	balancer.OpenDocument()
	balancer.OpenTag("table", newAttrList())
	balancer.OpenTag("caption", newAttrList())
	balancer.OpenTag("strong", newAttrList())
	balancer.CloseTag("caption")
	balancer.Text("x")
	balancer.OpenTag("strong", newAttrList())
	balancer.OpenTag("caption", newAttrList())
	balancer.CloseTag("caption")
	balancer.OpenTag("strong", newAttrList())
	balancer.OpenTag("span", newAttrList())
	balancer.SetNestingLimit(4)
	balancer.CloseTag("table")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), (("<table><caption><strong></strong></caption></table>" + "x<strong></strong><table><caption></caption></table>") + "<strong><strong></strong></strong>"))
	assertEq(t, bt.emittedCloseElements, bt.emittedOpenElements)
}

func TestTablesGuarded(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("html", newAttrList())
	balancer.OpenTag("head", newAttrList())
	balancer.OpenTag("meta", newAttrList())
	balancer.CloseTag("head")
	balancer.OpenTag("body", newAttrList())
	balancer.OpenTag("p", newAttrList())
	balancer.Text("Hi")
	balancer.CloseTag("p")
	balancer.OpenTag("p", newAttrList())
	balancer.Text("How are you")
	balancer.CloseTag("p")
	balancer.Text("\x0a")
	balancer.OpenTag("ul", newAttrList())
	balancer.OpenTag("li", newAttrList())
	balancer.OpenTag("table", newAttrList())
	balancer.OpenTag("tbody", newAttrList())
	balancer.OpenTag("tr", newAttrList())
	// PORT-MANUAL(Unhandled): primary: = 0 ; ) { balancer . openTag ( "td" , j8 ( )
}

func TestIsInterElementWhitespace(t *testing.T) {
	bt := newBalancerTest(t)
	assertFalse(t, isInterElementWhitespace("foo"))
	assertTrue(t, isInterElementWhitespace(""))
	assertTrue(t, isInterElementWhitespace(" "))
	assertTrue(t, isInterElementWhitespace("\x09"))
	assertTrue(t, isInterElementWhitespace("\x0a"))
	assertTrue(t, isInterElementWhitespace(" \x0a"))
	assertTrue(t, isInterElementWhitespace("\x0d\x0a"))
	assertTrue(t, isInterElementWhitespace("\x0d"))
	assertTrue(t, isInterElementWhitespace(" "))
	assertTrue(t, isInterElementWhitespace(" \x09 "))
	assertFalse(t, isInterElementWhitespace(" foo "))
	assertFalse(t, isInterElementWhitespace(" "))
	assertFalse(t, isInterElementWhitespace("\x00"))
}

func TestAnchorTransparentToBlock(t *testing.T) {
	bt := newBalancerTest(t)
	var hrefOnly []string = j8().ListOf("href", "")
	balancer.OpenDocument()
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("a", hrefOnly)
	balancer.OpenTag("div", newAttrList())
	balancer.Text("...")
	balancer.CloseTag("div")
	balancer.CloseTag("a")
	balancer.CloseTag("div")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<div><a href=\"\"><div>...</div></a></div>")
}

func TestAnchorTransparentToSpans(t *testing.T) {
	bt := newBalancerTest(t)
	var hrefOnly []string = j8().ListOf("href", "")
	balancer.OpenDocument()
	balancer.OpenTag("span", newAttrList())
	balancer.OpenTag("a", hrefOnly)
	balancer.OpenTag("span", newAttrList())
	balancer.Text("...")
	balancer.CloseTag("span")
	balancer.CloseTag("a")
	balancer.CloseTag("span")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<span><a href=\"\"><span>...</span></a></span>")
}

func TestAnchorWithInlineInBlock(t *testing.T) {
	bt := newBalancerTest(t)
	var hrefOnly []string = j8().ListOf("href", "")
	balancer.OpenDocument()
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("a", hrefOnly)
	balancer.OpenTag("span", newAttrList())
	balancer.Text("...")
	balancer.CloseTag("span")
	balancer.CloseTag("a")
	balancer.CloseTag("div")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<div><a href=\"\"><span>...</span></a></div>")
}

func TestDirectlyNestedAnchor(t *testing.T) {
	bt := newBalancerTest(t)
	var hrefOnly []string = j8().ListOf("href", "")
	balancer.OpenDocument()
	balancer.OpenTag("span", newAttrList())
	balancer.OpenTag("a", hrefOnly)
	balancer.OpenTag("a", hrefOnly)
	balancer.Text("...")
	balancer.CloseTag("a")
	balancer.CloseTag("a")
	balancer.CloseTag("span")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<span><a href=\"\"></a><a href=\"\">...</a></span>")
}

func TestAnchorClosedWhenBlockInInline(t *testing.T) {
	bt := newBalancerTest(t)
	var hrefOnly []string = j8().ListOf("href", "")
	balancer.OpenDocument()
	balancer.OpenTag("span", newAttrList())
	balancer.OpenTag("a", hrefOnly)
	balancer.OpenTag("div", newAttrList())
	balancer.Text("...")
	balancer.CloseTag("div")
	balancer.CloseTag("a")
	balancer.CloseTag("span")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<span><a href=\"\"><div>...</div></a></span>")
}

func TestAnchorInAnchorIndirectly(t *testing.T) {
	bt := newBalancerTest(t)
	var hrefOnly []string = j8().ListOf("href", "")
	balancer.OpenDocument()
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("a", hrefOnly)
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("a", hrefOnly)
	balancer.Text("...")
	balancer.CloseTag("a")
	balancer.CloseTag("div")
	balancer.CloseTag("a")
	balancer.CloseTag("div")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<div><a href=\"\"><div></div></a><a href=\"\">...</a></div>")
}

func TestInteractiveInAnchorIndirectly(t *testing.T) {
	bt := newBalancerTest(t)
	var hrefOnly []string = j8().ListOf("href", "")
	balancer.OpenDocument()
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("a", hrefOnly)
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("video", newAttrList())
	balancer.CloseTag("video")
	balancer.CloseTag("div")
	balancer.CloseTag("a")
	balancer.CloseTag("div")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<div><a href=\"\"><div><video></video></div></a></div>")
}

func TestAnchorWithBlockAtTopLevel(t *testing.T) {
	bt := newBalancerTest(t)
	var hrefOnly []string = j8().ListOf("href", "")
	balancer.OpenDocument()
	balancer.OpenTag("a", hrefOnly)
	balancer.OpenTag("div", newAttrList())
	balancer.Text("...")
	balancer.CloseTag("div")
	balancer.CloseTag("a")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<a href=\"\"><div>...</div></a>")
}

func TestResumedElementsAllowedWhereResumed(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("a", newAttrList())
	balancer.OpenTag("b", newAttrList())
	balancer.Text("foo")
	balancer.OpenTag("i", newAttrList())
	balancer.OpenTag("a", newAttrList())
	balancer.Text("bar")
	balancer.CloseTag("a")
	balancer.CloseTag("i")
	balancer.CloseTag("b")
	balancer.CloseTag("a")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<a><b>foo<i></i></b></a><b><i><a>bar</a></i></b>")
}

func TestTagBalancingTemplateKeepsItsChildren(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("template", attrListOfPairs("id", "t"))
	balancer.OpenTag("b", newAttrList())
	balancer.OpenTag("a", attrListOfPairs("href", "https://example.com/"))
	balancer.Text("link")
	balancer.CloseTag("a")
	balancer.CloseTag("b")
	balancer.CloseTag("template")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), ("<template id=\"t\"><b><a href=\"https://example.com/\">link</a></b>" + "</template>"))
}

func TestTemplateHoldsTextAndNestedTemplates(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("template", newAttrList())
	balancer.Text("outer ")
	balancer.OpenTag("template", newAttrList())
	balancer.Text("inner")
	balancer.CloseTag("template")
	balancer.CloseTag("template")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<template>outer <template>inner</template></template>")
}

func TestUnclosedTemplateClosesAtEndOfDocument(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("template", newAttrList())
	balancer.OpenTag("b", newAttrList())
	balancer.Text("x")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<template><b>x</b></template>")
}

func TestTablePartsInsideTemplateStayInsideIt(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("template", newAttrList())
	balancer.OpenTag("tr", newAttrList())
	balancer.OpenTag("td", newAttrList())
	balancer.Text("x")
	balancer.CloseTag("td")
	balancer.CloseTag("tr")
	balancer.CloseTag("template")
	balancer.CloseTag("div")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), ("<div><template><table><tbody><tr><td>x</td></tr></tbody></table>" + "</template></div>"))
}

func TestMenuItemNesting(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("div", newAttrList())
	balancer.OpenTag("menu", newAttrList())
	balancer.OpenTag("menuitem", newAttrList())
	balancer.CloseTag("menuitem")
	balancer.OpenTag("menuitem", newAttrList())
	balancer.CloseTag("menuitem")
	balancer.CloseTag("menu")
	balancer.CloseTag("div")
	assertEq(t, bt.htmlOutputBuffer.String(), "<div><menu><menuitem></menuitem><menuitem></menuitem></menu></div>")
}

func TestLinkInsideCellInsideLinkStaysNested(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("a", attrListOfPairs("href", "u"))
	balancer.OpenTag("table", newAttrList())
	balancer.OpenTag("tr", newAttrList())
	balancer.OpenTag("td", newAttrList())
	balancer.OpenTag("a", attrListOfPairs("href", "v"))
	balancer.Text("1")
	balancer.CloseTag("a")
	balancer.CloseTag("td")
	balancer.CloseTag("tr")
	balancer.CloseTag("table")
	balancer.CloseTag("a")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), ("<a href=\"u\"><table><tbody><tr><td><a href=\"v\">1</a></td></tr>" + "</tbody></table></a>"))
}

func TestLinkInsideFormattingMarkerInsideLinkStaysNested(t *testing.T) {
	bt := newBalancerTest(t)
	for _, marker := range []string{"applet", "marquee", "object", "template"} {
		createBalancer()
		balancer.OpenDocument()
		balancer.OpenTag("a", attrListOfPairs("href", "u"))
		balancer.OpenTag(marker, newAttrList())
		balancer.OpenTag("a", attrListOfPairs("href", "v"))
		balancer.Text("x")
		balancer.CloseTag("a")
		balancer.CloseTag(marker)
		balancer.CloseTag("a")
		balancer.CloseDocument()
		assertEqMsg(t, marker, bt.htmlOutputBuffer.String(), (((("<a href=\"u\"><" + marker) + "><a href=\"v\">x</a></") + marker) + "></a>"))
	}
}

func TestLinkInsideLinkStillEndsIt(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("a", attrListOfPairs("href", "u"))
	balancer.Text("x")
	balancer.OpenTag("a", attrListOfPairs("href", "v"))
	balancer.Text("y")
	balancer.CloseTag("a")
	balancer.Text("z")
	balancer.CloseTag("a")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<a href=\"u\">x</a><a href=\"v\">y</a>z")
}

func TestTableContextChangesHaveBalancedReceiverEvents(t *testing.T) {
	bt := newBalancerTest(t)
	assertEq(t, renderBalancedEvents(20, "table", "tr", "td", "div", "#x", "tr", "td", "#y", "/table", "#z"), ("<table><tbody><tr><td><div>x</div></td></tr>" + "<tr><td>y</td></tr></tbody></table>z"))
	assertEq(t, renderBalancedEvents(20, "div", "p", "#x", "tr", "td", "#y"), "<div><p>x</p><table><tbody><tr><td>y</td></tr></tbody></table></div>")
	assertEq(t, renderBalancedEvents(20, "table", "col", "tr", "td", "#y"), ("<table><colgroup><col /></colgroup><tbody><tr><td>y</td></tr>" + "</tbody></table>"))
	assertEq(t, renderBalancedEvents(20, "template", "tr", "td", "b", "#y", "/template", "#z"), ("<template><table><tbody><tr><td><b>y</b></td></tr></tbody></table>" + "</template>z"))
}

func TestTableContextReturnsRespectSmallNestingLimits(t *testing.T) {
	bt := newBalancerTest(t)
	expected := []string{"xy", "<table></table>x<table></table>y", "<table><tbody></tbody></table>x<table><tbody></tbody></table>y", ("<table><tbody><tr></tr></tbody></table>x" + "<table><tbody><tr></tr></tbody></table>y"), "<table><tbody><tr><td>x</td></tr><tr><td>y</td></tr></tbody></table>", ("<table><tbody><tr><td><div>x</div></td></tr>" + "<tr><td>y</td></tr></tbody></table>")}
	for limit := 0; limit < len(expected); limit++ {
		assertEqMsg(t, ("limit " + jToString(limit)), renderBalancedEvents(limit, "table", "tr", "td", "div", "#x", "tr", "td", "#y"), (expected)[limit])
	}
}

func TestMappedForeignSelectOptionsAtNestingLimitAreBoundedAndReported(t *testing.T) {
	bt := newBalancerTest(t)
	var optionCount int = 10000
	for _, limit := range []int{2, 5} {
		// PORT-MANUAL(KeyError): '1'
	}
}

func TestMappedForeignSelectUnknownChildrenAreBoundedAndReported(t *testing.T) {
	bt := newBalancerTest(t)
	var childCount int = 10000
	for _, limit := range []int{2, 3} {
		// PORT-MANUAL(KeyError): '1'
	}
}

func TestMappedForeignSelectShadowsNestedTablesAtTheLimit(t *testing.T) {
	bt := newBalancerTest(t)
	assertEq(t, renderMappedSelectPolicyEvents("@2", "svg", "table", "table", "/table", "b", "#must-drop", "/b", "/table", "/svg"), "<svg><select></select></svg>")
	assertEq(t, renderMappedSelectPolicyEvents("@3", "svg", "table", "b", "table", "/table", "i", "#must-drop", "/i", "/b", "/table", "/svg"), "<svg><select></select></svg>")
	assertEq(t, renderMappedSelectPolicyEvents("@3", "template", "svg", "table", "b", "#must-drop", "/b", "/table", "/svg", "/template"), "<template><svg><select></select></svg></template>")
}

func TestSuppressedOptionAllowsNestingLimitToBeLoweredAfterClose(t *testing.T) {
	bt := newBalancerTest(t)
	var factory *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "table", "tbody", "tr", "td", "option", "span").AllowElements(func(name, attrs) string { return "select" }, "table").AllowTextIn("svg", "table", "tbody", "tr", "td", "option", "span").AllowWithoutAttributes("svg", "table", "tbody", "tr", "td", "option", "span").ToFactory()
	var output *jStringBuilder = &jStringBuilder{}
	var open []string
	// PORT-MANUAL(KeyError): '3'
}

func TestSuppressedOptionDiscardsItsFormattingResumeEntries(t *testing.T) {
	bt := newBalancerTest(t)
	assertEq(t, renderMappedSelectPolicyEvents("@5", "svg", "table", "tr", "td", "option", "@30", "form", "a", "/form", "/option", "div", "#after", "/div"), "<svg><select></select></svg>")
	assertEq(t, renderMappedSelectPolicyEvents("@5", "svg", "table", "tr", "td", "option", "@30", "i", "em", "/tbody", "div", "#after", "/div"), "<svg><select></select></svg>")
	assertEq(t, renderMappedSelectPolicyEvents("@5", "svg", "table", "tr", "td", "@30", "form", "a", "/form", "@5", "option", "/option", "@30", "div", "#after", "/div"), "<svg><select></select></svg>")
	assertEq(t, renderMappedSelectPolicyEvents("@5", "svg", "table", "tr", "td", "option", "@30", "a", "em", "/svg", "@5"), "<svg><select></select></svg>")
	assertEq(t, renderMappedSelectPolicyEvents("@2", "svg", "table", "option", "@10", "template", "option", "/option", "/template", "/option", "div", "#after", "/div"), "<svg><select></select></svg>")
}

func renderMappedSelectPolicyEvents(events []string) string {
	var factory *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "table", "tbody", "tr", "td", "option", "form", "a", "div", "i", "em", "template").AllowElements(func(name, attrs) string { return "select" }, "table").AllowTextIn("svg", "table", "tbody", "tr", "td", "option", "form", "a", "div", "i", "em", "template").AllowWithoutAttributes("svg", "table", "tbody", "tr", "td", "option", "form", "a", "div", "i", "em", "template").ToFactory()
	var output *jStringBuilder = &jStringBuilder{}
	var open []string
	// PORT-MANUAL(KeyError): '3'
}

func strictRenderer(output *jStringBuilder, open []string, counts []int) EventReceiver {
	// PORT-MANUAL(Unhandled): anonymous class: receiverWrapper
}

func TestForeignEndTagClosesPoppedEntriesForPlainReceiver(t *testing.T) {
	bt := newBalancerTest(t)
	assertEq(t, renderBalancedEvents(256, "svg", "noscript", "/svg", "#x"), "<svg><noscript></noscript></svg>x")
	assertEq(t, renderBalancedEvents(256, "svg", "noscript", "noscript", "/svg"), "<svg><noscript><noscript></noscript></noscript></svg>")
	assertEq(t, renderBalancedEvents(256, "svg", "noscript", "noscript", "/noscript", "path", "/path", "/svg"), "<svg><noscript><noscript></noscript><path></path></noscript></svg>")
}

func TestUnrecognizedElementsAreBalancedForPlainReceiver(t *testing.T) {
	bt := newBalancerTest(t)
	assertEq(t, renderBalancedEvents(256, "foo", "b", "#x", "/foo", "#y"), "<foo><b>x</b></foo><b>y</b>")
	assertEq(t, renderBalancedEvents(256, "/foo", "b", "#x"), "<b>x</b>")
	assertEq(t, renderBalancedEvents(256, "foo", "bar", "#x"), "<foo><bar>x</bar></foo>")
	assertEq(t, renderBalancedEvents(256, "foo", "foo", "foo", "#x", "/foo", "/foo", "/foo"), "<foo><foo><foo>x</foo></foo></foo>")
	assertEq(t, renderBalancedEvents(256, "table", "foo", "tr", "td", "#x"), "<table><foo></foo><tbody><tr><td>x</td></tr></tbody></table>")
	assertEq(t, renderBalancedEvents(256, "svg", "desc", "b", "#x", "/desc", "#y", "/svg", "#w"), "<svg><desc><b>x</b></desc>y</svg><b>w</b>")
	assertEq(t, renderBalancedEvents(256, "svg", "desc", "b", "#x", "/desc", "hr", "#y", "/svg"), "<svg><desc><b>x</b></desc><hr /><b>y</b></svg>")
}

func TestForwardedElementsCountTowardTheNestingLimit(t *testing.T) {
	bt := newBalancerTest(t)
	assertEq(t, renderBalancedEvents(2, "foo", "foo", "foo", "#x", "b", "#y"), "<foo><foo>xy</foo></foo>")
	assertEq(t, renderBalancedEvents(1, "svg", "path", "#x", "/path", "/svg"), "<svg>x</svg>")
	assertEq(t, renderBalancedEvents(1, "foo", "bar", "/foo", "bar"), "<foo></foo><bar></bar>")
}

func TestDroppedForeignRootEndTagIsNotForwardedAfterLimitIncreases(t *testing.T) {
	bt := newBalancerTest(t)
	var output *jStringBuilder = &jStringBuilder{}
	var open []string
	// PORT-MANUAL(KeyError): '3'
}

func TestDroppedForeignElementDoesNotAliasOlderElementAtNestingLimit(t *testing.T) {
	bt := newBalancerTest(t)
	var renamed *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "g", "path", "select").AllowElements(func(name, attrs) string { return "select" }, "noscript").AllowWithoutAttributes("svg", "g", "path", "select", "noscript").ToFactory()
	assertEq(t, renderPolicyEvents(renamed, "@3", "svg", "noscript", "g", "noscript", "/g", "/noscript", "path", "/path", "/svg"), "<svg><select><g></g></select><path></path></svg>")
	var keep *PolicyFactory = NewPolicyBuilder().AllowElements("svg", "noscript", "path").AllowWithoutAttributes("svg", "noscript", "path").ToFactory()
	assertEq(t, renderPolicyEvents(keep, "@2", "svg", "noscript", "noscript", "/noscript", "@3", "path", "/path", "/svg"), "<svg><noscript><path></path></noscript></svg>")
	assertEq(t, renderPolicyEvents(keep, "@3", "svg", "noscript", "noscript", "/noscript", "path", "/path", "/svg"), "<svg><noscript><noscript></noscript><path></path></noscript></svg>")
}

func TestNestingLimitCannotBeSetBelowTheOpenDepth(t *testing.T) {
	bt := newBalancerTest(t)
	balancer := bt.balancer
	balancer.OpenDocument()
	balancer.OpenTag("foo", newAttrList())
	balancer.OpenTag("div", newAttrList())
	// PORT-MANUAL(Unhandled): assertThrows: assertThrows
}

func TestDroppedTagsAreReportedUnderTheCanonicalName(t *testing.T) {
	bt := newBalancerTest(t)
	var discarded []string
	// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
}

func TestBalancerStartsEachDocumentClean(t *testing.T) {
	bt := newBalancerTest(t)
	balancer.SetNestingLimit(2)
	balancer.OpenDocument()
	balancer.OpenTag("form", newAttrList())
	balancer.OpenTag("svg", newAttrList())
	balancer.OpenTag("script", newAttrList())
	balancer.Text("alert(1)")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "<form><svg></svg></form>")
	assertEq(t, bt.emittedCloseElements, bt.emittedOpenElements)
	bt.htmlOutputBuffer.SetLength(0)
	balancer.OpenDocument()
	balancer.Text("x")
	balancer.OpenTag("form", newAttrList())
	balancer.OpenTag("p", newAttrList())
	balancer.Text("y")
	balancer.CloseDocument()
	assertEq(t, bt.htmlOutputBuffer.String(), "x<form><p>y</p></form>")
	assertEq(t, bt.emittedCloseElements, bt.emittedOpenElements)
}

func TestOpenDocumentResetsWhatAThrowingReceiverLeftOpen(t *testing.T) {
	bt := newBalancerTest(t)
	var events *jStringBuilder = &jStringBuilder{}
	// PORT-MANUAL(Unhandled): anonymous class: EventReceiver
}

func TestSuppressedOptionAtLimitIsForwardedUnderTheCanonicalName(t *testing.T) {
	bt := newBalancerTest(t)
	var discarded []string
	// PORT-MANUAL(Unhandled): anonymous class: ChangeListener<Object>
}

func renderPolicyEvents(factory *PolicyFactory, events []string) string {
	var direct string
	for _, reported := range []bool{false, true} {
		var output *jStringBuilder = &jStringBuilder{}
		var open []string
		// PORT-MANUAL(KeyError): '3'
	}
}

func renderBalancedEvents(limit int, events []string) string {
	var output *jStringBuilder = &jStringBuilder{}
	var open []string
	// PORT-MANUAL(Unhandled): anonymous class: receiverWrapper
}
