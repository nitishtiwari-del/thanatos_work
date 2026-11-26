// The text codecs CPython provides that Chameleon relies on.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// normaliseEncoding mirrors CPython's codec name normalisation.
func normaliseEncoding(name string) string {
	var b strings.Builder
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 'A' && c <= 'Z':
			b.WriteByte(c + 32)
		case c == '-' || c == ' ' || c == '.':
			b.WriteByte('_')
		default:
			b.WriteByte(c)
		}
	}
	s := b.String()
	for strings.Contains(s, "__") {
		s = strings.ReplaceAll(s, "__", "_")
	}
	return s
}

var codecAliases = map[string]string{
	"utf_8": "utf-8", "utf8": "utf-8", "u8": "utf-8", "utf": "utf-8",
	"utf8_ucs2": "utf-8", "utf8_ucs4": "utf-8", "cp65001": "utf-8",
	"utf_8_sig": "utf-8-sig",
	"ascii":     "ascii", "us_ascii": "ascii", "ansi_x3_4_1968": "ascii",
	"ansi_x3.4_1968": "ascii", "646": "ascii", "ibm367": "ascii",
	"iso646_us": "ascii", "iso_646_irv_1991": "ascii", "iso_ir_6": "ascii",
	"cp367":   "ascii",
	"latin_1": "latin-1", "latin1": "latin-1", "latin": "latin-1",
	"l1": "latin-1", "iso_8859_1": "latin-1", "iso8859_1": "latin-1",
	"8859": "latin-1", "cp819": "latin-1", "ibm819": "latin-1",
	"iso_8859_1_1987": "latin-1", "iso_ir_100": "latin-1",
	"latin_1_iso_8859_1": "latin-1",
	"cp1252":             "cp1252", "windows_1252": "cp1252", "1252": "cp1252",
	"utf_16": "utf-16", "utf16": "utf-16", "u16": "utf-16",
	"utf_16_le": "utf-16-le", "utf_16le": "utf-16-le", "utf16le": "utf-16-le",
	"utf_16_be": "utf-16-be", "utf_16be": "utf-16-be", "utf16be": "utf-16-be",
	"unicodelittleunmarked": "utf-16-le", "unicodebigunmarked": "utf-16-be",
	"utf_32": "utf-32", "utf32": "utf-32", "u32": "utf-32",
	"utf_32_le": "utf-32-le", "utf_32le": "utf-32-le", "utf32le": "utf-32-le",
	"utf_32_be": "utf-32-be", "utf_32be": "utf-32-be", "utf32be": "utf-32-be",
}

// LookupCodec resolves a codec name, returning the canonical name.
func LookupCodec(name string) (string, bool) {
	c, ok := codecAliases[normaliseEncoding(name)]
	return c, ok
}

// HasCodec reports whether the named codec exists.
func HasCodec(name string) bool {
	_, ok := LookupCodec(name)
	return ok
}

var cp1252High = [32]rune{
	0x20AC, 0xFFFD, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0xFFFD, 0x017D, 0xFFFD,
	0xFFFD, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0xFFFD, 0x017E, 0x0178,
}

// Decode decodes bytes using the named codec.
func Decode(data []byte, encoding, errs string) (string, error) {
	codec, ok := LookupCodec(encoding)
	if !ok {
		return "", NewExc(LookupErrorType,
			NewStr("unknown encoding: "+encoding))
	}
	switch codec {
	case "utf-8", "utf-8-sig":
		if codec == "utf-8-sig" && len(data) >= 3 &&
			data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
			data = data[3:]
		}
		return decodeUTF8(data, errs, codec)
	case "ascii":
		var b strings.Builder
		for i, c := range data {
			if c < 0x80 {
				b.WriteByte(c)
				continue
			}
			switch errs {
			case "ignore":
			case "replace":
				b.WriteRune(0xFFFD)
			default:
				return "", NewUnicodeDecodeError("ascii", data, i, i+1,
					"ordinal not in range(128)")
			}
		}
		return b.String(), nil
	case "latin-1":
		var b strings.Builder
		for _, c := range data {
			b.WriteRune(rune(c))
		}
		return b.String(), nil
	case "cp1252":
		var b strings.Builder
		for i, c := range data {
			if c < 0x80 || c >= 0xA0 {
				b.WriteRune(rune(c))
				continue
			}
			r := cp1252High[c-0x80]
			if r == 0xFFFD {
				switch errs {
				case "ignore":
					continue
				case "replace":
					b.WriteRune(0xFFFD)
					continue
				}
				return "", NewUnicodeDecodeError("charmap", data, i, i+1,
					"character maps to <undefined>")
			}
			b.WriteRune(r)
		}
		return b.String(), nil
	case "utf-16", "utf-16-le", "utf-16-be":
		return decodeUTF16(data, codec, errs)
	case "utf-32", "utf-32-le", "utf-32-be":
		return decodeUTF32(data, codec, errs)
	}
	return "", NewExc(LookupErrorType, NewStr("unknown encoding: "+encoding))
}

func decodeUTF8(data []byte, errs, name string) (string, error) {
	var b strings.Builder
	i := 0
	for i < len(data) {
		c := data[i]
		if c < 0x80 {
			b.WriteByte(c)
			i++
			continue
		}
		r, size := utf8.DecodeRune(data[i:])
		if r == utf8.RuneError && size <= 1 {
			reason, n := utf8Reason(data, i)
			switch errs {
			case "ignore":
				i += n
				continue
			case "replace":
				b.WriteRune(0xFFFD)
				i += n
				continue
			}
			return "", NewUnicodeDecodeError("utf-8", data, i, i+n, reason)
		}
		b.WriteRune(r)
		i += size
	}
	return b.String(), nil
}

func utf8Reason(data []byte, i int) (string, int) {
	c := data[i]
	switch {
	case c < 0xC2 || c > 0xF4:
		return "invalid start byte", 1
	}
	need := 1
	switch {
	case c < 0xE0:
		need = 2
	case c < 0xF0:
		need = 3
	default:
		need = 4
	}
	avail := len(data) - i
	if avail < need {
		valid := 1
		for j := i + 1; j < len(data) && isCont(data[j]); j++ {
			valid++
		}
		if valid == avail {
			return "unexpected end of data", avail
		}
		return "invalid continuation byte", valid
	}
	n := 1
	for ; n < need; n++ {
		if !isCont(data[i+n]) {
			break
		}
	}
	return "invalid continuation byte", n
}

func isCont(c byte) bool { return c&0xC0 == 0x80 }

func decodeUTF16(data []byte, codec, errs string) (string, error) {
	little := codec == "utf-16-le"
	if codec == "utf-16" {
		little = true
		if len(data) >= 2 {
			if data[0] == 0xFF && data[1] == 0xFE {
				data = data[2:]
			} else if data[0] == 0xFE && data[1] == 0xFF {
				little = false
				data = data[2:]
			}
		}
	}
	if len(data)%2 != 0 {
		if errs == "strict" {
			return "", NewUnicodeDecodeError(codec, data, len(data)-1, len(data),
				"truncated data")
		}
		data = data[:len(data)-1]
	}
	units := make([]uint16, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		if little {
			units = append(units, uint16(data[i])|uint16(data[i+1])<<8)
		} else {
			units = append(units, uint16(data[i])<<8|uint16(data[i+1]))
		}
	}
	return string(utf16.Decode(units)), nil
}

func decodeUTF32(data []byte, codec, errs string) (string, error) {
	little := codec == "utf-32-le"
	if codec == "utf-32" {
		little = true
		if len(data) >= 4 {
			if data[0] == 0xFF && data[1] == 0xFE && data[2] == 0 && data[3] == 0 {
				data = data[4:]
			} else if data[0] == 0 && data[1] == 0 && data[2] == 0xFE && data[3] == 0xFF {
				little = false
				data = data[4:]
			}
		}
	}
	if len(data)%4 != 0 {
		if errs == "strict" {
			return "", NewUnicodeDecodeError(codec, data, len(data)-len(data)%4,
				len(data), "truncated data")
		}
		data = data[:len(data)-len(data)%4]
	}
	var b strings.Builder
	for i := 0; i+3 < len(data); i += 4 {
		var v uint32
		if little {
			v = uint32(data[i]) | uint32(data[i+1])<<8 | uint32(data[i+2])<<16 | uint32(data[i+3])<<24
		} else {
			v = uint32(data[i])<<24 | uint32(data[i+1])<<16 | uint32(data[i+2])<<8 | uint32(data[i+3])
		}
		if v > 0x10FFFF || (v >= 0xD800 && v <= 0xDFFF) {
			if errs == "strict" {
				return "", NewUnicodeDecodeError(codec, data, i, i+4,
					"code point not in range(0x110000)")
			}
			if errs == "replace" {
				b.WriteRune(0xFFFD)
			}
			continue
		}
		b.WriteRune(rune(v))
	}
	return b.String(), nil
}

// Encode encodes a string using the named codec.
func Encode(s, encoding, errs string) ([]byte, error) {
	codec, ok := LookupCodec(encoding)
	if !ok {
		return nil, NewExc(LookupErrorType, NewStr("unknown encoding: "+encoding))
	}
	switch codec {
	case "utf-8":
		return []byte(s), nil
	case "utf-8-sig":
		return append([]byte{0xEF, 0xBB, 0xBF}, []byte(s)...), nil
	case "ascii", "latin-1", "cp1252":
		limit := rune(0x80)
		if codec != "ascii" {
			limit = 0x100
		}
		var out []byte
		pos := 0
		for _, r := range s {
			if r < limit {
				out = append(out, byte(r))
				pos++
				continue
			}
			if codec == "cp1252" {
				if b, ok := cp1252Encode(r); ok {
					out = append(out, b)
					pos++
					continue
				}
			}
			switch errs {
			case "ignore":
			case "replace":
				out = append(out, '?')
			default:
				reason := "ordinal not in range(128)"
				if codec == "latin-1" {
					reason = "ordinal not in range(256)"
				} else if codec == "cp1252" {
					reason = "character maps to <undefined>"
				}
				e := NewExc(UnicodeEncodeType, NewStr(codec), NewStr(s),
					NewInt(int64(pos)), NewInt(int64(pos+1)), NewStr(reason))
				return nil, e
			}
			pos++
		}
		return out, nil
	case "utf-16", "utf-16-le", "utf-16-be":
		units := utf16.Encode([]rune(s))
		var out []byte
		little := codec != "utf-16-be"
		if codec == "utf-16" {
			out = append(out, 0xFF, 0xFE)
		}
		for _, u := range units {
			if little {
				out = append(out, byte(u), byte(u>>8))
			} else {
				out = append(out, byte(u>>8), byte(u))
			}
		}
		return out, nil
	case "utf-32", "utf-32-le", "utf-32-be":
		var out []byte
		little := codec != "utf-32-be"
		if codec == "utf-32" {
			out = append(out, 0xFF, 0xFE, 0, 0)
		}
		for _, r := range s {
			v := uint32(r)
			if little {
				out = append(out, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
			} else {
				out = append(out, byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
			}
		}
		return out, nil
	}
	return nil, NewExc(LookupErrorType, NewStr("unknown encoding: "+encoding))
}

func cp1252Encode(r rune) (byte, bool) {
	for i, x := range cp1252High {
		if x == r {
			return byte(0x80 + i), true
		}
	}
	return 0, false
}
