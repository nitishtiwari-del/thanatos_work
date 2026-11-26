package app_gin

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// CORS response and request headers.
const (
	headerOrigin                        = "Origin"
	headerVary                          = "Vary"
	headerAccessControlRequestMethod    = "Access-Control-Request-Method"
	headerAccessControlRequestHeaders   = "Access-Control-Request-Headers"
	headerAccessControlAllowOrigin      = "Access-Control-Allow-Origin"
	headerAccessControlAllowMethods     = "Access-Control-Allow-Methods"
	headerAccessControlAllowHeaders     = "Access-Control-Allow-Headers"
	headerAccessControlAllowCredentials = "Access-Control-Allow-Credentials"
	headerAccessControlExposeHeaders    = "Access-Control-Expose-Headers"
	headerAccessControlMaxAge           = "Access-Control-Max-Age"
)

// defaultAllowMethods is the value reported for preflight requests when neither
// the configuration nor the router provides the allowed methods.
var defaultAllowMethods = []string{
	http.MethodGet,
	http.MethodHead,
	http.MethodPut,
	http.MethodPatch,
	http.MethodPost,
	http.MethodDelete,
}

// corsWithConfig returns a Cross-Origin Resource Sharing (CORS) middleware.
// See also [MDN: Cross-Origin Resource Sharing (CORS)].
//
// [MDN: Cross-Origin Resource Sharing (CORS)]: https://developer.mozilla.org/en/docs/Web/HTTP/Access_control_CORS
func corsWithConfig(config CORSConfig) gin.HandlerFunc {
	if len(config.AllowOrigins) == 0 {
		config.AllowOrigins = []string{"*"}
	}

	hasCustomAllowMethods := true
	if len(config.AllowMethods) == 0 {
		hasCustomAllowMethods = false
		config.AllowMethods = defaultAllowMethods
	}

	allowOriginPatterns := make([]string, 0, len(config.AllowOrigins))
	for _, origin := range config.AllowOrigins {
		pattern := regexp.QuoteMeta(origin)
		pattern = strings.ReplaceAll(pattern, "\\*", ".*")
		pattern = strings.ReplaceAll(pattern, "\\?", ".")
		allowOriginPatterns = append(allowOriginPatterns, "^"+pattern+"$")
	}

	allowMethods := strings.Join(config.AllowMethods, ",")
	allowHeaders := strings.Join(config.AllowHeaders, ",")
	exposeHeaders := strings.Join(config.ExposeHeaders, ",")

	maxAge := "0"
	if config.MaxAge > 0 {
		maxAge = strconv.Itoa(config.MaxAge)
	}

	return func(c *gin.Context) {
		req := c.Request
		header := c.Writer.Header()
		origin := req.Header.Get(headerOrigin)

		header.Add(headerVary, headerOrigin)

		// Preflight request is an OPTIONS request, using three HTTP request headers:
		// Access-Control-Request-Method, Access-Control-Request-Headers, and the Origin header.
		// For simplicity we just consider the method type and later the `Origin` header.
		preflight := req.Method == http.MethodOptions

		// Although the router answers OPTIONS requests itself we avoid continuing the chain for
		// OPTIONS in this middleware as CORS requests do not have cookies / authentication
		// headers by default, so we could get stuck in auth middleware.
		// But we still want to send the `Allow` header as response in case of a non-CORS OPTIONS
		// request as the router default handler does.
		routerAllowMethods := ""

		if preflight {
			if allow := c.GetString(contextKeyHeaderAllow); allow != "" {
				routerAllowMethods = allow
				header.Set(headerAllow, allow)
			}
		}

		// No Origin provided. This is (probably) not a request from an actual browser - proceed
		// executing the middleware chain.
		if origin == "" {
			if preflight {
				c.AbortWithStatus(http.StatusNoContent)
			}

			return
		}

		allowOrigin, err := resolveAllowOrigin(config, allowOriginPatterns, origin)
		if err != nil {
			c.Error(err) // the error is rendered once the chain unwinds
			c.Abort()

			return
		}

		// Origin not allowed
		if allowOrigin == "" {
			if preflight {
				c.AbortWithStatus(http.StatusNoContent)
			}

			return
		}

		header.Set(headerAccessControlAllowOrigin, allowOrigin)

		if config.AllowCredentials {
			header.Set(headerAccessControlAllowCredentials, "true")
		}

		// Simple request
		if !preflight {
			if exposeHeaders != "" {
				header.Set(headerAccessControlExposeHeaders, exposeHeaders)
			}

			return
		}

		// Preflight request
		header.Add(headerVary, headerAccessControlRequestMethod)
		header.Add(headerVary, headerAccessControlRequestHeaders)

		if !hasCustomAllowMethods && routerAllowMethods != "" {
			header.Set(headerAccessControlAllowMethods, routerAllowMethods)
		} else {
			header.Set(headerAccessControlAllowMethods, allowMethods)
		}

		if allowHeaders != "" {
			header.Set(headerAccessControlAllowHeaders, allowHeaders)
		} else if requestHeaders := req.Header.Get(headerAccessControlRequestHeaders); requestHeaders != "" {
			header.Set(headerAccessControlAllowHeaders, requestHeaders)
		}

		if config.MaxAge != 0 {
			header.Set(headerAccessControlMaxAge, maxAge)
		}

		c.AbortWithStatus(http.StatusNoContent)
	}
}

// resolveAllowOrigin returns the value of the Access-Control-Allow-Origin header
// for the given request origin, or an empty string when it is not allowed.
func resolveAllowOrigin(config CORSConfig, allowOriginPatterns []string, origin string) (string, error) {
	if config.AllowOriginFunc != nil {
		allowed, err := config.AllowOriginFunc(origin)
		if err != nil {
			return "", err
		}

		if allowed {
			return origin, nil
		}

		return "", nil
	}

	// Check allowed origins
	for _, o := range config.AllowOrigins {
		if o == "*" && config.AllowCredentials && config.UnsafeWildcardOriginWithAllowCredentials {
			return origin, nil
		}

		if o == "*" || o == origin {
			return o, nil
		}

		if matchSubdomain(origin, o) {
			return origin, nil
		}
	}

	// to avoid regex cost by invalid (long) domains (253 is the domain name max limit)
	if len(origin) > (253+3+5) || !strings.Contains(origin, "://") {
		return "", nil
	}

	for _, pattern := range allowOriginPatterns {
		if match, _ := regexp.MatchString(pattern, origin); match {
			return origin, nil
		}
	}

	return "", nil
}

func matchScheme(domain, pattern string) bool {
	didx := strings.Index(domain, ":")
	pidx := strings.Index(pattern, ":")

	return didx != -1 && pidx != -1 && domain[:didx] == pattern[:pidx]
}

// matchSubdomain compares the authority of a domain with a wildcard pattern.
func matchSubdomain(domain, pattern string) bool {
	if !matchScheme(domain, pattern) {
		return false
	}

	didx := strings.Index(domain, "://")
	pidx := strings.Index(pattern, "://")

	if didx == -1 || pidx == -1 {
		return false
	}

	domAuth := domain[didx+3:]
	// to avoid a long loop by an invalid long domain
	if len(domAuth) > 253 {
		return false
	}

	domComp := reverse(strings.Split(domAuth, "."))
	patComp := reverse(strings.Split(pattern[pidx+3:], "."))

	for i, v := range domComp {
		if len(patComp) <= i {
			return false
		}

		p := patComp[i]
		if p == "*" {
			return true
		}

		if p != v {
			return false
		}
	}

	return false
}

func reverse(components []string) []string {
	for i, j := 0, len(components)-1; i < j; i, j = i+1, j-1 {
		components[i], components[j] = components[j], components[i]
	}

	return components
}
