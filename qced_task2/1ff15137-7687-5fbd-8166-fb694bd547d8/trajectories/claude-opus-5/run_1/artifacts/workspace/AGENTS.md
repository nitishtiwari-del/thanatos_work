# Repository notes

This repository holds a Go library, `github.com/js-temporal/temporal-polyfill-go`
(package `temporal`), that replaces the retired TypeScript polyfill of
ECMAScript Temporal that used to live here. The Go code must behave exactly as
that polyfill did when it ran on Node.js 24 (ICU 78.3, CLDR 48, tzdata 2026e),
including the behaviour it inherited from that runtime.

## Layout

| File | Contents |
| --- | --- |
| `errors.go`, `jsvalue.go` | JavaScript exceptions, value coercions, `Number` to `String` |
| `math.go`, `records.go` | rounding modes, exact time durations, civil-date arithmetic |
| `parse.go` | the RFC 9557 / ISO 8601 grammar, ported from `lib/regex.ts` |
| `core.go`, `ops.go`, `arith.go` | the abstract operations of `lib/ecmascript.ts` |
| `calendar.go`, `calendar_nonios.go` | the ISO calendar and the framework of `lib/calendar.ts` |
| `calendars*.go` | one calendar algorithm per non-ISO calendar, plus generated data |
| `timezone.go`, `tzdata_gen.go` | zone identifiers, offsets and transitions |
| `intl*.go` | the `Intl.DateTimeFormat` wrapper of `lib/intl.ts` and locale data |
| `api_*.go`, `types.go`, `public_types.go` | the public Go API |

## How the behaviour was reproduced

The TypeScript implementation read non-ISO calendar dates, zone offsets and
identifiers, and all locale text from the runtime's `Intl` object. The Go code
computes them itself:

* **Calendars.** Each non-ISO calendar implements the conversion from an ISO
  date to its own fields the way ICU does; everything else (the searches in
  `calendarToIsoDate`, `addCalendar`, `untilCalendar`, `monthDayFromFields`) is
  a direct port of `lib/calendar.ts`, so the polyfill's quirks are preserved.
  Two details were recovered empirically rather than from a specification:
  ICU's Hebrew year start truncates the remainder of its weekday test towards
  zero, which makes years before the epoch differ from the mathematical
  calendar, and ICU's Persian calendar starts 78 years one day earlier than the
  arithmetic 33-year cycle (`calendars_persian_data.go`).
* **Lunisolar calendars.** `calendars_chinese_data.go` holds ICU's answer for
  every day of the Chinese and Dangi calendars between ISO years -28000 and
  67000 (three bytes per year, plus the two years whose months ICU reports with
  odd lengths). On top of that table, `monthList` is a port of the reference
  implementation's `getMonthList`, which probed ICU at 30-day intervals; it
  therefore derives the same month lengths and fails the same assertions for
  years far from the present. Dates in the first tabulated year, and outside
  the tabulated range, raise the error that ICU raises; the reference
  implementation could still convert a few of them.
* **Time zones.** `tzdata_gen.go` holds every identifier that the runtime
  accepts, the primary identifier it resolves to, and the offset history of
  each distinct zone, with a trailing annual rule for instants beyond the
  tabulated transitions. The transition *search* is a port of the polyfill's
  own stepping and bisection, including its per-zone search windows, so it
  reproduces the transitions the polyfill reported (and the ones it missed).
* **Locale formatting.** Only part of ECMA-402 is reproduced: option
  processing, `resolvedOptions`, the amending rules and error messages of
  `lib/intl.ts`, and formatting of the Gregorian calendar with the tabulated
  names of `intl_data_gen.go`. Full CLDR pattern selection, time zone names,
  non-ISO calendar names and `Intl.DurationFormat` are **not** implemented.

## Generated data

`datagen/` holds development-only tools that extract data from a Node.js build
with the right ICU version. They are not part of the library build and the
library never runs them; the files they write are checked in:

```
node datagen/tzdata.mjs datagen/zone-candidates.txt tzdata_gen.go
node datagen/locales.mjs intl_data_gen.go
node datagen/persian.mjs calendars_persian_data.go
node datagen/chinese.mjs calendars_chinese_data.go
```

## Testing

`go test ./...` replays results recorded from the original implementation
(`testdata/`) and checks hand-written tables:

* `testdata/calendars.txt`: calendar fields of sampled days, every calendar
  including the lunisolar ones.
* `testdata/zones.txt`: zone offsets at sampled instants, every zone.
* `testdata/api.txt`: labelled calls — parsing, calendars, zones, transitions,
  disambiguation, durations, rounding — with the value or exception the
  original produced.

When adding behaviour, record new reference lines from the original rather than
inventing expectations.

## Conventions

* Every exception is `panic(*temporal.Error)` with the JavaScript constructor
  name and message; never return Go errors from the public API.
* JavaScript values that reach the API are `any`: `float64`, `string`, `bool`,
  `*big.Int`, `temporal.Null`, `nil` (undefined) or a Temporal pointer.
* Internal records mirror the specification's records (`isoDate`, `timeRecord`,
  `internalDuration`), and operations keep the names of the abstract
  operations they port, lower-cased.
