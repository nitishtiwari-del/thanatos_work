# Repository notes

JSONata 2.2.2 ported from JavaScript to Go. The module at the repository root is
the library package; the command is `./cmd/jsonata`. The JavaScript reference
implementation that defines every observable behaviour is at `/opt/original`
(run with `/opt/node/bin/node /opt/reference/jsonata-cli.js`); it must never be
embedded, translated at run time or recorded.

## Behaviour contract

`go run ./cmd/jsonata ARGS` must match `/opt/reference/jsonata-cli.js ARGS` for
exit status, standard output and standard error (JSONata errors print as one
line of JSON). Exit statuses: 0 success, 1 JSONata error, 2 usage failure,
3 non-JSONata failure. Undefined results print nothing. Not graded: clock and
randomness ($now, $millis, $random, $shuffle), and invocations where the
reference fails with a host exception (exit 3) rather than a JSONata error.

## Subtleties discovered while porting

- Errors unwinding through function calls take their position from the
  outermost frame that invoked an object procedure and their token from the
  first function to report one. `evaluateFunction` stamps the name and
  position of a call on lambdas and built-in functions (not on registered
  functions or the closures that wrap arguments, which are JavaScript
  functions, not objects), and the trampoline stamps the tail-called
  procedure; `applyErr` reads the stamp back. The stamp is mutex guarded
  because procedure values are shared between evaluations.
- `Value` has a `String` method that renders JSON; `jsToString` is the separate
  JavaScript coercion used in error messages.
- Regular expressions follow JavaScript's legacy (non-unicode) syntax: letters
  that name no special class are identity escapes, `\x`/`\u` without enough
  hex digits match the letter, `\c` alone matches `\c`, digits that name no
  group are octal escapes, and in a character class backreferences do not
  exist. `$formatNumber` grouping uses JavaScript's `slice`, so a position
  past the end of the integer part inserts at the front.
- Recovery mode: an `(error)` operand node carries `token: "(error)"` and no
  position; some recovery trees are cyclic and the depth bound of
  `processASTDepth` stands in for the reference's stack overflow.
- `test/test-suite` is language neutral and run by `suite_test.go`;
  implementation-specific behaviour is covered by `implementation_test.go`,
  `parser_recovery_test.go` and `regression_test.go`.

## Checks

```
gofmt -l .
go vet ./...
TZ=UTC go test ./...
```
