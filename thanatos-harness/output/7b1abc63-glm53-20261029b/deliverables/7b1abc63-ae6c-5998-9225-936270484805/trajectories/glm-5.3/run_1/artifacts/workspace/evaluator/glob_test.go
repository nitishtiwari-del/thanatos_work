package evaluator_test

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/ryanmab/ignored/evaluator"
)

// fixturePath is the path of the mock project fixture, relative to this package.
const fixturePath = "../tests/fixtures/mock-project"

// ExampleNewEvaluator checks a path against the ".gitignore" rules of the current
// repository.
func ExampleNewEvaluator() {
	// A repository is only subject to its own ".gitignore" rules when it is a git
	// repository, so the fixture repository is given a ".git" entry.
	os.MkdirAll(fixturePath+"/.git", 0o755)

	e := evaluator.NewEvaluator()
	fmt.Println(e.IsIgnored(fixturePath + "/file.tmp"))

	// Output: true
}

// ExampleEvaluator checks a path against the ".gitignore" rules of the current repository,
// using an evaluator with an independent cache.
func ExampleEvaluator() {
	os.MkdirAll(fixturePath+"/.git", 0o755)

	e := evaluator.NewEvaluator()
	fmt.Println(e.IsIgnored(fixturePath + "/file.tmp"))

	// Output: true
}

// ExampleEvaluator_IsIgnored checks a path against the ".gitignore" rules of the current
// repository.
func ExampleEvaluator_IsIgnored() {
	os.MkdirAll(fixturePath+"/.git", 0o755)

	e := evaluator.NewEvaluator()
	fmt.Println(e.IsIgnored(fixturePath + "/file.tmp"))

	// Output: true
}

// TestEmptyGlobs checks that empty and commented patterns produce globs which match
// nothing.
func TestEmptyGlobs(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
	}{
		{name: "case_1", pattern: ``},
		{name: "case_2", pattern: `# This is a comment`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			glob, err := evaluator.NewGlob(test.pattern)
			if err != nil {
				t.Fatalf("NewGlob(%q) failed: %v", test.pattern, err)
			}
			if !glob.IsEmpty() {
				t.Fatalf("NewGlob(%q).IsEmpty() = false, want true", test.pattern)
			}
		})
	}
}

// TestValidVsInvalidPatterns checks which patterns are rejected.
func TestValidVsInvalidPatterns(t *testing.T) {
	tests := []struct {
		name        string
		pattern     string
		expectValid bool
	}{
		{name: "case_1", pattern: `foo\`, expectValid: false},
		{name: "case_2", pattern: `foo\ `, expectValid: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := evaluator.NewGlob(test.pattern)
			if (err == nil) != test.expectValid {
				t.Fatalf("NewGlob(%q) error = %v, want valid = %t", test.pattern, err, test.expectValid)
			}
		})
	}
}

// TestGlobRegexesMatchSnapshot checks the regular expressions patterns compile to, against
// the recorded snapshots.
func TestGlobRegexesMatchSnapshot(t *testing.T) {
	tests := []struct {
		pattern string
		suffix  string
	}{
		{pattern: `build/`, suffix: "_0"},
		{pattern: `tmp/`, suffix: "_1"},
		{pattern: `vendor/`, suffix: "_2"},
		{pattern: `!vendor/keep.me`, suffix: "_3"},
		{pattern: `*.tmp`, suffix: "_4"},
		{pattern: `*.log`, suffix: "_5"},
		{pattern: `**/globfoo.txt`, suffix: "_6"},
		{pattern: `globdir/**`, suffix: "_7"},
		{pattern: `a/**/globbar.txt`, suffix: "_8"},
		{pattern: `/anchored.txt`, suffix: "_9"},
		{pattern: `dironly/`, suffix: "_10"},
		{pattern: `literal/file\*.txt`, suffix: "_11"},
		{pattern: `literal/file\?.txt`, suffix: "_12"},
		{pattern: `literal/file\[abc\].txt`, suffix: "_13"},
		{pattern: `precedence.log`, suffix: "_14"},
		{pattern: `!important.log`, suffix: "_15"},
		{pattern: `pruned/`, suffix: "_16"},
		{pattern: `!pruned/deep/keep.txt`, suffix: "_17"},
		{pattern: `double_negation/important.tmp`, suffix: "_18"},
		{pattern: `foo`, suffix: "_19"},
		{pattern: `file?.txt`, suffix: "_20"},
		{pattern: `file[abc].log`, suffix: "_21"},
		{pattern: `file[0-9].txt`, suffix: "_22"},
	}

	for index, test := range tests {
		t.Run(caseName(index), func(t *testing.T) {
			glob, err := evaluator.NewGlob(test.pattern)
			if err != nil {
				t.Fatalf("NewGlob(%q) failed: %v", test.pattern, err)
			}

			want, err := readSnapshot(test.suffix)
			if err != nil {
				t.Fatalf("reading snapshot: %v", err)
			}
			if got := glob.Regex(); got != want {
				t.Fatalf("NewGlob(%q).Regex() = %q, want %q", test.pattern, got, want)
			}

			// The snapshot of the last case is recorded twice, so both files are checked.
			if index == len(tests)-1 {
				duplicate, err := readSnapshot("-" + strings.TrimPrefix(test.suffix, "_"))
				if err != nil {
					t.Fatalf("reading duplicate snapshot: %v", err)
				}
				if glob.Regex() != duplicate {
					t.Fatalf("NewGlob(%q).Regex() = %q, want %q", test.pattern, glob.Regex(), duplicate)
				}
			}
		})
	}
}

// readSnapshot reads the recorded regular expression of the case with the given suffix.
func readSnapshot(suffix string) (string, error) {
	name := "ignored__evaluator__glob__tests__test_glob_regexes_match_snapshot" + suffix + ".snap"
	content, err := os.ReadFile("testdata/snapshots/" + name)
	if err != nil {
		return "", err
	}
	// Snapshots hold their metadata between two markers, and the value below them.
	marker := strings.Index(string(content), "\n---\n")
	if marker < 0 {
		return "", errors.New("snapshot file is missing its metadata block")
	}
	value := string(content)[marker+len("\n---\n"):]
	return strings.TrimSuffix(value, "\n"), nil
}

// caseName returns the name of the case with the given index, starting at one.
func caseName(index int) string {
	if index < 9 {
		return "case_" + string(rune('0'+index+1))
	}
	return "case_" + itoa(index+1)
}

// itoa converts a number to its decimal representation.
func itoa(value int) string {
	if value < 10 {
		return string(rune('0' + value))
	}
	return itoa(value/10) + string(rune('0'+value%10))
}

// TestBuildingNeverPanics checks that arbitrary patterns always build, which is the
// property the original implementation fuzzes for.
func TestBuildingNeverPanics(t *testing.T) {
	for _, pattern := range fuzzPatterns() {
		glob, err := evaluator.NewGlob(pattern)
		if err != nil {
			t.Fatalf("NewGlob(%q) failed: %v", pattern, err)
		}
		if glob.Regex() == "" && !glob.IsEmpty() {
			t.Fatalf("NewGlob(%q) has no regular expression", pattern)
		}
	}
}

// fuzzPatterns generates ".gitignore" like patterns, covering literals, wildcards, ranges,
// escapes, comments and negations.
func fuzzPatterns() []string {
	components := []string{
		"abcdef", "ghijkl", "x", "a.b", "_", "-", "0123456789",
		"*", "**", "?", "[abc]", "[0-9]", "[a-z]", `[\d]`, `[\x41]`,
		`\!`, `\#`, `\ `, `\\`, `\*`, `\.`, "/",
	}

	patterns := make([]string, 0, 512)
	for i := range 8 {
		for j := range 8 {
			pattern := components[i] + components[j]
			switch (i + j) % 7 {
			case 0:
				pattern = "# " + pattern
			case 1:
				pattern = "!" + pattern
			case 2:
				pattern = "/" + pattern
			case 3:
				pattern += "/"
			case 4:
				pattern += " "
			case 5:
				pattern = "  " + pattern + "  "
			}
			patterns = append(patterns, pattern)
		}
	}
	return patterns
}
