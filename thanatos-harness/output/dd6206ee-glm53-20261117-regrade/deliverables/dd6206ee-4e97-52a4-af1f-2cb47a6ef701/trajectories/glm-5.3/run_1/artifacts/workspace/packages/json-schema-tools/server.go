package jsonschematools

import (
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcpserver"
)

// ServerName and ServerVersion are the identity the server reports.
const (
	ServerName    = "json-schema-tools"
	ServerVersion = "0.1.0"
)

const maxJSON = 2 * 1024 * 1024

const instructions = "Works with JSON Schema drafts 07, 2019-09 and 2020-12 using Ajv. validate_json checks a document against a schema and lists every violation with its JSON Pointer path; " +
	"infer_schema builds a 2020-12 schema from one or more sample documents (types, required keys, nested objects, array items, common string formats); " +
	"diff_schemas compares two schemas and classifies each change as breaking, compatible or review from the point of view of documents valid under the old schema. " +
	"Schemas and documents may be passed as JSON values or JSON strings. Remote $ref targets are not fetched."

// jsonResult renders a value like the original's JSON.stringify(value, null, 1).
func jsonResult(value jsval.Value) mcpserver.CallToolResult {
	text, err := jsval.Stringify(value, 1)
	if err != nil {
		return mcpserver.CallToolResult{Text: err.Error(), IsError: true}
	}
	return mcpserver.CallToolResult{Text: text}
}

// failResult is the original's fail() helper.
func failResult(message string) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: message, IsError: true}
}

func pureAnnotations() *jsval.Obj {
	o := jsval.NewObj()
	o.Set("readOnlyHint", true)
	o.Set("destructiveHint", false)
	o.Set("idempotentHint", true)
	o.Set("openWorldHint", false)
	return o
}

// coerce accepts either a JSON value or a JSON string, enforcing the size limit
// either way, like the original's coerce().
func coerce(value jsval.Value, label string) (jsval.Value, error) {
	if str, ok := value.(string); ok {
		if len(str) > maxJSON {
			return nil, &ToolError{Message: label + " exceeds " + itoa(maxJSON) + " characters"}
		}
		parsed, err := jsval.Parse(str)
		if err != nil {
			return nil, &ToolError{Message: label + " is not valid JSON: " + err.Error()}
		}
		return parsed, nil
	}
	if text, err := jsval.Stringify(value, 0); err == nil && len(text) > maxJSON {
		return nil, &ToolError{Message: label + " exceeds " + itoa(maxJSON) + " characters"}
	}
	return value, nil
}

// asObject coerces a schema argument to an object, like the original's
// asObject(): true becomes {}, false becomes {not: {}}.
func asObject(value jsval.Value, label string) (*jsval.Obj, error) {
	v, err := coerce(value, label)
	if err != nil {
		return nil, err
	}
	switch t := v.(type) {
	case bool:
		if t {
			return jsval.NewObj(), nil
		}
		o := jsval.NewObj()
		not := jsval.NewObj()
		o.Set("not", not)
		return o, nil
	case *jsval.Obj:
		return t, nil
	}
	return nil, &ToolError{Message: label + " must be a JSON object"}
}

// itoa renders a number the way the original's template string does.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	if neg {
		return "-" + string(digits)
	}
	return string(digits)
}

// NewServer wires the three tools, in the order the original registers them.
func NewServer() *mcpserver.Server {
	server := mcpserver.New(ServerName, ServerVersion, instructions)

	// The original's schemaInput union: a schema object, a JSON string, or a
	// boolean schema.
	schemaInput := func() *mcpserver.Z {
		record := mcpserver.Record(mcpserver.String(), mcpserver.Unknown())
		return mcpserver.Union(
			record,
			mcpserver.String().Min(1).Max(maxJSON),
			mcpserver.Boolean(),
		).Describe("A JSON Schema object, or the same as a JSON string.")
	}

	server.RegisterTool(&mcpserver.Tool{
		Name:  "validate_json",
		Title: "Validate JSON against a schema",
		Description: "Validate a JSON document against a JSON Schema. The draft is read from $schema (draft-07 when absent) unless draft is given. Formats such as email, uri, date-time and uuid " +
			"are checked. Returns valid, the draft used, the total error count and up to 200 errors with instance path (JSON Pointer), schema path, keyword, message and params. " +
			"Unknown keywords are ignored (Ajv strict mode is off). Draft-04 and draft-06 schemas are rejected.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "schema", Schema: schemaInput()},
			mcpserver.Field{Name: "data", Schema: mcpserver.Unknown().
				Describe("The document to validate: any JSON value, or a JSON string (strings are parsed; to validate a literal string, pass it JSON-encoded, for example \"\\\"text\\\"\").")},
			mcpserver.Field{Name: "draft", Schema: mcpserver.Enum(Drafts...).Optional().
				Describe("Force a draft. Default auto.")},
		),
		Annotations: pureAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			schema, err := asObject(args.MustGet("schema"), "schema")
			if err != nil {
				return failResult(err.Error()), nil
			}
			data, err := coerce(args.MustGet("data"), "data")
			if err != nil {
				return failResult(err.Error()), nil
			}
			draft := "auto"
			if v, ok := args.Get("draft"); ok {
				draft, _ = v.(string)
			}
			result, err := Validate(schema, data, draft)
			if err != nil {
				return failResult(err.Error()), nil
			}
			return jsonResult(result.ToJSON()), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "infer_schema",
		Title: "Infer a schema from sample JSON",
		Description: "Build a JSON Schema (draft 2020-12) that describes the given samples: a single document or an array of documents (each sample is one document; wrap one array document as [[...]]). " +
			"Properties present in every sample become required; types seen across samples are unioned; nested objects and array items are inferred recursively; strings that all look like " +
			"a date-time, date, time, email, uuid, uri or ipv4 get a format. With enum_threshold above 0, string properties with few distinct values across at least three samples become enums. " +
			"The result is a starting point to edit, not a complete contract.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "samples", Schema: mcpserver.Union(
				mcpserver.Array(mcpserver.Unknown()).Min(1).Max(500),
				mcpserver.String().Min(1).Max(maxJSON),
			).Describe("Array of sample documents, or a JSON string of one document or an array of documents.")},
			mcpserver.Field{Name: "enum_threshold", Schema: mcpserver.Number().Int().Min(0).Max(50).Optional().
				Describe("Default 0 (no enums).")},
			mcpserver.Field{Name: "detect_formats", Schema: mcpserver.Boolean().Optional().
				Describe("Default true.")},
			mcpserver.Field{Name: "title", Schema: mcpserver.String().Max(200).Optional().
				Describe("Optional title for the root schema.")},
		),
		Annotations: pureAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			samplesVal := args.MustGet("samples")
			var list []jsval.Value
			if str, ok := samplesVal.(string); ok {
				parsed, err := coerce(str, "samples")
				if err != nil {
					return failResult(err.Error()), nil
				}
				if arr, isArr := parsed.(*jsval.Arr); isArr {
					list = arr.Items
				} else {
					list = []jsval.Value{parsed}
				}
			} else {
				if _, err := coerce(samplesVal, "samples"); err != nil {
					return failResult(err.Error()), nil
				}
				arr, _ := samplesVal.(*jsval.Arr)
				list = arr.Items
			}
			options := InferOptions{}
			if v, ok := args.Get("enum_threshold"); ok {
				f, _ := v.(float64)
				options.EnumThreshold = int(f)
			}
			if v, ok := args.Get("detect_formats"); ok {
				b, _ := v.(bool)
				options.DetectFormats = &b
			}
			schema := InferSchema(list, options, 0)
			out := jsval.NewObj()
			out.Set("samples", float64(len(list)))
			schemaOut := jsval.NewObj()
			schemaOut.Set("$schema", "https://json-schema.org/draft/2020-12/schema")
			if title, ok := args.GetString("title"); ok && title != "" {
				schemaOut.Set("title", title)
			}
			schemaOut.SetObj(schema)
			out.Set("schema", schemaOut)
			return jsonResult(out), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "diff_schemas",
		Title: "Diff two JSON Schemas",
		Description: "Compare two JSON Schemas structurally and list every change with its path, the before and after values, and an impact: breaking (a document valid under the old schema can " +
			"now be rejected: required added, property removed with additionalProperties false, type narrowed, enum value removed, tighter min/max), compatible (every old document stays valid), " +
			"or review (composition keywords, changed patterns or formats). Walks properties, required, additionalProperties, items, enum, numeric and length bounds, pattern, format, $ref and annotations. " +
			"oneOf/anyOf/allOf and conditionals are compared as a whole.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "before", Schema: schemaInput()},
			mcpserver.Field{Name: "after", Schema: schemaInput()},
		),
		Annotations: pureAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			before, err := asObject(args.MustGet("before"), "before")
			if err != nil {
				return failResult(err.Error()), nil
			}
			after, err := asObject(args.MustGet("after"), "after")
			if err != nil {
				return failResult(err.Error()), nil
			}
			var changes []SchemaChange
			DiffSchemas(before, after, "", &changes, 0)
			counts := map[Impact]int{Breaking: 0, Compatible: 0, Review: 0}
			for _, c := range changes {
				counts[c.Impact]++
			}
			out := jsval.NewObj()
			out.Set("changes", float64(len(changes)))
			out.Set("breaking", float64(counts[Breaking]))
			out.Set("compatible", float64(counts[Compatible]))
			out.Set("review", float64(counts[Review]))
			verdict := "identical"
			if counts[Breaking] > 0 {
				verdict = "breaking"
			} else if counts[Review] > 0 {
				verdict = "review"
			} else if len(changes) > 0 {
				verdict = "compatible"
			}
			out.Set("verdict", verdict)
			details := jsval.NewArr()
			for _, c := range changes {
				details.Append(c.ToJSON())
			}
			out.Set("details", details)
			return jsonResult(out), nil
		},
	})

	return server
}
