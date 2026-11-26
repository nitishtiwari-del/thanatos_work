package jsval

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// DecodeUTF8 converts bytes to UTF-16 code units using WHATWG "replacement"
// semantics, matching how Node decodes a file read as UTF-8: each maximal
// invalid subsequence becomes one U+FFFD. Surrogates never appear in the result.
func DecodeUTF8(b []byte) []uint16 {
	out := make([]uint16, 0, len(b))
	for i := 0; i < len(b); {
		r, size := decodeRune(b[i:])
		if r <= 0xFFFF {
			out = append(out, uint16(r))
		} else {
			r1, r2 := utf16.EncodeRune(r)
			out = append(out, uint16(r1), uint16(r2))
		}
		i += size
	}
	return out
}

// decodeRune decodes one UTF-8 sequence strictly, returning U+FFFD and the
// length of the maximal invalid subsequence when the bytes are not well formed.
func decodeRune(b []byte) (r rune, size int) {
	c := b[0]
	if c < 0x80 {
		return rune(c), 1
	}
	var n int
	var min rune
	switch {
	case c&0xE0 == 0xC0:
		n, min = 2, 0x80
	case c&0xF0 == 0xE0:
		n, min = 3, 0x800
	case c&0xF8 == 0xF0:
		n, min = 4, 0x10000
	default:
		return 0xFFFD, 1
	}
	if len(b) < n {
		return 0xFFFD, 1
	}
	r = rune(c & (0xFF >> uint(n+1)))
	for i := 1; i < n; i++ {
		if b[i]&0xC0 != 0x80 {
			return 0xFFFD, i
		}
		r = r<<6 | rune(b[i]&0x3F)
	}
	if r < min || (r >= 0xD800 && r <= 0xDFFF) || r > 0x10FFFF {
		return 0xFFFD, 1
	}
	return r, n
}

// decodeWTF8 decodes one sequence of a string that may hold WTF-8, so a lone
// surrogate is returned as itself instead of being replaced.
func decodeWTF8(b []byte) (r rune, size int) {
	r, size = decodeRune(b)
	if r == 0xFFFD {
		if n := wtf8Len(b); n > 0 {
			r = rune(b[0]&0x0F)<<12 | rune(b[1]&0x3F)<<6 | rune(b[2]&0x3F)
			size = n
		}
	}
	return r, size
}

// wtf8Len returns the sequence length when b starts with a well-formed 3-byte
// surrogate sequence, else 0.
func wtf8Len(b []byte) int {
	if len(b) < 3 || b[0]&0xF0 != 0xE0 || b[1]&0xC0 != 0x80 || b[2]&0xC0 != 0x80 {
		return 0
	}
	r := rune(b[0]&0x0F)<<12 | rune(b[1]&0x3F)<<6 | rune(b[2]&0x3F)
	if r < 0xD800 || r > 0xDFFF {
		return 0
	}
	return 3
}

// U16ToUTF8 converts UTF-16 code units to a Go string. Lone surrogates are kept
// as WTF-8 so that JavaScript semantics (lengths, positions, re-parsing) can be
// reproduced; use CleanUTF8 when writing to output.
func U16ToUTF8(u []uint16) string {
	var sb strings.Builder
	sb.Grow(len(u))
	for i := 0; i < len(u); i++ {
		c := u[i]
		switch {
		case c < 0x80:
			sb.WriteByte(byte(c))
		case c < 0x800:
			sb.WriteByte(byte(0xC0 | c>>6))
			sb.WriteByte(byte(0x80 | c&0x3F))
		case c >= 0xD800 && c <= 0xDBFF && i+1 < len(u) && u[i+1] >= 0xDC00 && u[i+1] <= 0xDFFF:
			sb.WriteRune(utf16.DecodeRune(rune(c), rune(u[i+1])))
			i++
		default:
			// WTF-8: encode the lone surrogate as its own sequence.
			sb.WriteString(wtf8Encode(rune(c)))
		}
	}
	return sb.String()
}

// wtf8Encode encodes a code point (which may be a lone surrogate) in WTF-8.
func wtf8Encode(r rune) string {
	switch {
	case r < 0x80:
		return string(r)
	case r < 0x800:
		return string([]byte{byte(0xC0 | r>>6), byte(0x80 | r&0x3F)})
	case r < 0x10000:
		return string([]byte{byte(0xE0 | r>>12), byte(0x80 | (r>>6)&0x3F), byte(0x80 | r&0x3F)})
	default:
		return string([]byte{byte(0xF0 | r>>18), byte(0x80 | (r>>12)&0x3F), byte(0x80 | (r>>6)&0x3F), byte(0x80 | r&0x3F)})
	}
}

// CleanUTF8 replaces WTF-8 encoded lone surrogates with U+FFFD, matching the
// bytes Node writes to stdout for a string holding a lone surrogate.
func CleanUTF8(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for i := 0; i < len(s); {
		c := s[i]
		if c < 0x80 {
			sb.WriteByte(c)
			i++
			continue
		}
		r, size := decodeWTF8([]byte(s[i:]))
		if r >= 0xD800 && r <= 0xDFFF {
			sb.WriteRune(0xFFFD)
		} else {
			sb.WriteString(s[i : i+size])
		}
		i += size
	}
	return sb.String()
}

// UTF16Of converts a Go string (possibly WTF-8) to UTF-16 code units.
func UTF16Of(s string) []uint16 {
	out := make([]uint16, 0, len(s))
	for i := 0; i < len(s); {
		r, size := decodeWTF8([]byte(s[i:]))
		if r <= 0xFFFF {
			out = append(out, uint16(r))
		} else {
			r1, r2 := utf16.EncodeRune(r)
			out = append(out, uint16(r1), uint16(r2))
		}
		i += size
	}
	return out
}

// U16Len returns the length of s in UTF-16 code units, which is what JavaScript
// string .length reports.
func U16Len(s string) int {
	n := 0
	for i := 0; i < len(s); {
		_, size := decodeWTF8([]byte(s[i:]))
		if size == 4 {
			n += 2
		} else {
			n++
		}
		i += size
	}
	return n
}

// UTF8Len returns the number of bytes Buffer.byteLength would report for s.
func UTF8Len(s string) int { return len(CleanUTF8(s)) }

// ValidUTF8 reports whether s is valid UTF-8 with no lone surrogates.
func ValidUTF8(s string) bool {
	for i := 0; i < len(s); {
		r, size := decodeWTF8([]byte(s[i:]))
		if r >= 0xD800 && r <= 0xDFFF {
			return false
		}
		i += size
	}
	return utf8.ValidString(s)
}
