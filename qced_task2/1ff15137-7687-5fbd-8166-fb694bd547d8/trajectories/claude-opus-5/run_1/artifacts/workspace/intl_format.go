package temporal

import (
	"math/big"
	"strconv"
	"strings"
)

// The locale handling below covers the parts of ECMA-402 that Temporal's
// toLocaleString methods depend on: locale, calendar, numbering system and
// hour cycle resolution, and formatting of the resolved fields. Only the
// Gregorian month, weekday, era and day period names of the supported
// languages are tabulated; see datagen/README.md.

type localeInfo struct {
	// defaultCalendar, defaultNumbering and defaultHourCycle are the values
	// that the runtime resolves for this locale when no option asks for
	// something else.
	defaultCalendar  string
	defaultNumbering string
	defaultHourCycle string
}

// resolveLocale returns the resolved locale tag and the tag used for data
// lookup.
func resolveLocale(locales any, options props) (string, string) {
	requested := requestedLocales(locales)
	var tag string
	for _, candidate := range requested {
		if _, ok := localeDataFor(candidate); ok {
			tag = candidate
			break
		}
	}
	if tag == "" {
		tag = "en-US"
	}
	base, extensions := splitLocaleExtensions(tag)
	resolved := base
	var keys []string
	if calendar, ok := extensions["ca"]; ok {
		keys = append(keys, "ca-"+calendar)
	}
	if hc, ok := extensions["hc"]; ok {
		keys = append(keys, "hc-"+hc)
	}
	if nu, ok := extensions["nu"]; ok {
		keys = append(keys, "nu-"+nu)
	}
	if len(keys) > 0 {
		resolved = base + "-u-" + strings.Join(keys, "-")
	}
	return resolved, base
}

// requestedLocales coerces the locales argument into a list of tags.
func requestedLocales(locales any) []string {
	if locales == nil {
		return nil
	}
	if s, ok := locales.(string); ok {
		return []string{canonicalizeLocaleTag(s)}
	}
	if list, ok := locales.([]string); ok {
		result := make([]string, 0, len(list))
		for _, item := range list {
			result = append(result, canonicalizeLocaleTag(item))
		}
		return result
	}
	if list, ok := locales.([]any); ok {
		result := make([]string, 0, len(list))
		for _, item := range list {
			result = append(result, canonicalizeLocaleTag(toJSString(item)))
		}
		return result
	}
	return []string{canonicalizeLocaleTag(toJSString(locales))}
}

// canonicalizeLocaleTag applies the casing conventions of BCP 47 tags.
func canonicalizeLocaleTag(tag string) string {
	if tag == "" {
		throwRangeError("invalid language tag: %s", tag)
	}
	parts := strings.Split(tag, "-")
	for i, part := range parts {
		switch {
		case i == 0:
			parts[i] = strings.ToLower(part)
		case len(part) == 4 && i == 1:
			parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
		case len(part) == 2 && i <= 2:
			parts[i] = strings.ToUpper(part)
		default:
			parts[i] = strings.ToLower(part)
		}
	}
	return strings.Join(parts, "-")
}

// splitLocaleExtensions separates the Unicode extension keywords from a tag.
func splitLocaleExtensions(tag string) (string, map[string]string) {
	extensions := map[string]string{}
	index := strings.Index(tag, "-u-")
	if index < 0 {
		return tag, extensions
	}
	base := tag[:index]
	rest := strings.Split(tag[index+3:], "-")
	key := ""
	var values []string
	flush := func() {
		if key != "" {
			extensions[key] = strings.Join(values, "-")
		}
	}
	for _, part := range rest {
		if len(part) == 2 {
			flush()
			key = part
			values = nil
		} else {
			values = append(values, part)
		}
	}
	flush()
	return base, extensions
}

func resolveCalendarOption(dataLocale string, options props) string {
	if value, ok := options["calendar"]; ok && value != nil {
		id := toJSString(value)
		if !isWellFormedCalendarIdentifier(id) {
			throwRangeError("invalid calendar: %s", id)
		}
		return canonicalizeCalendarForLocale(id)
	}
	info, _ := localeDataFor(dataLocale)
	return info.defaultCalendar
}

func isWellFormedCalendarIdentifier(id string) bool {
	for _, part := range strings.Split(id, "-") {
		if len(part) < 3 || len(part) > 8 {
			return false
		}
		for i := 0; i < len(part); i++ {
			c := part[i]
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
				return false
			}
		}
	}
	return true
}

// canonicalizeCalendarForLocale maps the calendar aliases that the runtime
// resolves, including the unshipped identifiers that the reference
// implementation substitutes.
func canonicalizeCalendarForLocale(id string) string {
	lower := asciiLowercase(id)
	switch lower {
	case "ethiopic-amete-alem":
		return "ethioaa"
	case "islamicc":
		return "islamic-civil"
	case "gregorian":
		return "gregory"
	case "islamic":
		return "islamic-tbla"
	case "islamic-rgsa":
		return "islamic-umalqura"
	}
	return lower
}

func resolveNumberingSystemOption(dataLocale string, options props) string {
	if value, ok := options["numberingSystem"]; ok && value != nil {
		id := asciiLowercase(toJSString(value))
		if _, known := numberingSystemDigits[id]; !known {
			throwRangeError("invalid numbering system: %s", id)
		}
		return id
	}
	info, _ := localeDataFor(dataLocale)
	return info.defaultNumbering
}

// resolveHourCycle implements the hour12 and hourCycle option interaction.
func resolveHourCycle(dataLocale string, options props) string {
	info, _ := localeDataFor(dataLocale)
	hourCycle := info.defaultHourCycle
	if value, ok := options["hourCycle"]; ok && value != nil {
		hc := toJSString(value)
		switch hc {
		case "h11", "h12", "h23", "h24":
			hourCycle = hc
		default:
			throwRangeError("Value %s out of range for Intl.DateTimeFormat options property hourCycle", hc)
		}
	}
	hour12 := optBool{}
	if value, ok := options["hour12"]; ok && value != nil {
		hour12 = optBool{v: toBoolean(value), ok: true}
		if hour12.v {
			if info.defaultHourCycle == "h11" || info.defaultHourCycle == "h23" {
				hourCycle = "h11"
			} else {
				hourCycle = "h12"
			}
		} else {
			hourCycle = "h23"
		}
	}
	return hourCycle
}

func toBoolean(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case jsNull:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case float64:
		return x != 0 && !isNaN(x)
	case *big.Int:
		return x.Sign() != 0
	}
	return true
}

func isNaN(f float64) bool { return f != f }

// formatParts renders the fields of an instant in the format's locale.
func (f *DateTimeFormat) formatParts(epochNs *big.Int, options props) []Part {
	fields := f.resolveFieldWidths(options)
	calendar := f.calendar
	if calendar == "gregory" {
		calendar = "gregory"
	}
	dt := getISODateTimeFor(f.timeZoneCanonical, epochNs)
	record := calendarImplForID(calendarForFormatting(f.calendar)).isoToDate(dt.isoDate,
		fieldRequest{monthCode: true, dayOfWeek: true})

	if style, ok := fields["dateStyle"]; ok {
		fields = expandDateStyle(fields, style)
	}
	if style, ok := fields["timeStyle"]; ok {
		fields = expandTimeStyle(fields, style)
	}

	var parts []Part
	appendPart := func(typ, value string) {
		parts = append(parts, Part{Type: typ, Value: value})
	}
	appendLiteral := func(value string) {
		if value != "" {
			appendPart("literal", value)
		}
	}

	names := localeNamesFor(f.dataLocale)
	numeric := func(value int, width string) string {
		if width == "2-digit" {
			return f.localizeDigits(toZeroPaddedDecimalString(value, 2))
		}
		return f.localizeDigits(strconv.Itoa(value))
	}

	dateParts := make([]Part, 0, 8)
	if weekday, ok := fields["weekday"]; ok {
		dateParts = append(dateParts, Part{Type: "weekday", Value: names.weekday(record.dayOfWeek, weekday)})
	}
	if month, ok := fields["month"]; ok {
		value := ""
		switch month {
		case "numeric", "2-digit":
			value = numeric(record.month, month)
		default:
			value = names.month(record.month, month)
		}
		dateParts = append(dateParts, Part{Type: "month", Value: value})
	}
	if day, ok := fields["day"]; ok {
		dateParts = append(dateParts, Part{Type: "day", Value: numeric(record.day, day)})
	}
	if year, ok := fields["year"]; ok {
		value := record.year
		if record.eraYear.ok {
			value = int(record.eraYear.v)
		}
		if year == "2-digit" {
			value = ((value % 100) + 100) % 100
			dateParts = append(dateParts, Part{Type: "year", Value: f.localizeDigits(toZeroPaddedDecimalString(value, 2))})
		} else {
			text := strconv.Itoa(value)
			if value < 0 {
				text = strconv.Itoa(-value)
			}
			dateParts = append(dateParts, Part{Type: "year", Value: f.localizeDigits(text)})
		}
	}
	if era, ok := fields["era"]; ok && record.era.ok {
		dateParts = append(dateParts, Part{Type: "era", Value: names.era(record.era.v, era)})
	}

	// Date fields appear in the locale's order.
	order := names.dateFieldOrder()
	ordered := make([]Part, 0, len(dateParts))
	for _, typ := range order {
		for _, part := range dateParts {
			if part.Type == typ {
				ordered = append(ordered, part)
			}
		}
	}
	for i, part := range ordered {
		if i > 0 {
			appendLiteral(names.dateSeparator(ordered[i-1].Type, part.Type, fields))
		}
		appendPart(part.Type, part.Value)
	}

	hourWidth, hasHour := fields["hour"]
	minuteWidth, hasMinute := fields["minute"]
	secondWidth, hasSecond := fields["second"]
	_, hasFraction := fields["fractionalSecondDigits"]
	if hasHour || hasMinute || hasSecond {
		if len(ordered) > 0 {
			appendLiteral(", ")
		}
		hour := dt.time.hour
		dayPeriod := ""
		switch f.hourCycle {
		case "h11":
			dayPeriod = names.dayPeriod(hour)
			hour = hour % 12
		case "h12":
			dayPeriod = names.dayPeriod(hour)
			hour = hour % 12
			if hour == 0 {
				hour = 12
			}
		case "h24":
			if hour == 0 {
				hour = 24
			}
		}
		if hasHour {
			appendPart("hour", numeric(hour, hourWidth))
		}
		if hasMinute {
			if hasHour {
				appendLiteral(":")
			}
			appendPart("minute", numeric(dt.time.minute, minuteWidth))
		}
		if hasSecond {
			if hasHour || hasMinute {
				appendLiteral(":")
			}
			appendPart("second", numeric(dt.time.second, secondWidth))
		}
		if hasFraction {
			digits := int(stringToNumber(fields["fractionalSecondDigits"]))
			fraction := toZeroPaddedDecimalString(dt.time.millisecond, 3)
			if digits <= 3 {
				fraction = fraction[:digits]
			}
			appendLiteral(".")
			appendPart("fractionalSecond", f.localizeDigits(fraction))
		}
		if dayPeriod != "" {
			appendLiteral(" ")
			appendPart("dayPeriod", dayPeriod)
		}
	}

	if style, ok := fields["timeZoneName"]; ok {
		appendLiteral(" ")
		appendPart("timeZoneName", f.timeZoneNameFor(epochNs, style))
	}

	return parts
}

// calendarForFormatting maps a locale calendar identifier to the calendar
// implementation that computes its fields.
func calendarForFormatting(calendar string) string {
	if calendar == "gregory" {
		return "gregory"
	}
	if _, ok := calendarImpls[calendar]; ok {
		return calendar
	}
	return "gregory"
}

func expandDateStyle(fields map[string]string, style string) map[string]string {
	result := map[string]string{}
	for key, value := range fields {
		if key == "dateStyle" {
			continue
		}
		result[key] = value
	}
	switch style {
	case "full":
		result["weekday"] = "long"
		result["year"] = "numeric"
		result["month"] = "long"
		result["day"] = "numeric"
	case "long":
		result["year"] = "numeric"
		result["month"] = "long"
		result["day"] = "numeric"
	case "medium":
		result["year"] = "numeric"
		result["month"] = "short"
		result["day"] = "numeric"
	default:
		result["year"] = "2-digit"
		result["month"] = "numeric"
		result["day"] = "numeric"
	}
	return result
}

func expandTimeStyle(fields map[string]string, style string) map[string]string {
	result := map[string]string{}
	for key, value := range fields {
		if key == "timeStyle" {
			continue
		}
		result[key] = value
	}
	result["hour"] = "numeric"
	result["minute"] = "2-digit"
	if style != "short" {
		result["second"] = "2-digit"
	}
	if style == "full" || style == "long" {
		result["timeZoneName"] = "short"
		if style == "full" {
			result["timeZoneName"] = "long"
		}
	}
	return result
}

// localizeDigits maps ASCII digits to the digits of the numbering system.
func (f *DateTimeFormat) localizeDigits(text string) string {
	digits, ok := numberingSystemDigits[f.numberingSystem]
	if !ok || digits == "" {
		return text
	}
	runes := []rune(digits)
	var b strings.Builder
	for _, c := range text {
		if c >= '0' && c <= '9' {
			b.WriteRune(runes[c-'0'])
		} else {
			b.WriteRune(c)
		}
	}
	return b.String()
}

// timeZoneNameFor renders the time zone in the requested style. Only the
// offset styles are locale-independent; the others fall back to them.
func (f *DateTimeFormat) timeZoneNameFor(epochNs *big.Int, style string) string {
	offsetNs := getOffsetNanosecondsFor(f.timeZoneCanonical, epochNs)
	offsetMinutes := offsetNs / 60e9
	switch style {
	case "shortOffset", "short":
		if offsetMinutes == 0 {
			return "GMT"
		}
		text := formatOffsetTimeZoneIdentifier(offsetMinutes)
		text = strings.TrimSuffix(text, ":00")
		return "GMT" + text
	default:
		if offsetMinutes == 0 {
			return "GMT"
		}
		return "GMT" + formatOffsetTimeZoneIdentifier(offsetMinutes)
	}
}

// formatDurationLocalized implements Duration.prototype.toLocaleString.
func formatDurationLocalized(d *Duration, locales, options any) string {
	// Without Intl.DurationFormat data for the locale, the reference
	// implementation falls back to the ISO 8601 string.
	_ = locales
	_ = options
	return temporalDurationToString(d, -1)
}
