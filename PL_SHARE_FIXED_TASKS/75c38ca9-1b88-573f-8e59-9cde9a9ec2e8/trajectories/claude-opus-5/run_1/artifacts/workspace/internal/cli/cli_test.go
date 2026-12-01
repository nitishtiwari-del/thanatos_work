package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fileVarsSource = "<!-- -*- markdown-extras: header-ids -*- -->\n# Heading\n"

// runCLI runs the tool and fails the test if it does not exit successfully.
func runCLI(t *testing.T, stdin string, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(args, strings.NewReader(stdin), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run(%q) = %d, want 0 (stderr: %s)", args, code, stderr.String())
	}
	return stdout.String()
}

func TestFileVarsFromStdin(t *testing.T) {
	html := runCLI(t, fileVarsSource, "--use-file-vars")
	if !strings.Contains(html, `<h1 id="heading">Heading</h1>`) {
		t.Errorf("stdout = %q, want it to contain the heading id", html)
	}
}

func TestFileVarsBeforePath(t *testing.T) {
	path := writeTemp(t, "input.md", fileVarsSource)
	html := runCLI(t, "", "--use-file-vars", path)
	if !strings.Contains(html, `<h1 id="heading">Heading</h1>`) {
		t.Errorf("stdout = %q, want it to contain the heading id", html)
	}
}

func TestFileVarsAfterPath(t *testing.T) {
	path := writeTemp(t, "input.md", fileVarsSource)
	html := runCLI(t, "", path, "--use-file-vars")
	if !strings.Contains(html, `<h1 id="heading">Heading</h1>`) {
		t.Errorf("stdout = %q, want it to contain the heading id", html)
	}
}

func TestFileVarsWithMultiplePaths(t *testing.T) {
	first := writeTemp(t, "first.md", fileVarsSource)
	second := writeTemp(t, "second.md", fileVarsSource)
	html := runCLI(t, "", "--use-file-vars", first, second)
	if got := strings.Count(html, `<h1 id="heading">Heading</h1>`); got != 2 {
		t.Errorf("stdout contains %d headings, want 2:\n%s", got, html)
	}
}

func TestFileVarsWithOutputOption(t *testing.T) {
	output := filepath.Join(t.TempDir(), "output.html")
	stdout := runCLI(t, fileVarsSource, "--use-file-vars", "--output", output)
	if stdout != "" {
		t.Errorf("stdout = %q, want it empty", stdout)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if !strings.Contains(string(data), `<h1 id="heading">Heading</h1>`) {
		t.Errorf("output file = %q, want it to contain the heading id", string(data))
	}
}

func TestFileVarsAreDisabledByDefault(t *testing.T) {
	html := runCLI(t, fileVarsSource)
	if !strings.Contains(html, "<h1>Heading</h1>") {
		t.Errorf("stdout = %q, want it to contain a plain heading", html)
	}
	if strings.Contains(html, `id="heading"`) {
		t.Errorf("stdout = %q, want no heading id", html)
	}
}

func TestVersion(t *testing.T) {
	if got, want := runCLI(t, "", "--version"), "markdown2 "+version+"\n"; got != want {
		t.Errorf("--version = %q, want %q", got, want)
	}
}

func TestExtrasOption(t *testing.T) {
	html := runCLI(t, "a | b\n--- | ---\n1 | 2\n", "-x", "tables")
	if !strings.Contains(html, "<table>") {
		t.Errorf("stdout = %q, want it to contain a table", html)
	}
}

func TestSafeMode(t *testing.T) {
	html := runCLI(t, "<script>evil()</script>\n", "-s", "replace")
	if !strings.Contains(html, "[HTML_REMOVED]") {
		t.Errorf("stdout = %q, want the HTML to be removed", html)
	}
}

func TestHTML4Tags(t *testing.T) {
	html := runCLI(t, "a  \nb\n", "--html4tags")
	if !strings.Contains(html, "<br>") {
		t.Errorf("stdout = %q, want an HTML4 break tag", html)
	}
}

func TestLinkPatternsFile(t *testing.T) {
	patterns := writeTemp(t, "patterns.txt",
		"# a comment\n\n/bug\\s+(\\d+)/i  http://example.com/bug/\\1\n")
	html := runCLI(t, "See bug 42.\n", "--link-patterns-file", patterns, "-x", "link-patterns")
	if !strings.Contains(html, `<a href="http://example.com/bug/42">bug 42</a>`) {
		t.Errorf("stdout = %q, want the link pattern to be applied", html)
	}
}

func TestInvalidLinkPatternLine(t *testing.T) {
	patterns := writeTemp(t, "patterns.txt", "oops\n")
	var stdout, stderr bytes.Buffer
	code := Run([]string{"--link-patterns-file", patterns}, strings.NewReader(""), &stdout, &stderr)
	if code != 1 {
		t.Errorf("Run with an invalid link pattern file = %d, want 1", code)
	}
}

func TestUnrecognizedArgument(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"--bogus"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Errorf("Run(--bogus) = %d, want 2", code)
	}
	want := usageLine + "\n" + progName + ": error: unrecognized arguments: --bogus\n"
	if stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
	if stdout.String() != "" {
		t.Errorf("stdout = %q, want it empty", stdout.String())
	}
}

func TestPositionalAfterOptionGroup(t *testing.T) {
	first := writeTemp(t, "first.md", "hi\n")
	second := writeTemp(t, "second.md", "hi\n")
	var stdout, stderr bytes.Buffer
	code := Run([]string{first, "--use-file-vars", second}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Errorf("Run with a second positional group = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "unrecognized arguments: "+second) {
		t.Errorf("stderr = %q, want it to report the unrecognized argument", stderr.String())
	}
}

func TestMissingOptionArgument(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"--encoding"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Errorf("Run(--encoding) = %d, want 2", code)
	}
	want := progName + ": error: argument --encoding: expected one argument\n"
	if !strings.HasSuffix(stderr.String(), want) {
		t.Errorf("stderr = %q, want it to end with %q", stderr.String(), want)
	}
}

func TestHelpLayout(t *testing.T) {
	help := runCLI(t, "", "--help")
	for _, want := range []string{
		"usage: markdown2 [PATHS...]\n\n",
		"\npositional arguments:\n  paths                 optional list of files to convert.If none are given,\n" +
			"                        stdin will be used\n",
		"\noptions:\n  -h, --help            show this help message and exit\n",
		"  -s MODE, --safe MODE  sanitize literal HTML: 'escape' escapes HTML meta\n" +
			"                        chars, 'replace' replaces with an [HTML_REMOVED] note\n",
		"  -x EXTRAS, --extras EXTRAS\n" +
			"                        Turn on specific extra features (not part of the core\n" +
			"                        Markdown spec). See above.\n",
		"  --output OUTPUT       output to a file instead of stdout\n",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("--help output is missing:\n%s\n--- full output ---\n%s", want, help)
		}
	}
	if !strings.HasSuffix(help, "stdout\n") {
		t.Errorf("--help output ends with %q, want it to end with the last option line", help[len(help)-40:])
	}
}

func TestAbbreviatedOption(t *testing.T) {
	html := runCLI(t, "a  \nb\n", "--html4")
	if !strings.Contains(html, "<br>") {
		t.Errorf("stdout = %q, want the abbreviated option to be accepted", html)
	}
}

func TestAmbiguousOption(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"--e"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Errorf("Run(--e) = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "ambiguous option: --e could match --encoding, --extras") {
		t.Errorf("stderr = %q, want an ambiguity error", stderr.String())
	}
}

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}
