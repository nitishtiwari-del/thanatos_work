package ignored_test

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/ryanmab/ignored"
)

// fixturesPath is the path of the fixture repository, relative to this package.
const fixturesPath = "tests/fixtures"

// ExampleIsIgnored checks a path against the ".gitignore" rules of the current repository.
func ExampleIsIgnored() {
	// A repository is only subject to its own ".gitignore" rules when it is a git
	// repository, so the fixture repository is given a ".git" entry.
	os.MkdirAll(fixturesPath+"/mock-project/.git", 0o755)

	fmt.Println(ignored.IsIgnored(fixturesPath + "/mock-project/file.tmp"))

	// Output: true
}

// copyFixtures copies the fixture repository into a new directory, and gives it a ".git"
// entry, so its own ".gitignore" rules apply.
func copyFixtures(t *testing.T) string {
	t.Helper()

	repo := filepath.Join(t.TempDir(), "mock-project")
	if err := copyTree(fixturesPath, filepath.Dir(repo)); err != nil {
		t.Fatalf("copying fixtures: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatalf("creating git entry: %v", err)
	}
	return repo
}

// copyTree copies files from a source directory to a destination directory.
func copyTree(source, destination string) error {
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		from := filepath.Join(source, entry.Name())
		to := filepath.Join(destination, entry.Name())
		if entry.IsDir() {
			if err := copyTree(from, to); err != nil {
				return err
			}
			continue
		}
		content, err := os.ReadFile(from)
		if err != nil {
			return err
		}
		if err := os.WriteFile(to, content, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// TestMatchesGitCheckIgnore checks the verdicts of the fixture repository, which the
// original implementation compared against the git command line interface.
//
// The expectations are recorded from the verdicts of the original implementation, which
// the original test confirmed against "git check-ignore" for each case.
func TestMatchesGitCheckIgnore(t *testing.T) {
	tests := []struct {
		path    string
		ignored bool
	}{
		{
			path:    "root.txt",
			ignored: false,
		},
		{
			path:    "src/root.txt",
			ignored: false,
		},
		{
			path:    "build/artifact.bin",
			ignored: true,
		},
		{
			path:    "src/build/nested.bin",
			ignored: true,
		},
		{
			path:    "tmp/keep.txt",
			ignored: true,
		},
		{
			path:    "src/lib.rs",
			ignored: false,
		},
		{
			path:    "src/main.rs",
			ignored: false,
		},
		{
			path:    "src/module/deep.log",
			ignored: true,
		},
		{
			path:    "src/module/deep_keep.log",
			ignored: true,
		},
		{
			path:    "src/module/a.tmp",
			ignored: true,
		},
		{
			path:    "src/module/b.tmp",
			ignored: true,
		},
		{
			path:    "src/module/file1.txt",
			ignored: true,
		},
		{
			path:    "src/module/fileA.txt",
			ignored: true,
		},
		{
			path:    "fileA.txt",
			ignored: true,
		},
		{
			path:    "file1.txt",
			ignored: true,
		},
		{
			path:    "file9.txt",
			ignored: true,
		},
		{
			path:    "fileZ.txt",
			ignored: true,
		},
		{
			path:    "filex.txt",
			ignored: true,
		},
		{
			path:    "literal/#hash.txt",
			ignored: false,
		},
		{
			path:    "literal/!bang.txt",
			ignored: false,
		},
		{
			path:    "literal/space file.txt",
			ignored: false,
		},
		{
			path:    "vendor/ignored.txt",
			ignored: true,
		},
		{
			path:    "vendor/keep.me",
			ignored: true,
		},
		{
			path:    "foo",
			ignored: true,
		},
		{
			path:    "foo ",
			ignored: false,
		},
		{
			path:    "bar",
			ignored: false,
		},
		{
			path:    "bar ",
			ignored: false,
		},
		{
			path:    "baz/foo/bar",
			ignored: true,
		},
		{
			path:    "build_dir",
			ignored: false,
		},
		{
			path:    "build_dir/file.txt",
			ignored: false,
		},
		{
			path:    "src/build/file.txt",
			ignored: true,
		},
		{
			path:    "other/src/build/file.txt",
			ignored: true,
		},
		{
			path:    "a/b",
			ignored: false,
		},
		{
			path:    "a/x/b",
			ignored: false,
		},
		{
			path:    "a/x/y/b",
			ignored: false,
		},
		{
			path:    "nested/build",
			ignored: false,
		},
		{
			path:    "nested/sub/build",
			ignored: false,
		},
		{
			path:    "file_vs_dir/same",
			ignored: false,
		},
		{
			path:    "file_vs_dir/same_dir/file.txt",
			ignored: false,
		},
		{
			path:    "double_negation/important.tmp",
			ignored: true,
		},
		{
			path:    ".gitignore_should_be_ignored",
			ignored: false,
		},
		{
			path:    "emptydir",
			ignored: false,
		},
		{
			path:    "file1.dat",
			ignored: false,
		},
		{
			path:    "file12.dat",
			ignored: false,
		},
		{
			path:    "x/y/z/globfoo.txt",
			ignored: true,
		},
		{
			path:    "globdir/subdir/file.txt",
			ignored: true,
		},
		{
			path:    "a/b/c/globbar.txt",
			ignored: true,
		},
		{
			path:    "anchored.txt",
			ignored: true,
		},
		{
			path:    "src/anchored.txt",
			ignored: false,
		},
		{
			path:    "dironly/sub/file.txt",
			ignored: true,
		},
		{
			path:    "dironly",
			ignored: true,
		},
		{
			path:    "literal/file*.txt",
			ignored: true,
		},
		{
			path:    "literal/file?.txt",
			ignored: true,
		},
		{
			path:    "literal/file[abc].txt",
			ignored: true,
		},
		{
			path:    "literal/filea.txt",
			ignored: true,
		},
		{
			path:    "precedence.log",
			ignored: true,
		},
		{
			path:    "important.log",
			ignored: false,
		},
		{
			path:    "pruned/deep/keep.txt",
			ignored: true,
		},
		{
			path:    "deep/a/b/c/match.txt",
			ignored: false,
		},
		{
			path:    "deep/match.txt",
			ignored: false,
		},
		{
			path:    "prefix/a/b/suffix.log",
			ignored: true,
		},
		{
			path:    "prefix/suffix.log",
			ignored: true,
		},
		{
			path:    "anydepth/x/y/z/file.tmp",
			ignored: true,
		},
		{
			path:    "file.tmp",
			ignored: true,
		},
		{
			path:    "dirslash",
			ignored: false,
		},
		{
			path:    "dirslash/file.txt",
			ignored: false,
		},
		{
			path:    "dirslash_file",
			ignored: false,
		},
		{
			path:    "escaped/space\\ ",
			ignored: false,
		},
		{
			path:    "escaped/space ",
			ignored: false,
		},
		{
			path:    "escaped/space",
			ignored: false,
		},
		{
			path:    "escaped/!literal.txt",
			ignored: false,
		},
		{
			path:    "escaped/#literal.txt",
			ignored: false,
		},
		{
			path:    "multi/slash/file.txt",
			ignored: false,
		},
		{
			path:    "reinclude/keep.txt",
			ignored: false,
		},
		{
			path:    "reinclude/other.txt",
			ignored: false,
		},
		{
			path:    "prune_dir/deep/file.txt",
			ignored: false,
		},
		{
			path:    "prune_dir/deep/important.txt",
			ignored: false,
		},
		{
			path:    "escaped/back\\slash.txt",
			ignored: false,
		},
		{
			path:    "escaped/back-slash.txt",
			ignored: false,
		},
		{
			path:    "escaped/back\\-slash.txt",
			ignored: false,
		},
		{
			path:    "charclass/filea.log",
			ignored: true,
		},
		{
			path:    "charclass/filed.log",
			ignored: true,
		},
		{
			path:    "qmark/file1.txt",
			ignored: true,
		},
		{
			path:    "qmark/file12.txt",
			ignored: false,
		},
		{
			path:    "range/file5.txt",
			ignored: true,
		},
		{
			path:    "range/filex.txt",
			ignored: true,
		},
		{
			path:    "anchored_dir/file.txt",
			ignored: false,
		},
		{
			path:    "sub/anchored_dir/file.txt",
			ignored: false,
		},
		{
			path:    "trailing_space/foo",
			ignored: true,
		},
		{
			path:    "trailing_space/foo ",
			ignored: false,
		},
		{
			path:    "double_star_root/file.txt",
			ignored: false,
		},
		{
			path:    "dotfile_root/.hidden.txt",
			ignored: false,
		},
		{
			path:    "dotfile_dir/.hidden.txt",
			ignored: false,
		},
		{
			path:    "builder",
			ignored: false,
		},
		{
			path:    "build",
			ignored: true,
		},
		{
			path:    "unicode/fileé.txt",
			ignored: false,
		},
		{
			path:    "ignored_outside_git_root.txt",
			ignored: false,
		},
		{
			path:    "ignored_by_repo_level_exclude.txt",
			ignored: false,
		},
	}

	for index, test := range tests {
		t.Run(caseName(index), func(t *testing.T) {
			// Each case assesses its own copy of the fixture repository, as the original
			// test does.
			repo := copyFixtures(t)

			got := ignored.IsIgnored(filepath.Join(repo, test.path))
			if got != test.ignored {
				t.Fatalf("IsIgnored(%q) = %t, want %t", test.path, got, test.ignored)
			}
		})
	}
}

// TestHandlesNegation checks that a negated pattern does not ignore a path, but also that
// a pattern inside an ignored directory still does.
func TestHandlesNegation(t *testing.T) {
	repo := copyFixtures(t)

	notNegated := filepath.Join(repo, "double_negation", "important.tmp")
	negated := filepath.Join(repo, "important.log")

	if !ignored.IsIgnored(notNegated) {
		t.Fatalf("IsIgnored(%q) = false, want true", notNegated)
	}
	if ignored.IsIgnored(negated) {
		t.Fatalf("IsIgnored(%q) = true, want false", negated)
	}
}

// TestObservesRecursiveGitRootsWhenIgnoring checks that a repository inside another
// repository is not subject to the ignore rules of the repository containing it.
func TestObservesRecursiveGitRootsWhenIgnoring(t *testing.T) {
	// A parent git root (above the fixture repository) is created, so the ".gitignore"
	// listing "ignored_outside_git_root.txt" is inside a git root, and so applicable to the
	// fixture repository, if there wasn't a child git root inside of it.
	dir := t.TempDir()
	if err := copyTree(fixturesPath, dir); err != nil {
		t.Fatalf("copying fixtures: %v", err)
	}
	repo := filepath.Join(dir, "mock-project")

	// The parent root, and then the child root, which resets the decision.
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatalf("creating parent git entry: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatalf("creating child git entry: %v", err)
	}

	// The file shouldn't be ignored, as even though the ".gitignore" which ignores it is
	// now inside a git root too, there's still a child git root which resets the decision.
	file := filepath.Join(repo, "ignored_outside_git_root.txt")
	if ignored.IsIgnored(file) {
		t.Fatalf("IsIgnored(%q) = true, want false", file)
	}
}

// TestObservesIgnoresInGitRoot checks that the exclude file of the git root
// (".git/info/exclude") is observed.
func TestObservesIgnoresInGitRoot(t *testing.T) {
	repo := copyFixtures(t)

	file := filepath.Join(repo, "ignored_by_repo_level_exclude.txt")

	// Write into the root level ignore patterns.
	exclude := filepath.Join(repo, ".git", "info", "exclude")
	if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
		t.Fatalf("creating info directory: %v", err)
	}
	if err := os.WriteFile(exclude, []byte("ignored_by_repo_level_exclude.txt"), 0o644); err != nil {
		t.Fatalf("writing exclude file: %v", err)
	}

	// The file is ignored, as it is listed in ".git/info/exclude".
	if !ignored.IsIgnored(file) {
		t.Fatalf("IsIgnored(%q) = false, want true", file)
	}
}

// TestObservesRecursiveGitRootsWhenEvaluatingExcludesListedInRoot checks that the exclude
// file of a repository containing another repository does not apply to the inner
// repository.
func TestObservesRecursiveGitRootsWhenEvaluatingExcludesListedInRoot(t *testing.T) {
	dir := t.TempDir()
	if err := copyTree(fixturesPath, dir); err != nil {
		t.Fatalf("copying fixtures: %v", err)
	}
	repo := filepath.Join(dir, "mock-project")
	file := filepath.Join(repo, "ignored_by_repo_level_exclude.txt")

	// The parent root.
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatalf("creating parent git entry: %v", err)
	}

	// Write into the parent root level ignore patterns.
	exclude := filepath.Join(dir, ".git", "info", "exclude")
	if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
		t.Fatalf("creating info directory: %v", err)
	}
	if err := os.WriteFile(exclude, []byte("ignored_by_repo_level_exclude.txt"), 0o644); err != nil {
		t.Fatalf("writing exclude file: %v", err)
	}

	// The child root, which resets the decision.
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatalf("creating child git entry: %v", err)
	}

	// The file shouldn't be ignored, as even though there is a ".git/info/exclude" at the
	// parent which ignores it, there's still a child git root which resets the decision.
	if ignored.IsIgnored(file) {
		t.Fatalf("IsIgnored(%q) = true, want false", file)
	}
}

// TestGlobalGitExcludesFromDefaultPaths checks that the global ignore file is read from the
// user's configuration directory, and from the configuration directory of the desktop
// environment when one is given.
func TestGlobalGitExcludesFromDefaultPaths(t *testing.T) {
	home := t.TempDir()
	xdg := t.TempDir()
	repoDir := t.TempDir()
	repo := filepath.Join(repoDir, "mock-project")

	if err := copyTree(fixturesPath, repoDir); err != nil {
		t.Fatalf("copying fixtures: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatalf("creating git entry: %v", err)
	}

	homeIgnore := filepath.Join(home, ".config", "git", "ignore")
	if err := os.MkdirAll(filepath.Dir(homeIgnore), 0o755); err != nil {
		t.Fatalf("creating config directory: %v", err)
	}
	if err := os.WriteFile(homeIgnore, []byte("home_ignored.txt\n"), 0o644); err != nil {
		t.Fatalf("writing home ignore file: %v", err)
	}

	xdgIgnore := filepath.Join(xdg, "git", "ignore")
	if err := os.MkdirAll(filepath.Dir(xdgIgnore), 0o755); err != nil {
		t.Fatalf("creating config directory: %v", err)
	}
	if err := os.WriteFile(xdgIgnore, []byte("xdg_ignored.txt\n"), 0o644); err != nil {
		t.Fatalf("writing xdg ignore file: %v", err)
	}

	// Without a configuration directory for the desktop environment, the home directory's
	// configuration directory is used.
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	file := filepath.Join(repo, "home_ignored.txt")
	if !ignored.IsIgnored(file) {
		t.Fatalf("IsIgnored(%q) = false, want true", file)
	}
	other := filepath.Join(repo, "some_other_file.txt")
	if ignored.IsIgnored(other) {
		t.Fatalf("IsIgnored(%q) = true, want false", other)
	}

	// With a configuration directory for the desktop environment, that is used instead.
	t.Setenv("XDG_CONFIG_HOME", xdg)

	file = filepath.Join(repo, "xdg_ignored.txt")
	if !ignored.IsIgnored(file) {
		t.Fatalf("IsIgnored(%q) = false, want true", file)
	}
	other = filepath.Join(repo, "some_other_file.txt")
	if ignored.IsIgnored(other) {
		t.Fatalf("IsIgnored(%q) = true, want false", other)
	}
}

// TestGlobalGitExcludesFromGitConfig checks that the global ignore file named by
// "core.excludesfile" in the global git config file is read, and that the last definition
// wins.
func TestGlobalGitExcludesFromGitConfig(t *testing.T) {
	home := t.TempDir()
	repoDir := t.TempDir()
	repo := filepath.Join(repoDir, "mock-project")

	if err := copyTree(fixturesPath, repoDir); err != nil {
		t.Fatalf("copying fixtures: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatalf("creating git entry: %v", err)
	}

	excludesFile := filepath.Join(home, "custom_global_ignore")
	if err := os.WriteFile(excludesFile, []byte("ignored.txt\n"), 0o644); err != nil {
		t.Fatalf("writing excludes file: %v", err)
	}

	// The first definition points at a path which doesn't exist, and the last one wins.
	config := filepath.Join(home, ".config", "git", "config")
	if err := os.MkdirAll(filepath.Dir(config), 0o755); err != nil {
		t.Fatalf("creating config directory: %v", err)
	}
	contents := "[core]\n\texcludesfile=/some-invalid-path\n[core]\n\texcludesfile=" + excludesFile + "\n"
	if err := os.WriteFile(config, []byte(contents), 0o644); err != nil {
		t.Fatalf("writing git config file: %v", err)
	}

	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	file := filepath.Join(repo, "ignored.txt")
	if !ignored.IsIgnored(file) {
		t.Fatalf("IsIgnored(%q) = false, want true", file)
	}
	other := filepath.Join(repo, "some_other_file.txt")
	if ignored.IsIgnored(other) {
		t.Fatalf("IsIgnored(%q) = true, want false", other)
	}
}

// TestLegacyGlobalGitExcludesFromGitConfig checks that the global ignore file named by
// "core.excludesfile" in the legacy global git config file is read.
func TestLegacyGlobalGitExcludesFromGitConfig(t *testing.T) {
	home := t.TempDir()
	repoDir := t.TempDir()
	repo := filepath.Join(repoDir, "mock-project")

	if err := copyTree(fixturesPath, repoDir); err != nil {
		t.Fatalf("copying fixtures: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatalf("creating git entry: %v", err)
	}

	excludesFile := filepath.Join(home, "custom_global_ignore")
	if err := os.WriteFile(excludesFile, []byte("ignored.txt\n"), 0o644); err != nil {
		t.Fatalf("writing excludes file: %v", err)
	}

	config := filepath.Join(home, ".gitconfig")
	contents := "[core]\n\texcludesfile=/some-invalid-path\n[core]\n\texcludesfile=" + excludesFile + "\n"
	if err := os.WriteFile(config, []byte(contents), 0o644); err != nil {
		t.Fatalf("writing git config file: %v", err)
	}

	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	file := filepath.Join(repo, "ignored.txt")
	if !ignored.IsIgnored(file) {
		t.Fatalf("IsIgnored(%q) = false, want true", file)
	}
	other := filepath.Join(repo, "some_other_file.txt")
	if ignored.IsIgnored(other) {
		t.Fatalf("IsIgnored(%q) = true, want false", other)
	}
}

// TestConcurrentUse checks that the process wide evaluator is safe for concurrent use.
func TestConcurrentUse(t *testing.T) {
	repo := copyFixtures(t)

	// The paths which are assessed concurrently, with the verdicts of the original
	// implementation.
	paths := []struct {
		path    string
		ignored bool
	}{
		{path: "file.tmp", ignored: true},
		{path: "vendor/keep.me", ignored: true},
		{path: "important.log", ignored: false},
		{path: "root.txt", ignored: false},
	}

	const workers = 8
	const assessments = 32

	var wait sync.WaitGroup
	wait.Add(workers)
	for range workers {
		go func() {
			defer wait.Done()
			for range assessments {
				for _, test := range paths {
					file := filepath.Join(repo, test.path)
					if got := ignored.IsIgnored(file); got != test.ignored {
						t.Errorf("IsIgnored(%q) = %t, want %t", test.path, got, test.ignored)
					}
				}
			}
		}()
	}
	wait.Wait()
}

// caseName returns the name of the case with the given index, starting at one.
func caseName(index int) string {
	return "case_" + itoa(index+1)
}

// itoa converts a number to its decimal representation.
func itoa(value int) string {
	if value < 10 {
		return string(rune('0' + value))
	}
	return itoa(value/10) + string(rune('0'+value%10))
}
