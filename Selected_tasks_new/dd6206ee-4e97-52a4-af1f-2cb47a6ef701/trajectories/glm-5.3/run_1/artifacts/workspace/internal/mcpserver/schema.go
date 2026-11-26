package mcpserver

import (
	"fmt"
	"regexp"
	"strconv"

	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// schema is a minimal replica of the zod schemas the servers define, matching
// zod v3's accept/reject behaviour and its error messages.
type schema interface {
	// parse validates v and returns the value zod would hand to the tool:
	// unknown object keys are stripped and defaults are applied.
	parse(v jsval.Value, path []PathSeg) (jsval.Value, []*zodIssue)
	// optional reports whether undefined (a missing key) is accepted.
	optional() bool
	// toJSON returns the draft-07 JSON Schema zod-to-json-schema would emit.
	toJSON() *jsval.Obj
}

// PathSeg is one segment of an issue path: a key or an array index.
type PathSeg struct {
	Name string
	Num  bool // array index, rendered as [n] by the SDK
}

// Key makes a key path segment.
func Key(name string) PathSeg { return PathSeg{Name: name} }

// Index makes an array-index path segment.
func Index(i int) PathSeg { return PathSeg{Name: strconv.Itoa(i), Num: true} }

// zodIssue is one zod validation problem, rendered with zod v3's wording.
// hard marks the failures that make a schema's parse INVALID rather than
// merely DIRTY, which decides what a union reports: the first option that
// fails only soft checks has its issues surfaced directly, while a hard
// failure makes the option unusable.
type zodIssue struct {
	message string
	path    []PathSeg
	hard    bool
}

// errString is the zod v3 message for a type mismatch.
func errString(want, got string) string {
	if got == "undefined" {
		return "Required"
	}
	return "Expected " + want + ", received " + got
}

// gotName describes a JSON value the way zod's ReceivedType does.
func gotName(v jsval.Value) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		if x == float64(int64(x)) {
			return "number"
		}
		return "number"
	case string:
		return "string"
	case *jsval.Obj:
		return "object"
	case *jsval.Arr:
		return "array"
	}
	return "unknown"
}

func dotPath(path []PathSeg) string {
	var sb strings.Builder
	for i, p := range path {
		if i == 0 {
			sb.WriteString(p.Name)
			continue
		}
		if p.Num {
			sb.WriteByte('[')
			sb.WriteString(p.Name)
			sb.WriteByte(']')
		} else {
			sb.WriteByte('.')
			sb.WriteString(p.Name)
		}
	}
	return sb.String()
}

// issuesMessage renders issues the way the SDK's getParseErrorMessage does:
// "<message> at <path>" per issue, joined by newlines, without " at" for a
// root-level issue.
func issuesMessage(issues []*zodIssue) string {
	parts := make([]string, 0, len(issues))
	for _, i := range issues {
		if len(i.path) == 0 {
			parts = append(parts, i.message)
		} else {
			parts = append(parts, i.message+" at "+dotPath(i.path))
		}
	}
	return strings.Join(parts, "\n")
}

// zString is z.string() with optional min/max/regex checks.
type zString struct {
	min      *int
	max      *int
	regex    *regexp.Regexp
	regexMsg string
	desc     string
	isOpt    bool
}

func (z *zString) optional() bool { return z.isOpt }

func (z *zString) parse(v jsval.Value, path []PathSeg) (jsval.Value, []*zodIssue) {
	if v == nil {
		return nil, []*zodIssue{{message: errString("string", gotName(v)), path: path, hard: true}}
	}
	s, ok := v.(string)
	if !ok {
		return nil, []*zodIssue{{message: errString("string", gotName(v)), path: path, hard: true}}
	}
	n := jsval.U16Len(s)
	if z.min != nil && n < *z.min {
		return nil, []*zodIssue{{message: fmt.Sprintf("String must contain at least %d character(s)", *z.min), path: path}}
	}
	if z.max != nil && n > *z.max {
		return nil, []*zodIssue{{message: fmt.Sprintf("String must contain at most %d character(s)", *z.max), path: path}}
	}
	if z.regex != nil && !z.regex.MatchString(s) {
		msg := z.regexMsg
		if msg == "" {
			msg = "Invalid"
		}
		return nil, []*zodIssue{{message: msg, path: path}}
	}
	return s, nil
}

func (z *zString) toJSON() *jsval.Obj {
	o := jsval.NewObj()
	o.Set("type", "string")
	if z.min != nil {
		o.Set("minLength", float64(*z.min))
	}
	if z.max != nil {
		o.Set("maxLength", float64(*z.max))
	}
	if z.desc != "" {
		o.Set("description", z.desc)
	}
	return o
}

// zNumber is z.number() with optional int/min/max checks.
type zNumber struct {
	intOnly bool
	min     *float64
	max     *float64
	desc    string
	isOpt   bool
}

func (z *zNumber) optional() bool { return z.isOpt }

func (z *zNumber) parse(v jsval.Value, path []PathSeg) (jsval.Value, []*zodIssue) {
	if v == nil {
		return nil, []*zodIssue{{message: errString("number", gotName(v)), path: path, hard: true}}
	}
	f, ok := v.(float64)
	if !ok {
		return nil, []*zodIssue{{message: errString("number", gotName(v)), path: path, hard: true}}
	}
	if z.intOnly && f != float64(int64(f)) {
		return nil, []*zodIssue{{message: "Expected integer, received float", path: path}}
	}
	if z.min != nil && f < *z.min {
		return nil, []*zodIssue{{message: fmt.Sprintf("Number must be greater than or equal to %s", num(*z.min)), path: path}}
	}
	if z.max != nil && f > *z.max {
		return nil, []*zodIssue{{message: fmt.Sprintf("Number must be less than or equal to %s", num(*z.max)), path: path}}
	}
	return f, nil
}

func (z *zNumber) toJSON() *jsval.Obj {
	o := jsval.NewObj()
	o.Set("type", "number")
	if z.intOnly {
		o.Set("type", "integer")
	}
	if z.min != nil {
		o.Set("minimum", *z.min)
	}
	if z.max != nil {
		o.Set("maximum", *z.max)
	}
	if z.desc != "" {
		o.Set("description", z.desc)
	}
	return o
}

func num(f float64) string {
	if f == float64(int64(f)) {
		return fmt.Sprintf("%d", int64(f))
	}
	return jsval.MustStringify(f, 0)
}

// zBoolean is z.boolean().
type zBoolean struct {
	desc  string
	isOpt bool
}

func (z *zBoolean) optional() bool { return z.isOpt }

func (z *zBoolean) parse(v jsval.Value, path []PathSeg) (jsval.Value, []*zodIssue) {
	if v == nil {
		return nil, []*zodIssue{{message: errString("boolean", gotName(v)), path: path, hard: true}}
	}
	b, ok := v.(bool)
	if !ok {
		return nil, []*zodIssue{{message: errString("boolean", gotName(v)), path: path, hard: true}}
	}
	return b, nil
}

func (z *zBoolean) toJSON() *jsval.Obj {
	o := jsval.NewObj()
	o.Set("type", "boolean")
	if z.desc != "" {
		o.Set("description", z.desc)
	}
	return o
}

// zEnum is z.enum([...]).
type zEnum struct {
	values []string
	desc   string
	isOpt  bool
}

func (z *zEnum) optional() bool { return z.isOpt }

func (z *zEnum) parse(v jsval.Value, path []PathSeg) (jsval.Value, []*zodIssue) {
	if v == nil {
		return nil, []*zodIssue{{message: "Required", path: path, hard: true}}
	}
	quoted := make([]string, len(z.values))
	for i, e := range z.values {
		quoted[i] = "'" + e + "'"
	}
	expected := strings.Join(quoted, " | ")
	s, ok := v.(string)
	if !ok {
		return nil, []*zodIssue{{message: fmt.Sprintf("Expected %s, received %s", expected, gotName(v)), path: path, hard: true}}
	}
	for _, e := range z.values {
		if s == e {
			return s, nil
		}
	}
	return nil, []*zodIssue{{message: fmt.Sprintf("Invalid enum value. Expected %s, received '%s'", expected, s), path: path, hard: true}}
}

func (z *zEnum) toJSON() *jsval.Obj {
	o := jsval.NewObj()
	o.Set("type", "string")
	vals := &jsval.Arr{}
	for _, e := range z.values {
		vals.Append(e)
	}
	o.Set("enum", vals)
	if z.desc != "" {
		o.Set("description", z.desc)
	}
	return o
}

// zLiteral is z.literal(x).
type zLiteral struct {
	value string
	isOpt bool
}

func (z *zLiteral) optional() bool { return z.isOpt }

func (z *zLiteral) parse(v jsval.Value, path []PathSeg) (jsval.Value, []*zodIssue) {
	if v == nil {
		return nil, []*zodIssue{{message: "Required", path: path, hard: true}}
	}
	s, ok := v.(string)
	if !ok || s != z.value {
		return nil, []*zodIssue{{message: fmt.Sprintf("Invalid literal value, expected %q", z.value), path: path, hard: true}}
	}
	return s, nil
}

func (z *zLiteral) toJSON() *jsval.Obj {
	o := jsval.NewObj()
	o.Set("type", "string")
	o.Set("enum", jsval.NewArr(z.value))
	return o
}

// zUnknown is z.unknown(): every value is accepted, including undefined.
type zUnknown struct {
	desc string
}

func (z *zUnknown) optional() bool { return true }

func (z *zUnknown) parse(v jsval.Value, _ []PathSeg) (jsval.Value, []*zodIssue) {
	return v, nil
}

func (z *zUnknown) toJSON() *jsval.Obj {
	o := jsval.NewObj()
	if z.desc != "" {
		o.Set("description", z.desc)
	}
	return o
}

// zArray is z.array(item) with optional min/max lengths.
type zArray struct {
	item  schema
	min   *int
	max   *int
	desc  string
	isOpt bool
}

func (z *zArray) optional() bool { return z.isOpt }

func (z *zArray) parse(v jsval.Value, path []PathSeg) (jsval.Value, []*zodIssue) {
	if v == nil {
		return nil, []*zodIssue{{message: "Required", path: path, hard: true}}
	}
	a, ok := v.(*jsval.Arr)
	if !ok {
		return nil, []*zodIssue{{message: errString("array", gotName(v)), path: path, hard: true}}
	}
	var issues []*zodIssue
	out := &jsval.Arr{}
	for i, item := range a.Items {
		pv, is := z.item.parse(item, append(path, Index(i)))
		if len(is) > 0 {
			issues = append(issues, is...)
			continue
		}
		out.Append(pv)
	}
	if z.min != nil && len(a.Items) < *z.min {
		issues = append(issues, &zodIssue{message: fmt.Sprintf("Array must contain at least %d element(s)", *z.min), path: path})
	}
	if z.max != nil && len(a.Items) > *z.max {
		issues = append(issues, &zodIssue{message: fmt.Sprintf("Array must contain at most %d element(s)", *z.max), path: path})
	}
	if len(issues) > 0 {
		return nil, issues
	}
	return out, nil
}

func (z *zArray) toJSON() *jsval.Obj {
	o := jsval.NewObj()
	o.Set("type", "array")
	if z.item != nil {
		o.Set("items", z.item.toJSON())
	}
	if z.min != nil {
		o.Set("minItems", float64(*z.min))
	}
	if z.max != nil {
		o.Set("maxItems", float64(*z.max))
	}
	if z.desc != "" {
		o.Set("description", z.desc)
	}
	return o
}

// zRecord is z.record(key, value): a JSON object; zod v3 also accepts arrays
// (they are objects in JavaScript) but the SDK never receives one it accepts,
// and the servers' schemas use it for maps, so only objects pass here.
type zRecord struct {
	key   *zString
	value schema
	desc  string
	isOpt bool
}

func (z *zRecord) optional() bool { return z.isOpt }

func (z *zRecord) parse(v jsval.Value, path []PathSeg) (jsval.Value, []*zodIssue) {
	if v == nil {
		return nil, []*zodIssue{{message: errString("object", gotName(v)), path: path, hard: true}}
	}
	o, ok := v.(*jsval.Obj)
	if !ok {
		return nil, []*zodIssue{{message: errString("object", gotName(v)), path: path, hard: true}}
	}
	var issues []*zodIssue
	out := jsval.NewObj()
	for _, e := range o.Entries() {
		kv, is := z.key.parse(e.Key, append(path, Key(e.Key)))
		if len(is) > 0 {
			issues = append(issues, is...)
			continue
		}
		vv, is := z.value.parse(e.Val, append(path, Key(e.Key)))
		if len(is) > 0 {
			issues = append(issues, is...)
			continue
		}
		out.Set(kv.(string), vv)
	}
	if len(issues) > 0 {
		return nil, issues
	}
	return out, nil
}

func (z *zRecord) toJSON() *jsval.Obj {
	o := jsval.NewObj()
	o.Set("type", "object")
	o.Set("additionalProperties", jsval.NewObj())
	if z.key != nil && z.key.max != nil {
		pn := jsval.NewObj()
		pn.Set("maxLength", float64(*z.key.max))
		o.Set("propertyNames", pn)
	}
	if z.desc != "" {
		o.Set("description", z.desc)
	}
	return o
}

// zUnion is z.union([...]): the first matching option wins; every option is
// tried and all errors are reported when none matches.
type zUnion struct {
	options []schema
	desc    string
	isOpt   bool
}

func (z *zUnion) optional() bool { return z.isOpt }

func (z *zUnion) parse(v jsval.Value, path []PathSeg) (jsval.Value, []*zodIssue) {
	// zod v3 parses every option and keeps the first valid one; if none is
	// valid, the first option that failed only soft checks is DIRTY, and its
	// issues become the union's; only when every option failed a hard check
	// does zod report "Invalid input".
	var dirty []*zodIssue
	for _, opt := range z.options {
		pv, issues := opt.parse(v, path)
		if len(issues) == 0 {
			return pv, nil
		}
		if dirty == nil && !hardFailure(issues) {
			dirty = issues
		}
	}
	if dirty != nil {
		return nil, dirty
	}
	return nil, []*zodIssue{{message: "Invalid input", path: path, hard: true}}
}

// hardFailure reports whether any issue in the list marks a failed type check.
func hardFailure(issues []*zodIssue) bool {
	for _, i := range issues {
		if i.hard {
			return true
		}
	}
	return false
}

func (z *zUnion) toJSON() *jsval.Obj {
	o := jsval.NewObj()
	anyOf := &jsval.Arr{}
	for _, opt := range z.options {
		anyOf.Append(opt.toJSON())
	}
	o.Set("anyOf", anyOf)
	if z.desc != "" {
		o.Set("description", z.desc)
	}
	return o
}

// zObj is z.object({...}): missing optional keys are fine, unknown keys are
// stripped, and the parsed value keeps the schema's key order.
type zObj struct {
	fields []objField
	desc   string
	isOpt  bool
}

type objField struct {
	name   string
	schema schema
}

func (z *zObj) optional() bool { return z.isOpt }

func (z *zObj) parse(v jsval.Value, path []PathSeg) (jsval.Value, []*zodIssue) {
	if v == nil {
		return nil, []*zodIssue{{message: errString("object", gotName(v)), path: path, hard: true}}
	}
	o, ok := v.(*jsval.Obj)
	if !ok {
		return nil, []*zodIssue{{message: errString("object", gotName(v)), path: path, hard: true}}
	}
	var issues []*zodIssue
	out := jsval.NewObj()
	for _, f := range z.fields {
		raw, present := o.Get(f.name)
		if !present {
			if f.schema.optional() {
				continue
			}
			issues = append(issues, &zodIssue{message: "Required", path: append(path, Key(f.name)), hard: true})
			continue
		}
		pv, is := f.schema.parse(raw, append(path, Key(f.name)))
		if len(is) > 0 {
			issues = append(issues, is...)
			continue
		}
		out.Set(f.name, pv)
	}
	if len(issues) > 0 {
		return nil, issues
	}
	return out, nil
}

func (z *zObj) toJSON() *jsval.Obj {
	o := jsval.NewObj()
	o.Set("type", "object")
	props := jsval.NewObj()
	var required []string
	for _, f := range z.fields {
		props.Set(f.name, f.schema.toJSON())
		if !f.schema.optional() {
			required = append(required, f.name)
		}
	}
	o.Set("properties", props)
	if len(required) > 0 {
		req := &jsval.Arr{}
		for _, r := range required {
			req.Append(r)
		}
		o.Set("required", req)
	}
	o.Set("additionalProperties", false)
	if z.desc != "" {
		o.Set("description", z.desc)
	}
	return o
}

// ---- builder API mirroring zod v3 ------------------------------------------

type Z struct{ schema schema }

// Field is one name/schema pair of an object schema, in source order.
type Field struct {
	Name   string
	Schema *Z
}

func String() *Z               { return &Z{&zString{}} }
func Number() *Z               { return &Z{&zNumber{}} }
func Boolean() *Z              { return &Z{&zBoolean{}} }
func Enum(values ...string) *Z { return &Z{&zEnum{values: values}} }
func Literal(v string) *Z      { return &Z{&zLiteral{value: v}} }
func Unknown() *Z              { return &Z{&zUnknown{}} }
func Array(item *Z) *Z         { return &Z{&zArray{item: item.schema}} }
func Record(key, value *Z) *Z  { return &Z{&zRecord{key: key.schema.(*zString), value: value.schema}} }
func Union(options ...*Z) *Z {
	s := make([]schema, len(options))
	for i, o := range options {
		s[i] = o.schema
	}
	return &Z{&zUnion{options: s}}
}
func Object(fields ...Field) *Z {
	obj := &zObj{}
	for _, f := range fields {
		obj.fields = append(obj.fields, objField{name: f.Name, schema: f.Schema.schema})
	}
	return &Z{obj}
}

func (z *Z) Min(n int) *Z {
	switch s := z.schema.(type) {
	case *zString:
		v := n
		s.min = &v
	case *zNumber:
		v := float64(n)
		s.min = &v
	case *zArray:
		v := n
		s.min = &v
	}
	return z
}

// MinF is Min for a fractional bound (z.number().min(0.01)).
func (z *Z) MinF(f float64) *Z {
	if s, ok := z.schema.(*zNumber); ok {
		s.min = &f
	}
	return z
}

// MaxF is Max for a fractional bound.
func (z *Z) MaxF(f float64) *Z {
	if s, ok := z.schema.(*zNumber); ok {
		s.max = &f
	}
	return z
}

func (z *Z) Max(n int) *Z {
	switch s := z.schema.(type) {
	case *zString:
		v := n
		s.max = &v
	case *zNumber:
		v := float64(n)
		s.max = &v
	case *zArray:
		v := n
		s.max = &v
	}
	return z
}

func (z *Z) Int() *Z {
	if s, ok := z.schema.(*zNumber); ok {
		s.intOnly = true
	}
	return z
}

func (z *Z) Regex(re *regexp.Regexp, msg string) *Z {
	if s, ok := z.schema.(*zString); ok {
		s.regex = re
		s.regexMsg = msg
	}
	return z
}

func (z *Z) Describe(d string) *Z {
	switch s := z.schema.(type) {
	case *zString:
		s.desc = d
	case *zNumber:
		s.desc = d
	case *zBoolean:
		s.desc = d
	case *zEnum:
		s.desc = d
	case *zUnknown:
		s.desc = d
	case *zArray:
		s.desc = d
	case *zRecord:
		s.desc = d
	case *zUnion:
		s.desc = d
	case *zObj:
		s.desc = d
	}
	return z
}

func (z *Z) Optional() *Z {
	switch s := z.schema.(type) {
	case *zString:
		s.isOpt = true
	case *zNumber:
		s.isOpt = true
	case *zBoolean:
		s.isOpt = true
	case *zEnum:
		s.isOpt = true
	case *zLiteral:
		s.isOpt = true
	case *zArray:
		s.isOpt = true
	case *zRecord:
		s.isOpt = true
	case *zUnion:
		s.isOpt = true
	case *zObj:
		s.isOpt = true
	}
	return z
}

// parseValue validates args against the schema and returns zod's parsed value
// with all issues, or nil when the arguments are accepted.
func (z *Z) parseValue(v jsval.Value) (jsval.Value, []*zodIssue) {
	return z.schema.parse(v, nil)
}

// jsonSchema returns the draft-07 schema zod-to-json-schema emits for this
// schema, exactly as tools/list shows it.
func (z *Z) jsonSchema() *jsval.Obj {
	return z.schema.toJSON()
}
