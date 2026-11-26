package jsonschematools

import (
	"fmt"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsonschema"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcp"
)

// ServerName and ServerVersion identify this server to clients.
const (
	ServerName    = "json-schema-tools"
	ServerVersion = "0.1.0"
)

// MaxJSON is the largest document or schema the tools accept.
const MaxJSON = 2 * 1024 * 1024

var pure = mcp.Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false}

// coerce accepts either a JSON value or a JSON string, enforcing the size limit either way.
func coerce(value jsval.Value, label string) (jsval.Value, error) {
	if value.IsString() {
		if len(value.Str()) > MaxJSON {
			return jsval.Undef(), fmt.Errorf("%s exceeds %d characters", label, MaxJSON)
		}
		parsed, err := jsval.Parse(value.Str())
		if err != nil {
			return jsval.Undef(), fmt.Errorf("%s is not valid JSON: %s", label, err)
		}
		return parsed, nil
	}
	if value.IsUndefined() {
		// JSON.stringify(undefined) is undefined, and reading its length throws.
		return jsval.Undef(), fmt.Errorf("Cannot read properties of undefined (reading 'length')")
	}
	if len(value.Stringify(0)) > MaxJSON {
		return jsval.Undef(), fmt.Errorf("%s exceeds %d characters", label, MaxJSON)
	}
	return value, nil
}

func asObject(value jsval.Value, label string) (jsval.Value, error) {
	v, err := coerce(value, label)
	if err != nil {
		return jsval.Undef(), err
	}
	if v.IsBool() {
		if v.Bool() {
			return jsval.O(), nil
		}
		return jsval.O(jsval.P("not", jsval.O())), nil
	}
	if !v.IsObject() {
		return jsval.Undef(), fmt.Errorf("%s must be a JSON object", label)
	}
	return v, nil
}

func schemaParam(name string) *mcp.Param {
	return mcp.Union(name,
		mcp.Record(name, 1<<30, nil),
		mcp.Str(name).Len(1, MaxJSON),
		mcp.Bool(name),
	).Desc("A JSON Schema object, or the same as a JSON string.")
}

// NewServer builds the json-schema-tools MCP server.
func NewServer() *mcp.Server {
	return &mcp.Server{
		Name:    ServerName,
		Version: ServerVersion,
		Instructions: "Works with JSON Schema drafts 07, 2019-09 and 2020-12 using Ajv. validate_json checks a document against a schema and lists every violation with its JSON Pointer path; " +
			"infer_schema builds a 2020-12 schema from one or more sample documents (types, required keys, nested objects, array items, common string formats); " +
			"diff_schemas compares two schemas and classifies each change as breaking, compatible or review from the point of view of documents valid under the old schema. " +
			"Schemas and documents may be passed as JSON values or JSON strings. Remote $ref targets are not fetched.",
		Tools: []*mcp.Tool{
			{
				Name:  "validate_json",
				Title: "Validate JSON against a schema",
				Description: "Validate a JSON document against a JSON Schema. The draft is read from $schema (draft-07 when absent) unless draft is given. Formats such as email, uri, date-time and uuid " +
					"are checked. Returns valid, the draft used, the total error count and up to 200 errors with instance path (JSON Pointer), schema path, keyword, message and params. " +
					"Unknown keywords are ignored (Ajv strict mode is off). Draft-04 and draft-06 schemas are rejected.",
				Params: []*mcp.Param{
					schemaParam("schema"),
					mcp.Any("data").Desc(`The document to validate: any JSON value, or a JSON string (strings are parsed; to validate a literal string, pass it JSON-encoded, for example "\"text\"").`),
					mcp.Enum("draft", Drafts...).Optional().Desc("Force a draft. Default auto."),
				},
				Annotations: pure,
				Handler:     validateTool,
			},
			{
				Name:  "infer_schema",
				Title: "Infer a schema from sample JSON",
				Description: "Build a JSON Schema (draft 2020-12) that describes the given samples: a single document or an array of documents (each sample is one document; wrap one array document as [[...]]). " +
					"Properties present in every sample become required; types seen across samples are unioned; nested objects and array items are inferred recursively; strings that all look like " +
					"a date-time, date, time, email, uuid, uri or ipv4 get a format. With enum_threshold above 0, string properties with few distinct values across at least three samples become enums. " +
					"The result is a starting point to edit, not a complete contract.",
				Params: []*mcp.Param{
					mcp.Union("samples",
						mcp.Array("samples", mcp.Any("")).Items(1, 500),
						mcp.Str("samples").Len(1, MaxJSON),
					).Desc("Array of sample documents, or a JSON string of one document or an array of documents."),
					mcp.Int("enum_threshold").Range(0, 50).Optional().Desc("Default 0 (no enums)."),
					mcp.Bool("detect_formats").Optional().Desc("Default true."),
					mcp.Str("title").MaxLen(200).Optional().Desc("Optional title for the root schema."),
				},
				Annotations: pure,
				Handler:     inferTool,
			},
			{
				Name:  "diff_schemas",
				Title: "Diff two JSON Schemas",
				Description: "Compare two JSON Schemas structurally and list every change with its path, the before and after values, and an impact: breaking (a document valid under the old schema can " +
					"now be rejected: required added, property removed with additionalProperties false, type narrowed, enum value removed, tighter min/max), compatible (every old document stays valid), " +
					"or review (composition keywords, changed patterns or formats). Walks properties, required, additionalProperties, items, enum, numeric and length bounds, pattern, format, $ref and annotations. " +
					"oneOf/anyOf/allOf and conditionals are compared as a whole.",
				Params:      []*mcp.Param{schemaParam("before"), schemaParam("after")},
				Annotations: pure,
				Handler:     diffTool,
			},
		},
	}
}

func validateTool(args mcp.Args) mcp.Result {
	schema, err := asObject(args.Value("schema"), "schema")
	if err != nil {
		return mcp.Fail(err.Error())
	}
	data, err := coerce(args.Value("data"), "data")
	if err != nil {
		return mcp.Fail(err.Error())
	}
	result, err := Validate(schema, data, args.StrOr("draft", "auto"))
	if err != nil {
		return mcp.Fail(err.Error())
	}
	errors := result.Errors
	if len(errors) > MaxErrors {
		errors = errors[:MaxErrors]
	}
	items := make([]jsval.Value, 0, len(errors))
	for _, e := range errors {
		items = append(items, errorValue(e))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("valid", jsval.B(result.Valid)),
		jsval.P("draft", jsval.S(result.Draft)),
		jsval.P("error_count", jsval.I(result.ErrorCount)),
		jsval.P("errors", jsval.A(items...)),
	))
}

func errorValue(e jsonschema.Error) jsval.Value {
	path := e.InstancePath
	if path == "" {
		path = "/"
	}
	label := e.InstancePath
	if label == "" {
		label = "(root)"
	}
	message := label + " " + e.Message
	return jsval.O(
		jsval.P("path", jsval.S(path)),
		jsval.P("schema_path", jsval.S(e.SchemaPath)),
		jsval.P("keyword", jsval.S(e.Keyword)),
		jsval.P("message", jsval.S(trimSpace(message))),
		jsval.P("params", e.Params),
	)
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && isSpace(s[start]) {
		start++
	}
	for end > start && isSpace(s[end-1]) {
		end--
	}
	return s[start:end]
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\v' || b == '\f'
}

func inferTool(args mcp.Args) mcp.Result {
	samples := args.Value("samples")
	list := []jsval.Value{}
	if samples.IsString() {
		parsed, err := coerce(samples, "samples")
		if err != nil {
			return mcp.Fail(err.Error())
		}
		if parsed.IsArray() {
			list = parsed.Items()
		} else {
			list = []jsval.Value{parsed}
		}
	} else {
		if _, err := coerce(samples, "samples"); err != nil {
			return mcp.Fail(err.Error())
		}
		list = samples.Items()
	}
	options := InferOptions{
		EnumThreshold: args.Int("enum_threshold", 0),
		DetectFormats: args.BoolOr("detect_formats", true),
	}
	schema, err := InferSchema(list, options, 0)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	out := jsval.NewObj()
	out.Set("$schema", jsval.S("https://json-schema.org/draft/2020-12/schema"))
	if args.Has("title") && args.Str("title") != "" {
		out.Set("title", jsval.S(args.Str("title")))
	}
	for _, key := range schema.Keys() {
		out.Set(key, schema.Get(key))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("samples", jsval.I(len(list))),
		jsval.P("schema", out.Value()),
	))
}

func diffTool(args mcp.Args) mcp.Result {
	before, err := asObject(args.Value("before"), "before")
	if err != nil {
		return mcp.Fail(err.Error())
	}
	after, err := asObject(args.Value("after"), "after")
	if err != nil {
		return mcp.Fail(err.Error())
	}
	changes := DiffSchemas(before, after, "", nil, 0)
	counts := map[string]int{"breaking": 0, "compatible": 0, "review": 0}
	details := make([]jsval.Value, 0, len(changes))
	for _, c := range changes {
		counts[c.Impact]++
		details = append(details, jsval.O(
			jsval.P("path", jsval.S(c.Path)),
			jsval.P("change", jsval.S(c.Change)),
			jsval.P("impact", jsval.S(c.Impact)),
			jsval.P("before", c.Before),
			jsval.P("after", c.After),
			jsval.P("reason", jsval.S(c.Reason)),
		))
	}
	verdict := "identical"
	switch {
	case counts["breaking"] > 0:
		verdict = "breaking"
	case counts["review"] > 0:
		verdict = "review"
	case len(changes) > 0:
		verdict = "compatible"
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("changes", jsval.I(len(changes))),
		jsval.P("breaking", jsval.I(counts["breaking"])),
		jsval.P("compatible", jsval.I(counts["compatible"])),
		jsval.P("review", jsval.I(counts["review"])),
		jsval.P("verdict", jsval.S(verdict)),
		jsval.P("details", jsval.A(details...)),
	))
}
