# Repository notes

This repository holds `github.com/twigjs/twig-go`, a Go port of twig.js 3.0.0.
The whole library lives in the root package `twig`; there are no dependencies
and no build steps beyond `go build ./...`.

## What the port has to reproduce

The port is a behavioural replacement for twig.js 3.0.0 running on Node.js,
including the behaviour twig.js inherits from its runtime and from the
PHP-compatible functions of locutus 3.0.14. The output of a template, and the
text of an error a template raises, must be the same as the original's. That
means quirks are features here: do not "fix" anything that looks wrong, and
when in doubt reproduce what the original does.

Behaviour the port deliberately mirrors:

- JavaScript value semantics: `undefined` and `null` are distinct, numbers are
  float64 and print the way `String(number)` prints them, strings are UTF-16
  (`jsstr.go`), objects keep JavaScript property order (array indices first, in
  ascending order), and loose equality, relational comparison and `parseFloat`
  follow the specification. See `value.go`, `jsnum.go`.
- Hash literals carry their key order in an own `_keys` property, exactly as
  twig.js builds them, so `Object.keys` sees `_keys` too. Filters that read
  `_keys` with `forEach` fail the way the runtime does when it is not an array
  (`keysetOf` vs `keysetIndexed` in `filters.go`).
- `Twig.Markup` is a String object, so filters that test for a primitive string
  (`upper`, `lower`, ...) return escaped values unchanged, and `raw` of a
  number or a boolean yields an empty object that prints `[object Object]`.
- Errors: `TwigException` for twig.js' own errors, the JavaScript error class
  otherwise. Calling `Twig.Error` without `new` throws `undefined`, which
  surfaces either as the text `undefined` or, once something reads its `type`
  property, as a `TypeError` (`errors.go`).
- Exponentiation is computed with extended precision because the runtime
  returns the correctly rounded result and Go's `math.Pow` does not (`pow.go`,
  checked against recorded results in `testdata/pow.txt`).
- Dates and date parsing are ports of the locutus `date` and `strtotime`
  functions (`phpdate.go`, `strtotime.go`), `sprintf`, `round`, `min`, `max`,
  `strip_tags` and `boolval` of the locutus ports live in `php.go`.
- The `matches` operator needs JavaScript regular expression semantics, which
  Go's RE2 does not provide (backreferences, lookaround), so `jsregexp.go`
  contains a small backtracking engine over UTF-16 code units.

## Gotchas when touching the numeric code

Go may fuse a multiplication and an addition into a single FMA instruction,
which changes the result. Where a product feeds an addition, wrap it in
`float64(...)` to force the intermediate rounding, as `pow.go`, `jsdate.go` and
`filterNumberFormat` do.

## Layout

| File                           | Contents                                           |
| ------------------------------ | -------------------------------------------------- |
| `twig.go`                      | public API: `New`, `FromString`, `FromFile`, `Render`, `Options` |
| `template.go`                  | `Template`, `ParseState`, `Block`, the registry and the filesystem loader |
| `token.go`, `compile.go`       | template tokenizer and compiler                    |
| `expr.go`, `exprmatch.go`      | expression tokenizer, compiler and evaluator       |
| `operator.go`                  | operators                                          |
| `logic.go`                     | tags                                               |
| `filters.go`, `escape.go`, `dates.go` | filters                                     |
| `functions.go`, `tests.go`     | functions and tests                                |
| `value.go`, `jsnum.go`, `jsstr.go`, `jsutil.go`, `json.go`, `jsdate.go` | the JavaScript runtime the port needs |
| `php.go`, `phpdate.go`, `strtotime.go`, `pow.go`, `jsregexp.go` | locutus and engine behaviour |
| `path.go`                      | path and namespace resolution                      |

## Testing

`go test ./...` runs the suite: `twig_test.go` covers the API, rendering,
inheritance, includes and error texts, `filters_test.go` the filters,
operators and tests, `internal_test.go` the runtime helpers and
`pow_test.go` the exponentiation table.

When a behavioural question comes up, the original is the specification. A
useful way to answer it is to render the same template with both
implementations and compare: write the cases to a file, run them through a
small program against this module and through `node -e` against twig.js, and
diff the two outputs.
