# Nunjucks

[![CI][github-actions-image]][github-actions-url]

[Nunjucks](https://mozilla.github.io/nunjucks/) is a full featured templating
engine, heavily inspired by
[jinja2](https://jinja.palletsprojects.com/). This repository is the Go
implementation of the engine. View the docs
[here](https://mozilla.github.io/nunjucks/).

## Installation

The engine is a single Go module that needs nothing beyond the standard
library:

```bash
go build ./...
```

## Command line renderer

The `nunjucks-render` command renders one template:

```bash
go build -o nunjucks-render ./cmd/nunjucks-render
./nunjucks-render [flags] TEMPLATE
```

```
-p, --path DIR          add a template search directory (repeatable; default: the current directory)
-c, --context FILE      read the render context from a JSON file holding an object ("-" reads stdin)
-s, --string            TEMPLATE is template source (renderString) instead of a template name
    --no-autoescape     turn autoescaping off (it is on by default)
    --throw-on-undefined, --trim-blocks, --lstrip-blocks
    --tags JSON         custom delimiters
    --jinja-compat      install the jinja compatibility layer
    --dev               the dev option: errors are not rewrapped on their way out of nested templates
```

Success prints the rendered text and exits 0, a render error prints the error
and exits 1, and a usage error exits 2.

## Library

```go
env := nunjucks.NewEnvironment([]nunjucks.Loader{nunjucks.NewFileSystemLoader(nil)}, nunjucks.Options{})
out, err := env.Render("template.njk", nunjucks.NewObj())
```

## Documentation

Nunjucks info and documentation source is in [`/docs`](docs) and publishes
to https://mozilla.github.io/nunjucks/

## Tests

Run the tests with `go test ./...`.

## Get in touch

If you have ideas or questions, or need help, you can reach us in the
[#nunjucks:mozilla.org](https://matrix.to/#/#nunjucks:mozilla.org) room on
[Matrix](https://wiki.mozilla.org/Matrix).

## Want to help?

Contributions are always welcome! Before you submit an issue or pull request,
please read our [contribution guidelines](CONTRIBUTING.md).

## Contributors

[![Contributors graph. Avatars provided by https://contrib.rocks](https://contrib.rocks/image?repo=mozilla/nunjucks)](https://github.com/mozilla/nunjucks/graphs/contributors)


[github-actions-image]: https://github.com/mozilla/nunjucks/actions/workflows/tests.yml/badge.svg
[github-actions-url]: https://github.com/mozilla/nunjucks/actions
