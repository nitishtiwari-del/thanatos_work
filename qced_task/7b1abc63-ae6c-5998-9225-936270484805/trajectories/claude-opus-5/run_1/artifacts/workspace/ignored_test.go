package ignored_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/ryanmab/ignored"
)

// fixtures is the mock project the tests are run against, which is copied into
// a temporary directory so that each test has a repository of its own.
const fixtures = "tests/fixtures"

// infoExclude is the content `git init` writes to `.git/info/exclude`. It is
// made up entirely of comments, and so ignores nothing.
const infoExclude = `# git ls-files --others --exclude-from=.git/info/exclude
# Lines that start with '#' are comments.
# For a project mostly in C, the following would be a good set of
# exclude patterns (uncomment them if you want to use them):
# *.[oa]
# *~
`

// initRepository creates the parts of a repository that `git init` creates
// which decide whether a path is ignored: the `.git` directory which marks the
// root of a working tree, and the exclude file inside it.
func initRepository(t *testing.T, path string) {
	t.Helper()

	exclude := filepath.Join(path, ".git", "info", "exclude")

	if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
		t.Fatalf("Should be able to initialize a git repository: %v", err)
	}
	if err := os.WriteFile(exclude, []byte(infoExclude), 0o644); err != nil {
		t.Fatalf("Should be able to initialize a git repository: %v", err)
	}
}

// copyRecursively copies files from source to destination recursively.
func copyRecursively(source, destination string) error {
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}

	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		from, to := filepath.Join(source, entry.Name()), filepath.Join(destination, entry.Name())

		if entry.IsDir() {
			if err := copyRecursively(from, to); err != nil {
				return err
			}

			continue
		}

		content, err := os.ReadFile(from)
		if err != nil {
			return err
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		if err := os.WriteFile(to, content, info.Mode().Perm()); err != nil {
			return err
		}
	}

	return nil
}

// mockProject copies the mock project into a temporary directory and returns
// the temporary directory along with the path of the project inside it.
func mockProject(t *testing.T) (string, string) {
	t.Helper()

	temp := t.TempDir()
	if err := copyRecursively(fixtures, temp); err != nil {
		t.Fatalf("Should be able to copy the mock project: %v", err)
	}

	return temp, filepath.Join(temp, "mock-project")
}

func TestMatchesGitCheckIgnore(t *testing.T) {
	// Every case records the answer `git check-ignore` gives for the path, so
	// that the module can be held to it without starting the git cli.
	cases := []struct {
		path    []string
		ignored bool
	}{
		{[]string{"root.txt"}, false},
		{[]string{"src", "root.txt"}, false},
		{[]string{"build", "artifact.bin"}, true},
		{[]string{"src", "build", "nested.bin"}, true},
		{[]string{"tmp", "keep.txt"}, true},
		{[]string{"src", "lib.rs"}, false},
		{[]string{"src", "main.rs"}, false},
		{[]string{"src", "module", "deep.log"}, true},
		{[]string{"src", "module", "deep_keep.log"}, true},
		{[]string{"src", "module", "a.tmp"}, true},
		{[]string{"src", "module", "b.tmp"}, true},
		{[]string{"src", "module", "file1.txt"}, true},
		{[]string{"src", "module", "fileA.txt"}, true},
		{[]string{"fileA.txt"}, true},
		{[]string{"file1.txt"}, true},
		{[]string{"file9.txt"}, true},
		{[]string{"fileZ.txt"}, true},
		{[]string{"filex.txt"}, true},
		{[]string{"literal", "#hash.txt"}, false},
		{[]string{"literal", "!bang.txt"}, false},
		{[]string{"literal", "space file.txt"}, false},
		{[]string{"vendor", "ignored.txt"}, true},
		{[]string{"vendor", "keep.me"}, true},
		{[]string{"foo"}, true},
		{[]string{"foo "}, false},
		{[]string{"bar"}, false},
		{[]string{"bar "}, false},
		{[]string{"baz", "foo", "bar"}, true},
		{[]string{"build_dir"}, false},
		{[]string{"build_dir", "file.txt"}, false},
		{[]string{"src", "build", "file.txt"}, true},
		{[]string{"other", "src", "build", "file.txt"}, true},
		{[]string{"a", "b"}, false},
		{[]string{"a", "x", "b"}, false},
		{[]string{"a", "x", "y", "b"}, false},
		{[]string{"nested", "build"}, false},
		{[]string{"nested", "sub", "build"}, false},
		{[]string{"file_vs_dir", "same"}, false},
		{[]string{"file_vs_dir", "same_dir", "file.txt"}, false},
		{[]string{"double_negation", "important.tmp"}, true},
		{[]string{".gitignore_should_be_ignored"}, false},
		{[]string{"emptydir"}, false},
		{[]string{"file1.dat"}, false},
		{[]string{"file12.dat"}, false},
		{[]string{"x", "y", "z", "globfoo.txt"}, true},
		{[]string{"globdir", "subdir", "file.txt"}, true},
		{[]string{"a", "b", "c", "globbar.txt"}, true},
		{[]string{"anchored.txt"}, true},
		{[]string{"src", "anchored.txt"}, false},
		{[]string{"dironly", "sub", "file.txt"}, true},
		{[]string{"dironly"}, true},
		{[]string{"literal", "file*.txt"}, true},
		{[]string{"literal", "file?.txt"}, true},
		{[]string{"literal", "file[abc].txt"}, true},
		{[]string{"literal", "filea.txt"}, true},
		{[]string{"precedence.log"}, true},
		{[]string{"important.log"}, false},
		{[]string{"pruned", "deep", "keep.txt"}, true},
		{[]string{"deep", "a", "b", "c", "match.txt"}, false},
		{[]string{"deep", "match.txt"}, false},
		{[]string{"prefix", "a", "b", "suffix.log"}, true},
		{[]string{"prefix", "suffix.log"}, true},
		{[]string{"anydepth", "x", "y", "z", "file.tmp"}, true},
		{[]string{"file.tmp"}, true},
		{[]string{"dirslash"}, false},
		{[]string{"dirslash", "file.txt"}, false},
		{[]string{"dirslash_file"}, false},
		{[]string{"escaped", "space\\ "}, false},
		{[]string{"escaped", "space "}, false},
		{[]string{"escaped", "space"}, false},
		{[]string{"escaped", "!literal.txt"}, false},
		{[]string{"escaped", "#literal.txt"}, false},
		{[]string{"multi", "slash", "file.txt"}, false},
		{[]string{"reinclude", "keep.txt"}, false},
		{[]string{"reinclude", "other.txt"}, false},
		{[]string{"prune_dir", "deep", "file.txt"}, false},
		{[]string{"prune_dir", "deep", "important.txt"}, false},
		{[]string{"escaped", "back\\slash.txt"}, false},
		{[]string{"escaped", "back-slash.txt"}, false},
		{[]string{"escaped", "back\\-slash.txt"}, false},
		{[]string{"charclass", "filea.log"}, true},
		{[]string{"charclass", "filed.log"}, true},
		{[]string{"qmark", "file1.txt"}, true},
		{[]string{"qmark", "file12.txt"}, false},
		{[]string{"range", "file5.txt"}, true},
		{[]string{"range", "filex.txt"}, true},
		{[]string{"anchored_dir", "file.txt"}, false},
		{[]string{"sub", "anchored_dir", "file.txt"}, false},
		{[]string{"trailing_space", "foo"}, true},
		{[]string{"trailing_space", "foo "}, false},
		{[]string{"double_star_root", "file.txt"}, false},
		{[]string{"dotfile_root", ".hidden.txt"}, false},
		{[]string{"dotfile_dir", ".hidden.txt"}, false},
		{[]string{"builder"}, false},
		{[]string{"build"}, true},
		{[]string{"unicode", "fileé.txt"}, false},
		{[]string{"ignored_outside_git_root.txt"}, false},
		{[]string{"ignored_by_repo_level_exclude.txt"}, false},
	}

	for i, test := range cases {
		t.Run(fmt.Sprintf("case_%d", i+1), func(t *testing.T) {
			_, repoPath := mockProject(t)
			initRepository(t, repoPath)

			relativePath := filepath.Join(test.path...)
			filePath := filepath.Join(repoPath, relativePath)

			result := ignored.IsIgnored(filePath)

			if result != test.ignored {
				t.Errorf(
					"Expected IsIgnored to match git check-ignore for %s. IsIgnored returned %t, but git check-ignore returned %t",
					relativePath, result, test.ignored,
				)
			}
		})
	}
}

func TestHandlesNegation(t *testing.T) {
	_, repoPath := mockProject(t)
	initRepository(t, repoPath)

	notNegated := filepath.Join("double_negation", "important.tmp")
	negated := "important.log"

	if !ignored.IsIgnored(filepath.Join(repoPath, notNegated)) {
		t.Errorf("IsIgnored(%q) = false, want true", notNegated)
	}
	if ignored.IsIgnored(filepath.Join(repoPath, negated)) {
		t.Errorf("IsIgnored(%q) = true, want false", negated)
	}
}

func TestObservesRecursiveGitRootsWhenIgnoring(t *testing.T) {
	temp, repoPath := mockProject(t)

	// Initialise a parent git root (above `mock-project`). This means the
	// `.gitignore` which lists `ignored_outside_git_root.txt` _is_ inside a git
	// root (and therefore applicable to the `mock-project` folder), if there
	// isn't a child git root inside of `mock-project`.
	initRepository(t, temp)
	initRepository(t, repoPath)

	// Shouldn't be ignored as even though the `.gitignore` which ignores this
	// file is now inside a git root too, there's still a child git root which
	// resets the decision.
	result := ignored.IsIgnored(filepath.Join(repoPath, "ignored_outside_git_root.txt"))
	if result {
		t.Error("IsIgnored(\"ignored_outside_git_root.txt\") = true, want false")
	}

	// Check this behaviour also matches the git cli, whose answer is recorded
	// as a value because a test may not start a process.
	if gitResult := false; result != gitResult {
		t.Errorf("IsIgnored returned %t, but git check-ignore returned %t", result, gitResult)
	}
}

func TestObservesIgnoresInGitRoot(t *testing.T) {
	_, repoPath := mockProject(t)
	initRepository(t, repoPath)

	file := filepath.Join(repoPath, "ignored_by_repo_level_exclude.txt")

	// Write into the root level ignore patterns.
	exclude := filepath.Join(repoPath, ".git", "info", "exclude")
	if err := os.WriteFile(exclude, []byte("ignored_by_repo_level_exclude.txt"), 0o644); err != nil {
		t.Fatalf("Should be able to write the repo-level exclude file: %v", err)
	}

	// Should be ignored as its listed in `.git/info/exclude`, and that should
	// also match git's behaviour, whose answer is recorded as a value because
	// a test may not start a process.
	result := ignored.IsIgnored(file)
	if !result {
		t.Error("IsIgnored(\"ignored_by_repo_level_exclude.txt\") = false, want true")
	}

	if gitResult := true; result != gitResult {
		t.Errorf("IsIgnored returned %t, but git check-ignore returned %t", result, gitResult)
	}
}

func TestObservesRecursiveGitRootsWhenEvaluatingExcludesListedInRoot(t *testing.T) {
	temp, repoPath := mockProject(t)

	file := filepath.Join(repoPath, "ignored_by_repo_level_exclude.txt")

	// Initialise a parent git root (above `mock-project`).
	initRepository(t, temp)

	// Write into the parent root level ignore patterns.
	exclude := filepath.Join(temp, ".git", "info", "exclude")
	if err := os.WriteFile(exclude, []byte("ignored_by_repo_level_exclude.txt"), 0o644); err != nil {
		t.Fatalf("Should be able to write the repo-level exclude file: %v", err)
	}

	initRepository(t, repoPath)

	// Shouldn't be ignored as even though there is a `.git/info/exclude` at the
	// parent which ignores this file, there's still a child git root which
	// resets the decision.
	result := ignored.IsIgnored(file)
	if result {
		t.Error("IsIgnored(\"ignored_by_repo_level_exclude.txt\") = true, want false")
	}

	// Check this behaviour also matches the git cli, whose answer is recorded
	// as a value because a test may not start a process.
	if gitResult := false; result != gitResult {
		t.Errorf("IsIgnored returned %t, but git check-ignore returned %t", result, gitResult)
	}
}

func TestGlobalGitExcludesFromDefaultPaths(t *testing.T) {
	tempHome := t.TempDir()
	tempXdg := t.TempDir()

	repoPath := filepath.Join(t.TempDir(), "mock-project")

	homeIgnoreFile := filepath.Join(tempHome, ".config", "git", "ignore")
	writeAll(t, homeIgnoreFile, "home_ignored.txt\n")

	xdgIgnoreFile := filepath.Join(tempXdg, "git", "ignore")
	writeAll(t, xdgIgnoreFile, "xdg_ignored.txt\n")

	initRepository(t, repoPath)

	// With only a home directory, the ignore file inside it applies.
	setEnv(t, "HOME", tempHome, true)
	setEnv(t, "USERPROFILE", tempHome, true)
	setEnv(t, "XDG_CONFIG_HOME", "", false)

	assertGloballyIgnored(t, filepath.Join(repoPath, "home_ignored.txt"), repoPath)

	// With a config directory, the ignore file inside that applies instead.
	setEnv(t, "HOME", tempHome, true)
	setEnv(t, "USERPROFILE", tempHome, true)
	setEnv(t, "XDG_CONFIG_HOME", tempXdg, true)

	assertGloballyIgnored(t, filepath.Join(repoPath, "xdg_ignored.txt"), repoPath)
}

// assertGloballyIgnored checks that the path is ignored by a global exclude
// file while an unlisted path next to it is not.
//
// The git cli reports the path as ignored, which is recorded as a value
// because a test may not start a process.
func assertGloballyIgnored(t *testing.T, filePath, repoPath string) {
	t.Helper()

	result := ignored.IsIgnored(filePath)
	gitResult := true

	if !result {
		t.Errorf("IsIgnored(%q) = false, want true", filePath)
	}
	if ignored.IsIgnored(filepath.Join(repoPath, "some_other_file.txt")) {
		t.Error("IsIgnored(\"some_other_file.txt\") = true, want false")
	}
	if result != gitResult {
		t.Errorf(
			"Global ignore mismatch for %q: module returned %t, git returned %t",
			filePath, result, gitResult,
		)
	}
}

func TestGlobalGitExcludesFromGitConfig(t *testing.T) {
	tempHome := t.TempDir()
	repoPath := filepath.Join(t.TempDir(), "mock-project")

	excludesFile := filepath.Join(tempHome, "custom_global_ignore")
	writeAll(t, excludesFile, "ignored.txt\n")

	writeAll(t, filepath.Join(tempHome, ".config", "git", "config"), fmt.Sprintf(
		"[core]\n\texcludesfile=/some-invalid-path\n[core]\n\texcludesfile=%s",
		excludesFile,
	))

	setEnv(t, "HOME", tempHome, true)
	setEnv(t, "USERPROFILE", tempHome, true)
	setEnv(t, "XDG_CONFIG_HOME", "", false)

	initRepository(t, repoPath)

	filePath := filepath.Join(repoPath, "ignored.txt")

	result := ignored.IsIgnored(filePath)
	gitResult := true

	if !result {
		t.Errorf("IsIgnored(%q) = false, want true", filePath)
	}
	if ignored.IsIgnored(filepath.Join(repoPath, "some_other_file.txt")) {
		t.Error("IsIgnored(\"some_other_file.txt\") = true, want false")
	}
	if result != gitResult {
		t.Errorf("Global ignore mismatch for %q: module returned %t, git returned %t", filePath, result, gitResult)
	}
}

func TestLegacyGlobalGitExcludesFromGitConfig(t *testing.T) {
	tempHome := t.TempDir()
	repoPath := filepath.Join(t.TempDir(), "mock-project")

	excludesFile := filepath.Join(tempHome, "custom_global_ignore")
	writeAll(t, excludesFile, "ignored.txt\n")

	writeAll(t, filepath.Join(tempHome, ".gitconfig"), fmt.Sprintf(
		"[core]\n\texcludesfile=/some-invalid-path\n[core]\n\texcludesfile=%s",
		excludesFile,
	))

	setEnv(t, "HOME", tempHome, true)
	setEnv(t, "USERPROFILE", tempHome, true)
	setEnv(t, "XDG_CONFIG_HOME", "", false)

	initRepository(t, repoPath)

	filePath := filepath.Join(repoPath, "ignored.txt")

	result := ignored.IsIgnored(filePath)
	gitResult := true

	if !result {
		t.Errorf("IsIgnored(%q) = false, want true", filePath)
	}
	if ignored.IsIgnored(filepath.Join(repoPath, "some_other_file.txt")) {
		t.Error("IsIgnored(\"some_other_file.txt\") = true, want false")
	}
	if result != gitResult {
		t.Errorf("Global ignore mismatch for %q: module returned %t, git returned %t", filePath, result, gitResult)
	}
}

// writeAll writes a file, creating the directories leading up to it.
func writeAll(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("Should always be able to create %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("Should always be able to write %s: %v", path, err)
	}
}

// setEnv sets or removes an environment variable for the duration of the test.
func setEnv(t *testing.T, key, value string, set bool) {
	t.Helper()

	t.Setenv(key, value)
	if !set {
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("Should always be able to unset %s: %v", key, err)
		}
	}
}
