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

import (
	"fmt"
	"sort"
	"strings"
)

// HtmlPolicyBuilder collects the allow and disallow decisions that make up a
// policy, and turns them into a PolicyFactory.
//
// To create a policy, first construct a builder; then call its Allow… methods
// to turn on tags, attributes and other processing modes; and finally call
// ToFactory.
type HtmlPolicyBuilder struct {
	elPolicies         map[string]elementPolicy
	attrPolicies       map[string]map[string]attributePolicy
	globalAttrPolicies map[string]attributePolicy
	allowedProtocols   map[string]bool
	// onlyRelativeUrls records that URL values must stay relative when
	// factories are combined.
	onlyRelativeUrls    bool
	skipIssueTagMap     map[string]htmlTagSkipType
	textContainers      map[string]bool
	postprocessor       htmlStreamEventProcessor
	preprocessor        htmlStreamEventProcessor
	stylingPolicySchema *CssSchema
	// stylingPolicySchemaIsImplicit is true when stylingPolicySchema was
	// installed by allowAttributes("style").globally() rather than chosen by
	// the caller, so an explicit AllowStyling may replace it.
	stylingPolicySchemaIsImplicit bool
	styleUrlPolicy                attributePolicy
	extraRelsForLinks             *orderedStringSet
	skipRelsForLinks              map[string]bool
	compiledState                 *builderCompiledState
	// buildErr holds the first error a configuration method reported, which
	// the original raises as an exception instead.
	buildErr error
}

// NewHtmlPolicyBuilder returns a builder for a policy.
func NewHtmlPolicyBuilder() *HtmlPolicyBuilder {
	return &HtmlPolicyBuilder{
		elPolicies:         orderedMap[elementPolicy](),
		attrPolicies:       orderedNestedMap[attributePolicy](),
		globalAttrPolicies: orderedMap[attributePolicy](),
		allowedProtocols:   map[string]bool{},
		skipIssueTagMap:    orderedMapSkip(defaultSkipTagMapIfEmptyAttr),
		textContainers:     orderedMap[bool](),
		postprocessor:      identityProcessor{},
		preprocessor:       identityProcessor{},
		styleUrlPolicy:     rejectAllAttributePolicyInstance,
	}
}

// defaultSkipIfEmpty is the default set of elements that are removed if they
// have no attributes.  Since <img> is in this set, by default, a policy will
// remove <img src=javascript:alert(1337)> because its URL is not allowed and it
// has no other attributes that would warrant it appearing in the output.
var defaultSkipIfEmpty = []string{"a", "font", "img", "input", "span"}

var defaultSkipTagMapIfEmptyAttr = func() map[string]htmlTagSkipType {
	m := map[string]htmlTagSkipType{}
	for _, elementName := range defaultSkipIfEmpty {
		m[elementName] = skipByDefaultTag
	}
	return m
}()

// defaultRelsOnTargettedLinks holds the rel values that stop a link opened from
// a third-party page leaking information to the linked site, and that prevent
// the linked page from redirecting your page to a phishing site when opened
// from a third-party link from your site.
var defaultRelsOnTargettedLinks = []string{"noopener", "noreferrer"}

const defaultRelsOnTargettedLinksStr = "noopener noreferrer"

// orderedMap returns an insertion-ordered map.
func orderedMap[V any]() map[string]V {
	return map[string]V{}
}

// orderedNestedMap returns a map of insertion-ordered maps.
func orderedNestedMap[V any]() map[string]map[string]V {
	return map[string]map[string]V{}
}

// orderedMapSkip returns a copy of an insertion-ordered map of skip types.
func orderedMapSkip(src map[string]htmlTagSkipType) map[string]htmlTagSkipType {
	m := make(map[string]htmlTagSkipType, len(src))
	// The defaults are iterated in a fixed order to keep the copies identical.
	for _, elementName := range defaultSkipIfEmpty {
		m[elementName] = src[elementName]
	}
	return m
}

// AllowElements allows the named elements.
func (b *HtmlPolicyBuilder) AllowElements(elementNames ...string) *HtmlPolicyBuilder {
	return b.allowElements(identityElementPolicyInstance, elementNames)
}

// DisallowElements disallows the named elements.  Elements are disallowed by
// default, so there is no need to disallow elements, unless you are making an
// exception based on an earlier allow.
func (b *HtmlPolicyBuilder) DisallowElements(elementNames ...string) *HtmlPolicyBuilder {
	return b.allowElements(rejectAllElementPolicyInstance, elementNames)
}

// AllowElementsWithPolicy allows the given elements with the given policy.
//
// Whether text may appear inside an element the policy renames follows the
// name given here, which AllowTextIn and DisallowTextIn take as well, not the
// name the policy returns: a policy that turns span into div keeps the text of
// the span whether or not div is allowed in its own right.  The one exception
// is a rename into an element whose content a browser reads literally, such as
// style or script, which keeps text only if that name was also passed to
// AllowTextIn, as it would have to be if written.  A void element renamed to
// one that is not void, such as br to span, is closed at once, since no close
// tag will come for it.
func (b *HtmlPolicyBuilder) AllowElementsWithPolicy(policy elementPolicy, elementNames ...string) *HtmlPolicyBuilder {
	return b.allowElements(policy, elementNames)
}

func (b *HtmlPolicyBuilder) allowElements(policy elementPolicy, elementNames []string) *HtmlPolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		elementName = canonicalElementName(elementName)
		newPolicy := joinElementPolicies(b.elPolicies[elementName], policy)
		// Don't remove if newPolicy is the always reject policy since we want
		// that to infect later allowElement calls for this particular element
		// name.  rejects should have higher priority than allows.
		b.elPolicies[elementName] = newPolicy
		// An allowed element that can hold text is a text container unless told
		// otherwise.  A rejected element grants nothing, so it is not recorded
		// as one: under PolicyFactory.And, that record would cancel a
		// DisallowTextIn for the same element in the other factory.
		if newPolicy != rejectAllElementPolicyInstance {
			if _, ok := b.textContainers[elementName]; !ok {
				if htmlElementTablesInst.canContainPlainText(htmlElementTablesInst.index(elementName)) {
					b.textContainers[elementName] = true
				}
			}
		}
	}
	return b
}

// AllowCommonInlineFormattingElements is a canned policy that allows a number
// of common formatting elements.
func (b *HtmlPolicyBuilder) AllowCommonInlineFormattingElements() *HtmlPolicyBuilder {
	return b.AllowElements(
		"b", "i", "font", "s", "u", "o", "sup", "sub", "ins", "del", "strong",
		"strike", "tt", "code", "big", "small", "br", "span", "em")
}

// AllowCommonBlockElements is a canned policy that allows a number of common
// block elements.
func (b *HtmlPolicyBuilder) AllowCommonBlockElements() *HtmlPolicyBuilder {
	return b.AllowElements(
		"p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "ul", "ol", "li",
		"blockquote")
}

// AllowTextIn allows text content in the named elements.
//
// By default, text content is allowed in any allowed element that can contain
// character data per the HTML5 spec, but text content is not allowed by
// default in elements that contain content of other kinds (like JavaScript in
// script elements.
//
// To write a policy that whitelists script or style elements, first
// AllowTextIn("script").
//
// Security note: this method allows the element's text through as text; it
// does not vet that text.  In particular, allowing text in style does not run
// the stylesheet through a CssSchema: the schema guards the style attribute, so
// a rule like "a { background: url(javascript:alert(1)) }" inside a style
// element survives untouched, as does any selector that restyles the
// surrounding page.  The same goes for script, where the text is script source.
// If you allow text in either element and the input is untrusted, vet that
// text yourself.
func (b *HtmlPolicyBuilder) AllowTextIn(elementNames ...string) *HtmlPolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		elementName = canonicalElementName(elementName)
		b.textContainers[elementName] = true
	}
	return b
}

// DisallowTextIn disallows text in elements with the given name.
//
// This is useful when an element contains text that is not meant to be
// displayed to the end-user.  Typically these elements are styled
// display:none in browsers' default stylesheets, or, like template contain
// text nodes that are eventually for human consumption, but which are created
// in a separate document fragment.
//
// This applies to the element as the author wrote it, whether the policy keeps
// it, renames it or drops it.  With both DisallowElements("template") and
// DisallowTextIn("template") in effect, "<template>hidden</template>"
// contributes nothing to the output, where dropping the element alone would
// leave "hidden" behind as bare text.
//
// Text belongs to the nearest enclosing element that survives the policy, so
// this does not reach text inside a nested element that survives:
// "<template><p>shown</p></template>" keeps "shown" if p is allowed and kept.
// It is not a way to drop an element together with everything inside it.
func (b *HtmlPolicyBuilder) DisallowTextIn(elementNames ...string) *HtmlPolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		elementName = canonicalElementName(elementName)
		b.textContainers[elementName] = false
	}
	return b
}

// AllowWithoutAttributes allows the given elements, if they are allowed, to
// appear without attributes.
func (b *HtmlPolicyBuilder) AllowWithoutAttributes(elementNames ...string) *HtmlPolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		elementName = canonicalElementName(elementName)
		b.skipIssueTagMap[elementName] = doNotSkipTag
	}
	return b
}

// DisallowWithoutAttributes disallows the given elements from appearing without
// attributes.
func (b *HtmlPolicyBuilder) DisallowWithoutAttributes(elementNames ...string) *HtmlPolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		elementName = canonicalElementName(elementName)
		b.skipIssueTagMap[elementName] = skipTag
	}
	return b
}

// AllowAttributes returns a builder that lets you associate policies with the
// given attributes, and allow them globally or on specific elements.
func (b *HtmlPolicyBuilder) AllowAttributes(attributeNames ...string) *AttributeBuilder {
	names := make([]string, 0, len(attributeNames))
	for _, attributeName := range attributeNames {
		names = append(names, canonicalAttributeName(attributeName))
	}
	return &AttributeBuilder{builder: b, attributeNames: names}
}

// DisallowAttributes reverses an earlier attribute allow.
//
// For this to have an effect you must call at least one of globally and
// onElements.
//
// Attributes are disallowed by default, so there is no need to call this with a
// laundry list of attribute/element pairs.
//
// This rejects the attribute whatever its value, and a matching call on the
// returned builder has no effect: rejecting everything and then narrowing to
// the values that match still rejects everything.  To keep an attribute except
// where its value matches, allow it with a policy that excludes those values
// instead.
func (b *HtmlPolicyBuilder) DisallowAttributes(attributeNames ...string) *AttributeBuilder {
	return b.AllowAttributes(attributeNames...).
		Matching(rejectAllAttributePolicyInstance)
}

func (b *HtmlPolicyBuilder) allowAttributesGlobally(policy attributePolicy, attributeNames []string) *HtmlPolicyBuilder {
	b.invalidateCompiledState()
	for _, attributeName := range attributeNames {
		// We reinterpret the identity policy later via policy joining since its
		// the default passed from the policy-less method, but we don't do
		// anything here since we don't know until build is called whether the
		// policy author wants to allow certain URL protocols or wants to deal
		// with styles.
		oldPolicy := b.globalAttrPolicies[attributeName]
		b.globalAttrPolicies[attributeName] = joinAttributePolicies(oldPolicy, policy)
	}
	return b
}

func (b *HtmlPolicyBuilder) allowAttributesOnElements(policy attributePolicy, attributeNames, elementNames []string) *HtmlPolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		policies, ok := b.attrPolicies[elementName]
		if !ok {
			policies = map[string]attributePolicy{}
			b.attrPolicies[elementName] = policies
		}
		for _, attributeName := range attributeNames {
			oldPolicy := policies[attributeName]
			policies[attributeName] = joinAttributePolicies(oldPolicy, policy)
		}
	}
	return b
}

// RequireRelNofollowOnLinks adds rel=nofollow to links.
func (b *HtmlPolicyBuilder) RequireRelNofollowOnLinks() *HtmlPolicyBuilder {
	return b.RequireRelsOnLinks("nofollow")
}

// RequireRelsOnLinks adds the given rel values to <a href> tags beyond those in
// the defaults.
//
// The original throws IllegalArgumentException for a value that contains a
// space; this records the same error for Err to report.
func (b *HtmlPolicyBuilder) RequireRelsOnLinks(linkValues ...string) *HtmlPolicyBuilder {
	b.invalidateCompiledState()
	if b.extraRelsForLinks == nil {
		b.extraRelsForLinks = newOrderedStringSet()
	}
	for _, linkValue := range linkValues {
		linkValue = canonicalKeywordAttributeValue(linkValue)
		if containsHtmlSpace(linkValue) {
			b.rememberError(fmt.Errorf("spaces in input.  use f(\"foo\", \"bar\") not f(\"foo bar\")"))
			return b
		}
		b.extraRelsForLinks.add(linkValue)
	}
	if b.skipRelsForLinks != nil {
		for linkValue := range b.extraRelsForLinks.member {
			delete(b.skipRelsForLinks, linkValue)
		}
	}
	return b
}

// SkipRelsOnLinks opts out of some of the default rel values being added to
// links, and reverses previous calls to RequireRelsOnLinks with the given link
// values.
//
// The original throws IllegalArgumentException for a value that contains a
// space; this records the same error for Err to report.
func (b *HtmlPolicyBuilder) SkipRelsOnLinks(linkValues ...string) *HtmlPolicyBuilder {
	b.invalidateCompiledState()
	if b.skipRelsForLinks == nil {
		b.skipRelsForLinks = map[string]bool{}
	}
	for _, linkValue := range linkValues {
		linkValue = canonicalKeywordAttributeValue(linkValue)
		if containsHtmlSpace(linkValue) {
			b.rememberError(fmt.Errorf("spaces in input.  use f(\"foo\", \"bar\") not f(\"foo bar\")"))
			return b
		}
		b.skipRelsForLinks[linkValue] = true
	}
	if b.extraRelsForLinks != nil {
		for linkValue := range b.skipRelsForLinks {
			b.extraRelsForLinks.remove(linkValue)
		}
	}
	return b
}

// AllowUrlProtocols adds to the set of protocols that are allowed in URL
// attributes.
//
// For each URL attribute that is allowed, the value is further constrained to
// those that specify no protocol, or that specify one in the allowedProtocols
// white-list.  This is done regardless of whether any protocols have been
// allowed, so allowing the attribute "href" globally with the identity policy
// but not white-listing any protocols, effectively disallows the "href"
// attribute globally.
//
// That default is not itself an allowlist, and And treats it differently from
// one.  A factory that allowed no protocol, combined with one that did, defers
// to it, so the combination allows the protocols the other factory allowed.
// Two factories that each allowed some protocols together allow only those both
// allowed.  Use AllowOnlyRelativeUrls when this builder should continue to
// reject every URL with a protocol after it is combined with another factory.
//
// The guard runs after any policies attached to the attribute with Matching,
// and after the policy given to AllowUrlsInStyles, so it vets the value they
// produce.  They in turn see the value before the guard has vetted or
// normalized it, so a policy that rewrites URLs must vet the protocol itself.
//
// Do not allow any *script such as javascript protocols if you might use this
// policy with untrusted code.
func (b *HtmlPolicyBuilder) AllowUrlProtocols(protocols ...string) *HtmlPolicyBuilder {
	b.invalidateCompiledState()
	// If there is at least one allowed protocol, then allow URLs and add a
	// filter that checks href and src values.
	//
	// Do not allow href and srcs through otherwise, and only allow on images
	// and links.
	for _, protocol := range protocols {
		protocol = toLowerCase(protocol)
		b.allowedProtocols[protocol] = true
	}
	return b
}

// AllowOnlyRelativeUrls restricts URL values to relative URLs.
//
// A relative URL here has neither a protocol nor an authority, so values such
// as path, /path, ?query, and #fragment are allowed, while
// https://example.org/ and the protocol-relative //example.org/ are rejected.
// Browsers treat backslashes as slashes when resolving against an HTTP(S) page,
// so equivalent authority spellings such as \\example.org/ are rejected too.
//
// Unlike the default guard used when AllowUrlProtocols was never called, this
// is an explicit restriction.  It continues to reject every URL with a protocol
// when the resulting factory is combined with another factory by And.  Use this
// on a restrictive builder that previously relied on its empty protocol set to
// narrow another factory during composition.
//
// This restriction takes precedence over calls to AllowUrlProtocols, regardless
// of call order.  It does not itself allow any URL attribute or URLs in styles,
// and it reaches only those this builder allows: And unions grants, so a URL
// attribute that only the other factory allows keeps that factory's protocols.
func (b *HtmlPolicyBuilder) AllowOnlyRelativeUrls() *HtmlPolicyBuilder {
	b.invalidateCompiledState()
	b.onlyRelativeUrls = true
	return b
}

// DisallowUrlProtocols reverses a decision made by AllowUrlProtocols.
//
// Unless AllowOnlyRelativeUrls was called, removing every allowed protocol
// makes the builder use the default guard that yields to another factory's
// allowlist during And.
func (b *HtmlPolicyBuilder) DisallowUrlProtocols(protocols ...string) *HtmlPolicyBuilder {
	b.invalidateCompiledState()
	for _, protocol := range protocols {
		protocol = toLowerCase(protocol)
		delete(b.allowedProtocols, protocol)
	}
	return b
}

// AllowStandardUrlProtocols is a canned URL protocol policy that allows http,
// https, and mailto.
func (b *HtmlPolicyBuilder) AllowStandardUrlProtocols() *HtmlPolicyBuilder {
	return b.AllowUrlProtocols("http", "https", "mailto")
}

// AllowStyling converts style="<CSS>" to sanitized CSS which allows color,
// font-size, type-face, and other styling using the default schema; but which
// does not allow content to escape its clipping context.
//
// "Does not allow content to escape its clipping context" is the reason the
// default schema withholds every property that changes how an element takes
// part in page layout: display, position, float, clear, overflow, z-index,
// opacity, visibility, the offsets, and the flexbox, grid and transform
// families.  A style attribute can restyle content, but it cannot reposition
// it, lay something over the top of it, or hide it.  Note that this excludes
// display:block just as it excludes display:none -- the whole property is
// withheld, not a few values.
//
// A policy that needs layout control can opt in by naming a union of schemas,
// which is the supported way to widen the default schema.
func (b *HtmlPolicyBuilder) AllowStyling() *HtmlPolicyBuilder {
	return b.AllowStylingWithSchema(CssDefaultSchema())
}

// AllowStylingWithSchema converts style="<CSS>" to sanitized CSS which allows
// color, font-size, type-face, and other styling using the given schema.
//
// Naming a schema here replaces the default that
// allowAttributes("style").globally() installs, in either order, so a schema
// narrower than the default stays narrow.  Calling this more than once with a
// schema of your own combines them by union, which fails if two of them define
// the same property differently; use withOverrides to say which definition
// wins.  That failure is recorded for Err to report.
func (b *HtmlPolicyBuilder) AllowStylingWithSchema(whitelist *CssSchema) *HtmlPolicyBuilder {
	b.invalidateCompiledState()

	// An implicit schema is the default that allowAttributes("style")
	// .globally() installs so that styling is sanitized at all.  A caller
	// naming a schema is choosing one, not adding to that default, so it
	// replaces it.  Unioning instead would silently hand back the default to a
	// caller who asked for something narrower.  Two explicit calls still union,
	// which is the documented way to combine schemas.
	if b.stylingPolicySchema == nil || b.stylingPolicySchemaIsImplicit {
		b.stylingPolicySchema = whitelist
	} else {
		joined, err := cssSchemaUnion(b.stylingPolicySchema.schema, whitelist.schema)
		if err != nil {
			b.rememberError(err)
			return b
		}
		b.stylingPolicySchema = &CssSchema{schema: joined}
	}
	b.stylingPolicySchemaIsImplicit = false

	// Allow the style attribute, and then we will fix it up later.  This allows
	// us to attach the final URL policy to the style attribute policy, while
	// still not allowing styles when allowStyling is followed by a call to
	// disallowAttributesGlobally("style").
	b.allowAttributesGlobally(identityAttributePolicyInstance, []string{"style"})

	return b
}

// AllowUrlsInStyles allows URLs in CSS styles.
//
// For example, <span style="background-image: url(http://example.com/image.png)">.
//
// URLs in CSS are typically loaded without user-interaction, the way links
// are, so a greater degree of scrutiny is warranted.
//
// This method only narrows what is allowed; it cannot widen it.  A URL has to
// clear both the policy given here and the protocol guard built from
// AllowUrlProtocols, in that order.  The policy runs first, so it sees each URL
// before the guard has vetted or normalized it and can be handed a javascript:
// URL the builder never allowed.  That is harmless for a policy that only
// accepts or rejects, since the guard still rejects the URL afterwards, but a
// policy that rewrites URLs must vet the protocol itself.
//
// If AllowUrlProtocols was never called, the guard rejects every URL that names
// a protocol whatever this policy said about it, so AllowUrlsInStyles on its
// own admits only relative URLs.  Pair it with an AllowUrlProtocols call.
//
// URLs will be reported as content in <img src=...>.
func (b *HtmlPolicyBuilder) AllowUrlsInStyles(newStyleUrlPolicy attributePolicy) *HtmlPolicyBuilder {
	b.invalidateCompiledState()
	b.styleUrlPolicy = newStyleUrlPolicy
	return b
}

// WithPreprocessor inserts a pre-processor into the pipeline between the lexer
// and the policy.  Pre-processors receive HTML events before the policy, so the
// policy will be applied to anything they add.  Pre-processors are not in the
// TCB since they cannot bypass the policy.
func (b *HtmlPolicyBuilder) WithPreprocessor(pp htmlStreamEventProcessor) *HtmlPolicyBuilder {
	b.preprocessor = composeProcessors(b.preprocessor, pp)
	return b
}

// WithPostprocessor inserts a post-processor into the pipeline between the
// policy and the output sink.
//
// Post-processors can insert events into the stream that are not vetted by the
// policy, so they are in the TCB.
//
// Try doing what you want with a pre-processor instead of a post-processor,
// but if you're thinking of doing search/replace on a sanitized string, then
// definitely use either a pre or post-processor instead.
func (b *HtmlPolicyBuilder) WithPostprocessor(pp htmlStreamEventProcessor) *HtmlPolicyBuilder {
	b.postprocessor = composeProcessors(b.postprocessor, pp)
	return b
}

// attributeGuardMaker produces a guard for an HTML attribute that needs extra
// handling on top of any policy-author-supplied custom attribute policy.
type attributeGuardMaker func(intermediates *attributeGuardIntermediates) attributePolicy

// attributeGuardIntermediates is a grab bag of state that is useful when coming
// up with guards for HTML attributes that need extra handling on top of any
// policy-author-supplied custom attribute policy.
type attributeGuardIntermediates struct {
	urlAttributePolicy attributePolicy
	styleUrlPolicy     attributePolicy
	cssSchema          *cssSchema
}

// attributeGuards maps attribute names that need extra handling to producers of
// those extra guards.
var attributeGuards = func() map[string]attributeGuardMaker {
	// For each URL attribute that is allowed, we further constrain it by only
	// allowing the value through if it specifies no protocol, or if it
	// specifies one in the allowedProtocols white-list.  This is done
	// regardless of whether any protocols have been allowed, so allowing the
	// attribute "href" globally with the identity policy but not white-listing
	// any protocols, effectively disallows the "href" attribute globally.
	builder := map[string]attributeGuardMaker{}
	identityGuard := func(intermediates *attributeGuardIntermediates) attributePolicy {
		return intermediates.urlAttributePolicy
	}
	for _, urlAttributeName := range []string{
		"action", "archive", "background", "cite", "classid", "codebase", "data",
		"dsync", "formaction", "href", "icon", "longdesc", "manifest", "poster",
		"profile", "src", "usemap",
	} {
		builder[urlAttributeName] = identityGuard
	}
	builder["style"] = func(intermediates *attributeGuardIntermediates) attributePolicy {
		if intermediates.cssSchema == nil {
			return nil
		}
		return newStylingPolicy(intermediates.cssSchema, &urlPolicyRewriter{
			policy: joinAttributePolicies(
				intermediates.styleUrlPolicy, intermediates.urlAttributePolicy),
		})
	}
	builder["srcset"] = func(intermediates *attributeGuardIntermediates) attributePolicy {
		return &srcsetAttributePolicy{srcPolicy: intermediates.urlAttributePolicy}
	}
	return builder
}()

// ToFactory produces a factory that can be linked to a sanitizer.
func (b *HtmlPolicyBuilder) ToFactory() *PolicyFactory {
	textContainerSetBuilder := map[string]bool{}
	disallowedTextContainerSetBuilder := map[string]bool{}
	for elementName, isContainer := range b.textContainers {
		if isContainer {
			textContainerSetBuilder[elementName] = true
		} else {
			disallowedTextContainerSetBuilder[elementName] = true
		}
	}
	compiled := b.compilePolicies()

	return &PolicyFactory{
		policies:                 compiled.compiledPolicies,
		textContainers:           textContainerSetBuilder,
		disallowedTextContainers: disallowedTextContainerSetBuilder,
		globalAttrPolicies:       copyAttrPolicies(compiled.globalAttrPolicies),
		preprocessor:             b.preprocessor,
		postprocessor:            b.postprocessor,
	}
}

// Build produces a policy based on the allow and disallow calls previously
// made.  Out receives calls to open only tags allowed by previous calls to this
// builder.
func (b *HtmlPolicyBuilder) Build(out htmlStreamEventReceiver) policy {
	return b.ToFactory().Apply(out)
}

// BuildWithListener produces a policy based on the allow and disallow calls
// previously made, notifying the listener of dropped tags, attributes and text.
func (b *HtmlPolicyBuilder) BuildWithListener(
	out htmlStreamEventReceiver, listener HtmlChangeListener, context interface{}) policy {
	return b.ToFactory().ApplyWithListener(out, listener, context)
}

// builderCompiledState caches the policies compiled from a builder, to speed up
// subsequent builds.
type builderCompiledState struct {
	globalAttrPolicies map[string]attributePolicy
	compiledPolicies   map[string]*elementAndAttributePolicies
}

// rememberError records the first error a configuration method reported.
//
// The original throws an exception where a Go API returns an error.  The
// builder's methods chain, so they cannot return one without breaking the
// chain; instead each remembers the first error it runs into, and Err reports
// it.  A caller that ignores Err gets a factory built from the configuration
// collected before the failure, which the original never offers, so check Err
// before using the factory.
func (b *HtmlPolicyBuilder) rememberError(err error) {
	if b.buildErr == nil {
		b.buildErr = err
	}
}

// Err returns the first error a configuration method reported, or nil.
func (b *HtmlPolicyBuilder) Err() error {
	return b.buildErr
}

// invalidateCompiledState is called by mutators to signal that any compiled
// policy is out-of-date.
func (b *HtmlPolicyBuilder) invalidateCompiledState() {
	b.compiledState = nil
}

func (b *HtmlPolicyBuilder) compilePolicies() *builderCompiledState {
	if b.compiledState != nil {
		return b.compiledState
	}

	// Copy maps before normalizing in case builder is reused.
	elPolicies := copyElementPolicies(b.elPolicies)
	attrPolicies := copyNestedAttrPolicies(b.attrPolicies)
	globalAttrPolicies := copyAttrPolicies(b.globalAttrPolicies)
	allowedProtocols := copyStringSet(b.allowedProtocols)

	// Implement requireRelsOnLinks & skip...
	{
		linkPolicy, ok := elPolicies["a"]
		if ok {
			relsOnLinksPolicy := newRelsOnLinksPolicy(
				b.extraRelsForLinks, b.skipRelsForLinks)
			elPolicies["a"] = joinElementPolicies(linkPolicy, relsOnLinksPolicy)
		}
	}

	// Add guards on top of any custom policies.
	{
		var urlAttributePolicy attributePolicy
		if b.onlyRelativeUrls {
			urlAttributePolicy = urlProtocolGuardRelativeOnly
		} else {
			urlAttributePolicy = urlProtocolGuardForProtocols(allowedProtocols)
		}

		toGuard := map[string]bool{}
		for attributeName := range attributeGuards {
			toGuard[attributeName] = true
		}
		intermediates := &attributeGuardIntermediates{
			urlAttributePolicy: urlAttributePolicy,
			styleUrlPolicy:     b.styleUrlPolicy,
		}
		if b.stylingPolicySchema != nil {
			intermediates.cssSchema = b.stylingPolicySchema.schema
		}
		for attributeName, makeGuard := range attributeGuards {
			if _, ok := globalAttrPolicies[attributeName]; ok {
				delete(toGuard, attributeName)
				guard := makeGuard(intermediates)
				globalAttrPolicies[attributeName] = joinAttributePolicies(
					guard, globalAttrPolicies[attributeName])
			}
		}
		// Implement guards not implemented on global policies in the
		// per-element policy maps.
		for _, policies := range attrPolicies {
			for attributeName := range toGuard {
				if _, ok := policies[attributeName]; ok {
					guard := attributeGuards[attributeName](intermediates)
					policies[attributeName] = joinAttributePolicies(
						guard, policies[attributeName])
				}
			}
		}
	}

	policiesBuilder := map[string]*elementAndAttributePolicies{}
	for elementName, elPolicy := range elPolicies {
		if elPolicy == rejectAllElementPolicyInstance {
			continue
		}

		elAttrPolicies, ok := attrPolicies[elementName]
		if !ok {
			elAttrPolicies = map[string]attributePolicy{}
		}

		attrsBuilder := map[string]attributePolicy{}

		for attributeName, policy := range elAttrPolicies {
			// Handle below so we don't end up putting the same key into the map
			// twice.
			if _, ok := globalAttrPolicies[attributeName]; ok {
				continue
			}
			if policy != rejectAllAttributePolicyInstance {
				attrsBuilder[attributeName] = policy
			}
		}
		for attributeName, globalPolicy := range globalAttrPolicies {
			policy := joinAttributePolicies(elAttrPolicies[attributeName], globalPolicy)
			if policy != rejectAllAttributePolicyInstance {
				attrsBuilder[attributeName] = policy
			}
		}

		policiesBuilder[elementName] = newElementAndAttributePolicies(
			elementName, elPolicy, attrsBuilder, b.getHtmlTagSkipType(elementName))
	}
	b.compiledState = &builderCompiledState{
		globalAttrPolicies: globalAttrPolicies,
		compiledPolicies:   policiesBuilder,
	}
	return b.compiledState
}

func (b *HtmlPolicyBuilder) getHtmlTagSkipType(elementName string) htmlTagSkipType {
	htmlTagSkipType, ok := b.skipIssueTagMap[elementName]
	if !ok {
		if _, ok := defaultSkipTagMapIfEmptyAttr[elementName]; ok {
			return skipByDefaultTag
		}
		return doNotSkipByDefaultTag
	}
	return htmlTagSkipType
}

// AttributeBuilder builds the relationship between attributes, the values that
// they may have, and the elements on which they may appear.
type AttributeBuilder struct {
	builder        *HtmlPolicyBuilder
	attributeNames []string
	policy         attributePolicy
}

func newAttributeBuilderForTest(b *HtmlPolicyBuilder, names []string) *AttributeBuilder {
	return b.AllowAttributes(names...)
}

// Matching filters and/or transforms the attribute values allowed by later
// allow calls.
//
// Multiple calls to Matching are combined so that the policies receive the
// value in order, each seeing the value after any transformation by a previous
// policy.
//
// On a URL attribute such as href or src, the protocol guard built from
// AllowUrlProtocols runs after the policies given here and vets what they
// produce.  The first policy therefore sees the value as written, after entity
// decoding but before the guard trims surrounding whitespace and
// percent-encodes parentheses and control characters, so a pattern should match
// the value as written; one that expects the normalized form rejects the raw
// one, which fails closed.  The policies also run before the guard has rejected
// anything, so a policy can be handed javascript:alert(1) even though the
// builder allowed no such protocol.  That is harmless for a policy that only
// accepts or rejects, since the guard still rejects the value afterwards, but a
// policy that rewrites one URL into another, such as a redirector or proxy,
// would hand the guard an https: URL that carries the unvetted one to the
// redirector.  Such a policy should vet the protocol itself first.
//
// Since the combination fails as soon as one policy rejects, this has no effect
// on a builder from DisallowAttributes, which already rejects every value.
func (ab *AttributeBuilder) Matching(attrPolicy attributePolicy) *AttributeBuilder {
	ab.policy = joinAttributePolicies(ab.policy, attrPolicy)
	return ab
}

// MatchingValues restricts the values allowed by later allow calls to the ones
// supplied.
//
// Multiple calls to Matching are combined to restrict to the intersection of
// possible matched values.
//
// When ignoreCase is true the attribute value is lower-cased before it is
// looked up but allowedValues is used as given, so the allowed values must
// already be lower-case; one that is not can never match.
func (ab *AttributeBuilder) MatchingValues(ignoreCase bool, allowedValues ...string) *AttributeBuilder {
	allowed := map[string]bool{}
	for _, v := range allowedValues {
		allowed[v] = true
	}
	return ab.Matching(matchingValuesPolicy{allowed: allowed, ignoreCase: ignoreCase})
}

// MatchingPattern restricts the values allowed by later allow calls to those
// matching the pattern, which is matched against the whole value.
func (ab *AttributeBuilder) MatchingPattern(pattern *Regexp) *AttributeBuilder {
	return ab.Matching(matchingPatternPolicy{pattern: pattern})
}

// MatchingPredicate restricts the values allowed by later allow calls to those
// for which filter returns true.
func (ab *AttributeBuilder) MatchingPredicate(filter func(string) bool) *AttributeBuilder {
	return ab.Matching(matchingPredicatePolicy{filter: filter})
}

// matchingValuesPolicy allows only the given values.
type matchingValuesPolicy struct {
	allowed    map[string]bool
	ignoreCase bool
}

func (p matchingValuesPolicy) apply(elementName, attributeName, uncanonValue string) (string, bool) {
	value := uncanonValue
	if p.ignoreCase {
		value = toLowerCase(uncanonValue)
	}
	if p.allowed[value] {
		return value, true
	}
	return "", false
}

// matchingPatternPolicy allows only the values a pattern matches.
type matchingPatternPolicy struct {
	pattern *Regexp
}

func (p matchingPatternPolicy) apply(elementName, attributeName, value string) (string, bool) {
	if p.pattern.Matches(value) {
		return value, true
	}
	return "", false
}

// matchingPredicatePolicy allows only the values a predicate accepts.
type matchingPredicatePolicy struct {
	filter func(string) bool
}

func (p matchingPredicatePolicy) apply(elementName, attributeName, value string) (string, bool) {
	if p.filter(value) {
		return value, true
	}
	return "", false
}

// Globally allows the given attributes on any elements but filters the
// attributes' values based on previous calls to Matching.
//
// Global attribute policies are applied after element specific policies.  Be
// careful of using this with attributes like type which have different meanings
// on different attributes.  Also be careful of allowing globally attributes
// like href which can have more far-reaching effects on tags like <base> and
// <link> than on <a> because in the former, they have an effect without user
// interaction and can change the behavior of the current page.
func (ab *AttributeBuilder) Globally() *HtmlPolicyBuilder {
	for _, attributeName := range ab.attributeNames {
		if attributeName == "style" {
			// Make sure styling is sanitized rather than passed through, but do
			// not overrule a schema the caller named, in either order.
			if ab.builder.stylingPolicySchema == nil {
				ab.builder.AllowStyling()
				ab.builder.stylingPolicySchemaIsImplicit = true
			}
			break
		}
	}
	return ab.builder.allowAttributesGlobally(ab.policy, ab.attributeNames)
}

// OnElements allows the named attributes on the given elements but filters the
// attributes' values based on previous calls to Matching.
func (ab *AttributeBuilder) OnElements(elementNames ...string) *HtmlPolicyBuilder {
	names := make([]string, 0, len(elementNames))
	for _, elementName := range elementNames {
		names = append(names, canonicalElementName(elementName))
	}
	return ab.builder.allowAttributesOnElements(ab.policy, ab.attributeNames, names)
}

// relsOnLinksPolicy adds rel values to links, and joins with its own kind by
// unioning the values each side adds and skipping.
type relsOnLinksPolicy struct {
	extra             []string
	skip              map[string]bool
	whenTargetPresent []string
}

// relsOnLinksPolicyEmpty is the policy that adds nothing and skips nothing.
var relsOnLinksPolicyEmpty = &relsOnLinksPolicy{
	extra: []string{},
	skip:  map[string]bool{},
}

func newRelsOnLinksPolicy(extra *orderedStringSet, skip map[string]bool) *relsOnLinksPolicy {
	if (extra == nil || extra.len() == 0) && (skip == nil || len(skip) == 0) {
		return relsOnLinksPolicyEmpty
	}
	var extraCopy []string
	if extra != nil {
		extraCopy = append([]string{}, extra.slice()...)
	}
	skipCopy := map[string]bool{}
	if skip != nil {
		for v := range skip {
			skipCopy[v] = true
		}
	}
	targetOnly := map[string]bool{}
	for _, v := range defaultRelsOnTargettedLinks {
		targetOnly[v] = true
	}
	for _, v := range extraCopy {
		delete(targetOnly, v)
	}
	for v := range skipCopy {
		delete(targetOnly, v)
	}
	// The order follows the default list, which is the only source of values.
	whenTargetPresent := make([]string, 0, len(targetOnly))
	for _, v := range defaultRelsOnTargettedLinks {
		if targetOnly[v] {
			whenTargetPresent = append(whenTargetPresent, v)
		}
	}
	return &relsOnLinksPolicy{
		extra:             extraCopy,
		skip:              skipCopy,
		whenTargetPresent: whenTargetPresent,
	}
}

func indexOfAttributeValue(canonAttrName string, attrs []string) int {
	for i := 0; i < len(attrs); i += 2 {
		if attrs[i] == canonAttrName {
			return i + 1
		}
	}
	return -1
}

func (p *relsOnLinksPolicy) apply(elementName string, attrs []string) (string, []string, bool) {
	if indexOfAttributeValue("href", attrs) >= 0 {
		// It's a link.
		hasTarget := indexOfAttributeValue("target", attrs) >= 0
		if hasTarget || len(p.extra) != 0 {
			relIndex := indexOfAttributeValue("rel", attrs)
			var relValue string

			if relIndex < 0 && hasTarget && len(p.extra) == 0 && len(p.skip) == 0 {
				relValue = defaultRelsOnTargettedLinksStr
			} else {
				var sb []byte
				present := map[string]bool{}
				if relIndex >= 0 {
					// Preserve values that are not explicitly skipped.
					rels := attrs[relIndex]
					left := 0
					n := len(rels)
					for i := 0; i <= n; i++ {
						if i == n || isHtmlSpace(rune(rels[i])) {
							if left < i {
								rel := rels[left:i]
								lowerCaseRel := toLowerCase(rel)
								if (len(p.skip) == 0 || !p.skip[lowerCaseRel]) &&
									!present[lowerCaseRel] {
									present[lowerCaseRel] = true
									sb = append(sb, lowerCaseRel...)
									sb = append(sb, ' ')
								}
							}
							left = i + 1
						}
					}
				}
				for _, s := range p.extra {
					if !present[s] {
						sb = append(sb, s...)
						sb = append(sb, ' ')
						present[s] = true
					}
				}
				if hasTarget {
					for _, s := range p.whenTargetPresent {
						if !present[s] {
							sb = append(sb, s...)
							sb = append(sb, ' ')
							present[s] = true
						}
					}
				}
				if len(sb) == 0 {
					relValue = ""
				} else {
					// Trim last space.
					relValue = string(sb[:len(sb)-1])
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

// joinKey identifies the rels-on-links join strategy.
const relsOnLinksJoinStrategyKey = "org.owasp.html.HtmlPolicyBuilder$RelsOnLinksPolicy"

func (p *relsOnLinksPolicy) joinKey() string {
	return relsOnLinksJoinStrategyKey
}

func (p *relsOnLinksPolicy) joinGroup(group []joinableElementPolicy) elementPolicy {
	extra := newOrderedStringSet()
	skip := map[string]bool{}
	for _, ep := range group {
		p := ep.(*relsOnLinksPolicy)
		extra.addAll(p.extra)
		for v := range p.skip {
			skip[v] = true
		}
	}
	extra.removeAll(skip)
	return newRelsOnLinksPolicy(extra, skip)
}

// urlProtocolGuard is the guard a builder puts on URL attributes: it allows
// only the protocols the builder named, or no protocol at all.
//
// The guard a builder puts on URL attributes when it allowed no protocol is a
// default rather than a policy, so it yields to the other factory's protocol
// allowlist when factories are combined; two allowlists intersect like any
// other overlapping policies.  The default yields only to another guard.  It
// never yields to a policy an author attached with matching, so a builder that
// allowed no protocol rejects every absolute URL on its own, however its
// author-supplied policies are written.
//
// AllowOnlyRelativeUrls installs an explicit empty allowlist that does not
// yield.  Two nonempty allowlists with nothing in common also join to an
// explicit empty allowlist.  On its own either behaves like the default, but
// neither is one, so the same factories combined in any grouping allow the
// same URLs.
type urlProtocolGuard struct {
	// allowlist holds the protocols allowed, or nil for the default guard.
	allowlist map[string]bool
	delegate  attributePolicy
}

// urlProtocolGuardNone is the guard for a builder that allowed no protocol.
// Its delegate filters against an empty allowlist, which rejects every
// absolute URL, as the original's does.
var urlProtocolGuardNone = &urlProtocolGuard{
	allowlist: nil,
	delegate:  &filterUrlByProtocolAttributePolicy{protocols: map[string]bool{}},
}

// urlProtocolGuardRelativeOnly is the explicit empty allowlist for a
// relative-only builder.
var urlProtocolGuardRelativeOnly = &urlProtocolGuard{
	allowlist: map[string]bool{},
	delegate:  &filterUrlByProtocolAttributePolicy{protocols: map[string]bool{}},
}

var urlStandardProtocols = stringSet("http", "https", "mailto")

// urlProtocolGuardForProtocols returns the guard that enforces the given
// allowlist, or the default guard if it is empty.
func urlProtocolGuardForProtocols(protocols map[string]bool) *urlProtocolGuard {
	if len(protocols) == 0 {
		return urlProtocolGuardNone
	}
	allowlist := copyStringSet(protocols)
	// The standard set has a checker that allocates nothing per URL.
	var delegate attributePolicy
	if equalStringSets(allowlist, urlStandardProtocols) {
		delegate = standardUrlAttributePolicyInstance
	} else {
		delegate = &filterUrlByProtocolAttributePolicy{protocols: allowlist}
	}
	return &urlProtocolGuard{allowlist: allowlist, delegate: delegate}
}

// newUrlProtocolGuard returns the guard for an allowlist, or the default guard
// when there is none.  An empty allowlist is explicit: it rejects every URL
// with a protocol and, unlike the default, does not yield to another factory's
// allowlist when factories are combined.
func newUrlProtocolGuard(allowlist map[string]bool) *urlProtocolGuard {
	if allowlist == nil {
		return urlProtocolGuardNone
	}
	if len(allowlist) == 0 {
		return urlProtocolGuardRelativeOnly
	}
	return urlProtocolGuardForProtocols(allowlist)
}

func (g *urlProtocolGuard) apply(elementName, attributeName, value string) (string, bool) {
	return g.delegate.apply(elementName, attributeName, value)
}

// joinKey identifies the URL protocol guard join strategy.
const urlProtocolGuardJoinStrategyKey = "org.owasp.html.UrlProtocolGuard$UrlProtocolGuardJoinStrategy"

func (g *urlProtocolGuard) joinKey() string {
	return urlProtocolGuardJoinStrategyKey
}

// joinGroup intersects the allowlists being joined; the default guard yields.
func (g *urlProtocolGuard) joinGroup(group []joinableAttributePolicy) attributePolicy {
	var allowed map[string]bool
	for _, p := range group {
		g := p.(*urlProtocolGuard)
		if g.allowlist == nil {
			continue
		}
		if allowed == nil {
			allowed = copyStringSet(g.allowlist)
		} else {
			for v := range allowed {
				if !g.allowlist[v] {
					delete(allowed, v)
				}
			}
		}
	}
	return newUrlProtocolGuard(allowed)
}

// filterUrlByProtocolAttributePolicy is a policy for attributes whose values
// are URLs that requires that the value have no protocol or have an allowed
// protocol.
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
type filterUrlByProtocolAttributePolicy struct {
	protocols map[string]bool
}

// newFilterUrlByProtocolAttributePolicy builds a policy for the given
// lower-case protocol names, without any trailing colon.
func newFilterUrlByProtocolAttributePolicy(protocols []string) *filterUrlByProtocolAttributePolicy {
	builder := map[string]bool{}
	for _, protocol := range protocols {
		builder[protocol] = true
	}
	return &filterUrlByProtocolAttributePolicy{protocols: builder}
}

func (p *filterUrlByProtocolAttributePolicy) apply(elementName, attributeName, value string) (string, bool) {
	url := stripHtmlSpaces(value)
	// When resolving against an HTTP(S) page, browsers treat backslashes as
	// slashes.  Each of these pairs introduces an authority: //, /\, \/, \\.
	if len(url) >= 2 &&
		isUrlSlash(url[0]) &&
		isUrlSlash(url[1]) &&
		!p.allowProtocolRelativeUrls() {
		return "", false
	}
protocolLoop:
	for i := 0; i < len(url); i++ {
		switch url[i] {
		case '/', '#', '?': // No protocol.
			break protocolLoop
		case ':':
			protocol := toLowerCase(url[:i])
			if !p.protocols[protocol] {
				return "", false
			}
			break protocolLoop
		}
	}
	return normalizeUri(url), true
}

func isUrlSlash(ch byte) bool {
	return ch == '/' || ch == '\\'
}

func (p *filterUrlByProtocolAttributePolicy) allowProtocolRelativeUrls() bool {
	return p.protocols["http"] && p.protocols["https"]
}

// normalizeUri percent encodes anything that looks like a colon, or a
// parenthesis.
func normalizeUri(s string) string {
	n := len(s)
	colonsIrrelevant := false
	for i := 0; i < n; {
		ch, size := decodeRuneAt(s, i)
		switch ch {
		case '/', '#', '?', ':':
			colonsIrrelevant = true
		case '(', ')', '{', '}':
			return normalizeUriFrom(s, i, colonsIrrelevant)
		case 0x0589, 0x05c3, 0x2236, 0xff1a:
			if !colonsIrrelevant {
				return normalizeUriFrom(s, i, false)
			}
		default:
			if ch <= 0x20 {
				return normalizeUriFrom(s, i, false)
			}
		}
		i += size
	}
	return s
}

// controlReplacements holds the replacements for control characters.
var controlReplacements = [33]string{
	"", "%01", "%02", "%03", "%04", "%05", "%06", "%07",
	"%08", "%09", "%0a", "%0b", "%0c", "%0d", "%0e", "%0f",
	"%10", "%11", "%12", "%13", "%14", "%15", "%16", "%17",
	"%18", "%19", "%1a", "%1b", "%1c", "%1d", "%1e", "%1f",
	"%20",
}

func normalizeUriFrom(s string, start int, colonsIrrelevant bool) string {
	n := len(s)
	sb := make([]byte, 0, n+16)
	pos := 0
	for i := start; i < n; {
		ch, size := decodeRuneAt(s, i)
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
				case 0x0589:
					repl = "%d6%89"
				case 0x05c3:
					repl = "%d7%83"
				case 0x2236:
					repl = "%e2%88%b6"
				case 0xff1a:
					repl = "%ef%bc%9a"
				}
			} else if ch <= 0x20 {
				if int(ch) < len(controlReplacements) {
					repl = controlReplacements[ch]
				}
			}
		}
		if repl != "" {
			sb = append(sb, s[pos:i]...)
			sb = append(sb, repl...)
			pos = i + size
		}
		i += size
	}
	sb = append(sb, s[pos:]...)
	return string(sb)
}

// standardUrlAttributePolicy is a URL checker optimized to avoid object
// allocation for the common case: http, https, mailto.
type standardUrlAttributePolicy struct{}

var standardUrlAttributePolicyInstance = standardUrlAttributePolicy{}

func (standardUrlAttributePolicy) apply(elementName, attributeName, value string) (string, bool) {
	url := stripHtmlSpaces(value)

protocolLoop:
	for i := 0; i < len(url); i++ {
		switch url[i] {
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
	v, ok := normalizeUri(url), true
	return v, ok
}

// srcsetAttributePolicy applies a URL policy to all URLs in a srcset attribute
// value.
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
type srcsetAttributePolicy struct {
	srcPolicy attributePolicy
}

func (p *srcsetAttributePolicy) apply(elementName, attributeName, value string) (string, bool) {
	var sb []byte

	i, n := 0, len(value)
	// Skip spaces.
	for i < n && isHtmlSpace(rune(value[i])) {
		i++
	}

	for i < n {
		// Find URL end.
		urlStart := i
		for i < n && !isHtmlSpace(rune(value[i])) {
			i++
		}
		urlEnd := i
		// Find metadata end.
		for i < n && isHtmlSpace(rune(value[i])) {
			i++
		}
		metadataStart := i
		if urlEnd < i { // Space required before metadata.
			floatEnd := skipValidFloatingPointNumber(value, i)
			if floatEnd >= 0 {
				i = floatEnd
				if i < n {
					// Skip over width specifier 'w', or pixel density specifier
					// 'x'.  We make this optional to support the <script srcset>
					// proposal.
					ch := rune(value[i]) | 32
					if 'a' <= ch && ch <= 'z' {
						i++
					}
				}
			}
		}
		metadataEnd := i

		if urlStart < urlEnd {
			if value[urlStart] == ',' || value[urlEnd-1] == ',' {
				// These introduce lexical ambiguity and are called out in the spec.
				return "", false
			}
			okUrl, ok := p.srcPolicy.apply(elementName, "src", value[urlStart:urlEnd])
			if ok && okUrl != "" {
				if len(sb) != 0 {
					sb = append(sb, " , "...)
				}
				sb = append(sb, stringsReplaceAll(okUrl, ",", "%2c")...)
				if metadataStart < metadataEnd {
					sb = append(sb, ' ')
					sb = append(sb, value[metadataStart:metadataEnd]...)
				}
			}
		}
		// Skip space before comma
		for i < n && isHtmlSpace(rune(value[i])) {
			i++
		}
		if i == n || value[i] != ',' {
			break
		}
		i++
		for i < n && isHtmlSpace(rune(value[i])) {
			i++
		}
	}

	if i < n || len(sb) == 0 { // Unexpected trailing content, or no URLs found.
		return "", false
	}
	return string(sb), true
}

// joinKey identifies the srcset join strategy.
const srcsetAttributePolicyJoinStrategyKey = "org.owasp.html.SrcsetAttributePolicy$SrcsetAttributePolicyJoinStrategy"

func (p *srcsetAttributePolicy) joinKey() string {
	return srcsetAttributePolicyJoinStrategyKey
}

func (p *srcsetAttributePolicy) joinGroup(group []joinableAttributePolicy) attributePolicy {
	var srcPolicies []attributePolicy
	for _, jp := range group {
		srcPolicies = append(srcPolicies, jp.(*srcsetAttributePolicy).srcPolicy)
	}
	return &srcsetAttributePolicy{srcPolicy: joinAttributePolicies(srcPolicies...)}
}

// PolicyFactory links a sanitizer to an output receiver, and provides a
// convenient Sanitize method and an And method to compose policies.
type PolicyFactory struct {
	policies           map[string]*elementAndAttributePolicies
	globalAttrPolicies map[string]attributePolicy
	textContainers     map[string]bool
	// disallowedTextContainers holds the elements in which text is disallowed,
	// from DisallowTextIn, whether the element is kept, renamed or dropped.
	// Disjoint from textContainers.
	disallowedTextContainers map[string]bool
	preprocessor             htmlStreamEventProcessor
	postprocessor            htmlStreamEventProcessor
}

// Preprocessor returns the processor that Sanitize applies before the policy.
func (f *PolicyFactory) Preprocessor() htmlStreamEventProcessor {
	return f.preprocessor
}

// Apply produces a sanitizer that emits tokens to out.
func (f *PolicyFactory) Apply(out htmlStreamEventReceiver) policy {
	return newElementAndAttributePolicyBasedSanitizerPolicy(
		f.postprocessor.wrap(out), f.policies, f.textContainers,
		f.disallowedTextContainers)
}

// ApplyWithListener produces a sanitizer that emits tokens to out and that
// notifies any listener of any dropped tags, attributes and text.
//
// Text the policy removes from a kept literal-content element is reported
// through the listener's DiscardedText with any out.  Content that out itself
// cannot render, such as a --> inside a kept script element, is reported only
// when out is a renderer, possibly behind decorators, since that is where the
// second decision to drop it is made; Sanitize always uses one.
func (f *PolicyFactory) ApplyWithListener(
	out htmlStreamEventReceiver, listener HtmlChangeListener, context interface{}) policy {
	if listener == nil {
		return f.Apply(out)
	}
	r := newHtmlChangeReporter(out, listener, context)
	r.setPolicy(f.Apply(r.getWrappedRenderer()))
	return r.getWrappedPolicy()
}

// Sanitize sanitizes a string of HTML.
func (f *PolicyFactory) Sanitize(html string) string {
	return f.SanitizeWithListener(html, nil, nil)
}

// SanitizeWithListener sanitizes a string of HTML and reports the names of
// rejected elements and attributes to listener, along with the rejected
// attributes' values and any content the policy or renderer could not emit.
func (f *PolicyFactory) SanitizeWithListener(html string, listener HtmlChangeListener, context interface{}) string {
	if html == "" {
		return ""
	}
	var out strings.Builder
	out.Grow(len(html))
	sanitizeWithPreprocessor(html,
		f.ApplyWithListener(newHtmlStreamRenderer(&out, nil), listener, context),
		f.preprocessor)
	return out.String()
}

// And produces a factory that allows the union of the grants, and intersects
// policies where they overlap on a particular granted attribute or element
// name.
//
// The guard a builder puts on URL attributes when it allowed no protocol is a
// default rather than a policy, so it yields here to the other factory's
// protocol allowlist; two allowlists intersect like any other overlapping
// policies.  A builder configured with AllowOnlyRelativeUrls instead supplies
// an explicit empty allowlist that continues to reject absolute URLs after
// composition.
func (f *PolicyFactory) And(other *PolicyFactory) *PolicyFactory {
	builder := map[string]*elementAndAttributePolicies{}
	// Merge this and other into a map of element names to attribute policies.
	for elName, p := range f.policies {
		q, ok := other.policies[elName]
		if ok {
			builder[elName] = p.and(q)
		} else {
			// Mix in any globals that are not already taken into account in this.
			builder[elName] = p.andGlobals(other.globalAttrPolicies)
		}
	}
	// Handle keys that are in other but not in this.
	for elName, p := range other.policies {
		if _, ok := f.policies[elName]; !ok {
			// Mix in any globals that are not already taken into account in this.
			builder[elName] = p.andGlobals(f.globalAttrPolicies)
		}
	}
	var allTextContainers map[string]bool
	switch {
	case containsAll(f.textContainers, other.textContainers):
		allTextContainers = f.textContainers
	case containsAll(other.textContainers, f.textContainers):
		allTextContainers = other.textContainers
	default:
		containerBuilder := map[string]bool{}
		for c := range f.textContainers {
			containerBuilder[c] = true
		}
		for c := range other.textContainers {
			containerBuilder[c] = true
		}
		allTextContainers = containerBuilder
	}
	// A DisallowTextIn from either factory carries over, unless the other
	// allows text in that element: grants union here as they do above, and the
	// two sets stay disjoint as they are in a single builder.
	disallowedBuilder := copyStringSet(f.disallowedTextContainers)
	for c := range other.disallowedTextContainers {
		disallowedBuilder[c] = true
	}
	for c := range allTextContainers {
		delete(disallowedBuilder, c)
	}
	var allGlobalAttrPolicies map[string]attributePolicy
	switch {
	case len(other.globalAttrPolicies) == 0:
		allGlobalAttrPolicies = f.globalAttrPolicies
	case len(f.globalAttrPolicies) == 0:
		allGlobalAttrPolicies = other.globalAttrPolicies
	default:
		ab := map[string]attributePolicy{}
		for attrName, policy := range f.globalAttrPolicies {
			ab[attrName] = joinAttributePolicies(policy, other.globalAttrPolicies[attrName])
		}
		for attrName, policy := range other.globalAttrPolicies {
			if _, ok := f.globalAttrPolicies[attrName]; !ok {
				ab[attrName] = policy
			}
		}
		allGlobalAttrPolicies = ab
	}
	return &PolicyFactory{
		policies:                 builder,
		textContainers:           allTextContainers,
		disallowedTextContainers: disallowedBuilder,
		globalAttrPolicies:       allGlobalAttrPolicies,
		preprocessor:             composeProcessors(f.preprocessor, other.preprocessor),
		postprocessor:            composeProcessors(f.postprocessor, other.postprocessor),
	}
}

// containsAll reports whether every element of sub is in super.
func containsAll(super, sub map[string]bool) bool {
	for k := range sub {
		if !super[k] {
			return false
		}
	}
	return true
}

// copyAttrPolicies copies a map of attribute policies.
func copyAttrPolicies(src map[string]attributePolicy) map[string]attributePolicy {
	out := make(map[string]attributePolicy, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

// copyElementPolicies copies a map of element policies.
func copyElementPolicies(src map[string]elementPolicy) map[string]elementPolicy {
	out := make(map[string]elementPolicy, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

// copyNestedAttrPolicies copies a map of per-element attribute policy maps.
func copyNestedAttrPolicies(src map[string]map[string]attributePolicy) map[string]map[string]attributePolicy {
	out := make(map[string]map[string]attributePolicy, len(src))
	for k, v := range src {
		inner := make(map[string]attributePolicy, len(v))
		for k2, v2 := range v {
			inner[k2] = v2
		}
		out[k] = inner
	}
	return out
}

// copyStringSet copies a set of strings.
func copyStringSet(src map[string]bool) map[string]bool {
	out := make(map[string]bool, len(src))
	for k := range src {
		out[k] = true
	}
	return out
}

// equalStringSets reports whether two sets hold the same strings.
func equalStringSets(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

// sortStrings sorts a slice of strings.
func sortStrings(s []string) {
	sort.Strings(s)
}

// stringsReplaceAll replaces every occurrence of old in s with repl.
func stringsReplaceAll(s, old, repl string) string {
	if old == "" {
		return s
	}
	if !strings.Contains(s, old) {
		return s
	}
	return strings.ReplaceAll(s, old, repl)
}
