package temporal

import (
	"math/big"
	"strings"
	"testing"
)

// call runs f and reports either the value it returned or the name and message
// of the exception it raised, in the form "RangeError: message".
func call(f func() string) (result string) {
	defer func() {
		if r := recover(); r != nil {
			if err, ok := r.(*Error); ok {
				result = err.Name + ": " + err.Message
				return
			}
			panic(r)
		}
	}()
	return f()
}

func TestParseStrings(t *testing.T) {
	cases := []struct {
		text string
		fn   func(string) string
		want string
	}{
		{"2024-03-15", func(s string) string { return PlainDateFrom(s, nil).ToString(nil) }, "2024-03-15"},
		{"20240315T123456", func(s string) string { return PlainDateTimeFrom(s, nil).ToString(nil) }, "2024-03-15T12:34:56"},
		{"2024-03-15 12:34:56", func(s string) string { return PlainDateTimeFrom(s, nil).ToString(nil) }, "2024-03-15T12:34:56"},
		{"2024-03-15", func(s string) string { return InstantFrom(s).ToString(nil) },
			"RangeError: Temporal.Instant requires a time zone offset"},
		{"2024-03-15t12:34:56z", func(s string) string { return PlainDateFrom(s, nil).ToString(nil) },
			"RangeError: Z designator not supported for PlainDate"},
		{"2024-03-15T12:34:56+0100", func(s string) string { return ZonedDateTimeFrom(s, nil).ToString(nil) },
			"RangeError: Temporal.ZonedDateTime requires a time zone ID in brackets"},
		{"2024-03-15T12:34:56Z[Europe/Paris]", func(s string) string { return InstantFrom(s).ToString(nil) },
			"2024-03-15T12:34:56Z"},
		{"2024-03-15T12:34:56[foo=bar]", func(s string) string { return PlainDateFrom(s, nil).ToString(nil) },
			"2024-03-15"},
		{"2024-03-15T12:34:56[!foo=bar]", func(s string) string { return PlainDateFrom(s, nil).ToString(nil) },
			"RangeError: Unrecognized annotation: !foo=bar"},
		{"2024-03-15T24:00:00", func(s string) string { return PlainDateTimeFrom(s, nil).ToString(nil) },
			"RangeError: value out of range: 0 <= 24 <= 23"},
		{"2024-02-30", func(s string) string { return PlainDateFrom(s, nil).ToString(nil) },
			"RangeError: value out of range: 1 <= 30 <= 29"},
		{"-000000-03-15", func(s string) string { return PlainDateFrom(s, nil).ToString(nil) },
			"RangeError: invalid RFC 9557 string: -000000-03-15"},
		{"+275760-09-13", func(s string) string { return PlainDateFrom(s, nil).ToString(nil) }, "+275760-09-13"},
		{"+275760-09-14", func(s string) string { return PlainDateFrom(s, nil).ToString(nil) },
			"RangeError: +275760-09-14 is outside of supported range"},
		{"2024-03", func(s string) string { return PlainYearMonthFrom(s, nil).ToString(nil) }, "2024-03"},
		{"2024-03[u-ca=hebrew]", func(s string) string { return PlainYearMonthFrom(s, nil).ToString(nil) },
			"RangeError: YYYY-MM format is only valid with iso8601 calendar"},
		{"--03-15", func(s string) string { return PlainMonthDayFrom(s, nil).ToString(nil) }, "03-15"},
		{"03-15[u-ca=hebrew]", func(s string) string { return PlainMonthDayFrom(s, nil).ToString(nil) },
			"RangeError: MM-DD format is only valid with iso8601 calendar"},
		{"12:34:56.123", func(s string) string { return PlainTimeFrom(s, nil).ToString(nil) }, "12:34:56.123"},
		{"1234", func(s string) string { return PlainTimeFrom(s, nil).ToString(nil) }, "12:34:00"},
		{"12:34:56Z", func(s string) string { return PlainTimeFrom(s, nil).ToString(nil) },
			"RangeError: Z designator not supported for PlainTime"},
		{"P1Y2M3W4DT5H6M7.123456789S", func(s string) string { return DurationFrom(s).ToString(nil) },
			"P1Y2M3W4DT5H6M7.123456789S"},
		{"+P1Y", func(s string) string { return DurationFrom(s).ToString(nil) }, "P1Y"},
		{"PT1.5H", func(s string) string { return DurationFrom(s).ToString(nil) }, "PT1H30M"},
		{"P1YT", func(s string) string { return DurationFrom(s).ToString(nil) }, "RangeError: invalid duration: P1YT"},
		{"P4294967296Y", func(s string) string { return DurationFrom(s).ToString(nil) },
			"RangeError: years, months, and weeks must be < 2³²"},
		{"PT1H2.5M3S", func(s string) string { return DurationFrom(s).ToString(nil) },
			"RangeError: only the smallest unit can be fractional"},
		{"2024-03-15T12:34:56[-08:00]", func(s string) string { return ZonedDateTimeFrom(s, nil).ToString(nil) },
			"2024-03-15T12:34:56-08:00[-08:00]"},
		{"2024-03-15T12:34:56-08:00[-08:00]", func(s string) string { return InstantFrom(s).ToString(nil) },
			"2024-03-15T20:34:56Z"},
		{"2024-03-15T12:34:56+01:00:30", func(s string) string { return InstantFrom(s).ToString(nil) },
			"2024-03-15T11:34:26Z"},
		{"2024-11-03T01:30:00[America/New_York]", func(s string) string { return ZonedDateTimeFrom(s, nil).ToString(nil) },
			"2024-11-03T01:30:00-04:00[America/New_York]"},
		{"2024-03-10T02:30:00[America/New_York]", func(s string) string { return ZonedDateTimeFrom(s, nil).ToString(nil) },
			"2024-03-10T03:30:00-04:00[America/New_York]"},
	}
	for _, c := range cases {
		got := call(func() string { return c.fn(c.text) })
		if got != c.want {
			t.Errorf("%q: got %q, want %q", c.text, got, c.want)
		}
	}
}

func TestCalendarFields(t *testing.T) {
	cases := []struct {
		iso      string
		calendar string
		want     string
	}{
		{"2024-03-15", "hebrew", "am,5784,5784,7,M06,5,29,383,13"},
		{"2024-03-15", "islamic-umalqura", "ah,1445,1445,9,M09,5,30,354,12"},
		{"2024-03-15", "islamic-civil", "ah,1445,1445,9,M09,5,30,355,12"},
		{"2024-03-15", "islamic-tbla", "ah,1445,1445,9,M09,6,30,355,12"},
		{"2024-03-15", "persian", "ap,1402,1402,12,M12,25,29,365,12"},
		{"2024-03-15", "indian", "shaka,1945,1945,12,M12,25,30,365,12"},
		{"2024-03-15", "coptic", "am,1740,1740,7,M07,6,30,365,13"},
		{"2024-03-15", "ethiopic", "am,2016,2016,7,M07,6,30,365,13"},
		{"2024-03-15", "ethioaa", "aa,7516,7516,7,M07,6,30,365,13"},
		{"2024-03-15", "japanese", "reiwa,6,2024,3,M03,15,31,366,12"},
		{"2024-03-15", "roc", "roc,113,113,3,M03,15,31,366,12"},
		{"2024-03-15", "buddhist", "be,2567,2567,3,M03,15,31,366,12"},
		{"2024-03-15", "gregory", "ce,2024,2024,3,M03,15,31,366,12"},
		{"2024-03-15", "chinese", ",,2024,2,M02,6,30,354,12"},
		{"2024-03-15", "dangi", ",,2024,2,M02,6,30,354,12"},
		{"0001-01-01", "gregory", "ce,1,1,1,M01,1,31,365,12"},
		{"-000500-07-15", "gregory", "bce,501,-500,7,M07,15,31,365,12"},
		{"-000500-07-15", "hebrew", "am,3260,3260,11,M10,22,29,383,13"},
		{"-000500-07-15", "coptic", "am,-784,-784,11,M11,26,30,365,13"},
	}
	for _, c := range cases {
		d := PlainDateFrom(c.iso, nil).WithCalendar(c.calendar)
		era := ""
		if e := d.Era(); e != nil {
			era = *e
		}
		eraYear := ""
		if e := d.EraYear(); e != nil {
			eraYear = formatJSNumber(*e)
		}
		got := strings.Join([]string{era, eraYear, formatJSNumber(d.Year()), formatJSNumber(d.Month()),
			d.MonthCode(), formatJSNumber(d.Day()), formatJSNumber(d.DaysInMonth()),
			formatJSNumber(d.DaysInYear()), formatJSNumber(d.MonthsInYear())}, ",")
		if got != c.want {
			t.Errorf("%s in %s: got %q, want %q", c.iso, c.calendar, got, c.want)
		}
	}
}

func TestCalendarArithmetic(t *testing.T) {
	cases := []struct {
		calendar string
		iso      string
		duration string
		overflow string
		want     string
	}{
		{"hebrew", "2024-03-15", "P1Y", "constrain", "2025-03-05[u-ca=hebrew]"},
		{"hebrew", "2024-03-15", "P1M", "constrain", "2024-04-13[u-ca=hebrew]"},
		{"hebrew", "2024-03-15", "P13M", "constrain", "2025-04-03[u-ca=hebrew]"},
		{"hebrew", "2024-03-15", "-P1Y", "constrain", "2023-02-26[u-ca=hebrew]"},
		{"islamic-umalqura", "2024-03-15", "P1M", "constrain", "2024-04-14[u-ca=islamic-umalqura]"},
		{"coptic", "2024-03-15", "P1M", "constrain", "2024-04-14[u-ca=coptic]"},
		{"coptic", "2024-03-15", "P13M", "constrain", "2025-03-15[u-ca=coptic]"},
		{"persian", "2024-03-15", "P1Y", "constrain", "2025-03-15[u-ca=persian]"},
		{"indian", "2024-03-15", "P1Y", "constrain", "2025-03-16[u-ca=indian]"},
		{"chinese", "2024-03-15", "P1M", "constrain", "2024-04-14[u-ca=chinese]"},
		{"dangi", "2024-03-15", "P1Y", "constrain", "2025-03-05[u-ca=dangi]"},
		{"japanese", "2024-02-29", "P1Y", "reject", "RangeError: value out of range: 1 <= 29 <= 28"},
		{"gregory", "2024-02-29", "P1Y", "constrain", "2025-02-28[u-ca=gregory]"},
	}
	for _, c := range cases {
		d := PlainDateFrom(c.iso, nil).WithCalendar(c.calendar)
		got := call(func() string {
			return d.Add(c.duration, OverflowOptions{Overflow: V(c.overflow)}).ToString(nil)
		})
		if got != c.want {
			t.Errorf("%s %s + %s (%s): got %q, want %q", c.calendar, c.iso, c.duration, c.overflow, got, c.want)
		}
	}
}

func TestCalendarDifference(t *testing.T) {
	cases := []struct {
		calendar string
		from, to string
		unit     string
		want     string
	}{
		{"hebrew", "2024-02-29", "2024-03-15", "month", "P15D"},
		{"hebrew", "2023-01-31", "2024-03-15", "year", "P1Y1M26D"},
		{"hebrew", "2023-01-31", "2024-03-15", "month", "P13M26D"},
		{"islamic-civil", "2023-01-31", "2024-03-15", "year", "P1Y1M25D"},
		{"coptic", "2023-01-31", "2024-03-15", "year", "P1Y1M13D"},
		{"chinese", "2023-01-31", "2024-03-15", "year", "P1Y25D"},
		{"iso8601", "2024-01-31", "2025-03-01", "month", "P13M1D"},
		{"iso8601", "2024-01-31", "2025-03-01", "week", "P56W3D"},
	}
	for _, c := range cases {
		a := PlainDateFrom(c.from, nil).WithCalendar(c.calendar)
		b := PlainDateFrom(c.to, nil).WithCalendar(c.calendar)
		got := call(func() string {
			return a.Until(b, DifferenceOptions{LargestUnit: V(c.unit)}).ToString(nil)
		})
		if got != c.want {
			t.Errorf("%s %s until %s (%s): got %q, want %q", c.calendar, c.from, c.to, c.unit, got, c.want)
		}
	}
}

func TestTimeZoneIdentifiers(t *testing.T) {
	cases := []struct{ input, want string }{
		{"UTC", "UTC"},
		{"utc", "UTC"},
		{"america/new_york", "America/New_York"},
		{"AMERICA/NEW_YORK", "America/New_York"},
		{"Asia/Kolkata", "Asia/Kolkata"},
		{"asia/calcutta", "Asia/Calcutta"},
		{"us/pacific", "US/Pacific"},
		{"America/Knox_IN", "America/Knox_IN"},
		{"Antarctica/South_Pole", "Antarctica/South_Pole"},
		{"gb-eire", "GB-Eire"},
		{"etc/gmt+5", "Etc/GMT+5"},
		{"Etc/Zulu", "Etc/Zulu"},
		{"+01:00", "+01:00"},
		{"-0800", "-08:00"},
		{"+01", "+01:00"},
		{"+01:30:30", "RangeError: Seconds not allowed in offset time zone: +01:30:30"},
		{"PST", "RangeError: PST is a legacy time zone identifier from ICU. Use America/Los_Angeles instead"},
		{"Not/AZone", "RangeError: Unrecognized time zone Not/AZone"},
		{"America/New York", "RangeError: Invalid time zone: America/New York"},
	}
	for _, c := range cases {
		got := call(func() string {
			return InstantFromEpochMilliseconds(0.0).ToZonedDateTimeISO(c.input).TimeZoneId()
		})
		if got != c.want {
			t.Errorf("%q: got %q, want %q", c.input, got, c.want)
		}
	}
}

func TestTimeZoneOffsetsAndTransitions(t *testing.T) {
	cases := []struct {
		zone    string
		instant string
		offset  string
		next    string
		prev    string
	}{
		{"America/New_York", "2024-06-15T00:00Z", "-04:00",
			"2024-11-03T01:00:00-05:00[America/New_York]", "2024-03-10T03:00:00-04:00[America/New_York]"},
		{"Europe/London", "1970-01-01T00:00Z", "+01:00",
			"1971-10-31T02:00:00+00:00[Europe/London]", "1968-02-18T03:00:00+01:00[Europe/London]"},
		{"Asia/Tokyo", "2024-06-15T00:00Z", "+09:00", "null",
			"1951-09-09T00:00:00+09:00[Asia/Tokyo]"},
		{"UTC", "2024-06-15T00:00Z", "+00:00", "null", "null"},
		{"+05:30", "2024-06-15T00:00Z", "+05:30", "null", "null"},
		{"Australia/Lord_Howe", "2024-06-15T00:00Z", "+10:30",
			"2024-10-06T02:30:00+11:00[Australia/Lord_Howe]", "2024-04-07T01:30:00+10:30[Australia/Lord_Howe]"},
	}
	for _, c := range cases {
		zdt := InstantFrom(c.instant).ToZonedDateTimeISO(c.zone)
		if got := zdt.Offset(); got != c.offset {
			t.Errorf("%s at %s: offset %q, want %q", c.zone, c.instant, got, c.offset)
		}
		transition := func(direction string) string {
			result := zdt.GetTimeZoneTransition(direction)
			if result == nil {
				return "null"
			}
			return result.ToString(nil)
		}
		if got := transition("next"); got != c.next {
			t.Errorf("%s at %s: next transition %q, want %q", c.zone, c.instant, got, c.next)
		}
		if got := transition("previous"); got != c.prev {
			t.Errorf("%s at %s: previous transition %q, want %q", c.zone, c.instant, got, c.prev)
		}
	}
}

func TestDisambiguation(t *testing.T) {
	cases := []struct {
		local, zone, disambiguation, want string
	}{
		{"2024-03-10T02:30", "America/New_York", "compatible", "2024-03-10T03:30:00-04:00[America/New_York]"},
		{"2024-03-10T02:30", "America/New_York", "earlier", "2024-03-10T01:30:00-05:00[America/New_York]"},
		{"2024-03-10T02:30", "America/New_York", "later", "2024-03-10T03:30:00-04:00[America/New_York]"},
		{"2024-03-10T02:30", "America/New_York", "reject", "RangeError: multiple instants found"},
		{"2024-11-03T01:30", "America/New_York", "compatible", "2024-11-03T01:30:00-04:00[America/New_York]"},
		{"2024-11-03T01:30", "America/New_York", "later", "2024-11-03T01:30:00-05:00[America/New_York]"},
		{"2024-11-03T01:30", "America/New_York", "reject", "RangeError: multiple instants found"},
	}
	for _, c := range cases {
		got := call(func() string {
			return PlainDateTimeFrom(c.local, nil).ToZonedDateTime(c.zone,
				DisambiguationOptions{Disambiguation: V(c.disambiguation)}).ToString(nil)
		})
		if got != c.want {
			t.Errorf("%s in %s (%s): got %q, want %q", c.local, c.zone, c.disambiguation, got, c.want)
		}
	}
}

func TestDurationRoundAndTotal(t *testing.T) {
	d := DurationFrom("P1Y2M3W4DT5H6M7.008009010S")
	cases := []struct {
		unit string
		want string
	}{
		{"year", "P1Y"},
		{"month", "P15M"},
		{"week", "P64W"},
		{"day", "P450D"},
		{"hour", "PT10805H"},
	}
	for _, c := range cases {
		got := call(func() string {
			return d.Round(DurationRoundOptions{SmallestUnit: V(c.unit), LargestUnit: V(c.unit),
				RelativeTo: V("2024-01-01")}).ToString(nil)
		})
		if got != c.want {
			t.Errorf("round to %s: got %q, want %q", c.unit, got, c.want)
		}
	}
	if total := d.Total(DurationTotalOptions{Unit: V("day"), RelativeTo: V("2024-01-01")}); formatJSNumber(total) != "450.2125811112154" {
		t.Errorf("total days: got %s", formatJSNumber(total))
	}
	if got := call(func() string { return formatJSNumber(DurationFrom("P1Y").Total(DurationTotalOptions{Unit: V("day")})) }); got !=
		"RangeError: a starting point is required for years total" {
		t.Errorf("total without relativeTo: got %q", got)
	}
}

func TestInstantRounding(t *testing.T) {
	instant := InstantFrom("2024-03-15T12:34:56.789123456Z")
	cases := []struct {
		unit, mode, want string
	}{
		{"second", "halfExpand", "2024-03-15T12:34:55Z"},
		{"second", "ceil", "2024-03-15T12:35:00Z"},
		{"second", "floor", "2024-03-15T12:34:55Z"},
		{"minute", "halfEven", "2024-03-15T12:35:00Z"},
		{"millisecond", "trunc", "2024-03-15T12:34:56.785Z"},
	}
	for _, c := range cases {
		got := instant.Round(RoundOptions{SmallestUnit: V(c.unit), RoundingIncrement: V(5.0),
			RoundingMode: V(c.mode)}).ToString(nil)
		if got != c.want {
			t.Errorf("round %s %s: got %q, want %q", c.unit, c.mode, got, c.want)
		}
	}
}

func TestEpochRangeLimits(t *testing.T) {
	max, _ := new(big.Int).SetString("8640000000000000000000", 10)
	if got := InstantFromEpochNanoseconds(max).ToString(nil); got != "+275760-09-13T00:00:00Z" {
		t.Errorf("maximum instant: got %q", got)
	}
	tooBig, _ := new(big.Int).SetString("8640000000000000000001", 10)
	if got := call(func() string { return InstantFromEpochNanoseconds(tooBig).ToString(nil) }); got !=
		"RangeError: date/time value is outside of supported range" {
		t.Errorf("out-of-range instant: got %q", got)
	}
	if got := call(func() string { return InstantFromEpochNanoseconds(1.0).ToString(nil) }); got !=
		"TypeError: cannot convert number to bigint" {
		t.Errorf("Number epoch nanoseconds: got %q", got)
	}
}

func TestFormatJSNumber(t *testing.T) {
	cases := []struct {
		value float64
		want  string
	}{
		{0, "0"},
		{-0, "0"},
		{1, "1"},
		{1.5, "1.5"},
		{1e21, "1e+21"},
		{1e-7, "1e-7"},
		{123456789012345680000, "123456789012345680000"},
		{0.000001, "0.000001"},
	}
	for _, c := range cases {
		if got := formatJSNumber(c.value); got != c.want {
			t.Errorf("formatJSNumber(%v): got %q, want %q", c.value, got, c.want)
		}
	}
}

func TestLocaleFormatting(t *testing.T) {
	date := PlainDateFrom("2024-03-15", nil)
	if got := date.ToLocaleString("en-US", nil); got != "3/15/2024" {
		t.Errorf("en-US date: got %q", got)
	}
	resolved := NewDateTimeFormat("en-US", DateTimeFormatOptions{
		TimeZone: V("America/New_York"), Hour: V("numeric"), Minute: V("2-digit")}).ResolvedOptions()
	if resolved.Locale != "en-US" || resolved.Calendar != "gregory" || resolved.NumberingSystem != "latn" ||
		resolved.TimeZone != "America/New_York" {
		t.Errorf("resolved options: %+v", resolved)
	}
	if resolved.HourCycle == nil || *resolved.HourCycle != "h12" {
		t.Errorf("resolved hour cycle: %+v", resolved.HourCycle)
	}
	if got := call(func() string {
		return PlainTimeFrom("12:00", nil).ToLocaleString("en-US", DateTimeFormatOptions{DateStyle: V("long")})
	}); got != "TypeError: toLocaleString of Temporal.PlainTime does not support dateStyle option" {
		t.Errorf("PlainTime with dateStyle: got %q", got)
	}
}
