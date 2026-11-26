// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpx

import (
	"bytes"
	"io"
	"strings"
)

// Response is what a handler produces. The body may be a byte slice, a
// section of a file, or a stream of unknown length (which is written with
// chunked transfer-encoding).
type Response struct {
	StatusCode int
	Header     *Header
	Body       BodyProvider
	// noContentLength suppresses the content-length header even for a
	// known body size.
	noContentLength bool
}

// BodyProvider supplies the response body and its length when known.
type BodyProvider interface {
	// Len returns the body length and true when the length is known.
	Len() (int64, bool)
	// WriteTo writes the body to w.
	WriteBody(w io.Writer) error
}

// BytesBody is an in-memory body.
type BytesBody []byte

// Len implements BodyProvider.
func (b BytesBody) Len() (int64, bool) { return int64(len(b)), true }

// WriteBody implements BodyProvider.
func (b BytesBody) WriteBody(w io.Writer) error {
	_, err := w.Write(b)
	return err
}

// emptyBody is the empty response body.
type emptyBody struct{}

// Len implements BodyProvider.
func (emptyBody) Len() (int64, bool) { return 0, true }

// WriteBody implements BodyProvider.
func (emptyBody) WriteBody(w io.Writer) error { return nil }

// EmptyBody returns a body with no bytes.
func EmptyBody() BodyProvider { return emptyBody{} }

// SectionBody reads a slice of an open file.
type SectionBody struct {
	Reader io.Reader
	Length int64
}

// Len implements BodyProvider.
func (b SectionBody) Len() (int64, bool) { return b.Length, true }

// WriteBody implements BodyProvider.
func (b SectionBody) WriteBody(w io.Writer) error {
	_, err := io.Copy(w, io.LimitReader(b.Reader, b.Length))
	return err
}

// StreamBody has an unknown length and is written with chunked encoding.
type StreamBody struct {
	Reader io.Reader
}

// Len implements BodyProvider.
func (b StreamBody) Len() (int64, bool) { return 0, false }

// WriteBody implements BodyProvider.
func (b StreamBody) WriteBody(w io.Writer) error {
	_, err := io.Copy(w, b.Reader)
	return err
}

// NewResponse creates a response with the given status.
func NewResponse(status int) *Response {
	return &Response{StatusCode: status, Header: &Header{}}
}

// WithBody sets the response body.
func (r *Response) WithBody(body BodyProvider) *Response {
	r.Body = body
	return r
}

// WithHeader adds a header to the response.
func (r *Response) WithHeader(key, value string) *Response {
	r.Header.Add(key, value)
	return r
}

// Bytes builds a response with an in-memory body.
func Bytes(status int, contentType string, body []byte) *Response {
	resp := NewResponse(status)
	if contentType != "" {
		resp.Header.Add("content-type", contentType)
	}
	resp.Body = BytesBody(body)
	return resp
}

// Text builds a text/plain response, mirroring the reference's
// `.content_type("text/plain")`.
func Text(status int, body string) *Response {
	return Bytes(status, "text/plain", []byte(body))
}

// ErrorText builds the text/plain; charset=utf-8 response the reference
// produces for its error helpers (actix's ErrorXXX functions).
func ErrorText(status int, body string) *Response {
	return Bytes(status, "text/plain; charset=utf-8", []byte(body))
}

// UseChunkedBody replaces the body with a memory buffer served with chunked
// transfer-encoding, the way a streaming middleware output is written.
func (r *Response) UseChunkedBody(buf *bytes.Buffer) {
	r.Body = StreamBody{Reader: buf}
}

// NotModified builds a 304 response that carries the file headers but no
// content-length.
func NotModified(header *Header) *Response {
	return &Response{StatusCode: 304, Header: header, noContentLength: true, Body: EmptyBody()}
}

// PlainText builds a response with no content-type header at all.
func PlainText(status int, body string) *Response {
	return Bytes(status, "", []byte(body))
}

// trimHeaderValue removes optional surrounding whitespace the way the
// reference's header parser does.
func trimHeaderValue(v string) string {
	return strings.Trim(v, " \t")
}
