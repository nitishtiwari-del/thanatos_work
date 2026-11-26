// Package timeout provides a middleware that gives a handler a deadline.
package timeout

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v3"
)

// New wraps handler and gives it a request context that is cancelled once
// Config.Timeout elapsed. A handler that reports the cancellation, by
// returning context.DeadlineExceeded or one of Config.Errors, is answered with
// 408 Request Timeout.
//
// Fiber v2 had two constructors: New, which ran the handler in its own
// goroutine and raced with it, and NewWithContext. Only the context based
// variant survived, because the racy one could not be made safe.
//
//	app.Get("/", timeout.New(handler, timeout.Config{Timeout: 2 * time.Second}))
func New(handler fiber.Handler, config ...Config) fiber.Handler {
	cfg := configDefault(config...)

	if cfg.Timeout <= 0 {
		return handler
	}

	return func(c fiber.Ctx) error {
		if cfg.Next != nil && cfg.Next(c) {
			return c.Next()
		}

		ctx, cancel := context.WithTimeout(c.Context(), cfg.Timeout)
		defer cancel()

		c.SetContext(ctx)

		if err := handler(c); err != nil {
			if isTimeout(err, cfg.Errors) {
				return onTimeout(c, cfg)
			}

			return err
		}

		// The handler may have swallowed the cancellation; the request still
		// ran out of time.
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return onTimeout(c, cfg)
		}

		return nil
	}
}

func isTimeout(err error, timeoutErrors []error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	for i := range timeoutErrors {
		if errors.Is(err, timeoutErrors[i]) {
			return true
		}
	}

	return false
}

func onTimeout(c fiber.Ctx, cfg Config) error {
	if cfg.OnTimeout != nil {
		return cfg.OnTimeout(c)
	}

	return fiber.ErrRequestTimeout
}
