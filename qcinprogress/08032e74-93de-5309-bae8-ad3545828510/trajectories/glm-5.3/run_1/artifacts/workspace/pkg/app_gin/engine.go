package app_gin

import (
	"net/http"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/ginhttp"
	"github.com/gin-gonic/gin"
)

// Engine is the HTTP engine of the service: it wraps the Gin engine, owns the
// router and the global middleware chain, and keeps the routing, error
// rendering, OPTIONS/Allow and CORS behaviour of the service.
//
// It is an http.Handler through the embedded *gin.Engine.
type Engine struct {
	*gin.Engine

	router *router
	debug  bool
}

// RouterGroup is a set of sub-routes for a prefix. It embeds *gin.RouterGroup
// and registers its routes with the engine's router, so requests are matched
// exactly as sent (no redirects, no path cleaning) and the Allow header of
// 405/OPTIONS responses lists the methods of the path.
//
// A group created with middleware also serves the paths of the group that have
// no route: the group middleware runs first and the request then answers 404.
type RouterGroup struct {
	*gin.RouterGroup

	prefix     string
	middleware []gin.HandlerFunc
	engine     *Engine
}

// Group creates a new router group with prefix and optional group-level
// middleware.
func (e *Engine) Group(relativePath string, middleware ...gin.HandlerFunc) *RouterGroup {
	return newRouterGroup(e, normalizePathSlash(relativePath), nil, middleware)
}

// Group creates a new sub-group with prefix and optional sub-group-level
// middleware. The middleware of the parent group is inherited.
func (g *RouterGroup) Group(relativePath string, middleware ...gin.HandlerFunc) *RouterGroup {
	return newRouterGroup(g.engine, joinPaths(g.prefix, relativePath), g.middleware, middleware)
}

func newRouterGroup(engine *Engine, prefix string, inherited, middleware []gin.HandlerFunc) *RouterGroup {
	m := make([]gin.HandlerFunc, 0, len(inherited)+len(middleware))
	m = append(m, inherited...)
	m = append(m, middleware...)

	group := &RouterGroup{
		RouterGroup: engine.Engine.Group(prefix),
		prefix:      prefix,
		middleware:  m,
		engine:      engine,
	}

	// The group middleware must also run for the paths of the group that match
	// no route (unknown paths, wrong methods, trailing slashes), so those
	// requests are registered as "route not found" handlers of the group.
	if len(m) > 0 {
		group.registerRouteNotFound("", notFoundHandler)
		group.registerRouteNotFound("/*", notFoundHandler)
	}

	return group
}

// handle registers the handlers for the method and path, running the group
// middleware before them. The Gin router tree is not used for matching, so
// paths are matched exactly as requested.
func (g *RouterGroup) handle(method, relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	chain := make([]gin.HandlerFunc, 0, len(g.middleware)+len(handlers))
	chain = append(chain, g.middleware...)
	chain = append(chain, handlers...)

	g.engine.router.add(method, joinPaths(g.prefix, relativePath), runHandlers(chain))

	return g.RouterGroup
}

// GET registers a new GET route for the path with matching handler.
func (g *RouterGroup) GET(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	return g.handle(http.MethodGet, relativePath, handlers...)
}

// POST registers a new POST route for the path with matching handler.
func (g *RouterGroup) POST(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	return g.handle(http.MethodPost, relativePath, handlers...)
}

// PUT registers a new PUT route for the path with matching handler.
func (g *RouterGroup) PUT(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	return g.handle(http.MethodPut, relativePath, handlers...)
}

// PATCH registers a new PATCH route for the path with matching handler.
func (g *RouterGroup) PATCH(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	return g.handle(http.MethodPatch, relativePath, handlers...)
}

// DELETE registers a new DELETE route for the path with matching handler.
func (g *RouterGroup) DELETE(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	return g.handle(http.MethodDelete, relativePath, handlers...)
}

// HEAD registers a new HEAD route for the path with matching handler.
func (g *RouterGroup) HEAD(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	return g.handle(http.MethodHead, relativePath, handlers...)
}

// OPTIONS registers a new OPTIONS route for the path with matching handler.
func (g *RouterGroup) OPTIONS(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	return g.handle(http.MethodOptions, relativePath, handlers...)
}

// Any registers a new route for the path and every method the router supports.
func (g *RouterGroup) Any(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes {
	for _, method := range anyMethods {
		g.handle(method, relativePath, handlers...)
	}
	return g.RouterGroup
}

// RouteNotFound registers a special-case route which is executed when no other
// route is found (i.e. HTTP 404 cases) for the paths of the group. The group
// middleware runs before it.
func (g *RouterGroup) RouteNotFound(path string, h gin.HandlerFunc, m ...gin.HandlerFunc) gin.IRoutes {
	chain := make([]gin.HandlerFunc, 0, len(g.middleware)+len(m)+1)
	chain = append(chain, g.middleware...)
	chain = append(chain, m...)
	chain = append(chain, h)

	g.engine.router.add(routeNotFound, joinPaths(g.prefix, path), runHandlers(chain))

	return g.RouterGroup
}

func (g *RouterGroup) registerRouteNotFound(path string, h gin.HandlerFunc) {
	chain := make([]gin.HandlerFunc, 0, len(g.middleware)+1)
	chain = append(chain, g.middleware...)
	chain = append(chain, h)

	g.engine.router.add(routeNotFound, joinPaths(g.prefix, path), runHandlers(chain))
}

// notFoundHandler marks the request as not found, so the central error handler
// renders it once the middleware chain returned.
func notFoundHandler(c *gin.Context) {
	setPendingError(c, ginhttp.ErrNotFound)
}

// runHandlers returns a single handler running the given chain in order,
// stopping when a handler aborted the request.
func runHandlers(handlers []gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, h := range handlers {
			if h == nil {
				continue
			}
			h(c)
			if c.IsAborted() {
				return
			}
		}
	}
}

// anyMethods are the methods Any registers a route for.
var anyMethods = []string{
	http.MethodConnect, http.MethodDelete, http.MethodGet, http.MethodHead,
	http.MethodOptions, http.MethodPatch, http.MethodPost, http.MethodPut,
	http.MethodTrace, "PROPFIND", "REPORT",
}

// joinPaths joins the base path with the relative path.
func joinPaths(basePath, relativePath string) string {
	if relativePath == "" {
		return basePath
	}

	base := basePath
	if len(base) > 0 && base[len(base)-1] == '/' {
		base = base[:len(base)-1]
	}

	rel := relativePath
	if rel[0] != '/' {
		rel = "/" + rel
	}

	return base + rel
}
