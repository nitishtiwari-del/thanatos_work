// Package jsonschematools ports the json-schema-tools MCP server: JSON Schema
// validation with Ajv's exact semantics, schema inference from sample documents
// and a structural diff between two schemas.
package jsonschematools

import (
	"math"
	"sort"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/ajv"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsregex"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Drafts lists the draft argument's allowed values, in the original's order.
var Drafts = []string{"auto", "draft-07", "2019-09", "2020-12"}

// DetectDraft reads the draft from $schema the way the original does.
func DetectDraft(schema *jsval.Obj) string {
	id := ""
	if s, ok := schema.GetString("$schema"); ok {
		id = s
	}
	switch {
	case strings.Contains(id, "2020-12"):
		return "2020-12"
	case strings.Contains(id, "2019-09"):
		return "2019-09"
	case strings.Contains(id, "draft-04") || strings.Contains(id, "draft-06"):
		return "draft-07"
	default:
		return "draft-07"
	}
}

// draftValue maps a draft name onto the ajv package's draft constants.
func draftValue(draft string) ajv.Draft {
	switch draft {
	case "2020-12":
		return ajv.Draft2020
	case "2019-09":
		return ajv.Draft2019
	default:
		return ajv.Draft7
	}
}

// unsupportedDraft reports the draft-04/06 rejection the original words.
func unsupportedDraft(schemaID string) error {
	return &ToolError{Message: schemaID + " is not supported; Ajv supports draft-07, 2019-09 and 2020-12. Remove $schema or update it."}
}

// ToolError is an error the tool reports as its text.
type ToolError struct{ Message string }

func (e *ToolError) Error() string { return e.Message }

const maxErrors = 200

// ValidationError is one Ajv error, in the shape the tool returns.
type ValidationError struct {
	Path       string
	SchemaPath string
	Keyword    string
	Message    string
	Params     *jsval.Obj
}

// ValidationResult is the validate tool's result object.
type ValidationResult struct {
	Valid      bool
	Draft      string
	ErrorCount int
	Errors     []ValidationError
}

// ToJSON renders the result with the original's key order.
func (r ValidationResult) ToJSON() *jsval.Obj {
	out := jsval.NewObj()
	out.Set("valid", r.Valid)
	out.Set("draft", r.Draft)
	out.Set("error_count", float64(r.ErrorCount))
	errors := jsval.NewArr()
	for _, e := range r.Errors {
		o := jsval.NewObj()
		o.Set("path", e.Path)
		o.Set("schema_path", e.SchemaPath)
		o.Set("keyword", e.Keyword)
		o.Set("message", e.Message)
		o.Set("params", e.Params)
		errors.Append(o)
	}
	out.Set("errors", errors)
	return out
}

// Validate checks data against schema, with Ajv's semantics for the draft.
func Validate(schema *jsval.Obj, data jsval.Value, draft string) (ValidationResult, error) {
	d := draft
	if d == "auto" || d == "" {
		d = DetectDraft(schema)
	}
	if id, ok := schema.GetString("$schema"); ok && (strings.Contains(id, "draft-04") || strings.Contains(id, "draft-06")) {
		return ValidationResult{}, unsupportedDraft(id)
	}
	if err := ajv.CompileCheck(schema, draftValue(d)); err != nil {
		return ValidationResult{}, &ToolError{Message: "schema does not compile: " + err.Error()}
	}
	ok, errs := ajv.Validate(schema, data, draftValue(d))
	count := len(errs)
	if len(errs) > maxErrors {
		errs = errs[:maxErrors]
	}
	out := make([]ValidationError, 0, len(errs))
	for _, e := range errs {
		path := e.InstancePath
		if path == "" {
			path = "/"
		}
		// The original prefixes the instance path (or "(root)") onto Ajv's
		// message, then trims.
		where := e.InstancePath
		if where == "" {
			where = "(root)"
		}
		message := strings.TrimSpace(where + " " + e.Message)
		out = append(out, ValidationError{
			Path:       path,
			SchemaPath: e.SchemaPath,
			Keyword:    e.Keyword,
			Message:    strings.TrimSpace(message),
			Params:     e.Params,
		})
	}
	return ValidationResult{Valid: ok && len(errs) == 0, Draft: d, ErrorCount: count, Errors: out}, nil
}

/* Inference */

// jsonType is one of the types inferSchema names.
type jsonType string

const (
	tNull    jsonType = "null"
	tBoolean jsonType = "boolean"
	tInteger jsonType = "integer"
	tNumber  jsonType = "number"
	tString  jsonType = "string"
	tArray   jsonType = "array"
	tObject  jsonType = "object"
)

// typeOf names a value's JSON type the way the original does.
func typeOf(v jsval.Value) jsonType {
	switch t := v.(type) {
	case nil:
		return tNull
	case bool:
		return tBoolean
	case float64:
		if t == math.Trunc(t) {
			return tInteger
		}
		return tNumber
	case string:
		return tString
	case *jsval.Obj:
		return tObject
	case *jsval.Arr:
		return tArray
	}
	return tString
}

// inferFormat pairs each format guess with its test. uuid and uri are
// case-insensitive in the original.
var inferFormats = []struct {
	name       string
	pattern    string
	ignoreCase bool
}{
	{"date-time", `^\d{4}-\d{2}-\d{2}[Tt ]\d{2}:\d{2}(:\d{2}(\.\d+)?)?([Zz]|[+-]\d{2}:\d{2})$`, false},
	{"date", `^\d{4}-\d{2}-\d{2}$`, false},
	{"time", `^\d{2}:\d{2}:\d{2}(\.\d+)?([Zz]|[+-]\d{2}:\d{2})?$`, false},
	{"email", `^[^\s@]+@[^\s@]+\.[^\s@]+$`, false},
	{"uuid", `^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`, true},
	{"uri", `^[a-z][a-z0-9+.-]*:\/\/\S+$`, true},
	{"ipv4", `^(\d{1,3}\.){3}\d{1,3}$`, false},
}

// InferOptions configures inferSchema. A nil DetectFormats keeps format
// detection on, like the original's undefined.
type InferOptions struct {
	EnumThreshold int
	DetectFormats *bool
}

// InferSchema builds a schema describing every sample.
func InferSchema(samples []jsval.Value, options InferOptions, depth int) *jsval.Obj {
	if len(samples) == 0 {
		return jsval.NewObj()
	}
	if depth > 32 {
		return jsval.NewObj()
	}
	types := map[jsonType]bool{}
	for _, s := range samples {
		types[typeOf(s)] = true
	}
	// The original keeps the first-seen order of the types and drops integer
	// once number appears.
	if types[tNumber] && types[tInteger] {
		delete(types, tInteger)
	}
	var typeList []jsonType
	for _, s := range samples {
		t := typeOf(s)
		if types[t] && !containsType(typeList, t) {
			typeList = append(typeList, t)
		}
	}
	schema := jsval.NewObj()
	if len(typeList) == 1 {
		schema.Set("type", string(typeList[0]))
	} else {
		arr := jsval.NewArr()
		for _, t := range typeList {
			arr.Append(string(t))
		}
		schema.Set("type", arr)
	}

	if types[tString] {
		var strs []string
		for _, s := range samples {
			if str, ok := s.(string); ok {
				strs = append(strs, str)
			}
		}
		detect := true
		if options.DetectFormats != nil {
			detect = *options.DetectFormats
		}
		if detect && len(strs) > 0 {
			for _, f := range inferFormats {
				all := true
				for _, s := range strs {
					if !matchSimple(f.pattern, s, f.ignoreCase) {
						all = false
						break
					}
				}
				if all {
					schema.Set("format", f.name)
					break
				}
			}
		}
		threshold := options.EnumThreshold
		if threshold > 0 && len(strs) >= 3 {
			if _, hasFormat := schema.Get("format"); !hasFormat {
				distinct := distinctStrings(strs)
				if len(distinct) <= threshold && len(distinct) < len(strs) {
					jsSortStrings(distinct)
					arr := jsval.NewArr()
					for _, s := range distinct {
						arr.Append(s)
					}
					schema.Set("enum", arr)
				}
			}
		}
	}
	if types[tObject] {
		var objects []*jsval.Obj
		for _, s := range samples {
			if o, ok := s.(*jsval.Obj); ok {
				objects = append(objects, o)
			}
		}
		keySet := map[string]bool{}
		var keys []string
		for _, o := range objects {
			for _, k := range o.Keys() {
				if !keySet[k] {
					keySet[k] = true
					keys = append(keys, k)
				}
			}
		}
		jsSortStrings(keys)
		properties := jsval.NewObj()
		required := []string{}
		for _, key := range keys {
			present := make([]*jsval.Obj, 0, len(objects))
			for _, o := range objects {
				if _, ok := o.Get(key); ok {
					present = append(present, o)
				}
			}
			values := make([]jsval.Value, 0, len(present))
			for _, o := range present {
				v, _ := o.Get(key)
				values = append(values, v)
			}
			if key != "__proto__" {
				// Assigning to {} in JavaScript, which the original does, sets
				// the prototype instead of adding the key.
				properties.Set(key, InferSchema(values, options, depth+1))
			}
			if len(present) == len(objects) {
				required = append(required, key)
			}
		}
		schema.Set("properties", properties)
		if len(required) > 0 {
			arr := jsval.NewArr()
			for _, r := range required {
				arr.Append(r)
			}
			schema.Set("required", arr)
		}
	}
	if types[tArray] {
		items := &jsval.Arr{}
		for _, s := range samples {
			if a, ok := s.(*jsval.Arr); ok {
				for i := 0; i < a.Len(); i++ {
					items.Append(a.Get(i))
				}
			}
		}
		if items.Len() > 0 {
			schema.Set("items", InferSchema(items.Items, options, depth+1))
		} else {
			schema.Set("items", jsval.NewObj())
		}
	}
	return schema
}

// containsType reports whether the list already holds t.
func containsType(list []jsonType, t jsonType) bool {
	for _, x := range list {
		if x == t {
			return true
		}
	}
	return false
}

// distinctStrings keeps the first occurrence of each string, in order.
func distinctStrings(list []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range list {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// jsSortStrings sorts the way JavaScript's Array.prototype.sort does: by
// UTF-16 code unit.
func jsSortStrings(list []string) {
	sort.SliceStable(list, func(i, j int) bool {
		return utf16Less(list[i], list[j])
	})
}

// utf16Less reports whether a sorts before b, by UTF-16 code unit the way
// JavaScript's default sort compares strings.
func utf16Less(a, b string) bool {
	ra, rb := []rune(a), []rune(b)
	i, j := 0, 0
	for i < len(ra) && j < len(rb) {
		ua, ub := utf16Unit(ra[i]), utf16Unit(rb[j])
		if ua != ub {
			return ua < ub
		}
		i++
		j++
	}
	return len(ra) < len(rb)
}

// utf16Unit maps a rune onto the first UTF-16 code unit JavaScript would see,
// which is what its sort compares for the astral plane.
func utf16Unit(r rune) uint16 {
	if r > 0xFFFF {
		return uint16(0xD800 + (r-0x10000)>>10)
	}
	return uint16(r)
}

// matchSimple runs one of the inference regular expressions, with the flags
// the original gives it.
func matchSimple(pattern, s string, ignoreCase bool) bool {
	re, err := jsregex.Compile(pattern, jsregex.Flags{IgnoreCase: ignoreCase})
	if err != nil {
		return false
	}
	return re.Test(s)
}

/* Diff */

// Impact classifies a change from the point of view of data valid under the
// old schema.
type Impact string

const (
	Breaking   Impact = "breaking"
	Compatible Impact = "compatible"
	Review     Impact = "review"
)

// SchemaChange is one change the diff reports.
type SchemaChange struct {
	Path      string
	Change    string
	Impact    Impact
	Before    jsval.Value
	HasBefore bool
	After     jsval.Value
	HasAfter  bool
	Reason    string
}

// ToJSON renders the change with the original's key order, omitting absent
// before and after fields.
func (c SchemaChange) ToJSON() *jsval.Obj {
	o := jsval.NewObj()
	o.Set("path", c.Path)
	o.Set("change", c.Change)
	o.Set("impact", string(c.Impact))
	if c.HasBefore {
		o.Set("before", c.Before)
	}
	if c.HasAfter {
		o.Set("after", c.After)
	}
	o.Set("reason", c.Reason)
	return o
}

// typeWidening maps a type onto the types that also accept it.
var typeWidening = map[string][]string{"integer": {"number"}}

// asTypes reads a type keyword as a list of type names, mapping every entry
// to a string the way the original does.
func asTypes(t jsval.Value) []string {
	if arr, ok := t.(*jsval.Arr); ok {
		out := make([]string, 0, arr.Len())
		for i := 0; i < arr.Len(); i++ {
			out = append(out, jsToString(arr.Get(i)))
		}
		return out
	}
	if s, ok := t.(string); ok {
		return []string{s}
	}
	return nil
}

// same compares two JSON values the way JSON.stringify does: equal value and,
// for objects, equal key order.
func same(a, b jsval.Value) bool {
	return jsval.MustStringify(a, 0) == jsval.MustStringify(b, 0)
}

// strictSame compares two values the way JavaScript's === does: primitives by
// value, objects and arrays by identity.
func strictSame(a, b jsval.Value) bool {
	switch at := a.(type) {
	case *jsval.Obj:
		bt, ok := b.(*jsval.Obj)
		return ok && at == bt
	case *jsval.Arr:
		bt, ok := b.(*jsval.Arr)
		return ok && at == bt
	}
	return same(a, b)
}

// get reads a keyword, returning nil when it is absent.
func get(o *jsval.Obj, key string) jsval.Value {
	v, _ := o.Get(key)
	return v
}

// asObjectOrNull coerces a schema value to the object the diff walks, like the
// original's `b` and `a` locals.
func asObjectOrNull(v jsval.Value) *jsval.Obj {
	if o, ok := v.(*jsval.Obj); ok {
		return o
	}
	return jsval.NewObj()
}

// DiffSchemas compares before and after, appending every change to out.
func DiffSchemas(before, after jsval.Value, path string, out *[]SchemaChange, depth int) {
	if depth > 64 {
		return
	}
	b := asObjectOrNull(before)
	a := asObjectOrNull(after)
	p := path
	if p == "" {
		p = "/"
	}

	bHasType, aHasType := b.Has("type"), a.Has("type")
	if bHasType != aHasType || !same(get(b, "type"), get(a, "type")) {
		bt := asTypes(get(b, "type"))
		at := asTypes(get(a, "type"))
		widened := true
		for _, t := range bt {
			accepted := false
			for _, u := range at {
				if t == u {
					accepted = true
					break
				}
			}
			if !accepted {
				for _, w := range typeWidening[t] {
					for _, u := range at {
						if w == u {
							accepted = true
							break
						}
					}
				}
			}
			if !accepted {
				widened = false
				break
			}
		}
		impact := Breaking
		if len(bt) == 0 {
			impact = Breaking
		} else if widened {
			impact = Compatible
		}
		reason := "values of a previously accepted type are now rejected"
		if widened {
			reason = "every previous type is still accepted"
		}
		*out = append(*out, SchemaChange{Path: p, Change: "type", Impact: impact,
			Before: get(b, "type"), HasBefore: bHasType, After: get(a, "type"), HasAfter: aHasType, Reason: reason})
	}

	bProps := asProps(get(b, "properties"))
	aProps := asProps(get(a, "properties"))
	bReq := stringSet(get(b, "required"))
	aReq := stringSet(get(a, "required"))
	for _, key := range bProps.Keys() {
		if _, ok := aProps.Get(key); !ok {
			additional, hasAdditional := a.Get("additionalProperties")
			impact := Review
			reason := "the property is no longer described; readers that depend on it lose its contract"
			if hasAdditional && additional == false {
				impact = Breaking
				reason = "documents that still send it are rejected by additionalProperties: false"
			}
			*out = append(*out, SchemaChange{Path: subPath(p, "properties", key), Change: "property removed",
				Impact: impact, Reason: reason})
		}
	}
	for _, key := range aProps.Keys() {
		sub := subPath(p, "properties", key)
		if _, ok := bProps.Get(key); !ok {
			impact := Compatible
			reason := "optional, so existing documents stay valid"
			if aReq.has(key) {
				impact = Breaking
				reason = "it is required, so existing documents without it are rejected"
			}
			*out = append(*out, SchemaChange{Path: sub, Change: "property added", Impact: impact, Reason: reason})
		} else {
			DiffSchemas(bProps.MustGet(key), aProps.MustGet(key), sub, out, depth+1)
		}
	}
	for _, key := range aReq.keysInOrder() {
		if !bReq.has(key) {
			if _, inProps := bProps.Get(key); inProps {
				*out = append(*out, SchemaChange{Path: subPath(p, "required", ""), Change: "required added",
					Impact: Breaking, After: key, HasAfter: true, Reason: "documents without " + key + " are now rejected"})
			}
		}
	}
	for _, key := range bReq.keysInOrder() {
		if !aReq.has(key) {
			*out = append(*out, SchemaChange{Path: subPath(p, "required", ""), Change: "required removed",
				Impact: Compatible, Before: key, HasBefore: true, Reason: key + " became optional; readers must handle its absence"})
		}
	}

	bAdd, bHasAdd := b.Get("additionalProperties")
	aAdd, aHasAdd := a.Get("additionalProperties")
	// The original compares these with !==, so equal objects still differ.
	if !((!bHasAdd && !aHasAdd) || (bHasAdd && aHasAdd && strictSame(bAdd, aAdd))) {
		nowClosed := aHasAdd && aAdd == false
		impact := Review
		reason := "unknown properties are now allowed or constrained differently"
		if nowClosed {
			impact = Breaking
			reason = "unknown properties are now rejected"
		} else if bHasAdd && bAdd == false {
			impact = Compatible
		}
		before, after := jsval.Value(nil), jsval.Value(nil)
		if bHasAdd {
			before = bAdd
		}
		if aHasAdd {
			after = aAdd
		}
		*out = append(*out, SchemaChange{Path: subPath(p, "additionalProperties", ""), Change: "additionalProperties",
			Impact: impact, Before: before, HasBefore: bHasAdd, After: after, HasAfter: aHasAdd, Reason: reason})
	}

	if b.Has("enum") || a.Has("enum") {
		be, beIsArr := arrayOrNil(get(b, "enum"))
		ae, aeIsArr := arrayOrNil(get(a, "enum"))
		if !same(be, ae) {
			removed, added := jsval.NewArr(), jsval.NewArr()
			for _, v := range itemsOf(be) {
				if !containsSame(ae, v) {
					removed.Append(v)
				}
			}
			for _, v := range itemsOf(ae) {
				if !containsSame(be, v) {
					added.Append(v)
				}
			}
			impact := Breaking
			reason := ""
			if !beIsArr {
				impact = Breaking
				reason = "values are now restricted to a list"
			} else if !aeIsArr {
				impact = Compatible
				reason = "the restriction was lifted"
			} else if removed.Len() > 0 {
				impact = Breaking
				reason = "values removed: " + jsval.MustStringify(removed, 0)
			} else {
				impact = Compatible
				reason = "values added: " + jsval.MustStringify(added, 0)
			}
			var before, after jsval.Value
			if beIsArr {
				before = be
			}
			if aeIsArr {
				after = ae
			}
			*out = append(*out, SchemaChange{Path: subPath(p, "enum", ""), Change: "enum", Impact: impact,
				Before: before, HasBefore: beIsArr, After: after, HasAfter: aeIsArr, Reason: reason})
		}
	}

	tighten := []struct {
		kw      string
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
	for _, t := range tighten {
		// The original skips equal values with ===, so two equal objects still
		// count as a change.
		bv, bHas := b.Get(t.kw)
		av, aHas := a.Get(t.kw)
		if bHas == aHas && !bHas {
			continue
		}
		if bHas && aHas && strictSame(bv, av) {
			continue
		}
		bNum, bIsNum := numOrNil(bv)
		aNum, aIsNum := numOrNil(av)
		// The original reads a bound that is not a number as undefined, so an
		// absent bound and a non-number one decide the same way.
		impact := Compatible
		switch {
		case !aHas || !aIsNum:
		case !bHas || !bIsNum:
			impact = Breaking
		case t.tighter(bNum, aNum):
			impact = Breaking
		}
		reason := "the constraint is looser or removed"
		if impact == Breaking {
			reason = "the constraint is tighter than before"
		}
		before, after := jsval.Value(nil), jsval.Value(nil)
		if bHas {
			before = bv
		}
		if aHas {
			after = av
		}
		*out = append(*out, SchemaChange{Path: subPath(p, t.kw, ""), Change: t.kw, Impact: impact,
			Before: before, HasBefore: bHas, After: after, HasAfter: aHas, Reason: reason})
	}
	for _, kw := range []string{"pattern", "format", "const", "multipleOf", "uniqueItems", "$ref", "contentEncoding"} {
		bv, bHas := b.Get(kw)
		av, aHas := a.Get(kw)
		if bHas == aHas && same(bv, av) {
			continue
		}
		impact := Review
		reason := "the constraint changed; whether old values still pass depends on the data"
		if !aHas {
			impact = Compatible
			reason = "the constraint was removed"
		} else if !bHas {
			impact = Breaking
			reason = "a new constraint applies"
		}
		before, after := jsval.Value(nil), jsval.Value(nil)
		if bHas {
			before = bv
		}
		if aHas {
			after = av
		}
		*out = append(*out, SchemaChange{Path: subPath(p, kw, ""), Change: kw, Impact: impact,
			Before: before, HasBefore: bHas, After: after, HasAfter: aHas, Reason: reason})
	}
	bItems, bHasItems := b.Get("items")
	aItems, aHasItems := a.Get("items")
	if bHasItems || aHasItems {
		switch {
		case aHasItems && !bHasItems:
			*out = append(*out, SchemaChange{Path: subPath(p, "items", ""), Change: "items added",
				Impact: Breaking, Reason: "array elements are now constrained"})
		case !aHasItems && bHasItems:
			*out = append(*out, SchemaChange{Path: subPath(p, "items", ""), Change: "items removed",
				Impact: Compatible, Reason: "array elements are no longer constrained"})
		case !isArray(bItems) && !isArray(aItems):
			DiffSchemas(bItems, aItems, subPath(p, "items", ""), out, depth+1)
		case !same(bItems, aItems):
			*out = append(*out, SchemaChange{Path: subPath(p, "items", ""), Change: "items", Impact: Review,
				Before: bItems, HasBefore: true, After: aItems, HasAfter: true,
				Reason: "tuple-style items changed"})
		}
	}
	for _, kw := range []string{"oneOf", "anyOf", "allOf", "not", "if", "then", "else", "patternProperties", "dependentRequired", "$defs", "definitions"} {
		bv, bHas := b.Get(kw)
		av, aHas := a.Get(kw)
		if bHas == aHas && same(bv, av) {
			continue
		}
		before, after := jsval.Value(nil), jsval.Value(nil)
		if bHas {
			before = bv
		}
		if aHas {
			after = av
		}
		*out = append(*out, SchemaChange{Path: subPath(p, kw, ""), Change: kw, Impact: Review,
			Before: before, HasBefore: bHas, After: after, HasAfter: aHas,
			Reason: "composition keywords are compared as a whole; inspect the change by hand"})
	}
	for _, kw := range []string{"title", "description", "examples", "default", "deprecated", "$comment"} {
		bv, bHas := b.Get(kw)
		av, aHas := a.Get(kw)
		if bHas == aHas && same(bv, av) {
			continue
		}
		before, after := jsval.Value(nil), jsval.Value(nil)
		if bHas {
			before = bv
		}
		if aHas {
			after = av
		}
		*out = append(*out, SchemaChange{Path: subPath(p, kw, ""), Change: kw, Impact: Compatible,
			Before: before, HasBefore: bHas, After: after, HasAfter: aHas,
			Reason: "annotation only, no effect on validation"})
	}
}

// subPath builds `${p === "/" ? "" : p}/${part}/${key}`.
func subPath(p, part, key string) string {
	prefix := p
	if prefix == "/" {
		prefix = ""
	}
	if key != "" {
		return prefix + "/" + part + "/" + key
	}
	return prefix + "/" + part
}

// asProps reads a properties value as an object, defaulting to empty.
func asProps(v jsval.Value) *jsval.Obj {
	if o, ok := v.(*jsval.Obj); ok {
		return o
	}
	return jsval.NewObj()
}

// stringSet reads a required value as an ordered set of names.
type orderedSet struct {
	order map[string]int
	keys  []string
}

func (s *orderedSet) has(key string) bool { return s.order[key] > 0 }

func (s *orderedSet) keysInOrder() []string { return s.keys }

func stringSet(v jsval.Value) *orderedSet {
	s := &orderedSet{order: map[string]int{}}
	if arr, ok := v.(*jsval.Arr); ok {
		for i := 0; i < arr.Len(); i++ {
			s.add(jsToString(arr.Get(i)))
		}
	}
	return s
}

func (s *orderedSet) add(str string) {
	if s.order[str] == 0 {
		s.keys = append(s.keys, str)
	}
	s.order[str]++
}

// jsToString coerces a JSON value to a string the way JavaScript's String()
// does, which is what the original's .map(String) applies to type and required
// entries.
func jsToString(v jsval.Value) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		return jsval.NumberToString(t)
	case string:
		return t
	case *jsval.Arr:
		parts := make([]string, 0, t.Len())
		for i := 0; i < t.Len(); i++ {
			e := t.Get(i)
			if e == nil {
				parts = append(parts, "")
				continue
			}
			parts = append(parts, jsToString(e))
		}
		return strings.Join(parts, ",")
	default:
		return "[object Object]"
	}
}

// arrayOrNil returns the array value, or nil for a non-array.
func arrayOrNil(v jsval.Value) (*jsval.Arr, bool) {
	if arr, ok := v.(*jsval.Arr); ok {
		return arr, true
	}
	return nil, false
}

// itemsOf iterates an array's values, tolerating a nil array.
func itemsOf(arr *jsval.Arr) []jsval.Value {
	if arr == nil {
		return nil
	}
	return arr.Items
}

// containsSame reports whether list contains v by JSON equality.
func containsSame(list *jsval.Arr, v jsval.Value) bool {
	if list == nil {
		return false
	}
	for i := 0; i < list.Len(); i++ {
		if same(list.Get(i), v) {
			return true
		}
	}
	return false
}

// numOrNil reads a number value, reporting whether it is one.
func numOrNil(v jsval.Value) (float64, bool) {
	f, ok := v.(float64)
	return f, ok
}

// isArray reports whether the value is an array.
func isArray(v jsval.Value) bool {
	_, ok := v.(*jsval.Arr)
	return ok
}
