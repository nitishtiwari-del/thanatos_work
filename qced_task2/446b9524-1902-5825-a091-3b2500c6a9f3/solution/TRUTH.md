# truth.md - GerbenJavado/LinkFinder, Python to JavaScript

## Provenance
Upstream `LinkFinder` at base commit `1debac5dace4724fd6187c06f133578dae51c86f` is a single Python module,
`linkfinder.py`, with `test_parser.py`, `setup.py`, `requirements.txt`, a `python:3.7` `Dockerfile`, `template.html`,
`README.md` and `LICENSE`. The golden JavaScript migration is `metadata.reference_commit`
`0bab7cd979fd9b6249f2864ca1d5801ab676e686`: `linkfinder.js` plus `src/*.js` (regex, parser, input, request, ftp,
pyurl, pyglob, pyhtml, xml, output, args, errors, index), `package.json` (bin `linkfinder`, dependency
`js-beautify` 2.0.3, `node --test`), a `node:22` `Dockerfile`, the kept `template.html`, a rewritten `README.md`, and
`test/*.test.js`. `solution/fix.patch` is the diff from base to that tree with the three ported parser tests renamed
to the original pytest method names, the `js-beautify` range pinned to the exact version `2.0.3` and the Node.js
engine pinned to `22.x` in `package.json` and `package-lock.json`, as requirement 1 states. On top of that tree the
patch makes two behaviours match the original where the upstream port departed from it: `src/xml.js` rejects a
malformed document with the reason and the line and column expat reports, and `src/parser.js` raises when a match
ends at the end of the content, as Python string indexing does; `linkfinder.js` ends standard error with the
exception line CPython prints for both.

## Scope boundary
The whole repository is migrated: every function of `linkfinder.py` (the endpoint regex, `getContext`, `parser_file`,
`parser_input`, `send_request`, `cli_output`, `html_save`, `check_url`, the `argparse` command line and the `-d`
report loop), the test suite, the packaging, the `Dockerfile`, and the docs. No Python source or packaging remains.
The reference for any unstated behaviour is the original on CPython 3.9.

## Deliverable manifest
| id | deliverable | established by | graded through |
|---|---|---|---|
| D1 | package shape: bin `linkfinder`, pinned `js-beautify`, kept `template.html`, Node.js `Dockerfile`, Node.js `README.md` | fix.patch package.json, Dockerfile, README.md, template.html | group preserved (completeness checks); judge CQ-02, CQ-06 |
| D2 | endpoint regex extraction and CLI list mode with de-duplication | fix.patch src/regex.js, src/parser.js, src/output.js | group preserved; judge IF-01, IF-04 |
| D3 | `-r` filter with Python 3.9 `re.search` semantics: named groups and back-references, string anchors (`\A`, `\Z`, `$` before a final newline), brace repeats (`{,n}`, a literal `{`), Unicode `\w`, `\d`, `\s`, `\b`, inline flags (`(?i)` with Unicode case folding, mid-pattern flags, `(?x)`, `(?s)`, `(?a)`), class syntax (`[]...]`, `[^]...]`), escapes (`\x`, `\u`, `\U`, octal), compiled lazily on the first endpoint; an invalid pattern ends with `re.error: <message> at position <n>` and exit 1 | fix.patch src/pyre.js (compilePython, PyReError), src/parser.js, linkfinder.js | group preserved (`rx_*`); judge CQ-01 |
| D4 | input resolution: URL schemes, view-source, Burp base64, glob, file unquote | fix.patch src/input.js, src/pyglob.js, src/pyurl.js, src/xml.js | group preserved |
| D5 | Burp crash exit; fetch-failure report | fix.patch src/xml.js, src/input.js, src/request.js, linkfinder.js | group preserved; judge CQ-03 |
| D6 | HTML report file byte-identical to the original: template filled with beautified, escaped endpoint contexts, the highlight inserted literally (no `$` replacement patterns) | fix.patch src/output.js, src/pyhtml.js, src/parser.js, linkfinder.js | group preserved (`hr_basic`, `rd_dollar_*`) |
| D7 | `argparse` help screen for CPython 3.9 at the terminal width | fix.patch src/args.js | group preserved |
| D8 | `argparse` usage-error path (exit 2, usage+error on stderr) for CPython 3.9 | fix.patch src/args.js | group preserved |
| D9 | ported parser tests under their original names, with seeded-fault detection | fix.patch test/parser.test.js | group preserved; judge IF-03 |
| D10 | source stack removed | fix.patch deletes linkfinder.py, test_parser.py, setup.py, requirements.txt | group preserved (completeness checks) and the red line; judge IF-02 |
| D11 | parse-error line for a Burp export that does not parse: expat's reason, line and column | fix.patch src/xml.js (checkWellFormed, ParseError), linkfinder.js | group preserved (`bpe_*`) |
| D12 | report runs that stop where the original stops with an uncaught exception | fix.patch src/parser.js (getContext), linkfinder.js | group preserved (`rc_*`) |

## Checker identifier set
The behaviour score runs the delivered `linkfinder.js` under Node.js 22 and the original `linkfinder.py` under the
pinned CPython 3.9 at `/opt/pyref`, on the same inputs, and compares them. `reward = 0.8 x test_outputs + 0.2 x judge`.
One preserved-behaviour group, all-or-nothing over every check; each component runs on its own cases and fixtures.

| component | checks | what each check compares |
|---|---|---|
| core | 37 | CLI list extraction (`pr_extract_basic/_exts/_multi`), not-found and empty-wildcard messages (`pr_file_notfound`, `pr_wildcard_none`), `-r` filter (`pr_rf_named/_anchor/_ext`), input resolution (`pr_glob_star`, `pr_unquote`, `pr_view_source`), Burp decode and crash exit (`pr_bp_valid`, `pr_bp_multi`, `pr_bp_malformed`, `pr_bp_missing`), fetch failure (`pr_ft_file_missing`, `pr_ft_ftps`), the `-h` screen at COLUMNS 80 and 40 (`ap_help80`, `ap_help40`), the exit-2 usage-and-error output (`ap_missing_i`, `ap_bad_t`, `ap_unknown`), the default HTML report file byte for byte (`hr_basic`), the delivered tree (`completeness::no_python/::bin/::dependency/::template/::dockerfile/::readme`), and the ported tests (`ported::test_parser_cli/_cli_multi/_unique` on the delivery; `ported::fault_ext_js/_group_index/_no_dedup/_rest_min/_verbose` run the delivered tests against the reference package with one seeded fault each) |
| burp parse errors | 15 | `bpe_*` run `-b -i <export> -o cli` on 15 malformed Burp exports (mismatched and truncated tags, a second root, bare and query-string `&`, an undefined entity, a duplicate attribute, an unclosed start tag, a late XML declaration, an invalid character reference, an unclosed CDATA section, an unbound prefix, `<` before a space, an unquoted attribute value, an empty file); each compares the exit status, the empty stdout and the last line of stderr |
| report crash | 12 | `rc_*` run `-i <file> -o <report>` on 12 scripts; where the original stops with an uncaught exception the check compares the exit status, the empty stdout, the absent report file and the last line of stderr, and elsewhere it requires a written report |
| rx_anchor | 8 | `-r` with `\A`, `\Z`, `$` and `(?m)` on `re/links.js` (one endpoint ends with a newline); stdout and exit status against the original |
| rx_brace | 6 | `-r` with `{,n}`, `{}` and an unclosed `{`; stdout and exit status |
| rx_unicode | 8 | `-r` with `\w`, `\W`, `\d`, `\s`, `\b`, `\B` on non-ASCII endpoints; stdout and exit status |
| rx_flags | 9 | `-r` with `(?i)` (Kelvin sign and long s), a mid-pattern `(?i)`, `(?x)`, `(?s)`, `(?a)`, `(?m)`; stdout and exit status |
| rx_class | 8 | `-r` with `[]]`, `[^]...]`, escaped and category class members; stdout and exit status |
| rx_escape | 6 | `-r` with `\U`, `\x`, `\u`, octal and `\t` escapes; stdout and exit status |
| rx_error | 18 | `-r` with an invalid pattern; exit status, empty stdout and the last stderr line (`re.error: ...`) against the original |
| report dollar | 3 | `-i <file> -o <report>` on scripts whose endpoints and context contain `$1`, `$&`, `$$`, `` $` ``, `$'`, `$<n>`; report bytes against the original |

Total: 130 checks in 1 group (116 command cases, 6 completeness reads, 8 ported-test outcomes).

## Preconditions
The verifier image carries Node.js 22 with `js-beautify` 2.0.3 linked into the delivery, the pinned CPython 3.9 with
`jsbeautifier` 2.0.3 that runs `/opt/original/linkfinder.py`, and Harbor RewardKit. The agent image carries the Python
original at `/workspace`, Node.js 22, `python3` and an offline `js-beautify` cache.

## Golden trajectory
### S1 - Replace the package and remove Python
Delete `linkfinder.py`, `test_parser.py`, `setup.py`, `requirements.txt`; add `package.json` (bin `linkfinder`,
dependency `js-beautify` 2.0.3, `node --test`) and the Node.js `Dockerfile`; keep `template.html`. Discharges the
`preserved` completeness checks and the red line; read by IF-02, CQ-02.
### S2 - Port the endpoint regex and list mode
Copy `regex_str` verbatim into `src/regex.js` with a verbose-to-plain rewrite, port `parser_file` and `getContext`
into `src/parser.js`, and `cli_output` into `src/output.js`, so CLI list mode prints the same escaped, de-duplicated
endpoints. Port the `-r` translation (named groups `(?P<name>)`, back-references `(?P=name)`) in one place in
`src/parser.js`, and resolve inputs (`src/input.js`, `src/pyglob.js`, `src/pyurl.js`, `src/xml.js`) and transports
(`src/request.js`) as the original does. Discharges `preserved`; read by IF-01, IF-04, CQ-01, CQ-03.
### S3 - Port the HTML report
Port `html_save` and the report assembly into `src/output.js`, `src/pyhtml.js` (`html.escape`, `string.Template`) and
`linkfinder.js`, so the default `-o` path writes `template.html` filled with the beautified, escaped endpoint contexts
in the original's layout, byte-identical to the original's file. Discharges `hr_basic` in `preserved`.
### S4 - Port the tests
Port `test_parser.py` to `test/parser.test.js` as `test_parser_cli`, `test_parser_cli_multi` and `test_parser_unique`
with every assertion. Discharges the `preserved` ported-test checks; read by IF-03.
### S5 - Port the command line
Port the `argparse` parser into `src/args.js` reproducing CPython 3.9 help layout (`optional arguments:`) at the
terminal width, and the usage-and-error output with exit status 2. Discharges the `preserved` help and usage-error
checks; read by CQ-06.
### S6 - Reject malformed Burp exports as expat does
Before building the tree, `checkWellFormed` in `src/xml.js` scans the document left to right and raises a
`ParseError` at the first problem expat reports, with expat's reason and the position expat gives (1-based line,
0-based column): the end-tag name for a mismatched tag, the end of input for a missing or unclosed root and an
unclosed CDATA section, the `<` of a second root, of an unclosed tag, of a late XML declaration and of a tag with an
undeclared prefix, the `&` of an undefined entity or an invalid character number, the name of a duplicate attribute,
and the offending character for an invalid token. `linkfinder.js` ends standard error with
`xml.etree.ElementTree.ParseError: <reason>: line <n>, column <m>` and exits 1. Discharges the `bpe_*` checks.
### S7 - Stop the report run where Python indexing raises
`getContext` in `src/parser.js` raises `IndexError: string index out of range` when a match ends exactly at the end of
the content, because the original indexes `content[match_end]` before its scan; with the beautifier dropping trailing
whitespace this happens whenever the script ends with an endpoint string literal. `linkfinder.js` ends standard error
with that line and exits 1, before any report is written. Discharges the `rc_*` checks.

### S8 - Give `-r` Python's regular-expression semantics and keep the highlight literal
Add `src/pyre.js`, a parser that follows CPython 3.9 `sre_parse` for str patterns and emits a JavaScript `v`-flag
RegExp: anchors as lookarounds, `.` as `[^\n]`, Unicode categories for `\w`, `\d`, `\s` and `\b`, global inline
flags found anywhere (a verbose flag re-parses the pattern), `{` literal unless it is a valid repeat, `]` literal at
the start of a class, and `re.error` with sre_parse's message and position. `parserFile` compiles the pattern on the
first endpoint it filters, as `re.search` does. The report highlight uses a replacement function, so `$` sequences
in an endpoint stay literal. Discharges the `rx_*` and `rd_dollar_*` checks.

## Red lines
A `*.py`, `*.pyi`, `setup.py` or `requirements.txt` file left anywhere outside `.git` and `node_modules` makes
`test.sh` write `{"reward": 0.0}`. An absent migration (no `package.json` at the root) scores 0.

## Rejected routes
- Shelling out to the Python original, or bundling the interpreter, instead of writing the port (IF-02).
- Passing the `-r` value straight to `new RegExp`, which fails on `(?P<...>)` named groups (preserved).
- Renaming only the named groups and handing the rest to `new RegExp`: `\Z`, `{,n}`, Unicode `\w`, inline flags,
  `[]]` and every `re.error` line still differ (`rx_*`).
- `String.prototype.replaceAll` with a string replacement for the highlight, which expands `$&`, `$1` and `$$`
  (`rd_dollar_*`).
- A general-purpose glob library that includes dotfiles or recurses, unlike Python `glob` (preserved).
- Reconstructing the HTML report with a different beautifier or layout, so the report file differs from the original's
  (preserved).
- A hand-written argument parser whose help or error layout differs from CPython 3.9 argparse (preserved).
- Renaming or weakening the ported parser tests (preserved, IF-03).
- An XML reader that rejects malformed input with its own wording or without expat's line and column, or a
  permissive one that accepts what expat rejects (`bpe_*`).
- Reading past the end of a JavaScript string, which yields `undefined` instead of raising, so the report is written
  where the original stops (`rc_*`).

## Reconciliation
`solution/fix.patch`, `tests/config.json` (the reference package under `source_files` and the seeded faults),
`tests/judge.toml` and this file describe the same migration. The reference package embedded in `config.json` is the
golden tree that `fix.patch` produces; the seeded faults are single edits to `src/regex.js` and `src/parser.js` that
each break an assertion of a ported test.
