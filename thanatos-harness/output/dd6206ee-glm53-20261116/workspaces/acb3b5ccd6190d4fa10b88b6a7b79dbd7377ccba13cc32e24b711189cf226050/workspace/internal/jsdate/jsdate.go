// Package jsdate reproduces the JavaScript Date methods the servers rely
// on: Date.parse and Date#toISOString.
package jsdate

import (
	"strconv"
	"strings"
	"time"
)

// Parse is V8's Date.parse: a strict ISO 8601 reader first, then a lenient
// keyword parser for the formats Date's other methods produce.
func Parse(s string) (int64, bool) {
	if ms, ok := parseISO(s); ok {
		return ms, true
	}
	return parseLegacy(s)
}

// ToISOString renders an instant like Date#toISOString.
func ToISOString(ms int64) string {
	t := time.UnixMilli(ms).UTC()
	year, month, day := t.Date()
	hour, minute, second := t.Clock()
	prefix := pad4(year)
	if year < 0 || year > 9999 {
		sign := "+"
		y := year
		if year < 0 {
			sign = "-"
			y = -y
		}
		prefix = sign + pad6(y)
	}
	return prefix + "-" + pad2(int(month)) + "-" + pad2(day) + "T" +
		pad2(hour) + ":" + pad2(minute) + ":" + pad2(second) + "." + pad3(t.Nanosecond()/1e6) + "Z"
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

func pad3(n int) string {
	s := strconv.Itoa(n)
	for len(s) < 3 {
		s = "0" + s
	}
	return s
}

func pad4(n int) string {
	s := strconv.Itoa(n)
	for len(s) < 4 {
		s = "0" + s
	}
	return s
}

func pad6(n int) string {
	s := strconv.Itoa(n)
	for len(s) < 6 {
		s = "0" + s
	}
	return s
}

// makeDay is MakeDay plus a time-of-day in milliseconds, normalising
// out-of-range components exactly like ECMAScript's MakeTime.
func makeDay(year, month, day, hour, minute, second, ms int) int64 {
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return t.UnixMilli() + int64(hour)*3600000 + int64(minute)*60000 + int64(second)*1000 + int64(ms)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func digitsAt(s string, i, n int) bool {
	if len(s) < i+n {
		return false
	}
	for k := 0; k < n; k++ {
		if !isDigit(s[i+k]) {
			return false
		}
	}
	return true
}

func number(s string) int {
	n := 0
	for i := 0; i < len(s) && isDigit(s[i]); i++ {
		n = n*10 + int(s[i]-'0')
	}
	return n
}

// parseISO implements V8's ISO 8601 reader: a four-digit year, or a signed
// five- or six-digit one (the sign only sticks for the extended form), month
// and day, then an optional time after T or a space, then Z, ±HH:MM or ±HHMM.
// The whole string must be consumed.
func parseISO(s string) (int64, bool) {
	rest := s
	year := 0
	switch {
	case strings.HasPrefix(rest, "+"), strings.HasPrefix(rest, "-"):
		n := 0
		for n < len(rest[1:]) && isDigit(rest[1+n]) {
			n++
		}
		if n < 4 || n > 6 {
			return 0, false
		}
		year = number(rest[1 : 1+n])
		// "-2026" and "+2026" both denote the year 2026; only the extended
		// five- and six-digit forms carry the sign.
		if n > 4 && rest[0] == '-' {
			year = -year
		}
		rest = rest[1+n:]
	default:
		if !digitsAt(rest, 0, 4) {
			return 0, false
		}
		year = number(rest[:4])
		rest = rest[4:]
	}
	month, day := 1, 1
	if rest == "" {
		return makeDay(year, month, day, 0, 0, 0, 0), true
	}
	if rest[0] != '-' || !digitsAt(rest, 1, 2) {
		return 0, false
	}
	month = number(rest[1:3])
	if month < 1 || month > 12 {
		return 0, false
	}
	rest = rest[3:]
	if rest == "" {
		return makeDay(year, month, day, 0, 0, 0, 0), true
	}
	if rest[0] != '-' || !digitsAt(rest, 1, 2) {
		return 0, false
	}
	day = number(rest[1:3])
	if day < 1 || day > 31 {
		return 0, false
	}
	rest = rest[3:]
	if rest == "" {
		return makeDay(year, month, day, 0, 0, 0, 0), true
	}
	if rest[0] != 'T' && rest[0] != 't' && rest[0] != ' ' {
		return 0, false
	}
	rest = rest[1:]
	if !digitsAt(rest, 0, 2) {
		return 0, false
	}
	hour := number(rest[:2])
	rest = rest[2:]
	if rest[0] != ':' || !digitsAt(rest, 1, 2) {
		return 0, false
	}
	minute := number(rest[1:3])
	rest = rest[3:]
	second, ms := 0, 0
	if strings.HasPrefix(rest, ":") {
		if !digitsAt(rest, 1, 2) {
			return 0, false
		}
		second = number(rest[1:3])
		rest = rest[3:]
		if strings.HasPrefix(rest, ".") {
			n := 0
			for n < len(rest[1:]) && isDigit(rest[1+n]) {
				n++
			}
			if n == 0 {
				return 0, false
			}
			ms = fractionMillis(rest[1 : 1+n])
			rest = rest[1+n:]
		}
	}
	if hour == 24 {
		if minute != 0 || second != 0 || ms != 0 {
			return 0, false
		}
	} else if hour > 23 {
		return 0, false
	}
	if minute > 59 || second > 59 {
		return 0, false
	}
	offset := 0
	if rest != "" {
		switch rest[0] {
		case 'Z', 'z':
			rest = rest[1:]
		case '+', '-':
			sign := 1
			if rest[0] == '-' {
				sign = -1
			}
			rest = rest[1:]
			var oh, om, size int
			switch {
			case len(rest) >= 5 && rest[2] == ':':
				if !digitsAt(rest, 0, 2) || !digitsAt(rest, 3, 2) {
					return 0, false
				}
				oh, om, size = number(rest[:2]), number(rest[3:5]), 5
			case len(rest) >= 4 && digitsAt(rest, 0, 4):
				oh, om, size = number(rest[:2]), number(rest[2:4]), 4
			default:
				return 0, false
			}
			if oh > 23 || om > 59 {
				return 0, false
			}
			offset = sign * (oh*60 + om)
			rest = rest[size:]
		default:
			return 0, false
		}
	}
	if rest != "" {
		return 0, false
	}
	total := makeDay(year, month, day, hour, minute, second, ms)
	return total - int64(offset)*60000, true
}

// fractionMillis turns a fractional-seconds digit run into milliseconds,
// truncating beyond three digits.
func fractionMillis(frac string) int {
	v := 0
	for i := 0; i < len(frac) && i < 3; i++ {
		v = v*10 + int(frac[i]-'0')
	}
	for i := len(frac); i < 3; i++ {
		v *= 10
	}
	return v
}
