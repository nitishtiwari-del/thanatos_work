package evaluator

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

// This file renders values the way the original implementation renders them in its log
// records, which use the display and debug formats of the original language.

// debugStr renders a string as the original language renders a string literal, escaping
// backslashes, quotes, and characters which are not printable.
func debugStr(s string) string {
	var out []byte
	out = append(out, '"')
	for _, char := range s {
		out = appendDebugEscape(out, char)
	}
	return string(append(out, '"'))
}

// debugPath renders a path as the original language renders a path, escaping the string
// and writing invalid UTF-8 as hexadecimal escapes.
func debugPath(path string) string {
	var out []byte
	out = append(out, '"')
	for i := 0; i < len(path); {
		char, size := utf8.DecodeRuneInString(path[i:])
		if char == utf8.RuneError && size == 1 {
			out = append(out, fmt.Sprintf("\\x%02X", path[i])...)
			i++
			continue
		}
		i += size
		for _, c := range string(char) {
			out = appendDebugEscape(out, c)
		}
	}
	return string(append(out, '"'))
}

// appendDebugEscape appends the escaped form of a character, as the debug format of the
// original implementation does for string literals.
func appendDebugEscape(out []byte, char rune) []byte {
	switch char {
	case 0:
		return append(out, `\0`...)
	case '\t':
		return append(out, `\t`...)
	case '\r':
		return append(out, `\r`...)
	case '\n':
		return append(out, `\n`...)
	case '\\':
		return append(out, `\\`...)
	case '"':
		return append(out, `\"`...)
	}
	if !isDebugPrintable(char) || isGraphemeExtended(char) {
		return append(out, []byte(escapeDebugUnicode(char))...)
	}
	return utf8.AppendRune(out, char)
}

// escapeDebugUnicode renders a character as the hexadecimal escape of the original
// implementation's debug format.
func escapeDebugUnicode(char rune) string {
	return fmt.Sprintf(`\u{%x}`, char)
}

// isDebugPrintable reports whether the character is printable, as the original
// implementation defines it: everything except the Unicode control, format, surrogate, private use,
// unassigned, line and paragraph separator, and space separator categories, with the
// exception of the space itself.
func isDebugPrintable(char rune) bool {
	if char == ' ' {
		return true
	}
	if unicode.Is(unicode.Zs, char) {
		return false
	}
	return unicode.IsPrint(char)
}

// isGraphemeExtended reports whether the character extends the grapheme cluster of the
// previous character, as such characters are escaped even though they are printable.
func isGraphemeExtended(char rune) bool {
	return unicode.In(char, unicode.Mn, unicode.Me)
}

// debugPathOption renders an optional path as the original language renders it.
func debugPathOption(path string, present bool) string {
	if !present {
		return "None"
	}
	return "Some(" + debugPath(path) + ")"
}

// displayPath renders a path the way the original language displays it, replacing each
// maximal invalid UTF-8 sequence with the replacement character.
func displayPath(path string) string {
	if utf8.ValidString(path) {
		return path
	}
	var out []byte
	for i := 0; i < len(path); {
		char, size := utf8.DecodeRuneInString(path[i:])
		if char == utf8.RuneError && size == 1 {
			end := i
			for end < len(path) {
				next, nextSize := utf8.DecodeRuneInString(path[end:])
				if next == utf8.RuneError && nextSize == 1 {
					end++
					continue
				}
				break
			}
			out = utf8.AppendRune(out, utf8.RuneError)
			i = end
			continue
		}
		out = utf8.AppendRune(out, char)
		i += size
	}
	return string(out)
}
