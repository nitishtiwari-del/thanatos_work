// Copyright (c) 2013, Mike Samuel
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
	"fmt"
	"sort"
	"strings"
)

// The bits of a CSS property describe groups of tokens its value may hold.
const (
	// BitQuantity is a number, with or without a unit: 4, 2px, 50%.
	BitQuantity = 1
	// BitHashValue is a hash colour value: #f00.
	BitHashValue = 2
	// BitNegative is a negative quantity: -1px.  It is independent of
	// BitQuantity.
	BitNegative = 4
	// BitString is a quoted string: "foo".
	BitString = 8
	// BitURL is a URL: url("foo.png").
	BitURL = 16
	// BitUnreservedWord is a bare word not in the literal set, emitted as a
	// quoted string.
	BitUnreservedWord = 64
	// BitUnicodeRange is a unicode range: U+0-7F.
	BitUnicodeRange = 128
)

// CSSProperty describes the kinds of tokens a CSS property's value can safely
// contain.
type CSSProperty struct {
	// bits is a bitfield of the Bit constants describing groups of allowed
	// tokens.
	bits int
	// literals holds the specific allowed values.
	literals map[string]bool
	// fnKeys maps the allowed function tokens to the property name that
	// describes their arguments.
	fnKeys map[string]string
}

// NewCSSProperty returns the property that allows the given token groups,
// literal values and functions.
func NewCSSProperty(bits int, literals []string, fnKeys map[string]string) *CSSProperty {
	property := &CSSProperty{
		bits:     bits,
		literals: make(map[string]bool, len(literals)),
		fnKeys:   make(map[string]string, len(fnKeys)),
	}
	for _, literal := range literals {
		property.literals[lowerCase(literal)] = true
	}
	for name, key := range fnKeys {
		property.fnKeys[lowerCase(name)] = key
	}
	return property
}

// Bits returns the bitfield describing the groups of tokens the property
// allows.
func (p *CSSProperty) Bits() int { return p.bits }

// Literals returns the specific values the property allows, in order.
func (p *CSSProperty) Literals() []string { return sortedStrings(p.literals) }

// FnKeys returns the functions the property allows, mapped to the property
// name that describes their arguments.
func (p *CSSProperty) FnKeys() map[string]string {
	out := make(map[string]string, len(p.fnKeys))
	for name, key := range p.fnKeys {
		out[name] = key
	}
	return out
}

// WithLiterals returns the property that also allows the given values.
func (p *CSSProperty) WithLiterals(extraLiterals ...string) *CSSProperty {
	widened := append(sortedStrings(p.literals), extraLiterals...)
	return NewCSSProperty(p.bits, widened, p.fnKeys)
}

// WithoutLiterals returns the property that does not allow the given values.
func (p *CSSProperty) WithoutLiterals(unwantedLiterals ...string) *CSSProperty {
	narrowed := make(map[string]bool, len(p.literals))
	for literal := range p.literals {
		narrowed[literal] = true
	}
	for _, unwanted := range unwantedLiterals {
		delete(narrowed, lowerCase(unwanted))
	}
	return NewCSSProperty(p.bits, sortedStrings(narrowed), p.fnKeys)
}

// WithFunctions returns the property that also allows the given functions.
func (p *CSSProperty) WithFunctions(extraFnKeys map[string]string) *CSSProperty {
	widened := make(map[string]string, len(p.fnKeys)+len(extraFnKeys))
	for name, key := range p.fnKeys {
		widened[name] = key
	}
	for name, key := range extraFnKeys {
		widened[name] = key
	}
	return NewCSSProperty(p.bits, sortedStrings(p.literals), widened)
}

// String describes the property for diagnostics.
func (p *CSSProperty) String() string {
	fns := make([]string, 0, len(p.fnKeys))
	for name := range p.fnKeys {
		fns = append(fns, name)
	}
	sort.Strings(fns)
	return fmt.Sprintf("[CSS property bits=%d literals=[%s] fns=[%s]",
		p.bits, strings.Join(p.Literals(), ", "), strings.Join(fns, ", ")) + "]"
}

// equals reports whether the two properties allow the same tokens.
func (p *CSSProperty) equals(o any) bool {
	other, ok := o.(*CSSProperty)
	if !ok || p.bits != other.bits || len(p.literals) != len(other.literals) ||
		len(p.fnKeys) != len(other.fnKeys) {
		return false
	}
	for literal := range p.literals {
		if !other.literals[literal] {
			return false
		}
	}
	for name, key := range p.fnKeys {
		if other.fnKeys[name] != key {
			return false
		}
	}
	return true
}

// cssDisallowed allows nothing.
var cssDisallowed = NewCSSProperty(0, nil, nil)

// CSSSchema describes the properties a style attribute may hold.
type CSSSchema struct {
	properties map[string]*CSSProperty
}

// CSSPropertyMap is a list of named CSS properties that keeps the order it
// was built in, so that the message of an error names the same property the
// caller's own order reaches first.
type CSSPropertyMap struct {
	names      []string
	properties map[string]*CSSProperty
}

// NewCSSPropertyMap returns an empty property map.
func NewCSSPropertyMap() *CSSPropertyMap {
	return &CSSPropertyMap{properties: map[string]*CSSProperty{}}
}

// Put adds or replaces the property with the given name.
func (m *CSSPropertyMap) Put(name string, property *CSSProperty) *CSSPropertyMap {
	if _, ok := m.properties[name]; !ok {
		m.names = append(m.names, name)
	}
	m.properties[name] = property
	return m
}

// Names returns the property names in the order they were added.
func (m *CSSPropertyMap) Names() []string { return m.names }

// Get returns the property with the given name.
func (m *CSSPropertyMap) Get(name string) *CSSProperty { return m.properties[name] }

// has reports whether the map defines the name.
func (m *CSSPropertyMap) has(name string) bool {
	_, ok := m.properties[name]
	return ok
}

// CSSSchemaWithPropertyNames returns a schema that allows only the given
// properties of the default definitions.
func CSSSchemaWithPropertyNames(propertyNames ...string) (*CSSSchema, error) {
	properties := make(map[string]*CSSProperty, len(propertyNames))
	for _, propertyName := range propertyNames {
		prop, ok := cssDefinitions[propertyName]
		if !ok {
			return nil, fmt.Errorf("%s", propertyName)
		}
		properties[propertyName] = prop
	}
	return &CSSSchema{properties: properties}, nil
}

// CSSSchemaWithProperties returns a schema that allows the given properties,
// which must define every function key they use.
func CSSSchemaWithProperties(properties *CSSPropertyMap) (*CSSSchema, error) {
	propertyMap := make(map[string]*CSSProperty, len(properties.names))
	for _, name := range properties.names {
		property := properties.Get(name)
		for _, fnKey := range sortedFnKeyValues(property) {
			if !properties.has(fnKey) {
				return nil, fmt.Errorf(
					"Property map is not self contained: %q uses the function key %q"+
						" which the map does not define."+
						"  Add it to the map, or build on a schema that already has"+
						" it with CssSchema.withOverrides.", name, fnKey)
			}
		}
		propertyMap[name] = property
	}
	return &CSSSchema{properties: propertyMap}, nil
}

// sortedFnKeyValues returns the property names a property's functions refer
// to, in order, so that an error names the same one on every run.
func sortedFnKeyValues(property *CSSProperty) []string {
	values := make([]string, 0, len(property.fnKeys))
	for _, value := range property.fnKeys {
		values = append(values, value)
	}
	sort.Strings(values)
	return values
}

// CSSSchemaUnion returns a schema that allows everything the given schemas
// allow, which may not define the same property differently.
func CSSSchemaUnion(cssSchemas ...*CSSSchema) (*CSSSchema, error) {
	if len(cssSchemas) == 1 {
		return cssSchemas[0], nil
	}
	propertyMap := map[string]*CSSProperty{}
	for _, cssSchema := range cssSchemas {
		for _, name := range sortedPropertyNames(cssSchema) {
			newProp := cssSchema.properties[name]
			if oldProp, ok := propertyMap[name]; ok && !oldProp.equals(newProp) {
				return nil, fmt.Errorf("Duplicate irreconcilable definitions for %s", name)
			}
			propertyMap[name] = newProp
		}
	}
	return &CSSSchema{properties: propertyMap}, nil
}

// CSSSchemaIntersection returns a schema that allows only what all the given
// schemas allow.
func CSSSchemaIntersection(cssSchemas ...*CSSSchema) (*CSSSchema, error) {
	if len(cssSchemas) == 0 {
		return nil, fmt.Errorf("No schemas to intersect")
	}
	if len(cssSchemas) == 1 {
		return cssSchemas[0], nil
	}
	propertyMap := make(map[string]*CSSProperty, len(cssSchemas[0].properties))
	for name, property := range cssSchemas[0].properties {
		propertyMap[name] = property
	}
	for _, cssSchema := range cssSchemas[1:] {
		for name, property := range propertyMap {
			narrower, ok := cssSchema.properties[name]
			if !ok {
				delete(propertyMap, name)
			} else {
				propertyMap[name] = intersectCSSProperties(property, narrower)
			}
		}
	}
	return &CSSSchema{properties: propertyMap}, nil
}

// intersectCSSProperties returns the definition allowing only what both of
// the inputs allow.
func intersectCSSProperties(a, b *CSSProperty) *CSSProperty {
	if a.equals(b) {
		return a
	}
	var literals []string
	for literal := range a.literals {
		if b.literals[literal] {
			literals = append(literals, literal)
		}
	}
	fnKeys := map[string]string{}
	for name, key := range a.fnKeys {
		if b.fnKeys[name] == key {
			fnKeys[name] = key
		}
	}
	return NewCSSProperty(a.bits&b.bits, literals, fnKeys)
}

// AllowedProperties returns the names of the properties the schema allows, in
// order.
func (s *CSSSchema) AllowedProperties() []string {
	return sortedPropertyNames(s)
}

// sortedPropertyNames returns the schema's property names in order.
func sortedPropertyNames(s *CSSSchema) []string {
	names := make([]string, 0, len(s.properties))
	for name := range s.properties {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Property returns the definition of the named property, or nil if the schema
// does not allow it.
func (s *CSSSchema) Property(propertyName string) *CSSProperty {
	return s.properties[lowerCase(propertyName)]
}

// WithOverrides returns a schema like this one but with the given properties
// replaced or added.
func (s *CSSSchema) WithOverrides(overrides *CSSPropertyMap) (*CSSSchema, error) {
	merged := make(map[string]*CSSProperty, len(s.properties)+len(overrides.names))
	for name, property := range s.properties {
		merged[name] = property
	}
	for _, name := range overrides.names {
		merged[lowerCase(name)] = overrides.Get(name)
	}
	for _, name := range overrides.names {
		for _, fnKey := range sortedFnKeyValues(overrides.Get(name)) {
			if _, ok := merged[fnKey]; !ok {
				return nil, fmt.Errorf(
					"Override for %q uses the function key %q"+
						" which neither the override nor the schema"+
						" defines.  Add a definition for it to the overrides.", name, fnKey)
			}
		}
	}
	return &CSSSchema{properties: merged}, nil
}

// ToAttributePolicy returns an attribute policy that sanitizes a style
// attribute value against the schema, dropping every URL.
func (s *CSSSchema) ToAttributePolicy() AttributePolicy {
	return &stylingPolicy{cssSchema: s, urlRewriter: rejectAllCSSURLs{}}
}

// ToAttributePolicyWithURLRewriter returns an attribute policy that sanitizes
// a style attribute value against the schema, passing each URL through
// urlRewriter, which returns false to drop it.
func (s *CSSSchema) ToAttributePolicyWithURLRewriter(urlRewriter func(url string) (string, bool)) AttributePolicy {
	return newStylingPolicy(s, urlRewriter)
}

// forKey returns the schema for the named property or function key.
func (s *CSSSchema) forKey(propertyName string) *CSSProperty {
	propertyNameCanon := lowerCase(propertyName)
	if property, ok := s.properties[propertyNameCanon]; ok {
		return property
	}
	if len(propertyNameCanon) != 0 && propertyNameCanon[0] == '-' {
		barePropertyNameCanon, ok := stripVendorPrefix(propertyNameCanon)
		if !ok {
			return cssDisallowed
		}
		if property, ok := s.properties[barePropertyNameCanon]; ok {
			return property
		}
	}
	return cssDisallowed
}

// stripVendorPrefix turns "-moz-foo" into "foo".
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

// cssWideKeywords are the keywords every property accepts.
var cssWideKeywords = []string{"inherit", "initial", "revert", "revert-layer", "unset"}

// DefaultCSSSchema is a schema that includes only those properties on the
// default allowlist.
var DefaultCSSSchema = func() *CSSSchema {
	schema, err := CSSSchemaWithPropertyNames(cssDefaultAllowlist...)
	if err != nil {
		panic(err)
	}
	return schema
}()

// unionStringSets returns the union of the given sets of literal values.
func unionStringSets(sets ...[]string) []string {
	var union []string
	seen := map[string]bool{}
	for _, set := range sets {
		for _, s := range set {
			if !seen[s] {
				seen[s] = true
				union = append(union, s)
			}
		}
	}
	return union
}
