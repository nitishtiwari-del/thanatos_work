# Getting Started

## Getting the module

The sanitizer is one Go module at the repository root.  Add it to your
project with:

```sh
go get github.com/owasp/java-html-sanitizer
```

or `git clone git@github.com:OWASP/java-html-sanitizer.git` and add a
`replace` directive that points at your clone.

The module requires nothing beyond the Go standard library, so no further
dependencies are needed.

Once your module requires it, you should be able to add

```Go
import htmlsanitizer "github.com/owasp/java-html-sanitizer"
```

to one of your project's `.go` files and compile it.

## Using the APIs

The [examples](../examples.go) in the library package define sanitization
policies and apply them to HTML.  They are sample source to read and copy
into your own project: `EbayPolicyDefinition`,
`SlashdotPolicyDefinition` and `UrlTextPolicyDefinition` return
`*PolicyFactory` values.

Important identifiers are:

* `Sanitizers` holds combinable pre-packaged policies.
* `NewHtmlPolicyBuilder` lets you easily build custom policies.
* `CssSchema` describes which CSS properties and values are allowed.

The [tests](../sanitizer_test.go) cover more detailed topics, including
customization.

For advanced use, see:

* `AttributePolicy` and `ElementPolicy`, in [api.go](../api.go), allow complex
  customization.
* `HtmlStreamEventReceiver`, also in [api.go](../api.go), if you don't just
  want a `string` as output.

## Sanitizing from the command line

The module also builds a `html-sanitize` command:

```sh
go build ./cmd/html-sanitize
./html-sanitize -p formatting < input.html
```

It accepts a named policy with `-p` and a JSON policy file with `-f`,
combines them left to right, and writes the sanitized document to standard
output.  With `--report` it writes every change-listener event to standard
error.

## Asking Questions

Feel free to post questions in
[GitHub Discussions](https://github.com/OWASP/java-html-sanitizer/discussions/categories/q-a)
and we'll do our best to help.
