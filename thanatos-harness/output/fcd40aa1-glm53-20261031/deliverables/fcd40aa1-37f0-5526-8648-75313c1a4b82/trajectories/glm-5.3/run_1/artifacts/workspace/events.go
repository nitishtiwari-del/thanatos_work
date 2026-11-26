package sanitizer

// A streamEventReceiver receives a stream of events for a document: its open
// and close, and the tags and text between them.
//
// attrs is the attribute list of a tag: alternating names and values, as the
// lexer produces them and policies may edit.
type streamEventReceiver interface {
	// openDocument is called first to indicate that events follow.
	openDocument()
	// closeDocument is called first to indicate that no more events will be
	// received.
	closeDocument()
	// openTag is called to specify a tag with the given name and attributes.
	openTag(elementName string, attrs []string)
	// closeTag is called to specify an end tag like </elementName>.
	closeTag(elementName string)
	// text is called to specify a text node.
	text(text string)
}

// An eventReceiverWrapper is an event receiver that delegates to an underlying
// receiver and which may be overridden to do additional work.
//
// Code that needs to see through the decorators to the renderer below them
// uses underlyingReceiver, the way the original used its public field.
type eventReceiverWrapper interface {
	streamEventReceiver
	// underlyingReceiver returns the receiver this one delegates to.
	underlyingReceiver() streamEventReceiver
}

// eventProcessor receives the output sink to allow user-code to post-process
// events.
//
// A single processor is shared by every sanitization that uses the policy it
// was installed on, including concurrent ones, so a processor must be safe to
// call wrap on from several threads.  Wrap is called once per sanitization,
// though, and the receiver it returns is used by that sanitization alone.  So
// per-document state -- "am I inside a style element?", a depth counter, a
// buffer -- belongs in the returned receiver, not in a field of the processor.
type eventProcessor interface {
	// wrap returns an event receiver that sends events to sink.  It is used by
	// one sanitization only, so it is the right place for any state the
	// processor needs to keep.
	wrap(sink streamEventReceiver) streamEventReceiver
}

// identityProcessor is a post-processor that returns the sink without wrapping
// it to do any additional work.
type identityProcessor struct{}

func (identityProcessor) wrap(sink streamEventReceiver) streamEventReceiver { return sink }

func (identityProcessor) String() string { return "[identity]" }

// composeProcessors returns a processor that wraps its input in f and then in
// g.
func composeProcessors(g, f eventProcessor) eventProcessor {
	if _, ok := f.(identityProcessor); ok {
		return g
	}
	if _, ok := g.(identityProcessor); ok {
		return f
	}
	return composedProcessors{g: g, f: f}
}

// composedProcessors wraps its input in f and then in g.
type composedProcessors struct {
	g eventProcessor
	f eventProcessor
}

func (c composedProcessors) wrap(sink streamEventReceiver) streamEventReceiver {
	return c.g.wrap(c.f.wrap(sink))
}

func (c composedProcessors) String() string {
	return "(" + stringer(c.g) + " ∘ " + stringer(c.f) + ")"
}

// stringer returns p's String if it has one, and a placeholder otherwise.
func stringer(p eventProcessor) string {
	if s, ok := p.(interface{ String() string }); ok {
		return s.String()
	}
	return "?"
}

// unwrap sees through the decorators around a receiver, returning the
// innermost receiver and whether any decorator was seen.
func unwrap(receiver streamEventReceiver) (streamEventReceiver, bool) {
	wrapped := false
	for {
		w, ok := receiver.(eventReceiverWrapper)
		if !ok {
			return receiver, wrapped
		}
		receiver = w.underlyingReceiver()
		wrapped = true
	}
}
