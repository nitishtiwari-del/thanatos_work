# csvkit (JavaScript port)

csvkit's fourteen command line tools, ported from Python to JavaScript for
Node.js 22. The tools must behave exactly like csvkit 2.2.0 running on CPython
3.11 with agate 1.14.2 and its dependency tree, down to the bytes of standard
output, standard error and the exit status.

## Layout

- `bin/<tool>.js` — entry points declared in `package.json`'s `bin`.
- `lib/utilities/<tool>.js` — one module per tool, mirroring
  `csvkit/utilities/<tool>.py`.
- `lib/cli.js`, `lib/cleanup.js`, `lib/grep.js`, `lib/exceptions.js` — the
  shared csvkit layer.
- `lib/py/` — ports of the CPython behaviour the tools depend on: `csv`,
  `decimal`, `json`, `re`, `argparse`, `textwrap`, `codecs`, `strptime`,
  `datetime`, `warnings`, `%`-formatting, and the `bz2`/`xz` decompressors
  Node has no built-in for.
- `lib/agate/` — agate's types, type tester, table, aggregations and table
  printing, plus the `parsedatetime`, `isodate` and `pytimeparse` parsers its
  types use.
- `lib/babel.js` — Babel's locale parsing and `format_decimal`.
- `lib/excel/`, `lib/convert/`, `lib/sql/` — XLSX/XLS readers (with ZIP, XML
  and OLE2 readers), the fixed-width/GeoJSON/DBF converters, and the SQL DDL
  generation and SQLite execution.
- `lib/data/` — data extracted from the reference implementation: codec tables,
  Babel locale number symbols, SQL reserved words and Unicode character names.
- `test/**/*.test.js` — the upstream test suite ported to the Node.js test
  runner, with the original test names.

## Things that are easy to get wrong

- Python prints `True`/`False`, `None` and `Decimal`/float values differently
  from JavaScript. `lib/py/float.js` marks values that are Python floats so
  that JSON and CSV output keeps the `.0`.
- Warnings (duplicate or unnamed columns, sniffing failures, openpyxl
  extensions) go to standard error with CPython's formatting, including the
  source location of the library that raised them; `lib/py/warnings.js`
  reproduces that, and the locations live in `lib/agate/utils.js`.
- An agate table with no rows is falsy in Python, which is why `csvsql` writes
  nothing for an empty table.
- `csvjson`'s `--lat`/`--lon` pass `zero_based` itself as the column offset, so
  the offset is 0 by default.
- Standard input is a single stream: `csvstack` and `csvjoin` reopen it and
  must continue where the previous reader stopped.
- Text files are read with universal newlines, and csvkit's `LazyFile` drops
  NUL characters while iterating lines.

## Checking behaviour

The reference implementation is installed in `/opt/csvkit-venv`. To compare:

    diff <(/opt/csvkit-venv/bin/csvlook examples/dummy.csv) \
         <(node bin/csvlook.js examples/dummy.csv)

Run the test suite with `npm test`.
