package regexlab

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcp"
)

// ServerName and ServerVersion identify this server to clients.
const (
	ServerName    = "regex-lab"
	ServerVersion = "0.1.0"
)

// Limits on the arguments.
const (
	MaxPattern = 2000
	MaxSample  = 20000
	MaxSamples = 50
)

var pure = mcp.Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false}

var flagPattern = regexp.MustCompile(`^[dgimsuvy]*$`)

func patternParam() *mcp.Param {
	return mcp.Str("pattern").Len(1, MaxPattern).Desc("JavaScript regular expression source, without the surrounding slashes.")
}

func flagsParam() *mcp.Param {
	return mcp.Str("flags").MaxLen(8).Pattern(flagPattern, "flags are a combination of d g i m s u v y").Optional().
		Desc("RegExp flags such as i, m, s, u. g and d are added automatically when matching.")
}

// validateFlags repeats the checks the original makes before compiling.
func validateFlags(flags string) (string, bool) {
	seen := map[rune]bool{}
	for _, f := range flags {
		if seen[f] {
			return "duplicate flag", true
		}
		seen[f] = true
	}
	if strings.ContainsRune(flags, 'u') && strings.ContainsRune(flags, 'v') {
		return "u and v flags cannot be combined", true
	}
	return "", false
}

// NewServer builds the regex-lab MCP server.
func NewServer() *mcp.Server {
	return &mcp.Server{
		Name:    ServerName,
		Version: ServerVersion,
		Instructions: "Works with JavaScript (ECMAScript) regular expressions. test_regex runs a pattern against sample strings in a worker with a timeout and reports every match with group captures; " +
			"explain_regex describes the pattern construct by construct; check_redos looks for catastrophic backtracking shapes and can time the pattern against crafted inputs. " +
			"Syntax follows the V8 engine in Node.js; other engines (PCRE, RE2, Python re) differ in details such as lookbehind and possessive quantifiers.",
		Tools: []*mcp.Tool{
			{
				Name:  "test_regex",
				Title: "Test a regex against samples",
				Description: fmt.Sprintf("Run a pattern against up to %d sample strings (each up to %d characters) and return every match with its start and end offsets, matched text, ", MaxSamples, MaxSample) +
					"numbered and named capture groups with their offsets, and optionally the result of String.prototype.replace with the given replacement. Execution runs in a " +
					fmt.Sprintf("worker thread and is stopped after timeout_ms (default %d, max %d); results for samples finished before the timeout are still returned. ", DefaultTimeoutMs, MaxTimeoutMs) +
					fmt.Sprintf("At most %d matches per sample are listed.", MaxMatchesPerSample),
				Params: []*mcp.Param{
					patternParam(), flagsParam(),
					mcp.Array("samples", mcp.Str("").MaxLen(MaxSample)).Items(1, MaxSamples),
					mcp.Str("replacement").MaxLen(2000).Optional().
						Desc("If given, each sample is also shown after replace(pattern, replacement); $1 and $<name> work as in JavaScript."),
					mcp.Int("timeout_ms").Range(50, MaxTimeoutMs).Optional(),
				},
				Annotations: pure,
				Handler:     testTool,
			},
			{
				Name:  "explain_regex",
				Title: "Explain a regex",
				Description: "Parse a pattern and describe it construct by construct: literals, character classes, escapes, anchors, groups (capturing, named, non-capturing, lookaround), " +
					"quantifiers (greedy and lazy) and alternation, as indented lines plus the number of capturing groups. Reports a syntax error with its position when the pattern does not parse.",
				Params:      []*mcp.Param{patternParam(), flagsParam()},
				Annotations: pure,
				Handler:     explainTool,
			},
			{
				Name:  "check_redos",
				Title: "Check a regex for catastrophic backtracking",
				Description: `Statically look for the constructs that cause exponential or polynomial backtracking: an unbounded repeat nested inside another (such as (a+)+ or (\d+\s?)*), ` +
					"alternatives that can match the same text inside a repeated group (such as (a|ab)*), and consecutive repeats that accept the same characters (such as " + `\d+\d+` + "). " +
					"Each finding names the construct, a severity (high: likely exponential; medium: polynomial or needs review) and a character that exercises it. With probe (default true), " +
					"the pattern is then timed in a worker against crafted non-matching inputs of growing length (from the probe character) and the timings are returned; the worker is " +
					fmt.Sprintf("terminated after timeout_ms (default %d). No findings and flat timings is good evidence, not a proof, that the pattern is safe.", DefaultTimeoutMs),
				Params: []*mcp.Param{
					patternParam(), flagsParam(),
					mcp.Bool("probe").Optional().Desc("Time the pattern against crafted inputs. Default true."),
					mcp.Int("timeout_ms").Range(50, MaxTimeoutMs).Optional(),
				},
				Annotations: pure,
				Handler:     redosTool,
			},
		},
	}
}

var flagNotes = map[string]string{
	"i": "case-insensitive",
	"m": "^ and $ match at line breaks",
	"s": ". matches line terminators",
	"u": "Unicode mode",
	"v": "Unicode sets mode",
	"g": "global",
	"y": "sticky",
	"d": "match indices",
}

func testTool(args mcp.Args) mcp.Result {
	flags := args.Str("flags")
	if message, bad := validateFlags(flags); bad {
		return mcp.Fail(message)
	}
	samples := []string{}
	for _, item := range args.Value("samples").Items() {
		samples = append(samples, item.Str())
	}
	options := RunOptions{TimeoutMs: args.Int("timeout_ms", 0)}
	if args.Has("replacement") {
		options.Replacement, options.HasReplacement = args.Str("replacement"), true
	}
	out := RunRegex(args.Str("pattern"), flags, samples, options)
	if out.HasError {
		return mcp.Failf("Invalid pattern: %s", out.Error)
	}
	results := make([]jsval.Value, 0, len(out.Results))
	for _, entry := range out.Results {
		matches := make([]jsval.Value, 0, len(entry.Matches))
		for _, match := range entry.Matches {
			groups := make([]jsval.Value, 0, len(match.Groups))
			for _, group := range match.Groups {
				index := jsval.S(group.Index)
				if group.IsNumber {
					index = jsval.N(mustNumber(group.Index))
				}
				value := jsval.NullValue()
				if group.HasValue {
					value = jsval.S(group.Value)
				}
				start, end := jsval.NullValue(), jsval.NullValue()
				if group.HasRange {
					start, end = jsval.I(group.Start), jsval.I(group.End)
				}
				groups = append(groups, jsval.O(
					jsval.P("index", index),
					jsval.P("value", value),
					jsval.P("start", start),
					jsval.P("end", end),
				))
			}
			matches = append(matches, jsval.O(
				jsval.P("start", jsval.I(match.Start)),
				jsval.P("end", jsval.I(match.End)),
				jsval.P("text", jsval.S(match.Text)),
				jsval.P("groups", jsval.A(groups...)),
			))
		}
		result := jsval.NewObj()
		result.Set("sample", jsval.S(entry.Sample))
		result.Set("matched", jsval.B(entry.Matched))
		result.Set("match_count", jsval.I(entry.MatchCount))
		result.Set("truncated", jsval.B(entry.Truncated))
		result.Set("matches", jsval.A(matches...))
		if entry.HasReplaced {
			result.Set("replaced", jsval.S(entry.Replaced))
		}
		results = append(results, result.Value())
	}
	note := jsval.Undef()
	if out.TimedOut {
		timeout := args.Int("timeout_ms", DefaultTimeoutMs)
		note = jsval.S(fmt.Sprintf("Execution exceeded %d ms and was terminated; run check_redos on this pattern.", timeout))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("pattern", jsval.S(args.Str("pattern"))),
		jsval.P("flags", jsval.S(flags)),
		jsval.P("timed_out", jsval.B(out.TimedOut)),
		jsval.P("elapsed_ms", jsval.I(out.ElapsedMs)),
		jsval.P("samples_completed", jsval.I(len(out.Results))),
		jsval.P("samples_total", jsval.I(len(samples))),
		jsval.P("note", note),
		jsval.P("results", jsval.A(results...)),
	))
}

func mustNumber(text string) float64 {
	n := 0
	for _, c := range text {
		n = n*10 + int(c-'0')
	}
	return float64(n)
}

func explainTool(args mcp.Args) mcp.Result {
	flags := args.Str("flags")
	if message, bad := validateFlags(flags); bad {
		return mcp.Fail(message)
	}
	pattern := args.Str("pattern")
	if _, err := CompileRegexp(pattern, flags); err != nil {
		return mcp.Failf("Invalid pattern: %s", err)
	}
	ast, groups, err := Parse(pattern)
	if err != nil {
		var syntax *SyntaxError
		if parsed, ok := err.(*SyntaxError); ok {
			syntax = parsed
			return mcp.Failf("Could not parse pattern at position %d: %s", syntax.Position, syntax.Message)
		}
		return mcp.Fail(err.Error())
	}
	meanings := make([]jsval.Value, 0, len(flags))
	for _, f := range flags {
		meanings = append(meanings, jsval.S(fmt.Sprintf("%c: %s", f, flagNotes[string(f)])))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("pattern", jsval.S(pattern)),
		jsval.P("flags", jsval.S(flags)),
		jsval.P("flag_meanings", jsval.A(meanings...)),
		jsval.P("capturing_groups", jsval.I(groups)),
		jsval.P("explanation", jsval.Strings(Explain(ast, 0, nil))),
	))
}

func findingValue(f RedosFinding) jsval.Value {
	probe := jsval.NullValue()
	if f.HasProbeChar {
		probe = jsval.S(f.ProbeChar)
	}
	return jsval.O(
		jsval.P("kind", jsval.S(f.Kind)),
		jsval.P("severity", jsval.S(f.Severity)),
		jsval.P("construct", jsval.S(f.Construct)),
		jsval.P("message", jsval.S(f.Message)),
		jsval.P("probe_char", probe),
	)
}

func redosTool(args mcp.Args) mcp.Result {
	flags := args.Str("flags")
	if message, bad := validateFlags(flags); bad {
		return mcp.Fail(message)
	}
	pattern := args.Str("pattern")
	if _, err := CompileRegexp(pattern, flags); err != nil {
		return mcp.Failf("Invalid pattern: %s", err)
	}
	findings, err := Analyse(pattern, flags)
	if err != nil {
		var syntax *SyntaxError
		if parsed, ok := err.(*SyntaxError); ok {
			syntax = parsed
			return mcp.Failf("Could not parse pattern at position %d: %s", syntax.Position, syntax.Message)
		}
		return mcp.Fail(err.Error())
	}
	verdict := "no known backtracking hazard found"
	if len(findings) > 0 {
		verdict = "review"
		for _, f := range findings {
			if f.Severity == "high" {
				verdict = "likely vulnerable"
				break
			}
		}
	}
	items := make([]jsval.Value, 0, len(findings))
	for _, f := range findings {
		items = append(items, findingValue(f))
	}
	if args.Has("probe") && !args.Value("probe").Bool() {
		return mcp.JSONResult(jsval.O(
			jsval.P("pattern", jsval.S(pattern)),
			jsval.P("flags", jsval.S(flags)),
			jsval.P("verdict", jsval.S(verdict)),
			jsval.P("findings", jsval.A(items...)),
		))
	}
	chars := []string{}
	seen := map[string]bool{}
	for _, f := range findings {
		if f.HasProbeChar && !seen[f.ProbeChar] {
			seen[f.ProbeChar] = true
			chars = append(chars, f.ProbeChar)
		}
	}
	if len(chars) == 0 {
		chars = append(chars, "a")
	}
	if len(chars) > 3 {
		chars = chars[:3]
	}
	timeout := args.Int("timeout_ms", DefaultTimeoutMs)
	probes := []jsval.Value{}
	confirmed := false
	for _, ch := range chars {
		inputs := []string{}
		for _, n := range []int{10, 14, 18, 22, 26, 30} {
			inputs = append(inputs, strings.Repeat(ch, n)+"\u0001")
		}
		out := ProbeRegex(pattern, flags, inputs, timeout)
		growth := []jsval.Value{}
		growthValues := []float64{}
		for i := 1; i < len(out.Timings); i++ {
			previous := out.Timings[i-1].Ms
			value := 1.0
			if previous > 0.05 {
				value = roundTo(out.Timings[i].Ms/previous, 1)
			}
			growth = append(growth, jsval.N(value))
			growthValues = append(growthValues, value)
		}
		exponential := out.TimedOut
		if !exponential && len(growthValues) >= 3 {
			exponential = true
			for _, value := range growthValues[len(growthValues)-3:] {
				if value < 1.8 {
					exponential = false
					break
				}
			}
		}
		assessment := "timing stays flat: no blow-up observed with this input shape"
		if exponential {
			assessment = "timing grows exponentially or hit the timeout: confirmed catastrophic backtracking"
			confirmed = true
		}
		timings := make([]jsval.Value, 0, len(out.Timings))
		for _, timing := range out.Timings {
			timings = append(timings, jsval.O(
				jsval.P("length", jsval.I(timing.Length)),
				jsval.P("ms", jsval.N(timing.Ms)),
				jsval.P("matched", jsval.B(timing.Matched)),
			))
		}
		probes = append(probes, jsval.O(
			jsval.P("probe_char", jsval.S(ch)),
			jsval.P("timed_out", jsval.B(out.TimedOut)),
			jsval.P("timings", jsval.A(timings...)),
			jsval.P("growth_factors", jsval.A(growth...)),
			jsval.P("assessment", jsval.S(assessment)),
		))
	}
	if confirmed {
		verdict = "confirmed vulnerable"
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("pattern", jsval.S(pattern)),
		jsval.P("flags", jsval.S(flags)),
		jsval.P("verdict", jsval.S(verdict)),
		jsval.P("findings", jsval.A(items...)),
		jsval.P("probes", jsval.A(probes...)),
	))
}

// roundTo rounds a number to the given number of decimals, halves away from zero.
func roundTo(value float64, decimals int) float64 {
	factor := 1.0
	for i := 0; i < decimals; i++ {
		factor *= 10
	}
	return float64(int64(value*factor+0.5)) / factor
}
