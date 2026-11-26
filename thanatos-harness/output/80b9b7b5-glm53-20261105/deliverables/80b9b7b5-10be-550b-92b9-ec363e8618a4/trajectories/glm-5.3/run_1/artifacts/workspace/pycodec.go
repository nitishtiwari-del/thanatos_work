package yaml

import (
	"fmt"
	"strings"
)

// decodeError is a UnicodeDecodeError.
type decodeError struct {
	encoding string
	reason   string
	start    int
	end      int
	byteVal  int
}

// message is str(exc).
func (d *decodeError) message() string {
	if d.end-d.start > 1 {
		return fmt.Sprintf("'%.400s' codec can't decode bytes in position %d-%d: %.200s",
			d.encoding, d.start, d.end-1, d.reason)
	}
	return fmt.Sprintf("'%.400s' codec can't decode byte 0x%02x in position %d: %.200s",
		d.encoding, d.byteVal, d.start, d.reason)
}

// pyEncodeError is an exception the codecs raise.
func encodeError(encoding, format string, args ...any) *PyError {
	return &PyError{Class: "UnicodeEncodeError", Msg: fmt.Sprintf("'%.400s' codec ", encoding) +
		fmt.Sprintf(format, args...)}
}

// asciiEncode is s.encode('ascii').
func asciiEncode(s string) ([]byte, *PyError) {
	rs := decodePyString(s)
	out := make([]byte, 0, len(rs))
	for i := 0; i < len(rs); {
		if rs[i] < 0x80 {
			out = append(out, byte(rs[i]))
			i++
			continue
		}
		j := i
		for j < len(rs) && rs[j] >= 0x80 {
			j++
		}
		if j-i > 1 {
			return nil, encodeError("ascii",
				"can't encode characters in position %d-%d: ordinal not in range(128)", i, j-1)
		}
		return nil, encodeError("ascii", "can't encode character %s in position %d: ordinal not in range(128)",
			pyReprString(rs[i:i+1]), i)
	}
	return out, nil
}

// latin1Encode is s.encode('latin-1').
func latin1Encode(s string) ([]byte, *PyError) {
	rs := decodePyString(s)
	out := make([]byte, 0, len(rs))
	for i, r := range rs {
		if r > 0xFF {
			return nil, encodeError("latin-1",
				"can't encode character %s in position %d: ordinal not in range(256)",
				pyReprString(rs[i:i+1]), i)
		}
		out = append(out, byte(r))
	}
	return out, nil
}

// utf8Encode is s.encode('utf-8').
func utf8Encode(s string) ([]byte, *PyError) {
	rs := decodePyString(s)
	for i, r := range rs {
		if r >= 0xD800 && r <= 0xDFFF {
			return nil, encodeError("utf-8",
				"can't encode character %s in position %d: surrogates not allowed",
				pyReprString(rs[i:i+1]), i)
		}
	}
	return []byte(encodePyRunes(rs)), nil
}

// utf16Encode is s.encode(encoding) for the UTF-16 codecs.
func utf16Encode(s string, encoding string) ([]byte, *PyError) {
	rs := decodePyString(s)
	for i, r := range rs {
		if r >= 0xD800 && r <= 0xDFFF {
			return nil, encodeError(encoding,
				"can't encode character %s in position %d: surrogates not allowed",
				pyReprString(rs[i:i+1]), i)
		}
	}
	be := encoding == "utf-16-be"
	if encoding == "utf-16" {
		// The codec marks little-endian with a byte order mark.
		be = false
	}
	out := make([]byte, 0, len(rs)*2+2)
	if encoding == "utf-16" {
		out = append(out, 0xFF, 0xFE)
	}
	for _, r := range rs {
		if be {
			out = append(out, byte(r>>8), byte(r))
		} else {
			out = append(out, byte(r), byte(r>>8))
		}
	}
	return out, nil
}

// encodePyStr is s.encode(encoding).
func encodePyStr(s string, encoding string) ([]byte, *PyError) {
	switch encoding {
	case "utf-8", "utf8":
		return utf8Encode(s)
	case "utf-16", "utf16", "utf-16-le", "utf-16-be", "u16", "utf_16", "utf_16_le", "utf_16_be":
		name := "utf-16"
		switch {
		case strings.HasSuffix(encoding, "le"):
			name = "utf-16-le"
		case strings.HasSuffix(encoding, "be"):
			name = "utf-16-be"
		}
		return utf16Encode(s, name)
	case "latin-1", "latin1", "iso-8859-1", "iso8859-1":
		return latin1Encode(s)
	case "ascii", "us-ascii":
		return asciiEncode(s)
	}
	return nil, &PyError{Class: "LookupError", Msg: "unknown encoding: " + encoding}
}

// decodeUTF8 is the strict UTF-8 decoder.
func decodeUTF8(b []byte, final bool) (string, int, *decodeError) {
	const enc = "utf-8"
	fail := func(reason string, start, end int) *decodeError {
		return &decodeError{encoding: enc, reason: reason, start: start, end: end,
			byteVal: int(b[start])}
	}
	var out []rune
	i := 0
	for i < len(b) {
		c := b[i]
		if c < 0x80 {
			out = append(out, rune(c))
			i++
			continue
		}
		// The lead byte tells the length; some values are excluded to keep
		// the encoding shortest and within the range.
		var n int
		lo, hi := 0x80, 0xBF // the range the second byte must be in
		switch {
		case c >= 0xC2 && c <= 0xDF:
			n = 2
		case c == 0xE0:
			n, lo = 3, 0xA0
		case (c >= 0xE1 && c <= 0xEC) || (c >= 0xEE && c <= 0xEF):
			n = 3
		case c == 0xED:
			n, hi = 3, 0x9F
		case c == 0xF0:
			n, lo = 4, 0x90
		case c >= 0xF1 && c <= 0xF3:
			n = 4
		case c == 0xF4:
			n, hi = 4, 0x8F
		default:
			return "", i, fail("invalid start byte", i, i+1)
		}
		// The bytes that are present are checked before the sequence is
		// reported as truncated.
		avail := len(b) - i
		if avail >= 2 && (int(b[i+1]) < lo || int(b[i+1]) > hi) {
			return "", i + 1, fail("invalid continuation byte", i+1, i+2)
		}
		for k := 2; k < n && k < avail; k++ {
			if b[i+k] < 0x80 || b[i+k] > 0xBF {
				return "", i + k, fail("invalid continuation byte", i+k, i+k+1)
			}
		}
		if avail < n {
			if !final {
				break
			}
			return "", i, &decodeError{encoding: enc, reason: "unexpected end of data",
				start: i, end: len(b), byteVal: int(b[i])}
		}
		r := rune(c & (0x7F >> uint(n)))
		for k := 1; k < n; k++ {
			r = r<<6 | rune(b[i+k]&0x3F)
		}
		out = append(out, r)
		i += n
	}
	return encodePyRunes(out), i, nil
}

// decodeUTF16 is the strict UTF-16 decoder for one byte order.
func decodeUTF16(b []byte, littleEndian bool, final bool) (string, int, *decodeError) {
	enc := "utf-16-le"
	if !littleEndian {
		enc = "utf-16-be"
	}
	unit := func(i int) rune {
		if littleEndian {
			return rune(b[i]) | rune(b[i+1])<<8
		}
		return rune(b[i])<<8 | rune(b[i+1])
	}
	var out []rune
	i := 0
	for i < len(b) {
		if i+2 > len(b) {
			return "", i, &decodeError{encoding: enc, reason: "truncated data", start: i, end: len(b)}
		}
		u := unit(i)
		if u >= 0xD800 && u <= 0xDBFF {
			if i+4 > len(b) {
				if !final {
					break
				}
				return "", i, &decodeError{encoding: enc, reason: "unexpected end of data",
					start: i, end: i + 2}
			}
			u2 := unit(i + 2)
			if u2 < 0xDC00 || u2 > 0xDFFF {
				return "", i, &decodeError{encoding: enc, reason: "illegal UTF-16 surrogate",
					start: i, end: i + 4}
			}
			out = append(out, (u-0xD800)<<10|(u2-0xDC00)+0x10000)
			i += 4
			continue
		}
		if u >= 0xDC00 && u <= 0xDFFF {
			return "", i, &decodeError{encoding: enc, reason: "illegal UTF-16 surrogate",
				start: i, end: i + 2}
		}
		out = append(out, u)
		i += 2
	}
	return encodePyRunes(out), i, nil
}

// base64Alphabet indexes the characters a2b_base64 accepts.
var base64Index = func() [256]int {
	var t [256]int
	for i := range t {
		t[i] = -1
	}
	for c := 'A'; c <= 'Z'; c++ {
		t[c] = int(c - 'A')
	}
	for c := 'a'; c <= 'z'; c++ {
		t[c] = int(c-'a') + 26
	}
	for c := '0'; c <= '9'; c++ {
		t[c] = int(c-'0') + 52
	}
	t['+'] = 62
	t['/'] = 63
	return t
}()

// pyB64Decode is binascii.a2b_base64: invalid characters are skipped and the
// number of data characters must not be one more than a multiple of four.
func pyB64Decode(s []byte) ([]byte, *PyError) {
	var data []byte
	for _, c := range s {
		if base64Index[c] >= 0 {
			data = append(data, c)
		}
	}
	if len(data)%4 == 1 {
		return nil, &PyError{Class: "binascii.Error", Msg: fmt.Sprintf(
			"Invalid base64-encoded string: number of data characters (%d) cannot be 1 more than a multiple of 4",
			len(data))}
	}
	out := make([]byte, 0, len(data)*3/4+3)
	var quad [3]byte
	quadPos := 0
	for _, c := range data {
		v := base64Index[c]
		switch quadPos {
		case 0:
			quad[0] = byte(v << 2)
		case 1:
			quad[0] |= byte(v >> 4)
			quad[1] = byte(v << 4)
		case 2:
			quad[1] |= byte(v >> 2)
			quad[2] = byte(v << 6)
		case 3:
			quad[2] |= byte(v)
			out = append(out, quad[0], quad[1], quad[2])
			quadPos = -1
		}
		quadPos++
	}
	switch quadPos {
	case 2:
		out = append(out, quad[0])
	case 3:
		out = append(out, quad[0], quad[1])
	}
	return out, nil
}

const base64Chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

// pyB64Encode is base64.encodebytes: 57 bytes per line, each line a newline.
func pyB64Encode(b []byte) string {
	var sb strings.Builder
	for i := 0; i < len(b); i += 57 {
		end := i + 57
		if end > len(b) {
			end = len(b)
		}
		chunk := b[i:end]
		for j := 0; j < len(chunk); j += 3 {
			n := len(chunk) - j
			var v uint32
			pad := 0
			switch n {
			case 1:
				v = uint32(chunk[j]) << 16
				pad = 2
			case 2:
				v = uint32(chunk[j])<<16 | uint32(chunk[j+1])<<8
				pad = 1
			default:
				v = uint32(chunk[j])<<16 | uint32(chunk[j+1])<<8 | uint32(chunk[j+2])
			}
			sb.WriteByte(base64Chars[(v>>18)&0x3F])
			sb.WriteByte(base64Chars[(v>>12)&0x3F])
			if pad == 2 {
				sb.WriteString("==")
			} else {
				sb.WriteByte(base64Chars[(v>>6)&0x3F])
				if pad == 1 {
					sb.WriteByte('=')
				} else {
					sb.WriteByte(base64Chars[v&0x3F])
				}
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}
