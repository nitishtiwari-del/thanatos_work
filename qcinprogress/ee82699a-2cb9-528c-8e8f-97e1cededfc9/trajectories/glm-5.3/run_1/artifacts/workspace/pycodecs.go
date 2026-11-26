// Codec support (codecs module) for the encodings the original uses,
// and the html.entities tables.
//
// Copyright (c) 2001, 2002 Zope Foundation and Contributors.
// All Rights Reserved.
//
// This software is subject to the provisions of the Zope Public License,
// Version 2.1 (ZPL).  A copy of the ZPL should accompany this distribution.
// THIS SOFTWARE IS PROVIDED "AS IS" AND ANY AND ALL EXPRESS OR IMPLIED
// WARRANTIES ARE DISCLAIMED, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
// WARRANTIES OF TITLE, MERCHANTABILITY, AGAINST INFRINGEMENT, AND FITNESS
// FOR A PARTICULAR PURPOSE.
//
// Modified 2026-11-10 as part of the migration of Chameleon to Go.

package chameleon

import (
	"strings"
	"unicode/utf8"
)

// codecAliases maps alias names to canonical encoding names.
var codecAliases = map[string]string{
	"utf8": "utf-8", "u8": "utf-8",
	"utf-8-sig": "utf-8-sig", "utf8sig": "utf-8-sig", "utf_8_sig": "utf-8-sig",
	"ascii": "ascii", "us-ascii": "ascii", "usascii": "ascii",
	"646":     "ascii",
	"latin-1": "latin-1", "latin1": "latin-1", "latin": "latin-1",
	"iso-8859-1": "latin-1", "iso8859-1": "latin-1", "iso88591": "latin-1",
	"8859": "latin-1", "cp819": "latin-1", "l1": "latin-1", "latin_1": "latin-1",
	"iso_8859_1": "latin-1",
	"cp1252":     "cp1252", "windows-1252": "cp1252",
	"windows_1252": "cp1252",
	"utf-16":       "utf-16", "utf16": "utf-16", "u16": "utf-16",
	"utf_16": "utf-16", "utf-16-le": "utf-16-le", "utf_16_le": "utf-16-le",
	"utf16le": "utf-16-le", "utf-16be": "utf-16-be",
	"utf_16_be": "utf-16-be", "utf16be": "utf-16-be",
	"utf-32": "utf-32", "utf32": "utf-32", "u32": "utf-32",
	"utf_32": "utf-32", "utf-32-le": "utf-32-le", "utf_32_le": "utf-32-le",
	"utf32le": "utf-32-le", "utf-32be": "utf-32-be", "utf_32_be": "utf-32-be",
	"utf32be": "utf-32-be",
}

// normalizeCodec resolves an encoding name, returning false if unknown.
func normalizeCodec(name string) (string, bool) {
	if name == "" {
		return "", false
	}
	lower := strings.ToLower(strings.TrimSpace(name))
	// Python normalizes to lowercase with non-alphanumerics replaced.
	var b strings.Builder
	for _, r := range lower {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	norm := strings.Trim(b.String(), "_")
	if c, ok := codecAliases[norm]; ok {
		return c, true
	}
	// Also accept the canonical names directly.
	switch norm {
	case "utf_8":
		return "utf-8", true
	case "utf_8_sig":
		return "utf-8-sig", true
	case "ascii":
		return "ascii", true
	case "latin_1":
		return "latin-1", true
	case "cp1252":
		return "cp1252", true
	case "utf_16":
		return "utf-16", true
	case "utf_16_le":
		return "utf-16-le", true
	case "utf_16_be":
		return "utf-16-be", true
	case "utf_32":
		return "utf-32", true
	case "utf_32_le":
		return "utf-32-le", true
	case "utf_32_be":
		return "utf-32-be", true
	}
	// Re-lookup with underscores stripped.
	bare := strings.ReplaceAll(norm, "_", "")
	if c, ok := codecAliases[bare]; ok {
		return c, true
	}
	return "", false
}

// decodeBytes decodes a bytes object with the given codec and error
// policy, as bytes.decode does.
func decodeBytes(b []byte, encoding, errors string) (string, error) {
	if encoding == "" {
		encoding = "utf-8"
	}
	enc, ok := normalizeCodec(encoding)
	if !ok {
		return "", raiseLookupErr("unknown encoding: %s", encoding)
	}
	switch enc {
	case "utf-8", "utf-8-sig":
		data := b
		if enc == "utf-8-sig" && len(data) >= 3 &&
			data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
			data = data[3:]
		}
		return decodeUTF8(data, errors)
	case "ascii":
		return decodeASCII(b, errors)
	case "latin-1":
		var sb strings.Builder
		for _, c := range b {
			sb.WriteByte(c)
		}
		return sb.String(), nil
	case "cp1252":
		var sb strings.Builder
		for _, c := range b {
			if c < 0x80 {
				sb.WriteByte(c)
			} else {
				sb.WriteRune(cp1252Table[c-0x80])
			}
		}
		return sb.String(), nil
	case "utf-16", "utf-16-le", "utf-16-be":
		return decodeUTF16(b, enc, errors)
	case "utf-32", "utf-32-le", "utf-32-be":
		return decodeUTF32(b, enc, errors)
	}
	return "", raiseLookupErr("unknown encoding: %s", encoding)
}

func decodeUTF8(b []byte, errors string) (string, error) {
	s := string(b)
	if errors == "" || errors == "strict" {
		if !utf8.Valid(b) {
			// find the first invalid position
			i := 0
			for i < len(b) {
				r, sz := utf8.DecodeRune(b[i:])
				if r == utf8.RuneError && sz <= 1 {
					break
				}
				i += sz
			}
			end := i + 1
			if end > len(b) {
				end = len(b)
			}
			return "", newUnicodeDecodeError("utf-8", b, i, end, "invalid start byte")
		}
		return s, nil
	}
	if errors == "ignore" {
		return string(b), nil
	}
	if errors == "replace" {
		return strings.ToValidUTF8(s, "\ufffd"), nil
	}
	if errors == "backslashreplace" {
		var sb strings.Builder
		for i := 0; i < len(b); {
			r, sz := utf8.DecodeRune(b[i:])
			if r == utf8.RuneError && sz <= 1 {
				sb.WriteString(goSprintf("\\x%02x", b[i]))
				i++
				continue
			}
			sb.WriteRune(r)
			i += sz
		}
		return sb.String(), nil
	}
	return "", raiseValueErr("unknown error handler: %s", errors)
}

func decodeASCII(b []byte, errors string) (string, error) {
	var sb strings.Builder
	for i, c := range b {
		if c < 0x80 {
			sb.WriteByte(c)
			continue
		}
		switch errors {
		case "", "strict":
			return "", newUnicodeDecodeError("ascii", b, i, i+1,
				"ordinal not in range(128)")
		case "ignore":
		case "replace":
			sb.WriteRune(0xfffd)
		case "backslashreplace":
			sb.WriteString(goSprintf("\\x%02x", c))
		default:
			return "", raiseValueErr("unknown error handler: %s", errors)
		}
	}
	return sb.String(), nil
}

func decodeUTF16(b []byte, enc, errors string) (string, error) {
	data := b
	le := enc == "utf-16-le"
	if enc == "utf-16" {
		if len(data) >= 2 {
			if data[0] == 0xFF && data[1] == 0xFE {
				le = true
				data = data[2:]
			} else if data[0] == 0xFE && data[1] == 0xFF {
				le = false
				data = data[2:]
			} else {
				le = true // default to little endian
			}
		} else {
			le = true
		}
	}
	var units []uint16
	for i := 0; i+1 < len(data); i += 2 {
		if le {
			units = append(units, uint16(data[i])|uint16(data[i+1])<<8)
		} else {
			units = append(units, uint16(data[i])<<8|uint16(data[i+1]))
		}
	}
	var sb strings.Builder
	missing := len(data) - len(units)*2
	if missing > 0 && (errors == "" || errors == "strict") {
		return "", newUnicodeDecodeError(enc, data, len(data)-missing, len(data), "truncated data")
	}
	for i := 0; i < len(units); i++ {
		u := units[i]
		switch {
		case u >= 0xD800 && u <= 0xDBFF:
			if i+1 >= len(units) {
				if errors == "" || errors == "strict" {
					return "", newUnicodeDecodeError(enc, data, i*2, i*2+2, "unexpected end of data")
				}
				sb.WriteRune(0xfffd)
				continue
			}
			u2 := units[i+1]
			if u2 >= 0xDC00 && u2 <= 0xDFFF {
				r := (rune(u)-0xD800)<<10 + (rune(u2) - 0xDC00) + 0x10000
				sb.WriteRune(r)
				i++
				continue
			}
			if errors == "" || errors == "strict" {
				return "", newUnicodeDecodeError(enc, data, i*2, i*2+2, "illegal UTF-16 surrogate")
			}
			sb.WriteRune(0xfffd)
		case u >= 0xDC00 && u <= 0xDFFF:
			if errors == "" || errors == "strict" {
				return "", newUnicodeDecodeError(enc, data, i*2, i*2+2, "illegal UTF-16 surrogate")
			}
			sb.WriteRune(0xfffd)
		default:
			sb.WriteRune(rune(u))
		}
	}
	return sb.String(), nil
}

func decodeUTF32(b []byte, enc, errors string) (string, error) {
	data := b
	le := enc == "utf-32-le"
	if enc == "utf-32" {
		if len(data) >= 4 {
			if data[0] == 0xFF && data[1] == 0xFE && data[2] == 0 && data[3] == 0 {
				le = true
				data = data[4:]
			} else if data[0] == 0 && data[1] == 0 && data[2] == 0xFE && data[3] == 0xFF {
				le = false
				data = data[4:]
			} else {
				le = true
			}
		}
	}
	var sb strings.Builder
	for i := 0; i+3 < len(data); i += 4 {
		var v uint32
		if le {
			v = uint32(data[i]) | uint32(data[i+1])<<8 |
				uint32(data[i+2])<<16 | uint32(data[i+3])<<24
		} else {
			v = uint32(data[i])<<24 | uint32(data[i+1])<<16 |
				uint32(data[i+2])<<8 | uint32(data[i])
		}
		if v > 0x10FFFF || (v >= 0xD800 && v <= 0xDFFF) {
			if errors == "" || errors == "strict" {
				return "", newUnicodeDecodeError(enc, data, i, i+4, "code point not in range(0x110000)")
			}
			sb.WriteRune(0xfffd)
			continue
		}
		sb.WriteRune(rune(v))
	}
	return sb.String(), nil
}

func newUnicodeDecodeError(enc string, b []byte, start, end int, reason string) *pyError {
	e := newExc("UnicodeDecodeError",
		strVal(enc), &pyBytesT{v: b}, intFromInt64(int64(start)),
		intFromInt64(int64(end)), strVal(reason))
	e.encoding = enc
	e.object = &pyBytesT{v: b}
	e.start = start
	e.end = end
	e.reason = reason
	return raiseErr(e)
}

// encodeString encodes a string with the given codec, as str.encode does.
func encodeString(s, encoding, errors string) ([]byte, error) {
	if encoding == "" {
		encoding = "utf-8"
	}
	enc, ok := normalizeCodec(encoding)
	if !ok {
		return nil, raiseLookupErr("unknown encoding: %s", encoding)
	}
	switch enc {
	case "utf-8":
		return []byte(s), nil
	case "utf-8-sig":
		return append([]byte{0xEF, 0xBB, 0xBF}, []byte(s)...), nil
	case "ascii":
		var out []byte
		for _, r := range s {
			if r < 0x80 {
				out = append(out, byte(r))
				continue
			}
			switch errors {
			case "", "strict":
				return nil, newUnicodeEncodeError("ascii", s, r, "ordinal not in range(128)")
			case "ignore":
			case "replace":
				out = append(out, '?')
			case "backslashreplace":
				if r < 0x100 {
					out = append(out, []byte(goSprintf("\\x%02x", r))...)
				} else if r < 0x10000 {
					out = append(out, []byte(goSprintf("\\u%04x", r))...)
				} else {
					out = append(out, []byte(goSprintf("\\U%08x", r))...)
				}
			case "xmlcharrefreplace":
				out = append(out, []byte(goSprintf("&#%d;", r))...)
			default:
				return nil, raiseValueErr("unknown error handler: %s", errors)
			}
		}
		return out, nil
	case "latin-1":
		var out []byte
		for _, r := range s {
			if r > 0xFF {
				switch errors {
				case "", "strict":
					return nil, newUnicodeEncodeError("latin-1", s, r, "ordinal not in range(256)")
				case "ignore":
					continue
				case "replace":
					out = append(out, '?')
				case "backslashreplace":
					out = append(out, []byte(goSprintf("\\x%02x", r))...)
				case "xmlcharrefreplace":
					out = append(out, []byte(goSprintf("&#%d;", r))...)
				}
				continue
			}
			out = append(out, byte(r))
		}
		return out, nil
	case "cp1252":
		var out []byte
		for _, r := range s {
			if r < 0x80 {
				out = append(out, byte(r))
				continue
			}
			if b, ok := cp1252Reverse[r]; ok {
				out = append(out, b)
				continue
			}
			switch errors {
			case "", "strict":
				return nil, newUnicodeEncodeError("cp1252", s, r, "char maps to <undefined>")
			case "ignore":
			case "replace":
				out = append(out, '?')
			case "backslashreplace":
				out = append(out, []byte(goSprintf("\\x%02x", r))...)
			case "xmlcharrefreplace":
				out = append(out, []byte(goSprintf("&#%d;", r))...)
			default:
				return nil, raiseValueErr("unknown error handler: %s", errors)
			}
		}
		return out, nil
	case "utf-16", "utf-16-le", "utf-16-be":
		return encodeUTF16(s, enc, errors)
	case "utf-32", "utf-32-le", "utf-32-be":
		return encodeUTF32(s, enc, errors)
	}
	return nil, raiseLookupErr("unknown encoding: %s", encoding)
}

func newUnicodeEncodeError(enc, s string, r rune, reason string) *pyError {
	start := strings.Index(s, string(r))
	if start < 0 {
		start = 0
	}
	e := newExc("UnicodeEncodeError", strVal(enc), strVal(s),
		intFromInt64(int64(start)), intFromInt64(int64(start+len(string(r)))), strVal(reason))
	return raiseErr(e)
}

func encodeUTF16(s, enc, errors string) ([]byte, error) {
	var out []byte
	le := enc == "utf-16-le"
	if enc == "utf-16" {
		if le {
			out = append(out, 0xFF, 0xFE)
		} else {
			out = append(out, 0xFE, 0xFF)
		}
	}
	for _, r := range s {
		if r >= 0x10000 {
			r -= 0x10000
			u1 := uint16(0xD800 + (r >> 10))
			u2 := uint16(0xDC00 + (r & 0x3FF))
			if le || enc == "utf-16" && le {
				out = append(out, byte(u1), byte(u1>>8), byte(u2), byte(u2>>8))
			} else {
				out = append(out, byte(u1>>8), byte(u1), byte(u2>>8), byte(u2))
			}
			continue
		}
		u := uint16(r)
		if le {
			out = append(out, byte(u), byte(u>>8))
		} else {
			out = append(out, byte(u>>8), byte(u))
		}
	}
	return out, nil
}

func encodeUTF32(s, enc, errors string) ([]byte, error) {
	var out []byte
	le := enc == "utf-32-le"
	if enc == "utf-32" {
		if le {
			out = append(out, 0xFF, 0xFE, 0, 0)
		} else {
			out = append(out, 0, 0, 0xFE, 0xFF)
		}
	}
	for _, r := range s {
		v := uint32(r)
		if le {
			out = append(out, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
		} else {
			out = append(out, byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
		}
	}
	return out, nil
}

func raiseLookupErr(format string, args ...interface{}) *pyError {
	return raiseErr(newExc("LookupError", strVal(goSprintf(format, args...))))
}
