# Notes for agents working on sqlfmt

sqlfmt is a SQL formatter for dbt projects. This repository used to hold a
Python package (`shandy-sqlfmt`, built on click); it is now a single Rust
package whose `sqlfmt` binary replaces that program, with the formatter behind
it as a library.

## Layout

- `src/lib.rs` — the library (crate name `sqlfmt`); `src/main.rs` — the binary.
- `src/rules/` — the lex rule sets (`main`, `jinja`, `clone`, `function`,
  `grant`, `pragma`, `warehouse`, `unsupported`), built once and sorted by
  priority; `src/actions.rs` — what a rule does when it matches.
- `src/analyzer.rs` — runs the rules over a source string and fills the node,
  comment and line buffers of a `query`.
- `src/node.rs` — the `NodeArena`. Nodes refer to each other and are mutated
  while a query is formatted, so they are owned by the arena and referred to by
  `NodeId`; anything that needs a node's properties takes `&NodeArena`.
- `src/query_formatter.rs` — splits (`splitter.rs`), formats jinja tags
  (`jinjafmt.rs`), dedents jinja blocks and merges (`merger.rs`, `segment.rs`,
  `operator_precedence.rs`).
- `src/api.rs`, `src/cache.rs`, `src/report.rs`, `src/diff.rs`,
  `src/config.rs`, `src/cli.rs` — file discovery, the per-user cache, reports,
  diffs, `pyproject.toml` configuration and the command line.
- `src/pyutil.rs`, `src/pyglob.rs`, `src/help.rs`, `src/diff.rs` — ports of the
  parts of Python's standard library and click that the output depends on:
  `str.splitlines`, `repr(bytes)`, Python slice indices, `glob.glob(recursive=True)`,
  click's help layout and `textwrap`, and `difflib`.

## Building and testing

- `cargo build --release --offline` (crates come from a vendored directory;
  there is no network).
- `cargo test --release` — the debug build of the regex engine is ~25x slower
  than the release one, so prefer `--release` for the whole suite. `make check`
  runs the linters and the tests.
- `make lint` — `cargo fmt --all -- --check` and
  `cargo clippy --all-targets -- -D warnings`; both must stay clean.
- The fixtures under `tests/data` are the specification for the formatter and
  are shared with the original Python test suite. `tests/formatting.rs` formats
  every one of them and compares the result with the expected output after the
  `)))))__SQLFMT_OUTPUT__(((((` sentinel.

## Behaviour contract

The Python program this replaced is the specification, down to its defects.
The following behaviours look like bugs but are deliberate; there are comments
at each site:

- When more than one file is formatted and `--single-process` is not set, the
  original hands the work to a process pool but passes it *every* path instead
  of only the cache misses, so files served from the cache are reported twice.
- Those worker processes have no standard input, so `sqlfmt - other.sql`
  formats an empty query for `-` and prints nothing to stdout.
- A file that cannot be decoded aborts the whole run with exit status 1,
  because the original reads the file outside the block that catches the errors
  it reports per file.
- The analyzer keeps its rule stack between parses, so a rule set that was
  pushed and never popped is still active when the safety check re-parses the
  formatted query; a rule of that set can then stop lexing at the top level,
  which the original turns into an uncaught exception (exit 1).
- A negative or very small `--line-length` makes the available width for
  wrapping a comment negative, which Python then uses as a slice index that
  counts back from the end of the text. `line_length` is therefore an `i64`.
- A config file can never set `SQL_EXTENSIONS`: the original lowercases the key
  before checking it against the field names, so the key is rejected.
- Errors the original raises and never catches (a bad config file, an unknown
  encoding, an internal assertion) exit with status 1 and print nothing to
  stdout; its traceback is not part of the contract, so this port prints a
  short message instead. Everything else that goes wrong in a file is reported
  per file and exits with status 2.

Other things that are easy to get wrong:

- Positions in error messages are **character** offsets, and lengths
  everywhere are character counts; the code works in byte offsets internally
  and converts with `pyutil::char_pos`.
- Python's `$` (without `re.MULTILINE`) also matches before a final newline, so
  the lex patterns use `rule::EOS` (`(?=\n?\z)`) instead of `$`.
- Reports sort paths the way Python sorts `pathlib.Path`: by the components of
  the path string, which puts absolute paths before `-` (stdin).
- Reading a file uses Python's universal newlines, so `\r\n` and `\r` become
  `\n` before anything else happens.
- The report is compared with stdout and stderr not attached to a terminal, and
  click strips ANSI codes in that case, so nothing is ever colorized.

## Out of scope

- The `jinjafmt` extra, which reformats the python code inside jinja tags with
  black. Tags are still normalized (`{{foo}}` becomes `{{ foo }}`), and
  `--no-jinjafmt` is accepted and does nothing. 18 fixtures have expected
  output that only black can produce; `tests/formatting.rs` lists them.
- The progress bar, the colors, and click's shell completion.
