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
"extras") for things like syntax coloring, tables, header-ids. See the
"Extra Syntax" section below.

This module is a from-scratch Go port of the original Python implementation of
this project. It behaves the same, byte for byte, for every document and option
set: the same HTML, the same table of contents and metadata, and the same
errors. It has no dependency outside the Go standard library.

# Install

The module lives at the repository root, so using it in another project is just:

    go get github.com/trentm/python-markdown2

and import it as:

    import "github.com/trentm/python-markdown2"

The module declares `go 1.23` or newer.


# Quick Usage

As a library:
```go
package main

import (
	"fmt"

	"github.com/trentm/python-markdown2"
)

func main() {
	// One-shot conversion.
	result, err := markdown2.Markdown("*boo!*", markdown2.Options{})
	if err != nil {
		panic(err)
	}
	fmt.Print(result.HTML) // <p><em>boo!</em></p>

	// A reusable converter: state, such as the footnotes and header ids
	// already seen, carries over between conversions, as in the original.
	md, err := markdown2.New(markdown2.Options{})
	if err != nil {
		panic(err)
	}
	result, _ = md.Convert("**boom!**")
	fmt.Print(result.HTML) // <p><strong>boom!</strong></p>
}
```

`Options` mirrors the keyword arguments of the original's `Markdown` class:
`HTML4Tags`, `TabWidth`, `SafeMode`, `Extras`, `LinkPatterns`, `FootnoteTitle`,
`FootnoteReturnSymbol`, `UseFileVars` and `CLI`. `Result` carries the `HTML`
plus the `TOCHTML` and `Metadata` that the original attaches to the returned
string.

As a command line:
```shell
$ go run ./cmd/markdown2 foo.md > foo.html
```
or, after `go build ./cmd/markdown2`, just:
```shell
$ markdown2 foo.md > foo.html
```

Use `--use-file-vars` on the CLI, or `UseFileVars: true` with `New`, to enable
extras declared in Emacs-style file variables such as
`<!-- -*- markdown-extras: header-ids -*- -->` at the top of a file. For
example, `<!-- -*- markdown-extras: toc -*- -->` enables a table of contents
and heading IDs for that document. This option is disabled by default and is
not an extra.

```shell
$ markdown2 --use-file-vars foo.md > foo.html
```

See `markdown2 --help` for the full list of command line options.


# Extra Syntax (aka extensions)

Many Markdown processors include support for additional optional syntax
(often called "extensions") and markdown2 is no exception. With markdown2 these
are called "extras". Using the "footnotes" extra as an example, here is how
you use an extra ... as a library call:
```go
result, _ := markdown2.Markdown("*boo!*", markdown2.Options{
	Extras: map[string]any{"footnotes": nil},
})
```
or on the command line:
```shell
$ markdown2 --extras footnotes foo.md > foo.html
```
The `footnotes` extra keeps the same number when a footnote is referenced more
than once.

The `tables` extra supports code spans delimited by single or multiple backticks,
including an operator cell such as ```` ``|`` ````. A pipe immediately after the
closing delimiter separates the next cell.

There are a number of currently implemented extras for tables, footnotes,
syntax coloring of `<pre>`-blocks, auto-linking patterns, table of contents,
Smarty Pants (for fancy quotes, dashes, etc.) and more. The set of extras and
their options is the same as the original's; see the [Extras wiki
page](https://github.com/trentm/python-markdown2/wiki/Extras) for full
details.


# Project

The python-markdown2 project lives at
<https://github.com/trentm/python-markdown2/>. (Note: On Mar 6, 2011 this
project was moved from [Google Code](http://code.google.com/p/python-markdown2)
to here on Github.)

The change log: <https://github.com/trentm/python-markdown2/blob/master/CHANGES.md>

To report a bug: <https://github.com/trentm/python-markdown2/issues>

# Contributing

We welcome pull requests from the community. Please take a look at the [TODO](https://github.com/trentm/python-markdown2/blob/master/TODO.txt) for opportunities to help this project. For those wishing to submit a pull request to `python-markdown2` please ensure it fulfills the following requirements:

* It must be formatted with gofmt and pass `go vet`.
* It must include relevant test coverage.
* Bug fixes must include a regression test that exercises the bug.
* The entire test suite must pass.
* The README and/or docs are updated accordingly.


# Test Suite

This markdown implementation passes a fairly extensive test suite. To run it:
```shell
make test
```
or, directly:
```shell
go test ./...
```
The crux of the test suite is a number of "cases" directories -- each with a
set of matching .text (input) and .html (expected output) files. These are:

    test/tm-cases/                   Tests authored for python-markdown2 (tm=="Trent Mick")
    test/markdowntest-cases/         Tests from the 3rd-party MarkdownTest package
    test/php-markdown-cases/         Tests from the 3rd-party MDTest package
    test/php-markdown-extra-cases/   Tests also from MDTest package

Each case is compared with its `.html`, `.toc_html` and `.metadata`
expectation files, using the same normalisation as the upstream suite. The
suite also covers the library API directly, the `markdown2` command line, and
the linear-time (ReDoS) regression inputs.
