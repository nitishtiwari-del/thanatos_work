// Package crontools parses, explains, validates and schedules five-field cron expressions
// (minute hour day-of-month month day-of-week) in the Vixie cron dialect: lists, ranges,
// steps, names for months and weekdays, 0 or 7 for Sunday, and the @ macros.
// When both day fields are restricted, a day matches if either field matches.
package crontools

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "time/tzdata" // the IANA database is embedded so that zones work in a static binary

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// FieldNames are the five cron fields in order.
var FieldNames = []string{"minute", "hour", "day_of_month", "month", "day_of_week"}

type bounds struct{ lo, hi int }

var ranges = map[string]bounds{
	"minute":       {0, 59},
	"hour":         {0, 23},
	"day_of_month": {1, 31},
	"month":        {1, 12},
	"day_of_week":  {0, 6},
}

var (
	months     = []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
	days       = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
	monthNames = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	dayNames   = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
)

// macroOrder keeps the macro listing stable in the "unknown macro" message.
var macroOrder = []string{"@yearly", "@annually", "@monthly", "@weekly", "@daily", "@midnight", "@hourly"}

var macros = map[string]string{
	"@yearly":   "0 0 1 1 *",
	"@annually": "0 0 1 1 *",
	"@monthly":  "0 0 1 * *",
	"@weekly":   "0 0 * * 0",
	"@daily":    "0 0 * * *",
	"@midnight": "0 0 * * *",
	"@hourly":   "0 * * * *",
}

// shapeKind is how a field was written, which drives the English explanation.
type shapeKind int

const (
	shapeAll shapeKind = iota
	shapeStep
	shapeSingle
	shapeRange
	shapeList
)

type shape struct {
	kind   shapeKind
	from   int
	to     int
	step   int
	value  int
	values []int
}

// ParsedField is one field of a parsed expression.
type ParsedField struct {
	Raw      string
	Values   []int
	Wildcard bool
	shape    shape
}

// ParsedCron is a parsed expression.
type ParsedCron struct {
	Expression string
	Normalised string
	Fields     map[string]*ParsedField
	Macro      string
}

// SyntaxError is a cron expression that does not parse.
type SyntaxError struct{ Message string }

func (e *SyntaxError) Error() string { return e.Message }

func syntaxErrorf(format string, args ...any) error {
	return &SyntaxError{Message: fmt.Sprintf(format, args...)}
}

var (
	digitsOnly    = regexp.MustCompile(`^\d+$`)
	quartzToken   = regexp.MustCompile(`^(?i:\d*[LW]|LW)$`)
	listSeparator = regexp.MustCompile(`[,\-/]`)
	spaceRun      = regexp.MustCompile(`\s+`)
	sundaySeven   = regexp.MustCompile(`(^|-)7(/|$)`)
)

func parseValue(token, field string) (int, error) {
	t := strings.ToLower(token)
	if field == "month" {
		for i, name := range months {
			if name == t {
				return i + 1, nil
			}
		}
	}
	if field == "day_of_week" {
		for i, name := range days {
			if name == t {
				return i, nil
			}
		}
	}
	if !digitsOnly.MatchString(t) {
		suffix := ""
		switch field {
		case "month":
			suffix = " or month name"
		case "day_of_week":
			suffix = " or weekday name"
		}
		return 0, syntaxErrorf("%s: %s is not a number%s", field, jsval.Quote(token), suffix)
	}
	n, err := strconv.Atoi(t)
	if err != nil {
		return 0, syntaxErrorf("%s: %s is not a number", field, jsval.Quote(token))
	}
	if field == "day_of_week" && n == 7 {
		n = 0
	}
	b := ranges[field]
	if n < b.lo || n > b.hi {
		return 0, syntaxErrorf("%s: %d is outside %d-%d", field, n, b.lo, b.hi)
	}
	return n, nil
}

// ParseField parses one field of an expression.
func ParseField(raw, field string) (*ParsedField, error) {
	b := ranges[field]
	if raw == "*" || (raw == "?" && (field == "day_of_month" || field == "day_of_week")) {
		values := make([]int, 0, b.hi-b.lo+1)
		for v := b.lo; v <= b.hi; v++ {
			values = append(values, v)
		}
		return &ParsedField{Raw: raw, Values: values, Wildcard: true, shape: shape{kind: shapeAll}}, nil
	}
	if strings.Contains(raw, "#") || anyQuartzToken(raw) {
		return nil, syntaxErrorf("%s: L, W and # are Quartz extensions and are not part of 5-field cron", field)
	}
	items := strings.Split(raw, ",")
	set := map[int]bool{}
	var current shape
	haveShape := false
	for _, item := range items {
		if item == "" {
			return nil, syntaxErrorf("%s: empty list item in %s", field, jsval.Quote(raw))
		}
		parts := strings.Split(item, "/")
		base := parts[0]
		var stepText string
		hasStep := len(parts) > 1
		if hasStep {
			stepText = parts[1]
		}
		if len(parts) > 2 {
			return nil, syntaxErrorf("%s: more than one / in %s", field, jsval.Quote(item))
		}
		step := 1
		if hasStep {
			if !digitsOnly.MatchString(stepText) {
				return nil, syntaxErrorf("%s: step must be a positive number in %s", field, jsval.Quote(item))
			}
			n, err := strconv.Atoi(stepText)
			if err != nil || n == 0 {
				return nil, syntaxErrorf("%s: step must be a positive number in %s", field, jsval.Quote(item))
			}
			step = n
		}
		var from, to int
		switch {
		case base == "*":
			from, to = b.lo, b.hi
		case strings.Contains(base, "-"):
			ends := strings.Split(base, "-")
			if len(ends) > 2 || ends[0] == "" || ends[1] == "" {
				return nil, syntaxErrorf("%s: bad range %s", field, jsval.Quote(base))
			}
			var err error
			if from, err = parseValue(ends[0], field); err != nil {
				return nil, err
			}
			if to, err = parseValue(ends[1], field); err != nil {
				return nil, err
			}
			if field == "day_of_week" && ends[1] == "7" {
				to = 7
			}
			if to < from {
				return nil, syntaxErrorf("%s: range %s runs backwards", field, base)
			}
		default:
			var err error
			if from, err = parseValue(base, field); err != nil {
				return nil, err
			}
			if hasStep {
				to = b.hi
			} else {
				to = from
			}
		}
		if step > b.hi-b.lo+1 {
			return nil, syntaxErrorf("%s: step %d is larger than the field range", field, step)
		}
		for v := from; v <= to; v += step {
			if field == "day_of_week" && v == 7 {
				set[0] = true
			} else {
				set[v] = true
			}
		}
		var itemShape shape
		switch {
		case hasStep:
			itemShape = shape{kind: shapeStep, from: from, to: to, step: step}
		case from == to:
			itemShape = shape{kind: shapeSingle, value: from}
		default:
			itemShape = shape{kind: shapeRange, from: from, to: to}
		}
		if !haveShape {
			current = itemShape
			haveShape = true
		} else {
			current = shape{kind: shapeList}
		}
	}
	values := make([]int, 0, len(set))
	for v := range set {
		values = append(values, v)
	}
	sort.Ints(values)
	if !haveShape || current.kind == shapeList {
		current = shape{kind: shapeList, values: values}
	}
	return &ParsedField{Raw: raw, Values: values, Wildcard: false, shape: current}, nil
}

func anyQuartzToken(raw string) bool {
	for _, token := range listSeparator.Split(raw, -1) {
		if quartzToken.MatchString(token) {
			return true
		}
	}
	return false
}

// ParseCron parses a full expression, expanding @ macros.
func ParseCron(expression string) (*ParsedCron, error) {
	trimmed := spaceRun.ReplaceAllString(strings.TrimSpace(expression), " ")
	if trimmed == "" {
		return nil, syntaxErrorf("expression is empty")
	}
	macro := ""
	source := trimmed
	if strings.HasPrefix(trimmed, "@") {
		lower := strings.ToLower(trimmed)
		expanded, ok := macros[lower]
		if !ok {
			if lower == "@reboot" {
				return nil, syntaxErrorf("@reboot runs at daemon start and has no schedule to compute")
			}
			return nil, syntaxErrorf("unknown macro %s; known: %s", trimmed, strings.Join(macroOrder, ", "))
		}
		macro = lower
		source = expanded
	}
	parts := strings.Split(source, " ")
	if len(parts) != 5 {
		suffix := ""
		if len(parts) == 6 {
			suffix = "; a leading seconds field is not supported"
		}
		return nil, syntaxErrorf("expected 5 fields (minute hour day-of-month month day-of-week), got %d%s", len(parts), suffix)
	}
	fields := map[string]*ParsedField{}
	for i, name := range FieldNames {
		field, err := ParseField(parts[i], name)
		if err != nil {
			return nil, err
		}
		fields[name] = field
	}
	return &ParsedCron{Expression: expression, Normalised: strings.Join(parts, " "), Fields: fields, Macro: macro}, nil
}

// Validation is the outcome of ValidateCron.
type Validation struct {
	Valid    bool
	Errors   []string
	Warnings []string
	Parsed   *ParsedCron
}

var daysInMonth = []int{31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

// ValidateCron parses an expression and collects warnings about surprising schedules.
func ValidateCron(expression string) Validation {
	parsed, err := ParseCron(expression)
	if err != nil {
		return Validation{Valid: false, Errors: []string{err.Error()}, Warnings: []string{}}
	}
	warnings := []string{}
	f := parsed.Fields
	if !f["day_of_month"].Wildcard && !f["day_of_week"].Wildcard {
		warnings = append(warnings, "Both day-of-month and day-of-week are restricted. In Vixie cron (Linux crontab) the job runs when EITHER matches, not both. Some schedulers (for example Quartz) require ? in one of the two fields.")
	}
	if !f["day_of_month"].Wildcard {
		reachable := false
		for _, d := range f["day_of_month"].Values {
			for _, m := range f["month"].Values {
				if d <= daysInMonth[m-1] {
					reachable = true
					break
				}
			}
			if reachable {
				break
			}
		}
		if !reachable {
			warnings = append(warnings, fmt.Sprintf("Day-of-month %s never occurs in month %s; the job never runs.", f["day_of_month"].Raw, f["month"].Raw))
		} else {
			late := false
			for _, d := range f["day_of_month"].Values {
				if d > 28 {
					late = true
					break
				}
			}
			if late && f["day_of_week"].Wildcard {
				warnings = append(warnings, fmt.Sprintf("Day-of-month %s does not exist in every month; the job is skipped in shorter months.", f["day_of_month"].Raw))
			}
		}
	}
	for _, part := range strings.Split(f["day_of_week"].Raw, ",") {
		if sundaySeven.MatchString(part) {
			warnings = append(warnings, "7 was used for Sunday; it is accepted and treated as 0, but 0 is more portable.")
			break
		}
	}
	if strings.Contains(parsed.Normalised, "?") {
		warnings = append(warnings, "? is a Quartz spelling of *; Vixie cron rejects it.")
	}
	if parsed.Macro != "" {
		warnings = append(warnings, fmt.Sprintf("%s expands to %s.", parsed.Macro, parsed.Normalised))
	}
	return Validation{Valid: true, Errors: []string{}, Warnings: warnings, Parsed: parsed}
}

func ordinal(n int) string {
	suffixes := []string{"th", "st", "nd", "rd"}
	v := n % 100
	suffix := suffixes[0]
	if idx := (v - 20) % 10; idx >= 0 && idx < len(suffixes) {
		suffix = suffixes[idx]
	} else if v >= 0 && v < len(suffixes) {
		suffix = suffixes[v]
	}
	return fmt.Sprintf("%d%s", n, suffix)
}

func joinList(items []string) string {
	if len(items) <= 1 {
		return strings.Join(items, "")
	}
	return fmt.Sprintf("%s and %s", strings.Join(items[:len(items)-1], ", "), items[len(items)-1])
}

func nameOf(field string, v int) string {
	switch field {
	case "month":
		return monthNames[v-1]
	case "day_of_week":
		return dayNames[v]
	default:
		return strconv.Itoa(v)
	}
}

func describeField(pf *ParsedField, field, unit string) string {
	s := pf.shape
	named := field == "month" || field == "day_of_week"
	switch s.kind {
	case shapeAll:
		return "every " + unit
	case shapeSingle:
		if named {
			return nameOf(field, s.value)
		}
		return fmt.Sprintf("%s %d", unit, s.value)
	case shapeRange:
		if named {
			return fmt.Sprintf("%s through %s", nameOf(field, s.from), nameOf(field, s.to))
		}
		return fmt.Sprintf("every %s from %d through %d", unit, s.from, s.to)
	case shapeStep:
		b := ranges[field]
		span := ""
		switch {
		case s.from == b.lo && s.to == b.hi:
			span = ""
		case s.to == b.hi:
			span = fmt.Sprintf(" from %s", nameOf(field, s.from))
		default:
			span = fmt.Sprintf(" from %s through %s", nameOf(field, s.from), nameOf(field, s.to))
		}
		return fmt.Sprintf("every %s %s%s", ordinal(s.step), unit, span)
	default:
		names := make([]string, 0, len(s.values))
		for _, v := range s.values {
			names = append(names, nameOf(field, v))
		}
		if named {
			return joinList(names)
		}
		return fmt.Sprintf("%ss %s", unit, joinList(names))
	}
}

func pad2(n int) string { return fmt.Sprintf("%02d", n) }

// ExplainCron renders an expression as one English sentence.
func ExplainCron(expression string) (string, error) {
	p, err := ParseCron(expression)
	if err != nil {
		return "", err
	}
	f := p.Fields
	minute := f["minute"].shape
	hour := f["hour"].shape
	var timePart string
	switch {
	case minute.kind == shapeAll && hour.kind == shapeAll:
		timePart = "Every minute"
	case minute.kind == shapeStep && minute.from == 0 && minute.to == 59 && hour.kind == shapeAll:
		timePart = fmt.Sprintf("Every %d minutes", minute.step)
	case minute.kind == shapeSingle && hour.kind == shapeSingle:
		timePart = fmt.Sprintf("At %s:%s", pad2(hour.value), pad2(minute.value))
	case minute.kind == shapeSingle && hour.kind == shapeList:
		times := make([]string, 0, len(hour.values))
		for _, h := range hour.values {
			times = append(times, fmt.Sprintf("%s:%s", pad2(h), pad2(minute.value)))
		}
		timePart = "At " + joinList(times)
	case minute.kind == shapeList && hour.kind == shapeSingle:
		times := make([]string, 0, len(minute.values))
		for _, m := range minute.values {
			times = append(times, fmt.Sprintf("%s:%s", pad2(hour.value), pad2(m)))
		}
		timePart = "At " + joinList(times)
	case minute.kind == shapeAll:
		timePart = fmt.Sprintf("Every minute of %s", describeField(f["hour"], "hour", "hour"))
	default:
		timePart = fmt.Sprintf("At %s past %s", describeField(f["minute"], "minute", "minute"), describeField(f["hour"], "hour", "hour"))
	}
	parts := []string{timePart}
	dom := ""
	if !f["day_of_month"].Wildcard {
		dom = "on " + describeField(f["day_of_month"], "day_of_month", "day-of-month")
	}
	dow := ""
	if !f["day_of_week"].Wildcard {
		dow = "on " + describeField(f["day_of_week"], "day_of_week", "day-of-week")
	}
	switch {
	case dom != "" && dow != "":
		parts = append(parts, fmt.Sprintf("%s or %s", dom, dow))
	case dom != "":
		parts = append(parts, dom)
	case dow != "":
		parts = append(parts, dow)
	}
	if !f["month"].Wildcard {
		parts = append(parts, "in "+describeField(f["month"], "month", "month"))
	}
	return strings.Join(parts, " ") + ".", nil
}

/* Time zone arithmetic. */

// IsValidTimeZone reports whether tz names a zone in the IANA database.
func IsValidTimeZone(tz string) bool {
	_, err := loadZone(tz)
	return err == nil
}

func loadZone(tz string) (*time.Location, error) {
	return time.LoadLocation(tz)
}

// LocalParts are the wall-clock fields of an instant in a zone.
type LocalParts struct {
	Year    int
	Month   int
	Day     int
	Hour    int
	Minute  int
	Weekday int
}

// Local returns the wall-clock fields of ms in zone loc.
func Local(ms int64, loc *time.Location) LocalParts {
	t := time.UnixMilli(ms).In(loc)
	return LocalParts{Year: t.Year(), Month: int(t.Month()), Day: t.Day(), Hour: t.Hour(), Minute: t.Minute(), Weekday: int(t.Weekday())}
}

// wallMs is the UTC instant that has the same calendar fields as p.
func wallMs(p LocalParts) int64 {
	return time.Date(p.Year, time.Month(p.Month), p.Day, p.Hour, p.Minute, 0, 0, time.UTC).UnixMilli()
}

func utcMs(year, month, day, hour, minute int) int64 {
	return time.Date(year, time.Month(month), day, hour, minute, 0, 0, time.UTC).UnixMilli()
}

// WallToUTC returns the instant at which the wall clock reads wall in loc.
func WallToUTC(wall int64, loc *time.Location) int64 {
	offsetAt := func(t int64) int64 { return wallMs(Local(t, loc)) - t }
	guess := wall - offsetAt(wall)
	return wall - offsetAt(guess)
}

func contains(values []int, v int) bool {
	for _, x := range values {
		if x == v {
			return true
		}
	}
	return false
}

func dayMatches(p LocalParts, c *ParsedCron) bool {
	f := c.Fields
	domOK := contains(f["day_of_month"].Values, p.Day)
	dowOK := contains(f["day_of_week"].Values, p.Weekday)
	switch {
	case f["day_of_month"].Wildcard && f["day_of_week"].Wildcard:
		return true
	case f["day_of_month"].Wildcard:
		return dowOK
	case f["day_of_week"].Wildcard:
		return domOK
	default:
		return domOK || dowOK
	}
}

// MaxRuns is the largest number of runs next_runs will return.
const MaxRuns = 100

const maxIterations = 200000

// horizonMs is ten years of 365.25 days.
const horizonMs = int64(10 * 365.25 * 86400000)

// NextRuns returns the next count run instants strictly after fromMs, as UTC milliseconds.
func NextRuns(c *ParsedCron, fromMs int64, loc *time.Location, count int) []int64 {
	out := []int64{}
	f := c.Fields
	t := (fromMs/60000)*60000 + 60000
	if fromMs < 0 && fromMs%60000 != 0 {
		t -= 60000
	}
	horizon := fromMs + horizonMs
	for iter := 0; iter < maxIterations && len(out) < count; iter++ {
		if t > horizon {
			break
		}
		p := Local(t, loc)
		advance := func(wall int64) {
			if next := WallToUTC(wall, loc); next > t+60000 {
				t = next
			} else {
				t += 60000
			}
		}
		if !contains(f["month"].Values, p.Month) {
			advance(utcMs(p.Year, p.Month+1, 1, 0, 0))
			continue
		}
		if !dayMatches(p, c) {
			advance(utcMs(p.Year, p.Month, p.Day+1, 0, 0))
			continue
		}
		if !contains(f["hour"].Values, p.Hour) {
			// Step to the next hour boundary in UTC, which visits both occurrences of a
			// repeated hour when clocks fall back.
			t = t - int64(p.Minute)*60000 + 3600000
			continue
		}
		if !contains(f["minute"].Values, p.Minute) {
			t += 60000
			continue
		}
		out = append(out, t)
		t += 60000
	}
	return out
}

// FormatLocal renders ms as local time in loc with its UTC offset.
func FormatLocal(ms int64, loc *time.Location) string {
	p := Local(ms, loc)
	offsetMin := int(math.Round(float64(wallMs(p)-ms) / 60000))
	sign := "+"
	if offsetMin < 0 {
		sign = "-"
		offsetMin = -offsetMin
	}
	return fmt.Sprintf("%d-%s-%sT%s:%s:00%s%s:%s", p.Year, pad2(p.Month), pad2(p.Day), pad2(p.Hour), pad2(p.Minute),
		sign, pad2(offsetMin/60), pad2(offsetMin%60))
}

// DayName returns the English name of a weekday index.
func DayName(weekday int) string { return dayNames[weekday] }

// ISOMillis renders a UTC instant the way Date.prototype.toISOString does.
func ISOMillis(ms int64) string {
	t := time.UnixMilli(ms).UTC()
	return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d.%03dZ", t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond()/1e6)
}
