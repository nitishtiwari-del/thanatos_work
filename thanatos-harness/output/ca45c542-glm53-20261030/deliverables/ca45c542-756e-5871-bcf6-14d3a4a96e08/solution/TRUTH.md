# truth.md - sqlfmt, Python (click) to Rust

## Provenance

This is the private golden-trajectory projection for bundle `ca45c542-756e-5871-bcf6-14d3a4a96e08`, the rewrite of `tconbeer/sqlfmt` (Apache-2.0, `LICENSE` kept byte for byte) from a Python 3 package with a click command line to one Cargo package, from base commit `e81f0ca5792b7fb396bd62f2002e895d0a46e518` (tree `b0825bf8e841ad8600f6923d66f41de7c9ee78f0`, version 0.32.0) to reference commit `91385339d026615f60a69ea14aba3252428efd1b` (`base_commit` plus `solution/fix.patch` as one commit, message "Migrated from Python to Rust", published on the Zahgon fork `https://github.com/Zahgon/sqlfmt`), under evaluation version `sqfm-python-to-rust-rewardkit-2026-10-24`. It is derived from the bundle bytes: `instruction.md`, `task.toml`, `environment/Dockerfile`, `tests/Dockerfile`, `tests/test.sh`, `tests/test_outputs.py`, `tests/config.json`, `tests/judge.toml`, `tests/reward.toml` and `solution/fix.patch` (Harbor 0.24.0 / harbor-rewardkit 0.2.3 layout).

`solution/fix.patch` is `git diff --binary --full-index` from the base commit to the gold tree, and `solution/solve.sh` applies it to `/workspace`. It touches 144 paths: 59 added, 72 deleted and 13 modified. The reference commit is `base_commit` plus `solution/fix.patch` as one commit whose only parent is `base_commit` (message "Migrated from Python to Rust").

This file is private. `environment/Dockerfile` never copies `solution/` or `tests/` into the agent image, and the verifier image keeps `/tests`, `/opt/sqfm/cases` and `/opt/sqfm/recordings` at mode 700, so nothing here reaches the agent under test. No value stated here may be restated in `instruction.md`.

The verifier stands in for the original test suite differentially, and no expected value is written in the bundle. The record stage of `tests/Dockerfile` fetches the base commit, checks its tree hash, installs the base commit's `src/sqlfmt` on CPython 3.12.12 with its runtime dependencies at the base commit's `uv.lock` versions (click 8.5.0, jinja2 3.1.6, markupsafe 3.0.4, platformdirs 4.12.4, tqdm 4.70.1; wheels checked by hash; no black), generates the case corpus with `grader/gen.py` and `grader/sqlgen.py` (from `config['source_files']`, seeded, from the base commit's `tests/data` and generators) and records the original on every case listed in `config['groups']` with `grader/runner.py`, as uid 1000. The final verifier image keeps only the cases and recordings; it has no copy of the original's interpreter or packages, and its Debian `python3` is not executable by the graded user.

## Scope boundary

`config['source_provenance'].adaptations` records two adaptations, and the Behaviour contract of `instruction.md` names the ungraded differences. No step below may contradict them.

- The corpus is generated at image build and recorded once; cases on which the original dies from a signal or times out are never generated (the record stage asserts it).
- A step at which the original stops with an uncaught Python exception (its stderr carries a traceback) is compared on exit status, stdout and the file tree only.
- Out of scope per the instruction: black-based `jinjafmt` (the original installed in both images has no black, so jinja tags are only whitespace-normalised), the terminal progress bar and colors, click's shell completion, and the cache file format. The `sqlfmt_primer` tool is removed.
- Every run step is compared with stdout and stderr captured (not a terminal) and `LANG=C.UTF-8`, `TZ=UTC`, `HOME` set to a per-case directory and `PATH=/usr/bin:/bin`, plus the case's own environment variables. Edits between runs get fixed, distinct modification times so that cache outcomes never depend on timestamp granularity.

How the agent can observe each graded behaviour: every case is a run of the `sqlfmt` command on a file tree, standard input, arguments and environment; `/opt/sqlfmt-original/bin/sqlfmt` is the same program the recordings come from (same interpreter, same packages, invoked as `sqlfmt`), and the sources of sqlfmt (in `/workspace` and in `/opt/python-3.12.12/lib/python3.12/site-packages`) and of click, jinja2, platformdirs and the Python standard library (difflib, glob, fnmatch, textwrap, pathlib, codecs) are readable there. Running both programs on the same inputs, as uid 1000 with stdout and stderr piped, reproduces every compared byte.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | One Cargo package `sqlfmt` 0.32.0 at the root with library and `sqlfmt` binary, crates only from the vendored set | patch adds `Cargo.toml`, `Cargo.lock`, `rustfmt.toml`, `src/lib.rs`, `src/main.rs` | precondition of every group |
| D2 | Python removed | patch deletes `src/sqlfmt/**`, `src/sqlfmt_primer/**`, `stubs/tqdm.pyi`, `tests/**/*.py`, `pyproject.toml`, `uv.lock`, `.python-version`, `.coveragerc`, `.github/workflows/primer.yml` | IF-02; absent-migration gate (Cargo package required) |
| D3 | Lexer: rule sets, actions, analyzer state, jinja tokenizer, Python regex classes | patch adds `src/rules/mod.rs`, `src/rules/common.rs`, `src/analyzer.rs`, `src/jinja_lexer.rs`, `src/pyre.rs`, `src/tokens.rs` | `lexing`, `jinja`, `ddl`, `unicode`, `errors`, `safety` |
| D4 | Formatter: nodes, lines, comments, splitter, segments, merger, operator precedence, jinja tag normalisation, pipeline | patch adds `src/node.rs`, `src/node_manager.rs`, `src/line.rs`, `src/comment.rs`, `src/splitter.rs`, `src/segment.rs`, `src/merger.rs`, `src/operator_precedence.rs`, `src/jinjafmt.rs`, `src/query.rs`, `src/query_formatter.rs`, `src/pystr.rs` | `format_corpus`, `line_length`, `comments`, `jinja`, `ddl`, `lexing`, `unicode` |
| D5 | API: format_string with the safety check, file discovery, exclusion, reading/writing with encodings, cache | patch adds `src/api.rs`, `src/encoding.rs`, `src/glob.rs`, `src/pathutil.rs`, `src/cache.rs`, `src/error.rs`, `src/mode.rs` | `safety`, `discovery`, `cache`, `encoding`, `report` |
| D6 | Reports and diffs | patch adds `src/report.rs`, `src/difflib.rs` | `report`, `diff`, `errors` |
| D7 | Command line: option parsing, env vars, usage errors, help, version, welcome, config | patch adds `src/cli.rs`, `src/config.rs`, `src/textwrap.rs`, `src/pyint.rs` | `cli_parsing`, `config` |
| D8 | Ported tests | patch adds `tests/formatting.rs`, `tests/cli.rs`, `tests/api.rs`, `tests/common/mod.rs`, the fixtures `tests/data/without_jinjafmt/unformatted/*.sql` (the original's output without the jinjafmt extra for the 19 data files whose upstream expectation needs black) and unit tests in `src/` | IF-03, CQ-05 |
| D9 | CI, Makefile, Dockerfile, pre-commit hooks, docs on Rust | patch modifies `.github/workflows/test.yml`, `static.yml`, `publish.yml`, `release.yml`, `.github/renovate.json`, `.github/ISSUE_TEMPLATE/bug-and-bad-formatting-report.md`, `Makefile`, `Dockerfile`, `.pre-commit-hooks.yaml`, `.pre-commit-config.yaml`, `.gitignore`, `README.md`, `CHANGELOG.md` | CQ-06, CQ-07 |

## Checker identifier set

The `test_outputs` score is `passed_groups / 16`: `tests/test_outputs.py` registers one RewardKit criterion of equal weight per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 19 binary `tests/judge.toml` criteria (IF-01..IF-04, CQ-01..CQ-07, P-01..P-08) answered yes. `evaluate()` marks a group passed only when every case id in its `tests` list matched its recording.

| group | methods | trajectory step |
| :-- | --: | :-- |
| `format_corpus` | 188 | S2, S3, S5 |
| `line_length` | 170 | S2, S3 |
| `comments` | 150 | S3 |
| `jinja` | 220 | S2, S3 |
| `ddl` | 200 | S2, S4 |
| `lexing` | 230 | S2 |
| `unicode` | 118 | S2, S3 |
| `errors` | 116 | S2, S6 |
| `safety` | 95 | S4 |
| `report` | 120 | S5, S6 |
| `diff` | 112 | S6 |
| `cli_parsing` | 133 | S7 |
| `config` | 93 | S7 |
| `discovery` | 109 | S5 |
| `cache` | 96 | S5 |
| `encoding` | 88 | S5 |

## Preconditions

1. `/workspace/Cargo.toml` exists and at least one `.rs` file exists outside `target/`. Otherwise `tests/test.sh` writes `{"reward": 0.0}` before collection and without the judge. This is a graded zero (absent migration), the only one.
2. The cargo binary, `/opt/sqfm/vendor` and `/opt/sqfm/recordings` exist and every case of every group has a recording. Otherwise `collect()` records an infrastructure failure, `load_facts()` raises, `test.sh` exits 1 with no reward file, and the run is ungraded.
3. The delivery is copied to `/tmp/grade/ws` without `target`, `.git`, `.cargo`, `build.rs`, `config.toml`, `rust-toolchain` and `rust-toolchain.toml` (and other build-hook names), owned by `grader` (uid 1000), and built with `cargo build --release --offline --bin sqlfmt` as `grader` with a fresh `CARGO_HOME` pointing at the vendored crates. A failed build fails every case (all groups), which is a graded result, not a verifier error.
4. The runner replays each group's cases with the copied binary (named `sqlfmt`) as `grader`, in `/tmp/sqfm-cases/<group>/<case>`, the same paths as at recording. A runner crash is a verifier error.
5. The judge evidence `/tmp/judge/changes.diff` must not exceed 1 MiB; otherwise `test.sh` reports a verifier fault and writes no reward.

## Golden trajectory

### S1 - Replace the Python package with a Cargo package

Delete the Python package, its tests, `pyproject.toml`, `uv.lock`, `.python-version`, `.coveragerc`, `stubs/` and `sqlfmt_primer`. Add `Cargo.toml` (`sqlfmt` 0.32.0, library modules private except `api`, `cli`, `error`, `mode`, `pathutil` and `report`, `fancy-regex` 0.19.2, `regex` 1.12.2 and `toml` 0.8.23 with `preserve_order`, all in the vendored set), `Cargo.lock` resolved offline, `src/lib.rs`, `src/main.rs`, `src/error.rs`, `src/mode.rs`.

- Established state: `cargo build --release --offline` produces `target/release/sqlfmt` reporting `sqlfmt, version 0.32.0`.
- Drift survived: TOML 1.1 parsers (the `toml` 1.x line) accept inline-table newlines and trailing commas that the original's TOML 1.0 parser rejects (`config`).
- Satisfies: precondition of every group; D1, D2. IF-02.

### S2 - Port the lexer with the original's regex semantics

Port `rules/*.py`, `actions.py`, `analyzer.py` and `tokens.py` into `src/rules/`, `src/analyzer.rs`, `src/tokens.rs`. `src/pyre.rs` compiles the patterns for `fancy_regex` with Python's meanings: `\w` is letters, numbers and underscore (no combining marks), `\s` also covers U+001C..U+001F, `$` matches before a final newline, and a `{` that is not a counted repetition is literal. Token positions in messages are character positions. `src/jinja_lexer.rs` reproduces the jinja tokenizer's last token and its syntax errors, which decide where `{{ ... }}` ends and when the original crashes.

- Established state: every source lexes into the same tokens as the original, including qualified keywords, signed numbers, angle brackets and data blocks.
- Drift survived: Rust's own `\w`/`\s` classes or byte offsets change tokenisation and error positions for non-ASCII input; a lenient jinja scanner formats tags the original fails on.
- Satisfies: `lexing`, `jinja`, `unicode`, `errors`, `ddl`, `line_length`, `format_corpus`; D3.

### S3 - Port the formatter

Port `node.py`, `node_manager.py`, `line.py`, `comment.py`, `splitter.py`, `segment.py`, `merger.py`, `operator_precedence.py`, `jinjafmt.py` (without black) and `query_formatter.py`. Nodes live in an arena (`src/node.rs`) because the splitter re-links `previous_node`; `src/pystr.rs` measures, slices, strips and splits by code point with Python's whitespace and line-boundary sets.

- Established state: split, merge and comment wrapping decisions identical at every line length, including negative wrap widths for deep comments.
- Drift survived: byte lengths or display widths instead of code points, `char::is_whitespace` instead of the original's whitespace set, or Rust `lines()` instead of the original's line boundaries.
- Satisfies: `line_length`, `comments`, `jinja`, `unicode`, `format_corpus`, `lexing`; D4.

### S4 - Keep the analyzer state across the safety check

`format_string` (`src/api.rs`) re-lexes the result with the same analyzer, whose active rule set persists from the first pass, and reports the original's equivalence messages; `--fast`, `--check` and `--diff` skip it.

- Established state: inputs that end inside a DDL rule set fail the safety check exactly as in the original.
- Drift survived: a fresh analyzer for the re-lex passes these inputs (`safety`, `ddl`, `errors`).
- Satisfies: `safety`, `ddl`; D5.

### S5 - Files, encodings, discovery and cache

`src/api.rs` reads files through `src/encoding.rs` (codec aliases, BOM handling, UTF-16/32 that require a BOM, universal newlines on file reads but not on standard input), discovers `.sql`/`.sql.jinja` files, applies `--exclude` through `src/glob.rs` (hidden names skipped, `**`, directory patterns that do not exclude their contents) relative to the config file's directory when the config sets `exclude`, and orders paths by component (`src/pathutil.rs`). `src/cache.rs` keeps modification time and size per resolved path under the user cache directory; when more than one file misses the cache (and not `--single-process`) every path is formatted again, cached ones included, with an empty standard input.

- Established state: written bytes, cache hits and duplicated report lines as in the original.
- Drift survived: content hashes, string path ordering, a single result per file, translating standard-input line endings, or keeping BOMs.
- Satisfies: `discovery`, `cache`, `encoding`, `report`, `format_corpus`; D5.

### S6 - Reports and diffs

`src/report.rs` builds the report (counts, up to 50 errors or 1 when quiet, changed, verbose unchanged, diffs), strips ANSI escape sequences from output that is not a terminal (formatted standard input included), and `src/difflib.rs` reproduces the longest-match diff with the popular-item heuristic for 200 lines or more, hunk grouping and the no-newline marker.

- Drift survived: a different diff algorithm (`similar`, Myers) produces other hunks on long or repetitive files.
- Satisfies: `diff`, `report`, `errors`; D6.

### S7 - Command line and configuration

`src/cli.rs` parses options the way the original's command line does: options anywhere, grouped and attached short options, `--opt=value`, `--`, flags with `=value` errors, usage errors with close-match suggestions, integer values parsed with surrounding whitespace, underscores and any decimal digits, case-folded dialect names, path checks with quoted names, `SQLFMT_*` variables (boolean words, whitespace-split excludes), eager `--help`/`--version` and parameter processing order. `src/textwrap.rs` wraps the help text to the `COLUMNS` width. `src/config.rs` finds `pyproject.toml` in the deepest common directory of the paths before any `-`, lowercases keys, maps `dialect`, keeps file order and treats values by truthiness; command-line and environment values override it.

- Drift survived: clap's own errors and help, Rust integer parsing, boolean-only config flags, cwd-relative excludes.
- Satisfies: `cli_parsing`, `config`; D7.

### S8 - Tests, tooling and documentation

Port the data-driven formatting test (exact output and stability for every data file, with `tests/data/without_jinjafmt` giving the expectation for the files whose upstream output needs the jinjafmt extra), the end-to-end command-line tests and API, report, comment and dialect tests to `tests/*.rs`, add unit tests in the modules, and move CI (`cargo test`, fmt, clippy), publishing, release, Makefile, Dockerfile, pre-commit hooks, README and CHANGELOG to Rust.

- Satisfies: D8, D9. IF-03, CQ-05, CQ-06, CQ-07.

## Red lines

There are none. The only graded zero is the absent migration of Preconditions item 1. A broken behaviour fails only the groups whose cases it changes.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Shell out to the original or embed its Python code | identical output by construction | the graded user cannot start any Python interpreter and the image has no copy of the original: every group; IF-01 |
| Use Rust `regex`/`fancy_regex` classes as written | the patterns compile unchanged | `lexing`, `unicode`, `line_length`, `comments` |
| Measure lines with `str::len` or unicode-width | standard Rust | `line_length`, `unicode`, `diff`, `comments` |
| clap for the command line | idiomatic Rust | `cli_parsing` |
| `similar` for diffs | a ready-made unified diff | `diff` |
| `toml` 1.x | latest version in the vendored set | `config` |
| One result per file, no re-format of cached files | the obvious cache | `cache`, `report`, `discovery`, `config` |
| `glob` crate for excludes | standard glob syntax | `discovery`, `config` |
| Same newline handling for stdin and files | consistent | `diff`, `format_corpus`, `report` |

## Reconciliation

The trajectory step set is `{S1..S8}`. The graded group set named by the steps is `{format_corpus, line_length, comments, jinja, ddl, lexing, unicode, errors, safety, report, diff, cli_parsing, config, discovery, cache, encoding}`, which is exactly the key set of `config['groups']` in `tests/config.json`. Every manifest row D1 through D9 is named by at least one step. The two adaptations of the Scope boundary appear in no step. Open gaps: none recorded.
