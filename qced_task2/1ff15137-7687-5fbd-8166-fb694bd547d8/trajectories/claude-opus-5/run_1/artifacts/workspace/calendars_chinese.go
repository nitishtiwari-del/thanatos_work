package temporal

import (
	"encoding/base64"
	"strconv"
	"strings"
	"sync"
)

// The Chinese and Dangi calendars are the only ones whose dates the reference
// implementation could not compute itself: it asked ICU for the date of every
// day it needed and assembled a year's months by probing at 30-day intervals.
// The tables below hold ICU's answers, and the month list is a port of that
// probing, so that the results — and the assertion failures that the probing
// produces for years far from the present — are the same.

// chineseMonth is one month of a tabulated year.
type chineseMonth struct {
	code   string
	length int
}

// chineseYear is the structure of one year of a lunisolar calendar.
type chineseYear struct {
	lengths   int // one bit per month, set for a month of 30 days
	leapIndex int // 1-based index of the leap month, or 0
	count     int // number of months
	// months holds the months of the few years whose months are neither 29
	// nor 30 days long.
	months []chineseMonth
}

func (y chineseYear) monthLength(index int) int {
	if y.months != nil {
		return y.months[index-1].length
	}
	if y.lengths&(1<<uint(index-1)) != 0 {
		return 30
	}
	return 29
}

func (y chineseYear) yearLength() int {
	total := 0
	for i := 1; i <= y.count; i++ {
		total += y.monthLength(i)
	}
	return total
}

// icuMonthOf returns the month of an index as ICU reports it, such as "5" or
// "5bis".
func (y chineseYear) icuMonthOf(index int) string {
	if y.months != nil {
		code := y.months[index-1].code
		number, leap := parseMonthCode(code)
		if leap {
			return itoa(number) + "bis"
		}
		return itoa(number)
	}
	number := index
	if y.leapIndex != 0 && index >= y.leapIndex {
		number = index - 1
	}
	if y.leapIndex == index {
		return itoa(number) + "bis"
	}
	return itoa(number)
}

// chineseTable decodes the tabulated structure of a lunisolar calendar.
type chineseTable struct {
	once   sync.Once
	source *chineseCalendarData
	years  []chineseYear
	starts []int64 // first day of each year, as days from the Unix epoch
}

var (
	chineseTableInstance = &chineseTable{source: &chineseData}
	dangiTableInstance   = &chineseTable{source: &dangiData}
)

func (t *chineseTable) load() {
	t.once.Do(func() {
		raw, err := base64.StdEncoding.DecodeString(t.source.packed)
		if err != nil {
			panic(&Error{Name: "Error", Message: "corrupt lunisolar calendar data"})
		}
		irregular := decodeIrregularYears(t.source.irregular)
		count := len(raw) / 3
		t.years = make([]chineseYear, count)
		t.starts = make([]int64, count+1)
		start := t.source.firstStart
		for i := 0; i < count; i++ {
			packed := int(raw[3*i]) | int(raw[3*i+1])<<8 | int(raw[3*i+2])<<16
			year := chineseYear{
				lengths:   packed & 0x1fff,
				leapIndex: (packed >> 13) & 0xf,
				count:     (packed >> 17) & 0xf,
			}
			if months, ok := irregular[t.source.firstYear+i]; ok {
				year.months = months
				year.count = len(months)
				year.leapIndex = 0
				for index, month := range months {
					if strings.HasSuffix(month.code, "L") {
						year.leapIndex = index + 1
					}
				}
			}
			t.years[i] = year
			t.starts[i] = start
			start += int64(year.yearLength())
		}
		t.starts[count] = start
	})
}

// decodeIrregularYears reads the "year:month=length,...;..." form of the
// generated data.
func decodeIrregularYears(text string) map[int][]chineseMonth {
	result := map[int][]chineseMonth{}
	if text == "" {
		return result
	}
	for _, entry := range strings.Split(text, ";") {
		yearText, monthsText, _ := strings.Cut(entry, ":")
		year, err := strconv.Atoi(yearText)
		if err != nil {
			panic(&Error{Name: "Error", Message: "corrupt lunisolar calendar data"})
		}
		var months []chineseMonth
		for _, monthText := range strings.Split(monthsText, ",") {
			icuMonth, lengthText, _ := strings.Cut(monthText, "=")
			length, err := strconv.Atoi(lengthText)
			if err != nil {
				panic(&Error{Name: "Error", Message: "corrupt lunisolar calendar data"})
			}
			leap := strings.HasSuffix(icuMonth, "bis")
			number, err := strconv.Atoi(strings.TrimSuffix(icuMonth, "bis"))
			if err != nil {
				panic(&Error{Name: "Error", Message: "corrupt lunisolar calendar data"})
			}
			months = append(months, chineseMonth{code: createMonthCode(number, leap), length: length})
		}
		result[year] = months
	}
	return result
}

// outOfRange reports the error that the reference implementation's runtime
// produces for dates that its lunisolar calendars cannot convert.
func (t *chineseTable) outOfRange() {
	throwTypeError("Internal error. Icu error.")
}

func (t *chineseTable) yearStructure(year int) chineseYear {
	t.load()
	index := year - t.source.firstYear
	if index < 0 || index >= len(t.years) {
		t.outOfRange()
	}
	return t.years[index]
}

// fieldsFromEpochDays converts a day to a year, month index and day of month,
// as ICU reports them.
func (t *chineseTable) fieldsFromEpochDays(epochDays int64) (year, monthIndex, day int) {
	t.load()
	if epochDays < t.starts[0] || epochDays > t.source.lastDay {
		t.outOfRange()
	}
	lo, hi := 0, len(t.years)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if t.starts[mid] <= epochDays {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	year = t.source.firstYear + lo
	structure := t.years[lo]
	dayOfYear := int(epochDays - t.starts[lo])
	for monthIndex = 1; monthIndex <= structure.count; monthIndex++ {
		length := structure.monthLength(monthIndex)
		if dayOfYear < length {
			break
		}
		dayOfYear -= length
	}
	if monthIndex > structure.count {
		monthIndex = structure.count
	}
	return year, monthIndex, dayOfYear + 1
}

// chineseMonthEntry is one month of the month list of a year.
type chineseMonthEntry struct {
	code        string
	daysInMonth int
}

// chineseMonthList is the result of the reference implementation's
// getMonthList: the months of one calendar year, indexed from one.
type chineseMonthList struct {
	entries      []chineseMonthEntry
	byCode       map[string]int
	monthsInYear int
}

type chineseMonthListKey struct {
	calendar string
	year     int
}

var chineseMonthListCache = map[chineseMonthListKey]chineseMonthList{}

// chineseHooks implements the Chinese and Dangi calendars.
type chineseHooks struct {
	baseHooks
	calendarID string
	table      *chineseTable
}

func (k chineseHooks) id() string { return k.calendarID }

func (chineseHooks) calendarType() string { return "lunisolar" }

// monthList reproduces the reference implementation's getMonthList, which
// probes the calendar at 30-day intervals from the middle of February and
// derives each month's length from the day numbers it reads.
func (k chineseHooks) monthList(year int) chineseMonthList {
	key := chineseMonthListKey{calendar: k.calendarID, year: year}
	if cached, ok := chineseMonthListCache[key]; ok {
		return cached
	}

	daysPastJan31 := 17
	februaryFirst := daysFromCivil(int64(year), 2, 1)
	read := func() (day int, monthString string, relatedYear int) {
		epochDay := februaryFirst + int64(daysPastJan31) - 1
		relatedYear, monthIndex, day := k.table.fieldsFromEpochDays(epochDay)
		return day, k.table.yearStructure(relatedYear).icuMonthOf(monthIndex), relatedYear
	}

	// Make sure that the probe is in the first month of the year.
	if _, monthString, _ := read(); monthString != "1" {
		daysPastJan31 += 29
	}
	probeDay, _, _ := read()

	// Back up to near the start of the first month, but not so near that
	// off-by-one issues matter.
	daysPastJan31 -= probeDay - 5

	list := chineseMonthList{byCode: map[string]int{}, entries: []chineseMonthEntry{{}}}
	monthIndex := 1
	oldDay := 0
	for {
		day, monthString, relatedYear := read()
		if monthIndex == 1 {
			assert(monthString == "1", "we didn't back up to the beginning of year "+itoa(year))
		}
		isLeapMonth := strings.HasSuffix(monthString, "bis")
		number, err := strconv.Atoi(strings.TrimSuffix(monthString, "bis"))
		if err != nil {
			throwRangeError("Unexpected month: %s", monthString)
		}
		monthCode := createMonthCode(number, isLeapMonth)
		if oldDay != 0 {
			list.entries[monthIndex-1].daysInMonth = oldDay + 30 - day
		}
		oldDay = day

		if relatedYear != year {
			break
		}
		list.entries = append(list.entries, chineseMonthEntry{code: monthCode})
		list.byCode[monthCode] = monthIndex
		monthIndex++
		daysPastJan31 += 30
	}
	list.monthsInYear = monthIndex - 1

	if len(chineseMonthListCache) > calendarCacheMaxEntries {
		chineseMonthListCache = map[chineseMonthListKey]chineseMonthList{}
	}
	chineseMonthListCache[key] = list
	return list
}

func (k chineseHooks) monthsInYear(h *helper, date fullCalendarDate) int {
	return k.monthList(date.year.v).monthsInYear
}

func (k chineseHooks) inLeapYear(h *helper, date fullCalendarDate) bool {
	return k.monthList(date.year.v).monthsInYear == 13
}

func (chineseHooks) minimumMonthLength(h *helper, date fullCalendarDate) int { return 29 }

func (chineseHooks) maximumMonthLength(h *helper, date fullCalendarDate) int { return 30 }

func (k chineseHooks) daysInMonthOverride(h *helper, date fullCalendarDate) (int, bool) {
	list := k.monthList(date.year.v)
	month := date.month.v
	assert(month >= 1 && month < len(list.entries), "Invalid month in lunisolar year")
	return list.entries[month].daysInMonth, true
}

func (k chineseHooks) daysInPreviousMonthOverride(h *helper, date fullCalendarDate) (int, bool) {
	month, year := date.month.v, date.year.v
	previousMonthYear := year
	previousMonth := month - 1
	if month <= 1 {
		previousMonthYear = year - 1
		previousMonth = k.monthList(previousMonthYear).monthsInYear
	}
	list := k.monthList(previousMonthYear)
	assert(previousMonth >= 1 && previousMonth < len(list.entries), "Invalid month in lunisolar year")
	return list.entries[previousMonth].daysInMonth, true
}

var chineseShortLeapMonths = map[string]bool{"M01L": true, "M09L": true, "M10L": true, "M11L": true, "M12L": true}

func (chineseHooks) maxLengthOfMonthCodeInAnyYear(monthCode string) int {
	if chineseShortLeapMonths[monthCode] {
		return 29
	}
	return 30
}

// chineseMonthDayStartYears gives the most recent years in which each leap
// month occurs, with fewer than 30 days and with 30 days.
var chineseMonthDayStartYears = map[string][2]int{
	"M01L": {1651, 1651},
	"M02L": {1947, 1765},
	"M03L": {1966, 1955},
	"M04L": {1963, 1944},
	"M05L": {1971, 1952},
	"M06L": {1960, 1941},
	"M07L": {1968, 1938},
	"M08L": {1957, 1718},
	"M09L": {1832, 1832},
	"M10L": {1870, 1870},
	"M11L": {1814, 1814},
	"M12L": {1890, 1890},
}

func (chineseHooks) monthDaySearchStartYear(monthCode string, day int) int {
	years, ok := chineseMonthDayStartYears[monthCode]
	if !ok {
		years = [2]int{1972, 1972}
	}
	if day < 30 {
		return years[0]
	}
	return years[1]
}

func (chineseHooks) estimateIsoDate(h *helper, date fullCalendarDate) isoDate {
	month := date.month.v
	if month >= 12 {
		return isoDate{year: date.year.v, month: 12, day: 1}
	}
	return isoDate{year: date.year.v, month: month + 1, day: 1}
}

func (k chineseHooks) icuFields(h *helper, iso isoDate) icuDateFields {
	year, monthIndex, day := k.table.fieldsFromEpochDays(epochDaysOf(iso))
	monthString := k.table.yearStructure(year).icuMonthOf(monthIndex)
	extra := optStr{}
	if strings.HasSuffix(monthString, "bis") {
		extra = ostr("bis")
	}
	number, err := strconv.Atoi(strings.TrimSuffix(monthString, "bis"))
	if err != nil {
		throwRangeError("Unexpected month: %s", monthString)
	}
	return icuDateFields{
		year:       of(float64(year)),
		month:      oi(number),
		monthExtra: extra,
		day:        oi(day),
	}
}

func (k chineseHooks) adjustCalendarDateOverride(h *helper, date fullCalendarDate, overflow string, fromLegacyDate bool) (fullCalendarDate, bool) {
	assert(date.year.ok, "adjustCalendarDate called on a date with no year")
	year := date.year.v

	if fromLegacyDate {
		if date.monthExtra.ok && date.monthExtra.v != "bis" {
			throwRangeError("Unexpected leap month suffix: %s", date.monthExtra.v)
		}
		monthCode := createMonthCode(date.month.v, date.monthExtra.ok)
		list := k.monthList(year)
		month, ok := list.byCode[monthCode]
		assert(ok, "Unmatched month in "+k.calendarID+" year "+itoa(year))
		return fullCalendarDate{
			year: oi(year), month: oi(month), day: date.day, monthCode: ostr(monthCode),
		}, true
	}

	h.validateCalendarDate(date)
	month := date.month
	monthCode := date.monthCode
	day := date.day
	list := k.monthList(year)
	switch {
	case !month.ok:
		assert(monthCode.ok, "month code must exist")
		monthNumber, isLeapMonth := parseMonthCode(monthCode.v)
		index, found := list.byCode[monthCode.v]
		// If this leap month isn't present in this year, constrain to the
		// same day of the previous month.
		if !found && isLeapMonth && overflow == "constrain" {
			adjusted := createMonthCode(monthNumber, false)
			index, found = list.byCode[adjusted]
			monthCode = ostr(adjusted)
		}
		if !found {
			throwRangeError("Unmatched month %s in %s year %d", monthCode.v, k.calendarID, year)
		}
		month = oi(index)
	case !monthCode.ok:
		largestMonth := list.monthsInYear
		if overflow == "reject" {
			rejectToRange(float64(month.v), 1, float64(largestMonth))
			rejectToRange(float64(day.v), 1, 30)
		} else {
			month = oi(constrainToRangeInt(month.v, 1, largestMonth))
			day = oi(constrainToRangeInt(day.v, 1, 30))
		}
		assert(month.v >= 1 && month.v < len(list.entries), "Invalid month in "+k.calendarID+" year "+itoa(year))
		monthCode = ostr(list.entries[month.v].code)
	default:
		index, found := list.byCode[monthCode.v]
		assert(found, "Unmatched monthCode "+monthCode.v+" in "+k.calendarID+" year "+itoa(year))
		if month.v != index {
			throwRangeError("monthCode %s doesn't correspond to month %d in %s year %d",
				monthCode.v, month.v, k.calendarID, year)
		}
	}
	result := date
	result.year = oi(year)
	result.month = month
	result.monthCode = monthCode
	result.day = day
	return result, true
}

func init() {
	registerNonISOCalendar(chineseHooks{calendarID: "chinese", table: chineseTableInstance})
	registerNonISOCalendar(chineseHooks{calendarID: "dangi", table: dangiTableInstance})
}
