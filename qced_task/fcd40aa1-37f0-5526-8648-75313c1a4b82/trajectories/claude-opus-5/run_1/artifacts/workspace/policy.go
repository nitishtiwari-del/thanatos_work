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

import "reflect"

// AttributePolicy decides whether an attribute may appear in the output,
// possibly after transforming its value.
type AttributePolicy interface {
	// ApplyAttribute returns the adjusted value and whether the attribute is
	// allowed.  elementName and attributeName are lower-case, and value is
	// the attribute value without quotes and with HTML entities decoded.
	ApplyAttribute(elementName, attributeName, value string) (string, bool)
}

// ElementPolicy decides whether an element may appear in the output, possibly
// after transforming its attributes.
//
// Element policies are applied after attribute policies so they can be used
// to add extra attributes.
type ElementPolicy interface {
	// ApplyElement returns the adjusted element name, the attributes to use
	// and whether the element is allowed.  elementName is lower-case and
	// attrs holds alternating attribute names and values, which the policy
	// may add to or remove from.
	ApplyElement(elementName string, attrs []string) (string, []string, bool)
}

// AttributePolicyFunc adapts a function to the AttributePolicy interface.
// Each value of this type is a policy of its own: two of them never join into
// one, even when they wrap the same function.
type AttributePolicyFunc struct {
	// Apply is the function the policy calls.
	Apply func(elementName, attributeName, value string) (string, bool)
}

// NewAttributePolicy returns an attribute policy that calls apply.
func NewAttributePolicy(apply func(elementName, attributeName, value string) (string, bool)) AttributePolicy {
	return &AttributePolicyFunc{Apply: apply}
}

// ApplyAttribute calls the policy's function.
func (p *AttributePolicyFunc) ApplyAttribute(elementName, attributeName, value string) (string, bool) {
	return p.Apply(elementName, attributeName, value)
}

// ElementPolicyFunc adapts a function to the ElementPolicy interface.  Each
// value of this type is a policy of its own: two of them never join into one,
// even when they wrap the same function.
type ElementPolicyFunc struct {
	// Apply is the function the policy calls.
	Apply func(elementName string, attrs []string) (string, []string, bool)
}

// NewElementPolicy returns an element policy that calls apply.
func NewElementPolicy(apply func(elementName string, attrs []string) (string, []string, bool)) ElementPolicy {
	return &ElementPolicyFunc{Apply: apply}
}

// ApplyElement calls the policy's function.
func (p *ElementPolicyFunc) ApplyElement(elementName string, attrs []string) (string, []string, bool) {
	return p.Apply(elementName, attrs)
}

// identityAttributePolicy returns the value unchanged.
type identityAttributePolicy struct{}

func (identityAttributePolicy) ApplyAttribute(elementName, attributeName, value string) (string, bool) {
	return value, true
}

// rejectAllAttributePolicy rejects all values.
type rejectAllAttributePolicy struct{}

func (rejectAllAttributePolicy) ApplyAttribute(elementName, attributeName, value string) (string, bool) {
	return "", false
}

// IdentityAttributePolicy is an attribute policy that returns the value
// unchanged.
var IdentityAttributePolicy AttributePolicy = identityAttributePolicy{}

// RejectAllAttributePolicy is an attribute policy that rejects all values.
var RejectAllAttributePolicy AttributePolicy = rejectAllAttributePolicy{}

// identityElementPolicy returns the element unchanged.
type identityElementPolicy struct{}

func (identityElementPolicy) ApplyElement(elementName string, attrs []string) (string, []string, bool) {
	return elementName, attrs, true
}

// rejectAllElementPolicy rejects all elements.
type rejectAllElementPolicy struct{}

func (rejectAllElementPolicy) ApplyElement(elementName string, attrs []string) (string, []string, bool) {
	return "", attrs, false
}

// IdentityElementPolicy is an element policy that returns the element
// unchanged.
var IdentityElementPolicy ElementPolicy = identityElementPolicy{}

// RejectAllElementPolicy is an element policy that rejects all elements.
var RejectAllElementPolicy ElementPolicy = rejectAllElementPolicy{}

// joinedAttributePolicy applies the policies it holds in order, failing early
// if any of them fails.
type joinedAttributePolicy struct {
	policies []AttributePolicy
}

func (p *joinedAttributePolicy) ApplyAttribute(elementName, attributeName, rawValue string) (string, bool) {
	value := rawValue
	for _, part := range p.policies {
		var ok bool
		if value, ok = part.ApplyAttribute(elementName, attributeName, value); !ok {
			return "", false
		}
	}
	return value, true
}

func (p *joinedAttributePolicy) equals(o any) bool {
	other, ok := o.(*joinedAttributePolicy)
	if !ok || len(other.policies) != len(p.policies) {
		return false
	}
	for i, part := range p.policies {
		if !policiesEqual(part, other.policies[i]) {
			return false
		}
	}
	return true
}

// joinedElementPolicy applies the policies it holds in order, failing early
// if any of them fails.
type joinedElementPolicy struct {
	policies []ElementPolicy
}

func (p *joinedElementPolicy) ApplyElement(elementName string, attrs []string) (string, []string, bool) {
	filteredElementName := elementName
	for _, part := range p.policies {
		var ok bool
		if filteredElementName, attrs, ok = part.ApplyElement(filteredElementName, attrs); !ok {
			return "", attrs, false
		}
	}
	return filteredElementName, attrs, true
}

func (p *joinedElementPolicy) equals(o any) bool {
	other, ok := o.(*joinedElementPolicy)
	if !ok || len(other.policies) != len(p.policies) {
		return false
	}
	for i, part := range p.policies {
		if !policiesEqual(part, other.policies[i]) {
			return false
		}
	}
	return true
}

// policiesEqual reports whether a and b are the same policy, the test the
// joiners use to drop duplicates.  A policy may define it by implementing
// equals; otherwise two policies are the same when they are the same
// comparable value, so that a policy built around a function is only ever
// equal to itself.
func policiesEqual(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if e, ok := a.(interface{ equals(any) bool }); ok {
		return e.equals(b)
	}
	ta, tb := reflect.TypeOf(a), reflect.TypeOf(b)
	return ta == tb && ta.Comparable() && a == b
}

// attrJoinStrategy joins the joinable attribute policies that share it into
// one policy.
type attrJoinStrategy interface {
	// name identifies the strategy, so that the policies to join by it are
	// grouped together.
	name() string
	// join returns the one policy that applies all of the given ones.
	join(policies []joinableAttributePolicy) joinableAttributePolicy
}

// joinableAttributePolicy is an attribute policy that asks to be joined with
// others of its kind by a strategy of its own, instead of being applied one
// after the other.
type joinableAttributePolicy interface {
	AttributePolicy
	joinStrategy() attrJoinStrategy
}

// elementJoinStrategy joins the joinable element policies that share it into
// one policy.
type elementJoinStrategy interface {
	name() string
	join(policies []joinableElementPolicy) joinableElementPolicy
}

// joinableElementPolicy is an element policy that asks to be joined with
// others of its kind by a strategy of its own.
type joinableElementPolicy interface {
	ElementPolicy
	joinStrategy() elementJoinStrategy
}

// joinAttributePolicies returns an attribute policy equivalent to applying
// all the given policies in order, failing early if any of them fails.
func joinAttributePolicies(policies ...AttributePolicy) AttributePolicy {
	var uniq []AttributePolicy
	var strategyNames []string
	grouped := map[string][]joinableAttributePolicy{}
	strategies := map[string]attrJoinStrategy{}

	var unroll func(p AttributePolicy)
	unroll = func(p AttributePolicy) {
		if joined, ok := p.(*joinedAttributePolicy); ok {
			for _, part := range joined.policies {
				unroll(part)
			}
			return
		}
		if sj, ok := p.(joinableAttributePolicy); ok {
			strategy := sj.joinStrategy()
			name := strategy.name()
			if _, seen := strategies[name]; !seen {
				strategies[name] = strategy
				strategyNames = append(strategyNames, name)
			}
			for _, already := range grouped[name] {
				if policiesEqual(already, sj) {
					return
				}
			}
			grouped[name] = append(grouped[name], sj)
			return
		}
		for _, already := range uniq {
			if policiesEqual(already, p) {
				return
			}
		}
		uniq = append(uniq, p)
	}
	for _, p := range policies {
		if p != nil {
			unroll(p)
		}
	}
	for _, p := range uniq {
		if policiesEqual(p, RejectAllAttributePolicy) {
			return RejectAllAttributePolicy
		}
	}
	for _, name := range strategyNames {
		toJoin := grouped[name]
		var joined AttributePolicy
		if len(toJoin) == 1 {
			joined = toJoin[0]
		} else {
			joined = strategies[name].join(toJoin)
		}
		duplicate := false
		for _, already := range uniq {
			if policiesEqual(already, joined) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			uniq = append(uniq, joined)
		}
	}
	kept := uniq[:0]
	for _, p := range uniq {
		if !policiesEqual(p, IdentityAttributePolicy) {
			kept = append(kept, p)
		}
	}
	switch len(kept) {
	case 0:
		return IdentityAttributePolicy
	case 1:
		return kept[0]
	default:
		return &joinedAttributePolicy{policies: append([]AttributePolicy(nil), kept...)}
	}
}

// joinElementPolicies returns an element policy equivalent to applying all
// the given policies in order, failing early if any of them fails.
func joinElementPolicies(policies ...ElementPolicy) ElementPolicy {
	var uniq []ElementPolicy
	var strategyNames []string
	grouped := map[string][]joinableElementPolicy{}
	strategies := map[string]elementJoinStrategy{}

	var unroll func(p ElementPolicy)
	unroll = func(p ElementPolicy) {
		if joined, ok := p.(*joinedElementPolicy); ok {
			for _, part := range joined.policies {
				unroll(part)
			}
			return
		}
		if sj, ok := p.(joinableElementPolicy); ok {
			strategy := sj.joinStrategy()
			name := strategy.name()
			if _, seen := strategies[name]; !seen {
				strategies[name] = strategy
				strategyNames = append(strategyNames, name)
			}
			for _, already := range grouped[name] {
				if policiesEqual(already, sj) {
					return
				}
			}
			grouped[name] = append(grouped[name], sj)
			return
		}
		for _, already := range uniq {
			if policiesEqual(already, p) {
				return
			}
		}
		uniq = append(uniq, p)
	}
	for _, p := range policies {
		if p != nil {
			unroll(p)
		}
	}
	for _, p := range uniq {
		if policiesEqual(p, RejectAllElementPolicy) {
			return RejectAllElementPolicy
		}
	}
	for _, name := range strategyNames {
		toJoin := grouped[name]
		var joined ElementPolicy
		if len(toJoin) == 1 {
			joined = toJoin[0]
		} else {
			joined = strategies[name].join(toJoin)
		}
		duplicate := false
		for _, already := range uniq {
			if policiesEqual(already, joined) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			uniq = append(uniq, joined)
		}
	}
	kept := uniq[:0]
	for _, p := range uniq {
		if !policiesEqual(p, IdentityElementPolicy) {
			kept = append(kept, p)
		}
	}
	switch len(kept) {
	case 0:
		return IdentityElementPolicy
	case 1:
		return kept[0]
	default:
		return &joinedElementPolicy{policies: append([]ElementPolicy(nil), kept...)}
	}
}
