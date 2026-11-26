package temporal

// NewPlainDateTime is the Temporal.PlainDateTime constructor.
func NewPlainDateTime(isoYear, isoMonth, isoDay, hourParam, minuteParam, secondParam,
	millisecondParam, microsecondParam, nanosecondParam, calendarParam any) *PlainDateTime {
	year := toIntClamped(toIntegerWithTruncation(isoYear))
	month := toIntClamped(toIntegerWithTruncation(isoMonth))
	day := toIntClamped(toIntegerWithTruncation(isoDay))
	hour := toIntClamped(toIntegerWithTruncationOrZero(hourParam))
	minute := toIntClamped(toIntegerWithTruncationOrZero(minuteParam))
	second := toIntClamped(toIntegerWithTruncationOrZero(secondParam))
	millisecond := toIntClamped(toIntegerWithTruncationOrZero(millisecondParam))
	microsecond := toIntClamped(toIntegerWithTruncationOrZero(microsecondParam))
	nanosecond := toIntClamped(toIntegerWithTruncationOrZero(nanosecondParam))
	calendar := "iso8601"
	if calendarParam != nil {
		calendar = canonicalizeCalendar(requireString(calendarParam))
	}

	rejectDateTime(year, month, day, hour, minute, second, millisecond, microsecond, nanosecond)

	return createTemporalDateTime(isoDateTime{
		isoDate: isoDate{year: year, month: month, day: day},
		time: timeRecord{hour: hour, minute: minute, second: second,
			millisecond: millisecond, microsecond: microsecond, nanosecond: nanosecond},
	}, calendar)
}

// toIntegerWithTruncationOrZero applies the default of 0 for an absent
// argument, as the constructors' default parameter values do.
func toIntegerWithTruncationOrZero(v any) float64 {
	if v == nil {
		return 0
	}
	return toIntegerWithTruncation(v)
}

func (dt *PlainDateTime) calendarRecord(req fieldRequest) calendarDateRecord {
	return calendarImplForID(dt.calendar).isoToDate(dt.isoDateTime.isoDate, req)
}

func (dt *PlainDateTime) CalendarId() string { return dt.calendar }

func (dt *PlainDateTime) Year() float64 {
	return float64(dt.calendarRecord(fieldRequest{}).year)
}

func (dt *PlainDateTime) Month() float64 {
	return float64(dt.calendarRecord(fieldRequest{}).month)
}

func (dt *PlainDateTime) MonthCode() string {
	return dt.calendarRecord(fieldRequest{monthCode: true}).monthCode
}

func (dt *PlainDateTime) Day() float64 {
	return float64(dt.calendarRecord(fieldRequest{}).day)
}

func (dt *PlainDateTime) Hour() float64 { return float64(dt.isoDateTime.time.hour) }

func (dt *PlainDateTime) Minute() float64 { return float64(dt.isoDateTime.time.minute) }

func (dt *PlainDateTime) Second() float64 { return float64(dt.isoDateTime.time.second) }

func (dt *PlainDateTime) Millisecond() float64 { return float64(dt.isoDateTime.time.millisecond) }

func (dt *PlainDateTime) Microsecond() float64 { return float64(dt.isoDateTime.time.microsecond) }

func (dt *PlainDateTime) Nanosecond() float64 { return float64(dt.isoDateTime.time.nanosecond) }

func (dt *PlainDateTime) Era() *string {
	record := dt.calendarRecord(fieldRequest{})
	if !record.era.ok {
		return nil
	}
	value := record.era.v
	return &value
}

func (dt *PlainDateTime) EraYear() *float64 {
	record := dt.calendarRecord(fieldRequest{})
	if !record.eraYear.ok {
		return nil
	}
	value := record.eraYear.v
	return &value
}

func (dt *PlainDateTime) DayOfWeek() float64 {
	return float64(dt.calendarRecord(fieldRequest{dayOfWeek: true}).dayOfWeek)
}

func (dt *PlainDateTime) DayOfYear() float64 {
	return float64(dt.calendarRecord(fieldRequest{dayOfYear: true}).dayOfYear)
}

func (dt *PlainDateTime) WeekOfYear() *float64 {
	week := dt.calendarRecord(fieldRequest{weekOfYear: true}).weekOfYear
	if week == nil {
		return nil
	}
	value := float64(week.week)
	return &value
}

func (dt *PlainDateTime) YearOfWeek() *float64 {
	week := dt.calendarRecord(fieldRequest{weekOfYear: true}).weekOfYear
	if week == nil {
		return nil
	}
	value := float64(week.year)
	return &value
}

func (dt *PlainDateTime) DaysInWeek() float64 {
	return float64(dt.calendarRecord(fieldRequest{}).daysInWeek)
}

func (dt *PlainDateTime) DaysInYear() float64 {
	return float64(dt.calendarRecord(fieldRequest{daysInYear: true}).daysInYear)
}

func (dt *PlainDateTime) DaysInMonth() float64 {
	return float64(dt.calendarRecord(fieldRequest{daysInMonth: true}).daysInMonth)
}

func (dt *PlainDateTime) MonthsInYear() float64 {
	return float64(dt.calendarRecord(fieldRequest{monthsInYear: true}).monthsInYear)
}

func (dt *PlainDateTime) InLeapYear() bool {
	return dt.calendarRecord(fieldRequest{inLeapYear: true}).inLeapYear
}

func (dt *PlainDateTime) With(temporalDateTimeLike, options any) *PlainDateTime {
	if !isObject(temporalDateTimeLike) {
		throwTypeError("invalid argument")
	}
	rejectTemporalLikeObject(temporalDateTimeLike)

	calendar := dt.calendar
	fields := isoDateToFields(calendar, dt.isoDateTime.isoDate, "date")
	t := dt.isoDateTime.time
	fields.hour = of(float64(t.hour))
	fields.minute = of(float64(t.minute))
	fields.second = of(float64(t.second))
	fields.millisecond = of(float64(t.millisecond))
	fields.microsecond = of(float64(t.microsecond))
	fields.nanosecond = of(float64(t.nanosecond))

	bag, _ := toProps(temporalDateTimeLike)
	partialDateTime := prepareCalendarFields(calendar, bag,
		[]string{"year", "month", "monthCode", "day"},
		[]string{"hour", "minute", "second", "millisecond", "microsecond", "nanosecond"},
		nil, true)
	fields = calendarMergeFields(calendar, fields, partialDateTime)

	overflow := getTemporalOverflowOption(getOptionsObject(options))
	newDateTime := interpretTemporalDateTimeFields(calendar, fields, overflow)
	return createTemporalDateTime(newDateTime, calendar)
}

func (dt *PlainDateTime) WithPlainTime(temporalTime any) *PlainDateTime {
	t := toTimeRecordOrMidnight(temporalTime)
	return createTemporalDateTime(combineISODateAndTimeRecord(dt.isoDateTime.isoDate, t), dt.calendar)
}

func (dt *PlainDateTime) WithCalendar(calendarParam any) *PlainDateTime {
	calendar := toTemporalCalendarIdentifier(calendarParam)
	return createTemporalDateTime(dt.isoDateTime, calendar)
}

func (dt *PlainDateTime) Add(temporalDurationLike, options any) *PlainDateTime {
	return addDurationToDateTime("add", dt, temporalDurationLike, options)
}

func (dt *PlainDateTime) Subtract(temporalDurationLike, options any) *PlainDateTime {
	return addDurationToDateTime("subtract", dt, temporalDurationLike, options)
}

func (dt *PlainDateTime) Until(other, options any) *Duration {
	return differenceTemporalPlainDateTime("until", dt, other, options)
}

func (dt *PlainDateTime) Since(other, options any) *Duration {
	return differenceTemporalPlainDateTime("since", dt, other, options)
}

func (dt *PlainDateTime) Round(roundToParam any) *PlainDateTime {
	if roundToParam == nil {
		throwTypeError("options parameter is required")
	}
	roundTo := optionsOrShorthand(roundToParam, "smallestUnit")
	roundingIncrement := getRoundingIncrementOption(roundTo)
	roundingMode := getRoundingModeOption(roundTo, "halfExpand")
	smallestUnit := getTemporalUnitValuedOption(roundTo, "smallestUnit", true)
	validateTemporalUnitValue(smallestUnit, "time", "day")
	maximumIncrements := map[string]float64{
		"day": 1, "hour": 24, "minute": 60, "second": 60,
		"millisecond": 1000, "microsecond": 1000, "nanosecond": 1000,
	}
	maximum := maximumIncrements[smallestUnit]
	inclusive := maximum == 1
	validateTemporalRoundingIncrement(roundingIncrement, maximum, inclusive)

	if roundingIncrement == 1 && smallestUnit == "nanosecond" {
		return createTemporalDateTime(dt.isoDateTime, dt.calendar)
	}
	result := roundISODateTime(dt.isoDateTime, roundingIncrement, smallestUnit, roundingMode)
	return createTemporalDateTime(result, dt.calendar)
}

func (dt *PlainDateTime) Equals(otherParam any) bool {
	other := toTemporalDateTime(otherParam, nil)
	if compareISODateTime(dt.isoDateTime, other.isoDateTime) != 0 {
		return false
	}
	return calendarEquals(dt.calendar, other.calendar)
}

func (dt *PlainDateTime) ToString(options any) string {
	resolvedOptions := getOptionsObject(options)
	showCalendar := getTemporalShowCalendarNameOption(resolvedOptions)
	digits := getTemporalFractionalSecondDigitsOption(resolvedOptions)
	roundingMode := getRoundingModeOption(resolvedOptions, "trunc")
	smallestUnit := getTemporalUnitValuedOption(resolvedOptions, "smallestUnit", false)
	validateTemporalUnitValue(smallestUnit, "time")
	if smallestUnit == "hour" {
		throwRangeError(`smallestUnit must be a time unit other than "hour"`)
	}
	precision := toSecondsStringPrecisionRecord(smallestUnit, digits)
	result := roundISODateTime(dt.isoDateTime, precision.increment, precision.unit, roundingMode)
	rejectDateTimeRange(result)
	return isoDateTimeToString(result, dt.calendar, precision.precision, showCalendar)
}

func (dt *PlainDateTime) ToJSON() string {
	return isoDateTimeToString(dt.isoDateTime, dt.calendar, -1, "auto")
}

func (dt *PlainDateTime) ToLocaleString(locales, options any) string {
	return NewDateTimeFormat(locales, options).Format(dt)
}

func (dt *PlainDateTime) ToZonedDateTime(temporalTimeZoneLike, options any) *ZonedDateTime {
	timeZone := toTemporalTimeZoneIdentifier(temporalTimeZoneLike)
	resolvedOptions := getOptionsObject(options)
	disambiguation := getTemporalDisambiguationOption(resolvedOptions)
	epochNs := getEpochNanosecondsFor(timeZone, dt.isoDateTime, disambiguation)
	return createTemporalZonedDateTime(epochNs, timeZone, dt.calendar)
}

func (dt *PlainDateTime) ToPlainDate() *PlainDate {
	return createTemporalDate(dt.isoDateTime.isoDate, dt.calendar)
}

func (dt *PlainDateTime) ToPlainTime() *PlainTime {
	return createTemporalTime(dt.isoDateTime.time)
}

// PlainDateTimeFrom is Temporal.PlainDateTime.from.
func PlainDateTimeFrom(item, options any) *PlainDateTime {
	return toTemporalDateTime(item, options)
}

// PlainDateTimeCompare is Temporal.PlainDateTime.compare.
func PlainDateTimeCompare(oneParam, twoParam any) float64 {
	one := toTemporalDateTime(oneParam, nil)
	two := toTemporalDateTime(twoParam, nil)
	return float64(compareISODateTime(one.isoDateTime, two.isoDateTime))
}

func addDurationToDateTime(operation string, dateTime *PlainDateTime, durationLike, options any) *PlainDateTime {
	duration := toTemporalDuration(durationLike)
	if operation == "subtract" {
		duration = createNegatedTemporalDuration(duration)
	}
	resolvedOptions := getOptionsObject(options)
	overflow := getTemporalOverflowOption(resolvedOptions)

	calendar := dateTime.calendar
	internal := toInternalDurationRecordWith24HourDays(duration)

	timeResult := addTime(dateTime.isoDateTime.time, internal.time)
	dateDur := adjustDateDurationRecord(internal.date, float64(timeResult.deltaDays))

	rejectDuration(dateDur.years, dateDur.months, dateDur.weeks, dateDur.days, 0, 0, 0, 0, 0, 0)
	addedDate := calendarDateAdd(calendar, dateTime.isoDateTime.isoDate, dateDur, overflow)

	result := combineISODateAndTimeRecord(addedDate, timeResult)
	return createTemporalDateTime(result, calendar)
}

func differenceTemporalPlainDateTime(operation string, plainDateTime *PlainDateTime, otherParam, options any) *Duration {
	other := toTemporalDateTime(otherParam, nil)
	calendar := plainDateTime.calendar
	otherCalendar := other.calendar
	if !calendarEquals(calendar, otherCalendar) {
		throwRangeError("cannot compute difference between dates of %s and %s calendars", calendar, otherCalendar)
	}

	resolvedOptions := getOptionsObject(options)
	settings := getDifferenceSettings(operation, resolvedOptions, "datetime", nil, "nanosecond", "day")

	if compareISODateTime(plainDateTime.isoDateTime, other.isoDateTime) == 0 {
		return &Duration{}
	}

	duration := differencePlainDateTimeWithRounding(plainDateTime.isoDateTime, other.isoDateTime, calendar,
		settings.largestUnit, settings.roundingIncrement, settings.smallestUnit, settings.roundingMode)

	result := temporalDurationFromInternal(duration, settings.largestUnit)
	if operation == "since" {
		result = createNegatedTemporalDuration(result)
	}
	return result
}
