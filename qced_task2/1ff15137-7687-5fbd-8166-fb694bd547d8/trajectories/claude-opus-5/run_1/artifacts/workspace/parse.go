package temporal

import (
	"regexp"
	"strings"
)

// The regular expressions below are ports of lib/regex.ts.
const (
	reOffsetIdentifierNoCapture = `(?:[+-](?:[01][0-9]|2[0-3])(?::?[0-5][0-9])?)`
	reTZComponent               = `[A-Za-z._][A-Za-z._0-9+-]*`
	reTimeZoneID                = `(?:` + reOffsetIdentifierNoCapture + `|(?:` + reTZComponent + `)(?:/(?:` + reTZComponent + `))*)`

	reYearPart  = `(?:[+-]\d{6}|\d{4})`
	reMonthPart = `(?:0[1-9]|1[0-2])`
	reDayPart   = `(?:0[1-9]|[12]\d|3[01])`
	reDateSplit = `(?P<yearpart>` + reYearPart + `)` +
		`(?:-(?P<monthpartSep>` + reMonthPart + `)-` +
		`(?P<daypartSep>` + reDayPart + `)|` +
		`(?P<monthpartNoSep>` + reMonthPart + `)(?P<daypartNoSep>` + reDayPart + `))`

	reHourMinuteSecondNoSep = `(?P<hourNoSep>\d{2})` +
		`(?:(?P<minuteNoSep>\d{2}))?` +
		`(?:(?:(?P<secondNoSep>\d{2}))` +
		`(?:(?:[.,](?P<fractionNoSep>\d{1,9})))?)?`
	reHourMinuteSecondSep = `(?P<hourSep>\d{2})` +
		`(?::(?P<minuteSep>\d{2}))?` +
		`(?::(?:(?P<secondSep>\d{2}))` +
		`(?:(?:[.,](?P<fractionSep>\d{1,9})))?)?`
	reTimeSplit = `(?:(?:` + reHourMinuteSecondSep + `)|(?:` + reHourMinuteSecondNoSep + `))`

	reOptionalMinSecWithSep = `(?::(?P<offsetMinuteSep>[0-5][0-9]))` +
		`(?::(?P<offsetSecondSep>[0-5][0-9])(?:[.,](?P<offsetSubsecondsSep>\d{1,9})?)?)?`
	reOptionalMinSecNoSep = `(?P<offsetMinuteNoSep>[0-5][0-9])` +
		`(?P<offsetSecondNoSep>[0-5][0-9](?:[.,](?P<offsetSubsecondsNoSep>\d{1,9})?)?)?`
	reOptionalMinSec = `(?:` + reOptionalMinSecWithSep + `)|(?:` + reOptionalMinSecNoSep + `)`

	reOffsetWithParts = `^(?P<offsetSign>[+-])(?P<offsetHour>[01][0-9]|2[0-3])(?:` + reOptionalMinSec + `)?$`
	reOffset          = `(?P<offset>(?:[+-])(?:[01][0-9]|2[0-3])(?:` + reOptionalMinSec + `)?)`
	reOffsetPart      = `(?P<z>[zZ])|` + reOffset + `?`

	reOffsetIdentifier = `([+-])([01][0-9]|2[0-3])(?::?([0-5][0-9])?)?`
	reAnnotation       = `\[(!)?([a-z_][a-z0-9_-]*)=([A-Za-z0-9]+(?:-[A-Za-z0-9]+)*)\]`

	// JavaScript's \s character class.
	reJSSpace = `[\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]`

	reNumberWithOptionalFraction = `(\d+)(?:[.,](\d{1,9}))?`
	reDurationDate               = `(?:(\d+)Y)?(?:(\d+)M)?(?:(\d+)W)?(?:(\d+)D)?`
	reDurationTime               = `(?:` + reNumberWithOptionalFraction + `H)?` +
		`(?:` + reNumberWithOptionalFraction + `M)?` +
		`(?:` + reNumberWithOptionalFraction + `S)?`
)

var (
	reZonedDateTime = regexp.MustCompile(`^` + reDateSplit +
		`(?:(?:[tT]|` + reJSSpace + `+)` + reTimeSplit + `(?:` + reOffsetPart + `)?)?` +
		`(?:\[!?(?P<timeZoneID>` + reTimeZoneID + `)\])?` +
		`(?P<annotation>(?:` + reAnnotation + `)*)$`)

	reTime = regexp.MustCompile(`^[tT]?` + reTimeSplit +
		`(?:` + reOffsetPart + `)?` +
		`(?:\[!?((?P<timeZoneID>` + reTimeZoneID + `))\])?` +
		`(?P<annotation>(?:` + reAnnotation + `)*)$`)

	reYearMonth = regexp.MustCompile(`^(` + reYearPart + `)-?(` + reMonthPart + `)` +
		`(?:\[!?` + reTimeZoneID + `\])?((?:` + reAnnotation + `)*)$`)

	reMonthDay = regexp.MustCompile(`^(?:--)?(` + reMonthPart + `)-?(` + reDayPart + `)` +
		`(?:\[!?` + reTimeZoneID + `\])?((?:` + reAnnotation + `)*)$`)

	// The JavaScript pattern uses a negative lookahead to forbid a trailing
	// "T"; because the pattern is anchored, that is equivalent to rejecting
	// strings that end with "T" after the match (see below).
	reDuration = regexp.MustCompile(`(?i)^([+-])?P` + reDurationDate + `(?:T` + reDurationTime + `)?$`)

	reAnnotationG          = regexp.MustCompile(reAnnotation)
	reTimeZoneIdentifier   = regexp.MustCompile(`(?i)^` + reTimeZoneID + `$`)
	reOffsetIdentifierFull = regexp.MustCompile(`^` + reOffsetIdentifier + `$`)
	reOffsetFull           = regexp.MustCompile(`^` + reOffset + `$`)
	reOffsetWithPartsFull  = regexp.MustCompile(reOffsetWithParts)
	reDateTimeInString     = regexp.MustCompile(`[tT ][0-9][0-9]`)
)

// matchGroups returns the named groups of a match, with a flag for each name
// reporting whether the group participated in the match.
type matchGroups struct {
	re     *regexp.Regexp
	values []string
	ok     []bool
}

func execGroups(re *regexp.Regexp, s string) *matchGroups {
	idx := re.FindStringSubmatchIndex(s)
	if idx == nil {
		return nil
	}
	n := re.NumSubexp() + 1
	values := make([]string, n)
	ok := make([]bool, n)
	for i := 0; i < n; i++ {
		if idx[2*i] >= 0 {
			values[i] = s[idx[2*i]:idx[2*i+1]]
			ok[i] = true
		}
	}
	return &matchGroups{re: re, values: values, ok: ok}
}

// get returns the value of a named group, and whether it is present (not
// undefined).
func (m *matchGroups) get(name string) (string, bool) {
	for i, n := range m.re.SubexpNames() {
		if n == name && m.ok[i] {
			return m.values[i], true
		}
	}
	return "", false
}

func (m *matchGroups) has(name string) bool {
	v, ok := m.get(name)
	return ok && v != ""
}

// firstOf returns the first present and non-empty group among the names.
func (m *matchGroups) firstOf(names ...string) (string, bool) {
	for _, name := range names {
		if v, ok := m.get(name); ok {
			return v, true
		}
	}
	return "", false
}

type parsedISODateTime struct {
	year, month, day int
	hasTime          bool
	time             timeRecord
	tzAnnotation     string
	hasTZAnnotation  bool
	offset           string
	hasOffset        bool
	z                bool
	calendar         string
	hasCalendar      bool
}

// processAnnotations implements the annotation handling of ParseISODateTime.
func processAnnotations(annotations string) (string, bool) {
	calendar := ""
	hasCalendar := false
	calendarWasCritical := false
	for _, match := range reAnnotationG.FindAllStringSubmatch(annotations, -1) {
		critical, key, value := match[1], match[2], match[3]
		if key == "u-ca" {
			if !hasCalendar {
				calendar = value
				hasCalendar = true
				calendarWasCritical = critical == "!"
			} else if critical == "!" || calendarWasCritical {
				throwRangeError("Invalid annotations in %s: more than one u-ca present with critical flag", annotations)
			}
		} else if critical == "!" {
			throwRangeError("Unrecognized annotation: !%s=%s", key, value)
		}
	}
	return calendar, hasCalendar
}

func parseISODateTime(isoString string) parsedISODateTime {
	match := execGroups(reZonedDateTime, isoString)
	if match == nil {
		throwRangeError("invalid RFC 9557 string: %s", isoString)
	}
	annotations, _ := match.get("annotation")
	calendar, hasCalendar := processAnnotations(annotations)
	yearString, _ := match.get("yearpart")
	if yearString == "-000000" {
		throwRangeError("invalid RFC 9557 string: %s", isoString)
	}
	year := int(stringToNumber(yearString))
	monthString, _ := match.firstOf("monthpartSep", "monthpartNoSep")
	dayString, _ := match.firstOf("daypartSep", "daypartNoSep")
	month := int(stringToNumber(monthString))
	day := int(stringToNumber(dayString))

	hasTime := match.has("hourSep") || match.has("hourNoSep")
	hasMinute := match.has("minuteSep") || match.has("minuteNoSep")
	hasSecond := match.has("secondSep") || match.has("secondNoSep")
	hasFraction := match.has("fractionSep") || match.has("fractionNoSep")
	if hasFraction && (!hasSecond || (!hasMinute && hasTime)) {
		throwRangeError("invalid RFC 9557 string: %s, only seconds may be fractional", isoString)
	}
	hourString, _ := match.firstOf("hourSep", "hourNoSep")
	minuteString, _ := match.firstOf("minuteSep", "minuteNoSep")
	secondString, _ := match.firstOf("secondSep", "secondNoSep")
	fractionString, _ := match.firstOf("fractionSep", "fractionNoSep")

	hour := parseOptionalInt(hourString)
	minute := parseOptionalInt(minuteString)
	second := parseOptionalInt(secondString)
	if second == 60 {
		second = 59
	}
	fraction := fractionString + "000000000"
	millisecond := int(stringToNumber(fraction[0:3]))
	microsecond := int(stringToNumber(fraction[3:6]))
	nanosecond := int(stringToNumber(fraction[6:9]))

	result := parsedISODateTime{
		year: year, month: month, day: day,
		hasTime:  hasTime,
		calendar: calendar, hasCalendar: hasCalendar,
	}
	if hasTime {
		result.time = timeRecord{hour: hour, minute: minute, second: second,
			millisecond: millisecond, microsecond: microsecond, nanosecond: nanosecond}
	}
	if match.has("z") {
		result.z = true
	} else if v, ok := match.get("offset"); ok {
		result.offset = v
		result.hasOffset = true
	}
	if v, ok := match.get("timeZoneID"); ok {
		result.tzAnnotation = v
		result.hasTZAnnotation = true
	}
	rejectDateTime(year, month, day, hour, minute, second, millisecond, microsecond, nanosecond)
	return result
}

func parseOptionalInt(s string) int {
	if s == "" {
		return 0
	}
	return int(stringToNumber(s))
}

func parseTemporalInstantString(isoString string) parsedISODateTime {
	result := parseISODateTime(isoString)
	if !result.z && !result.hasOffset {
		throwRangeError("Temporal.Instant requires a time zone offset")
	}
	return result
}

func parseTemporalZonedDateTimeString(isoString string) parsedISODateTime {
	result := parseISODateTime(isoString)
	if !result.hasTZAnnotation {
		throwRangeError("Temporal.ZonedDateTime requires a time zone ID in brackets")
	}
	return result
}

type parsedTime struct {
	time        timeRecord
	calendar    string
	hasCalendar bool
}

func parseTemporalTimeString(isoString string) parsedTime {
	var hour, minute, second, millisecond, microsecond, nanosecond int
	var calendar string
	var hasCalendar bool
	match := execGroups(reTime, isoString)
	if match != nil {
		annotations, _ := match.get("annotation")
		calendar, hasCalendar = processAnnotations(annotations)
		hasFraction := match.has("fractionSep") || match.has("fractionNoSep")
		hasSecond := match.has("secondSep") || match.has("secondNoSep")
		hasMinute := match.has("minuteSep") || match.has("minuteNoSep")
		hasHour := match.has("hourSep") || match.has("hourNoSep")
		if hasFraction && (!hasSecond || (!hasMinute && hasHour)) {
			throwRangeError("invalid RFC 9557 string: %s, only seconds may be fractional", isoString)
		}
		hourString, _ := match.firstOf("hourSep", "hourNoSep")
		hour = parseOptionalInt(hourString)
		minuteString, _ := match.firstOf("minuteSep", "minuteNoSep")
		minute = parseOptionalInt(minuteString)
		secondString, _ := match.firstOf("secondSep", "secondNoSep")
		second = parseOptionalInt(secondString)
		if second == 60 {
			second = 59
		}
		fractionString, _ := match.firstOf("fractionSep", "fractionNoSep")
		fraction := fractionString + "000000000"
		millisecond = int(stringToNumber(fraction[0:3]))
		microsecond = int(stringToNumber(fraction[3:6]))
		nanosecond = int(stringToNumber(fraction[6:9]))
		if match.has("z") {
			throwRangeError("Z designator not supported for PlainTime")
		}
	} else {
		parsed := parseISODateTime(isoString)
		calendar, hasCalendar = parsed.calendar, parsed.hasCalendar
		if !parsed.hasTime {
			throwRangeError("time is missing in string: %s", isoString)
		}
		if parsed.z {
			throwRangeError("Z designator not supported for PlainTime")
		}
		t := parsed.time
		hour, minute, second = t.hour, t.minute, t.second
		millisecond, microsecond, nanosecond = t.millisecond, t.microsecond, t.nanosecond
	}
	rejectTime(hour, minute, second, millisecond, microsecond, nanosecond)
	result := parsedTime{
		time:     timeRecord{hour: hour, minute: minute, second: second, millisecond: millisecond, microsecond: microsecond, nanosecond: nanosecond},
		calendar: calendar, hasCalendar: hasCalendar,
	}
	// if it's a date-time string, OK
	if reDateTimeInString.MatchString(isoString) {
		return result
	}
	monthDayOK := func() (ok bool) {
		defer func() {
			if r := recover(); r != nil {
				if _, isErr := r.(*Error); isErr {
					ok = false
					return
				}
				panic(r)
			}
		}()
		md := parseTemporalMonthDayString(isoString)
		rejectISODate(1972, md.month, md.day)
		return true
	}
	yearMonthOK := func() (ok bool) {
		defer func() {
			if r := recover(); r != nil {
				if _, isErr := r.(*Error); isErr {
					ok = false
					return
				}
				panic(r)
			}
		}()
		ym := parseTemporalYearMonthString(isoString)
		rejectISODate(ym.year, ym.month, 1)
		return true
	}
	if monthDayOK() || yearMonthOK() {
		throwRangeError("invalid RFC 9557 time-only string %s; may need a T prefix", isoString)
	}
	return result
}

type parsedYearMonth struct {
	year, month     int
	calendar        string
	hasCalendar     bool
	referenceISODay int
}

func parseTemporalYearMonthString(isoString string) parsedYearMonth {
	match := reYearMonth.FindStringSubmatch(isoString)
	if match != nil {
		calendar, hasCalendar := processAnnotations(match[3])
		yearString := match[1]
		if yearString == "-000000" {
			throwRangeError("invalid RFC 9557 string: %s", isoString)
		}
		if hasCalendar && calendar != "iso8601" {
			throwRangeError("YYYY-MM format is only valid with iso8601 calendar")
		}
		return parsedYearMonth{
			year:            int(stringToNumber(yearString)),
			month:           int(stringToNumber(match[2])),
			calendar:        calendar,
			hasCalendar:     hasCalendar,
			referenceISODay: 1,
		}
	}
	parsed := parseISODateTime(isoString)
	if parsed.z {
		throwRangeError("Z designator not supported for PlainYearMonth")
	}
	return parsedYearMonth{
		year: parsed.year, month: parsed.month,
		calendar: parsed.calendar, hasCalendar: parsed.hasCalendar,
		referenceISODay: parsed.day,
	}
}

type parsedMonthDay struct {
	month, day       int
	calendar         string
	hasCalendar      bool
	referenceISOYear int
	hasReferenceYear bool
}

func parseTemporalMonthDayString(isoString string) parsedMonthDay {
	match := reMonthDay.FindStringSubmatch(isoString)
	if match != nil {
		calendar, hasCalendar := processAnnotations(match[3])
		if hasCalendar && calendar != "iso8601" {
			throwRangeError("MM-DD format is only valid with iso8601 calendar")
		}
		return parsedMonthDay{
			month:       int(stringToNumber(match[1])),
			day:         int(stringToNumber(match[2])),
			calendar:    calendar,
			hasCalendar: hasCalendar,
		}
	}
	parsed := parseISODateTime(isoString)
	if parsed.z {
		throwRangeError("Z designator not supported for PlainMonthDay")
	}
	return parsedMonthDay{
		month: parsed.month, day: parsed.day,
		calendar: parsed.calendar, hasCalendar: parsed.hasCalendar,
		referenceISOYear: parsed.year, hasReferenceYear: true,
	}
}

func throwBadTimeZoneStringError(timeZoneString string) {
	msg := "Invalid time zone"
	if reOffsetFull.MatchString(timeZoneString) {
		msg = "Seconds not allowed in offset time zone"
	}
	throwRangeError("%s: %s", msg, timeZoneString)
}

type parsedTimeZoneIdentifier struct {
	tzName        string
	offsetMinutes float64
	hasOffset     bool
}

func parseTimeZoneIdentifier(identifier string) parsedTimeZoneIdentifier {
	if !reTimeZoneIdentifier.MatchString(identifier) {
		throwBadTimeZoneStringError(identifier)
	}
	if reOffsetIdentifierFull.MatchString(identifier) {
		offsetNanoseconds := parseDateTimeUTCOffset(identifier)
		return parsedTimeZoneIdentifier{offsetMinutes: offsetNanoseconds / 60e9, hasOffset: true}
	}
	return parsedTimeZoneIdentifier{tzName: identifier}
}

type parsedTimeZoneStringRaw struct {
	tzAnnotation    string
	hasTZAnnotation bool
	offset          string
	hasOffset       bool
	z               bool
}

func parseTemporalTimeZoneStringRaw(timeZoneString string) parsedTimeZoneStringRaw {
	if reTimeZoneIdentifier.MatchString(timeZoneString) {
		return parsedTimeZoneStringRaw{tzAnnotation: timeZoneString, hasTZAnnotation: true}
	}
	result, ok := func() (result parsedTimeZoneStringRaw, ok bool) {
		defer func() {
			if r := recover(); r != nil {
				if _, isErr := r.(*Error); isErr {
					ok = false
					return
				}
				panic(r)
			}
		}()
		parsed := parseISODateTime(timeZoneString)
		if parsed.z || parsed.hasTZAnnotation || parsed.hasOffset {
			return parsedTimeZoneStringRaw{
				tzAnnotation: parsed.tzAnnotation, hasTZAnnotation: parsed.hasTZAnnotation,
				offset: parsed.offset, hasOffset: parsed.hasOffset, z: parsed.z,
			}, true
		}
		return parsedTimeZoneStringRaw{}, false
	}()
	if ok {
		return result
	}
	throwBadTimeZoneStringError(timeZoneString)
	return parsedTimeZoneStringRaw{}
}

func parseTemporalTimeZoneString(stringIdent string) parsedTimeZoneIdentifier {
	raw := parseTemporalTimeZoneStringRaw(stringIdent)
	if raw.hasTZAnnotation && raw.tzAnnotation != "" {
		return parseTimeZoneIdentifier(raw.tzAnnotation)
	}
	if raw.z {
		return parseTimeZoneIdentifier("UTC")
	}
	if raw.hasOffset {
		return parseTimeZoneIdentifier(raw.offset)
	}
	assertNotReached("")
	return parsedTimeZoneIdentifier{}
}

// parseDateTimeUTCOffset implements ParseDateTimeUTCOffset.
func parseDateTimeUTCOffset(s string) float64 {
	match := execGroups(reOffsetWithPartsFull, s)
	if match == nil {
		throwRangeError("invalid time zone offset: %s; must match ±HH:MM[:SS.SSSSSSSSS]", s)
	}
	signStr, _ := match.get("offsetSign")
	sign := 1.0
	if signStr == "-" {
		sign = -1
	}
	hourStr, _ := match.get("offsetHour")
	hours := stringToNumber(hourStr)
	minuteStr, _ := match.firstOf("offsetMinuteSep", "offsetMinuteNoSep")
	minutes := 0.0
	if minuteStr != "" {
		minutes = stringToNumber(minuteStr)
	}
	secondStr, _ := match.firstOf("offsetSecondSep", "offsetSecondNoSep")
	seconds := 0.0
	if secondStr != "" {
		// The no-separator group also captures the fraction, which the
		// JavaScript implementation coerces with unary plus (so a comma
		// decimal separator yields NaN).
		seconds = stringToNumber(secondStr)
	}
	subsecondStr, _ := match.firstOf("offsetSubsecondsSep", "offsetSubsecondsNoSep")
	nanoseconds := stringToNumber((subsecondStr + "000000000")[0:9])
	return sign * (((hours*60+minutes)*60+seconds)*1e9 + nanoseconds)
}

type parsedDuration struct {
	years, months, weeks, days              float64
	hours, minutes, seconds                 float64
	milliseconds, microseconds, nanoseconds float64
}

func parseTemporalDurationStringRaw(isoString string) parsedDuration {
	match := reDuration.FindStringSubmatchIndex(isoString)
	if match == nil || strings.HasSuffix(isoString, "T") || strings.HasSuffix(isoString, "t") {
		throwRangeError("invalid duration: %s", isoString)
	}
	n := reDuration.NumSubexp() + 1
	present := make([]bool, n)
	group := make([]string, n)
	for i := 0; i < n; i++ {
		if match[2*i] >= 0 {
			present[i] = true
			group[i] = isoString[match[2*i]:match[2*i+1]]
		}
	}
	allUndefined := true
	for i := 2; i < n; i++ {
		if present[i] {
			allUndefined = false
			break
		}
	}
	if allUndefined {
		throwRangeError("invalid duration: %s", isoString)
	}
	sign := 1.0
	if group[1] == "-" {
		sign = -1
	}
	intOrZero := func(i int) float64 {
		if !present[i] {
			return 0
		}
		return toIntegerWithTruncation(group[i]) * sign
	}
	years := intOrZero(2)
	months := intOrZero(3)
	weeks := intOrZero(4)
	days := intOrZero(5)
	hours := intOrZero(6)
	fHours, hasFHours := group[7], present[7]
	minutesStr, hasMinutes := group[8], present[8]
	fMinutes, hasFMinutes := group[9], present[9]
	secondsStr, hasSeconds := group[10], present[10]
	fSeconds, hasFSeconds := group[11], present[11]

	minutes := 0.0
	seconds := 0.0
	excessNanoseconds := 0.0

	if hasFHours {
		if hasMinutes || hasFMinutes || hasSeconds || hasFSeconds {
			throwRangeError("only the smallest unit can be fractional")
		}
		excessNanoseconds = toIntegerWithTruncation((fHours + "000000000")[0:9]) * 3600 * sign
	} else {
		if hasMinutes {
			minutes = toIntegerWithTruncation(minutesStr) * sign
		}
		if hasFMinutes {
			if hasSeconds || hasFSeconds {
				throwRangeError("only the smallest unit can be fractional")
			}
			excessNanoseconds = toIntegerWithTruncation((fMinutes + "000000000")[0:9]) * 60 * sign
		} else {
			if hasSeconds {
				seconds = toIntegerWithTruncation(secondsStr) * sign
			}
			if hasFSeconds {
				excessNanoseconds = toIntegerWithTruncation((fSeconds + "000000000")[0:9]) * sign
			}
		}
	}

	nanoseconds := jsMod(excessNanoseconds, 1000)
	microseconds := jsMod(jsTrunc(excessNanoseconds/1000), 1000)
	milliseconds := jsMod(jsTrunc(excessNanoseconds/1e6), 1000)
	seconds += jsMod(jsTrunc(excessNanoseconds/1e9), 60)
	minutes += jsTrunc(excessNanoseconds / 60e9)

	rejectDuration(years, months, weeks, days, hours, minutes, seconds, milliseconds, microseconds, nanoseconds)
	return parsedDuration{
		years: years, months: months, weeks: weeks, days: days,
		hours: hours, minutes: minutes, seconds: seconds,
		milliseconds: milliseconds, microseconds: microseconds, nanoseconds: nanoseconds,
	}
}
