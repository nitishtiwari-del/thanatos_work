package temporal

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

const (
	dayMS       = 86400000.0
	dayNanos    = dayMS * 1e6
	minuteNanos = 60e9
	msMax       = dayMS * 1e8
	yearMin     = -271821
	yearMax     = 275760
	// 1847-01-01T00:00:00Z
	beforeFirstDST = -3879763200000.0
)

var (
	nsMax         = epochMsToNs(msMax)
	nsMin         = new(big.Int).Neg(nsMax)
	datetimeNsMin = new(big.Int).Add(new(big.Int).Sub(nsMin, bigDayNs), bigOne)
	datetimeNsMax = new(big.Int).Sub(new(big.Int).Add(nsMax, bigDayNs), bigOne)
)

var builtinCalendarIDs = []string{
	"iso8601",
	"hebrew",
	"islamic-umalqura",
	"islamic-tbla",
	"islamic-civil",
	"islamicc",
	"persian",
	"ethiopic",
	"ethioaa",
	"ethiopic-amete-alem",
	"coptic",
	"chinese",
	"dangi",
	"roc",
	"indian",
	"buddhist",
	"japanese",
	"gregory",
}

var icuLegacyTimeZoneIDs = map[string]bool{
	"ACT": true, "AET": true, "AGT": true, "ART": true, "AST": true, "BET": true,
	"BST": true, "CAT": true, "CNT": true, "CST": true, "CTT": true, "EAT": true,
	"ECT": true, "IET": true, "IST": true, "JST": true, "MIT": true, "NET": true,
	"NST": true, "PLT": true, "PNT": true, "PRT": true, "PST": true, "SST": true,
	"VST": true,
}

var calendarFieldKeys = []string{
	"era", "eraYear", "year", "month", "monthCode", "day",
	"hour", "minute", "second", "millisecond", "microsecond", "nanosecond",
	"offset", "timeZone",
}

// temporalUnit describes one of the Temporal units.
type temporalUnit struct {
	plural, singular, category string
}

var temporalUnits = []temporalUnit{
	{"years", "year", "date"},
	{"months", "month", "date"},
	{"weeks", "week", "date"},
	{"days", "day", "date"},
	{"hours", "hour", "time"},
	{"minutes", "minute", "time"},
	{"seconds", "second", "time"},
	{"milliseconds", "millisecond", "time"},
	{"microseconds", "microsecond", "time"},
	{"nanoseconds", "nanosecond", "time"},
}

var unitsDescending = []string{
	"year", "month", "week", "day", "hour", "minute", "second",
	"millisecond", "microsecond", "nanosecond",
}

var singularFor = map[string]string{
	"years": "year", "months": "month", "weeks": "week", "days": "day",
	"hours": "hour", "minutes": "minute", "seconds": "second",
	"milliseconds": "millisecond", "microseconds": "microsecond", "nanoseconds": "nanosecond",
}

var nsPerTimeUnit = map[string]float64{
	"day":         dayNanos,
	"hour":        3600e9,
	"minute":      60e9,
	"second":      1e9,
	"millisecond": 1e6,
	"microsecond": 1e3,
	"nanosecond":  1,
}

var durationFields = []string{
	"days", "hours", "microseconds", "milliseconds", "minutes", "months",
	"nanoseconds", "seconds", "weeks", "years",
}

func jsTrunc(f float64) float64 { return math.Trunc(f) }

// jsMod implements the JavaScript % operator.
func jsMod(a, b float64) float64 { return math.Mod(a, b) }

func jsSign(f float64) float64 {
	if f > 0 {
		return 1
	}
	if f < 0 {
		return -1
	}
	return f
}

func toZeroPaddedDecimalString(n int, minLength int) string {
	s := strconv.Itoa(n)
	if len(s) < minLength {
		s = strings.Repeat("0", minLength-len(s)) + s
	}
	return s
}

// asciiLowercase implements the ASCII-only lowercasing of the specification.
func asciiLowercase(s string) string {
	b := []byte(s)
	for i := 0; i < len(b); i++ {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 0x20
		}
	}
	return string(b)
}

func toMonthCode(v any) string {
	monthNumber, isLeapMonth := parseMonthCode(v)
	return createMonthCode(monthNumber, isLeapMonth)
}

func toOffsetString(v any) string {
	value := toPrimitiveRequireString(v)
	parseDateTimeUTCOffset(value)
	return value
}

// parseMonthCode implements ParseMonthCode from lib/monthcode.ts.
func parseMonthCode(argument any) (monthNumber int, isLeapMonth bool) {
	value := toPrimitiveRequireString(argument)
	bad := func() {
		throwRangeError("bad month code %s; must match M01-M99 or M00L-M99L", value)
	}
	if len(value) < 3 {
		bad()
	}
	digits := value[1:3]
	monthNumber = -1
	if len(digits) == 2 && digits[0] >= '0' && digits[0] <= '9' && digits[1] >= '0' && digits[1] <= '9' {
		monthNumber = int(digits[0]-'0')*10 + int(digits[1]-'0')
	}
	isLeapMonth = len(value) == 4
	if monthNumber < 0 || value[0] != 'M' {
		bad()
	}
	if isLeapMonth {
		if value[3] != 'L' {
			bad()
		}
	} else if len(value) != 3 || monthNumber == 0 {
		bad()
	}
	return monthNumber, isLeapMonth
}

func createMonthCode(monthNumber int, isLeapMonth bool) string {
	numberPart := toZeroPaddedDecimalString(monthNumber, 2)
	if isLeapMonth {
		return "M" + numberPart + "L"
	}
	return "M" + numberPart
}

func formatCalendarAnnotation(id string, showCalendar string) string {
	if showCalendar == "never" {
		return ""
	}
	if showCalendar == "auto" && id == "iso8601" {
		return ""
	}
	flag := ""
	if showCalendar == "critical" {
		flag = "!"
	}
	return "[" + flag + "u-ca=" + id + "]"
}

// ---------------------------------------------------------------------------
// Options
// ---------------------------------------------------------------------------

const requiredOption = "~required~"

func getOption(options props, property string, allowedValues []string, fallback string) string {
	value, present := options[property]
	if present && value != nil {
		s := toJSString(value)
		for _, allowed := range allowedValues {
			if s == allowed {
				return s
			}
		}
		throwRangeError("%s must be one of %s, not %s", property, strings.Join(allowedValues, ", "), s)
	}
	if fallback == requiredOption {
		throwRangeError("%s option is required", property)
	}
	return fallback
}

func getTemporalOverflowOption(options props) string {
	return getOption(options, "overflow", []string{"constrain", "reject"}, "constrain")
}

func getTemporalDisambiguationOption(options props) string {
	return getOption(options, "disambiguation", []string{"compatible", "earlier", "later", "reject"}, "compatible")
}

func getRoundingModeOption(options props, fallback string) string {
	return getOption(options, "roundingMode", []string{
		"ceil", "floor", "expand", "trunc", "halfCeil", "halfFloor", "halfExpand", "halfTrunc", "halfEven",
	}, fallback)
}

func negateRoundingMode(roundingMode string) string {
	switch roundingMode {
	case "ceil":
		return "floor"
	case "floor":
		return "ceil"
	case "halfCeil":
		return "halfFloor"
	case "halfFloor":
		return "halfCeil"
	}
	return roundingMode
}

func getTemporalOffsetOption(options props, fallback string) string {
	return getOption(options, "offset", []string{"prefer", "use", "ignore", "reject"}, fallback)
}

func getTemporalShowCalendarNameOption(options props) string {
	return getOption(options, "calendarName", []string{"auto", "always", "never", "critical"}, "auto")
}

func getTemporalShowTimeZoneNameOption(options props) string {
	return getOption(options, "timeZoneName", []string{"auto", "never", "critical"}, "auto")
}

func getTemporalShowOffsetOption(options props) string {
	return getOption(options, "offset", []string{"auto", "never"}, "auto")
}

func getDirectionOption(options props) string {
	return getOption(options, "direction", []string{"next", "previous"}, requiredOption)
}

func getRoundingIncrementOption(options props) float64 {
	increment, present := options["roundingIncrement"]
	if !present || increment == nil {
		return 1
	}
	integerIncrement := toIntegerWithTruncation(increment)
	if integerIncrement < 1 || integerIncrement > 1e9 {
		throwRangeError("roundingIncrement must be at least 1 and at most 1e9, not %s", toJSString(increment))
	}
	return integerIncrement
}

func validateTemporalRoundingIncrement(increment, dividend float64, inclusive bool) {
	maximum := dividend
	if !inclusive {
		maximum = dividend - 1
	}
	if increment > maximum {
		throwRangeError("roundingIncrement must be at least 1 and less than %s, not %s",
			formatJSNumber(maximum), formatJSNumber(increment))
	}
	if jsMod(dividend, increment) != 0 {
		throwRangeError("Rounding increment must divide evenly into %s", formatJSNumber(dividend))
	}
}

// getTemporalFractionalSecondDigitsOption returns -1 for "auto".
func getTemporalFractionalSecondDigitsOption(options props) int {
	digitsValue, present := options["fractionalSecondDigits"]
	if !present || digitsValue == nil {
		return -1
	}
	if f, ok := digitsValue.(float64); ok {
		digitCount := math.Floor(f)
		if math.IsNaN(digitCount) || math.IsInf(digitCount, 0) || digitCount < 0 || digitCount > 9 {
			throwRangeError("fractionalSecondDigits must be 'auto' or 0 through 9, not %s", formatJSNumber(f))
		}
		return int(digitCount)
	}
	digitsString := toJSString(digitsValue)
	if digitsString != "auto" {
		throwRangeError("fractionalSecondDigits must be 'auto' or 0 through 9, not %s", digitsString)
	}
	return -1
}

// secondsStringPrecision describes the output precision of a time string.
// precision is -1 for "auto", -2 for "minute", or a digit count 0..9.
type secondsStringPrecision struct {
	precision int
	unit      string
	increment float64
}

func toSecondsStringPrecisionRecord(smallestUnit string, precision int) secondsStringPrecision {
	switch smallestUnit {
	case "minute":
		return secondsStringPrecision{precision: -2, unit: "minute", increment: 1}
	case "second":
		return secondsStringPrecision{precision: 0, unit: "second", increment: 1}
	case "millisecond":
		return secondsStringPrecision{precision: 3, unit: "millisecond", increment: 1}
	case "microsecond":
		return secondsStringPrecision{precision: 6, unit: "microsecond", increment: 1}
	case "nanosecond":
		return secondsStringPrecision{precision: 9, unit: "nanosecond", increment: 1}
	}
	switch precision {
	case -1:
		return secondsStringPrecision{precision: -1, unit: "nanosecond", increment: 1}
	case 0:
		return secondsStringPrecision{precision: 0, unit: "second", increment: 1}
	case 1, 2, 3:
		return secondsStringPrecision{precision: precision, unit: "millisecond", increment: math.Pow(10, float64(3-precision))}
	case 4, 5, 6:
		return secondsStringPrecision{precision: precision, unit: "microsecond", increment: math.Pow(10, float64(6-precision))}
	case 7, 8, 9:
		return secondsStringPrecision{precision: precision, unit: "nanosecond", increment: math.Pow(10, float64(9-precision))}
	}
	throwRangeError("fractionalSecondDigits must be 'auto' or 0 through 9, not %d", precision)
	return secondsStringPrecision{}
}

// getTemporalUnitValuedOption reads a unit-valued option. An empty result
// means the option was absent.
func getTemporalUnitValuedOption(options props, key string, required bool) string {
	allowedStrings := make([]string, 0, len(temporalUnits)*2+1)
	for _, u := range temporalUnits {
		allowedStrings = append(allowedStrings, u.singular, u.plural)
	}
	allowedStrings = append(allowedStrings, "auto")
	fallback := ""
	if required {
		fallback = requiredOption
	}
	retval := getOption(options, key, allowedStrings, fallback)
	if retval == "" {
		return ""
	}
	if singular, ok := singularFor[retval]; ok {
		return singular
	}
	return retval
}

func validateTemporalUnitValue(value string, unitGroup string, extraValues ...string) {
	if value == "" {
		return
	}
	for _, extra := range extraValues {
		if value == extra {
			return
		}
	}
	for _, u := range temporalUnits {
		if value != u.singular {
			continue
		}
		if unitGroup == "datetime" || unitGroup == u.category {
			return
		}
	}
	throwRangeError("%s not allowed as a %s unit", value, unitGroup)
}

func defaultTemporalLargestUnit(d *Duration) string {
	if d.years != 0 {
		return "year"
	}
	if d.months != 0 {
		return "month"
	}
	if d.weeks != 0 {
		return "week"
	}
	if d.days != 0 {
		return "day"
	}
	if d.hours != 0 {
		return "hour"
	}
	if d.minutes != 0 {
		return "minute"
	}
	if d.seconds != 0 {
		return "second"
	}
	if d.milliseconds != 0 {
		return "millisecond"
	}
	if d.microseconds != 0 {
		return "microsecond"
	}
	return "nanosecond"
}

func unitIndex(unit string) int {
	for i, u := range unitsDescending {
		if u == unit {
			return i
		}
	}
	return -1
}

func largerOfTwoTemporalUnits(unit1, unit2 string) string {
	if unitIndex(unit1) > unitIndex(unit2) {
		return unit2
	}
	return unit1
}

func isCalendarUnit(unit string) bool {
	return unit == "year" || unit == "month" || unit == "week"
}

func temporalUnitCategory(unit string) string {
	if isCalendarUnit(unit) || unit == "day" {
		return "date"
	}
	return "time"
}

// ---------------------------------------------------------------------------
// ISO date arithmetic
// ---------------------------------------------------------------------------

func leapYear(year int) bool {
	isDiv4 := year%4 == 0
	isDiv100 := year%100 == 0
	isDiv400 := year%400 == 0
	return isDiv4 && (!isDiv100 || isDiv400)
}

var daysInMonthStandard = [12]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
var daysInMonthLeap = [12]int{31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

func isoDaysInMonth(year, month int) int {
	if leapYear(year) {
		return daysInMonthLeap[month-1]
	}
	return daysInMonthStandard[month-1]
}

func balanceISOYearMonth(year, month int) (int, int) {
	month -= 1
	year += int(floorDiv(int64(month), 12))
	month = month % 12
	if month < 0 {
		month += 12
	}
	month += 1
	return year, month
}

func addDaysToISODate(d isoDate, days int) isoDate {
	day := d.day + days
	year, month := balanceISOYearMonth(d.year, d.month)

	const daysIn400YearCycle = 400*365 + 97
	if day > daysIn400YearCycle || day < -daysIn400YearCycle {
		nCycles := day / daysIn400YearCycle
		year += 400 * nCycles
		day -= nCycles * daysIn400YearCycle
	}

	daysInYear := 0
	testYear := year
	if month <= 2 {
		testYear = year - 1
	}
	for {
		daysInYear = 365
		if leapYear(testYear) {
			daysInYear = 366
		}
		if day >= -daysInYear {
			break
		}
		year -= 1
		testYear -= 1
		day += daysInYear
	}
	testYear += 1
	for {
		daysInYear = 365
		if leapYear(testYear) {
			daysInYear = 366
		}
		if day <= daysInYear {
			break
		}
		year += 1
		testYear += 1
		day -= daysInYear
	}

	for day < 1 {
		year, month = balanceISOYearMonth(year, month-1)
		day += isoDaysInMonth(year, month)
	}
	for day > isoDaysInMonth(year, month) {
		day -= isoDaysInMonth(year, month)
		year, month = balanceISOYearMonth(year, month+1)
	}
	return isoDate{year: year, month: month, day: day}
}

func balanceISODateTime(year, month, day, hour, minute, second, millisecond, microsecond, nanosecond int) isoDateTime {
	t := balanceTime(float64(hour), float64(minute), float64(second), float64(millisecond), float64(microsecond), float64(nanosecond))
	d := addDaysToISODate(isoDate{year: year, month: month, day: day}, t.deltaDays)
	result := combineISODateAndTimeRecord(d, t)
	result.time.deltaDays = t.deltaDays
	return result
}

func balanceTime(hourF, minuteF, secondF, millisecondF, microsecondF, nanosecondF float64) timeRecord {
	hour, minute, second := hourF, minuteF, secondF
	millisecond, microsecond, nanosecond := millisecondF, microsecondF, nanosecondF

	div, mod := truncatingDivModByPowerOf10(nanosecond, 3)
	nanosecond = mod
	microsecond += div
	if nanosecond < 0 {
		microsecond -= 1
		nanosecond += 1000
	}

	div, mod = truncatingDivModByPowerOf10(microsecond, 3)
	microsecond = mod
	millisecond += div
	if microsecond < 0 {
		millisecond -= 1
		microsecond += 1000
	}

	second += jsTrunc(millisecond / 1000)
	millisecond = jsMod(millisecond, 1000)
	if millisecond < 0 {
		second -= 1
		millisecond += 1000
	}

	minute += jsTrunc(second / 60)
	second = jsMod(second, 60)
	if second < 0 {
		minute -= 1
		second += 60
	}

	hour += jsTrunc(minute / 60)
	minute = jsMod(minute, 60)
	if minute < 0 {
		hour -= 1
		minute += 60
	}

	deltaDays := jsTrunc(hour / 24)
	hour = jsMod(hour, 24)
	if hour < 0 {
		deltaDays -= 1
		hour += 24
	}

	return timeRecord{
		deltaDays:   int(deltaDays),
		hour:        int(hour),
		minute:      int(minute),
		second:      int(second),
		millisecond: int(millisecond),
		microsecond: int(microsecond),
		nanosecond:  int(nanosecond),
	}
}

func constrainToRange(value, min, max float64) float64 {
	return math.Min(max, math.Max(min, value))
}

func constrainToRangeInt(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func constrainISODate(year, month, day int) isoDate {
	m := constrainToRangeInt(month, 1, 12)
	d := constrainToRangeInt(day, 1, isoDaysInMonth(year, m))
	return isoDate{year: year, month: m, day: d}
}

func regulateISODate(year, month, day int, overflow string) isoDate {
	switch overflow {
	case "reject":
		rejectISODate(year, month, day)
		return isoDate{year: year, month: month, day: day}
	default:
		return constrainISODate(year, month, day)
	}
}

func regulateTime(hour, minute, second, millisecond, microsecond, nanosecond int, overflow string) timeRecord {
	if overflow == "reject" {
		rejectTime(hour, minute, second, millisecond, microsecond, nanosecond)
		return timeRecord{hour: hour, minute: minute, second: second,
			millisecond: millisecond, microsecond: microsecond, nanosecond: nanosecond}
	}
	return timeRecord{
		hour:        constrainToRangeInt(hour, 0, 23),
		minute:      constrainToRangeInt(minute, 0, 59),
		second:      constrainToRangeInt(second, 0, 59),
		millisecond: constrainToRangeInt(millisecond, 0, 999),
		microsecond: constrainToRangeInt(microsecond, 0, 999),
		nanosecond:  constrainToRangeInt(nanosecond, 0, 999),
	}
}

func rejectToRange(value, min, max float64) {
	if value < min || value > max {
		throwRangeError("value out of range: %s <= %s <= %s",
			formatJSNumber(min), formatJSNumber(value), formatJSNumber(max))
	}
}

func rejectISODate(year, month, day int) {
	rejectToRange(float64(month), 1, 12)
	if month >= 1 && month <= 12 {
		rejectToRange(float64(day), 1, float64(isoDaysInMonth(year, month)))
	}
}

func rejectTime(hour, minute, second, millisecond, microsecond, nanosecond int) {
	rejectToRange(float64(hour), 0, 23)
	rejectToRange(float64(minute), 0, 59)
	rejectToRange(float64(second), 0, 59)
	rejectToRange(float64(millisecond), 0, 999)
	rejectToRange(float64(microsecond), 0, 999)
	rejectToRange(float64(nanosecond), 0, 999)
}

func rejectDateTime(year, month, day, hour, minute, second, millisecond, microsecond, nanosecond int) {
	rejectISODate(year, month, day)
	rejectTime(hour, minute, second, millisecond, microsecond, nanosecond)
}

func rejectDateRange(d isoDate) {
	dt := combineISODateAndTimeRecord(d, noonTimeRecord())
	ns := getUTCEpochNanoseconds(dt)
	if ns.Cmp(datetimeNsMin) < 0 || ns.Cmp(datetimeNsMax) > 0 {
		throwRangeError("%s is outside of supported range", isoDateToString(d))
	}
}

func rejectDateTimeRange(dt isoDateTime) {
	ns := getUTCEpochNanoseconds(dt)
	if ns.Cmp(datetimeNsMin) < 0 || ns.Cmp(datetimeNsMax) > 0 {
		throwRangeError("%s is outside of supported range", isoDateTimeToString(dt, "iso8601", -1, "never"))
	}
}

func assertISODateTimeWithinLimits(dt isoDateTime) {
	ns := getUTCEpochNanoseconds(dt)
	assert(ns.Cmp(datetimeNsMin) >= 0 && ns.Cmp(datetimeNsMax) <= 0,
		isoDateTimeToString(dt, "iso8601", -1, "never")+" is outside the representable range")
}

func validateEpochNanoseconds(epochNanoseconds *big.Int) {
	if epochNanoseconds.Cmp(nsMin) < 0 || epochNanoseconds.Cmp(nsMax) > 0 {
		throwRangeError("date/time value is outside of supported range")
	}
}

func rejectYearMonthRange(d isoDate) {
	rejectToRange(float64(d.year), yearMin, yearMax)
	if d.year == yearMin {
		rejectToRange(float64(d.month), 4, 12)
	} else if d.year == yearMax {
		rejectToRange(float64(d.month), 1, 9)
	}
}

func rejectDuration(y, mon, w, d, h, min, s, ms, us, ns float64) {
	sign := 0.0
	fields := []float64{y, mon, w, d, h, min, s, ms, us, ns}
	for _, prop := range fields {
		assert(!math.IsInf(prop, 0), "infinite values not allowed as duration fields")
		if prop != 0 {
			propSign := 1.0
			if prop < 0 {
				propSign = -1
			}
			if sign != 0 && propSign != sign {
				throwRangeError("mixed-sign values not allowed as duration fields")
			}
			sign = propSign
		}
	}
	if math.Abs(y) >= math.Pow(2, 32) || math.Abs(mon) >= math.Pow(2, 32) || math.Abs(w) >= math.Pow(2, 32) {
		throwRangeError("years, months, and weeks must be < 2³²")
	}
	msDiv, msMod := truncatingDivModByPowerOf10(ms, 3)
	usDiv, usMod := truncatingDivModByPowerOf10(us, 6)
	nsDiv, nsMod := truncatingDivModByPowerOf10(ns, 9)
	remainderSec, _ := truncatingDivModByPowerOf10(msMod*1e6+usMod*1e3+nsMod, 9)
	totalSec := d*86400 + h*3600 + min*60 + s + msDiv + usDiv + nsDiv + remainderSec
	if !isSafeInteger(totalSec) {
		throwRangeError("total of duration time units cannot exceed 9007199254740991.999999999 s")
	}
}

func isSafeInteger(f float64) bool {
	return isIntegralNumber(f) && math.Abs(f) <= 9007199254740991
}

// ---------------------------------------------------------------------------
// Epoch conversions
// ---------------------------------------------------------------------------

func epochMsToNs(epochMilliseconds float64) *big.Int {
	if !isIntegralNumber(epochMilliseconds) {
		throwRangeError("epoch milliseconds must be an integer")
	}
	return new(big.Int).Mul(bigFromFloat(epochMilliseconds), bigMillion)
}

// epochNsToMs converts with the given rounding mode ("floor", "ceil", "trunc").
func epochNsToMs(epochNanoseconds *big.Int, mode string) float64 {
	quotient, remainder := bigDivMod(epochNanoseconds, bigMillion)
	epochMilliseconds := bigToFloat(quotient)
	if mode == "floor" && remainder.Sign() < 0 {
		epochMilliseconds -= 1
	}
	if mode == "ceil" && remainder.Sign() > 0 {
		epochMilliseconds += 1
	}
	return epochMilliseconds
}

// isoDateToEpochDaysInt returns the number of days from the epoch. month is 1-based.
func isoDateToEpochDaysInt(year, month, day int) int64 {
	y, m := balanceISOYearMonth(year, month)
	return daysFromCivil(int64(y), int64(m), 1) + int64(day) - 1
}

// isoDateToEpochDays mirrors ES.ISODateToEpochDays, whose month is 0-based.
func isoDateToEpochDays(year, month, day int) float64 {
	return float64(isoDateToEpochDaysInt(year, month+1, day))
}

func getUTCEpochNanoseconds(dt isoDateTime) *big.Int {
	days := isoDateToEpochDaysInt(dt.isoDate.year, dt.isoDate.month, dt.isoDate.day)
	ns := new(big.Int).Mul(big.NewInt(days), bigDayNs)
	timeNs := int64(dt.time.hour)*3600e9 + int64(dt.time.minute)*60e9 + int64(dt.time.second)*1e9 +
		int64(dt.time.millisecond)*1e6 + int64(dt.time.microsecond)*1e3 + int64(dt.time.nanosecond)
	return ns.Add(ns, big.NewInt(timeNs))
}

func checkISODaysRange(d isoDate) {
	if math.Abs(float64(isoDateToEpochDaysInt(d.year, d.month, d.day))) > 1e8 {
		throwRangeError("date/time value %d-%d-%d is outside the supported range", d.year, d.month, d.day)
	}
}

func getISOPartsFromEpoch(epochNanoseconds *big.Int) (epochMilliseconds float64, result isoDateTime) {
	epochMilliseconds = epochNsToMs(epochNanoseconds, "trunc")
	_, rem := bigDivMod(epochNanoseconds, bigMillion)
	nanos := rem.Int64()
	if nanos < 0 {
		nanos += 1e6
		epochMilliseconds -= 1
	}
	microsecond := (nanos / 1e3) % 1e3
	nanosecond := nanos % 1e3

	ms := int64(epochMilliseconds)
	days := floorDiv(ms, 86400000)
	msOfDay := ms - days*86400000
	y, mo, d := civilFromDays(days)
	hour := msOfDay / 3600000
	minute := (msOfDay / 60000) % 60
	second := (msOfDay / 1000) % 60
	millisecond := msOfDay % 1000

	result = isoDateTime{
		isoDate: isoDate{year: int(y), month: int(mo), day: int(d)},
		time: timeRecord{hour: int(hour), minute: int(minute), second: int(second),
			millisecond: int(millisecond), microsecond: int(microsecond), nanosecond: int(nanosecond)},
	}
	return epochMilliseconds, result
}

// ---------------------------------------------------------------------------
// String formatting
// ---------------------------------------------------------------------------

func isoYearString(year int) string {
	if year < 0 || year > 9999 {
		sign := "+"
		if year < 0 {
			sign = "-"
			year = -year
		}
		return sign + toZeroPaddedDecimalString(year, 6)
	}
	return toZeroPaddedDecimalString(year, 4)
}

func isoDateTimePartString(part int) string {
	return toZeroPaddedDecimalString(part, 2)
}

func formatFractionalSeconds(subSecondNanoseconds int, precision int) string {
	var fraction string
	if precision == -1 {
		if subSecondNanoseconds == 0 {
			return ""
		}
		fraction = strings.TrimRight(toZeroPaddedDecimalString(subSecondNanoseconds, 9), "0")
	} else {
		if precision == 0 {
			return ""
		}
		fraction = toZeroPaddedDecimalString(subSecondNanoseconds, 9)[:precision]
	}
	return "." + fraction
}

func formatTimeString(hour, minute, second, subSecondNanoseconds int, precision int) string {
	result := isoDateTimePartString(hour) + ":" + isoDateTimePartString(minute)
	if precision == -2 {
		return result
	}
	result += ":" + isoDateTimePartString(second)
	result += formatFractionalSeconds(subSecondNanoseconds, precision)
	return result
}

func isoDateToString(d isoDate) string {
	return isoYearString(d.year) + "-" + isoDateTimePartString(d.month) + "-" + isoDateTimePartString(d.day)
}

func timeRecordToString(t timeRecord, precision int) string {
	subSecondNanoseconds := t.millisecond*1e6 + t.microsecond*1e3 + t.nanosecond
	return formatTimeString(t.hour, t.minute, t.second, subSecondNanoseconds, precision)
}

func isoDateTimeToString(dt isoDateTime, calendar string, precision int, showCalendar string) string {
	d := dt.isoDate
	t := dt.time
	subSecondNanoseconds := t.millisecond*1e6 + t.microsecond*1e3 + t.nanosecond
	return isoYearString(d.year) + "-" + isoDateTimePartString(d.month) + "-" + isoDateTimePartString(d.day) +
		"T" + formatTimeString(t.hour, t.minute, t.second, subSecondNanoseconds, precision) +
		formatCalendarAnnotation(calendar, showCalendar)
}

func formatUTCOffsetNanoseconds(offsetNs float64) string {
	sign := "+"
	if offsetNs < 0 {
		sign = "-"
	}
	absoluteNs := math.Abs(offsetNs)
	hour := math.Floor(absoluteNs / 3600e9)
	minute := jsMod(math.Floor(absoluteNs/60e9), 60)
	second := jsMod(math.Floor(absoluteNs/1e9), 60)
	subSecondNs := jsMod(absoluteNs, 1e9)
	precision := -1
	if second == 0 && subSecondNs == 0 {
		precision = -2
	}
	return sign + formatTimeString(int(hour), int(minute), int(second), int(subSecondNs), precision)
}

func formatOffsetTimeZoneIdentifier(offsetMinutes float64) string {
	sign := "+"
	if offsetMinutes < 0 {
		sign = "-"
	}
	absoluteMinutes := math.Abs(offsetMinutes)
	hour := math.Floor(absoluteMinutes / 60)
	minute := jsMod(absoluteMinutes, 60)
	return sign + formatTimeString(int(hour), int(minute), 0, 0, -2)
}

func formatDateTimeUTCOffsetRounded(offsetNanoseconds float64) string {
	rounded := roundNumberToIncrement(offsetNanoseconds, minuteNanos, "halfExpand")
	return formatOffsetTimeZoneIdentifier(rounded / 60e9)
}

// ---------------------------------------------------------------------------
// Comparison
// ---------------------------------------------------------------------------

func compareISODate(d1, d2 isoDate) int {
	if d1.year != d2.year {
		return comparisonResult(float64(d1.year - d2.year))
	}
	if d1.month != d2.month {
		return comparisonResult(float64(d1.month - d2.month))
	}
	if d1.day != d2.day {
		return comparisonResult(float64(d1.day - d2.day))
	}
	return 0
}

func compareTimeRecord(t1, t2 timeRecord) int {
	if t1.hour != t2.hour {
		return comparisonResult(float64(t1.hour - t2.hour))
	}
	if t1.minute != t2.minute {
		return comparisonResult(float64(t1.minute - t2.minute))
	}
	if t1.second != t2.second {
		return comparisonResult(float64(t1.second - t2.second))
	}
	if t1.millisecond != t2.millisecond {
		return comparisonResult(float64(t1.millisecond - t2.millisecond))
	}
	if t1.microsecond != t2.microsecond {
		return comparisonResult(float64(t1.microsecond - t2.microsecond))
	}
	if t1.nanosecond != t2.nanosecond {
		return comparisonResult(float64(t1.nanosecond - t2.nanosecond))
	}
	return 0
}

func compareISODateTime(dt1, dt2 isoDateTime) int {
	if dateResult := compareISODate(dt1.isoDate, dt2.isoDate); dateResult != 0 {
		return dateResult
	}
	return compareTimeRecord(dt1.time, dt2.time)
}

// canonicalizeCalendar implements CanonicalizeCalendar.
func canonicalizeCalendar(idParam string) string {
	id := asciiLowercase(idParam)
	found := false
	for _, builtin := range builtinCalendarIDs {
		if id == builtin {
			found = true
			break
		}
	}
	if !found {
		throwRangeError("invalid calendar identifier %s", id)
	}
	switch id {
	case "ethiopic-amete-alem":
		return "ethioaa"
	case "islamicc":
		return "islamic-civil"
	}
	return id
}

func calendarEquals(one, two string) bool {
	return canonicalizeCalendar(one) == canonicalizeCalendar(two)
}
