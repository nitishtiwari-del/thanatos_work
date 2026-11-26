package jsonata

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// defaultPresentationModifiers are the default pictures for the date/time
// components that have no picture of their own.
var defaultPresentationModifiers = map[string]string{
	"Y": "1", "M": "1", "D": "1", "d": "1", "F": "n", "W": "1", "w": "1", "X": "1",
	"x": "1", "H": "1", "h": "1", "P": "n", "m": "01", "s": "01", "f": "1",
	"Z": "01:01", "z": "01:01", "C": "n", "E": "n",
}

// dateTimePart is a part of an analysed date/time picture: a literal, or a
// variable marker.
type dateTimePart struct {
	typ           string
	value         string
	component     string
	presentation1 string
	presentation2 string
	ordinal       bool
	names         string
	width         *widthModifier
	integerFormat *integerFormat
	n             int
}

// widthModifier is the width modifier of a date/time picture marker.
type widthModifier struct {
	min *int
	max *int
}

// markerWhitespace matches the whitespace within a variable marker.
var markerWhitespace = regexp.MustCompile(`\s+`)

// analyseDateTimePicture analyses a date/time picture string.
func analyseDateTimePicture(picture string) ([]dateTimePart, error) {
	var spec []dateTimePart
	addLiteral := func(start, end int) {
		if end > start {
			literal := picture[start:end]
			// replace any doubled ]] with single ]
			literal = strings.ReplaceAll(literal, "]]", "]")
			spec = append(spec, dateTimePart{typ: "literal", value: literal})
		}
	}
	start := 0
	pos := 0
	for pos < len(picture) {
		if picture[pos] == '[' {
			// check it's not a doubled [[
			if pos+1 < len(picture) && picture[pos+1] == '[' {
				// a literal [
				addLiteral(start, pos)
				spec = append(spec, dateTimePart{typ: "literal", value: "["})
				pos += 2
				start = pos
				continue
			}
			// start of variable marker
			addLiteral(start, pos)
			start = pos
			// search forward to the closing ]
			closing := strings.IndexByte(picture[start:], ']')
			if closing == -1 {
				// error - no closing bracket
				return nil, newError("D3135")
			}
			pos += closing
			marker := picture[start+1 : pos]
			// whitespace within a variable marker is ignored
			marker = markerWhitespace.ReplaceAllString(marker, "")
			def := dateTimePart{typ: "marker", component: marker[:1]}
			var presMod string
			if comma := strings.LastIndex(marker, ","); comma != -1 {
				// the width modifier
				widthMod := marker[comma+1:]
				dash := strings.Index(widthMod, "-")
				var min, max string
				if dash == -1 {
					min = widthMod
				} else {
					min = widthMod[:dash]
					max = widthMod[dash+1:]
				}
				width := &widthModifier{}
				if v, ok := parseWidth(min); ok {
					width.min = v
				}
				if v, ok := parseWidth(max); ok {
					width.max = v
				}
				def.width = width
				presMod = marker[1:comma]
			} else {
				presMod = marker[1:]
			}
			switch {
			case len(presMod) == 1:
				def.presentation1 = presMod
			case len(presMod) > 1:
				lastChar := presMod[len(presMod)-1:]
				if strings.Contains("atco", lastChar) {
					def.presentation2 = lastChar
					if lastChar == "o" {
						def.ordinal = true
					}
					// 'c' means 'cardinal' and is the default (i.e. not
					// 'ordinal'); 'a' & 't' are ignored
					def.presentation1 = presMod[:len(presMod)-1]
				} else {
					def.presentation1 = presMod
				}
			default:
				// no presentation modifier specified - apply the default
				def.presentation1 = defaultPresentationModifiers[def.component]
			}
			if def.presentation1 == "" {
				// unknown component specifier
				err := newError("D3132")
				err.set("value", def.component)
				return nil, err
			}
			if strings.HasPrefix(def.presentation1, "n") {
				def.names = caseLower
			} else if strings.HasPrefix(def.presentation1, "N") {
				if len(def.presentation1) > 1 && def.presentation1[1] == 'n' {
					def.names = caseTitle
				} else {
					def.names = caseUpper
				}
			} else if strings.Contains("YMDdFWwXxHhmsf", def.component) {
				integerPattern := def.presentation1
				if def.presentation2 != "" {
					integerPattern += ";" + def.presentation2
				}
				format, err := analyseIntegerPicture(integerPattern)
				if err != nil {
					return nil, err
				}
				def.integerFormat = format
				if def.width != nil && def.width.min != nil {
					if format.mandatory < *def.width.min {
						format.mandatory = *def.width.min
					}
				}
				if def.component == "Y" {
					// §9.8.4.4 Formatting the Year Component
					def.n = -1
					if def.width != nil && def.width.max != nil {
						def.n = *def.width.max
						format.mandatory = def.n
					} else {
						w := format.mandatory + format.optional
						if w >= 2 {
							def.n = w
						}
					}
				}
				// if the previous part is also an integer with no intervening
				// markup, then its width for parsing must be precisely defined
				if len(spec) > 0 {
					previousPart := spec[len(spec)-1]
					if previousPart.integerFormat != nil {
						previousPart.integerFormat.parseWidth = previousPart.integerFormat.mandatory
					}
				}
			}
			if def.component == "Z" || def.component == "z" {
				format, err := analyseIntegerPicture(def.presentation1)
				if err != nil {
					return nil, err
				}
				def.integerFormat = format
			}
			spec = append(spec, def)
			start = pos + 1
		}
		pos++
	}
	addLiteral(start, len(picture))
	return spec, nil
}

// parseWidth parses the width modifier of a date/time picture marker.
func parseWidth(wm string) (*int, bool) {
	if wm == "" || wm == "*" {
		return nil, false
	}
	n, err := strconv.Atoi(wm)
	if err != nil {
		return nil, false
	}
	return &n, true
}

// days and months hold the names that a date/time picture uses.
var days = []string{"", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
var months = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}

const millisInADay = 1000 * 60 * 60 * 24

// yearMonth identifies a year and a month, for the weeks within them.
type yearMonth struct {
	year  int
	month int
}

func (ym yearMonth) nextMonth() yearMonth {
	if ym.month == 11 {
		return yearMonth{year: ym.year + 1, month: 0}
	}
	return yearMonth{year: ym.year, month: ym.month + 1}
}

func (ym yearMonth) previousMonth() yearMonth {
	if ym.month == 0 {
		return yearMonth{year: ym.year - 1, month: 11}
	}
	return yearMonth{year: ym.year, month: ym.month - 1}
}

func (ym yearMonth) nextYear() yearMonth {
	return yearMonth{year: ym.year + 1, month: ym.month}
}

func (ym yearMonth) previousYear() yearMonth {
	return yearMonth{year: ym.year - 1, month: ym.month}
}

// startOfFirstWeek returns the start of the first week of a year or a month. ISO
// 8601 defines the first week to be the week that contains the first Thursday,
// and the XPath F&O specification extends that to months.
func startOfFirstWeek(ym yearMonth) int64 {
	// millis for the 1st of the month (at 00:00 UTC)
	first := time.Date(ym.year, time.Month(ym.month+1), 1, 0, 0, 0, 0, time.UTC).UnixMilli()
	dayOfJan1 := int(time.UnixMilli(first).UTC().Weekday())
	if dayOfJan1 == 0 {
		dayOfJan1 = 7
	}
	// if the 1st is a Friday, Saturday or Sunday, then add the number of days
	// (in millis) to get the start of week 1
	if dayOfJan1 > 4 {
		return first + int64(8-dayOfJan1)*millisInADay
	}
	return first - int64(dayOfJan1-1)*millisInADay
}

// deltaWeeks returns the number of weeks between two instants.
func deltaWeeks(start, end int64) float64 {
	return float64(end-start)/float64(millisInADay*7) + 1
}

// getDateTimeFragmentValue returns the value of a date/time component of an
// instant, or NaN for every numeric component of an instant that the host
// runtime cannot represent.
func getDateTimeFragmentValue(date time.Time, valid bool, component string) Value {
	if !valid {
		switch component {
		case "P":
			// an hour of NaN is not past noon
			return "am"
		case "C":
			return "ISO"
		}
		return math.NaN()
	}
	return getDateTimeFragment(date, component)
}

// getDateTimeFragment returns the value of a date/time component of an instant.
func getDateTimeFragment(date time.Time, component string) Value {
	var componentValue Value
	switch component {
	case "Y": // year
		componentValue = float64(date.Year())
	case "M": // month in year
		componentValue = float64(int(date.Month()))
	case "D": // day in month
		componentValue = float64(date.Day())
	case "d": // day in year
		today := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC).UnixMilli()
		firstJan := time.Date(date.Year(), time.January, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
		componentValue = float64((today-firstJan)/millisInADay + 1)
	case "F": // day of week
		day := int(date.Weekday())
		if day == 0 {
			// ISO 8601 defines days 1-7: Mon-Sun
			day = 7
		}
		componentValue = float64(day)
	case "W": // week in year
		thisYear := yearMonth{year: date.Year(), month: 0}
		startOfWeek1 := startOfFirstWeek(thisYear)
		today := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC).UnixMilli()
		week := deltaWeeks(startOfWeek1, today)
		if week > 52 {
			// might be the first week of the following year
			if today >= startOfFirstWeek(thisYear.nextYear()) {
				week = 1
			}
		} else if week < 1 {
			// must be the end of the previous year
			week = deltaWeeks(startOfFirstWeek(thisYear.previousYear()), today)
		}
		componentValue = math.Floor(week)
	case "w": // week in month
		thisMonth := yearMonth{year: date.Year(), month: int(date.Month()) - 1}
		startOfWeek1 := startOfFirstWeek(thisMonth)
		today := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC).UnixMilli()
		week := deltaWeeks(startOfWeek1, today)
		if week > 4 {
			// might be the first week of the following month
			if today >= startOfFirstWeek(thisMonth.nextMonth()) {
				week = 1
			}
		} else if week < 1 {
			// must be the end of the previous month
			week = deltaWeeks(startOfFirstWeek(thisMonth.previousMonth()), today)
		}
		componentValue = math.Floor(week)
	case "X": // ISO week-numbering year
		thisYear := yearMonth{year: date.Year(), month: 0}
		startOfISOYear := startOfFirstWeek(thisYear)
		endOfISOYear := startOfFirstWeek(thisYear.nextYear())
		now := date.UnixMilli()
		if now < startOfISOYear {
			componentValue = float64(thisYear.year - 1)
		} else if now >= endOfISOYear {
			componentValue = float64(thisYear.year + 1)
		} else {
			componentValue = float64(thisYear.year)
		}
	case "x": // ISO week-numbering month
		thisMonth := yearMonth{year: date.Year(), month: int(date.Month()) - 1}
		startOfISOMonth := startOfFirstWeek(thisMonth)
		nextMonth := thisMonth.nextMonth()
		endOfISOMonth := startOfFirstWeek(nextMonth)
		now := date.UnixMilli()
		if now < startOfISOMonth {
			componentValue = float64(thisMonth.previousMonth().month + 1)
		} else if now >= endOfISOMonth {
			componentValue = float64(nextMonth.month + 1)
		} else {
			componentValue = float64(thisMonth.month + 1)
		}
	case "H": // hour in day (24 hours)
		componentValue = float64(date.Hour())
	case "h": // hour in half-day (12 hours)
		h := date.Hour() % 12
		if h == 0 {
			h = 12
		}
		componentValue = float64(h)
	case "P": // am/pm marker
		if date.Hour() >= 12 {
			componentValue = "pm"
		} else {
			componentValue = "am"
		}
	case "m": // minute in hour
		componentValue = float64(date.Minute())
	case "s": // second in minute
		componentValue = float64(date.Second())
	case "f": // fractional seconds
		componentValue = float64(date.Nanosecond() / 1e6)
	case "C": // calendar name
		componentValue = "ISO"
	case "E": // era
		componentValue = "ISO"
	}
	return componentValue
}

// iso8601Picture is the picture that formats a timestamp as an ISO 8601
// timestamp.
const iso8601Picture = "[Y0001]-[M01]-[D01]T[H01]:[m01]:[s01].[f001][Z01:01t]"

// formatDateTime formats a timestamp as the XPath fn:format-dateTime
// specification describes, using the given timezone.
func formatDateTime(millis int64, picture Value, timezone Value) (string, error) {
	offsetHours := float64(0)
	offsetMinutes := float64(0)
	if !isUndefined(timezone) {
		// assume for now the format supplied is +hhmm
		offset := jsParseInt(jsToString(timezone))
		offsetHours = math.Floor(offset / 100)
		offsetMinutes = math.Mod(offset, 100)
	}

	var parts []dateTimePart
	if isUndefined(picture) {
		// default to ISO 8601 format
		var err error
		parts, err = analyseDateTimePicture(iso8601Picture)
		if err != nil {
			return "", err
		}
	} else {
		var err error
		parts, err = analyseDateTimePicture(picture.(string))
		if err != nil {
			return "", err
		}
	}

	offsetMillis := (60*offsetHours + offsetMinutes) * 60 * 1000
	// a timezone that does not parse leaves the host runtime with a date that it
	// cannot represent, of which every component is NaN
	valid := !math.IsNaN(offsetMillis)
	var dateTime time.Time
	if valid {
		dateTime = time.UnixMilli(millis + int64(offsetMillis)).UTC()
	}

	var result strings.Builder
	for _, part := range parts {
		if part.typ == "literal" {
			result.WriteString(part.value)
			continue
		}
		componentValue, err := formatComponent(dateTime, valid, part, offsetHours, offsetMinutes)
		if err != nil {
			return "", err
		}
		result.WriteString(componentValue)
	}
	return result.String(), nil
}

// formatComponent formats one date/time component of an instant.
func formatComponent(date time.Time, valid bool, markerSpec dateTimePart, offsetHours, offsetMinutes float64) (string, error) {
	componentValue := getDateTimeFragmentValue(date, valid, markerSpec.component)

	// §9.8.4.3 Formatting Integer-Valued Date/Time Components
	if strings.Contains("YMDdFWwXxHhms", markerSpec.component) {
		if markerSpec.component == "Y" {
			// §9.8.4.4 Formatting the Year Component
			if markerSpec.n != -1 {
				componentValue = math.Mod(componentValue.(float64), math.Pow(10, float64(markerSpec.n)))
			}
		}
		if markerSpec.names != "" {
			if math.IsNaN(componentValue.(float64)) {
				return "", newHostError(errors.New("the component is not a date"))
			}
			switch markerSpec.component {
			case "M", "x":
				componentValue = months[int(componentValue.(float64))-1]
			case "F":
				componentValue = days[int(componentValue.(float64))]
			default:
				// the 'name' modifier can only be applied to months and days
				err := newError("D3133")
				err.set("value", markerSpec.component)
				return "", err
			}
			if markerSpec.names == caseUpper {
				componentValue = strings.ToUpper(componentValue.(string))
			} else if markerSpec.names == caseLower {
				componentValue = strings.ToLower(componentValue.(string))
			}
			if markerSpec.width != nil && markerSpec.width.max != nil && len(componentValue.(string)) > *markerSpec.width.max {
				componentValue = componentValue.(string)[:*markerSpec.width.max]
			}
		} else {
			formatted, err := formatIntegerValue(componentValue.(float64), markerSpec.integerFormat)
			if err != nil {
				return "", err
			}
			componentValue = formatted
		}
	} else if markerSpec.component == "f" {
		// §9.8.4.5 Formatting Fractional Seconds
		formatted, err := formatIntegerValue(componentValue.(float64), markerSpec.integerFormat)
		if err != nil {
			return "", err
		}
		componentValue = formatted
	} else if markerSpec.component == "Z" || markerSpec.component == "z" {
		// §9.8.4.6 Formatting timezones
		offset := offsetHours*100 + offsetMinutes
		if markerSpec.integerFormat.regular {
			formatted, err := formatIntegerValue(float64(offset), markerSpec.integerFormat)
			if err != nil {
				return "", err
			}
			componentValue = formatted
		} else {
			numDigits := markerSpec.integerFormat.mandatory
			if numDigits == 1 || numDigits == 2 {
				formatted, err := formatIntegerValue(float64(offsetHours), markerSpec.integerFormat)
				if err != nil {
					return "", err
				}
				componentValue = formatted
				if offsetMinutes != 0 {
					minutes, err := formatIntegerValue(float64(offsetMinutes), mustAnalyseIntegerPicture("00"))
					if err != nil {
						return "", err
					}
					componentValue = componentValue.(string) + ":" + minutes
				}
			} else if numDigits == 3 || numDigits == 4 {
				formatted, err := formatIntegerValue(float64(offset), markerSpec.integerFormat)
				if err != nil {
					return "", err
				}
				componentValue = formatted
			} else {
				err := newError("D3134")
				err.set("value", float64(numDigits))
				return "", err
			}
		}
		if offset >= 0 {
			componentValue = "+" + componentValue.(string)
		}
		if markerSpec.component == "z" {
			componentValue = "GMT" + componentValue.(string)
		}
		if offset == 0 && markerSpec.presentation2 == "t" {
			componentValue = "Z"
		}
	} else if markerSpec.component == "P" {
		// §9.8.4.7 Formatting Other Components
		// getDateTimeFragment() always returns am/pm lower case so check for
		// upper case here
		if markerSpec.names == caseUpper {
			componentValue = strings.ToUpper(componentValue.(string))
		}
	}
	return jsToString(componentValue), nil
}

// mustAnalyseIntegerPicture analyses a picture that the implementation knows to
// be well formed.
func mustAnalyseIntegerPicture(picture string) *integerFormat {
	format, err := analyseIntegerPicture(picture)
	if err != nil {
		panic(err)
	}
	return format
}

// jsParseInt parses an integer the way the host runtime's parseInt does: a
// string that does not start with a number parses as NaN.
func jsParseInt(s string) float64 {
	s = strings.TrimSpace(s)
	end := 0
	if end < len(s) && (s[end] == '+' || s[end] == '-') {
		end++
	}
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return math.NaN()
	}
	value, err := strconv.ParseInt(s[:end], 10, 64)
	if err != nil {
		return math.NaN()
	}
	return float64(value)
}

// fromMillis implements the $fromMillis function.
func fromMillis(focus *Focus, args []Value) (Value, error) {
	millis := argAt(args, 0)
	if isUndefined(millis) {
		return Undefined{}, nil
	}
	picture := argAt(args, 1)
	timezone := argAt(args, 2)
	return formatDateTime(int64(millis.(float64)), picture, timezone)
}

// dateTimeMatcher matches the strings that a date/time picture accepts.
type dateTimeMatcher struct {
	parts []dateTimeMatchPart
}

// dateTimeMatchPart matches one part of a date/time picture, and parses the
// value that it matched.
type dateTimeMatchPart struct {
	regex     string
	component string
	parse     func(value string) Value
}

// jsParseFloat parses a floating point number.
func jsParseFloat(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

// parseDateTime parses a timestamp as the picture string describes, defaulting
// the components that it does not specify to those of the given instant.
func parseDateTime(timestamp string, picture string, now time.Time) (Value, error) {
	parts, err := analyseDateTimePicture(picture)
	if err != nil {
		return nil, err
	}
	matcher, err := generateDateTimeRegex(parts)
	if err != nil {
		return nil, err
	}
	fullRegex := "^"
	for _, part := range matcher.parts {
		fullRegex += "(" + part.regex + ")"
	}
	fullRegex += "$"
	regex, err := regexp.Compile("(?i)" + fullRegex)
	if err != nil {
		return nil, newHostError(err)
	}
	// the original implementation matches case insensitively
	info := regex.FindStringSubmatch(timestamp)
	if info == nil {
		return Undefined{}, nil
	}
	// validate what we've just parsed - do we have enough information to create
	// a timestamp? The date is specified by one of:
	//    {Y, M, D}    (dateA)
	// or {Y, d}       (dateB)
	// or {Y, x, w, F} (dateC)
	// or {X, W, F}    (dateD)
	// The time is specified by one of:
	//    {H, m, s, f}    (timeA)
	// or {P, h, m, s, f} (timeB)
	// All sets can have an optional Z
	// To create a timestamp (epoch millis) we need both date and time, but we
	// can default missing information:
	// - line up one combination of the above from date, and one from time, most
	//   significant value (MSV) to least significant (LSV)
	// - for the values that have been captured, if there are any gaps between
	//   MSV and LSV, then throw an error
	// - anything right of the LSV should be defaulted to zero
	// - anything left of the MSV should be defaulted to the value of that
	//   component returned by $now()
	//        Y X M x W w d D F P H h m s f Z
	// dateA  1 0 1 0 0 0 0 1 ?
	// dateB  1 0 0 0 0 0 1 0 ?
	// dateC  0 1 0 1 0 1 0 0 1
	// dateD  0 1 0 0 1 0 0 0 1
	// timeA                    0 1 0 1 1 1
	// timeB                    1 0 1 1 1 1
	const (
		dmA = 161 // 10100001
		dmB = 130 // 10000010
		dmC = 84  // 01010100
		dmD = 72  // 01001000
		tmA = 23  // 010111
		tmB = 47  // 101111
	)
	components := NewObject()
	for i := 1; i < len(info); i++ {
		mpart := matcher.parts[i-1]
		if mpart.parse != nil {
			components.Set(mpart.component, mpart.parse(info[i]))
		}
	}
	if components.Len() == 0 {
		// nothing specified
		return Undefined{}, nil
	}

	// create bitmasks based on the above; the date mask is YXMxWwdD
	mask := 0
	for _, part := range []string{"Y", "X", "M", "x", "W", "w", "d", "D"} {
		mask <<= 1
		if components.Has(part) {
			mask++
		}
	}
	isType := func(t int) bool {
		// shouldn't match any 0's, must match at least one 1
		return mask&^t == 0 && mask&t != 0
	}
	dateA := isType(dmA)
	dateB := !dateA && isType(dmB)
	dateC := isType(dmC)
	dateD := !dateC && isType(dmD)

	// the time mask is PHhmsf
	mask = 0
	for _, part := range []string{"P", "H", "h", "m", "s", "f"} {
		mask <<= 1
		if components.Has(part) {
			mask++
		}
	}
	timeA := isType(tmA)
	timeB := !timeA && isType(tmB)

	// there should only be one date type and one time type
	dateComps := "YMD"
	switch {
	case dateB:
		dateComps = "YD"
	case dateC:
		dateComps = "XxwF"
	case dateD:
		dateComps = "XWF"
	}
	timeComps := "Hmsf"
	if timeB {
		timeComps = "Phmsf"
	}
	// the components of the date and the time, most significant first
	var comps []string
	for _, c := range dateComps + timeComps {
		comps = append(comps, string(c))
	}

	// step through the candidate parts from most significant to least
	// significant: default the most significant unspecified parts to the given
	// instant's components, and the least significant unspecified parts to zero;
	// if there are gaps in between the specified parts, throw an error
	startSpecified := false
	endSpecified := false
	for _, part := range comps {
		if !components.Has(part) {
			if startSpecified {
				// past the specified block - default to zero
				if part == "M" || part == "D" || part == "d" {
					components.Set(part, float64(1))
				} else {
					components.Set(part, float64(0))
				}
				endSpecified = true
			} else {
				// haven't hit the specified block yet, default to the given
				// instant's component
				components.Set(part, getDateTimeFragment(now, part))
			}
			continue
		}
		startSpecified = true
		if endSpecified {
			return nil, newError("D3136")
		}
	}

	// validate and fill in components; the epoch takes a zero-indexed month
	if m := componentNumber(components, "M"); m > 0 {
		components.Set("M", m-1)
	} else {
		components.Set("M", float64(0))
	}
	if dateB {
		// derive the month and day from the day of the year
		firstJan := time.Date(int(componentNumber(components, "Y")), time.January, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
		offsetMillis := (int64(componentNumber(components, "d")) - 1) * 1000 * 60 * 60 * 24
		derivedDate := time.UnixMilli(firstJan + offsetMillis)
		components.Set("M", float64(int(derivedDate.Month())-1))
		components.Set("D", float64(derivedDate.Day()))
	}
	if dateC || dateD {
		// parsing this format (the ISO week date) is not currently supported
		return nil, newError("D3136")
	}
	if timeB {
		// 12hr to 24hr
		h := componentNumber(components, "h")
		if h == 12 {
			components.Set("H", float64(0))
		} else {
			components.Set("H", h)
		}
		if p, ok := components.Get("P"); ok && p == float64(1) {
			components.Set("H", componentNumber(components, "H")+12)
		}
	}

	// the components hold a zero indexed month, as the original's Date.UTC
	// takes; Go's time.Date takes a one indexed month
	millis := time.Date(
		int(componentNumber(components, "Y")),
		time.Month(int(componentNumber(components, "M"))+1),
		int(componentNumber(components, "D")),
		int(componentNumber(components, "H")),
		int(componentNumber(components, "m")),
		int(componentNumber(components, "s")),
		int(componentNumber(components, "f"))*1e6,
		time.UTC,
	).UnixMilli()
	if v, ok := components.Get("Z"); ok {
		// adjust for the timezone
		millis -= int64(v.(float64)) * 60 * 1000
	} else if v, ok := components.Get("z"); ok {
		millis -= int64(v.(float64)) * 60 * 1000
	}
	return float64(millis), nil
}

// componentNumber returns a parsed component as a number.
func componentNumber(components *Object, part string) float64 {
	if v, ok := components.Get(part); ok {
		if n, ok := v.(float64); ok {
			return n
		}
	}
	return 0
}

// generateDateTimeRegex builds the matcher for an analysed date/time picture.
func generateDateTimeRegex(parts []dateTimePart) (*dateTimeMatcher, error) {
	matcher := &dateTimeMatcher{}
	for _, part := range parts {
		res := dateTimeMatchPart{component: part.component}
		switch {
		case part.typ == "literal":
			res.regex = regexp.QuoteMeta(part.value)
		case part.component == "Z" || part.component == "z":
			// a regular format carries a single grouping separator, which
			// separates the hours from the minutes of the offset
			var separator string
			if part.integerFormat.regular {
				separator = part.integerFormat.grouping[0].character
			}
			res.regex = ""
			if part.component == "z" {
				res.regex = "GMT"
			}
			res.regex += `[-+][0-9]+`
			if separator != "" {
				res.regex += separator + "[0-9]+"
			}
			separatorChar := separator
			component := part.component
			res.parse = func(value string) Value {
				if component == "z" {
					value = value[3:] // remove the leading GMT
				}
				var offsetHours, offsetMinutes float64
				if separatorChar != "" {
					index := strings.Index(value, separatorChar)
					offsetHours = jsParseInt(value[:index])
					offsetMinutes = jsParseInt(value[index+1:])
				} else {
					// depends on the number of digits
					numdigits := len(value) - 1
					if numdigits <= 2 {
						offsetHours = jsParseInt(value)
					} else {
						offsetHours = jsParseInt(value[:3])
						offsetMinutes = jsParseInt(value[3:])
					}
				}
				return offsetHours*60 + offsetMinutes
			}
		case part.component == "f":
			res.regex = "[0-9]+"
			res.parse = func(value string) Value {
				// the original takes at most three digits
				digits := value
				if len(digits) > 3 {
					digits = digits[:3]
				}
				return jsParseFloat("0."+digits) * 1000
			}
		case part.integerFormat != nil:
			subMatcher, err := generateIntegerRegex(part.integerFormat)
			if err != nil {
				return nil, err
			}
			res.regex = strings.TrimSuffix(strings.TrimPrefix(subMatcher.regex.String(), "^"), "$")
			sub := subMatcher
			res.parse = func(value string) Value {
				return sub.parse(value)
			}
		default:
			// must be a month or day name
			res.regex = "[a-zA-Z]+"
			lookup := map[string]int{}
			switch part.component {
			case "M", "x":
				// months
				for index, name := range months {
					if part.width != nil && part.width.max != nil {
						lookup[name[:*part.width.max]] = index + 1
					} else {
						lookup[name] = index + 1
					}
				}
			case "F":
				// days
				for index, name := range days {
					if index > 0 {
						if part.width != nil && part.width.max != nil {
							lookup[name[:*part.width.max]] = index
						} else {
							lookup[name] = index
						}
					}
				}
			case "P":
				lookup = map[string]int{"am": 0, "AM": 0, "pm": 1, "PM": 1}
			default:
				// unsupported 'name' option for this component
				err := newError("D3133")
				err.set("value", part.component)
				return nil, err
			}
			res.parse = func(value string) Value {
				return float64(lookup[value])
			}
		}
		res.component = part.component
		matcher.parts = append(matcher.parts, res)
	}
	return matcher, nil
}

// iso8601Regex matches an ISO 8601 formatted timestamp.
var iso8601Regex = regexp.MustCompile(`^\d{4}(-[01]\d)?(-[0-3]\d)?(T[0-2]\d:[0-5]\d:[0-5]\d)?(\.\d+)?([+-][0-2]\d:?[0-5]\d|Z)?$`)

// toMillis implements the $toMillis function.
func toMillis(focus *Focus, args []Value) (Value, error) {
	timestamp := argAt(args, 0)
	if isUndefined(timestamp) {
		return Undefined{}, nil
	}
	picture := argAt(args, 1)
	if isUndefined(picture) {
		if !iso8601Regex.MatchString(timestamp.(string)) {
			err := newError("D3110")
			err.set("value", timestamp)
			return nil, err
		}
		return float64(parseISO8601(timestamp.(string))), nil
	}
	return parseDateTime(timestamp.(string), picture.(string), focus.Env.timestamp)
}

// parseISO8601 parses an ISO 8601 timestamp into milliseconds since the epoch,
// as the host runtime's Date.parse does. A timestamp without a timezone is
// interpreted as local time, which is UTC here.
func parseISO8601(timestamp string) int64 {
	year := 0
	month := time.January
	day := 1
	hour, minute, second, nanos := 0, 0, 0, 0
	rest := timestamp
	readDigits := func(count int) (int, bool) {
		if len(rest) < count {
			return 0, false
		}
		value := 0
		for i := 0; i < count; i++ {
			c := rest[i]
			if c < '0' || c > '9' {
				return 0, false
			}
			value = value*10 + int(c-'0')
		}
		rest = rest[count:]
		return value, true
	}
	expect := func(c byte) bool {
		if len(rest) == 0 || rest[0] != c {
			return false
		}
		rest = rest[1:]
		return true
	}
	var ok bool
	if year, ok = readDigits(4); !ok {
		return 0
	}
	if len(rest) > 0 && rest[0] == '-' {
		rest = rest[1:]
		var m int
		if m, ok = readDigits(2); !ok {
			return 0
		}
		month = time.Month(m)
		if len(rest) > 0 && rest[0] == '-' {
			rest = rest[1:]
			if day, ok = readDigits(2); !ok {
				return 0
			}
		}
	}
	if len(rest) > 0 && (rest[0] == 'T' || rest[0] == 't') {
		rest = rest[1:]
		if hour, ok = readDigits(2); !ok {
			return 0
		}
		if !expect(':') {
			return 0
		}
		if minute, ok = readDigits(2); !ok {
			return 0
		}
		if !expect(':') {
			return 0
		}
		if second, ok = readDigits(2); !ok {
			return 0
		}
		if len(rest) > 0 && rest[0] == '.' {
			rest = rest[1:]
			fraction := 0
			digits := 0
			for len(rest) > 0 && rest[0] >= '0' && rest[0] <= '9' {
				if digits < 9 {
					fraction = fraction*10 + int(rest[0]-'0')
					digits++
				}
				rest = rest[1:]
			}
			for digits < 9 {
				fraction *= 10
				digits++
			}
			nanos = fraction
		}
	}
	offset := int64(0)
	if len(rest) > 0 {
		switch rest[0] {
		case 'Z', 'z':
			rest = rest[1:]
		case '+', '-':
			sign := int64(1)
			if rest[0] == '-' {
				sign = -1
			}
			rest = rest[1:]
			h, ok := readDigits(2)
			if !ok {
				return 0
			}
			m := 0
			if len(rest) > 0 && rest[0] == ':' {
				rest = rest[1:]
				if m, ok = readDigits(2); !ok {
					return 0
				}
			} else if len(rest) >= 2 {
				if m, ok = readDigits(2); !ok {
					return 0
				}
			}
			offset = sign * int64(h*60+m) * 60 * 1000
		}
	}
	if len(rest) > 0 {
		return 0
	}
	t := time.Date(year, month, day, hour, minute, second, nanos, time.UTC)
	return t.UnixMilli() - offset
}
