package temporal

// The tests in this file replay results recorded from the JavaScript
// implementation that this library replaces. Every line of the files in
// testdata holds a label describing a call and the value or exception that the
// original produced for it.

import (
	"bufio"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"
)

// valueText renders a result the way the recorded reference does.
func valueText(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case string:
		return strconv.Quote(v)
	case bool:
		return strconv.FormatBool(v)
	case float64:
		return formatJSNumber(v)
	case *big.Int:
		return v.String()
	case *Instant:
		return "Instant " + v.ToString(nil)
	case *ZonedDateTime:
		return "ZonedDateTime " + v.ToString(nil)
	case *PlainDateTime:
		return "PlainDateTime " + v.ToString(nil)
	case *PlainDate:
		return "PlainDate " + v.ToString(nil)
	case *PlainTime:
		return "PlainTime " + v.ToString(nil)
	case *PlainYearMonth:
		return "PlainYearMonth " + v.ToString(nil)
	case *PlainMonthDay:
		return "PlainMonthDay " + v.ToString(nil)
	case *Duration:
		return "Duration " + v.ToString(nil)
	}
	return "unsupported"
}

// evaluate runs the call that a label describes, catching exceptions.
func evaluate(t *testing.T, label string) (result string, supported bool) {
	defer func() {
		if r := recover(); r != nil {
			if err, ok := r.(*Error); ok {
				result = err.Name + ": " + err.Message
				supported = true
				return
			}
			panic(r)
		}
	}()
	fields := strings.Split(label, "|")
	switch {
	case fields[0] == "from" && len(fields) == 3:
		return valueText(fromByTypeName(fields[1], fields[2])), true
	case fields[0] == "zone" && len(fields) == 3:
		zone := fields[2]
		switch fields[1] {
		case "id":
			return valueText(InstantFromEpochMilliseconds(0.0).ToZonedDateTimeISO(zone).TimeZoneId()), true
		case "offset":
			return valueText(InstantFromEpochMilliseconds(0.0).ToZonedDateTimeISO(zone).Offset()), true
		case "str":
			return valueText(ZonedDateTimeFrom("2024-07-15T12:00["+zone+"]", nil).ToString(nil)), true
		}
	case fields[0] == "trans" && len(fields) == 4:
		direction := "next"
		if fields[1] == "prev" {
			direction = "previous"
		}
		zdt := InstantFrom(fields[3]).ToZonedDateTimeISO(fields[2])
		transition := zdt.GetTimeZoneTransition(direction)
		if transition == nil {
			return valueText(nil), true
		}
		return valueText(transition.ToString(nil)), true
	case fields[0] == "amb" && len(fields) == 4:
		return valueText(PlainDateTimeFrom(fields[2], nil).ToZonedDateTime(fields[1],
			DisambiguationOptions{Disambiguation: V(fields[3])}).ToString(nil)), true
	case fields[0] == "date" && len(fields) >= 4:
		date := PlainDateFrom(fields[3], nil).WithCalendar(fields[2])
		switch fields[1] {
		case "fields":
			return valueText(joinFields(date)), true
		case "add":
			return valueText(date.Add(fields[4], OverflowOptions{Overflow: V(fields[5])}).ToString(nil)), true
		case "until":
			other := PlainDateFrom(fields[4], nil).WithCalendar(fields[2])
			return valueText(date.Until(other, DifferenceOptions{LargestUnit: V(fields[5])}).ToString(nil)), true
		}
	case fields[0] == "week" && len(fields) == 2:
		date := PlainDateFrom(fields[1], nil)
		return valueText(joinNullableNumbers(date.WeekOfYear(), date.YearOfWeek())), true
	case fields[0] == "dur" && len(fields) == 4:
		duration := DurationFrom(fields[2])
		switch fields[1] {
		case "round":
			// The reference recorded this case's exceptions as string
			// results, because it caught them inside the call.
			return valueText(roundDurationOrErrorText(duration, fields[3])), true
		case "total":
			return valueText(duration.Total(DurationTotalOptions{
				Unit: V(fields[3]), RelativeTo: V("2024-01-01")})), true
		case "str":
			digits := any(fields[3])
			if value, err := strconv.ParseFloat(fields[3], 64); err == nil {
				digits = value
			}
			return valueText(duration.ToString(DurationToStringOptions{FractionalSecondDigits: V(digits)})), true
		}
	case fields[0] == "inst" && len(fields) == 5:
		instant := referenceInstants[fields[2]]
		if instant == nil {
			return "", false
		}
		switch fields[1] {
		case "round":
			return valueText(instant.Round(RoundOptions{SmallestUnit: V(fields[3]),
				RoundingIncrement: V(5.0), RoundingMode: V(fields[4])}).ToString(nil)), true
		case "str2":
			return valueText(instant.ToString(InstantToStringOptions{
				SmallestUnit: V(fields[3]), RoundingMode: V(fields[4])})), true
		}
	}
	return "", false
}

// referenceInstants are the instants that the recorded instant cases use,
// indexed as they are in the reference.
var referenceInstants = map[string]*Instant{
	"0": InstantFrom("2024-03-15T12:34:56.789123456Z"),
	"1": InstantFrom("1969-07-20T20:17:40Z"),
	"2": InstantFrom("-000300-06-15T01:02:03.004005006Z"),
	"3": InstantFromEpochNanoseconds(mustBig("-8640000000000000000000")),
	"4": InstantFromEpochNanoseconds(mustBig("8640000000000000000000")),
}

// roundDurationOrErrorText rounds a duration without a reference point,
// returning the text of the exception if there is one.
func roundDurationOrErrorText(duration *Duration, unit string) (result string) {
	defer func() {
		if r := recover(); r != nil {
			if err, ok := r.(*Error); ok {
				result = err.Name + ": " + err.Message
				return
			}
			panic(r)
		}
	}()
	return duration.Round(DurationRoundOptions{SmallestUnit: V(unit), LargestUnit: V(unit)}).ToString(nil)
}

func mustBig(text string) *big.Int {
	value, ok := new(big.Int).SetString(text, 10)
	if !ok {
		panic("bad big integer " + text)
	}
	return value
}

func fromByTypeName(name, text string) any {
	switch name {
	case "Instant":
		return InstantFrom(text)
	case "ZonedDateTime":
		return ZonedDateTimeFrom(text, nil)
	case "PlainDateTime":
		return PlainDateTimeFrom(text, nil)
	case "PlainDate":
		return PlainDateFrom(text, nil)
	case "PlainTime":
		return PlainTimeFrom(text, nil)
	case "PlainYearMonth":
		return PlainYearMonthFrom(text, nil)
	case "PlainMonthDay":
		return PlainMonthDayFrom(text, nil)
	case "Duration":
		return DurationFrom(text)
	}
	return nil
}

// joinFields renders the calendar fields of a date as the reference does.
func joinFields(d *PlainDate) string {
	parts := []string{
		nullableString(d.Era()),
		nullableNumber(d.EraYear()),
		formatJSNumber(d.Year()),
		formatJSNumber(d.Month()),
		d.MonthCode(),
		formatJSNumber(d.Day()),
		formatJSNumber(d.DayOfWeek()),
		formatJSNumber(d.DayOfYear()),
		nullableNumber(d.WeekOfYear()),
		nullableNumber(d.YearOfWeek()),
		formatJSNumber(d.DaysInWeek()),
		formatJSNumber(d.DaysInMonth()),
		formatJSNumber(d.DaysInYear()),
		formatJSNumber(d.MonthsInYear()),
		strconv.FormatBool(d.InLeapYear()),
	}
	return strings.Join(parts, ",")
}

func joinNullableNumbers(values ...*float64) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, nullableNumber(value))
	}
	return strings.Join(parts, ",")
}

func nullableNumber(value *float64) string {
	if value == nil {
		return ""
	}
	return formatJSNumber(*value)
}

func nullableString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func TestRecordedAPIResults(t *testing.T) {
	file, err := os.Open("testdata/api.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	checked, skipped := 0, 0
	for scanner.Scan() {
		line := scanner.Text()
		label, want, found := strings.Cut(line, " => ")
		if !found {
			continue
		}
		got, supported := evaluate(t, label)
		if !supported {
			skipped++
			continue
		}
		checked++
		if got != want {
			t.Errorf("%s: got %s, want %s", label, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("no cases were checked")
	}
	t.Logf("checked %d recorded results (%d labels not executable)", checked, skipped)
}

func TestRecordedCalendarFields(t *testing.T) {
	file, err := os.Open("testdata/calendars.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	checked := 0
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Split(line, "|")
		if len(fields) < 3 {
			continue
		}
		calendar := fields[0]
		epochDay, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			continue
		}
		if _, ok := calendarImpls[calendar]; !ok {
			continue
		}
		got := describeCalendarDay(calendar, epochDay)
		if got != line {
			t.Errorf("calendar %s day %d:\n got %s\nwant %s", calendar, epochDay, got, line)
		}
		checked++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("no calendar cases were checked")
	}
	t.Logf("checked %d recorded calendar dates", checked)
}

// describeCalendarDay renders one line of the recorded calendar data.
func describeCalendarDay(calendar string, epochDay int64) (result string) {
	defer func() {
		if r := recover(); r != nil {
			if err, ok := r.(*Error); ok {
				result = calendar + "|" + strconv.FormatInt(epochDay, 10) + "|ERROR|" + err.Name
				return
			}
			panic(r)
		}
	}()
	y, m, d := civilFromDays(epochDay)
	date := createTemporalDate(isoDate{year: int(y), month: int(m), day: int(d)}, "iso8601").WithCalendar(calendar)
	leap := "false"
	if date.InLeapYear() {
		leap = "true"
	}
	return strings.Join([]string{
		calendar, strconv.FormatInt(epochDay, 10),
		nullableString(date.Era()),
		nullableNumber(date.EraYear()),
		formatJSNumber(date.Year()), formatJSNumber(date.Month()), date.MonthCode(), formatJSNumber(date.Day()),
		formatJSNumber(date.DaysInMonth()), formatJSNumber(date.DaysInYear()), formatJSNumber(date.MonthsInYear()),
		leap, formatJSNumber(date.DayOfYear()),
	}, "|")
}

func TestRecordedZoneOffsets(t *testing.T) {
	file, err := os.Open("testdata/zones.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	checked := 0
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 3 {
			continue
		}
		zone := fields[0]
		milliseconds, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			continue
		}
		want, err := strconv.ParseFloat(fields[2], 64)
		if err != nil {
			continue
		}
		zdt := InstantFromEpochMilliseconds(milliseconds).ToZonedDateTimeISO(zone)
		got := zdt.OffsetNanoseconds() / 1e9
		if math.Abs(got-want) > 0 {
			t.Errorf("%s at %s: offset %s s, want %s s", zone, fields[1],
				formatJSNumber(got), formatJSNumber(want))
		}
		checked++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("no zone cases were checked")
	}
	t.Logf("checked %d recorded zone offsets", checked)
}
