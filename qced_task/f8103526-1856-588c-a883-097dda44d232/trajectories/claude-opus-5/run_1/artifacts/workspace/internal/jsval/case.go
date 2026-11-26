package jsval

import (
	"strings"
	"unicode"
)

// ToUpperJS maps a string to upper case the way String.prototype.toUpperCase
// does, which includes the characters whose upper case is longer than one
// character.
func ToUpperJS(s string) string {
	var b strings.Builder
	for _, r := range s {
		if special, ok := specialUpper[r]; ok {
			b.WriteString(special)
			continue
		}
		b.WriteRune(unicode.ToUpper(r))
	}
	return b.String()
}

// ToLowerJS maps a string to lower case the way String.prototype.toLowerCase
// does, which includes the final sigma of Greek and the characters whose
// lower case is longer than one character.
func ToLowerJS(s string) string {
	runes := []rune(s)
	var b strings.Builder
	for i, r := range runes {
		if special, ok := specialLower[r]; ok {
			b.WriteString(special)
			continue
		}
		if r == 'Σ' && isFinalSigma(runes, i) {
			b.WriteRune('ς')
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// isFinalSigma reports whether the sigma at index i ends a word, the case
// where it maps to the final form.
func isFinalSigma(runes []rune, i int) bool {
	before := false
	for j := i - 1; j >= 0; j-- {
		if isCaseIgnorable(runes[j]) {
			continue
		}
		before = isCased(runes[j])
		break
	}
	if !before {
		return false
	}
	for j := i + 1; j < len(runes); j++ {
		if isCaseIgnorable(runes[j]) {
			continue
		}
		return !isCased(runes[j])
	}
	return true
}

func isCased(r rune) bool {
	return unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r)
}

func isCaseIgnorable(r rune) bool {
	return unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) ||
		unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Lm, r) || unicode.Is(unicode.Sk, r)
}

// specialUpper and specialLower hold the unconditional case mappings that
// make a string longer, from the special casing rules of Unicode.
var (
	specialUpper = map[rune]string{
		'ß': "SS",
		'ŉ': "\u02BCN",
		'ǰ': "J\u030C",
		'ΐ': "\u0399\u0308\u0301",
		'ΰ': "\u03A5\u0308\u0301",
		'և': "\u0535\u0552",
		'ẖ': "H\u0331",
		'ẗ': "T\u0308",
		'ẘ': "W\u030A",
		'ẙ': "Y\u030A",
		'ẚ': "A\u02BE",
		'ẛ': "\u1E60",
		'ὐ': "\u03A5\u0313",
		'ὒ': "\u03A5\u0313\u0300",
		'ὔ': "\u03A5\u0313\u0301",
		'ὖ': "\u03A5\u0313\u0342",
		'ᾶ': "\u0391\u0342",
		'ῆ': "\u0397\u0342",
		'ῒ': "\u0399\u0308\u0300",
		'ῖ': "\u0399\u0342",
		'ῢ': "\u03A5\u0308\u0300",
		'ῤ': "\u03A1\u0313",
		'ῦ': "\u03A5\u0342",
		'ῶ': "\u03A9\u0342",
		'ﬀ': "FF",
		'ﬁ': "FI",
		'ﬂ': "FL",
		'ﬃ': "FFI",
		'ﬄ': "FFL",
		'ﬅ': "ST",
		'ﬆ': "ST",
		'ﬓ': "\u0544\u0546",
		'ﬔ': "\u0544\u0535",
		'ﬕ': "\u0544\u053B",
		'ﬖ': "\u054E\u0546",
		'ﬗ': "\u0544\u053D",
	}

	specialLower = map[rune]string{
		'İ': "i\u0307",
	}
)
