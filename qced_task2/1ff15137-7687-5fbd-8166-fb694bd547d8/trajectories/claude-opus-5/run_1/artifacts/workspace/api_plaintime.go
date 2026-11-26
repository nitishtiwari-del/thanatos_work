package temporal

// NewPlainTime is the Temporal.PlainTime constructor.
func NewPlainTime(isoHour, isoMinute, isoSecond, isoMillisecond, isoMicrosecond, isoNanosecond any) *PlainTime {
	hour := toIntClamped(toIntegerWithTruncationOrZero(isoHour))
	minute := toIntClamped(toIntegerWithTruncationOrZero(isoMinute))
	second := toIntClamped(toIntegerWithTruncationOrZero(isoSecond))
	millisecond := toIntClamped(toIntegerWithTruncationOrZero(isoMillisecond))
	microsecond := toIntClamped(toIntegerWithTruncationOrZero(isoMicrosecond))
	nanosecond := toIntClamped(toIntegerWithTruncationOrZero(isoNanosecond))

	rejectTime(hour, minute, second, millisecond, microsecond, nanosecond)
	return createTemporalTime(timeRecord{hour: hour, minute: minute, second: second,
		millisecond: millisecond, microsecond: microsecond, nanosecond: nanosecond})
}

func (t *PlainTime) Hour() float64 { return float64(t.time.hour) }

func (t *PlainTime) Minute() float64 { return float64(t.time.minute) }

func (t *PlainTime) Second() float64 { return float64(t.time.second) }

func (t *PlainTime) Millisecond() float64 { return float64(t.time.millisecond) }

func (t *PlainTime) Microsecond() float64 { return float64(t.time.microsecond) }

func (t *PlainTime) Nanosecond() float64 { return float64(t.time.nanosecond) }

func (t *PlainTime) With(temporalTimeLike, options any) *PlainTime {
	if !isObject(temporalTimeLike) {
		throwTypeError("invalid argument")
	}
	rejectTemporalLikeObject(temporalTimeLike)

	bag, _ := toProps(temporalTimeLike)
	partialTime, present := toTemporalPartialTimeRecord(bag)

	fields := t.time
	if present["hour"] {
		fields.hour = partialTime.hour
	}
	if present["minute"] {
		fields.minute = partialTime.minute
	}
	if present["second"] {
		fields.second = partialTime.second
	}
	if present["millisecond"] {
		fields.millisecond = partialTime.millisecond
	}
	if present["microsecond"] {
		fields.microsecond = partialTime.microsecond
	}
	if present["nanosecond"] {
		fields.nanosecond = partialTime.nanosecond
	}

	overflow := getTemporalOverflowOption(getOptionsObject(options))
	result := regulateTime(fields.hour, fields.minute, fields.second,
		fields.millisecond, fields.microsecond, fields.nanosecond, overflow)
	return createTemporalTime(result)
}

func (t *PlainTime) Add(temporalDurationLike any) *PlainTime {
	return addDurationToTime("add", t, temporalDurationLike)
}

func (t *PlainTime) Subtract(temporalDurationLike any) *PlainTime {
	return addDurationToTime("subtract", t, temporalDurationLike)
}

func (t *PlainTime) Until(other, options any) *Duration {
	return differenceTemporalPlainTime("until", t, other, options)
}

func (t *PlainTime) Since(other, options any) *Duration {
	return differenceTemporalPlainTime("since", t, other, options)
}

func (t *PlainTime) Round(roundToParam any) *PlainTime {
	if roundToParam == nil {
		throwTypeError("options parameter is required")
	}
	roundTo := optionsOrShorthand(roundToParam, "smallestUnit")
	roundingIncrement := getRoundingIncrementOption(roundTo)
	roundingMode := getRoundingModeOption(roundTo, "halfExpand")
	smallestUnit := getTemporalUnitValuedOption(roundTo, "smallestUnit", true)
	validateTemporalUnitValue(smallestUnit, "time")
	maxIncrements := map[string]float64{
		"hour": 24, "minute": 60, "second": 60,
		"millisecond": 1000, "microsecond": 1000, "nanosecond": 1000,
	}
	validateTemporalRoundingIncrement(roundingIncrement, maxIncrements[smallestUnit], false)

	result := roundTime(t.time, roundingIncrement, smallestUnit, roundingMode)
	return createTemporalTime(result)
}

func (t *PlainTime) Equals(otherParam any) bool {
	other := toTemporalTime(otherParam, nil)
	return compareTimeRecord(t.time, other.time) == 0
}

func (t *PlainTime) ToString(options any) string {
	resolvedOptions := getOptionsObject(options)
	digits := getTemporalFractionalSecondDigitsOption(resolvedOptions)
	roundingMode := getRoundingModeOption(resolvedOptions, "trunc")
	smallestUnit := getTemporalUnitValuedOption(resolvedOptions, "smallestUnit", false)
	validateTemporalUnitValue(smallestUnit, "time")
	if smallestUnit == "hour" {
		throwRangeError(`smallestUnit must be a time unit other than "hour"`)
	}
	precision := toSecondsStringPrecisionRecord(smallestUnit, digits)
	result := roundTime(t.time, precision.increment, precision.unit, roundingMode)
	return timeRecordToString(result, precision.precision)
}

func (t *PlainTime) ToJSON() string {
	return timeRecordToString(t.time, -1)
}

func (t *PlainTime) ToLocaleString(locales, options any) string {
	return createDateTimeFormat(locales, options, "time").Format(t)
}

// PlainTimeFrom is Temporal.PlainTime.from.
func PlainTimeFrom(item, options any) *PlainTime {
	return toTemporalTime(item, options)
}

// PlainTimeCompare is Temporal.PlainTime.compare.
func PlainTimeCompare(oneParam, twoParam any) float64 {
	one := toTemporalTime(oneParam, nil)
	two := toTemporalTime(twoParam, nil)
	return float64(compareTimeRecord(one.time, two.time))
}

func addDurationToTime(operation string, temporalTime *PlainTime, durationLike any) *PlainTime {
	duration := toTemporalDuration(durationLike)
	if operation == "subtract" {
		duration = createNegatedTemporalDuration(duration)
	}
	internal := toInternalDurationRecordWith24HourDays(duration)
	balanced := addTime(temporalTime.time, internal.time)
	result := regulateTime(balanced.hour, balanced.minute, balanced.second,
		balanced.millisecond, balanced.microsecond, balanced.nanosecond, "reject")
	return createTemporalTime(result)
}

func differenceTemporalPlainTime(operation string, plainTime *PlainTime, otherParam, options any) *Duration {
	other := toTemporalTime(otherParam, nil)

	resolvedOptions := getOptionsObject(options)
	settings := getDifferenceSettings(operation, resolvedOptions, "time", nil, "nanosecond", "hour")

	td := differenceTime(plainTime.time, other.time)
	td = roundTimeDuration(td, settings.roundingIncrement, settings.smallestUnit, settings.roundingMode)
	duration := combineDateAndTimeDuration(zeroDateDuration(), td)

	result := temporalDurationFromInternal(duration, settings.largestUnit)
	if operation == "since" {
		result = createNegatedTemporalDuration(result)
	}
	return result
}
