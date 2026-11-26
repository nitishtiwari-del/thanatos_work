// Package pystr reproduces the handful of CPython 3.12 string operations that
// the port depends on: whitespace handling, case mapping, repr(), tab
// expansion and Unicode NFC normalisation.
//
// Go's own strings and unicode packages follow a later Unicode version and
// answer differently for some code points; where they disagree, CPython 3.12
// is authoritative, so everything here is driven by the generated tables in
// internal/pydata.
package pystr

import (
	"strconv"
	"strings"

	"github.com/phfaist/pylatexenc/internal/pydata"
)

// IsSpace reports whether r is whitespace according to Python's str.isspace().
func IsSpace(r rune) bool { return pydata.IsSpace(r) }

// IsAlpha reports whether r is a letter according to Python's str.isalpha().
func IsAlpha(r rune) bool { return pydata.IsAlpha(r) }

// IsWord reports whether Python's re class \w matches r.
func IsWord(r rune) bool { return pydata.IsWord(r) }

// IsDecimal reports whether Python's re class \d matches r.
func IsDecimal(r rune) bool { return pydata.IsDecimal(r) }

// IsSpaceStr implements Python's str.isspace() for a whole string.
func IsSpaceStr(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !pydata.IsSpace(r) {
			return false
		}
	}
	return true
}

// IsAlphaStr implements Python's str.isalpha() for a whole string.
func IsAlphaStr(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !pydata.IsAlpha(r) {
			return false
		}
	}
	return true
}

// Strip implements Python's str.strip() with no argument.
func Strip(s string) string {
	return strings.TrimFunc(s, pydata.IsSpace)
}

// LStrip implements Python's str.lstrip() with no argument.
func LStrip(s string) string {
	return strings.TrimLeftFunc(s, pydata.IsSpace)
}

// RStrip implements Python's str.rstrip() with no argument.
func RStrip(s string) string {
	return strings.TrimRightFunc(s, pydata.IsSpace)
}

// Upper implements Python's str.upper(), i.e. the full (not simple) uppercase
// mapping, without any context-sensitive rule.
func Upper(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if u, ok := pydata.UpperMap[r]; ok {
			b.WriteString(u)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Rjust implements Python's str.rjust(width, fillchar) counting code points.
func Rjust(s string, width int, fill rune) string {
	n := RuneLen(s)
	if n >= width {
		return s
	}
	return strings.Repeat(string(fill), width-n) + s
}

// RuneLen returns the number of code points in s, i.e. Python's len().
func RuneLen(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}

// ExpandTabs implements Python's str.expandtabs(tabsize).
func ExpandTabs(s string, tabsize int) string {
	var b strings.Builder
	col := 0
	for _, r := range s {
		switch r {
		case '\t':
			if tabsize > 0 {
				n := tabsize - col%tabsize
				b.WriteString(strings.Repeat(" ", n))
				col += n
			}
		case '\n', '\r':
			b.WriteRune(r)
			col = 0
		default:
			b.WriteRune(r)
			col++
		}
	}
	return b.String()
}

// Repr implements Python's repr() of a str object.
func Repr(s string) string {
	quote := byte('\'')
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, r := range s {
		switch {
		case r == rune(quote) || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r < ' ' || r == 0x7f:
			b.WriteString(hexEscape(`\x`, r, 2))
		case r < 0x7f:
			b.WriteRune(r)
		case pydata.IsPrintable(r):
			b.WriteRune(r)
		case r <= 0xff:
			b.WriteString(hexEscape(`\x`, r, 2))
		case r <= 0xffff:
			b.WriteString(hexEscape(`\u`, r, 4))
		default:
			b.WriteString(hexEscape(`\U`, r, 8))
		}
	}
	b.WriteByte(quote)
	return b.String()
}

func hexEscape(prefix string, r rune, digits int) string {
	h := strconv.FormatInt(int64(r), 16)
	for len(h) < digits {
		h = "0" + h
	}
	return prefix + h
}

// ReprStrList renders a Python list of strings the way repr() does.
func ReprStrList(items []string) string {
	parts := make([]string, len(items))
	for i, s := range items {
		parts[i] = Repr(s)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
