package openapilint

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

func parse(t *testing.T, r mcptest.CallResult) map[string]any {
	t.Helper()
	out := map[string]any{}
	if err := json.Unmarshal([]byte(r.Text), &out); err != nil {
		t.Fatalf("parsing tool result %q: %v", r.Text, err)
	}
	return out
}

// TestLintOpenapiHandlesInlineJsonObjectsSwaggerAndBadInput ports
// "lint_openapi handles inline JSON, objects, Swagger 2 and bad input".
func TestLintOpenapiHandlesInlineJsonObjectsSwaggerAndBadInput(t *testing.T) {
	client := mcptest.New(t, NewServer())
	defer client.Close()
	fixture := fixturePath(t)
	minimal := parse(t, client.CallTool("lint_openapi", map[string]any{"document": map[string]any{
		"openapi": "3.1.0",
		"info":    map[string]any{"title": "x", "version": "1"},
		"paths": map[string]any{"/things": map[string]any{"get": map[string]any{
			"responses": map[string]any{"200": map[string]any{"description": "ok"}},
		}}},
	}}))
	var minimalRules []string
	for _, f := range minimal["findings"].([]any) {
		minimalRules = append(minimalRules, f.(map[string]any)["rule"].(string))
	}
	for _, expected := range []string{
		"info-description", "no-security-schemes", "operation-no-security",
		"operation-no-operation-id", "operation-no-description", "path-unversioned",
	} {
		if !contains(minimalRules, expected) {
			t.Fatalf("lint_openapi minimal findings: %v lacks rule %s", minimalRules, expected)
		}
	}
	swagger := parse(t, client.CallTool("lint_openapi", map[string]any{
		"document": `{"swagger":"2.0","info":{},"paths":{}}`,
	}))
	first := swagger["findings"].([]any)[0].(map[string]any)
	if first["rule"] != "openapi-version" {
		t.Fatalf("lint_openapi swagger findings[0].rule: got %v, want openapi-version", first["rule"])
	}
	if !strings.Contains(first["message"].(string), "Swagger 2.0") {
		t.Fatalf("lint_openapi swagger message: got %q, want it to mention Swagger 2.0", first["message"])
	}
	if both := client.CallTool("lint_openapi", map[string]any{"path": fixture, "document": "{}"}); !both.IsError {
		t.Fatalf("lint_openapi with both path and document: got a success result, want isError")
	}
	if neither := client.CallTool("lint_openapi", map[string]any{}); !neither.IsError {
		t.Fatalf("lint_openapi with no source: got a success result, want isError")
	}
	if missing := client.CallTool("lint_openapi", map[string]any{"path": "/nonexistent/openapi.yaml"}); !missing.IsError {
		t.Fatalf("lint_openapi with a missing path: got a success result, want isError")
	}
	if badYaml := client.CallTool("lint_openapi", map[string]any{"document": "openapi: [unclosed"}); !badYaml.IsError {
		t.Fatalf("lint_openapi with malformed YAML: got a success result, want isError")
	}
	if list := client.CallTool("lint_openapi", map[string]any{"document": "- a\n- b"}); !list.IsError {
		t.Fatalf("lint_openapi with a top-level list: got a success result, want isError")
	}
	if _, err := ParseDocument("{ not json"); err == nil || !strings.Contains(err.Error(), "not valid JSON") {
		t.Fatalf("ParseDocument with malformed JSON: got %v, want an error mentioning not valid JSON", err)
	}
}
