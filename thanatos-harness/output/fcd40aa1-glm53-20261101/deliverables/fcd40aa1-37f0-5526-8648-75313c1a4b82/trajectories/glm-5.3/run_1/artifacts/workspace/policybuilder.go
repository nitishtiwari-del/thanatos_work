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

import (
	"errors"
	"regexp"
	"strings"
)

// This file holds the conveniences for configuring policies for a sanitizer.

// DefaultSkipTagIfEmpty holds the elements that are removed if they have no
// attributes.  Since img is in this set, by default, a policy will remove
// <img src=javascript:alert(1337)> because its URL is not allowed and it has
// no other attributes that would warrant it appearing in the output.
var DefaultSkipTagIfEmpty = []string{"a", "font", "img", "input", "span"}

// defaultSkipTagTagMapIfEmptyAttr maps each of DefaultSkipTagIfEmpty to the skip
// type the builder starts with.
var defaultSkipTagTagMapIfEmptyAttr = func() map[string]HtmlTagSkipType {
	m := map[string]HtmlTagSkipType{}
	for _, elementName := range DefaultSkipTagIfEmpty {
		m[elementName] = SkipTagByDefault
	}
	return m
}()

// DefaultRelsOnTargettedLinks holds the rel attribute values leaking information
// to the linked site, and prevents the linked page from redirecting your page
// to a phishing site when opened from a third-party link from your site.
var DefaultRelsOnTargettedLinks = []string{"noopener", "noreferrer"}

// defaultRelsOnTargettedLinksStr joins the default rels with a space.
const defaultRelsOnTargettedLinksStr = "noopener noreferrer"

// PolicyBuilder is a builder of policies: call its Allow* methods to turn on
// tags, attributes and other processing modes, and finish with ToFactory.
//
// Throughout this type, several rules hold:
//
// Everything is denied by default.  There are Disallow* methods, but those
// reverse allows instead of rolling back overly permissive defaults.
//
// The order of allows and disallows does not matter.  Disallows trump allows
// whether they occur before or after them.  The only method that needs to be
// called in a particular place is Build.
//
// Element and attribute policies are applied in the following order: element
// specific attribute policy, global attribute policy, element policy.  Element
// policies come last so they can observe all the post-processed attributes, and
// so they can add attributes that are exempt from attribute policies.  Element
// specific policies go first, so they can normalize content to a form that
// might be acceptable to a more simplistic global policy.
//
// A PolicyBuilder is not safe for concurrent use: confine it to the goroutine
// configuring it.  The PolicyFactory it produces is immutable and safe to
// share.
type PolicyBuilder struct {
	elPolicies          map[string]ElementPolicy
	attrPolicies        map[string]map[string]AttributePolicy
	globalAttrPolicies  map[string]AttributePolicy
	allowedProtocols    map[string]struct{}
	onlyRelativeUrls    bool
	skipIssueTagMap     map[string]HtmlTagSkipType
	textContainers      map[string]bool
	postprocessor       EventProcessor
	preprocessor        EventProcessor
	stylingPolicySchema CssSchema
	// True when stylingPolicySchema was installed by
	// AllowAttributes("style").Globally() rather than chosen by the caller, so an
	// explicit AllowStyling may replace it.
	stylingPolicySchemaIsImplicit bool
	styleUrlPolicy                AttributePolicy
	extraRelsForLinks             *orderedStringSet
	skipRelsForLinks              map[string]struct{}
	compiledState                 *builderCompiledState
}

// orderedStringSet is a set of strings that remembers insertion order.
type orderedStringSet struct {
	elements []string
}

// add inserts e, reporting whether it was new.
func (s *orderedStringSet) add(e string) bool {
	for _, existing := range s.elements {
		if existing == e {
			return false
		}
	}
	s.elements = append(s.elements, e)
	return true
}

// contains reports whether e is in the set.
func (s *orderedStringSet) contains(e string) bool {
	for _, existing := range s.elements {
		if existing == e {
			return true
		}
	}
	return false
}

// remove takes e out of the set.
func (s *orderedStringSet) remove(e string) {
	for i, existing := range s.elements {
		if existing == e {
			s.elements = append(s.elements[:i], s.elements[i+1:]...)
			return
		}
	}
}

// asSet returns the elements as a set.
func (s *orderedStringSet) asSet() map[string]struct{} {
	out := make(map[string]struct{}, len(s.elements))
	for _, e := range s.elements {
		out[e] = struct{}{}
	}
	return out
}

// NewPolicyBuilder returns a builder with no allows yet.
func NewPolicyBuilder() *PolicyBuilder {
	return &PolicyBuilder{
		elPolicies:         map[string]ElementPolicy{},
		attrPolicies:       map[string]map[string]AttributePolicy{},
		globalAttrPolicies: map[string]AttributePolicy{},
		allowedProtocols:   map[string]struct{}{},
		skipIssueTagMap: func() map[string]HtmlTagSkipType {
			m := map[string]HtmlTagSkipType{}
			for k, v := range defaultSkipTagTagMapIfEmptyAttr {
				m[k] = v
			}
			return m
		}(),
		textContainers: map[string]bool{},
		postprocessor:  Processors.Identity,
		preprocessor:   Processors.Identity,
		styleUrlPolicy: RejectAllAttributePolicy,
	}
}

// AllowElements allows the named elements.
func (b *PolicyBuilder) AllowElements(elementNames ...string) *PolicyBuilder {
	return b.AllowElementsWith(IdentityElementPolicy, elementNames...)
}

// DisallowElements disallows the named elements.  Elements are disallowed by
// default, so there is no need to disallow elements, unless you are making an
// exception based on an earlier allow.
func (b *PolicyBuilder) DisallowElements(elementNames ...string) *PolicyBuilder {
	return b.AllowElementsWith(RejectAllElementPolicy, elementNames...)
}

// AllowElementsWith allows the given elements with the given policy.
//
// Whether text may appear inside an element the policy renames follows the name
// given here, which AllowTextIn and DisallowTextIn take as well, not the name
// the policy returns: a policy that turns span into div keeps the text of the
// span whether or not div is allowed in its own right.  The one exception is a
// rename into an element whose content a browser reads literally, such as style
// or script, which keeps text only if that name was also passed to AllowTextIn,
// as it would have to be if written.  A void element renamed to one that is not
// void, such as br to span, is closed at once, since no close tag will come for
// it.
//
// policy may remove or add attributes, change the element name, or deny the
// element.
func (b *PolicyBuilder) AllowElementsWith(
	policy ElementPolicy, elementNames ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		elementName = canonicalElementName(elementName)
		newPolicy := JoinElementPolicies(b.elPolicies[elementName], policy)
		// Don't remove if newPolicy is the always reject policy since we want
		// that to infect later allowElement calls for this particular element
		// name.  rejects should have higher priority than allows.
		b.elPolicies[elementName] = newPolicy
		// An allowed element that can hold text is a text container unless told
		// otherwise.  A rejected element grants nothing, so it is not recorded as
		// one: under PolicyFactory.And, that record would cancel a
		// DisallowTextIn for the same element in the other factory.
		if !elemPolicyEquals(newPolicy, RejectAllElementPolicy) {
			if _, seen := b.textContainers[elementName]; !seen {
				if tables.canContainPlainText(tables.indexForName(elementName)) {
					b.textContainers[elementName] = true
				}
			}
		}
	}
	return b
}

// AllowCommonInlineFormattingElements allows a number of common formatting
// elements.
func (b *PolicyBuilder) AllowCommonInlineFormattingElements() *PolicyBuilder {
	return b.AllowElements(
		"b", "i", "font", "s", "u", "o", "sup", "sub", "ins", "del", "strong",
		"strike", "tt", "code", "big", "small", "br", "span", "em")
}

// AllowCommonBlockElements allows a number of common block elements.
func (b *PolicyBuilder) AllowCommonBlockElements() *PolicyBuilder {
	return b.AllowElements(
		"p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "ul", "ol", "li",
		"blockquote")
}

// AllowTextIn allows text content in the named elements.  By default, text
// content is allowed in any AllowElements allowed element that can contain
// character data per the HTML5 spec, but text content is not allowed by
// default in elements that contain content of other kinds (like JavaScript in
// script elements).
//
// To write a policy that whitelists script or style elements, first
// AllowTextIn("script").
//
// Security note: this method allows the element's text through as text; it does
// not vet that text.  In particular, allowing text in style does not run the
// stylesheet through a CssSchema: the schema guards the style attribute, so a
// rule like a { background: url(javascript:alert(1)) } inside a style element
// survives untouched, as does any selector that restyles the surrounding page.
// The same goes for script, where the text is script source.  If you allow text
// in either element and the input is untrusted, vet that text yourself, for
// example with a WithPreprocessor pre-processor that parses and rewrites it.
func (b *PolicyBuilder) AllowTextIn(elementNames ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		b.textContainers[canonicalElementName(elementName)] = true
	}
	return b
}

// DisallowTextIn disallows text in elements with the given name.
//
// This is useful when an element contains text that is not meant to be
// displayed to the end-user.  Typically these elements are styled display:none
// in browsers' default stylesheets, or, like template contain text nodes that
// are eventually for human consumption, but which are created in a separate
// document fragment.
//
// This applies to the element as the author wrote it, whether the policy keeps
// it, renames it or drops it.  With both DisallowElements("template") and
// DisallowTextIn("template") in effect, <template>hidden</template> contributes
// nothing to the output, where dropping the element alone would leave hidden
// behind as bare text.
//
// Text belongs to the nearest enclosing element that survives the policy, so
// this does not reach text inside a nested element that survives:
// <template><p>shown</p></template> keeps shown if <p> is allowed and kept.  It
// is not a way to drop an element together with everything inside it.
func (b *PolicyBuilder) DisallowTextIn(elementNames ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		b.textContainers[canonicalElementName(elementName)] = false
	}
	return b
}

// AllowWithoutAttributes allows the named elements, assuming they are allowed, to
// appear without attributes.
func (b *PolicyBuilder) AllowWithoutAttributes(elementNames ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		b.skipIssueTagMap[canonicalElementName(elementName)] = DoNotSkipTag
	}
	return b
}

// DisallowWithoutAttributes disallows the given elements from appearing without
// attributes.
func (b *PolicyBuilder) DisallowWithoutAttributes(elementNames ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		b.skipIssueTagMap[canonicalElementName(elementName)] = SkipTag
	}
	return b
}

// AllowAttributes returns an object that lets you associate policies with the
// given attributes, and allow them globally or on specific elements.
func (b *PolicyBuilder) AllowAttributes(attributeNames ...string) *AttributeBuilder {
	names := make([]string, 0, len(attributeNames))
	for _, attributeName := range attributeNames {
		names = append(names, canonicalAttributeName(attributeName))
	}
	return &AttributeBuilder{builder: b, attributeNames: names,
		policy: IdentityAttributePolicy}
}

// DisallowAttributes reverses an earlier AllowAttributes allow.
//
// For this to have an effect you must call at least one of Globally and
// OnElements.  Attributes are disallowed by default, so there is no need to call
// this with a laundry list of attribute/element pairs.
//
// This rejects the attribute whatever its value, and a Matching call on the
// returned builder has no effect: rejecting everything and then narrowing to the
// values that match still rejects everything.  To keep an attribute except where
// its value matches, allow it with a policy that excludes those values instead.
func (b *PolicyBuilder) DisallowAttributes(attributeNames ...string) *AttributeBuilder {
	return b.AllowAttributes(attributeNames...).
		Matching(RejectAllAttributePolicy)
}

// allowAttributesGlobally allows attributes with the given policy on any
// element.
func (b *PolicyBuilder) allowAttributesGlobally(
	policy AttributePolicy, attributeNames []string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, attributeName := range attributeNames {
		// We reinterpret the identity policy later via policy joining since its the
		// default passed from the policy-less method, but we don't do anything here
		// since we don't know until ToFactory is called whether the policy author
		// wants to allow certain URL protocols or wants to deal with styles.
		oldPolicy := b.globalAttrPolicies[attributeName]
		b.globalAttrPolicies[attributeName] =
			JoinAttributePolicies(oldPolicy, policy)
	}
	return b
}

// allowAttributesOnElements allows attributes with the given policy on the
// given elements.
func (b *PolicyBuilder) allowAttributesOnElements(
	policy AttributePolicy, attributeNames, elementNames []string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		policies, ok := b.attrPolicies[elementName]
		if !ok {
			policies = map[string]AttributePolicy{}
			b.attrPolicies[elementName] = policies
		}
		for _, attributeName := range attributeNames {
			policies[attributeName] = JoinAttributePolicies(
				policies[attributeName], policy)
		}
	}
	return b
}

// RequireRelNofollowOnLinks adds rel=nofollow to links.
func (b *PolicyBuilder) RequireRelNofollowOnLinks() *PolicyBuilder {
	if _, err := b.RequireRelsOnLinks("nofollow"); err != nil {
		// A fixed value cannot fail.
		panic(err)
	}
	return b
}

// RequireRelsOnLinks adds rel="..." to <a href="..."> tags beyond those in
// DefaultRelsOnTargettedLinks.
func (b *PolicyBuilder) RequireRelsOnLinks(
	linkValues ...string) (*PolicyBuilder, error) {
	b.invalidateCompiledState()
	if b.extraRelsForLinks == nil {
		b.extraRelsForLinks = &orderedStringSet{}
	}
	for _, linkValue := range linkValues {
		linkValue = canonicalKeywordAttributeValue(linkValue)
		if containsHTMLSpace(linkValue) {
			return nil, errors.New(
				"spaces in input.  use f(\"foo\", \"bar\") not f(\"foo bar\")")
		}
		b.extraRelsForLinks.add(linkValue)
	}
	if b.skipRelsForLinks != nil {
		for _, skipped := range b.extraRelsForLinks.elements {
			delete(b.skipRelsForLinks, skipped)
		}
	}
	return b, nil
}

// SkipRelsOnLinks opts out of some of the DefaultRelsOnTargettedLinks from being
// added to links, and reverses previous calls to RequireRelsOnLinks with the
// given link values.
func (b *PolicyBuilder) SkipRelsOnLinks(
	linkValues ...string) (*PolicyBuilder, error) {
	b.invalidateCompiledState()
	if b.skipRelsForLinks == nil {
		b.skipRelsForLinks = map[string]struct{}{}
	}
	for _, linkValue := range linkValues {
		linkValue = canonicalKeywordAttributeValue(linkValue)
		if containsHTMLSpace(linkValue) {
			return nil, errors.New(
				"spaces in input.  use f(\"foo\", \"bar\") not f(\"foo bar\")")
		}
		b.skipRelsForLinks[linkValue] = struct{}{}
	}
	if b.extraRelsForLinks != nil {
		for skipped := range b.skipRelsForLinks {
			b.extraRelsForLinks.remove(skipped)
		}
	}
	return b, nil
}

// AllowUrlProtocols adds to the set of protocols that are allowed in URL
// attributes.  For each URL attribute that is allowed, we further constrain it
// by only allowing the value through if it specifies no protocol, or if it
// specifies one in the allowedProtocols white-list.  This is done regardless of
// whether any protocols have been allowed, so allowing the attribute href
// globally with the identity policy but not white-listing any protocols,
// effectively disallows the href attribute globally.
//
// That default is not itself an allowlist, and PolicyFactory.And treats it
// differently from one.  A factory that allowed no protocol, combined with one
// that did, defers to it, so the combination allows the protocols the other
// factory allowed.  Two factories that each allowed some protocols together
// allow only those both allowed.  Use AllowOnlyRelativeUrls when this builder
// should continue to reject every URL with a protocol after it is combined with
// another factory.
//
// The guard runs after any policies attached to the attribute with Matching, and
// after the policy given to AllowUrlsInStyles, so it vets the value they
// produce.  They in turn see the value before the guard has vetted or
// normalized it, so a policy that rewrites URLs must vet the protocol itself.
//
// Do not allow any *script such as javascript protocols if you might use this
// policy with untrusted code.
func (b *PolicyBuilder) AllowUrlProtocols(protocols ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	// If there is at least one allowed protocol, then allow URLs and add a
	// filter that checks href and src values.
	// Do not allow href and srcs through otherwise, and only allow on images
	// and links.
	for _, protocol := range protocols {
		b.allowedProtocols[toLowerCase(protocol)] = struct{}{}
	}
	return b
}

// AllowOnlyRelativeUrls restricts URL values to relative URLs.  A relative URL
// here has neither a protocol nor an authority, so values such as path, /path,
// ?query, and #fragment are allowed, while https://example.org/ and the
// protocol-relative //example.org/ are rejected.  Browsers treat backslashes as
// slashes when resolving against an HTTP(S) page, so equivalent authority
// spellings such as \\example.org/ are rejected too.
//
// Unlike the default guard used when AllowUrlProtocols was never called, this is
// an explicit restriction.  It continues to reject every URL with a protocol
// when the resulting factory is combined with another factory by And.  Use this on
// a restrictive builder that previously relied on its empty protocol set to
// narrow another factory during composition.
//
// This restriction takes precedence over calls to AllowUrlProtocols, regardless
// of call order.  It does not itself allow any URL attribute or URLs in styles,
// and it reaches only those this builder allows: And unions grants, so a URL
// attribute that only the other factory allows keeps that factory's protocols.
func (b *PolicyBuilder) AllowOnlyRelativeUrls() *PolicyBuilder {
	b.invalidateCompiledState()
	b.onlyRelativeUrls = true
	return b
}

// DisallowUrlProtocols reverses a decision made by AllowUrlProtocols.  Unless
// AllowOnlyRelativeUrls was called, removing every allowed protocol makes the
// builder use the default guard that yields to another factory's allowlist
// during And.
func (b *PolicyBuilder) DisallowUrlProtocols(protocols ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, protocol := range protocols {
		delete(b.allowedProtocols, toLowerCase(protocol))
	}
	return b
}

// AllowStandardUrlProtocols is a canned URL protocol policy that allows http,
// https, and mailto.
func (b *PolicyBuilder) AllowStandardUrlProtocols() *PolicyBuilder {
	return b.AllowUrlProtocols("http", "https", "mailto")
}

// AllowStyling converts style="<CSS>" to sanitized CSS which allows color,
// font-size, type-face, and other styling using the default schema; but which
// does not allow content to escape its clipping context.
//
// "Does not allow content to escape its clipping context" is the reason
// CssDefaultSchema withholds every property that changes how an element takes
// part in page layout: display, position, float, clear, overflow, z-index,
// opacity, visibility, the offsets, and the flexbox, grid and transform
// families.  A style attribute can restyle content, but it cannot reposition
// it, lay something over the top of it, or hide it.  Note that this excludes
// display:block just as it excludes display:none -- the whole property is
// withheld, not a few values.
//
// A policy that needs layout control can opt in with CssSchemaUnion, which is
// the supported way to widen the default schema.
func (b *PolicyBuilder) AllowStyling() (*PolicyBuilder, error) {
	return b.AllowStylingWithSchema(CssDefaultSchema)
}

// AllowStylingWithSchema converts style="<CSS>" to sanitized CSS which allows
// color, font-size, type-face, and other styling using the given schema.
//
// Naming a schema here replaces the default that AllowAttributes("style")
// .Globally() installs, in either order, so a schema narrower than
// CssDefaultSchema stays narrow.  Calling this more than once with a schema of
// your own combines them with CssSchemaUnion, which throws if two of them
// define the same property differently; use CssSchemaWithOverrides to say which
// definition wins.
func (b *PolicyBuilder) AllowStylingWithSchema(
	whitelist CssSchema) (*PolicyBuilder, error) {
	b.invalidateCompiledState()

	// An implicit schema is the default that AllowAttributes("style").Globally()
	// installs so that styling is sanitized at all.  A caller naming a schema is
	// choosing one, not adding to that default, so it replaces it.  Unioning
	// instead would silently hand back the default to a caller who asked for
	// something narrower.  Two explicit calls still union, which is the documented
	// way to combine schemas.
	if !cssSchemaIsSet(b.stylingPolicySchema) || b.stylingPolicySchemaIsImplicit {
		b.stylingPolicySchema = whitelist
	} else {
		joined, err := CssSchemaUnion(b.stylingPolicySchema, whitelist)
		if err != nil {
			return nil, err
		}
		b.stylingPolicySchema = joined
	}
	b.stylingPolicySchemaIsImplicit = false

	// Allow the style attribute, and then we will fix it up later.  This allows
	// us to attach the final URL policy to the style attribute policy, while still
	// not allowing styles when AllowStyling is followed by a call to
	// DisallowAttributes("style").Globally().
	return b.allowAttributesGlobally(
		IdentityAttributePolicy, []string{"style"}), nil
}

// AllowUrlsInStyles allows URLs in CSS styles.  For example,
// <span style="background-image: url(http://example.com/image.png)">.
//
// URLs in CSS are typically loaded without user-interaction, the way links are,
// so a greater degree of scrutiny is warranted.
//
// This method only narrows what is allowed; it cannot widen it.  A URL has to
// clear both the policy given here and the protocol guard built from
// AllowUrlProtocols, in that order.  The policy runs first, so it sees each URL
// before the guard has vetted or normalized it and can be handed a javascript:
// URL the builder never allowed.  That is harmless for a policy that only accepts
// or rejects, since the guard still rejects the URL afterwards, but a policy
// that rewrites URLs must vet the protocol itself, as Matching describes.
//
// If AllowUrlProtocols was never called, the guard rejects every URL that names
// a protocol whatever this policy said about it, so AllowUrlsInStyles on its own
// admits only relative URLs.  Pair it with an AllowUrlProtocols call.
//
// newStyleUrlPolicy receives each URL from the CSS before the protocol guard
// does, and may return ok=false to veto the URL, or the URL to use.  URLs are
// reported to it as content in an img src=... element.
func (b *PolicyBuilder) AllowUrlsInStyles(
	newStyleUrlPolicy AttributePolicy) *PolicyBuilder {
	b.invalidateCompiledState()
	b.styleUrlPolicy = newStyleUrlPolicy
	return b
}

// WithPreprocessor inserts a pre-processor into the pipeline between the lexer
// and the policy.  Pre-processors receive HTML events before the policy, so the
// policy will be applied to anything they add.  Pre-processors are not in the
// trusted computing base since they cannot bypass the policy.
func (b *PolicyBuilder) WithPreprocessor(pp EventProcessor) *PolicyBuilder {
	b.preprocessor = ComposeProcessors(b.preprocessor, pp)
	return b
}

// WithPostprocessor inserts a post-processor into the pipeline between the
// policy and the output sink.  Post-processors can insert events into the
// stream that are not vetted by the policy, so they are in the trusted computing
// base.
//
// Try doing what you want with a pre-processor instead of a post-processor but
// if you're thinking of doing search/replace on a sanitized string, then
// definitely use either a pre or post-processor instead.
func (b *PolicyBuilder) WithPostprocessor(pp EventProcessor) *PolicyBuilder {
	b.postprocessor = ComposeProcessors(b.postprocessor, pp)
	return b
}

// attributeGuardMaker produces a guard for an HTML attribute that needs extra
// handling on top of any policy-author-supplied custom attribute policy.
type attributeGuardMaker func(
	urlAttributePolicy, styleUrlPolicy AttributePolicy,
	cssSchema CssSchema, schemaIsSet bool) AttributePolicy

// attributeGuards maps attribute names that need extra handling to producers of
// those guards.
var attributeGuards = func() map[string]attributeGuardMaker {
	guards := map[string]attributeGuardMaker{}
	// For each URL attribute that is allowed, we further constrain it by only
	// allowing the value through if it specifies no protocol, or if it specifies
	// one in the allowedProtocols white-list.
	// This is done regardless of whether any protocols have been allowed, so
	// allowing the attribute href globally with the identity policy but not
	// white-listing any protocols, effectively disallows the href attribute
	// globally.
	identityGuard := func(urlAttributePolicy, _ AttributePolicy, _ CssSchema, _ bool) AttributePolicy {
		return urlAttributePolicy
	}
	for _, urlAttributeName := range []string{
		"action", "archive", "background", "cite", "classid", "codebase", "data",
		"dsync", "formaction", "href", "icon", "longdesc", "manifest", "poster",
		"profile", "src", "usemap",
	} {
		guards[urlAttributeName] = identityGuard
	}
	guards["style"] = func(urlAttributePolicy, styleUrlPolicy AttributePolicy, cssSchema CssSchema, schemaIsSet bool) AttributePolicy {
		if !schemaIsSet {
			return nil
		}
		return newStylingPolicy(cssSchema, newURLPolicyRewriter(
			JoinAttributePolicies(styleUrlPolicy, urlAttributePolicy)))
	}
	guards["srcset"] = func(urlAttributePolicy, _ AttributePolicy, _ CssSchema, _ bool) AttributePolicy {
		return NewSrcsetAttributePolicy(urlAttributePolicy)
	}
	return guards
}()

// Build produces a policy based on the allow and disallow calls previously made.
//
// out receives calls to open only tags allowed by previous calls to this object.
// Typically a StreamRenderer.
func (b *PolicyBuilder) Build(out EventReceiver) Policy {
	return b.ToFactory().Apply(out)
}

// BuildWithListener produces a policy based on the allow and disallow calls
// previously made, and notifies listener of dropped tags, attributes and text so
// that intrusion detection systems can be alerted to questionable HTML.
//
// context is the value passed with alerts.  This can be used to let the listener
// know from which connection or request the questionable HTML was received.
func (b *PolicyBuilder) BuildWithListener(
	out EventReceiver, listener ChangeListener, context interface{}) Policy {
	return b.ToFactory().ApplyWithListener(out, listener, context)
}

// ToFactory produces a factory that can be reused to create many different
// policies each backed by a different output channel.
func (b *PolicyBuilder) ToFactory() *PolicyFactory {
	var textContainerSetBuilder []string
	var disallowedTextContainerSetBuilder []string
	// A map iterates in no particular order, so the builder sorts the element
	// names to keep the two sets stable from run to run.
	textContainerNames := make([]string, 0, len(b.textContainers))
	for elementName := range b.textContainers {
		textContainerNames = append(textContainerNames, elementName)
	}
	sortStrings(textContainerNames)
	for _, elementName := range textContainerNames {
		if b.textContainers[elementName] {
			textContainerSetBuilder = append(textContainerSetBuilder, elementName)
		} else {
			disallowedTextContainerSetBuilder = append(
				disallowedTextContainerSetBuilder, elementName)
		}
	}
	compiled := b.compilePolicies()

	return NewPolicyFactory(
		compiled.compiledPolicies,
		stringSet(textContainerSetBuilder...),
		stringSet(disallowedTextContainerSetBuilder...),
		compiled.globalAttrPolicies,
		b.preprocessor, b.postprocessor)
}

// builderCompiledState caches the compiled policies of a builder.
type builderCompiledState struct {
	globalAttrPolicies map[string]AttributePolicy
	compiledPolicies   map[string]*ElementAndAttributePolicies
}

// invalidateCompiledState signals that any compiled policy is out of date.
func (b *PolicyBuilder) invalidateCompiledState() {
	b.compiledState = nil
}

// compilePolicies copies the builder's maps and normalizes them into the form
// the sanitizer policy consumes.
func (b *PolicyBuilder) compilePolicies() *builderCompiledState {
	if b.compiledState != nil {
		return b.compiledState
	}

	// Copy maps before normalizing in case builder is reused.
	elPolicies := map[string]ElementPolicy{}
	for k, v := range b.elPolicies {
		elPolicies[k] = v
	}
	attrPolicies := map[string]map[string]AttributePolicy{}
	for el, policies := range b.attrPolicies {
		copied := map[string]AttributePolicy{}
		for k, v := range policies {
			copied[k] = v
		}
		attrPolicies[el] = copied
	}
	globalAttrPolicies := map[string]AttributePolicy{}
	for k, v := range b.globalAttrPolicies {
		globalAttrPolicies[k] = v
	}
	allowedProtocols := make(map[string]struct{}, len(b.allowedProtocols))
	for k := range b.allowedProtocols {
		allowedProtocols[k] = struct{}{}
	}

	// Implement requireRelsOnLinks and skipRelsOnLinks.
	if linkPolicy, ok := elPolicies["a"]; ok {
		var extra []string
		if b.extraRelsForLinks != nil {
			extra = b.extraRelsForLinks.elements
		}
		var skip map[string]struct{}
		if b.skipRelsForLinks != nil {
			skip = b.skipRelsForLinks
		} else {
			skip = map[string]struct{}{}
		}
		relsOnLinksPolicy := newRelsOnLinksPolicy(extra, skip)
		elPolicies["a"] = JoinElementPolicies(linkPolicy, relsOnLinksPolicy)
	}

	// Add guards on top of any custom policies.
	urlAttributePolicy := urlProtocolGuardForProtocols(allowedProtocols)
	if b.onlyRelativeUrls {
		urlAttributePolicy = urlProtocolGuardRelativeOnly
	}

	toGuard := map[string]struct{}{}
	for attributeName := range attributeGuards {
		toGuard[attributeName] = struct{}{}
	}
	for attributeName, makeGuard := range attributeGuards {
		if _, ok := globalAttrPolicies[attributeName]; ok {
			delete(toGuard, attributeName)
			guard := makeGuard(
				urlAttributePolicy, b.styleUrlPolicy, b.stylingPolicySchema,
				cssSchemaIsSet(b.stylingPolicySchema))
			if guard != nil {
				globalAttrPolicies[attributeName] = JoinAttributePolicies(
					guard, globalAttrPolicies[attributeName])
			}
		}
	}
	// Implement guards not implemented on global policies in the per-element
	// policy maps.
	for _, policies := range attrPolicies {
		for attributeName := range toGuard {
			if _, ok := policies[attributeName]; ok {
				guard := attributeGuards[attributeName](
					urlAttributePolicy, b.styleUrlPolicy, b.stylingPolicySchema,
					cssSchemaIsSet(b.stylingPolicySchema))
				if guard != nil {
					policies[attributeName] = JoinAttributePolicies(
						guard, policies[attributeName])
				}
			}
		}
	}

	policiesBuilder := map[string]*ElementAndAttributePolicies{}
	for elementName, elPolicy := range elPolicies {
		if elemPolicyEquals(elPolicy, RejectAllElementPolicy) {
			continue
		}

		elAttrPolicies, ok := attrPolicies[elementName]
		if !ok {
			elAttrPolicies = map[string]AttributePolicy{}
		}

		attrsBuilder := map[string]AttributePolicy{}

		for attributeName, policy := range elAttrPolicies {
			// Handled below so we don't end up putting the same key into the map
			// twice.
			if _, ok := globalAttrPolicies[attributeName]; ok {
				continue
			}
			if !attrPolicyEquals(policy, RejectAllAttributePolicy) {
				attrsBuilder[attributeName] = policy
			}
		}
		for attributeName, policy := range globalAttrPolicies {
			joined := JoinAttributePolicies(
				elAttrPolicies[attributeName], policy)
			if !attrPolicyEquals(joined, RejectAllAttributePolicy) {
				attrsBuilder[attributeName] = joined
			}
		}

		policiesBuilder[elementName] = NewElementAndAttributePolicies(
			elementName, elPolicy, attrsBuilder, b.getHtmlTagSkipType(elementName))
	}
	b.compiledState = &builderCompiledState{
		globalAttrPolicies: globalAttrPolicies,
		compiledPolicies:   policiesBuilder,
	}
	return b.compiledState
}

// getHtmlTagSkipType returns the skip type an element starts with.
func (b *PolicyBuilder) getHtmlTagSkipType(elementName string) HtmlTagSkipType {
	htmlTagSkipTagType, ok := b.skipIssueTagMap[elementName]
	if !ok {
		if _, isDefault := defaultSkipTagTagMapIfEmptyAttr[elementName]; isDefault {
			return SkipTagByDefault
		}
		return DoNotSkipTagByDefault
	}
	return htmlTagSkipTagType
}

// AttributeBuilder builds the relationship between attributes, the values that
// they may have, and the elements on which they may appear.
type AttributeBuilder struct {
	builder        *PolicyBuilder
	attributeNames []string
	policy         AttributePolicy
}

// Matching filters and/or transforms the attribute values allowed by later
// Allow* calls.  Multiple calls to Matching are combined so that the policies
// receive the value in order, each seeing the value after any transformation by
// a previous policy.
//
// On a URL attribute such as href or src, the protocol guard built from
// AllowUrlProtocols runs after the policies given here and vets what they
// produce.  The first policy therefore sees the value as written, after entity
// decoding but before the guard trims surrounding whitespace and
// percent-encodes parentheses and control characters, so a pattern should match
// the value as written; one that expects the normalized form rejects the raw one,
// which fails closed.  The policies also run before the guard has rejected
// anything, so a policy can be handed javascript:alert(1) even though the
// builder allowed no such protocol.  That is harmless for a policy that only
// accepts or rejects, since the guard still rejects the value afterwards, but a
// policy that rewrites one URL into another, such as a redirector or proxy that
// returns "https://example.com/go?u=" + value, would hand the guard an https: URL
// that carries the unvetted one to the redirector.  Such a policy should vet the
// protocol itself first, for example by putting a
// FilterUrlByProtocolAttributePolicy ahead of it.
//
// Since the combination fails as soon as one policy rejects, this has no effect
// on a builder from DisallowAttributes, which already rejects every value.  See
// that method for how to reject only some.
func (a *AttributeBuilder) Matching(attrPolicy AttributePolicy) *AttributeBuilder {
	a.policy = JoinAttributePolicies(a.policy, attrPolicy)
	return a
}

// MatchingPattern restricts the values allowed by later Allow* calls to those
// the pattern matches whole, as the original's java.util.regex patterns do: the
// policy accepts the value it was given when the whole of it matches, and
// rejects it otherwise.  A pattern written for the original may need rewriting
// for Go's syntax, as MatchingPattern does not understand \Q..\E or possessive
// quantifiers, and the original's \s includes the vertical tab.
func (a *AttributeBuilder) MatchingPattern(re *regexp.Regexp) *AttributeBuilder {
	return a.Matching(attrPolicyFunc(
		func(elementName, attributeName, value string) (string, bool) {
			if re.MatchString(value) {
				return value, true
			}
			return "", false
		}))
}

// MatchingValues restricts the values allowed by later Allow* calls to those
// supplied.  Multiple calls to MatchingValues are combined to restrict to the
// intersection of possible matched values.
//
// When ignoreCase is true the attribute value is lower-cased before it is looked
// up but allowedValues is used as given, so the allowed values must already be
// lower-case; one that is not can never match.
func (a *AttributeBuilder) MatchingValues(
	ignoreCase bool, allowedValues ...string) *AttributeBuilder {
	allowed := make(map[string]struct{}, len(allowedValues))
	for _, v := range allowedValues {
		allowed[v] = struct{}{}
	}
	return a.Matching(attrPolicyFunc(
		func(elementName, attributeName, uncanonValue string) (string, bool) {
			value := uncanonValue
			if ignoreCase {
				value = toLowerCase(value)
			}
			if _, ok := allowed[value]; ok {
				return value, true
			}
			return "", false
		}))
}

// attrPolicyFunc adapts a function to an AttributePolicy.
type attrPolicyFunc func(elementName, attributeName, value string) (string, bool)

// Apply calls f.
func (f attrPolicyFunc) Apply(elementName, attributeName, value string) (string, bool) {
	return f(elementName, attributeName, value)
}

// Globally allows the given attributes on any elements but filters the
// attributes' values based on previous calls to Matching.  Global attribute
// policies are applied after element specific policies.  Be careful of using
// this with attributes like type which have different meanings on different
// attributes.  Also be careful of allowing globally attributes like href which
// can have more far-reaching effects on tags like base and link than on a because
// in the former, they have an effect without user interaction and can change the
// behavior of the current page.
func (a *AttributeBuilder) Globally() *PolicyBuilder {
	for _, attributeName := range a.attributeNames {
		if attributeName == "style" {
			// Make sure styling is sanitized rather than passed through, but do not
			// overrule a schema the caller named, in either order.
			if !cssSchemaIsSet(a.builder.stylingPolicySchema) {
				a.builder.allowStylingImplicitly()
			}
		}
	}
	return a.builder.allowAttributesGlobally(a.policy, a.attributeNames)
}

// allowStylingImplicitly installs the default styling schema and marks it
// implicit, so that a schema the caller names later replaces it rather than
// unioning with it.
//
// The caller has checked that no schema is set, so the default cannot conflict
// with one, which is why this takes no error.
func (b *PolicyBuilder) allowStylingImplicitly() {
	b.invalidateCompiledState()
	b.stylingPolicySchema = CssDefaultSchema
	b.stylingPolicySchemaIsImplicit = true
	b.allowAttributesGlobally(IdentityAttributePolicy, []string{"style"})
}

// OnElements allows the named attributes on the given elements but filters the
// attributes' values based on previous calls to Matching.
func (a *AttributeBuilder) OnElements(elementNames ...string) *PolicyBuilder {
	elements := make([]string, 0, len(elementNames))
	for _, elementName := range elementNames {
		elements = append(elements, canonicalElementName(elementName))
	}
	return a.builder.allowAttributesOnElements(
		a.policy, a.attributeNames, elements)
}

// newRelsOnLinksPolicy returns the policy that manages the rel attribute of
// links, with the given required values in the order the builder received them
// and the given skipped values.
func newRelsOnLinksPolicy(extra []string, skip map[string]struct{}) *relsOnLinksPolicy {
	extraSet := map[string]struct{}{}
	extraList := make([]string, 0, len(extra))
	for _, s := range extra {
		if _, dup := extraSet[s]; !dup {
			extraSet[s] = struct{}{}
			extraList = append(extraList, s)
		}
	}
	// The defaults are held in a hash set in the original, whose order for
	// these two values is the order they are listed in.
	whenTargetPresent := make([]string, 0, len(DefaultRelsOnTargettedLinks))
	for _, s := range DefaultRelsOnTargettedLinks {
		if _, isExtra := extraSet[s]; isExtra {
			continue
		}
		if _, isSkipTagped := skip[s]; isSkipTagped {
			continue
		}
		whenTargetPresent = append(whenTargetPresent, s)
	}
	return &relsOnLinksPolicy{
		extra: extraList, skip: skip, whenTargetPresent: whenTargetPresent}
}

// relsOnLinksPolicy adds rel="..." to links.
type relsOnLinksPolicy struct {
	extra             []string
	skip              map[string]struct{}
	whenTargetPresent []string
}

// Apply adds the rel attribute to a link.
func (p *relsOnLinksPolicy) Apply(
	elementName string, attrs *AttrList) (string, bool) {
	if hrefIndex := indexOfAttributeValue("href", attrs); hrefIndex >= 0 {
		// It's a link.
		hasTarget := indexOfAttributeValue("target", attrs) >= 0
		if hasTarget || len(p.extra) != 0 {
			relIndex := indexOfAttributeValue("rel", attrs)
			var relValue string

			if relIndex < 0 && hasTarget && len(p.extra) == 0 && len(p.skip) == 0 {
				relValue = defaultRelsOnTargettedLinksStr
			} else {
				var sb strings.Builder
				present := map[string]struct{}{}
				if relIndex >= 0 {
					// Preserve values that are not explicitly skipped.
					rels := attrs.Pairs[relIndex]
					left := 0
					n := len(rels)
					for i := 0; i <= n; i++ {
						if i == n || containsHTMLSpace(string(rels[i])) {
							if left < i {
								rel := rels[left:i]
								lowerCaseRel := toLowerCase(rel)
								if (len(p.skip) == 0 || !setContains(p.skip, lowerCaseRel)) &&
									!setContains(present, lowerCaseRel) {
									present[lowerCaseRel] = struct{}{}
									sb.WriteString(lowerCaseRel)
									sb.WriteByte(' ')
								}
							}
							left = i + 1
						}
					}
				}
				for _, s := range p.extra {
					if !setContains(present, s) {
						sb.WriteString(s)
						sb.WriteByte(' ')
						present[s] = struct{}{}
					}
				}
				if hasTarget {
					for _, s := range p.whenTargetPresent {
						if !setContains(present, s) {
							sb.WriteString(s)
							sb.WriteByte(' ')
							present[s] = struct{}{}
						}
					}
				}
				sblen := sb.Len()
				if sblen == 0 {
					relValue = ""
				} else {
					// Trim last space.
					relValue = sb.String()[:sb.Len()-1]
				}
			}
			if relValue == "" {
				if relIndex >= 0 {
					attrs.RemoveRange(relIndex-1, relIndex+1)
				}
			} else {
				if relIndex < 0 {
					attrs.Add("rel", relValue)
				} else {
					attrs.Pairs[relIndex] = relValue
				}
			}
		}
	}
	return elementName, true
}

// indexOfAttributeValue returns the index of the named attribute's value in the
// list, or -1.
func indexOfAttributeValue(canonAttrName string, attrs *AttrList) int {
	for i := 0; i < len(attrs.Pairs); i += 2 {
		if canonAttrName == attrs.Pairs[i] {
			return i + 1
		}
	}
	return -1
}

// policyEquals reports whether two rel policies are the same.
func (p *relsOnLinksPolicy) policyEquals(other ElementPolicy) bool {
	o, ok := other.(*relsOnLinksPolicy)
	if !ok {
		return false
	}
	if len(p.extra) != len(o.extra) || len(p.whenTargetPresent) != len(o.whenTargetPresent) {
		return false
	}
	for i, s := range p.extra {
		if s != o.extra[i] {
			return false
		}
	}
	for i, s := range p.whenTargetPresent {
		if s != o.whenTargetPresent[i] {
			return false
		}
	}
	return stringSetsEqual(p.skip, o.skip)
}

// joinStrategy returns the strategy that joins rel policies.
func (p *relsOnLinksPolicy) joinStrategy() elemJoinStrategy {
	return relsOnLinksJoinStrategy{}
}

// relsOnLinksJoinStrategy joins rel policies by unioning their extra values and
// their skipped ones.
type relsOnLinksJoinStrategy struct{}

// join reduces the rel policies to one.
func (relsOnLinksJoinStrategy) join(toJoin []ElementPolicy) ElementPolicy {
	var extra []string
	seen := map[string]struct{}{}
	skip := map[string]struct{}{}
	for _, ep := range toJoin {
		p := ep.(*relsOnLinksPolicy)
		for _, s := range p.extra {
			if _, dup := seen[s]; !dup {
				seen[s] = struct{}{}
				extra = append(extra, s)
			}
		}
		for s := range p.skip {
			skip[s] = struct{}{}
		}
	}
	filtered := extra[:0]
	for _, s := range extra {
		if _, skipped := skip[s]; !skipped {
			filtered = append(filtered, s)
		}
	}
	return newRelsOnLinksPolicy(filtered, skip)
}

// key identifies this strategy.
func (relsOnLinksJoinStrategy) key() int { return 1 }
