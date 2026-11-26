# PyYAML in Go

This repository is PyYAML rewritten as a Go module. The Python package it
replaced (`lib/yaml/`, its C extension, its tests and its packaging) is gone;
the module at the repository root is the whole library.

- Module: `github.com/yaml/pyyaml-go`, root package `yaml`, no dependencies,
  builds with `CGO_ENABLED=0`.
- Build and check with `go build ./... && go vet ./... && go test ./...`.
  `gofmt -l .` must print nothing; CI (`.github/workflows/ci.yaml`) runs all
  four.

## What the port must reproduce

The original PyYAML at commit `f5e4504a` under CPython 3.12 is the
specification. For every input and every combination of options the library
must produce the same values, render them as CPython's `repr()` renders them,
emit the same text, and raise the same exception class with the same `str()`.
That includes the original's quirks and bugs: do not improve on it.

Because so much of the behaviour comes from Python itself, the port re-creates
those parts of CPython too:

- `repr.go` — `repr()` of every value kind, including Python's float
  formatting (`formatFloat`, where a complex's parts drop the trailing `.0`),
  the 4300-digit limit on `int` to `str`, and the reentrancy guard that prints
  `[...]` for a recursive container.
- `pystr.go` — a Python `str` is a sequence of code points held in UTF-8 with
  every surrogate in its three-byte form; `pyRunes`/`pyString` convert, and
  every length, index, column and slice in the port counts code points.
  `pyIsPrintable` is CPython's printability rule against Unicode 15.0.0, which
  needs `postUnicode15Ranges` because Go's tables are newer.
- `pycodecs.go` — the `utf-8` and `utf-16` codecs, `str.encode`, `base64` and
  `binascii`, each with CPython's messages. Python's `utf-16` codec writes a
  byte order mark on every call, so an encoded dump carries one per write.
- `pynumbers.go` — `int()`, `float()` and `complex()` with their literals and
  their `ValueError`s.
- `pyvalues.go` — `List`, `Tuple`, `Dict`, `PySet`, `Complex`, `Date`,
  `DateTime` and `Timezone`. `pyHash` gives two values one key exactly when
  Python does, so `1`, `1.0`, `True` and `(1+0j)` are one key; `pyLess` is
  Python's `<` and reports where Python raises `TypeError`, which the
  representer swallows when it sorts a mapping.

## How the port is laid out

One file per module of the original, transliterated close to line by line:
`reader.go`, `scanner.go`, `parser.go`, `composer.go`, `resolver.go`,
`constructor.go`, `representer.go`, `serializer.go`, `emitter.go`,
`errors.go` (`error.py`), `types.go` (`tokens.py`, `events.py`, `nodes.py`)
and `api.go` (the module-level functions). Reading the Python source beside a
file is the fastest way to check a change.

Conventions worth knowing before editing:

- Exceptions travel as a panic carrying `pyPanic` and become an error at the
  API's edge through `catch`; `raise` is the only way to signal one. This keeps
  the control flow of the original, which raises from deep inside the scanner,
  the parser and the emitter.
- A class with no attributes of its own becomes a `Kind` string: `*Token`,
  `*Event` and `*Node` are one struct each, and `isinstance` becomes a
  comparison against `Kind`.
- `pySlice` and `spaces` stand for Python's forgiving `text[start:end]` and
  `' '*n`, which are empty rather than an error when the bounds cross. The
  emitter relies on that.
- A nil pointer, an empty string or a nil map stands for `None` in the exported
  types; `str(...)` makes a `*string` where Python has an optional string.

## Deliberate divergences

- Out of scope and absent: the C extension, `UnsafeLoader`, `Loader`, the
  `python/object`, `python/object/new`, `python/object/apply`, `python/name`
  and `python/module` tags, `BaseDumper`, `YAMLObject`, the `add_*` hooks, the
  path resolvers, warnings, file streams. A `python/name:` or `python/object:`
  tag therefore reaches `construct_undefined` rather than the Python-object
  constructors.
- `represent_object` is out of scope, so a value with no representer (a
  `*Timezone`, or a `*Complex` under `SafeDumper`) raises the
  `RepresenterError` of `represent_undefined`.
- `mergeKeyID` models `id(key_node.value)`, which is what the original's merge
  deduplication compares: a node's value is its own object, except that CPython
  keeps one object for the empty string and one per single Latin-1 character.
- `PySet.Items` orders a set of integers ascending and any other set by
  insertion, which is the contract the API documents; CPython's order for other
  element types depends on hash randomisation.
- A Go string that is neither valid UTF-8 nor a surrogate form decodes one
  U+FFFD per byte, since Python has no such `str`.

## Testing

`load_test.go`, `dump_test.go`, `tokens_test.go` and `perf_test.go` hold
table-driven cases over values, errors, tokens, events, nodes, marks, dump
options and round trips, with the original's output frozen as the expectation.
The retired Python suite's data files were used while porting to check tokens,
implicit tags, loader errors and data-against-canonical values; they are gone
with `tests/`, so a new behaviour needs a new case in these files.
