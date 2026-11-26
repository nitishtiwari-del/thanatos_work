package temporal

import (
	"strings"
)

// icuDateFields is the set of fields that the reference implementation reads
// from Intl.DateTimeFormat for a non-ISO calendar.
type icuDateFields struct {
	era        optStr
	eraYear    optFloat
	year       optFloat
	month      optInt
	monthExtra optStr
	day        optInt
}

// calendarHooks is the per-calendar part of a non-ISO calendar
// implementation. Defaults live on baseHooks; each calendar embeds it and
// overrides what it needs.
type calendarHooks interface {
	id() string
	calendarType() string
	eras() []inputEra
	erasBeginMidYear() bool

	monthsInYear(h *helper, date fullCalendarDate) int
	minimumMonthLength(h *helper, date fullCalendarDate) int
	maximumMonthLength(h *helper, date fullCalendarDate) int
	maxLengthOfMonthCodeInAnyYear(monthCode string) int
	estimateIsoDate(h *helper, date fullCalendarDate) isoDate
	inLeapYear(h *helper, date fullCalendarDate) bool

	// icuFields returns the fields that ICU reports for an ISO date.
	icuFields(h *helper, iso isoDate) icuDateFields

	// The following are optional overrides; the second result reports
	// whether the hook handled the call.
	isoToCalendarDateOverride(h *helper, iso isoDate) (fullCalendarDate, bool)
	adjustCalendarDateOverride(h *helper, date fullCalendarDate, overflow string, fromLegacyDate bool) (fullCalendarDate, bool)
	reviseIntlEra(h *helper, era optStr, eraYear optFloat, iso isoDate) (optStr, optFloat, bool)
	checkIcuBugs(iso isoDate)
	daysInMonthOverride(h *helper, date fullCalendarDate) (int, bool)
	daysInPreviousMonthOverride(h *helper, date fullCalendarDate) (int, bool)
	monthDaySearchStartYear(monthCode string, day int) int
	startOfCalendarYearOverride(h *helper, year int) (fullCalendarDate, bool)
}

// baseHooks provides the default behaviour shared by all non-ISO calendars.
type baseHooks struct{}

func (baseHooks) eras() []inputEra       { return nil }
func (baseHooks) erasBeginMidYear() bool { return false }

func (baseHooks) isoToCalendarDateOverride(*helper, isoDate) (fullCalendarDate, bool) {
	return fullCalendarDate{}, false
}

func (baseHooks) adjustCalendarDateOverride(*helper, fullCalendarDate, string, bool) (fullCalendarDate, bool) {
	return fullCalendarDate{}, false
}

func (baseHooks) reviseIntlEra(*helper, optStr, optFloat, isoDate) (optStr, optFloat, bool) {
	return optStr{}, optFloat{}, false
}

func (baseHooks) checkIcuBugs(isoDate) {}

func (baseHooks) daysInMonthOverride(*helper, fullCalendarDate) (int, bool) { return 0, false }

func (baseHooks) daysInPreviousMonthOverride(*helper, fullCalendarDate) (int, bool) { return 0, false }

func (baseHooks) monthDaySearchStartYear(string, int) int { return 1972 }

func (baseHooks) startOfCalendarYearOverride(*helper, int) (fullCalendarDate, bool) {
	return fullCalendarDate{}, false
}

// helper is the shared implementation of the non-ISO calendars.
type helper struct {
	hooks     calendarHooks
	eraList   []*eraRecord
	anchorEra *eraRecord
}

func newHelper(hooks calendarHooks) *helper {
	h := &helper{hooks: hooks}
	eraData := hooks.eras()
	if eraData != nil {
		h.eraList, h.anchorEra = adjustEras(eraData)
	} else {
		h.anchorEra = &eraRecord{
			code:         "",
			genericName:  "",
			anchorEpoch:  isoDate{year: 0, month: 1, day: 1},
			isoEpoch:     isoDate{year: 0, month: 1, day: 1},
			startingYear: 1,
		}
	}
	return h
}

func (h *helper) id() string { return h.hooks.id() }

// isoToCalendarDate converts an ISO date to this calendar, mirroring
// HelperBase.isoToCalendarDate.
func (h *helper) isoToCalendarDate(iso isoDate) fullCalendarDate {
	if result, ok := h.hooks.isoToCalendarDateOverride(h, iso); ok {
		return result
	}
	if cached, ok := calendarCacheGet(h.id(), iso); ok {
		return cached
	}
	checkLegacyDateRange(iso)
	fields := h.hooks.icuFields(h, iso)
	hasEra := calendarSupportsEra(h.id())
	result := fullCalendarDate{
		era:        fields.era,
		eraYear:    fields.eraYear,
		month:      fields.month,
		monthExtra: fields.monthExtra,
		day:        fields.day,
	}
	if fields.year.ok {
		result.year = oi(int(fields.year.v))
	}
	if hasEra && !result.era.ok {
		// Work around the ICU bug that neglects to provide an era code for a
		// negative eraYear in the coptic calendar.
		if h.id() != "coptic" {
			throwRangeError("Intl.DateTimeFormat.formatToParts lacks era in %s calendar.", h.id())
		}
		result.era = ostr("era0")
	}
	if hasEra && !result.eraYear.ok {
		throwRangeError("Intl.DateTimeFormat.formatToParts lacks relatedYear in %s calendar. Try Node 14+ or modern browsers.", h.id())
	}
	if hasEra {
		for _, e := range h.eraList {
			if result.era.ok && result.era.v == e.genericName {
				result.era = ostr(e.code)
				break
			}
		}
	}
	if era, eraYear, ok := h.hooks.reviseIntlEra(h, result.era, result.eraYear, iso); ok {
		result.era = era
		result.eraYear = eraYear
	}
	h.hooks.checkIcuBugs(iso)

	calendarDate := h.adjustCalendarDate(result, "constrain", true)
	if !calendarDate.year.ok {
		throwRangeError("Missing year converting %s", isoDateToString(iso))
	}
	if !calendarDate.month.ok {
		throwRangeError("Missing month converting %s", isoDateToString(iso))
	}
	if !calendarDate.day.ok {
		throwRangeError("Missing day converting %s", isoDateToString(iso))
	}
	calendarCacheSet(h.id(), iso, calendarDate)
	// Cache the reverse mapping too, as the JavaScript implementation does.
	calendarToISOCacheSet(h.id(), calendarDate.year.v, calendarDate.month.v, calendarDate.day.v, "constrain", iso)
	calendarToISOCacheSet(h.id(), calendarDate.year.v, calendarDate.month.v, calendarDate.day.v, "reject", iso)
	return calendarDate
}

func (h *helper) validateCalendarDate(date fullCalendarDate) {
	if date.monthExtra.ok {
		throwRangeError("Unexpected `monthExtra` value")
	}
	if !date.year.ok && !date.eraYear.ok {
		throwTypeError("year or eraYear is required")
	}
	if !date.month.ok && !date.monthCode.ok {
		throwTypeError("month or monthCode is required")
	}
	if !date.day.ok {
		throwRangeError("Missing day")
	}
	if date.monthCode.ok {
		monthNumber, _ := parseMonthCode(date.monthCode.v)
		if monthNumber < 1 || monthNumber > 13 {
			throwRangeError("Invalid monthCode: %s", date.monthCode.v)
		}
	}
	if calendarSupportsEra(h.id()) {
		if date.era.ok != date.eraYear.ok {
			throwTypeError("properties era and eraYear must be provided together")
		}
	}
}

// compareCalendarDatesToAnchor compares a (possibly partial) calendar date
// with an era anchor. The second result is false when the comparison is NaN,
// as it is in JavaScript when a field is undefined.
func compareCalendarDatesToAnchor(date fullCalendarDate, anchor isoDate) (int, bool) {
	if !date.year.ok {
		return 0, false
	}
	if date.year.v != anchor.year {
		return comparisonResult(float64(date.year.v - anchor.year)), true
	}
	if !date.month.ok {
		return 0, false
	}
	if date.month.v != anchor.month {
		return comparisonResult(float64(date.month.v - anchor.month)), true
	}
	if !date.day.ok {
		return 0, false
	}
	if date.day.v != anchor.day {
		return comparisonResult(float64(date.day.v - anchor.day)), true
	}
	return 0, true
}

func (h *helper) eraFromYear(date fullCalendarDate) (eraYear float64, era string) {
	year := date.year.v
	ix := -1
	for i, e := range h.eraList {
		if i == len(h.eraList)-1 {
			if e.skip {
				e = h.eraList[i-1]
			}
			if e.reverseOf != nil {
				assert(year <= 0, "year must not be positive in eraFromYear")
				eraYear = float64(e.anchorEpoch.year - year)
				ix = i
				break
			}
			eraYear = float64(year - e.anchorEpoch.year + e.startingYear)
			ix = i
			break
		}
		comparison, ok := compareCalendarDatesToAnchor(date, e.anchorEpoch)
		if ok && comparison >= 0 {
			eraYear = float64(year - e.anchorEpoch.year + e.startingYear)
			ix = i
			break
		}
	}
	assert(ix >= 0, "Year was not matched by any era")
	matchingEra := h.eraList[ix]
	if matchingEra.skip {
		matchingEra = h.eraList[ix-1]
	}
	return eraYear, matchingEra.code
}

func (h *helper) completeEraYear(date fullCalendarDate) fullCalendarDate {
	result := date
	if date.year.ok {
		eraYear, era := h.eraFromYear(date)
		if date.era.ok {
			canonical, ok := canonicalizeEraInCalendar(h.id(), date.era.v)
			if !ok || canonical != era {
				throwRangeError("Input era %s doesn't match calculated value %s", date.era.v, era)
			}
		}
		if date.eraYear.ok && date.eraYear.v != eraYear {
			throwRangeError("Input eraYear %s doesn't match calculated value %s",
				formatJSNumber(date.eraYear.v), formatJSNumber(eraYear))
		}
		result.eraYear = of(eraYear)
		result.era = ostr(era)
		return result
	}
	if date.eraYear.ok {
		canonicalName, ok := canonicalizeEraInCalendar(h.id(), date.era.v)
		var matchingEra *eraRecord
		if ok {
			for _, e := range h.eraList {
				if e.code == canonicalName {
					matchingEra = e
					break
				}
			}
		}
		if matchingEra == nil {
			eraText := "undefined"
			if date.era.ok {
				eraText = date.era.v
			}
			throwRangeError("Era %s (ISO year %s) was not matched by any era",
				eraText, formatJSNumber(date.eraYear.v))
		}
		var year int
		if matchingEra.reverseOf != nil {
			year = matchingEra.anchorEpoch.year - int(date.eraYear.v)
		} else {
			year = int(date.eraYear.v) + matchingEra.anchorEpoch.year - matchingEra.startingYear
		}
		adjusted := fullCalendarDate{year: oi(year), month: date.month, day: date.day}
		eraYear, era := h.eraFromYear(adjusted)
		result.year = oi(year)
		result.eraYear = of(eraYear)
		result.era = ostr(era)
	}
	return result
}

// adjustCalendarDate fills in the missing parts of a calendar date.
func (h *helper) adjustCalendarDate(date fullCalendarDate, overflow string, fromLegacyDate bool) fullCalendarDate {
	if result, ok := h.hooks.adjustCalendarDateOverride(h, date, overflow, fromLegacyDate); ok {
		return result
	}
	if h.hooks.calendarType() == "lunisolar" {
		throwRangeError("Override required for lunisolar calendars")
	}
	h.validateCalendarDate(date)
	var monthF optFloat
	if date.month.ok {
		monthF = of(float64(date.month.v))
	}
	month, monthCode := resolveNonLunisolarMonth(monthF, date.monthCode, h.id(), overflow)
	result := date
	result.month = oi(int(month.v))
	result.monthCode = monthCode
	if calendarSupportsEra(h.id()) {
		result = h.completeEraYear(result)
	}
	return result
}

func (h *helper) monthsInYear(date fullCalendarDate) int {
	return h.hooks.monthsInYear(h, date)
}

func (h *helper) minimumMonthLength(date fullCalendarDate) int {
	return h.hooks.minimumMonthLength(h, date)
}

func (h *helper) maximumMonthLength(date fullCalendarDate) int {
	return h.hooks.maximumMonthLength(h, date)
}

func (h *helper) inLeapYear(date fullCalendarDate) bool {
	return h.hooks.inLeapYear(h, date)
}

func (h *helper) regulateMonthDayNaive(date fullCalendarDate, overflow string) fullCalendarDate {
	largestMonth := h.monthsInYear(date)
	month := date.month.v
	day := date.day.v
	if overflow == "reject" {
		rejectToRange(float64(month), 1, float64(largestMonth))
		rejectToRange(float64(day), 1, float64(h.maximumMonthLength(date)))
	} else {
		month = constrainToRangeInt(month, 1, largestMonth)
		candidate := date
		candidate.month = oi(month)
		day = constrainToRangeInt(day, 1, h.maximumMonthLength(candidate))
	}
	result := date
	result.month = oi(month)
	result.day = oi(day)
	return result
}

// checkLegacyDateRange throws the error that the reference implementation
// produces when it asks Intl.DateTimeFormat about a date that the language's
// Date object cannot represent. Its range is 100 million days around the
// epoch, extended by one day because the implementation formats the earliest
// date in a time zone one hour behind UTC.
func checkLegacyDateRange(iso isoDate) {
	days := epochDaysOf(iso)
	if days < -100000001 || days > 100000000 {
		throwRangeError("Invalid ISO date: %s-%s-%sT00:00Z",
			isoYearString(iso.year), isoDateTimePartString(iso.month), isoDateTimePartString(iso.day))
	}
}

func clampISODate(iso isoDate) isoDate {
	if iso.year < -271821 || (iso.year == -271821 && (iso.month < 4 || (iso.month == 4 && iso.day < 19))) {
		return isoDate{year: -271821, month: 4, day: 19}
	}
	if iso.year > 275760 || (iso.year == 275760 && (iso.month > 9 || (iso.month == 9 && iso.day > 13))) {
		return isoDate{year: 275760, month: 9, day: 13}
	}
	return iso
}

type simpleDiff struct {
	years, months, days int
}

func simpleDateDiff(one, two fullCalendarDate) simpleDiff {
	return simpleDiff{
		years:  one.year.v - two.year.v,
		months: one.month.v - two.month.v,
		days:   one.day.v - two.day.v,
	}
}

func compareCalendarDates(d1, d2 fullCalendarDate) int {
	if d1.year.v != d2.year.v {
		return comparisonResult(float64(d1.year.v - d2.year.v))
	}
	if d1.month.v != d2.month.v {
		return comparisonResult(float64(d1.month.v - d2.month.v))
	}
	if d1.day.v != d2.day.v {
		return comparisonResult(float64(d1.day.v - d2.day.v))
	}
	return 0
}

// calendarToIsoDate converts a calendar date to an ISO date, mirroring
// HelperBase.calendarToIsoDate.
func (h *helper) calendarToIsoDate(input fullCalendarDate, overflow string) isoDate {
	originalDate := input
	date := h.adjustCalendarDate(input, overflow, false)
	date = h.regulateMonthDayNaive(date, overflow)

	year, month, day := date.year.v, date.month.v, date.day.v
	if cached, ok := calendarToISOCacheGet(h.id(), year, month, day, overflow); ok {
		return cached
	}
	if originalDate.year.ok && originalDate.month.ok && originalDate.day.ok &&
		(originalDate.year.v != year || originalDate.month.v != month || originalDate.day.v != day) {
		if cached, ok := calendarToISOCacheGet(h.id(), originalDate.year.v, originalDate.month.v, originalDate.day.v, overflow); ok {
			return cached
		}
	}

	isoEstimate := clampISODate(h.hooks.estimateIsoDate(h, fullCalendarDate{
		year: oi(year), month: oi(month), day: oi(day),
	}))

	calculateSameMonthResult := func(diffDays int) isoDate {
		testIsoEstimate := addDaysToISODate(isoEstimate, diffDays)
		if date.day.v > h.minimumMonthLength(date) {
			testCalendarDate := h.isoToCalendarDate(testIsoEstimate)
			for testCalendarDate.month.v != month || testCalendarDate.year.v != year {
				if overflow == "reject" {
					throwRangeError("day %d does not exist in month %d of year %d", day, month, year)
				}
				testIsoEstimate = addDaysToISODate(testIsoEstimate, -1)
				testCalendarDate = h.isoToCalendarDate(testIsoEstimate)
			}
		}
		return testIsoEstimate
	}

	sign := 0
	roundtripEstimate := h.isoToCalendarDate(isoEstimate)
	diff := simpleDateDiff(date, roundtripEstimate)
	if diff.years != 0 || diff.months != 0 || diff.days != 0 {
		diffTotalDaysEstimate := diff.years*365 + diff.months*30 + diff.days
		isoEstimate = clampISODate(addDaysToISODate(isoEstimate, diffTotalDaysEstimate))
		roundtripEstimate = h.isoToCalendarDate(isoEstimate)
		diff = simpleDateDiff(date, roundtripEstimate)
		if diff.years == 0 && diff.months == 0 {
			isoEstimate = calculateSameMonthResult(diff.days)
		} else {
			sign = compareCalendarDates(date, roundtripEstimate)
		}
	}

	increment := 8
	for sign != 0 {
		isoEstimate = addDaysToISODate(isoEstimate, sign*increment)
		oldRoundtripEstimate := roundtripEstimate
		roundtripEstimate = h.isoToCalendarDate(isoEstimate)
		oldSign := sign
		sign = compareCalendarDates(date, roundtripEstimate)
		if sign != 0 {
			diff = simpleDateDiff(date, roundtripEstimate)
			if diff.years == 0 && diff.months == 0 {
				isoEstimate = calculateSameMonthResult(diff.days)
				sign = 0
			} else if oldSign != 0 && sign != oldSign {
				if increment > 1 {
					increment /= 2
				} else {
					if overflow == "reject" {
						throwRangeError("Can't find ISO date from calendar date: %s", jsonForError(originalDate))
					}
					order := compareCalendarDates(roundtripEstimate, oldRoundtripEstimate)
					if order > 0 {
						isoEstimate = addDaysToISODate(isoEstimate, -1)
					}
					sign = 0
				}
			}
		}
	}
	calendarToISOCacheSet(h.id(), year, month, day, overflow, isoEstimate)
	if originalDate.year.ok && originalDate.month.ok && originalDate.day.ok &&
		(originalDate.year.v != year || originalDate.month.v != month || originalDate.day.v != day) {
		calendarToISOCacheSet(h.id(), originalDate.year.v, originalDate.month.v, originalDate.day.v, overflow, isoEstimate)
	}
	if !date.year.ok || !date.month.ok || !date.day.ok || !date.monthCode.ok ||
		(calendarSupportsEra(h.id()) && (!date.era.ok || !date.eraYear.ok)) {
		throwRangeError("Unexpected missing property")
	}
	return isoEstimate
}

// jsonForError renders the fields of a calendar date the way the JavaScript
// implementation includes them in its error message.
func jsonForError(date fullCalendarDate) string {
	// The fields appear in the order in which PrepareCalendarFields inserts
	// them, which is sorted by property name.
	var parts []string
	if date.day.ok {
		parts = append(parts, `"day":`+itoa(date.day.v))
	}
	if date.era.ok {
		parts = append(parts, `"era":"`+date.era.v+`"`)
	}
	if date.eraYear.ok {
		parts = append(parts, `"eraYear":`+formatJSNumber(date.eraYear.v))
	}
	if date.month.ok {
		parts = append(parts, `"month":`+itoa(date.month.v))
	}
	if date.monthCode.ok {
		parts = append(parts, `"monthCode":"`+date.monthCode.v+`"`)
	}
	if date.year.ok {
		parts = append(parts, `"year":`+itoa(date.year.v))
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func (h *helper) regulateDate(date fullCalendarDate, overflow string) fullCalendarDate {
	iso := h.calendarToIsoDate(date, overflow)
	return h.isoToCalendarDate(iso)
}

func (h *helper) addDaysCalendar(date fullCalendarDate, days int) fullCalendarDate {
	iso := h.calendarToIsoDate(date, "constrain")
	added := addDaysToISODate(iso, days)
	return h.isoToCalendarDate(added)
}

func (h *helper) addMonthsCalendar(date fullCalendarDate, months int, overflow string) fullCalendarDate {
	calendarDate := date
	day := calendarDate.day.v
	absMonths := months
	if absMonths < 0 {
		absMonths = -absMonths
	}
	for i := 0; i < absMonths; i++ {
		month := calendarDate.month.v
		oldCalendarDate := calendarDate
		var days int
		if months < 0 {
			previous := h.daysInPreviousMonth(calendarDate)
			if day > previous {
				days = -day
			} else {
				days = -previous
			}
		} else {
			days = h.daysInMonth(calendarDate)
		}
		iso := h.calendarToIsoDate(calendarDate, "constrain")
		addedIso := addDaysToISODate(iso, days)
		calendarDate = h.isoToCalendarDate(addedIso)

		if months > 0 {
			monthsInOldYear := h.monthsInYear(oldCalendarDate)
			for calendarDate.month.v-1 != month%monthsInOldYear {
				addedIso = addDaysToISODate(addedIso, -1)
				calendarDate = h.isoToCalendarDate(addedIso)
			}
		}

		if calendarDate.day.v != day {
			candidate := calendarDate
			candidate.day = oi(day)
			calendarDate = h.regulateDate(candidate, "constrain")
		}
	}
	if overflow == "reject" && calendarDate.day.v != day {
		throwRangeError("Day %d does not exist in resulting calendar month", day)
	}
	return h.regulateDate(calendarDate, overflow)
}

func (h *helper) addCalendar(date fullCalendarDate, dur dateDuration, overflow string) fullCalendarDate {
	years := toIntClamped(dur.years)
	months := toIntClamped(dur.months)
	weeks := toIntClamped(dur.weeks)
	days := toIntClamped(dur.days)
	year := date.year.v
	cycle := cycleInfo{years: 1, months: 12}
	if info, ok := monthCodeInfo[h.id()]; ok {
		if info.cycle != nil {
			cycle = *info.cycle
		} else {
			cycle = cycleInfo{}
		}
	}
	if cycle.months != 0 && (months > cycle.months || months < -cycle.months) {
		cycleCount := months / cycle.months
		years += cycleCount * cycle.years
		months = months % cycle.months
	}
	addedYears := h.adjustCalendarDate(fullCalendarDate{
		year: oi(year + years), monthCode: date.monthCode, day: date.day,
	}, overflow, false)
	addedMonths := h.addMonthsCalendar(addedYears, months, overflow)
	initialDays := days + weeks*7
	return h.addDaysCalendar(addedMonths, initialDays)
}

func (h *helper) untilCalendar(calendarOne, calendarTwo fullCalendarDate, largestUnit string) dateDuration {
	months := 0
	years := 0

	sign := compareCalendarDates(calendarTwo, calendarOne)
	assert(sign != 0, "equal dates should have been checked earlier")
	diffYears := calendarTwo.year.v - calendarOne.year.v
	diffDays := calendarTwo.day.v - calendarOne.day.v
	cycle := cycleInfo{years: 1, months: 12}
	hasCycle := true
	if info, ok := monthCodeInfo[h.id()]; ok {
		if info.cycle != nil {
			cycle = *info.cycle
		} else {
			hasCycle = false
		}
	}
	if diffYears != 0 && (largestUnit == "year" || hasCycle) {
		diffInYearSign := 0
		if calendarTwo.monthCode.v > calendarOne.monthCode.v {
			diffInYearSign = 1
		}
		if calendarTwo.monthCode.v < calendarOne.monthCode.v {
			diffInYearSign = -1
		}
		if diffInYearSign == 0 {
			diffInYearSign = int(jsSign(float64(diffDays)))
		}
		isCalendarOneFurtherInYear := diffInYearSign*sign < 0
		if isCalendarOneFurtherInYear {
			years = diffYears - sign
		} else {
			years = diffYears
		}
	}
	if largestUnit == "month" {
		if hasCycle && (years >= cycle.years || -years >= cycle.years) {
			cycleCount := years / cycle.years
			months = cycleCount * cycle.months
		}
		years = 0
	}

	intermediate := calendarOne
	if years != 0 || months != 0 {
		intermediate = h.addCalendar(calendarOne, dateDuration{years: float64(years), months: float64(months)}, "constrain")
	}

	if compareSurpasses(sign, intermediate.year.v, intermediate.month.v, calendarOne.day.v,
		isoDate{year: calendarTwo.year.v, month: calendarTwo.month.v, day: calendarTwo.day.v}) {
		years -= sign
	}

	next := calendarOne
	if years != 0 || months != 0 {
		next = h.addCalendar(calendarOne, dateDuration{years: float64(years), months: float64(months)}, "constrain")
	}
	next.day = calendarOne.day
	var current fullCalendarDate
	for {
		months += sign
		current = next
		next = h.addMonthsCalendar(current, sign, "constrain")
		next.day = calendarOne.day
		if compareSurpasses(sign, next.year.v, next.month.v, next.day.v,
			isoDate{year: calendarTwo.year.v, month: calendarTwo.month.v, day: calendarTwo.day.v}) {
			break
		}
	}
	months -= sign
	days := h.calendarDaysUntil(current, calendarTwo)

	return dateDuration{years: float64(years), months: float64(months), weeks: 0, days: float64(days)}
}

func (h *helper) daysInMonth(date fullCalendarDate) int {
	if result, ok := h.hooks.daysInMonthOverride(h, date); ok {
		return result
	}
	day := date.day.v
	max := h.maximumMonthLength(date)
	min := h.minimumMonthLength(date)
	if min == max {
		return min
	}
	increment := min
	if day <= max-min {
		increment = max
	}
	iso := h.calendarToIsoDate(date, "constrain")
	addedIsoDate := addDaysToISODate(iso, increment)
	addedCalendarDate := h.isoToCalendarDate(addedIsoDate)

	endOfMonthIso := addDaysToISODate(addedIsoDate, -addedCalendarDate.day.v)
	endOfMonthCalendar := h.isoToCalendarDate(endOfMonthIso)
	return endOfMonthCalendar.day.v
}

func (h *helper) daysInPreviousMonth(date fullCalendarDate) int {
	if result, ok := h.hooks.daysInPreviousMonthOverride(h, date); ok {
		return result
	}
	day, month, year := date.day.v, date.month.v, date.year.v

	previousMonthYear := year
	if month <= 1 {
		previousMonthYear = year - 1
	}
	previousMonthDate := fullCalendarDate{year: oi(previousMonthYear), month: oi(month), day: oi(1)}
	previousMonth := month - 1
	if month <= 1 {
		previousMonth = h.monthsInYear(previousMonthDate)
	}
	previousMonthDate.month = oi(previousMonth)
	min := h.minimumMonthLength(previousMonthDate)
	max := h.maximumMonthLength(previousMonthDate)
	if min == max {
		return max
	}

	iso := h.calendarToIsoDate(date, "constrain")
	lastDayOfPreviousMonthIso := addDaysToISODate(iso, -day)
	lastDayOfPreviousMonthCalendar := h.isoToCalendarDate(lastDayOfPreviousMonthIso)
	return lastDayOfPreviousMonthCalendar.day.v
}

func (h *helper) startOfCalendarYear(date fullCalendarDate) fullCalendarDate {
	if result, ok := h.hooks.startOfCalendarYearOverride(h, date.year.v); ok {
		return result
	}
	return fullCalendarDate{year: date.year, month: oi(1), monthCode: ostr("M01"), day: oi(1)}
}

func (h *helper) calendarDaysUntil(one, two fullCalendarDate) int {
	oneIso := h.calendarToIsoDate(one, "constrain")
	twoIso := h.calendarToIsoDate(two, "constrain")
	return int(isoDateToEpochDays(twoIso.year, twoIso.month-1, twoIso.day) -
		isoDateToEpochDays(oneIso.year, oneIso.month-1, oneIso.day))
}

func (h *helper) monthDayFromFields(fields calendarFields, overflow string) isoDate {
	hasEra := calendarSupportsEra(h.id())
	var monthCode string
	var day int
	if !fields.monthCode.ok || fields.year.ok || (hasEra && fields.eraYear.ok) {
		date := calendarFieldsToFullDate(fields)
		iso := h.calendarToIsoDate(date, overflow)
		converted := h.isoToCalendarDate(iso)
		monthCode = converted.monthCode.v
		day = converted.day.v
	} else {
		monthCode = fields.monthCode.v
		day = toIntClamped(fields.day.v)
	}

	if !isValidMonthCodeForCalendar(h.id(), monthCode) {
		throwRangeError("Invalid monthCode: %s does not exist in calendar %s", monthCode, h.id())
	}
	maxDayForMonthCode := h.hooks.maxLengthOfMonthCodeInAnyYear(monthCode)
	if day > maxDayForMonthCode {
		if overflow == "reject" {
			throwRangeError("No %s year with monthCode %s and day %d", h.id(), monthCode, day)
		}
		day = maxDayForMonthCode
	}

	startDateIso := isoDate{year: h.hooks.monthDaySearchStartYear(monthCode, day), month: 12, day: 31}
	calendarOfStartDateIso := h.isoToCalendarDate(startDateIso)
	calendarYear := calendarOfStartDateIso.year.v - 1
	if calendarOfStartDateIso.monthCode.v > monthCode ||
		(calendarOfStartDateIso.monthCode.v == monthCode && calendarOfStartDateIso.day.v >= day) {
		calendarYear = calendarOfStartDateIso.year.v
	}
	for i := 0; i < 20; i++ {
		testCalendarDate := h.adjustCalendarDate(fullCalendarDate{
			day: oi(day), monthCode: ostr(monthCode), year: oi(calendarYear - i),
		}, "constrain", false)
		iso := h.calendarToIsoDate(testCalendarDate, "constrain")
		roundTrip := h.isoToCalendarDate(iso)
		if roundTrip.monthCode.v == monthCode && roundTrip.day.v == day {
			return iso
		}
	}
	assertNotReached("no recent " + h.id() + " year with " + monthCode + ", adjust monthDaySearchStartYear")
	return isoDate{}
}

// calendarFieldsToFullDate converts prepared fields into a calendar date.
func calendarFieldsToFullDate(fields calendarFields) fullCalendarDate {
	date := fullCalendarDate{
		era:       fields.era,
		eraYear:   fields.eraYear,
		monthCode: fields.monthCode,
	}
	if fields.year.ok {
		date.year = oi(toIntClamped(fields.year.v))
	}
	if fields.month.ok {
		date.month = oi(toIntClamped(fields.month.v))
	}
	if fields.day.ok {
		date.day = oi(toIntClamped(fields.day.v))
	}
	return date
}

// ---------------------------------------------------------------------------
// The non-ISO calendar implementation of the calendarImpl interface
// ---------------------------------------------------------------------------

type nonISOCalendar struct {
	h *helper
}

func (c nonISOCalendar) getFirstDayOfWeek() optInt { return optInt{} }

func (c nonISOCalendar) getMinimalDaysInFirstWeek() optInt { return optInt{} }

func (c nonISOCalendar) extraFields(fields []string) []string {
	if calendarSupportsEra(c.h.id()) {
		for _, f := range fields {
			if f == "year" {
				return []string{"era", "eraYear"}
			}
		}
	}
	return nil
}

func (c nonISOCalendar) resolveFields(fields *calendarFields, typ string) {
	id := c.h.id()
	if (typ == "date" || typ == "year-month") && !fields.year.ok {
		if !calendarSupportsEra(id) {
			throwTypeError("year is required")
		} else if !fields.era.ok || !fields.eraYear.ok {
			throwTypeError("year (or era and eraYear) are required")
		}
	}
	if (typ == "date" || typ == "month-day") && !fields.day.ok {
		throwTypeError("day is required")
	}
	if typ == "month-day" && fields.month.ok && !fields.year.ok {
		if !calendarSupportsEra(id) {
			throwTypeError("when month is present, year is required")
		} else if !fields.era.ok || !fields.eraYear.ok {
			throwTypeError("when month is present, year (or era and eraYear) are required")
		}
	}
	if c.h.hooks.calendarType() != "lunisolar" {
		// The reference implementation discards the resolved pair here and
		// only keeps the validation, so a month without a month code is
		// resolved later, with the overflow option in hand.
		resolveNonLunisolarMonth(fields.month, fields.monthCode, id, "")
	}
}

func (c nonISOCalendar) dateToISO(fields calendarFields, overflow string) isoDate {
	return c.h.calendarToIsoDate(calendarFieldsToFullDate(fields), overflow)
}

func (c nonISOCalendar) monthDayToISOReferenceDate(fields calendarFields, overflow string) isoDate {
	return c.h.monthDayFromFields(fields, overflow)
}

func (c nonISOCalendar) fieldKeysToIgnore(keys []string) []string {
	result := newOrderedSet()
	erasBeginMidYear := c.h.hooks.erasBeginMidYear()
	for _, key := range keys {
		result.add(key)
		switch key {
		case "era":
			result.add("eraYear")
			result.add("year")
		case "eraYear":
			result.add("era")
			result.add("year")
		case "year":
			result.add("era")
			result.add("eraYear")
		case "month":
			result.add("monthCode")
			if erasBeginMidYear {
				result.add("era")
				result.add("eraYear")
			}
		case "monthCode":
			result.add("month")
			if erasBeginMidYear {
				result.add("era")
				result.add("eraYear")
			}
		case "day":
			if erasBeginMidYear {
				result.add("era")
				result.add("eraYear")
			}
		}
	}
	return result.values()
}

func (c nonISOCalendar) dateAdd(iso isoDate, dur dateDuration, overflow string) isoDate {
	calendarDate := c.h.isoToCalendarDate(iso)
	added := c.h.addCalendar(calendarDate, dur, overflow)
	return c.h.calendarToIsoDate(added, "constrain")
}

func (c nonISOCalendar) dateUntil(one, two isoDate, largestUnit string) dateDuration {
	if largestUnit == "week" || largestUnit == "day" {
		weeks := 0
		days := int(isoDateToEpochDays(two.year, two.month-1, two.day) -
			isoDateToEpochDays(one.year, one.month-1, one.day))
		if largestUnit == "week" {
			weeks = days / 7
			days = days % 7
		}
		return dateDuration{weeks: float64(weeks), days: float64(days)}
	}
	calendarOne := c.h.isoToCalendarDate(one)
	calendarTwo := c.h.isoToCalendarDate(two)
	return c.h.untilCalendar(calendarOne, calendarTwo, largestUnit)
}

func (c nonISOCalendar) isoToDate(iso isoDate, req fieldRequest) calendarDateRecord {
	calendarDate := c.h.isoToCalendarDate(iso)
	record := calendarDateRecord{
		era:       calendarDate.era,
		eraYear:   calendarDate.eraYear,
		year:      calendarDate.year.v,
		month:     calendarDate.month.v,
		monthCode: calendarDate.monthCode.v,
		day:       calendarDate.day.v,
	}
	if req.dayOfWeek {
		record.dayOfWeek = isoDayOfWeek(iso)
	}
	if req.dayOfYear {
		startOfYear := c.h.startOfCalendarYear(calendarDate)
		diffDays := c.h.calendarDaysUntil(startOfYear, calendarDate)
		record.dayOfYear = diffDays + 1
	}
	if req.weekOfYear {
		record.weekOfYear = calendarDateWeekOfYear(c.h.id(), iso)
	}
	record.daysInWeek = 7
	if req.daysInMonth {
		record.daysInMonth = c.h.daysInMonth(calendarDate)
	}
	if req.daysInYear {
		startOfYearCalendar := c.h.startOfCalendarYear(calendarDate)
		startOfNextYearCalendar := c.h.addCalendar(startOfYearCalendar, dateDuration{years: 1}, "constrain")
		record.daysInYear = c.h.calendarDaysUntil(startOfYearCalendar, startOfNextYearCalendar)
	}
	if req.monthsInYear {
		record.monthsInYear = c.h.monthsInYear(calendarDate)
	}
	if req.inLeapYear {
		record.inLeapYear = c.h.inLeapYear(calendarDate)
	}
	return record
}

// ---------------------------------------------------------------------------
// Caches
// ---------------------------------------------------------------------------

type calendarCacheKey struct {
	id      string
	y, m, d int
	flags   int
}

const calendarCacheMaxEntries = 1 << 16

var (
	isoToCalendarCache = map[calendarCacheKey]fullCalendarDate{}
	calendarToISOCache = map[calendarCacheKey]isoDate{}
)

func calendarCacheGet(id string, iso isoDate) (fullCalendarDate, bool) {
	v, ok := isoToCalendarCache[calendarCacheKey{id: id, y: iso.year, m: iso.month, d: iso.day, flags: 1}]
	return v, ok
}

func calendarCacheSet(id string, iso isoDate, date fullCalendarDate) {
	if len(isoToCalendarCache) > calendarCacheMaxEntries {
		isoToCalendarCache = map[calendarCacheKey]fullCalendarDate{}
	}
	isoToCalendarCache[calendarCacheKey{id: id, y: iso.year, m: iso.month, d: iso.day, flags: 1}] = date
}

func calendarToISOCacheGet(id string, y, m, d int, overflow string) (isoDate, bool) {
	flags := 2
	if overflow == "reject" {
		flags = 3
	}
	v, ok := calendarToISOCache[calendarCacheKey{id: id, y: y, m: m, d: d, flags: flags}]
	return v, ok
}

func calendarToISOCacheSet(id string, y, m, d int, overflow string, iso isoDate) {
	flags := 2
	if overflow == "reject" {
		flags = 3
	}
	if len(calendarToISOCache) > calendarCacheMaxEntries {
		calendarToISOCache = map[calendarCacheKey]isoDate{}
	}
	calendarToISOCache[calendarCacheKey{id: id, y: y, m: m, d: d, flags: flags}] = iso
}

func isGregorianLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}
