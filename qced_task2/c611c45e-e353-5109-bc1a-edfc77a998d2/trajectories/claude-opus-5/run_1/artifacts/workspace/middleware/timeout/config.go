package timeout

import (
	"time"

	"github.com/gofiber/fiber/v3"
)

// Config defines the config for the timeout middleware.
type Config struct {
	// Next defines a function to skip this middleware when returned true.
	//
	// Optional. Default: nil
	Next func(c fiber.Ctx) bool

	// OnTimeout is executed when the wrapped handler exceeded Timeout.
	//
	// Optional. Default: returns fiber.ErrRequestTimeout
	OnTimeout fiber.Handler

	// Errors are additional errors that have to be treated as a timeout,
	// next to context.DeadlineExceeded.
	//
	// Optional. Default: nil
	Errors []error

	// Timeout is the deadline the request context of the wrapped handler is
	// given. A value of zero or less disables the middleware.
	//
	// Optional. Default: 0
	Timeout time.Duration
}

// ConfigDefault is the default config.
var ConfigDefault = Config{}

// configDefault returns the config to use, filling in the defaults for
// everything the caller left blank.
func configDefault(config ...Config) Config {
	if len(config) < 1 {
		return ConfigDefault
	}

	return config[0]
}
