// Package jsonschematools tests: ports of the upstream node:test cases,
// driven in-process or through MCP_SERVER_BIN.
package jsonschematools_test

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
	"github.com/basitalisandhu/dev-mcp-servers/packages/json-schema-tools"
)

// userSchema is the USER fixture from the upstream tests.
const userSchema = `{"$schema":"http://json-schema.org/draft-07/schema#","type":"object",` +
	`"properties":{"id":{"type":"integer","minimum":1},"email":{"type":"string","format":"email"},` +
	`"tags":{"type":"array","items":{"type":"string"},"maxItems":3},"role":{"enum":["admin","user"]}},` +
	`"required":["id","email"],"additionalProperties":false}`

type session struct {
	conn *mcptest.Conn
	info map[string]any
}

func connected(t *testing.T) (*session, func()) {
	t.Helper()
	c := mcptest.New(t, jsonschematools.NewServer())
	info := c.Initialize()
	return &session{conn: c, info: info}, func() { c.Close() }
}

func parseResult(t *testing.T, r mcptest.CallResult) map[string]any {
	t.Helper()
	out := map[string]any{}
	if err := json.Unmarshal([]byte(r.Text), &out); err != nil {
		t.Fatalf("parsing tool result %q: %v", r.Text, err)
	}
	return out
}

func mustParse(t *testing.T, text string) jsval.Value {
	t.Helper()
	v, err := jsval.Parse(text)
	if err != nil {
		t.Fatalf("jsval.Parse(%q): %v", text, err)
	}
	return v
}

// native decodes JSON into plain Go values, the shape CallTool arguments take.
func native(t *testing.T, text string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("json.Unmarshal(%q): %v", text, err)
	}
	return v
}

func objAt(t *testing.T, m map[string]any, key string) map[string]any {
	t.Helper()
	raw, ok := m[key].(map[string]any)
	if !ok {
		t.Fatalf("result key %q: got %T (%v), want object", key, m[key], m[key])
	}
	return raw
}

func arrayOf(t *testing.T, m map[string]any, key string) []any {
	t.Helper()
	raw, ok := m[key].([]any)
	if !ok {
		t.Fatalf("result key %q: got %T (%v), want array", key, m[key], m[key])
	}
	return raw
}

// TestListsTheThreeTools ports "lists the three tools".
func TestListsTheThreeTools(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	tools := s.conn.ListTools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	want := []string{"diff_schemas", "infer_schema", "validate_json"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("client.listTools: got %v, want %v", names, want)
	}
	if name, _ := s.info["name"].(string); name != jsonschematools.ServerName {
		t.Fatalf("initialize serverInfo.name: got %q, want %q", name, jsonschematools.ServerName)
	}
}

// TestValidateJsonReportsEveryViolationWithPathsAcrossDrafts ports
// "validate_json reports every violation with paths, across drafts".
func TestValidateJsonReportsEveryViolationWithPathsAcrossDrafts(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	ok := parseResult(t, s.conn.CallTool("validate_json", map[string]any{
		"schema": native(t, userSchema),
		"data":   native(t, `{"id":1,"email":"a@b.co","tags":["x"],"role":"admin"}`),
	}))
	if valid, _ := ok["valid"].(bool); !valid {
		t.Fatalf("validate_json valid data: got %v, want true", ok["valid"])
	}
	if draft := ok["draft"]; draft != "draft-07" {
		t.Fatalf("validate_json draft: got %v, want draft-07", draft)
	}
	bad := parseResult(t, s.conn.CallTool("validate_json", map[string]any{
		"schema": userSchema,
		"data":   `{"id":0,"email":"nope","tags":[1,2,3,4],"role":"root","extra":true}`,
	}))
	if valid, _ := bad["valid"].(bool); valid {
		t.Fatalf("validate_json invalid data: got valid, want invalid")
	}
	var keywords []string
	for _, e := range arrayOf(t, bad, "errors") {
		keywords = append(keywords, e.(map[string]any)["keyword"].(string))
	}
	sort.Strings(keywords)
	want := []string{"additionalProperties", "enum", "format", "maxItems", "minimum", "type", "type", "type", "type"}
	if strings.Join(keywords, ",") != strings.Join(want, ",") {
		t.Fatalf("validate_json error keywords: got %v, want %v", keywords, want)
	}
	sawMinimum, sawType := false, false
	for _, e := range arrayOf(t, bad, "errors") {
		if e.(map[string]any)["path"] == "/id" && e.(map[string]any)["keyword"] == "minimum" {
			sawMinimum = true
		}
		if e.(map[string]any)["path"] == "/tags/0" && e.(map[string]any)["keyword"] == "type" {
			sawType = true
		}
	}
	if !sawMinimum {
		t.Fatalf("validate_json errors: no /id minimum, got %v", bad["errors"])
	}
	if !sawType {
		t.Fatalf("validate_json errors: no /tags/0 type, got %v", bad["errors"])
	}
	s2020 := parseResult(t, s.conn.CallTool("validate_json", map[string]any{
		"schema": native(t, `{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"array","prefixItems":[{"type":"string"}],"items":false}`),
		"data":   native(t, `["a","b"]`),
	}))
	if draft := s2020["draft"]; draft != "2020-12" {
		t.Fatalf("validate_json 2020 draft: got %v, want 2020-12", draft)
	}
	if valid, _ := s2020["valid"].(bool); valid {
		t.Fatalf("validate_json prefixItems: got valid, want invalid")
	}
	s2019 := parseResult(t, s.conn.CallTool("validate_json", map[string]any{
		"schema": native(t, `{"type":"object","dependentRequired":{"a":["b"]}}`),
		"data":   native(t, `{"a":1}`),
		"draft":  "2019-09",
	}))
	if valid, _ := s2019["valid"].(bool); valid {
		t.Fatalf("validate_json dependentRequired: got valid, want invalid")
	}
	if first := arrayOf(t, s2019, "errors")[0].(map[string]any)["keyword"]; first != "dependentRequired" {
		t.Fatalf("validate_json dependentRequired keyword: got %v, want dependentRequired", first)
	}
	literal := parseResult(t, s.conn.CallTool("validate_json", map[string]any{
		"schema": native(t, `{"type":"string"}`),
		"data":   `"text"`,
	}))
	if valid, _ := literal["valid"].(bool); !valid {
		t.Fatalf("validate_json string data: got %v, want valid", literal["valid"])
	}
	if r := s.conn.CallTool("validate_json", map[string]any{"schema": "{", "data": float64(1)}); !r.IsError {
		t.Fatalf("validate_json non-JSON schema: got %v, want isError", r.Text)
	}
	if r := s.conn.CallTool("validate_json", map[string]any{
		"schema": native(t, `{"$schema":"http://json-schema.org/draft-04/schema#","type":"string"}`),
		"data":   "x",
	}); !r.IsError {
		t.Fatalf("validate_json draft-04: got %v, want isError", r.Text)
	}
	bogus := s.conn.CallTool("validate_json", map[string]any{"schema": native(t, `{"type":"banana"}`), "data": float64(1)})
	if !bogus.IsError {
		t.Fatalf("validate_json banana type: got %v, want isError", bogus.Text)
	}
	if !strings.Contains(bogus.Text, "does not compile") {
		t.Fatalf("validate_json banana type message: got %q, want it to mention does not compile", bogus.Text)
	}
}

// TestInferSchemaUnionsTypesFindsRequiredKeysNestsAndDetectsFormats ports
// "infer_schema unions types, finds required keys, nests and detects formats".
func TestInferSchemaUnionsTypesFindsRequiredKeysNestsAndDetectsFormats(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	samplesJSON := `[
{"id":1,"name":"a","created":"2024-01-01T00:00:00Z","tags":["x"],"meta":{"k":1},"status":"open"},
{"id":2,"name":null,"created":"2024-02-01T10:00:00+01:00","tags":[],"meta":{"k":2.5,"extra":true},"status":"closed"},
{"id":3.5,"name":"c","created":"2024-03-01T00:00:00Z","tags":["y","z"],"meta":{"k":3},"status":"open"}]`
	r := parseResult(t, s.conn.CallTool("infer_schema", map[string]any{
		"samples": native(t, samplesJSON), "enum_threshold": float64(3), "title": "Ticket",
	}))
	if got := r["samples"]; got != float64(3) {
		t.Fatalf("infer_schema samples: got %v, want 3", got)
	}
	schema := objAt(t, r, "schema")
	if title := schema["title"]; title != "Ticket" {
		t.Fatalf("infer_schema title: got %v, want Ticket", title)
	}
	if schema["$schema"] != "https://json-schema.org/draft/2020-12/schema" {
		t.Fatalf("infer_schema $schema: got %v", schema["$schema"])
	}
	if schema["type"] != "object" {
		t.Fatalf("infer_schema type: got %v, want object", schema["type"])
	}
	props := objAt(t, schema, "properties")
	required, _ := schema["required"].([]any)
	var names []string
	for _, v := range required {
		names = append(names, v.(string))
	}
	sort.Strings(names)
	if strings.Join(names, ",") != "created,id,meta,name,status,tags" {
		t.Fatalf("infer_schema required: got %v", names)
	}
	if objAt(t, props, "id")["type"] != "number" {
		t.Fatalf("infer_schema id type: got %v, want number", objAt(t, props, "id")["type"])
	}
	if got := objAt(t, props, "name")["type"]; !isArray(got, []any{"string", "null"}) {
		t.Fatalf("infer_schema name type: got %v, want [string null]", got)
	}
	if objAt(t, props, "created")["format"] != "date-time" {
		t.Fatalf("infer_schema created format: got %v, want date-time", objAt(t, props, "created")["format"])
	}
	meta := objAt(t, props, "meta")
	if meta["type"] != "object" {
		t.Fatalf("infer_schema meta type: got %v, want object", meta["type"])
	}
	if tags := objAt(t, props, "tags"); !deepEqualJSON(tags, map[string]any{"type": "array", "items": map[string]any{"type": "string"}}) {
		t.Fatalf("infer_schema tags: got %v", tags)
	}
	metaRequired, ok := meta["required"].([]any)
	if !ok || len(metaRequired) != 1 || metaRequired[0] != "k" {
		t.Fatalf("infer_schema meta.required: got %v, want [k]", metaRequired)
	}
	metaProps := objAt(t, meta, "properties")
	if objAt(t, metaProps, "extra")["type"] != "boolean" {
		t.Fatalf("infer_schema meta.extra type: got %v, want boolean", objAt(t, metaProps, "extra")["type"])
	}
	statusEnum, _ := objAt(t, props, "status")["enum"].([]any)
	if len(statusEnum) != 2 || statusEnum[0] != "closed" || statusEnum[1] != "open" {
		t.Fatalf("infer_schema status enum: got %v, want [closed open]", statusEnum)
	}
	secondText := `{"id":2,"name":null,"created":"2024-02-01T10:00:00+01:00","tags":[],"meta":{"k":2.5,"extra":true},"status":"closed"}`
	inferred := mustParse(t, textOf(t, schema))
	if v, err := jsonschematools.Validate(inferred.(*jsval.Obj), mustParse(t, secondText), ""); err != nil {
		t.Fatalf("Validate inferred schema: %v", err)
	} else if !v.Valid {
		t.Fatalf("Validate inferred schema: sample 1 invalid: %+v", v.Errors)
	}

	single := parseResult(t, s.conn.CallTool("infer_schema", map[string]any{
		"samples": `{"email":"x@y.z","id":"123e4567-e89b-12d3-a456-426614174000","url":"https://example.com/a"}`,
	}))
	singleSchema := objAt(t, single, "schema")
	singleProps := objAt(t, singleSchema, "properties")
	if objAt(t, singleProps, "email")["format"] != "email" {
		t.Fatalf("infer_schema email format: got %v, want email", objAt(t, singleProps, "email")["format"])
	}
	if objAt(t, singleProps, "id")["format"] != "uuid" {
		t.Fatalf("infer_schema id format: got %v, want uuid", objAt(t, singleProps, "id")["format"])
	}
	if objAt(t, singleProps, "url")["format"] != "uri" {
		t.Fatalf("infer_schema url format: got %v, want uri", objAt(t, singleProps, "url")["format"])
	}
	inferredEmpty := jsonschematools.InferSchema([]jsval.Value{mustParse(t, "[]")}, jsonschematools.InferOptions{}, 0)
	inferredText, err := jsval.Stringify(inferredEmpty, 0)
	if err != nil {
		t.Fatalf("stringifying inferred schema: %v", err)
	}
	if !deepEqualJSON(native(t, inferredText), map[string]any{"type": "array", "items": map[string]any{}}) {
		t.Fatalf("InferSchema([[]]): got %s, want %s", inferredText, `{"items":{},"type":"array"}`)
	}
	if r := s.conn.CallTool("infer_schema", map[string]any{"samples": "not json"}); !r.IsError {
		t.Fatalf("infer_schema bad samples: got %v, want isError", r.Text)
	}
}

// TestDiffSchemasClassifiesChanges ports "diff_schemas classifies changes".
func TestDiffSchemasClassifiesChanges(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	afterJSON := `{
"$schema":"http://json-schema.org/draft-07/schema#","type":"object",
"properties":{"id":{"type":"number","minimum":2},"name":{"type":"string"},
"tags":{"type":"array","items":{"type":"string"},"maxItems":5},
"role":{"enum":["admin"]},"phone":{"type":"string"}},
"required":["id","email","name","tags"],"additionalProperties":false}`
	r := parseResult(t, s.conn.CallTool("diff_schemas", map[string]any{
		"before": native(t, userSchema), "after": native(t, afterJSON),
	}))
	if verdict := r["verdict"]; verdict != "breaking" {
		t.Fatalf("diff_schemas verdict: got %v, want breaking", verdict)
	}
	by := map[string]any{}
	for _, c := range arrayOf(t, r, "details") {
		change := c.(map[string]any)
		by[change["path"].(string)+" "+change["change"].(string)] = change["impact"]
	}
	for key, want := range map[string]string{
		"/properties/email property removed": "breaking",
		"/properties/name property added":    "breaking",
		"/properties/phone property added":   "compatible",
		"/properties/id type":                "compatible",
		"/properties/id/minimum minimum":     "breaking",
		"/properties/tags/maxItems maxItems": "compatible",
		"/properties/role/enum enum":         "breaking",
		"/required required added":           "breaking",
	} {
		if by[key] != want {
			t.Fatalf("diff_schemas %s impact: got %v, want %s (all: %v)", key, by[key], want, by)
		}
	}
	for _, c := range arrayOf(t, r, "details") {
		change := c.(map[string]any)
		if change["change"] == "required added" {
			if change["after"] != "tags" {
				t.Fatalf("diff_schemas required added after: got %v, want tags", change["after"])
			}
		}
	}
	if got := r["breaking"]; got != float64(5) {
		t.Fatalf("diff_schemas breaking count: got %v, want 5", got)
	}
	same := parseResult(t, s.conn.CallTool("diff_schemas", map[string]any{
		"before": native(t, userSchema), "after": userSchema,
	}))
	if verdict := same["verdict"]; verdict != "identical" {
		t.Fatalf("diff_schemas identical verdict: got %v, want identical", verdict)
	}
	var loosened []jsonschematools.SchemaChange
	jsonschematools.DiffSchemas(
		mustParse(t, `{"type":"object","additionalProperties":false,"required":["a"],"properties":{"a":{"type":"string","pattern":"^x"}}}`),
		mustParse(t, `{"type":"object","properties":{"a":{"type":"string"}},"description":"d"}`),
		"", &loosened, 0)
	for _, c := range loosened {
		if c.Impact != "compatible" {
			t.Fatalf("diff_schemas loosened impact: got %v, want compatible for %+v", c.Impact, c)
		}
	}
	var composed []jsonschematools.SchemaChange
	jsonschematools.DiffSchemas(mustParse(t, `{"oneOf":[{"type":"string"}]}`),
		mustParse(t, `{"oneOf":[{"type":"number"}]}`), "", &composed, 0)
	if len(composed) != 1 || composed[0].Impact != "review" {
		t.Fatalf("diff_schemas composed impact: got %+v, want one review finding", composed)
	}
	if r := s.conn.CallTool("diff_schemas", map[string]any{"before": "[]", "after": map[string]any{}}); !r.IsError {
		t.Fatalf("diff_schemas non-object: got %v, want isError", r.Text)
	}
}

// TestStartsOnStdioWhenRunThroughASymlinkedBin ports
// "starts on stdio when run through a symlinked bin".
func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	bin := mcptest.ServerBin()
	if bin == "" {
		bin = mcptest.BuildServerBinary(t, "json-schema-tools")
	}
	info := mcptest.SymlinkRun(t, bin)
	if name, _ := info["name"].(string); name != jsonschematools.ServerName {
		t.Fatalf("initialize through symlinked bin: serverInfo.name = %q, want %q", name, jsonschematools.ServerName)
	}
}

func isArray(v any, want []any) bool {
	got, ok := v.([]any)
	return ok && deepEqualJSON(got, want)
}

func deepEqualJSON(a, b any) bool {
	return jsonEqual(a, b)
}

func jsonEqual(a, b any) bool {
	ab, _ := json.Marshal(a)
	bb, _ := json.Marshal(b)
	return string(ab) == string(bb)
}

func textOf(t *testing.T, m map[string]any) string {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}
