package yaml

// readerState is the part of a loader that decodes and positions the stream.
type readerState struct {
	name      string
	hasRaw    bool
	rawBuffer []byte
	decoder   func([]byte, bool) (string, int, *decodeError)
	encoding  string
	buffer    []rune
	pointer   int
	index     int
	line      int
	column    int
	eof       bool
}

// newReaderState is Reader.__init__ for a str or a bytes stream.
func newReaderState(stream any) *readerState {
	r := &readerState{eof: true}
	switch s := stream.(type) {
	case string:
		r.name = "<unicode string>"
		r.checkPrintable(decodePyString(s))
		r.buffer = append(decodePyString(s), 0)
	case []byte:
		r.name = "<byte string>"
		r.hasRaw = true
		r.rawBuffer = s
		r.determineEncoding()
	default:
		// Streams other than str and bytes are out of scope; Python reads
		// from the object, which has no read method here.
		r.name = "<file>"
		r.eof = false
		throw(&PyError{Class: "AttributeError",
			Msg: "'" + pyTypeName(stream) + "' object has no attribute 'read'"})
	}
	return r
}

func (r *readerState) checkPrintable(rs []rune) {
	for i, c := range rs {
		if !isReaderPrintable(c) {
			position := r.index + (len(r.buffer) - r.pointer) + i
			throw(&ReaderError{Name: r.name, Position: position, Character: int(c),
				Encoding: "unicode", Reason: "special characters are not allowed"})
		}
	}
}

func isReaderPrintable(r rune) bool {
	switch {
	case r == 0x09 || r == 0x0A || r == 0x0D:
		return true
	case r >= 0x20 && r <= 0x7E:
		return true
	case r == 0x85:
		return true
	case r >= 0xA0 && r <= 0xD7FF:
		return true
	case r >= 0xE000 && r <= 0xFFFD:
		return true
	case r >= 0x10000 && r <= 0x10FFFF:
		return true
	}
	return false
}

func (r *readerState) determineEncoding() {
	little := len(r.rawBuffer) >= 2 && r.rawBuffer[0] == 0xFF && r.rawBuffer[1] == 0xFE
	big := len(r.rawBuffer) >= 2 && r.rawBuffer[0] == 0xFE && r.rawBuffer[1] == 0xFF
	switch {
	case little:
		r.decoder = func(b []byte, final bool) (string, int, *decodeError) {
			return decodeUTF16(b, true, final)
		}
		r.encoding = "utf-16-le"
	case big:
		r.decoder = func(b []byte, final bool) (string, int, *decodeError) {
			return decodeUTF16(b, false, final)
		}
		r.encoding = "utf-16-be"
	default:
		r.decoder = func(b []byte, final bool) (string, int, *decodeError) {
			return decodeUTF8(b, final)
		}
		r.encoding = "utf-8"
	}
	r.update(1)
}

// peek returns the code point at the given offset from the current position.
func (r *readerState) peek(index int) rune {
	p := r.pointer + index
	if p >= 0 && p < len(r.buffer) {
		return r.buffer[p]
	}
	r.update(index + 1)
	p = r.pointer + index
	if p >= 0 && p < len(r.buffer) {
		return r.buffer[p]
	}
	return 0
}

// prefix returns the next length code points.
func (r *readerState) prefix(length int) []rune {
	if r.pointer+length >= len(r.buffer) {
		r.update(length)
	}
	end := r.pointer + length
	if end > len(r.buffer) {
		end = len(r.buffer)
	}
	if r.pointer >= end {
		return nil
	}
	return r.buffer[r.pointer:end]
}

func (r *readerState) prefixString(length int) string {
	return encodePyRunes(r.prefix(length))
}

// forward moves length code points ahead, counting lines and columns.
func (r *readerState) forward(length int) {
	if r.pointer+length+1 >= len(r.buffer) {
		r.update(length + 1)
	}
	for ; length > 0; length-- {
		ch := rune(0)
		if r.pointer < len(r.buffer) {
			ch = r.buffer[r.pointer]
		}
		r.pointer++
		r.index++
		next := rune(0)
		if r.pointer < len(r.buffer) {
			next = r.buffer[r.pointer]
		}
		if ch == '\n' || ch == 0x85 || ch == 0x2028 || ch == 0x2029 ||
			(ch == '\r' && next != '\n') {
			r.line++
			r.column = 0
		} else if ch != 0xFEFF {
			r.column++
		}
	}
}

func (r *readerState) getMark() *Mark {
	return &Mark{Name: r.name, Index: r.index, Line: r.line, Column: r.column,
		Buffer: r.buffer, Pointer: r.pointer}
}

func (r *readerState) update(length int) {
	if !r.hasRaw {
		return
	}
	if r.pointer > 0 {
		r.buffer = r.buffer[r.pointer:]
		r.pointer = 0
	}
	for len(r.buffer) < length {
		data, converted, derr := r.decoder(r.rawBuffer, r.eof)
		if derr != nil {
			character := 0
			if derr.start < len(r.rawBuffer) {
				character = int(r.rawBuffer[derr.start])
			}
			throw(&ReaderError{Name: r.name, Position: derr.start, Character: character,
				Encoding: derr.encoding, Reason: derr.reason})
		}
		rs := decodePyString(data)
		r.checkPrintable(rs)
		r.buffer = append(r.buffer, rs...)
		r.rawBuffer = r.rawBuffer[converted:]
		if r.eof {
			r.buffer = append(r.buffer, 0)
			r.hasRaw = false
			break
		}
	}
}
