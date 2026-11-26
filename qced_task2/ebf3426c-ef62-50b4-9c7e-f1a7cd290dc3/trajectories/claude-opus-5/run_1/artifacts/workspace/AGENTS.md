# Repository notes

This repository holds a Rust implementation of the `sqlite-utils` command line
tool. It began as the Python project of the same name (version 3.39.1) and the
Python package, its packaging and its test suite have been removed; the Sphinx
documentation under `docs/` still describes the original and has not been
rewritten.

## Layout

    src/main.rs           entry point and the top-level command group
    src/cli/              Click-compatible argument parsing and help rendering
      spec.rs             option/argument descriptions and the help formatter
      specs.rs            the declarations for every command
      parse.rs            the parser and parameter processing
      difflib.rs          `difflib.get_close_matches`, for "did you mean"
    src/commands/         one module per group of commands
    src/db/               the SQLite layer ported from `sqlite_utils.db`
    src/input/            CSV/TSV/JSON readers, the CSV sniffer, type detection
    src/output/           JSON, CSV and `tabulate` rendering
    src/json.rs           a `json` module clone: parser, errors, serialiser
    src/pyfloat.rs        CPython's `repr()` for floats
    src/pywrap.rs         the `textwrap` and `click.formatting` algorithms
    tests/                end-to-end tests that run the built binary

## Behaviour

The tool is a byte-for-byte port, so a number of modules exist only to
reproduce the behaviour of a Python library:

* Help pages, usage lines and usage errors come out of `src/cli`, which follows
  Click 8.4's `HelpFormatter`, `OptionParser` and exception classes. The
  formatting width is 78 columns.
* JSON is parsed and written by `src/json.rs`, which reproduces CPython's
  `json` error messages and its `ensure_ascii` escaping. Floats use
  `src/pyfloat.rs`.
* `--fmt` is implemented in `src/output/tabulate.rs`, a port of `tabulate`
  0.10.0 including its column type detection, decimal alignment, multiline
  rows and the special cases for `pretty` and `colon_grid`.
* CSV reading follows Python's `csv` module rather than the usual conventions:
  blank lines produce empty rows, quote characters in the middle of unquoted
  fields are literal, and `--sniff` uses a port of `csv.Sniffer`.
* `dump` is a port of CPython's `sqlite3.Connection.iterdump`.
* Several oddities of the original are deliberately preserved, and are marked
  with comments where they appear: `search` prints an error message with a
  missing closing quote, `analyze-tables` renders a null value as the string
  `"None"`, `query --raw-lines` emits all binary values before all text ones,
  and `insert` writes an empty line in place of a progress bar.

## Out of scope

The Python library API is not ported, and neither is anything that needs a
Python interpreter or a loadable extension at run time: the `convert`,
`install`, `uninstall`, `add-geometry-column` and `create-spatial-index`
commands and the `--convert`, `--import`, `--functions`, `--load-extension`
and `--init-spatialite` options. Their help pages are still produced exactly
as the original's; invoking them reports an error. `src/commands/unsupported.rs`
holds those stubs, and keeps the checks the original performs before it reaches
the unsupported work.

## Development

    cargo build --release
    cargo test

`cargo test` builds the binary and runs it from a temporary directory, so the
tests cover the real command line. The `Justfile` wraps the usual commands.
