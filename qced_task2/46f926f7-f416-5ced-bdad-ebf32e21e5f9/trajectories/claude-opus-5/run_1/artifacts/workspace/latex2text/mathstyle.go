package latex2text

import "strings"

// See the Unicode chart of mathematical alphanumeric symbols,
// https://unicode.org/charts/PDF/U1D400.pdf
var fmtMathStyleOffsets = map[string][2]rune{
	"bold":             {0x1D400, 0x1D41A},
	"italic":           {0x1D434, 0x1D44E},
	"bold-italic":      {0x1D468, 0x1D482},
	"script":           {0x1D49C, 0x1D4B6},
	"bold-script":      {0x1D4D0, 0x1D4EA},
	"fraktur":          {0x1D504, 0x1D51E},
	"doublestruck":     {0x1D538, 0x1D552},
	"bold-fraktur":     {0x1D56C, 0x1D586},
	"sans":             {0x1D5A0, 0x1D5BA},
	"sans-bold":        {0x1D5D4, 0x1D5EE},
	"sans-italic":      {0x1D608, 0x1D622},
	"sans-bold-italic": {0x1D63C, 0x1D656},
	"monospace":        {0x1D670, 0x1D68A},
}

// Some symbols were allocated earlier code points, which leaves "holes" in the
// chart above.
var fmtMathStyleExceptions = map[string]map[rune]rune{
	"italic": {
		'h': 0x210E, // PLANCK CONSTANT
	},
	"script": {
		'B': 0x212C,
		'E': 0x2130,
		'F': 0x2131,
		'H': 0x210B,
		'I': 0x2110,
		'L': 0x2112,
		'M': 0x2133,
		'R': 0x211B,
		'e': 0x212F,
		'g': 0x210A,
		'o': 0x2134,
	},
	"fraktur": {
		'C': 0x212D,
		'H': 0x210C,
		'I': 0x2111,
		'R': 0x211C,
		'Z': 0x2128,
	},
	"doublestruck": {
		'C': 0x2102,
		'H': 0x210D,
		'N': 0x2115,
		'P': 0x2119,
		'Q': 0x211A,
		'R': 0x211D,
		'Z': 0x2124,
	},
}

func fmtMathStyleChar(c rune, style string) rune {
	if ex, ok := fmtMathStyleExceptions[style]; ok {
		if z, ok := ex[c]; ok {
			return z
		}
	}

	offsets, ok := fmtMathStyleOffsets[style]
	if !ok {
		offsets = [2]rune{'A', 'a'}
	}

	if c >= 'A' && c <= 'Z' {
		return offsets[0] + c - 'A'
	}
	if c >= 'a' && c <= 'z' {
		return offsets[1] + c - 'a'
	}

	// We do not know how to handle this character.
	return c
}

// FmtMathTextStyle returns the text with its letters replaced by the Unicode
// mathematical alphanumeric symbols of the given style.
//
// The style must be one of "bold", "italic", "bold-italic", "script",
// "bold-script", "fraktur", "doublestruck", "bold-fraktur", "sans",
// "sans-bold", "sans-italic", "sans-bold-italic" or "monospace".
func FmtMathTextStyle(text, style string) string {
	var b strings.Builder
	for _, c := range text {
		b.WriteRune(fmtMathStyleChar(c, style))
	}
	return b.String()
}
