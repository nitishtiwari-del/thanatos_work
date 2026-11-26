# picomatch

A Rust port of the JavaScript glob matcher `micromatch/picomatch` (4.0.7). The crate builds a
library and a `picomatch` command that answers JSON lines requests.

## Layout

| Path | What it holds |
| --- | --- |
| `src/constants.rs` | the regular expression fragments a glob compiles to, for posix and windows |
| `src/utils.rs` | the string helpers the scanner, the parser and the matcher share |
| `src/scan.rs` | `scan`: where the leading non glob part of a glob ends |
| `src/parse.rs` | the glob parser, its tokens and the fast paths |
| `src/matcher.rs` | matchers, `test`, `matchBase`, `makeRe`, `compileRe`, `toRegex` |
| `src/options.rs` | the options, with the values they were given |
| `src/error.rs` | the errors, with the names the runtime gives them |
| `src/js/` | JavaScript strings (UTF-16), values, `JSON.parse`, `JSON.stringify`, number printing |
| `src/regex/` | regular expressions of the dialect of `RegExp` without the `u` flag |
| `src/main.rs` | the command: one JSON request per line in, one response per line out |
| `tests/` | the JavaScript test suite, ported; `tests/support` holds the helpers |

## What the port has to keep

The library is written against JavaScript, and the command is compared against the JavaScript
original byte for byte, so the port keeps the semantics of the runtime, not only of the library:

* **Strings are UTF-16.** `JsString` is a `Vec<u16>`; lone surrogates survive, and `?`, `[^/]`,
  lengths and indices count code units. `trim` strips the JavaScript white space set, the default
  `sort` compares code units, and `for..of` walks code points (`JsString::code_points`).
* **Counters may go negative.** `state.parens` and friends are `isize`: the parser decrements them
  even when nothing is open, and the command prints the result.
* **`slice(0, -0)` is the empty string.** `JsString::slice_neg_end` keeps that quirk, which the
  parser leans on whenever a token's output is empty.
* **`undefined` is not `null`.** `Value::Undefined` is dropped from an object and printed as `null`
  inside an array, the way `JSON.stringify` does; a `match` of `undefined` is an absent member.
* **Option values keep their type.** The library tests some options with `=== true` (`Value::is_true`)
  and others for truthiness (`Value::truthy`); both have to stay where the original used them.
* **The scanner's `advance()` does not always read.** `advance()` moves on and answers the code unit
  it lands on; only `code = advance()` keeps it. The bracket loop reads into its own variable, and
  the backslash branches of the inner loops throw the answer away, so `code` still holds the
  character the loop entered on when the loop ends. `Cursor::advance` and `Cursor::read` are the two
  halves of that, and the token the scan answers depends on it.
* **A code unit of zero is falsy.** The inner loops of the scanner stop at a NUL character.
* **The regular expressions are JavaScript's.** `src/regex` implements the pattern grammar without
  the `u` flag, Annex B included (legacy octal escapes, `\c` as a literal backslash, `]` and `{` as
  literal characters, quantified lookaheads), the backtracking order of the specification
  (capture reset per repetition, the empty repetition rule, lookbehind matching backwards) and
  `Canonicalize` for `i`. A pattern the dialect rejects answers `/$^/`, as `toRegex` does.

## Where the matcher spends its time

Two things keep the matcher out of exponential backtracking, which the original gets from V8:

* every node knows the least width it can match (`parser::min_width`), and the matcher refuses a
  node as soon as what is left of the input is shorter than the node and its continuation together;
* a repetition of a one code unit wide atom, or of a back reference, counts its repetitions instead
  of recursing over them (`Matcher::repeat_fixed`).

The command serves its requests on a thread with a large stack: a pattern may still be 64k long, and
the matcher recurses once per term of a sequence.

## Testing

* `cargo test` runs the ported suite: about 2000 tests, 8400 assertions from `test/*.js` of the
  JavaScript library, plus the API tests in `tests/api.rs` and the command tests in
  `tests/command.rs`.
* `cargo fmt --check` and `cargo clippy --all-targets` have to stay clean.
* The port was compared against the JavaScript original with about 95000 generated requests
  (every operation, every option, random globs, random regular expression sources, the whole
  JavaScript test suite). Only the `u` and `v` flags are knowingly left out.
