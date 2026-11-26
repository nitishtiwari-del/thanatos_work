// Package regexlab tests: ports of the upstream node:test cases, driven
// in-process or through MCP_SERVER_BIN.
package regexlab_test

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
	"github.com/basitalisandhu/dev-mcp-servers/packages/regex-lab"
)

type session struct {
	conn *mcptest.Conn
	info map[string]any
}

func connected(t *testing.T) (*session, func()) {
	t.Helper()
	c := mcptest.New(t, regexlab.NewServer())
	return &session{conn: c, info: c.Initialize()}, func() { c.Close() }
}

func parseResult(t *testing.T, r mcptest.CallResult) map[string]any {
	t.Helper()
	out := map[string]any{}
	if err := json.Unmarshal([]byte(r.Text), &out); err != nil {
		t.Fatalf("parsing tool result %q: %v", r.Text, err)
	}
	return out
}

// TestListsTheThreeTools ports "lists the three tools".
func TestListsTheThreeTools(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	tools := s.conn.ListTools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	want := []string{"check_redos", "explain_regex", "test_regex"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("client.listTools: got %v, want %v", names, want)
	}
	if name, _ := s.info["name"].(string); name != regexlab.ServerName {
		t.Fatalf("initialize serverInfo.name: got %q, want %q", name, regexlab.ServerName)
	}
}

// TestTestRegexReportsMatchesGroupsReplacementsAndInvalidPatterns ports
// "test_regex reports matches, groups, replacements and invalid patterns".
func TestTestRegexReportsMatchesGroupsReplacementsAndInvalidPatterns(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	r := parseResult(t, s.conn.CallTool("test_regex", map[string]any{
		"pattern":     "(?<year>\\d{4})-(\\d{2})",
		"flags":       "i",
		"samples":     []any{"2024-05 and 1999-12", "none"},
		"replacement": "$<year>/$2",
	}))
	if r["timed_out"] != false {
		t.Fatalf("test_regex timed_out: got %v, want false", r["timed_out"])
	}
	results := r["results"].([]any)
	if len(results) != 2 {
		t.Fatalf("test_regex results: got %d, want 2", len(results))
	}
	first := results[0].(map[string]any)
	if first["match_count"] != float64(2) {
		t.Fatalf("test_regex first sample match_count: got %v, want 2", first["match_count"])
	}
	matches := first["matches"].([]any)
	match := matches[0].(map[string]any)
	if match["text"] != "2024-05" {
		t.Fatalf("test_regex first match text: got %v, want 2024-05", match["text"])
	}
	groups := match["groups"].([]any)
	wantGroups := []string{"1|2024|0", "2|05|5", "year|2024|0"}
	for i, want := range wantGroups {
		group := groups[i].(map[string]any)
		got := groupIndex(group) + "|" + group["value"].(string) + "|" + fmtNumber(group["start"])
		if got != want {
			t.Fatalf("test_regex match 0 group %d: got %v, want %v", i, got, want)
		}
	}
	if first["replaced"] != "2024/05 and 1999-12" {
		t.Fatalf("test_regex first sample replaced: got %v, want 2024/05 and 1999-12", first["replaced"])
	}
	second := results[1].(map[string]any)
	if second["matched"] != false {
		t.Fatalf("test_regex second sample matched: got %v, want false", second["matched"])
	}
	empty := parseResult(t, s.conn.CallTool("test_regex", map[string]any{
		"pattern": "x*", "samples": []any{"ab"},
	}))
	emptyResults := empty["results"].([]any)
	if emptyResults[0].(map[string]any)["match_count"] != float64(3) {
		t.Fatalf("test_regex x* on ab match_count: got %v, want 3", emptyResults[0].(map[string]any)["match_count"])
	}
	bad := s.conn.CallTool("test_regex", map[string]any{"pattern": "(", "samples": []any{"a"}})
	if !bad.IsError {
		t.Fatalf("test_regex invalid pattern: got %v, want isError", bad.Text)
	}
	if !strings.Contains(bad.Text, "Invalid pattern") {
		t.Fatalf("test_regex invalid pattern message: got %q, want it to mention Invalid pattern", bad.Text)
	}
	badFlags := s.conn.CallTool("test_regex", map[string]any{"pattern": "a", "flags": "x", "samples": []any{"a"}})
	if !badFlags.IsError {
		t.Fatalf("test_regex bad flags: got %v, want isError", badFlags.Text)
	}
}

func groupIndex(group map[string]any) string {
	switch index := group["index"].(type) {
	case string:
		return index
	case float64:
		return fmtNumber(index)
	}
	return ""
}

// fmtNumber renders a whole JSON number without a trailing .0.
func fmtNumber(v any) string {
	n, _ := v.(float64)
	if n == float64(int64(n)) {
		return strconv.FormatInt(int64(n), 10)
	}
	return strconv.FormatFloat(n, 'g', -1, 64)
}

// TestTestRegexTerminatesACatastrophicPatternAtTheTimeoutAndKeepsFinishedSamples
// ports "test_regex terminates a catastrophic pattern at the timeout and keeps
// finished samples".
func TestTestRegexTerminatesACatastrophicPatternAtTheTimeoutAndKeepsFinishedSamples(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	r := parseResult(t, s.conn.CallTool("test_regex", map[string]any{
		"pattern":    "^(a+)+$",
		"samples":    []any{"aaa", strings.Repeat("a", 40) + "!"},
		"timeout_ms": float64(300),
	}))
	if r["timed_out"] != true {
		t.Fatalf("test_regex catastrophic timed_out: got %v, want true", r["timed_out"])
	}
	if r["samples_completed"] != float64(1) {
		t.Fatalf("test_regex catastrophic samples_completed: got %v, want 1", r["samples_completed"])
	}
	results := r["results"].([]any)
	if len(results) != 1 {
		t.Fatalf("test_regex catastrophic results: got %d, want 1", len(results))
	}
	if results[0].(map[string]any)["matched"] != true {
		t.Fatalf("test_regex catastrophic first sample matched: got %v, want true", results[0].(map[string]any)["matched"])
	}
	note, _ := r["note"].(string)
	if !strings.Contains(note, "terminated") {
		t.Fatalf("test_regex catastrophic note: got %q, want it to mention terminated", note)
	}
}

// TestExplainRegexDescribesConstructsAndRejectsSyntaxErrors ports
// "explain_regex describes constructs and rejects syntax errors".
func TestExplainRegexDescribesConstructsAndRejectsSyntaxErrors(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	r := parseResult(t, s.conn.CallTool("explain_regex", map[string]any{
		"pattern": "^(?<user>[\\w.]+)@(?:example|test)\\.com$|\\bfoo\\b", "flags": "i",
	}))
	if r["capturing_groups"] != float64(1) {
		t.Fatalf("explain_regex capturing_groups: got %v, want 1", r["capturing_groups"])
	}
	text := strings.Join(lines(r["explanation"]), "\n")
	for _, want := range []string{
		`named capturing group "user"`, "non-capturing group", "one or more times",
		"2 alternatives", "word boundary",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("explain_regex explanation: missing %q in %q", want, text)
		}
	}
	flagMeanings := r["flag_meanings"].([]any)
	if len(flagMeanings) != 1 || flagMeanings[0] != "i: case-insensitive" {
		t.Fatalf("explain_regex flag_meanings: got %v, want [i: case-insensitive]", flagMeanings)
	}
	bad := s.conn.CallTool("explain_regex", map[string]any{"pattern": "a{3,1}"})
	if !bad.IsError {
		t.Fatalf("explain_regex syntax error: got %v, want isError", bad.Text)
	}
}

func lines(value any) []string {
	raw, _ := value.([]any)
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		out = append(out, item.(string))
	}
	return out
}

// TestCheckRedosFlagsNestedQuantifiersOverlappingAlternationAndAdjacentOverlapsAndProbesThem
// ports "check_redos flags nested quantifiers, overlapping alternation and
// adjacent overlaps, and probes them".
func TestCheckRedosFlagsNestedQuantifiersOverlappingAlternationAndAdjacentOverlapsAndProbesThem(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	nested := parseResult(t, s.conn.CallTool("check_redos", map[string]any{
		"pattern": "^(a+)+$", "timeout_ms": float64(400),
	}))
	findings := nested["findings"].([]any)
	if len(findings) == 0 {
		t.Fatalf("check_redos nested findings: got none, want a nested-quantifier finding")
	}
	finding := findings[0].(map[string]any)
	if finding["kind"] != "nested-quantifier" {
		t.Fatalf("check_redos nested kind: got %v, want nested-quantifier", finding["kind"])
	}
	if finding["severity"] != "high" {
		t.Fatalf("check_redos nested severity: got %v, want high", finding["severity"])
	}
	if finding["probe_char"] != "a" {
		t.Fatalf("check_redos nested probe_char: got %v, want a", finding["probe_char"])
	}
	if nested["verdict"] != "confirmed vulnerable" {
		t.Fatalf("check_redos nested verdict: got %v, want confirmed vulnerable", nested["verdict"])
	}
	probe := nested["probes"].([]any)[0].(map[string]any)
	timedOut, _ := probe["timed_out"].(bool)
	if !timedOut {
		sawGrowth := false
		for _, g := range probe["growth_factors"].([]any) {
			if g.(float64) >= 1.8 {
				sawGrowth = true
			}
		}
		if !sawGrowth {
			t.Fatalf("check_redos nested probe: neither timed out nor grew (factors %v)", probe["growth_factors"])
		}
	}

	alt := parseResult(t, s.conn.CallTool("check_redos", map[string]any{
		"pattern": "^(a|ab)*c$", "probe": false,
	}))
	if !hasKind(alt, "overlapping-alternation") {
		t.Fatalf("check_redos overlapping alternation: got %v, want an overlapping-alternation finding", alt["findings"])
	}

	adjacent := parseResult(t, s.conn.CallTool("check_redos", map[string]any{
		"pattern": "\\d+\\d+x", "probe": false,
	}))
	adjacentFindings := adjacent["findings"].([]any)
	if len(adjacentFindings) == 0 {
		t.Fatalf("check_redos adjacent findings: got none, want an adjacent-overlap finding")
	}
	if adjacentFindings[0].(map[string]any)["kind"] != "adjacent-overlap" {
		t.Fatalf("check_redos adjacent kind: got %v, want adjacent-overlap", adjacentFindings[0].(map[string]any)["kind"])
	}
	if adjacentFindings[0].(map[string]any)["severity"] != "medium" {
		t.Fatalf("check_redos adjacent severity: got %v, want medium", adjacentFindings[0].(map[string]any)["severity"])
	}
	if adjacent["verdict"] != "review" {
		t.Fatalf("check_redos adjacent verdict: got %v, want review", adjacent["verdict"])
	}

	safe := parseResult(t, s.conn.CallTool("check_redos", map[string]any{
		"pattern": "^[a-z0-9._%+-]+@[a-z0-9.-]+\\.[a-z]{2,}$", "flags": "i", "timeout_ms": float64(1500),
	}))
	if len(safe["findings"].([]any)) != 0 {
		t.Fatalf("check_redos safe findings: got %v, want none", safe["findings"])
	}
	if safe["verdict"] != "no known backtracking hazard found" {
		t.Fatalf("check_redos safe verdict: got %v, want no known backtracking hazard found", safe["verdict"])
	}
	safeProbes := safe["probes"].([]any)
	if len(safeProbes) != 1 {
		t.Fatalf("check_redos safe probes: got %d, want 1", len(safeProbes))
	}
	if safeProbes[0].(map[string]any)["timed_out"] != false {
		t.Fatalf("check_redos safe probe timed_out: got %v, want false", safeProbes[0].(map[string]any)["timed_out"])
	}
	bad := s.conn.CallTool("check_redos", map[string]any{"pattern": "["})
	if !bad.IsError {
		t.Fatalf("check_redos invalid pattern: got %v, want isError", bad.Text)
	}
}

func hasKind(result map[string]any, kind string) bool {
	for _, f := range result["findings"].([]any) {
		if f.(map[string]any)["kind"] == kind {
			return true
		}
	}
	return false
}

// TestParserAndHeuristicsOnTheirOwn ports "parser and heuristics on their own".
func TestParserAndHeuristicsOnTheirOwn(t *testing.T) {
	if _, groups, err := regexlab.Parse("(a)(?<b>b)(?:c)"); err != nil {
		t.Fatalf("Parse((a)(?<b>b)(?:c)): %v", err)
	} else if groups != 2 {
		t.Fatalf("Parse((a)(?<b>b)(?:c)).groups: got %d, want 2", groups)
	}
	if _, _, err := regexlab.Parse("a)"); err == nil || !strings.Contains(err.Error(), "unmatched") {
		t.Fatalf("Parse(a)): got %v, want an unmatched error", err)
	}
	if _, _, err := regexlab.Parse("*a"); err == nil || !strings.Contains(err.Error(), "nothing to repeat") {
		t.Fatalf("Parse(*a): got %v, want a nothing-to-repeat error", err)
	}
	ast, _, err := regexlab.Parse("[^a-z\\d]")
	if err != nil {
		t.Fatalf("Parse([^a-z\\d]): %v", err)
	}
	text := strings.Join(regexlab.Explain(ast), "\n")
	if !strings.Contains(text, "any character NOT in the set") {
		t.Fatalf("Explain([^a-z\\d]): got %q, want it to mention any character NOT in the set", text)
	}
	nested, err := regexlab.Analyse("(a+b)+", "")
	if err != nil {
		t.Fatalf("Analyse((a+b)+): %v", err)
	}
	for _, f := range nested {
		if f.Kind == "nested-quantifier" && f.Severity != "medium" {
			t.Fatalf("Analyse((a+b)+) nested-quantifier severity: got %s, want medium", f.Severity)
		}
	}
	high, err := regexlab.Analyse("(\\d+\\s?)*$", "")
	if err != nil {
		t.Fatalf("Analyse((\\d+\\s?)*$): %v", err)
	}
	if len(high) == 0 || high[0].Severity != "high" {
		t.Fatalf("Analyse((\\d+\\s?)*$)[0].severity: got %v, want high", high)
	}
	safe, err := regexlab.Analyse("^\\s*(\\w+)\\s*=\\s*(.*)$", "")
	if err != nil {
		t.Fatalf("Analyse(^\\s*(\\w+)\\s*=\\s*(.*)$): %v", err)
	}
	if len(safe) != 0 {
		t.Fatalf("Analyse(^\\s*(\\w+)\\s*=\\s*(.*)$): got %v, want no findings", safe)
	}
	run := regexlab.RunRegex("a", "", []string{"a"}, 500, "", false, 0)
	if run.Error != "" {
		t.Fatalf("RunRegex(a): %s", run.Error)
	}
	if len(run.Results) != 1 || !run.Results[0].Matched {
		t.Fatalf("RunRegex(a) results: got %+v, want one matched sample", run.Results)
	}
}

// TestStartsOnStdioWhenRunThroughASymlinkedBin ports
// "starts on stdio when run through a symlinked bin".
func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	bin := mcptest.ServerBin()
	if bin == "" {
		bin = mcptest.BuildServerBinary(t, "regex-lab")
	}
	info := mcptest.SymlinkRun(t, bin)
	if name, _ := info["name"].(string); name != regexlab.ServerName {
		t.Fatalf("initialize through symlinked bin: serverInfo.name = %q, want %q", name, regexlab.ServerName)
	}
}

// TestRunRegexMatchesEverySampleUpToTheDeadline is a Go-side guard that the
// runner reports the samples the worker finished before the deadline.
func TestRunRegexMatchesEverySampleUpToTheDeadline(t *testing.T) {
	start := time.Now()
	out := regexlab.RunRegex("(\\w+)", "", []string{"a b", "c"}, 2000, "<$1>", true, 0)
	if out.TimedOut {
		t.Fatalf("RunRegex timed out on a trivial pattern after %v", time.Since(start))
	}
	if len(out.Results) != 2 {
		t.Fatalf("RunRegex results: got %d, want 2", len(out.Results))
	}
	replaced, ok := jsval.StringOf(out.Results[0].Replaced)
	if !ok || replaced != "<a> b" {
		t.Fatalf("RunRegex replaced: got %v, want <a> b (the first match only, no g flag)", out.Results[0].Replaced)
	}
}
