package temporal

import "math/big"

// Instant is Temporal.Instant.
type Instant struct {
	epochNanoseconds *big.Int
}

// ZonedDateTime is Temporal.ZonedDateTime.
type ZonedDateTime struct {
	epochNanoseconds *big.Int
	timeZone         string
	calendar         string
}

// PlainDateTime is Temporal.PlainDateTime.
type PlainDateTime struct {
	isoDateTime isoDateTime
	calendar    string
}

// PlainDate is Temporal.PlainDate.
type PlainDate struct {
	isoDate  isoDate
	calendar string
}

// PlainTime is Temporal.PlainTime.
type PlainTime struct {
	time timeRecord
}

// PlainYearMonth is Temporal.PlainYearMonth.
type PlainYearMonth struct {
	isoDate  isoDate
	calendar string
}

// PlainMonthDay is Temporal.PlainMonthDay.
type PlainMonthDay struct {
	isoDate  isoDate
	calendar string
}

// Duration is Temporal.Duration.
type Duration struct {
	years, months, weeks, days              float64
	hours, minutes, seconds                 float64
	milliseconds, microseconds, nanoseconds float64
}

func createTemporalInstant(epochNanoseconds *big.Int) *Instant {
	validateEpochNanoseconds(epochNanoseconds)
	return &Instant{epochNanoseconds: new(big.Int).Set(epochNanoseconds)}
}

func createTemporalZonedDateTime(epochNanoseconds *big.Int, timeZone, calendar string) *ZonedDateTime {
	validateEpochNanoseconds(epochNanoseconds)
	return &ZonedDateTime{
		epochNanoseconds: new(big.Int).Set(epochNanoseconds),
		timeZone:         timeZone,
		calendar:         calendar,
	}
}

func createTemporalDate(d isoDate, calendar string) *PlainDate {
	rejectDateRange(d)
	return &PlainDate{isoDate: d, calendar: calendar}
}

func createTemporalDateTime(dt isoDateTime, calendar string) *PlainDateTime {
	rejectDateTimeRange(dt)
	return &PlainDateTime{isoDateTime: dt, calendar: calendar}
}

func createTemporalTime(t timeRecord) *PlainTime {
	return &PlainTime{time: timeRecord{
		hour: t.hour, minute: t.minute, second: t.second,
		millisecond: t.millisecond, microsecond: t.microsecond, nanosecond: t.nanosecond,
	}}
}

func createTemporalYearMonth(d isoDate, calendar string) *PlainYearMonth {
	rejectYearMonthRange(d)
	return &PlainYearMonth{isoDate: d, calendar: calendar}
}

func createTemporalMonthDay(d isoDate, calendar string) *PlainMonthDay {
	rejectDateRange(d)
	return &PlainMonthDay{isoDate: d, calendar: calendar}
}

func newDurationRecord(years, months, weeks, days, hours, minutes, seconds, milliseconds, microseconds, nanoseconds float64) *Duration {
	rejectDuration(years, months, weeks, days, hours, minutes, seconds, milliseconds, microseconds, nanoseconds)
	return &Duration{
		years: years, months: months, weeks: weeks, days: days,
		hours: hours, minutes: minutes, seconds: seconds,
		milliseconds: milliseconds, microseconds: microseconds, nanoseconds: nanoseconds,
	}
}

func durationSign(d *Duration) float64 {
	fields := []float64{d.years, d.months, d.weeks, d.days, d.hours, d.minutes,
		d.seconds, d.milliseconds, d.microseconds, d.nanoseconds}
	for _, prop := range fields {
		if prop != 0 {
			if prop < 0 {
				return -1
			}
			return 1
		}
	}
	return 0
}

func createNegatedTemporalDuration(d *Duration) *Duration {
	return newDurationRecord(-d.years, -d.months, -d.weeks, -d.days, -d.hours, -d.minutes,
		-d.seconds, -d.milliseconds, -d.microseconds, -d.nanoseconds)
}
