package regexlab

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

func args(pairs ...jsval.Pair) jsval.Value { return jsval.O(pairs...) }

func TestListsTheThreeTools(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	names := c.ToolNames()
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	mcptest.EqualSlice(t, "tools/list names sorted", sorted, []string{"check_redos", "explain_regex", "test_regex"})
	mcptest.Equal(t, "initialize serverInfo.name", c.ServerName(), ServerName)
}

func TestTestRegexReportsMatchesGroupsReplacementsAndInvalidPatterns(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	r := c.CallJSON("test_regex", args(
		jsval.P("pattern", jsval.S(`(?<year>\d{4})-(\d{2})`)),
		jsval.P("flags", jsval.S("i")),
		jsval.P("samples", jsval.Strings([]string{"2024-05 and 1999-12", "none"})),
		jsval.P("replacement", jsval.S("$<year>/$2")),
	))
	mcptest.Equal(t, "test_regex timed_out", r.Get("timed_out").Bool(), false)
	first := r.Get("results").Items()[0]
	mcptest.Equal(t, "test_regex results[0].match_count", int(first.Get("match_count").Num()), 2)
	mcptest.Equal(t, "test_regex results[0].matches[0].text", first.Get("matches").Items()[0].Get("text").Str(), "2024-05")
	groups := first.Get("matches").Items()[0].Get("groups")
	mcptest.Equal(t, "test_regex results[0].matches[0].groups", groups.Stringify(0),
		`[{"index":1,"value":"2024","start":0,"end":4},{"index":2,"value":"05","start":5,"end":7},{"index":"year","value":"2024","start":0,"end":4}]`)
	mcptest.Equal(t, "test_regex results[0].replaced", first.Get("replaced").Str(), "2024/05 and 1999-12")
	mcptest.Equal(t, "test_regex results[1].matched", r.Get("results").Items()[1].Get("matched").Bool(), false)

	empty := c.CallJSON("test_regex", args(
		jsval.P("pattern", jsval.S("x*")),
		jsval.P("samples", jsval.Strings([]string{"ab"})),
	))
	mcptest.Equal(t, `test_regex "x*" match_count`, int(empty.Get("results").Items()[0].Get("match_count").Num()), 3)

	bad := c.Call("test_regex", args(
		jsval.P("pattern", jsval.S("(")),
		jsval.P("samples", jsval.Strings([]string{"a"})),
	))
	mcptest.True(t, `test_regex "(" isError`, bad.IsError)
	mcptest.Match(t, `test_regex "(" message`, bad.Text, "Invalid pattern")

	badFlags := c.Call("test_regex", args(
		jsval.P("pattern", jsval.S("a")),
		jsval.P("flags", jsval.S("x")),
		jsval.P("samples", jsval.Strings([]string{"a"})),
	))
	mcptest.True(t, `test_regex flags "x" isError`, badFlags.IsError)
}

func TestTestRegexTerminatesACatastrophicPatternAtTheTimeoutAndKeepsFinishedSamples(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	r := c.CallJSON("test_regex", args(
		jsval.P("pattern", jsval.S("^(a+)+$")),
		jsval.P("samples", jsval.Strings([]string{"aaa", strings.Repeat("a", 40) + "!"})),
		jsval.P("timeout_ms", jsval.I(300)),
	))
	mcptest.Equal(t, "test_regex timed_out for a catastrophic pattern", r.Get("timed_out").Bool(), true)
	mcptest.Equal(t, "test_regex samples_completed", int(r.Get("samples_completed").Num()), 1)
	mcptest.Equal(t, "test_regex results[0].matched", r.Get("results").Items()[0].Get("matched").Bool(), true)
	mcptest.Match(t, "test_regex note", r.Get("note").Str(), "terminated")
}

func TestExplainRegexDescribesConstructsAndRejectsSyntaxErrors(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	r := c.CallJSON("explain_regex", args(
		jsval.P("pattern", jsval.S(`^(?<user>[\w.]+)@(?:example|test)\.com$|\bfoo\b`)),
		jsval.P("flags", jsval.S("i")),
	))
	mcptest.Equal(t, "explain_regex capturing_groups", int(r.Get("capturing_groups").Num()), 1)
	text := strings.Join(mcptest.StringsOf(r.Get("explanation")), "\n")
	for _, pattern := range []string{`named capturing group "user"`, "non-capturing group", "one or more times", "2 alternatives", "word boundary"} {
		mcptest.Contains(t, "explain_regex explanation", text, pattern)
	}
	mcptest.EqualSlice(t, "explain_regex flag_meanings", mcptest.StringsOf(r.Get("flag_meanings")), []string{"i: case-insensitive"})

	bad := c.Call("explain_regex", args(jsval.P("pattern", jsval.S("a{3,1}"))))
	mcptest.True(t, `explain_regex "a{3,1}" isError`, bad.IsError)
}

func TestCheckRedosFlagsNestedQuantifiersOverlappingAlternationAndAdjacentOverlapsAndProbesThem(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	nested := c.CallJSON("check_redos", args(
		jsval.P("pattern", jsval.S("^(a+)+$")),
		jsval.P("timeout_ms", jsval.I(400)),
	))
	firstFinding := nested.Get("findings").Items()[0]
	mcptest.Equal(t, "check_redos findings[0].kind", firstFinding.Get("kind").Str(), "nested-quantifier")
	mcptest.Equal(t, "check_redos findings[0].severity", firstFinding.Get("severity").Str(), "high")
	mcptest.Equal(t, "check_redos findings[0].probe_char", firstFinding.Get("probe_char").Str(), "a")
	mcptest.Equal(t, "check_redos verdict", nested.Get("verdict").Str(), "confirmed vulnerable")
	probe := nested.Get("probes").Items()[0]
	grew := probe.Get("timed_out").Bool()
	for _, factor := range probe.Get("growth_factors").Items() {
		if factor.Num() >= 1.8 {
			grew = true
		}
	}
	mcptest.True(t, "check_redos probes[0] timed out or grew", grew)

	alt := c.CallJSON("check_redos", args(
		jsval.P("pattern", jsval.S("^(a|ab)*c$")),
		jsval.P("probe", jsval.B(false)),
	))
	mcptest.AnyMatch(t, "check_redos finding kinds", mcptest.FieldOf(alt.Get("findings"), "kind"), "^overlapping-alternation$")

	adjacent := c.CallJSON("check_redos", args(
		jsval.P("pattern", jsval.S(`\d+\d+x`)),
		jsval.P("probe", jsval.B(false)),
	))
	mcptest.Equal(t, "check_redos findings[0].kind for adjacent repeats", adjacent.Get("findings").Items()[0].Get("kind").Str(), "adjacent-overlap")
	mcptest.Equal(t, "check_redos findings[0].severity for adjacent repeats", adjacent.Get("findings").Items()[0].Get("severity").Str(), "medium")
	mcptest.Equal(t, "check_redos verdict for adjacent repeats", adjacent.Get("verdict").Str(), "review")

	safe := c.CallJSON("check_redos", args(
		jsval.P("pattern", jsval.S(`^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)),
		jsval.P("flags", jsval.S("i")),
		jsval.P("timeout_ms", jsval.I(1500)),
	))
	mcptest.Equal(t, "check_redos findings for a safe pattern", len(safe.Get("findings").Items()), 0)
	mcptest.Equal(t, "check_redos verdict for a safe pattern", safe.Get("verdict").Str(), "no known backtracking hazard found")
	mcptest.Equal(t, "check_redos probes[0].timed_out for a safe pattern", safe.Get("probes").Items()[0].Get("timed_out").Bool(), false)

	bad := c.Call("check_redos", args(jsval.P("pattern", jsval.S("["))))
	mcptest.True(t, `check_redos "[" isError`, bad.IsError)
}

func TestParserAndHeuristicsOnTheirOwn(t *testing.T) {
	_, groups, err := Parse("(a)(?<b>b)(?:c)")
	if err != nil {
		t.Fatalf(`Parse("(a)(?<b>b)(?:c)") returned error %v, want 2 groups`, err)
	}
	mcptest.Equal(t, `Parse("(a)(?<b>b)(?:c)") groups`, groups, 2)
	if _, _, err := Parse("a)"); err == nil {
		t.Errorf(`Parse("a)") returned no error, want one mentioning "unmatched"`)
	} else {
		mcptest.Match(t, `Parse("a)")`, err.Error(), "unmatched")
	}
	if _, _, err := Parse("*a"); err == nil {
		t.Errorf(`Parse("*a") returned no error, want one mentioning "nothing to repeat"`)
	} else {
		mcptest.Match(t, `Parse("*a")`, err.Error(), "nothing to repeat")
	}
	ast, _, err := Parse(`[^a-z\d]`)
	if err != nil {
		t.Fatalf(`Parse("[^a-z\\d]") returned error %v, want a tree`, err)
	}
	mcptest.Match(t, `Explain("[^a-z\\d]")`, strings.Join(Explain(ast, 0, nil), "\n"), "any character NOT in the set")

	findings, err := Analyse("(a+b)+", "")
	if err != nil {
		t.Fatalf(`Analyse("(a+b)+") returned error %v, want findings`, err)
	}
	severity := ""
	for _, f := range findings {
		if f.Kind == "nested-quantifier" {
			severity = f.Severity
		}
	}
	mcptest.Equal(t, `Analyse("(a+b)+") nested-quantifier severity`, severity, "medium")

	stepped, err := Analyse(`(\d+\s?)*$`, "")
	if err != nil {
		t.Fatalf(`Analyse("(\\d+\\s?)*$") returned error %v, want findings`, err)
	}
	mcptest.True(t, `Analyse("(\\d+\\s?)*$") reports a finding`, len(stepped) > 0)
	mcptest.Equal(t, `Analyse("(\\d+\\s?)*$") findings[0].severity`, stepped[0].Severity, "high")

	none, err := Analyse(`^\s*(\w+)\s*=\s*(.*)$`, "")
	if err != nil {
		t.Fatalf(`Analyse("^\\s*(\\w+)\\s*=\\s*(.*)$") returned error %v, want no findings`, err)
	}
	mcptest.Equal(t, `Analyse("^\\s*(\\w+)\\s*=\\s*(.*)$") finding count`, len(none), 0)

	run := RunRegex("a", "", []string{"a"}, RunOptions{TimeoutMs: 500})
	mcptest.True(t, `RunRegex("a") results[0].matched`, run.Results[0].Matched)
}

func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	// An installed bin is a symlink to the executable; the server must still start that way.
	bin, err := filepath.Abs(mcptest.ServerBinary(t, "./cmd/mcp-regex-lab"))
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
