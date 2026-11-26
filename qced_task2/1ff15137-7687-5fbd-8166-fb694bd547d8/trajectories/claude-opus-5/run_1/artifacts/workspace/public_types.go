package temporal

// The structs below stand in for the JavaScript object literals that the
// Temporal API accepts. A nil field is an absent property.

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
	Offset         *Value
	Overflow       *Value
}

type ZonedDateTimeWithOptions struct {
	Disambiguation *Value
	Offset         *Value
	Overflow       *Value
}

type DifferenceOptions struct {
	LargestUnit       *Value
	SmallestUnit      *Value
	RoundingIncrement *Value
	RoundingMode      *Value
}

type RoundOptions struct {
	SmallestUnit      *Value
	RoundingIncrement *Value
	RoundingMode      *Value
}

type DurationRoundOptions struct {
	LargestUnit       *Value
	SmallestUnit      *Value
	RoundingIncrement *Value
	RoundingMode      *Value
	RelativeTo        *Value
}

type DurationTotalOptions struct {
	Unit       *Value
	RelativeTo *Value
}

type DurationCompareOptions struct {
	RelativeTo *Value
}

type InstantToStringOptions struct {
	FractionalSecondDigits *Value
	RoundingMode           *Value
	SmallestUnit           *Value
	TimeZone               *Value
}

type PlainDateToStringOptions struct {
	CalendarName *Value
}

type PlainTimeToStringOptions struct {
	FractionalSecondDigits *Value
	RoundingMode           *Value
	SmallestUnit           *Value
}

type PlainDateTimeToStringOptions struct {
	FractionalSecondDigits *Value
	RoundingMode           *Value
	SmallestUnit           *Value
	CalendarName           *Value
}

type ZonedDateTimeToStringOptions struct {
	FractionalSecondDigits *Value
	RoundingMode           *Value
	SmallestUnit           *Value
	CalendarName           *Value
	Offset                 *Value
	TimeZoneName           *Value
}

type DurationToStringOptions struct {
	FractionalSecondDigits *Value
	RoundingMode           *Value
	SmallestUnit           *Value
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

// Part is one piece of formatted text, as Intl.DateTimeFormat.formatToParts
// returns it.
type Part struct {
	Type  string
	Value string
}

// RangePart is one piece of a formatted range.
type RangePart struct {
	Type   string
	Value  string
	Source string
}

// ResolvedOptions is the result of DateTimeFormat.resolvedOptions.
type ResolvedOptions struct {
	Locale, Calendar, NumberingSystem, TimeZone                     string
	HourCycle                                                       *string
	Hour12                                                          *bool
	Weekday, Era, Year, Month, Day, DayPeriod, Hour, Minute, Second *string
	FractionalSecondDigits                                          *float64
	TimeZoneName, DateStyle, TimeStyle                              *string
}
