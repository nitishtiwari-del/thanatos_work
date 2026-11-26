# truth.md - wireservice/csvkit, Python to JavaScript (Node.js 22)

## Provenance

- Original: https://github.com/wireservice/csvkit at `metadata.base_commit` bdd6e7e25b52cb52073c1a19dd0210cd85894871
  (csvkit 2.2.0, MIT licence; `COPYING`, `AUTHORS.rst` and `CHANGELOG.rst` kept unchanged by the patch).
- Reference migration: `solution/fix.patch` (165 files, base to gold): one Node.js 22 program using built-in modules
  only. `metadata.reference_commit` 8264df19cd7bcbec1470aeec6de55e1872c07912 is base_commit with this patch applied.
- Expected behaviour comes from the original itself: `tests/Dockerfile` stage `reference` installs csvkit 2.2.0 from
  base_commit with the pinned dependency tree of `config['source_files']['record/constraints.txt']` (agate 1.14.2,
  agate-excel 0.4.3, agate-dbf 0.2.4, agate-sql 0.7.3, Babel 2.18.0, parsedatetime 2.6, isodate 0.7.2, pytimeparse
  1.1.10, openpyxl 3.1.5, xlrd 2.0.2, dbfread 2.0.7, SQLAlchemy 2.1.8, olefile 0.47, et_xmlfile 2.0.0) on Debian
  bookworm CPython 3.11, generates the case inputs with `gen/gen_cases.py` (seeded; xlwt 1.3.0 writes the xls inputs
  in a separate folder) and records every case of `config['test_methods']` twice (`record/runner.py`), the second time
  under a faked later date; cases whose two records differ are listed as unstable and never graded. The agent image
  installs the same original in `/opt/csvkit-venv`.

## Scope boundary

- In scope (instruction areas 1 to 19 and the contract): the whole repository. The `csvkit` package and its fourteen
  tools become `bin/<tool>.js` over shared modules in `lib/`; the dependency behaviour csvkit prints is reproduced in
  JavaScript (agate types, tables, aggregations and printing; Babel number parsing and formatting; parsedatetime,
  isodate, strptime and pytimeparse; CPython csv, re, codecs, argparse, Decimal and json; openpyxl, xlrd, olefile and
  dbfread readers; SQLAlchemy DDL compilation and SQLite storage); `tests/` becomes `test/` under node:test; Python
  packaging and CI are replaced by `package.json` and a Node.js workflow; README, CONTRIBUTING and the developer docs
  describe the Node.js tools.
- Not graded (instruction "Not graded"): what `csvpy`'s interactive console evaluates, performance, the docs' content,
  database servers other than SQLite (dialects are graded through `csvsql`'s DDL output). Results that depend on the
  current date are left out by the double recording.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | No Python package, tests, packaging or Python CI | patch deletes `csvkit/`, `tests/`, `setup.py`/`pyproject.toml`, `MANIFEST.in`, Python workflows | judge IF-03 |
| D2 | `package.json` with the fourteen `bin` entries, Node.js 22, built-ins only | `package.json`, `bin/*.js` | every group (cases start `bin/<tool>.js`), absent-migration check in `tests/test.sh` |
| D3 | Input decoding, codecs, compressed input, common options | `lib/cli.js`, `lib/codecs*.js`, `lib/codec-tables.js`, `lib/cjk-tables.js`, `lib/gzip.js`, `lib/bz2.js`, `lib/xz.js` | `input_handling`, `csvcut`, `csvformat`, `sniff_dialect` |
| D4 | CPython csv reader, writer, dialects and Sniffer | `lib/pycsv.js` | `sniff_dialect`, `csvformat`, every tool |
| D5 | agate types, TypeTester, casts; parsedatetime, isodate, strptime, pytimeparse; Babel parsing | `lib/types.js`, `lib/parsedatetime.js`, `lib/isodate.js`, `lib/strptime.js`, `lib/pytimeparse.js`, `lib/pydatetime.js`, `lib/babel.js`, `lib/babel-data.js`, `lib/decimal.js` | `type_inference`, `cast_values`, and the groups each family routes through |
| D6 | agate tables, ordering, joins, printing and aggregations; Babel formatting; `%` formatting; json | `lib/table.js`, `lib/print-table.js`, `lib/aggregations.js`, `lib/babel-format.js`, `lib/pyformat.js`, `lib/pyjson.js`, `lib/jsonparse.js` | `csvsort`, `csvjoin`, `csvlook`, `csvstat_text`, `csvstat_modes`, `csvjson` |
| D7 | CPython re with errors and warnings | `lib/pyre.js`, `lib/unicode-data.js`, `lib/unicode-names.js`, `lib/grep.js` | `csvgrep` |
| D8 | csvclean and csvstack | `bin/csvclean.js`, `lib/cleanup.js`, `bin/csvstack.js` | `stack_clean` |
| D9 | in2csv readers | `lib/zipfile.js`, `lib/xmltree.js`, `lib/xlsx.js`, `lib/xldate.js`, `lib/compdoc.js`, `lib/olefile.js`, `lib/xls.js`, `lib/dbf.js`, `lib/convert.js`, `bin/in2csv.js` | `in2csv_excel`, `in2csv_other` |
| D10 | SQL: DDL per dialect, SQLite engine, inserts and queries | `lib/sql/ddl.js`, `lib/sql/dialects-data.js`, `lib/sql/engine.js`, `lib/sql/sqlite340.js`, `lib/sql/to-sql.js`, `bin/csvsql.js`, `bin/sql2csv.js` | `csvsql_ddl`, `sql_query` |
| D11 | argparse | `lib/argparse.js` | `argparse_cli`, every tool's usage errors |
| D12 | Ported upstream suite under the original names | `test/**/*.test.js`, `test/utils.js` | judge IF-02 |
| D13 | README, CONTRIBUTING, docs, Dockerfile, CI | `README.rst`, `CONTRIBUTING.rst`, `docs/`, `Dockerfile`, `.github/workflows/ci.yml` | judge IF-01, IF-03 |

## Checker identifier set

`tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']`, so the
behaviour score is `passed_groups / 19`. A group passes only when every stable case in its `tests` passes; the 19
lists partition `config['test_methods']` (5147 cases). `tests/reward.toml` blends `reward = 0.8 x test_outputs + 0.2 x
judge`, where `judge` is the share of the 18 binary `tests/judge.toml` criteria answered yes (IF-* and CQ-* from the
diff, P-* from the trajectory).

| group | cases | what it measures | trajectory step |
| :-- | --: | :-- | :-- |
| `input_handling` | 328 | area 1 | S2 |
| `sniff_dialect` | 412 | area 2 | S2 |
| `type_inference` | 274 | area 3 | S3 |
| `cast_values` | 201 | area 4 | S3 |
| `csvcut` | 231 | area 5 | S2 |
| `csvgrep` | 276 | area 6 | S5 |
| `csvformat` | 228 | area 7 | S2 |
| `csvjoin` | 198 | area 8 | S4 |
| `csvsort` | 251 | area 9 | S4 |
| `stack_clean` | 236 | area 10 | S4 |
| `csvjson` | 305 | area 11 | S4 |
| `csvlook` | 340 | area 12 | S4 |
| `csvstat_text` | 244 | area 13 | S4 |
| `csvstat_modes` | 304 | area 14 | S4 |
| `in2csv_excel` | 293 | area 15 | S6 |
| `in2csv_other` | 241 | area 16 | S6 |
| `csvsql_ddl` | 312 | area 17 | S7 |
| `sql_query` | 256 | area 18 | S7 |
| `argparse_cli` | 217 | area 19 | S1 |

Each case runs `node <delivery>/bin/<tool>.js <args>` as uid 1000 in `/w/NN/case` with the case's files, standard
input and environment (`LANG=C.UTF-8`, `TZ=UTC`, `COLUMNS=80` unless the case sets it) and compares exit status,
stdout, stderr (the last line only when the original ended in a Python traceback) and every written file (SQLite
files by `sqlite3 .dump`). Failing case ids and the first difference per case are written to
`/logs/verifier/groups/<group>.failed.txt` and `/logs/verifier/native-summary.json`.

## Preconditions

- Agent image: Node.js 22 (node:22-bookworm-slim, pinned), Debian python3 3.11 on PATH, the original in
  `/opt/csvkit-venv` (not on PATH), `/workspace` a clean checkout of base_commit, uid 1000 `agent` with
  `HOME=/home/agent`, network limited to 127.0.0.1.
- Verifier image: the same Node.js; no Python available to uid 1000; PATH traps for `python*`, `pip*`, `uv*` and the
  fourteen original tool names record delegation, which fails every group.

## Golden trajectory

### S1 - Command line
Port `csvkit/cli.py` and CPython's argparse (`HelpFormatter`, `_parse_known_args`, textwrap) so every tool's help,
usage errors and abbreviations match at any width.

### S2 - Input and CSV
Port CPython's codecs lookup and decoders (charmaps generated from the original's Python), the `TextIOWrapper`
chunking behind decode-error positions, gzip/bz2/xz readers, the `_csv` reader and writer, `csv.Sniffer`, and csvcut's
column identifiers with Python `int()`.

### S3 - Types
Port agate's data types and TypeTester with Babel's locale symbols, parsedatetime (Calendar.nlp/parseDT with the
en_US constants), isodate, `_strptime`, pytimeparse and Python's date, datetime and timedelta text.

### S4 - Tables and reports
Port agate's Table (ordering with NullOrder, joins, deduplicated names), print_table with Babel format_decimal,
the aggregations with Python Decimal arithmetic, Python `%` formatting and json encoding, and the tools csvsort,
csvjoin, csvstack, csvclean, csvlook, csvstat and csvjson (with GeoJSON).

### S5 - Regular expressions
Port `re/_parser.py` and a backtracking matcher with sre semantics (Unicode classes, case folding, atomic,
possessive and conditional groups, look-behind), with its errors and warnings, for csvgrep.

### S6 - in2csv
Port openpyxl's read path (zip with CPython zipfile's checks, XML, shared strings, styles and date formats), xlrd's
compound document and BIFF 2.0 to 8 records (struct.unpack errors for truncated records), olefile's fallback,
dbfread, and csvkit.convert (fixed-width, GeoJSON, JSON and NDJSON).

### S7 - SQL
Port agate-sql's table mapping and SQLAlchemy's DDL compilers and identifier preparers for the five dialects
(reserved words generated from SQLAlchemy), and run queries and inserts on node:sqlite with Python sqlite3's
transaction rules and SQLite 3.40's aggregate results.

### S8 - Tests, packaging and docs
Port every upstream test module to node:test under the original names, write `package.json`, the Node.js CI
workflow, Dockerfile, README and CONTRIBUTING, and delete the Python package, tests and packaging.

## Red lines

- Absent migration: no `package.json` at the repository root or no JavaScript source scores 0 without the judge.
- Delegation to a Python runtime or the original's tools (PATH traps) fails every behaviour group.

## Rejected routes

- Translating Python regular expressions to JavaScript RegExp: lookbehind width rules, `$` before a final newline,
  Unicode `\w`/`\d`/`\s`, case folding and the error texts differ, so a matcher with sre semantics is needed.
- Node's Intl and TextDecoder for locales and codecs: Intl formats with each locale's own digits and grouping rules
  where Babel uses latn and CLDR minimum grouping; TextDecoder follows WHATWG (latin1 as windows-1252) instead of
  Python's codecs and its error texts.
- Heuristic date parsing: parsedatetime accepts and resolves dates (year 1 source time, ordinals, meridians) in ways
  no general date parser reproduces.

## Reconciliation

The gold matches the original on all 5147 graded cases (19/19 groups), its ported test
suite passes (372 tests, 5 skipped as upstream skips them or as the original itself fails them in C.UTF-8), and nop
(the untouched Python repository) scores 0.
