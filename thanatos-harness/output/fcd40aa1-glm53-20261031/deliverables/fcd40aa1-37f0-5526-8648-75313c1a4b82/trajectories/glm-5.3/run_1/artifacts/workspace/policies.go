package sanitizer

import "reflect"

// Attributes is the attribute list of an element: alternating names and
// values, in the order the input has them and as the policies leave them.
type Attributes = []string

// An AttributePolicy can be applied to an HTML attribute to decide whether to
// allow it in the output, possibly after transforming its value.
type AttributePolicy interface {
	// Apply returns the adjusted value, or ok false to disallow the attribute.
	//
	// elementName is the lower-case element name and attributeName the
	// lower-case attribute name, unless either is a namespaced or mixed-case
	// SVG or MathML name.  value is the attribute value without quotes and with
	// HTML entities decoded.
	Apply(elementName, attributeName, value string) (adjusted string, ok bool)
}

// An ElementPolicy can be applied to an HTML element to decide whether to allow
// it in the output, possibly after transforming its attributes.
//
// Element policies are applied after attribute policies so they can be used to
// add extra attributes.
type ElementPolicy interface {
	// Apply returns the adjusted element name and attribute list, or ok false
	// to disallow the element.
	//
	// elementName is the lower-case element name unless it is a namespaced or
	// mixed-case SVG or MathML name.  attrs is the list of alternating attribute
	// names and values; the policy may edit it, and any attributes it appends
	// are exempt from attribute policies.
	Apply(elementName string, attrs Attributes) (adjustedName string, adjustedAttrs Attributes, ok bool)
}

// identityAttributePolicy returns the value unchanged.
type identityAttributePolicy struct{}

func (identityAttributePolicy) Apply(elementName, attributeName, value string) (string, bool) {
	return value, true
}

// rejectAllAttributePolicy rejects all values.
type rejectAllAttributePolicy struct{}

func (rejectAllAttributePolicy) Apply(elementName, attributeName, value string) (string, bool) {
	return "", false
}

// IdentityAttributePolicy is an attribute policy that returns the value
// unchanged.
var IdentityAttributePolicy AttributePolicy = identityAttributePolicy{}

// RejectAllAttributePolicy is an attribute policy that rejects all values.
var RejectAllAttributePolicy AttributePolicy = rejectAllAttributePolicy{}

// identityElementPolicy returns the element unchanged.
type identityElementPolicy struct{}

func (identityElementPolicy) Apply(elementName string, attrs Attributes) (string, Attributes, bool) {
	return elementName, attrs, true
}

// rejectAllElementPolicy rejects all elements.
type rejectAllElementPolicy struct{}

func (rejectAllElementPolicy) Apply(elementName string, attrs Attributes) (string, Attributes, bool) {
	return "", nil, false
}

// IdentityElementPolicy is an element policy that returns the element
// unchanged.
var IdentityElementPolicy ElementPolicy = identityElementPolicy{}

// RejectAllElementPolicy is an element policy that rejects all elements.
var RejectAllElementPolicy ElementPolicy = rejectAllElementPolicy{}

// attributePolicyEqual reports whether two attribute policies are equivalent,
// which is what combining policies deduplicates by.
func attributePolicyEqual(a, b AttributePolicy) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if comparable, ok := a.(interface{ Equal(AttributePolicy) bool }); ok {
		return comparable.Equal(b)
	}
	if comparable, ok := b.(interface{ Equal(AttributePolicy) bool }); ok {
		return comparable.Equal(a)
	}
	return samePolicyValue(a, b)
}

// elementPolicyEqual reports whether two element policies are equivalent.
func elementPolicyEqual(a, b ElementPolicy) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if comparable, ok := a.(interface{ Equal(ElementPolicy) bool }); ok {
		return comparable.Equal(b)
	}
	if comparable, ok := b.(interface{ Equal(ElementPolicy) bool }); ok {
		return comparable.Equal(a)
	}
	return samePolicyValue(a, b)
}

// samePolicyValue reports whether two policies are the same value.  A policy
// built from a function has no value to compare, so two of them compare by
// identity, as the original's sets of them did.
func samePolicyValue(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	x, y := reflect.ValueOf(a), reflect.ValueOf(b)
	if x.Type() != y.Type() {
		return false
	}
	switch x.Kind() {
	case reflect.Pointer, reflect.UnsafePointer, reflect.Chan, reflect.Map:
		return x.Pointer() == y.Pointer()
	}
	if x.Comparable() && y.Comparable() {
		return x.Equal(y)
	}
	return false
}

// A joinableAttributePolicy is an attribute policy that asks for special
// treatment when policies are combined: the ones that share a join strategy
// are grouped and joined by it.
type joinableAttributePolicy interface {
	AttributePolicy
	// attributeJoinStrategy groups this policy with the others that share it.
	attributeJoinStrategy() attributePolicyJoinStrategy
}

// An attributePolicyJoinStrategy joins several joinable attribute policies that
// share it into one.
type attributePolicyJoinStrategy interface {
	// joinAttributePolicies joins toJoin into a single policy.
	joinAttributePolicies(toJoin []joinableAttributePolicy) joinableAttributePolicy
}

// A joinableElementPolicy is an element policy that asks for special treatment
// when policies are combined.
type joinableElementPolicy interface {
	ElementPolicy
	// elementJoinStrategy groups this policy with the others that share it.
	elementJoinStrategy() elementPolicyJoinStrategy
}

// An elementPolicyJoinStrategy joins several joinable element policies that
// share it into one.
type elementPolicyJoinStrategy interface {
	// joinElementPolicies joins toJoin into a single policy.
	joinElementPolicies(toJoin []joinableElementPolicy) joinableElementPolicy
}

// joinedAttributePolicy is an attribute policy equivalent to applying all the
// given policies in order, failing early if any of them fails.
type joinedAttributePolicy struct {
	policies []AttributePolicy
}

func (p *joinedAttributePolicy) Apply(elementName, attributeName, value string) (string, bool) {
	for _, part := range p.policies {
		adjusted, ok := part.Apply(elementName, attributeName, value)
		if !ok {
			return "", false
		}
		value = adjusted
	}
	return value, true
}

// Equal reports whether o is the same list of policies.
func (p *joinedAttributePolicy) Equal(o AttributePolicy) bool {
	other, ok := o.(*joinedAttributePolicy)
	if !ok {
		return false
	}
	if len(p.policies) != len(other.policies) {
		return false
	}
	for i, part := range p.policies {
		if !attributePolicyEqual(part, other.policies[i]) {
			return false
		}
	}
	return true
}

// joinedElementPolicy is an element policy equivalent to applying all the given
// policies in order, failing early if any of them fails.
type joinedElementPolicy struct {
	policies []ElementPolicy
}

func (p *joinedElementPolicy) Apply(elementName string, attrs Attributes) (string, Attributes, bool) {
	adjustedAttrs := attrs
	for _, part := range p.policies {
		adjustedName, adjusted, ok := part.Apply(elementName, adjustedAttrs)
		if !ok {
			return "", nil, false
		}
		elementName, adjustedAttrs = adjustedName, adjusted
	}
	return elementName, adjustedAttrs, true
}

// Equal reports whether o is the same list of policies.
func (p *joinedElementPolicy) Equal(o ElementPolicy) bool {
	other, ok := o.(*joinedElementPolicy)
	if !ok {
		return false
	}
	if len(p.policies) != len(other.policies) {
		return false
	}
	for i, part := range p.policies {
		if !elementPolicyEqual(part, other.policies[i]) {
			return false
		}
	}
	return true
}

// JoinAttributePolicies returns an attribute policy equivalent to applying all
// the given policies in order, failing early if any of them fails.
func JoinAttributePolicies(policies ...AttributePolicy) AttributePolicy {
	j := attributePolicyJoiner{}
	for _, p := range policies {
		if p != nil {
			j.unroll(p)
		}
	}
	return j.join()
}

// JoinElementPolicies returns an element policy equivalent to applying all the
// given policies in order, failing early if any of them fails.
func JoinElementPolicies(policies ...ElementPolicy) ElementPolicy {
	j := elementPolicyJoiner{}
	for _, p := range policies {
		if p != nil {
			j.unroll(p)
		}
	}
	return j.join()
}

// attributePolicyJoiner collects attribute policies to join.
type attributePolicyJoiner struct {
	// uniq holds the policies that are joined plainly, in the order added and
	// without duplicates.
	uniq []AttributePolicy
	// strategies holds the join strategies that asked for special treatment, in
	// the order their first member arrived.
	strategies []attributePolicyJoinStrategy
	// byStrategy groups the joinable policies by their strategy, parallel to
	// strategies.
	byStrategy [][]joinableAttributePolicy
}

// unroll adds one policy, splitting the ones that are already joined and
// grouping the ones that ask for a join strategy.
func (j *attributePolicyJoiner) unroll(x AttributePolicy) {
	if joined, ok := x.(*joinedAttributePolicy); ok {
		for _, part := range joined.policies {
			j.unroll(part)
		}
		return
	}
	if sj, ok := x.(joinableAttributePolicy); ok {
		if strategy := sj.attributeJoinStrategy(); strategy != nil {
			for i, s := range j.strategies {
				if s == strategy {
					if !containsJoinableAttribute(j.byStrategy[i], sj) {
						j.byStrategy[i] = append(j.byStrategy[i], sj)
					}
					return
				}
			}
			j.strategies = append(j.strategies, strategy)
			j.byStrategy = append(j.byStrategy, []joinableAttributePolicy{sj})
			return
		}
	}
	j.add(x)
}

// add records a policy to be joined plainly, unless an equivalent is already
// there.
func (j *attributePolicyJoiner) add(x AttributePolicy) {
	for _, existing := range j.uniq {
		if attributePolicyEqual(existing, x) {
			return
		}
	}
	j.uniq = append(j.uniq, x)
}

func containsJoinableAttribute(list []joinableAttributePolicy, p joinableAttributePolicy) bool {
	for _, existing := range list {
		if attributePolicyEqual(existing, p) {
			return true
		}
	}
	return false
}

func (j *attributePolicyJoiner) join() AttributePolicy {
	for _, existing := range j.uniq {
		if attributePolicyEqual(existing, rejectAllAttributePolicy{}) {
			return RejectAllAttributePolicy
		}
	}
	// Walk the strategies in the order their first member arrived, joining each
	// group as it is complete.
	strategies := append([]attributePolicyJoinStrategy(nil), j.strategies...)
	byStrategy := append([][]joinableAttributePolicy(nil), j.byStrategy...)
	for i, strategy := range strategies {
		toJoin := byStrategy[i]
		joined := strategy.joinAttributePolicies(toJoin)
		j.add(joined)
	}
	uniq := make([]AttributePolicy, 0, len(j.uniq))
	for _, existing := range j.uniq {
		if attributePolicyEqual(existing, IdentityAttributePolicy) {
			continue
		}
		uniq = append(uniq, existing)
	}
	switch len(uniq) {
	case 0:
		return IdentityAttributePolicy
	case 1:
		return uniq[0]
	default:
		return &joinedAttributePolicy{policies: uniq}
	}
}

// elementPolicyJoiner collects element policies to join.
type elementPolicyJoiner struct {
	uniq       []ElementPolicy
	strategies []elementPolicyJoinStrategy
	byStrategy [][]joinableElementPolicy
}

func (j *elementPolicyJoiner) unroll(x ElementPolicy) {
	if joined, ok := x.(*joinedElementPolicy); ok {
		for _, part := range joined.policies {
			j.unroll(part)
		}
		return
	}
	if sj, ok := x.(joinableElementPolicy); ok {
		if strategy := sj.elementJoinStrategy(); strategy != nil {
			for i, s := range j.strategies {
				if s == strategy {
					if !containsJoinableElement(j.byStrategy[i], sj) {
						j.byStrategy[i] = append(j.byStrategy[i], sj)
					}
					return
				}
			}
			j.strategies = append(j.strategies, strategy)
			j.byStrategy = append(j.byStrategy, []joinableElementPolicy{sj})
			return
		}
	}
	j.add(x)
}

func (j *elementPolicyJoiner) add(x ElementPolicy) {
	for _, existing := range j.uniq {
		if elementPolicyEqual(existing, x) {
			return
		}
	}
	j.uniq = append(j.uniq, x)
}

func containsJoinableElement(list []joinableElementPolicy, p joinableElementPolicy) bool {
	for _, existing := range list {
		if elementPolicyEqual(existing, p) {
			return true
		}
	}
	return false
}

func (j *elementPolicyJoiner) join() ElementPolicy {
	for _, existing := range j.uniq {
		if elementPolicyEqual(existing, rejectAllElementPolicy{}) {
			return RejectAllElementPolicy
		}
	}
	strategies := append([]elementPolicyJoinStrategy(nil), j.strategies...)
	byStrategy := append([][]joinableElementPolicy(nil), j.byStrategy...)
	for i, strategy := range strategies {
		joined := strategy.joinElementPolicies(byStrategy[i])
		j.add(joined)
	}
	uniq := make([]ElementPolicy, 0, len(j.uniq))
	for _, existing := range j.uniq {
		if elementPolicyEqual(existing, IdentityElementPolicy) {
			continue
		}
		uniq = append(uniq, existing)
	}
	switch len(uniq) {
	case 0:
		return IdentityElementPolicy
	case 1:
		return uniq[0]
	default:
		return &joinedElementPolicy{policies: uniq}
	}
}

// elementAndAttributePolicies encapsulates all the information needed by the
// sanitizer policy to sanitize one kind of element.
type elementAndAttributePolicies struct {
	elementName     string
	elPolicy        ElementPolicy
	attrPolicies    map[string]AttributePolicy
	attrPolicyOrder []string
	htmlTagSkipType htmlTagSkipType
}

// newElementAndAttributePolicies copies the given policies into an immutable
// set, recording the attribute names in a defined order for anything that walks
// them.
func newElementAndAttributePolicies(
	elementName string, elPolicy ElementPolicy,
	attrPolicies map[string]AttributePolicy, htmlTagSkipType htmlTagSkipType) *elementAndAttributePolicies {
	policies := make(map[string]AttributePolicy, len(attrPolicies))
	order := make([]string, 0, len(attrPolicies))
	for name, policy := range attrPolicies {
		policies[name] = policy
		order = append(order, name)
	}
	sortStrings(order)
	return &elementAndAttributePolicies{
		elementName:     elementName,
		elPolicy:        elPolicy,
		attrPolicies:    policies,
		attrPolicyOrder: order,
		htmlTagSkipType: htmlTagSkipType,
	}
}

// and combines this with p, intersecting the policies where they overlap.
func (p *elementAndAttributePolicies) and(q *elementAndAttributePolicies) *elementAndAttributePolicies {
	if p.elementName != q.elementName {
		panic("combining policies for different elements: " + p.elementName + " != " + q.elementName)
	}
	joinedAttrPolicies := map[string]AttributePolicy{}
	joinedOrder := make([]string, 0, len(p.attrPolicies)+len(q.attrPolicies))
	for _, attrName := range p.attrPolicyOrder {
		policy := p.attrPolicies[attrName]
		if b, ok := q.attrPolicies[attrName]; ok {
			policy = JoinAttributePolicies(policy, b)
		}
		joinedAttrPolicies[attrName] = policy
		joinedOrder = append(joinedOrder, attrName)
	}
	for _, attrName := range q.attrPolicyOrder {
		if _, ok := p.attrPolicies[attrName]; !ok {
			joinedAttrPolicies[attrName] = q.attrPolicies[attrName]
			joinedOrder = append(joinedOrder, attrName)
		}
	}
	return &elementAndAttributePolicies{
		elementName:     p.elementName,
		elPolicy:        JoinElementPolicies(p.elPolicy, q.elPolicy),
		attrPolicies:    joinedAttrPolicies,
		attrPolicyOrder: joinedOrder,
		htmlTagSkipType: p.htmlTagSkipType.and(q.htmlTagSkipType),
	}
}

// andGlobals mixes the global attribute policies into this, intersecting them
// with the element's own policies where they overlap.
func (p *elementAndAttributePolicies) andGlobals(
	globalAttrPolicies map[string]AttributePolicy, globalOrder []string) *elementAndAttributePolicies {
	if len(globalAttrPolicies) == 0 {
		return p
	}
	var anded map[string]AttributePolicy
	var order []string
	for _, attrName := range p.attrPolicyOrder {
		globalAttrPolicy, ok := globalAttrPolicies[attrName]
		if !ok {
			continue
		}
		attrPolicy := p.attrPolicies[attrName]
		joined := JoinAttributePolicies(attrPolicy, globalAttrPolicy)
		if !attributePolicyEqual(joined, attrPolicy) {
			if anded == nil {
				anded = make(map[string]AttributePolicy, len(p.attrPolicies))
				for name, policy := range p.attrPolicies {
					anded[name] = policy
				}
				order = append([]string(nil), p.attrPolicyOrder...)
			}
			anded[attrName] = joined
		}
	}
	for _, attrName := range globalOrder {
		if _, ok := p.attrPolicies[attrName]; !ok {
			if anded == nil {
				anded = make(map[string]AttributePolicy, len(p.attrPolicies))
				for name, policy := range p.attrPolicies {
					anded[name] = policy
				}
				order = append([]string(nil), p.attrPolicyOrder...)
			}
			anded[attrName] = globalAttrPolicies[attrName]
			order = append(order, attrName)
		}
	}
	if anded == nil {
		return p
	}
	return &elementAndAttributePolicies{
		elementName:     p.elementName,
		elPolicy:        p.elPolicy,
		attrPolicies:    anded,
		attrPolicyOrder: order,
		htmlTagSkipType: p.htmlTagSkipType,
	}
}

// sortStrings sorts a slice of strings in place.
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// htmlTagSkipType says whether an element is dropped when no attribute of it
// survives the policy.
type htmlTagSkipType int

const (
	// skip means the element is skipped when it has no attributes.
	skip htmlTagSkipType = iota
	// skipByDefault means the element is skipped by default, which a builder
	// call can reverse.
	skipByDefault
	// doNotSkip means the element is not skipped when it has no attributes.
	doNotSkip
	// doNotSkipByDefault means the element is not skipped by default, which a
	// builder call can reverse.
	doNotSkipByDefault
)

func (t htmlTagSkipType) and(s htmlTagSkipType) htmlTagSkipType {
	if t == s || s == skipByDefault {
		return t
	}
	if s == doNotSkip {
		return s
	}
	if s == doNotSkipByDefault {
		return t
	}
	return skip
}

// skipAvailability reports whether the element is skipped when attributeless.
func (t htmlTagSkipType) skipAvailability() bool {
	return t == skip || t == skipByDefault
}

// String returns the skip type's name, for the tests that report one.
func (t htmlTagSkipType) String() string {
	switch t {
	case skip:
		return "SKIP"
	case skipByDefault:
		return "SKIP_BY_DEFAULT"
	case doNotSkip:
		return "DO_NOT_SKIP"
	default:
		return "DO_NOT_SKIP_BY_DEFAULT"
	}
}

// A discardedAttributeListener receives the exact input attributes that an
// attribute policy rejects.
type discardedAttributeListener interface {
	// discardedAttribute receives the attribute's name and the value it had in
	// the input, which has not been vetted by any policy.
	discardedAttribute(name, value string)
}

// skippableElementContent are elements whose own text the policy does not
// surface when it drops them: script and style source, and fallback or metadata
// content that a browser would hide in place.  Children the policy keeps still
// render.  The tag balancer consults this list too, for start tags it drops at
// the nesting limit before the policy sees them.
var skippableElementContent = map[string]bool{
	"script": true, "style": true, "noscript": true, "nostyle": true,
	"noembed": true, "noframes": true, "iframe": true, "object": true,
	"frame": true, "frameset": true, "title": true,
}
