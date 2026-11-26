package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func noStdin() (string, error) { return "", nil }

func check(t *testing.T, got result, status int, stdout string) {
	t.Helper()
	if got.status != status {
		t.Errorf("expected the status %d, got %d (%s%s)", status, got.status, got.stdout, got.stderr)
	}
	if got.stdout != stdout {
		t.Errorf("expected the output %q, got %q", stdout, got.stdout)
	}
}

func TestEvaluatesAnExpression(t *testing.T) {
	check(t, run([]string{"1+1"}, noStdin), 0, "2\n")
	check(t, run([]string{`"a" & "b"`}, noStdin), 0, "\"ab\"\n")
	check(t, run([]string{"[1,2,3]"}, noStdin), 0, "[1,2,3]\n")
}

func TestUndefinedResultPrintsNothing(t *testing.T) {
	check(t, run([]string{"nothing"}, noStdin), 0, "")
}

func TestFunctionValuesPrintAsEmptyStrings(t *testing.T) {
	check(t, run([]string{"$sum"}, noStdin), 0, "\"\"\n")
	check(t, run([]string{"[$sum]"}, noStdin), 0, "[\"\"]\n")
}

func TestReadsTheInputDocument(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "input.json")
	if err := os.WriteFile(path, []byte(`{"a": [1,2,3]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	check(t, run([]string{"-i", path, "$sum(a)"}, noStdin), 0, "6\n")
	check(t, run([]string{"--input", path, "a[0]"}, noStdin), 0, "1\n")
	check(t, run([]string{"-i", "-", "a[1]"}, func() (string, error) {
		return `{"a": [1,2,3]}`, nil
	}), 0, "2\n")
}

func TestReadsBindings(t *testing.T) {
	check(t, run([]string{"-b", `{"x": 2}`, "$x * 3"}, noStdin), 0, "6\n")
	check(t, run([]string{"--bindings", `{"x": "a"}`, "$x"}, noStdin), 0, "\"a\"\n")
}

func TestPrintsTheSyntaxTree(t *testing.T) {
	got := run([]string{"--ast", "a.b"}, noStdin)
	check(t, got, 0, `{"type":"path","steps":[{"value":"a","type":"name","position":1},`+
		`{"value":"b","type":"name","position":3}]}`+"\n")
}

func TestRecoveryMode(t *testing.T) {
	got := run([]string{"--recover", "--ast", "a."}, noStdin)
	if got.status != 0 {
		t.Fatalf("expected the status 0, got %d (%s)", got.status, got.stderr)
	}
	if !strings.Contains(got.stdout, `"errors":[{"code":"S0207"`) {
		t.Errorf("expected the recorded errors in the output, got %s", got.stdout)
	}
	// Without --recover the same expression is an error.
	got = run([]string{"--ast", "a."}, noStdin)
	if got.status != 1 || !strings.Contains(got.stderr, `"code":"S0207"`) {
		t.Errorf("expected the error S0207, got %d %s", got.status, got.stderr)
	}
	// An expression with recorded errors cannot be evaluated.
	got = run([]string{"--recover", "a."}, noStdin)
	if got.status != 1 || !strings.Contains(got.stderr, `"code":"S0500"`) {
		t.Errorf("expected the error S0500, got %d %s", got.status, got.stderr)
	}
}

func TestReportsJSONataErrors(t *testing.T) {
	got := run([]string{"1+"}, noStdin)
	check(t, got, 1, "")
	expected := `{"code":"S0207","position":2,"token":"(end)","message":"Unexpected end of expression"}` + "\n"
	if got.stderr != expected {
		t.Errorf("expected %s, got %s", expected, got.stderr)
	}

	got = run([]string{`"a" - 1`}, noStdin)
	if got.status != 1 || !strings.Contains(got.stderr, `"code":"T2001"`) {
		t.Errorf("expected the error T2001, got %d %s", got.status, got.stderr)
	}
}

func TestUsageErrors(t *testing.T) {
	cases := [][]string{
		{},
		{"1", "2"},
		{"-i"},
		{"-b"},
		{"-b", "[1]", "$x"},
		{"-b", "not json", "$x"},
		{"-i", "/nonexistent/input.json", "a"},
		{"--", "1", "2"},
	}
	for _, args := range cases {
		got := run(args, noStdin)
		if got.status != 2 {
			t.Errorf("%v: expected the status 2, got %d", args, got.status)
		}
		if !strings.HasPrefix(got.stderr, "jsonata: ") || !strings.Contains(got.stderr, "usage:") {
			t.Errorf("%v: expected a usage message, got %q", args, got.stderr)
		}
	}
}

func TestMalformedInput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "input.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := run([]string{"-i", path, "a"}, noStdin)
	if got.status != 2 {
		t.Errorf("expected the status 2, got %d", got.status)
	}
}

func TestDoubleDashSeparator(t *testing.T) {
	check(t, run([]string{"--", "1+1"}, noStdin), 0, "2\n")
}
