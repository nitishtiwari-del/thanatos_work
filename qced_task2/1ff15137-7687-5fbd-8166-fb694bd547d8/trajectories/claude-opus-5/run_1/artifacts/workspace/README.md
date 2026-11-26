# Temporal for Go

A Go library that implements [TC39 Proposal: Temporal](https://github.com/tc39/proposal-temporal).

It is a port of the `@js-temporal/polyfill` TypeScript package that this
repository used to hold, and it reproduces that implementation's behaviour,
including the behaviour it inherited from its JavaScript runtime. The library
has no dependencies: calendars, time zones and locale data are computed from
tables built into the module.

```go
import temporal "github.com/js-temporal/temporal-polyfill-go"

date := temporal.PlainDateFrom("2024-03-15[u-ca=hebrew]", nil)
fmt.Println(date.MonthCode(), date.Year()) // M06 5784

zoned := temporal.ZonedDateTimeFrom("2024-11-03T01:30[America/New_York]", nil)
fmt.Println(zoned.ToString(nil)) // 2024-11-03T01:30:00-04:00[America/New_York]
```

## The API

Temporal's API is mapped mechanically onto Go:

* A static method such as `Temporal.PlainDate.from` is the function
  `temporal.PlainDateFrom`, and `new Temporal.PlainDate(...)` is
  `temporal.NewPlainDate(...)`.
* A getter or method keeps its name with the first letter upper case:
  `d.year` is `d.Year()`, `d.toString(options)` is `d.ToString(options)`.
  `Intl.DateTimeFormat` is `temporal.DateTimeFormat`.
* A JavaScript value in an argument is an `any`: a Number is a `float64`, a
  String a `string`, a Boolean a `bool`, a BigInt a `*big.Int`, `null` is
  `temporal.Null`, `undefined` is `nil`, and a Temporal object is its pointer.
  Returned Numbers are `float64`, epoch nanoseconds are `*big.Int`, and a
  getter that may be `undefined` returns a nil pointer.
* An object literal is a bag or options struct with one `*temporal.Value` field
  per property; `temporal.V(x)` holds a value, and a nil field is an absent
  property:

  ```go
  temporal.PlainDateFrom(temporal.PlainDateBag{
      Year: temporal.V(2024.0), MonthCode: temporal.V("M02"), Day: temporal.V("5"),
  }, temporal.OverflowOptions{Overflow: temporal.V("reject")})
  ```

* Every exception that the JavaScript implementation throws is raised as
  `panic(*temporal.Error)`, whose `Name` is the JavaScript constructor name
  (`RangeError`, `TypeError`, `SyntaxError`) and whose `Message` is the
  exception message.

## Scope

Implemented: `Instant`, `ZonedDateTime`, `PlainDateTime`, `PlainDate`,
`PlainTime`, `PlainYearMonth`, `PlainMonthDay` and `Duration` with their
constructors, `from`, `compare`, `equals`, getters, `with*`, arithmetic,
`since`, `until`, `round`, `total`, `toString`, `toJSON` and conversions; every
calendar the original accepts; named and offset time zones with their
transitions.

Partly implemented: the `Intl.DateTimeFormat` wrapper. Option processing,
`resolvedOptions` and the wrapper's own rules and error messages follow the
original, but text is only produced for the Gregorian calendar from the
tabulated month, weekday, era and day period names, and time zone names are
rendered as GMT offsets. `Duration.prototype.toLocaleString` falls back to the
ISO 8601 string.

Out of scope: `Temporal.Now`, the host's default time zone and locale,
`valueOf`, subclassing and global patching.

## Development

`AGENTS.md` describes the layout, how the original's behaviour was reproduced,
and how the generated data in `tzdata_gen.go`, `intl_data_gen.go` and the
calendar data files is regenerated with the tools in `datagen/`.

```
go build ./...
go test ./...
```

## Licence

MIT, see [LICENSE](./LICENSE). The data tables are derived from the Unicode
CLDR/ICU data and the IANA time zone database.
