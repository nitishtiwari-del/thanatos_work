package crontools_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
	"github.com/basitalisandhu/dev-mcp-servers/packages/cron-tools"
)

// session is one connected server plus the identity initialize reported.
type session struct {
	conn *mcptest.Conn
	info map[string]any
}

// connected starts a server the way the upstream test does, over stdio.
func connected(t *testing.T) (*session, func()) {
	t.Helper()
	c := mcptest.New(t, crontools.NewServer())
	info := c.Initialize()
	return &session{conn: c, info: info}, func() { c.Close() }
}

func floats(t *testing.T, v any) []float64 {
	t.Helper()
	raw, ok := v.([]any)
	if !ok {
		t.Fatalf("expected a JSON array, got %T (%v)", v, v)
	}
	out := make([]float64, 0, len(raw))
	for _, item := range raw {
		f, ok := item.(float64)
		if !ok {
			t.Fatalf("expected a number in array, got %T (%v)", item, item)
		}
		out = append(out, f)
	}
	return out
}

func wantInts(t *testing.T, call, expr string, got []float64, want []int) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s(%q): got %v, want %v", call, expr, got, want)
	}
	for i := range want {
		if got[i] != float64(want[i]) {
			t.Fatalf("%s(%q): got %v, want %v", call, expr, got, want)
		}
	}
}

func stringsOf(t *testing.T, v any) []string {
	t.Helper()
	raw, ok := v.([]any)
	if !ok {
		t.Fatalf("expected a JSON array of strings, got %T (%v)", v, v)
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		s, ok := item.(string)
		if !ok {
			t.Fatalf("expected a string in array, got %T (%v)", item, item)
		}
		out = append(out, s)
	}
	return out
}

// TestListsTheFourTools ports "lists the four tools".
func TestListsTheFourTools(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	tools := s.conn.ListTools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	want := []string{"explain_cron", "next_runs", "parse_cron", "validate_cron"}
	if len(names) != len(want) {
		t.Fatalf("client.listTools: got %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("client.listTools: got %v, want %v", names, want)
		}
	}
	if name, _ := s.info["name"].(string); name != crontools.ServerName {
		t.Fatalf("initialize serverInfo.name: got %q, want %q", name, crontools.ServerName)
	}
}

// TestParseCronExpandsListsRangesStepsNamesAndMacros ports
// "parse_cron expands lists, ranges, steps, names and macros".
func TestParseCronExpandsListsRangesStepsNamesAndMacros(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()

	r := s.conn.CallTool("parse_cron", map[string]any{"expression": "*/15 9-17 1,15 jan-mar mon-fri"})
	if r.IsError {
		t.Fatalf("parse_cron: unexpected error %q", r.Text)
	}
	fields, ok := r.JSON["fields"].(map[string]any)
	if !ok {
		t.Fatalf("parse_cron: result has no fields object: %v", r.JSON)
	}
	field := func(name string) map[string]any {
		t.Helper()
		f, ok := fields[name].(map[string]any)
		if !ok {
			t.Fatalf("parse_cron: no %s field in %v", name, fields)
		}
		return f
	}
	wantInts(t, "parse_cron.fields.minute.values", "*/15 9-17 1,15 jan-mar mon-fri",
		floats(t, field("minute")["values"]), []int{0, 15, 30, 45})
	wantInts(t, "parse_cron.fields.hour.values", "*/15 9-17 1,15 jan-mar mon-fri",
		floats(t, field("hour")["values"]), []int{9, 10, 11, 12, 13, 14, 15, 16, 17})
	wantInts(t, "parse_cron.fields.day_of_month.values", "*/15 9-17 1,15 jan-mar mon-fri",
		floats(t, field("day_of_month")["values"]), []int{1, 15})
	wantInts(t, "parse_cron.fields.month.values", "*/15 9-17 1,15 jan-mar mon-fri",
		floats(t, field("month")["values"]), []int{1, 2, 3})
	wantInts(t, "parse_cron.fields.day_of_week.values", "*/15 9-17 1,15 jan-mar mon-fri",
		floats(t, field("day_of_week")["values"]), []int{1, 2, 3, 4, 5})
	if wildcard, _ := field("minute")["wildcard"].(bool); wildcard {
		t.Fatalf("parse_cron.fields.minute.wildcard: got true, want false")
	}

	macro := s.conn.CallTool("parse_cron", map[string]any{"expression": "@weekly"})
	if macro.IsError {
		t.Fatalf("parse_cron(@weekly): unexpected error %q", macro.Text)
	}
	if got, _ := macro.JSON["normalised"].(string); got != "0 0 * * 0" {
		t.Fatalf("parse_cron(@weekly).normalised: got %q, want %q", got, "0 0 * * 0")
	}
	if got, _ := macro.JSON["macro"].(string); got != "@weekly" {
		t.Fatalf("parse_cron(@weekly).macro: got %q, want %q", got, "@weekly")
	}

	// Library-level checks, through the tool the servers expose.
	sunday := s.conn.CallTool("parse_cron", map[string]any{"expression": "0 0 * * 7"})
	if sunday.IsError {
		t.Fatalf("parse_cron(0 0 * * 7): unexpected error %q", sunday.Text)
	}
	sundayFields, _ := sunday.JSON["fields"].(map[string]any)
	sundayDow, _ := sundayFields["day_of_week"].(map[string]any)
	wantInts(t, "parseCron(0 0 * * 7).fields.day_of_week.values", "0 0 * * 7",
		floats(t, sundayDow["values"]), []int{0})

	steps := s.conn.CallTool("parse_cron", map[string]any{"expression": "5/20 * * * *"})
	if steps.IsError {
		t.Fatalf("parse_cron(5/20 * * * *): unexpected error %q", steps.Text)
	}
	stepsFields, _ := steps.JSON["fields"].(map[string]any)
	stepsMinute, _ := stepsFields["minute"].(map[string]any)
	wantInts(t, "parseCron(5/20 * * * *).fields.minute.values", "5/20 * * * *",
		floats(t, stepsMinute["values"]), []int{5, 25, 45})

	for _, bad := range []string{
		"* * * *", "60 * * * *", "* 24 * * *", "* * 0 * *", "* * * 13 *", "* * * * 8",
		"*/0 * * * *", "a * * * *", "0 0 L * *", "@reboot", "1-5-7 * * * *", "0 0 * * 1#2",
		"* * * * * *",
	} {
		r := s.conn.CallTool("parse_cron", map[string]any{"expression": bad})
		if !r.IsError {
			t.Fatalf("parse_cron(%q): got success, want isError", bad)
		}
	}
}

// TestExplainCronProducesReadableSentences ports
// "explain_cron produces readable sentences".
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
	s, closeConn := connected(t)
	defer closeConn()
	for _, tc := range cases {
		r := s.conn.CallTool("explain_cron", map[string]any{"expression": tc[0]})
		if r.IsError {
			t.Fatalf("explain_cron(%q): unexpected error %q", tc[0], r.Text)
		}
		if got, _ := r.JSON["explanation"].(string); got != tc[1] {
			t.Fatalf("explain_cron(%q).explanation: got %q, want %q", tc[0], got, tc[1])
		}
	}
	r := s.conn.CallTool("explain_cron", map[string]any{"expression": "0 0 1,15 * 1"})
	if r.IsError {
		t.Fatalf("explain_cron(0 0 1,15 * 1): unexpected error %q", r.Text)
	}
	if got, _ := r.JSON["explanation"].(string); got != "At 00:00 on day-of-months 1 and 15 or on Monday." {
		t.Fatalf("explain_cron(0 0 1,15 * 1).explanation: got %q", got)
	}
	warnings := stringsOf(t, r.JSON["warnings"])
	foundEITHER := false
	for _, w := range warnings {
		if strings.Contains(w, "EITHER") {
			foundEITHER = true
		}
	}
	if !foundEITHER {
		t.Fatalf("explain_cron(0 0 1,15 * 1).warnings: no warning mentions EITHER, got %v", warnings)
	}
	bad := s.conn.CallTool("explain_cron", map[string]any{"expression": "nope"})
	if !bad.IsError {
		t.Fatalf("explain_cron(nope): got success, want isError")
	}
}

// TestValidateCronReportsErrorsAndWarnings ports
// "validate_cron reports errors and warnings".
func TestValidateCronReportsErrorsAndWarnings(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()

	ok := s.conn.CallTool("validate_cron", map[string]any{"expression": "0 9 * * 1-5"})
	if ok.IsError {
		t.Fatalf("validate_cron(0 9 * * 1-5): unexpected error %q", ok.Text)
	}
	if valid, _ := ok.JSON["valid"].(bool); !valid {
		t.Fatalf("validate_cron(0 9 * * 1-5).valid: got false, want true")
	}
	if warnings := stringsOf(t, ok.JSON["warnings"]); len(warnings) != 0 {
		t.Fatalf("validate_cron(0 9 * * 1-5).warnings: got %v, want none", warnings)
	}

	never := s.conn.CallTool("validate_cron", map[string]any{"expression": "0 0 31 2,4 *"})
	if never.IsError {
		t.Fatalf("validate_cron(0 0 31 2,4 *): unexpected error %q", never.Text)
	}
	if valid, _ := never.JSON["valid"].(bool); !valid {
		t.Fatalf("validate_cron(0 0 31 2,4 *).valid: got false, want true")
	}
	if !hasWarningWith(never.JSON, "never runs") {
		t.Fatalf("validate_cron(0 0 31 2,4 *).warnings: no 'never runs' warning, got %v", never.JSON["warnings"])
	}

	short := s.conn.CallTool("validate_cron", map[string]any{"expression": "0 0 31 * *"})
	if short.IsError {
		t.Fatalf("validate_cron(0 0 31 * *): unexpected error %q", short.Text)
	}
	if !hasWarningWith(short.JSON, "shorter months") {
		t.Fatalf("validateCron(0 0 31 * *).warnings: no 'shorter months' warning, got %v", short.JSON["warnings"])
	}

	bad := s.conn.CallTool("validate_cron", map[string]any{"expression": "0 0 * * 1,2,9"})
	if bad.IsError {
		t.Fatalf("validate_cron(0 0 * * 1,2,9): unexpected error %q", bad.Text)
	}
	if valid, _ := bad.JSON["valid"].(bool); valid {
		t.Fatalf("validate_cron(0 0 * * 1,2,9).valid: got true, want false")
	}
	errors := stringsOf(t, bad.JSON["errors"])
	if len(errors) == 0 || !strings.Contains(errors[0], "outside 0-6") {
		t.Fatalf("validate_cron(0 0 * * 1,2,9).errors: first error %q does not match /outside 0-6/", errors)
	}

	seven := s.conn.CallTool("validate_cron", map[string]any{"expression": "0 0 * * 7"})
	if seven.IsError {
		t.Fatalf("validate_cron(0 0 * * 7): unexpected error %q", seven.Text)
	}
	if !hasWarningWith(seven.JSON, "7 was used") {
		t.Fatalf("validateCron(0 0 * * 7).warnings: no '7 was used' warning, got %v", seven.JSON["warnings"])
	}

	q := s.conn.CallTool("validate_cron", map[string]any{"expression": "0 0 ? * MON"})
	if q.IsError {
		t.Fatalf("validate_cron(0 0 ? * MON): unexpected error %q", q.Text)
	}
	if valid, _ := q.JSON["valid"].(bool); !valid {
		t.Fatalf("validateCron(0 0 ? * MON).valid: got false, want true")
	}
	if !hasWarningWith(q.JSON, "Quartz") {
		t.Fatalf("validateCron(0 0 ? * MON).warnings: no 'Quartz' warning, got %v", q.JSON["warnings"])
	}
}

func hasWarningWith(result map[string]any, needle string) bool {
	raw, ok := result["warnings"].([]any)
	if !ok {
		return false
	}
	for _, w := range raw {
		if s, ok := w.(string); ok && strings.Contains(s, needle) {
			return true
		}
	}
	return false
}

// TestNextRunsHonoursTimeZonesDstAndTheHorizon ports
// "next_runs honours time zones, DST and the horizon".
func TestNextRunsHonoursTimeZonesDstAndTheHorizon(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()

	r := s.conn.CallTool("next_runs", map[string]any{
		"expression": "30 9 * * 1-5", "timezone": "Europe/Berlin",
		"from": "2026-03-27T12:00:00Z", "count": 3,
	})
	if r.IsError {
		t.Fatalf("next_runs: unexpected error %q", r.Text)
	}
	checkRuns(t, r.JSON, []string{
		"2026-03-30T09:30:00+02:00", "2026-03-31T09:30:00+02:00", "2026-04-01T09:30:00+02:00",
	}, []string{
		"2026-03-30T07:30:00.000Z", "2026-03-31T07:30:00.000Z", "2026-04-01T07:30:00.000Z",
	}, []string{"Monday", "Tuesday", "Wednesday"})

	// 02:30 does not exist on 2026-03-29 in Berlin, so the run is skipped that day.
	gap := s.conn.CallTool("next_runs", map[string]any{
		"expression": "30 2 * * *", "timezone": "Europe/Berlin",
		"from": "2026-03-28T12:00:00Z", "count": 2,
	})
	if gap.IsError {
		t.Fatalf("next_runs(DST gap): unexpected error %q", gap.Text)
	}
	checkRuns(t, gap.JSON, nil,
		[]string{"2026-03-30T00:30:00.000Z", "2026-03-31T00:30:00.000Z"}, nil)

	// 02:30 happens twice on 2026-10-25 in Berlin.
	twice := s.conn.CallTool("next_runs", map[string]any{
		"expression": "30 2 * * *", "timezone": "Europe/Berlin",
		"from": "2026-10-24T12:00:00Z", "count": 2,
	})
	if twice.IsError {
		t.Fatalf("next_runs(DST repeat): unexpected error %q", twice.Text)
	}
	checkRuns(t, twice.JSON, nil,
		[]string{"2026-10-25T00:30:00.000Z", "2026-10-25T01:30:00.000Z"}, nil)

	// Hourly across the US fall-back transition keeps one run per real hour.
	hourly := s.conn.CallTool("next_runs", map[string]any{
		"expression": "0 * * * *", "timezone": "America/New_York",
		"from": "2026-11-01T04:30:00Z", "count": 4,
	})
	if hourly.IsError {
		t.Fatalf("next_runs(hourly fall-back): unexpected error %q", hourly.Text)
	}
	checkRuns(t, hourly.JSON, nil,
		[]string{"2026-11-01T05:00:00.000Z", "2026-11-01T06:00:00.000Z", "2026-11-01T07:00:00.000Z", "2026-11-01T08:00:00.000Z"}, nil)

	utc := s.conn.CallTool("next_runs", map[string]any{
		"expression": "0 0 29 2 *", "from": "2026-01-01T00:00:00Z", "count": 2,
	})
	if utc.IsError {
		t.Fatalf("next_runs(leap years): unexpected error %q", utc.Text)
	}
	checkRuns(t, utc.JSON, nil,
		[]string{"2028-02-29T00:00:00.000Z", "2032-02-29T00:00:00.000Z"}, nil)

	never := s.conn.CallTool("next_runs", map[string]any{
		"expression": "0 0 31 2 *", "from": "2026-01-01T00:00:00Z",
	})
	if never.IsError {
		t.Fatalf("next_runs(never): unexpected error %q", never.Text)
	}
	if found, _ := never.JSON["found"].(float64); found != 0 {
		t.Fatalf("next_runs(never).found: got %v, want 0", found)
	}
	if note, _ := never.JSON["note"].(string); !strings.Contains(note, "No run within ten years") {
		t.Fatalf("next_runs(never).note: got %q, want match on /No run within ten years/", note)
	}

	kolkata := s.conn.CallTool("next_runs", map[string]any{
		"expression": "0 0 * * *", "timezone": "Asia/Kolkata",
		"from": "2026-06-01T00:00:00Z", "count": 1,
	})
	if kolkata.IsError {
		t.Fatalf("next_runs(Asia/Kolkata): unexpected error %q", kolkata.Text)
	}
	kolkataRuns, _ := kolkata.JSON["runs"].([]any)
	if len(kolkataRuns) == 0 {
		t.Fatalf("next_runs(Asia/Kolkata): no runs in result %v", kolkata.JSON)
	}
	firstRun, _ := kolkataRuns[0].(map[string]any)
	if got, _ := firstRun["local"].(string); got != "2026-06-02T00:00:00+05:30" {
		t.Fatalf("next_runs(Asia/Kolkata).runs[0].local: got %q, want %q", got, "2026-06-02T00:00:00+05:30")
	}
	if got, _ := firstRun["utc"].(string); got != "2026-06-01T18:30:00.000Z" {
		t.Fatalf("next_runs(Asia/Kolkata).runs[0].utc: got %q, want %q", got, "2026-06-01T18:30:00.000Z")
	}

	// wallToUtc(Date.UTC(2026, 5, 2, 0, 0), "Asia/Kolkata") is the instant of
	// that midnight, which the runs below reach from either side.
	before := s.conn.CallTool("next_runs", map[string]any{
		"expression": "0 0 * * *", "timezone": "Asia/Kolkata",
		"from": "2026-06-01T18:29:59Z", "count": 1,
	})
	if before.IsError {
		t.Fatalf("next_runs(wallToUtc): unexpected error %q", before.Text)
	}
	beforeRuns, _ := before.JSON["runs"].([]any)
	if len(beforeRuns) == 0 {
		t.Fatalf("next_runs(wallToUtc): no runs in result %v", before.JSON)
	}
	wallRun, _ := beforeRuns[0].(map[string]any)
	if got, _ := wallRun["utc"].(string); got != "2026-06-01T18:30:00.000Z" {
		t.Fatalf("wallToUtc(2026-06-02, Asia/Kolkata): got %q, want 2026-06-01T18:30:00.000Z", got)
	}

	badTz := s.conn.CallTool("next_runs", map[string]any{"expression": "* * * * *", "timezone": "Mars/Olympus"})
	if !badTz.IsError {
		t.Fatalf("next_runs(Mars/Olympus): got success, want isError")
	}
	badFrom := s.conn.CallTool("next_runs", map[string]any{"expression": "* * * * *", "from": "yesterday"})
	if !badFrom.IsError {
		t.Fatalf("next_runs(from yesterday): got success, want isError")
	}
	defaults := s.conn.CallTool("next_runs", map[string]any{"expression": "* * * * *"})
	if defaults.IsError {
		t.Fatalf("next_runs(defaults): unexpected error %q", defaults.Text)
	}
	defaultRuns, _ := defaults.JSON["runs"].([]any)
	if len(defaultRuns) != 5 {
		t.Fatalf("next_runs(defaults).runs: got %d runs, want 5", len(defaultRuns))
	}
}

func checkRuns(t *testing.T, result map[string]any, wantLocal, wantUTC, wantWeekday []string) {
	t.Helper()
	runs, ok := result["runs"].([]any)
	if !ok {
		t.Fatalf("next_runs: result has no runs array: %v", result)
	}
	get := func(i int, key string) string {
		t.Helper()
		run, ok := runs[i].(map[string]any)
		if !ok {
			t.Fatalf("next_runs.runs[%d] is not an object: %v", i, runs[i])
		}
		v, _ := run[key].(string)
		return v
	}
	if wantLocal != nil && len(runs) != len(wantLocal) {
		t.Fatalf("next_runs.runs: got %d runs, want %d", len(runs), len(wantLocal))
	}
	if wantUTC != nil && len(runs) != len(wantUTC) {
		t.Fatalf("next_runs.runs: got %d runs, want %d", len(runs), len(wantUTC))
	}
	for i := range runs {
		if wantLocal != nil {
			if got := get(i, "local"); got != wantLocal[i] {
				t.Fatalf("next_runs.runs[%d].local: got %q, want %q", i, got, wantLocal[i])
			}
		}
		if wantUTC != nil {
			if got := get(i, "utc"); got != wantUTC[i] {
				t.Fatalf("next_runs.runs[%d].utc: got %q, want %q", i, got, wantUTC[i])
			}
		}
		if wantWeekday != nil {
			if got := get(i, "weekday"); got != wantWeekday[i] {
				t.Fatalf("next_runs.runs[%d].weekday: got %q, want %q", i, got, wantWeekday[i])
			}
		}
	}
}

// TestStartsOnStdioWhenRunThroughASymlinkedBin ports
// "starts on stdio when run through a symlinked bin".
func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	bin := mcptest.ServerBin()
	if bin == "" {
		bin = mcptest.BuildServerBinary(t, "cron-tools")
	}
	info := mcptest.SymlinkRun(t, bin)
	if name, _ := info["name"].(string); name != crontools.ServerName {
		t.Fatalf("initialize through symlinked bin: serverInfo.name = %q, want %q", name, crontools.ServerName)
	}
	// The upstream test also lists tools over the same connection.
	c := mcptest.New(t, crontools.NewServer())
	c.Initialize()
	defer c.Close()
	tools := c.ListTools()
	if len(tools) == 0 {
		t.Fatalf("client.listTools through symlinked bin: got no tools, want at least one")
	}
}
