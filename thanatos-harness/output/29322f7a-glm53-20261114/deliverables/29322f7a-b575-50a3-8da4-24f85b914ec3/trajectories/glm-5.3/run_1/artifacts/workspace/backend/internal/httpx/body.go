// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpx

import (
	"errors"
	"io"
	"unicode/utf8"
)

// Payload errors reported to handlers, with messages matching the reference.
var (
	ErrPayloadTooLarge   = errors.New(PayloadLimitError)
	ErrPayloadIncomplete = errors.New(PayloadIncompleteError)
	ErrBodyUTF8          = errors.New(EncodingError)
)

// Body reads a request payload, decoding content-length or chunked framing
// and enforcing the payload size limit.
type Body struct {
	conn *conn
	// remaining is the number of unread bytes of the body (or of the
	// current chunk, for chunked bodies).
	remaining int64
	// chunked selects the chunked framing.
	chunked bool
	// finished reports that the payload has been fully consumed.
	finished bool
	// sent counts the bytes handed to the consumer.
	sent int64
	// limitHit reports an overflow of the payload size limit.
	limitHit bool
	// expectContinue requests a 100 Continue before the payload is read.
	expectContinue bool
	// draining marks a payload that is being discarded on connection close,
	// where the payload size limit no longer applies.
	draining bool
}

// newBody prepares a payload reader for the given framing.
func newBody(contentLength int64, chunked bool) *Body {
	b := &Body{chunked: chunked}
	if !chunked {
		if contentLength < 0 {
			contentLength = 0
		}
		b.remaining = contentLength
		if contentLength == 0 {
			b.finished = true
		}
	}
	return b
}

// Read implements io.Reader for the payload.
func (b *Body) Read(p []byte) (int, error) {
	if b.limitHit {
		return 0, ErrPayloadTooLarge
	}
	if b.finished {
		return 0, io.EOF
	}
	if err := b.conn.sendContinue(b.expectContinue); err != nil {
		return 0, err
	}
	if !b.chunked {
		if b.remaining == 0 {
			b.finished = true
			return 0, io.EOF
		}
		want := int64(len(p))
		if want > b.remaining {
			want = b.remaining
		}
		n, err := b.conn.readRaw(p[:want])
		b.consumed(n)
		b.remaining -= int64(n)
		if n == 0 && err == io.EOF {
			b.conn.closePayload()
			return 0, ErrPayloadIncomplete
		}
		if b.limitHit {
			return n, ErrPayloadTooLarge
		}
		if err != nil {
			return n, err
		}
		return n, nil
	}

	// Chunked framing.
	if b.remaining == 0 {
		if err := b.nextChunk(); err != nil {
			return 0, err
		}
		if b.finished {
			return 0, io.EOF
		}
	}
	want := int64(len(p))
	if want > b.remaining {
		want = b.remaining
	}
	n, err := b.conn.readRaw(p[:want])
	b.consumed(n)
	b.remaining -= int64(n)
	if n == 0 && err == io.EOF && b.remaining > 0 {
		// The payload ended inside a chunk.
		b.conn.closePayload()
		return 0, ErrPayloadIncomplete
	}
	if b.remaining == 0 {
		if endErr := b.expectChunkEnd(); endErr != nil {
			return n, endErr
		}
	}
	if b.limitHit {
		return n, ErrPayloadTooLarge
	}
	if err != nil {
		return n, err
	}
	return n, nil
}

// nextChunk reads the next chunk header; it finishes the payload when the
// chunk size is zero.
func (b *Body) nextChunk() error {
	line, err := b.conn.readLine()
	if err != nil {
		b.conn.closePayload()
		return ErrPayloadIncomplete
	}
	size, ok := parseChunkSize(line)
	if !ok {
		b.conn.closePayload()
		return ErrPayloadIncomplete
	}
	if size == 0 {
		// The reference expects the terminating CRLF and rejects trailers.
		if err := b.expectChunkEnd(); err != nil {
			return err
		}
		b.finished = true
		return nil
	}
	b.remaining = size
	return nil
}

// expectChunkEnd consumes the CRLF that terminates a chunk or the chunked
// body.
func (b *Body) expectChunkEnd() error {
	line, err := b.conn.readLine()
	if err != nil {
		b.conn.closePayload()
		return ErrPayloadIncomplete
	}
	if len(line) != 0 {
		b.conn.closePayload()
		return ErrPayloadIncomplete
	}
	return nil
}

// consumed accounts for n bytes handed to the consumer, enforcing the limit.
func (b *Body) consumed(n int) {
	if b.draining {
		// A payload being discarded does not count towards the limit.
		return
	}
	b.sent += int64(n)
	if b.sent > maxPayloadSize {
		b.limitHit = true
		b.conn.closePayload()
	}
}

// parseChunkSize parses a chunk size line the way httparse does: hex digits
// followed by optional horizontal whitespace or an extension, terminated by
// the CRLF that readLine has already stripped.
func parseChunkSize(line []byte) (int64, bool) {
	pos := 0
	var size int64
	digits := 0
	for pos < len(line) {
		c := line[pos]
		var v int64
		switch {
		case c >= '0' && c <= '9':
			v = int64(c - '0')
		case c >= 'a' && c <= 'f':
			v = int64(c-'a') + 10
		case c >= 'A' && c <= 'F':
			v = int64(c-'A') + 10
		default:
			goto digitsEnd
		}
		size = size*16 + v
		if size > 1<<48 {
			return 0, false
		}
		pos++
		digits++
	}
digitsEnd:
	if digits == 0 {
		return 0, false
	}
	for pos < len(line) && (line[pos] == ' ' || line[pos] == '\t') {
		pos++
	}
	if pos < len(line) {
		if line[pos] != ';' {
			return 0, false
		}
		for i := pos; i < len(line); i++ {
			if line[i] == '\r' {
				return 0, false
			}
		}
	}
	return size, true
}

// Discard consumes the rest of the payload so that the connection can be
// reused for the next request.
func (b *Body) Discard() error {
	if b.limitHit {
		return ErrPayloadTooLarge
	}
	if b.finished {
		return nil
	}
	if err := b.conn.sendContinue(b.expectContinue); err != nil {
		return err
	}
	buf := make([]byte, 32*1024)
	for {
		n, err := b.Read(buf)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrPayloadIncomplete
		}
	}
}

// Drain consumes the rest of the payload on connection close, where the
// payload size limit no longer applies. It stops at the first failure: the
// connection is closing anyway.
func (b *Body) Drain() {
	b.draining = true
	if b.finished || b.limitHit {
		return
	}
	_ = b.conn.sendContinue(b.expectContinue)
	buf := make([]byte, 32*1024)
	for {
		n, err := b.Read(buf)
		if n == 0 || err != nil {
			return
		}
	}
}

// ReadAll returns the whole payload.
func (b *Body) ReadAll() ([]byte, error) {
	if err := b.conn.sendContinue(b.expectContinue); err != nil {
		return nil, err
	}
	buf := make([]byte, 0, 4096)
	tmp := make([]byte, 8192)
	for {
		n, err := b.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
		}
		if err == io.EOF {
			return buf, nil
		}
		if err != nil {
			return buf, err
		}
	}
}

// ReadAllString returns the payload as a string, failing on invalid UTF-8
// the way the reference's String extractor does.
func (b *Body) ReadAllString() (string, error) {
	data, err := b.ReadAll()
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) {
		return "", ErrBodyUTF8
	}
	return string(data), nil
}
