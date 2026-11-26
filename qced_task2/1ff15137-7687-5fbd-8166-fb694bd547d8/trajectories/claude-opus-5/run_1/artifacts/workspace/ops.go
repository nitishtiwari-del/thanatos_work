package temporal

import (
	"math/big"
	"sort"
)

// ---------------------------------------------------------------------------
// Calendar fields
// ---------------------------------------------------------------------------

var builtinDefaults = map[string]bool{
	"hour": true, "minute": true, "second": true,
	"millisecond": true, "microsecond": true, "nanosecond": true,
}

// setCalendarField casts and stores one field of a calendar fields bag.
func setCalendarField(fields *calendarFields, property string, value any) {
	switch property {
	case "era":
		fields.era = ostr(toJSString(value))
	case "eraYear":
		fields.eraYear = of(toIntegerWithTruncation(value))
	case "year":
		fields.year = of(toIntegerWithTruncation(value))
	case "month":
		fields.month = of(toPositiveIntegerWithTruncation(value, "month"))
	case "monthCode":
		fields.monthCode = ostr(toMonthCode(value))
	case "day":
		fields.day = of(toPositiveIntegerWithTruncation(value, "day"))
	case "hour":
		fields.hour = of(toIntegerWithTruncation(value))
	case "minute":
		fields.minute = of(toIntegerWithTruncation(value))
	case "second":
		fields.second = of(toIntegerWithTruncation(value))
	case "millisecond":
		fields.millisecond = of(toIntegerWithTruncation(value))
	case "microsecond":
		fields.microsecond = of(toIntegerWithTruncation(value))
	case "nanosecond":
		fields.nanosecond = of(toIntegerWithTruncation(value))
	case "offset":
		fields.offset = ostr(toOffsetString(value))
	case "timeZone":
		fields.timeZone = ostr(toTemporalTimeZoneIdentifier(value))
	}
}

func setCalendarFieldDefault(fields *calendarFields, property string) {
	if !builtinDefaults[property] {
		return
	}
	switch property {
	case "hour":
		fields.hour = of(0)
	case "minute":
		fields.minute = of(0)
	case "second":
		fields.second = of(0)
	case "millisecond":
		fields.millisecond = of(0)
	case "microsecond":
		fields.microsecond = of(0)
	case "nanosecond":
		fields.nanosecond = of(0)
	}
}

// prepareCalendarFields implements PrepareCalendarFields. requiredFields is nil
// for "no required fields" and partial is true for the partial mode.
func prepareCalendarFields(calendar string, bag props, calendarFieldNames, nonCalendarFieldNames, requiredFields []string, partial bool) calendarFields {
	extraFieldNames := calendarImplForID(calendar).extraFields(calendarFieldNames)
	fieldNames := make([]string, 0, len(calendarFieldNames)+len(nonCalendarFieldNames)+len(extraFieldNames))
	fieldNames = append(fieldNames, calendarFieldNames...)
	fieldNames = append(fieldNames, nonCalendarFieldNames...)
	fieldNames = append(fieldNames, extraFieldNames...)
	sort.Strings(fieldNames)

	var result calendarFields
	any := false
	for _, property := range fieldNames {
		value, present := bag[property]
		if present && value != nil {
			any = true
			setCalendarField(&result, property, value)
		} else if !partial {
			for _, required := range requiredFields {
				if required == property {
					throwTypeError("required property '%s' missing or undefined", property)
				}
			}
			setCalendarFieldDefault(&result, property)
		}
	}
	if partial && !any {
		throwTypeError("no supported properties found")
	}
	return result
}

// isoDateToFields implements ISODateToFields.
func isoDateToFields(calendar string, d isoDate, typ string) calendarFields {
	impl := calendarImplForID(calendar)
	record := impl.isoToDate(d, fieldRequest{monthCode: true})
	var fields calendarFields
	fields.monthCode = ostr(record.monthCode)
	if typ == "month-day" || typ == "date" {
		fields.day = of(float64(record.day))
	}
	if typ == "year-month" || typ == "date" {
		fields.year = of(float64(record.year))
	}
	return fields
}

func calendarFieldKeysPresent(fields calendarFields) []string {
	var present []string
	for _, key := range calendarFieldKeys {
		if calendarFieldPresent(fields, key) {
			present = append(present, key)
		}
	}
	return present
}

func calendarFieldPresent(fields calendarFields, key string) bool {
	switch key {
	case "era":
		return fields.era.ok
	case "eraYear":
		return fields.eraYear.ok
	case "year":
		return fields.year.ok
	case "month":
		return fields.month.ok
	case "monthCode":
		return fields.monthCode.ok
	case "day":
		return fields.day.ok
	case "hour":
		return fields.hour.ok
	case "minute":
		return fields.minute.ok
	case "second":
		return fields.second.ok
	case "millisecond":
		return fields.millisecond.ok
	case "microsecond":
		return fields.microsecond.ok
	case "nanosecond":
		return fields.nanosecond.ok
	case "offset":
		return fields.offset.ok
	case "timeZone":
		return fields.timeZone.ok
	}
	return false
}

func copyCalendarField(dst *calendarFields, src calendarFields, key string) {
	switch key {
	case "era":
		dst.era = src.era
	case "eraYear":
		dst.eraYear = src.eraYear
	case "year":
		dst.year = src.year
	case "month":
		dst.month = src.month
	case "monthCode":
		dst.monthCode = src.monthCode
	case "day":
		dst.day = src.day
	case "hour":
		dst.hour = src.hour
	case "minute":
		dst.minute = src.minute
	case "second":
		dst.second = src.second
	case "millisecond":
		dst.millisecond = src.millisecond
	case "microsecond":
		dst.microsecond = src.microsecond
	case "nanosecond":
		dst.nanosecond = src.nanosecond
	case "offset":
		dst.offset = src.offset
	case "timeZone":
		dst.timeZone = src.timeZone
	}
}

// calendarMergeFields implements CalendarMergeFields.
func calendarMergeFields(calendar string, fields, additionalFields calendarFields) calendarFields {
	additionalKeys := calendarFieldKeysPresent(additionalFields)
	overriddenKeys := calendarImplForID(calendar).fieldKeysToIgnore(additionalKeys)
	var merged calendarFields
	fieldsKeys := calendarFieldKeysPresent(fields)
	contains := func(list []string, key string) bool {
		for _, k := range list {
			if k == key {
				return true
			}
		}
		return false
	}
	for _, key := range calendarFieldKeys {
		if contains(fieldsKeys, key) && !contains(overriddenKeys, key) {
			copyCalendarField(&merged, fields, key)
		}
		if contains(additionalKeys, key) {
			copyCalendarField(&merged, additionalFields, key)
		}
	}
	return merged
}

func calendarDateAdd(calendar string, d isoDate, dur dateDuration, overflow string) isoDate {
	result := calendarImplForID(calendar).dateAdd(d, dur, overflow)
	rejectDateRange(result)
	return result
}

func calendarDateUntil(calendar string, d, other isoDate, largestUnit string) dateDuration {
	if compareISODate(d, other) == 0 {
		return zeroDateDuration()
	}
	return calendarImplForID(calendar).dateUntil(d, other, largestUnit)
}

func calendarDateFromFields(calendar string, fields calendarFields, overflow string) isoDate {
	impl := calendarImplForID(calendar)
	impl.resolveFields(&fields, "date")
	result := impl.dateToISO(fields, overflow)
	rejectDateRange(result)
	return result
}

func calendarYearMonthFromFields(calendar string, fields calendarFields, overflow string) isoDate {
	impl := calendarImplForID(calendar)
	impl.resolveFields(&fields, "year-month")
	fields.day = of(1)
	result := impl.dateToISO(fields, overflow)
	rejectYearMonthRange(result)
	return result
}

func calendarMonthDayFromFields(calendar string, fields calendarFields, overflow string) isoDate {
	impl := calendarImplForID(calendar)
	impl.resolveFields(&fields, "month-day")
	result := impl.monthDayToISOReferenceDate(fields, overflow)
	rejectDateRange(result)
	return result
}

// toTemporalCalendarIdentifier implements ToTemporalCalendarIdentifier.
func toTemporalCalendarIdentifier(calendarLike any) string {
	switch c := calendarLike.(type) {
	case *PlainDate:
		return c.calendar
	case *PlainDateTime:
		return c.calendar
	case *PlainYearMonth:
		return c.calendar
	case *PlainMonthDay:
		return c.calendar
	case *ZonedDateTime:
		return c.calendar
	}
	identifier := requireString(calendarLike)
	if canonical, ok := tryCanonicalizeCalendar(identifier); ok {
		return canonical
	}
	calendar, hasCalendar := "", false
	ok := tryParse(func() {
		parsed := parseISODateTime(identifier)
		calendar, hasCalendar = parsed.calendar, parsed.hasCalendar
	})
	if !ok {
		ok = tryParse(func() {
			parsed := parseTemporalTimeString(identifier)
			calendar, hasCalendar = parsed.calendar, parsed.hasCalendar
		})
		if !ok {
			ok = tryParse(func() {
				parsed := parseTemporalYearMonthString(identifier)
				calendar, hasCalendar = parsed.calendar, parsed.hasCalendar
			})
			if !ok {
				parsed := parseTemporalMonthDayString(identifier)
				calendar, hasCalendar = parsed.calendar, parsed.hasCalendar
			}
		}
	}
	if !hasCalendar {
		calendar = "iso8601"
	}
	return canonicalizeCalendar(calendar)
}

// tryParse runs f and reports whether it completed without a Temporal error.
func tryParse(f func()) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			if _, isErr := r.(*Error); isErr {
				ok = false
				return
			}
			panic(r)
		}
	}()
	f()
	return true
}

func tryCanonicalizeCalendar(id string) (result string, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			if _, isErr := r.(*Error); isErr {
				ok = false
				return
			}
			panic(r)
		}
	}()
	return canonicalizeCalendar(id), true
}

func getTemporalCalendarIdentifierWithISODefault(item any) string {
	switch c := item.(type) {
	case *PlainDate:
		return c.calendar
	case *PlainDateTime:
		return c.calendar
	case *PlainYearMonth:
		return c.calendar
	case *PlainMonthDay:
		return c.calendar
	case *ZonedDateTime:
		return c.calendar
	}
	bag, _ := toProps(item)
	calendar, present := bag["calendar"]
	if !present || calendar == nil {
		return "iso8601"
	}
	return toTemporalCalendarIdentifier(calendar)
}

// rejectTemporalLikeObject implements RejectTemporalLikeObject.
func rejectTemporalLikeObject(item any) {
	switch item.(type) {
	case *PlainDate, *PlainDateTime, *PlainYearMonth, *PlainMonthDay, *ZonedDateTime:
		throwTypeError("with() does not support a calendar or timeZone property")
	case *PlainTime:
		throwTypeError("with() does not accept Temporal.PlainTime, use withPlainTime() instead")
	}
	bag, _ := toProps(item)
	if v, ok := bag["calendar"]; ok && v != nil {
		throwTypeError("with() does not support a calendar property")
	}
	if v, ok := bag["timeZone"]; ok && v != nil {
		throwTypeError("with() does not support a timeZone property")
	}
}

// ---------------------------------------------------------------------------
// Conversions
// ---------------------------------------------------------------------------

func toTemporalTimeRecord(bag props, partial bool) timeRecord {
	fieldNames := []string{"hour", "microsecond", "millisecond", "minute", "nanosecond", "second"}
	any := false
	var result timeRecord
	for _, field := range fieldNames {
		value, present := bag[field]
		if present && value != nil {
			v := int(toIntegerWithTruncation(value))
			switch field {
			case "hour":
				result.hour = v
			case "microsecond":
				result.microsecond = v
			case "millisecond":
				result.millisecond = v
			case "minute":
				result.minute = v
			case "nanosecond":
				result.nanosecond = v
			case "second":
				result.second = v
			}
			any = true
		}
	}
	if !any {
		throwTypeError("invalid time-like")
	}
	return result
}

// toTemporalPartialTimeRecord returns the fields present in a time-like bag.
func toTemporalPartialTimeRecord(bag props) (timeRecord, map[string]bool) {
	fieldNames := []string{"hour", "microsecond", "millisecond", "minute", "nanosecond", "second"}
	present := map[string]bool{}
	var result timeRecord
	any := false
	for _, field := range fieldNames {
		value, has := bag[field]
		if has && value != nil {
			v := int(toIntegerWithTruncation(value))
			present[field] = true
			switch field {
			case "hour":
				result.hour = v
			case "microsecond":
				result.microsecond = v
			case "millisecond":
				result.millisecond = v
			case "minute":
				result.minute = v
			case "nanosecond":
				result.nanosecond = v
			case "second":
				result.second = v
			}
			any = true
		}
	}
	if !any {
		throwTypeError("invalid time-like")
	}
	return result, present
}

func toTemporalDate(item any, options any) *PlainDate {
	if isObject(item) {
		switch v := item.(type) {
		case *PlainDate:
			getTemporalOverflowOption(getOptionsObject(options))
			return createTemporalDate(v.isoDate, v.calendar)
		case *ZonedDateTime:
			dt := getISODateTimeFor(v.timeZone, v.epochNanoseconds)
			getTemporalOverflowOption(getOptionsObject(options))
			return createTemporalDate(dt.isoDate, v.calendar)
		case *PlainDateTime:
			getTemporalOverflowOption(getOptionsObject(options))
			return createTemporalDate(v.isoDateTime.isoDate, v.calendar)
		}
		calendar := getTemporalCalendarIdentifierWithISODefault(item)
		bag, _ := toProps(item)
		fields := prepareCalendarFields(calendar, bag, []string{"year", "month", "monthCode", "day"}, nil, nil, false)
		overflow := getTemporalOverflowOption(getOptionsObject(options))
		d := calendarDateFromFields(calendar, fields, overflow)
		return createTemporalDate(d, calendar)
	}
	parsed := parseISODateTime(requireString(item))
	if parsed.z {
		throwRangeError("Z designator not supported for PlainDate")
	}
	calendar := "iso8601"
	if parsed.hasCalendar {
		calendar = parsed.calendar
	}
	calendar = canonicalizeCalendar(calendar)
	getTemporalOverflowOption(getOptionsObject(options))
	return createTemporalDate(isoDate{year: parsed.year, month: parsed.month, day: parsed.day}, calendar)
}

func interpretTemporalDateTimeFields(calendar string, fields calendarFields, overflow string) isoDateTime {
	d := calendarDateFromFields(calendar, fields, overflow)
	t := regulateTime(int(fields.hour.v), int(fields.minute.v), int(fields.second.v),
		int(fields.millisecond.v), int(fields.microsecond.v), int(fields.nanosecond.v), overflow)
	return combineISODateAndTimeRecord(d, t)
}

func toTemporalDateTime(item any, options any) *PlainDateTime {
	var d isoDate
	var t timeRecord
	var calendar string

	if isObject(item) {
		switch v := item.(type) {
		case *PlainDateTime:
			getTemporalOverflowOption(getOptionsObject(options))
			return createTemporalDateTime(v.isoDateTime, v.calendar)
		case *ZonedDateTime:
			dt := getISODateTimeFor(v.timeZone, v.epochNanoseconds)
			getTemporalOverflowOption(getOptionsObject(options))
			return createTemporalDateTime(dt, v.calendar)
		case *PlainDate:
			getTemporalOverflowOption(getOptionsObject(options))
			return createTemporalDateTime(combineISODateAndTimeRecord(v.isoDate, midnightTimeRecord()), v.calendar)
		}
		calendar = getTemporalCalendarIdentifierWithISODefault(item)
		bag, _ := toProps(item)
		fields := prepareCalendarFields(calendar, bag,
			[]string{"year", "month", "monthCode", "day"},
			[]string{"hour", "minute", "second", "millisecond", "microsecond", "nanosecond"},
			nil, false)
		overflow := getTemporalOverflowOption(getOptionsObject(options))
		dt := interpretTemporalDateTimeFields(calendar, fields, overflow)
		d, t = dt.isoDate, dt.time
	} else {
		parsed := parseISODateTime(requireString(item))
		if parsed.z {
			throwRangeError("Z designator not supported for PlainDateTime")
		}
		t = parsed.time
		rejectDateTime(parsed.year, parsed.month, parsed.day,
			t.hour, t.minute, t.second, t.millisecond, t.microsecond, t.nanosecond)
		calendar = "iso8601"
		if parsed.hasCalendar {
			calendar = parsed.calendar
		}
		calendar = canonicalizeCalendar(calendar)
		getTemporalOverflowOption(getOptionsObject(options))
		d = isoDate{year: parsed.year, month: parsed.month, day: parsed.day}
	}
	return createTemporalDateTime(combineISODateAndTimeRecord(d, t), calendar)
}

func toTemporalDuration(item any) *Duration {
	if d, ok := item.(*Duration); ok {
		return newDurationRecord(d.years, d.months, d.weeks, d.days, d.hours, d.minutes,
			d.seconds, d.milliseconds, d.microseconds, d.nanoseconds)
	}
	if !isObject(item) {
		parsed := parseTemporalDurationStringRaw(requireString(item))
		return newDurationRecord(parsed.years, parsed.months, parsed.weeks, parsed.days,
			parsed.hours, parsed.minutes, parsed.seconds,
			parsed.milliseconds, parsed.microseconds, parsed.nanoseconds)
	}
	bag, _ := toProps(item)
	partial := toTemporalPartialDurationRecord(bag)
	get := func(name string) float64 {
		if v, ok := partial[name]; ok {
			return v
		}
		return 0
	}
	return newDurationRecord(get("years"), get("months"), get("weeks"), get("days"),
		get("hours"), get("minutes"), get("seconds"),
		get("milliseconds"), get("microseconds"), get("nanoseconds"))
}

// toTemporalPartialDurationRecord implements ToTemporalPartialDurationRecord.
func toTemporalPartialDurationRecord(bag props) map[string]float64 {
	result := map[string]float64{}
	any := false
	for _, property := range durationFields {
		value, present := bag[property]
		if present && value != nil {
			any = true
			result[property] = toIntegerIfIntegral(value)
		}
	}
	if !any {
		throwTypeError("invalid duration-like")
	}
	return result
}

func toTemporalInstant(itemParam any) *Instant {
	var item any = itemParam
	if isObject(itemParam) {
		switch v := itemParam.(type) {
		case *Instant:
			return createTemporalInstant(v.epochNanoseconds)
		case *ZonedDateTime:
			return createTemporalInstant(v.epochNanoseconds)
		}
		item = toPrimitiveRequireString(itemParam)
	}
	parsed := parseTemporalInstantString(requireString(item))
	assert(parsed.hasTime, "Instant string must include a time")
	t := parsed.time

	offsetNanoseconds := 0.0
	if !parsed.z {
		offsetNanoseconds = parseDateTimeUTCOffset(parsed.offset)
	}
	balanced := balanceISODateTime(parsed.year, parsed.month, parsed.day,
		t.hour, t.minute, t.second, t.millisecond, t.microsecond, t.nanosecond-int(offsetNanoseconds))
	checkISODaysRange(balanced.isoDate)
	epochNanoseconds := getUTCEpochNanoseconds(balanced)
	return createTemporalInstant(epochNanoseconds)
}

func toTemporalMonthDay(item any, options any) *PlainMonthDay {
	if isObject(item) {
		if v, ok := item.(*PlainMonthDay); ok {
			getTemporalOverflowOption(getOptionsObject(options))
			return createTemporalMonthDay(v.isoDate, v.calendar)
		}
		var calendar string
		switch v := item.(type) {
		case *PlainDate:
			calendar = v.calendar
		case *PlainDateTime:
			calendar = v.calendar
		case *PlainYearMonth:
			calendar = v.calendar
		case *ZonedDateTime:
			calendar = v.calendar
		default:
			bag, _ := toProps(item)
			c, present := bag["calendar"]
			if !present || c == nil {
				calendar = "iso8601"
			} else {
				calendar = toTemporalCalendarIdentifier(c)
			}
		}
		bag, _ := toProps(item)
		fields := prepareCalendarFields(calendar, bag, []string{"year", "month", "monthCode", "day"}, nil, nil, false)
		overflow := getTemporalOverflowOption(getOptionsObject(options))
		d := calendarMonthDayFromFields(calendar, fields, overflow)
		return createTemporalMonthDay(d, calendar)
	}

	parsed := parseTemporalMonthDayString(requireString(item))
	calendar := "iso8601"
	if parsed.hasCalendar {
		calendar = parsed.calendar
	}
	calendar = canonicalizeCalendar(calendar)

	getTemporalOverflowOption(getOptionsObject(options))
	if calendar == "iso8601" {
		const isoCalendarReferenceYear = 1972
		return createTemporalMonthDay(isoDate{year: isoCalendarReferenceYear, month: parsed.month, day: parsed.day}, calendar)
	}
	assert(parsed.hasReferenceYear, "reference year must be present")
	d := isoDate{year: parsed.referenceISOYear, month: parsed.month, day: parsed.day}
	rejectDateRange(d)
	result := isoDateToFields(calendar, d, "month-day")
	d = calendarMonthDayFromFields(calendar, result, "constrain")
	return createTemporalMonthDay(d, calendar)
}

func toTemporalTime(item any, options any) *PlainTime {
	var t timeRecord
	if isObject(item) {
		switch v := item.(type) {
		case *PlainTime:
			getTemporalOverflowOption(getOptionsObject(options))
			return createTemporalTime(v.time)
		case *PlainDateTime:
			getTemporalOverflowOption(getOptionsObject(options))
			return createTemporalTime(v.isoDateTime.time)
		case *ZonedDateTime:
			dt := getISODateTimeFor(v.timeZone, v.epochNanoseconds)
			getTemporalOverflowOption(getOptionsObject(options))
			return createTemporalTime(dt.time)
		}
		bag, _ := toProps(item)
		record := toTemporalTimeRecord(bag, false)
		overflow := getTemporalOverflowOption(getOptionsObject(options))
		t = regulateTime(record.hour, record.minute, record.second,
			record.millisecond, record.microsecond, record.nanosecond, overflow)
	} else {
		parsed := parseTemporalTimeString(requireString(item))
		t = parsed.time
		getTemporalOverflowOption(getOptionsObject(options))
	}
	return createTemporalTime(t)
}

func toTimeRecordOrMidnight(item any) timeRecord {
	if item == nil {
		return midnightTimeRecord()
	}
	return toTemporalTime(item, nil).time
}

func toTemporalYearMonth(item any, options any) *PlainYearMonth {
	if isObject(item) {
		if v, ok := item.(*PlainYearMonth); ok {
			getTemporalOverflowOption(getOptionsObject(options))
			return createTemporalYearMonth(v.isoDate, v.calendar)
		}
		calendar := getTemporalCalendarIdentifierWithISODefault(item)
		bag, _ := toProps(item)
		fields := prepareCalendarFields(calendar, bag, []string{"year", "month", "monthCode"}, nil, nil, false)
		overflow := getTemporalOverflowOption(getOptionsObject(options))
		d := calendarYearMonthFromFields(calendar, fields, overflow)
		return createTemporalYearMonth(d, calendar)
	}

	parsed := parseTemporalYearMonthString(requireString(item))
	calendar := "iso8601"
	if parsed.hasCalendar {
		calendar = parsed.calendar
	}
	calendar = canonicalizeCalendar(calendar)

	getTemporalOverflowOption(getOptionsObject(options))
	d := isoDate{year: parsed.year, month: parsed.month, day: parsed.referenceISODay}
	rejectYearMonthRange(d)
	result := isoDateToFields(calendar, d, "year-month")
	d = calendarYearMonthFromFields(calendar, result, "constrain")
	return createTemporalYearMonth(d, calendar)
}

// interpretISODateTimeOffset implements InterpretISODateTimeOffset.
func interpretISODateTimeOffset(d isoDate, t timeRecord, hasTime bool, offsetBehaviour string,
	offsetNs float64, timeZone string, disambiguation, offsetOpt string, matchMinute bool) *big.Int {
	if !hasTime {
		assert(offsetBehaviour == "wall", "offset cannot be provided in YYYY-MM-DD[Zone] string")
		assert(offsetNs == 0, "offset cannot be provided in YYYY-MM-DD[Zone] string")
		return getStartOfDay(timeZone, d)
	}

	dt := combineISODateAndTimeRecord(d, t)

	if offsetBehaviour == "wall" || offsetOpt == "ignore" {
		return getEpochNanosecondsFor(timeZone, dt, disambiguation)
	}

	if offsetBehaviour == "exact" || offsetOpt == "use" {
		balanced := balanceISODateTime(d.year, d.month, d.day,
			t.hour, t.minute, t.second, t.millisecond, t.microsecond, t.nanosecond-int(offsetNs))
		checkISODaysRange(balanced.isoDate)
		epochNs := getUTCEpochNanoseconds(balanced)
		validateEpochNanoseconds(epochNs)
		return epochNs
	}

	checkISODaysRange(d)
	utcEpochNs := getUTCEpochNanoseconds(dt)

	possibleEpochNs := getPossibleEpochNanoseconds(timeZone, dt)
	for _, candidate := range possibleEpochNs {
		candidateOffset := bigToFloat(new(big.Int).Sub(utcEpochNs, candidate))
		roundedCandidateOffset := roundNumberToIncrement(candidateOffset, 60e9, "halfExpand")
		if candidateOffset == offsetNs || (matchMinute && roundedCandidateOffset == offsetNs) {
			return candidate
		}
	}

	if offsetOpt == "reject" {
		offsetStr := formatUTCOffsetNanoseconds(offsetNs)
		dtStr := isoDateTimeToString(dt, "iso8601", -1, "auto")
		throwRangeError("Offset %s is invalid for %s in %s", offsetStr, dtStr, timeZone)
	}
	return disambiguatePossibleEpochNanoseconds(possibleEpochNs, timeZone, dt, disambiguation)
}

func toTemporalZonedDateTime(item any, options any) *ZonedDateTime {
	var d isoDate
	var t timeRecord
	hasTime := true
	var timeZone, calendar string
	var offset optStr
	matchMinute := false
	hasUTCDesignator := false
	var disambiguation, offsetOpt string

	if isObject(item) {
		if v, ok := item.(*ZonedDateTime); ok {
			resolvedOptions := getOptionsObject(options)
			getTemporalDisambiguationOption(resolvedOptions)
			getTemporalOffsetOption(resolvedOptions, "reject")
			getTemporalOverflowOption(resolvedOptions)
			return createTemporalZonedDateTime(v.epochNanoseconds, v.timeZone, v.calendar)
		}
		calendar = getTemporalCalendarIdentifierWithISODefault(item)
		bag, _ := toProps(item)
		fields := prepareCalendarFields(calendar, bag,
			[]string{"year", "month", "monthCode", "day"},
			[]string{"hour", "minute", "second", "millisecond", "microsecond", "nanosecond", "offset", "timeZone"},
			[]string{"timeZone"}, false)
		offset = fields.offset
		timeZone = fields.timeZone.v
		resolvedOptions := getOptionsObject(options)
		disambiguation = getTemporalDisambiguationOption(resolvedOptions)
		offsetOpt = getTemporalOffsetOption(resolvedOptions, "reject")
		overflow := getTemporalOverflowOption(resolvedOptions)
		dt := interpretTemporalDateTimeFields(calendar, fields, overflow)
		d, t = dt.isoDate, dt.time
	} else {
		parsed := parseTemporalZonedDateTimeString(requireString(item))
		timeZone = toTemporalTimeZoneIdentifier(parsed.tzAnnotation)
		if parsed.z {
			hasUTCDesignator = true
		}
		calendar = "iso8601"
		if parsed.hasCalendar {
			calendar = parsed.calendar
		}
		calendar = canonicalizeCalendar(calendar)
		matchMinute = true
		if parsed.hasOffset {
			offset = ostr(parsed.offset)
			match := execGroups(reOffsetWithPartsFull, parsed.offset)
			assert(match != nil, "offset string must re-parse")
			if part, ok := match.firstOf("offsetSecondSep", "offsetSecondNoSep"); ok && part != "" {
				matchMinute = false
			}
		}
		resolvedOptions := getOptionsObject(options)
		disambiguation = getTemporalDisambiguationOption(resolvedOptions)
		offsetOpt = getTemporalOffsetOption(resolvedOptions, "reject")
		getTemporalOverflowOption(resolvedOptions)
		d = isoDate{year: parsed.year, month: parsed.month, day: parsed.day}
		t = parsed.time
		hasTime = parsed.hasTime
	}
	offsetBehaviour := "option"
	if hasUTCDesignator {
		offsetBehaviour = "exact"
	} else if !offset.ok {
		offsetBehaviour = "wall"
	}
	offsetNs := 0.0
	if offsetBehaviour == "option" {
		offsetNs = parseDateTimeUTCOffset(offset.v)
	}
	epochNanoseconds := interpretISODateTimeOffset(d, t, hasTime, offsetBehaviour, offsetNs,
		timeZone, disambiguation, offsetOpt, matchMinute)
	return createTemporalZonedDateTime(epochNanoseconds, timeZone, calendar)
}

// ---------------------------------------------------------------------------
// relativeTo
// ---------------------------------------------------------------------------

type relativeToRecord struct {
	plainRelativeTo *PlainDate
	zonedRelativeTo *ZonedDateTime
}

func getTemporalRelativeToOption(options props) relativeToRecord {
	relativeTo, present := options["relativeTo"]
	if !present || relativeTo == nil {
		return relativeToRecord{}
	}

	offsetBehaviour := "option"
	matchMinutes := false
	var d isoDate
	var t timeRecord
	hasTime := true
	var calendar, timeZone string
	var offset optStr

	if isObject(relativeTo) {
		switch v := relativeTo.(type) {
		case *ZonedDateTime:
			return relativeToRecord{zonedRelativeTo: v}
		case *PlainDate:
			return relativeToRecord{plainRelativeTo: v}
		case *PlainDateTime:
			return relativeToRecord{plainRelativeTo: createTemporalDate(v.isoDateTime.isoDate, v.calendar)}
		}
		calendar = getTemporalCalendarIdentifierWithISODefault(relativeTo)
		bag, _ := toProps(relativeTo)
		fields := prepareCalendarFields(calendar, bag,
			[]string{"year", "month", "monthCode", "day"},
			[]string{"hour", "minute", "second", "millisecond", "microsecond", "nanosecond", "offset", "timeZone"},
			nil, false)
		dt := interpretTemporalDateTimeFields(calendar, fields, "constrain")
		d, t = dt.isoDate, dt.time
		offset = fields.offset
		if fields.timeZone.ok {
			timeZone = fields.timeZone.v
		}
		if !offset.ok {
			offsetBehaviour = "wall"
		}
		if !fields.timeZone.ok {
			return relativeToRecord{plainRelativeTo: createTemporalDate(d, calendar)}
		}
	} else {
		parsed := parseISODateTime(requireString(relativeTo))
		d = isoDate{year: parsed.year, month: parsed.month, day: parsed.day}
		t = parsed.time
		hasTime = parsed.hasTime
		if parsed.hasTZAnnotation {
			timeZone = toTemporalTimeZoneIdentifier(parsed.tzAnnotation)
			if parsed.z {
				offsetBehaviour = "exact"
			} else if !parsed.hasOffset {
				offsetBehaviour = "wall"
			}
			matchMinutes = true
			if parsed.hasOffset {
				offset = ostr(parsed.offset)
				match := execGroups(reOffsetWithPartsFull, parsed.offset)
				assert(match != nil, "offset string must re-parse")
				if part, ok := match.firstOf("offsetSecondSep", "offsetSecondNoSep"); ok && part != "" {
					matchMinutes = false
				}
			}
		} else if parsed.z {
			throwRangeError("Z designator not supported for PlainDate relativeTo; either remove the Z or add a bracketed time zone")
		}
		calendar = "iso8601"
		if parsed.hasCalendar {
			calendar = parsed.calendar
		}
		calendar = canonicalizeCalendar(calendar)
		if timeZone == "" {
			return relativeToRecord{plainRelativeTo: createTemporalDate(d, calendar)}
		}
	}
	offsetNs := 0.0
	if offsetBehaviour == "option" {
		offsetNs = parseDateTimeUTCOffset(offset.v)
	}
	epochNanoseconds := interpretISODateTimeOffset(d, t, hasTime, offsetBehaviour, offsetNs,
		timeZone, "compatible", "reject", matchMinutes)
	return relativeToRecord{zonedRelativeTo: createTemporalZonedDateTime(epochNanoseconds, timeZone, calendar)}
}

// ---------------------------------------------------------------------------
// String output
// ---------------------------------------------------------------------------

func temporalInstantToString(instant *Instant, timeZone optStr, precision int) string {
	outputTimeZone := "UTC"
	if timeZone.ok {
		outputTimeZone = timeZone.v
	}
	epochNs := instant.epochNanoseconds
	iso := getISODateTimeFor(outputTimeZone, epochNs)
	dateTimeString := isoDateTimeToString(iso, "iso8601", precision, "never")
	timeZoneString := "Z"
	if timeZone.ok {
		offsetNs := getOffsetNanosecondsFor(outputTimeZone, epochNs)
		timeZoneString = formatDateTimeUTCOffsetRounded(offsetNs)
	}
	return dateTimeString + timeZoneString
}

func temporalDateToString(date *PlainDate, showCalendar string) string {
	return isoDateToString(date.isoDate) + formatCalendarAnnotation(date.calendar, showCalendar)
}

func temporalMonthDayToString(monthDay *PlainMonthDay, showCalendar string) string {
	d := monthDay.isoDate
	resultString := isoDateTimePartString(d.month) + "-" + isoDateTimePartString(d.day)
	calendar := monthDay.calendar
	if showCalendar == "always" || showCalendar == "critical" || calendar != "iso8601" {
		resultString = isoYearString(d.year) + "-" + resultString
	}
	return resultString + formatCalendarAnnotation(calendar, showCalendar)
}

func temporalYearMonthToString(yearMonth *PlainYearMonth, showCalendar string) string {
	d := yearMonth.isoDate
	resultString := isoYearString(d.year) + "-" + isoDateTimePartString(d.month)
	calendar := yearMonth.calendar
	if showCalendar == "always" || showCalendar == "critical" || calendar != "iso8601" {
		resultString += "-" + isoDateTimePartString(d.day)
	}
	return resultString + formatCalendarAnnotation(calendar, showCalendar)
}

type zonedToStringRounding struct {
	unit         string
	increment    float64
	roundingMode string
	present      bool
}

func temporalZonedDateTimeToString(zdt *ZonedDateTime, precision int, showCalendar, showTimeZone, showOffset string, rounding zonedToStringRounding) string {
	epochNs := zdt.epochNanoseconds
	if rounding.present {
		epochNs = roundTemporalInstant(epochNs, rounding.increment, rounding.unit, rounding.roundingMode)
	}

	tz := zdt.timeZone
	offsetNs := getOffsetNanosecondsFor(tz, epochNs)
	iso := getISODateTimeFor(tz, epochNs)
	dateTimeString := isoDateTimeToString(iso, "iso8601", precision, "never")
	if showOffset != "never" {
		dateTimeString += formatDateTimeUTCOffsetRounded(offsetNs)
	}
	if showTimeZone != "never" {
		flag := ""
		if showTimeZone == "critical" {
			flag = "!"
		}
		dateTimeString += "[" + flag + tz + "]"
	}
	dateTimeString += formatCalendarAnnotation(zdt.calendar, showCalendar)
	return dateTimeString
}

func temporalDurationToString(d *Duration, precision int) string {
	years, months, weeks, days := d.years, d.months, d.weeks, d.days
	hours, minutes := d.hours, d.minutes
	sign := durationSign(d)

	datePart := ""
	if years != 0 {
		datePart += formatJSNumber(absFloat(years)) + "Y"
	}
	if months != 0 {
		datePart += formatJSNumber(absFloat(months)) + "M"
	}
	if weeks != 0 {
		datePart += formatJSNumber(absFloat(weeks)) + "W"
	}
	if days != 0 {
		datePart += formatJSNumber(absFloat(days)) + "D"
	}

	timePart := ""
	if hours != 0 {
		timePart += formatJSNumber(absFloat(hours)) + "H"
	}
	if minutes != 0 {
		timePart += formatJSNumber(absFloat(minutes)) + "M"
	}

	secondsDuration := timeDurationFromComponents(0, 0, d.seconds, d.milliseconds, d.microseconds, d.nanoseconds)
	largestUnit := defaultTemporalLargestUnit(d)
	subSecondUnit := largestUnit == "second" || largestUnit == "millisecond" ||
		largestUnit == "microsecond" || largestUnit == "nanosecond"
	if !secondsDuration.isZero() || subSecondUnit || precision != -1 {
		secondsPart := absFloat(secondsDuration.sec())
		subSecondsPart := formatFractionalSeconds(int(absFloat(float64(secondsDuration.subsec()))), precision)
		timePart += formatJSNumber(secondsPart) + subSecondsPart + "S"
	}
	result := "P" + datePart
	if sign < 0 {
		result = "-" + result
	}
	if timePart != "" {
		result = result + "T" + timePart
	}
	return result
}

func absFloat(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
