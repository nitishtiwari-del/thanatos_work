package twig

import (
	"math"
	"strings"
)

// txtWords holds the day and month names locutus' date function uses.
var txtWords = []string{
	"Sun", "Mon", "Tues", "Wednes", "Thurs", "Fri", "Satur",
	"January", "February", "March", "April", "May", "June", "July",
	"August", "September", "October", "November", "December",
}

// phpDate implements the date function of locutus.
func phpDate(format string, date *jsDate) string {
	d := &jsDate{ms: date.ms}
	return formatWithTokens(format, d)
}

func formatWithTokens(format string, d *jsDate) string {
	var b strings.Builder
	for i := 0; i < len(format); {
		// /\\?(.?)/ matches an optional backslash and an optional character,
		// where the character cannot be a line terminator.
		if format[i] == '\\' {
			r, size := decodeWTF8(format, i+1)
			if i+1 < len(format) && !isLineTerminator(r) {
				b.WriteString(format[i+1 : i+1+size])
				i += 1 + size
			} else {
				b.WriteByte('\\')
				i++
			}
			continue
		}
		r, size := decodeWTF8(format, i)
		if isLineTerminator(r) {
			b.WriteString(format[i : i+size])
			i += size
			continue
		}
		if size == 1 {
			if out, ok := dateToken(format[i], d); ok {
				b.WriteString(out)
				i++
				continue
			}
		}
		b.WriteString(format[i : i+size])
		i += size
	}
	return b.String()
}

func isLineTerminator(r rune) bool {
	return r == '\n' || r == '\r' || r == 0x2028 || r == 0x2029
}

func padNum(n float64, c int) string {
	s := numberToString(n)
	for len(s) < c {
		s = "0" + s
	}
	return s
}

// dateToken formats a single date token. The second result reports whether the
// character is a known token.
func dateToken(ch byte, d *jsDate) (string, bool) {
	switch ch {
	case 'd':
		return padNum(d.getDate(), 2), true
	case 'D':
		return utf16Slice(dayName(d), 0, 3), true
	case 'j':
		return numberToString(d.getDate()), true
	case 'l':
		return dayName(d), true
	case 'N':
		w := d.getDay()
		if w == 0 || math.IsNaN(w) {
			return "7", true
		}
		return numberToString(w), true
	case 'S':
		return ordinalSuffix(d.getDate()), true
	case 'w':
		return numberToString(d.getDay()), true
	case 'z':
		a := makeDateValue(d.getFullYear(), d.getMonth(), d.getDate())
		b := makeDateValue(d.getFullYear(), 0, 1)
		return numberToString(jsMathRound((a - b) / 864e5)), true
	case 'W':
		return padNum(isoWeek(d), 2), true
	case 'F':
		return monthName(d), true
	case 'm':
		return padNum(d.getMonth()+1, 2), true
	case 'M':
		return utf16Slice(monthName(d), 0, 3), true
	case 'n':
		return numberToString(d.getMonth() + 1), true
	case 't':
		dt := newDateFromMS(makeDateValue(d.getFullYear(), d.getMonth()+1, 0))
		return numberToString(dt.getDate()), true
	case 'L':
		y := d.getFullYear()
		if (math.Mod(y, 4) == 0 && math.Mod(y, 100) != 0) || math.Mod(y, 400) == 0 {
			return "1", true
		}
		return "0", true
	case 'o':
		n := d.getMonth() + 1
		w := isoWeek(d)
		y := d.getFullYear()
		switch {
		case n == 12 && w < 9:
			return numberToString(y + 1), true
		case n == 1 && w > 9:
			return numberToString(y - 1), true
		}
		return numberToString(y), true
	case 'Y':
		return numberToString(d.getFullYear()), true
	case 'y':
		s := numberToString(d.getFullYear())
		return utf16Slice(s, maxInt(0, utf16Len(s)-2), utf16Len(s)), true
	case 'a':
		if d.getHours() > 11 {
			return "pm", true
		}
		return "am", true
	case 'A':
		if d.getHours() > 11 {
			return "PM", true
		}
		return "AM", true
	case 'B':
		h := d.getHours() * 36e2
		i := d.getMinutes() * 60
		s := d.getSeconds()
		return padNum(math.Mod(math.Floor((h+i+s+36e2)/86.4), 1e3), 3), true
	case 'g':
		g := math.Mod(d.getHours(), 12)
		if g == 0 || math.IsNaN(g) {
			return "12", true
		}
		return numberToString(g), true
	case 'G':
		return numberToString(d.getHours()), true
	case 'h':
		g := math.Mod(d.getHours(), 12)
		if g == 0 || math.IsNaN(g) {
			g = 12
		}
		return padNum(g, 2), true
	case 'H':
		return padNum(d.getHours(), 2), true
	case 'i':
		return padNum(d.getMinutes(), 2), true
	case 's':
		return padNum(d.getSeconds(), 2), true
	case 'u':
		return padNum(d.getMilliseconds()*1000, 6), true
	case 'e':
		panic(jsError("Not supported (see source code of date() for timezone on how to add support)"))
	case 'I':
		return "0", true
	case 'O':
		return "+0000", true
	case 'P':
		return "+00:00", true
	case 'T':
		return "UTC", true
	case 'Z':
		return "0", true
	case 'c':
		return formatWithTokens("Y-m-d\\TH:i:sP", d), true
	case 'r':
		return formatWithTokens("D, d M Y H:i:s O", d), true
	case 'U':
		return numberToString(float64(toInt32(d.getTime() / 1000))), true
	}
	return "", false
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// makeDateValue mirrors new Date(year, month, day).getTime() in local time.
func makeDateValue(y, m, dt float64) float64 {
	return timeClip(makeDate(makeDay(y, m, dt), 0))
}

func dayName(d *jsDate) string {
	w := d.getDay()
	if math.IsNaN(w) || w < 0 || int(w) >= 7 {
		return "day"
	}
	return txtWords[int(w)] + "day"
}

func monthName(d *jsDate) string {
	n := d.getMonth() + 1
	if math.IsNaN(n) {
		return ""
	}
	idx := 6 + int(n)
	if idx < 0 || idx >= len(txtWords) {
		return ""
	}
	return txtWords[idx]
}

func ordinalSuffix(j float64) string {
	if math.IsNaN(j) {
		return "th"
	}
	i := math.Mod(j, 10)
	if i <= 3 && parseIntString(numberToString(math.Mod(j, 100)/10)) == 1 {
		i = 0
	}
	switch i {
	case 1:
		return "st"
	case 2:
		return "nd"
	case 3:
		return "rd"
	}
	return "th"
}

// isoWeek computes the ISO-8601 week number the way locutus does.
func isoWeek(d *jsDate) float64 {
	n := d.getDay()
	if n == 0 || math.IsNaN(n) {
		n = 7
	}
	a := newDateFromMS(makeDateValue(d.getFullYear(), d.getMonth(), d.getDate()-n+3))
	b := makeDateValue(a.getFullYear(), 0, 4)
	return 1 + jsMathRound((a.getTime()-b)/864e5/7)
}
