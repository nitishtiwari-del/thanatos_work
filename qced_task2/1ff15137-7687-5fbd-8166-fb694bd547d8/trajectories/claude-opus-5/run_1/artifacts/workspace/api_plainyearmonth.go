package temporal

// NewPlainYearMonth is the Temporal.PlainYearMonth constructor.
func NewPlainYearMonth(isoYear, isoMonth, calendarParam, referenceISODay any) *PlainYearMonth {
	year := toIntClamped(toIntegerWithTruncation(isoYear))
	month := toIntClamped(toIntegerWithTruncation(isoMonth))
	calendarName := "iso8601"
	if calendarParam != nil {
		calendarName = requireString(calendarParam)
	}
	calendar := canonicalizeCalendar(calendarName)
	day := 1
	if referenceISODay != nil {
		day = toIntClamped(toIntegerWithTruncation(referenceISODay))
	}

	rejectISODate(year, month, day)
	return createTemporalYearMonth(isoDate{year: year, month: month, day: day}, calendar)
}

func (ym *PlainYearMonth) calendarRecord(req fieldRequest) calendarDateRecord {
	return calendarImplForID(ym.calendar).isoToDate(ym.isoDate, req)
}

func (ym *PlainYearMonth) Year() float64 {
	return float64(ym.calendarRecord(fieldRequest{}).year)
}

func (ym *PlainYearMonth) Month() float64 {
	return float64(ym.calendarRecord(fieldRequest{}).month)
}

func (ym *PlainYearMonth) MonthCode() string {
	return ym.calendarRecord(fieldRequest{monthCode: true}).monthCode
}

func (ym *PlainYearMonth) CalendarId() string { return ym.calendar }

func (ym *PlainYearMonth) Era() *string {
	record := ym.calendarRecord(fieldRequest{})
	if !record.era.ok {
		return nil
	}
	value := record.era.v
	return &value
}

func (ym *PlainYearMonth) EraYear() *float64 {
	record := ym.calendarRecord(fieldRequest{})
	if !record.eraYear.ok {
		return nil
	}
	value := record.eraYear.v
	return &value
}

func (ym *PlainYearMonth) DaysInMonth() float64 {
	return float64(ym.calendarRecord(fieldRequest{daysInMonth: true}).daysInMonth)
}

func (ym *PlainYearMonth) DaysInYear() float64 {
	return float64(ym.calendarRecord(fieldRequest{daysInYear: true}).daysInYear)
}

func (ym *PlainYearMonth) MonthsInYear() float64 {
	return float64(ym.calendarRecord(fieldRequest{monthsInYear: true}).monthsInYear)
}

func (ym *PlainYearMonth) InLeapYear() bool {
	return ym.calendarRecord(fieldRequest{inLeapYear: true}).inLeapYear
}

func (ym *PlainYearMonth) With(temporalYearMonthLike, options any) *PlainYearMonth {
	if !isObject(temporalYearMonthLike) {
		throwTypeError("invalid argument")
	}
	rejectTemporalLikeObject(temporalYearMonthLike)

	calendar := ym.calendar
	fields := isoDateToFields(calendar, ym.isoDate, "year-month")
	bag, _ := toProps(temporalYearMonthLike)
	partialYearMonth := prepareCalendarFields(calendar, bag, []string{"year", "month", "monthCode"}, nil, nil, true)
	fields = calendarMergeFields(calendar, fields, partialYearMonth)

	overflow := getTemporalOverflowOption(getOptionsObject(options))
	result := calendarYearMonthFromFields(calendar, fields, overflow)
	return createTemporalYearMonth(result, calendar)
}

func (ym *PlainYearMonth) Add(temporalDurationLike, options any) *PlainYearMonth {
	return addDurationToYearMonth("add", ym, temporalDurationLike, options)
}

func (ym *PlainYearMonth) Subtract(temporalDurationLike, options any) *PlainYearMonth {
	return addDurationToYearMonth("subtract", ym, temporalDurationLike, options)
}

func (ym *PlainYearMonth) Until(other, options any) *Duration {
	return differenceTemporalPlainYearMonth("until", ym, other, options)
}

func (ym *PlainYearMonth) Since(other, options any) *Duration {
	return differenceTemporalPlainYearMonth("since", ym, other, options)
}

func (ym *PlainYearMonth) Equals(otherParam any) bool {
	other := toTemporalYearMonth(otherParam, nil)
	if compareISODate(ym.isoDate, other.isoDate) != 0 {
		return false
	}
	return calendarEquals(ym.calendar, other.calendar)
}

func (ym *PlainYearMonth) ToString(options any) string {
	resolvedOptions := getOptionsObject(options)
	showCalendar := getTemporalShowCalendarNameOption(resolvedOptions)
	return temporalYearMonthToString(ym, showCalendar)
}

func (ym *PlainYearMonth) ToJSON() string {
	return temporalYearMonthToString(ym, "auto")
}

func (ym *PlainYearMonth) ToLocaleString(locales, options any) string {
	return createDateTimeFormat(locales, options, "date").Format(ym)
}

func (ym *PlainYearMonth) ToPlainDate(item any) *PlainDate {
	if !isObject(item) {
		throwTypeError("argument should be an object")
	}
	calendar := ym.calendar

	fields := isoDateToFields(calendar, ym.isoDate, "year-month")
	bag, _ := toProps(item)
	inputFields := prepareCalendarFields(calendar, bag, []string{"day"}, nil, nil, false)
	mergedFields := calendarMergeFields(calendar, fields, inputFields)
	result := calendarDateFromFields(calendar, mergedFields, "constrain")
	return createTemporalDate(result, calendar)
}

// PlainYearMonthFrom is Temporal.PlainYearMonth.from.
func PlainYearMonthFrom(item, options any) *PlainYearMonth {
	return toTemporalYearMonth(item, options)
}

// PlainYearMonthCompare is Temporal.PlainYearMonth.compare.
func PlainYearMonthCompare(oneParam, twoParam any) float64 {
	one := toTemporalYearMonth(oneParam, nil)
	two := toTemporalYearMonth(twoParam, nil)
	return float64(compareISODate(one.isoDate, two.isoDate))
}

func addDurationToYearMonth(operation string, yearMonth *PlainYearMonth, durationLike, options any) *PlainYearMonth {
	duration := toTemporalDuration(durationLike)
	if operation == "subtract" {
		duration = createNegatedTemporalDuration(duration)
	}
	resolvedOptions := getOptionsObject(options)
	overflow := getTemporalOverflowOption(resolvedOptions)
	sign := durationSign(duration)

	calendar := yearMonth.calendar
	fields := isoDateToFields(calendar, yearMonth.isoDate, "year-month")
	fields.day = of(1)
	startDate := calendarDateFromFields(calendar, fields, "constrain")
	if sign < 0 {
		nextMonth := calendarDateAdd(calendar, startDate, dateDuration{months: 1}, "constrain")
		startDate = addDaysToISODate(nextMonth, -1)
	}
	durationToAdd := toDateDurationRecordWithoutTime(duration)
	rejectDateRange(startDate)
	addedDate := calendarDateAdd(calendar, startDate, durationToAdd, overflow)
	addedDateFields := isoDateToFields(calendar, addedDate, "year-month")

	result := calendarYearMonthFromFields(calendar, addedDateFields, overflow)
	return createTemporalYearMonth(result, calendar)
}

func differenceTemporalPlainYearMonth(operation string, yearMonth *PlainYearMonth, otherParam, options any) *Duration {
	other := toTemporalYearMonth(otherParam, nil)
	calendar := yearMonth.calendar
	otherCalendar := other.calendar
	if !calendarEquals(calendar, otherCalendar) {
		throwRangeError("cannot compute difference between months of %s and %s calendars", calendar, otherCalendar)
	}

	resolvedOptions := getOptionsObject(options)
	settings := getDifferenceSettings(operation, resolvedOptions, "date", []string{"week", "day"}, "month", "year")

	if compareISODate(yearMonth.isoDate, other.isoDate) == 0 {
		return &Duration{}
	}

	thisFields := isoDateToFields(calendar, yearMonth.isoDate, "year-month")
	thisFields.day = of(1)
	thisDate := calendarDateFromFields(calendar, thisFields, "constrain")
	otherFields := isoDateToFields(calendar, other.isoDate, "year-month")
	otherFields.day = of(1)
	otherDate := calendarDateFromFields(calendar, otherFields, "constrain")

	dateDifference := calendarDateUntil(calendar, thisDate, otherDate, settings.largestUnit)
	duration := internalDuration{date: adjustDateDurationRecordWeeks(dateDifference, 0, 0), time: zeroTimeDuration()}
	if settings.smallestUnit != "month" || settings.roundingIncrement != 1 {
		dt := combineISODateAndTimeRecord(thisDate, midnightTimeRecord())
		dtOther := combineISODateAndTimeRecord(otherDate, midnightTimeRecord())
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
