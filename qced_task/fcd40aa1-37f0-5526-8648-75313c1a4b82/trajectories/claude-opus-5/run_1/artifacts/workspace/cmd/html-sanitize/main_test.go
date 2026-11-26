// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
// FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runCommand runs one command line over the given standard input and returns
// what it wrote to standard output and standard error, and its exit status.
func runCommand(t *testing.T, stdin string, argv ...string) (string, string, int) {
	t.Helper()
	var out, errOut strings.Builder
	status := run(argv, strings.NewReader(stdin), &out, &errOut)
	return out.String(), errOut.String(), status
}

func TestSanitizesStandardInput(t *testing.T) {
	out, errOut, status := runCommand(t,
		`<b>hi</b><script>alert(1)</script>`, "-p", "formatting")
	if status != 0 || errOut != "" {
		t.Fatalf("status = %d, stderr = %q", status, errOut)
	}
	if out != "<b>hi</b>" {
		t.Errorf("stdout = %q", out)
	}
}

func TestSanitizesAFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "page.html")
	if err := os.WriteFile(path, []byte(`<p>a</p><b>b</b>`), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _, status := runCommand(t, "", "-p", "blocks", path)
	if status != 0 || out != "<p>a</p>b" {
		t.Errorf("status = %d, stdout = %q", status, out)
	}
}

func TestCombinesPolicies(t *testing.T) {
	out, _, status := runCommand(t,
		`<p>a</p><b>b</b><a href="http://e.com/">l</a>`,
		"--policy", "blocks", "--policy", "formatting", "--policy", "links")
	want := `<p>a</p><b>b</b><a href="http://e.com/" rel="nofollow">l</a>`
	if status != 0 || out != want {
		t.Errorf("status = %d, stdout = %q, want %q", status, out, want)
	}
}

func TestReportsChanges(t *testing.T) {
	_, errOut, status := runCommand(t,
		`<b onclick="alert(1)">hi</b><script>x</script>`, "--report", "-p", "formatting")
	want := strings.Join([]string{
		`["discardedAttributes","b","onclick"]`,
		`["discardedAttribute","b","onclick","alert(1)"]`,
		`["discardedTag","script"]`,
		"",
	}, "\n")
	if status != 0 || errOut != want {
		t.Errorf("status = %d, stderr = %q, want %q", status, errOut, want)
	}
}

func TestReportEscapesNonPrintableCharacters(t *testing.T) {
	_, errOut, _ := runCommand(t, "<b title=\"\u00e9\U0001f600\">x</b>", "--report", "-p", "formatting")
	want := `["discardedAttributes","b","title"]` + "\n" +
		`["discardedAttribute","b","title","\u00e9\ud83d\ude00"]` + "\n"
	if errOut != want {
		t.Errorf("stderr = %q, want %q", errOut, want)
	}
}

func TestPolicyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "policy.json")
	policy := `[
	  {"allowElements": ["b", "em"]},
	  {"allowElements": ["i"], "renameTo": "em"},
	  {"allowAttributes": ["title"], "globally": true},
	  {"allowStyling": {"properties": ["color"]}}
	]`
	if err := os.WriteFile(path, []byte(policy), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _, status := runCommand(t,
		`<i title="t" style="color:red;width:1px">x</i><b>y</b><p>z</p>`,
		"-f", path)
	want := `<em title="t" style="color:red">x</em><b>y</b>z`
	if status != 0 || out != want {
		t.Errorf("status = %d, stdout = %q, want %q", status, out, want)
	}
}

func TestPolicyErrorsHaveStatusOne(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		policy, want string
	}{
		{
			`[{"requireRelsOnLinks": ["no follow"]}]`,
			`html-sanitize: spaces in input.  use f("foo", "bar") not f("foo bar")` + "\n",
		},
		{
			`[{"allowStyling": {"properties": ["not-a-property"]}}]`,
			"html-sanitize: not-a-property\n",
		},
		{
			`[{"allowStyling": {"base": "default", "overrides": {"color": {"like": "nope"}}}}]`,
			"html-sanitize: unknown property nope\n",
		},
		{
			`[{"allowStyling": {"intersection": []}}]`,
			"html-sanitize: No schemas to intersect\n",
		},
	}
	for i, test := range tests {
		path := filepath.Join(dir, "policy.json")
		if err := os.WriteFile(path, []byte(test.policy), 0o600); err != nil {
			t.Fatal(err)
		}
		out, errOut, status := runCommand(t, "<b>x</b>", "-f", path)
		if status != 1 || out != "" || errOut != test.want {
			t.Errorf("policy %d: status = %d, stdout = %q, stderr = %q, want status 1 and %q",
				i, status, out, errOut, test.want)
		}
	}
}

func TestUsageErrorsHaveStatusTwo(t *testing.T) {
	tests := [][]string{
		{},                         // no policy
		{"-p"},                     // missing value
		{"-p", "nonesuch"},         // unknown policy
		{"--bogus", "-p", "links"}, // unknown flag
		{"-p", "links", "a", "b"},  // two files
		{"-p", "links", "/nonexistent/file.html"},
		{"-f", "/nonexistent/policy.json"},
	}
	for _, argv := range tests {
		out, errOut, status := runCommand(t, "", argv...)
		if status != 2 || out != "" || !strings.HasPrefix(errOut, "html-sanitize: ") {
			t.Errorf("%v: status = %d, stdout = %q, stderr = %q", argv, status, out, errOut)
		}
	}
}

func TestPolicyFileThatIsNotValidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "policy.json")
	for _, policy := range []string{"{", "[", `[{"allowElements": }]`, `["x"]`, "[{}]", "42"} {
		if err := os.WriteFile(path, []byte(policy), 0o600); err != nil {
			t.Fatal(err)
		}
		_, errOut, status := runCommand(t, "<b>x</b>", "-f", path)
		if status != 2 || !strings.HasPrefix(errOut, "html-sanitize: ") {
			t.Errorf("policy %q: status = %d, stderr = %q", policy, status, errOut)
		}
	}
}

func TestExamplePolicies(t *testing.T) {
	for _, name := range []string{"ebay", "slashdot", "urltext"} {
		out, _, status := runCommand(t, `<p align="center">hi</p>`, "-p", name)
		if status != 0 {
			t.Errorf("policy %s: status = %d", name, status)
		}
		if !strings.Contains(out, "hi") {
			t.Errorf("policy %s: stdout = %q", name, out)
		}
	}
}
