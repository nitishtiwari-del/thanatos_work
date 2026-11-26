package sanitizer

import (
	"strings"
	"testing"
)

// A traceReceiver records the events it forwards, for tracing a pipeline stage.
// It implements the optional policy interfaces too, so the balancer treats it
// as it treats the policy it wraps.
type traceReceiver struct {
	underlying streamEventReceiver
	label      string
	balancer   *tagBalancer
	events     []string
}

func (t *traceReceiver) note(ev string) {
	if t.balancer != nil && !t.balancer.toResumeInReverse.isEmpty() {
		var resume []string
		for i, n := 0, t.balancer.toResumeInReverse.size(); i < n; i++ {
			resume = append(resume, tbMeta.metadata.canonNameForIndex(
				t.balancer.toResumeInReverse.get(i)))
		}
		ev += " [queue: " + strings.Join(resume, " ") + "]"
	}
	t.events = append(t.events, t.label+" "+ev)
}

func (t *traceReceiver) openDocument() {
	t.note("openDocument")
	t.underlying.openDocument()
}
func (t *traceReceiver) closeDocument() {
	t.note("closeDocument")
	t.underlying.closeDocument()
}
func (t *traceReceiver) openTag(name string, attrs []string) {
	ev := "openTag " + name
	for i := 0; i+1 < len(attrs); i += 2 {
		ev += " " + attrs[i] + "=" + attrs[i+1]
	}
	t.note(ev)
	t.underlying.openTag(name, attrs)
}
func (t *traceReceiver) closeTag(name string) {
	t.note("closeTag " + name)
	t.underlying.closeTag(name)
}
func (t *traceReceiver) text(text string) {
	t.note("text " + text)
	t.underlying.text(text)
}

// The optional operations forward to the wrapped policy, keeping the calls in
// the trace.

func (t *traceReceiver) supportsPushedOutTableOperations() bool {
	p, ok := t.underlying.(pushedOutTablePolicy)
	return ok && p.supportsPushedOutTableOperations()
}
func (t *traceReceiver) openTagWithoutOutput(name string, attrs []string) {
	t.note("openTagWithoutOutput " + name)
	t.underlying.(pushedOutTablePolicy).openTagWithoutOutput(name, attrs)
}
func (t *traceReceiver) openTagWithoutOutputWithInheritedTextGate(name string, attrs []string) {
	t.note("openTagWithoutOutputWithInheritedTextGate " + name)
	t.underlying.(pushedOutTablePolicy).openTagWithoutOutputWithInheritedTextGate(name, attrs)
}
func (t *traceReceiver) openTagWithoutOutputOrContent(name string, attrs []string) {
	t.note("openTagWithoutOutputOrContent " + name)
	t.underlying.(pushedOutTablePolicy).openTagWithoutOutputOrContent(name, attrs)
}
func (t *traceReceiver) openTagWithSuppressedContent(name string, attrs []string) {
	t.note("openTagWithSuppressedContent " + name)
	t.underlying.(pushedOutTablePolicy).openTagWithSuppressedContent(name, attrs)
}
func (t *traceReceiver) openTablePartWithInheritedTextGate(name string, attrs []string) {
	t.note("openTablePartWithInheritedTextGate " + name)
	t.underlying.(pushedOutTablePolicy).openTablePartWithInheritedTextGate(name, attrs)
}
func (t *traceReceiver) isSuppressingOutputAndContent() bool {
	return t.underlying.(pushedOutTablePolicy).isSuppressingOutputAndContent()
}
func (t *traceReceiver) isSuppressingText() bool {
	return t.underlying.(pushedOutTablePolicy).isSuppressingText()
}
func (t *traceReceiver) openReopenedTable(attrs []string) {
	t.note("openReopenedTable")
	t.underlying.(pushedOutTablePolicy).openReopenedTable(attrs)
}
func (t *traceReceiver) reopenedTableWasRenamed() bool {
	return t.underlying.(pushedOutTablePolicy).reopenedTableWasRenamed()
}
func (t *traceReceiver) isOutputInForeignContent() bool {
	return t.underlying.(pushedOutTablePolicy).isOutputInForeignContent()
}
func (t *traceReceiver) outputForeignContentRootName() (string, bool) {
	return t.underlying.(pushedOutTablePolicy).outputForeignContentRootName()
}
func (t *traceReceiver) outputStartTagUsesForeignContentRules(name string, attrs []string) bool {
	return t.underlying.(pushedOutTablePolicy).outputStartTagUsesForeignContentRules(name, attrs)
}
func (t *traceReceiver) outputTemplateStartTagUsesForeignContentRules(name string, attrs []string) bool {
	return t.underlying.(pushedOutTablePolicy).outputTemplateStartTagUsesForeignContentRules(name, attrs)
}
func (t *traceReceiver) outputStartTagUsesHtmlIntegrationPointRules(name string, attrs []string) bool {
	return t.underlying.(pushedOutTablePolicy).outputStartTagUsesHtmlIntegrationPointRules(name, attrs)
}

func (t *traceReceiver) suppressesTextWhenDropped(name string) bool {
	return t.underlying.(textSuppressionPolicy).suppressesTextWhenDropped(name)
}
func (t *traceReceiver) outputNestingDepth() int {
	return t.underlying.(openTagOutputPolicy).outputNestingDepth()
}
func (t *traceReceiver) outputContainerElementName() (string, bool) {
	return t.underlying.(openTagOutputPolicy).outputContainerElementName()
}
func (t *traceReceiver) nestingLimitReached(name string) {
	t.note("nestingLimitReached " + name)
	t.underlying.(nestingLimitListener).nestingLimitReached(name)
}

func (t *traceReceiver) formStartTagUsesTableRules() bool {
	return t.underlying.(formPointerPolicy).formStartTagUsesTableRules()
}
func (t *traceReceiver) outputFormElementPointerIsSet() bool {
	return t.underlying.(formPointerPolicy).outputFormElementPointerIsSet()
}
func (t *traceReceiver) prepareForFormStart(attrs []string) bool {
	return t.underlying.(formPointerPolicy).prepareForFormStart(attrs)
}
func (t *traceReceiver) prepareForStartTag(elementName string, attrs []string) (string, bool) {
	name, emitted := t.underlying.(formPointerPolicy).prepareForStartTag(elementName, attrs)
	t.note("prepareForStartTag " + elementName)
	return name, emitted
}
func (t *traceReceiver) preparedFormStartWillEmitAsHTML() bool {
	return t.underlying.(formPointerPolicy).preparedFormStartWillEmitAsHTML()
}
func (t *traceReceiver) discardPreparedFormStart() {
	t.note("discardPreparedFormStart")
	t.underlying.(formPointerPolicy).discardPreparedFormStart()
}
func (t *traceReceiver) openRetiredFormTextContext() {
	t.note("openRetiredFormTextContext")
	t.underlying.(formPointerPolicy).openRetiredFormTextContext()
}
func (t *traceReceiver) pushOutTableAroundRetiredForm() bool {
	return t.underlying.(formPointerPolicy).pushOutTableAroundRetiredForm()
}
func (t *traceReceiver) closeRetiredFormTextContext() bool {
	return t.underlying.(formPointerPolicy).closeRetiredFormTextContext()
}
func (t *traceReceiver) hasRetiredFormTextContext() bool {
	return t.underlying.(formPointerPolicy).hasRetiredFormTextContext()
}
func (t *traceReceiver) retiredFormTextContextAllowsEndTag() bool {
	return t.underlying.(formPointerPolicy).retiredFormTextContextAllowsEndTag()
}
func (t *traceReceiver) isInKeptLiteralElement() bool {
	return t.underlying.(formPointerPolicy).isInKeptLiteralElement()
}
func (t *traceReceiver) prepareOutputForHtmlStart(adjustedElementName string, attrs []string) {
	t.note("prepareOutputForHtmlStart " + adjustedElementName)
	t.underlying.(formPointerPolicy).prepareOutputForHtmlStart(adjustedElementName, attrs)
}
func (t *traceReceiver) clearFormPointerWithBalancedPair() bool {
	return t.underlying.(formPointerPolicy).clearFormPointerWithBalancedPair()
}
func (t *traceReceiver) retireOutputTableForForm(allowInputTable bool) bool {
	return t.underlying.(formPointerPolicy).retireOutputTableForForm(allowInputTable)
}
func (t *traceReceiver) retireOutputSelectForHtmlStart() bool {
	return t.underlying.(formPointerPolicy).retireOutputSelectForHtmlStart()
}

type sinkReceiver struct{}

func (sinkReceiver) openDocument()            {}
func (sinkReceiver) closeDocument()           {}
func (sinkReceiver) openTag(string, []string) {}
func (sinkReceiver) closeTag(string)          {}
func (sinkReceiver) text(string)              {}

// The policy implements the optional interfaces the balancer uses; a
// method-name typo would silently disable one.  The change reporter, which
// wraps the policy when a listener is watching, implements the nesting-limit
// one.
var (
	_ pushedOutTablePolicy  = (*sanitizerPolicy)(nil)
	_ formPointerPolicy     = (*sanitizerPolicy)(nil)
	_ textSuppressionPolicy = (*sanitizerPolicy)(nil)
	_ openTagOutputPolicy   = (*sanitizerPolicy)(nil)
	_ nestingLimitListener  = (*reporterInputChannel)(nil)
	_ pushedOutTablePolicy  = (*reporterInputChannel)(nil)
	_ formPointerPolicy     = (*reporterInputChannel)(nil)
	_ textSuppressionPolicy = (*reporterInputChannel)(nil)
	_ openTagOutputPolicy   = (*reporterInputChannel)(nil)
)

func namedFactory(name string) *PolicyFactory {
	switch name {
	case "formatting":
		return Sanitizers.Formatting
	case "blocks":
		return Sanitizers.Blocks
	case "styles":
		return Sanitizers.Styles
	case "links":
		return Sanitizers.Links
	case "tables":
		return Sanitizers.Tables
	case "images":
		return Sanitizers.Images
	case "ebay":
		return EbayPolicy
	case "slashdot":
		return SlashdotPolicy
	case "urltext":
		return URLTextPolicy
	}
	return nil
}

// TestPipelineTrace traces the events the balancer sends the policy, for the
// inputs that need investigating.
func TestPipelineTrace(t *testing.T) {
	policies := []string{"urltext"}
	inputs := []string{
		`<tfoot title="x"><small >><col target="0"><s ><em></svg>a&amp;b<<</bogustag>&amp;new`,
	}
	for _, in := range inputs {
		for _, p := range policies {
			var sink sinkReceiver
			policy := namedFactory(p).Apply(sink)
			tr := &traceReceiver{underlying: policy, label: "bal"}
			balancer := newTagBalancer(tr)
			balancer.setNestingLimit(nestingLimit)
			tr.balancer = balancer
			drv := &traceReceiver{underlying: balancer, label: "IN"}
			sanitizeDriven(in, drv)
			var resume []string
			for i, n := 0, balancer.toResumeInReverse.size(); i < n; i++ {
				resume = append(resume, tbMeta.metadata.canonNameForIndex(
					balancer.toResumeInReverse.get(i)))
			}
			t.Logf("resume queue: %v", resume)
			t.Logf("=== %s [%s]", in, p)
			for _, ev := range tr.events {
				t.Logf("  %s", ev)
			}
		}
	}
}
