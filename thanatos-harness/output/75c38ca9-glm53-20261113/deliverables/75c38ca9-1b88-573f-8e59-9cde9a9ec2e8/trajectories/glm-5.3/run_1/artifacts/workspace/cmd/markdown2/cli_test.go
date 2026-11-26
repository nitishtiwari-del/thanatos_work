// Command-line regression tests, mirroring test/test_cli.py of the original
// suite.
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var source = "<!-- -*- markdown-extras: header-ids -*- -->\n# Heading\n"

// buildBinary builds the command once for the test run.
func buildBinary(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "markdown2")
	out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	_ = exe
	return bin
}

func runCLI(t *testing.T, bin, args string, text string) string {
	t.Helper()
	cmd := exec.Command(bin, splitArgs(args)...)
	if text != "" {
		cmd.Stdin = strings.NewReader(text)
	}
	var stdout strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("running %q: %v", args, err)
	}
	return stdout.String()
}

func TestCLIBuilt(t *testing.T) { buildBinary(t) }

// splitArgs splits an argument string on shell-like spaces; none of the CLI
// tests need quoting.
func splitArgs(s string) []string {
	var args []string
	for _, f := range strings.Fields(s) {
		args = append(args, f)
	}
	return args
}

func TestFileVarsFromStdin(t *testing.T) {
	bin := buildBinary(t)
	html := runCLI(t, bin, "--use-file-vars", source)
	if !strings.Contains(html, `<h1 id="heading">Heading</h1>`) {
		t.Errorf("--use-file-vars on stdin: got %q, want a header id", html)
	}
}

func TestFileVarsBeforePath(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "input.md")
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	html := runCLI(t, bin, "--use-file-vars "+path, "")
	if !strings.Contains(html, `<h1 id="heading">Heading</h1>`) {
		t.Errorf("--use-file-vars before path: got %q, want a header id", html)
	}
}

func TestFileVarsAfterPath(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "input.md")
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	html := runCLI(t, bin, path+" --use-file-vars", "")
	if !strings.Contains(html, `<h1 id="heading">Heading</h1>`) {
		t.Errorf("--use-file-vars after path: got %q, want a header id", html)
	}
}

func TestFileVarsWithMultiplePaths(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	var paths []string
	for _, name := range []string{"first.md", "second.md"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	html := runCLI(t, bin, "--use-file-vars "+strings.Join(paths, " "), "")
	if got := strings.Count(html, `<h1 id="heading">Heading</h1>`); got != 2 {
		t.Errorf("--use-file-vars with two paths: got %d converted headings, want 2", got)
	}
}

func TestFileVarsWithOutputOption(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	output := filepath.Join(dir, "output.html")
	stdout := runCLI(t, bin, "--use-file-vars --output "+output, source)
	if stdout != "" {
		t.Errorf("--output: stdout was %q, want empty", stdout)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if !strings.Contains(string(data), `<h1 id="heading">Heading</h1>`) {
		t.Errorf("--output: wrote %q, want a header id", data)
	}
}

func TestFileVarsAreDisabledByDefault(t *testing.T) {
	bin := buildBinary(t)
	html := runCLI(t, bin, "", source)
	if !strings.Contains(html, "<h1>Heading</h1>") {
		t.Errorf("plain run: got %q, want a plain header", html)
	}
	if strings.Contains(html, `id="heading"`) {
		t.Errorf("plain run: got %q, want no header id", html)
	}
}
