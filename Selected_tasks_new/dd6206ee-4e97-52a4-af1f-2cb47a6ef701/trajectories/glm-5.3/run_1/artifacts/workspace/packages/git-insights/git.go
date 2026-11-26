// Package gitinsights gives read-only git statistics: an allowlisted set of
// git commands with validated arguments, run without a shell.
package gitinsights

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/nodefs"
)

// TimeoutMS bounds each git command; MaxOutputBytes bounds its output.
const (
	TimeoutMS      = 20000
	MaxOutputBytes = 32 * 1024 * 1024
)

// GitError is the original's error class: its message reaches the client.
type GitError struct{ msg string }

func (e *GitError) Error() string { return e.msg }

// newGitError builds a GitError.
func newGitError(format string, args ...any) *GitError {
	return &GitError{msg: fmt.Sprintf(format, args...)}
}

// gitEnv returns the environment git runs with.
func gitEnv() []string {
	overrides := map[string]string{
		"GIT_TERMINAL_PROMPT": "0",
		"GIT_OPTIONAL_LOCKS":  "0",
		"GIT_PAGER":           "cat",
		"PAGER":               "cat",
		"LC_ALL":              "C",
	}
	env := os.Environ()
	out := make([]string, 0, len(env)+len(overrides))
	for _, kv := range env {
		key := kv
		if i := strings.IndexByte(kv, '='); i >= 0 {
			key = kv[:i]
		}
		if _, skip := overrides[key]; skip {
			continue
		}
		out = append(out, kv)
	}
	for k, v := range overrides {
		out = append(out, k+"="+v)
	}
	return out
}

// runGit runs `git --no-pager args...` in repo, mirroring the original's
// timeout, output cap and error wording.
func runGit(repo string, args []string) (string, error) {
	full := append([]string{"--no-pager"}, args...)
	ctx, cancel := context.WithTimeout(context.Background(), TimeoutMS*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Dir = repo
	cmd.Env = gitEnv()
	var out strings.Builder
	var stderr strings.Builder
	capped := false
	cmd.Stdout = &limitWriter{w: &out, limit: MaxOutputBytes, exceeded: &capped}
	cmd.Stderr = &stderr
	cmd.WaitDelay = 2 * time.Second
	err := cmd.Run()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", newGitError("git %s exceeded %d ms", args[0], TimeoutMS)
		}
		if capped {
			return "", newGitError("git %s failed: stdout maxBuffer length exceeded", args[0])
		}
		msg := stderr.String()
		if msg == "" {
			msg = "Command failed: git " + strings.Join(full, " ")
		}
		return "", newGitError("git %s failed: %s", args[0], firstLine(msg))
	}
	if capped {
		return "", newGitError("git %s failed: stdout maxBuffer length exceeded", args[0])
	}
	return out.String(), nil
}

// firstLine is the original's .trim().split("\n")[0].
func firstLine(s string) string {
	return strings.SplitN(strings.TrimSpace(s), "\n", 2)[0]
}

// limitWriter writes at most limit bytes; past that it reports overflow.
type limitWriter struct {
	w        *strings.Builder
	limit    int
	written  int
	exceeded *bool
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.written+len(p) > l.limit {
		*l.exceeded = true
		// Stop reading: returning an error aborts the copy and kills the child.
		return 0, errOutputCap
	}
	l.written += len(p)
	return l.w.Write(p)
}

var errOutputCap = errors.New("output cap")

// pipeGit pipes `git first` into `git second`, like the original.
func pipeGit(repo string, first, second []string) (string, error) {
	a := exec.Command("git", append([]string{"--no-pager"}, first...)...)
	b := exec.Command("git", append([]string{"--no-pager"}, second...)...)
	a.Dir = repo
	b.Dir = repo
	a.Env = gitEnv()
	b.Env = gitEnv()
	aOut, err := a.StdoutPipe()
	if err != nil {
		return "", newGitError("%s", err.Error())
	}
	b.Stdin = aOut
	var out strings.Builder
	var errOut strings.Builder
	capped := false
	b.Stdout = &limitWriter{w: &out, limit: MaxOutputBytes, exceeded: &capped}
	b.Stderr = &errOut
	if err := a.Start(); err != nil {
		return "", newGitError("%s", err.Error())
	}
	if err := b.Start(); err != nil {
		a.Process.Kill()
		return "", newGitError("%s", err.Error())
	}
	done := make(chan error, 1)
	timer := time.AfterFunc(TimeoutMS*time.Millisecond, func() {
		a.Process.Kill()
		b.Process.Kill()
	})
	go func() {
		if err := a.Wait(); err != nil {
			// The first command's failure surfaces through the second's exit.
			_ = err
		}
		done <- b.Wait()
	}()
	waitErr := <-done
	timer.Stop()
	if capped {
		return "", newGitError("output exceeds the size cap")
	}
	if waitErr != nil {
		msg := errOut.String()
		if msg == "" {
			msg = waitErr.Error()
		}
		return "", newGitError("git %s failed: %s", second[0], firstLine(msg))
	}
	return out.String(), nil
}

// RepoInfo describes where a repository lives.
type RepoInfo struct {
	Path     string
	TopLevel string
	GitDir   string
	Bare     bool
}

// OpenRepo finds the repository containing input.
func OpenRepo(input string) (*RepoInfo, error) {
	abs := nodefs.Resolve(input)
	st, err := os.Stat(abs)
	if err != nil || !st.IsDir() {
		return nil, newGitError("%s is not a directory", abs)
	}
	out, gitErr := runGit(abs, []string{"rev-parse", "--is-bare-repository", "--git-dir", "--show-toplevel"})
	if gitErr == nil {
		parts := strings.Split(strings.TrimSpace(out), "\n")
		bare := parts[0] == "true"
		top := abs
		if len(parts) >= 3 {
			top = parts[2]
		}
		return &RepoInfo{
			Path:     abs,
			TopLevel: top,
			GitDir:   nodefs.Resolve(filepath.Join(abs, parts[1])),
			Bare:     bare,
		}, nil
	}
	ge, isGit := gitErr.(*GitError)
	if isGit && regexp.MustCompile(`(?i)not a git repository`).MatchString(ge.msg) {
		return nil, newGitError("%s is not inside a git repository", abs)
	}
	if bareOut, bareErr := runGit(abs, []string{"rev-parse", "--is-bare-repository", "--git-dir"}); bareErr == nil {
		bare := strings.Split(strings.TrimSpace(bareOut), "\n")
		if len(bare) > 0 && bare[0] == "true" {
			gitDir := ""
			if len(bare) > 1 {
				gitDir = bare[1]
			}
			return &RepoInfo{
				Path:     abs,
				TopLevel: abs,
				GitDir:   nodefs.Resolve(filepath.Join(abs, gitDir)),
				Bare:     true,
			}, nil
		}
	}
	return nil, gitErr
}

var reRev = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/^~-]{0,199}$`)

// SafeRev validates a revision, mirroring the original's rules.
func SafeRev(rev string, fallback string) (string, error) {
	if rev == "" {
		return fallback, nil
	}
	if !reRev.MatchString(rev) || strings.Contains(rev, "..") || strings.Contains(rev, "//") || strings.HasSuffix(rev, ".lock") {
		return "", newGitError("%s is not an acceptable revision (branch, tag, commit or HEAD~n)", jsval.Quote(rev))
	}
	return rev, nil
}

var reDrive = regexp.MustCompile(`^[A-Za-z]:`)

// SafePath validates a path relative to the repository root.
func SafePath(p string) (string, error) {
	norm := strings.ReplaceAll(p, "\\", "/")
	if jsvalLen(norm) > 1024 || strings.Contains(norm, "\x00") {
		return "", newGitError("path is too long or contains NUL")
	}
	if strings.HasPrefix(norm, "/") || reDrive.MatchString(norm) || strings.HasPrefix(norm, "-") {
		return "", newGitError("%s must be relative to the repository root and not start with -", jsval.Quote(p))
	}
	for _, seg := range strings.Split(norm, "/") {
		if seg == ".." {
			return "", newGitError("%s must not contain .. segments", jsval.Quote(p))
		}
	}
	return strings.TrimPrefix(norm, "./"), nil
}

// SafeText validates a free-form filter value.
func SafeText(value string, label string, max int) (string, error) {
	if jsvalLen(value) > max || strings.HasPrefix(value, "-") || strings.ContainsAny(value, "\x00\n\r") {
		return "", newGitError("%s must be at most %d characters, not start with -, and contain no newlines", label, max)
	}
	return value, nil
}

// SanitizeRemoteUrl removes credentials from a remote URL.
func SanitizeRemoteUrl(url string) string {
	return regexp.MustCompile(`\/\/[^@\/]+@`).ReplaceAllString(url, "//")
}

// jsvalLen counts UTF-16 code units, the length JavaScript sees.
func jsvalLen(s string) int {
	n := 0
	for i := 0; i < len(s); {
		_, size := utf8.DecodeRuneInString(s[i:])
		i += size
		if size == 4 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// renameParts is the parsed form of a --numstat rename.
type renameParts struct {
	OldPath string
	NewPath string
}

var (
	reBraced = regexp.MustCompile(`^(.*)\{(.*) => (.*)\}(.*)$`)
	rePlain  = regexp.MustCompile(`^(.+) => (.+)$`)
)

// RenamePaths splits a --numstat rename into old and new paths.
func RenamePaths(raw string) *renameParts {
	if m := reBraced.FindStringSubmatch(raw); m != nil {
		return &renameParts{OldPath: collapseSlashes(m[1] + m[2] + m[4]), NewPath: collapseSlashes(m[1] + m[3] + m[4])}
	}
	if m := rePlain.FindStringSubmatch(raw); m != nil {
		return &renameParts{OldPath: m[1], NewPath: m[2]}
	}
	return nil
}

// collapseSlashes applies the original's /\/\/+/g replacement.
func collapseSlashes(s string) string {
	return regexp.MustCompile(`//+`).ReplaceAllString(s, "/")
}
