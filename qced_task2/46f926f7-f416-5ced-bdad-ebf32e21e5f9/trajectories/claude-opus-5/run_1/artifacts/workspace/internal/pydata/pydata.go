// Package pydata carries the CPython 3.12 character tables that the port needs
// in order to classify and transform code points exactly like the original
// Python package does.  The tables themselves live in the generated file
// tables.go; see tools/gen_pydata.py.
package pydata

type runeRange struct {
	lo, hi rune
}

func inRanges(rs []runeRange, r rune) bool {
	lo, hi := 0, len(rs)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		switch {
		case r < rs[mid].lo:
			hi = mid - 1
		case r > rs[mid].hi:
			lo = mid + 1
		default:
			return true
		}
	}
	return false
}

// IsSpace reports whether Python's str.isspace() is true for r.
func IsSpace(r rune) bool { return inRanges(SpaceRanges, r) }

// IsAlpha reports whether Python's str.isalpha() is true for r.
func IsAlpha(r rune) bool { return inRanges(AlphaRanges, r) }

// IsWord reports whether Python's re class \w matches r.
func IsWord(r rune) bool { return inRanges(WordRanges, r) }

// IsDecimal reports whether Python's re class \d matches r.
func IsDecimal(r rune) bool { return inRanges(DecimalRanges, r) }

// IsPrintable reports whether Python's str.isprintable() is true for r.
func IsPrintable(r rune) bool { return inRanges(PrintableRanges, r) }
