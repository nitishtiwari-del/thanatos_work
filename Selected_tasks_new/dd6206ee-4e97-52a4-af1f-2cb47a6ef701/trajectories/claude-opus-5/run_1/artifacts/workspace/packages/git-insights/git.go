// Package gitinsights reads statistics out of a local git repository. Every command is run
// without a shell, with a fixed argument list, a timeout, an output cap and
// GIT_OPTIONAL_LOCKS=0, so nothing in the repository is modified.
package gitinsights

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/nodefs"
)

// Limits on every git invocation.
const (
	Timeout        = 20 * time.Second
	MaxOutputBytes = 32 * 1024 * 1024
)

// Error is a git failure that is reported to the caller as the tool's error text.
type Error struct{ Message string }

func (e *Error) Error() string { return e.Message }

func gitErrorf(format string, args ...any) error {
	return &Error{Message: fmt.Sprintf(format, args...)}
}

// gitEnv is the environment every git command runs with.
func gitEnv() []string {
	env := os.Environ()
	return append(env,
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_PAGER=cat",
		"PAGER=cat",
		"LC_ALL=C",
	)
}

// RunGit runs one git command in repo and returns its standard output.
func RunGit(repo string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"--no-pager"}, args...)...)
	cmd.Dir = repo
	cmd.Env = gitEnv()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if stdout.Len() > MaxOutputBytes {
		return "", gitErrorf("git %s failed: stdout maxBuffer length exceeded", args[0])
	}
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", gitErrorf("git %s exceeded %d ms", args[0], Timeout.Milliseconds())
		}
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return "", gitErrorf("git %s failed: %s", args[0], strings.Split(message, "\n")[0])
	}
	return stdout.String(), nil
}

// PipeGit runs two git commands with the first one's output piped into the second, which is
// how the whole-history object scan works.
func PipeGit(repo string, first, second []string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()
	producer := exec.CommandContext(ctx, "git", append([]string{"--no-pager"}, first...)...)
	producer.Dir = repo
	producer.Env = gitEnv()
	consumer := exec.CommandContext(ctx, "git", append([]string{"--no-pager"}, second...)...)
	consumer.Dir = repo
	consumer.Env = gitEnv()
	pipe, err := producer.StdoutPipe()
	if err != nil {
		return "", gitErrorf("%s", err)
	}
	consumer.Stdin = pipe
	var stdout, stderr bytes.Buffer
	consumer.Stdout = &stdout
	consumer.Stderr = &stderr
	if err := producer.Start(); err != nil {
		return "", gitErrorf("%s", err)
	}
	if err := consumer.Start(); err != nil {
		_ = producer.Process.Kill()
		return "", gitErrorf("%s", err)
	}
	consumerErr := consumer.Wait()
	_ = producer.Wait()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", gitErrorf("git %s | git %s exceeded %d ms", first[0], second[0], Timeout.Milliseconds())
	}
	if stdout.Len() > MaxOutputBytes {
		return "", gitErrorf("output exceeds the size cap")
	}
	if consumerErr != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = consumerErr.Error()
		}
		return "", gitErrorf("git %s failed: %s", second[0], strings.Split(message, "\n")[0])
	}
	return stdout.String(), nil
}

// RepoInfo describes an opened repository.
type RepoInfo struct {
	Path     string
	TopLevel string
	GitDir   string
	Bare     bool
}

var notARepository = regexp.MustCompile(`(?i)not a git repository`)

// OpenRepo locates the repository that contains a directory.
func OpenRepo(input string) (*RepoInfo, error) {
	abs := nodefs.Resolve(input)
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return nil, gitErrorf("%s is not a directory", abs)
	}
	out, err := RunGit(abs, "rev-parse", "--is-bare-repository", "--git-dir", "--show-toplevel")
	if err != nil {
		if notARepository.MatchString(err.Error()) {
			return nil, gitErrorf("%s is not inside a git repository", abs)
		}
		if bare, bareErr := RunGit(abs, "rev-parse", "--is-bare-repository", "--git-dir"); bareErr == nil {
			lines := strings.Split(strings.TrimSpace(bare), "\n")
			if len(lines) > 1 && lines[0] == "true" {
				return &RepoInfo{Path: abs, TopLevel: abs, GitDir: resolveIn(abs, lines[1]), Bare: true}, nil
			}
		}
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	info2 := &RepoInfo{Path: abs, TopLevel: abs}
	if len(lines) > 2 {
		info2.TopLevel = lines[2]
	}
	if len(lines) > 1 {
		info2.GitDir = resolveIn(abs, lines[1])
	}
	info2.Bare = len(lines) > 0 && lines[0] == "true"
	return info2, nil
}

// resolveIn resolves a path relative to a base directory, as path.resolve(base, p) does.
func resolveIn(base, p string) string {
	if strings.HasPrefix(p, "/") {
		return p
	}
	return nodefs.Resolve(base + "/" + p)
}

// Cwd is the directory git commands run in for a repository.
func (r *RepoInfo) Cwd() string {
	if r.Bare {
		return r.Path
	}
	return r.TopLevel
}

var revPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/^~\-]{0,199}$`)

// SafeRev validates a revision argument.
func SafeRev(rev string, has bool) (string, error) {
	if !has {
		return "HEAD", nil
	}
	if !revPattern.MatchString(rev) || strings.Contains(rev, "..") || strings.Contains(rev, "//") || strings.HasSuffix(rev, ".lock") {
		return "", gitErrorf("%s is not an acceptable revision (branch, tag, commit or HEAD~n)", jsval.Quote(rev))
	}
	return rev, nil
}

var driveLetter = regexp.MustCompile(`^[A-Za-z]:`)

// SafePath validates a path argument, which must stay inside the work tree.
func SafePath(p string) (string, error) {
	norm := strings.ReplaceAll(p, `\`, "/")
	if len(norm) > 1024 || strings.Contains(norm, "\x00") {
		return "", gitErrorf("path is too long or contains NUL")
	}
	if strings.HasPrefix(norm, "/") || driveLetter.MatchString(norm) || strings.HasPrefix(norm, "-") {
		return "", gitErrorf("%s must be relative to the repository root and not start with -", jsval.Quote(p))
	}
	for _, segment := range strings.Split(norm, "/") {
		if segment == ".." {
			return "", gitErrorf("%s must not contain .. segments", jsval.Quote(p))
		}
	}
	return strings.TrimPrefix(norm, "./"), nil
}

var forbiddenText = regexp.MustCompile(`[\x00\n\r]`)

// SafeText validates a free-text argument such as an author filter.
func SafeText(value, label string, max int) (string, error) {
	if len(value) > max || strings.HasPrefix(value, "-") || forbiddenText.MatchString(value) {
		return "", gitErrorf("%s must be at most %d characters, not start with -, and contain no newlines", label, max)
	}
	return value, nil
}

var credentialsInURL = regexp.MustCompile(`//[^@/]+@`)

// SanitizeRemoteURL removes any credentials from a remote URL.
func SanitizeRemoteURL(url string) string {
	return credentialsInURL.ReplaceAllString(url, "//")
}

var (
	bracedRename = regexp.MustCompile(`^(.*)\{(.*) => (.*)\}(.*)$`)
	plainRename  = regexp.MustCompile(`^(.+) => (.+)$`)
	doubleSlash  = regexp.MustCompile(`//+`)
)

// RenamePaths splits a --numstat rename such as "src/{a.ts => b.ts}" into its two paths.
// The third result is false when the text is not a rename.
func RenamePaths(raw string) (string, string, bool) {
	if m := bracedRename.FindStringSubmatch(raw); m != nil {
		return doubleSlash.ReplaceAllString(m[1]+m[2]+m[4], "/"), doubleSlash.ReplaceAllString(m[1]+m[3]+m[4], "/"), true
	}
	if m := plainRename.FindStringSubmatch(raw); m != nil {
		return m[1], m[2], true
	}
	return "", "", false
}
