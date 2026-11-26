// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpx

import (
	"errors"
	"strings"
)

// Protocol-level errors, mapped to responses by the connection loop.
var (
	errBadRequest     = errors.New("bad request")
	errTooManyHeaders = errors.New("too many headers")
)

// maxURILength is the greatest accepted request target length.
const maxURILength = 65534

// Request is a parsed HTTP/1.x request.
type Request struct {
	// Method is the request method as received (case-sensitive).
	Method string
	// Target is the raw request target as received.
	Target string
	// Path is the request path (no query, no fragment).
	Path string
	// RawQuery is the query string without the leading '?'.
	RawQuery string
	// Proto is "HTTP/1.1" or "HTTP/1.0".
	Proto string
	// Header holds the request headers.
	Header *Header
	// Body reads the request payload, enforcing the size limit.
	Body *Body
	// connectionType describes how the connection is handled.
	connectionType connectionType
}

// connectionType mirrors the reference's ConnectionType enum.
type connectionType int

const (
	// connectionKeepAlive keeps the connection open after the response.
	connectionKeepAlive connectionType = iota
	// connectionClose closes the connection after the response.
	connectionClose
	// connectionUpgrade echoes "upgrade" in the response and closes.
	connectionUpgrade
)

// parseRequest tries to parse one request out of buf.
//
// It returns a request (nil when more data is needed), the number of bytes
// of buf that belong to the request, and a protocol error. The parsing
// mirrors httparse as used by the reference: LF alone is a valid line
// ending, header names must be RFC 7230 tokens, the request line must have
// exactly three space-separated parts, and the version must be exactly
// HTTP/1.0 or HTTP/1.1.

// scanPartialHead validates the bytes of a request head that is not complete
// yet. The reference's parser rejects some bytes as it reads them - an invalid
// method token, an empty target, an unexpected version byte, a lone CR or a
// forbidden header byte - and those errors are reported before the rest of the
// head arrives. It returns nil while the bytes can still form a valid head.
func scanPartialHead(buf []byte) error {
	const (
		inEmpty = iota
		inEmptyBreak
		inMethod
		inTarget
		inVersion
		inVersionMinor
		inLineBreak
		inHeadEndBreak
		inHeaderStart
		inHeaderName
		inHeaderValue
	)
	const version = "HTTP/1."
	headers := 0
	nameStart := 0
	targetStart := 0
	versionStart := 0
	state := inEmpty
	for pos := 0; pos < len(buf); {
		c := buf[pos]
		switch state {
		case inEmpty:
			switch {
			case c == '\n':
				pos++
			case c == '\r':
				state = inEmptyBreak
				pos++
			case isMethodChar(c):
				state = inMethod
				pos++
			default:
				return errBadRequest
			}
		case inEmptyBreak:
			if c != '\n' {
				return errBadRequest
			}
			state = inEmpty
			pos++
		case inMethod:
			switch {
			case c == ' ':
				targetStart = pos + 1
				state = inTarget
				pos++
			case isMethodChar(c):
				pos++
			default:
				return errBadRequest
			}
		case inTarget:
			switch {
			case c == ' ':
				if pos == targetStart {
					// The target may not be empty.
					return errBadRequest
				}
				versionStart = pos + 1
				state = inVersion
				pos++
			case isTargetChar(c):
				pos++
			default:
				return errBadRequest
			}
		case inVersion:
			i := pos - versionStart
			if i >= len(version) {
				state = inVersionMinor
				continue
			}
			if c != version[i] {
				return errBadRequest
			}
			pos++
		case inVersionMinor:
			if c != '0' && c != '1' {
				return errBadRequest
			}
			state = inHeaderStart
			pos++
		case inHeaderStart:
			switch {
			case c == '\n':
				// An empty line ends the header block.
				return nil
			case c == '\r':
				state = inLineBreak
				pos++
			case isTokenChar(c):
				if headers >= maxHeaders {
					return errTooManyHeaders
				}
				headers++
				nameStart = pos
				state = inHeaderName
				pos++
			default:
				return errBadRequest
			}
		case inLineBreak:
			if c != '\n' {
				return errBadRequest
			}
			state = inHeaderStart
			pos++
		case inHeaderName:
			switch {
			case c == ':':
				if pos == nameStart {
					// The name may not be empty.
					return errBadRequest
				}
				state = inHeaderValue
				pos++
			case isTokenChar(c):
				pos++
			default:
				return errBadRequest
			}
		case inHeaderValue:
			switch {
			case c == '\n':
				state = inHeaderStart
				pos++
			case c == '\r':
				state = inLineBreak
				pos++
			case c == '\t', c >= 0x20 && c <= 0x7e, c >= 0x80:
				pos++
			default:
				return errBadRequest
			}
		}
	}
	return nil
}

func parseRequest(buf []byte) (*Request, int, error) {
	pos := 0

	// Reject bytes the reference's parser already rejects, even in a head
	// that is not complete yet.
	if err := scanPartialHead(buf); err != nil {
		return nil, 0, err
	}

	// Skip any empty lines before the request line.
	for {
		idx := lineIndex(buf[pos:])
		if idx < 0 {
			return nil, 0, nil
		}
		if lineIsEmpty(buf[pos:], idx) {
			pos += idx + 1
			continue
		}
		break
	}

	idx := lineIndex(buf[pos:])
	method, target, proto, ok := parseRequestLine(lineContent(buf[pos:]))
	if !ok {
		return nil, 0, errBadRequest
	}
	if len(target) > maxURILength {
		return nil, 0, errBadRequest
	}
	pos += idx + 1

	header := &Header{}
	contentLength := int64(-1)
	sawContentLength := false
	chunked := false
	sawTransferEncoding := false
	hasExpect := false
	headerCount := 0

	for {
		idx := lineIndex(buf[pos:])
		if idx < 0 {
			return nil, 0, nil
		}
		// An empty line ends the header block.
		if lineIsEmpty(buf[pos:], idx) {
			pos += idx + 1
			req, err := assembleRequest(method, target, proto, header,
				contentLength, chunked, hasExpect)
			if err != nil {
				return nil, 0, err
			}
			return req, pos, nil
		}
		if headerCount >= maxHeaders {
			return nil, 0, errTooManyHeaders
		}
		name, value, valid := parseHeaderLine(lineContent(buf[pos:]))
		if !valid {
			return nil, 0, errBadRequest
		}
		header.Add(name, value)
		headerCount++
		pos += idx + 1

		switch strings.ToLower(name) {
		case "content-length":
			length, ok := parseContentLength(value)
			if !ok || sawContentLength {
				return nil, 0, errBadRequest
			}
			sawContentLength = true
			contentLength = length
		case "transfer-encoding":
			if sawTransferEncoding || !strings.EqualFold(value, "chunked") {
				return nil, 0, errBadRequest
			}
			sawTransferEncoding = true
			chunked = true
		case "expect":
			if strings.EqualFold(value, "100-continue") {
				hasExpect = true
			}
		}
	}
}

// lineIndex returns the offset of the LF that ends the current line, or -1
// when no complete line is buffered.
func lineIndex(buf []byte) int {
	for i, c := range buf {
		if c == '\n' {
			return i
		}
	}
	return -1
}

// lineContent returns the current line of buf without its terminator and
// without a trailing CR.
func lineContent(buf []byte) []byte {
	idx := lineIndex(buf)
	line := buf[:idx]
	if len(line) > 0 && line[len(line)-1] == '\r' {
		line = line[:len(line)-1]
	}
	return line
}

// lineIsEmpty reports whether the line ending at offset idx in buf has no
// content: either a lone LF or a CRLF.
func lineIsEmpty(buf []byte, idx int) bool {
	if idx == 0 {
		return true
	}
	return idx == 1 && buf[0] == '\r'
}

// parseRequestLine parses "METHOD SP TARGET SP PROTO" from a line without
// its terminator.
func parseRequestLine(line []byte) (string, string, string, bool) {
	sp1 := -1
	for i, c := range line {
		if c == ' ' {
			sp1 = i
			break
		}
	}
	if sp1 <= 0 {
		return "", "", "", false
	}
	method := line[:sp1]
	if !isMethodToken(method) {
		return "", "", "", false
	}
	rest := line[sp1+1:]
	sp2 := -1
	for i, c := range rest {
		if c == ' ' {
			sp2 = i
			break
		}
	}
	if sp2 <= 0 {
		return "", "", "", false
	}
	target := rest[:sp2]
	proto := rest[sp2+1:]
	if string(proto) != "HTTP/1.1" && string(proto) != "HTTP/1.0" {
		return "", "", "", false
	}
	return string(method), string(target), string(proto), true
}

// isMethodToken reports whether b is a valid method name. The reference's
// parser accepts letters, digits and "!*+-.^_`|~" only.
func isMethodToken(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	for _, c := range b {
		if !isMethodChar(c) {
			return false
		}
	}
	return true
}

func isMethodChar(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	}
	switch c {
	case '!', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	}
	return false
}

// isTargetChar reports whether c may appear in a request target as the
// reference's parser scans it: everything printable, plus obs-text.
func isTargetChar(c byte) bool {
	return (c >= 0x21 && c <= 0x7e) || c >= 0x80
}

// isTokenChar reports whether c may appear in a header field name.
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

// parseHeaderLine parses "Name: value" from a line without its terminator.
func parseHeaderLine(line []byte) (string, string, bool) {
	colon := -1
	for i, c := range line {
		if c == ':' {
			colon = i
			break
		}
		if c == ' ' || c == '\t' || c == '\r' {
			// Whitespace before the colon is invalid.
			return "", "", false
		}
		if !isTokenChar(c) {
			return "", "", false
		}
	}
	if colon <= 0 {
		return "", "", false
	}
	name := line[:colon]
	value := trimHeaderValue(string(line[colon+1:]))
	// Control characters other than HTAB are rejected in values.
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c == '\t' {
			continue
		}
		if c < 0x20 || c == 0x7f {
			return "", "", false
		}
	}
	return string(name), value, true
}

// parseContentLength parses a Content-Length value.
func parseContentLength(value string) (int64, bool) {
	var n int64
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
		if n > 1<<48 {
			return 0, false
		}
	}
	return n, true
}

// assembleRequest builds a Request from the parsed pieces.
func assembleRequest(method, target, proto string, header *Header, contentLength int64, chunked, hasExpect bool) (*Request, error) {
	path, rawQuery, valid := splitTarget(target)
	if !valid {
		return nil, errBadRequest
	}
	req := &Request{
		Method:   method,
		Target:   target,
		Path:     path,
		RawQuery: rawQuery,
		Proto:    proto,
		Header:   header,
		Body:     newBody(contentLength, chunked),
	}
	req.Body.expectContinue = hasExpect
	req.connectionType = connectionFromHeader(proto, header)
	return req, nil
}

// connectionFromHeader resolves the connection type for the request.
func connectionFromHeader(proto string, header *Header) connectionType {
	value := trimHeaderValue(header.Get("connection"))
	switch strings.ToLower(value) {
	case "close":
		return connectionClose
	case "upgrade":
		return connectionUpgrade
	case "keep-alive":
		return connectionKeepAlive
	}
	if proto == "HTTP/1.0" {
		return connectionClose
	}
	return connectionKeepAlive
}

// splitTarget resolves a request target to a path and a raw query, using the
// same rules as the reference's URI parser:
//
//   - "*" is the asterisk form;
//   - a target starting with '/' is an origin-form path (characters are
//     restricted to visible US-ASCII except '<', '>' and '`') plus an
//     optional query and fragment;
//   - a target with a valid "scheme://" prefix is an absolute form; the
//     authority must be non-empty and valid, and the path defaults to "/";
//   - anything else is an authority form: the whole target must be a valid
//     authority (no '/', '?' or '#') and the path is empty.
//
// The third return value reports whether the target is valid.
func splitTarget(target string) (string, string, bool) {
	if target == "" {
		return "", "", false
	}
	if target == "*" {
		return "*", "", true
	}
	if target[0] == '/' {
		// Origin form.
		if idx := strings.IndexByte(target, '#'); idx >= 0 {
			target = target[:idx]
		}
		if idx := strings.IndexByte(target, '?'); idx >= 0 {
			path := target[:idx]
			if !isValidPath(path) {
				return "", "", false
			}
			return path, target[idx+1:], true
		}
		if !isValidPath(target) {
			return "", "", false
		}
		return target, "", true
	}

	// Absolute form: a valid scheme followed by "://".
	if idx := strings.Index(target, "://"); idx > 0 && isValidScheme(target[:idx]) {
		rest := target[idx+3:]
		authority := rest
		cut := strings.IndexAny(rest, "/?#")
		if cut >= 0 {
			authority = rest[:cut]
		}
		if !isValidAuthority(authority) {
			return "", "", false
		}
		if cut < 0 {
			// No path, query or fragment: the path is the root.
			return "/", "", true
		}
		rest = rest[cut:]
		if rest[0] == '?' {
			query := rest[1:]
			if end := strings.IndexByte(query, '#'); end >= 0 {
				query = query[:end]
			}
			return "/", query, true
		}
		if rest[0] == '#' {
			return "/", "", true
		}
		// Path (with optional query and fragment).
		if end := strings.IndexByte(rest, '#'); end >= 0 {
			rest = rest[:end]
		}
		if end := strings.IndexByte(rest, '?'); end >= 0 {
			if !isValidPath(rest[:end]) {
				return "", "", false
			}
			return rest[:end], rest[end+1:], true
		}
		if !isValidPath(rest) {
			return "", "", false
		}
		return rest, "", true
	}

	// Authority form: the target must be a bare authority.
	if !isValidAuthority(target) {
		return "", "", false
	}
	// An empty path is treated as "/" when routing.
	return "", "", true
}

// isValidPath reports whether the origin-form path contains only characters
// accepted by the reference parser.
func isValidPath(path string) bool {
	for i := 0; i < len(path); i++ {
		c := path[i]
		if c < 0x21 || c > 0x7e {
			return false
		}
		if c == '<' || c == '>' || c == '`' {
			return false
		}
	}
	return true
}

// isValidAuthority reports whether s is a valid authority. The reference's
// parser rejects space, '"', '#', '%', '/', '<', '>', '?', '\\', '^', '`',
// '{', '|' and '}' as well as empty authorities.
func isValidAuthority(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x21 || c > 0x7e {
			return false
		}
		switch c {
		case '"', '#', '%', '/', '<', '>', '?', '\\', '^', '`', '{', '|', '}':
			return false
		}
	}
	return true
}

// isValidScheme reports whether s is a valid URI scheme.
func isValidScheme(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9', c == '+', c == '-', c == '.':
			if i == 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}
