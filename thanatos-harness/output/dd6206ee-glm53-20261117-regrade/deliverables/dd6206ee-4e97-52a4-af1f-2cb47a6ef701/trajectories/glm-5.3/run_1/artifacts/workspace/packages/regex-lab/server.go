package regexlab

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsregex"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcpserver"
)

// ServerName and ServerVersion are the identity the server reports.
const (
	ServerName    = "regex-lab"
	ServerVersion = "0.1.0"
)

// Input limits the tools enforce.
const (
	maxPattern   = 2000
	maxSample    = 20000
	maxSamples   = 50
	maxNotes     = 3
	probeLengths = 6
)

func jsonResult(value jsval.Value) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: jsval.MustStringify(value, 1)}
}

func failResult(message string) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: message, IsError: true}
}

func pureAnnotations() *jsval.Obj {
	annotations := jsval.NewObj()
	annotations.Set("readOnlyHint", true)
	annotations.Set("destructiveHint", false)
	annotations.Set("idempotentHint", true)
	annotations.Set("openWorldHint", false)
	return annotations
}

// validateFlags reports the two rejections the original words.
func validateFlags(flags string) string {
	seen := map[rune]bool{}
	for _, c := range flags {
		if seen[c] {
			return "duplicate flag"
		}
		seen[c] = true
	}
	if strings.Contains(flags, "u") && strings.Contains(flags, "v") {
		return "u and v flags cannot be combined"
	}
	return ""
}

// NewServer wires the three tools in the original's order.
func NewServer() *mcpserver.Server {
	server := mcpserver.New(ServerName, ServerVersion,
		"Works with JavaScript (ECMAScript) regular expressions. test_regex runs a pattern against sample strings in a worker with a timeout and reports every match with group captures; "+
			"explain_regex describes the pattern construct by construct; check_redos looks for catastrophic backtracking shapes and can time the pattern against crafted inputs. "+
			"Syntax follows the V8 engine in Node.js; other engines (PCRE, RE2, Python re) differ in details such as lookbehind and possessive quantifiers.")

	patternSchema := mcpserver.String().Min(1).Max(maxPattern).Describe("JavaScript regular expression source, without the surrounding slashes.")
	flagsSchema := mcpserver.String().Max(8).Regex(regexp.MustCompile(`^[dgimsuvy]*$`), "flags are a combination of d g i m s u v y").Optional().Describe("RegExp flags such as i, m, s, u. g and d are added automatically when matching.")

	server.RegisterTool(&mcpserver.Tool{
		Name:  "test_regex",
		Title: "Test a regex against samples",
		Description: "Run a pattern against up to " + strconv.Itoa(maxSamples) + " sample strings (each up to " + strconv.Itoa(maxSample) + " characters) and return every match with its start and end offsets, matched text, " +
			"numbered and named capture groups with their offsets, and optionally the result of String.prototype.replace with the given replacement. Execution runs in a " +
			"worker thread and is stopped after timeout_ms (default " + strconv.Itoa(DefaultTimeoutMs) + ", max " + strconv.Itoa(MaxTimeoutMs) + "); results for samples finished before the timeout are still returned. " +
			"At most " + strconv.Itoa(MaxMatchesPerSample) + " matches per sample are listed.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "pattern", Schema: patternSchema},
			mcpserver.Field{Name: "flags", Schema: flagsSchema},
			mcpserver.Field{Name: "samples", Schema: mcpserver.Array(mcpserver.String().Max(maxSample)).Min(1).Max(maxSamples)},
			mcpserver.Field{Name: "replacement", Schema: mcpserver.String().Max(2000).Optional().Describe("If given, each sample is also shown after replace(pattern, replacement); $1 and $<name> work as in JavaScript.")},
			mcpserver.Field{Name: "timeout_ms", Schema: mcpserver.Number().Int().Min(50).Max(MaxTimeoutMs).Optional()},
		),
		Annotations: pureAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			pattern, _ := args.GetString("pattern")
			flags := ""
			if v, ok := args.GetString("flags"); ok {
				flags = v
			}
			if message := validateFlags(flags); message != "" {
				return failResult(message), nil
			}
			samples := []string{}
			if v, ok := args.Get("samples"); ok {
				if arr, isArr := v.(*jsval.Arr); isArr {
					for _, item := range arr.Items {
						if s, isStr := item.(string); isStr {
							samples = append(samples, s)
						}
					}
				}
			}
			replacement := ""
			hasReplacement := false
			if v, ok := args.GetString("replacement"); ok {
				replacement = v
				hasReplacement = true
			}
			timeoutMs := 0
			if v, ok := args.GetNumber("timeout_ms"); ok {
				timeoutMs = int(v)
			}
			out := RunRegex(pattern, flags, samples, timeoutMs, replacement, hasReplacement, 0)
			if out.Error != "" {
				return failResult("Invalid pattern: " + out.Error), nil
			}
			result := jsval.NewObj()
			result.Set("pattern", pattern)
			result.Set("flags", flags)
			result.Set("timed_out", out.TimedOut)
			result.Set("elapsed_ms", float64(out.ElapsedMs))
			result.Set("samples_completed", float64(len(out.Results)))
			result.Set("samples_total", float64(len(samples)))
			if out.TimedOut {
				effective := timeoutMs
				if effective == 0 {
					effective = DefaultTimeoutMs
				}
				result.Set("note", "Execution exceeded "+strconv.Itoa(effective)+" ms and was terminated; run check_redos on this pattern.")
			}
			results := &jsval.Arr{}
			for _, entry := range out.Results {
				results.Append(sampleJSON(entry))
			}
			result.Set("results", results)
			return jsonResult(result), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "explain_regex",
		Title: "Explain a regex",
		Description: "Parse a pattern and describe it construct by construct: literals, character classes, escapes, anchors, groups (capturing, named, non-capturing, lookaround), " +
			"quantifiers (greedy and lazy) and alternation, as indented lines plus the number of capturing groups. Reports a syntax error with its position when the pattern does not parse.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "pattern", Schema: patternSchema},
			mcpserver.Field{Name: "flags", Schema: flagsSchema},
		),
		Annotations: pureAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			pattern, _ := args.GetString("pattern")
			flags := ""
			if v, ok := args.GetString("flags"); ok {
				flags = v
			}
			if message := validateFlags(flags); message != "" {
				return failResult(message), nil
			}
			if _, err := jsregex.Compile(pattern, mustParseFlags(flags)); err != nil {
				return failResult("Invalid pattern: " + err.Error()), nil
			}
			ast, groups, err := Parse(pattern)
			if err != nil {
				if syntax, ok := err.(*SyntaxError); ok {
					return failResult("Could not parse pattern at position " + strconv.Itoa(syntax.Position) + ": " + syntax.Message), nil
				}
				return failResult(err.Error()), nil
			}
			result := jsval.NewObj()
			result.Set("pattern", pattern)
			result.Set("flags", flags)
			result.Set("flag_meanings", stringsArr(flagMeanings(flags)))
			result.Set("capturing_groups", float64(groups))
			lines := &jsval.Arr{}
			for _, line := range Explain(ast) {
				lines.Append(line)
			}
			result.Set("explanation", lines)
			return jsonResult(result), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "check_redos",
		Title: "Check a regex for catastrophic backtracking",
		Description: "Statically look for the constructs that cause exponential or polynomial backtracking: an unbounded repeat nested inside another (such as (a+)+ or (\\d+\\s?)*), " +
			"alternatives that can match the same text inside a repeated group (such as (a|ab)*), and consecutive repeats that accept the same characters (such as \\d+\\d+). " +
			"Each finding names the construct, a severity (high: likely exponential; medium: polynomial or needs review) and a character that exercises it. With probe (default true), " +
			"the pattern is then timed in a worker against crafted non-matching inputs of growing length (from the probe character) and the timings are returned; the worker is " +
			"terminated after timeout_ms (default " + strconv.Itoa(DefaultTimeoutMs) + "). No findings and flat timings is good evidence, not a proof, that the pattern is safe.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "pattern", Schema: patternSchema},
			mcpserver.Field{Name: "flags", Schema: flagsSchema},
			mcpserver.Field{Name: "probe", Schema: mcpserver.Boolean().Optional().Describe("Time the pattern against crafted inputs. Default true.")},
			mcpserver.Field{Name: "timeout_ms", Schema: mcpserver.Number().Int().Min(50).Max(MaxTimeoutMs).Optional()},
		),
		Annotations: pureAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			pattern, _ := args.GetString("pattern")
			flags := ""
			if v, ok := args.GetString("flags"); ok {
				flags = v
			}
			if message := validateFlags(flags); message != "" {
				return failResult(message), nil
			}
			if _, err := jsregex.Compile(pattern, mustParseFlags(flags)); err != nil {
				return failResult("Invalid pattern: " + err.Error()), nil
			}
			findings, err := Analyse(pattern, flags)
			if err != nil {
				if syntax, ok := err.(*SyntaxError); ok {
					return failResult("Could not parse pattern at position " + strconv.Itoa(syntax.Position) + ": " + syntax.Message), nil
				}
				return failResult(err.Error()), nil
			}
			verdict := "no known backtracking hazard found"
			for _, f := range findings {
				if f.Severity == "high" {
					verdict = "likely vulnerable"
					break
				}
			}
			if verdict == "no known backtracking hazard found" && len(findings) > 0 {
				verdict = "review"
			}
			probe := true
			if v, ok := args.GetBool("probe"); ok {
				probe = v
			}
			timeoutMs := 0
			if v, ok := args.GetNumber("timeout_ms"); ok {
				timeoutMs = int(v)
			}
			if !probe {
				result := jsval.NewObj()
				result.Set("pattern", pattern)
				result.Set("flags", flags)
				result.Set("verdict", verdict)
				result.Set("findings", findingsJSON(findings))
				return jsonResult(result), nil
			}
			chars := []string{}
			seenChar := map[string]bool{}
			for _, f := range findings {
				if f.ProbeChar != "" && !seenChar[f.ProbeChar] {
					seenChar[f.ProbeChar] = true
					chars = append(chars, f.ProbeChar)
				}
			}
			if len(chars) == 0 {
				chars = append(chars, "a")
			}
			if len(chars) > maxNotes {
				chars = chars[:maxNotes]
			}
			probes := &jsval.Arr{}
			confirmed := false
			for _, ch := range chars {
				lengths := []int{10, 14, 18, 22, 26, 30}
				inputs := make([]string, 0, len(lengths))
				for _, n := range lengths {
					inputs = append(inputs, strings.Repeat(ch, n)+"\x01")
				}
				effective := timeoutMs
				if effective == 0 {
					effective = DefaultTimeoutMs
				}
				out := ProbeRegex(pattern, flags, inputs, effective)
				growth := []float64{}
				for i := 1; i < len(out.Timings); i++ {
					prev := out.Timings[i-1].Ms
					if prev > 0.05 {
						// The original rounds a growth factor to one decimal.
						growth = append(growth, round1(out.Timings[i].Ms/prev))
					} else {
						growth = append(growth, 1)
					}
				}
				exponential := out.TimedOut
				if !exponential && len(growth) >= 3 {
					exponential = true
					for _, g := range growth[len(growth)-3:] {
						if g < 1.8 {
							exponential = false
						}
					}
				}
				assessment := "timing stays flat: no blow-up observed with this input shape"
				if exponential {
					assessment = "timing grows exponentially or hit the timeout: confirmed catastrophic backtracking"
				}
				probeObj := jsval.NewObj()
				probeObj.Set("probe_char", ch)
				probeObj.Set("timed_out", out.TimedOut)
				timings := &jsval.Arr{}
				for _, timing := range out.Timings {
					t := jsval.NewObj()
					t.Set("length", float64(timing.Length))
					t.Set("ms", timing.Ms)
					t.Set("matched", timing.Matched)
					timings.Append(t)
				}
				probeObj.Set("timings", timings)
				probeObj.Set("growth_factors", floatArr(growth))
				probeObj.Set("assessment", assessment)
				probes.Append(probeObj)
				if strings.HasPrefix(assessment, "timing grows") {
					confirmed = true
				}
			}
			if confirmed {
				verdict = "confirmed vulnerable"
			}
			result := jsval.NewObj()
			result.Set("pattern", pattern)
			result.Set("flags", flags)
			result.Set("verdict", verdict)
			result.Set("findings", findingsJSON(findings))
			result.Set("probes", probes)
			return jsonResult(result), nil
		},
	})

	return server
}

// mustParseFlags compiles a flag string, ignoring unknown flags the way the
// original's earlier validation already rejected them.
func mustParseFlags(flags string) jsregex.Flags {
	f, _ := jsregex.ParseFlags(flags)
	return f
}

func stringsArr(values []string) *jsval.Arr {
	arr := &jsval.Arr{}
	for _, v := range values {
		arr.Append(v)
	}
	return arr
}

func floatArr(values []float64) *jsval.Arr {
	arr := &jsval.Arr{}
	for _, v := range values {
		arr.Append(v)
	}
	return arr
}

func sampleJSON(entry SampleResult) *jsval.Obj {
	o := jsval.NewObj()
	o.Set("sample", entry.Sample)
	o.Set("matched", entry.Matched)
	o.Set("match_count", float64(entry.MatchCount))
	o.Set("truncated", entry.Truncated)
	matches := &jsval.Arr{}
	for _, m := range entry.Matches {
		matches.Append(m)
	}
	o.Set("matches", matches)
	if entry.Replaced != nil {
		o.Set("replaced", entry.Replaced)
	}
	return o
}

func findingsJSON(findings []RedosFinding) *jsval.Arr {
	arr := &jsval.Arr{}
	for _, f := range findings {
		o := jsval.NewObj()
		o.Set("kind", f.Kind)
		o.Set("severity", f.Severity)
		o.Set("construct", f.Construct)
		o.Set("message", f.Message)
		if f.ProbeChar == "" {
			o.Set("probe_char", nil)
		} else {
			o.Set("probe_char", f.ProbeChar)
		}
		arr.Append(o)
	}
	return arr
}
