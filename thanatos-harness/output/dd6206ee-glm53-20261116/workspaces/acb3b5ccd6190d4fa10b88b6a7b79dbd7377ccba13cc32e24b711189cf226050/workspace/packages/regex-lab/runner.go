package regexlab

import (
	"math"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsregex"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Execution limits the runner enforces, matching the original.
const (
	DefaultTimeoutMs    = 2000
	MaxTimeoutMs        = 10000
	MaxMatchesPerSample = 200
)

// MatchGroup is one capture group of a reported match.
type MatchGroup struct {
	Index jsval.Value // number or name
	Value jsval.Value // string or null
	Start jsval.Value // number or null
	End   jsval.Value // number or null
}

// SampleResult is what test_regex reports for one sample.
type SampleResult struct {
	Sample     string
	Matched    bool
	MatchCount int
	Truncated  bool
	Matches    []jsval.Value
	Replaced   jsval.Value // nil when no replacement was requested
}

// RunOutcome is a whole test_regex run.
type RunOutcome struct {
	TimedOut  bool
	ElapsedMs int64
	Error     string
	Results   []SampleResult
}

// ProbeTiming is one crafted input's timing.
type ProbeTiming struct {
	Length  int
	Ms      float64
	Matched bool
}

// ProbeOutcome is a whole check_redos probe run.
type ProbeOutcome struct {
	TimedOut  bool
	ElapsedMs int64
	Error     string
	Timings   []ProbeTiming
}

// compileFlags parses the flag string the way the worker does.
func compileFlags(flags string) (jsregex.Flags, error) {
	return jsregex.ParseFlags(flags)
}

// runRegex runs the pattern against every sample, stopping at the deadline.
// Results for finished samples are kept, as the original's worker does.
func RunRegex(pattern, flags string, samples []string, timeoutMs int, replacement string, hasReplacement bool, maxMatches int) RunOutcome {
	start := time.Now()
	if timeoutMs <= 0 {
		timeoutMs = DefaultTimeoutMs
	}
	if timeoutMs > MaxTimeoutMs {
		timeoutMs = MaxTimeoutMs
	}
	if maxMatches <= 0 || maxMatches > MaxMatchesPerSample {
		maxMatches = MaxMatchesPerSample
	}
	deadline := start.Add(time.Duration(timeoutMs) * time.Millisecond)
	out := RunOutcome{Results: []SampleResult{}}
	execFlags, err := compileFlags(flags)
	if err != nil {
		out.Error = err.Error()
		out.ElapsedMs = msSince(start)
		return out
	}
	execFlags.Global = true
	replaceFlags, err := compileFlags(flags)
	if err != nil {
		out.Error = err.Error()
		out.ElapsedMs = msSince(start)
		return out
	}
	re, err := jsregex.Compile(pattern, execFlags)
	if err != nil {
		out.Error = err.Error()
		out.ElapsedMs = msSince(start)
		return out
	}
	replaceRe, replaceErr := jsregex.Compile(pattern, replaceFlags)
	if hasReplacement && replaceErr != nil {
		// The original reports the worker's compile failure only when the
		// execution pattern fails; a replace failure is per sample.
		_ = replaceRe
	}
	for _, sample := range samples {
		matches, truncated, aborted := scanMatches(re, sample, maxMatches, deadline)
		if aborted {
			// The worker is terminated mid-sample, so that sample's partial
			// result never arrives.
			out.TimedOut = true
			break
		}
		entry := SampleResult{
			Sample:     sample,
			Matched:    len(matches) > 0,
			MatchCount: len(matches),
			Truncated:  truncated,
			Matches:    matches,
		}
		if hasReplacement && replaceErr == nil {
			entry.Replaced = jsReplace(replaceRe, replaceFlags, sample, replacement)
		} else if hasReplacement && replaceErr != nil {
			entry.Replaced = jsval.V("replace failed: " + replaceErr.Error())
		}
		out.Results = append(out.Results, entry)
		if !time.Now().Before(deadline) {
			// The next sample would start past the deadline.
			out.TimedOut = true
			break
		}
	}
	out.ElapsedMs = msSince(start)
	return out
}

// scanMatches collects up to maxMatches matches the way the worker's loop does,
// reporting whether the run was cut short by the deadline.
func scanMatches(re *jsregex.Regexp, sample string, maxMatches int, deadline time.Time) ([]jsval.Value, bool, bool) {
	matches := []jsval.Value{}
	pos := 0
	for {
		m, aborted := re.ExecDeadline(sample, pos, deadline)
		if m == nil {
			return matches, false, aborted
		}
		if len(matches) >= maxMatches {
			return matches, true, false
		}
		matches = append(matches, matchJSON(re, sample, m))
		if m.Text == "" {
			// The worker's re.lastIndex++ skips one UTF-16 unit past an empty
			// match, past the end of a fully consumed string.
			if m.End >= len(sample) {
				pos = len(sample) + 1
			} else {
				pos = m.End + nextRuneLen(sample, m.End)
			}
		} else {
			pos = m.End
		}
	}
}

// nextRuneLen is the byte length of the rune at offset, or 0 at the end.
func nextRuneLen(sample string, offset int) int {
	if offset >= len(sample) {
		return 0
	}
	for _, r := range sample[offset:] {
		return len(string(r))
	}
	return 1
}

// byteToU16 maps a byte offset of sample to its UTF-16 index.
func byteToU16(sample string, offset int) int {
	u16 := 0
	for i, r := range sample {
		if i >= offset {
			return u16
		}
		if r > 0xFFFF {
			u16 += 2
		} else {
			u16++
		}
	}
	return u16 + jsval.U16Len(sample[offset:])
}

// matchJSON shapes one match the way the worker reports it.
func matchJSON(re *jsregex.Regexp, sample string, m *jsregex.Match) *jsval.Obj {
	start16 := byteToU16(sample, m.Start)
	o := jsval.NewObj()
	o.Set("start", float64(start16))
	o.Set("end", float64(start16+jsval.U16Len(m.Text)))
	o.Set("text", m.Text)
	groups := &jsval.Arr{}
	for g := 1; g <= re.GroupCount; g++ {
		group := jsval.NewObj()
		group.Set("index", float64(g))
		value := jsval.Value(nil)
		start := jsval.Value(nil)
		end := jsval.Value(nil)
		if m.GroupStart[g-1] >= 0 {
			value = m.Groups[g-1]
			gs := byteToU16(sample, m.GroupStart[g-1])
			ge := byteToU16(sample, m.GroupEnd[g-1])
			start = float64(gs)
			end = float64(ge)
		}
		group.Set("value", value)
		group.Set("start", start)
		group.Set("end", end)
		groups.Append(group)
	}
	// Named groups follow, in the order they appear in the pattern.
	for index := 1; index <= re.GroupCount; index++ {
		name, ok := re.GroupNames[index]
		if !ok || name == "" {
			continue
		}
		group := jsval.NewObj()
		group.Set("index", name)
		value := jsval.Value(nil)
		start := jsval.Value(nil)
		end := jsval.Value(nil)
		if m.GroupStart[index-1] >= 0 {
			value = m.Groups[index-1]
			gs := byteToU16(sample, m.GroupStart[index-1])
			ge := byteToU16(sample, m.GroupEnd[index-1])
			start = float64(gs)
			end = float64(ge)
		}
		group.Set("value", value)
		group.Set("start", start)
		group.Set("end", end)
		groups.Append(group)
	}
	o.Set("groups", groups)
	return o
}

// jsReplace applies String.prototype.replace with the given replacement,
// reporting a failure the way the original's catch does.
func jsReplace(re *jsregex.Regexp, flags jsregex.Flags, sample, replacement string) jsval.Value {
	return jsval.V(re.Replace(sample, replacement))
}

// probeRegex times the pattern against crafted inputs until the deadline.
func ProbeRegex(pattern, flags string, inputs []string, timeoutMs int) ProbeOutcome {
	start := time.Now()
	if timeoutMs <= 0 {
		timeoutMs = DefaultTimeoutMs
	}
	if timeoutMs > MaxTimeoutMs {
		timeoutMs = MaxTimeoutMs
	}
	deadline := start.Add(time.Duration(timeoutMs) * time.Millisecond)
	out := ProbeOutcome{Timings: []ProbeTiming{}}
	probeFlags, err := compileFlags(flags)
	if err != nil {
		out.Error = err.Error()
		out.ElapsedMs = msSince(start)
		return out
	}
	re, err := jsregex.Compile(pattern, probeFlags)
	if err != nil {
		out.Error = err.Error()
		out.ElapsedMs = msSince(start)
		return out
	}
	for _, input := range inputs {
		inputStart := time.Now()
		m, aborted := re.ExecDeadline(input, 0, deadline)
		ms := round2(float64(time.Since(inputStart)) / float64(time.Millisecond))
		out.Timings = append(out.Timings, ProbeTiming{Length: jsval.U16Len(input), Ms: ms, Matched: m != nil})
		if aborted {
			out.TimedOut = true
			break
		}
	}
	out.ElapsedMs = msSince(start)
	return out
}

func msSince(start time.Time) int64 {
	return time.Since(start).Milliseconds()
}

// round2 rounds to two decimal places, as Math.round(x * 100) / 100 does.
func round2(x float64) float64 {
	return math.Round(x*100) / 100
}

// round1 rounds to one decimal place, as Math.round(x * 10) / 10 does.
func round1(x float64) float64 {
	return math.Round(x*10) / 10
}
