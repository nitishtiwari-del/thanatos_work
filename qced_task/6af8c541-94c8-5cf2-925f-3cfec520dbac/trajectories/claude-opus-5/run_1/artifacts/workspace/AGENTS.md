# Repository notes

This repository is the Rust implementation of the **expr** expression
language: a library crate plus the `expr` command. It is a port of the Go
project `github.com/expr-lang/expr` at release v1.17.8, including the small
`cmd/expr` command that compiles and runs one expression against a JSON
environment.

The behaviour of the Go command is the specification: for every command line,
environment, standard input and `TZ` setting, `target/release/expr` must
produce the same standard output, standard error and exit status, byte for
byte.

## Layout

| Path | Mirrors in the Go tree |
| --- | --- |
| `src/file.rs` | `file` — sources, locations, located errors |
| `src/lexer.rs` | `parser/lexer` |
| `src/ast.rs` | `ast` — nodes, operator tables, node printing |
| `src/parser.rs` | `parser` |
| `src/types.rs` | the subset of `reflect.Type` the language can observe |
| `src/nature.rs` | `checker/nature` |
| `src/checker.rs` | `checker` |
| `src/goregexp.rs` | `regexp`, as far as syntax and error texts differ |
| `src/optimizer.rs` | `optimizer` |
| `src/compiler.rs` | `compiler` |
| `src/vm.rs` | `vm` — opcodes and the interpreter loop |
| `src/runtime.rs` | `vm/runtime` and its generated helpers |
| `src/builtin.rs` | `builtin` |
| `src/methods.rs` | the methods of `time.Time`, `time.Duration`, … |
| `src/govalue.rs` | the runtime values and Go's `fmt` formatting of them |
| `src/gotime.rs` | the parts of Go's `time` package the language exposes |
| `src/gojson.rs` | the parts of `encoding/json` and `encoding/base64` used |
| `src/gomath.rs` | `math.Pow` and the functions it builds on |
| `src/main.rs` | `cmd/expr` |

## Things that are easy to get wrong

* **Float formatting.** `%v` is `strconv.FormatFloat(f, 'g', -1, 64)`, which
  switches to the exponent form when the decimal exponent is below `-4` or at
  least `6`. So `123456.0` prints as `123456` but `1234567.0` prints as
  `1.234567e+06`. `govalue::format_float` implements `formatDigits` directly.
  Rust's shortest form has the same length as Go's but can break a tie the
  other way, so the digits are produced again at that length, which rounds
  correctly: `1000000000000000.25` must print as `1.0000000000000002e+15`.
* **`**` is Go's own `math.Pow`**, which differs from the platform's `pow` in
  the last bits even for integer exponents, so `10 ** 100` is
  `1.0000000000000002e+100`. See `src/gomath.rs`.
* **`int` promotion.** The generated runtime helpers promote every integer and
  unsigned pair to `int`, and any pair involving a float to `float64`. `*`
  additionally keeps `time.Duration`, and `/` always yields `float64`.
* **`time.Duration` is not a builtin integer.** `Nature::is_integer` is false
  for it, which is why `now().Month() + 1` is a type error.
* **Errors carry locations.** A compile error points at the node, a run-time
  error at the instruction that failed (`vm.ip - 1`), and the message is
  rendered with a two-line snippet. Column numbers are one based on display
  and rune based inside.
* **`-check` prints the type of the *optimized* root node**, which is why
  `[1, 2]` reports `[]interface {}` and `1..2` does too, even though the value
  is a `[]int`.
* **Option building failures** (`-as`, `-timezone`) print `expr: …` *without*
  the usage text; the `usage()` helper of the command is only used for the
  checks it performs itself.
* **The timezone patcher runs between two type check passes.** The second pass
  reuses the nature of call nodes, so the location argument the patcher adds to
  `date()` keeps an unknown nature and the compiler emits `OpDeref` for it.
  That is why `-timezone X 'date("…").Year()'` fails with an interface
  conversion error in the original too.

## Not reproducible, and not graded

* `now()` and anything derived from the wall clock.
* The address `fmt` prints for a function value.
* The iteration order of Go maps, which `keys`, `values` and `toPairs` expose;
  this port sorts instead.
* Dereferencing a non-UTC `*time.Location` prints the private fields of the
  struct, including a pointer. Only `string(timezone("…"))` can reach it, and
  the UTC case does match.
* A string escape that produces invalid UTF-8, such as `"\xff"`, becomes
  U+FFFD, because values hold Rust `String`s rather than byte strings.

## Working on this

```
cargo build --release --offline   # produces target/release/expr
cargo test --offline
cargo fmt --all
cargo clippy --offline --all-targets
```

Only the `regex` crate may be used; the offline crate cache holds exactly it
and its dependencies. Time zone data is read from `/usr/share/zoneinfo`.
