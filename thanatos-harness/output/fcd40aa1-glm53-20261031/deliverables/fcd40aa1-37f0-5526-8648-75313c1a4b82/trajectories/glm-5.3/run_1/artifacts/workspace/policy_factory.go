package sanitizer

import "strings"

// A PolicyFactory links a sanitizer to an output receiver, and composes with
// other factories.
//
// A factory is immutable and safe to use from several goroutines: build one once
// with PolicyBuilder.ToFactory and share it.  The policy it produces for one
// sanitization is not.
type PolicyFactory struct {
	policies           map[string]*elementAndAttributePolicies
	policyOrder        []string
	globalAttrPolicies map[string]AttributePolicy
	globalAttrOrder    []string
	textContainers     map[string]bool
	// disallowedTextContainers are the elements in which text is disallowed,
	// from DisallowTextIn, whether the element is kept, renamed or dropped.
	// Disjoint from textContainers.
	disallowedTextContainers map[string]bool
	preprocessor             eventProcessor
	postprocessor            eventProcessor
}

func newPolicyFactory(
	policies map[string]*elementAndAttributePolicies, policyOrder []string,
	textContainers, disallowedTextContainers map[string]bool,
	globalAttrPolicies map[string]AttributePolicy, globalAttrOrder []string,
	preprocessor, postprocessor eventProcessor) *PolicyFactory {
	return &PolicyFactory{
		policies:                 policies,
		policyOrder:              policyOrder,
		textContainers:           textContainers,
		disallowedTextContainers: disallowedTextContainers,
		globalAttrPolicies:       globalAttrPolicies,
		globalAttrOrder:          globalAttrOrder,
		preprocessor:             preprocessor,
		postprocessor:            postprocessor,
	}
}

// Preprocessor returns the processor that Sanitize applies before the policy.
func (f *PolicyFactory) Preprocessor() eventProcessor {
	return f.preprocessor
}

// Apply produces a sanitizer that emits tokens to out.
func (f *PolicyFactory) Apply(out streamEventReceiver) Policy {
	return newSanitizerPolicy(
		f.postprocessor.wrap(out), f.policies,
		f.textContainers, f.disallowedTextContainers)
}

// ApplyWithListener produces a sanitizer that emits tokens to out and that
// notifies the listener of any dropped tags, attributes and text.
//
// Text the policy removes from a kept literal-content element is reported through
// ChangeListener.DiscardedText with any out.  Content that out itself cannot
// render, such as a --> inside a kept script element, is reported only when out
// is a stream renderer, possibly behind wrappers, since that is where the second
// decision to drop it is made; Sanitize always uses one.
func (f *PolicyFactory) ApplyWithListener(out streamEventReceiver, listener ChangeListener) Policy {
	if listener == nil {
		return f.Apply(out)
	}
	r := newChangeReporter(out, listener)
	r.setPolicy(f.Apply(r.wrappedRenderer()))
	return r.wrappedPolicy()
}

// Sanitize sanitizes a string of HTML.
func (f *PolicyFactory) Sanitize(html string) string {
	return f.SanitizeWithListener(html, nil)
}

// SanitizeWithListener sanitizes a string of HTML and reports the names of
// rejected elements and attributes to the listener, along with the rejected
// attributes' values and any content the policy or renderer could not emit.
func (f *PolicyFactory) SanitizeWithListener(html string, listener ChangeListener) string {
	var out strings.Builder
	SanitizeWithPreprocessor(html,
		f.ApplyWithListener(newBufferRenderer(&out, nil), listener),
		f.preprocessor)
	return out.String()
}

// And produces a factory that allows the union of the grants, and intersects the
// policies where they overlap on a particular granted attribute or element name.
//
// The guard a builder puts on URL attributes when it allowed no protocol is a
// default rather than a policy, so it yields here to the other factory's
// protocol allowlist; two allowlists intersect like any other overlapping
// policies.  A builder configured with AllowOnlyRelativeURLs instead supplies
// an explicit empty allowlist that continues to reject absolute URLs after
// composition.
func (f *PolicyFactory) And(other *PolicyFactory) *PolicyFactory {
	builder := map[string]*elementAndAttributePolicies{}
	var builderOrder []string
	// Merge this and other into a map of element names to attribute policies.
	for _, elName := range f.policyOrder {
		p := f.policies[elName]
		if q, ok := other.policies[elName]; ok {
			p = p.and(q)
		} else {
			// Mix in any globals that are not already taken into account in this.
			p = p.andGlobals(other.globalAttrPolicies, other.globalAttrOrder)
		}
		if _, ok := builder[elName]; !ok {
			builderOrder = append(builderOrder, elName)
		}
		builder[elName] = p
	}
	// Handle keys that are in other but not in this.
	for _, elName := range other.policyOrder {
		if _, ok := f.policies[elName]; ok {
			continue
		}
		p := other.policies[elName]
		// Mix in any globals that are not already taken into account in this.
		p = p.andGlobals(f.globalAttrPolicies, f.globalAttrOrder)
		if _, ok := builder[elName]; !ok {
			builderOrder = append(builderOrder, elName)
		}
		builder[elName] = p
	}
	allTextContainers := map[string]bool{}
	switch {
	case containsAll(f.textContainers, other.textContainers):
		for name, allowed := range f.textContainers {
			allTextContainers[name] = allowed
		}
	case containsAll(other.textContainers, f.textContainers):
		for name, allowed := range other.textContainers {
			allTextContainers[name] = allowed
		}
	default:
		for name := range f.textContainers {
			allTextContainers[name] = true
		}
		for name := range other.textContainers {
			allTextContainers[name] = true
		}
	}
	// A DisallowTextIn from either factory carries over, unless the other allows
	// text in that element: grants union here as they do above, and the two sets
	// stay disjoint as they are in a single builder.
	allDisallowedTextContainers := map[string]bool{}
	for name := range f.disallowedTextContainers {
		allDisallowedTextContainers[name] = true
	}
	for name := range other.disallowedTextContainers {
		allDisallowedTextContainers[name] = true
	}
	for name := range allTextContainers {
		delete(allDisallowedTextContainers, name)
	}
	var allGlobalAttrPolicies map[string]AttributePolicy
	var allGlobalAttrOrder []string
	switch {
	case len(other.globalAttrPolicies) == 0:
		allGlobalAttrPolicies = f.globalAttrPolicies
		allGlobalAttrOrder = f.globalAttrOrder
	case len(f.globalAttrPolicies) == 0:
		allGlobalAttrPolicies = other.globalAttrPolicies
		allGlobalAttrOrder = other.globalAttrOrder
	default:
		allGlobalAttrPolicies = map[string]AttributePolicy{}
		for _, attrName := range f.globalAttrOrder {
			allGlobalAttrPolicies[attrName] = JoinAttributePolicies(
				f.globalAttrPolicies[attrName], other.globalAttrPolicies[attrName])
			allGlobalAttrOrder = append(allGlobalAttrOrder, attrName)
		}
		for _, attrName := range other.globalAttrOrder {
			if _, ok := f.globalAttrPolicies[attrName]; ok {
				continue
			}
			allGlobalAttrPolicies[attrName] = other.globalAttrPolicies[attrName]
			allGlobalAttrOrder = append(allGlobalAttrOrder, attrName)
		}
	}
	compositionOfPreprocessors := composeProcessors(f.preprocessor, other.preprocessor)
	compositionOfPostprocessors := composeProcessors(f.postprocessor, other.postprocessor)
	return newPolicyFactory(
		builder, builderOrder, allTextContainers, allDisallowedTextContainers,
		allGlobalAttrPolicies, allGlobalAttrOrder,
		compositionOfPreprocessors, compositionOfPostprocessors)
}

// containsAll reports whether every key of subset is in set.
func containsAll(set, subset map[string]bool) bool {
	for name := range subset {
		if !set[name] {
			return false
		}
	}
	return true
}
