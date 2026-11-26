package nunjucks

import (
	"strings"
	"unicode"
)

// stripTags removes HTML tags and comments, matching the regular expression
// of the original filter.
func stripTags(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '<' {
			// Comments.
			if strings.HasPrefix(s[i:], "<!--") {
				end := strings.Index(s[i+4:], "-->")
				if end == -1 {
					break
				}
				i = i + 4 + end + 3
				continue
			}
			if i+1 < len(s) && (isTagNameStart(s[i+1]) ||
				(i+2 < len(s) && s[i+1] == '/' && isTagNameStart(s[i+2]))) {
				// A tag: skip to the closing > that is not inside a quote.
				j := i + 1
				quote := byte(0)
				for j < len(s) {
					c := s[j]
					if quote != 0 {
						if c == quote {
							quote = 0
						}
						j++
						continue
					}
					if c == '"' || c == '\'' {
						quote = c
						j++
						continue
					}
					if c == '>' {
						break
					}
					j++
				}
				if j < len(s) {
					i = j + 1
					continue
				}
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// isTagNameStart reports whether a byte can start a tag name.
func isTagNameStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// trimSpacesPerLine removes leading and trailing spaces from every line.
func trimSpacesPerLine(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.Trim(line, " ")
	}
	return strings.Join(lines, "\n")
}

// squashSpaces collapses runs of spaces into single spaces.
func squashSpaces(s string) string {
	var b strings.Builder
	prev := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ' ' {
			if prev {
				continue
			}
			prev = true
			b.WriteByte(c)
			continue
		}
		prev = false
		b.WriteByte(c)
	}
	return b.String()
}

// collapseSpaces collapses runs of whitespace into single spaces.
func collapseSpaces(s string) string {
	var b strings.Builder
	prev := false
	for _, r := range s {
		if isJSUnicodeSpace(r) {
			if prev {
				continue
			}
			prev = true
			b.WriteByte(' ')
			continue
		}
		prev = false
		b.WriteRune(r)
	}
	return b.String()
}

// squashNewlines collapses runs of three or more newlines into two.
func squashNewlines(s string) string {
	var b strings.Builder
	count := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			count++
			if count > 2 {
				continue
			}
			b.WriteByte('\n')
			continue
		}
		count = 0
		b.WriteByte(s[i])
	}
	return b.String()
}

// isLetterRune reports whether a rune is a letter.
func isLetterRune(r rune) bool { return unicode.IsLetter(r) }

// isDigitRune reports whether a rune is a digit.
func isDigitRune(r rune) bool { return unicode.IsDigit(r) }
