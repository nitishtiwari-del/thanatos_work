// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package httpx implements the HTTP/1.x wire protocol with the same
// observable behaviour as the original actix-based server: request parsing
// (including its quirks and limits), payload handling with a 256 KiB limit,
// keep-alive, pipelining, 100-continue, timeouts and response writing.
package httpx

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// errIdleTimeout marks a read deadline that elapsed before a request
// arrived.
var errIdleTimeout = errors.New("request timeout")

// Handler processes a request and returns a response. The returned response
// must never be nil.
type Handler func(*Request) *Response

// Server accepts connections and dispatches requests to a Handler.
type Server struct {
	// Addr is the address to listen on, e.g. "0.0.0.0:4567".
	Addr string
	// Handler processes each request.
	Handler Handler

	listener net.Listener
	mu       sync.Mutex
	closed   bool
}

// Listen binds the server's address.
func (s *Server) Listen() error {
	listener, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.listener = listener
	s.mu.Unlock()
	return nil
}

// Serve accepts connections until the listener is closed.
func (s *Server) Serve() error {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			s.mu.Lock()
			closed := s.closed
			s.mu.Unlock()
			if closed {
				return nil
			}
			return err
		}
		go s.handleConn(conn)
	}
}

// Close stops accepting new connections.
func (s *Server) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}

// statusText returns the reason phrase for a status code, matching the http
// crate's canonical reasons.
func statusText(code int) string {
	switch code {
	case 200:
		return "OK"
	case 201:
		return "Created"
	case 204:
		return "No Content"
	case 206:
		return "Partial Content"
	case 301:
		return "Moved Permanently"
	case 302:
		return "Found"
	case 304:
		return "Not Modified"
	case 307:
		return "Temporary Redirect"
	case 308:
		return "Permanent Redirect"
	case 400:
		return "Bad Request"
	case 401:
		return "Unauthorized"
	case 403:
		return "Forbidden"
	case 404:
		return "Not Found"
	case 405:
		return "Method Not Allowed"
	case 406:
		return "Not Acceptable"
	case 408:
		return "Request Timeout"
	case 413:
		return "Payload Too Large"
	case 416:
		return "Range Not Satisfiable"
	case 431:
		return "Request Header Fields Too Large"
	case 500:
		return "Internal Server Error"
	default:
		return ""
	}
}

// handleConn runs the request loop for one connection.
func (s *Server) handleConn(nc net.Conn) {
	c := &conn{
		server: s,
		nc:     nc,
		reader: bufio.NewReaderSize(nc, 16384),
	}
	defer func() { _ = nc.Close() }()
	c.run()
}

// conn holds the per-connection state.
type conn struct {
	server *Server
	nc     net.Conn
	reader *bufio.Reader
	// pending holds bytes read from the socket that are not part of the
	// request head being parsed.
	pending []byte
	// continueSent tracks whether 100 Continue was already written.
	continueSent bool
	// bodyBroken marks a payload that can no longer be consumed.
	bodyBroken bool
	// writeErr records a failure to write a response.
	writeErr error
}

// run services requests on the connection until it is closed.
func (c *conn) run() {
	first := true
	for {
		req, reqErr, complete := c.nextRequest(first)
		if reqErr != nil {
			// A protocol error is answered with an empty-body response
			// (431 for too many headers, 400 otherwise) and closes.
			status := 400
			if errors.Is(reqErr, errTooManyHeaders) {
				status = 431
			}
			c.writeResponse(nil, protocolError(status), true)
			return
		}
		if !complete {
			if first && errors.Is(reqErr, errIdleTimeout) {
				// The first request did not arrive in time: reply 408 and
				// close. A peer that closed the connection is answered with
				// silence, as the reference does.
				c.writeResponse(nil, protocolError(408), true)
			}
			return
		}
		first = false

		req.Body.conn = c
		resp := c.server.Handler(req)
		if resp == nil {
			resp = protocolError(500)
		}

		// Decide whether the connection survives this response. The
		// reference closes the connection unless the request payload was
		// fully consumed by the handler.
		closeConn := c.bodyBroken || !req.Body.finished || req.Body.limitHit
		switch req.connectionType {
		case connectionClose, connectionUpgrade:
			closeConn = true
		}
		c.writeResponse(req, resp, closeConn)
		if c.writeErr != nil {
			return
		}
		if closeConn {
			if len(c.pending) > 0 {
				// Bytes already read from the socket are still served: the
				// reference only closes once its buffer is drained.
				continue
			}
			// The reference drains an unread payload before closing, so its
			// close is graceful. Draining has no deadline of its own.
			_ = c.nc.SetReadDeadline(time.Time{})
			req.Body.Drain()
			return
		}
	}
}

// protocolError builds the empty-body response used for protocol failures.
func protocolError(status int) *Response {
	return &Response{StatusCode: status, Header: &Header{}, Body: EmptyBody()}
}

// nextRequest reads a complete request from the connection. The first
// request must arrive within the request timeout, which partial data does
// not reset; later requests are held for the keep-alive timeout, which any
// received byte cancels.
func (c *conn) nextRequest(first bool) (*Request, error, bool) {
	_ = c.nc.SetReadDeadline(time.Now().Add(requestTimeout))

	// Bytes read past the previous request start the next one.
	pending := c.pending
	c.pending = nil
	for {
		req, consumed, err := parseRequest(pending)
		if err != nil {
			return nil, err, false
		}
		if req != nil {
			c.pending = pending[consumed:]
			_ = c.nc.SetReadDeadline(time.Time{})
			return req, nil, true
		}
		buf := make([]byte, 16384)
		n, readErr := c.reader.Read(buf)
		if n > 0 {
			if !first {
				// Any byte cancels the idle deadline for later requests.
				_ = c.nc.SetReadDeadline(time.Time{})
			}
			pending = append(pending, buf[:n]...)
			continue
		}
		if readErr != nil {
			// A timeout ends the connection with a 408 when nothing of the
			// request arrived; a peer that closed the connection is answered
			// with silence, as the reference does.
			if errors.Is(readErr, os.ErrDeadlineExceeded) {
				return nil, errIdleTimeout, false
			}
			return nil, nil, false
		}
	}
}

// sendContinue writes the 100 Continue interim response once, when the
// request asked for it.
func (c *conn) sendContinue(expect bool) error {
	if !expect || c.continueSent {
		return nil
	}
	c.continueSent = true
	_, err := c.nc.Write([]byte("HTTP/1.1 100 Continue\r\n\r\n"))
	return err
}

// readRaw reads up to len(p) payload bytes from the connection.
func (c *conn) readRaw(p []byte) (int, error) {
	if len(c.pending) > 0 {
		n := copy(p, c.pending)
		c.pending = c.pending[n:]
		return n, nil
	}
	n, err := c.reader.Read(p)
	if err == io.EOF {
		return n, io.EOF
	}
	if err != nil {
		return 0, err
	}
	return n, nil
}

// readLine reads one CRLF-terminated line, returning it without the
// terminator.
func (c *conn) readLine() ([]byte, error) {
	for {
		idx := lineIndex(c.pending)
		if idx >= 0 {
			line := lineContent(c.pending)
			c.pending = c.pending[idx+1:]
			return line, nil
		}
		buf := make([]byte, 4096)
		n, err := c.reader.Read(buf)
		if n > 0 {
			c.pending = append(c.pending, buf[:n]...)
			continue
		}
		if err != nil {
			return nil, err
		}
	}
}

// closePayload marks the payload as unusable.
func (c *conn) closePayload() {
	c.bodyBroken = true
}

// writeResponse writes a response to the connection.
func (c *conn) writeResponse(req *Request, resp *Response, closeConn bool) {
	proto := "HTTP/1.1"
	if req != nil {
		proto = req.Proto
	}

	var head strings.Builder
	fmt.Fprintf(&head, "%s %d %s\r\n", proto, resp.StatusCode, statusText(resp.StatusCode))

	var body BodyProvider
	if resp.Body == nil {
		body = EmptyBody()
	} else {
		body = resp.Body
	}
	length, known := body.Len()

	if known && resp.StatusCode != 304 && !resp.noContentLength {
		head.WriteString("content-length: ")
		head.WriteString(strconv.FormatInt(length, 10))
		head.WriteString("\r\n")
	} else if !known {
		head.WriteString("transfer-encoding: chunked\r\n")
	}

	upgrade := req != nil && req.connectionType == connectionUpgrade && proto == "HTTP/1.1"
	switch {
	case upgrade:
		head.WriteString("connection: upgrade\r\n")
	case closeConn && proto == "HTTP/1.1":
		head.WriteString("connection: close\r\n")
	case !closeConn && proto == "HTTP/1.0":
		head.WriteString("connection: keep-alive\r\n")
	}

	for _, e := range resp.Header.Entries() {
		head.WriteString(e.key)
		head.WriteString(": ")
		head.WriteString(e.value)
		head.WriteString("\r\n")
	}
	head.WriteString("date: ")
	head.WriteString(time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT"))
	head.WriteString("\r\n\r\n")

	if _, err := c.nc.Write([]byte(head.String())); err != nil {
		c.writeErr = err
		releaseBody(body)
		return
	}

	if resp.StatusCode == 304 || (req != nil && req.Method == "HEAD") {
		releaseBody(body)
		return
	}

	if !known {
		err := writeChunkedBody(c.nc, body)
		if err != nil {
			c.writeErr = err
		}
		releaseBody(body)
		return
	}

	if length > 0 {
		if err := body.WriteBody(c.nc); err != nil {
			c.writeErr = err
		}
	}
	releaseBody(body)
}

// releaseBody closes any resource held by the body provider.
func releaseBody(body BodyProvider) {
	if closer, ok := body.(io.Closer); ok {
		_ = closer.Close()
	}
}

// writeChunkedBody writes a body of unknown length using chunked encoding.
func writeChunkedBody(w io.Writer, body BodyProvider) error {
	reader := bodyReader(body)
	buf := make([]byte, 32*1024)
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			if _, werr := fmt.Fprintf(w, "%x\r\n", n); werr != nil {
				return werr
			}
			if _, werr := w.Write(buf[:n]); werr != nil {
				return werr
			}
			if _, werr := w.Write([]byte("\r\n")); werr != nil {
				return werr
			}
		}
		if err != nil {
			if err == io.EOF {
				_, werr := w.Write([]byte("0\r\n\r\n"))
				return werr
			}
			return err
		}
		if n == 0 && err == nil {
			return nil
		}
	}
}

// bodyReader adapts a BodyProvider to an io.Reader.
func bodyReader(body BodyProvider) io.Reader {
	switch b := body.(type) {
	case BytesBody:
		return &byteSliceReader{data: b}
	case StreamBody:
		return b.Reader
	case SectionBody:
		return io.LimitReader(b.Reader, b.Length)
	default:
		return strings.NewReader("")
	}
}

type byteSliceReader struct {
	data []byte
	pos  int
}

func (r *byteSliceReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}
