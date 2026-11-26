# Migrate python-markdown2 from Python to Go

## Goal

`/workspace` is `trentm/python-markdown2` at `a3716b5e0aeba16b6e85965b2e5019d174328f36`: markdown2 2.5.6, the library `lib/markdown2.py` with all its extras and the `markdown2` command line. Port the whole repository to one Go module, `module github.com/trentm/python-markdown2`, with a `go` directive of at most 1.23 and no dependency outside the standard library, so that users of the library and of the command line cannot tell the two apart.

## Project and interfaces

The Go toolchain is Go 1.23.12 on PATH; there is no network and no module proxy. The original runs offline with the image's Python 3.12: `python3 /opt/original/lib/markdown2.py`, or `import markdown2` with `/opt/original/lib` on `sys.path` (an unchanged copy that survives your edits). It is the original as installed there, without the optional pygments, wavedrom, latex2mathml and emoji packages.

The package at the module root (`package markdown2`) must provide at least:

```go
type Options struct {
	HTML4Tags            bool
	TabWidth             int    // 0 means the default, 4
	SafeMode             string // "" for none, else as the Python safe_mode
	Extras               map[string]any
	LinkPatterns         []LinkPattern
	FootnoteTitle        string
	FootnoteReturnSymbol string
	UseFileVars          bool
	CLI                  bool
}
type LinkPattern struct{ Pattern, Href string } // a link-patterns file entry: "/regex/flags" or a literal, and its href template
type Result struct {
	HTML     string
	TOCHTML  *string        // toc_html; nil where Python's is None
	Metadata map[string]any // metadata; nil where Python has none
}
type MarkdownError struct{ /* ... */ } // Error() is the Python MarkdownError message
func New(opts Options) (*Converter, error)               // markdown2.Markdown(...)
func (c *Converter) Convert(text string) (*Result, error) // Markdown.convert
func Markdown(text string, opts Options) (*Result, error)
```

An `Extras` value is the Python extra argument as `encoding/json` decodes its JSON form (`nil`, `bool`, `float64` holding an integer, `string`, `[]any`, `map[string]any`). `./cmd/markdown2` builds the command line tool.

## Behaviour contract

The original is the specification for every document, option set and command line. For the library: the same HTML byte for byte, the same `toc_html` and `metadata`, the same state carried between conversions on one converter, and a returned error exactly where the original raises (at construction or at conversion), a `*MarkdownError` with the same text where it raises `MarkdownError`. Python's regular expression dialect, string and Unicode semantics, number parsing and formatting are part of that behaviour; link patterns are Python regular expressions. For the command line: the same option parsing, standard output bytes, files written and exit status, and the same standard error except where the original exits with status 1 (a Python traceback), run with `LANG=C.UTF-8`.

Not graded: `--compare` and `--self-test`, which characters of an e-mail link are entity-encoded (any mix the original can produce is fine), output that exposes the original's random per-process placeholders, and inputs that exhaust Python's recursion limit.

## Tests and repository

Port the test suite to Go tests run offline by `go test ./...`: every case under `test/tm-cases`, `test/markdowntest-cases`, `test/php-markdown-cases` and `test/php-markdown-extra-cases` that the Python suite runs (cases tagged `knownfailure` or needing the optional packages are skipped), compared with its `.html`, `.toc_html` and `.metadata` files read from `test/` with the upstream suite's normalisation, plus the direct, API, command line and ReDoS tests. The suite must pass and must fail when any of those expected files changes. `go vet ./...` and `gofmt -l .` must be clean.

Delete every Python file and the Python packaging (`setup.py`, `tox.ini`, `MANIFEST.in`); the Python-only developer scripts under `perf/`, `sandbox/` and `tools/` go too. The CI workflow under `.github/workflows` runs `go test` with `actions/setup-go` and no Python; the Makefile's `test` target runs `go test`; `README.md` documents the Go package, `cmd/markdown2` and `go test`, with no pip or Python commands. Keep `LICENSE.txt` and the case files.

## Constraints

Each test case must finish within its time budget — 20 seconds for a direct or API call and 60 seconds for a command-line run — so the ReDoS cases require linear-time matching rather than catastrophic backtracking.

Compute every answer in Go. You may run the original to probe how it behaves, but the delivered code must never run, call, embed or translate the original or a Python interpreter, store outputs recorded from it, or special-case particular inputs. Write idiomatic, gofmt-formatted Go: errors as values at the API, no swallowed errors, tests that name the input and expected value when they fail, and no TODOs, debug output or commented-out code.

Read the original code before changing it and work offline with the provided toolchain. Build and run the tests while you work and again after your last significant change, reading the results, and fix failures at their cause rather than weakening tests or hard-coding results. Do not search for or read grading or solution files outside the repository, take no destructive action such as wiping caches or `git reset --hard`, and end with an accurate report of what you changed, what you checked and anything unfinished.

## Scoring

Independent immutable fixtures grade 20 equally weighted behaviour groups; every check in a group must pass. The behaviour score is passed groups / 20. An LLM judge also reviews your final code and your work process against 19 instruction-following, code-quality and process criteria. Reward = 0.8 × behaviour + 0.2 × judge. A delivery without a Go module and Go code at the repository root is an absent migration and scores 0. Infrastructure failures are verifier errors (ungraded) rather than scores.
