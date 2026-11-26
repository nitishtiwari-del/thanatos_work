package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	sanitizer "github.com/owasp/html-sanitizer"
)

// A usageError is a mistake in the command line or a policy file: exit status 2.
type usageError struct{ message string }

func (e usageError) Error() string { return e.message }

// A policyError is a policy the library rejects: exit status 1.
type policyError struct{ message string }

func (e policyError) Error() string { return e.message }

// policyFromFile builds a policy from a JSON policy file.
//
// The file is a JSON array of steps, applied in order to one new policy builder
// and finished with ToFactory.  Every step is an object with exactly one
// builder-method key; see docs/policy-files.md for the keys.
func policyFromFile(cwd, path string) (*sanitizer.PolicyFactory, error) {
	text, err := os.ReadFile(resolvePath(cwd, path))
	if err != nil {
		return nil, usageError{"cannot read " + filepath.Base(path)}
	}
	json, err := document(string(text))
	if err != nil {
		return nil, usageError{"policy file is not valid JSON"}
	}
	steps, ok := json.([]any)
	if !ok {
		return nil, usageError{"policy file must be a JSON array of steps"}
	}
	builder := sanitizer.NewPolicyBuilder()
	for _, step := range steps {
		if err := applyStep(builder, step); err != nil {
			return nil, err
		}
	}
	return builder.ToFactory(), nil
}

// The builder methods a policy step can name.
var policyFileMethods = map[string]bool{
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
func applyStep(builder *sanitizer.PolicyBuilder, step any) error {
	object, ok := step.(jsonObject)
	if !ok {
		return usageError{"a policy step must be a JSON object"}
	}
	method := ""
	keys := object.keys
	for _, k := range keys {
		if policyFileMethods[k] {
			if method != "" {
				return usageError{"a policy step names more than one builder method"}
			}
			method = k
		}
	}
	if method == "" {
		return usageError{"a policy step names no builder method"}
	}
	var extra []string
	for _, k := range keys {
		if k != method {
			extra = append(extra, k)
		}
	}
	arg := object.get(method)
	switch method {
	case "allowElements":
		if err := allowExtra(extra, "renameTo"); err != nil {
			return err
		}
		names, err := jsonStringsOf(arg)
		if err != nil {
			return err
		}
		if object.has("renameTo") {
			to, err := jsonString(object.get("renameTo"))
			if err != nil {
				return err
			}
			builder.AllowElementsWithPolicy(renameElementPolicy(to), names...)
		} else {
			builder.AllowElements(names...)
		}
		return nil
	case "allowAttributes", "disallowAttributes":
		if err := allowExtra(extra, "matching", "globally", "onElements"); err != nil {
			return err
		}
		names, err := jsonStringsOf(arg)
		if err != nil {
			return err
		}
		var attributeBuilder *sanitizer.AttributeBuilder
		if method == "allowAttributes" {
			attributeBuilder = builder.AllowAttributes(names...)
		} else {
			attributeBuilder = builder.DisallowAttributes(names...)
		}
		if object.has("matching") {
			matchers, err := jsonList(object.get("matching"))
			if err != nil {
				return err
			}
			for _, matcher := range matchers {
				if matcherObject, ok := matcher.(jsonObject); ok {
					for _, k := range matcherObject.keys {
						if k != "values" && k != "ignoreCase" {
							return usageError{"unknown matcher key " + k}
						}
					}
					ignoreCase := false
					if matcherObject.has("ignoreCase") {
						var err error
						ignoreCase, err = jsonBool(matcherObject.get("ignoreCase"))
						if err != nil {
							return err
						}
					}
					values, err := jsonStringsOf(matcherObject.get("values"))
					if err != nil {
						return err
					}
					attributeBuilder.MatchingValues(ignoreCase, values...)
				} else {
					policy, err := attributePolicy(matcher)
					if err != nil {
						return err
					}
					attributeBuilder.Matching(policy)
				}
			}
		}
		globally := object.has("globally")
		onElements := object.has("onElements")
		if globally == onElements {
			return usageError{"an attribute step needs exactly one of globally and onElements"}
		}
		if globally {
			isTrue, err := jsonBool(object.get("globally"))
			if err != nil {
				return err
			}
			if !isTrue {
				return usageError{"globally must be true"}
			}
			attributeBuilder.Globally()
		} else {
			elements, err := jsonStringsOf(object.get("onElements"))
			if err != nil {
				return err
			}
			attributeBuilder.OnElements(elements...)
		}
		return nil
	case "allowStyling":
		if err := allowExtra(extra); err != nil {
			return err
		}
		if isTrue, ok := arg.(bool); ok && isTrue {
			builder.AllowStyling()
		} else {
			schema, err := policySchema(arg)
			if err != nil {
				return err
			}
			builder.AllowStylingWithSchema(schema)
		}
		return nil
	case "allowUrlsInStyles":
		if err := allowExtra(extra); err != nil {
			return err
		}
		policy, err := attributePolicy(arg)
		if err != nil {
			return err
		}
		builder.AllowUrlsInStyles(policy)
		return nil
	}
	if err := allowExtra(extra); err != nil {
		return err
	}
	switch method {
	case "disallowElements":
		names, err := jsonStringsOf(arg)
		if err != nil {
			return err
		}
		builder.DisallowElements(names...)
	case "allowCommonInlineFormattingElements":
		if err := flagArg(arg); err != nil {
			return err
		}
		builder.AllowCommonInlineFormattingElements()
	case "allowCommonBlockElements":
		if err := flagArg(arg); err != nil {
			return err
		}
		builder.AllowCommonBlockElements()
	case "allowTextIn":
		names, err := jsonStringsOf(arg)
		if err != nil {
			return err
		}
		builder.AllowTextIn(names...)
	case "disallowTextIn":
		names, err := jsonStringsOf(arg)
		if err != nil {
			return err
		}
		builder.DisallowTextIn(names...)
	case "allowWithoutAttributes":
		names, err := jsonStringsOf(arg)
		if err != nil {
			return err
		}
		builder.AllowWithoutAttributes(names...)
	case "disallowWithoutAttributes":
		names, err := jsonStringsOf(arg)
		if err != nil {
			return err
		}
		builder.DisallowWithoutAttributes(names...)
	case "requireRelNofollowOnLinks":
		if err := flagArg(arg); err != nil {
			return err
		}
		builder.RequireRelNofollowOnLinks()
	case "requireRelsOnLinks":
		names, err := jsonStringsOf(arg)
		if err != nil {
			return err
		}
		builder.RequireRelsOnLinks(names...)
	case "skipRelsOnLinks":
		names, err := jsonStringsOf(arg)
		if err != nil {
			return err
		}
		builder.SkipRelsOnLinks(names...)
	case "allowUrlProtocols":
		names, err := jsonStringsOf(arg)
		if err != nil {
			return err
		}
		builder.AllowUrlProtocols(names...)
	case "disallowUrlProtocols":
		names, err := jsonStringsOf(arg)
		if err != nil {
			return err
		}
		builder.DisallowUrlProtocols(names...)
	case "allowStandardUrlProtocols":
		if err := flagArg(arg); err != nil {
			return err
		}
		builder.AllowStandardUrlProtocols()
	case "allowOnlyRelativeUrls":
		if err := flagArg(arg); err != nil {
			return err
		}
		builder.AllowOnlyRelativeURLs()
	default:
		return usageError{"unknown builder method " + method}
	}
	return nil
}

// renameElementPolicy returns the element policy that renames every element it is
// applied to.
func renameElementPolicy(to string) sanitizer.ElementPolicy {
	return elementPolicyFunc(func(elementName string, attrs sanitizer.Attributes) (
		string, sanitizer.Attributes, bool) {
		return to, attrs, true
	})
}

// An elementPolicyFunc adapts a function to the ElementPolicy interface.
type elementPolicyFunc func(elementName string, attrs sanitizer.Attributes) (
	string, sanitizer.Attributes, bool)

func (f elementPolicyFunc) Apply(elementName string, attrs sanitizer.Attributes) (
	string, sanitizer.Attributes, bool) {
	return f(elementName, attrs)
}

// attributePolicy returns the attribute policy a policy file names.
func attributePolicy(o any) (sanitizer.AttributePolicy, error) {
	switch value := o.(type) {
	case string:
		switch value {
		case "identity":
			return sanitizer.IdentityAttributePolicy, nil
		case "reject":
			return sanitizer.RejectAllAttributePolicy, nil
		}
	}
	return nil, usageError{"unknown attribute policy"}
}

// policySchema returns the CSS schema a policy file names, or an error the
// library reported.
func policySchema(o any) (*sanitizer.CssSchema, error) {
	if value, ok := o.(string); ok && value == "default" {
		return sanitizer.DefaultCssSchema, nil
	}
	object, ok := o.(jsonObject)
	if !ok || object.empty() {
		return nil, usageError{"a schema must be \"default\" or a JSON object"}
	}
	keys := object.keys
	if object.has("base") || object.has("overrides") {
		if object.size() != 2 || !object.has("base") || !object.has("overrides") {
			return nil, usageError{"an override schema needs exactly base and overrides"}
		}
		base, err := policySchema(object.get("base"))
		if err != nil {
			return nil, err
		}
		overrides, err := cssProperties(object.get("overrides"))
		if err != nil {
			return nil, err
		}
		schema, err := base.WithOverrides(overrides)
		if err != nil {
			return nil, policyError{err.Error()}
		}
		return schema, nil
	}
	if object.size() != 1 {
		return nil, usageError{"a schema object has exactly one key"}
	}
	key := keys[0]
	value := object.get(key)
	switch key {
	case "properties":
		names, err := jsonStringsOf(value)
		if err != nil {
			return nil, err
		}
		schema, err := sanitizer.CssSchemaWithPropertyNames(names)
		if err != nil {
			return nil, policyError{err.Error()}
		}
		return schema, nil
	case "define":
		definitions, err := cssProperties(value)
		if err != nil {
			return nil, err
		}
		schema, err := sanitizer.CssSchemaWithProperties(definitions)
		if err != nil {
			return nil, policyError{err.Error()}
		}
		return schema, nil
	case "union":
		schemas, err := cssSchemas(value)
		if err != nil {
			return nil, err
		}
		schema, err := sanitizer.UnionCSSSchemas(schemas...)
		if err != nil {
			return nil, policyError{err.Error()}
		}
		return schema, nil
	case "intersection":
		schemas, err := cssSchemas(value)
		if err != nil {
			return nil, err
		}
		schema, err := sanitizer.IntersectCSSSchemas(schemas...)
		if err != nil {
			return nil, policyError{err.Error()}
		}
		return schema, nil
	}
	return nil, usageError{"unknown schema key " + key}
}

// cssSchemas returns the schemas a JSON array names.
func cssSchemas(o any) ([]*sanitizer.CssSchema, error) {
	list, err := jsonList(o)
	if err != nil {
		return nil, err
	}
	out := make([]*sanitizer.CssSchema, 0, len(list))
	for _, element := range list {
		schema, err := policySchema(element)
		if err != nil {
			return nil, err
		}
		out = append(out, schema)
	}
	return out, nil
}

// cssProperties returns the property definitions a JSON object names, in file
// order.
func cssProperties(o any) ([]sanitizer.CssPropertyDefinition, error) {
	object, ok := o.(jsonObject)
	if !ok {
		return nil, usageError{"expected a JSON object"}
	}
	out := make([]sanitizer.CssPropertyDefinition, 0, object.size())
	for _, name := range object.keys {
		property, err := cssProperty(object.get(name))
		if err != nil {
			return nil, err
		}
		out = append(out, sanitizer.CssPropertyDefinition{
			Name: name, Property: property})
	}
	return out, nil
}

// cssProperty returns the property definition a JSON object names.
func cssProperty(o any) (*sanitizer.CssProperty, error) {
	object, ok := o.(jsonObject)
	if !ok {
		return nil, usageError{"expected a JSON object"}
	}
	if object.has("like") {
		for _, key := range object.keys {
			if key != "like" && key != "withLiterals" && key != "withoutLiterals" &&
				key != "withFunctions" {
				return nil, usageError{"unknown property key " + key}
			}
		}
		name, err := jsonString(object.get("like"))
		if err != nil {
			return nil, err
		}
		property, ok := sanitizer.DefaultCssSchema.Property(name)
		if !ok {
			return nil, policyError{"unknown property " + name}
		}
		if object.has("withLiterals") {
			literals, err := jsonStringsOf(object.get("withLiterals"))
			if err != nil {
				return nil, err
			}
			property = property.WithLiterals(literals)
		}
		if object.has("withoutLiterals") {
			literals, err := jsonStringsOf(object.get("withoutLiterals"))
			if err != nil {
				return nil, err
			}
			property = property.WithoutLiterals(literals)
		}
		if object.has("withFunctions") {
			functions, err := cssFunctionKeys(object.get("withFunctions"))
			if err != nil {
				return nil, err
			}
			property = property.WithFunctions(functions)
		}
		return property, nil
	}
	var bits int
	var literals []string
	var functions []sanitizer.CssFunctionKey
	for _, key := range object.keys {
		switch key {
		case "bits":
			if _, ok := object.get(key).(int64); !ok {
				return nil, usageError{"bits must be an integer"}
			}
			bits = jsonInt(object.get(key))
		case "literals":
			var err error
			literals, err = jsonStringsOf(object.get(key))
			if err != nil {
				return nil, err
			}
		case "functions":
			var err error
			functions, err = cssFunctionKeys(object.get(key))
			if err != nil {
				return nil, err
			}
		default:
			return nil, usageError{"unknown property key " + key}
		}
	}
	return sanitizer.NewCSSProperty(bits, literals, functions), nil
}

// cssFunctionKeys returns the function keys a JSON object names, in file order.
func cssFunctionKeys(o any) ([]sanitizer.CssFunctionKey, error) {
	object, ok := o.(jsonObject)
	if !ok {
		return nil, usageError{"expected a JSON object"}
	}
	var out []sanitizer.CssFunctionKey
	for _, key := range object.keys {
		value, err := jsonString(object.get(key))
		if err != nil {
			return nil, err
		}
		out = append(out, sanitizer.CssFunctionKey{Token: key, SchemaKey: value})
	}
	return out, nil
}

// allowExtra reports whether extra holds only the keys allowed names.
func allowExtra(extra []string, allowed ...string) error {
	for _, key := range extra {
		if !contains(allowed, key) {
			return usageError{"unexpected key " + key}
		}
	}
	return nil
}

// contains reports whether list holds value.
func contains(list []string, value string) bool {
	for _, element := range list {
		if element == value {
			return true
		}
	}
	return false
}

// flagArg checks that a step's argument is true.
func flagArg(o any) error {
	if isTrue, ok := o.(bool); ok && isTrue {
		return nil
	}
	return usageError{"this step takes true"}
}

// jsonStringsOf returns the strings a JSON array holds, or an error if it does
// not hold only strings.
func jsonStringsOf(o any) ([]string, error) {
	list, err := jsonList(o)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(list))
	for _, element := range list {
		s, ok := element.(string)
		if !ok {
			return nil, usageError{"expected a JSON string"}
		}
		out = append(out, s)
	}
	return out, nil
}

// jsonList returns o as a JSON array, or an error if it is not one.
func jsonList(o any) ([]any, error) {
	list, ok := o.([]any)
	if !ok {
		return nil, usageError{"expected a JSON array"}
	}
	return list, nil
}

// jsonString returns o as a JSON string, or an error if it is not one.
func jsonString(o any) (string, error) {
	if s, ok := o.(string); ok {
		return s, nil
	}
	return "", usageError{"expected a JSON string"}
}

// jsonBool returns o as a JSON boolean, or an error if it is not one.
func jsonBool(o any) (bool, error) {
	if b, ok := o.(bool); ok {
		return b, nil
	}
	return false, usageError{"expected true or false"}
}

// jsonInt returns o as a JSON integer, or 0 if it is not one.
func jsonInt(o any) int {
	if f, ok := o.(float64); ok {
		return int(f)
	}
	return 0
}

// A jsonObject is a JSON object that remembers the order its keys appeared in,
// which a policy file's semantics depend on.
type jsonObject struct {
	keys   []string
	values map[string]any
}

// empty reports whether the object holds no key.
func (o jsonObject) empty() bool { return len(o.keys) == 0 }

// has reports whether the object holds key.
func (o jsonObject) has(key string) bool { _, ok := o.values[key]; return ok }

// get returns the value of key, or nil if the object does not hold it.
func (o jsonObject) get(key string) any { return o.values[key] }

// size returns how many keys the object holds.
func (o jsonObject) size() int { return len(o.keys) }

// A jsonError reports that the input is not valid JSON.
type jsonError struct{}

func (jsonError) Error() string { return "invalid JSON" }

// document parses a complete JSON document.  Objects keep their key order: a
// repeated key keeps the last value, and the reader records the order under the
// empty key, which no JSON object can name.
func document(text string) (any, error) {
	reader := &jsonReader{s: text}
	value, err := reader.value()
	if err != nil {
		return nil, err
	}
	reader.ws()
	if reader.i != len(reader.s) {
		return nil, jsonError{}
	}
	return value, nil
}

// A jsonReader is a strict JSON reader, matching the reference command's: objects
// keep their key order, and numbers are integers.
type jsonReader struct {
	s string
	i int
}

func (r *jsonReader) ws() {
	for r.i < len(r.s) && (r.s[r.i] == ' ' || r.s[r.i] == '\t' ||
		r.s[r.i] == '\n' || r.s[r.i] == '\r') {
		r.i++
	}
}

func (r *jsonReader) value() (any, error) {
	r.ws()
	if r.i >= len(r.s) {
		return nil, jsonError{}
	}
	switch r.s[r.i] {
	case '{':
		return r.object()
	case '[':
		return r.array()
	case '"':
		return r.str()
	}
	if hasPrefix(r.s, "true", r.i) {
		r.i += 4
		return true, nil
	}
	if hasPrefix(r.s, "false", r.i) {
		r.i += 5
		return false, nil
	}
	if hasPrefix(r.s, "null", r.i) {
		r.i += 4
		return nil, nil
	}
	start := r.i
	if r.i < len(r.s) && r.s[r.i] == '-' {
		r.i++
	}
	for r.i < len(r.s) && r.s[r.i] >= '0' && r.s[r.i] <= '9' {
		r.i++
	}
	num := r.s[start:r.i]
	if num == "" || num == "-" ||
		(len(num) > 1 && num[0] == '0') ||
		(len(num) > 2 && num[0] == '-' && num[1] == '0') {
		return nil, jsonError{}
	}
	value, err := strconv.ParseInt(num, 10, 64)
	if err != nil {
		return nil, jsonError{}
	}
	return value, nil
}

// hasPrefix reports whether s has prefix at the given offset.
func hasPrefix(s, prefix string, at int) bool {
	return at+len(prefix) <= len(s) && s[at:at+len(prefix)] == prefix
}

func (r *jsonReader) object() (any, error) {
	r.i++ // '{'
	object := jsonObject{values: map[string]any{}}
	r.ws()
	if r.peek('}') {
		return object, nil
	}
	for {
		r.ws()
		if r.i >= len(r.s) || r.s[r.i] != '"' {
			return nil, jsonError{}
		}
		key, err := r.str()
		if err != nil {
			return nil, err
		}
		r.ws()
		if !r.peek(':') {
			return nil, jsonError{}
		}
		value, err := r.value()
		if err != nil {
			return nil, err
		}
		if _, seen := object.values[key]; !seen {
			object.keys = append(object.keys, key)
		}
		object.values[key] = value
		r.ws()
		if !r.peek(',') {
			break
		}
	}
	if !r.peek('}') {
		return nil, jsonError{}
	}
	return object, nil
}

func (r *jsonReader) array() (any, error) {
	r.i++ // '['
	list := []any{}
	r.ws()
	if r.peek(']') {
		return list, nil
	}
	for {
		value, err := r.value()
		if err != nil {
			return nil, err
		}
		list = append(list, value)
		r.ws()
		if !r.peek(',') {
			break
		}
	}
	if !r.peek(']') {
		return nil, jsonError{}
	}
	return list, nil
}

func (r *jsonReader) peek(c byte) bool {
	if r.i < len(r.s) && r.s[r.i] == c {
		r.i++
		return true
	}
	return false
}

func (r *jsonReader) str() (string, error) {
	if !r.peek('"') {
		return "", jsonError{}
	}
	var out []byte
	for {
		if r.i >= len(r.s) {
			return "", jsonError{}
		}
		c := r.s[r.i]
		r.i++
		switch {
		case c == '"':
			return string(out), nil
		case c < 0x20:
			return "", jsonError{}
		case c != '\\':
			out = append(out, c)
		default:
			if r.i >= len(r.s) {
				return "", jsonError{}
			}
			e := r.s[r.i]
			r.i++
			switch e {
			case '"', '\\', '/':
				out = append(out, e)
			case 'b':
				out = append(out, '\b')
			case 'f':
				out = append(out, '\f')
			case 'n':
				out = append(out, '\n')
			case 'r':
				out = append(out, '\r')
			case 't':
				out = append(out, '\t')
			case 'u':
				if r.i+4 > len(r.s) {
					return "", jsonError{}
				}
				value, err := strconv.ParseUint(r.s[r.i:r.i+4], 16, 32)
				if err != nil {
					return "", jsonError{}
				}
				out = appendUnit(out, uint16(value))
				r.i += 4
			default:
				return "", jsonError{}
			}
		}
	}
}

// appendUnit appends the UTF-16 code unit to out, combining it with a preceding
// high surrogate so that the result stays valid UTF-8.
func appendUnit(out []byte, u uint16) []byte {
	if 0xdc00 <= u && u <= 0xdfff && len(out) >= 3 &&
		out[len(out)-3] == 0xed && out[len(out)-2] >= 0xa0 {
		// A low surrogate following a high one the reader just wrote: combine
		// them into the character they name.
		high := (rune(out[len(out)-3]&0x0f) << 12) |
			(rune(out[len(out)-2]&0x3f) << 6) | rune(out[len(out)-1]&0x3f)
		high += 0xd800
		high = 0x10000 + (high-0xd800)<<10 | (rune(u) - 0xdc00)
		out = out[:len(out)-3]
		return append(out, []byte(string(high))...)
	}
	return append(out, []byte(string(rune(u)))...)
}

var _ = fmt.Sprint
