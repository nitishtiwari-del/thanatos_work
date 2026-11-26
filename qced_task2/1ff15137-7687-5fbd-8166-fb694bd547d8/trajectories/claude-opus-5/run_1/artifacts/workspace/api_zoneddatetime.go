package temporal

import "math/big"

// NewZonedDateTime is the Temporal.ZonedDateTime constructor.
func NewZonedDateTime(epochNanosecondsParam, timeZoneParam, calendarParam any) *ZonedDateTime {
	epochNanoseconds := toBigInt(epochNanosecondsParam)
	timeZone := requireString(timeZoneParam)
	parsed := parseTimeZoneIdentifier(timeZone)
	if !parsed.hasOffset {
		record, ok := getAvailableNamedTimeZoneIdentifier(parsed.tzName)
		if !ok {
			throwRangeError("unknown time zone %s", parsed.tzName)
		}
		timeZone = record.identifier
	} else {
		timeZone = formatOffsetTimeZoneIdentifier(parsed.offsetMinutes)
	}
	calendarName := "iso8601"
	if calendarParam != nil {
		calendarName = requireString(calendarParam)
	}
	calendar := canonicalizeCalendar(calendarName)

	return createTemporalZonedDateTime(epochNanoseconds, timeZone, calendar)
}

func (z *ZonedDateTime) dateTime() isoDateTime {
	return getISODateTimeFor(z.timeZone, z.epochNanoseconds)
}

func (z *ZonedDateTime) calendarRecord(req fieldRequest) calendarDateRecord {
	return calendarImplForID(z.calendar).isoToDate(z.dateTime().isoDate, req)
}

func (z *ZonedDateTime) CalendarId() string { return z.calendar }

func (z *ZonedDateTime) TimeZoneId() string { return z.timeZone }

func (z *ZonedDateTime) Year() float64 {
	return float64(z.calendarRecord(fieldRequest{}).year)
}

func (z *ZonedDateTime) Month() float64 {
	return float64(z.calendarRecord(fieldRequest{}).month)
}

func (z *ZonedDateTime) MonthCode() string {
	return z.calendarRecord(fieldRequest{monthCode: true}).monthCode
}

func (z *ZonedDateTime) Day() float64 {
	return float64(z.calendarRecord(fieldRequest{}).day)
}

func (z *ZonedDateTime) Hour() float64 { return float64(z.dateTime().time.hour) }

func (z *ZonedDateTime) Minute() float64 { return float64(z.dateTime().time.minute) }

func (z *ZonedDateTime) Second() float64 { return float64(z.dateTime().time.second) }

func (z *ZonedDateTime) Millisecond() float64 { return float64(z.dateTime().time.millisecond) }

func (z *ZonedDateTime) Microsecond() float64 { return float64(z.dateTime().time.microsecond) }

func (z *ZonedDateTime) Nanosecond() float64 { return float64(z.dateTime().time.nanosecond) }

func (z *ZonedDateTime) Era() *string {
	record := z.calendarRecord(fieldRequest{})
	if !record.era.ok {
		return nil
	}
	value := record.era.v
	return &value
}

func (z *ZonedDateTime) EraYear() *float64 {
	record := z.calendarRecord(fieldRequest{})
	if !record.eraYear.ok {
		return nil
	}
	value := record.eraYear.v
	return &value
}

func (z *ZonedDateTime) EpochMilliseconds() float64 {
	return epochNsToMs(z.epochNanoseconds, "floor")
}

func (z *ZonedDateTime) EpochNanoseconds() *big.Int {
	return new(big.Int).Set(z.epochNanoseconds)
}

func (z *ZonedDateTime) DayOfWeek() float64 {
	return float64(z.calendarRecord(fieldRequest{dayOfWeek: true}).dayOfWeek)
}

func (z *ZonedDateTime) DayOfYear() float64 {
	return float64(z.calendarRecord(fieldRequest{dayOfYear: true}).dayOfYear)
}

func (z *ZonedDateTime) WeekOfYear() *float64 {
	week := z.calendarRecord(fieldRequest{weekOfYear: true}).weekOfYear
	if week == nil {
		return nil
	}
	value := float64(week.week)
	return &value
}

func (z *ZonedDateTime) YearOfWeek() *float64 {
	week := z.calendarRecord(fieldRequest{weekOfYear: true}).weekOfYear
	if week == nil {
		return nil
	}
	value := float64(week.year)
	return &value
}

func (z *ZonedDateTime) HoursInDay() float64 {
	timeZone := z.timeZone
	today := z.dateTime().isoDate
	tomorrow := addDaysToISODate(today, 1)
	todayNs := getStartOfDay(timeZone, today)
	tomorrowNs := getStartOfDay(timeZone, tomorrow)
	diff := timeDurationFromEpochNsDiff(tomorrowNs, todayNs)
	return totalTimeDuration(diff, "hour")
}

func (z *ZonedDateTime) DaysInWeek() float64 {
	return float64(z.calendarRecord(fieldRequest{}).daysInWeek)
}

func (z *ZonedDateTime) DaysInMonth() float64 {
	return float64(z.calendarRecord(fieldRequest{daysInMonth: true}).daysInMonth)
}

func (z *ZonedDateTime) DaysInYear() float64 {
	return float64(z.calendarRecord(fieldRequest{daysInYear: true}).daysInYear)
}

func (z *ZonedDateTime) MonthsInYear() float64 {
	return float64(z.calendarRecord(fieldRequest{monthsInYear: true}).monthsInYear)
}

func (z *ZonedDateTime) InLeapYear() bool {
	return z.calendarRecord(fieldRequest{inLeapYear: true}).inLeapYear
}

func (z *ZonedDateTime) Offset() string {
	offsetNs := getOffsetNanosecondsFor(z.timeZone, z.epochNanoseconds)
	return formatUTCOffsetNanoseconds(offsetNs)
}

func (z *ZonedDateTime) OffsetNanoseconds() float64 {
	return getOffsetNanosecondsFor(z.timeZone, z.epochNanoseconds)
}

func (z *ZonedDateTime) With(temporalZonedDateTimeLike, options any) *ZonedDateTime {
	if !isObject(temporalZonedDateTimeLike) {
		throwTypeError("invalid zoned-date-time-like")
	}
	rejectTemporalLikeObject(temporalZonedDateTimeLike)

	calendar := z.calendar
	timeZone := z.timeZone
	epochNs := z.epochNanoseconds
	offsetNs := getOffsetNanosecondsFor(timeZone, epochNs)
	dt := z.dateTime()
	fields := isoDateToFields(calendar, dt.isoDate, "date")
	fields.hour = of(float64(dt.time.hour))
	fields.minute = of(float64(dt.time.minute))
	fields.second = of(float64(dt.time.second))
	fields.millisecond = of(float64(dt.time.millisecond))
	fields.microsecond = of(float64(dt.time.microsecond))
	fields.nanosecond = of(float64(dt.time.nanosecond))
	fields.offset = ostr(formatUTCOffsetNanoseconds(offsetNs))

	bag, _ := toProps(temporalZonedDateTimeLike)
	partialZonedDateTime := prepareCalendarFields(calendar, bag,
		[]string{"year", "month", "monthCode", "day"},
		[]string{"hour", "minute", "second", "millisecond", "microsecond", "nanosecond", "offset"},
		nil, true)
	fields = calendarMergeFields(calendar, fields, partialZonedDateTime)

	resolvedOptions := getOptionsObject(options)
	disambiguation := getTemporalDisambiguationOption(resolvedOptions)
	offsetOption := getTemporalOffsetOption(resolvedOptions, "prefer")
	overflow := getTemporalOverflowOption(resolvedOptions)

	newDateTime := interpretTemporalDateTimeFields(calendar, fields, overflow)
	newOffsetNs := parseDateTimeUTCOffset(fields.offset.v)
	epochNanoseconds := interpretISODateTimeOffset(newDateTime.isoDate, newDateTime.time, true,
		"option", newOffsetNs, timeZone, disambiguation, offsetOption, false)

	return createTemporalZonedDateTime(epochNanoseconds, timeZone, calendar)
}

func (z *ZonedDateTime) WithPlainTime(temporalTimeParam any) *ZonedDateTime {
	timeZone := z.timeZone
	calendar := z.calendar
	iso := z.dateTime().isoDate

	if temporalTimeParam == nil {
		epochNs := getStartOfDay(timeZone, iso)
		return createTemporalZonedDateTime(epochNs, timeZone, calendar)
	}
	temporalTime := toTemporalTime(temporalTimeParam, nil)
	dt := combineISODateAndTimeRecord(iso, temporalTime.time)
	epochNs := getEpochNanosecondsFor(timeZone, dt, "compatible")
	return createTemporalZonedDateTime(epochNs, timeZone, calendar)
}

func (z *ZonedDateTime) WithTimeZone(timeZoneParam any) *ZonedDateTime {
	timeZone := toTemporalTimeZoneIdentifier(timeZoneParam)
	return createTemporalZonedDateTime(z.epochNanoseconds, timeZone, z.calendar)
}

func (z *ZonedDateTime) WithCalendar(calendarParam any) *ZonedDateTime {
	calendar := toTemporalCalendarIdentifier(calendarParam)
	return createTemporalZonedDateTime(z.epochNanoseconds, z.timeZone, calendar)
}

func (z *ZonedDateTime) Add(temporalDurationLike, options any) *ZonedDateTime {
	return addDurationToZonedDateTime("add", z, temporalDurationLike, options)
}

func (z *ZonedDateTime) Subtract(temporalDurationLike, options any) *ZonedDateTime {
	return addDurationToZonedDateTime("subtract", z, temporalDurationLike, options)
}

func (z *ZonedDateTime) Until(other, options any) *Duration {
	return differenceTemporalZonedDateTime("until", z, other, options)
}

func (z *ZonedDateTime) Since(other, options any) *Duration {
	return differenceTemporalZonedDateTime("since", z, other, options)
}

func (z *ZonedDateTime) Round(roundToParam any) *ZonedDateTime {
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

	if smallestUnit == "nanosecond" && roundingIncrement == 1 {
		return createTemporalZonedDateTime(z.epochNanoseconds, z.timeZone, z.calendar)
	}

	timeZone := z.timeZone
	thisNs := z.epochNanoseconds
	iso := z.dateTime()
	var epochNanoseconds *big.Int

	if smallestUnit == "day" {
		dateStart := iso.isoDate
		dateEnd := addDaysToISODate(dateStart, 1)

		startNs := getStartOfDay(timeZone, dateStart)
		assert(thisNs.Cmp(startNs) >= 0,
			"cannot produce an instant during a day that occurs before start-of-day instant")

		endNs := getStartOfDay(timeZone, dateEnd)
		assert(thisNs.Cmp(endNs) < 0,
			"cannot produce an instant during a day that occurs on or after end-of-day instant")

		dayLengthNs := new(big.Int).Sub(endNs, startNs)
		dayProgressNs := timeDurationFromEpochNsDiff(thisNs, startNs)
		roundedDayNs := dayProgressNs.round(dayLengthNs, roundingMode)
		epochNanoseconds = roundedDayNs.addToEpochNs(startNs)
	} else {
		roundedDateTime := roundISODateTime(iso, roundingIncrement, smallestUnit, roundingMode)
		offsetNs := getOffsetNanosecondsFor(timeZone, thisNs)
		epochNanoseconds = interpretISODateTimeOffset(roundedDateTime.isoDate, roundedDateTime.time, true,
			"option", offsetNs, timeZone, "compatible", "prefer", false)
	}

	return createTemporalZonedDateTime(epochNanoseconds, timeZone, z.calendar)
}

func (z *ZonedDateTime) Equals(otherParam any) bool {
	other := toTemporalZonedDateTime(otherParam, nil)
	if z.epochNanoseconds.Cmp(other.epochNanoseconds) != 0 {
		return false
	}
	if !timeZoneEquals(z.timeZone, other.timeZone) {
		return false
	}
	return calendarEquals(z.calendar, other.calendar)
}

func (z *ZonedDateTime) ToString(options any) string {
	resolvedOptions := getOptionsObject(options)
	showCalendar := getTemporalShowCalendarNameOption(resolvedOptions)
	digits := getTemporalFractionalSecondDigitsOption(resolvedOptions)
	showOffset := getTemporalShowOffsetOption(resolvedOptions)
	roundingMode := getRoundingModeOption(resolvedOptions, "trunc")
	smallestUnit := getTemporalUnitValuedOption(resolvedOptions, "smallestUnit", false)
	showTimeZone := getTemporalShowTimeZoneNameOption(resolvedOptions)
	validateTemporalUnitValue(smallestUnit, "time")
	if smallestUnit == "hour" {
		throwRangeError(`smallestUnit must be a time unit other than "hour"`)
	}
	precision := toSecondsStringPrecisionRecord(smallestUnit, digits)
	return temporalZonedDateTimeToString(z, precision.precision, showCalendar, showTimeZone, showOffset,
		zonedToStringRounding{unit: precision.unit, increment: precision.increment, roundingMode: roundingMode, present: true})
}

func (z *ZonedDateTime) ToLocaleString(locales, options any) string {
	resolvedOptions := getOptionsObject(options)

	optionsCopy := props{}
	for key, value := range resolvedOptions {
		if key == "timeZone" {
			continue
		}
		optionsCopy[key] = value
	}

	if value, ok := resolvedOptions["timeZone"]; ok && value != nil {
		throwTypeError("ZonedDateTime toLocaleString does not accept a timeZone option")
	}

	hasAny := false
	for _, key := range []string{"year", "month", "day", "era", "weekday", "dateStyle", "hour",
		"minute", "second", "fractionalSecondDigits", "timeStyle", "dayPeriod", "timeZoneName"} {
		if value, ok := optionsCopy[key]; ok && value != nil {
			hasAny = true
			break
		}
	}
	if !hasAny {
		optionsCopy["timeZoneName"] = "short"
	}

	optionsCopy["timeZone"] = z.timeZone

	formatter := newDateTimeFormatFromProps(locales, optionsCopy)

	localeCalendarIdentifier := formatter.ResolvedOptions().Calendar
	calendarIdentifier := z.calendar
	if calendarIdentifier != "iso8601" && localeCalendarIdentifier != "iso8601" &&
		!calendarEquals(localeCalendarIdentifier, calendarIdentifier) {
		throwRangeError("cannot format ZonedDateTime with calendar %s in locale with calendar %s",
			calendarIdentifier, localeCalendarIdentifier)
	}

	return formatter.Format(createTemporalInstant(z.epochNanoseconds))
}

func (z *ZonedDateTime) ToJSON() string {
	return temporalZonedDateTimeToString(z, -1, "auto", "auto", "auto", zonedToStringRounding{})
}

func (z *ZonedDateTime) StartOfDay() *ZonedDateTime {
	timeZone := z.timeZone
	d := z.dateTime().isoDate
	epochNanoseconds := getStartOfDay(timeZone, d)
	return createTemporalZonedDateTime(epochNanoseconds, timeZone, z.calendar)
}

func (z *ZonedDateTime) GetTimeZoneTransition(directionParam any) *ZonedDateTime {
	timeZone := z.timeZone

	if directionParam == nil {
		throwTypeError("options parameter is required")
	}
	direction := getDirectionOption(optionsOrShorthand(directionParam, "direction"))

	if isOffsetTimeZoneIdentifier(timeZone) || timeZone == "UTC" {
		return nil
	}

	var epochNanoseconds *big.Int
	if direction == "next" {
		epochNanoseconds = getNamedTimeZoneNextTransition(timeZone, z.epochNanoseconds)
	} else {
		epochNanoseconds = getNamedTimeZonePreviousTransition(timeZone, z.epochNanoseconds)
	}
	if epochNanoseconds == nil {
		return nil
	}
	return createTemporalZonedDateTime(epochNanoseconds, timeZone, z.calendar)
}

func (z *ZonedDateTime) ToInstant() *Instant {
	return createTemporalInstant(z.epochNanoseconds)
}

func (z *ZonedDateTime) ToPlainDate() *PlainDate {
	return createTemporalDate(z.dateTime().isoDate, z.calendar)
}

func (z *ZonedDateTime) ToPlainTime() *PlainTime {
	return createTemporalTime(z.dateTime().time)
}

func (z *ZonedDateTime) ToPlainDateTime() *PlainDateTime {
	return createTemporalDateTime(z.dateTime(), z.calendar)
}

// ZonedDateTimeFrom is Temporal.ZonedDateTime.from.
func ZonedDateTimeFrom(item, optionsParam any) *ZonedDateTime {
	return toTemporalZonedDateTime(item, optionsParam)
}

// ZonedDateTimeCompare is Temporal.ZonedDateTime.compare.
func ZonedDateTimeCompare(oneParam, twoParam any) float64 {
	one := toTemporalZonedDateTime(oneParam, nil)
	two := toTemporalZonedDateTime(twoParam, nil)
	return float64(one.epochNanoseconds.Cmp(two.epochNanoseconds))
}

func addDurationToZonedDateTime(operation string, zonedDateTime *ZonedDateTime, durationLike, options any) *ZonedDateTime {
	duration := toTemporalDuration(durationLike)
	if operation == "subtract" {
		duration = createNegatedTemporalDuration(duration)
	}

	resolvedOptions := getOptionsObject(options)
	overflow := getTemporalOverflowOption(resolvedOptions)
	timeZone := zonedDateTime.timeZone
	calendar := zonedDateTime.calendar
	internal := toInternalDurationRecord(duration)
	epochNanoseconds := addZonedDateTime(zonedDateTime.epochNanoseconds, timeZone, calendar, internal, overflow)
	return createTemporalZonedDateTime(epochNanoseconds, timeZone, calendar)
}

func differenceTemporalZonedDateTime(operation string, zonedDateTime *ZonedDateTime, otherParam, options any) *Duration {
	other := toTemporalZonedDateTime(otherParam, nil)
	calendar := zonedDateTime.calendar
	otherCalendar := other.calendar
	if !calendarEquals(calendar, otherCalendar) {
		throwRangeError("cannot compute difference between dates of %s and %s calendars", calendar, otherCalendar)
	}

	resolvedOptions := getOptionsObject(options)
	settings := getDifferenceSettings(operation, resolvedOptions, "datetime", nil, "nanosecond", "hour")

	ns1 := zonedDateTime.epochNanoseconds
	ns2 := other.epochNanoseconds

	var result *Duration
	if temporalUnitCategory(settings.largestUnit) != "date" {
		duration := differenceInstant(ns1, ns2, settings.roundingIncrement, settings.smallestUnit, settings.roundingMode)
		result = temporalDurationFromInternal(duration, settings.largestUnit)
	} else {
		timeZone := zonedDateTime.timeZone
		if !timeZoneEquals(timeZone, other.timeZone) {
			throwRangeError("When calculating difference between time zones, largestUnit must be 'hours' " +
				"or smaller because day lengths can vary between time zones due to DST or time zone offset changes.")
		}

		if ns1.Cmp(ns2) == 0 {
			return &Duration{}
		}

		duration := differenceZonedDateTimeWithRounding(ns1, ns2, timeZone, calendar,
			settings.largestUnit, settings.roundingIncrement, settings.smallestUnit, settings.roundingMode)
		result = temporalDurationFromInternal(duration, "hour")
	}

	if operation == "since" {
		result = createNegatedTemporalDuration(result)
	}
	return result
}
