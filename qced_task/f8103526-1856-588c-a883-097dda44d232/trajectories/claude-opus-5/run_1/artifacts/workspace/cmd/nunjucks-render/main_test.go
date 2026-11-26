package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runCmd runs the command with the given arguments and standard input.
func runCmd(args []string, stdin string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = run(args, &out, &errOut, strings.NewReader(stdin))
	return code, out.String(), errOut.String()
}

func TestRenderString(t *testing.T) {
	code, out, errOut := runCmd([]string{"-s", "hello {{ name }}"}, "")
	if code != 0 || out != "hello " || errOut != "" {
		t.Errorf("got %d, %q, %q", code, out, errOut)
	}
}

func TestRenderWithContext(t *testing.T) {
	dir := t.TempDir()
	ctx := filepath.Join(dir, "ctx.json")
	if err := os.WriteFile(ctx, []byte(`{"name": "james"}`), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	code, out, _ := runCmd([]string{"-s", "hello {{ name }}", "-c", ctx}, "")
	if code != 0 || out != "hello james" {
		t.Errorf("got %d, %q", code, out)
	}

	// The context can be read from standard input.
	code, out, _ = runCmd([]string{"-s", "{{ name }}", "-c", "-"}, `{"name": "from stdin"}`)
	if code != 0 || out != "from stdin" {
		t.Errorf("got %d, %q", code, out)
	}
}

func TestRenderTemplateFromPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "t.html"), []byte("{{ 1 + 1 }}"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	code, out, errOut := runCmd([]string{"-p", dir, "t.html"}, "")
	if code != 0 || out != "2" || errOut != "" {
		t.Errorf("got %d, %q, %q", code, out, errOut)
	}
}

func TestFlags(t *testing.T) {
	cases := []struct {
		args []string
		out  string
	}{
		{args: []string{"-s", "{{ '<b>' }}"}, out: "&lt;b&gt;"},
		{args: []string{"--no-autoescape", "-s", "{{ '<b>' }}"}, out: "<b>"},
		{args: []string{"--trim-blocks", "-s", "{% if true %}\nx{% endif %}"}, out: "x"},
		{args: []string{"--lstrip-blocks", "-s", "  {% if true %}x{% endif %}"}, out: "x"},
		{args: []string{"--tags", `{"variableStart": "${", "variableEnd": "}"}`,
			"-s", "${ 1 + 1 }"}, out: "2"},
		{args: []string{"--jinja-compat", "-s", "{{ [1,2,3][1:]|join(',') }}"}, out: "2,3"},
		{args: []string{"--jinja-compat", "-s", "{{ True }}{{ None|dump }}"}, out: "truenull"},
		{args: []string{"--", "-s"}, out: ""},
	}
	for _, c := range cases {
		code, out, errOut := runCmd(c.args, "")
		if c.args[0] == "--" {
			// A template named like a flag is read as a template name.
			if code != 1 {
				t.Errorf("%v: got %d, %q, %q", c.args, code, out, errOut)
			}
			continue
		}
		if code != 0 || out != c.out {
			t.Errorf("%v: got %d, %q, %q, want %q", c.args, code, out, errOut, c.out)
		}
	}
}

func TestRenderErrorExitsWithOne(t *testing.T) {
	code, out, errOut := runCmd([]string{"-s", "{{ nope() }}"}, "")
	if code != 1 {
		t.Errorf("got exit status %d", code)
	}
	if out != "" {
		t.Errorf("got output %q", out)
	}
	want := "Template render error: (unknown path)\n  " +
		"Error: Unable to call `nope`, which is undefined or falsey\n"
	if errOut != want {
		t.Errorf("got %q, want %q", errOut, want)
	}
}

func TestThrowOnUndefinedFlag(t *testing.T) {
	code, _, errOut := runCmd([]string{"--throw-on-undefined", "-s", "{{ nope }}"}, "")
	if code != 1 || !strings.Contains(errOut, "attempted to output null or undefined value") {
		t.Errorf("got %d, %q", code, errOut)
	}
}

func TestDevFlagKeepsTheTrace(t *testing.T) {
	const tmpl = "{% block a %}\n{{ nope() }}{% endblock %}"

	// Without the option every template the error passes wraps it again.
	code, _, plain := runCmd([]string{"-s", tmpl}, "")
	want := "Template render error: (unknown path)\n  " +
		"Template render error: (unknown path) [Line 1, Column 7]\n  " +
		"Error: Unable to call `nope`, which is undefined or falsey\n"
	if code != 1 || plain != want {
		t.Errorf("got %d, %q, want %q", code, plain, want)
	}

	// With the option the error itself travels and only grows a path.
	code, _, dev := runCmd([]string{"--dev", "-s", tmpl}, "")
	want = "Template render error: (unknown path)\n " +
		"(unknown path) [Line 1, Column 7]\n  " +
		"Error: Unable to call `nope`, which is undefined or falsey\n"
	if code != 1 || dev != want {
		t.Errorf("got %d, %q, want %q", code, dev, want)
	}
}

func TestUsageErrorsExitWithTwo(t *testing.T) {
	cases := [][]string{
		{},
		{"a", "b"},
		{"--nope", "a"},
		{"-p"},
		{"-c"},
		{"--tags"},
		{"-s", "x", "-c", "/does/not/exist.json"},
		{"-s", "x", "--tags", "not json"},
		{"-s", "x", "--tags", "[]"},
	}
	for _, args := range cases {
		code, out, errOut := runCmd(args, "")
		if code != 2 {
			t.Errorf("%v: got exit status %d", args, code)
		}
		if out != "" {
			t.Errorf("%v: got output %q", args, out)
		}
		if !strings.HasPrefix(errOut, "nunjucks-render: ") {
			t.Errorf("%v: got %q", args, errOut)
		}
	}
}

func TestContextMustBeAnObject(t *testing.T) {
	for _, body := range []string{"[]", "null", "3", `"x"`, "{"} {
		code, _, errOut := runCmd([]string{"-s", "x", "-c", "-"}, body)
		if code != 2 || !strings.HasPrefix(errOut, "nunjucks-render: ") {
			t.Errorf("context %q: got %d, %q", body, code, errOut)
		}
	}
}
