# pylatexenc — Go port of pylatexenc 2.11

This repository used to hold the Python package `pylatexenc` 2.11.  It now holds
a Go module of the same name that replaces it.  The Python package is the
specification: for every input the Go code must return exactly what the original
returned, or fail exactly as it failed.

## Layout

| path                 | contents                                                       |
| -------------------- | -------------------------------------------------------------- |
| `pylatexenc.go`      | root package: `Version`, `BuiltinError`, `Placement`           |
| `latexwalker/`       | the parser, the node types, the specs and the argument parsers |
| `latex2text/`        | LaTeX to plain unicode text                                    |
| `latexencode/`       | unicode text to LaTeX                                          |
| `internal/pydata`    | generated CPython 3.12 character tables                        |
| `internal/pystr`     | CPython string operations (whitespace, case, repr, NFC)        |
| `internal/pyfmt`     | CPython's `%` operator on `str`                                |
| `internal/pyre`      | Python's `re` replacement templates                            |
| `internal/pytextwrap`| CPython's `textwrap.fill()`                                    |
| `internal/specdb`    | the generic category-ordered specification database            |
| `internal/devcheck`  | development CLI used to diff the port against the original     |
| `tools/`             | the generators and the Python reference of `devcheck`          |

`macrospec` of the original has no package of its own: its specs and argument
parsers live in `latexwalker`, as the port's API requires.

## Generated files

Do not edit these by hand; re-run the generator instead (the original package
must be importable, e.g. `PYTHONPATH=/opt/pylatexenc`):

```sh
python3 tools/gen_pydata.py        > internal/pydata/tables.go
python3 tools/gen_walker_specs.py  > latexwalker/defaultspecs.go
python3 tools/gen_l2t_specs.py     > latex2text/defaultspecs.go
python3 tools/gen_uni2latex.py default > latexencode/uni2latexmap.go
python3 tools/gen_uni2latex.py xml     > latexencode/uni2latexmap_xml.go
gofmt -w .
```

`tools/gen_l2t_specs.py` maps each callable `simplify_repl` of the original to a
hand-written Go function in `latex2text/replfuncs.go` through its `CALLABLES`
table, and fails if it meets a callable it does not know about: if the original
grows a new callable rule, add the Go function and the table entry.

## Checking against the original

`internal/devcheck` and `tools/devcheck_ref.py` read the same task lines
(`command|field|...|base64-payload`) and print the same rendering of the result.
`tools/gen_cases.py` generates task lines; `walker`, `text`, `encode`, `extra`
and `fuzz` are the available case sets.

```sh
go build -o /tmp/devcheck ./internal/devcheck
python3 tools/gen_cases.py walker > /tmp/cases.txt
PYTHONPATH=/opt/pylatexenc python3 tools/devcheck_ref.py < /tmp/cases.txt > /tmp/py.out
/tmp/devcheck < /tmp/cases.txt > /tmp/go.out
diff /tmp/go.out /tmp/py.out
```

The only expected difference is `\today`: the original bakes the date into its
table when the module is imported, while the port computes it when the macro is
converted.

## Things the port had to reproduce deliberately

* `latex2text` reads `spec.discard` on a `SpecialsTextSpec`, which has no such
  attribute, so a specials rule with no replacement fails with an
  `AttributeError`.
* `strict_latex_spaces='default'` is rejected: the original checks membership in
  its table of presets before remapping the deprecated name, which is not in the
  table.
* `fmt_matrix_environment_node` calls `max()` on an empty sequence for an empty
  matrix environment, which is a `ValueError`.
* `get_latex_expression` leaves the default (empty) `ParsedMacroArgs` on the
  macro node it builds for `\(`, `\)`, `\[` and `\]`, while it passes
  `nodeargd=None` for every other macro.
* `iter_specials_specs` reports an invalid category with the message the
  original uses for environments.
* In tolerant parsing mode, `get_token` reaching the end of the stream is
  *returned* by the inner read rather than raised, so the final whitespace ends
  up in a chars node and the "unexpected end of stream" check is skipped.
* `textwrap.fill` loops forever when the indent leaves no room for the text;
  `do_fill_text` never calls it that way, and the port loops in the same place.

## Known deliberate divergences

* The original's log output (warnings about unknown macros, ignored parse errors
  in tolerant mode, unencodable characters) is out of scope, so the port writes
  nothing anywhere.  `Options.UnknownCharWarning` only records the setting.
* `GetBuiltinUni2LatexDict` returns a fresh copy; the original returns a
  read-only view of its table.
* A `Token` of kind `"specials"` carries the specification in `Specials` and the
  special character sequence in `Arg` (the original's `arg` is the specification
  object, which a `string` field cannot hold).
* A regular-expression conversion rule matches on the remainder of the string,
  so `^`, `\A` and `\b` see the current position as the beginning of the input;
  Python's `pattern.match(s, pos)` does not.

## Conventions

* Positions and lengths count Unicode code points.  Slice `[]rune`, never bytes,
  and use `pystr.RuneLen` where the original uses `len()`.
* Classify and transform code points through `internal/pystr` /
  `internal/pydata`, never through Go's `unicode` and `strings`: they follow a
  later Unicode version and answer differently for some code points.
* Every exception of the original is a returned `error`, raised at the same
  point.  `*latexwalker.ParseError`, `*latexwalker.EndOfStreamError` and
  `*latexwalker.Error` stand for its own exception classes; anything else is a
  `*pylatexenc.BuiltinError` with the Python class name in `Class`.
* `nil` stands for Python's `None`: a nil `ArgsParser` in a `MacroSpec` or an
  `EnvironmentSpec` means the default `MacroStandardArgsParser("")`, and in a
  `SpecialsSpec` it means no arguments at all.
* `DefaultOptions()` of each package returns the original's defaults; the zero
  value of every option field has its own Go meaning.
