# Chameleon (Go) — repository notes

This repository holds a Go port of Chameleon, the Zope Page Templates engine.
It replaces the original Python package; nothing here runs Python at render
time.

## Layout

- Root package `chameleon` — the template engine:
  - `tokenize.go` — the markup tokenizer (a hand-written matcher for the
    regular expressions of the original `chameleon/tokenize.py`, so that token
    boundaries and therefore source positions match).
  - `elements.go` — the element parser (`chameleon/parser.py`), including the
    attribute matcher with its backreference and lookahead quirks.
  - `program.go` — the page template program (`chameleon/zpt/program.py` and
    `chameleon/nodes.py`): TAL, METAL and i18n attributes become a node tree.
  - `tal.go` — TAL clause parsing, the repeat machinery, `ErrorInfo`.
  - `tales.go` — expression types (`python`, `string`, `not`, `exists`,
    `structure`, `load`) and the interpolator.
  - `compile.go` — the compiler. Where the original emits Python source, this
    builds a tree of closures (`instr`) with the same semantics.
  - `runtime.go`, `template.go`, `loader.go` — the render-time helpers
    (`__convert`, `__quote`, translation), the template classes and the loader.
  - `exc.go` — `chameleon.exc`: the error classes, the source marker and the
    exception formatter.
  - `api.go` — the public API.
- `internal/py` — the Python 3.12 runtime: values, `repr`/`str`, operators,
  formatting, codecs, builtins, a tokenizer, a parser and an evaluator.

## Things the port has to reproduce (quirks, verified against the original)

- A text template is a single token, so `identify()` classifies the *whole*
  body: a text body starting with `<?python` keeps only the code block and
  drops everything after `?>`.
- The tokenizer splits markup before interpolation, so `${'<b>'}` in text is
  three tokens and comes out unchanged.
- Names in expressions resolve as `NameLookupRewriteVisitor` leaves them: a
  `def` parameter is a function local for the rest of the template, an
  assignment inside a `def` writes a template variable, an `except ... as e`
  name is a real local that expressions cannot see, and `del name` is a
  syntax error because the name compiles to a function call.
- `translate`, `decode` and `on_error_handler` are compiler internals, so an
  expression naming one of them sees the render function's local, not a
  template variable of the same name.
- Escaping happens once, but at different levels: for a substitution the
  engine escapes the final value, for an interpolation each piece is escaped
  and the concatenation is not.
- An unquoted attribute has an empty quote character, and `str.replace("", e)`
  then inserts the entity between every character — the original does this and
  so does the port.
- `metal:extend-macro` never pops the use-macro stack (a bug of the original
  that `metal:fill-slot` index arithmetic depends on).
- The attribute filter lists of `tal:attributes` are shared, so a later dict
  expression removes earlier attributes with the same name.
- `str()` of a `KeyError` is the `repr` of its argument, which is what the
  public `Error.Message` of such an exception shows.

## Checks

- `go build ./... && go vet ./... && go test ./...`
- The fixtures of the original (`tests/inputs` and `tests/outputs` of the
  retired Python package) were used during the port to compare rendered output;
  the expectations now live in the Go tests. Note that the original's test
  harness compares through doctest, which blanks lines containing only
  whitespace — the engine really does emit the indentation.
