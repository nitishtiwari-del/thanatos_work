// Package jsstr implements the JavaScript string operations the original
// servers rely on: trimming, splitting lines and measuring by UTF-16 code
// units the way ECMAScript does.
package jsstr

import (
	"strings"
	"unicode"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// TrimEnd trims trailing whitespace the way JavaScript's trimEnd does.
func TrimEnd(s string) string { return strings.TrimRightFunc(s, unicode.IsSpace) }

// TrimStart trims leading whitespace the way JavaScript's trimStart does.
func TrimStart(s string) string { return strings.TrimLeftFunc(s, unicode.IsSpace) }

// Trim trims both ends the way JavaScript's trim does.
func Trim(s string) string { return strings.TrimSpace(s) }

// SplitLines splits on /\r?\n/ the way JavaScript's String.split(/\r?\n/) does.
func SplitLines(text string) []string {
	var out []string
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			end := i
			if end > start && text[end-1] == '\r' {
				end--
			}
			out = append(out, text[start:end])
			start = i + 1
		}
	}
	return append(out, text[start:])
}

// Len is s.length: the number of UTF-16 code units.
func Len(s string) int { return jsval.U16Len(s) }

// Slice is s.slice(start, end) measured in UTF-16 code units.
func Slice(s string, start, end int) string {
	u := jsval.UTF16Of(s)
	if start < 0 {
		start = 0
	}
	if end > len(u) {
		end = len(u)
	}
	if start >= end {
		return ""
	}
	return jsval.U16ToUTF8(u[start:end])
}
