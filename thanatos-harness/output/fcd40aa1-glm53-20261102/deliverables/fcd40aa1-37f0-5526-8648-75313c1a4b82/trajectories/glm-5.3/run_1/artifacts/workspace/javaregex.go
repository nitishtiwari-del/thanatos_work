// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Java pattern flags, as the original's java.util.regex.Pattern defines them.
const (
	// PatternCaseInsensitive is the flag i.
	PatternCaseInsensitive = 1 << iota
	// PatternMultiline is the flag m.
	PatternMultiline
	// PatternDotAll is the flag s, which makes . match line terminators.
	PatternDotAll
	// PatternLiteral treats the pattern as a literal string.
	PatternLiteral
)

// Regexp is a compiled java.util.regex pattern.
//
// The original's example policies use java.util.regex patterns, which this
// module carries over rather than rewriting in Go's own syntax.  The two
// dialects agree on the syntax the examples use, apart from the constructs
// translated below.
type Regexp struct {
	pattern string
	flags   int
	// whole matches the entire value, as Matcher.matches does.
	whole *regexp.Regexp
	// part matches occurrences within a value, as Matcher.find and
	// Matcher.replaceAll do.
	part *regexp.Regexp
}

// CompilePattern compiles a java.util.regex pattern.  The optional flags are a
// combination of the Pattern* constants.
func CompilePattern(pattern string, flags ...int) (*Regexp, error) {
	flagBits := 0
	for _, f := range flags {
		flagBits |= f
	}
	part, err := translateJavaPattern(pattern, flagBits)
	if err != nil {
		return nil, err
	}
	partRe, err := regexp.Compile(part)
	if err != nil {
		return nil, fmt.Errorf("invalid pattern %q: %w", pattern, err)
	}
	wholeRe, err := regexp.Compile(anchorJavaPattern(part))
	if err != nil {
		return nil, fmt.Errorf("invalid pattern %q: %w", pattern, err)
	}
	return &Regexp{pattern: pattern, flags: flagBits, whole: wholeRe, part: partRe}, nil
}

// MustCompilePattern compiles a pattern, panicking on failure, as the
// original's Pattern.compile does.  The optional flags are a combination of
// the Pattern* constants.
func MustCompilePattern(pattern string, flags ...int) *Regexp {
	r, err := CompilePattern(pattern, flags...)
	if err != nil {
		panic(err)
	}
	return r
}

// Pattern returns the pattern this was compiled from.
func (r *Regexp) Pattern() string {
	return r.pattern
}

// Matches reports whether the pattern matches the whole value, which is what
// the original's Matcher.matches does.
func (r *Regexp) Matches(value string) bool {
	return r.whole.MatchString(value)
}

// ReplaceAllString returns a copy of src with every occurrence of the pattern
// replaced by replacement, as the original's Matcher.replaceAll does.
//
// The replacement may refer to a capture group as $1; $0 names the whole match.
func (r *Regexp) ReplaceAllString(src, replacement string) string {
	return r.part.ReplaceAllString(src, expandJavaReplacement(replacement))
}

// expandJavaReplacement rewrites a java.util.regex replacement into Go's
// syntax, which lacks a group 0.
func expandJavaReplacement(replacement string) string {
	var out strings.Builder
	for i := 0; i < len(replacement); i++ {
		c := replacement[i]
		if c != '$' || i+1 >= len(replacement) {
			out.WriteByte(c)
			continue
		}
		if replacement[i+1] == '0' {
			out.WriteString("${0}")
			i++
			continue
		}
		out.WriteByte(c)
	}
	return out.String()
}

// translateJavaPattern turns the java.util.regex syntax this module's callers
// use into Go's regexp syntax.
//
// The differences that matter are these:
//
//   - \Q…\E quotes the enclosed text, which Go's regexp does not accept; the
//     text is escaped instead.
//   - A possessive quantifier, written X*+, X++, X?+ or X{n,m}+, never gives
//     back what it matched.  Go's regexp has no equivalent, so it becomes the
//     greedy form.  That changes what a match can be when a later part of the
//     pattern needs the possessive quantifier to give something back, so it is
//     only safe where the caller's pattern does not: the examples match whole
//     values, and the possessive quantifier in them is followed by one that
//     can match the empty string.
//   - The flags CASE_INSENSITIVE, MULTILINE and DOTALL become the inline
//     (?i), (?m) and (?s), which Go's regexp accepts at the head of a
//     pattern.
//   - LITERAL quotes the whole pattern.
//
// The syntax both dialects share -- the POSIX and Perl classes, the Unicode
// categories, the groups, the alternations and the greedy and lazy
// quantifiers -- passes through unchanged.
func translateJavaPattern(pattern string, flags int) (string, error) {
	if flags&PatternLiteral != 0 {
		return quoteRegexp(pattern), nil
	}
	var prefix strings.Builder
	if flags&PatternCaseInsensitive != 0 {
		prefix.WriteString("(?i)")
	}
	if flags&PatternMultiline != 0 {
		prefix.WriteString("(?m)")
	}
	if flags&PatternDotAll != 0 {
		prefix.WriteString("(?s)")
	}

	var out strings.Builder
	out.WriteString(prefix.String())
	inClass := false  // Inside a [...] character class.
	inQuotes := false // Inside a \Q…\E quoted region.
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		if inQuotes {
			// A quoted region: escape everything until \E.
			if c == '\\' && i+1 < len(pattern) && pattern[i+1] == 'E' {
				inQuotes = false
				i++
				continue
			}
			out.WriteString(quoteRegexp(string(c)))
			continue
		}
		switch c {
		case '\\':
			if i+1 >= len(pattern) {
				return "", fmt.Errorf("trailing backslash in pattern %q", pattern)
			}
			next := pattern[i+1]
			if next == 'Q' {
				inQuotes = true
				i++
				continue
			}
			if next == 'E' {
				// A lone \E outside a quoted region is an error in Java too,
				// but Go rejects it, so treat it as quoted text.
				out.WriteString("\\\\E")
				i++
				continue
			}
			// Both dialects agree on the ASCII and class escapes the examples
			// use, apart from the Unicode escape below.
			if next == 'u' && i+5 < len(pattern) {
				// \uXXXX names a code point, which Go spells \x{XXXX}.  A
				// high surrogate escape directly followed by a low surrogate
				// escape names one supplementary code point, as the original's
				// parser reads the two adjacent escapes.
				code, err := strconv.ParseUint(pattern[i+2:i+6], 16, 32)
				if err != nil {
					return "", fmt.Errorf("bad \\u escape in pattern %q", pattern)
				}
				if code >= 0xd800 && code <= 0xdbff && i+11 < len(pattern) &&
					pattern[i+6] == '\\' && pattern[i+7] == 'u' {
					low, lowErr := strconv.ParseUint(pattern[i+8:i+12], 16, 32)
					if lowErr == nil && low >= 0xdc00 && low <= 0xdfff {
						fmt.Fprintf(&out, "\\x{%x}", (code-0xd800)<<10+(low-0xdc00)+0x10000)
						i += 11
						continue
					}
				}
				fmt.Fprintf(&out, "\\x{%04x}", code)
				i += 5
				continue
			}
			out.WriteByte(c)
			out.WriteByte(next)
			i++
		case '[':
			inClass = true
			out.WriteByte(c)
		case ']':
			inClass = false
			out.WriteByte(c)
		case '+', '*', '?':
			if inClass {
				out.WriteByte(c)
				continue
			}
			out.WriteByte(c)
			// Drop a possessive quantifier's second character: X*+, X++ and
			// X?+ all end in a second quantifier character.
			if i+1 < len(pattern) && pattern[i+1] == '+' {
				i++
			}
		default:
			out.WriteByte(c)
		}
	}
	if inQuotes {
		return "", fmt.Errorf("unterminated \\Q in pattern %q", pattern)
	}
	return out.String(), nil
}

// anchorJavaPattern anchors a translated pattern so that it matches a whole
// value, as the original's Matcher.matches requires.
func anchorJavaPattern(translated string) string {
	if strings.HasPrefix(translated, "^") {
		return "(?:" + translated + ")$"
	}
	return "^(?:" + translated + ")$"
}

// quoteRegexp escapes the regular expression metacharacters of s, so that it
// matches literally.
func quoteRegexp(s string) string {
	var out strings.Builder
	for _, c := range s {
		switch c {
		case '\\', '.', '+', '*', '?', '(', ')', '|', '[', ']', '{', '}', '^', '$':
			out.WriteByte('\\')
		}
		out.WriteRune(c)
	}
	return out.String()
}
