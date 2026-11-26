// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package router reproduces the application router of the original: the registered
// services in order, their method guards, the fallback behaviour when only the
// method is wrong, and the default service that answers when no pattern matched.
package router

import (
	"strings"

	"chhoto-url/internal/httpx"
)

// Handler handles one request.
type Handler = httpx.Handler

// Method guards used by the registered services. An empty guard accepts every
// method, which is what the redirect service does.
const (
	MethodsGet     = "GET"
	MethodsPost    = "POST"
	MethodsPut     = "PUT"
	MethodsDelete  = "DELETE"
	MethodsGetHead = "GET HEAD"
)

// entry is one registered service. Pattern and prefix are compared against the
// request path segment by segment, after each segment has been percent-decoded,
// which is how the original's router matches. A pattern segment written as
// "{name}" captures that segment for the handler. A non-nil prefix marks a mount
// point: the request must start with those segments and the rest of the path is
// passed to the handler in the request's Tail field.
type entry struct {
	segments []string
	prefix   []string
	method   string
	handler  Handler
}

// Router holds the registered services in order and the default service, which
// the router runs without any method check once no pattern matched at all.
type Router struct {
	entries  []entry
	fallback Handler
}

// New returns an empty router using fallback for the default service.
func New(fallback Handler) *Router {
	return &Router{fallback: fallback}
}

// Handle registers a service for a pattern. A pattern segment written as
// "{name}" captures that segment, which the handler reads from the request's
// Param field.
func (r *Router) Handle(method, pattern string, handler Handler) {
	r.entries = append(r.entries, entry{
		segments: decodeAll(splitPath(pattern)),
		method:   method,
		handler:  handler,
	})
}

// HandleAny registers a service that accepts every method.
func (r *Router) HandleAny(pattern string, handler Handler) {
	r.Handle("", pattern, handler)
}

// Redirect registers a service that answers every method with a temporary
// redirect to the given path, the way the original's redirect service does.
func (r *Router) Redirect(pattern, to string) {
	r.HandleAny(pattern, func(req *httpx.Request) *httpx.Response {
		resp := httpx.NewResponse(307, nil)
		resp.SetHeader("location", to)
		return resp
	})
}

// Mount registers a service for a mount point, which the original's file
// service uses. The pattern must end with a slash: the mount matches everything
// below it, and the undecoded remainder is handed to the handler. The mount
// accepts every method; the service it holds decides which ones it serves.
func (r *Router) Mount(pattern string, handler Handler) {
	segments := decodeAll(splitPath(pattern))
	if n := len(segments); n > 0 && segments[n-1] == "" {
		segments = segments[:n-1]
	}
	r.entries = append(r.entries, entry{
		prefix:  segments,
		handler: handler,
	})
}

// splitPath splits a path or pattern into its segments. The root path consists
// of a single empty segment.
func splitPath(path string) []string {
	if path == "" {
		return nil
	}
	return strings.Split(path[1:], "/")
}

// Serve routes one request. The first registered service whose pattern matches
// the path and whose method it accepts handles it. A service that only refuses
// the method declines, the way the original's services do, so the next one is
// tried; the default service answers whatever is left, for every method.
func (r *Router) Serve(req *httpx.Request) *httpx.Response {
	if req.Path != "" && req.Path[0] != '/' {
		// The asterisk and other forms are not paths and match no pattern.
		return r.fallback(req)
	}
	raw := splitPath(req.Path)
	segments := decodeAll(raw)
	for _, e := range r.entries {
		param, ok := e.match(segments)
		if !ok || !e.accepts(req.Method) {
			continue
		}
		req.Param = param
		req.Tail = strings.Join(raw[len(e.prefix):], "/")
		return e.handler(req)
	}
	return r.fallback(req)
}

// match compares a request path with the entry's pattern and returns the
// captured parameter, if any.
func (e entry) match(segments []string) (string, bool) {
	if e.prefix != nil {
		if len(segments) < len(e.prefix) {
			return "", false
		}
		for i, want := range e.prefix {
			if want != segments[i] {
				return "", false
			}
		}
		return "", true
	}
	if len(segments) != len(e.segments) {
		return "", false
	}
	param := ""
	for i, want := range e.segments {
		if isParam(want) {
			if segments[i] == "" {
				// An empty segment never matches a parameter.
				return "", false
			}
			param = segments[i]
			continue
		}
		if want != segments[i] {
			return "", false
		}
	}
	return param, true
}

// accepts reports whether the entry's method guard lets the request through.
func (e entry) accepts(method string) bool {
	if e.method == "" {
		return true
	}
	if e.method == MethodsGetHead {
		return method == "GET" || method == "HEAD"
	}
	for _, m := range strings.Fields(e.method) {
		if m == method {
			return true
		}
	}
	return false
}

// isParam reports whether a pattern segment captures its counterpart.
func isParam(segment string) bool {
	return len(segment) >= 2 && segment[0] == '{' && segment[len(segment)-1] == '}'
}

// decodeAll decodes every path segment the way the original's router does:
// valid percent escapes are decoded, invalid ones stay as they are.
func decodeAll(segments []string) []string {
	out := make([]string, len(segments))
	for i, s := range segments {
		out[i] = decodeSegment(s)
	}
	return out
}

// decodeSegment percent-decodes one path segment. An escape that is not two
// hexadecimal digits is left in place, which is what the original does.
func decodeSegment(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var sb strings.Builder
	sb.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] == '%' && i+2 < len(s) && isHexDigit(s[i+1]) && isHexDigit(s[i+2]) {
			sb.WriteByte(hexValue(s[i+1])<<4 | hexValue(s[i+2]))
			i += 3
			continue
		}
		sb.WriteByte(s[i])
		i++
	}
	return sb.String()
}

// isHexDigit reports whether c is a hexadecimal digit.
func isHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// hexValue returns the value of a hexadecimal digit.
func hexValue(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}

// MethodMismatch builds the reply for a path whose method no service accepted.
func MethodMismatch() *httpx.Response {
	return httpx.NewPlain(405, "Request did not meet this resource's requirements.")
}
