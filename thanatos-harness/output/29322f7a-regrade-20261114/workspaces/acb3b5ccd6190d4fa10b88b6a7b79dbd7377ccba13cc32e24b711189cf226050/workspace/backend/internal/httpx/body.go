// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpx

import (
	"errors"
	"strconv"
	"strings"
)

// Payload errors, reported with the bodies actix uses.
var (
	// ErrPayloadTooLarge is reported as "413 Payload Too Large".
	ErrPayloadTooLarge = errors.New("payload reached size limit")
	// ErrInvalidUTF8 is reported as "400 Can not decode body".
	ErrInvalidUTF8 = errors.New("can not decode body")
	// ErrIncomplete is reported as "400 payload reached EOF before completing:
	// None", which is what a payload cut short, an invalid chunked framing and
	// a trailer after the last chunk all produce.
	ErrIncomplete = errors.New("payload reached EOF before completing: None")
	// ErrConnClosed means the peer went away while the payload streamed.
	ErrConnClosed = errors.New("connection closed")
)

// Body frames the request payload. It is consumed on demand: a handler that
// never reads it leaves the framing open, which the connection loop turns into
// a closed connection the way actix does.
type Body struct {
	conn    *conn
	chunked bool
	length  int64
	// consumed records whether the framing was fully read.
	consumed bool
}

// ReadAll consumes the payload, enforcing the payload limit. The bytes read
// are returned, or one of the payload errors.
func (b *Body) ReadAll() ([]byte, error) {
	if b == nil {
		return nil, nil
	}
	if !b.chunked && b.length > maxPayloadSize {
		return nil, ErrPayloadTooLarge
	}
	if !b.chunked {
		data, err := b.conn.readExactly(int(b.length))
		if err != nil {
			b.consumed = true
			return nil, ErrIncomplete
		}
		b.consumed = true
		return data, nil
	}
	return b.readChunked(true)
}

// ReadString reads the payload and validates it as UTF-8, the way the String
// extractor of actix-web does.
func (b *Body) ReadString() (string, error) {
	if b == nil {
		return "", nil
	}
	data, err := b.ReadAll()
	if err != nil {
		return "", err
	}
	if !validUTF8(data) {
		return "", ErrInvalidUTF8
	}
	return string(data), nil
}

// drain discards the remainder of a chunked payload, keeping the connection
// usable. Length framed payloads cannot be skipped, so the connection closes
// instead when they were not consumed.
func (b *Body) drain() {
	if b == nil || b.consumed || !b.chunked {
		return
	}
	_, _ = b.readChunked(false)
}

// readChunked decodes the chunked framing. When collect is false the chunk data
// is discarded and no limit is enforced, mirroring the way actix keeps reading
// to find the end of the request.
func (b *Body) readChunked(collect bool) ([]byte, error) {
	var out []byte
	total := 0
	for {
		line, err := b.conn.readLine()
		if err != nil {
			return nil, ErrIncomplete
		}
		line = strings.TrimSpace(line)
		if semi := strings.IndexByte(line, ';'); semi >= 0 {
			line = line[:semi]
		}
		size, err := strconv.ParseInt(line, 16, 64)
		if err != nil || size < 0 {
			// The original does not recover from a chunk size it cannot read.
			return nil, ErrIncomplete
		}
		if size == 0 {
			// After the last chunk only the final empty line is accepted; a
			// trailer, the original does not support, ends the payload.
			trailer, err := b.conn.readLine()
			if err != nil {
				return nil, ErrIncomplete
			}
			if trailer != "" {
				return nil, ErrIncomplete
			}
			b.consumed = true
			return out, nil
		}
		total += int(size)
		if collect && total > maxPayloadSize {
			return nil, ErrPayloadTooLarge
		}
		data, err := b.conn.readExactly(int(size))
		if err != nil {
			return nil, ErrIncomplete
		}
		// Consume the CRLF that follows the chunk data.
		if _, err := b.conn.readExactly(2); err != nil {
			return nil, ErrIncomplete
		}
		if collect {
			out = append(out, data...)
		}
	}
}

// validUTF8 reports whether data is valid UTF-8.
func validUTF8(data []byte) bool {
	i := 0
	for i < len(data) {
		c := data[i]
		switch {
		case c < 0x80:
			i++
		case c&0xE0 == 0xC0:
			if i+1 >= len(data) || data[i+1]&0xC0 != 0x80 {
				return false
			}
			i += 2
		case c&0xF0 == 0xE0:
			if i+2 >= len(data) || data[i+1]&0xC0 != 0x80 || data[i+2]&0xC0 != 0x80 {
				return false
			}
			i += 3
		case c&0xF8 == 0xF0:
			if i+3 >= len(data) || data[i+1]&0xC0 != 0x80 || data[i+2]&0xC0 != 0x80 || data[i+3]&0xC0 != 0x80 {
				return false
			}
			i += 4
		default:
			return false
		}
	}
	return true
}
