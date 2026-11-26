package osvadvisories

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

// TestScanLockfileParsesAPackageLockJsonFromDiskAndARequirementsTxtFromContent
// ports "scan_lockfile parses a package-lock.json from disk and a
// requirements.txt from content".
func TestScanLockfileParsesAPackageLockJsonFromDiskAndARequirementsTxtFromContent(t *testing.T) {
	if mcptest.ServerBin() != "" {
		t.Skip("the fake fetch needs the in-process server")
	}
	calls := []fetchCall{}
	client, closeClient := connected(t, &calls)
	defer closeClient()
	dir := t.TempDir()
	lock := filepath.Join(dir, "package-lock.json")
	lockContent := `{"name":"app","lockfileVersion":3,"packages":{"":{"name":"app"},"node_modules/lodash":{"version":"4.17.20"},"node_modules/a/node_modules/b":{"version":"2.0.0"},"packages/ws":{"link":true}}}`
	if err := os.WriteFile(lock, []byte(lockContent), 0o600); err != nil {
		t.Fatalf("writing the lockfile: %v", err)
	}
	r := parse(t, client.CallTool("scan_lockfile", map[string]any{"path": lock, "include_details": true}))
	if r["format"] != "package-lock" {
		t.Fatalf("scan_lockfile format: got %v, want package-lock", r["format"])
	}
	if r["packages"] != float64(2) {
		t.Fatalf("scan_lockfile packages: got %v, want 2", r["packages"])
	}
	if r["affected_packages"] != float64(1) {
		t.Fatalf("scan_lockfile affected_packages: got %v, want 1", r["affected_packages"])
	}
	if affected := r["affected"].([]any); affected[0].(map[string]any)["name"] != "lodash" {
		t.Fatalf("scan_lockfile affected[0].name: got %v, want lodash", affected[0])
	}
	if details := r["details"].([]any); details[0].(map[string]any)["id"] != "GHSA-test-0001" {
		t.Fatalf("scan_lockfile details[0].id: got %v, want GHSA-test-0001", details[0])
	}
	skipped := r["skipped"].([]any)
	if len(skipped) != 1 || skipped[0].(map[string]any)["entry"] != "packages/ws" || skipped[0].(map[string]any)["reason"] != "workspace link" {
		t.Fatalf("scan_lockfile skipped: got %v, want packages/ws as a workspace link", skipped)
	}

	req := parse(t, client.CallTool("scan_lockfile", map[string]any{
		"content":  "# deps\nrequests==2.31.0\nflask>=2.0\nexample[extra]==1.0 ; python_version<'3'\n-r other.txt\n",
		"filename": "requirements.txt",
	}))
	if req["format"] != "requirements" {
		t.Fatalf("scan_lockfile requirements format: got %v, want requirements", req["format"])
	}
	if req["packages"] != float64(2) {
		t.Fatalf("scan_lockfile requirements packages: got %v, want 2", req["packages"])
	}
	if len(req["skipped"].([]any)) != 2 {
		t.Fatalf("scan_lockfile requirements skipped: got %v, want two entries", req["skipped"])
	}
	if req["affected_packages"] != float64(1) {
		t.Fatalf("scan_lockfile requirements affected_packages: got %v, want 1", req["affected_packages"])
	}

	both := client.CallTool("scan_lockfile", map[string]any{"content": "x", "path": lock})
	if !both.IsError {
		t.Fatalf("scan_lockfile both path and content: got a success result, want isError")
	}
	missing := client.CallTool("scan_lockfile", map[string]any{"path": filepath.Join(dir, "nope.lock")})
	if !missing.IsError {
		t.Fatalf("scan_lockfile missing path: got a success result, want isError")
	}
}

// TestGetVulnerabilityReturnsTheRecordOrAClearError ports
// "get_vulnerability returns the record or a clear error".
func TestGetVulnerabilityReturnsTheRecordOrAClearError(t *testing.T) {
	if mcptest.ServerBin() != "" {
		t.Skip("the fake fetch needs the in-process server")
	}
	calls := []fetchCall{}
	client, closeClient := connected(t, &calls)
	defer closeClient()
	r := parse(t, client.CallTool("get_vulnerability", map[string]any{"id": "GHSA-test-0001"}))
	if r["summary"].(map[string]any)["id"] != "GHSA-test-0001" {
		t.Fatalf("get_vulnerability summary.id: got %v, want GHSA-test-0001", r["summary"])
	}
	if r["record"].(map[string]any)["summary"] != "Prototype pollution in example" {
		t.Fatalf("get_vulnerability record.summary: got %v, want the advisory's summary", r["record"])
	}
	missing := client.CallTool("get_vulnerability", map[string]any{"id": "GHSA-nope"})
	if !missing.IsError {
		t.Fatalf("get_vulnerability unknown id: got a success result, want isError")
	}
	invalid := client.CallTool("get_vulnerability", map[string]any{"id": "../x"})
	if !invalid.IsError {
		t.Fatalf("get_vulnerability invalid id: got a success result, want isError")
	}
}

// TestStartsOnStdioWhenRunThroughASymlinkedBin ports
// "starts on stdio when run through a symlinked bin".
func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	bin := mcptest.ServerBin()
	if bin == "" {
		bin = mcptest.BuildServerBinary(t, "osv-advisories")
	}
	info := mcptest.SymlinkRun(t, bin)
	if name, _ := info["name"].(string); name != ServerName {
		t.Fatalf("initialize through symlinked bin: serverInfo.name = %q, want %q", name, ServerName)
	}
}
