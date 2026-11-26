package ajv

import (
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsregex"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// The $schema ids Ajv's per-draft instances register as their own meta-schemas;
// anything else fails the lookup with "no schema with key or ref".
var metaIDs = map[Draft][]string{
	Draft7:    {"http://json-schema.org/draft-07/schema#", "http://json-schema.org/draft-07/schema"},
	Draft2019: {"https://json-schema.org/draft/2019-09/schema", "https://json-schema.org/draft/2019-09/schema#"},
	Draft2020: {"https://json-schema.org/draft/2020-12/schema", "https://json-schema.org/draft/2020-12/schema#"},
}

// knownMetaID reports whether $schema names a meta-schema the instance for this
// draft knows.
func knownMetaID(id string, draft Draft) bool {
	for _, known := range metaIDs[draft] {
		if id == known {
			return true
		}
	}
	return false
}

// errorsText renders Ajv's errorsText with its default dataVar "data".
func errorsText(errs []Error) string {
	parts := make([]string, 0, len(errs))
	for _, e := range errs {
		parts = append(parts, "data"+e.InstancePath+" "+e.Message)
	}
	return strings.Join(parts, ", ")
}

// CompileCheck reports whether Ajv would accept this schema at compile time:
// the $schema must be one it has registered, the schema must validate against
// the draft's meta-schema, every $ref Ajv reaches must resolve, and every
// pattern it compiles must be a regular expression.
func CompileCheck(schema jsval.Value, draft Draft) error {
	if o, ok := schema.(*jsval.Obj); ok {
		if id, ok := o.GetString("$schema"); ok && !knownMetaID(id, draft) {
			return &CompileError{Message: "no schema with key or ref \"" + id + "\""}
		}
	}
	set := metas[draft]
	if set == nil {
		return nil
	}
	v := &validator{draft: draft, root: schema, maxErrors: 10000, docs: set, skipFormats: true, curDoc: set.root}
	v.dynStack = []*jsval.Obj{set.root}
	v.apply(set.root, schema, "", "#")
	if len(v.errors) > 0 {
		return &CompileError{Message: "schema is invalid: " + errorsText(v.errors)}
	}
	walk := &compileWalk{draft: draft, root: schema, ids: map[string]jsval.Value{}, seen: map[string]bool{}}
	collectIDs(schema, walk.ids)
	walk.check(schema)
	if walk.badRef != "" {
		return &CompileError{Message: "can't resolve reference " + walk.badRef + " from id #"}
	}
	if walk.badChain {
		return &CompileError{Message: "Maximum call stack size exceeded"}
	}
	if walk.badPattern != "" {
		return &CompileError{Message: walk.badPattern}
	}
	return nil
}

// compileWalk visits the subschemas Ajv generates code for, remembering the
// first unresolvable $ref and the first pattern that fails to compile. Ajv
// emits keywords in the rule groups [any, number, string, array, object], in
// registration order within each group, and each keyword compiles its
// subschemas as its code is generated.
type compileWalk struct {
	draft      Draft
	root       jsval.Value
	ids        map[string]jsval.Value
	seen       map[string]bool
	badRef     string
	badPattern string
	badChain   bool
}

// check visits one schema and its compiled children.
func (w *compileWalk) check(schema jsval.Value) {
	o, ok := schema.(*jsval.Obj)
	if !ok {
		return
	}
	if w.badRef != "" || w.badPattern != "" || w.badChain {
		return
	}
	w.anyKeywords(o)
	if w.badRef != "" || w.badPattern != "" || w.badChain {
		return
	}
	// The string group compiles the pattern keyword's regular expression.
	if p, ok := o.GetString("pattern"); ok {
		if _, err := jsregex.Compile(p, jsregex.Flags{Unicode: true}); err != nil {
			w.badPattern = err.Error()
			return
		}
	}
	w.arrayKeywords(o)
	if w.badRef != "" || w.badPattern != "" {
		return
	}
	w.objectKeywords(o)
}

// anyKeywords handles the type-less group: the dynamic anchors, $ref, and the
// composition keywords.
func (w *compileWalk) anyKeywords(o *jsval.Obj) {
	// Ajv 2019 accepts $dynamicAnchor as an implemented keyword the draft's
	// meta-schema does not describe, rejecting non-string values itself.
	if da, ok := o.Get("$dynamicAnchor"); ok && w.draft == Draft2019 {
		if _, isStr := da.(string); !isStr {
			w.badPattern = `$dynamicAnchor value must be ["string"]`
			return
		}
	}
	if ref, ok := o.GetString("$ref"); ok && !w.seen[ref] {
		w.seen[ref] = true
		target, _, ok2 := w.resolve(ref)
		if !ok2 {
			w.badRef = ref
			return
		}
		w.check(target)
		// A chain of schemas whose only rule is $ref loops back on itself, which
		// Ajv follows until its stack overflows.
		seen := map[jsval.Value]bool{target: true}
		for n := 0; n < 100; n++ {
			next, isObj := target.(*jsval.Obj)
			if !isObj || !onlyRef(next) {
				break
			}
			inner, _ := next.GetString("$ref")
			step, _, ok3 := w.resolve(inner)
			if !ok3 {
				break
			}
			if seen[step] {
				w.badChain = true
				break
			}
			seen[step] = true
			target = step
		}
	}
	if v, ok := o.Get("not"); ok {
		w.check(v)
	}
	for _, kw := range []string{"anyOf", "oneOf", "allOf"} {
		if v, ok := o.Get(kw); ok {
			if a, isArr := v.(*jsval.Arr); isArr {
				for i := 0; i < a.Len(); i++ {
					w.check(a.Get(i))
				}
			}
		}
	}
	// "if" compiles its own schema and the clauses only when one of them is a
	// schema with a keyword Ajv would check.
	hasThen := w.compilable(o, "then")
	hasElse := w.compilable(o, "else")
	if hasThen || hasElse {
		if v, ok := o.Get("if"); ok {
			w.check(v)
		}
		if hasThen {
			w.check(o.MustGet("then"))
		}
		if hasElse {
			w.check(o.MustGet("else"))
		}
	}
}

// compilable reports whether a clause is a schema Ajv compiles: true, false,
// an empty object or one with only unknown keywords is always valid and
// skipped.
func (w *compileWalk) compilable(o *jsval.Obj, kw string) bool {
	v, ok := o.Get(kw)
	if !ok {
		return false
	}
	return !alwaysValid(v)
}

// alwaysValid reports whether a schema is valid for every document, the way
// Ajv's alwaysValidSchema does: booleans are their own value, and a schema
// without any keyword Ajv implements never rejects anything.
func alwaysValid(v jsval.Value) bool {
	switch t := v.(type) {
	case bool:
		return t
	case *jsval.Obj:
		for _, k := range t.Keys() {
			if ajvKeyword(k) {
				return false
			}
		}
		return true
	}
	return false
}

// ajvKeyword reports whether Ajv implements a keyword.
func ajvKeyword(k string) bool {
	return strings.HasPrefix(k, "$") || map[string]bool{
		"type": true, "const": true, "enum": true, "not": true, "anyOf": true,
		"oneOf": true, "allOf": true, "if": true, "then": true, "else": true,
		"format": true, "title": true, "description": true, "default": true,
		"deprecated": true, "readOnly": true, "writeOnly": true, "examples": true,
		"minimum": true, "maximum": true, "exclusiveMinimum": true, "exclusiveMaximum": true,
		"multipleOf": true, "minLength": true, "maxLength": true, "pattern": true,
		"minItems": true, "maxItems": true, "uniqueItems": true, "contains": true,
		"minContains": true, "maxContains": true, "minProperties": true, "maxProperties": true,
		"required": true, "propertyNames": true, "additionalProperties": true,
		"dependencies": true, "properties": true, "patternProperties": true,
		"dependentRequired": true, "dependentSchemas": true, "items": true,
		"additionalItems": true, "prefixItems": true, "unevaluatedProperties": true,
		"unevaluatedItems": true, "contentMediaType": true, "contentEncoding": true,
		"contentSchema": true, "nullable": true,
	}[k]
}

// arrayKeywords handles the array rule group, in registration order.
func (w *compileWalk) arrayKeywords(o *jsval.Obj) {
	if w.draft == Draft2020 {
		if v, ok := o.Get("prefixItems"); ok {
			if a, isArr := v.(*jsval.Arr); isArr {
				for i := 0; i < a.Len(); i++ {
					w.check(a.Get(i))
				}
			}
		}
		if v, ok := o.Get("items"); ok {
			w.check(v)
		}
	} else {
		items, hasItems := o.Get("items")
		if v, ok := o.Get("additionalItems"); ok && hasItems {
			if _, isTuple := items.(*jsval.Arr); isTuple {
				w.check(v)
			}
		}
		if hasItems {
			switch t := items.(type) {
			case *jsval.Arr:
				for i := 0; i < t.Len(); i++ {
					w.check(t.Get(i))
				}
			default:
				w.check(items)
			}
		}
	}
	if v, ok := o.Get("contains"); ok {
		w.check(v)
	}
	if w.draft != Draft7 {
		if v, ok := o.Get("unevaluatedItems"); ok {
			w.check(v)
		}
	}
}

// objectKeywords handles the object rule group, in registration order.
// patternProperties interleaves each key's regular expression with its value,
// and only the 2019 and 2020 drafts compile the keys.
func (w *compileWalk) objectKeywords(o *jsval.Obj) {
	if v, ok := o.Get("propertyNames"); ok {
		w.check(v)
	}
	if v, ok := o.Get("additionalProperties"); ok {
		w.check(v)
	}
	if v, ok := o.Get("dependencies"); ok {
		if po, isObj := v.(*jsval.Obj); isObj {
			for _, k := range po.Keys() {
				if dep, isSchema := po.MustGet(k).(*jsval.Obj); isSchema {
					w.check(dep)
				}
			}
		}
	}
	if v, ok := o.Get("properties"); ok {
		if po, isObj := v.(*jsval.Obj); isObj {
			for _, k := range po.Keys() {
				w.check(po.MustGet(k))
			}
		}
	}
	if v, ok := o.Get("patternProperties"); ok {
		if po, isObj := v.(*jsval.Obj); isObj {
			for _, k := range po.Keys() {
				if w.draft != Draft7 {
					if _, err := jsregex.Compile(k, jsregex.Flags{Unicode: true}); err != nil {
						w.badPattern = err.Error()
						return
					}
				}
				w.check(po.MustGet(k))
			}
		}
	}
	if w.draft != Draft7 {
		if v, ok := o.Get("dependentSchemas"); ok {
			if po, isObj := v.(*jsval.Obj); isObj {
				for _, k := range po.Keys() {
					w.check(po.MustGet(k))
				}
			}
		}
		if v, ok := o.Get("unevaluatedProperties"); ok {
			w.check(v)
		}
	}
}

// resolve resolves a reference the way the validator does during validation.
func (w *compileWalk) resolve(ref string) (jsval.Value, string, bool) {
	v := &validator{draft: w.draft, root: w.root, ids: w.ids, anchors: map[string]jsval.Value{}, maxErrors: 0}
	collectAnchors(w.root, v.anchors)
	target, _, _, ok := v.resolve(ref, "#")
	return target, "", ok
}

// collectIDs records every $id in a schema, wherever it is declared.
func collectIDs(v jsval.Value, ids map[string]jsval.Value) {
	switch t := v.(type) {
	case *jsval.Obj:
		if id, ok := t.GetString("$id"); ok {
			if _, exists := ids[id]; !exists {
				ids[id] = t
			}
		}
		for _, k := range t.Keys() {
			collectIDs(t.MustGet(k), ids)
		}
	case *jsval.Arr:
		for i := 0; i < t.Len(); i++ {
			collectIDs(t.Get(i), ids)
		}
	}
}

// collectAnchors records every $anchor in a schema.
func collectAnchors(v jsval.Value, anchors map[string]jsval.Value) {
	switch t := v.(type) {
	case *jsval.Obj:
		if a, ok := t.GetString("$anchor"); ok {
			if _, exists := anchors["#"+a]; !exists {
				anchors["#"+a] = t
			}
		}
		for _, k := range t.Keys() {
			collectAnchors(t.MustGet(k), anchors)
		}
	case *jsval.Arr:
		for i := 0; i < t.Len(); i++ {
			collectAnchors(t.Get(i), anchors)
		}
	}
}
