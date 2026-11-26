package yaml

import "strings"

// reader determines the encoding of a stream, converts it to code points,
// checks that every character is allowed and appends a NUL.
type reader struct {
	name     string
	buffer   []rune
	pointer  int
	index    int
	line     int
	column   int
	encoding *string
}

// newReader is Reader(stream) for the two kinds of stream in scope: a str and a
// bytes object.
func newReader(stream any) *reader {
	r := &reader{}
	switch s := stream.(type) {
	case string:
		r.name = "<unicode string>"
		text := pyRunes(s)
		r.checkPrintable(text)
		r.buffer = append(text, 0)
	case []byte:
		r.name = "<byte string>"
		r.determineEncoding(s)
	default:
		raise(&PyError{Class: "AttributeError",
			Msg: "'" + pyTypeName(stream) + "' object has no attribute 'read'"})
	}
	return r
}

var (
	bomUTF16LE = "\xff\xfe"
	bomUTF16BE = "\xfe\xff"
)

func (r *reader) determineEncoding(raw []byte) {
	var text []rune
	var fail *decodeFailure
	switch {
	case strings.HasPrefix(string(raw), bomUTF16LE):
		r.encoding = str("utf-16-le")
		text, fail = decodeUTF16(raw, true)
	case strings.HasPrefix(string(raw), bomUTF16BE):
		r.encoding = str("utf-16-be")
		text, fail = decodeUTF16(raw, false)
	default:
		r.encoding = str("utf-8")
		text, fail = decodeUTF8(raw)
	}
	if fail != nil {
		// Python indexes the raw buffer, which yields an int.
		raise(&ReaderError{Name: r.name, Position: fail.start,
			Character: int(raw[fail.start]), Encoding: fail.encoding, Reason: fail.reason})
	}
	r.checkPrintable(text)
	r.buffer = append(text, 0)
}

// checkPrintable is check_printable: the characters YAML allows in a stream.
func (r *reader) checkPrintable(text []rune) {
	for i, ch := range text {
		if isAllowedCharacter(ch) {
			continue
		}
		position := r.index + (len(r.buffer) - r.pointer) + i
		raise(&ReaderError{Name: r.name, Position: position, Character: int(ch),
			Encoding: "unicode", Reason: "special characters are not allowed"})
	}
}

func isAllowedCharacter(ch rune) bool {
	switch {
	case ch == 0x09 || ch == 0x0A || ch == 0x0D || ch == 0x85:
		return true
	case ch >= 0x20 && ch <= 0x7E:
		return true
	case ch >= 0xA0 && ch <= 0xD7FF:
		return true
	case ch >= 0xE000 && ch <= 0xFFFD:
		return true
	case ch >= 0x10000 && ch <= 0x10FFFF:
		return true
	}
	return false
}

// peek is reader.peek(index).
func (r *reader) peek(index int) rune {
	i := r.pointer + index
	if i < 0 || i >= len(r.buffer) {
		raise(&PyError{Class: "IndexError", Msg: "string index out of range"})
	}
	return r.buffer[i]
}

// prefix is reader.prefix(length), which a Python slice shortens at the end of
// the buffer.
func (r *reader) prefix(length int) []rune {
	end := r.pointer + length
	if end > len(r.buffer) {
		end = len(r.buffer)
	}
	return r.buffer[r.pointer:end]
}

// forward is reader.forward(length).
func (r *reader) forward(length int) {
	for ; length > 0; length-- {
		ch := r.peek(0)
		r.pointer++
		r.index++
		if ch == '\n' || ch == 0x85 || ch == 0x2028 || ch == 0x2029 ||
			(ch == '\r' && r.peek(0) != '\n') {
			r.line++
			r.column = 0
		} else if ch != 0xFEFF {
			r.column++
		}
	}
}

// getMark is reader.get_mark().
func (r *reader) getMark() *Mark {
	return &Mark{Name: r.name, Index: r.index, Line: r.line, Column: r.column,
		Buffer: r.buffer, Pointer: r.pointer}
}
