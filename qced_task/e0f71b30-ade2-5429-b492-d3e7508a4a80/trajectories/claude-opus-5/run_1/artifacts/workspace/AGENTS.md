# Repository notes

This repository is the reference implementation of JSONata, ported from
JavaScript to Go. The language, the errors, the syntax tree and the command
line all have to behave exactly as the JavaScript implementation (version
2.2.2) did, including its defects.

## Layout

| Path | Contents |
| ---- | -------- |
| `value.go` | the value model: `Object` (ordered map), `Array` (with the flags of a sequence), `Null`, `Callable`, deep equality |
| `json.go` | JSON parsing and printing, and the JavaScript rules for printing a number |
| `strings.go` | UTF-16 helpers and the case mappings of JavaScript |
| `error.go` | the `Error` type, the error catalogue and the message templates |
| `parser.go` | the tokenizer and the Pratt parser, and the post-parse stage |
| `signature.go` | function signatures and argument validation |
| `evaluator.go` | the evaluator, the frames and function application |
| `functions.go` | most of the function library |
| `formatnumber.go` | `$formatNumber` |
| `datetime.go` | `$fromMillis`, `$toMillis`, `$formatInteger`, `$parseInteger` |
| `jsonata.go` | the public API and the registration of the function library |
| `internal/jsregexp` | the regular expressions of JavaScript, matched by backtracking |
| `cmd/jsonata` | the command line |
| `test/test-suite` | the language-neutral test suite, shared with the other implementations |

## Design decisions worth knowing

- **The syntax tree is built out of ordered maps** (`*Object`) rather than Go
  structs. `ast()` is part of the public surface and is printed as JSON, so
  the names, the values and the order of the members of every node have to
  match the reference implementation, which builds its tree out of plain
  JavaScript objects. The evaluator reads the tree with `Lookup`.
- **Objects keep their key order**, and `Keys()` returns the keys in
  JavaScript property order: array indices first, in ascending order, then
  the rest in creation order.
- **Arrays carry flags** (`sequence`, `keepSingleton`, `cons`, `tupleStream`,
  `outerWrapper`) that mirror the properties the reference implementation
  attaches to its arrays. Appending two arrays drops the flags, as
  `Array.prototype.concat` does.
- **undefined is Go `nil`** and JSON null is the distinct value `Null`. The
  difference matters: a missing argument is often not the same as null.
- **Strings are counted in UTF-16 code units** where JavaScript counts them
  that way (positions, `$substringBefore`, the regular expression engine) and
  in code points where it counts code points (`$length`, `$substring`). An
  unpaired surrogate survives in a Go string as the three byte encoding of
  its code point.
- **Evaluation is synchronous.** The reference implementation is asynchronous
  only because a function written in JavaScript may return a promise. One
  difference follows from this: the items of an array constructor and the
  pairs of an object constructor are evaluated one after another rather than
  interleaved, so when *several* of them fail, the error reported is the one
  from the first of them rather than whichever of them the promises of the
  reference implementation happened to reject with first. Expressions with a
  single failure, which is the normal case, report the same error.
- **Floating point expressions must not be fused.** On arm64 the Go compiler
  may contract `a - b*c` into a fused multiply-add, which rounds differently
  from JavaScript; write `a - float64(b*c)` where the result is observable.

## Checking the behaviour

`/opt/reference/jsonata` runs the original library behind the same command
line, and `/opt/original` holds its sources (Node is at `/opt/node/bin/node`).
It is there to probe, never to run from the port. The quickest check is to
run the same invocation through both and compare the exit status, the output
and, for a JSONata error, the error line:

```
TZ=UTC /opt/reference/jsonata --ast 'a.b[c=1]'
TZ=UTC go run ./cmd/jsonata --ast 'a.b[c=1]'
```

## Tests

```
go test ./...     # includes the whole language-neutral test suite
go vet ./...
gofmt -l .        # ignore the website directory
```
