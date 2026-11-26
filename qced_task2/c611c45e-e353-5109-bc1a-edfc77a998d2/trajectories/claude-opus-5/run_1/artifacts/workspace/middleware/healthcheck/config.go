package healthcheck

import (
	"github.com/gofiber/fiber/v3"
)

// HealthChecker defines a function that reports whether the probed aspect of
// the application is healthy.
type HealthChecker func(fiber.Ctx) bool

// Config defines the configuration options for the healthcheck middleware.
//
// Fiber v2 configured the liveness and the readiness probe, including their
// endpoints, in a single middleware. In v3 one handler serves one probe and
// the endpoint is the route it is registered on, which makes the number and
// the naming of the probes a matter of routing.
type Config struct {
	// Next defines a function to skip this middleware when returned true.
	//
	// Optional. Default: nil
	Next func(c fiber.Ctx) bool

	// Probe reports whether the application is healthy. Returning true
	// answers the request with 200 OK, returning false with
	// 503 Service Unavailable.
	//
	// Optional. Default: func(fiber.Ctx) bool { return true }
	Probe HealthChecker
}

// The endpoints Kubernetes style probes are conventionally served on. They are
// not registered automatically; use them when registering the handler:
//
//	app.Get(healthcheck.DefaultLivenessEndpoint, healthcheck.New())
const (
	DefaultLivenessEndpoint  = "/livez"
	DefaultReadinessEndpoint = "/readyz"
	DefaultStartupEndpoint   = "/startupz"
)

func defaultProbe(fiber.Ctx) bool { return true }

// ConfigDefault is the default config
var ConfigDefault = Config{
	Probe: defaultProbe,
}

// configDefault returns the config to use, filling in the defaults for
// everything the caller left blank.
func configDefault(config ...Config) Config {
	if len(config) < 1 {
		return ConfigDefault
	}

	cfg := config[0]

	if cfg.Probe == nil {
		cfg.Probe = defaultProbe
	}

	return cfg
}
