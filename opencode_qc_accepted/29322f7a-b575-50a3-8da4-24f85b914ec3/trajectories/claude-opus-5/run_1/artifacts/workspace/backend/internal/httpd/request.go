// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpd

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

// Limits mirroring the ones used by the original server's HTTP implementation.
const (
	maxHeaders    = 96
	maxHeadSize   = 131072
	maxPayload    = 262144
	chunkSizeBits = 64
)

// Request is a parsed HTTP/1.x request.
type Request struct {
	Method    string
	Target    string // request target as received
	Minor     int    // HTTP minor version (0 or 1)
	Header    Header
	Path      string // path part of the target, fragment removed
	RawQuery  string // query part of the target, without '?'
	HasBody   bool   // a request body was announced
	chunked   bool
	length    int64
	expect100 bool
	body      []byte
	bodyRead  bool
	bodyErr   error
	reader    *bufio.Reader
	wrote100  func()
}

type parseError struct {
	status int
}

func (e parseError) Error() string {
	return "malformed request"
}

var (
	errBadRequest  = parseError{status: 400}
	errHeaderLarge = parseError{status: 431}
)

// payload errors surfaced to clients by the body extractors
var (
	errPayloadIncomplete = errors.New("payload reached EOF before completing: None")
	errPayloadTooLarge   = errors.New("payload reached size limit")
)

func isTokenChar(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	}
	switch c {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	}
	return false
}

// isTargetChar reports whether c may appear in a request target. The set is the
// one accepted by the original server: visible ASCII except '<', '>' and '`'.
func isTargetChar(c byte) bool {
	if c <= 0x20 || c >= 0x7F {
		return false
	}
	switch c {
	case '<', '>', '`':
		return false
	}
	return true
}

func isHeaderValueChar(c byte) bool {
	return c == '\t' || (c >= 0x20 && c != 0x7F)
}

// readLine reads a single header line terminated by LF, tolerating a missing CR
// and enforcing the total head size limit.
func readLine(r *bufio.Reader, used *int) (string, error) {
	var sb strings.Builder
	for {
		c, err := r.ReadByte()
		if err != nil {
			return "", err
		}
		*used++
		if *used > maxHeadSize {
			return "", errHeaderLarge
		}
		if c == '\n' {
			s := sb.String()
			return strings.TrimSuffix(s, "\r"), nil
		}
		sb.WriteByte(c)
	}
}

// ReadRequest parses one request head from r. It returns io.EOF when the
// connection was closed before a request line started.
func ReadRequest(r *bufio.Reader) (*Request, error) {
	used := 0
	var line string
	for {
		l, err := readLine(r, &used)
		if err != nil {
			return nil, err
		}
		if l != "" {
			line = l
			break
		}
		// leading empty lines are skipped, as httparse does
	}

	method, rest, ok := strings.Cut(line, " ")
	if !ok || method == "" {
		return nil, errBadRequest
	}
	for i := 0; i < len(method); i++ {
		if !isTokenChar(method[i]) {
			return nil, errBadRequest
		}
	}
	target, version, ok := strings.Cut(rest, " ")
	if !ok || target == "" {
		return nil, errBadRequest
	}
	for i := 0; i < len(target); i++ {
		if !isTargetChar(target[i]) {
			return nil, errBadRequest
		}
	}
	var minor int
	switch version {
	case "HTTP/1.1":
		minor = 1
	case "HTTP/1.0":
		minor = 0
	default:
		return nil, errBadRequest
	}

	req := &Request{Method: method, Target: target, Minor: minor, reader: r}
	for {
		l, err := readLine(r, &used)
		if err != nil {
			return nil, err
		}
		if l == "" {
			break
		}
		if len(req.Header) >= maxHeaders {
			return nil, errHeaderLarge
		}
		name, value, ok := strings.Cut(l, ":")
		if !ok || name == "" {
			return nil, errBadRequest
		}
		for i := 0; i < len(name); i++ {
			if !isTokenChar(name[i]) {
				return nil, errBadRequest
			}
		}
		for i := 0; i < len(value); i++ {
			if !isHeaderValueChar(value[i]) {
				return nil, errBadRequest
			}
		}
		req.Header.Add(name, strings.Trim(value, " \t"))
	}

	if err := req.parseTarget(); err != nil {
		return nil, err
	}
	if err := req.parseBodyFraming(); err != nil {
		return nil, err
	}
	for _, v := range req.Header.All("Expect") {
		if strings.EqualFold(strings.TrimSpace(v), "100-continue") {
			req.expect100 = true
		}
	}
	return req, nil
}

// parseTarget splits the request target into path and query, dropping any
// fragment, and validates the forms the original server accepts.
func (r *Request) parseTarget() error {
	target := r.Target
	if target == "*" {
		r.Path = "*"
		return nil
	}
	if !strings.HasPrefix(target, "/") {
		// absolute-form or authority-form
		if i := strings.Index(target, "://"); i > 0 {
			rest := target[i+3:]
			if j := strings.IndexAny(rest, "/?#"); j >= 0 {
				target = rest[j:]
				if target[0] != '/' {
					target = "/" + target
				}
			} else {
				target = "/"
			}
		} else if r.Method == "CONNECT" {
			r.Path = ""
			return nil
		} else {
			return errBadRequest
		}
	}
	if i := strings.IndexByte(target, '#'); i >= 0 {
		target = target[:i]
	}
	path, query, found := strings.Cut(target, "?")
	r.Path = path
	if found {
		r.RawQuery = query
	}
	return nil
}

func (r *Request) parseBodyFraming() error {
	te := r.Header.All("Transfer-Encoding")
	cl := r.Header.All("Content-Length")
	if len(te) > 0 {
		if len(cl) > 0 {
			return errBadRequest
		}
		for _, v := range te {
			if !strings.EqualFold(strings.TrimSpace(v), "chunked") {
				return errBadRequest
			}
		}
		r.chunked = true
		r.HasBody = true
		return nil
	}
	if len(cl) > 1 {
		return errBadRequest
	}
	if len(cl) == 1 {
		n, err := strconv.ParseUint(strings.TrimSpace(cl[0]), 10, 63)
		if err != nil {
			return errBadRequest
		}
		r.length = int64(n)
		r.HasBody = n > 0
	}
	return nil
}

// Expect100 reports whether the client asked for a 100-continue interim reply.
func (r *Request) Expect100() bool { return r.expect100 }

// KeepAlive reports whether the connection may be reused after this request.
func (r *Request) KeepAlive() bool {
	for _, v := range r.Header.All("Connection") {
		for _, tok := range strings.Split(v, ",") {
			tok = strings.TrimSpace(tok)
			if strings.EqualFold(tok, "close") {
				return false
			}
			if strings.EqualFold(tok, "keep-alive") {
				return true
			}
		}
	}
	return r.Minor == 1
}

// explicitKeepAlive reports whether the client asked to keep an HTTP/1.0
// connection alive.
func (r *Request) explicitKeepAlive() bool {
	for _, v := range r.Header.All("Connection") {
		for _, tok := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(tok), "keep-alive") {
				return true
			}
		}
	}
	return false
}

// BodyConsumed reports whether the request body no longer stands in the way of
// reusing the connection: either it was read, or reading it failed and the
// failure was reported to the client.
func (r *Request) BodyConsumed() bool {
	return r.bodyRead || r.bodyErr != nil || !r.HasBody
}

// Body reads and returns the whole request body. The result is cached; the
// payload size limit of the original server is enforced.
func (r *Request) Body() ([]byte, error) {
	if r.bodyRead || r.bodyErr != nil {
		return r.body, r.bodyErr
	}
	r.bodyRead = true
	if r.wrote100 != nil {
		r.wrote100()
	}
	if r.chunked {
		r.body, r.bodyErr = readChunked(r.reader)
	} else if r.length > 0 {
		if r.length > maxPayload {
			r.bodyErr = errPayloadTooLarge
			r.bodyRead = false
			return nil, r.bodyErr
		}
		buf := make([]byte, r.length)
		if _, err := io.ReadFull(r.reader, buf); err != nil {
			r.bodyErr = errPayloadIncomplete
			r.bodyRead = false
			return nil, r.bodyErr
		}
		r.body = buf
	}
	if r.bodyErr != nil {
		r.bodyRead = false
	}
	return r.body, r.bodyErr
}

// drainLimit caps how much of an unread payload is discarded before closing a
// connection, so that clients see a clean shutdown instead of a reset.
const drainLimit = 1 << 20

// Drain discards the part of the payload that was not read, so that the
// connection can be closed without resetting it.
func (r *Request) Drain() {
	if !r.HasBody || r.bodyRead || r.bodyErr != nil || r.chunked {
		return
	}
	io.CopyN(io.Discard, r.reader, min(r.length, drainLimit))
}

// readChunked decodes a chunked payload, rejecting trailers just like the
// original server does.
func readChunked(r *bufio.Reader) ([]byte, error) {
	var out []byte
	for {
		line, err := readChunkLine(r)
		if err != nil {
			return nil, errPayloadIncomplete
		}
		sizeStr := line
		if i := strings.IndexByte(sizeStr, ';'); i >= 0 {
			sizeStr = sizeStr[:i]
		}
		sizeStr = strings.TrimSpace(sizeStr)
		size, err := strconv.ParseUint(sizeStr, 16, 63)
		if err != nil {
			return nil, errPayloadIncomplete
		}
		if size == 0 {
			end, err := readChunkLine(r)
			if err != nil || end != "" {
				return nil, errPayloadIncomplete
			}
			return out, nil
		}
		if uint64(len(out))+size > maxPayload {
			return nil, errPayloadTooLarge
		}
		buf := make([]byte, size)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, errPayloadIncomplete
		}
		if end, err := readChunkLine(r); err != nil || end != "" {
			return nil, errPayloadIncomplete
		}
		out = append(out, buf...)
	}
}

func readChunkLine(r *bufio.Reader) (string, error) {
	var sb strings.Builder
	for {
		c, err := r.ReadByte()
		if err != nil {
			return "", err
		}
		if c == '\n' {
			return strings.TrimSuffix(sb.String(), "\r"), nil
		}
		if sb.Len() > 64 {
			return "", errPayloadIncomplete
		}
		sb.WriteByte(c)
	}
}
