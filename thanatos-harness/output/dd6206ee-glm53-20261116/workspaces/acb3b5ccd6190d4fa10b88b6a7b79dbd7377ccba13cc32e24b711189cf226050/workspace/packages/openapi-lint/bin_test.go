package openapilint

import (
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

// TestStartsOnStdioWhenRunThroughASymlinkedBin ports
// "starts on stdio when run through a symlinked bin".
func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	bin := mcptest.ServerBin()
	if bin == "" {
		bin = mcptest.BuildServerBinary(t, "openapi-lint")
	}
	info := mcptest.SymlinkRun(t, bin)
	if name, _ := info["name"].(string); name != ServerName {
		t.Fatalf("initialize through symlinked bin: serverInfo.name = %q, want %q", name, ServerName)
	}
}
