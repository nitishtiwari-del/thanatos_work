// Package ginhttp provides the request binding and response rendering
// primitives used by the Gin HTTP layer: the error type carried by the
// router/middlewares, the request binder and the response writers.
package ginhttp

import (
	"fmt"
	"net/http"
)

// HTTPError represents an error that carries an HTTP status code and message.
// It is used by the HTTP layer to describe routing and binding failures.
type HTTPError struct {
	Code     int   `json:"-"`
	Message  any   `json:"message"`
	Internal error `json:"-"` // Stores the error returned by an external dependency.
}

// NewHTTPError creates a new HTTPError instance with the given status code and
// optional custom message. When no message is provided the status text of the
// code is used.
func NewHTTPError(code int, message ...any) *HTTPError {
	he := &HTTPError{Code: code, Message: http.StatusText(code)}
	if len(message) > 0 {
		he.Message = message[0]
	}
	return he
}

// Error returns the error message and the internal error, when there is one.
func (he *HTTPError) Error() string {
	if he.Internal == nil {
		return fmt.Sprintf("code=%d, message=%v", he.Code, he.Message)
	}
	return fmt.Sprintf("code=%d, message=%v, internal=%v", he.Code, he.Message, he.Internal)
}

// SetInternal sets the internal error of the HTTPError.
func (he *HTTPError) SetInternal(err error) *HTTPError {
	he.Internal = err
	return he
}

// Unwrap returns the internal error, so errors.Is/As can reach it.
func (he *HTTPError) Unwrap() error {
	return he.Internal
}

// Common routing errors produced by the HTTP layer.
var (
	ErrNotFound             = NewHTTPError(http.StatusNotFound)
	ErrMethodNotAllowed     = NewHTTPError(http.StatusMethodNotAllowed)
	ErrUnsupportedMediaType = NewHTTPError(http.StatusUnsupportedMediaType)
)
