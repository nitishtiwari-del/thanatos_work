// Package crontools parses, explains, validates and schedules five-field cron
// expressions in the Vixie cron dialect.
package crontools

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/tz"
)

// FieldNames lists the five cron fields in order.
var FieldNames = []string{"minute", "hour", "day_of_month", "month", "day_of_week"}

type bounds struct{ lo, hi int }

var ranges = map[string]bounds{
	"minute":       {0, 59},
	"hour":         {0, 23},
	"day_of_month": {1, 31},
	"month":        {1, 12},
	"day_of_week":  {0, 6},
}

var months = []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
var days = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
var monthNames = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
var dayNames = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

var macros = []struct{ name, expansion string }{
	{"@yearly", "0 0 1 1 *"},
	{"@annually", "0 0 1 1 *"},
	{"@monthly", "0 0 1 * *"},
	{"@weekly", "0 0 * * 0"},
	{"@daily", "0 0 * * *"},
	{"@midnight", "0 0 * * *"},
	{"@hourly", "0 * * * *"},
}

// SyntaxError is the CronSyntaxError the original throws.
type SyntaxError struct{ msg string }

func (e *SyntaxError) Error() string { return e.msg }

// ShapeKind describes what a field looks like to the explainer.
type ShapeKind int

const (
	ShapeAll ShapeKind = iota
	ShapeStep
	ShapeSingle
	ShapeRange
	ShapeList
)

// Shape describes the field for the explainer.
type Shape struct {
	Kind  ShapeKind
	From  int
	To    int
	Step  int
	Value int
	List  []int
}

// ParsedField is one parsed cron field.
type ParsedField struct {
	Raw      string
	Values   []int
	Wildcard bool
	Shape    Shape
}

// ParsedCron is a whole expression.
type ParsedCron struct {
	Expression string
	Normalised string
	Fields     map[string]ParsedField
	Macro      string // empty when the expression is not a macro
	hasMacro   bool
}

// Matches reports whether the day fields accept the given day, with Vixie
// cron's OR semantics when both are restricted.
func (c *ParsedCron) matchesDay(day, weekday int) bool {
	f := c.Fields
	domOK := contains(f["day_of_month"].Values, day)
	dowOK := contains(f["day_of_week"].Values, weekday)
	if f["day_of_month"].Wildcard && f["day_of_week"].Wildcard {
		return true
	}
	if f["day_of_month"].Wildcard {
		return dowOK
	}
	if f["day_of_week"].Wildcard {
		return domOK
	}
	return domOK || dowOK
}

func contains(values []int, v int) bool {
	for _, x := range values {
		if x == v {
			return true
		}
	}
	return false
}

// parseValue converts one token, mirroring the original's messages.
func parseValue(token, field string) (int, error) {
	t := strings.ToLower(token)
	if field == "month" {
		if idx := indexOf(months, t); idx >= 0 {
			return idx + 1, nil
		}
	}
	if field == "day_of_week" {
		if idx := indexOf(days, t); idx >= 0 {
			return idx, nil
		}
	}
	if !allDigits(t) {
		suffix := ""
		switch field {
		case "month":
			suffix = " or month name"
		case "day_of_week":
			suffix = " or weekday name"
		}
		return 0, &SyntaxError{msg: field + ": " + jsval.MustStringify(token, 0) + " is not a number" + suffix}
	}
	n := parseUint(t)
	if field == "day_of_week" && n == 7 {
		n = 0
	}
	b := ranges[field]
	if n < b.lo || n > b.hi {
		return 0, &SyntaxError{msg: field + ": " + strconv.Itoa(n) + " is outside " + strconv.Itoa(b.lo) + "-" + strconv.Itoa(b.hi)}
	}
	return n, nil
}

func indexOf(list []string, s string) int {
	for i, x := range list {
		if x == s {
			return i
		}
	}
	return -1
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func parseUint(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		n = n*10 + int(s[i]-'0')
	}
	return n
}

// hasQuartzToken implements the original's L/W/# rejection.
func hasQuartzToken(raw, field string) bool {
	if strings.Contains(raw, "#") {
		return true
	}
	for _, tok := range splitAny(raw, ",-/") {
		// /^(\d*[LW]|LW)$/i: any digits then L or W, or a bare LW.
		if len(tok) == 0 {
			continue
		}
		digits := 0
		for digits < len(tok) && tok[digits] >= '0' && tok[digits] <= '9' {
			digits++
		}
		rest := strings.ToLower(tok[digits:])
		if digits < len(tok) && (rest == "l" || rest == "w") {
			return true
		}
		if digits == 0 && rest == "lw" {
			return true
		}
	}
	return false
}

func splitAny(s, seps string) []string {
	f := func(r rune) bool { return strings.ContainsRune(seps, r) }
	return strings.FieldsFunc(s, f)
}

// ParseField parses one field of the expression.
func ParseField(raw, field string) (ParsedField, error) {
	b := ranges[field]
	if raw == "*" || (raw == "?" && (field == "day_of_month" || field == "day_of_week")) {
		values := make([]int, 0, b.hi-b.lo+1)
		for v := b.lo; v <= b.hi; v++ {
			values = append(values, v)
		}
		return ParsedField{Raw: raw, Values: values, Wildcard: true, Shape: Shape{Kind: ShapeAll}}, nil
	}
	if hasQuartzToken(raw, field) {
		return ParsedField{}, &SyntaxError{msg: field + ": L, W and # are Quartz extensions and are not part of 5-field cron"}
	}
	items := strings.Split(raw, ",")
	set := map[int]bool{}
	var shape *Shape
	for _, item := range items {
		if item == "" {
			return ParsedField{}, &SyntaxError{msg: field + ": empty list item in " + jsval.MustStringify(raw, 0)}
		}
		parts := strings.Split(item, "/")
		if len(parts) > 2 {
			return ParsedField{}, &SyntaxError{msg: field + ": more than one / in " + jsval.MustStringify(item, 0)}
		}
		base := parts[0]
		step := 1
		hasStep := len(parts) == 2
		if hasStep {
			stepText := parts[1]
			if !allDigits(stepText) || parseUint(stepText) == 0 {
				return ParsedField{}, &SyntaxError{msg: field + ": step must be a positive number in " + jsval.MustStringify(item, 0)}
			}
			step = parseUint(stepText)
		}
		var from, to int
		switch {
		case base == "*":
			from, to = b.lo, b.hi
		case strings.Contains(base, "-"):
			boundsParts := strings.Split(base, "-")
			if len(boundsParts) > 2 || boundsParts[0] == "" || boundsParts[1] == "" {
				return ParsedField{}, &SyntaxError{msg: field + ": bad range " + jsval.MustStringify(base, 0)}
			}
			a := boundsParts[0]
			bb := boundsParts[1]
			var err error
			from, err = parseValue(a, field)
			if err != nil {
				return ParsedField{}, err
			}
			to, err = parseValue(bb, field)
			if err != nil {
				return ParsedField{}, err
			}
			if field == "day_of_week" && bb == "7" {
				to = 7
			}
			if to < from {
				return ParsedField{}, &SyntaxError{msg: field + ": range " + base + " runs backwards"}
			}
		default:
			var err error
			from, err = parseValue(base, field)
			if err != nil {
				return ParsedField{}, err
			}
			if hasStep {
				to = b.hi
			} else {
				to = from
			}
		}
		if step > b.hi-b.lo+1 {
			return ParsedField{}, &SyntaxError{msg: field + ": step " + strconv.Itoa(step) + " is larger than the field range"}
		}
		itemValues := []int{}
		for v := from; v <= to; v += step {
			if field == "day_of_week" && v == 7 {
				itemValues = append(itemValues, 0)
			} else {
				itemValues = append(itemValues, v)
			}
		}
		for _, v := range itemValues {
			set[v] = true
		}
		itemShape := Shape{}
		if hasStep {
			itemShape = Shape{Kind: ShapeStep, From: from, To: to, Step: step}
		} else if from == to {
			itemShape = Shape{Kind: ShapeSingle, Value: from}
		} else {
			itemShape = Shape{Kind: ShapeRange, From: from, To: to}
		}
		if shape == nil {
			s := itemShape
			shape = &s
		} else {
			shape = &Shape{Kind: ShapeList, List: []int{}}
		}
	}
	values := make([]int, 0, len(set))
	for v := range set {
		values = append(values, v)
	}
	sort.Ints(values)
	finalShape := Shape{Kind: ShapeList, List: values}
	if shape != nil {
		if shape.Kind == ShapeList {
			finalShape = Shape{Kind: ShapeList, List: values}
		} else {
			finalShape = *shape
		}
	}
	return ParsedField{Raw: raw, Values: values, Wildcard: false, Shape: finalShape}, nil
}

// ParseCron parses a whole expression, macro included.
func ParseCron(expression string) (*ParsedCron, error) {
	trimmed := strings.Join(strings.Fields(expression), " ")
	if trimmed == "" {
		return nil, &SyntaxError{msg: "expression is empty"}
	}
	macro := ""
	source := trimmed
	if strings.HasPrefix(trimmed, "@") {
		lower := strings.ToLower(trimmed)
		found := ""
		for _, m := range macros {
			if m.name == lower {
				found = m.expansion
				break
			}
		}
		if found == "" {
			if lower == "@reboot" {
				return nil, &SyntaxError{msg: "@reboot runs at daemon start and has no schedule to compute"}
			}
			names := make([]string, len(macros))
			for i, m := range macros {
				names[i] = m.name
			}
			return nil, &SyntaxError{msg: "unknown macro " + trimmed + "; known: " + strings.Join(names, ", ")}
		}
		macro = lower
		source = found
	}
	parts := strings.Split(source, " ")
	if len(parts) != 5 {
		extra := ""
		if len(parts) == 6 {
			extra = "; a leading seconds field is not supported"
		}
		return nil, &SyntaxError{msg: "expected 5 fields (minute hour day-of-month month day-of-week), got " + strconv.Itoa(len(parts)) + extra}
	}
	fields := map[string]ParsedField{}
	for i, name := range FieldNames {
		pf, err := ParseField(parts[i], name)
		if err != nil {
			return nil, err
		}
		fields[name] = pf
	}
	return &ParsedCron{Expression: expression, Normalised: strings.Join(parts, " "), Fields: fields, Macro: macro, hasMacro: macro != ""}, nil
}

// Validation is the result of ValidateCron.
type Validation struct {
	Valid    bool
	Errors   []string
	Warnings []string
	Parsed   *ParsedCron
}

var daysInMonth = []int{31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

// ValidateCron parses and adds warnings for surprising expressions.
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
				}
			}
		}
		if !reachable {
			warnings = append(warnings, "Day-of-month "+f["day_of_month"].Raw+" never occurs in month "+f["month"].Raw+"; the job never runs.")
		} else {
			over28 := false
			for _, d := range f["day_of_month"].Values {
				if d > 28 {
					over28 = true
				}
			}
			if over28 && f["day_of_week"].Wildcard {
				warnings = append(warnings, "Day-of-month "+f["day_of_month"].Raw+" does not exist in every month; the job is skipped in shorter months.")
			}
		}
	}
	for _, p := range strings.Split(f["day_of_week"].Raw, ",") {
		if sevenForSunday(p) {
			warnings = append(warnings, "7 was used for Sunday; it is accepted and treated as 0, but 0 is more portable.")
			break
		}
	}
	if strings.Contains(parsed.Normalised, "?") {
		warnings = append(warnings, "? is a Quartz spelling of *; Vixie cron rejects it.")
	}
	if parsed.hasMacro {
		warnings = append(warnings, parsed.Macro+" expands to "+parsed.Normalised+".")
	}
	return Validation{Valid: true, Errors: []string{}, Warnings: warnings, Parsed: parsed}
}

// sevenForSunday implements /(^|-)7(\/|$)/.
func sevenForSunday(p string) bool {
	for i := 0; i+len("7") <= len(p); i++ {
		if p[i] != '7' {
			continue
		}
		before := i == 0 || p[i-1] == '-'
		after := i+1 == len(p) || p[i+1] == '/'
		if before && after {
			return true
		}
	}
	return false
}

func ordinal(n int) string {
	s := []string{"th", "st", "nd", "rd"}
	v := n % 100
	// JavaScript: s[(v-20)%10] ?? s[v] ?? s[0], where % keeps the dividend's
	// sign, so a negative index yields "undefined".
	idx := (v - 20) % 10
	if idx >= 0 && idx < len(s) {
		return strconv.Itoa(n) + s[idx]
	}
	if v >= 0 && v < len(s) {
		return strconv.Itoa(n) + s[v]
	}
	return strconv.Itoa(n) + s[0]
}

func joinList(items []string) string {
	if len(items) <= 1 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

func nameOf(field string, v int) string {
	// The original indexes the names array and yields "undefined" past its
	// end (day-of-week 7); that quirk is kept.
	if field == "month" {
		if v-1 < 0 || v-1 >= len(monthNames) {
			return "undefined"
		}
		return monthNames[v-1]
	}
	if field == "day_of_week" {
		if v < 0 || v >= len(dayNames) {
			return "undefined"
		}
		return dayNames[v]
	}
	return strconv.Itoa(v)
}

func describeField(pf ParsedField, field, unit string) string {
	s := pf.Shape
	switch s.Kind {
	case ShapeAll:
		return "every " + unit
	case ShapeSingle:
		if field == "month" || field == "day_of_week" {
			return nameOf(field, s.Value)
		}
		return unit + " " + strconv.Itoa(s.Value)
	case ShapeRange:
		if field == "month" || field == "day_of_week" {
			return nameOf(field, s.From) + " through " + nameOf(field, s.To)
		}
		return "every " + unit + " from " + strconv.Itoa(s.From) + " through " + strconv.Itoa(s.To)
	case ShapeStep:
		b := ranges[field]
		span := ""
		if s.From == b.lo && s.To == b.hi {
			span = ""
		} else if s.To == b.hi {
			span = " from " + nameOf(field, s.From)
		} else {
			span = " from " + nameOf(field, s.From) + " through " + nameOf(field, s.To)
		}
		return "every " + ordinal(s.Step) + " " + unit + span
	case ShapeList:
		if field == "month" || field == "day_of_week" {
			items := make([]string, len(s.List))
			for i, v := range s.List {
				items[i] = nameOf(field, v)
			}
			return joinList(items)
		}
		items := make([]string, len(s.List))
		for i, v := range s.List {
			items[i] = strconv.Itoa(v)
		}
		return unit + "s " + joinList(items)
	}
	return ""
}

// ExplainCron renders the expression as one English sentence.
func ExplainCron(expression string) (string, error) {
	p, err := ParseCron(expression)
	if err != nil {
		return "", err
	}
	f := p.Fields
	pad := func(n int) string {
		if n < 10 {
			return "0" + strconv.Itoa(n)
		}
		return strconv.Itoa(n)
	}
	minute := f["minute"].Shape
	hour := f["hour"].Shape
	var timePart string
	switch {
	case minute.Kind == ShapeAll && hour.Kind == ShapeAll:
		timePart = "Every minute"
	case minute.Kind == ShapeStep && minute.From == 0 && minute.To == 59 && hour.Kind == ShapeAll:
		timePart = "Every " + strconv.Itoa(minute.Step) + " minutes"
	case minute.Kind == ShapeSingle && hour.Kind == ShapeSingle:
		timePart = "At " + pad(hour.Value) + ":" + pad(minute.Value)
	case minute.Kind == ShapeSingle && hour.Kind == ShapeList:
		items := make([]string, len(hour.List))
		for i, h := range hour.List {
			items[i] = pad(h) + ":" + pad(minute.Value)
		}
		timePart = "At " + joinList(items)
	case minute.Kind == ShapeList && hour.Kind == ShapeSingle:
		items := make([]string, len(minute.List))
		for i, m := range minute.List {
			items[i] = pad(hour.Value) + ":" + pad(m)
		}
		timePart = "At " + joinList(items)
	case minute.Kind == ShapeAll:
		timePart = "Every minute of " + describeField(f["hour"], "hour", "hour")
	default:
		timePart = "At " + describeField(f["minute"], "minute", "minute") + " past " + describeField(f["hour"], "hour", "hour")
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
	if dom != "" && dow != "" {
		parts = append(parts, dom+" or "+dow)
	} else if dom != "" || dow != "" {
		parts = append(parts, dom+dow)
	}
	if !f["month"].Wildcard {
		parts = append(parts, "in "+describeField(f["month"], "month", "month"))
	}
	return strings.Join(parts, " ") + ".", nil
}

// IsValidTimeZone reports whether the name is a zone the runtime accepts.
func IsValidTimeZone(name string) bool {
	_, ok := tz.Load(name)
	return ok
}

// LocalTime is the local calendar time of an instant in a zone.
type LocalTime struct {
	Year    int
	Month   int
	Day     int
	Hour    int
	Minute  int
	Weekday int
}

// LocalParts returns the local calendar parts of ms in tz.
func LocalParts(ms int64, zone string) (LocalTime, bool) {
	loc, ok := tz.Load(zone)
	if !ok {
		return LocalTime{}, false
	}
	t := time.UnixMilli(ms).In(loc)
	return LocalTime{
		Year:    t.Year(),
		Month:   int(t.Month()),
		Day:     t.Day(),
		Hour:    t.Hour(),
		Minute:  t.Minute(),
		Weekday: weekdayIndex(t.Weekday()),
	}, true
}

func weekdayIndex(w time.Weekday) int {
	// time.Weekday: Sunday = 0, matching cron's numbering.
	return int(w)
}

// wallMs is the wall-clock time of p as if it were UTC.
func wallMs(p LocalTime) int64 {
	return time.Date(p.Year, time.Month(p.Month), p.Day, p.Hour, p.Minute, 0, 0, time.UTC).UnixMilli()
}

// WallToUTC returns the instant at which the wall-clock time occurs in tz
// (approximate inside DST gaps).
func WallToUTC(wall int64, zone string) int64 {
	offsetAt := func(t int64) int64 {
		p, _ := LocalParts(t, zone)
		return wallMs(p) - t
	}
	guess := wall - offsetAt(wall)
	return wall - offsetAt(guess)
}

// Matches reports whether the minute matches the expression.
func Matches(p LocalTime, c *ParsedCron) bool {
	f := c.Fields
	if !contains(f["minute"].Values, p.Minute) || !contains(f["hour"].Values, p.Hour) || !contains(f["month"].Values, p.Month) {
		return false
	}
	return c.matchesDay(p.Day, p.Weekday)
}

// MaxRuns is the largest count next_runs accepts.
const MaxRuns = 100

const maxIterations = 200_000

// HorizonMS is the ten-year horizon next_runs searches.
const HorizonMS = 315576000000

// NextRuns returns the next count run instants strictly after fromMs.
func NextRuns(c *ParsedCron, fromMS int64, zone string, count int) []int64 {
	_, ok := tz.Load(zone)
	if !ok {
		return nil
	}
	out := []int64{}
	f := c.Fields
	t := floorDiv(fromMS, 60_000)*60_000 + 60_000
	horizon := fromMS + HorizonMS
	for iter := 0; iter < maxIterations && len(out) < count; iter++ {
		if t > horizon {
			break
		}
		p, _ := LocalParts(t, zone)
		advance := func(wall int64) {
			next := WallToUTC(wall, zone)
			if next < t+60_000 {
				next = t + 60_000
			}
			t = next
		}
		if !contains(f["month"].Values, p.Month) {
			// JavaScript's Date.UTC takes a zero-based month, so the original
			// advances to the first of the following month.
			advance(time.Date(p.Year, time.Month(p.Month)+1, 1, 0, 0, 0, 0, time.UTC).UnixMilli())
			continue
		}
		if !c.matchesDay(p.Day, p.Weekday) {
			advance(time.Date(p.Year, time.Month(p.Month), p.Day+1, 0, 0, 0, 0, time.UTC).UnixMilli())
			continue
		}
		if !contains(f["hour"].Values, p.Hour) {
			t = t - int64(p.Minute)*60_000 + 3_600_000
			continue
		}
		if !contains(f["minute"].Values, p.Minute) {
			t += 60_000
			continue
		}
		out = append(out, t)
		t += 60_000
	}
	return out
}

// FormatLocal renders the local time with its UTC offset, as the original does.
func FormatLocal(ms int64, zone string) (string, bool) {
	p, ok := LocalParts(ms, zone)
	if !ok {
		return "", false
	}
	pad := func(n int) string {
		if n < 10 {
			return "0" + strconv.Itoa(n)
		}
		return strconv.Itoa(n)
	}
	offsetMin := int64(math.Floor(float64(wallMs(p)-ms)/60_000 + 0.5))
	sign := "+"
	if offsetMin < 0 {
		sign = "-"
	}
	abs := offsetMin
	if abs < 0 {
		abs = -abs
	}
	return strconv.Itoa(p.Year) + "-" + pad(p.Month) + "-" + pad(p.Day) + "T" + pad(p.Hour) + ":" + pad(p.Minute) + ":00" + sign + pad(int(abs/60)) + ":" + pad(int(abs%60)), true
}

// floorDiv rounds toward negative infinity, like JavaScript's Math.floor.
func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// DayNames exposes the weekday names for next_runs output.
var DayNames = dayNames
