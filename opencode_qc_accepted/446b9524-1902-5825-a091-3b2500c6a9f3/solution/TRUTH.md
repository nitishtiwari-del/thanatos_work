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
| D1 | package shape: bin `linkfinder`, pinned `js-beautify`, kept `template.html`, Node.js `Dockerfile`, Node.js `README.md` | fix.patch package.json, Dockerfile, README.md, template.html | groups repository_and_tests; judge CQ-02, CQ-06 |
| D2 | endpoint regex extraction and CLI list mode with de-duplication | fix.patch src/regex.js, src/parser.js, src/output.js | groups endpoint_extraction; judge IF-01, IF-04 |
| D3 | `-r` filter with Python 3.9 `re.search` semantics: named groups and back-references, string anchors (`\A`, `\Z`, `$` before a final newline), brace repeats (`{,n}`, a literal `{`), Unicode `\w`, `\d`, `\s`, `\b`, inline flags (`(?i)` with Unicode case folding, mid-pattern flags, `(?x)`, `(?s)`, `(?a)`), class syntax (`[]...]`, `[^]...]`), escapes (`\x`, `\u`, `\U`, octal), compiled lazily on the first endpoint; an invalid pattern ends with `re.error: <message> at position <n>` and exit 1 | fix.patch src/pyre.js (compilePython, PyReError), src/parser.js, linkfinder.js | groups regex_syntax, regex_unicode_flags, regex_errors; judge CQ-01 |
| D4 | input resolution: URL schemes, view-source, Burp base64, glob, file unquote | fix.patch src/input.js, src/pyglob.js, src/pyurl.js, src/xml.js | groups input_resolution, burp_items |
| D5 | Burp crash exit; fetch-failure report | fix.patch src/xml.js, src/input.js, src/request.js, linkfinder.js | groups burp_items, fetch_errors; judge CQ-03 |
| D6 | HTML report file byte-identical to the original: template filled with beautified, escaped endpoint contexts, the highlight inserted literally (no `$` replacement patterns) | fix.patch src/output.js, src/pyhtml.js, src/parser.js, linkfinder.js | groups html_report, byte_decoding, large_inputs |
| D7 | `argparse` help screen for CPython 3.9 at the terminal width | fix.patch src/args.js | groups command_line |
| D8 | `argparse` usage-error path (exit 2, usage+error on stderr) for CPython 3.9 | fix.patch src/args.js | groups command_line |
| D9 | ported parser tests under their original names, with seeded-fault detection | fix.patch test/parser.test.js | groups repository_and_tests; judge IF-03 |
| D10 | source stack removed | fix.patch deletes linkfinder.py, test_parser.py, setup.py, requirements.txt | groups repository_and_tests and the red line; judge IF-02 |
| D11 | parse-error line for a Burp export that does not parse: expat's reason, line and column | fix.patch src/xml.js (checkWellFormed, ParseError), linkfinder.js | groups burp_xml_errors |
| D12 | report runs that stop where the original stops with an uncaught exception | fix.patch src/parser.js (getContext), linkfinder.js | groups report_crash |

## Checker identifier set
The behaviour score runs the entry point named by the delivered package.json under Node.js 22 and the original `linkfinder.py` under the pinned CPython 3.9 at `/opt/pyref`, on the same inputs, and compares them. HTTP cases use a fake server on 127.0.0.1 inside the verifier, which records the requests. `reward = 0.8 x passed/16 + 0.2 x judge`.

16 all-or-nothing groups, one per area of instruction.md, each holding the same shared drift pool of 103 cases (error texts, Unicode, number parsing and formatting, escaping, defaults, ordering) chosen by a seeded sample of the kept cases. Totals: 2070 command cases, 6 completeness reads, 3 ported tests, 2 seeded faults.

| group | checks with the pool | area |
|---|---|---|
| endpoint_extraction | 172 | Endpoint extraction and the CLI list |
| byte_decoding | 241 | Decoding of fetched bytes into text |
| html_report | 156 | The HTML report file |
| large_inputs | 119 | Very large inputs in report runs |
| regex_syntax | 994 | The -r filter: pattern syntax and matching |
| regex_unicode_flags | 177 | The -r filter: Unicode behaviour and inline flags |
| regex_errors | 226 | The -r filter: invalid patterns and their re.error line |
| input_resolution | 194 | Input resolution for every form of -i |
| burp_items | 255 | Reading Burp exports |
| fetch_errors | 148 | Fetch failures |
| http_transport | 175 | HTTP fetching |
| domain_mode | 148 | Domain mode |
| command_line | 203 | The command line as CPython 3.9 argparse parses it |
| report_crash | 189 | Report runs that stop with an uncaught exception |
| burp_xml_errors | 115 | Burp exports that do not parse |
| repository_and_tests | 114 | Repository shape and ported tests |

The seeded faults run the delivered tests on a copy of the delivery with the endpoint pattern's fragment changed wherever that text is found; where it is not found the fault does not apply.

## Preconditions
The verifier image carries Node.js 22 with `js-beautify` 2.0.3 linked into the delivery, the pinned CPython 3.9 with
`jsbeautifier` 2.0.3 that runs `/opt/original/linkfinder.py`, and Harbor RewardKit. The agent image carries the Python
original at `/workspace`, Node.js 22, `python3` and an offline `js-beautify` cache.

## Golden trajectory
### S1 - Replace the package and remove Python
Delete `linkfinder.py`, `test_parser.py`, `setup.py`, `requirements.txt`; add `package.json` (bin `linkfinder`,
dependency `js-beautify` 2.0.3, `node --test`) and the Node.js `Dockerfile`; keep `template.html`. Discharges the
its behaviour group completeness checks and the red line; read by IF-02, CQ-02.
### S2 - Port the endpoint regex and list mode
Copy `regex_str` verbatim into `src/regex.js` with a verbose-to-plain rewrite, port `parser_file` and `getContext`
into `src/parser.js`, and `cli_output` into `src/output.js`, so CLI list mode prints the same escaped, de-duplicated
endpoints. Port the `-r` translation (named groups `(?P<name>)`, back-references `(?P=name)`) in one place in
`src/parser.js`, and resolve inputs (`src/input.js`, `src/pyglob.js`, `src/pyurl.js`, `src/xml.js`) and transports
(`src/request.js`) as the original does. Discharges its behaviour group; read by IF-01, IF-04, CQ-01, CQ-03.
### S3 - Port the HTML report
Port `html_save` and the report assembly into `src/output.js`, `src/pyhtml.js` (`html.escape`, `string.Template`) and
`linkfinder.js`, so the default `-o` path writes `template.html` filled with the beautified, escaped endpoint contexts
in the original's layout, byte-identical to the original's file. Discharges `hr_basic`.
### S4 - Port the tests
Port `test_parser.py` to `test/parser.test.js` as `test_parser_cli`, `test_parser_cli_multi` and `test_parser_unique`
with every assertion. Discharges the its behaviour group ported-test checks; read by IF-03.
### S5 - Port the command line
Port the `argparse` parser into `src/args.js` reproducing CPython 3.9 help layout (`optional arguments:`) at the
terminal width, and the usage-and-error output with exit status 2. Discharges the its behaviour group help and usage-error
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
`src/pyre.js` ports sre_parse (syntax, flags, error messages and positions, Overflow and Value errors) and the _sre matcher (capture marks and lastmark, repeat contexts, zero-width protection, conditional groups, look-behind, case folding with its fixes table) over code points. `parserFile` compiles on the first endpoint it filters. A complete `\N{name}` is out of scope and stated so, since Node.js has no name table. The report highlight uses a replacement function.
### S9 - Port urllib's request path
`src/request.js` follows Request parsing (fragment, type, host, selector), the file handler (stat, directory, host and port rules), the HTTP checks in their order (host, port, control characters, ASCII, timeout values), HTTPRedirectHandler (status set, Location or URI, allowed schemes, loop limits, with the redirect history kept across send_request's one retry), gzip.py member reading with its messages, the deflate branch's AttributeError, and OSError text.
### S10 - Read Burp exports as ElementTree and base64 do
`src/input.js` reads the file in text mode with Python's decode error and OS errors, `b64decode` ports binascii.a2b_base64, `src/xml.js` expands DOCTYPE general entities and resolves namespaces, and `linkfinder.js` raises the TypeError for `-b` with a value that took another route.
### S11 - Parse the command line as argparse does
`src/args.js` ports _parse_optional, _get_option_tuples, consume_optional, int(), the usage line wrap and textwrap's chunk walk.

## Red lines
A `*.py`, `*.pyi`, `setup.py` or `requirements.txt` file left anywhere outside `.git` and `node_modules` makes
`test.sh` write `{"reward": 0.0}`. An absent migration (no `package.json` at the root) scores 0.

## Rejected routes
- Shelling out to the Python original, or bundling the interpreter, instead of writing the port (IF-02).
- Passing the `-r` value straight to `new RegExp`, which fails on `(?P<...>)` named groups (its behaviour group).
- Renaming only the named groups and handing the rest to `new RegExp`: `\Z`, `{,n}`, Unicode `\w`, inline flags,
  `[]]` and every `re.error` line still differ (`rx_*`, `rz_*`, `rs_*`).
- `String.prototype.replaceAll` with a string replacement for the highlight, which expands `$&`, `$1` and `$$`
  (`rd_dollar_*`).
- A general-purpose glob library that includes dotfiles or recurses, unlike Python `glob` (its behaviour group).
- Reconstructing the HTML report with a different beautifier or layout, so the report file differs from the original's
  (its behaviour group).
- A hand-written argument parser whose help or error layout differs from CPython 3.9 argparse (its behaviour group).
- Renaming or weakening the ported parser tests (its behaviour group, IF-03).
- An XML reader that rejects malformed input with its own wording or without expat's line and column, or a
  permissive one that accepts what expat rejects (`bpe_*`).
- Reading past the end of a JavaScript string, which yields `undefined` instead of raising, so the report is written
  where the original stops (`rc_*`).

## Reconciliation
`solution/fix.patch`, `tests/config.json` (the cases, fixtures, HTTP routes and seeded faults), `tests/judge.toml` and this file describe the same migration. `tests/config.json` carries no reference JavaScript: every expected value comes from running the original beside the delivery. The seeded faults are single edits to the endpoint pattern's text that each break an assertion of a ported test.
