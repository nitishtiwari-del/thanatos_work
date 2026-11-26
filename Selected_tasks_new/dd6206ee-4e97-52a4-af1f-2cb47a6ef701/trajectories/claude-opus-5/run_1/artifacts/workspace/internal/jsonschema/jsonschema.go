// Package jsonschema validates JSON documents against JSON Schema draft-07, 2019-09 and
// 2020-12. Errors carry the instance path, schema path, keyword, message and params of the
// validator the original servers used, including the order the keywords are checked in.
package jsonschema

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Drafts are the meta-schema versions this validator supports.
const (
	Draft07   = "draft-07"
	Draft2019 = "2019-09"
	Draft2020 = "2020-12"
)

// Error is one validation failure.
type Error struct {
	InstancePath string
	SchemaPath   string
	Keyword      string
	Message      string
	Params       jsval.Value
}

// Schema is a compiled schema.
type Schema struct {
	root  jsval.Value
	draft string
}

// CompileError reports a schema that cannot be used.
type CompileError struct{ Message string }

func (e *CompileError) Error() string { return e.Message }

// metaSchemaURIs lists the meta-schema identifiers each draft accepts.
var metaSchemaURIs = map[string][]string{
	Draft07: {
		"http://json-schema.org/draft-07/schema#",
		"http://json-schema.org/draft-07/schema",
	},
	Draft2019: {
		"https://json-schema.org/draft/2019-09/schema#",
		"https://json-schema.org/draft/2019-09/schema",
	},
	Draft2020: {
		"https://json-schema.org/draft/2020-12/schema#",
		"https://json-schema.org/draft/2020-12/schema",
	},
}

// Compile checks a schema and prepares it for validation.
func Compile(root jsval.Value, draft string) (*Schema, error) {
	if id := root.Get("$schema"); id.IsString() {
		known := false
		for _, uri := range metaSchemaURIs[draft] {
			if id.Str() == uri {
				known = true
				break
			}
		}
		if !known {
			return nil, &CompileError{Message: fmt.Sprintf("no schema with key or ref %s", jsval.Quote(id.Str()))}
		}
	}
	problems := []string{}
	if err := checkSchema(root, "", &problems); err != nil {
		return nil, err
	}
	if len(problems) > 0 {
		return nil, &CompileError{Message: "schema is invalid: " + strings.Join(problems, ", ")}
	}
	return &Schema{root: root, draft: draft}, nil
}

// Validate checks a document and returns every error, in the order the validator finds them.
func (s *Schema) Validate(data jsval.Value) []Error {
	errors := []Error{}
	s.validate(s.root, data, "", "#", &errors)
	return errors
}

func (s *Schema) addError(errors *[]Error, instancePath, schemaPath, keyword, message string, params jsval.Value) {
	*errors = append(*errors, Error{
		InstancePath: instancePath,
		SchemaPath:   schemaPath,
		Keyword:      keyword,
		Message:      message,
		Params:       params,
	})
}

// valid reports whether a subschema accepts the data, without recording errors.
func (s *Schema) valid(schema, data jsval.Value, instancePath, schemaPath string) bool {
	scratch := []Error{}
	s.validate(schema, data, instancePath, schemaPath, &scratch)
	return len(scratch) == 0
}

func (s *Schema) validate(schema, data jsval.Value, instancePath, schemaPath string, errors *[]Error) {
	if schema.IsBool() {
		if !schema.Bool() {
			s.addError(errors, instancePath, schemaPath+"/false schema", "false schema", "boolean schema is false", jsval.O())
		}
		return
	}
	if !schema.IsObject() {
		return
	}
	if ref := schema.Get("$ref"); ref.IsString() {
		target, targetPath, ok := s.resolve(ref.Str())
		if ok {
			s.validate(target, data, instancePath, targetPath, errors)
		}
		if s.draft == Draft07 {
			// In draft-07 a $ref replaces every sibling keyword.
			return
		}
	}
	s.checkType(schema, data, instancePath, schemaPath, errors)
	s.checkGeneric(schema, data, instancePath, schemaPath, errors)
	switch {
	case data.IsNumber():
		s.checkNumber(schema, data, instancePath, schemaPath, errors)
	case data.IsString():
		s.checkString(schema, data, instancePath, schemaPath, errors)
	case data.IsArray():
		s.checkArray(schema, data, instancePath, schemaPath, errors)
	case data.IsObject():
		s.checkObject(schema, data, instancePath, schemaPath, errors)
	}
}

// resolve follows a local JSON pointer reference. The result is false for anything else.
func (s *Schema) resolve(ref string) (jsval.Value, string, bool) {
	if ref == "#" {
		return s.root, "#", true
	}
	if !strings.HasPrefix(ref, "#/") {
		return jsval.Undef(), "", false
	}
	node := s.root
	for _, part := range strings.Split(ref[2:], "/") {
		key := strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		switch {
		case node.IsObject() && node.Has(key):
			node = node.Get(key)
		case node.IsArray():
			index, err := strconv.Atoi(key)
			if err != nil || index < 0 || index >= len(node.Items()) {
				return jsval.Undef(), "", false
			}
			node = node.Items()[index]
		default:
			return jsval.Undef(), "", false
		}
	}
	return node, ref, true
}

func typeOf(data jsval.Value) string {
	switch data.Kind() {
	case jsval.Null:
		return "null"
	case jsval.Bool:
		return "boolean"
	case jsval.Number:
		return "number"
	case jsval.String:
		return "string"
	case jsval.Array:
		return "array"
	case jsval.Object:
		return "object"
	default:
		return "undefined"
	}
}

func matchesType(data jsval.Value, want string) bool {
	switch want {
	case "integer":
		return data.IsNumber() && data.Num() == math.Trunc(data.Num()) && !math.IsInf(data.Num(), 0)
	case "number":
		return data.IsNumber()
	default:
		return typeOf(data) == want
	}
}

func (s *Schema) checkType(schema, data jsval.Value, instancePath, schemaPath string, errors *[]Error) {
	t := schema.Get("type")
	if t.IsUndefined() {
		return
	}
	wanted := []string{}
	if t.IsString() {
		wanted = append(wanted, t.Str())
	} else {
		for _, item := range t.Items() {
			wanted = append(wanted, item.Str())
		}
	}
	for _, want := range wanted {
		if matchesType(data, want) {
			return
		}
	}
	s.addError(errors, instancePath, schemaPath+"/type", "type",
		"must be "+strings.Join(wanted, ","), jsval.O(jsval.P("type", t)))
}

func (s *Schema) checkGeneric(schema, data jsval.Value, instancePath, schemaPath string, errors *[]Error) {
	if c := schema.Get("const"); !c.IsUndefined() {
		if !jsval.Equal(c, data) {
			s.addError(errors, instancePath, schemaPath+"/const", "const", "must be equal to constant",
				jsval.O(jsval.P("allowedValue", c)))
		}
	}
	if e := schema.Get("enum"); e.IsArray() {
		found := false
		for _, allowed := range e.Items() {
			if jsval.Equal(allowed, data) {
				found = true
				break
			}
		}
		if !found {
			s.addError(errors, instancePath, schemaPath+"/enum", "enum", "must be equal to one of the allowed values",
				jsval.O(jsval.P("allowedValues", e)))
		}
	}
	if n := schema.Get("not"); !n.IsUndefined() {
		if s.valid(n, data, instancePath, schemaPath+"/not") {
			s.addError(errors, instancePath, schemaPath+"/not", "not", "must NOT be valid", jsval.O())
		}
	}
	if any := schema.Get("anyOf"); any.IsArray() {
		branch := []Error{}
		passed := false
		for i, sub := range any.Items() {
			subPath := fmt.Sprintf("%s/anyOf/%d", schemaPath, i)
			before := len(branch)
			s.validate(sub, data, instancePath, subPath, &branch)
			if len(branch) == before {
				passed = true
			}
		}
		if !passed {
			*errors = append(*errors, branch...)
			s.addError(errors, instancePath, schemaPath+"/anyOf", "anyOf", "must match a schema in anyOf", jsval.O())
		}
	}
	if one := schema.Get("oneOf"); one.IsArray() {
		branch := []Error{}
		passing := []int{}
		for i, sub := range one.Items() {
			subPath := fmt.Sprintf("%s/oneOf/%d", schemaPath, i)
			before := len(branch)
			s.validate(sub, data, instancePath, subPath, &branch)
			if len(branch) == before {
				passing = append(passing, i)
			}
		}
		if len(passing) != 1 {
			if len(passing) == 0 {
				*errors = append(*errors, branch...)
			}
			params := jsval.O(jsval.P("passingSchemas", jsval.NullValue()))
			if len(passing) > 1 {
				params = jsval.O(jsval.P("passingSchemas", jsval.Numbers(passing[:2])))
			}
			s.addError(errors, instancePath, schemaPath+"/oneOf", "oneOf", "must match exactly one schema in oneOf", params)
		}
	}
	if all := schema.Get("allOf"); all.IsArray() {
		for i, sub := range all.Items() {
			s.validate(sub, data, instancePath, fmt.Sprintf("%s/allOf/%d", schemaPath, i), errors)
		}
	}
	if cond := schema.Get("if"); !cond.IsUndefined() {
		if s.valid(cond, data, instancePath, schemaPath+"/if") {
			if then := schema.Get("then"); !then.IsUndefined() {
				before := len(*errors)
				s.validate(then, data, instancePath, schemaPath+"/then", errors)
				if len(*errors) > before {
					s.addError(errors, instancePath, schemaPath+"/if", "if", `must match "then" schema`,
						jsval.O(jsval.P("failingKeyword", jsval.S("then"))))
				}
			}
		} else if otherwise := schema.Get("else"); !otherwise.IsUndefined() {
			before := len(*errors)
			s.validate(otherwise, data, instancePath, schemaPath+"/else", errors)
			if len(*errors) > before {
				s.addError(errors, instancePath, schemaPath+"/if", "if", `must match "else" schema`,
					jsval.O(jsval.P("failingKeyword", jsval.S("else"))))
			}
		}
	}
}

// numberLimits is the order the validator checks numeric bounds in.
var numberLimits = []struct {
	keyword    string
	comparison string
}{
	{"maximum", "<="},
	{"minimum", ">="},
	{"exclusiveMaximum", "<"},
	{"exclusiveMinimum", ">"},
}

func (s *Schema) checkNumber(schema, data jsval.Value, instancePath, schemaPath string, errors *[]Error) {
	value := data.Num()
	for _, limit := range numberLimits {
		bound := schema.Get(limit.keyword)
		if !bound.IsNumber() {
			continue
		}
		ok := false
		switch limit.comparison {
		case "<=":
			ok = value <= bound.Num()
		case ">=":
			ok = value >= bound.Num()
		case "<":
			ok = value < bound.Num()
		case ">":
			ok = value > bound.Num()
		}
		if !ok {
			s.addError(errors, instancePath, schemaPath+"/"+limit.keyword, limit.keyword,
				fmt.Sprintf("must be %s %s", limit.comparison, jsval.NumberString(bound.Num())),
				jsval.O(jsval.P("comparison", jsval.S(limit.comparison)), jsval.P("limit", bound)))
		}
	}
	if multiple := schema.Get("multipleOf"); multiple.IsNumber() && multiple.Num() != 0 {
		division := value / multiple.Num()
		if division != math.Trunc(division) {
			s.addError(errors, instancePath, schemaPath+"/multipleOf", "multipleOf",
				"must be multiple of "+jsval.NumberString(multiple.Num()),
				jsval.O(jsval.P("multipleOf", multiple)))
		}
	}
	s.checkFormat(schema, data, instancePath, schemaPath, errors)
}

func (s *Schema) checkString(schema, data jsval.Value, instancePath, schemaPath string, errors *[]Error) {
	length := len([]rune(data.Str()))
	if limit := schema.Get("maxLength"); limit.IsNumber() && length > int(limit.Num()) {
		s.addError(errors, instancePath, schemaPath+"/maxLength", "maxLength",
			fmt.Sprintf("must NOT have more than %s characters", jsval.NumberString(limit.Num())),
			jsval.O(jsval.P("limit", limit)))
	}
	if limit := schema.Get("minLength"); limit.IsNumber() && length < int(limit.Num()) {
		s.addError(errors, instancePath, schemaPath+"/minLength", "minLength",
			fmt.Sprintf("must NOT have fewer than %s characters", jsval.NumberString(limit.Num())),
			jsval.O(jsval.P("limit", limit)))
	}
	if pattern := schema.Get("pattern"); pattern.IsString() {
		if re, err := compilePattern(pattern.Str()); err == nil && !re.MatchString(data.Str()) {
			s.addError(errors, instancePath, schemaPath+"/pattern", "pattern",
				`must match pattern "`+pattern.Str()+`"`,
				jsval.O(jsval.P("pattern", pattern)))
		}
	}
	s.checkFormat(schema, data, instancePath, schemaPath, errors)
}

func (s *Schema) checkFormat(schema, data jsval.Value, instancePath, schemaPath string, errors *[]Error) {
	name := schema.Get("format")
	if !name.IsString() {
		return
	}
	check, known := formats[name.Str()]
	if !known || !data.IsString() {
		return
	}
	if !check(data.Str()) {
		s.addError(errors, instancePath, schemaPath+"/format", "format",
			`must match format "`+name.Str()+`"`,
			jsval.O(jsval.P("format", name)))
	}
}

func (s *Schema) checkArray(schema, data jsval.Value, instancePath, schemaPath string, errors *[]Error) {
	items := data.Items()
	if limit := schema.Get("maxItems"); limit.IsNumber() && len(items) > int(limit.Num()) {
		s.addError(errors, instancePath, schemaPath+"/maxItems", "maxItems",
			fmt.Sprintf("must NOT have more than %s items", jsval.NumberString(limit.Num())),
			jsval.O(jsval.P("limit", limit)))
	}
	if limit := schema.Get("minItems"); limit.IsNumber() && len(items) < int(limit.Num()) {
		s.addError(errors, instancePath, schemaPath+"/minItems", "minItems",
			fmt.Sprintf("must NOT have fewer than %s items", jsval.NumberString(limit.Num())),
			jsval.O(jsval.P("limit", limit)))
	}
	if unique := schema.Get("uniqueItems"); unique.IsBool() && unique.Bool() {
		// When items declares one scalar type, only values of that type are compared.
		scalarType := ""
		if itemType := schema.Get("items").Get("type"); itemType.IsString() &&
			itemType.Str() != "object" && itemType.Str() != "array" {
			scalarType = itemType.Str()
		}
		comparable := func(v jsval.Value) bool {
			return scalarType == "" || matchesType(v, scalarType)
		}
		for i := 1; i < len(items); i++ {
			if !comparable(items[i]) {
				continue
			}
			for j := 0; j < i; j++ {
				if comparable(items[j]) && jsval.Equal(items[i], items[j]) {
					s.addError(errors, instancePath, schemaPath+"/uniqueItems", "uniqueItems",
						fmt.Sprintf("must NOT have duplicate items (items ## %d and %d are identical)", j, i),
						jsval.O(jsval.P("i", jsval.I(i)), jsval.P("j", jsval.I(j))))
					i = len(items)
					break
				}
			}
		}
	}
	prefix := schema.Get("prefixItems")
	itemsSchema := schema.Get("items")
	tuple := jsval.Undef()
	tuplePath := "items"
	if s.draft == Draft2020 && prefix.IsArray() {
		tuple, tuplePath = prefix, "prefixItems"
	} else if itemsSchema.IsArray() {
		tuple = itemsSchema
	}
	tupleLength := 0
	if tuple.IsArray() {
		tupleLength = len(tuple.Items())
		if tupleLength > len(items) {
			tupleLength = len(items)
		}
	}
	// Items beyond a tuple are checked before the tuple itself.
	switch {
	case tuple.IsArray() && s.draft == Draft2020 && itemsSchema.IsBool() && !itemsSchema.Bool():
		if len(items) > tupleLength {
			s.addError(errors, instancePath, schemaPath+"/items", "items",
				fmt.Sprintf("must NOT have more than %d items", tupleLength),
				jsval.O(jsval.P("limit", jsval.I(tupleLength))))
		}
	case tuple.IsArray() && s.draft == Draft2020 && !itemsSchema.IsUndefined():
		for i := tupleLength; i < len(items); i++ {
			s.validate(itemsSchema, items[i], fmt.Sprintf("%s/%d", instancePath, i), schemaPath+"/items", errors)
		}
	case tuple.IsArray():
		if additional := schema.Get("additionalItems"); !additional.IsUndefined() {
			for i := tupleLength; i < len(items); i++ {
				s.validate(additional, items[i], fmt.Sprintf("%s/%d", instancePath, i), schemaPath+"/additionalItems", errors)
			}
		}
	case !itemsSchema.IsUndefined():
		for i := range items {
			s.validate(itemsSchema, items[i], fmt.Sprintf("%s/%d", instancePath, i), schemaPath+"/items", errors)
		}
	}
	for i := 0; i < tupleLength; i++ {
		s.validate(tuple.Items()[i], items[i], fmt.Sprintf("%s/%d", instancePath, i),
			fmt.Sprintf("%s/%s/%d", schemaPath, tuplePath, i), errors)
	}
	if contains := schema.Get("contains"); !contains.IsUndefined() {
		branch := []Error{}
		found := false
		for i, item := range items {
			before := len(branch)
			s.validate(contains, item, fmt.Sprintf("%s/%d", instancePath, i), schemaPath+"/contains", &branch)
			if len(branch) == before {
				found = true
			}
		}
		if !found {
			*errors = append(*errors, branch...)
			s.addError(errors, instancePath, schemaPath+"/contains", "contains",
				"must contain at least 1 valid item(s)", jsval.O(jsval.P("minContains", jsval.I(1))))
		}
	}
}

func (s *Schema) checkObject(schema, data jsval.Value, instancePath, schemaPath string, errors *[]Error) {
	keys := data.Keys()
	if limit := schema.Get("maxProperties"); limit.IsNumber() && len(keys) > int(limit.Num()) {
		s.addError(errors, instancePath, schemaPath+"/maxProperties", "maxProperties",
			fmt.Sprintf("must NOT have more than %s properties", jsval.NumberString(limit.Num())),
			jsval.O(jsval.P("limit", limit)))
	}
	if limit := schema.Get("minProperties"); limit.IsNumber() && len(keys) < int(limit.Num()) {
		s.addError(errors, instancePath, schemaPath+"/minProperties", "minProperties",
			fmt.Sprintf("must NOT have fewer than %s properties", jsval.NumberString(limit.Num())),
			jsval.O(jsval.P("limit", limit)))
	}
	if required := schema.Get("required"); required.IsArray() {
		for _, name := range required.Items() {
			if !name.IsString() || data.Has(name.Str()) {
				continue
			}
			s.addError(errors, instancePath, schemaPath+"/required", "required",
				fmt.Sprintf("must have required property '%s'", name.Str()),
				jsval.O(jsval.P("missingProperty", name)))
		}
	}
	if deps := schema.Get("dependentRequired"); deps.IsObject() && s.draft != Draft07 {
		s.checkDependentRequired(deps, data, instancePath, schemaPath+"/dependentRequired", "dependentRequired", errors)
	}
	if deps := schema.Get("dependencies"); deps.IsObject() {
		for _, property := range deps.Keys() {
			if !data.Has(property) {
				continue
			}
			value := deps.Get(property)
			if value.IsArray() {
				s.reportMissingDeps(property, value, data, instancePath, schemaPath+"/dependencies", "dependencies", errors)
				continue
			}
			s.validate(value, data, instancePath, schemaPath+"/dependencies/"+escapePointer(property), errors)
		}
	}
	if deps := schema.Get("dependentSchemas"); deps.IsObject() && s.draft != Draft07 {
		for _, property := range deps.Keys() {
			if !data.Has(property) {
				continue
			}
			s.validate(deps.Get(property), data, instancePath, schemaPath+"/dependentSchemas/"+escapePointer(property), errors)
		}
	}
	if names := schema.Get("propertyNames"); !names.IsUndefined() {
		for _, key := range keys {
			before := len(*errors)
			s.validate(names, jsval.S(key), instancePath, schemaPath+"/propertyNames", errors)
			if len(*errors) > before {
				s.addError(errors, instancePath, schemaPath+"/propertyNames", "propertyNames",
					"property name must be valid", jsval.O(jsval.P("propertyName", jsval.S(key))))
			}
		}
	}
	properties := schema.Get("properties")
	patternProperties := schema.Get("patternProperties")
	if additional := schema.Get("additionalProperties"); !additional.IsUndefined() {
		for _, key := range keys {
			if properties.IsObject() && properties.Has(key) {
				continue
			}
			if matchesPatternProperty(patternProperties, key) {
				continue
			}
			if additional.IsBool() && !additional.Bool() {
				s.addError(errors, instancePath, schemaPath+"/additionalProperties", "additionalProperties",
					"must NOT have additional properties", jsval.O(jsval.P("additionalProperty", jsval.S(key))))
				continue
			}
			s.validate(additional, data.Get(key), instancePath+"/"+escapePointer(key), schemaPath+"/additionalProperties", errors)
		}
	}
	if properties.IsObject() {
		for _, name := range properties.Keys() {
			if !data.Has(name) {
				continue
			}
			s.validate(properties.Get(name), data.Get(name), instancePath+"/"+escapePointer(name),
				schemaPath+"/properties/"+escapePointer(name), errors)
		}
	}
	if patternProperties.IsObject() {
		for _, pattern := range patternProperties.Keys() {
			re, err := compilePattern(pattern)
			if err != nil {
				continue
			}
			for _, key := range keys {
				if !re.MatchString(key) {
					continue
				}
				s.validate(patternProperties.Get(pattern), data.Get(key), instancePath+"/"+escapePointer(key),
					schemaPath+"/patternProperties/"+encodePointerSegment(pattern), errors)
			}
		}
	}
}

func (s *Schema) checkDependentRequired(deps, data jsval.Value, instancePath, schemaPath, keyword string, errors *[]Error) {
	for _, property := range deps.Keys() {
		if !data.Has(property) {
			continue
		}
		s.reportMissingDeps(property, deps.Get(property), data, instancePath, schemaPath, keyword, errors)
	}
}

func (s *Schema) reportMissingDeps(property string, list, data jsval.Value, instancePath, schemaPath, keyword string, errors *[]Error) {
	names := []string{}
	for _, item := range list.Items() {
		names = append(names, item.Str())
	}
	for _, item := range list.Items() {
		if data.Has(item.Str()) {
			continue
		}
		word := "property"
		if len(names) > 1 {
			word = "properties"
		}
		s.addError(errors, instancePath, schemaPath, keyword,
			fmt.Sprintf("must have %s %s when property %s is present", word, strings.Join(names, ", "), property),
			jsval.O(
				jsval.P("property", jsval.S(property)),
				jsval.P("missingProperty", item),
				jsval.P("depsCount", jsval.I(len(names))),
				jsval.P("deps", jsval.S(strings.Join(names, ", "))),
			))
	}
}

func matchesPatternProperty(patternProperties jsval.Value, key string) bool {
	if !patternProperties.IsObject() {
		return false
	}
	for _, pattern := range patternProperties.Keys() {
		re, err := compilePattern(pattern)
		if err != nil {
			continue
		}
		if re.MatchString(key) {
			return true
		}
	}
	return false
}

func escapePointer(segment string) string {
	return strings.ReplaceAll(strings.ReplaceAll(segment, "~", "~0"), "/", "~1")
}

// encodePointerSegment percent-encodes a pointer segment the way schema paths report
// pattern properties.
func encodePointerSegment(segment string) string {
	escaped := escapePointer(segment)
	var sb strings.Builder
	for _, b := range []byte(escaped) {
		if isPointerSafe(b) {
			sb.WriteByte(b)
			continue
		}
		sb.WriteString(fmt.Sprintf("%%%02X", b))
	}
	return sb.String()
}

func isPointerSafe(b byte) bool {
	switch {
	case b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z', b >= '0' && b <= '9':
		return true
	}
	return strings.IndexByte("-_.!~*'()", b) >= 0
}

var patternCache = map[string]*regexp.Regexp{}

// compilePattern translates a JavaScript regular expression into a Go one for the subset
// JSON Schema patterns use.
func compilePattern(pattern string) (*regexp.Regexp, error) {
	if re, ok := patternCache[pattern]; ok {
		return re, nil
	}
	re, err := regexp.Compile(translatePattern(pattern))
	if err != nil {
		return nil, err
	}
	patternCache[pattern] = re
	return re, nil
}

// translatePattern rewrites the JavaScript-only escapes Go's regexp does not accept.
func translatePattern(pattern string) string {
	var sb strings.Builder
	runes := []rune(pattern)
	for i := 0; i < len(runes); i++ {
		if runes[i] != '\\' || i+1 >= len(runes) {
			sb.WriteRune(runes[i])
			continue
		}
		switch runes[i+1] {
		case 'd', 'D', 'w', 'W', 's', 'S', 'b', 'B', 'A', 'z', 'n', 'r', 't', 'f', 'v', '\\', '/', '.', '+', '*', '?',
			'(', ')', '[', ']', '{', '}', '|', '^', '$', 'x', 'u', 'p', 'P', 'Q', 'E', 'a':
			sb.WriteRune(runes[i])
			sb.WriteRune(runes[i+1])
			i++
		default:
			if runes[i+1] >= '1' && runes[i+1] <= '9' {
				// Back-references cannot be expressed; keep the digit as a literal.
				sb.WriteRune(runes[i+1])
				i++
				continue
			}
			sb.WriteRune(runes[i+1])
			i++
		}
	}
	return sb.String()
}

// simpleTypes are the type names a schema may use.
var simpleTypes = []string{"array", "boolean", "integer", "null", "number", "object", "string"}

// checkSchema validates the schema itself, collecting the problems a meta-schema check
// would report. A failure that stops compilation outright is returned as an error.
func checkSchema(schema jsval.Value, pointer string, problems *[]string) error {
	if schema.IsBool() || schema.IsUndefined() {
		return nil
	}
	if !schema.IsObject() {
		*problems = append(*problems, fmt.Sprintf("data%s must be object,boolean", pointer))
		return nil
	}
	if t := schema.Get("type"); !t.IsUndefined() {
		switch {
		case t.IsString():
			if !containsString(simpleTypes, t.Str()) {
				*problems = append(*problems,
					fmt.Sprintf("data%s/type must be equal to one of the allowed values", pointer),
					fmt.Sprintf("data%s/type must be array", pointer),
					fmt.Sprintf("data%s/type must match a schema in anyOf", pointer))
			}
		case t.IsArray():
			bad := []string{}
			for i, item := range t.Items() {
				if !item.IsString() || !containsString(simpleTypes, item.Str()) {
					bad = append(bad, fmt.Sprintf("data%s/type/%d must be equal to one of the allowed values", pointer, i))
				}
			}
			if len(bad) > 0 {
				*problems = append(*problems, fmt.Sprintf("data%s/type must be equal to one of the allowed values", pointer))
				*problems = append(*problems, bad...)
				*problems = append(*problems, fmt.Sprintf("data%s/type must match a schema in anyOf", pointer))
			}
		default:
			*problems = append(*problems,
				fmt.Sprintf("data%s/type must be equal to one of the allowed values", pointer),
				fmt.Sprintf("data%s/type must be array", pointer),
				fmt.Sprintf("data%s/type must match a schema in anyOf", pointer))
		}
	}
	for _, keyword := range []string{"maximum", "minimum", "exclusiveMaximum", "exclusiveMinimum", "multipleOf"} {
		if value := schema.Get(keyword); !value.IsUndefined() && !value.IsNumber() {
			*problems = append(*problems, fmt.Sprintf("data%s/%s must be number", pointer, keyword))
		}
	}
	for _, keyword := range []string{"maxLength", "minLength", "maxItems", "minItems", "maxProperties", "minProperties"} {
		value := schema.Get(keyword)
		if value.IsUndefined() {
			continue
		}
		if !value.IsNumber() || value.Num() != math.Trunc(value.Num()) {
			*problems = append(*problems, fmt.Sprintf("data%s/%s must be integer", pointer, keyword))
			continue
		}
		if value.Num() < 0 {
			*problems = append(*problems, fmt.Sprintf("data%s/%s must be >= 0", pointer, keyword))
		}
	}
	for _, keyword := range []string{"properties", "patternProperties", "definitions", "$defs", "dependencies", "dependentSchemas", "dependentRequired"} {
		if value := schema.Get(keyword); !value.IsUndefined() && !value.IsObject() {
			*problems = append(*problems, fmt.Sprintf("data%s/%s must be object", pointer, keyword))
		}
	}
	for _, keyword := range []string{"required", "enum", "allOf", "anyOf", "oneOf", "prefixItems"} {
		if value := schema.Get(keyword); !value.IsUndefined() && !value.IsArray() {
			*problems = append(*problems, fmt.Sprintf("data%s/%s must be array", pointer, keyword))
		}
	}
	for _, keyword := range []string{"pattern", "format", "$ref", "$schema", "$id"} {
		if value := schema.Get(keyword); !value.IsUndefined() && !value.IsString() {
			*problems = append(*problems, fmt.Sprintf("data%s/%s must be string", pointer, keyword))
		}
	}
	if pattern := schema.Get("pattern"); pattern.IsString() {
		if _, err := compilePattern(pattern.Str()); err != nil {
			return &CompileError{Message: fmt.Sprintf("Invalid regular expression: /%s/u: %s", pattern.Str(), err)}
		}
	}
	if patternProperties := schema.Get("patternProperties"); patternProperties.IsObject() {
		for _, pattern := range patternProperties.Keys() {
			if _, err := compilePattern(pattern); err != nil {
				return &CompileError{Message: fmt.Sprintf("Invalid regular expression: /%s/u: %s", pattern, err)}
			}
		}
	}
	// Walk the subschemas that keywords introduce.
	for _, keyword := range []string{"not", "if", "then", "else", "contains", "propertyNames", "additionalProperties", "additionalItems", "unevaluatedProperties", "unevaluatedItems"} {
		if value := schema.Get(keyword); !value.IsUndefined() {
			if err := checkSchema(value, pointer+"/"+escapePointer(keyword), problems); err != nil {
				return err
			}
		}
	}
	if items := schema.Get("items"); !items.IsUndefined() {
		if items.IsArray() {
			for i, item := range items.Items() {
				if err := checkSchema(item, fmt.Sprintf("%s/items/%d", pointer, i), problems); err != nil {
					return err
				}
			}
		} else if err := checkSchema(items, pointer+"/items", problems); err != nil {
			return err
		}
	}
	for _, keyword := range []string{"allOf", "anyOf", "oneOf", "prefixItems"} {
		list := schema.Get(keyword)
		if !list.IsArray() {
			continue
		}
		for i, item := range list.Items() {
			if err := checkSchema(item, fmt.Sprintf("%s/%s/%d", pointer, keyword, i), problems); err != nil {
				return err
			}
		}
	}
	for _, keyword := range []string{"properties", "patternProperties", "definitions", "$defs", "dependentSchemas"} {
		group := schema.Get(keyword)
		if !group.IsObject() {
			continue
		}
		for _, name := range group.Keys() {
			if err := checkSchema(group.Get(name), fmt.Sprintf("%s/%s/%s", pointer, keyword, escapePointer(name)), problems); err != nil {
				return err
			}
		}
	}
	return nil
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
