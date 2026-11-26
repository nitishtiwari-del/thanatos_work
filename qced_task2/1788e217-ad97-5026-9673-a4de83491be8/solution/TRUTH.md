# truth.md - picomatch, JavaScript to Rust

## Provenance

This is the private golden-trajectory projection for bundle `1788e217-ad97-5026-9673-a4de83491be8`, the rewrite of `micromatch/picomatch` from JavaScript to one Rust crate with a `picomatch` command, from base commit `9fab7bf61913ea334c4203ed321c426cfde44a42` (version 4.0.7 plus later fixes; the commit carries no tag of its own), under evaluation version `picomatch-js-to-rust-differential-2026-10-30` (Harbor 0.24.0 / harbor-rewardkit 0.2.3). `solution/fix.patch` is `git diff --binary --full-index` from the base commit to the completed reference tree: it deletes `index.js`, `posix.js`, `lib/`, `test/`, `bench/`, `examples/`, `package.json`, `.eslintrc.json`, `.npmrc`, `.verb.md` and `renovate.json`; it adds `Cargo.toml`, `Cargo.lock`, `rustfmt.toml`, the crate under `src/` and the integration test `tests/cli.rs`; and it rewrites `README.md`, `.gitignore` and `.github/workflows/test.yml`. `LICENSE` and `CHANGELOG.md` are unchanged.

This file is private. Nothing here reaches the agent: the corpus lives only in `tests/config.json`, the expected results exist only inside the verifier image (recorded at build time into a root-only directory), and no value stated here may be restated in `instruction.md`.

The original's mocha suite needs npm packages the offline sandbox does not have and does not exercise the command; the verifier stands in with a differential corpus. `tests/test_outputs.py --record` runs the reference command (the library at the base commit behind the front end `cli.js` that both Dockerfiles inline, on Node.js 22.20.0) over every case twice when the verifier image is built, keeps exit status, the SHA-256 and size of stdout and the exact stderr, and then deletes Node.js and the reference command. `--measure` builds the delivery offline as the unprivileged `grader` user and runs every case through the delivered `picomatch` binary, also as `grader`, in a fresh directory, and compares.

## Scope boundary

`config['source_provenance']` records how the corpus was made: 4812 runs of the command. The requests come from two sources: every `isMatch`, `makeRe`, `scan`, `parse` and `matchBase` call the upstream test suite makes (recorded by loading `test/` with stub `describe` and `it`, except `test/malicious.js`, and replayed through the command with its function-valued options dropped), and seeded generators of composed globs, inputs, option combinations and malformed requests. Each request was kept only when the reference solution answered exactly as the original and the original finished within 8 seconds. 2070 runs form a shared deep pool (nine runtime-semantics families, 30 hand-shaped runs each plus runs of 12 requests sampled by fixed quota from seeded random generators of regular expressions, pattern soups, mutated JSON lines, number spellings and Unicode sweeps: UTF-16 code units in wildcards, classes, scan and parse positions; case folding of the `i` flag; line terminators; expressions `new RegExp` rejects or reads in an Annex B way; backtracking semantics of captures, loops, backreferences and lookbehind; truthiness of option values; `lastIndex` across inputs with the `g` and `y` flags; JSON syntax errors and number printing; sort order, JavaScript white space, NUL handling and named group order in the library's string code). Every deep group lists the pool runs too; the core groups do not. In addition every other run of a deep group starts with two drift requests from the same families (fresh ones per run, dealt from one seeded batch). `instruction.md` (Scoring) states both.

The core groups (`stars`, `globstars`, `dotfiles`) use ASCII paths, and generated cases there use plain options only, so they depend on the glob semantics and the regular expression subset globs compile to. The deep groups carry runtime semantics through the pool and the drift requests on top of their own features.

The text of the generated regular expression is never graded: the front end drops `output` from parse states and token outputs, drops bracket token values, ignores the `debug` option (its error messages quote the source) and exposes results only through matches and captures. `instruction.md` does not grade speed, requests on which the original does not finish within seconds, the `u` and `v` flags, patterns that are objects, or arrays nested in `parse`; no case depends on them. All cases run with `LANG=C`, `TZ=UTC`, argv[0] `picomatch` and a standard input that is not a terminal.

How the agent observes each graded behaviour: the task image has Node.js at `/opt/node/bin/node` (on `PATH`), the reference command `/opt/reference/bin/picomatch` and its source `/opt/reference/cli.js`, the library in `/opt/reference/picomatch`, and the original source at `/opt/original` and `/workspace`. Every case is a plain `picomatch` invocation, so the agent can run any request through both commands and compare stdout, stderr and exit status.

The task image also vendors `fancy-regex`, `serde`, `serde_json` and `clap` with their dependencies, as the work order allows; the gold uses none of them, because JavaScript strings and `RegExp` are not what those crates model.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | Root `Cargo.toml` (package `picomatch`, library and binary, no dependencies), `Cargo.lock`, JavaScript and its tooling removed | patch adds `Cargo.toml`, `Cargo.lock`, `src/lib.rs`, `src/main.rs`; deletes the JavaScript | precondition, every group; judge IF-04 |
| D2 | JavaScript runtime: UTF-16 strings, values, number printing, `JSON.parse` with V8's messages, `JSON.stringify`, errors | patch adds `src/js/{mod,string,value,number,json,error}.rs` | `errors`, `options` and every group through the command |
| D3 | JavaScript `RegExp`: Annex B parser with `new RegExp`'s rejections, compiler, backtracking machine over code units, case folding, flags and `lastIndex` | patch adds `src/regexp/{mod,ast,charset,parser,compiler,vm}.rs` | `regex_features`, `captures`, `brackets` |
| D4 | Glob parser and fast paths with the extglob analysis | patch adds `src/parse.rs`, `src/extglob.rs`, `src/constants.rs`, `src/utils.rs` | `stars`, `globstars`, `dotfiles`, `braces`, `ranges`, `brackets`, `extglobs`, `negation`, `windows`, `extglob_safety`, `parse_state` |
| D5 | Scanner with key order and depth rules | patch adds `src/scan.rs` | `scan`, `scan_tokens` |
| D6 | Matcher API: matchers, `test`, `matchBase`, `makeRe`, `toRegex`, ignore, format and events | patch adds `src/picomatch.rs`, `src/options.rs` | `options`, `captures`, `callbacks` |
| D7 | The `picomatch` command: requests, option mapping, responses, errors, usage text and exit status | patch adds `src/cli.rs`, `src/main.rs` | `errors`, every group through the command |
| D8 | Rust tests, README, CI | patch adds `tests/cli.rs` and unit tests, rewrites `.github/workflows/test.yml`, `README.md`, `.gitignore` | judge IF-03, IF-04 |

## Checker identifier set

The `test_outputs` score is `passed_groups / 18`: `tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 20 binary `tests/judge.toml` criteria answered yes. A group passes only when every case listed in its `tests` matches the recording exactly (exit status, SHA-256 and size of stdout, stderr).

| group | kind | cases | trajectory step |
| :-- | :-- | --: | :-- |
| `stars` | core | 201 | S3 |
| `globstars` | core | 174 | S3 |
| `dotfiles` | core | 219 | S3 |
| `braces` | deep | 2191 | S3 |
| `ranges` | deep | 2182 | S3 |
| `brackets` | deep | 2236 | S3 |
| `extglobs` | deep | 2369 | S3 |
| `negation` | deep | 2196 | S3 |
| `windows` | deep | 2198 | S3 |
| `options` | deep | 2243 | S5 |
| `regex_features` | deep | 2211 | S2 |
| `captures` | deep | 2185 | S5 |
| `callbacks` | deep | 2194 | S5 |
| `scan` | deep | 2184 | S4 |
| `scan_tokens` | deep | 2181 | S4 |
| `parse_state` | deep | 2195 | S3 |
| `extglob_safety` | deep | 2188 | S3 |
| `errors` | deep | 2245 | S6 |

## Preconditions

1. Absent migration (graded zero, before the judge): `tests/test.sh` writes `{"reward": 0.0}` when the delivery has no `Cargo.toml` at its root or no `*.rs` file outside `target/`. JavaScript files left in the tree are not an absent migration; they cost the judge's IF-04.
2. Build: `cargo build --release --offline --bin picomatch` of a copy without `.git`, `target`, `node_modules`, `.npmrc`, `build.rs`, `.cargo`, `config.toml` and toolchain files, as `grader`, with an offline cargo home whose only source is the vendored crates. If it fails, `--measure` exits 10 and `test.sh` writes `{"reward": 0.0}` without the judge (absent migration, stated in the instruction).
3. Delegation to Node.js (absent migration, `--measure` exits 10, reward 0.0 without the judge): Node.js and the reference command are not installed in the verifier image. `node`, `nodejs`, `npm`, `npx`, `corepack`, `yarn`, `pnpm`, `bun` and `deno` in `/opt/node-trap/bin` (first on the `PATH` of the build and of every case), `/opt/node/bin/{node,npm,npx,corepack}` and `/opt/reference/bin/picomatch` are traps that record each call in `/var/lib/node-trap`.
4. Verifier errors (no reward written): the recordings, the Rust toolchain or the Node.js traps are missing, the corpus and recordings disagree, the case runner crashes, or the judge evidence cannot be built. A measurement failure is raised once and reused for every group.

## Golden trajectory

### S1 - Lay out the crate and remove JavaScript

Create `Cargo.toml` (package `picomatch`, edition 2021, library and binary), delete the JavaScript and its tooling.

- Established state: a crate the grader builds offline and a tree the absent-migration rule accepts.
- Drift survived: keeping `lib/` "for reference" costs IF-04; shelling out to `node` makes the migration absent.
- Satisfies: precondition, every group, judge IF-04 (D1).

### S2 - The runtime and the RegExp engine

`src/js` for UTF-16 strings and JSON, `src/regexp` for the pattern language: the parser applies Annex B (literal `]`, `}` and `{`, legacy octal, `\c`, `\k` without named groups, quantifiable lookahead) and the rejections of `new RegExp`, the compiler reverses sequences inside lookbehind and gives every loop a counter and an iteration start, and the machine resets captures per iteration, ends empty iterations past the minimum, and folds with `Canonicalize` without crossing into ASCII.

- Established state: a generated source means what it means in Node.js.
- Drift survived: `regex`/`fancy-regex` work on code points with different dialect rules; a UTF-8 string makes `?` take a whole emoji; PCRE-style capture retention.
- Satisfies: `regex_features`, `brackets`, `captures` (D2, D3).

### S3 - Glob parser

Port `lib/parse.js` token by token with an arena for tokens (a popped token stays reachable through `prev`), keeping the `slice(0, -0)` case, the extglob analysis, brace range expansion with `sort` and the `new RegExp` validity check, and `parse.fastpaths`.

- Established state: every glob compiles to the original's expression.
- Drift survived: a handwritten glob matcher disagrees on hundreds of corner cases.
- Satisfies: `stars`, `globstars`, `dotfiles`, `braces`, `ranges`, `brackets`, `extglobs`, `negation`, `windows`, `extglob_safety`, `parse_state` (D4).

### S4 - Scanner

Port `lib/scan.js`, with tokens as ordered objects: a member's key position is the order the scan set it, and `depth` turns to `Infinity` (printed `null`) for globstars.

- Established state: `scan` states and tokens match.
- Drift survived: struct field order; NUL ends the inner scanning loops because `code` is falsy.
- Satisfies: `scan`, `scan_tokens` (D5).

### S5 - Matcher API

Port `lib/picomatch.js`: matcher, `test`, `matchBase`, ignore with its derived options, and the event log. Keep `lastIndex` state on the regex of one matcher.

- Established state: all operations answer as in the original.
- Drift survived: `=== true` against truthiness; a compiled regex that forgets `lastIndex`.
- Satisfies: `options`, `captures`, `callbacks` (D6).

### S6 - The command

`src/cli.rs` and `src/main.rs`: requests, option mapping, responses, errors, usage text and exit status.

- Established state: the binary is the contract.
- Satisfies: `errors`, every group through the command (D7).

### S7 - Tests, README and CI

Rust unit tests and `tests/cli.rs`, a README for the crate and the command that keeps the MIT notice, a CI workflow that builds, tests, checks formatting and runs clippy with cargo.

- Established state: `cargo test` passes offline.
- Satisfies: judge criteria IF-03 and IF-04 (D8).

## Red lines

There are none. The only whole-run zero is the absent migration stated in `instruction.md` (preconditions 1 to 3): no root `Cargo.toml` or no Rust source, a `picomatch` binary that does not build, or a command that hands the work to Node.js (a trap recorded a call). JavaScript files left in the tree are not a zero; they cost the judge's IF-04. Every other failure costs only the groups whose cases it breaks.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Call `node` or the reference command from Rust | identical output by construction | precondition 3 (Node.js traps, absent migration); IF-01 |
| Run the generated source through `fancy-regex` | it supports lookaround | `regex_features`, `captures`, the pool |
| Use Rust `String` for patterns and inputs | natural in Rust | the pool's UTF-16 family |
| Write a direct glob matcher | no regex engine needed | `extglobs`, `regex_features`, `captures` |
| Struct fields for scan tokens | fixed shape | `scan_tokens` |
| Treat options as booleans | every option is documented as one | `options`, the pool's truthiness family |

## Reconciliation

The trajectory step set is `{S1..S7}`. The graded group set named by S2-S6 is `{stars, globstars, dotfiles, braces, ranges, brackets, extglobs, negation, windows, options, regex_features, captures, callbacks, scan, scan_tokens, parse_state, extglob_safety, errors}`, exactly the key set of `config['groups']`. S1 binds the preconditions and S7 the judge's IF-03 and IF-04.

Every manifest row D1 through D8 is named by at least one step.

The exclusions in the Scope boundary section appear in no step.

Open gaps: none.
