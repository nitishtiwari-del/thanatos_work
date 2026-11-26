# TRUTH — pylatexenc: Python to Go

## Provenance

| Field | Value |
| :-- | :-- |
| Upstream | `phfaist/pylatexenc` (MIT), release 2.11: annotated tag `v2.11`, tag object `2c411210174fece847fa14701b7b19e9d97c97d1` |
| Fork | https://github.com/Zahgon/pylatexenc (created 2026-10-28). Upstream `main` does not contain the base (398 commits ahead of it, from a diverged line). On 2026-10-29 the fork's `main`, until then an unchanged copy of upstream `main` (`316f9c00814da019ec24d3b06e9866f3be94258d`), was replaced by the base plus the gold, so its tip is the reference commit |
| Base commit | `0e936a10f125bc3357b1a9d68de0beec5f835a3f`: "doc: changelog entry for 2.11", 2026-07-25. The image fetches it by SHA from the fork URL; it is the parent of the fork's `main` |
| Reference commit | `1ae1b0b6dd70ef3ffbd17ecd044c7082a10c0452`: "Migrated this repo from Python to Go", author and committer `Arnav475324 <arnav.goyal@ethara.ai>`, fixed date 2026-10-29T05:30:00+05:30, one commit on top of the base |
| Patch | 56 files, +15,655 / −18,379 |
| Gold | authored for this task (no Go port of pylatexenc exists). 15,360 lines of non-test Go, of which 11,080 are five generated table files (`gen/gen_*.py`, reproducible byte for byte), plus 265 lines of Go tests. `go vet` and `gofmt` clean, `go test ./...` passes offline |

## What the reference does

pylatexenc 2.11 is pure Python with no dependencies. `latexwalker` tokenises LaTeX and builds
a node tree with code-point positions, using the macro, environment and specials specs of
`macrospec` (argument signatures read by `MacroStandardArgsParser` and
`VerbatimArgsParser`); with tolerant parsing it recovers from malformed input, without it it
raises `LatexWalkerParseError` with a message, position, line, column and open contexts.
The default walker database holds 200 macro, 43 environment and 8 specials specs.
`latex2text` converts the tree to Unicode text through 979 default text specs (943 macros,
28 environments, 8 specials: string templates, `%`-formatted templates and Python
callables), with its own whitespace, paragraph, comment, braced-group, math-mode and
`fill_text` (`textwrap`) rules. `latexencode` encodes Unicode to LaTeX through two built-in
maps (`defaults`, 1,553 entries, and `unicode-xml`, 2,233), custom dictionary, regex and
callable rules, protection modes and unknown-character policies, plus `utf8tolatex` and the
partial encoder. Much of
the behaviour is CPython's own: `str.isalpha`, `str.isspace` and `str.upper` on Unicode
15.0.0, `re` classes and replacement templates, `unicodedata.normalize('NFC')`, `textwrap`
and the `%` operator.

## How grading works

Profile `python-to-go`. The hidden driver (`hidden/probe/`, Go) is built against the
delivered module once per group (`go build -tags pylatexenc`) and run in a chroot as uid
1000 holding only the corpus and the driver, with static traps for `python3`, `python`,
`pip` and the like, so a delivery that hands the work to the original scores zero. Each case
is a list of steps whose output lines follow the dump grammar of `hidden/probe/dump.go`; the
row is the SHA-256 of those lines. A group passes only when every one of its rows equals the
floor, including its `<group>/__end__` row, which the driver writes only after the group's
last case, so a crash or a hang fails the group. There are 18 groups and 2,942 graded rows
(2,924 cases and 18 end rows): 160 cases per group (159 in `walk_tolerant`, 205 in
`l2t_symbols`), half single-call cases and half whole-document pipeline cases, except
`roundtrip`, whose 160 cases are all pipeline cases, and the 45 accent-sweep cases of
`l2t_symbols`. The 1,519 pipeline cases (52 %) parse a synthetic document tolerantly,
convert it to text, encode the text, parse and convert the encoding and, in some groups,
partially encode the source, each group adding the options it stresses. The engine checks
(offline build, API shape, native Go, the delivered tests) are reported, never graded.
Reward = 0.8 × the share of groups that pass + 0.2 × the judge (21 criteria,
`openai/gpt-6.1-sol`, reasoning effort high).

## The floor

`gen/make_corpus.py` wrote 2,925 candidates, all synthetic: 120 per group from seed
`pylatexenc-2.11-go`; a wide pass of 40 more per group from seed `pylatexenc-2.11-go-wide`
with every generator feature turned up (Unicode and odd whitespace, messy input, hyphens,
symbols, accents, verbatim, comments, math); and, in `l2t_symbols`, a sweep of every text
accent over every default text macro whose replacement is a function (bare, spaced and
braced; `\maketitle` left out, since it reads the clock). Outside the sweep, `gen/docgen.py` builds every text from seeded pools of the original's own spec
names, accents, symbols and escapes, and of the code points in `gen/unipools.py` whose class
or case mapping differs between Unicode 15.0 and 17.0. `gen/run_both.sh` recorded the
original in `python:3.12-bookworm@sha256:14a4933e…` (Python 3.12.15) with `--network none`,
`PYTHONHASHSEED=0` and its clock pinned to a sentinel date, and ran the gold driver in
`golang:1.27-bookworm@sha256:972b4110…` (go1.27.3) with `GOPROXY=off`, twice on linux/arm64
and twice on linux/amd64. `gen/build_floor.py` kept a case only when all four Python
recordings were identical and every gold run equalled them: 2,924 kept, one dropped
(`walk_tolerant/0011`, whose original output carries the sentinel date, so it reads the
clock). The four Python recordings agreed on every candidate, so no row differs between
architectures. After the floor was written, the oracle validation of the bundle reproduced all
2,942 rows. Expected output was never edited.

## Why each group is hard

Every group's pipeline cases need the whole pipeline exact on long documents, so a single
wrong table entry, space or position anywhere fails every group whose documents reach it.
On top of that:

- `tokens`, `walk_nodes`, `walk_math`, `walk_api`: code-point positions and lengths of every
  token and node, pre- and post-space attribution, specials matched against the database,
  every math delimiter form and the parsing state each node carries.
- `walk_args`: `MacroStandardArgsParser` argspecs (`[`, `{`, `*`) with optional-argument
  spacing, `OptionalArgNoSpace`, per-argument math modes and the verbatim parsers.
- `walk_errors`, `walk_tolerant`: the exact message, position, line, column and open
  contexts of each error, and the nodes tolerant parsing makes from the same input.
- `ctxdb`: category order, `insert_before`/`insert_after`/`prepend`, filtering and the
  unknown-spec fallbacks, in both packages.
- `l2t_symbols`, `l2t_structure`, `l2t_math`: the 979 default text specs, accents composed
  by NFC on Unicode 15.0 (including an accent whose argument is a bare macro token, which
  reaches that macro's replacement function with no parsed arguments), math styles and
  matrices.
- `l2t_spaces`, `l2t_fill`: every `strict_latex_spaces` mode, comments, braced groups,
  paragraphs and CPython's `textwrap` at many widths.
- `l2t_custom`: `%` formatting against node arguments and Python's error texts when it fails.
- `enc_defaults`, `enc_rules`, `enc_partial`: 3,786 map entries, protection modes,
  unknown-character policies, Python `re` replacement templates and the partial encoder.
- `roundtrip`: all of the above on whole documents.

## Pitfalls an agent is likely to hit

- Go 1.27's `unicode` and `strings` follow Unicode 17.0; CPython 3.12 follows 15.0.0. The
  corpus carries letters added after 15.0, characters whose `str.upper()` is not a simple
  per-character mapping (`ß`, ligatures, Greek with iota subscript) and code points such as
  U+001C–U+001F that `str.isspace()` treats as space and Go does not.
- Positions count code points, not bytes; Python's `str.split()`, `strip()` and `re` `\s`
  differ from Go's equivalents on those code points.
- `textwrap.fill` semantics (word splitting, hyphens, long words, whitespace dropping).
- The default spec tables and the two encoder maps are too large to re-type correctly; they
  have to be generated from the original, and the callables ported one by one.
- Error messages, including the `TypeError`, `KeyError` and `ValueError` texts Python
  produces from inside the original.

## Predicted score

Honest prediction: about 0.15–0.30 reward (0–3 of 18 groups, judge 0.75–0.85). The groups
most likely to pass are `walk_errors` and `ctxdb`; the least likely are `l2t_spaces`,
`l2t_fill`, `enc_defaults` and `roundtrip`. This has not been measured with a probe run; a
real run decides.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | get_token() splits text- and math-mode input into the Python original's tokens exactly | test group `tokens` |
| D2 | get_latex_nodes() builds the Python original's node tree, positions and parsing states exactly | test group `walk_nodes` |
| D3 | the standard and verbatim argument parsers read macro, environment and specials arguments exactly | test group `walk_args` |
| D4 | strict parsing fails with the Python original's error type, message, position and open contexts | test group `walk_errors` |
| D5 | tolerant parsing recovers from malformed input exactly as the Python original does | test group `walk_tolerant` |
| D6 | inline, display and environment math and the math-mode parsing state match the Python original | test group `walk_math` |
| D7 | the walker's expression, argument, group and environment readers and node limits match exactly | test group `walk_api` |
| D8 | context databases are built, extended, filtered and queried exactly as the Python original's | test group `ctxdb` |
| D9 | accents, ligatures, symbols, escapes and Unicode text convert to the Python original's text | test group `l2t_symbols` |
| D10 | sections, lists, titles, references and links convert to the Python original's text | test group `l2t_structure` |
| D11 | math converts to the Python original's text under every math_mode, matrices and styles included | test group `l2t_math` |
| D12 | whitespace, paragraphs, comments and braced groups convert exactly under every option | test group `l2t_spaces` |
| D13 | fill_text wraps and fills the converted text exactly as the Python original does | test group `l2t_fill` |
| D14 | custom text specs, % formatting and replacement functions convert exactly, errors included | test group `l2t_custom` |
| D15 | unicode_to_latex() with the built-in rules matches the Python original under every option | test group `enc_defaults` |
| D16 | custom dictionary, regex and callable rules and utf8tolatex() encode exactly as the original | test group `enc_rules` |
| D17 | PartialLatexToLatexEncoder keeps the given LaTeX and encodes the rest exactly | test group `enc_partial` |
| D18 | whole documents parsed, converted, encoded and converted back match the original at every step | test group `roundtrip` |
