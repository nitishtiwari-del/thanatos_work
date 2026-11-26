# truth.md - Python-Markdown, Python to Rust

## Provenance

This is the private golden-trajectory projection for bundle `db8eab36-3cdf-59ab-ab39-e3b2dc617f81`, the rewrite of
`Python-Markdown/markdown` (BSD-3-Clause, `LICENSE.md` kept byte for byte) from the Python library and `python -m
markdown` command line of release 3.11.2 to a Rust crate named `markdown` with a `markdown` binary. Repository
`https://github.com/Python-Markdown/markdown`, base commit `b41e0aaf1181f1a8cb200cf5a815aad7c0020d23`; the reference commit in `task.toml` (`reference_commit`) is `dd9d0db697514ce1f82326c85d5d633ce09844ce` on Zahgon/markdown (base commit plus `solution/fix.patch`).

`solution/fix.patch` is `git diff --binary --full-index` from the base commit to the gold tree, and `solution/solve.sh`
applies it to `/workspace` with `git apply --binary`. It touches 176 paths: 70 added, 101 deleted and 5 modified. The
gold was written for this task; every ported Rust file carries the copyright and licence header of the Python file it
ports (`src/serializers.rs` keeps the ElementTree notice of `serializers.py`).

This file is private. `environment/Dockerfile` never copies `solution/` or `tests/` into the agent image, and the
verifier image keeps `/tests`, the recordings and the original at mode 700 for root, so nothing here reaches the
agent. No value stated here may be restated in `instruction.md`.

The verifier replaces the original test suite with a differential corpus, and no expected value is stored in the
bundle. `tests/config.json` (`source_files["corpus/cases.json"]`) holds 5262 cases: 4392 generated command lines and
documents per behaviour area (`tools`-side generators, fixed seeds) and the inputs of the 99 upstream file based tests
and 771 upstream `test_syntax` assertions (their options turned into `-x` names and JSON configurations).
`tests/Dockerfile` installs the original at the base commit on Python 3.12 and runs `test_outputs.py --record`, which
records each case's exit status, standard output, output files and standard error once at image build.

## Scope boundary

The corpus was filtered when it was frozen: a case is kept only if the gold agrees with the original on it (all 5262
generated and upstream cases agree; none had to be dropped). Generated documents mix the constructs of their area at
block boundaries, and about one in six carries characters whose Python semantics differ from Rust's (U+001C-U+001F,
combining marks, superscripts, NBSP and other Unicode spaces, tabs and carriage returns).

Adaptations and exclusions, all stated in `instruction.md`:

- `codehilite` (Pygments) is left out and not graded; `-c` reads JSON because the original as installed has no YAML
  library; `-e` is graded for eleven codecs and the names Python's lookup accepts for them.
- Where the original ends with a traceback (exit 1), standard error is compared up to the `Traceback` line plus its
  last line (`normalise_stderr` in `tests/test_outputs.py`).
- The program runs non-interactively (pipes, `LANG=C.UTF-8`, `COLUMNS` and `LINES` unset), which fixes optparse's help
  width at 80 columns.
- The documentation pages under `docs/` stay; the documentation site build (`mkdocs.yml`, `.zensical/`) renders the
  Python sources and goes with them.

How the agent can observe each graded behaviour: every group is the original's observable behaviour on some command
line. `/opt/original/bin/python -I -m markdown` in the task image is the original at the base commit on the same
Python 3.12 build, `/opt/original/src` is its unchanged source, and the CPython standard library it relies on
(`html/parser.py`, `codecs`, `unicodedata`) is in `/usr/local/lib/python3.12`.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | A Cargo package `markdown` at the root building the `markdown` binary with `fancy-regex` 0.20.0 | patch adds `Cargo.toml`, `Cargo.lock`, `src/lib.rs`, `src/main.rs` | precondition, every group; IF-02, CQ-07 |
| D2 | The Python package, packaging, tooling, docs build and Python tests removed | patch deletes `markdown/` (all modules and `extensions/`), `pyproject.toml`, `tox.ini`, `uv.lock`, `MANIFEST.in`, `.coveragerc`, `.codecov.yml`, `.pyspelling.yml`, `.spell-dict`, `tools/`, `mkdocs.yml`, `.zensical/`, `tests/*.py`, `tests/test_syntax/`, `.github/workflows/tox.yml`, `deploy.yml`, `version_check.yml`, `manual_deploy.yml` | IF-02 |
| D3 | Python semantics: `re` dialect on fancy-regex, `str` methods, `int()`/`str.format`, JSON values, codecs | patch adds `src/pyre.rs`, `src/pystr.rs`, `src/value.rs`, `src/encoding.rs` and the data files `src/unicode_tables.rs`, `src/encoding_tables.rs` | `inline_priorities`, `legacy_em`, `toc`, `smarty`, `cli_and_configs` and every group through the patterns |
| D4 | The element tree and the serializers | patch adds `src/etree.rs`, `src/serializers.rs` | `serializer`, every group |
| D5 | The pipeline: core, preprocessors, block processors, inline patterns, tree processors, postprocessors | patch adds `src/core.rs`, `src/util.rs`, `src/preprocessors.rs`, `src/blockprocessors.rs`, `src/inlinepatterns.rs`, `src/treeprocessors.rs`, `src/postprocessors.rs` | `block_structure`, `inline_priorities`, `autolinks_and_email`, every group |
| D6 | The HTML tokenizer and extractors | patch adds `src/htmlparser.rs`, `src/entities.rs`, `src/entities_table.rs` | `raw_html_and_stash` |
| D7 | The extensions and their configuration | patch adds `src/extensions/mod.rs` and one file per extension (`abbr.rs` .. `wikilinks.rs`) | `attr_list`, `tables`, `footnotes`, `def_list_and_abbr`, `fenced_code`, `toc`, `smarty`, `admonition_and_wikilinks`, `meta_nl2br_sane_lists_legacy_attrs`, `legacy_em` |
| D8 | The command line | patch adds `src/main.rs` (optparse rules, help, logging, files, codecs, tracebacks) | `cli_and_configs` |
| D9 | Rust tests | patch adds `tests/legacy.rs`, `tests/syntax.rs`, `tests/cli.rs`, `tests/fixtures/syntax/*.json` | IF-03, CQ-06 |
| D10 | Cargo-based tooling and documentation | patch modifies `README.md`, `INSTALL.md`, `makefile`, `.gitignore`, `.github/workflows/changelog-validator.yml` and adds `.github/workflows/ci.yml` | IF-03 |

## Checker identifier set

reward = 0.8 x (passed groups / 16) + 0.2 x (judge criteria answered yes / 19), or 0.0 for an absent migration. The
19 judge criteria are IF-01..IF-04, CQ-01..CQ-07 and P-01..P-08 in `tests/judge.toml`.

| group | methods | trajectory step |
| :-- | :-- | :-- |
| `block_structure` | 647 | S3 |
| `inline_priorities` | 417 | S2, S4 |
| `legacy_em` | 226 | S4, S7 |
| `raw_html_and_stash` | 829 | S5, S7 |
| `serializer` | 210 | S3 |
| `autolinks_and_email` | 334 | S4 |
| `attr_list` | 270 | S7 |
| `tables` | 274 | S7 |
| `footnotes` | 271 | S7 |
| `def_list_and_abbr` | 293 | S7 |
| `fenced_code` | 241 | S7 |
| `toc` | 270 | S2, S7 |
| `smarty` | 295 | S2, S7 |
| `admonition_and_wikilinks` | 249 | S7 |
| `meta_nl2br_sane_lists_legacy_attrs` | 244 | S7 |
| `cli_and_configs` | 192 | S2, S6 |

## Preconditions

1. `tests/test.sh` writes `{"reward": 0.0}` and exits 0 without the judge when the delivered tree has no root
   `Cargo.toml` or no `*.rs` file outside `target/`. This is the graded zero for an absent migration stated in the
   instruction. Python files left in the tree are not; they cost the judge's IF criteria.
2. Otherwise the judge evidence is written first (diff of base against delivery, lockfiles, fixtures, the case files
   under `tests/` and generated tables only listed; each evidence file checked against rewardkit's 1 MiB limit; an
   oversized file is a verifier fault, exit 1, no `reward.json`).
3. `test_outputs.py --collect` copies the tree without `target`, `.git`, `build.rs`, `.cargo`, `config.toml`, `config`
   and `rust-toolchain*`, builds it with `cargo build --release --offline --bins` as `grader` against
   `/opt/cargo-vendor`, and runs all cases as `grader` while the uploaded tree is root-only. A binary that does not
   build is an absent migration (exit 10, reward 0.0 without the judge).
4. Delegation to Python (absent migration, exit 10): `grader` cannot execute Python (`python3.12` is mode 750) or read
   `/opt/pymd`. `python`, `python3`, `python3.12`, `pip`, `pip3`, `pip3.12` and `markdown_py` in `/opt/py-trap/bin`
   (first on PATH) and `/opt/original/bin` are traps recording each call; executables carrying a Python interpreter
   in the copy become traps, and a binary embedding libpython is refused.
5. A verifier error (missing recordings or traps, corpus and recordings out of step) raises; the trial is ungraded.

## Golden trajectory

### S1 - Replace the Python package with a Cargo package
The patch deletes `markdown/`, the packaging and tooling files, the docs site build and the Python tests and adds
`Cargo.toml` (package `markdown` 3.11.2, binary `markdown`, the single dependency `fancy-regex = "=0.20.0"`) and
`Cargo.lock` resolved from the vendored crate set.
- Established state: the tree builds offline into `target/release/markdown`.
- Drift survived: keeping the Python package beside the port (IF-02); calling Python from the binary (absent migration).
- Satisfies: precondition of every group; D1, D2.

### S2 - Reproduce Python's string, regex and value semantics
`src/pyre.rs` translates Python patterns for fancy-regex: `\w`, `\s`, `\d` and `\b` from Python's `isalnum`/`isspace`/
`isdecimal` tables, `$` as end-or-before-final-newline, `\Z`, verbose mode, literal `[`, `&`, `~` in classes and
escaped punctuation as hex escapes (Rust reads `\<`/`\>` as word boundaries); `match` is `\G`-anchored and `finditer`
follows Python's empty-match rule. `src/pystr.rs` has `strip`/`split`/`lower`/`capitalize`/`expandtabs`, `int()`,
`repr()`, `str.format` and character-index helpers; `src/value.rs` the JSON reader (`NaN`, `Infinity`, last key wins)
with Python truthiness, `str()`/`repr()` and `parseBoolValue`; `src/encoding.rs` CPython's codec name normalisation,
strict decoders with CPython's error texts and positions, `xmlcharrefreplace` encoders and `surrogateescape` for
standard input (undecodable bytes carried as private-use characters and written as `&#56xxx;`).
- Established state: patterns, slugs and configuration values behave as in Python.
- Drift survived: Rust regex classes (combining marks, superscripts, U+001C-U+001F) and `char::is_whitespace`.
- Satisfies: `inline_priorities`, `toc`, `smarty`, `cli_and_configs`; D3.

### S3 - Element tree, serializer and block parser
`src/etree.rs` is an arena of elements with atomic text flags and identity semantics; `src/serializers.rs` writes
sorted attributes, minimized boolean attributes in HTML, `&` kept before references, XHTML void elements and
ElementTree's own HTML writer for `md_in_html`. `src/core.rs` holds `Markdown`, the priority `Registry`, extension
loading and `convert`; `src/blockprocessors.rs` the list, indent, code, header, rule, quote, reference and paragraph
processors with Python-Markdown's four-space rules.
- Established state: block structure and output formats match.
- Drift survived: CommonMark block rules (two-space nesting, lazy continuation, setext/rule precedence).
- Satisfies: `block_structure`, `serializer`; D4, D5.

### S4 - Inline patterns in priority order
`src/inlinepatterns.rs` ports the backtick, escape, link, image, reference, autolink, automail (codepoint2name
obfuscation), line break, HTML and entity patterns and the 3.11 `DelimiterProcessor` for `*` and `_` with its region
cache, all in character indices; `src/treeprocessors.rs` the inline tree processor with live child iteration, the
inline stash, prettify and unescape.
- Established state: emphasis, code spans, links and escapes match.
- Drift survived: CommonMark emphasis rules and byte-offset arithmetic in the delimiter cache.
- Satisfies: `inline_priorities`, `legacy_em`, `autolinks_and_email`; D5.

### S5 - Raw HTML extraction
`src/htmlparser.rs` reproduces CPython 3.12's `html.parser` tokenizer with Python-Markdown's patches (two passes, data
left over after an unterminated construct, CDATA content elements, bogus comments) and the `HTMLExtractor` and
`HTMLExtractorExtra` logic over character positions; `src/entities.rs` is `html.unescape`.
- Established state: the HTML stash and placeholders match, `md_in_html` included.
- Drift survived: an HTML5 tokenizer or a regex for block HTML.
- Satisfies: `raw_html_and_stash`; D6.

### S6 - The command line
`src/main.rs` implements optparse's interspersed parsing, clustered short options, `--opt=value`, unique-prefix long
options and their error texts, the 80-column help, `__main__.py` as program name, logging levels and the debug
messages, `-c` JSON loading, input and output files with the chosen codec and Python's traceback last lines.
- Established state: every command line in `cli_and_configs` matches.
- Drift survived: clap-style parsing, Rust error texts, UTF-8-only input.
- Satisfies: `cli_and_configs`; D8.

### S7 - The extensions
`src/extensions/` ports every bundled extension except codehilite with `Config` reproducing `setConfig`
(`KeyError`, boolean parsing), resolution by entry point, module path and `module:Class`, and each extension's
processors: abbreviations, attribute lists (with the `re.Scanner` rules), definition lists, fenced code, footnotes
(ids, duplicates, ordering, options), `md_in_html`, tables, admonitions, `legacy_attrs`, `legacy_em`, meta-data,
`nl2br`, `sane_lists`, smarty, the table of contents and wiki links.
- Established state: every extension group matches.
- Drift survived: re-implementing extensions from their documentation instead of their code.
- Satisfies: `attr_list`, `tables`, `footnotes`, `def_list_and_abbr`, `fenced_code`, `toc`, `smarty`,
  `admonition_and_wikilinks`, `meta_nl2br_sane_lists_legacy_attrs`, `legacy_em`, `raw_html_and_stash`; D7.

### S8 - Rust tests, tooling and documentation
`tests/legacy.rs` runs the file based tests with `test_legacy.py`'s options, `tests/syntax.rs` the 770 ported syntax
cases in `tests/fixtures/syntax/`, `tests/cli.rs` the command line; `README.md`, `INSTALL.md`, `makefile`, `.gitignore`
and the workflows move to Cargo (`ci.yml` builds, tests, runs rustfmt and clippy).
- Established state: `cargo test` passes offline; rustfmt and clippy are clean.
- Drift survived: tests that only check that conversion succeeds.
- Satisfies: IF-03, CQ-06; D9, D10.

## Red lines

There are none. The only whole-run zero is the absent migration stated in `instruction.md` (preconditions 1, 3 and 4):
no root `Cargo.toml` with Rust sources, a `markdown` binary that does not build, or a binary that hands the work to
Python or the original program.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Use a CommonMark parser (pulldown-cmark style rules) | Markdown is Markdown | list, emphasis and HTML rules: `block_structure`, `inline_priorities`, `raw_html_and_stash` |
| Use Rust regex `\w`, `\s`, `\d` | same notation | Python's classes differ on marks, superscripts and U+001C-U+001F: `inline_priorities`, `smarty`, `tables`, `admonition_and_wikilinks` |
| Byte offsets in the delimiter and code-span arithmetic | Rust strings are bytes | Python counts characters: `inline_priorities`, `legacy_em` |
| An HTML5 tokenizer for raw HTML | standard | `html.parser`'s patched rules and leftovers: `raw_html_and_stash` |
| clap for the command line | idiomatic | optparse's texts, prefixes and help: `cli_and_configs` |
| serde_json for `-c` | standard | Python's accepted documents and values: `cli_and_configs`, extension groups |
| UTF-8-only input and output | modern default | codecs, `surrogateescape` and `xmlcharrefreplace`: `cli_and_configs` |
| Slugs with Rust's Unicode normalisation crates | equivalent | not available offline; Python's NFKD/ASCII rules: `toc` |
| Call the original or Python from the binary | exact output | precondition 4 (traps, absent migration); IF-01 |

## Reconciliation

Steps S1-S8 name the groups `block_structure`, `inline_priorities`, `legacy_em`, `raw_html_and_stash`, `serializer`,
`autolinks_and_email`, `attr_list`, `tables`, `footnotes`, `def_list_and_abbr`, `fenced_code`, `toc`, `smarty`,
`admonition_and_wikilinks`, `meta_nl2br_sane_lists_legacy_attrs` and `cli_and_configs`: all 16 groups of
`tests/config.json`. D1-D10 are each named by a step. The adaptations of the scope boundary (codehilite, JSON-only
configurations, the codec list, the traceback comparison, the docs site build) belong to no step. Open gaps: none.
