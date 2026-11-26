// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"errors"
	"strings"
	"time"
)

// errBadDate marks a date string that the reference's date parser rejects.
var errBadDate = errors.New("invalid HTTP date")

// parseHTTPDate parses an HTTP date the way the reference does: one of the
// three formats of RFC 7231 (IMF-fixdate, RFC 850 or asctime), with the
// weekday checked against the date and the layout otherwise strict.
func parseHTTPDate(value string) (time.Time, error) {
	value = strings.Trim(value, " \t")
	switch {
	case strings.HasSuffix(value, " GMT"):
		if when, ok := parseIMFDate(value); ok {
			return when, nil
		}
		if when, ok := parseRFC850Date(value); ok {
			return when, nil
		}
	default:
		if when, ok := parseAsctimeDate(value); ok {
			return when, nil
		}
	}
	return time.Time{}, errBadDate
}

var monthNames = map[string]time.Month{
	"Jan": time.January, "Feb": time.February, "Mar": time.March,
	"Apr": time.April, "May": time.May, "Jun": time.June,
	"Jul": time.July, "Aug": time.August, "Sep": time.September,
	"Oct": time.October, "Nov": time.November, "Dec": time.December,
}

// dayNames maps the short weekday names the reference accepts.
var dayNames = map[string]time.Weekday{
	"Sun": time.Sunday, "Mon": time.Monday, "Tue": time.Tuesday,
	"Wed": time.Wednesday, "Thu": time.Thursday, "Fri": time.Friday,
	"Sat": time.Saturday,
}

// longDayNames maps the long weekday names of the RFC 850 format.
var longDayNames = map[string]time.Weekday{
	"Sunday": time.Sunday, "Monday": time.Monday, "Tuesday": time.Tuesday,
	"Wednesday": time.Wednesday, "Thursday": time.Thursday, "Friday": time.Friday,
	"Saturday": time.Saturday,
}

// twoDigits parses a two digit ASCII number.
func twoDigits(s string) (int, bool) {
	if len(s) != 2 || s[0] < '0' || s[0] > '9' || s[1] < '0' || s[1] > '9' {
		return 0, false
	}
	return int(s[0]-'0')*10 + int(s[1]-'0'), true
}

// fourDigits parses a four digit ASCII number.
func fourDigits(s string) (int, bool) {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		n = n*10 + int(s[i]-'0')
	}
	return n, len(s) == 4
}

// buildDate validates the date parts, checks the weekday against the date and
// returns the resulting time.
func buildDate(weekday time.Weekday, day int, month time.Month, year, hour, minute, second int) (time.Time, bool) {
	if day < 1 || hour > 23 || minute > 59 || second > 59 {
		return time.Time{}, false
	}
	when := time.Date(year, month, day, hour, minute, second, 0, time.UTC)
	// A day past the end of the month rolls over; the reference rejects it.
	if when.Month() != month || when.Day() != day {
		return time.Time{}, false
	}
	if when.Weekday() != weekday {
		return time.Time{}, false
	}
	return when, true
}

// parseIMFDate parses "Sun, 06 Nov 1994 08:49:37 GMT".
func parseIMFDate(value string) (time.Time, bool) {
	if len(value) != 29 {
		return time.Time{}, false
	}
	weekday, ok := dayNames[value[0:3]]
	if !ok || value[3] != ',' || value[4] != ' ' || value[7] != ' ' ||
		value[11] != ' ' || value[16] != ' ' || value[19] != ':' ||
		value[22] != ':' || value[25] != ' ' || value[26:] != "GMT" {
		return time.Time{}, false
	}
	day, ok := twoDigits(value[5:7])
	if !ok {
		return time.Time{}, false
	}
	month, ok := monthNames[value[8:11]]
	if !ok {
		return time.Time{}, false
	}
	year, ok := fourDigits(value[12:16])
	if !ok {
		return time.Time{}, false
	}
	hour, ok := twoDigits(value[17:19])
	if !ok {
		return time.Time{}, false
	}
	minute, ok := twoDigits(value[20:22])
	if !ok {
		return time.Time{}, false
	}
	second, ok := twoDigits(value[23:25])
	if !ok {
		return time.Time{}, false
	}
	return buildDate(weekday, day, month, year, hour, minute, second)
}

// parseRFC850Date parses "Sunday, 06-Nov-94 08:49:37 GMT".
func parseRFC850Date(value string) (time.Time, bool) {
	comma := strings.IndexByte(value, ',')
	if comma < 0 || comma+1 >= len(value) || value[comma+1] != ' ' {
		return time.Time{}, false
	}
	weekday, ok := longDayNames[value[:comma]]
	if !ok {
		return time.Time{}, false
	}
	rest := value[comma+2:]
	gmt := strings.Index(rest, " GMT")
	if gmt < 0 || gmt != len(rest)-4 {
		return time.Time{}, false
	}
	parts := strings.Split(rest[:gmt], " ")
	if len(parts) != 2 {
		return time.Time{}, false
	}
	date, clock := parts[0], parts[1]
	fields := strings.Split(date, "-")
	if len(fields) != 3 {
		return time.Time{}, false
	}
	day, ok := twoDigits(fields[0])
	if !ok {
		return time.Time{}, false
	}
	month, ok := monthNames[fields[1]]
	if !ok {
		return time.Time{}, false
	}
	shortYear, ok := twoDigits(fields[2])
	if !ok {
		return time.Time{}, false
	}
	year := 1900 + shortYear
	if shortYear < 70 {
		year = 2000 + shortYear
	}
	hour, minute, second, ok := parseClock(clock)
	if !ok {
		return time.Time{}, false
	}
	return buildDate(weekday, day, month, year, hour, minute, second)
}

// parseAsctimeDate parses "Sun Nov 06 08:49:37 1994".
func parseAsctimeDate(value string) (time.Time, bool) {
	if len(value) != 24 || value[3] != ' ' || value[7] != ' ' ||
		value[10] != ' ' || value[19] != ' ' {
		return time.Time{}, false
	}
	weekday, ok := dayNames[value[0:3]]
	if !ok {
		return time.Time{}, false
	}
	month, ok := monthNames[value[4:7]]
	if !ok {
		return time.Time{}, false
	}
	day, ok := twoDigits(value[8:10])
	if !ok {
		return time.Time{}, false
	}
	hour, minute, second, ok := parseClock(value[11:19])
	if !ok {
		return time.Time{}, false
	}
	year, ok := fourDigits(value[20:24])
	if !ok {
		return time.Time{}, false
	}
	return buildDate(weekday, day, month, year, hour, minute, second)
}

// parseClock parses an "HH:MM:SS" clock.
func parseClock(s string) (hour, minute, second int, ok bool) {
	if len(s) != 8 || s[2] != ':' || s[5] != ':' {
		return 0, 0, 0, false
	}
	hour, ok = twoDigits(s[0:2])
	if !ok {
		return 0, 0, 0, false
	}
	minute, ok = twoDigits(s[3:5])
	if !ok {
		return 0, 0, 0, false
	}
	second, ok = twoDigits(s[6:8])
	if !ok {
		return 0, 0, 0, false
	}
	return hour, minute, second, true
}
