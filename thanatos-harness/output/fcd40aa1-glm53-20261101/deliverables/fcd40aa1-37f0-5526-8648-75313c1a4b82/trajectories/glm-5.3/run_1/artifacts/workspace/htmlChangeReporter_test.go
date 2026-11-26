package sanitize

import (
	"strings"
	"testing"
)
func TestChangeReporting(t *testing.T) {
	var result Result = sanitizeForLog(t, Sanitizers.Formatting, ("<textarea>Hello</textarea>,<b onclick=alert(42)>World</B>!" + "<Script type=text/javascript>doEvil()</script><PLAINTEXT>"))
	assertEq(t, result.html, "Hello,<b>World</b>!")
	assertEq(t, result.log, "<textarea> <b onclick> <script> <plaintext> ")
}

func TestDuplicateAttributesAreReported(t *testing.T) {
	var result Result = sanitizeForLog(t, Sanitizers.Links, ("<a href=\"https://www.example.org/\" HREF=\"javascript:alert(1)\">" + "legal link</a>"))
	assertEq(t, result.html, "<a href=\"https://www.example.org/\" rel=\"nofollow\">legal link</a>")
	assertEq(t, result.log, "<a href> ")
}

func TestDuplicateAttributesReportedOncePerExtraCopy(t *testing.T) {
	var result Result = sanitizeForLog(t, Sanitizers.Links, ("<a href=\"https://www.example.org/\" href=\"/one\" href=\"/two\">" + "link</a>"))
	assertEq(t, result.html, "<a href=\"https://www.example.org/\" rel=\"nofollow\">link</a>")
	assertEq(t, result.log, "<a href href> ")
}

func TestRejectedAndDuplicateAttributesReportedTogether(t *testing.T) {
	var result Result = sanitizeForLog(t, Sanitizers.Links, ("<a onclick=alert(42) href=\"https://www.example.org/\" href=\"/x\">" + "link</a>"))
	assertEq(t, result.html, "<a href=\"https://www.example.org/\" rel=\"nofollow\">link</a>")
	assertEq(t, result.log, "<a onclick href> ")
}

func TestDuplicateAttributesOnADiscardedTagReportOnlyTheTag(t *testing.T) {
	var result Result = sanitizeForLog(t, Sanitizers.Formatting, "<script src=\"a.js\" SRC=\"b.js\">doEvil()</script>")
	assertEq(t, result.html, "")
	assertEq(t, result.log, "<script> ")
}

func TestRepeatsThePolicyKeepsAreNotReported(t *testing.T) {
	testContext := &changeReportContext{}
	out := &jStringBuilder{}
	log := &jStringBuilder{}
	renderer := NewStreamRenderer(jWriterOf(out), nil, nil)
	hcr := NewChangeReporter(renderer, loggingListener(t, testContext, log), testContext)
	// A policy that forwards every event through untouched, deduping nothing.
	hcr.SetPolicy(forwardingPolicy{out: hcr.WrappedRenderer()})

	Sanitize("<b id=one id=two>x</b>", hcr.WrappedPolicy())

	assertEq(t, out.String(), "<b id=\"one\" id=\"two\">x</b>")
	assertEq(t, log.String(), "")
}

func TestPolicyDecoratorDoesNotClaimPushedOutTableOperations(t *testing.T) {
	testContext := &changeReportContext{}
	out := &jStringBuilder{}
	log := &jStringBuilder{}
	renderer := NewStreamRenderer(jWriterOf(out), nil, nil)
	hcr := NewChangeReporter(renderer, loggingListener(t, testContext, log), testContext)
	delegate := NewPolicyBuilder().
		AllowElements("table", "tbody", "tr", "td", "div").
		ToFactory().
		Apply(hcr.WrappedRenderer())
	hcr.SetPolicy(forwardingPolicy{out: delegate})

	Sanitize("<table><div>x<tr><td>y</td></tr></table>tail", hcr.WrappedPolicy())

	assertEq(t, out.String(),
		"<table></table><div>x</div>"+
			"<table><tbody><tr><td>y</td></tr></tbody></table>tail")
	assertEq(t, log.String(), "")
}

func TestRenamedElementIsNotReportedAsDiscarded(t *testing.T) {
	var result Result = sanitizeForLog(t, renamingSpanToDiv(), "<span id=a id=b>hi</span>")
	assertEq(t, result.html, "<div id=\"a\">hi</div>")
	assertEq(t, result.log, "<span id> ")
}

func TestRejectedAttributesOnARenamedElementAreReported(t *testing.T) {
	var result Result = sanitizeForLog(t, renamingSpanToDiv(), "<span id=a onclick=alert(1)>hi</span>")
	assertEq(t, result.html, "<div id=\"a\">hi</div>")
	assertEq(t, result.log, "<span onclick> ")
}

func TestRenamedElementWithNothingDroppedReportsNothing(t *testing.T) {
	var result Result = sanitizeForLog(t, renamingSpanToDiv(), "<span id=a>hi</span>")
	assertEq(t, result.html, "<div id=\"a\">hi</div>")
	assertEq(t, result.log, "")
}

func TestDroppedFormattingMarkerDoesNotProtectLinksWithAReporter(t *testing.T) {
	var result Result = sanitizeForLog(t, Sanitizers.Links, "<a href=u><marquee><a href=v>x</a></marquee>y</a>")
	assertEq(t, result.html, ("<a href=\"u\" rel=\"nofollow\"></a>" + "<a href=\"v\" rel=\"nofollow\">x</a>y"))
	assertEq(t, result.log, "<marquee> ")
}

func renamingSpanToDiv() *PolicyFactory {
	return NewPolicyBuilder().AllowElements(func(elementName, attrs) string { return "div" }, "span").AllowElements("div").AllowAttributes("id").OnElements("span").ToFactory()
}

func TestAttributesRejectedFromAnElementThenSkippedAreReported(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("span").AllowAttributes("id").OnElements("span").ToFactory()
	var result Result = sanitizeVerbose(p, "<span onclick=x>hi</span>")
	assertEq(t, result.html, "hi")
	assertEq(t, result.log, "<span> <span onclick> span.onclick=\"x\" ")
}

func TestRejectedUrlOnASkippedLinkIsReportedWithItsValue(t *testing.T) {
	var result Result = sanitizeVerbose(t, Sanitizers.Links, "<a href=\"javascript:alert(1)\">x</a>")
	assertEq(t, result.html, "x")
	assertEq(t, result.log, "<a> <a href> a.href=\"javascript:alert(1)\" ")
}

func TestAttributesOnADisallowedElementAreNotReported(t *testing.T) {
	var result Result = sanitizeVerbose(t, Sanitizers.Formatting, "<div onclick=x>hi</div>")
	assertEq(t, result.html, "hi")
	assertEq(t, result.log, "<div> ")
}

func TestSkippedAttributelessElementReportsOnlyTheTag(t *testing.T) {
	var result Result = sanitizeVerbose(t, Sanitizers.Links, "<a>x</a>")
	assertEq(t, result.html, "x")
	assertEq(t, result.log, "<a> ")
}

func TestRejectedAttributesOnAKeptElementAreReportedWithValues(t *testing.T) {
	var result Result = sanitizeVerbose(t, Sanitizers.Formatting, "<b onclick=\"alert(42)\" title=t>x</b>")
	assertEq(t, result.html, "<b>x</b>")
	assertEq(t, result.log, "<b onclick title> b.onclick=\"alert(42)\" b.title=\"t\" ")
}

func TestEachDroppedCopyOfARepeatedAttributeReportsItsOwnValue(t *testing.T) {
	var result Result = sanitizeVerbose(t, Sanitizers.Links, ("<a href=\"https://www.example.org/\" href=\"/one\" href=\"/two\">" + "link</a>"))
	assertEq(t, result.html, "<a href=\"https://www.example.org/\" rel=\"nofollow\">link</a>")
	assertEq(t, result.log, "<a href href> a.href=\"/one\" a.href=\"/two\" ")
}

func TestRejectedDuplicateReportsTheRejectedValue(t *testing.T) {
	var result Result = sanitizeVerbose(t, Sanitizers.Links, ("<a href=\"javascript:alert(1)\" " + "href=\"https://safe.example/\">link</a>"))
	assertEq(t, result.html, "<a href=\"https://safe.example/\" rel=\"nofollow\">link</a>")
	assertEq(t, result.log, "<a href> a.href=\"javascript:alert(1)\" ")
}

func TestReportedValueIsTheDecodedInputValue(t *testing.T) {
	var result Result = sanitizeVerbose(t, Sanitizers.Formatting, "<b onclick=\"a&amp;b&lt;c\">x</b>")
	assertEq(t, result.html, "<b>x</b>")
	assertEq(t, result.log, "<b onclick> b.onclick=\"a&b<c\" ")
}

func TestARewrittenAttributeIsNotReported(t *testing.T) {
	var p *PolicyFactory = NewPolicyBuilder().AllowElements("a").AllowAttributes("href").Matching(func(element, attribute, url) string { return ("https://example.com/go?u=" + jToString(url)) }).OnElements("a").AllowUrlProtocols("https").ToFactory()
	var result Result = sanitizeVerbose(p, "<a href=\"x\">l</a>")
	assertEq(t, result.html, "<a href=\"https://example.com/go?u&#61;x\">l</a>")
	assertEq(t, result.log, "")
}

func TestUnrenderableScriptContentIsReported(t *testing.T) {
	var result Result = sanitizeVerbose(scriptAndStyleWithText(), "<script>x --> y</script>")
	assertEq(t, result.html, "<script></script>")
	assertEq(t, result.log, "script{x --> y} ")
}

func TestUnrenderableStyleContentIsReported(t *testing.T) {
	var result Result = sanitizeVerbose(scriptAndStyleWithText(), "<style>a{} <!-- b > c</style>")
	assertEq(t, result.html, "<style></style>")
	assertEq(t, result.log, "style{a{} <!-- b > c} ")
}

func TestRenderableScriptContentIsNotReported(t *testing.T) {
	var result Result = sanitizeVerbose(scriptAndStyleWithText(), "<script><!-- x --></script>")
	assertEq(t, result.html, "<script><!-- x --></script>")
	assertEq(t, result.log, "")
}

func TestTagRemovedFromKeptLiteralContentIsReportedAsText(t *testing.T) {
	var result Result = sanitizeVerbose(scriptAndStyleWithText(), "<style>.x{}<div id=\"evil\">XSS?</div>y{}</style>")
	assertEq(t, result.html, "<style>.x{}y{}</style>")
	assertEq(t, result.log, "style{<div id=\"evil\">XSS?</div>} ")
}

func TestPolicyReportsSeparateLiteralTextDropsExactly(t *testing.T) {
	var result Result = sanitizeVerbose(scriptAndStyleWithText(), "<style>a<div>x</div>b</noscript>c</style>")
	assertEq(t, result.html, "<style>abc</style>")
	assertEq(t, result.log, "style{<div>x</div>} style{</noscript>} ")
}

func TestPolicyReportsLiteralTextBackstopDropsExactly(t *testing.T) {
	var result Result = sanitizeVerbose(scriptAndStyleWithText(), "<style>a<</noscript>b<</style>")
	assertEq(t, result.html, "<style>ab</style>")
	assertEq(t, result.log, "style{<</noscript>} style{<} ")
}

func TestPolicyReportsAllAdjacentBracketsRemovedWithATag(t *testing.T) {
	var result Result = sanitizeVerbose(scriptAndStyleWithText(), "<style><<<b>payload</style>")
	assertEq(t, result.html, "<style>payload</style>")
	assertEq(t, result.log, "style{<<<b>} ")
}

func TestPolicyAndRendererTextDropsAreBothReported(t *testing.T) {
	var result Result = sanitizeVerbose(scriptAndStyleWithText(), "<style>a<div>x</div>-->b</style>")
	assertEq(t, result.html, "<style></style>")
	assertEq(t, result.log, "style{<div>x</div>} style{a-->b} ")
}

func TestPostprocessorTextRewriteIsNotReported(t *testing.T) {
	policy := NewPolicyBuilder().
		AllowElements("style").
		AllowTextIn("style").
		WithPostprocessor(EventProcessorFunc(
			func(r EventReceiver) EventReceiver {
				return &textRewritingWrapper{receiverWrapper{underlying: r}}
			})).
		ToFactory()
	result := sanitizeVerbose(t, policy, "<style>.x{color:red}</style>")

	assertEq(t, result.html, "<style>.x{color:blue}</style>")
	assertEq(t, result.log, "")
}

// textRewritingWrapper rewrites the text that passes through it.
type textRewritingWrapper struct {
	receiverWrapper
}

// Text rewrites red to blue and forwards the text.
func (w *textRewritingWrapper) Text(text string) {
	w.underlying.Text(strings.ReplaceAll(text, "red", "blue"))
}

func TestListenerDoesNotChangeOutputBehindAPostprocessor(t *testing.T) {
	policy := NewPolicyBuilder().
		AllowElements(
			"table", "colgroup", "col", "ul", "li", "div", "textarea", "tr",
			"td").
		WithPostprocessor(EventProcessorFunc(
			func(r EventReceiver) EventReceiver {
				return &divDroppingWrapper{receiverWrapper{underlying: r}}
			})).
		ToFactory()
	input := "<table><col><li><div></tr><textarea><foreignObject>"
	plain := policy.Sanitize(input)
	result := sanitizeVerbose(t, policy, input)

	assertEq(t, plain, result.html)
}

// divDroppingWrapper forwards everything but div tags.
type divDroppingWrapper struct {
	receiverWrapper
}

// OpenTag forwards the tag unless it is a div.
func (w *divDroppingWrapper) OpenTag(elementName string, attrs *AttrList) {
	if elementName != "div" {
		w.underlying.OpenTag(elementName, attrs)
	}
}

// CloseTag forwards the tag unless it is a div.
func (w *divDroppingWrapper) CloseTag(elementName string) {
	if elementName != "div" {
		w.underlying.CloseTag(elementName)
	}
}

func TestFormStartIgnoredForTheFormPointerIsReported(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("form").AllowAttributes("id").OnElements("form").ToFactory()
	var result Result = sanitizeForLog(t, policy, "<form id=a><form id=b>x</form></form>")
	assertEq(t, result.html, "<form id=\"a\">x</form>")
	assertEq(t, result.log, "<form> ")
}

func TestPolicyDropUsesAdjustedLiteralElementName(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements(func(elementName, attrs) string { return "style" }, "div").AllowTextIn("style").ToFactory()
	var result Result = sanitizeVerbose(t, policy, "<div>a&lt;img onerror=alert(1)&gt;b</div>")
	assertEq(t, result.html, "<style>ab</style>")
	assertEq(t, result.log, "style{<img onerror=alert(1)>} ")
}

func TestPolicyDroppedTextReachesListenerWithAForeignReceiver(t *testing.T) {
	var dropped []string
	listener := textAndTagCollector(&dropped, nil)
	out := &jStringBuilder{}
	renderer := NewStreamRenderer(jWriterOf(out), nil, nil)
	foreign := forwardingPolicy{out: renderer}

	Sanitize("<style>a<div>x</div>b</style>",
		scriptAndStyleWithText().ApplyWithListener(foreign, listener, nil))

	assertEq(t, out.String(), "<style>ab</style>")
	assertEqSlice(t, dropped, []string{"style:<div>x</div>"})
}

func TestDroppedTextReachesTheListenerOnlyThroughTheRenderer(t *testing.T) {
	var dropped, tags []string
	listener := textAndTagCollector(&dropped, &tags)
	p := scriptAndStyleWithText()
	html := "<script>x --> y</script><b>z</b>"

	assertEq(t, p.SanitizeWithListener(html, listener, nil), "<script></script>z")
	assertEqSlice(t, dropped, []string{"script:x --> y"})
	assertEqSlice(t, tags, []string{"b"})

	// Through the library's wrapper, which a postprocessor would extend.
	dropped, tags = nil, nil
	out := &jStringBuilder{}
	wrapped := receiverWrapper{underlying: NewStreamRenderer(jWriterOf(out), nil, nil)}
	Sanitize(html, p.ApplyWithListener(wrapped, listener, nil))

	assertEq(t, out.String(), "<script></script>z")
	assertEqSlice(t, dropped, []string{"script:x --> y"})
	assertEqSlice(t, tags, []string{"b"})

	// Through a receiver of some other kind, which cannot be seen through.
	dropped, tags = nil, nil
	out2 := &jStringBuilder{}
	renderer := NewStreamRenderer(jWriterOf(out2), nil, nil)
	foreign := forwardingPolicy{out: renderer}
	Sanitize(html, p.ApplyWithListener(foreign, listener, nil))

	assertEq(t, out2.String(), "<script></script>z")
	assertEqSlice(t, dropped, []string{})
	assertEqSlice(t, tags, []string{"b"})
}

func TestARenderersNextDocumentDoesNotReportToTheLastReporter(t *testing.T) {
	var dropped []string
	var listener ChangeListener = textAndTagCollector(dropped, nil)
	var p *PolicyFactory = scriptAndStyleWithText()
	var out *jStringBuilder = &jStringBuilder{}
	var renderer *StreamRenderer = NewStreamRenderer(jWriterOf(out), nil, nil)
	var html string = "<script>x --> y</script>"
	Sanitize(html, p.Apply(renderer, listener, nil))
	assertEq(t, dropped, []string{"script:x --> y"})
	dropped = nil
	Sanitize(html, p.Apply(renderer))
	assertEq(t, out.String(), "<script></script><script></script>")
	assertEq(t, dropped, nil)
}

func scriptAndStyleWithText() *PolicyFactory {
	return NewPolicyBuilder().AllowElements("script", "style").AllowTextIn("script", "style").ToFactory()
}

// sanitizeForLog sanitizes html under policy, recording every listener
// notification the original's log collected, which is what most of these tests
// compare.
func sanitizeForLog(t *testing.T, policy *PolicyFactory, html string) Result {
	t.Helper()
	return sanitizeWithLog(t, policy, html, false)
}

// sanitizeWithLog is sanitizeForLog, and also records each discarded
// attribute's value and any dropped text when verbose; see verboseListener.
func sanitizeWithLog(t *testing.T, policy *PolicyFactory, html string, verbose bool) Result {
	t.Helper()
	testContext := &changeReportContext{}
	out := &jStringBuilder{}
	log := &jStringBuilder{}
	renderer := NewStreamRenderer(jWriterOf(out), nil, nil)
	var listener ChangeListener
	if verbose {
		listener = verboseListener(t, testContext, log)
	} else {
		listener = loggingListener(t, testContext, log)
	}
	hcr := NewChangeReporter(renderer, listener, testContext)
	hcr.SetPolicy(policy.Apply(hcr.WrappedRenderer()))
	Sanitize(html, hcr.WrappedPolicy())
	return newResult(out.String(), log.String())
}

// sanitizeVerbose is sanitizeForLog with each discarded attribute's value and
// any dropped text recorded too.
func sanitizeVerbose(t *testing.T, policy *PolicyFactory, html string) Result {
	t.Helper()
	return sanitizeWithLog(t, policy, html, true)
}

// changeReportContext is an opaque test value the listener checks it receives
// back, compared by identity.
type changeReportContext struct{}

// Result is the sanitized HTML and the log of what the listener was told about
// it.
type Result struct {
	html string
	log  string
}

// newResult is Result with its fields.
func newResult(html, log string) Result {
	return Result{html: html, log: log}
}

// loggingListener logs each discarded tag as "<tag> " and a tag with
// discarded attributes as "<tag attr...> ".
func loggingListener(t *testing.T, expectedContext any, log *jStringBuilder) ChangeListener {
	return &loggingListenerListener{t: t, expectedContext: expectedContext, log: log}
}

// loggingListenerListener is the listener loggingListener returns.
type loggingListenerListener struct {
	t               *testing.T
	expectedContext any
	log             *jStringBuilder
}

// DiscardedTag logs the discarded tag's name.
func (l *loggingListenerListener) DiscardedTag(context any, elementName string) {
	assertSame(l.t, context, l.expectedContext)
	l.log.Append('<').Append(elementName).Append("> ")
}

// DiscardedAttributes logs the tag and the names of the discarded attributes.
func (l *loggingListenerListener) DiscardedAttributes(context any, tagName string, attributeNames []string) {
	assertSame(l.t, context, l.expectedContext)
	l.log.Append('<').Append(tagName)
	for _, attributeName := range attributeNames {
		l.log.Append(' ').Append(attributeName)
	}
	l.log.Append("> ")
}

// DiscardedAttribute is not under test here.
func (l *loggingListenerListener) DiscardedAttribute(context any, tagName, attributeName, attributeValue string) {
}

// DiscardedText is not under test here.
func (l *loggingListenerListener) DiscardedText(context any, elementName, text string) {
}

// verboseListener logs as loggingListener does, and additionally each discarded
// attribute's value as `tag.attr="value"` and dropped text as `element{text}`.
func verboseListener(t *testing.T, expectedContext any, log *jStringBuilder) ChangeListener {
	base := loggingListener(t, expectedContext, log)
	return &verboseListenerListener{base: base, t: t, expectedContext: expectedContext, log: log}
}

// verboseListenerListener is the listener verboseListener returns.
type verboseListenerListener struct {
	base            ChangeListener
	t               *testing.T
	expectedContext any
	log             *jStringBuilder
}

// DiscardedTag logs the discarded tag's name.
func (l *verboseListenerListener) DiscardedTag(context any, elementName string) {
	l.base.DiscardedTag(context, elementName)
}

// DiscardedAttributes logs the tag and the names of the discarded attributes.
func (l *verboseListenerListener) DiscardedAttributes(context any, tagName string, attributeNames []string) {
	l.base.DiscardedAttributes(context, tagName, attributeNames)
}

// DiscardedAttribute logs the discarded attribute's name and value.
func (l *verboseListenerListener) DiscardedAttribute(context any, tagName, attributeName, attributeValue string) {
	assertSame(l.t, context, l.expectedContext)
	l.log.Append(tagName).Append('.').Append(attributeName).
		Append("=\"").Append(attributeValue).Append("\" ")
}

// DiscardedText logs the element the text was dropped from and the text.
func (l *verboseListenerListener) DiscardedText(context any, elementName, text string) {
	assertSame(l.t, context, l.expectedContext)
	l.log.Append(elementName).Append('{').Append(text).Append("} ")
}

// textAndTagCollector records dropped text as "element:text" in *dropped and
// discarded tags in *tags, which the tests clear between checks.
func textAndTagCollector(dropped, tags *[]string) ChangeListener {
	return &textAndTagCollectorListener{dropped: dropped, tags: tags}
}

// textAndTagCollectorListener is the listener textAndTagCollector returns.
type textAndTagCollectorListener struct {
	dropped *[]string
	tags    *[]string
}

// DiscardedTag records the discarded tag's name.
func (l *textAndTagCollectorListener) DiscardedTag(context any, elementName string) {
	*l.tags = append(*l.tags, elementName)
}

// DiscardedAttributes is not under test.
func (l *textAndTagCollectorListener) DiscardedAttributes(context any, tagName string, attributeNames []string) {
}

// DiscardedAttribute is not under test.
func (l *textAndTagCollectorListener) DiscardedAttribute(context any, tagName, attributeName, attributeValue string) {
}

// DiscardedText records the element and the text that was dropped.
func (l *textAndTagCollectorListener) DiscardedText(context any, elementName, text string) {
	*l.dropped = append(*l.dropped, elementName+":"+text)
}

// forwardingPolicy forwards every event to another receiver untouched, as the
// anonymous policies of the original's tests did to check the reporter's
// bookkeeping.
type forwardingPolicy struct {
	out EventReceiver
}

func (p forwardingPolicy) OpenDocument()  { p.out.OpenDocument() }
func (p forwardingPolicy) CloseDocument() { p.out.CloseDocument() }
func (p forwardingPolicy) OpenTag(name string, attrs *AttrList) {
	p.out.OpenTag(name, attrs)
}
func (p forwardingPolicy) CloseTag(name string) { p.out.CloseTag(name) }
func (p forwardingPolicy) Text(text string)     { p.out.Text(text) }

func TestTagRenamedToAnInvalidNameIsReported(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements(func(elementName, attrs) string { return "a@b" }, "b").AllowElements("p").ToFactory()
	var result Result = sanitizeVerbose(t, policy, "<p><b onclick=x>hi</b>y</p>")
	assertEq(t, result.html, "<p>hiy</p>")
	assertEq(t, result.log, "<b> <b onclick> b.onclick=\"x\" ")
}

func TestAttributeWithAnInvalidNameIsReported(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements("b").AllowAttributes("x@y", "title").OnElements("b").ToFactory()
	var result Result = sanitizeVerbose(t, policy, "<b x@y=1 title=t>hi</b>")
	assertEq(t, result.html, "<b title=\"t\">hi</b>")
	assertEq(t, result.log, "<b x@y> b.x@y=\"1\" ")
}

func TestAddedAttributeWithAnInvalidNameIsReported(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements(func(elementName, attrs) {
		attrs.Add("x@y")
		attrs.Add("1")
		return elementName
	}, "b").ToFactory()
	var result Result = sanitizeVerbose(t, policy, "<b>hi</b>")
	assertEq(t, result.html, "<b>hi</b>")
	assertEq(t, result.log, "<b x@y> b.x@y=\"1\" ")
}

func TestTagInsideRenamedLiteralContentElementIsReported(t *testing.T) {
	var policy *PolicyFactory = NewPolicyBuilder().AllowElements(func(elementName, attrs) string { return "style" }, "div").AllowElements("b").AllowTextIn("style").ToFactory()
	var result Result = sanitizeVerbose(t, policy, "<div>a<b onclick=alert(1)>bold</b>c</div>")
	assertEq(t, result.html, "<style>aboldc</style>")
	assertEq(t, result.log, "<b> ")
}
