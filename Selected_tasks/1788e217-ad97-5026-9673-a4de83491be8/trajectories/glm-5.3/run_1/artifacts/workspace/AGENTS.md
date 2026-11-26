# Picomatch (Rust port)

A byte-exact Rust port of the [picomatch](https://github.com/micromatch/picomatch)
JavaScript glob matcher (v4.0.7 at the migration base commit), as a library plus
the `picomatch` JSON-lines command.

## Layout

- `src/glob/` — the port of `lib/`: `scan.rs` (`lib/scan.js`), `parse.rs`
  (`lib/parse.js`), `picomatch.rs` (`lib/picomatch.js`), `constants.rs`,
  `utils.rs`, `options.rs` (JavaScript option values with JS truthiness),
  `errors.rs` (the errors the library throws, with their `name`s).
- `src/regex/` — a backtracking regular expression engine that reproduces
  ECMAScript's `RegExp` without the `u`/`v` flags: UTF-16 code units, Annex B
  syntax, lookbehind (right-to-left), capture clearing, the empty-loop rule,
  `lastIndex` (`g`/`y`), and case folding for `i`.
- `src/js/` — JavaScript semantics: `string.rs` (`JString`, UTF-16),
  `value.rs` (`Value`, JSON values plus `undefined`), `number.rs`
  (`Number::toString`), `json.rs` (`JSON.parse` with Node 22's exact
  `SyntaxError` messages, and `JSON.stringify`).
- `src/cli.rs` — the command's front end (request handling, options mapping,
  error responses, usage text, exit statuses).
- `tests/` — the ported JavaScript test suite: `matching.rs` (generated
  tables), `scan.rs`, `parse.rs`, `match_lists.rs`, `hand_ported.rs` (assertions
  the fixture extractor could not translate), `cli.rs` (the protocol),
  `support.rs` (the shared harness), and `src/tests_regex.rs` (engine tests).

## Commands

```sh
cargo build --release --offline   # no dependencies; no network needed
cargo test --offline              # the whole suite
cargo fmt --all --check
cargo clippy --offline --all-targets
```

The command reads one JSON request per line on standard input and writes one
JSON response per line; see `README.md` for the protocol.

## Behavioural gotchas

The reference (`/opt/reference/bin/picomatch`, Node 22 under it) is the
specification; differential testing against it is the way to check a change.

- Strings are UTF-16 code units: `?` and `[^/]` match lone surrogates, and
  lengths and capture indices count units.
- Options keep their JavaScript values: the library tests some with `=== true`
  and others for truthiness (`src/glob/options.rs`).
- A pattern the runtime's `RegExp` rejects falls back to `/$^/` (never
  matches) unless `options.debug` is `true`.
- `toRegex` hands the `flags` option to `RegExp` as it is; `u` and `v` are not
  graded.
- `expandRange` is called as `options.expandRange(...args, options)`: a brace
  range with fewer than two collected values passes the options object to the
  expansion, which stringifies to `[object Object]`.
- A brace without a comma and without a range is not an expansion: the parser
  rewinds the output and emits the braces as literals (`\{`, `\}`).
- Single-argument calls and empty-string inputs have their own paths
  (`picomatch.test` answers `{isMatch:false, output:''}` for an empty input).
- `parse.js` mutates token objects through live references (`braces`,
  `extglobs`); the port's token arena is indexed by the parser's `live` count,
  not by `tokens.len()`.
- Group nesting has no depth limit: the runtime's regular expression parser is
  iterative, so the command runs on a thread with a large stack and the port's
  regex parser only carries a crash guard (`MAX_DEPTH`) far above the nesting a
  pattern of the library's `maxLength` (65536 code units) can hold.
- The runtime's own backtracking stack overflow (`Stack overflow`, thrown as
  `SyntaxError` when a match runs) is not reproduced: it shows up only for
  patterns with thousands of capture groups, where the threshold depends on the
  native stack.

## Differential testing

The corpora that found the port's bugs live in `/tmp`; generate requests with
Python (write lone surrogates with `ensure_ascii=True`), run both binaries on
the same file and `cmp` stdout, stderr and the exit status. `bash
/tmp/checkall.sh` runs every corpus; the reference is `/opt/reference/bin/picomatch`.
