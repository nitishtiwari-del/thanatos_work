package osvadvisories

import (
	"strings"
	"testing"
)

// TestDetectsFormatsByNameAndByContent ports
// "detects formats by name and by content".
func TestDetectsFormatsByNameAndByContent(t *testing.T) {
	for _, tc := range []struct {
		filename string
		content  string
		want     string
		ok       bool
	}{
		{"package-lock.json", "", "package-lock", true},
		{"/x/poetry.lock", "", "poetry", true},
		{"go.sum", "", "go-sum", true},
		{"dev-requirements.txt", "", "requirements", true},
		{"", `{"name":"a","lockfileVersion":2}`, "package-lock", true},
		{"", "[[package]]\nname = \"a\"", "poetry", true},
		{"", "golang.org/x/text v0.3.0 h1:abc=\n", "go-sum", true},
		{"", "requests==2.0\n", "requirements", true},
		{"", "hello", "", false},
	} {
		got, ok := DetectFormat(tc.filename, tc.content)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("DetectFormat(%q, %q): got (%q, %v), want (%q, %v)", tc.filename, tc.content, got, ok, tc.want, tc.ok)
		}
	}
}

// TestPoetryLockAndGoSumParseToExactPins ports
// "poetry.lock and go.sum parse to exact pins".
func TestPoetryLockAndGoSumParseToExactPins(t *testing.T) {
	poetry, err := ParseLockfile("[[package]]\nname = \"Requests\"\nversion = \"2.31.0\"\n\n[package.extras]\nsocks = []\n\n[[package]]\nname = \"idna\"\nversion = \"3.4\"\n", "poetry")
	if err != nil {
		t.Fatalf("ParseLockfile(poetry): %v", err)
	}
	want := []LockPackage{
		{Ecosystem: "PyPI", Name: "requests", Version: "2.31.0"},
		{Ecosystem: "PyPI", Name: "idna", Version: "3.4"},
	}
	if len(poetry.Packages) != len(want) {
		t.Fatalf("poetry packages: got %v, want %v", poetry.Packages, want)
	}
	for i, p := range want {
		if poetry.Packages[i] != p {
			t.Fatalf("poetry packages[%d]: got %+v, want %+v", i, poetry.Packages[i], p)
		}
	}

	gosum, err := ParseLockfile("golang.org/x/text v0.3.0 h1:a=\ngolang.org/x/text v0.3.0/go.mod h1:b=\nbad line\n", "go-sum")
	if err != nil {
		t.Fatalf("ParseLockfile(go-sum): %v", err)
	}
	wantGo := []LockPackage{{Ecosystem: "Go", Name: "golang.org/x/text", Version: "0.3.0"}}
	if len(gosum.Packages) != len(wantGo) {
		t.Fatalf("go.sum packages: got %v, want %v", gosum.Packages, wantGo)
	}
	for i, p := range wantGo {
		if gosum.Packages[i] != p {
			t.Fatalf("go.sum packages[%d]: got %+v, want %+v", i, gosum.Packages[i], p)
		}
	}
	if len(gosum.Skipped) != 1 {
		t.Fatalf("go.sum skipped: got %v, want one entry", gosum.Skipped)
	}
}

// TestPackageLockV1DependenciesTreeIsWalked ports
// "package-lock v1 dependencies tree is walked".
func TestPackageLockV1DependenciesTreeIsWalked(t *testing.T) {
	v1, err := ParseLockfile(`{"lockfileVersion":1,"dependencies":{"a":{"version":"1.0.0","dependencies":{"b":{"version":"2.0.0"}}},"c":{"version":"file:../c"}}}`, "package-lock")
	if err != nil {
		t.Fatalf("ParseLockfile(package-lock): %v", err)
	}
	if len(v1.Packages) != 2 {
		t.Fatalf("v1 packages: got %v, want two", v1.Packages)
	}
	for i, want := range []string{"a", "b"} {
		if v1.Packages[i].Name != want {
			t.Fatalf("v1 packages[%d].name: got %q, want %q", i, v1.Packages[i].Name, want)
		}
	}
	if len(v1.Skipped) == 0 || v1.Skipped[0].Entry != "c" {
		t.Fatalf("v1 skipped: got %v, want the first entry to be c", v1.Skipped)
	}
	_, err = ParseLockfile("{", "package-lock")
	if err == nil || !strings.Contains(err.Error(), "not valid JSON") {
		t.Fatalf("ParseLockfile(\"{\"): got %v, want an error about invalid JSON", err)
	}
}
