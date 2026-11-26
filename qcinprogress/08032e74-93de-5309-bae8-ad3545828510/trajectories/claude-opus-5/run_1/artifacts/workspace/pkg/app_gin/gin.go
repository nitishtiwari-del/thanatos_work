package app_gin

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/types"
	"github.com/gin-gonic/gin"
	"github.com/labstack/gommon/log"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

// metricsSubsystem is the prometheus subsystem the request metrics are reported under.
const metricsSubsystem = "http"

// Engine wraps a gin engine with the behaviour the service relies on: an error
// handler for unmatched routes, wrong methods and recovered panics, routing that
// matches request paths verbatim and the global middleware chain.
type Engine struct {
	*gin.Engine

	debug bool
	// groups holds the router groups that have middleware. Requests that fall
	// under their prefix without matching a route still run the group middleware
	// before being answered with a not found error.
	groups []*RouterGroup
}

// RouterGroup is a gin router group that remembers its middleware so that
// unmatched requests below its prefix are still processed by it.
type RouterGroup struct {
	*gin.RouterGroup

	engine     *Engine
	middleware []gin.HandlerFunc
}

// New creates and configures a new gin engine instance with all global middleware.
//
// Parameters:
//   - opts: The optional engine settings (tracing, CORS).
//
// Returns:
//   - *Engine: A configured gin engine instance.
func (cfg GinConfig) New(opts ...GinOptionFn) *Engine {
	request := defaultGinRequest()
	for _, opt := range opts {
		opt(request)
	}

	// The engine never writes gin's own debug output, the service logs requests itself.
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	// Requests are routed by their path as sent by the client: no redirects for
	// trailing or doubled slashes, no path cleaning and no unescaping of the
	// matched path parameters.
	router.RedirectTrailingSlash = false
	router.RedirectFixedPath = false
	router.RemoveExtraSlash = false
	router.UseRawPath = true
	router.UnescapePathValues = false
	// Requests for a known path with an unsupported method are answered with the
	// methods the path allows instead of a plain 404.
	router.HandleMethodNotAllowed = true

	e := &Engine{Engine: router, debug: cfg.Debug}

	router.Use(e.recoverWithErrorHandler())
	router.Use(corsWithConfig(*request.CORSConfig))
	router.Use(metricsMiddleware(metricsSubsystem))
	router.Use(cacheWithRevalidation())

	if request.IsObservabilityEnable {
		router.Use(otelgin.Middleware(*request.ServiceName))
	}

	router.NoRoute(e.notFoundHandler)
	router.NoMethod(e.methodNotAllowedHandler)

	return e
}

// Group creates a new router group with the given middleware.
func (e *Engine) Group(relativePath string, middleware ...gin.HandlerFunc) *RouterGroup {
	group := &RouterGroup{
		RouterGroup: e.Engine.Group(relativePath, middleware...),
		engine:      e,
		middleware:  middleware,
	}

	e.registerGroup(group)

	return group
}

// Group creates a new router group below the current one. The new group inherits
// the middleware of its parent.
func (g *RouterGroup) Group(relativePath string, middleware ...gin.HandlerFunc) *RouterGroup {
	chain := make([]gin.HandlerFunc, 0, len(g.middleware)+len(middleware))
	chain = append(chain, g.middleware...)
	chain = append(chain, middleware...)

	group := &RouterGroup{
		RouterGroup: g.RouterGroup.Group(relativePath, middleware...),
		engine:      g.engine,
		middleware:  chain,
	}

	g.engine.registerGroup(group)

	return group
}

// registerGroup remembers a group with middleware so that requests below its
// prefix always reach that middleware, even when no route matches them.
func (e *Engine) registerGroup(group *RouterGroup) {
	if len(group.middleware) == 0 {
		return
	}

	e.groups = append(e.groups, group)
}

// prefix returns the base path of the group without a trailing slash.
func (g *RouterGroup) prefix() string {
	return strings.TrimSuffix(g.BasePath(), "/")
}

// serveNotFound runs the group middleware and answers with a not found error.
func (g *RouterGroup) serveNotFound(c *gin.Context) {
	for _, handler := range g.middleware {
		handler(c)

		if c.IsAborted() {
			return
		}
	}

	notFound(c)
}

// recoverWithErrorHandler is the outermost middleware. It recovers panics and
// renders the errors reported by the rest of the chain.
func (e *Engine) recoverWithErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if e.debug {
			c.Set(types.DebugModeContextKey.String(), true)
		}

		e.resolveAllowHeader(c)

		defer renderPendingError(c)

		c.Next()
	}
}

// renderPendingError recovers a panic raised by the chain or renders the first
// error the chain reported. Headers that were set while the chain unwound do not
// reach the client once the response is written.
func renderPendingError(c *gin.Context) {
	if recovered := recover(); recovered != nil {
		if recovered == http.ErrAbortHandler {
			// The request is aborted on purpose, let the server handle it.
			panic(recovered)
		}

		err, ok := recovered.(error)
		if !ok {
			err = fmt.Errorf("%v", recovered)
		}

		// Stop the chain, the handlers that did not run yet are not able to
		// answer the request anymore.
		c.Abort()

		log.Errorf("[PANIC RECOVER] %v %s", err, debug.Stack())

		if !c.Writer.Written() {
			Error(c, err)
		}

		return
	}

	if len(c.Errors) == 0 || c.Writer.Written() {
		return
	}

	Error(c, c.Errors[0].Err)
}
