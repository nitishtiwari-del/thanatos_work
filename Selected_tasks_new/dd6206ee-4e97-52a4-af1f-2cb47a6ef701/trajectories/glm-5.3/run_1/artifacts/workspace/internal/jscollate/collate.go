// Package jscollate compares strings the way JavaScript's
// String.prototype.localeCompare does with Node's default locale, which is
// ICU's root collation: punctuation by its Unicode collation weight, then
// digits, then letters case-insensitively with the lowercase of a pair first.
package jscollate

// asciiOrder ranks the printable ASCII characters in ICU's root collation
// order; characters sharing a rank compare by their case-insensitive letter.
var asciiOrder = [128]int{
	' ': 0, '_': 1, '-': 2, ',': 3, ';': 4, ':': 5, '!': 6, '?': 7, '.': 8,
	'\'': 9, '"': 10, '(': 11, ')': 12, '[': 13, ']': 14, '{': 15, '}': 16,
	'@': 17, '*': 18, '/': 19, '\\': 20, '&': 21, '#': 22, '%': 23, '`': 24,
	'^': 25, '+': 26, '<': 27, '=': 28, '>': 29, '|': 30, '~': 31, '$': 32,
	'0': 33, '1': 34, '2': 35, '3': 36, '4': 37, '5': 38, '6': 39, '7': 40,
	'8': 41, '9': 42,
}

func letterRank(c rune) (int, bool) {
	switch {
	case c >= 'a' && c <= 'z':
		return 43 + int(c-'a')*2, true
	case c >= 'A' && c <= 'Z':
		return 43 + int(c-'A')*2, true
	}
	return 0, false
}

// Compare returns a negative number when a sorts before b, zero when they
// compare equal, and a positive number when a sorts after b.
func Compare(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	for i := 0; ; i++ {
		if i >= len(ra) && i >= len(rb) {
			return 0
		}
		if i >= len(ra) {
			return -1
		}
		if i >= len(rb) {
			return 1
		}
		ca, cb := ra[i], rb[i]
		if ca == cb {
			continue
		}
		pa, qa := rank(ca)
		pb, qb := rank(cb)
		if pa != pb {
			return pa - pb
		}
		if qa != qb {
			return qa - qb
		}
	}
}

// rank gives a rune's primary collation weight and, for letters, its
// case weight: lowercase sorts before uppercase.
func rank(c rune) (int, int) {
	if c < 128 {
		if r, isLetter := letterRank(c); isLetter {
			// 0 lowercase, 1 uppercase.
			if c >= 'a' {
				return r, 0
			}
			return r, 1
		}
		if r := asciiOrder[c]; r > 0 || c == ' ' {
			return r, 0
		}
		return int(c), 0
	}
	// Accented Latin letters collate with their base letter; everything else
	// keeps a primary weight past the ASCII range.
	if base, ok := latinBase(c); ok {
		if r, isLetter := letterRank(base); isLetter {
			return r, 2
		}
	}
	return 1000 + int(c), 0
}

// latinBase maps the common precomposed Latin letters to their base letter.
func latinBase(c rune) (rune, bool) {
	switch {
	case c >= 0xC0 && c <= 0xC5 || c >= 0xE0 && c <= 0xE5: // A/a with accents
		if c < 0xE0 {
			return 'A', true
		}
		return 'a', true
	case c >= 0xC8 && c <= 0xCB || c >= 0xE8 && c <= 0xEB: // E/e
		if c < 0xE8 {
			return 'E', true
		}
		return 'e', true
	case c >= 0xCC && c <= 0xCF || c >= 0xEC && c <= 0xEF: // I/i
		if c < 0xEC {
			return 'I', true
		}
		return 'i', true
	case c == 0xD1 || c == 0xF1: // N/n tilde
		if c == 0xD1 {
			return 'N', true
		}
		return 'n', true
	case c >= 0xD2 && c <= 0xD6 || c >= 0xF2 && c <= 0xF6: // O/o
		if c < 0xF2 {
			return 'O', true
		}
		return 'o', true
	case c >= 0xD9 && c <= 0xDC || c >= 0xF9 && c <= 0xFC: // U/u
		if c < 0xF9 {
			return 'U', true
		}
		return 'u', true
	case c == 0xDF:
		return 's', true
	case c == 0xE7 || c == 0xC7:
		if c == 0xC7 {
			return 'C', true
		}
		return 'c', true
	case c == 0xFF:
		return 'y', true
	}
	return 0, false
}
