package temporal

import (
	"math"
	"sort"
)

// optInt, optStr and optFloat model optional (possibly undefined) values.
type optInt struct {
	v  int
	ok bool
}

type optStr struct {
	v  string
	ok bool
}

type optFloat struct {
	v  float64
	ok bool
}

func oi(v int) optInt       { return optInt{v: v, ok: true} }
func ostr(v string) optStr  { return optStr{v: v, ok: true} }
func of(v float64) optFloat { return optFloat{v: v, ok: true} }

// weekInfo is the result of the week-of-year calculation. It is undefined for
// calendars without a well-defined week numbering.
type weekInfo struct {
	week, year int
}

// calendarDateRecord holds the calendar fields of a date.
type calendarDateRecord struct {
	era          optStr
	eraYear      optFloat
	year         int
	month        int
	monthCode    string
	day          int
	dayOfWeek    int
	dayOfYear    int
	weekOfYear   *weekInfo
	daysInWeek   int
	daysInMonth  int
	daysInYear   int
	monthsInYear int
	inLeapYear   bool
}

// fieldRequest selects which of the more expensive fields to compute.
type fieldRequest struct {
	monthCode    bool
	dayOfWeek    bool
	dayOfYear    bool
	weekOfYear   bool
	daysInMonth  bool
	daysInYear   bool
	monthsInYear bool
	inLeapYear   bool
}

var requestAll = fieldRequest{true, true, true, true, true, true, true, true}

// calendarFields is a bag of calendar fields, as produced by
// PrepareCalendarFields.
type calendarFields struct {
	era         optStr
	eraYear     optFloat
	year        optFloat
	month       optFloat
	monthCode   optStr
	day         optFloat
	hour        optFloat
	minute      optFloat
	second      optFloat
	millisecond optFloat
	microsecond optFloat
	nanosecond  optFloat
	offset      optStr
	timeZone    optStr
}

// fullCalendarDate is a calendar date with all of its parts, as used by the
// non-ISO calendar implementations.
type fullCalendarDate struct {
	era        optStr
	eraYear    optFloat
	year       optInt
	month      optInt
	monthCode  optStr
	day        optInt
	monthExtra optStr
}

type calendarImpl interface {
	isoToDate(iso isoDate, req fieldRequest) calendarDateRecord
	getFirstDayOfWeek() optInt
	getMinimalDaysInFirstWeek() optInt
	resolveFields(fields *calendarFields, typ string)
	dateToISO(fields calendarFields, overflow string) isoDate
	monthDayToISOReferenceDate(fields calendarFields, overflow string) isoDate
	dateAdd(d isoDate, dur dateDuration, overflow string) isoDate
	dateUntil(one, two isoDate, largestUnit string) dateDuration
	extraFields(fields []string) []string
	fieldKeysToIgnore(keys []string) []string
}

var calendarImpls = map[string]calendarImpl{}

func calendarImplForID(id string) calendarImpl {
	impl, ok := calendarImpls[id]
	if !ok {
		throwRangeError("invalid calendar identifier %s", id)
	}
	return impl
}

// ---------------------------------------------------------------------------
// The ISO 8601 calendar
// ---------------------------------------------------------------------------

type isoCalendar struct{}

func (isoCalendar) getFirstDayOfWeek() optInt { return oi(1) }

func (isoCalendar) getMinimalDaysInFirstWeek() optInt { return oi(4) }

func (isoCalendar) resolveFields(fields *calendarFields, typ string) {
	if (typ == "date" || typ == "year-month") && !fields.year.ok {
		throwTypeError("year is required")
	}
	if (typ == "date" || typ == "month-day") && !fields.day.ok {
		throwTypeError("day is required")
	}
	month, monthCode := resolveNonLunisolarMonth(fields.month, fields.monthCode, "iso8601", "")
	fields.month = month
	fields.monthCode = monthCode
}

func (isoCalendar) dateToISO(fields calendarFields, overflow string) isoDate {
	return regulateISODate(toIntClamped(fields.year.v), toIntClamped(fields.month.v), toIntClamped(fields.day.v), overflow)
}

func (isoCalendar) monthDayToISOReferenceDate(fields calendarFields, overflow string) isoDate {
	const referenceISOYear = 1972
	year := referenceISOYear
	if fields.year.ok {
		year = toIntClamped(fields.year.v)
	}
	d := regulateISODate(year, toIntClamped(fields.month.v), toIntClamped(fields.day.v), overflow)
	return isoDate{year: referenceISOYear, month: d.month, day: d.day}
}

func (isoCalendar) extraFields([]string) []string { return nil }

func (isoCalendar) fieldKeysToIgnore(keys []string) []string {
	result := newOrderedSet()
	for _, key := range keys {
		result.add(key)
		if key == "month" {
			result.add("monthCode")
		} else if key == "monthCode" {
			result.add("month")
		}
	}
	return result.values()
}

func (isoCalendar) dateAdd(d isoDate, dur dateDuration, overflow string) isoDate {
	year := d.year + toIntClamped(dur.years)
	month := d.month + toIntClamped(dur.months)
	year, month = balanceISOYearMonth(year, month)
	intermediate := regulateISODate(year, month, d.day, overflow)
	return addDaysToISODate(intermediate, toIntClamped(dur.days)+7*toIntClamped(dur.weeks))
}

func (isoCalendar) dateUntil(one, two isoDate, largestUnit string) dateDuration {
	sign := -compareISODate(one, two)
	assert(sign != 0, "this case was checked in CalendarDateUntil")

	years := 0
	months := 0
	if largestUnit == "year" || largestUnit == "month" {
		candidateYears := two.year - one.year
		if candidateYears != 0 {
			candidateYears -= sign
		}
		for !isoDateSurpasses(sign, one, two, candidateYears, 0) {
			years = candidateYears
			candidateYears += sign
		}

		candidateMonths := sign
		for !isoDateSurpasses(sign, one, two, years, candidateMonths) {
			months = candidateMonths
			candidateMonths += sign
		}

		if largestUnit == "month" {
			months += years * 12
			years = 0
		}
	}

	iy, im := balanceISOYearMonth(one.year+years, one.month+months)
	constrained := constrainISODate(iy, im, one.day)

	weeks := 0
	days := int(isoDateToEpochDays(two.year, two.month-1, two.day) -
		isoDateToEpochDays(constrained.year, constrained.month-1, constrained.day))

	if largestUnit == "week" {
		weeks = days / 7
		days = days % 7
	}

	return dateDuration{years: float64(years), months: float64(months), weeks: float64(weeks), days: float64(days)}
}

func (isoCalendar) isoToDate(iso isoDate, req fieldRequest) calendarDateRecord {
	year, month, day := iso.year, iso.month, iso.day
	date := calendarDateRecord{
		year: year, month: month, day: day,
		daysInWeek: 7, monthsInYear: 12,
	}
	if req.monthCode {
		date.monthCode = createMonthCode(month, false)
	}
	if req.dayOfWeek {
		date.dayOfWeek = isoDayOfWeek(iso)
	}
	if req.dayOfYear {
		days := day
		for m := month - 1; m > 0; m-- {
			days += isoDaysInMonth(year, m)
		}
		date.dayOfYear = days
	}
	if req.weekOfYear {
		date.weekOfYear = calendarDateWeekOfYear("iso8601", iso)
	}
	if req.daysInMonth {
		date.daysInMonth = isoDaysInMonth(year, month)
	}
	if req.daysInYear || req.inLeapYear {
		date.inLeapYear = leapYear(year)
		if date.inLeapYear {
			date.daysInYear = 366
		} else {
			date.daysInYear = 365
		}
	}
	return date
}

// isoDayOfWeek implements the day-of-week calculation of the ISO calendar.
func isoDayOfWeek(iso isoDate) int {
	year, month, day := iso.year, iso.month, iso.day
	shiftedMonth := month
	shiftedYear := year
	if month < 3 {
		shiftedMonth += 10
		shiftedYear -= 1
	} else {
		shiftedMonth -= 2
	}
	century := int(math.Floor(float64(shiftedYear) / 100))
	yearInCentury := shiftedYear - century*100
	monthTerm := int(math.Floor(2.6*float64(shiftedMonth) - 0.2))
	yearTerm := yearInCentury + int(math.Floor(float64(yearInCentury)/4))
	centuryTerm := int(math.Floor(float64(century)/4)) - 2*century
	dow := (day + monthTerm + yearTerm + centuryTerm) % 7
	if dow <= 0 {
		dow += 7
	}
	return dow
}

func isoDateSurpasses(sign int, baseDate, isoDate2 isoDate, years, months int) bool {
	y0 := baseDate.year + years
	if compareSurpasses(sign, y0, baseDate.month, baseDate.day, isoDate2) {
		return true
	}
	if months == 0 {
		return false
	}
	m0 := baseDate.month + months
	ya, ma := balanceISOYearMonth(y0, m0)
	return compareSurpasses(sign, ya, ma, baseDate.day, isoDate2)
}

func compareSurpasses(sign int, year, month, day int, target isoDate) bool {
	if year != target.year {
		if sign*(year-target.year) > 0 {
			return true
		}
	} else if month != target.month {
		if sign*(month-target.month) > 0 {
			return true
		}
	} else if day != target.day {
		if sign*(day-target.day) > 0 {
			return true
		}
	}
	return false
}

// calendarDateWeekOfYear implements the ISO week numbering.
func calendarDateWeekOfYear(id string, iso isoDate) *weekInfo {
	if id != "iso8601" {
		return nil
	}
	calendar := calendarImpls["iso8601"]
	yow := iso.year
	record := calendar.isoToDate(iso, fieldRequest{dayOfWeek: true, dayOfYear: true, daysInYear: true})
	dayOfWeek := record.dayOfWeek
	dayOfYear := record.dayOfYear
	daysInYear := record.daysInYear
	fdow := calendar.getFirstDayOfWeek().v
	mdow := calendar.getMinimalDaysInFirstWeek().v

	relDow := (dayOfWeek + 7 - fdow) % 7
	relDowJan1 := (dayOfWeek - dayOfYear + 7001 - fdow) % 7

	woy := int(math.Floor(float64(dayOfYear-1+relDowJan1) / 7))
	if 7-relDowJan1 >= mdow {
		woy++
	}

	if woy == 0 {
		prevYear := calendar.isoToDate(calendar.dateAdd(iso, dateDuration{years: -1}, "constrain"),
			fieldRequest{daysInYear: true})
		prevDoy := dayOfYear + prevYear.daysInYear
		woy = weekNumber(fdow, mdow, prevDoy, dayOfWeek)
		yow--
	} else {
		lastDoy := daysInYear
		if dayOfYear >= lastDoy-5 {
			lastRelDow := (relDow + lastDoy - dayOfYear) % 7
			assert(lastRelDow >= 0, "lastRelDow must be non-negative because relDow is positive and lastDoy >= dayOfYear")
			if 6-lastRelDow >= mdow && dayOfYear+7-relDow > lastDoy {
				woy = 1
				yow++
			}
		}
	}
	return &weekInfo{week: woy, year: yow}
}

func weekNumber(firstDayOfWeek, minimalDaysInFirstWeek, desiredDay, dayOfWeek int) int {
	periodStartDayOfWeek := (dayOfWeek - firstDayOfWeek - desiredDay + 1) % 7
	if periodStartDayOfWeek < 0 {
		periodStartDayOfWeek += 7
	}
	weekNo := int(math.Floor(float64(desiredDay+periodStartDayOfWeek-1) / 7))
	if 7-periodStartDayOfWeek >= minimalDaysInFirstWeek {
		weekNo++
	}
	return weekNo
}

// ---------------------------------------------------------------------------
// Month codes and month resolution
// ---------------------------------------------------------------------------

type cycleInfo struct {
	years, months int
}

type monthCodeInfoEntry struct {
	additionalMonths []string
	cycle            *cycleInfo
}

var monthCodeInfo = map[string]monthCodeInfoEntry{
	"chinese":  {additionalMonths: []string{"M01L", "M02L", "M03L", "M04L", "M05L", "M06L", "M07L", "M08L", "M09L", "M10L", "M11L", "M12L"}},
	"coptic":   {additionalMonths: []string{"M13"}, cycle: &cycleInfo{years: 1, months: 13}},
	"dangi":    {additionalMonths: []string{"M01L", "M02L", "M03L", "M04L", "M05L", "M06L", "M07L", "M08L", "M09L", "M10L", "M11L", "M12L"}},
	"ethioaa":  {additionalMonths: []string{"M13"}, cycle: &cycleInfo{years: 1, months: 13}},
	"ethiopic": {additionalMonths: []string{"M13"}, cycle: &cycleInfo{years: 1, months: 13}},
	"hebrew":   {additionalMonths: []string{"M05L"}, cycle: &cycleInfo{years: 19, months: 19*12 + 7}},
}

func isValidMonthCodeForCalendar(calendar, monthCode string) bool {
	monthNumber, isLeapMonth := parseMonthCode(monthCode)
	if !isLeapMonth && monthNumber >= 1 && monthNumber <= 12 {
		return true
	}
	info, ok := monthCodeInfo[calendar]
	if !ok {
		return false
	}
	for _, m := range info.additionalMonths {
		if m == monthCode {
			return true
		}
	}
	return false
}

// resolveNonLunisolarMonth merges month and monthCode into a consistent pair.
func resolveNonLunisolarMonth(month optFloat, monthCode optStr, calendar string, overflow string) (optFloat, optStr) {
	if !monthCode.ok {
		if !month.ok {
			throwTypeError("Either month or monthCode are required")
		}
		monthsPerYear := 12
		if info, ok := monthCodeInfo[calendar]; ok {
			monthsPerYear += len(info.additionalMonths)
		}
		m := month.v
		if overflow == "reject" {
			rejectToRange(m, 1, float64(monthsPerYear))
		}
		if overflow == "constrain" {
			m = constrainToRange(m, 1, float64(monthsPerYear))
		}
		return of(m), ostr(createMonthCode(int(m), false))
	}
	if !isValidMonthCodeForCalendar(calendar, monthCode.v) {
		throwRangeError("Invalid monthCode: %s does not exist in calendar %s", monthCode.v, calendar)
	}
	monthNumber, _ := parseMonthCode(monthCode.v)
	if month.ok && month.v != float64(monthNumber) {
		throwRangeError("monthCode %s and month %s must match if both are present", monthCode.v, formatJSNumber(month.v))
	}
	return of(float64(monthNumber)), monthCode
}

// ---------------------------------------------------------------------------
// Eras
// ---------------------------------------------------------------------------

type eraAliasInfo struct {
	code    string
	aliases []string
}

var eraInfoEntries = map[string][]eraAliasInfo{
	"buddhist":         {{code: "be"}},
	"coptic":           {{code: "am"}},
	"ethioaa":          {{code: "aa", aliases: []string{"mundi"}}},
	"ethiopic":         {{code: "am", aliases: []string{"incar"}}, {code: "aa", aliases: []string{"mundi"}}},
	"gregory":          {{code: "ce", aliases: []string{"ad"}}, {code: "bce", aliases: []string{"bc"}}},
	"hebrew":           {{code: "am"}},
	"indian":           {{code: "shaka"}},
	"islamic-civil":    {{code: "ah"}, {code: "bh"}},
	"islamic-tbla":     {{code: "ah"}, {code: "bh"}},
	"islamic-umalqura": {{code: "ah"}, {code: "bh"}},
	"japanese": {{code: "reiwa"}, {code: "heisei"}, {code: "showa"}, {code: "taisho"}, {code: "meiji"},
		{code: "ce", aliases: []string{"ad"}}, {code: "bce", aliases: []string{"bc"}}},
	"persian": {{code: "ap"}},
	"roc": {{code: "roc", aliases: []string{"minguo"}},
		{code: "broc", aliases: []string{"before-roc", "minguo-qian"}}},
}

func calendarSupportsEra(calendar string) bool {
	_, ok := eraInfoEntries[calendar]
	return ok
}

func canonicalizeEraInCalendar(calendar, era string) (string, bool) {
	entries, ok := eraInfoEntries[calendar]
	if !ok {
		return "", false
	}
	for _, entry := range entries {
		if era == entry.code {
			return era, true
		}
		for _, alias := range entry.aliases {
			if era == alias {
				return entry.code, true
			}
		}
	}
	return "", false
}

// inputEra is the era metadata of a calendar before adjustment.
type inputEra struct {
	code         string
	anchorEpoch  *isoDate // only year is meaningful when month/day are zero
	isoEpoch     *isoDate
	reverseOf    string
	startingYear optInt
	isAnchor     bool
	skip         bool
}

// eraRecord is the adjusted era metadata.
type eraRecord struct {
	code         string
	genericName  string
	anchorEpoch  isoDate
	isoEpoch     isoDate
	reverseOf    *eraRecord
	startingYear int
	isAnchor     bool
	skip         bool
}

// adjustEras implements the era normalization of lib/calendar.ts.
func adjustEras(input []inputEra) (eras []*eraRecord, anchorEra *eraRecord) {
	assert(len(input) > 0, "Invalid era data: eras are required")
	records := make([]*eraRecord, 0, len(input))
	for _, e := range input {
		rec := &eraRecord{code: e.code, reverseOf: nil, isAnchor: e.isAnchor, skip: e.skip}
		rec.startingYear = 1
		if e.startingYear.ok {
			rec.startingYear = e.startingYear.v
		}
		if e.isoEpoch != nil {
			rec.isoEpoch = *e.isoEpoch
		}
		if e.anchorEpoch != nil {
			rec.anchorEpoch = *e.anchorEpoch
		}
		records = append(records, rec)
	}
	for i, e := range input {
		rec := records[i]
		if e.isAnchor || (e.anchorEpoch == nil && e.reverseOf == "") {
			assert(anchorEra == nil, "Invalid era data: cannot have multiple anchor eras")
			anchorEra = rec
			rec.anchorEpoch = isoDate{year: rec.startingYear}
		} else {
			assert(e.code != "", "Invalid era data: if era name is blank, it must be the anchor era")
		}
	}
	// Strip the unnamed anchor era, if any.
	named := make([]*eraRecord, 0, len(records))
	namedInput := make([]inputEra, 0, len(records))
	for i, rec := range records {
		if rec.code != "" {
			named = append(named, rec)
			namedInput = append(namedInput, input[i])
		}
	}
	for i, rec := range named {
		reverseOf := namedInput[i].reverseOf
		if reverseOf != "" {
			var reversed *eraRecord
			for _, candidate := range named {
				if candidate.code == reverseOf {
					reversed = candidate
					break
				}
			}
			assert(reversed != nil, "Invalid era data: unmatched reverseOf era: "+reverseOf)
			rec.reverseOf = reversed
			rec.anchorEpoch = reversed.anchorEpoch
			rec.isoEpoch = reversed.isoEpoch
		}
		if rec.anchorEpoch.month == 0 {
			rec.anchorEpoch.month = 1
		}
		if rec.anchorEpoch.day == 0 {
			rec.anchorEpoch.day = 1
		}
	}
	sort.SliceStable(named, func(i, j int) bool {
		if named[i].reverseOf != nil {
			return false
		}
		if named[j].reverseOf != nil {
			return true
		}
		return named[j].isoEpoch.year < named[i].isoEpoch.year
	})
	for i, rec := range named {
		rec.genericName = "era" + itoa(len(named)-1-i)
	}
	if anchorEra == nil && len(named) > 0 {
		anchorEra = named[0]
	}
	return named, anchorEra
}

func itoa(n int) string {
	return toZeroPaddedDecimalString(n, 0)
}

// orderedSet preserves insertion order like a JavaScript Set.
type orderedSet struct {
	seen  map[string]bool
	order []string
}

func newOrderedSet() *orderedSet {
	return &orderedSet{seen: map[string]bool{}}
}

func (s *orderedSet) add(v string) {
	if !s.seen[v] {
		s.seen[v] = true
		s.order = append(s.order, v)
	}
}

func (s *orderedSet) values() []string { return s.order }

// toIntClamped converts an integral Number to an int, saturating values that
// are far outside the representable calendar range (which the operations that
// use them reject anyway).
func toIntClamped(f float64) int {
	if math.IsNaN(f) {
		return 0
	}
	const limit = 1e15
	if f > limit {
		return int(limit)
	}
	if f < -limit {
		return -int(limit)
	}
	return int(f)
}

func init() {
	calendarImpls["iso8601"] = isoCalendar{}
}
