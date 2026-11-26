# Repository notes

This repository is a Rust port of the Go implementation of Jsonnet.  The
observable behaviour of the `jsonnet` and `jsonnetfmt` commands, down to error
messages and stack traces, is the contract: change it only deliberately.

## Layout

| Path | Contents |
| --- | --- |
| `src/ast` | AST nodes, fodder (comments and whitespace), locations, precedence |
| `src/parser` | Lexer, parser, string escaping, context annotation |
| `src/program` | Desugaring and static analysis (free variables) |
| `src/interpreter.rs` | Evaluation, manifestation, the call stack |
| `src/value.rs` | Values, thunks, environments, the object model |
| `src/builtins` | Natively implemented standard library, including manifestation |
| `src/std.jsonnet` | The part of the standard library written in Jsonnet |
| `src/formatter` | The formatter passes and the unparser |
| `src/gofmt.rs`, `src/gomath.rs`, `src/gopath.rs`, `src/json.rs`, `src/yaml.rs` | Behaviour the original inherited from the Go standard library |
| `tests` | The golden suites: `testdata` and `formatter/testdata` |

## Things that are easy to get wrong

* Locations are byte offsets; code excerpts in error messages are assembled
  from bytes, and the formatter's column counter counts bytes too.
* `src/std.jsonnet` refers to itself both through `self` (`local std = self`)
  and through the `$std` variable that desugaring introduces, so the builtins
  have to be visible through both.
* Number printing is not Rust's: JSON manifestation uses `%.0f`/`%.17g` and
  `std.manifestJsonEx` uses the shortest representation without an exponent.
  Use `src/gofmt.rs` rather than `format!`.
* `std.pow`, `std.exp` and `std.log` must agree with Go's implementations bit
  for bit, which the platform's libm does not; use `src/gomath.rs`.
* Desugaring is not idempotent, and some replacements have to be desugared
  again while others must not be; see the `Replacement` type.
* The formatter is driven by fodder, which has invariants (see
  `src/ast/fodder.rs`); use the helpers instead of pushing elements.

## Checks

```bash
cargo build --release   # must produce target/release/{jsonnet,jsonnetfmt}
cargo test
cargo fmt --all --check
cargo clippy --all-targets
```

Deeply nested programs need a large stack, so the commands and the tests run
their work on a thread with an explicit stack size.

Two checks beyond the test suite are worth repeating after touching the
formatter, because the golden suite for it is small:

* `jsonnetfmt src/std.jsonnet` differs from its input only where the input is
  not in canonical form (a missing trailing comma, spaces around an operator,
  trailing whitespace, a comma before a `for`, `\u00A0` written literally).
* Formatting every program in `testdata` and evaluating the result gives the
  same output as evaluating the original, apart from the locations in error
  messages and three cases where the formatter is knowingly not
  round-trip-safe (blank lines in a text block, and pretty field names inside
  an object comprehension).
