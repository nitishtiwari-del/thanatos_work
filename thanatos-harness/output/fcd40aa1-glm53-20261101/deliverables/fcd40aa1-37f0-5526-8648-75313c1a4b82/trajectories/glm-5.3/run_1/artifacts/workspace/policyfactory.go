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
// CAUSED ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitize

// This file holds the factory that links a sanitizer to an output receiver, and
// the composition of policies.

// PolicyFactory is a factory that can be used to link a sanitizer to an output
// receiver, and that provides a convenient Sanitize method and an And method to
// compose policies.
//
// A PolicyFactory is immutable and safe to share between goroutines.  Binding
// one to an output channel is cheap, so there is no reason to cache anything
// further down.
type PolicyFactory struct {
	policies           map[string]*ElementAndAttributePolicies
	globalAttrPolicies map[string]AttributePolicy
	textContainers     map[string]struct{}
	// Elements in which text is disallowed, from DisallowTextIn, whether the
	// element is kept, renamed or dropped.  Disjoint from textContainers.
	disallowedTextContainers map[string]struct{}
	preprocessor             EventProcessor
	postprocessor            EventProcessor
}

// NewPolicyFactory returns a factory from the compiled state of a builder.
func NewPolicyFactory(
	policies map[string]*ElementAndAttributePolicies,
	textContainers map[string]struct{},
	disallowedTextContainers map[string]struct{},
	globalAttrPolicies map[string]AttributePolicy,
	preprocessor, postprocessor EventProcessor) *PolicyFactory {
	return &PolicyFactory{
		policies:                 policies,
		textContainers:           textContainers,
		disallowedTextContainers: disallowedTextContainers,
		globalAttrPolicies:       globalAttrPolicies,
		preprocessor:             preprocessor,
		postprocessor:            postprocessor,
	}
}

// Preprocessor returns the processor that Sanitize applies before the policy.
func (f *PolicyFactory) Preprocessor() EventProcessor { return f.preprocessor }

// Apply produces a sanitizer that emits tokens to out.
func (f *PolicyFactory) Apply(out EventReceiver) Policy {
	return newSanitizerPolicy(
		f.postprocessor.Wrap(out), f.policies, f.textContainers,
		f.disallowedTextContainers)
}

// ApplyWithListener produces a sanitizer that emits tokens to out and that
// notifies listener of any dropped tags, attributes and text.
//
// Text the policy removes from a kept literal-content element is reported
// through DiscardedText with any out.  Content that out itself cannot render,
// such as a --> inside a kept script element, is reported only when out is a
// StreamRenderer, possibly behind wrappers, since that is where the second
// decision to drop it is made; Sanitize always uses one.
//
// context is the value passed with notifications.  This can be used to let the
// listener know from which connection or request the questionable HTML was
// received.
func (f *PolicyFactory) ApplyWithListener(
	out EventReceiver, listener ChangeListener, context interface{}) Policy {
	if listener == nil {
		return f.Apply(out)
	}
	r := NewChangeReporter(out, listener, context)
	r.SetPolicy(f.Apply(r.WrappedRenderer()))
	return r.WrappedPolicy()
}

// Sanitize sanitizes a string of HTML.
func (f *PolicyFactory) Sanitize(html string) string {
	return f.SanitizeWithListener(html, nil, nil)
}

// SanitizeWithListener sanitizes a string of HTML and reports the names of
// rejected elements and attributes to listener, along with the rejected
// attributes' values and any content the policy or renderer could not emit.
//
// html is the string of HTML to sanitize.  listener, when non-nil, receives
// notifications of tags, attributes and text that were rejected.  This may tie
// into intrusion detection systems.  context is the value passed with
// notifications.
//
// The return value is a string of HTML that complies with this factory's policy.
func (f *PolicyFactory) SanitizeWithListener(
	html string, listener ChangeListener, context interface{}) string {
	var out stringsBuilder
	renderer := NewStreamRenderer(&out, nil, nil)
	SanitizeWithProcessor(
		html,
		f.ApplyWithListener(renderer, listener, context),
		f.preprocessor)
	return out.String()
}

// And produces a factory that allows the union of the grants, and intersects
// policies where they overlap on a particular granted attribute or element name.
//
// The guard a builder puts on URL attributes when it allowed no protocol is a
// default rather than a policy, so it yields here to the other factory's
// protocol allowlist; two allowlists intersect like any other overlapping
// policies.  A builder configured with AllowOnlyRelativeUrls instead supplies
// an explicit empty allowlist that continues to reject absolute URLs after
// composition.  See AllowUrlProtocols.
func (f *PolicyFactory) And(other *PolicyFactory) *PolicyFactory {
	builder := map[string]*ElementAndAttributePolicies{}
	// Merge this and other into a map of element names to attribute policies.
	for elName, p := range f.policies {
		q, ok := other.policies[elName]
		if ok {
			joined := p.and(*q)
			p = &joined
		} else {
			// Mix in any globals that are not already taken into account in this.
			joined := p.andGlobals(other.globalAttrPolicies)
			p = &joined
		}
		builder[elName] = p
	}
	// Handle keys that are in other but not in this.
	for elName, p := range other.policies {
		if _, ok := f.policies[elName]; !ok {
			// Mix in any globals that are not already taken into account in this.
			q := p.andGlobals(f.globalAttrPolicies)
			builder[elName] = &q
		}
	}
	allTextContainers := f.textContainers
	switch {
	case containsAll(f.textContainers, other.textContainers):
	case containsAll(other.textContainers, f.textContainers):
		allTextContainers = other.textContainers
	default:
		containerBuilder := map[string]struct{}{}
		for e := range f.textContainers {
			containerBuilder[e] = struct{}{}
		}
		for e := range other.textContainers {
			containerBuilder[e] = struct{}{}
		}
		allTextContainers = containerBuilder
	}
	// A disallowTextIn from either factory carries over, unless the other allows
	// text in that element: grants union here as they do above, and the two sets
	// stay disjoint as they are in a single builder.
	disallowedBuilder := map[string]struct{}{}
	for e := range f.disallowedTextContainers {
		disallowedBuilder[e] = struct{}{}
	}
	for e := range other.disallowedTextContainers {
		disallowedBuilder[e] = struct{}{}
	}
	for e := range allTextContainers {
		delete(disallowedBuilder, e)
	}
	allGlobalAttrPolicies := f.globalAttrPolicies
	switch {
	case len(other.globalAttrPolicies) == 0:
	case len(f.globalAttrPolicies) == 0:
		allGlobalAttrPolicies = other.globalAttrPolicies
	default:
		ab := map[string]AttributePolicy{}
		for attrName, e := range f.globalAttrPolicies {
			ab[attrName] = JoinAttributePolicies(e, other.globalAttrPolicies[attrName])
		}
		for attrName, e := range other.globalAttrPolicies {
			if _, ok := f.globalAttrPolicies[attrName]; !ok {
				ab[attrName] = e
			}
		}
		allGlobalAttrPolicies = ab
	}
	compositionOfPreprocessors := ComposeProcessors(f.preprocessor, other.preprocessor)
	compositionOfPostprocessors := ComposeProcessors(f.postprocessor, other.postprocessor)
	return NewPolicyFactory(
		builder, allTextContainers, disallowedBuilder,
		allGlobalAttrPolicies,
		compositionOfPreprocessors, compositionOfPostprocessors)
}

// containsAll reports whether a holds every element of b.
func containsAll(a, b map[string]struct{}) bool {
	for e := range b {
		if _, ok := a[e]; !ok {
			return false
		}
	}
	return true
}

// ComposeProcessors returns a processor whose Wrap wraps its input in f wrapped
// in g.
func ComposeProcessors(g, f EventProcessor) EventProcessor {
	if f == Processors.Identity {
		return g
	}
	if g == Processors.Identity {
		return f
	}
	return composedProcessor{g: g, f: f}
}

// composedProcessor composes two processors.
type composedProcessor struct {
	g, f EventProcessor
}

// Wrap wraps the receiver in f wrapped in g.
func (c composedProcessor) Wrap(receiver EventReceiver) EventReceiver {
	return c.g.Wrap(c.f.Wrap(receiver))
}
