// Package healthcheck provides a handler that answers a health probe.
//
// Register one handler per probe:
//
//	app.Get(healthcheck.DefaultLivenessEndpoint, healthcheck.New())
//	app.Get(healthcheck.DefaultReadinessEndpoint, healthcheck.New(healthcheck.Config{
//	    Probe: func(c fiber.Ctx) bool { return db.Ping() == nil },
//	}))
package healthcheck

import (
	"github.com/gofiber/fiber/v3"
)

// New creates a handler that answers a health probe with 200 OK while the
// probe reports healthy and with 503 Service Unavailable once it does not.
//
// Only GET and HEAD requests are probed, any other method is passed on.
func New(config ...Config) fiber.Handler {
	cfg := configDefault(config...)

	return func(c fiber.Ctx) error {
		// Don't execute middleware if Next returns true
		if cfg.Next != nil && cfg.Next(c) {
			return c.Next()
		}

		if c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead {
			return c.Next()
		}

		if cfg.Probe(c) {
			return c.SendStatus(fiber.StatusOK)
		}

		return c.SendStatus(fiber.StatusServiceUnavailable)
	}
}
