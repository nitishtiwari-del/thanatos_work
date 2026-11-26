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

// hasCharElementPolicy allows the element when its name holds ch, as the
// original's test policy does, and empties the attribute list it is handed.
type hasCharElementPolicy struct{ ch rune }

func (p hasCharElementPolicy) apply(elementName string, attrs []string) (string, []string, bool) {
	if strings.ContainsRune(elementName, p.ch) {
		return elementName, nil, true
	}
	return "", nil, false
}

// assertElementPolicyPassed checks which of the test element names p allows.
func assertElementPolicyPassed(t *testing.T, p elementPolicy, expected ...string) {
	t.Helper()
	var actual []string
	for _, elName := range []string{"abacus", "abracadabra", "bar", "foo", "far", "cadr", "cdr"} {
		if _, _, ok := p.apply(elName, nil); ok {
			actual = append(actual, elName)
		}
	}
	if got, want := strings.Join(actual, ","), strings.Join(expected, ","); got != want {
		t.Errorf("joined policy allowed %q, want %q", got, want)
	}
}

func TestElementPolicyJoin(t *testing.T) {
	a := hasCharElementPolicy{'a'}
	b := hasCharElementPolicy{'b'}
	c := hasCharElementPolicy{'c'}
	d := hasCharElementPolicy{'d'}
	assertElementPolicyPassed(t, rejectAllElementPolicyInstance)
	assertElementPolicyPassed(t, identityElementPolicyInstance,
		"abacus", "abracadabra", "bar", "foo", "far", "cadr", "cdr")
	assertElementPolicyPassed(t, a, "abacus", "abracadabra", "bar", "far", "cadr")
	assertElementPolicyPassed(t, c, "abacus", "abracadabra", "cadr", "cdr")
	assertElementPolicyPassed(t, d, "abracadabra", "cadr", "cdr")
	aB := joinElementPolicies(a, b)
	bA := joinElementPolicies(b, a)
	assertElementPolicyPassed(t, aB, "abacus", "abracadabra", "bar")
	assertElementPolicyPassed(t, bA, "abacus", "abracadabra", "bar")
	assertElementPolicyPassed(t, joinElementPolicies(bA, bA), "abacus", "abracadabra", "bar")
	assertElementPolicyPassed(t, joinElementPolicies(aB, c), "abacus", "abracadabra")
	assertElementPolicyPassed(t, joinElementPolicies(c, rejectAllElementPolicyInstance))
	assertElementPolicyPassed(t, joinElementPolicies(rejectAllElementPolicyInstance, aB))
}

// TestElementPolicyJoinPoliciesWithoutIdentity checks that joining policies
// built from functions, which have no identity Go can compare, does not compare
// their values at all: two separately built policies of that kind are two
// policies to the original too, and both are applied in order.
func TestElementPolicyJoinPoliciesWithoutIdentity(t *testing.T) {
	hasA := FuncElementPolicy(func(elementName string, attrs []string) (string, []string, bool) {
		return elementName, nil, strings.ContainsRune(elementName, 'a')
	})
	hasB := FuncElementPolicy(func(elementName string, attrs []string) (string, []string, bool) {
		return elementName, nil, strings.ContainsRune(elementName, 'b')
	})
	assertElementPolicyPassed(t, hasA, "abacus", "abracadabra", "bar", "far", "cadr")
	assertElementPolicyPassed(t, joinElementPolicies(hasA, hasB), "abacus", "abracadabra", "bar")
	// Joining a policy with another built from the same function applies both,
	// as joining two distinct objects does.
	assertElementPolicyPassed(t, joinElementPolicies(hasA, hasA), "abacus", "abracadabra", "bar", "far", "cadr")
}

// TestAttributePolicyJoinPoliciesWithoutIdentity checks the same for attribute
// policies built from functions and from sets of allowed values.
func TestAttributePolicyJoinPoliciesWithoutIdentity(t *testing.T) {
	oneValue := FuncAttributePolicy(func(elementName, attributeName, value string) (string, bool) {
		return "one:" + value, true
	})
	otherValue := FuncAttributePolicy(func(elementName, attributeName, value string) (string, bool) {
		return "two:" + value, true
	})
	if value, ok := joinAttributePolicies(oneValue, otherValue).apply("p", "title", "x"); !ok || value != "two:one:x" {
		t.Errorf("join applied %q, want %q", value, "two:one:x")
	}
	// Joining a policy with another built from the same function applies both,
	// as joining two distinct objects does.
	if value, ok := joinAttributePolicies(oneValue, oneValue).apply("p", "title", "x"); !ok || value != "one:one:x" {
		t.Errorf("join applied %q, want %q", value, "one:one:x")
	}

	// A policy built from a set of allowed values holds a map, and two of them
	// join without comparing it.
	oneLetter := matchingValuesPolicy{allowed: map[string]bool{"x": true}}
	twoLetter := matchingValuesPolicy{allowed: map[string]bool{"y": true}}
	if _, ok := joinAttributePolicies(oneLetter, twoLetter).apply("p", "title", "x"); ok {
		t.Errorf("join allows a value the second rejects")
	}
	if _, ok := joinAttributePolicies(oneLetter, twoLetter).apply("p", "title", "y"); ok {
		t.Errorf("join allows a value the first rejects")
	}
	if _, ok := joinAttributePolicies(oneLetter, oneLetter).apply("p", "title", "x"); !ok {
		t.Errorf("joining a policy with itself rejects the value")
	}
}
