// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitize

import "strings"

// AttrList is a list of alternating attribute names and values, as the
// original's List<String>.
//
// The values are raw: HTML entities have been decoded.  A policy may edit the
// list in place, removing attributes it does not allow and adding those it
// does, before passing it on to an EventReceiver below it.  Ownership reverts
// to the caller when the policy returns.
//
// A *AttrList is a distinct list: comparing pointers says whether two calls
// received the same one, which the policy relies on to avoid applying
// attribute policies twice to a start tag it has already prepared.
type AttrList struct {
	// Pairs holds an attribute name at each even index and its value at the
	// following odd index.
	Pairs []string
}

// newAttrList returns an empty attribute list.
func newAttrList() *AttrList { return &AttrList{} }

// Len returns the number of attribute name and value pairs.
func (a *AttrList) Len() int { return len(a.Pairs) / 2 }

// IsEmpty reports whether the list holds no pairs.
func (a *AttrList) IsEmpty() bool { return len(a.Pairs) == 0 }

// Clear removes every pair.
func (a *AttrList) Clear() { a.Pairs = a.Pairs[:0] }

// Add appends a name and value pair.
func (a *AttrList) Add(name, value string) { a.Pairs = append(a.Pairs, name, value) }

// AddName appends a name with no value yet, as an attribute without a value
// does; AddNameValue with the same name completes it.
func (a *AttrList) AddName(name string) { a.Pairs = append(a.Pairs, name) }

// AddValue appends the value of the last name added by AddName.
func (a *AttrList) AddValue(value string) { a.Pairs = append(a.Pairs, value) }

// Last returns the last pair's value.
func (a *AttrList) Last() string { return a.Pairs[len(a.Pairs)-1] }

// Clone returns a copy of the list.
func (a *AttrList) Clone() *AttrList {
	return &AttrList{Pairs: append([]string(nil), a.Pairs...)}
}

// RemoveRange removes the pairs in Pairs[lo:hi].
func (a *AttrList) RemoveRange(lo, hi int) {
	a.Pairs = append(a.Pairs[:lo], a.Pairs[hi:]...)
}

// Name returns the name of the i'th pair.
func (a *AttrList) Name(i int) string { return a.Pairs[2*i] }

// Value returns the value of the i'th pair.
func (a *AttrList) Value(i int) string { return a.Pairs[2*i+1] }

// SetValue sets the value of the i'th pair.
func (a *AttrList) SetValue(i int, value string) { a.Pairs[2*i+1] = value }

// SetName sets the name of the i'th pair.
func (a *AttrList) SetName(i int, name string) { a.Pairs[2*i] = name }

// EventReceiver receives a stream of HTML events.
//
// The stream is well formed: events arrive in the order an HTML parser would
// produce them, elements nest and every openTag has a matching closeTag.
type EventReceiver interface {
	// OpenDocument is called at the start of a run of HTML text.
	OpenDocument()
	// OpenTag is called for each tag like <foo bar=baz> in the input.
	//
	// elementName is a normalized (lower-case for non-namespaced names)
	// element name.  attrs is a list of alternating attribute name and value
	// pairs, which the receiver may modify in place.
	OpenTag(elementName string, attrs *AttrList)
	// CloseTag is called for each tag like </foo> in the input, and right
	// after OpenTag for a self-closing tag that tree construction closes at
	// once.
	CloseTag(elementName string)
	// CloseDocument is called at the end of a run of HTML text.
	CloseDocument()
	// Text is called for each chunk of textual content.  The chunk is raw:
	// HTML entities have been decoded.
	Text(textChunk string)
}

// Policy receives events based on the HTML stream, and applies a policy to
// decide what HTML constructs to allow.
//
// Typically, implementations use a Renderer to produce the sanitized output.
//
// Implementations of a Policy are in the trusted computing base.
type Policy interface {
	EventReceiver
}

// EventProcessor wraps an event receiver, reinterpreting parse events.
type EventProcessor interface {
	// Wrap returns a receiver to replace the one given.
	Wrap(receiver EventReceiver) EventReceiver
}

// EventProcessorFunc adapts a function to an EventProcessor, so a Go caller
// can pass a function literal where a processor is wanted.
type EventProcessorFunc func(receiver EventReceiver) EventReceiver

// Wrap calls f.
func (f EventProcessorFunc) Wrap(receiver EventReceiver) EventReceiver {
	return f(receiver)
}

// IdentityProcessor is an event processor that returns its input unchanged.
type IdentityProcessor struct{}

// Wrap returns the receiver it is given.
func (IdentityProcessor) Wrap(receiver EventReceiver) EventReceiver { return receiver }

// Processors holds the event processors the original defines.
var Processors = struct {
	// Identity returns its input unchanged.
	Identity EventProcessor
}{
	Identity: IdentityProcessor{},
}

// receiverWrapper wraps an EventReceiver and forwards events to it, as the
// original's HtmlStreamEventReceiverWrapper does.
//
// A wrapper that overrides some of the forwarding methods keeps the rest.
type receiverWrapper struct {
	underlying EventReceiver
}

func (w receiverWrapper) OpenDocument() { w.underlying.OpenDocument() }
func (w receiverWrapper) OpenTag(name string, attrs *AttrList) {
	w.underlying.OpenTag(name, attrs)
}
func (w receiverWrapper) CloseTag(name string) { w.underlying.CloseTag(name) }
func (w receiverWrapper) CloseDocument()       { w.underlying.CloseDocument() }
func (w receiverWrapper) Text(text string)     { w.underlying.Text(text) }

// unwrap walks the wrappers around a receiver, returning the receiver they
// forward to.
func unwrap(r EventReceiver) EventReceiver {
	for {
		w, ok := r.(interface{ unwrapped() EventReceiver })
		if !ok {
			return r
		}
		r = w.unwrapped()
	}
}

func (w receiverWrapper) unwrapped() EventReceiver { return w.underlying }

// stringSet builds a set of strings.
func stringSet(elements ...string) map[string]struct{} {
	s := make(map[string]struct{}, len(elements))
	for _, e := range elements {
		s[e] = struct{}{}
	}
	return s
}

func setContains(s map[string]struct{}, e string) bool {
	_, ok := s[e]
	return ok
}

// joinStrings joins non-empty strings with a space.
func joinStrings(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		if b.Len() != 0 {
			b.WriteString(" ")
		}
		b.WriteString(p)
	}
	return b.String()
}
