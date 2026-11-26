package app_gin

import (
	"net/http"
)

// GinConfig is the configuration of the HTTP engine.
type GinConfig struct {
	Port  string // The port on which the server will listen.
	Debug bool   // Indicates if debug mode is enabled: JSON responses are indented.
}

// CORSConfig defines the config for the CORS middleware.
type CORSConfig struct {
	// AllowOrigins determines the value of the Access-Control-Allow-Origin
	// response header. This header defines a list of origins that may access
	// the resource. The wildcard characters '*' and '?' are supported and are
	// converted to regex fragments '.*' and '.' accordingly.
	//
	// Security: use extreme caution when handling the origin, and carefully
	// validate any logic. Remember that attackers may register hostile domain
	// names.
	// See https://blog.portswigger.net/2016/10/exploiting-cors-misconfigurations-for.html
	//
	// Optional. Default value []string{"*"}.
	AllowOrigins []string

	// AllowOriginFunc is a custom function to validate the origin. It takes
	// the origin as an argument and returns true if allowed or false
	// otherwise. If an error is returned, it is returned by the handler. If
	// this option is set, AllowOrigins is ignored.
	//
	// Security: use extreme caution when handling the origin, and carefully
	// validate any logic. Remember that attackers may register hostile domain
	// names.
	//
	// Optional.
	AllowOriginFunc func(origin string) (bool, error)

	// AllowMethods determines the value of the Access-Control-Allow-Methods
	// response header. This header specifies the list of methods allowed when
	// accessing the resource. This is used in response to a preflight request.
	//
	// Optional. Default value DefaultCORSConfig.AllowMethods.
	// If AllowMethods is left empty, this middleware fills the preflight
	// request Access-Control-Allow-Methods header value from the Allow header
	// that the router set into the context, or with the default method list
	// when the path has no route.
	AllowMethods []string

	// AllowHeaders determines the value of the Access-Control-Allow-Headers
	// response header. This header is used in response to a preflight request
	// to indicate which HTTP headers can be used when making the actual
	// request.
	//
	// Optional. Default value []string{}.
	AllowHeaders []string

	// AllowCredentials determines the value of the Access-Control-Allow-Credentials
	// response header. This header indicates whether or not the response to
	// the request can be exposed when the credentials mode
	// (Request.credentials) is true.
	//
	// Optional. Default value false, in which case the header is not set.
	//
	// Security: avoid using AllowCredentials = true with AllowOrigins = *.
	AllowCredentials bool

	// UnsafeWildcardOriginWithAllowCredentials UNSAFE/INSECURE: allows
	// wildcard '*' origin to be used with AllowCredentials flag. In that case
	// we consider any origin allowed and send it back to the client with the
	// Access-Control-Allow-Origin header.
	//
	// This is INSECURE and potentially leads to cross-origin attacks.
	//
	// Optional. Default value is false.
	UnsafeWildcardOriginWithAllowCredentials bool

	// ExposeHeaders determines the value of Access-Control-Expose-Headers,
	// which defines a list of headers that clients are allowed to access.
	//
	// Optional. Default value []string{}, in which case the header is not set.
	ExposeHeaders []string

	// MaxAge determines the value of the Access-Control-Max-Age response
	// header. This header indicates how long (in seconds) the results of a
	// preflight request can be cached.
	// The header is set only if MaxAge != 0, a negative value sends "0" which
	// instructs browsers not to cache that response.
	//
	// Optional. Default value 0 - meaning the header is not sent.
	MaxAge int
}

// defaultCORSConfig is the CORS configuration used when no other is given.
var defaultCORSConfig = CORSConfig{
	AllowOrigins: []string{"*"},
	AllowMethods: []string{http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete},
}

// ginRequest holds the options the engine is built with.
type ginRequest struct {
	IsObservabilityEnable bool
	ServiceName           *string
	CORSConfig            *CORSConfig
}

// GinOptionFn configures the engine.
type GinOptionFn func(*ginRequest)

// WithTracing enables the tracing middleware, which records one server span
// per request for the given service name.
func WithTracing(serviceName string) GinOptionFn {
	return func(g *ginRequest) {
		g.IsObservabilityEnable = true
		g.ServiceName = &serviceName
	}
}

// WithCORS sets the CORS configuration of the engine.
func WithCORS(c CORSConfig) GinOptionFn {
	return func(g *ginRequest) {
		g.CORSConfig = &c
	}
}

func defaultGinRequest() *ginRequest {
	config := defaultCORSConfig
	return &ginRequest{
		CORSConfig:            &config,
		IsObservabilityEnable: false,
	}
}
