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

// This file holds the policies the sanitizer applies to elements and their
// attributes, and the way policies join when factories are combined.

// AttributePolicy is a policy that can be applied to an HTML attribute to
// decide whether to allow it in the output, possibly after transforming its
// value.
//
// The element and attribute names are lower-case, and value is the attribute
// value without quotes and with HTML entities decoded.
//
// Apply returns the adjusted value to allow, or ok=false to disallow the
// attribute.  The original distinguishes an adjusted empty value from a
// disallowed attribute; ok=false is that distinction.
type AttributePolicy interface {
	Apply(elementName, attributeName, value string) (string, bool)
}

// ElementPolicy is a policy that can be applied to an element to decide
// whether to allow it in the output, possibly after transforming attributes.
// Element policies are applied after attribute policies, so they can be used
// to add extra attributes.
//
// attrs holds an attribute name at each even index and its value at the
// following odd one.  A policy may modify it; when removing entries, be
// careful to remove both a name and its associated value.
//
// Apply returns the adjusted element name to allow, or ok=false to disallow the
// element.
type ElementPolicy interface {
	Apply(elementName string, attrs *AttrList) (string, bool)
}

// AttributePolicyFunc adapts a function to an AttributePolicy, so a Go caller
// can pass a function literal where a policy is wanted:
//
//	sanitize.AttributePolicyFunc(
//		func(elementName, attributeName, value string) (string, bool) {
//			return value, true
//		})
type AttributePolicyFunc func(elementName, attributeName, value string) (string, bool)

// Apply calls f.
func (f AttributePolicyFunc) Apply(elementName, attributeName, value string) (string, bool) {
	return f(elementName, attributeName, value)
}

// ElementPolicyFunc adapts a function to an ElementPolicy, so a Go caller can
// pass a function literal where a policy is wanted.
type ElementPolicyFunc func(elementName string, attrs *AttrList) (string, bool)

// Apply calls f.
func (f ElementPolicyFunc) Apply(elementName string, attrs *AttrList) (string, bool) {
	return f(elementName, attrs)
}

// attrPolicyEquals reports whether two attribute policies are the same for the
// purposes of joining, which groups policies into a set before rejoining them.
func attrPolicyEquals(a, b AttributePolicy) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if a == b {
		return true
	}
	if eq, ok := a.(interface{ policyEquals(AttributePolicy) bool }); ok {
		return eq.policyEquals(b)
	}
	return false
}

// elemPolicyEquals reports whether two element policies are the same for the
// purposes of joining.
func elemPolicyEquals(a, b ElementPolicy) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if a == b {
		return true
	}
	if eq, ok := a.(interface{ policyEquals(ElementPolicy) bool }); ok {
		return eq.policyEquals(b)
	}
	return false
}

// attrJoinStrategy joins several policies that were written to be joined --
// a srcset policy, a URL protocol guard or a styling policy -- into one, in a
// way that respects what they mean.
type attrJoinStrategy interface {
	// join reduces toJoin, whose entries all use this strategy, to one policy.
	join(toJoin []AttributePolicy) AttributePolicy
	// key identifies the strategy, so that policies using it can be grouped.
	key() int
}

// joinableAttributePolicy is an AttributePolicy that knows how to join with
// others of its kind.
type joinableAttributePolicy interface {
	AttributePolicy
	joinStrategy() attrJoinStrategy
}

// JoinAttributePolicies returns an attribute policy equivalent to applying all
// the given policies in order, failing early if any of them fails.
//
// The nil policy is ignored, as the original ignores a null one.
func JoinAttributePolicies(policies ...AttributePolicy) AttributePolicy {
	joiner := &attrPolicyJoiner{}
	for _, p := range policies {
		if p != nil {
			joiner.unroll(p)
		}
	}
	return joiner.join()
}

// attrSpecialGroup holds the policies that asked to be joined by one strategy.
type attrSpecialGroup struct {
	strategy attrJoinStrategy
	members  []AttributePolicy
}

// attrPolicyJoiner unrolls joined policies, groups the ones that need special
// joining and dedupes the rest, as the original's JoinHelper does.
type attrPolicyJoiner struct {
	special []attrSpecialGroup
	uniq    []AttributePolicy
}

// contains reports whether uniq already holds p.
func (j *attrPolicyJoiner) contains(p AttributePolicy) bool {
	for _, q := range j.uniq {
		if attrPolicyEquals(p, q) {
			return true
		}
	}
	return false
}

// addUnique adds p unless uniq already holds it.
func (j *attrPolicyJoiner) addUnique(p AttributePolicy) {
	if p == nil {
		panic("null policy")
	}
	if !j.contains(p) {
		j.uniq = append(j.uniq, p)
	}
}

// unroll flattens joined policies, and routes policies that need special
// joining to their strategy's group.
func (j *attrPolicyJoiner) unroll(x AttributePolicy) {
	if joined, ok := x.(*joinedAttributePolicy); ok {
		for _, part := range joined.policies {
			j.unroll(part)
		}
		return
	}
	if sj, ok := x.(joinableAttributePolicy); ok {
		strategy := sj.joinStrategy()
		for i := range j.special {
			if j.special[i].strategy.key() == strategy.key() {
				if !attrSpecialContains(j.special[i].members, sj) {
					j.special[i].members = append(j.special[i].members, sj)
				}
				return
			}
		}
		j.special = append(j.special, attrSpecialGroup{strategy: strategy,
			members: []AttributePolicy{sj}})
		return
	}
	j.addUnique(x)
}

// attrSpecialContains reports whether members holds p.
func attrSpecialContains(members []AttributePolicy, p AttributePolicy) bool {
	for _, q := range members {
		if attrPolicyEquals(p, q) {
			return true
		}
	}
	return false
}

// join reduces everything unrolled so far to one policy.
func (j *attrPolicyJoiner) join() AttributePolicy {
	if j.contains(rejectAllAttributePolicy) {
		return rejectAllAttributePolicy
	}
	for len(j.special) > 0 {
		group := j.special[0]
		j.special = j.special[1:]
		var joined AttributePolicy
		if len(group.members) == 1 {
			joined = group.members[0]
		} else {
			joined = group.strategy.join(group.members)
		}
		j.addUnique(joined)
	}
	j.uniq = removeAttributePolicy(j.uniq, identityAttributePolicy)
	switch len(j.uniq) {
	case 0:
		return identityAttributePolicy
	case 1:
		return j.uniq[0]
	default:
		return &joinedAttributePolicy{policies: j.uniq}
	}
}

// removeAttributePolicy returns policies without every entry equal to p.
func removeAttributePolicy(policies []AttributePolicy, p AttributePolicy) []AttributePolicy {
	out := make([]AttributePolicy, 0, len(policies))
	for _, q := range policies {
		if !attrPolicyEquals(p, q) {
			out = append(out, q)
		}
	}
	return out
}

// joinedAttributePolicy applies its policies in order, failing early.
type joinedAttributePolicy struct {
	policies []AttributePolicy
}

// Apply applies each policy in turn, stopping as soon as one disallows the
// attribute.
func (j *joinedAttributePolicy) Apply(
	elementName, attributeName, value string) (string, bool) {
	v, ok := value, true
	for _, p := range j.policies {
		if !ok {
			break
		}
		v, ok = p.Apply(elementName, attributeName, v)
	}
	return v, ok
}

// policyEquals reports whether two joined policies hold the same policies in
// the same order.
func (j *joinedAttributePolicy) policyEquals(other AttributePolicy) bool {
	o, ok := other.(*joinedAttributePolicy)
	if !ok {
		return false
	}
	if len(j.policies) != len(o.policies) {
		return false
	}
	for i, p := range j.policies {
		if !attrPolicyEquals(p, o.policies[i]) {
			return false
		}
	}
	return true
}

// identityAttributePolicy returns the value unchanged.
type identityAttributePolicyType struct{}

// Apply returns the value unchanged.
func (identityAttributePolicyType) Apply(
	elementName, attributeName, value string) (string, bool) {
	return value, true
}

// IdentityAttributePolicy is an attribute policy that returns the value
// unchanged.
var IdentityAttributePolicy AttributePolicy = identityAttributePolicyType{}

// rejectAllAttributePolicyType rejects all values.
type rejectAllAttributePolicyType struct{}

// Apply rejects every value.
func (rejectAllAttributePolicyType) Apply(
	elementName, attributeName, value string) (string, bool) {
	return "", false
}

// RejectAllAttributePolicy is an attribute policy that rejects all values.
var RejectAllAttributePolicy AttributePolicy = rejectAllAttributePolicyType{}

// identityAttributePolicy and rejectAllAttributePolicy are the two singletons
// the joiner special-cases; they are compared by identity, as the original's
// anonymous classes are.
var (
	identityAttributePolicy  = identityAttributePolicyType{}
	rejectAllAttributePolicy = rejectAllAttributePolicyType{}
)

// JoinElementPolicies returns an element policy equivalent to applying the given
// policies in order, failing early if any of them fails.
//
// The nil policy is ignored, as the original ignores a null one.
func JoinElementPolicies(policies ...ElementPolicy) ElementPolicy {
	joiner := &elemPolicyJoiner{}
	for _, p := range policies {
		if p != nil {
			joiner.unroll(p)
		}
	}
	return joiner.join()
}

// elemJoinStrategy joins several element policies that were written to be
// joined, such as the rel policies of links, into one, in a way that respects
// what they mean.
type elemJoinStrategy interface {
	// join reduces toJoin, whose entries all use this strategy, to one policy.
	join(toJoin []ElementPolicy) ElementPolicy
	// key identifies the strategy, so that policies using it can be grouped.
	key() int
}

// joinableElementPolicy is an ElementPolicy that knows how to join with others
// of its kind.
type joinableElementPolicy interface {
	ElementPolicy
	joinStrategy() elemJoinStrategy
}

// elemPolicyJoiner unrolls joined element policies, groups the ones that need
// special joining and dedupes the rest, as the original's JoinHelper does.
type elemPolicyJoiner struct {
	special []elemSpecialGroup
	uniq    []ElementPolicy
}

// elemSpecialGroup holds the policies that asked to be joined by one strategy.
type elemSpecialGroup struct {
	strategy elemJoinStrategy
	members  []ElementPolicy
}

// contains reports whether uniq already holds p.
func (j *elemPolicyJoiner) contains(p ElementPolicy) bool {
	for _, q := range j.uniq {
		if elemPolicyEquals(p, q) {
			return true
		}
	}
	return false
}

// addUnique adds p unless uniq already holds it.
func (j *elemPolicyJoiner) addUnique(p ElementPolicy) {
	if p == nil {
		panic("null policy")
	}
	if !j.contains(p) {
		j.uniq = append(j.uniq, p)
	}
}

// unroll flattens joined policies and collects the ones that join specially.
func (j *elemPolicyJoiner) unroll(x ElementPolicy) {
	if joined, ok := x.(*joinedElementPolicy); ok {
		for _, part := range joined.policies {
			j.unroll(part)
		}
		return
	}
	if sj, ok := x.(joinableElementPolicy); ok {
		strategy := sj.joinStrategy()
		for i := range j.special {
			if j.special[i].strategy.key() == strategy.key() {
				if !elemPolicyJoinerContainsMember(j.special[i].members, x) {
					j.special[i].members = append(j.special[i].members, x)
				}
				return
			}
		}
		j.special = append(j.special, elemSpecialGroup{
			strategy: strategy, members: []ElementPolicy{x}})
		return
	}
	j.addUnique(x)
}

// elemPolicyJoinerContainsMember reports whether members already holds p.
func elemPolicyJoinerContainsMember(members []ElementPolicy, p ElementPolicy) bool {
	for _, q := range members {
		if elemPolicyEquals(p, q) {
			return true
		}
	}
	return false
}

// join reduces everything unrolled so far to one policy.
func (j *elemPolicyJoiner) join() ElementPolicy {
	if j.contains(rejectAllElementPolicy) {
		return rejectAllElementPolicy
	}
	for i := range j.special {
		group := &j.special[i]
		if len(group.members) == 1 {
			j.addUnique(group.members[0])
			continue
		}
		j.addUnique(group.strategy.join(group.members))
	}
	j.special = nil
	j.uniq = removeElementPolicy(j.uniq, identityElementPolicy)
	switch len(j.uniq) {
	case 0:
		return identityElementPolicy
	case 1:
		return j.uniq[0]
	default:
		return &joinedElementPolicy{policies: j.uniq}
	}
}

// removeElementPolicy returns policies without every entry equal to p.
func removeElementPolicy(policies []ElementPolicy, p ElementPolicy) []ElementPolicy {
	out := make([]ElementPolicy, 0, len(policies))
	for _, q := range policies {
		if !elemPolicyEquals(p, q) {
			out = append(out, q)
		}
	}
	return out
}

// joinedElementPolicy applies its policies in order, failing early.
type joinedElementPolicy struct {
	policies []ElementPolicy
}

// Apply applies each policy in turn, stopping as soon as one disallows the
// element.
func (j *joinedElementPolicy) Apply(
	elementName string, attrs *AttrList) (string, bool) {
	name, ok := elementName, true
	for _, p := range j.policies {
		name, ok = p.Apply(name, attrs)
		if !ok {
			break
		}
	}
	return name, ok
}

// policyEquals reports whether two joined policies hold the same policies in
// the same order.
func (j *joinedElementPolicy) policyEquals(other ElementPolicy) bool {
	o, ok := other.(*joinedElementPolicy)
	if !ok {
		return false
	}
	if len(j.policies) != len(o.policies) {
		return false
	}
	for i, p := range j.policies {
		if !elemPolicyEquals(p, o.policies[i]) {
			return false
		}
	}
	return true
}

// identityElementPolicyType returns the element unchanged.
type identityElementPolicyType struct{}

// Apply returns the element name unchanged.
func (identityElementPolicyType) Apply(
	elementName string, attrs *AttrList) (string, bool) {
	return elementName, true
}

// IdentityElementPolicy is an element policy that returns the element
// unchanged.
var IdentityElementPolicy ElementPolicy = identityElementPolicyType{}

// rejectAllElementPolicyType rejects all elements.
type rejectAllElementPolicyType struct{}

// Apply rejects every element.
func (rejectAllElementPolicyType) Apply(
	elementName string, attrs *AttrList) (string, bool) {
	return "", false
}

// RejectAllElementPolicy is an element policy that rejects all elements.
var RejectAllElementPolicy ElementPolicy = rejectAllElementPolicyType{}

var (
	identityElementPolicy  = identityElementPolicyType{}
	rejectAllElementPolicy = rejectAllElementPolicyType{}
)

// RenameElementPolicy returns an element policy that maps every element to to,
// as the original's renaming policies do.
func RenameElementPolicy(to string) ElementPolicy {
	return elemPolicyFunc(func(elementName string, attrs *AttrList) (string, bool) {
		return to, true
	})
}

// elemPolicyFunc adapts a function to an ElementPolicy.
type elemPolicyFunc func(elementName string, attrs *AttrList) (string, bool)

// Apply calls f.
func (f elemPolicyFunc) Apply(elementName string, attrs *AttrList) (string, bool) {
	return f(elementName, attrs)
}

// HtmlTagSkipType tells the sanitizer how the skipping controls of a policy
// factory combine with those of another.
type HtmlTagSkipType int

// The ways a policy can treat the elements it does not allow.
const (
	// SkipTag drops disallowed tags and their content.
	SkipTag HtmlTagSkipType = iota
	// SkipTagByDefault drops disallowed tags and their content unless another
	// policy factory says otherwise.
	SkipTagByDefault
	// DoNotSkipTag passes disallowed tags through without their content.
	DoNotSkipTag
	// DoNotSkipTagByDefault passes disallowed tags through without their
	// content unless another policy factory says otherwise.
	DoNotSkipTagByDefault
)

// skipAvailability reports whether this type makes a tag's content available
// to the skipping controls.
func (t HtmlTagSkipType) skipAvailability() bool {
	switch t {
	case SkipTag, SkipTagByDefault:
		return true
	default:
		return false
	}
}

// And returns the combination of two skip types, as the original's and does.
func (t HtmlTagSkipType) And(s HtmlTagSkipType) HtmlTagSkipType {
	if t == s || s == SkipTagByDefault {
		return t
	}
	if s == DoNotSkipTag {
		return s
	}
	if s == DoNotSkipTagByDefault {
		return t
	}
	return SkipTag
}

// ElementAndAttributePolicies encapsulates all the information needed to
// sanitize one kind of element.
type ElementAndAttributePolicies struct {
	elementName     string
	elPolicy        ElementPolicy
	attrPolicies    map[string]AttributePolicy
	htmlTagSkipType HtmlTagSkipType
}

// NewElementAndAttributePolicies returns the policies for one element.
func NewElementAndAttributePolicies(
	elementName string, elPolicy ElementPolicy,
	attrPolicies map[string]AttributePolicy,
	htmlTagSkipType HtmlTagSkipType) *ElementAndAttributePolicies {
	return &ElementAndAttributePolicies{
		elementName:     elementName,
		elPolicy:        elPolicy,
		attrPolicies:    attrPolicies,
		htmlTagSkipType: htmlTagSkipType,
	}
}

// and returns the combination of the policies for one element, as
// PolicyFactory.And builds it.
func (p ElementAndAttributePolicies) and(q ElementAndAttributePolicies) ElementAndAttributePolicies {
	if p.elementName != q.elementName {
		panic(p.elementName + " != " + q.elementName)
	}
	joinedAttrPolicies := make(map[string]AttributePolicy, len(p.attrPolicies))
	for attrName, a := range p.attrPolicies {
		if b, ok := q.attrPolicies[attrName]; ok {
			a = JoinAttributePolicies(a, b)
		}
		joinedAttrPolicies[attrName] = a
	}
	for attrName, b := range q.attrPolicies {
		if _, ok := p.attrPolicies[attrName]; !ok {
			joinedAttrPolicies[attrName] = b
		}
	}
	return ElementAndAttributePolicies{
		elementName:     p.elementName,
		elPolicy:        JoinElementPolicies(p.elPolicy, q.elPolicy),
		attrPolicies:    joinedAttrPolicies,
		htmlTagSkipType: p.htmlTagSkipType.And(q.htmlTagSkipType),
	}
}

// andGlobals returns these policies with the global attribute policies of a
// factory applied to them.
func (p ElementAndAttributePolicies) andGlobals(
	globalAttrPolicies map[string]AttributePolicy) ElementAndAttributePolicies {
	if len(globalAttrPolicies) == 0 {
		return p
	}
	var anded map[string]AttributePolicy
	for attrName, attrPolicy := range p.attrPolicies {
		globalAttrPolicy, ok := globalAttrPolicies[attrName]
		if !ok {
			continue
		}
		joined := JoinAttributePolicies(attrPolicy, globalAttrPolicy)
		if !attrPolicyEquals(joined, attrPolicy) {
			if anded == nil {
				anded = copyAttrPolicies(p.attrPolicies)
			}
			anded[attrName] = joined
		}
	}
	for attrName, globalAttrPolicy := range globalAttrPolicies {
		if _, ok := p.attrPolicies[attrName]; !ok {
			if anded == nil {
				anded = copyAttrPolicies(p.attrPolicies)
			}
			anded[attrName] = globalAttrPolicy
		}
	}
	if anded == nil {
		return p
	}
	return ElementAndAttributePolicies{
		elementName:     p.elementName,
		elPolicy:        p.elPolicy,
		attrPolicies:    anded,
		htmlTagSkipType: p.htmlTagSkipType,
	}
}

// copyAttrPolicies returns a copy of a map of attribute policies, preserving
// insertion order as the original's LinkedHashMap does not need to: Go maps
// are unordered, and no caller of this depends on the order.
func copyAttrPolicies(policies map[string]AttributePolicy) map[string]AttributePolicy {
	out := make(map[string]AttributePolicy, len(policies))
	for name, policy := range policies {
		out[name] = policy
	}
	return out
}

// FilterUrlByProtocolAttributePolicy is an attribute policy for attributes
// whose values are URLs that requires that the value have no protocol or have
// an allowed protocol.
//
// URLs with protocols must match the protocol set passed to the constructor.
// URLs without protocols but which specify an origin different from the
// containing page (e.g. //example.org, including the equivalent slash and
// backslash spellings browsers recognize) are only allowed if the policy allows
// both http and https which are normally used to serve HTML.  Same-origin URLs,
// URLs without any protocol or authority part are always allowed.
//
// This class assumes that URLs are either hierarchical, or are opaque, but do
// not look like they contain an authority portion.
type FilterUrlByProtocolAttributePolicy struct {
	protocols map[string]struct{}
}

// NewFilterUrlByProtocolAttributePolicy returns a policy that allows the given
// protocols, which are lower-case protocol names without any trailing colon.
func NewFilterUrlByProtocolAttributePolicy(
	protocols []string) *FilterUrlByProtocolAttributePolicy {
	set := make(map[string]struct{}, len(protocols))
	for _, protocol := range protocols {
		set[protocol] = struct{}{}
	}
	return &FilterUrlByProtocolAttributePolicy{protocols: set}
}

// Apply allows the value only if it names no protocol or one this policy allows.
func (p *FilterUrlByProtocolAttributePolicy) Apply(
	elementName, attributeName, value string) (string, bool) {
	url := stripHTMLSpaces(value)
	// When resolving against an HTTP(S) page, browsers treat backslashes as
	// slashes.  Each of these pairs introduces an authority: //, /\, \/, \\.
	if len(url) >= 2 && isURLSlash(runeAt(url, 0)) && isURLSlash(runeAt(url, 1)) &&
		!p.allowProtocolRelativeURLs() {
		return "", false
	}
protocolLoop:
	for i := 0; i < len(url); i++ {
		switch runeAt(url, i) {
		case '/', '#', '?': // No protocol.
			break protocolLoop
		case ':':
			protocol := toLowerCase(url[:i])
			if _, ok := p.protocols[protocol]; !ok {
				return "", false
			}
			break protocolLoop
		}
	}
	return normalizeURI(url), true
}

// isURLSlash reports whether ch is a slash or a backslash.
func isURLSlash(ch rune) bool { return ch == '/' || ch == '\\' }

// allowProtocolRelativeURLs reports whether both http and https are allowed.
func (p *FilterUrlByProtocolAttributePolicy) allowProtocolRelativeURLs() bool {
	_, hasHTTP := p.protocols["http"]
	_, hasHTTPS := p.protocols["https"]
	return hasHTTP && hasHTTPS
}

// policyEquals reports whether two policies allow the same protocols.
func (p *FilterUrlByProtocolAttributePolicy) policyEquals(
	other AttributePolicy) bool {
	o, ok := other.(*FilterUrlByProtocolAttributePolicy)
	if !ok {
		return false
	}
	return stringSetsEqual(p.protocols, o.protocols)
}

// normalizeURI percent encodes anything that looks like a colon, or a
// parenthesis.
func normalizeURI(s string) string {
	n := len(s)
	colonsIrrelevant := false
	for i := 0; i < n; i++ {
		ch := runeAt(s, i)
		switch ch {
		case '/', '#', '?', ':':
			colonsIrrelevant = true
		case '(', ')', '{', '}':
			return normalizeURIFrom(s, i, colonsIrrelevant)
		case '\u0589', '\u05c3', '\u2236', '：':
			if !colonsIrrelevant {
				return normalizeURIFrom(s, i, false)
			}
		default:
			if ch <= 0x20 {
				return normalizeURIFrom(s, i, false)
			}
		}
	}
	return s
}

// controlReplacements holds the replacements for control characters.
var controlReplacements = []string{
	"", "%01", "%02", "%03", "%04", "%05", "%06", "%07",
	"%08", "%09", "%0a", "%0b", "%0c", "%0d", "%0e", "%0f",
	"%10", "%11", "%12", "%13", "%14", "%15", "%16", "%17",
	"%18", "%19", "%1a", "%1b", "%1c", "%1d", "%1e", "%1f",
	"%20",
}

// normalizeURIFrom percent encodes from start onwards.
func normalizeURIFrom(s string, start int, colonsIrrelevant bool) string {
	n := len(s)
	var sb []byte
	pos := 0
	for i := start; i < n; i++ {
		ch := runeAt(s, i)
		repl := ""
		switch ch {
		case '(':
			repl = "%28"
		case ')':
			repl = "%29"
		case '{':
			repl = "%7b"
		case '}':
			repl = "%7d"
		default:
			if ch >= 0x100 && !colonsIrrelevant {
				// Other colon like characters.
				switch ch {
				case '\u0589':
					repl = "%d6%89"
				case '\u05c3':
					repl = "%d7%83"
				case '\u2236':
					repl = "%e2%88%b6"
				case '：':
					repl = "%ef%bc%9a"
				}
			} else if ch <= 0x20 {
				repl = controlReplacements[ch]
			}
		}
		if repl != "" {
			sb = append(sb, s[pos:i]...)
			sb = append(sb, repl...)
			pos = i + 1
		}
	}
	return string(append(sb, s[pos:]...))
}

// stringSetsEqual reports whether two sets hold the same elements.
func stringSetsEqual(a, b map[string]struct{}) bool {
	if len(a) != len(b) {
		return false
	}
	for e := range a {
		if _, ok := b[e]; !ok {
			return false
		}
	}
	return true
}

// standardURLProtocols are the protocols the standard URL policy allows.
var standardURLProtocols = cssSetOf("http", "https", "mailto")

// standardURLAttributePolicy is a URL checker optimized to avoid object
// allocation for the common case: http, https, mailto.
type standardURLAttributePolicy struct{}

// StandardURLAttributePolicy is the policy for the protocols
// http, https and mailto.
var StandardURLAttributePolicy AttributePolicy = standardURLAttributePolicy{}

// Apply allows http, https, mailto and protocol-relative URLs.
func (standardURLAttributePolicy) Apply(
	elementName, attributeName, value string) (string, bool) {
	url := stripHTMLSpaces(value)
protocolLoop:
	for i := 0; i < len(url); i++ {
		switch runeAt(url, i) {
		case '/', '#', '?': // No protocol.
			break protocolLoop
		case ':':
			switch i {
			case 4:
				if !regionMatchesIgnoreCase("http", 0, url, 0, 4) {
					return "", false
				}
			case 5:
				if !regionMatchesIgnoreCase("https", 0, url, 0, 5) {
					return "", false
				}
			case 6:
				if !regionMatchesIgnoreCase("mailto", 0, url, 0, 6) {
					return "", false
				}
			default:
				return "", false
			}
			break protocolLoop
		}
	}
	return normalizeURI(url), true
}

// urlProtocolGuard is the guard HtmlPolicyBuilder puts on every URL attribute
// it allows, which lets a value through only if it names no protocol or names
// one the builder allowed via AllowUrlProtocols.
//
// A builder that allowed no protocol installs urlProtocolGuardNone, which
// rejects every URL that names a protocol.  That is a default, not an
// allowlist, and the difference shows when two factories are combined by
// PolicyFactory.And: the default yields to the other factory's allowlist,
// whereas two allowlists intersect, as policies on the same attribute always
// do.  So a factory that never mentioned protocols leaves the links of one
// that did alone, while two factories that each allowed some protocols
// together allow only those both allowed.  The default yields only to another
// guard.  It never yields to a policy an author attached with Matching, so a
// builder that allowed no protocol rejects every absolute URL on its own,
// however its author-supplied policies are written.
//
// AllowOnlyRelativeUrls installs urlProtocolGuardRelativeOnly, whose explicit
// empty allowlist does not yield.  Two nonempty allowlists with nothing in
// common also join to an explicit empty allowlist.  On its own either behaves
// like the default, but neither is one, so the same factories combined in any
// grouping allow the same URLs.
type urlProtocolGuard struct {
	// allowlist holds the protocols allowed, or nil for the default guard.
	allowlist map[string]struct{}
	delegate  AttributePolicy
}

// urlProtocolGuardNone is the guard for a builder that allowed no protocol.
var urlProtocolGuardNone = &urlProtocolGuard{
	delegate: NewFilterUrlByProtocolAttributePolicy(nil),
}

// urlProtocolGuardRelativeOnly is the explicit empty allowlist for a
// relative-only builder.
var urlProtocolGuardRelativeOnly = &urlProtocolGuard{
	allowlist: cssSetOf(),
	delegate:  NewFilterUrlByProtocolAttributePolicy(nil),
}

// urlProtocolGuardForProtocols returns the guard that enforces the given
// allowlist, or the default guard if it is empty.
func urlProtocolGuardForProtocols(protocols map[string]struct{}) *urlProtocolGuard {
	if len(protocols) == 0 {
		return urlProtocolGuardNone
	}
	guard := &urlProtocolGuard{}
	guard.allowlist = copyStringSet(protocols)
	// The standard set has a checker that allocates nothing per URL.
	if stringSetsEqual(guard.allowlist, standardURLProtocols) {
		guard.delegate = StandardURLAttributePolicy
	} else {
		guard.delegate = NewFilterUrlByProtocolAttributePolicy(
			setToSlice(protocols))
	}
	return guard
}

// newURLProtocolGuard builds a guard for the given allowlist, which may be nil
// for the default guard.
func newURLProtocolGuard(allowlist map[string]struct{}) *urlProtocolGuard {
	if allowlist == nil {
		return &urlProtocolGuard{
			delegate: NewFilterUrlByProtocolAttributePolicy(nil),
		}
	}
	guard := &urlProtocolGuard{allowlist: copyStringSet(allowlist)}
	if stringSetsEqual(guard.allowlist, standardURLProtocols) {
		guard.delegate = StandardURLAttributePolicy
	} else {
		guard.delegate = NewFilterUrlByProtocolAttributePolicy(
			setToSlice(guard.allowlist))
	}
	return guard
}

// Apply lets a URL through only if it names an allowed protocol.
func (g *urlProtocolGuard) Apply(
	elementName, attributeName, value string) (string, bool) {
	return g.delegate.Apply(elementName, attributeName, value)
}

// policyEquals reports whether two guards have the same allowlist, treating
// two default guards as equal.
func (g *urlProtocolGuard) policyEquals(other AttributePolicy) bool {
	o, ok := other.(*urlProtocolGuard)
	if !ok {
		return false
	}
	if g.allowlist == nil || o.allowlist == nil {
		return g.allowlist == nil && o.allowlist == nil
	}
	return stringSetsEqual(g.allowlist, o.allowlist)
}

// joinStrategy returns the strategy that joins protocol guards.
func (g *urlProtocolGuard) joinStrategy() attrJoinStrategy {
	return urlProtocolGuardJoinStrategy{}
}

// urlProtocolGuardJoinStrategy intersects the allowlists being joined; the
// default guard yields.
type urlProtocolGuardJoinStrategy struct{}

// join intersects the allowlists of the guards being joined.
func (urlProtocolGuardJoinStrategy) join(
	toJoin []AttributePolicy) AttributePolicy {
	var allowed map[string]struct{}
	for _, p := range toJoin {
		guard := p.(*urlProtocolGuard)
		if guard.allowlist == nil {
			continue
		}
		if allowed == nil {
			allowed = copyStringSet(guard.allowlist)
		} else {
			for protocol := range allowed {
				if _, ok := guard.allowlist[protocol]; !ok {
					delete(allowed, protocol)
				}
			}
		}
	}
	if allowed == nil {
		return urlProtocolGuardNone
	}
	return newURLProtocolGuard(allowed)
}

// key identifies this strategy.
func (urlProtocolGuardJoinStrategy) key() int { return 1 }

// copyStringSet returns a copy of a set of strings.
func copyStringSet(s map[string]struct{}) map[string]struct{} {
	out := make(map[string]struct{}, len(s))
	for e := range s {
		out[e] = struct{}{}
	}
	return out
}

// setToSlice returns the elements of a set, in no particular order.
func setToSlice(s map[string]struct{}) []string {
	out := make([]string, 0, len(s))
	for e := range s {
		out = append(out, e)
	}
	return out
}

// SrcsetAttributePolicy applies a URL policy to all URLs in a srcset attribute
// value.
//
// https://html.spec.whatwg.org/multipage/images.html#srcset-attributes
// explains srcset for images and other media content.
//
// There is a pending draft to use it on <script> to allow loading scripts
// compatible with different versions of JS.
//
// The general form of srcset is
//
//	srcset ::== space* srcplus ([,] space* srcplus)*
//	# Additionally, the URL may not start or end with a comma
//	srcplus ::== URL (space+ metadata)?
//	metadata ::== FLOAT [a-z]?
//
// This policy applies the given attribute policy to URLs and emits metadata as
// given, but normalizing spaces.
type SrcsetAttributePolicy struct {
	srcPolicy AttributePolicy
}

// NewSrcsetAttributePolicy returns a policy that applies srcPolicy to each URL
// in a srcset value.
func NewSrcsetAttributePolicy(srcPolicy AttributePolicy) *SrcsetAttributePolicy {
	return &SrcsetAttributePolicy{srcPolicy: srcPolicy}
}

// Apply applies the URL policy to each URL in the value.
func (p *SrcsetAttributePolicy) Apply(
	elementName, attributeName, value string) (string, bool) {
	var sb []byte
	i, n := 0, len(value)
	// Skip spaces.
	for i < n && isHTMLSpace(runeAt(value, i)) {
		i++
	}
	for i < n {
		// Find URL end.
		urlStart := i
		for i < n && !isHTMLSpace(runeAt(value, i)) {
			i++
		}
		urlEnd := i
		// Find metadata end.
		for i < n && isHTMLSpace(runeAt(value, i)) {
			i++
		}
		metadataStart := i
		if urlEnd < i { // Space required before metadata.
			floatEnd := skipValidFloatingPointNumber(value, i)
			if floatEnd >= 0 {
				i = floatEnd
				if i < n {
					// Skip over width specifier 'w', or pixel density specifier
					// 'x'.  We make this optional to support the <script
					// srcset> proposal.
					ch := runeAt(value, i) | 32
					if 'a' <= ch && ch <= 'z' {
						i++
					}
				}
			}
		}
		metadataEnd := i
		if urlStart < urlEnd {
			if runeAt(value, urlStart) == ',' || runeAt(value, urlEnd-1) == ',' {
				// These introduce lexical ambiguity and are called out in the
				// spec.
				return "", false
			}
			okURL, ok := p.srcPolicy.Apply(elementName, "src", value[urlStart:urlEnd])
			if ok && okURL != "" {
				if len(sb) != 0 {
					sb = append(sb, " , "...)
				}
				sb = append(sb, replaceAll(okURL, ",", "%2c")...)
				if metadataStart < metadataEnd {
					sb = append(sb, ' ')
					sb = append(sb, value[metadataStart:metadataEnd]...)
				}
			}
		}
		// Skip space before comma
		for i < n && isHTMLSpace(runeAt(value, i)) {
			i++
		}
		if i == n || runeAt(value, i) != ',' {
			break
		}
		i++
		for i < n && isHTMLSpace(runeAt(value, i)) {
			i++
		}
	}
	if i < n || len(sb) == 0 { // Unexpected trailing content, or no URLs found.
		return "", false
	}
	return string(sb), true
}

// replaceAll returns s with every occurrence of old replaced by repl.
func replaceAll(s, old, repl string) string {
	out := s
	for {
		idx := indexOf(out, old)
		if idx < 0 {
			return out
		}
		out = out[:idx] + repl + out[idx+len(old):]
	}
}

// indexOf returns the byte offset of the first occurrence of substr in s, or -1.
func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// policyEquals reports whether two srcset policies apply the same URL policy.
func (p *SrcsetAttributePolicy) policyEquals(other AttributePolicy) bool {
	o, ok := other.(*SrcsetAttributePolicy)
	if !ok {
		return false
	}
	return attrPolicyEquals(p.srcPolicy, o.srcPolicy)
}

// joinStrategy returns the strategy that joins srcset policies.
func (p *SrcsetAttributePolicy) joinStrategy() attrJoinStrategy {
	return srcsetJoinStrategy{}
}

// srcsetJoinStrategy joins srcset policies by joining the policies they apply
// to each URL, so that the URL protocol guards inside them meet and join as
// they do on src: a builder that allowed no protocol yields to one that did,
// and two allowlists intersect.
type srcsetJoinStrategy struct{}

// join joins the URL policies of the policies being joined.
func (srcsetJoinStrategy) join(toJoin []AttributePolicy) AttributePolicy {
	srcPolicies := make([]AttributePolicy, 0, len(toJoin))
	for _, p := range toJoin {
		srcPolicies = append(srcPolicies, p.(*SrcsetAttributePolicy).srcPolicy)
	}
	return &SrcsetAttributePolicy{srcPolicy: JoinAttributePolicies(srcPolicies...)}
}

// key identifies this strategy.
func (srcsetJoinStrategy) key() int { return 2 }
