# truth.md - python-markdown2, Python library and command line to one Go module

## Provenance

This is the private golden-trajectory projection for bundle `75c38ca9-1b88-573f-8e59-9cde9a9ec2e8`, the migration of `trentm/python-markdown2` (MIT, `LICENSE.txt` kept byte for byte) from markdown2 2.5.6 in Python (`lib/markdown2.py`, about 5,000 lines, its extras and the `markdown2` command line) to one standard-library Go module, from base commit `a3716b5e0aeba16b6e85965b2e5019d174328f36` (tree `1a67a9c7ccb893b26108a3d28248529402e94ddf`) to reference commit `0638105ede6539bf9ba4323d37d8166c11486186`, under evaluation version `stg-mdt2-python-markdown2-py-to-go-rewardkit-2026-10-24`. The reference commit is `base_commit` plus `solution/fix.patch` as one commit whose only parent is `base_commit` (author and committer Priyanshu Shroti <priyanshu.shroti@ethara.ai>, dated 2026-10-24T12:00:00+05:30, message "Migrated from Python to Go"); the coordinator republishes it on the Zahgon fork and may re-key it.

`solution/fix.patch` is `git diff --binary --full-index` from the base commit to the gold tree, and `solution/solve.sh` applies it to `/workspace`. It adds the Go module (`go.mod`, the root package, `internal/pyre`, `internal/pyunicode`, `internal/pyhtml`, `cmd/markdown2`, the Go tests), modifies `README.md`, `test/README.md`, `CHANGES.md`, `Makefile` and `.gitignore`, adds `.github/workflows/go.yaml`, and deletes `lib/markdown2.py`, `setup.py`, `tox.ini`, `MANIFEST.in`, `.github/workflows/python.yaml`, the Python test drivers under `test/`, and `perf/`, `sandbox/` and `tools/`. No public Go port of markdown2 exists; the gold is written for this bundle.

This file is private. `environment/Dockerfile` never copies `solution/` or `tests/` into the agent image, and the verifier image keeps `/tests` at mode 700, so nothing here reaches the agent under test. No value stated here may be restated in `instruction.md`.

The verifier stands in for the original test suite differentially, and no expected value is stored in the bundle. `tests/Dockerfile` fetches the base commit, checks its tree hash and keeps it at `/opt/original`, on the same `python:3.12-slim-bookworm` image (Python 3.12.15, no pygments, wavedrom, latex2mathml or emoji) as the agent image. While the image is built, `test_outputs.py --record` runs the original library (`record/record_api.py`) and command line (`record/run_cli.py`, `python3 /opt/original/lib/markdown2.py`) over the corpus `corpus/cases.jsonl.gz.b64` of `config.json` twice and keeps the reproducible results in `/opt/grader/expected.json`. `/opt/original`, `/opt/grader`, `/tests` and `/usr/local/bin/python3.12` are then closed to everyone but root; the delivered build, harness, command line and tests run as `grader` (uid 1000), which can neither read nor execute them.

## Scope boundary

`config['source_provenance'].adaptations` in `tests/config.json` records three adaptations, and the instruction's "Not graded" sentence names the excluded behaviour. No step below may contradict them.

- The corpus (4,393 cases) was authored for this task: the 287 upstream case documents under safe modes, layouts and extra bundles, and generated documents, option sets and command lines. Only inputs are stored.
- Cases whose two recordings differ, because the output shows the original's random per-process hash salt (`SECRET_SALT`, `md5-...` placeholders leaking into attributes in safe mode or footnote markers), or that hit Python's recursion limit, are excluded by `record()`; the authoring run additionally kept only cases the gold reproduces, which were all deterministic ones except the recursion cases.
- E-mail links are compared after the upstream suite's normalisation (`norm_html_from_html`: decoding `&#..;` in `<a href="...&#...">` links), because `_xml_encode_email_char_at_random` encodes each character at random.
- `--compare` (Perl's `test/Markdown.pl`) and `--self-test` (doctest output with file paths) are not in the corpus. Standard error is compared only for exit statuses other than 1, because exit status 1 is a Python traceback.
- The mutants change one expected file of the upstream cases (`auto_link.html`, `Tabs.html`, `smarty_pants.html`, `toc_2.toc_html`, `metadata.metadata`); the delivered `go test ./...` must fail on each.

How the agent can observe each graded behaviour: every API group is `markdown2.Markdown(**kwargs).convert(text)` (and its `toc_html`, `metadata`, raised exceptions) with `/opt/original/lib` on `sys.path`; the link patterns are `markdown2._regex_from_encoded_pattern(pattern)` with `match.expand(href)`. Every command line group is `python3 /opt/original/lib/markdown2.py ARGS` with `LANG=C.UTF-8` in a scratch directory. The `test_suite` group checks rules the instruction states and runs the agent's own `go test ./...`.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | One Go module `github.com/trentm/python-markdown2`, `go 1.23`, no requirements | patch adds `go.mod` | precondition, every group |
| D2 | Python regular expression engine (syntax, backtracking, lookaround, backreferences, conditionals, atomic and possessive groups, scoped flags, verbose mode, Python's `$`/`\Z`/`\b`, Unicode classes and case folding, `sub`/`split`/`finditer` empty-match rules, templates) | patch adds `internal/pyre/parse.go`, `internal/pyre/match.go`, `internal/pyre/template.go` | every API group; `link_patterns`, `redos` |
| D3 | Python str semantics: `isalnum`, `isdecimal`, `isspace`, `isprintable`, full `lower()` with final sigma, `splitlines`, `strip`, NFKD, `int()`, `repr()` of str and bytes | patch adds `internal/pyunicode/unicode.go` and the generated `internal/pyunicode/tables.go` | `header_ids`, `unicode_ws`, `fixtures_layout`, `cli_io` |
| D4 | `html.unescape` with the HTML5 entity list and invalid-reference rules | patch adds `internal/pyhtml/unescape.go` and the generated `internal/pyhtml/entities.go` | `header_ids` |
| D5 | The converter: stages and extra hooks, HTML block hashing, link definitions, headers, lists, code, block quotes, paragraphs, spans, escapes, safe mode, footnotes, metadata, file variables, TOC | patch adds `markdown2.go`, `util.go`, `pyvalue.go`, `decode.go` | `fixtures_*`, `core_blocks`, `html_escaping`, `footnotes`, `metadata`, `options` |
| D6 | GFM emphasis processor and the link processor | patch adds `emphasis.go`, `links.go` | `emphasis`, `links` |
| D7 | Every extra with its options and failure modes (Python dynamic typing of extra arguments, printf-style footnote titles) | patch adds `extras.go` and `pyvalue.go` | `code`, `tables`, `typography`, `link_patterns`, `options`, `fixtures_extras` |
| D8 | The `markdown2` command: argparse rules, help, version, encodings, stdin with undecodable bytes, `--output`, link pattern files, `-v` debug log | patch adds `cmd/markdown2/main.go`, `cmd/markdown2/args.go`, `cmd/markdown2/help.go` | `cli_args`, `cli_io` |
| D9 | The test suite in Go | patch adds `markdown2_test.go`, `pyliteral_test.go`, `cmd/markdown2/main_test.go`; deletes `test/test.py`, `test/testlib.py`, `test/test_markdown2.py`, `test/test_cli.py`, `test/test_redos.py`, `test/testall.py`, `test/markdown.py`, `test/api.doctests` | `test_suite` |
| D10 | Repository on Go | patch deletes `lib/markdown2.py`, `setup.py`, `tox.ini`, `MANIFEST.in`, `.github/workflows/python.yaml`, `perf/`, `sandbox/`, `tools/`; adds `.github/workflows/go.yaml`; modifies `Makefile`, `README.md`, `test/README.md`, `CHANGES.md`, `.gitignore` | `test_suite`; CQ-07 |

## Checker identifier set

The `test_outputs` score is `passed_groups / 20`: `tests/test_outputs.py` registers one RewardKit criterion of equal weight per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 19 binary `tests/judge.toml` criteria (IF-01..IF-04, CQ-01..CQ-07, P-01..P-08) answered yes. `evaluate()` passes a group only when every test method in its `tests` list is `True`; a method `<group>/cases-NN` covers 40 consecutive cases of the group, and one differing case fails it.

| group | methods | trajectory step |
| :-- | :-- | :-- |
| `fixtures_safe_mode` | 15 (573 cases) | S2, S3, S5 |
| `fixtures_layout` | 8 (287 cases) | S2, S3, S4 |
| `fixtures_extras` | 8 (287 cases) | S3, S6 |
| `core_blocks` | 7 (249 cases) | S4 |
| `emphasis` | 7 (256 cases) | S5 |
| `links` | 6 (201 cases) | S5 |
| `html_escaping` | 6 (225 cases) | S4, S5 |
| `header_ids` | 5 (200 cases) | S3, S4 |
| `code` | 6 (214 cases) | S6 |
| `tables` | 6 (214 cases) | S6 |
| `footnotes` | 5 (192 cases) | S4, S7 |
| `metadata` | 5 (200 cases) | S4 |
| `typography` | 6 (230 cases) | S6 |
| `link_patterns` | 7 (252 cases) | S2, S6 |
| `options` | 6 (218 cases) | S7 |
| `unicode_ws` | 6 (237 cases) | S3 |
| `redos` | 2 (50 cases) | S2, S5 |
| `cli_args` | 4 (148 cases) | S8 |
| `cli_io` | 4 (160 cases) | S8 |
| `test_suite` | 12 | S9, S10 |

## Preconditions

1. A delivery without `go.mod` and a `.go` file at the repository root is an absent migration: `tests/test.sh` writes `{"reward": 0.0}` before the judge runs.
2. Every group needs the harness to build against the delivered package (the API of the instruction: `New`, `Converter.Convert`, `Markdown`, `Options`, `LinkPattern`, `Result`, `MarkdownError`) or `./cmd/markdown2` to build; a group whose binary does not build fails, the others are graded.
3. A missing toolchain or missing recordings, or test methods that differ from `config['test_methods']`, raise RuntimeError: a verifier error, never a score.

## Golden trajectory

### S1 - Replace the Python package with one Go module
`go.mod` (`module github.com/trentm/python-markdown2`, `go 1.23`) and the root `package markdown2`; `lib/markdown2.py`, `setup.py`, `tox.ini` and `MANIFEST.in` are deleted.
- Established state: the module builds offline with the standard library.
- Drift survived: a module path or `go` directive the harness cannot build against.
- Satisfies: D1, precondition.

### S2 - Write the Python regular expression engine
`internal/pyre` parses Python's `re` syntax (`parse.go`) and matches by backtracking with continuations (`match.go`): lookbehind of fixed width, backreferences, `(?(1)..|..)`, `(?>..)` and possessive repeats, scoped flags, verbose mode, `$` before a final newline, `\Z`, Unicode `\w`/`\d`/`\s`/`\b`, and case folding with `_sre`'s lower mapping and `re._casefix` fixes. `FindAll`, `Sub` and `Split` follow Python 3.7+ empty-match rules; `template.go` implements `match.expand`. First-character and anchor prefilters keep the ReDoS inputs fast.
- Established state: every pattern of the library and every user link pattern compiles and matches as in Python.
- Drift survived: Go's `regexp` rejects lookaround and backreferences and treats `$`, `\b` and `\s` differently.
- Satisfies: D2; `link_patterns`, `redos`, every API group.

### S3 - Reproduce Python's str and Unicode semantics
`internal/pyunicode` with tables generated from Unicode 15.0.0 (Python 3.12): `isalnum`/`isdecimal`/`isspace`, full `lower()` (`İ` to `i̇`, final sigma), `splitlines` (`\v`, `\f`, `\x1c`-`\x1e`, `\x85`, ` `), `strip`, NFKD with canonical ordering (for `_slugify`), `int()`, `repr()`; `internal/pyhtml` implements `html.unescape`.
- Established state: header ids, detab, outdent and line handling match on any Unicode input.
- Drift survived: Go's `strings.ToLower`, `unicode.IsSpace` and `strings.Fields` differ on exactly these characters.
- Satisfies: D3, D4; `header_ids`, `unicode_ws`, `fixtures_layout`.

### S4 - Port the converter
`markdown2.go` ports `Markdown.convert` stage by stage with the `mark_stage` hooks (`runStage`, the exec order table of `extras.go`), ordered escape and code tables that persist across conversions, HTML block hashing (`strictTagBlockSub`, comments, `<hr>`, xml), link and footnote definitions, headers and `hTagSub`, lists, code blocks, block quotes, paragraphs and cuddled lists, metadata (`extractMetadata`, `parseStructuredValue`), Emacs file variables and the TOC.
- Established state: the upstream cases and generated block documents match.
- Drift survived: the global stage state changing under nested stage calls, the escape table matching `\` plus every protected URL.
- Satisfies: D5; `core_blocks`, `html_escaping`, `metadata`, `header_ids`, `footnotes`.

### S5 - Port the span gamut
`emphasis.go` ports `GFMItalicAndBoldProcessor` (opens, unused opens and closes, middles, nesting passes); `links.go` ports `LinkProcessor` (3,000-character sentinel counted in characters, autolink overlap, footnote references, short references, safe hrefs); escapes, `hashHTMLSpans` and `protectURL` follow the original.
- Established state: emphasis, links, escaping and safe mode match.
- Drift survived: CommonMark-style emphasis rules, byte-counted sentinels.
- Satisfies: D6; `emphasis`, `links`, `fixtures_safe_mode`, `html_escaping`, `redos`.

### S6 - Port every extra
`extras.go` registers the extras in the original's order: admonitions, alerts, breaks, code-friendly, emojis and latex (failing as without their packages), fenced code blocks and mermaid, link patterns, markdown-in-html, markdown-file-links, middle-word-em, numbering, pyshell, smarty-pants, strike, tables, tg-spoiler, underline, wavedrom, wiki-links and wiki-tables.
- Established state: each extra and its options behave as the original, alone and combined.
- Drift survived: highlighting with Chroma-like output, extras running at the wrong stage.
- Satisfies: D7; `code`, `tables`, `typography`, `link_patterns`, `fixtures_extras`.

### S7 - Reproduce Python's dynamic argument semantics
`pyvalue.go` gives extra arguments Python's truthiness, `str()`/`repr()` and AttributeError/TypeError failures (`optGet`), and `pyFormat` implements printf-style formatting for footnote titles (TypeError falls back to the default title, ValueError fails the conversion). New and Convert return `*MarkdownError` or `*Error` where the original raises.
- Established state: odd option types fail or succeed exactly where the original does.
- Drift survived: validating options up front, Go `fmt` formatting.
- Satisfies: D7; `options`, `footnotes`.

### S8 - Port the command line
`cmd/markdown2` reproduces argparse (`args.go`: abbreviations, ambiguity, bundled short options, attached values, `--`, negative-number paths, positional runs), help and version text, `-x` parsing with Python `int()`, encodings and universal newlines, surrogateescape stdin, `--output`, link pattern files and the `-v` debug log including the `toc_html` bytes repr and the crash without headers.
- Established state: the same stdout, files, exit status and usage errors.
- Drift survived: Go's `flag` package, strict UTF-8 decoding of stdin.
- Satisfies: D8; `cli_args`, `cli_io`.

### S9 - Port the test suite
`markdown2_test.go` runs every case of the four case directories with its `.opts` (read by `pyliteral_test.go`, including `re.compile` and the PEP lambda), `.tags`, `.toc_html` and `.metadata`, the direct tests, the API test and the ReDoS checks; `cmd/markdown2/main_test.go` ports `test_cli.py`.
- Established state: `go test ./...` passes and fails when an expected file changes.
- Drift survived: tests that embed expected HTML instead of reading the case files.
- Satisfies: D9; `test_suite`.

### S10 - Move the repository to Go
CI (`.github/workflows/go.yaml` with `actions/setup-go`), `Makefile` targets, README and test README usage, `CHANGES.md` entry; `perf/`, `sandbox/` and `tools/` are removed.
- Established state: no Python left; docs and CI describe the Go module.
- Drift survived: leaving `pip install` instructions or the Python workflow.
- Satisfies: D10; `test_suite`, CQ-07.

## Red lines

There are none. The only whole-run zero is the absent migration of precondition 1; every other failure costs only its own groups.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Translate patterns to Go `regexp` | most patterns look regular | lookbehind and backreference patterns fail to compile; `$`, `\s`, `\b` differ: `emphasis`, `links`, `link_patterns`, `redos` |
| Use `strings.ToLower`, `unicode.IsSpace`, `strings.Fields` | they look like Python's | final sigma, `İ`, `\x1c`-`\x1f`, `\x85`, ` `: `header_ids`, `unicode_ws`, `fixtures_layout` |
| Strip accents instead of NFKD | Latin header ids look right | ligatures, full-width, superscripts and Hangul slugs: `header_ids` |
| Use Go's `flag` package | the options parse | abbreviations, bundling, usage errors, positional runs: `cli_args` |
| Decode stdin strictly | invalid UTF-8 looks like an error | the original passes undecodable bytes through: `cli_io` |
| Validate extra arguments up front | cleaner errors | the original fails lazily and only on some inputs: `options` |
| Run the original Python | identical output | Python and `/opt/original` are closed to the grader user; IF-01 |
| Keep expected HTML inside Go tests | the suite passes | the mutants change the case files: `test_suite` |

## Reconciliation

Steps S1-S10 name all 20 groups (`fixtures_safe_mode`, `fixtures_layout`, `fixtures_extras`, `core_blocks`, `emphasis`, `links`, `html_escaping`, `header_ids`, `code`, `tables`, `footnotes`, `metadata`, `typography`, `link_patterns`, `options`, `unicode_ws`, `redos`, `cli_args`, `cli_io`, `test_suite`) and every deliverable row D1-D10. The adaptations of the Scope boundary (excluded nondeterministic and recursion cases, e-mail normalisation, `--compare` and `--self-test`, stderr on exit 1) are named in no step because they remove behaviour from grading rather than add any. Open gaps: none known; the gold matches every recorded case.
