# truth.md - nunjucks, JavaScript template engine to a Go module

## Provenance

This is the private golden-trajectory projection for bundle `f8103526-1856-588c-a883-097dda44d232`: the migration of `mozilla/nunjucks` (BSD-2-Clause, `LICENSE` kept byte for byte) from the nunjucks 3.2.4 JavaScript template engine to one Go module, `module github.com/mozilla/nunjucks`, `go 1.23`, standard library only, from base commit `a3e90a92a1e38217bd9631f4cf60b010780d41a7` (tree `a925e82bf56517840c0482f54ae8e29e745a0232`) to reference commit `824a663c5b4414ffc9fca8c0df362f13a846dff7`, under evaluation version `njks-nunjucks-js-to-go-rewardkit-2026-10-24`. It is derived from the bundle bytes: `instruction.md`, `task.toml`, `environment/Dockerfile`, `tests/Dockerfile`, `tests/test.sh`, `tests/test_outputs.py`, `tests/config.json`, `tests/judge.toml`, `tests/reward.toml` and `solution/fix.patch` (Harbor 0.24.0 / harbor-rewardkit 0.2.3 layout). The reference commit is `base_commit` plus `solution/fix.patch` as one commit (author Priyanshu Shroti, message "Migrated from JavaScript to Go"); the coordinator publishes it on the Zahgon fork and may rebuild it, in which case `metadata.reference_commit` is updated.

`solution/fix.patch` is `git diff --binary --full-index` from the base commit to the gold tree, and `solution/solve.sh` applies it to `/workspace` with `git apply --binary`. It touches 113 paths: 30 added, 77 deleted and 6 modified.

This file is private. `environment/Dockerfile` never copies `solution/` or `tests/` into the agent image, and the verifier image keeps `/tests` at mode 700 and the recordings at `/opt/expected.json` mode 600, so nothing here reaches the agent under test. No value stated here may be restated in `instruction.md`.

The verifier stands in for the original test suite differentially, and no expected value is stored in the bundle. `tests/Dockerfile` fetches the base commit, checks its tree hash, installs its runtime dependencies with `npm ci --omit=dev` from its own `package-lock.json` on Node 22.20.0, and runs `grader/record.js` (from `config['source_files']`) over the whole corpus `corpus/cases.json`: each case's files are written under `/tmp/njk-cases/<case>/t`, its context to `ctx.json`, and `reference/render.js` (byte-identical to `/opt/reference/render.js` of the agent image) runs with that directory as working directory. Stdout, stderr and exit status per case are kept in `/opt/expected.json`; Node is not copied into the final image. At grading time the delivered `./cmd/nunjucks-render` is built and run as `grader` (uid 1000) in the same directories, and the three values must be byte-identical.

## Scope boundary

`config['source_provenance'].adaptations` records three adaptations: the command line is the graded surface (render.js is the original library behind the same flags), the corpus is the upstream mocha suite's JSON-expressible renders plus generated edge cases, kept only where the original finishes deterministically with exit status 0 or 1 without an uncaught asynchronous exception, and recordings are made at image build. The instruction's not-graded list (usage-error wording, printed function values, inputs on which the original does not finish, exhausts memory or crashes asynchronously, and precompilation, browser builds, Express, watching and asynchronous loaders/filters/extensions) all applies: no case prints a function's source text, no case has exit status 2, and no case includes a template that fails to compile (the original then prints `null` and crashes after its render returned).

How the agent can observe each graded behaviour: every case is one invocation of the reference command line. Running `/opt/reference/nunjucks-render` (or `node /opt/reference/render.js` with `NUNJUCKS_HOME=/opt/original`) with the same flags, files and JSON context in any directory shows the exact stdout, stderr and exit status the delivery must produce; template paths in messages are the absolute paths the loader resolves, which are the same for both programs in the same directory. The original's sources under `/opt/original/nunjucks/src` and its mocha suite under `/opt/original/tests` document the rest.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | One Go module at the root, standard library only | patch adds `go.mod` (`module github.com/mozilla/nunjucks`, `go 1.23`, no require) | precondition, every group |
| D2 | JavaScript value model: values, ToString/ToNumber/ToPrimitive, + and arithmetic, loose and strict equality, relational comparison, UTF-16 strings in WTF-8, key order of objects | patch adds `js/value.go`, `js/ops.go`, `js/str.go`, `js/errors.go` | `operators_coercion`, `context_json`, `truthiness_conditionals`, `undefined_handling` |
| D3 | Number formatting and parsing exactly as V8: shortest round-trip toString, toFixed/toPrecision/toExponential half-up on the exact binary value, radix toString (DoubleToRadixCString), parseInt/parseFloat, fdlibm pow, explicit rounding against fused multiply-add | patch adds `js/number.go`, `js/pow.go` | `numbers_output`, `js_methods` |
| D4 | ECMAScript regular expressions (backtracking, Annex B, UTF-16, i/m/g/y flags, named groups, lookbehind) with V8's SyntaxError texts; String/Array/Number/Boolean/Object/RegExp prototype methods; JSON.parse/stringify; encodeURIComponent; full Unicode case mapping | patch adds `js/regexp.go`, `js/strings.go`, `js/props.go`, `js/json.go`, `js/casing.go` | `regex`, `js_methods`, `string_filters`, `collection_filters` |
| D5 | Lexer and parser, including tag customisation, whitespace control, raw/verbatim and every parser error text and position | patch adds `lexer.go`, `parser.go`, `nodes.go`, `transformer.go` | `whitespace`, `parse_errors` |
| D6 | Compiler emulating the generated JavaScript: function scopes and closures (frame, lineno, colno, buffers), continuation-passing include/import/extends/block/super, JavaScript precedence over emitted operator text, compile-time and runtime frames | patch adds `compiler.go`, `expr.go`, `runtime.go` | `operators_coercion`, `loops`, `macros_scoping`, `inheritance`, `include_import`, `runtime_errors` |
| D7 | Environment, Template, Context, FileSystemLoader, template cache, TemplateError Update/prettify and the dev option | patch adds `environment.go`, `errors.go` | `include_import`, `inheritance`, `runtime_errors`, `parse_errors` |
| D8 | Built-in filters, tests and globals, autoescaping and SafeString propagation | patch adds `filters.go`, `tests.go` (tests and globals) | `string_filters`, `collection_filters`, `autoescape`, `truthiness_conditionals`, `loops` |
| D9 | Jinja compatibility layer | patch adds `compat.go`; `parser.go` slice syntax | `jinja_compat` |
| D10 | `nunjucks-render` command with the reference flags, stdout/stderr/exit status | patch adds `cmd/nunjucks-render/main.go` | precondition (must build), every group |
| D11 | Go tests replacing the mocha suite | patch adds `nunjucks_test.go`, `js/js_test.go`, `cmd/nunjucks-render/main_test.go`, `cmd/nunjucks-render/testdata/upstream.json`; keeps `tests/templates/` | judge CQ-01 |
| D12 | JavaScript stack retired, docs and CI on Go | patch deletes `nunjucks/`, `bin/`, `scripts/`, `bench/`, `samples/`, `tests/*.js`, `tests/browser/`, `tests/test-node-pkgs/`, `package.json`, `package-lock.json`, `.babelrc`, `.npmignore`, `eslint.config.js`, `bower.json`, `codecov.yml`; modifies `README.md`, `CONTRIBUTING.md`, `MAINTENANCE.md`, `CHANGELOG.md`, `.gitignore`, `.github/workflows/tests.yml`; adds `doc.go` | judge IF-02, CQ-07 |

## Checker identifier set

The `test_outputs` score is `passed_groups / 18`: `tests/test_outputs.py` registers one RewardKit criterion of equal weight per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 19 binary `tests/judge.toml` criteria (IF-01..IF-04, CQ-01..CQ-07, P-01..P-08) answered yes. A group passes only when the command built and every case id in its `tests` list matched the recording exactly (stdout bytes, stderr bytes, exit status).

| group | methods | trajectory step |
| :-- | --: | :-- |
| `autoescape` | 215 | S6 |
| `collection_filters` | 280 | S6 |
| `context_json` | 120 | S2, S7 |
| `include_import` | 187 | S5 |
| `inheritance` | 139 | S5 |
| `jinja_compat` | 206 | S8 |
| `js_methods` | 163 | S2 |
| `loops` | 323 | S4 |
| `macros_scoping` | 255 | S4 |
| `numbers_output` | 259 | S2 |
| `operators_coercion` | 380 | S4 |
| `parse_errors` | 279 | S3 |
| `regex` | 247 | S2 |
| `runtime_errors` | 218 | S5 |
| `string_filters` | 305 | S6 |
| `truthiness_conditionals` | 260 | S6 |
| `undefined_handling` | 245 | S4 |
| `whitespace` | 267 | S3 |

The eighteen method lists partition `config['test_methods']` exactly: 4348 cases, none in two groups and none outside a group. Cases are single invocations; most templates print several values separated by `|`, so one case often checks a dozen behaviours.

## Preconditions

1. `/workspace/go.mod` exists and a `.go` file exists outside `vendor/`. Otherwise `tests/test.sh` writes `{"reward": 0.0}` before collection and without the judge (absent migration, a graded zero).
2. `/opt/expected.json` holds a recording for every case and `/usr/local/go/bin/go` exists. Otherwise `collect()` raises, `test.sh` exits 1 with no reward file, and the run is ungraded (verifier error).
3. The delivery is copied to `/tmp/grade/ws` without `.git`, `go.work`, `go.work.sum`, `go.env` and other build hooks, owned by `grader`, and `go build -o /tmp/grade/bin/nunjucks-render ./cmd/nunjucks-render` runs as `grader` with Go 1.23.12, `GOPROXY=off`, `GOFLAGS=-mod=mod` (or `-mod=vendor` with a `vendor/modules.txt`), `GOWORK=off`, `GOENV=off`, `CGO_ENABLED=0`. If it fails, `--gate` exits 10 and `test.sh` writes `{"reward": 0.0}` (absent migration, a graded zero stated in the instruction).
5. Node is not installed in the verifier image. `node`, `nodejs`, `npm`, `npx`, `corepack`, `yarn`, `pnpm`, `bun` and `deno` in `/opt/node-trap/bin` (first on the build and case `PATH`) and in `/usr/local/bin`, and `/opt/node/bin/node`, are traps that record each call in `/var/lib/node-trap` (mode 1733). Any hit makes `--gate` exit 10: the command handed the work to the original JavaScript, an absent migration.
4. Each case runs as `grader` in `/tmp/njk-cases/<case>` with `PATH=/usr/bin:/bin`, `HOME=/tmp`, `TZ=UTC`, `LANG=C.UTF-8`, 20 s timeout and 8 in parallel; a timeout is a failed case.

## Golden trajectory

### S1 - Replace the npm package with a Go module and retire the JavaScript stack

The patch adds `go.mod` and `doc.go`, deletes the JavaScript engine (`nunjucks/index.js`, `nunjucks/src/*.js`), `bin/precompile`, the build and test scripts, the mocha suite files, the samples and benchmarks and every npm manifest, and moves `README.md`, `CONTRIBUTING.md`, `MAINTENANCE.md`, `CHANGELOG.md` and `.github/workflows/tests.yml` to `go vet ./...` and `go test ./...`. `docs/` and `LICENSE` are untouched.
- Established state: a standard-library module with no JavaScript implementation left.
- Drift survived: keeping `nunjucks/src` or `package.json` "for reference", which the judge's IF-02 marks down.
- Satisfies: precondition 1; D1, D12.

### S2 - Model JavaScript values in Go

`js/value.go`, `js/ops.go`, `js/str.go`, `js/number.go`, `js/pow.go`, `js/props.go`, `js/strings.go`, `js/regexp.go`, `js/json.go`, `js/casing.go` and `js/errors.go` implement the values a template sees with V8's observable behaviour: shortest round-trip number output with the 1e21 and 1e-7 switch points, `toFixed`/`toPrecision`/`toExponential` rounding half-up on the exact binary value, `DoubleToRadixCString` for radix output, fdlibm `pow` (Go's `math.Pow` differs in the last place, e.g. `2 ** 0.2`), explicit `float64` conversions so that arm64 fused multiply-add cannot change digits, UTF-16 strings stored as WTF-8 so lone surrogates survive and print as U+FFFD, SpecialCasing (`ß` to `SS`, final sigma), a backtracking ECMAScript regex engine with V8's SyntaxError texts, `JSON.parse` keeping key order with index keys first, and V8's TypeError texts (`Cannot read properties of null (reading 'x')`, `#<Object>` keys, `x is not a function`).
- Established state: every JavaScript operation the original performs has a Go counterpart with the same result and error text.
- Drift survived: `strconv`, `regexp`, `strings.ToUpper`, `encoding/json` into maps, and `math.Pow` all differ on corpus cases.
- Satisfies: `numbers_output`, `js_methods`, `regex`, `context_json`; D2, D3, D4.

### S3 - Port the lexer and parser

`lexer.go` tokenizes in UTF-16 code units with the original column arithmetic, custom tags, trimBlocks (including CRLF), lstripBlocks and regex literals; `parser.go` ports every parse method with its exact error text and 1-based position, the `TypeError` the original raises on a missing token (`Cannot read properties of null (reading 'type')`), the `pushToken` error of `a not b`, the raw/verbatim scanner (whose `backN` over a newline fails as in the original), and the set-block quirk that ignores `-%}`. `transformer.go` lifts `super()` (including the outer block's symbol inside nested blocks) and converts statements around async tags.
- Established state: identical trees and identical syntax errors.
- Drift survived: counting columns in bytes or runes, or reporting parser errors with Go wording.
- Satisfies: `whitespace`, `parse_errors`; D5.

### S4 - Compile to closures that behave like the generated JavaScript

`compiler.go` and `expr.go` compile the tree the way `nunjucks/src/compiler.js` emits code: activations per generated function hold `frame`, `lineno`, `colno` and the output buffer, macros and callers close over the defining function (so a caller sees the macro's frame), compile-time frames bind loop variables and macro arguments to slots, array-destructuring loops set the runtime variable `[object Object]`, single-name loops over objects do not iterate, `loop.*` is written through dotted frame paths (a `loop` set to a number makes the next binding throw), and expressions are regrouped with JavaScript precedence over the emitted text (`not 1 == 2`, `1 ~ 2 + 3`, `1 < 2 < 3`, `--x` as a SyntaxError). `runtime.go` ports frames, keyword arguments, `makeMacro`, `memberLookup` (bound wrappers whose source text prints as the original's arrow function), `callWrap`, `suppressValue`, `ensureDefined` and `inOperator`.
- Established state: scoping, side-effect order and coercions match the original.
- Drift survived: a conventional AST interpreter with Python-like precedence and lexical scoping.
- Satisfies: `operators_coercion`, `loops`, `macros_scoping`, `undefined_handling`; D6.

### S5 - Reproduce template loading and error propagation

`environment.go` ports `getTemplate` (cache keyed by the resolved name, relative names against the parent's path, `{raw: ...}` names, noop template for `ignore missing`), `render`, `getExported` (raw compile errors, `push()` without write isolation for `with context`), and `errors.go` ports `TemplateError`, `Update`, `handleError` and `_prettifyError`. Because the rest of a template runs inside the callbacks of an include, import, extends or block, an error after an include is caught by the included template's root and wrapped again on the way out; the gold keeps that continuation structure, so messages like `(a.njk) [Line 1, Column 4]\n  Template render error: (a.njk)\n  Template render error: (b.njk)\n  Error: ...` match, and runtime positions keep the original's 0-based line of the last call.
- Established state: identical nesting of error messages, with and without `--dev`.
- Drift survived: returning the first error unwrapped, or adding the template path once.
- Satisfies: `include_import`, `inheritance`, `runtime_errors`; D7.

### S6 - Port filters, tests, globals and autoescaping

`filters.go` ports every built-in filter with the JavaScript methods it calls (so `5 | upper` fails with `str.toUpperCase is not a function`), `copySafeness`, `makeMacro`-based `sort` and `int` keyword arguments, `groupby` objects with index keys first, `dictsort` on the prototype-free for-in, `urlize` and `striptags` regexes, and `dump` through `JSON.stringify` with indentation. `tests.go` ports the tests (`odd` on negative numbers, `iterable` TypeErrors) and the `range`, `cycler` and `joiner` globals.
- Established state: identical filter output, safeness and errors.
- Drift survived: Jinja-like filter semantics, `strings.Title`, or Go sorting of mixed types.
- Satisfies: `string_filters`, `collection_filters`, `autoescape`, `truthiness_conditionals`; D8.

### S7 - Build the command

`cmd/nunjucks-render/main.go` parses the reference flags, reads the JSON context with `js.ParseJSON` (key order, repeated keys, lone surrogates), builds one environment, installs the Jinja layer on request, prints the rendered text (lone surrogates as U+FFFD) or `String(error)` and a newline on stderr with exit 1, and usage errors with exit 2.
- Established state: the graded command, built offline.
- Drift survived: decoding the context into `map[string]any`, which loses key order.
- Satisfies: precondition 3, `context_json`; D10.

### S8 - Port the Jinja compatibility layer and the tests

`compat.go` ports `True`/`False`/`None`, `memberLookup` with Python list and dict members (`obj || {}` turns falsy values into an empty object), and `sliceLookup`; `parser.go` adds the slice syntax in compatibility mode. `nunjucks_test.go`, `js/js_test.go` and `cmd/nunjucks-render/main_test.go` replace the mocha suite: the 571 renders of the upstream suite are replayed from `cmd/nunjucks-render/testdata/upstream.json` against `tests/templates/`.
- Established state: compatibility mode and a Go test suite.
- Drift survived: applying the compatibility layer always, or never.
- Satisfies: `jinja_compat`; D9, D11.

## Red lines

There are no red lines. The only whole-run zero is the absent migration of preconditions 1, 3 and 5: no Go module or Go code at the root, a `./cmd/nunjucks-render` that does not build, or a command that calls Node (the work handed to the original JavaScript). JavaScript files left in the tree are not a zero; they cost the judge's IF-02. Every other failure costs only the groups whose cases it breaks.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Keep `nunjucks/src` and shell out to Node | identical output by construction | precondition 5 (Node traps, absent migration); IF-01, IF-02 |
| Interpret the AST with Python/Jinja operator precedence | the parse tree is the template's structure | `operators_coercion` (`not a == b`, `~` with `+`, chained comparisons) |
| `strconv.FormatFloat` / `math.Pow` / plain float arithmetic | correct IEEE results | `numbers_output` (1e21 switch, radix digits, fdlibm pow, FMA on arm64) |
| Go `regexp` for regex literals and filter regexes | the standard library | `regex` (lookaround, backreferences, `\s` set, sticky and lastIndex), `string_filters` (`urlize`) |
| Go strings as UTF-8 runes | idiomatic Go | `js_methods`, `string_filters`, `context_json` (lengths, slices, surrogates) |
| `encoding/json` into `map[string]any` for the context | the standard library | `context_json`, `loops` (key order, index keys first) |
| Report each error once with its own template path | cleaner messages | `runtime_errors`, `include_import`, `inheritance`, `parse_errors` |
| Lexical scoping for macros and callers | how Jinja behaves | `macros_scoping` (caller sees the macro's frame, macros do not see loop variables) |
| Iterate objects in `for x in obj` | intuitive | `loops` (single-name loops over objects run the else branch) |

## Reconciliation

The trajectory step set is `{S1..S8}`. The group set named by the steps is `{autoescape, collection_filters, context_json, include_import, inheritance, jinja_compat, js_methods, loops, macros_scoping, numbers_output, operators_coercion, parse_errors, regex, runtime_errors, string_filters, truthiness_conditionals, undefined_handling, whitespace}`, which is exactly the key set of `config['groups']`. Every manifest row D1 through D12 is named by at least one step (D1, D12 by S1; D2, D3, D4 by S2; D5 by S3; D6 by S4; D7 by S5; D8 by S6; D10 by S7; D9, D11 by S8).

The three adaptations in the Scope boundary section appear in no step. Open gaps: none recorded; the rejected routes are reasoned from the corpus and the gold, not measured against negative controls.
