package jsonata

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// This file provides the small part of JavaScript's Date behaviour that the
// date and time functions rely on: building a timestamp from UTC components,
// reading those components back, and parsing an ISO 8601 timestamp.

// jsDate holds an instant in time, resolved the way JavaScript resolves the
// components of a Date.
type jsDate struct {
	t time.Time
	// nan marks an invalid date, whose components are all NaN.
	nan bool
}

// nanDate returns an invalid date, the value of new Date(NaN).
func nanDate() jsDate { return jsDate{nan: true} }

// timeDate builds the UTC millis that Date.UTC returns for the given
// components, which JavaScript normalises when they are out of range.
func timeDate(year, month, day, hours, minutes, seconds, millis int) int64 {
	if !isFiniteDate(year, month, day, hours, minutes, seconds, millis) {
		return 0
	}
	return time.Date(year, time.Month(month+1), day, hours, minutes, seconds, millis*int(time.Millisecond), time.UTC).UnixMilli()
}

// isFiniteDate reports whether the components are within the range that Go
// can represent. JavaScript's Date only covers 100 million days either side
// of the epoch, which is wider than this implementation needs.
func isFiniteDate(year, month, day, hours, minutes, seconds, millis int) bool {
	// normalise the month, as JavaScript does
	year += month / 12
	month = month % 12
	_ = month
	// reject dates that Go cannot represent; the range is generous enough for
	// every date that the date functions can produce
	if year < -9999 || year > 9999 {
		return false
	}
	_ = day
	_ = hours
	_ = minutes
	_ = seconds
	_ = millis
	return true
}

// jsDateFromUnix builds a date from seconds and milliseconds.
func jsDateFromUnix(sec, ms int64) jsDate {
	return jsDate{t: time.Unix(sec, ms*int64(time.Millisecond)).UTC()}
}

// Millis returns the epoch millis of the date.
func (d jsDate) Millis() float64 {
	return float64(d.t.UnixMilli())
}

// UTCFullYear returns the year.
func (d jsDate) UTCFullYear() int {
	return d.t.Year()
}

// UTCMonth returns the month, zero indexed as JavaScript reports it.
func (d jsDate) UTCMonth() int {
	return int(d.t.Month()) - 1
}

// UTCDate returns the day of the month.
func (d jsDate) UTCDate() int {
	return d.t.Day()
}

// UTCHours returns the hour.
func (d jsDate) UTCHours() int {
	return d.t.Hour()
}

// UTCMinutes returns the minute.
func (d jsDate) UTCMinutes() int {
	return d.t.Minute()
}

// UTCSeconds returns the second.
func (d jsDate) UTCSeconds() int {
	return d.t.Second()
}

// UTCMilliseconds returns the milliseconds.
func (d jsDate) UTCMilliseconds() int {
	return d.t.Nanosecond() / int(time.Millisecond)
}

// WeekdayIndex returns the day of the week, 0 for Sunday.
func (d jsDate) WeekdayIndex() int {
	return int(d.t.Weekday())
}

// jsDateParse parses an ISO 8601 timestamp the way JavaScript's Date.parse
// does for the strings that the language accepts.
func jsDateParse(timestamp string) float64 {
	// JavaScript's Date.parse accepts a leading and trailing space and a date
	// only, a date and time, or a time only; the date may be year-month-day
	// or the compact forms.
	s := strings.TrimSpace(timestamp)
	var millis int64
	var timeOfDay int64
	var offsetMillis int64
	var datePart, timePart string
	if idx := strings.IndexAny(s, "T"); idx >= 0 {
		datePart = s[:idx]
		timePart = s[idx+1:]
	} else if idx := strings.IndexAny(s, " "); idx >= 0 {
		datePart = s[:idx]
		timePart = strings.TrimSpace(s[idx+1:])
	} else if strings.Contains(s, ":") {
		timePart = s
	} else {
		datePart = s
	}
	year, month, day := 1970, 1, 1
	if datePart != "" {
		// the date may use a minus sign for years before the common era
		negative := false
		d := datePart
		if strings.HasPrefix(d, "-") {
			negative = true
			d = d[1:]
		}
		parts := strings.Split(d, "-")
		y, err := strconv.Atoi(parts[0])
		if err != nil {
			return math.NaN()
		}
		if negative {
			y = -y
		}
		year = y
		if len(parts) > 1 {
			m, err := strconv.Atoi(parts[1])
			if err != nil {
				return math.NaN()
			}
			month = m
		}
		if len(parts) > 2 {
			dd, err := strconv.Atoi(parts[2])
			if err != nil {
				return math.NaN()
			}
			day = dd
		}
	}
	if timePart != "" {
		// the time may carry an offset; the reference implementation's
		// regular expression has already validated the shape
		if idx := strings.IndexAny(timePart, "Zz"); idx >= 0 {
			timePart = timePart[:idx]
		} else if idx := strings.IndexAny(timePart, "+-"); idx > 0 {
			off := timePart[idx:]
			timePart = timePart[:idx]
			offsetMillis = parseOffset(off)
		}
		h, m, sec, ms := 0, 0, 0, 0
		parts := strings.Split(timePart, ":")
		if len(parts) > 0 {
			h = atoiDefault(parts[0], 0)
		}
		if len(parts) > 1 {
			m = atoiDefault(parts[1], 0)
		}
		if len(parts) > 2 {
			secStr := parts[2]
			if idx := strings.Index(secStr, "."); idx >= 0 {
				ms = parseFraction(secStr[idx+1:])
				secStr = secStr[:idx]
			}
			sec = atoiDefault(secStr, 0)
		}
		timeOfDay = timeDate(1970, 0, 1, h, m, sec, ms)
	}
	millis = timeDate(year, month-1, day, 0, 0, 0, 0) + timeOfDay - offsetMillis
	return float64(millis)
}

// parseOffset parses a +hh:mm or +hhmm timezone offset in millis.
func parseOffset(off string) int64 {
	negative := false
	s := off
	if strings.HasPrefix(s, "-") {
		negative = true
		s = s[1:]
	} else {
		s = strings.TrimPrefix(s, "+")
	}
	s = strings.Replace(s, ":", "", 1)
	if len(s) < 2 {
		return 0
	}
	h := atoiDefault(s[:2], 0)
	m := 0
	if len(s) > 2 {
		m = atoiDefault(s[2:], 0)
	}
	total := h*60 + m
	if negative {
		total = -total
	}
	return int64(total) * 60 * 1000
}

// parseFraction parses the fractional part of a second into milliseconds.
func parseFraction(frac string) int {
	if len(frac) > 3 {
		frac = frac[:3]
	}
	for len(frac) < 3 {
		frac += "0"
	}
	return atoiDefault(frac, 0)
}

// atoiDefault parses a decimal integer, returning a default on failure.
func atoiDefault(s string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return n
}
