# Repository notes

This repository is a Go port of markdown2 2.5.6 (originally
`lib/markdown2.py` in python-markdown2). The behaviour of the Python original
is the specification: the HTML, `toc_html`, `metadata`, errors, converter
state and command line must match it exactly.

## Layout

- `markdown2.go` — public API (`Options`, `Converter`, `New`, `Convert`,
  `Markdown`, `Result`, `MarkdownError`) and the conversion pipeline.
- `blocks.go`, `spans.go`, `html.go`, `links.go`, `italics.go`,
  `metadata.go` — the port of the `Markdown` class, split by area.
- `extras.go` — the extras framework: stages, registry and the execution
  order algorithm of the original's `Extra.register`.
- `extras_block.go`, `extras_inline.go` — the individual extras.
- `internal/pyre` — a backtracking regular expression engine implementing the
  subset of Python's `re` dialect and API that the port needs (lookaround,
  backreferences, lazy quantifiers, named groups, verbose mode, Python's
  `sub`/`split`/`findall` scanning rules).
- `internal/cli` — the `markdown2` command line, including an argparse
  compatible parser and help formatter (`textwrap.wrap` is reimplemented in
  `wrap.go` so `--help` matches byte for byte).
- `cmd/markdown2` — the command line entry point.
- `test/` — the upstream case files (`.text`/`.html`/`.opts`/`.tags`/
  `.toc_html`/`.metadata`), run by `cases_test.go`.

## Porting rules learned here

- Python strings are sequences of code points. Offsets inside the port are
  byte offsets (the regex engine works on UTF-8), which matches Python for
  slicing; use `runeLen`/`runeSlice` where the original counts characters
  (`_detab_line`, emacs var windows, metadata indent widths).
- Python dict iteration order is insertion order and several passes depend on
  it (`_escape_table`, `_code_table`, `html_blocks`, ...): use `ordMap`.
- Slicing in Python never panics; `pySliceStr`/`pySliceList` reproduce that
  where the original relies on it.
- Errors are raised from deep inside the conversion, so the port panics with
  a `convertPanic` that `Convert` recovers and returns as an error.
- `_hash_text` uses a per-process random salt, so hashes must never be
  compared across processes or hard coded.
- `normalizeNFKD` only decomposes the Latin letters a slug can contain; Go's
  standard library has no Unicode normalisation.
- Python's engine runs the final zero-width iteration of a repetition and
  keeps its captures (`(a*)*` on "aaa" leaves group 1 empty), unlike RE2.
  `internal/pyre` reproduces that; the differential tests against the
  standard library's `regexp` skip the patterns where the two disagree.
- `FuzzConvert` checks that no input can panic: Python's forgiving slicing
  has to be reproduced (`pySliceStr`, `pySliceList`) wherever the original
  indexes past the end of a string or list.

## Checks

```
go test ./...
go vet ./...
gofmt -l .
```

Never run the Python original or any Python interpreter: the expected outputs
in `test/` are the oracle.
