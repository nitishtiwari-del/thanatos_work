package jinja

import "unicode"

// strIsLower implements str.islower: at least one cased character and
// all cased characters are lowercase.
func strIsLower(s string) bool {
	cased := false
	for _, r := range s {
		if isCasedRune(r) {
			cased = true
			if !unicode.IsLower(r) {
				return false
			}
		}
	}
	return cased
}

// strIsUpper implements str.isupper.
func strIsUpper(s string) bool {
	cased := false
	for _, r := range s {
		if isCasedRune(r) {
			cased = true
			if !unicode.IsUpper(r) {
				return false
			}
		}
	}
	return cased
}

// isCasedRune reports whether the category is Lower, Upper or Title.
func isCasedRune(r rune) bool {
	return unicode.Is(unicode.Lower, r) || unicode.Is(unicode.Upper, r) ||
		unicode.Is(unicode.Lt, r)
}

// strIsAlpha implements str.isalpha.
func strIsAlpha(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

// strIsDigit implements str.isdigit.
func strIsDigit(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !isDigitRune(r) {
			return false
		}
	}
	return true
}

// strIsDecimal implements str.isdecimal: Unicode category Nd only.
func strIsDecimal(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.Is(unicode.Nd, r) {
			return false
		}
	}
	return true
}

// strIsNumeric implements str.isnumeric.
func strIsNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !isNumericRune(r) {
			return false
		}
	}
	return true
}

func isNumericRune(r rune) bool {
	return unicode.Is(unicode.Nd, r) || unicode.Is(unicode.Nl, r) || unicode.Is(unicode.No, r)
}

// strIsSpace implements str.isspace: the whitespace set Python uses.
func strIsSpace(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !isPySpaceRune(r) {
			return false
		}
	}
	return true
}

func isPySpaceRune(r rune) bool {
	if r < 0x80 {
		return isPySpace(r)
	}
	return unicode.Is(unicode.Zs, r) || r == 0x1c || r == 0x1d || r == 0x1e || r == 0x1f ||
		r == 0x85 || r == 0xa0
}

// strIsTitle implements str.istitle.
func strIsTitle(s string) bool {
	if s == "" {
		return false
	}
	cased := false
	prevCased := false
	for _, r := range s {
		if isCasedRune(r) {
			cased = true
			if prevCased {
				if !unicode.IsLower(r) {
					return false
				}
			} else if !unicode.IsUpper(r) && !unicode.Is(unicode.Lt, r) {
				return false
			}
			prevCased = true
		} else {
			prevCased = false
		}
	}
	return cased
}

// strIsPrintable implements str.isprintable.
func strIsPrintable(s string) bool {
	for _, r := range s {
		if r == ' ' {
			continue
		}
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// strIsASCII implements str.isascii.
func strIsASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// strIsAlnum implements str.isalnum.
func strIsAlnum(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !isNumericRune(r) {
			return false
		}
	}
	return true
}

// strIsIdentifier implements str.isidentifier.
func strIsIdentifier(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if i == 0 {
			if !isIdentStart(r) {
				return false
			}
			continue
		}
		if !isIdentCont(r) {
			return false
		}
	}
	return true
}
