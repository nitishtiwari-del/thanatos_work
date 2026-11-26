# Nunjucks

[![CI][github-actions-image]][github-actions-url]

[Nunjucks](https://mozilla.github.io/nunjucks/) is a full featured templating
engine. It is heavily inspired by
[jinja2](https://jinja.palletsprojects.com/). View the docs
[here](https://mozilla.github.io/nunjucks/).

This repository holds the Go implementation of nunjucks: the same template
language, the same filters, tests and globals, and the same error messages as
the original JavaScript engine.

## Installation

```bash
go get github.com/mozilla/nunjucks
```

The renderer command line is installed with:

```bash
go install github.com/mozilla/nunjucks/cmd/nunjucks-render@latest
```

## Rendering a template

```go
package main

import (
	"fmt"
	"log"

	"github.com/mozilla/nunjucks"
)

func main() {
	env := nunjucks.New(nunjucks.DefaultOptions(), nunjucks.NewFileSystemLoader("views"))

	ctx := nunjucks.NewContext()
	ctx.Set("username", "James")

	out, err := env.Render("index.html", ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(out)
}
```

`nunjucks.DefaultOptions` renders with autoescaping on and the usual
delimiters. The options turn autoescaping off, refuse to write undefined
values, trim the whitespace around block tags, change the delimiters, keep the
full error trace (`Dev`) and install the Jinja compatibility layer.

`env.RenderString` renders template source instead of a template name, and
`nunjucks.ContextFromJSON` reads a context from a JSON object, keeping the
order of its keys.

## The command line

`nunjucks-render` renders one template:

```
nunjucks-render [flags] TEMPLATE
  -p, --path DIR          add a template search directory (repeatable;
                          default: the current directory)
  -c, --context FILE      read the render context from a JSON file holding an
                          object ("-" reads standard input)
  -s, --string            TEMPLATE is template source instead of a template name
      --no-autoescape     turn autoescaping off (it is on by default)
      --throw-on-undefined, --trim-blocks, --lstrip-blocks
      --tags JSON         custom delimiters: a JSON object with blockStart,
                          blockEnd, variableStart, variableEnd, commentStart
                          and/or commentEnd
      --jinja-compat      install the Jinja compatibility layer
      --dev               errors are not rewrapped on their way out of nested
                          templates
```

The rendered text goes to standard output. A render or template error is
written to standard error and the command exits with status 1; a usage error
exits with status 2.

## Documentation

Nunjucks info and documentation source is in [`/docs`](/docs) and publishes to
https://mozilla.github.io/nunjucks/

The documentation describes the template language, which is the same here. The
parts of the JavaScript library that have no counterpart in Go are not
implemented: precompilation to JavaScript, the browser builds, the Express
integration, file watching, and asynchronous loaders, filters and extensions.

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
