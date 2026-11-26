package sanitizer

import "fmt"

// A CssProperty describes how CSS interprets the tokens after the ":" for a
// property.  For example, if the property name "color" maps to one, then it
// should record that '#' literals are innocuous colors, and that functions like
// "rgb", "rgba", "hsl", etc. are allowed functions.
//
// Each definition the schema uses is a distinct value, identified by its
// pointer, so that two definitions that allow the same tokens are still two
// definitions, as the original's reference equality made them.
type CssProperty struct {
	// bits is a bitfield of the bit* constants describing groups of allowed
	// tokens.
	bits int
	// literals are the specific allowed values, lower-cased, since values are
	// matched against a lower-cased token.
	literals map[string]bool
	// fnKeys maps lower-case function tokens to the schema key for their
	// parameters.
	fnKeys map[string]string
	// fnKeyOrder preserves the order the functions were named in, so that a
	// schema built from a policy file checks them in the order its author
	// wrote them.
	fnKeyOrder []string
}

// A cssFunctionKey maps a function token such as "rgb(" to the schema key for
// its arguments, such as "rgb()".
type cssFunctionKey struct {
	token     string
	schemaKey string
}

// newCSSProperty builds a property, lower-casing its literals and function
// tokens, since a literal that was not lower case could never match.
func newCSSProperty(bits int, literals []string, fnKeys []cssFunctionKey) *CssProperty {
	literalSet := make(map[string]bool, len(literals))
	for _, literal := range literals {
		literalSet[toLower(literal)] = true
	}
	fnKeyMap := make(map[string]string, len(fnKeys))
	var order []string
	for _, fnKey := range fnKeys {
		key := toLower(fnKey.token)
		if _, ok := fnKeyMap[key]; !ok {
			order = append(order, key)
		}
		fnKeyMap[key] = fnKey.schemaKey
	}
	return &CssProperty{bits: bits, literals: literalSet, fnKeys: fnKeyMap, fnKeyOrder: order}
}

// withLiterals returns this property, also allowing the given values, which are
// converted to lower case.  It widens what the property accepts; prefer naming
// the exact values needed over reaching for a broader bit.
func (p *CssProperty) withLiterals(extraLiterals []string) *CssProperty {
	widened := make(map[string]bool, len(p.literals)+len(extraLiterals))
	for literal := range p.literals {
		widened[literal] = true
	}
	for _, literal := range extraLiterals {
		widened[toLower(literal)] = true
	}
	return &CssProperty{bits: p.bits, literals: widened, fnKeys: p.fnKeys, fnKeyOrder: p.fnKeyOrder}
}

// withoutLiterals returns this property, no longer allowing the given values,
// which are matched case-insensitively.  Values not currently allowed are
// ignored, so it is safe to use against a schema whose exact contents are not
// pinned down.
func (p *CssProperty) withoutLiterals(unwantedLiterals []string) *CssProperty {
	narrowed := make(map[string]bool, len(p.literals))
	for literal := range p.literals {
		narrowed[literal] = true
	}
	for _, unwanted := range unwantedLiterals {
		delete(narrowed, toLower(unwanted))
	}
	return &CssProperty{bits: p.bits, literals: narrowed, fnKeys: p.fnKeys, fnKeyOrder: p.fnKeyOrder}
}

// withFunctions returns this property, also allowing the given functions.  The
// schema must also define the keys these map to, or the functions resolve to
// the disallowed property.
func (p *CssProperty) withFunctions(extraFnKeys []cssFunctionKey) *CssProperty {
	widened := make(map[string]string, len(p.fnKeys)+len(extraFnKeys))
	for key, value := range p.fnKeys {
		widened[key] = value
	}
	order := append([]string(nil), p.fnKeyOrder...)
	for _, fnKey := range extraFnKeys {
		key := toLower(fnKey.token)
		if _, ok := widened[key]; !ok {
			order = append(order, key)
		}
		widened[key] = fnKey.schemaKey
	}
	return &CssProperty{bits: p.bits, literals: p.literals, fnKeys: widened, fnKeyOrder: order}
}

// cssPropertyEqual reports whether two properties allow the same tokens.
func cssPropertyEqual(a, b *CssProperty) bool {
	if a == b {
		return true
	}
	if a.bits != b.bits || len(a.literals) != len(b.literals) {
		return false
	}
	for literal, allowed := range a.literals {
		if !b.literals[literal] || !allowed {
			return false
		}
	}
	return cssStringMapEqual(a.fnKeys, b.fnKeys)
}

// cssStringMapEqual reports whether two maps hold the same keys and values.
func cssStringMapEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for key, value := range a {
		other, ok := b[key]
		if !ok || other != value {
			return false
		}
	}
	return true
}

// String renders the property, for a test failure message.
func (p *CssProperty) String() string {
	return "[CSS property bits=" + itoa(p.bits) +
		" literals=" + cssStringSetString(p.literals) +
		" fns=" + cssStringMapString(p.fnKeys) + "]"
}

func cssStringSetString(set map[string]bool) string {
	keys := sortedKeysOfSet(set)
	out := "["
	for i, key := range keys {
		if i != 0 {
			out += ", "
		}
		out += key
	}
	return out + "]"
}

func cssStringMapString(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sortStrings(keys)
	out := "["
	for i, key := range keys {
		if i != 0 {
			out += ", "
		}
		out += key + "=" + m[key]
	}
	return out + "]"
}

func sortedKeysOfSet(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sortStrings(keys)
	return keys
}

// cssDisallowed allows nothing.
var cssDisallowed = &CssProperty{}

// A CssSchema describes the kinds of tokens the CSS properties it names can
// safely contain.
//
// The zero value allows nothing.
type CssSchema struct {
	properties map[string]*CssProperty
}

// A cssPropertyDefinition is one named property in a schema the caller defines.
// CssPropertyDefinition is the same type with the fields the CLI names.
type cssPropertyDefinition struct {
	name     string
	property *CssProperty
}

// A CssPropertyDefinition is one named property in a schema the caller defines:
// the property's lower-case name and its definition.
type CssPropertyDefinition struct {
	// Name is the lower-case CSS property name.
	Name string
	// Property is the definition the schema uses for it.
	Property *CssProperty
}

// cssSchemaWithPropertyNames returns a schema that includes all and only the
// named properties, which must appear in the built-in CSS definitions.  It
// returns an error naming the first one that does not.
func cssSchemaWithPropertyNames(propertyNames []string) (*CssSchema, error) {
	properties := make(map[string]*CssProperty, len(propertyNames))
	for _, propertyName := range propertyNames {
		prop, ok := cssDefinitions[propertyName]
		if !ok {
			return nil, fmt.Errorf("%s", propertyName)
		}
		properties[propertyName] = prop
	}
	return &CssSchema{properties: properties}, nil
}

// cssSchemaWithProperties returns a schema that includes all and only the named
// properties, checking that every function key a property names is defined in
// the same set.  The definitions are checked in the order given, so the error
// names the first that names a function key the set does not define.
func cssSchemaWithProperties(definitions []cssPropertyDefinition) (*CssSchema, error) {
	defined := make(map[string]bool, len(definitions))
	for _, definition := range definitions {
		defined[definition.name] = true
	}
	properties := make(map[string]*CssProperty, len(definitions))
	for _, definition := range definitions {
		for _, token := range definition.property.fnKeyOrder {
			schemaKey := definition.property.fnKeys[token]
			if !defined[schemaKey] {
				return nil, fmt.Errorf(
					"Property map is not self contained: %q uses the function key %q"+
						" which the map does not define."+
						"  Add it to the map, or build on a schema that already has"+
						" it with CssSchema.withOverrides.",
					definition.name, schemaKey)
			}
		}
		properties[definition.name] = definition.property
	}
	return &CssSchema{properties: properties}, nil
}

// unionCSSSchemas returns a schema that represents the union of the input
// schemas: it allows all and only the CSS properties that at least one of the
// inputs allows.
//
// Two schemas that define the same property differently cannot be reconciled
// automatically -- silently picking a winner would hand the caller a policy they
// did not write -- so it returns an error instead.
func unionCSSSchemas(cssSchemas ...*CssSchema) (*CssSchema, error) {
	if len(cssSchemas) == 1 {
		return cssSchemas[0], nil
	}
	properties := make(map[string]*CssProperty)
	for _, schema := range cssSchemas {
		for name, newProp := range schema.properties {
			if oldProp, ok := properties[name]; ok && !cssPropertyEqual(oldProp, newProp) {
				return nil, fmt.Errorf("Duplicate irreconcilable definitions for %s", name)
			}
			properties[name] = newProp
		}
	}
	return &CssSchema{properties: properties}, nil
}

// intersectCSSSchemas returns a schema that allows only what every input schema
// allows.  Where the inputs define the same property differently, the
// definitions are themselves intersected: a token group is kept only if every
// input allows it, a value only if every input lists it, and a function only if
// every input maps it to the same argument schema.  So the result is never wider
// than any input, whatever the inputs disagree about -- unlike union, which
// refuses to reconcile a disagreement at all.
//
// This is what PolicyFactory.and needs: combining two policies narrows what
// either allows on its own.
func intersectCSSSchemas(cssSchemas ...*CssSchema) (*CssSchema, error) {
	if len(cssSchemas) == 0 {
		return nil, fmt.Errorf("No schemas to intersect")
	}
	if len(cssSchemas) == 1 {
		return cssSchemas[0], nil
	}
	properties := make(map[string]*CssProperty, len(cssSchemas[0].properties))
	for name, property := range cssSchemas[0].properties {
		properties[name] = property
	}
	for _, schema := range cssSchemas[1:] {
		for name, property := range properties {
			narrower, ok := schema.properties[name]
			if !ok {
				delete(properties, name)
			} else {
				properties[name] = intersectCSSProperties(property, narrower)
			}
		}
	}
	return &CssSchema{properties: properties}, nil
}

// intersectCSSProperties returns the definition allowing only what both inputs
// allow.
func intersectCSSProperties(a, b *CssProperty) *CssProperty {
	if cssPropertyEqual(a, b) {
		return a
	}
	literals := make(map[string]bool, len(a.literals))
	for literal := range a.literals {
		if b.literals[literal] {
			literals[literal] = true
		}
	}
	fnKeys := make(map[string]string, len(a.fnKeys))
	var order []string
	for _, key := range a.fnKeyOrder {
		// Keep a function only where both sides send its arguments to the same
		// schema key; two different argument schemas cannot be reconciled here
		// without inventing a third, so drop it.
		if b.fnKeys[key] == a.fnKeys[key] {
			fnKeys[key] = a.fnKeys[key]
			order = append(order, key)
		}
	}
	return &CssProperty{bits: a.bits & b.bits, literals: literals,
		fnKeys: fnKeys, fnKeyOrder: order}
}

// allowedProperties returns the set of CSS properties this schema allows.
func (s *CssSchema) allowedProperties() []string {
	names := make([]string, 0, len(s.properties))
	for name := range s.properties {
		names = append(names, name)
	}
	sortStrings(names)
	return names
}

// property returns the definition this schema uses for a property, so that it
// can be used as the basis of a modified one.  The second result is false when
// this schema does not allow the property.
func (s *CssSchema) property(propertyName string) (*CssProperty, bool) {
	property, ok := s.properties[toLower(propertyName)]
	return property, ok
}

// withOverrides returns this schema with the named properties replaced or
// added, in the order given.
//
// Union refuses to reconcile two definitions of the same property; this is how
// the caller says which one wins.  Function keys are resolved against the
// combined schema, so a property may refer to a function this schema already
// defines without the caller having to supply that definition again.
func (s *CssSchema) withOverrides(
	overrides []cssPropertyDefinition) (*CssSchema, error) {
	merged := make(map[string]*CssProperty, len(s.properties)+len(overrides))
	for name, property := range s.properties {
		merged[name] = property
	}
	for _, definition := range overrides {
		merged[toLower(definition.name)] = definition.property
	}
	// Only the overrides can introduce a dangling function key; the schema we
	// started from was checked when it was built.
	for _, definition := range overrides {
		for _, token := range definition.property.fnKeyOrder {
			schemaKey := definition.property.fnKeys[token]
			if _, ok := merged[schemaKey]; !ok {
				return nil, fmt.Errorf(
					"Override for %q uses the function key %q"+
						" which neither the override nor the schema"+
						" defines.  Add a definition for it to the overrides.",
					definition.name, schemaKey)
			}
		}
	}
	return &CssSchema{properties: merged}, nil
}

// toAttributePolicy returns an attribute policy that sanitizes a style
// attribute value against this schema, dropping every url(...) value it
// contains.
//
// This is the per-element counterpart of the policy builder's allowStyling,
// which applies one schema to the style attribute of every element.  Passing
// the result to an attribute builder's matching lets different elements allow
// different CSS properties.
//
// A policy built this way is not wired to the builder's allowUrlsInStyles or
// allowUrlProtocols: that wiring happens only inside the style attribute guard
// that allowStyling installs, and it cannot see a policy handed to matching.
// Rather than let URLs through unvetted, this variant drops them all; use
// toAttributePolicyWithURLRewriter to vet them.
func (s *CssSchema) toAttributePolicy() AttributePolicy {
	return newStylingPolicy(s, rejectAllCSSURLs)
}

// toAttributePolicyWithURLRewriter returns an attribute policy that sanitizes a
// style attribute value against this schema, passing the content of each
// url(...) value through urlRewriter.  The rewriter returns the URL to use, or
// the empty string to drop it; it is never passed the empty string.
func (s *CssSchema) toAttributePolicyWithURLRewriter(
	urlRewriter func(string) string) AttributePolicy {
	return newStylingPolicyWithURLRewriter(s, urlRewriter)
}

// rejectAllCSSURLs drops every URL it is given.
func rejectAllCSSURLs(url string) string {
	return ""
}

// forKey returns the schema for the named property or function key, or the
// disallowed property when this schema does not allow it.
func (s *CssSchema) forKey(propertyName string) *CssProperty {
	propertyNameCanon := toLower(propertyName)
	if property, ok := s.properties[propertyNameCanon]; ok {
		return property
	}
	if len(propertyNameCanon) != 0 && propertyNameCanon[0] == '-' {
		barePropertyNameCanon, ok := stripVendorPrefix(propertyNameCanon)
		if ok {
			if property, ok := s.properties[barePropertyNameCanon]; ok {
				return property
			}
		}
	}
	return cssDisallowed
}

// stripVendorPrefix maps "-moz-foo" to "foo", returning false when the name
// carries no vendor prefix.
func stripVendorPrefix(cssKeyword string) (string, bool) {
	prefixLen := 0
	if len(cssKeyword) >= 2 {
		switch cssKeyword[1] {
		case 'm':
			if hasPrefix(cssKeyword, "-ms-") {
				prefixLen = 4
			} else if hasPrefix(cssKeyword, "-moz-") {
				prefixLen = 5
			}
		case 'o':
			if hasPrefix(cssKeyword, "-o-") {
				prefixLen = 3
			}
		case 'w':
			if hasPrefix(cssKeyword, "-webkit-") {
				prefixLen = 8
			}
		}
	}
	if prefixLen == 0 {
		return "", false
	}
	return cssKeyword[prefixLen:], true
}

// hasPrefix reports whether s starts with prefix.
func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

// DefaultCssSchema is the schema of decorative CSS properties that the policy
// builder's allowStyling uses: every property that changes how an element takes
// part in page layout is withheld, so a style attribute can restyle content but
// cannot reposition it, overlay something else, or hide it.
var DefaultCssSchema = func() *CssSchema {
	schema, err := cssSchemaWithPropertyNames(cssDefaultWhitelist)
	if err != nil {
		panic(err)
	}
	return schema
}()

// A CssFunctionKey maps a function token such as "rgb(" to the schema key for its
// arguments, such as "rgb()".  It is the exported form of cssFunctionKey.
type CssFunctionKey struct {
	// Token is the lower-case function token, such as "rgb(".
	Token string
	// SchemaKey is the schema key describing the function's arguments, such as
	// "rgb()".
	SchemaKey string
}

// CssSchemaWithPropertyNames returns a schema that includes all and only the
// named properties, which must appear in the built-in CSS definitions.
func CssSchemaWithPropertyNames(propertyNames []string) (*CssSchema, error) {
	return cssSchemaWithPropertyNames(propertyNames)
}

// CssSchemaWithProperties returns a schema that includes all and only the named
// properties, checking that every function key a property names is defined in the
// same set.  The definitions are checked in the order given.
func CssSchemaWithProperties(definitions []CssPropertyDefinition) (*CssSchema, error) {
	return cssSchemaWithProperties(definitionsFromExported(definitions))
}

// WithOverrides returns this schema with the named properties replaced or added,
// in the order given.  Function keys are resolved against the combined schema, so
// a property may refer to a function this schema already defines.
func (s *CssSchema) WithOverrides(
	overrides []CssPropertyDefinition) (*CssSchema, error) {
	return s.withOverrides(definitionsFromExported(overrides))
}

// definitionsFromExported converts the exported form of a definition list to the
// internal one.
func definitionsFromExported(definitions []CssPropertyDefinition) []cssPropertyDefinition {
	out := make([]cssPropertyDefinition, 0, len(definitions))
	for _, definition := range definitions {
		out = append(out, cssPropertyDefinition{
			name: definition.Name, property: definition.Property})
	}
	return out
}

// UnionCSSSchemas returns a schema that represents the union of the input
// schemas: it allows all and only the CSS properties that at least one of the
// inputs allows.  Two schemas that define the same property differently cannot be
// reconciled automatically, so it returns an error instead.
func UnionCSSSchemas(cssSchemas ...*CssSchema) (*CssSchema, error) {
	return unionCSSSchemas(cssSchemas...)
}

// IntersectCSSSchemas returns a schema that allows only what every input schema
// allows.  Intersecting none of them is meaningless rather than universal, so at
// least one is required.
func IntersectCSSSchemas(cssSchemas ...*CssSchema) (*CssSchema, error) {
	return intersectCSSSchemas(cssSchemas...)
}

// Property returns the definition this schema uses for a property, so that it can
// be used as the basis of a modified one.  The second result is false when this
// schema does not allow the property.
func (s *CssSchema) Property(propertyName string) (*CssProperty, bool) {
	return s.property(propertyName)
}

// NewCSSProperty builds a property, lower-casing its literals and function tokens.
func NewCSSProperty(bits int, literals []string, fnKeys []CssFunctionKey) *CssProperty {
	keys := make([]cssFunctionKey, 0, len(fnKeys))
	for _, fnKey := range fnKeys {
		keys = append(keys, cssFunctionKey{token: fnKey.Token, schemaKey: fnKey.SchemaKey})
	}
	return newCSSProperty(bits, literals, keys)
}

// WithLiterals returns this property, also allowing the given values, which are
// converted to lower case.  It widens what the property accepts; prefer naming
// the exact values needed over reaching for a broader bit.
func (p *CssProperty) WithLiterals(extraLiterals []string) *CssProperty {
	return p.withLiterals(extraLiterals)
}

// WithoutLiterals returns this property, no longer allowing the given values,
// which are matched case-insensitively.  Values not currently allowed are ignored,
// so it is safe to use against a schema whose exact contents are not pinned down.
func (p *CssProperty) WithoutLiterals(unwantedLiterals []string) *CssProperty {
	return p.withoutLiterals(unwantedLiterals)
}

// WithFunctions returns this property, also allowing the given functions.  The
// schema must also define the keys these map to, or the functions resolve to the
// disallowed property.
func (p *CssProperty) WithFunctions(extraFnKeys []CssFunctionKey) *CssProperty {
	keys := make([]cssFunctionKey, 0, len(extraFnKeys))
	for _, fnKey := range extraFnKeys {
		keys = append(keys, cssFunctionKey{token: fnKey.Token, schemaKey: fnKey.SchemaKey})
	}
	return p.withFunctions(keys)
}

// Bits returns the bitfield of token groups this property allows.
func (p *CssProperty) Bits() int { return p.bits }

// Literals returns the specific values this property allows.
func (p *CssProperty) Literals() []string {
	return sortedKeysOfSet(p.literals)
}

// FunctionKeys returns the function tokens this property allows, mapped to the
// schema keys for their arguments, in the order they were named.
func (p *CssProperty) FunctionKeys() []CssFunctionKey {
	var out []CssFunctionKey
	for _, token := range p.fnKeyOrder {
		out = append(out, CssFunctionKey{Token: token, SchemaKey: p.fnKeys[token]})
	}
	return out
}
