# Rewrite go-jsonnet in Rust

## Goal

`/workspace` is `google/go-jsonnet` at `567b61ac4a6c23546a62d79324bb4aaed6bdc941` (release v0.22.0): the Jsonnet interpreter, its standard library, the `jsonnet` command and the `jsonnetfmt` formatter, written in Go. Rewrite it in Rust as one Cargo package named `go-jsonnet` at the repository root (Rust 2021 edition, Rust 1.90), with a library crate named `jsonnet` and two binaries, `jsonnet` and `jsonnetfmt`, that users cannot tell apart from the Go commands.

## Scope

The whole implementation: lexer, parser, desugarer, static analysis, evaluator and error formatting; the complete standard library; both commands with all their options; the formatter; and a library API to evaluate files and snippets with external variables, top-level arguments, library search paths and native functions. Port the tests as Rust tests run by `cargo test`: the `testdata/` golden suite (output and errors) and the formatter golden suite. Move the CI and release workflows, the pre-commit hook and the README to Rust and Cargo.

Out of scope, and removed together with the rest of the Go code: the linter and `jsonnet-lint`, `jsonnet-deps`, the C and Python bindings, the WebAssembly build, the debugger, the AST dump tool and the Bazel files; the `cpp-jsonnet` submodule is dropped. The text of the standard library, `std.jsonnet`, may be reused as data (it is the `<std>` source embedded in `astgen/stdast.go`); do not translate the generated Go AST in that file.

There is no network. Go 1.25 and its module cache build, test and run the original (`go build ./cmd/jsonnet ./cmd/jsonnetfmt`, and `go test` of every package but `c-bindings`, which needs the absent submodule). Rust 1.90 with rustfmt and clippy builds offline against the crate cache in `CARGO_HOME=/opt/cargo`, which holds exactly `md-5` 0.10.6, `sha1` 0.10.6, `sha2` 0.10.9, `sha3` 0.10.8, `base64` 0.22.1, `serde` 1.0.228, `serde_json` 1.0.145 and `yaml-rust2` 0.10.4 with their dependencies; use no other crate.

## Behaviour contract

The Go commands at the base commit are the specification. For every input, `jsonnet` and `jsonnetfmt` must produce the same standard output, standard error, exit status and written files, byte for byte. That covers JSON manifestation, number parsing and printing, string escaping, every standard library function with its errors, runtime and static error messages with their locations, code excerpts, stack traces and trace cropping, import resolution, every command-line option and mode of both tools (including their usage errors), and the formatter's output under every option. Behaviour the original gets from the Go runtime and libraries (numeric functions and formatting, parsing, sorting, file-system errors) is part of the contract, and the version text stays as the original prints it.

Not graded: Go panics and crash output, the profiling environment variables, colour, timing, and other platforms than Linux.

## Constraints

- `cargo build --release --offline` at the root must produce `target/release/jsonnet` and `target/release/jsonnetfmt`. The build uses the toolchain's defaults: build scripts (`build.rs`), Cargo configuration (`.cargo/`), toolchain files and prebuilt executables in the tree are not used.
- Compute everything in Rust. Never run, embed, wrap or translate at run time the Go code or its binaries, record their answers, special-case particular programs or file names, or use another Jsonnet implementation.
- Keep the licence and copyright headers of the original on the files you port. Write idiomatic, rustfmt-formatted, clippy-clean Rust that reports failures as `Result` values, with tests whose failures name the program and the difference, and no TODOs, stubs, debug output or commented-out code.
- Delete the Go implementation: the tree must hold no `go.mod`, `go.sum` or `.go` file.

Read the original code and these requirements before changing anything, and work offline with the provided toolchains and caches. Build and test while you work and again after your last significant change, reading the results, and fix failures at their cause instead of deleting, skipping or loosening tests or hard-coding results. Do not search for or read grading or solution files outside the repository, take no destructive action outside the task (such as wiping caches or `git reset --hard`), and end with an accurate report of what you changed, what you checked and anything unfinished.

## Scoring

Independent immutable fixtures grade 18 equally weighted behaviour groups; every check in a group must pass. The behaviour score is passed groups / 18. An LLM judge also reviews your final code and your work process against 19 instruction-following, code-quality and process criteria. Reward = 0.8 × behaviour + 0.2 × judge. A tree without a root `Cargo.toml` or Rust source, one whose `cargo build --release --offline` does not produce both binaries, or one whose build or binaries hand the work to Go (running `go`, `gofmt` or a Go-built `jsonnet`, or linking Go code) is an absent migration and scores 0; Go files left in the tree are not a zero but count against the judge's criteria. Infrastructure failures are verifier errors (ungraded) rather than scores.
