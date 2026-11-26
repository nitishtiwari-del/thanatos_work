package app_gin

import (
	"github.com/gin-gonic/gin"
)

// contextKey is the type of the keys this package stores in the gin context.
type contextKey string

const (
	// pendingErrorContextKey stores the error a handler wants the central
	// error handler to render once the middleware chain returned.
	pendingErrorContextKey contextKey = "app_gin_pending_error"
	// routeMatchContextKey stores the routing outcome of the request.
	routeMatchContextKey contextKey = "app_gin_route_match"
)

// setPendingError stores the error the central error handler renders once the
// middleware chain returned.
func setPendingError(c *gin.Context, err error) {
	c.Set(string(pendingErrorContextKey), err)
}

// pendingErrorFrom returns the error stored for the request, if any.
func pendingErrorFrom(c *gin.Context) error {
	if err, ok := c.Get(string(pendingErrorContextKey)); ok {
		if value, ok := err.(error); ok {
			return value
		}
	}
	return nil
}

// setRouteMatch stores the routing outcome of the request.
func setRouteMatch(c *gin.Context, match routeMatch) {
	c.Set(string(routeMatchContextKey), match)
}

// routeMatchFrom returns the routing outcome of the request.
func routeMatchFrom(c *gin.Context) *routeMatch {
	if match, ok := c.Get(string(routeMatchContextKey)); ok {
		if value, ok := match.(routeMatch); ok {
			return &value
		}
	}
	return nil
}
