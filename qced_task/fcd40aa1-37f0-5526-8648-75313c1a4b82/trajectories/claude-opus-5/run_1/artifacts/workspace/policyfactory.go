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

import "strings"

// PolicyFactory is a factory for sanitizer policies.  It is immutable, so one
// factory can serve any number of sanitizations, including concurrent ones.
type PolicyFactory struct {
	policies                 map[string]*elementAndAttributePolicies
	globalAttrPolicies       map[string]AttributePolicy
	textContainers           map[string]bool
	disallowedTextContainers map[string]bool
	preprocessor             StreamEventProcessor
	postprocessor            StreamEventProcessor
}

// Apply returns a policy that sends the events it keeps to out.
func (f *PolicyFactory) Apply(out StreamEventReceiver) Policy {
	return newSanitizerPolicy(
		f.postprocessor.Wrap(out), f.policies, f.textContainers, f.disallowedTextContainers)
}

// ApplyWithListener returns a policy that sends the events it keeps to out
// and reports to listener every element, attribute and text node it drops.
// context is passed to the listener with each report.
func (f *PolicyFactory) ApplyWithListener(out StreamEventReceiver, listener ChangeListener, context any) Policy {
	if listener == nil {
		return f.Apply(out)
	}
	reporter := NewChangeReporter(out, listener, context)
	reporter.SetPolicy(f.Apply(reporter.WrappedRenderer()))
	return reporter.WrappedPolicy()
}

// Sanitize returns the HTML of html that the factory's policies allow.
func (f *PolicyFactory) Sanitize(html string) string {
	return f.SanitizeWithListener(html, nil, nil)
}

// SanitizeWithListener returns the HTML of html that the factory's policies
// allow, reporting to listener every element, attribute and text node it
// drops.  context is passed to the listener with each report.
func (f *PolicyFactory) SanitizeWithListener(html string, listener ChangeListener, context any) string {
	var out strings.Builder
	out.Grow(len(html))
	renderer := NewStreamRenderer(&out, nil)
	SanitizeHTMLWithPreprocessor(html, f.ApplyWithListener(renderer, listener, context), f.preprocessor)
	return out.String()
}

// And returns a factory that allows what both factories allow.
func (f *PolicyFactory) And(g *PolicyFactory) *PolicyFactory {
	policies := make(map[string]*elementAndAttributePolicies, len(f.policies)+len(g.policies))
	for elName, p := range f.policies {
		if q, ok := g.policies[elName]; ok {
			p = p.and(q)
		} else {
			p = p.andGlobals(g.globalAttrPolicies)
		}
		policies[elName] = p
	}
	for elName, p := range g.policies {
		if _, ok := f.policies[elName]; !ok {
			policies[elName] = p.andGlobals(f.globalAttrPolicies)
		}
	}

	var allTextContainers map[string]bool
	switch {
	case containsAllStrings(f.textContainers, g.textContainers):
		allTextContainers = f.textContainers
	case containsAllStrings(g.textContainers, f.textContainers):
		allTextContainers = g.textContainers
	default:
		allTextContainers = make(map[string]bool, len(f.textContainers)+len(g.textContainers))
		for name := range f.textContainers {
			allTextContainers[name] = true
		}
		for name := range g.textContainers {
			allTextContainers[name] = true
		}
	}
	allDisallowedTextContainers := map[string]bool{}
	for _, set := range []map[string]bool{f.disallowedTextContainers, g.disallowedTextContainers} {
		for name := range set {
			if !allTextContainers[name] {
				allDisallowedTextContainers[name] = true
			}
		}
	}

	var allGlobalAttrPolicies map[string]AttributePolicy
	switch {
	case len(g.globalAttrPolicies) == 0:
		allGlobalAttrPolicies = f.globalAttrPolicies
	case len(f.globalAttrPolicies) == 0:
		allGlobalAttrPolicies = g.globalAttrPolicies
	default:
		allGlobalAttrPolicies = make(map[string]AttributePolicy, len(f.globalAttrPolicies)+len(g.globalAttrPolicies))
		for attrName, policy := range f.globalAttrPolicies {
			allGlobalAttrPolicies[attrName] = joinAttributePolicies(policy, g.globalAttrPolicies[attrName])
		}
		for attrName, policy := range g.globalAttrPolicies {
			if _, ok := f.globalAttrPolicies[attrName]; !ok {
				allGlobalAttrPolicies[attrName] = policy
			}
		}
	}

	return &PolicyFactory{
		policies:                 policies,
		globalAttrPolicies:       allGlobalAttrPolicies,
		textContainers:           allTextContainers,
		disallowedTextContainers: allDisallowedTextContainers,
		preprocessor:             composeProcessors(f.preprocessor, g.preprocessor),
		postprocessor:            composeProcessors(f.postprocessor, g.postprocessor),
	}
}

// containsAllStrings reports whether every member of b is a member of a.
func containsAllStrings(a, b map[string]bool) bool {
	for s := range b {
		if !a[s] {
			return false
		}
	}
	return true
}
