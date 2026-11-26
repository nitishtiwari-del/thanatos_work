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

// Token groups a CSS property's value may contain.
const (
	// cssBitQuantity is a number, with or without a unit: 4, 2px, 50%.
	cssBitQuantity = 1
	// cssBitHashValue is a hash colour value: #f00.
	cssBitHashValue = 2
	// cssBitNegative is a negative quantity: -1px.  Independent of
	// cssBitQuantity.
	cssBitNegative = 4
	// cssBitString is a quoted string: "foo".
	cssBitString = 8
	// cssBitURL is a url(...) value.  Set this only deliberately: CSS URLs are
	// fetched without user interaction, so a property that accepts one is a
	// loading vector.
	cssBitURL = 16
	// cssBitUnreservedWord is a bare word not in the literal set, emitted as a
	// quoted string.
	cssBitUnreservedWord = 64
	// cssBitUnicodeRange is a unicode range: U+0-7F.
	cssBitUnicodeRange = 128
)

// cssProperty describes how CSS interprets the tokens after the ":" for one
// property.  For example, the property name "color" records that '#'
// literals are innocuous colors, and that functions like "rgb", "rgba",
// "hsl" and others are allowed functions.
type cssProperty struct {
	// bits is a bitfield of the cssBit* constants describing groups of allowed
	// tokens.
	bits int
	// literals holds the specific allowed values, lower-case.
	literals map[string]bool
	// fnKeys maps lower-case function tokens to the schema key for their
	// parameters.
	fnKeys map[string]string
}

// cssPropertySchema is an alias used where the builder API needs a named type.
//
// The original exposes CssSchema.Property as a public type with a
// constructor, accessors and the withLiterals, withoutLiterals and
// withFunctions operations; this port keeps the type unexported and exposes
// those operations as functions on it.
type cssPropertySchema = cssProperty

// newCssProperty describes a property's allowed tokens.
//
// bits is a bitfield of the cssBit* constants; literals holds the specific
// allowed values, converted to lower case, since values are matched against a
// lower-cased token; fnKeys maps lower-case function tokens to the schema key
// for their parameters, also lower-cased for the same reason.
func newCssProperty(bits int, literals []string, fnKeys [][2]string) *cssProperty {
	literalsBuilder := make(map[string]bool, len(literals))
	for _, literal := range literals {
		literalsBuilder[toLowerCase(literal)] = true
	}
	fnKeysBuilder := make(map[string]string, len(fnKeys))
	for _, e := range fnKeys {
		fnKeysBuilder[toLowerCase(e[0])] = e[1]
	}
	return &cssProperty{
		bits:     bits,
		literals: literalsBuilder,
		fnKeys:   fnKeysBuilder,
	}
}

// withLiterals returns this property, also allowing the given values.
//
// This widens what the property accepts.  Prefer naming the exact values you
// need over reaching for a broader bit.
func (p *cssProperty) withLiterals(extraLiterals ...string) *cssProperty {
	widened := make(map[string]bool, len(p.literals)+len(extraLiterals))
	for literal := range p.literals {
		widened[literal] = true
	}
	for _, extra := range extraLiterals {
		widened[toLowerCase(extra)] = true
	}
	return &cssProperty{bits: p.bits, literals: widened, fnKeys: p.fnKeys}
}

// withoutLiterals returns this property, no longer allowing the given values.
//
// Values not currently allowed are ignored, so this is safe to use against a
// schema whose exact contents you have not pinned down.
func (p *cssProperty) withoutLiterals(unwantedLiterals ...string) *cssProperty {
	narrowed := make(map[string]bool, len(p.literals))
	for literal := range p.literals {
		narrowed[literal] = true
	}
	for _, unwanted := range unwantedLiterals {
		delete(narrowed, toLowerCase(unwanted))
	}
	return &cssProperty{bits: p.bits, literals: narrowed, fnKeys: p.fnKeys}
}

// withFunctions returns this property, also allowing the given functions.
//
// The schema must also define the keys these map to, or the functions resolve
// to the disallowed property.  cssSchemaWithOverrides checks that.
func (p *cssProperty) withFunctions(extraFnKeys [][2]string) *cssProperty {
	widened := make(map[string]string, len(p.fnKeys)+len(extraFnKeys))
	for k, v := range p.fnKeys {
		widened[k] = v
	}
	for _, e := range extraFnKeys {
		widened[toLowerCase(e[0])] = e[1]
	}
	return &cssProperty{bits: p.bits, literals: p.literals, fnKeys: widened}
}

// equal reports whether two properties allow the same tokens.
func (p *cssProperty) equal(other *cssProperty) bool {
	if p == other {
		return true
	}
	if p == nil || other == nil {
		return false
	}
	if p.bits != other.bits || len(p.literals) != len(other.literals) ||
		len(p.fnKeys) != len(other.fnKeys) {
		return false
	}
	for k := range p.literals {
		if !other.literals[k] {
			return false
		}
	}
	for k, v := range p.fnKeys {
		if other.fnKeys[k] != v {
			return false
		}
	}
	return true
}

// cssDisallowed is the property that allows nothing.
var cssDisallowed = &cssProperty{
	bits:     0,
	literals: map[string]bool{},
	fnKeys:   map[string]string{},
}

// cssWideKeywords are the CSS-wide keywords, which every CSS property accepts
// as its entire value.  They only ever reset a property to a value the cascade
// already chose, so they carry no attacker-controlled content.
var cssWideKeywords = stringSet(
	"inherit", "initial", "revert", "revert-layer", "unset")

// cssSchema describes the kinds of tokens the values of named CSS properties
// can safely contain.
type cssSchema struct {
	properties map[string]*cssProperty
}

// cssSchemaWithProperties returns a schema that includes all and only the named
// properties, which must appear among the built-in CSS definitions.
func cssSchemaWithProperties(propertyNames []string) (*cssSchema, error) {
	propertiesBuilder := make(map[string]*cssProperty, len(propertyNames))
	for _, propertyName := range propertyNames {
		prop, ok := cssDefinitions[propertyName]
		if !ok {
			return nil, fmt.Errorf("%s", propertyName)
		}
		propertiesBuilder[propertyName] = prop
	}
	return &cssSchema{properties: propertiesBuilder}, nil
}

// cssSchemaWithPropertiesMap returns a schema that includes all and only the
// named properties, where every definition is supplied by the caller.
func cssSchemaWithPropertiesMap(properties map[string]*cssProperty) (*cssSchema, error) {
	propertyMapBuilder := make(map[string]*cssProperty, len(properties))
	// Check that all fnKeys are defined in properties.
	for name, property := range properties {
		for _, fnKey := range property.fnKeys {
			if _, ok := properties[fnKey]; !ok {
				return nil, fmt.Errorf(
					"Property map is not self contained: \"%s\" uses the function key \"%s\""+
						" which the map does not define."+
						"  Add it to the map, or build on a schema that already has"+
						" it with CssSchema.withOverrides.",
					name, fnKey)
			}
		}
		propertyMapBuilder[name] = property
	}
	return &cssSchema{properties: propertyMapBuilder}, nil
}

// cssSchemaUnion returns a schema that represents the union of the input
// schemas: it allows all and only the CSS properties that at least one input
// allows.
//
// Two schemas that define the same property differently cannot be reconciled
// automatically -- silently picking a winner would hand the caller a policy
// they did not write -- so this fails instead.  To extend or narrow a property
// that a schema already defines, say which one wins with withOverrides.
func cssSchemaUnion(cssSchemas ...*cssSchema) (*cssSchema, error) {
	if len(cssSchemas) == 1 {
		return cssSchemas[0], nil
	}
	propertyMapBuilder := map[string]*cssProperty{}
	for _, cssSchema := range cssSchemas {
		for name, newProp := range cssSchema.properties {
			oldProp, present := propertyMapBuilder[name]
			if present && !oldProp.equal(newProp) {
				return nil, fmt.Errorf("Duplicate irreconcilable definitions for %s", name)
			}
			propertyMapBuilder[name] = newProp
		}
	}
	return &cssSchema{properties: propertyMapBuilder}, nil
}

// cssSchemaIntersection returns a schema that allows only what every input
// schema allows.
//
// Where the inputs define the same property differently, the definitions are
// themselves intersected: a token group is kept only if every input allows it,
// a value only if every input lists it, and a function only if every input
// maps it to the same argument schema.  So the result is never wider than any
// input, whatever the inputs disagree about -- unlike union, which refuses to
// reconcile a disagreement at all.
//
// This is what policy combination needs: combining two policies narrows what
// either allows on its own.
func cssSchemaIntersection(cssSchemas ...*cssSchema) (*cssSchema, error) {
	if len(cssSchemas) == 0 {
		return nil, fmt.Errorf("No schemas to intersect")
	}
	if len(cssSchemas) == 1 {
		return cssSchemas[0], nil
	}
	propertyMapBuilder := make(map[string]*cssProperty, len(cssSchemas[0].properties))
	for k, v := range cssSchemas[0].properties {
		propertyMapBuilder[k] = v
	}
	for i := 1; i < len(cssSchemas); i++ {
		other := cssSchemas[i].properties
		for name, prop := range propertyMapBuilder {
			narrower, ok := other[name]
			if !ok {
				delete(propertyMapBuilder, name)
			} else {
				propertyMapBuilder[name] = cssIntersectProperties(prop, narrower)
			}
		}
	}
	return &cssSchema{properties: propertyMapBuilder}, nil
}

// cssIntersectProperties returns the definition allowing only what both of the
// inputs allow.
func cssIntersectProperties(a, b *cssProperty) *cssProperty {
	if a.equal(b) {
		return a
	}
	literals := make(map[string]bool, len(a.literals))
	for literal := range a.literals {
		if b.literals[literal] {
			literals[literal] = true
		}
	}
	fnKeys := make(map[string]string, len(a.fnKeys))
	for k, v := range a.fnKeys {
		// Keep a function only where both sides send its arguments to the same
		// schema key; two different argument schemas cannot be reconciled here
		// without inventing a third, so drop it.
		if b.fnKeys[k] == v {
			fnKeys[k] = v
		}
	}
	return &cssProperty{bits: a.bits & b.bits, literals: literals, fnKeys: fnKeys}
}

// allowedProperties returns the set of CSS properties this schema allows.
func (s *cssSchema) allowedProperties() []string {
	names := make([]string, 0, len(s.properties))
	for name := range s.properties {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// property returns the definition this schema uses for a property, so that it
// can be used as the basis of a modified one, or nil if this schema does not
// allow the property.
//
// propertyName is a lower-case CSS property name, or a schema key for a
// function's arguments such as "rgb()".
func (s *cssSchema) property(propertyName string) *cssProperty {
	return s.properties[toLowerCase(propertyName)]
}

// withOverrides returns this schema with the named properties replaced or
// added.
//
// Union refuses to reconcile two definitions of the same property; this is how
// you say which one wins.  Use it to extend, narrow or replace what a schema
// -- typically the default -- allows for a property, without rebuilding the
// schema from scratch.  Function keys are resolved against the combined
// schema, so a property may refer to a function this schema already defines
// without the caller having to supply that definition again.
//
// This can widen what the schema accepts, which is the point, but it means the
// result is only as safe as the definitions you supply.  Adding cssBitURL to a
// property, or wiring in a function key the schema resolves loosely, opens
// whatever that implies.
func (s *cssSchema) withOverrides(overrides map[string]*cssProperty) (*cssSchema, error) {
	merged := make(map[string]*cssProperty, len(s.properties)+len(overrides))
	for k, v := range s.properties {
		merged[k] = v
	}
	for name, prop := range overrides {
		merged[toLowerCase(name)] = prop
	}
	// Only the overrides can introduce a dangling function key; the schema we
	// started from was checked when it was built.
	for name, prop := range overrides {
		for _, fnKey := range prop.fnKeys {
			if _, ok := merged[fnKey]; !ok {
				return nil, fmt.Errorf(
					"Override for \"%s\" uses the function key \"%s\" which neither the"+
						" override nor the schema defines."+
						"  Add a definition for it to the overrides.",
					name, fnKey)
			}
		}
	}
	return &cssSchema{properties: merged}, nil
}

// forKey returns the schema for the named property or function key.
func (s *cssSchema) forKey(propertyName string) *cssProperty {
	propertyNameCanon := toLowerCase(propertyName)
	property := s.properties[propertyNameCanon]
	if property != nil {
		return property
	}
	if n := len(propertyNameCanon); n != 0 && propertyNameCanon[0] == '-' {
		barePropertyNameCanon := cssStripVendorPrefix(propertyNameCanon)
		if barePropertyNameCanon == "" {
			return cssDisallowed
		}
		property = s.properties[barePropertyNameCanon]
		if property != nil {
			return property
		}
	}
	return cssDisallowed
}

// cssStripVendorPrefix turns "-moz-foo" into "foo".
func cssStripVendorPrefix(cssKeyword string) string {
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
		return ""
	}
	return cssKeyword[prefixLen:]
}

// cssDefaultSchema is a schema that includes only the properties on the
// default schema white-list.
var cssDefaultSchema = func() *cssSchema {
	properties := make(map[string]*cssProperty, len(cssDefaultWhitelist))
	for name := range cssDefaultWhitelist {
		properties[name] = cssDefinitions[name]
	}
	return &cssSchema{properties: properties}
}()

// cssDefaultSchemaDefault is the default schema, as the public API names it.
const cssDefaultSchemaName = "default"
