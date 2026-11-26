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
	"strings"
	"testing"
)

func TestCSSSchemaWithPropertyNames(t *testing.T) {
	schema, err := CSSSchemaWithPropertyNames("color", "font-size")
	if err != nil {
		t.Fatal(err)
	}
	if got := schema.AllowedProperties(); strings.Join(got, ",") != "color,font-size" {
		t.Errorf("AllowedProperties = %v", got)
	}
	if schema.Property("color") == nil {
		t.Error("the schema does not allow color")
	}
	if schema.Property("background") != nil {
		t.Error("the schema allows background")
	}
	if _, err := CSSSchemaWithPropertyNames("not-a-property"); err == nil ||
		err.Error() != "not-a-property" {
		t.Errorf("an unknown property name gave the error %v", err)
	}
}

func TestCSSSchemaWithPropertiesMustBeSelfContained(t *testing.T) {
	properties := NewCSSPropertyMap().
		Put("color", NewCSSProperty(BitHashValue, []string{"red"}, map[string]string{"rgb(": "rgb()"}))
	_, err := CSSSchemaWithProperties(properties)
	if err == nil {
		t.Fatal("a schema that does not define rgb() was accepted")
	}
	want := `Property map is not self contained: "color" uses the function key "rgb()"` +
		` which the map does not define.  Add it to the map, or build on a schema` +
		` that already has it with CssSchema.withOverrides.`
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}
	properties.Put("rgb()", NewCSSProperty(BitQuantity, []string{","}, nil))
	if _, err := CSSSchemaWithProperties(properties); err != nil {
		t.Errorf("a self contained schema was rejected: %v", err)
	}
}

func TestCSSSchemaUnionAndIntersection(t *testing.T) {
	colors, err := CSSSchemaWithPropertyNames("color")
	if err != nil {
		t.Fatal(err)
	}
	sizes, err := CSSSchemaWithPropertyNames("font-size")
	if err != nil {
		t.Fatal(err)
	}
	union, err := CSSSchemaUnion(colors, sizes)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(union.AllowedProperties(), ","); got != "color,font-size" {
		t.Errorf("union allows %s", got)
	}
	both, err := CSSSchemaWithPropertyNames("color", "font-size")
	if err != nil {
		t.Fatal(err)
	}
	intersection, err := CSSSchemaIntersection(both, colors)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(intersection.AllowedProperties(), ","); got != "color" {
		t.Errorf("intersection allows %s", got)
	}
	if _, err := CSSSchemaIntersection(); err == nil || err.Error() != "No schemas to intersect" {
		t.Errorf("intersecting nothing gave the error %v", err)
	}
	// A property defined two different ways cannot be unioned.
	one, err := CSSSchemaWithProperties(NewCSSPropertyMap().
		Put("color", NewCSSProperty(BitHashValue, []string{"red"}, nil)))
	if err != nil {
		t.Fatal(err)
	}
	other, err := CSSSchemaWithProperties(NewCSSPropertyMap().
		Put("color", NewCSSProperty(BitHashValue, []string{"blue"}, nil)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CSSSchemaUnion(one, other); err == nil ||
		err.Error() != "Duplicate irreconcilable definitions for color" {
		t.Errorf("a conflicting union gave the error %v", err)
	}
}

func TestCSSSchemaWithOverrides(t *testing.T) {
	widened, err := DefaultCSSSchema.WithOverrides(NewCSSPropertyMap().
		Put("color", DefaultCSSSchema.Property("color").WithLiterals("mauve")))
	if err != nil {
		t.Fatal(err)
	}
	policy := widened.ToAttributePolicy()
	if got, ok := policy.ApplyAttribute("span", "style", "color: mauve"); !ok || got != "color:mauve" {
		t.Errorf("the widened schema sanitized to %q (%v)", got, ok)
	}
	if got, _ := DefaultCSSSchema.ToAttributePolicy().
		ApplyAttribute("span", "style", "color: mauve"); got != "" {
		t.Errorf("the default schema allowed an unknown colour: %q", got)
	}
	_, err = DefaultCSSSchema.WithOverrides(NewCSSPropertyMap().
		Put("color", NewCSSProperty(BitHashValue, nil, map[string]string{"frob(": "frob()"})))
	if err == nil {
		t.Fatal("an override that does not define frob() was accepted")
	}
	want := `Override for "color" uses the function key "frob()" which neither the` +
		` override nor the schema defines.  Add a definition for it to the overrides.`
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}
}

func TestCSSSchemaForKeyStripsVendorPrefix(t *testing.T) {
	if DefaultCSSSchema.forKey("-moz-color") != DefaultCSSSchema.forKey("color") {
		t.Error("a vendor prefixed property does not reach the property it names")
	}
	if DefaultCSSSchema.forKey("-bogus-color") != cssDisallowed {
		t.Error("an unknown vendor prefix was allowed")
	}
}

func TestStylingPolicySanitizesDeclarations(t *testing.T) {
	policy := DefaultCSSSchema.ToAttributePolicy()
	tests := []struct {
		style, want string
	}{
		{"color: red", "color:red"},
		{"COLOR: RED", "color:red"},
		{"color:#F00", "color:#f00"},
		{"color: expression(alert(1))", ""},
		{"font-family: Arial, sans-serif", "font-family:'Arial' , sans-serif"},
		{"width: calc(100% - 10px)", "width:calc( 100% - 10px )"},
		{"color: rgb(1,2,3)", "color:rgb( 1 , 2 , 3 )"},
		{"background: url(javascript:alert(1))", ""},
		{"color: red !important", "color:red !important"},
		{"color: red; bogus: 1; font-size: 2em", "color:red;font-size:2em"},
		{"color: red /* comment */", "color:red"},
		{"color:", ""},
	}
	for _, test := range tests {
		got, ok := policy.ApplyAttribute("span", "style", test.style)
		if test.want == "" {
			if ok {
				t.Errorf("style %q was allowed as %q", test.style, got)
			}
			continue
		}
		if !ok || got != test.want {
			t.Errorf("style %q sanitized to %q (%v), want %q", test.style, got, ok, test.want)
		}
	}
}

func TestCSSTokensNormalizesValues(t *testing.T) {
	tests := []struct {
		css, want string
	}{
		{"color:red", "color:red"},
		{"color : red", "color : red"},
		{"/* c */color:red", "color:red"},
		{"color:RED", "color:RED"},
		{"width:.5px", "width:0.5px"},
		{"width:1.50px", "width:1.5px"},
		{"width:+1e2px", "width:1e2px"},
		{"content:'a\\62 c'", "content:'abc'"},
		{"color:#ABC", "color:#ABC"},
		{"a{b:c}", "a{b:c}"},
		{"a(", "a()"},
	}
	for _, test := range tests {
		if got := lexCSS(test.css).normalizedCSS; got != test.want {
			t.Errorf("lexCSS(%q) = %q, want %q", test.css, got, test.want)
		}
	}
}
