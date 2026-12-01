package pyre

import (
	"fmt"
	"strconv"
	"strings"
)

// Matches reports whether the pattern matches anywhere in s.
func (re *Regexp) Matches(s string) bool { return re.Find(s, 0) != nil }

// ReplaceFunc substitutes every non-overlapping match using fn, like re.sub
// with a callable replacement. A negative count means "all".
func (re *Regexp) ReplaceFunc(s string, count int, fn func(*Match) string) string {
	var sb strings.Builder
	last := 0
	n := 0
	re.iterate(s, 0, func(m *Match) bool {
		sb.WriteString(s[last:m.Start()])
		sb.WriteString(fn(m))
		last = m.End()
		n++
		return count < 0 || n < count
	})
	sb.WriteString(s[last:])
	return sb.String()
}

// Replace substitutes every non-overlapping match with the expansion of the
// template, like re.sub with a string replacement.
func (re *Regexp) Replace(s, template string) string {
	return re.ReplaceFunc(s, -1, func(m *Match) string { return m.Expand(template) })
}

// ReplaceN is Replace limited to the first count matches.
func (re *Regexp) ReplaceN(s, template string, count int) string {
	return re.ReplaceFunc(s, count, func(m *Match) string { return m.Expand(template) })
}

// Split splits s by the pattern, including the text of any capturing groups,
// like re.split. A negative maxsplit means "no limit".
func (re *Regexp) Split(s string, maxsplit int) []string {
	var out []string
	last := 0
	n := 0
	re.iterate(s, 0, func(m *Match) bool {
		out = append(out, s[last:m.Start()])
		for i := 1; i <= re.ngroup; i++ {
			g, _ := m.GroupOK(i)
			out = append(out, g)
		}
		last = m.End()
		n++
		return maxsplit < 0 || n < maxsplit
	})
	out = append(out, s[last:])
	return out
}

// FindAllStrings returns the text of group 1 of every match, or of the whole
// match when the pattern has no groups, like re.findall.
func (re *Regexp) FindAllStrings(s string) []string {
	var out []string
	for _, m := range re.FindAll(s) {
		if re.ngroup == 0 {
			out = append(out, m.Group(0))
		} else {
			out = append(out, m.Group(1))
		}
	}
	return out
}

// Expand renders a replacement template against the match, supporting the
// \1, \g<1> and \g<name> forms of re.Match.expand.
func (m *Match) Expand(template string) string {
	var sb strings.Builder
	for i := 0; i < len(template); {
		c := template[i]
		if c != '\\' {
			sb.WriteByte(c)
			i++
			continue
		}
		i++
		if i >= len(template) {
			sb.WriteByte('\\')
			break
		}
		c = template[i]
		switch {
		case c >= '0' && c <= '9':
			j := i
			num := 0
			for j < len(template) && j < i+2 && template[j] >= '0' && template[j] <= '9' {
				num = num*10 + int(template[j]-'0')
				j++
			}
			sb.WriteString(m.Group(num))
			i = j
		case c == 'g':
			j := i + 1
			if j < len(template) && template[j] == '<' {
				k := strings.IndexByte(template[j:], '>')
				if k >= 0 {
					name := template[j+1 : j+k]
					if num, err := strconv.Atoi(name); err == nil {
						sb.WriteString(m.Group(num))
					} else {
						sb.WriteString(m.Named(name))
					}
					i = j + k + 1
					continue
				}
			}
			sb.WriteString(`\g`)
			i++
		case c == 'n':
			sb.WriteByte('\n')
			i++
		case c == 't':
			sb.WriteByte('\t')
			i++
		case c == 'r':
			sb.WriteByte('\r')
			i++
		case c == '\\':
			sb.WriteByte('\\')
			i++
		default:
			sb.WriteByte('\\')
			sb.WriteByte(c)
			i++
		}
	}
	return sb.String()
}

// FromEncodedPattern mirrors markdown2's _regex_from_encoded_pattern:
// "/foo/i" is a pattern with flags, anything else is a literal string.
func FromEncodedPattern(s string) (*Regexp, error) {
	if strings.HasPrefix(s, "/") && strings.LastIndex(s, "/") != 0 {
		idx := strings.LastIndex(s, "/")
		body, flagsStr := s[1:idx], s[idx+1:]
		var flags Flags
		for _, c := range flagsStr {
			switch c {
			case 'i':
				flags |= IgnoreCase
			case 'l':
				flags |= Locale
			case 's':
				flags |= DotAll
			case 'm':
				flags |= Multiline
			case 'u':
				flags |= Unicode
			default:
				return nil, fmt.Errorf("unsupported regex flag: '%c' in '%s' (must be one of 'ilsmu')", c, s)
			}
		}
		return Compile(body, flags)
	}
	return Compile(QuoteMeta(s), 0)
}
