# twig.js JavaScript to Go migration: reference and grading truth

## Migration

The starting repository is `twigjs/twig.js` 3.0.0 (BSD-2-Clause) at base commit
`227c88120a4232f42899af839a6be1b849131fe3` (tag `v3.0.0`, 2026-03-26). The reference migration is
`Zahgon/twig.js` at `a604e6dca30b292efa3b8acda3cba6afb892b198` on branch `main` (`59ad57f7`, the port, then `a604e6dc`, which fixes ToPrimitive on objects with their own toString or valueOf), two commits on the
base ("Migrated this repo from JavaScript to Go"). The fork's `master` is upstream's `master`
(`fc169f57`, 74 commits past the base) and is not the reference.

The commit deletes the JavaScript package (`src/`, `test/`, `test-ext/`, `demos/`, `bin/`, `lib/`,
`node/`, `package.json`, `package-lock.json`, `webpack.config.js`, `eslint.config.mjs`,
`.npmignore`, `.travis.yml`, `ASYNC.md`), replaces the Node.js test workflow with a Go one, updates
`README.md`, `.github/contributing.md`, `.gitignore` and `.editorconfig`, and keeps `LICENSE`,
`UPGRADING.md` and `docs/` (the documentation site, which has its own `package.json` and deploy
workflow). It adds a Go module, `github.com/twigjs/twig-go` (package `twig`), with no dependencies.
The module ports `src/`: the tokenizer, the expression parser and operators, the tags, filters,
functions and tests, path handling, the Node.js filesystem loader, and the synchronous behaviour of
`twig.async.js`. It also ports the locutus 3.0.14 functions twig.js uses (`date`, `strtotime`,
`sprintf`, `vsprintf`, `round`, `strip_tags`, `min`, `max`, `boolval`) and the runtime behaviour
twig.js inherits from Node.js 24.22.1: value conversions and number printing, `Date`, `JSON.parse`
and `JSON.stringify`, array sorting, regular expressions (translated to RE2) and ICU 78.3 case
mapping, whose tables (`strcase_tables.go`, 3,705 lines) were generated in the pinned Node.js image.
It has 13,257 lines of Go in 18 files and 260 lines of Go tests in 2 files. The tests run over
`testdata/upstream.jsonl`, which holds the 793 cases from twig.js's own test suite that the corpus
keeps, with the original's results. The commit changes 207 files (14,412 insertions, 44,309
deletions). The patch is a reference solution, not a source of expected output at grading time.

## Behaviour contract

A graded case is a list of templates, an optional template file and a JSON context
(`gen/dsl.py`). It is run twice from the same data. In JavaScript, against `/opt/original`, each
template is compiled with `Twig.twig({id, data, rethrow: true, ...})` in order, the file with
`Twig.twig({path, async: false, rethrow: true, ...})`, and the last one is rendered with
`String(template.render(JSON.parse(context)))`. In Go, the case calls the API the instruction
states: the reference's exported declarations, which `gen/api_contract.py --check` keeps equal to
the instruction. The cases of a group form one Go probe program. A case prints one line: `OK` and
the JSON-quoted rendered text, or `ERR` and the JSON-quoted `String(e)` of the first exception
(`Error()` in Go). On both sides, a lone UTF-16 surrogate prints as U+FFFD. Every case runs in its
own process with `TZ=UTC` and `LANG=C.UTF-8`, in a fresh directory holding the case's template
files. The rows of a case are its exit code, its number of output lines and each line, compared as
SHA-256 digests.

`/opt/original` is the observable specification, including what twig.js takes from locutus and
the runtime, and its quirks, such as the JavaScript `TypeError`s twig.js raises by accident. Not
graded: the AJAX loader, the precompiler, asynchronous rendering, the extension API
(`Twig.extend`), `random` with more than one choice, and anything that depends on the current time.

The hard part is that twig.js's semantics are JavaScript's: operators and comparisons coerce as
JavaScript does, numbers print as V8 prints them, objects keep JavaScript's key order, and
`undefined` and `null` stay apart. locutus's PHP emulation has its own edge behaviour (relative
date strings and their failures, `date` format characters, `sprintf` padding and precision, `round`
modes). The error texts include template positions and the exceptions twig.js raises from its own
bugs. A port that follows PHP Twig, Go's template conventions or Go's own number formatting drifts on
these cases.

## Corpus and floor

`gen/corpus.py WORK` (seed `twig.js-3.0.0`) generated 1,800 cases in 17 groups, each from its own
seeded stream. `expr_arith`, `expr_compare`, `expr_access`, `filters_string`, `filters_collection`,
`filters_number`, `dates`, `strtotime`, `control_tags` and `errors` have 110 generated cases each;
`tests_ops`, `escaping`, `whitespace`, `macros`, `inheritance`, `include_embed` and `functions`
have 100 each. To these it adds 796 seed cases from the repository's own mocha tests (`test/*.js`,
BSD-2-Clause). A mocha `--require` hook (`gen/seedlog.cjs`) logged every `twig()` and `render()`
call, `gen/seeds2cases.py` converted the calls, and `dsl.seed_group` assigned them to groups.

A second seeded stream per group, `<seed>:<group>:hard`, adds 1,680 harder cases to 13 groups
(`gen/g_hard_expr.py`, `gen/g_hard_fmt.py`, `gen/g_hard_tpl.py`, `gen/g_hard_misc.py`): 150 each to
`expr_compare`, `tests_ops`, `strtotime`, `whitespace`, `inheritance` and `errors`, 120 each to
`expr_arith`, `filters_number`, `macros` and `functions`, and 100 each to `expr_access`, `dates`
and `include_embed`. They combine features in whole templates and push values through what twig.js
takes from the runtime and locutus: JavaScript's built-in methods reached by attribute access, how
V8 prints numbers, functions and dates (years before 1 among them), `$` patterns in
`number_format`'s separators, the `round` filter's `Math` methods, locutus's `sprintf` limits,
regular expressions and their syntax errors (V8's "Range out of order in character class" among
them), parents made by `template_from_string`, macro defaults that read other arguments, and the
TypeErrors twig.js raises from its own code. The first stream is unchanged, so the earlier 2,596
cases are byte for byte the same, for 4,276 cases in all. The generators never offer `random` more
than one choice. Cases that read the clock are removed by the filter below.

A third seeded stream, `<seed>:<group>:xhard` (`gen/g_hard3.py`), adds 180 cases to four groups: 60
to `filters_collection` and 40 each to `expr_arith`, `macros` and `include_embed`. It covers numeric
strings outside the double range through every operator, `sort` over mixed values with nulls, `merge`
with a missing argument, hashes with a `_keys` key, macro and parameter names that `Object.prototype`
already has, and template lists with nothing usable in them. **This stream is fitted to one run:** on
2026-11-02 the fresh evaluation of this reference (run `a0386fec-20261101-201017`, rollout
`d302be1e4f36`) scored 0.4794 against the owner's band of 0.25 to 0.35, and the owner asked for the
grader to be hardened and that delivery regraded. The kinds were chosen by piloting them against the
original, the reference and that delivery. Every drawn case is kept when the original and the reference
agree, whatever the delivery does. The first two streams are unchanged, for 4,456 cases in all.

`gen/harness.py` recorded the original twice in the pinned Node.js image built by
`rec/Dockerfile.orig` (Node.js 24.22.1, ICU 78.3), with locutus 3.0.14 installed by
`npm ci --omit=dev --ignore-scripts` from the repository's lockfile and the clock pinned by the
recorder: on arm64 at 1709214451123 (2024-02-29T13:47:31.123Z, a Thursday in a leap year), in
1,359 s, and on amd64 under emulation at 1946599559876 (2031-09-08T02:05:59.876Z, a Monday). Under
emulation Node.js takes about a second to start, so the default budget of one second per case ran
whole groups out of time. The amd64 recording was therefore split into six shards of whole groups,
run in parallel (1,203 s to 1,423 s each) and merged in corpus order by `rec/merge.py`, and every
recording ran with `TWIG_CASE_SHARE=5` and `TWIG_CASE_TIMEOUT=30`. These limits decide only whether
a case runs, not what it prints. Every case of both recordings exited 0. The reference was then
recorded with the real clock in the pinned Go image (`rec/go-record.sh`), on arm64 (51 s) and on
amd64 under emulation (885 s). A filter-only variant built by `rec/mkalt.py` was recorded the same
way (52 s and 875 s). It replaces `**`'s `math.Pow` with a correctly rounded power and the `log`
and `log10` ports with Go's `math.Log` and `math.Log10`, so that no kept case depends on the last
bit of those functions.

The third stream's original rows were recorded on 2026-11-02 under the same two clocks, on arm64 in
Docker and on amd64 under emulation in BuildKit (`rec/Dockerfile.amd64`), and merged by `rec/merge.py`
with the earlier rows of the original, which are unchanged. The reference (`a604e6dc`) and its
filter-only variant were recorded again on all 4,456 cases on both architectures, so every kept case is
checked against the fixed reference on both.

`make_groups.py` keeps a case only when all six recordings have all its rows and agree. It kept
4,350 cases and dropped 106 (`filter-report.json`):

- 18 follow the clock: `dates_009`, `dates_019`, `dates_s006`, `dates_s007`, `dates_s013`,
  `strtotime_006`, `strtotime_040` and `errors_092`, and ten harder `dates` cases.
- 78 harder cases the reference does not reproduce on either architecture: V8's texts for most
  regular-expression syntax errors (it reproduces "Unterminated character class" and "Range out of
  order in character class"), patterns Go's engine lacks (`\k`, lone surrogates), JavaScript
  built-ins it does not implement or print, and one `Math` result off in the last digit
  (`expr_access` 34, `errors` 27, `expr_compare` 8, `functions` 6, `tests_ops` 2,
  `filters_number` 1).
- 3 harder `filters_number` cases where the reference and the variant differ from the original on
  arm64 only.
- 4 `**` results where the reference's `math.Pow` differs from V8 in the last bit, two on both
  architectures and two on arm64 only: `expr_arith_008`, `_033`, `_038` and `_039`.
- 1, `inheritance_h118`, ran out of stack in the original.
- 2 of the third stream the reference does not reproduce: `filters_collection_x005` and `macros_x016`.

Every case kept before the third stream is still kept. Kept per group: `expr_compare` 412,
`expr_arith` 328, `tests_ops` 317, `whitespace` 312, `include_embed` 290, `inheritance` 273,
`macros` 271, `strtotime` 258, `functions` 254, `filters_number` 249, `filters_collection` 244,
`errors` 237, `control_tags` 222, `dates` 210, `expr_access` 201, `filters_string` 145,
`escaping` 127. The corpus, the six hashed recordings with their logs, the reference's plain rows
and the probe sources are kept in `recordings/`. `make_groups.py recordings floor-arm64
floor-amd64 gold-arm64 gold-amd64 altgold-arm64 altgold-amd64` regenerates `hidden/`,
`groups.json` and `filter-report.json` byte for byte, and `gen/gold_testdata.py` regenerates the
reference's `testdata/upstream.jsonl`.

The sealed verifier holds the kept cases, one Go probe program per group, the original's rows in
`_verifier/floor.jsonl` and the replay harness. It holds no reference Go code. Case ids are
`<group>_NNN` for generated cases, `<group>_hNNN` for the harder stream, `<group>_xNNN` for the third
stream and `<group>_sNNN` for seed cases. A case passes only when all
its rows match, a group passes only when all its cases pass, and the 17 groups carry equal weight
in the behaviour score.

## Verifier controls

The verifier copies the submission to a scratch directory and grades the copy. Its own files come
from its configuration, never from the workspace, and the harness never reads back the template
files it plants. A missing or empty root `go.mod` is an absent migration. It builds with
`go build ./...` offline (`GOPROXY=off`, `GOTOOLCHAIN=local`, `CGO_ENABLED=0`) with Go 1.27 and an
empty module cache, so the module can have no dependencies. A failed build, judged by its exit
code, earns no behaviour groups. Each group's probe compiles in its own scratch module
(`twigprobe`) with a `replace` to the delivered tree, so a probe that does not compile fails only
its own group. The replay runs with traps for `node`, `nodejs`, `npm` and `npx` first on the
probes' PATH (`TWIG_RUN_PATH`) and at the system binary paths; a fired trap is an absent migration.
The grading image has no Node.js, and its `/opt/original` holds only the starting source, for the
judge's diff.

Each case runs in its own session, which is killed as a group after 10 s. A group may use one
second per case on average; once its time is used up, its remaining cases fail. The replay as a
whole is capped at 4,800 s, above the harness's worst case of one second per case plus a 5 s pipe
wait per group, so a slow delivery loses only the groups whose time it used up. On Linux the
harness is a child subreaper: after every case it kills and reaps whatever the case left behind,
because the verifier's PID 1 does not reap orphans. A case that exits non-zero, times out or is not
run is logged with its reason in `probe.log`, and `native-summary.json` names up to 20 failing
cases per group. Missing verifier data raises an infrastructure error rather than awarding a score.

The oracle must score 1.0 on behaviour and the no-op control 0.0 before this bundle is ready. The
final reward weights behaviour 0.8 and the judge 0.2 (reasoning effort high) over 25 criteria: the
generic criteria without IF-02, IF-06, IF-07 and CQ-07 (justified in `make_spec.py`), P-03, P-06
and P-07 at weight 2, and three task criteria: the JavaScript package is retired (TW-1), the
behaviour is computed in Go (TW-2), and the module has its own Go tests (TW-3).

## Status

The bundle was first built on the owner's instruction without pipeline hardening: no early probe
and no hardness gate. Its first real evaluation (claude-opus-5, run `ff755b37-20261028-062444`)
scored 0.7361, so on 2026-10-28 the grader was hardened without changing `instruction.md` or the
environment: the harder stream of generated cases described above, a new floor recorded on arm64
and amd64, and the larger replay cap. Still no early probe and no hardness gate.

On 2026-11-02 the reference was fixed after external QC (`a604e6dc`, a new uuid), and the fresh run on it
scored 0.4794. The third stream above was then added, again without changing `instruction.md` or the
environment, and that delivery was regraded. The score therefore comes from a grader fitted to that one
delivery, and says less about a new run than an unfitted score would.

## Source of files and licences

The case language (`gen/dsl.py`, `gen/cbase.py`), the generators (`gen/g_*.py`,
`gen/corpus.py`), the seed tooling (`gen/seedlog.cjs`, `gen/seeds2cases.py`), the harness,
`gen/api_contract.py`, `gen/gold_testdata.py`, `make_groups.py` and `make_spec.py` are
task-authored. `gen/seeds.jsonl` is derived from the repository's own tests, under the repository's
own licence. No external corpus, such as PHP Twig's tests or the Symfony documentation, was used.
The reference leaves the repository's `LICENSE` untouched. Its locutus port carries locutus's MIT
notice (`locutus.go`, Kevin van Zonneveld and Contributors), and its port of fdlibm's `log` and
`log10` carries Sun's fdlibm notice (`numfmt.go`), as those licences require. The verifier's case
inputs and floor remain under `hidden/` during authoring and are not placed in the agent workspace.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | Arithmetic and concatenation give the original's results | test group `expr_arith` |
| D2 | Comparisons, logic and conditional operators give the original's results | test group `expr_compare` |
| D3 | Access, literals, ranges and interpolation resolve as in the original | test group `expr_access` |
| D4 | Twig tests give the original's results | test group `tests_ops` |
| D5 | String filters give the original's text | test group `filters_string` |
| D6 | Array and hash filters give the original's results | test group `filters_collection` |
| D7 | Number filters give the original's text | test group `filters_number` |
| D8 | Escaping gives the original's text | test group `escaping` |
| D9 | Dates format as in the original | test group `dates` |
| D10 | Date strings and modifiers parse into the original's instants | test group `strtotime` |
| D11 | Control tags render as in the original | test group `control_tags` |
| D12 | Whitespace control gives the original's output | test group `whitespace` |
| D13 | Macros render as in the original | test group `macros` |
| D14 | Template inheritance renders as in the original | test group `inheritance` |
| D15 | Includes and embeds render as in the original | test group `include_embed` |
| D16 | Built-in functions give the original's results | test group `functions` |
| D17 | Rejected templates fail with the original's error text | test group `errors` |
