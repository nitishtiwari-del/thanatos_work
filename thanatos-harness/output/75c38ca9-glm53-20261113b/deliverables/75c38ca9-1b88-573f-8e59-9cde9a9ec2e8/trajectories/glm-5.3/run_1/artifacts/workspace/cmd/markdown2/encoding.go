// Encoding support for the markdown2 command: files are read with the codec
// named by --encoding, mirroring the original's open(path, encoding=...).
package main

import (
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// errEncoding mirrors the failures of Python's open(..., encoding=...): an
// unknown codec is a LookupError and undecodable bytes a UnicodeDecodeError.
type errEncoding struct{ msg string }

func (e *errEncoding) Error() string { return e.msg }

// decodeFile decodes the bytes of an input file with the named codec.
func decodeFile(data []byte, encoding string) (string, error) {
	name := strings.ToLower(strings.TrimSpace(encoding))
	switch name {
	case "", "utf-8", "utf8", "u8", "utf_8":
		if !utf8.Valid(data) {
			return "", &errEncoding{msg: "'utf-8' codec can't decode file"}
		}
		return string(data), nil
	case "utf-8-sig", "utf_8_sig":
		if !utf8.Valid(data) {
			return "", &errEncoding{msg: "'utf-8-sig' codec can't decode file"}
		}
		return strings.TrimPrefix(string(data), "\ufeff"), nil
	case "ascii", "us-ascii", "usascii", "646":
		for _, b := range data {
			if b > 0x7f {
				return "", &errEncoding{msg: "'ascii' codec can't decode file"}
			}
		}
		return string(data), nil
	case "latin-1", "latin1", "iso-8859-1", "iso8859-1", "iso8859_1", "iso_8859_1", "8859", "cp819", "l1":
		rs := make([]rune, len(data))
		for i, b := range data {
			rs[i] = rune(b)
		}
		return string(rs), nil
	case "utf-16", "utf16", "u16", "utf_16":
		if len(data) >= 2 && data[0] == 0xfe && data[1] == 0xff {
			return decodeUTF16BE(data[2:])
		}
		if len(data) >= 2 && data[0] == 0xff && data[1] == 0xfe {
			return decodeUTF16LE(data[2:])
		}
		// Without a BOM Python uses the platform's byte order, which is
		// little-endian everywhere the original's users run it.
		return decodeUTF16LE(data)
	case "utf-16-le", "utf_16_le", "utf16le", "utf_16le":
		return decodeUTF16LE(data)
	case "utf-16-be", "utf_16_be", "utf16be", "utf_16be":
		return decodeUTF16BE(data)
	default:
		return "", &errEncoding{msg: fmt.Sprintf("unknown encoding: %s", encoding)}
	}
}

func decodeUTF16LE(data []byte) (string, error) {
	if len(data)%2 != 0 {
		return "", &errEncoding{msg: "'utf-16' codec can't decode file"}
	}
	u16 := make([]uint16, len(data)/2)
	for i := range u16 {
		u16[i] = uint16(data[2*i]) | uint16(data[2*i+1])<<8
	}
	if len(u16) > 0 && u16[0] == 0xfeff {
		u16 = u16[1:]
	}
	return string(utf16.Decode(u16)), nil
}

func decodeUTF16BE(data []byte) (string, error) {
	if len(data)%2 != 0 {
		return "", &errEncoding{msg: "'utf-16' codec can't decode file"}
	}
	u16 := make([]uint16, len(data)/2)
	for i := range u16 {
		u16[i] = uint16(data[2*i])<<8 | uint16(data[2*i+1])
	}
	if len(u16) > 0 && u16[0] == 0xfeff {
		u16 = u16[1:]
	}
	return string(utf16.Decode(u16)), nil
}

// decodeStdin mirrors Python's sys.stdin.read() under a UTF-8 locale: valid
// UTF-8 decodes normally and each invalid byte becomes the surrogate
// U+DC00+byte, which the original passes through to its output.
func decodeStdin(data []byte) string {
	var sb strings.Builder
	for i := 0; i < len(data); {
		r, size := utf8.DecodeRune(data[i:])
		if r == utf8.RuneError && size <= 1 {
			sb.WriteRune(rune(0xDC00) + rune(data[i]))
			i++
			continue
		}
		sb.WriteRune(r)
		i += size
	}
	return sb.String()
}

// encodeStdinText mirrors Python's sys.stdout.write under a UTF-8 locale:
// the surrogates introduced by decodeStdin come back out as their original
// bytes.
func encodeStdinText(text string) []byte {
	var out []byte
	for _, r := range text {
		if r >= 0xDC00 && r <= 0xDCFF {
			out = append(out, byte(r-0xDC00))
			continue
		}
		out = utf8.AppendRune(out, r)
	}
	return out
}
