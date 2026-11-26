package openapilint

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

// fixturePath is the petstore document the ported cases read.
const fixturePath = "test/fixtures/petstore.yaml"

func args(pairs ...jsval.Pair) jsval.Value { return jsval.O(pairs...) }

func absFixture(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs(fixturePath)
	if err != nil {
		t.Fatalf("resolving %s failed: %v", fixturePath, err)
	}
	return abs
}

func TestListsTheFourTools(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	names := c.ToolNames()
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	mcptest.EqualSlice(t, "tools/list names sorted", sorted, []string{"explain_rule", "get_operation", "lint_openapi", "list_operations"})
	mcptest.Equal(t, "initialize serverInfo.name", c.ServerName(), ServerName)
}

func TestLintOpenapiFindsThePlantedProblemsInTheYAMLFixture(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	fixture := absFixture(t)
	r := c.CallJSON("lint_openapi", args(jsval.P("path", jsval.S(fixture))))
	mcptest.Equal(t, "lint_openapi openapi", r.Get("openapi").Str(), "3.0.3")
	mcptest.Equal(t, "lint_openapi title", r.Get("title").Str(), "Pet Store")
	mcptest.Equal(t, "lint_openapi operations", int(r.Get("operations").Num()), 5)
	rules := mcptest.FieldOf(r.Get("findings"), "rule")
	for _, expected := range []string{"server-http", "unused-security-scheme", "operation-public", "security-scheme-undefined",
		"duplicate-operation-id", "operation-no-success-response", "deprecated-operation", "tag-undefined",
		"parameter-no-description", "operation-no-description", "operation-no-operation-id",
		"path-parameter-undefined", "operation-no-responses"} {
		mcptest.AnyMatch(t, "lint_openapi rules", rules, "^"+expected+"$")
	}
	mcptest.NoneMatch(t, "lint_openapi rules (the server URL is versioned)", rules, "^path-unversioned$")
	mcptest.NoneMatch(t, "lint_openapi rules", rules, "^no-security-schemes$")
	mcptest.NoneMatch(t, "lint_openapi rules (global security applies)", rules, "^operation-no-security$")
	mcptest.Equal(t, "lint_openapi findings[0].severity", r.Get("findings").Items()[0].Get("severity").Str(), "error")

	var duplicate jsval.Value
	for _, f := range r.Get("findings").Items() {
		if f.Get("rule").Str() == "duplicate-operation-id" {
			duplicate = f
			break
		}
	}
	mcptest.Equal(t, "lint_openapi duplicate-operation-id path", duplicate.Get("path").Str(), "/paths/~1pets~1{petId}/delete")
	mcptest.Match(t, "lint_openapi duplicate-operation-id message", duplicate.Get("message").Str(), `GET /pets`)

	ignored := c.CallJSON("lint_openapi", args(
		jsval.P("path", jsval.S(fixture)),
		jsval.P("ignore", jsval.Strings([]string{"parameter-no-description", "tag-undefined"})),
	))
	ignoredRules := mcptest.FieldOf(ignored.Get("findings"), "rule")
	mcptest.NoneMatch(t, "lint_openapi ignored rules", ignoredRules, "^parameter-no-description$")
	silenced := 0
	for _, rule := range rules {
		if rule == "parameter-no-description" || rule == "tag-undefined" {
			silenced++
		}
	}
	mcptest.Equal(t, "lint_openapi finding count with two rules ignored", len(ignoredRules), len(rules)-silenced)
}

func TestLintOpenapiHandlesInlineJSONObjectsSwagger2AndBadInput(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	fixture := absFixture(t)
	minimal := c.CallJSON("lint_openapi", args(jsval.P("document", jsval.O(
		jsval.P("openapi", jsval.S("3.1.0")),
		jsval.P("info", jsval.O(jsval.P("title", jsval.S("x")), jsval.P("version", jsval.S("1")))),
		jsval.P("paths", jsval.O(jsval.P("/things", jsval.O(jsval.P("get", jsval.O(
			jsval.P("responses", jsval.O(jsval.P("200", jsval.O(jsval.P("description", jsval.S("ok")))))),
		)))))),
	))))
	rules := mcptest.FieldOf(minimal.Get("findings"), "rule")
	for _, expected := range []string{"info-description", "no-security-schemes", "operation-no-security",
		"operation-no-operation-id", "operation-no-description", "path-unversioned"} {
		mcptest.AnyMatch(t, "lint_openapi rules for a minimal document", rules, "^"+expected+"$")
	}

	swagger := c.CallJSON("lint_openapi", args(jsval.P("document", jsval.S(`{"swagger":"2.0","info":{},"paths":{}}`))))
	first := swagger.Get("findings").Items()[0]
	mcptest.Equal(t, "lint_openapi Swagger findings[0].rule", first.Get("rule").Str(), "openapi-version")
	mcptest.Match(t, "lint_openapi Swagger findings[0].message", first.Get("message").Str(), "Swagger 2.0")

	both := c.Call("lint_openapi", args(jsval.P("path", jsval.S(fixture)), jsval.P("document", jsval.S("{}"))))
	mcptest.True(t, "lint_openapi with both path and document isError", both.IsError)
	neither := c.Call("lint_openapi", args())
	mcptest.True(t, "lint_openapi without path or document isError", neither.IsError)
	missing := c.Call("lint_openapi", args(jsval.P("path", jsval.S("/nonexistent/openapi.yaml"))))
	mcptest.True(t, "lint_openapi with a missing path isError", missing.IsError)
	badYAML := c.Call("lint_openapi", args(jsval.P("document", jsval.S("openapi: [unclosed"))))
	mcptest.True(t, "lint_openapi with broken YAML isError", badYAML.IsError)
	list := c.Call("lint_openapi", args(jsval.P("document", jsval.S("- a\n- b"))))
	mcptest.True(t, "lint_openapi with a YAML list isError", list.IsError)

	if _, err := ParseDocument("{ not json"); err == nil {
		t.Errorf(`ParseDocument("{ not json") returned no error, want one mentioning "not valid JSON"`)
	} else {
		mcptest.Match(t, `ParseDocument("{ not json")`, err.Error(), "not valid JSON")
	}
}

func TestListOperationsReportsEffectiveSecurityAndFilters(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	data, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("reading %s failed: %v", fixturePath, err)
	}
	text := string(data)
	r := c.CallJSON("list_operations", args(jsval.P("document", jsval.S(text))))
	mcptest.Equal(t, "list_operations count", int(r.Get("count").Num()), 5)
	byName := map[string]jsval.Value{}
	for _, op := range r.Get("operations").Items() {
		byName[op.Get("method").Str()+" "+op.Get("path").Str()] = op
	}
	getPets := byName["GET /pets"]
	mcptest.Equal(t, "list_operations GET /pets security", getPets.Get("security").Stringify(0), `[["bearer"]]`)
	mcptest.Equal(t, "list_operations POST /pets security", byName["POST /pets"].Get("security").Str(), "public")
	mcptest.EqualSlice(t, "list_operations POST /pets request_body", mcptest.StringsOf(byName["POST /pets"].Get("request_body")), []string{"application/json"})
	mcptest.Equal(t, "list_operations GET /pets/{petId} parameters", byName["GET /pets/{petId}"].Get("parameters").Stringify(0),
		`[{"name":"petId","in":"path","required":true}]`)
	mcptest.EqualSlice(t, "list_operations GET /pets/{petId} responses", mcptest.StringsOf(byName["GET /pets/{petId}"].Get("responses")), []string{"200", "404"})
	mcptest.Equal(t, "list_operations DELETE /pets/{petId} deprecated", byName["DELETE /pets/{petId}"].Get("deprecated").Bool(), true)

	filtered := c.CallJSON("list_operations", args(jsval.P("document", jsval.S(text)), jsval.P("tag", jsval.S("pets"))))
	mcptest.Equal(t, "list_operations count filtered by tag", int(filtered.Get("count").Num()), 1)
	prefixed := c.CallJSON("list_operations", args(
		jsval.P("document", jsval.S(text)),
		jsval.P("path_prefix", jsval.S("/owners")),
		jsval.P("method", jsval.S("get")),
	))
	mcptest.Equal(t, "list_operations count filtered by prefix and method", int(prefixed.Get("count").Num()), 1)

	doc, err := ParseDocument(`{"openapi":"3.0.0","info":{},"paths":{"/a":{"get":{"responses":{"200":{"description":"x"}}}}}}`)
	if err != nil {
		t.Fatalf("ParseDocument of the inline document failed: %v", err)
	}
	none := []string{}
	for _, f := range Lint(doc, nil) {
		none = append(none, f.Rule)
	}
	mcptest.AnyMatch(t, "Lint of a document without security", none, "^operation-no-security$")
}

func TestGetOperationResolvesReferencesAndExplainRuleDocumentsRules(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	fixture := absFixture(t)
	byID := c.CallJSON("get_operation", args(jsval.P("path", jsval.S(fixture)), jsval.P("operation_id", jsval.S("getPet"))))
	mcptest.Equal(t, "get_operation getPet method", byID.Get("method").Str(), "GET")
	mcptest.Equal(t, "get_operation getPet parameters[0].name", byID.Get("operation").Get("parameters").Items()[0].Get("name").Str(), "petId")
	mcptest.Equal(t, "get_operation getPet responses.404.description", byID.Get("operation").Get("responses").Get("404").Get("description").Str(), "Not found.")
	mcptest.Equal(t, "get_operation getPet effective_security", byID.Get("effective_security").Stringify(0), `[{"bearer":[]}]`)

	byPath := c.CallJSON("get_operation", args(
		jsval.P("path", jsval.S(fixture)),
		jsval.P("method", jsval.S("post")),
		jsval.P("operation_path", jsval.S("/pets")),
	))
	mcptest.Equal(t, "get_operation POST /pets operationId", byPath.Get("operation").Get("operationId").Str(), "createPet")

	missing := c.Call("get_operation", args(jsval.P("path", jsval.S(fixture)), jsval.P("operation_id", jsval.S("nope"))))
	mcptest.True(t, "get_operation with an unknown operationId isError", missing.IsError)
	incomplete := c.Call("get_operation", args(jsval.P("path", jsval.S(fixture)), jsval.P("method", jsval.S("get"))))
	mcptest.True(t, "get_operation with only a method isError", incomplete.IsError)

	for _, rule := range RuleNames {
		doc := c.CallJSON("explain_rule", args(jsval.P("rule", jsval.S(rule))))
		mcptest.True(t, "explain_rule "+rule+" description length", len(doc.Get("description").Str()) > 20)
		mcptest.True(t, "explain_rule "+rule+" fix length", len(doc.Get("fix").Str()) > 10)
	}
	bad := c.Call("explain_rule", args(jsval.P("rule", jsval.S("no-such-rule"))))
	mcptest.True(t, `explain_rule "no-such-rule" isError`, bad.IsError)
}

func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	// An installed bin is a symlink to the executable; the server must still start that way.
	bin, err := filepath.Abs(mcptest.ServerBinary(t, "./cmd/mcp-openapi-lint"))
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
