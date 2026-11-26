package openapilint

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

// fixturePath is the planted pet store document the upstream suite lints.
func fixturePath(t *testing.T) string {
	t.Helper()
	return filepath.Join("test", "fixtures", "petstore.yaml")
}

// TestListsTheFourTools ports "lists the four tools".
func TestListsTheFourTools(t *testing.T) {
	client := mcptest.New(t, NewServer())
	defer client.Close()
	tools := client.ListTools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	sortStrings(names)
	want := []string{"explain_rule", "get_operation", "lint_openapi", "list_operations"}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("listTools names: got %v, want %v", names, want)
		}
	}
	if name, _ := client.Initialize()["name"].(string); name != ServerName {
		t.Fatalf("serverInfo.name: got %q, want %q", name, ServerName)
	}
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

// TestLintOpenapiFindsThePlantedProblemsInTheYamlFixture ports
// "lint_openapi finds the planted problems in the YAML fixture".
func TestLintOpenapiFindsThePlantedProblemsInTheYamlFixture(t *testing.T) {
	client := mcptest.New(t, NewServer())
	defer client.Close()
	fixture := fixturePath(t)
	r := parse(t, client.CallTool("lint_openapi", map[string]any{"path": fixture}))
	if r["openapi"] != "3.0.3" {
		t.Fatalf("lint_openapi openapi: got %v, want 3.0.3", r["openapi"])
	}
	if r["title"] != "Pet Store" {
		t.Fatalf("lint_openapi title: got %v, want Pet Store", r["title"])
	}
	if r["operations"] != float64(5) {
		t.Fatalf("lint_openapi operations: got %v, want 5", r["operations"])
	}
	rules := []string{}
	for _, f := range r["findings"].([]any) {
		rules = append(rules, f.(map[string]any)["rule"].(string))
	}
	for _, expected := range []string{
		"server-http", "unused-security-scheme", "operation-public", "security-scheme-undefined",
		"duplicate-operation-id", "operation-no-success-response", "deprecated-operation", "tag-undefined",
		"parameter-no-description", "operation-no-description", "operation-no-operation-id",
		"path-parameter-undefined", "operation-no-responses",
	} {
		if !contains(rules, expected) {
			t.Fatalf("lint_openapi findings: %v lacks rule %s", rules, expected)
		}
	}
	if contains(rules, "path-unversioned") {
		t.Fatalf("lint_openapi findings: %v must not hold path-unversioned, the server URL is versioned", rules)
	}
	if contains(rules, "no-security-schemes") {
		t.Fatalf("lint_openapi findings: %v must not hold no-security-schemes", rules)
	}
	if contains(rules, "operation-no-security") {
		t.Fatalf("lint_openapi findings: %v must not hold operation-no-security, global security applies", rules)
	}
	first := r["findings"].([]any)[0].(map[string]any)
	if first["severity"] != "error" {
		t.Fatalf("lint_openapi findings[0].severity: got %v, want error", first["severity"])
	}
	var dup map[string]any
	for _, f := range r["findings"].([]any) {
		if f.(map[string]any)["rule"] == "duplicate-operation-id" {
			dup = f.(map[string]any)
		}
	}
	if dup == nil {
		t.Fatalf("lint_openapi findings: %v lacks duplicate-operation-id", rules)
	}
	if dup["path"] != "/paths/~1pets~1{petId}/delete" {
		t.Fatalf("lint_openapi duplicate path: got %v, want /paths/~1pets~1{petId}/delete", dup["path"])
	}
	if !strings.Contains(dup["message"].(string), "GET /pets") {
		t.Fatalf("lint_openapi duplicate message: got %q, want it to mention GET /pets", dup["message"])
	}
	ignored := parse(t, client.CallTool("lint_openapi", map[string]any{
		"path": fixture, "ignore": []string{"parameter-no-description", "tag-undefined"},
	}))
	for _, f := range ignored["findings"].([]any) {
		if f.(map[string]any)["rule"] == "parameter-no-description" {
			t.Fatalf("lint_openapi ignored findings still hold parameter-no-description: %v", ignored["findings"])
		}
	}
	wantCount := len(r["findings"].([]any)) - countRules(rules, "parameter-no-description") - countRules(rules, "tag-undefined")
	if len(ignored["findings"].([]any)) != wantCount {
		t.Fatalf("lint_openapi ignored findings: got %d, want %d", len(ignored["findings"].([]any)), wantCount)
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func countRules(values []string, want string) int {
	count := 0
	for _, value := range values {
		if value == want {
			count++
		}
	}
	return count
}
