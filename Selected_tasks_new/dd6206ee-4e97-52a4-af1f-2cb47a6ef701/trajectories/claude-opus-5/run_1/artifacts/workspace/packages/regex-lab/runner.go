package regexlab

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// Limits of the runner.
const (
	DefaultTimeoutMs    = 2000
	MaxTimeoutMs        = 10000
	MaxMatchesPerSample = 200
)

// MatchGroup is one capture of a match.
type MatchGroup struct {
	// Index is the group number, or its name for a named group.
	Index    string
	IsNumber bool
	Value    string
	HasValue bool
	Start    int
	End      int
	HasRange bool
}

// MatchResult is one match of a pattern in a sample.
type MatchResult struct {
	Start  int
	End    int
	Text   string
	Groups []MatchGroup
}

// SampleResult is the outcome for one sample string.
type SampleResult struct {
	Sample      string
	Matched     bool
	MatchCount  int
	Truncated   bool
	Matches     []MatchResult
	Replaced    string
	HasReplaced bool
}

// RunOutcome is the outcome of running a pattern over samples.
type RunOutcome struct {
	TimedOut  bool
	ElapsedMs int
	Error     string
	HasError  bool
	Results   []SampleResult
}

// Timing is one probe measurement.
type Timing struct {
	Length  int
	Ms      float64
	Matched bool
}

// ProbeOutcome is the outcome of timing a pattern against crafted inputs.
type ProbeOutcome struct {
	TimedOut  bool
	ElapsedMs int
	Error     string
	HasError  bool
	Timings   []Timing
}

// RunOptions configure RunRegex.
type RunOptions struct {
	TimeoutMs      int
	Replacement    string
	HasReplacement bool
	MaxMatches     int
}

// RunRegex matches a pattern against samples, stopping at the timeout.
func RunRegex(pattern, flags string, samples []string, options RunOptions) RunOutcome {
	started := time.Now()
	timeoutMs := options.TimeoutMs
	if timeoutMs <= 0 {
		timeoutMs = DefaultTimeoutMs
	}
	if timeoutMs > MaxTimeoutMs {
		timeoutMs = MaxTimeoutMs
	}
	maxMatches := options.MaxMatches
	if maxMatches <= 0 || maxMatches > MaxMatchesPerSample {
		maxMatches = MaxMatchesPerSample
	}
	deadline := started.Add(time.Duration(timeoutMs) * time.Millisecond)

	globalFlags := flags
	if !strings.Contains(globalFlags, "g") {
		globalFlags += "g"
	}
	re, err := CompileRegexp(pattern, globalFlags)
	if err != nil {
		return RunOutcome{ElapsedMs: int(time.Since(started).Milliseconds()), Error: err.Error(), HasError: true, Results: []SampleResult{}}
	}
	replaceRe, err := CompileRegexp(pattern, flags)
	if err != nil {
		return RunOutcome{ElapsedMs: int(time.Since(started).Milliseconds()), Error: err.Error(), HasError: true, Results: []SampleResult{}}
	}

	results := []SampleResult{}
	for _, sample := range samples {
		input := []rune(sample)
		entry := SampleResult{Sample: sample, Matches: []MatchResult{}}
		pos := 0
		timedOut := false
		for {
			match, ok, expired := re.FindAt(input, pos, deadline)
			if expired {
				timedOut = true
				break
			}
			if !ok {
				break
			}
			if len(entry.Matches) >= maxMatches {
				entry.Truncated = true
				break
			}
			start, end := match.Caps[0], match.Caps[1]
			groups := []MatchGroup{}
			for g := 1; g <= re.Groups(); g++ {
				group := MatchGroup{Index: strconv.Itoa(g), IsNumber: true}
				if match.Caps[2*g] >= 0 {
					group.Value = string(input[match.Caps[2*g]:match.Caps[2*g+1]])
					group.HasValue = true
					group.Start, group.End, group.HasRange = match.Caps[2*g], match.Caps[2*g+1], true
				}
				groups = append(groups, group)
			}
			for _, name := range re.Names() {
				index := re.nameIndex[name]
				group := MatchGroup{Index: name}
				if match.Caps[2*index] >= 0 {
					group.Value = string(input[match.Caps[2*index]:match.Caps[2*index+1]])
					group.HasValue = true
					group.Start, group.End, group.HasRange = match.Caps[2*index], match.Caps[2*index+1], true
				}
				groups = append(groups, group)
			}
			entry.Matches = append(entry.Matches, MatchResult{
				Start: start, End: end, Text: string(input[start:end]), Groups: groups,
			})
			pos = end
			if end == start {
				pos++
			}
			if pos > len(input) {
				break
			}
		}
		if timedOut {
			return RunOutcome{TimedOut: true, ElapsedMs: int(time.Since(started).Milliseconds()), Results: results}
		}
		entry.Matched = len(entry.Matches) > 0
		entry.MatchCount = len(entry.Matches)
		if options.HasReplacement {
			replaced, expired := replaceAll(replaceRe, sample, options.Replacement, deadline)
			if expired {
				return RunOutcome{TimedOut: true, ElapsedMs: int(time.Since(started).Milliseconds()), Results: results}
			}
			entry.Replaced = replaced
			entry.HasReplaced = true
		}
		results = append(results, entry)
	}
	return RunOutcome{ElapsedMs: int(time.Since(started).Milliseconds()), Results: results}
}

// replaceAll applies String.prototype.replace, honouring the g flag and $ substitutions.
func replaceAll(re *Regexp, sample, replacement string, deadline time.Time) (string, bool) {
	input := []rune(sample)
	var sb strings.Builder
	pos := 0
	last := 0
	for {
		match, ok, expired := re.FindAt(input, pos, deadline)
		if expired {
			return "", true
		}
		if !ok {
			break
		}
		start, end := match.Caps[0], match.Caps[1]
		sb.WriteString(string(input[last:start]))
		sb.WriteString(expandReplacement(re, input, match, replacement))
		last = end
		pos = end
		if end == start {
			pos++
		}
		if !re.global || pos > len(input) {
			break
		}
	}
	if last < len(input) {
		sb.WriteString(string(input[last:]))
	}
	return sb.String(), false
}

// expandReplacement resolves $$, $&, $`, $', $n and $<name> in a replacement string.
func expandReplacement(re *Regexp, input []rune, match *Match, replacement string) string {
	var sb strings.Builder
	runes := []rune(replacement)
	groupText := func(index int) (string, bool) {
		if index < 1 || index > re.Groups() {
			return "", false
		}
		if match.Caps[2*index] < 0 {
			return "", true
		}
		return string(input[match.Caps[2*index]:match.Caps[2*index+1]]), true
	}
	for i := 0; i < len(runes); i++ {
		if runes[i] != '$' || i+1 >= len(runes) {
			sb.WriteRune(runes[i])
			continue
		}
		switch next := runes[i+1]; {
		case next == '$':
			sb.WriteRune('$')
			i++
		case next == '&':
			sb.WriteString(string(input[match.Caps[0]:match.Caps[1]]))
			i++
		case next == '`':
			sb.WriteString(string(input[:match.Caps[0]]))
			i++
		case next == '\'':
			sb.WriteString(string(input[match.Caps[1]:]))
			i++
		case next == '<':
			end := i + 2
			for end < len(runes) && runes[end] != '>' {
				end++
			}
			if end >= len(runes) {
				sb.WriteRune(runes[i])
				continue
			}
			name := string(runes[i+2 : end])
			if index, ok := re.nameIndex[name]; ok {
				if text, present := groupText(index); present {
					sb.WriteString(text)
				}
			}
			i = end
		case next >= '0' && next <= '9':
			two := -1
			if i+2 < len(runes) && runes[i+2] >= '0' && runes[i+2] <= '9' {
				two = int(next-'0')*10 + int(runes[i+2]-'0')
			}
			one := int(next - '0')
			switch {
			case two >= 1 && two <= re.Groups():
				if text, ok := groupText(two); ok {
					sb.WriteString(text)
				}
				i += 2
			case one >= 1 && one <= re.Groups():
				if text, ok := groupText(one); ok {
					sb.WriteString(text)
				}
				i++
			default:
				sb.WriteRune(runes[i])
			}
		default:
			sb.WriteRune(runes[i])
		}
	}
	return sb.String()
}

// ProbeRegex times a pattern against crafted inputs.
func ProbeRegex(pattern, flags string, inputs []string, timeoutMs int) ProbeOutcome {
	started := time.Now()
	if timeoutMs > MaxTimeoutMs {
		timeoutMs = MaxTimeoutMs
	}
	deadline := started.Add(time.Duration(timeoutMs) * time.Millisecond)
	re, err := CompileRegexp(pattern, flags)
	if err != nil {
		return ProbeOutcome{ElapsedMs: int(time.Since(started).Milliseconds()), Error: err.Error(), HasError: true, Timings: []Timing{}}
	}
	timings := []Timing{}
	for _, input := range inputs {
		begin := time.Now()
		matched, expired := re.Test(input, deadline)
		if expired {
			return ProbeOutcome{TimedOut: true, ElapsedMs: int(time.Since(started).Milliseconds()), Timings: timings}
		}
		ms := math.Round(float64(time.Since(begin).Nanoseconds())/1e6*100) / 100
		timings = append(timings, Timing{Length: len([]rune(input)), Ms: ms, Matched: matched})
	}
	return ProbeOutcome{ElapsedMs: int(time.Since(started).Milliseconds()), Timings: timings}
}
