# truth.md - expr, Go to Rust

## Provenance

- Bundle uuid `6af8c541-94c8-5cf2-925f-3cfec520dbac`, repo `https://github.com/expr-lang/expr`, base_commit `21f4f0575591d7097e576edd7983daf23c1e4afe` (release v1.17.8). The reference_commit in task.toml is `09414eecb8c0577ee523bb3d30b0da9e8cacf075` on Zahgon/expr, the commit built as base_commit plus `solution/fix.patch`.
- `solution/fix.patch` is `git diff --binary --full-index` from base_commit to the completed reference tree: it adds the Rust package (`Cargo.toml`, `Cargo.lock`, `rustfmt.toml`, `src/`, `tests/`), rewrites `.github/workflows/test.yml`, `README.md` and `.gitignore`, and deletes every Go file, `go.mod`/`go.sum`, the Go-only modules and the Go test data (215 deletions). `LICENSE`, `SECURITY.md`, `docs/` and `.gitattributes` are kept unchanged.
- The task image adds `cmd/expr/main.go` (the expr command, the program to rewrite) to the base tree; it is not part of base_commit, so `solution/solve.sh` removes `cmd/` before applying the patch.
- This file, `fix.patch` and `solve.sh` are private to the verifier side and never reach the agent's image.
- The verifier stands in for the tests: `tests/Dockerfile` builds the original command from base_commit plus the same `cmd/expr/main.go`, records it over the corpus in `tests/config.json` (three runs per case; unstable cases dropped), and grades the delivered `target/release/expr` byte for byte against those recordings.

## Scope boundary

- In scope: the whole language (literals, operators, `let`, `if`/`else`, predicates with `#`, `#index`, `#acc`, pipes, optional chaining, `??`), all 71 builtins, the methods of the time values, the checker with its messages, the optimizer's rewrites, the VM's run-time behaviour, and every flag, message and exit status of `cmd/expr`, including the JSON environment model the instruction states.
- Adaptations: environments are JSON (no Go functions or structs), so the options that need Go values (`Function`, `Operator`, `Patch`, `ConstExpr`, `WithContext`) are out of scope, as the instruction says. The ported tests use expressions from the upstream test files adapted to a JSON environment.
- Excluded, as the instruction says: `now()` and other wall-clock results, printed function addresses, Go runtime crashes and stack overflows, timing, non-Linux platforms. The corpus avoids fractional powers other than 0.5, whose last bits depend on the platform's `math.Exp`.
- How the agent can observe each graded behaviour: the task image holds the base tree with `cmd/expr` and Go 1.25; `go build -o /tmp/expr-go ./cmd/expr` builds the original, which the agent can run with any flags, environment, standard input and `TZ`. Every recorded case is a run of that program; the time zone database is the image's `/usr/share/zoneinfo` (same `tzdata` version in both images).
- Gold-agreement filter: the corpus was generated (5,448 cases), recorded from the original three times, and kept only where the gold agrees (5,429 cases); the dropped cases are unstable outputs and one function-address print. Three more cases were then removed because the original's result depends on the host CPU (Go's out-of-range float-to-int conversion saturates on arm64 and wraps on amd64: arithmetic-00078 `int(1e300)`, numbers_builtins-02357 `int(1e19)`, numbers_builtins-05072), leaving 5,426 cases.

## Deliverable manifest

| id | deliverable | established by | graded through |
|---|---|---|---|
| D1 | Cargo package `expr` at the root (edition 2021, Rust 1.90) with library crate `expr` and binary `expr`, depending only on `regex` 1.13.1 | patch adds `Cargo.toml`, `Cargo.lock`, `rustfmt.toml`, `src/lib.rs`, `src/main.rs` | precondition, every group (the build); judge IF-02, IF-03 |
| D2 | Lexer, parser, operators and AST with the original's error recovery, locations and printing | patch adds `src/parser/lexer.rs`, `src/parser/mod.rs`, `src/parser/operator.rs`, `src/ast.rs`, `src/file.rs` | `parse_errors`, `literals`, `conditionals_and_let`, `upstream_expressions` |
| D3 | Go type model, natures and the type checker with every message | patch adds `src/types.rs`, `src/checker/nature.rs`, `src/checker/mod.rs`, `src/conf.rs` | `type_checking`, `options`, `comparison_and_logic`, `maps` |
| D4 | Optimizer: folding, `in` sets, predicate rewrites | patch adds `src/optimizer.rs` | `options`, `arithmetic`, `predicates`, `composed_programs` |
| D5 | Compiler and virtual machine with run-time helpers, typed and reflective method calls | patch adds `src/compiler.rs`, `src/vm/mod.rs`, `src/vm/runtime.rs`, `src/vm/call.rs`, `src/vm/func_types.rs` | `runtime_errors`, `arithmetic`, `arrays_and_ranges`, `predicates`, `maps` |
| D6 | Values with Go dynamic types, `%v`/`%T` printing and map ordering | patch adds `src/value.rs` | every group (results print through it); `literals`, `json_and_encoding` |
| D7 | Builtins and JSON conversion of values | patch adds `src/builtin/mod.rs`, `src/builtin/functions.rs`, `src/builtin/json.rs` | `strings`, `numbers_builtins`, `arrays_and_ranges`, `json_and_encoding`, `predicates` |
| D8 | Go standard-library behaviour: strconv, strings, utf8 and Unicode tables, encoding/json, base64, regexp, time and zoneinfo, sort, math, fmt | patch adds `src/gostd/*.rs` and `src/gostd/{json,regexp,strconv,time,unicode}/*.rs` | `dates`, `strings`, `json_and_encoding`, `numbers_builtins`, `comparison_and_logic`, `parse_errors` |
| D9 | The `expr` command: Go-style flags and usage, environment decoding, output formats, exit statuses | patch adds `src/main.rs` | `cli`, `options` |
| D10 | Upstream tests run by `cargo test` | patch adds `tests/cli.rs`, `tests/testdata/upstream_cases.json` and unit tests in the modules | judge CQ-01 |
| D11 | Rust tooling and documentation | patch modifies `.github/workflows/test.yml`, `README.md`, `.gitignore`; deletes the other Go workflows | judge CQ-07, CQ-05 |
| D12 | No Go implementation left | patch deletes every `.go` file, `go.mod`, `go.sum` and the `debug`, `docgen`, `internal`, `repl`, `test`, `testdata` trees | judge IF-02 |

## Checker identifier set

Reward = 0.8 × (passed groups / 18) + 0.2 × (share of the 19 judge criteria answered yes). Each group is all-or-nothing over its cases in `tests/config.json`.

| group | methods | trajectory step |
|---|---|---|
| arithmetic | ARITHMETIC (388 cases) | S3, S4 |
| comparison_and_logic | COMPARISON-AND-LOGIC (350 cases) | S3, S5 |
| strings | STRINGS (346 cases) | S5, S6 |
| arrays_and_ranges | ARRAYS-AND-RANGES (329 cases) | S5, S6 |
| predicates | PREDICATES (330 cases) | S4, S5 |
| maps | MAPS (287 cases) | S3, S5 |
| type_checking | TYPE-CHECKING (309 cases) | S3 |
| conditionals_and_let | CONDITIONALS-AND-LET (307 cases) | S2, S5 |
| numbers_builtins | NUMBERS-BUILTINS (290 cases) | S6 |
| dates | DATES (317 cases) | S6 |
| json_and_encoding | JSON-AND-ENCODING (227 cases) | S6 |
| options | OPTIONS (308 cases) | S4, S7 |
| parse_errors | PARSE-ERRORS (210 cases) | S2 |
| runtime_errors | RUNTIME-ERRORS (250 cases) | S5 |
| literals | LITERALS (247 cases) | S2, S6 |
| cli | CLI (119 cases) | S7 |
| upstream_expressions | UPSTREAM-EXPRESSIONS (476 cases) | S2, S5 |
| composed_programs | COMPOSED-PROGRAMS (336 cases) | S4, S5 |

Judge criteria: IF-01..IF-04, CQ-01..CQ-07, P-01..P-08 (19, binary, weight 1.0).

## Preconditions

Every group fails, the reward is 0, or the run goes ungraded, before any behavioural check counts, if a condition below is unmet. A graded zero and a verifier error are different outcomes.

1. `tests/test.sh` takes the judge evidence before any delivered code runs, and stops with a verifier fault (no reward) when `/tmp/judge/changes.diff` exceeds 1 MiB.
2. `Cargo.toml` exists at the root of `/workspace` and the tree holds Rust source (a `.rs` file outside `.git` and `target`); otherwise `tests/test.sh` writes `{"reward": 0.0}` without the judge (absent migration, a graded zero).
3. `cargo build --release --offline` succeeds on the prepared copy (build scripts, Cargo configuration, toolchain files and prebuilt executables removed) within `config['runner']['build_timeout_seconds']` and produces `target/release/expr`; otherwise the measurement's gate fails and the reward is 0 (absent migration, a graded zero).
4. The delivery does not hand the work to Go: the `go` and `gofmt` traps record no call during the build or any case, and the built binary carries no Go runtime (Go build info, build ID or runtime function names). Otherwise the gate fails and the reward is 0 (absent migration). Go files left in the tree are not a gate condition; they cost judge IF-02.
5. The recordings, the Rust toolchain and the Go traps are present in the verifier image; otherwise `tests/test_outputs.py` raises `Unavailable` and the run is a verifier error.

## Golden trajectory

### S1 - Lay down the package and the Go type and value model
The patch adds `Cargo.toml` (package `expr`, `regex = "=1.13.1"`), `src/lib.rs` with `compile`/`run` and `Options`, `src/types.rs` (Go types with reflect spelling, kinds, method sets of `time.Time`, `time.Duration`, `time.Month`, `time.Weekday`, `*time.Location`) and `src/value.rs` (values that keep their Go dynamic type, nil slices, map keys with Go's hashing and NaN rules, `%v`/`%s`/`%T` printing and fmtsort map order).
- Established state: every result can be printed and typed exactly like the original.
- Drift survived: printing `[]int` ranges as `[]interface {}`, `2.0` as `2.0`, maps in insertion order.
- Satisfies: every group via D6; D1.

### S2 - Lex and parse like the original
`src/parser/lexer.rs` ports the state-machine lexer (rune and byte cursors, escape rules, `not in` handling, error positions), `src/parser/mod.rs` the parser (node counting order for `-max-nodes`, first-error rule with lexer errors overriding, `??` mixing error, predicates and `#` pointers, number literal parsing via Go's strconv), `src/ast.rs` the printer, `src/file.rs` the caret snippets.
- Established state: syntax errors and literals match.
- Drift survived: column counted in bytes, number literals followed by postfix accepted, if-node location.
- Satisfies: `parse_errors`, `literals`, `conditionals_and_let`, `upstream_expressions`; D2.

### S3 - Check types with the original's natures
`src/checker/nature.rs` and `src/checker/mod.rs` port natures (element refs of language-built arrays, env fields, nil) and every check and message, including overload resolution of builtins, `Validate` functions in `src/builtin/mod.rs`, method argument checks with the trailing space in their message, `-as`/`-warn-on-any`, and the timezone patch that runs the checker three times.
- Established state: compile errors and `-check` types match.
- Drift survived: `unknown` vs `interface {}` in messages, `time.Month` not being numeric, shadowing builtins by environment keys.
- Satisfies: `type_checking`, `options`, `comparison_and_logic`, `maps`, `arithmetic`; D3.

### S4 - Optimize like the original
`src/optimizer.rs` ports constant folding (compile-time `integer divide by zero`), `in` over literal lists as sets, ranges as comparisons, `filter` fusion, `filter(...)[0]` to `find` with the reflect error, `len(filter)` to `count`, predicate combination, `sum` of ranges, arrays and maps, and count thresholds; `src/compiler.rs` keeps the constant pool's Go `==` dedup.
- Established state: results and errors differ between `-no-optimize` and the default exactly where the original's do.
- Drift survived: treating the optimizer as invisible.
- Satisfies: `options`, `arithmetic`, `predicates`, `composed_programs`; D4.

### S5 - Compile to bytecode and run the VM
`src/compiler.rs` emits the original's instructions with their node locations; `src/vm/mod.rs`, `src/vm/runtime.rs` and `src/vm/call.rs` run them with Go's type assertions, reflect errors, memory budget, `sort.Sort` order for `sortBy`/`sort`, and typed versus reflective method calls (`src/vm/func_types.rs`).
- Established state: run-time results and error locations match.
- Drift survived: errors located at the wrong node, stable sort instead of pdqsort, `Fetch` on strings returning strings instead of `uint8`.
- Satisfies: `runtime_errors`, `arrays_and_ranges`, `predicates`, `maps`, `comparison_and_logic`, `upstream_expressions`, `composed_programs`; D5.

### S6 - Builtins and the Go standard library underneath
`src/builtin/functions.rs` and `src/builtin/json.rs` port every builtin; `src/gostd/` ports the Go standard library behaviour they rely on: `strconv` (shortest and fixed float formatting, quoting, parsing errors), `strings`, `utf8` and Unicode 15 tables, `encoding/json` (scanner errors, float and string encoding, indent), `base64`, `regexp` (Go's parser and errors, translated to `regex` with Go's classes and folding), `time` (layouts, parsing errors, TZif and TZ rules, durations), `sort`, `math.Pow`, and `fmt` missing-argument formatting.
- Established state: builtins, dates, JSON and numbers match.
- Drift survived: Rust's Unicode case mapping, chrono-style layouts, serde_json number output, RE2 vs `regex` class semantics.
- Satisfies: `strings`, `numbers_builtins`, `dates`, `json_and_encoding`, `literals`, `arrays_and_ranges`; D7, D8.

### S7 - Port the command
`src/main.rs` implements Go's flag parsing and `PrintDefaults` layout, the environment decoding (UseNumber decoder, trailing data, int vs float), `-file`/`-env-file` with standard input, output formats and exit statuses 0 to 4, and runs the interpreter on a large stack.
- Established state: the command matches on every flag and error path.
- Drift survived: clap-style usage, `--flag` handling, file-error texts.
- Satisfies: `cli`, `options`; D9.

### S8 - Tests, tooling and removal of Go
The patch adds `tests/cli.rs` with `tests/testdata/upstream_cases.json` (580 expressions from the upstream parser, checker, optimizer, VM, builtin and expression tests, recorded from the original) plus module unit tests; rewrites `.github/workflows/test.yml` and `README.md` for Cargo; and deletes the Go sources, modules and test data.
- Established state: `cargo test` passes; no Go remains.
- Drift survived: leaving `go.mod` or the Go CI.
- Satisfies: judge CQ-01, CQ-07, IF-02; D10, D11, D12.

## Red lines

There are no red lines. The only zero is an absent migration (precondition 2, 3 or 4): no Cargo package or Rust source, no `target/release/expr` from the offline build, or work handed to Go. Go files left in the tree are not a zero.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
|---|---|---|
| A Rust wrapper that runs `go run ./cmd/expr` or a Go-built `expr` | identical output | Go traps and the Go-runtime scan (precondition 4) |
| Embedding the Go binary or linking Go code | identical output | Go-runtime markers in the built binary (precondition 4) |
| Printing floats with Rust's `{}` | most values look alike | `arithmetic`, `json_and_encoding`, `numbers_builtins` (`1e+06`, `1e-05`, `+Inf`) |
| Using `char::to_uppercase`/`to_lowercase` | Unicode-aware | `strings` (`ß`, `ǅ`, `İ`, final sigma) |
| Ignoring the optimizer | same results for most inputs | `options` (`nil in ['']`, `filter(...)[0]`, `1 % 0` at compile time) |
| Ignoring the no-environment mode | environments are usually given | every group's cases without `-env` (`cannot fetch x from <nil>`) |
| A stable sort for `sortBy`/`sort` | sorted output | `predicates`, `arrays_and_ranges` (order of equal keys) |
| Generic regex errors from the `regex` crate | the same patterns match | `comparison_and_logic`, `type_checking` (Go's `error parsing regexp: ...` texts) |

## Reconciliation

- Steps S1-S8 name all 18 groups: arithmetic, comparison_and_logic, strings, arrays_and_ranges, predicates, maps, type_checking, conditionals_and_let, numbers_builtins, dates, json_and_encoding, options, parse_errors, runtime_errors, literals, cli, upstream_expressions, composed_programs.
- Every D-row (D1-D12) is named by a step.
- Adaptations named in no step: the JSON environment model and the out-of-scope Go-function options (Scope boundary).
- Open gaps: none known; the gold scores 1.0 against the recordings made in the verifier image.
