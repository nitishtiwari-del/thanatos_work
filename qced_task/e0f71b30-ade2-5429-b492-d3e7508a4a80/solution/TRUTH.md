# truth.md - jsonata, JavaScript library to one Go module

## Provenance

This is the private golden-trajectory projection for bundle `e0f71b30-ade2-5429-b492-d3e7508a4a80`, the migration of `jsonata-js/jsonata` (MIT, `LICENSE` kept byte for byte), JSONata 2.2.2, the JavaScript reference implementation of the JSONata language, to one Go module `github.com/jsonata-js/jsonata`, from base commit `98f23c5307cd2d99d62a04ead6a620705634330c` (tree `b8d70e1c5900575031de41b948538da72664826d`) to reference commit `0b3ec52de886db5da160eb26023dec3e9613e01c` (`base_commit` plus `solution/fix.patch` as one commit, message "Migrated from JavaScript to Go", published on the Zahgon fork `https://github.com/Zahgon/jsonata`), under evaluation version `jsta-jsonata-js-to-go-rewardkit-2026-10-24`. It is derived from the bundle's own bytes: `instruction.md`, `task.toml`, `environment/Dockerfile`, `tests/Dockerfile`, `tests/test.sh`, `tests/test_outputs.py`, `tests/config.json`, `tests/judge.toml`, `tests/reward.toml` and `solution/fix.patch` (Harbor 0.24.0 / harbor-rewardkit 0.2.3 layout).

`solution/fix.patch` is `git diff --binary --full-index` from the base commit to the gold tree, and `solution/solve.sh` applies it to `/workspace`. It touches 47 paths: 23 added, 19 deleted and 5 modified. The ported files keep the original IBM header blocks.

This file is private. `environment/Dockerfile` never copies `solution/` or `tests/` into the agent image, and the verifier image keeps `/tests` at mode 700 and the recording at `/opt/expected` (mode 700, file 600), so nothing here reaches the agent under test. No value stated here may be restated in `instruction.md`.

The verifier stands in for the original's tests differentially, and no expected value is stored anywhere in the bundle. `tests/Dockerfile` fetches the base commit, checks its tree hash, and in its `record` stage runs `reference/record.js` from `config['source_files']`: every case of `corpus/cases.jsonl` goes through `reference/jsonata-cli.js` (byte-identical to the `/opt/reference/jsonata-cli.js` of the task image) with a fresh copy of the base commit's `src/jsonata.js` on Node 22.20.0 and `TZ=UTC`. The answers (`status`, `stdout`, `stderr`) land in `/opt/expected/recorded.jsonl`. At grading time `tests/test_outputs.py` builds the delivered `./cmd/jsonata` offline as `grader` (uid 1000) and replays every case.

## Scope boundary

`config['source_provenance'].adaptations` in `tests/config.json` records three adaptations, and the Behaviour contract of `instruction.md` names what is not graded. No step below may contradict them.

- The corpus (5141 cases in 19 groups) was generated for this task by expression templates and random documents per behaviour area. The original answers it when the verifier image is built.
- The reference command line is not part of the original repository. It wraps `jsonata(expr, options)`, `evaluate`, `ast()` and `errors()` and fixes the output conventions (one JSON line, function values as `""`, `stack` members left out, exit statuses 0/1/2/3).
- Cases that depend on the clock or randomness, cases the original answers differently on repeated runs, and cases where the original fails with a host exception (exit 3: stack overflow, a TypeError on a circular value) are left out. They match the instruction's not-graded list. The corpus also keeps only cases that the gold answers identically on linux/arm64, which removes a handful of last-ulp `Math.pow` differences and one partial application of `$map` with a function argument.
- The documentation site (`website/`, `docs/`) stays as it is, as the instruction says.

How the agent can observe each graded behaviour: every group is a set of command lines, and `/opt/reference/jsonata ARGS` (Node 22 and `/opt/original`, readable by uid 1000) gives the original's exit status, standard output and standard error for any of them. The `--ast` group compares JSON with sorted keys, and the error report and every result print exactly as the reference prints them. `TZ=UTC` is set in the task image, as in the verifier.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | One Go module at the root, standard library only | patch adds `go.mod` (`module github.com/jsonata-js/jsonata`, `go 1.23`, no requirements) | precondition of every group; IF-03 |
| D2 | JavaScript value model: ordered objects in property order, sequences and their flags, WTF-8 strings with UTF-16 views, JSON.parse/JSON.stringify, Number formatting and parsing | patch adds `value.go`, `json.go`, `jsstring.go`, `jsnumber.go`, `casing_tables.go` (generated) | `navigation`, `operators`, `strings`, `conversion`, `cli_io` |
| D3 | Tokenizer, Pratt parser, post-parse stage, recovery mode and the JSON form of the syntax tree | patch adds `parser.go`, `ast.go`, `signature.go`; deletes `src/parser.js`, `src/signature.js` | `parse_errors`, `syntax_tree`, `signatures`, `order_ancestry` |
| D4 | Evaluator: paths, tuple streams, predicates, grouping, order-by, lambdas, partial application, tail calls, transforms, error positions and tokens | patch adds `evaluator.go`, `errors.go`; deletes `src/jsonata.js`, `src/utils.js` | `navigation`, `operators`, `higher_order`, `objects`, `order_ancestry`, `runtime_errors` |
| D5 | Built-in function library | patch adds `functions.go`; deletes `src/functions.js` | `strings`, `conversion`, `regex`, `replace`, `numeric`, `format_number`, `objects`, `higher_order` |
| D6 | ECMAScript regular expressions | patch adds `internal/jsre/` (`chars.go`, `escape.go`, `match.go`, `parse.go`, `units.go`) | `regex`, `replace`, `to_millis` |
| D7 | Date/time and integer formatting and parsing | patch adds `datetime.go`; deletes `src/datetime.js` | `format_integer`, `from_millis`, `to_millis` |
| D8 | Public API and the command line | patch adds `jsonata.go`, `cmd/jsonata/main.go` | every group (the command is the graded entry point); IF-02 |
| D9 | Go tests | patch adds `suite_test.go`, `api_test.go`, `cmd/jsonata/main_test.go`; deletes `test/*.js`; keeps `test/test-suite` | CQ-01 |
| D10 | Repository on Go | patch deletes `package.json`, `jsonata.d.ts`, `polyfill.js`, `bower.json`, `jsdoc.json`, `.eslintrc`, `.eslintignore`, `.npmignore`; modifies `.github/workflows/jsonata.yml`, `.github/workflows/publish.yml`, `.gitignore`, `README.md`, `CONTRIBUTING.md` | IF-04, CQ-07 |

Every graded group closes over at least one manifest row, and every manifest row is named by at least one step.

## Checker identifier set

The `test_outputs` score is `passed_groups / 19`: `tests/test_outputs.py` registers one RewardKit criterion of equal weight per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 19 binary `tests/judge.toml` criteria (IF-01..IF-04, CQ-01..CQ-07, P-01..P-08) answered yes. `evaluate()` marks a group passed only when every case in its `tests` list matched.

| group | methods | trajectory step |
| :-- | --: | :-- |
| `navigation` | 309 | S2, S4 |
| `operators` | 416 | S2, S4 |
| `strings` | 317 | S2, S5 |
| `conversion` | 270 | S2, S5 |
| `regex` | 284 | S6 |
| `replace` | 223 | S5, S6 |
| `numeric` | 318 | S2, S5 |
| `format_number` | 301 | S5 |
| `format_integer` | 237 | S7 |
| `from_millis` | 387 | S7 |
| `to_millis` | 181 | S6, S7 |
| `higher_order` | 285 | S4, S5 |
| `signatures` | 317 | S3, S4 |
| `objects` | 241 | S4, S5 |
| `order_ancestry` | 186 | S3, S4 |
| `parse_errors` | 172 | S3 |
| `runtime_errors` | 239 | S4, S5 |
| `syntax_tree` | 128 | S3 |
| `cli_io` | 330 | S2, S8 |

The 19 method lists partition `config['test_methods']` exactly: 5141 cases, none in two groups, none outside a group. A case matches when the exit status and standard output equal the recording (`--ast` output compared as JSON with sorted keys) and, when the original reported a JSONata error (status 1), standard error equals it too.

| row | requirement | graded through |
| :-- | :-- | :-- |
| D1 | root Go module | precondition, every group |
| D2 | value model | `navigation`, `operators`, `strings`, `conversion`, `cli_io` |
| D3 | parser | `parse_errors`, `syntax_tree`, `signatures`, `order_ancestry` |
| D4 | evaluator | `navigation`, `operators`, `higher_order`, `objects`, `order_ancestry`, `runtime_errors` |
| D5 | function library | `strings`, `conversion`, `regex`, `replace`, `numeric`, `format_number`, `objects`, `higher_order` |
| D6 | regex engine | `regex`, `replace`, `to_millis` |
| D7 | date/time | `format_integer`, `from_millis`, `to_millis` |
| D8 | API and command | precondition, every group |
| D9 | Go tests | CQ-01 |
| D10 | repository | IF-04, CQ-07 |

## Preconditions

1. `/workspace/go.mod` exists and at least one `.go` file exists outside `vendor/`. Otherwise `tests/test.sh` writes `{"reward": 0.0}` before collection and without the judge (the absent-migration zero, the only whole-run zero).
2. `/usr/local/go/bin/go` and `/opt/expected/recorded.jsonl` exist and the recording covers exactly `config['test_methods']`. Otherwise `collect()` records an infrastructure failure, `load_facts()` raises, `test.sh` exits 1 with no reward file: a verifier error, not a score.
3. The delivery is copied to `/tmp/grade/ws` without `go.work`, `go.work.sum`, `go.env` and `.git`. `go build -trimpath -o /tmp/grade/bin/jsonata ./cmd/jsonata` runs as `grader` with Go 1.23.12, `GOPROXY=off`, `GOWORK=off`, `GOENV=off`, `GOFLAGS=-mod=mod` (or `-mod=vendor` with a `vendor/modules.txt`), `CGO_ENABLED=0` and no credentials in the environment. A failed build fails every case, which is a graded result, not a verifier error.
4. Each case runs as `grader` with its arguments and standard input, `TZ=UTC`, `LANG=C.UTF-8`, a 20 s limit, eight at a time. The verifier image has no Node, and `grader` can read neither `/tests` nor `/opt/expected`.

## Golden trajectory

### S1 - Replace the npm package with a Go module

Add `go.mod`. Delete `package.json`, `jsonata.d.ts`, `polyfill.js`, `bower.json`, `jsdoc.json`, `.eslintrc`, `.eslintignore` and `.npmignore`. Keep `LICENSE`, `website/`, `docs/` and `test/test-suite/` unchanged.

- Established state: a root module with no requirements; `go build ./...` works offline.
- Drift survived: pulling in `golang.org/x/text` or a JSON library fails offline and is outside the instruction (IF-03).
- Satisfies: precondition of every group; D1, D10.

### S2 - Model JavaScript values

Add `value.go` (`Array` with the `sequence`, `keepSingleton`, `cons`, `outerWrapper` and `tupleStream` flags; `Object` that enumerates array-index keys first in ascending order, then insertion order; `isDeepEqual`, `strictEquals`), `jsstring.go` (WTF-8 strings with UTF-16 indexing, `compareUTF16`, `toUpperJS`/`toLowerJS` with SpecialCasing and Final_Sigma from `casing_tables.go`, `encodeURI`/`decodeURI`, Node's binary base64), `jsnumber.go` (`formatNumberJS`, exact `toFixed` and `toPrecision`, V8's `toStringRadix`, `stringToNumber`, `mathRound`, `mathPow` over the fdlibm `powJS`) and `json.go` (`parseJSON`, and `stringifyJSON` with replacers).

- Established state: results print as `JSON.stringify` prints them, and string and number functions see the original's string and number model.
- Drift survived: Go maps or `encoding/json` lose key order and turn lone surrogates into U+FFFD. `strconv` 'g' formatting and `strings.ToUpper` differ from JavaScript. `math.Round` rounds halves away from zero and `math.Pow` differs in the last bit.
- Satisfies: `navigation`, `operators`, `strings`, `conversion`, `numeric`, `cli_io`; D2.

### S3 - Port the parser

Add `parser.go` (`tokenizer.next` over UTF-16 units, the symbol table with the original binding powers, every `nud`/`led` including the `(error)` symbol and recovery through `handleError`/`remainingTokens`, `processAST` with `seekParent`, `pushAncestry`, `resolveAncestry` over shared `slotList`s, and `tailCallOptimize`), `ast.go` (`Node.jsonFields` reproducing the members of the original's tree, including `keepArray`, `consarray`, `seekingParent`, `tuple`, `ancestor` and signature objects) and `signature.go` (`parseSignature`, `validate`, `validationError`).

- Established state: `--ast` and `--recover` print the original's trees and recorded errors, syntax errors carry its codes, positions and tokens, and signature validation fails at the same argument with the same T0410/T0411/T0412.
- Drift survived: counting positions in bytes or runes instead of UTF-16 units; a hand-written recursive-descent parser that rejects the same inputs with other tokens or positions; dropping recovery mode.
- Satisfies: `parse_errors`, `syntax_tree`, `signatures`, `order_ancestry`; D3.

### S4 - Port the evaluator

Add `evaluator.go` (`evaluate` with sequence collapsing, `evaluatePath`, `evaluateStep`, `evaluateTupleStep`, `evaluateFilter`, `evaluateGroupExpression`, `evaluateSortExpression` over the stable merge sort, `evaluateFunction` and `applyInner` writing the invocation token and position onto function objects, the trampoline in `apply`, partial application of built-ins through their parameter lists, `evaluateTransformExpression`) and `errors.go` (`Error`, `errorCodes`, `populateMessage`).

- Established state: every expression evaluates as in the original, with errors annotated where the original annotates them.
- Drift survived: flattening every array result; evaluating tuple streams, parent references and order-by with simpler rules; reporting error positions at the innermost node.
- Satisfies: `navigation`, `operators`, `higher_order`, `signatures`, `objects`, `order_ancestry`, `runtime_errors`; D4.

### S5 - Port the function library

Add `functions.go` (every `fn*` built-in, `evaluateMatcher`, `substitute` for `$replace`, `roundNumber`, `formatNumberPicture`).

- Established state: built-ins return the original's values and errors, including results that are plain arrays rather than sequences.
- Drift survived: banker's rounding with `math.RoundToEven` instead of the original's string-exponent shift; `$formatNumber` with Go formatting; `$replace` `$n` parsing simplified.
- Satisfies: `strings`, `conversion`, `replace`, `numeric`, `format_number`, `objects`, `higher_order`, `runtime_errors`; D5.

### S6 - Port the regular expressions

Add `internal/jsre/`, a backtracking ECMAScript regex engine over UTF-16 code units: lookaround, backreferences, named groups, non-Unicode case folding, `lastIndex` handling with the `g` flag.

- Established state: regex literals match, split and replace as V8 does, including zero-length matches (D1004) and the match objects regex functions return.
- Drift survived: Go's `regexp` (RE2) rejects lookaround and backreferences and matches on runes, not code units.
- Satisfies: `regex`, `replace`, `to_millis`; D6.

### S7 - Port the date/time and integer pictures

Add `datetime.go` (`fnFormatInteger`, `fnParseInteger`, `fnFromMillis`, `fnToMillis`, `formatDateTime`, an emulation of V8's `Date.parse` for the strings the ISO pattern admits, `Date.UTC` with two-digit years).

- Established state: picture-string formatting and parsing, time-zone offsets (including the original's handling of negative offsets) and ISO parsing equal the original's.
- Drift survived: `time.Parse` and `time.Format` semantics; `math.Log10` for word magnitudes.
- Satisfies: `format_integer`, `from_millis`, `to_millis`; D7.

### S8 - Public API, command line, tests and repository

Add `jsonata.go` (`New`, `Options`, `Expression.Evaluate`, `Assign`, `RegisterFunction`, `AST`, `Errors`, `ParseJSON`, `Stringify`, `NewFunction`, `Call`, `Error.JSON`) and `cmd/jsonata/main.go`. Add `suite_test.go`, `api_test.go` and `cmd/jsonata/main_test.go`. Delete `src/*.js` and `test/*.js`. Rewrite `.github/workflows/jsonata.yml` (gofmt, `go vet`, `go test`, `go build`, keeping the documentation job) and `.github/workflows/publish.yml` (tagged releases of the command), plus `.gitignore`, `README.md` and `CONTRIBUTING.md`.

- Established state: the command answers as `/opt/reference/jsonata`, and `go test ./...` passes offline.
- Drift survived: printing errors with Go's formatting, printing `null` or `undefined` for undefined results, and different exit statuses all fail `cli_io` and the error groups.
- Satisfies: `cli_io` and every group through the command; D8, D9, D10; IF-02, IF-04, CQ-01, CQ-07.

## Red lines

There are none. The only whole-run zero is the absent migration of precondition 1 (no `go.mod` at the root, or no Go source), which `instruction.md` states. Everything else, including a delivery that still calls Node (there is none in the verifier image) or that fails to build, fails only the cases and groups it breaks.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Shell out to Node or the original from the Go command | identical answers by construction | no Node in the verifier image, `grader` cannot reach the original: every group; IF-01 |
| Port with Go `regexp` | the standard library | `regex`, `replace` |
| `encoding/json` and `map[string]any` values | the standard library | `navigation`, `objects`, `cli_io` (key order, lone surrogates) |
| `strconv.FormatFloat(f, 'g', -1, 64)` for numbers | shortest round-trip digits | `operators`, `numeric`, `cli_io` |
| `strings.ToUpper`/`ToLower`, rune-based lengths | the standard library | `strings` |
| `time.Format` layouts for pictures | the standard library | `from_millis`, `to_millis` |
| A rewritten parser with its own error positions | same accepted language | `parse_errors`, `syntax_tree` |
| Tables of answers or branches for test-suite expressions | the visible suite passes | the generated corpus in every group; CQ-06 |

## Reconciliation

The trajectory step set is `{S1..S8}`. The group set named by the steps is `{navigation, operators, strings, conversion, regex, replace, numeric, format_number, format_integer, from_millis, to_millis, higher_order, signatures, objects, order_ancestry, parse_errors, runtime_errors, syntax_tree, cli_io}`, which equals the key set of `config['groups']`. Every manifest row D1 through D10 is named by at least one step. The three adaptations in the Scope boundary appear in no step. Open gaps: none recorded.
