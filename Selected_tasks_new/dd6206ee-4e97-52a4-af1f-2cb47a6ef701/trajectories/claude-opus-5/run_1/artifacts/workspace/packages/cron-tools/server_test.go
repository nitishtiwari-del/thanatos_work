package crontools

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

func args(pairs ...jsval.Pair) jsval.Value { return jsval.O(pairs...) }

func TestListsTheFourTools(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	names := c.ToolNames()
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	mcptest.EqualSlice(t, "tools/list names sorted", sorted, []string{"explain_cron", "next_runs", "parse_cron", "validate_cron"})
	mcptest.Equal(t, "initialize serverInfo.name", c.ServerName(), ServerName)
}

func TestParseCronExpandsListsRangesStepsNamesAndMacros(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	r := c.CallJSON("parse_cron", args(jsval.P("expression", jsval.S("*/15 9-17 1,15 jan-mar mon-fri"))))
	fields := r.Get("fields")
	mcptest.EqualSlice(t, `parse_cron fields.minute.values`, mcptest.IntsOf(fields.Get("minute").Get("values")), []int{0, 15, 30, 45})
	mcptest.EqualSlice(t, `parse_cron fields.hour.values`, mcptest.IntsOf(fields.Get("hour").Get("values")), []int{9, 10, 11, 12, 13, 14, 15, 16, 17})
	mcptest.EqualSlice(t, `parse_cron fields.day_of_month.values`, mcptest.IntsOf(fields.Get("day_of_month").Get("values")), []int{1, 15})
	mcptest.EqualSlice(t, `parse_cron fields.month.values`, mcptest.IntsOf(fields.Get("month").Get("values")), []int{1, 2, 3})
	mcptest.EqualSlice(t, `parse_cron fields.day_of_week.values`, mcptest.IntsOf(fields.Get("day_of_week").Get("values")), []int{1, 2, 3, 4, 5})
	mcptest.Equal(t, `parse_cron fields.minute.wildcard`, fields.Get("minute").Get("wildcard").Bool(), false)

	macro := c.CallJSON("parse_cron", args(jsval.P("expression", jsval.S("@weekly"))))
	mcptest.Equal(t, `parse_cron "@weekly" normalised`, macro.Get("normalised").Str(), "0 0 * * 0")
	mcptest.Equal(t, `parse_cron "@weekly" macro`, macro.Get("macro").Str(), "@weekly")

	sunday, err := ParseCron("0 0 * * 7")
	if err != nil {
		t.Fatalf(`ParseCron("0 0 * * 7") returned error %v, want a parsed expression`, err)
	}
	mcptest.EqualSlice(t, `ParseCron("0 0 * * 7") day_of_week values`, sunday.Fields["day_of_week"].Values, []int{0})
	stepped, err := ParseCron("5/20 * * * *")
	if err != nil {
		t.Fatalf(`ParseCron("5/20 * * * *") returned error %v, want a parsed expression`, err)
	}
	mcptest.EqualSlice(t, `ParseCron("5/20 * * * *") minute values`, stepped.Fields["minute"].Values, []int{5, 25, 45})

	for _, bad := range []string{"* * * *", "60 * * * *", "* 24 * * *", "* * 0 * *", "* * * 13 *", "* * * * 8", "*/0 * * * *", "a * * * *", "0 0 L * *", "@reboot", "1-5-7 * * * *", "0 0 * * 1#2", "* * * * * *"} {
		result := c.Call("parse_cron", args(jsval.P("expression", jsval.S(bad))))
		mcptest.True(t, "parse_cron "+jsval.Quote(bad)+" isError", result.IsError)
	}
}

func TestExplainCronProducesReadableSentences(t *testing.T) {
	cases := [][2]string{
		{"* * * * *", "Every minute."},
		{"*/5 * * * *", "Every 5 minutes."},
		{"30 9 * * *", "At 09:30."},
		{"0 9,17 * * *", "At 09:00 and 17:00."},
		{"0,30 9 * * *", "At 09:00 and 09:30."},
		{"*/15 9-17 * * 1-5", "At every 15th minute past every hour from 9 through 17 on Monday through Friday."},
		{"0 0 1 * *", "At 00:00 on day-of-month 1."},
		{"0 0 1,15 * 1", "At 00:00 on day-of-months 1 and 15 or on Monday."},
		{"0 12 * jan,jul *", "At 12:00 in January and July."},
		{"5 * * * *", "At minute 5 past every hour."},
		{"* 9 * * *", "Every minute of hour 9."},
		{"0 */6 * * *", "At minute 0 past every 6th hour."},
		{"@daily", "At 00:00."},
	}
	for _, tc := range cases {
		got, err := ExplainCron(tc[0])
		if err != nil {
			t.Fatalf("ExplainCron(%q) returned error %v, want %q", tc[0], err, tc[1])
		}
		mcptest.Equal(t, "ExplainCron("+jsval.Quote(tc[0])+")", got, tc[1])
	}

	c := mcptest.Connect(t, NewServer())
	r := c.CallJSON("explain_cron", args(jsval.P("expression", jsval.S("0 0 1,15 * 1"))))
	mcptest.Equal(t, `explain_cron "0 0 1,15 * 1" explanation`, r.Get("explanation").Str(), "At 00:00 on day-of-months 1 and 15 or on Monday.")
	mcptest.AnyMatch(t, `explain_cron "0 0 1,15 * 1" warnings`, mcptest.StringsOf(r.Get("warnings")), "EITHER")
	bad := c.Call("explain_cron", args(jsval.P("expression", jsval.S("nope"))))
	mcptest.True(t, `explain_cron "nope" isError`, bad.IsError)
}

func TestValidateCronReportsErrorsAndWarnings(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	ok := c.CallJSON("validate_cron", args(jsval.P("expression", jsval.S("0 9 * * 1-5"))))
	mcptest.Equal(t, `validate_cron "0 9 * * 1-5" valid`, ok.Get("valid").Bool(), true)
	mcptest.EqualSlice(t, `validate_cron "0 9 * * 1-5" warnings`, mcptest.StringsOf(ok.Get("warnings")), []string{})

	never := c.CallJSON("validate_cron", args(jsval.P("expression", jsval.S("0 0 31 2,4 *"))))
	mcptest.Equal(t, `validate_cron "0 0 31 2,4 *" valid`, never.Get("valid").Bool(), true)
	mcptest.AnyMatch(t, `validate_cron "0 0 31 2,4 *" warnings`, mcptest.StringsOf(never.Get("warnings")), "never runs")

	short := ValidateCron("0 0 31 * *")
	mcptest.AnyMatch(t, `ValidateCron("0 0 31 * *") warnings`, short.Warnings, "shorter months")

	bad := c.CallJSON("validate_cron", args(jsval.P("expression", jsval.S("0 0 * * 1,2,9"))))
	mcptest.Equal(t, `validate_cron "0 0 * * 1,2,9" valid`, bad.Get("valid").Bool(), false)
	mcptest.Match(t, `validate_cron "0 0 * * 1,2,9" errors[0]`, mcptest.StringsOf(bad.Get("errors"))[0], "outside 0-6")

	seven := ValidateCron("0 0 * * 7")
	mcptest.AnyMatch(t, `ValidateCron("0 0 * * 7") warnings`, seven.Warnings, "7 was used")

	quartz := ValidateCron("0 0 ? * MON")
	mcptest.True(t, `ValidateCron("0 0 ? * MON") valid`, quartz.Valid)
	mcptest.AnyMatch(t, `ValidateCron("0 0 ? * MON") warnings`, quartz.Warnings, "Quartz")
}

func TestNextRunsHonoursTimeZonesDSTAndTheHorizon(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	r := c.CallJSON("next_runs", args(
		jsval.P("expression", jsval.S("30 9 * * 1-5")),
		jsval.P("timezone", jsval.S("Europe/Berlin")),
		jsval.P("from", jsval.S("2026-03-27T12:00:00Z")),
		jsval.P("count", jsval.I(3)),
	))
	runs := r.Get("runs")
	mcptest.EqualSlice(t, `next_runs "30 9 * * 1-5" local times`, mcptest.FieldOf(runs, "local"),
		[]string{"2026-03-30T09:30:00+02:00", "2026-03-31T09:30:00+02:00", "2026-04-01T09:30:00+02:00"})
	mcptest.EqualSlice(t, `next_runs "30 9 * * 1-5" utc times`, mcptest.FieldOf(runs, "utc"),
		[]string{"2026-03-30T07:30:00.000Z", "2026-03-31T07:30:00.000Z", "2026-04-01T07:30:00.000Z"})
	mcptest.EqualSlice(t, `next_runs "30 9 * * 1-5" weekdays`, mcptest.FieldOf(runs, "weekday"),
		[]string{"Monday", "Tuesday", "Wednesday"})

	// 02:30 does not exist on 2026-03-29 in Berlin, so that day is skipped.
	mcptest.EqualSlice(t, `NextRuns("30 2 * * *") across the spring gap`,
		isoRuns(t, "30 2 * * *", "2026-03-28T12:00:00Z", "Europe/Berlin", 2),
		[]string{"2026-03-30T00:30:00.000Z", "2026-03-31T00:30:00.000Z"})

	// 02:30 happens twice on 2026-10-25 in Berlin.
	mcptest.EqualSlice(t, `NextRuns("30 2 * * *") across the autumn repeat`,
		isoRuns(t, "30 2 * * *", "2026-10-24T12:00:00Z", "Europe/Berlin", 2),
		[]string{"2026-10-25T00:30:00.000Z", "2026-10-25T01:30:00.000Z"})

	// Hourly across the US fall-back transition keeps one run per real hour.
	mcptest.EqualSlice(t, `NextRuns("0 * * * *") across the US fall back`,
		isoRuns(t, "0 * * * *", "2026-11-01T04:30:00Z", "America/New_York", 4),
		[]string{"2026-11-01T05:00:00.000Z", "2026-11-01T06:00:00.000Z", "2026-11-01T07:00:00.000Z", "2026-11-01T08:00:00.000Z"})

	utc := c.CallJSON("next_runs", args(
		jsval.P("expression", jsval.S("0 0 29 2 *")),
		jsval.P("from", jsval.S("2026-01-01T00:00:00Z")),
		jsval.P("count", jsval.I(2)),
	))
	mcptest.EqualSlice(t, `next_runs "0 0 29 2 *" utc times`, mcptest.FieldOf(utc.Get("runs"), "utc"),
		[]string{"2028-02-29T00:00:00.000Z", "2032-02-29T00:00:00.000Z"})

	never := c.CallJSON("next_runs", args(
		jsval.P("expression", jsval.S("0 0 31 2 *")),
		jsval.P("from", jsval.S("2026-01-01T00:00:00Z")),
	))
	mcptest.Equal(t, `next_runs "0 0 31 2 *" found`, int(never.Get("found").Num()), 0)
	mcptest.Match(t, `next_runs "0 0 31 2 *" note`, never.Get("note").Str(), "No run within ten years")

	kolkata := c.CallJSON("next_runs", args(
		jsval.P("expression", jsval.S("0 0 * * *")),
		jsval.P("timezone", jsval.S("Asia/Kolkata")),
		jsval.P("from", jsval.S("2026-06-01T00:00:00Z")),
		jsval.P("count", jsval.I(1)),
	))
	first := kolkata.Get("runs").Items()[0]
	mcptest.Equal(t, `next_runs Asia/Kolkata runs[0].local`, first.Get("local").Str(), "2026-06-02T00:00:00+05:30")
	mcptest.Equal(t, `next_runs Asia/Kolkata runs[0].utc`, first.Get("utc").Str(), "2026-06-01T18:30:00.000Z")

	loc, err := loadZone("Asia/Kolkata")
	if err != nil {
		t.Fatalf("loadZone(\"Asia/Kolkata\") returned error %v, want the zone", err)
	}
	want, _ := ParseDate("2026-06-01T18:30:00Z")
	mcptest.Equal(t, "WallToUTC(2026-06-02T00:00 Asia/Kolkata)", WallToUTC(utcMs(2026, 6, 2, 0, 0), loc), want)

	badTz := c.Call("next_runs", args(
		jsval.P("expression", jsval.S("* * * * *")),
		jsval.P("timezone", jsval.S("Mars/Olympus")),
	))
	mcptest.True(t, `next_runs timezone "Mars/Olympus" isError`, badTz.IsError)
	badFrom := c.Call("next_runs", args(
		jsval.P("expression", jsval.S("* * * * *")),
		jsval.P("from", jsval.S("yesterday")),
	))
	mcptest.True(t, `next_runs from "yesterday" isError`, badFrom.IsError)

	defaults := c.CallJSON("next_runs", args(jsval.P("expression", jsval.S("* * * * *"))))
	mcptest.Equal(t, `next_runs "* * * * *" default run count`, len(defaults.Get("runs").Items()), 5)
	firstRun, ok := ParseDate(defaults.Get("runs").Items()[0].Get("utc").Str())
	mcptest.True(t, `next_runs "* * * * *" runs[0].utc parses`, ok)
	mcptest.True(t, `next_runs "* * * * *" runs[0] is in the future`, firstRun > time.Now().UnixMilli()-60000)
}

// isoRuns computes the next runs of an expression directly and renders them as ISO instants.
func isoRuns(t *testing.T, expression, from, tz string, count int) []string {
	t.Helper()
	parsed, err := ParseCron(expression)
	if err != nil {
		t.Fatalf("ParseCron(%q) returned error %v, want a parsed expression", expression, err)
	}
	loc, err := loadZone(tz)
	if err != nil {
		t.Fatalf("loadZone(%q) returned error %v, want the zone", tz, err)
	}
	fromMs, ok := ParseDate(from)
	if !ok {
		t.Fatalf("ParseDate(%q) failed, want an instant", from)
	}
	out := []string{}
	for _, ms := range NextRuns(parsed, fromMs, loc, count) {
		out = append(out, ISOMillis(ms))
	}
	return out
}

func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	// An installed bin is a symlink to the executable; the server must still start that way.
	bin, err := filepath.Abs(mcptest.ServerBinary(t, "./cmd/mcp-cron-tools"))
	if err != nil {
		t.Fatalf("resolving the server binary path failed: %v", err)
	}
	link := filepath.Join(t.TempDir(), "server-bin")
	if err := os.Symlink(bin, link); err != nil {
		t.Fatalf("symlinking %s to %s failed: %v", bin, link, err)
	}
	c := mcptest.ConnectVia(t, link)
	mcptest.Equal(t, "initialize serverInfo.name through a symlink", c.ServerName(), ServerName)
	mcptest.True(t, "tools/list through a symlink returns tools", len(c.ListTools()) > 0)
}
