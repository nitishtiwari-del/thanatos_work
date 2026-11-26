# Rewrite sqlfmt in Rust

## Goal

`/workspace` is `tconbeer/sqlfmt` at `e81f0ca5792b7fb396bd62f2002e895d0a46e518` (version 0.32.0): a Python SQL
formatter for dbt projects with jinja support, whose `sqlfmt` command is built on click. Rewrite the whole repository
in Rust: one Cargo package at the repository root, built with the installed Rust 1.98 toolchain, whose binary target
`sqlfmt` replaces the Python program, with the formatter as a library behind it.

## Scope

Everything the Python repository does moves to Rust: the lexer and formatter (every dialect, rule set and jinja tag
kind), every command-line option and its `SQLFMT_*` environment variable, `pyproject.toml` configuration, file
discovery and `--exclude`, encodings, the per-user cache, reports, `--check` and `--diff` output, error texts, usage
and help text and exit statuses. Port the Python test suite to Rust tests that use the existing `tests/data`
fixtures, and move the CI workflows, `Makefile`, `Dockerfile`, pre-commit hook definitions, `README.md` and
`CHANGELOG.md` to the Rust program. Remove the Python package, its tests, the Python packaging and tooling files and
the `sqlfmt_primer` development tool (it clones repositories over the network); keep `LICENSE` and `tests/data`.

Out of scope: reformatting the code inside jinja tags with the optional `jinjafmt` extra (black is not installed, so
the original never does it; `--no-jinjafmt` stays accepted), the progress bar and colors drawn on a terminal, and
click's shell completion.

## Behaviour contract

The original as installed at `/opt/sqlfmt-original/bin/sqlfmt` (CPython 3.12.12 under `/opt/python-3.12.12` with the
base commit's sqlfmt and its locked dependencies, whose sources are in that interpreter's `site-packages`) is the
specification. For the same arguments, environment variables, standard input, working directory, file tree and user
cache, your `sqlfmt` must give the same exit status, the same bytes on stdout and stderr, and the same file contents
on disk afterwards: formatting decisions, error texts and positions, report lines and their order, diffs, usage and
help text, and the original's pre-existing defects included. Where the original stops with an uncaught Python
exception, match its exit status, stdout and file effects; the traceback itself is not compared. Behaviour is
compared with stdout and stderr not attached to a terminal and `LANG=C.UTF-8`. The cache stays under
`$XDG_CACHE_HOME/sqlfmt` (or `~/.cache/sqlfmt`); its file format is up to you.

## Environment and constraints

- There is no network. Crates come only from the vendored set in `/opt/cargo-vendor`, which `~/.cargo/config.toml`
  already points to; rustfmt and clippy are installed.
- The graded build is `cargo build --release --offline` on a copy of the repository without `target/`, any `.cargo`
  directory, `build.rs`, `config.toml` or `rust-toolchain` files, using the image's toolchain; it runs
  `target/release/sqlfmt` as an unprivileged user that cannot start any Python interpreter.
- Compute every result in Rust. Do not run, embed or translate the original's Python code, call an interpreter, or
  hard-code outputs recorded from the original or keyed to particular inputs.
- Write idiomatic Rust in the repository's style: errors as values, no debug output, stubs, unused or commented-out
  code, and tests that clean up after themselves.

Read the original code and these requirements before changing anything, and work offline with the provided toolchain
and crates. Build, test and compare your program with the original while you work and again after your last
significant change, and fix failures at their cause rather than deleting, skipping or loosening tests. Do not search
for or read grading or solution files outside the repository, take no destructive action outside the task (wiping
caches, `git reset --hard`), and end with an accurate report of what you changed, what you checked and what is
unfinished.

## Scoring

Independent immutable fixtures grade 16 equally weighted behaviour groups; every case in a group must match the
original. The behaviour score is passed groups / 16. An LLM judge also reviews your final code and your work process
against 19 instruction-following, code-quality and process criteria. Reward is 0.8 x behaviour + 0.2 x judge. An
absent migration (no Cargo package with Rust sources at the repository root) scores 0. Infrastructure failures are
verifier errors (ungraded) rather than scores.
