package markdown2

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// This file implements the Python str semantics that the original library
// relies on.

// decodeRuneAt decodes the rune at byte offset i.
func decodeRuneAt(s string, i int) (rune, int) {
	if i >= len(s) {
		return -1, 0
	}
	if s[i] < utf8.RuneSelf {
		return rune(s[i]), 1
	}
	r, w := utf8.DecodeRuneInString(s[i:])
	return r, w
}

// decodeLastRuneAt decodes the rune ending at byte offset i.
func decodeLastRuneAt(s string, i int) (rune, int) {
	if i <= 0 {
		return -1, 0
	}
	if s[i-1] < utf8.RuneSelf {
		return rune(s[i-1]), 1
	}
	r, w := utf8.DecodeLastRuneInString(s[:i])
	return r, w
}

func isPyLineBreak(r rune) bool {
	switch r {
	case '\n', '\r', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

// pySplitLines splits s the way Python's str.splitlines does.
func pySplitLines(s string, keepends bool) []string {
	var out []string
	start := 0
	i := 0
	for i < len(s) {
		r, w := decodeRuneAt(s, i)
		if isPyLineBreak(r) {
			end := i + w
			if r == '\r' && i+1 < len(s) && s[i+1] == '\n' {
				end = i + 2
			}
			if keepends {
				out = append(out, s[start:end])
			} else {
				out = append(out, s[start:i])
			}
			i = end
			start = i
			continue
		}
		i += w
	}
	out = append(out, s[start:])
	return out
}

// pyIsSpace reports whether r counts as whitespace for str.isspace().
func pyIsSpace(r rune) bool {
	if r >= 0x09 && r <= 0x0D {
		return true
	}
	if r >= 0x1C && r <= 0x1F {
		return true
	}
	return unicode.IsSpace(r)
}

// pyStrip removes leading and trailing Python whitespace.
func pyStrip(s string) string { return pyStripSet(s, "", true, true) }

func pyLStrip(s string) string { return pyStripSet(s, "", true, false) }

func pyRStrip(s string) string { return pyStripSet(s, "", false, true) }

func pyStripChars(s, chars string) string { return pyStripSet(s, chars, true, true) }

// pyStripSet strips whitespace (or the given characters) from the ends.
func pyStripSet(s, chars string, left, right bool) string {
	if chars != "" {
		inSet := func(r rune) bool { return strings.ContainsRune(chars, r) }
		return stripBy(s, inSet, left, right)
	}
	return stripBy(s, pyIsSpace, left, right)
}

func stripBy(s string, inSet func(rune) bool, left, right bool) string {
	start := 0
	end := len(s)
	if left {
		for start < end {
			r, w := decodeRuneAt(s, start)
			if !inSet(r) {
				break
			}
			start += w
		}
	}
	if right {
		for end > start {
			r, w := decodeLastRuneAt(s, end)
			if !inSet(r) {
				break
			}
			end -= w
		}
	}
	return s[start:end]
}

// pySplit splits on runs of whitespace, like Python's str.split().
func pySplit(s string) []string {
	var out []string
	i := 0
	n := len(s)
	for i < n {
		r, w := decodeRuneAt(s, i)
		if !pyIsSpace(r) {
			break
		}
		i += w
	}
	for i < n {
		start := i
		for i < n {
			r, w := decodeRuneAt(s, i)
			if pyIsSpace(r) {
				break
			}
			i += w
		}
		out = append(out, s[start:i])
		for i < n {
			r, w := decodeRuneAt(s, i)
			if !pyIsSpace(r) {
				break
			}
			i += w
		}
	}
	return out
}

func isCased(r rune) bool {
	return unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r)
}

// pyTitle mirrors Python's str.title().
func pyTitle(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	prevCased := false
	for _, r := range s {
		if isCased(r) {
			if prevCased {
				b.WriteRune(unicode.ToLower(r))
			} else {
				b.WriteRune(unicode.ToUpper(r))
			}
			prevCased = true
		} else {
			b.WriteRune(r)
			prevCased = false
		}
	}
	return b.String()
}

// pyCapitalize mirrors Python's str.capitalize().
func pyCapitalize(s string) string {
	if s == "" {
		return s
	}
	r, w := decodeRuneAt(s, 0)
	return string(unicode.ToUpper(r)) + strings.ToLower(s[w:])
}

func pyLower(s string) string { return strings.ToLower(s) }
func pyUpper(s string) string { return strings.ToUpper(s) }

func isPyPrintable(r rune) bool {
	if r == ' ' {
		return true
	}
	if r < 0x20 || r == 0x7f {
		return false
	}
	return unicode.IsPrint(r)
}

// pyRepr mirrors Python's repr() for a string.
func pyRepr(s string) string {
	quote := byte('\'')
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, r := range s {
		switch {
		case r == rune(quote):
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		default:
			if isPyPrintable(r) {
				b.WriteRune(r)
			} else if r < 0x10000 {
				b.WriteString(fmt.Sprintf(`\u%04x`, r))
			} else {
				b.WriteString(fmt.Sprintf(`\U%08x`, r))
			}
		}
	}
	b.WriteByte(quote)
	return b.String()
}

func pyCount(s, substr string) int {
	if substr == "" {
		return utf8.RuneCountInString(s) + 1
	}
	return strings.Count(s, substr)
}

// pyFind returns the byte offset of substr at or after start, or -1.
func pyFind(s, substr string, start int) int {
	if start < 0 {
		start = 0
	}
	if start > len(s) {
		return -1
	}
	idx := strings.Index(s[start:], substr)
	if idx < 0 {
		return -1
	}
	return start + idx
}

// pyInt parses an integer like Python's int() for a decimal literal.
func pyInt(s string) (int, bool) {
	t := pyStrip(s)
	if t == "" {
		return 0, false
	}
	neg := false
	if t[0] == '+' || t[0] == '-' {
		neg = t[0] == '-'
		t = t[1:]
	}
	if t == "" {
		return 0, false
	}
	v := 0
	for i := 0; i < len(t); i++ {
		c := t[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		v = v*10 + int(c-'0')
	}
	if neg {
		v = -v
	}
	return v, true
}

func anyToString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case int:
		return strconv.Itoa(x)
	case float64:
		if x == math.Trunc(x) && !math.IsInf(x, 0) {
			return strconv.FormatFloat(x, 'f', -1, 64)
		}
		return strconv.FormatFloat(x, 'g', -1, 64)
	}
	return fmt.Sprint(v)
}

func anyToInt(v any) (int, bool) {
	switch x := v.(type) {
	case int:
		return x, true
	case float64:
		return int(x), true
	case string:
		return pyInt(x)
	}
	return 0, false
}

// pyTruthy reports the Python truthiness of a decoded extra argument.
func pyTruthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case float64:
		return x != 0
	case string:
		return x != ""
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	}
	return true
}

// pyFormatPercent implements the subset of Python's %-formatting the library
// needs: %s, %d, %i and zero-padded decimal forms such as %04d.
func pyFormatPercent(format string, args ...any) (string, error) {
	var b strings.Builder
	argIdx := 0
	i := 0
	for i < len(format) {
		c := format[i]
		if c != '%' {
			b.WriteByte(c)
			i++
			continue
		}
		if i+1 < len(format) && format[i+1] == '%' {
			b.WriteByte('%')
			i += 2
			continue
		}
		j := i + 1
		zeroPad := false
		for j < len(format) && format[j] == '0' {
			zeroPad = true
			j++
		}
		for j < len(format) && (format[j] == '-' || format[j] == '+' || format[j] == ' ') {
			j++
		}
		width := 0
		for j < len(format) && format[j] >= '0' && format[j] <= '9' {
			width = width*10 + int(format[j]-'0')
			j++
		}
		if j < len(format) && format[j] == '.' {
			j++
			for j < len(format) && format[j] >= '0' && format[j] <= '9' {
				j++
			}
		}
		if j >= len(format) {
			return "", fmt.Errorf("incomplete format")
		}
		verb := format[j]
		if argIdx >= len(args) {
			return "", fmt.Errorf("not enough arguments for format string")
		}
		arg := args[argIdx]
		argIdx++
		var val string
		switch verb {
		case 'd', 'i':
			n, ok := anyToInt(arg)
			if !ok {
				return "", fmt.Errorf("%%%c format: a number is required, not %T", verb, arg)
			}
			val = strconv.Itoa(n)
		case 's', 'r':
			val = anyToString(arg)
		default:
			return "", fmt.Errorf("unsupported format character '%c'", verb)
		}
		if width > len(val) && zeroPad {
			b.WriteString(strings.Repeat("0", width-len(val)))
			b.WriteString(val)
		} else if width > len(val) {
			b.WriteString(val)
			b.WriteString(strings.Repeat(" ", width-len(val)))
		} else {
			b.WriteString(val)
		}
		i = j + 1
	}
	return b.String(), nil
}

// isPyAlnum mirrors str.isalnum.
func isPyAlnum(r rune) bool {
	if r < 0x80 {
		return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
	}
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// pyRemovePrefix mirrors str.removeprefix.
func pyRemovePrefix(s, prefix string) string {
	if strings.HasPrefix(s, prefix) {
		return s[len(prefix):]
	}
	return s
}

// pyRemoveSuffix mirrors str.removesuffix.
func pyRemoveSuffix(s, suffix string) string {
	if strings.HasSuffix(s, suffix) {
		return s[:len(s)-len(suffix)]
	}
	return s
}

// dedentLines mirrors _dedentlines: it dedents the lines in place.
func dedentLines(lines []string) []string {
	return dedentLinesOpts(lines, 8, false)
}

func dedentLinesOpts(lines []string, tabsize int, skipFirstLine bool) []string {
	margin := -1
	for i, line := range lines {
		if i == 0 && skipFirstLine {
			continue
		}
		indent := 0
		allWS := true
		for _, ch := range line {
			if ch == ' ' {
				indent++
			} else if ch == '\t' {
				indent += tabsize - (indent % tabsize)
			} else if ch == '\r' || ch == '\n' {
				continue
			} else {
				allWS = false
				break
			}
		}
		if allWS {
			continue
		}
		if margin == -1 {
			margin = indent
		} else if indent < margin {
			margin = indent
		}
	}

	if margin > 0 {
		for i, line := range lines {
			if i == 0 && skipFirstLine {
				continue
			}
			removed := 0
			changed := false
			for j, ch := range line {
				if ch == ' ' {
					removed++
				} else if ch == '\t' {
					removed += tabsize - (removed % tabsize)
				} else if ch == '\r' || ch == '\n' {
					// EOL -> strip up to EOL
					lines[i] = line[j:]
					changed = true
					break
				} else {
					break
				}
				if removed == margin {
					lines[i] = line[j+1:]
					changed = true
					break
				} else if removed > margin {
					lines[i] = strings.Repeat(" ", removed-margin) + line[j+1:]
					changed = true
					break
				}
			}
			if !changed {
				if removed > 0 {
					lines[i] = line[removed:]
				}
			}
		}
	}
	return lines
}

// dedent mirrors the module-level _dedent (tabsize 8).
func dedent(text string, skipFirstLine bool) string {
	lines := pySplitLines(text, true)
	dedentLinesOpts(lines, 8, skipFirstLine)
	return strings.Join(lines, "")
}
