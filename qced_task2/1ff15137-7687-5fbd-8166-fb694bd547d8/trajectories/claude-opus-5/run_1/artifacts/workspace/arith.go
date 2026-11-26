package temporal

import (
	"math"
	"math/big"
)

// ---------------------------------------------------------------------------
// Internal duration records
// ---------------------------------------------------------------------------

func toInternalDurationRecord(d *Duration) internalDuration {
	date := dateDuration{years: d.years, months: d.months, weeks: d.weeks, days: d.days}
	t := timeDurationFromComponents(d.hours, d.minutes, d.seconds, d.milliseconds, d.microseconds, d.nanoseconds)
	return internalDuration{date: date, time: t}
}

func toInternalDurationRecordWith24HourDays(d *Duration) internalDuration {
	t := timeDurationFromComponents(d.hours, d.minutes, d.seconds, d.milliseconds, d.microseconds, d.nanoseconds).
		add24HourDays(d.days)
	date := dateDuration{years: d.years, months: d.months, weeks: d.weeks, days: 0}
	return internalDuration{date: date, time: t}
}

func toDateDurationRecordWithoutTime(d *Duration) dateDuration {
	internal := toInternalDurationRecordWith24HourDays(d)
	days := jsTrunc(internal.time.sec() / 86400)
	rejectDuration(internal.date.years, internal.date.months, internal.date.weeks, days, 0, 0, 0, 0, 0, 0)
	return dateDuration{years: internal.date.years, months: internal.date.months, weeks: internal.date.weeks, days: days}
}

func temporalDurationFromInternal(internal internalDuration, largestUnit string) *Duration {
	sign := float64(internal.time.sign())
	nanoseconds := float64(internal.time.abs().subsec())
	microseconds := 0.0
	milliseconds := 0.0
	seconds := internal.time.abs().sec()
	minutes := 0.0
	hours := 0.0
	days := 0.0

	switch largestUnit {
	case "year", "month", "week", "day":
		microseconds = jsTrunc(nanoseconds / 1000)
		nanoseconds = jsMod(nanoseconds, 1000)
		milliseconds = jsTrunc(microseconds / 1000)
		microseconds = jsMod(microseconds, 1000)
		seconds += jsTrunc(milliseconds / 1000)
		milliseconds = jsMod(milliseconds, 1000)
		minutes = jsTrunc(seconds / 60)
		seconds = jsMod(seconds, 60)
		hours = jsTrunc(minutes / 60)
		minutes = jsMod(minutes, 60)
		days = jsTrunc(hours / 24)
		hours = jsMod(hours, 24)
	case "hour":
		microseconds = jsTrunc(nanoseconds / 1000)
		nanoseconds = jsMod(nanoseconds, 1000)
		milliseconds = jsTrunc(microseconds / 1000)
		microseconds = jsMod(microseconds, 1000)
		seconds += jsTrunc(milliseconds / 1000)
		milliseconds = jsMod(milliseconds, 1000)
		minutes = jsTrunc(seconds / 60)
		seconds = jsMod(seconds, 60)
		hours = jsTrunc(minutes / 60)
		minutes = jsMod(minutes, 60)
	case "minute":
		microseconds = jsTrunc(nanoseconds / 1000)
		nanoseconds = jsMod(nanoseconds, 1000)
		milliseconds = jsTrunc(microseconds / 1000)
		microseconds = jsMod(microseconds, 1000)
		seconds += jsTrunc(milliseconds / 1000)
		milliseconds = jsMod(milliseconds, 1000)
		minutes = jsTrunc(seconds / 60)
		seconds = jsMod(seconds, 60)
	case "second":
		microseconds = jsTrunc(nanoseconds / 1000)
		nanoseconds = jsMod(nanoseconds, 1000)
		milliseconds = jsTrunc(microseconds / 1000)
		microseconds = jsMod(microseconds, 1000)
		seconds += jsTrunc(milliseconds / 1000)
		milliseconds = jsMod(milliseconds, 1000)
	case "millisecond":
		microseconds = jsTrunc(nanoseconds / 1000)
		nanoseconds = jsMod(nanoseconds, 1000)
		milliseconds = fmaPowerOf10(seconds, 3, jsTrunc(microseconds/1000))
		microseconds = jsMod(microseconds, 1000)
		seconds = 0
	case "microsecond":
		microseconds = fmaPowerOf10(seconds, 6, jsTrunc(nanoseconds/1000))
		nanoseconds = jsMod(nanoseconds, 1000)
		seconds = 0
	case "nanosecond":
		nanoseconds = fmaPowerOf10(seconds, 9, nanoseconds)
		seconds = 0
	default:
		assertNotReached("unknown largest unit " + largestUnit)
	}

	return newDurationRecord(
		internal.date.years,
		internal.date.months,
		internal.date.weeks,
		internal.date.days+sign*days,
		sign*hours,
		sign*minutes,
		sign*seconds,
		sign*milliseconds,
		sign*microseconds,
		sign*nanoseconds,
	)
}

func dateDurationDays(dur dateDuration, plainRelativeTo *PlainDate) float64 {
	yearsMonthsWeeksDuration := adjustDateDurationRecord(dur, 0)
	if dateDurationSign(yearsMonthsWeeksDuration) == 0 {
		return dur.days
	}

	d := plainRelativeTo.isoDate
	later := calendarDateAdd(plainRelativeTo.calendar, d, yearsMonthsWeeksDuration, "constrain")
	epochDaysEarlier := isoDateToEpochDays(d.year, d.month-1, d.day)
	epochDaysLater := isoDateToEpochDays(later.year, later.month-1, later.day)
	return dur.days + (epochDaysLater - epochDaysEarlier)
}

// ---------------------------------------------------------------------------
// Differences
// ---------------------------------------------------------------------------

func differenceTime(time1, time2 timeRecord) timeDuration {
	hours := float64(time2.hour - time1.hour)
	minutes := float64(time2.minute - time1.minute)
	seconds := float64(time2.second - time1.second)
	milliseconds := float64(time2.millisecond - time1.millisecond)
	microseconds := float64(time2.microsecond - time1.microsecond)
	nanoseconds := float64(time2.nanosecond - time1.nanosecond)
	td := timeDurationFromComponents(hours, minutes, seconds, milliseconds, microseconds, nanoseconds)
	assert(td.abs().sec() < 86400, "_bt_.[[Days]] should be 0")
	return td
}

func differenceInstant(ns1, ns2 *big.Int, increment float64, smallestUnit, roundingMode string) internalDuration {
	td := timeDurationFromEpochNsDiff(ns2, ns1)
	td = roundTimeDuration(td, increment, smallestUnit, roundingMode)
	return combineDateAndTimeDuration(zeroDateDuration(), td)
}

func differenceISODateTime(dt1, dt2 isoDateTime, calendar, largestUnit string) internalDuration {
	assertISODateTimeWithinLimits(dt1)
	assertISODateTimeWithinLimits(dt2)
	td := differenceTime(dt1.time, dt2.time)

	timeSign := td.sign()
	dateSign := compareISODate(dt1.isoDate, dt2.isoDate)

	adjustedDate := dt2.isoDate
	if dateSign == timeSign {
		adjustedDate = addDaysToISODate(adjustedDate, timeSign)
		td = td.add24HourDays(float64(-timeSign))
	}

	dateLargestUnit := largerOfTwoTemporalUnits("day", largestUnit)
	dateDifference := calendarDateUntil(calendar, dt1.isoDate, adjustedDate, dateLargestUnit)
	if largestUnit != dateLargestUnit {
		td = td.add24HourDays(dateDifference.days)
		dateDifference.days = 0
	}
	return combineDateAndTimeDuration(dateDifference, td)
}

func differenceZonedDateTime(ns1, ns2 *big.Int, timeZone, calendar, largestUnit string) internalDuration {
	nsDiff := new(big.Int).Sub(ns2, ns1)
	if nsDiff.Sign() == 0 {
		return internalDuration{date: zeroDateDuration(), time: zeroTimeDuration()}
	}
	sign := -1
	if nsDiff.Sign() < 0 {
		sign = 1
	}

	isoDtStart := getISODateTimeFor(timeZone, ns1)
	isoDtEnd := getISODateTimeFor(timeZone, ns2)

	if isoDtStart.isoDate.year == isoDtEnd.isoDate.year &&
		isoDtStart.isoDate.month == isoDtEnd.isoDate.month &&
		isoDtStart.isoDate.day == isoDtEnd.isoDate.day {
		return internalDuration{date: zeroDateDuration(), time: newTimeDuration(nsDiff)}
	}

	dayCorrection := 0
	var intermediateDateTime isoDateTime
	haveIntermediate := false

	maxDayCorrection := 1
	if sign == -1 {
		maxDayCorrection = 2
	}

	td := differenceTime(isoDtStart.time, isoDtEnd.time)
	if td.sign() == sign {
		dayCorrection++
	}

	for ; dayCorrection <= maxDayCorrection; dayCorrection++ {
		intermediateDate := addDaysToISODate(isoDtEnd.isoDate, dayCorrection*sign)
		intermediateDateTime = combineISODateAndTimeRecord(intermediateDate, isoDtStart.time)
		haveIntermediate = true
		intermediateNs := getEpochNanosecondsFor(timeZone, intermediateDateTime, "compatible")
		td = timeDurationFromEpochNsDiff(ns2, intermediateNs)
		if td.sign() != sign {
			break
		}
	}

	assert(dayCorrection <= maxDayCorrection, "more day corrections needed than expected")
	assert(haveIntermediate, "intermediate date-time must exist")

	dateLargestUnit := largerOfTwoTemporalUnits("day", largestUnit)
	dateDifference := calendarDateUntil(calendar, isoDtStart.isoDate, intermediateDateTime.isoDate, dateLargestUnit)
	return combineDateAndTimeDuration(dateDifference, td)
}

type nudgeWindow struct {
	r1, r2                   float64
	startEpochNs, endEpochNs *big.Int
	startDuration            dateDuration
	endDuration              dateDuration
}

func computeNudgeWindow(sign int, duration internalDuration, originEpochNs *big.Int, dt isoDateTime,
	timeZone string, hasTimeZone bool, calendar string, increment float64, unit string, additionalShift bool) nudgeWindow {
	var r1, r2 float64
	var startDuration, endDuration dateDuration
	switch unit {
	case "year":
		years := roundNumberToIncrement(duration.date.years, increment, "trunc")
		r1 = years
		if additionalShift {
			r1 = years + increment*float64(sign)
		}
		r2 = r1 + increment*float64(sign)
		startDuration = dateDuration{years: r1}
		endDuration = dateDuration{years: r2}
	case "month":
		months := roundNumberToIncrement(duration.date.months, increment, "trunc")
		r1 = months
		if additionalShift {
			r1 = months + increment*float64(sign)
		}
		r2 = r1 + increment*float64(sign)
		startDuration = adjustDateDurationRecordMonths(duration.date, 0, 0, r1)
		endDuration = adjustDateDurationRecordMonths(duration.date, 0, 0, r2)
	case "week":
		yearsMonths := adjustDateDurationRecordWeeks(duration.date, 0, 0)
		weeksStart := calendarDateAdd(calendar, dt.isoDate, yearsMonths, "constrain")
		weeksEnd := addDaysToISODate(weeksStart, int(duration.date.days))
		untilResult := calendarDateUntil(calendar, weeksStart, weeksEnd, "week")
		weeks := roundNumberToIncrement(duration.date.weeks+untilResult.weeks, increment, "trunc")
		r1 = weeks
		r2 = weeks + increment*float64(sign)
		startDuration = adjustDateDurationRecordWeeks(duration.date, 0, r1)
		endDuration = adjustDateDurationRecordWeeks(duration.date, 0, r2)
	case "day":
		days := roundNumberToIncrement(duration.date.days, increment, "trunc")
		r1 = days
		r2 = days + increment*float64(sign)
		startDuration = adjustDateDurationRecord(duration.date, r1)
		endDuration = adjustDateDurationRecord(duration.date, r2)
	default:
		assertNotReached("unexpected nudge unit " + unit)
	}

	if sign == 1 {
		assert(r1 >= 0 && r1 < r2, "positive ordering of r1, r2")
	}
	if sign == -1 {
		assert(r1 <= 0 && r1 > r2, "negative ordering of r1, r2")
	}

	var startEpochNs *big.Int
	if r1 == 0 {
		startEpochNs = originEpochNs
	} else {
		start := calendarDateAdd(calendar, dt.isoDate, startDuration, "constrain")
		startDateTime := combineISODateAndTimeRecord(start, dt.time)
		if hasTimeZone {
			startEpochNs = getEpochNanosecondsFor(timeZone, startDateTime, "compatible")
		} else {
			startEpochNs = getUTCEpochNanoseconds(startDateTime)
		}
	}

	end := calendarDateAdd(calendar, dt.isoDate, endDuration, "constrain")
	endDateTime := combineISODateAndTimeRecord(end, dt.time)
	var endEpochNs *big.Int
	if hasTimeZone {
		endEpochNs = getEpochNanosecondsFor(timeZone, endDateTime, "compatible")
	} else {
		endEpochNs = getUTCEpochNanoseconds(endDateTime)
	}

	return nudgeWindow{r1: r1, r2: r2, startEpochNs: startEpochNs, endEpochNs: endEpochNs,
		startDuration: startDuration, endDuration: endDuration}
}

type nudgeResult struct {
	duration              internalDuration
	nudgedEpochNs         *big.Int
	didExpandCalendarUnit bool
}

func nudgeToCalendarUnit(sign int, duration internalDuration, originEpochNs, destEpochNs *big.Int,
	dt isoDateTime, timeZone string, hasTimeZone bool, calendar string, increment float64,
	unit, roundingMode string) (nudgeResult, float64) {
	didExpandCalendarUnit := false
	window := computeNudgeWindow(sign, duration, originEpochNs, dt, timeZone, hasTimeZone, calendar, increment, unit, false)

	if sign == 1 {
		if !(window.startEpochNs.Cmp(destEpochNs) <= 0 && destEpochNs.Cmp(window.endEpochNs) <= 0) {
			window = computeNudgeWindow(sign, duration, originEpochNs, dt, timeZone, hasTimeZone, calendar, increment, unit, true)
			assert(window.startEpochNs.Cmp(destEpochNs) <= 0 && destEpochNs.Cmp(window.endEpochNs) <= 0,
				unit+" was 0 days long")
			didExpandCalendarUnit = true
		}
	} else if sign == -1 {
		if !(window.endEpochNs.Cmp(destEpochNs) <= 0 && destEpochNs.Cmp(window.startEpochNs) <= 0) {
			window = computeNudgeWindow(sign, duration, originEpochNs, dt, timeZone, hasTimeZone, calendar, increment, unit, true)
			assert(window.endEpochNs.Cmp(destEpochNs) <= 0 && destEpochNs.Cmp(window.startEpochNs) <= 0,
				unit+" was 0 days long")
			didExpandCalendarUnit = true
		}
	}

	assert(window.endEpochNs.Cmp(window.startEpochNs) != 0, "startEpochNs must differ from endEpochNs")
	numerator := timeDurationFromEpochNsDiff(destEpochNs, window.startEpochNs)
	denominator := timeDurationFromEpochNsDiff(window.endEpochNs, window.startEpochNs)
	urm := getUnsignedRoundingMode(roundingMode, sign < 0)
	cmp := numerator.add(numerator).abs().subtract(denominator.abs()).sign()
	even := jsMod(math.Abs(window.r1)/increment, 2) == 0

	var roundedUnit float64
	switch {
	case numerator.isZero():
		roundedUnit = math.Abs(window.r1)
	case numerator.cmp(denominator) == 0:
		roundedUnit = math.Abs(window.r2)
	default:
		roundedUnit = applyUnsignedRoundingModeFloat(math.Abs(window.r1), math.Abs(window.r2), cmp, even, urm)
	}

	fakeNumerator := newTimeDuration(new(big.Int).Add(
		new(big.Int).Mul(denominator.ns(), bigFromFloat(window.r1)),
		new(big.Int).Mul(numerator.ns(), bigFromFloat(increment*float64(sign))),
	))
	total := fakeNumerator.fdiv(denominator.ns())
	assert(math.Abs(window.r1) <= math.Abs(total) && math.Abs(total) <= math.Abs(window.r2), "r1 <= total <= r2")

	if roundedUnit == math.Abs(window.r2) {
		didExpandCalendarUnit = true
	}
	resultDuration := internalDuration{date: window.startDuration, time: zeroTimeDuration()}
	if roundedUnit == math.Abs(window.r2) {
		resultDuration = internalDuration{date: window.endDuration, time: zeroTimeDuration()}
	}

	nudged := window.startEpochNs
	if didExpandCalendarUnit {
		nudged = window.endEpochNs
	}
	return nudgeResult{duration: resultDuration, nudgedEpochNs: nudged, didExpandCalendarUnit: didExpandCalendarUnit}, total
}

func nudgeToZonedTime(sign int, duration internalDuration, dt isoDateTime, timeZone, calendar string,
	increment float64, unit, roundingMode string) nudgeResult {
	start := calendarDateAdd(calendar, dt.isoDate, duration.date, "constrain")
	startDateTime := combineISODateAndTimeRecord(start, dt.time)
	endDate := addDaysToISODate(start, sign)
	endDateTime := combineISODateAndTimeRecord(endDate, dt.time)

	startEpochNs := getEpochNanosecondsFor(timeZone, startDateTime, "compatible")
	endEpochNs := getEpochNanosecondsFor(timeZone, endDateTime, "compatible")

	daySpan := timeDurationFromEpochNsDiff(endEpochNs, startEpochNs)
	if daySpan.sign() != sign {
		throwRangeError("time zone returned inconsistent Instants")
	}

	unitIncrement := bigFromFloat(nsPerTimeUnit[unit] * increment)
	roundedTimeDuration := duration.time.round(unitIncrement, roundingMode)

	beyondDaySpan := roundedTimeDuration.subtract(daySpan)
	didRoundBeyondDay := beyondDaySpan.sign() != -sign

	var dayDelta float64
	var nudgedEpochNs *big.Int
	if didRoundBeyondDay {
		dayDelta = float64(sign)
		roundedTimeDuration = beyondDaySpan.round(unitIncrement, roundingMode)
		nudgedEpochNs = roundedTimeDuration.addToEpochNs(endEpochNs)
	} else {
		dayDelta = 0
		nudgedEpochNs = roundedTimeDuration.addToEpochNs(startEpochNs)
	}

	dateDur := adjustDateDurationRecord(duration.date, duration.date.days+dayDelta)
	resultDuration := combineDateAndTimeDuration(dateDur, roundedTimeDuration)
	return nudgeResult{duration: resultDuration, nudgedEpochNs: nudgedEpochNs, didExpandCalendarUnit: didRoundBeyondDay}
}

func nudgeToDayOrTime(duration internalDuration, destEpochNs *big.Int, largestUnit string,
	increment float64, smallestUnit, roundingMode string) nudgeResult {
	td := duration.time.add24HourDays(duration.date.days)
	roundedTime := td.round(bigFromFloat(increment*nsPerTimeUnit[smallestUnit]), roundingMode)
	diffTime := roundedTime.subtract(td)

	wholeDays, _ := td.divmod(dayNanos)
	roundedWholeDays, _ := roundedTime.divmod(dayNanos)
	didExpandDays := jsSign(roundedWholeDays-wholeDays) == float64(td.sign())

	nudgedEpochNs := diffTime.addToEpochNs(destEpochNs)

	days := 0.0
	remainder := roundedTime
	if temporalUnitCategory(largestUnit) == "date" {
		days = roundedWholeDays
		remainder = roundedTime.add(timeDurationFromComponents(-roundedWholeDays*24, 0, 0, 0, 0, 0))
	}

	dateDur := adjustDateDurationRecord(duration.date, days)
	return nudgeResult{
		duration:              internalDuration{date: dateDur, time: remainder},
		nudgedEpochNs:         nudgedEpochNs,
		didExpandCalendarUnit: didExpandDays,
	}
}

func bubbleRelativeDuration(sign int, duration internalDuration, nudgedEpochNs *big.Int, dt isoDateTime,
	timeZone string, hasTimeZone bool, calendar, largestUnit, smallestUnit string) internalDuration {
	if smallestUnit == largestUnit {
		return duration
	}

	largestUnitIndex := unitIndex(largestUnit)
	smallestUnitIndex := unitIndex(smallestUnit)
	for ui := smallestUnitIndex - 1; ui >= largestUnitIndex; ui-- {
		unit := unitsDescending[ui]
		if unit == "week" && largestUnit != "week" {
			continue
		}

		var endDuration dateDuration
		switch unit {
		case "year":
			endDuration = dateDuration{years: duration.date.years + float64(sign)}
		case "month":
			endDuration = adjustDateDurationRecordMonths(duration.date, 0, 0, duration.date.months+float64(sign))
		case "week":
			endDuration = adjustDateDurationRecordWeeks(duration.date, 0, duration.date.weeks+float64(sign))
		default:
			assertNotReached("unexpected bubble unit " + unit)
		}

		end := calendarDateAdd(calendar, dt.isoDate, endDuration, "constrain")
		endDateTime := combineISODateAndTimeRecord(end, dt.time)
		var endEpochNs *big.Int
		if hasTimeZone {
			endEpochNs = getEpochNanosecondsFor(timeZone, endDateTime, "compatible")
		} else {
			endEpochNs = getUTCEpochNanoseconds(endDateTime)
		}

		didExpandToEnd := nudgedEpochNs.Cmp(endEpochNs) != -sign

		if didExpandToEnd {
			duration = internalDuration{date: endDuration, time: zeroTimeDuration()}
		} else {
			break
		}
	}

	return duration
}

func roundRelativeDuration(duration internalDuration, originEpochNs, destEpochNs *big.Int, dt isoDateTime,
	timeZone string, hasTimeZone bool, calendar, largestUnit string, increment float64,
	smallestUnit, roundingMode string) internalDuration {
	irregularLengthUnit := isCalendarUnit(smallestUnit) || (hasTimeZone && smallestUnit == "day")
	sign := 1
	if internalDurationSign(duration) < 0 {
		sign = -1
	}

	var result nudgeResult
	if irregularLengthUnit {
		result, _ = nudgeToCalendarUnit(sign, duration, originEpochNs, destEpochNs, dt, timeZone, hasTimeZone,
			calendar, increment, smallestUnit, roundingMode)
	} else if hasTimeZone {
		result = nudgeToZonedTime(sign, duration, dt, timeZone, calendar, increment, smallestUnit, roundingMode)
	} else {
		result = nudgeToDayOrTime(duration, destEpochNs, largestUnit, increment, smallestUnit, roundingMode)
	}

	duration = result.duration
	if result.didExpandCalendarUnit && smallestUnit != "week" {
		duration = bubbleRelativeDuration(sign, duration, result.nudgedEpochNs, dt, timeZone, hasTimeZone,
			calendar, largestUnit, largerOfTwoTemporalUnits(smallestUnit, "day"))
	}

	return duration
}

func totalRelativeDuration(duration internalDuration, originEpochNs, destEpochNs *big.Int, dt isoDateTime,
	timeZone string, hasTimeZone bool, calendar, unit string) float64 {
	if isCalendarUnit(unit) || (hasTimeZone && unit == "day") {
		sign := 1
		if internalDurationSign(duration) < 0 {
			sign = -1
		}
		_, total := nudgeToCalendarUnit(sign, duration, originEpochNs, destEpochNs, dt, timeZone, hasTimeZone,
			calendar, 1, unit, "trunc")
		return total
	}
	td := duration.time.add24HourDays(duration.date.days)
	return totalTimeDuration(td, unit)
}

func differencePlainDateTimeWithRounding(dt1, dt2 isoDateTime, calendar, largestUnit string,
	roundingIncrement float64, smallestUnit, roundingMode string) internalDuration {
	if compareISODateTime(dt1, dt2) == 0 {
		return internalDuration{date: zeroDateDuration(), time: zeroTimeDuration()}
	}

	rejectDateTimeRange(dt1)
	rejectDateTimeRange(dt2)
	duration := differenceISODateTime(dt1, dt2, calendar, largestUnit)

	if smallestUnit == "nanosecond" && roundingIncrement == 1 {
		return duration
	}

	originEpochNs := getUTCEpochNanoseconds(dt1)
	destEpochNs := getUTCEpochNanoseconds(dt2)
	return roundRelativeDuration(duration, originEpochNs, destEpochNs, dt1, "", false, calendar,
		largestUnit, roundingIncrement, smallestUnit, roundingMode)
}

func differencePlainDateTimeWithTotal(dt1, dt2 isoDateTime, calendar, unit string) float64 {
	if compareISODateTime(dt1, dt2) == 0 {
		return 0
	}

	rejectDateTimeRange(dt1)
	rejectDateTimeRange(dt2)
	duration := differenceISODateTime(dt1, dt2, calendar, unit)

	if unit == "nanosecond" {
		return bigToFloat(duration.time.ns())
	}

	originEpochNs := getUTCEpochNanoseconds(dt1)
	destEpochNs := getUTCEpochNanoseconds(dt2)
	return totalRelativeDuration(duration, originEpochNs, destEpochNs, dt1, "", false, calendar, unit)
}

func differenceZonedDateTimeWithRounding(ns1, ns2 *big.Int, timeZone, calendar, largestUnit string,
	roundingIncrement float64, smallestUnit, roundingMode string) internalDuration {
	if temporalUnitCategory(largestUnit) == "time" {
		return differenceInstant(ns1, ns2, roundingIncrement, smallestUnit, roundingMode)
	}

	duration := differenceZonedDateTime(ns1, ns2, timeZone, calendar, largestUnit)

	if smallestUnit == "nanosecond" && roundingIncrement == 1 {
		return duration
	}

	dt := getISODateTimeFor(timeZone, ns1)
	return roundRelativeDuration(duration, ns1, ns2, dt, timeZone, true, calendar,
		largestUnit, roundingIncrement, smallestUnit, roundingMode)
}

func differenceZonedDateTimeWithTotal(ns1, ns2 *big.Int, timeZone, calendar, unit string) float64 {
	if temporalUnitCategory(unit) == "time" {
		return totalTimeDuration(timeDurationFromEpochNsDiff(ns2, ns1), unit)
	}

	duration := differenceZonedDateTime(ns1, ns2, timeZone, calendar, unit)
	dt := getISODateTimeFor(timeZone, ns1)
	return totalRelativeDuration(duration, ns1, ns2, dt, timeZone, true, calendar, unit)
}

// ---------------------------------------------------------------------------
// Difference settings
// ---------------------------------------------------------------------------

type differenceSettings struct {
	largestUnit       string
	roundingIncrement float64
	roundingMode      string
	smallestUnit      string
}

var maxDifferenceIncrements = map[string]float64{
	"hour": 24, "minute": 60, "second": 60,
	"millisecond": 1000, "microsecond": 1000, "nanosecond": 1000,
}

func getDifferenceSettings(op string, options props, group string, disallowed []string,
	fallbackSmallest, smallestLargestDefaultUnit string) differenceSettings {
	var allowedUnits []string
	for _, u := range temporalUnits {
		if (group == "datetime" || u.category == group) && !containsString(disallowed, u.singular) {
			allowedUnits = append(allowedUnits, u.singular, u.plural)
		}
	}

	largestUnit := getTemporalUnitValuedOption(options, "largestUnit", false)
	roundingIncrement := getRoundingIncrementOption(options)
	roundingMode := getRoundingModeOption(options, "trunc")
	smallestUnit := getTemporalUnitValuedOption(options, "smallestUnit", false)

	validateTemporalUnitValue(largestUnit, group, "auto")
	if largestUnit == "" {
		largestUnit = "auto"
	}
	if containsString(disallowed, largestUnit) {
		throwRangeError("largestUnit must be one of %s, not %s", joinStrings(allowedUnits, ", "), largestUnit)
	}

	if op == "since" {
		roundingMode = negateRoundingMode(roundingMode)
	}

	validateTemporalUnitValue(smallestUnit, group)
	if smallestUnit == "" {
		smallestUnit = fallbackSmallest
	}
	if containsString(disallowed, smallestUnit) {
		throwRangeError("smallestUnit must be one of %s, not %s", joinStrings(allowedUnits, ", "), smallestUnit)
	}

	defaultLargestUnit := largerOfTwoTemporalUnits(smallestLargestDefaultUnit, smallestUnit)
	if largestUnit == "auto" {
		largestUnit = defaultLargestUnit
	}
	if largerOfTwoTemporalUnits(largestUnit, smallestUnit) != largestUnit {
		throwRangeError("largestUnit %s cannot be smaller than smallestUnit %s", largestUnit, smallestUnit)
	}
	if maximum, ok := maxDifferenceIncrements[smallestUnit]; ok {
		validateTemporalRoundingIncrement(roundingIncrement, maximum, false)
	}

	return differenceSettings{largestUnit: largestUnit, roundingIncrement: roundingIncrement,
		roundingMode: roundingMode, smallestUnit: smallestUnit}
}

func containsString(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}

func joinStrings(list []string, sep string) string {
	result := ""
	for i, v := range list {
		if i > 0 {
			result += sep
		}
		result += v
	}
	return result
}

// ---------------------------------------------------------------------------
// Addition
// ---------------------------------------------------------------------------

func addTime(t timeRecord, td timeDuration) timeRecord {
	minutes := jsTrunc(td.sec() / 60)
	seconds := td.sec() - minutes*60
	return balanceTime(float64(t.hour), float64(t.minute)+minutes, float64(t.second)+seconds,
		float64(t.millisecond), float64(t.microsecond), float64(t.nanosecond)+float64(td.subsec()))
}

func addInstant(epochNanoseconds *big.Int, td timeDuration) *big.Int {
	result := td.addToEpochNs(epochNanoseconds)
	validateEpochNanoseconds(result)
	return result
}

func addZonedDateTime(epochNs *big.Int, timeZone, calendar string, duration internalDuration, overflow string) *big.Int {
	if dateDurationSign(duration.date) == 0 {
		return addInstant(epochNs, duration.time)
	}

	dt := getISODateTimeFor(timeZone, epochNs)
	addedDate := calendarDateAdd(calendar, dt.isoDate, duration.date, overflow)
	dtIntermediate := combineISODateAndTimeRecord(addedDate, dt.time)

	intermediateNs := getEpochNanosecondsFor(timeZone, dtIntermediate, "compatible")
	return addInstant(intermediateNs, duration.time)
}

// ---------------------------------------------------------------------------
// Rounding
// ---------------------------------------------------------------------------

func roundTemporalInstant(epochNs *big.Int, increment float64, unit, roundingMode string) *big.Int {
	incrementNs := nsPerTimeUnit[unit] * increment
	return roundNumberToIncrementAsIfPositive(epochNs, bigFromFloat(incrementNs), roundingMode)
}

func roundISODateTime(dt isoDateTime, increment float64, unit, roundingMode string) isoDateTime {
	assertISODateTimeWithinLimits(dt)
	t := roundTime(dt.time, increment, unit, roundingMode)
	d := addDaysToISODate(dt.isoDate, t.deltaDays)
	result := combineISODateAndTimeRecord(d, t)
	result.time.deltaDays = t.deltaDays
	return result
}

func roundTime(t timeRecord, increment float64, unit, roundingMode string) timeRecord {
	var quantity float64
	switch unit {
	case "day", "hour":
		quantity = ((((float64(t.hour)*60+float64(t.minute))*60+float64(t.second))*1000+
			float64(t.millisecond))*1000+float64(t.microsecond))*1000 + float64(t.nanosecond)
	case "minute":
		quantity = (((float64(t.minute)*60+float64(t.second))*1000+float64(t.millisecond))*1000+
			float64(t.microsecond))*1000 + float64(t.nanosecond)
	case "second":
		quantity = ((float64(t.second)*1000+float64(t.millisecond))*1000+float64(t.microsecond))*1000 +
			float64(t.nanosecond)
	case "millisecond":
		quantity = (float64(t.millisecond)*1000+float64(t.microsecond))*1000 + float64(t.nanosecond)
	case "microsecond":
		quantity = float64(t.microsecond)*1000 + float64(t.nanosecond)
	case "nanosecond":
		quantity = float64(t.nanosecond)
	}
	nsPerUnit := nsPerTimeUnit[unit]
	result := roundNumberToIncrement(quantity, nsPerUnit*increment, roundingMode) / nsPerUnit
	switch unit {
	case "day":
		return timeRecord{deltaDays: int(result)}
	case "hour":
		return balanceTime(result, 0, 0, 0, 0, 0)
	case "minute":
		return balanceTime(float64(t.hour), result, 0, 0, 0, 0)
	case "second":
		return balanceTime(float64(t.hour), float64(t.minute), result, 0, 0, 0)
	case "millisecond":
		return balanceTime(float64(t.hour), float64(t.minute), float64(t.second), result, 0, 0)
	case "microsecond":
		return balanceTime(float64(t.hour), float64(t.minute), float64(t.second), float64(t.millisecond), result, 0)
	case "nanosecond":
		return balanceTime(float64(t.hour), float64(t.minute), float64(t.second),
			float64(t.millisecond), float64(t.microsecond), result)
	}
	panic(&Error{Name: "Error", Message: "Invalid unit " + unit})
}

func roundTimeDuration(td timeDuration, increment float64, unit, roundingMode string) timeDuration {
	divisor := nsPerTimeUnit[unit]
	return td.round(bigFromFloat(divisor*increment), roundingMode)
}

func totalTimeDuration(td timeDuration, unit string) float64 {
	divisor := nsPerTimeUnit[unit]
	return td.fdiv(bigFromFloat(divisor))
}
