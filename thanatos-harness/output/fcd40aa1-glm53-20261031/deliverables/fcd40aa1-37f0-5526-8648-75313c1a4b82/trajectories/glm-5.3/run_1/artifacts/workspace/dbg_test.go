package sanitizer

import (
	"fmt"
	"strings"
	"testing"
)

func TestDebugRenderer(t *testing.T) {
	var sb strings.Builder
	r := newBufferRenderer(&sb, nil)
	r.openDocument()
	r.openTag("b", nil)
	r.text("x")
	r.closeTag("b")
	r.closeDocument()
	t.Logf("renderer: %q", sb.String())
}

func TestDebugBalancer(t *testing.T) {
	// A recorder of the events the balancer forwards.
	rec := &recorder{}
	b := newTagBalancer(rec)
	Sanitize("<b>x</b>", b)
	t.Logf("balancer events: %v", rec.events)
}

func TestDebugPolicy(t *testing.T) {
	rec := &recorder{}
	p := NewPolicyBuilder().AllowElements("b").ToFactory().Apply(rec)
	Sanitize("<b>x</b>", p)
	t.Logf("policy events: %v", rec.events)
}

func TestDebugStyle(t *testing.T) {
	handler := &debugCSSHandler{}
	parsePropertyGroup("COLOR:RED", handler)
	t.Logf("events: %v", handler.events)
}

// A debugCSSHandler records the property handler calls.
type debugCSSHandler struct {
	events []string
}

func (h *debugCSSHandler) startProperty(name string) {
	h.events = append(h.events, "start:"+name)
}
func (h *debugCSSHandler) quantity(token string)   { h.events = append(h.events, "q:"+token) }
func (h *debugCSSHandler) identifier(token string) { h.events = append(h.events, "id:"+token) }
func (h *debugCSSHandler) hash(token string)       { h.events = append(h.events, "hash:"+token) }
func (h *debugCSSHandler) quotedString(token string) {
	h.events = append(h.events, "str:"+token)
}
func (h *debugCSSHandler) url(token string) { h.events = append(h.events, "url:"+token) }
func (h *debugCSSHandler) punctuation(token string) {
	h.events = append(h.events, "p:"+token)
}
func (h *debugCSSHandler) startFunction(token string) {
	h.events = append(h.events, "fn:"+token)
}
func (h *debugCSSHandler) endFunction(token string) {
	h.events = append(h.events, "endfn:"+token)
}
func (h *debugCSSHandler) endProperty() { h.events = append(h.events, "end") }

// A recorder records the events it receives, for debugging a pipeline stage.
type recorder struct {
	events []string
	attrs  bool
}

func (r *recorder) openDocument()  { r.events = append(r.events, "openDocument") }
func (r *recorder) closeDocument() { r.events = append(r.events, "closeDocument") }
func (r *recorder) openTag(name string, attrs []string) {
	if r.attrs {
		r.events = append(r.events, "open:"+name+fmt.Sprint(attrs))
	} else {
		r.events = append(r.events, "open:"+name)
	}
}
func (r *recorder) closeTag(name string) { r.events = append(r.events, "close:"+name) }
func (r *recorder) text(text string)     { r.events = append(r.events, "text:"+text) }
