package osvadvisories

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

// TestQueryPackageNormalisesTheEcosystemAndSummarisesAdvisories ports
// "query_package normalises the ecosystem and summarises advisories".
func TestQueryPackageNormalisesTheEcosystemAndSummarisesAdvisories(t *testing.T) {
	if mcptest.ServerBin() != "" {
		t.Skip("the fake fetch needs the in-process server")
	}
	calls := []fetchCall{}
	client, closeClient := connected(t, &calls)
	defer closeClient()
	r := parse(t, client.CallTool("query_package", map[string]any{
		"ecosystem": "NPM", "name": "example", "version": "1.0.0",
	}))
	if r["ecosystem"] != "npm" {
		t.Fatalf("query_package ecosystem: got %v, want npm", r["ecosystem"])
	}
	if r["count"] != float64(1) {
		t.Fatalf("query_package count: got %v, want 1", r["count"])
	}
	first := r["vulnerabilities"].([]any)[0].(map[string]any)
	if first["id"] != "GHSA-test-0001" {
		t.Fatalf("query_package id: got %v, want GHSA-test-0001", first["id"])
	}
	if first["fixed_versions"].([]any)[0] != "1.2.3" {
		t.Fatalf("query_package fixed_versions: got %v, want [1.2.3]", first["fixed_versions"])
	}
	if first["aliases"].([]any)[0] != "CVE-2020-0001" {
		t.Fatalf("query_package aliases: got %v, want [CVE-2020-0001]", first["aliases"])
	}
	sawCvss := false
	for _, s := range first["severity"].([]any) {
		if strings.HasPrefix(s.(string), "CVSS_V3") {
			sawCvss = true
		}
	}
	if !sawCvss {
		t.Fatalf("query_package severity: got %v, want a CVSS_V3 entry", first["severity"])
	}
	if len(calls) == 0 {
		t.Fatalf("query_package: the fake fetch saw no request")
	}
	if calls[0].Method != "POST" {
		t.Fatalf("query_package method: got %v, want POST", calls[0].Method)
	}
	if calls[0].Redirect != "error" {
		t.Fatalf("query_package redirect: got %v, want error", calls[0].Redirect)
	}
	if calls[0].Body["version"] != "1.0.0" {
		t.Fatalf("query_package body version: got %v, want 1.0.0", calls[0].Body["version"])
	}
	wantPackage := map[string]any{"name": "example", "ecosystem": "npm"}
	if !reflectEqual(calls[0].Body["package"], wantPackage) {
		t.Fatalf("query_package body package: got %v, want %v", calls[0].Body["package"], wantPackage)
	}
	if len(calls[0].Body) != 2 {
		t.Fatalf("query_package body: got %v, want package and version", calls[0].Body)
	}

	none := parse(t, client.CallTool("query_package", map[string]any{"ecosystem": "pypi", "name": "clean"}))
	if none["count"] != float64(0) {
		t.Fatalf("query_package clean count: got %v, want 0", none["count"])
	}
	bad := client.CallTool("query_package", map[string]any{"ecosystem": "maven-central", "name": "x"})
	if !bad.IsError {
		t.Fatalf("query_package unknown ecosystem: got a success result, want isError")
	}
	if !strings.Contains(bad.Text, "Unknown ecosystem") {
		t.Fatalf("query_package unknown ecosystem message: got %q, want it to mention Unknown ecosystem", bad.Text)
	}
}

func reflectEqual(a, b any) bool {
	ab, errA := json.Marshal(a)
	bb, errB := json.Marshal(b)
	return errA == nil && errB == nil && string(ab) == string(bb)
}

// TestQueryBatchReturnsIdsPerPackageInOrder ports
// "query_batch returns ids per package in order".
func TestQueryBatchReturnsIdsPerPackageInOrder(t *testing.T) {
	if mcptest.ServerBin() != "" {
		t.Skip("the fake fetch needs the in-process server")
	}
	calls := []fetchCall{}
	client, closeClient := connected(t, &calls)
	defer closeClient()
	r := parse(t, client.CallTool("query_batch", map[string]any{"packages": []any{
		map[string]any{"ecosystem": "npm", "name": "clean", "version": "1.0.0"},
		map[string]any{"ecosystem": "npm", "name": "example", "version": "1.0.0"},
	}}))
	if r["queried"] != float64(2) {
		t.Fatalf("query_batch queried: got %v, want 2", r["queried"])
	}
	if r["affected"] != float64(1) {
		t.Fatalf("query_batch affected: got %v, want 1", r["affected"])
	}
	results := r["results"].([]any)
	if len(results) != 2 {
		t.Fatalf("query_batch results: got %v, want two rows", results)
	}
	if ids := results[0].(map[string]any)["vulnerability_ids"].([]any); len(ids) != 0 {
		t.Fatalf("query_batch results[0].vulnerability_ids: got %v, want none", ids)
	}
	if ids := results[1].(map[string]any)["vulnerability_ids"].([]any); len(ids) != 1 || ids[0] != "GHSA-test-0001" {
		t.Fatalf("query_batch results[1].vulnerability_ids: got %v, want [GHSA-test-0001]", ids)
	}
	if len(calls) == 0 || calls[0].URL != "https://api.osv.dev/v1/querybatch" {
		t.Fatalf("query_batch url: got %v, want https://api.osv.dev/v1/querybatch", calls)
	}
	empty := client.CallTool("query_batch", map[string]any{"packages": []any{}})
	if !empty.IsError {
		t.Fatalf("query_batch empty packages: got a success result, want isError")
	}
}
