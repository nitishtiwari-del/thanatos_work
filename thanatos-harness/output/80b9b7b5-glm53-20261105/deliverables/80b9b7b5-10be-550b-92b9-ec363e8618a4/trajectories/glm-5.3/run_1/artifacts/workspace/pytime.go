package yaml

import (
	"fmt"
	"strings"
)

const microPerSec = 1000000
const microPerDay = 86400000000

func daysInMonth(year, month int) int {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	}
	return 0
}

// pyDateNew is datetime.date(y, m, d).
func pyDateNew(year, month, day int) (*Date, error) {
	if year < 1 || year > 9999 {
		return nil, &PyError{Class: "ValueError",
			Msg: fmt.Sprintf("year %d is out of range", year)}
	}
	if month < 1 || month > 12 {
		return nil, &PyError{Class: "ValueError", Msg: "month must be in 1..12"}
	}
	if day < 1 || day > daysInMonth(year, month) {
		return nil, &PyError{Class: "ValueError", Msg: "day is out of range for month"}
	}
	return &Date{Year: year, Month: month, Day: day}, nil
}

// pyDateTimeNew is datetime.datetime(y, m, d, hh, mm, ss, us, tz).
func pyDateTimeNew(year, month, day, hour, minute, second, microsecond int, tz *Timezone) (*DateTime, error) {
	if year < 1 || year > 9999 {
		return nil, &PyError{Class: "ValueError",
			Msg: fmt.Sprintf("year %d is out of range", year)}
	}
	if month < 1 || month > 12 {
		return nil, &PyError{Class: "ValueError", Msg: "month must be in 1..12"}
	}
	if day < 1 || day > daysInMonth(year, month) {
		return nil, &PyError{Class: "ValueError", Msg: "day is out of range for month"}
	}
	if hour < 0 || hour > 23 {
		return nil, &PyError{Class: "ValueError", Msg: "hour must be in 0..23"}
	}
	if minute < 0 || minute > 59 {
		return nil, &PyError{Class: "ValueError", Msg: "minute must be in 0..59"}
	}
	if second < 0 || second > 59 {
		return nil, &PyError{Class: "ValueError", Msg: "second must be in 0..59"}
	}
	if microsecond < 0 || microsecond > 999999 {
		return nil, &PyError{Class: "ValueError", Msg: "microsecond must be in 0..999999"}
	}
	return &DateTime{Year: year, Month: month, Day: day, Hour: hour, Minute: minute,
		Second: second, Microsecond: microsecond, TZ: tz}, nil
}

// pyTimezoneNew is datetime.timezone(offset).
func pyTimezoneNew(offsetMicros int64) (*Timezone, error) {
	if offsetMicros <= -int64(microPerDay) || offsetMicros >= int64(microPerDay) {
		return nil, &PyError{Class: "ValueError",
			Msg: "offset must be a timedelta strictly between -timedelta(hours=24) " +
				"and timedelta(hours=24)"}
	}
	return &Timezone{OffsetMicroseconds: offsetMicros}, nil
}

// splitTimedelta normalises a microsecond count the way a timedelta stores it.
func splitTimedelta(total int64) (days int, seconds int, microseconds int) {
	days = int(floorDiv(total, microPerDay))
	rem := total - int64(days)*microPerDay
	seconds = int(rem / microPerSec)
	microseconds = int(rem % microPerSec)
	return days, seconds, microseconds
}

func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// pyTimedeltaRepr is repr(timedelta).
func pyTimedeltaRepr(total int64) string {
	days, seconds, microseconds := splitTimedelta(total)
	switch {
	case days != 0 && seconds != 0 && microseconds != 0:
		return fmt.Sprintf("datetime.timedelta(days=%d, seconds=%d, microseconds=%d)",
			days, seconds, microseconds)
	case days == 0 && seconds != 0 && microseconds != 0:
		return fmt.Sprintf("datetime.timedelta(seconds=%d, microseconds=%d)", seconds, microseconds)
	case days != 0 && seconds == 0 && microseconds != 0:
		return fmt.Sprintf("datetime.timedelta(days=%d, microseconds=%d)", days, microseconds)
	case days == 0 && seconds == 0 && microseconds != 0:
		return fmt.Sprintf("datetime.timedelta(microseconds=%d)", microseconds)
	case days != 0 && seconds != 0 && microseconds == 0:
		return fmt.Sprintf("datetime.timedelta(days=%d, seconds=%d)", days, seconds)
	case days == 0 && seconds != 0 && microseconds == 0:
		return fmt.Sprintf("datetime.timedelta(seconds=%d)", seconds)
	case days != 0 && seconds == 0 && microseconds == 0:
		return fmt.Sprintf("datetime.timedelta(days=%d)", days)
	default:
		return "datetime.timedelta(0)"
	}
}

// pyTimezoneRepr is repr(timezone).
func pyTimezoneRepr(tz *Timezone) string {
	if tz.OffsetMicroseconds == 0 {
		return "datetime.timezone.utc"
	}
	return "datetime.timezone(" + pyTimedeltaRepr(tz.OffsetMicroseconds) + ")"
}

// pyDateRepr is repr(date).
func pyDateRepr(d *Date) string {
	return fmt.Sprintf("datetime.date(%d, %d, %d)", d.Year, d.Month, d.Day)
}

// pyDateTimeRepr is repr(datetime).
func pyDateTimeRepr(dt *DateTime) string {
	var b strings.Builder
	fmt.Fprintf(&b, "datetime.datetime(%d, %d, %d, %d", dt.Year, dt.Month, dt.Day, dt.Hour)
	switch {
	case dt.Microsecond != 0:
		fmt.Fprintf(&b, ", %d, %d, %d", dt.Minute, dt.Second, dt.Microsecond)
	case dt.Second != 0:
		fmt.Fprintf(&b, ", %d, %d", dt.Minute, dt.Second)
	case dt.Minute != 0:
		fmt.Fprintf(&b, ", %d", dt.Minute)
	}
	if dt.TZ != nil {
		b.WriteString(", tzinfo=")
		b.WriteString(pyTimezoneRepr(dt.TZ))
	}
	b.WriteString(")")
	return b.String()
}

// pyDateISO is date.isoformat().
func pyDateISO(d *Date) string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

// pyFormatOffset is the offset part datetime.isoformat() writes.
func pyFormatOffset(micros int64) string {
	sign := "+"
	total := micros
	if total < 0 {
		sign = "-"
		total = -total
	}
	days, seconds, microseconds := splitTimedelta(total)
	hh := days*24 + seconds/3600
	mm := (seconds % 3600) / 60
	ss := seconds % 60
	s := fmt.Sprintf("%s%02d:%02d", sign, hh, mm)
	if ss != 0 || microseconds != 0 {
		s += fmt.Sprintf(":%02d", ss)
		if microseconds != 0 {
			s += fmt.Sprintf(".%06d", microseconds)
		}
	}
	return s
}

// pyDateTimeISO is datetime.isoformat(' ').
func pyDateTimeISO(dt *DateTime) string {
	s := fmt.Sprintf("%04d-%02d-%02d %02d:%02d:%02d", dt.Year, dt.Month, dt.Day,
		dt.Hour, dt.Minute, dt.Second)
	if dt.Microsecond != 0 {
		s += fmt.Sprintf(".%06d", dt.Microsecond)
	}
	if dt.TZ != nil {
		s += pyFormatOffset(dt.TZ.OffsetMicroseconds)
	}
	return s
}
