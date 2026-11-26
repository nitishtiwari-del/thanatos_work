package markdown2

import (
	"strconv"
	"strings"
)

// latinDecomposition maps the precomposed Latin letters of the Latin-1
// Supplement and Latin Extended-A blocks to their NFKD base letter. Combining
// marks are dropped by the caller's slug filter, so only the base is needed.
var latinDecomposition = map[rune]string{
	0xC0: "A", 0xC1: "A", 0xC2: "A", 0xC3: "A", 0xC4: "A", 0xC5: "A", 0xC7: "C",
	0xC8: "E", 0xC9: "E", 0xCA: "E", 0xCB: "E", 0xCC: "I", 0xCD: "I", 0xCE: "I",
	0xCF: "I", 0xD1: "N", 0xD2: "O", 0xD3: "O", 0xD4: "O", 0xD5: "O", 0xD6: "O",
	0xD9: "U", 0xDA: "U", 0xDB: "U", 0xDC: "U", 0xDD: "Y",
	0xE0: "a", 0xE1: "a", 0xE2: "a", 0xE3: "a", 0xE4: "a", 0xE5: "a", 0xE7: "c",
	0xE8: "e", 0xE9: "e", 0xEA: "e", 0xEB: "e", 0xEC: "i", 0xED: "i", 0xEE: "i",
	0xEF: "i", 0xF1: "n", 0xF2: "o", 0xF3: "o", 0xF4: "o", 0xF5: "o", 0xF6: "o",
	0xF9: "u", 0xFA: "u", 0xFB: "u", 0xFC: "u", 0xFD: "y", 0xFF: "y",
	0x100: "A", 0x101: "a", 0x102: "A", 0x103: "a", 0x104: "A", 0x105: "a",
	0x106: "C", 0x107: "c", 0x108: "C", 0x109: "c", 0x10A: "C", 0x10B: "c",
	0x10C: "C", 0x10D: "c", 0x10E: "D", 0x10F: "d",
	0x112: "E", 0x113: "e", 0x114: "E", 0x115: "e", 0x116: "E", 0x117: "e",
	0x118: "E", 0x119: "e", 0x11A: "E", 0x11B: "e", 0x11C: "G", 0x11D: "g",
	0x11E: "G", 0x11F: "g", 0x120: "G", 0x121: "g", 0x122: "G", 0x123: "g",
	0x124: "H", 0x125: "h", 0x128: "I", 0x129: "i", 0x12A: "I", 0x12B: "i",
	0x12C: "I", 0x12D: "i", 0x12E: "I", 0x12F: "i", 0x130: "I",
	0x134: "J", 0x135: "j", 0x136: "K", 0x137: "k", 0x139: "L", 0x13A: "l",
	0x13B: "L", 0x13C: "l", 0x13D: "L", 0x13E: "l",
	0x143: "N", 0x144: "n", 0x145: "N", 0x146: "n", 0x147: "N", 0x148: "n",
	0x14C: "O", 0x14D: "o", 0x14E: "O", 0x14F: "o", 0x150: "O", 0x151: "o",
	0x154: "R", 0x155: "r", 0x156: "R", 0x157: "r", 0x158: "R", 0x159: "r",
	0x15A: "S", 0x15B: "s", 0x15C: "S", 0x15D: "s", 0x15E: "S", 0x15F: "s",
	0x160: "S", 0x161: "s", 0x162: "T", 0x163: "t", 0x164: "T", 0x165: "t",
	0x168: "U", 0x169: "u", 0x16A: "U", 0x16B: "u", 0x16C: "U", 0x16D: "u",
	0x16E: "U", 0x16F: "u", 0x170: "U", 0x171: "u", 0x172: "U", 0x173: "u",
	0x174: "W", 0x175: "w", 0x176: "Y", 0x177: "y", 0x178: "Y",
	0x179: "Z", 0x17A: "z", 0x17B: "Z", 0x17C: "z", 0x17D: "Z", 0x17E: "z",
	0x1E9E: "SS", 0x2122: "TM", 0x2026: "...",
}

// normalizeNFKD applies the compatibility decomposition of the Latin letters
// that slug generation cares about, leaving other scripts untouched.
func normalizeNFKD(s string) string {
	hasDecomposable := false
	for _, r := range s {
		if _, ok := latinDecomposition[r]; ok {
			hasDecomposable = true
			break
		}
	}
	if !hasDecomposable {
		return s
	}
	var sb strings.Builder
	for _, r := range s {
		if d, ok := latinDecomposition[r]; ok {
			sb.WriteString(d)
			continue
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

// htmlEntities holds the character references that html.unescape resolves.
// Entries without a trailing semicolon are the legacy forms HTML5 still
// accepts.
var htmlEntities = map[string]string{
	"amp": "&", "AMP": "&", "lt": "<", "LT": "<", "gt": ">", "GT": ">",
	"quot": "\"", "QUOT": "\"", "apos": "'", "nbsp": "\u00a0",
	"iexcl": "\u00a1", "cent": "\u00a2", "pound": "\u00a3", "curren": "\u00a4",
	"yen": "\u00a5", "brvbar": "\u00a6", "sect": "\u00a7", "uml": "\u00a8",
	"copy": "\u00a9", "COPY": "\u00a9", "ordf": "\u00aa", "laquo": "\u00ab",
	"not": "\u00ac", "shy": "\u00ad", "reg": "\u00ae", "REG": "\u00ae",
	"macr": "\u00af", "deg": "\u00b0", "plusmn": "\u00b1", "sup2": "\u00b2",
	"sup3": "\u00b3", "acute": "\u00b4", "micro": "\u00b5", "para": "\u00b6",
	"middot": "\u00b7", "cedil": "\u00b8", "sup1": "\u00b9", "ordm": "\u00ba",
	"raquo": "\u00bb", "frac14": "\u00bc", "frac12": "\u00bd", "frac34": "\u00be",
	"iquest": "\u00bf", "times": "\u00d7", "divide": "\u00f7",
	"ndash": "\u2013", "mdash": "\u2014", "lsquo": "\u2018", "rsquo": "\u2019",
	"sbquo": "\u201a", "ldquo": "\u201c", "rdquo": "\u201d", "bdquo": "\u201e",
	"dagger": "\u2020", "Dagger": "\u2021", "bull": "\u2022", "hellip": "\u2026",
	"permil": "\u2030", "lsaquo": "\u2039", "rsaquo": "\u203a", "euro": "\u20ac",
	"trade": "\u2122", "larr": "\u2190", "uarr": "\u2191", "rarr": "\u2192",
	"darr": "\u2193", "harr": "\u2194", "hearts": "\u2665",
	"Agrave": "\u00c0", "Aacute": "\u00c1", "Acirc": "\u00c2", "Atilde": "\u00c3",
	"Auml": "\u00c4", "Aring": "\u00c5", "AElig": "\u00c6", "Ccedil": "\u00c7",
	"Egrave": "\u00c8", "Eacute": "\u00c9", "Ecirc": "\u00ca", "Euml": "\u00cb",
	"Igrave": "\u00cc", "Iacute": "\u00cd", "Icirc": "\u00ce", "Iuml": "\u00cf",
	"ETH": "\u00d0", "Ntilde": "\u00d1", "Ograve": "\u00d2", "Oacute": "\u00d3",
	"Ocirc": "\u00d4", "Otilde": "\u00d5", "Ouml": "\u00d6", "Oslash": "\u00d8",
	"Ugrave": "\u00d9", "Uacute": "\u00da", "Ucirc": "\u00db", "Uuml": "\u00dc",
	"Yacute": "\u00dd", "THORN": "\u00de", "szlig": "\u00df",
	"agrave": "\u00e0", "aacute": "\u00e1", "acirc": "\u00e2", "atilde": "\u00e3",
	"auml": "\u00e4", "aring": "\u00e5", "aelig": "\u00e6", "ccedil": "\u00e7",
	"egrave": "\u00e8", "eacute": "\u00e9", "ecirc": "\u00ea", "euml": "\u00eb",
	"igrave": "\u00ec", "iacute": "\u00ed", "icirc": "\u00ee", "iuml": "\u00ef",
	"eth": "\u00f0", "ntilde": "\u00f1", "ograve": "\u00f2", "oacute": "\u00f3",
	"ocirc": "\u00f4", "otilde": "\u00f5", "ouml": "\u00f6", "oslash": "\u00f8",
	"ugrave": "\u00f9", "uacute": "\u00fa", "ucirc": "\u00fb", "uuml": "\u00fc",
	"yacute": "\u00fd", "thorn": "\u00fe", "yuml": "\u00ff",
	"alpha": "\u03b1", "beta": "\u03b2", "gamma": "\u03b3", "delta": "\u03b4",
	"pi": "\u03c0", "sigma": "\u03c3", "omega": "\u03c9",
	"Alpha": "\u0391", "Beta": "\u0392", "Gamma": "\u0393", "Delta": "\u0394",
	"Pi": "\u03a0", "Sigma": "\u03a3", "Omega": "\u03a9",
	"ensp": "\u2002", "emsp": "\u2003", "thinsp": "\u2009",
	"zwnj": "\u200c", "zwj": "\u200d", "lrm": "\u200e", "rlm": "\u200f",
	"minus": "\u2212", "infin": "\u221e", "ne": "\u2260", "le": "\u2264",
	"ge": "\u2265", "radic": "\u221a", "sum": "\u2211", "prod": "\u220f",
}

// invalidCharrefs mirrors html's replacements for the windows-1252 range.
var invalidCharrefs = map[int]string{
	0x00: "\ufffd", 0x0d: "\r", 0x80: "\u20ac", 0x81: "\x81", 0x82: "\u201a",
	0x83: "\u0192", 0x84: "\u201e", 0x85: "\u2026", 0x86: "\u2020",
	0x87: "\u2021", 0x88: "\u02c6", 0x89: "\u2030", 0x8a: "\u0160",
	0x8b: "\u2039", 0x8c: "\u0152", 0x8d: "\x8d", 0x8e: "\u017d",
	0x8f: "\x8f", 0x90: "\x90", 0x91: "\u2018", 0x92: "\u2019",
	0x93: "\u201c", 0x94: "\u201d", 0x95: "\u2022", 0x96: "\u2013",
	0x97: "\u2014", 0x98: "\u02dc", 0x99: "\u2122", 0x9a: "\u0161",
	0x9b: "\u203a", 0x9c: "\u0153", 0x9d: "\x9d", 0x9e: "\u017e",
	0x9f: "\u0178",
}

// htmlUnescape converts character references to the characters they denote,
// like Python's html.unescape.
func htmlUnescape(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var sb strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '&' {
			sb.WriteByte(s[i])
			i++
			continue
		}
		if rest, n, ok := decodeCharref(s[i:]); ok {
			sb.WriteString(rest)
			i += n
			continue
		}
		sb.WriteByte('&')
		i++
	}
	return sb.String()
}

func decodeCharref(s string) (string, int, bool) {
	if strings.HasPrefix(s, "&#") {
		j := 2
		base := 10
		if j < len(s) && (s[j] == 'x' || s[j] == 'X') {
			base = 16
			j++
		}
		start := j
		for j < len(s) && isDigitBase(s[j], base) {
			j++
		}
		if j == start {
			return "", 0, false
		}
		num, err := strconv.ParseInt(s[start:j], base, 64)
		if err != nil {
			num = 0xFFFD
		}
		if j < len(s) && s[j] == ';' {
			j++
		}
		return charrefRune(int(num)), j, true
	}
	// Named reference: match the longest known name.
	best, bestLen := "", 0
	for n := 1; n < len(s) && n <= 33; n++ {
		c := s[n]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == ';') {
			break
		}
		name := s[1 : n+1]
		if c == ';' {
			name = s[1:n]
		}
		if v, ok := htmlEntities[name]; ok {
			best, bestLen = v, n+1
		}
		if c == ';' {
			break
		}
	}
	if bestLen == 0 {
		return "", 0, false
	}
	return best, bestLen, true
}

func isDigitBase(c byte, base int) bool {
	switch {
	case c >= '0' && c <= '9':
		return true
	case base == 16 && (c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'):
		return true
	}
	return false
}

func charrefRune(num int) string {
	if v, ok := invalidCharrefs[num]; ok {
		return v
	}
	if (num >= 0xD800 && num <= 0xDFFF) || num > 0x10FFFF {
		return "\ufffd"
	}
	return string(rune(num))
}
