// Package logfmt renders values the way the log records and error messages of
// the original library render them.
//
// Paths and patterns are arbitrary byte strings, so three renderings are
// needed: a lossy one for display, a quoted one for text, and a quoted one
// for paths, which keeps bytes that are not valid text as hexadecimal
// escapes.
package logfmt

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// replacement stands in for each byte, or maximal run of bytes, which cannot
// be decoded as text.
const replacement = '\uFFFD'

// Display renders a path for display, replacing anything which is not valid
// text with the replacement character.
func Display(path string) string {
	if utf8.ValidString(path) {
		return path
	}

	var out strings.Builder
	out.Grow(len(path))

	for i := 0; i < len(path); {
		r, size := utf8.DecodeRuneInString(path[i:])
		if r != utf8.RuneError || size > 1 {
			out.WriteString(path[i : i+size])
			i += size
			continue
		}

		out.WriteRune(replacement)
		i += invalidRun(path[i:])
	}

	return out.String()
}

// Quote renders text in quotes with the characters which need escaping
// escaped.
func Quote(text string) string {
	var out strings.Builder
	out.WriteByte('"')

	for i, r := range text {
		out.WriteString(escape(r, i == 0, false))
	}

	out.WriteByte('"')

	return out.String()
}

// QuotePath renders a path in quotes. Bytes which cannot be decoded as text
// are written as hexadecimal escapes, and a run of them is escaped one byte
// at a time rather than collapsed.
func QuotePath(path string) string {
	var out strings.Builder
	out.WriteByte('"')

	for i := 0; i < len(path); {
		r, size := utf8.DecodeRuneInString(path[i:])
		if r == utf8.RuneError && size == 1 {
			run := invalidRun(path[i:])
			for _, b := range []byte(path[i : i+run]) {
				out.WriteString(`\x`)
				out.WriteString(hex(b))
			}
			i += run
			continue
		}

		out.WriteString(escape(r, true, true))
		i += size
	}

	out.WriteByte('"')

	return out.String()
}

// QuoteOptionalPath renders a path which may be absent.
func QuoteOptionalPath(path string, present bool) string {
	if !present {
		return "None"
	}

	return "Some(" + QuotePath(path) + ")"
}

// escape renders one character as it appears inside quotes.
//
// Combining characters are only escaped at the start of quoted text, where
// they would otherwise combine with the opening quote, unless escapeAll is
// set, in which case they are always escaped. Single quotes are only escaped
// alongside them.
func escape(r rune, escapeCombining, escapeAll bool) string {
	switch r {
	case 0:
		return `\0`
	case '\t':
		return `\t`
	case '\r':
		return `\r`
	case '\n':
		return `\n`
	case '\\':
		return `\\`
	case '"':
		return `\"`
	case '\'':
		if escapeAll {
			return `\'`
		}
	}

	if escapeCombining && isCombining(r) {
		return escapeUnicode(r)
	}
	if !unicode.IsPrint(r) {
		return escapeUnicode(r)
	}

	return string(r)
}

func escapeUnicode(r rune) string {
	return `\u{` + strconv.FormatInt(int64(r), 16) + `}`
}

func isCombining(r rune) bool {
	return unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r)
}

func hex(b byte) string {
	const digits = "0123456789ABCDEF"
	return string([]byte{digits[b>>4], digits[b&0xF]})
}

// invalidRun returns the length of the run of bytes at the start of the text
// which together form the longest prefix of a valid encoding, and so are
// replaced as a single unit.
func invalidRun(text string) int {
	first := text[0]

	var length int
	var lo, hi byte = 0x80, 0xBF

	switch {
	case first >= 0xC2 && first <= 0xDF:
		length = 2
	case first == 0xE0:
		length, lo = 3, 0xA0
	case first >= 0xE1 && first <= 0xEC, first >= 0xEE && first <= 0xEF:
		length = 3
	case first == 0xED:
		length, hi = 3, 0x9F
	case first == 0xF0:
		length, lo = 4, 0x90
	case first >= 0xF1 && first <= 0xF3:
		length = 4
	case first == 0xF4:
		length, hi = 4, 0x8F
	default:
		return 1
	}

	for i := 1; i < length; i++ {
		if i >= len(text) || text[i] < lo || text[i] > hi {
			return i
		}
		lo, hi = 0x80, 0xBF
	}

	return length
}
