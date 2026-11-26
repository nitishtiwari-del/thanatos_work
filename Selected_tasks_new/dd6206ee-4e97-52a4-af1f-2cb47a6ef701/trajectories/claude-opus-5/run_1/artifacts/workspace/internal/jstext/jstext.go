// Package jstext holds string helpers whose behaviour the original servers inherited from
// JavaScript, such as String.prototype.localeCompare ordering.
package jstext

import (
	"strings"
	"unicode"
)

// LocaleCompare orders two strings the way String.prototype.localeCompare does for the
// default locale: case-insensitively first, with the lower-case form before the upper-case
// one when the letters are otherwise equal.
func LocaleCompare(a, b string) int {
	la, lb := strings.ToLower(a), strings.ToLower(b)
	if la != lb {
		if la < lb {
			return -1
		}
		return 1
	}
	if a == b {
		return 0
	}
	ra, rb := []rune(a), []rune(b)
	for i := 0; i < len(ra) && i < len(rb); i++ {
		if ra[i] == rb[i] {
			continue
		}
		aLower := unicode.IsLower(ra[i])
		bLower := unicode.IsLower(rb[i])
		if aLower != bLower {
			if aLower {
				return -1
			}
			return 1
		}
		if ra[i] < rb[i] {
			return -1
		}
		return 1
	}
	switch {
	case len(ra) < len(rb):
		return -1
	case len(ra) > len(rb):
		return 1
	default:
		return 0
	}
}

// TrimEnd removes trailing white space the way String.prototype.trimEnd does.
func TrimEnd(s string) string {
	return strings.TrimRightFunc(s, unicode.IsSpace)
}
