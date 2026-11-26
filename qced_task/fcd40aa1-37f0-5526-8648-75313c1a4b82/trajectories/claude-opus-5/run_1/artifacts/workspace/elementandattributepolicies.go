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

// HTMLTagSkipType says whether a start tag with no attributes may be left out
// of the output, which lets a policy drop tags that add nothing.
type HTMLTagSkipType int

const (
	// SkipTag drops the tag when it has no attributes.
	SkipTag HTMLTagSkipType = iota
	// SkipTagByDefault drops the tag when it has no attributes, but yields to
	// a combined policy that says otherwise.
	SkipTagByDefault
	// DoNotSkipTag keeps the tag even when it has no attributes.
	DoNotSkipTag
	// DoNotSkipTagByDefault keeps the tag even when it has no attributes, but
	// yields to a combined policy that says otherwise.
	DoNotSkipTagByDefault
)

// and combines two skip types, as combining two policies does.
func (s HTMLTagSkipType) and(other HTMLTagSkipType) HTMLTagSkipType {
	if s == other || other == SkipTagByDefault {
		return s
	}
	if other == DoNotSkipTag {
		return other
	}
	if other == DoNotSkipTagByDefault {
		return s
	}
	return SkipTag
}

// skipAvailability reports whether the type allows a tag without attributes
// to be skipped.
func (s HTMLTagSkipType) skipAvailability() bool {
	return s == SkipTag || s == SkipTagByDefault
}

// elementAndAttributePolicies holds all the information needed to sanitize
// one kind of element.
type elementAndAttributePolicies struct {
	elementName     string
	elPolicy        ElementPolicy
	attrPolicies    map[string]AttributePolicy
	htmlTagSkipType HTMLTagSkipType
}

func newElementAndAttributePolicies(
	elementName string,
	elPolicy ElementPolicy,
	attrPolicies map[string]AttributePolicy,
	htmlTagSkipType HTMLTagSkipType,
) *elementAndAttributePolicies {
	copied := make(map[string]AttributePolicy, len(attrPolicies))
	for name, policy := range attrPolicies {
		copied[name] = policy
	}
	return &elementAndAttributePolicies{elementName, elPolicy, copied, htmlTagSkipType}
}

// and returns the policies that allow what both these and p allow.
func (e *elementAndAttributePolicies) and(p *elementAndAttributePolicies) *elementAndAttributePolicies {
	joinedAttrPolicies := make(map[string]AttributePolicy, len(e.attrPolicies))
	for attrName, a := range e.attrPolicies {
		if b, ok := p.attrPolicies[attrName]; ok {
			a = joinAttributePolicies(a, b)
		}
		joinedAttrPolicies[attrName] = a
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

// andGlobals returns the policies with the global attribute policies folded
// in.
func (e *elementAndAttributePolicies) andGlobals(globalAttrPolicies map[string]AttributePolicy) *elementAndAttributePolicies {
	if len(globalAttrPolicies) == 0 {
		return e
	}
	var anded map[string]AttributePolicy
	copyPolicies := func() {
		if anded == nil {
			anded = make(map[string]AttributePolicy, len(e.attrPolicies)+len(globalAttrPolicies))
			for name, policy := range e.attrPolicies {
				anded[name] = policy
			}
		}
	}
	for attrName, attrPolicy := range e.attrPolicies {
		if globalAttrPolicy, ok := globalAttrPolicies[attrName]; ok {
			joined := joinAttributePolicies(attrPolicy, globalAttrPolicy)
			if !policiesEqual(joined, attrPolicy) {
				copyPolicies()
				anded[attrName] = joined
			}
		}
	}
	for attrName, globalAttrPolicy := range globalAttrPolicies {
		if _, ok := e.attrPolicies[attrName]; !ok {
			copyPolicies()
			anded[attrName] = globalAttrPolicy
		}
	}
	if anded == nil {
		return e
	}
	return &elementAndAttributePolicies{e.elementName, e.elPolicy, anded, e.htmlTagSkipType}
}
