package twig

import (
	"math"
	"regexp"
	"strings"
	"time"
)

// The pattern fragments of the strtotime implementation of locutus.
const (
	reSpace         = `[ \t]+`
	reSpaceOpt      = `[ \t]*`
	reMeridian      = `(?:([ap])\.?m\.?([\t ]|$))`
	reHour24        = `(2[0-4]|[01]?[0-9])`
	reHour24lz      = `([01][0-9]|2[0-4])`
	reHour12        = `(0?[1-9]|1[0-2])`
	reMinute        = `([0-5]?[0-9])`
	reMinutelz      = `([0-5][0-9])`
	reSecond        = `(60|[0-5]?[0-9])`
	reSecondlz      = `(60|[0-5][0-9])`
	reFrac          = `(?:\.([0-9]+))`
	reDayfull       = `sunday|monday|tuesday|wednesday|thursday|friday|saturday`
	reDayabbr       = `sun|mon|tue|wed|thu|fri|sat`
	reDaytext       = reDayfull + `|` + reDayabbr + `|weekdays?`
	reReltextnumber = `first|second|third|fourth|fifth|sixth|seventh|eighth?|ninth|tenth|eleventh|twelfth`
	reReltexttext   = `next|last|previous|this`
	reReltextunit   = `(?:second|sec|minute|min|hour|day|fortnight|forthnight|month|year)s?|weeks|` + reDaytext
	reYear          = `([0-9]{1,4})`
	reYear2         = `([0-9]{2})`
	reYear4         = `([0-9]{4})`
	reYear4withSign = `([+-]?[0-9]{4})`
	reMonth         = `(1[0-2]|0?[0-9])`
	reMonthlz       = `(0[0-9]|1[0-2])`
	reDay           = `(?:(3[01]|[0-2]?[0-9])(?:st|nd|rd|th)?)`
	reDaylz         = `(0[0-9]|[1-2][0-9]|3[01])`
	reMonthFull     = `january|february|march|april|may|june|july|august|september|october|november|december`
	reMonthAbbr     = `jan|feb|mar|apr|may|jun|jul|aug|sept?|oct|nov|dec`
	reMonthroman    = `i[vx]|vi{0,3}|xi{0,2}|i{1,3}`
	reMonthText     = `(` + reMonthFull + `|` + reMonthAbbr + `|` + reMonthroman + `)`
	reTzCorrection  = `((?:GMT)?([+-])` + reHour24 + `:?` + reMinute + `?)`
	reTzAbbr        = `\(?([a-zA-Z]{1,6})\)?`
	reDayOfYear     = `(00[1-9]|0[1-9][0-9]|[12][0-9][0-9]|3[0-5][0-9]|36[0-6])`
	reWeekOfYear    = `(0[1-9]|[1-4][0-9]|5[0-3])`
	reDateNoYear    = reMonthText + `[ .\t-]*` + reDay + `[,.stndrh\t ]*`
)

// ttResult holds the parse state of strtotime.
type ttResult struct {
	y, m, d    float64
	h, i, s, f float64

	ry, rm, rd, rh, ri, rs, rf float64

	weekday         float64
	weekdayBehavior float64

	firstOrLastDayOfMonth float64

	z float64

	dates, times, zones int
}

func newTTResult() *ttResult {
	nan := math.NaN()
	return &ttResult{
		y: nan, m: nan, d: nan,
		h: nan, i: nan, s: nan, f: nan,
		weekday: nan,
		z:       nan,
	}
}

func (r *ttResult) ymd(y, m, d float64) bool {
	if r.dates > 0 {
		return false
	}
	r.dates++
	r.y, r.m, r.d = y, m, d
	return true
}

func (r *ttResult) time(h, i, s, f float64) bool {
	if r.times > 0 {
		return false
	}
	r.times++
	r.h, r.i, r.s, r.f = h, i, s, f
	return true
}

func (r *ttResult) resetTime() bool {
	r.h, r.i, r.s, r.f = 0, 0, 0, 0
	r.times = 0
	return true
}

func (r *ttResult) zone(seconds float64) bool {
	if r.zones <= 1 {
		r.zones++
		r.z = seconds
		return true
	}
	return false
}

func (r *ttResult) toDate(relativeTo *jsDate) *jsDate {
	if r.dates > 0 && r.times == 0 {
		r.h, r.i, r.s, r.f = 0, 0, 0, 0
	}

	if math.IsNaN(r.y) {
		r.y = relativeTo.getFullYear()
	}
	if math.IsNaN(r.m) {
		r.m = relativeTo.getMonth()
	}
	if math.IsNaN(r.d) {
		r.d = relativeTo.getDate()
	}
	if math.IsNaN(r.h) {
		r.h = relativeTo.getHours()
	}
	if math.IsNaN(r.i) {
		r.i = relativeTo.getMinutes()
	}
	if math.IsNaN(r.s) {
		r.s = relativeTo.getSeconds()
	}
	if math.IsNaN(r.f) {
		r.f = relativeTo.getMilliseconds()
	}

	switch r.firstOrLastDayOfMonth {
	case 1:
		r.d = 1
	case -1:
		r.d = 0
		r.m += 1
	}

	if !math.IsNaN(r.weekday) {
		date := &jsDate{ms: relativeTo.ms}
		date.setFullYear(r.y, r.m, r.d)
		date.setHours(r.h, r.i, r.s, r.f)
		dow := date.getDay()

		if r.weekdayBehavior == 2 {
			if dow == 0 && r.weekday != 0 {
				r.weekday = -6
			}
			if r.weekday == 0 && dow != 0 {
				r.weekday = 7
			}
			r.d -= dow
			r.d += r.weekday
		} else {
			diff := r.weekday - dow
			if (r.rd < 0 && diff < 0) || (r.rd >= 0 && diff <= -r.weekdayBehavior) {
				diff += 7
			}
			if r.weekday >= 0 {
				r.d += diff
			} else {
				r.d -= 7 - (math.Abs(r.weekday) - dow)
			}
			r.weekday = math.NaN()
		}
	}

	r.y += r.ry
	r.m += r.rm
	r.d += r.rd
	r.h += r.rh
	r.i += r.ri
	r.s += r.rs
	r.f += r.rf
	r.ry, r.rm, r.rd = 0, 0, 0
	r.rh, r.ri, r.rs, r.rf = 0, 0, 0, 0

	result := &jsDate{ms: relativeTo.ms}
	result.setFullYear(r.y, r.m, r.d)
	result.setHours(r.h, r.i, r.s, r.f)

	switch r.firstOrLastDayOfMonth {
	case 1:
		result.setDate(1)
	case -1:
		result.setMonth(result.getMonth()+1, 0)
	}

	if !math.IsNaN(r.z) && result.getTimezoneOffset() != r.z {
		result.setUTCFullYear(result.getFullYear(), result.getMonth(), result.getDate())
		result.setUTCHours(result.getHours(), result.getMinutes(),
			result.getSeconds()-r.z, result.getMilliseconds())
	}

	return result
}

// ttRule is one strtotime format rule.
type ttRule struct {
	name     string
	re       *regexp.Regexp
	callback func(r *ttResult, m []group) bool
}

func ttRe(ignoreCase bool, pattern string) *regexp.Regexp {
	if ignoreCase {
		pattern = "(?i)" + pattern
	}
	return regexp.MustCompile(pattern)
}

func processMeridian(hour float64, meridian group) float64 {
	switch strings.ToLower(meridian.s) {
	case "a":
		if hour == 12 {
			hour -= 12
		}
	case "p":
		if hour != 12 {
			hour += 12
		}
	}
	return hour
}

func processYear(yearStr string) float64 {
	year := stringToNumber(yearStr)
	if len(yearStr) < 4 && year < 100 {
		if year < 70 {
			year += 2000
		} else {
			year += 1900
		}
	}
	return year
}

var monthLookup = map[string]float64{
	"jan": 0, "january": 0, "i": 0,
	"feb": 1, "february": 1, "ii": 1,
	"mar": 2, "march": 2, "iii": 2,
	"apr": 3, "april": 3, "iv": 3,
	"may": 4, "v": 4,
	"jun": 5, "june": 5, "vi": 5,
	"jul": 6, "july": 6, "vii": 6,
	"aug": 7, "august": 7, "viii": 7,
	"sep": 8, "sept": 8, "september": 8, "ix": 8,
	"oct": 9, "october": 9, "x": 9,
	"nov": 10, "november": 10, "xi": 10,
	"dec": 11, "december": 11, "xii": 11,
}

func lookupMonth(monthStr string) float64 {
	if v, ok := monthLookup[strings.ToLower(monthStr)]; ok {
		return v
	}
	return math.NaN()
}

var dayNumbers = map[string]float64{
	"mon": 1, "monday": 1,
	"tue": 2, "tuesday": 2,
	"wed": 3, "wednesday": 3,
	"thu": 4, "thursday": 4,
	"fri": 5, "friday": 5,
	"sat": 6, "saturday": 6,
	"sun": 0, "sunday": 0,
}

func lookupWeekday(dayStr string, desiredSundayNumber float64) float64 {
	if v, ok := dayNumbers[strings.ToLower(dayStr)]; ok && v != 0 {
		return v
	}
	return desiredSundayNumber
}

var relativeNumbers = map[string]float64{
	"last": -1, "previous": -1, "this": 0, "first": 1, "next": 1,
	"second": 2, "third": 3, "fourth": 4, "fifth": 5, "sixth": 6,
	"seventh": 7, "eight": 8, "eighth": 8, "ninth": 9, "tenth": 10,
	"eleventh": 11, "twelfth": 12,
}

func lookupRelative(relText string) (amount float64, behavior float64) {
	lower := strings.ToLower(relText)
	amount = relativeNumbers[lower]
	if lower == "this" {
		behavior = 1
	}
	return amount, behavior
}

var reTzCorrectionLoose = regexp.MustCompile(`(?i)(?:GMT)?([+-])(\d+)(:?)(\d{0,2})`)

func processTzCorrection(tzOffset group, oldValue float64) float64 {
	if !tzOffset.ok {
		return oldValue
	}
	m := reTzCorrectionLoose.FindStringSubmatchIndex(tzOffset.s)
	if m == nil {
		return oldValue
	}
	groups := indexToGroups(tzOffset.s, m)
	sign := 1.0
	if groups[1].s == "-" {
		sign = -1
	}
	hours := stringToNumber(groups[2].s)
	minutes := 0.0
	if groups[4].ok && groups[4].s != "" {
		minutes = stringToNumber(groups[4].s)
	}
	if (!groups[4].ok || groups[4].s == "") && (!groups[3].ok || groups[3].s == "") {
		minutes = math.Floor(math.Mod(hours, 100))
		hours = math.Floor(hours / 100)
	}
	return sign * (hours*60 + minutes) * 60
}

// tzAbbrOffsets maps time zone abbreviations to their offset in seconds.
var tzAbbrOffsets = map[string]float64{
	"acdt": 37800, "acst": 34200, "addt": -7200, "adt": -10800, "aedt": 39600,
	"aest": 36000, "ahdt": -32400, "ahst": -36000, "akdt": -28800, "akst": -32400,
	"amt": -13840, "apt": -10800, "ast": -14400, "awdt": 32400, "awst": 28800,
	"awt": -10800, "bdst": 7200, "bdt": -36000, "bmt": -14309, "bst": 3600,
	"cast": 34200, "cat": 7200, "cddt": -14400, "cdt": -18000, "cemt": 10800,
	"cest": 7200, "cet": 3600, "cmt": -15408, "cpt": -18000, "cst": -21600,
	"cwt": -18000, "chst": 36000, "dmt": -1521, "eat": 10800, "eddt": -10800,
	"edt": -14400, "eest": 10800, "eet": 7200, "emt": -26248, "ept": -14400,
	"est": -18000, "ewt": -14400, "ffmt": -14660, "fmt": -4056, "gdt": 39600,
	"gmt": 0, "gst": 36000, "hdt": -34200, "hkst": 32400, "hkt": 28800,
	"hmt": -19776, "hpt": -34200, "hst": -36000, "hwt": -34200, "iddt": 14400,
	"idt": 10800, "imt": 25025, "ist": 7200, "jdt": 36000, "jmt": 8440,
	"jst": 32400, "kdt": 36000, "kmt": 5736, "kst": 30600, "lst": 9394,
	"mddt": -18000, "mdst": 16279, "mdt": -21600, "mest": 7200, "met": 3600,
	"mmt": 9017, "mpt": -21600, "msd": 14400, "msk": 10800, "mst": -25200,
	"mwt": -21600, "nddt": -5400, "ndt": -9052, "npt": -9000, "nst": -12600,
	"nwt": -9000, "nzdt": 46800, "nzmt": 41400, "nzst": 43200, "pddt": -21600,
	"pdt": -25200, "pkst": 21600, "pkt": 18000, "plmt": 25590, "pmt": -13236,
	"ppmt": -17340, "ppt": -25200, "pst": -28800, "pwt": -25200, "qmt": -18840,
	"rmt": 5794, "sast": 7200, "sdmt": -16800, "sjmt": -20173, "smt": -13884,
	"sst": -39600, "tbmt": 10751, "tmt": 12344, "uct": 0, "utc": 0,
	"wast": 7200, "wat": 3600, "wemt": 7200, "west": 3600, "wet": 0,
	"wib": 25200, "wita": 28800, "wit": 32400, "wmt": 5040, "yddt": -25200,
	"ydt": -28800, "ypt": -28800, "yst": -32400, "ywt": -28800,
	"a": 3600, "b": 7200, "c": 10800, "d": 14400, "e": 18000, "f": 21600,
	"g": 25200, "h": 28800, "i": 32400, "k": 36000, "l": 39600, "m": 43200,
	"n": -3600, "o": -7200, "p": -10800, "q": -14400, "r": -18000, "s": -21600,
	"t": -25200, "u": -28800, "v": -32400, "w": -36000, "x": -39600,
	"y": -43200, "z": 0,
}

var ttRules []*ttRule

func init() {
	nan := math.NaN()

	yesterday := &ttRule{"yesterday", ttRe(true, `^yesterday`), func(r *ttResult, m []group) bool {
		r.rd -= 1
		return r.resetTime()
	}}
	now := &ttRule{"now", ttRe(true, `^now`), nil}
	noon := &ttRule{"noon", ttRe(true, `^noon`), func(r *ttResult, m []group) bool {
		return r.resetTime() && r.time(12, 0, 0, 0)
	}}
	midnightOrToday := &ttRule{"midnight | today", ttRe(true, `^(midnight|today)`), func(r *ttResult, m []group) bool {
		return r.resetTime()
	}}
	tomorrow := &ttRule{"tomorrow", ttRe(true, `^tomorrow`), func(r *ttResult, m []group) bool {
		r.rd += 1
		return r.resetTime()
	}}
	timestamp := &ttRule{"timestamp", ttRe(true, `^@(-?\d+)`), func(r *ttResult, m []group) bool {
		r.rs += stringToNumber(m[1].s)
		r.y = 1970
		r.m = 0
		r.d = 1
		r.dates = 0
		return r.resetTime() && r.zone(0)
	}}
	firstOrLastDay := &ttRule{"firstdayof | lastdayof", ttRe(true, `^(first|last) day of`), func(r *ttResult, m []group) bool {
		if strings.ToLower(m[1].s) == "first" {
			r.firstOrLastDayOfMonth = 1
		} else {
			r.firstOrLastDayOfMonth = -1
		}
		return true
	}}
	backOrFrontOf := &ttRule{"backof | frontof",
		ttRe(true, `^(back|front) of `+reHour24+reSpaceOpt+reMeridian+`?`),
		func(r *ttResult, m []group) bool {
			back := strings.ToLower(m[1].s) == "back"
			hour := stringToNumber(m[2].s)
			minute := 15.0
			if !back {
				hour -= 1
				minute = 45
			}
			hour = processMeridian(hour, m[3])
			return r.resetTime() && r.time(hour, minute, 0, 0)
		}}
	mssqltime := &ttRule{"mssqltime",
		ttRe(true, `^`+reHour12+`:`+reMinutelz+`:`+reSecondlz+`[:.]([0-9]+)`+reMeridian),
		func(r *ttResult, m []group) bool {
			return r.time(processMeridian(stringToNumber(m[1].s), m[5]),
				stringToNumber(m[2].s), stringToNumber(m[3].s),
				stringToNumber(substr(m[4].s, 0, 3)))
		}}
	oracledate := &ttRule{"d-M-y", ttRe(true, `^(\d{2})-([A-Z]{3})-(\d{2})$`),
		func(r *ttResult, m []group) bool {
			monthByName := map[string]float64{
				"JAN": 0, "FEB": 1, "MAR": 2, "APR": 3, "MAY": 4, "JUN": 5,
				"JUL": 6, "AUG": 7, "SEP": 8, "OCT": 9, "NOV": 10, "DEC": 11,
			}
			month, ok := monthByName[strings.ToUpper(m[2].s)]
			if !ok {
				month = nan
			}
			return r.ymd(2000+parseIntString(m[3].s), month, parseIntString(m[1].s))
		}}
	timeLong12 := &ttRule{"timelong12",
		ttRe(true, `^`+reHour12+`[:.]`+reMinute+`[:.]`+reSecondlz+reSpaceOpt+reMeridian),
		func(r *ttResult, m []group) bool {
			return r.time(processMeridian(stringToNumber(m[1].s), m[4]),
				stringToNumber(m[2].s), stringToNumber(m[3].s), 0)
		}}
	timeShort12 := &ttRule{"timeshort12",
		ttRe(true, `^`+reHour12+`[:.]`+reMinutelz+reSpaceOpt+reMeridian),
		func(r *ttResult, m []group) bool {
			return r.time(processMeridian(stringToNumber(m[1].s), m[3]),
				stringToNumber(m[2].s), 0, 0)
		}}
	timeTiny12 := &ttRule{"timetiny12",
		ttRe(true, `^`+reHour12+reSpaceOpt+reMeridian),
		func(r *ttResult, m []group) bool {
			return r.time(processMeridian(stringToNumber(m[1].s), m[2]), 0, 0, 0)
		}}
	soap := &ttRule{"soap",
		ttRe(true, `^`+reYear4+`-`+reMonthlz+`-`+reDaylz+`T`+reHour24lz+`:`+
			reMinutelz+`:`+reSecondlz+reFrac+reTzCorrection+`?`),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[1].s), stringToNumber(m[2].s)-1, stringToNumber(m[3].s)) &&
				r.time(stringToNumber(m[4].s), stringToNumber(m[5].s), stringToNumber(m[6].s),
					stringToNumber(substr(m[7].s, 0, 3))) &&
				r.zone(processTzCorrection(m[8], nan))
		}}
	wddx := &ttRule{"wddx",
		ttRe(false, `^`+reYear4+`-`+reMonth+`-`+reDay+`T`+reHour24+`:`+reMinute+`:`+reSecond),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[1].s), stringToNumber(m[2].s)-1, stringToNumber(m[3].s)) &&
				r.time(stringToNumber(m[4].s), stringToNumber(m[5].s), stringToNumber(m[6].s), 0)
		}}
	exif := &ttRule{"exif",
		ttRe(true, `^`+reYear4+`:`+reMonthlz+`:`+reDaylz+` `+reHour24lz+`:`+reMinutelz+`:`+reSecondlz),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[1].s), stringToNumber(m[2].s)-1, stringToNumber(m[3].s)) &&
				r.time(stringToNumber(m[4].s), stringToNumber(m[5].s), stringToNumber(m[6].s), 0)
		}}
	xmlRpc := &ttRule{"xmlrpc",
		ttRe(false, `^`+reYear4+reMonthlz+reDaylz+`T`+reHour24+`:`+reMinutelz+`:`+reSecondlz),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[1].s), stringToNumber(m[2].s)-1, stringToNumber(m[3].s)) &&
				r.time(stringToNumber(m[4].s), stringToNumber(m[5].s), stringToNumber(m[6].s), 0)
		}}
	xmlRpcNoColon := &ttRule{"xmlrpcnocolon",
		ttRe(false, `^`+reYear4+reMonthlz+reDaylz+`[Tt]`+reHour24+reMinutelz+reSecondlz),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[1].s), stringToNumber(m[2].s)-1, stringToNumber(m[3].s)) &&
				r.time(stringToNumber(m[4].s), stringToNumber(m[5].s), stringToNumber(m[6].s), 0)
		}}
	clf := &ttRule{"clf",
		ttRe(true, `^`+reDay+`/(`+reMonthAbbr+`)/`+reYear4+`:`+reHour24lz+`:`+
			reMinutelz+`:`+reSecondlz+reSpace+reTzCorrection),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[3].s), lookupMonth(m[2].s), stringToNumber(m[1].s)) &&
				r.time(stringToNumber(m[4].s), stringToNumber(m[5].s), stringToNumber(m[6].s), 0) &&
				r.zone(processTzCorrection(m[7], nan))
		}}
	iso8601long := &ttRule{"iso8601long",
		ttRe(true, `^t?`+reHour24+`[:.]`+reMinute+`[:.]`+reSecond+reFrac),
		func(r *ttResult, m []group) bool {
			return r.time(stringToNumber(m[1].s), stringToNumber(m[2].s),
				stringToNumber(m[3].s), stringToNumber(substr(m[4].s, 0, 3)))
		}}
	dateTextual := &ttRule{"datetextual",
		ttRe(true, `^`+reMonthText+`[ .\t-]*`+reDay+`[,.stndrh\t ]+`+reYear),
		func(r *ttResult, m []group) bool {
			return r.ymd(processYear(m[3].s), lookupMonth(m[1].s), stringToNumber(m[2].s))
		}}
	pointedDate4 := &ttRule{"pointeddate4",
		ttRe(false, `^`+reDay+`[.\t-]`+reMonth+`[.-]`+reYear4),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[3].s), stringToNumber(m[2].s)-1, stringToNumber(m[1].s))
		}}
	pointedDate2 := &ttRule{"pointeddate2",
		ttRe(false, `^`+reDay+`[.\t]`+reMonth+`\.`+reYear2),
		func(r *ttResult, m []group) bool {
			return r.ymd(processYear(m[3].s), stringToNumber(m[2].s)-1, stringToNumber(m[1].s))
		}}
	timeLong24 := &ttRule{"timelong24",
		ttRe(false, `^t?`+reHour24+`[:.]`+reMinute+`[:.]`+reSecond),
		func(r *ttResult, m []group) bool {
			return r.time(stringToNumber(m[1].s), stringToNumber(m[2].s), stringToNumber(m[3].s), 0)
		}}
	dateNoColon := &ttRule{"datenocolon",
		ttRe(false, `^`+reYear4+reMonthlz+reDaylz),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[1].s), stringToNumber(m[2].s)-1, stringToNumber(m[3].s))
		}}
	pgydotd := &ttRule{"pgydotd",
		ttRe(false, `^`+reYear4+`\.?`+reDayOfYear),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[1].s), 0, stringToNumber(m[2].s))
		}}
	timeShort24 := &ttRule{"timeshort24",
		ttRe(true, `^t?`+reHour24+`[:.]`+reMinute),
		func(r *ttResult, m []group) bool {
			return r.time(stringToNumber(m[1].s), stringToNumber(m[2].s), 0, 0)
		}}
	iso8601noColon := &ttRule{"iso8601nocolon",
		ttRe(true, `^t?`+reHour24lz+reMinutelz+reSecondlz),
		func(r *ttResult, m []group) bool {
			return r.time(stringToNumber(m[1].s), stringToNumber(m[2].s), stringToNumber(m[3].s), 0)
		}}
	iso8601dateSlash := &ttRule{"iso8601dateslash",
		ttRe(false, `^`+reYear4+`/`+reMonthlz+`/`+reDaylz+`/`),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[1].s), stringToNumber(m[2].s)-1, stringToNumber(m[3].s))
		}}
	dateSlash := &ttRule{"dateslash",
		ttRe(false, `^`+reYear4+`/`+reMonth+`/`+reDay),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[1].s), stringToNumber(m[2].s)-1, stringToNumber(m[3].s))
		}}
	american := &ttRule{"american",
		ttRe(false, `^`+reMonth+`/`+reDay+`/`+reYear),
		func(r *ttResult, m []group) bool {
			return r.ymd(processYear(m[3].s), stringToNumber(m[1].s)-1, stringToNumber(m[2].s))
		}}
	americanShort := &ttRule{"americanshort",
		ttRe(false, `^`+reMonth+`/`+reDay),
		func(r *ttResult, m []group) bool {
			return r.ymd(r.y, stringToNumber(m[1].s)-1, stringToNumber(m[2].s))
		}}
	gnuDateShortOrIso8601date2 := &ttRule{"gnudateshort | iso8601date2",
		ttRe(false, `^`+reYear+`-`+reMonth+`-`+reDay),
		func(r *ttResult, m []group) bool {
			return r.ymd(processYear(m[1].s), stringToNumber(m[2].s)-1, stringToNumber(m[3].s))
		}}
	iso8601date4 := &ttRule{"iso8601date4",
		ttRe(false, `^`+reYear4withSign+`-`+reMonthlz+`-`+reDaylz),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[1].s), stringToNumber(m[2].s)-1, stringToNumber(m[3].s))
		}}
	gnuNoColon := &ttRule{"gnunocolon",
		ttRe(true, `^t?`+reHour24lz+reMinutelz),
		func(r *ttResult, m []group) bool {
			switch r.times {
			case 0:
				return r.time(stringToNumber(m[1].s), stringToNumber(m[2].s), 0, r.f)
			case 1:
				r.y = stringToNumber(m[1].s)*100 + stringToNumber(m[2].s)
				r.times++
				return true
			}
			return false
		}}
	gnuDateShorter := &ttRule{"gnudateshorter",
		ttRe(false, `^`+reYear4+`-`+reMonth),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[1].s), stringToNumber(m[2].s)-1, 1)
		}}
	pgTextReverse := &ttRule{"pgtextreverse",
		ttRe(true, `^(\d{3,4}|[4-9]\d|3[2-9])-(`+reMonthAbbr+`)-`+reDaylz),
		func(r *ttResult, m []group) bool {
			return r.ymd(processYear(m[1].s), lookupMonth(m[2].s), stringToNumber(m[3].s))
		}}
	dateFull := &ttRule{"datefull",
		ttRe(true, `^`+reDay+`[ \t.-]*`+reMonthText+`[ \t.-]*`+reYear),
		func(r *ttResult, m []group) bool {
			return r.ymd(processYear(m[3].s), lookupMonth(m[2].s), stringToNumber(m[1].s))
		}}
	dateNoDay := &ttRule{"datenoday",
		ttRe(true, `^`+reMonthText+`[ .\t-]*`+reYear4),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[2].s), lookupMonth(m[1].s), 1)
		}}
	dateNoDayRev := &ttRule{"datenodayrev",
		ttRe(true, `^`+reYear4+`[ .\t-]*`+reMonthText),
		func(r *ttResult, m []group) bool {
			return r.ymd(stringToNumber(m[1].s), lookupMonth(m[2].s), 1)
		}}
	pgTextShort := &ttRule{"pgtextshort",
		ttRe(true, `^(`+reMonthAbbr+`)-`+reDaylz+`-`+reYear),
		func(r *ttResult, m []group) bool {
			return r.ymd(processYear(m[3].s), lookupMonth(m[1].s), stringToNumber(m[2].s))
		}}
	dateNoYear := &ttRule{"datenoyear",
		ttRe(true, `^`+reDateNoYear),
		func(r *ttResult, m []group) bool {
			return r.ymd(r.y, lookupMonth(m[1].s), stringToNumber(m[2].s))
		}}
	dateNoYearRev := &ttRule{"datenoyearrev",
		ttRe(true, `^`+reDay+`[ .\t-]*`+reMonthText),
		func(r *ttResult, m []group) bool {
			return r.ymd(r.y, lookupMonth(m[2].s), stringToNumber(m[1].s))
		}}
	isoWeekDay := &ttRule{"isoweekday | isoweek",
		ttRe(false, `^`+reYear4+`-?W`+reWeekOfYear+`(?:-?([0-7]))?`),
		func(r *ttResult, m []group) bool {
			dayOfWeek := 1.0
			if m[3].ok && m[3].s != "" {
				dayOfWeek = stringToNumber(m[3].s)
			}
			if !r.ymd(stringToNumber(m[1].s), 0, 1) {
				return false
			}
			jan1 := &jsDate{}
			jan1.ms = timeClip(makeDate(makeDay(r.y, r.m, r.d), 0))
			jan1DayOfWeek := jan1.getDay()
			if jan1DayOfWeek > 4 {
				jan1DayOfWeek = 0 - (jan1DayOfWeek - 7)
			} else {
				jan1DayOfWeek = 0 - jan1DayOfWeek
			}
			r.rd += jan1DayOfWeek + (stringToNumber(m[2].s)-1)*7 + dayOfWeek
			return true
		}}
	relativeText := &ttRule{"relativetext",
		ttRe(true, `^(`+reReltextnumber+`|`+reReltexttext+`)`+reSpace+`(`+reReltextunit+`)`),
		func(r *ttResult, m []group) bool {
			amount, _ := lookupRelative(m[1].s)
			applyRelativeUnit(r, m[2].s, amount)
			return true
		}}
	relative := &ttRule{"relative",
		ttRe(true, `^([+-]*)[ \t]*(\d+)`+reSpaceOpt+`(`+reReltextunit+`|week)`),
		func(r *ttResult, m []group) bool {
			minuses := strings.Count(m[1].s, "-")
			amount := stringToNumber(m[2].s) * math.Pow(-1, float64(minuses))
			applyRelativeUnit(r, m[3].s, amount)
			return true
		}}
	dayText := &ttRule{"daytext",
		ttRe(true, `^(`+reDaytext+`)`),
		func(r *ttResult, m []group) bool {
			r.resetTime()
			r.weekday = lookupWeekday(m[1].s, 0)
			if r.weekdayBehavior != 2 {
				r.weekdayBehavior = 1
			}
			return true
		}}
	relativeTextWeek := &ttRule{"relativetextweek",
		ttRe(true, `^(`+reReltexttext+`)`+reSpace+`week`),
		func(r *ttResult, m []group) bool {
			r.weekdayBehavior = 2
			switch strings.ToLower(m[1].s) {
			case "this":
				r.rd += 0
			case "next":
				r.rd += 7
			case "last", "previous":
				r.rd -= 7
			}
			if math.IsNaN(r.weekday) {
				r.weekday = 1
			}
			return true
		}}
	monthFullOrMonthAbbr := &ttRule{"monthfull | monthabbr",
		ttRe(true, `^(`+reMonthFull+`|`+reMonthAbbr+`)`),
		func(r *ttResult, m []group) bool {
			return r.ymd(r.y, lookupMonth(m[1].s), r.d)
		}}
	tzCorrection := &ttRule{"tzcorrection",
		ttRe(true, `^`+reTzCorrection),
		func(r *ttResult, m []group) bool {
			return r.zone(processTzCorrection(m[0], nan))
		}}
	tzAbbr := &ttRule{"tzabbr",
		ttRe(false, `^`+reTzAbbr),
		func(r *ttResult, m []group) bool {
			offset, ok := tzAbbrOffsets[strings.ToLower(m[1].s)]
			if !ok {
				return false
			}
			return r.zone(offset)
		}}
	ago := &ttRule{"ago", ttRe(true, `^ago`), func(r *ttResult, m []group) bool {
		r.ry = -r.ry
		r.rm = -r.rm
		r.rd = -r.rd
		r.rh = -r.rh
		r.ri = -r.ri
		r.rs = -r.rs
		r.rf = -r.rf
		return true
	}}
	year4 := &ttRule{"year4", ttRe(false, `^`+reYear4), func(r *ttResult, m []group) bool {
		r.y = stringToNumber(m[1].s)
		return true
	}}
	whitespace := &ttRule{"whitespace", ttRe(false, `^[ .,\t]+`), nil}
	dateShortWithTimeLong := &ttRule{"dateshortwithtimelong",
		ttRe(true, `^`+reDateNoYear+`t?`+reHour24+`[:.]`+reMinute+`[:.]`+reSecond),
		func(r *ttResult, m []group) bool {
			return r.ymd(r.y, lookupMonth(m[1].s), stringToNumber(m[2].s)) &&
				r.time(stringToNumber(m[3].s), stringToNumber(m[4].s), stringToNumber(m[5].s), 0)
		}}
	dateShortWithTimeLong12 := &ttRule{"dateshortwithtimelong12",
		ttRe(true, `^`+reDateNoYear+reHour12+`[:.]`+reMinute+`[:.]`+reSecondlz+reSpaceOpt+reMeridian),
		func(r *ttResult, m []group) bool {
			return r.ymd(r.y, lookupMonth(m[1].s), stringToNumber(m[2].s)) &&
				r.time(processMeridian(stringToNumber(m[3].s), m[6]),
					stringToNumber(m[4].s), stringToNumber(m[5].s), 0)
		}}
	dateShortWithTimeShort := &ttRule{"dateshortwithtimeshort",
		ttRe(true, `^`+reDateNoYear+`t?`+reHour24+`[:.]`+reMinute),
		func(r *ttResult, m []group) bool {
			return r.ymd(r.y, lookupMonth(m[1].s), stringToNumber(m[2].s)) &&
				r.time(stringToNumber(m[3].s), stringToNumber(m[4].s), 0, 0)
		}}
	dateShortWithTimeShort12 := &ttRule{"dateshortwithtimeshort12",
		ttRe(true, `^`+reDateNoYear+reHour12+`[:.]`+reMinutelz+reSpaceOpt+reMeridian),
		func(r *ttResult, m []group) bool {
			return r.ymd(r.y, lookupMonth(m[1].s), stringToNumber(m[2].s)) &&
				r.time(processMeridian(stringToNumber(m[3].s), m[5]),
					stringToNumber(m[4].s), 0, 0)
		}}

	// The rule order matters: on a tie the first rule wins.
	ttRules = []*ttRule{
		yesterday, now, noon, midnightOrToday, tomorrow, timestamp,
		firstOrLastDay, backOrFrontOf, timeTiny12, timeShort12, timeLong12,
		mssqltime, oracledate, timeShort24, timeLong24, iso8601long,
		gnuNoColon, iso8601noColon, americanShort, american, iso8601date4,
		iso8601dateSlash, dateSlash, gnuDateShortOrIso8601date2,
		gnuDateShorter, dateFull, pointedDate4, pointedDate2, dateNoDay,
		dateNoDayRev, dateTextual, dateNoYear, dateNoYearRev, dateNoColon,
		xmlRpc, xmlRpcNoColon, soap, wddx, exif, pgydotd, isoWeekDay,
		pgTextShort, pgTextReverse, clf, year4, ago, dayText,
		relativeTextWeek, relativeText, monthFullOrMonthAbbr, tzCorrection,
		tzAbbr, dateShortWithTimeShort12, dateShortWithTimeLong12,
		dateShortWithTimeShort, dateShortWithTimeLong, relative, whitespace,
	}
}

func applyRelativeUnit(r *ttResult, relUnit string, amount float64) {
	switch strings.ToLower(relUnit) {
	case "sec", "secs", "second", "seconds":
		r.rs += amount
	case "min", "mins", "minute", "minutes":
		r.ri += amount
	case "hour", "hours":
		r.rh += amount
	case "day", "days":
		r.rd += amount
	case "fortnight", "fortnights", "forthnight", "forthnights":
		r.rd += amount * 14
	case "week", "weeks":
		r.rd += amount * 7
	case "month", "months":
		r.rm += amount
	case "year", "years":
		r.ry += amount
	case "mon", "monday", "tue", "tuesday", "wed", "wednesday", "thu",
		"thursday", "fri", "friday", "sat", "saturday", "sun", "sunday":
		r.resetTime()
		r.weekday = lookupWeekday(relUnit, 7)
		r.weekdayBehavior = 1
		if amount > 0 {
			r.rd += (amount - 1) * 7
		} else {
			r.rd += amount * 7
		}
	case "weekday", "weekdays":
		// Not implemented by the original either.
	}
}

// substr mirrors String.prototype.substr for the uses in strtotime.
func substr(s string, start, length int) string {
	units := toUTF16(s)
	if start > len(units) {
		return ""
	}
	end := start + length
	if end > len(units) {
		end = len(units)
	}
	return fromUTF16(units[start:end])
}

// indexToGroups converts the index pairs of a submatch into groups.
func indexToGroups(s string, idx []int) []group {
	out := make([]group, len(idx)/2)
	for i := 0; i < len(idx); i += 2 {
		if idx[i] < 0 {
			out[i/2] = noGroup
			continue
		}
		out[i/2] = g(s[idx[i]:idx[i+1]])
	}
	return out
}

// strtotime implements the strtotime function of locutus. The second result
// is false when the original returns false.
func strtotime(str string, now float64, hasNow bool) (float64, bool) {
	nowSeconds := now
	if !hasNow {
		nowSeconds = math.Floor(float64(time.Now().UnixMilli()) / 1000)
	}

	result := newTTResult()

	for len(str) > 0 {
		var longestMatch []group
		var finalRule *ttRule

		for _, rule := range ttRules {
			idx := rule.re.FindStringSubmatchIndex(str)
			if idx == nil {
				continue
			}
			m := indexToGroups(str, idx)
			if longestMatch == nil || len(m[0].s) > len(longestMatch[0].s) {
				longestMatch = m
				finalRule = rule
			}
		}

		if finalRule == nil || longestMatch == nil {
			return 0, false
		}

		if finalRule.callback != nil && !finalRule.callback(result, longestMatch) {
			return 0, false
		}

		str = str[len(longestMatch[0].s):]
	}

	d := result.toDate(newDateFromMS(nowSeconds * 1000))
	return math.Floor(d.getTime() / 1000), true
}
