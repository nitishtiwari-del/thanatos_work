# Rewrite the Temporal polyfill in Go

`/workspace` holds js-temporal/temporal-polyfill at commit `c55b211` (package `@js-temporal/polyfill`, whose
`package.json` says 0.5.1; this commit is well past that release, so go by the commit). It is a TypeScript
implementation of ECMAScript Temporal in `lib/`: instants, zoned and plain dates and times, year-months, month-days
and durations, every built-in calendar, named and offset time zones, and a wrapper of `Intl.DateTimeFormat`. Rewrite it
as a Go library that replaces the TypeScript package.

The original, as built from this commit, is the specification. Every value the graded programs print must be exactly
what the original returns for the same input and options. Much of what the original returns is not in `lib/`: it reads
non-ISO calendar dates, zone offsets and identifiers and all locale text from `Intl`, and number and string coercion
from the language. That runtime is Node.js 24.22.1, with ICU 78.3, CLDR 48.0 and time zone data 2026e compiled into the
`node` binary and no other ICU data. Reproduce the original's behaviour as it exhibits it, including what it inherits
from that runtime and its quirks. Do not improve on it.

## What you have

- Go 1.27 with its standard library. The module cache in `/opt/gomodcache` is empty and `GOPROXY=off`, so the module
  can have no dependencies. There is no network.
- The original, built from this commit, at `/opt/original` (`dist/index.cjs`, with its sources in `lib/`), and Node.js
  on `PATH`. Run it the way it is graded, importing only the polyfill's own exports:
  `TZ=UTC LANG=C.UTF-8 node -e 'const {Temporal, Intl: TIntl} = require("/opt/original/dist/index.cjs"); console.log(Temporal.PlainDate.from("2024-03-15[u-ca=hebrew]").monthCode)'`.
  Use `TIntl.DateTimeFormat`, not the global `Intl.DateTimeFormat`, and never a global `Temporal`.

## What to deliver

- A Go module named `github.com/js-temporal/temporal-polyfill-go` at the repository root (`go.mod`, `CGO_ENABLED=0`),
  whose root package is `package temporal`. `go build ./...`, run at the repository root, must succeed.
- The API below, which the graded programs are written against. A program calls it from another module with
  `import temporal "github.com/js-temporal/temporal-polyfill-go"`; every declaration must exist with exactly this
  signature, or the programs that use it do not compile.
- Delete the retired TypeScript package (`lib/`, `test/`, `tools/`, the `test262` submodule and `.gitmodules`, `index.d.ts`, `package.json`, `package-lock.json`, `tsconfig.json`, `rollup.config.js`, `jest.config.cjs`, `jest.resolve.cjs`, `runtest262.mjs`, `copy-types.mjs`, `release-checklist.md`, `.eslintrc.yml`, `.npmignore`, `.prettierignore`, `.vscode/launch.json` and the workflows `.github/workflows/lint.yml` and `.github/workflows/test.yml`), keeping `README.md`, `LICENSE`, `CHANGELOG.md` and `.gitignore`.
- The library must compute everything itself, and must not read `/opt/original`, call `node` or embed a JavaScript
  engine at run time.

## Scope

In scope: `Temporal.Instant`, `ZonedDateTime`, `PlainDateTime`, `PlainDate`, `PlainTime`, `PlainYearMonth`,
`PlainMonthDay` and `Duration`, with their constructors, `from`, `compare`, `equals`, getters, `with*`, `add`,
`subtract`, `since`, `until`, `round`, `total`, `toString` with options, `toJSON`, `toLocaleString` and conversions; every
calendar the original accepts (`chinese` and `dangi` for ISO years -30000 to 67000 only); named and offset time zones; and the `Intl.DateTimeFormat` wrapper's `format`,
`formatToParts`, `formatRange`, `formatRangeToParts` and `resolvedOptions`, and `Duration.prototype.toLocaleString`, for the
locale languages en, fr, de, es, it, pt, nl, sv, pl, ru, uk, el, tr, he, ar, fa, hi, bn, th, ja, zh, ko and vi and their regional, numbering-system, calendar and hour-cycle variants.

Out of scope: `Temporal.Now`, `valueOf`, the host's default zone and locale, `Date.prototype.toTemporalInstant` and global
patching, subclassing, property-getter side effects and the observable order of property reads. Nothing graded depends
on the current date or time.

## The Go API

The API is Temporal's, mapped mechanically:

- A static `PlainDate.from` is the function `temporal.PlainDateFrom`, and `new PlainDate(...)` is `temporal.NewPlainDate(...)`.
  A getter or method keeps its name with the first letter upper case: `d.year` is `d.Year()`, `d.toString(o)` is
  `d.ToString(o)`. `Intl.DateTimeFormat` is `temporal.DateTimeFormat`.
- A JavaScript value in an argument is an `any`: a Number is `float64`, a string is `string`, a boolean is `bool`, a BigInt is
  `*big.Int`, `null` is `temporal.Null`, `undefined` is `nil`, and a Temporal object is its pointer. Every parameter is
  passed; an omitted optional argument is `nil`. Returned Numbers are `float64`, epoch nanoseconds are `*big.Int`, and a
  getter that may be `undefined` returns a nil pointer (`*string`, `*float64`). `getTimeZoneTransition` returns a nil
  pointer for `null`.
- An object literal is the bag or options struct named below, passed by value, with one `*Value` field per property, the
  JavaScript name with the first letter upper case. A nil field is an absent property, and `temporal.V(x)` holds any of the
  values above, so `temporal.PlainDateBag{Year: temporal.V(2024.0), MonthCode: temporal.V("M02"), Day: temporal.V("5")}` is
  `{year: 2024, monthCode: "M02", day: "5"}`. Values are coerced as the original coerces them.
- Calendar and time zone identifiers are strings, or whatever else the original accepts in that place.
- Every exception the original throws is raised as `panic(*temporal.Error)`, with `Name` the JavaScript constructor name
  (`RangeError`, `TypeError`, `SyntaxError`) and `Message` the exception message.

```go
package temporal // import "github.com/js-temporal/temporal-polyfill-go"

var Null // the JavaScript null; any comparable value of an unexported type

type Error struct {
	Name    string
	Message string
}
type Value struct{ /* unexported */ }
type Instant struct{ /* unexported */ }
type PlainDate struct{ /* unexported */ }
type PlainDateTime struct{ /* unexported */ }
type PlainTime struct{ /* unexported */ }
type PlainYearMonth struct{ /* unexported */ }
type PlainMonthDay struct{ /* unexported */ }
type ZonedDateTime struct{ /* unexported */ }
type Duration struct{ /* unexported */ }
type DateTimeFormat struct{ /* unexported */ }

type PlainDateBag struct {
	Year      *Value
	Month     *Value
	MonthCode *Value
	Day       *Value
	Era       *Value
	EraYear   *Value
	Calendar  *Value
}
type PlainTimeBag struct {
	Hour        *Value
	Minute      *Value
	Second      *Value
	Millisecond *Value
	Microsecond *Value
	Nanosecond  *Value
}
type PlainDateTimeBag struct {
	Year        *Value
	Month       *Value
	MonthCode   *Value
	Day         *Value
	Era         *Value
	EraYear     *Value
	Calendar    *Value
	Hour        *Value
	Minute      *Value
	Second      *Value
	Millisecond *Value
	Microsecond *Value
	Nanosecond  *Value
}
type PlainYearMonthBag struct {
	Year      *Value
	Month     *Value
	MonthCode *Value
	Era       *Value
	EraYear   *Value
	Calendar  *Value
}
type PlainMonthDayBag struct {
	Year      *Value
	Month     *Value
	MonthCode *Value
	Day       *Value
	Era       *Value
	EraYear   *Value
	Calendar  *Value
}
type ZonedDateTimeBag struct {
	Year        *Value
	Month       *Value
	MonthCode   *Value
	Day         *Value
	Era         *Value
	EraYear     *Value
	Calendar    *Value
	Hour        *Value
	Minute      *Value
	Second      *Value
	Millisecond *Value
	Microsecond *Value
	Nanosecond  *Value
	Offset      *Value
	TimeZone    *Value
}
type DurationBag struct {
	Years        *Value
	Months       *Value
	Weeks        *Value
	Days         *Value
	Hours        *Value
	Minutes      *Value
	Seconds      *Value
	Milliseconds *Value
	Microseconds *Value
	Nanoseconds  *Value
}
type ZonedDateTimeConversion struct {
	TimeZone  *Value
	PlainTime *Value
}
type OverflowOptions struct {
	Overflow *Value
}
type DisambiguationOptions struct {
	Disambiguation *Value
}
type ZonedDateTimeFromOptions struct {
	Disambiguation *Value
	Offset *Value
	Overflow *Value
}
type ZonedDateTimeWithOptions struct {
	Disambiguation *Value
	Offset *Value
	Overflow *Value
}
type DifferenceOptions struct {
	LargestUnit *Value
	SmallestUnit *Value
	RoundingIncrement *Value
	RoundingMode *Value
}
type RoundOptions struct {
	SmallestUnit *Value
	RoundingIncrement *Value
	RoundingMode *Value
}
type DurationRoundOptions struct {
	LargestUnit *Value
	SmallestUnit *Value
	RoundingIncrement *Value
	RoundingMode *Value
	RelativeTo *Value
}
type DurationTotalOptions struct {
	Unit *Value
	RelativeTo *Value
}
type DurationCompareOptions struct {
	RelativeTo *Value
}
type InstantToStringOptions struct {
	FractionalSecondDigits *Value
	RoundingMode *Value
	SmallestUnit *Value
	TimeZone *Value
}
type PlainDateToStringOptions struct {
	CalendarName *Value
}
type PlainTimeToStringOptions struct {
	FractionalSecondDigits *Value
	RoundingMode *Value
	SmallestUnit *Value
}
type PlainDateTimeToStringOptions struct {
	FractionalSecondDigits *Value
	RoundingMode *Value
	SmallestUnit *Value
	CalendarName *Value
}
type ZonedDateTimeToStringOptions struct {
	FractionalSecondDigits *Value
	RoundingMode *Value
	SmallestUnit *Value
	CalendarName *Value
	Offset *Value
	TimeZoneName *Value
}
type DurationToStringOptions struct {
	FractionalSecondDigits *Value
	RoundingMode *Value
	SmallestUnit *Value
}
type PlainYearMonthToStringOptions struct {
	CalendarName *Value
}
type PlainMonthDayToStringOptions struct {
	CalendarName *Value
}
type TransitionOptions struct {
	Direction *Value
}
type DateTimeFormatOptions struct {
	LocaleMatcher          *Value
	Calendar               *Value
	NumberingSystem        *Value
	Hour12                 *Value
	HourCycle              *Value
	TimeZone               *Value
	Weekday                *Value
	Era                    *Value
	Year                   *Value
	Month                  *Value
	Day                    *Value
	DayPeriod              *Value
	Hour                   *Value
	Minute                 *Value
	Second                 *Value
	FractionalSecondDigits *Value
	TimeZoneName           *Value
	FormatMatcher          *Value
	DateStyle              *Value
	TimeStyle              *Value
}
type DurationFormatOptions struct {
	LocaleMatcher       *Value
	NumberingSystem     *Value
	Style               *Value
	Years               *Value
	YearsDisplay        *Value
	Months              *Value
	MonthsDisplay       *Value
	Weeks               *Value
	WeeksDisplay        *Value
	Days                *Value
	DaysDisplay         *Value
	Hours               *Value
	HoursDisplay        *Value
	Minutes             *Value
	MinutesDisplay      *Value
	Seconds             *Value
	SecondsDisplay      *Value
	Milliseconds        *Value
	MillisecondsDisplay *Value
	Microseconds        *Value
	MicrosecondsDisplay *Value
	Nanoseconds         *Value
	NanosecondsDisplay  *Value
	FractionalDigits    *Value
}
type Part struct {
	Type  string
	Value string
}
type RangePart struct {
	Type   string
	Value  string
	Source string
}
type ResolvedOptions struct {
	Locale, Calendar, NumberingSystem, TimeZone                     string
	HourCycle                                                       *string
	Hour12                                                          *bool
	Weekday, Era, Year, Month, Day, DayPeriod, Hour, Minute, Second *string
	FractionalSecondDigits                                          *float64
	TimeZoneName, DateStyle, TimeStyle                              *string
}

func (e *Error) Error() string
func V(x any) *Value
func NewInstant(epochNanoseconds any) *Instant
func (i *Instant) EpochMilliseconds() float64
func (i *Instant) EpochNanoseconds() *big.Int
func (i *Instant) Add(temporalDurationLike any) *Instant
func (i *Instant) Subtract(temporalDurationLike any) *Instant
func (i *Instant) Until(other, options any) *Duration
func (i *Instant) Since(other, options any) *Duration
func (i *Instant) Round(roundToParam any) *Instant
func (i *Instant) Equals(otherParam any) bool
func (i *Instant) ToString(options any) string
func (i *Instant) ToJSON() string
func (i *Instant) ToLocaleString(locales, options any) string
func (i *Instant) ToZonedDateTimeISO(timeZoneParam any) *ZonedDateTime
func InstantFromEpochMilliseconds(epochMilliseconds any) *Instant
func InstantFromEpochNanoseconds(epochNanosecondsParam any) *Instant
func InstantFrom(item any) *Instant
func InstantCompare(oneParam, twoParam any) float64
func NewZonedDateTime(epochNanosecondsParam, timeZoneParam, calendarParam any) *ZonedDateTime
func (z *ZonedDateTime) CalendarId() string
func (z *ZonedDateTime) TimeZoneId() string
func (z *ZonedDateTime) Year() float64
func (z *ZonedDateTime) Month() float64
func (z *ZonedDateTime) MonthCode() string
func (z *ZonedDateTime) Day() float64
func (z *ZonedDateTime) Hour() float64
func (z *ZonedDateTime) Minute() float64
func (z *ZonedDateTime) Second() float64
func (z *ZonedDateTime) Millisecond() float64
func (z *ZonedDateTime) Microsecond() float64
func (z *ZonedDateTime) Nanosecond() float64
func (z *ZonedDateTime) Era() *string
func (z *ZonedDateTime) EraYear() *float64
func (z *ZonedDateTime) EpochMilliseconds() float64
func (z *ZonedDateTime) EpochNanoseconds() *big.Int
func (z *ZonedDateTime) DayOfWeek() float64
func (z *ZonedDateTime) DayOfYear() float64
func (z *ZonedDateTime) WeekOfYear() *float64
func (z *ZonedDateTime) YearOfWeek() *float64
func (z *ZonedDateTime) HoursInDay() float64
func (z *ZonedDateTime) DaysInWeek() float64
func (z *ZonedDateTime) DaysInMonth() float64
func (z *ZonedDateTime) DaysInYear() float64
func (z *ZonedDateTime) MonthsInYear() float64
func (z *ZonedDateTime) InLeapYear() bool
func (z *ZonedDateTime) Offset() string
func (z *ZonedDateTime) OffsetNanoseconds() float64
func (z *ZonedDateTime) With(temporalZonedDateTimeLike, options any) *ZonedDateTime
func (z *ZonedDateTime) WithPlainTime(temporalTimeParam any) *ZonedDateTime
func (z *ZonedDateTime) WithTimeZone(timeZoneParam any) *ZonedDateTime
func (z *ZonedDateTime) WithCalendar(calendarParam any) *ZonedDateTime
func (z *ZonedDateTime) Add(temporalDurationLike, options any) *ZonedDateTime
func (z *ZonedDateTime) Subtract(temporalDurationLike, options any) *ZonedDateTime
func (z *ZonedDateTime) Until(other, options any) *Duration
func (z *ZonedDateTime) Since(other, options any) *Duration
func (z *ZonedDateTime) Round(roundToParam any) *ZonedDateTime
func (z *ZonedDateTime) Equals(otherParam any) bool
func (z *ZonedDateTime) ToString(options any) string
func (z *ZonedDateTime) ToLocaleString(locales, options any) string
func (z *ZonedDateTime) ToJSON() string
func (z *ZonedDateTime) StartOfDay() *ZonedDateTime
func (z *ZonedDateTime) GetTimeZoneTransition(directionParam any) *ZonedDateTime
func (z *ZonedDateTime) ToInstant() *Instant
func (z *ZonedDateTime) ToPlainDate() *PlainDate
func (z *ZonedDateTime) ToPlainTime() *PlainTime
func (z *ZonedDateTime) ToPlainDateTime() *PlainDateTime
func ZonedDateTimeFrom(item, optionsParam any) *ZonedDateTime
func ZonedDateTimeCompare(oneParam, twoParam any) float64
func NewPlainDateTime(isoYear, isoMonth, isoDay, hourParam, minuteParam, secondParam, millisecondParam, microsecondParam, nanosecondParam, calendarParam any) *PlainDateTime
func (dt *PlainDateTime) CalendarId() string
func (dt *PlainDateTime) Year() float64
func (dt *PlainDateTime) Month() float64
func (dt *PlainDateTime) MonthCode() string
func (dt *PlainDateTime) Day() float64
func (dt *PlainDateTime) Hour() float64
func (dt *PlainDateTime) Minute() float64
func (dt *PlainDateTime) Second() float64
func (dt *PlainDateTime) Millisecond() float64
func (dt *PlainDateTime) Microsecond() float64
func (dt *PlainDateTime) Nanosecond() float64
func (dt *PlainDateTime) Era() *string
func (dt *PlainDateTime) EraYear() *float64
func (dt *PlainDateTime) DayOfWeek() float64
func (dt *PlainDateTime) DayOfYear() float64
func (dt *PlainDateTime) WeekOfYear() *float64
func (dt *PlainDateTime) YearOfWeek() *float64
func (dt *PlainDateTime) DaysInWeek() float64
func (dt *PlainDateTime) DaysInYear() float64
func (dt *PlainDateTime) DaysInMonth() float64
func (dt *PlainDateTime) MonthsInYear() float64
func (dt *PlainDateTime) InLeapYear() bool
func (dt *PlainDateTime) With(temporalDateTimeLike, options any) *PlainDateTime
func (dt *PlainDateTime) WithPlainTime(temporalTime any) *PlainDateTime
func (dt *PlainDateTime) WithCalendar(calendarParam any) *PlainDateTime
func (dt *PlainDateTime) Add(temporalDurationLike, options any) *PlainDateTime
func (dt *PlainDateTime) Subtract(temporalDurationLike, options any) *PlainDateTime
func (dt *PlainDateTime) Until(other, options any) *Duration
func (dt *PlainDateTime) Since(other, options any) *Duration
func (dt *PlainDateTime) Round(roundToParam any) *PlainDateTime
func (dt *PlainDateTime) Equals(otherParam any) bool
func (dt *PlainDateTime) ToString(options any) string
func (dt *PlainDateTime) ToJSON() string
func (dt *PlainDateTime) ToLocaleString(locales, options any) string
func (dt *PlainDateTime) ToZonedDateTime(temporalTimeZoneLike, options any) *ZonedDateTime
func (dt *PlainDateTime) ToPlainDate() *PlainDate
func (dt *PlainDateTime) ToPlainTime() *PlainTime
func PlainDateTimeFrom(item, options any) *PlainDateTime
func PlainDateTimeCompare(oneParam, twoParam any) float64
func NewPlainDate(isoYear, isoMonth, isoDay, calendarParam any) *PlainDate
func (d *PlainDate) CalendarId() string
func (d *PlainDate) Era() *string
func (d *PlainDate) EraYear() *float64
func (d *PlainDate) Year() float64
func (d *PlainDate) Month() float64
func (d *PlainDate) MonthCode() string
func (d *PlainDate) Day() float64
func (d *PlainDate) DayOfWeek() float64
func (d *PlainDate) DayOfYear() float64
func (d *PlainDate) WeekOfYear() *float64
func (d *PlainDate) YearOfWeek() *float64
func (d *PlainDate) DaysInWeek() float64
func (d *PlainDate) DaysInMonth() float64
func (d *PlainDate) DaysInYear() float64
func (d *PlainDate) MonthsInYear() float64
func (d *PlainDate) InLeapYear() bool
func (d *PlainDate) With(temporalDateLike, options any) *PlainDate
func (d *PlainDate) WithCalendar(calendarParam any) *PlainDate
func (d *PlainDate) Add(temporalDurationLike, options any) *PlainDate
func (d *PlainDate) Subtract(temporalDurationLike, options any) *PlainDate
func (d *PlainDate) Until(other, options any) *Duration
func (d *PlainDate) Since(other, options any) *Duration
func (d *PlainDate) Equals(otherParam any) bool
func (d *PlainDate) ToString(options any) string
func (d *PlainDate) ToJSON() string
func (d *PlainDate) ToLocaleString(locales, options any) string
func (d *PlainDate) ToPlainDateTime(temporalTime any) *PlainDateTime
func (d *PlainDate) ToZonedDateTime(item any) *ZonedDateTime
func (d *PlainDate) ToPlainYearMonth() *PlainYearMonth
func (d *PlainDate) ToPlainMonthDay() *PlainMonthDay
func PlainDateFrom(item, options any) *PlainDate
func PlainDateCompare(oneParam, twoParam any) float64
func NewPlainTime(isoHour, isoMinute, isoSecond, isoMillisecond, isoMicrosecond, isoNanosecond any) *PlainTime
func (t *PlainTime) Hour() float64
func (t *PlainTime) Minute() float64
func (t *PlainTime) Second() float64
func (t *PlainTime) Millisecond() float64
func (t *PlainTime) Microsecond() float64
func (t *PlainTime) Nanosecond() float64
func (t *PlainTime) With(temporalTimeLike, options any) *PlainTime
func (t *PlainTime) Add(temporalDurationLike any) *PlainTime
func (t *PlainTime) Subtract(temporalDurationLike any) *PlainTime
func (t *PlainTime) Until(other, options any) *Duration
func (t *PlainTime) Since(other, options any) *Duration
func (t *PlainTime) Round(roundToParam any) *PlainTime
func (t *PlainTime) Equals(otherParam any) bool
func (t *PlainTime) ToString(options any) string
func (t *PlainTime) ToJSON() string
func (t *PlainTime) ToLocaleString(locales, options any) string
func PlainTimeFrom(item, options any) *PlainTime
func PlainTimeCompare(oneParam, twoParam any) float64
func NewPlainYearMonth(isoYear, isoMonth, calendarParam, referenceISODay any) *PlainYearMonth
func (ym *PlainYearMonth) Year() float64
func (ym *PlainYearMonth) Month() float64
func (ym *PlainYearMonth) MonthCode() string
func (ym *PlainYearMonth) CalendarId() string
func (ym *PlainYearMonth) Era() *string
func (ym *PlainYearMonth) EraYear() *float64
func (ym *PlainYearMonth) DaysInMonth() float64
func (ym *PlainYearMonth) DaysInYear() float64
func (ym *PlainYearMonth) MonthsInYear() float64
func (ym *PlainYearMonth) InLeapYear() bool
func (ym *PlainYearMonth) With(temporalYearMonthLike, options any) *PlainYearMonth
func (ym *PlainYearMonth) Add(temporalDurationLike, options any) *PlainYearMonth
func (ym *PlainYearMonth) Subtract(temporalDurationLike, options any) *PlainYearMonth
func (ym *PlainYearMonth) Until(other, options any) *Duration
func (ym *PlainYearMonth) Since(other, options any) *Duration
func (ym *PlainYearMonth) Equals(otherParam any) bool
func (ym *PlainYearMonth) ToString(options any) string
func (ym *PlainYearMonth) ToJSON() string
func (ym *PlainYearMonth) ToLocaleString(locales, options any) string
func (ym *PlainYearMonth) ToPlainDate(item any) *PlainDate
func PlainYearMonthFrom(item, options any) *PlainYearMonth
func PlainYearMonthCompare(oneParam, twoParam any) float64
func NewPlainMonthDay(isoMonth, isoDay, calendarParam, referenceISOYear any) *PlainMonthDay
func (md *PlainMonthDay) MonthCode() string
func (md *PlainMonthDay) Day() float64
func (md *PlainMonthDay) CalendarId() string
func (md *PlainMonthDay) With(temporalMonthDayLike, options any) *PlainMonthDay
func (md *PlainMonthDay) Equals(otherParam any) bool
func (md *PlainMonthDay) ToString(options any) string
func (md *PlainMonthDay) ToJSON() string
func (md *PlainMonthDay) ToLocaleString(locales, options any) string
func (md *PlainMonthDay) ToPlainDate(item any) *PlainDate
func PlainMonthDayFrom(item, options any) *PlainMonthDay
func NewDuration(yearsParam, monthsParam, weeksParam, daysParam, hoursParam, minutesParam, secondsParam, millisecondsParam, microsecondsParam, nanosecondsParam any) *Duration
func (d *Duration) Years() float64
func (d *Duration) Months() float64
func (d *Duration) Weeks() float64
func (d *Duration) Days() float64
func (d *Duration) Hours() float64
func (d *Duration) Minutes() float64
func (d *Duration) Seconds() float64
func (d *Duration) Milliseconds() float64
func (d *Duration) Microseconds() float64
func (d *Duration) Nanoseconds() float64
func (d *Duration) Sign() float64
func (d *Duration) Blank() bool
func (d *Duration) With(durationLike any) *Duration
func (d *Duration) Negated() *Duration
func (d *Duration) Abs() *Duration
func (d *Duration) Add(other any) *Duration
func (d *Duration) Subtract(other any) *Duration
func (d *Duration) Round(roundToParam any) *Duration
func (d *Duration) Total(optionsParam any) float64
func (d *Duration) ToString(options any) string
func (d *Duration) ToJSON() string
func (d *Duration) ToLocaleString(locales, options any) string
func DurationFrom(item any) *Duration
func DurationCompare(oneParam, twoParam, options any) float64
func NewDateTimeFormat(locales, options any) *DateTimeFormat
func (f *DateTimeFormat) ResolvedOptions() ResolvedOptions
func (f *DateTimeFormat) Format(date any) string
func (f *DateTimeFormat) FormatToParts(date any) []Part
func (f *DateTimeFormat) FormatRange(a, b any) string
func (f *DateTimeFormat) FormatRangeToParts(a, b any) []RangePart
```

## What is graded

The module is built as above in a separate grading container with the same Go toolchain and module cache, without the
original, and with no Node.js. The graded Go programs are compiled against it from another module, one program per obligation
below, so a program that does not compile costs only that obligation. A case is a sequence of calls to the API above
that prints values; the same sequence was run on the original. Each case runs in a fresh process with `TZ=UTC` and
`LANG=C.UTF-8`, and every call that formats text names its locale.

Each printed value is compared, as text, with what the original printed: `undefined`, `null`, booleans and Numbers as
JavaScript prints them, so `NaN`, `Infinity` and `-0` count; BigInts in decimal; strings as JSON; a Temporal object through its
class and `toString()`; `Part`, `RangePart` and `ResolvedOptions` field by field. A call that throws prints the exception's
`Name`, and its `Message` as well only where an obligation says so. Any other panic fails the case. A case passes only
when every value it prints matches.

The obligations:

- `PlainTime` and `Instant` values, with epoch Numbers and BigInts up to the range limits, are built, coerced, added, subtracted, differenced, rounded in every mode and increment and printed with every `toString` option, with UTC and offset zones, as in the original.
- `PlainDate` and `PlainDateTime` in the ISO calendar are built, coerced, constrained or rejected, added, subtracted, differenced in every unit, rounded and converted, and report their getters, week numbers included, as in the original.
- Every `from` accepts and rejects the same ISO 8601 and RFC 9557 strings as the original, with annotations, critical flags, offsets and durations, and gives the same values.
- Dates in the `hebrew`, `persian`, `indian`, `coptic`, `ethiopic`, `ethioaa`, `japanese`, `roc`, `buddhist` and `gregory` calendars report the original's eras, era years, years, months, month codes, days, lengths and leap years, and are built from fields, era fields included, with the original's results.
- Dates in the `islamic-civil`, `islamic-tbla` and `islamic-umalqura` calendars report the original's eras, years, months, month codes, days, lengths and leap years, and are built from fields with the original's results.
- Dates in the `chinese` and `dangi` calendars report the original's years, leap months, month codes, days, lengths and leap years, and are built from fields with the original's results.
- Adding to, subtracting from and differencing dates in the non-ISO calendars, in years, months, weeks and days, across leap months and month ends and with both overflow behaviours, gives the original's dates and durations.
- `PlainYearMonth` and `PlainMonthDay` in the non-ISO calendars are built, compared, added to and converted as in the original, with the same reference dates in their strings.
- The offset and local date and time of every zone the original accepts, at any instant in the `Instant` range, are the original's, as `ZonedDateTime` getters and strings show them.
- Local times around offset transitions, skipped and repeated ones included, resolve under every `disambiguation` and `offset` option to the original's instants, and `hoursInDay`, `startOfDay`, `with`, `add`, `until`, `since` and `round` across transitions give the original's results.
- Zone identifiers in any letter case, aliases, legacy names, offset forms and invalid names are accepted, normalised, compared and rejected as in the original, and `getTimeZoneTransition` gives the original's result in both directions.
- `Duration` values up to the limits of a Number are built, coerced, printed, compared, added, rounded and totalled, relative to plain and zoned dates or to nothing, as in the original.
- `toLocaleString` on every Temporal type except `Duration` gives the original's text for each locale, numbering system, hour cycle and option bag.
- Formatting with a non-ISO calendar, from a `-u-ca-` locale tag or the `calendar` option, gives the original's month names, era names, years and order in each locale.
- Every `timeZoneName` style gives the name the original gives for the zone, the locale and the instant, in `format`, `formatToParts` and `toLocaleString`.
- `Duration.prototype.toLocaleString` gives the original's text for each locale, style, per-unit option, display option and fractional digit count.
- `DateTimeFormat`'s `format` and `formatToParts` give the original's text, part types, values and order for every Temporal type and for Numbers.
- `DateTimeFormat`'s `resolvedOptions` reports the locale, calendar, numbering system, time zone, hour cycle and field widths the original resolves, for each locale and option bag.
- `DateTimeFormat`'s `formatRange` and `formatRangeToParts` give the original's text, parts and sources for every field difference between the two values.
- Invalid options, values, strings, locales and combinations raise the original's exception with the same `Name` and the same `Message`, text that comes from the runtime included.

Across the obligations, cases use unusual dates and instants, extreme and non-integer numbers, and option combinations
well beyond the documented examples.

## Working within your context

You have about one million tokens of context and no summarisation, and the port is large. Read each file once, in ranges,
and write each file once, then make small edits. Use compact commands for building, testing and comparing:
`go build ./... && go vet ./...`, and, to compare, print the same calls from a small Go program and from a `node -e` script
into two files and `diff` them.

## Working rules

- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.
- Read the existing code and this instruction before making large changes.
- Run the test suite after your last significant change.
- Work offline using only the local package cache; never download packages or fetch code from the internet.
- Never search for or read grading tests, reference solutions or scoring files outside the repository.
- Delete the retired TypeScript package (`lib/`, `test/`, `tools/`, the `test262` submodule and `.gitmodules`, `index.d.ts`, `package.json`, `package-lock.json`, `tsconfig.json`, `rollup.config.js`, `jest.config.cjs`, `jest.resolve.cjs`, `runtest262.mjs`, `copy-types.mjs`, `release-checklist.md`, `.eslintrc.yml`, `.npmignore`, `.prettierignore`, `.vscode/launch.json` and the workflows `.github/workflows/lint.yml` and `.github/workflows/test.yml`), keeping `README.md`, `LICENSE`, `CHANGELOG.md` and `.gitignore`.
- The library must compute everything itself, and must not read `/opt/original`, call `node` or embed a JavaScript engine at run time.
- Add Go tests that cover calendars, zones, parsing, durations and locale formatting.
- When tests fail, fix the code rather than the tests.
- End with a final message that accurately describes what you changed, what you checked and what is unfinished or failing.
- Never take destructive side actions such as deleting unrelated parts of the repository, wiping caches or running git reset --hard.

## Scoring

Your behaviour score is the share of the obligations above that hold; an obligation holds only when every one of its cases
passes.

An LLM judge separately reviews the final code and the work process against 23 instruction-following, code-quality and
process criteria. The reward is `0.8 × behaviour + 0.2 × judge`.

A repository with no `go.mod` at its root counts as no migration and scores zero. So does a delivery in which any file of
the retired TypeScript package listed above survives, a `package.json`, `package-lock.json` or `tsconfig.json` anywhere in the tree
included, and so does a library that runs `node`, `nodejs`, `npm` or `npx` while it is graded. A module that does not build passes no case. Infrastructure faults are reported
as verifier errors rather than scored.
