package evaluator_test

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryanmab/ignored/evaluator"
	"github.com/ryanmab/ignored/internal/fuzz"
)

func TestEmptyGlobs(t *testing.T) {
	patterns := []string{
		``,
		`# This is a comment`,
	}

	for i, pattern := range patterns {
		t.Run(fmt.Sprintf("case_%d", i+1), func(t *testing.T) {
			output, err := evaluator.NewGlob(pattern)
			if err != nil {
				t.Fatalf("Should never fail to build glob from empty or comment pattern: %v", err)
			}

			if !output.IsEmpty() {
				t.Errorf("NewGlob(%q).IsEmpty() = false, want true", pattern)
			}
		})
	}
}

func TestValidVsInvalidPatterns(t *testing.T) {
	cases := []struct {
		pattern     string
		expectValid bool
	}{
		{`foo\`, false},
		{`foo\ `, true},
	}

	for i, test := range cases {
		t.Run(fmt.Sprintf("case_%d", i+1), func(t *testing.T) {
			_, err := evaluator.NewGlob(test.pattern)

			if valid := err == nil; valid != test.expectValid {
				t.Errorf("NewGlob(%q) valid = %t, want %t (%v)", test.pattern, valid, test.expectValid, err)
			}
		})
	}
}

func TestGlobRegexesMatchSnapshot(t *testing.T) {
	patterns := []string{
		`build/`,
		`tmp/`,
		`vendor/`,
		`!vendor/keep.me`,
		`*.tmp`,
		`*.log`,
		`**/globfoo.txt`,
		`globdir/**`,
		`a/**/globbar.txt`,
		`/anchored.txt`,
		`dironly/`,
		`literal/file\*.txt`,
		`literal/file\?.txt`,
		`literal/file\[abc\].txt`,
		`precedence.log`,
		`!important.log`,
		`pruned/`,
		`!pruned/deep/keep.txt`,
		`double_negation/important.tmp`,
		`foo`,
		`file?.txt`,
		`file[abc].log`,
		`file[0-9].txt`,
	}

	for i, pattern := range patterns {
		t.Run(fmt.Sprintf("case_%d", i+1), func(t *testing.T) {
			output, err := evaluator.NewGlob(pattern)
			if err != nil {
				t.Fatalf("Should never fail to build glob pattern: %v", err)
			}

			assertSnapshot(t, fmt.Sprintf("test_glob_regexes_match_snapshot_%d", i), output.Regex())
		})
	}
}

func TestBuildingNeverPanics(t *testing.T) {
	rng := rand.New(rand.NewSource(2))

	for i := 0; i < 256; i++ {
		pattern := fuzz.Pattern(rng)

		if _, err := evaluator.NewGlob(pattern); err != nil {
			t.Errorf("Failed to build glob from pattern: %q: %v", pattern, err)
		}
	}
}

// assertSnapshot compares a value against the snapshot of the same name.
//
// A snapshot holds metadata, then a divider, then the value it recorded.
func assertSnapshot(t *testing.T, name, value string) {
	t.Helper()

	path := filepath.Join("testdata", "snapshots", "ignored__evaluator__glob__tests__"+name+".snap")

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Should always be able to read the snapshot: %v", err)
	}

	_, recorded, found := strings.Cut(strings.TrimPrefix(string(content), "---\n"), "\n---\n")
	if !found {
		t.Fatalf("Snapshot %s is not in the expected format", name)
	}

	if recorded = strings.TrimSuffix(recorded, "\n"); recorded != value {
		t.Errorf("snapshot %s = %q, want %q", name, value, recorded)
	}
}
