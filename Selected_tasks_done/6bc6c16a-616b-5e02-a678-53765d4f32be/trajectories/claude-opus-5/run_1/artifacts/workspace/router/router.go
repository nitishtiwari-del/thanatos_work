package router

import (
	"net/http"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// New builds the application router along with the middleware every request
// goes through.
func New() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	// Trailing slashes are stripped before a request is routed, so the router
	// must never answer with a redirect of its own.
	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = false
	r.HandleMethodNotAllowed = true
	// Paths are matched, and path parameters reported, exactly as the client
	// spelled them.
	r.UseRawPath = true
	r.UnescapePathValues = false

	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowMethods: []string{
			http.MethodGet,
			http.MethodHead,
			http.MethodPut,
			http.MethodPatch,
			http.MethodPost,
			http.MethodDelete,
		},
	}))

	return r
}

// Handler wraps the router with the rewriting that has to happen before a
// request is routed.
func Handler(r *gin.Engine) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		removeTrailingSlash(req)
		r.ServeHTTP(w, req)
	})
}

// removeTrailingSlash drops the trailing slash of a request path so that it
// takes no part in route matching.
func removeTrailingSlash(req *http.Request) {
	path := req.URL.Path
	l := len(path) - 1
	if l <= 0 || !strings.HasSuffix(path, "/") {
		return
	}

	req.URL.Path = path[:l]

	uri := req.URL.Path
	if req.URL.RawQuery != "" {
		uri += "?" + req.URL.RawQuery
	}
	req.RequestURI = uri
}
