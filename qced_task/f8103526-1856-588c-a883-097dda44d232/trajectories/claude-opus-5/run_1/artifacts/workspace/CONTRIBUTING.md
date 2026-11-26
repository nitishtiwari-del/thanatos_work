# Contributing

Thanks for your interest in contributing! The advice below will help you get your issue fixed / pull request merged.


## Purpose

Nunjucks has the following purpose:

* Aim for templating feature parity with Jinja2.
* Aim for templating feature parity with Twig, but only when not conflicting with Jinja2 parity.
* Render every template exactly like the JavaScript implementation does, down
  to the text of its errors.
* Works with the Go releases that are [supported by the Go team](https://go.dev/doc/devel/release#policy).
* Depends on the standard library only.
* Keep performance as fast as possible.
* Keep maintenance as easy as possible (avoid complexity, automate what we can).

Notes:

* We don't aim for parity of all language specific syntax.
* We don't aim for parity of language specific filters like [Twig's PHP date format](http://twig.sensiolabs.org/doc/functions/date.html).

Issues and pull requests contributing to this purpose have the best chance to make it into Nunjucks.


## Questions?

Please DO NOT ask "how do I?" or usage questions via GitHub issues. Instead,
use the [mailing list](https://groups.google.com/forum/#!forum/nunjucks).


## Submitting Issues

Issues are easier to reproduce/resolve when they have:

- A pull request with a failing test demonstrating the issue
- A code example that produces the issue consistently
- A traceback (when applicable)


## Pull Requests

When creating a pull request:

- Write tests (see below).
- Note user-facing changes in the [`CHANGELOG.md`](CHANGELOG.md) file.
- Update the documentation (in [`docs/`](docs/)) as needed.
- Keep the code formatted with `gofmt` and give every exported name a doc
  comment.


## Code layout

- The root package holds the public API: the environment, the options, the
  loaders and the interpreter that renders a parsed template.
- `internal/lexer` and `internal/parser` turn template source into the tree of
  `internal/ast`.
- `internal/jsval` implements the JavaScript value semantics the templates
  observe: the value types, their conversions and operators, the key order of
  objects, and the properties and methods of strings, arrays, numbers and
  objects.
- `internal/jserr` implements the errors and the way their messages grow as
  they travel out of nested templates.
- `cmd/nunjucks-render` is the renderer command line.


## Testing

Please add tests for any changes you submit. The tests should fail before your
code changes, and pass with your changes. Existing tests should not break.

The tables in `*_cases_test.go` hold what the test suite of the JavaScript
implementation checks; the other test files check the lexer, the parser, the
loaders, the runtime, the value semantics and the command line.

To run the tests:

```bash
go test ./...
```

To check the code before sending it:

```bash
gofmt -l .
go vet ./...
```
