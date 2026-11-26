package sanitizer

import (
	"fmt"
	"regexp"
)

// A PolicyBuilder collects the configuration of a policy and compiles it into a
// PolicyFactory.
//
// To create a policy, construct a builder; call its Allow methods to turn on
// tags, attributes and other processing modes; and finish with ToFactory.
//
// Throughout this type, several rules hold:
//   - Everything is denied by default.  There are Disallow methods, but those
//     reverse allows instead of rolling back overly permissive defaults.
//   - The order of allows and disallows does not matter.  Disallows trump allows
//     whether they occur before or after them.  The only method that needs to be
//     called in a particular place is ToFactory.  Allows or disallows after
//     ToFactory is called have no effect on the already built policy.
//   - Element and attribute policies are applied in the following order:
//     element specific attribute policy, global attribute policy, element policy.
//     Element policies come last so they can observe all the post-processed
//     attributes, and so they can add attributes that are exempt from attribute
//     policies.  Element specific policies go first, so they can normalize
//     content to a form that might be acceptable to a more simplistic global
//     policy.
//
// A builder is not safe for concurrent use.  The factory it produces is
// thread-safe and immutable: build one with ToFactory and share it across
// goroutines.
type PolicyBuilder struct {
	elPolicies          map[string]ElementPolicy
	elPolicyOrder       []string
	attrPolicies        map[string]map[string]AttributePolicy
	attrPolicyOrder     map[string][]string
	globalAttrPolicies  map[string]AttributePolicy
	globalAttrOrder     []string
	allowedProtocols    map[string]bool
	onlyRelativeURLs    bool
	skipIssueTagMap     map[string]htmlTagSkipType
	skipIssueTagOrder   []string
	textContainers      map[string]bool
	textContainerOrder  []string
	postprocessor       eventProcessor
	preprocessor        eventProcessor
	stylingPolicySchema *CssSchema
	// stylingPolicySchemaIsImplicit is true when stylingPolicySchema was installed
	// by allowAttributes("style").globally() rather than chosen by the caller, so
	// an explicit AllowStyling may replace it.
	stylingPolicySchemaIsImplicit bool
	styleURLPolicy                AttributePolicy
	extraRelsForLinks             *orderedStringSet
	skipRelsForLinks              *orderedStringSet
	compiledState                 *compiledState
}

// NewPolicyBuilder returns a builder with everything disallowed.
func NewPolicyBuilder() *PolicyBuilder {
	skipIssueTagMap := map[string]htmlTagSkipType{}
	var skipIssueTagOrder []string
	for _, elementName := range defaultSkipIfEmpty {
		skipIssueTagMap[elementName] = skipByDefault
		skipIssueTagOrder = append(skipIssueTagOrder, elementName)
	}
	return &PolicyBuilder{
		elPolicies:         map[string]ElementPolicy{},
		attrPolicies:       map[string]map[string]AttributePolicy{},
		attrPolicyOrder:    map[string][]string{},
		globalAttrPolicies: map[string]AttributePolicy{},
		allowedProtocols:   map[string]bool{},
		skipIssueTagMap:    skipIssueTagMap,
		skipIssueTagOrder:  skipIssueTagOrder,
		textContainers:     map[string]bool{},
		styleURLPolicy:     RejectAllAttributePolicy,
		preprocessor:       identityProcessor{},
		postprocessor:      identityProcessor{},
	}
}

// DefaultSkipIfEmpty is the default set of elements that are removed if they
// have no attributes.  Since img is in this set, by default a policy removes
// <img src=javascript:alert(1337)>, because its URL is not allowed and it has
// no other attributes that would warrant it appearing in the output.
var defaultSkipIfEmpty = []string{"a", "font", "img", "input", "span"}

// DefaultRelsOnTargetedLinks are the rel attribute values that stop a link
// leaking information to the linked site, and stop the linked page redirecting
// this page to a phishing site when opened from a third-party link.
//
// See https://mathiasbynens.github.io/rel-noopener/
var DefaultRelsOnTargetedLinks = []string{"noopener", "noreferrer"}

// invalidateCompiledState signals that any compiled policy is out of date.
func (b *PolicyBuilder) invalidateCompiledState() {
	b.compiledState = nil
}

// AllowElements allows the named elements.
func (b *PolicyBuilder) AllowElements(elementNames ...string) *PolicyBuilder {
	return b.AllowElementsWithPolicy(IdentityElementPolicy, elementNames...)
}

// DisallowElements disallows the named elements.  Elements are disallowed by
// default, so there is no need to disallow elements, unless making an exception
// based on an earlier allow.
func (b *PolicyBuilder) DisallowElements(elementNames ...string) *PolicyBuilder {
	return b.AllowElementsWithPolicy(RejectAllElementPolicy, elementNames...)
}

// AllowElementsWithPolicy allows the given elements with the given policy.
//
// Whether text may appear inside an element the policy renames follows the name
// given here, which AllowTextIn and DisallowTextIn take as well, not the name the
// policy returns: a policy that turns span into div keeps the text of the span
// whether or not div is allowed in its own right.  The one exception is a rename
// into an element whose content a browser reads literally, such as style or
// script, which keeps text only if that name was also passed to AllowTextIn, as
// it would have to be if written.  A void element renamed to one that is not
// void, such as br to span, is closed at once, since no close tag will come for
// it.
func (b *PolicyBuilder) AllowElementsWithPolicy(
	policy ElementPolicy, elementNames ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		elementName = canonicalElementName(elementName)
		if _, ok := b.elPolicies[elementName]; !ok {
			b.elPolicyOrder = append(b.elPolicyOrder, elementName)
		}
		newPolicy := JoinElementPolicies(b.elPolicies[elementName], policy)
		// Don't remove the always-reject policy, so that it infects later
		// AllowElements calls for this particular element name: rejects should
		// have higher priority than allows.
		b.elPolicies[elementName] = newPolicy
		// An allowed element that can hold text is a text container unless told
		// otherwise.  A rejected element grants nothing, so it is not recorded as
		// one: under PolicyFactory.And, that record would cancel a
		// DisallowTextIn for the same element in the other factory.
		if !elementPolicyEqual(newPolicy, RejectAllElementPolicy) {
			if _, ok := b.textContainers[elementName]; !ok {
				if elementTablesFor().canContainPlainText(
					elementTablesFor().indexForName(elementName)) {
					b.textContainers[elementName] = true
					b.textContainerOrder = append(b.textContainerOrder, elementName)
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
// content is allowed in any allowed element that can contain character data per
// the HTML5 spec, but text content is not allowed by default in elements that
// contain content of other kinds, like JavaScript in a script element.
//
// To write a policy that allowlists script or style elements, first call
// AllowTextIn("script").
//
// Security note: this method allows the element's text through as text; it does
// not vet that text.  In particular, allowing text in style does not run the
// stylesheet through a CssSchema: the schema guards the style attribute, so a
// rule like a { background: url(javascript:alert(1)) } inside a style element
// survives untouched, as does any selector that restyles the surrounding page.
// The same goes for script, where the text is script source.  If text in either
// element is allowed and the input is untrusted, vet that text, for example
// with a preprocessor that parses and rewrites it.
func (b *PolicyBuilder) AllowTextIn(elementNames ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		elementName = canonicalElementName(elementName)
		if _, ok := b.textContainers[elementName]; !ok {
			b.textContainerOrder = append(b.textContainerOrder, elementName)
		}
		b.textContainers[elementName] = true
	}
	return b
}

// DisallowTextIn disallows text in elements with the given name.
//
// This is useful when an element contains text that is not meant to be displayed
// to the end-user: typically elements styled display:none in browsers' default
// stylesheets, or, like template, elements that contain text nodes that are
// eventually for human consumption, but which are created in a separate document
// fragment.
//
// This applies to the element as the author wrote it, whether the policy keeps
// it, renames it or drops it.  With both DisallowElements("template") and
// DisallowTextIn("template") in effect, <template>hidden</template> contributes
// nothing to the output, where dropping the element alone would leave hidden
// behind as bare text.
//
// Text belongs to the nearest enclosing element that survives the policy, so
// this does not reach text inside a nested element that survives:
// <template><p>shown</p></template> keeps shown if p is allowed and kept.  It is
// not a way to drop an element together with everything inside it.
func (b *PolicyBuilder) DisallowTextIn(elementNames ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		elementName = canonicalElementName(elementName)
		if _, ok := b.textContainers[elementName]; !ok {
			b.textContainerOrder = append(b.textContainerOrder, elementName)
		}
		b.textContainers[elementName] = false
	}
	return b
}

// AllowWithoutAttributes allows the given elements, assuming they are allowed,
// to appear without attributes.
func (b *PolicyBuilder) AllowWithoutAttributes(elementNames ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		elementName = canonicalElementName(elementName)
		if _, ok := b.skipIssueTagMap[elementName]; !ok {
			b.skipIssueTagOrder = append(b.skipIssueTagOrder, elementName)
		}
		b.skipIssueTagMap[elementName] = doNotSkip
	}
	return b
}

// DisallowWithoutAttributes disallows the given elements from appearing without
// attributes.
func (b *PolicyBuilder) DisallowWithoutAttributes(elementNames ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		elementName = canonicalElementName(elementName)
		if _, ok := b.skipIssueTagMap[elementName]; !ok {
			b.skipIssueTagOrder = append(b.skipIssueTagOrder, elementName)
		}
		b.skipIssueTagMap[elementName] = skip
	}
	return b
}

// AllowAttributes returns an object that lets the caller associate policies with
// the given attributes, and allow them globally or on specific elements.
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
// For this to have an effect the caller must call at least one of Globally and
// OnElements.  Attributes are disallowed by default, so there is no need to call
// this with a laundry list of attribute/element pairs.
//
// This rejects the attribute whatever its value, and a Matching call on the
// returned builder has no effect: rejecting everything and then narrowing to the
// values that match still rejects everything.  To keep an attribute except where
// its value matches, allow it with a pattern that excludes those values instead.
// A factory built that way can also narrow a more permissive one through
// PolicyFactory.And, since and intersects the two attribute policies.
func (b *PolicyBuilder) DisallowAttributes(attributeNames ...string) *AttributeBuilder {
	return b.AllowAttributes(attributeNames...).Matching(RejectAllAttributePolicy)
}

// allowAttributesGlobally allows the given attributes on any element, with the
// given policy.
func (b *PolicyBuilder) allowAttributesGlobally(
	policy AttributePolicy, attributeNames []string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, attributeName := range attributeNames {
		if _, ok := b.globalAttrPolicies[attributeName]; !ok {
			b.globalAttrOrder = append(b.globalAttrOrder, attributeName)
		}
		b.globalAttrPolicies[attributeName] =
			JoinAttributePolicies(b.globalAttrPolicies[attributeName], policy)
	}
	return b
}

// allowAttributesOnElements allows the given attributes on the given elements,
// with the given policy.
func (b *PolicyBuilder) allowAttributesOnElements(
	policy AttributePolicy, attributeNames, elementNames []string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, elementName := range elementNames {
		policies, ok := b.attrPolicies[elementName]
		if !ok {
			policies = map[string]AttributePolicy{}
			b.attrPolicies[elementName] = policies
			b.attrPolicyOrder[elementName] = nil
		}
		for _, attributeName := range attributeNames {
			if _, ok := policies[attributeName]; !ok {
				b.attrPolicyOrder[elementName] = append(b.attrPolicyOrder[elementName], attributeName)
			}
			policies[attributeName] = JoinAttributePolicies(policies[attributeName], policy)
		}
	}
	return b
}

// RequireRelNofollowOnLinks adds rel=nofollow to links.
func (b *PolicyBuilder) RequireRelNofollowOnLinks() *PolicyBuilder {
	return b.RequireRelsOnLinks("nofollow")
}

// RequireRelsOnLinks adds the given rel values to <a href> tags beyond those in
// DefaultRelsOnTargetedLinks.
//
// Each value must be lower-case and contain no spaces.
func (b *PolicyBuilder) RequireRelsOnLinks(linkValues ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	if b.extraRelsForLinks == nil {
		b.extraRelsForLinks = newOrderedStringSet()
	}
	for _, linkValue := range linkValues {
		linkValue = canonicalKeywordAttributeValue(linkValue)
		if containsHTMLSpace(linkValue) {
			panic(fmt.Sprintf("spaces in input.  use f(%q, %q) not f(%q)", "foo", "bar", "foo bar"))
		}
		b.extraRelsForLinks.add(linkValue)
	}
	if b.skipRelsForLinks != nil {
		b.skipRelsForLinks.removeAll(b.extraRelsForLinks)
	}
	return b
}

// SkipRelsOnLinks opts out of some of the DefaultRelsOnTargetedLinks being added
// to links, and reverses previous calls to RequireRelsOnLinks with the given link
// values.
//
// Each value must be lower-case and contain no spaces.
func (b *PolicyBuilder) SkipRelsOnLinks(linkValues ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	if b.skipRelsForLinks == nil {
		b.skipRelsForLinks = newOrderedStringSet()
	}
	for _, linkValue := range linkValues {
		linkValue = canonicalKeywordAttributeValue(linkValue)
		if containsHTMLSpace(linkValue) {
			panic(fmt.Sprintf("spaces in input.  use f(%q, %q) not f(%q)", "foo", "bar", "foo bar"))
		}
		b.skipRelsForLinks.add(linkValue)
	}
	if b.extraRelsForLinks != nil {
		b.extraRelsForLinks.removeAll(b.skipRelsForLinks)
	}
	return b
}

// AllowUrlProtocols adds to the set of protocols that are allowed in URL
// attributes.  For each URL attribute that is allowed, the value is further
// constrained to those that specify no protocol, or one in the allowed protocol
// allowlist.  This is done regardless of whether any protocols have been
// allowed, so allowing the attribute href globally with the identity policy but
// not allowlisting any protocols, effectively disallows the href attribute
// globally.
//
// That default is not itself an allowlist, and PolicyFactory.And treats it
// differently from one.  A factory that allowed no protocol, combined with one
// that did, defers to it, so the combination allows the protocols the other
// factory allowed.  Two factories that each allowed some protocols together
// allow only those both allowed.  Use AllowOnlyRelativeURLs when this builder
// should continue to reject every URL with a protocol after it is combined with
// another factory.
//
// The guard runs after any policies attached to the attribute with Matching, and
// after the policy given to AllowUrlsInStyles, so it vets the value they produce.
// They in turn see the value before the guard has vetted or normalized it, so a
// policy that rewrites URLs must vet the protocol itself.
//
// Do not allow any *script such as javascript protocols if this policy might be
// used with untrusted code.
func (b *PolicyBuilder) AllowUrlProtocols(protocols ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	// If there is at least one allowed protocol, then allow URLs and add a
	// filter that checks href and src values.
	for _, protocol := range protocols {
		b.allowedProtocols[toLower(protocol)] = true
	}
	return b
}

// AllowOnlyRelativeURLs restricts URL values to relative URLs.  A relative URL
// here has neither a protocol nor an authority, so values such as path, /path,
// ?query and #fragment are allowed, while https://example.org/ and the
// protocol-relative //example.org/ are rejected.  Browsers treat backslashes as
// slashes when resolving against an HTTP(S) page, so equivalent authority
// spellings such as \\example.org/ are rejected too.
//
// Unlike the default guard used when AllowUrlProtocols was never called, this is
// an explicit restriction.  It continues to reject every URL with a protocol when
// the resulting factory is combined with another factory by PolicyFactory.And.
// Use this on a restrictive builder that previously relied on its empty protocol
// set to narrow another factory during composition.
//
// This restriction takes precedence over calls to AllowUrlProtocols, regardless
// of call order.  It does not itself allow any URL attribute or URLs in styles,
// and it reaches only those this builder allows: and unions grants, so a URL
// attribute that only the other factory allows keeps that factory's protocols.
func (b *PolicyBuilder) AllowOnlyRelativeURLs() *PolicyBuilder {
	b.invalidateCompiledState()
	b.onlyRelativeURLs = true
	return b
}

// DisallowUrlProtocols reverses a decision made by AllowUrlProtocols.  Unless
// AllowOnlyRelativeURLs was called, removing every allowed protocol makes the
// builder use the default guard that yields to another factory's allowlist
// during PolicyFactory.And.
func (b *PolicyBuilder) DisallowUrlProtocols(protocols ...string) *PolicyBuilder {
	b.invalidateCompiledState()
	for _, protocol := range protocols {
		delete(b.allowedProtocols, toLower(protocol))
	}
	return b
}

// AllowStandardUrlProtocols allows http, https and mailto.
func (b *PolicyBuilder) AllowStandardUrlProtocols() *PolicyBuilder {
	return b.AllowUrlProtocols("http", "https", "mailto")
}

// AllowStyling converts style="<CSS>" to sanitized CSS which allows color,
// font-size, type-face, and other styling using the default schema, but which
// does not allow content to escape its clipping context.
//
// "Does not allow content to escape its clipping context" is the reason the
// default schema withholds every property that changes how an element takes part
// in page layout: display, position, float, clear, overflow, z-index, opacity,
// visibility, the offsets, and the flexbox, grid and transform families.  A style
// attribute can restyle content, but it cannot reposition it, lay something over
// the top of it, or hide it.  Note that this excludes display:block just as it
// excludes display:none -- the whole property is withheld, not a few values.
//
// A policy that needs layout control can opt in with a schema of its own, built
// with unionCSSSchemas:
//
//	layout := cssSchemaWithPropertyNames([]string{
//	  "display", "grid-template-columns", "gap",
//	  "repeat()", "minmax()",   // functions need listing too
//	})
//	builder.AllowStylingWithSchema(unionCSSSchemas(DefaultCssSchema, layout))
//
// Weigh that against the content being sanitized: layout control is what lets
// untrusted markup cover or hide the page around it.  Note that position:fixed
// and position:sticky are withheld even then, because they escape a scrolling
// container entirely.
func (b *PolicyBuilder) AllowStyling() *PolicyBuilder {
	return b.AllowStylingWithSchema(DefaultCssSchema)
}

// AllowStylingWithSchema converts style="<CSS>" to sanitized CSS which allows
// the styling the given schema permits.
//
// Naming a schema here replaces the default that allowAttributes("style").
// Globally() installs, in either order, so a schema narrower than the default
// stays narrow.  Calling this more than once with a schema of your own combines
// them by union, which fails if two of them define the same property
// differently; use a schema's WithOverrides to say which definition wins.
func (b *PolicyBuilder) AllowStylingWithSchema(whitelist *CssSchema) *PolicyBuilder {
	b.invalidateCompiledState()

	// An implicit schema is the default that allowAttributes("style")
	// .globally() installs so that styling is sanitized at all.  A caller naming
	// a schema is choosing one, not adding to that default, so it replaces it.
	// Unioning instead would silently hand back the default to a caller who
	// asked for something narrower.  Two explicit calls still union, which is the
	// documented way to combine schemas.
	if b.stylingPolicySchema == nil || b.stylingPolicySchemaIsImplicit {
		b.stylingPolicySchema = whitelist
	} else {
		joined, err := unionCSSSchemas(b.stylingPolicySchema, whitelist)
		if err != nil {
			panic(err)
		}
		b.stylingPolicySchema = joined
	}
	b.stylingPolicySchemaIsImplicit = false

	// Allow the style attribute, and then fix it up later.  This allows the
	// final URL policy to be attached to the style attribute policy, while still
	// not allowing styles when AllowStyling is followed by a call to
	// disallowAttributesGlobally("style").
	b.allowAttributesGlobally(IdentityAttributePolicy, []string{"style"})
	return b
}

// AllowUrlsInStyles allows URLs in CSS styles, for example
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
// or rejects, since the guard still rejects the URL afterwards, but a policy that
// rewrites URLs must vet the protocol itself, as Matching describes.
//
// If AllowUrlProtocols was never called, the guard rejects every URL that names a
// protocol whatever this policy said about it, so AllowUrlsInStyles on its own
// admits only relative URLs.  Pair it with an AllowUrlProtocols call:
//
//	NewPolicyBuilder().
//	  AllowStyling().
//	  AllowUrlProtocols("https").     // without this, the guard drops
//	  AllowUrlsInStyles(myURLPolicy)   // every absolute URL this keeps
//
// The policy receives each URL from the CSS before the protocol guard does, and
// returns the URL to use or the empty string to veto it.
func (b *PolicyBuilder) AllowUrlsInStyles(newStyleURLPolicy AttributePolicy) *PolicyBuilder {
	b.invalidateCompiledState()
	b.styleURLPolicy = newStyleURLPolicy
	return b
}

// WithPreprocessor inserts a preprocessor into the pipeline between the lexer and
// the policy.  Preprocessors receive HTML events before the policy, so the policy
// is applied to anything they add.  Preprocessors are not in the trusted
// computing base since they cannot bypass the policy.
func (b *PolicyBuilder) WithPreprocessor(pp eventProcessor) *PolicyBuilder {
	b.preprocessor = composeProcessors(b.preprocessor, pp)
	return b
}

// WithPostprocessor inserts a postprocessor into the pipeline between the policy
// and the output sink.  Postprocessors can insert events into the stream that
// are not vetted by the policy, so they are in the trusted computing base.
//
// Try doing what you want with a preprocessor instead of a postprocessor, but if
// you're thinking of doing search/replace on a sanitized string, then definitely
// use either a pre or postprocessor instead.
func (b *PolicyBuilder) WithPostprocessor(pp eventProcessor) *PolicyBuilder {
	b.postprocessor = composeProcessors(b.postprocessor, pp)
	return b
}

// ToFactory produces a factory that can be used to link a sanitizer to an output
// receiver, and which can be combined with other factories.
func (b *PolicyBuilder) ToFactory() *PolicyFactory {
	var textContainerSet, disallowedTextContainerSet []string
	for _, elementName := range b.textContainerOrder {
		if b.textContainers[elementName] {
			textContainerSet = append(textContainerSet, elementName)
		} else {
			disallowedTextContainerSet = append(disallowedTextContainerSet, elementName)
		}
	}
	allowedTextContainers := stringSliceSet(textContainerSet)
	disallowedTextContainers := stringSliceSet(disallowedTextContainerSet)
	compiled := b.compilePolicies()

	return newPolicyFactory(
		compiled.compiledPolicies, compiled.compiledPolicyOrder,
		allowedTextContainers, disallowedTextContainers,
		compiled.globalAttrPolicies, compiled.globalAttrOrder,
		b.preprocessor, b.postprocessor)
}

// Build produces a policy that emits the allowed content to out.
func (b *PolicyBuilder) Build(out streamEventReceiver) Policy {
	return b.ToFactory().Apply(out)
}

// BuildWithListener produces a policy that emits the allowed content to out, and
// that notifies listener of dropped tags, attributes and text.  If listener is
// nil then no notifications are sent.
func (b *PolicyBuilder) BuildWithListener(
	out streamEventReceiver, listener ChangeListener) Policy {
	return b.ToFactory().ApplyWithListener(out, listener)
}

// A compiledState is the policies a builder has compiled, cached so that
// building twice is cheap.
type compiledState struct {
	globalAttrPolicies  map[string]AttributePolicy
	globalAttrOrder     []string
	compiledPolicies    map[string]*elementAndAttributePolicies
	compiledPolicyOrder []string
}

// compilePolicies turns the builder's configuration into the policies the
// sanitizer policy applies.
func (b *PolicyBuilder) compilePolicies() *compiledState {
	if b.compiledState != nil {
		return b.compiledState
	}

	// Copy maps before normalizing, in case the builder is reused.
	elPolicies := map[string]ElementPolicy{}
	var elPolicyOrder []string
	for _, elementName := range b.elPolicyOrder {
		if _, ok := elPolicies[elementName]; !ok {
			elPolicyOrder = append(elPolicyOrder, elementName)
		}
		elPolicies[elementName] = b.elPolicies[elementName]
	}
	attrPolicies := map[string]map[string]AttributePolicy{}
	attrPolicyOrder := map[string][]string{}
	for elementName, policies := range b.attrPolicies {
		copied := map[string]AttributePolicy{}
		for attributeName, policy := range policies {
			copied[attributeName] = policy
		}
		attrPolicies[elementName] = copied
		attrPolicyOrder[elementName] = append([]string(nil), b.attrPolicyOrder[elementName]...)
	}
	globalAttrPolicies := map[string]AttributePolicy{}
	var globalAttrOrder []string
	for _, attributeName := range b.globalAttrOrder {
		if _, ok := globalAttrPolicies[attributeName]; !ok {
			globalAttrOrder = append(globalAttrOrder, attributeName)
		}
		globalAttrPolicies[attributeName] = b.globalAttrPolicies[attributeName]
	}
	allowedProtocols := map[string]bool{}
	for protocol, allowed := range b.allowedProtocols {
		allowedProtocols[protocol] = allowed
	}

	// Implement the requireRelsOnLinks and skipRelsOnLinks calls.
	if linkPolicy, ok := elPolicies["a"]; ok {
		var extra, skip []string
		if b.extraRelsForLinks != nil {
			extra = b.extraRelsForLinks.values()
		}
		if b.skipRelsForLinks != nil {
			skip = b.skipRelsForLinks.values()
		}
		relsOnLinksPolicy := newRelsOnLinksPolicy(extra, skip)
		if _, ok := elPolicies["a"]; !ok {
			elPolicyOrder = append(elPolicyOrder, "a")
		}
		elPolicies["a"] = JoinElementPolicies(linkPolicy, relsOnLinksPolicy)
	}

	// Add guards on top of any custom policies.
	var urlAttributePolicy AttributePolicy
	if b.onlyRelativeURLs {
		urlAttributePolicy = urlProtocolGuardRelativeOnly
	} else {
		urlAttributePolicy = urlProtocolGuardForProtocols(allowedProtocols)
	}
	intermediates := &attributeGuardIntermediates{
		urlAttributePolicy: urlAttributePolicy,
		styleURLPolicy:     b.styleURLPolicy,
		cssSchema:          b.stylingPolicySchema,
	}
	toGuard := map[string]bool{}
	for attributeName := range attributeGuardMakers {
		toGuard[attributeName] = true
	}
	for _, attributeName := range b.globalAttrOrder {
		if _, ok := attributeGuardMakers[attributeName]; !ok {
			continue
		}
		delete(toGuard, attributeName)
		guard := attributeGuardMakers[attributeName](intermediates)
		if guard != nil {
			if _, ok := globalAttrPolicies[attributeName]; !ok {
				globalAttrOrder = append(globalAttrOrder, attributeName)
			}
			globalAttrPolicies[attributeName] = JoinAttributePolicies(
				guard, globalAttrPolicies[attributeName])
		}
	}
	// Implement guards not implemented on global policies in the per-element
	// policy maps.
	var guardOrder []string
	for attributeName := range attributeGuardMakers {
		guardOrder = append(guardOrder, attributeName)
	}
	sortStrings(guardOrder)
	var elementOrder []string
	for elementName := range b.attrPolicies {
		elementOrder = append(elementOrder, elementName)
	}
	sortStrings(elementOrder)
	for _, elementName := range elementOrder {
		policies := attrPolicies[elementName]
		for _, attributeName := range guardOrder {
			if _, ok := policies[attributeName]; !ok {
				continue
			}
			guard := attributeGuardMakers[attributeName](intermediates)
			if guard != nil {
				policies[attributeName] = JoinAttributePolicies(
					guard, policies[attributeName])
			}
		}
	}

	compiledPolicies := map[string]*elementAndAttributePolicies{}
	var compiledPolicyOrder []string
	for _, elementName := range elPolicyOrder {
		elPolicy := elPolicies[elementName]
		if elementPolicyEqual(elPolicy, RejectAllElementPolicy) {
			continue
		}

		elAttrPolicies := attrPolicies[elementName]
		elAttrPolicyOrder := attrPolicyOrder[elementName]
		if elAttrPolicies == nil {
			elAttrPolicies = map[string]AttributePolicy{}
		}

		attrsBuilder := map[string]AttributePolicy{}
		var attrsOrder []string
		for _, attributeName := range elAttrPolicyOrder {
			// Handle the global ones below, so the same key is not put into the
			// map twice.
			if _, ok := globalAttrPolicies[attributeName]; ok {
				continue
			}
			policy := elAttrPolicies[attributeName]
			if !attributePolicyEqual(policy, RejectAllAttributePolicy) {
				attrsBuilder[attributeName] = policy
				attrsOrder = append(attrsOrder, attributeName)
			}
		}
		for _, attributeName := range globalAttrOrder {
			policy := JoinAttributePolicies(
				elAttrPolicies[attributeName], globalAttrPolicies[attributeName])
			if !attributePolicyEqual(policy, RejectAllAttributePolicy) {
				attrsBuilder[attributeName] = policy
				attrsOrder = append(attrsOrder, attributeName)
			}
		}

		if _, ok := compiledPolicies[elementName]; !ok {
			compiledPolicyOrder = append(compiledPolicyOrder, elementName)
		}
		compiledPolicies[elementName] = newElementAndAttributePolicies(
			elementName, elPolicy, attrsBuilder, b.getHTMLTagSkipType(elementName))
	}
	b.compiledState = &compiledState{
		globalAttrPolicies:  globalAttrPolicies,
		globalAttrOrder:     globalAttrOrder,
		compiledPolicies:    compiledPolicies,
		compiledPolicyOrder: compiledPolicyOrder,
	}
	return b.compiledState
}

func (b *PolicyBuilder) getHTMLTagSkipType(elementName string) htmlTagSkipType {
	if htmlTagSkipType, ok := b.skipIssueTagMap[elementName]; ok {
		return htmlTagSkipType
	}
	for _, name := range defaultSkipIfEmpty {
		if name == elementName {
			return skipByDefault
		}
	}
	return doNotSkipByDefault
}

// An AttributeBuilder builds the relationship between attributes, the values
// they may have, and the elements on which they may appear.
type AttributeBuilder struct {
	builder        *PolicyBuilder
	attributeNames []string
	policy         AttributePolicy
}

// Matching filters and transforms the attribute values allowed by later Allow
// calls.  Multiple Matching calls are combined so that the policies receive the
// value in order, each seeing the value after any transformation by a previous
// policy.
//
// On a URL attribute such as href or src, the protocol guard built from
// AllowUrlProtocols runs after the policies given here and vets what they
// produce.  The first policy therefore sees the value as written, after entity
// decoding but before the guard trims surrounding whitespace and percent-encodes
// parentheses and control characters, so a pattern should match the value as
// written; one that expects the normalized form rejects the raw one, which fails
// closed.  The policies also run before the guard has rejected anything, so a
// policy can be handed javascript:alert(1) even though the builder allowed no such
// protocol.  That is harmless for a policy that only accepts or rejects, since
// the guard still rejects the value afterwards, but a policy that rewrites one
// URL into another would hand the guard an https: URL that carries the unvetted
// one to the rewriter.  Such a policy should vet the protocol itself first.
//
// Since the combination fails as soon as one policy rejects, this has no effect
// on a builder from DisallowAttributes, which already rejects every value.  See
// that method for how to reject only some.
func (ab *AttributeBuilder) Matching(attrPolicy AttributePolicy) *AttributeBuilder {
	ab.policy = JoinAttributePolicies(ab.policy, attrPolicy)
	return ab
}

// MatchingPattern restricts the values allowed by later Allow calls to those
// matching the pattern.  Multiple Matching calls are combined to restrict to the
// intersection of the possible matched values.  The pattern matches the whole
// value.
func (ab *AttributeBuilder) MatchingPattern(pattern *regexp.Regexp) *AttributeBuilder {
	compiled := pattern
	return ab.Matching(
		attrPolicyFunc(func(elementName, attributeName, value string) (string, bool) {
			if compiled.MatchString(value) {
				return value, true
			}
			return "", false
		}))
}

// MatchingValues restricts the values allowed by later Allow calls to those
// supplied.  Multiple Matching calls are combined to restrict to the
// intersection of the possible matched values.
//
// When ignoreCase is true the attribute value is lower-cased before it is looked
// up but allowedValues is used as given, so the allowed values must already be
// lower-case; one that is not can never match.
func (ab *AttributeBuilder) MatchingValues(ignoreCase bool, allowedValues ...string) *AttributeBuilder {
	allowed := make(map[string]bool, len(allowedValues))
	for _, allowedValue := range allowedValues {
		allowed[allowedValue] = true
	}
	return ab.Matching(
		attrPolicyFunc(func(elementName, attributeName, uncanonValue string) (string, bool) {
			value := uncanonValue
			if ignoreCase {
				value = toLower(uncanValue(value))
			}
			if allowed[value] {
				return value, true
			}
			return "", false
		}))
}

// Globally allows the given attributes on any element but filters the attributes'
// values based on previous calls to Matching.
//
// Global attribute policies are applied after element specific policies.  Be
// careful of using this with attributes like type which have different meanings
// on different elements.  Also be careful of allowing globally attributes like
// href which can have more far-reaching effects on tags like <base> and <link>
// than on <a>, because in the former they have an effect without user interaction
// and can change the behavior of the current page.
func (ab *AttributeBuilder) Globally() *PolicyBuilder {
	for _, attributeName := range ab.attributeNames {
		if attributeName == "style" {
			// Make sure styling is sanitized rather than passed through, but do
			// not overrule a schema the caller named, in either order.
			if ab.builder.stylingPolicySchema == nil {
				ab.builder.AllowStyling()
				ab.builder.stylingPolicySchemaIsImplicit = true
			}
		}
	}
	return ab.builder.allowAttributesGlobally(ab.policy, ab.attributeNames)
}

// OnElements allows the named attributes on the given elements but filters the
// attributes' values based on previous calls to Matching.
func (ab *AttributeBuilder) OnElements(elementNames ...string) *PolicyBuilder {
	names := make([]string, 0, len(elementNames))
	for _, elementName := range elementNames {
		names = append(names, canonicalElementName(elementName))
	}
	return ab.builder.allowAttributesOnElements(ab.policy, ab.attributeNames, names)
}

// An attributeGuardMaker produces a guard for an HTML attribute that needs extra
// handling on top of any policy-author-supplied custom attribute policy.
type attributeGuardMaker func(*attributeGuardIntermediates) AttributePolicy

// An attributeGuardIntermediates is the builder state the guards are made from.
type attributeGuardIntermediates struct {
	urlAttributePolicy AttributePolicy
	styleURLPolicy     AttributePolicy
	cssSchema          *CssSchema
}

// attributeGuardMakers maps attribute names to the guards the builder installs on
// them.
//
// For each URL attribute that is allowed, the value is further constrained to
// those that specify no protocol, or one in the allowed protocol allowlist.  This
// is done regardless of whether any protocols have been allowed, so allowing the
// attribute href globally with the identity policy but not allowlisting any
// protocols, effectively disallows the href attribute globally.
var attributeGuardMakers = map[string]attributeGuardMaker{
	"action":     identityGuardMaker,
	"archive":    identityGuardMaker,
	"background": identityGuardMaker,
	"cite":       identityGuardMaker,
	"classid":    identityGuardMaker,
	"codebase":   identityGuardMaker,
	"data":       identityGuardMaker,
	"dsync":      identityGuardMaker,
	"formaction": identityGuardMaker,
	"href":       identityGuardMaker,
	"icon":       identityGuardMaker,
	"longdesc":   identityGuardMaker,
	"manifest":   identityGuardMaker,
	"poster":     identityGuardMaker,
	"profile":    identityGuardMaker,
	"src":        identityGuardMaker,
	"usemap":     identityGuardMaker,
	"style": func(intermediates *attributeGuardIntermediates) AttributePolicy {
		if intermediates.cssSchema == nil {
			return nil
		}
		urlPolicy := JoinAttributePolicies(
			intermediates.styleURLPolicy, intermediates.urlAttributePolicy)
		return newStylingPolicy(intermediates.cssSchema, func(url string) string {
			rewritten, ok := urlPolicy.Apply("img", "src", url)
			if !ok {
				return ""
			}
			return rewritten
		})
	},
	"srcset": func(intermediates *attributeGuardIntermediates) AttributePolicy {
		return newSrcsetAttributePolicy(intermediates.urlAttributePolicy)
	},
}

// identityGuardMaker installs the URL protocol guard.
func identityGuardMaker(intermediates *attributeGuardIntermediates) AttributePolicy {
	return intermediates.urlAttributePolicy
}

// An attrPolicyFunc adapts a function to the AttributePolicy interface.
type attrPolicyFunc func(elementName, attributeName, value string) (string, bool)

func (f attrPolicyFunc) Apply(elementName, attributeName, value string) (string, bool) {
	return f(elementName, attributeName, value)
}

// uncanValue is a no-op that documents where the original passed a value it had
// not canonicalized.
func uncanValue(value string) string {
	return value
}

// An orderedStringSet is a set of strings that iterates in insertion order, the
// shape the original's LinkedHashSet had where order affects output.
type orderedStringSet struct {
	order   []string
	present map[string]bool
}

func newOrderedStringSet() *orderedStringSet {
	return &orderedStringSet{present: map[string]bool{}}
}

func (s *orderedStringSet) add(value string) {
	if s.present[value] {
		return
	}
	s.present[value] = true
	s.order = append(s.order, value)
}

func (s *orderedStringSet) removeAll(other *orderedStringSet) {
	if other == nil {
		return
	}
	for _, value := range other.order {
		if s.present[value] {
			delete(s.present, value)
		}
	}
	var kept []string
	for _, value := range s.order {
		if s.present[value] {
			kept = append(kept, value)
		}
	}
	s.order = kept
}

func (s *orderedStringSet) values() []string {
	return append([]string(nil), s.order...)
}

// stringSliceSet returns the given strings as a set.
func stringSliceSet(values []string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}
