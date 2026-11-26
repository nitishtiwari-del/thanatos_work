# TRUTH — change-case TypeScript→Rust migration

> Private notes for the verifier and reviewers. Never shown to the agent.

## Commits

- Fork URL: https://github.com/Zahgon/change-case
- Parent URL: https://github.com/blakeembrey/change-case
- Branch: `main`
- Base commit: `9d5505c7e807544a18d98052802985069ac190d0` ("Upgrade vitest", 2025-03-27T12:31:15-07:00). This is the last TypeScript-era commit; the base era has `package.json` at the workspace root, four npm packages under `packages/*`, each with `src/index.ts`, `src/index.spec.ts`, `tsconfig.json`, and `package.json`. There is no `Cargo.toml` at this commit.
- Reference commit: `3361df1567beafdcfdc1dbe33e5dd25c58a3a7f7` ("Migrate from TypeScript to Rust", Dev-Pratap11 <dev.baghel@ethara.ai>, 2026-09-02T16:52:14+05:30)
- Ahead commits: 1 (the single migration commit above)

## Diff stats

```
50 files changed, 3839 insertions(+), 7478 deletions(-)
```

### Per-area fix summary

| Area | Change |
|---|---|
| Root TypeScript config | `package.json`, `tsconfig.base.json` deleted |
| Root Rust config | `Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml` added |
| `packages/change-case/` | `package.json`, `src/index.ts`, `src/index.spec.ts`, `tsconfig.json` deleted; `Cargo.toml`, `src/lib.rs`, `tests/index.rs`, `tests/keys.rs`, `tests/options.rs` added |
| `packages/sponge-case/` | TS tree deleted; `Cargo.toml`, `src/lib.rs`, `tests/index.rs` added |
| `packages/swap-case/` | TS tree deleted; `Cargo.toml`, `src/lib.rs`, `tests/index.rs` added |
| `packages/title-case/` | TS tree deleted; `Cargo.toml`, `src/lib.rs`, `tests/index.rs`, `tests/options.rs` added |
| `packages/js-compat/` (new, private workspace shim) | `Cargo.toml`, `src/lib.rs` with 10 unit tests (uses `icu_casemap`, `icu_locale_core`) |
| `.github/workflows/ci.yml` | Node matrix removed, Rust matrix (1.88 + stable) added |
| `.editorconfig`, `.gitignore`, `LICENSE`, `README.md`, `SECURITY.md` | Retained |
| TypeScript lockfiles | `package.json`, `tsconfig.base.json` at root deleted along with per-package TS trees |

## Rust workspace at reference commit

Root `Cargo.toml` declares `[workspace] members = ["packages/*"]`, `resolver = "2"`, `[workspace.package] edition = "2021" rust-version = "1.88"`, and `[workspace.dependencies]` pins:

- `icu_casemap = "2.3"` (resolves to 2.3.0)
- `icu_locale_core = "2.3"` (resolves to 2.3.0)
- `rand = "0.10"` (resolves to 0.10.2)
- `regex = "1.11"` (resolves to 1.13.1 via Cargo.lock)
- `serde_json = { version = "1.0", features = ["preserve_order"] }` (resolves to 1.0.151)

Crates (five total):

| Crate | Version | publish | Depends on (workspace) |
|---|---|---|---|
| `js-compat` | 0.1.0 | `publish = false` | `icu_casemap`, `icu_locale_core` |
| `change-case` | 5.4.4 | published | `js-compat`, `regex`, `serde_json` |
| `sponge-case` | 2.0.3 | published | `js-compat`, `rand` |
| `swap-case` | 3.0.3 | published | `js-compat` |
| `title-case` | 4.3.2 | published | `js-compat`, `regex` |

Lints: `missing_docs = deny`, `rust_2018_idioms = deny`, `unsafe_code = forbid`, `unreachable_pub = deny`, `clippy::all = deny`, `clippy::pedantic = deny` (with narrow allows: `module_name_repetitions`, `missing_panics_doc`). `[profile.release]` sets `lto = true`.

## Hidden test origin

All integration tests at the reference commit were copied verbatim to the hidden tree with these filename renames (to give each target a unique stem so the Rust verifier parser doesn't collide `index::*` across three crates):

| Reference file | Hidden target |
|---|---|
| `packages/change-case/tests/index.rs` | `change_case_index` (21 tests) |
| `packages/change-case/tests/keys.rs` | `change_case_keys` (6 tests) |
| `packages/change-case/tests/options.rs` | `change_case_options` (9 tests) |
| `packages/sponge-case/tests/index.rs` | `sponge_case_index` (6 tests) |
| `packages/swap-case/tests/index.rs` | `swap_case_index` (6 tests) |
| `packages/title-case/tests/index.rs` | `title_case_index` (101 tests) |
| `packages/title-case/tests/options.rs` | `title_case_options` (6 tests) |

In addition, a new contract test file is added at `packages/change-case/tests/migration_contract.rs` (5 tests) to assert the Rust workspace shape is in place and the TypeScript artefacts are gone.

**Total hidden tests: 155 behaviour + 5 contract = 160 tests.**

Every test id is of the form `<target>::<test_fn>`. Hidden files are shipped in the bundle at two paths: `hidden/tests/<target>.rs` (empty marker so scaffold's `missing_hidden_tests` check sees a file for every target) and `hidden/packages/<crate>/tests/<target>.rs` (the real integration test that cargo actually compiles). The markers are inert because the workspace root `Cargo.toml` has only `[workspace]`, so `/workspace/tests/*.rs` is not a test target of any package.

## Groups

21 groups total, each a verbatim-anchored subsection of `instruction.md`:

| # | Group | Tests | Target |
|---|---|---|---|
| 1 | `change_case_core_mapping` | 7 | change_case_index |
| 2 | `change_case_number_mixed_inputs` | 7 | change_case_index |
| 3 | `change_case_pascal_merge_split_misc` | 7 | change_case_index |
| 4 | `change_case_keys_deep_transform` | 6 | change_case_keys |
| 5 | `change_case_split_option` | 4 | change_case_options |
| 6 | `change_case_locale_pascal_debug` | 5 | change_case_options |
| 7 | `sponge_case_randomised_length_preservation` | 6 | sponge_case_index |
| 8 | `swap_case_inversion_of_letter_cases` | 6 | swap_case_index |
| 9 | `title_case_basic_capitalization` | 10 | title_case_index |
| 10 | `title_case_small_words` | 10 | title_case_index |
| 11 | `title_case_sentence_and_terminators` | 10 | title_case_index |
| 12 | `title_case_quotes_and_typography` | 10 | title_case_index |
| 13 | `title_case_acronyms_and_proper_nouns` | 10 | title_case_index |
| 14 | `title_case_hyphenation_and_compounds` | 10 | title_case_index |
| 15 | `title_case_versus_patterns` | 9 | title_case_index |
| 16 | `title_case_email_url_media` | 6 | title_case_index |
| 17 | `title_case_numbers_dates_newlines` | 6 | title_case_index |
| 18 | `title_case_phrasal_about_me_variants` | 10 | title_case_index |
| 19 | `title_case_abbreviation_and_u_n` | 10 | title_case_index |
| 20 | `title_case_options_api` | 6 | title_case_options |
| 21 | `migration_contract` | 5 | migration_contract |

## Test environment

No secrets are needed to run the migrated cargo test suite. `[verifier.env]` ships `ANTHROPIC_API_KEY` and `OPENAI_API_KEY` from the host only because the Harbor cohort template requires them; neither is read by cargo or by the hidden tests.

Toolchain assertion: the native runner asserts `rustc --version` starts with `rustc 1.88.0` before running cargo fetch/test. The cargo cache under `/usr/local/cargo` is populated at image-build time by the seed project (`target_pins` at `=version` pins) plus any base-era Cargo.toml files (none, because base era is TypeScript).

## Absent rule

The agent is counted as having failed to migrate — reward 0.0, no groups graded — if **either**:

1. A `package.json` file is present at the workspace root (`absent_when path='package.json' regex='.*'`), **or**
2. A `Cargo.toml` file is missing from the workspace root (`absent_when path='Cargo.toml' regex='.*' missing_is_absent=true`).

## Expected oracle / nop

- Oracle (`solve.sh` applies `fix.patch` which is the full migration diff): 160/160 tests pass; `tests` contribution = 1.0; `judge` disabled via `REWARDKIT_DISABLE_JUDGE=1` gives neutral 0.0 for that half; reward = `0.8 * 1.0 + 0.2 * 0.0 = 0.8` (judge-free). With judge enabled and a passing judge, reward = 1.0.
- Nop (no change): base state is TypeScript, `package.json` present ⇒ `migration_absent` ⇒ all groups fail ⇒ reward = 0.0.

## Pitfalls

1. **Workspace Cargo.toml vs. package Cargo.toml**: scaffold's `rust_dockerfile_values` accepts `base_requirement_files=[]` because the base commit has no Cargo.toml. `dependency_files` lists every Cargo.toml the hidden tree may need to drop in — all six (root + five package manifests).
2. **Three colliding `index.rs` files**: rust cargo would build three separate binaries named `index`. The verifier's native runner strips hash suffixes and reports `index::<fn>` per binary, which would collide on reporting. Hidden tree solves this by renaming each integration test file's stem to `<crate>_index` or `<crate>_options`.
3. **Replace-dirs is per-package**: `replace_dirs = ['packages/change-case/tests', 'packages/sponge-case/tests', 'packages/swap-case/tests', 'packages/title-case/tests']` — the verifier wipes each package's `tests/` dir before writing the hidden sources, so any planted tests the agent may have shipped under `packages/*/tests/` are discarded.
4. **Test name prefix artefact**: `title-case/tests/index.rs` and `sponge-case/tests/index.rs` have test functions with prefixes `swap_case_` and `random_case_` respectively — an upstream copy-paste artefact in the fork. Test ids must preserve these exact function names; do not rename them.
5. **MSRV pin vs. toolchain pin**: `rust-toolchain.toml` says `channel = "stable"` but `Cargo.toml` declares `rust-version = "1.88"`. The scaffold toolchain pin must be a concrete version matching the base image (`1.88.0`), not `"stable"`.
6. **Doc tests excluded**: the native runner calls `cargo test --test <target> ...` for each target, which does not run doc tests. All 7 doc tests at the reference commit (change_case×4, js_compat/sponge_case/swap_case/title_case×1 each) are ignored by the verifier. The 10 unit tests in `js_compat/src/lib.rs` are also not graded (not integration tests).
7. **js-compat is private**: it is `publish = false` and intentionally not in the deliverables table; it is an internal shim that reproduces ECMAScript runtime behaviour the published crates rely on.

## Deliverables

| ID | Deliverable | Verifier evidence |
|---|---|---|
| D1 | `change_case` core case mapping functions match the TypeScript spec | test group `change_case_core_mapping` |
| D2 | `change_case` handles numbers and mixed alphanumeric inputs as the TypeScript spec did | test group `change_case_number_mixed_inputs` |
| D3 | Pascal-case merge, type-name inputs, and empty-string splitter corner cases | test group `change_case_pascal_merge_split_misc` |
| D4 | `change_case::keys::change_keys` walks JSON with `Depth` control | test group `change_case_keys_deep_transform` |
| D5 | `Options::split` custom splitter hook works | test group `change_case_split_option` |
| D6 | Turkish locale, ignored locale fallback, `PascalCaseOptions` deref, `Options` debug | test group `change_case_locale_pascal_debug` |
| D7 | `sponge_case` preserves input character count | test group `sponge_case_randomised_length_preservation` |
| D8 | `swap_case` inverts ASCII letter case | test group `swap_case_inversion_of_letter_cases` |
| D9 | `title_case` basic capitalisation | test group `title_case_basic_capitalization` |
| D10 | `title_case` small-word table | test group `title_case_small_words` |
| D11 | `title_case` sentence mode and terminators | test group `title_case_sentence_and_terminators` |
| D12 | `title_case` punctuation-aware casing (quotes, underscores, asterisks) | test group `title_case_quotes_and_typography` |
| D13 | `title_case` acronyms and proper nouns | test group `title_case_acronyms_and_proper_nouns` |
| D14 | `title_case` hyphenation and compounds | test group `title_case_hyphenation_and_compounds` |
| D15 | `title_case` versus and go-to patterns | test group `title_case_versus_patterns` |
| D16 | `title_case` URL, email, and media-headline handling | test group `title_case_email_url_media` |
| D17 | `title_case` numbers, dates, and line-break handling | test group `title_case_numbers_dates_newlines` |
| D18 | `title_case` "about me" phrasal fixture family | test group `title_case_phrasal_about_me_variants` |
| D19 | `title_case` mid-sentence abbreviations (`i.e.`, `U.N.`) | test group `title_case_abbreviation_and_u_n` |
| D20 | `title_case::Options` surface replaceable sets and locale builder | test group `title_case_options_api` |
| D21 | Workspace structure, toolchain floor, public API exports, legacy TS artefacts gone | test group `migration_contract` |
| D22 | Rust-idiomatic `Result`-based error handling (no JS-style thrown values for recoverable misuse) | judge criterion `TS-01` |
| D23 | Workspace ships one library crate per published npm package | judge criterion `TS-02` |
