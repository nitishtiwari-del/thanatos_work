package jinja

import (
	"strings"
	"unicode"
)

// Special full case mappings from Unicode's SpecialCasing.txt that
// differ from the simple one-to-one mappings, plus the titlecase
// mappings that differ from uppercase.

type runeMapping struct {
	lo rune
	to string
}

// upperSpecial holds the unconditional full uppercase mappings.
var upperSpecial = []runeMapping{
	{0x00df, "SS"}, {0x0149, "ʼN"}, {0x01f0, "J̌"},
	{0x0390, "Ϊ́"}, {0x03b0, "Ϋ́"},
	{0x0587, "Եւ"},
	{0x1e96, "Η̈"}, {0x1e97, "Ω̈"}, {0x1e98, "Ω͂"}, {0x1e99, "Ϊ͂"},
	{0x1e9a, "Ἄ"},
	{0x1f50, "Υ̓"}, {0x1f52, "Υ̓̀"}, {0x1f54, "Υ̓́"}, {0x1f56, "Υ̓͂"},
	{0x1f80, "ᾈ"}, {0x1f81, "ᾊ"}, {0x1f82, "ᾌ"}, {0x1f83, "ᾎ"},
	{0x1f84, "ᾘ"}, {0x1f85, "ᾚ"}, {0x1f86, "ᾜ"}, {0x1f87, "ᾞ"},
	{0x1f88, "ᾈ"}, {0x1f89, "ᾊ"}, {0x1f8a, "ᾌ"}, {0x1f8b, "ᾎ"},
	{0x1f8c, "ᾘ"}, {0x1f8d, "ᾚ"}, {0x1f8e, "ᾜ"}, {0x1f8f, "ᾞ"},
	{0x1f90, "ᾐ"}, {0x1f91, "ᾒ"}, {0x1f92, "ᾔ"}, {0x1f93, "ᾖ"},
	{0x1f94, "ᾠ"}, {0x1f95, "ᾢ"}, {0x1f96, "ᾤ"}, {0x1f97, "ᾦ"},
	{0x1f98, "ᾐ"}, {0x1f99, "ᾒ"}, {0x1f9a, "ᾔ"}, {0x1f9b, "ᾖ"},
	{0x1f9c, "ᾠ"}, {0x1f9d, "ᾢ"}, {0x1f9e, "ᾤ"}, {0x1f9f, "ᾦ"},
	{0x1fa0, "ᾨ"}, {0x1fa1, "ᾪ"}, {0x1fa2, "ᾬ"}, {0x1fa3, "ᾮ"},
	{0x1fa4, "ᾨ"}, {0x1fa5, "ᾪ"}, {0x1fa6, "ᾬ"}, {0x1fa7, "ᾮ"},
	{0x1fa8, "Ἶͅ"}, {0x1fa9, "Ἲͅ"}, {0x1faa, "Ὴͅ"}, {0x1fab, "Ὶͅ"},
	{0x1fac, "Ὺͅ"}, {0x1fad, "Ῥͅ"}, {0x1fae, "Ὸͅ"}, {0x1faf, "Ὼͅ"},
	{0x1fb2, "Ὰͅ"}, {0x1fb3, "Ὰͅ"}, {0x1fb4, "Άͅ"},
	{0x1fb6, "Ϊ͂"}, {0x1fb7, "Ϊ͂ͅ"},
	{0x1fc2, "Ὴͅ"}, {0x1fc3, "Ὴͅ"}, {0x1fc4, "Ήͅ"},
	{0x1fc6, "Ϋ͂"}, {0x1fc7, "Ϋ͂ͅ"},
	{0x1fd2, "Ϊ̀"}, {0x1fd3, "Ϊ́"},
	{0x1fd6, "Ϊ͂"}, {0x1fd7, "Ϊ͂́"},
	{0x1fe2, "Ϋ̀"}, {0x1fe3, "Ϋ́"},
	{0x1fe4, "Ρ̓"}, {0x1fe6, "Ϋ͂"}, {0x1fe7, "Ϋ͂́"},
	{0x1ff2, "Ὼͅ"}, {0x1ff3, "Ὼͅ"}, {0x1ff4, "Ώͅ"},
	{0x1ff6, "Ϋ͂"}, {0x1ff7, "Ϋ͂ͅ"},
	{0xfb00, "FF"}, {0xfb01, "FI"}, {0xfb02, "FL"}, {0xfb03, "FFI"},
	{0xfb04, "FFL"}, {0xfb05, "ST"}, {0xfb06, "ST"},
	{0x0587, "Եւ"},
	{0x0149, "ʼN"},
}

// lowerSpecial holds the unconditional full lowercase mappings.
var lowerSpecial = []runeMapping{
	{0x0130, "i̇"},
}

// foldSpecial holds the full case folding mappings that differ from
// simple lowercase.
var foldSpecial = []runeMapping{
	{0x00df, "ss"}, {0x0130, "i̇"},
	{0x0149, "ʼn"}, {0x01f0, "ǰ"},
	{0x0390, "ΐ"}, {0x03b0, "ΰ"},
	{0x0587, "եւ"},
	{0x1e96, "ẖ"}, {0x1e97, "ẗ"}, {0x1e98, "ẘ"}, {0x1e99, "ẙ"}, {0x1e9a, "ẚ"},
	{0x1f50, "ὐ"}, {0x1f52, "ὒ"}, {0x1f54, "ὔ"}, {0x1f56, "ὖ"},
	{0x1f80, "ᾀ"}, {0x1f81, "ᾂ"}, {0x1f82, "ᾄ"}, {0x1f83, "ᾆ"},
	{0x1f84, "ᾐ"}, {0x1f85, "ᾒ"}, {0x1f86, "ᾔ"}, {0x1f87, "ᾖ"},
	{0x1f88, "ᾀ"}, {0x1f89, "ᾂ"}, {0x1f8a, "ᾄ"}, {0x1f8b, "ᾆ"},
	{0x1f8c, "ᾐ"}, {0x1f8d, "ᾒ"}, {0x1f8e, "ᾔ"}, {0x1f8f, "ᾖ"},
	{0x1f90, "ᾐ"}, {0x1f91, "ᾒ"}, {0x1f92, "ᾔ"}, {0x1f93, "ᾖ"},
	{0x1f94, "ᾠ"}, {0x1f95, "ᾢ"}, {0x1f96, "ᾤ"}, {0x1f97, "ᾦ"},
	{0x1f98, "ᾐ"}, {0x1f99, "ᾒ"}, {0x1f9a, "ᾔ"}, {0x1f9b, "ᾖ"},
	{0x1f9c, "ᾠ"}, {0x1f9d, "ᾢ"}, {0x1f9e, "ᾤ"}, {0x1f9f, "ᾦ"},
	{0x1fa0, "ᾠ"}, {0x1fa1, "ᾢ"}, {0x1fa2, "ᾤ"}, {0x1fa3, "ᾦ"},
	{0x1fa4, "ᾠ"}, {0x1fa5, "ᾢ"}, {0x1fa6, "ᾤ"}, {0x1fa7, "ᾦ"},
	{0x1fa8, "ᾆ"}, {0x1fa9, "ἲͅ"}, {0x1faa, "ῇ"}, {0x1fab, "ῒͅ"},
	{0x1fac, "ῢͅ"}, {0x1fad, "ῤͅ"}, {0x1fae, "Ὸͅ"}, {0x1faf, "Ὼͅ"},
	{0x1fb2, "ᾲ"}, {0x1fb3, "ᾳ"}, {0x1fb4, "ᾴ"}, {0x1fb6, "ῗ"},
	{0x1fb7, "ῗͅ"},
	{0x1fbc, "αι"},
	{0x1fc2, "ῂ"}, {0x1fc3, "ῃ"}, {0x1fc4, "ῄ"}, {0x1fc6, "ῧ"},
	{0x1fc7, "ῧͅ"},
	{0x1fcc, "ηι"},
	{0x1fd2, "ῒ"}, {0x1fd3, "ΐ"}, {0x1fd6, "ῗ"}, {0x1fd7, "ῗ́"},
	{0x1fe2, "ῢ"}, {0x1fe3, "ΰ"}, {0x1fe4, "ῤ"}, {0x1fe6, "ῧ"},
	{0x1fe7, "ῧ́"},
	{0x1ff2, "ῲ"}, {0x1ff3, "ῳ"}, {0x1ff4, "ῴ"}, {0x1ff6, "ῶ"},
	{0x1ff7, "ῷ"},
	{0x1ffc, "ωι"},
	{0xfb00, "ff"}, {0xfb01, "fi"}, {0xfb02, "fl"}, {0xfb03, "ffi"},
	{0xfb04, "ffl"}, {0xfb05, "st"}, {0xfb06, "st"},
	{0x0587, "եւ"},
	{0x1e9e, "ss"},
}

// titleSpecial holds the titlecase mappings that differ from uppercase.
var titleSpecial = []runeMapping{
	{0x01c4, "ǅ"}, {0x01c5, "ǅ"}, {0x01c6, "ǅ"},
	{0x01c7, "ǈ"}, {0x01c8, "ǈ"}, {0x01c9, "ǈ"},
	{0x01ca, "ǋ"}, {0x01cb, "ǋ"}, {0x01cc, "ǋ"},
	{0x01f1, "ǲ"}, {0x01f2, "ǲ"}, {0x01f3, "ǲ"},
	{0x1f80, "ᾈ"}, {0x1f81, "ᾊ"}, {0x1f82, "ᾌ"}, {0x1f83, "ᾎ"},
	{0x1f88, "ᾈ"}, {0x1f89, "ᾊ"}, {0x1f8a, "ᾌ"}, {0x1f8b, "ᾎ"},
	{0x1f98, "ᾘ"}, {0x1f99, "ᾚ"}, {0x1f9a, "ᾜ"}, {0x1f9b, "ᾞ"},
	{0x1fa8, "ᾨ"}, {0x1fa9, "ᾪ"}, {0x1faa, "ᾬ"}, {0x1fab, "ᾮ"},
	{0x1fb8, "Ἀ"}, {0x1fb9, "Ἁ"}, {0x1fbc, "ᾈ"},
	{0x1fc8, "Ἐ"}, {0x1fc9, "Ἑ"}, {0x1fca, "Ἠ"}, {0x1fcb, "Ἡ"},
	{0x1fcc, "ᾘ"},
	{0x1fd8, "Ἰ"}, {0x1fd9, "Ἱ"},
	{0x1fe8, "Ὑ"}, {0x1fe9, "Ὑ"}, {0x1fea, "Ὡ"}, {0x1feb, "Ὡ"},
	{0x1fec, "Ῥ"},
	{0x1ff8, "Ὀ"}, {0x1ff9, "Ὁ"}, {0x1ffa, "Ὠ"}, {0x1ffb, "Ὡ"},
	{0x1ffc, "ᾨ"},
}

func findMapping(table []runeMapping, r rune) (string, bool) {
	lo, hi := 0, len(table)
	for lo < hi {
		mid := (lo + hi) / 2
		if table[mid].lo == r {
			return table[mid].to, true
		}
		if table[mid].lo < r {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return "", false
}

// pyUpperRune returns the full uppercase mapping of one rune.
func pyUpperRune(c rune) string {
	if s, ok := findMapping(upperSpecial, c); ok {
		return s
	}
	return string(unicode.ToUpper(c))
}

// pyLowerRune returns the full lowercase mapping of one rune.
func pyLowerRune(c rune) string {
	if s, ok := findMapping(lowerSpecial, c); ok {
		return s
	}
	return string(unicode.ToLower(c))
}

func pyUpper(s string) string {
	var b strings.Builder
	for _, c := range s {
		b.WriteString(pyUpperRune(c))
	}
	return b.String()
}

func pyLower(s string) string {
	var b strings.Builder
	for _, c := range s {
		b.WriteString(pyLowerRune(c))
	}
	return b.String()
}

func pyCasefold(s string) string {
	var b strings.Builder
	for _, c := range s {
		if s2, ok := findMapping(foldSpecial, c); ok {
			b.WriteString(s2)
			continue
		}
		b.WriteRune(unicode.ToLower(c))
	}
	return b.String()
}

// pyCapitalize uppercases the first character and lowercases the rest.
func pyCapitalize(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return pyUpper(string(r[0])) + pyLower(string(r[1:]))
}

// pyTitle implements str.title().
func pyTitle(s string) string {
	var b strings.Builder
	prevCased := false
	for _, c := range s {
		if prevCased {
			b.WriteString(pyLowerRune(c))
		} else {
			if t, ok := findMapping(titleSpecial, c); ok {
				b.WriteString(t)
			} else {
				b.WriteString(pyUpperRune(c))
			}
		}
		prevCased = unicode.IsUpper(c) || unicode.IsLower(c) || unicode.IsTitle(c)
	}
	return b.String()
}

// stripTags mirrors Markup.striptags.
func stripTags(s string) string {
	// remove comments and everything between < and >
	var b strings.Builder
	inTag := false
	for _, c := range s {
		switch {
		case c == '<':
			inTag = true
		case c == '>':
			inTag = false
		case !inTag:
			b.WriteRune(c)
		}
	}
	return strings.Join(strings.Fields(strings.TrimSpace(b.String())), " ")
}
