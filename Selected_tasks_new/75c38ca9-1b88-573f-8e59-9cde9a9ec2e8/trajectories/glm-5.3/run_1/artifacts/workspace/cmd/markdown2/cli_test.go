// Regression tests for the markdown2 command line interface, ported from
// test/test_cli.py.
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const fileVarsSource = "<!-- -*- markdown-extras: header-ids -*- -->\n# Heading\n"

var cliBinary string

// TestMain builds the command once so the tests can run it as a subprocess.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "markdown2-cli")
	if err != nil {
		os.Stderr.WriteString("building cli: " + err.Error() + "\n")
		os.Exit(1)
	}
	defer os.RemoveAll(dir)
	bin := filepath.Join(dir, "markdown2")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		os.Stderr.WriteString("building cli: " + err.Error() + "\n")
		os.Exit(1)
	}
	cliBinary = bin
	os.Exit(m.Run())
}

// runCLI runs the built binary and returns its exit status and stdout.
func runCLI(t *testing.T, stdin string, args ...string) (int, string) {
	t.Helper()
	cmd := exec.Command(cliBinary, args...)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode(), string(out)
		}
		t.Fatalf("running %s: %v", cliBinary, err)
	}
	return 0, string(out)
}

func TestFileVarsFromStdin(t *testing.T) {
	rc, html := runCLI(t, fileVarsSource, "--use-file-vars")
	if rc != 0 {
		t.Fatalf("exit status %d", rc)
	}
	if !strings.Contains(html, `<h1 id="heading">Heading</h1>`) {
		t.Errorf("got %q, want a heading with an id attribute", html)
	}
}

func TestFileVarsBeforePath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "input.md")
	if err := os.WriteFile(path, []byte(fileVarsSource), 0644); err != nil {
		t.Fatal(err)
	}
	rc, html := runCLI(t, "", "--use-file-vars", path)
	if rc != 0 {
		t.Fatalf("exit status %d", rc)
	}
	if !strings.Contains(html, `<h1 id="heading">Heading</h1>`) {
		t.Errorf("got %q, want a heading with an id attribute", html)
	}
}

func TestFileVarsAfterPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "input.md")
	if err := os.WriteFile(path, []byte(fileVarsSource), 0644); err != nil {
		t.Fatal(err)
	}
	rc, html := runCLI(t, "", path, "--use-file-vars")
	if rc != 0 {
		t.Fatalf("exit status %d", rc)
	}
	if !strings.Contains(html, `<h1 id="heading">Heading</h1>`) {
		t.Errorf("got %q, want a heading with an id attribute", html)
	}
}

func TestFileVarsWithMultiplePaths(t *testing.T) {
	dir := t.TempDir()
	var paths []string
	for _, name := range []string{"first.md", "second.md"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(fileVarsSource), 0644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	rc, html := runCLI(t, "", append([]string{"--use-file-vars"}, paths...)...)
	if rc != 0 {
		t.Fatalf("exit status %d", rc)
	}
	if n := strings.Count(html, `<h1 id="heading">Heading</h1>`); n != 2 {
		t.Errorf("got %d heading ids in %q, want 2", n, html)
	}
}

func TestFileVarsWithOutputOption(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "output.html")
	rc, stdout := runCLI(t, fileVarsSource, "--use-file-vars", "--output", output)
	if rc != 0 {
		t.Fatalf("exit status %d", rc)
	}
	if stdout != "" {
		t.Errorf("stdout is %q, want it empty", stdout)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `<h1 id="heading">Heading</h1>`) {
		t.Errorf("output file has %q, want a heading with an id attribute", data)
	}
}

func TestFileVarsAreDisabledByDefault(t *testing.T) {
	rc, html := runCLI(t, fileVarsSource)
	if rc != 0 {
		t.Fatalf("exit status %d", rc)
	}
	if !strings.Contains(html, "<h1>Heading</h1>") {
		t.Errorf("got %q, want a plain heading", html)
	}
	if strings.Contains(html, `id="heading"`) {
		t.Errorf("got %q, want no id attribute", html)
	}
}
