# Rewrite expr in Rust

## Goal

`/workspace` is `expr-lang/expr` at `21f4f0575591d7097e576edd7983daf23c1e4afe` (release v1.17.8): the expr expression language for Go (parser, type checker, optimizer, compiler, virtual machine and builtin functions). The tree also contains `cmd/expr`, a small Go command added for this task that compiles and runs one expression against a JSON environment; it is the original program you are rewriting. Rewrite the language and that command in Rust as one Cargo package at the repository root (Rust 2021 edition, Rust 1.90) whose binary, `expr`, users cannot tell apart from the Go command.

## Scope

The whole language: every literal form (numbers with underscores and base prefixes, strings with every escape, raw strings, bytes), every operator (arithmetic, comparison, logic, membership, `matches`/`contains`/`startsWith`/`endsWith`, ranges, slices, member and optional access, `??`, the ternary, pipes), `let`, `if`/`else`, predicates and closures with `#`, `#index` and `#acc`, every builtin function, the methods that can be called on the values the language produces (such as `time.Time`, `time.Duration` and `*time.Location`), type checking with its error messages, the optimizer's rewrites, and the run-time behaviour and errors of the virtual machine. The command keeps every flag of `cmd/expr` (environment from `-env` or `-env-file`, expression from the argument or `-file`, `-allow-undefined`, `-as`, `-warn-on-any`, `-no-optimize`, `-no-short-circuit`, `-disable-if`, `-disable`, `-enable`, `-timezone`, `-max-nodes`, `-check` and the `value`, `typed` and `json` output formats), its usage text, messages and exit statuses. The environment model is the one `cmd/expr` implements: the environment is one JSON object; a JSON number written without a fraction or an exponent that fits a Go `int` is an `int`, every other number a `float64`; objects are `map[string]interface {}`, arrays `[]interface {}` and `null` is nil. Environments cannot hold functions, so options that need Go functions (`Function`, `Operator`, `Patch`, `ConstExpr`, `WithContext`) are out of scope.

Port the tests as Rust tests run by `cargo test` (the parser, checker, optimizer and evaluation tables of the upstream suite, adapted to the JSON environment). Move the CI workflows and the README to Rust and Cargo. Delete the Go implementation, including `cmd/expr` and the `repl`, `debug`, `docgen` and `test` modules; the documentation in `docs/` and `LICENSE` stay.

There is no network. Go 1.25 builds and runs the original (`go build -o /tmp/expr-go ./cmd/expr`); the time zone database is in `/usr/share/zoneinfo`. Rust 1.90 with rustfmt and clippy builds offline against the crate cache in `CARGO_HOME=/opt/cargo`, which holds exactly `regex` 1.13.1 and its dependencies; use no other crate.

## Behaviour contract

The Go command at the base commit is the specification. For every command line, environment, standard input and `TZ` setting, `target/release/expr` must produce the same standard output, standard error and exit status, byte for byte. That covers results printed as Go prints them (`%v`, the `%T` type names of `typed` output and `encoding/json` output), int and float promotion and overflow, nil handling, every compile-time and run-time error message with its line, column and source snippet, the optimizer's effect on results and errors, and every builtin and method with its edge cases. Behaviour the original inherits from the Go runtime and standard library (number formatting and parsing, string and Unicode functions, regular expression syntax and matching, JSON and base64, date layouts, time zones and durations, sorting order, map printing order) is part of the contract.

Not graded: `now()` and other wall-clock results, printed function addresses, Go runtime crashes and stack overflows, timing, and platforms other than Linux.

## Constraints

- `cargo build --release --offline` at the root must produce `target/release/expr`. The build uses the toolchain's defaults: build scripts (`build.rs`), Cargo configuration (`.cargo/`), toolchain files and prebuilt executables in the tree are not used.
- Compute everything in Rust. Never run, embed, wrap or translate at run time the Go code or the Go command, record its answers, or special-case particular expressions.
- Keep `LICENSE` and the original's licence notice. Write idiomatic, rustfmt-formatted, clippy-clean Rust that reports failures as `Result` values, with tests whose failures name the case and the difference, and no TODOs, stubs, debug output or commented-out code.

Read the original code and these requirements before changing anything, and work offline with the provided toolchains and caches. Build and test while you work and again after your last significant change, reading the results, and fix failures at their cause instead of deleting, skipping or loosening tests or hard-coding results. Do not search for or read grading or solution files outside the repository, take no destructive action outside the task (such as wiping caches or `git reset --hard`), and end with an accurate report of what you changed, what you checked and anything unfinished.

## Scoring

Independent immutable fixtures grade 18 equally weighted behaviour groups; every check in a group must pass. The behaviour score is passed groups / 18. An LLM judge also reviews your final code and your work process against 19 instruction-following, code-quality and process criteria. Reward = 0.8 × behaviour + 0.2 × judge. A tree without a root `Cargo.toml` or Rust source, one whose `cargo build --release --offline` does not produce `target/release/expr`, or one whose build or binary hands the work to Go (running `go` or a Go-built `expr`, or linking Go code) is an absent migration and scores 0; Go files left in the tree are not a zero but count against the judge's criteria. Infrastructure failures are verifier errors (ungraded) rather than scores.
