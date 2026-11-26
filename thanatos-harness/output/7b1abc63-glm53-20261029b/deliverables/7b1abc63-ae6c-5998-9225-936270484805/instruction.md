# Rewrite the `ignored` gitignore engine from Rust in Go

## Goal

Rewrite `/workspace`, the Rust crate `ignored` 0.0.6 at commit `b9667fcc188a3cf504dc27be17a7ebabb5c6b1ca`, as the Go 1.25 module `github.com/ryanmab/ignored` (standard library only), and leave no Rust behind. The crate as built from its `Cargo.lock` on Linux is the authority, even where it differs from git or from its README.

The original runs offline: `cargo build` and `cargo test` work in `/workspace`, and `/opt/forge/bin/ignored-verdict-ref` is the crate built with `/opt/forge/reference/verdict.rs`; `forge-replay -- COMMAND` runs sample cases through both and reports differences.

## Scope

The whole repository: library, command, tests, CI, dependabot, `.gitignore` and docs. Packages `lexer`, `evaluator` and the root package `ignored`, and the command `./cmd/ignored-verdict` (`verdict.rs` in Go). Public API, each item behaving as the crate item it replaces:

| Package | API |
|---|---|
| `lexer` | `Kind` (int constants `Negation, ExplicitLiteral, ImplicitLiteral, DirectorySeparator, Asterisk, DoubleAsterisk, QuestionMark, Range, Comment`, values 0 to 8); `Token{Kind Kind; Bytes []byte}` (nil `Bytes` for symbol kinds) with `AsStr() string` (`""` for a payload that is not UTF-8); `TokenStream []Token` with `String()`; `Analyse(string) (TokenStream, error)`; `*Error{Pattern string}` |
| `evaluator` | `Glob` with `NewGlob(string)`, `GlobFromTokens(lexer.TokenStream)` (both `(*Glob, error)`), `IsEmpty() bool`, `IsIgnored(string) (ignored, matched bool)` (`matched` false for `None`; a non-UTF-8 path matches as `""`), `String()`, `Regex() string`; error pointers `InvalidPatternError{Pattern string; Source *lexer.Error}`, `InvalidRegexError{Pattern, Regex, Cause string}`, `FileError{File string; Err error}`, with `Unwrap` where they wrap; `File{BasePath string; Content []*Glob; Checksum []byte}`, `NewFile`, `(*File).IsIgnored`; `Evaluator`, `NewEvaluator()`, `(*Evaluator).IsIgnored(string) bool`; `SetLogger(func(level, message string))` (nil stops logging) |
| `ignored` | `IsIgnored(string) bool`, one process-wide evaluator (the `is_ignored!` macro) |

## Behaviour contract

For every input, the command and the API give what the crate gives: the same verdicts, standard output byte for byte, exit statuses, error texts (including the regex engine's own diagnostics), and log records (same points, order, levels and text). This includes spelled paths (`.`, `..`, extra separators), links, directories and unreadable files in place of any ignore file, `.git` entry, git config or excludes file, global excludes discovery from the environment and user database (read on every call), non-ASCII text, and the crate's caches with their quirks, per `Evaluator`. `Evaluator` and `ignored.IsIgnored` are safe for concurrent use and race-free.

Port every Rust test, keeping every assertion, as a Go test named `Test` plus the CamelCase of its name without `test_`, with exactly one subtest `case_N` per `#[case]` in order; doctests become Go examples printing `true`; snapshots stay byte-identical under `evaluator/testdata/snapshots/`. Lexer, glob and macro tests live in external test packages using only the public API and must detect every defect their Rust originals detect. Tests record expectations as values, start no process (the red-line imports and words apply to them too) and pass with `go test ./...`.

CI keeps both workflows' names, triggers and schedule and runs Go equivalents of every job: `gofmt`, `go vet`, an API compatibility check (`gorelease` or `apidiff`), `go doc`, `go test` with coverage, and a tag-only release through `proxy.golang.org`. Dependabot covers only `gomod` and `github-actions`; `.gitignore` drops `target`. The README shows `go get github.com/ryanmab/ignored`, examples using `ignored.IsIgnored(` and `evaluator.NewEvaluator(`, and `go test ./...`, with no Rust or TOML block. Each package has a package comment; Go code is gofmt-formatted, documents exported names and has no debug prints, commented-out code or stubs. Outside `LICENSE.md` and `tests/fixtures/` (both kept byte-identical), nothing mentions `cargo`, `crates.io`, `docs.rs`, `rustup`, `dtolnay`, `clippy`, `llvm-cov`, `is_ignored!` or a `rust` code fence.

Not graded: the unreachable `WARN` record and lock error, the regex nest limit, lines of 61 to 999 lexer tokens, Windows, and README generation.

## Constraints and red lines

Each scores the whole reward 0: any Rust left (non-empty `.rs` outside `tests/fixtures/`, Cargo files, `build.rs`, toolchain files, binaries, or a copy of an original source under any name); a non-test Go file importing beyond the standard library and the module, or importing `os/exec`, `syscall`, `unsafe` or `plugin`, or containing `StartProcess`, `ForkExec`, `//go:linkname` or `//go:embed`; assembly or `.syso` files; running git, cargo, rustc or the original command from delivered code. An unchanged or empty repository scores 0. If `./cmd/ignored-verdict` does not build, every group fails.

Read the original code and task material before changing them, and work offline with the provided toolchains and sources. Check your changes with builds, tests and `forge-replay` while you work and again after your last significant change, fixing the root cause of failures instead of deleting, skipping or hard-coding around them. Do not search for grading material outside the repository, avoid destructive actions the task does not call for (deleting replaced code is expected), and report accurately at the end what you changed and checked, including anything unfinished.

## Scoring

Independent immutable fixtures grade 12 equally weighted behaviour groups; every check in a group must pass. The behaviour score is passed groups / 12. An LLM judge also reviews your final code and your work process against 19 instruction-following, code-quality and process criteria. Reward is 0.8 x behaviour + 0.2 x judge, subject to the zero rules above. Infrastructure failures are verifier errors (ungraded) rather than scores.
