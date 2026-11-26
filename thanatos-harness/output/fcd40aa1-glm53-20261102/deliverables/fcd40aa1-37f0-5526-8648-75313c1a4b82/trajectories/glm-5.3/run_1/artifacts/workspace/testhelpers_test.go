// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source code and binary forms, with or without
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
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED.  IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

import (
	"strings"
	"testing"
)

// assertSanitizes checks that policy sanitizes input to want, that the result
// is stable under a second pass, and that a listener reports the same output.
//
// The original also compares against a browser's parse of both strings.  Go's
// standard library has no HTML parser, and this module requires nothing beyond
// it, so that comparison stays with the original's test suite.
func assertSanitizes(t *testing.T, policy *PolicyFactory, input, want string) {
	t.Helper()
	got := policy.Sanitize(input)
	if got != want {
		t.Errorf("sanitize(%q) = %q, want %q", input, got, want)
		return
	}
	if again := policy.Sanitize(got); again != got {
		t.Errorf("sanitize(sanitize(%q)) = %q, want %q", input, again, got)
	}
	// A listener must not change the output, including through the reporter
	// decorator the listener installs.
	if withListener := policy.SanitizeWithListener(input, noopListener{}, nil); withListener != got {
		t.Errorf("sanitize with listener = %q, want %q", withListener, got)
	}
	assertBalancedPolicyEvents(t, policy, input)
	assertBalancedPolicyEvents(t, policy, got)
}

// noopListener accepts every change the policy reports.
type noopListener struct{}

func (noopListener) DiscardedTag(context interface{}, elementName string) {}
func (noopListener) DiscardedAttributes(context interface{}, tagName string, attributeNames []string) {
}
func (noopListener) DiscardedAttribute(context interface{}, tagName, attributeName, attributeValue string) {
}
func (noopListener) DiscardedText(context interface{}, elementName, text string) {}

// assertBalancedPolicyEvents checks that the events a policy emits behind a
// balancing renderer describe balanced markup: every start has its end before
// the document closes.
func assertBalancedPolicyEvents(t *testing.T, policy *PolicyFactory, input string) {
	t.Helper()
	var open []string
	balanced := true
	var sink strings.Builder
	p := policy.Apply(newHtmlStreamRenderer(&sink, nil))
	wrapped := &balancedCheckingReceiver{p: p, open: &open, balanced: &balanced}
	sanitize(input, wrapped)
	if !balanced || len(open) != 0 {
		t.Errorf("policy events for %q are not balanced (unclosed %q)", input, open)
	}
}

// balancedCheckingReceiver checks that the events a policy emits are balanced.
type balancedCheckingReceiver struct {
	p        policy
	open     *[]string
	balanced *bool
}

func (b *balancedCheckingReceiver) openDocument() {
	if len(*b.open) != 0 {
		*b.balanced = false
	}
	b.p.openDocument()
}

func (b *balancedCheckingReceiver) closeDocument() {
	if len(*b.open) != 0 {
		*b.balanced = false
	}
	b.p.closeDocument()
}

func (b *balancedCheckingReceiver) openTag(elementName string, attrs []string) {
	if !isVoidElement(canonicalElementName(elementName)) {
		*b.open = append(*b.open, canonicalElementName(elementName))
	}
	b.p.openTag(elementName, attrs)
}

func (b *balancedCheckingReceiver) closeTag(elementName string) {
	canon := canonicalElementName(elementName)
	if isVoidElement(canon) {
		return
	}
	n := len(*b.open)
	if n == 0 || (*b.open)[n-1] != canon {
		*b.balanced = false
		return
	}
	*b.open = (*b.open)[:n-1]
	b.p.closeTag(elementName)
}

func (b *balancedCheckingReceiver) text(text string) {
	b.p.text(text)
}
