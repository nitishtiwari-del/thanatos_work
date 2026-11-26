package app_gin

import (
	"net/http"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/ginhttp"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

// New creates and configures a new Gin server instance.
//
// Parameters:
//   - opts: The optional engine configuration (tracing, CORS).
//
// Returns:
//   - *Engine: A configured Gin server instance with the global middleware
//     chain (panic recovery, CORS, Prometheus metrics, cache revalidation
//     headers and, when enabled, tracing) and the error rendering, OPTIONS and
//     Allow behaviour of the service.
func (cfg GinConfig) New(opts ...GinOptionFn) *Engine {
	request := defaultGinRequest()
	for _, opt := range opts {
		opt(request)
	}

	engine := gin.New()
	// Requests are matched exactly as sent: no redirect for trailing or
	// doubled slashes and no path cleaning.
	engine.RedirectTrailingSlash = false
	engine.RedirectFixedPath = false

	e := &Engine{
		Engine: engine,
		router: newRouter(),
		debug:  cfg.Debug,
	}

	// The router runs before the rest of the chain: the CORS middleware needs
	// the Allow value the router computed for OPTIONS requests.
	engine.Use(e.routeMiddleware())

	// Panics anywhere in the chain are recovered and rendered by the central
	// error handler; the server keeps serving.
	engine.Use(e.recoverMiddleware())

	// Errors the router produced (unknown route, wrong method) are rendered
	// once the middleware chain returned, so the middlewares running inside
	// can still set headers (e.g. the cache revalidation headers).
	engine.Use(e.pendingErrorMiddleware())

	engine.Use(e.corsMiddleware(*request.CORSConfig))

	// The request metrics are registered with the default Prometheus registry
	// when the middleware creating them is created.
	engine.Use(e.prometheusMiddleware())

	engine.Use(cacheWithRevalidation)

	if request.IsObservabilityEnable {
		engine.Use(otelgin.Middleware(*request.ServiceName))
	}

	// Dispatches the request to the route the router selected.
	engine.NoRoute(e.dispatch)

	return e
}

// routeMiddleware routes the request before the rest of the middleware chain
// runs, so the middlewares can use the routing outcome (path parameters, route
// path and the Allow header value for 405/OPTIONS responses).
func (e *Engine) routeMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		match := e.router.Find(c.Request.Method, getPath(c.Request))

		ginhttp.SetDebug(c, e.debug)
		ginhttp.SetRoutePath(c, match.ppath)
		if match.allow != "" {
			ginhttp.SetHeaderAllow(c, match.allow)
		}
		for i, name := range match.pnames {
			value := ""
			if i < len(match.paramValues) {
				value = match.paramValues[i]
			}
			c.Params = append(c.Params, gin.Param{Key: name, Value: value})
		}

		setRouteMatch(c, match)

		// Responses are written with status 200 by default, like the previous
		// HTTP layer did: this resets the not found status the Gin engine serves
		// the request with.
		c.Writer.WriteHeader(http.StatusOK)

		c.Next()
	}
}

// Error sends err to the HTTP error handler of the engine, which renders the
// response once the middleware chain returned. Handlers use it for the errors
// the response is rendered from, so the middlewares running outside can still
// set headers (e.g. the cache revalidation headers) before it is written.
func Error(c *gin.Context, err error) {
	setPendingError(c, err)
}

// pendingErrorMiddleware renders the errors the router produced (unknown route,
// wrong method) once the middleware chain returned.
func (e *Engine) pendingErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if err := pendingErrorFrom(c); err != nil {
			errorHandler(err, c)
		}
	}
}

// dispatch runs the handler the router selected for the request.
func (e *Engine) dispatch(c *gin.Context) {
	if match := routeMatchFrom(c); match != nil && match.handler != nil {
		match.handler(c)
		return
	}

	// No route matched at all: the 404 response is rendered by the central error
	// handler once the middleware chain returned.
	setPendingError(c, ginhttp.ErrNotFound)
}

// getPath returns the escaped path of the request, so path parameters are
// matched as sent and never unescaped further: URL.RawPath keeps the escaped
// form when the request path contains escaped characters, and URL.Path is the
// decoded form Go stores otherwise.
func getPath(r *http.Request) string {
	path := r.URL.RawPath
	if path == "" {
		path = r.URL.Path
	}
	return path
}
