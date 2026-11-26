# Getting Started

## Getting the module

The sanitizer is a single Go module with no dependencies beyond the standard
library.  Add it to your project with:

```sh
go get github.com/owasp/java-html-sanitizer
```

or clone the repository and build the latest source:

```sh
git clone https://github.com/OWASP/java-html-sanitizer.git
cd java-html-sanitizer
go build ./...
```

Once the module is in your build, you can import it:

```Go
import "github.com/owasp/java-html-sanitizer"
```

which brings the package in as `sanitize`.

## Using the APIs

The [examples](../examples.go) include source code which defines a
sanitization policy and applies it to HTML.  They are sample source to read and
copy into your own project, not a separate package: `EbayPolicy`,
`SlashdotPolicy` and `UrlTextPolicy` are part of the library.

The [API documentation](https://pkg.go.dev/github.com/owasp/java-html-sanitizer)
covers more detailed topics, including
[policy building](https://pkg.go.dev/github.com/owasp/java-html-sanitizer#PolicyBuilder).

Important types are:

  * [Sanitizers](https://pkg.go.dev/github.com/owasp/java-html-sanitizer#Sanitizers) contains combinable pre-packaged policies.
  * [PolicyBuilder](https://pkg.go.dev/github.com/owasp/java-html-sanitizer#PolicyBuilder) lets you easily build custom policies.

For advanced use, see:
  * [AttributePolicy](https://pkg.go.dev/github.com/owasp/java-html-sanitizer#AttributePolicy) and [ElementPolicy](https://pkg.go.dev/github.com/owasp/java-html-sanitizer#ElementPolicy) allow complex customization.
  * [EventReceiver](https://pkg.go.dev/github.com/owasp/java-html-sanitizer#EventReceiver) if you don't just want a `String` as output.

## Asking Questions

Feel free to post questions in
[GitHub Discussions](https://github.com/OWASP/java-html-sanitizer/discussions/categories/q-a)
and we'll do our best to help.
