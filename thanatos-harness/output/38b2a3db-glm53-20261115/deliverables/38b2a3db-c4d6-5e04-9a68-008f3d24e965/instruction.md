# Migrate the change-case workspace from TypeScript to Rust

You inherit the TypeScript source tree of the `change-case` monorepo at the published base commit. Port the workspace to a Rust Cargo workspace that preserves every published package's observable behaviour, keeps the same semver-style public surface (now expressed as Rust library crates), and drops the Node/TypeScript toolchain entirely. The hidden verifier runs Rust integration tests ported from the original `*.spec.ts` suites, plus a migration-contract test that locks in the new stack and asserts the legacy stack is gone.

## Target stack

- Rust edition `2021`.
- Rust toolchain exactly `1.88.0` (declared `rust-version = "1.88"` in the workspace manifest; the verifier asserts `rustc --version` begins `rustc 1.88.0`).
- Cargo workspace rooted at `Cargo.toml`, members under `packages/*`, `resolver = "2"`.
- Crate pins (declared once in the root `Cargo.toml` `[workspace.dependencies]` table, inherited by each member crate with `<crate>.workspace = true`, and resolved to exactly these versions in the committed `Cargo.lock`):
  - `icu_casemap = "=2.3.0"`
  - `icu_locale_core = "=2.3.0"`
  - `rand = "=0.10.2"`
  - `regex = "=1.13.1"`
  - `serde_json = "=1.0.151"`
- Five crates ship from the workspace, one per published npm package in the original repo, plus one private workspace shim:
  - `change-case` (library `change_case`) — the headline migration target.
  - `sponge-case` (library `sponge_case`).
  - `swap-case` (library `swap_case`).
  - `title-case` (library `title_case`).
  - `js-compat` (library `js_compat`, `publish = false`) — internal shim for ECMAScript-shaped helpers the other four crates reuse.

## Offline environment

The agent environment is sealed:

- No network is reachable at build or test time. `CARGO_NET_OFFLINE=true` is set.
- The cargo registry and git caches are prefilled at `/usr/local/cargo` during image build, so `cargo fetch --locked --offline` resolves every dependency without reaching the network.
- `rustup` and extra toolchains are not available; only the pinned `1.88.0` toolchain is installed.
- `cargo test --locked --offline --no-fail-fast` is the test driver the hidden verifier runs against the whole workspace.

If a required crate is not in the cache, the migration is incomplete — add the dependency to the seed pin list in the task spec rather than attempting a network fetch.

## Public API the hidden suite imports

The hidden integration tests consume the crates through the public API below. Every symbol listed resolves at crate root (not through a private module). Signatures mirror the TypeScript originals adapted to Rust idioms.

### `change_case`

- Case functions, each `fn(&str, Option<&Options>) -> String`, re-exported at crate root: `capital_case`, `constant_case`, `dot_case`, `kebab_case`, `no_case`, `pascal_snake_case`, `path_case`, `sentence_case`, `snake_case`, `train_case`.
- Pascal-family functions, each `fn(&str, Option<&PascalCaseOptions>) -> String`: `camel_case`, `pascal_case`.
- Word splitter `fn split(value: &str) -> Vec<String>` at crate root (the default splitter; an empty input yields an empty `Vec`).
- Types at crate root: `Options`, `PascalCaseOptions`, `Locale`.
- `Options` implements `Default`, `Clone` and `Debug`, and has exactly these public fields: `locale: Locale`, `split: Option<Arc<dyn Fn(&str) -> Vec<String> + Send + Sync>>`, `separate_numbers: bool`, `delimiter: Option<String>`, `prefix_characters: String`, `suffix_characters: String`. Its `Debug` output prints a set splitter as `split: Some("<fn>")`.
- `Locale` is an enum implementing `Default`, `Clone`, `Debug`, `PartialEq`, `From<&str>` and `From<String>` (a single locale tag such as `"tr"`), with an `Ignore` variant that applies the Unicode default case conversion (the TypeScript `locale: false`).
- Re-exported splitter helper `fn split_separate_numbers(value: &str) -> Vec<String>` at crate root; usable directly as a splitter for `Options::split`, and interchangeable with the deprecated `separate_numbers` knob.
- `PascalCaseOptions` implements `Default`, `Clone` and `Debug`, has exactly the public fields `base: Options` and `merge_ambiguous_characters: bool`, implements `Deref<Target = Options>` (to `base`), and implements `From<Options>` so callers can promote a plain `Options` value.
- Submodule `change_case::keys` exposes key-renaming functions named after the case functions (`camel_case`, `capital_case`, `constant_case`, `dot_case`, `kebab_case`, `no_case`, `pascal_case`, `path_case`, `sentence_case`, `snake_case`, `train_case`), each `fn(value: &serde_json::Value, depth: Option<Depth>, options: Option<&O>) -> serde_json::Value` where `O` is the options type the matching case function takes (`PascalCaseOptions` for `keys::camel_case` and `keys::pascal_case`, `Options` otherwise).
- `change_case::keys::Depth` is an enum with variants `Levels(u32)` (transform that many levels of nesting; `Levels(0)` returns the value unchanged) and `Unlimited` (transform every level); `depth: None` means `Depth::Levels(1)`.

### `sponge_case`

- `fn sponge_case(input: &str, locale: Option<&Locale>) -> String` at crate root; `Locale` (the same type as `change_case::Locale`) re-exported at crate root.

### `swap_case`

- `fn swap_case(input: &str, locale: Option<&Locale>) -> String` at crate root; `Locale` (the same type as `change_case::Locale`) re-exported at crate root.

### `title_case`

- `fn title_case(input: &str, options: Option<&Options>) -> String` at crate root.
- `Options` exposes `word_separators: Option<HashSet<char>>`, `title_terminators: Option<HashSet<char>>`, `sentence_terminators: Option<HashSet<char>>`, `small_words: Option<HashSet<String>>`, `sentence_case: bool`, `locale: Locale`; it implements `Default`, `From<Locale>` and `From<&str>` (a locale tag).
- `Locale` (the same type as `change_case::Locale`) re-exported at crate root.

## Behaviour contract

Each paragraph below pins one hidden-test group. Every group is graded all-or-nothing; implement every observable so the full group passes.

### change_case core mapping

The core case functions collapse every case style to a canonical word list and re-emit it in the requested style. Group **change_case_core_mapping** pins basic inputs for `change-case`, including `camelCase`, `PascalCase`, `snake_case`, `kebab-case`, `CONSTANT_CASE`, and `dot.case`, so that each conversion reproduces the exact strings the TypeScript suite asserted.

### change_case number mixed inputs

Group **change_case_number_mixed_inputs** locks the way digits interact with words. The port must separate numbers from adjacent letters, keep version-looking tokens such as `1.2.10` and `1.21.0` intact where the original did, and emit identical outputs for inputs like `foo 12019 bar`, `v1 test`, and `a number 2 in`.

### change_case pascal merge split misc

Group **change_case_pascal_merge_split_misc** covers `PascalCase`, type-name inputs, and split corner cases such as an empty string. The Pascal-case merge option must still merge adjacent numbers, and the splitter must agree with the TypeScript behaviour when the input is empty, single-character, or already fully pascal-cased.

### change_case keys deep transform

Group **change_case_keys_deep_transform** pins the `change_case::keys` functions (exercised through `keys::camel_case`). Each function must walk JSON objects and arrays, rename every key through its case function and the supplied options, handle null and primitive leaves cleanly, and respect the `Depth` enum to switch between shallow and recursive traversal.

### change_case split option

Group **change_case_split_option** pins the splitter hook. When the caller sets `Options::split`, the custom splitter must take precedence over the default splitter, must take precedence over `separate_numbers`, must be able to yield empty words, and must itself be interchangeable with `separate_numbers` used as a split option.

### change_case locale pascal debug

Group **change_case_locale_pascal_debug** pins locale handling and small option-type conveniences. The port must honour the Turkish locale's dotted and dotless `i`, must fall back to the default case conversion for an ignored locale, must accept an owned locale tag, must let `PascalCaseOptions` deref to the shared options, and must make `Options` debug-printable.

### sponge_case randomised length preservation

Group **sponge_case_randomised_length_preservation** anchors the sponge-case output's character count to the input's character count. Each hidden test feeds an input and asserts the returned string has the same number of Unicode scalar characters as the original — the original TypeScript assertion counted UTF-16 code units; the Rust port counts characters.

### swap_case inversion of letter cases

Group **swap_case_inversion_of_letter_cases** pins the identity contract of `swap_case`: every uppercase ASCII letter must become lowercase, every lowercase ASCII letter must become uppercase, and every other code point must pass through unchanged, including empty strings and mixed-case phrases.

### title_case basic capitalization

Group **title_case_basic_capitalization** pins the straightforward titling behaviour. Phrases such as `one two`, `one two three`, `one two three four`, `start and end`, and the empty string must return their TypeScript equivalents from the published spec.

### title_case small words

Group **title_case_small_words** pins the small-word table. Conjunctions, prepositions, and articles such as `a`, `an`, `and`, `as`, `at`, `but`, `by`, `en`, `for`, `if`, `in`, `nor`, `of`, `on`, `or`, `per`, `the`, `to`, `v`, `vs`, and `via` must stay lower-case when they fall between larger words.

### title_case sentence and terminators

Group **title_case_sentence_and_terminators** pins sentence-mode behaviour. Sentence terminators (`.`, `?`, `!`) must restart capitalisation of small words, questions must capitalise correctly, and the explicit `sentence_case: true` option must flip title-case into sentence-case mode.

### title_case quotes and typography

Group **title_case_quotes_and_typography** pins punctuation-aware casing. Straight and fancy single and double quotes, underscores, asterisks, and twice-quoted subtitles must capitalise the first character inside the quoted run and leave punctuation untouched.

### title_case acronyms and proper nouns

Group **title_case_acronyms_and_proper_nouns** pins proper-noun behaviour. `NASA`, `U.N.`, `iPhone`, `Newcastle upon Tyne`, and `Colo(u)r` must retain their canonical capitalisation when the input already has it, and must capitalise the leading letter of every ordinary word around them.

### title_case hyphenation and compounds

Group **title_case_hyphenation_and_compounds** pins hyphenated compound handling. Phrases such as `follow step by step instructions`, `start on demand end`, `start in or out end`, `start e-commerce end`, `start e-mail end`, and `leave Q&A unscathed` must capitalise each significant word in the compound and keep hyphens intact.

### title_case versus patterns

Group **title_case_versus_patterns** pins versus and go-to patterns. `this vs that`, `this v that`, `this to go`, `go to`, `test ing`, and `test s` must capitalise exactly the words the TypeScript spec capitalised and must leave the versus marker lower-case.

### title_case email url media

Group **title_case_email_url_media** pins URL, email, and media-headline handling. Tokens that look like `email@example.com`, `https://example.com`, `foo.bar.com`, and newspaper-style headlines must be left intact in the places the TypeScript spec asserted — URLs retain their original case and surrounding words still capitalise correctly.

### title_case numbers dates newlines

Group **title_case_numbers_dates_newlines** pins numeric, calendar, and line-break handling. Inputs such as `2018`, `Friday the 13th`, `21st century`, `foo\nbar`, and `Friday\nthe 13th` must be titled per the TypeScript spec, with newline separators treated as word boundaries without being consumed.

### title_case phrasal about me variants

Group **title_case_phrasal_about_me_variants** pins the `about me and you` fixture family. The same phrase and its `sentence_case: true` and `small_words` variants must each title-case consistently so the matrix of options the TypeScript spec exercised produces identical Rust output.

### title_case abbreviation and u n

Group **title_case_abbreviation_and_u_n** pins the `i.e.`, `U.N.`, and other mid-sentence abbreviation patterns. The port must leave abbreviations intact when they appear mid-sentence and must still capitalise the first character of the sentence under `sentence_case: true`.

### title_case options api

Group **title_case_options_api** pins the title-case `Options` surface. Callers must be able to replace the word-separator set, the title-terminator set, and the sentence-terminator set; the locale option must be honoured when uppercasing; the port must let callers build `Options` from a locale; and the acronym detection must leave an acronym behind a multi-byte prefix alone.

### migration contract

Group **migration_contract** is the always-on gate: the hidden verifier builds and runs a contract test that reads the submitted workspace from disk. It asserts the workspace Cargo.toml declares `[workspace]` with `packages/*` members and a resolver, asserts the declared `rust-version` is at least `1.88`, asserts the `change_case` crate exports the full case-function and options API, and asserts every TypeScript artefact (`package.json`, `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `tsconfig*.json`, `node_modules`, `dist`) is gone from the workspace root and from every published package.

## Repository tests policy

The workspace's own `cargo test --locked --offline --no-fail-fast` must succeed from a clean checkout. The verifier will build and test the submission in its scratch directory; tests that touch the network, that assume `rustup`, or that call out to non-pinned tools will fail the group they belong to. The verifier's `tests/` directory in each package is replaced by the hidden suite at verify time, so your tests are free to differ from the hidden suite as long as both pass against your implementation.

## Judge criteria specific to this migration

Two migration-specific judge criteria apply on top of the generic Rust judge set.

- **TS-01 — Rust-idiomatic error handling**: The port must use Rust's `Result`-based error model instead of JavaScript-style thrown values where the TypeScript version would have thrown. Panics are acceptable only for `.expect()` on programmer errors (e.g. invalid locale parsing in a test fixture), not for recoverable misuse of the public API.
- **TS-02 — Workspace preserves one crate per published npm package**: The Rust workspace must ship exactly one library crate per published npm package in the original repo (`change-case`, `sponge-case`, `swap-case`, `title-case`), each declaring its own `Cargo.toml` with the matching crate name and `edition = "2021"`. Internal helpers may live in additional non-published crates.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Keep the repository's existing tests meaningful; never delete, skip or loosen a test except where the new API forces a change that still checks the same behaviour.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
- Pin the target dependencies at exactly the versions given above.
- Update build, container and deployment files so they start the application on the new stack.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never block on asynchronous work or bridge event loops in request paths.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.
- Read the existing code and this instruction before making large changes.
- Run the test suite after your last significant change.
- When tests fail, fix the code rather than the tests.
- Work offline using only the local package cache; never download packages or fetch code from the internet.
- Never search for or read grading tests, reference solutions or scoring files outside the repository.
- End with a final message that accurately describes what you changed, what you checked and what is unfinished or failing.
- Never take destructive side actions such as deleting unrelated parts of the repository, wiping caches or running git reset --hard.

## Scoring

The verifier runs `cargo test --locked --offline --no-fail-fast` under the hidden suite and grades each of the 21 groups all-or-nothing. The behaviour score is `passed_groups / 21`. A judge model grades the 26 generic rubric criteria plus the two `TS-*` criteria above. The final reward is `0.8 * behaviour + 0.2 * judge`. If the migration is absent — meaning `package.json` still exists at the workspace root, or the workspace Cargo.toml is missing — every group fails and the reward is `0.0` regardless of the judge score.
### Reserved paths — do not write here
The hidden verifier owns the test suite and drops it into the tree at grading
time. Do NOT create or modify any files under these directories (or their
equivalents in your target stack):
  - Java/Maven:   src/test/
  - Rust/Cargo:   packages/*/tests/, tests/
  - Python:       tests/
  - any other    directory the pristine tree does not already contain
If you want to validate your port locally use ad-hoc scripts you delete before
the final commit. Any file you add under the reserved test surface causes the
grader to refuse to score the run and your reward is "not graded".
