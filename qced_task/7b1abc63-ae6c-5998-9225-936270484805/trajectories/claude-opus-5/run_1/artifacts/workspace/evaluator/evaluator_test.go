package evaluator_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/ryanmab/ignored/evaluator"
)

// TestEvaluatorIsSafeForConcurrentUse evaluates the same paths from several
// goroutines at once, so that the caches an evaluator keeps are exercised
// concurrently.
func TestEvaluatorIsSafeForConcurrentUse(t *testing.T) {
	repository := t.TempDir()

	for _, directory := range []string{".git/info", "logs", "keep"} {
		if err := os.MkdirAll(filepath.Join(repository, directory), 0o755); err != nil {
			t.Fatalf("Should be able to build the repository: %v", err)
		}
	}

	files := map[string]string{
		".gitignore":          "*.log\n!keep/important.log\nlogs/\n",
		".git/info/exclude":   "excluded.txt\n",
		"logs/a.log":          "",
		"keep/important.log":  "",
		"excluded.txt":        "",
		"kept.txt":            "",
		"logs/nested.gitkeep": "",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(repository, name), []byte(content), 0o644); err != nil {
			t.Fatalf("Should be able to build the repository: %v", err)
		}
	}

	paths := map[string]bool{
		"logs/a.log": true,
		// The last matching pattern of a file decides the outcome, so the
		// negation re-includes the path even though it ends in `.log`.
		"keep/important.log":  false,
		"excluded.txt":        true,
		"kept.txt":            false,
		"logs/nested.gitkeep": true,
	}

	evaluated := evaluator.NewEvaluator()

	var waiting sync.WaitGroup
	for i := 0; i < 8; i++ {
		waiting.Add(1)

		go func() {
			defer waiting.Done()

			for repeat := 0; repeat < 4; repeat++ {
				for path, want := range paths {
					if got := evaluated.IsIgnored(filepath.Join(repository, path)); got != want {
						t.Errorf("IsIgnored(%q) = %t, want %t", path, got, want)
					}
				}
			}
		}()
	}

	waiting.Wait()
}

// TestEvaluatorRereadsChangedFiles checks that the cache an evaluator keeps is
// invalidated when an ignore file is modified on disk.
func TestEvaluatorRereadsChangedFiles(t *testing.T) {
	repository := t.TempDir()

	if err := os.MkdirAll(filepath.Join(repository, ".git"), 0o755); err != nil {
		t.Fatalf("Should be able to build the repository: %v", err)
	}

	gitignore := filepath.Join(repository, ".gitignore")
	path := filepath.Join(repository, "a.log")

	if err := os.WriteFile(gitignore, []byte("*.log\n"), 0o644); err != nil {
		t.Fatalf("Should be able to write the ignore file: %v", err)
	}

	evaluated := evaluator.NewEvaluator()

	if !evaluated.IsIgnored(path) {
		t.Fatal("IsIgnored(\"a.log\") = false, want true")
	}

	if err := os.WriteFile(gitignore, []byte("*.tmp\n"), 0o644); err != nil {
		t.Fatalf("Should be able to rewrite the ignore file: %v", err)
	}

	if evaluated.IsIgnored(path) {
		t.Error("IsIgnored(\"a.log\") = true after the ignore file changed, want false")
	}
}

// TestSetLogger checks that records are handed to the installed function, and
// stop once logging is turned off.
func TestSetLogger(t *testing.T) {
	repository := t.TempDir()

	if err := os.MkdirAll(filepath.Join(repository, ".git"), 0o755); err != nil {
		t.Fatalf("Should be able to build the repository: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repository, ".gitignore"), []byte("*.log\n"), 0o644); err != nil {
		t.Fatalf("Should be able to write the ignore file: %v", err)
	}

	var recorded []string
	evaluator.SetLogger(func(level, message string) {
		recorded = append(recorded, level+" "+message)
	})

	evaluator.NewEvaluator().IsIgnored(filepath.Join(repository, "a.log"))

	if len(recorded) == 0 {
		t.Fatal("no log records were recorded")
	}

	evaluator.SetLogger(nil)
	before := len(recorded)

	evaluator.NewEvaluator().IsIgnored(filepath.Join(repository, "a.log"))

	if len(recorded) != before {
		t.Errorf("%d records were recorded after logging was turned off", len(recorded)-before)
	}
}
