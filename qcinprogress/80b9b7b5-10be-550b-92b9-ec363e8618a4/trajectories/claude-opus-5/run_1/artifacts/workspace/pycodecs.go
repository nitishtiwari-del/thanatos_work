package yaml

import (
	"fmt"
	"strings"
)

// The codecs the library reaches into, with CPython 3.12's behaviour and
// exception messages.

// decodeFailure is a UnicodeDecodeError, reduced to what the reader and the
// scanner read from it: the codec's name, the span of the offending bytes and
// the reason.
type decodeFailure struct {
	encoding string
	start    int
	end      int
	reason   string
}

// decodeUTF8 is codecs.utf_8_decode(data, 'strict', True).
func decodeUTF8(data []byte) ([]rune, *decodeFailure) {
	out := make([]rune, 0, len(data))
	i := 0
	for i < len(data) {
		b0 := data[i]
		if b0 < 0x80 {
			out = append(out, rune(b0))
			i++
			continue
		}
		n, ok := utf8SeqLen(b0)
		if !ok {
			return nil, &decodeFailure{"utf-8", i, i + 1, "invalid start byte"}
		}
		if i+n > len(data) {
			// Every byte available is a valid prefix, or it is not.
			for k := i + 1; k < len(data); k++ {
				if !utf8ContOK(data, i, k-i) {
					return nil, &decodeFailure{"utf-8", i, k, "invalid continuation byte"}
				}
			}
			return nil, &decodeFailure{"utf-8", i, len(data), "unexpected end of data"}
		}
		for k := 1; k < n; k++ {
			if !utf8ContOK(data, i, k) {
				return nil, &decodeFailure{"utf-8", i, i + k, "invalid continuation byte"}
			}
		}
		var r rune
		switch n {
		case 2:
			r = rune(b0&0x1F)<<6 | rune(data[i+1]&0x3F)
		case 3:
			r = rune(b0&0x0F)<<12 | rune(data[i+1]&0x3F)<<6 | rune(data[i+2]&0x3F)
		default:
			r = rune(b0&0x07)<<18 | rune(data[i+1]&0x3F)<<12 | rune(data[i+2]&0x3F)<<6 | rune(data[i+3]&0x3F)
		}
		out = append(out, r)
		i += n
	}
	return out, nil
}

func utf8SeqLen(b0 byte) (int, bool) {
	switch {
	case b0 >= 0xC2 && b0 <= 0xDF:
		return 2, true
	case b0 >= 0xE0 && b0 <= 0xEF:
		return 3, true
	case b0 >= 0xF0 && b0 <= 0xF4:
		return 4, true
	}
	return 0, false
}

// utf8ContOK reports whether the byte at offset off of the sequence starting
// at i is an acceptable continuation byte.
func utf8ContOK(data []byte, i, off int) bool {
	b := data[i+off]
	if b&0xC0 != 0x80 {
		return false
	}
	if off == 1 {
		switch data[i] {
		case 0xE0:
			return b >= 0xA0
		case 0xF0:
			return b >= 0x90
		case 0xF4:
			return b <= 0x8F
		}
	}
	return true
}

// decodeUTF16 is codecs.utf_16_le_decode / codecs.utf_16_be_decode with
// 'strict' and final set.
func decodeUTF16(data []byte, little bool) ([]rune, *decodeFailure) {
	name := "utf-16-be"
	if little {
		name = "utf-16-le"
	}
	out := make([]rune, 0, len(data)/2)
	i := 0
	for len(data)-i >= 2 {
		ch := unitAt(data, i, little)
		i += 2
		if ch < surrogateMin || ch > surrogateMax {
			out = append(out, ch)
			continue
		}
		if len(data)-i < 2 {
			return nil, &decodeFailure{name, i - 2, len(data), "unexpected end of data"}
		}
		if ch <= 0xDBFF {
			ch2 := unitAt(data, i, little)
			i += 2
			if ch2 >= 0xDC00 && ch2 <= 0xDFFF {
				out = append(out, 0x10000+(ch-0xD800)<<10+(ch2-0xDC00))
				continue
			}
			return nil, &decodeFailure{name, i - 2, i, "illegal UTF-16 surrogate"}
		}
		return nil, &decodeFailure{name, i - 2, i, "illegal encoding"}
	}
	if i < len(data) {
		return nil, &decodeFailure{name, i, len(data), "truncated data"}
	}
	return out, nil
}

func unitAt(data []byte, i int, little bool) rune {
	if little {
		return rune(data[i]) | rune(data[i+1])<<8
	}
	return rune(data[i])<<8 | rune(data[i+1])
}

// normalizeEncoding applies the normalisation the codec registry applies to a
// codec's name before looking it up.
func normalizeEncoding(name string) string {
	var b strings.Builder
	for _, ch := range []byte(strings.ToLower(name)) {
		if ch == '-' || ch == ' ' {
			b.WriteByte('_')
			continue
		}
		b.WriteByte(ch)
	}
	return b.String()
}

// pyEncode is str.encode(encoding) with the 'strict' error handler.
func pyEncode(text []rune, encoding string) ([]byte, *PyError) {
	switch normalizeEncoding(encoding) {
	case "utf_8", "utf8", "u8", "utf":
		return encodeUTF8(text, encoding)
	case "utf_16":
		return encodeUTF16(text, encoding, true, true)
	case "utf_16_le", "utf16le":
		return encodeUTF16(text, encoding, true, false)
	case "utf_16_be", "utf16be":
		return encodeUTF16(text, encoding, false, false)
	case "ascii", "us_ascii", "646", "ansi_x3.4_1968":
		return encodeUCS1(text, encoding, 0x80)
	case "latin_1", "latin1", "latin", "l1", "iso8859_1", "iso_8859_1", "8859", "cp819":
		return encodeUCS1(text, encoding, 0x100)
	}
	return nil, &PyError{Class: "LookupError", Msg: fmt.Sprintf("unknown encoding: %s", encoding)}
}

func encodeUTF8(text []rune, name string) ([]byte, *PyError) {
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		r := text[i]
		if r >= surrogateMin && r <= surrogateMax {
			end := i + 1
			for end < len(text) && text[end] >= surrogateMin && text[end] <= surrogateMax {
				end++
			}
			return nil, encodeError(name, text, i, end, "surrogates not allowed")
		}
		appendRune(&b, r)
	}
	return []byte(b.String()), nil
}

func encodeUTF16(text []rune, name string, little, bom bool) ([]byte, *PyError) {
	out := make([]byte, 0, 2*len(text)+2)
	put := func(u rune) {
		if little {
			out = append(out, byte(u), byte(u>>8))
		} else {
			out = append(out, byte(u>>8), byte(u))
		}
	}
	if bom {
		put(0xFEFF)
	}
	for i, r := range text {
		if r >= surrogateMin && r <= surrogateMax {
			return nil, encodeError(name, text, i, i+1, "surrogates not allowed")
		}
		if r < 0x10000 {
			put(r)
			continue
		}
		r -= 0x10000
		put(0xD800 + r>>10)
		put(0xDC00 + r&0x3FF)
	}
	return out, nil
}

func encodeUCS1(text []rune, name string, limit rune) ([]byte, *PyError) {
	reason := "ordinal not in range(128)"
	if limit == 0x100 {
		reason = "ordinal not in range(256)"
	}
	out := make([]byte, 0, len(text))
	for i := 0; i < len(text); i++ {
		if text[i] >= limit {
			end := i + 1
			for end < len(text) && text[end] >= limit {
				end++
			}
			return nil, encodeError(name, text, i, end, reason)
		}
		out = append(out, byte(text[i]))
	}
	return out, nil
}

// encodeError is the UnicodeEncodeError a strict codec raises.
func encodeError(name string, text []rune, start, end int, reason string) *PyError {
	var msg string
	if end == start+1 {
		ch := text[start]
		var esc string
		switch {
		case ch <= 0xFF:
			esc = fmt.Sprintf("'\\x%02x'", ch)
		case ch <= 0xFFFF:
			esc = fmt.Sprintf("'\\u%04x'", ch)
		default:
			esc = fmt.Sprintf("'\\U%08x'", ch)
		}
		msg = fmt.Sprintf("'%s' codec can't encode character %s in position %d: %s",
			name, esc, start, reason)
	} else {
		msg = fmt.Sprintf("'%s' codec can't encode characters in position %d-%d: %s",
			name, start, end-1, reason)
	}
	return &PyError{Class: "UnicodeEncodeError", Msg: msg}
}

const base64Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

var base64Values = func() [256]int8 {
	var t [256]int8
	for i := range t {
		t[i] = -1
	}
	for i := 0; i < len(base64Alphabet); i++ {
		t[base64Alphabet[i]] = int8(i)
	}
	return t
}()

// b64Decode is base64.decodebytes(data): binascii.a2b_base64 without strict
// mode, which skips every byte outside the alphabet.
func b64Decode(data []byte) ([]byte, *PyError) {
	out := make([]byte, 0, (len(data)+3)/4*3)
	quadPos := 0
	var leftchar byte
	pads := 0
	for i := 0; i < len(data); i++ {
		ch := data[i]
		if ch == '=' {
			pads++
			if quadPos >= 2 && quadPos+pads >= 4 {
				return out, nil
			}
			continue
		}
		v := base64Values[ch]
		if v < 0 {
			continue
		}
		pads = 0
		switch quadPos {
		case 0:
			quadPos = 1
			leftchar = byte(v)
		case 1:
			quadPos = 2
			out = append(out, leftchar<<2|byte(v)>>4)
			leftchar = byte(v) & 0x0F
		case 2:
			quadPos = 3
			out = append(out, leftchar<<4|byte(v)>>2)
			leftchar = byte(v) & 0x03
		case 3:
			quadPos = 0
			out = append(out, leftchar<<6|byte(v))
			leftchar = 0
		}
	}
	if quadPos != 0 {
		if quadPos == 1 {
			return nil, &PyError{Class: "binascii.Error", Msg: fmt.Sprintf(
				"Invalid base64-encoded string: number of data characters (%d) cannot be 1 more than a multiple of 4",
				len(out)/3*4+1)}
		}
		return nil, &PyError{Class: "binascii.Error", Msg: "Incorrect padding"}
	}
	return out, nil
}

// b64Encode is base64.encodebytes(data): base64 of each 57-byte chunk, each
// followed by a line break.
func b64Encode(data []byte) string {
	var b strings.Builder
	for i := 0; i < len(data); i += 57 {
		end := i + 57
		if end > len(data) {
			end = len(data)
		}
		chunk := data[i:end]
		for j := 0; j < len(chunk); j += 3 {
			switch len(chunk) - j {
			case 1:
				b.WriteByte(base64Alphabet[chunk[j]>>2])
				b.WriteByte(base64Alphabet[chunk[j]&0x03<<4])
				b.WriteString("==")
			case 2:
				b.WriteByte(base64Alphabet[chunk[j]>>2])
				b.WriteByte(base64Alphabet[chunk[j]&0x03<<4|chunk[j+1]>>4])
				b.WriteByte(base64Alphabet[chunk[j+1]&0x0F<<2])
				b.WriteByte('=')
			default:
				b.WriteByte(base64Alphabet[chunk[j]>>2])
				b.WriteByte(base64Alphabet[chunk[j]&0x03<<4|chunk[j+1]>>4])
				b.WriteByte(base64Alphabet[chunk[j+1]&0x0F<<2|chunk[j+2]>>6])
				b.WriteByte(base64Alphabet[chunk[j+2]&0x3F])
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}
