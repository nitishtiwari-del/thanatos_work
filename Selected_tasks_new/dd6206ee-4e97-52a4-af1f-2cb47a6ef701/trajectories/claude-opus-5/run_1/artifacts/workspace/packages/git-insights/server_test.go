package gitinsights

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

func args(pairs ...jsval.Pair) jsval.Value { return jsval.O(pairs...) }

type commitEnv struct {
	date  string
	name  string
	email string
}

// fixture builds the demo repository the ported cases read, plus an empty directory.
func fixture(t *testing.T) (string, string) {
	t.Helper()
	repo := t.TempDir()
	plain := t.TempDir()
	run := func(env commitEnv, gitArgs ...string) {
		t.Helper()
		if env.date == "" {
			env.date = "2026-01-01T10:00:00Z"
		}
		if env.name == "" {
			env.name = "Alice"
		}
		if env.email == "" {
			env.email = "alice@example.com"
		}
		cmd := exec.Command("git", gitArgs...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_DATE="+env.date,
			"GIT_COMMITTER_DATE="+env.date,
			"GIT_AUTHOR_NAME="+env.name,
			"GIT_AUTHOR_EMAIL="+env.email,
			"GIT_COMMITTER_NAME=CI",
			"GIT_COMMITTER_EMAIL=ci@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v (%s)", gitArgs, err, out)
		}
	}
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(repo, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("MkdirAll(%s) failed: %v", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("WriteFile(%s) failed: %v", path, err)
		}
	}
	run(commitEnv{}, "init", "-q", "-b", "main")
	write("src/a.txt", "one\ntwo\nthree\n")
	write("README.md", "# Demo\n")
	run(commitEnv{}, "add", ".")
	run(commitEnv{}, "commit", "-q", "-m", "initial commit")
	write("src/a.txt", "one\ntwo\nthree\nfour\nfive\n")
	run(commitEnv{}, "add", ".")
	run(commitEnv{name: "Bob", email: "bob@example.com", date: "2026-02-01T10:00:00Z"}, "commit", "-q", "-m", "add lines to a")
	if err := os.WriteFile(filepath.Join(repo, "big.bin"), make([]byte, 50000), 0o644); err != nil {
		t.Fatalf("writing big.bin failed: %v", err)
	}
	run(commitEnv{}, "add", ".")
	run(commitEnv{date: "2026-03-01T10:00:00Z"}, "commit", "-q", "-m", "add binary")
	if err := os.Rename(filepath.Join(repo, "src", "a.txt"), filepath.Join(repo, "src", "b.txt")); err != nil {
		t.Fatalf("renaming src/a.txt failed: %v", err)
	}
	run(commitEnv{}, "add", "-A")
	run(commitEnv{name: "Bob", email: "bob@example.com", date: "2026-04-01T10:00:00Z"}, "commit", "-q", "-m", "rename a to b")
	run(commitEnv{}, "rm", "-q", "big.bin")
	run(commitEnv{date: "2026-05-01T10:00:00Z"}, "commit", "-q", "-m", "remove binary")
	run(commitEnv{}, "tag", "v1.0.0")
	run(commitEnv{}, "remote", "add", "origin", "https://user:token@github.com/example/demo.git")
	write("untracked.txt", "x")
	return repo, plain
}

func TestListsTheSixReadOnlyTools(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	tools := c.ListTools()
	names := []string{}
	for _, tool := range tools {
		names = append(names, tool.Name)
		mcptest.Equal(t, "tools/list "+tool.Name+" annotations.readOnlyHint", tool.Annotations.Get("readOnlyHint").Bool(), true)
	}
	sort.Strings(names)
	mcptest.EqualSlice(t, "tools/list names sorted", names, []string{"authors", "blame_summary", "churn", "git_log", "large_files", "repo_summary"})
	mcptest.Equal(t, "initialize serverInfo.name", c.ServerName(), ServerName)
}

func TestRepoSummaryStripsCredentialsAndCounts(t *testing.T) {
	repo, plain := fixture(t)
	c := mcptest.Connect(t, NewServer())
	r := c.CallJSON("repo_summary", args(jsval.P("repo", jsval.S(filepath.Join(repo, "src")))))
	mcptest.Equal(t, "repo_summary branch", r.Get("branch").Str(), "main")
	mcptest.Equal(t, "repo_summary commits", int(r.Get("commits").Num()), 5)
	mcptest.Equal(t, "repo_summary tags", int(r.Get("tags").Num()), 1)
	mcptest.Equal(t, "repo_summary head.subject", r.Get("head").Get("subject").Str(), "remove binary")
	mcptest.Equal(t, "repo_summary remotes", r.Get("remotes").Stringify(0), `[{"name":"origin","url":"https://github.com/example/demo.git"}]`)
	mcptest.Equal(t, "repo_summary work_tree.untracked", int(r.Get("work_tree").Get("untracked").Num()), 1)
	mcptest.Equal(t, "repo_summary work_tree.modified", int(r.Get("work_tree").Get("modified").Num()), 0)

	notRepo := c.Call("repo_summary", args(jsval.P("repo", jsval.S(plain))))
	mcptest.True(t, "repo_summary outside a repository isError", notRepo.IsError)
	mcptest.Match(t, "repo_summary outside a repository message", notRepo.Text, "not inside a git repository")
	missing := c.Call("repo_summary", args(jsval.P("repo", jsval.S(filepath.Join(plain, "nope")))))
	mcptest.True(t, "repo_summary on a missing directory isError", missing.IsError)
}

func TestGitLogFiltersByAuthorPathDateAndMessage(t *testing.T) {
	repo, _ := fixture(t)
	c := mcptest.Connect(t, NewServer())
	all := c.CallJSON("git_log", args(jsval.P("repo", jsval.S(repo)), jsval.P("with_files", jsval.B(true))))
	mcptest.Equal(t, "git_log count", int(all.Get("count").Num()), 5)
	mcptest.Equal(t, "git_log commits[0].subject", all.Get("commits").Items()[0].Get("subject").Str(), "remove binary")
	files := mcptest.StringsOf(all.Get("commits").Items()[4].Get("files"))
	sort.Strings(files)
	mcptest.EqualSlice(t, "git_log commits[4].files sorted", files, []string{"README.md", "src/a.txt"})

	bob := c.CallJSON("git_log", args(jsval.P("repo", jsval.S(repo)), jsval.P("author", jsval.S("bob@"))))
	mcptest.Equal(t, "git_log count for author bob@", int(bob.Get("count").Num()), 2)
	since := c.CallJSON("git_log", args(
		jsval.P("repo", jsval.S(repo)),
		jsval.P("since", jsval.S("2026-03-15")),
		jsval.P("until", jsval.S("2026-04-15")),
	))
	mcptest.EqualSlice(t, "git_log subjects in a date window", mcptest.FieldOf(since.Get("commits"), "subject"), []string{"rename a to b"})
	grep := c.CallJSON("git_log", args(jsval.P("repo", jsval.S(repo)), jsval.P("grep", jsval.S("binary")), jsval.P("limit", jsval.I(1))))
	mcptest.Equal(t, "git_log count with grep and limit", int(grep.Get("count").Num()), 1)
	path := c.CallJSON("git_log", args(jsval.P("repo", jsval.S(repo)), jsval.P("path", jsval.S("README.md"))))
	mcptest.Equal(t, "git_log count for one path", int(path.Get("count").Num()), 1)
	rev := c.CallJSON("git_log", args(jsval.P("repo", jsval.S(repo)), jsval.P("rev", jsval.S("HEAD~3"))))
	mcptest.Equal(t, "git_log count at HEAD~3", int(rev.Get("count").Num()), 2)

	for _, bad := range []jsval.Pair{
		jsval.P("rev", jsval.S("--output=/tmp/x")),
		jsval.P("path", jsval.S("../etc/passwd")),
		jsval.P("path", jsval.S("/abs")),
		jsval.P("author", jsval.S("--all")),
		jsval.P("rev", jsval.S("a..b")),
	} {
		r := c.Call("git_log", args(jsval.P("repo", jsval.S(repo)), bad))
		mcptest.True(t, "git_log with "+bad.Key+"="+bad.Value.Str()+" isError", r.IsError)
	}
}

func TestBlameSummaryAttributesLinesPerAuthor(t *testing.T) {
	repo, _ := fixture(t)
	c := mcptest.Connect(t, NewServer())
	r := c.CallJSON("blame_summary", args(jsval.P("repo", jsval.S(repo)), jsval.P("path", jsval.S("src/b.txt"))))
	mcptest.Equal(t, "blame_summary total_lines", int(r.Get("total_lines").Num()), 5)
	mcptest.Equal(t, "blame_summary commits", int(r.Get("commits").Num()), 2)
	mcptest.Equal(t, "blame_summary authors", r.Get("authors").Stringify(0),
		`[{"author":"Alice","email":"alice@example.com","lines":3,"percent":60,"latest_commit":"2026-01-01T10:00:00.000Z"},`+
			`{"author":"Bob","email":"bob@example.com","lines":2,"percent":40,"latest_commit":"2026-02-01T10:00:00.000Z"}]`)

	old := c.CallJSON("blame_summary", args(
		jsval.P("repo", jsval.S(repo)),
		jsval.P("path", jsval.S("src/a.txt")),
		jsval.P("rev", jsval.S("v1.0.0~2")),
		jsval.P("ignore_whitespace", jsval.B(true)),
	))
	mcptest.Equal(t, "blame_summary total_lines at v1.0.0~2", int(old.Get("total_lines").Num()), 5)
	missing := c.Call("blame_summary", args(jsval.P("repo", jsval.S(repo)), jsval.P("path", jsval.S("nope.txt"))))
	mcptest.True(t, "blame_summary for a missing file isError", missing.IsError)
}

func TestChurnFollowsRenamesAndCountsBinariesAuthorsAggregatesByEmail(t *testing.T) {
	repo, _ := fixture(t)
	c := mcptest.Connect(t, NewServer())
	r := c.CallJSON("churn", args(jsval.P("repo", jsval.S(repo))))
	mcptest.Equal(t, "churn commits_examined", int(r.Get("commits_examined").Num()), 5)
	byFile := map[string]jsval.Value{}
	for _, f := range r.Get("files").Items() {
		byFile[f.Get("file").Str()] = f
	}
	mcptest.Equal(t, "churn src/b.txt commits (the rename is followed)", int(byFile["src/b.txt"].Get("commits").Num()), 3)
	mcptest.Equal(t, "churn src/b.txt added", int(byFile["src/b.txt"].Get("added").Num()), 5)
	mcptest.Equal(t, "churn big.bin binary", byFile["big.bin"].Get("binary").Bool(), true)
	mcptest.Equal(t, "churn big.bin commits", int(byFile["big.bin"].Get("commits").Num()), 2)

	limited := c.CallJSON("churn", args(
		jsval.P("repo", jsval.S(repo)),
		jsval.P("path", jsval.S("src")),
		jsval.P("limit", jsval.I(1)),
		jsval.P("since", jsval.S("2026-01-15")),
	))
	mcptest.Equal(t, "churn file count with limit 1", len(limited.Get("files").Items()), 1)
	mcptest.Equal(t, "churn commits_examined since 2026-01-15", int(limited.Get("commits_examined").Num()), 2)

	a := c.CallJSON("authors", args(jsval.P("repo", jsval.S(repo))))
	mcptest.Equal(t, "authors commits", int(a.Get("commits").Num()), 5)
	mcptest.Equal(t, "authors rows", a.Get("authors").Stringify(0),
		`[{"email":"alice@example.com","name":"Alice","commits":3,"percent":60,"first_commit":"2026-01-01T10:00:00Z","last_commit":"2026-05-01T10:00:00Z"},`+
			`{"email":"bob@example.com","name":"Bob","commits":2,"percent":40,"first_commit":"2026-02-01T10:00:00Z","last_commit":"2026-04-01T10:00:00Z"}]`)
}

func TestLargeFilesReadsTheTreeAndTheWholeHistory(t *testing.T) {
	repo, _ := fixture(t)
	c := mcptest.Connect(t, NewServer())
	tree := c.CallJSON("large_files", args(jsval.P("repo", jsval.S(repo)), jsval.P("limit", jsval.I(2))))
	mcptest.Equal(t, "large_files file count with limit 2", len(tree.Get("files").Items()), 2)
	mcptest.NoneMatch(t, "large_files tree paths (a deleted file is not in the tree)", mcptest.FieldOf(tree.Get("files"), "path"), "^big\\.bin$")
	mcptest.Equal(t, "large_files files[0].path", tree.Get("files").Items()[0].Get("path").Str(), "src/b.txt")

	history := c.CallJSON("large_files", args(
		jsval.P("repo", jsval.S(repo)),
		jsval.P("include_history", jsval.B(true)),
		jsval.P("limit", jsval.I(1)),
	))
	mcptest.Equal(t, "large_files scope with include_history", history.Get("scope").Str(), "history")
	mcptest.Equal(t, "large_files history files[0].path", history.Get("files").Items()[0].Get("path").Str(), "big.bin")
	mcptest.Equal(t, "large_files history files[0].size", int(history.Get("files").Items()[0].Get("size").Num()), 50000)

	atTag := c.CallJSON("large_files", args(jsval.P("repo", jsval.S(repo)), jsval.P("rev", jsval.S("v1.0.0~1"))))
	mcptest.AnyMatch(t, "large_files paths at v1.0.0~1", mcptest.FieldOf(atTag.Get("files"), "path"), "^big\\.bin$")
}

func TestArgumentValidators(t *testing.T) {
	rev, err := SafeRev("", false)
	mcptest.Equal(t, "SafeRev(undefined)", rev, "HEAD")
	if err != nil {
		t.Fatalf("SafeRev(undefined) returned error %v, want HEAD", err)
	}
	for _, good := range [][2]string{{"feature/x-1", "feature/x-1"}, {"HEAD~2^1", "HEAD~2^1"}} {
		got, err := SafeRev(good[0], true)
		if err != nil {
			t.Fatalf("SafeRev(%q) returned error %v, want %q", good[0], err, good[1])
		}
		mcptest.Equal(t, "SafeRev("+good[0]+")", got, good[1])
	}
	for _, bad := range []string{"-x", "main..dev", "refs/heads/x.lock"} {
		if _, err := SafeRev(bad, true); err == nil {
			t.Errorf("SafeRev(%q) returned no error, want one", bad)
		}
	}
	path, err := SafePath("./src/a.ts")
	if err != nil {
		t.Fatalf(`SafePath("./src/a.ts") returned error %v, want "src/a.ts"`, err)
	}
	mcptest.Equal(t, `SafePath("./src/a.ts")`, path, "src/a.ts")
	for _, bad := range []string{"src/../../x", "-rf"} {
		if _, err := SafePath(bad); err == nil {
			t.Errorf("SafePath(%q) returned no error, want one", bad)
		}
	}
	if _, err := SafeText("--help", "author", 200); err == nil {
		t.Errorf(`SafeText("--help") returned no error, want one`)
	}
	if _, err := SafeText("a\nb", "grep", 200); err == nil {
		t.Errorf(`SafeText("a\nb") returned no error, want one`)
	}
	mcptest.Equal(t, `SanitizeRemoteURL("https://user:secret@host/x.git")`,
		SanitizeRemoteURL("https://user:secret@host/x.git"), "https://host/x.git")
	mcptest.Equal(t, `SanitizeRemoteURL("git@github.com:a/b.git")`,
		SanitizeRemoteURL("git@github.com:a/b.git"), "git@github.com:a/b.git")
}

func TestRenameParsing(t *testing.T) {
	for _, tc := range []struct {
		raw     string
		oldPath string
		newPath string
	}{
		{"src/{a.ts => b.ts}", "src/a.ts", "src/b.ts"},
		{"src/{ => lib}/x.ts", "src/x.ts", "src/lib/x.ts"},
		{"a.ts => dir/b.ts", "a.ts", "dir/b.ts"},
	} {
		oldPath, newPath, ok := RenamePaths(tc.raw)
		mcptest.True(t, "RenamePaths("+tc.raw+") recognised", ok)
		mcptest.Equal(t, "RenamePaths("+tc.raw+") old path", oldPath, tc.oldPath)
		mcptest.Equal(t, "RenamePaths("+tc.raw+") new path", newPath, tc.newPath)
	}
	if _, _, ok := RenamePaths("plain.ts"); ok {
		t.Errorf(`RenamePaths("plain.ts") reported a rename, want none`)
	}
}

func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	// An installed bin is a symlink to the executable; the server must still start that way.
	bin, err := filepath.Abs(mcptest.ServerBinary(t, "./cmd/mcp-git-insights"))
	if err != nil {
		t.Fatalf("resolving the server binary path failed: %v", err)
	}
	link := filepath.Join(t.TempDir(), "server-bin")
	if err := os.Symlink(bin, link); err != nil {
		t.Fatalf("symlinking %s to %s failed: %v", bin, link, err)
	}
	c := mcptest.ConnectVia(t, link)
	mcptest.Equal(t, "initialize serverInfo.name through a symlink", c.ServerName(), ServerName)
	mcptest.True(t, "tools/list through a symlink returns tools", len(c.ListTools()) > 0)
}
