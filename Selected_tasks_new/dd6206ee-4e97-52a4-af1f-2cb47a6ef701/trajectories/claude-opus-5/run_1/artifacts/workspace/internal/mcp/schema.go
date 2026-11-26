package mcp

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf16"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

type paramKind int

const (
	kindString paramKind = iota
	kindNumber
	kindBool
	kindEnum
	kindArray
	kindObject
	kindRecord
	kindAny
	kindUnion
)

// Param describes one tool argument and how to validate it.
type Param struct {
	Name string

	kind     paramKind
	optional bool
	desc     string

	minLen     *int
	maxLen     *int
	pattern    *regexp.Regexp
	patternMsg string

	integer bool
	min     *float64
	max     *float64

	enum []string

	items    *Param
	minItems *int
	maxItems *int

	fields      []*Param
	valueSchema *Param
	keyMaxLen   *int

	variants []*Param
}

// Str describes a required string argument.
func Str(name string) *Param { return &Param{Name: name, kind: kindString} }

// Num describes a required number argument.
func Num(name string) *Param { return &Param{Name: name, kind: kindNumber} }

// Int describes a required integer argument.
func Int(name string) *Param { return &Param{Name: name, kind: kindNumber, integer: true} }

// Bool describes a required boolean argument.
func Bool(name string) *Param { return &Param{Name: name, kind: kindBool} }

// Enum describes a required argument limited to the given strings.
func Enum(name string, values ...string) *Param {
	return &Param{Name: name, kind: kindEnum, enum: values}
}

// Array describes a required array argument whose elements match items.
func Array(name string, items *Param) *Param {
	return &Param{Name: name, kind: kindArray, items: items}
}

// Object describes a required object argument with the given fields.
func Object(name string, fields ...*Param) *Param {
	return &Param{Name: name, kind: kindObject, fields: fields}
}

// Record describes a required object argument with free keys of at most keyMaxLen characters
// and values matching value (nil accepts anything).
func Record(name string, keyMaxLen int, value *Param) *Param {
	return &Param{Name: name, kind: kindRecord, keyMaxLen: &keyMaxLen, valueSchema: value}
}

// Any describes an argument that accepts any JSON value, and may therefore be absent.
func Any(name string) *Param { return &Param{Name: name, kind: kindAny, optional: true} }

// Union describes a required argument that must match one of the variants.
func Union(name string, variants ...*Param) *Param {
	return &Param{Name: name, kind: kindUnion, variants: variants}
}

// Optional marks the argument as not required.
func (p *Param) Optional() *Param { p.optional = true; return p }

// Desc attaches a description for tools/list.
func (p *Param) Desc(text string) *Param { p.desc = text; return p }

// Len bounds a string's length.
func (p *Param) Len(min, max int) *Param { p.minLen = &min; p.maxLen = &max; return p }

// MinLen sets the smallest accepted string length.
func (p *Param) MinLen(min int) *Param { p.minLen = &min; return p }

// MaxLen sets the largest accepted string length.
func (p *Param) MaxLen(max int) *Param { p.maxLen = &max; return p }

// Pattern requires a string to match re, reporting message when it does not.
func (p *Param) Pattern(re *regexp.Regexp, message string) *Param {
	p.pattern = re
	p.patternMsg = message
	return p
}

// Range bounds a number inclusively.
func (p *Param) Range(min, max float64) *Param { p.min = &min; p.max = &max; return p }

// Min sets the smallest accepted number.
func (p *Param) Min(min float64) *Param { p.min = &min; return p }

// Items bounds the length of an array.
func (p *Param) Items(min, max int) *Param { p.minItems = &min; p.maxItems = &max; return p }

// MaxItems sets the largest accepted array length.
func (p *Param) MaxItems(max int) *Param { p.maxItems = &max; return p }

// Args holds the validated arguments of one tool call.
type Args struct {
	values map[string]jsval.Value
}

// Has reports whether the caller supplied the argument.
func (a Args) Has(name string) bool {
	_, ok := a.values[name]
	return ok
}

// Value returns the raw validated value, or undefined when absent.
func (a Args) Value(name string) jsval.Value {
	v, ok := a.values[name]
	if !ok {
		return jsval.Undef()
	}
	return v
}

// Str returns a string argument, or "" when absent.
func (a Args) Str(name string) string { return a.Value(name).Str() }

// StrOr returns a string argument, or def when absent.
func (a Args) StrOr(name, def string) string {
	if !a.Has(name) {
		return def
	}
	return a.Value(name).Str()
}

// Float returns a number argument, or def when absent.
func (a Args) Float(name string, def float64) float64 {
	if !a.Has(name) {
		return def
	}
	return a.Value(name).Num()
}

// Int returns an integer argument, or def when absent.
func (a Args) Int(name string, def int) int {
	if !a.Has(name) {
		return def
	}
	return int(a.Value(name).Num())
}

// BoolOr returns a boolean argument, or def when absent.
func (a Args) BoolOr(name string, def bool) bool {
	if !a.Has(name) {
		return def
	}
	return a.Value(name).Bool()
}

// StrList returns an array-of-strings argument, or nil when absent.
func (a Args) StrList(name string) []string {
	if !a.Has(name) {
		return nil
	}
	items := a.Value(name).Items()
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Str())
	}
	return out
}

// Validate checks args against params and returns the accepted values.
func Validate(params []*Param, args jsval.Value) (Args, error) {
	out := Args{values: map[string]jsval.Value{}}
	for _, p := range params {
		v := args.Get(p.Name)
		if v.IsUndefined() {
			if p.optional {
				continue
			}
			return out, fmt.Errorf("Required at %s", p.Name)
		}
		checked, err := p.check(v, p.Name)
		if err != nil {
			return out, err
		}
		out.values[p.Name] = checked
	}
	return out, nil
}

func jsLen(s string) int {
	return len(utf16.Encode([]rune(s)))
}

func (p *Param) check(v jsval.Value, path string) (jsval.Value, error) {
	switch p.kind {
	case kindAny:
		return v, nil
	case kindString:
		if !v.IsString() {
			return v, fmt.Errorf("Expected string, received %s at %s", kindName(v), path)
		}
		n := jsLen(v.Str())
		if p.minLen != nil && n < *p.minLen {
			return v, fmt.Errorf("String must contain at least %d character(s) at %s", *p.minLen, path)
		}
		if p.maxLen != nil && n > *p.maxLen {
			return v, fmt.Errorf("String must contain at most %d character(s) at %s", *p.maxLen, path)
		}
		if p.pattern != nil && !p.pattern.MatchString(v.Str()) {
			if p.patternMsg != "" {
				return v, fmt.Errorf("%s at %s", p.patternMsg, path)
			}
			return v, fmt.Errorf("Invalid at %s", path)
		}
		return v, nil
	case kindNumber:
		if !v.IsNumber() {
			return v, fmt.Errorf("Expected number, received %s at %s", kindName(v), path)
		}
		f := v.Num()
		if p.integer && f != float64(int64(f)) {
			return v, fmt.Errorf("Expected integer, received float at %s", path)
		}
		if p.min != nil && f < *p.min {
			return v, fmt.Errorf("Number must be greater than or equal to %s at %s", jsval.NumberString(*p.min), path)
		}
		if p.max != nil && f > *p.max {
			return v, fmt.Errorf("Number must be less than or equal to %s at %s", jsval.NumberString(*p.max), path)
		}
		return v, nil
	case kindBool:
		if !v.IsBool() {
			return v, fmt.Errorf("Expected boolean, received %s at %s", kindName(v), path)
		}
		return v, nil
	case kindEnum:
		if !v.IsString() {
			return v, fmt.Errorf("Expected string, received %s at %s", kindName(v), path)
		}
		for _, allowed := range p.enum {
			if allowed == v.Str() {
				return v, nil
			}
		}
		return v, fmt.Errorf("Invalid enum value. Expected %s, received '%s' at %s",
			strings.Join(quoteAll(p.enum), " | "), v.Str(), path)
	case kindArray:
		if !v.IsArray() {
			return v, fmt.Errorf("Expected array, received %s at %s", kindName(v), path)
		}
		items := v.Items()
		if p.minItems != nil && len(items) < *p.minItems {
			return v, fmt.Errorf("Array must contain at least %d element(s) at %s", *p.minItems, path)
		}
		if p.maxItems != nil && len(items) > *p.maxItems {
			return v, fmt.Errorf("Array must contain at most %d element(s) at %s", *p.maxItems, path)
		}
		out := make([]jsval.Value, 0, len(items))
		for i, item := range items {
			checked, err := p.items.check(item, fmt.Sprintf("%s.%d", path, i))
			if err != nil {
				return v, err
			}
			out = append(out, checked)
		}
		return jsval.A(out...), nil
	case kindObject:
		if !v.IsObject() {
			return v, fmt.Errorf("Expected object, received %s at %s", kindName(v), path)
		}
		o := jsval.NewObj()
		for _, field := range p.fields {
			fv := v.Get(field.Name)
			if fv.IsUndefined() {
				if field.optional {
					continue
				}
				return v, fmt.Errorf("Required at %s.%s", path, field.Name)
			}
			checked, err := field.check(fv, path+"."+field.Name)
			if err != nil {
				return v, err
			}
			o.Set(field.Name, checked)
		}
		return o.Value(), nil
	case kindRecord:
		if !v.IsObject() || v.IsArray() {
			return v, fmt.Errorf("Expected object, received %s at %s", kindName(v), path)
		}
		o := jsval.NewObj()
		for _, key := range v.Keys() {
			if p.keyMaxLen != nil && jsLen(key) > *p.keyMaxLen {
				return v, fmt.Errorf("String must contain at most %d character(s) at %s.%s", *p.keyMaxLen, path, key)
			}
			value := v.Get(key)
			if p.valueSchema != nil {
				checked, err := p.valueSchema.check(value, path+"."+key)
				if err != nil {
					return v, err
				}
				value = checked
			}
			o.Set(key, value)
		}
		return o.Value(), nil
	case kindUnion:
		for _, variant := range p.variants {
			if checked, err := variant.check(v, path); err == nil {
				return checked, nil
			}
		}
		return v, fmt.Errorf("Invalid input at %s", path)
	}
	return v, nil
}

func quoteAll(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		out = append(out, "'"+v+"'")
	}
	return out
}

func kindName(v jsval.Value) string {
	switch v.Kind() {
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

// inputSchema renders the JSON Schema a client sees for a tool's arguments.
func inputSchema(params []*Param) jsval.Value {
	properties := jsval.NewObj()
	required := []jsval.Value{}
	for _, p := range params {
		properties.Set(p.Name, p.schema())
		if !p.optional {
			required = append(required, jsval.S(p.Name))
		}
	}
	return jsval.O(
		jsval.P("type", jsval.S("object")),
		jsval.P("properties", properties.Value()),
		jsval.P("required", jsval.A(required...)),
		jsval.P("additionalProperties", jsval.B(false)),
		jsval.P("$schema", jsval.S("http://json-schema.org/draft-07/schema#")),
	)
}

func (p *Param) schema() jsval.Value {
	o := jsval.NewObj()
	switch p.kind {
	case kindString:
		o.Set("type", jsval.S("string"))
		if p.minLen != nil {
			o.Set("minLength", jsval.I(*p.minLen))
		}
		if p.maxLen != nil {
			o.Set("maxLength", jsval.I(*p.maxLen))
		}
		if p.pattern != nil {
			o.Set("pattern", jsval.S(p.pattern.String()))
		}
	case kindNumber:
		if p.integer {
			o.Set("type", jsval.S("integer"))
		} else {
			o.Set("type", jsval.S("number"))
		}
		if p.min != nil {
			o.Set("minimum", jsval.N(*p.min))
		}
		if p.max != nil {
			o.Set("maximum", jsval.N(*p.max))
		}
	case kindBool:
		o.Set("type", jsval.S("boolean"))
	case kindEnum:
		o.Set("type", jsval.S("string"))
		o.Set("enum", jsval.Strings(p.enum))
	case kindArray:
		o.Set("type", jsval.S("array"))
		o.Set("items", p.items.schema())
		if p.minItems != nil {
			o.Set("minItems", jsval.I(*p.minItems))
		}
		if p.maxItems != nil {
			o.Set("maxItems", jsval.I(*p.maxItems))
		}
	case kindObject:
		o.Set("type", jsval.S("object"))
		properties := jsval.NewObj()
		required := []jsval.Value{}
		for _, field := range p.fields {
			properties.Set(field.Name, field.schema())
			if !field.optional {
				required = append(required, jsval.S(field.Name))
			}
		}
		o.Set("properties", properties.Value())
		o.Set("required", jsval.A(required...))
		o.Set("additionalProperties", jsval.B(false))
	case kindRecord:
		o.Set("type", jsval.S("object"))
		if p.valueSchema != nil {
			o.Set("additionalProperties", p.valueSchema.schema())
		}
	case kindUnion:
		variants := make([]jsval.Value, 0, len(p.variants))
		for _, variant := range p.variants {
			variants = append(variants, variant.schema())
		}
		o.Set("anyOf", jsval.A(variants...))
	}
	if p.desc != "" {
		o.Set("description", jsval.S(p.desc))
	}
	return o.Value()
}
