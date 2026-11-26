package temporal

// NewPlainDate is new Temporal.PlainDate(isoYear, isoMonth, isoDay, calendar).
func NewPlainDate(isoYear, isoMonth, isoDay, calendarParam any) *PlainDate {
	year := toIntegerWithTruncation(isoYear)
	month := toIntegerWithTruncation(isoMonth)
	day := toIntegerWithTruncation(isoDay)
	calendar := "iso8601"
	if calendarParam != nil {
		calendar = canonicalizeCalendar(requireString(calendarParam))
	}
	rejectISODate(toIntClamped(year), toIntClamped(month), toIntClamped(day))
	return createTemporalDate(isoDate{year: toIntClamped(year), month: toIntClamped(month), day: toIntClamped(day)}, calendar)
}

func (d *PlainDate) calendarRecord(req fieldRequest) calendarDateRecord {
	return calendarImplForID(d.calendar).isoToDate(d.isoDate, req)
}

func (d *PlainDate) CalendarId() string { return d.calendar }

func (d *PlainDate) Era() *string {
	record := d.calendarRecord(fieldRequest{})
	if !record.era.ok {
		return nil
	}
	value := record.era.v
	return &value
}

func (d *PlainDate) EraYear() *float64 {
	record := d.calendarRecord(fieldRequest{})
	if !record.eraYear.ok {
		return nil
	}
	value := record.eraYear.v
	return &value
}

func (d *PlainDate) Year() float64 {
	return float64(d.calendarRecord(fieldRequest{}).year)
}

func (d *PlainDate) Month() float64 {
	return float64(d.calendarRecord(fieldRequest{}).month)
}

func (d *PlainDate) MonthCode() string {
	return d.calendarRecord(fieldRequest{monthCode: true}).monthCode
}

func (d *PlainDate) Day() float64 {
	return float64(d.calendarRecord(fieldRequest{}).day)
}

func (d *PlainDate) DayOfWeek() float64 {
	return float64(d.calendarRecord(fieldRequest{dayOfWeek: true}).dayOfWeek)
}

func (d *PlainDate) DayOfYear() float64 {
	return float64(d.calendarRecord(fieldRequest{dayOfYear: true}).dayOfYear)
}

func (d *PlainDate) WeekOfYear() *float64 {
	week := d.calendarRecord(fieldRequest{weekOfYear: true}).weekOfYear
	if week == nil {
		return nil
	}
	value := float64(week.week)
	return &value
}

func (d *PlainDate) YearOfWeek() *float64 {
	week := d.calendarRecord(fieldRequest{weekOfYear: true}).weekOfYear
	if week == nil {
		return nil
	}
	value := float64(week.year)
	return &value
}

func (d *PlainDate) DaysInWeek() float64 {
	return float64(d.calendarRecord(fieldRequest{}).daysInWeek)
}

func (d *PlainDate) DaysInMonth() float64 {
	return float64(d.calendarRecord(fieldRequest{daysInMonth: true}).daysInMonth)
}

func (d *PlainDate) DaysInYear() float64 {
	return float64(d.calendarRecord(fieldRequest{daysInYear: true}).daysInYear)
}

func (d *PlainDate) MonthsInYear() float64 {
	return float64(d.calendarRecord(fieldRequest{monthsInYear: true}).monthsInYear)
}

func (d *PlainDate) InLeapYear() bool {
	return d.calendarRecord(fieldRequest{inLeapYear: true}).inLeapYear
}

func (d *PlainDate) With(temporalDateLike, options any) *PlainDate {
	if !isObject(temporalDateLike) {
		throwTypeError("invalid argument")
	}
	rejectTemporalLikeObject(temporalDateLike)

	calendar := d.calendar
	fields := isoDateToFields(calendar, d.isoDate, "date")
	bag, _ := toProps(temporalDateLike)
	partialDate := prepareCalendarFields(calendar, bag, []string{"year", "month", "monthCode", "day"}, nil, nil, true)
	fields = calendarMergeFields(calendar, fields, partialDate)

	overflow := getTemporalOverflowOption(getOptionsObject(options))
	result := calendarDateFromFields(calendar, fields, overflow)
	return createTemporalDate(result, calendar)
}

func (d *PlainDate) WithCalendar(calendarParam any) *PlainDate {
	calendar := toTemporalCalendarIdentifier(calendarParam)
	return createTemporalDate(d.isoDate, calendar)
}

func (d *PlainDate) Add(temporalDurationLike, options any) *PlainDate {
	return addDurationToDate("add", d, temporalDurationLike, options)
}

func (d *PlainDate) Subtract(temporalDurationLike, options any) *PlainDate {
	return addDurationToDate("subtract", d, temporalDurationLike, options)
}

func (d *PlainDate) Until(other, options any) *Duration {
	return differenceTemporalPlainDate("until", d, other, options)
}

func (d *PlainDate) Since(other, options any) *Duration {
	return differenceTemporalPlainDate("since", d, other, options)
}

func (d *PlainDate) Equals(otherParam any) bool {
	other := toTemporalDate(otherParam, nil)
	if compareISODate(d.isoDate, other.isoDate) != 0 {
		return false
	}
	return calendarEquals(d.calendar, other.calendar)
}

func (d *PlainDate) ToString(options any) string {
	resolvedOptions := getOptionsObject(options)
	showCalendar := getTemporalShowCalendarNameOption(resolvedOptions)
	return temporalDateToString(d, showCalendar)
}

func (d *PlainDate) ToJSON() string {
	return temporalDateToString(d, "auto")
}

func (d *PlainDate) ToLocaleString(locales, options any) string {
	return createDateTimeFormat(locales, options, "date").Format(d)
}

func (d *PlainDate) ToPlainDateTime(temporalTime any) *PlainDateTime {
	t := toTimeRecordOrMidnight(temporalTime)
	return createTemporalDateTime(combineISODateAndTimeRecord(d.isoDate, t), d.calendar)
}

func (d *PlainDate) ToZonedDateTime(item any) *ZonedDateTime {
	var timeZone string
	var temporalTime any
	if isObject(item) {
		bag, _ := toProps(item)
		timeZoneLike, present := bag["timeZone"]
		if !present || timeZoneLike == nil {
			timeZone = toTemporalTimeZoneIdentifier(item)
		} else {
			timeZone = toTemporalTimeZoneIdentifier(timeZoneLike)
			if plainTime, ok := bag["plainTime"]; ok {
				temporalTime = plainTime
			}
		}
	} else {
		timeZone = toTemporalTimeZoneIdentifier(item)
	}

	if temporalTime == nil {
		ns := getStartOfDay(timeZone, d.isoDate)
		return createTemporalZonedDateTime(ns, timeZone, d.calendar)
	}
	t := toTemporalTime(temporalTime, nil)
	dt := combineISODateAndTimeRecord(d.isoDate, t.time)
	ns := getEpochNanosecondsFor(timeZone, dt, "compatible")
	return createTemporalZonedDateTime(ns, timeZone, d.calendar)
}

func (d *PlainDate) ToPlainYearMonth() *PlainYearMonth {
	calendar := d.calendar
	fields := isoDateToFields(calendar, d.isoDate, "date")
	result := calendarYearMonthFromFields(calendar, fields, "constrain")
	return createTemporalYearMonth(result, calendar)
}

func (d *PlainDate) ToPlainMonthDay() *PlainMonthDay {
	calendar := d.calendar
	fields := isoDateToFields(calendar, d.isoDate, "date")
	result := calendarMonthDayFromFields(calendar, fields, "constrain")
	return createTemporalMonthDay(result, calendar)
}

// PlainDateFrom is Temporal.PlainDate.from.
func PlainDateFrom(item, options any) *PlainDate {
	return toTemporalDate(item, options)
}

// PlainDateCompare is Temporal.PlainDate.compare.
func PlainDateCompare(oneParam, twoParam any) float64 {
	one := toTemporalDate(oneParam, nil)
	two := toTemporalDate(twoParam, nil)
	return float64(compareISODate(one.isoDate, two.isoDate))
}

func addDurationToDate(operation string, plainDate *PlainDate, durationLike, options any) *PlainDate {
	calendar := plainDate.calendar

	duration := toTemporalDuration(durationLike)
	if operation == "subtract" {
		duration = createNegatedTemporalDuration(duration)
	}
	dateDur := toDateDurationRecordWithoutTime(duration)

	resolvedOptions := getOptionsObject(options)
	overflow := getTemporalOverflowOption(resolvedOptions)

	addedDate := calendarDateAdd(calendar, plainDate.isoDate, dateDur, overflow)
	return createTemporalDate(addedDate, calendar)
}

func differenceTemporalPlainDate(operation string, plainDate *PlainDate, otherParam, options any) *Duration {
	other := toTemporalDate(otherParam, nil)
	calendar := plainDate.calendar
	otherCalendar := other.calendar
	if !calendarEquals(calendar, otherCalendar) {
		throwRangeError("cannot compute difference between dates of %s and %s calendars", calendar, otherCalendar)
	}

	resolvedOptions := getOptionsObject(options)
	settings := getDifferenceSettings(operation, resolvedOptions, "date", nil, "day", "day")

	if compareISODate(plainDate.isoDate, other.isoDate) == 0 {
		return &Duration{}
	}

	dateDifference := calendarDateUntil(calendar, plainDate.isoDate, other.isoDate, settings.largestUnit)

	duration := internalDuration{date: dateDifference, time: zeroTimeDuration()}
	roundingIsNoop := settings.smallestUnit == "day" && settings.roundingIncrement == 1
	if !roundingIsNoop {
		dt := combineISODateAndTimeRecord(plainDate.isoDate, midnightTimeRecord())
		dtOther := combineISODateAndTimeRecord(other.isoDate, midnightTimeRecord())
		originEpochNs := getUTCEpochNanoseconds(dt)
		destEpochNs := getUTCEpochNanoseconds(dtOther)
		duration = roundRelativeDuration(duration, originEpochNs, destEpochNs, dt, "", false, calendar,
			settings.largestUnit, settings.roundingIncrement, settings.smallestUnit, settings.roundingMode)
	}

	result := temporalDurationFromInternal(duration, "day")
	if operation == "since" {
		result = createNegatedTemporalDuration(result)
	}
	return result
}
