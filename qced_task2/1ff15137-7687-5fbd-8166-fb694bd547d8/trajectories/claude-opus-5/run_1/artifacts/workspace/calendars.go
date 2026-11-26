package temporal

import "math"

// The conversions in this file reproduce the calendar computations of the ICU
// library, which the JavaScript implementation reaches through
// Intl.DateTimeFormat.

// julianDayFromEpochDays converts days since the Unix epoch to a Julian day
// number.
func julianDayFromEpochDays(days int64) int64 { return days + 2440588 }

func epochDaysOf(iso isoDate) int64 {
	return isoDateToEpochDaysInt(iso.year, iso.month, iso.day)
}

// ---------------------------------------------------------------------------
// Hebrew
// ---------------------------------------------------------------------------

var hebrewMonthStart = [14][3]int64{
	{0, 0, 0}, {30, 30, 30}, {59, 59, 60}, {88, 89, 90}, {117, 118, 119},
	{147, 148, 149}, {147, 148, 149}, {176, 177, 178}, {206, 207, 208},
	{235, 236, 237}, {265, 266, 267}, {294, 295, 296}, {324, 325, 326}, {353, 354, 355},
}

var hebrewLeapMonthStart = [14][3]int64{
	{0, 0, 0}, {30, 30, 30}, {59, 59, 60}, {88, 89, 90}, {117, 118, 119},
	{147, 148, 149}, {177, 178, 179}, {206, 207, 208}, {236, 237, 238},
	{265, 266, 267}, {295, 296, 297}, {324, 325, 326}, {354, 355, 356}, {383, 384, 385},
}

func hebrewIsLeapYear(year int) bool {
	cycleYear := (7*year + 1) % 19
	if cycleYear < 0 {
		cycleYear += 19
	}
	return cycleYear < 7
}

// hebrewElapsedDays returns the number of days from the Hebrew epoch to the
// molad of Tishri of a Hebrew year, postponed off the weekdays on which the
// year may not begin. The remainder of the weekday test is truncated towards
// zero, as the reference implementation's C library does, which makes the
// result differ from the mathematical calendar for years before the epoch.
func hebrewElapsedDays(year int) int64 {
	y := int64(year)
	months := floorDiv(235*y-234, 19)
	parts := 12084 + 13753*months
	days := 29*months + floorDiv(parts, 25920)
	if (3*(days+1))%7 < 3 {
		days++
	}
	return days
}

// hebrewStartOfYear returns the day before 1 Tishri of a Hebrew year, counted
// from the Hebrew epoch, after the corrections that rule out year lengths of
// 356 and 382 days.
func hebrewStartOfYear(year int) int64 {
	days := hebrewElapsedDays(year)
	if hebrewElapsedDays(year+1)-days == 356 {
		return days + 2
	}
	if days-hebrewElapsedDays(year-1) == 382 {
		return days + 1
	}
	return days
}

func hebrewYearLength(year int) int64 {
	return hebrewStartOfYear(year+1) - hebrewStartOfYear(year)
}

func hebrewYearType(year int) int {
	yearLength := hebrewYearLength(year)
	if yearLength > 380 {
		yearLength -= 30
	}
	switch yearLength {
	case 353:
		return 0
	case 354:
		return 1
	case 355:
		return 2
	}
	return 1
}

// hebrewFromEpochDays converts days since the Unix epoch to a Hebrew date,
// with the month numbered as ICU numbers it (0 = Tishri).
func hebrewFromEpochDays(epochDays int64) (year, icuMonth, day int) {
	d := julianDayFromEpochDays(epochDays) - 347997
	m := math.Floor(float64(d) * 25920.0 / 765433.0)
	year = int(math.Floor((19*m+234)/235) + 1)
	ys := hebrewStartOfYear(year)
	dayOfYear := d - ys
	for dayOfYear < 1 {
		year--
		ys = hebrewStartOfYear(year)
		dayOfYear = d - ys
	}
	yearType := hebrewYearType(year)
	table := &hebrewMonthStart
	if hebrewIsLeapYear(year) {
		table = &hebrewLeapMonthStart
	}
	month := 0
	for month < 13 && dayOfYear > table[month][yearType] {
		month++
	}
	month--
	dayOfMonth := dayOfYear - table[month][yearType]
	return year, month, int(dayOfMonth)
}

type hebrewHooks struct{ baseHooks }

func (hebrewHooks) id() string { return "hebrew" }

func (hebrewHooks) calendarType() string { return "lunisolar" }

func (hebrewHooks) eras() []inputEra {
	return []inputEra{{code: "am", isoEpoch: &isoDate{year: -3760, month: 9, day: 8}}}
}

func (hebrewHooks) inLeapYear(h *helper, date fullCalendarDate) bool {
	return hebrewIsLeapYear(date.year.v)
}

func (k hebrewHooks) monthsInYear(h *helper, date fullCalendarDate) int {
	if k.inLeapYear(h, date) {
		return 13
	}
	return 12
}

// hebrewMonthLengths is the polyfill's table of month lengths by month code,
// with [minimum, maximum] for the months that vary.
var hebrewMonthLengths = map[string][2]int{
	"M01":  {30, 30},
	"M02":  {29, 30},
	"M03":  {29, 30},
	"M04":  {29, 29},
	"M05":  {30, 30},
	"M05L": {30, 30},
	"M06":  {29, 29},
	"M07":  {30, 30},
	"M08":  {29, 29},
	"M09":  {30, 30},
	"M10":  {29, 29},
	"M11":  {30, 30},
	"M12":  {29, 29},
}

func hebrewGetMonthCode(year, month int) string {
	if hebrewIsLeapYear(year) {
		if month == 6 {
			return createMonthCode(5, true)
		}
		if month < 6 {
			return createMonthCode(month, false)
		}
		return createMonthCode(month-1, false)
	}
	return createMonthCode(month, false)
}

func (hebrewHooks) minMaxMonthLength(date fullCalendarDate, minOrMax int) int {
	monthCode := date.monthCode
	if !monthCode.ok {
		monthCode = ostr(hebrewGetMonthCode(date.year.v, date.month.v))
	}
	lengths, ok := hebrewMonthLengths[monthCode.v]
	assert(ok, "missing daysInMonth for Hebrew month "+monthCode.v)
	return lengths[minOrMax]
}

func (k hebrewHooks) minimumMonthLength(h *helper, date fullCalendarDate) int {
	return k.minMaxMonthLength(date, 0)
}

func (k hebrewHooks) maximumMonthLength(h *helper, date fullCalendarDate) int {
	return k.minMaxMonthLength(date, 1)
}

func (hebrewHooks) maxLengthOfMonthCodeInAnyYear(monthCode string) int {
	lengths, ok := hebrewMonthLengths[monthCode]
	assert(ok, "missing daysInMonth for Hebrew month "+monthCode)
	return lengths[1]
}

func (hebrewHooks) estimateIsoDate(h *helper, date fullCalendarDate) isoDate {
	return isoDate{year: date.year.v - 3760, month: 1, day: 1}
}

func (hebrewHooks) icuFields(h *helper, iso isoDate) icuDateFields {
	year, icuMonth, day := hebrewFromEpochDays(epochDaysOf(iso))
	month := icuMonth + 1
	if !hebrewIsLeapYear(year) && icuMonth >= 6 {
		month = icuMonth
	}
	return icuDateFields{
		era:     ostr("am"),
		eraYear: of(float64(year)),
		month:   oi(month),
		day:     oi(day),
	}
}

func (k hebrewHooks) adjustCalendarDateOverride(h *helper, date fullCalendarDate, overflow string, fromLegacyDate bool) (fullCalendarDate, bool) {
	completed := h.completeEraYear(date)
	era, eraYear := completed.era, completed.eraYear
	year := completed.year
	month := completed.month
	monthCode := completed.monthCode
	day := completed.day

	if fromLegacyDate {
		result := fullCalendarDate{
			year: year, month: month, day: day,
			monthCode: ostr(hebrewGetMonthCode(year.v, month.v)),
			era:       era, eraYear: eraYear,
		}
		return result, true
	}

	h.validateCalendarDate(date)
	if !month.ok {
		assert(monthCode.ok, "monthCode must exist")
		monthNumber, isLeapMonth := parseMonthCode(monthCode.v)
		if isLeapMonth {
			if monthNumber != 5 {
				throwRangeError("Hebrew leap month must have monthCode M05L, not %s", monthCode.v)
			}
			month = oi(6)
			if !hebrewIsLeapYear(year.v) {
				if overflow == "reject" {
					throwRangeError("Hebrew monthCode M05L is invalid in year %d which is not a leap year", year.v)
				}
				month = oi(6)
				monthCode = ostr("M06")
			}
		} else {
			month = oi(monthNumber)
			if hebrewIsLeapYear(year.v) && month.v >= 6 {
				month = oi(month.v + 1)
			}
			largestMonth := 12
			if hebrewIsLeapYear(year.v) {
				largestMonth = 13
			}
			if month.v < 1 || month.v > largestMonth {
				throwRangeError("Invalid monthCode: %s", monthCode.v)
			}
		}
	} else {
		monthsInYear := 12
		if hebrewIsLeapYear(year.v) {
			monthsInYear = 13
		}
		if overflow == "reject" {
			rejectToRange(float64(month.v), 1, float64(monthsInYear))
			rejectToRange(float64(day.v), 1, float64(k.maximumMonthLength(h, fullCalendarDate{year: year, month: month})))
		} else {
			month = oi(constrainToRangeInt(month.v, 1, monthsInYear))
			day = oi(constrainToRangeInt(day.v, 1, k.maximumMonthLength(h, fullCalendarDate{year: year, month: month})))
		}
		if !monthCode.ok {
			monthCode = ostr(hebrewGetMonthCode(year.v, month.v))
		} else {
			calculated := hebrewGetMonthCode(year.v, month.v)
			if calculated != monthCode.v {
				throwRangeError("monthCode %s doesn't correspond to month %d in Hebrew year %d",
					monthCode.v, month.v, year.v)
			}
		}
	}
	result := date
	result.day = day
	result.month = month
	result.monthCode = monthCode
	result.year = year
	result.era = era
	result.eraYear = eraYear
	return result, true
}

// ---------------------------------------------------------------------------
// Islamic (tabular civil, tabular astronomical, and Umm al-Qura)
// ---------------------------------------------------------------------------

const islamicCivilEpochDays = -492148 // ISO 622-07-19
const islamicTblaEpochDays = -492149  // ISO 622-07-18

func islamicMonthStart(year, month0 int) int64 {
	y := int64(year)
	return int64(math.Ceil(29.5*float64(month0))) + 354*(y-1) + floorDiv(11*y+3, 30)
}

// islamicCivilFromDays converts days since the Islamic epoch to a tabular
// Islamic date.
func islamicCivilFromDays(days int64) (year, month0, day int) {
	year = int(floorDiv(30*days+10646, 10631))
	m := int(math.Ceil(float64(days-29-islamicMonthStart(year, 0)) / 29.5))
	if m > 11 {
		m = 11
	}
	if m < 0 {
		m = 0
	}
	month0 = m
	day = int(days-islamicMonthStart(year, month0)) + 1
	return year, month0, day
}

// umalquraFromEpochDays converts days since the Unix epoch to an Umm al-Qura
// date, falling back to the tabular calculation outside the tabulated years.
func umalquraFromEpochDays(epochDays int64) (year, month0, day int) {
	first := int64(umalquraYearStart[0])
	last := int64(umalquraYearStart[len(umalquraYearStart)-1])
	if epochDays < first || epochDays > last {
		return islamicCivilFromDays(epochDays - islamicCivilEpochDays)
	}
	// Find the tabulated year containing this day.
	lo, hi := 0, len(umalquraMonthLengths)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if int64(umalquraYearStart[mid]) <= epochDays {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	year = umalquraFirstYear + lo
	dayOfYear := int(epochDays - int64(umalquraYearStart[lo]))
	mask := umalquraMonthLengths[lo]
	for month0 = 0; month0 < 12; month0++ {
		length := 29
		if mask&(1<<uint(month0)) != 0 {
			length = 30
		}
		if dayOfYear < length {
			break
		}
		dayOfYear -= length
	}
	if month0 > 11 {
		month0 = 11
	}
	return year, month0, dayOfYear + 1
}

type islamicHooks struct {
	baseHooks
	calendarID string
	epochDay   int // day of July 622 at which the era starts
	tabular    bool
}

func (k islamicHooks) id() string { return k.calendarID }

func (islamicHooks) calendarType() string { return "lunar" }

func (k islamicHooks) eras() []inputEra {
	return []inputEra{
		{code: "ah", isoEpoch: &isoDate{year: 622, month: 7, day: k.epochDay}},
		{code: "bh", reverseOf: "ah"},
	}
}

func (islamicHooks) inLeapYear(h *helper, date fullCalendarDate) bool {
	startOfYearCalendar := fullCalendarDate{year: date.year, month: oi(1), monthCode: ostr("M01"), day: oi(1)}
	startOfNextYearCalendar := fullCalendarDate{year: oi(date.year.v + 1), month: oi(1), monthCode: ostr("M01"), day: oi(1)}
	return h.calendarDaysUntil(startOfYearCalendar, startOfNextYearCalendar) == 355
}

func (islamicHooks) monthsInYear(h *helper, date fullCalendarDate) int { return 12 }

func (islamicHooks) minimumMonthLength(h *helper, date fullCalendarDate) int { return 29 }

func (islamicHooks) maximumMonthLength(h *helper, date fullCalendarDate) int { return 30 }

var islamicTabularMonthLengths = [13]int{0, 30, 29, 30, 29, 30, 29, 30, 29, 30, 29, 30, 30}

func (k islamicHooks) maxLengthOfMonthCodeInAnyYear(monthCode string) int {
	if !k.tabular {
		return 30
	}
	month, _ := parseMonthCode(monthCode)
	return islamicTabularMonthLengths[month]
}

const daysPerIslamicYear = 354 + 11.0/30.0
const daysPerISOYear = 365.2425

func (k islamicHooks) estimateIsoDate(h *helper, date fullCalendarDate) isoDate {
	adjusted := h.adjustCalendarDate(date, "constrain", false)
	year := adjusted.year.v
	return isoDate{
		year:  int(math.Floor(float64(year)*daysPerIslamicYear/daysPerISOYear)) + 622,
		month: 1, day: 1,
	}
}

func (k islamicHooks) icuFields(h *helper, iso isoDate) icuDateFields {
	epochDays := epochDaysOf(iso)
	var year, month0, day int
	switch k.calendarID {
	case "islamic-umalqura":
		year, month0, day = umalquraFromEpochDays(epochDays)
	case "islamic-tbla":
		year, month0, day = islamicCivilFromDays(epochDays - islamicTblaEpochDays)
	default:
		year, month0, day = islamicCivilFromDays(epochDays - islamicCivilEpochDays)
	}
	return icuDateFields{
		era:     ostr("ah"),
		eraYear: of(float64(year)),
		month:   oi(month0 + 1),
		day:     oi(day),
	}
}

// ---------------------------------------------------------------------------
// Persian
// ---------------------------------------------------------------------------

const persianEpochJD = 1948320

var persianNumDays = [12]int64{0, 31, 62, 93, 124, 155, 186, 216, 246, 276, 306, 336}

// persianYearStart returns the number of days from the Unix epoch to
// 1 Farvardin of a Persian year.
func persianYearStart(year int) int64 {
	start := persianEpochJD - 2440588 + 365*int64(year-1) + floorDiv(8*int64(year)+21, 33)
	if persianEarlyYears[year] {
		start--
	}
	return start
}

func persianFromEpochDays(epochDays int64) (year, month0, day int) {
	daysSinceEpoch := julianDayFromEpochDays(epochDays) - persianEpochJD
	year = int(floorDiv(33*daysSinceEpoch+3, 12053)) + 1
	for epochDays < persianYearStart(year) {
		year--
	}
	for epochDays >= persianYearStart(year+1) {
		year++
	}
	dayOfYear := epochDays - persianYearStart(year)
	if dayOfYear < 216 {
		month0 = int(dayOfYear / 31)
	} else {
		month0 = int((dayOfYear - 6) / 30)
	}
	day = int(dayOfYear-persianNumDays[month0]) + 1
	return year, month0, day
}

type persianHooks struct{ baseHooks }

func (persianHooks) id() string { return "persian" }

func (persianHooks) calendarType() string { return "solar" }

func (persianHooks) eras() []inputEra {
	return []inputEra{{code: "ap", isoEpoch: &isoDate{year: 622, month: 3, day: 22}}}
}

func (persianHooks) inLeapYear(h *helper, date fullCalendarDate) bool {
	return h.daysInMonth(fullCalendarDate{year: date.year, month: oi(12), day: oi(1)}) == 30
}

func (persianHooks) monthsInYear(h *helper, date fullCalendarDate) int { return 12 }

func (persianHooks) minimumMonthLength(h *helper, date fullCalendarDate) int {
	if date.month.v == 12 {
		return 29
	}
	if date.month.v <= 6 {
		return 31
	}
	return 30
}

func (persianHooks) maximumMonthLength(h *helper, date fullCalendarDate) int {
	if date.month.v == 12 {
		return 30
	}
	if date.month.v <= 6 {
		return 31
	}
	return 30
}

func (persianHooks) maxLengthOfMonthCodeInAnyYear(monthCode string) int {
	month, _ := parseMonthCode(monthCode)
	if month <= 6 {
		return 31
	}
	return 30
}

func (persianHooks) estimateIsoDate(h *helper, date fullCalendarDate) isoDate {
	adjusted := h.adjustCalendarDate(date, "constrain", false)
	return isoDate{year: adjusted.year.v + 621, month: 1, day: 1}
}

func (persianHooks) icuFields(h *helper, iso isoDate) icuDateFields {
	year, month0, day := persianFromEpochDays(epochDaysOf(iso))
	return icuDateFields{
		era:     ostr("ap"),
		eraYear: of(float64(year)),
		month:   oi(month0 + 1),
		day:     oi(day),
	}
}

// ---------------------------------------------------------------------------
// Indian
// ---------------------------------------------------------------------------

const indianEraStart = 78
const indianYearStart = 80

func indianFromEpochDays(epochDays int64) (year, month0, day int) {
	gy, _, _ := civilFromDays(epochDays)
	gregorianYear := int(gy)
	indianYear := gregorianYear - indianEraStart
	jdAtStartOfGregYear := daysFromCivil(gy, 1, 1)
	yday := int(epochDays - jdAtStartOfGregYear)

	var leapMonth int
	if yday < indianYearStart {
		indianYear -= 1
		if isGregorianLeapYear(gregorianYear - 1) {
			leapMonth = 31
		} else {
			leapMonth = 30
		}
		yday += leapMonth + (31 * 5) + (30 * 3) + 10
	} else {
		if isGregorianLeapYear(gregorianYear) {
			leapMonth = 31
		} else {
			leapMonth = 30
		}
		yday -= indianYearStart
	}

	if yday < leapMonth {
		month0 = 0
		day = yday + 1
	} else {
		mday := yday - leapMonth
		if mday < 31*5 {
			month0 = mday/31 + 1
			day = mday%31 + 1
		} else {
			mday -= 31 * 5
			month0 = mday/30 + 6
			day = mday%30 + 1
		}
	}
	return indianYear, month0, day
}

type indianMonthInfo struct {
	length, month, day int
	leapLength         int
	leapMonth, leapDay int
	nextYear           bool
}

var indianMonths = map[int]indianMonthInfo{
	1:  {length: 30, month: 3, day: 22, leapLength: 31, leapMonth: 3, leapDay: 21},
	2:  {length: 31, month: 4, day: 21},
	3:  {length: 31, month: 5, day: 22},
	4:  {length: 31, month: 6, day: 22},
	5:  {length: 31, month: 7, day: 23},
	6:  {length: 31, month: 8, day: 23},
	7:  {length: 30, month: 9, day: 23},
	8:  {length: 30, month: 10, day: 23},
	9:  {length: 30, month: 11, day: 22},
	10: {length: 30, month: 12, day: 22},
	11: {length: 30, month: 1, day: 21, nextYear: true},
	12: {length: 30, month: 2, day: 20, nextYear: true},
}

type indianHooks struct{ baseHooks }

func (indianHooks) id() string { return "indian" }

func (indianHooks) calendarType() string { return "solar" }

func (indianHooks) eras() []inputEra {
	return []inputEra{{code: "shaka", isoEpoch: &isoDate{year: 79, month: 3, day: 23}}}
}

func (indianHooks) inLeapYear(h *helper, date fullCalendarDate) bool {
	return isGregorianLeapYear(date.year.v + 78)
}

func (indianHooks) monthsInYear(h *helper, date fullCalendarDate) int { return 12 }

func (k indianHooks) getMonthInfo(h *helper, date fullCalendarDate) (length, month, day int, nextYear bool) {
	info, ok := indianMonths[date.month.v]
	assert(ok, "getMonthInfo called on date with invalid month")
	if k.inLeapYear(h, date) && info.leapLength != 0 {
		return info.leapLength, info.leapMonth, info.leapDay, info.nextYear
	}
	return info.length, info.month, info.day, info.nextYear
}

func (k indianHooks) minimumMonthLength(h *helper, date fullCalendarDate) int {
	length, _, _, _ := k.getMonthInfo(h, date)
	return length
}

func (k indianHooks) maximumMonthLength(h *helper, date fullCalendarDate) int {
	length, _, _, _ := k.getMonthInfo(h, date)
	return length
}

func (indianHooks) maxLengthOfMonthCodeInAnyYear(monthCode string) int {
	month, _ := parseMonthCode(monthCode)
	info := indianMonths[month]
	if info.leapLength != 0 {
		return info.leapLength
	}
	return info.length
}

func (k indianHooks) estimateIsoDate(h *helper, date fullCalendarDate) isoDate {
	calendarDate := h.adjustCalendarDate(date, "constrain", false)
	_, isoMonth, isoDay, nextYear := k.getMonthInfo(h, calendarDate)
	isoYear := calendarDate.year.v + 78
	if nextYear {
		isoYear++
	}
	return addDaysToISODate(isoDate{year: isoYear, month: isoMonth, day: isoDay}, calendarDate.day.v-1)
}

func (indianHooks) reviseIntlEra(h *helper, era optStr, eraYear optFloat, iso isoDate) (optStr, optFloat, bool) {
	return ostr("shaka"), eraYear, true
}

func (indianHooks) icuFields(h *helper, iso isoDate) icuDateFields {
	year, month0, day := indianFromEpochDays(epochDaysOf(iso))
	return icuDateFields{
		era:     ostr("saka"),
		eraYear: of(float64(year)),
		month:   oi(month0 + 1),
		day:     oi(day),
	}
}

// ---------------------------------------------------------------------------
// Coptic and Ethiopic
// ---------------------------------------------------------------------------

const copticEpochJD = 1824665
const ethiopicEpochJD = 1723856
const ameteMihretDelta = 5500

// cecFromJD implements ICU's CECalendar::jdToCE.
func cecFromJD(julianDay int64, jdEpochOffset int64) (year, month0, day int) {
	diff := julianDay - jdEpochOffset
	c4 := floorDiv(diff, 1461)
	r4 := diff - c4*1461
	year = int(4*c4 + (r4/365 - r4/1460))
	doy := r4 % 365
	if r4 == 1460 {
		doy = 365
	}
	month0 = int(doy / 30)
	day = int(doy%30) + 1
	return year, month0, day
}

type orthodoxKind int

const (
	orthodoxCoptic orthodoxKind = iota
	orthodoxEthiopic
	orthodoxEthioaa
)

type orthodoxHooks struct {
	baseHooks
	kind orthodoxKind
}

func (k orthodoxHooks) id() string {
	switch k.kind {
	case orthodoxCoptic:
		return "coptic"
	case orthodoxEthiopic:
		return "ethiopic"
	}
	return "ethioaa"
}

func (orthodoxHooks) calendarType() string { return "solar" }

func (k orthodoxHooks) eras() []inputEra {
	switch k.kind {
	case orthodoxCoptic:
		return []inputEra{
			{code: "am", isoEpoch: &isoDate{year: 284, month: 8, day: 29}},
			{code: "era0", reverseOf: "am", skip: true},
		}
	case orthodoxEthiopic:
		return []inputEra{
			{code: "aa", isoEpoch: &isoDate{year: -5492, month: 7, day: 17}, anchorEpoch: &isoDate{year: -5499}},
			{code: "am", isoEpoch: &isoDate{year: 8, month: 8, day: 27}},
		}
	}
	return []inputEra{{code: "aa", isoEpoch: &isoDate{year: -5492, month: 7, day: 17}}}
}

func (orthodoxHooks) inLeapYear(h *helper, date fullCalendarDate) bool {
	return (date.year.v+1)%4 == 0
}

func (orthodoxHooks) monthsInYear(h *helper, date fullCalendarDate) int { return 13 }

func (k orthodoxHooks) minimumMonthLength(h *helper, date fullCalendarDate) int {
	if date.month.v == 13 {
		if k.inLeapYear(h, date) {
			return 6
		}
		return 5
	}
	return 30
}

func (k orthodoxHooks) maximumMonthLength(h *helper, date fullCalendarDate) int {
	return k.minimumMonthLength(h, date)
}

func (orthodoxHooks) maxLengthOfMonthCodeInAnyYear(monthCode string) int {
	if monthCode == "M13" {
		return 6
	}
	return 30
}

func (k orthodoxHooks) estimateIsoDate(h *helper, date fullCalendarDate) isoDate {
	calendarDate := h.adjustCalendarDate(date, "constrain", false)
	anchorEra := h.anchorEra
	isoYearEstimate := calendarDate.year.v + anchorEra.isoEpoch.year - anchorEra.startingYear
	return regulateISODate(isoYearEstimate, calendarDate.month.v, calendarDate.day.v, "constrain")
}

func (k orthodoxHooks) reviseIntlEra(h *helper, era optStr, eraYear optFloat, iso isoDate) (optStr, optFloat, bool) {
	if k.kind != orthodoxCoptic {
		return optStr{}, optFloat{}, false
	}
	if era.ok && era.v == "era0" {
		return ostr("am"), of(1 - eraYear.v), true
	}
	return ostr("am"), eraYear, true
}

func (k orthodoxHooks) icuFields(h *helper, iso isoDate) icuDateFields {
	jd := julianDayFromEpochDays(epochDaysOf(iso))
	switch k.kind {
	case orthodoxCoptic:
		eyear, month0, day := cecFromJD(jd, copticEpochJD)
		fields := icuDateFields{month: oi(month0 + 1), day: oi(day)}
		if eyear <= 0 {
			// ICU reports the reverse-signed era, which has no name in the
			// en-US locale data.
			fields.eraYear = of(float64(1 - eyear))
		} else {
			fields.era = ostr("am")
			fields.eraYear = of(float64(eyear))
		}
		return fields
	case orthodoxEthiopic:
		eyear, month0, day := cecFromJD(jd, ethiopicEpochJD)
		fields := icuDateFields{month: oi(month0 + 1), day: oi(day)}
		if eyear > 0 {
			fields.era = ostr("am")
			fields.eraYear = of(float64(eyear))
		} else {
			fields.era = ostr("aa")
			fields.eraYear = of(float64(eyear + ameteMihretDelta))
		}
		return fields
	}
	eyear, month0, day := cecFromJD(jd, ethiopicEpochJD)
	return icuDateFields{
		era:     ostr("aa"),
		eraYear: of(float64(eyear + ameteMihretDelta)),
		month:   oi(month0 + 1),
		day:     oi(day),
	}
}

// ---------------------------------------------------------------------------
// Calendars that share the months and days of the ISO calendar
// ---------------------------------------------------------------------------

type gregorianLikeHooks struct {
	baseHooks
	calendarID  string
	eraData     []inputEra
	midYearEras bool
}

func (k gregorianLikeHooks) id() string { return k.calendarID }

func (gregorianLikeHooks) calendarType() string { return "solar" }

func (k gregorianLikeHooks) eras() []inputEra { return k.eraData }

func (k gregorianLikeHooks) erasBeginMidYear() bool { return k.midYearEras }

func (k gregorianLikeHooks) inLeapYear(h *helper, date fullCalendarDate) bool {
	iso := k.estimateIsoDate(h, fullCalendarDate{year: date.year, month: oi(1), day: oi(1)})
	return isGregorianLeapYear(iso.year)
}

func (gregorianLikeHooks) monthsInYear(h *helper, date fullCalendarDate) int { return 12 }

func (k gregorianLikeHooks) minimumMonthLength(h *helper, date fullCalendarDate) int {
	month := date.month.v
	if month == 2 {
		if k.inLeapYear(h, date) {
			return 29
		}
		return 28
	}
	if month == 4 || month == 6 || month == 9 || month == 11 {
		return 30
	}
	return 31
}

func (k gregorianLikeHooks) maximumMonthLength(h *helper, date fullCalendarDate) int {
	return k.minimumMonthLength(h, date)
}

var gregorianMaxMonthLengths = [12]int{31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

func (gregorianLikeHooks) maxLengthOfMonthCodeInAnyYear(monthCode string) int {
	month, _ := parseMonthCode(monthCode)
	return gregorianMaxMonthLengths[month-1]
}

func (k gregorianLikeHooks) estimateIsoDate(h *helper, date fullCalendarDate) isoDate {
	calendarDate := h.adjustCalendarDate(date, "constrain", false)
	anchorEra := h.anchorEra
	isoYearEstimate := calendarDate.year.v + anchorEra.isoEpoch.year - anchorEra.startingYear
	return regulateISODate(isoYearEstimate, calendarDate.month.v, calendarDate.day.v, "constrain")
}

// isoToCalendarDateOverride bypasses ICU: these calendars have the same
// months and days as the ISO calendar.
func (k gregorianLikeHooks) isoToCalendarDateOverride(h *helper, iso isoDate) (fullCalendarDate, bool) {
	monthCode := createMonthCode(iso.month, false)
	year := iso.year - h.anchorEra.isoEpoch.year + 1
	date := fullCalendarDate{
		year:      oi(year),
		month:     oi(iso.month),
		monthCode: ostr(monthCode),
		day:       oi(iso.day),
	}
	return h.completeEraYear(date), true
}

func (gregorianLikeHooks) icuFields(h *helper, iso isoDate) icuDateFields {
	assertNotReached("ICU fields are not used by calendars with ISO months and days")
	return icuDateFields{}
}

// ---------------------------------------------------------------------------
// Registration
// ---------------------------------------------------------------------------

func registerNonISOCalendar(hooks calendarHooks) {
	h := newHelper(hooks)
	calendarImpls[hooks.id()] = nonISOCalendar{h: h}
}

func init() {
	registerNonISOCalendar(hebrewHooks{})
	registerNonISOCalendar(persianHooks{})
	registerNonISOCalendar(indianHooks{})
	registerNonISOCalendar(orthodoxHooks{kind: orthodoxCoptic})
	registerNonISOCalendar(orthodoxHooks{kind: orthodoxEthiopic})
	registerNonISOCalendar(orthodoxHooks{kind: orthodoxEthioaa})
	registerNonISOCalendar(islamicHooks{calendarID: "islamic-umalqura", epochDay: 20, tabular: false})
	registerNonISOCalendar(islamicHooks{calendarID: "islamic-tbla", epochDay: 19, tabular: true})
	registerNonISOCalendar(islamicHooks{calendarID: "islamic-civil", epochDay: 20, tabular: true})
	registerNonISOCalendar(gregorianLikeHooks{
		calendarID: "roc",
		eraData: []inputEra{
			{code: "roc", isoEpoch: &isoDate{year: 1912, month: 1, day: 1}},
			{code: "broc", reverseOf: "roc"},
		},
	})
	registerNonISOCalendar(gregorianLikeHooks{
		calendarID: "buddhist",
		eraData:    []inputEra{{code: "be", isoEpoch: &isoDate{year: -542, month: 1, day: 1}}},
	})
	registerNonISOCalendar(gregorianLikeHooks{
		calendarID: "gregory",
		eraData: []inputEra{
			{code: "ce", isoEpoch: &isoDate{year: 1, month: 1, day: 1}},
			{code: "bce", reverseOf: "ce"},
		},
	})
	registerNonISOCalendar(gregorianLikeHooks{
		calendarID:  "japanese",
		midYearEras: true,
		eraData: []inputEra{
			{code: "reiwa", isoEpoch: &isoDate{year: 2019, month: 5, day: 1}, anchorEpoch: &isoDate{year: 2019, month: 5, day: 1}},
			{code: "heisei", isoEpoch: &isoDate{year: 1989, month: 1, day: 8}, anchorEpoch: &isoDate{year: 1989, month: 1, day: 8}},
			{code: "showa", isoEpoch: &isoDate{year: 1926, month: 12, day: 25}, anchorEpoch: &isoDate{year: 1926, month: 12, day: 25}},
			{code: "taisho", isoEpoch: &isoDate{year: 1912, month: 7, day: 30}, anchorEpoch: &isoDate{year: 1912, month: 7, day: 30}},
			{code: "meiji", isoEpoch: &isoDate{year: 1873, month: 1, day: 1}, anchorEpoch: &isoDate{year: 1873}, startingYear: oi(6)},
			{code: "ce", isoEpoch: &isoDate{year: 1, month: 1, day: 1}},
			{code: "bce", reverseOf: "ce"},
		},
	})
}
