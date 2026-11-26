package temporal

import (
	"math/big"
)

// optionsOrShorthand accepts either a string shorthand for one option or an
// options object, as the round() and total() methods do.
func optionsOrShorthand(param any, key string) props {
	if s, ok := param.(string); ok {
		return props{key: s}
	}
	return getOptionsObject(param)
}

// NewInstant is new Temporal.Instant(epochNanoseconds).
func NewInstant(epochNanoseconds any) *Instant {
	ns := toBigInt(epochNanoseconds)
	return createTemporalInstant(ns)
}

func (i *Instant) EpochMilliseconds() float64 {
	return epochNsToMs(i.epochNanoseconds, "floor")
}

func (i *Instant) EpochNanoseconds() *big.Int {
	return new(big.Int).Set(i.epochNanoseconds)
}

func (i *Instant) Add(temporalDurationLike any) *Instant {
	return addDurationToInstant("add", i, temporalDurationLike)
}

func (i *Instant) Subtract(temporalDurationLike any) *Instant {
	return addDurationToInstant("subtract", i, temporalDurationLike)
}

func (i *Instant) Until(other, options any) *Duration {
	return differenceTemporalInstant("until", i, other, options)
}

func (i *Instant) Since(other, options any) *Duration {
	return differenceTemporalInstant("since", i, other, options)
}

func (i *Instant) Round(roundToParam any) *Instant {
	if roundToParam == nil {
		throwTypeError("options parameter is required")
	}
	roundTo := optionsOrShorthand(roundToParam, "smallestUnit")
	roundingIncrement := getRoundingIncrementOption(roundTo)
	roundingMode := getRoundingModeOption(roundTo, "halfExpand")
	smallestUnit := getTemporalUnitValuedOption(roundTo, "smallestUnit", true)
	validateTemporalUnitValue(smallestUnit, "time")
	maximumIncrements := map[string]float64{
		"hour": 24, "minute": 1440, "second": 86400,
		"millisecond": 86400e3, "microsecond": 86400e6, "nanosecond": 86400e9,
	}
	validateTemporalRoundingIncrement(roundingIncrement, maximumIncrements[smallestUnit], true)
	roundedNs := roundTemporalInstant(i.epochNanoseconds, roundingIncrement, smallestUnit, roundingMode)
	return createTemporalInstant(roundedNs)
}

func (i *Instant) Equals(otherParam any) bool {
	other := toTemporalInstant(otherParam)
	return i.epochNanoseconds.Cmp(other.epochNanoseconds) == 0
}

func (i *Instant) ToString(options any) string {
	resolvedOptions := getOptionsObject(options)
	digits := getTemporalFractionalSecondDigitsOption(resolvedOptions)
	roundingMode := getRoundingModeOption(resolvedOptions, "trunc")
	smallestUnit := getTemporalUnitValuedOption(resolvedOptions, "smallestUnit", false)
	timeZoneValue, hasTimeZone := resolvedOptions["timeZone"]
	validateTemporalUnitValue(smallestUnit, "time")
	if smallestUnit == "hour" {
		throwRangeError(`smallestUnit must be a time unit other than "hour"`)
	}
	var timeZone optStr
	if hasTimeZone && timeZoneValue != nil {
		timeZone = ostr(toTemporalTimeZoneIdentifier(timeZoneValue))
	}
	precision := toSecondsStringPrecisionRecord(smallestUnit, digits)
	roundedNs := roundTemporalInstant(i.epochNanoseconds, precision.increment, precision.unit, roundingMode)
	roundedInstant := createTemporalInstant(roundedNs)
	return temporalInstantToString(roundedInstant, timeZone, precision.precision)
}

func (i *Instant) ToJSON() string {
	return temporalInstantToString(i, optStr{}, -1)
}

func (i *Instant) ToLocaleString(locales, options any) string {
	return NewDateTimeFormat(locales, options).Format(i)
}

func (i *Instant) ToZonedDateTimeISO(timeZoneParam any) *ZonedDateTime {
	timeZone := toTemporalTimeZoneIdentifier(timeZoneParam)
	return createTemporalZonedDateTime(i.epochNanoseconds, timeZone, "iso8601")
}

// InstantFromEpochMilliseconds is Temporal.Instant.fromEpochMilliseconds.
func InstantFromEpochMilliseconds(epochMilliseconds any) *Instant {
	epochNanoseconds := epochMsToNs(toNumber(epochMilliseconds))
	return createTemporalInstant(epochNanoseconds)
}

// InstantFromEpochNanoseconds is Temporal.Instant.fromEpochNanoseconds.
func InstantFromEpochNanoseconds(epochNanosecondsParam any) *Instant {
	return createTemporalInstant(toBigInt(epochNanosecondsParam))
}

// InstantFrom is Temporal.Instant.from.
func InstantFrom(item any) *Instant {
	return toTemporalInstant(item)
}

// InstantCompare is Temporal.Instant.compare.
func InstantCompare(oneParam, twoParam any) float64 {
	one := toTemporalInstant(oneParam)
	two := toTemporalInstant(twoParam)
	return float64(one.epochNanoseconds.Cmp(two.epochNanoseconds))
}

func addDurationToInstant(operation string, instant *Instant, durationLike any) *Instant {
	duration := toTemporalDuration(durationLike)
	if operation == "subtract" {
		duration = createNegatedTemporalDuration(duration)
	}
	largestUnit := defaultTemporalLargestUnit(duration)
	if temporalUnitCategory(largestUnit) == "date" {
		throwRangeError("Duration field %s not supported by Temporal.Instant. Try Temporal.ZonedDateTime instead.", largestUnit)
	}
	internal := toInternalDurationRecordWith24HourDays(duration)
	ns := addInstant(instant.epochNanoseconds, internal.time)
	return createTemporalInstant(ns)
}

func differenceTemporalInstant(operation string, instant *Instant, otherParam, options any) *Duration {
	other := toTemporalInstant(otherParam)

	resolvedOptions := getOptionsObject(options)
	settings := getDifferenceSettings(operation, resolvedOptions, "time", nil, "nanosecond", "second")

	duration := differenceInstant(instant.epochNanoseconds, other.epochNanoseconds,
		settings.roundingIncrement, settings.smallestUnit, settings.roundingMode)
	result := temporalDurationFromInternal(duration, settings.largestUnit)
	if operation == "since" {
		result = createNegatedTemporalDuration(result)
	}
	return result
}
