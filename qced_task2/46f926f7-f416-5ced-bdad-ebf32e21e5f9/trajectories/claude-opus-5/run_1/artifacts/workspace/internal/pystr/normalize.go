package pystr

import "github.com/phfaist/pylatexenc/internal/pydata"

// Hangul syllables are decomposed and composed algorithmically, exactly as
// UAX #15 prescribes, so that they need no table entries.
const (
	hangulSBase  = 0xAC00
	hangulLBase  = 0x1100
	hangulVBase  = 0x1161
	hangulTBase  = 0x11A7
	hangulLCount = 19
	hangulVCount = 21
	hangulTCount = 28
	hangulNCount = hangulVCount * hangulTCount
	hangulSCount = hangulLCount * hangulNCount
)

func combiningClass(r rune) int {
	return int(pydata.CombiningClass[r])
}

func decomposeRune(r rune, out []rune) []rune {
	if r >= hangulSBase && r < hangulSBase+hangulSCount {
		sIndex := int(r - hangulSBase)
		l := rune(hangulLBase + sIndex/hangulNCount)
		v := rune(hangulVBase + (sIndex%hangulNCount)/hangulTCount)
		t := sIndex % hangulTCount
		out = append(out, l, v)
		if t != 0 {
			out = append(out, rune(hangulTBase+t))
		}
		return out
	}
	if d, ok := pydata.CanonicalDecomp[r]; ok {
		return append(out, d...)
	}
	return append(out, r)
}

func primaryComposite(a, b rune) (rune, bool) {
	// Hangul L + V
	lIndex := int(a - hangulLBase)
	if lIndex >= 0 && lIndex < hangulLCount {
		vIndex := int(b - hangulVBase)
		if vIndex >= 0 && vIndex < hangulVCount {
			return rune(hangulSBase + (lIndex*hangulVCount+vIndex)*hangulTCount), true
		}
	}
	// Hangul LV + T
	sIndex := int(a - hangulSBase)
	if sIndex >= 0 && sIndex < hangulSCount && sIndex%hangulTCount == 0 {
		tIndex := int(b - hangulTBase)
		if tIndex > 0 && tIndex < hangulTCount {
			return a + rune(tIndex), true
		}
	}
	c, ok := pydata.Composition[[2]rune{a, b}]
	return c, ok
}

// NFC implements unicodedata.normalize('NFC', s).
func NFC(s string) string {
	runes := []rune(s)
	if !mayNeedNormalization(runes) {
		return s
	}

	d := make([]rune, 0, len(runes)+8)
	for _, r := range runes {
		d = decomposeRune(r, d)
	}
	canonicalOrder(d)
	return string(compose(d))
}

// mayNeedNormalization is a quick check that lets strings made exclusively of
// code points below U+00C0 through untouched.  No such code point has a
// canonical decomposition or a non-zero combining class, and none of them can
// be the second element of a composition pair (the lowest one is U+0300), so
// normalisation would leave the string unchanged.
func mayNeedNormalization(runes []rune) bool {
	for _, r := range runes {
		if r >= 0x00C0 {
			return true
		}
	}
	return false
}

func canonicalOrder(d []rune) {
	for i := 1; i < len(d); i++ {
		cc := combiningClass(d[i])
		if cc == 0 {
			continue
		}
		j := i
		for j > 0 {
			prev := combiningClass(d[j-1])
			if prev == 0 || prev <= cc {
				break
			}
			d[j-1], d[j] = d[j], d[j-1]
			j--
		}
	}
}

func compose(d []rune) []rune {
	if len(d) == 0 {
		return d
	}
	out := make([]rune, 1, len(d))
	out[0] = d[0]
	starterPos := 0
	lastClass := combiningClass(d[0])
	if lastClass != 0 {
		lastClass = 256
	}
	for i := 1; i < len(d); i++ {
		ch := d[i]
		chClass := combiningClass(ch)
		if lastClass < chClass || lastClass == 0 {
			if composite, ok := primaryComposite(out[starterPos], ch); ok {
				out[starterPos] = composite
				continue
			}
		}
		if chClass == 0 {
			starterPos = len(out)
		}
		lastClass = chClass
		out = append(out, ch)
	}
	return out
}
