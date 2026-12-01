# Repository notes

This repository is the Rust port of the JavaScript [jsdiff](https://github.com/kpdecker/jsdiff)
9.0.0: a library crate plus the `jsdiff` command, which answers JSON-lines requests (see
`README.md` and `src/cli.rs`).

## What the port has to match

The behaviour of the JavaScript original, including its defects, is the contract. The library is
therefore written against JavaScript semantics rather than Rust's:

* `src/js/` holds that layer: `JsStr` (UTF-16 code units, lone surrogates kept, `trim`,
  `toLowerCase`), `number` (`ToNumber`, `Math.min`/`Math.max` with NaN, `Number::toString`),
  `value` (JavaScript values and objects, array-index keys first in enumeration), `json`
  (`JSON.parse` with the engine's `SyntaxError` wording, `JSON.stringify`) and `error`
  (`name`/`message` pairs).
* `src/options.rs` keeps option values as JavaScript values, because the library tests them for
  truthiness, compares them with `== null` and converts them with `ToNumber`.
* Patch members and hunk members are kept in insertion order (`src/patch/mod.rs`), because the
  command's JSON output follows the key order of the JavaScript objects; `reversePatch` builds its
  hunks with `oldLines` before `oldStart`, hence `HunkKeyOrder`.
* The diff engine (`src/diff/base.rs`) is a close translation: which equally short edit script it
  finds depends on the order it extends paths in, its tie-breaking and its pruning of diagonals.

## Things that were easy to get wrong

* `String.prototype.split` with a regular expression keeps the separators and scans positions left
  to right, so `"a\r\nb".split(/(\n|\r\n)/)` yields `["a", "\r\n", "b"]`.
* `JSON.parse` error messages name a window of ten code units around the offending character,
  quote the whole input when it is at most twenty units long, and name the token as a string or a
  number when a keyword scan fails on one; `undefined`, `NaN` and `Infinity` as the whole input
  get their own message.
* `JSON.stringify` escapes lone surrogates but leaves U+2028 and U+2029 raw, and leaves
  `undefined` members out of objects.
* `diffArrays` with `ignoreCase` calls `toLowerCase` on items that need not be strings, which is a
  `TypeError` whose message names `left` or `right`.
* `canonicalize` assigns to `__proto__`, which sets a prototype instead of creating an own
  property, so that member disappears from the output.
* `applyPatch` reads `patch.hunks` even when there is no patch, which is the `TypeError` an empty
  array of patches produces.
* A deeply nested value makes the engine throw `RangeError: Maximum call stack size exceeded`
  (its JSON parser does not recurse, but `canonicalize` and `JSON.stringify` do), so the walks
  over values here give up at the same depth rather than overrunning the stack; see
  `MAX_VALUE_DEPTH` and `MAX_PARSE_DEPTH` in `src/js/json.rs`.

## Working here

* `cargo build`, `cargo test`, `cargo fmt --all`, `cargo clippy --all-targets`; no dependencies,
  everything offline.
* Tests live in `tests/`, with helpers in `tests/support/mod.rs`; they are ports of the original's
  mocha tests plus tests for the command and the JavaScript semantics.
