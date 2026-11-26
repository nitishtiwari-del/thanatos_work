package pyre

import (
	"fmt"
	"strconv"
)

// templateToken is a piece of a replacement template.
type templateToken struct {
	literal string
	group   int  // >= 0: group reference; -1 for literal text
	byName  bool // reference was made by name
	name    string
}

// parseTemplate parses a Python replacement template into tokens.
func parseTemplate(t string, nGroups int, names map[string]int) ([]templateToken, error) {
	var toks []templateToken
	litStart := 0
	i := 0
	flush := func(end int) {
		if end > litStart {
			toks = append(toks, templateToken{literal: t[litStart:end], group: -1})
		}
	}
	for i < len(t) {
		c := t[i]
		if c != '\\' {
			i++
			continue
		}
		if i+1 >= len(t) {
			return nil, newError(i, "bad escape (end of pattern)")
		}
		flush(i)
		c2 := t[i+1]
		switch {
		case c2 == '\\':
			toks = append(toks, templateToken{literal: "\\", group: -1})
			i += 2
		case c2 >= '0' && c2 <= '9':
			// group reference: up to two digits
			num := int(c2 - '0')
			j := i + 2
			if j < len(t) && t[j] >= '0' && t[j] <= '9' {
				num = num*10 + int(t[j]-'0')
				j++
			}
			if num > nGroups {
				return nil, newError(i, "invalid group reference %d", num)
			}
			toks = append(toks, templateToken{group: num})
			i = j
		case c2 == 'g':
			// \g<name> or \g<number>
			if i+2 >= len(t) || t[i+2] != '<' {
				return nil, newError(i+1, "unknown extension \\g")
			}
			end := -1
			for j := i + 3; j < len(t); j++ {
				if t[j] == '>' {
					end = j
					break
				}
				if t[j] == '<' {
					break
				}
			}
			if end < 0 {
				return nil, newError(i+2, "missing >, unterminated name")
			}
			name := t[i+3 : end]
			if name == "" {
				return nil, newError(i+2, "missing group name")
			}
			if name[0] >= '0' && name[0] <= '9' {
				num, err := strconv.Atoi(name)
				if err != nil || num < 0 || strconv.Itoa(num) != name {
					return nil, newError(i+2, "invalid group reference %s", name)
				}
				if num > nGroups {
					return nil, newError(i+2, "invalid group reference %d", num)
				}
				toks = append(toks, templateToken{group: num})
			} else {
				idx, ok := names[name]
				if !ok {
					return nil, newError(i+2, "unknown group name %q", name)
				}
				toks = append(toks, templateToken{group: idx, byName: true, name: name})
			}
			i = end + 1
		default:
			r, n := decodeEscapedChar(t, i)
			if n == 0 {
				return nil, newError(i, "bad escape \\%c", c2)
			}
			toks = append(toks, templateToken{literal: string(r), group: -1})
			i += n
		}
		litStart = i
	}
	flush(len(t))
	return toks, nil
}

// decodeEscapedChar decodes a Python template escape starting at a backslash
// at t[i]. It returns the rune and the number of bytes consumed, or n=0 if
// the escape is not valid.
func decodeEscapedChar(t string, i int) (rune, int) {
	c2 := t[i+1]
	switch c2 {
	case 'n':
		return '\n', 2
	case 'r':
		return '\r', 2
	case 't':
		return '\t', 2
	case 'f':
		return '\f', 2
	case 'v':
		return '\v', 2
	case 'a':
		return '\a', 2
	case 'b':
		return '\b', 2
	case 'x':
		v, n := hexEscape(t, i+2, 2)
		if n == 0 {
			return 0, 0
		}
		return v, 2 + n
	case 'u':
		v, n := hexEscape(t, i+2, 4)
		if n == 0 {
			return 0, 0
		}
		return v, 2 + n
	case 'U':
		v, n := hexEscape(t, i+2, 8)
		if n == 0 {
			return 0, 0
		}
		return v, 2 + n
	case '0':
		return 0, 2
	}
	if c2 >= 'a' && c2 <= 'z' || c2 >= 'A' && c2 <= 'Z' {
		return 0, 0
	}
	// escaped punctuation is a literal
	return rune(c2), 2
}

func hexEscape(t string, i, n int) (rune, int) {
	if i+n > len(t) {
		return 0, 0
	}
	v := 0
	for j := 0; j < n; j++ {
		d := hexDigit(t[i+j])
		if d < 0 {
			return 0, 0
		}
		v = v*16 + d
	}
	return rune(v), n + 2
}

// expand applies parsed template tokens to a match.
func (m *Match) expand(toks []templateToken) string {
	s := ""
	for _, tk := range toks {
		if tk.group >= 0 {
			s += m.Group(tk.group)
			continue
		}
		s += tk.literal
	}
	return s
}

var _ = fmt.Sprintf
