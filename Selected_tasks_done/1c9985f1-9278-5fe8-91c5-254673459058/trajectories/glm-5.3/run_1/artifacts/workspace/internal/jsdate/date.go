// Copyright (c) 2018 Chris O'Hara <cohara87@gmail.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// Package jsdate implements the date semantics JavaScript needs for the
// validators: the string formats Date.parse accepts, the ISO form
// toISOString prints, and the arithmetic on time values.
//
// The local time zone is UTC in the environments the library is used from,
// so a time without a zone offset is read as UTC, exactly as the reference
// runtime does there.
package jsdate

import (
	"math"
	"strconv"
	"time"
)

// MillisPerDay is the number of milliseconds in a day.
const MillisPerDay = 86400000

// MaxTime is the largest time value a Date can hold, and MinTime the
// smallest.
const (
	MaxTime = 8.64e15
	MinTime = -8.64e15
)

// Parse reads a date string the way Date.parse does. It returns the time
// value in milliseconds since the epoch, or false when the string is not a
// date the runtime accepts.
func Parse(us []uint16) (float64, bool) {
	t, res := parseISO(us)
	if res == isoOK {
		return t, true
	}
	if res == isoFatal {
		return 0, false
	}
	return parseLegacy(us)
}

// ISOString renders a time value the way Date.prototype.toISOString does,
// using the extended year form for years outside 0000-9999.
func ISOString(t float64) string {
	if math.IsNaN(t) {
		return "Invalid Date"
	}
	// Round to the millisecond before taking the date apart, as the runtime
	// does when it stores the time value.
	t = math.Round(t)
	y, mo, d, h, mi, s, ms := Parts(t)
	year := y
	if year < 0 || year > 9999 {
		sign := "+"
		if year < 0 {
			sign = "-"
			year = -year
		}
		return pad(sign, 6, year) + "-" + two(mo) + "-" + two(d) + "T" +
			two(h) + ":" + two(mi) + ":" + two(s) + "." + three(ms) + "Z"
	}
	return pad("", 4, year) + "-" + two(mo) + "-" + two(d) + "T" +
		two(h) + ":" + two(mi) + ":" + two(s) + "." + three(ms) + "Z"
}

// pad renders n as a decimal number zero-padded to width, with an optional
// sign written before the padding.
func pad(sign string, width, n int) string {
	s := strconv.Itoa(n)
	for len(s) < width {
		s = "0" + s
	}
	return sign + s
}

func two(n int) string   { return pad("", 2, n) }
func three(n int) string { return pad("", 3, n) }

// Parts splits a time value into the UTC calendar fields.
func Parts(t float64) (year, month, day, hour, min, sec, ms int) {
	days := int(math.Floor(t / MillisPerDay))
	msInDay := int(t) - days*MillisPerDay
	if msInDay < 0 {
		msInDay += MillisPerDay
		days--
	}
	ms = msInDay % 1000
	secOfDay := msInDay / 1000
	hour = secOfDay / 3600
	min = (secOfDay % 3600) / 60
	sec = secOfDay % 60
	// Days since 1970-01-01 to years since year 0 using the civil algorithm.
	z := days + 719468
	era := z / 146097
	if z < 0 && z%146097 != 0 {
		era--
	}
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y := yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	d := doy - (153*mp+2)/5 + 1
	m := mp + 3
	if mp >= 10 {
		m = mp - 9
		y++
	}
	return y, m, d, hour, min, sec, ms
}

// TimeFromParts builds a time value from UTC calendar fields, allowing the
// fields to be out of range the way the runtime does when it normalises a
// date.
func TimeFromParts(year, month, day, hour, min, sec, ms int) float64 {
	days := daysFromCivil(year, month, 1) - daysFromCivil(1970, 1, 1) + (day - 1)
	return float64(days)*MillisPerDay + float64(hour*3600000+min*60000+sec*1000+ms)
}

// daysFromCivil converts a year, month and day to a day number since
// 1970-01-01, following the algorithm Howard Hinnant published.
func daysFromCivil(y, m, d int) int {
	if m <= 2 {
		y--
	}
	var mp int
	if m > 2 {
		mp = m - 3
	} else {
		mp = m + 9
	}
	era := floorDiv(y, 400)
	yoe := y - era*400
	doy := (153*mp+2)/5 + d - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

func floorDiv(a, b int) int {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

// DaysInMonth reports the number of days in a month.
func DaysInMonth(year, month int) int {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if isLeap(year) {
			return 29
		}
		return 28
	}
	return 0
}

func isLeap(y int) bool {
	return y%4 == 0 && (y%100 != 0 || y%400 == 0)
}

// Now returns the current time value, in milliseconds since the epoch.
func Now() float64 {
	return float64(timeNow().UnixMilli())
}

// NowString renders the current time the way the language's own Date()
// call does: the local form of the date, with the offset and zone name the
// environment gives. The environment runs in UTC.
func NowString() string {
	t := timeNow().UTC()
	return weekdayLong(t.Weekday()) + " " + monthDay(t) + " " + t.Format("2006 15:04:05 GMT+0000 (Coordinated Universal Time)")
}

// DisplayString renders a time value the way the language's own conversion of
// a Date to a string does. The environment runs in UTC.
func DisplayString(t float64) string {
	if math.IsNaN(t) {
		return "Invalid Date"
	}
	tt := time.UnixMilli(int64(math.Round(t))).UTC()
	return weekdayLong(tt.Weekday()) + " " + monthDay(tt) + " " + tt.Format("2006 15:04:05 GMT+0000 (Coordinated Universal Time)")
}

// monthDay renders the month name and day the way the language does.
func monthDay(t time.Time) string {
	names := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	return names[int(t.Month())-1] + " " + two(t.Day())
}

// weekdayLong renders the weekday name the language's own date rendering
// uses.
func weekdayLong(w time.Weekday) string {
	names := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	return names[int(w)][:3]
}

func timeNow() time.Time { return time.Now() }

// WeekdayName returns the weekday name the language's own date rendering
// uses, for a time value in UTC.
func WeekdayName(t float64) string {
	days := int(math.Floor(t / MillisPerDay))
	// 1970-01-01 was a Thursday.
	names := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	d := days % 7
	if d < 0 {
		d += 7
	}
	return names[(d+4)%7]
}
