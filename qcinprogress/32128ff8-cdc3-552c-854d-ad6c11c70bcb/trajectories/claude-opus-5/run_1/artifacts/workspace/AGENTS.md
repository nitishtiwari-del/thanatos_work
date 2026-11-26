# Repository notes

This repository is the Go port of the Jinja template engine. The Python package
that used to live in `src/jinja2/` was removed; the Go module
`github.com/pallets/jinja` at the repository root replaces it. Never reintroduce
Python code or run a Python interpreter: the library must compute everything
itself and the module must stay dependency free (`GOPROXY=off`).

## Layout

| File | Contents |
| --- | --- |
| `value.go`, `repr.go` | the Python value model (`Value`, `Dict`), `repr()`, `str()`, hashing |
| `numbers.go`, `compare.go` | CPython arithmetic, comparisons, `in`, sorting |
| `format.go`, `formatspec.go` | MarkupSafe escaping, `%` formatting, `format()`, `str.format` |
| `strmeth.go`, `objmeth.go`, `attrs.go` | the methods and attribute access builtin values expose |
| `lexer.go`, `parser.go`, `nodes.go` | the lexer and parser, ported statement by statement |
| `symbols.go`, `validate.go` | `idtracking.py` (scoping) and the compiler's compile-time checks |
| `interp.go`, `expr.go` | the tree-walking interpreter replacing the Python code generator |
| `runtime.go`, `template.go`, `env.go` | runtime objects, templates/modules, the environment |
| `filters.go`, `tests.go`, `globals.go`, `textutil.go` | the built-ins and the standard library parts they need |
| `sandbox.go`, `native.go`, `ext.go`, `loaders.go` | sandbox, native environment, extensions, loaders |

## Porting rules learned here

* The original is the specification, quirks included. For example `{{ -2 ** 2 }}`
  is `4` because Jinja's parser binds the unary minus first, and
  `Environment.getitem` swallows `TypeError`/`LookupError`, so `{{ [1][5] }}`
  renders as an undefined, not an `IndexError`.
* Scoping is not lexical in the usual sense: `symbols.go` mirrors
  `idtracking.py`, so assignments inside a `for` body restart from the outer
  value on every iteration and do not leak out.
* `Environment.Parse` only lexes and parses, like `Environment.parse` in Python.
  The checks the code generator performs (`No filter named ...`, `block ...
  defined twice`, the `caller` rule) only run when a template is compiled, so
  they live in `validate.go` and are reached through `FromString`/`GetTemplate`.
* Error identity matters: an `*Error` carries the Python exception class name,
  its `str()` and, for syntax errors, the line number and template name. Filter
  and test argument errors use the *Python function names* (`do_center`,
  `sync_do_join`, ...) because CPython puts them in the message.
* Filters and tests are `filterFunc`s receiving an `*fctx`, which carries the
  environment, context and eval context that `@pass_context` and friends
  provided in Python.
* Jinja generators (`map`, `select`, `batch`, ...) are modelled by `genVal`,
  which is single use, like a Python generator.

## Known approximations

These parts reproduce the original closely but not bit for bit; improve them
when a mismatch shows up rather than reworking the surrounding code:

* `pformat` breaks structures wider than 80 columns with a simplified layout.
* `htmlUnescape` knows the common HTML5 named entities, not the whole table.
* `wrapChunks`/`splitHyphenated` hand-implement `textwrap`'s word separator
  regexes, which use lookbehinds Go's regexp does not support.
* full Unicode case mappings are limited to a small table (`ß`, ligatures).
* `repr` of values that print a memory address (generators, cyclers) uses the Go
  pointer, so the address differs, as it does between Python runs.

Out of scope, and absent on purpose: async rendering, bytecode caches,
`stream`/`generate`, `compile_templates`/`compile_expression`, the debug
extension, Babel extraction, the file system, package and module loaders, and
anything random (`lipsum`, the `random` filter).

## Checks

`go build ./... && go vet ./... && go test ./...` at the repository root.
