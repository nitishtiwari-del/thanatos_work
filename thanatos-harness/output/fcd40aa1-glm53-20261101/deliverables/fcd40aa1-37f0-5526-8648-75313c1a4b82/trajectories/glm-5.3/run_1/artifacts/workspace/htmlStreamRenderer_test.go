package sanitize

import (
	"strings"
	"testing"
)

// rendererState holds the renderer these tests write through and what it has
// written and complained about.  The original held these in fields of the test
// class, fresh for each test, and checked after each test with an @AfterEach
// that no test had left an error unchecked.
type rendererState struct {
	t        *testing.T
	errors   []string
	rendered *jStringBuilder
	renderer *StreamRenderer
}
// newRendererState builds the state one renderer test works on: a renderer that
// collects the bad HTML it reports.
func newRendererState(t *testing.T) *rendererState {
	s := &rendererState{t: t}
	s.reset()
	return s
}

// reset gives the state a fresh output and renderer, and no errors.
func (s *rendererState) reset() {
	s.errors = nil
	s.rendered = &jStringBuilder{}
	s.renderer = NewStreamRenderer(jWriterOf(s.rendered), nil,
		func(message string) { s.errors = append(s.errors, message) })
}

// assertNoUncheckedErrors fails the test when the renderer reported bad HTML
// that the test did not check for, as the original's @AfterEach did.
func (s *rendererState) assertNoUncheckedErrors() {
	assertTrueMsg(s.t, jListString(s.errors), len(s.errors) == 0)
	s.errors = nil
}

// normalize renders htmlInput to the state's renderer with a policy that
// forwards every event, and returns what was written.
func (s *rendererState) normalize(htmlInput string) string {
	Sanitize(htmlInput, forwardingPolicy{out: s.renderer})
	return s.drain()
}

// drain returns what the state has written and starts a fresh document.
func (s *rendererState) drain() string {
	result := s.rendered.String()
	s.reset()
	return result
}

// attrListOfPairs builds the attribute list of one open tag from the names and
// values it pairs up.
func attrListOfPairs(pairs ...string) *AttrList {
	attrs := newAttrList()
	for i := 0; i+1 < len(pairs); i += 2 {
		attrs.Add(pairs[i], pairs[i+1])
	}
	return attrs
}

// assertNormalized checks that rendering htmlInput, which normalize does, writes
// golden, and that rendering golden writes golden too.
func (s *rendererState) assertNormalized(golden, htmlInput string) {
	assertEq(s.t, s.normalize(htmlInput), golden)
	if golden != htmlInput {
		s.assertNormalized(golden, golden)
	}
}



func TestEmptyDocument(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.assertNormalized("", "")
}

func TestElementNamesNormalized(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.assertNormalized("<br />", "<br>")
	s.assertNormalized("<br />", "<BR>")
	s.assertNormalized("<br />", "<Br />")
	s.assertNormalized("<br />", "<br\x0a>")
}

func TestAttributeNamesNormalized(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.assertNormalized("<input id=\"foo\" />", "<input  id=foo>")
	s.assertNormalized("<input id=\"foo\" />", "<input id=\"foo\">")
	s.assertNormalized("<input id=\"foo\" />", "<input  ID='foo'>")
	s.assertNormalized("<input id=\"foo\" />", "<input\x0aid='foo'>")
	s.assertNormalized("<input id=\"foo\" />", "<input\x0aid=foo'>")
}

func TestAttributeValuesEscaped(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.assertNormalized("<div title=\"a&lt;b\"></div>", "<div title=a<b></div>")
}

func TestRcdataEscaped(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.assertNormalized("<title>I &lt;3 PONIES, OMG!!!</title>", "<TITLE>I <3 PONIES, OMG!!!</TITLE>")
}

func TestCdataNotEscaped(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.assertNormalized("<script>I <3\x0a!!!PONIES, OMG</script>", "<script>I <3\x0a!!!PONIES, OMG</script>")
}

func TestIllegalElementName(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag(":svg", attrListOfPairs())
	s.renderer.OpenTag("svg:", attrListOfPairs())
	s.renderer.OpenTag("-1", attrListOfPairs())
	s.renderer.OpenTag("svg::svg", attrListOfPairs())
	s.renderer.OpenTag("a@b", attrListOfPairs())
	s.renderer.CloseDocument()
	var output string = s.rendered.String()
	assertFalseMsg(t, output, strings.Contains(output, "<"))
	assertEqSlice(t, s.errors, []string{"Invalid element name : :svg", "Invalid element name : svg:", "Invalid element name : -1", "Invalid element name : svg::svg", "Invalid element name : a@b"})
	s.errors = nil
}

func TestIllegalAttributeName(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("div", attrListOfPairs(":svg", "x"))
	s.renderer.OpenTag("div", attrListOfPairs("svg:", "x"))
	s.renderer.OpenTag("div", attrListOfPairs("-1", "x"))
	s.renderer.OpenTag("div", attrListOfPairs("svg::svg", "x"))
	s.renderer.OpenTag("div", attrListOfPairs("a@b", "x"))
	s.renderer.CloseDocument()
	var output string = s.rendered.String()
	assertFalseMsg(t, output, strings.Contains(output, "="))
	assertEqSlice(t, s.errors, []string{"Invalid attr name : :svg", "Invalid attr name : svg:", "Invalid attr name : -1", "Invalid attr name : svg::svg", "Invalid attr name : a@b"})
	s.errors = nil
}

func TestDropsReachTheDropListener(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	var drops []string
	s.renderer.OpenDocument()
	// PORT-MANUAL(Unhandled): anonymous class: StreamRenderer.DropListener
}

func TestCdataContainsEndTag1(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("script", attrListOfPairs("type", "text/javascript"))
	s.renderer.Text("document.write('<SCRIPT>alert(42)</SCRIPT>')")
	s.renderer.CloseTag("script")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<script type=\"text/javascript\"></script>")
	assertEqSlice(t, s.errors, []string{"Invalid CDATA text content : </SCRIPT>'"})
	s.errors = nil
}

func TestCdataContainsEndTag2(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("style", attrListOfPairs("type", "text/css"))
	s.renderer.Text("/* </St")
	s.renderer.Text("\x00yle> */")
	s.renderer.CloseTag("style")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<style type=\"text/css\"></style>")
	assertEqSlice(t, s.errors, []string{"Invalid CDATA text content : </Style> *"})
	s.errors = nil
}

func TestRcdataContainsEndTag(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("textarea", attrListOfPairs())
	s.renderer.Text("<textarea></textarea>")
	s.renderer.CloseTag("textarea")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<textarea>&lt;textarea&gt;&lt;/textarea&gt;</textarea>")
}

func TestEndTagInsideScriptBodyInner(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.assertNormalized("<script></script>&#39;)--&gt;", "<script><!--document.write('<SCRIPT>alert(42)</SCRIPT>')--></script>")
	assertEqSlice(t, s.errors, []string{"Invalid CDATA text content : <SCRIPT>al"})
	s.errors = nil
}

func TestHtml51SemanticsScriptingExample5Part1(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	var js string = ("  var example = 'Consider this string: <!-- <script>';\x0a" + "  console.log(example);\x0a")
	s.renderer.OpenDocument()
	s.renderer.OpenTag("script", attrListOfPairs())
	s.renderer.Text(js)
	s.renderer.CloseTag("script")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<script></script>")
	assertEqSlice(t, s.errors, []string{"Invalid CDATA text content : <script>';"})
	s.errors = nil
}

func TestHtml51SemanticsScriptingExample5Part2(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	var js string = "if (x<!--y) { ... }\x0a"
	s.renderer.OpenDocument()
	s.renderer.OpenTag("script", attrListOfPairs())
	s.renderer.Text(js)
	s.renderer.CloseTag("script")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<script></script>")
	assertEqSlice(t, s.errors, []string{"Invalid CDATA text content : <!--y) { ."})
	s.errors = nil
}

func TestMoreUnbalancedHtmlCommentsInScripts(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	var js string = "if (x-->y) { ... }\x0a"
	s.renderer.OpenDocument()
	s.renderer.OpenTag("script", attrListOfPairs())
	s.renderer.Text(js)
	s.renderer.CloseTag("script")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<script></script>")
	assertEqSlice(t, s.errors, []string{"Invalid CDATA text content : -->y) { .."})
	s.errors = nil
}

func TestShortHtmlCommentInScript(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	var js string = "// <!----> <!--->"
	s.renderer.OpenDocument()
	s.renderer.OpenTag("script", attrListOfPairs())
	s.renderer.Text(js)
	s.renderer.CloseTag("script")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<script></script>")
	assertEqSlice(t, s.errors, []string{"Invalid CDATA text content : <!--->"})
	s.errors = nil
}

func TestHtml51SemanticsScriptingExample5Part3(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	var js string = "<!-- if ( player<script ) { ... } -->"
	s.renderer.OpenDocument()
	s.renderer.OpenTag("script", attrListOfPairs())
	s.renderer.Text(js)
	s.renderer.CloseTag("script")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<script></script>")
	assertEqSlice(t, s.errors, []string{"Invalid CDATA text content : <script ) "})
	s.errors = nil
}

func TestHtml51SemanticsScriptingExample5Part4(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	var js string = (((((("<!--\x0a" + "if (x < !--y) { ... }\x0a") + "if (!--y > x) { ... }\x0a") + "if (!(--y) > x) { ... }\x0a") + "if (player < script) { ... }\x0a") + "if (script > player) { ... }\x0a") + "-->")
	s.renderer.OpenDocument()
	s.renderer.OpenTag("script", attrListOfPairs())
	s.renderer.Text(js)
	s.renderer.CloseTag("script")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), (((((("<script><!--\x0a" + "if (x < !--y) { ... }\x0a") + "if (!--y > x) { ... }\x0a") + "if (!(--y) > x) { ... }\x0a") + "if (player < script) { ... }\x0a") + "if (script > player) { ... }\x0a") + "--></script>"))
}

func TestHtmlCommentInRcdata(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	var str string = "// <!----> <!---> <!--"
	s.renderer.OpenDocument()
	s.renderer.OpenTag("title", attrListOfPairs())
	s.renderer.Text(str)
	s.renderer.CloseTag("title")
	s.renderer.OpenTag("textarea", attrListOfPairs())
	s.renderer.Text(str)
	s.renderer.CloseTag("textarea")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), ("<title>// &lt;!----&gt; &lt;!---&gt; &lt;!--</title>" + "<textarea>// &lt;!----&gt; &lt;!---&gt; &lt;!--</textarea>"))
}

func TestTagInCdata(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("script", attrListOfPairs())
	s.renderer.Text("alert('")
	s.renderer.OpenTag("b", attrListOfPairs())
	s.renderer.Text("foo")
	s.renderer.CloseTag("b")
	s.renderer.Text("')")
	s.renderer.CloseTag("script")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<script>alert('foo')</script>")
	assertEqSlice(t, s.errors, []string{"Tag content cannot appear inside CDATA element : b", "Tag content cannot appear inside CDATA element : b"})
	s.errors = nil
}

func TestUnclosedEscapingTextSpan(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("script", attrListOfPairs())
	s.renderer.Text("<!--alert('</script>')")
	s.renderer.CloseTag("script")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<script></script>")
	assertEqSlice(t, s.errors, []string{"Invalid CDATA text content : </script>'"})
	s.errors = nil
}

func TestAlmostCompleteEndTag(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("script", attrListOfPairs())
	s.renderer.Text("//</scrip")
	s.renderer.CloseTag("script")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<script>//</scrip</script>")
}

func TestBalancedCommentInNoscript(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("noscript", attrListOfPairs())
	s.renderer.Text("<!--<script>foo</script>-->")
	s.renderer.CloseTag("noscript")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<noscript>&lt;!--&lt;script&gt;foo&lt;/script&gt;--&gt;</noscript>")
}

func TestUnbalancedCommentInNoscript(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("noscript", attrListOfPairs())
	s.renderer.Text("<!--<script>foo</script>--")
	s.renderer.CloseTag("noscript")
	s.renderer.OpenTag("noscript", attrListOfPairs())
	s.renderer.Text("<script>foo</script>-->")
	s.renderer.CloseTag("noscript")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), ("<noscript>&lt;!--&lt;script&gt;foo&lt;/script&gt;--</noscript>" + "<noscript>&lt;script&gt;foo&lt;/script&gt;--&gt;</noscript>"))
}

func TestSupplementaryCodepoints(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.Text("冬")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "&#x2f81a;")
}

func TestPreSubstitutes1(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("Xmp", attrListOfPairs())
	s.renderer.Text("<form>Hello, World</form>")
	s.renderer.CloseTag("Xmp")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<pre>&lt;form&gt;Hello, World&lt;/form&gt;</pre>")
}

func TestPreSubstitutes2(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("xmp", attrListOfPairs())
	s.renderer.Text("<form>Hello, World</form>")
	s.renderer.CloseTag("xmp")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<pre>&lt;form&gt;Hello, World&lt;/form&gt;</pre>")
}

func TestPreSubstitutes3(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("LISTING", attrListOfPairs())
	s.renderer.Text("<form>Hello, World</form>")
	s.renderer.CloseTag("LISTING")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<pre>&lt;form&gt;Hello, World&lt;/form&gt;</pre>")
}

func TestPreSubstitutes4(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("plaintext", attrListOfPairs())
	s.renderer.Text("<form>Hello, World</form>")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<pre>&lt;form&gt;Hello, World&lt;/form&gt;")
}



func TestRawTextElementInsideForeignContentIsDecodedBeforeEscaping(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("svg", attrListOfPairs())
	s.renderer.OpenTag("style", attrListOfPairs())
	s.renderer.Text("a &amp; b &lt;c&gt; &#x3c;d>")
	s.renderer.CloseTag("style")
	s.renderer.Text("x &amp; y")
	s.renderer.CloseTag("svg")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<svg><style>a &amp; b &lt;c&gt; &lt;d&gt;</style>x &amp;amp; y</svg>")
}

func TestRawTextElementOutsideForeignContentIsNotDecoded(t *testing.T) {
	s := newRendererState(t)
	defer s.assertNoUncheckedErrors()
	s.renderer.OpenDocument()
	s.renderer.OpenTag("style", attrListOfPairs())
	s.renderer.Text("a &amp; b")
	s.renderer.CloseTag("style")
	s.renderer.CloseDocument()
	assertEq(t, s.rendered.String(), "<style>a &amp; b</style>")
}
