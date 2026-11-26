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

import (
	"errors"
	"sort"
	"strings"
)

// This file describes the kinds of tokens a CSS property's value can safely
// contain.

// CssPropertyEntry pairs a property name with the definition of that property,
// for the ordered lists the schema constructors take.
type CssPropertyEntry struct {
	// Name is the property the definition describes.
	Name string
	// Property is the definition.
	Property *CssProperty
}

// The token groups a property's value may contain.  The CssProperty
// constructor takes them, so they are exported; they were previously
// package-private, which left callers guessing.
const (
	// CssBitQuantity is a number, with or without a unit: 4, 2px, 50%.
	CssBitQuantity = 1
	// CssBitHashValue is a hash colour value: #f00.
	CssBitHashValue = 2
	// CssBitNegative is a negative quantity: -1px.  Independent of
	// CssBitQuantity.
	CssBitNegative = 4
	// CssBitString is a quoted string: "foo".
	CssBitString = 8
	// CssBitURL is a url(...) value.  Set this only deliberately: CSS URLs are
	// fetched without user interaction, so a property that accepts one is a
	// loading vector.
	CssBitURL = 16
	// CssBitUnreservedWord is a bare word not in the literal set, emitted as a
	// quoted string.
	CssBitUnreservedWord = 64
	// CssBitUnicodeRange is a unicode range: U+0-7F.
	CssBitUnicodeRange = 128
)

// CssProperty describes how CSS interprets tokens after the ":" for a property.
//
// For example, if the property name "color" maps to this, then it should record
// that '#' literals are innocuous colors, and that functions like "rgb", "rgba",
// "hsl", etc. are allowed functions.
type CssProperty struct {
	// bits is a bitfield of the CssBit* constants describing groups of allowed
	// tokens.
	bits int
	// literals holds the specific allowed values, lower case.
	literals map[string]struct{}
	// fnKeys maps lower-case function tokens to the schema key for their
	// parameters.
	fnKeys map[string]string
}

// newCssProperty builds a property, lower-casing the literal and function names
// as the original does: values are matched against a lower-cased token, so a
// literal that was not lower case could never match.
func newCssProperty(bits int, literals map[string]struct{}, fnKeys map[string]string) *CssProperty {
	lower := make(map[string]struct{}, len(literals))
	for literal := range literals {
		lower[toLowerCase(literal)] = struct{}{}
	}
	lowerFns := make(map[string]string, len(fnKeys))
	for key, value := range fnKeys {
		lowerFns[toLowerCase(key)] = value
	}
	return &CssProperty{bits: bits, literals: lower, fnKeys: lowerFns}
}

// Bits returns a bitfield of the CssBit* constants describing groups of allowed
// tokens.
func (p *CssProperty) Bits() int { return p.bits }

// NewCssProperty builds a property.  The literal and function names are
// converted to lower case, since values are matched against a lower-cased
// token; a literal that was not lower case could never match.
func NewCssProperty(
	bits int, literals []string, fnKeys map[string]string) *CssProperty {
	literalSet := make(map[string]struct{}, len(literals))
	for _, literal := range literals {
		literalSet[literal] = struct{}{}
	}
	return newCssProperty(bits, literalSet, fnKeys)
}

// Literals returns the specific values this property allows.
func (p *CssProperty) Literals() map[string]struct{} { return p.literals }

// FnKeys maps lower-case function tokens such as "rgb(" to the schema key
// describing their arguments.
//
// A key named here must also be present in the schema, or the function resolves
// to CssSchema.Disallowed and its values are dropped.
func (p *CssProperty) FnKeys() map[string]string { return p.fnKeys }

// WithLiterals returns this property, also allowing the given values.
//
// This widens what the property accepts.  Prefer naming the exact values you
// need over reaching for a broader CssBit* bit.
func (p *CssProperty) WithLiterals(extraLiterals ...string) *CssProperty {
	widened := make(map[string]struct{}, len(p.literals)+len(extraLiterals))
	for literal := range p.literals {
		widened[literal] = struct{}{}
	}
	for _, literal := range extraLiterals {
		widened[toLowerCase(literal)] = struct{}{}
	}
	return newCssProperty(p.bits, widened, p.fnKeys)
}

// WithoutLiterals returns this property, no longer allowing the given values.
//
// Values not currently allowed are ignored, so this is safe to use against a
// schema whose exact contents you have not pinned down.
func (p *CssProperty) WithoutLiterals(unwantedLiterals ...string) *CssProperty {
	narrowed := make(map[string]struct{}, len(p.literals))
	for literal := range p.literals {
		narrowed[literal] = struct{}{}
	}
	for _, unwanted := range unwantedLiterals {
		delete(narrowed, toLowerCase(unwanted))
	}
	return newCssProperty(p.bits, narrowed, p.fnKeys)
}

// WithFunctions returns this property, also allowing the given functions.
//
// The schema must also define the keys these map to, or the functions resolve to
// CssSchema.Disallowed.  WithOverrides checks that for you.
func (p *CssProperty) WithFunctions(extraFnKeys map[string]string) *CssProperty {
	widened := make(map[string]string, len(p.fnKeys)+len(extraFnKeys))
	for key, value := range p.fnKeys {
		widened[key] = value
	}
	for key, value := range extraFnKeys {
		widened[key] = value
	}
	return newCssProperty(p.bits, p.literals, widened)
}

// String renders the property for debugging.
func (p *CssProperty) String() string {
	keys := make([]string, 0, len(p.literals))
	for literal := range p.literals {
		keys = append(keys, literal)
	}
	sort.Strings(keys)
	fns := make([]string, 0, len(p.fnKeys))
	for key := range p.fnKeys {
		fns = append(fns, key)
	}
	sort.Strings(fns)
	return "[CSS property bits=" + itoa(p.bits) + " literals=" +
		joinQuoted(keys) + " fns=" + joinQuoted(fns) + "]"
}

// equals reports whether two properties allow exactly the same tokens.
func (p *CssProperty) equals(other *CssProperty) bool {
	if p == other {
		return true
	}
	if p == nil || other == nil || p.bits != other.bits ||
		len(p.literals) != len(other.literals) {
		return false
	}
	for literal := range p.literals {
		if _, ok := other.literals[literal]; !ok {
			return false
		}
	}
	if len(p.fnKeys) != len(other.fnKeys) {
		return false
	}
	for key, value := range p.fnKeys {
		if other.fnKeys[key] != value {
			return false
		}
	}
	return true
}

// cssDisallowed is the property that allows nothing.
var cssDisallowed = newCssProperty(0, cssSetOf(), nil)

// cssPropertyMap holds CSS property definitions keyed by name, in the order
// their names were first added, as the original's LinkedHashMap does.
//
// Iterating a schema's properties in that order decides which of several
// conflicting definitions an error names, so it is not free to be random.
type cssPropertyMap struct {
	// names holds the keys in insertion order, without duplicates.
	names []string
	// byKey holds the definition for each name.
	byKey map[string]*CssProperty
}

// newCssPropertyMap returns an empty map.
func newCssPropertyMap() *cssPropertyMap {
	return &cssPropertyMap{byKey: make(map[string]*CssProperty)}
}

// put stores the definition for a name and returns the one it replaced, or nil
// if there was none.
func (m *cssPropertyMap) put(name string, property *CssProperty) *CssProperty {
	old, seen := m.byKey[name]
	if !seen {
		m.names = append(m.names, name)
	}
	m.byKey[name] = property
	if seen {
		return old
	}
	return nil
}

// get returns the definition for a name, and whether there is one.
func (m *cssPropertyMap) get(name string) (*CssProperty, bool) {
	p, ok := m.byKey[name]
	return p, ok
}

// has reports whether the map defines a name.
func (m *cssPropertyMap) has(name string) bool {
	_, ok := m.byKey[name]
	return ok
}

// len returns the number of definitions.
func (m *cssPropertyMap) len() int { return len(m.names) }

// CssSchema describes the kinds of tokens the CSS properties it names may safely
// contain.
type CssSchema struct {
	properties *cssPropertyMap
}

// CssSchemaWithProperties returns a schema that includes all and only the named
// properties.
//
// It is an error to mention an unknown property name.
func CssSchemaWithProperties(propertyNames []string) (CssSchema, error) {
	properties := newCssPropertyMap()
	for _, propertyName := range propertyNames {
		prop, ok := cssDefinitions[propertyName]
		if !ok {
			return CssSchema{}, errors.New(propertyName)
		}
		properties.put(propertyName, prop)
	}
	return CssSchema{properties: properties}, nil
}

// CssSchemaWithPropertiesMap returns a schema that includes all and only the
// named properties.
//
// It checks that all function keys the properties name are defined in the same
// map.
func CssSchemaWithPropertiesMap(properties []CssPropertyEntry) (CssSchema, error) {
	propertyMap := newCssPropertyMap()
	// Check that all fnKeys the properties name are defined in the same map.
	// A definition that refers to itself checks the map as far as it is built,
	// as the original does while it iterates its own map.
	for _, entry := range properties {
		name := toLowerCase(entry.Name)
		for _, fnKey := range entry.Property.fnKeys {
			if !propertyMap.has(fnKey) {
				return CssSchema{}, errors.New(
					"Property map is not self contained: \"" + name +
						"\" uses the function key \"" + fnKey +
						"\" which the map does not define." +
						"  Add it to the map, or build on a schema that already has" +
						" it with CssSchema.withOverrides.")
			}
		}
		propertyMap.put(name, entry.Property)
	}
	return CssSchema{properties: propertyMap}, nil
}

// CssSchemaUnion returns a schema that represents the union of the input
// schemas.
//
// It allows all and only CSS properties that are allowed by at least one of the
// inputs.  Two schemas that define the same property differently cannot be
// reconciled automatically -- silently picking a winner would hand the caller a
// policy they did not write -- so this reports an error instead.  To extend or
// narrow a property that a schema already defines, say which one wins with
// WithOverrides.
func CssSchemaUnion(cssSchemas ...CssSchema) (CssSchema, error) {
	if len(cssSchemas) == 1 {
		return cssSchemas[0], nil
	}
	propertyMap := newCssPropertyMap()
	for _, cssSchema := range cssSchemas {
		for _, name := range cssSchema.properties.names {
			newProp := cssSchema.properties.byKey[name]
			oldProp := propertyMap.put(name, newProp)
			if oldProp != nil && !oldProp.equals(newProp) {
				return CssSchema{}, errors.New(
					"Duplicate irreconcilable definitions for " + name)
			}
		}
	}
	return CssSchema{properties: propertyMap}, nil
}

// CssSchemaIntersection returns a schema that allows only what every input schema
// allows.
//
// Where the inputs define the same property differently, the definitions are
// themselves intersected: a token group is kept only if every input allows it, a
// value only if every input lists it, and a function only if every input maps it
// to the same argument schema.  So the result is never wider than any input,
// whatever the inputs disagree about -- unlike CssSchemaUnion, which refuses to
// reconcile a disagreement at all.
//
// This is what the policy factory's And needs: combining two policies narrows
// what either allows on its own.
func CssSchemaIntersection(cssSchemas ...CssSchema) (CssSchema, error) {
	if len(cssSchemas) == 0 {
		return CssSchema{}, errors.New("No schemas to intersect")
	}
	if len(cssSchemas) == 1 {
		return cssSchemas[0], nil
	}
	propertyMap := newCssPropertyMap()
	for _, name := range cssSchemas[0].properties.names {
		propertyMap.put(name, cssSchemas[0].properties.byKey[name])
	}
	for i := 1; i < len(cssSchemas); i++ {
		other := cssSchemas[i].properties
		// Walk the names in order, dropping the ones another schema does not
		// define and narrowing the rest, so that the order of those that
		// survive stays the order of the first schema.
		kept := make([]string, 0, propertyMap.len())
		for _, name := range propertyMap.names {
			narrower, ok := other.byKey[name]
			if !ok {
				delete(propertyMap.byKey, name)
				continue
			}
			kept = append(kept, name)
			propertyMap.byKey[name] = intersectCssProperties(
				propertyMap.byKey[name], narrower)
		}
		propertyMap.names = kept
	}
	return CssSchema{properties: propertyMap}, nil
}

// intersectCssProperties returns the definition allowing only what both of the
// inputs allow.
func intersectCssProperties(a, b *CssProperty) *CssProperty {
	if a.equals(b) {
		return a
	}
	literals := make(map[string]struct{}, len(a.literals))
	for literal := range a.literals {
		if _, ok := b.literals[literal]; ok {
			literals[literal] = struct{}{}
		}
	}
	fnKeys := make(map[string]string)
	for key, value := range a.fnKeys {
		// Keep a function only where both sides send its arguments to the same
		// schema key; two different argument schemas cannot be reconciled here
		// without inventing a third, so drop it.
		if b.fnKeys[key] == value {
			fnKeys[key] = value
		}
	}
	return newCssProperty(a.bits&b.bits, literals, fnKeys)
}

// cssSchemaIsSet reports whether a schema has been chosen, as the original's
// non-null check does.
func cssSchemaIsSet(s CssSchema) bool { return s.properties != nil }

// Equals reports whether two schemas are the same schema, as the original's
// reference equality does.  Two schemas built from the same definitions are
// still different schemas, just as two distinct objects are in the original.
func (s CssSchema) Equals(other CssSchema) bool {
	if s.properties == nil || other.properties == nil {
		return s.properties == nil && other.properties == nil
	}
	return s.properties == other.properties
}

// AllowedProperties returns the set of CSS properties allowed by this schema.
func (s CssSchema) AllowedProperties() map[string]struct{} {
	names := make(map[string]struct{}, len(s.properties.names))
	for _, name := range s.properties.names {
		names[name] = struct{}{}
	}
	return names
}

// Property returns the definition this schema uses for a property, so that it
// can be used as the basis of a modified one, or nil if this schema does not
// allow the property.
func (s CssSchema) Property(propertyName string) *CssProperty {
	return s.properties.byKey[toLowerCase(propertyName)]
}

// WithOverrides returns this schema with the named properties replaced or added.
//
// CssSchemaUnion refuses to reconcile two definitions of the same property; this
// is how you say which one wins.  Use it to extend, narrow or replace what a
// schema -- typically the default -- allows for a property, without rebuilding
// the schema from scratch.
//
// Function keys are resolved against the combined schema, so a property may
// refer to a function this schema already defines without the caller having to
// supply that definition again.
//
// This can widen what the schema accepts, which is the point, but it means the
// result is only as safe as the definitions you supply.  Adding CssBitURL to a
// property, or wiring in a function key the schema resolves loosely, opens
// whatever that implies.
func (s CssSchema) WithOverrides(overrides []CssPropertyEntry) (CssSchema, error) {
	merged := newCssPropertyMap()
	for _, name := range s.properties.names {
		merged.put(name, s.properties.byKey[name])
	}
	for _, entry := range overrides {
		merged.put(toLowerCase(entry.Name), entry.Property)
	}
	// Only the overrides can introduce a dangling function key; the schema we
	// started from was checked when it was built.
	for _, entry := range overrides {
		name := toLowerCase(entry.Name)
		for _, fnKey := range entry.Property.fnKeys {
			if !merged.has(fnKey) {
				return CssSchema{}, errors.New(
					"Override for \"" + name + "\" uses the function key \"" + fnKey +
						"\" which neither the override nor the schema defines." +
						"  Add a definition for it to the overrides.")
			}
		}
	}
	return CssSchema{properties: merged}, nil
}

// ToAttributePolicy returns an attribute policy that sanitizes a style attribute
// value against this schema, dropping every url(...) value it contains.
//
// This is the per-element counterpart of the policy builder's allowStyling,
// which applies one schema to the style attribute of every element.  Passing the
// result to an attribute builder's Matching lets different elements allow
// different CSS properties.
//
// A policy built this way is not wired to the builder's URL-in-styles policies.
// That wiring happens only inside the style attribute guard the builder
// installs, and it cannot see a policy handed to Matching.  Rather than let URLs
// through unvetted, this variant drops them all; use ToAttributePolicyWith to
// vet them yourself.
func (s CssSchema) ToAttributePolicy() AttributePolicy {
	return newStylingPolicy(s, cssURLRewriterFunc(rejectAllURLs))
}

// ToAttributePolicyWith returns an attribute policy that sanitizes a style
// attribute value against this schema, passing the content of each url(...) value
// through urlRewriter.
//
// As with ToAttributePolicy, a policy built this way is not wired to the policy
// builder's URL-in-styles policies, so vetting URLs is entirely the caller's job.
// URLs in CSS are typically loaded without user interaction, the way an img src
// is, so a greater degree of scrutiny is warranted than for a link.  If in doubt,
// prefer ToAttributePolicy, which drops them.
//
// The urlRewriter receives the decoded content of a url(...) value and returns
// the URL to use, or "" to drop it.  It is never passed an empty string.
func (s CssSchema) ToAttributePolicyWith(urlRewriter func(string) string) AttributePolicy {
	if urlRewriter == nil {
		// The original threw a NullPointerException here, which its tests
		// rely on: a rewriter that is never called still has to be one.
		panic("css: ToAttributePolicyWith urlRewriter must not be nil")
	}
	return newStylingPolicy(s, cssURLRewriterFunc(urlRewriter))
}

// rejectAllURLs drops every URL it is given.
func rejectAllURLs(string) string { return "" }

// forKey returns the schema for the named property or function key.
func (s CssSchema) forKey(propertyName string) *CssProperty {
	propertyNameCanon := toLowerCase(propertyName)
	if property, ok := s.properties.byKey[propertyNameCanon]; ok {
		return property
	}
	if strings.HasPrefix(propertyNameCanon, "-") && len(propertyNameCanon) != 0 {
		barePropertyNameCanon, ok := stripVendorPrefix(propertyNameCanon)
		if !ok {
			return cssDisallowed
		}
		if property, ok := s.properties.byKey[barePropertyNameCanon]; ok {
			return property
		}
	}
	return cssDisallowed
}

// stripVendorPrefix maps "-moz-foo" to "foo".
func stripVendorPrefix(cssKeyword string) (string, bool) {
	prefixLen := 0
	if len(cssKeyword) >= 2 {
		switch cssKeyword[1] {
		case 'm':
			if strings.HasPrefix(cssKeyword, "-ms-") {
				prefixLen = 4
			} else if strings.HasPrefix(cssKeyword, "-moz-") {
				prefixLen = 5
			}
		case 'o':
			if strings.HasPrefix(cssKeyword, "-o-") {
				prefixLen = 3
			}
		case 'w':
			if strings.HasPrefix(cssKeyword, "-webkit-") {
				prefixLen = 8
			}
		}
	}
	if prefixLen == 0 {
		return "", false
	}
	return cssKeyword[prefixLen:], true
}

// cssWideKeywords holds the CSS-wide keywords, which every CSS property accepts
// as its entire value.
//
// They only ever reset a property to a value the cascade already chose, so they
// carry no attacker-controlled content.
//
// See
// https://www.w3.org/TR/css-cascade-4/#defaulting-keywords
var cssWideKeywords = cssSetOf(
	"inherit", "initial", "revert", "revert-layer", "unset")

// CssDefaultSchema is a schema that includes only those properties on the
// default schema white-list.
var CssDefaultSchema = func() CssSchema {
	schema, err := CssSchemaWithProperties(cssDefaultWhitelistSlice)
	if err != nil {
		panic(err)
	}
	return schema
}()

// cssSetOf builds a set of the given elements.
func cssSetOf(elements ...string) map[string]struct{} {
	s := make(map[string]struct{}, len(elements))
	for _, e := range elements {
		s[e] = struct{}{}
	}
	return s
}

// cssSetUnion returns the union of the given sets.
func cssSetUnion(subsets ...map[string]struct{}) map[string]struct{} {
	size := 0
	for _, subset := range subsets {
		size += len(subset)
	}
	all := make(map[string]struct{}, size)
	for _, subset := range subsets {
		for e := range subset {
			all[e] = struct{}{}
		}
	}
	return all
}

// hasSuffix reports whether s ends with suffix.
func hasSuffix(s, suffix string) bool { return strings.HasSuffix(s, suffix) }

// joinQuoted joins names with a space for debugging output.
func joinQuoted(names []string) string {
	out := "["
	for i, name := range names {
		if i > 0 {
			out += " "
		}
		out += name
	}
	return out + "]"
}
