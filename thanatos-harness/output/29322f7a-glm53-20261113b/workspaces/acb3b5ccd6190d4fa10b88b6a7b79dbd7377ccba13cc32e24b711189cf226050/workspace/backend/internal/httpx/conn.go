// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpx

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Handler processes a request and returns the response to send.
type Handler func(*Request) *Response

// Server accepts connections and dispatches requests to a handler.
type Server struct {
	Handler Handler

	ln     net.Listener
	wg     sync.WaitGroup
	mu     sync.Mutex
	conns  map[net.Conn]struct{}
	broken atomic.Bool
}

// New creates a server dispatching to handler.
func New(handler Handler) *Server {
	return &Server{Handler: handler, conns: make(map[net.Conn]struct{})}
}

// Listen binds the address; a failure is fatal for the caller.
func (s *Server) Listen(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.ln = ln
	s.mu.Unlock()
	return nil
}

// ListenOn serves on a listener the caller already bound, which is how the
// tests hand the server a port of their choosing.
func (s *Server) ListenOn(ln net.Listener) {
	s.mu.Lock()
	s.ln = ln
	s.mu.Unlock()
}

// Addr returns the address the server listens on, or the empty string.
func (s *Server) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ln == nil {
		return ""
	}
	return s.ln.Addr().String()
}

// Serve accepts connections until the listener is closed. Once the server is
// broken it holds every connection it accepts without answering it, which is
// what the original, whose worker a panic takes down, leaves behind.
func (s *Server) Serve() error {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return err
		}
		if s.broken.Load() {
			continue
		}
		s.mu.Lock()
		s.conns[conn] = struct{}{}
		s.mu.Unlock()
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			defer func() {
				s.mu.Lock()
				delete(s.conns, conn)
				s.mu.Unlock()
			}()
			s.serveConn(conn)
		}()
	}
}

// Close stops accepting and closes the listener.
func (s *Server) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ln != nil {
		return s.ln.Close()
	}
	return nil
}

// conn couples a TCP connection with its read buffer.
type conn struct {
	net.Conn
	reader *bufio.Reader
	// headBytes counts the bytes consumed while parsing a request head.
	headBytes int
	// served reports that a request of this connection was answered, which is
	// what makes the original leave the connection header out of a later
	// protocol error reply.
	served bool
}

// readLine reads one line, stripping the terminator. A lone LF terminates the
// line as well, the way actix-http's parser accepts LF-only requests.
func (c *conn) readLine() (string, error) {
	var sb []byte
	for {
		b, err := c.reader.ReadByte()
		if err != nil {
			return "", err
		}
		c.headBytes++
		if b == '\n' {
			if len(sb) > 0 && sb[len(sb)-1] == '\r' {
				sb = sb[:len(sb)-1]
			}
			return string(sb), nil
		}
		sb = append(sb, b)
		if c.headBytes >= maxHeadSize {
			return "", errTooLarge
		}
	}
}

// readExactly reads n bytes.
func (c *conn) readExactly(n int) ([]byte, error) {
	out := make([]byte, n)
	total := 0
	for total < n {
		m, err := c.reader.Read(out[total:])
		if m > 0 {
			total += m
		}
		if err != nil {
			if err == io.EOF && total == 0 && n == 0 {
				return out, nil
			}
			return nil, err
		}
	}
	return out, nil
}

// parse errors, mapped to the empty replies actix sends for them.
var (
	errBadRequest  = errors.New("bad request")
	errTooManyHdrs = errors.New("too many headers")
	errTooLarge    = errors.New("too large")
	errConnDead    = errors.New("connection closed")
)

// serveConn runs the request loop of one connection.
func (s *Server) serveConn(nc net.Conn) {
	defer func() {
		// A panic in a handler takes the worker of the original down for
		// good: it never answers again, on this connection or any other, and
		// the connection is left as it is rather than closed.
		if recover() != nil {
			s.broken.Store(true)
			return
		}
		_ = nc.Close()
	}()

	c := &conn{Conn: nc, reader: bufio.NewReaderSize(nc, 16384)}
	for {
		keep, err := s.serveRequest(c)
		if err != nil || !keep {
			return
		}
	}
}

// serveRequest parses and serves one request, reporting whether the connection
// may be reused.
func (s *Server) serveRequest(c *conn) (bool, error) {
	c.headBytes = 0
	req, err := s.readHead(c)
	if err != nil {
		switch {
		case errors.Is(err, errTooManyHdrs), errors.Is(err, errTooLarge):
			_ = writeSimple(c, 431)
		case errors.Is(err, errBadRequest):
			_ = writeSimple(c, 400)
		}
		return false, errConnDead
	}

	// Interim 100 Continue, sent whenever the client asked for it.
	if req.expectsContinue() {
		if _, err := c.Conn.Write([]byte("HTTP/1.1 100 Continue\r\n\r\n")); err != nil {
			return false, errConnDead
		}
	}

	resp := s.Handler(req)

	// A length framed payload nobody read makes the connection unusable: the
	// reply says so and the connection ends. A chunked payload is always
	// drained, so it keeps the connection usable.
	unreadFramed := req.Body != nil && !req.Body.consumed && !req.Body.chunked && req.Body.length > 0
	unreadChunked := req.Body != nil && !req.Body.consumed && req.Body.chunked

	keep := true
	if req.wantsClose() {
		keep = false
	}
	if req.IsHTTP10() && !req.wantsKeepAlive() {
		keep = false
	}
	if unreadFramed {
		keep = false
	}
	// A tunnel request leaves the protocol, so the original closes after it.
	if req.Method == "CONNECT" {
		keep = false
	}

	// The response advertises close whenever the connection ends, and also
	// when a length framed payload is still unread, exactly like actix.
	advertiseClose := !keep && !req.IsHTTP10()

	if err := writeResponse(c, req, resp, advertiseClose); err != nil {
		return false, errConnDead
	}
	c.served = true

	// Chunked payloads are always drained so the next request can be found.
	if unreadChunked {
		req.Body.drain()
		if !req.Body.consumed {
			return false, errConnDead
		}
	}
	return keep, nil
}

// readHead parses the head, reading from the socket until it is complete.
func (s *Server) readHead(c *conn) (*Request, error) {
	// Empty lines before a request are tolerated.
	for {
		b, err := c.reader.Peek(1)
		if err != nil {
			return nil, errConnDead
		}
		if b[0] == '\n' {
			_, _ = c.reader.ReadByte()
			c.headBytes++
			continue
		}
		if b[0] == '\r' {
			b2, err := c.reader.Peek(2)
			if err != nil {
				return nil, errConnDead
			}
			if b2[1] == '\n' {
				_, _ = c.reader.Discard(2)
				c.headBytes += 2
				continue
			}
			return nil, errBadRequest
		}
		// A request line starts with the method, so a byte that cannot begin
		// one is rejected right away, before the line has even ended.
		if !isHeaderNameToken(b[0]) {
			return nil, errBadRequest
		}
		break
	}

	line, err := c.readLine()
	if err != nil {
		if errors.Is(err, errTooLarge) {
			return nil, errTooLarge
		}
		return nil, errConnDead
	}
	method, target, proto, err := parseRequestLine(line)
	if err != nil {
		return nil, err
	}
	req := &Request{Method: method, Target: target, Proto: proto}

	for {
		line, err := c.readLine()
		if err != nil {
			if errors.Is(err, errTooLarge) {
				return nil, errTooLarge
			}
			return nil, errConnDead
		}
		if line == "" {
			break
		}
		if len(req.Headers) >= maxHeaders {
			return nil, errTooManyHdrs
		}
		name, value, perr := parseHeaderLine(line)
		if perr != nil {
			return nil, perr
		}
		req.Headers = append(req.Headers, Header{Name: name, Value: value})
	}

	path, query, ok := splitTarget(target)
	if !ok {
		return nil, errBadRequest
	}
	req.Path, req.Query = path, query
	body, berr := frameBody(c, req)
	if berr != nil {
		return nil, berr
	}
	req.Body = body
	return req, nil
}

// isURIToken reports whether c may appear in a request-target.
func isURIToken(c byte) bool {
	return c > ' ' && c < 0x7f
}

// isHeaderNameToken reports whether c may appear in a header name or a method,
// matching httparse's token set.
func isHeaderNameToken(c byte) bool {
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

// isHeaderValueToken reports whether c may appear in a header value: visible
// ASCII, tab, and every 8-bit byte.
func isHeaderValueToken(c byte) bool {
	if c == '\t' {
		return true
	}
	return c >= ' ' && c != 0x7f
}

// parseRequestLine splits "METHOD TARGET PROTO".
func parseRequestLine(line string) (method, target, proto string, err error) {
	sp1 := strings.IndexByte(line, ' ')
	if sp1 <= 0 {
		return "", "", "", errBadRequest
	}
	method = line[:sp1]
	rest := line[sp1+1:]
	sp2 := strings.LastIndexByte(rest, ' ')
	if sp2 <= 0 || sp2 == len(rest)-1 {
		return "", "", "", errBadRequest
	}
	target = rest[:sp2]
	proto = rest[sp2+1:]
	if proto != "HTTP/1.1" && proto != "HTTP/1.0" {
		return "", "", "", errBadRequest
	}
	if len(target) > maxTargetLen {
		return "", "", "", errBadRequest
	}
	if target == "" {
		return "", "", "", errBadRequest
	}
	for i := 0; i < len(method); i++ {
		if !isHeaderNameToken(method[i]) {
			return "", "", "", errBadRequest
		}
	}
	for i := 0; i < len(target); i++ {
		if !isURIToken(target[i]) {
			return "", "", "", errBadRequest
		}
	}
	return method, target, proto, nil
}

// parseHeaderLine splits "Name: value".
func parseHeaderLine(line string) (name, value string, err error) {
	colon := strings.IndexByte(line, ':')
	if colon <= 0 {
		return "", "", errBadRequest
	}
	name = line[:colon]
	for i := 0; i < len(name); i++ {
		if !isHeaderNameToken(name[i]) {
			return "", "", errBadRequest
		}
	}
	value = line[colon+1:]
	// A single space or tab after the colon is not part of the value.
	if len(value) > 0 && (value[0] == ' ' || value[0] == '\t') {
		value = value[1:]
	}
	for i := 0; i < len(value); i++ {
		if !isHeaderValueToken(value[i]) {
			return "", "", errBadRequest
		}
	}
	return name, value, nil
}

// splitTarget turns the request target into the path the router matches and
// the query that follows it, the way the http crate parses a URI:
//   - an asterisk names no path at all,
//   - a target starting with a slash is a path,
//   - a target with a scheme is an absolute form, of which only the path is
//     used,
//   - anything else is an authority form, which names the root path.
//
// A target that is none of these, because it holds characters a URI does not
// allow, is rejected.
func splitTarget(target string) (path, query string, ok bool) {
	if target == "" {
		return "", "", false
	}
	if target == "*" {
		return "*", "", true
	}
	if target[0] == '/' {
		path = target
	} else if schemeEnd := strings.Index(target, "://"); schemeEnd > 0 && isScheme(target[:schemeEnd]) {
		// absolute-form: scheme://authority/path?query
		rest := target[schemeEnd+3:]
		if slash := strings.IndexByte(rest, '/'); slash >= 0 {
			path = rest[slash:]
		} else {
			path = "/"
		}
	} else if isAuthority(target) {
		// authority-form: the request names the host, which is the root path.
		path = "/"
	} else {
		return "", "", false
	}
	if idx := strings.IndexByte(path, '?'); idx >= 0 {
		query = path[idx+1:]
		path = path[:idx]
	}
	return path, query, true
}

// isAuthority reports whether the target parses as the authority of a URI,
// which the http crate allows for the letters, digits and the punctuation a
// host may hold.
func isAuthority(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		case c >= 0x80:
			return false
		case c == '%':
			// A percent escape must be well formed.
			if i+2 >= len(s) || !isHexDigit(s[i+1]) || !isHexDigit(s[i+2]) {
				return false
			}
			i += 2
		case c == '[' || c == ']':
			// Brackets hold an IPv6 literal, which the target has to start with.
			if s[0] != '[' {
				return false
			}
		case strings.IndexByte("!$&'()*+,-.:;=@_~", c) >= 0:
		default:
			return false
		}
	}
	return true
}

// isHexDigit reports whether c is a hexadecimal digit of a percent escape.
func isHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// isScheme reports whether s looks like a URI scheme.
func isScheme(s string) bool {
	if s == "" {
		return false
	}
	c := s[0]
	if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isHeaderNameToken(s[i]) {
			return false
		}
	}
	return true
}

// frameBody inspects the framing headers and prepares the payload reader.
func frameBody(c *conn, req *Request) (*Body, error) {
	transferEncodings := req.GetAll("Transfer-Encoding")
	contentLengths := req.GetAll("Content-Length")

	b := &Body{conn: c}
	if len(transferEncodings) > 0 {
		if len(contentLengths) > 0 {
			return nil, errBadRequest
		}
		var value string
		for _, v := range transferEncodings {
			value = v
		}
		parts := strings.Split(strings.ToLower(strings.TrimSpace(value)), ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		if len(parts) != 1 || parts[0] != "chunked" {
			return nil, errBadRequest
		}
		b.chunked = true
		return b, nil
	}
	// A repeated Content-Length is refused even when the values agree, which
	// is what the original does.
	if len(contentLengths) > 1 {
		return nil, errBadRequest
	}
	if len(contentLengths) > 0 {
		length, perr := parseContentLength(contentLengths[len(contentLengths)-1])
		if perr != nil {
			return nil, errBadRequest
		}
		b.length = length
		return b, nil
	}
	b.consumed = true
	return b, nil
}

// parseContentLength validates a content-length header value.
func parseContentLength(value string) (int64, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return 0, errBadRequest
	}
	for i := 0; i < len(v); i++ {
		if v[i] < '0' || v[i] > '9' {
			return 0, errBadRequest
		}
	}
	var n int64
	for i := 0; i < len(v); i++ {
		n = n*10 + int64(v[i]-'0')
		if n > 1<<62 {
			return 0, errBadRequest
		}
	}
	return n, nil
}

// writeSimple writes the bare reply of a protocol error: a status line, the
// length, the date and, when nothing was answered on this connection yet, the
// notice that it ends.
func writeSimple(c *conn, status int) error {
	var sb strings.Builder
	fmt.Fprintf(&sb, "HTTP/1.1 %d %s\r\ncontent-length: 0\r\n", status, Reason(status))
	if !c.served {
		sb.WriteString("connection: close\r\n")
	}
	sb.WriteString("date: " + httpDate() + "\r\n\r\n")
	_, err := c.Conn.Write([]byte(sb.String()))
	return err
}

// writeResponse writes the response to the wire. The framing headers come
// first and the date last, the way actix-http's encoder lays them out: the
// length or the chunked marker, then the connection state, then the headers
// the application produced.
func writeResponse(c *conn, req *Request, resp *Response, advertiseClose bool) error {
	proto := "HTTP/1.1"
	if req.IsHTTP10() {
		proto = "HTTP/1.0"
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "%s %d %s\r\n", proto, resp.Status, resp.Reason)

	// The length of the body, or the chunked marker for a compressed reply.
	chunked := resp.HasHeader("transfer-encoding") && strings.EqualFold(resp.GetHeader("transfer-encoding"), "chunked")
	if chunked {
		sb.WriteString("transfer-encoding: chunked\r\n")
	} else if !resp.dropContentLength {
		if length := resp.GetHeader("content-length"); length != "" {
			fmt.Fprintf(&sb, "content-length: %s\r\n", length)
		} else {
			fmt.Fprintf(&sb, "content-length: %d\r\n", len(resp.Body))
		}
	}
	// The connection header reports how the connection continues: an HTTP/1.1
	// reply that ends the connection says so, an HTTP/1.0 reply that stays
	// open says so, and an HTTP/1.0 reply that closes says nothing, because
	// closing is what HTTP/1.0 does by itself.
	if advertiseClose && !req.IsHTTP10() {
		sb.WriteString("connection: close\r\n")
	} else if req.IsHTTP10() && req.wantsKeepAlive() && !advertiseClose {
		sb.WriteString("connection: keep-alive\r\n")
	}
	for _, h := range resp.Header {
		switch {
		case chunked && strings.EqualFold(h.Name, "transfer-encoding"):
		case strings.EqualFold(h.Name, "content-length"), strings.EqualFold(h.Name, "connection"), strings.EqualFold(h.Name, "date"):
		default:
			fmt.Fprintf(&sb, "%s: %s\r\n", h.Name, h.Value)
		}
	}
	sb.WriteString("date: " + httpDate() + "\r\n")
	sb.WriteString("\r\n")

	if _, err := c.Conn.Write([]byte(sb.String())); err != nil {
		return err
	}

	// A HEAD request never carries a body on the wire.
	if req.isHead() || resp.headOnly {
		return nil
	}

	if chunked {
		// The gzip encoder of the original flushes its ten byte header as a
		// chunk of its own before the compressed data, and the other encoders
		// emit everything they have as one chunk.
		head := resp.Body
		if strings.EqualFold(resp.GetHeader("content-encoding"), "gzip") && len(head) > 10 {
			head = head[:10]
		} else {
			head = nil
		}
		if head != nil {
			if _, err := c.Conn.Write([]byte(fmt.Sprintf("%x\r\n", len(head)))); err != nil {
				return err
			}
			if _, err := c.Conn.Write(head); err != nil {
				return err
			}
			if _, err := c.Conn.Write([]byte("\r\n")); err != nil {
				return err
			}
			return writeChunks(c, resp.Body[len(head):])
		}
		return writeChunks(c, resp.Body)
	}

	if len(resp.Body) > 0 {
		if _, err := c.Conn.Write(resp.Body); err != nil {
			return err
		}
	}
	return nil
}

// writeChunks writes the remaining compressed data as one chunk and closes the
// chunked body.
func writeChunks(c *conn, data []byte) error {
	if len(data) > 0 {
		if _, err := c.Conn.Write([]byte(fmt.Sprintf("%x\r\n", len(data)))); err != nil {
			return err
		}
		if _, err := c.Conn.Write(data); err != nil {
			return err
		}
		if _, err := c.Conn.Write([]byte("\r\n")); err != nil {
			return err
		}
	}
	if _, err := c.Conn.Write([]byte("0\r\n\r\n")); err != nil {
		return err
	}
	return nil
}

// httpDate renders the current time the way actix formats its Date header.
func httpDate() string {
	return time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
}
