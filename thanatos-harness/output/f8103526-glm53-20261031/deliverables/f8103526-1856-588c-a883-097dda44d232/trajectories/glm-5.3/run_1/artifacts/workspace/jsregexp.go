package nunjucks

import (
	"strings"
)

// RegExp is a JavaScript regular expression, supporting the syntax the
// template language can express through r/.../ literals and the flags g, i, m,
// y and s.
type RegExp struct {
	source string
	flags  string
	pat    *regexPattern

	// lastIndex tracks the position for global and sticky matching, which
	// JavaScript keeps on the regular expression itself.
	lastIndex float64
}

// NewRegExp compiles a regular expression from source and flags, panicking
// with a SyntaxError when the pattern is invalid, as new RegExp does.
func NewRegExp(source, flags string) *RegExp {
	if strings.Contains(flags, "u") {
		flags = strings.ReplaceAll(flags, "u", "")
	}
	pat, err := parseRegexPattern(source, flags)
	if err != nil {
		panic(&jsError{name: "SyntaxError", message: "Invalid regular expression: /" + source + "/: " + err.Error()})
	}
	return &RegExp{source: source, flags: flags, pat: pat}
}

// String renders the regular expression the way JavaScript does.
func (re *RegExp) String() string {
	src := re.source
	if src == "" {
		src = "(?:)"
	}
	return "/" + src + "/" + re.flags
}

// Flags returns the flags of the regular expression.
func (re *RegExp) Flags() string { return re.flags }

// Source returns the pattern text.
func (re *RegExp) Source() string { return re.source }

// exec runs the regular expression against a string, returning the match and
// its capture groups, or false when there is no match. It respects the
// lastIndex of global and sticky patterns.
func (re *RegExp) exec(s string) (m []string, index int, ok bool) {
	start := 0
	if re.pat.global || re.pat.sticky {
		if re.lastIndex < 0 || re.lastIndex > float64(jsStrLen(s)) {
			re.lastIndex = 0
			return nil, 0, false
		}
		start = int(re.lastIndex)
	}
	pos, groups := re.pat.find(s, start)
	if !ok2(pos) {
		if re.pat.global || re.pat.sticky {
			re.lastIndex = 0
		}
		return nil, 0, false
	}
	if re.pat.global || re.pat.sticky {
		re.lastIndex = float64(pos + jsStrLen(m0(re, s, pos, groups)))
	}
	out := matchStrings(s, pos, groups)
	return out, pos, true
}

// execString matches against a string, returning the match and groups.
func (re *RegExp) execString(s string) ([]string, bool) {
	start := 0
	if re.pat.global || re.pat.sticky {
		if re.lastIndex != 0 {
			start = int(re.lastIndex)
		}
	}
	pos, groups := re.pat.find(s, start)
	if !ok2(pos) {
		return nil, false
	}
	return matchStrings(s, pos, groups), true
}

// testString reports whether the pattern matches the string.
func (re *RegExp) testString(s string) bool {
	_, _, ok := re.exec(s)
	return ok
}

// m0 returns the matched text, which the caller needs for lastIndex updates.
func m0(re *RegExp, s string, pos int, groups []captureGroup) string {
	end := pos
	for _, g := range groups {
		if g.end > end {
			end = g.end
		}
	}
	return sliceByUnits(s, pos, end)
}

// ok2 reports whether a match position is valid.
func ok2(pos int) bool { return pos >= 0 }

// matchStrings builds the match array from the match position and groups.
func matchStrings(s string, pos int, groups []captureGroup) []string {
	end := pos
	for _, g := range groups {
		if g.end > end {
			end = g.end
		}
	}
	out := []string{sliceByUnits(s, pos, end)}
	for _, g := range groups[1:] {
		if !g.matched {
			out = append(out, "")
			continue
		}
		out = append(out, sliceByUnits(s, g.start, g.end))
	}
	return out
}

// captureGroup records where a capture group matched.
type captureGroup struct {
	start   int
	end     int
	matched bool
}
