// Package ajv validates JSON documents against JSON Schema with the same
// keyword semantics, execution order, error messages and error objects as Ajv 8
// running with { allErrors: true, strict: false, allowUnionTypes: true,
// validateFormats: true } plus ajv-formats. Only local "#" pointers are
// resolved; remote references are never fetched.
package ajv

import (
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsregex"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Draft enumerates the drafts the servers validate with.
type Draft string

const (
	Draft7    Draft = "draft-07"
	Draft2019 Draft = "2019-09"
	Draft2020 Draft = "2020-12"
)

// DetectDraft maps a $schema value to a draft.
func DetectDraft(schema *jsval.Obj) Draft {
	id, _ := schema.GetString("$schema")
	switch {
	case strings.Contains(id, "2020-12"):
		return Draft2020
	case strings.Contains(id, "2019-09"):
		return Draft2019
	default:
		return Draft7
	}
}

// Error is one validation failure, mirroring Ajv's ErrorObject.
type Error struct {
	InstancePath string
	SchemaPath   string
	Keyword      string
	Message      string
	Params       *jsval.Obj
}

// Validate reports whether data satisfies schema, and the errors Ajv would list.
// allErrors is Ajv's allErrors mode: every violation is reported.
func Validate(schema jsval.Value, data jsval.Value, draft Draft) (bool, []Error) {
	v := &validator{draft: draft, root: schema, errors: nil, maxErrors: 10000, curDoc: schema}
	v.collectSchemaIDs()
	ok := v.apply(schema, data, "", "#")
	if len(v.errors) == 0 {
		return ok, nil
	}
	return false, v.errors
}

// collectSchemaIDs records every $id in the schema being validated so that
// $id-based references resolve.
func (v *validator) collectSchemaIDs() {
	if v.docs != nil {
		return
	}
	v.ids = map[string]jsval.Value{}
	collectIDs(v.root, v.ids)
	v.anchors = map[string]jsval.Value{}
	collectAnchors(v.root, v.anchors)
}

// validator carries the state of one validation run.
type validator struct {
	draft     Draft
	root      jsval.Value
	errors    []Error
	maxErrors int
	// depth bounds $ref recursion that never descends into the data.
	depth int
	// docs is the meta-schema document set while validating a schema against
	// its draft's meta-schema; nil for ordinary data validation.
	docs *metaSet
	// docBase is the $id of the document a reference is resolved against.
	docBase string
	// ids maps every $id in the user schema to its subschema, and anchors maps
	// every $anchor and $dynamicAnchor to its subschema.
	ids     map[string]jsval.Value
	anchors map[string]jsval.Value
	// dynStack is the dynamic scope: schemas carrying $dynamicAnchor or
	// $recursiveAnchor, outermost first.
	dynStack []*jsval.Obj
	// skipFormats turns format checks off, as Ajv does while validating a
	// schema against its meta-schema.
	skipFormats bool
	// curDoc is the schema document references resolve against.
	curDoc jsval.Value
	// propertyName is injected into every error the propertyNames subschema
	// reports, as Ajv does.
	propertyName *string
	// ev is the evaluated state of the schema level apply is currently
	// checking, returned to whoever called apply: it mirrors Ajv's it.props and
	// it.items, which the unevaluated* keywords compare against.
	ev evaluated
}

// evaluated is what a schema level has already checked: the property names
// properties, patternProperties, additionalProperties and the composition
// keywords covered, and how many array items the item keywords covered.
// all marks the "everything" state Ajv stores as true.
type evaluated struct {
	propsAll bool
	props    map[string]bool
	itemsAll bool
	items    int
	itemsSet bool // distinguishes no items tracked from zero items
}

// addProp records a property name as evaluated.
func (e *evaluated) addProp(name string) {
	if e.propsAll {
		return
	}
	if e.props == nil {
		e.props = map[string]bool{}
	}
	e.props[name] = true
}

// hasProp reports whether a property name was evaluated.
func (e evaluated) hasProp(name string) bool {
	if e.propsAll {
		return true
	}
	return e.props[name]
}

// merge takes what another schema level evaluated, as Ajv's mergeEvaluated
// does: all absorbs everything, otherwise names union and item counts take
// the maximum.
func (e *evaluated) merge(other evaluated) {
	if other.propsAll {
		e.propsAll = true
		e.props = nil
	} else {
		for name := range other.props {
			e.addProp(name)
		}
	}
	if other.itemsAll {
		e.itemsAll = true
		e.itemsSet = true
	} else if other.itemsSet && (!e.itemsSet || other.items > e.items) {
		e.items = other.items
		e.itemsSet = true
	}
}

// fail appends an error, dropping extra ones when the cap is hit.
func (v *validator) fail(instancePath, schemaPath, keyword, message string, params *jsval.Obj) {
	if len(v.errors) >= v.maxErrors {
		return
	}
	if params == nil {
		params = jsval.NewObj()
	}
	if v.propertyName != nil {
		params.Set("propertyName", *v.propertyName)
	}
	v.errors = append(v.errors, Error{
		InstancePath: instancePath,
		SchemaPath:   schemaPath,
		Keyword:      keyword,
		Message:      message,
		Params:       params,
	})
}

// apply runs every keyword of one subschema against data, in Ajv's order.
func (v *validator) apply(schema jsval.Value, data jsval.Value, instancePath, schemaPath string) bool {
	if len(instancePath) > 4000 || v.depth > 200 {
		// A $ref cycle that does not descend into the data would recurse for
		// ever; Ajv overflows the stack, the port stops cleanly.
		return true
	}
	v.depth++
	defer func() { v.depth-- }()
	v.ev = evaluated{}
	switch s := schema.(type) {
	case bool:
		if !s {
			v.fail(instancePath, schemaPath+"/false schema", "false schema", "boolean schema is false", jsval.NewObj())
			return false
		}
		return true
	case nil:
		return true
	case *jsval.Obj:
		pushed := false
		if a, ok := s.GetString("$dynamicAnchor"); ok {
			v.noteAnchor("#"+a, s)
			v.dynStack = append(v.dynStack, s)
			pushed = true
		}
		if ra, ok := s.Get("$recursiveAnchor"); ok {
			if b, isBool := ra.(bool); isBool && b {
				v.dynStack = append(v.dynStack, s)
				pushed = true
			}
		}
		if pushed {
			defer func() { v.dynStack = v.dynStack[:len(v.dynStack)-1] }()
		}
		if a, ok := s.GetString("$anchor"); ok {
			v.noteAnchor("#"+a, s)
		}
		return v.applyObject(s, data, instancePath, schemaPath)
	default:
		// Not a schema; the compile step catches this before validation.
		return true
	}
}

// applyObject evaluates the keyword groups in Ajv's order: the "any" group
// first ($ref, type, const, enum, not, anyOf, oneOf, allOf, if/then/else,
// format), then the type-specific groups (number, string, array, object).
func (v *validator) applyObject(s *jsval.Obj, data jsval.Value, instancePath, schemaPath string) bool {
	valid := true
	// fail appends an error below this schemaPath.
	fail := func(sub, keyword, message string, params *jsval.Obj) {
		v.fail(instancePath, schemaPath+sub, keyword, message, params)
	}
	// st is what this schema level has evaluated so far, merged from every
	// subschema that ran, and handed back to the caller through v.ev.
	st := evaluated{}

	// --- $ref (Ajv's core vocabulary runs first) ---
	if ref, ok := s.GetString("$ref"); ok {
		target, tsp, doc, ok2 := v.resolve(ref, schemaPath)
		if !ok2 {
			// Unresolvable references are a compile error, not a validation
			// error; validation never sees them.
			valid = false
		} else {
			saved := v.curDoc
			v.curDoc = doc
			ok3, targetState := v.applyEval(target, data, instancePath, tsp)
			if !ok3 {
				valid = false
			}
			st.merge(targetState)
			v.curDoc = saved
		}
	}
	if rr, ok := s.GetString("$recursiveRef"); ok {
		target, tsp, ok2 := v.resolveRecursive(rr)
		if ok2 {
			ok3, targetState := v.applyEval(target, data, instancePath, tsp)
			if !ok3 {
				valid = false
			}
			st.merge(targetState)
		}
	}
	if dr, ok := s.GetString("$dynamicRef"); ok {
		target, tsp, ok2 := v.resolveRecursive(dr)
		if ok2 {
			ok3, targetState := v.applyEval(target, data, instancePath, tsp)
			if !ok3 {
				valid = false
			}
			st.merge(targetState)
		}
	}

	// --- validation's any-keywords: type, const, enum ---
	if t, ok := s.Get("type"); ok {
		if !v.checkType(t, data, instancePath, schemaPath) {
			valid = false
		}
	}
	if c, ok := s.Get("const"); ok {
		if !deepEqual(c, data) {
			fail("/const", "const", "must be equal to constant", obj("allowedValue", c))
			valid = false
		}
	}
	if e, ok := s.Get("enum"); ok {
		if arr, isArr := e.(*jsval.Arr); isArr {
			found := false
			for i := 0; i < arr.Len(); i++ {
				if deepEqual(arr.Get(i), data) {
					found = true
					break
				}
			}
			if !found {
				fail("/enum", "enum", "must be equal to one of the allowed values", obj("allowedValues", e))
				valid = false
			}
		}
	}

	// --- applicator's any-keywords: not, anyOf, oneOf, allOf, if/then/else ---
	if sub, ok := s.Get("not"); ok {
		if v.applyQuiet(sub, data) {
			fail("/not", "not", "must NOT be valid", jsval.NewObj())
			valid = false
		}
	}
	if list, ok := s.Get("anyOf"); ok {
		if arr, isArr := list.(*jsval.Arr); isArr {
			matched := false
			for i := 0; i < arr.Len(); i++ {
				ok2, branchState := v.applyQuietEval(arr.Get(i), data)
				if ok2 {
					matched = true
					st.merge(branchState)
				}
			}
			if !matched {
				// Ajv reports each option's errors, then the aggregate.
				for i := 0; i < arr.Len(); i++ {
					v.apply(arr.Get(i), data, instancePath, schemaPath+"/anyOf/"+itoa(i))
				}
				fail("/anyOf", "anyOf", "must match a schema in anyOf", jsval.NewObj())
				valid = false
			}
		}
	}
	if list, ok := s.Get("oneOf"); ok {
		if arr, isArr := list.(*jsval.Arr); isArr {
			var passing []int
			for i := 0; i < arr.Len(); i++ {
				ok2, branchState := v.applyQuietEval(arr.Get(i), data)
				if ok2 {
					passing = append(passing, i)
					st.merge(branchState)
				}
			}
			if len(passing) != 1 {
				// Ajv reports every option's errors, then the aggregate.
				for i := 0; i < arr.Len(); i++ {
					v.apply(arr.Get(i), data, instancePath, schemaPath+"/oneOf/"+itoa(i))
				}
				params := jsval.NewObj()
				if len(passing) > 0 {
					a := &jsval.Arr{}
					for _, idx := range passing {
						a.Append(float64(idx))
					}
					params.Set("passingSchemas", a)
				} else {
					// Ajv's generated code leaves the variable undefined, which
					// serialises as null.
					params.Set("passingSchemas", nil)
				}
				fail("/oneOf", "oneOf", "must match exactly one schema in oneOf", params)
				valid = false
			}
		}
	}
	if list, ok := s.Get("allOf"); ok {
		if arr, isArr := list.(*jsval.Arr); isArr {
			for i := 0; i < arr.Len(); i++ {
				ok2, branchState := v.applyEval(arr.Get(i), data, instancePath, schemaPath+"/allOf/"+itoa(i))
				st.merge(branchState)
				if !ok2 {
					valid = false
				}
			}
		}
	}

	// --- if/then/else: the branch's errors, then the if error ---
	if ifs, ok := s.Get("if"); ok {
		ifOk, ifState := v.applyQuietEval(ifs, data)
		thenClause, hasThen := s.Get("then")
		thenChecked := hasThen && !alwaysValid(thenClause)
		elseClause, hasElse := s.Get("else")
		elseChecked := hasElse && !alwaysValid(elseClause)
		if !thenChecked && !elseChecked {
			// Without a clause to check, Ajv skips the keyword entirely, so the
			// if branch evaluates nothing.
		} else {
			// Ajv keeps the if branch's evaluated names in its own state until a
			// clause that reports names of its own bundles them into a runtime
			// value, which only exists while the clause runs and passes. The
			// names survive when no clause bundles them.
			_, thenState := v.applyQuietEval(thenClause, data)
			_, elseState := v.applyQuietEval(elseClause, data)
			thenBundles := thenChecked && (thenState.propsAll || len(thenState.props) > 0 || thenState.itemsSet)
			elseBundles := elseChecked && (elseState.propsAll || len(elseState.props) > 0 || elseState.itemsSet)
			if ifOk {
				if thenChecked {
					ok2, thenResult := v.applyEval(thenClause, data, instancePath, schemaPath+"/then")
					if ok2 {
						st.merge(thenResult)
						st.merge(ifState)
					} else if !thenBundles {
						st.merge(ifState)
					}
					if !ok2 {
						fail("/if", "if", "must match \"then\" schema", obj("failingKeyword", "then"))
						valid = false
					}
				} else if !elseBundles {
					st.merge(ifState)
				}
			} else {
				if elseChecked {
					ok2, elseResult := v.applyEval(elseClause, data, instancePath, schemaPath+"/else")
					if ok2 {
						st.merge(elseResult)
						if !thenBundles {
							st.merge(ifState)
						}
					} else if !thenBundles && !elseBundles {
						st.merge(ifState)
					}
					if !ok2 {
						fail("/if", "if", "must match \"else\" schema", obj("failingKeyword", "else"))
						valid = false
					}
				} else if !thenBundles {
					st.merge(ifState)
				}
			}
		}
	}

	// --- format (Ajv's format vocabulary follows the applicator) ---
	if f, ok := s.GetString("format"); ok && !v.skipFormats {
		if !FormatOKFor(f, data) {
			fail("/format", "format", "must match format \""+f+"\"", obj("format", f))
			valid = false
		}
	}

	// --- number group ---
	if n, ok := data.(float64); ok {
		if !v.checkNumber(s, n, instancePath, schemaPath) {
			valid = false
		}
	}

	// --- string group ---
	if str, ok := data.(string); ok {
		if !v.checkString(s, str, instancePath, schemaPath) {
			valid = false
		}
	}

	// --- array group ---
	if arr, ok := data.(*jsval.Arr); ok {
		if !v.checkArray(s, arr, instancePath, schemaPath, &st) {
			valid = false
		}
	}

	// --- object group ---
	if obj2, ok := data.(*jsval.Obj); ok {
		if !v.checkObject(s, obj2, instancePath, schemaPath, &st) {
			valid = false
		}
	}

	v.ev = st
	return valid
}

// applyQuiet runs a subschema without recording errors.
func (v *validator) applyQuiet(schema jsval.Value, data jsval.Value) bool {
	saved := v.errors
	savedMax := v.maxErrors
	v.maxErrors = len(v.errors)
	ok := v.apply(schema, data, "", "#")
	v.errors = saved
	v.maxErrors = savedMax
	return ok
}

// applyEval runs a subschema and reports what it evaluated, the state Ajv
// keeps in it.props and it.items and merges from every subschema it runs.
func (v *validator) applyEval(schema, data jsval.Value, instancePath, schemaPath string) (bool, evaluated) {
	ok := v.apply(schema, data, instancePath, schemaPath)
	return ok, v.ev
}

// applyQuietEval runs a subschema without recording errors, reporting what it
// evaluated: the composition keywords merge the state of the branches that
// matched.
func (v *validator) applyQuietEval(schema, data jsval.Value) (bool, evaluated) {
	saved := v.errors
	savedMax := v.maxErrors
	v.maxErrors = len(v.errors)
	ok := v.apply(schema, data, "", "#")
	v.errors = saved
	v.maxErrors = savedMax
	return ok, v.ev
}

// checkType implements the type keyword, with Ajv's union message.
func (v *validator) checkType(t jsval.Value, data jsval.Value, instancePath, schemaPath string) bool {
	types := []string{}
	switch tv := t.(type) {
	case string:
		types = []string{tv}
	case *jsval.Arr:
		for i := 0; i < tv.Len(); i++ {
			if s, ok := tv.Get(i).(string); ok {
				types = append(types, s)
			}
		}
	default:
		return true
	}
	if len(types) == 0 {
		return true
	}
	for _, want := range types {
		if hasJSONType(data, want) {
			return true
		}
	}
	v.fail(instancePath, schemaPath+"/type", "type", "must be "+strings.Join(types, ","), obj("type", t))
	return false
}

func hasJSONType(data jsval.Value, want string) bool {
	switch d := data.(type) {
	case string:
		return want == "string"
	case float64:
		if want == "number" {
			return true
		}
		if want == "integer" {
			return d == float64(int64(d))
		}
		return false
	case bool:
		return want == "boolean"
	case nil:
		return want == "null"
	case *jsval.Obj:
		return want == "object"
	case *jsval.Arr:
		return want == "array"
	}
	return false
}

// checkNumber implements maximum, minimum, exclusiveMaximum, exclusiveMinimum
// and multipleOf.
func (v *validator) checkNumber(s *jsval.Obj, n float64, instancePath, schemaPath string) bool {
	valid := true
	if limit, ok := s.Get("maximum"); ok {
		if lim, isNum := limit.(float64); isNum && !(n <= lim) {
			v.fail(instancePath, schemaPath+"/maximum", "maximum", "must be <= "+formatNumber(lim), obj2("comparison", "<=", "limit", lim))
			valid = false
		}
	}
	if limit, ok := s.Get("minimum"); ok {
		if lim, isNum := limit.(float64); isNum && !(n >= lim) {
			v.fail(instancePath, schemaPath+"/minimum", "minimum", "must be >= "+formatNumber(lim), obj2("comparison", ">=", "limit", lim))
			valid = false
		}
	}
	if limit, ok := s.Get("exclusiveMaximum"); ok {
		if lim, isNum := limit.(float64); isNum && !(n < lim) {
			v.fail(instancePath, schemaPath+"/exclusiveMaximum", "exclusiveMaximum", "must be < "+formatNumber(lim), obj2("comparison", "<", "limit", lim))
			valid = false
		}
	}
	if limit, ok := s.Get("exclusiveMinimum"); ok {
		if lim, isNum := limit.(float64); isNum && !(n > lim) {
			v.fail(instancePath, schemaPath+"/exclusiveMinimum", "exclusiveMinimum", "must be > "+formatNumber(lim), obj2("comparison", ">", "limit", lim))
			valid = false
		}
	}
	if m, ok := s.Get("multipleOf"); ok {
		if mul, isNum := m.(float64); isNum && mul != 0 {
			res := n / mul
			if res != float64(int64(res)) {
				v.fail(instancePath, schemaPath+"/multipleOf", "multipleOf", "must be multiple of "+formatNumber(mul), obj("multipleOf", m))
				valid = false
			}
		}
	}
	return valid
}

// checkString implements maxLength, minLength and pattern.
func (v *validator) checkString(s *jsval.Obj, str string, instancePath, schemaPath string) bool {
	valid := true
	runes := []rune(str)
	if limit, ok := s.Get("maxLength"); ok {
		if lim, isNum := limit.(float64); isNum && float64(len(runes)) > lim {
			v.fail(instancePath, schemaPath+"/maxLength", "maxLength", "must NOT have more than "+formatNumber(lim)+" characters", obj("limit", limit))
			valid = false
		}
	}
	if limit, ok := s.Get("minLength"); ok {
		if lim, isNum := limit.(float64); isNum && float64(len(runes)) < lim {
			v.fail(instancePath, schemaPath+"/minLength", "minLength", "must NOT have fewer than "+formatNumber(lim)+" characters", obj("limit", limit))
			valid = false
		}
	}
	if pat, ok := s.GetString("pattern"); ok {
		if !matchPattern(pat, str) {
			v.fail(instancePath, schemaPath+"/pattern", "pattern", "must match pattern "+jsval.Quote(pat), obj("pattern", pat))
			valid = false
		}
	}
	return valid
}

// checkArray implements maxItems, minItems, uniqueItems, items, prefixItems,
// additionalItems and contains.
func (v *validator) checkArray(s *jsval.Obj, arr *jsval.Arr, instancePath, schemaPath string, st *evaluated) bool {
	valid := true
	if limit, ok := s.Get("maxItems"); ok {
		if lim, isNum := limit.(float64); isNum && float64(arr.Len()) > lim {
			v.fail(instancePath, schemaPath+"/maxItems", "maxItems", "must NOT have more than "+formatNumber(lim)+" items", obj("limit", limit))
			valid = false
		}
	}
	if limit, ok := s.Get("minItems"); ok {
		if lim, isNum := limit.(float64); isNum && float64(arr.Len()) < lim {
			v.fail(instancePath, schemaPath+"/minItems", "minItems", "must NOT have fewer than "+formatNumber(lim)+" items", obj("limit", limit))
			valid = false
		}
	}
	if u, ok := s.Get("uniqueItems"); ok {
		if wantUnique, isBool := u.(bool); isBool && wantUnique {
			// Ajv reports one error, for the last duplicate pair it finds.
			badI, badJ := -1, -1
			for i := 0; i < arr.Len(); i++ {
				for j := 0; j < i; j++ {
					if deepEqual(arr.Get(i), arr.Get(j)) {
						badI, badJ = i, j
					}
				}
			}
			if badI >= 0 {
				v.fail(instancePath, schemaPath+"/uniqueItems", "uniqueItems",
					"must NOT have duplicate items (items ## "+itoa(badJ)+" and "+itoa(badI)+" are identical)",
					obj2("i", float64(badI), "j", float64(badJ)))
				valid = false
			}
		}
	}
	prefixLen := -1
	if v.draft == Draft2020 {
		if pi, ok := s.Get("prefixItems"); ok {
			if list, isArr := pi.(*jsval.Arr); isArr {
				prefixLen = list.Len()
				if list.Len() > 0 {
					st.merge(evaluated{items: list.Len(), itemsSet: true})
				}
				for i := 0; i < list.Len() && i < arr.Len(); i++ {
					if !v.apply(list.Get(i), arr.Get(i), instancePath+"/"+itoa(i), schemaPath+"/prefixItems/"+itoa(i)) {
						valid = false
					}
				}
			}
		}
	}
	if it, ok := s.Get("items"); ok {
		switch sub := it.(type) {
		case *jsval.Obj, bool:
			// A schema for the remaining items evaluates all of them.
			st.merge(evaluated{itemsAll: true, itemsSet: true})
			start := 0
			if prefixLen > 0 {
				start = prefixLen
			}
			if b, isBool := sub.(bool); isBool && !b {
				if prefixLen > 0 {
					// With prefixItems, Ajv turns items:false into a limit.
					if arr.Len() > start {
						v.fail(instancePath, schemaPath+"/items", "items", "must NOT have more than "+itoa(start)+" items", obj("limit", float64(start)))
						valid = false
					}
				} else {
					for i := 0; i < arr.Len(); i++ {
						if !v.apply(sub, arr.Get(i), instancePath+"/"+itoa(i), schemaPath+"/items") {
							valid = false
						}
					}
				}
			} else {
				if v.draft == Draft2020 && prefixLen < 0 {
					start = 0
				}
				for i := start; i < arr.Len(); i++ {
					if !v.apply(sub, arr.Get(i), instancePath+"/"+itoa(i), schemaPath+"/items") {
						valid = false
					}
				}
			}
		case *jsval.Arr:
			if v.draft != Draft2020 {
				n := sub.Len()
				if n > 0 {
					st.merge(evaluated{items: n, itemsSet: true})
				}
				// additionalItems is registered before items, so Ajv checks it first.
				if ai, ok2 := s.Get("additionalItems"); ok2 && arr.Len() > n {
					// additionalItems evaluates every remaining item.
					st.merge(evaluated{itemsAll: true, itemsSet: true})
					switch add := ai.(type) {
					case *jsval.Obj, bool:
						if b, isBool := add.(bool); isBool && !b {
							v.fail(instancePath, schemaPath+"/additionalItems", "additionalItems", "must NOT have more than "+itoa(n)+" items", obj("limit", float64(n)))
							valid = false
						} else {
							for i := n; i < arr.Len(); i++ {
								if !v.apply(add, arr.Get(i), instancePath+"/"+itoa(i), schemaPath+"/additionalItems") {
									valid = false
								}
							}
						}
					}
				}
				for i := 0; i < n && i < arr.Len(); i++ {
					if !v.apply(sub.Get(i), arr.Get(i), instancePath+"/"+itoa(i), schemaPath+"/items/"+itoa(i)) {
						valid = false
					}
				}
			}
		}
	}
	if c, ok := s.Get("contains"); ok {
		// contains evaluates every item.
		st.merge(evaluated{itemsAll: true, itemsSet: true})
		if !v.checkContains(s, c, arr, instancePath, schemaPath) {
			valid = false
		}
	}
	if v.draft != Draft7 {
		if u, ok := s.Get("unevaluatedItems"); ok {
			if !v.checkUnevaluatedItems(u, arr, instancePath, schemaPath, st) {
				valid = false
			}
		}
	}
	return valid
}

// checkContains implements Ajv's contains, including the short-circuits its
// generated code makes: a plain contains reports every item's errors, while
// counting stops at the first item past maxContains, or at minContains
// reached, so later items are never checked.
func (v *validator) checkContains(s *jsval.Obj, c jsval.Value, arr *jsval.Arr, instancePath, schemaPath string) bool {
	// Ajv's classic instance ignores minContains and maxContains; the 2019 and
	// 2020 ones read them.
	minC, maxC := 1, -1
	if v.draft != Draft7 {
		if mc, ok := s.Get("minContains"); ok {
			if n, isNum := mc.(float64); isNum {
				minC = int(n)
			}
		}
		if mc, ok := s.Get("maxContains"); ok {
			if n, isNum := mc.(float64); isNum {
				maxC = int(n)
			}
		}
	}
	if maxC < 0 && minC == 0 {
		// "minContains" == 0 without "maxContains": contains is ignored.
		return true
	}
	containsError := func() {
		params := jsval.NewObj()
		params.Set("minContains", float64(minC))
		if maxC >= 0 {
			params.Set("maxContains", float64(maxC))
			v.fail(instancePath, schemaPath+"/contains", "contains", "must contain at least "+itoa(minC)+" and no more than "+itoa(maxC)+" valid item(s)", params)
		} else {
			v.fail(instancePath, schemaPath+"/contains", "contains", "must contain at least "+itoa(minC)+" valid item(s)", params)
		}
	}
	if maxC >= 0 && minC > maxC {
		// "minContains" > "maxContains" is always invalid.
		containsError()
		return false
	}
	if alwaysValid(c) {
		// An always-valid schema only leaves the length to check.
		ok := arr.Len() >= minC && (maxC < 0 || arr.Len() <= maxC)
		if !ok {
			containsError()
		}
		return ok
	}
	// buffered keeps the items' own errors until the verdict is known: Ajv
	// clears them when the keyword passes.
	mark := len(v.errors)
	count, ok := 0, false
	for i := 0; i < arr.Len(); i++ {
		if v.apply(c, arr.Get(i), instancePath+"/"+itoa(i), schemaPath+"/contains") {
			count++
			if maxC < 0 {
				if count >= minC {
					ok = true
					break
				}
			} else if count > maxC {
				break
			} else if minC == 1 || count >= minC {
				ok = true
			}
		}
	}
	if maxC >= 0 && count > maxC {
		// The items checked before the count ran past maxContains keep their
		// errors; the ones after it were never checked.
		ok = false
		containsError()
		return false
	}
	if !ok {
		containsError()
		return false
	}
	v.errors = v.errors[:mark]
	return true
}

// checkUnevaluatedItems applies the unevaluatedItems keyword to the items no
// other keyword evaluated.
func (v *validator) checkUnevaluatedItems(u jsval.Value, arr *jsval.Arr, instancePath, schemaPath string, st *evaluated) bool {
	if st.itemsAll {
		return true
	}
	count := 0
	if st.itemsSet {
		count = st.items
	}
	valid := true
	if b, isBool := u.(bool); isBool && !b {
		if arr.Len() > count {
			v.fail(instancePath, schemaPath+"/unevaluatedItems", "unevaluatedItems", "must NOT have more than "+itoa(count)+" items", obj("limit", float64(count)))
			valid = false
		}
	} else if o, isObj := u.(*jsval.Obj); isObj && !alwaysValid(u) {
		for i := count; i < arr.Len(); i++ {
			if !v.apply(o, arr.Get(i), instancePath+"/"+itoa(i), schemaPath+"/unevaluatedItems") {
				valid = false
			}
		}
	}
	return valid
}

// checkObject implements maxProperties, minProperties, required, propertyNames,
// additionalProperties, dependencies, dependentRequired, properties and
// patternProperties, in Ajv's order.
func (v *validator) checkObject(s *jsval.Obj, data *jsval.Obj, instancePath, schemaPath string, st *evaluated) bool {
	valid := true
	keys := data.Keys()

	if limit, ok := s.Get("maxProperties"); ok {
		if lim, isNum := limit.(float64); isNum && float64(len(keys)) > lim {
			v.fail(instancePath, schemaPath+"/maxProperties", "maxProperties", "must NOT have more than "+formatNumber(lim)+" properties", obj("limit", limit))
			valid = false
		}
	}
	if limit, ok := s.Get("minProperties"); ok {
		if lim, isNum := limit.(float64); isNum && float64(len(keys)) < lim {
			v.fail(instancePath, schemaPath+"/minProperties", "minProperties", "must NOT have fewer than "+formatNumber(lim)+" properties", obj("limit", limit))
			valid = false
		}
	}
	if req, ok := s.Get("required"); ok {
		if list, isArr := req.(*jsval.Arr); isArr {
			for i := 0; i < list.Len(); i++ {
				name, _ := list.Get(i).(string)
				if _, present := data.Get(name); !present {
					v.fail(instancePath, schemaPath+"/required", "required", "must have required property '"+name+"'", obj("missingProperty", name))
					valid = false
				}
			}
		}
	}
	// additionalProperties (before propertyNames, properties and patternProperties in Ajv's order).
	if ap, ok := s.Get("additionalProperties"); ok {
		st.propsAll = true
		props, _ := s.Get("properties")
		patterns, _ := s.Get("patternProperties")
		propNames := map[string]bool{}
		if po, isObj := props.(*jsval.Obj); isObj {
			for _, k := range po.Keys() {
				propNames[k] = true
			}
		}
		patObj, _ := patterns.(*jsval.Obj)
		for _, key := range keys {
			if propNames[key] {
				continue
			}
			if patObj != nil {
				matched := false
				for _, pk := range patObj.Keys() {
					if matchPattern(pk, key) {
						matched = true
						break
					}
				}
				if matched {
					continue
				}
			}
			switch add := ap.(type) {
			case bool:
				if !add {
					v.fail(instancePath, schemaPath+"/additionalProperties", "additionalProperties", "must NOT have additional properties", obj("additionalProperty", key))
					valid = false
				}
			case *jsval.Obj:
				if !v.apply(add, data.MustGet(key), instancePath+"/"+escapeToken(key), schemaPath+"/additionalProperties") {
					valid = false
				}
			}
		}
	}
	// propertyNames: each key must satisfy the subschema; Ajv reports the
	// nested error first (with the property name added to its params), then
	// the propertyNames error, per key.
	if pn, ok := s.Get("propertyNames"); ok {
		for _, key := range keys {
			saved := v.propertyName
			v.propertyName = &key
			okKey := v.apply(pn, key, instancePath, schemaPath+"/propertyNames")
			v.propertyName = saved
			if !okKey {
				v.fail(instancePath, schemaPath+"/propertyNames", "propertyNames", "property name must be valid", obj("propertyName", key))
				valid = false
			}
		}
	}
	// properties, in the schema's own key order.
	if props, ok := s.Get("properties"); ok {
		if po, isObj := props.(*jsval.Obj); isObj {
			for _, key := range po.Keys() {
				st.addProp(key)
				if val, present := data.Get(key); present {
					if !v.apply(po.MustGet(key), val, instancePath+"/"+escapeToken(key), schemaPath+"/properties/"+escapeToken(key)) {
						valid = false
					}
				}
			}
		}
	}
	// patternProperties, in the schema's own pattern order, per data key.
	if pats, ok := s.Get("patternProperties"); ok {
		if po, isObj := pats.(*jsval.Obj); isObj {
			for _, pk := range po.Keys() {
				for _, key := range keys {
					if matchPattern(pk, key) {
						st.addProp(key)
						if !v.apply(po.MustGet(pk), data.MustGet(key), instancePath+"/"+escapeToken(key), schemaPath+"/patternProperties/"+uriEscape(pk)) {
							valid = false
						}
					}
				}
			}
		}
	}
	// dependencies, then dependentRequired (Ajv's order).
	if deps, ok := s.Get("dependencies"); ok {
		if po, isObj := deps.(*jsval.Obj); isObj {
			for _, prop := range po.Keys() {
				if _, present := data.Get(prop); !present {
					continue
				}
				switch dep := po.MustGet(prop).(type) {
				case *jsval.Arr:
					v.checkDepArray(data, prop, dep, instancePath, schemaPath+"/dependencies", "dependencies")
				case *jsval.Obj, bool:
					if !v.apply(dep, data, instancePath, schemaPath+"/dependencies/"+escapeToken(prop)) {
						valid = false
					}
				}
			}
		}
	}
	if dr, ok := s.Get("dependentRequired"); ok {
		if po, isObj := dr.(*jsval.Obj); isObj {
			for _, prop := range po.Keys() {
				if _, present := data.Get(prop); !present {
					continue
				}
				if deps, isArr := po.MustGet(prop).(*jsval.Arr); isArr {
					v.checkDepArray(data, prop, deps, instancePath, schemaPath+"/dependentRequired", "dependentRequired")
				}
			}
		}
	}
	// dependentSchemas (2019-09 and 2020-12).
	if ds, ok := s.Get("dependentSchemas"); ok {
		if po, isObj := ds.(*jsval.Obj); isObj {
			for _, prop := range po.Keys() {
				if _, present := data.Get(prop); present {
					dep := po.MustGet(prop)
					ok2, depState := v.applyEval(dep, data, instancePath, schemaPath+"/dependentSchemas/"+escapeToken(prop))
					if ok2 {
						st.merge(depState)
					}
					if !ok2 {
						valid = false
					}
				}
			}
		}
	}
	if v.draft != Draft7 {
		if u, ok := s.Get("unevaluatedProperties"); ok {
			if !v.checkUnevaluatedProperties(u, data, instancePath, schemaPath, st) {
				valid = false
			}
		}
	}
	return valid
}

// checkUnevaluatedProperties applies the unevaluatedProperties keyword to the
// property names no other keyword evaluated.
func (v *validator) checkUnevaluatedProperties(u jsval.Value, data *jsval.Obj, instancePath, schemaPath string, st *evaluated) bool {
	if st.propsAll {
		return true
	}
	valid := true
	for _, key := range data.Keys() {
		if st.hasProp(key) {
			continue
		}
		if b, isBool := u.(bool); isBool && !b {
			v.fail(instancePath, schemaPath+"/unevaluatedProperties", "unevaluatedProperties", "must NOT have unevaluated properties", obj("unevaluatedProperty", key))
			valid = false
			continue
		}
		if o, isObj := u.(*jsval.Obj); isObj && !alwaysValid(u) {
			if !v.apply(o, data.MustGet(key), instancePath+"/"+escapeToken(key), schemaPath+"/unevaluatedProperties") {
				valid = false
			}
		}
	}
	return valid
}

// resolve resolves a reference against the current schema document, returning
// the target, the schemaPath Ajv reports errors at, and the document the
// target lives in. Local "#" pointers and empty fragments stay inside the
// current document; "meta/core"-style ids name another document of the
// meta-schema set; anchors name a subschema; $recursiveRef and $dynamicRef are
// handled by resolveRecursive.
// resolve resolves a reference, then applies Ajv's chain following and
// inlining to the target.
func (v *validator) resolve(ref string, base string) (jsval.Value, string, jsval.Value, bool) {
	target, tsp, doc, ok := v.resolveOne(ref, base)
	if !ok {
		return nil, "", nil, false
	}
	return v.inlineRef(target, tsp, doc)
}

// resolveOne resolves a reference once, without following the chain of
// schemas whose only rule is $ref.
func (v *validator) resolveOne(ref string, base string) (jsval.Value, string, jsval.Value, bool) {
	doc := v.curDoc
	if doc == nil {
		doc = v.docRoot()
	}
	if ref == "" || ref == "#" {
		return doc, "#", doc, true
	}
	if strings.HasPrefix(ref, "#") {
		name := strings.TrimPrefix(ref, "#")
		if !strings.HasPrefix(name, "/") && name != "" {
			// An anchor reference: "#meta" inside the meta-schemas.
			if v.docs != nil {
				if target := v.resolveMetaAnchor(name); target != nil {
					return target, ref, doc, true
				}
				return nil, "", nil, false
			}
			if target, ok := v.anchors["#"+name]; ok {
				return target, ref, doc, true
			}
			if t, sp, ok := resolveRef(doc, ref); ok {
				return t, sp, doc, true
			}
			return nil, "", nil, false
		}
		target, _, ok := v.docPointer(doc, name)
		if !ok {
			return nil, "", nil, false
		}
		return target, ref, doc, true
	}
	// A URI: either a document id in the meta-schema set or a $id the user
	// schema declares.
	id, fragment := ref, ""
	if i := strings.Index(ref, "#"); i >= 0 {
		id, fragment = ref[:i], ref[i+1:]
	}
	if v.docs != nil {
		if want, ok := v.docs.docs[id]; ok {
			if fragment == "" {
				return want, "#", want, true
			}
			target, sp, ok2 := v.docPointer(want, fragment)
			return target, sp, want, ok2
		}
		// "meta/core" resolves against the root document's $id.
		if rootID, ok := v.docs.root.GetString("$id"); ok {
			baseID := rootID
			if i := strings.LastIndex(baseID, "/"); i >= 0 {
				baseID = baseID[:i+1]
			}
			if want, ok := v.docs.docs[baseID+id]; ok {
				if fragment == "" {
					return want, "#", want, true
				}
				target, sp, ok2 := v.docPointer(want, fragment)
				return target, sp, want, ok2
			}
		}
		return nil, "", nil, false
	}
	if target, ok := v.ids[id]; ok {
		if fragment == "" {
			return v.inlineRef(target, ref, doc)
		}
		t, _, ok2 := v.docPointer(target, fragment)
		if !ok2 {
			return nil, "", nil, false
		}
		return v.inlineRef(t, ref, doc)
	}
	return nil, "", nil, false
}

// inlineRef applies Ajv's reference handling to a resolved target: it follows
// a chain of schemas whose only rule is $ref, then decides the schemaPath its
// errors report. A target with no reference keyword at any depth is inlined
// into the referencing schema, so its errors sit below the reference string;
// any other target is compiled on its own and reports paths from "#".
func (v *validator) inlineRef(target jsval.Value, ref string, doc jsval.Value) (jsval.Value, string, jsval.Value, bool) {
	seen := map[jsval.Value]bool{target: true}
	for n := 0; n < 100; n++ {
		o, isObj := target.(*jsval.Obj)
		if !isObj || !onlyRef(o) {
			break
		}
		inner, _ := o.GetString("$ref")
		if strings.HasPrefix(inner, "#") && !strings.HasPrefix(inner, "#/") {
			// Ajv resolves anchors one level up, not through the chain, so the
			// chain stops with this target, whose own $ref then resolves with
			// the anchor's name as its error path base.
			break
		}
		saved := v.curDoc
		v.curDoc = doc
		next, _, nextDoc, ok := v.resolveOne(inner, ref)
		v.curDoc = saved
		if !ok {
			break
		}
		if seen[next] {
			// The chain loops, which overflows Ajv's resolver; the port reports
			// the target it stopped at instead.
			break
		}
		seen[next] = true
		target, doc = next, nextDoc
	}
	if hasRefFamily(target) {
		// Ajv compiles this target as its own schema, so its errors report
		// paths from "#" and its own references resolve against the document
		// it was found in.
		return target, "#", doc, true
	}
	return target, ref, doc, true
}

// onlyRef reports whether a schema's single implemented keyword is $ref: Ajv's
// resolver follows such a reference chain to its end.
func onlyRef(o *jsval.Obj) bool {
	if _, ok := o.GetString("$ref"); !ok {
		return false
	}
	for _, k := range o.Keys() {
		if k != "$ref" && ajvKeyword(k) {
			return false
		}
	}
	return true
}

// hasRefFamily reports whether a schema mentions any reference keyword at any
// depth, Ajv's test for a target it cannot inline into the schema that
// references it.
func hasRefFamily(v jsval.Value) bool {
	switch t := v.(type) {
	case bool, float64, string, nil:
		return false
	case *jsval.Obj:
		for _, k := range t.Keys() {
			if k == "$ref" || k == "$recursiveRef" || k == "$recursiveAnchor" || k == "$dynamicRef" || k == "$dynamicAnchor" {
				return true
			}
			if hasRefFamily(t.MustGet(k)) {
				return true
			}
		}
		return false
	case *jsval.Arr:
		for i := 0; i < t.Len(); i++ {
			if hasRefFamily(t.Get(i)) {
				return true
			}
		}
		return false
	default:
		return false
	}
}

// resolveMetaAnchor finds the subschema a $dynamicRef or $recursiveRef names,
// walking the dynamic scope from the outermost anchor, as Ajv resolves them
// while validating a schema against its meta-schema.
func (v *validator) resolveMetaAnchor(name string) jsval.Value {
	for _, s := range v.dynStack {
		if a, ok := s.GetString("$dynamicAnchor"); ok && a == name {
			return s
		}
		if ra, ok := s.Get("$recursiveAnchor"); ok {
			if b, isBool := ra.(bool); isBool && b {
				return s
			}
		}
	}
	// Outside any anchored subschema Ajv resolves to the document root.
	if name == "meta" || name == "" {
		return v.docRoot()
	}
	return nil
}

// docRoot returns the schema document validation started from.
func (v *validator) docRoot() jsval.Value {
	if v.docs != nil {
		return v.docs.root
	}
	return v.root
}

// docPointer resolves a fragment against a document, returning the schemaPath
// Ajv reports for errors inside it (relative to that document).
func (v *validator) docPointer(doc jsval.Value, pointer string) (jsval.Value, string, bool) {
	if pointer == "" {
		return doc, "#", true
	}
	cur := doc
	pointer = strings.TrimPrefix(pointer, "/")
	if pointer == "" {
		return doc, "#", true
	}
	for _, token := range strings.Split(pointer, "/") {
		token = strings.ReplaceAll(token, "~1", "/")
		token = strings.ReplaceAll(token, "~0", "~")
		if o, isObj := cur.(*jsval.Obj); isObj {
			next, ok := o.Get(token)
			if !ok {
				return nil, "", false
			}
			cur = next
			continue
		}
		if arr, isArr := cur.(*jsval.Arr); isArr {
			idx := 0
			digits := true
			for _, c := range token {
				if c < '0' || c > '9' {
					digits = false
					break
				}
				idx = idx*10 + int(c-'0')
			}
			if !digits || idx >= arr.Len() {
				return nil, "", false
			}
			cur = arr.Get(idx)
			continue
		}
		return nil, "", false
	}
	return cur, "#/" + pointer, true
}

// resolveRecursive resolves "$recursiveRef"/"$dynamicRef" values to the
// outermost anchored schema in the dynamic scope.
func (v *validator) resolveRecursive(kind string) (jsval.Value, string, bool) {
	name := strings.TrimPrefix(strings.TrimPrefix(kind, "#"), "/")
	for _, s := range v.dynStack {
		if a, ok := s.GetString("$dynamicAnchor"); ok && a == name {
			return s, "#", true
		}
		if ra, ok := s.Get("$recursiveAnchor"); ok {
			if b, isBool := ra.(bool); isBool && b {
				return s, "#", true
			}
		}
	}
	if v.docs != nil {
		return v.docs.root, "#", true
	}
	return v.root, "#", true
}

// --- helpers ---

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	digits := []byte{}
	for i > 0 {
		digits = append([]byte{byte('0' + i%10)}, digits...)
		i /= 10
	}
	if neg {
		return "-" + string(digits)
	}
	return string(digits)
}

// formatNumber renders a number the way JavaScript would in a template string.
func formatNumber(f float64) string {
	return jsval.NumberToString(f)
}

func obj(key string, value jsval.Value) *jsval.Obj {
	o := jsval.NewObj()
	o.Set(key, value)
	return o
}

func obj2(key1 string, value1 jsval.Value, key2 string, value2 jsval.Value) *jsval.Obj {
	o := jsval.NewObj()
	o.Set(key1, value1)
	o.Set(key2, value2)
	return o
}

// deepEqual compares two JSON values with JavaScript's ===-style structural
// equality (numbers by value, strings exactly, arrays and objects deep, and
// 0 distinct from false).
func deepEqual(a, b jsval.Value) bool {
	switch av := a.(type) {
	case nil:
		return b == nil
	case bool:
		bv, ok := b.(bool)
		return ok && av == bv
	case float64:
		bv, ok := b.(float64)
		return ok && av == bv
	case string:
		bv, ok := b.(string)
		return ok && av == bv
	case *jsval.Arr:
		bv, ok := b.(*jsval.Arr)
		if !ok || av.Len() != bv.Len() {
			return false
		}
		for i := 0; i < av.Len(); i++ {
			if !deepEqual(av.Get(i), bv.Get(i)) {
				return false
			}
		}
		return true
	case *jsval.Obj:
		bv, ok := b.(*jsval.Obj)
		if !ok || av.Len() != bv.Len() {
			return false
		}
		for _, k := range av.Keys() {
			other, present := bv.Get(k)
			if !present || !deepEqual(av.MustGet(k), other) {
				return false
			}
		}
		return true
	}
	return false
}

// matchPattern runs a JavaScript regular expression against s, reporting
// whether it matches anywhere.
func matchPattern(pattern, s string) bool {
	re, err := jsregex.Compile(pattern, jsregex.Flags{})
	if err != nil {
		// An uncompilable pattern is a compile error elsewhere; validation
		// treats it as not matching.
		return false
	}
	return re.Test(s)
}

// uriEscape escapes a token the way Ajv does in schema paths: URI encoding of
// every character outside the unreserved set.
func uriEscape(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '!' || c == '~' || c == '*' ||
			c == '\'' || c == '(' || c == ')' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&0xf])
	}
	return b.String()
}

// isJSONType reports whether s is a JSON Schema type name.
func isJSONType(s string) bool {
	switch s {
	case "string", "number", "integer", "boolean", "null", "object", "array":
		return true
	}
	return false
}

// checkRegex reports V8's RegExp compile error for pattern with the u flag.
func checkRegex(pattern string, msgs *[]string) {
	if _, err := jsregex.Compile(pattern, jsregex.Flags{Unicode: true}); err != nil {
		*msgs = append(*msgs, err.Error())
	}
}

// noteAnchor records a subschema for a named anchor, keeping the first one
// Ajv would find.
func (v *validator) noteAnchor(name string, schema *jsval.Obj) {
	if v.anchors == nil {
		v.anchors = map[string]jsval.Value{}
	}
	if _, exists := v.anchors[name]; !exists {
		v.anchors[name] = schema
	}
}

// checkDepArray applies one property's dependency list: an error per missing
// dependency, listing every dependency in the message, as Ajv does.
func (v *validator) checkDepArray(data *jsval.Obj, prop string, deps *jsval.Arr, instancePath, schemaPath, keyword string) {
	names := make([]string, 0, deps.Len())
	for i := 0; i < deps.Len(); i++ {
		s, _ := deps.Get(i).(string)
		names = append(names, s)
	}
	joined := strings.Join(names, ", ")
	for _, dep := range names {
		if _, present := data.Get(dep); !present {
			params := jsval.NewObj()
			params.Set("property", prop)
			params.Set("missingProperty", dep)
			params.Set("depsCount", float64(len(names)))
			params.Set("deps", joined)
			message := "must have property " + joined + " when property " + prop + " is present"
			if len(names) > 1 {
				message = "must have properties " + joined + " when property " + prop + " is present"
			}
			v.fail(instancePath, schemaPath, keyword, message, params)
		}
	}
}
