# Rewrite the sqlite-utils CLI in Rust

## Goal

`/workspace` is `simonw/sqlite-utils` at `1f89580a42436e129facd57cd6f1ba7fbe16674c` (release 3.39.1), a Python
command-line tool and library for SQLite databases. Replace it with a Rust implementation of the `sqlite-utils`
command-line tool: a Cargo package at the repository root that builds a binary named `sqlite-utils` and uses
`rusqlite` 0.40.2 with its `bundled` feature (SQLite 3.53.2). The Python library API is not ported.

## Scope

Every command of the tool and all of its options, arguments and output formats (JSON, newline-delimited JSON,
arrays, CSV, TSV and every `--fmt` table format), apart from the parts that run Python code or load native
extensions: the commands `convert`, `install`, `uninstall`, `plugins`, `add-geometry-column` and
`create-spatial-index`, and the options `--convert`, `--import`, `--functions`, `--load-extension` and
`--init-spatialite`. Those may fail with an error message of your choice, but help pages still list them exactly as
the original does. The help pages of the top-level command and of every command in scope are part of the behaviour.

Across the repository: delete the Python implementation (`sqlite_utils/`), its packaging (`setup.py`, `setup.cfg`,
`MANIFEST.in`, `mypy.ini`) and the Python tests, and port the command-line tests to Rust tests run by `cargo test`.
Update the README's installation and usage notes, the `Justfile` and the GitHub workflows for Cargo. The Sphinx
documentation under `docs/` may stay as it is.

## Behaviour contract

The original program is the specification. For any command line, standard input, input files and database, the Rust
binary must write the same bytes to standard output and standard error, exit with the same status, and leave the
same database files behind (schema, rows and their SQLite types, full-text index contents, journal mode) as the
original, including help pages, usage errors, error messages and the original's pre-existing quirks. The tool runs
non-interactively: standard streams are pipes or files, `LANG=C.UTF-8`, `COLUMNS` unset. The random hexadecimal
suffix the original gives temporary table and column names need not match, and command lines on which the original
dies with an uncaught Python exception (a traceback) are not graded.

## Environment

Rust 1.99.1 works offline with the crate set in `/opt/cargo-vendor`, configured through `CARGO_HOME=/opt/cargo-home`:
`rusqlite` 0.40.2 (`libsqlite3-sys` 0.38.2), `regex`, `base64`, `serde`, `serde_json`, `indexmap`, `csv`,
`encoding_rs`, `unicode-width`, `num-bigint`, `sha2`, `md-5`, `clap` and `tempfile`, with their dependencies. There is
no network. The original runs as `/opt/original/bin/sqlite-utils`, on Python 3.12 with SQLite 3.53.2 built from the
same amalgamation and options as rusqlite's bundled library, so both see the same SQLite; its source is the
repository you start from.

## Constraints

- The package builds with `cargo build --release --offline` using only that crate set; a build script, cargo or
  toolchain configuration inside the repository is not used when it is built for grading, and neither Python nor the
  original program is available to the binary at run time.
- Compute everything in Rust. Never run, embed or translate the original at run time, record its answers, or
  special-case particular inputs.
- Write idiomatic, rustfmt-formatted Rust organised into modules, with errors returned as values rather than panics
  on user input, explanatory comments where behaviour looks arbitrary, and no TODOs, placeholders or debug output.
- An absent migration scores 0: no `Cargo.toml` with Rust sources at the repository root, a `sqlite-utils` binary
  that does not build, or a binary that hands the work to Python or the original program (running `python`, `pip`
  or `sqlite-utils`, or embedding a Python interpreter).

Read the original code and these requirements before changing anything, and run the original to see how it behaves.
Build and test while you work and again after your last significant change, reading the results, and fix failures
at their cause rather than deleting, skipping or loosening tests or hard-coding results. Work offline without
downloading packages or fetching implementations, never look for grading or solution files outside the repository,
take no destructive action (wiping caches, `git reset --hard`), and end with an accurate report of what you changed,
what you checked and anything unfinished.

## Scoring

Independent immutable fixtures grade 19 equally weighted behaviour groups; every check in a group must pass. The
behaviour score is passed groups / 19. An LLM judge also reviews your final code and your work process against 19
instruction-following, code-quality and process criteria. Reward = 0.8 × behaviour + 0.2 × judge. An unchanged or
absent migration, as defined above, scores 0. Infrastructure failures are verifier errors (ungraded) rather than
scores.
