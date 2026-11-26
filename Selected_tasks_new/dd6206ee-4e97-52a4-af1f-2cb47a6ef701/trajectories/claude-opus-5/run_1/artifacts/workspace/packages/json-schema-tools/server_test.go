package jsonschematools

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

func args(pairs ...jsval.Pair) jsval.Value { return jsval.O(pairs...) }

// userSchema is the schema the ported cases validate and diff against.
const userSchema = `{
 "$schema": "http://json-schema.org/draft-07/schema#",
 "type": "object",
 "properties": {
  "id": {"type": "integer", "minimum": 1},
  "email": {"type": "string", "format": "email"},
  "tags": {"type": "array", "items": {"type": "string"}, "maxItems": 3},
  "role": {"enum": ["admin", "user"]}
 },
 "required": ["id", "email"],
 "additionalProperties": false
}`

func parse(t *testing.T, text string) jsval.Value {
	t.Helper()
	v, err := jsval.Parse(text)
	if err != nil {
		t.Fatalf("the test fixture %q is not JSON: %v", text, err)
	}
	return v
}

func TestListsTheThreeTools(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	names := c.ToolNames()
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	mcptest.EqualSlice(t, "tools/list names sorted", sorted, []string{"diff_schemas", "infer_schema", "validate_json"})
	mcptest.Equal(t, "initialize serverInfo.name", c.ServerName(), ServerName)
}

func TestValidateJsonReportsEveryViolationWithPathsAcrossDrafts(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	user := parse(t, userSchema)
	ok := c.CallJSON("validate_json", args(
		jsval.P("schema", user),
		jsval.P("data", parse(t, `{"id": 1, "email": "a@b.co", "tags": ["x"], "role": "admin"}`)),
	))
	mcptest.Equal(t, "validate_json valid", ok.Get("valid").Bool(), true)
	mcptest.Equal(t, "validate_json draft", ok.Get("draft").Str(), "draft-07")

	bad := c.CallJSON("validate_json", args(
		jsval.P("schema", jsval.S(userSchema)),
		jsval.P("data", jsval.S(`{"id": 0, "email": "nope", "tags": [1, 2, 3, 4], "role": "root", "extra": true}`)),
	))
	mcptest.Equal(t, "validate_json valid for a broken document", bad.Get("valid").Bool(), false)
	keywords := mcptest.FieldOf(bad.Get("errors"), "keyword")
	sort.Strings(keywords)
	mcptest.EqualSlice(t, "validate_json error keywords sorted", keywords,
		[]string{"additionalProperties", "enum", "format", "maxItems", "minimum", "type", "type", "type", "type"})
	foundMinimum, foundTagType := false, false
	for _, e := range bad.Get("errors").Items() {
		if e.Get("path").Str() == "/id" && e.Get("keyword").Str() == "minimum" {
			foundMinimum = true
		}
		if e.Get("path").Str() == "/tags/0" && e.Get("keyword").Str() == "type" {
			foundTagType = true
		}
	}
	mcptest.True(t, "validate_json reports minimum at /id", foundMinimum)
	mcptest.True(t, "validate_json reports type at /tags/0", foundTagType)

	s2020 := c.CallJSON("validate_json", args(
		jsval.P("schema", parse(t, `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "array", "prefixItems": [{"type": "string"}], "items": false}`)),
		jsval.P("data", jsval.A(jsval.S("a"), jsval.S("b"))),
	))
	mcptest.Equal(t, "validate_json draft for a 2020-12 schema", s2020.Get("draft").Str(), "2020-12")
	mcptest.Equal(t, "validate_json valid for a 2020-12 schema", s2020.Get("valid").Bool(), false)

	s2019 := c.CallJSON("validate_json", args(
		jsval.P("schema", parse(t, `{"type": "object", "dependentRequired": {"a": ["b"]}}`)),
		jsval.P("data", parse(t, `{"a": 1}`)),
		jsval.P("draft", jsval.S("2019-09")),
	))
	mcptest.Equal(t, "validate_json valid for a 2019-09 schema", s2019.Get("valid").Bool(), false)
	mcptest.Equal(t, "validate_json errors[0].keyword for dependentRequired",
		s2019.Get("errors").Items()[0].Get("keyword").Str(), "dependentRequired")

	literal := c.CallJSON("validate_json", args(
		jsval.P("schema", parse(t, `{"type": "string"}`)),
		jsval.P("data", jsval.S(`"text"`)),
	))
	mcptest.Equal(t, "validate_json valid for a JSON-encoded string", literal.Get("valid").Bool(), true)

	notJSON := c.Call("validate_json", args(jsval.P("schema", jsval.S("{")), jsval.P("data", jsval.I(1))))
	mcptest.True(t, "validate_json with a broken schema string isError", notJSON.IsError)
	draft4 := c.Call("validate_json", args(
		jsval.P("schema", parse(t, `{"$schema": "http://json-schema.org/draft-04/schema#", "type": "string"}`)),
		jsval.P("data", jsval.S("x")),
	))
	mcptest.True(t, "validate_json with a draft-04 schema isError", draft4.IsError)
	bogus := c.Call("validate_json", args(jsval.P("schema", parse(t, `{"type": "banana"}`)), jsval.P("data", jsval.I(1))))
	mcptest.True(t, "validate_json with an invalid type isError", bogus.IsError)
	mcptest.Match(t, "validate_json invalid type message", bogus.Text, "does not compile")
}

func TestInferSchemaUnionsTypesFindsRequiredKeysNestsAndDetectsFormats(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	samples := parse(t, `[
  {"id": 1, "name": "a", "created": "2024-01-01T00:00:00Z", "tags": ["x"], "meta": {"k": 1}, "status": "open"},
  {"id": 2, "name": null, "created": "2024-02-01T10:00:00+01:00", "tags": [], "meta": {"k": 2.5, "extra": true}, "status": "closed"},
  {"id": 3.5, "name": "c", "created": "2024-03-01T00:00:00Z", "tags": ["y", "z"], "meta": {"k": 3}, "status": "open"}
 ]`)
	r := c.CallJSON("infer_schema", args(
		jsval.P("samples", samples),
		jsval.P("enum_threshold", jsval.I(3)),
		jsval.P("title", jsval.S("Ticket")),
	))
	s := r.Get("schema")
	mcptest.Equal(t, "infer_schema samples", int(r.Get("samples").Num()), 3)
	mcptest.Equal(t, "infer_schema schema.title", s.Get("title").Str(), "Ticket")
	mcptest.Equal(t, "infer_schema schema.$schema", s.Get("$schema").Str(), "https://json-schema.org/draft/2020-12/schema")
	mcptest.Equal(t, "infer_schema schema.type", s.Get("type").Str(), "object")
	mcptest.EqualSlice(t, "infer_schema schema.required", mcptest.StringsOf(s.Get("required")),
		[]string{"created", "id", "meta", "name", "status", "tags"})
	mcptest.Equal(t, "infer_schema properties.id.type", s.Get("properties").Get("id").Get("type").Str(), "number")
	mcptest.EqualSlice(t, "infer_schema properties.name.type", mcptest.StringsOf(s.Get("properties").Get("name").Get("type")),
		[]string{"string", "null"})
	mcptest.Equal(t, "infer_schema properties.created.format", s.Get("properties").Get("created").Get("format").Str(), "date-time")
	mcptest.Equal(t, "infer_schema properties.tags", s.Get("properties").Get("tags").Stringify(0), `{"type":"array","items":{"type":"string"}}`)
	mcptest.EqualSlice(t, "infer_schema properties.meta.required", mcptest.StringsOf(s.Get("properties").Get("meta").Get("required")), []string{"k"})
	mcptest.Equal(t, "infer_schema properties.meta.properties.extra.type",
		s.Get("properties").Get("meta").Get("properties").Get("extra").Get("type").Str(), "boolean")
	mcptest.EqualSlice(t, "infer_schema properties.status.enum", mcptest.StringsOf(s.Get("properties").Get("status").Get("enum")),
		[]string{"closed", "open"})
	validated, err := Validate(s, samples.Items()[1], "auto")
	if err != nil {
		t.Fatalf("Validate against the inferred schema returned error %v, want a result", err)
	}
	mcptest.True(t, "Validate of sample 2 against the inferred schema", validated.Valid)

	single := c.CallJSON("infer_schema", args(jsval.P("samples",
		jsval.S(`{"email": "x@y.z", "id": "123e4567-e89b-12d3-a456-426614174000", "url": "https://example.com/a"}`))))
	properties := single.Get("schema").Get("properties")
	mcptest.Equal(t, "infer_schema properties.email.format", properties.Get("email").Get("format").Str(), "email")
	mcptest.Equal(t, "infer_schema properties.id.format", properties.Get("id").Get("format").Str(), "uuid")
	mcptest.Equal(t, "infer_schema properties.url.format", properties.Get("url").Get("format").Str(), "uri")

	empty, err := InferSchema([]jsval.Value{jsval.A()}, InferOptions{DetectFormats: true}, 0)
	if err != nil {
		t.Fatalf("InferSchema([[]]) returned error %v, want a schema", err)
	}
	mcptest.Equal(t, "InferSchema([[]])", empty.Stringify(0), `{"type":"array","items":{}}`)

	bad := c.Call("infer_schema", args(jsval.P("samples", jsval.S("not json"))))
	mcptest.True(t, `infer_schema "not json" isError`, bad.IsError)
}

func TestDiffSchemasClassifiesChanges(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	user := parse(t, userSchema)
	after := parse(t, `{
 "$schema": "http://json-schema.org/draft-07/schema#",
 "type": "object",
 "properties": {
  "id": {"type": "number", "minimum": 2},
  "tags": {"type": "array", "items": {"type": "string"}, "maxItems": 5},
  "role": {"enum": ["admin"]},
  "name": {"type": "string"},
  "phone": {"type": "string"}
 },
 "required": ["id", "email", "name", "tags"],
 "additionalProperties": false
}`)
	r := c.CallJSON("diff_schemas", args(jsval.P("before", user), jsval.P("after", after)))
	mcptest.Equal(t, "diff_schemas verdict", r.Get("verdict").Str(), "breaking")
	by := map[string]string{}
	for _, change := range r.Get("details").Items() {
		by[change.Get("path").Str()+" "+change.Get("change").Str()] = change.Get("impact").Str()
	}
	mcptest.Equal(t, "diff_schemas /properties/email property removed", by["/properties/email property removed"], "breaking")
	mcptest.Equal(t, "diff_schemas /properties/name property added", by["/properties/name property added"], "breaking")
	mcptest.Equal(t, "diff_schemas /properties/phone property added", by["/properties/phone property added"], "compatible")
	mcptest.Equal(t, "diff_schemas /properties/id type", by["/properties/id type"], "compatible")
	mcptest.Equal(t, "diff_schemas /properties/id/minimum minimum", by["/properties/id/minimum minimum"], "breaking")
	mcptest.Equal(t, "diff_schemas /properties/tags/maxItems maxItems", by["/properties/tags/maxItems maxItems"], "compatible")
	mcptest.Equal(t, "diff_schemas /properties/role/enum enum", by["/properties/role/enum enum"], "breaking")
	mcptest.Equal(t, "diff_schemas /required required added", by["/required required added"], "breaking")
	for _, change := range r.Get("details").Items() {
		if change.Get("change").Str() == "required added" {
			mcptest.Equal(t, "diff_schemas required added after", change.Get("after").Str(), "tags")
			break
		}
	}
	mcptest.Equal(t, "diff_schemas breaking count", int(r.Get("breaking").Num()), 5)

	identical := c.CallJSON("diff_schemas", args(jsval.P("before", user), jsval.P("after", jsval.S(userSchema))))
	mcptest.Equal(t, "diff_schemas verdict for identical schemas", identical.Get("verdict").Str(), "identical")

	loosened := DiffSchemas(
		parse(t, `{"type": "object", "additionalProperties": false, "required": ["a"], "properties": {"a": {"type": "string", "pattern": "^x"}}}`),
		parse(t, `{"type": "object", "properties": {"a": {"type": "string"}}, "description": "d"}`),
		"", nil, 0)
	for _, change := range loosened {
		mcptest.Equal(t, "DiffSchemas impact of "+change.Path+" "+change.Change, change.Impact, "compatible")
	}

	composed := DiffSchemas(parse(t, `{"oneOf": [{"type": "string"}]}`), parse(t, `{"oneOf": [{"type": "number"}]}`), "", nil, 0)
	mcptest.True(t, "DiffSchemas reports a oneOf change", len(composed) > 0)
	mcptest.Equal(t, "DiffSchemas oneOf impact", composed[0].Impact, "review")

	bad := c.Call("diff_schemas", args(jsval.P("before", jsval.S("[]")), jsval.P("after", jsval.O())))
	mcptest.True(t, `diff_schemas before "[]" isError`, bad.IsError)
}

func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	// An installed bin is a symlink to the executable; the server must still start that way.
	bin, err := filepath.Abs(mcptest.ServerBinary(t, "./cmd/mcp-json-schema-tools"))
	if err != nil {
		t.Fatalf("resolving the server binary path failed: %v", err)
	}
	link := filepath.Join(t.TempDir(), "server-bin")
	if err := os.Symlink(bin, link); err != nil {
		t.Fatalf("symlinking %s to %s failed: %v", bin, link, err)
	}
	c := mcptest.ConnectVia(t, link)
	mcptest.Equal(t, "initialize serverInfo.name through a symlink", c.ServerName(), ServerName)
	mcptest.True(t, "tools/list through a symlink returns tools", len(c.ListTools()) > 0)
}
