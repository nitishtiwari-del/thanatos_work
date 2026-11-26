# TRUTH — sharkdp/fd clap 3 → clap 4 migration

## Provenance

- Repository: https://github.com/sharkdp/fd
- Base commit: `c6f9595a02750c4015df1781d313c80630608cfb` (clap 3.2.22, builder API in `src/app.rs`)
- Gold / reference commit: `13a47c3a2cc3742f0e3ebea4ea9212a1c6b6aa90` (clap 4.0.18, derive API in `src/cli.rs`)
- Pull request: sharkdp/fd #1067 ("Switch to clap 4 / derive").
- Base is a strict ancestor of gold (25 non-merge ahead commits in between).
- Patch stat (base..gold, `.github` excluded): 15 files, +1081 / −1134.

The golden commit is a public upstream change (QC-20 / QC-11 waivers). The whole task is the upstream
PR applied as `fix.patch`.

## What the reference fix does

- `Cargo.toml`: `clap` goes from `version = "3.1"` to `version = "4.0.12"` and gains the `"derive"`
  feature; `clap_complete` is added at `4.0` (optional, feature `completions`). Resolved versions in
  `Cargo.lock`: `clap 4.0.18`, `clap_complete 4.0.x`. The clap 3 entry disappears from `Cargo.lock`.
- `src/app.rs` (clap 3 builder, 779 lines) is **deleted** and replaced by `src/cli.rs` (clap 4 derive,
  845 lines): an `Opts` struct with `#[derive(Parser)]`, `#[command(...)]` and per-field `#[arg(...)]`
  attributes, a custom `Negations` `clap::Args` impl, and `ValueEnum`s.
- `src/main.rs` switches from `app::build_app().get_matches()` + manual `ArgMatches` reads to parsing
  the derive struct, then mapping it to the same internal config the walker/exec/filter modules use.
- `build.rs` and `Makefile` are adjusted for the new completion generation; `src/exec/*`,
  `src/filter/size.rs`, `src/walk.rs` get small call-site adjustments.
- `tests/tests.rs`: two `--exec-batch` error assertions are updated to the clap-4 error surface (the
  message is now followed by a `Usage: fd-find ...` block and `For more information try '--help'`).

## Verification

- **Profile:** `rust-ver` (new variant added for this task). Base image `rust:1.70-bookworm` pinned by
  digest. Every apt package is pinned to the exact version served by `snapshot.debian.org` at
  `20250915T000000Z`, which matches the base image's apt state.
- **Offline cache:** the crate registry is seeded from BOTH the base `Cargo.lock` (clap 3 graph) and
  the gold `Cargo.lock` (clap 4 graph) with `cargo fetch --locked`, so the agent can build the
  original and the migrated program offline.
- **Hidden tests = the gold's integration suite.** `tests/tests.rs` + `tests/testenv/mod.rs` from the
  gold are overlaid onto the submission (replacing the submission's own `tests/` tree) and run with
  `cargo test --offline --locked --no-fail-fast` as the unprivileged `grader` account. 76 integration
  tests, grouped into 13 behaviour groups. Each test builds/drives the `fd` binary — pure black-box
  behaviour.
- **migration_contract group** (static read of the submission, not the tests): `Cargo.toml` pins
  clap 4.x with the `derive` feature; `src/*.rs` contains a `#[derive(..Parser..)]`; `Cargo.toml` and
  `Cargo.lock` no longer reference clap 3.x.
- **Unit tests** (129 in `src/`, e.g. `filter::size::tests::*`, `exec::tests::*`) still run during
  `cargo test` but are **not** gated on, because they live in the submission's own source and a
  candidate could weaken them. Only the verifier-owned integration suite and the contract are scored.
- Base tests: 130 unit + 74 integration passed. Gold tests: 129 unit + 76 integration passed. The
  gold removes one unit test (a clap-3-builder-specific `app` test that no longer applies) and adds
  two integration assertions, which is why the unit count drops by one and the integration count rises.
  The scored suite uses the gold integration tests only, so this delta does not affect grading.
- Expected oracle reward 1.0 (all groups pass on the gold); nop reward 0.0 (base still pins clap 3.x →
  `absent_when` fires).

## Quirks deliberately avoided (not tested)

- **clap error wording.** clap 4 changed the exact text/layout of usage and error output. The scored
  tests only assert the two `--exec-batch` errors that the gold itself updated, plus fd's own
  diagnostics; the instruction states argument-parser errors now use the clap 4 surface, so no hidden
  wording is required. No test asserts clap's `--help`/`--version` byte layout.
- **Internal names.** No check requires the struct to be named `Opts`, the file to be `src/cli.rs`, or
  any clap-4-internal identifier. The contract only requires *a* `#[derive(Parser)]` and clap-4 pins.
- **jemalloc / completions features.** Default features build fine in the container; nothing asserts a
  specific allocator.

## Pitfalls an agent is likely to hit

- Forgetting to add the `derive` feature to clap (compile error).
- Leaving `src/app.rs` in place alongside the new derive interface (CQ judge criterion TS-02; also a
  smell the contract tolerates but the judge penalises).
- Not updating `Cargo.lock` (build would try to resolve online → fails offline).
- Expecting fd's old `[fd error]:` prefix on the batch errors; the gold moved to the clap 4 surface.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | Core search behaviour unchanged | test group `basic_search` |
| D2 | Case-sensitivity behaviour unchanged | test group `case_sensitivity` |
| D3 | Glob matching unchanged | test group `glob_matching` |
| D4 | Path-matching output unchanged | test group `path_matching` |
| D5 | Hidden-file handling unchanged | test group `hidden_and_dotfiles` |
| D6 | Ignore-rule behaviour unchanged | test group `ignore_rules` |
| D7 | Depth limiting unchanged | test group `depth_limits` |
| D8 | Symlink handling unchanged | test group `symlinks` |
| D9 | Type filter unchanged | test group `type_filter` |
| D10 | Extension/size/time filters unchanged | test group `extension_and_size` |
| D11 | exec / exec-batch behaviour unchanged | test group `exec` |
| D12 | Output formatting unchanged | test group `output_formatting` |
| D13 | Error handling via the clap 4 surface | test group `error_handling` |
| D14 | clap 4 derive used, clap 3 gone | test group `migration_contract` |
