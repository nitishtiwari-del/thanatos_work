package temporal

// NewPlainMonthDay is the Temporal.PlainMonthDay constructor.
func NewPlainMonthDay(isoMonth, isoDay, calendarParam, referenceISOYear any) *PlainMonthDay {
	month := toIntClamped(toIntegerWithTruncation(isoMonth))
	day := toIntClamped(toIntegerWithTruncation(isoDay))
	calendarName := "iso8601"
	if calendarParam != nil {
		calendarName = requireString(calendarParam)
	}
	calendar := canonicalizeCalendar(calendarName)
	year := 1972
	if referenceISOYear != nil {
		year = toIntClamped(toIntegerWithTruncation(referenceISOYear))
	}

	rejectISODate(year, month, day)
	return createTemporalMonthDay(isoDate{year: year, month: month, day: day}, calendar)
}

func (md *PlainMonthDay) calendarRecord(req fieldRequest) calendarDateRecord {
	return calendarImplForID(md.calendar).isoToDate(md.isoDate, req)
}

func (md *PlainMonthDay) MonthCode() string {
	return md.calendarRecord(fieldRequest{monthCode: true}).monthCode
}

func (md *PlainMonthDay) Day() float64 {
	return float64(md.calendarRecord(fieldRequest{}).day)
}

func (md *PlainMonthDay) CalendarId() string { return md.calendar }

func (md *PlainMonthDay) With(temporalMonthDayLike, options any) *PlainMonthDay {
	if !isObject(temporalMonthDayLike) {
		throwTypeError("invalid argument")
	}
	rejectTemporalLikeObject(temporalMonthDayLike)

	calendar := md.calendar
	fields := isoDateToFields(calendar, md.isoDate, "month-day")
	bag, _ := toProps(temporalMonthDayLike)
	partialMonthDay := prepareCalendarFields(calendar, bag, []string{"year", "month", "monthCode", "day"}, nil, nil, true)
	fields = calendarMergeFields(calendar, fields, partialMonthDay)

	overflow := getTemporalOverflowOption(getOptionsObject(options))
	result := calendarMonthDayFromFields(calendar, fields, overflow)
	return createTemporalMonthDay(result, calendar)
}

func (md *PlainMonthDay) Equals(otherParam any) bool {
	other := toTemporalMonthDay(otherParam, nil)
	if compareISODate(md.isoDate, other.isoDate) != 0 {
		return false
	}
	return calendarEquals(md.calendar, other.calendar)
}

func (md *PlainMonthDay) ToString(options any) string {
	resolvedOptions := getOptionsObject(options)
	showCalendar := getTemporalShowCalendarNameOption(resolvedOptions)
	return temporalMonthDayToString(md, showCalendar)
}

func (md *PlainMonthDay) ToJSON() string {
	return temporalMonthDayToString(md, "auto")
}

func (md *PlainMonthDay) ToLocaleString(locales, options any) string {
	return createDateTimeFormat(locales, options, "date").Format(md)
}

func (md *PlainMonthDay) ToPlainDate(item any) *PlainDate {
	if !isObject(item) {
		throwTypeError("argument should be an object")
	}
	calendar := md.calendar

	fields := isoDateToFields(calendar, md.isoDate, "month-day")
	bag, _ := toProps(item)
	inputFields := prepareCalendarFields(calendar, bag, []string{"year"}, nil, nil, false)
	mergedFields := calendarMergeFields(calendar, fields, inputFields)
	result := calendarDateFromFields(calendar, mergedFields, "constrain")
	return createTemporalDate(result, calendar)
}

// PlainMonthDayFrom is Temporal.PlainMonthDay.from.
func PlainMonthDayFrom(item, options any) *PlainMonthDay {
	return toTemporalMonthDay(item, options)
}
