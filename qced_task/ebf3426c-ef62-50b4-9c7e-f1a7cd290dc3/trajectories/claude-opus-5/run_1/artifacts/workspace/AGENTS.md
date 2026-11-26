# Repository notes

`sqlite-utils` is a command-line tool for manipulating SQLite databases. This
repository holds a Rust port of the tool as released in version 3.39.1 of the
Python project; the Python library API is not part of the port.

## Layout

* `src/main.rs` - entry point: group level parsing, command dispatch, exit codes.
* `src/cli/` - a small re-implementation of the parts of Click the original is
  built from: `spec.rs` (commands, options, arguments and their metavars),
  `parse.rs` (Click's option parser and its error messages), `help.rs`
  (Click's `HelpFormatter`).
* `src/commands/` - one module per group of commands plus `specs.rs`, which
  declares every command, argument and option. The help pages are rendered
  from those declarations.
* `src/db/` - the SQLite layer ported from `sqlite_utils/db.py`: `mod.rs`
  (connection, introspection, `iterdump`), `table.rs` (create, insert,
  transform), `value.rs` (value model and type guessing), `bm25.rs` (the
  `rank_bm25()` function FTS4 search orders by).
* `src/output/` - result rendering: `json.rs` (Python compatible
  `json.dumps`), `rows.rs` (the JSON/CSV/table output paths), `tabulate.rs`
  (a port of the `tabulate` package).
* `src/pycsv.rs`, `src/pyjson.rs`, `src/pytext/` - ports of the Python
  standard library behaviour the output depends on: the `csv` reader, writer
  and `Sniffer`, the `json` parser and its error messages, `textwrap`,
  `difflib.get_close_matches` and `repr()` of strings.
* `tests/` - integration tests that run the built binary and compare its bytes.

## Things that are easy to get wrong

* Python's `csv` writer terminates rows with `\r\n` and writes a lone empty
  field as `""`.
* `json.dumps` escapes non-ASCII (`ensure_ascii=True`) and separates items
  with `", "` and `": "`. Floats use Python's `repr`, which switches to
  exponential notation outside `1e-4 .. 1e16` and pads the exponent to two
  digits. `tabulate` instead formats floats with `format(value, "g")`.
* `wcwidth` is not installed for the original program, so `tabulate` measures
  widths in code points.
* Reading input from a file (rather than standard input) prints one empty line,
  because Click renders the label of a hidden progress bar. `--silent` skips it.
* `db[name]` dispatches on whether the name belongs to a view, which is why
  `drop-table` can drop a view and `drop-view` can drop a table.
* `cursor.rowcount` is only set for INSERT/UPDATE/DELETE/REPLACE, so anything
  else reports `-1` rows affected.
* Command lines where the original dies with a Python traceback are out of
  scope; the error messages for those do not have to match.

## Development

`cargo build`, `cargo test`. The `Justfile` wraps the common tasks. Everything
works offline with the vendored crates (`CARGO_HOME=/opt/cargo-home`).
