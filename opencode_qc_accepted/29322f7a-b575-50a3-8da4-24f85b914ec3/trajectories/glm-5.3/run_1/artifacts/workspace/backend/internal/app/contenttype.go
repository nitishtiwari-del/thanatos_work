// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"chhoto-url/internal/httpx"
)

// The reference reads request bodies with a string extractor: it parses the
// Content-Type header as a MIME type, resolves the charset label to an
// encoding and decodes the payload with it strictly, replacing nothing.

// bodyDecoder turns raw payload bytes into the string the handlers see. A
// decoder reports ok=false when a byte sequence cannot be represented, which
// the reference answers with 400 "Can not decode body".
type bodyDecoder func([]byte) (string, bool)

// Error bodies of the reference's string extractor.
const (
	errBadContentType  = "could not parse content type"
	errUnknownEncoding = "unknown content encoding"
)

// requestDecoder resolves the Content-Type header of a request to a body
// decoder, the way the reference's string extractor does. When the header is
// not acceptable, the returned response is the error it reports instead.
func requestDecoder(r *httpx.Request) (bodyDecoder, *response) {
	value := r.Header.Get("content-type")
	if value == "" {
		return decodeUTF8, nil
	}
	if !isASCII(value) {
		return nil, plainTextError(400, errBadContentType)
	}
	params, ok := parseMIME(value)
	if !ok {
		return nil, plainTextError(400, errBadContentType)
	}
	charset, hasCharset := params["charset"]
	if !hasCharset {
		return decodeUTF8, nil
	}
	decode, known := decoderForCharset(charset)
	if !known {
		return nil, plainTextError(400, errUnknownEncoding)
	}
	return decode, nil
}

// plainTextError builds the text/plain; charset=utf-8 error response the
// reference's extractors produce.
func plainTextError(status int, message string) *response {
	return &response{http: httpx.Bytes(status, "text/plain; charset=utf-8", []byte(message))}
}

// parseMIME parses a MIME type the way the reference does: a type, a slash and
// a subtype, followed by semicolon separated name=value parameters. A space is
// allowed after a semicolon but nowhere else in a parameter.
func parseMIME(value string) (map[string]string, bool) {
	params := map[string]string{}
	parts := strings.Split(value, ";")
	head := parts[0]
	slash := strings.IndexByte(head, '/')
	if slash < 0 {
		return nil, false
	}
	major, subtype := head[:slash], head[slash+1:]
	if major == "" || !isTokenString(major) || !isTokenString(subtype) {
		return nil, false
	}
	for i, param := range parts[1:] {
		param = strings.TrimLeft(param, " \t")
		if param == "" {
			// Only a trailing semicolon is allowed.
			if i == len(parts)-2 {
				continue
			}
			return nil, false
		}
		eq := strings.IndexByte(param, '=')
		if eq < 0 {
			return nil, false
		}
		name := param[:eq]
		if !isTokenString(name) {
			return nil, false
		}
		raw := param[eq+1:]
		if len(raw) >= 2 && raw[0] == '"' {
			// A quoted value runs to the closing quote.
			end := strings.IndexByte(raw[1:], '"')
			if end < 0 {
				return nil, false
			}
			raw = raw[1 : 1+end]
		} else if !isTokenString(raw) && raw != "" {
			return nil, false
		}
		if _, seen := params[strings.ToLower(name)]; !seen {
			params[strings.ToLower(name)] = raw
		}
	}
	return params, true
}

// isTokenString reports whether s is a MIME token: non-empty, ASCII, and free
// of whitespace and separators.
func isTokenString(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c <= 0x20 || c >= 0x7f {
			return false
		}
		switch c {
		case '(', ')', '<', '>', '@', ',', ';', ':', '\\', '"', '/', '[', ']', '?', '=':
			return false
		}
	}
	return true
}

// decoderForCharset maps a charset label to a decoder, following the label
// table the reference uses. Unknown labels are rejected.
func decoderForCharset(label string) (bodyDecoder, bool) {
	switch strings.ToLower(label) {
	case "utf-8", "utf8", "unicode-1-1-utf-8", "unicode11utf8", "unicode20utf8",
		"unicodeutf8", "x-unicode-2-0-utf-8", "csunicode", "utf7", "utf-7":
		return decodeUTF8, true
	case "ansi_x3.4-1968", "ascii", "cp1252", "cp819", "csiso88591", "ibm819",
		"iso-8859-1", "iso8859-1", "iso88591", "iso_8859-1", "l1", "latin1",
		"us-ascii", "usascii", "windows-1252", "x-cp1252", "iso-ir-100",
		"csisolatin1", "csascii", "iso-ir-6", "iso646-us", "us", "ibm367":
		// The reference resolves these labels to the windows-1252 decoder,
		// where every byte maps to a character.
		return decodeWindows1252, true
	case "utf-16", "utf16", "unicodefeff", "unicodefffe":
		return decodeUTF16, true
	case "utf-16le", "utf16le":
		return decodeUTF16LE, true
	case "utf-16be", "utf16be":
		return decodeUTF16BE, true
	default:
		return nil, false
	}
}

// decodeUTF8 decodes a payload as UTF-8, rejecting invalid sequences.
func decodeUTF8(data []byte) (string, bool) {
	if !utf8.Valid(data) {
		return "", false
	}
	return string(data), true
}

// decodeWindows1252 decodes a payload as windows-1252, the single byte
// encoding the reference resolves the ASCII and Latin-1 labels to.
func decodeWindows1252(data []byte) (string, bool) {
	var b strings.Builder
	b.Grow(len(data))
	for _, c := range data {
		if c < 0x80 {
			b.WriteByte(c)
			continue
		}
		b.WriteRune(windows1252[c-0x80])
	}
	return b.String(), true
}

// windows1252 maps the high bytes of windows-1252 to Unicode.
var windows1252 = [128]rune{
	0x20AC, 0xFFFD, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0xFFFD, 0x017D, 0xFFFD,
	0xFFFD, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0xFFFD, 0x2122, 0x0161, 0x203A, 0x0153, 0xFFFD, 0x017E, 0x0178,
	0x00A0, 0x00A1, 0x00A2, 0x00A3, 0x00A4, 0x00A5, 0x00A6, 0x00A7,
	0x00A8, 0x00A9, 0x00AA, 0x00AB, 0x00AC, 0x00AD, 0x00AE, 0x00AF,
	0x00B0, 0x00B1, 0x00B2, 0x00B3, 0x00B4, 0x00B5, 0x00B6, 0x00B7,
	0x00B8, 0x00B9, 0x00BA, 0x00BB, 0x00BC, 0x00BD, 0x00BE, 0x00BF,
	0x00C0, 0x00C1, 0x00C2, 0x00C3, 0x00C4, 0x00C5, 0x00C6, 0x00C7,
	0x00C8, 0x00C9, 0x00CA, 0x00CB, 0x00CC, 0x00CD, 0x00CE, 0x00CF,
	0x00D0, 0x00D1, 0x00D2, 0x00D3, 0x00D4, 0x00D5, 0x00D6, 0x00D7,
	0x00D8, 0x00D9, 0x00DA, 0x00DB, 0x00DC, 0x00DD, 0x00DE, 0x00DF,
	0x00E0, 0x00E1, 0x00E2, 0x00E3, 0x00E4, 0x00E5, 0x00E6, 0x00E7,
	0x00E8, 0x00E9, 0x00EA, 0x00EB, 0x00EC, 0x00ED, 0x00EE, 0x00EF,
	0x00F0, 0x00F1, 0x00F2, 0x00F3, 0x00F4, 0x00F5, 0x00F6, 0x00F7,
	0x00F8, 0x00F9, 0x00FA, 0x00FB, 0x00FC, 0x00FD, 0x00FE, 0x00FF,
}

// decodeUTF16 decodes a payload as UTF-16 with a byte order mark, rejecting
// sequences that cannot be represented.
func decodeUTF16(data []byte) (string, bool) {
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE {
		return decodeUTF16LE(data[2:])
	}
	if len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF {
		return decodeUTF16BE(data[2:])
	}
	// Without a mark the reference assumes little endian.
	return decodeUTF16LE(data)
}

// decodeUTF16LE decodes a payload as little endian UTF-16.
func decodeUTF16LE(data []byte) (string, bool) {
	if len(data)%2 != 0 {
		return "", false
	}
	units := make([]uint16, len(data)/2)
	for i := range units {
		units[i] = uint16(data[2*i]) | uint16(data[2*i+1])<<8
	}
	return decodeUTF16Units(units)
}

// decodeUTF16BE decodes a payload as big endian UTF-16.
func decodeUTF16BE(data []byte) (string, bool) {
	if len(data)%2 != 0 {
		return "", false
	}
	units := make([]uint16, len(data)/2)
	for i := range units {
		units[i] = uint16(data[2*i])<<8 | uint16(data[2*i+1])
	}
	return decodeUTF16Units(units)
}

// decodeUTF16Units pairs surrogate units and rejects the rest.
func decodeUTF16Units(units []uint16) (string, bool) {
	var b strings.Builder
	for i := 0; i < len(units); i++ {
		u := units[i]
		switch {
		case u >= 0xD800 && u < 0xDC00:
			if i+1 >= len(units) || units[i+1] < 0xDC00 || units[i+1] >= 0xE000 {
				return "", false
			}
			b.WriteRune(utf16.DecodeRune(rune(u), rune(units[i+1])))
			i++
		case u >= 0xDC00 && u < 0xE000:
			return "", false
		default:
			b.WriteRune(rune(u))
		}
	}
	return b.String(), true
}
