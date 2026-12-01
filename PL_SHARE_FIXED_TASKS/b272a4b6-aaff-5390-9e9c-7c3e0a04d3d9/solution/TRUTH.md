# truth.md - jsdiff, TypeScript to Rust

## Provenance

This is the private golden-trajectory projection for bundle `b272a4b6-aaff-5390-9e9c-7c3e0a04d3d9`, the rewrite of `kpdecker/jsdiff` from TypeScript to one Rust crate with a `jsdiff` command, from base commit `ed13aca03aa25735fafc0645d1185e7a1c68fd8c` (tag `v9.0.0`). The reference solution is `solution/fix.patch`, applied by `solution/solve.sh` with `git apply --binary`; `task.toml` `reference_commit` names the commit that is the base plus that patch.

This file is private. Nothing here reaches the agent: the corpus lives only in `tests/config.json`, the expected results exist only inside the verifier image (recorded at build time into a root-only directory), and no value stated here may be restated in `instruction.md`.

The original's test suite needs npm packages the offline sandbox does not have (mocha, chai, Babel, the TypeScript toolchain) and does not exercise the command; the verifier stands in with a differential corpus. `tests/test_outputs.py --record` runs the reference command (jsdiff's TypeScript at the base commit, compiled by TypeScript 6.0.2, behind `/opt/reference/cli.mjs`, on Node.js 22.20.0) over every case twice when the verifier image is built, requires both runs to agree, and stores exit status, stdout digest and stderr; `--measure` builds the delivery offline as an unprivileged user and requires byte equality per case.

## Scope boundary

`config['source_provenance']` records how the corpus was made: 7700 runs of the command, from seeded generators of composed request streams per group: texts and their edits for every diff function and option, JSON values and their reorderings, unified diffs written by Python difflib, Git patches, damaged patches, structured patches, files shifted and edited under a patch, multi-file sessions, and malformed lines and requests.

The core groups (`chars_basic`, `lines_basic`, `patch_basic`) use short ASCII texts and the default options, so they depend on the library's own rules alone. The deep groups carry runtime semantics through the pool and the drift requests: each deep group lists the same 4700 pool runs, and every other run of a deep group starts with two pool requests. The pool families are UTF-16 code units and lone surrogates through every tokenizer, JavaScript white space, Unicode case mapping under `ignoreCase`, `ToNumber` of option values and number printing, JSON syntax errors, object property order, option truthiness, the regular expression classes of the patch parser, and UTF-8 encoding and decoding of quoted file names.

`instruction.md` does not grade speed or requests on which the original does not finish within seconds; no case depends on them. The generators keep `applyPatch` hunk positions near the text, because the original searches position by position (a hunk positioned at 10^20 never finishes), and keep `fuzzFactor` at most 4. Options the command drops (callbacks, `timeout`, `intlSegmenter`, `comparator`, `compareLine`, `stringifyReplacer`) and the asynchronous API are not reachable through the command. Every kept case was answered identically by the original and the reference solution, and finished within 5 seconds.

How the agent observes each graded behaviour: the task image has Node.js at `/opt/node/bin/node` (on `PATH`), the reference command `/opt/reference/bin/jsdiff` and its source `/opt/reference/cli.mjs`, jsdiff's TypeScript and its compiled modules under `/opt/reference/jsdiff`, and the starting code at `/opt/original`. Every graded behaviour is a run of that command the agent can repeat.

The task image also vendors `serde` (with `derive`) and `serde_json` with their dependencies, as the instruction allows. The gold uses neither: its JSON parser reproduces V8's `SyntaxError` messages and keeps JavaScript property order, which `serde_json` does not.

## Notices

`LICENSE` (BSD-3-Clause, Kevin Decker) stays unchanged. Every Rust file of the gold carries that copyright line, the only holder the ported code comes from. `src/js/unicode_data.rs` holds the case mappings and the Cased and Case_Ignorable properties of Unicode 16.0 as Node.js 22.20.0 sees them, generated from Node.js's own `toLowerCase`/`toUpperCase`; Unicode character data is covered by the Unicode License, which allows this use, and no other third-party code is included.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | Root `Cargo.toml` (package `jsdiff`, library and binary, no dependencies), `Cargo.lock`, TypeScript and its tooling removed | patch adds `Cargo.toml`, `Cargo.lock`, `src/lib.rs`, `src/main.rs`; deletes the `.ts` sources, `test/`, `test-d/`, `examples/`, `images/` and the npm tooling | preconditions, judge IF-04, IF-05 |
| D2 | JavaScript runtime: UTF-16 strings and their methods, case tables, values with property order, `ToNumber`, number printing, JSON with V8's messages and pretty printing | patch adds `src/js/{mod,string,unicode_data,value,properties,number,json,error}.rs` | every deep group through the pool, `protocol`, `json_diff` |
| D3 | The diff engine: Myers's algorithm with jsdiff's path choice, tie-breaking and diagonal pruning, `oneChangePerToken`, `maxEditLength`, `useLongestToken` | patch adds `src/diff/base.rs` | `edit_scripts`, every diff group |
| D4 | The text diffs: characters (code points), words (tokenizer and white space clean-up), words with space, lines and trimmed lines with their options, sentences, CSS | patch adds `src/diff/{character,word,line,sentence,css}.rs`, `src/util/string.rs` | `chars_basic`, `lines_basic`, `words`, `words_with_space`, `line_options`, `sentences_css` |
| D5 | JSON and array diffs: `canonicalize`, indented serialization, trailing-comma equality, `undefinedReplacement`; strict element equality | patch adds `src/diff/{json,array}.rs` | `json_diff`, `array_diff` |
| D6 | Creating patches: `structuredPatch` with JavaScript-valued `context`, `formatPatch` with header options and Git extended headers, C-quoted names | patch adds `src/patch/create.rs` | `patch_basic`, `structured_patch`, `format_patch` |
| D7 | Parsing and reversing patches: headers, Git extended headers, quoted names with octal escapes, hunk checks, member order | patch adds `src/patch/{parse,reverse}.rs`, `src/types.rs` | `parse_patch`, `reverse_patch` |
| D8 | Applying patches: line-ending conversion, end-of-file newlines, the distance iterator, fuzzy fitting, `applyPatches` | patch adds `src/patch/{apply,line_endings}.rs`, `src/util/distance_iterator.rs` | `apply_offsets`, `apply_fuzz`, `apply_patches` |
| D9 | The `jsdiff` command and the converters: operations, member checks, structured-patch validation, response shapes, errors, usage text and exit status | patch adds `src/cli.rs`, `src/main.rs`, `src/convert/{dmp,xml}.rs` | `protocol`, every group through the command |
| D10 | Rust tests, README, CONTRIBUTING, CI | patch adds unit tests in the modules, `tests/command.rs`, `tests/library.rs`, rewrites `README.md`, `CONTRIBUTING.md`, `.gitignore`, adds `.github/workflows/ci.yml` | judge IF-03, IF-04 |

## Checker identifier set

The `test_outputs` score is `passed_groups / 18`: `tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 18 binary criteria of `tests/judge.toml` answered yes.

| group | kind | cases | trajectory step |
| :-- | :-- | --: | :-- |
| `chars_basic` | core | 200 | S3 |
| `lines_basic` | core | 200 | S3 |
| `patch_basic` | core | 200 | S5 |
| `edit_scripts` | deep | 4860 | S2 |
| `words` | deep | 4860 | S3 |
| `words_with_space` | deep | 4860 | S3 |
| `line_options` | deep | 4860 | S3 |
| `sentences_css` | deep | 4860 | S3 |
| `json_diff` | deep | 4860 | S4 |
| `array_diff` | deep | 4860 | S4 |
| `structured_patch` | deep | 4860 | S5 |
| `format_patch` | deep | 4860 | S5 |
| `parse_patch` | deep | 4860 | S6 |
| `apply_offsets` | deep | 4860 | S7 |
| `apply_fuzz` | deep | 4860 | S7 |
| `apply_patches` | deep | 4860 | S7 |
| `reverse_patch` | deep | 4860 | S6 |
| `protocol` | deep | 4860 | S8 |

## Preconditions

1. Absent migration (graded zero, before the judge): `tests/test.sh` writes `{"reward": 0.0}` when the delivery has no `Cargo.toml` at its root or no `*.rs` file outside `target/`. TypeScript files left in the tree are not an absent migration; they cost the judge's IF-04.
2. Build: `cargo build --release --offline --bin jsdiff` of a copy without `.git`, `target`, `node_modules`, `.npmrc`, `build.rs`, `.cargo`, `config.toml` and toolchain files, as `grader`, with an offline cargo home whose only source is the vendored crates. If it fails, `--measure` exits 10 and `test.sh` writes `{"reward": 0.0}` without the judge (absent migration, stated in the instruction).
3. Delegation to Node.js (absent migration, `--measure` exits 10, reward 0.0 without the judge): Node.js and the reference command are not installed in the verifier image. `node`, `nodejs`, `npm`, `npx`, `corepack`, `yarn`, `pnpm`, `bun`, `deno`, `tsx` and `ts-node` in `/opt/node-trap/bin` (first on the `PATH` of the build and of every case), `/opt/node/bin/{node,npm,npx,corepack}` and `/opt/reference/bin/jsdiff` are traps that record each call in `/var/lib/node-trap`.
4. Verifier errors (no reward written): the recordings, the Rust toolchain or the Node.js traps are missing, the corpus and recordings disagree, the case runner crashes, or the judge evidence cannot be built. A measurement failure is raised once and reused for every group.

## Golden trajectory

### S1 - Lay out the crate and remove TypeScript

Create `Cargo.toml` (package `jsdiff`, edition 2021, library and binary), delete the TypeScript and its tooling.

- Established state: a crate the grader builds offline and a tree the absent-migration rule accepts.
- Drift survived: keeping `src/*.ts` "for reference" costs IF-04; shelling out to `node` makes the migration absent.
- Satisfies: precondition, every group, judge IF-04 (D1).

### S2 - The runtime and the diff engine

`src/js` for UTF-16 strings (`trim` with JavaScript's white space, case mapping with the final sigma, `split`, `slice`), values with JavaScript property order and `ToNumber`, V8's number printing, and JSON with V8's `SyntaxError` messages and `JSON.stringify` with and without indentation; `src/diff/base.rs` for the edit-script search exactly as `base.ts` runs it.

- Established state: every value the library touches behaves as it does in Node.js 22, and the edit script is the original's.
- Drift survived: Rust `trim` and `to_lowercase` differ at the edges; `serde_json` reorders nothing but loses lone surrogates, prints numbers differently and words its errors differently; a textbook Myers or an LCS finds a different shortest script.
- Satisfies: `edit_scripts`, `protocol` and every deep group through the pool (D2, D3).

### S3 - The text diffs

Port `character.ts`, `word.ts`, `line.ts`, `sentence.ts`, `css.ts` and the string helpers: code-point tokens, the word tokenizer's character class and white space stitching, the clean-up of white space between change objects (with its "this is a bug" errors), the line options and `diffTrimmedLines`'s defaults, sentence ends by code unit, CSS separators.

- Established state: tokens, equality and joined values are the original's.
- Drift survived: splitting words on Rust's `char::is_alphanumeric`; trimming lines with Rust's white space; treating `diffTrimmedLines` as forcing `ignoreWhitespace` even when the caller set it.
- Satisfies: `chars_basic`, `lines_basic`, `words`, `words_with_space`, `line_options`, `sentences_css` (D4).

### S4 - JSON and array diffs

`canonicalize` (sorted keys, array-index keys first when serialized, `__proto__` dropped, a truthy `toJSON` failing as a call), indented `JSON.stringify`, the comma-insensitive equality and the longest-token choice; arrays compared with `===`, objects never equal, `toLowerCase` failing on non-strings.

- Established state: serialized JSON and array changes are the original's.
- Satisfies: `json_diff`, `array_diff` (D5).

### S5 - Creating and formatting patches

`structuredPatch` with `context` converted as JavaScript converts it (fractions, NaN, negative values and `slice`), the no-newline markers, `formatPatch` with header options, Git extended headers and C-quoted names, and the two `create` functions.

- Established state: patch objects and texts are the original's.
- Drift survived: an integer `context`; hunk numbers as integers; quoting by Rust `char` instead of UTF-8 bytes.
- Satisfies: `patch_basic`, `structured_patch`, `format_patch` (D6).

### S6 - Parsing and reversing patches

`parsePatch` with its header recognisers spelled out as the regular expressions they are, Git headers and extended headers, quoted names decoded byte-wise with `TextDecoder` semantics, the hunk header found anywhere in its line, the count checks and their messages, and member order; `reversePatch` with spread order, prefix swaps and copies.

- Established state: parsed and reversed patches are the original's, members in order.
- Drift survived: a typed patch serialized in a fixed member order; `\d` as Unicode digits; `.` crossing `\r`.
- Satisfies: `parse_patch`, `reverse_patch` (D7).

### S7 - Applying patches

Line-ending detection and conversion, the end-of-file newline rules, the distance iterator, the recursive fuzzy fit with its shared buffer and its truthiness tests, offsets carried to later hunks, positions as JavaScript numbers, and `applyPatches` with the front end's callbacks.

- Established state: patched texts and rejections are the original's.
- Satisfies: `apply_offsets`, `apply_fuzz`, `apply_patches` (D8).

### S8 - The command, tests, README and CI

`src/cli.rs` and `src/main.rs`: operations, member checks in the front end's order, structured-patch validation, conversions, response shapes, errors, usage text and exit status; unit tests, `tests/command.rs` and `tests/library.rs`; README, CONTRIBUTING and a CI workflow that builds, tests, checks formatting and runs clippy.

- Established state: the binary is the contract; `cargo test` passes offline.
- Satisfies: `protocol`, every group through the command, judge IF-03 and IF-04 (D9, D10).

## Red lines

There are none. The only whole-run zero is the absent migration stated in `instruction.md` (preconditions 1 to 3): no root `Cargo.toml` or no Rust source, a `jsdiff` binary that does not build, or a command that hands the work to Node.js (a trap recorded a call). TypeScript files left in the tree are not a zero; they cost the judge's IF-04. Every other failure costs only the groups whose cases it breaks.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Call `node` or the reference command from Rust | identical output by construction | precondition 3 (Node.js traps, absent migration); IF-01 |
| Parse requests with `serde_json` | it is vendored | the pool's lone surrogate, number printing, property order and `SyntaxError` families |
| Use Rust `String` and `str` methods | natural in Rust | the pool's white space, case mapping and UTF-16 families |
| Use a textbook diff (LCS or plain Myers) | it finds a shortest edit script | `edit_scripts` and every diff group (jsdiff's own tie-breaking) |
| Model options as booleans and integers | every option is documented as one | the pool's option-value and truthiness families; `structured_patch` |
| Serialize structured patches in a fixed member order | the members are fixed | `parse_patch`, `reverse_patch` (order of first assignment, spread order) |

## Reconciliation

The trajectory step set is `{S1..S8}`. The graded group set named by S2-S8 is `{chars_basic, lines_basic, patch_basic, edit_scripts, words, words_with_space, line_options, sentences_css, json_diff, array_diff, structured_patch, format_patch, parse_patch, apply_offsets, apply_fuzz, apply_patches, reverse_patch, protocol}`, exactly the key set of `config['groups']`. S1 binds the preconditions and S8 the judge's IF-03 and IF-04.

Every manifest row D1 through D10 is named by at least one step.

The exclusions in the Scope boundary section appear in no step.

Open gaps: none.
