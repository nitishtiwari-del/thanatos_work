# Repository notes

`ignored` answers whether a path is ignored by git, without invoking the git
cli. It is a standard library only Go module.

## Layout

| Path | Contents |
| --- | --- |
| `ignored.go` | `IsIgnored`, backed by one process wide evaluator |
| `lexer/` | turns a `.gitignore` pattern into a token stream |
| `evaluator/` | globs, parsed ignore files, git root and git config discovery, and the evaluator which ties them together |
| `internal/regex/` | the byte oriented regular expression engine globs compile to |
| `internal/logfmt/` | renders paths and text for log records and error messages |
| `internal/fuzz/` | generates the patterns the property tests are run over |
| `cmd/ignored-verdict/` | a command which prints verdicts, log records and pattern diagnostics |
| `tests/fixtures/` | the mock project the tests are run against |

## Behaviour to preserve

The observable behaviour is held to the letter, so the following are all load
bearing and should not be "tidied up":

- **Matching is on bytes, not characters.** `?` matches one byte, so it does
  not match a character such as `é` which needs two. This is why
  `internal/regex` exists instead of `regexp`: Unicode mode is always off.
- **Diagnostics are part of the behaviour.** The text of a pattern which does
  not compile, including the underlined span and the wording of the failure, is
  printed by `ignored-verdict --check`, so `internal/regex` reproduces it. So
  is the estimated compiled size which the size limit is measured against.
- **Log records are part of the behaviour.** Their points, order, levels and
  text are all observable through `evaluator.SetLogger`, including the way
  paths, patterns and errors are rendered (see `internal/logfmt` and
  `evaluator/error.go`).
- **The quirks are deliberate.** A few examples: a glob matches the path it was
  given with a trailing separator before it matches the path itself, so that an
  ignored directory ignores everything under it; `File.IsIgnored` strips
  *every* leading occurrence of the base path; a separator followed by `**` and
  then anything other than a separator contributes nothing to the expression;
  the global exclude file is discovered from the environment and the user
  database on every call.
- **Paths follow the semantics of the original.** `evaluator/path.go` splits
  and joins paths the way the original library does, including keeping a
  leading `.` and collapsing repeated separators. Use it rather than
  `path/filepath`.

## Working on it

- `go test ./...` runs everything. `CGO_ENABLED=1 go test -race ./...` checks
  that the caches stay race free.
- Tests record their expectations as values and never start a process, so the
  answers of the git cli are written down in the case tables rather than
  looked up.
- The snapshots under `evaluator/testdata/snapshots/` are byte identical to the
  ones the expressions were first recorded in, so only their recorded value is
  compared.
