package ginhttp

import (
	"github.com/gin-gonic/gin"
)

type contextKey string

const (
	// debugContextKey marks requests served by an engine running in debug mode.
	debugContextKey contextKey = "gin_debug"
	// allowContextKey carries the Allow header value the router computed for
	// the request, so the CORS middleware can reuse it for OPTIONS responses.
	allowContextKey contextKey = "gin_allow_header"
	// routePathContextKey carries the matched route path, e.g. /api/v1/user/:id/detail.
	routePathContextKey contextKey = "gin_route_path"
)

// SetDebug records whether the serving engine runs in debug mode.
func SetDebug(c *gin.Context, debug bool) {
	c.Set(string(debugContextKey), debug)
}

// Debug reports whether the request is served by an engine in debug mode.
func Debug(c *gin.Context) bool {
	if debug, ok := c.Get(string(debugContextKey)); ok {
		if value, ok := debug.(bool); ok {
			return value
		}
	}
	return false
}

// SetHeaderAllow stores the Allow header value the router computed for the
// request, e.g. "OPTIONS, GET".
func SetHeaderAllow(c *gin.Context, allow string) {
	c.Set(string(allowContextKey), allow)
}

// Allow returns the Allow header value the router stored for the request.
func Allow(c *gin.Context) string {
	if allow, ok := c.Get(string(allowContextKey)); ok {
		if value, ok := allow.(string); ok {
			return value
		}
	}
	return ""
}

// SetRoutePath stores the route path matched for the request.
func SetRoutePath(c *gin.Context, path string) {
	c.Set(string(routePathContextKey), path)
}

// RoutePath returns the route path matched for the request, e.g.
// /api/v1/user/:id/detail. It is empty when no route matched.
func RoutePath(c *gin.Context) string {
	if path, ok := c.Get(string(routePathContextKey)); ok {
		if value, ok := path.(string); ok {
			return value
		}
	}
	return ""
}
