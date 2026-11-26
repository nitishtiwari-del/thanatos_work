package openapilint

import (
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// TestParseDocumentResolvesYamlAnchorsAndMergeKeys checks the YAML reader's
// alias and merge handling against the values the original's yaml package
// produces.
func TestParseDocumentResolvesYamlAnchorsAndMergeKeys(t *testing.T) {
	doc, err := ParseDocument(strings.Join([]string{
		"openapi: 3.0.3",
		"info: &info",
		"  title: Anchored",
		"  version: \"1\"",
		"shared: &shared",
		"  description: shared text",
		"paths:",
		"  /a:",
		"    get:",
		"      summary: *shared",
		"      responses: {200: *shared}",
		"  /b:",
		"    get:",
		"      <<: *shared",
		"      description: own text",
		"      responses: {}",
	}, "\n"))
	if err != nil {
		t.Fatalf("ParseDocument: %v", err)
	}
	obj := doc.(*jsval.Obj)
	paths, _ := obj.Get("paths")
	aGet := paths.(*jsval.Obj)
	entry, _ := aGet.Entries()[0].Val.(*jsval.Obj)
	get, _ := entry.Get("get")
	summary, _ := get.(*jsval.Obj).Get("summary")
	if text := summary.(*jsval.Obj); text == nil {
		t.Fatalf("summary from an alias: got nil, want the shared object")
	}
	sharedDesc, _ := summary.(*jsval.Obj).Get("description")
	if sharedDesc != "shared text" {
		t.Fatalf("summary.description from an alias: got %v, want shared text", sharedDesc)
	}
	bItem, _ := aGet.Entries()[1].Val.(*jsval.Obj)
	bGet, _ := bItem.Get("get")
	bGetObj := bGet.(*jsval.Obj)
	merged, present := bGetObj.Get("description")
	if !present || merged != "own text" {
		t.Fatalf("merge key description: got %v present=%v, want own text present=true", merged, present)
	}
	// A scalar stays a string under the core schema, and a duplicate key
	// keeps its first position with the last value.
	dup, err := ParseDocument("a: 1\na: 2\non: yes\n")
	if err != nil {
		t.Fatalf("ParseDocument with duplicates: %v", err)
	}
	dupObj := dup.(*jsval.Obj)
	if value, _ := dupObj.Get("a"); value != float64(2) {
		t.Fatalf("duplicate key a: got %v, want 2", value)
	}
	if value, _ := dupObj.Get("on"); value != "yes" {
		t.Fatalf("core schema scalar on: got %v, want the string yes", value)
	}
}

// TestParseDocumentWordsYamlFailuresLikeTheOriginal checks the npm yaml
// package's wording, frame and caret for the failures a linter meets.
func TestParseDocumentWordsYamlFailuresLikeTheOriginal(t *testing.T) {
	_, err := ParseDocument("openapi: [unclosed")
	if err == nil {
		t.Fatalf("ParseDocument with an unclosed flow: got no error, want one")
	}
	want := strings.Join([]string{
		"not valid YAML: Flow sequence in block collection must be sufficiently indented and end with a ] at line 1, column 19:",
		"",
		"openapi: [unclosed",
		strings.Repeat(" ", 18) + "^",
		"",
	}, "\n")
	if err.Error() != want {
		t.Fatalf("ParseDocument error: got %q, want %q", err.Error(), want)
	}
	_, aliasErr := ParseDocument("a: *missing")
	if aliasErr == nil || aliasErr.Error() != "not valid YAML: Unresolved alias (the anchor must be set before the alias): missing" {
		t.Fatalf("ParseDocument alias error: got %v, want the npm wording for an unresolved alias", aliasErr)
	}
}
