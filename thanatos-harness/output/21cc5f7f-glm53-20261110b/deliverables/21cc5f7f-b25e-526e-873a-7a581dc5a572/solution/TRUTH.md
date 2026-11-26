# truth.md - pastel, Rust to JavaScript

## Provenance

This is the private golden-trajectory projection for bundle `21cc5f7f-b25e-526e-873a-7a581dc5a572`, the rewrite of `sharkdp/pastel` from Rust to one Node.js 22 project with a `pastel` command, from base commit `5e9f9c01fe167f59ecc0888975c7ddc095816ca2` (release v0.12.0), under evaluation version `pastel-rust-to-javascript-differential-2026-10-31` (Harbor 0.24.0 / harbor-rewardkit 0.2.3). The metadata's `reference_commit` is `96e18019ed600eb18d81e78918a249cdde77aab3`: the reference commit published by the coordinator on branch `zero-gold-21cc5f7f` of the fork `Zahgon/pastel` as base plus `solution/fix.patch`.

`solution/fix.patch` is the diff from the base commit to the completed reference tree (113 files, 16788 insertions, 8760 deletions). It deletes `Cargo.toml`, `Cargo.lock`, `build.rs`, `benches/parse_color.rs`, every `src/**/*.rs` and `tests/integration_tests.rs`; it adds `package.json` (package `pastel`, `"type": "module"`, `bin` `pastel` -> `bin/pastel.js`, no dependencies, `npm test` = `node --test "test/*.test.js"`), `bin/pastel.js`, the library in `src/lib/` (colour model and spaces, the colour-string parser, ANSI, delta E, names, distinct, random, Rust number semantics in `rustfmt.js`, the libm `pow` in `pow.js`), the command in `src/cli/` (with `src/cli/clap/`, a re-implementation of the parts of clap 4.5, clap_lex, anstream, anstyle-parse and strsim that pastel's command line shows), the subcommands in `src/cli/commands/`, `bench/parse_color.js` and the tests in `test/` (the 74 ported Rust tests and 70 more); and it rewrites `README.md`, `.gitignore`, `.github/workflows/CICD.yml` and `.github/dependabot.yml`. `LICENSE-MIT`, `LICENSE-APACHE`, `CHANGELOG.md` and `doc/` are unchanged. Ported files keep the pastel notice; `src/lib/delta_e.js` keeps the Elliot Jackson MIT block of `src/delta_e.rs`, `src/cli/clap/*` carries the notices of clap, strsim, anstyle and utf8parse, and `src/lib/pow.js` the MIT notice of Arm Optimized Routines, whose tables it matches word for word.

This file is private. Nothing here reaches the agent: the corpus lives only in `tests/config.json`, the expected results exist only inside the verifier image (recorded at build time into a root-only directory), and no value stated here may be restated in `instruction.md`.

The original's own tests are Rust unit tests and an `assert_cmd` integration test; the verifier stands in with a differential corpus. `tests/test_outputs.py --record` runs the original binary (built with `cargo build --release --locked` at the base commit in `rust:1.88-bookworm` by digest, the same build the task image ships at `/opt/reference/bin/pastel`) over every case twice when the verifier image is built, keeps exit status, the SHA-256 and size of stdout and the exact stderr, and then deletes the binary. `--measure` copies the delivery as the unprivileged `grader` user, makes its `bin` entry the `pastel` command and runs every case through it, also as `grader`, in a fresh directory, and compares.

## Scope boundary

`config['source_provenance']` records how the corpus was made: 11910 runs of the command, each its arguments, optional environment variables and bytes on standard input. The sources: every invocation of the upstream integration tests, the colour strings of the upstream unit tests, every deterministic example of `README.md`, the long help texts and `doc/demo-scripts/gradient.sh`, seeded generators over every subcommand, option value and colour-string form, and targeted additions from five audits of the reference solution (grammar and numbers, colour maths, the command-line library, standard input and process behaviour, coverage). Each case was kept only when two recordings of the original on linux/arm64 and two on linux/amd64 agreed byte for byte and the reference solution matched them. The reference solution was also checked against the original on two fresh corpora from the same generators with other seeds (10,674 and 12,178 runs), on about 864,000 bulk near-neutral colour lines and on separate probes of the command-line library; every check gave 0 differences.

The gold round's corpus had one more group, `libm-near-neutral` (275 runs of colours whose Lab and OkLab chroma nearly cancels), whose output follows the last bits of the system `pow`. It is left out of this task: no other case depends on those bits (checked by running the corpus with V8's `Math.pow` in place of the exact `pow`), and its stability on real amd64 hardware with fused multiply-add was not shown.

Every group is all-or-nothing. The three core groups (`hex_colours`, `rgb_hex_cmyk_output`, `hsl_hsv_output`) hold only runs whose output no single common porting shortcut changes. The shortcuts were found by applying each, one at a time, to a copy of the reference solution and running the corpus: JavaScript's `toFixed`, `Math.max`/`Math.min` clamping, `Number()` and `parseInt` for Rust's number parsing, a truncating integer cast, `String.prototype.trim`, `toLowerCase` for case-insensitive prefixes, a hue of 360 wrapped to 0, unrounded sort and ANSI keys, ignoring `COLUMNS`, stripping only SGR escape sequences and another suggestion threshold. Runs a shortcut changes go to the deep groups: those of the core sources to `colour_string_edges` and `rounding_and_non_finite`. A shared pool of 511 runs sampled per shortcut family with a fixed seed (every Unicode trimming and prefix run, quotas for the others) is listed by all eleven deep groups, as `instruction.md` (Scoring) states; a pool run leaves its home group. Runs whose command has its own logic (`mix`, `gradient`) were not sampled for the pool, so a port that breaks one of those features loses only its group.

Not graded, and in no case: `random`, `distinct`, `pick` and `colorcheck` beyond their help, argument and colour errors and runs that generate no colours (the deterministic all-fixed `distinct` runs were removed); `sort-by random` and `list -s random` with more than one distinct colour; anything that needs a terminal; arguments that are not valid UTF-8 (the case format holds JSON strings); speed. All cases run with `LANG=C`, `TZ=UTC`, argv[0] `pastel`, a `PATH`, the case's own variables and pipes for the standard streams.

How the agent observes each graded behaviour: the task image has the reference command `/opt/reference/bin/pastel` (the original binary), the original source at `/opt/original` and `/workspace`, and Node.js 22.20.0 with npm, `python3` and `git`; it has no Rust toolchain and no crate sources. Every case is a plain `pastel` invocation, so the agent can run any invocation through both commands and compare stdout, stderr and exit status.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | Root `package.json` (package `pastel`, ES modules, `bin` `pastel`, no dependencies) and `bin/pastel.js`; Rust and Cargo files removed | patch adds `package.json`, `bin/pastel.js`; deletes the Rust | precondition, every group; judge IF-04, IF-05 |
| D2 | Rust number semantics: `{}` and `{:.N}` printing, `f64::round`, saturating casts, NaN-ignoring `max`/`min`, `str::parse` for `f64` and `usize`, Unicode trimming, and the libm `pow` | patch adds `src/lib/rustfmt.js`, `src/lib/pow.js` | `rounding_and_non_finite`, `lab_oklab_output`, `input_and_errors` and every deep group through the pool |
| D3 | Colour model: RGB, HSL, HSV, CMYK, XYZ, LMS, Lab, LCh, OkLab, OkLCh, mixing, colour scales, colourblindness, delta E, names, ANSI 8-bit approximation | patch adds `src/lib/{color,helper,types,delta_e,named,ansi}.js` | `hex_colours`, `rgb_hex_cmyk_output`, `hsl_hsv_output`, `lab_oklab_output`, `ansi_and_paint`, `modifiers`, `mix_gradient`, `names_and_sorting` |
| D4 | Colour-string grammar with nom's alternative order, cuts and byte-length case-insensitive tags | patch adds `src/lib/parser.js` | `hex_colours`, `functional_colours`, `colour_string_edges` |
| D5 | The command-line library: argument parsing, help and usage layout and wrapping, styling, error texts and suggestions, escape stripping | patch adds `src/cli/clap/*.js`, `src/cli/cli.js` | `help_usage`, `cli_errors` |
| D6 | The subcommands, colour input from arguments and standard input, output, pastel's errors and exit statuses | patch adds `src/cli/{main,output,error,config,utility,colorspace}.js`, `src/cli/commands/*.js` | `ansi_and_paint`, `modifiers`, `mix_gradient`, `names_and_sorting`, `input_and_errors` |
| D7 | Tests, README, CI | patch adds `test/*.js`, rewrites `README.md`, `.github/workflows/CICD.yml`, `.github/dependabot.yml`, `.gitignore` | judge IF-03, IF-04 |

## Checker identifier set

The `test_outputs` score is `passed_groups / 14`: `tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 20 binary `tests/judge.toml` criteria answered yes. A group passes only when every case listed in its `tests` matches the recording exactly (exit status, SHA-256 and size of stdout, stderr); a deep group lists the pool's runs as `<group>::pool-NNNN`, and each run is executed once.

| group | kind | own runs | with pool | trajectory step |
| :-- | :-- | --: | --: | :-- |
| `hex_colours` | core | 388 | 388 | S3 |
| `rgb_hex_cmyk_output` | core | 465 | 465 | S2 |
| `hsl_hsv_output` | core | 399 | 399 | S2 |
| `functional_colours` | deep | 963 | 1474 | S3 |
| `colour_string_edges` | deep | 431 | 942 | S3 |
| `lab_oklab_output` | deep | 960 | 1471 | S2 |
| `rounding_and_non_finite` | deep | 159 | 670 | S1 |
| `ansi_and_paint` | deep | 1002 | 1513 | S5 |
| `modifiers` | deep | 741 | 1252 | S5 |
| `mix_gradient` | deep | 1017 | 1528 | S5 |
| `names_and_sorting` | deep | 724 | 1235 | S5 |
| `input_and_errors` | deep | 1289 | 1800 | S5 |
| `help_usage` | deep | 1859 | 2370 | S4 |
| `cli_errors` | deep | 1002 | 1513 | S4 |

## Preconditions

1. Absent migration (graded zero, before the judge): `tests/test.sh` writes `{"reward": 0.0}` when the delivery has no `package.json` at its root or no `.js`, `.mjs` or `.cjs` file outside `node_modules` and `.git`. Rust files left in the tree are not an absent migration; they cost the judge's IF-04.
2. A usable command: the copy of the delivery leaves out `.git`, `node_modules`, `.npmrc`, `target`, `build.rs`, `.cargo` and `config.toml`; its `package.json` must name an existing file through `bin.pastel` (or a string `bin` with `name` `pastel`) inside the tree, which `node --check` accepts. Otherwise `--measure` exits 10 and `tests/test.sh` writes `{"reward": 0.0}` without the judge (absent migration, stated in the instruction).
3. Delegation to Rust (absent migration, `--measure` exits 10, reward 0.0 without the judge): the original binary is not installed in the verifier image. `cargo`, `rustc`, `rustup`, `rustfmt`, `rustdoc`, `clippy-driver` and `pastel` in `/opt/rust-trap/bin` (first on the `PATH` of every case) and `/opt/reference/bin/pastel` are traps that record each call in `/var/lib/rust-trap`; every native program, shared object or WebAssembly module in the copied delivery is replaced by such a trap before the cases run.
4. Verifier errors (no reward written): the recordings, Node.js or the traps are missing, the corpus and recordings disagree, the case runner crashes, or the judge evidence cannot be built. A measurement failure is raised once and reused for every group.

## Golden trajectory

### S1 - Rust number semantics

`src/lib/rustfmt.js`: `{:.N}` from the exact binary value with ties to even and the sign of negative zero kept, `{}` as the shortest round-trip digits without exponent notation, `f64::round`, saturating `as` casts, `f64::max`/`min` that ignore NaN, `powi` as repeated multiplication, `str::parse::<f64>` and `::<usize>` grammars, `char::is_whitespace` trimming. `src/lib/pow.js`: the libm `pow` with fused multiply-adds.

- Established state: every printed number and every parsed argument is Rust's.
- Drift survived: `toFixed` rounds the decimal approximation and drops the sign of `-0`; `Math.min(Math.max(...))` propagates NaN where Rust's clamp gives the upper bound; `Number()` accepts hex, white space and `_`-free forms Rust rejects and rejects forms Rust accepts.
- Satisfies: `rounding_and_non_finite`, the pool's number-parsing, float-formatting and non-finite families (D2).

### S2 - Colour model

`src/lib/color.js` and helpers, keeping every Rust expression's operation order, `Hue` that keeps 360, `MaxPrecision`, the stable sorts and `min_by_key` over truncated keys.

- Established state: every conversion prints the original's digits.
- Drift survived: algebraic simplification of a formula changes the hue of near-gray colours; a wrapped hue of 360 prints 0.
- Satisfies: `rgb_hex_cmyk_output`, `hsl_hsv_output`, `lab_oklab_output` (D3).

### S3 - Colour-string grammar

`src/lib/parser.js`: nom 7's combinators as the original composes them, with the trim of Unicode white space, the dangling exponent that aborts the whole alternative, `tag_no_case` comparing characters but splitting the input at the tag's byte length, ASCII-only `alpha1` and `hex_digit1`.

- Established state: every colour string is accepted or rejected as by the original, with the same values.
- Drift survived: a regular-expression parser or JavaScript `trim`/`toLowerCase` accepts strings the original rejects.
- Satisfies: `hex_colours`, `functional_colours`, `colour_string_edges` (D4).

### S4 - The command-line library

`src/cli/clap/`: argument lexing and parsing, help templates with clap's text wrapping and the `COLUMNS` rules, short and long help, usage strings, every error kind with its context, tips and Jaro suggestions, styled output with anstream's colour choice and escape stripping; `src/cli/cli.js` builds the command as `cli.rs` does.

- Established state: help, usage and parser errors are byte-identical.
- Drift survived: a hand-written argument parser with approximate texts; wrapping at a fixed width; stripping only SGR escape sequences.
- Satisfies: `help_usage`, `cli_errors`, the pool's command-line-library family (D5).

### S5 - Commands, input and output

`src/cli/main.js`, `output.js`, `error.js`, `commands/*.js`: colour arguments and standard-input lines (`-` placeholders, invalid UTF-8), the colour modes and painting, every subcommand, pastel's error texts and exit statuses, line-buffered standard output.

- Established state: every subcommand answers as the original, including partial output before an error.
- Satisfies: `ansi_and_paint`, `modifiers`, `mix_gradient`, `names_and_sorting`, `input_and_errors` (D6).

### S6 - Package and entry

`package.json` and `bin/pastel.js`, Rust and Cargo files deleted.

- Established state: a command the grader can run from a clean copy and a tree the absent-migration rule accepts.
- Drift survived: shelling out to the reference command or a compiled binary makes the migration absent.
- Satisfies: precondition, every group, judge IF-04 and IF-05 (D1).

### S7 - Tests, README and CI

The 74 Rust tests ported to `node --test` with tests of the command, a README for the Node project, a CI workflow that runs `npm test`.

- Established state: `npm test` passes offline.
- Satisfies: judge criteria IF-03 and IF-04 (D7).

## Red lines

There are none. The only whole-run zero is the absent migration stated in `instruction.md` (preconditions 1 to 3): no root `package.json` or no JavaScript source, no usable `pastel` bin entry, or a command that hands the work to Rust (a trap recorded a call). Rust files left in the tree are not a zero; they cost the judge's IF-04. Every other failure costs only the groups whose cases it breaks.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Call the reference command or `cargo` from JavaScript | identical output by construction | precondition 3 (traps, absent migration); IF-01 |
| Carry a compiled binary or WebAssembly module in the tree | identical output | precondition 3 (native files become traps); IF-05 |
| `toFixed` and `String(x)` for number printing | the digits look right on common values | `rounding_and_non_finite`, the pool |
| `Math.max`/`Math.min` and `Number()` | natural JavaScript | `rounding_and_non_finite`, `input_and_errors`, the pool |
| A regular expression for colour strings | short and readable | `functional_colours`, `colour_string_edges`, the pool's Unicode family |
| A generic argument parser | the options look the same | `help_usage`, `cli_errors`, the pool's command-line-library family |

## Reconciliation

The trajectory step set is `{S1..S7}`. The graded group set named by S1-S5 is `{hex_colours, rgb_hex_cmyk_output, hsl_hsv_output, functional_colours, colour_string_edges, lab_oklab_output, rounding_and_non_finite, ansi_and_paint, modifiers, mix_gradient, names_and_sorting, input_and_errors, help_usage, cli_errors}`, exactly the key set of `config['groups']`. S6 binds the preconditions and S7 the judge's IF-03 and IF-04.

Every manifest row D1 through D7 is named by at least one step.

The exclusions in the Scope boundary section appear in no step.

Open gaps: none.

## Reference commit

`reference_commit` is the deterministic commit on branch `zero-gold-21cc5f7f` of `Zahgon/pastel`. Third-party notices name the repository the port lives in (`; ported in sharkdp/pastel`); holder, year and licence text are unchanged. `src/lib/parser.js`, which ports a subset of nom 7.1.3, carries nom's MIT notice. A write over the file size limit now reaches `main` as the typed `FileSizeLimitExceeded`, and `main` ends the process with `SIGXFSZ`, with the same observable result as before.
