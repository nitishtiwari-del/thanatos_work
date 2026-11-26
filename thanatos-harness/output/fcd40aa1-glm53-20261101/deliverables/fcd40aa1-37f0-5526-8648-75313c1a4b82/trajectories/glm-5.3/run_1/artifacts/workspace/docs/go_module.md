# Using the module

The HTML Sanitizer is a single Go module,
`github.com/owasp/java-html-sanitizer`, that depends on nothing outside the Go
standard library.

Add it to your project:

```sh
go get github.com/owasp/java-html-sanitizer
```

which adds this line to your `go.mod`:

```Go
require github.com/owasp/java-html-sanitizer v20261011.1
```

and import it in your source as:

```Go
import "github.com/owasp/java-html-sanitizer"
```

The package name is `sanitize`, so the prepackaged policies are reached as
`sanitize.Sanitizers.Links` and a custom policy as
`sanitize.NewPolicyBuilder().AllowElements("p").ToFactory()`.

Building requires Go 1.23 or newer.  There is nothing to configure and nothing
to vendor: `go build ./...` and `go test ./...` run offline, without a module
proxy.

The module also builds a command line interface:

```sh
go build -o html-sanitize ./cmd/html-sanitize
./html-sanitize --help
```

Be sure to change the
[version](https://go.dev/doc/modules/version-numbers) to one suitable for your
project.  Bigger numbers are more recent and the
[change log](../change_log.md) can shed light on the salient differences.

You should be able to build with the HTML sanitizer.  You can read the
[API documentation](https://pkg.go.dev/github.com/owasp/java-html-sanitizer),
and if you have questions that aren't answered by these pages, you can ask in
[GitHub Discussions](https://github.com/OWASP/java-html-sanitizer/discussions/categories/q-a).

Happy sanitizing...
