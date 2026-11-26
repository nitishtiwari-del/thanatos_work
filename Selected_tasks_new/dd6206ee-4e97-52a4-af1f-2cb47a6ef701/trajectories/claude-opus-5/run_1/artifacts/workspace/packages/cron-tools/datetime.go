package crontools

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// isoDate matches the date-time string format of ECMA-262, which is what Date.parse reads.
// A date-only form is UTC; a date-time form without an offset is local time.
var isoDate = regexp.MustCompile(`^([+-]\d{6}|\d{4})(?:-(\d{2})(?:-(\d{2}))?)?` +
	`(?:[T ](\d{2}):(\d{2})(?::(\d{2})(?:\.(\d{1,9}))?)?)?` +
	`(Z|z|[+-]\d{2}:?\d{2})?$`)

// ParseDate reads a date-time string the way Date.parse does, returning milliseconds since
// the epoch. The second result is false for strings Date.parse rejects (NaN).
func ParseDate(text string) (int64, bool) {
	s := strings.TrimSpace(text)
	m := isoDate.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	year, err := strconv.Atoi(strings.TrimPrefix(m[1], "+"))
	if err != nil {
		return 0, false
	}
	month, day := 1, 1
	if m[2] != "" {
		month, _ = strconv.Atoi(m[2])
		if month < 1 || month > 12 {
			return 0, false
		}
	}
	if m[3] != "" {
		day, _ = strconv.Atoi(m[3])
		if day < 1 || day > 31 {
			return 0, false
		}
	}
	hour, minute, second, nanos := 0, 0, 0, 0
	hasTime := m[4] != ""
	if hasTime {
		hour, _ = strconv.Atoi(m[4])
		minute, _ = strconv.Atoi(m[5])
		if m[6] != "" {
			second, _ = strconv.Atoi(m[6])
		}
		if m[7] != "" {
			fraction := (m[7] + "000000000")[:9]
			nanos, _ = strconv.Atoi(fraction)
		}
		if hour > 24 || minute > 59 || second > 59 {
			return 0, false
		}
	}
	zone := m[8]
	loc := time.UTC
	switch {
	case zone == "Z" || zone == "z":
		loc = time.UTC
	case zone != "":
		sign := 1
		if zone[0] == '-' {
			sign = -1
		}
		digits := strings.ReplaceAll(zone[1:], ":", "")
		if len(digits) != 4 {
			return 0, false
		}
		oh, _ := strconv.Atoi(digits[:2])
		om, _ := strconv.Atoi(digits[2:])
		loc = time.FixedZone("", sign*(oh*3600+om*60))
	case hasTime:
		// A date-time without an offset is local time.
		loc = time.Local
	}
	t := time.Date(year, time.Month(month), day, hour, minute, second, nanos, loc)
	return t.UnixMilli(), true
}
