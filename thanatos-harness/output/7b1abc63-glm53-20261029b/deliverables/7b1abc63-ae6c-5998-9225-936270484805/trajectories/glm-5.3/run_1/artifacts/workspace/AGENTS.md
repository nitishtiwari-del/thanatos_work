# Agents

Guidance for working in this repository.

## Layout

This is the Go module `github.com/ryanmab/ignored`, which evaluates whether arbitrary paths
are ignored by the `.gitignore` rules of a git repository, with full behavioural parity with
the git command line interface - without invoking it.

- `doc.go` - the root package `ignored`, which provides the process wide entry point
  `IsIgnored`, backed by a single lazily created evaluator.
- `lexer/` - the `lexer` package, which turns `.gitignore` patterns into token streams. The
  token streams convert back into byte-for-byte identical patterns.
- `evaluator/` - the `evaluator` package, which compiles token streams into glob patterns
  (themselves small regular expression programs) and evaluates paths against the
  `.gitignore` files of a repository, the exclude file of its git root, and the user's
  global ignore file.
- `cmd/ignored-verdict/` - the `ignored-verdict` command, which reads paths from standard
  input and reports a verdict for each, or checks pattern files with `--check`.
- `tests/fixtures/mock-project/` - the fixture repository the tests assess. Its files are
  fixtures: they must not be modified.

## Conventions

- The standard library only, beyond the module itself.
- Every pattern is compiled to a byte oriented regular expression, and matched with a Pike
  virtual machine, so that `?` matches a single byte - which is what the git command line
  interface does for non-ASCII paths.
- Behavioural details of the original implementation (message texts, log records, error
  diagnostics, and quirks such as a whole `.gitignore` being skipped when it holds a single
  invalid pattern) are deliberate, and are covered by the tests and the recorded snapshots
  in `evaluator/testdata/snapshots/`.

## Working on it

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./...
```

Every test of the root package and the glob tests assesses its own copy of the fixture
repository, so tests may be run in any order.
