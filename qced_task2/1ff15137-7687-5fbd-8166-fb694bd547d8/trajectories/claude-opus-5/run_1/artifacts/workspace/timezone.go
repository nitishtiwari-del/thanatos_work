package temporal

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"time"
)

// tzRule is one annual transition rule that applies after the last tabulated
// transition of a zone.
type tzRule struct {
	month        int
	week         int // 1..4, or 5 for the last such weekday of the month
	dayOfWeek    int // 0 = Sunday
	secondsOfDay int64
	offset       int64
}

// zoneData holds the offset history of one time zone.
type zoneData struct {
	initialOffset int64
	times         []int64 // transition instants, in seconds
	offsets       []int64 // offset in effect from the corresponding instant
	rules         []tzRule
}

type zoneEntry struct {
	dataIndex int
	primary   string
}

var (
	tzZonesOnce   sync.Once
	tzZones       map[string]zoneEntry
	tzDataLines   []string
	tzSupported   []string
	tzSupportedLC map[string]string
	tzDataCache   sync.Map // int -> *zoneData
)

func initTimeZoneTables() {
	tzZonesOnce.Do(func() {
		tzZones = make(map[string]zoneEntry)
		for _, line := range strings.Split(tzZoneTable, "\n") {
			if line == "" {
				continue
			}
			first := strings.IndexByte(line, '=')
			second := strings.IndexByte(line[first+1:], '=') + first + 1
			name := line[:first]
			index, err := strconv.Atoi(line[first+1 : second])
			if err != nil {
				panic(&Error{Name: "Error", Message: "corrupt time zone table"})
			}
			tzZones[name] = zoneEntry{dataIndex: index, primary: line[second+1:]}
		}
		tzDataLines = strings.Split(tzDataTable, "\n")
		tzSupported = strings.Split(tzSupportedValues, "\n")
		tzSupportedLC = make(map[string]string, len(tzSupported))
		for _, id := range tzSupported {
			tzSupportedLC[asciiLowercase(id)] = id
		}
	})
}

func parseBase36(s string) int64 {
	negative := false
	if strings.HasPrefix(s, "-") {
		negative = true
		s = s[1:]
	}
	v, err := strconv.ParseInt(s, 36, 64)
	if err != nil {
		panic(&Error{Name: "Error", Message: "corrupt time zone data"})
	}
	if negative {
		return -v
	}
	return v
}

func zoneDataByIndex(index int) *zoneData {
	if cached, ok := tzDataCache.Load(index); ok {
		return cached.(*zoneData)
	}
	line := tzDataLines[index]
	fields := strings.Split(line, "|")
	data := &zoneData{initialOffset: parseBase36(fields[0])}
	if fields[1] != "" {
		var prev int64
		for _, entry := range strings.Split(fields[1], ",") {
			colon := strings.IndexByte(entry, ':')
			delta := parseBase36(entry[:colon])
			offset := parseBase36(entry[colon+1:])
			prev += delta
			data.times = append(data.times, prev)
			data.offsets = append(data.offsets, offset)
		}
	}
	if len(fields) > 2 && fields[2] != "" {
		for _, spec := range strings.Split(fields[2], ";") {
			parts := strings.Split(spec, ".")
			data.rules = append(data.rules, tzRule{
				month:        int(parseBase36(parts[0])),
				week:         int(parseBase36(parts[1])),
				dayOfWeek:    int(parseBase36(parts[2])),
				secondsOfDay: parseBase36(parts[3]),
				offset:       parseBase36(parts[4]),
			})
		}
	}
	tzDataCache.Store(index, data)
	return data
}

// ruleDayOfMonth returns the day of month that a rule selects in a year.
func ruleDayOfMonth(year, month, week, dayOfWeek int) int {
	daysInMonth := isoDaysInMonth(year, month)
	if week == 5 {
		lastDow := int(((daysFromCivil(int64(year), int64(month), int64(daysInMonth)) % 7) + 11) % 7)
		return daysInMonth - ((lastDow - dayOfWeek + 7) % 7)
	}
	firstDow := int(((daysFromCivil(int64(year), int64(month), 1) % 7) + 11) % 7)
	return 1 + ((dayOfWeek - firstDow + 7) % 7) + (week-1)*7
}

// ruleTransition returns the instant of a rule's transition in a year.
func (z *zoneData) ruleTransition(ruleIndex, year int) int64 {
	rule := z.rules[ruleIndex]
	other := z.rules[(ruleIndex+1)%len(z.rules)]
	dom := ruleDayOfMonth(year, rule.month, rule.week, rule.dayOfWeek)
	base := daysFromCivil(int64(year), int64(rule.month), int64(dom)) * 86400
	return base + rule.secondsOfDay - other.offset
}

// offsetSecondsAt returns the zone's UTC offset, in seconds, at an instant
// given in seconds since the epoch.
func (z *zoneData) offsetSecondsAt(epochSeconds int64) int64 {
	if len(z.rules) == 2 && len(z.times) > 0 && epochSeconds >= z.times[len(z.times)-1] {
		y, _, _ := civilFromDays(floorDiv(epochSeconds, 86400))
		year := int(y)
		best := int64(math.MinInt64)
		var offset int64
		for _, candidateYear := range []int{year - 1, year, year + 1} {
			for i := range z.rules {
				at := z.ruleTransition(i, candidateYear)
				if at <= epochSeconds && at > best {
					best = at
					offset = z.rules[i].offset
				}
			}
		}
		if best != math.MinInt64 {
			return offset
		}
	}
	lo, hi := 0, len(z.times)
	for lo < hi {
		mid := (lo + hi) / 2
		if z.times[mid] <= epochSeconds {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo == 0 {
		return z.initialOffset
	}
	return z.offsets[lo-1]
}

// ---------------------------------------------------------------------------
// Time zone identifiers
// ---------------------------------------------------------------------------

var tzIDSeparators = map[byte]bool{'/': true, '-': true, '_': true}

type namedTimeZoneRecord struct {
	identifier        string
	primaryIdentifier string
}

var tzSpecialCases = map[string]string{
	"Act":            "ACT",
	"Lhi":            "LHI",
	"Nsw":            "NSW",
	"Dar_Es_Salaam":  "Dar_es_Salaam",
	"Port_Of_Spain":  "Port_of_Spain",
	"Port-Au-Prince": "Port-au-Prince",
	"Isle_Of_Man":    "Isle_of_Man",
	"Comodrivadavia": "ComodRivadavia",
	"Knox_In":        "Knox_IN",
	"Dumontdurville": "DumontDUrville",
	"Mcmurdo":        "McMurdo",
	"Denoronha":      "DeNoronha",
	"Easterisland":   "EasterIsland",
	"Bajanorte":      "BajaNorte",
	"Bajasur":        "BajaSur",
}

// getAvailableNamedTimeZoneIdentifier implements the operation of the same
// name, including its case normalization of alias identifiers.
func getAvailableNamedTimeZoneIdentifier(identifier string) (namedTimeZoneRecord, bool) {
	initTimeZoneTables()
	lower := asciiLowercase(identifier)
	if canonical, ok := tzSupportedLC[lower]; ok {
		return namedTimeZoneRecord{identifier: canonical, primaryIdentifier: canonical}, true
	}
	entry, ok := tzZones[lower]
	if !ok {
		return namedTimeZoneRecord{}, false
	}
	primaryIdentifier := entry.primary

	// Work around the legacy identifier that appears both in `backzone` and
	// in `backward` in the IANA database.
	if lower == "antarctica/south_pole" {
		primaryIdentifier = "Antarctica/McMurdo"
	}

	// Some legacy identifiers are aliases in ICU but not legal IANA
	// identifiers; reject them.
	if icuLegacyTimeZoneIDs[identifier] {
		throwRangeError("%s is a legacy time zone identifier from ICU. Use %s instead", identifier, primaryIdentifier)
	}

	chars := []byte(lower)
	for i := range chars {
		if i == 0 || tzIDSeparators[lower[i-1]] {
			if chars[i] >= 'a' && chars[i] <= 'z' {
				chars[i] -= 0x20
			}
		}
	}
	standardCase := string(chars)
	segments := strings.Split(standardCase, "/")

	if len(segments) == 1 {
		if lower == "gb-eire" {
			return namedTimeZoneRecord{identifier: "GB-Eire", primaryIdentifier: primaryIdentifier}, true
		}
		if len(lower) <= 3 || strings.ContainsAny(lower, "-0123456789") {
			return namedTimeZoneRecord{identifier: strings.ToUpper(lower), primaryIdentifier: primaryIdentifier}, true
		}
		return namedTimeZoneRecord{identifier: segments[0], primaryIdentifier: primaryIdentifier}, true
	}

	if segments[0] == "Etc" {
		etcName := segments[1]
		if etcName != "Zulu" && etcName != "Greenwich" && etcName != "Universal" {
			etcName = strings.ToUpper(etcName)
		}
		return namedTimeZoneRecord{identifier: "Etc/" + etcName, primaryIdentifier: primaryIdentifier}, true
	}

	if segments[0] == "Us" {
		return namedTimeZoneRecord{identifier: "US/" + segments[1], primaryIdentifier: primaryIdentifier}, true
	}

	if replacement, ok := tzSpecialCases[segments[1]]; ok {
		segments[1] = replacement
	}
	if len(segments) > 2 {
		if replacement, ok := tzSpecialCases[segments[2]]; ok {
			segments[2] = replacement
		}
	}
	return namedTimeZoneRecord{identifier: strings.Join(segments, "/"), primaryIdentifier: primaryIdentifier}, true
}

func isOffsetTimeZoneIdentifier(s string) bool {
	return reOffsetIdentifierFull.MatchString(s)
}

func toTemporalTimeZoneIdentifier(v any) string {
	if zdt, ok := v.(*ZonedDateTime); ok {
		return zdt.timeZone
	}
	timeZoneString := requireString(v)
	if timeZoneString == "UTC" {
		return "UTC"
	}
	parsed := parseTemporalTimeZoneString(timeZoneString)
	if parsed.hasOffset {
		return formatOffsetTimeZoneIdentifier(parsed.offsetMinutes)
	}
	record, ok := getAvailableNamedTimeZoneIdentifier(parsed.tzName)
	if !ok {
		throwRangeError("Unrecognized time zone %s", parsed.tzName)
	}
	return record.identifier
}

func timeZoneEquals(one, two string) bool {
	if one == two {
		return true
	}
	parsed1 := parseTimeZoneIdentifier(one)
	parsed2 := parseTimeZoneIdentifier(two)
	if !parsed1.hasOffset && !parsed2.hasOffset {
		record2, ok2 := getAvailableNamedTimeZoneIdentifier(two)
		assert(ok2, `"`+two+`" has an invalid time zone`)
		record1, ok1 := getAvailableNamedTimeZoneIdentifier(one)
		assert(ok1, `"`+one+`" has an invalid time zone`)
		return record1.primaryIdentifier == record2.primaryIdentifier
	}
	// One of them is an offset identifier and the other a named zone; a
	// missing offset never equals a present one.
	return parsed1.hasOffset == parsed2.hasOffset && parsed1.offsetMinutes == parsed2.offsetMinutes
}

// ---------------------------------------------------------------------------
// Offsets
// ---------------------------------------------------------------------------

func zoneDataFor(id string) *zoneData {
	initTimeZoneTables()
	entry, ok := tzZones[asciiLowercase(id)]
	if !ok {
		throwRangeError("Unrecognized time zone %s", id)
	}
	return zoneDataByIndex(entry.dataIndex)
}

func getNamedTimeZoneOffsetNanosecondsImpl(id string, epochMilliseconds float64) float64 {
	z := zoneDataFor(id)
	epochSeconds := int64(math.Floor(epochMilliseconds / 1000))
	return float64(z.offsetSecondsAt(epochSeconds)) * 1e9
}

func getNamedTimeZoneOffsetNanoseconds(id string, epochNanoseconds *big.Int) float64 {
	return getNamedTimeZoneOffsetNanosecondsImpl(id, epochNsToMs(epochNanoseconds, "floor"))
}

func getOffsetNanosecondsFor(timeZone string, epochNs *big.Int) float64 {
	parsed := parseTimeZoneIdentifier(timeZone)
	if parsed.hasOffset {
		return parsed.offsetMinutes * 60e9
	}
	return getNamedTimeZoneOffsetNanoseconds(timeZone, epochNs)
}

func getISODateTimeFor(timeZone string, epochNs *big.Int) isoDateTime {
	offsetNs := getOffsetNanosecondsFor(timeZone, epochNs)
	_, parts := getISOPartsFromEpoch(epochNs)
	return balanceISODateTime(parts.isoDate.year, parts.isoDate.month, parts.isoDate.day,
		parts.time.hour, parts.time.minute, parts.time.second,
		parts.time.millisecond, parts.time.microsecond, parts.time.nanosecond+int(offsetNs))
}

func getNamedTimeZoneDateTimeParts(id string, epochNanoseconds *big.Int) isoDateTime {
	_, parts := getISOPartsFromEpoch(epochNanoseconds)
	offsetSeconds := int64(getNamedTimeZoneOffsetNanoseconds(id, epochNanoseconds) / 1e9)
	return balanceISODateTime(parts.isoDate.year, parts.isoDate.month, parts.isoDate.day,
		parts.time.hour, parts.time.minute, parts.time.second+int(offsetSeconds),
		parts.time.millisecond, parts.time.microsecond, parts.time.nanosecond)
}

func getEpochNanosecondsFor(timeZone string, dt isoDateTime, disambiguation string) *big.Int {
	possibleEpochNs := getPossibleEpochNanoseconds(timeZone, dt)
	return disambiguatePossibleEpochNanoseconds(possibleEpochNs, timeZone, dt, disambiguation)
}

func disambiguatePossibleEpochNanoseconds(possibleEpochNs []*big.Int, timeZone string, dt isoDateTime, disambiguation string) *big.Int {
	numInstants := len(possibleEpochNs)

	if numInstants == 1 {
		return possibleEpochNs[0]
	}
	if numInstants > 0 {
		switch disambiguation {
		case "compatible", "earlier":
			return possibleEpochNs[0]
		case "later":
			return possibleEpochNs[numInstants-1]
		case "reject":
			throwRangeError("multiple instants found")
		}
	}

	if disambiguation == "reject" {
		throwRangeError("multiple instants found")
	}
	utcns := getUTCEpochNanoseconds(dt)

	dayBefore := new(big.Int).Sub(utcns, bigDayNs)
	validateEpochNanoseconds(dayBefore)
	offsetBefore := getOffsetNanosecondsFor(timeZone, dayBefore)
	dayAfter := new(big.Int).Add(utcns, bigDayNs)
	validateEpochNanoseconds(dayAfter)
	offsetAfter := getOffsetNanosecondsFor(timeZone, dayAfter)
	nanoseconds := offsetAfter - offsetBefore
	assert(math.Abs(nanoseconds) <= dayNanos, "UTC offset shift longer than 24 hours")

	switch disambiguation {
	case "earlier":
		timeDur := timeDurationFromComponents(0, 0, 0, 0, 0, -nanoseconds)
		earlierTime := addTime(dt.time, timeDur)
		earlierDate := addDaysToISODate(dt.isoDate, earlierTime.deltaDays)
		earlier := combineISODateAndTimeRecord(earlierDate, earlierTime)
		return getPossibleEpochNanoseconds(timeZone, earlier)[0]
	default: // "compatible" and "later"
		timeDur := timeDurationFromComponents(0, 0, 0, 0, 0, nanoseconds)
		laterTime := addTime(dt.time, timeDur)
		laterDate := addDaysToISODate(dt.isoDate, laterTime.deltaDays)
		later := combineISODateAndTimeRecord(laterDate, laterTime)
		possible := getPossibleEpochNanoseconds(timeZone, later)
		return possible[len(possible)-1]
	}
}

func getPossibleEpochNanoseconds(timeZone string, dt isoDateTime) []*big.Int {
	if timeZone == "UTC" {
		checkISODaysRange(dt.isoDate)
		epochNs := getUTCEpochNanoseconds(dt)
		validateEpochNanoseconds(epochNs)
		return []*big.Int{epochNs}
	}

	parsed := parseTimeZoneIdentifier(timeZone)
	if parsed.hasOffset {
		balanced := balanceISODateTime(dt.isoDate.year, dt.isoDate.month, dt.isoDate.day,
			dt.time.hour, dt.time.minute-int(parsed.offsetMinutes), dt.time.second,
			dt.time.millisecond, dt.time.microsecond, dt.time.nanosecond)
		checkISODaysRange(balanced.isoDate)
		epochNs := getUTCEpochNanoseconds(balanced)
		validateEpochNanoseconds(epochNs)
		return []*big.Int{epochNs}
	}

	return getNamedTimeZoneEpochNanoseconds(timeZone, dt)
}

func getNamedTimeZoneEpochNanoseconds(id string, dt isoDateTime) []*big.Int {
	ns := getUTCEpochNanoseconds(dt)
	nsEarlier := new(big.Int).Sub(ns, bigDayNs)
	if nsEarlier.Cmp(nsMin) < 0 {
		nsEarlier = new(big.Int).Set(nsMin)
	}
	nsLater := new(big.Int).Add(ns, bigDayNs)
	if nsLater.Cmp(nsMax) > 0 {
		nsLater = new(big.Int).Set(nsMax)
	}
	earlierOffsetNs := getNamedTimeZoneOffsetNanoseconds(id, nsEarlier)
	laterOffsetNs := getNamedTimeZoneOffsetNanoseconds(id, nsLater)

	found := []float64{earlierOffsetNs}
	if earlierOffsetNs != laterOffsetNs {
		found = append(found, laterOffsetNs)
	}
	var candidates []*big.Int
	for _, offsetNanoseconds := range found {
		epochNanoseconds := new(big.Int).Sub(ns, bigFromFloat(offsetNanoseconds))
		parts := getNamedTimeZoneDateTimeParts(id, epochNanoseconds)
		if compareISODateTime(dt, parts) != 0 {
			continue
		}
		validateEpochNanoseconds(epochNanoseconds)
		candidates = append(candidates, epochNanoseconds)
	}
	return candidates
}

func getStartOfDay(timeZone string, d isoDate) *big.Int {
	dt := combineISODateAndTimeRecord(d, midnightTimeRecord())
	possibleEpochNs := getPossibleEpochNanoseconds(timeZone, dt)
	if len(possibleEpochNs) > 0 {
		return possibleEpochNs[0]
	}

	assert(!isOffsetTimeZoneIdentifier(timeZone), "should only be reached with named time zone")

	utcns := getUTCEpochNanoseconds(dt)
	dayBefore := new(big.Int).Sub(utcns, bigDayNs)
	validateEpochNanoseconds(dayBefore)
	transition := getNamedTimeZoneNextTransition(timeZone, dayBefore)
	assert(transition != nil, "a transition must exist in a day with a gap at midnight")
	return transition
}

// ---------------------------------------------------------------------------
// Transitions
// ---------------------------------------------------------------------------

// searchWindowForTransitions returns the window, in milliseconds, that the
// transition search steps by.
func searchWindowForTransitions(id string) float64 {
	switch id {
	case "Africa/El_Aaiun":
		return dayMS * 17
	case "America/Argentina/Tucuman":
		return dayMS * 12
	case "Europe/Tirane":
		return dayMS * 11
	case "Europe/Riga":
		return dayMS * 10
	case "Europe/Simferopol", "Europe/Vienna":
		return dayMS * 9
	case "Africa/Tunis":
		return dayMS * 8
	case "America/Boa_Vista", "America/Fortaleza", "America/Maceio", "America/Noronha",
		"America/Recife", "Asia/Gaza", "Asia/Hebron", "Brazil/DeNoronha":
		return dayMS * 6
	}
	return dayMS * 19
}

// nowMilliseconds returns the current time, as Date.now() does.
func nowMilliseconds() float64 {
	return float64(time.Now().UnixMilli())
}

func getNamedTimeZoneNextTransition(id string, epochNanoseconds *big.Int) *big.Int {
	if id == "UTC" {
		return nil
	}

	epochMilliseconds := epochNsToMs(epochNanoseconds, "floor")
	if epochMilliseconds < beforeFirstDST {
		return getNamedTimeZoneNextTransition(id, epochMsToNs(beforeFirstDST))
	}

	now := nowMilliseconds()
	base := math.Max(epochMilliseconds, now)
	uppercap := base + dayMS*366*3
	leftMs := epochMilliseconds
	leftOffsetNs := getNamedTimeZoneOffsetNanosecondsImpl(id, leftMs)
	rightMs := leftMs
	rightOffsetNs := leftOffsetNs
	searchWindow := searchWindowForTransitions(id)
	for leftOffsetNs == rightOffsetNs && leftMs < uppercap {
		rightMs = leftMs + searchWindow
		if rightMs > msMax {
			return nil
		}
		rightOffsetNs = getNamedTimeZoneOffsetNanosecondsImpl(id, rightMs)
		if leftOffsetNs == rightOffsetNs {
			leftMs = rightMs
		}
	}
	if leftOffsetNs == rightOffsetNs {
		return nil
	}
	result := bisectTransition(id, leftMs, rightMs, leftOffsetNs, rightOffsetNs)
	return epochMsToNs(result)
}

func getNamedTimeZonePreviousTransition(id string, epochNanoseconds *big.Int) *big.Int {
	if id == "UTC" {
		return nil
	}

	epochMilliseconds := epochNsToMs(epochNanoseconds, "ceil")

	now := nowMilliseconds()
	lookahead := now + dayMS*366*3
	if epochMilliseconds > lookahead {
		prevBeforeLookahead := getNamedTimeZonePreviousTransition(id, epochMsToNs(lookahead))
		if prevBeforeLookahead == nil || prevBeforeLookahead.Cmp(epochMsToNs(now)) < 0 {
			return prevBeforeLookahead
		}
	}

	// Africa/Casablanca and Africa/El_Aaiun have irregular transitions that are
	// precomputed far into the future; searching backwards from an instant
	// after them would take a very long time.
	if id == "Africa/Casablanca" || id == "Africa/El_Aaiun" {
		lastPrecomputed := float64(daysFromCivil(2088, 1, 1)) * dayMS
		if lastPrecomputed < epochMilliseconds {
			return getNamedTimeZonePreviousTransition(id, epochMsToNs(lastPrecomputed))
		}
	}

	rightMs := epochMilliseconds - 1
	if rightMs < beforeFirstDST {
		return nil
	}
	rightOffsetNs := getNamedTimeZoneOffsetNanosecondsImpl(id, rightMs)
	leftMs := rightMs
	leftOffsetNs := rightOffsetNs
	searchWindow := searchWindowForTransitions(id)
	for rightOffsetNs == leftOffsetNs && rightMs > beforeFirstDST {
		leftMs = rightMs - searchWindow
		if leftMs < beforeFirstDST {
			return nil
		}
		leftOffsetNs = getNamedTimeZoneOffsetNanosecondsImpl(id, leftMs)
		if rightOffsetNs == leftOffsetNs {
			rightMs = leftMs
		}
	}
	if rightOffsetNs == leftOffsetNs {
		return nil
	}
	result := bisectTransition(id, leftMs, rightMs, leftOffsetNs, rightOffsetNs)
	return epochMsToNs(result)
}

// bisectTransition finds the millisecond at which the offset changes.
func bisectTransition(id string, left, right, lstate, rstate float64) float64 {
	for right-left > 1 {
		middle := math.Trunc((left + right) / 2)
		mstate := getNamedTimeZoneOffsetNanosecondsImpl(id, middle)
		if mstate == lstate {
			left = middle
			lstate = mstate
		} else if mstate == rstate {
			right = middle
			rstate = mstate
		} else {
			assertNotReached("invalid state in bisection")
		}
	}
	return right
}
