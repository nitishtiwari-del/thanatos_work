package sanitizer

import (
	"strconv"
	"strings"
	"testing"
)

// A stateReceiver forwards events and prints the balancer's stack state after
// each one, for tracing the pushed-out-table logic.
type stateReceiver struct {
	underlying streamEventReceiver
	balancer   *tagBalancer
	out        strings.Builder
}

func (s *stateReceiver) dump(ev string) {
	b := s.balancer
	var parts []string
	for i, n := 0, b.openElements.size(); i < n; i++ {
		name := tbMeta.metadata.canonNameForIndex(b.openElements.get(i))
		state := ""
		if b.pushedOut.get(i) {
			state += "P"
		}
		if b.outputTableUnavailable.get(i) {
			state += "U"
		}
		out := b.outputElements.get(i)
		if out == noOutputElement {
			state += "-"
		} else {
			state += ">" + tbMeta.metadata.canonNameForIndex(out)
		}
		parts = append(parts, name+state)
	}
	container := b.containerIndex()
	top := tbMeta.bodyTag
	if container >= 0 {
		top = b.effectiveContainer(tbMeta.metadata.indexForName("col"), container)
	}
	s.out.WriteString(ev + " stack=[" + strings.Join(parts, " ") +
		"] container=" + strconv.Itoa(container) +
		" effectiveTop=" + tbMeta.metadata.canonNameForIndex(top) +
		" tableContext=" + strconv.Itoa(b.outputTableContextForStart()) + "\n")
}

func (s *stateReceiver) openDocument() {
	s.dump("openDocument")
	s.underlying.openDocument()
}
func (s *stateReceiver) closeDocument() {
	s.dump("closeDocument")
	s.underlying.closeDocument()
}
func (s *stateReceiver) openTag(name string, attrs []string) {
	s.dump("openTag " + name)
	s.underlying.openTag(name, attrs)
}
func (s *stateReceiver) closeTag(name string) {
	s.dump("closeTag " + name)
	s.underlying.closeTag(name)
}
func (s *stateReceiver) text(text string) {
	s.dump("text")
	s.underlying.text(text)
}

// TestPushOutState traces the balancer's stack state for the pushed-out table
// case.
func TestPushOutState(t *testing.T) {
	var sink sinkReceiver
	policy := URLTextPolicy.Apply(sink)
	balancer := newTagBalancer(policy)
	balancer.setNestingLimit(nestingLimit)
	s := &stateReceiver{underlying: balancer, balancer: balancer}
	sanitizeDriven(`<tfoot><small><col>x`, s)
	t.Logf("\n%s", s.out.String())
}
