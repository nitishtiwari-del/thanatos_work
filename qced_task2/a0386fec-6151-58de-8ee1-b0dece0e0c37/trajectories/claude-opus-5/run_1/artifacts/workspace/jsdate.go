package twig

import (
	"fmt"
	"math"
)

// jsDate is a JavaScript Date. Dates are held as milliseconds since the epoch
// and interpreted in UTC, which is the time zone the library runs in.
type jsDate struct {
	ms float64
}

const msPerDay = 86400000.0

func newDateFromMS(ms float64) *jsDate {
	return &jsDate{ms: timeClip(ms)}
}

func timeClip(t float64) float64 {
	if math.IsNaN(t) || math.IsInf(t, 0) || math.Abs(t) > 8.64e15 {
		return math.NaN()
	}
	return math.Trunc(t)
}

func (d *jsDate) valid() bool { return !math.IsNaN(d.ms) }

func (d *jsDate) getTime() float64 { return d.ms }

func floorDiv(a, b float64) float64 { return math.Floor(a / b) }

func posMod(a, b float64) float64 {
	m := math.Mod(a, b)
	if m < 0 {
		m += b
	}
	return m
}

func (d *jsDate) day() float64 { return floorDiv(d.ms, msPerDay) }

func (d *jsDate) timeWithinDay() float64 { return posMod(d.ms, msPerDay) }

// civilFromDays converts a day number since the epoch into a calendar date.
func civilFromDays(z int64) (year int, month int, day int) {
	z += 719468
	era := z
	if z < 0 {
		era = z - 146096
	}
	era /= 146097
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y := yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	dd := doy - (153*mp+2)/5 + 1
	m := mp + 3
	if mp >= 10 {
		m = mp - 9
	}
	if m <= 2 {
		y++
	}
	return int(y), int(m), int(dd)
}

// daysFromCivil converts a calendar date into a day number since the epoch.
func daysFromCivil(y, m, d int) float64 {
	yy := int64(y)
	if m <= 2 {
		yy--
	}
	var era int64
	if yy >= 0 {
		era = yy / 400
	} else {
		era = (yy - 399) / 400
	}
	yoe := yy - era*400
	mp := int64(m) + 9
	if m > 2 {
		mp = int64(m) - 3
	}
	doy := (153*mp+2)/5 + int64(d) - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return float64(era*146097 + doe - 719468)
}

func (d *jsDate) getFullYear() float64 {
	if !d.valid() {
		return math.NaN()
	}
	y, _, _ := civilFromDays(int64(d.day()))
	return float64(y)
}

func (d *jsDate) getMonth() float64 {
	if !d.valid() {
		return math.NaN()
	}
	_, m, _ := civilFromDays(int64(d.day()))
	return float64(m - 1)
}

func (d *jsDate) getDate() float64 {
	if !d.valid() {
		return math.NaN()
	}
	_, _, dd := civilFromDays(int64(d.day()))
	return float64(dd)
}

func (d *jsDate) getDay() float64 {
	if !d.valid() {
		return math.NaN()
	}
	return posMod(d.day()+4, 7)
}

func (d *jsDate) getHours() float64 {
	if !d.valid() {
		return math.NaN()
	}
	return posMod(floorDiv(d.ms, 3600000), 24)
}

func (d *jsDate) getMinutes() float64 {
	if !d.valid() {
		return math.NaN()
	}
	return posMod(floorDiv(d.ms, 60000), 60)
}

func (d *jsDate) getSeconds() float64 {
	if !d.valid() {
		return math.NaN()
	}
	return posMod(floorDiv(d.ms, 1000), 60)
}

func (d *jsDate) getMilliseconds() float64 {
	if !d.valid() {
		return math.NaN()
	}
	return posMod(d.ms, 1000)
}

func (d *jsDate) getTimezoneOffset() float64 {
	if !d.valid() {
		return math.NaN()
	}
	return 0
}

// makeTime implements MakeTime.
func makeTime(h, m, s, ms float64) float64 {
	if math.IsNaN(h) || math.IsNaN(m) || math.IsNaN(s) || math.IsNaN(ms) ||
		math.IsInf(h, 0) || math.IsInf(m, 0) || math.IsInf(s, 0) || math.IsInf(ms, 0) {
		return math.NaN()
	}
	// The conversions keep the products from being fused with the additions.
	return float64(math.Trunc(h)*3600000) + float64(math.Trunc(m)*60000) +
		float64(math.Trunc(s)*1000) + math.Trunc(ms)
}

// makeDay implements MakeDay.
func makeDay(y, m, dt float64) float64 {
	if math.IsNaN(y) || math.IsNaN(m) || math.IsNaN(dt) ||
		math.IsInf(y, 0) || math.IsInf(m, 0) || math.IsInf(dt, 0) {
		return math.NaN()
	}
	y = math.Trunc(y)
	m = math.Trunc(m)
	dt = math.Trunc(dt)
	ym := y + math.Floor(m/12)
	mn := posMod(m, 12)
	if math.Abs(ym) > 400000 {
		return math.NaN()
	}
	return daysFromCivil(int(ym), int(mn)+1, 1) + dt - 1
}

func makeDate(day, time float64) float64 {
	if math.IsNaN(day) || math.IsNaN(time) {
		return math.NaN()
	}
	return float64(day*msPerDay) + time
}

// setFullYear implements Date.prototype.setFullYear.
func (d *jsDate) setFullYear(y float64, args ...float64) {
	t := d.ms
	if math.IsNaN(t) {
		t = 0
	}
	cur := &jsDate{ms: t}
	m := cur.getMonth()
	dt := cur.getDate()
	if len(args) > 0 {
		m = args[0]
	}
	if len(args) > 1 {
		dt = args[1]
	}
	newDay := makeDay(y, m, dt)
	d.ms = timeClip(makeDate(newDay, posMod(t, msPerDay)))
}

// setHours implements Date.prototype.setHours.
func (d *jsDate) setHours(h float64, args ...float64) {
	if !d.valid() {
		return
	}
	m := d.getMinutes()
	s := d.getSeconds()
	ms := d.getMilliseconds()
	if len(args) > 0 {
		m = args[0]
	}
	if len(args) > 1 {
		s = args[1]
	}
	if len(args) > 2 {
		ms = args[2]
	}
	d.ms = timeClip(makeDate(d.day(), makeTime(h, m, s, ms)))
}

// setUTCFullYear implements Date.prototype.setUTCFullYear. In UTC it is
// equivalent to setFullYear.
func (d *jsDate) setUTCFullYear(y float64, args ...float64) {
	d.setFullYear(y, args...)
}

// setUTCHours implements Date.prototype.setUTCHours. In UTC it is
// equivalent to setHours.
func (d *jsDate) setUTCHours(h float64, args ...float64) {
	d.setHours(h, args...)
}

// setDate implements Date.prototype.setDate.
func (d *jsDate) setDate(dt float64) {
	if !d.valid() {
		return
	}
	newDay := makeDay(d.getFullYear(), d.getMonth(), dt)
	d.ms = timeClip(makeDate(newDay, d.timeWithinDay()))
}

// setMonth implements Date.prototype.setMonth.
func (d *jsDate) setMonth(m float64, args ...float64) {
	if !d.valid() {
		return
	}
	dt := d.getDate()
	if len(args) > 0 {
		dt = args[0]
	}
	newDay := makeDay(d.getFullYear(), m, dt)
	d.ms = timeClip(makeDate(newDay, d.timeWithinDay()))
}

var weekdayNames = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
var monthNames = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul",
	"Aug", "Sep", "Oct", "Nov", "Dec"}

// String implements Date.prototype.toString.
func (d *jsDate) String() string {
	if !d.valid() {
		return "Invalid Date"
	}
	year := int(d.getFullYear())
	yearStr := fmt.Sprintf("%04d", year)
	if year < 0 {
		yearStr = fmt.Sprintf("-%06d", -year)
	}
	return fmt.Sprintf("%s %s %02d %s %02d:%02d:%02d GMT+0000 (Coordinated Universal Time)",
		weekdayNames[int(d.getDay())],
		monthNames[int(d.getMonth())],
		int(d.getDate()),
		yearStr,
		int(d.getHours()),
		int(d.getMinutes()),
		int(d.getSeconds()))
}

// toISOString implements Date.prototype.toISOString.
func (d *jsDate) toISOString() string {
	if !d.valid() {
		panic(&thrown{name: "RangeError", message: "Invalid time value"})
	}
	year := int(d.getFullYear())
	yearStr := fmt.Sprintf("%04d", year)
	if year < 0 {
		yearStr = fmt.Sprintf("-%06d", -year)
	} else if year > 9999 {
		yearStr = fmt.Sprintf("+%06d", year)
	}
	return fmt.Sprintf("%s-%02d-%02dT%02d:%02d:%02d.%03dZ",
		yearStr,
		int(d.getMonth())+1,
		int(d.getDate()),
		int(d.getHours()),
		int(d.getMinutes()),
		int(d.getSeconds()),
		int(d.getMilliseconds()))
}
