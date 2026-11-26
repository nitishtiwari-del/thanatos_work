# Migrate csvkit from Python to JavaScript

`/workspace` holds `wireservice/csvkit` 2.2.0 (base commit bdd6e7e): fourteen command line tools for CSV and tabular
files (`csvclean`, `csvcut`, `csvformat`, `csvgrep`, `csvjoin`, `csvjson`, `csvlook`, `csvpy`, `csvsort`, `csvsql`,
`csvstack`, `csvstat`, `in2csv`, `sql2csv`), the shared `csvkit` modules, the man pages, the test suite and the Python
packaging. Rewrite the whole repository as one JavaScript program for Node.js 22 that behaves exactly like the
original, including its errors and output formatting, then remove the Python code and tooling.

## The reference
csvkit's own code is a thin layer: most of what it prints comes from the libraries it is built on. The reference is
the original as installed in `/opt/csvkit-venv` on CPython 3.11 with its pinned dependency tree (agate, agate-excel,
agate-dbf, agate-sql, Babel, parsedatetime, isodate, pytimeparse, python-slugify, leather, openpyxl, xlrd, dbfread,
SQLAlchemy, olefile, et_xmlfile; `/opt/csvkit-venv/bin/pip freeze` lists the versions), with CPython's own `csv`,
`decimal`, `json`, `re`, `codecs`, `argparse`, `gzip`, `bz2`, `lzma` and `sqlite3`. Its tools run as
`/opt/csvkit-venv/bin/<tool>`; the dependency sources are in `/opt/csvkit-venv/lib/python3.11/site-packages/` and the
standard library in `/usr/lib/python3.11/`. Wherever the output depends on those libraries or on Python's semantics,
the JavaScript code reproduces them, not JavaScript's own behaviour. Use Node.js 22 and its built-in modules only
(no npm packages; `node:zlib` and `node:sqlite` are available). Everything is offline.

## Contract
- `package.json` at the repository root declares `"bin"` with the fourteen tool names, each pointing at
  `bin/<tool>.js`. Graded runs start `node <repo>/bin/<tool>.js <args>` in a case folder, as uid 1000, without a
  terminal, offline, with `LANG=C.UTF-8`, `TZ=UTC` and `COLUMNS=80` unless a case sets another width.
- Every option of every tool keeps its spelling, short form, default and meaning: the migration must preserve the
  original's behavior. There is no build step; the tools run directly with `node`.
- The upstream tests under `tests/` are ported to the Node.js test runner (`test/**/*.test.js`) under their original
  test names with their assertions, and `npm test` runs them and passes (a test the original itself fails in this
  environment may be skipped with that reason).
- Remove `setup.py`, `setup.cfg`, `MANIFEST.in`, the Python sources and tests, and the Python CI;
  `.github/workflows` runs the Node.js suite. Keep `COPYING`, `AUTHORS.rst`, `CHANGELOG.rst`, the docs (their Sphinx
  configuration may stay) and the man pages; `README.rst` and the `Dockerfile` describe and run the Node.js tools.

## How behaviour is compared
Each case runs one tool of the delivery and of the original with the same arguments, standard input and case-folder
files, and compares the exit status, standard output and standard error byte for byte, and every file the tool writes
(a SQLite database by its `sqlite3 .dump` text). When the original ends in an uncaught Python exception, standard
error is compared by the traceback's last line only (for example `KeyError: 'Worksheet 0 does not exist.'`).
For `csvpy`, its errors, help and what it prints when standard input ends at once (banner, prompt, exit message)
are compared; what its interactive console evaluates is not. Results that depend on the current
date are not compared.

## Behaviour areas
Each area is graded over many generated inputs and must match the original across its whole range.
1. Input: any codec name or alias Python 3.11 knows for `-e` (decoded exactly as Python decodes it, and its errors),
   byte order marks, `.gz`, `.bz2` and `.xz` input (multi-member and every `xz` check type), standard input, `-K`,
   `-H`, `-z`, `-S`, `-l`, `--zero`, `--add-bom`, `-v`, null bytes, line endings and malformed quoting.
2. Dialect sniffing as `csv.Sniffer` does it (`-y` with any limit, including `0` and `-1`), on files and standard
   input in any encoding and locale, and the CSV reader for every delimiter, quote, quoting, escape and double-quote
   setting.
3. Type inference as agate 1.14.2 does it: Boolean, Number (Babel 2.18 number parsing for every `--locale` Babel
   knows, including grouping and decimal symbols, currency and percent signs and non-Latin digits), TimeDelta
   (pytimeparse spellings), Date and DateTime (parsedatetime 2.6 with agate's acceptance rules, isodate, or Python
   `strptime` for every directive with `--date-format` and `--datetime-format`), Text; with `--no-leading-zeroes`,
   `--blanks`, `--null-value` and `-I`.
4. Cast values written back out (`csvsort`, `csvjoin`, `in2csv`): numbers as Python `Decimal` prints them, dates and
   datetimes by `isoformat()`, durations as Python `timedelta` prints them, booleans and nulls.
5. `csvcut` column identifiers (names, indices read with Python `int()`, ranges with `-` or `:`, `-C`, `-x`, `-n`,
   `--zero`), on input in any codec, and their errors.
6. `csvgrep` `-c`, `-m`, `-r`, `-f`, `-i`, `-a`; `-r` patterns are compiled and searched exactly as CPython 3.11's
   `re` does (its whole syntax and Unicode semantics, flags, look-arounds, possessive quantifiers, atomic and
   conditional groups, `\N{...}`), with the `re.error` message and position for an invalid pattern and the warnings
   it prints.
7. `csvformat` output dialects (`-D`, `-T`, `-A`, `-Q`, `-U 0..3`, `-B`, `-P`, `-E`, `-M`, `-S`) as CPython's csv
   writer applies them (including the floats a `-u 2` reader makes), on input in any codec, with the errors for
   invalid dialect values.
8. `csvjoin` inner, `--left`, `--right` and `--outer` joins on inferred key values of every type, several files, and
   the naming of repeated columns.
9. `csvsort`: values of every type ordered as Python compares them (text by code point, `-i` by `str.upper()`),
   nulls, `-r` stability, `-c` lists.
10. `csvstack` (`-g`, `-n`, `--filenames`, differing headers) and `csvclean` (every option, its error rows and
    `--header-normalize-space` by Python's notion of whitespace).
11. `csvjson` (records, `-i`, `-k`, `--stream`, `-I`) and GeoJSON output (`--lat`, `--lon`, `--type`, `--geometry`,
    `--crs`, `--no-bbox`); every number, string, date and key exactly as Python's `json` module writes agate's
    values, and its errors.
12. `csvlook` (layout, widths by Python string length, values of every type, number formatting by Babel per
    locale, `--max-rows`, `--max-columns`, `--max-column-width`, `--max-precision`, `--no-number-ellipsis`).
13. `csvstat` text report for columns of every type, with `-c`, `-L`, `-I`, `--freq-count`, `-G` and
    `--decimal-format` (any Python `%` format, and its errors), using Python `Decimal` arithmetic and equality.
14. `csvstat` `--csv`, `--json` (with `-i`) and every single statistic, for columns of every type.
15. `in2csv` from xlsx (openpyxl 3.1.5: number formats deciding dates and times, the 1900 and 1904 epochs, booleans,
    errors, shared and inline strings, cached formula values, sheet dimensions) and xls (xlrd 2.0.2), with
    `--sheet`, `-n`, `--write-sheets`, `--use-sheet-names`, `--reset-dimensions`, `--encoding-xls`, `-K`, `-H`,
    `-I`, the inference options and their errors.
16. `in2csv` from json (with `-k`), ndjson, geojson, dbf (dbfread field types and code pages), fixed-width
    (`--schema`) and csv.
17. `csvsql` DDL exactly as SQLAlchemy 2.1.8 compiles it for each dialect `-i` accepts, for columns of every
    inferred type, with `--tables`, `--no-constraints`, `--unique-constraint`, `--db-schema`, `--min-col-len`,
    `--col-len-multiplier`, `-I`, the inference options, identifier quoting per dialect and the option errors.
18. `csvsql --query` (results written back as CSV), `--insert` into SQLite (values of every type stored as
    SQLAlchemy stores them) with `--no-create`, `--create-if-not-exists`, `--overwrite`, `--prefix`, `--tables`,
    `--chunk-size`, `--before-insert`, `--after-insert`, and `sql2csv` (`--db`, `--query`, a query file, `-H`, `-e`,
    `-l`), with the original's SQLite 3.40 results and SQLAlchemy's error texts.
19. The command line as CPython 3.11's `argparse` handles it for every tool: help at any terminal width, usage
    errors, abbreviations of every long option, `--version`, `int()` argument spellings.

## Not graded
What `csvpy`'s interactive console evaluates, performance, the docs' content, and connecting to database servers other than SQLite
(the instruction's dialects are graded through `csvsql`'s DDL output only).

## Working within your context
Your session has a context of about one million tokens and no summarisation, and a port this size fills it with its
own reading and writing. Read each original file once, in ranges where it is long, and only the parts you port;
write each file once, then change it with small edits. Keep command output short: `node --test 2>&1 | tail -20`,
diff the original's and your output with `diff <(/opt/csvkit-venv/bin/csvlook f.csv) <(node bin/csvlook.js f.csv) |
head`, and run many comparisons from one script that prints only mismatches. The ported upstream tests are required;
other unit tests of your own are optional.

## Scoring
- Behaviour: passed groups / 19, equal weight; a group passes only when every one of its cases matches the original.
- LLM judge: 18 binary criteria (instruction following, code quality, process): completeness, removal of the Python
  code and tooling, the ported tests, code quality, and how the work was done.
- reward = 0.8 x behaviour + 0.2 x judge.
- An unchanged repository or one without `package.json` and JavaScript source scores 0. Handing work to a Python
  runtime or to the original's tools fails every behaviour group. Infrastructure failures are verifier errors, not
  scores.
