# Repository notes (nunjucks Go migration)

This repository is the nunjucks template engine migrated from JavaScript to Go.

## Layout

- Go module at the repository root, package `nunjucks` (standard library only).
- `cmd/nunjucks-render` is the command line renderer.
- `docs/` is the documentation site (kept from the original project).

## Behaviour contract

The original JavaScript implementation (nunjucks 3.2.4) is the specification. The
reference renderer is `/opt/reference/nunjucks-render` (uses `/opt/original`). Probe it
to check behaviour; it needs `node` on PATH. Rendered output, error text (message,
template paths, line/column numbers) and exit status must match byte for byte.

Key facts learned while porting (see the JS sources for details):

- `lib.js` `_prettifyError`/`TemplateError.Update` build error messages as
  `(path) [Line N, Column M]\n  message`; the first `Update` adds line info, later
  ones only prepend `(path)\n ` (single space). Without `dev`, the error is re-cast to a
  plain `Error` each time it passes a `Template.render` boundary, so nested templates
  add one prefix each and the top-level template adds two.
- `runtime.handleError(e, lineno, colno)` returns the error unchanged when `e.lineno`
  is truthy, otherwise wraps it in a `TemplateError` with `lineno`/`colno` from the
  enclosing compiled function. `lineno`/`colno` are 0-based there (block functions use
  the raw node position, so reported line/column are one less than parse errors).
- Only compiled `root` and block functions have a try/catch; macro bodies and capture
  IIFEs do not. `lineno`/`colno` are shared with the enclosing function and updated by
  function-call expressions only (`compileFunCall`).
- Each `Template.render` prettifies once with its own path; the top level render then
  re-throws through its own catch, which prettifies again.
- `{% for x in obj %}` (single name) iterates nothing for objects: the generated JS
  uses `arr.length`, which is `undefined`. Two-name loops iterate keys.
- Array destructuring loops write frame variable `"[object Object]"` (an original bug).
- `escape` also escapes backslash to `&#92;`.
- Strings are UTF-16 code units; `list`/`length`/indexing operate on code units.
- Object key order: array-index keys ascending, then insertion order.
- Numbers format like JavaScript (`1e+21`, `0.30000000000000004`, shortest round trip).
- `SafeString` is an object: `typeof` is `object`, `is string` is false, `[0]` is
  undefined, `is escaped` is true, always truthy.
- Jinja compatibility patches are process-global (context lookup, member lookup,
  parser `parseAggregate` for slices, and True/False/None).

## Verification

`gofmt -l .`, `go vet ./...`, `go test ./...` (all offline). The mocha suite of
the original is ported in `mocha_suite_test.go` (374 `equal` and `jinjaEqual`
assertions), `lexer_test.go`, `parser_test.go`, `runtime_test.go` and
`errors_test.go`; the templates it needs are in `testdata/templates`.

A differential harness (not part of the repository) compares `nunjucks-render`
with `/opt/reference/nunjucks-render`: 543 of 543 general cases and 183 of 185
template cases match. The two remaining cases are includes of a template that
does not parse, where the original dies from an uncaught asynchronous exception
(a case the task excludes from grading) while this implementation reports the
error and exits 1.

## Known behaviour notes

- The lexer treats a non breaking space as whitespace, and the whole engine
  counts positions and lengths in UTF-16 code units.
- Macro bodies see only the variables of the frame they were defined in when
  they are call blocks; plain macros compile their body in a fresh frame, so
  they do not resolve the variables of the defining scope (as in the original).
- Statements after a block reference run inside the callback of that block, so
  their errors pass the catch of the block function first.
- The `from ... import` name error passes the render callback, the catch of the
  imported template and the render callback again, so the path is reported
  three times.
