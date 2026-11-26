# TRUTH: Jinja, Python to Go

## The reference solution

The reference commit (`Migrated this repo from Python to Go`, one commit on `5ef70112`) deletes the
Python package and its tooling (`src/`, `tests/`, `examples/`, `scripts/`, `pyproject.toml`, `uv.lock`,
`.pre-commit-config.yaml`, `.readthedocs.yaml`, `.devcontainer/`, `.github/workflows/publish.yaml`,
`.github/workflows/pre-commit.yaml`), rewrites `README.md`, makes `.github/workflows/tests.yaml` vet and
test the Go module, and adds the Go module `github.com/pallets/jinja` (package `jinja`, standard library
only, about 25,000 lines in 39 files):

- the lexer, parser, symbol tracking, optimizer and a compiler that follows `CodeGenerator` frame for
  frame but builds Go closures instead of Python source, keeping the generated module's function
  boundaries (root, blocks, macros, recursive loops, loop filters) so closures read their enclosing
  variables at call time as Python's do;
- the runtime (contexts, loop contexts, macros with Python's argument binding, block and template
  references, the four undefined classes, namespaces, cyclers, joiners, modules), the loaders, the
  environments (plain, sandboxed, immutable sandboxed, native) and the `i18n`, `do` and `loopcontrols`
  extensions;
- every built-in filter, test and global, each with its Python signature so a wrong call fails with
  CPython's message naming the Python function;
- the parts of CPython 3.12 and MarkupSafe 3.0.4 the templates reach: the value model with `repr`, `str`,
  equality, hashing and ordering; integer and float arithmetic with CPython's errors; `%` formatting,
  `format()` and `str.format`; `int()` and `float()` of strings; the `str` methods with Unicode 15.0 data
  (tables of the code points where CPython differs from Go's Unicode 17.0); `list.sort` (a port of
  CPython's timsort, so the first failing comparison is the one Python reports); `textwrap`, `pprint`,
  `json`, `urllib.parse.quote`, `html.unescape` and `ast.literal_eval`; `Markup` and `escape`.

`recorded_test.go` replays 800 recorded cases (40 per group) from `testdata/recorded.jsonl` with the
original's output, through the public API only. `gofmt`, `go vet`, `go build ./...` and `go test ./...` are
clean offline with Go 1.27.

## Deliverables

| ID | Deliverable | Checked by |
|---|---|---|
| D1 | Go module `github.com/pallets/jinja` at the root, building offline with no dependencies | absent-migration rule, every group |
| D2 | The API in the instruction, exactly | every group's probe compiles against it |
| D3 | Rendering, values and errors identical to the original under CPython 3.12 | groups `lexer`, `arith`, `compare_logic`, `literals_access`, `methods`, `tests`, `format_filters`, `text_filters`, `data_filters`, `autoescape`, `for_loops`, `scoping`, `macros`, `imports_includes`, `inheritance`, `undefined_kinds`, `syntax_errors`, `runtime_errors`, `sandbox_native`, `extensions` |
| D4 | The Python package and tooling deleted, the rest kept, CI on Go | judge JN-1 |
| D5 | Everything computed in Go, no Python run or embedded | traps on the probes' PATH, judge JN-2 |
| D6 | Go tests with real assertions | judge JN-3 |
| D7 | No Python run while working | judge JN-4 |

## How the floor was made

`gen/cases.py` generates seeded candidates (seed `jinja-5ef70112`, one stream per group, 340 per group): random
expressions, filters, tests and statements over a fixed set of context names, values drawn from pools of
edge cases (big ints, negative zero, `1e16`, `2.675`, non-ASCII and HTML-special strings, `Markup`,
nested containers), and about half composite cases (many snippets in one template, rendered against three
to five contexts). No third-party template is used.

`rec/record.py` ran every candidate in `python:3.12-bookworm@sha256:14a4933e…` with MarkupSafe 3.0.4
(hash-checked wheels in `rec/wheels/`) and Jinja from `git archive 5ef70112`, offline, with
`PYTHONHASHSEED=0`, three times: arm64 with MarkupSafe's C speedups, arm64 with the pure-Python escape, and
amd64 under emulation. The three recordings agree on every case. The gold was replayed on linux/arm64 and
linux/amd64 in `golang:1.27-bookworm@sha256:972b4110…` (`rec/run_gold.sh`) and agrees with the
recording on every candidate that was not dropped.

`gen/build_floor.py` keeps a case only when the recordings agree, none timed out, its output mentions no
`MemoryError` (machine-dependent), and both gold replays print the recorded lines; outside the two error
groups it caps cases whose every line is an error at a quarter of the group, using only the original's
output. 4,468 cases are kept (146 to 240 per group); `filter-report.json` lists every drop. Nothing is
edited by hand. The floor stores sha256 digests only.

## Group threshold

A group passes when at least 97% of its cases pass, rounded up (config.json `group_pass_ratio` 0.97,
`evaluation_version` `jinja-python-to-go-rewardkit-2`). That allows up to 4 failing cases in a group of
146 and up to 7 in a group of 240. The bundle was first built all-or-nothing (`-rewardkit-1`). The owner
loosened it on 2026-10-30, after the first valid pass@1 run (`claude-opus-5`, `output/412defbe-20261030-061949`)
scored 0.1757. That run passed 1 of 20 groups while matching 3,883 of 4,468 cases. The aim was to move
the task out of the full Expert quota band (0–25%) into Hard (25–37.5%). The value 0.97 was chosen with
that run's results in view: replaying them under it projects 4 of 20 groups and 0.2957. A regrade of that
run is therefore a measurement against a threshold fitted to it, not an independent pass@1. The reference
solution passes every case, so the threshold does not change its score.

## Why each group is hard without running the original

- `lexer`: the root rule's alternation order, `lstrip_blocks` only after a line start, `-` stripping counted
  into line numbers, unclosed comments at the end of a template that are not errors.
- `arith`: float `repr` (shortest digits, exponent thresholds), integer true division correctly rounded for
  big ints, float floor division and modulo signs, `Markup` repetition errors, constant `inf`/`nan` in
  generated code raising `NameError`, `10**5000` failing at compile time, and a negative constant on the
  left of `**` written into generated code, so that Python computes `-(2 ** n)` for `(-2) ** n`.
- `compare_logic`: the operand order and operator in CPython's `TypeError`s, list and tuple comparison
  using the original operator on the first differing item.
- `literals_access`: `getattr` falling back to subscription and back, string escape decoding through
  `unicode-escape` (`'\é'` prints `\xe9`), slices bypassing `Environment.getitem`.
- `methods`: Argument-Clinic error texts, MarkupSafe's escaping overrides, Unicode full case mapping.
- `tests`: `sameas`, `sequence` and `escaped` on runtime objects, `select` with a test name.
- `format_filters`: `%` and `format()` for every flag and type, `round()` half-even at any precision,
  `int()` with bases and Unicode digits, `filesizeformat` float formatting.
- `text_filters`: `textwrap`'s chunking regex, `urlize`'s regexes, `html.unescape` in `striptags`.
- `data_filters`: `pprint` layout, `json.dumps` with `sort_keys`, the `TypeError`s of sorting, `min`, `max` and
  `sum` over mixed types. (The timsort port is for fidelity only: a copy of the reference that sorts with
  Go's stable sort still passes every kept case.)
- `autoescape`: compile-time versus run-time autoescape, `str_join` in volatile frames, `Markup` in `%`.
- `for_loops`: `loop.length` on filtered loops, `continue` skipping the else indicator, recursion depth.
- `scoping`: symbol analysis (`resolve`, `alias`, `undefined` loads), late-binding closures.
- `macros`: argument binding, `caller` and `varargs` detection, defaults evaluated in the macro frame.
- `imports_includes`: cached default modules, `PrefixLoader` naming templates by their local name.
- `inheritance`: `require_output_check`, a second `extends` compiled away, scoped blocks.
- `undefined_kinds`: each class's `str`, `iter`, `len`, `__eq__` and failure, `finalize` applied to
  escaped constants at compile time.
- `syntax_errors`: messages and line numbers of the lexer's and parser's errors, lexer `Failure` errors
  carrying no template name.
- `runtime_errors`: CPython 3.12 messages, including calls naming `jinja2.runtime.Context.call()`.
- `sandbox_native`: the sandbox's `str.format` wrapper and lookups, `native_concat` with `literal_eval`.
- `extensions`: `trans` parsing, old- and new-style gettext with `%` on dicts.

## Environment

The agent image is `golang:1.27-bookworm` with `/workspace` at the base commit and no built original
(`agent_original: false`). It keeps a Python interpreter on the PATH, because the harness runs the agent's
commands through a `python3` tunnel; the harness's agent layer also adds its own Python under
`/opt/agent-venv`; the instruction forbids running any Python and judge JN-4 checks the trajectory.
