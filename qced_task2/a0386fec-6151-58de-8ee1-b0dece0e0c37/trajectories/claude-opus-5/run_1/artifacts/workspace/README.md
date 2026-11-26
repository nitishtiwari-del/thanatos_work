# About

<img align="right" width="120" height="120"
     title="Twig.js"
     src="https://user-images.githubusercontent.com/3282350/29336704-ab1be05c-81dc-11e7-92e5-cf11cca7b344.png">

twig-go is an implementation of the Twig templating language
(<https://twig.symfony.com/>) in Go. It is a port of twig.js and renders the
same output as twig.js 3.0.0, down to its quirks and error messages.

It supports tags, expressions, filters, functions, tests, template
inheritance, includes, embeds, macros, escaping, whitespace control and a
filesystem loader.

### Docs

Documentation of the template language is available in the
[twig.js wiki](https://github.com/twigjs/twig.js/wiki) on Github. For a list of
supported tags, filters, functions and tests see the
[Implementation Notes](https://github.com/twigjs/twig.js/wiki/Implementation-Notes)
page on the wiki.

# Install

```bash
go get github.com/twigjs/twig-go
```

# Usage

A template registry is created with `twig.New`. Templates are compiled from a
string with `FromString` or loaded from a file with `FromFile`, and rendered
with a context given as the text of a JSON object.

```go
package main

import (
	"fmt"
	"log"

	twig "github.com/twigjs/twig-go"
)

func main() {
	env := twig.New()

	template, err := env.FromString("", "The {{ baked_good }} is a lie.", twig.Options{})
	if err != nil {
		log.Fatal(err)
	}

	out, err := template.Render(`{"baked_good": "cupcake"}`)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(out)
	// outputs: "The cupcake is a lie."
}
```

Templates registered under an id can be included and extended by that id when
`AllowInlineIncludes` is set:

```go
env := twig.New()
opts := twig.Options{AllowInlineIncludes: true}

if _, err := env.FromString("layout", "<h1>{% block title %}{% endblock %}</h1>", opts); err != nil {
	log.Fatal(err)
}

page, err := env.FromString("page", "{% extends 'layout' %}{% block title %}{{ title }}{% endblock %}", opts)
if err != nil {
	log.Fatal(err)
}

out, err := page.Render(`{"title": "Hello"}`)
```

Templates loaded from files resolve `include`, `extends`, `use`, `embed`,
`import` and `from` relative to the file they are referenced from, and through
the namespaces given in the options:

```go
template, err := env.FromFile("views/page.twig", twig.Options{
	Namespaces: map[string]string{"layouts": "views/layouts"},
})
```

### Options

| Option                | Meaning                                                              |
| --------------------- | -------------------------------------------------------------------- |
| `StrictVariables`     | Fail on missing variables and keys instead of rendering nothing.     |
| `Autoescape`          | `nil`, `true`, `false` or the name of an escaping strategy.          |
| `AllowInlineIncludes` | Resolve referenced templates against the registry by their id.       |
| `Namespaces`          | Namespace names mapped to the directories they stand for.            |

Dates and times are handled in UTC.

### Errors

Compiling and rendering report failures as an `*twig.Error`, whose `Error()`
text, `Name`, `Message` and `File` are the ones twig.js reports.

## Tests

The tests are written with the standard library testing package and can be
invoked with `go test ./...`.

## License

twig-go is available under a [BSD 2-Clause License][bsd-2], see the LICENSE
file for more information.

[bsd-2]:        http://www.opensource.org/licenses/BSD-2-Clause
