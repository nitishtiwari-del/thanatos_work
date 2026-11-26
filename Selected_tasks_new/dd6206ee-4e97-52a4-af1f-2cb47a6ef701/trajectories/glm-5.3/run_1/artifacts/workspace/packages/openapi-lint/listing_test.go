package openapilint

import (
	"encoding/json"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"os"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

// TestListOperationsReportsEffectiveSecurityAndFilters ports
// "list_operations reports effective security and filters".
func TestListOperationsReportsEffectiveSecurityAndFilters(t *testing.T) {
	client := mcptest.New(t, NewServer())
	defer client.Close()
	fixture := fixturePath(t)
	text, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatalf("reading the fixture: %v", err)
	}
	r := parse(t, client.CallTool("list_operations", map[string]any{"document": string(text)}))
	if r["count"] != float64(5) {
		t.Fatalf("list_operations count: got %v, want 5", r["count"])
	}
	byPath := map[string]map[string]any{}
	for _, item := range r["operations"].([]any) {
		op := item.(map[string]any)
		byPath[op["method"].(string)+" "+op["path"].(string)] = op
	}
	if got, want := byPath["GET /pets"]["security"], [][]string{{"bearer"}}; !equalJSON(got, want) {
		t.Fatalf("list_operations GET /pets security: got %v, want %v", got, want)
	}
	if byPath["POST /pets"]["security"] != "public" {
		t.Fatalf("list_operations POST /pets security: got %v, want public", byPath["POST /pets"]["security"])
	}
	if got, want := byPath["POST /pets"]["request_body"], []string{"application/json"}; !equalJSON(got, want) {
		t.Fatalf("list_operations POST /pets request_body: got %v, want %v", got, want)
	}
	if got, want := byPath["GET /pets/{petId}"]["parameters"], []map[string]any{{"name": "petId", "in": "path", "required": true}}; !equalJSON(got, want) {
		t.Fatalf("list_operations GET /pets/{petId} parameters: got %v, want %v", got, want)
	}
	if got, want := byPath["GET /pets/{petId}"]["responses"], []string{"200", "404"}; !equalJSON(got, want) {
		t.Fatalf("list_operations GET /pets/{petId} responses: got %v, want %v", got, want)
	}
	if byPath["DELETE /pets/{petId}"]["deprecated"] != true {
		t.Fatalf("list_operations DELETE /pets/{petId} deprecated: got %v, want true", byPath["DELETE /pets/{petId}"]["deprecated"])
	}
	filtered := parse(t, client.CallTool("list_operations", map[string]any{"document": string(text), "tag": "pets"}))
	if filtered["count"] != float64(1) {
		t.Fatalf("list_operations tag filter count: got %v, want 1", filtered["count"])
	}
	prefixed := parse(t, client.CallTool("list_operations", map[string]any{
		"document": string(text), "path_prefix": "/owners", "method": "get",
	}))
	if prefixed["count"] != float64(1) {
		t.Fatalf("list_operations prefix filter count: got %v, want 1", prefixed["count"])
	}
	doc, parseErr := ParseDocument(`{"openapi":"3.0.0","info":{},"paths":{"/a":{"get":{"responses":{"200":{"description":"x"}}}}}}`)
	if parseErr != nil {
		t.Fatalf("ParseDocument: %v", parseErr)
	}
	none := Lint(doc.(*jsval.Obj), ListOptions{})
	if !findRule(none, "operation-no-security") {
		t.Fatalf("lint findings: got %v, want an operation-no-security entry", findings(none))
	}
}

func findings(fs []Finding) []string {
	out := []string{}
	for _, f := range fs {
		out = append(out, f.Rule)
	}
	return out
}

func findRule(fs []Finding, rule string) bool {
	for _, f := range fs {
		if f.Rule == rule {
			return true
		}
	}
	return false
}

func equalJSON(got, want any) bool {
	g, err := json.Marshal(got)
	if err != nil {
		return false
	}
	w, err := json.Marshal(want)
	if err != nil {
		return false
	}
	return string(g) == string(w)
}

// TestGetOperationResolvesReferencesAndExplainRuleDocumentsRules ports
// "get_operation resolves references and explain_rule documents rules".
func TestGetOperationResolvesReferencesAndExplainRuleDocumentsRules(t *testing.T) {
	client := mcptest.New(t, NewServer())
	defer client.Close()
	fixture := fixturePath(t)
	byID := parse(t, client.CallTool("get_operation", map[string]any{"path": fixture, "operation_id": "getPet"}))
	if byID["method"] != "GET" {
		t.Fatalf("get_operation method: got %v, want GET", byID["method"])
	}
	operation := byID["operation"].(map[string]any)
	if operation["parameters"].([]any)[0].(map[string]any)["name"] != "petId" {
		t.Fatalf("get_operation parameters[0].name: got %v, want petId", operation["parameters"].([]any)[0])
	}
	res := operation["responses"].(map[string]any)
	if res["404"].(map[string]any)["description"] != "Not found." {
		t.Fatalf("get_operation responses[404].description: got %v, want Not found.", res["404"])
	}
	if got, want := byID["effective_security"], []map[string]any{{"bearer": []any{}}}; !equalJSON(got, want) {
		t.Fatalf("get_operation effective_security: got %v, want %v", got, want)
	}
	byPath := parse(t, client.CallTool("get_operation", map[string]any{
		"path": fixture, "method": "post", "operation_path": "/pets",
	}))
	if byPath["operation"].(map[string]any)["operationId"] != "createPet" {
		t.Fatalf("get_operation by path operationId: got %v, want createPet", byPath["operation"].(map[string]any)["operationId"])
	}
	if missing := client.CallTool("get_operation", map[string]any{"path": fixture, "operation_id": "nope"}); !missing.IsError {
		t.Fatalf("get_operation with an unknown id: got a success result, want isError")
	}
	if incomplete := client.CallTool("get_operation", map[string]any{"path": fixture, "method": "get"}); !incomplete.IsError {
		t.Fatalf("get_operation with only a method: got a success result, want isError")
	}
	for _, rule := range RuleNames() {
		doc := parse(t, client.CallTool("explain_rule", map[string]any{"rule": rule}))
		if len(doc["description"].(string)) <= 20 {
			t.Fatalf("explain_rule %s description: got %v, want longer than 20 characters", rule, doc["description"])
		}
		if len(doc["fix"].(string)) <= 10 {
			t.Fatalf("explain_rule %s fix: got %v, want longer than 10 characters", rule, doc["fix"])
		}
	}
	if bad := client.CallTool("explain_rule", map[string]any{"rule": "no-such-rule"}); !bad.IsError {
		t.Fatalf("explain_rule with an unknown rule: got a success result, want isError")
	}
}
