// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
// FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitizer

// StreamEventReceiver is a light-weight SAX-like listener for HTML.
type StreamEventReceiver interface {
	// OpenDocument is called first to indicate that events follow.
	OpenDocument()
	// CloseDocument is called last to indicate that no more events will be
	// received.
	CloseDocument()
	// OpenTag specifies a tag with the given name and attributes, where attrs
	// holds alternating attribute names and values.
	OpenTag(elementName string, attrs []string)
	// CloseTag specifies an end tag like </elementName>.
	CloseTag(elementName string)
	// Text specifies a text node.
	Text(text string)
}

// ReceiverWrapper is an event receiver that delegates to an underlying
// receiver and which may be embedded to do additional work.
type ReceiverWrapper struct {
	// Underlying is the receiver events are delegated to.
	Underlying StreamEventReceiver
}

// OpenDocument forwards the event to the underlying receiver.
func (w *ReceiverWrapper) OpenDocument() { w.Underlying.OpenDocument() }

// CloseDocument forwards the event to the underlying receiver.
func (w *ReceiverWrapper) CloseDocument() { w.Underlying.CloseDocument() }

// OpenTag forwards the event to the underlying receiver.
func (w *ReceiverWrapper) OpenTag(elementName string, attrs []string) {
	w.Underlying.OpenTag(elementName, attrs)
}

// CloseTag forwards the event to the underlying receiver.
func (w *ReceiverWrapper) CloseTag(elementName string) { w.Underlying.CloseTag(elementName) }

// Text forwards the event to the underlying receiver.
func (w *ReceiverWrapper) Text(text string) { w.Underlying.Text(text) }

// underlyingReceiver returns the receiver this one writes to, which lets the
// sanitizer policy find the renderer at the end of a chain of wrappers.
func (w *ReceiverWrapper) underlyingReceiver() StreamEventReceiver {
	return w.Underlying
}

// StreamEventProcessor receives the output sink to allow user code to
// post-process events.
//
// A single processor is shared by every sanitization that uses the policy it
// was installed on, including concurrent ones, so a processor must be safe to
// call Wrap on from several goroutines.  Wrap is called once per
// sanitization, though, and the receiver it returns is used by that
// sanitization alone.  So per-document state -- "am I inside a <style>
// element?", a depth counter, a buffer -- belongs in the returned receiver,
// not in a field of the processor.  A flag hoisted into the processor itself
// would be shared by concurrent sanitizations, which corrupts output rather
// than security: one document's events cannot escape the policy, but they can
// make another document's wrapper act on the wrong text.
type StreamEventProcessor interface {
	// Wrap returns an HTML stream event receiver that can take events from a
	// sanitizer policy to build a safe output on an appropriate buffer by
	// sending events to sink.  It is used by one sanitization only, so it is
	// the right place for any state the processor needs to keep.
	Wrap(sink StreamEventReceiver) StreamEventReceiver
}

// ProcessorFunc adapts a function to the StreamEventProcessor interface.
type ProcessorFunc func(sink StreamEventReceiver) StreamEventReceiver

// Wrap calls f.
func (f ProcessorFunc) Wrap(sink StreamEventReceiver) StreamEventReceiver { return f(sink) }

// identityProcessor is a post-processor that returns the sink without
// wrapping it to do any additional work.
type identityProcessor struct{}

func (identityProcessor) Wrap(sink StreamEventReceiver) StreamEventReceiver { return sink }

func (identityProcessor) String() string { return "[identity]" }

// IdentityProcessor is a post-processor that returns the sink without
// wrapping it to do any additional work.
var IdentityProcessor StreamEventProcessor = identityProcessor{}

// composedProcessor wraps its input in f wrapped in g.
type composedProcessor struct {
	g, f StreamEventProcessor
}

func (c composedProcessor) Wrap(sink StreamEventReceiver) StreamEventReceiver {
	return c.g.Wrap(c.f.Wrap(sink))
}

func (c composedProcessor) String() string {
	return "(" + processorString(c.g) + " \u2218 " + processorString(c.f) + ")"
}

// composeProcessors returns a processor that wraps its input in f wrapped
// in g.
func composeProcessors(g, f StreamEventProcessor) StreamEventProcessor {
	if f == IdentityProcessor {
		return g
	}
	if g == IdentityProcessor {
		return f
	}
	return composedProcessor{g, f}
}

// processorString describes p for the String method of a processor that
// contains it.
func processorString(p StreamEventProcessor) string {
	if s, ok := p.(interface{ String() string }); ok {
		return s.String()
	}
	return "[processor]"
}
