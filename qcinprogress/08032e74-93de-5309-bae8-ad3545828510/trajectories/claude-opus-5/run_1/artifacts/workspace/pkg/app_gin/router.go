package app_gin

import (
	"net/http"
	"sort"
	"strings"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/httperror"
	"github.com/gin-gonic/gin"
)

const (
	headerAllow = "Allow"

	// contextKeyHeaderAllow is the context key under which the Allow header value
	// of the requested path is stored for the CORS middleware and the method not
	// allowed handler.
	contextKeyHeaderAllow = "app_gin_header_allow"
)

// Route path segment kinds, ordered by matching priority.
const (
	staticSegment = iota
	paramSegment
	anySegment
)

// allowedMethodsOrder is the order in which the methods of a path are reported
// in the Allow header. OPTIONS always comes first.
var allowedMethodsOrder = []string{
	http.MethodConnect,
	http.MethodDelete,
	http.MethodGet,
	http.MethodHead,
	http.MethodPatch,
	http.MethodPost,
	"PROPFIND",
	http.MethodPut,
	http.MethodTrace,
	"REPORT",
}

// requestPath returns the path a request is routed by: the escaped path when the
// request URL has one, its path otherwise.
func requestPath(r *http.Request) string {
	if r.URL.RawPath != "" {
		return r.URL.RawPath
	}

	return r.URL.Path
}

// notFoundHandler answers requests that match no route at all.
func (e *Engine) notFoundHandler(c *gin.Context) {
	if group := e.matchGroup(requestPath(c.Request)); group != nil {
		group.serveNotFound(c)

		return
	}

	notFound(c)
}

// methodNotAllowedHandler answers requests for a path that has routes, but none
// for the method of the request.
func (e *Engine) methodNotAllowedHandler(c *gin.Context) {
	if group := e.matchGroup(requestPath(c.Request)); group != nil {
		group.serveNotFound(c)

		return
	}

	// See RFC 7231 section 7.4.1: An origin server MUST generate an Allow field in a 405
	// (Method Not Allowed) response and MAY do so in any other response.
	if allow := c.GetString(contextKeyHeaderAllow); allow != "" {
		c.Writer.Header().Set(headerAllow, allow)
	}

	c.Error(httperror.ErrMethodNotAllowed) // the error is rendered once the chain unwinds
}

func notFound(c *gin.Context) {
	c.Error(httperror.ErrNotFound) // the error is rendered once the chain unwinds
}

// resolveAllowHeader stores the Allow header value of the requested path on the
// context for the handlers that report it. Gin writes its own Allow header as
// soon as a path matches another method, which is replaced here by the value and
// the ordering of the service contract.
func (e *Engine) resolveAllowHeader(c *gin.Context) {
	if c.Writer.Header().Get(headerAllow) == "" {
		return
	}

	c.Writer.Header().Del(headerAllow)

	if allow := e.allowHeader(requestPath(c.Request)); allow != "" {
		c.Set(contextKeyHeaderAllow, allow)
	}
}

// allowHeader returns the methods allowed for path, OPTIONS first. It is empty
// for paths that match no route and for paths below a group with middleware, as
// such a group answers every method with its catch-all.
func (e *Engine) allowHeader(path string) string {
	if e.matchGroup(path) != nil {
		return ""
	}

	methodsByRoute := make(map[string][]string)
	for _, route := range e.Engine.Routes() {
		methodsByRoute[route.Path] = append(methodsByRoute[route.Path], route.Method)
	}

	var (
		bestRoute string
		bestKinds []int
	)

	for route := range methodsByRoute {
		kinds, ok := matchRoute(route, path)
		if !ok {
			continue
		}

		if bestRoute == "" || higherPriority(kinds, bestKinds) {
			bestRoute, bestKinds = route, kinds
		}
	}

	if bestRoute == "" {
		return ""
	}

	return allowValue(methodsByRoute[bestRoute])
}

// matchGroup returns the group with middleware whose prefix matches path, the
// longest prefix winning.
func (e *Engine) matchGroup(path string) *RouterGroup {
	var matched *RouterGroup

	for _, group := range e.groups {
		prefix := group.prefix()
		if path != prefix && !strings.HasPrefix(path, prefix+"/") {
			continue
		}

		if matched == nil || len(prefix) > len(matched.prefix()) {
			matched = group
		}
	}

	return matched
}

// matchRoute reports whether the route pattern matches path and returns the kind
// of each of its segments, which determines the matching priority of the route.
func matchRoute(route, path string) ([]int, bool) {
	routeSegments := strings.Split(route, "/")
	pathSegments := strings.Split(path, "/")

	kinds := make([]int, 0, len(routeSegments))

	for i, segment := range routeSegments {
		if i >= len(pathSegments) {
			return nil, false
		}

		switch {
		case strings.HasPrefix(segment, "*"):
			// A catch-all consumes the remainder of the path.
			return append(kinds, anySegment), true
		case strings.HasPrefix(segment, ":"):
			kinds = append(kinds, paramSegment)
		default:
			if segment != pathSegments[i] {
				return nil, false
			}

			kinds = append(kinds, staticSegment)
		}
	}

	if len(routeSegments) != len(pathSegments) {
		return nil, false
	}

	return kinds, true
}

// higherPriority reports whether the segment kinds of a route match the request
// path more precisely than another one: static beats param beats catch-all.
func higherPriority(kinds, other []int) bool {
	for i, kind := range kinds {
		if i >= len(other) {
			return false
		}

		if kind != other[i] {
			return kind < other[i]
		}
	}

	return len(kinds) < len(other)
}

// allowValue formats the Allow header value for the given methods.
func allowValue(methods []string) string {
	registered := make(map[string]bool, len(methods))
	for _, method := range methods {
		registered[method] = true
	}

	delete(registered, http.MethodOptions)

	allowed := make([]string, 0, len(registered)+1)
	allowed = append(allowed, http.MethodOptions)

	for _, method := range allowedMethodsOrder {
		if registered[method] {
			allowed = append(allowed, method)
			delete(registered, method)
		}
	}

	others := make([]string, 0, len(registered))
	for method := range registered {
		others = append(others, method)
	}

	sort.Strings(others)

	return strings.Join(append(allowed, others...), ", ")
}
