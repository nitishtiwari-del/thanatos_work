// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package httpx implements the HTTP/1.x server the application runs on. It
// reproduces the request limits, framing and error replies of the actix-http
// server the original was built on.
package httpx

import (
	"strings"
)

// Protocol limits, mirroring actix-http's decoder.
const (
	// maxHeaders is the maximum number of request headers.
	maxHeaders = 96
	// maxTargetLen is the maximum length of the request-target.
	maxTargetLen = 65534
	// maxHeadSize caps the bytes buffered while a request head is parsed.
	maxHeadSize = 131072
	// maxPayloadSize is the maximum request payload the handlers accept.
	maxPayloadSize = 262144
)

// Request is a parsed HTTP request head. The body is streamed separately.
type Request struct {
	Method string
	Target string // the raw request-target as received
	Path   string // the raw path (target without the query)
	Query  string // the raw query string
	Proto  string // "HTTP/1.1" or "HTTP/1.0"
	// Headers preserves the order and the duplicates of the received headers.
	Headers []Header
	// Param is the path segment captured by the route pattern, for the routes
	// whose pattern ends in one.
	Param string
	// Tail is the undecoded remainder below a mount point, for the handlers
	// registered with Mount.
	Tail string
	// Session carries the request's session, which the application middleware
	// loads before the request is routed.
	Session Session
	// Body gives the handler access to the request payload.
	Body *Body
}

// Session is the cookie backed state a handler reads and writes; the session
// store of the application provides it.
type Session interface {
	// Get returns the value of an entry, reporting whether it existed.
	Get(key string) (string, bool)
	// Insert stores a value, marking the session for a cookie update.
	Insert(key, value string)
	// Remove deletes an entry, reporting whether it existed.
	Remove(key string) bool
}

// Header is a single request header.
type Header struct {
	Name string // as received, without the colon
	// Value is the header value with a single leading space or tab removed,
	// which is what actix keeps.
	Value string
}

// Get returns the value of the first header with the given name (compared
// case-insensitively), or "".
func (r *Request) Get(name string) string {
	for _, h := range r.Headers {
		if strings.EqualFold(h.Name, name) {
			return h.Value
		}
	}
	return ""
}

// Has reports whether a header with the name is present, even when its value
// is empty.
func (r *Request) Has(name string) bool {
	for _, h := range r.Headers {
		if strings.EqualFold(h.Name, name) {
			return true
		}
	}
	return false
}

// GetAll returns every value of the headers with the given name, in order.
func (r *Request) GetAll(name string) []string {
	var out []string
	for _, h := range r.Headers {
		if strings.EqualFold(h.Name, name) {
			out = append(out, h.Value)
		}
	}
	return out
}

// last returns the value of the last header with the given name, which is what
// actix's connection handling looks at.
func (r *Request) last(name string) (string, bool) {
	found := false
	last := ""
	for _, h := range r.Headers {
		if strings.EqualFold(h.Name, name) {
			found = true
			last = h.Value
		}
	}
	return last, found
}

// IsHTTP10 reports whether the request used HTTP/1.0.
func (r *Request) IsHTTP10() bool {
	return r.Proto == "HTTP/1.0"
}

// isHead reports whether this is a HEAD request.
func (r *Request) isHead() bool {
	return r.Method == "HEAD"
}

// wantsClose reports whether the request asked to close the connection. Only an
// exact "close" in the last Connection header counts, like actix-http.
func (r *Request) wantsClose() bool {
	v, ok := r.last("Connection")
	if !ok {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(v), "close")
}

// wantsKeepAlive reports whether the request explicitly asked for a persistent
// connection, which HTTP/1.0 clients must do.
func (r *Request) wantsKeepAlive() bool {
	v, ok := r.last("Connection")
	if !ok {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(v), "keep-alive")
}

// expectsContinue reports whether the client asked for an interim reply.
func (r *Request) expectsContinue() bool {
	return strings.EqualFold(r.Get("Expect"), "100-continue")
}

// Response is a finished HTTP response.
type Response struct {
	Status int
	Reason string
	Header []Header
	// Body is the already encoded response body.
	Body []byte
	// headOnly suppresses the body on the wire, as a HEAD reply needs.
	headOnly bool
	// dropContentLength makes the writer omit the content-length header,
	// as actix does for 304 replies.
	dropContentLength bool
	// Truncated marks a reply whose body could not be produced, like the one
	// for a directory; the connection is closed after it.
	Truncated bool
}

// DropContentLength makes the writer omit the content-length header, which is
// what actix does for replies that carry none, like a 304.
func (r *Response) DropContentLength() {
	r.dropContentLength = true
}

// UnsetHeader removes every header with the given name.
func (r *Response) UnsetHeader(name string) {
	out := r.Header[:0]
	for _, h := range r.Header {
		if !strings.EqualFold(h.Name, name) {
			out = append(out, h)
		}
	}
	r.Header = out
}

// SetHeader replaces every header with the given name.
func (r *Response) SetHeader(name, value string) {
	out := r.Header[:0]
	for _, h := range r.Header {
		if !strings.EqualFold(h.Name, name) {
			out = append(out, h)
		}
	}
	r.Header = out
	r.Header = append(r.Header, Header{Name: name, Value: value})
}

// AddHeader appends a header without removing existing ones.
func (r *Response) AddHeader(name, value string) {
	r.Header = append(r.Header, Header{Name: name, Value: value})
}

// GetHeader returns the first header with the given name, or "".
func (r *Response) GetHeader(name string) string {
	for _, h := range r.Header {
		if strings.EqualFold(h.Name, name) {
			return h.Value
		}
	}
	return ""
}

// HasHeader reports whether the header is present.
func (r *Response) HasHeader(name string) bool {
	for _, h := range r.Header {
		if strings.EqualFold(h.Name, name) {
			return true
		}
	}
	return false
}

// NewResponse builds a response with the canonical reason phrase.
func NewResponse(status int, body []byte) *Response {
	return &Response{Status: status, Reason: Reason(status), Body: body}
}

// NewText builds a response with a text/plain body.
func NewText(status int, body string) *Response {
	resp := NewResponse(status, []byte(body))
	resp.SetHeader("content-type", "text/plain")
	return resp
}

// NewPlain builds a response with a text/plain body and the UTF-8 charset
// actix uses for its own error pages.
func NewPlain(status int, body string) *Response {
	resp := NewResponse(status, []byte(body))
	resp.SetHeader("content-type", "text/plain; charset=utf-8")
	return resp
}

// NewJSON builds a response with an application/json body.
func NewJSON(status int, body string) *Response {
	resp := NewResponse(status, []byte(body))
	resp.SetHeader("content-type", "application/json")
	return resp
}

// NewNoContentType builds a response with a body but no content-type, which is
// what actix produces for .body() without a content_type() call.
func NewNoContentType(status int, body string) *Response {
	return NewResponse(status, []byte(body))
}

// Reason returns the canonical reason phrase of a status code, matching the
// http crate's list.
func Reason(status int) string {
	if s, ok := reasons[status]; ok {
		return s
	}
	return ""
}

// reasons holds the reason phrases of the statuses the server can emit.
var reasons = map[int]string{
	100: "Continue",
	200: "OK",
	201: "Created",
	204: "No Content",
	206: "Partial Content",
	301: "Moved Permanently",
	302: "Found",
	303: "See Other",
	304: "Not Modified",
	307: "Temporary Redirect",
	308: "Permanent Redirect",
	400: "Bad Request",
	401: "Unauthorized",
	403: "Forbidden",
	404: "Not Found",
	405: "Method Not Allowed",
	406: "Not Acceptable",
	408: "Request Timeout",
	409: "Conflict",
	411: "Length Required",
	412: "Precondition Failed",
	413: "Payload Too Large",
	414: "URI Too Long",
	415: "Unsupported Media Type",
	416: "Range Not Satisfiable",
	417: "Expectation Failed",
	421: "Misdirected Request",
	422: "Unprocessable Entity",
	426: "Upgrade Required",
	429: "Too Many Requests",
	431: "Request Header Fields Too Large",
	451: "Unavailable For Legal Reasons",
	500: "Internal Server Error",
	501: "Not Implemented",
	502: "Bad Gateway",
	503: "Service Unavailable",
	504: "Gateway Timeout",
	505: "HTTP Version Not Supported",
}
