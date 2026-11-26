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

// The public Go API of the sanitizer.  The policy builder here returns errors
// where the original throws, and names its methods after the Java ones so that
// a policy file and a hand-written policy read the same.

package htmlsanitizer

// ElementPolicy is a policy that can be applied to an element to decide whether
// or not to allow it in the output, possibly after transforming attributes.
type ElementPolicy = elementPolicy

// AttributePolicy is a policy that can be applied to an HTML attribute to
// decide whether or not to allow it in the output, possibly after transforming
// its value.
type AttributePolicy = attributePolicy

// HtmlStreamEventReceiver receives a stream of parse events: the open and
// close of a document, the start and end tags of its elements, and its text.
type HtmlStreamEventReceiver = htmlStreamEventReceiver

// HtmlStreamEventProcessor reinterprets parse events before or after a policy
// is applied, by wrapping the receiver that sees them.
type HtmlStreamEventProcessor = htmlStreamEventProcessor

// FuncElementPolicy returns an element policy that delegates to apply, which
// returns the adjusted element name, the adjusted attributes, and whether to
// allow the element.
//
// This is the shape to use for a policy that adds or renames attributes, as
// the original's builder allows with a lambda.
func FuncElementPolicy(apply func(elementName string, attrs []string) (string, []string, bool)) ElementPolicy {
	return funcElementPolicy{fn: apply}
}

// funcElementPolicy adapts a function to the elementPolicy interface.
type funcElementPolicy struct {
	fn func(elementName string, attrs []string) (string, []string, bool)
}

func (p funcElementPolicy) apply(elementName string, attrs []string) (string, []string, bool) {
	return p.fn(elementName, attrs)
}

// HtmlStreamEventProcessorFunc adapts a function to the
// HtmlStreamEventProcessor interface, as a function type does in Go.
type HtmlStreamEventProcessorFunc func(sink HtmlStreamEventReceiver) HtmlStreamEventReceiver

func (f HtmlStreamEventProcessorFunc) wrap(sink htmlStreamEventReceiver) htmlStreamEventReceiver {
	return f(sink)
}

// IdentityElementPolicy returns an element policy that allows the element
// unchanged.
func IdentityElementPolicy() ElementPolicy { return identityElementPolicyInstance }

// RejectAllElementPolicy returns an element policy that rejects all elements.
func RejectAllElementPolicy() ElementPolicy { return rejectAllElementPolicyInstance }

// IdentityAttributePolicy returns an attribute policy that allows a value
// unchanged.
func IdentityAttributePolicy() AttributePolicy { return identityAttributePolicyInstance }

// RejectAllAttributePolicy returns an attribute policy that rejects all values.
func RejectAllAttributePolicy() AttributePolicy { return rejectAllAttributePolicyInstance }

// RenameElementPolicy returns an element policy that renames every element it
// is asked about to the given name, whatever the input element was.
func RenameElementPolicy(to string) ElementPolicy {
	return renameElementPolicy{to: to}
}

// FuncAttributePolicy returns an attribute policy that delegates to apply,
// which returns the adjusted value and whether to allow it.
//
// This is the shape to use for a policy that rewrites values, as the original's
// builder allows with a lambda.
func FuncAttributePolicy(apply func(elementName, attributeName, value string) (string, bool)) AttributePolicy {
	return funcAttributePolicy{fn: apply}
}

// funcAttributePolicy adapts a function to the attributePolicy interface.
type funcAttributePolicy struct {
	fn func(elementName, attributeName, value string) (string, bool)
}

func (p funcAttributePolicy) apply(elementName, attributeName, value string) (string, bool) {
	return p.fn(elementName, attributeName, value)
}

// renameElementPolicy renames every element to one fixed name.
type renameElementPolicy struct{ to string }

func (p renameElementPolicy) apply(elementName string, attrs []string) (string, []string, bool) {
	return p.to, attrs, true
}

// CssSchemaPropertyEntry pairs a property name with its definition, keeping the
// order a policy file listed them in.
type CssSchemaPropertyEntry struct {
	Name     string
	Property *CssProperty
}

// CssSchemaFunctionEntry pairs a function token with the schema key for its
// arguments, keeping the order a policy file listed them in.
type CssSchemaFunctionEntry struct {
	Function string
	Key      string
}

// CssSchema describes the kinds of tokens the values of named CSS properties
// can safely contain.
type CssSchema struct {
	schema *cssSchema
}

// CssDefaultSchema returns the default CSS schema.
func CssDefaultSchema() *CssSchema { return &CssSchema{schema: cssDefaultSchema} }

// CssSchemaWithProperties returns a schema that includes all and only the named
// properties, which must appear among the built-in CSS definitions.
//
// It fails if a named property is not one of those, as the original's
// IllegalArgumentException does.
func CssSchemaWithProperties(propertyNames []string) (*CssSchema, error) {
	s, err := cssSchemaWithProperties(propertyNames)
	if err != nil {
		return nil, err
	}
	return &CssSchema{schema: s}, nil
}

// CssSchemaWithPropertiesMap returns a schema that includes all and only the
// named properties, where every definition is supplied by the caller.
func CssSchemaWithPropertiesMap(properties []*CssSchemaPropertyEntry) (*CssSchema, error) {
	props := make(map[string]*cssProperty, len(properties))
	// The definitions are applied in the order the caller listed them, so a
	// later one with the same name wins, as the original's map does.
	for _, e := range properties {
		props[e.Name] = e.Property.property
	}
	s, err := cssSchemaWithPropertiesMap(props)
	if err != nil {
		return nil, err
	}
	return &CssSchema{schema: s}, nil
}

// CssSchemaUnion returns a schema that represents the union of the input
// schemas.
//
// Two schemas that define the same property differently cannot be reconciled
// automatically -- silently picking a winner would hand the caller a policy
// they did not write -- so this fails instead.  To extend or narrow a property
// that a schema already defines, say which one wins with WithOverrides.
func CssSchemaUnion(schemas ...*CssSchema) (*CssSchema, error) {
	inner := make([]*cssSchema, 0, len(schemas))
	for _, s := range schemas {
		inner = append(inner, s.schema)
	}
	s, err := cssSchemaUnion(inner...)
	if err != nil {
		return nil, err
	}
	return &CssSchema{schema: s}, nil
}

// CssSchemaIntersection returns a schema that allows only what every input
// schema allows.
//
// Where the inputs define the same property differently, the definitions are
// themselves intersected: a token group is kept only if every input allows it, a
// value only if every input lists it, and a function only if every input maps
// it to the same argument schema.  So the result is never wider than any input,
// whatever the inputs disagree about -- unlike union, which refuses to
// reconcile a disagreement at all.
//
// This is what policy combination needs: combining two policies narrows what
// either allows on its own.
func CssSchemaIntersection(schemas ...*CssSchema) (*CssSchema, error) {
	inner := make([]*cssSchema, 0, len(schemas))
	for _, s := range schemas {
		inner = append(inner, s.schema)
	}
	s, err := cssSchemaIntersection(inner...)
	if err != nil {
		return nil, err
	}
	return &CssSchema{schema: s}, nil
}

// Property returns the definition this schema uses for a property, so that it
// can be used as the basis of a modified one, or nil if this schema does not
// allow the property.
func (s *CssSchema) Property(propertyName string) *CssProperty {
	p := s.schema.property(propertyName)
	if p == nil {
		return nil
	}
	return &CssProperty{property: p}
}

// WithOverrides returns this schema with the named properties replaced or
// added.
//
// Union refuses to reconcile two definitions of the same property; this is how
// you say which one wins.  Use it to extend, narrow or replace what a schema --
// typically the default -- allows for a property, without rebuilding the schema
// from scratch.  Function keys are resolved against the combined schema, so a
// property may refer to a function this schema already defines without the
// caller having to supply that definition again.
func (s *CssSchema) WithOverrides(overrides []*CssSchemaPropertyEntry) (*CssSchema, error) {
	props := make(map[string]*cssProperty, len(overrides))
	for _, e := range overrides {
		props[e.Name] = e.Property.property
	}
	out, err := s.schema.withOverrides(props)
	if err != nil {
		return nil, err
	}
	return &CssSchema{schema: out}, nil
}

// CssProperty is the definition of one CSS property: which token groups it
// accepts, which literal values, and which functions with which argument
// schemas.
type CssProperty struct{ property *cssProperty }

// NewCssProperty describes a property's allowed tokens.
//
// Bits is a combination of the CssBit* constants; literals holds the specific
// allowed values, converted to lower case, since values are matched against a
// lower-cased token; fnKeys maps lower-case function tokens to the schema key
// for their parameters, also lower-cased for the same reason.
func NewCssProperty(bits int, literals []string, fnKeys []*CssSchemaFunctionEntry) *CssProperty {
	entries := make([][2]string, 0, len(fnKeys))
	for _, e := range fnKeys {
		entries = append(entries, [2]string{e.Function, e.Key})
	}
	return &CssProperty{property: newCssProperty(bits, literals, entries)}
}

// Token groups a CSS property's value may contain.
const (
	// CssBitQuantity is a number, with or without a unit: 4, 2px, 50%.
	CssBitQuantity = cssBitQuantity
	// CssBitHashValue is a hash colour value: #f00.
	CssBitHashValue = cssBitHashValue
	// CssBitNegative is a negative quantity: -1px.  Independent of
	// CssBitQuantity.
	CssBitNegative = cssBitNegative
	// CssBitString is a quoted string: "foo".
	CssBitString = cssBitString
	// CssBitURL is a url(...) value.  Set this only deliberately: CSS URLs are
	// fetched without user interaction, so a property that accepts one is a
	// loading vector.
	CssBitURL = cssBitURL
	// CssBitUnreservedWord is a bare word not in the literal set, emitted as a
	// quoted string.
	CssBitUnreservedWord = cssBitUnreservedWord
	// CssBitUnicodeRange is a unicode range: U+0-7F.
	CssBitUnicodeRange = cssBitUnicodeRange
)

// WithLiterals returns this property, also allowing the given values.
//
// This widens what the property accepts.  Prefer naming the exact values you
// need over reaching for a broader bit.
func (p *CssProperty) WithLiterals(extraLiterals ...string) *CssProperty {
	return &CssProperty{property: p.property.withLiterals(extraLiterals...)}
}

// WithoutLiterals returns this property, no longer allowing the given values.
//
// Values not currently allowed are ignored, so this is safe to use against a
// schema whose exact contents you have not pinned down.
func (p *CssProperty) WithoutLiterals(unwantedLiterals ...string) *CssProperty {
	return &CssProperty{property: p.property.withoutLiterals(unwantedLiterals...)}
}

// WithFunctions returns this property, also allowing the given functions.
//
// The schema must also define the keys these map to, or the functions resolve to
// the disallowed property.
func (p *CssProperty) WithFunctions(extraFnKeys []*CssSchemaFunctionEntry) *CssProperty {
	entries := make([][2]string, 0, len(extraFnKeys))
	for _, e := range extraFnKeys {
		entries = append(entries, [2]string{e.Function, e.Key})
	}
	return &CssProperty{property: p.property.withFunctions(entries)}
}
