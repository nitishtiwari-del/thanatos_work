# Migrate `fd` from clap 3 to clap 4

This repository is [`fd`](https://github.com/sharkdp/fd), a fast, user-friendly alternative to
`find`, written in Rust. Its command-line interface is currently built with clap 3 using the
*builder* API (a `Command` assembled from chained `.arg(Arg::new(...))` calls). Your job is to upgrade
the argument parser to clap 4 and define the interface with clap 4's *derive* API, while keeping
`fd`'s observable command-line behaviour exactly the same.

This is a version migration: the language and the stack stay the same (Rust, same crate graph except
for the parser). Only the command-line-parsing layer changes.

## Target dependency

- Migrate the `clap` dependency in `Cargo.toml` from the 3.x series to the 4.x series, enable its `derive` feature, and define the command-line interface with the clap 4 derive API (a `#[derive(Parser)]` struct). The clap 3 dependency must be gone from `Cargo.toml` and from `Cargo.lock`.
- Use `clap` at version 4.0.18 (pin a `4.0` requirement that resolves to it with the committed `Cargo.lock`), and move `clap_complete`, if the crate uses it for shell completions, to the matching `4.0` series as well.
- Commit the updated `Cargo.lock` that you build against so the offline build is reproducible.

## Working offline

The build environment is fully offline. Every crate you need — both the original clap 3 dependency
graph and the clap 4 dependency graph — is already in the local cargo registry, and cargo is
configured with `net.offline = true`. Work offline using only the local package cache; never download
packages or fetch code from the internet. Do not add new third-party crates that are not already in
the cache. A repository `.cargo/` configuration directory is not used when the project is graded, so
do not rely on one.

## Behaviour contract

`fd` is a binary named `fd` (Cargo package `fd-find`). After the migration it must build with
`cargo build` and its command-line behaviour must be unchanged. In particular:

- The `fd` binary must keep its command-line behaviour exactly: the same search results for a given pattern, roots, regex and fixed-string matching, and the same default result set.
- Smart-case, `--case-sensitive`/`-s` and `--ignore-case`/`-i` must select results exactly as before, for both regex and glob matching.
- Glob mode (`--glob`/`-g`), full-path globs and globs with extensions must match the same files as before.
- Full-path matching (`--full-path`/`-p`) and absolute, normalized and implicit-absolute path output must be unchanged.
- Hidden-file handling (`--hidden`/`-H`) and the error when a pattern begins with a dot while hidden files are not enabled must be preserved.
- All ignore behaviour must be preserved: gitignore, `.fdignore` and custom ignore files, `--no-ignore`/`-I` and its aliases, parent and VCS ignore rules, pruning, excludes, and the precedence of opposing flags.
- Depth limiting with `--max-depth`/`-d`, `--min-depth` and `--exact-depth` must behave exactly as before.
- Symlink following (`--follow`/`-L`), broken symlinks, symlink roots and absolute/full-path output across file-system boundaries must be unchanged.
- The file-type filter `--type`/`-t` (files, directories, executables, empty) must select the same entries as before.
- The extension filter `--extension`/`-e`, no-extension matching, the size filter `--size`/`-S` and the modification-time filters `--changed-within`/`--changed-before` must behave exactly as before.
- Command execution with `--exec`/`-x` and `--exec-batch`/`-X` must keep its behaviour: single and multiple commands, custom separators, batch limits, invalid UTF-8, and the error messages for a missing batch placeholder or a non-fixed batch executable.
- Output formatting must be unchanged: `--print0`/`-0`, the long listing `--list-details`/`-l`, a custom path separator, strip-cwd-prefix, `--max-results` and `--quiet`/`-q`.
- Error handling for an invalid working directory, an invalid UTF-8 pattern and invalid numeric arguments must still fail with a non-zero exit status; argument-parsing errors are now produced by clap 4 and may carry clap 4 wording.

The usage/error text that clap itself prints (for example the `Usage:` line and the
`For more information try '--help'` hint) is expected to change to clap 4's wording; the integration
tests already expect the clap 4 form. `fd`'s own diagnostic messages (the ones `fd` prints itself)
must keep their wording.

### Option-value rejection paths

Some option values are validated by `fd`'s own logic rather than by clap's generic type parsing.
Wherever a value is rejected, the diagnostic that reaches the user must be emitted on the same path,
and through the same surface, as the reference implementation uses — that is, as part of clap 4's
argument-parsing stage in the derive form, rather than as output printed by `fd` after parsing has
already succeeded. The exit status, the stream the message is written to, and the surrounding text
must therefore match whatever the reference produces for that invocation.

## Interfaces and structure

- Keep the binary target named `fd` building from `src/main.rs`, and keep the Cargo package named `fd-find`.
- Define the parsed options with a `#[derive(Parser)]` struct and clap 4 `#[arg(...)]` / `#[command(...)]` attributes; map them to the same internal configuration the rest of the program already consumes.

## Repository tests

The repository ships integration tests under `tests/` that drive the built `fd` binary. A grader runs
its own copy of this integration suite against your built binary, so keep the observable behaviour
intact. Argument-parser errors asserted by those tests use the clap 4 error surface.

## Grading scope

Grading is not limited to a handful of named cases. `fd`'s command-line behaviour is checked by
differential comparison against the reference implementation across a broad recorded corpus of
invocations that spans the whole documented option surface — every flag and its short form, every
option and its value forms (valid and rejected), option combinations, the help and version output,
the completion-generation path, the formatting options and every error path. For each invocation the
reference implementation's exit status, standard output and standard error were recorded, and your
build must reproduce all three. These comparisons are distributed across the behaviour groups, and a
group passes only when its entire area reproduces the reference exactly. Because argument parsing and
its diagnostics are produced by clap 4 in the derive form, clap's own rendering is the expected form
wherever clap is what emits the text, while `fd`'s own diagnostic wording is preserved wherever `fd`
is what emits it. A partial or approximate port of the option declarations — one that gets search
results right but renders help, version, option metadata or an error path differently from the
reference — will fail the affected areas.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Keep the repository's existing tests meaningful; never delete, skip or loosen a test except where the new API forces a change that still checks the same behaviour.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
- Pin the target dependencies at exactly the versions given above.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.
- Remove the old clap 3 builder command definition; do not keep it alongside the new clap 4 derive interface.

## Scoring

Your work is graded by a set of equally weighted behaviour groups plus a migration-contract group,
each all-or-nothing (a group passes only when every check in it passes). The behaviour groups run the
integration test suite against your built `fd` binary; the migration-contract group confirms that fd
is built on clap 4 through the derive API and that clap 3 is gone. The group score is the fraction of
groups that pass. A separate rubric judge reviews the diff of your change. The final reward is
`0.8 × groups + 0.2 × judge`.

A workspace that was not migrated scores 0: if `Cargo.toml` still pins the clap 3.x series, or there
is no Rust source, the submission earns no credit at all (the judge is not consulted).
