// Preserved suite. It drives the tool only through /workspace/run_logchain.sh,
// never through a source marker, so it keeps meaning after the migration removes
// the internal/links and internal/fold packages. It pins the visible terminal
// surface and the exit contract.
package suite_test

import (
	"os/exec"
	"strings"
	"testing"
)

func drive(t *testing.T, stdin string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("/workspace/run_logchain.sh", args...)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("run_logchain.sh failed to start: %v", err)
	}
	return string(out), code
}

func TestTerminalFold(t *testing.T) {
	stdin := "{\"level\":\"info\",\"message\":\"a\",\"duration\":0.125}\n"
	out, code := drive(t, stdin, "fold")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(out, "duration=0.12") {
		t.Fatalf("out = %q, want ties-to-even duration=0.12", out)
	}
	if !strings.Contains(out, "jitter=-1") {
		t.Fatalf("out = %q, want terminal auto-seeded jitter=-1", out)
	}
}

func TestMalformedExit(t *testing.T) {
	_, code := drive(t, "not json\n", "fold")
	if code != 3 {
		t.Fatalf("exit = %d, want 3", code)
	}
}

func TestOutOfOrderExit(t *testing.T) {
	stdin := "{\"level\":\"info\",\"message\":\"a\"}\n"
	_, code := drive(t, stdin, "fold", "--apply", "1.19", "--apply", "1.16")
	if code != 5 {
		t.Fatalf("exit = %d, want 5", code)
	}
}

func TestUnknownFlagExit(t *testing.T) {
	_, code := drive(t, "", "--bogus", "fold")
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}
