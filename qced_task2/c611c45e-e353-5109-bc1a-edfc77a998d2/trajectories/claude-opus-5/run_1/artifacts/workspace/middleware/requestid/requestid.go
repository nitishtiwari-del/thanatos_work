package requestid

import (
	"github.com/gofiber/fiber/v3"
)

// New creates a new middleware handler
func New(config ...Config) fiber.Handler {
	// Set default config
	cfg := configDefault(config...)

	// Return new handler
	return func(c fiber.Ctx) error {
		// Don't execute middleware if Next returns true
		if cfg.Next != nil && cfg.Next(c) {
			return c.Next()
		}
		// Get id from request, else we generate one
		rid := c.Get(cfg.Header)
		if rid == "" {
			rid = cfg.Generator()
		}

		// Set new id to response header
		c.Set(cfg.Header, rid)

		// Add the request ID to locals
		c.Locals(requestIDKey, rid)

		// Continue stack
		return c.Next()
	}
}

// contextKey is unexported to prevent collisions with the keys other packages
// store in the locals of a request.
type contextKey int

const requestIDKey contextKey = iota

// FromContext returns the request ID the middleware assigned to the request,
// or the empty string when the middleware did not run.
//
// Fiber v2 exposed the locals key through Config.ContextKey; in v3 the key is
// private and this accessor is the supported way to read the ID.
func FromContext(c fiber.Ctx) string {
	if rid, ok := c.Locals(requestIDKey).(string); ok {
		return rid
	}

	return ""
}
