package temporal

import (
	"math"
	"math/big"
)

// NewDuration is the Temporal.Duration constructor.
func NewDuration(yearsParam, monthsParam, weeksParam, daysParam, hoursParam, minutesParam,
	secondsParam, millisecondsParam, microsecondsParam, nanosecondsParam any) *Duration {
	toValue := func(v any) float64 {
		if v == nil {
			return 0
		}
		return toIntegerIfIntegral(v)
	}
	return newDurationRecord(
		toValue(yearsParam), toValue(monthsParam), toValue(weeksParam), toValue(daysParam),
		toValue(hoursParam), toValue(minutesParam), toValue(secondsParam),
		toValue(millisecondsParam), toValue(microsecondsParam), toValue(nanosecondsParam))
}

func (d *Duration) Years() float64 { return d.years }

func (d *Duration) Months() float64 { return d.months }

func (d *Duration) Weeks() float64 { return d.weeks }

func (d *Duration) Days() float64 { return d.days }

func (d *Duration) Hours() float64 { return d.hours }

func (d *Duration) Minutes() float64 { return d.minutes }

func (d *Duration) Seconds() float64 { return d.seconds }

func (d *Duration) Milliseconds() float64 { return d.milliseconds }

func (d *Duration) Microseconds() float64 { return d.microseconds }

func (d *Duration) Nanoseconds() float64 { return d.nanoseconds }

func (d *Duration) Sign() float64 { return durationSign(d) }

func (d *Duration) Blank() bool { return durationSign(d) == 0 }

func (d *Duration) With(durationLike any) *Duration {
	bag, ok := toProps(durationLike)
	if !ok {
		throwTypeError("invalid duration-like")
	}
	partial := toTemporalPartialDurationRecord(bag)
	get := func(name string, fallback float64) float64 {
		if v, present := partial[name]; present {
			return v
		}
		return fallback
	}
	return newDurationRecord(
		get("years", d.years), get("months", d.months), get("weeks", d.weeks), get("days", d.days),
		get("hours", d.hours), get("minutes", d.minutes), get("seconds", d.seconds),
		get("milliseconds", d.milliseconds), get("microseconds", d.microseconds), get("nanoseconds", d.nanoseconds))
}

func (d *Duration) Negated() *Duration {
	return createNegatedTemporalDuration(d)
}

func (d *Duration) Abs() *Duration {
	return newDurationRecord(math.Abs(d.years), math.Abs(d.months), math.Abs(d.weeks), math.Abs(d.days),
		math.Abs(d.hours), math.Abs(d.minutes), math.Abs(d.seconds),
		math.Abs(d.milliseconds), math.Abs(d.microseconds), math.Abs(d.nanoseconds))
}

func (d *Duration) Add(other any) *Duration {
	return addDurations("add", d, other)
}

func (d *Duration) Subtract(other any) *Duration {
	return addDurations("subtract", d, other)
}

func (d *Duration) Round(roundToParam any) *Duration {
	if roundToParam == nil {
		throwTypeError("options parameter is required")
	}

	existingLargestUnit := defaultTemporalLargestUnit(d)
	roundTo := optionsOrShorthand(roundToParam, "smallestUnit")

	largestUnit := getTemporalUnitValuedOption(roundTo, "largestUnit", false)
	relative := getTemporalRelativeToOption(roundTo)
	roundingIncrement := getRoundingIncrementOption(roundTo)
	roundingMode := getRoundingModeOption(roundTo, "halfExpand")
	smallestUnit := getTemporalUnitValuedOption(roundTo, "smallestUnit", false)
	validateTemporalUnitValue(smallestUnit, "datetime")

	smallestUnitPresent := true
	if smallestUnit == "" {
		smallestUnitPresent = false
		smallestUnit = "nanosecond"
	}
	defaultLargestUnit := largerOfTwoTemporalUnits(existingLargestUnit, smallestUnit)
	largestUnitPresent := true
	if largestUnit == "" {
		largestUnitPresent = false
		largestUnit = defaultLargestUnit
	}
	if largestUnit == "auto" {
		largestUnit = defaultLargestUnit
	}
	if !smallestUnitPresent && !largestUnitPresent {
		throwRangeError("at least one of smallestUnit or largestUnit is required")
	}
	if largerOfTwoTemporalUnits(largestUnit, smallestUnit) != largestUnit {
		throwRangeError("largestUnit %s cannot be smaller than smallestUnit %s", largestUnit, smallestUnit)
	}

	maximumIncrements := map[string]float64{
		"hour": 24, "minute": 60, "second": 60,
		"millisecond": 1000, "microsecond": 1000, "nanosecond": 1000,
	}
	if maximum, ok := maximumIncrements[smallestUnit]; ok {
		validateTemporalRoundingIncrement(roundingIncrement, maximum, false)
	}
	if roundingIncrement > 1 && temporalUnitCategory(smallestUnit) == "date" && largestUnit != smallestUnit {
		throwRangeError("For calendar units with roundingIncrement > 1, use largestUnit = smallestUnit")
	}

	if relative.zonedRelativeTo != nil {
		zoned := relative.zonedRelativeTo
		duration := toInternalDurationRecord(d)
		timeZone := zoned.timeZone
		calendar := zoned.calendar
		relativeEpochNs := zoned.epochNanoseconds
		targetEpochNs := addZonedDateTime(relativeEpochNs, timeZone, calendar, duration, "constrain")
		duration = differenceZonedDateTimeWithRounding(relativeEpochNs, targetEpochNs, timeZone, calendar,
			largestUnit, roundingIncrement, smallestUnit, roundingMode)
		if temporalUnitCategory(largestUnit) == "date" {
			largestUnit = "hour"
		}
		return temporalDurationFromInternal(duration, largestUnit)
	}

	if relative.plainRelativeTo != nil {
		plain := relative.plainRelativeTo
		duration := toInternalDurationRecordWith24HourDays(d)
		targetTime := addTime(midnightTimeRecord(), duration.time)

		isoRelativeToDate := plain.isoDate
		calendar := plain.calendar
		dateDur := adjustDateDurationRecord(duration.date, float64(targetTime.deltaDays))
		targetDate := calendarDateAdd(calendar, isoRelativeToDate, dateDur, "constrain")

		dt := combineISODateAndTimeRecord(isoRelativeToDate, midnightTimeRecord())
		targetDateTime := combineISODateAndTimeRecord(targetDate, targetTime)
		rounded := differencePlainDateTimeWithRounding(dt, targetDateTime, calendar,
			largestUnit, roundingIncrement, smallestUnit, roundingMode)
		return temporalDurationFromInternal(rounded, largestUnit)
	}

	if isCalendarUnit(existingLargestUnit) {
		throwRangeError("a starting point is required for %ss balancing", existingLargestUnit)
	}
	if isCalendarUnit(largestUnit) {
		throwRangeError("a starting point is required for %ss balancing", largestUnit)
	}
	assert(!isCalendarUnit(smallestUnit), "smallestUnit was larger than largestUnit")
	internal := toInternalDurationRecordWith24HourDays(d)
	if smallestUnit == "day" {
		quotient, remainder := internal.time.divmod(dayNanos)
		days := internal.date.days + quotient + totalTimeDuration(remainder, "day")
		days = roundNumberToIncrement(days, roundingIncrement, roundingMode)
		internal = combineDateAndTimeDuration(dateDuration{days: days}, zeroTimeDuration())
	} else {
		td := roundTimeDuration(internal.time, roundingIncrement, smallestUnit, roundingMode)
		internal = combineDateAndTimeDuration(zeroDateDuration(), td)
	}
	return temporalDurationFromInternal(internal, largestUnit)
}

func (d *Duration) Total(optionsParam any) float64 {
	if optionsParam == nil {
		throwTypeError("options argument is required")
	}
	options := optionsOrShorthand(optionsParam, "unit")
	relative := getTemporalRelativeToOption(options)
	unit := getTemporalUnitValuedOption(options, "unit", true)
	validateTemporalUnitValue(unit, "datetime")

	if relative.zonedRelativeTo != nil {
		zoned := relative.zonedRelativeTo
		duration := toInternalDurationRecord(d)
		timeZone := zoned.timeZone
		calendar := zoned.calendar
		relativeEpochNs := zoned.epochNanoseconds
		targetEpochNs := addZonedDateTime(relativeEpochNs, timeZone, calendar, duration, "constrain")
		return differenceZonedDateTimeWithTotal(relativeEpochNs, targetEpochNs, timeZone, calendar, unit)
	}

	if relative.plainRelativeTo != nil {
		plain := relative.plainRelativeTo
		duration := toInternalDurationRecordWith24HourDays(d)
		targetTime := addTime(midnightTimeRecord(), duration.time)

		isoRelativeToDate := plain.isoDate
		calendar := plain.calendar
		dateDur := adjustDateDurationRecord(duration.date, float64(targetTime.deltaDays))
		targetDate := calendarDateAdd(calendar, isoRelativeToDate, dateDur, "constrain")

		dt := combineISODateAndTimeRecord(isoRelativeToDate, midnightTimeRecord())
		targetDateTime := combineISODateAndTimeRecord(targetDate, targetTime)
		return differencePlainDateTimeWithTotal(dt, targetDateTime, calendar, unit)
	}

	largestUnit := defaultTemporalLargestUnit(d)
	if isCalendarUnit(largestUnit) {
		throwRangeError("a starting point is required for %ss total", largestUnit)
	}
	if isCalendarUnit(unit) {
		throwRangeError("a starting point is required for %ss total", unit)
	}
	duration := toInternalDurationRecordWith24HourDays(d)
	return totalTimeDuration(duration.time, unit)
}

func (d *Duration) ToString(options any) string {
	resolvedOptions := getOptionsObject(options)
	digits := getTemporalFractionalSecondDigitsOption(resolvedOptions)
	roundingMode := getRoundingModeOption(resolvedOptions, "trunc")
	smallestUnit := getTemporalUnitValuedOption(resolvedOptions, "smallestUnit", false)
	validateTemporalUnitValue(smallestUnit, "time")
	if smallestUnit == "hour" || smallestUnit == "minute" {
		throwRangeError(`smallestUnit must be a time unit other than "hours" or "minutes"`)
	}
	precision := toSecondsStringPrecisionRecord(smallestUnit, digits)

	if precision.unit == "nanosecond" && precision.increment == 1 {
		return temporalDurationToString(d, precision.precision)
	}

	largestUnit := defaultTemporalLargestUnit(d)
	internal := toInternalDurationRecord(d)
	td := roundTimeDuration(internal.time, precision.increment, precision.unit, roundingMode)
	internal = combineDateAndTimeDuration(internal.date, td)
	roundedDuration := temporalDurationFromInternal(internal, largerOfTwoTemporalUnits(largestUnit, "second"))
	return temporalDurationToString(roundedDuration, precision.precision)
}

func (d *Duration) ToJSON() string {
	return temporalDurationToString(d, -1)
}

func (d *Duration) ToLocaleString(locales, options any) string {
	return formatDurationLocalized(d, locales, options)
}

// DurationFrom is Temporal.Duration.from.
func DurationFrom(item any) *Duration {
	return toTemporalDuration(item)
}

// DurationCompare is Temporal.Duration.compare.
func DurationCompare(oneParam, twoParam, options any) float64 {
	one := toTemporalDuration(oneParam)
	two := toTemporalDuration(twoParam)
	resolvedOptions := getOptionsObject(options)
	relative := getTemporalRelativeToOption(resolvedOptions)

	if one.years == two.years && one.months == two.months && one.weeks == two.weeks &&
		one.days == two.days && one.hours == two.hours && one.minutes == two.minutes &&
		one.seconds == two.seconds && one.milliseconds == two.milliseconds &&
		one.microseconds == two.microseconds && one.nanoseconds == two.nanoseconds {
		return 0
	}

	largestUnit1 := defaultTemporalLargestUnit(one)
	largestUnit2 := defaultTemporalLargestUnit(two)
	duration1 := toInternalDurationRecord(one)
	duration2 := toInternalDurationRecord(two)

	if relative.zonedRelativeTo != nil &&
		(temporalUnitCategory(largestUnit1) == "date" || temporalUnitCategory(largestUnit2) == "date") {
		zoned := relative.zonedRelativeTo
		timeZone := zoned.timeZone
		calendar := zoned.calendar
		epochNs := zoned.epochNanoseconds

		after1 := addZonedDateTime(epochNs, timeZone, calendar, duration1, "constrain")
		after2 := addZonedDateTime(epochNs, timeZone, calendar, duration2, "constrain")
		return float64(comparisonResult(bigToFloat(new(big.Int).Sub(after1, after2))))
	}

	d1 := duration1.date.days
	d2 := duration2.date.days
	if isCalendarUnit(largestUnit1) || isCalendarUnit(largestUnit2) {
		if relative.plainRelativeTo == nil {
			throwRangeError("A starting point is required for years, months, or weeks comparison")
		}
		d1 = dateDurationDays(duration1.date, relative.plainRelativeTo)
		d2 = dateDurationDays(duration2.date, relative.plainRelativeTo)
	}
	timeDuration1 := duration1.time.add24HourDays(d1)
	timeDuration2 := duration2.time.add24HourDays(d2)
	return float64(timeDuration1.cmp(timeDuration2))
}

func addDurations(operation string, duration *Duration, otherParam any) *Duration {
	other := toTemporalDuration(otherParam)
	if operation == "subtract" {
		other = createNegatedTemporalDuration(other)
	}

	largestUnit1 := defaultTemporalLargestUnit(duration)
	largestUnit2 := defaultTemporalLargestUnit(other)
	largestUnit := largerOfTwoTemporalUnits(largestUnit1, largestUnit2)
	if isCalendarUnit(largestUnit) {
		throwRangeError("For years, months, or weeks arithmetic, use date arithmetic relative to a starting point")
	}

	d1 := toInternalDurationRecordWith24HourDays(duration)
	d2 := toInternalDurationRecordWith24HourDays(other)
	result := combineDateAndTimeDuration(zeroDateDuration(), d1.time.add(d2.time))
	return temporalDurationFromInternal(result, largestUnit)
}
