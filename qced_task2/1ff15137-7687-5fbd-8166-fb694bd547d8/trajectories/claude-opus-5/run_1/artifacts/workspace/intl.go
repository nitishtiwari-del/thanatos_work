package temporal

import (
	"math/big"
	"sort"
	"strings"
)

// DateTimeFormat is the Intl.DateTimeFormat wrapper that the Temporal types
// use for their toLocaleString methods.
type DateTimeFormat struct {
	locale            string
	dataLocale        string
	calendar          string
	numberingSystem   string
	timeZoneCanonical string
	timeZoneOriginal  string
	hourCycle         string
	hour12            optBool
	options           props
	hasOptions        bool
	required          string
	dateAllowed       bool
	timeAllowed       bool
}

type optBool struct {
	v  bool
	ok bool
}

var dateTimeFormatOptionNames = []string{
	"localeMatcher", "calendar", "numberingSystem", "hour12", "hourCycle", "timeZone",
	"weekday", "era", "year", "month", "day", "dayPeriod", "hour", "minute", "second",
	"fractionalSecondDigits", "timeZoneName", "formatMatcher", "dateStyle", "timeStyle",
}

// NewDateTimeFormat is new Intl.DateTimeFormat(locales, options).
func NewDateTimeFormat(locales, options any) *DateTimeFormat {
	return createDateTimeFormat(locales, options, "any")
}

func newDateTimeFormatFromProps(locales any, options props) *DateTimeFormat {
	return createDateTimeFormatFromProps(locales, options, true, "any")
}

// createDateTimeFormat implements CreateDateTimeFormat.
func createDateTimeFormat(locales, options any, required string) *DateTimeFormat {
	hasOptions := options != nil
	optionProps := props{}
	if hasOptions {
		bag, ok := toProps(options)
		if !ok {
			throwTypeError("Expected object not %s", toJSString(options))
		}
		for _, name := range dateTimeFormatOptionNames {
			if value, present := bag[name]; present {
				optionProps[name] = value
			}
		}
	}
	return createDateTimeFormatFromProps(locales, optionProps, hasOptions, required)
}

func createDateTimeFormatFromProps(locales any, optionProps props, hasOptions bool, required string) *DateTimeFormat {
	f := &DateTimeFormat{options: optionProps, hasOptions: hasOptions, required: required}

	f.locale, f.dataLocale = resolveLocale(locales, optionProps)
	f.calendar = resolveCalendarOption(f.dataLocale, optionProps)
	f.numberingSystem = resolveNumberingSystemOption(f.dataLocale, optionProps)

	timeZoneOption, hasTimeZone := optionProps["timeZone"]
	if !hasTimeZone || timeZoneOption == nil {
		f.timeZoneCanonical = "UTC"
		f.timeZoneOriginal = "UTC"
	} else {
		id := toJSString(timeZoneOption)
		if strings.HasPrefix(id, "\u2212") {
			throwRangeError("Unicode minus (U+2212) is not supported in time zone offsets")
		}
		identifier := toTemporalTimeZoneIdentifier(id)
		f.timeZoneOriginal = identifier
		if isOffsetTimeZoneIdentifier(identifier) {
			f.timeZoneCanonical = identifier
		} else {
			record, ok := getAvailableNamedTimeZoneIdentifier(identifier)
			if !ok {
				throwRangeError("Unrecognized time zone %s", identifier)
			}
			f.timeZoneCanonical = record.primaryIdentifier
		}
	}

	f.hourCycle = resolveHourCycle(f.dataLocale, optionProps)

	dateStyle, hasDateStyle := optionProps["dateStyle"]
	timeStyle, hasTimeStyle := optionProps["timeStyle"]
	hasDateStyle = hasDateStyle && dateStyle != nil
	hasTimeStyle = hasTimeStyle && timeStyle != nil

	f.dateAllowed = true
	f.timeAllowed = true
	if hasDateStyle || hasTimeStyle {
		if hasDateStyle {
			if required == "time" {
				throwTypeError("toLocaleString of Temporal.PlainTime does not support dateStyle option")
			}
		} else {
			f.dateAllowed = false
		}
		if hasTimeStyle {
			if required == "date" {
				throwTypeError("toLocaleString of a Temporal date type does not support timeStyle option")
			}
		} else {
			f.timeAllowed = false
		}
	}
	return f
}

// ResolvedOptions is Intl.DateTimeFormat.prototype.resolvedOptions.
func (f *DateTimeFormat) ResolvedOptions() ResolvedOptions {
	resolved := ResolvedOptions{
		Locale:          f.locale,
		Calendar:        f.calendar,
		NumberingSystem: f.numberingSystem,
		TimeZone:        f.timeZoneOriginal,
	}
	fields := f.resolveFieldWidths(f.options)
	setString := func(dst **string, key string) {
		if v, ok := fields[key]; ok {
			value := v
			*dst = &value
		}
	}
	setString(&resolved.Weekday, "weekday")
	setString(&resolved.Era, "era")
	setString(&resolved.Year, "year")
	setString(&resolved.Month, "month")
	setString(&resolved.Day, "day")
	setString(&resolved.DayPeriod, "dayPeriod")
	setString(&resolved.Hour, "hour")
	setString(&resolved.Minute, "minute")
	setString(&resolved.Second, "second")
	setString(&resolved.TimeZoneName, "timeZoneName")
	setString(&resolved.DateStyle, "dateStyle")
	setString(&resolved.TimeStyle, "timeStyle")
	if v, ok := fields["fractionalSecondDigits"]; ok {
		digits := stringToNumber(v)
		resolved.FractionalSecondDigits = &digits
	}
	if resolved.Hour != nil {
		hourCycle := f.hourCycle
		resolved.HourCycle = &hourCycle
		hour12 := hourCycle == "h11" || hourCycle == "h12"
		if f.hour12.ok {
			hour12 = f.hour12.v
		}
		resolved.Hour12 = &hour12
	}
	return resolved
}

// resolveFieldWidths determines the date and time fields of the format, after
// applying the defaults of the specification.
func (f *DateTimeFormat) resolveFieldWidths(options props) map[string]string {
	fields := map[string]string{}
	stringOption := func(key string, allowed ...string) {
		value, present := options[key]
		if !present || value == nil {
			return
		}
		s := toJSString(value)
		for _, candidate := range allowed {
			if s == candidate {
				fields[key] = s
				return
			}
		}
		throwRangeError("Value %s out of range for %s options property %s", s, "dateTimeFormat", key)
	}
	stringOption("weekday", "narrow", "short", "long")
	stringOption("era", "narrow", "short", "long")
	stringOption("year", "2-digit", "numeric")
	stringOption("month", "2-digit", "numeric", "narrow", "short", "long")
	stringOption("day", "2-digit", "numeric")
	stringOption("dayPeriod", "narrow", "short", "long")
	stringOption("hour", "2-digit", "numeric")
	stringOption("minute", "2-digit", "numeric")
	stringOption("second", "2-digit", "numeric")
	stringOption("timeZoneName", "short", "long", "shortOffset", "longOffset", "shortGeneric", "longGeneric")
	stringOption("dateStyle", "full", "long", "medium", "short")
	stringOption("timeStyle", "full", "long", "medium", "short")
	if value, present := options["fractionalSecondDigits"]; present && value != nil {
		digits := toNumber(value)
		if digits < 1 || digits > 3 {
			throwRangeError("fractionalSecondDigits value is out of range.")
		}
		fields["fractionalSecondDigits"] = formatJSNumber(jsTrunc(digits))
	}

	_, hasDateStyle := fields["dateStyle"]
	_, hasTimeStyle := fields["timeStyle"]
	if hasDateStyle || hasTimeStyle {
		return fields
	}
	anyField := false
	for _, key := range []string{"weekday", "era", "year", "month", "day", "dayPeriod",
		"hour", "minute", "second", "fractionalSecondDigits", "timeZoneName"} {
		if _, ok := fields[key]; ok {
			anyField = true
			break
		}
	}
	if !anyField {
		// The specification's defaults for the "any"/"date" requirement.
		if f.required != "time" {
			fields["year"] = "numeric"
			fields["month"] = "numeric"
			fields["day"] = "numeric"
		}
		if f.required == "time" {
			fields["hour"] = "numeric"
			fields["minute"] = "numeric"
			fields["second"] = "numeric"
		}
	}
	return fields
}

// Format is Intl.DateTimeFormat.prototype.format.
func (f *DateTimeFormat) Format(date any) string {
	parts := f.FormatToParts(date)
	var b strings.Builder
	for _, part := range parts {
		b.WriteString(part.Value)
	}
	return b.String()
}

// FormatToParts is Intl.DateTimeFormat.prototype.formatToParts.
func (f *DateTimeFormat) FormatToParts(date any) []Part {
	epochNs, options := f.extractOverrides(date)
	return f.formatParts(epochNs, options)
}

// FormatRange is Intl.DateTimeFormat.prototype.formatRange.
func (f *DateTimeFormat) FormatRange(a, b any) string {
	parts := f.FormatRangeToParts(a, b)
	var out strings.Builder
	for _, part := range parts {
		out.WriteString(part.Value)
	}
	return out.String()
}

// FormatRangeToParts is Intl.DateTimeFormat.prototype.formatRangeToParts.
func (f *DateTimeFormat) FormatRangeToParts(a, b any) []RangePart {
	if a == nil || b == nil {
		throwTypeError("Intl.DateTimeFormat.formatRange requires two values")
	}
	if isTemporalObject(a) || isTemporalObject(b) {
		if !sameTemporalType(a, b) {
			throwTypeError("Intl.DateTimeFormat.formatRangeToParts accepts two values of the same type")
		}
	}
	nsA, optionsA := f.extractOverrides(a)
	nsB, _ := f.extractOverrides(b)

	partsA := f.formatParts(nsA, optionsA)
	partsB := f.formatParts(nsB, optionsA)
	if nsA.Cmp(nsB) == 0 && partsEqual(partsA, partsB) {
		result := make([]RangePart, 0, len(partsA))
		for _, part := range partsA {
			result = append(result, RangePart{Type: part.Type, Value: part.Value, Source: "shared"})
		}
		return result
	}
	result := make([]RangePart, 0, len(partsA)+len(partsB)+1)
	for _, part := range partsA {
		result = append(result, RangePart{Type: part.Type, Value: part.Value, Source: "startRange"})
	}
	result = append(result, RangePart{Type: "literal", Value: " – ", Source: "shared"})
	for _, part := range partsB {
		result = append(result, RangePart{Type: part.Type, Value: part.Value, Source: "endRange"})
	}
	return result
}

func partsEqual(a, b []Part) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func isTemporalObject(v any) bool {
	switch v.(type) {
	case *PlainDate, *PlainTime, *PlainDateTime, *ZonedDateTime, *PlainYearMonth, *PlainMonthDay, *Instant:
		return true
	}
	return false
}

func sameTemporalType(x, y any) bool {
	if !isTemporalObject(x) || !isTemporalObject(y) {
		return false
	}
	switch x.(type) {
	case *PlainTime:
		_, ok := y.(*PlainTime)
		return ok
	case *PlainDate:
		_, ok := y.(*PlainDate)
		return ok
	case *PlainDateTime:
		_, ok := y.(*PlainDateTime)
		return ok
	case *ZonedDateTime:
		_, ok := y.(*ZonedDateTime)
		return ok
	case *PlainYearMonth:
		_, ok := y.(*PlainYearMonth)
		return ok
	case *PlainMonthDay:
		_, ok := y.(*PlainMonthDay)
		return ok
	case *Instant:
		_, ok := y.(*Instant)
		return ok
	}
	return false
}

// extractOverrides converts the value to format into an instant and the option
// set that applies to its Temporal type.
func (f *DateTimeFormat) extractOverrides(value any) (*big.Int, props) {
	switch v := value.(type) {
	case *PlainTime:
		dt := isoDateTime{isoDate: isoDate{year: 1970, month: 1, day: 1}, time: v.time}
		options := f.timeAmend()
		return getEpochNanosecondsFor(f.timeZoneCanonical, dt, "compatible"), options
	case *PlainYearMonth:
		if v.calendar != f.calendar {
			throwRangeError("cannot format PlainYearMonth with calendar %s in locale with calendar %s",
				v.calendar, f.calendar)
		}
		dt := combineISODateAndTimeRecord(v.isoDate, noonTimeRecord())
		options := f.yearMonthAmend()
		return getEpochNanosecondsFor(f.timeZoneCanonical, dt, "compatible"), options
	case *PlainMonthDay:
		if v.calendar != f.calendar {
			throwRangeError("cannot format PlainMonthDay with calendar %s in locale with calendar %s",
				v.calendar, f.calendar)
		}
		dt := combineISODateAndTimeRecord(v.isoDate, noonTimeRecord())
		options := f.monthDayAmend()
		return getEpochNanosecondsFor(f.timeZoneCanonical, dt, "compatible"), options
	case *PlainDate:
		if v.calendar != "iso8601" && v.calendar != f.calendar {
			throwRangeError("cannot format PlainDate with calendar %s in locale with calendar %s",
				v.calendar, f.calendar)
		}
		dt := combineISODateAndTimeRecord(v.isoDate, noonTimeRecord())
		options := f.dateAmend()
		return getEpochNanosecondsFor(f.timeZoneCanonical, dt, "compatible"), options
	case *PlainDateTime:
		if v.calendar != "iso8601" && v.calendar != f.calendar {
			throwRangeError("cannot format PlainDateTime with calendar %s in locale with calendar %s",
				v.calendar, f.calendar)
		}
		options := f.datetimeAmend()
		return getEpochNanosecondsFor(f.timeZoneCanonical, v.isoDateTime, "compatible"), options
	case *ZonedDateTime:
		throwTypeError("Temporal.ZonedDateTime not supported in DateTimeFormat methods. Use toLocaleString() instead.")
	case *Instant:
		return v.epochNanoseconds, f.instantAmend()
	}
	// A Number is an epoch-milliseconds value, as the built-in accepts.
	ms := toNumber(value)
	return epochMsToNs(jsTrunc(ms)), f.instantAmend()
}

// amend copies the options, replacing or removing the given entries.
func amendOptions(options props, removals []string, additions props) props {
	result := props{}
	for key, value := range options {
		result[key] = value
	}
	for _, key := range removals {
		delete(result, key)
	}
	for key, value := range additions {
		result[key] = value
	}
	return result
}

func (f *DateTimeFormat) hasDateOptions(options props) bool {
	for _, key := range []string{"year", "month", "day", "weekday", "dateStyle"} {
		if _, ok := options[key]; ok {
			return true
		}
	}
	return false
}

func (f *DateTimeFormat) hasTimeOptions(options props) bool {
	for _, key := range []string{"hour", "minute", "second", "timeStyle", "dayPeriod", "fractionalSecondDigits"} {
		if _, ok := options[key]; ok {
			return true
		}
	}
	return false
}

func (f *DateTimeFormat) hasAnyDateTimeOptions(options props) bool {
	return f.hasDateOptions(options) || f.hasTimeOptions(options)
}

func optionKeysText(options props) string {
	keys := make([]string, 0, len(options))
	for key := range options {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

func (f *DateTimeFormat) timeAmend() props {
	if !f.timeAllowed {
		throwTypeError("cannot format PlainTime with only date options")
	}
	options := amendOptions(f.options,
		[]string{"era", "year", "month", "day", "weekday", "timeZoneName", "dateStyle"}, nil)
	if style, ok := options["timeStyle"]; ok && (toJSString(style) == "long" || toJSString(style) == "full") {
		delete(options, "timeStyle")
		options["hour"] = "numeric"
		options["minute"] = "2-digit"
		options["second"] = "2-digit"
	}
	if !f.hasTimeOptions(options) {
		if f.hasAnyDateTimeOptions(f.options) {
			throwTypeError("cannot format Temporal.PlainTime with options [%s]", optionKeysText(f.options))
		}
		options["hour"] = "numeric"
		options["minute"] = "numeric"
		options["second"] = "numeric"
	}
	return options
}

var yearMonthDateStyleHacks = map[string]props{
	"short":  {"year": "2-digit", "month": "numeric"},
	"medium": {"year": "numeric", "month": "short"},
	"long":   {"year": "numeric", "month": "long"},
	"full":   {"year": "numeric", "month": "long"},
}

var monthDayDateStyleHacks = map[string]props{
	"short":  {"month": "numeric", "day": "numeric"},
	"medium": {"month": "short", "day": "numeric"},
	"long":   {"month": "long", "day": "numeric"},
	"full":   {"month": "long", "day": "numeric"},
}

var dateTimeDateStyleHacks = map[string]props{
	"short":  {"year": "numeric", "month": "numeric", "day": "numeric"},
	"medium": {"year": "numeric", "month": "short", "day": "numeric"},
	"long":   {"year": "numeric", "month": "long", "day": "numeric"},
	"full":   {"year": "numeric", "month": "long", "day": "numeric", "weekday": "long"},
}

func (f *DateTimeFormat) yearMonthAmend() props {
	if !f.dateAllowed {
		throwTypeError("cannot format PlainYearMonth with only time options")
	}
	options := amendOptions(f.options,
		[]string{"day", "hour", "minute", "second", "weekday", "dayPeriod", "timeZoneName", "timeStyle"}, nil)
	if style, ok := options["dateStyle"]; ok && style != nil {
		delete(options, "dateStyle")
		for key, value := range yearMonthDateStyleHacks[toJSString(style)] {
			options[key] = value
		}
	}
	_, hasYear := options["year"]
	_, hasMonth := options["month"]
	if !hasYear && !hasMonth {
		if f.hasAnyDateTimeOptions(f.options) {
			throwTypeError("cannot format PlainYearMonth with options [%s]", optionKeysText(f.options))
		}
		options["year"] = "numeric"
		options["month"] = "numeric"
	}
	return options
}

func (f *DateTimeFormat) monthDayAmend() props {
	if !f.dateAllowed {
		throwTypeError("cannot format PlainMonthDay with only time options")
	}
	options := amendOptions(f.options,
		[]string{"era", "year", "hour", "minute", "second", "weekday", "dayPeriod", "timeZoneName", "timeStyle"}, nil)
	if style, ok := options["dateStyle"]; ok && style != nil {
		delete(options, "dateStyle")
		for key, value := range monthDayDateStyleHacks[toJSString(style)] {
			options[key] = value
		}
	}
	_, hasMonth := options["month"]
	_, hasDay := options["day"]
	if !hasMonth && !hasDay {
		if f.hasAnyDateTimeOptions(f.options) {
			throwTypeError("cannot format PlainMonthDay with options [%s]", optionKeysText(f.options))
		}
		options["month"] = "numeric"
		options["day"] = "numeric"
	}
	return options
}

func (f *DateTimeFormat) dateAmend() props {
	if !f.dateAllowed {
		throwTypeError("cannot format PlainDate with only time options")
	}
	options := amendOptions(f.options,
		[]string{"hour", "minute", "second", "dayPeriod", "timeZoneName", "timeStyle"}, nil)
	if !f.hasDateOptions(options) {
		if f.hasAnyDateTimeOptions(f.options) {
			throwTypeError("cannot format PlainDate with options [%s]", optionKeysText(f.options))
		}
		options["year"] = "numeric"
		options["month"] = "numeric"
		options["day"] = "numeric"
	}
	return options
}

func (f *DateTimeFormat) datetimeAmend() props {
	options := amendOptions(f.options, []string{"timeZoneName"}, nil)
	if style, ok := options["timeStyle"]; ok && (toJSString(style) == "long" || toJSString(style) == "full") {
		delete(options, "timeStyle")
		options["hour"] = "numeric"
		options["minute"] = "2-digit"
		options["second"] = "2-digit"
		if dateStyle, ok := options["dateStyle"]; ok && dateStyle != nil {
			for key, value := range dateTimeDateStyleHacks[toJSString(dateStyle)] {
				options[key] = value
			}
			delete(options, "dateStyle")
		}
	}
	if !f.hasTimeOptions(options) && !f.hasDateOptions(options) {
		if f.hasAnyDateTimeOptions(f.options) {
			throwTypeError("cannot format PlainDateTime with options [%s]", optionKeysText(f.options))
		}
		options["year"] = "numeric"
		options["month"] = "numeric"
		options["day"] = "numeric"
		options["hour"] = "numeric"
		options["minute"] = "numeric"
		options["second"] = "numeric"
	}
	return options
}

func (f *DateTimeFormat) instantAmend() props {
	options := f.options
	if !f.hasTimeOptions(options) && !f.hasDateOptions(options) {
		options = amendOptions(options, nil, props{
			"year": "numeric", "month": "numeric", "day": "numeric",
			"hour": "numeric", "minute": "numeric", "second": "numeric",
		})
	}
	return options
}
