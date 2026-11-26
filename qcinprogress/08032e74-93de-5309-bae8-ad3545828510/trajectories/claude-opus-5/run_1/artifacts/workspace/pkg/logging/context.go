package logging

import (
	"context"
	"net/http"
	"time"

	"github.com/rs/zerolog"
)

// loggingContext bundles all data required to emit a single structured log
// entry for an inbound HTTP request and its response.
type loggingContext struct {
	Request         *http.Request
	RequestBodyJSON map[string]any
	StartTime       time.Time
	Options         loggingConfig
	Logger          *zerolog.Logger
	Ctx             context.Context
}
