# Notes for working on this repository

This repository holds the Go implementation of the nunjucks template engine.
It is a port of the JavaScript engine and it is expected to render every
template exactly like the original does, including the text of its errors.

## Layout

- The root package `nunjucks` holds the public API (`Env`, `Options`,
  `Context`, the loaders, `Template`) and the interpreter: `interp.go` walks
  the parsed tree, `runtime.go` holds the frames and the output helpers,
  `template.go` the templates, blocks and render contexts, `filters.go`,
  `tests.go` and `globals.go` the built-ins, `jinjacompat.go` the Jinja
  compatibility layer and `transform.go` the two tree passes the original
  applies before compiling.
- `internal/lexer`, `internal/parser`, `internal/ast`: template source to
  tree. Positions are zero based, counted in UTF-16 code units.
- `internal/jsval`: the JavaScript value semantics (value types, conversions,
  operators, key order of objects, JSON, the properties and methods of the
  built-in types, regular expressions, sorting).
- `internal/jserr`: errors, and the way their messages grow as they travel out
  of nested templates.
- `cmd/nunjucks-render`: the renderer command line.

## How the port mirrors the original

The original compiles a template to JavaScript source and runs it. The port
interprets the tree instead, but it imitates the shape of that generated code
wherever the shape is observable:

- Errors are raised as panics carrying a `*jserr.Err` and recovered where the
  generated code wraps its body in a try/catch block: once per template render
  and once per block. Each step adds the path of the template to the message,
  which is why one error can mention the same path several times.
- Positions in a runtime error come from the last call the template made; the
  original tracks them in two variables of the compiled function and does not
  add one to them, so those line and column numbers are zero based while parse
  errors are one based.
- A statement that renders another template or a block (include, import, from,
  block, super) runs the rest of its statement sequence inside its own
  callback, because the original emits the rest of the function there. An
  error after such a statement therefore travels out through the template or
  block that was rendered.
- A name resolves either to a local variable of the compiled function or
  through the frame and the context. `scope` in `interp.go` mirrors the
  compile-time frame of the original, and is pushed exactly where the compiler
  pushes one, so that both resolve names in the same places.
- Defects of the original are reproduced, for example the loop that writes
  every name of a destructuring `for` over an array to one frame variable
  called `[object Object]`, and the asynchronous loop over an object with one
  name that fails with `next is not a function`.

## Checking a change

```bash
gofmt -l .
go vet ./...
go test ./...
```

The tables in `*_cases_test.go` hold what the mocha suite of the original
checks. When a behaviour is unclear, compare against the original: the
JavaScript engine renders one template through
`/opt/reference/nunjucks-render` (same flags as `cmd/nunjucks-render`) when
that reference is installed.

Not implemented, because they have no counterpart here: precompilation to
JavaScript, the browser builds, the Express integration, file watching, and
asynchronous loaders, filters and extensions.
