package router

import (
	"net/http"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/xesina/golang-gin-realworld-example-app/utils"
)

// New returns a gin engine serving the API the way it has always been served:
// every request is logged, cross-origin access is allowed, and unmatched paths
// or unsupported methods are answered with the API's own JSON error instead of
// gin's plain text one.
func New() *gin.Engine {
	e := gin.New()
	e.Use(gin.Logger())
	e.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowMethods: []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPatch, http.MethodPost, http.MethodDelete},
	}))
	e.HandleMethodNotAllowed = true
	e.RedirectTrailingSlash = false
	e.UseRawPath = true
	e.UnescapePathValues = false
	e.NoRoute(NotFound)
	e.NoMethod(MethodNotAllowed)
	return e
}

// Handler wraps engine so that the request path is normalized the way the API
// has always routed requests: a single trailing slash is dropped before the
// router sees the path. gin matches routes before it runs any middleware, so
// this cannot be done with middleware inside the engine.
func Handler(engine *gin.Engine) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if l := len(p) - 1; l > 0 && strings.HasSuffix(p, "/") {
			p = p[:l]
			uri := p
			if r.URL.RawQuery != "" {
				uri += "?" + r.URL.RawQuery
			}
			r.RequestURI = uri
			r.URL.Path = p
		}
		engine.ServeHTTP(w, r)
	})
}

// NotFound answers a request whose path matches no route, with no body at all
// for HEAD requests, which cannot carry one.
func NotFound(c *gin.Context) {
	if c.Request.Method == http.MethodHead {
		c.Status(http.StatusNotFound)
		c.Writer.WriteHeaderNow()
		return
	}
	utils.WriteJSON(c, http.StatusNotFound, gin.H{"message": "Not Found"})
}

// MethodNotAllowed answers a request whose path exists but whose method has no
// handler; gin also advertises the allowed methods in the Allow header.
func MethodNotAllowed(c *gin.Context) {
	if c.Request.Method == http.MethodHead {
		c.Status(http.StatusMethodNotAllowed)
		c.Writer.WriteHeaderNow()
		return
	}
	utils.WriteJSON(c, http.StatusMethodNotAllowed, gin.H{"message": "Method Not Allowed"})
}
