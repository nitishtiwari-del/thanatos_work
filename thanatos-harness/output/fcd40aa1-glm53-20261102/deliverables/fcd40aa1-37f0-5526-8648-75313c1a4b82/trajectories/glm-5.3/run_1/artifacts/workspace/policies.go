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
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

import "reflect"

// elementPolicy is a policy that can be applied to an element to decide
// whether or not to allow it in the output, possibly after transforming
// attributes.
//
// Element policies are applied after attribute policies so they can be used to
// add extra attributes.
type elementPolicy interface {
	// apply takes the lower-case element name and a list of alternating
	// attribute names and values, which it may add to or remove from.  It
	// returns the adjusted element name, the adjusted attributes, and whether
	// the element is allowed.
	apply(elementName string, attrs []string) (string, []string, bool)
}

// attributePolicy is a policy that can be applied to an HTML attribute to
// decide whether or not to allow it in the output, possibly after transforming
// its value.
type attributePolicy interface {
	// apply takes the lower-case element name, the lower-case attribute name
	// and the value without quotes and with HTML entities decoded.  It returns
	// the adjusted value and whether the attribute is allowed.
	apply(elementName, attributeName, value string) (string, bool)
}

// joinableAttributePolicy is an attribute policy that can request special
// joining: policies whose joinKey is the same are grouped together and joined
// by joinGroup.
type joinableAttributePolicy interface {
	attributePolicy
	// joinKey identifies the grouping strategy.
	joinKey() string
	// joinGroup joins a group of policies with the same joinKey.
	joinGroup(group []joinableAttributePolicy) attributePolicy
}

// joinableElementPolicy is an element policy that can request special joining:
// policies whose joinKey is the same are grouped together and joined by
// joinGroup.
type joinableElementPolicy interface {
	elementPolicy
	// joinKey identifies the grouping strategy.
	joinKey() string
	// joinGroup joins a group of policies with the same joinKey.
	joinGroup(group []joinableElementPolicy) elementPolicy
}

// identityElementPolicy is an element policy that returns the element
// unchanged.
type identityElementPolicy struct{}

func (identityElementPolicy) apply(elementName string, attrs []string) (string, []string, bool) {
	return elementName, attrs, true
}

// rejectAllElementPolicy is an element policy that rejects all elements.
type rejectAllElementPolicy struct{}

func (rejectAllElementPolicy) apply(elementName string, attrs []string) (string, []string, bool) {
	return "", nil, false
}

// identityAttributePolicy is an attribute policy that returns the value
// unchanged.
type identityAttributePolicy struct{}

func (identityAttributePolicy) apply(elementName, attributeName, value string) (string, bool) {
	return value, true
}

// rejectAllAttributePolicy is an attribute policy that rejects all values.
type rejectAllAttributePolicy struct{}

func (rejectAllAttributePolicy) apply(elementName, attributeName, value string) (string, bool) {
	return "", false
}

var (
	// identityElementPolicyInstance is the element policy that returns the
	// element unchanged.
	identityElementPolicyInstance = identityElementPolicy{}
	// rejectAllElementPolicyInstance is the element policy that rejects all
	// elements.
	rejectAllElementPolicyInstance = rejectAllElementPolicy{}
	// identityAttributePolicyInstance is the attribute policy that returns the
	// value unchanged.
	identityAttributePolicyInstance = identityAttributePolicy{}
	// rejectAllAttributePolicyInstance is the attribute policy that rejects all
	// values.
	rejectAllAttributePolicyInstance = rejectAllAttributePolicy{}
)

// samePolicyValue reports whether two policies are the same policy, as the
// original's set of policies does with equals: two policies are the same when
// they have the same type and the same value, and never when either holds a
// value Go cannot compare, such as the function a policy built from a lambda
// delegates to.  Two separately created policies of that kind are two objects
// to the original too.
func samePolicyValue(a, b interface{}) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	if va.Type() != vb.Type() {
		return false
	}
	if !va.Comparable() || !vb.Comparable() {
		return false
	}
	return a == b
}

// joinElementPolicies returns an element policy equivalent to applying the
// given policies in order, failing early if any of them fails.
func joinElementPolicies(policies ...elementPolicy) elementPolicy {
	joiner := &elementPolicyJoiner{uniq: make([]elementPolicy, 0, len(policies))}
	for _, p := range policies {
		if p != nil {
			joiner.unroll(p)
		}
	}
	return joiner.join()
}

// joinedElementPolicy applies a list of element policies in order.
type joinedElementPolicy struct {
	policies []elementPolicy
}

func (j *joinedElementPolicy) apply(elementName string, attrs []string) (string, []string, bool) {
	for _, p := range j.policies {
		name, adjustedAttrs, ok := p.apply(elementName, attrs)
		if !ok {
			return "", nil, false
		}
		elementName, attrs = name, adjustedAttrs
	}
	return elementName, attrs, true
}

// elementPolicyJoiner flattens joined policies, groups special joinables by
// their strategy, drops the identity and stops at the reject-all policy.
type elementPolicyJoiner struct {
	uniq   []elementPolicy
	groups [][]joinableElementPolicy
	keys   []string
}

func (j *elementPolicyJoiner) unroll(x elementPolicy) {
	if joined, ok := x.(*joinedElementPolicy); ok {
		for _, part := range joined.policies {
			j.unroll(part)
		}
		return
	}
	if special, ok := x.(joinableElementPolicy); ok {
		key := special.joinKey()
		for g, k := range j.keys {
			if k == key {
				for _, have := range j.groups[g] {
					if samePolicyValue(have, special) {
						return
					}
				}
				j.groups[g] = append(j.groups[g], special)
				return
			}
		}
		j.keys = append(j.keys, key)
		j.groups = append(j.groups, []joinableElementPolicy{special})
		return
	}
	for _, have := range j.uniq {
		if samePolicyValue(have, x) {
			return
		}
	}
	j.uniq = append(j.uniq, x)
}

func (j *elementPolicyJoiner) join() elementPolicy {
	if containsPolicy(j.uniq, rejectAllElementPolicyInstance) {
		return rejectAllElementPolicyInstance
	}
	for g := range j.groups {
		group := j.groups[g]
		if len(group) == 1 {
			j.uniq = append(j.uniq, group[0])
		} else {
			j.uniq = append(j.uniq, group[0].joinGroup(group))
		}
	}
	j.uniq = removePolicy(j.uniq, identityElementPolicyInstance)
	switch len(j.uniq) {
	case 0:
		return identityElementPolicyInstance
	case 1:
		return j.uniq[0]
	default:
		return &joinedElementPolicy{policies: append([]elementPolicy{}, j.uniq...)}
	}
}

// joinAttributePolicies returns an attribute policy equivalent to applying all
// the given policies in order, failing early if any of them fails.
func joinAttributePolicies(policies ...attributePolicy) attributePolicy {
	joiner := &attributePolicyJoiner{uniq: make([]attributePolicy, 0, len(policies))}
	for _, p := range policies {
		if p != nil {
			joiner.unroll(p)
		}
	}
	return joiner.join()
}

// joinedAttributePolicy applies a list of attribute policies in order.
type joinedAttributePolicy struct {
	policies []attributePolicy
}

func (j *joinedAttributePolicy) apply(elementName, attributeName, value string) (string, bool) {
	for _, p := range j.policies {
		adjusted, ok := p.apply(elementName, attributeName, value)
		if !ok {
			return "", false
		}
		value = adjusted
	}
	return value, true
}

// attributePolicyJoiner flattens joined policies, groups special joinables by
// their strategy, drops the identity and stops at the reject-all policy.
type attributePolicyJoiner struct {
	uniq []attributePolicy
	// groups holds the special joinables in the order their strategy was first
	// seen, one group per strategy.
	groups [][]joinableAttributePolicy
	keys   []string
}

func (j *attributePolicyJoiner) unroll(x attributePolicy) {
	if joined, ok := x.(*joinedAttributePolicy); ok {
		for _, part := range joined.policies {
			j.unroll(part)
		}
		return
	}
	if special, ok := x.(joinableAttributePolicy); ok {
		key := special.joinKey()
		for g, k := range j.keys {
			if k == key {
				for _, have := range j.groups[g] {
					if samePolicyValue(have, special) {
						return
					}
				}
				j.groups[g] = append(j.groups[g], special)
				return
			}
		}
		j.keys = append(j.keys, key)
		j.groups = append(j.groups, []joinableAttributePolicy{special})
		return
	}
	for _, have := range j.uniq {
		if samePolicyValue(have, x) {
			return
		}
	}
	j.uniq = append(j.uniq, x)
}

func (j *attributePolicyJoiner) join() attributePolicy {
	if containsAttrPolicy(j.uniq, rejectAllAttributePolicyInstance) {
		return rejectAllAttributePolicyInstance
	}
	for g := range j.groups {
		group := j.groups[g]
		if len(group) == 1 {
			j.uniq = append(j.uniq, group[0])
		} else {
			j.uniq = append(j.uniq, group[0].joinGroup(group))
		}
	}
	j.uniq = removeAttrPolicy(j.uniq, identityAttributePolicyInstance)
	switch len(j.uniq) {
	case 0:
		return identityAttributePolicyInstance
	case 1:
		return j.uniq[0]
	default:
		return &joinedAttributePolicy{policies: append([]attributePolicy{}, j.uniq...)}
	}
}

func containsPolicy(policies []elementPolicy, want elementPolicy) bool {
	for _, p := range policies {
		if samePolicyValue(p, want) {
			return true
		}
	}
	return false
}

func removePolicy(policies []elementPolicy, drop elementPolicy) []elementPolicy {
	out := policies[:0]
	for _, p := range policies {
		if !samePolicyValue(p, drop) {
			out = append(out, p)
		}
	}
	return out
}

func containsAttrPolicy(policies []attributePolicy, want attributePolicy) bool {
	for _, p := range policies {
		if samePolicyValue(p, want) {
			return true
		}
	}
	return false
}

func removeAttrPolicy(policies []attributePolicy, drop attributePolicy) []attributePolicy {
	out := policies[:0]
	for _, p := range policies {
		if !samePolicyValue(p, drop) {
			out = append(out, p)
		}
	}
	return out
}

// elementAndAttributePolicies encapsulates all the information needed by the
// elementAndAttributePolicyBasedSanitizerPolicy to sanitize one kind of
// element.
type elementAndAttributePolicies struct {
	elementName     string
	elPolicy        elementPolicy
	attrPolicies    map[string]attributePolicy
	htmlTagSkipType htmlTagSkipType
}

func newElementAndAttributePolicies(
	elementName string,
	elPolicy elementPolicy,
	attrPolicies map[string]attributePolicy,
	htmlTagSkipType htmlTagSkipType) *elementAndAttributePolicies {
	copied := make(map[string]attributePolicy, len(attrPolicies))
	for k, v := range attrPolicies {
		copied[k] = v
	}
	return &elementAndAttributePolicies{
		elementName:     elementName,
		elPolicy:        elPolicy,
		attrPolicies:    copied,
		htmlTagSkipType: htmlTagSkipType,
	}
}

// and joins this element's policies with those for the same element from
// another policy.
func (e *elementAndAttributePolicies) and(p *elementAndAttributePolicies) *elementAndAttributePolicies {
	joinedAttrPolicies := make(map[string]attributePolicy, len(e.attrPolicies)+len(p.attrPolicies))
	for attrName, a := range e.attrPolicies {
		if b, ok := p.attrPolicies[attrName]; ok {
			joinedAttrPolicies[attrName] = joinAttributePolicies(a, b)
		} else {
			joinedAttrPolicies[attrName] = a
		}
	}
	for attrName, b := range p.attrPolicies {
		if _, ok := e.attrPolicies[attrName]; !ok {
			joinedAttrPolicies[attrName] = b
		}
	}
	return &elementAndAttributePolicies{
		elementName:     e.elementName,
		elPolicy:        joinElementPolicies(e.elPolicy, p.elPolicy),
		attrPolicies:    joinedAttrPolicies,
		htmlTagSkipType: e.htmlTagSkipType.and(p.htmlTagSkipType),
	}
}

// andGlobals joins the global attribute policies into this element's
// attribute policies.
func (e *elementAndAttributePolicies) andGlobals(globalAttrPolicies map[string]attributePolicy) *elementAndAttributePolicies {
	if len(globalAttrPolicies) == 0 {
		return e
	}
	anded := make(map[string]attributePolicy, len(e.attrPolicies)+len(globalAttrPolicies))
	for attrName, attrPolicy := range e.attrPolicies {
		globalAttrPolicy, ok := globalAttrPolicies[attrName]
		if !ok {
			anded[attrName] = attrPolicy
			continue
		}
		joined := joinAttributePolicies(attrPolicy, globalAttrPolicy)
		anded[attrName] = joined
	}
	for attrName, globalAttrPolicy := range globalAttrPolicies {
		if _, ok := e.attrPolicies[attrName]; !ok {
			anded[attrName] = globalAttrPolicy
		}
	}
	return &elementAndAttributePolicies{
		elementName:     e.elementName,
		elPolicy:        e.elPolicy,
		attrPolicies:    anded,
		htmlTagSkipType: e.htmlTagSkipType,
	}
}
