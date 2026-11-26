package app_gin

import (
	"net/http"
)

type GinConfig struct {
	Port  string // The port on which the server will listen.
	Debug bool   // Indicates if debug mode is enabled.
}

// CORSConfig defines the config for the CORS middleware.
type CORSConfig struct {
	// AllowOrigins determines the value of the Access-Control-Allow-Origin response header.
	// The wildcard characters '*' and '?' are supported and are converted to the regex
	// fragments '.*' and '.' accordingly.
	//
	// Optional. Default value []string{"*"}.
	AllowOrigins []string `yaml:"allow_origins"`

	// AllowOriginFunc is a custom function to validate the origin. It takes the origin as an
	// argument and returns true if allowed or false otherwise. If an error is returned, it is
	// returned by the handler. If this option is set, AllowOrigins is ignored.
	//
	// Optional.
	AllowOriginFunc func(origin string) (bool, error) `yaml:"-"`

	// AllowMethods determines the value of the Access-Control-Allow-Methods response header.
	// If `AllowMethods` is left empty, this middleware fills the preflight response
	// `Access-Control-Allow-Methods` header value from the `Allow` header of the router.
	//
	// Optional.
	AllowMethods []string `yaml:"allow_methods"`

	// AllowHeaders determines the value of the Access-Control-Allow-Headers response header.
	//
	// Optional. Default value []string{}.
	AllowHeaders []string `yaml:"allow_headers"`

	// AllowCredentials determines the value of the Access-Control-Allow-Credentials
	// response header.
	//
	// Optional. Default value false, in which case the header is not set.
	AllowCredentials bool `yaml:"allow_credentials"`

	// UnsafeWildcardOriginWithAllowCredentials UNSAFE/INSECURE: allows the wildcard '*' origin
	// to be used with the AllowCredentials flag. In that case any origin is considered allowed
	// and is sent back to the client with the `Access-Control-Allow-Origin` header.
	//
	// Optional. Default value is false.
	UnsafeWildcardOriginWithAllowCredentials bool `yaml:"unsafe_wildcard_origin_with_allow_credentials"`

	// ExposeHeaders determines the value of Access-Control-Expose-Headers, which defines a list
	// of headers that clients are allowed to access.
	//
	// Optional. Default value []string{}, in which case the header is not set.
	ExposeHeaders []string `yaml:"expose_headers"`

	// MaxAge determines the value of the Access-Control-Max-Age response header. The header is
	// set only if MaxAge != 0, a negative value sends "0" which instructs browsers not to cache
	// that response.
	//
	// Optional. Default value 0 - meaning the header is not sent.
	MaxAge int `yaml:"max_age"`
}

type ginRequest struct {
	IsObservabilityEnable bool
	ServiceName           *string
	CORSConfig            *CORSConfig
}

type GinOptionFn func(*ginRequest)

func WithTracing(serviceName string) GinOptionFn {
	return func(g *ginRequest) {
		g.IsObservabilityEnable = true
		g.ServiceName = &serviceName
	}
}

func WithCORS(c CORSConfig) GinOptionFn { return func(gr *ginRequest) { gr.CORSConfig = &c } }

var defaultCORSConfig = CORSConfig{
	AllowOrigins: []string{"*"},
	AllowMethods: []string{http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete},
}

func defaultGinRequest() *ginRequest {
	return &ginRequest{
		CORSConfig:            &defaultCORSConfig,
		IsObservabilityEnable: false,
	}
}
