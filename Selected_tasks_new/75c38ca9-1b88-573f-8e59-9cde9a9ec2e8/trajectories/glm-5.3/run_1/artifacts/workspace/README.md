Markdown is a light text markup format and a processor to convert that to HTML.
The originator describes it as follows:

> Markdown is a text-to-HTML conversion tool for web writers.
> Markdown allows you to write using an easy-to-read,
> easy-to-write plain text format, then convert it to
> structurally valid XHTML (or HTML).
>
> -- <http://daringfireball.net/projects/markdown/>

This (markdown2) is a fast and complete Go implementation of Markdown. It
is a port of the original
[python-markdown2](https://github.com/trentm/python-markdown2) library and
was written to closely match the behaviour of the original Perl-implemented
Markdown.pl. Markdown2 also comes with a number of extensions (called
"extras") for things like syntax coloring, tables, header-ids. See the
"Extra Syntax" section below. The module requires nothing outside the Go
standard library.

# Install

The module is `github.com/trentm/python-markdown2`. Use it as a library in
your own Go module:

    go get github.com/trentm/python-markdown2

or build the command line tool from a checkout:

    go build -o markdown2 ./cmd/markdown2

# Quick Usage

As a library:
```go
package main

import (
    "fmt"

    "github.com/trentm/python-markdown2"
)

func main() {
    // A one-shot conversion.
    result, err := markdown2.Markdown("*boo!*", markdown2.Options{})
    if err != nil {
        panic(err)
    }
    fmt.Print(result.HTML) // <p><em>boo!</em></p>

    // A converter that can be reused, keeping state between conversions.
    md, err := markdown2.New(markdown2.Options{
        Extras: map[string]any{"footnotes": nil},
    })
    if err != nil {
        panic(err)
    }
    result, err = md.Convert("**boom!**")
    if err != nil {
        panic(err)
    }
    fmt.Print(result.HTML) // <p><strong>boom!</strong></p>
}
```

`markdown2.Options` mirrors the keyword arguments the original accepts:
`HTML4Tags` (html4tags), `TabWidth` (tab_width), `SafeMode` (safe_mode),
`Extras` (extras), `LinkPatterns` (link_patterns), `FootnoteTitle`
(footnote_title), `FootnoteReturnSymbol` (footnote_return_symbol),
`UseFileVars` (use_file_vars) and `CLI` (cli). An `Extras` value takes the
same form the original's extras option does: `nil` for a plain extra, a
`bool`, a string, a number, a slice or a map. `markdown2.Result` carries the
conversion's HTML plus the table of contents (`TOCHTML`) and any metadata
(`Metadata`) the extras produced.

As a command:
```shell
$ markdown2 foo.md > foo.html
$ markdown2 --extras footnotes foo.md > foo.html
$ cat foo.md | markdown2
```

Use `--use-file-vars` on the CLI, or `UseFileVars: true` with the library, to
enable extras declared in Emacs-style file variables such as
`<!-- -*- markdown-extras: header-ids -*- -->` at the top of a file. For
example, `<!-- -*- markdown-extras: toc -*- -->` enables a table of contents
and heading IDs for that document. This option is disabled by default and is
not an extra.

```shell
$ markdown2 --use-file-vars foo.md > foo.html
```

See `markdown2 --help` for the full command line usage.

# Extra Syntax (aka extensions)

Many Markdown processors include support for additional optional syntax
(often called "extensions") and markdown2 is no exception. With markdown2 these
are called "extras". Using the "footnotes" extra as an example, here is how you
use an extra ... as a library:
```go
markdown2.Markdown("*boo!*", markdown2.Options{
    Extras: map[string]any{"footnotes": nil},
})
```
as a script:
```shell
$ markdown2 --extras footnotes foo.md > foo.html
```

The `footnotes` extra keeps the same number when a footnote is referenced more
than once.

There are a number of currently implemented extras for tables, footnotes,
syntax coloring of `<pre>`-blocks, auto-linking patterns, table of contents,
Smarty Pants (for fancy quotes, dashes, etc.) and more. See the [Extras
wiki page](https://github.com/trentm/python-markdown2/wiki/Extras) for full
details.

# Project

The python-markdown2 project lives at
<https://github.com/trentm/python-markdown2/>.

The change log: <https://github.com/trentm/python-markdown2/blob/master/CHANGES.md>

To report a bug: <https://github.com/trentm/python-markdown2/issues>

# Contributing

We welcome pull requests from the community. Please take a look at the [TODO](https://github.com/trentm/python-markdown2/blob/master/TODO.txt) for opportunities to help this project. For those wishing to submit a pull request to `python-markdown2` please ensure it fulfills the following requirements:

* It must be gofmt-formatted and pass `go vet ./...`.
* It must include relevant test coverage.
* Bug fixes must include a regression test that exercises the bug.
* The entire test suite must pass.
* The README and/or docs are updated accordingly.

# Test Suite

This markdown implementation passes a fairly extensive test suite. To run it:
```shell
make test
```
or with Go directly:
```shell
go test ./...
```

The crux of the test suite is a number of "cases" directories -- each with a
set of matching .text (input) and .html (expected output) files. These are:

    test/tm-cases/                   Tests authored for python-markdown2 (tm=="Trent Mick")
    test/markdowntest-cases/         Tests from the 3rd-party MarkdownTest package
    test/php-markdown-cases/         Tests from the 3rd-party MDTest package
    test/php-markdown-extra-cases/   Tests also from MDTest package

Cases tagged `knownfailure` and cases that need optional packages are skipped,
as in the original suite. The suite also ports the original's direct tests
(direct_test.go), the API doctests (api_test.go), the command line tests
(cmd/markdown2/cli_test.go) and the ReDoS regression tests (redos_test.go).

See the [Testing Notes wiki
page](https://github.com/trentm/python-markdown2/wiki/Testing-Notes) for full
details.
