// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpx

import (
	"strconv"
	"strings"
	"time"
)

// Time formats a time the way the original writes a date header.
func Time(t time.Time) string {
	return t.UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
}

// ParseTime parses the three date formats the original accepts for a date
// header: RFC 1123, RFC 850 and the asctime format. The weekday name must match
// the date, and the GMT offset of the first two must be spelled exactly.
func ParseTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 10 {
		return time.Time{}, false
	}
	switch {
	case s[3] == ',' && len(s) >= 29:
		return parseRFC1123(s)
	case len(s) > 5 && s[3] == ',' && s[len(s)-3:] == "GMT":
		return parseRFC850(s)
	default:
		return parseAsctime(s)
	}
}

// weekdays maps the names of the weekdays to their index.
var weekdays = map[string]int{
	"sun": 0, "mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6,
	"sunday": 0, "monday": 1, "tuesday": 2, "wednesday": 3, "thursday": 4,
	"friday": 5, "saturday": 6,
}

// months maps the names of the months to their index.
var months = map[string]int{
	"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6,
	"jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12,
}

// parseRFC1123 parses "Sun, 06 Nov 1994 08:49:37 GMT".
func parseRFC1123(s string) (time.Time, bool) {
	//      01234567890123456789012345678
	//      Sun, 06 Nov 1994 08:49:37 GMT
	if len(s) < 29 || s[3] != ',' || s[4] != ' ' {
		return time.Time{}, false
	}
	wd, ok := weekdays[strings.ToLower(s[:3])]
	if !ok {
		return time.Time{}, false
	}
	day, err := strconv.Atoi(s[5:7])
	if err != nil {
		return time.Time{}, false
	}
	month, ok := months[strings.ToLower(s[8:11])]
	if !ok {
		return time.Time{}, false
	}
	year, err := strconv.Atoi(s[12:16])
	if err != nil {
		return time.Time{}, false
	}
	h, m, sec, ok := parseClock(s[17:25])
	if !ok {
		return time.Time{}, false
	}
	if s[25] != ' ' || s[26:] != "GMT" {
		return time.Time{}, false
	}
	return checkedTime(year, month, day, h, m, sec, wd)
}

// parseRFC850 parses "Sunday, 06-Nov-94 08:49:37 GMT".
func parseRFC850(s string) (time.Time, bool) {
	comma := strings.IndexByte(s, ',')
	if comma <= 0 || s[comma+1] != ' ' {
		return time.Time{}, false
	}
	wd, ok := weekdays[strings.ToLower(s[:comma])]
	if !ok {
		return time.Time{}, false
	}
	rest := s[comma+2:]
	dash := strings.IndexByte(rest, '-')
	if dash < 0 {
		return time.Time{}, false
	}
	day, err := strconv.Atoi(rest[:dash])
	if err != nil {
		return time.Time{}, false
	}
	rest = rest[dash+1:]
	dash = strings.IndexByte(rest, '-')
	if dash < 0 {
		return time.Time{}, false
	}
	month, ok := months[strings.ToLower(rest[:dash])]
	if !ok {
		return time.Time{}, false
	}
	rest = rest[dash+1:]
	space := strings.IndexByte(rest, ' ')
	if space < 0 {
		return time.Time{}, false
	}
	yy, err := strconv.Atoi(rest[:space])
	if err != nil {
		return time.Time{}, false
	}
	year := 1900 + yy
	if yy < 70 {
		year = 2000 + yy
	}
	rest = rest[space+1:]
	if len(rest) < 14 || rest[13:] != "GMT" {
		return time.Time{}, false
	}
	h, m, sec, ok := parseClock(rest[0:8])
	if !ok {
		return time.Time{}, false
	}
	return checkedTime(year, month, day, h, m, sec, wd)
}

// parseAsctime parses "Sun Nov  6 08:49:37 1994".
func parseAsctime(s string) (time.Time, bool) {
	fields := strings.Fields(s)
	if len(fields) != 5 {
		return time.Time{}, false
	}
	wd, ok := weekdays[strings.ToLower(fields[0])]
	if !ok {
		return time.Time{}, false
	}
	month, ok := months[strings.ToLower(fields[1])]
	if !ok {
		return time.Time{}, false
	}
	day, err := strconv.Atoi(fields[2])
	if err != nil {
		return time.Time{}, false
	}
	if len(fields[3]) != 8 {
		return time.Time{}, false
	}
	h, m, sec, ok := parseClock(fields[3])
	if !ok {
		return time.Time{}, false
	}
	year, err := strconv.Atoi(fields[4])
	if err != nil {
		return time.Time{}, false
	}
	return checkedTime(year, month, day, h, m, sec, wd)
}

// parseClock parses "08:49:37".
func parseClock(s string) (h, m, sec int, ok bool) {
	if len(s) != 8 || s[2] != ':' || s[5] != ':' {
		return 0, 0, 0, false
	}
	h, err1 := strconv.Atoi(s[0:2])
	m, err2 := strconv.Atoi(s[3:5])
	sec, err3 := strconv.Atoi(s[6:8])
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, 0, 0, false
	}
	if h > 23 || m > 59 || sec > 59 {
		return 0, 0, 0, false
	}
	return h, m, sec, true
}

// checkedTime builds a time and checks the weekday against the date.
func checkedTime(year, month, day, h, m, sec, wd int) (time.Time, bool) {
	if month < 1 || month > 12 || day < 1 || day > 31 || year < 0 {
		return time.Time{}, false
	}
	t := time.Date(year, time.Month(month), day, h, m, sec, 0, time.UTC)
	if t.Month() != time.Month(month) || t.Day() != day {
		return time.Time{}, false
	}
	if int(t.Weekday()) != wd {
		return time.Time{}, false
	}
	return t, true
}
