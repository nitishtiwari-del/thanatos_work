package jsonata

import (
	"regexp"
	"strings"
)

// This file implements the regular expression engine that the /.../ literals of
// the expression language compile into.  The expressions are JavaScript
// regular expressions, which this package adapts to the engine available in
// Go's standard library.

// regexpEngine is a compiled regular expression together with the state that
// JavaScript's RegExp carries between executions of a global expression.
type regexpEngine struct {
	pattern   string
	re        *regexp.Regexp
	global    bool
	lastIndex int
	// lastIndexSet records whether an execution has been made, so that a
	// failed search resets the start position as it does in JavaScript.
	source string
}

// compileRegexp compiles a JavaScript regular expression with its flags.
func compileRegexp(pattern string, flags string) (*regexpEngine, *Error) {
	goPattern := pattern
	if strings.Contains(flags, "i") {
		goPattern = "(?i)" + goPattern
	}
	if strings.Contains(flags, "m") {
		goPattern = "(?m)" + goPattern
	}
	re, err := regexp.Compile(goPattern)
	if err != nil {
		// JavaScript and Go disagree about very few constructs; a pattern
		// that cannot be compiled is reported as a syntax error at the point
		// where the regex was written, which is what the reference
		// implementation does when its own engine rejects the pattern
		return nil, newError("S0302")
	}
	return &regexpEngine{pattern: pattern, re: re, global: strings.Contains(flags, "g")}, nil
}

// exec finds the next match of the expression in s, starting from the position
// that a global expression's lastIndex records.  It returns the matched text,
// its position, the capture groups (which may contain nil for groups that did
// not participate in the match) and whether a match was found.
func (r *regexpEngine) exec(s string) (string, int, []string, bool) {
	if !r.global {
		r.lastIndex = 0
	}
	start := r.lastIndex
	if start > len(s) {
		r.lastIndex = 0
		return "", 0, nil, false
	}
	rest := s[start:]
	loc := r.re.FindStringSubmatchIndex(rest)
	if loc == nil {
		r.lastIndex = 0
		return "", 0, nil, false
	}
	r.lastIndex = start + loc[1]
	var groups []string
	if len(loc) > 2 {
		groups = make([]string, (len(loc)-2)/2)
		for i := range groups {
			if loc[2+2*i] != -1 {
				groups[i] = rest[loc[2+2*i]:loc[3+2*i]]
			}
		}
	}
	return rest[loc[0]:loc[1]], start + loc[0], groups, true
}
