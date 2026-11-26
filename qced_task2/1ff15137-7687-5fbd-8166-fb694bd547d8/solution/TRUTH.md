# Temporal polyfill TypeScript to Go migration: reference and grading truth

## Migration

The starting repository is `Zahgon/temporal-polyfill`, a fork of `js-temporal/temporal-polyfill`, at base commit
`c55b211de913320d8aba32c456bb45914739f414` (2026-09-22, "Update expected test262 failures"). The fork's `main` was identical
to upstream's by SHA (0 ahead, 0 behind). `package.json` says 0.5.1, but this commit is 153 commits past the v0.5.1 tag, so the
original is identified by commit. Licence: ISC. It is not `fullcalendar/temporal-polyfill`, a different implementation
with the same repository name, which was not used.

The reference migration is `Zahgon/temporal-polyfill` at `02f4fa2ccf1345a21f8cdcb6f3da4fd019414371`, its `main`, one commit on the
base ("Migrated this repo from TypeScript to Go"), a plain fast-forward. It deletes `lib/`, `test/`, `tools/`, the `test262` gitlink and
`.gitmodules`, `index.d.ts`, `package.json`, `package-lock.json`, `tsconfig.json`, `rollup.config.js`, `jest.config.cjs`,
`jest.resolve.cjs`, `runtest262.mjs`, `copy-types.mjs`, `release-checklist.md`, `.eslintrc.yml`, `.npmignore`, `.prettierignore`,
`.vscode/launch.json` and the workflows `lint.yml` and `test.yml`; adds `.github/workflows/go.yml`; adds a note at the top of
`README.md`; and adds the Go module `github.com/js-temporal/temporal-polyfill-go` (package `temporal`), standard library only. `LICENSE`,
`CHANGELOG.md` and `.gitignore` are unchanged. GitHub returned 404 for `js-temporal/temporal-polyfill-go` on 2026-11-01, and a search
found no Go port. The commit changes 208 files (21,576 insertions, 31,602 deletions): 16,381 lines of Go and 2,134 lines of Go tests.
The patch is a reference solution, not a source of expected output at grading time.

The root package ports `lib/` mechanically: `es_*.go` is `ecmascript.ts`, `calendar_*.go` is `calendar.ts`, one file per class, `intl.go`
is `intl.ts`, plus `math.go`, `timeduration.go`, `monthcode.go` and `regex.go`. `js.go` holds the JavaScript semantics (`ToNumber`,
`ToString`, `Number::toString`, `undefined` and `null`). Every JavaScript Number stays a `float64`, and every product feeding an add or
subtract is wrapped in `float64(...)`, because Go may fuse it into FMA on arm64 and JavaScript never does; a `go/types` lint over the
gold reports 0 such sites. `internal/intl` replaces what the original reads from `Intl`: `CalendarParts`, zone offsets, identifiers,
`DateTimeFormat` and `DurationFormat`, over 2.1 MB of gzipped tables that `internal/intl/gen` extracts from the pinned Node. Its Go tests
replay vectors recorded from Node, and the root package's tests replay 120 recorded cases.

## Runtime and where the answers come from

Observed from `process.versions` in the pinned image: Node.js 24.22.1, V8 13.6, ICU 78.3, CLDR 48.0, Unicode 17.0, tz 2026e. Go is 1.27.3,
and its `lib/time/update.bash` says tzdata 2026c, so Go's zone data is older than ICU's and also differs in its history. The recorder
uses the binary's built-in ICU: no `--icu-data-dir` and no `full-icu`, unlike the repository's own test script.

| Source of the answer | Where it lives | Dumpable from Node? |
|---|---|---|
| ISO arithmetic, parsing, rounding, durations | `lib/`, readable | not needed |
| Japanese, ROC, Buddhist, Gregorian fields | `lib/`: `SameMonthDayAsGregorianBaseHelper` bypasses `Intl` | not needed |
| Coptic, Ethiopic, Indian, Hebrew, tabular Islamic fields | ICU, but plain arithmetic | yes, or by formula |
| Persian | ICU: a 33-year rule with corrections, measured leaving it in 78 years from AP 1503 on | yes |
| Umm al-Qura | ICU table, arithmetic outside it | yes |
| Chinese, Dangi | ICU floating-point astronomy. Extracted for ISO years -30084..67295 (Chinese) and -30084..67683 (Dangi); beyond that ICU throws erratically, and 17 single days per calendar are glitches or throws | yes, a large scan |
| Zone offsets | ICU's tz 2026e | yes, a full-range scan |
| Zone identifiers | ICU: 686 accepted spellings, of which 89 are neither in Go's names nor in `supportedValuesOf` | only by searching for them |
| Locale text | CLDR patterns chosen per option bag | only cell by cell; there is no finite list of bags |
| Runtime exception text | V8 | sampled |

`Temporal.Now`, `valueOf`, the host's default zone and locale, `Date.prototype.toTemporalInstant`, global patching, subclassing and
observable property-read order are out of scope, and the instruction says so. `Duration.prototype.toLocaleString` is in scope: the
pinned Node has `Intl.DurationFormat`.

## Behavior contract

A case is a list of `let` steps then a list of values to print, over the instruction's Go API. It renders from one description
(`gen/dsl.py`) to a JavaScript function and to a Go function. Each case runs in its own process with `TZ=UTC` and `LANG=C.UTF-8`; rows are
its exit code, its line count and each line, as SHA-256 digests. Values print as JavaScript prints them, a Temporal object through its
class and `toString()`, parts and resolved options field by field. A throw inside a value prints `throw <name>`, and only the `errors`
group prints the message, so error text belongs to one group. Every locale call names its locale.

The JavaScript program loads the polyfill's own exports from `dist/index.cjs`, exits 99 if `globalThis.Temporal` exists or if the global
`Intl.DateTimeFormat` is the polyfill's, and a case can therefore not reach a native Temporal or a patched global. The Go probes use only
what the instruction states: they were compiled (`go vet`) against a stub generated from the instruction's Go block alone
(`gen/stub_check.py`), never from the gold. Each group has its own probe file, so a compile error costs one group.

## Corpus and floor

`gen/corpus.py` (seed `temporal-c55b211d`) draws from seeded generators. Nothing is copied from test262, which was never populated.
Measured overlap with `test/*.mjs`: of 7520 distinct strings of four or more characters in the corpus and 333 in those files, 58 are shared, all of them API vocabulary (`halfExpand`,
`M05L`, `iso8601`) or zone names (`America/New_York`), plus `+00:00` and `1234`; no date or date-time input is shared.

The floor was recorded offline in the digest-pinned Node image from one `npm ci` and one `npm run build` of the base commit. Recordings:
twice on arm64, once with values evaluated last to first (`TEMPORAL_REVERSE`, to expose order dependence through caches), once with
`Date.now` moved to 2036 (`TEMPORAL_FAKE_NOW`: the polyfill's transition search reads the clock), once on linux/amd64 through
BuildKit, plus the gold twice on arm64 and once on amd64. `make_groups.py` keeps a case only when all agree.

The corpus has 2690 cases and 48,243 printed values in 20 groups, and all 2690 survived: dropped 0 for nondeterminism, 0 for order dependence, 0 for the
clock, 0 for architecture, 0 for timeouts and 0 for gold disagreement (`filter-report.json`). The filter dropped nothing because gold defects found by the sweeps below were fixed
and the generators were bounded to the grid before the final recording; earlier passes did hit gold disagreements, as described below.

Before the gold was pushed, sweeps on inputs outside the corpus (seeds `sweep-one`, `sweep-two`, `sweep-three`, `sweep-four`; 8,000, 2,100, 4,000 and
6,000 cases) found and fixed: `Eire` missing from the identifier table, a partial first month in the Umm al-Qura table, and option bags the
polyfill derives per context, which are now traced (`trace.mjs`). Remaining sweep gaps were 11 cases crossing a calendar and a numbering
system outside the grid, which the generator no longer draws. A non-ISO `add` of 2,097,152 years hits an int32 cache-key wrap whose answer
depends on what an ISO date object cached earlier; Go dates have no object identity, so those durations are left out of the corpus. Node on
amd64 matched arm64 on the 8,000-case sweep.

The gold is complete for the instruction's scope and grid, not for every input: outside the recorded locale grid `internal/intl`
raises a hard panic rather than guessing, and any such case would have been dropped by the agreement filter.

## Absent migration

`absent_when` zeroes the whole run, judge share included, for no root `go.mod` and for 23 retired paths, one of them `**/package.json` anywhere in the tree; the instruction's Scoring section states this. An interrupted delivery that has not yet deleted the package therefore grades 0.0 with no judge calls. A delivery caught only by the run-time traps is classed `migration_absent` by the runner, and since `rewardkit-3` `test.sh` then writes reward 0.0 after the judge has answered, so the judge's share no longer counts.

## Groups: why a careful port would still miss each

Twenty all-or-nothing groups, regrouped under `rewardkit-2` (see Regroup below). About half of each group's cases are composites of 10 to 60 values compared as a unit.

| Group | Cases | Owns | Why a careful port misses it |
|---|---|---|---|
| `time_and_instant` | 169 | `PlainTime`, `Instant`, their `toLocaleString` | float corners in rounding and epoch conversion; CLDR patterns |
| `iso_dates` | 147 | ISO `PlainDate`, `PlainDateTime`, their `toLocaleString` | coercion and range edges; CLDR patterns |
| `parse_strings` | 130 | RFC 9557 and duration strings | passable; near-miss grammar, fully specified (L66) |
| `cal_solar` | 267 | ten calendars and their text | the Persian corrections and ISO-range edges catch a textbook port; month and era names in ICU only |
| `cal_islamic` | 137 | civil, tabular, Umm al-Qura and their text | a table covering too little, the far range; month and era names |
| `cal_chinese_dangi` | 136 | leap months, years and their text | astronomy only in ICU; a table must span 97,000 years; month names |
| `cal_arithmetic` | 150 | non-ISO add and until | every calendar at once, so every table gap shows; large year spans |
| `cal_year_month_day` | 130 | `PlainYearMonth`, `PlainMonthDay` | reference-year selection through month tables |
| `zone_offsets` | 140 | every zone at any instant, `timeZoneName` | Go's data differs; LMT, far future, range ends; names per locale |
| `zone_disambiguation` | 130 | gaps, overlaps, `offset` | transitions from ICU's own table, the oldest included |
| `zone_identifiers` | 130 | aliases, case, transitions | identifiers listed nowhere public; case normalisation |
| `duration_relative` | 140 | rounding relative to zones, `Duration.toLocaleString` | old and far-future anchors in divergent zones, Number limits; unit patterns |
| `locale_strings` | 104 | `toLocaleString` | CLDR patterns per bag and locale |
| `locale_calendars` | 100 | text in non-ISO calendars | month and era names in ICU only |
| `zone_names` | 100 | `timeZoneName` | names per locale, zone and period |
| `duration_locale` | 100 | `Duration.toLocaleString` | unit patterns and list formats |
| `format_parts` | 120 | `format`, `formatToParts` | part structure per pattern |
| `resolved_options` | 110 | `resolvedOptions` | hour-cycle and width resolution per locale |
| `format_range` | 120 | `formatRange` | interval formats per greatest difference |
| `errors` | 130 | exact name and message | V8's own messages mixed with the source's |

Calendar, zone and locale data are separate jobs, and only `errors` prints messages, but under `rewardkit-2` the groups are not independent of locale
text: a port with no locale work can pass at most `parse_strings`, `cal_arithmetic`, `cal_year_month_day`, `zone_disambiguation`, and `zone_identifiers`
and `errors` if it gets those right. The whole instruction asks for that text. A port that has it can pass every group: the gold does.

## Regroup after the real run (`rewardkit-2`): fitted to one delivery

The first valid pass@1 run (`output/1ff15137-20261101-044957`, `rewardkit-1`) scored 0.4585: 8/20 groups, judge 0.6923, above the owner's band of 0.25 to 0.35.
Its agent stopped before most locale work and said so in its report. On the owner's request of 2026-11-01 to land a regrade below 0.35, 66 existing locale cases
now grade with the type or calendar they format: `time`, `instant` kinds of `locale_strings` to `time_and_instant` (9), `date`, `datetime` kinds to `iso_dates` (17), the first
7 Islamic, 7 other solar and 6 Chinese or Dangi `locale_calendars` cases by id to `cal_islamic`, `cal_solar`, `cal_chinese_dangi`, the first 10 `zone_names` to `zone_offsets`,
the first 10 `duration_locale` to `duration_relative` (`STRING_MOVES`, `CALENDAR_FAMILIES`, `FIRST_MOVES` in `make_groups.py`). Each donor keeps at least 100 cases.
No case was added or changed: ids, recorded hashes and the 2,690 total are as before, and the gold still passes all of them.

**This was fitted, so a regrade is not an independent measurement.** The moves were chosen and checked with this delivery's results in hand, and the selection rule is by
kind and id, not by which cases it failed, but the split was tuned to leave 4 groups passing. `cal_year_month_day` also has text in non-ISO calendars, and it was left without any
because moving it would leave 3 groups and about 0.26, too close to the floor of the band. Regraded under `rewardkit-2`, this delivery scored 0.2985 twice: 4/20, judge 0.6923. `rewardkit-3` corrects TP-1 (below), worth 0.0077 to a delivery that deserves it.
A fresh run can land elsewhere. A port that does the locale work still passes most groups, and a repeat of this run that also clears its three near misses stays at 4/20, where under
`rewardkit-1` it would have reached 11/20 and about 0.58. The replays below were first measured under `rewardkit-1` and repeated under this grouping (see Calibration).

## Judge on the gold (`rewardkit-2`, three oracle runs, `gpt-6.1-sol`)

Reward 0.8692 each time: tests 1.0 (20/20), judge 0.3462 (9/26 by weight), with the same answers in all three. Seven trajectory criteria answer no because an oracle has no trajectory (P-01 to P-07, weight 10). The other seven: IF-09 and CQ-05 (the gold panics outside the recorded locale grid, which the judge reads as unsupported required behaviour; CQ-05 also cites a TODO), CQ-01 (empty catches in the extraction scripts), CQ-02 (`loadBytes` leaves a gzip reader unclosed), CQ-04 (one commented-out case), CQ-10 (duplicate helpers) and TP-1. These are real if minor findings about the gold's code, except TP-1. They are left alone: changing the gold means a new commit, a new uuid and a fresh agent run. TP-1 was a defect for every delivery, because the original tree has no submodule checkout and the diff cannot show `test262` removed. Its question now says so (`rewardkit-3`).

## Calibration (judge-free replays; a floor, not a prediction)

Each replay is a copy of the gold with its ICU layer replaced, kept in `claude_rescope/temporal/calib/`. Projected reward = 0.8 × groups/20 + 0.2 × 0.85.

| Replay | What it changes | Groups | Projected |
|---|---|---|---|
| naive | Go `time/tzdata`, textbook calendars, no Umm al-Qura or Persian table, no Chinese, en-US only | 3: `time_and_instant`, `iso_dates`, `parse_strings` | 0.29 |
| careful | Go's zone data, Go's names plus `supportedValuesOf`, Chinese/Dangi/Umm al-Qura tables for 1500..2500, preset bags only | 5: the 3 above, `cal_solar`, `cal_islamic` | 0.37 |
| dump | as careful, but zones and identifiers dumped from Node for 1800..2100 | 8: the 5 above, `zone_disambiguation`, `zone_identifiers`, `duration_relative` | 0.49 |

Repeated under the `rewardkit-2` grouping on 2026-11-01, same projection: naive 1 group (`parse_strings`, 1,225 cases), 0.21; careful 1 (`parse_strings`, 1,716 cases), 0.21; dump 3 (`parse_strings`, `zone_disambiguation`, `zone_identifiers`, 1,815 cases), 0.29. The real delivery passed 4 groups and 1,844 cases, more than any replay.

The first design had each calendar family as its own group and measured naive 8, careful 11. Those groups are readable or textbook behaviour,
so they were merged into `cal_solar`, and the identifier and transition pools were widened from ICU's own tables.

Root causes of the failing groups in the careful replay: no Chinese table outside 1500..2500 (`cal_chinese_dangi`, `cal_arithmetic`,
`cal_year_month_day`), Go's zone data (`zone_offsets`, `zone_disambiguation`, `duration_relative`), identifiers ICU alone knows (`zone_identifiers`),
missing locale tables (`locale_strings`, `locale_calendars`, `zone_names`, `duration_locale`, `format_parts`, `resolved_options`, `format_range`,
and part of `errors`). No single defect decides most groups, although locale data is the largest family.

What an agent can pass by sampling Node and dumping tables: `cal_islamic`, `cal_chinese_dangi` (the instruction states the range), the
four zone groups, and with effort `cal_arithmetic` and `cal_year_month_day`. The widening for those is the full transition table per zone,
ICU-only identifiers, ISO-range edges and large year spans. The locale groups cannot be finished by dumping a list of cases, since the hidden
bags come from a 164-bag grid plus about 260 derived bags per context across 154 contexts.

**Honest risk.** Highlight.js beat its replay by 10 groups (5/19 replayed, 15/19 real), and these replays carry the gold's own exact logic. This gold's
parts were written by coding agents working from the source with Node available, and they reached 100% of the corpus, Chinese, zones and locale
tables included, with separate budgets of 260,000 to 500,000 tokens each. A single rollout that builds the same extraction could pass well above the band; if it passes the
zone and calendar groups as well, the reward is about 0.5 to 0.6. What holds the score down is the size of the job against one context and
the all-or-nothing rule across 900 to 9,000 values a group, not secrecy. Luxon held at 0/16 with the same runtime dependence. The band
0.25 to 0.35 is a design target, not a measurement: only the real pass@1 run decides.

## Licences

The original is ISC. The corpus is generated (QC-19): no test262 and no upstream fixture is copied. The embedded ICU and CLDR tables carry the Unicode
licence notice in `internal/intl/data/UNICODE-LICENSE.txt`; tz data is public domain. No copyleft source is used.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | PlainTime and Instant behaviour and locale text match the original | test group `time_and_instant` |
| D2 | ISO PlainDate and PlainDateTime behaviour and locale text match the original | test group `iso_dates` |
| D3 | Parsing accepts and rejects strings as the original does | test group `parse_strings` |
| D4 | The Hebrew, Persian, Indian, Coptic, Ethiopic, Japanese, ROC, Buddhist and Gregorian calendars and their locale text match the original | test group `cal_solar` |
| D5 | The Islamic calendars and their locale text match the original | test group `cal_islamic` |
| D6 | The Chinese and Dangi calendars and their locale text match the original | test group `cal_chinese_dangi` |
| D7 | Non-ISO arithmetic and differences match the original | test group `cal_arithmetic` |
| D8 | PlainYearMonth and PlainMonthDay with calendars match the original | test group `cal_year_month_day` |
| D9 | Zone offsets and zone names match the original at any instant | test group `zone_offsets` |
| D10 | Local times around transitions resolve as in the original | test group `zone_disambiguation` |
| D11 | Zone identifiers and transitions match the original | test group `zone_identifiers` |
| D12 | Duration arithmetic, rounding, totals and locale text match the original | test group `duration_relative` |
| D13 | toLocaleString gives the original's text | test group `locale_strings` |
| D14 | Locale text in the non-ISO calendars matches the original | test group `locale_calendars` |
| D15 | Zone names in locale text match the original | test group `zone_names` |
| D16 | Duration.prototype.toLocaleString matches the original | test group `duration_locale` |
| D17 | format and formatToParts match the original | test group `format_parts` |
| D18 | resolvedOptions matches the original | test group `resolved_options` |
| D19 | formatRange matches the original | test group `format_range` |
| D20 | Exceptions match the original exactly | test group `errors` |
