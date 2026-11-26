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

package main

import (
	"os"

	sanitizer "github.com/OWASP/java-html-sanitizer"
	"github.com/OWASP/java-html-sanitizer/examples"
)

// policySource is a policy named on the command line or a policy file.
type policySource struct {
	name   string
	path   string
	isFile bool
}

// combinedFactory returns the factory that allows what all the given policies
// allow, combined left to right.
func combinedFactory(sources []policySource) (*sanitizer.PolicyFactory, error) {
	var factory *sanitizer.PolicyFactory
	for _, source := range sources {
		var next *sanitizer.PolicyFactory
		var err error
		if source.isFile {
			next, err = factoryFromFile(source.path)
		} else {
			next, err = namedFactory(source.name)
		}
		if err != nil {
			return nil, err
		}
		if factory == nil {
			factory = next
		} else {
			factory = factory.And(next)
		}
	}
	return factory, nil
}

// namedFactory returns the prepackaged or example policy with the given name.
func namedFactory(name string) (*sanitizer.PolicyFactory, error) {
	switch name {
	case "formatting":
		return sanitizer.Formatting(), nil
	case "blocks":
		return sanitizer.Blocks(), nil
	case "styles":
		return sanitizer.Styles(), nil
	case "links":
		return sanitizer.Links(), nil
	case "tables":
		return sanitizer.Tables(), nil
	case "images":
		return sanitizer.Images(), nil
	case "ebay":
		return examples.EbayPolicy(), nil
	case "slashdot":
		return examples.SlashdotPolicy(), nil
	case "urltext":
		return examples.URLTextPolicy(), nil
	default:
		return nil, &usageError{"unknown policy " + name}
	}
}

// factoryFromFile builds a policy from the steps in a JSON policy file.
func factoryFromFile(path string) (*sanitizer.PolicyFactory, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, &usageError{"cannot read " + path}
	}
	document, err := parseJSON(string(text))
	if err != nil {
		return nil, &usageError{"policy file is not valid JSON"}
	}
	if document.kind != jsonArray {
		return nil, &usageError{"policy file must be a JSON array of steps"}
	}
	b := sanitizer.NewPolicyBuilder()
	for _, step := range document.arr {
		if err := applyStep(b, step); err != nil {
			return nil, err
		}
	}
	return b.ToFactory()
}

// builderMethods names the builder methods a policy step may call.
var builderMethods = map[string]bool{
	"allowElements": true, "disallowElements": true,
	"allowCommonInlineFormattingElements": true, "allowCommonBlockElements": true,
	"allowTextIn": true, "disallowTextIn": true,
	"allowWithoutAttributes": true, "disallowWithoutAttributes": true,
	"allowAttributes": true, "disallowAttributes": true,
	"requireRelNofollowOnLinks": true, "requireRelsOnLinks": true,
	"skipRelsOnLinks":   true,
	"allowUrlProtocols": true, "disallowUrlProtocols": true,
	"allowStandardUrlProtocols": true, "allowOnlyRelativeUrls": true,
	"allowStyling": true, "allowUrlsInStyles": true,
}

// applyStep applies one step of a policy file to the builder.
func applyStep(b *sanitizer.PolicyBuilder, step *jsonValue) error {
	if step.kind != jsonObject {
		return &usageError{"a policy step must be a JSON object"}
	}
	method := ""
	for _, key := range step.obj.keys {
		if builderMethods[key] {
			if method != "" {
				return &usageError{"a policy step names more than one builder method"}
			}
			method = key
		}
	}
	if method == "" {
		return &usageError{"a policy step names no builder method"}
	}
	var extra []string
	for _, key := range step.obj.keys {
		if key != method {
			extra = append(extra, key)
		}
	}
	arg := step.obj.get(method)
	switch method {
	case "allowElements":
		if err := allowExtra(extra, "renameTo"); err != nil {
			return err
		}
		names, err := jsonStrings(arg)
		if err != nil {
			return err
		}
		if renameTo := step.obj.get("renameTo"); renameTo != nil {
			to, err := jsonString(renameTo)
			if err != nil {
				return err
			}
			b.AllowElementsWithPolicy(sanitizer.NewElementPolicy(
				func(elementName string, attrs []string) (string, []string, bool) {
					return to, attrs, true
				}), names...)
		} else {
			b.AllowElements(names...)
		}
		return nil
	case "allowAttributes", "disallowAttributes":
		if err := allowExtra(extra, "matching", "globally", "onElements"); err != nil {
			return err
		}
		names, err := jsonStrings(arg)
		if err != nil {
			return err
		}
		var ab *sanitizer.AttributeBuilder
		if method == "allowAttributes" {
			ab = b.AllowAttributes(names...)
		} else {
			ab = b.DisallowAttributes(names...)
		}
		if matching := step.obj.get("matching"); matching != nil {
			matchers, err := jsonList(matching)
			if err != nil {
				return err
			}
			for _, matcher := range matchers {
				if matcher.kind == jsonObject {
					for _, key := range matcher.obj.keys {
						if key != "values" && key != "ignoreCase" {
							return &usageError{"unknown matcher key " + key}
						}
					}
					ignoreCase := false
					if ic := matcher.obj.get("ignoreCase"); ic != nil {
						if ignoreCase, err = jsonBoolOf(ic); err != nil {
							return err
						}
					}
					values, err := jsonStrings(matcher.obj.get("values"))
					if err != nil {
						return err
					}
					ab.MatchingValues(ignoreCase, values...)
				} else {
					policy, err := attributePolicy(matcher)
					if err != nil {
						return err
					}
					ab.Matching(policy)
				}
			}
		}
		globally := step.obj.get("globally") != nil
		if globally == (step.obj.get("onElements") != nil) {
			return &usageError{"an attribute step needs exactly one of globally and onElements"}
		}
		if globally {
			on, err := jsonBoolOf(step.obj.get("globally"))
			if err != nil {
				return err
			}
			if !on {
				return &usageError{"globally must be true"}
			}
			ab.Globally()
		} else {
			elements, err := jsonStrings(step.obj.get("onElements"))
			if err != nil {
				return err
			}
			ab.OnElements(elements...)
		}
		return nil
	case "allowStyling":
		if err := allowExtra(extra); err != nil {
			return err
		}
		if arg.kind == jsonBoolValue && arg.b {
			b.AllowStyling()
			return nil
		}
		schema, err := cssSchema(arg)
		if err != nil {
			return err
		}
		b.AllowStylingWithSchema(schema)
		return nil
	case "allowUrlsInStyles":
		if err := allowExtra(extra); err != nil {
			return err
		}
		policy, err := attributePolicy(arg)
		if err != nil {
			return err
		}
		b.AllowURLsInStyles(policy)
		return nil
	}
	if err := allowExtra(extra); err != nil {
		return err
	}
	switch method {
	case "disallowElements":
		names, err := jsonStrings(arg)
		if err != nil {
			return err
		}
		b.DisallowElements(names...)
	case "allowCommonInlineFormattingElements":
		if err := flag(arg); err != nil {
			return err
		}
		b.AllowCommonInlineFormattingElements()
	case "allowCommonBlockElements":
		if err := flag(arg); err != nil {
			return err
		}
		b.AllowCommonBlockElements()
	case "allowTextIn":
		names, err := jsonStrings(arg)
		if err != nil {
			return err
		}
		b.AllowTextIn(names...)
	case "disallowTextIn":
		names, err := jsonStrings(arg)
		if err != nil {
			return err
		}
		b.DisallowTextIn(names...)
	case "allowWithoutAttributes":
		names, err := jsonStrings(arg)
		if err != nil {
			return err
		}
		b.AllowWithoutAttributes(names...)
	case "disallowWithoutAttributes":
		names, err := jsonStrings(arg)
		if err != nil {
			return err
		}
		b.DisallowWithoutAttributes(names...)
	case "requireRelNofollowOnLinks":
		if err := flag(arg); err != nil {
			return err
		}
		b.RequireRelNofollowOnLinks()
	case "requireRelsOnLinks":
		rels, err := jsonStrings(arg)
		if err != nil {
			return err
		}
		b.RequireRelsOnLinks(rels...)
	case "skipRelsOnLinks":
		rels, err := jsonStrings(arg)
		if err != nil {
			return err
		}
		b.SkipRelsOnLinks(rels...)
	case "allowUrlProtocols":
		protocols, err := jsonStrings(arg)
		if err != nil {
			return err
		}
		b.AllowURLProtocols(protocols...)
	case "disallowUrlProtocols":
		protocols, err := jsonStrings(arg)
		if err != nil {
			return err
		}
		b.DisallowURLProtocols(protocols...)
	case "allowStandardUrlProtocols":
		if err := flag(arg); err != nil {
			return err
		}
		b.AllowStandardURLProtocols()
	case "allowOnlyRelativeUrls":
		if err := flag(arg); err != nil {
			return err
		}
		b.AllowOnlyRelativeURLs()
	default:
		return &usageError{"unknown builder method " + method}
	}
	return nil
}

// allowExtra rejects the keys of a step that its builder method does not
// take.
func allowExtra(extra []string, allowed ...string) error {
	for _, key := range extra {
		found := false
		for _, name := range allowed {
			if key == name {
				found = true
				break
			}
		}
		if !found {
			return &usageError{"unexpected key " + key}
		}
	}
	return nil
}

// attributePolicy returns the named attribute policy.
func attributePolicy(v *jsonValue) (sanitizer.AttributePolicy, error) {
	if v != nil && v.kind == jsonStringValue {
		switch v.str {
		case "identity":
			return sanitizer.IdentityAttributePolicy, nil
		case "reject":
			return sanitizer.RejectAllAttributePolicy, nil
		}
	}
	return nil, &usageError{"unknown attribute policy"}
}

// cssSchema builds the CSS schema a policy file describes.
func cssSchema(v *jsonValue) (*sanitizer.CSSSchema, error) {
	if v != nil && v.kind == jsonStringValue && v.str == "default" {
		return sanitizer.DefaultCSSSchema, nil
	}
	if v == nil || v.kind != jsonObject || len(v.obj.keys) == 0 {
		return nil, &usageError{`a schema must be "default" or a JSON object`}
	}
	if v.obj.get("base") != nil || v.obj.get("overrides") != nil {
		if len(v.obj.keys) != 2 || v.obj.get("base") == nil || v.obj.get("overrides") == nil {
			return nil, &usageError{"an override schema needs exactly base and overrides"}
		}
		base, err := cssSchema(v.obj.get("base"))
		if err != nil {
			return nil, err
		}
		overrides, err := cssProperties(v.obj.get("overrides"))
		if err != nil {
			return nil, err
		}
		return base.WithOverrides(overrides)
	}
	if len(v.obj.keys) != 1 {
		return nil, &usageError{"a schema object has exactly one key"}
	}
	key := v.obj.keys[0]
	value := v.obj.get(key)
	switch key {
	case "properties":
		names, err := jsonStrings(value)
		if err != nil {
			return nil, err
		}
		return sanitizer.CSSSchemaWithPropertyNames(names...)
	case "define":
		properties, err := cssProperties(value)
		if err != nil {
			return nil, err
		}
		return sanitizer.CSSSchemaWithProperties(properties)
	case "union":
		schemas, err := cssSchemas(value)
		if err != nil {
			return nil, err
		}
		return sanitizer.CSSSchemaUnion(schemas...)
	case "intersection":
		schemas, err := cssSchemas(value)
		if err != nil {
			return nil, err
		}
		return sanitizer.CSSSchemaIntersection(schemas...)
	default:
		return nil, &usageError{"unknown schema key " + key}
	}
}

// cssSchemas builds a list of schemas.
func cssSchemas(v *jsonValue) ([]*sanitizer.CSSSchema, error) {
	list, err := jsonList(v)
	if err != nil {
		return nil, err
	}
	schemas := make([]*sanitizer.CSSSchema, 0, len(list))
	for _, element := range list {
		schema, err := cssSchema(element)
		if err != nil {
			return nil, err
		}
		schemas = append(schemas, schema)
	}
	return schemas, nil
}

// cssProperties builds a map of CSS property definitions, in file order.
func cssProperties(v *jsonValue) (*sanitizer.CSSPropertyMap, error) {
	object, err := jsonObjectOf(v)
	if err != nil {
		return nil, err
	}
	properties := sanitizer.NewCSSPropertyMap()
	for _, name := range object.keys {
		property, err := cssProperty(object.get(name))
		if err != nil {
			return nil, err
		}
		properties.Put(name, property)
	}
	return properties, nil
}

// cssProperty builds one CSS property definition.
func cssProperty(v *jsonValue) (*sanitizer.CSSProperty, error) {
	object, err := jsonObjectOf(v)
	if err != nil {
		return nil, err
	}
	if like := object.get("like"); like != nil {
		for _, key := range object.keys {
			switch key {
			case "like", "withLiterals", "withoutLiterals", "withFunctions":
			default:
				return nil, &usageError{"unknown property key " + key}
			}
		}
		name, err := jsonString(like)
		if err != nil {
			return nil, err
		}
		p := sanitizer.DefaultCSSSchema.Property(name)
		if p == nil {
			return nil, &policyError{"unknown property " + name}
		}
		if with := object.get("withLiterals"); with != nil {
			literals, err := jsonStrings(with)
			if err != nil {
				return nil, err
			}
			p = p.WithLiterals(literals...)
		}
		if without := object.get("withoutLiterals"); without != nil {
			literals, err := jsonStrings(without)
			if err != nil {
				return nil, err
			}
			p = p.WithoutLiterals(literals...)
		}
		if with := object.get("withFunctions"); with != nil {
			fns, _, err := stringMap(with)
			if err != nil {
				return nil, err
			}
			p = p.WithFunctions(fns)
		}
		return p, nil
	}
	for _, key := range object.keys {
		switch key {
		case "bits", "literals", "functions":
		default:
			return nil, &usageError{"unknown property key " + key}
		}
	}
	bits := object.get("bits")
	if bits == nil || bits.kind != jsonNumber {
		return nil, &usageError{"bits must be an integer"}
	}
	var literals []string
	if l := object.get("literals"); l != nil {
		var err error
		if literals, err = jsonStrings(l); err != nil {
			return nil, err
		}
	}
	fns := map[string]string{}
	if f := object.get("functions"); f != nil {
		var err error
		if fns, _, err = stringMap(f); err != nil {
			return nil, err
		}
	}
	return sanitizer.NewCSSProperty(int(bits.num), literals, fns), nil
}

// policyError is a policy that the builder or a CSS schema rejects.
type policyError struct {
	message string
}

func (e *policyError) Error() string { return e.message }

// strings reads a JSON array of strings.
func jsonStrings(v *jsonValue) ([]string, error) {
	list, err := jsonList(v)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(list))
	for _, element := range list {
		s, err := jsonString(element)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

// stringMap reads a JSON object whose values are strings, and the order of
// its keys.
func stringMap(v *jsonValue) (map[string]string, []string, error) {
	object, err := jsonObjectOf(v)
	if err != nil {
		return nil, nil, err
	}
	out := make(map[string]string, len(object.keys))
	for _, key := range object.keys {
		s, err := jsonString(object.get(key))
		if err != nil {
			return nil, nil, err
		}
		out[key] = s
	}
	return out, object.keys, nil
}

// jsonObjectOf reads a JSON object.
func jsonObjectOf(v *jsonValue) (*jsonObjectValue, error) {
	if v == nil || v.kind != jsonObject {
		return nil, &usageError{"expected a JSON object"}
	}
	return v.obj, nil
}

// jsonList reads a JSON array.
func jsonList(v *jsonValue) ([]*jsonValue, error) {
	if v == nil || v.kind != jsonArray {
		return nil, &usageError{"expected a JSON array"}
	}
	return v.arr, nil
}

// jsonString reads a JSON string.
func jsonString(v *jsonValue) (string, error) {
	if v == nil || v.kind != jsonStringValue {
		return "", &usageError{"expected a JSON string"}
	}
	return v.str, nil
}

// jsonBool reads a JSON boolean.
func jsonBoolOf(v *jsonValue) (bool, error) {
	if v == nil || v.kind != jsonBoolValue {
		return false, &usageError{"expected true or false"}
	}
	return v.b, nil
}

// flag checks that a step that takes no argument was given true.
func flag(v *jsonValue) error {
	if v == nil || v.kind != jsonBoolValue || !v.b {
		return &usageError{"this step takes true"}
	}
	return nil
}
