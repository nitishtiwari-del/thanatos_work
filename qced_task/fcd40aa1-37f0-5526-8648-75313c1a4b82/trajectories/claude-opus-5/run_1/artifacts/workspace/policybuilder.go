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

import (
	"errors"
	"regexp"
	"strings"
)

// DefaultSkipIfEmpty holds the elements that are dropped when a policy allows
// them but they have no attributes, since they then add nothing to the
// output.
var DefaultSkipIfEmpty = []string{"a", "font", "img", "input", "span"}

// DefaultRelsOnTargettedLinks holds the rel values that a link with a target
// gets, so that the window it opens cannot reach back into this one.
var DefaultRelsOnTargettedLinks = []string{"noopener", "noreferrer"}

// defaultRelsOnTargettedLinksStr is those values as one attribute value.
var defaultRelsOnTargettedLinksStr = strings.Join(DefaultRelsOnTargettedLinks, " ")

// defaultSkipTagMapIfEmptyAttr maps the elements that are skipped when empty
// by default to the skip type that says so.
var defaultSkipTagMapIfEmptyAttr = func() map[string]HTMLTagSkipType {
	skip := make(map[string]HTMLTagSkipType, len(DefaultSkipIfEmpty))
	for _, elementName := range DefaultSkipIfEmpty {
		skip[elementName] = SkipTagByDefault
	}
	return skip
}()

// PolicyBuilder builds a PolicyFactory by allowing elements, attributes and
// URL protocols one at a time.  Its methods return the builder, so that calls
// chain, and the first error any of them finds is returned by ToFactory.
//
// A builder is not safe for concurrent use, but the factory it builds is.
type PolicyBuilder struct {
	elPolicies         map[string]ElementPolicy
	elPolicyNames      []string
	attrPolicies       map[string]map[string]AttributePolicy
	globalAttrPolicies map[string]AttributePolicy
	allowedProtocols   map[string]bool
	// onlyRelativeUrls says whether URL values must stay relative when
	// factories are combined.
	onlyRelativeUrls bool
	skipIssueTagMap  map[string]HTMLTagSkipType
	textContainers   map[string]bool
	postprocessor    StreamEventProcessor
	preprocessor     StreamEventProcessor
	// stylingPolicySchema is the CSS schema the style attribute is vetted
	// against, or nil where styling is not allowed.
	stylingPolicySchema *CSSSchema
	// stylingPolicySchemaIsImplicit says whether the schema came from
	// allowing the style attribute rather than from a call to AllowStyling.
	stylingPolicySchemaIsImplicit bool
	styleURLPolicy                AttributePolicy
	extraRelsForLinks             map[string]bool
	extraRelsForLinksOrder        []string
	skipRelsForLinks              map[string]bool
	err                           error
}

// NewPolicyBuilder returns a builder that allows nothing.
func NewPolicyBuilder() *PolicyBuilder {
	skipIssueTagMap := make(map[string]HTMLTagSkipType, len(defaultSkipTagMapIfEmptyAttr))
	for name, skip := range defaultSkipTagMapIfEmptyAttr {
		skipIssueTagMap[name] = skip
	}
	return &PolicyBuilder{
		elPolicies:         map[string]ElementPolicy{},
		attrPolicies:       map[string]map[string]AttributePolicy{},
		globalAttrPolicies: map[string]AttributePolicy{},
		allowedProtocols:   map[string]bool{},
		skipIssueTagMap:    skipIssueTagMap,
		textContainers:     map[string]bool{},
		postprocessor:      IdentityProcessor,
		preprocessor:       IdentityProcessor,
		styleURLPolicy:     RejectAllAttributePolicy,
	}
}

// fail records the first error the builder found.
func (b *PolicyBuilder) fail(err error) *PolicyBuilder {
	if b.err == nil {
		b.err = err
	}
	return b
}

// Err returns the first error the builder found, if any.
func (b *PolicyBuilder) Err() error { return b.err }

// AllowElements allows the named elements through unchanged.
func (b *PolicyBuilder) AllowElements(elementNames ...string) *PolicyBuilder {
	return b.AllowElementsWithPolicy(IdentityElementPolicy, elementNames...)
}

// DisallowElements disallows the named elements, which takes precedence over
// any policy that allowed them.
func (b *PolicyBuilder) DisallowElements(elementNames ...string) *PolicyBuilder {
	return b.AllowElementsWithPolicy(RejectAllElementPolicy, elementNames...)
}

// AllowElementsWithPolicy allows the named elements, as the policy adjusts
// them.
func (b *PolicyBuilder) AllowElementsWithPolicy(policy ElementPolicy, elementNames ...string) *PolicyBuilder {
	metadata := htmlElementTables()
	for _, elementName := range elementNames {
		elementName = canonicalElementName(elementName)
		newPolicy := joinElementPolicies(b.elPolicies[elementName], policy)
		if _, ok := b.elPolicies[elementName]; !ok {
			b.elPolicyNames = append(b.elPolicyNames, elementName)
		}
		b.elPolicies[elementName] = newPolicy
		if !policiesEqual(newPolicy, RejectAllElementPolicy) {
			if _, ok := b.textContainers[elementName]; !ok {
				if metadata.canContainPlainText(metadata.indexForName(elementName)) {
					b.textContainers[elementName] = true
				}
			}
		}
	}
	return b
}

// AllowCommonInlineFormattingElements allows the elements that mark up prose
// without changing its structure.
func (b *PolicyBuilder) AllowCommonInlineFormattingElements() *PolicyBuilder {
	return b.AllowElements(
		"b", "i", "font", "s", "u", "o", "sup", "sub", "ins", "del", "strong",
		"strike", "tt", "code", "big", "small", "br", "span", "em")
}

// AllowCommonBlockElements allows the elements that structure prose.
func (b *PolicyBuilder) AllowCommonBlockElements() *PolicyBuilder {
	return b.AllowElements(
		"p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "ul", "ol", "li",
		"blockquote")
}

// AllowTextIn allows text in the named elements.
func (b *PolicyBuilder) AllowTextIn(elementNames ...string) *PolicyBuilder {
	for _, elementName := range elementNames {
		b.textContainers[canonicalElementName(elementName)] = true
	}
	return b
}

// DisallowTextIn drops the text content of the named elements.
func (b *PolicyBuilder) DisallowTextIn(elementNames ...string) *PolicyBuilder {
	for _, elementName := range elementNames {
		b.textContainers[canonicalElementName(elementName)] = false
	}
	return b
}

// AllowWithoutAttributes keeps the named elements even when they have no
// attributes.
func (b *PolicyBuilder) AllowWithoutAttributes(elementNames ...string) *PolicyBuilder {
	for _, elementName := range elementNames {
		b.skipIssueTagMap[canonicalElementName(elementName)] = DoNotSkipTag
	}
	return b
}

// DisallowWithoutAttributes drops the named elements when they have no
// attributes.
func (b *PolicyBuilder) DisallowWithoutAttributes(elementNames ...string) *PolicyBuilder {
	for _, elementName := range elementNames {
		b.skipIssueTagMap[canonicalElementName(elementName)] = SkipTag
	}
	return b
}

// AllowAttributes starts allowing the named attributes.  The returned builder
// decides which values are allowed and on which elements.
func (b *PolicyBuilder) AllowAttributes(attributeNames ...string) *AttributeBuilder {
	names := make([]string, 0, len(attributeNames))
	for _, attributeName := range attributeNames {
		names = append(names, canonicalAttributeName(attributeName))
	}
	return &AttributeBuilder{builder: b, attributeNames: names, policy: IdentityAttributePolicy}
}

// DisallowAttributes starts disallowing the named attributes.
func (b *PolicyBuilder) DisallowAttributes(attributeNames ...string) *AttributeBuilder {
	return b.AllowAttributes(attributeNames...).Matching(RejectAllAttributePolicy)
}

func (b *PolicyBuilder) allowAttributesGlobally(policy AttributePolicy, attributeNames []string) *PolicyBuilder {
	for _, attributeName := range attributeNames {
		oldPolicy := b.globalAttrPolicies[attributeName]
		b.globalAttrPolicies[attributeName] = joinAttributePolicies(oldPolicy, policy)
	}
	return b
}

func (b *PolicyBuilder) allowAttributesOnElements(
	policy AttributePolicy, attributeNames, elementNames []string,
) *PolicyBuilder {
	for _, elementName := range elementNames {
		policies := b.attrPolicies[elementName]
		if policies == nil {
			policies = map[string]AttributePolicy{}
			b.attrPolicies[elementName] = policies
		}
		for _, attributeName := range attributeNames {
			oldPolicy := policies[attributeName]
			policies[attributeName] = joinAttributePolicies(oldPolicy, policy)
		}
	}
	return b
}

// RequireRelNofollowOnLinks adds rel=nofollow to the links the policy allows.
func (b *PolicyBuilder) RequireRelNofollowOnLinks() *PolicyBuilder {
	return b.RequireRelsOnLinks("nofollow")
}

// RequireRelsOnLinks adds the given rel values to the links the policy
// allows.
func (b *PolicyBuilder) RequireRelsOnLinks(linkValues ...string) *PolicyBuilder {
	if b.extraRelsForLinks == nil {
		b.extraRelsForLinks = map[string]bool{}
	}
	for _, linkValue := range linkValues {
		linkValue = canonicalKeywordAttributeValue(linkValue)
		if containsHtmlSpace(linkValue) {
			return b.fail(errors.New(`spaces in input.  use f("foo", "bar") not f("foo bar")`))
		}
		if !b.extraRelsForLinks[linkValue] {
			b.extraRelsForLinks[linkValue] = true
			b.extraRelsForLinksOrder = append(b.extraRelsForLinksOrder, linkValue)
		}
	}
	for linkValue := range b.extraRelsForLinks {
		delete(b.skipRelsForLinks, linkValue)
	}
	return b
}

// SkipRelsOnLinks keeps the given rel values off the links the policy allows,
// even where they would otherwise be added.
func (b *PolicyBuilder) SkipRelsOnLinks(linkValues ...string) *PolicyBuilder {
	if b.skipRelsForLinks == nil {
		b.skipRelsForLinks = map[string]bool{}
	}
	for _, linkValue := range linkValues {
		linkValue = canonicalKeywordAttributeValue(linkValue)
		if containsHtmlSpace(linkValue) {
			return b.fail(errors.New(`spaces in input.  use f("foo", "bar") not f("foo bar")`))
		}
		b.skipRelsForLinks[linkValue] = true
	}
	for linkValue := range b.skipRelsForLinks {
		if b.extraRelsForLinks[linkValue] {
			delete(b.extraRelsForLinks, linkValue)
			kept := b.extraRelsForLinksOrder[:0]
			for _, value := range b.extraRelsForLinksOrder {
				if b.extraRelsForLinks[value] {
					kept = append(kept, value)
				}
			}
			b.extraRelsForLinksOrder = kept
		}
	}
	return b
}

// AllowURLProtocols allows URL attributes to name the given protocols.
func (b *PolicyBuilder) AllowURLProtocols(protocols ...string) *PolicyBuilder {
	for _, protocol := range protocols {
		b.allowedProtocols[lowerCase(protocol)] = true
	}
	return b
}

// AllowOnlyRelativeURLs allows no protocol at all, and keeps allowing none
// when the factory is combined with another.
func (b *PolicyBuilder) AllowOnlyRelativeURLs() *PolicyBuilder {
	b.onlyRelativeUrls = true
	return b
}

// DisallowURLProtocols stops allowing the given protocols.
func (b *PolicyBuilder) DisallowURLProtocols(protocols ...string) *PolicyBuilder {
	for _, protocol := range protocols {
		delete(b.allowedProtocols, lowerCase(protocol))
	}
	return b
}

// AllowStandardURLProtocols allows the http, https and mailto protocols.
func (b *PolicyBuilder) AllowStandardURLProtocols() *PolicyBuilder {
	return b.AllowURLProtocols("http", "https", "mailto")
}

// AllowStyling allows the style attribute, with the declarations the default
// CSS schema allows.
func (b *PolicyBuilder) AllowStyling() *PolicyBuilder {
	return b.AllowStylingWithSchema(DefaultCSSSchema)
}

// AllowStylingWithSchema allows the style attribute, with the declarations
// the given schema allows.
func (b *PolicyBuilder) AllowStylingWithSchema(allowlist *CSSSchema) *PolicyBuilder {
	if b.stylingPolicySchema == nil || b.stylingPolicySchemaIsImplicit {
		b.stylingPolicySchema = allowlist
	} else {
		union, err := CSSSchemaUnion(b.stylingPolicySchema, allowlist)
		if err != nil {
			return b.fail(err)
		}
		b.stylingPolicySchema = union
	}
	b.stylingPolicySchemaIsImplicit = false
	return b.allowAttributesGlobally(IdentityAttributePolicy, []string{"style"})
}

// AllowURLsInStyles vets the URLs in style attribute values with the given
// policy instead of dropping them.
func (b *PolicyBuilder) AllowURLsInStyles(newStyleURLPolicy AttributePolicy) *PolicyBuilder {
	b.styleURLPolicy = newStyleURLPolicy
	return b
}

// WithPreprocessor adds a processor that sees the events of the document
// before the policy does.
func (b *PolicyBuilder) WithPreprocessor(pp StreamEventProcessor) *PolicyBuilder {
	b.preprocessor = composeProcessors(b.preprocessor, pp)
	return b
}

// WithPostprocessor adds a processor that sees the events the policy allows
// before they reach the output.
func (b *PolicyBuilder) WithPostprocessor(pp StreamEventProcessor) *PolicyBuilder {
	b.postprocessor = composeProcessors(b.postprocessor, pp)
	return b
}

// Build returns a policy that writes the events it allows to out.
func (b *PolicyBuilder) Build(out StreamEventReceiver) (Policy, error) {
	factory, err := b.ToFactory()
	if err != nil {
		return nil, err
	}
	return factory.Apply(out), nil
}

// BuildWithListener returns a policy that writes the events it allows to out
// and reports what it drops to listener.
func (b *PolicyBuilder) BuildWithListener(
	out StreamEventReceiver, listener ChangeListener, context any,
) (Policy, error) {
	factory, err := b.ToFactory()
	if err != nil {
		return nil, err
	}
	return factory.ApplyWithListener(out, listener, context), nil
}

// ToFactory returns a factory for the policy the builder describes, or the
// first error the builder found.
func (b *PolicyBuilder) ToFactory() (*PolicyFactory, error) {
	if b.err != nil {
		return nil, b.err
	}
	textContainerSet := map[string]bool{}
	disallowedTextContainerSet := map[string]bool{}
	for elementName, allowed := range b.textContainers {
		if allowed {
			textContainerSet[elementName] = true
		} else {
			disallowedTextContainerSet[elementName] = true
		}
	}
	globalAttrPolicies, compiledPolicies, err := b.compilePolicies()
	if err != nil {
		return nil, err
	}
	return &PolicyFactory{
		policies:                 compiledPolicies,
		textContainers:           textContainerSet,
		disallowedTextContainers: disallowedTextContainerSet,
		globalAttrPolicies:       globalAttrPolicies,
		preprocessor:             b.preprocessor,
		postprocessor:            b.postprocessor,
	}, nil
}

// attributeGuard returns the policy that guards the named attribute, given
// the URL policy, the style URL policy and the CSS schema, or nil where the
// attribute needs no guard.
func attributeGuard(
	attributeName string, urlAttributePolicy, styleURLPolicy AttributePolicy, cssSchema *CSSSchema,
) AttributePolicy {
	switch attributeName {
	case "style":
		if cssSchema == nil {
			return nil
		}
		return &stylingPolicy{
			cssSchema: cssSchema,
			urlRewriter: &urlPolicyRewriter{
				policy: joinAttributePolicies(styleURLPolicy, urlAttributePolicy),
			},
		}
	case "srcset":
		return &srcsetAttributePolicy{srcPolicy: urlAttributePolicy}
	default:
		return urlAttributePolicy
	}
}

// guardedAttributeNames holds the attributes whose values the builder vets
// however an author's own policies are written: the URL attributes, the style
// attribute and srcset.
var guardedAttributeNames = []string{
	"action", "archive", "background", "cite", "classid", "codebase", "data",
	"dsync", "formaction", "href", "icon", "longdesc", "manifest", "poster",
	"profile", "src", "usemap", "style", "srcset",
}

// compilePolicies returns the global attribute policies and the per-element
// policies the builder describes.
func (b *PolicyBuilder) compilePolicies() (
	map[string]AttributePolicy, map[string]*elementAndAttributePolicies, error,
) {
	elPolicies := make(map[string]ElementPolicy, len(b.elPolicies))
	for name, policy := range b.elPolicies {
		elPolicies[name] = policy
	}
	attrPolicies := make(map[string]map[string]AttributePolicy, len(b.attrPolicies))
	for elementName, policies := range b.attrPolicies {
		copied := make(map[string]AttributePolicy, len(policies))
		for attributeName, policy := range policies {
			copied[attributeName] = policy
		}
		attrPolicies[elementName] = copied
	}
	globalAttrPolicies := make(map[string]AttributePolicy, len(b.globalAttrPolicies))
	for attributeName, policy := range b.globalAttrPolicies {
		globalAttrPolicies[attributeName] = policy
	}

	if linkPolicy, ok := elPolicies["a"]; ok {
		relsOnLinksPolicy := newRelsOnLinksPolicy(
			b.extraRelsForLinksOrder, b.extraRelsForLinks, b.skipRelsForLinks)
		elPolicies["a"] = joinElementPolicies(linkPolicy, relsOnLinksPolicy)
	}

	var urlAttributePolicy AttributePolicy
	if b.onlyRelativeUrls {
		urlAttributePolicy = urlProtocolGuardRelativeOnly
	} else {
		urlAttributePolicy = urlProtocolGuardForProtocols(b.allowedProtocols)
	}
	toGuard := map[string]bool{}
	for _, attributeName := range guardedAttributeNames {
		toGuard[attributeName] = true
	}
	for _, attributeName := range guardedAttributeNames {
		if _, ok := globalAttrPolicies[attributeName]; ok {
			delete(toGuard, attributeName)
			guard := attributeGuard(attributeName, urlAttributePolicy, b.styleURLPolicy, b.stylingPolicySchema)
			globalAttrPolicies[attributeName] = joinAttributePolicies(guard, globalAttrPolicies[attributeName])
		}
	}
	for _, policies := range attrPolicies {
		for _, attributeName := range guardedAttributeNames {
			if !toGuard[attributeName] {
				continue
			}
			if _, ok := policies[attributeName]; ok {
				guard := attributeGuard(attributeName, urlAttributePolicy, b.styleURLPolicy, b.stylingPolicySchema)
				policies[attributeName] = joinAttributePolicies(guard, policies[attributeName])
			}
		}
	}

	policies := map[string]*elementAndAttributePolicies{}
	for elementName, elPolicy := range elPolicies {
		if policiesEqual(elPolicy, RejectAllElementPolicy) {
			continue
		}
		elAttrPolicies := attrPolicies[elementName]
		attrs := map[string]AttributePolicy{}
		for attributeName, policy := range elAttrPolicies {
			if _, ok := globalAttrPolicies[attributeName]; ok {
				continue
			}
			if !policiesEqual(policy, RejectAllAttributePolicy) {
				attrs[attributeName] = policy
			}
		}
		for attributeName, globalPolicy := range globalAttrPolicies {
			policy := joinAttributePolicies(elAttrPolicies[attributeName], globalPolicy)
			if !policiesEqual(policy, RejectAllAttributePolicy) {
				attrs[attributeName] = policy
			}
		}
		policies[elementName] = &elementAndAttributePolicies{
			elementName:     elementName,
			elPolicy:        elPolicy,
			attrPolicies:    attrs,
			htmlTagSkipType: b.htmlTagSkipType(elementName),
		}
	}
	return globalAttrPolicies, policies, nil
}

// htmlTagSkipType says whether the element is dropped when it has no
// attributes.
func (b *PolicyBuilder) htmlTagSkipType(elementName string) HTMLTagSkipType {
	if skipType, ok := b.skipIssueTagMap[elementName]; ok {
		return skipType
	}
	if _, ok := defaultSkipTagMapIfEmptyAttr[elementName]; ok {
		return SkipTagByDefault
	}
	return DoNotSkipTagByDefault
}

// AttributeBuilder decides which values of some attributes are allowed and on
// which elements.
type AttributeBuilder struct {
	builder        *PolicyBuilder
	attributeNames []string
	policy         AttributePolicy
}

// Matching narrows the values allowed to those the given policy allows.
func (ab *AttributeBuilder) Matching(attrPolicy AttributePolicy) *AttributeBuilder {
	ab.policy = joinAttributePolicies(ab.policy, attrPolicy)
	return ab
}

// MatchingPattern allows only the values that the pattern matches as a
// whole, as java.util.regex.Matcher.matches does.
func (ab *AttributeBuilder) MatchingPattern(pattern *regexp.Regexp) *AttributeBuilder {
	anchored := regexp.MustCompile(`\A(?:` + pattern.String() + `)\z`)
	return ab.Matching(NewAttributePolicy(
		func(elementName, attributeName, value string) (string, bool) {
			if anchored.MatchString(value) {
				return value, true
			}
			return "", false
		}))
}

// MatchingFilter allows only the values the filter accepts.
func (ab *AttributeBuilder) MatchingFilter(filter func(value string) bool) *AttributeBuilder {
	return ab.Matching(NewAttributePolicy(
		func(elementName, attributeName, value string) (string, bool) {
			if filter(value) {
				return value, true
			}
			return "", false
		}))
}

// MatchingValues allows only the given values.  With ignoreCase the value is
// lower-cased before it is compared, and the lower-cased value reaches the
// output.
func (ab *AttributeBuilder) MatchingValues(ignoreCase bool, allowedValues ...string) *AttributeBuilder {
	allowed := newStringSet(allowedValues...)
	return ab.Matching(NewAttributePolicy(
		func(elementName, attributeName, uncanonValue string) (string, bool) {
			value := uncanonValue
			if ignoreCase {
				value = lowerCase(uncanonValue)
			}
			if allowed[value] {
				return value, true
			}
			return "", false
		}))
}

// Globally allows the attributes on every element the policy allows.
func (ab *AttributeBuilder) Globally() *PolicyBuilder {
	for _, attributeName := range ab.attributeNames {
		if attributeName == "style" {
			if ab.builder.stylingPolicySchema == nil {
				ab.builder.AllowStyling()
				ab.builder.stylingPolicySchemaIsImplicit = true
			}
			break
		}
	}
	return ab.builder.allowAttributesGlobally(ab.policy, ab.attributeNames)
}

// OnElements allows the attributes on the named elements.
func (ab *AttributeBuilder) OnElements(elementNames ...string) *PolicyBuilder {
	names := make([]string, 0, len(elementNames))
	for _, elementName := range elementNames {
		names = append(names, canonicalElementName(elementName))
	}
	return ab.builder.allowAttributesOnElements(ab.policy, ab.attributeNames, names)
}

// relsOnLinksPolicy adds and removes the rel values of the links a policy
// allows.
type relsOnLinksPolicy struct {
	// extraOrder holds the rel values to add, in the order they were asked
	// for.
	extraOrder []string
	extra      map[string]bool
	skip       map[string]bool
	// whenTargetPresent holds the default rel values that a link with a
	// target still gets.
	whenTargetPresent []string
}

// newRelsOnLinksPolicy returns the policy that adds the extra rel values and
// leaves out the skipped ones.
func newRelsOnLinksPolicy(extraOrder []string, extra, skip map[string]bool) ElementPolicy {
	policy := &relsOnLinksPolicy{
		extraOrder: append([]string(nil), extraOrder...),
		extra:      copyStringSet(extra),
		skip:       copyStringSet(skip),
	}
	for _, value := range DefaultRelsOnTargettedLinks {
		if !extra[value] && !skip[value] {
			policy.whenTargetPresent = append(policy.whenTargetPresent, value)
		}
	}
	return policy
}

// indexOfAttributeValue returns the index of the value of the named
// attribute, or -1.
func indexOfAttributeValue(canonAttrName string, attrs []string) int {
	for i := 0; i+1 < len(attrs); i += 2 {
		if attrs[i] == canonAttrName {
			return i + 1
		}
	}
	return -1
}

// ApplyElement adds the rel values the policy requires to a link.
func (p *relsOnLinksPolicy) ApplyElement(elementName string, attrs []string) (string, []string, bool) {
	if indexOfAttributeValue("href", attrs) >= 0 {
		hasTarget := indexOfAttributeValue("target", attrs) >= 0
		if hasTarget || len(p.extra) != 0 {
			relIndex := indexOfAttributeValue("rel", attrs)
			var relValue string
			if relIndex < 0 && hasTarget && len(p.extra) == 0 && len(p.skip) == 0 {
				relValue = defaultRelsOnTargettedLinksStr
			} else {
				var sb strings.Builder
				present := map[string]bool{}
				if relIndex >= 0 {
					rels := attrs[relIndex]
					left, n := 0, len(rels)
					for i := 0; i <= n; i++ {
						if i == n || isHtmlSpace(rune(rels[i])) {
							if left < i {
								rel := rels[left:i]
								lowerCaseRel := lowerCase(rel)
								if (len(p.skip) == 0 || !p.skip[lowerCaseRel]) && !present[lowerCaseRel] {
									present[lowerCaseRel] = true
									sb.WriteString(lowerCaseRel)
									sb.WriteByte(' ')
								}
							}
							left = i + 1
						}
					}
				}
				for _, s := range p.extraOrder {
					if !present[s] {
						sb.WriteString(s)
						sb.WriteByte(' ')
						present[s] = true
					}
				}
				if hasTarget {
					for _, s := range p.whenTargetPresent {
						if !present[s] {
							sb.WriteString(s)
							sb.WriteByte(' ')
							present[s] = true
						}
					}
				}
				if sb.Len() == 0 {
					relValue = ""
				} else {
					relValue = sb.String()[:sb.Len()-1]
				}
			}
			if relValue == "" {
				if relIndex >= 0 {
					attrs = append(attrs[:relIndex-1], attrs[relIndex+1:]...)
				}
			} else {
				if relIndex < 0 {
					attrs = append(attrs, "rel", relValue)
				} else {
					attrs[relIndex] = relValue
				}
			}
		}
	}
	return elementName, attrs, true
}

func (p *relsOnLinksPolicy) equals(o any) bool {
	other, ok := o.(*relsOnLinksPolicy)
	return ok && stringSetsEqual(p.extra, other.extra) && stringSetsEqual(p.skip, other.skip)
}

func (p *relsOnLinksPolicy) joinStrategy() elementJoinStrategy {
	return relsOnLinksJoinStrategy{}
}

// relsOnLinksJoinStrategy unions the rel values the policies add and the ones
// they skip, with the skipped ones winning.
type relsOnLinksJoinStrategy struct{}

func (relsOnLinksJoinStrategy) name() string { return "relsOnLinks" }

func (relsOnLinksJoinStrategy) join(policies []joinableElementPolicy) joinableElementPolicy {
	extra := map[string]bool{}
	var extraOrder []string
	skip := map[string]bool{}
	for _, policy := range policies {
		p := policy.(*relsOnLinksPolicy)
		for _, value := range p.extraOrder {
			if !extra[value] {
				extra[value] = true
				extraOrder = append(extraOrder, value)
			}
		}
		for value := range p.skip {
			skip[value] = true
		}
	}
	for value := range skip {
		delete(extra, value)
	}
	kept := extraOrder[:0]
	for _, value := range extraOrder {
		if extra[value] {
			kept = append(kept, value)
		}
	}
	return newRelsOnLinksPolicy(kept, extra, skip).(*relsOnLinksPolicy)
}
