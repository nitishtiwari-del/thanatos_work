Markdown is a light text markup format and a processor to convert that to HTML.
The originator describes it as follows:

> Markdown is a text-to-HTML conversion tool for web writers.
> Markdown allows you to write using an easy-to-read,
> easy-to-write plain text format, then convert it to
> structurally valid XHTML (or HTML).
>
> -- <http://daringfireball.net/projects/markdown/>

This (markdown2) is a fast and complete Go implementation of Markdown. It was
written to closely match the behaviour of the original Perl-implemented
Markdown.pl. Markdown2 also comes with a number of extensions (called
"extras") for things like tables, header-ids and footnotes. See the "Extra
Syntax" section below.

The module has no dependencies outside the Go standard library.

Follow <a href="https://twitter.com/intent/user?screen_name=trentmick" target="_blank">@trentmick</a>
for updates to python-markdown2.

# Install

As a library:
```shell
go get github.com/trentm/python-markdown2
```

As a command line tool:
```shell
go install github.com/trentm/python-markdown2/cmd/markdown2@latest
```

# Quick Usage

As a package:
```go
package main

import (
	"fmt"
	"log"

	markdown2 "github.com/trentm/python-markdown2"
)

func main() {
	result, err := markdown2.Markdown("*boo!*", markdown2.Options{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(result.HTML) // <p><em>boo!</em></p>
}
```

A `Converter` can be reused for several documents, and carries state (such as
header id counters) between conversions just as the original does:
```go
converter, err := markdown2.New(markdown2.Options{
	Extras: map[string]any{"footnotes": nil, "tables": nil},
})
if err != nil {
	log.Fatal(err)
}
result, err := converter.Convert("**boom!**")
```

`Result` holds the generated `HTML`, plus `TOCHTML` (when the "toc" extra is
used) and `Metadata` (when the "metadata" extra is used).

As a command line tool:
```shell
$ markdown2 foo.md > foo.html
```

Use `--use-file-vars` on the command line, or `UseFileVars: true` in
`Options`, to enable extras declared in Emacs-style file variables such as
`<!-- -*- markdown-extras: header-ids -*- -->` at the top of a file. For
example, `<!-- -*- markdown-extras: toc -*- -->` enables a table of contents
and heading IDs for that document. This option is disabled by default and is
not an extra.

```shell
$ markdown2 --use-file-vars foo.md > foo.html
```

See the [project wiki](https://github.com/trentm/python-markdown2/wiki),
the package documentation and/or `markdown2 --help` for more details.

# Extra Syntax (aka extensions)

Many Markdown processors include support for additional optional syntax
(often called "extensions") and markdown2 is no exception. With markdown2
these are called "extras". Using the "footnotes" extra as an example, here is
how you use an extra ... on the command line:
```shell
$ markdown2 --extras footnotes foo.md > foo.html
```
and as a package:
```go
result, err := markdown2.Markdown("*boo!*", markdown2.Options{
	Extras: map[string]any{"footnotes": nil},
})
```

An extra's value configures it; it is the Go equivalent of the JSON form of
the original's extra argument (`nil`, a `bool`, a number, a `string`, a
`[]any` or a `map[string]any`). For example:
```go
Extras: map[string]any{"toc": map[string]any{"depth": 2.0}}
```

The `footnotes` extra keeps the same number when a footnote is referenced more
than once.

The `tables` extra supports code spans delimited by single or multiple backticks,
including an operator cell such as ```` ``|`` ````. A pipe immediately after the
closing delimiter separates the next cell.

There are a number of currently implemented extras for tables, footnotes,
auto-linking patterns, table of contents, Smarty Pants (for fancy quotes,
dashes, etc.) and more. See the [Extras wiki
page](https://github.com/trentm/python-markdown2/wiki/Extras) for full
details.

# Project

The python-markdown2 project lives at
<https://github.com/trentm/python-markdown2/>.

The change log: <https://github.com/trentm/python-markdown2/blob/master/CHANGES.md>

To report a bug: <https://github.com/trentm/python-markdown2/issues>

# Contributing

We welcome pull requests from the community. Please take a look at the [TODO](https://github.com/trentm/python-markdown2/blob/master/TODO.txt) for opportunities to help this project. For those wishing to submit a pull request to `python-markdown2` please ensure it fulfills the following requirements:

* It must be formatted with `gofmt` and pass `go vet ./...`.
* It must include relevant test coverage.
* Bug fixes must include a regression test that exercises the bug.
* The entire test suite must pass.
* The README and/or docs are updated accordingly.

# Test Suite

This markdown implementation passes a fairly extensive test suite. To run it:
```shell
go test ./...
```
The crux of the test suite is a number of "cases" directories -- each with a
set of matching .text (input) and .html (expected output) files. These are:

    test/tm-cases/                   Tests authored for python-markdown2 (tm=="Trent Mick")
    test/markdowntest-cases/         Tests from the 3rd-party MarkdownTest package
    test/php-markdown-cases/         Tests from the 3rd-party MDTest package
    test/php-markdown-extra-cases/   Tests also from MDTest package

A case can carry an `.opts` file with the conversion options, a `.tags` file
with tags (cases tagged `knownfailure`, or needing a feature of the original
that relied on an optional third-party package, are skipped), and `.toc_html`
and `.metadata` files with the other expected outputs.

See the [Testing Notes wiki
page](https://github.com/trentm/python-markdown2/wiki/Testing-Notes) for full
details.
