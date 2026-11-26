// Package jsonschematools validates JSON against a schema, infers a schema from samples
// and diffs two schemas with a compatibility assessment.
package jsonschematools

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsonschema"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Drafts are the values the draft argument accepts.
var Drafts = []string{"auto", "draft-07", "2019-09", "2020-12"}

// MaxErrors is the number of validation errors the result lists.
const MaxErrors = 200

var oldDraft = regexp.MustCompile(`draft-0[46]`)

// DetectDraft reads the draft from a schema's $schema keyword.
func DetectDraft(schema jsval.Value) string {
	id := ""
	if schema.Get("$schema").IsString() {
		id = schema.Get("$schema").Str()
	}
	switch {
	case strings.Contains(id, "2020-12"):
		return jsonschema.Draft2020
	case strings.Contains(id, "2019-09"):
		return jsonschema.Draft2019
	default:
		return jsonschema.Draft07
	}
}

// ValidationResult is the outcome of validating one document.
type ValidationResult struct {
	Valid      bool
	Draft      string
	ErrorCount int
	Errors     []jsonschema.Error
}

// Validate checks a document against a schema.
func Validate(schema, data jsval.Value, draft string) (*ValidationResult, error) {
	d := draft
	if draft == "" || draft == "auto" {
		d = DetectDraft(schema)
	}
	if id := schema.Get("$schema"); id.IsString() && oldDraft.MatchString(id.Str()) {
		return nil, fmt.Errorf("%s is not supported; Ajv supports draft-07, 2019-09 and 2020-12. Remove $schema or update it.", id.Str())
	}
	compiled, err := jsonschema.Compile(schema, d)
	if err != nil {
		return nil, fmt.Errorf("schema does not compile: %s", err)
	}
	errors := compiled.Validate(data)
	return &ValidationResult{Valid: len(errors) == 0, Draft: d, ErrorCount: len(errors), Errors: errors}, nil
}

/* Inference */

// InferOptions configure InferSchema.
type InferOptions struct {
	EnumThreshold int
	DetectFormats bool
	MaxDepth      int
}

var inferFormats = []struct {
	name    string
	pattern *regexp.Regexp
}{
	{"date-time", regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[Tt ]\d{2}:\d{2}(:\d{2}(\.\d+)?)?([Zz]|[+-]\d{2}:\d{2})$`)},
	{"date", regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)},
	{"time", regexp.MustCompile(`^\d{2}:\d{2}:\d{2}(\.\d+)?([Zz]|[+-]\d{2}:\d{2})?$`)},
	{"email", regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)},
	{"uuid", regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)},
	{"uri", regexp.MustCompile(`(?i)^[a-z][a-z0-9+.\-]*://\S+$`)},
	{"ipv4", regexp.MustCompile(`^(\d{1,3}\.){3}\d{1,3}$`)},
}

// jsonTypeOf names the JSON type of a value, as the inference needs it.
func jsonTypeOf(v jsval.Value) (string, error) {
	switch v.Kind() {
	case jsval.Null:
		return "null", nil
	case jsval.Bool:
		return "boolean", nil
	case jsval.Number:
		if v.Num() == math.Trunc(v.Num()) && !math.IsInf(v.Num(), 0) {
			return "integer", nil
		}
		return "number", nil
	case jsval.String:
		return "string", nil
	case jsval.Array:
		return "array", nil
	case jsval.Object:
		return "object", nil
	default:
		return "", fmt.Errorf("cannot infer a schema for a undefined value")
	}
}

// InferSchema builds a schema that describes the samples.
func InferSchema(samples []jsval.Value, options InferOptions, depth int) (jsval.Value, error) {
	if len(samples) == 0 {
		return jsval.O(), nil
	}
	maxDepth := options.MaxDepth
	if maxDepth == 0 {
		maxDepth = 32
	}
	if depth > maxDepth {
		return jsval.O(), nil
	}
	order := []string{}
	seen := map[string]bool{}
	for _, sample := range samples {
		name, err := jsonTypeOf(sample)
		if err != nil {
			return jsval.Undef(), err
		}
		if !seen[name] {
			seen[name] = true
			order = append(order, name)
		}
	}
	if seen["number"] && seen["integer"] {
		delete(seen, "integer")
		filtered := order[:0:0]
		for _, name := range order {
			if name != "integer" {
				filtered = append(filtered, name)
			}
		}
		order = filtered
	}
	schema := jsval.NewObj()
	if len(order) == 1 {
		schema.Set("type", jsval.S(order[0]))
	} else {
		schema.Set("type", jsval.Strings(order))
	}

	if seen["string"] {
		strings := []string{}
		for _, sample := range samples {
			if sample.IsString() {
				strings = append(strings, sample.Str())
			}
		}
		hasFormat := false
		if options.DetectFormats && len(strings) > 0 {
			for _, format := range inferFormats {
				all := true
				for _, s := range strings {
					if !format.pattern.MatchString(s) {
						all = false
						break
					}
				}
				if all {
					schema.Set("format", jsval.S(format.name))
					hasFormat = true
					break
				}
			}
		}
		if options.EnumThreshold > 0 && len(strings) >= 3 && !hasFormat {
			distinct := []string{}
			seenValue := map[string]bool{}
			for _, s := range strings {
				if !seenValue[s] {
					seenValue[s] = true
					distinct = append(distinct, s)
				}
			}
			if len(distinct) <= options.EnumThreshold && len(distinct) < len(strings) {
				sort.Strings(distinct)
				schema.Set("enum", jsval.Strings(distinct))
			}
		}
	}
	if seen["object"] {
		objects := []jsval.Value{}
		for _, sample := range samples {
			if sample.IsObject() {
				objects = append(objects, sample)
			}
		}
		keys := []string{}
		seenKey := map[string]bool{}
		for _, object := range objects {
			for _, key := range object.Keys() {
				if !seenKey[key] {
					seenKey[key] = true
					keys = append(keys, key)
				}
			}
		}
		sort.Strings(keys)
		properties := jsval.NewObj()
		required := []string{}
		for _, key := range keys {
			present := []jsval.Value{}
			for _, object := range objects {
				if object.Has(key) {
					present = append(present, object.Get(key))
				}
			}
			sub, err := InferSchema(present, options, depth+1)
			if err != nil {
				return jsval.Undef(), err
			}
			properties.Set(key, sub)
			if len(present) == len(objects) {
				required = append(required, key)
			}
		}
		schema.Set("properties", properties.Value())
		if len(required) > 0 {
			schema.Set("required", jsval.Strings(required))
		}
	}
	if seen["array"] {
		items := []jsval.Value{}
		for _, sample := range samples {
			if sample.IsArray() {
				items = append(items, sample.Items()...)
			}
		}
		if len(items) > 0 {
			sub, err := InferSchema(items, options, depth+1)
			if err != nil {
				return jsval.Undef(), err
			}
			schema.Set("items", sub)
		} else {
			schema.Set("items", jsval.O())
		}
	}
	return schema.Value(), nil
}

/* Diff */

// SchemaChange is one difference between two schemas.
type SchemaChange struct {
	Path   string
	Change string
	Impact string
	Before jsval.Value
	After  jsval.Value

	Reason string
}

var typeWidening = map[string][]string{"integer": {"number"}}

func asTypes(t jsval.Value) []string {
	out := []string{}
	switch {
	case t.IsArray():
		for _, item := range t.Items() {
			out = append(out, stringOf(item))
		}
	case t.IsString():
		out = append(out, t.Str())
	}
	return out
}

// same reports whether two values stringify to the same JSON, as the original's same() does.
func same(a, b jsval.Value) bool {
	return jsval.Equal(a, b)
}

// strictEqual compares two values the way === does: primitives by value, objects and
// arrays by identity, which two parsed documents never share.
func strictEqual(a, b jsval.Value) bool {
	if a.IsObject() || a.IsArray() || b.IsObject() || b.IsArray() {
		return false
	}
	return jsval.Equal(a, b)
}

func childPath(p string) string {
	if p == "/" {
		return ""
	}
	return p
}

// DiffSchemas compares two schemas from the point of view of documents valid under before.
func DiffSchemas(before, after jsval.Value, path string, out []SchemaChange, depth int) []SchemaChange {
	if depth > 64 {
		return out
	}
	b := before
	if !b.IsObject() {
		b = jsval.O()
	}
	a := after
	if !a.IsObject() {
		a = jsval.O()
	}
	p := path
	if p == "" {
		p = "/"
	}

	if !same(b.Get("type"), a.Get("type")) {
		bt := asTypes(b.Get("type"))
		at := asTypes(a.Get("type"))
		widened := true
		for _, t := range bt {
			if containsString(at, t) {
				continue
			}
			ok := false
			for _, w := range typeWidening[t] {
				if containsString(at, w) {
					ok = true
					break
				}
			}
			if !ok {
				widened = false
				break
			}
		}
		impact := "breaking"
		reason := "values of a previously accepted type are now rejected"
		if len(bt) != 0 && widened {
			impact = "compatible"
			reason = "every previous type is still accepted"
		}
		out = append(out, SchemaChange{
			Path: p, Change: "type", Impact: impact,
			Before: b.Get("type"), After: a.Get("type"),
			Reason: reason,
		})
	}

	bProps := b.Get("properties")
	if !bProps.IsObject() {
		bProps = jsval.O()
	}
	aProps := a.Get("properties")
	if !aProps.IsObject() {
		aProps = jsval.O()
	}
	bReq := []string{}
	if b.Get("required").IsArray() {
		for _, item := range b.Get("required").Items() {
			bReq = append(bReq, stringOf(item))
		}
	}
	aReq := []string{}
	if a.Get("required").IsArray() {
		for _, item := range a.Get("required").Items() {
			aReq = append(aReq, stringOf(item))
		}
	}
	for _, key := range bProps.Keys() {
		if aProps.Has(key) {
			continue
		}
		additional := a.Get("additionalProperties")
		closed := additional.IsBool() && !additional.Bool()
		impact := "review"
		reason := "the property is no longer described; readers that depend on it lose its contract"
		if closed {
			impact = "breaking"
			reason = "documents that still send it are rejected by additionalProperties: false"
		}
		out = append(out, SchemaChange{
			Path:   fmt.Sprintf("%s/properties/%s", childPath(p), key),
			Change: "property removed", Impact: impact, Reason: reason,
		})
	}
	for _, key := range aProps.Keys() {
		sub := fmt.Sprintf("%s/properties/%s", childPath(p), key)
		if !bProps.Has(key) {
			impact := "compatible"
			reason := "optional, so existing documents stay valid"
			if containsString(aReq, key) {
				impact = "breaking"
				reason = "it is required, so existing documents without it are rejected"
			}
			out = append(out, SchemaChange{Path: sub, Change: "property added", Impact: impact, Reason: reason})
			continue
		}
		out = DiffSchemas(bProps.Get(key), aProps.Get(key), sub, out, depth+1)
	}
	for _, key := range aReq {
		if !containsString(bReq, key) && bProps.Has(key) {
			out = append(out, SchemaChange{
				Path: childPath(p) + "/required", Change: "required added", Impact: "breaking",
				After:  jsval.S(key),
				Reason: fmt.Sprintf("documents without %s are now rejected", key),
			})
		}
	}
	for _, key := range bReq {
		if !containsString(aReq, key) {
			out = append(out, SchemaChange{
				Path: childPath(p) + "/required", Change: "required removed", Impact: "compatible",
				Before: jsval.S(key),
				Reason: fmt.Sprintf("%s became optional; readers must handle its absence", key),
			})
		}
	}

	if !strictEqual(b.Get("additionalProperties"), a.Get("additionalProperties")) {
		nowClosed := a.Get("additionalProperties").IsBool() && !a.Get("additionalProperties").Bool()
		wasClosed := b.Get("additionalProperties").IsBool() && !b.Get("additionalProperties").Bool()
		impact := "review"
		reason := "unknown properties are now allowed or constrained differently"
		switch {
		case nowClosed:
			impact = "breaking"
			reason = "unknown properties are now rejected"
		case wasClosed:
			impact = "compatible"
		}
		out = append(out, SchemaChange{
			Path: childPath(p) + "/additionalProperties", Change: "additionalProperties", Impact: impact,
			Before: b.Get("additionalProperties"), After: a.Get("additionalProperties"),
			Reason: reason,
		})
	}

	if b.Has("enum") || a.Has("enum") {
		be := b.Get("enum")
		ae := a.Get("enum")
		hasBe := be.IsArray()
		hasAe := ae.IsArray()
		beValue := be
		if !hasBe {
			beValue = jsval.Undef()
		}
		aeValue := ae
		if !hasAe {
			aeValue = jsval.Undef()
		}
		if !same(beValue, aeValue) {
			removed := []jsval.Value{}
			for _, v := range beValue.Items() {
				found := false
				for _, w := range aeValue.Items() {
					if same(v, w) {
						found = true
						break
					}
				}
				if !found {
					removed = append(removed, v)
				}
			}
			added := []jsval.Value{}
			for _, v := range aeValue.Items() {
				found := false
				for _, w := range beValue.Items() {
					if same(v, w) {
						found = true
						break
					}
				}
				if !found {
					added = append(added, v)
				}
			}
			impact := "compatible"
			reason := fmt.Sprintf("values added: %s", jsval.A(added...).Stringify(0))
			switch {
			case !hasBe:
				impact = "breaking"
				reason = "values are now restricted to a list"
			case !hasAe:
				impact = "compatible"
				reason = "the restriction was lifted"
			case len(removed) > 0:
				impact = "breaking"
				reason = fmt.Sprintf("values removed: %s", jsval.A(removed...).Stringify(0))
			}
			out = append(out, SchemaChange{
				Path: childPath(p) + "/enum", Change: "enum", Impact: impact,
				Before: beValue, After: aeValue,
				Reason: reason,
			})
		}
	}

	tighten := []struct {
		keyword string
		tighter func(x, y float64) bool
	}{
		{"minimum", func(x, y float64) bool { return y > x }},
		{"exclusiveMinimum", func(x, y float64) bool { return y > x }},
		{"minLength", func(x, y float64) bool { return y > x }},
		{"minItems", func(x, y float64) bool { return y > x }},
		{"minProperties", func(x, y float64) bool { return y > x }},
		{"maximum", func(x, y float64) bool { return y < x }},
		{"exclusiveMaximum", func(x, y float64) bool { return y < x }},
		{"maxLength", func(x, y float64) bool { return y < x }},
		{"maxItems", func(x, y float64) bool { return y < x }},
		{"maxProperties", func(x, y float64) bool { return y < x }},
	}
	for _, rule := range tighten {
		bv := b.Get(rule.keyword)
		av := a.Get(rule.keyword)
		if strictEqual(bv, av) {
			continue
		}
		impact := "compatible"
		switch {
		case !av.IsNumber():
			impact = "compatible"
		case !bv.IsNumber():
			impact = "breaking"
		case rule.tighter(bv.Num(), av.Num()):
			impact = "breaking"
		}
		reason := "the constraint is looser or removed"
		if impact == "breaking" {
			reason = "the constraint is tighter than before"
		}
		out = append(out, SchemaChange{
			Path: childPath(p) + "/" + rule.keyword, Change: rule.keyword, Impact: impact,
			Before: bv, After: av, Reason: reason,
		})
	}
	for _, keyword := range []string{"pattern", "format", "const", "multipleOf", "uniqueItems", "$ref", "contentEncoding"} {
		bv := b.Get(keyword)
		av := a.Get(keyword)
		if same(bv, av) {
			continue
		}
		impact := "review"
		reason := "the constraint changed; whether old values still pass depends on the data"
		switch {
		case av.IsUndefined():
			impact = "compatible"
			reason = "the constraint was removed"
		case bv.IsUndefined():
			impact = "breaking"
			reason = "a new constraint applies"
		}
		out = append(out, SchemaChange{
			Path: childPath(p) + "/" + keyword, Change: keyword, Impact: impact,
			Before: bv, After: av, Reason: reason,
		})
	}
	if !b.Get("items").IsUndefined() || !a.Get("items").IsUndefined() {
		bItems := b.Get("items")
		aItems := a.Get("items")
		switch {
		case !aItems.IsUndefined() && bItems.IsUndefined():
			out = append(out, SchemaChange{
				Path: childPath(p) + "/items", Change: "items added", Impact: "breaking",
				Reason: "array elements are now constrained",
			})
		case aItems.IsUndefined() && !bItems.IsUndefined():
			out = append(out, SchemaChange{
				Path: childPath(p) + "/items", Change: "items removed", Impact: "compatible",
				Reason: "array elements are no longer constrained",
			})
		case !bItems.IsArray() && !aItems.IsArray():
			out = DiffSchemas(bItems, aItems, childPath(p)+"/items", out, depth+1)
		case !same(bItems, aItems):
			out = append(out, SchemaChange{
				Path: childPath(p) + "/items", Change: "items", Impact: "review",
				Before: bItems, After: aItems,
				Reason: "tuple-style items changed",
			})
		}
	}
	for _, keyword := range []string{"oneOf", "anyOf", "allOf", "not", "if", "then", "else", "patternProperties", "dependentRequired", "$defs", "definitions"} {
		bv := b.Get(keyword)
		av := a.Get(keyword)
		if same(bv, av) {
			continue
		}
		out = append(out, SchemaChange{
			Path: childPath(p) + "/" + keyword, Change: keyword, Impact: "review",
			Before: bv, After: av,
			Reason: "composition keywords are compared as a whole; inspect the change by hand",
		})
	}
	for _, keyword := range []string{"title", "description", "examples", "default", "deprecated", "$comment"} {
		bv := b.Get(keyword)
		av := a.Get(keyword)
		if same(bv, av) {
			continue
		}
		out = append(out, SchemaChange{
			Path: childPath(p) + "/" + keyword, Change: keyword, Impact: "compatible",
			Before: bv, After: av,
			Reason: "annotation only, no effect on validation",
		})
	}
	return out
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func stringOf(v jsval.Value) string {
	switch v.Kind() {
	case jsval.String:
		return v.Str()
	case jsval.Number:
		return jsval.NumberString(v.Num())
	case jsval.Bool:
		if v.Bool() {
			return "true"
		}
		return "false"
	case jsval.Null:
		return "null"
	case jsval.Undefined:
		return "undefined"
	default:
		return "[object Object]"
	}
}
