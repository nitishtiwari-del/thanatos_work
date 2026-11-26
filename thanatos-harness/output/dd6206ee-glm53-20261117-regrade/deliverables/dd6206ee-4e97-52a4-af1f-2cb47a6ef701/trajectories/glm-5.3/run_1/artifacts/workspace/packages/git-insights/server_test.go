package gitinsights_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
	"github.com/basitalisandhu/dev-mcp-servers/packages/git-insights"
)

// fixture is the repository the upstream test builds.
type fixture struct {
	repo  string
	plain string
}

// buildFixture creates the two directories the upstream test's before() hook
// creates, with the same commits, authors and dates.
func buildFixture(t *testing.T) *fixture {
	t.Helper()
	base := t.TempDir()
	repo := filepath.Join(base, "repo")
	plain := filepath.Join(base, "plain")
	for _, dir := range []string{repo, plain} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("creating %s: %v", dir, err)
		}
	}
	git := func(args []string, env map[string]string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_DATE=2026-01-01T10:00:00Z",
			"GIT_COMMITTER_DATE=2026-01-01T10:00:00Z",
			"GIT_AUTHOR_NAME=Alice",
			"GIT_AUTHOR_EMAIL=alice@example.com",
			"GIT_COMMITTER_NAME=CI",
			"GIT_COMMITTER_EMAIL=ci@example.com",
		)
		for k, v := range env {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
		cmd.Stdout = nil
		cmd.Stderr = nil
		if err := cmd.Run(); err != nil {
			t.Fatalf("git %s: %v", strings.Join(args, " "), err)
		}
	}
	write := func(rel, text string) {
		t.Helper()
		p := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("creating %s: %v", filepath.Dir(p), err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatalf("writing %s: %v", p, err)
		}
	}
	bobEnv := map[string]string{
		"GIT_AUTHOR_NAME":     "Bob",
		"GIT_AUTHOR_EMAIL":    "bob@example.com",
		"GIT_COMMITTER_NAME":  "Bob",
		"GIT_COMMITTER_EMAIL": "bob@example.com",
	}
	marchEnv := map[string]string{
		"GIT_AUTHOR_DATE":    "2026-03-01T10:00:00Z",
		"GIT_COMMITTER_DATE": "2026-03-01T10:00:00Z",
	}
	git([]string{"init", "-q", "-b", "main"}, nil)
	write("src/a.txt", "one\ntwo\nthree\n")
	write("README.md", "# Demo\n")
	git([]string{"add", "."}, nil)
	git([]string{"commit", "-q", "-m", "initial commit"}, nil)
	write("src/a.txt", "one\ntwo\nthree\nfour\nfive\n")
	git([]string{"add", "."}, nil)
	bobEnv["GIT_AUTHOR_DATE"] = "2026-02-01T10:00:00Z"
	bobEnv["GIT_COMMITTER_DATE"] = "2026-02-01T10:00:00Z"
	git([]string{"commit", "-q", "-m", "add lines to a"}, bobEnv)
	if err := os.WriteFile(filepath.Join(repo, "big.bin"), make([]byte, 50000), 0o644); err != nil {
		t.Fatalf("writing big.bin: %v", err)
	}
	git([]string{"add", "."}, nil)
	git([]string{"commit", "-q", "-m", "add binary"}, marchEnv)
	if err := os.Rename(filepath.Join(repo, "src", "a.txt"), filepath.Join(repo, "src", "b.txt")); err != nil {
		t.Fatalf("renaming a.txt: %v", err)
	}
	git([]string{"add", "-A"}, nil)
	bobEnv["GIT_AUTHOR_DATE"] = "2026-04-01T10:00:00Z"
	bobEnv["GIT_COMMITTER_DATE"] = "2026-04-01T10:00:00Z"
	git([]string{"commit", "-q", "-m", "rename a to b"}, bobEnv)
	git([]string{"rm", "-q", "big.bin"}, nil)
	mayEnv := map[string]string{
		"GIT_AUTHOR_DATE":    "2026-05-01T10:00:00Z",
		"GIT_COMMITTER_DATE": "2026-05-01T10:00:00Z",
	}
	git([]string{"commit", "-q", "-m", "remove binary"}, mayEnv)
	git([]string{"tag", "v1.0.0"}, nil)
	git([]string{"remote", "add", "origin", "https://user:token@github.com/example/demo.git"}, nil)
	if err := os.WriteFile(filepath.Join(repo, "untracked.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("writing untracked.txt: %v", err)
	}
	return &fixture{repo: repo, plain: plain}
}

type session struct {
	conn *mcptest.Conn
	info map[string]any
}

func connected(t *testing.T) (*session, func()) {
	t.Helper()
	c := mcptest.New(t, gitinsights.NewServer())
	info := c.Initialize()
	return &session{conn: c, info: info}, func() { c.Close() }
}

func stringAt(t *testing.T, m map[string]any, key string) string {
	t.Helper()
	v, _ := m[key].(string)
	return v
}

func numberAt(t *testing.T, m map[string]any, key string) float64 {
	t.Helper()
	v, ok := m[key].(float64)
	if !ok {
		t.Fatalf("result key %q: got %T (%v), want number", key, m[key], m[key])
	}
	return v
}

func arrayOf(t *testing.T, m map[string]any, key string) []any {
	t.Helper()
	v, ok := m[key].([]any)
	if !ok {
		t.Fatalf("result key %q: got %T (%v), want array", key, m[key], m[key])
	}
	return v
}

func objAt(t *testing.T, v any) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("expected an object, got %T (%v)", v, v)
	}
	return m
}

// TestListsTheSixReadOnlyTools ports "lists the six read-only tools".
func TestListsTheSixReadOnlyTools(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	tools := s.conn.ListTools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	want := []string{"authors", "blame_summary", "churn", "git_log", "large_files", "repo_summary"}
	if len(names) != len(want) {
		t.Fatalf("client.listTools: got %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("client.listTools: got %v, want %v", names, want)
		}
	}
	if name := stringAt(t, s.info, "name"); name != gitinsights.ServerName {
		t.Fatalf("initialize serverInfo.name: got %q, want %q", name, gitinsights.ServerName)
	}
	// The upstream test also asserts every tool is annotated read-only, which
	// the tools/list payload reports as annotations.readOnlyHint.
	ann := s.conn.ListToolAnnotations(t)
	for name, readOnly := range ann {
		if readOnly != true {
			t.Fatalf("client.listTools: annotations.readOnlyHint for %s: got %v, want true", name, readOnly)
		}
	}
}

// TestRepoSummaryStripsCredentialsAndCounts ports "repo_summary strips
// credentials and counts".
func TestRepoSummaryStripsCredentialsAndCounts(t *testing.T) {
	f := buildFixture(t)
	s, closeConn := connected(t)
	defer closeConn()

	r := s.conn.CallTool("repo_summary", map[string]any{"repo": filepath.Join(f.repo, "src")})
	if r.IsError {
		t.Fatalf("repo_summary: unexpected error %q", r.Text)
	}
	if got := stringAt(t, r.JSON, "branch"); got != "main" {
		t.Fatalf("repo_summary.branch: got %q, want %q", got, "main")
	}
	if got := numberAt(t, r.JSON, "commits"); got != 5 {
		t.Fatalf("repo_summary.commits: got %v, want 5", got)
	}
	if got := numberAt(t, r.JSON, "tags"); got != 1 {
		t.Fatalf("repo_summary.tags: got %v, want 1", got)
	}
	head := objAt(t, r.JSON["head"])
	if got := stringAt(t, head, "subject"); got != "remove binary" {
		t.Fatalf("repo_summary.head.subject: got %q, want %q", got, "remove binary")
	}
	remotes := arrayOf(t, r.JSON, "remotes")
	if len(remotes) != 1 {
		t.Fatalf("repo_summary.remotes: got %v, want one entry", remotes)
	}
	remote := objAt(t, remotes[0])
	if got := stringAt(t, remote, "name"); got != "origin" {
		t.Fatalf("repo_summary.remotes[0].name: got %q, want %q", got, "origin")
	}
	if got := stringAt(t, remote, "url"); got != "https://github.com/example/demo.git" {
		t.Fatalf("repo_summary.remotes[0].url: got %q, want credentials stripped", got)
	}
	workTree := objAt(t, r.JSON["work_tree"])
	if got := numberAt(t, workTree, "untracked"); got != 1 {
		t.Fatalf("repo_summary.work_tree.untracked: got %v, want 1", got)
	}
	if got := numberAt(t, workTree, "modified"); got != 0 {
		t.Fatalf("repo_summary.work_tree.modified: got %v, want 0", got)
	}
	notRepo := s.conn.CallTool("repo_summary", map[string]any{"repo": f.plain})
	if !notRepo.IsError {
		t.Fatalf("repo_summary(plain dir): got success, want isError")
	}
	if !strings.Contains(notRepo.Text, "not inside a git repository") {
		t.Fatalf("repo_summary(plain dir): got %q, want match on /not inside a git repository/", notRepo.Text)
	}
	missing := s.conn.CallTool("repo_summary", map[string]any{"repo": filepath.Join(f.plain, "nope")})
	if !missing.IsError {
		t.Fatalf("repo_summary(missing dir): got success, want isError")
	}
}

// TestGitLogFiltersByAuthorPathDateAndMessage ports "git_log filters by
// author, path, date and message".
func TestGitLogFiltersByAuthorPathDateAndMessage(t *testing.T) {
	f := buildFixture(t)
	s, closeConn := connected(t)
	defer closeConn()

	all := s.conn.CallTool("git_log", map[string]any{"repo": f.repo, "with_files": true})
	if all.IsError {
		t.Fatalf("git_log: unexpected error %q", all.Text)
	}
	if got := numberAt(t, all.JSON, "count"); got != 5 {
		t.Fatalf("git_log.count: got %v, want 5", got)
	}
	commits := arrayOf(t, all.JSON, "commits")
	first := objAt(t, commits[0])
	if got := stringAt(t, first, "subject"); got != "remove binary" {
		t.Fatalf("git_log.commits[0].subject: got %q, want %q", got, "remove binary")
	}
	last := objAt(t, commits[4])
	files, ok := last["files"].([]any)
	if !ok {
		t.Fatalf("git_log.commits[4].files: got %T (%v), want array", last["files"], last["files"])
	}
	names := make([]string, 0, len(files))
	for _, f := range files {
		if s, ok := f.(string); ok {
			names = append(names, s)
		}
	}
	sort.Strings(names)
	if strings.Join(names, ",") != "README.md,src/a.txt" {
		t.Fatalf("git_log.commits[4].files: got %v, want [README.md src/a.txt]", names)
	}

	bob := s.conn.CallTool("git_log", map[string]any{"repo": f.repo, "author": "bob@"})
	if bob.IsError {
		t.Fatalf("git_log(author bob@): unexpected error %q", bob.Text)
	}
	if got := numberAt(t, bob.JSON, "count"); got != 2 {
		t.Fatalf("git_log(author bob@).count: got %v, want 2", got)
	}

	since := s.conn.CallTool("git_log", map[string]any{"repo": f.repo, "since": "2026-03-15", "until": "2026-04-15"})
	if since.IsError {
		t.Fatalf("git_log(since/until): unexpected error %q", since.Text)
	}
	subjects := []string{}
	for _, c := range arrayOf(t, since.JSON, "commits") {
		subjects = append(subjects, stringAt(t, objAt(t, c), "subject"))
	}
	if strings.Join(subjects, ",") != "rename a to b" {
		t.Fatalf("git_log(since/until).commits: got %v, want [rename a to b]", subjects)
	}

	grep := s.conn.CallTool("git_log", map[string]any{"repo": f.repo, "grep": "binary", "limit": 1})
	if grep.IsError {
		t.Fatalf("git_log(grep binary): unexpected error %q", grep.Text)
	}
	if got := numberAt(t, grep.JSON, "count"); got != 1 {
		t.Fatalf("git_log(grep binary).count: got %v, want 1", got)
	}

	path := s.conn.CallTool("git_log", map[string]any{"repo": f.repo, "path": "README.md"})
	if path.IsError {
		t.Fatalf("git_log(path): unexpected error %q", path.Text)
	}
	if got := numberAt(t, path.JSON, "count"); got != 1 {
		t.Fatalf("git_log(path README.md).count: got %v, want 1", got)
	}

	rev := s.conn.CallTool("git_log", map[string]any{"repo": f.repo, "rev": "HEAD~3"})
	if rev.IsError {
		t.Fatalf("git_log(rev HEAD~3): unexpected error %q", rev.Text)
	}
	if got := numberAt(t, rev.JSON, "count"); got != 2 {
		t.Fatalf("git_log(rev HEAD~3).count: got %v, want 2", got)
	}

	badArgs := []map[string]any{
		{"repo": f.repo, "rev": "--output=/tmp/x"},
		{"repo": f.repo, "path": "../etc/passwd"},
		{"repo": f.repo, "path": "/abs"},
		{"repo": f.repo, "author": "--all"},
		{"repo": f.repo, "rev": "a..b"},
	}
	for _, bad := range badArgs {
		r := s.conn.CallTool("git_log", bad)
		if !r.IsError {
			t.Fatalf("git_log(%v): got success, want isError", bad)
		}
	}
}

// TestBlameSummaryAttributesLinesPerAuthor ports "blame_summary attributes
// lines per author".
func TestBlameSummaryAttributesLinesPerAuthor(t *testing.T) {
	f := buildFixture(t)
	s, closeConn := connected(t)
	defer closeConn()

	r := s.conn.CallTool("blame_summary", map[string]any{"repo": f.repo, "path": "src/b.txt"})
	if r.IsError {
		t.Fatalf("blame_summary: unexpected error %q", r.Text)
	}
	if got := numberAt(t, r.JSON, "total_lines"); got != 5 {
		t.Fatalf("blame_summary.total_lines: got %v, want 5", got)
	}
	if got := numberAt(t, r.JSON, "commits"); got != 2 {
		t.Fatalf("blame_summary.commits: got %v, want 2", got)
	}
	authors := arrayOf(t, r.JSON, "authors")
	if len(authors) != 2 {
		t.Fatalf("blame_summary.authors: got %v, want two authors", authors)
	}
	a0 := objAt(t, authors[0])
	if got := stringAt(t, a0, "author"); got != "Alice" {
		t.Fatalf("blame_summary.authors[0].author: got %q, want %q", got, "Alice")
	}
	if got := numberAt(t, a0, "lines"); got != 3 {
		t.Fatalf("blame_summary.authors[0].lines: got %v, want 3", got)
	}
	if got := numberAt(t, a0, "percent"); got != 60 {
		t.Fatalf("blame_summary.authors[0].percent: got %v, want 60", got)
	}
	a1 := objAt(t, authors[1])
	if got := stringAt(t, a1, "author"); got != "Bob" {
		t.Fatalf("blame_summary.authors[1].author: got %q, want %q", got, "Bob")
	}
	if got := numberAt(t, a1, "lines"); got != 2 {
		t.Fatalf("blame_summary.authors[1].lines: got %v, want 2", got)
	}
	if got := numberAt(t, a1, "percent"); got != 40 {
		t.Fatalf("blame_summary.authors[1].percent: got %v, want 40", got)
	}
	if got := stringAt(t, a1, "latest_commit"); got != "2026-02-01T10:00:00.000Z" {
		t.Fatalf("blame_summary.authors[1].latest_commit: got %q, want %q", got, "2026-02-01T10:00:00.000Z")
	}

	old := s.conn.CallTool("blame_summary", map[string]any{"repo": f.repo, "path": "src/a.txt", "rev": "v1.0.0~2", "ignore_whitespace": true})
	if old.IsError {
		t.Fatalf("blame_summary(old rev): unexpected error %q", old.Text)
	}
	if got := numberAt(t, old.JSON, "total_lines"); got != 5 {
		t.Fatalf("blame_summary(old rev).total_lines: got %v, want 5", got)
	}
	missing := s.conn.CallTool("blame_summary", map[string]any{"repo": f.repo, "path": "nope.txt"})
	if !missing.IsError {
		t.Fatalf("blame_summary(missing file): got success, want isError")
	}
}

// TestChurnFollowsRenamesAndCountsBinariesAuthorsAggregatesByEmail ports
// "churn follows renames and counts binaries; authors aggregates by email".
func TestChurnFollowsRenamesAndCountsBinariesAuthorsAggregatesByEmail(t *testing.T) {
	f := buildFixture(t)
	s, closeConn := connected(t)
	defer closeConn()

	r := s.conn.CallTool("churn", map[string]any{"repo": f.repo})
	if r.IsError {
		t.Fatalf("churn: unexpected error %q", r.Text)
	}
	if got := numberAt(t, r.JSON, "commits_examined"); got != 5 {
		t.Fatalf("churn.commits_examined: got %v, want 5", got)
	}
	byFile := map[string]map[string]any{}
	for _, entry := range arrayOf(t, r.JSON, "files") {
		m := objAt(t, entry)
		byFile[stringAt(t, m, "file")] = m
	}
	b, ok := byFile["src/b.txt"]
	if !ok {
		t.Fatalf("churn.files: no src/b.txt entry (rename is followed to the new name); got %v", byFile)
	}
	if got := numberAt(t, b, "commits"); got != 3 {
		t.Fatalf("churn.files[src/b.txt].commits: got %v, want 3 (rename is followed)", got)
	}
	if got := numberAt(t, b, "added"); got != 5 {
		t.Fatalf("churn.files[src/b.txt].added: got %v, want 5", got)
	}
	bin, ok := byFile["big.bin"]
	if !ok {
		t.Fatalf("churn.files: no big.bin entry; got %v", byFile)
	}
	if bin["binary"] != true {
		t.Fatalf("churn.files[big.bin].binary: got %v, want true", bin["binary"])
	}
	if got := numberAt(t, bin, "commits"); got != 2 {
		t.Fatalf("churn.files[big.bin].commits: got %v, want 2", got)
	}

	limited := s.conn.CallTool("churn", map[string]any{"repo": f.repo, "path": "src", "limit": 1, "since": "2026-01-15"})
	if limited.IsError {
		t.Fatalf("churn(limited): unexpected error %q", limited.Text)
	}
	if got := len(arrayOf(t, limited.JSON, "files")); got != 1 {
		t.Fatalf("churn(limited).files: got %d entries, want 1", got)
	}
	if got := numberAt(t, limited.JSON, "commits_examined"); got != 2 {
		t.Fatalf("churn(limited).commits_examined: got %v, want 2", got)
	}

	a := s.conn.CallTool("authors", map[string]any{"repo": f.repo})
	if a.IsError {
		t.Fatalf("authors: unexpected error %q", a.Text)
	}
	if got := numberAt(t, a.JSON, "commits"); got != 5 {
		t.Fatalf("authors.commits: got %v, want 5", got)
	}
	authors := arrayOf(t, a.JSON, "authors")
	if len(authors) != 2 {
		t.Fatalf("authors.authors: got %v, want two authors", authors)
	}
	x0 := objAt(t, authors[0])
	if got := stringAt(t, x0, "email"); got != "alice@example.com" {
		t.Fatalf("authors.authors[0].email: got %q, want %q", got, "alice@example.com")
	}
	if got := numberAt(t, x0, "commits"); got != 3 {
		t.Fatalf("authors.authors[0].commits: got %v, want 3", got)
	}
	if got := numberAt(t, x0, "percent"); got != 60 {
		t.Fatalf("authors.authors[0].percent: got %v, want 60", got)
	}
	if got := stringAt(t, x0, "first_commit"); got != "2026-01-01T10:00:00Z" {
		t.Fatalf("authors.authors[0].first_commit: got %q, want %q", got, "2026-01-01T10:00:00Z")
	}
	if got := stringAt(t, x0, "last_commit"); got != "2026-05-01T10:00:00Z" {
		t.Fatalf("authors.authors[0].last_commit: got %q, want %q", got, "2026-05-01T10:00:00Z")
	}
}

// TestLargeFilesReadsTheTreeAndTheWholeHistory ports "large_files reads the
// tree and the whole history".
func TestLargeFilesReadsTheTreeAndTheWholeHistory(t *testing.T) {
	f := buildFixture(t)
	s, closeConn := connected(t)
	defer closeConn()

	tree := s.conn.CallTool("large_files", map[string]any{"repo": f.repo, "limit": 2})
	if tree.IsError {
		t.Fatalf("large_files(tree): unexpected error %q", tree.Text)
	}
	files := arrayOf(t, tree.JSON, "files")
	if len(files) != 2 {
		t.Fatalf("large_files(tree).files: got %d entries, want 2", len(files))
	}
	for _, entry := range files {
		if stringAt(t, objAt(t, entry), "path") == "big.bin" {
			t.Fatalf("large_files(tree): deleted file big.bin is in the tree")
		}
	}
	if got := stringAt(t, objAt(t, files[0]), "path"); got != "src/b.txt" {
		t.Fatalf("large_files(tree).files[0].path: got %q, want %q", got, "src/b.txt")
	}

	history := s.conn.CallTool("large_files", map[string]any{"repo": f.repo, "include_history": true, "limit": 1})
	if history.IsError {
		t.Fatalf("large_files(history): unexpected error %q", history.Text)
	}
	if got := stringAt(t, history.JSON, "scope"); got != "history" {
		t.Fatalf("large_files(history).scope: got %q, want %q", got, "history")
	}
	hfiles := arrayOf(t, history.JSON, "files")
	if len(hfiles) == 0 {
		t.Fatalf("large_files(history).files: got none, want at least one")
	}
	if got := stringAt(t, objAt(t, hfiles[0]), "path"); got != "big.bin" {
		t.Fatalf("large_files(history).files[0].path: got %q, want %q", got, "big.bin")
	}
	if got := numberAt(t, objAt(t, hfiles[0]), "size"); got != 50000 {
		t.Fatalf("large_files(history).files[0].size: got %v, want 50000", got)
	}

	atTag := s.conn.CallTool("large_files", map[string]any{"repo": f.repo, "rev": "v1.0.0~1"})
	if atTag.IsError {
		t.Fatalf("large_files(tag rev): unexpected error %q", atTag.Text)
	}
	found := false
	for _, entry := range arrayOf(t, atTag.JSON, "files") {
		if stringAt(t, objAt(t, entry), "path") == "big.bin" {
			found = true
		}
	}
	if !found {
		t.Fatalf("large_files(tag rev): big.bin missing from %v", atTag.JSON)
	}
}

// TestArgumentValidators ports "argument validators".
func TestArgumentValidators(t *testing.T) {
	if got, err := gitinsights.SafeRev("", "HEAD"); err != nil || got != "HEAD" {
		t.Fatalf("safeRev(undefined): got %q, %v; want HEAD", got, err)
	}
	if got, err := gitinsights.SafeRev("feature/x-1", "HEAD"); err != nil || got != "feature/x-1" {
		t.Fatalf("safeRev(feature/x-1): got %q, %v", got, err)
	}
	if got, err := gitinsights.SafeRev("HEAD~2^1", "HEAD"); err != nil || got != "HEAD~2^1" {
		t.Fatalf("safeRev(HEAD~2^1): got %q, %v", got, err)
	}
	for _, bad := range []string{"-x", "main..dev", "refs/heads/x.lock"} {
		if _, err := gitinsights.SafeRev(bad, "HEAD"); err == nil {
			t.Fatalf("safeRev(%q): got success, want error", bad)
		}
	}
	if got, err := gitinsights.SafePath("./src/a.ts"); err != nil || got != "src/a.ts" {
		t.Fatalf("safePath(./src/a.ts): got %q, %v; want src/a.ts", got, err)
	}
	for _, bad := range []string{"src/../../x", "-rf"} {
		if _, err := gitinsights.SafePath(bad); err == nil {
			t.Fatalf("safePath(%q): got success, want error", bad)
		}
	}
	if _, err := gitinsights.SafeText("--help", "author", 200); err == nil {
		t.Fatalf("safeText(--help, author): got success, want error")
	}
	if _, err := gitinsights.SafeText("a\nb", "grep", 200); err == nil {
		t.Fatalf("safeText(a\\nb, grep): got success, want error")
	}
	if got := gitinsights.SanitizeRemoteUrl("https://user:secret@host/x.git"); got != "https://host/x.git" {
		t.Fatalf("sanitizeRemoteUrl(https): got %q, want %q", got, "https://host/x.git")
	}
	if got := gitinsights.SanitizeRemoteUrl("git@github.com:a/b.git"); got != "git@github.com:a/b.git" {
		t.Fatalf("sanitizeRemoteUrl(scp): got %q, want %q", got, "git@github.com:a/b.git")
	}
}

// TestRenameParsing ports "rename parsing".
func TestRenameParsing(t *testing.T) {
	cases := []struct {
		raw     string
		oldPath string
		newPath string
		renamed bool
	}{
		{"src/{a.ts => b.ts}", "src/a.ts", "src/b.ts", true},
		{"src/{ => lib}/x.ts", "src/x.ts", "src/lib/x.ts", true},
		{"a.ts => dir/b.ts", "a.ts", "dir/b.ts", true},
		{"plain.ts", "", "", false},
	}
	for _, tc := range cases {
		got := gitinsights.RenamePaths(tc.raw)
		if !tc.renamed {
			if got != nil {
				t.Fatalf("renamePaths(%q): got %+v, want nil", tc.raw, got)
			}
			continue
		}
		if got == nil {
			t.Fatalf("renamePaths(%q): got nil, want {oldPath: %q, newPath: %q}", tc.raw, tc.oldPath, tc.newPath)
		}
		if got.OldPath != tc.oldPath || got.NewPath != tc.newPath {
			t.Fatalf("renamePaths(%q): got {oldPath: %q, newPath: %q}, want {oldPath: %q, newPath: %q}",
				tc.raw, got.OldPath, got.NewPath, tc.oldPath, tc.newPath)
		}
	}
}

// TestStartsOnStdioWhenRunThroughASymlinkedBin ports
// "starts on stdio when run through a symlinked bin".
func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	bin := mcptest.ServerBin()
	if bin == "" {
		bin = mcptest.BuildServerBinary(t, "git-insights")
	}
	info := mcptest.SymlinkRun(t, bin)
	if name := stringAt(t, info, "name"); name != gitinsights.ServerName {
		t.Fatalf("initialize through symlinked bin: serverInfo.name = %q, want %q", name, gitinsights.ServerName)
	}
}
