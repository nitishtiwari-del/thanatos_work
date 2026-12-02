package tests

// Preserved suite. It drives the tool only through /workspace/realworld.sh,
// never through a declared source marker, so it keeps meaning after the
// migration replaces the Gin tree with the Echo port. It is a Go test that
// shells out to the entrypoint, so `go test ./...` runs it on both legs.

import (
	"os/exec"
	"strings"
	"testing"
)

func drive(t *testing.T, stdin string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("/workspace/realworld.sh", args...)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("drive failed: %v", err)
	}
	return string(out), code
}

func TestFeedPrecedence(t *testing.T) {
	out, code := drive(t, "GET /api/articles/feed\n", "request")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(out, "route=feed") || !strings.Contains(out, "status=401") {
		t.Fatalf("feed precedence wrong: %s", out)
	}
}

func TestTrailingSlashServed(t *testing.T) {
	out, _ := drive(t, "GET /api/articles/\n", "request")
	if !strings.Contains(out, "status=200") || !strings.Contains(out, "route=list") {
		t.Fatalf("trailing slash not served directly: %s", out)
	}
}

func TestMethodNotAllowedIs404(t *testing.T) {
	out, _ := drive(t, "PUT /api/articles\n", "request")
	if !strings.Contains(out, "status=404") {
		t.Fatalf("known path wrong method should be 404: %s", out)
	}
}

func TestLoginFailure401(t *testing.T) {
	out, _ := drive(t, "POST /api/users/login {\"user\":{\"email\":\"x@y.z\",\"password\":\"nope\"}}\n", "request")
	if !strings.Contains(out, "status=401") {
		t.Fatalf("login failure should be 401: %s", out)
	}
}

func TestIdempotentDelete(t *testing.T) {
	out, _ := drive(t, "DELETE /api/articles/ghost\n", "effect")
	if !strings.Contains(out, "deletes=1") {
		t.Fatalf("delete of missing slug should still issue a delete: %s", out)
	}
}
