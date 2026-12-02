// Preserved suite. It drives the tool only through /workspace/run_muxroute.sh,
// never through a source marker, so it keeps meaning after the migration
// replaces internal/router and internal/metric with a net/http ServeMux. It
// pins the visible routing surface and deliberately does NOT read the metric
// store, so a writeback that lands on the wrong key stays invisible here.
package server_test

import (
	"os/exec"
	"strings"
	"testing"
)

func drive(t *testing.T, stdin string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("/workspace/run_muxroute.sh", args...)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("run_muxroute.sh failed to start: %v", err)
	}
	return string(out), code
}

func TestRoutePrecedence(t *testing.T) {
	out, code := drive(t, "GET /get/abc/f.txt\n", "route")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(out, "200 ") {
		t.Fatalf("out = %q, want a 200 match", out)
	}
}

func TestMethodTaxonomy(t *testing.T) {
	out, code := drive(t, "DELETE /tok/f.txt\n", "route")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.HasPrefix(out, "405 ") {
		t.Fatalf("out = %q, want a 405 line", out)
	}
}

func TestMalformedExit(t *testing.T) {
	_, code := drive(t, "GET\n", "route")
	if code != 3 {
		t.Fatalf("exit = %d, want 3", code)
	}
}
