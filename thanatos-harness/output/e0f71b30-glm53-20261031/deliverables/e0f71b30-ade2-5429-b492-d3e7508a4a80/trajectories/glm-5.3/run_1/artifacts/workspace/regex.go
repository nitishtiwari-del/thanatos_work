/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import (
	"regexp"
	"strings"
)

// RegexMatch is a match of a regular expression: the text that matched, where it
// matched, and the text captured by each group. A group that did not take part
// in the match is undefined.
type RegexMatch struct {
	Match  string
	Start  int
	End    int
	Groups []Value
}

// RegexMatcher finds matches in a string, as the JavaScript RegExp object does.
type RegexMatcher interface {
	// Exec returns the next match in s after the given position, or nil when
	// there is none.
	Exec(s string, from int) *RegexMatch
}

// RegexEngine compiles the regular expression of a regex literal into a
// matcher. The default engine accepts the regular expression syntax that
// JSONata expressions use.
type RegexEngine func(re *Regex) (RegexMatcher, error)

// defaultRegexEngine compiles a regular expression with Go's regexp package.
func defaultRegexEngine(re *Regex) (RegexMatcher, error) {
	if re.matcher != nil {
		return re, nil
	}
	pattern, err := jsRegexToRE2(re.Source)
	if err != nil {
		return nil, newHostError(err)
	}
	var flags strings.Builder
	if strings.Contains(re.Flags, "i") {
		flags.WriteString("i")
	}
	if strings.Contains(re.Flags, "m") {
		flags.WriteString("m")
	}
	if strings.Contains(re.Flags, "s") {
		flags.WriteString("s")
	}
	compiled, err := regexp.Compile("(?" + flags.String() + ")" + pattern)
	if err != nil {
		return nil, newHostError(err)
	}
	re.matcher = compiled
	return re, nil
}

// jsRegexToRE2 converts a JavaScript regular expression into the syntax that
// Go's regexp package accepts. The two differ in the definition of \s: in
// JavaScript it matches the Unicode whitespace characters, whereas Go restricts
// it to ASCII. Those escapes are rewritten into the equivalent character
// classes.
func jsRegexToRE2(source string) (string, error) {
	// jsSpace is the set of characters that JavaScript's \s matches.
	const jsSpace = `\f\n\r\t\v` + " " + "\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"
	var sb strings.Builder
	inClass := false
	for i := 0; i < len(source); i++ {
		c := source[i]
		if c == '\\' && i+1 < len(source) {
			next := source[i+1]
			switch next {
			case 's':
				if inClass {
					sb.WriteString(`\f\n\r\t\v ` + "\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000\ufeff")
				} else {
					sb.WriteString("[" + jsSpace + "]")
				}
				i++
				continue
			case 'S':
				if !inClass {
					sb.WriteString("[^" + jsSpace + "]")
					i++
					continue
				}
			}
			sb.WriteByte(c)
			sb.WriteByte(next)
			i++
			continue
		}
		if c == '[' && !inClass {
			inClass = true
			sb.WriteByte(c)
			continue
		}
		if c == ']' && inClass {
			inClass = false
		}
		sb.WriteByte(c)
	}
	return sb.String(), nil
}

// Exec implements RegexMatcher for Go's regexp package.
func (re *Regex) Exec(s string, from int) *RegexMatch {
	if re.matcher == nil {
		if _, err := defaultRegexEngine(re); err != nil {
			return nil
		}
	}
	if from > len(s) {
		return nil
	}
	indexes := re.matcher.FindStringSubmatchIndex(s[from:])
	if indexes == nil {
		return nil
	}
	match := &RegexMatch{
		Match:  s[from+indexes[0] : from+indexes[1]],
		Start:  from + indexes[0],
		End:    from + indexes[1],
	}
	if len(indexes) > 2 {
		for i := 2; i < len(indexes); i += 2 {
			if indexes[i] < 0 {
				match.Groups = append(match.Groups, Undefined{})
			} else {
				match.Groups = append(match.Groups, s[from+indexes[i]:from+indexes[i+1]])
			}
		}
	}
	return match
}
